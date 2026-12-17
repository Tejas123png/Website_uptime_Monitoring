package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"uptime-monitor/internal/models"
)

var ErrNotFound = errors.New("record not found")

// Connect creates a PostgreSQL connection pool and verifies connectivity with a ping.
func Connect(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	if databaseURL == "" {
		return nil, errors.New("DATABASE_URL is not set")
	}

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse DATABASE_URL: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return pool, nil
}

// CreateWebsite inserts a new website record and returns it.
func CreateWebsite(ctx context.Context, pool *pgxpool.Pool, name, url string) (models.Website, error) {
	const query = `
		INSERT INTO websites (name, url)
		VALUES ($1, $2)
		RETURNING id, name, url, created_at
	`

	var w models.Website
	err := pool.QueryRow(ctx, query, name, url).Scan(&w.ID, &w.Name, &w.URL, &w.CreatedAt)
	if err != nil {
		return models.Website{}, fmt.Errorf("failed to insert website: %w", err)
	}

	return w, nil
}

// GetWebsites returns all registered websites ordered by newest first.
func GetWebsites(ctx context.Context, pool *pgxpool.Pool) ([]models.Website, error) {
	const query = `
		SELECT id, name, url, created_at
		FROM websites
		ORDER BY id ASC
	`

	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query websites: %w", err)
	}
	defer rows.Close()

	websites := make([]models.Website, 0)
	for rows.Next() {
		var w models.Website
		if err := rows.Scan(&w.ID, &w.Name, &w.URL, &w.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan website: %w", err)
		}
		websites = append(websites, w)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating website rows: %w", err)
	}

	return websites, nil
}

// GetWebsiteByID retrieves a single website by its ID.
func GetWebsiteByID(ctx context.Context, pool *pgxpool.Pool, id int64) (models.Website, error) {
	const query = `
		SELECT id, name, url, created_at
		FROM websites
		WHERE id = $1
	`

	var w models.Website
	err := pool.QueryRow(ctx, query, id).Scan(&w.ID, &w.Name, &w.URL, &w.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Website{}, ErrNotFound
		}
		return models.Website{}, fmt.Errorf("failed to query website: %w", err)
	}

	return w, nil
}

// DeleteWebsite deletes a website by ID, returning ErrNotFound if no row existed.
func DeleteWebsite(ctx context.Context, pool *pgxpool.Pool, id int64) error {
	const query = `DELETE FROM websites WHERE id = $1`

	tag, err := pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete website: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// SaveMonitoringResult inserts a new monitoring history record for a website.
func SaveMonitoringResult(ctx context.Context, pool *pgxpool.Pool, res models.MonitoringResult) (models.MonitoringResult, error) {
	const query = `
		INSERT INTO monitoring_results (website_id, status, status_code, response_time_ms, error_message)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, checked_at
	`

	err := pool.QueryRow(
		ctx,
		query,
		res.WebsiteID,
		res.Status,
		res.StatusCode,
		res.ResponseTimeMs,
		res.ErrorMessage,
	).Scan(&res.ID, &res.CheckedAt)
	if err != nil {
		return models.MonitoringResult{}, fmt.Errorf("failed to insert monitoring result: %w", err)
	}

	return res, nil
}

// GetMonitoringResultsByWebsiteID returns check history for a website, newest first.
func GetMonitoringResultsByWebsiteID(ctx context.Context, pool *pgxpool.Pool, websiteID int64) ([]models.MonitoringResult, error) {
	return GetMonitoringResultsByWebsiteIDFiltered(ctx, pool, websiteID, 0)
}

// GetMonitoringResultsByWebsiteIDFiltered returns check history for a website,
// optionally restricted to the last `hours` hours when hours > 0.
func GetMonitoringResultsByWebsiteIDFiltered(ctx context.Context, pool *pgxpool.Pool, websiteID int64, hours int) ([]models.MonitoringResult, error) {
	const query = `
		SELECT id, website_id, status, status_code, response_time_ms, error_message, checked_at
		FROM monitoring_results
		WHERE website_id = $1
		  AND ($2 = 0 OR checked_at >= NOW() - ($2 * INTERVAL '1 hour'))
		ORDER BY checked_at DESC, id DESC
	`

	rows, err := pool.Query(ctx, query, websiteID, hours)
	if err != nil {
		return nil, fmt.Errorf("failed to query monitoring results: %w", err)
	}
	defer rows.Close()

	results := make([]models.MonitoringResult, 0)
	for rows.Next() {
		var r models.MonitoringResult
		if err := rows.Scan(
			&r.ID,
			&r.WebsiteID,
			&r.Status,
			&r.StatusCode,
			&r.ResponseTimeMs,
			&r.ErrorMessage,
			&r.CheckedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan monitoring result: %w", err)
		}
		results = append(results, r)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating monitoring result rows: %w", err)
	}

	return results, nil
}

// GetWebsitesWithLatestStatus returns all websites along with their latest monitoring check if any.
func GetWebsitesWithLatestStatus(ctx context.Context, pool *pgxpool.Pool) ([]models.Website, error) {
	const query = `
		SELECT
			w.id,
			w.name,
			w.url,
			w.created_at,
			mr.status,
			mr.status_code,
			mr.response_time_ms,
			mr.error_message,
			mr.checked_at
		FROM websites w
		LEFT JOIN LATERAL (
			SELECT status, status_code, response_time_ms, error_message, checked_at
			FROM monitoring_results
			WHERE website_id = w.id
			ORDER BY checked_at DESC, id DESC
			LIMIT 1
		) mr ON TRUE
		ORDER BY w.id ASC
	`

	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query websites with status: %w", err)
	}
	defer rows.Close()

	websites := make([]models.Website, 0)
	for rows.Next() {
		var w models.Website
		if err := rows.Scan(
			&w.ID,
			&w.Name,
			&w.URL,
			&w.CreatedAt,
			&w.LatestStatus,
			&w.LatestStatusCode,
			&w.LatestResponseTimeMs,
			&w.LatestErrorMessage,
			&w.LastCheckedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan website with status: %w", err)
		}
		websites = append(websites, w)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating website rows: %w", err)
	}

	return websites, nil
}

// GetWebsiteStats computes uptime percentage and response time statistics for a website.
func GetWebsiteStats(ctx context.Context, pool *pgxpool.Pool, websiteID int64, hours int) (models.WebsiteStats, error) {
	const query = `
		SELECT
			COUNT(*) AS total_checks,
			COUNT(*) FILTER (WHERE status = 'UP') AS successful_checks,
			COUNT(*) FILTER (WHERE status = 'DOWN') AS failed_checks,
			COALESCE(AVG(response_time_ms)::double precision, 0) AS avg_response_time_ms
		FROM monitoring_results
		WHERE website_id = $1
		  AND ($2 = 0 OR checked_at >= NOW() - ($2 * INTERVAL '1 hour'))
	`

	var stats models.WebsiteStats
	stats.WebsiteID = websiteID
	if hours > 0 {
		stats.TimeRange = fmt.Sprintf("Last %dh", hours)
	} else {
		stats.TimeRange = "All time"
	}

	err := pool.QueryRow(ctx, query, websiteID, hours).Scan(
		&stats.TotalChecks,
		&stats.SuccessfulChecks,
		&stats.FailedChecks,
		&stats.AvgResponseTimeMs,
	)
	if err != nil {
		return models.WebsiteStats{}, fmt.Errorf("failed to query website stats: %w", err)
	}

	if stats.TotalChecks > 0 {
		stats.UptimePercentage = (float64(stats.SuccessfulChecks) / float64(stats.TotalChecks)) * 100
	}

	return stats, nil
}
