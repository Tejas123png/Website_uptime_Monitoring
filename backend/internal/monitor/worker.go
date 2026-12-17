package monitor

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"uptime-monitor/internal/database"
	"uptime-monitor/internal/models"
)

const defaultMaxConcurrency = 5

// CheckAllWebsites fetches all registered websites, checks them concurrently
// using a bounded worker pool, and saves each result to the database.
func CheckAllWebsites(ctx context.Context, pool *pgxpool.Pool, client *http.Client, maxConcurrency int) ([]models.MonitoringResult, error) {
	cycleStart := time.Now()
	slog.Info("monitoring cycle started")

	websites, err := database.GetWebsites(ctx, pool)
	if err != nil {
		slog.Error("failed to fetch websites", "error", err)
		return nil, err
	}

	slog.Info("websites fetched", "count", len(websites))
	if len(websites) == 0 {
		slog.Info("monitoring cycle completed", "total", 0, "up", 0, "down", 0, "duration_ms", time.Since(cycleStart).Milliseconds())
		return []models.MonitoringResult{}, nil
	}

	if maxConcurrency <= 0 {
		maxConcurrency = defaultMaxConcurrency
	}
	if maxConcurrency > len(websites) {
		maxConcurrency = len(websites)
	}

	type job struct {
		index   int
		website models.Website
	}

	jobs := make(chan job, len(websites))
	results := make([]models.MonitoringResult, len(websites))

	var wg sync.WaitGroup
	for w := 0; w < maxConcurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				if ctx.Err() != nil {
					return
				}

				checkCtx := ctx
				var cancel context.CancelFunc
				if client.Timeout > 0 {
					checkCtx, cancel = context.WithTimeout(ctx, client.Timeout)
				}

				check := CheckWebsite(checkCtx, client, j.website.URL)
				if cancel != nil {
					cancel()
				}

				// Do not record a false DOWN outage if the check was aborted due to shutdown.
				if ctx.Err() != nil {
					slog.Info("website check cancelled during shutdown", "website_id", j.website.ID, "url", j.website.URL)
					return
				}

				if check.Status == StatusUP {
					slog.Info("website check completed",
						"website_id", j.website.ID,
						"name", j.website.Name,
						"url", j.website.URL,
						"status", check.Status,
						"status_code", check.StatusCode,
						"response_time_ms", check.ResponseTimeMs,
					)
				} else {
					slog.Warn("website check failed",
						"website_id", j.website.ID,
						"name", j.website.Name,
						"url", j.website.URL,
						"status", check.Status,
						"status_code", check.StatusCode,
						"response_time_ms", check.ResponseTimeMs,
						"error", check.ErrorMessage,
					)
				}

				record := models.MonitoringResult{
					WebsiteID:      j.website.ID,
					Status:         check.Status,
					ResponseTimeMs: check.ResponseTimeMs,
				}
				if check.StatusCode > 0 {
					code := check.StatusCode
					record.StatusCode = &code
				}
				if check.ErrorMessage != "" {
					msg := check.ErrorMessage
					record.ErrorMessage = &msg
				}

				saved, saveErr := database.SaveMonitoringResult(ctx, pool, record)
				if saveErr != nil {
					slog.Error("failed to save monitoring result", "website_id", j.website.ID, "url", j.website.URL, "error", saveErr)
					results[j.index] = record
					continue
				}
				results[j.index] = saved
			}
		}()
	}

	for i, site := range websites {
		select {
		case jobs <- job{index: i, website: site}:
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return results, ctx.Err()
		}
	}
	close(jobs)

	wg.Wait()

	upCount, downCount := 0, 0
	for _, r := range results {
		if r.Status == StatusUP {
			upCount++
		} else if r.Status == StatusDOWN {
			downCount++
		}
	}
	slog.Info("monitoring cycle completed",
		"total", len(websites),
		"up", upCount,
		"down", downCount,
		"duration_ms", time.Since(cycleStart).Milliseconds(),
	)

	return results, ctx.Err()
}
