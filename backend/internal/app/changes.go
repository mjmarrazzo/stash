package app

import (
	"context"
	"log/slog"
	"time"
)

// Changes closes on the next committed change. A slow reader can skip intermediate
// signals because clients always fetch the current list.
func (s *Service) Changes() <-chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.changed == nil {
		s.changed = make(chan struct{})
	}
	return s.changed
}

func (s *Service) notifyChange() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.changed != nil {
		close(s.changed)
		s.changed = nil
	}
}

// WatchExpirations schedules one wakeup for the entire stash, independent of
// when the cleanup job physically removes expired files.
func (s *Service) WatchExpirations(ctx context.Context, next func(context.Context, time.Time) (time.Time, error)) {
	for ctx.Err() == nil {
		changed := s.Changes()
		expiry, err := next(ctx, s.now())
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Warn("could not schedule entry expiry", "error", err)
			select {
			case <-ctx.Done():
				return
			case <-changed:
			case <-time.After(5 * time.Second):
				s.notifyChange()
			}
			continue
		}
		var wake <-chan time.Time
		if !expiry.IsZero() {
			wake = time.After(expiry.Sub(s.now()))
		}
		select {
		case <-ctx.Done():
			return
		case <-changed:
		case <-wake:
			s.notifyChange()
		}
	}
}
