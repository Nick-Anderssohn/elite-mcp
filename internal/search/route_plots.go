package search

import (
	"slices"
	"sync"
	"time"
)

// Which plots count as running, in memory only: so that a source is asked for
// one plot at a time. The package comment gives the rules in full.

const (
	// plotCounts is how long a plot counts as running at the most, from when
	// it was first known.
	plotCounts = 10 * time.Minute
	// lostStartCounts is how long a start whose answer was lost counts as one.
	lostStartCounts = 5 * time.Minute
)

// routePlots is the record. Its zero value is empty and ready. It is safe for
// concurrent use, and its lock is never held while a source is asked.
type routePlots struct {
	mu sync.Mutex
	// starting is the one start that has no answer yet, nil for none.
	starting *routeStart
	// lost is the last start whose answer was lost, nil for none. While it
	// counts only its own request can start, so there is never a second.
	lost *lostStart
	// known are the plots that no answer has said to have ended, first known
	// first. One that no longer counts stays, so that a later answer that it
	// runs cannot make it count again.
	known []knownPlot
}

// routeStart is a start under way. id and err are its outcome, set before done
// is closed and not read before.
type routeStart struct {
	request RouteRequest
	done    chan struct{}
	id      string
	err     error
}

type lostStart struct {
	request RouteRequest
	at      time.Time
}

type knownPlot struct {
	id      string
	request RouteRequest // the zero value when it is not known
	since   time.Time
}

// startClaim is what a call for a route may do. Exactly one field is set.
type startClaim struct {
	running   string          // wait for this plot, which is of the same request
	sameStart *routeStart     // wait for this start, which is of the same request
	busy      *RouteBusyError // nothing
	inTheWay  *knownPlot      // ask whether this plot has ended, and claim again
	own       *routeStart     // send this start, and settle it
}

// claim decides what a call for req may do and, when that is to start it,
// takes the one place of a start, all in one step.
func (r *routePlots) claim(req RouteRequest, now time.Time) startClaim {
	r.mu.Lock()
	defer r.mu.Unlock()

	counting := func(p knownPlot) bool { return now.Before(p.since.Add(plotCounts)) }
	for _, p := range r.known {
		if counting(p) && req.differsFrom(p.request) == "" {
			return startClaim{running: p.id}
		}
	}
	if r.starting != nil {
		if req.differsFrom(r.starting.request) == "" {
			return startClaim{sameStart: r.starting}
		}
		return startClaim{busy: busyWith(BusyStarting, "", r.starting.request)}
	}
	if r.lost != nil && now.Before(r.lost.at.Add(lostStartCounts)) && req.differsFrom(r.lost.request) != "" {
		return startClaim{busy: busyWith(BusyLost, "", r.lost.request)}
	}
	for _, p := range r.known {
		if counting(p) {
			return startClaim{inTheWay: &p}
		}
	}
	r.starting = &routeStart{request: req, done: make(chan struct{})}
	return startClaim{own: r.starting}
}

// settle records how a claimed start ended, frees its place, and tells the
// calls that wait for it. An error that does not say that nothing is being
// plotted counts as a lost answer. A start that is refused or never left leaves an
// earlier lost one of the same request as it was: that one may be running.
func (r *routePlots) settle(own *routeStart, id string, err error, now time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err == nil {
		r.lost = nil
		// The start makes it count anew, also when the plot was known.
		r.forget(id)
		r.known = append(r.known, knownPlot{id: id, request: own.request, since: now})
	} else if e, ok := asStartError(err); !ok || e.Problem != StartNeverLeft && e.Problem != StartRefused {
		r.lost = &lostStart{request: own.request, at: now}
	}
	r.starting = nil
	own.id, own.err = id, err
	close(own.done)
}

// runs records that the source said a plot runs. One known already keeps its
// time and its request.
func (r *routePlots) runs(id string, echo RouteRequest, now time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !slices.ContainsFunc(r.known, func(p knownPlot) bool { return p.id == id }) {
		r.known = append(r.known, knownPlot{id: id, request: echo, since: now})
	}
}

// ended records that the source said a plot has ended, or knows none of it.
func (r *routePlots) ended(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.forget(id)
}

// forget drops a plot. The caller holds the lock.
func (r *routePlots) forget(id string) {
	r.known = slices.DeleteFunc(r.known, func(p knownPlot) bool { return p.id == id })
}

func busyWith(reason RouteBusyReason, id string, req RouteRequest) *RouteBusyError {
	return &RouteBusyError{Reason: reason, PlotID: id, From: req.From.Name, To: req.To.Name}
}
