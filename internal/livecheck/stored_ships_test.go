package livecheck

import (
	"context"
	"fmt"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The stored-ship check: every list of stored ships the game writes, against
// the stored ships the server held for that commander just before it. It
// replays a journal folder through commander.State, the one implementation of
// the rules, one event at a time, so the rules under test are those the
// Tracker runs.
//
// What it compares is fixed by the fleet cycle's plan, and may not change to
// get a pass. A case matches when the ships held and the ships listed have the
// same ship ids, and each is at the same market id or in transit on both
// sides. Whether a ship held is in transit is judged at the time of the list
// line being compared, never on the clock of the test. A ship the list gives
// as here is at the list's own market. The first list of a commander is set
// aside: nothing was held. Nothing else is left out.

// storedShipsCount is what the stored-ship check found, in counts.
type storedShipsCount struct {
	Cases    int // lists of a commander whose stored ships were held
	Matched  int // cases in which every ship agreed
	SetAside int // lists of a commander whose stored ships were not held

	// The ships that disagreed, by what disagreed.
	WrongPlace       int
	HeldAndNotListed int
	ListedAndNotHeld int
}

// String is the one line the check logs. It holds counts only.
func (c storedShipsCount) String() string {
	return fmt.Sprintf("live stored ships: cases=%d matched=%d set_aside=%d", c.Cases, c.Matched, c.SetAside)
}

// mismatches names what disagreed, with counts only.
func (c storedShipsCount) mismatches() string {
	return fmt.Sprintf("place=%d held_and_not_listed=%d listed_and_not_held=%d", c.WrongPlace, c.HeldAndNotListed, c.ListedAndNotHeld)
}

// liveStoredShipsFolder reads the journal folder dir whole and checks it.
func liveStoredShipsFolder(ctx context.Context, dir string) (storedShipsCount, error) {
	batches, err := readFolder(ctx, dir)
	if err != nil {
		return storedShipsCount{}, err
	}
	return liveStoredShips(batches), nil
}

// liveStoredShips applies batches, oldest first, to a new State one event at
// a time. A case is a list the State applied for a commander whose stored
// ships it already held: the ships held just before the list, judged at the
// list's time, are compared with the list's line. A list the State did not
// apply, such as one of a Legacy file or one before any login, is no case:
// after it the State holds no list of the line's time.
func liveStoredShips(batches []commander.Batch) storedShipsCount {
	var c storedShipsCount
	s := commander.NewState()
	for _, b := range batches {
		events := b.Events
		b.Events = nil
		s.ApplyBatch(b) // the facts of the file, then its events one at a time
		for _, e := range events {
			list, isList := e.(commander.StoredShipsListed)
			if !isList {
				s.Apply(e)
				continue
			}
			held := s.StoredShips(list.At)
			s.Apply(e)
			if after := s.StoredShips(list.At); after.Known != commander.KnownYes || !after.ListedAt.Equal(list.At) {
				continue // not applied
			}
			if held.Known != commander.KnownYes {
				c.SetAside++
				continue
			}
			c.judge(held.Ships, list)
		}
	}
	return c
}

// shipPlace is what the check compares of where one ship is.
type shipPlace struct {
	inTransit bool
	market    commander.Opt[commander.MarketID]
}

// judge counts one case: the ships held against the game's list.
func (c *storedShipsCount) judge(heldShips []commander.StoredShip, list commander.StoredShipsListed) {
	held := map[commander.ShipID]shipPlace{}
	for _, sh := range heldShips {
		p := shipPlace{inTransit: sh.Place.InTransit}
		if !p.inTransit {
			p.market = sh.Place.Station.MarketID
		}
		held[sh.ID] = p
	}
	game := map[commander.ShipID]shipPlace{}
	for _, sh := range list.Here {
		game[sh.ShipID] = shipPlace{market: list.MarketID}
	}
	for _, sh := range list.Remote {
		p := shipPlace{inTransit: sh.InTransit.Value}
		if !p.inTransit {
			p.market = sh.MarketID
		}
		game[sh.ShipID] = p
	}
	matched := true
	for id, h := range held {
		g, ok := game[id]
		switch {
		case !ok:
			c.HeldAndNotListed++
			matched = false
		case h != g:
			c.WrongPlace++
			matched = false
		}
	}
	for id := range game {
		if _, ok := held[id]; !ok {
			c.ListedAndNotHeld++
			matched = false
		}
	}
	c.Cases++
	if matched {
		c.Matched++
	}
}

// TestLiveStoredShips runs the stored-ship check over the real journal
// folder. It passes when every case matches and there is at least one. It
// logs one line of counts, and on a mismatch the counts of what disagreed.
func TestLiveStoredShips(t *testing.T) {
	dir := journalFolder(t)
	c, err := liveStoredShipsFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	if c.Cases == 0 {
		t.Error("no list of stored ships followed an earlier one of its commander, so the stored-ship rules were not tested")
	}
	if c.Matched != c.Cases {
		t.Errorf("%d of %d lists of stored ships disagree with the ships held; ships that disagree: %s", c.Cases-c.Matched, c.Cases, c.mismatches())
	}
}
