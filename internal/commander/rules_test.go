package commander

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// The rules of docs/plan-milestone-2.md (in git at 2ee39ee), section 5.4, each on hand-built
// events.

// newLogin is a second login of the default commander, a day after the
// first, aboard another ship in another system: each line in turn.
func newLogin() []Event {
	return []Event{
		login(1440, pilot, pilotFID),
		GameLoaded{Stamp: st(1440), AccountID: Some(pilotFID), Name: pilot, Vessel: Some("Eagle"),
			VesselName: Some("Eagle"), ShipID: Some(ShipID(2)), ShipName: Some("Second"),
			ShipIdent: Some("TP-02"), Credits: 2000},
		locatedDocked(1441, "Achenar", "Made Up Port", "Coriolis"),
		LoginListsArrived{Stamp: st(1441)},
		ShipSeen{Stamp: st(1441), TypeCode: "eagle", ShipID: 2, ShipName: Some("Second"), ShipIdent: Some("TP-02")},
	}
}

func TestLoginArrivesInParts(t *testing.T) {
	lines := newLogin()
	names := []string{"Commander", "LoadGame", "Location", "Missions", "Loadout"}
	// check asserts the view of a login cut off after its first n lines.
	check := func(t *testing.T, v StatusView, n int) {
		t.Helper()
		wantArriving := n < 4
		wantCredits, wantShip, wantSystem := int64(1000), ShipID(1), "Sol"
		if n >= 2 {
			wantCredits, wantShip = 2000, 2
		}
		if n >= 3 {
			wantSystem = "Achenar"
		}
		if v.LoginArriving != wantArriving {
			t.Errorf("login arriving %v, want %v", v.LoginArriving, wantArriving)
		}
		if got := slices.ContainsFunc(v.Warnings, func(w Warning) bool { return w.Kind == WarnLoginArriving }); got != wantArriving {
			t.Errorf("login-arriving warning %v, want %v", got, wantArriving)
		}
		if v.Credits.Amount != wantCredits || v.Ship.ID != Some(wantShip) || v.Place.System != wantSystem {
			t.Errorf("credits %d, ship %d, in %q; want %d, %d, %q",
				v.Credits.Amount, v.Ship.ID.Value, v.Place.System, wantCredits, wantShip, wantSystem)
		}
		if v.Commander != pilot || v.Game != GameIsOpen {
			t.Errorf("commander %q, game %v; want %q, open", v.Commander, v.Game, pilot)
		}
	}
	for n := 1; n <= len(lines); n++ {
		t.Run("after_"+names[n-1], func(t *testing.T) {
			src := source(
				file(0, session(0, pilot, pilotFID, "Sol", 1000)...),
				file(1, lines[:n]...),
			)
			check(t, status(t, track(src)), n)
		})
	}
	t.Run("game_closed_before_the_lists", func(t *testing.T) {
		v := status(t, track(source(
			file(0, session(0, pilot, pilotFID, "Sol", 1000)...),
			file(1, lines[0], lines[1], GameClosed{Stamp: st(1442)}),
		)))
		if v.LoginArriving || v.Game != GameIsClosed {
			t.Errorf("arriving %v, game %v; a closed game has no login arriving", v.LoginArriving, v.Game)
		}
	})
	t.Run("cut_off_then_the_game_restarted", func(t *testing.T) {
		// The game stopped after LoadGame, with no Shutdown, and the new
		// game waits at the menu: its file holds only a header. Seen live,
		// the Tracker first reads the cut-off file as the newest one.
		for _, live := range []bool{false, true} {
			t.Run(map[bool]string{false: "walked_back", true: "seen_live"}[live], func(t *testing.T) {
				src := source(file(0, session(0, pilot, pilotFID, "Sol", 1000)...), file(1, lines[0], lines[1]))
				tr := track(src)
				if live {
					if v := status(t, tr); !v.LoginArriving {
						t.Fatal("the login was not arriving before the restart")
					}
				}
				src.files = append(src.files, file(2))
				v := status(t, tr)
				if v.LoginArriving || v.Game != GameIsStarting {
					t.Errorf("arriving %v, game %v; want no login arriving, starting", v.LoginArriving, v.Game)
				}
				if slices.ContainsFunc(v.Warnings, func(w Warning) bool { return w.Kind == WarnLoginArriving }) {
					t.Errorf("warnings %+v: a login cut off is not arriving", v.Warnings)
				}
				if v.Credits.Amount != 2000 || v.Ship.ID != Some(ShipID(2)) || v.Place.System != "Sol" {
					t.Errorf("credits %d, ship %d, in %q; want the cut-off login's 2000 and ship 2, still in Sol",
						v.Credits.Amount, v.Ship.ID.Value, v.Place.System)
				}
			})
		}
	})
	t.Run("cut_off_then_restarted_in_legacy", func(t *testing.T) {
		// As above, but the new game is in the Legacy galaxy. Its file is
		// skipped whole, and is the start of a new game's file all the same:
		// the login cut off ends there.
		for _, live := range []bool{false, true} {
			t.Run(map[bool]string{false: "walked_back", true: "seen_live"}[live], func(t *testing.T) {
				src := source(file(0, session(0, pilot, pilotFID, "Sol", 1000)...), file(1, lines[0], lines[1]))
				tr := track(src)
				if live {
					if v := status(t, tr); !v.LoginArriving {
						t.Fatal("the login was not arriving before the restart")
					}
				}
				src.files = append(src.files, legacyFile(2))
				v := status(t, tr)
				if v.LoginArriving {
					t.Error("the login cut off is still arriving after a restart in Legacy")
				}
				if slices.ContainsFunc(v.Warnings, func(w Warning) bool { return w.Kind == WarnLoginArriving }) {
					t.Errorf("warnings %+v: a login cut off is not arriving", v.Warnings)
				}
				if v.Credits.Amount != 2000 || v.Ship.ID != Some(ShipID(2)) || v.Place.System != "Sol" {
					t.Errorf("credits %d, ship %d, in %q; want the cut-off login's 2000 and ship 2, still in Sol",
						v.Credits.Amount, v.Ship.ID.Value, v.Place.System)
				}
			})
		}
	})
	t.Run("one_line_at_a_time", func(t *testing.T) {
		newest := file(1)
		src := source(file(0, session(0, pilot, pilotFID, "Sol", 1000)...), newest)
		tr := track(src)
		for n := 1; n <= len(lines); n++ {
			src.add(newest, lines[n-1])
			check(t, status(t, tr), n)
		}
	})
}

func TestPartialBlockAfterADeath(t *testing.T) {
	block := []Event{
		Died{Stamp: st(10)},
		Resurrected{Stamp: st(11)},
		locatedDocked(12, "Achenar", "Made Up Port", "Coriolis"),
		ShipSeen{Stamp: st(12), TypeCode: "eagle", ShipID: 2},
	}
	names := []string{"Died", "Resurrect", "Location", "Loadout"}
	before := append(session(0, pilot, pilotFID, "Sol", 1000),
		Docked{Stamp: st(5), StationName: "Abraham Lincoln", StationType: Some("Orbis")})
	for n := 1; n <= len(block); n++ {
		t.Run("after_"+names[n-1], func(t *testing.T) {
			v := status(t, track(source(file(0, append(slices.Clone(before), block[:n]...)...))))
			if v.LoginArriving {
				t.Error("a block after a death says a login is arriving")
			}
			wantSystem, wantDocked, wantShip := "Sol", false, ShipID(1)
			if n >= 3 {
				wantSystem, wantDocked = "Achenar", true
			}
			if n >= 4 {
				wantShip = 2
			}
			if v.Place.System != wantSystem || v.Place.Docked != wantDocked || v.Ship.ID != Some(wantShip) {
				t.Errorf("in %q docked %v, ship %d; want %q, %v, %d",
					v.Place.System, v.Place.Docked, v.Ship.ID.Value, wantSystem, wantDocked, wantShip)
			}
			if v.Credits.Amount != 1000 || v.Commander != pilot {
				t.Errorf("credits %d, commander %q: the parts the block does not write changed", v.Credits.Amount, v.Commander)
			}
		})
	}
}

func TestCommandersAreKeptApart(t *testing.T) {
	t.Run("interleaved_sessions", func(t *testing.T) {
		v := status(t, track(source(
			file(0, session(0, pilot, pilotFID, "Sol", 1000)...),
			file(1, session(1440, other, otherFID, "Achenar", 9000)...),
			file(2, login(2880, pilot, pilotFID), loadedIn(2880, pilot, pilotFID, "FlightSuit", 1200)),
		)))
		if v.Commander != pilot || v.Place.System != "Sol" || v.Credits.Amount != 1200 || v.Ship.Name != Some("Made Up") {
			t.Errorf("commander %q in %q with %d, ship %+v; want %q's own state", v.Commander, v.Place.System, v.Credits.Amount, v.Ship, pilot)
		}
	})
	t.Run("continued_part", func(t *testing.T) {
		v := status(t, track(source(
			file(0, session(0, pilot, pilotFID, "Sol", 1000)...),
			part(1, 1, session(1440, other, otherFID, "Achenar", 9000)...),
			part(1, 2, jumped(1500, "Alioth")),
		)))
		if v.Commander != other || v.Place.System != "Alioth" || v.Credits.Amount != 9000 {
			t.Errorf("commander %q in %q with %d; want the first part's commander in Alioth", v.Commander, v.Place.System, v.Credits.Amount)
		}
	})
	t.Run("two_logins_in_one_file", func(t *testing.T) {
		events := session(0, pilot, pilotFID, "Sol", 1000)
		events = append(events, session(10, other, otherFID, "Achenar", 9000)...)
		events = append(events, login(20, pilot, pilotFID), loadedIn(20, pilot, pilotFID, "FlightSuit", 1100))
		v := status(t, track(source(file(0, events...))))
		if v.Commander != pilot || v.Place.System != "Sol" || v.Credits.Amount != 1100 || !v.LoginArriving {
			t.Errorf("commander %q in %q with %d, arriving %v; want %q in Sol with 1100, arriving",
				v.Commander, v.Place.System, v.Credits.Amount, v.LoginArriving, pilot)
		}
	})
	t.Run("no_account_id", func(t *testing.T) {
		// A login that gives no account id is kept by the commander's name.
		noID := func(minutes int, name string) Login { return Login{Stamp: st(minutes), Name: name} }
		v := status(t, track(source(file(0,
			noID(0, pilot), loadedShip(0, pilot, "", 1000), locatedIn(1, "Sol"),
			noID(10, other), loadedShip(10, other, "", 9000), locatedIn(11, "Achenar"),
			noID(20, pilot), loadedIn(20, pilot, "", "FlightSuit", 1100),
		))))
		if v.Commander != pilot || v.Place.System != "Sol" || v.Ship.Name != Some("Made Up") {
			t.Errorf("commander %q in %q, ship %+v; want %q's own state", v.Commander, v.Place.System, v.Ship, pilot)
		}
	})
	t.Run("same_name_another_account", func(t *testing.T) {
		v := status(t, track(source(
			file(0, session(0, pilot, otherFID, "Achenar", 9000)...),
			file(1, login(1440, pilot, pilotFID), loadedIn(1440, pilot, pilotFID, "FlightSuit", 1100)),
		)))
		if v.Place.Known != NotWrittenYet || v.Ship.Known != NotInJournals {
			t.Errorf("place %+v, ship %+v: another account of the same name was served", v.Place, v.Ship)
		}
	})
}

func TestLegacyFileIsSkipped(t *testing.T) {
	legacy := file(1, session(1440, pilot, pilotFID, "Achenar", 7777)...)
	legacy.header.GameVersion = "3.8.0.407"
	legacy.dropped = 3
	v := status(t, track(source(
		file(0, session(0, pilot, pilotFID, "Sol", 1000)...),
		legacy,
		file(2, onFootLogin(2880, "Sol")[:2]...),
	)))
	if v.Place.System != "Sol" || v.Ship.Name != Some("Made Up") {
		t.Errorf("in %q, ship %+v: the Legacy file was applied", v.Place.System, v.Ship)
	}
	// The credits are the login's, and say so.
	if want := []Warning{{Kind: WarnLoginArriving}, {Kind: WarnCreditsFromLogin}}; !slices.Equal(v.Warnings, want) {
		t.Errorf("warnings %+v, want only %+v: a Legacy file's lines are not counted", v.Warnings, want)
	}
	for version, want := range map[string]bool{
		"3.8.0.407": true, "2.2": true, "4.0.0.0": false, "4.4.2.1": false, "10.0": false, "": false, "beta": false,
	} {
		if got := isLegacy(Header{Known: true, GameVersion: version}); got != want {
			t.Errorf("isLegacy(%q) = %v, want %v", version, got, want)
		}
	}
	if isLegacy(Header{GameVersion: "3.8"}) {
		t.Error("a header not read yet is Legacy")
	}
}

// unreadableCount returns the count of the warning about files that could
// not be read, and whether the warning was given.
func unreadableCount(ws []Warning) (int, bool) {
	for _, w := range ws {
		if w.Kind == WarnFilesUnreadable {
			return w.Count, true
		}
	}
	return 0, false
}

func TestUnreadableFileIsWarned(t *testing.T) {
	// files are, oldest first: a session aboard a ship in Sol; a file that
	// cannot be read; a login on foot in Achenar, which names no ship;
	// another file that cannot be read; a login not placed yet. Without
	// the two unreadable files they are the same journals.
	files := func(withUnreadable bool) []*fakeFile {
		unreadable := func(days int) *fakeFile {
			f := file(days, session(1440*days, other, otherFID, "Alioth", 9000)...)
			f.unreadable = true
			return f
		}
		fs := []*fakeFile{file(0, session(0, pilot, pilotFID, "Sol", 1000)...)}
		if withUnreadable {
			fs = append(fs, unreadable(1))
		}
		fs = append(fs, file(2, onFootLogin(2880, "Achenar")...))
		if withUnreadable {
			fs = append(fs, unreadable(3))
		}
		return append(fs, file(4, onFootLogin(5760, "Sol")[:2]...))
	}

	t.Run("counted_once_each_across_a_replay", func(t *testing.T) {
		tr := track(source(files(true)...))
		// The place is found in the file before the newer unreadable one.
		if n, ok := unreadableCount(place(t, tr).Warnings); !ok || n != 1 {
			t.Errorf("after the place: unreadable warning %v with count %d, want count 1", ok, n)
		}
		// The ship is found only past the older one: the walk goes deeper
		// and the state is replayed.
		v := status(t, tr)
		if v.Counts.FilesWalked != 2 {
			t.Errorf("the deeper walk read %d files, want the 2 older ones", v.Counts.FilesWalked)
		}
		if n, ok := unreadableCount(v.Warnings); !ok || n != 2 {
			t.Errorf("after the replay: unreadable warning %v with count %d, want count 2", ok, n)
		}
		if n, _ := unreadableCount(status(t, tr).Warnings); n != 2 {
			t.Errorf("asked again: unreadable count %d, want 2", n)
		}
	})
	t.Run("changes_nothing_else", func(t *testing.T) {
		with, without := status(t, track(source(files(true)...))), status(t, track(source(files(false)...)))
		for _, v := range []*StatusView{&with, &without} {
			v.Warnings = slices.DeleteFunc(v.Warnings, func(w Warning) bool { return w.Kind == WarnFilesUnreadable })
			v.Counts = ReadCounts{}
		}
		if !reflect.DeepEqual(with, without) {
			t.Errorf("an unreadable file changed the state:\nwith    %+v\nwithout %+v", with, without)
		}
		if with.Ship.ID != Some(ShipID(1)) || with.Commander != pilot {
			t.Errorf("ship %+v, commander %q: want the first session's ship", with.Ship, with.Commander)
		}
	})
	t.Run("cleared_when_the_file_reads", func(t *testing.T) {
		f := FileRef{NameTime: t0, Part: 1}
		g := FileRef{NameTime: at(60), Part: 1}
		h := Header{Known: true, GameVersion: "4.4.2.1", Part: 1}
		s := NewState()
		s.ApplyBatch(Batch{File: f, Header: h, Unreadable: true})
		if n, ok := unreadableCount(s.Warnings()); !ok || n != 1 {
			t.Errorf("one unreadable file: warning %v with count %d, want count 1", ok, n)
		}
		s.ApplyBatch(Batch{File: g, Header: h, Unreadable: true})
		if n, _ := unreadableCount(s.Warnings()); n != 2 {
			t.Errorf("two unreadable files: count %d, want 2", n)
		}
		s.ApplyBatch(Batch{File: f, Header: h, Events: []Event{login(1, pilot, pilotFID)}})
		if n, _ := unreadableCount(s.Warnings()); n != 1 {
			t.Errorf("one of two read later: count %d, want 1", n)
		}
		s.ApplyBatch(Batch{File: g, Header: h})
		if _, ok := unreadableCount(s.Warnings()); ok {
			t.Errorf("warnings %+v: both files read later, want no unreadable warning", s.Warnings())
		}
	})
}

func TestGameState(t *testing.T) {
	older := func() *fakeFile { return file(0, session(0, pilot, pilotFID, "Sol", 1000)...) }
	empty := file(1)
	empty.header = Header{}
	for _, c := range []struct {
		name  string
		files []*fakeFile
		want  GameState
	}{
		{"closed", []*fakeFile{file(0, append(session(0, pilot, pilotFID, "Sol", 1000), GameClosed{Stamp: st(5)})...)}, GameIsClosed},
		{"starting_empty_file", []*fakeFile{older(), empty}, GameIsStarting},
		{"starting_no_login_yet", []*fakeFile{older(), file(1)}, GameIsStarting},
		{"open", []*fakeFile{file(0, append(session(0, pilot, pilotFID, "Sol", 1000), GameClosed{Stamp: st(5)})...),
			file(1, session(1440, pilot, pilotFID, "Sol", 1000)...)}, GameIsOpen},
		{"open_in_a_continued_part", []*fakeFile{part(0, 1, session(0, pilot, pilotFID, "Sol", 1000)...), part(0, 2)}, GameIsOpen},
		{"open_after_a_login_still_arriving", []*fakeFile{older(), file(1, login(1440, pilot, pilotFID))}, GameIsOpen},
	} {
		t.Run(c.name, func(t *testing.T) {
			v := status(t, track(source(c.files...)))
			if v.Game != c.want {
				t.Errorf("game %v, want %v", v.Game, c.want)
			}
			if c.want == GameIsStarting && v.Place.System != "Sol" {
				t.Errorf("starting: in %q, want the state of the file before", v.Place.System)
			}
		})
	}
}

// fact names one of docked, landed and on foot.
type fact struct {
	name string
	of   func(Place) bool
}

var (
	docked = fact{"docked", func(p Place) bool { return p.Docked }}
	landed = fact{"landed", func(p Place) bool { return p.Landed }}
	onFoot = fact{"on foot", func(p Place) bool { return p.OnFoot }}
)

func TestDockedLandedOnFoot(t *testing.T) {
	base := []Event{login(0, pilot, pilotFID), loadedShip(0, pilot, pilotFID, 1000), locatedIn(1, "Sol")}
	with := func(e ...Event) []Event { return append(slices.Clone(base), e...) }
	dockedBase := with(Docked{Stamp: st(2), StationName: "Abraham Lincoln", StationType: Some("Orbis")})
	landedBase := with(TouchedDown{Stamp: st(2), Body: Some("Earth"), PlayerControlled: Some(true)})
	footBase := with(Disembarked{Stamp: st(2), OnPlanet: Some(true), Body: Some("Earth")})
	startedLanded := loadedShip(3, pilot, pilotFID, 1000)
	startedLanded.StartedLanded = Some(true)

	for _, c := range []struct {
		name   string
		before []Event
		event  Event
		fact   fact
		want   bool
	}{
		{"docked_set_by_Docked", base, Docked{Stamp: st(3), StationName: "Abraham Lincoln"}, docked, true},
		{"docked_set_by_a_Located_that_says_docked", base, locatedDocked(3, "Sol", "Abraham Lincoln", "Orbis"), docked, true},
		{"docked_set_by_a_CarrierJumped_that_says_docked", base, CarrierJumped{Stamp: st(3), System: "Achenar",
			Docked: Some(true), StationName: Some("X0X-00X"), StationType: Some("FleetCarrier")}, docked, true},
		{"docked_cleared_by_Undocked", dockedBase, Undocked{Stamp: st(3)}, docked, false},
		{"docked_cleared_by_a_Located_that_says_not_docked", dockedBase, locatedIn(3, "Sol"), docked, false},
		{"docked_cleared_by_Jumped", dockedBase, jumped(3, "Achenar"), docked, false},
		{"docked_cleared_by_Died", dockedBase, Died{Stamp: st(3)}, docked, false},

		{"landed_set_by_TouchedDown_at_the_controls", base, TouchedDown{Stamp: st(3), PlayerControlled: Some(true)}, landed, true},
		{"landed_not_set_by_TouchedDown_of_a_ship_sent_away", base, TouchedDown{Stamp: st(3), PlayerControlled: Some(false)}, landed, false},
		{"landed_set_by_a_GameLoaded_that_started_landed", base, startedLanded, landed, true},
		{"landed_cleared_by_a_GameLoaded_that_did_not", landedBase, loadedShip(3, pilot, pilotFID, 1000), landed, false},
		{"landed_cleared_by_LiftedOff_at_the_controls", landedBase, LiftedOff{Stamp: st(3), PlayerControlled: Some(true)}, landed, false},
		{"landed_kept_by_LiftedOff_of_a_ship_sent_away", landedBase, LiftedOff{Stamp: st(3), PlayerControlled: Some(false)}, landed, true},
		{"landed_cleared_by_SupercruiseEntered", landedBase, SupercruiseEntered{Stamp: st(3)}, landed, false},
		{"landed_cleared_by_Jumped", landedBase, jumped(3, "Achenar"), landed, false},
		{"landed_cleared_by_Docked", landedBase, Docked{Stamp: st(3), StationName: "Made Up Port"}, landed, false},
		{"landed_cleared_by_Died", landedBase, Died{Stamp: st(3)}, landed, false},

		{"on_foot_set_by_Disembarked", base, Disembarked{Stamp: st(3)}, onFoot, true},
		{"on_foot_set_by_Disembarked_from_the_SRV", base, Disembarked{Stamp: st(3), SRV: Some(true)}, onFoot, true},
		{"on_foot_set_by_a_Located_that_says_on_foot", base, Located{Stamp: st(3), System: "Sol", OnFoot: Some(true)}, onFoot, true},
		{"on_foot_cleared_by_Boarded", footBase, Boarded{Stamp: st(3)}, onFoot, false},
		{"on_foot_cleared_by_a_Located_that_does_not_say_on_foot", footBase, locatedIn(3, "Sol"), onFoot, false},
		{"on_foot_cleared_by_Died", footBase, Died{Stamp: st(3)}, onFoot, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := applied(c.before...)
			// A case that says the event keeps a fact starts from the
			// other value than the event would set; every other case
			// starts from the other value than it wants.
			keeps := strings.Contains(c.name, "_kept_") || strings.Contains(c.name, "_not_set_")
			if got := c.fact.of(s.Place()); got == c.want != keeps {
				t.Fatalf("%s is %v before the event: the case tests nothing", c.fact.name, got)
			}
			s.Apply(c.event)
			if got := c.fact.of(s.Place()); got != c.want {
				t.Errorf("%s = %v after %T, want %v", c.fact.name, got, c.event, c.want)
			}
		})
	}
}

func TestOnFootLoginInAStation(t *testing.T) {
	inStation := Located{Stamp: st(1441), System: "Sol", Body: Some("Abraham Lincoln"), BodyType: Some("Station"),
		Docked: Some(false), OnFoot: Some(true)}
	v := status(t, track(source(
		file(0, append(session(0, pilot, pilotFID, "Sol", 1000),
			Docked{Stamp: st(5), StationName: "Abraham Lincoln", StationType: Some("Orbis")},
			GameClosed{Stamp: st(6)})...),
		file(1, login(1440, pilot, pilotFID), loadedIn(1440, pilot, pilotFID, "FlightSuit", 1000),
			inStation, LoginListsArrived{Stamp: st(1441)}),
	)))
	want := Place{Known: KnownYes, System: "Sol", SeenAt: at(1441), Body: "Abraham Lincoln",
		Station: "Abraham Lincoln", StationType: "Orbis", OnFoot: true}
	if v.Place != want {
		t.Errorf("place\n got %+v\nwant %+v", v.Place, want)
	}
	// A station never seen before has no type.
	s := applied(login(0, pilot, pilotFID), inStation)
	if p := s.Place(); p.Station != "Abraham Lincoln" || p.StationType != "" || p.Docked {
		t.Errorf("place %+v, want the station from the body, with no type", p)
	}
}

func TestCarrierJumpWhileDocked(t *testing.T) {
	s := applied(login(0, pilot, pilotFID),
		Located{Stamp: st(1), System: "Sol", Body: Some("X0X-00X"), Docked: Some(true),
			StationName: Some("X0X-00X"), StationType: Some("FleetCarrier")},
		CarrierJumped{Stamp: st(20), System: "Achenar", Body: Some("Achenar"), Docked: Some(true),
			StationName: Some("X0X-00X"), StationType: Some("FleetCarrier")})
	want := Place{Known: KnownYes, System: "Achenar", SeenAt: at(20), Body: "Achenar",
		Station: "X0X-00X", StationType: "FleetCarrier", Docked: true}
	if p := s.Place(); p != want {
		t.Errorf("place\n got %+v\nwant %+v", p, want)
	}
}

func TestBodyAndStation(t *testing.T) {
	base := []Event{login(0, pilot, pilotFID), locatedIn(1, "Sol")} // the body is Sol, the star
	with := func(e ...Event) []Event { return append(slices.Clone(base), e...) }
	dockedAt := Docked{Stamp: st(2), System: Some("Sol"), StationName: "Abraham Lincoln", StationType: Some("Orbis")}
	for _, c := range []struct {
		name   string
		events []Event
		want   func(Place) string // "" when the place is right, else what is wrong
	}{
		{"body_from_Located", base, body("Sol")},
		{"body_from_SupercruiseLeft", with(SupercruiseLeft{Stamp: st(2), Body: Some("Earth")}), body("Earth")},
		{"body_from_BodyApproached", with(BodyApproached{Stamp: st(2), Body: "Mars"}), body("Mars")},
		{"body_from_TouchedDown", with(TouchedDown{Stamp: st(2), Body: Some("Moon")}), body("Moon")},
		{"body_from_Disembarked", with(Disembarked{Stamp: st(2), Body: Some("Europa")}), body("Europa")},
		{"body_cleared_by_BodyLeft", with(BodyApproached{Stamp: st(2), Body: "Mars"}, BodyLeft{Stamp: st(3)}), body("")},
		{"body_cleared_by_SupercruiseEntered", with(SupercruiseEntered{Stamp: st(2)}), body("")},
		{"body_cleared_by_Jumped", with(jumped(2, "Achenar")), body("")},
		{"body_moved_by_a_carrier_jump", with(CarrierJumped{Stamp: st(2), System: "Achenar", Body: Some("Achenar 1")}), body("Achenar 1")},
		{"station_named_while_docked", with(dockedAt), station("Abraham Lincoln", "Orbis")},
		{"station_not_named_after_undocking", with(dockedAt, Undocked{Stamp: st(3)}), station("", "")},
		{"station_not_named_in_space", base, station("", "")},
		{"station_named_on_foot_in_a_station", with(Disembarked{Stamp: st(2), OnStation: Some(true),
			StationName: Some("Made Up Port"), StationType: Some("Outpost")}), station("Made Up Port", "Outpost")},
		{"station_kept_on_foot_after_docking", with(dockedAt, Disembarked{Stamp: st(3), OnStation: Some(true),
			StationName: Some("Abraham Lincoln")}), station("Abraham Lincoln", "Orbis")},
		{"station_not_named_after_a_death", with(dockedAt, Died{Stamp: st(3)}), station("", "")},
		{"seen_at_follows_a_line_that_names_the_system", with(dockedAt), func(p Place) string {
			return check(p.SeenAt.Equal(at(2)), "seen at %v, want %v", p.SeenAt, at(2))
		}},
		{"seen_at_kept_by_a_line_that_names_another_system", with(Docked{Stamp: st(2), System: Some("Achenar"),
			StationName: "Made Up Port"}), func(p Place) string {
			return check(p.SeenAt.Equal(at(1)) && p.System == "Sol", "in %q seen at %v, want Sol at %v", p.System, p.SeenAt, at(1))
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if msg := c.want(applied(c.events...).Place()); msg != "" {
				t.Error(msg)
			}
		})
	}
}

func body(want string) func(Place) string {
	return func(p Place) string { return check(p.Body == want, "body %q, want %q", p.Body, want) }
}

func station(name, kind string) func(Place) string {
	return func(p Place) string {
		return check(p.Station == name && p.StationType == kind, "station %q of type %q, want %q of type %q", p.Station, p.StationType, name, kind)
	}
}

// check returns "" when ok holds, and the message otherwise.
func check(ok bool, format string, args ...any) string {
	if ok {
		return ""
	}
	return fmt.Sprintf(format, args...)
}

func TestLoginInAVesselThatIsNotAShip(t *testing.T) {
	for name, vessel := range map[string]string{
		"suit": "FlightSuit", "srv": "TestBuggy", "taxi": "Adder_Taxi", "fighter": "Independent_Fighter",
	} {
		t.Run(name, func(t *testing.T) {
			v := status(t, track(source(
				file(0, session(0, pilot, pilotFID, "Sol", 1000)...),
				file(1, login(1440, pilot, pilotFID), loadedIn(1440, pilot, pilotFID, vessel, 1500),
					locatedIn(1441, "Sol"), LoginListsArrived{Stamp: st(1441)}),
			)))
			want := ShipIdentity{Known: KnownYes, TypeCode: "sidewinder", TypeName: "Sidewinder",
				ID: Some(ShipID(1)), Name: Some("Made Up"), Ident: Some("TP-01")}
			if v.Ship != want {
				t.Errorf("ship\n got %+v\nwant %+v", v.Ship, want)
			}
			if v.Credits.Amount != 1500 {
				t.Errorf("credits %d, want the login's 1500", v.Credits.Amount)
			}
		})
	}
}

func TestShipIdentity(t *testing.T) {
	start := []Event{login(0, pilot, pilotFID), loadedShip(0, pilot, pilotFID, 1000)}
	with := func(e ...Event) []Event { return append(slices.Clone(start), e...) }
	eagle := ShipSeen{Stamp: st(1), TypeCode: "eagle", ShipID: 2, ShipName: Some("Second"), ShipIdent: Some("TP-02")}
	for _, c := range []struct {
		name   string
		events []Event
		want   ShipIdentity
	}{
		{"from_login", start, ShipIdentity{Known: KnownYes, TypeCode: "sidewinder", TypeName: "Sidewinder",
			ID: Some(ShipID(1)), Name: Some("Made Up"), Ident: Some("TP-01")}},
		{"from_loadout_line", []Event{login(0, pilot, pilotFID), eagle},
			ShipIdentity{Known: KnownYes, TypeCode: "eagle", TypeName: "eagle",
				ID: Some(ShipID(2)), Name: Some("Second"), Ident: Some("TP-02")}},
		{"after_a_swap", with(eagle, ShipSwitched{Stamp: st(2), TypeCode: "SideWinder", ShipID: 1},
			ShipSwitched{Stamp: st(3), TypeCode: "Eagle", ShipID: 2}),
			ShipIdentity{Known: KnownYes, TypeCode: "eagle", TypeName: "Eagle",
				ID: Some(ShipID(2)), Name: Some("Second"), Ident: Some("TP-02")}},
		{"after_a_new_ship", with(ShipSwitched{Stamp: st(2), TypeCode: "CobraMkIII", TypeName: Some("Cobra Mk III"), ShipID: 3}),
			ShipIdentity{Known: KnownYes, TypeCode: "cobramkiii", TypeName: "Cobra Mk III", ID: Some(ShipID(3))}},
		{"renamed", with(ShipRenamed{Stamp: st(2), ShipID: 1, ShipName: Some("Renamed"), ShipIdent: Some("TP-09")},
			ShipRenamed{Stamp: st(3), ShipID: 2, ShipName: Some("Not Flown")}),
			ShipIdentity{Known: KnownYes, TypeCode: "sidewinder", TypeName: "Sidewinder",
				ID: Some(ShipID(1)), Name: Some("Renamed"), Ident: Some("TP-09")}},
		{"renamed_while_stored", with(ShipRenamed{Stamp: st(2), ShipID: 4, ShipName: Some("Stored")},
			ShipSwitched{Stamp: st(3), TypeCode: "Eagle", TypeName: Some("Eagle"), ShipID: 4}),
			ShipIdentity{Known: KnownYes, TypeCode: "eagle", TypeName: "Eagle", ID: Some(ShipID(4)), Name: Some("Stored")}},
		{"display_name_is_remembered", with(
			ShipSeen{Stamp: st(1), TypeCode: "sidewinder", ShipID: 1, ShipName: Some("Made Up"), ShipIdent: Some("TP-01")}),
			ShipIdentity{Known: KnownYes, TypeCode: "sidewinder", TypeName: "Sidewinder",
				ID: Some(ShipID(1)), Name: Some("Made Up"), Ident: Some("TP-01")}},
		{"code_shown_when_no_display_name", []Event{login(0, pilot, pilotFID),
			ShipSeen{Stamp: st(1), TypeCode: "Empire_Courier", ShipID: 5}},
			ShipIdentity{Known: KnownYes, TypeCode: "empire_courier", TypeName: "Empire_Courier", ID: Some(ShipID(5))}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := applied(c.events...).Ship(); got != c.want {
				t.Errorf("ship\n got %+v\nwant %+v", got, c.want)
			}
		})
	}
}

// statusFile returns a Status.json read whole, stamped at minutes.
func statusFile(minutes int, v Status) SideFile[Status] {
	return SideFile[Status]{State: SidePresent, At: at(minutes), Value: v}
}

// withStatus asks Status of a Tracker over one whole session, which logged
// in at minute 10 with 1,000 credits, and the given Status.json.
func withStatus(t *testing.T, f SideFile[Status]) StatusView {
	t.Helper()
	src := source(file(0, session(10, pilot, pilotFID, "Sol", 1000)...))
	src.status = f
	return status(t, track(src))
}

func TestCredits(t *testing.T) {
	balance := Status{Balance: 5000, HasBalance: true}
	fromLogin := Warning{Kind: WarnCreditsFromLogin}
	t.Run("as_of_login", func(t *testing.T) {
		v := withStatus(t, SideFile[Status]{})
		if want := (Credits{Known: KnownYes, Amount: 1000, At: at(10)}); v.Credits != want {
			t.Errorf("credits %+v, want %+v", v.Credits, want)
		}
		if !slices.Contains(v.Warnings, fromLogin) {
			t.Errorf("warnings %+v, want the credits from the login", v.Warnings)
		}
	})
	t.Run("status_file_without_a_balance", func(t *testing.T) {
		// The closed game writes Status.json with no balance: the login's
		// balance is given, with the warning.
		v := withStatus(t, statusFile(30, Status{}))
		if want := (Credits{Known: KnownYes, Amount: 1000, At: at(10)}); v.Credits != want {
			t.Errorf("credits %+v, want %+v", v.Credits, want)
		}
		n := 0
		for _, w := range v.Warnings {
			if w.Kind == WarnCreditsFromLogin {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%d warnings of the credits from the login in %+v, want 1", n, v.Warnings)
		}
	})
	t.Run("status_file_not_older", func(t *testing.T) {
		for _, minute := range []int{10, 30} {
			v := withStatus(t, statusFile(minute, balance))
			if want := (Credits{Known: KnownYes, Amount: 5000, At: at(minute), FromStatusFile: true}); v.Credits != want {
				t.Errorf("status file at minute %d: credits %+v, want %+v", minute, v.Credits, want)
			}
			if slices.Contains(v.Warnings, fromLogin) {
				t.Errorf("status file at minute %d: warnings %+v, want none of the credits from the login", minute, v.Warnings)
			}
		}
	})
	t.Run("status_file_before_the_login_is_loaded", func(t *testing.T) {
		// No GameLoaded is held: the balance of this commander's own file
		// is the only one there is.
		src := source(file(0, login(10, pilot, pilotFID)))
		src.status = statusFile(11, balance)
		v := status(t, track(src))
		if want := (Credits{Known: KnownYes, Amount: 5000, At: at(11), FromStatusFile: true}); v.Credits != want {
			t.Errorf("credits %+v, want %+v", v.Credits, want)
		}
		src = source(file(0, login(10, pilot, pilotFID)))
		src.status = statusFile(9, balance) // whose, no login held says
		v = status(t, track(src))
		if v.Credits.Known != NotWrittenYet {
			t.Errorf("credits %+v from a file older than every login held, want not written yet", v.Credits)
		}
		if slices.Contains(v.Warnings, fromLogin) {
			t.Errorf("credits not known: warnings %+v, want none of the credits from the login", v.Warnings)
		}
	})
	t.Run("status_file_older", func(t *testing.T) {
		v := withStatus(t, statusFile(9, balance))
		if want := (Credits{Known: KnownYes, Amount: 1000, At: at(10)}); v.Credits != want {
			t.Errorf("credits %+v, want %+v", v.Credits, want)
		}
		if !slices.Contains(v.Warnings, fromLogin) {
			t.Errorf("warnings %+v, want the credits from the login", v.Warnings)
		}
	})
}

func TestLegalState(t *testing.T) {
	v := withStatus(t, statusFile(30, Status{LegalState: "Wanted", HasLegalState: true}))
	if want := (LegalState{Known: KnownYes, Value: "Wanted", At: at(30)}); v.LegalState != want {
		t.Errorf("legal state %+v, want %+v", v.LegalState, want)
	}
	// Older than the login: the legal state is still the file's.
	if v := withStatus(t, statusFile(5, Status{LegalState: "Clean", HasLegalState: true})); v.LegalState.Value != "Clean" {
		t.Errorf("legal state %+v from an older file, want Clean", v.LegalState)
	}
	if v := withStatus(t, SideFile[Status]{}); v.LegalState != (LegalState{Known: NotWrittenYet}) {
		t.Errorf("no status file: legal state %+v, want not written yet", v.LegalState)
	}
	v = withStatus(t, SideFile[Status]{State: SideNotReady})
	if v.LegalState != (LegalState{Known: NotWrittenYet}) || v.Credits.FromStatusFile {
		t.Errorf("a status file not ready: legal %+v, credits %+v", v.LegalState, v.Credits)
	}
	if !slices.Contains(v.Warnings, Warning{Kind: WarnSideFileNotReady, File: StatusSideFile}) {
		t.Errorf("warnings %+v, want the status file not ready", v.Warnings)
	}
}

func TestLegalStateWords(t *testing.T) {
	notListed := Warning{Kind: WarnLegalStateNotListed}
	// Each file holds a balance too, so that the credits are the file's and
	// give no warning of their own.
	legal := func(word string) SideFile[Status] {
		return statusFile(30, Status{LegalState: word, HasLegalState: true, Balance: 5000, HasBalance: true})
	}
	t.Run("the_list", func(t *testing.T) {
		want := []string{"Clean", "IllegalCargo", "Speeding", "Wanted", "Hostile", "PassengerWanted", "Warrant", "Allied", "Thargoid"}
		got := AllLegalStateWords()
		if !slices.Equal(got, want) {
			t.Errorf("AllLegalStateWords() = %v, want %v", got, want)
		}
		got[0] = "changed"
		if AllLegalStateWords()[0] != "Clean" {
			t.Error("AllLegalStateWords shares its slice with its callers")
		}
	})
	t.Run("listed", func(t *testing.T) {
		for _, word := range AllLegalStateWords() {
			v := withStatus(t, legal(word))
			if want := (LegalState{Known: KnownYes, Value: word, At: at(30)}); v.LegalState != want {
				t.Errorf("%s: legal state %+v, want %+v", word, v.LegalState, want)
			}
			if slices.Contains(v.Warnings, notListed) {
				t.Errorf("%s: warnings %+v, want none for a listed word", word, v.Warnings)
			}
		}
	})
	t.Run("listed_in_another_case", func(t *testing.T) {
		for _, word := range []string{"allied", "HOSTILE", "passengerwanted"} {
			v := withStatus(t, legal(word))
			if v.LegalState != (LegalState{Known: KnownYes, Value: word, At: at(30)}) || len(v.Warnings) != 0 {
				t.Errorf("%s: legal state %+v, warnings %+v; want it as written, with no warning", word, v.LegalState, v.Warnings)
			}
		}
	})
	t.Run("not_listed", func(t *testing.T) {
		v := withStatus(t, legal("Pardoned"))
		if want := (LegalState{Known: KnownYes, Value: "Pardoned", At: at(30)}); v.LegalState != want {
			t.Errorf("legal state %+v, want %+v: a word not listed is passed on as written", v.LegalState, want)
		}
		if !slices.Equal(v.Warnings, []Warning{notListed}) {
			t.Errorf("warnings %+v, want only %v", v.Warnings, notListed)
		}
	})
	t.Run("not_listed_reaches_the_cargo_view", func(t *testing.T) {
		src := source(file(0, aboard()...))
		src.cargo = cargoFile(5, CargoVesselShip, painite)
		src.status = statusFile(6, Status{LegalState: "Pardoned", HasLegalState: true})
		v := askCargo(t, track(src))
		if v.LegalState != (LegalState{Known: KnownYes, Value: "Pardoned", At: at(6)}) {
			t.Errorf("legal state %+v, want the word as written", v.LegalState)
		}
		if !slices.Contains(v.Warnings, notListed) {
			t.Errorf("warnings %+v, want %v", v.Warnings, notListed)
		}
	})
	for _, c := range []struct{ name, word string }{{"empty", ""}, {"only_spaces", "  \t "}} {
		t.Run(c.name, func(t *testing.T) {
			v := withStatus(t, legal(c.word))
			// The reason a file that holds no legal state gives.
			absent := withStatus(t, statusFile(30, Status{}))
			if v.LegalState != absent.LegalState || v.LegalState != (LegalState{Known: NotWrittenYet}) {
				t.Errorf("legal state %+v, want %+v, as a file with no legal state gives", v.LegalState, absent.LegalState)
			}
			if len(v.Warnings) != 0 {
				t.Errorf("warnings %+v, want none", v.Warnings)
			}
		})
	}
}

func TestStatusFileOfAClosedGame(t *testing.T) {
	v := withStatus(t, statusFile(5, Status{}))
	if v.Credits != (Credits{Known: KnownYes, Amount: 1000, At: at(10)}) || v.LegalState != (LegalState{Known: NotWrittenYet}) {
		t.Errorf("credits %+v, legal %+v; want the login's credits and no legal state", v.Credits, v.LegalState)
	}
	// The login's balance is all there is, and the answer says so.
	if want := []Warning{{Kind: WarnCreditsFromLogin}}; !slices.Equal(v.Warnings, want) {
		t.Errorf("warnings %+v, want only %+v", v.Warnings, want)
	}
}

func TestSideFileOfAnotherCommanderIsDiscarded(t *testing.T) {
	events := append(session(0, other, otherFID, "Achenar", 9000), session(20, pilot, pilotFID, "Sol", 1000)...)
	full := Status{Balance: 9999, HasBalance: true, LegalState: "Wanted", HasLegalState: true}
	ask := func(f SideFile[Status]) StatusView {
		src := source(file(0, events...))
		src.status = f
		return status(t, track(src))
	}
	v := ask(statusFile(10, full)) // written while the other commander played
	if v.Credits != (Credits{Known: KnownYes, Amount: 1000, At: at(20)}) || v.LegalState != (LegalState{Known: NotWrittenYet}) {
		t.Errorf("credits %+v, legal %+v: the other commander's file was used", v.Credits, v.LegalState)
	}
	if !slices.Contains(v.Warnings, Warning{Kind: WarnSideFileOfAnotherCommander, File: StatusSideFile}) {
		t.Errorf("warnings %+v, want the discarded file", v.Warnings)
	}
	v = ask(statusFile(25, full)) // written after this commander's login
	if v.Credits.Amount != 9999 || v.LegalState.Value != "Wanted" || len(v.Warnings) != 0 {
		t.Errorf("credits %+v, legal %+v, warnings %+v: this commander's own file was not used", v.Credits, v.LegalState, v.Warnings)
	}
}

func TestValuesHaveNames(t *testing.T) {
	for _, c := range []struct {
		got, want string
	}{
		{KnownYes.String(), "known"},
		{NotInJournals.String(), "not in any journal file"},
		{BeyondLookBack.String(), "not in the look-back"},
		{NotWrittenYet.String(), "not written yet"},
		{NotKnownSinceAChange.String(), "not known since a change"},
		{NotInTable.String(), "not in a table"},
		{NotLookedFor.String(), "not looked for"},
		{PowerPlantNotListed.String(), "power plant not listed"},
		{PowerFileOfAnotherShip.String(), "power file of another ship"},
		{NotTheShipFlown.String(), "not the ship flown"},
		{MarketIDNotGiven.String(), "market id not given"},
		{Known(0).String(), "unknown Known"},
		{TheShipFlown.String(), "the ship flown"},
		{ShipInStorage.String(), "a ship in storage"},
		{NotThePlayersShip.String(), "not one of the player's ships"},
		{ShipCannotBeTold.String(), "cannot be told"},
		{WhoseShip(0).String(), "unknown whose ship"},
		{GameIsClosed.String(), "closed"},
		{GameIsStarting.String(), "starting"},
		{GameIsOpen.String(), "open"},
		{GameState(0).String(), "unknown game state"},
		{WarnLinesDropped.String(), "lines dropped"},
		{WarnFilesUnreadable.String(), "files unreadable"},
		{WarnLoginArriving.String(), "login arriving"},
		{WarnSideFileNotReady.String(), "side file not ready"},
		{WarnSideFileOfAnotherCommander.String(), "side file of another commander"},
		{WarnFiguresOlderThanModules.String(), "figures older than modules"},
		{WarnPowerDrawStale.String(), "power draw stale"},
		{WarnModuleNotInTable.String(), "module not in table"},
		{WarnRoutePlottedElsewhere.String(), "route plotted elsewhere"},
		{WarnMaterialNotInTable.String(), "material not in table"},
		{WarnMaterialUnsure.String(), "material unsure"},
		{WarnCargoFileOfTheSRV.String(), "cargo file of the SRV"},
		{WarnEngineerNotInTable.String(), "engineer not in table"},
		{WarnEngineerStageUnknown.String(), "engineer stage unknown"},
		{WarnEngineerUnsure.String(), "engineer unsure"},
		{WarnOfferUnsure.String(), "offer unsure"},
		{WarnBlueprintNotInTable.String(), "blueprint not in table"},
		{WarnStationNotNamed.String(), "station not named"},
		{WarnStoredEngineeringNotKnown.String(), "stored engineering not known"},
		{WarnLegalStateNotListed.String(), "legal state not listed"},
		{WarnRankRewardNotCounted.String(), "rank reward not counted"},
		{WarnGameNewerThanChecked.String(), "game newer than checked"},
		{WarnSideFileUnusable.String(), "side file unusable"},
		{WarnSignalTypeNotListed.String(), "signal type not listed"},
		{WarnCrimeLinesNotRead.String(), "crime lines not read"},
		{WarnPaymentsMatchingNothing.String(), "payments matching nothing"},
		{WarnDeathsNotFollowed.String(), "deaths not followed"},
		{WarnCreditsFromLogin.String(), "credits from login"},
		{WarningKind(0).String(), "unknown warning kind"},
		{CrimeFine.String(), "fines"},
		{CrimeBounty.String(), "bounties"},
		{CrimeKind(0).String(), "unknown crime kind"},
	} {
		if c.got != c.want {
			t.Errorf("String() = %q, want %q", c.got, c.want)
		}
	}
}
