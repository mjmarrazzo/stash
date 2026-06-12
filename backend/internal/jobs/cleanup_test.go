package jobs

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mjmarrazzo/stash/backend/internal/app"
)

func TestCleanupRunnerRunsImmediatelyAndOnInterval(t *testing.T) {
	var calls atomic.Int32
	runner := NewCleanupRunner(5*time.Millisecond, func(context.Context) (app.CleanupResult, error) {
		calls.Add(1)
		return app.CleanupResult{RunAt: time.Now(), Deleted: 1}, nil
	})

	ctx, cancel := context.WithCancel(context.Background())
	done := runner.Start(ctx)
	t.Cleanup(cancel)

	deadline := time.After(200 * time.Millisecond)
	for calls.Load() < 2 {
		select {
		case <-deadline:
			t.Fatalf("cleanup calls = %d, want at least 2", calls.Load())
		default:
			time.Sleep(time.Millisecond)
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("cleanup runner did not stop after context cancellation")
	}
}

func TestCleanupRunnerRejectsInvalidInterval(t *testing.T) {
	if _, err := ValidateCleanupInterval(0); err == nil {
		t.Fatal("ValidateCleanupInterval accepted zero")
	}
	if _, err := ValidateCleanupInterval(time.Second); err != nil {
		t.Fatalf("ValidateCleanupInterval() error = %v", err)
	}
}
