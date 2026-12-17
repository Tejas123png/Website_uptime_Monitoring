package models

import "time"

// Website represents a registered website in the websites table,
// optionally enriched with its latest monitoring check fields.
type Website struct {
	ID                   int64      `json:"id"`
	Name                 string     `json:"name"`
	URL                  string     `json:"url"`
	CreatedAt            time.Time  `json:"created_at"`
	LatestStatus         *string    `json:"latest_status,omitempty"`
	LatestStatusCode     *int       `json:"latest_status_code,omitempty"`
	LatestResponseTimeMs *int64     `json:"latest_response_time_ms,omitempty"`
	LatestErrorMessage   *string    `json:"latest_error_message,omitempty"`
	LastCheckedAt        *time.Time `json:"last_checked_at,omitempty"`
}

// MonitoringResult represents a single check record in the monitoring_results table.
type MonitoringResult struct {
	ID             int64     `json:"id"`
	WebsiteID      int64     `json:"website_id"`
	Status         string    `json:"status"`
	StatusCode     *int      `json:"status_code"`
	ResponseTimeMs int64     `json:"response_time_ms"`
	ErrorMessage   *string   `json:"error_message,omitempty"`
	CheckedAt      time.Time `json:"checked_at"`
}

// WebsiteStats holds aggregated reliability metrics for a website over a time range.
type WebsiteStats struct {
	WebsiteID         int64   `json:"website_id"`
	TotalChecks       int64   `json:"total_checks"`
	SuccessfulChecks  int64   `json:"successful_checks"`
	FailedChecks      int64   `json:"failed_checks"`
	UptimePercentage  float64 `json:"uptime_percentage"`
	AvgResponseTimeMs float64 `json:"avg_response_time_ms"`
	TimeRange         string  `json:"time_range"`
}
