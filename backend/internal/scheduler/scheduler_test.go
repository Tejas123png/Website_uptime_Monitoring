package scheduler

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestIntervalFromEnv(t *testing.T) {
	t.Setenv("TEST_MONITOR_INTERVAL", "")
	if got := IntervalFromEnv("TEST_MONITOR_INTERVAL"); got != DefaultInterval {
		t.Fatalf("expected default %v, got %v", DefaultInterval, got)
	}

	t.Setenv("TEST_MONITOR_INTERVAL", "15s")
	if got := IntervalFromEnv("TEST_MONITOR_INTERVAL"); got != 15*time.Second {
		t.Fatalf("expected 15s, got %v", got)
	}

	t.Setenv("TEST_MONITOR_INTERVAL", "30")
	if got := IntervalFromEnv("TEST_MONITOR_INTERVAL"); got != 30*time.Second {
		t.Fatalf("expected 30s, got %v", got)
	}

	t.Setenv("TEST_MONITOR_INTERVAL", "-5s")
	if got := IntervalFromEnv("TEST_MONITOR_INTERVAL"); got != DefaultInterval {
		t.Fatalf("expected default on negative value, got %v", got)
	}

	t.Setenv("TEST_MONITOR_INTERVAL", "not-a-duration")
	if got := IntervalFromEnv("TEST_MONITOR_INTERVAL"); got != DefaultInterval {
		t.Fatalf("expected default on invalid value, got %v", got)
	}
}

// to start and stop the scheduler
func TestSchedulerTriggersAtIntervalAndStops(t *testing.T) {
	var runs atomic.Int32
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sched := New(20*time.Millisecond, func(ctx context.Context) error {
		if runs.Add(1) >= 3 {
			cancel()
		}
		return nil
	})

	done := make(chan struct{})
	go func() {
		defer close(done)
		sched.Start(ctx)
	}()

	select {
	case <-done:
	case <-time.After(1 * time.Second):
		t.Fatal("scheduler did not stop after context cancellation")
	}

	if got := runs.Load(); got < 3 {
		t.Fatalf("expected at least 3 runs, got %d", got)
	}
}

func TestSchedulerPreventsOverlappingCycles(t *testing.T) {
	var active atomic.Int32
	var maxActive atomic.Int32
	var totalRuns atomic.Int32

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Ticker fires every 15ms, but each cycle takes 60ms.
	sched := New(15*time.Millisecond, func(ctx context.Context) error {
		cur := active.Add(1)
		defer active.Add(-1)

		for {
			prev := maxActive.Load()
			if cur <= prev || maxActive.CompareAndSwap(prev, cur) {
				break
			}
		}

		totalRuns.Add(1)
		time.Sleep(60 * time.Millisecond)
		return nil
	})

	done := make(chan struct{})
	go func() {
		defer close(done)
		sched.Start(ctx)
	}()

	time.Sleep(150 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(1 * time.Second):
		t.Fatal("scheduler did not stop in time")
	}

	if maxActive.Load() > 1 {
		t.Fatalf("expected max 1 active cycle at a time, got %d", maxActive.Load())
	}
	if totalRuns.Load() < 1 || totalRuns.Load() > 4 {
		t.Fatalf("expected 1..4 non-overlapping runs in 150ms, got %d", totalRuns.Load())
	}
}

func TestSchedulerGracefulShutdownCancelsActiveTaskAndWaits(t *testing.T) {
	started := make(chan struct{})
	finished := make(chan struct{})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sched := New(15*time.Millisecond, func(taskCtx context.Context) error {
		close(started)
		<-taskCtx.Done()
		time.Sleep(30 * time.Millisecond)
		close(finished)
		return taskCtx.Err()
	})

	schedDone := make(chan struct{})
	go func() {
		defer close(schedDone)
		sched.Start(ctx)
	}()

	<-started
	cancel()

	select {
	case <-schedDone:
	case <-time.After(1 * time.Second):
		t.Fatal("scheduler did not wait and exit cleanly after cancellation")
	}

	select {
	case <-finished:
	default:
		t.Fatal("scheduler returned before active task finished cleaning up")
	}
}
