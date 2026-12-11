package commander

import (
	"reflect"
	"testing"
)

// The tests of the reputation with the superpowers. Every value is made up.

// reputationRow returns the row of one superpower, with a number and its
// band, or with neither.
func reputationRow(p Superpower, value Opt[float64], band string) SuperpowerReputation {
	r := SuperpowerReputation{Superpower: p, Value: value}
	if band != "" {
		r.Band = Some(band)
	}
	return r
}

func TestReputationRules(t *testing.T) {
	if got, want := AllSuperpowers(), []Superpower{"federation", "empire", "alliance", "independent"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the superpowers are %v, want %v", got, want)
	}

	t.Run("listed", func(t *testing.T) {
		s := withMaterials(ReputationListed{Stamp: st(1), Empire: Some(35.0), Federation: Some(-12.5),
			Alliance: Some(100.0), Independent: Some(-90.0)})
		r := s.Reputation()
		want := Reputation{Known: KnownYes, ListedAt: at(1), Superpowers: []SuperpowerReputation{
			reputationRow(SuperpowerFederation, Some(-12.5), "neutral"),
			reputationRow(SuperpowerEmpire, Some(35.0), "friendly"),
			reputationRow(SuperpowerAlliance, Some(100.0), "allied"),
			reputationRow(SuperpowerIndependent, Some(-90.0), "unfriendly"),
		}}
		if !reflect.DeepEqual(r, want) {
			t.Errorf("reputation\n got %+v\nwant %+v", r, want)
		}
		if e, ok := r.Of(SuperpowerEmpire); !ok || e.Value != Some(35.0) {
			t.Errorf("Of(empire) = %+v, %v; want 35", e, ok)
		}
		if _, ok := r.Of("thargoid"); ok {
			t.Error("Of found a superpower not on the list")
		}
	})

	t.Run("a_key_left_out", func(t *testing.T) {
		r := withMaterials(ReputationListed{Stamp: st(1), Empire: Some(4.0), Federation: Some(3.99),
			Independent: Some(150.0)}).Reputation()
		want := []SuperpowerReputation{
			reputationRow(SuperpowerFederation, Some(3.99), "neutral"),
			reputationRow(SuperpowerEmpire, Some(4.0), "cordial"),
			reputationRow(SuperpowerAlliance, Opt[float64]{}, ""),
			// A number outside -100 to 100 is passed on, with no band.
			reputationRow(SuperpowerIndependent, Some(150.0), ""),
		}
		if r.Known != KnownYes || !reflect.DeepEqual(r.Superpowers, want) {
			t.Errorf("reputation %v\n got %+v\nwant %+v", r.Known, r.Superpowers, want)
		}
	})

	t.Run("replaced_by_the_next_login", func(t *testing.T) {
		s := withMaterials(ReputationListed{Stamp: st(1), Empire: Some(50.0), Federation: Some(50.0),
			Alliance: Some(50.0), Independent: Some(50.0)},
			// No other line changes it.
			PledgeListed{Stamp: st(2), Power: Some(powerA)}, locatedWith(3, "Sol", politicsHere(powerA)),
			LoginListsArrived{Stamp: st(3)}, GameClosed{Stamp: st(4)},
			login(10, pilot, pilotFID))
		if r := s.Reputation(); r.Known != KnownYes || !r.ListedAt.Equal(at(1)) {
			t.Fatalf("reputation %v listed at %v, want the first list through the login", r.Known, r.ListedAt)
		}
		s.Apply(ReputationListed{Stamp: st(11), Empire: Some(-40.0)})
		r := s.Reputation()
		want := []SuperpowerReputation{
			reputationRow(SuperpowerFederation, Opt[float64]{}, ""),
			reputationRow(SuperpowerEmpire, Some(-40.0), "unfriendly"),
			reputationRow(SuperpowerAlliance, Opt[float64]{}, ""),
			reputationRow(SuperpowerIndependent, Opt[float64]{}, ""),
		}
		if !r.ListedAt.Equal(at(11)) || !reflect.DeepEqual(r.Superpowers, want) {
			t.Errorf("after the next list, at %v:\n got %+v\nwant %+v, replaced whole", r.ListedAt, r.Superpowers, want)
		}
		// Another commander's list is theirs alone.
		s = applied(login(0, other, otherFID), ReputationListed{Stamp: st(1), Empire: Some(10.0)}, login(2, pilot, pilotFID),
			LoginListsArrived{Stamp: st(3)})
		if r := s.Reputation(); r.Known == KnownYes {
			t.Errorf("another commander's list is held for this one: %+v", r)
		}
	})

	t.Run("not_known", func(t *testing.T) {
		for name, tc := range map[string]struct {
			s    *State
			want Known
		}{
			"no_commander":   {NewState(), NotInJournals},
			"login_arriving": {applied(login(0, pilot, pilotFID)), NotWrittenYet},
			"no_list":        {applied(login(0, pilot, pilotFID), LoginListsArrived{Stamp: st(1)}), NotInJournals},
		} {
			if r := tc.s.Reputation(); !reflect.DeepEqual(r, Reputation{Known: tc.want}) {
				t.Errorf("%s: %+v, want not known, %v", name, r, tc.want)
			}
		}
		// The ranks question carries it, as the state holds it.
		src := source(file(0, append(session(0, pilot, pilotFID, "Sol", 1000),
			ReputationListed{Stamp: st(2), Federation: Some(90.0)})...))
		tr := track(src)
		v, err := tr.Ranks(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(v.Reputation, tr.state.Reputation()) || v.Reputation.Known != KnownYes {
			t.Errorf("the ranks view's reputation %+v, want the state's, known", v.Reputation)
		}
		if f, _ := v.Reputation.Of(SuperpowerFederation); f.Band != Some("allied") {
			t.Errorf("federation %+v, want allied", f)
		}
		src = source(file(0, session(0, pilot, pilotFID, "Sol", 1000)...))
		if v, err := track(src).Ranks(t.Context()); err != nil || v.Reputation.Known != NotInJournals {
			t.Errorf("no list: %+v, %v; want not in the journals", v.Reputation, err)
		}
	})
}
