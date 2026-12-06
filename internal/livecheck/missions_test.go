package livecheck

import (
	"context"
	"fmt"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The check of the mission rules: every list of the player's missions the
// game writes at a login, against the missions the server held for that
// commander just before it. It replays a journal folder through
// commander.State, the one implementation of the rules, one event at a time,
// so the rules under test are those the Tracker runs.
//
// What it compares is fixed by the missions, ranks and vouchers cycle's plan
// and may not change to get a pass. A case is a mission list for a commander
// whose missions the State already held. It matches when every mission the
// list names as active or complete was held, as not ended, just before it:
// the State drops a mission at its end, so a mission held is one not ended.
// A listed mission whose acceptance is in no journal file of the folder is
// set aside by itself, and the rest of its list is still compared. The first
// list of a commander is set aside: nothing was held. How many missions were
// held and not listed is reported and not asserted: a mission can fail while
// the player is away, and the game writes no line for it.
//
// The State shows at most commander.MaxMissionRows missions, more than the
// game lets a player take; were more held, a listed mission past the cut
// would count as not held, so such a list fails and never passes unseen.

// missionsCount is what the check found, in counts.
type missionsCount struct {
	Cases    int // mission lists of a commander whose missions were held
	Matched  int // cases in which every listed mission was held
	SetAside int // mission lists of a commander whose missions were not held

	// MissionsSetAside is how many listed missions, over every case, have
	// their acceptance in no journal file, and so were not compared.
	MissionsSetAside int
	// HeldNotListed is how many missions, over every case, were held and not
	// named in the list: reported, not a mismatch.
	HeldNotListed int
	// ListedNotHeld is how many missions, over every case, the list named
	// as active or complete and the State did not hold: each a mismatch.
	ListedNotHeld int
}

// String is the one line the check logs. It holds counts only.
func (c missionsCount) String() string {
	return fmt.Sprintf("live missions: cases=%d matched=%d set_aside=%d missions_set_aside=%d held_not_listed=%d",
		c.Cases, c.Matched, c.SetAside, c.MissionsSetAside, c.HeldNotListed)
}

// checkMissionsFolder reads the journal folder dir whole and checks it.
func checkMissionsFolder(ctx context.Context, dir string) (missionsCount, error) {
	batches, err := readFolder(ctx, dir)
	if err != nil {
		return missionsCount{}, err
	}
	return checkMissions(batches), nil
}

// checkMissions applies batches, oldest first, to a new State one event at a
// time. A case is a mission list the State applied for a commander whose
// missions it already held: the missions held just before the list are
// compared with the list's. A list the State did not apply, such as one of a
// Legacy file or one before any login, is no case: after it the State holds
// no list of the line's time.
func checkMissions(batches []commander.Batch) missionsCount {
	accepted := acceptedMissions(batches)
	var c missionsCount
	s := commander.NewState()
	for _, b := range batches {
		events := b.Events
		b.Events = nil
		s.ApplyBatch(b) // the facts of the file, then its events one at a time
		for _, e := range events {
			list, isList := e.(commander.LoginListsArrived)
			if !isList || !list.Missions.Given {
				s.Apply(e)
				continue
			}
			held := s.Missions(list.At)
			s.Apply(e)
			if game := s.Missions(list.At); game.Known != commander.KnownYes || !game.ListedAt.Equal(list.At) {
				continue // not applied
			}
			if held.Known != commander.KnownYes {
				c.SetAside++
				continue
			}
			c.judge(held, list.Missions.Value, accepted)
		}
	}
	return c
}

// acceptedMissions returns the id of every mission whose acceptance a
// journal file of batches holds.
func acceptedMissions(batches []commander.Batch) map[commander.MissionID]bool {
	out := map[commander.MissionID]bool{}
	for _, b := range batches {
		for _, e := range b.Events {
			if a, ok := e.(commander.MissionAccepted); ok {
				out[a.ID] = true
			}
		}
	}
	return out
}

// judge counts one case: the missions held against the game's list.
func (c *missionsCount) judge(held commander.Missions, list commander.MissionLists, accepted map[commander.MissionID]bool) {
	heldIDs := map[commander.MissionID]bool{}
	for _, m := range held.Rows {
		heldIDs[m.ID] = true
	}
	named := map[commander.MissionID]bool{}
	for _, l := range [][]commander.ListedMission{list.Active, list.Failed, list.Complete} {
		for _, m := range l {
			named[m.ID] = true
		}
	}
	matched := true
	for _, l := range [][]commander.ListedMission{list.Active, list.Complete} {
		for _, m := range l {
			switch {
			case !accepted[m.ID]:
				c.MissionsSetAside++
			case !heldIDs[m.ID]:
				c.ListedNotHeld++
				matched = false
			}
		}
	}
	for id := range heldIDs {
		if !named[id] {
			c.HeldNotListed++
		}
	}
	c.Cases++
	if matched {
		c.Matched++
	}
}

// TestLiveMissions runs the check of the mission rules over the real journal
// folder. It passes when every case matches and there is at least one. It
// logs one line of counts, and on a mismatch the count of listed missions
// that were not held.
func TestLiveMissions(t *testing.T) {
	dir := journalFolder(t)
	c, err := checkMissionsFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	if c.Cases == 0 {
		t.Error("no mission list followed an earlier one of its commander, so the mission rules were not tested")
	}
	if c.Matched != c.Cases {
		t.Errorf("%d of %d mission lists name missions the server did not hold; listed_not_held=%d", c.Cases-c.Matched, c.Cases, c.ListedNotHeld)
	}
}
