package models

import "time"

// Website represents a registered website in the websites table.
type Website struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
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
