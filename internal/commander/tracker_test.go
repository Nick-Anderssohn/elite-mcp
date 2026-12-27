package commander

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestLookBackIs180Days(t *testing.T) {
	if LookBack != 180*24*time.Hour {
		t.Errorf("LookBack = %v, want 180 days", LookBack)
	}
}

// found tests a need as the walk does: against the State built from the
// batches held.
func found(n Need, h []Batch) bool { return n.Found(replay(h), h) }

// legacyFile returns a file of a game version of the Legacy galaxy.
func legacyFile(days int, events ...Event) *fakeFile {
	f := file(days, events...)
	f.header.GameVersion = "3.8.0.407"
	return f
}

func TestNeeds(t *testing.T) {
	t.Run("login", func(t *testing.T) {
		if found(needLogin, nil) {
			t.Error("found a login with nothing held")
		}
		if found(needLogin, held(file(0, locatedIn(0, "Sol")))) {
			t.Error("found a login in a file that holds none")
		}
		if !found(needLogin, held(file(0, login(0, pilot, pilotFID)))) {
			t.Error("did not find the login held")
		}
		if found(needLogin, held(legacyFile(0, login(0, pilot, pilotFID)))) {
			t.Error("found a login in a Legacy file")
		}
		if found(needLogin, held(legacyFile(0, login(0, pilot, pilotFID)), part(1, 2, jumped(1440, "Sol")))) {
			t.Error("stopped at a continued part, with a login only in a Legacy file")
		}
	})
	t.Run("login_not_in_a_continued_part", func(t *testing.T) {
		partOne := part(0, 1, login(0, pilot, pilotFID))
		partTwo := part(0, 2, jumped(5, "Achenar"))
		newest := file(1, login(1440, pilot, pilotFID))
		if found(needLogin, held(partTwo)) {
			t.Error("found a login in a continued part that holds none")
		}
		if found(needLogin, held(partTwo, newest)) {
			t.Error("stopped at a continued part that holds no login, with a login in a newer file")
		}
		if !found(needLogin, held(partOne, partTwo, newest)) {
			t.Error("did not stop at part one")
		}
		if !found(needLogin, held(part(0, 2, login(0, pilot, pilotFID)), newest)) {
			t.Error("did not stop at a continued part that holds a login")
		}
	})
	t.Run("place", func(t *testing.T) {
		for name, e := range map[string]Event{
			"Located":       locatedIn(1, "Sol"),
			"Jumped":        jumped(1, "Sol"),
			"CarrierJumped": CarrierJumped{Stamp: st(1), System: "Sol"},
		} {
			if !found(needPlace, held(file(0, login(0, pilot, pilotFID), e))) {
				t.Errorf("%s of the current commander did not meet the need", name)
			}
		}
		if found(needPlace, held(file(0, login(0, pilot, pilotFID), Docked{Stamp: st(1), StationName: "Abraham Lincoln"}))) {
			t.Error("a Docked, which names no system that changes the place, met the need")
		}
		if found(needPlace, held(file(0, locatedIn(0, "Sol"), login(1, pilot, pilotFID)))) {
			t.Error("a place before any login met the need")
		}
		if found(needPlace, held(file(0, login(0, other, otherFID), locatedIn(1, "Sol"), login(2, pilot, pilotFID)))) {
			t.Error("another commander's place met the need")
		}
		if !found(needPlace, held(file(0, login(0, pilot, pilotFID), locatedIn(1, "Sol"), login(2, other, otherFID), login(3, pilot, pilotFID)))) {
			t.Error("the current commander's place from an earlier session did not meet the need")
		}
		if found(needPlace, held(legacyFile(0, login(0, pilot, pilotFID), locatedIn(1, "Sol")), file(1, login(1440, pilot, pilotFID)))) {
			t.Error("a place in a Legacy file met the need")
		}
		if !found(needPlace, held(file(0, login(0, pilot, pilotFID), locatedIn(1, "Sol")), legacyFile(1, login(1440, pilot, pilotFID)), file(2, login(2880, pilot, pilotFID)))) {
			t.Error("a Legacy file in between hid the current commander's place")
		}
	})
	t.Run("ship", func(t *testing.T) {
		for name, e := range map[string]Event{
			"GameLoaded":   loadedShip(1, pilot, pilotFID, 1000),
			"ShipSeen":     ShipSeen{Stamp: st(1), TypeCode: "sidewinder", ShipID: 1},
			"ShipSwitched": ShipSwitched{Stamp: st(1), TypeCode: "eagle", ShipID: 2},
		} {
			if !found(needShip, held(file(0, login(0, pilot, pilotFID), e))) {
				t.Errorf("%s of the current commander did not meet the need", name)
			}
		}
		if found(needShip, held(file(0, login(0, pilot, pilotFID), locatedIn(1, "Sol")))) {
			t.Error("met with no line that names a ship")
		}
		if found(needShip, held(file(0, login(0, other, otherFID), loadedShip(1, other, otherFID, 1), login(2, pilot, pilotFID)))) {
			t.Error("another commander's ship met the need")
		}
		if found(needShip, held(legacyFile(0, login(0, pilot, pilotFID), loadedShip(1, pilot, pilotFID, 1000)), file(1, login(1440, pilot, pilotFID)))) {
			t.Error("a ship in a Legacy file met the need")
		}
		if found(needShip, held(file(0, login(0, other, otherFID)), legacyFile(1, login(1440, pilot, pilotFID), loadedShip(1441, pilot, pilotFID, 1000)))) {
			t.Error("a ship after a login in a Legacy file met the need, for the commander of the login before it")
		}
	})
	t.Run("ship_not_a_suit", func(t *testing.T) {
		for _, vessel := range []string{"FlightSuit", "TacticalSuit_Class1", "TestBuggy", "Combat_Multicrew_SRV_01", "Adder_Taxi", "Independent_Fighter"} {
			if found(needShip, held(file(0, login(0, pilot, pilotFID), loadedIn(1, pilot, pilotFID, vessel, 1000)))) {
				t.Errorf("a login in %s met the ship need", vessel)
			}
		}
	})
	t.Run("loadout_of_the_current_ship", func(t *testing.T) {
		if !found(needLoadout, held(file(0, login(0, pilot, pilotFID), ShipSeen{Stamp: st(1), TypeCode: "sidewinder", ShipID: 1}))) {
			t.Error("a loadout line of the current ship did not meet the need")
		}
		for name, events := range map[string][]Event{
			"the ship alone": {login(0, pilot, pilotFID), loadedShip(0, pilot, pilotFID, 1000)},
			"another ship's loadout": {login(0, pilot, pilotFID), ShipSeen{Stamp: st(1), TypeCode: "sidewinder", ShipID: 1},
				ShipSwitched{Stamp: st(2), TypeCode: "eagle", ShipID: 2}},
			"another commander's loadout": {login(0, other, otherFID), ShipSeen{Stamp: st(1), TypeCode: "sidewinder", ShipID: 1},
				login(2, pilot, pilotFID), loadedShip(2, pilot, pilotFID, 1000)},
			"a loadout before any login": {ShipSeen{Stamp: st(0), TypeCode: "sidewinder", ShipID: 1},
				login(1, pilot, pilotFID), loadedShip(1, pilot, pilotFID, 1000)},
			"a suit": {login(0, pilot, pilotFID), loadedIn(0, pilot, pilotFID, "FlightSuit", 1000)},
		} {
			if found(needLoadout, held(file(0, events...))) {
				t.Errorf("%s met the need", name)
			}
		}
		if found(needLoadout, held(legacyFile(0, login(0, pilot, pilotFID), ShipSeen{Stamp: st(1), TypeCode: "sidewinder", ShipID: 1}),
			file(1, login(1440, pilot, pilotFID), loadedShip(1440, pilot, pilotFID, 1000)))) {
			t.Error("a loadout in a Legacy file met the need")
		}
		// The loadout of a ship switched back to, from an older file.
		if !found(needLoadout, held(file(0, session(0, pilot, pilotFID, "Sol", 1000)...),
			file(1, login(1440, pilot, pilotFID), ShipSwitched{Stamp: st(1441), TypeCode: "sidewinder", ShipID: 1}))) {
			t.Error("the loadout of the ship switched back to did not meet the need")
		}
	})
	t.Run("mission_list", needMissionListTest)
	t.Run("acceptance_of_each_listed_mission", needAcceptancesTest)
	t.Run("vouchers_since_the_last_death", needVouchersTest)
	t.Run("stored_module_list", needStoredModuleListTest)
	t.Run("stored_ship_list", needStoredShipListTest)
	t.Run("statistics", needStatisticsTest)
	t.Run("every_journal_file_inside_the_look_back", func(t *testing.T) {
		// Never met, whatever the state and the batches hold: the walk goes on
		// to the look-back cap or the oldest file.
		for name, h := range map[string][]Batch{
			"nothing":                  nil,
			"a session":                held(file(0, session(0, pilot, pilotFID, "Sol", 1000)...)),
			"both lists":               held(file(0, dockedAboard(moduleList(3), shipList(4, []ListedShip{aspHere()}))...)),
			"a death":                  held(file(0, login(0, pilot, pilotFID), Died{Stamp: st(1)})),
			"a legacy file":            held(legacyFile(0, login(0, pilot, pilotFID)), file(1, login(1440, pilot, pilotFID))),
			"every file of a folder":   held(moduleWalkFiles()...),
			"files past the look-back": held(namingFile(-181), file(0, session(0, pilot, pilotFID, "Sol", 1000)...)),
		} {
			if found(needWholeLookBack, h) {
				t.Errorf("%s met the need", name)
			}
		}
		if needWholeLookBack.Name != "every journal file inside the look-back" {
			t.Errorf("the need is named %q", needWholeLookBack.Name)
		}
	})
	t.Run("the_ship_at_the_power_files_time", func(t *testing.T) {
		need := needShipAtPowerFile(at(15))
		for name, events := range map[string][]Event{
			"the ship before the file":  {login(0, pilot, pilotFID), loadedShip(0, pilot, pilotFID, 1000)},
			"the ship at the file":      {login(0, pilot, pilotFID), loadedIn(0, pilot, pilotFID, "FlightSuit", 1000), ShipSeen{Stamp: st(15), TypeCode: "sidewinder", ShipID: 1}},
			"written while another one": {login(0, other, otherFID), loadedShip(0, other, otherFID, 1), login(20, pilot, pilotFID), loadedShip(20, pilot, pilotFID, 1000)},
			"another one played after":  {login(0, pilot, pilotFID), login(16, other, otherFID), login(20, pilot, pilotFID), loadedShip(20, pilot, pilotFID, 1000)},
		} {
			if !found(need, held(file(0, events...))) {
				t.Errorf("%s did not meet the need", name)
			}
		}
		for name, events := range map[string][]Event{
			"nothing":                  nil,
			"no login":                 {loadedShip(0, pilot, pilotFID, 1000)},
			"no ship":                  {login(0, pilot, pilotFID), locatedIn(1, "Sol")},
			"the ship after the file":  {login(20, pilot, pilotFID), loadedShip(20, pilot, pilotFID, 1000)},
			"a login in the SRV first": {login(0, pilot, pilotFID), loadedIn(0, pilot, pilotFID, "TestBuggy", 1000), ShipSeen{Stamp: st(16), TypeCode: "sidewinder", ShipID: 1}},
			"another one's ship before": {login(0, other, otherFID), loadedShip(0, other, otherFID, 1), login(10, pilot, pilotFID),
				loadedIn(10, pilot, pilotFID, "TestBuggy", 1000), ShipSeen{Stamp: st(20), TypeCode: "sidewinder", ShipID: 1}},
		} {
			if found(need, held(file(0, events...))) {
				t.Errorf("%s met the need", name)
			}
		}
		// Met once an older file shows the ship: the walk's case.
		if !found(need, held(file(0, session(0, pilot, pilotFID, "Sol", 1000)...), file(1, login(1440, pilot, pilotFID), loadedShip(1440, pilot, pilotFID, 1000)))) {
			t.Error("the ship in an older file did not meet the need")
		}
		if found(need, held(legacyFile(0, session(0, pilot, pilotFID, "Sol", 1000)...), file(1, login(1440, pilot, pilotFID), loadedShip(1440, pilot, pilotFID, 1000)))) {
			t.Error("the ship in a Legacy file met the need")
		}
		// A file absent or not ready adds no need; a file present adds this one.
		for name, f := range map[string]SideFile[ModulePower]{"absent": {}, "not_ready": {State: SideNotReady}} {
			if n := powerFileNeeds(f); len(n) != 0 {
				t.Errorf("a file %s adds the needs %v", name, n)
			}
		}
		if n := powerFileNeeds(powerFile(15)); len(n) != 1 || n[0].Name != need.Name {
			t.Errorf("a file present adds the needs %v, want the ship at its time", n)
		}
	})
	t.Run("pure", func(t *testing.T) {
		h := held(file(0, session(0, pilot, pilotFID, "Sol", 1000)...))
		before := slices.Clone(h)
		s := replay(h)
		for range 2 {
			if !needLogin.Found(s, h) || !needPlace.Found(s, h) || !needShip.Found(s, h) || !needShipAtPowerFile(at(5)).Found(s, h) {
				t.Fatal("a need was not met by a whole session")
			}
		}
		if !reflect.DeepEqual(h, before) {
			t.Error("a need changed the batches it was given")
		}
	})
}

// onFootLogin is a login on foot in Sol, with its lists: it names no ship.
func onFootLogin(minutes int, system string) []Event {
	return []Event{
		login(minutes, pilot, pilotFID),
		loadedIn(minutes, pilot, pilotFID, "FlightSuit", 2000),
		Located{Stamp: st(minutes + 1), System: system, Body: Some(system), BodyType: Some("Star"),
			Docked: Some(false), OnFoot: Some(true)},
		LoginListsArrived{Stamp: st(minutes + 1)},
	}
}

func TestWalkBack(t *testing.T) {
	t.Run("stops_when_all_is_found", func(t *testing.T) {
		src := source(
			file(0, session(0, pilot, pilotFID, "Sol", 1000)...),
			file(1, session(1440, pilot, pilotFID, "Achenar", 2000)...),
		)
		v := status(t, track(src))
		if src.olderCalls != 0 || v.Counts.FilesWalked != 1 {
			t.Errorf("Older called %d times, %d files walked; want 0 and 1", src.olderCalls, v.Counts.FilesWalked)
		}
		if v.Place.System != "Achenar" || v.Ship.Known != KnownYes {
			t.Errorf("place %q, ship %v; want Achenar and known", v.Place.System, v.Ship.Known)
		}
	})
	t.Run("goes_on_to_part_one", func(t *testing.T) {
		src := source(
			part(0, 1, session(0, pilot, pilotFID, "Sol", 1000)...),
			part(0, 2, jumped(30, "Achenar")),
			part(0, 3),
		)
		v := status(t, track(src))
		if src.olderCalls != 2 || v.Counts.FilesWalked != 3 {
			t.Errorf("Older called %d times, %d files walked; want 2 and 3", src.olderCalls, v.Counts.FilesWalked)
		}
		if v.Commander != pilot || v.Place.System != "Achenar" {
			t.Errorf("commander %q in %q; want %q in Achenar", v.Commander, v.Place.System, pilot)
		}
	})
	t.Run("place_during_a_login", func(t *testing.T) {
		src := source(
			file(0, session(0, pilot, pilotFID, "Sol", 1000)...),
			file(1, login(1440, pilot, pilotFID), loadedShip(1440, pilot, pilotFID, 2000)),
		)
		v := place(t, track(src))
		if v.Known != KnownYes || v.System != "Sol" || !v.LoginArriving {
			t.Errorf("place %v %q, login arriving %v; want Sol from the file before, during a login", v.Known, v.System, v.LoginArriving)
		}
		if v.Counts.FilesWalked != 2 {
			t.Errorf("%d files walked, want 2", v.Counts.FilesWalked)
		}
	})
	t.Run("ship_after_an_on_foot_login", func(t *testing.T) {
		src := source(
			file(0, session(0, pilot, pilotFID, "Sol", 1000)...),
			file(1, onFootLogin(1440, "Sol")...),
		)
		v := status(t, track(src))
		if v.Ship.Known != KnownYes || v.Ship.TypeName != "Sidewinder" || v.Ship.Name != Some("Made Up") {
			t.Errorf("ship %+v, want the Sidewinder of the older file", v.Ship)
		}
		if !v.Place.OnFoot || v.Credits.Amount != 2000 {
			t.Errorf("on foot %v, credits %d; want the newest login's", v.Place.OnFoot, v.Credits.Amount)
		}
	})
	t.Run("loadout_after_an_on_foot_login", func(t *testing.T) {
		src := source(
			file(0, aboard()...),
			file(1, onFootLogin(1440, "Sol")...),
		)
		v := loadout(t, track(src))
		if v.Loadout.Known != KnownYes || v.Loadout.ShipID != 1 || len(v.Loadout.Modules) != len(fitted()) || v.Ship.ID != Some(ShipID(1)) {
			t.Errorf("loadout %v of ship %d with %d modules, want ship 1's from the older file", v.Loadout.Known, v.Loadout.ShipID, len(v.Loadout.Modules))
		}
		if src.olderCalls != 1 || v.Counts.FilesWalked != 2 {
			t.Errorf("%d Older calls, %d files walked; want 1 and 2", src.olderCalls, v.Counts.FilesWalked)
		}
		// The ship's identity alone does not stop the walk: the loadout
		// is a file further back.
		src = source(
			file(0, aboard()...),
			file(1, session(1440, pilot, pilotFID, "Sol", 1000)[:4]...),
			file(2, onFootLogin(2880, "Sol")...),
		)
		if v := loadout(t, track(src)); v.Loadout.Known != KnownYes || v.Counts.FilesWalked != 3 {
			t.Errorf("loadout %v after %d files, want known after 3", v.Loadout.Known, v.Counts.FilesWalked)
		}
	})
	t.Run("stops_at_the_look_back", func(t *testing.T) {
		src := source(
			file(-181, session(0, pilot, pilotFID, "Sol", 1000)...),
			file(0, onFootLogin(10, "Sol")...),
		)
		v := status(t, track(src))
		if v.Ship.Known != BeyondLookBack {
			t.Errorf("ship %v, want %v", v.Ship.Known, BeyondLookBack)
		}
		if v.Counts.FilesWalked != 1 {
			t.Errorf("%d files walked, want 1: the file past the cap is not used", v.Counts.FilesWalked)
		}
		// A file exactly LookBack older is inside the cap.
		src = source(
			file(-180, session(0, pilot, pilotFID, "Sol", 1000)...),
			file(0, onFootLogin(10, "Sol")...),
		)
		if v := status(t, track(src)); v.Ship.Known != KnownYes {
			t.Errorf("ship %v in a file exactly LookBack older, want known", v.Ship.Known)
		}
	})
	t.Run("stops_when_files_run_out", func(t *testing.T) {
		src := source(file(0, onFootLogin(0, "Sol")...))
		tr := track(src)
		v := status(t, tr)
		if v.Ship.Known != NotInJournals || src.olderCalls != 1 {
			t.Errorf("ship %v after %d Older calls, want %v after 1", v.Ship.Known, src.olderCalls, NotInJournals)
		}
		status(t, tr)
		if src.olderCalls != 1 {
			t.Errorf("Older called again after it said there was no older file: %d calls", src.olderCalls)
		}
	})
	t.Run("deeper_question_extends_and_replays", func(t *testing.T) {
		src := source(
			file(0, session(0, pilot, pilotFID, "Sol", 1000)...),
			file(1, onFootLogin(1440, "Achenar")...),
		)
		tr := track(src)
		p := place(t, tr)
		if src.olderCalls != 0 || p.System != "Achenar" {
			t.Fatalf("Place: %d Older calls, in %q; want 0 and Achenar", src.olderCalls, p.System)
		}
		v := status(t, tr)
		if src.olderCalls != 1 || v.Counts.FilesWalked != 1 {
			t.Errorf("Status: %d Older calls, %d files walked; want 1 and 1", src.olderCalls, v.Counts.FilesWalked)
		}
		if v.Ship.Known != KnownYes || v.Ship.ID != Some(ShipID(1)) {
			t.Errorf("ship %+v, want the ship of the older file", v.Ship)
		}
		// Replayed oldest first: the older file's Sol does not win.
		if v.Place.System != "Achenar" || !v.Place.OnFoot || v.Credits.Amount != 2000 {
			t.Errorf("after the replay: %q, on foot %v, credits %d; want Achenar, true, 2000", v.Place.System, v.Place.OnFoot, v.Credits.Amount)
		}
		if p := place(t, tr); p.System != "Achenar" {
			t.Errorf("Place after the replay: %q, want Achenar", p.System)
		}
	})
	t.Run("acceptance_in_an_older_file", walkAcceptanceInAnOlderFile)
	t.Run("acceptance_beyond_the_look_back_leaves_a_stub", walkAcceptanceBeyondTheLookBack)
	t.Run("acceptance_in_no_file_leaves_a_stub", walkAcceptanceInNoFile)
	t.Run("acceptance_of_a_failed_mission_is_not_looked_for", walkFailedStubNotLookedFor)
	t.Run("vouchers_stop_at_a_death", walkVouchersStopAtADeath)
	t.Run("vouchers_go_to_the_look_back", walkVouchersGoToTheLookBack)
	t.Run("stored_modules_in_an_older_file", walkStoredModulesInAnOlderFile)
	t.Run("stored_ships_in_an_older_file", walkStoredShipsInAnOlderFile)
	t.Run("no_list_inside_the_look_back", walkNoListInsideTheLookBack)
	t.Run("ends_with_the_context", func(t *testing.T) {
		newest := file(1, login(1440, pilot, pilotFID), loadedIn(1440, pilot, pilotFID, "FlightSuit", 2000))
		src := source(file(0, session(0, pilot, pilotFID, "Sol", 1000)...), newest)
		tr := track(src)
		ctx, cancel := context.WithCancel(t.Context())
		src.onNewer = cancel // the context ends once Newer has handed over the newest file
		if _, err := tr.Status(ctx); !errors.Is(err, context.Canceled) {
			t.Fatalf("Status = %v, want the context's error", err)
		}
		if src.olderCalls != 0 {
			t.Errorf("Older called %d times after the context ended", src.olderCalls)
		}
		src.onNewer = nil
		v := status(t, tr)
		// What the first Newer handed over was kept: the newest login.
		if !v.LoginArriving || v.Credits.Amount != 2000 || v.Place.System != "Sol" {
			t.Errorf("after the ended call: arriving %v, credits %d, in %q; want true, 2000, Sol", v.LoginArriving, v.Credits.Amount, v.Place.System)
		}
	})
}

func TestNotFoundSaysWhy(t *testing.T) {
	t.Run("not_in_journals", func(t *testing.T) {
		v := status(t, track(source(file(0, onFootLogin(0, "Sol")...))))
		if v.Ship != (ShipIdentity{Known: NotInJournals}) {
			t.Errorf("ship %+v, want only Known %v", v.Ship, NotInJournals)
		}
	})
	t.Run("beyond_look_back", func(t *testing.T) {
		v := status(t, track(source(
			file(-200, session(0, pilot, pilotFID, "Sol", 1000)...),
			file(0, onFootLogin(0, "Sol")...),
		)))
		if v.Ship != (ShipIdentity{Known: BeyondLookBack}) {
			t.Errorf("ship %+v, want only Known %v", v.Ship, BeyondLookBack)
		}
	})
	t.Run("not_written_yet", func(t *testing.T) {
		v := status(t, track(source(file(0, login(0, pilot, pilotFID)))))
		if v.Place != (Place{Known: NotWrittenYet}) || v.Ship != (ShipIdentity{Known: NotWrittenYet}) ||
			v.Credits != (Credits{Known: NotWrittenYet}) || v.LegalState != (LegalState{Known: NotWrittenYet}) {
			t.Errorf("during the first login: place %+v, ship %+v, credits %+v, legal %+v; want each not written yet",
				v.Place, v.Ship, v.Credits, v.LegalState)
		}
	})
	t.Run("never_empty", func(t *testing.T) {
		// Every part of every view says whether it is known.
		for _, src := range []*fakeSource{
			source(file(0)),
			source(file(0, onFootLogin(0, "Sol")...)),
			source(file(0, session(0, pilot, pilotFID, "Sol", 1000)...)),
		} {
			v := status(t, track(src))
			for name, k := range map[string]Known{
				"place": v.Place.Known, "ship": v.Ship.Known, "credits": v.Credits.Known, "legal state": v.LegalState.Known,
			} {
				if k < KnownYes || k > NotWrittenYet {
					t.Errorf("%s has no Known: %d", name, k)
				}
			}
		}
	})
}

func TestLockCanBeLeftAtTheDeadline(t *testing.T) {
	src := source(file(0, session(0, pilot, pilotFID, "Sol", 1000)...))
	tr := track(src)
	ended, cancel := context.WithDeadline(t.Context(), time.Unix(1, 0))
	defer cancel()

	// While the first call holds the lock, a second call waits for it with
	// a context that has ended. It must give up, not wait for ever: the
	// call is made from inside the first, so a lock a waiter cannot leave
	// would never be freed.
	var waiterErr error
	waited := false
	src.onNewer = func() {
		if waited {
			return
		}
		waited = true
		_, waiterErr = tr.Status(ended)
	}
	if _, err := tr.Status(t.Context()); err != nil {
		t.Fatalf("the call holding the lock: %v", err)
	}
	if !waited || !errors.Is(waiterErr, context.DeadlineExceeded) {
		t.Errorf("the waiter returned %v, want the context's deadline error", waiterErr)
	}
	if src.newerCalls != 1 {
		t.Errorf("Newer called %d times, want 1: the waiter must not run", src.newerCalls)
	}

	// The lock is free again, and a call whose context has ended does not
	// run even then.
	if _, err := tr.Status(ended); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("a call with an ended context returned %v", err)
	}
	if src.newerCalls != 1 {
		t.Errorf("a call with an ended context read the source")
	}
	status(t, tr)
}

func TestViewIsACopy(t *testing.T) {
	f := file(0, session(0, pilot, pilotFID, "Sol", 1000)...)
	f.dropped = 2
	tr := track(source(f))
	v := status(t, tr)
	if len(v.Warnings) == 0 {
		t.Fatal("no warning to change")
	}
	want := status(t, tr)
	v.Warnings[0].Count = 99
	v.Warnings = append(v.Warnings, Warning{Kind: WarnLoginArriving})
	v.Place.System = "Changed"
	v.Ship.Name = Some("Changed")
	v.Commander = "Changed"
	got := status(t, tr)
	got.TakenAt, want.TakenAt = time.Time{}, time.Time{}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("changing a view changed the Tracker:\n got %+v\nwant %+v", got, want)
	}
	p := place(t, tr)
	p.System = "Changed"
	if place(t, tr).System != "Sol" {
		t.Error("changing a place view changed the Tracker")
	}
}

func TestReadCounts(t *testing.T) {
	older := file(0, session(0, pilot, pilotFID, "Sol", 1000)...) // 5 events and a header
	newest := file(1, login(1440, pilot, pilotFID), loadedIn(1440, pilot, pilotFID, "FlightSuit", 2000))
	newest.extra, newest.dropped = 3, 1 // 2 events, a header, 3 lines with no decoder, 1 bad
	src := source(older, newest)
	tr := track(src)

	if got, want := status(t, tr).Counts, (ReadCounts{Lines: 6 + 7, Dropped: 1, FilesWalked: 2}); got != want {
		t.Errorf("first call: %+v, want %+v", got, want)
	}
	src.add(newest, locatedIn(1441, "Sol"), LoginListsArrived{Stamp: st(1441)})
	if got, want := status(t, tr).Counts, (ReadCounts{Lines: 2, FilesWalked: 1}); got != want {
		t.Errorf("second call: %+v, want %+v", got, want)
	}
	if got := place(t, tr).Counts; got != (ReadCounts{}) {
		t.Errorf("a call with nothing new: %+v, want none", got)
	}
}

func TestStateAndTrackerAgree(t *testing.T) {
	files := func() []*fakeFile {
		legacy := file(1, session(1440, pilot, pilotFID, "Achenar", 7777)...)
		legacy.header.GameVersion = "3.8.0.407"
		bad := file(3, session(4320, other, otherFID, "Alioth", 3000)...)
		bad.dropped = 2
		return []*fakeFile{
			file(0, append(session(0, pilot, pilotFID, "Sol", 1000),
				GameLoaded{Stamp: st(5), AccountID: Some(pilotFID), Name: pilot, Vessel: Some("Eagle"),
					VesselName: Some("Eagle"), ShipID: Some(ShipID(2)), Credits: 1100},
				Docked{Stamp: st(6), StationName: "Abraham Lincoln", StationType: Some("Orbis")},
				ShipRenamed{Stamp: st(7), ShipID: 2, ShipName: Some("Second")},
				Undocked{Stamp: st(8)},
				jumped(9, "Alpha Centauri"),
				GameClosed{Stamp: st(10)})...),
			legacy,
			part(2, 1, append(onFootLogin(2880, "Barnard's Star"), Boarded{Stamp: st(2885)}, jumped(2890, "Wolf 359"))...),
			part(2, 2, TouchedDown{Stamp: st(2900), Body: Some("Wolf 359 1"), PlayerControlled: Some(true)},
				Disembarked{Stamp: st(2901), OnPlanet: Some(true), Body: Some("Wolf 359 1")}),
			bad,
			file(4, onFootLogin(5760, "Sol")...),
		}
	}

	// The Tracker, asked a question whose walk reaches the oldest file: the
	// current commander's ship is named only there.
	tr := track(source(files()...))
	v := status(t, tr)
	if v.Counts.FilesWalked != len(files()) {
		t.Fatalf("the Tracker walked %d files, want all %d", v.Counts.FilesWalked, len(files()))
	}

	// The exported state, driven one event at a time.
	s := NewState()
	replay := source(files()...)
	for _, f := range replay.files {
		b := replay.batch(f)
		events := b.Events
		b.Events = nil
		s.ApplyBatch(b)
		for _, e := range events {
			s.Apply(e)
		}
	}

	name, _ := s.Commander()
	got := StatusView{
		Meta: Meta{AsOf: s.AsOf(), TakenAt: v.TakenAt, Game: s.Game(), LoginArriving: s.LoginArriving(),
			Warnings: append(s.Warnings(), creditsWarnings(s.Credits())...), Counts: v.Counts},
		Commander: name, Place: s.Place(), Ship: s.Ship(), Credits: s.Credits(),
		LegalState: LegalState{Known: NotWrittenYet},
	}
	if !reflect.DeepEqual(got, v) {
		t.Errorf("the state driven event by event differs from the Tracker:\nstate   %+v\ntracker %+v", got, v)
	}
	if v.Ship.Name != Some("Second") || v.Ship.TypeName != "Eagle" || v.Place.System != "Sol" || v.Commander != pilot {
		t.Errorf("the Tracker's answer is not the one the files give: %+v", v)
	}
}

func TestNoViewHoldsTheAccountID(t *testing.T) {
	const marker = "FMARKERACCOUNT"
	f := file(0, append(session(0, pilot, marker, "Sol", 1000),
		MaterialsListed{Stamp: st(2), Materials: []MaterialAmount{{Name: "iron", Count: 3}}},
		activeList(3, listEntry(7, 60)), acceptance(4, 1, 600),
		// Ship 3 is listed, flown with a loadout line and stored again, so
		// that the questions by a ship's id have a ship in storage to show.
		shipList(4, []ListedShip{aspHere()}), swapTo(4, "asp", 3),
		ShipSeen{Stamp: st(4), TypeCode: "asp", ShipID: 3, ShipName: Some("Made Up Three"), ShipIdent: Some("TP-03"), Rebuy: Some(int64(9000))},
		ShipSwitched{Stamp: st(4), TypeCode: "sidewinder", ShipID: 1, StoreShipID: Some(ShipID(3)), StoreOldShip: Some("Asp"), MarketID: Some(lincolnMarket)},
		// A crime of each form and a payment matching nothing, so that the
		// fines and bounties hold a row and records of both kinds.
		fined(4, gaia, 100), newForm(4, entry(workers, 0, 50, false)), payment(4, CrimeBounty, consti),
		// A trade at a station with a government, so that the trades hold
		// every part of one.
		dockedAtMarket(4, tradeStation, tradeMarket, democracy),
		CommoditySold{Stamp: st(4), Code: "gold", Name: Some("Gold"), Count: 1, Price: 10, Total: 10, AvgPricePaid: 5,
			MarketID: Some(tradeMarket), BlackMarket: Some(true)},
		// A named body with a genus list, an analysis sold, one not sold and
		// a sale item matched to none, so that the exobiology ledger holds
		// every part of one.
		approached(4, "Testa", "Testa 3", bodyA), mapping(4, bodyA, tubusGenus, bacterialGenus),
		organic(4, "Log", tubus, bodyA), organic(4, "Sample", tubus, bodyA), organic(4, "Sample", tubus, bodyA),
		organic(4, "Analyse", tubus, bodyA), sale(4, item(tubus, tubusValue, 0), item(stratum, 1, 0)),
		organic(4, "Log", bacterium, bodyA), organic(4, "Sample", bacterium, bodyA), organic(4, "Sample", bacterium, bodyA),
		organic(4, "Analyse", bacterium, bodyA),
		// A statistics line, and a place line of the system the player is in
		// with a faction's figure, so that both records hold every part of one.
		statsListed(4, section("Exploration", figure("Systems_Visited", 12))),
		locatedWith(4, "Sol", factionsWith(reputed(gaia, 12.5))))...)
	f.dropped = 1
	src := source(f)
	src.status = SideFile[Status]{State: SidePresent, At: at(5),
		Value: Status{Balance: 5, HasBalance: true, LegalState: "Clean", HasLegalState: true}}
	src.modulePower = powerFile(5)
	src.route = routeFile()
	src.cargo = SideFile[CargoFile]{State: SidePresent, At: at(5), Value: CargoFile{Vessel: Some(CargoVesselShip),
		Inventory: []CargoItem{{Name: "gold", DisplayName: Some("Gold"), Count: 1, MissionID: Some(MissionID(7))}}}}
	tr := track(src)
	views := []any{status(t, tr), place(t, tr), loadout(t, tr)}
	if m, err := tr.Materials(t.Context()); err == nil {
		views = append(views, m)
	} else {
		t.Fatal(err)
	}
	if r, err := tr.Route(t.Context()); err == nil {
		views = append(views, r)
	} else {
		t.Fatal(err)
	}
	if c, err := tr.Cargo(t.Context()); err == nil {
		views = append(views, c)
	} else {
		t.Fatal(err)
	}
	if e, err := tr.EngineeringInputs(t.Context()); err == nil {
		views = append(views, e)
	} else {
		t.Fatal(err)
	}
	if m, err := tr.Missions(t.Context()); err == nil && m.Missions.Total == 2 {
		views = append(views, m)
	} else {
		t.Fatalf("Missions: %+v, %v; want two missions", m.Missions, err)
	}
	// JumpShip takes an id, so the reflection over the questions passes it by.
	if j := jumpShip(t, tr); j.Hold.Tonnes == Some(1) {
		views = append(views, j, jumpShip(t, tr, 1), jumpShip(t, tr, 3), jumpShip(t, tr, 99))
	} else {
		t.Fatalf("JumpShip: %+v; want the tonne of Cargo.json", j)
	}
	// A view of each case of a ship named by its id.
	for _, id := range []ShipID{1, 3, 99} {
		l := loadoutOfShip(t, tr, id)
		e := engineeringInputsOfShip(t, tr, id)
		views = append(views, l, e)
	}
	if l := loadoutOfShip(t, tr, 3); l.Whose != ShipInStorage || l.Loadout.Known != KnownYes {
		t.Fatalf("ship 3: whose %v, loadout %v; want a ship in storage with its loadout", l.Whose, l.Loadout.Known)
	}
	if s, err := tr.StoredShips(t.Context()); err == nil && shipOf(t, s.StoredShips, 3).Rebuy.Given {
		views = append(views, s)
	} else {
		t.Fatalf("StoredShips: %+v, %v; want ship 3 with its rebuy cost", s.StoredShips, err)
	}
	if f := finesFrom(t, tr); len(f.FinesAndBounties.Fines.Rows) == 1 && len(f.FinesAndBounties.Records) == 2 {
		views = append(views, f)
	} else {
		t.Fatalf("FinesAndBounties: %+v; want a row of fines and two records", f.FinesAndBounties)
	}
	if v := tradesFrom(t, tr); len(v.MarketTrades.Trades) == 1 && v.MarketTrades.Trades[0].Station.Given {
		views = append(views, v)
	} else {
		t.Fatalf("Trades: %+v; want one trade at its station", v.MarketTrades)
	}
	if v := exobiologyFrom(t, tr, ExobiologyQuery{}); len(v.Exobiology.Bodies) == 1 && len(v.Exobiology.Bodies[0].Runs) == 2 &&
		v.Exobiology.Bodies[0].Name.Given && v.Exobiology.Unmatched.Items == 1 && v.Exobiology.Totals.Unsold == 1 {
		views = append(views, v)
	} else {
		t.Fatalf("Exobiology: %+v; want a named body with an analysis sold and one not, and an item matched to none", v.Exobiology)
	}
	if v := statisticsFrom(t, tr); len(v.Statistics.Sections) == 1 {
		views = append(views, v, ChooseStatistics(v.Statistics, []string{"exploration", "unknown"}))
	} else {
		t.Fatalf("Statistics: %+v; want one section", v.Statistics)
	}
	if v := factionsFrom(t, tr, gaia, "Made Up Party"); len(v.Factions.Records) == 1 && len(v.Factions.NotSeen) == 1 {
		views = append(views, v)
	} else {
		t.Fatalf("FactionReputation: %+v; want one faction and a name not seen", v.Factions)
	}
	for _, v := range views {
		for _, s := range stringsIn(reflect.ValueOf(v)) {
			if strings.Contains(s, marker) {
				t.Errorf("%T holds the account id in %q", v, s)
			}
		}
	}
}

// stringsIn returns every string a value holds, however deep.
func stringsIn(v reflect.Value) []string {
	switch v.Kind() {
	case reflect.String:
		return []string{v.String()}
	case reflect.Struct:
		var out []string
		for i := range v.NumField() {
			out = append(out, stringsIn(v.Field(i))...)
		}
		return out
	case reflect.Slice, reflect.Array:
		var out []string
		for i := range v.Len() {
			out = append(out, stringsIn(v.Index(i))...)
		}
		return out
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return nil
		}
		return stringsIn(v.Elem())
	case reflect.Map:
		var out []string
		iter := v.MapRange()
		for iter.Next() {
			out = append(out, stringsIn(iter.Key())...)
			out = append(out, stringsIn(iter.Value())...)
		}
		return out
	}
	return nil
}

func TestAgeIsNeverBelowZero(t *testing.T) {
	ahead := Meta{AsOf: t0.Add(time.Second), TakenAt: t0}
	if got := ahead.Age(); got != 0 {
		t.Errorf("a line a second ahead of the clock: age %v, want 0", got)
	}
	if got := (Meta{TakenAt: t0}).Age(); got != 0 {
		t.Errorf("no line read: age %v, want 0", got)
	}
	if got := (Meta{AsOf: t0, TakenAt: t0.Add(90 * time.Second)}).Age(); got != 90*time.Second {
		t.Errorf("age %v, want 90s", got)
	}
	// Through the Tracker, on a clock behind the newest line.
	tr := NewTracker(source(file(0, session(0, pilot, pilotFID, "Sol", 1000)...)), fixedNow(t0))
	if v := status(t, tr); v.Age() != 0 || !v.AsOf.Equal(at(1)) {
		t.Errorf("as of %v, age %v; want %v and 0", v.AsOf, v.Age(), at(1))
	}
}
