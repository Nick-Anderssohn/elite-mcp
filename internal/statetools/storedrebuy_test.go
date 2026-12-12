package statetools_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The tests of the rebuy cost of a stored ship in stored_ships.

// lookBackDaysOf is the look-back's days, as the texts give them.
var lookBackDaysOf = int(commander.LookBack / (24 * time.Hour))

// storedRebuyNoteText is stored_ships' rebuy_cost_note, word for word.
const storedRebuyNoteText = "The game wrote a rebuy cost of 0 with the last loadout of a ship listed. " +
	"It has been seen to write 0 with the first loadout of a ship and a cost above 0 with the next, so a 0 is not known to be what a rebuy would cost. " +
	"The game writes a ship's loadout, with its rebuy cost, when the player boards the ship."

func TestStoredShipsShowRebuy(t *testing.T) {
	withRebuy := func(id uint64, rebuy int64) commander.StoredShip {
		s := listedShip(id, "eagle", "", atHutton)
		s.Rebuy, s.RebuyAsOf = commander.Some(rebuy), commander.Some(rebuyAt)
		return s
	}
	without := func(id uint64) commander.StoredShip {
		s := listedShip(id, "eagle", "", atHutton)
		s.Rebuy, s.RebuyAsOf = commander.Opt[int64]{}, commander.Opt[time.Time]{}
		return s
	}
	answer := func(t *testing.T, ships ...commander.StoredShip) map[string]any {
		t.Helper()
		_, got := answerTo(t, &fakeTracker{ships: storedShipsView(ships...)}, storedShips, map[string]any{})
		return got
	}

	t.Run("a_row_with_a_loadout", func(t *testing.T) {
		row := rowsOf(t, answer(t, withRebuy(4, 123456)), "ships")[0]
		if row["rebuy_cost_cr"] != 123456.0 || row["rebuy_as_of"] != timestamp(rebuyAt) {
			t.Errorf("row = %v, want its rebuy cost and time", row)
		}
	})
	t.Run("a_row_without", func(t *testing.T) {
		got := answer(t, without(4), withRebuy(5, 10))
		row := rowWith(t, rowsOf(t, got, "ships"), "id", 4.0)
		for _, f := range []string{"rebuy_cost_cr", "rebuy_as_of"} {
			if _, ok := row[f]; ok {
				t.Errorf("the row with no loadout has %s: %v", f, row)
			}
		}
		if f, _ := got["flying"].(map[string]any); f == nil || len(namedFor(keysOf(f, ""), "rebuy")) != 0 {
			t.Errorf("flying = %v, want the ship flown with no rebuy cost", got["flying"])
		}
	})
	t.Run("not_known_once", func(t *testing.T) {
		got := answer(t, without(4), without(5), withRebuy(6, 10))
		if parts := notKnownParts(t, got); !slices.Equal(parts, []string{"ships[].rebuy_cost_cr"}) {
			t.Errorf("not_known = %v, want one entry for the rebuy cost", parts)
		}
		e := notKnownEntry(t, got, "ships[].rebuy_cost_cr")
		why := fmt.Sprintf("A ship listed without it has no loadout in the journal files read, those of the last %d days, or one that gives no rebuy cost: "+
			"the game writes a ship's rebuy cost only with the ship's loadout.", lookBackDaysOf)
		if e["why"] != why || e["how_to_get_it"] != "The game writes a ship's loadout, with its rebuy cost, when the player boards the ship." {
			t.Errorf("entry = %v", e)
		}
	})
	t.Run("none_missing_lists_nothing", func(t *testing.T) {
		if parts := notKnownParts(t, answer(t, withRebuy(4, 1), withRebuy(5, 2))); len(parts) != 0 {
			t.Errorf("not_known = %v with every rebuy cost given", parts)
		}
		if parts := notKnownParts(t, answer(t)); len(parts) != 0 {
			t.Errorf("not_known = %v with no row", parts)
		}
		// A row on another page lists nothing on this one.
		_, got := answerTo(t, &fakeTracker{ships: storedShipsView(withRebuy(4, 1), without(5))}, storedShips, map[string]any{"limit": 1})
		if parts := notKnownParts(t, got); len(parts) != 0 {
			t.Errorf("not_known = %v for a row of another page", parts)
		}
	})
	t.Run("a_rebuy_of_zero", func(t *testing.T) {
		got := answer(t, withRebuy(4, 0), withRebuy(5, 0))
		if got["rebuy_cost_note"] != storedRebuyNoteText {
			t.Errorf("rebuy_cost_note = %q\nwant %q", got["rebuy_cost_note"], storedRebuyNoteText)
		}
		if row := rowsOf(t, got, "ships")[0]; row["rebuy_cost_cr"] != 0.0 {
			t.Errorf("the row's rebuy_cost_cr = %v, want 0 as written", row["rebuy_cost_cr"])
		}
	})
	t.Run("no_zero_no_note", func(t *testing.T) {
		if got := answer(t, withRebuy(4, 1), without(5)); got["rebuy_cost_note"] != nil {
			t.Errorf("rebuy_cost_note = %v with no 0", got["rebuy_cost_note"])
		}
	})
	t.Run("texts", func(t *testing.T) {
		cs, _ := connect(t, &fakeTracker{})
		tool := listedTool(t, cs, storedShips)
		for _, tc := range []struct {
			path []string
			want string
		}{
			{[]string{"ships", "[]", "rebuy_cost_cr"}, "The ship's rebuy cost in credits, as the game wrote it with the last loadout of the ship that the journal files read hold. " +
				"Absent when they hold no loadout of the ship, or one that gives no rebuy cost; not_known then says so once for the page. " +
				"A 0 is the game's own figure, passed on as written; rebuy_cost_note then says what is known of it."},
			{[]string{"ships", "[]", "rebuy_as_of"}, "When the game wrote that loadout, in UTC, RFC 3339. " +
				"It writes a ship's next loadout when the player leaves outfitting, boards the ship or logs in aboard it. Absent with rebuy_cost_cr."},
			{[]string{"rebuy_cost_note"}, "Present only when a ship listed has a rebuy_cost_cr of 0: what is known of a 0 the game writes, and what makes it write the ship's next loadout."},
			{[]string{"ships", "[]", "id"}, "The game's id of the ship among the player's ships. ship_loadout and engineering_plan take it in ship_id."},
		} {
			if got := schemaTextAt(t, tool.OutputSchema, tc.path...); got != tc.want {
				t.Errorf("%s = %q\nwant %q", strings.Join(tc.path, "."), got, tc.want)
			}
		}
		const sentence = "rebuy_cost_cr is a stored ship's rebuy cost as the game wrote it with that ship's last loadout, and rebuy_as_of says when; " +
			"a ship with no loadout in the journal files read has neither, and not_known says so once. " +
			"The rebuy cost of the ship the player flies is in ship_loadout. " +
			"A ship's id is what ship_loadout and engineering_plan take in ship_id to answer for that ship. "
		if !strings.Contains(tool.Description, sentence) || strings.Contains(tool.Description, "A ship's rebuy cost is not shown") {
			t.Errorf("the description does not hold the rebuy sentence in place of the old one: %q", tool.Description)
		}
	})
}
