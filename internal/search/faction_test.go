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

// The tests of this file cover the minor factions a search names: how a
// faction's name is resolved to the source's spellings, the limits on how
// many a query names, and the check that a row answers them.

// factionRow is a system row at distance, controlled by controlling, that
// lists the factions named, each in the state None.
func factionRow(id uint64, distance float64, controlling string, factions ...string) search.SystemInfo {
	row := search.SystemInfo{ID: id, Name: "System " + string(rune('A'+id%26)), DistanceLY: distance, ControllingFaction: controlling}
	for _, f := range factions {
		row.Factions = append(row.Factions, search.FactionPresence{Name: f, State: "None", Influence: 0.1})
	}
	return row
}

// factionPage is a page of rows.
func factionPage(rows ...search.SystemInfo) search.SystemPage {
	return search.SystemPage{Systems: rows, Total: len(rows)}
}

// factionSource answers a systems search from Sol with page, and a faction
// name lookup for each key of lookups with its names.
func factionSource(page search.SystemPage, lookups map[string][]string) *fakeSource {
	src := systemSource(page)
	src.factionNames = lookups
	return src
}

// isListedSearch reports whether q is the search a faction's name typed as
// is stands in for: a page of one row from Sol, where a faction named
// exactly name is present, and nothing else.
func isListedSearch(q search.SystemQuery, name string) bool {
	want, err := search.SystemQuery{ReferenceSystem: "Sol", FactionsPresent: []string{name}, Limit: 1}.Normalize()
	return err == nil && reflect.DeepEqual(q, want)
}

// sentFactions returns the factions the one search handed to the source
// names, each with its spellings: the present ones in order, then the
// controlling one under the key "controlling".
func sentFactions(t *testing.T, src *fakeSource) map[string][]string {
	t.Helper()
	if len(src.systemQueries) == 0 {
		t.Fatal("no search reached the source")
	}
	q := src.systemQueries[len(src.systemQueries)-1]
	out := map[string][]string{}
	for _, name := range q.FactionsPresent {
		out[name] = q.SearchedFactionNames(name)
	}
	if q.ControllingFaction != "" {
		out["controlling"] = q.SearchedFactionNames(q.ControllingFaction)
	}
	return out
}

func TestFactionNameResolution(t *testing.T) {
	ctx := context.Background()
	present := func(names ...string) search.SystemQuery {
		return search.SystemQuery{ReferenceSystem: "Sol", FactionsPresent: names}
	}

	t.Run("a_lookup_name_matches", func(t *testing.T) {
		// The lookup's first name is not taken on trust: the one that
		// matches the typed name is.
		src := factionSource(factionPage(factionRow(1, 0, "Mother Gaia", "Mother Gaia")),
			map[string][]string{"mother gaia": {"Independent Fleet of Mothership", "Mother Gaia"}})
		q := present(" mother gaia ")
		before := slices.Clone(q.FactionsPresent)
		p, err := search.NewService(src, fixedNow).Systems(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"FindSystems", "FindFactionNames", "Systems"}; !slices.Equal(src.calls, want) {
			t.Errorf("calls = %q, want %q", src.calls, want)
		}
		if !slices.Equal(src.factionLooks, []string{"mother gaia"}) {
			t.Errorf("lookups = %q, want the name as typed, trimmed", src.factionLooks)
		}
		if got, want := sentFactions(t, src), map[string][]string{"Mother Gaia": {"Mother Gaia"}}; !reflect.DeepEqual(got, want) {
			t.Errorf("source searched for %q, want %q", got, want)
		}
		if len(p.Systems) != 1 {
			t.Errorf("rows = %+v, want the one system", p.Systems)
		}
		if !slices.Equal(q.FactionsPresent, before) || q.FactionSpellings != nil {
			t.Errorf("the caller's query changed to %+v", q)
		}
	})

	t.Run("every_spelling_is_searched", func(t *testing.T) {
		// Every spelling the lookup gives that matches, in its order, and no
		// name it did not give; one search, whatever the spellings. The row
		// lists the last spelling: verification takes any.
		lookup := []string{"EXAMPLE UNION", "Example Union Party", "Example Union", "example-union", "EXAMPLE UNION"}
		src := factionSource(factionPage(factionRow(1, 0, "x", "example-union")),
			map[string][]string{"example union": lookup})
		if _, err := search.NewService(src, fixedNow).Systems(ctx, present("example union")); err != nil {
			t.Fatal(err)
		}
		want := []string{"EXAMPLE UNION", "Example Union", "example-union"}
		if got := sentFactions(t, src); !reflect.DeepEqual(got, map[string][]string{"EXAMPLE UNION": want}) {
			t.Errorf("source searched for %q, want the one faction in the spellings %q", got, want)
		}
		if n := len(src.systemQueries); n != 1 {
			t.Errorf("%d searches, want one", n)
		}
	})

	t.Run("typed_exactly_comes_first", func(t *testing.T) {
		src := factionSource(factionPage(factionRow(1, 0, "x", "Example Union")),
			map[string][]string{"Example Union": {"EXAMPLE UNION", "example union", "Example Union"}})
		if _, err := search.NewService(src, fixedNow).Systems(ctx, present("Example Union")); err != nil {
			t.Fatal(err)
		}
		want := []string{"Example Union", "EXAMPLE UNION", "example union"}
		if got := sentFactions(t, src); !reflect.DeepEqual(got, map[string][]string{"Example Union": want}) {
			t.Errorf("source searched for %q, want %q, the one typed exactly first", got, want)
		}
	})

	t.Run("no_final_s_and_no_abbreviation", func(t *testing.T) {
		// A final "s" is not dropped, and no abbreviation is written out,
		// even by a service that writes out a module's: the name is unknown.
		asked := 0
		writeOut := func(name string) (string, bool) {
			asked++
			return "Mother Gaia", true
		}
		for _, given := range []string{"Mother Gaias", "MG"} {
			src := factionSource(factionPage(), map[string][]string{given: {"Mother Gaia"}})
			_, err := search.NewService(src, fixedNow, search.WithModuleAbbreviations(writeOut)).Systems(ctx, present(given))
			var un *search.UnknownNameError
			if !errors.As(err, &un) || un.Vocabulary != search.VocabFaction || un.Name != given {
				t.Errorf("%q: error = %v, want an unknown faction", given, err)
			}
			if len(src.systemQueries) != 1 || !isListedSearch(src.systemQueries[0], given) {
				t.Errorf("%q: searches = %+v, want only the search for the name as typed", given, src.systemQueries)
			}
		}
		if asked != 0 {
			t.Errorf("the abbreviations were written out %d times, want never", asked)
		}
	})

	t.Run("typed_exactly_when_the_lookup_lacks_it", func(t *testing.T) {
		// The lookup's list was cut short and does not hold the name. A
		// search for a system where a faction named exactly so is present,
		// one row from the reference system, finds one: the name is searched
		// for as typed.
		const given = "Example Faction of Many Long Words"
		src := factionSource(search.SystemPage{}, map[string][]string{given: {"Example Faction", "Example Words"}})
		src.systemPageFor = func(q search.SystemQuery) search.SystemPage {
			return factionPage(factionRow(1, 3, "x", "Example Faction", given))
		}
		p, err := search.NewService(src, fixedNow).Systems(ctx, present(given))
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"FindSystems", "FindFactionNames", "Systems", "Systems"}; !slices.Equal(src.calls, want) {
			t.Errorf("calls = %q, want %q", src.calls, want)
		}
		if !isListedSearch(src.systemQueries[0], given) {
			t.Errorf("first search = %+v, want a page of one row from Sol with %q present", src.systemQueries[0], given)
		}
		if got := sentFactions(t, src); !reflect.DeepEqual(got, map[string][]string{given: {given}}) {
			t.Errorf("source searched for %q, want the name as typed", got)
		}
		if len(p.Systems) != 1 {
			t.Errorf("rows = %+v, want the one system", p.Systems)
		}

		// A row that does not list the faction proves the source ignored the
		// filter: that is a breach, not a faction found or one refused.
		src = factionSource(factionPage(factionRow(1, 3, "x", "Example Faction")), map[string][]string{given: nil})
		_, err = search.NewService(src, fixedNow).Systems(ctx, present(given))
		var ce *search.SourceContractError
		if !errors.As(err, &ce) {
			t.Fatalf("error = %v, want *SourceContractError", err)
		}
		if len(src.systemQueries) != 1 {
			t.Errorf("%d searches, want only the one that broke", len(src.systemQueries))
		}
	})

	t.Run("unknown_is_refused", func(t *testing.T) {
		src := factionSource(factionPage(), map[string][]string{"Mother Gaya": {"Mother Gaia", "Independent Fleet of Mothership"}})
		p, err := search.NewService(src, fixedNow).Systems(ctx, present("Mother Gaya"))
		var un *search.UnknownNameError
		if !errors.As(err, &un) {
			t.Fatalf("error = %v, want *UnknownNameError", err)
		}
		var many *search.UnknownNamesError
		if errors.As(err, &many) {
			t.Error("an unknown faction is wrapped with the unknown names of a list; it is returned alone")
		}
		want := search.UnknownNameError{Vocabulary: search.VocabFaction, Name: "Mother Gaya", Suggestions: []string{"Mother Gaia"}}
		if !reflect.DeepEqual(*un, want) {
			t.Errorf("error = %+v, want %+v", *un, want)
		}
		if string(search.VocabFaction) != "minor faction" {
			t.Errorf("VocabFaction = %q, want %q", search.VocabFaction, "minor faction")
		}
		if len(src.systemQueries) != 1 || !isListedSearch(src.systemQueries[0], "Mother Gaya") {
			t.Errorf("searches = %+v, want only the search for the name as typed", src.systemQueries)
		}
		if !reflect.DeepEqual(p, search.SystemPage{}) {
			t.Errorf("page = %+v, want empty", p)
		}
	})

	t.Run("closest_names_by_letters_then_words", func(t *testing.T) {
		suggested := func(t *testing.T, given string, lookup []string) []string {
			t.Helper()
			src := factionSource(factionPage(), map[string][]string{given: lookup})
			_, err := search.NewService(src, fixedNow).Systems(ctx, present(given))
			var un *search.UnknownNameError
			if !errors.As(err, &un) {
				t.Fatalf("error = %v, want *UnknownNameError", err)
			}
			if un.Listed != nil || un.ListSize != 0 {
				t.Errorf("Listed = %q, ListSize = %d; a faction's name has no list", un.Listed, un.ListSize)
			}
			return un.Suggestions
		}
		// By letters, MotherGaya Inc holds the typed name and Mother Gaia is
		// one letter from it; by words, Mother Gaia and Gaya Workers Union
		// share one. Letters come first, then words, each name once.
		got := suggested(t, "Mother Gaya", []string{"Gaya Workers Union", "MotherGaya Inc", "Unrelated Party", "Mother Gaia"})
		if want := []string{"MotherGaya Inc", "Mother Gaia", "Gaya Workers Union"}; !slices.Equal(got, want) {
			t.Errorf("suggestions = %q, want %q", got, want)
		}
		// At most MaxSuggestions.
		got = suggested(t, "Gaya", []string{"Gaya One", "Gaya Two", "Gaya Three", "Gaya Four", "Gaya Five", "Gaya Six", "Gaya Seven"})
		if len(got) != search.MaxSuggestions {
			t.Errorf("%d suggestions %q, want %d", len(got), got, search.MaxSuggestions)
		}
		// None when the lookup gives none.
		if got = suggested(t, "Zzzqqqx", nil); len(got) != 0 {
			t.Errorf("suggestions = %q, want none", got)
		}
	})

	t.Run("list_names_are_refused_first", func(t *testing.T) {
		// The names of Spansh's lists are resolved and refused together
		// before any faction is looked up.
		src := factionSource(factionPage(), map[string][]string{"Mother Gaya": {"Mother Gaia"}})
		q := present("Mother Gaya")
		q.FactionStates = []string{"Boomx"}
		_, err := search.NewService(src, fixedNow).Systems(ctx, q)
		var many *search.UnknownNamesError
		if !errors.As(err, &many) || len(many.Names) != 1 || many.Names[0].Vocabulary != search.VocabFactionState {
			t.Fatalf("error = %v, want the unknown faction state alone", err)
		}
		if slices.Contains(src.calls, "FindFactionNames") || slices.Contains(src.calls, "Systems") {
			t.Errorf("calls = %q, want no faction lookup and no search", src.calls)
		}
	})

	t.Run("the_first_unknown_faction_ends_the_call", func(t *testing.T) {
		lookups := map[string][]string{"Mother Gaia": {"Mother Gaia"}}
		// Present before controlling, each in order; the first unknown name
		// ends the call before a later name is looked up.
		for _, tc := range []struct {
			name  string
			q     search.SystemQuery
			looks []string
		}{
			{"first_present", search.SystemQuery{ReferenceSystem: "Sol", FactionsPresent: []string{"Zzzqqqx", "Mother Gaia"}},
				[]string{"Zzzqqqx"}},
			{"controlling_after_present", search.SystemQuery{ReferenceSystem: "Sol", FactionsPresent: []string{"Mother Gaia"},
				ControllingFaction: "Zzzqqqx"}, []string{"Mother Gaia", "Zzzqqqx"}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				src := factionSource(factionPage(), lookups)
				_, err := search.NewService(src, fixedNow).Systems(ctx, tc.q)
				var un *search.UnknownNameError
				if !errors.As(err, &un) || un.Name != "Zzzqqqx" {
					t.Fatalf("error = %v, want the unknown faction Zzzqqqx", err)
				}
				if !slices.Equal(src.factionLooks, tc.looks) {
					t.Errorf("lookups = %q, want %q", src.factionLooks, tc.looks)
				}
				if len(src.systemQueries) != 1 || !isListedSearch(src.systemQueries[0], "Zzzqqqx") {
					t.Errorf("searches = %+v, want only the search for the unknown name as typed", src.systemQueries)
				}
			})
		}
	})

	t.Run("no_lookup_without_a_faction", func(t *testing.T) {
		src := factionSource(factionPage(), nil)
		if _, err := search.NewService(src, fixedNow).Systems(ctx, search.SystemQuery{ReferenceSystem: "Sol", FactionStates: []string{"Boom"}}); err != nil {
			t.Fatal(err)
		}
		src.page = goodPage()
		if _, err := search.NewService(src, fixedNow).Stations(ctx, search.StationQuery{ReferenceSystem: "Sol"}); err != nil {
			t.Fatal(err)
		}
		if slices.Contains(src.calls, "FindFactionNames") {
			t.Errorf("calls = %q, want no faction lookup", src.calls)
		}
		for _, q := range src.systemQueries {
			if q.FactionSpellings != nil {
				t.Errorf("the query handed on holds the spellings %q", q.FactionSpellings)
			}
		}
	})

	t.Run("a_failing_lookup_is_the_sources_error", func(t *testing.T) {
		cause := &search.SourceUnavailableError{Source: "test", RetryLater: true, Err: errors.New("timeout")}
		src := factionSource(factionPage(), nil)
		src.factionNamesErr = cause
		p, err := search.NewService(src, fixedNow).Systems(ctx, present("Mother Gaia"))
		if !errors.Is(err, cause) {
			t.Errorf("error = %v, want the source's own", err)
		}
		if slices.Contains(src.calls, "Systems") || !reflect.DeepEqual(p, search.SystemPage{}) {
			t.Errorf("calls = %q, page = %+v; want no search and an empty page", src.calls, p)
		}
		// So is the error of the search a name typed as is stands in for.
		src = factionSource(factionPage(), map[string][]string{"Mother Gaia": nil})
		src.systemSearchErr = cause
		if _, err := search.NewService(src, fixedNow).Systems(ctx, present("Mother Gaia")); !errors.Is(err, cause) {
			t.Errorf("error = %v, want the source's own", err)
		}
		if len(src.systemQueries) != 1 {
			t.Errorf("%d searches, want only the one that failed", len(src.systemQueries))
		}
	})
}

func TestSystemsByFaction(t *testing.T) {
	ctx := context.Background()
	lookups := map[string][]string{
		"Mother Gaia": {"Mother Gaia"}, "MOTHER GAIA": {"Mother Gaia"}, "mother gaia": {"Mother Gaia"},
		"Sol Workers' Party": {"Sol Workers' Party"}, "sol workers' party": {"Sol Workers' Party"},
		"Sol Constitution Party": {"Sol Constitution Party"},
	}
	both := factionRow(1, 0, "Mother Gaia", "Mother Gaia", "Sol Workers' Party", "Sol Constitution Party")
	run := func(t *testing.T, q search.SystemQuery) (*fakeSource, error) {
		t.Helper()
		src := factionSource(factionPage(both), lookups)
		_, err := search.NewService(src, fixedNow).Systems(ctx, q)
		return src, err
	}
	refused := func(t *testing.T, src *fakeSource, err error, field string, p search.Problem, value string) {
		t.Helper()
		var iq *search.InvalidQueryError
		if !errors.As(err, &iq) {
			t.Fatalf("error = %v, want *InvalidQueryError", err)
		}
		if *iq != (search.InvalidQueryError{Field: field, Problem: p, Value: value}) {
			t.Errorf("error = %+v, want %s %s %q", *iq, field, p, value)
		}
		if len(src.calls) != 0 {
			t.Errorf("calls = %q, want none", src.calls)
		}
	}

	t.Run("two_named", func(t *testing.T) {
		src, err := run(t, search.SystemQuery{ReferenceSystem: "Sol", FactionsPresent: []string{"Mother Gaia", "Sol Workers' Party"}})
		if err != nil {
			t.Fatal(err)
		}
		want := map[string][]string{"Mother Gaia": {"Mother Gaia"}, "Sol Workers' Party": {"Sol Workers' Party"}}
		if got := sentFactions(t, src); !reflect.DeepEqual(got, want) {
			t.Errorf("source searched for %q, want %q", got, want)
		}
		if search.MaxFactions != 2 {
			t.Errorf("MaxFactions = %d, want 2", search.MaxFactions)
		}
	})
	t.Run("three_named_is_refused", func(t *testing.T) {
		src, err := run(t, search.SystemQuery{ReferenceSystem: "Sol",
			FactionsPresent: []string{"Mother Gaia", "Sol Workers' Party", "Sol Constitution Party"}})
		refused(t, src, err, "FactionsPresent", search.ProblemAboveJointMax, "3")
	})
	t.Run("controlling_counts_among_them", func(t *testing.T) {
		src, err := run(t, search.SystemQuery{ReferenceSystem: "Sol",
			FactionsPresent: []string{"Mother Gaia", "Sol Workers' Party"}, ControllingFaction: "Sol Constitution Party"})
		refused(t, src, err, "FactionsPresent", search.ProblemAboveJointMax, "3")
		// One present and one in control, or one faction named both ways,
		// are within the limit.
		for _, q := range []search.SystemQuery{
			{ReferenceSystem: "Sol", FactionsPresent: []string{"Sol Workers' Party"}, ControllingFaction: "Mother Gaia"},
			{ReferenceSystem: "Sol", FactionsPresent: []string{"Mother Gaia", "Sol Workers' Party"}, ControllingFaction: "Mother Gaia"},
		} {
			if _, err := run(t, q); err != nil {
				t.Errorf("%+v: %v", q, err)
			}
		}
	})
	t.Run("other_capitals_count_once", func(t *testing.T) {
		// Two names that differ only in case count once, and as both resolve
		// to one faction it is asked for once.
		src, err := run(t, search.SystemQuery{ReferenceSystem: "Sol",
			FactionsPresent: []string{"Sol Workers' Party", "sol workers' party"}, ControllingFaction: "Mother Gaia"})
		if err != nil {
			t.Fatal(err)
		}
		want := map[string][]string{"Sol Workers' Party": {"Sol Workers' Party"}, "controlling": {"Mother Gaia"}}
		if got := sentFactions(t, src); !reflect.DeepEqual(got, want) {
			t.Errorf("source searched for %q, want %q", got, want)
		}
		if got := src.systemQueries[0].FactionsPresent; !slices.Equal(got, []string{"Sol Workers' Party"}) {
			t.Errorf("present = %q, want the one faction once", got)
		}
	})
	t.Run("blank_name_is_refused", func(t *testing.T) {
		src, err := run(t, search.SystemQuery{ReferenceSystem: "Sol", FactionsPresent: []string{"Mother Gaia", "  "}})
		refused(t, src, err, "FactionsPresent", search.ProblemMissing, "  ")
	})
	t.Run("blank_controlling_faction_means_none", func(t *testing.T) {
		src, err := run(t, search.SystemQuery{ReferenceSystem: "Sol", ControllingFaction: " \t "})
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(src.calls, "FindFactionNames") {
			t.Errorf("calls = %q, want no faction lookup", src.calls)
		}
		if q := src.systemQueries[0]; q.ControllingFaction != "" || q.FactionSpellings != nil {
			t.Errorf("query handed on = %+v, want no faction", q)
		}
	})
	t.Run("handed_to_the_source_in_spanshs_spelling", func(t *testing.T) {
		q := search.SystemQuery{ReferenceSystem: "Sol", FactionsPresent: []string{"mother gaia"}, ControllingFaction: "MOTHER GAIA",
			// Spellings a query brings with it are never searched for.
			FactionSpellings: search.FactionSpellings{"mother gaia": {"Made Up"}, "Mother Gaia": {"Made Up"}}}
		src, err := run(t, q)
		if err != nil {
			t.Fatal(err)
		}
		sent := src.systemQueries[0]
		if !slices.Equal(sent.FactionsPresent, []string{"Mother Gaia"}) || sent.ControllingFaction != "Mother Gaia" {
			t.Errorf("present %q, controlling %q; want Spansh's spelling of each", sent.FactionsPresent, sent.ControllingFaction)
		}
		want := search.FactionSpellings{"Mother Gaia": {"Mother Gaia"}}
		if !reflect.DeepEqual(sent.FactionSpellings, want) {
			t.Errorf("spellings = %q, want %q", sent.FactionSpellings, want)
		}
		if !slices.Equal(q.FactionsPresent, []string{"mother gaia"}) || q.ControllingFaction != "MOTHER GAIA" ||
			!slices.Equal(q.FactionSpellings["mother gaia"], []string{"Made Up"}) {
			t.Errorf("the caller's query changed to %+v", q)
		}
	})
}

func TestVerifySystemsByFaction(t *testing.T) {
	query := func(t *testing.T, q search.SystemQuery) search.SystemQuery {
		t.Helper()
		n, err := q.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	breach := func(t *testing.T, q search.SystemQuery, row search.SystemInfo, part string) {
		t.Helper()
		err := search.VerifySystems(q, factionPage(row))
		var ce *search.SourceContractError
		if !errors.As(err, &ce) {
			t.Fatalf("error = %v, want *SourceContractError", err)
		}
		if !strings.Contains(ce.Detail, part) {
			t.Errorf("detail = %q, want it to name %q", ce.Detail, part)
		}
	}
	q := query(t, search.SystemQuery{ReferenceSystem: "Sol",
		FactionsPresent: []string{"Mother Gaia", "Sol Workers' Party"}, ControllingFaction: "Mother Gaia"})

	t.Run("present_listed", func(t *testing.T) {
		row := factionRow(1, 0, "Mother Gaia", "Sol Constitution Party", "Sol Workers' Party", "Mother Gaia")
		if err := search.VerifySystems(q, factionPage(row)); err != nil {
			t.Errorf("a row that lists every faction asked for, and is controlled by the one asked for: %v", err)
		}
	})
	t.Run("present_missing_is_a_breach", func(t *testing.T) {
		breach(t, q, factionRow(1, 0, "Mother Gaia", "Mother Gaia", "Sol Constitution Party"), "Sol Workers' Party")
		breach(t, q, factionRow(1, 0, "Mother Gaia"), "faction named")
	})
	t.Run("controlling_other_is_a_breach", func(t *testing.T) {
		breach(t, q, factionRow(1, 0, "Sol Workers' Party", "Mother Gaia", "Sol Workers' Party"), "controlled by")
		breach(t, q, factionRow(1, 0, "", "Mother Gaia", "Sol Workers' Party"), "controlled by")
	})
	t.Run("any_spelling_answers", func(t *testing.T) {
		spelt := query(t, search.SystemQuery{ReferenceSystem: "Sol",
			FactionsPresent: []string{"Example Union"}, ControllingFaction: "Example Union",
			FactionSpellings: search.FactionSpellings{"Example Union": {"Example Union", "EXAMPLE UNION"}}})
		for _, name := range []string{"Example Union", "EXAMPLE UNION"} {
			if err := search.VerifySystems(spelt, factionPage(factionRow(1, 0, name, name))); err != nil {
				t.Errorf("a row that names the faction %q: %v", name, err)
			}
		}
		breach(t, spelt, factionRow(1, 0, "example union", "example union"), "one of")
	})
}

func TestStationsByControllingFaction(t *testing.T) {
	ctx := context.Background()
	controlled := func(by ...string) search.StationPage {
		p := goodPage()
		for i := range p.Stations {
			p.Stations[i].ControllingFaction = by[i%len(by)]
		}
		return p
	}

	t.Run("resolved_and_handed_on", func(t *testing.T) {
		src := factionSource(factionPage(), map[string][]string{"mother gaia": {"Independent Fleet of Mothership", "Mother Gaia"}})
		src.page = controlled("Mother Gaia")
		q := search.StationQuery{ReferenceSystem: "Sol", ControllingFaction: " mother gaia "}
		p, err := search.NewService(src, fixedNow).Stations(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"FindSystems", "FindFactionNames", "Stations"}; !slices.Equal(src.calls, want) {
			t.Errorf("calls = %q, want %q", src.calls, want)
		}
		sent := src.queries[0]
		if sent.ControllingFaction != "Mother Gaia" || !slices.Equal(sent.SearchedFactionNames(sent.ControllingFaction), []string{"Mother Gaia"}) {
			t.Errorf("source searched for the faction %q (%q), want Mother Gaia", sent.ControllingFaction, sent.FactionSpellings)
		}
		if len(p.Stations) != 2 || q.ControllingFaction != " mother gaia " || q.FactionSpellings != nil {
			t.Errorf("rows = %+v, caller's query = %+v", p.Stations, q)
		}
	})
	t.Run("another_controller_is_a_breach", func(t *testing.T) {
		src := factionSource(factionPage(), map[string][]string{"Mother Gaia": {"Mother Gaia"}})
		src.page = controlled("Mother Gaia", "FleetCarrier")
		p, err := search.NewService(src, fixedNow).Stations(ctx, search.StationQuery{ReferenceSystem: "Sol", ControllingFaction: "Mother Gaia"})
		var ce *search.SourceContractError
		if !errors.As(err, &ce) || !strings.Contains(ce.Detail, "FleetCarrier") {
			t.Fatalf("error = %v, want a breach naming what controls the row", err)
		}
		if !reflect.DeepEqual(p, search.StationPage{}) {
			t.Errorf("page = %+v, want empty", p)
		}
	})
	t.Run("unknown_is_refused", func(t *testing.T) {
		// The lookup is the systems search's, and so is the search a name
		// typed as is stands in for: from the station search's reference
		// system.
		src := factionSource(factionPage(), map[string][]string{"FleetCarrier": {"Fleet Carrier Owners Union"}})
		src.page = controlled("FleetCarrier")
		p, err := search.NewService(src, fixedNow).Stations(ctx, search.StationQuery{ReferenceSystem: "Sol", ControllingFaction: "FleetCarrier"})
		var un *search.UnknownNameError
		if !errors.As(err, &un) || un.Vocabulary != search.VocabFaction || un.Name != "FleetCarrier" {
			t.Fatalf("error = %v, want the unknown faction FleetCarrier", err)
		}
		if slices.Contains(src.calls, "Stations") || !reflect.DeepEqual(p, search.StationPage{}) {
			t.Errorf("calls = %q, page = %+v; want no station search", src.calls, p)
		}
		if len(src.systemQueries) != 1 || !isListedSearch(src.systemQueries[0], "FleetCarrier") {
			t.Errorf("searches = %+v, want only the search for the name as typed", src.systemQueries)
		}
	})
}
