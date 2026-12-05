package upstream

import (
	"context"
	"sync"
	"time"
)

// gate keeps request starts at least interval apart, across every caller of
// one client. A caller reserves the next free slot under the lock and then
// waits outside it, so a waiting caller can still be released by its context
// and never holds up the others while it waits.
type gate struct {
	clock    Clock
	interval time.Duration

	mu   sync.Mutex
	next time.Time // the earliest time the next request may start
}

// wait returns when the caller may start its request, or with ctx's error
// when ctx ends first. A caller released early gives its slot back when no
// later caller has reserved one behind it.
func (g *gate) wait(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	g.mu.Lock()
	now := g.clock.Now()
	start := g.next
	if start.Before(now) {
		start = now
	}
	end := start.Add(g.interval)
	g.next = end
	g.mu.Unlock()

	d := start.Sub(now)
	if d <= 0 {
		return nil
	}
	err := g.clock.Sleep(ctx, d)
	if err != nil {
		g.mu.Lock()
		if g.next.Equal(end) {
			g.next = start
		}
		g.mu.Unlock()
	}
	return err
}
