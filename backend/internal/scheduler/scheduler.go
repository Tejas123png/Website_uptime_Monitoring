package scheduler

import (
	"context"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const DefaultInterval = 60 * time.Second

// IntervalFromEnv reads a monitoring interval from envKey.
// It accepts Go durations (e.g. "60s", "1m") or integer seconds (e.g. "60"),
// falling back to DefaultInterval if unset, invalid, or non-positive.
func IntervalFromEnv(envKey string) time.Duration {
	raw := strings.TrimSpace(os.Getenv(envKey))
	if raw == "" {
		return DefaultInterval
	}

	if d, err := time.ParseDuration(raw); err == nil && d > 0 {
		return d
	}

	if secs, err := strconv.Atoi(raw); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}

	slog.Warn("invalid monitoring interval, using default", "env", envKey, "value", raw, "default", DefaultInterval)
	return DefaultInterval
}

// Scheduler triggers a periodic task using time.Ticker until its context is cancelled,
// preventing overlapping cycles and waiting for any in-flight cycle on stop.
type Scheduler struct {
	interval time.Duration
	task     func(ctx context.Context) error
	running  atomic.Bool
	wg       sync.WaitGroup
}

// New creates a Scheduler with the given interval and task callback.
func New(interval time.Duration, task func(ctx context.Context) error) *Scheduler {
	if interval <= 0 {
		interval = DefaultInterval
	}
	return &Scheduler{
		interval: interval,
		task:     task,
	}
}

// Start runs the ticker loop until ctx is cancelled, then waits for any active cycle to finish.
func (s *Scheduler) Start(ctx context.Context) {
	slog.Info("scheduler started", "interval", s.interval.String())
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.Info("scheduler stopping, waiting for active cycle")
			s.wg.Wait()
			slog.Info("scheduler stopped")
			return
		case <-ticker.C:
			if s.task == nil {
				continue
			}
			if !s.running.CompareAndSwap(false, true) {
				slog.Warn("skipping monitoring cycle: previous cycle still running")
				continue
			}

			s.wg.Add(1)
			go func() {
				defer s.wg.Done()
				defer s.running.Store(false)

				if err := s.task(ctx); err != nil {
					slog.Error("scheduled cycle failed", "error", err)
				}
			}()
		}
	}
}
