package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"uptime-monitor/internal/database"
	"uptime-monitor/internal/handlers"
	"uptime-monitor/internal/monitor"
	"uptime-monitor/internal/scheduler"
)

func main() {
	loadEnv(".env")

	ctx := context.Background()
	pool, err := database.Connect(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer pool.Close()

	httpClient := monitor.NewHTTPClient(10 * time.Second)
	websiteHandler := handlers.NewWebsiteHandler(pool, httpClient)

	sched := scheduler.New(scheduler.IntervalFromEnv("MONITOR_INTERVAL"), func(ctx context.Context) error {
		results, err := monitor.CheckAllWebsites(ctx, pool, httpClient, 5)
		if err != nil {
			return err
		}
		slog.Info("monitoring cycle finished", "checked", len(results))
		return nil
	})
	go sched.Start(ctx)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	mux.HandleFunc("POST /api/websites", websiteHandler.CreateWebsite)
	mux.HandleFunc("GET /api/websites", websiteHandler.GetWebsites)
	mux.HandleFunc("GET /api/websites/{id}", websiteHandler.GetWebsiteByID)
	mux.HandleFunc("DELETE /api/websites/{id}", websiteHandler.DeleteWebsite)
	mux.HandleFunc("GET /api/websites/{id}/results", websiteHandler.GetWebsiteResults)
	mux.HandleFunc("POST /api/monitor/run", websiteHandler.RunMonitor)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + port
	log.Printf("Server listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

// loadEnv reads KEY=VALUE pairs from a .env file into the process environment
// without overwriting variables that are already set.
func loadEnv(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
}
