package spansh

import (
	"context"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/upstream"
)

// TestStationRequestsMatchGolden runs each search of the golden set through
// search.Service and the adapter. The replay server fails the test when a
// request body differs from its golden file; the recorded answer must then
// decode and pass verification.
func TestStationRequestsMatchGolden(t *testing.T) {
	for _, c := range stationCases {
		t.Run(c.name, func(t *testing.T) {
			r := newReplay(t)
			page, err := r.svc.Stations(context.Background(), c.query)
			if err != nil {
				t.Fatalf("Stations: %v", err)
			}
			if len(page.Stations) == 0 {
				t.Error("no rows; every recorded answer of the golden set has some")
			}
			if page.Reference.Name != "Sol" || page.Reference.ID != 10477373803 {
				t.Errorf("reference = %+v, want Sol", page.Reference)
			}
			if n := r.srv.RequestsTo(stationSearchPath); n != 1 {
				t.Errorf("%d searches sent, want 1", n)
			}
		})
	}
}

// TestMissingMappedValueStopsSearch checks, one subtest per value list, that
// a list lacking a string the request needs stops the search with a contract
// error before any search request is sent.
func TestMissingMappedValueStopsSearch(t *testing.T) {
	cases := []struct {
		name    string
		field   listField
		edited  string // the recorded list, minus the string
		missing string
		query   search.StationQuery
	}{
		// The excluded type must be in the list even though it is not sent:
		// renamed, its stations would pass as ordinary ones.
		{"type", fieldType, "type_without_carrier", "Drake-Class Carrier", interstellarFactorsQuery()},
		{"services", fieldServices, "services_without_interstellar_factors", "Interstellar Factors Contact", interstellarFactorsQuery()},
		{"material_trader", fieldMaterialTrader, "material_trader_without_raw", "Raw", rawTraderQuery(0)},
		{"technology_broker", fieldTechnologyBroker, "technology_broker_without_guardian", "Guardian", stationCases[1].query},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newReplay(t)
			r.answerGet(t, stationFieldValuesPath+c.field.name, "", file(200, "field_values/"+c.edited+".json"))

			page, err := r.svc.Stations(context.Background(), c.query)
			ce := asContract(t, err)
			if ce.Source != sourceName {
				t.Errorf("source = %q, want %q", ce.Source, sourceName)
			}
			wantDetail(t, ce, c.missing)
			if len(page.Stations) != 0 {
				t.Errorf("%d rows returned with the error", len(page.Stations))
			}
			if n := r.srv.RequestsTo(stationSearchPath); n != 0 {
				t.Errorf("%d searches sent, want none", n)
			}
		})
	}
}

// TestIgnoredFilterIsCaught serves, for the Interstellar Factors search, the
// answer Spansh gave when the services filter had the wrong shape: it
// ignored the filter and returned unfiltered rows. Through the real decoder
// and search.Service that must be a contract error with no rows.
func TestIgnoredFilterIsCaught(t *testing.T) {
	r := newReplay(t)
	r.answerSearch(t, "interstellar_factors", file(200, "stations/services_filter_ignored.json"))

	page, err := r.svc.Stations(context.Background(), interstellarFactorsQuery())
	ce := asContract(t, err)
	wantDetail(t, ce, string(search.ServiceInterstellarFactors))
	if len(page.Stations) != 0 {
		t.Errorf("%d rows returned with the error", len(page.Stations))
	}
}

// TestUnorderedResultIsCaught serves, for the Interstellar Factors search,
// the answer Spansh gave to an unknown sort key: the right rows, out of
// order. That must be a contract error with no rows.
func TestUnorderedResultIsCaught(t *testing.T) {
	r := newReplay(t)
	r.answerSearch(t, "interstellar_factors", file(200, "stations/unknown_sort_unordered.json"))

	page, err := r.svc.Stations(context.Background(), interstellarFactorsQuery())
	ce := asContract(t, err)
	wantDetail(t, ce, "not in order")
	if len(page.Stations) != 0 {
		t.Errorf("%d rows returned with the error", len(page.Stations))
	}
}

// TestSearchErrors checks how a failed search is reported: a 400 is a
// contract error and is not retried; a 5xx is retried once and then
// reported as unavailable; a 429 is unavailable and is not retried.
func TestSearchErrors(t *testing.T) {
	t.Run("400IsContractError", func(t *testing.T) {
		r := newReplay(t)
		r.answerSearch(t, "raw_trader", file(400, "errors/invalid_request.json"))

		_, err := r.svc.Stations(context.Background(), rawTraderQuery(0))
		ce := asContract(t, err)
		if ce.Source != sourceName {
			t.Errorf("source = %q, want %q", ce.Source, sourceName)
		}
		wantDetail(t, ce, "400")
		if n := r.srv.RequestsTo(stationSearchPath); n != 1 {
			t.Errorf("%d searches sent, want 1: a 4xx is not retried", n)
		}
	})
	t.Run("5xxAfterRetryIsUnavailable", func(t *testing.T) {
		r := newReplay(t)
		r.answerSearch(t, "raw_trader", spanshtest.Answer{Status: 503}, spanshtest.Answer{Status: 502})

		_, err := r.svc.Stations(context.Background(), rawTraderQuery(0))
		ue := asUnavailable(t, err)
		if ue.Source != sourceName || !ue.RetryLater {
			t.Errorf("error = %+v, want spansh, retry later", ue)
		}
		if n := r.srv.RequestsTo(stationSearchPath); n != 2 {
			t.Errorf("%d searches sent, want 2: the attempt and its retry", n)
		}
	})
	t.Run("5xxThenSuccess", func(t *testing.T) {
		r := newReplay(t)
		r.answerSearch(t, "raw_trader", spanshtest.Answer{Status: 500}, file(200, "stations/raw_trader.json"))

		page, err := r.svc.Stations(context.Background(), rawTraderQuery(0))
		if err != nil {
			t.Fatalf("Stations: %v", err)
		}
		if len(page.Stations) == 0 {
			t.Error("no rows after the retry")
		}
	})
	t.Run("429IsUnavailable", func(t *testing.T) {
		r := newReplay(t)
		r.answerSearch(t, "raw_trader", spanshtest.Answer{Status: statusTooManyRequests})

		_, err := r.svc.Stations(context.Background(), rawTraderQuery(0))
		ue := asUnavailable(t, err)
		if !ue.RetryLater {
			t.Error("RetryLater = false; a 429 may succeed later")
		}
		if n := r.srv.RequestsTo(stationSearchPath); n != 1 {
			t.Errorf("%d searches sent, want 1: a 429 is not retried", n)
		}
	})
	t.Run("NoServerIsUnavailable", func(t *testing.T) {
		r := newReplay(t)
		r.srv.Close()

		_, err := r.svc.Stations(context.Background(), rawTraderQuery(0))
		if ue := asUnavailable(t, err); !ue.RetryLater {
			t.Error("RetryLater = false; an outage may end")
		}
	})
	t.Run("ValueListRefusedIsContractError", func(t *testing.T) {
		r := newReplay(t)
		r.answerGet(t, stationFieldValuesPath+fieldType.name, "", spanshtest.Answer{Status: 404})

		_, err := r.svc.Stations(context.Background(), rawTraderQuery(0))
		wantDetail(t, asContract(t, err), "type value list")
		if n := r.srv.RequestsTo(stationSearchPath); n != 0 {
			t.Errorf("%d searches sent, want none", n)
		}
	})
	t.Run("ValueListOfWrongShapeIsContractError", func(t *testing.T) {
		r := newReplay(t)
		// The services list has the combined shape; the type list has not.
		r.answerGet(t, stationFieldValuesPath+fieldType.name, "", file(200, "field_values/services.json"))

		_, err := r.svc.Stations(context.Background(), rawTraderQuery(0))
		wantDetail(t, asContract(t, err), "does not decode")
	})
}

// TestFailureMapping checks how every kind of upstream error is reported.
func TestFailureMapping(t *testing.T) {
	ctxErr := context.DeadlineExceeded
	cases := []struct {
		name       string
		err        error
		want       string // "contract", "unavailable" or "other"
		retryLater bool
	}{
		{"400", &upstream.StatusError{Code: 400}, "contract", false},
		{"404", &upstream.StatusError{Code: 404}, "contract", false},
		{"429", &upstream.StatusError{Code: 429}, "unavailable", true},
		{"500", &upstream.StatusError{Code: 500}, "unavailable", true},
		{"503", &upstream.StatusError{Code: 503}, "unavailable", true},
		{"Network", &upstream.NetworkError{Err: ctxErr}, "unavailable", true},
		{"TooLarge", &upstream.TooLargeError{Limit: 1}, "unavailable", false},
		{"Decode", &upstream.DecodeError{Err: ctxErr}, "contract", false},
		{"Context", context.Canceled, "unavailable", true},
		{"AlreadyContract", contractError("x", nil), "contract", false},
		{"AlreadyUnavailable", unavailable(true, nil), "unavailable", true},
		{"Bug", errFetchPanicked, "other", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := failure("the call", c.err)
			switch e := got.(type) {
			case *search.SourceContractError:
				if c.want != "contract" {
					t.Errorf("got a contract error, want %s", c.want)
				}
				if e.Source != sourceName {
					t.Errorf("source = %q", e.Source)
				}
			case *search.SourceUnavailableError:
				if c.want != "unavailable" {
					t.Errorf("got an unavailable error, want %s", c.want)
				}
				if e.Source != sourceName || e.RetryLater != c.retryLater {
					t.Errorf("error = %+v, want source %q, retry later %t", e, sourceName, c.retryLater)
				}
			default:
				if c.want != "other" || got != c.err {
					t.Errorf("got %v (%T), want %s", got, got, c.want)
				}
			}
		})
	}
	if failure("the call", nil) != nil {
		t.Error("failure(nil) is not nil")
	}
}
