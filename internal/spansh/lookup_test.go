package spansh

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
)

// requests counts what the replay server received for the lookups and the
// search.
type requests struct{ systems, types, traders, brokers, searches int }

func (r replay) requests() requests {
	return requests{
		systems:  r.srv.RequestsTo(systemLookupPath),
		types:    r.srv.RequestsTo(stationFieldValuesPath + fieldType.name),
		traders:  r.srv.RequestsTo(stationFieldValuesPath + fieldMaterialTrader.name),
		brokers:  r.srv.RequestsTo(stationFieldValuesPath + fieldTechnologyBroker.name),
		searches: r.srv.RequestsTo(stationSearchPath),
	}
}

func wantRequests(t *testing.T, r replay, want requests) {
	t.Helper()
	if got := r.requests(); got != want {
		t.Errorf("requests = %+v, want %+v", got, want)
	}
}

// TestLookupCache checks that value lists and system lookups are fetched
// once and reused, that a failed fetch is not kept, and that concurrent
// callers share one fetch.
func TestLookupCache(t *testing.T) {
	ctx := context.Background()

	t.Run("FetchedOnceAndReused", func(t *testing.T) {
		r := newReplay(t)
		for range 2 {
			if _, err := r.svc.Stations(ctx, rawTraderQuery(0)); err != nil {
				t.Fatal(err)
			}
		}
		wantRequests(t, r, requests{systems: 1, types: 1, traders: 1, searches: 2})

		// Another search reuses the type list and fetches only the list it
		// adds.
		if _, err := r.svc.Stations(ctx, stationCases[1].query); err != nil {
			t.Fatal(err)
		}
		wantRequests(t, r, requests{systems: 1, types: 1, traders: 1, brokers: 1, searches: 3})
	})
	t.Run("FailedListFetchIsRetriedNextTime", func(t *testing.T) {
		r := newReplay(t)
		// The attempt and its retry fail; the next call gets the list.
		r.answerGet(t, stationFieldValuesPath+fieldType.name, "",
			spanshtest.Answer{Status: 503}, spanshtest.Answer{Status: 503}, file(200, "field_values/type.json"))

		_, err := r.svc.Stations(ctx, rawTraderQuery(0))
		asUnavailable(t, err)
		wantRequests(t, r, requests{systems: 1, types: 2})

		if _, err := r.svc.Stations(ctx, rawTraderQuery(0)); err != nil {
			t.Fatal(err)
		}
		if _, err := r.svc.Stations(ctx, rawTraderQuery(0)); err != nil {
			t.Fatal(err)
		}
		wantRequests(t, r, requests{systems: 1, types: 3, traders: 1, searches: 2})
	})
	t.Run("EmptyListIsRetriedNextTime", func(t *testing.T) {
		r := newReplay(t)
		// The first answer is valid JSON with status 200 but holds no list;
		// it must not be kept.
		r.answerGet(t, stationFieldValuesPath+fieldType.name, "",
			file(200, "errors/invalid_request.json"), file(200, "field_values/type.json"))

		_, err := r.svc.Stations(ctx, rawTraderQuery(0))
		wantDetail(t, asContract(t, err), "no values")
		wantRequests(t, r, requests{systems: 1, types: 1})

		for range 2 {
			if _, err := r.svc.Stations(ctx, rawTraderQuery(0)); err != nil {
				t.Fatal(err)
			}
		}
		wantRequests(t, r, requests{systems: 1, types: 2, traders: 1, searches: 2})
	})
	t.Run("FailedSystemLookupIsRetriedNextTime", func(t *testing.T) {
		r := newReplay(t)
		r.answerGet(t, systemLookupPath, "q=Sol",
			spanshtest.Answer{Status: 500}, spanshtest.Answer{Status: 500}, file(200, "system_lookup/sol.json"))

		_, err := r.svc.Stations(ctx, rawTraderQuery(0))
		asUnavailable(t, err)
		wantRequests(t, r, requests{systems: 2})

		for range 2 {
			if _, err := r.svc.Stations(ctx, rawTraderQuery(0)); err != nil {
				t.Fatal(err)
			}
		}
		wantRequests(t, r, requests{systems: 3, types: 1, traders: 1, searches: 2})
	})
	t.Run("ConcurrentCallersShareOneFetch", func(t *testing.T) {
		r := newReplay(t)
		const callers = 8
		var wg sync.WaitGroup
		errs := make([]error, callers)
		for i := range callers {
			wg.Go(func() {
				_, errs[i] = r.svc.Stations(ctx, rawTraderQuery(0))
			})
		}
		wg.Wait()
		for i, err := range errs {
			if err != nil {
				t.Errorf("caller %d: %v", i, err)
			}
		}
		wantRequests(t, r, requests{systems: 1, types: 1, traders: 1, searches: callers})
	})
}

// waitSignal sets m's test seam and returns a channel that is closed when a
// caller first waits on another caller's fetch. A test receives from it
// before it lets the first fetch finish, so the second caller is known to be
// waiting on that fetch rather than arriving after it.
func waitSignal[V any](m *memo[V]) <-chan struct{} {
	waiting := make(chan struct{})
	var once sync.Once
	m.waiting = func(string) { once.Do(func() { close(waiting) }) }
	return waiting
}

// TestMemo checks the cache itself: the cases the replay server cannot set
// up, because they depend on when a fetch finishes.
func TestMemo(t *testing.T) {
	t.Run("WaiterGetsTheFetchedValue", func(t *testing.T) {
		var m memo[int]
		waiting := waitSignal(&m)
		release := make(chan struct{})
		started := make(chan struct{})
		var fetches atomic.Int32
		fetch := func(context.Context) (int, error) {
			fetches.Add(1)
			close(started)
			<-release
			return 7, nil
		}
		var wg sync.WaitGroup
		var first int
		wg.Go(func() { first, _ = m.get(context.Background(), "k", fetch) })
		<-started
		var second int
		var secondErr error
		wg.Go(func() { second, secondErr = m.get(context.Background(), "k", fetch) })
		<-waiting
		close(release)
		wg.Wait()
		if first != 7 || second != 7 || secondErr != nil || fetches.Load() != 1 {
			t.Errorf("first %d, second %d (%v), %d fetches; want 7, 7, one fetch", first, second, secondErr, fetches.Load())
		}
	})
	t.Run("WaiterReleasedByItsContext", func(t *testing.T) {
		var m memo[int]
		release := make(chan struct{})
		started := make(chan struct{})
		var wg sync.WaitGroup
		wg.Go(func() {
			_, _ = m.get(context.Background(), "k", func(context.Context) (int, error) {
				close(started)
				<-release
				return 1, nil
			})
		})
		<-started
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
		defer cancel()
		_, err := m.get(ctx, "k", func(context.Context) (int, error) {
			t.Error("a waiter fetched while the first fetch ran")
			return 0, nil
		})
		close(release)
		wg.Wait()
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("error = %v, want the waiter's deadline", err)
		}
	})
	t.Run("WaiterRetriesAfterFailedFetch", func(t *testing.T) {
		var m memo[int]
		waiting := waitSignal(&m)
		release := make(chan struct{})
		started := make(chan struct{})
		var wg sync.WaitGroup
		var firstErr error
		wg.Go(func() {
			_, firstErr = m.get(context.Background(), "k", func(context.Context) (int, error) {
				close(started)
				<-release
				return 0, errors.New("down")
			})
		})
		<-started
		var second int
		var secondErr error
		wg.Go(func() {
			second, secondErr = m.get(context.Background(), "k", func(context.Context) (int, error) { return 9, nil })
		})
		<-waiting
		close(release)
		wg.Wait()
		if firstErr == nil {
			t.Error("the failed fetch returned no error")
		}
		if second != 9 || secondErr != nil {
			t.Errorf("second = %d, %v; want its own fetch's 9", second, secondErr)
		}
	})
	t.Run("WaiterWhoseContextEndedDoesNotRetry", func(t *testing.T) {
		var m memo[int]
		waiting := waitSignal(&m)
		ctx, cancel := context.WithCancel(context.Background())
		release := make(chan struct{})
		started := make(chan struct{})
		var wg sync.WaitGroup
		wg.Go(func() {
			_, _ = m.get(context.Background(), "k", func(context.Context) (int, error) {
				close(started)
				<-release
				cancel()
				return 0, errors.New("down")
			})
		})
		<-started
		var err error
		wg.Go(func() {
			_, err = m.get(ctx, "k", func(context.Context) (int, error) {
				t.Error("a waiter whose context ended fetched")
				return 0, nil
			})
		})
		<-waiting
		close(release)
		wg.Wait()
		if !errors.Is(err, context.Canceled) {
			t.Errorf("error = %v, want the waiter's cancellation", err)
		}
	})
	t.Run("PanicIsNotKept", func(t *testing.T) {
		var m memo[int]
		func() {
			defer func() { _ = recover() }()
			_, _ = m.get(context.Background(), "k", func(context.Context) (int, error) { panic("boom") })
		}()
		v, err := m.get(context.Background(), "k", func(context.Context) (int, error) { return 3, nil })
		if v != 3 || err != nil {
			t.Errorf("after a panic: %d, %v; want a fresh fetch", v, err)
		}
	})
}

// TestFindSystemsKeepsEachName checks that a lookup's answer is kept per name
// and reused by FindSystems as well as by searches.
func TestFindSystemsKeepsEachName(t *testing.T) {
	r := newReplay(t)
	ctx := context.Background()
	for range 3 {
		systems, err := r.client.FindSystems(ctx, "Sol")
		if err != nil {
			t.Fatal(err)
		}
		if got := names(systems); got[0] != "Sol" {
			t.Errorf("names = %q", got)
		}
	}
	if _, err := r.svc.Stations(ctx, rawTraderQuery(0)); err != nil {
		t.Fatal(err)
	}
	if n := r.srv.RequestsTo(systemLookupPath); n != 1 {
		t.Errorf("%d lookups, want 1", n)
	}
}
