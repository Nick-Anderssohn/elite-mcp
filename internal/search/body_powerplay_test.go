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

// TestBodySystemPowerplay checks the body query's two filters on the
// Powerplay of a body's system: how Normalize reads them, how Service
// resolves the controlling Powers, and how verification checks a row
// against each.
func TestBodySystemPowerplay(t *testing.T) {
	// powerplaySource is a body source that also lists the Powers.
	powerplaySource := func(page search.BodyPage) *fakeSource {
		src := bodySource(page)
		src.names[search.VocabPower] = powerNames
		return src
	}

	t.Run("normalize", func(t *testing.T) {
		states := []search.PowerState{search.PowerStateUnoccupied, search.PowerStateFortified, search.PowerStateUnoccupied}
		powers := []string{" Jerome Archer ", "Jerome Archer", "li yong-rui"}
		beforeStates, beforePowers := slices.Clone(states), slices.Clone(powers)
		n, err := search.BodyQuery{ReferenceSystem: "Sol", SystemPowerStates: states, SystemControllingPowers: powers}.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		// Trimmed, and each asked for once, at its first place.
		if want := []search.PowerState{search.PowerStateUnoccupied, search.PowerStateFortified}; !slices.Equal(n.SystemPowerStates, want) {
			t.Errorf("SystemPowerStates = %v, want %v", n.SystemPowerStates, want)
		}
		if want := []string{"Jerome Archer", "li yong-rui"}; !slices.Equal(n.SystemControllingPowers, want) {
			t.Errorf("SystemControllingPowers = %q, want %q", n.SystemControllingPowers, want)
		}
		n.SystemPowerStates[0], n.SystemControllingPowers[0] = search.PowerStateExploited, "changed"
		if !slices.Equal(states, beforeStates) || !slices.Equal(powers, beforePowers) {
			t.Errorf("the caller's slices changed to %v, %q", states, powers)
		}

		// Left out, neither is asked for.
		n, err = search.BodyQuery{ReferenceSystem: "Sol"}.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		if n.SystemPowerStates != nil || n.SystemControllingPowers != nil {
			t.Errorf("SystemPowerStates, SystemControllingPowers = %v, %q; want neither", n.SystemPowerStates, n.SystemControllingPowers)
		}

		for _, c := range []struct {
			q       search.BodyQuery
			field   string
			problem search.Problem
			value   string
		}{
			{search.BodyQuery{ReferenceSystem: "Sol", SystemPowerStates: []search.PowerState{"contested"}},
				"SystemPowerStates", search.ProblemNotInSet, "contested"},
			{search.BodyQuery{ReferenceSystem: "Sol", SystemControllingPowers: []string{"Jerome Archer", "  "}},
				"SystemControllingPowers", search.ProblemMissing, "  "},
		} {
			_, err := c.q.Normalize()
			var iq *search.InvalidQueryError
			if !errors.As(err, &iq) || iq.Field != c.field || iq.Problem != c.problem || iq.Value != c.value {
				t.Errorf("error = %v, want %s for %s with the value %q", err, c.problem, c.field, c.value)
			}
		}
	})

	t.Run("resolve", func(t *testing.T) {
		src := powerplaySource(search.BodyPage{})
		q := search.BodyQuery{
			ReferenceSystem:         "Sol",
			Subtypes:                []string{"icy body"},
			SystemPowerStates:       []search.PowerState{search.PowerStateUnoccupied},
			SystemControllingPowers: []string{"jerome archer", "A Lavigny Duval", "JEROME-ARCHER"},
		}
		before := q
		before.Subtypes = slices.Clone(q.Subtypes)
		before.SystemPowerStates = slices.Clone(q.SystemPowerStates)
		before.SystemControllingPowers = slices.Clone(q.SystemControllingPowers)
		if _, err := search.NewService(src, fixedNow).Bodies(context.Background(), q); err != nil {
			t.Fatal(err)
		}
		got := src.bodyQueries[0]
		// Spansh's spelling, each once; the states are a closed set and pass
		// as given.
		if want := []string{"Jerome Archer", "A. Lavigny-Duval"}; !slices.Equal(got.SystemControllingPowers, want) {
			t.Errorf("SystemControllingPowers = %q, want %q", got.SystemControllingPowers, want)
		}
		if want := []search.PowerState{search.PowerStateUnoccupied}; !slices.Equal(got.SystemPowerStates, want) {
			t.Errorf("SystemPowerStates = %v, want %v", got.SystemPowerStates, want)
		}
		// The Powers are resolved after the query's other names.
		if want := []search.OpenVocabulary{search.VocabBodySubtype, search.VocabPower}; !slices.Equal(src.vocabs, want) {
			t.Errorf("vocabularies fetched = %q, want %q", src.vocabs, want)
		}
		if !reflect.DeepEqual(q, before) {
			t.Errorf("the caller's query changed to %+v", q)
		}

		// A state alone fetches no list.
		src = powerplaySource(search.BodyPage{})
		if _, err := search.NewService(src, fixedNow).Bodies(context.Background(),
			search.BodyQuery{ReferenceSystem: "Sol", SystemPowerStates: []search.PowerState{search.PowerStateStronghold}}); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(src.calls, []string{"FindSystems", "Bodies"}) {
			t.Errorf("calls = %q, want no names fetched", src.calls)
		}

		// An unknown Power is refused with the query's other unknown names, in
		// one refusal, after them, and no search is made.
		src = powerplaySource(search.BodyPage{})
		_, err := search.NewService(src, fixedNow).Bodies(context.Background(), search.BodyQuery{
			ReferenceSystem:         "Sol",
			SystemControllingPowers: []string{"Made Up Power"},
			Subtypes:                []string{"Earthlike wrld"},
		})
		var all *search.UnknownNamesError
		if !errors.As(err, &all) {
			t.Fatalf("error = %v, want *UnknownNamesError", err)
		}
		var names []string
		for _, u := range all.Names {
			names = append(names, string(u.Vocabulary)+":"+u.Name)
		}
		if want := []string{string(search.VocabBodySubtype) + ":Earthlike wrld", string(search.VocabPower) + ":Made Up Power"}; !slices.Equal(names, want) {
			t.Errorf("refused names = %q, want %q", names, want)
		}
		if slices.Contains(src.calls, "Bodies") {
			t.Errorf("calls = %q, want no search", src.calls)
		}
	})

	// q asks for bodies in the unoccupied or fortified systems of Jerome
	// Archer or Yuri Grom, as the source receives it.
	serviced := func(t *testing.T) search.BodyQuery {
		t.Helper()
		src := powerplaySource(search.BodyPage{})
		if _, err := search.NewService(src, fixedNow).Bodies(context.Background(), search.BodyQuery{
			ReferenceSystem:         "Sol",
			Limit:                   3,
			SystemPowerStates:       []search.PowerState{search.PowerStateUnoccupied, search.PowerStateFortified},
			SystemControllingPowers: []string{"jerome archer", "Yuri Grom"},
		}); err != nil {
			t.Fatal(err)
		}
		return src.bodyQueries[0]
	}
	// page holds three bodies that answer serviced.
	page := func() search.BodyPage {
		var p search.BodyPage
		for i, c := range []struct {
			state search.PowerState
			power string
		}{
			{search.PowerStateUnoccupied, "Jerome Archer"},
			{search.PowerStateFortified, "Yuri Grom"},
			{search.PowerStateFortified, "Jerome Archer"},
		} {
			b := strictBody(uint64(i+1), float64(i+4))
			b.SystemPowerState, b.SystemControllingPower = c.state, c.power
			p.Bodies = append(p.Bodies, b)
		}
		p.Limit = 3
		return p
	}

	t.Run("verify_accepts", func(t *testing.T) {
		if err := search.VerifyBodies(serviced(t), page()); err != nil {
			t.Fatal(err)
		}
		// A query that asks neither takes a body with neither.
		q := bodyServiced(t, search.BodyQuery{ReferenceSystem: "Sol", Limit: 3})
		p := page()
		p.Bodies[0].SystemPowerState, p.Bodies[0].SystemControllingPower = "", ""
		if err := search.VerifyBodies(q, p); err != nil {
			t.Fatal(err)
		}
	})

	reject := func(t *testing.T, change func(b *search.Body), detail string) {
		t.Helper()
		p := page()
		change(&p.Bodies[1])
		err := search.VerifyBodies(serviced(t), p)
		var ce *search.SourceContractError
		if !errors.As(err, &ce) {
			t.Fatalf("VerifyBodies = %v, want *SourceContractError", err)
		}
		if !strings.Contains(ce.Detail, detail) {
			t.Errorf("Detail = %q, want it to contain %q", ce.Detail, detail)
		}
	}
	t.Run("verify_rejects_state", func(t *testing.T) {
		reject(t, func(b *search.Body) { b.SystemPowerState = search.PowerStateStronghold },
			`row 1 (body 36028807496337773, "Body C"): system Power state "stronghold" is not one of [unoccupied fortified]`)
		// A state the domain does not know, or none, answers no state asked.
		reject(t, func(b *search.Body) { b.SystemPowerState = "" }, `system Power state "" is not one of`)
	})
	t.Run("verify_rejects_power", func(t *testing.T) {
		reject(t, func(b *search.Body) { b.SystemControllingPower = "Aisling Duval" },
			`row 1 (body 36028807496337773, "Body C"): system controlling Power "Aisling Duval" is not one of ["Jerome Archer" "Yuri Grom"]`)
		// Powers are compared in the source's spelling, exactly.
		reject(t, func(b *search.Body) { b.SystemControllingPower = "yuri grom" }, `system controlling Power "yuri grom" is not one of`)
		reject(t, func(b *search.Body) { b.SystemControllingPower = "" }, `system controlling Power "" is not one of`)
	})
}
