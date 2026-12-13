package search_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// noteSearch is one kind of search whose page carries notes: run asks a
// Service over a source whose page holds notes, and with breach a row that
// breaks the query too, and returns the page's notes, whether the page is
// the zero page, and the error.
type noteSearch struct {
	name string
	run  func(t *testing.T, notes []search.UnmappedNote, breach bool) ([]search.UnmappedNote, bool, error)
}

var noteSearches = []noteSearch{
	{"stations", func(t *testing.T, notes []search.UnmappedNote, breach bool) ([]search.UnmappedNote, bool, error) {
		page := search.StationPage{Unmapped: notes}
		q := search.StationQuery{ReferenceSystem: "Sol", Governments: []search.Government{search.GovernmentCriminal}}
		if breach {
			page.Stations = []search.Station{filteredRow(1, 1)}
			page.Stations[0].Government = search.GovernmentFeudal
		}
		p, err := search.NewService(filterSource(page), fixedNow).Stations(context.Background(), q)
		return p.Unmapped, reflect.DeepEqual(p, search.StationPage{}), err
	}},
	{"systems", func(t *testing.T, notes []search.UnmappedNote, breach bool) ([]search.UnmappedNote, bool, error) {
		page := search.SystemPage{Unmapped: notes}
		q := search.SystemQuery{ReferenceSystem: "Sol", MaxDistanceLY: 10, Securities: []search.Security{search.SecurityHigh}}
		if breach {
			page.Systems = []search.SystemInfo{strictSystem(1, 20)}
		}
		p, err := search.NewService(systemSource(page), fixedNow).Systems(context.Background(), q)
		return p.Unmapped, reflect.DeepEqual(p, search.SystemPage{}), err
	}},
	{"bodies", func(t *testing.T, notes []search.UnmappedNote, breach bool) ([]search.UnmappedNote, bool, error) {
		page := search.BodyPage{Unmapped: notes}
		q := search.BodyQuery{ReferenceSystem: "Sol", MaxDistanceLY: 10, SystemPowerStates: []search.PowerState{search.PowerStateFortified}}
		if breach {
			page.Bodies = []search.Body{strictBody(1, 20)}
		}
		p, err := search.NewService(bodySource(page), fixedNow).Bodies(context.Background(), q)
		return p.Unmapped, reflect.DeepEqual(p, search.BodyPage{}), err
	}},
}

// madeUp returns n made-up values of a list, each starting with Made Up.
func madeUp(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = "Made Up " + string(rune('A'+i))
	}
	return out
}

func TestUnmappedNotes(t *testing.T) {
	// each runs check on every kind of search, with a fresh copy of notes,
	// and holds that the source's notes are not changed.
	each := func(t *testing.T, notes func() []search.UnmappedNote, check func(t *testing.T, got []search.UnmappedNote)) {
		t.Helper()
		for _, s := range noteSearches {
			t.Run(s.name, func(t *testing.T) {
				given := notes()
				got, _, err := s.run(t, given, false)
				if err != nil {
					t.Fatal(err)
				}
				check(t, got)
				if !reflect.DeepEqual(given, notes()) {
					t.Errorf("the source's notes changed to %+v", given)
				}
			})
		}
	}

	t.Run("carried_through_verification", func(t *testing.T) {
		notes := func() []search.UnmappedNote {
			return []search.UnmappedNote{
				{Field: "Allegiances", List: "allegiance", Values: []string{"Made Up Allegiance"}},
				{Field: "Securities", List: "security", Values: []string{"$GALAXY_MAP_SECURITY_made_up;", "Made Up Security"}, Omitted: 1},
				{Field: "PledgeRole", List: "power_state", Values: madeUp(5)},
			}
		}
		each(t, notes, func(t *testing.T, got []search.UnmappedNote) {
			if !reflect.DeepEqual(got, notes()) {
				t.Errorf("notes =\n%+v\nwant, unchanged and in order,\n%+v", got, notes())
			}
		})
	})
	t.Run("at_most_five_values", func(t *testing.T) {
		notes := func() []search.UnmappedNote {
			return []search.UnmappedNote{{Field: "Governments", List: "government", Values: madeUp(8), Omitted: 2}}
		}
		each(t, notes, func(t *testing.T, got []search.UnmappedNote) {
			want := []search.UnmappedNote{{Field: "Governments", List: "government", Values: madeUp(search.MaxUnmappedValues), Omitted: 5}}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("notes = %+v, want %+v", got, want)
			}
		})
		if search.MaxUnmappedValues != 5 || search.MaxUnmappedValueChars != 64 {
			t.Errorf("bounds = %d values of %d characters, want 5 of 64", search.MaxUnmappedValues, search.MaxUnmappedValueChars)
		}
	})
	t.Run("long_values_left_out_and_counted", func(t *testing.T) {
		atBound := "Made Up " + strings.Repeat("é", search.MaxUnmappedValueChars-len("Made Up "))
		tooLong := "Made Up " + strings.Repeat("x", search.MaxUnmappedValueChars-len("Made Up ")+1)
		notes := func() []search.UnmappedNote {
			return []search.UnmappedNote{
				{Field: "MaterialTraders", List: "material_trader", Values: []string{
					tooLong, "Made Up A", atBound, tooLong, "Made Up B", "Made Up C", "Made Up D", "Made Up E",
				}},
				{Field: "TechBrokers", List: "technology_broker", Values: []string{tooLong, tooLong + "y"}, Omitted: 1},
			}
		}
		each(t, notes, func(t *testing.T, got []search.UnmappedNote) {
			want := []search.UnmappedNote{
				{Field: "MaterialTraders", List: "material_trader", Values: []string{
					"Made Up A", atBound, "Made Up B", "Made Up C", "Made Up D",
				}, Omitted: 3},
				// A note none of whose values is kept stays, counting them all.
				{Field: "TechBrokers", List: "technology_broker", Omitted: 3},
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("notes =\n%+v\nwant\n%+v", got, want)
			}
		})
	})
	t.Run("none_from_the_source_is_none", func(t *testing.T) {
		for name, notes := range map[string]func() []search.UnmappedNote{
			"nil":   func() []search.UnmappedNote { return nil },
			"empty": func() []search.UnmappedNote { return []search.UnmappedNote{} },
		} {
			t.Run(name, func(t *testing.T) {
				each(t, notes, func(t *testing.T, got []search.UnmappedNote) {
					if got != nil {
						t.Errorf("notes = %#v, want nil", got)
					}
				})
			})
		}
	})
	t.Run("an_error_page_has_none", func(t *testing.T) {
		notes := []search.UnmappedNote{{Field: "Securities", List: "security", Values: madeUp(1)}}
		for _, s := range noteSearches {
			t.Run(s.name, func(t *testing.T) {
				got, zero, err := s.run(t, slices.Clone(notes), true)
				var ce *search.SourceContractError
				if !errors.As(err, &ce) {
					t.Fatalf("error = %v, want *SourceContractError", err)
				}
				if got != nil || !zero {
					t.Errorf("notes = %+v, page zero %t; want an empty page with none", got, zero)
				}
			})
		}
	})
}
