package livecheck

import (
	"context"
	"fmt"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The check of the rank rules: every list of the player's pilot ranks the
// game writes at a login, against the ranks the server held for that
// commander just before it. It replays a journal folder through
// commander.State, the one implementation of the rules, one event at a
// time, so the rules under test are those the Tracker runs.
//
// What it compares is fixed by the missions, ranks and vouchers cycle's plan
// and may not change to get a pass. A case is a rank list for a commander
// whose ranks the State already held. It matches when the rank of each of
// the eight ladders equals the rank held just before it. The first list of a
// commander is set aside: nothing was held.

// ranksCount is what the check found, in counts.
type ranksCount struct {
	Cases    int // rank lists of a commander whose ranks were held
	Matched  int // cases in which every ladder's rank agreed
	SetAside int // rank lists of a commander whose ranks were not held

	// WrongRank is how many ladders, over every case, the list gave a rank
	// other than the one held.
	WrongRank int
}

// String is the one line the check logs. It holds counts only.
func (c ranksCount) String() string {
	return fmt.Sprintf("live ranks: cases=%d matched=%d set_aside=%d", c.Cases, c.Matched, c.SetAside)
}

// checkRanksFolder reads the journal folder dir whole and checks it.
func checkRanksFolder(ctx context.Context, dir string) (ranksCount, error) {
	batches, err := readFolder(ctx, dir)
	if err != nil {
		return ranksCount{}, err
	}
	return checkRanks(batches), nil
}

// checkRanks applies batches, oldest first, to a new State one event at a
// time. A case is a rank list the State applied for a commander whose ranks
// it already held: the ranks held just before the list are compared with the
// list's, read from the State just after it. A list the State did not apply,
// such as one of a Legacy file or one before any login, is no case: after it
// the State holds no list of the line's time.
func checkRanks(batches []commander.Batch) ranksCount {
	var c ranksCount
	s := commander.NewState()
	for _, b := range batches {
		events := b.Events
		b.Events = nil
		s.ApplyBatch(b) // the facts of the file, then its events one at a time
		for _, e := range events {
			list, isList := e.(commander.RanksListed)
			if !isList {
				s.Apply(e)
				continue
			}
			held := s.Ranks()
			s.Apply(e)
			game := s.Ranks()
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

// judge counts one case: the ranks held against the game's list.
func (c *ranksCount) judge(held, game commander.Ranks) {
	matched := true
	for _, l := range commander.AllLadders() {
		h, _ := held.Of(l)
		g, _ := game.Of(l)
		if h.Rank != g.Rank {
			c.WrongRank++
			matched = false
		}
	}
	c.Cases++
	if matched {
		c.Matched++
	}
}

// TestLiveRanks runs the check of the rank rules over the real journal
// folder. It passes when every case matches and there is at least one. It
// logs one line of counts, and on a mismatch the count of ladders that
// disagreed.
func TestLiveRanks(t *testing.T) {
	dir := journalFolder(t)
	c, err := checkRanksFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	if c.Cases == 0 {
		t.Error("no rank list followed an earlier one of its commander, so the rank rules were not tested")
	}
	if c.Matched != c.Cases {
		t.Errorf("%d of %d rank lists disagree with the ranks held; wrong_rank=%d", c.Cases-c.Matched, c.Cases, c.WrongRank)
	}
}
