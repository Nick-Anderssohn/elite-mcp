package search_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// The tests of this file cover Service.SystemFactions: every minor faction of
// one system, from the system search kept inside that system. Every faction
// name here is made up.

// solRecord is Sol's row as a system search kept inside Sol answers it:
// factions in the source's order, which is not by influence, each state list
// longer than a search row keeps, and two factions of equal influence.
func solRecord() search.SystemInfo {
	states := func(prefix string, n int) []string {
		var out []string
		for i := range n {
			out = append(out, prefix+" "+string(rune('A'+i)))
		}
		return out
	}
	return search.SystemInfo{
		ID: sol.ID, Name: "Sol", ControllingFaction: "Example Second",
		UpdatedAt: time.Date(2026, 12, 12, 8, 0, 0, 0, time.UTC),
		Factions: []search.FactionPresence{
			{Name: "Example First", State: "None", Influence: 0.1, Government: "Democracy", Allegiance: search.AllegianceFederation},
			{
				Name: "Example Second", State: "Boom", Influence: 0.4, Government: "Corporate", Allegiance: search.AllegianceFederation,
				ActiveStates: states("Active", 5), PendingStates: states("Pending", 4), RecoveringStates: states("Recovering", 3),
			},
			{Name: "Example Third", State: "None", Influence: 0.25},
			{Name: "Example Fourth", State: "War", Influence: 0.25, ActiveStates: []string{"War"}},
		},
	}
}

// factionsSource answers the lookup of Sol and a systems search with page.
func factionsSource(page search.SystemPage) *fakeSource {
	return &fakeSource{systems: []search.System{sol, solati}, systemPage: page}
}

func TestSystemFactions(t *testing.T) {
	ctx := context.Background()

	t.Run("every_faction_by_influence", func(t *testing.T) {
		src := factionsSource(search.SystemPage{Systems: []search.SystemInfo{solRecord()}, Total: 1})
		got, err := search.NewService(src, fixedNow).SystemFactions(ctx, " sol ")
		if err != nil {
			t.Fatal(err)
		}
		if got.System != sol {
			t.Errorf("System = %+v, want %+v", got.System, sol)
		}
		var names []string
		for _, f := range got.Factions {
			names = append(names, f.Name)
		}
		// By influence, the highest first; the two of equal influence in the
		// source's order.
		want := []string{"Example Second", "Example Third", "Example Fourth", "Example First"}
		if !slices.Equal(names, want) {
			t.Errorf("factions = %q, want %q", names, want)
		}
		if want := solRecord().UpdatedAt; !got.UpdatedAt.Equal(want) {
			t.Errorf("UpdatedAt = %v, want the record's %v", got.UpdatedAt, want)
		}
		// One search, kept inside the resolved system, with a page of one
		// row, and one lookup of the name as typed, trimmed.
		wantQ, err := search.SystemQuery{ReferenceSystem: "Sol", ReferenceSystemOnly: true, Limit: 1}.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		if len(src.systemQueries) != 1 || !reflect.DeepEqual(src.systemQueries[0], wantQ) {
			t.Errorf("the source was asked %+v, want only %+v", src.systemQueries, wantQ)
		}
		if !slices.Equal(src.lookups, []string{"sol"}) {
			t.Errorf("lookups = %q, want the one of sol", src.lookups)
		}
		// No faction is looked up or named: the call names none.
		if len(src.factionLooks) != 0 || len(src.systemQueries[0].FactionsPresent) != 0 || src.systemQueries[0].ControllingFaction != "" {
			t.Errorf("a faction reached the source: lookups %q, query %+v", src.factionLooks, src.systemQueries[0])
		}
	})

	t.Run("nothing_is_cut", func(t *testing.T) {
		// More factions than a search row keeps, each with more states in
		// each list than a search row keeps: every one is given whole.
		row := search.SystemInfo{ID: sol.ID, Name: "Sol"}
		long := []string{"A", "B", "C", "D", "E", "F", "G", "H"}
		for i := range 3 * search.MaxFactions * 4 {
			row.Factions = append(row.Factions, search.FactionPresence{
				Name: "Example " + string(rune('A'+i)), State: "None", Influence: float64(i) / 100,
				ActiveStates: slices.Clone(long), PendingStates: slices.Clone(long), RecoveringStates: slices.Clone(long),
			})
		}
		src := factionsSource(search.SystemPage{Systems: []search.SystemInfo{row}, Total: 1})
		got, err := search.NewService(src, fixedNow).SystemFactions(ctx, "Sol")
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Factions) != len(row.Factions) {
			t.Fatalf("%d factions, want every one of the %d", len(got.Factions), len(row.Factions))
		}
		for _, f := range got.Factions {
			for what, list := range map[string][]string{"active": f.ActiveStates, "pending": f.PendingStates, "recovering": f.RecoveringStates} {
				if !slices.Equal(list, long) {
					t.Errorf("%s's %s states = %q, want all %d", f.Name, what, list, len(long))
				}
			}
		}
		// The answer shares no list with the source's row.
		got.Factions[0].ActiveStates[0] = "Changed"
		if slices.ContainsFunc(row.Factions, func(f search.FactionPresence) bool { return f.ActiveStates[0] == "Changed" }) {
			t.Error("the answer shares a state list with the source's row")
		}
	})

	t.Run("controlling_faction", func(t *testing.T) {
		src := factionsSource(search.SystemPage{Systems: []search.SystemInfo{solRecord()}, Total: 1})
		got, err := search.NewService(src, fixedNow).SystemFactions(ctx, "Sol")
		if err != nil {
			t.Fatal(err)
		}
		if got.ControllingFaction != "Example Second" {
			t.Errorf("ControllingFaction = %q, want Example Second", got.ControllingFaction)
		}
		var controls []string
		for _, f := range got.Factions {
			if got.ControlledBy(f) {
				controls = append(controls, f.Name)
			}
		}
		if !slices.Equal(controls, []string{"Example Second"}) {
			t.Errorf("the factions that control = %q, want Example Second alone", controls)
		}
		// A record that names no controlling faction marks none, a nameless
		// faction among them.
		none := search.SystemFactions{Factions: []search.FactionPresence{{Name: ""}, {Name: "Example First"}}}
		for _, f := range none.Factions {
			if none.ControlledBy(f) {
				t.Errorf("%q controls a system with no controlling faction", f.Name)
			}
		}
	})

	t.Run("a_system_with_no_faction", func(t *testing.T) {
		row := search.SystemInfo{ID: sol.ID, Name: "Sol"}
		src := factionsSource(search.SystemPage{Systems: []search.SystemInfo{row}, Total: 1})
		got, err := search.NewService(src, fixedNow).SystemFactions(ctx, "Sol")
		if err != nil {
			t.Fatal(err)
		}
		if got.Factions != nil || got.ControllingFaction != "" || got.System != sol {
			t.Errorf("got %+v, want Sol with no faction", got)
		}
	})

	breaches := []struct {
		name string
		page search.SystemPage
		want string // a part of the breach's detail
	}{
		{"no_row_is_a_breach", search.SystemPage{}, "0 rows for the system"},
		{"another_system_is_a_breach", search.SystemPage{Systems: []search.SystemInfo{{ID: solati.ID, Name: "Solati"}}, Total: 1},
			`only the reference system "Sol" was asked for`},
	}
	for _, c := range breaches {
		t.Run(c.name, func(t *testing.T) {
			src := factionsSource(c.page)
			got, err := search.NewService(src, fixedNow).SystemFactions(ctx, "Sol")
			var ce *search.SourceContractError
			if !errors.As(err, &ce) {
				t.Fatalf("error = %v, want *SourceContractError", err)
			}
			if !strings.Contains(ce.Detail, c.want) {
				t.Errorf("detail = %q, want it to hold %q", ce.Detail, c.want)
			}
			if !reflect.DeepEqual(got, search.SystemFactions{}) {
				t.Errorf("an answer came with the error: %+v", got)
			}
		})
	}
	t.Run("two_rows_is_a_breach", func(t *testing.T) {
		// A source that sends more rows than the page holds breaks the
		// page's limit, which verification checks first.
		page := search.SystemPage{Systems: []search.SystemInfo{solRecord(), solRecord()}, Total: 2}
		_, err := search.NewService(factionsSource(page), fixedNow).SystemFactions(ctx, "Sol")
		var ce *search.SourceContractError
		if !errors.As(err, &ce) {
			t.Fatalf("error = %v, want *SourceContractError", err)
		}
	})

	t.Run("unknown_system", func(t *testing.T) {
		src := factionsSource(search.SystemPage{Systems: []search.SystemInfo{solRecord()}, Total: 1})
		src.systems = []search.System{solati}
		_, err := search.NewService(src, fixedNow).SystemFactions(ctx, "Sool")
		var us *search.UnknownSystemError
		if !errors.As(err, &us) {
			t.Fatalf("error = %v, want *UnknownSystemError", err)
		}
		if us.Field != "System" || us.Name != "Sool" || !slices.Equal(us.Candidates, []string{"Solati"}) {
			t.Errorf("error = %+v, want field System, the name as typed and the lookup's names", us)
		}
		if len(src.systemQueries) != 0 {
			t.Errorf("a search was made: %+v", src.systemQueries)
		}
	})

	t.Run("blank_system", func(t *testing.T) {
		for _, name := range []string{"", "   ", "\t\n"} {
			src := factionsSource(search.SystemPage{Systems: []search.SystemInfo{solRecord()}, Total: 1})
			_, err := search.NewService(src, fixedNow).SystemFactions(ctx, name)
			var iq *search.InvalidQueryError
			if !errors.As(err, &iq) {
				t.Fatalf("%q: error = %v, want *InvalidQueryError", name, err)
			}
			if iq.Field != "System" || iq.Problem != search.ProblemMissing || iq.Value != name {
				t.Errorf("%q: error = %+v, want System missing, with the value as given", name, iq)
			}
			if len(src.calls) != 0 {
				t.Errorf("%q: the source was called: %q", name, src.calls)
			}
		}
	})

	t.Run("the_sources_errors", func(t *testing.T) {
		unavailable := &search.SourceUnavailableError{Source: "fake", RetryLater: true}
		for name, src := range map[string]*fakeSource{
			"lookup": {systemsErr: unavailable},
			"search": {systems: []search.System{sol}, systemSearchErr: unavailable},
		} {
			_, err := search.NewService(src, fixedNow).SystemFactions(ctx, "Sol")
			if !errors.Is(err, unavailable) {
				t.Errorf("%s: error = %v, want the source's own", name, err)
			}
		}
	})
}
