package livecheck

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The materials replay: every full list of materials the game writes,
// against the materials the server held for that commander just before it.
// It replays a journal folder through commander.State, the one
// implementation of the rules, one event at a time, so the rules under test
// are those the Tracker runs.
//
// What it compares is fixed by docs/plan-milestone-2.md, section 11, and may
// not change to get a pass: the count of every material, in the list or
// held, exactly. A material one side does not name is at zero there. Nothing
// is left out of the comparison. The first list of a commander is set
// aside: nothing was held.

// materialsReplayCount is what the materials replay found, in counts.
type materialsReplayCount struct {
	Cases          int // lists of a commander whose materials were held
	Matched        int // cases in which every count compared agreed
	SetAside       int // lists of a commander whose materials were not held
	CountsCompared int // materials compared, over every case

	// The materials whose counts disagreed, by how.
	WrongCount       int // named on both sides, with other counts
	HeldAndNotListed int // held above zero, and not named by the list
	ListedAndNotHeld int // named by the list above zero, and held at zero or not at all
}

// String is the one line the replay logs. It holds counts only.
func (c materialsReplayCount) String() string {
	return fmt.Sprintf("replay materials: cases=%d matched=%d set_aside=%d counts_compared=%d",
		c.Cases, c.Matched, c.SetAside, c.CountsCompared)
}

// mismatches names what disagreed, with counts only.
func (c materialsReplayCount) mismatches() string {
	return fmt.Sprintf("wrong_count=%d held_and_not_listed=%d listed_and_not_held=%d",
		c.WrongCount, c.HeldAndNotListed, c.ListedAndNotHeld)
}

// replayMaterialsFolder reads the journal folder dir whole and replays it.
func replayMaterialsFolder(ctx context.Context, dir string) (materialsReplayCount, error) {
	batches, err := readFolder(ctx, dir)
	if err != nil {
		return materialsReplayCount{}, err
	}
	return replayMaterials(batches), nil
}

// replayMaterials applies batches, oldest first, to a new State one event at
// a time. A case is a list the State applied for a commander whose materials
// it already held: the counts held just before the list are compared with
// the list's, read from the State just after it. A list the State did not
// apply, such as one of a Legacy file or one before any login, is no case:
// after it the State holds no list of the line's time.
func replayMaterials(batches []commander.Batch) materialsReplayCount {
	var c materialsReplayCount
	s := commander.NewState()
	for _, b := range batches {
		events := b.Events
		b.Events = nil
		s.ApplyBatch(b) // the facts of the file, then its events one at a time
		for _, e := range events {
			list, isList := e.(commander.MaterialsListed)
			if !isList {
				s.Apply(e)
				continue
			}
			held, wasHeld := s.MaterialCounts()
			s.Apply(e)
			game, ok := s.MaterialCounts()
			if !ok || !game.ListedAt.Equal(list.At) {
				continue // not applied
			}
			if !wasHeld {
				c.SetAside++
				continue
			}
			c.judge(held.Counts, game.Counts)
		}
	}
	return c
}

// judge counts one case: the counts held against the game's list.
func (c *materialsReplayCount) judge(held, game map[string]int) {
	symbols := slices.Collect(maps.Keys(held))
	for sym := range game {
		if _, ok := held[sym]; !ok {
			symbols = append(symbols, sym)
		}
	}
	slices.Sort(symbols)
	matched := true
	for _, sym := range symbols {
		c.CountsCompared++
		h := held[sym]
		g, listed := game[sym]
		switch {
		case h == g:
			continue
		case !listed:
			c.HeldAndNotListed++
		case h == 0:
			c.ListedAndNotHeld++
		default:
			c.WrongCount++
		}
		matched = false
	}
	c.Cases++
	if matched {
		c.Matched++
	}
}

// TestReplayMaterials runs the materials replay over the real journal
// folder. It passes when every case matches and there is at least one. It
// logs one line of counts, and on a mismatch the counts of what disagreed.
func TestReplayMaterials(t *testing.T) {
	dir := journalFolder(t)
	c, err := replayMaterialsFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	if c.Cases == 0 {
		t.Error("no list of materials followed an earlier one of its commander, so the material rules were not tested")
	}
	if c.Matched != c.Cases {
		t.Errorf("%d of %d lists of materials disagree with the materials held; materials that disagree: %s", c.Cases-c.Matched, c.Cases, c.mismatches())
	}
}
