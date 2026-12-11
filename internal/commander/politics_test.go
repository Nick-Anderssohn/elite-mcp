package commander

import (
	"reflect"
	"testing"
)

// The tests of the politics of the system the player is in. Every Power and
// faction named is made up; every other value is made up too.

// politicsHere returns the politics of a controlled system: every text, the
// Powerplay part controlled by power with both made-up Powers present,
// factions listed in an order that is not by influence, and a war.
func politicsHere(power string) Politics {
	return Politics{
		Allegiance:         Some("Independent"),
		Government:         Some("Democracy"),
		Security:           Some("High Security"),
		ControllingFaction: Some("Made Up Union"),
		PowerplayPart:      PartGiven,
		Powerplay: SystemPowerplay{
			State: Some("Stronghold"), ControllingPower: Some(power), Powers: []string{powerA, powerB},
			ControlProgress: Some(0.5), Reinforcement: Some[int64](100), Undermining: Some[int64](20),
		},
		FactionsPart: PartGiven,
		Factions: []Faction{
			{Name: "Made Up Party", Influence: Some(0.2), State: Some("None")},
			{Name: "Made Up Union", Influence: Some(0.5), State: Some("War"), ActiveStates: []string{"War"}, PendingStates: []string{"Boom"}},
			{Name: "Made Up Guild"},
			{Name: "Made Up League", Influence: Some(0.5), State: Some("War"), Reputation: Some(12.5)},
		},
		ConflictsPart: PartGiven,
		Conflicts: []Conflict{{WarType: Some("war"), Status: Some("active"),
			Faction1: ConflictSide{Name: "Made Up Union", Stake: Some("Made Up Port"), WonDays: Some(1)},
			Faction2: ConflictSide{Name: "Made Up League", WonDays: Some(0)}}},
	}
}

// locatedWith returns a Located in a system with its politics.
func locatedWith(minutes int, system string, p Politics) Located {
	l := locatedIn(minutes, system)
	l.Politics = p
	return l
}

// jumpedWith returns a Jumped to a system with its politics.
func jumpedWith(minutes int, system string, p Politics) Jumped {
	j := jumped(minutes, system)
	j.Politics = p
	return j
}

// politicsOf returns the politics of a State with a login of the default
// commander, then each event in order.
func politicsOf(events ...Event) SystemPolitics {
	return withMaterials(events...).Politics(at(100))
}

// factionNames returns the names of the factions, in order.
func factionNames(fs []SystemFaction) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Name)
	}
	return out
}

func TestPoliticsRules(t *testing.T) {
	t.Run("replaced_by_a_jump", func(t *testing.T) {
		thin := Politics{Allegiance: Some("Federation"), PowerplayPart: PartUnreadable}
		p := politicsOf(locatedWith(1, "Sol", politicsHere(powerA)), jumpedWith(5, "Achenar", thin))
		if p.Known != KnownYes || p.System != "Achenar" || !p.At.Equal(at(5)) {
			t.Fatalf("known %v, %q at %v; want the jump's system and time", p.Known, p.System, p.At)
		}
		if p.Allegiance != Some("Federation") || p.Government.Given || p.Security.Given || p.ControllingFaction.Given {
			t.Errorf("texts %+v %+v %+v %+v; want the jump's alone", p.Allegiance, p.Government, p.Security, p.ControllingFaction)
		}
		if p.PowerplayPart != PartUnreadable || p.FactionsPart != PartAbsent || p.ConflictsPart != PartAbsent ||
			!reflect.DeepEqual(p.Powerplay, SystemPowerplay{}) || p.Factions != nil || p.Conflicts != nil {
			t.Errorf("parts %v %v %v with %+v %+v %+v; want the jump's, holding nothing", p.PowerplayPart, p.FactionsPart, p.ConflictsPart,
				p.Powerplay, p.Factions, p.Conflicts)
		}
		// A carrier jump and a location replace them too.
		carrier := CarrierJumped{Stamp: st(9), System: "Lave", Politics: Politics{Security: Some("Low Security")}}
		p = politicsOf(locatedWith(1, "Sol", politicsHere(powerA)), carrier)
		if p.System != "Lave" || p.Security != Some("Low Security") || p.Allegiance.Given || p.FactionsPart != PartAbsent {
			t.Errorf("after a carrier jump: %+v", p)
		}
		p = politicsOf(jumpedWith(1, "Sol", politicsHere(powerA)), locatedWith(9, "Sol", Politics{}))
		if !p.At.Equal(at(9)) || p.PowerplayPart != PartAbsent || p.Allegiance.Given {
			t.Errorf("after a location in the same system: %+v", p)
		}
	})

	t.Run("kept_through_other_lines", func(t *testing.T) {
		want := politicsOf(locatedWith(1, "Sol", politicsHere(powerA)))
		s := withMaterials(locatedWith(1, "Sol", politicsHere(powerA)), LoginListsArrived{Stamp: st(1)},
			SupercruiseEntered{Stamp: st(2), System: Some("Sol")}, BodyApproached{Stamp: st(3), System: Some("Sol"), Body: "Earth"},
			Docked{Stamp: st(4), System: Some("Sol"), StationName: "Made Up Port"}, Died{Stamp: st(5)},
			GameClosed{Stamp: st(6)}, login(7, pilot, pilotFID), LoginListsArrived{Stamp: st(8)})
		got := s.Politics(at(100))
		if !reflect.DeepEqual(got, want) {
			t.Errorf("after other lines\n got %+v\nwant %+v", got, want)
		}
		if pl := s.Place(); !pl.SeenAt.After(got.At) {
			t.Errorf("the place was seen at %v and the politics are of %v; want the place seen later", pl.SeenAt, got.At)
		}
	})

	t.Run("factions_by_influence", func(t *testing.T) {
		s := withMaterials(locatedWith(1, "Sol", politicsHere(powerA)))
		p := s.Politics(at(100))
		want := []string{"Made Up Union", "Made Up League", "Made Up Party", "Made Up Guild"}
		if got := factionNames(p.Factions); !reflect.DeepEqual(got, want) {
			t.Errorf("factions %v, want %v: by influence, ties and those with none in the line's order", got, want)
		}
		if f := p.Factions[0]; !reflect.DeepEqual(f.ActiveStates, []string{"War"}) || !reflect.DeepEqual(f.PendingStates, []string{"Boom"}) {
			t.Errorf("the first faction's states %v %v, want the line's", f.ActiveStates, f.PendingStates)
		}
		// The view shares nothing with the state.
		p.Factions[0].ActiveStates[0] = "changed"
		p.Factions[0].Name = "changed"
		p.Powerplay.Powers[0] = "changed"
		p.Conflicts[0].Status = Some("changed")
		if again := s.Politics(at(100)); !reflect.DeepEqual(again, politicsOf(locatedWith(1, "Sol", politicsHere(powerA)))) {
			t.Errorf("changing a view changed the state: %+v", again)
		}
		// The other lists keep the line's order.
		if got := s.Politics(at(100)).Powerplay.Powers; !reflect.DeepEqual(got, []string{powerA, powerB}) {
			t.Errorf("Powers %v, want the line's order", got)
		}
	})

	t.Run("controlling_faction", func(t *testing.T) {
		p := politicsOf(locatedWith(1, "Sol", politicsHere(powerA)))
		for _, f := range p.Factions {
			if f.ControlsSystem != (f.Name == "Made Up Union") {
				t.Errorf("%q controls the system %v", f.Name, f.ControlsSystem)
			}
		}
		// Names are compared as written; with none given, none controls.
		other := politicsHere(powerA)
		other.ControllingFaction = Some("made up union")
		for _, pol := range []Politics{other, func() Politics { p := politicsHere(powerA); p.ControllingFaction = Opt[string]{}; return p }()} {
			for _, f := range politicsOf(locatedWith(1, "Sol", pol)).Factions {
				if f.ControlsSystem {
					t.Errorf("%q controls a system whose controlling faction is %+v", f.Name, pol.ControllingFaction)
				}
			}
		}
	})

	t.Run("controlled_by_the_pledged_power", func(t *testing.T) {
		p := politicsOf(pledgeListed(1, powerA, 3, 6000, 86400), locatedWith(2, "Sol", politicsHere(powerA)))
		if !p.Pledged || p.PledgedPower != Some(powerA) || p.ControlledByPledgedPower != Some(true) || p.PledgedPowerPresent != Some(true) {
			t.Errorf("pledged %v to %+v, controlled %+v, present %+v; want %q, true and true", p.Pledged, p.PledgedPower,
				p.ControlledByPledgedPower, p.PledgedPowerPresent, powerA)
		}
		// The pledge is the one held when asked, whichever came first.
		p = politicsOf(locatedWith(1, "Sol", politicsHere(powerA)), pledgeListed(2, powerA, 3, 6000, 86400))
		if p.ControlledByPledgedPower != Some(true) {
			t.Errorf("a pledge after the place line: controlled %+v, want true", p.ControlledByPledgedPower)
		}
	})

	t.Run("another_power_controls", func(t *testing.T) {
		p := politicsOf(pledgeListed(1, powerB, 3, 6000, 86400), locatedWith(2, "Sol", politicsHere(powerA)))
		if p.ControlledByPledgedPower != Some(false) || p.PledgedPowerPresent != Some(true) {
			t.Errorf("controlled %+v, present %+v; want false and true", p.ControlledByPledgedPower, p.PledgedPowerPresent)
		}
		alone := politicsHere(powerA)
		alone.Powerplay.Powers = []string{powerA}
		p = politicsOf(pledgeListed(1, powerB, 3, 6000, 86400), locatedWith(2, "Sol", alone))
		if p.ControlledByPledgedPower != Some(false) || p.PledgedPowerPresent != Some(false) {
			t.Errorf("controlled %+v, present %+v; want false and false", p.ControlledByPledgedPower, p.PledgedPowerPresent)
		}
		// Powers are compared as written.
		p = politicsOf(pledgeListed(1, "made up power", 3, 6000, 86400), locatedWith(2, "Sol", politicsHere(powerA)))
		if p.ControlledByPledgedPower != Some(false) || p.PledgedPowerPresent != Some(false) {
			t.Errorf("a Power written otherwise: controlled %+v, present %+v; want false and false", p.ControlledByPledgedPower, p.PledgedPowerPresent)
		}
	})

	t.Run("not_pledged", func(t *testing.T) {
		for name, events := range map[string][]Event{
			"no_line": {locatedWith(2, "Sol", politicsHere(powerA))},
			"left":    {pledgeListed(1, powerA, 3, 6000, 86400), PledgeLeft{Stamp: st(2)}, locatedWith(3, "Sol", politicsHere(powerA))},
		} {
			p := politicsOf(events...)
			if p.Pledged || p.PledgedPower.Given || p.ControlledByPledgedPower.Given || p.PledgedPowerPresent.Given {
				t.Errorf("%s: pledged %v to %+v, controlled %+v, present %+v; want none", name, p.Pledged, p.PledgedPower,
					p.ControlledByPledgedPower, p.PledgedPowerPresent)
			}
		}
		// Pledged with the Power not known: pledged, and neither answer.
		p := politicsOf(PledgeListed{Stamp: st(1), Rank: Some(3)}, locatedWith(2, "Sol", politicsHere(powerA)))
		if !p.Pledged || p.PledgedPower.Given || p.ControlledByPledgedPower.Given || p.PledgedPowerPresent.Given {
			t.Errorf("pledged to a Power not known: pledged %v to %+v, controlled %+v, present %+v; want pledged and nothing else",
				p.Pledged, p.PledgedPower, p.ControlledByPledgedPower, p.PledgedPowerPresent)
		}
		// Pledged with no Powerplay part, or one unreadable: neither answer.
		for _, part := range []Part{PartAbsent, PartUnreadable} {
			pol := Politics{PowerplayPart: part}
			p := politicsOf(pledgeListed(1, powerA, 3, 6000, 86400), locatedWith(2, "Sol", pol))
			if p.PledgedPower != Some(powerA) || p.ControlledByPledgedPower.Given || p.PledgedPowerPresent.Given {
				t.Errorf("a Powerplay part %v: Power %+v, controlled %+v, present %+v; want the Power and neither answer", part,
					p.PledgedPower, p.ControlledByPledgedPower, p.PledgedPowerPresent)
			}
		}
	})

	t.Run("unoccupied", func(t *testing.T) {
		pol := Politics{PowerplayPart: PartGiven, Powerplay: SystemPowerplay{
			State: Some("Unoccupied"), Powers: []string{powerB, powerA},
			ConflictProgress: []PowerProgress{{Power: powerB, Progress: Some(0.4)}, {Power: powerA, Progress: Some(1.2)}},
		}}
		p := politicsOf(pledgeListed(1, powerA, 3, 6000, 86400), jumpedWith(2, "Sol", pol))
		if p.ControlledByPledgedPower != Some(false) || p.PledgedPowerPresent != Some(true) {
			t.Errorf("controlled %+v, present %+v; want false and true", p.ControlledByPledgedPower, p.PledgedPowerPresent)
		}
		if p.Powerplay.ControllingPower.Given || !reflect.DeepEqual(p.Powerplay.ConflictProgress, pol.Powerplay.ConflictProgress) {
			t.Errorf("controlling %+v, progress %+v; want none, and the line's", p.Powerplay.ControllingPower, p.Powerplay.ConflictProgress)
		}
	})

	t.Run("not_known_without_a_place", func(t *testing.T) {
		for name, s := range map[string]*State{
			"no_commander":    NewState(),
			"login_arriving":  applied(login(0, pilot, pilotFID)),
			"no_place_line":   applied(login(0, pilot, pilotFID), LoginListsArrived{Stamp: st(1)}),
			"another's_place": applied(login(0, other, otherFID), locatedWith(1, "Sol", politicsHere(powerA)), login(2, pilot, pilotFID)),
		} {
			p := s.Politics(at(100))
			if p.Known == KnownYes || p.Known != s.Place().Known {
				t.Errorf("%s: politics %v, place %v; want not known, for the place's reason", name, p.Known, s.Place().Known)
			}
			if !reflect.DeepEqual(p, SystemPolitics{Known: p.Known}) {
				t.Errorf("%s: politics not known hold %+v", name, p)
			}
		}
	})
}
