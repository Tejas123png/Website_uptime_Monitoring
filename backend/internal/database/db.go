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
	const query = `
		SELECT id, website_id, status, status_code, response_time_ms, error_message, checked_at
		FROM monitoring_results
		WHERE website_id = $1
		ORDER BY checked_at DESC, id DESC
	`

	rows, err := pool.Query(ctx, query, websiteID)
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
