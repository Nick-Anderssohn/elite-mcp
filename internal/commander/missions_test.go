package commander

import (
	"reflect"
	"slices"
	"testing"
	"time"
)

// Every mission, id, amount and expiry of these tests is made up; the systems
// and stations are well-known public ones.

// The made-up places of the mission tests.
const (
	origin      = "Sol"
	originDock  = "Abraham Lincoln"
	destination = "Barnard's Star"
	destDock    = "Miller Depot"
)

// acceptance returns the acceptance of a delivery mission of id, expiring at
// the minute given, sent to Miller Depot in Barnard's Star.
func acceptance(minutes int, id MissionID, expires int) MissionAccepted {
	return MissionAccepted{
		Stamp: st(minutes), ID: id,
		Name: Some("Mission_Delivery"), Title: Some("Deliver 20 units of Gold"), Faction: Some("Mother Gaia"),
		DestinationSystem: Some(destination), DestinationStation: Some(destDock),
		Expiry: Some(at(expires)), Reward: Some(int64(50000)),
		Commodity: Some("$Gold_Name;"), CommodityName: Some("Gold"), Count: Some(20),
	}
}

// withoutExpiry returns the acceptance with no expiry.
func withoutExpiry(e MissionAccepted) MissionAccepted {
	e.Expiry = Opt[time.Time]{}
	return e
}

// listEntry returns an entry of a login's mission list, with the seconds
// left given.
func listEntry(id MissionID, secondsLeft int64) ListedMission {
	return ListedMission{ID: id, Name: Some("Mission_Made_Up"), SecondsLeft: Some(secondsLeft)}
}

// missionList returns a login's Missions line with its three lists.
func missionList(minutes int, active, failed, complete []ListedMission) LoginListsArrived {
	return LoginListsArrived{Stamp: st(minutes), Missions: Some(MissionLists{Active: active, Failed: failed, Complete: complete})}
}

// activeList returns a login's Missions line that names each entry as active.
func activeList(minutes int, entries ...ListedMission) LoginListsArrived {
	return missionList(minutes, entries, nil, nil)
}

// withMissions returns a State with a login of the default commander docked
// at Abraham Lincoln in Sol, an empty mission list, then each event in order.
func withMissions(events ...Event) *State {
	return applied(append([]Event{
		login(0, pilot, pilotFID), locatedDocked(0, origin, originDock, "Orbis"), activeList(0),
	}, events...)...)
}

// missionsAt returns the missions of the State at a minute, and fails the
// test when no list is held.
func missionsAt(t *testing.T, s *State, minutes int) Missions {
	t.Helper()
	m := s.Missions(at(minutes))
	if m.Known != KnownYes {
		t.Fatalf("missions not known: %v", m.Known)
	}
	return m
}

// missionOf returns the row of the mission id, and fails the test when there
// is none.
func missionOf(t *testing.T, m Missions, id MissionID) Mission {
	t.Helper()
	for _, r := range m.Rows {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("no row for mission %d in %+v", id, m.Rows)
	return Mission{}
}

// idsOf returns the id of each row, in order.
func idsOf(m Missions) []MissionID {
	var out []MissionID
	for _, r := range m.Rows {
		out = append(out, r.ID)
	}
	return out
}

func TestMissionStatuses(t *testing.T) {
	want := []MissionStatus{"active", "ready_to_hand_in", "failed", "expired"}
	got := AllMissionStatuses()
	if !slices.Equal(got, want) {
		t.Errorf("statuses = %v, want %v", got, want)
	}
	got[0] = "changed"
	if AllMissionStatuses()[0] != MissionIsActive {
		t.Error("changing the slice returned changed the list")
	}
	if MaxMissionRows != 30 {
		t.Errorf("MaxMissionRows = %d, want 30", MaxMissionRows)
	}
}

func TestMissionLifecycle(t *testing.T) {
	t.Run("accepted", func(t *testing.T) {
		m := missionsAt(t, withMissions(acceptance(2, 1, 600)), 3)
		want := Mission{
			ID: 1, Name: Some("Mission_Delivery"), Title: Some("Deliver 20 units of Gold"),
			Status: MissionIsActive, Details: KnownYes, AcceptedAt: Some(at(2)), Expires: Some(at(600)),
			Faction: Some("Mother Gaia"), OriginSystem: Some(origin), OriginStation: Some(originDock),
			DestinationSystem: Some(destination), DestinationStation: Some(destDock),
			Reward: Some(int64(50000)), Commodity: Some("$Gold_Name;"), CommodityName: Some("Gold"), Count: Some(20),
		}
		if m.Total != 1 || m.LeftOut != 0 || len(m.Rows) != 1 || !reflect.DeepEqual(m.Rows[0], want) {
			t.Errorf("missions = %+v\nwant the one row %+v", m, want)
		}
		if !m.ListedAt.Equal(at(0)) {
			t.Errorf("listed at %v, want the login's list at %v", m.ListedAt, at(0))
		}
		// A kill mission keeps its own fields.
		kill := MissionAccepted{Stamp: st(4), ID: 2, Name: Some("Mission_Massacre"), DestinationSystem: Some("Alpha Centauri"),
			KillCount: Some(12), TargetType: Some("$MissionUtil_FactionTag_Pirate;"), TargetTypeName: Some("Pirates"),
			TargetFaction: Some("Made Up Pirates"), Wing: Some(true), Reward: Some(int64(900000))}
		r := missionOf(t, missionsAt(t, withMissions(kill), 5), 2)
		if r.KillCount != Some(12) || r.TargetTypeName != Some("Pirates") || r.TargetFaction != Some("Made Up Pirates") ||
			r.Wing != Some(true) || r.Expires.Given || r.Commodity.Given || r.Status != MissionIsActive {
			t.Errorf("kill mission = %+v", r)
		}
	})

	t.Run("origin_is_where_it_was_accepted", func(t *testing.T) {
		s := withMissions(acceptance(2, 1, 600),
			Undocked{Stamp: st(3)}, jumped(10, "Alpha Centauri"),
			Docked{Stamp: st(20), System: Some("Alpha Centauri"), StationName: "Hutton Orbital"})
		if r := missionOf(t, missionsAt(t, s, 21), 1); r.OriginSystem != Some(origin) || r.OriginStation != Some(originDock) {
			t.Errorf("origin after moving = %v, %v; want where it was accepted", r.OriginSystem, r.OriginStation)
		}
		// Accepted in space, after moving: the system, and no station.
		s.Apply(Undocked{Stamp: st(22)})
		s.Apply(acceptance(23, 2, 600))
		if r := missionOf(t, missionsAt(t, s, 24), 2); r.OriginSystem != Some("Alpha Centauri") || r.OriginStation.Given {
			t.Errorf("origin of a mission accepted in space = %v, %v; want Alpha Centauri and no station", r.OriginSystem, r.OriginStation)
		}
		// With no place held, there is no origin.
		none := applied(login(0, pilot, pilotFID), activeList(0), acceptance(1, 3, 600))
		if r := missionOf(t, missionsAt(t, none, 2), 3); r.OriginSystem.Given || r.OriginStation.Given {
			t.Errorf("origin with no place held = %v, %v; want none", r.OriginSystem, r.OriginStation)
		}
	})

	for name, how := range map[string]MissionEnd{
		"completed": MissionWasCompleted, "failed": MissionWasFailed, "abandoned": MissionWasAbandoned,
	} {
		t.Run(name, func(t *testing.T) {
			s := withMissions(acceptance(2, 1, 600), acceptance(3, 2, 600), MissionEnded{Stamp: st(4), ID: 1, How: how})
			m := missionsAt(t, s, 5)
			if !slices.Equal(idsOf(m), []MissionID{2}) || m.Total != 1 {
				t.Errorf("after mission 1 %s: %v, total %d; want mission 2 alone", name, idsOf(m), m.Total)
			}
			// The end of a mission not held changes nothing.
			s.Apply(MissionEnded{Stamp: st(6), ID: 99, How: how})
			if m := missionsAt(t, s, 7); m.Total != 1 {
				t.Errorf("the end of a mission not held changed the missions: %v", idsOf(m))
			}
		})
	}
}

func TestMissionRedirect(t *testing.T) {
	redirect := func(minutes int, system, station string) MissionRedirected {
		return MissionRedirected{Stamp: st(minutes), ID: 1, NewSystem: Some(system), NewStation: Some(station)}
	}
	settled := acceptance(2, 1, 600)
	settled.DestinationSettlement = Some("Made Up Settlement")

	t.Run("back_to_the_origin_is_ready_to_hand_in", func(t *testing.T) {
		r := missionOf(t, missionsAt(t, withMissions(settled, redirect(10, origin, originDock)), 11), 1)
		if r.Status != MissionIsReadyToHandIn || r.DestinationSystem != Some(origin) || r.DestinationStation != Some(originDock) ||
			r.DestinationSettlement.Given {
			t.Errorf("redirected to its origin = %+v, want ready to hand in, sent to the origin", r)
		}
		// Names are compared with their case aside.
		r = missionOf(t, missionsAt(t, withMissions(settled, redirect(10, "SOL", "abraham lincoln")), 11), 1)
		if r.Status != MissionIsReadyToHandIn {
			t.Errorf("redirected to its origin in other capitals = %v, want ready to hand in", r.Status)
		}
	})

	t.Run("elsewhere_is_active", func(t *testing.T) {
		for name, e := range map[string]MissionRedirected{
			"another system":                redirect(10, "Wolf 359", "Made Up Port"),
			"another station of the origin": redirect(10, origin, "Daedalus"),
			"the origin's system alone":     {Stamp: st(10), ID: 1, NewSystem: Some(origin)},
		} {
			r := missionOf(t, missionsAt(t, withMissions(settled, e), 11), 1)
			if r.Status != MissionIsActive || r.DestinationSystem != e.NewSystem || r.DestinationStation != e.NewStation || r.DestinationSettlement.Given {
				t.Errorf("redirected to %s = %+v, want active, sent there", name, r)
			}
		}
	})

	t.Run("redirected_twice", func(t *testing.T) {
		s := withMissions(settled, redirect(10, origin, originDock), redirect(20, "Wolf 359", "Made Up Port"))
		if r := missionOf(t, missionsAt(t, s, 21), 1); r.Status != MissionIsActive || r.DestinationSystem != Some("Wolf 359") {
			t.Errorf("back to the origin, then elsewhere = %+v, want active, sent to Wolf 359", r)
		}
		s.Apply(redirect(30, origin, originDock))
		if r := missionOf(t, missionsAt(t, s, 31), 1); r.Status != MissionIsReadyToHandIn || r.DestinationStation != Some(originDock) {
			t.Errorf("and back again = %+v, want ready to hand in", r)
		}
		// A redirect of a mission not held, or of a stub, which has no
		// origin, changes nothing.
		stub := withMissions(activeList(40, listEntry(7, 3600)),
			MissionRedirected{Stamp: st(41), ID: 7, NewSystem: Some(origin), NewStation: Some(originDock)},
			MissionRedirected{Stamp: st(42), ID: 8, NewSystem: Some(origin)})
		m := missionsAt(t, stub, 43)
		if r := missionOf(t, m, 7); r.Status != MissionIsActive || r.DestinationSystem.Given || m.Total != 1 {
			t.Errorf("a stub redirected = %+v, total %d; want it unchanged, alone", r, m.Total)
		}
	})
}

func TestLoginListAndMissions(t *testing.T) {
	t.Run("drops_what_it_does_not_name", func(t *testing.T) {
		s := withMissions(acceptance(1, 1, 6000), acceptance(2, 2, 6000), acceptance(3, 3, 6000),
			missionList(10, []ListedMission{listEntry(1, 3600)}, []ListedMission{listEntry(3, 0)}, nil))
		if got := idsOf(missionsAt(t, s, 11)); !slices.Equal(got, []MissionID{1, 3}) {
			t.Errorf("after a list naming 1 and 3 = %v, want 2 dropped", got)
		}
		// An empty list drops every mission.
		s.Apply(activeList(20))
		if m := missionsAt(t, s, 21); m.Total != 0 || len(m.Rows) != 0 || !m.ListedAt.Equal(at(20)) {
			t.Errorf("after an empty list = %+v, want no mission, as of it", m)
		}
	})

	t.Run("marks_complete", func(t *testing.T) {
		s := withMissions(acceptance(1, 1, 6000), missionList(10, nil, nil, []ListedMission{listEntry(1, 0)}))
		r := missionOf(t, missionsAt(t, s, 11), 1)
		if r.Status != MissionIsReadyToHandIn || r.Details != KnownYes || r.DestinationStation != Some(destDock) {
			t.Errorf("named complete = %+v, want ready to hand in, with its details", r)
		}
	})

	t.Run("marks_failed", func(t *testing.T) {
		s := withMissions(acceptance(1, 1, 6000), missionList(10, nil, []ListedMission{listEntry(1, 0)}, nil))
		r := missionOf(t, missionsAt(t, s, 11), 1)
		if r.Status != MissionIsFailed || r.Details != KnownYes || r.Expires != Some(at(6000)) {
			t.Errorf("named failed = %+v, want failed, with its details", r)
		}
	})

	t.Run("adds_a_stub", func(t *testing.T) {
		s := withMissions(missionList(10,
			[]ListedMission{listEntry(7, 3600)},
			[]ListedMission{listEntry(8, 0)},
			[]ListedMission{listEntry(9, 0)}))
		m := missionsAt(t, s, 11)
		want := Mission{ID: 7, Name: Some("Mission_Made_Up"), Status: MissionIsActive, Details: NotInJournals, Expires: Some(at(70))}
		if r := missionOf(t, m, 7); !reflect.DeepEqual(r, want) {
			t.Errorf("stub = %+v\nwant %+v: its id, name, status and expiry, and nothing else", r, want)
		}
		if r := missionOf(t, m, 8); r.Status != MissionIsFailed || r.Details == KnownYes {
			t.Errorf("stub named failed = %+v, want failed, with no details", r)
		}
		if r := missionOf(t, m, 9); r.Status != MissionIsReadyToHandIn || r.Details == KnownYes {
			t.Errorf("stub named complete = %+v, want ready to hand in, with no details", r)
		}
		// A stub named again keeps its place, and takes the newer list's word.
		s.Apply(missionList(20, nil, nil, []ListedMission{listEntry(7, 0)}))
		if r := missionOf(t, missionsAt(t, s, 21), 7); r.Status != MissionIsReadyToHandIn || r.Expires != Some(at(70)) {
			t.Errorf("stub named complete in a later list = %+v, want ready to hand in, its expiry kept", r)
		}
		// A list with no name for an entry leaves the stub without one.
		nameless := withMissions(activeList(10, ListedMission{ID: 5}))
		if r := missionOf(t, missionsAt(t, nameless, 11), 5); r.Name.Given || r.Expires.Given {
			t.Errorf("stub of an entry with only an id = %+v, want no name and no expiry", r)
		}
	})

	t.Run("keeps_the_details_held", func(t *testing.T) {
		s := withMissions(acceptance(1, 1, 6000),
			MissionRedirected{Stamp: st(5), ID: 1, NewSystem: Some(origin), NewStation: Some(originDock)},
			activeList(10, listEntry(1, 999)))
		r := missionOf(t, missionsAt(t, s, 11), 1)
		if r.Details != KnownYes || r.Title != Some("Deliver 20 units of Gold") || r.Expires != Some(at(6000)) ||
			r.Status != MissionIsReadyToHandIn || r.OriginStation != Some(originDock) {
			t.Errorf("named active after a redirect home = %+v, want its details, expiry and status kept", r)
		}
		// A mission held with no expiry takes the list's.
		s = withMissions(withoutExpiry(acceptance(1, 1, 0)), activeList(10, listEntry(1, 600)))
		if r := missionOf(t, missionsAt(t, s, 11), 1); r.Expires != Some(at(20)) || r.Details != KnownYes {
			t.Errorf("held with no expiry, then listed = %+v, want the list's expiry", r)
		}
		// A list that is not given changes no mission.
		s = withMissions(acceptance(1, 1, 6000), LoginListsArrived{Stamp: st(10)})
		if m := missionsAt(t, s, 11); m.Total != 1 || !m.ListedAt.Equal(at(0)) {
			t.Errorf("after a Missions line with no lists = %+v, want the mission kept, as of the list before", m)
		}
	})

	t.Run("stub_expiry_is_seconds_left", func(t *testing.T) {
		s := withMissions(activeList(10, listEntry(7, 86400)))
		if r := missionOf(t, missionsAt(t, s, 11), 7); r.Expires != Some(at(10).Add(24*time.Hour)) {
			t.Errorf("stub expiry = %v, want the list's time plus a day", r.Expires)
		}
	})

	titled := func(id MissionID, secondsLeft int64, title string) ListedMission {
		e := listEntry(id, secondsLeft)
		e.Title = Some(title)
		return e
	}

	t.Run("a_stub_takes_the_title_of_its_entry", func(t *testing.T) {
		s := withMissions(activeList(10, titled(7, 3600, "Made Up Title"), listEntry(8, 3600)))
		m := missionsAt(t, s, 11)
		want := Mission{ID: 7, Name: Some("Mission_Made_Up"), Title: Some("Made Up Title"), Status: MissionIsActive,
			Details: NotInJournals, Expires: Some(at(70))}
		if r := missionOf(t, m, 7); !reflect.DeepEqual(r, want) {
			t.Errorf("stub of an entry with a title = %+v\nwant %+v", r, want)
		}
		if r := missionOf(t, m, 8); r.Title.Given {
			t.Errorf("stub of an entry with no title = %+v, want no title", r)
		}
	})

	t.Run("a_later_list_keeps_the_title", func(t *testing.T) {
		s := withMissions(activeList(10, titled(7, 3600, "Made Up Title")), activeList(20, listEntry(7, 3000)))
		if r := missionOf(t, missionsAt(t, s, 21), 7); r.Title != Some("Made Up Title") {
			t.Errorf("stub after a list that leaves its title out = %+v, want the title kept", r)
		}
		s.Apply(activeList(30, titled(7, 2400, "Another Made Up Title")))
		if r := missionOf(t, missionsAt(t, s, 31), 7); r.Title != Some("Another Made Up Title") {
			t.Errorf("stub after a list with another title = %+v, want the newer title", r)
		}
	})

	t.Run("a_title_the_acceptance_lacks_comes_from_the_list", func(t *testing.T) {
		for name, title := range map[string]Opt[string]{"none": {}, "empty": Some("")} {
			untitled := acceptance(1, 1, 6000)
			untitled.Title = title
			s := withMissions(untitled, activeList(10, titled(1, 999, "Made Up Title")))
			if r := missionOf(t, missionsAt(t, s, 11), 1); r.Title != Some("Made Up Title") || r.Details != KnownYes {
				t.Errorf("an acceptance with title %s, then listed with one = %+v, want the list's title and the details", name, r)
			}
		}
		// A list title taken before the acceptance is applied is kept.
		untitled := acceptance(12, 2, 6000)
		untitled.Title = Opt[string]{}
		s := withMissions(activeList(10, titled(2, 999, "Made Up Title")), untitled)
		if r := missionOf(t, missionsAt(t, s, 13), 2); r.Title != Some("Made Up Title") || r.Details != KnownYes {
			t.Errorf("a stub with a title, then its acceptance with none = %+v, want the list's title", r)
		}
	})

	t.Run("an_acceptance_keeps_its_own_title", func(t *testing.T) {
		s := withMissions(acceptance(1, 1, 6000), activeList(10, titled(1, 999, "Made Up Title")))
		if r := missionOf(t, missionsAt(t, s, 11), 1); r.Title != Some("Deliver 20 units of Gold") {
			t.Errorf("an acceptance with a title, then listed with another = %+v, want the acceptance's title", r)
		}
	})

	t.Run("expires_of_zero_is_no_expiry", func(t *testing.T) {
		s := withMissions(activeList(10, listEntry(7, 0), ListedMission{ID: 8, Name: Some("Mission_Made_Up")}, listEntry(9, -5)))
		m := missionsAt(t, s, 99999)
		for _, id := range []MissionID{7, 8, 9} {
			if r := missionOf(t, m, id); r.Expires.Given || r.Status != MissionIsActive {
				t.Errorf("stub %d = %+v, want no expiry, and so never expired", id, r)
			}
		}
	})
}

func TestMissionExpiry(t *testing.T) {
	t.Run("past_its_expiry", func(t *testing.T) {
		s := withMissions(acceptance(1, 1, 60))
		if r := missionOf(t, missionsAt(t, s, 61), 1); r.Status != MissionIsExpired || r.Details != KnownYes {
			t.Errorf("a minute past its expiry = %+v, want expired, with its details", r)
		}
		// A failed mission past its expiry is expired too, and so is a stub.
		s = withMissions(acceptance(1, 1, 60), missionList(2, nil, []ListedMission{listEntry(1, 0)}, nil))
		if r := missionOf(t, missionsAt(t, s, 61), 1); r.Status != MissionIsExpired {
			t.Errorf("failed, past its expiry = %v, want expired", r.Status)
		}
		if r := missionOf(t, missionsAt(t, withMissions(activeList(1, listEntry(7, 60))), 3), 7); r.Status != MissionIsExpired {
			t.Errorf("stub past its expiry = %v, want expired", r.Status)
		}
	})

	t.Run("not_yet", func(t *testing.T) {
		s := withMissions(acceptance(1, 1, 60))
		for _, minutes := range []int{2, 59, 60} {
			if r := missionOf(t, missionsAt(t, s, minutes), 1); r.Status != MissionIsActive {
				t.Errorf("at minute %d of an expiry at minute 60: %v, want active", minutes, r.Status)
			}
		}
	})

	t.Run("no_expiry", func(t *testing.T) {
		s := withMissions(withoutExpiry(acceptance(1, 1, 0)))
		if r := missionOf(t, missionsAt(t, s, 1_000_000), 1); r.Status != MissionIsActive || r.Expires.Given {
			t.Errorf("no expiry, long after = %+v, want active", r)
		}
	})

	t.Run("ready_to_hand_in_past_its_expiry", func(t *testing.T) {
		s := withMissions(acceptance(1, 1, 60), MissionRedirected{Stamp: st(5), ID: 1, NewSystem: Some(origin), NewStation: Some(originDock)})
		if r := missionOf(t, missionsAt(t, s, 30), 1); r.Status != MissionIsReadyToHandIn {
			t.Fatalf("before its expiry = %v, want ready to hand in", r.Status)
		}
		if r := missionOf(t, missionsAt(t, s, 61), 1); r.Status != MissionIsExpired {
			t.Errorf("ready to hand in, past its expiry = %v, want expired", r.Status)
		}
	})

	t.Run("on_the_trackers_clock", func(t *testing.T) {
		// track's clock is stopped at minute 1440.
		src := source(file(0, login(0, pilot, pilotFID), locatedDocked(0, origin, originDock, "Orbis"), activeList(0),
			acceptance(1, 1, 1439), acceptance(2, 2, 1441)))
		v, err := track(src).Missions(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if a, b := missionOf(t, v.Missions, 1), missionOf(t, v.Missions, 2); a.Status != MissionIsExpired || b.Status != MissionIsActive {
			t.Errorf("on the Tracker's clock: %v and %v, want expired and active", a.Status, b.Status)
		}
	})
}

func TestMissionCargoProgress(t *testing.T) {
	s := withMissions(acceptance(1, 1, 6000),
		MissionCargoMoved{Stamp: st(2), ID: 1, Collected: Some(5), Delivered: Some(0), Total: Some(20)},
		MissionCargoMoved{Stamp: st(3), ID: 1, Delivered: Some(5)})
	r := missionOf(t, missionsAt(t, s, 4), 1)
	if r.Collected != Some(5) || r.Delivered != Some(5) || r.TotalToDeliver != Some(20) {
		t.Errorf("progress = %v collected, %v delivered of %v; want 5, 5 of 20", r.Collected, r.Delivered, r.TotalToDeliver)
	}
	// The list keeps it; a line of a mission not held, or of a stub, changes
	// nothing.
	s.Apply(activeList(10, listEntry(1, 600), listEntry(7, 600)))
	s.Apply(MissionCargoMoved{Stamp: st(11), ID: 7, Collected: Some(3)})
	s.Apply(MissionCargoMoved{Stamp: st(12), ID: 99, Collected: Some(3)})
	m := missionsAt(t, s, 13)
	if r := missionOf(t, m, 1); r.Delivered != Some(5) || r.TotalToDeliver != Some(20) {
		t.Errorf("progress after a list = %+v, want it kept", r)
	}
	if r := missionOf(t, m, 7); r.Collected.Given || m.Total != 2 {
		t.Errorf("stub after a cargo line = %+v, total %d; want no progress, two missions", r, m.Total)
	}
	// With no line, no progress is given.
	if r := missionOf(t, missionsAt(t, withMissions(acceptance(1, 1, 6000)), 2), 1); r.Collected.Given || r.Delivered.Given || r.TotalToDeliver.Given {
		t.Errorf("no cargo line = %+v, want no progress", r)
	}
}

func TestMissionRows(t *testing.T) {
	t.Run("earliest_expiry_first", func(t *testing.T) {
		s := withMissions(acceptance(1, 1, 300), acceptance(2, 2, 100), acceptance(3, 3, 200), activeList(4,
			listEntry(1, 0), listEntry(2, 0), listEntry(3, 0), listEntry(4, 150*60)))
		if got := idsOf(missionsAt(t, s, 5)); !slices.Equal(got, []MissionID{2, 4, 3, 1}) {
			t.Errorf("order = %v, want the earliest expiry first: 2, the stub 4, 3, 1", got)
		}
		// Two of the same expiry: the one accepted first, then by id.
		s = withMissions(acceptance(2, 5, 100), acceptance(1, 6, 100), acceptance(1, 4, 100))
		if got := idsOf(missionsAt(t, s, 3)); !slices.Equal(got, []MissionID{4, 6, 5}) {
			t.Errorf("order of one expiry = %v, want by acceptance, then id", got)
		}
	})

	t.Run("no_expiry_last", func(t *testing.T) {
		s := withMissions(withoutExpiry(acceptance(1, 1, 0)), acceptance(2, 2, 9000), activeList(3,
			listEntry(1, 0), listEntry(2, 0), listEntry(3, 0), listEntry(4, 60)))
		if got := idsOf(missionsAt(t, s, 4)); !slices.Equal(got, []MissionID{4, 2, 3, 1}) {
			t.Errorf("order = %v, want those with an expiry first, then the stub with none, then the mission with none", got)
		}
	})

	t.Run("more_than_the_limit", func(t *testing.T) {
		var events []Event
		for i := range MaxMissionRows + 5 {
			events = append(events, acceptance(1, MissionID(i+1), 1000-i))
		}
		m := missionsAt(t, withMissions(events...), 2)
		if m.Total != MaxMissionRows+5 || m.LeftOut != 5 || len(m.Rows) != MaxMissionRows {
			t.Fatalf("total %d, left out %d, %d rows; want %d, 5, %d", m.Total, m.LeftOut, len(m.Rows), MaxMissionRows+5, MaxMissionRows)
		}
		if m.Rows[0].ID != MissionID(MaxMissionRows+5) || m.Rows[MaxMissionRows-1].ID != 6 {
			t.Errorf("rows from %d to %d, want the earliest expiries, %d to 6", m.Rows[0].ID, m.Rows[MaxMissionRows-1].ID, MaxMissionRows+5)
		}
		// At the limit, nothing is left out.
		if m := missionsAt(t, withMissions(events[:MaxMissionRows]...), 2); m.LeftOut != 0 || len(m.Rows) != MaxMissionRows {
			t.Errorf("at the limit: left out %d, %d rows", m.LeftOut, len(m.Rows))
		}
	})
}

func TestMissionsView(t *testing.T) {
	if m := NewState().Missions(at(0)); m.Known != NotInJournals || m.Rows != nil {
		t.Errorf("no commander: %+v, want not in the journals", m)
	}
	if m := applied(login(0, pilot, pilotFID), acceptance(1, 1, 600)).Missions(at(2)); m.Known != NotWrittenYet || m.Rows != nil {
		t.Errorf("a login still arriving with no list: %+v, want not written yet", m)
	}
	if m := applied(login(0, pilot, pilotFID), LoginListsArrived{Stamp: st(1)}).Missions(at(2)); m.Known != NotInJournals {
		t.Errorf("a login whose Missions line had no lists: %v, want not in the journals", m.Known)
	}
	if s := applied(activeList(0, listEntry(1, 60)), login(1, pilot, pilotFID)); s.Missions(at(2)).Known == KnownYes {
		t.Error("a list before any login was applied")
	}
	// An empty list is an answer: no mission.
	if m := withMissions().Missions(at(1)); m.Known != KnownYes || m.Total != 0 || m.Rows == nil || len(m.Rows) != 0 {
		t.Errorf("an empty list: %+v, want known, with an empty list of rows", m)
	}
	// The next login's arrival keeps the list held until its own comes.
	s := withMissions(acceptance(1, 1, 6000), login(10, pilot, pilotFID))
	if m := s.Missions(at(11)); m.Known != KnownYes || m.Total != 1 {
		t.Errorf("during the next login: %+v, want the list held before", m)
	}
	// A copy.
	s = withMissions(acceptance(1, 1, 6000))
	m := s.Missions(at(2))
	m.Rows[0].Title = Some("Changed")
	if r := missionOf(t, s.Missions(at(2)), 1); r.Title != Some("Deliver 20 units of Gold") {
		t.Error("changing a copy changed the state")
	}
}

func TestMissionWarnings(t *testing.T) {
	m := missionsAt(t, withMissions(acceptance(1, 1, 6000), activeList(2, listEntry(1, 0), listEntry(7, 0), listEntry(8, 0))), 3)
	if w := missionWarnings(m); !reflect.DeepEqual(w, []Warning{{Kind: WarnMissionWithoutDetails, Count: 2}}) {
		t.Errorf("warnings = %+v, want one for the two stubs", w)
	}
	if w := missionWarnings(missionsAt(t, withMissions(acceptance(1, 1, 6000)), 2)); w != nil {
		t.Errorf("warnings with every detail held = %+v, want none", w)
	}
	if w := missionWarnings(Missions{Known: NotInJournals}); w != nil {
		t.Errorf("warnings of missions not known = %+v, want none", w)
	}
}

func TestTrackerMissions(t *testing.T) {
	src := source(file(0, login(0, pilot, pilotFID), locatedDocked(0, origin, originDock, "Orbis"),
		activeList(1, listEntry(7, 0)), acceptance(2, 1, 3000)))
	v, err := track(src).Missions(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if src.statusCalls+src.modulePowerCalls+src.routeCalls+src.cargoCalls != 0 {
		t.Error("the missions question read a side file")
	}
	if v.Missions.Known != KnownYes || !slices.Equal(idsOf(v.Missions), []MissionID{1, 7}) {
		t.Fatalf("missions = %+v, want 1 then the stub 7", v.Missions)
	}
	if r := missionOf(t, v.Missions, 7); r.Details != NotInJournals {
		t.Errorf("stub = %+v, want its details not in the journals", r)
	}
	if !slices.Contains(v.Warnings, Warning{Kind: WarnMissionWithoutDetails, Count: 1}) {
		t.Errorf("the view's warnings = %+v, want one for the stub", v.Warnings)
	}
	if !v.TakenAt.Equal(t0.Add(24 * time.Hour)) {
		t.Errorf("taken at %v, want the Tracker's clock", v.TakenAt)
	}
}

// The needs of the missions question, run as subtests of TestNeeds.

func needMissionListTest(t *testing.T) {
	if !found(needMissionList, held(file(0, login(0, pilot, pilotFID), activeList(1)))) {
		t.Error("an empty list of the current commander did not meet the need")
	}
	for name, events := range map[string][]Event{
		"no Missions line":                {login(0, pilot, pilotFID), locatedIn(1, origin)},
		"a Missions line with no lists":   {login(0, pilot, pilotFID), LoginListsArrived{Stamp: st(1)}},
		"a list before any login":         {activeList(0), login(1, pilot, pilotFID)},
		"another commander's list":        {login(0, other, otherFID), activeList(1), login(2, pilot, pilotFID)},
		"a login still arriving, no list": {login(0, pilot, pilotFID), acceptance(1, 1, 600)},
	} {
		if found(needMissionList, held(file(0, events...))) {
			t.Errorf("%s met the need", name)
		}
	}
	if found(needMissionList, held(legacyFile(0, login(0, pilot, pilotFID), activeList(1)), file(1, login(1440, pilot, pilotFID)))) {
		t.Error("a list in a Legacy file met the need")
	}
	if !found(needMissionList, held(file(0, login(0, pilot, pilotFID), activeList(1)), file(1, login(1440, pilot, pilotFID)))) {
		t.Error("the list of the login before, during a login still arriving, did not meet the need")
	}
}

func needAcceptancesTest(t *testing.T) {
	start := []Event{login(0, pilot, pilotFID), locatedDocked(0, origin, originDock, "Orbis")}
	with := func(events ...Event) []Batch { return held(file(0, append(slices.Clone(start), events...)...)) }
	for name, h := range map[string][]Batch{
		"an empty list":                        with(activeList(1)),
		"listed active, its acceptance held":   with(acceptance(1, 1, 600), activeList(2, listEntry(1, 0))),
		"listed complete, its acceptance held": with(acceptance(1, 1, 600), missionList(2, nil, nil, []ListedMission{listEntry(1, 0)})),
		"listed failed, no acceptance":         with(missionList(2, nil, []ListedMission{listEntry(9, 0)}, nil)),
		"a stub since ended":                   with(activeList(2, listEntry(9, 0)), MissionEnded{Stamp: st(3), ID: 9, How: MissionWasCompleted}),
		"accepted after the list":              with(activeList(1), acceptance(2, 1, 600)),
		"the acceptance in an older file": append(held(file(0, append(slices.Clone(start), acceptance(1, 1, 600))...)),
			held(file(1, login(1440, pilot, pilotFID), activeList(1441, listEntry(1, 0))))...),
	} {
		if !found(needAcceptances, h) {
			t.Errorf("%s did not meet the need", name)
		}
	}
	for name, h := range map[string][]Batch{
		"no list":                                with(acceptance(1, 1, 600)),
		"listed active, no acceptance":           with(activeList(2, listEntry(9, 0))),
		"listed complete, no acceptance":         with(missionList(2, nil, nil, []ListedMission{listEntry(9, 0)})),
		"one of two with no acceptance":          with(acceptance(1, 1, 600), activeList(2, listEntry(1, 0), listEntry(9, 0))),
		"another commander's acceptance":         held(file(0, login(0, other, otherFID), acceptance(1, 1, 600), login(2, pilot, pilotFID), activeList(3, listEntry(1, 0)))),
		"an acceptance since ended, then listed": with(acceptance(1, 1, 600), MissionEnded{Stamp: st(2), ID: 1, How: MissionWasAbandoned}, activeList(3, listEntry(1, 0))),
	} {
		if found(needAcceptances, h) {
			t.Errorf("%s met the need", name)
		}
	}
}

// The walk back of the missions question, run as subtests of TestWalkBack.

// missionsOf asks a Tracker for Missions and fails the test on an error.
func missionsOf(t *testing.T, tr *Tracker) MissionsView {
	t.Helper()
	v, err := tr.Missions(t.Context())
	if err != nil {
		t.Fatalf("Missions: %v", err)
	}
	return v
}

// listingLogin is a login on day days, docked at Abraham Lincoln in Sol,
// whose mission list names each entry as active.
func listingLogin(days int, entries ...ListedMission) *fakeFile {
	m := days * 1440
	return file(days, login(m, pilot, pilotFID), loadedShip(m, pilot, pilotFID, 1000),
		locatedDocked(m+1, origin, originDock, "Orbis"), activeList(m+1, entries...))
}

func walkAcceptanceInAnOlderFile(t *testing.T) {
	older := file(0, login(0, pilot, pilotFID), locatedDocked(0, "Alpha Centauri", "Hutton Orbital", "Outpost"), activeList(0),
		acceptance(5, 1, 5000), GameClosed{Stamp: st(10)})
	src := source(older, file(1), listingLogin(2, listEntry(1, 0)))
	v := missionsOf(t, track(src))
	if v.Counts.FilesWalked != 3 || src.olderCalls != 2 {
		t.Errorf("walked %d files after %d Older calls, want 3 and 2", v.Counts.FilesWalked, src.olderCalls)
	}
	r := missionOf(t, v.Missions, 1)
	if r.Details != KnownYes || r.DestinationStation != Some(destDock) || r.OriginStation != Some("Hutton Orbital") || r.Status != MissionIsActive {
		t.Errorf("mission = %+v, want the details of the older file, with its origin there", r)
	}
	if !v.Missions.ListedAt.Equal(at(2*1440 + 1)) {
		t.Errorf("listed at %v, want the newest login's list", v.Missions.ListedAt)
	}
	// A question that needs less does not walk as far.
	src = source(older, file(1), listingLogin(2, listEntry(1, 0)))
	if _, err := track(src).Ranks(t.Context()); err != nil || src.olderCalls != 0 {
		t.Errorf("the ranks question asked for %d older files, %v; want none", src.olderCalls, err)
	}
}

func walkAcceptanceBeyondTheLookBack(t *testing.T) {
	src := source(
		file(-181, login(0, pilot, pilotFID), activeList(0), acceptance(5, 1, 400000)),
		listingLogin(0, listEntry(1, 86400), listEntry(2, 0)),
	)
	v := missionsOf(t, track(src))
	if v.Counts.FilesWalked != 1 {
		t.Errorf("walked %d files, want 1: the file past the cap is not used", v.Counts.FilesWalked)
	}
	want := Mission{ID: 1, Name: Some("Mission_Made_Up"), Status: MissionIsActive, Details: BeyondLookBack, Expires: Some(at(1).Add(24 * time.Hour))}
	if r := missionOf(t, v.Missions, 1); !reflect.DeepEqual(r, want) {
		t.Errorf("stub = %+v\nwant %+v", r, want)
	}
	if !slices.Contains(v.Warnings, Warning{Kind: WarnMissionWithoutDetails, Count: 2}) {
		t.Errorf("warnings = %+v, want one for the two stubs", v.Warnings)
	}
}

func walkAcceptanceInNoFile(t *testing.T) {
	src := source(file(-2, login(-2880, pilot, pilotFID), activeList(-2880)), listingLogin(0, listEntry(7, 2*86400)))
	tr := track(src)
	v := missionsOf(t, tr)
	if src.olderCalls != 2 || v.Counts.FilesWalked != 2 {
		t.Errorf("%d Older calls, %d files walked; want 2 and 2: every file read", src.olderCalls, v.Counts.FilesWalked)
	}
	if r := missionOf(t, v.Missions, 7); r.Details != NotInJournals || r.Status != MissionIsActive || r.Expires != Some(at(1).Add(48*time.Hour)) {
		t.Errorf("stub = %+v, want active, its details not in the journals, expiring two days after the list", r)
	}
	// Asked again, the walk does not start over.
	missionsOf(t, tr)
	if src.olderCalls != 2 {
		t.Errorf("asked again: %d Older calls, want still 2", src.olderCalls)
	}
}

// walkFailedStubNotLookedFor checks that a stub the login's list named as
// failed, whose acceptance no need looks for, says so while older files are
// left, rather than that its acceptance is in no file; and that once a walk
// has read the file that holds it, its details are known.
func walkFailedStubNotLookedFor(t *testing.T) {
	newest := func() *fakeFile {
		return file(1, login(1440, pilot, pilotFID), locatedDocked(1441, origin, originDock, "Orbis"),
			missionList(1441, nil, []ListedMission{listEntry(7, 0)}, nil))
	}
	src := source(file(0, login(0, pilot, pilotFID), locatedDocked(0, origin, originDock, "Orbis"), activeList(0), acceptance(5, 7, 3000)), newest())
	tr := track(src)
	v := missionsOf(t, tr)
	if src.olderCalls != 0 {
		t.Errorf("%d Older calls, want none: a failed mission's acceptance is not looked for", src.olderCalls)
	}
	if r := missionOf(t, v.Missions, 7); r.Details != NotLookedFor || r.Status != MissionIsFailed {
		t.Errorf("failed stub = %+v, want failed, its details not looked for", r)
	}
	// The vouchers question walks to the oldest file, which holds the
	// acceptance: then its details are known.
	if _, err := tr.Vouchers(t.Context()); err != nil {
		t.Fatal(err)
	}
	if r := missionOf(t, missionsOf(t, tr).Missions, 7); r.Details != KnownYes || r.Status != MissionIsFailed {
		t.Errorf("failed mission after the walk = %+v, want failed, with its details", r)
	}
	// With every file read and no acceptance in any, it is in no journal.
	tr = track(source(file(0, login(0, pilot, pilotFID), activeList(0)), newest()))
	if _, err := tr.Vouchers(t.Context()); err != nil {
		t.Fatal(err)
	}
	if r := missionOf(t, missionsOf(t, tr).Missions, 7); r.Details != NotInJournals {
		t.Errorf("failed stub after every file = %+v, want its details in no journal", r)
	}
}
