package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"uptime-monitor/internal/database"
	"uptime-monitor/internal/handlers"
	"uptime-monitor/internal/monitor"
	"uptime-monitor/internal/scheduler"
)

const shutdownTimeout = 15 * time.Second

func main() {
	loadEnv(".env")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}

	httpClient := monitor.NewHTTPClient(10 * time.Second)
	websiteHandler := handlers.NewWebsiteHandler(pool, httpClient)

	sched := scheduler.New(scheduler.IntervalFromEnv("MONITOR_INTERVAL"), func(ctx context.Context) error {
		_, err := monitor.CheckAllWebsites(ctx, pool, httpClient, 5)
		return err
	})

	schedDone := make(chan struct{})
	go func() {
		defer close(schedDone)
		sched.Start(ctx)
	}()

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
	mux.HandleFunc("GET /api/websites/{id}/stats", websiteHandler.GetWebsiteStats)
	mux.HandleFunc("POST /api/monitor/run", websiteHandler.RunMonitor)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: corsMiddleware(os.Getenv("CORS_ORIGIN"), mux),
	}

	serverErr := make(chan error, 1)
	go func() {
		slog.Info("server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		slog.Error("server error", "error", err)
		stop()
	case <-ctx.Done():
		slog.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("http server graceful shutdown failed", "error", err)
	} else {
		slog.Info("http server stopped")
	}

	select {
	case <-schedDone:
	case <-shutdownCtx.Done():
		slog.Warn("scheduler shutdown timed out", "deadline", shutdownTimeout.String())
	}

	pool.Close()
	slog.Info("database pool closed, shutdown complete")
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

func corsMiddleware(allowedOrigin string, next http.Handler) http.Handler {
	if allowedOrigin == "" {
		allowedOrigin = "http://localhost:5173"
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
