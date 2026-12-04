package spansh

import (
	"context"
	"errors"
	"sync"
)

// memo keeps the result of a fetch by key for the life of the process. A
// failed fetch is not kept: the next call fetches again.
//
// It is safe for concurrent use without starting a goroutine. The first
// caller for a key fetches; callers that arrive while it does wait for its
// result, or until their own context ends. When the fetch fails, each waiter
// tries again itself, so no caller is handed an error that came from another
// caller's context.
type memo[V any] struct {
	mu      sync.Mutex
	entries map[string]*memoEntry[V]

	// waiting, when set, is called by a caller that found an entry for key,
	// just before it waits for that entry's fetch to finish. It is a test
	// seam: a test that holds a fetch open uses it to know a second caller
	// is waiting on that fetch. It is nil in production.
	waiting func(key string)
}

type memoEntry[V any] struct {
	done chan struct{} // closed when the fetch has finished
	val  V
	err  error
}

// get returns the value kept for key, fetching it when there is none. A
// caller whose context has ended gets its error and fetches nothing.
func (m *memo[V]) get(ctx context.Context, key string, fetch func(context.Context) (V, error)) (V, error) {
	for {
		if err := ctx.Err(); err != nil {
			var zero V
			return zero, err
		}
		m.mu.Lock()
		if m.entries == nil {
			m.entries = make(map[string]*memoEntry[V])
		}
		e, found := m.entries[key]
		if !found {
			e = &memoEntry[V]{done: make(chan struct{})}
			m.entries[key] = e
		}
		m.mu.Unlock()

		if !found {
			return m.run(ctx, key, e, fetch)
		}
		if m.waiting != nil {
			m.waiting(key)
		}
		select {
		case <-e.done:
			if e.err == nil {
				return e.val, nil
			}
			// The fetch failed and was dropped: try again.
		case <-ctx.Done():
			var zero V
			return zero, ctx.Err()
		}
	}
}

// run fetches the value for e. The entry is finished even when fetch panics,
// so no waiter is left waiting.
func (m *memo[V]) run(ctx context.Context, key string, e *memoEntry[V], fetch func(context.Context) (V, error)) (V, error) {
	finished := false
	defer func() {
		if !finished {
			e.err = errFetchPanicked
		}
		if e.err != nil {
			m.mu.Lock()
			delete(m.entries, key)
			m.mu.Unlock()
		}
		close(e.done)
	}()
	e.val, e.err = fetch(ctx)
	finished = true
	return e.val, e.err
}

// errFetchPanicked marks an entry whose fetch panicked. Waiters never return
// it: they see a failed fetch and fetch again themselves.
var errFetchPanicked = errors.New("spansh: a lookup panicked")
