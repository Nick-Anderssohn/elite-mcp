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

// unoccupiedSystem is a system no Power controls: its Powers are listed, and
// each has an entry of conflict progress.
func unoccupiedSystem(id uint64, distance float64, powers ...string) search.SystemInfo {
	s := strictSystem(id, distance)
	s.ControllingPower, s.PowerState = "", search.PowerStateUnoccupied
	s.PowerControlProgress, s.PowerReinforcement, s.PowerUndermining = 0, 0, 0
	s.Powers = slices.Clone(powers)
	for i, p := range powers {
		s.ConflictProgress = append(s.ConflictProgress, search.PowerProgress{Power: p, Progress: float64(i) / 100})
	}
	return s
}

// madeUpPowers returns n names in the shape of a Power's, none of the game's,
// each of at most MaxPowerNameChars characters.
func madeUpPowers(n int) []string {
	var out []string
	for i := range n {
		out = append(out, "Made Up Power "+string(rune('A'+i)))
	}
	return out
}

// TestNormalizeSystemPowerplay checks how Normalize reads the Powerplay
// fields of a system query.
func TestNormalizeSystemPowerplay(t *testing.T) {
	t.Run("powers_trimmed_once_each", func(t *testing.T) {
		given := []string{" Jerome Archer ", "Jerome Archer", "li yong-rui"}
		before := slices.Clone(given)
		n, err := search.SystemQuery{ReferenceSystem: "Sol", Powers: given}.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"Jerome Archer", "li yong-rui"}; !slices.Equal(n.Powers, want) {
			t.Errorf("Powers = %q, want %q", n.Powers, want)
		}
		n.Powers[0] = "changed"
		if !slices.Equal(given, before) {
			t.Errorf("the caller's Powers changed to %q", given)
		}
	})
	t.Run("blank_power_refused", func(t *testing.T) {
		_, err := search.SystemQuery{ReferenceSystem: "Sol", Powers: []string{"Jerome Archer", "  "}}.Normalize()
		var iq *search.InvalidQueryError
		if !errors.As(err, &iq) || iq.Field != "Powers" || iq.Problem != search.ProblemMissing || iq.Value != "  " {
			t.Errorf("error = %v, want ProblemMissing for Powers with the value as given", err)
		}
	})
	t.Run("no_powers_is_none", func(t *testing.T) {
		n, err := search.SystemQuery{ReferenceSystem: "Sol"}.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		if n.Powers != nil {
			t.Errorf("Powers = %q, want nil", n.Powers)
		}
	})
}

// TestResolveSystemPowerplayNames checks that every Power a system query
// names is resolved to Spansh's spelling through the one Power list, fetched
// once, and that every unknown name of the call is in one refusal.
func TestResolveSystemPowerplayNames(t *testing.T) {
	t.Run("powers", func(t *testing.T) {
		got, src := resolvedSystemQuery(t, search.SystemQuery{
			ControllingPowers: []string{"jerome archer"},
			Powers:            []string{"li yong rui", "A Lavigny Duval", "LI YONG-RUI"},
		})
		if want := []string{"Li Yong-Rui", "A. Lavigny-Duval"}; !slices.Equal(got.Powers, want) {
			t.Errorf("Powers = %q, want %q", got.Powers, want)
		}
		if want := []string{"Jerome Archer"}; !slices.Equal(got.ControllingPowers, want) {
			t.Errorf("ControllingPowers = %q, want %q", got.ControllingPowers, want)
		}
		// One list for both: each list of a call is fetched once.
		if !slices.Equal(src.vocabs, []search.OpenVocabulary{search.VocabPower}) {
			t.Errorf("vocabularies fetched = %q, want the Power list once", src.vocabs)
		}
	})
	t.Run("every_unknown_name_in_one_refusal", func(t *testing.T) {
		src := systemSource(strictSystemPage())
		_, err := search.NewService(src, fixedNow).Systems(context.Background(), search.SystemQuery{
			ReferenceSystem:   "Sol",
			FactionStates:     []string{"Boon"},
			ControllingPowers: []string{"Archer"},
			Powers:            []string{"Jerome Archer", "Made Up Power", "Archer"},
		})
		var all *search.UnknownNamesError
		if !errors.As(err, &all) {
			t.Fatalf("error = %v, want *UnknownNamesError", err)
		}
		var got []string
		for _, u := range all.Names {
			got = append(got, string(u.Vocabulary)+":"+u.Name)
		}
		// Archer is typed twice and refused once.
		want := []string{string(search.VocabFactionState) + ":Boon", string(search.VocabPower) + ":Archer", string(search.VocabPower) + ":Made Up Power"}
		if !slices.Equal(got, want) {
			t.Errorf("refused names = %q, want %q", got, want)
		}
		if slices.Contains(src.calls, "Systems") {
			t.Errorf("calls = %q, want no search", src.calls)
		}
	})
}

// TestVerifySystemsPowerplay checks that verification accepts a row that
// answers the Powerplay filters and rejects one that does not.
func TestVerifySystemsPowerplay(t *testing.T) {
	q := systemServiced(t, search.SystemQuery{ReferenceSystem: "Sol", Powers: []string{"jerome archer", "Yuri Grom"}})
	t.Run("powers_accepts", func(t *testing.T) {
		p := search.SystemPage{Systems: []search.SystemInfo{
			unoccupiedSystem(1, 1, "Aisling Duval", "Jerome Archer"),
			unoccupiedSystem(2, 2, "Yuri Grom"),
			// Controlled by another Power, and listing one asked for.
			strictSystem(3, 3),
		}}
		p.Systems[2].Powers = []string{"Li Yong-Rui", "Yuri Grom"}
		if err := search.VerifySystems(q, p); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("powers_rejects", func(t *testing.T) {
		for _, c := range []struct {
			name   string
			powers []string
			detail string
		}{
			{"another_power", []string{"Aisling Duval"}, `lists the Powers ["Aisling Duval"], none of ["Jerome Archer" "Yuri Grom"]`},
			{"no_powers", nil, `lists the Powers [], none of ["Jerome Archer" "Yuri Grom"]`},
			// Spansh's spelling, exactly.
			{"another_spelling", []string{"jerome archer"}, `none of ["Jerome Archer" "Yuri Grom"]`},
		} {
			t.Run(c.name, func(t *testing.T) {
				row := unoccupiedSystem(1, 1, c.powers...)
				err := search.VerifySystems(q, search.SystemPage{Systems: []search.SystemInfo{row}})
				var ce *search.SourceContractError
				if !errors.As(err, &ce) {
					t.Fatalf("error = %v, want a contract error", err)
				}
				if !strings.Contains(ce.Detail, c.detail) {
					t.Errorf("detail = %q, want it to hold %q", ce.Detail, c.detail)
				}
			})
		}
	})
}

// TestServiceTrimsSystemPowerplay checks how Service cuts a row's Powers and
// its conflict progress after verification.
func TestServiceTrimsSystemPowerplay(t *testing.T) {
	trimmed := func(t *testing.T, q search.SystemQuery, s search.SystemInfo) search.SystemInfo {
		t.Helper()
		q.ReferenceSystem = "Sol"
		src := systemSource(search.SystemPage{Systems: []search.SystemInfo{s}, Total: 1})
		src.names[search.VocabPower] = append(slices.Clone(powerNames), madeUpPowers(search.MaxPowers+3)...)
		p, err := search.NewService(src, fixedNow).Systems(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Systems) != 1 {
			t.Fatalf("got %d rows, want 1", len(p.Systems))
		}
		return p.Systems[0]
	}

	t.Run("every_power_kept", func(t *testing.T) {
		// Every Power of the game: none is left out, and the order is the
		// source's, the controlling Power where the source put it.
		s := strictSystem(1, 4.5)
		s.Powers = slices.Clone(powerNames)
		got := trimmed(t, search.SystemQuery{}, s)
		if !slices.Equal(got.Powers, powerNames) || got.PowersOmitted != 0 {
			t.Errorf("Powers, PowersOmitted = %q, %d, want every Power, 0", got.Powers, got.PowersOmitted)
		}
	})
	t.Run("beyond_the_most", func(t *testing.T) {
		// Three more than fit: the controlling Power and the one asked for
		// are kept although they come last, then the first of the rest; the
		// kept ones stay in the source's order.
		extra := madeUpPowers(search.MaxPowers + 3)
		s := strictSystem(1, 4.5)
		s.ControllingPower = extra[len(extra)-1]
		s.Powers = slices.Clone(extra)
		got := trimmed(t, search.SystemQuery{Powers: []string{strings.ToLower(extra[len(extra)-2])}}, s)
		want := append(slices.Clone(extra[:search.MaxPowers-2]), extra[len(extra)-2], extra[len(extra)-1])
		if !slices.Equal(got.Powers, want) || got.PowersOmitted != 3 {
			t.Errorf("Powers, PowersOmitted = %q, %d, want %q, 3", got.Powers, got.PowersOmitted, want)
		}
	})
	t.Run("name_longer_than_the_bound", func(t *testing.T) {
		long := strings.Repeat("W", search.MaxPowerNameChars+1)
		atBound := strings.Repeat("é", search.MaxPowerNameChars) // characters, not bytes
		s := unoccupiedSystem(1, 4.5, "Jerome Archer", long, atBound)
		got := trimmed(t, search.SystemQuery{}, s)
		if want := []string{"Jerome Archer", atBound}; !slices.Equal(got.Powers, want) || got.PowersOmitted != 1 {
			t.Errorf("Powers, PowersOmitted = %q, %d, want %q, 1", got.Powers, got.PowersOmitted, want)
		}
		var kept []string
		for _, e := range got.ConflictProgress {
			kept = append(kept, e.Power)
		}
		if want := []string{atBound, "Jerome Archer"}; !slices.Equal(kept, want) || got.ConflictProgressOmitted != 1 {
			t.Errorf("conflict progress of %q, %d left out, want %q, 1", kept, got.ConflictProgressOmitted, want)
		}
	})
	t.Run("conflict_leaders_and_asked_powers", func(t *testing.T) {
		// Seven entries: the one asked for is kept despite the least
		// progress, then the four highest; the kept ones are ordered
		// highest first, ties in the source's order.
		s := unoccupiedSystem(1, 4.5, "Aisling Duval", "Archon Delaine", "Denton Patreus", "Edmund Mahon",
			"Felicia Winters", "Jerome Archer", "Li Yong-Rui")
		s.ConflictProgress = []search.PowerProgress{
			{Power: "Aisling Duval", Progress: 0.2},
			{Power: "Archon Delaine", Progress: 0},
			{Power: "Denton Patreus", Progress: 1.096875},
			{Power: "Edmund Mahon", Progress: 0.2},
			{Power: "Felicia Winters", Progress: 0.0056},
			{Power: "Jerome Archer", Progress: 0},
			{Power: "Li Yong-Rui", Progress: 0.3},
		}
		got := trimmed(t, search.SystemQuery{Powers: []string{"Jerome Archer"}}, s)
		want := []search.PowerProgress{
			{Power: "Denton Patreus", Progress: 1.096875},
			{Power: "Li Yong-Rui", Progress: 0.3},
			{Power: "Aisling Duval", Progress: 0.2},
			{Power: "Edmund Mahon", Progress: 0.2},
			{Power: "Jerome Archer", Progress: 0},
		}
		if !reflect.DeepEqual(got.ConflictProgress, want) || got.ConflictProgressOmitted != 2 {
			t.Errorf("ConflictProgress, omitted = %+v, %d, want %+v, 2", got.ConflictProgress, got.ConflictProgressOmitted, want)
		}
	})
	t.Run("conflict_within_the_most", func(t *testing.T) {
		s := unoccupiedSystem(1, 4.5, "Aisling Duval", "Jerome Archer", "Yuri Grom")
		s.ConflictProgress = []search.PowerProgress{
			{Power: "Aisling Duval", Progress: 0.1}, {Power: "Jerome Archer", Progress: 0.5}, {Power: "Yuri Grom", Progress: 0.1},
		}
		got := trimmed(t, search.SystemQuery{}, s)
		want := []search.PowerProgress{
			{Power: "Jerome Archer", Progress: 0.5}, {Power: "Aisling Duval", Progress: 0.1}, {Power: "Yuri Grom", Progress: 0.1},
		}
		if !reflect.DeepEqual(got.ConflictProgress, want) || got.ConflictProgressOmitted != 0 {
			t.Errorf("ConflictProgress, omitted = %+v, %d, want %+v, 0", got.ConflictProgress, got.ConflictProgressOmitted, want)
		}
	})
	t.Run("no_conflict_progress_is_none", func(t *testing.T) {
		got := trimmed(t, search.SystemQuery{}, strictSystem(1, 4.5))
		if got.ConflictProgress != nil || got.ConflictProgressOmitted != 0 {
			t.Errorf("ConflictProgress, omitted = %+v, %d, want nil, 0", got.ConflictProgress, got.ConflictProgressOmitted)
		}
	})
	t.Run("the_source's_rows_are_not_changed", func(t *testing.T) {
		s := unoccupiedSystem(1, 4.5, madeUpPowers(search.MaxPowers+2)...)
		before := unoccupiedSystem(1, 4.5, madeUpPowers(search.MaxPowers+2)...)
		src := systemSource(search.SystemPage{Systems: []search.SystemInfo{s}, Total: 1})
		if _, err := search.NewService(src, fixedNow).Systems(context.Background(), search.SystemQuery{ReferenceSystem: "Sol"}); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(src.systemPage.Systems[0], before) {
			t.Errorf("trimming changed the source's row:\n%+v\nwas\n%+v", src.systemPage.Systems[0], before)
		}
	})
}
