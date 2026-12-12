package monitor

import (
	"context"
	"log"
	"net/http"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"

	"uptime-monitor/internal/database"
	"uptime-monitor/internal/models"
)

const defaultMaxConcurrency = 5

// CheckAllWebsites fetches all registered websites, checks them concurrently
// using a bounded worker pool, and saves each result to the database.
func CheckAllWebsites(ctx context.Context, pool *pgxpool.Pool, client *http.Client, maxConcurrency int) ([]models.MonitoringResult, error) {
	websites, err := database.GetWebsites(ctx, pool)
	if err != nil {
		return nil, err
	}
	if len(websites) == 0 {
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
				checkCtx := ctx
				var cancel context.CancelFunc
				if client.Timeout > 0 {
					checkCtx, cancel = context.WithTimeout(ctx, client.Timeout)
				}

				check := CheckWebsite(checkCtx, client, j.website.URL)
				if cancel != nil {
					cancel()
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
					log.Printf("failed to save monitoring result for website %d (%s): %v", j.website.ID, j.website.URL, saveErr)
					results[j.index] = record
					continue
				}
				results[j.index] = saved
			}
		}()
	}

	for i, site := range websites {
		jobs <- job{index: i, website: site}
	}
	close(jobs)

	wg.Wait()
	return results, nil
}
