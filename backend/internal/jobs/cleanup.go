package jobs

import (
	"context"
	"fmt"
	"time"

	"github.com/mjmarrazzo/stash/backend/internal/app"
)

type CleanupFunc func(context.Context) (app.CleanupResult, error)

type CleanupRunner struct {
	interval time.Duration
	cleanup  CleanupFunc
}

func NewCleanupRunner(interval time.Duration, cleanup CleanupFunc) *CleanupRunner {
	return &CleanupRunner{interval: interval, cleanup: cleanup}
}

func ValidateCleanupInterval(interval time.Duration) (time.Duration, error) {
	if interval <= 0 {
		return 0, fmt.Errorf("cleanup interval must be positive")
	}
	return interval, nil
}

func (r *CleanupRunner) Start(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		if r.cleanup != nil {
			_, _ = r.cleanup(ctx)
		}
		ticker := time.NewTicker(r.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if r.cleanup != nil {
					_, _ = r.cleanup(ctx)
				}
			}
		}
	}()
	return done
}
