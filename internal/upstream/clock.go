package upstream

import (
	"context"
	"time"
)

// Clock is how the client reads the time and waits. Every wait the client
// makes, for its turn and before a retry, goes through it. A test passes one
// that does not wait.
type Clock interface {
	Now() time.Time
	// Sleep waits for d, or until ctx ends, whichever comes first. It returns
	// ctx's error when ctx ended first, and nil otherwise.
	Sleep(ctx context.Context, d time.Duration) error
}

// realClock is the wall clock. It is the default.
type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

func (realClock) Sleep(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil || d <= 0 {
		return err
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
