package commander

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// The tests of the signals of the system the player is in. Every name is
// made up.

// TestSignalTypes checks the closed list of signal types: the 18 words the
// game was seen to write, in the order an answer shows them, the last two a
// carrier's, each compared as written; and that a name is read only for a
// listed type that is not a carrier's.
func TestSignalTypes(t *testing.T) {
	want := []string{
		"StationCoriolis", "StationONeilCylinder", "StationONeilOrbis", "StationBernalSphere",
		"StationDodec", "StationAsteroid", "StationMegaShip", "Outpost", "Megaship", "Installation",
		"NavBeacon", "TouristBeacon", "ResourceExtraction", "Combat", "Generic", "USS",
		"FleetCarrier", "SquadronCarrier",
	}
	got := AllSignalTypes()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("AllSignalTypes() = %v, want %v", got, want)
	}
	got[0] = "changed"
	if AllSignalTypes()[0] != want[0] {
		t.Error("AllSignalTypes shares its slice with its callers")
	}

	carriers := 0
	for _, word := range want {
		if !SignalTypeListed(word) {
			t.Errorf("SignalTypeListed(%q) = false, want true", word)
		}
		carrier := IsCarrierSignalType(word)
		if carrier {
			carriers++
		}
		if SignalNameRead(word) == carrier {
			t.Errorf("SignalNameRead(%q) = %v for a word whose carrier is %v", word, SignalNameRead(word), carrier)
		}
	}
	if carriers != 2 || !IsCarrierSignalType(want[16]) || !IsCarrierSignalType(want[17]) {
		t.Errorf("the carrier types are %d, want the last two of the list", carriers)
	}

	// A word is on the list only as written, case and all: another case, a
	// space, an empty word and a word the list lacks are not, and no name is
	// read for any of them.
	for _, word := range []string{
		"", " ", "uss", "USS ", " USS", "fleetcarrier", "FLEETCARRIER", "Fleet Carrier", "squadroncarrier",
		"Titan", "MadeUpType", strings.ToLower(want[0]),
	} {
		if SignalTypeListed(word) || SignalNameRead(word) {
			t.Errorf("%q: listed %v, name read %v, want neither", word, SignalTypeListed(word), SignalNameRead(word))
		}
		if IsCarrierSignalType(word) {
			t.Errorf("IsCarrierSignalType(%q) = true, want false", word)
		}
	}
}

// The made-up addresses of the systems the tests of the signals place the
// player in. The helpers jumped and locatedIn give every system the address
// 0, so these tests build their place lines with an address for each system.
const (
	solAddress       SystemAddress = 1001
	laveAddress      SystemAddress = 1002
	achenarAddress   SystemAddress = 1003
	madeUpCombat                   = "Conflict Zone [Low Intensity]"
	madeUpResource                 = "Resource Extraction Site [Low]"
	madeUpSourceKind               = "Degraded emissions"
)

// sec returns t0 plus a number of minutes and seconds.
func sec(minutes, seconds int) time.Time {
	return at(minutes).Add(time.Duration(seconds) * time.Second)
}

// placedIn returns a Located in a system of an address, at a time.
func placedIn(when time.Time, system string, address SystemAddress) Located {
	l := locatedIn(0, system)
	l.At, l.Address = when, address
	return l
}

// jumpedTo returns a Jumped to a system of an address, at a time.
func jumpedTo(when time.Time, system string, address SystemAddress) Jumped {
	j := jumped(0, system)
	j.At, j.Address = when, address
	return j
}

// carrierJumpedTo returns a CarrierJumped to a system of an address, at a
// time.
func carrierJumpedTo(when time.Time, system string, address SystemAddress) CarrierJumped {
	return CarrierJumped{Stamp: Stamp{At: when}, System: system, Address: address}
}

// signalLine returns a SignalDiscovered of a system, a type and a name; an
// empty name gives none, as the decoder gives none for a carrier.
func signalLine(when time.Time, address SystemAddress, kind, name string) SignalDiscovered {
	e := SignalDiscovered{Stamp: Stamp{At: when}, Address: Some(address), Type: Some(kind)}
	if name != "" {
		e.Name = Some(name)
	}
	return e
}

// sourceLine returns the SignalDiscovered of a signal source of a system,
// with its seconds left.
func sourceLine(when time.Time, address SystemAddress, secondsLeft float64) SignalDiscovered {
	e := signalLine(when, address, "USS", "Unidentified signal source")
	e.USSType, e.ThreatLevel, e.SecondsLeft = Some(madeUpSourceKind), Some(2), Some(secondsLeft)
	e.SpawningFaction, e.SpawningState = Some("Made Up Faction"), Some("None")
	return e
}

// loggedIn returns the start of a login of the made-up pilot: its Login and
// its GameLoaded.
func loggedIn(when time.Time) []Event {
	l, g := login(0, pilot, pilotFID), loadedShip(0, pilot, pilotFID, 1000)
	l.At, g.At = when, when
	return []Event{l, g}
}

// signalsOf returns the signals of a State built from events, in one file, at
// a clock an hour after t0.
func signalsOf(events ...Event) Signals {
	return applied(events...).Signals(at(60))
}

// rowKeys returns the type, name and count of each row, for a failure that
// is read at a glance.
func rowKeys(rows []SignalRow) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = fmt.Sprintf("%s/%s/%d", r.Type, r.Name.Value, r.Count)
	}
	return out
}

// wantRows fails the test unless the rows' keys are want, in order.
func wantRows(t *testing.T, got Signals, want ...string) {
	t.Helper()
	if got.Known != KnownYes {
		t.Fatalf("signals not known (%v), want known", got.Known)
	}
	if keys := rowKeys(got.Rows); !slices.Equal(keys, want) && !(len(keys) == 0 && len(want) == 0) {
		t.Errorf("rows %v, want %v", keys, want)
	}
}

// TestSignalRules checks the list and the batch ahead, contract 3 of the plan
// of cycle 32: a signal line's own address says whose it is; a login empties
// them; the first place line since a login, or one of another system, makes
// its system the list's, taking the batch ahead when it is of that system.
func TestSignalRules(t *testing.T) {
	t.Run("a_batch_before_its_jump_line", func(t *testing.T) {
		events := append(loggedIn(at(0)),
			placedIn(at(1), "Sol", solAddress),
			signalLine(sec(5, 0), laveAddress, "NavBeacon", "Nav Beacon"),
			signalLine(sec(5, 0), laveAddress, "Combat", madeUpCombat),
		)
		// Written before the arrival, the batch is not shown under Sol.
		before := signalsOf(events...)
		if before.System != "Sol" || len(before.Rows) != 0 || before.NewestLine.Given {
			t.Errorf("before the jump: %+v; want Sol with no row", before)
		}
		got := signalsOf(append(events, jumpedTo(sec(5, 0), "Lave", laveAddress))...)
		wantRows(t, got, "NavBeacon/Nav Beacon/1", "Combat/"+madeUpCombat+"/1")
		if got.System != "Lave" || !got.Since.Equal(sec(5, 0)) || got.NewestLine != Some(sec(5, 0)) {
			t.Errorf("system %q since %v, newest %+v; want Lave since the jump, the newest line the batch's", got.System, got.Since, got.NewestLine)
		}
	})

	t.Run("a_login_batch_before_its_place_line", func(t *testing.T) {
		events := []Event{login(0, pilot, pilotFID), placedIn(at(1), "Sol", solAddress)}
		events = append(events, loggedIn(at(10))...)
		events = append(events, signalLine(sec(10, 1), solAddress, "StationCoriolis", "Made Up Port"))
		if got := signalsOf(events...); got.Known != NotWrittenYet {
			t.Errorf("before the login's place line: %v, want not written yet", got.Known)
		}
		got := signalsOf(append(events, placedIn(sec(10, 1), "Sol", solAddress))...)
		wantRows(t, got, "StationCoriolis/Made Up Port/1")
		if !got.Since.Equal(at(10)) {
			t.Errorf("since %v, want the login's time %v", got.Since, at(10))
		}
	})

	t.Run("a_line_of_the_system_held", func(t *testing.T) {
		got := signalsOf(append(loggedIn(at(0)),
			placedIn(at(1), "Sol", solAddress),
			signalLine(at(3), solAddress, "ResourceExtraction", madeUpResource),
		)...)
		wantRows(t, got, "ResourceExtraction/"+madeUpResource+"/1")
		if got.NewestLine != Some(at(3)) || !got.Since.Equal(at(0)) {
			t.Errorf("newest %+v since %v; want the line's time, since the login", got.NewestLine, got.Since)
		}
	})

	t.Run("a_jump_away_drops_the_list", func(t *testing.T) {
		got := signalsOf(append(loggedIn(at(0)),
			placedIn(at(1), "Sol", solAddress),
			signalLine(at(2), solAddress, "NavBeacon", "Nav Beacon"),
			signalLine(at(5), laveAddress, "Installation", "Made Up Installation"),
			jumpedTo(at(5), "Lave", laveAddress),
		)...)
		wantRows(t, got, "Installation/Made Up Installation/1")
	})

	t.Run("a_jump_with_no_batch_gives_an_empty_list", func(t *testing.T) {
		got := signalsOf(append(loggedIn(at(0)),
			placedIn(at(1), "Sol", solAddress),
			signalLine(at(2), solAddress, "NavBeacon", "Nav Beacon"),
			jumpedTo(at(5), "Lave", laveAddress),
		)...)
		wantRows(t, got)
		if got.System != "Lave" || !got.Since.Equal(at(5)) || got.NewestLine.Given || got.Rows == nil {
			t.Errorf("%+v; want Lave since the jump, an empty list and no newest line", got)
		}
	})

	t.Run("a_place_line_of_the_same_system_keeps_it", func(t *testing.T) {
		got := signalsOf(append(loggedIn(at(0)),
			jumpedTo(at(1), "Sol", solAddress),
			signalLine(at(2), solAddress, "NavBeacon", "Nav Beacon"),
			// A batch of another system that no place line takes.
			signalLine(at(3), laveAddress, "Installation", "Made Up Installation"),
			placedIn(at(4), "Sol A", solAddress),
		)...)
		wantRows(t, got, "NavBeacon/Nav Beacon/1")
		if got.System != "Sol A" || !got.Since.Equal(at(0)) {
			t.Errorf("system %q since %v; want the name the line gives, since the login", got.System, got.Since)
		}
		// The place line emptied the batch ahead: a later jump there finds none.
		got = signalsOf(append(loggedIn(at(0)),
			jumpedTo(at(1), "Sol", solAddress),
			signalLine(at(3), laveAddress, "Installation", "Made Up Installation"),
			placedIn(at(4), "Sol", solAddress),
			jumpedTo(at(5), "Lave", laveAddress),
		)...)
		wantRows(t, got)
	})

	t.Run("a_carrier_jump_is_a_place_line", func(t *testing.T) {
		got := signalsOf(append(loggedIn(at(0)),
			placedIn(at(1), "Sol", solAddress),
			signalLine(at(2), solAddress, "NavBeacon", "Nav Beacon"),
			signalLine(sec(5, 0), laveAddress, "NavBeacon", "Nav Beacon"),
			signalLine(sec(5, 0), laveAddress, "Combat", madeUpCombat),
			carrierJumpedTo(sec(5, 0), "Lave", laveAddress),
		)...)
		wantRows(t, got, "NavBeacon/Nav Beacon/1", "Combat/"+madeUpCombat+"/1")
		if got.System != "Lave" || !got.Since.Equal(sec(5, 0)) || got.NewestLine != Some(sec(5, 0)) {
			t.Errorf("system %q since %v, newest %+v; want Lave since the carrier jump, the newest line the batch's", got.System, got.Since, got.NewestLine)
		}
		// A carrier jump within the system held keeps the list and takes the
		// name it gives.
		got = signalsOf(append(loggedIn(at(0)),
			placedIn(at(1), "Sol", solAddress),
			signalLine(at(2), solAddress, "NavBeacon", "Nav Beacon"),
			carrierJumpedTo(at(4), "Sol A", solAddress),
		)...)
		wantRows(t, got, "NavBeacon/Nav Beacon/1")
		if got.System != "Sol A" || !got.Since.Equal(at(0)) {
			t.Errorf("system %q since %v; want the name the carrier jump gives, since the login", got.System, got.Since)
		}
	})

	t.Run("a_login_starts_anew", func(t *testing.T) {
		events := append(loggedIn(at(0)),
			placedIn(at(1), "Sol", solAddress),
			signalLine(at(2), solAddress, "NavBeacon", "Nav Beacon"),
		)
		events = append(events, loggedIn(at(30))...)
		if got := signalsOf(events...); got.Known != NotWrittenYet {
			t.Errorf("after a new login: %v, want not written yet", got.Known)
		}
		got := signalsOf(append(events, placedIn(at(31), "Sol", solAddress))...)
		wantRows(t, got)
		if !got.Since.Equal(at(30)) {
			t.Errorf("since %v, want the new login's time", got.Since)
		}
	})

	t.Run("a_line_of_another_system_changes_nothing_shown", func(t *testing.T) {
		events := append(loggedIn(at(0)),
			placedIn(at(1), "Sol", solAddress),
			signalLine(at(2), solAddress, "NavBeacon", "Nav Beacon"),
		)
		want := signalsOf(events...)
		for name, e := range map[string]Event{
			"another system's line": signalLine(at(3), laveAddress, "NavBeacon", "Nav Beacon"),
			"a death":               Died{Stamp: st(3)},
			"a docking":             Docked{Stamp: st(3), System: Some("Sol"), Address: Some(solAddress), StationName: "Made Up Port"},
			"the end of the login":  LoginListsArrived{Stamp: st(3)},
			"the game closed":       GameClosed{Stamp: st(3)},
			"leaving supercruise":   SupercruiseLeft{Stamp: st(3), System: Some("Sol"), Address: Some(solAddress)},
		} {
			if got := signalsOf(append(slices.Clip(events), e)...); !reflect.DeepEqual(got, want) {
				t.Errorf("%s: %+v, want %+v", name, got, want)
			}
		}
	})

	t.Run("the_batch_ahead_holds_one_system", func(t *testing.T) {
		events := append(loggedIn(at(0)),
			placedIn(at(1), "Sol", solAddress),
			signalLine(at(2), laveAddress, "NavBeacon", "Nav Beacon"),
			signalLine(at(3), achenarAddress, "Installation", "Made Up Installation"),
		)
		wantRows(t, signalsOf(append(slices.Clip(events), jumpedTo(at(4), "Lave", laveAddress))...))
		wantRows(t, signalsOf(append(slices.Clip(events), jumpedTo(at(4), "Achenar", achenarAddress))...),
			"Installation/Made Up Installation/1")
	})

	t.Run("a_line_with_no_address_or_type_changes_nothing", func(t *testing.T) {
		noAddress := signalLine(at(3), 0, "NavBeacon", "Nav Beacon")
		noAddress.Address = Opt[SystemAddress]{}
		noType := signalLine(at(3), achenarAddress, "", "")
		noType.Type = Opt[string]{}
		noTypeHere := signalLine(at(3), solAddress, "", "")
		noTypeHere.Type = Opt[string]{}
		events := append(loggedIn(at(0)),
			placedIn(at(1), "Sol", solAddress),
			signalLine(at(2), solAddress, "NavBeacon", "Nav Beacon"),
		)
		want := signalsOf(events...)
		for name, e := range map[string]Event{"no address": noAddress, "no type": noTypeHere} {
			if got := signalsOf(append(slices.Clip(events), e)...); !reflect.DeepEqual(got, want) {
				t.Errorf("a line with %s: %+v, want %+v", name, got, want)
			}
		}
		// Nor does such a line start the batch ahead anew.
		got := signalsOf(append(slices.Clip(events),
			signalLine(at(4), laveAddress, "Installation", "Made Up Installation"),
			noType, noAddress,
			jumpedTo(at(5), "Lave", laveAddress),
		)...)
		wantRows(t, got, "Installation/Made Up Installation/1")
	})

	t.Run("not_known_before_a_place_line", func(t *testing.T) {
		// A place from before the login is not the signals' system.
		events := []Event{login(0, pilot, pilotFID), placedIn(at(1), "Sol", solAddress)}
		events = append(events, loggedIn(at(10))...)
		events = append(events, signalLine(at(11), solAddress, "NavBeacon", "Nav Beacon"))
		s := applied(events...)
		if got := s.Signals(at(60)); got.Known != NotWrittenYet || got.Rows != nil || got.System != "" {
			t.Errorf("%+v; want not written yet, with no value", got)
		}
		if s.Place().Known != KnownYes {
			t.Error("the place from before the login is not held; the test proves nothing")
		}
	})

	t.Run("not_known_before_a_login", func(t *testing.T) {
		s := applied(placedIn(at(1), "Sol", solAddress), signalLine(at(2), solAddress, "NavBeacon", "Nav Beacon"))
		got := s.Signals(at(60))
		if got.Known != s.Place().Known || got.Known == KnownYes || got.Rows != nil {
			t.Errorf("%+v; want not known, for the reason the place is not (%v)", got, s.Place().Known)
		}
	})

	t.Run("another_commander", func(t *testing.T) {
		events := append(loggedIn(at(0)),
			placedIn(at(1), "Sol", solAddress),
			signalLine(at(2), solAddress, "NavBeacon", "Nav Beacon"),
			login(10, other, otherFID),
			signalLine(at(11), laveAddress, "Installation", "Made Up Installation"),
			placedIn(at(11), "Lave", laveAddress),
		)
		got := signalsOf(events...)
		wantRows(t, got, "Installation/Made Up Installation/1")
		if got.System != "Lave" || !got.Since.Equal(at(10)) {
			t.Errorf("the other commander's signals: %q since %v; want Lave since their login", got.System, got.Since)
		}
		// Back to the first: their login empties their own list.
		events = append(events, loggedIn(at(20))...)
		if got := signalsOf(events...); got.Known != NotWrittenYet {
			t.Errorf("the first commander back: %v, want not written yet", got.Known)
		}
		wantRows(t, signalsOf(append(events, placedIn(at(21), "Sol", solAddress))...))
	})
}

// TestSignalRows checks the rows of the list, contract 3.8 to 3.10 of the
// plan of cycle 32: a count is the largest number of a row's lines in one
// second, never a sum; a signal source is a row of its own; a full list takes
// no new row; and the rows are ordered.
func TestSignalRows(t *testing.T) {
	inSol := func(lines ...Event) Signals {
		return signalsOf(append(append(loggedIn(at(0)), placedIn(at(1), "Sol", solAddress)), lines...)...)
	}

	t.Run("listed_twice_is_counted_once", func(t *testing.T) {
		got := inSol(
			signalLine(sec(2, 0), solAddress, "Combat", madeUpCombat),
			signalLine(sec(2, 0), solAddress, "Combat", madeUpCombat),
			signalLine(sec(42, 0), solAddress, "Combat", madeUpCombat),
			signalLine(sec(42, 0), solAddress, "Combat", madeUpCombat),
		)
		wantRows(t, got, "Combat/"+madeUpCombat+"/2")
		if r := got.Rows[0]; !r.FirstListed.Equal(sec(2, 0)) || !r.LastListed.Equal(sec(42, 0)) {
			t.Errorf("first %v, last %v; want the first line's and the newest's", r.FirstListed, r.LastListed)
		}
	})

	t.Run("several_of_one_name_in_one_list", func(t *testing.T) {
		got := inSol(
			signalLine(sec(2, 0), solAddress, "Combat", madeUpCombat),
			signalLine(sec(2, 0), solAddress, "ResourceExtraction", madeUpResource),
			signalLine(sec(2, 0), solAddress, "Combat", madeUpCombat),
			signalLine(sec(2, 0), solAddress, "ResourceExtraction", "Resource Extraction Site [High]"),
			signalLine(sec(2, 0), solAddress, "Combat", madeUpCombat),
		)
		wantRows(t, got, "ResourceExtraction/Resource Extraction Site [High]/1",
			"ResourceExtraction/"+madeUpResource+"/1", "Combat/"+madeUpCombat+"/3")
	})

	t.Run("the_largest_list_counts", func(t *testing.T) {
		var lines []Event
		for i, n := range []int{2, 3, 1} {
			for range n {
				lines = append(lines, signalLine(sec(2+10*i, 0), solAddress, "Combat", madeUpCombat))
			}
		}
		wantRows(t, inSol(lines...), "Combat/"+madeUpCombat+"/3")
	})

	t.Run("a_list_split_over_two_seconds", func(t *testing.T) {
		got := inSol(
			signalLine(sec(2, 0), solAddress, "Combat", madeUpCombat),
			signalLine(sec(2, 0), solAddress, "Combat", madeUpCombat),
			signalLine(sec(2, 1), solAddress, "Combat", madeUpCombat),
		)
		wantRows(t, got, "Combat/"+madeUpCombat+"/2")
		// A fraction of a second is the same second.
		got = inSol(
			signalLine(sec(2, 0), solAddress, "Combat", madeUpCombat),
			signalLine(sec(2, 0).Add(500*time.Millisecond), solAddress, "Combat", madeUpCombat),
		)
		wantRows(t, got, "Combat/"+madeUpCombat+"/2")
	})

	t.Run("carriers_are_one_row_a_type", func(t *testing.T) {
		got := inSol(
			signalLine(sec(2, 0), solAddress, "FleetCarrier", ""),
			signalLine(sec(2, 0), solAddress, "SquadronCarrier", ""),
			signalLine(sec(2, 0), solAddress, "FleetCarrier", ""),
			signalLine(sec(2, 0), solAddress, "FleetCarrier", ""),
		)
		wantRows(t, got, "FleetCarrier//3", "SquadronCarrier//1")
		for _, r := range got.Rows {
			if r.Name.Given {
				t.Errorf("a %s row has a name", r.Type)
			}
		}
	})

	t.Run("a_type_not_on_the_list_is_warned", func(t *testing.T) {
		got := inSol(
			signalLine(sec(2, 0), solAddress, "MadeUpType", ""),
			signalLine(sec(2, 0), solAddress, "NavBeacon", "Nav Beacon"),
			signalLine(sec(2, 0), solAddress, "OtherMadeUpType", ""),
		)
		wantRows(t, got, "NavBeacon/Nav Beacon/1", "MadeUpType//1", "OtherMadeUpType//1")
		want := []Warning{{Kind: WarnSignalTypeNotListed, Count: 2}}
		if w := SignalWarnings(got.Rows); !reflect.DeepEqual(w, want) {
			t.Errorf("warnings %+v, want %+v", w, want)
		}
		if w := SignalWarnings(got.Rows[:2]); !reflect.DeepEqual(w, []Warning{{Kind: WarnSignalTypeNotListed, Count: 1}}) {
			t.Errorf("warnings of two rows shown, one of them unlisted: %+v", w)
		}
		if w := SignalWarnings(got.Rows[:1]); w != nil {
			t.Errorf("warnings of rows that leave the unlisted types out: %+v, want none", w)
		}
		// The view's Meta does not carry it: an answer gives it for its rows.
		tr := track(source(file(0, append(append(loggedIn(at(0)), placedIn(at(1), "Sol", solAddress)),
			signalLine(sec(2, 0), solAddress, "MadeUpType", ""))...)))
		v, err := tr.Signals(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if len(v.Signals.Rows) != 1 || slices.ContainsFunc(v.Warnings, func(w Warning) bool { return w.Kind == WarnSignalTypeNotListed }) {
			t.Errorf("rows %v, warnings %+v; want the row, and no warning of it in the Meta", rowKeys(v.Signals.Rows), v.Warnings)
		}
	})

	t.Run("a_signal_source_is_a_row_of_its_own", func(t *testing.T) {
		power := sourceLine(sec(2, 0), solAddress, 6000)
		power.SpawningFaction, power.SpawningState = Opt[string]{}, Opt[string]{}
		power.SpawningPower, power.OpposingPower = Some("Made Up Power"), Some("Other Made Up Power")
		combat := signalLine(sec(2, 0), solAddress, "Combat", madeUpCombat)
		combat.ThreatLevel, combat.SecondsLeft, combat.SpawningPower = Some(3), Some(60.0), Some("Made Up Power")
		got := inSol(sourceLine(sec(2, 0), solAddress, 6000), sourceLine(sec(2, 0), solAddress, 6000), power, combat)
		wantRows(t, got, "Combat/"+madeUpCombat+"/1", "USS/Unidentified signal source/1",
			"USS/Unidentified signal source/1", "USS/Unidentified signal source/1")
		if c := got.Rows[0]; c.ThreatLevel.Given || c.Expires.Given || c.SpawningPower.Given {
			t.Errorf("a row that is not a signal source kept a source's parts: %+v", c)
		}
		want := SignalRow{Type: "USS", Name: Some("Unidentified signal source"), Count: 1,
			FirstListed: sec(2, 0), LastListed: sec(2, 0), USSType: Some(madeUpSourceKind), ThreatLevel: Some(2),
			Expires: Some(sec(102, 0)), SpawningState: Some("None"), SpawningFaction: Some("Made Up Faction")}
		if !reflect.DeepEqual(got.Rows[1], want) {
			t.Errorf("signal source %+v\nwant %+v", got.Rows[1], want)
		}
		var powers int
		for _, r := range got.Rows[1:] {
			if r.SpawningPower == Some("Made Up Power") && r.OpposingPower == Some("Other Made Up Power") && !r.SpawningFaction.Given {
				powers++
			}
		}
		if powers != 1 {
			t.Errorf("%d rows of the Power's signal source, want 1", powers)
		}
	})

	t.Run("a_full_list_takes_no_new_row", func(t *testing.T) {
		var lines []Event
		for i := range MaxSignalsHeld {
			lines = append(lines, signalLine(sec(2, 0), solAddress, "Combat", fmt.Sprintf("Zone %03d", i)))
		}
		full := slices.Clone(lines)
		got := inSol(append(full,
			signalLine(sec(2, 0), solAddress, "Combat", "Zone over"),
			sourceLine(sec(2, 0), solAddress, 600),
			signalLine(sec(2, 0), solAddress, "Combat", "Zone 000"),
		)...)
		if len(got.Rows) != MaxSignalsHeld || got.LinesNotHeld != 2 {
			t.Fatalf("%d rows, %d lines not held; want %d and 2", len(got.Rows), got.LinesNotHeld, MaxSignalsHeld)
		}
		if got.Rows[0].Name != Some("Zone 000") || got.Rows[0].Count != 2 {
			t.Errorf("first row %+v; a full list still counts lines into its rows", got.Rows[0])
		}
		// The batch ahead too; its count goes with it.
		var ahead []Event
		for i := range MaxSignalsHeld + 1 {
			ahead = append(ahead, signalLine(sec(5, 0), laveAddress, "Combat", fmt.Sprintf("Zone %03d", i)))
		}
		got = inSol(append(ahead, jumpedTo(sec(5, 0), "Lave", laveAddress))...)
		if got.System != "Lave" || len(got.Rows) != MaxSignalsHeld || got.LinesNotHeld != 1 {
			t.Errorf("%q: %d rows, %d lines not held; want Lave, %d and 1", got.System, len(got.Rows), got.LinesNotHeld, MaxSignalsHeld)
		}
	})

	t.Run("rows_in_order", func(t *testing.T) {
		now := at(60)
		expired := func(minutes int) Event { return sourceLine(at(2), solAddress, float64((minutes-2)*60)) }
		noExpiry := sourceLine(at(2), solAddress, 0)
		noExpiry.SecondsLeft = Opt[float64]{}
		noExpiry.USSType = Some("No expiry")
		lines := []Event{
			expired(40), // expired at 40, before now
			signalLine(at(2), solAddress, "ZetaMadeUp", ""),
			expired(90), // not expired
			signalLine(at(2), solAddress, "Combat", "B Zone"),
			noExpiry,
			signalLine(at(2), solAddress, "FleetCarrier", ""),
			expired(50),
			signalLine(at(2), solAddress, "AlphaMadeUp", ""),
			signalLine(at(2), solAddress, "Combat", "A Zone"),
			expired(70),
			signalLine(at(2), solAddress, "NavBeacon", "Nav Beacon"),
			signalLine(at(2), solAddress, "StationCoriolis", "Made Up Port"),
			signalLine(at(2), solAddress, "SquadronCarrier", ""),
		}
		got := applied(append(append(loggedIn(at(0)), placedIn(at(1), "Sol", solAddress)), lines...)...).Signals(now)
		var keys []string
		for _, r := range got.Rows {
			k := r.Type + "/" + r.Name.Value
			if r.Type == "USS" {
				k = "USS/none"
				if r.Expires.Given {
					k = fmt.Sprintf("USS/%v/%v", r.Expires.Value.Sub(t0).Minutes(), r.Expired)
				}
			}
			keys = append(keys, k)
		}
		want := []string{
			"StationCoriolis/Made Up Port", "NavBeacon/Nav Beacon", "Combat/A Zone", "Combat/B Zone",
			"FleetCarrier/", "SquadronCarrier/", "AlphaMadeUp/", "ZetaMadeUp/",
			"USS/70/false", "USS/90/false", "USS/none",
			"USS/50/true", "USS/40/true",
		}
		if !slices.Equal(keys, want) {
			t.Errorf("rows in order %v\nwant %v", keys, want)
		}
	})
}

// TestSignalExpiry checks that a signal source expires on the clock the view
// is taken at, after its line's time plus its seconds left, and only with
// seconds left the rule takes: from zero to those of a hundred years.
func TestSignalExpiry(t *testing.T) {
	sourceAt := func(secondsLeft Opt[float64]) *State {
		e := sourceLine(at(2), solAddress, 0)
		e.SecondsLeft = secondsLeft
		return applied(append(loggedIn(at(0)), placedIn(at(1), "Sol", solAddress), e)...)
	}
	row := func(t *testing.T, s *State, now time.Time) SignalRow {
		t.Helper()
		got := s.Signals(now)
		if len(got.Rows) != 1 {
			t.Fatalf("%d rows, want the signal source's", len(got.Rows))
		}
		return got.Rows[0]
	}
	expiry := at(2).Add(600*time.Second + 500*time.Millisecond)
	s := sourceAt(Some(600.5))

	t.Run("not_expired_before", func(t *testing.T) {
		if r := row(t, s, expiry.Add(-time.Second)); r.Expires != Some(expiry) || r.Expired {
			t.Errorf("expires %+v, expired %v; want %v, not expired", r.Expires, r.Expired, expiry)
		}
	})
	t.Run("expired_after", func(t *testing.T) {
		if r := row(t, s, expiry.Add(time.Second)); !r.Expired {
			t.Error("not expired after its expiry")
		}
	})
	t.Run("at_the_very_second", func(t *testing.T) {
		if r := row(t, s, expiry); r.Expired {
			t.Error("expired at the very second of its expiry")
		}
	})
	t.Run("no_time_left_never_expires", func(t *testing.T) {
		if r := row(t, sourceAt(Opt[float64]{}), at(2).AddDate(200, 0, 0)); r.Expires.Given || r.Expired {
			t.Errorf("expires %+v, expired %v; want no expiry", r.Expires, r.Expired)
		}
	})
	t.Run("a_time_left_out_of_range", func(t *testing.T) {
		hundredYears := float64(maxSecondsPledged)
		for _, secs := range []float64{-1, -0.001, hundredYears + 1, 1e300} {
			if r := row(t, sourceAt(Some(secs)), at(2).AddDate(300, 0, 0)); r.Expires.Given || r.Expired {
				t.Errorf("%g seconds left: expires %+v, expired %v; want no expiry", secs, r.Expires, r.Expired)
			}
		}
		for _, secs := range []float64{0, hundredYears} {
			want := at(2).Add(time.Duration(secs) * time.Second)
			if r := row(t, sourceAt(Some(secs)), at(2)); r.Expires != Some(want) {
				t.Errorf("%g seconds left: expires %+v, want %v", secs, r.Expires, want)
			}
		}
	})
}

// TestSignalsNeedALoginAlone checks the question: it needs a login alone and
// reads no side file, and its answer does not depend on what was asked
// before.
func TestSignalsNeedALoginAlone(t *testing.T) {
	signalsFrom := func(t *testing.T, tr *Tracker) SignalsView {
		t.Helper()
		v, err := tr.Signals(t.Context())
		if err != nil {
			t.Fatalf("Signals: %v", err)
		}
		return v
	}
	older := func() *fakeFile {
		return file(-2, append(loggedIn(at(-2*1440)),
			placedIn(at(-2*1440+1), "Achenar", achenarAddress),
			signalLine(at(-2*1440+2), achenarAddress, "NavBeacon", "Nav Beacon"),
			Died{Stamp: st(-2*1440 + 3)})...)
	}
	newest := func() *fakeFile {
		return file(0, append(loggedIn(at(0)),
			signalLine(sec(1, 0), solAddress, "Installation", "Made Up Installation"),
			placedIn(sec(1, 0), "Sol", solAddress),
			LoginListsArrived{Stamp: st(1)})...)
	}

	t.Run("reads_the_newest_file_alone", func(t *testing.T) {
		src := source(older(), newest())
		v := signalsFrom(t, track(src))
		if src.olderCalls != 0 || v.Counts.FilesWalked != 1 {
			t.Errorf("%d Older calls, %d files walked; want 0 and 1", src.olderCalls, v.Counts.FilesWalked)
		}
		if src.statusCalls+src.modulePowerCalls+src.routeCalls+src.cargoCalls != 0 {
			t.Error("the signals question read a side file")
		}
		wantRows(t, v.Signals, "Installation/Made Up Installation/1")
	})

	t.Run("a_newest_file_with_no_login_reads_one_back", func(t *testing.T) {
		src := source(newest(), file(1))
		v := signalsFrom(t, track(src))
		if src.olderCalls != 1 || v.Counts.FilesWalked != 2 {
			t.Errorf("%d Older calls, %d files walked; want 1 and 2", src.olderCalls, v.Counts.FilesWalked)
		}
		wantRows(t, v.Signals, "Installation/Made Up Installation/1")
	})

	t.Run("the_same_whatever_was_asked_before", func(t *testing.T) {
		folders := map[string]func() *fakeSource{
			"placed": func() *fakeSource { return source(older(), newest()) },
			"no_place_since_the_login": func() *fakeSource {
				return source(older(), file(0, append(loggedIn(at(0)),
					signalLine(sec(1, 0), solAddress, "Installation", "Made Up Installation"))...))
			},
		}
		asked := map[string]func(t *testing.T, tr *Tracker){
			"status":       func(t *testing.T, tr *Tracker) { status(t, tr) },
			"vouchers":     func(t *testing.T, tr *Tracker) { vouchersFrom(t, tr) },
			"stored_ships": func(t *testing.T, tr *Tracker) { storedShipsFrom(t, tr) },
			"pledge":       func(t *testing.T, tr *Tracker) { pledgeFrom(t, tr) },
		}
		for name, folder := range folders {
			t.Run(name, func(t *testing.T) {
				first := signalsFrom(t, track(folder())).Signals
				if name == "placed" && len(first.Rows) != 1 {
					t.Fatalf("the folder's signals are %+v; the test compares nothing", first)
				}
				if name == "no_place_since_the_login" && first.Known != NotWrittenYet {
					t.Fatalf("signals %v with no place since the login, want not written yet", first.Known)
				}
				for question, ask := range asked {
					tr := track(folder())
					ask(t, tr)
					if got := signalsFrom(t, tr).Signals; !reflect.DeepEqual(got, first) {
						t.Errorf("after %s: %+v\nwant %+v, as when asked first", question, got, first)
					}
				}
			})
		}
	})
}
