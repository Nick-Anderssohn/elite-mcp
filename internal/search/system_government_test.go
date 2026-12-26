package search_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// TestSystemGovernmentAndEconomy checks the two filters of a system query on
// the system's government and primary economy: read as closed lists, refused
// by their own field, and verified on the domain's value of each row, never
// on the source's word.
func TestSystemGovernmentAndEconomy(t *testing.T) {
	refused := func(t *testing.T, q search.SystemQuery, want search.InvalidQueryError) {
		t.Helper()
		q.ReferenceSystem = "Sol"
		_, err := q.Normalize()
		var iq *search.InvalidQueryError
		if !errors.As(err, &iq) {
			t.Fatalf("Normalize = %v, want *InvalidQueryError", err)
		}
		if *iq != want {
			t.Errorf("error = %+v, want %+v", *iq, want)
		}
	}
	// The query the source receives, and a row that answers it.
	q := systemServiced(t, search.SystemQuery{
		ReferenceSystem:  "Sol",
		Governments:      []search.Government{search.GovernmentCriminal, search.GovernmentPrisonColony},
		PrimaryEconomies: []search.Economy{search.EconomyExtraction, search.EconomyRefinery},
	})
	row := func(government search.Government, governmentWord string, economy search.Economy, economyWord string) search.SystemInfo {
		return search.SystemInfo{
			ID: 1, Name: "Example System", DistanceLY: 5,
			Government: governmentWord, GovernmentValue: government,
			PrimaryEconomy: economyWord, PrimaryEconomyValue: economy,
		}
	}
	verify := func(q search.SystemQuery, rows ...search.SystemInfo) error {
		return search.VerifySystems(q, search.SystemPage{Systems: rows})
	}

	t.Run("repeats_are_dropped", func(t *testing.T) {
		in := search.SystemQuery{
			ReferenceSystem:  "Sol",
			Governments:      []search.Government{search.GovernmentNone, search.GovernmentCriminal, search.GovernmentNone},
			PrimaryEconomies: []search.Economy{search.EconomyHighTech, search.EconomyHighTech, search.EconomyNone},
		}
		n, err := in.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		if want := []search.Government{search.GovernmentNone, search.GovernmentCriminal}; !slices.Equal(n.Governments, want) {
			t.Errorf("Governments = %v, want %v", n.Governments, want)
		}
		if want := []search.Economy{search.EconomyHighTech, search.EconomyNone}; !slices.Equal(n.PrimaryEconomies, want) {
			t.Errorf("PrimaryEconomies = %v, want %v", n.PrimaryEconomies, want)
		}
		n.Governments[0], n.PrimaryEconomies[0] = search.GovernmentFeudal, search.EconomyColony
		if in.Governments[0] != search.GovernmentNone || in.PrimaryEconomies[0] != search.EconomyHighTech {
			t.Error("writing into the normalised lists changed the caller's")
		}
	})
	t.Run("a_station_only_government_is_refused", func(t *testing.T) {
		for _, g := range []search.Government{
			search.GovernmentEngineer, search.GovernmentMegaconstruction, search.GovernmentPrivateOwnership,
		} {
			refused(t, search.SystemQuery{Governments: []search.Government{search.GovernmentCriminal, g}},
				search.InvalidQueryError{Field: "Governments", Problem: search.ProblemNotInSet, Value: string(g)})
			// A station search takes it.
			if _, err := (search.StationQuery{ReferenceSystem: "Sol", Governments: []search.Government{g}}).Normalize(); err != nil {
				t.Errorf("a station search for %s: %v", g, err)
			}
		}
	})
	t.Run("an_unknown_economy_is_refused", func(t *testing.T) {
		for _, e := range []search.Economy{"mining", "Refinery", ""} {
			refused(t, search.SystemQuery{PrimaryEconomies: []search.Economy{search.EconomyRefinery, e}},
				search.InvalidQueryError{Field: "PrimaryEconomies", Problem: search.ProblemNotInSet, Value: string(e)})
		}
	})
	t.Run("any_of_them_passes", func(t *testing.T) {
		if err := verify(q,
			row(search.GovernmentCriminal, "Anarchy", search.EconomyRefinery, "Refinery"),
			row(search.GovernmentPrisonColony, "Prison Colony", search.EconomyExtraction, "Extraction"),
		); err != nil {
			t.Errorf("VerifySystems = %v, want none", err)
		}
	})
	t.Run("another_government_fails", func(t *testing.T) {
		wantBreach(t, verify(q, row(search.GovernmentDemocracy, "Democracy", search.EconomyRefinery, "Refinery")),
			`government "democracy" ("Democracy") is not one of [criminal prison_colony]`)
	})
	t.Run("another_economy_fails", func(t *testing.T) {
		wantBreach(t, verify(q, row(search.GovernmentCriminal, "Anarchy", search.EconomyTourism, "Tourism")),
			`primary economy "tourism" ("Tourism") is not one of [extraction refinery]`)
	})
	t.Run("a_row_with_none_given_fails", func(t *testing.T) {
		// The source gives none, or a word the domain does not know.
		wantBreach(t, verify(q, row("", "", search.EconomyRefinery, "Refinery")), `government "" ("") is not one of`)
		wantBreach(t, verify(q, row(search.GovernmentCriminal, "Anarchy", "", "")), `primary economy "" ("") is not one of`)
		wantBreach(t, verify(q, row("", "Made Up Government", search.EconomyRefinery, "Refinery")),
			`government "" ("Made Up Government") is not one of`)
		// The value none is the source's own word, and no row without one has it.
		none := systemServiced(t, search.SystemQuery{ReferenceSystem: "Sol", Governments: []search.Government{search.GovernmentNone}})
		wantBreach(t, verify(none, row("", "", "", "")), `government "" ("") is not one of [none]`)
		// Without the filters such a row passes.
		if err := verify(systemServiced(t, search.SystemQuery{ReferenceSystem: "Sol"}), row("", "", "", "")); err != nil {
			t.Errorf("a query without the filters: %v", err)
		}
	})
}
