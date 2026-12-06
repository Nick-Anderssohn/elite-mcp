package livecheck

import (
	"context"
	"fmt"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The check of the merge rule of engineer progress: every list of the
// player's progress with the engineers the game writes at a login, against
// the progress the server held for that commander just before it. It
// replays a journal folder through commander.State, the one implementation
// of the rules, one event at a time, so the rules under test are those the
// Tracker runs.
//
// What it compares is fixed by the engineers cycle's plan and may not change
// to get a pass. A case is a list for a commander whose progress the State
// already held. It matches when every rank the list gives equals the rank
// held just before it, for an engineer held with a rank, and every engineer
// held is in the list. An engineer or a rank the list gives and the State
// did not hold is not compared: a first meeting and a first rank can come
// with no line of their own. The first list of a commander is set aside:
// nothing was held. The stages are compared too, and reported without being
// asserted: the game can send an invitation with no line.

// engineersCount is what the check found, in counts.
type engineersCount struct {
	Cases        int // lists of a commander whose progress was held
	Matched      int // cases in which every rank compared agreed and every engineer held was listed
	SetAside     int // lists of a commander whose progress was not held
	StagesAgreed int // cases in which every engineer held was listed at the stage held

	RanksCompared int // ranks compared, over every case

	// What disagreed, by how.
	WrongRank        int // engineers held with a rank and listed with another
	HeldAndNotListed int // engineers held and not in the list
}

// String is the one line the check logs. It holds counts only.
func (c engineersCount) String() string {
	return fmt.Sprintf("live engineers: cases=%d matched=%d set_aside=%d stages_agreed=%d",
		c.Cases, c.Matched, c.SetAside, c.StagesAgreed)
}

// mismatches names what disagreed, with counts only.
func (c engineersCount) mismatches() string {
	return fmt.Sprintf("ranks_compared=%d wrong_rank=%d held_and_not_listed=%d",
		c.RanksCompared, c.WrongRank, c.HeldAndNotListed)
}

// checkEngineersFolder reads the journal folder dir whole and checks it.
func checkEngineersFolder(ctx context.Context, dir string) (engineersCount, error) {
	batches, err := readFolder(ctx, dir)
	if err != nil {
		return engineersCount{}, err
	}
	return checkEngineers(batches), nil
}

// checkEngineers applies batches, oldest first, to a new State one event at
// a time. A case is a list the State applied for a commander whose progress
// it already held: the progress held just before the list is compared with
// the list's, read from the State just after it. A list the State did not
// apply, such as one of a Legacy file or one before any login, is no case:
// after it the State holds no list of the line's time.
func checkEngineers(batches []commander.Batch) engineersCount {
	var c engineersCount
	s := commander.NewState()
	for _, b := range batches {
		events := b.Events
		b.Events = nil
		s.ApplyBatch(b) // the facts of the file, then its events one at a time
		for _, e := range events {
			list, isList := e.(commander.EngineersListed)
			if !isList {
				s.Apply(e)
				continue
			}
			held := s.Engineers()
			s.Apply(e)
			game := s.Engineers()
			if game.Known != commander.KnownYes || !game.ListedAt.Equal(list.At) {
				continue // not applied
			}
			if held.Known != commander.KnownYes {
				c.SetAside++
				continue
			}
			c.judge(held, game)
		}
	}
	return c
}

// judge counts one case: the progress held against the game's list.
func (c *engineersCount) judge(held, game commander.Engineers) {
	matched, stagesAgreed := true, true
	for _, h := range held.Named {
		g, listed := game.Of(h.ID)
		if !listed {
			c.HeldAndNotListed++
			matched, stagesAgreed = false, false
			continue
		}
		if h.Rank.Given && g.Rank.Given {
			c.RanksCompared++
			if h.Rank.Value != g.Rank.Value {
				c.WrongRank++
				matched = false
			}
		}
		if h.Stage != g.Stage {
			stagesAgreed = false
		}
	}
	c.Cases++
	if matched {
		c.Matched++
	}
	if stagesAgreed {
		c.StagesAgreed++
	}
}

// TestLiveEngineers runs the check of the merge rule over the real journal
// folder. It passes when every case matches and there is at least one. It
// logs one line of counts, and on a mismatch the counts of what disagreed.
func TestLiveEngineers(t *testing.T) {
	dir := journalFolder(t)
	c, err := checkEngineersFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	if c.Cases == 0 {
		t.Error("no engineer list followed an earlier one of its commander, so the merge rule was not tested")
	}
	if c.Matched != c.Cases {
		t.Errorf("%d of %d engineer lists disagree with the progress held; what disagrees: %s", c.Cases-c.Matched, c.Cases, c.mismatches())
	}
}
