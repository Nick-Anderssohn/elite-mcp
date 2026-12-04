package upstream

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TestRealClock checks the default clock. Its one real wait is a
// millisecond.
func TestRealClock(t *testing.T) {
	var c realClock
	if d := time.Since(c.Now()); d < 0 || d > time.Minute {
		t.Errorf("Now is %v away from the wall clock", d)
	}

	bg := context.Background()
	if err := c.Sleep(bg, 0); err != nil {
		t.Errorf("Sleep(0) = %v", err)
	}
	if err := c.Sleep(bg, time.Millisecond); err != nil {
		t.Errorf("Sleep(1ms) = %v", err)
	}

	ended, cancel := context.WithCancel(bg)
	cancel()
	if err := c.Sleep(ended, time.Hour); !errors.Is(err, context.Canceled) {
		t.Errorf("Sleep with an ended context = %v, want context.Canceled", err)
	}

	short, cancelShort := context.WithTimeout(bg, time.Millisecond)
	defer cancelShort()
	if err := c.Sleep(short, time.Hour); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Sleep past the context's deadline = %v, want context.DeadlineExceeded", err)
	}
}
