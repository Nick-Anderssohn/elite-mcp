package journal

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestEveryLadderHasAField checks that the table from a ladder to the key it
// is read from names every ladder commander lists, once, and that each key
// gives its own ladder: a line that gives one ladder alone gives that ladder
// alone.
func TestEveryLadderHasAField(t *testing.T) {
	var got []commander.Ladder
	for _, l := range ladderFields {
		got = append(got, l.ladder)
	}
	if want := commander.AllLadders(); !slices.Equal(got, want) {
		t.Errorf("ladders read = %v, want %v, in order", got, want)
	}
	for key, want := range map[string]commander.Ladder{
		"Combat": commander.LadderCombat, "Trade": commander.LadderTrade, "Explore": commander.LadderExploration,
		"Soldier": commander.LadderMercenary, "Exobiologist": commander.LadderExobiologist, "CQC": commander.LadderCQC,
		"Federation": commander.LadderFederation, "Empire": commander.LadderEmpire,
	} {
		got := decodeOne(t, journaltest.Promotion{Ladder: key, Rank: 5}.Line()).(commander.Promoted)
		if !reflect.DeepEqual(got.Ranks, map[commander.Ladder]int{want: 5}) {
			t.Errorf("a promotion of %s = %v, want %s alone", key, got.Ranks, want)
		}
	}
}

// TestRankLineShapes checks what the rank lines keep of a line the game
// could write: a ladder left out is not given, a null is not given, a key of
// no ladder is not read, and a value that is not a whole number drops the
// line.
func TestRankLineShapes(t *testing.T) {
	t.Run("a_ladder_left_out", func(t *testing.T) {
		got := decodeOne(t, journaltest.Rank{Ranks: journaltest.Ladders{Combat: 3}, Omit: []string{"Soldier", "Exobiologist"}}.Line()).(commander.RanksListed)
		if len(got.Ranks) != 6 || got.Ranks[commander.LadderCombat] != 3 {
			t.Errorf("ranks = %v, want six ladders, combat 3", got.Ranks)
		}
		for _, l := range []commander.Ladder{commander.LadderMercenary, commander.LadderExobiologist} {
			if _, given := got.Ranks[l]; given {
				t.Errorf("%s, left out of the line, is given", l)
			}
		}
	})
	t.Run("null_is_not_given", func(t *testing.T) {
		got := decodeOne(t, `{ "timestamp":"2026-12-01T18:00:00Z", "event":"Progress", "Combat":41, "CQC":null }`).(commander.RankProgressListed)
		if !reflect.DeepEqual(got.Percent, map[commander.Ladder]int{commander.LadderCombat: 41}) {
			t.Errorf("percent = %v, want combat alone", got.Percent)
		}
	})
	t.Run("a_key_of_no_ladder_is_not_read", func(t *testing.T) {
		got := decodeOne(t, `{ "timestamp":"2026-12-01T18:00:00Z", "event":"Promotion", "Powerplay":"high", "Trade":6 }`).(commander.Promoted)
		if !reflect.DeepEqual(got.Ranks, map[commander.Ladder]int{commander.LadderTrade: 6}) {
			t.Errorf("ranks = %v, want trade alone", got.Ranks)
		}
		none := decodeOne(t, journaltest.Promotion{Omit: []string{"Combat"}}.Line()).(commander.Promoted)
		if len(none.Ranks) != 0 {
			t.Errorf("a promotion that names no ladder = %v, want none", none.Ranks)
		}
	})
	for name, line := range map[string]string{
		"rank_as_text":            `{ "timestamp":"2026-12-01T18:00:00Z", "event":"Rank", "Combat":"3" }`,
		"rank_with_a_fraction":    `{ "timestamp":"2026-12-01T18:00:00Z", "event":"Rank", "Trade":5.5 }`,
		"percent_with_a_fraction": `{ "timestamp":"2026-12-01T18:00:00Z", "event":"Progress", "Combat":41.5 }`,
		"promotion_as_a_list":     `{ "timestamp":"2026-12-01T18:00:00Z", "event":"Promotion", "Combat":[ 4 ] }`,
		"no_time":                 journaltest.Rank{Omit: []string{"timestamp"}}.Line(),
	} {
		t.Run("dropped_"+name, func(t *testing.T) {
			if events, known, ok := decodeLine([]byte(line)); !known || ok || events != nil {
				t.Errorf("known=%v ok=%v and %d events, want the line dropped", known, ok, len(events))
			}
		})
	}
}

// TestTrackerRanksOnAFolder runs the ranks question on a folder written as
// the game writes it: a login's two lists, then a promotion.
func TestTrackerRanksOnAFolder(t *testing.T) {
	day := clock(2026, 12, 1, 12, 0)
	later := day.Add(10 * time.Minute)
	f := journaltest.New(t)
	lines := []string{header(day), journaltest.Commander{At: day}.Line(),
		journaltest.Rank{At: day, Ranks: journaltest.Ladders{Combat: 3, Trade: 5, Explore: 4}}.Line(),
		journaltest.Progress{At: day, Percent: journaltest.Ladders{Combat: 41, Trade: 88, Explore: 10}}.Line()}
	lines = append(lines, loginBlock(day, "Sol")[1:]...)
	lines = append(lines, journaltest.Promotion{At: later, Ladder: "Trade", Rank: 6}.Line())
	f.Journal(journaltest.Name(day, 1), lines...)

	v, err := trackerOn(f, later).Ranks(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	r := v.Ranks
	if r.Known != commander.KnownYes || !r.ListedAt.Equal(day) || len(r.Ladders) != len(commander.AllLadders()) {
		t.Fatalf("ranks = %+v, want the login's lists", r)
	}
	if c, _ := r.Of(commander.LadderCombat); c.Rank != commander.Some(3) || c.Name != commander.Some("Competent") || c.Progress != commander.Some(41) {
		t.Errorf("combat = %+v, want Competent, rank 3, at 41 percent", c)
	}
	if tr, _ := r.Of(commander.LadderTrade); tr.Rank != commander.Some(6) || tr.Progress != commander.Some(0) || !tr.RankAt.Equal(later) {
		t.Errorf("trade = %+v, want rank 6 at 0 percent, from the promotion", tr)
	}
}
