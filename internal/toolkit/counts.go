package toolkit

import (
	"context"
	"log/slog"
	"slices"
	"sync"
)

// countsGroup is the key of the group that holds a call's counts in its log
// line. A group keeps a count's name from ever replacing a key of the line
// itself, such as tool or outcome.
const countsGroup = "counts"

// Count adds n to the named count of the tool call ctx belongs to. The
// call's log line then carries the count as a number, under the group
// "counts". Outside a tool call it does nothing.
//
// A count is a number under a name the code chose. Nothing else can reach
// the log this way: name is a constant of the calling package, never a value
// read from a file, an answer or the arguments.
func Count(ctx context.Context, name string, n int64) {
	if c, ok := ctx.Value(countsKey{}).(*callCounts); ok {
		c.add(name, n)
	}
}

// countsKey is the context key of a call's counts.
type countsKey struct{}

// callCounts are the counts of one tool call.
type callCounts struct {
	mu sync.Mutex
	n  map[string]int64
}

// withCounts returns ctx carrying a new, empty set of counts, and that set.
func withCounts(ctx context.Context) (context.Context, *callCounts) {
	c := &callCounts{n: map[string]int64{}}
	return context.WithValue(ctx, countsKey{}, c), c
}

// add adds n to the named count.
func (c *callCounts) add(name string, n int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n[name] += n
}

// attr returns the counts as one group of the log line, by name, or ok false
// when the call counted nothing.
func (c *callCounts) attr() (a slog.Attr, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.n) == 0 {
		return slog.Attr{}, false
	}
	names := make([]string, 0, len(c.n))
	for name := range c.n {
		names = append(names, name)
	}
	slices.Sort(names)
	attrs := make([]any, 0, len(names))
	for _, name := range names {
		attrs = append(attrs, slog.Int64(name, c.n[name]))
	}
	return slog.Group(countsGroup, attrs...), true
}
