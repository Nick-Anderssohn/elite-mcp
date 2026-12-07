package statetools_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// commanderRanks is the tool's name, as a client calls it.
const commanderRanks = "commander_ranks"

// The made-up times of a ranks view.
var (
	ranksAt     = fixedNow.Add(-2 * time.Hour)
	promotedAt  = fixedNow.Add(-30 * time.Minute)
	ladderNames = []string{"combat", "trade", "exploration", "mercenary", "exobiologist", "cqc", "federation", "empire"}
)

// ladderRank returns a ladder's rank as commander gives it: the number, with
// its names from the table, and the percentage, as of the login.
func ladderRank(l commander.Ladder, n, percent int) commander.LadderRank {
	lr := commander.LadderRank{Ladder: l, Rank: commander.Some(n), RankAt: ranksAt, Progress: commander.Some(percent), ProgressAt: ranksAt}
	if name, ok := gamedata.RankName(string(l), n); ok {
		lr.Name = commander.Some(name)
	}
	top, _ := gamedata.TopRank(string(l))
	if n >= top {
		lr.AtTop = true
	} else if next, ok := gamedata.RankName(string(l), n+1); ok {
		lr.NextName = commander.Some(next)
	}
	return lr
}

// ranksView is a view of every ladder known: combat 3 at 41 percent, trade
// 5 at 88, exploration 4 at 10, and the other five at 0.
func ranksView() commander.RanksView {
	v := commander.RanksView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 20, FilesWalked: 1}},
		Ranks: commander.Ranks{
			Known: commander.KnownYes, ListedAt: ranksAt, ProgressKnown: commander.KnownYes, ProgressListedAt: ranksAt,
		},
	}
	figures := map[commander.Ladder][2]int{commander.LadderCombat: {3, 41}, commander.LadderTrade: {5, 88}, commander.LadderExploration: {4, 10}}
	for _, l := range commander.AllLadders() {
		f := figures[l]
		v.Ranks.Ladders = append(v.Ranks.Ladders, ladderRank(l, f[0], f[1]))
	}
	return v
}

// withLadder returns v with the ladder l replaced by lr.
func withLadder(v commander.RanksView, lr commander.LadderRank) commander.RanksView {
	ladders := append([]commander.LadderRank(nil), v.Ranks.Ladders...)
	for i := range ladders {
		if ladders[i].Ladder == lr.Ladder {
			ladders[i] = lr
		}
	}
	v.Ranks.Ladders = ladders
	return v
}

func TestCommanderRanksBuildsOutput(t *testing.T) {
	t.Run("all_ladders", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{ranks: ranksView()}, commanderRanks, map[string]any{})
		rows := rowsOf(t, got, "ranks")
		if !reflect.DeepEqual(fieldsOf(rows, "ladder"), []any{"combat", "trade", "exploration", "mercenary", "exobiologist", "cqc", "federation", "empire"}) {
			t.Errorf("ladders = %v, want the eight in order", fieldsOf(rows, "ladder"))
		}
		want := map[string]any{
			"ladder": "combat", "rank": 3.0, "name": "Competent", "next_name": "Expert", "at_top": false,
			"progress_percent": 41.0, "progress_as_of": timestamp(ranksAt),
		}
		if !reflect.DeepEqual(rows[0], want) {
			t.Errorf("combat = %v\nwant %v", rows[0], want)
		}
		if m := rowWith(t, rows, "ladder", "mercenary"); m["rank"] != 0.0 || m["name"] != "Defenceless" || m["progress_percent"] != 0.0 {
			t.Errorf("mercenary = %v, want rank 0, Defenceless, at 0 percent: zero is a figure", m)
		}
		if got["ranks_as_of"] != timestamp(ranksAt) || len(notKnownParts(t, got)) != 0 || len(warningsOf(t, got)) != 0 {
			t.Errorf("ranks_as_of %v, not_known %v, warnings %v; want the list's time, nothing missing and no warning", got["ranks_as_of"], got["not_known"], got["warnings"])
		}
	})

	t.Run("after_a_promotion", func(t *testing.T) {
		trade := ladderRank(commander.LadderTrade, 6, 0)
		trade.RankAt, trade.ProgressAt = promotedAt, promotedAt
		_, got := answerTo(t, &fakeTracker{ranks: withLadder(ranksView(), trade)}, commanderRanks, map[string]any{})
		row := rowWith(t, rowsOf(t, got, "ranks"), "ladder", "trade")
		if row["rank"] != 6.0 || row["name"] != "Entrepreneur" || row["next_name"] != "Tycoon" ||
			row["progress_percent"] != 0.0 || row["progress_as_of"] != timestamp(promotedAt) {
			t.Errorf("trade after a promotion = %v, want Entrepreneur at 0 percent as of the promotion", row)
		}
		if got["ranks_as_of"] != timestamp(ranksAt) {
			t.Errorf("ranks_as_of = %v, want the login's list", got["ranks_as_of"])
		}
	})

	t.Run("at_the_top", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{ranks: withLadder(ranksView(), ladderRank(commander.LadderEmpire, 14, 100))}, commanderRanks, map[string]any{})
		row := rowWith(t, rowsOf(t, got, "ranks"), "ladder", "empire")
		if row["name"] != "King" || row["at_top"] != true {
			t.Errorf("empire at the top = %v, want King at the top", row)
		}
		if _, ok := row["next_name"]; ok {
			t.Errorf("empire at the top has a next_name: %v", row)
		}
	})

	t.Run("number_in_no_table", func(t *testing.T) {
		lr := commander.LadderRank{Ladder: commander.LadderCombat, Rank: commander.Some(14), RankAt: ranksAt, AtTop: true,
			Progress: commander.Some(0), ProgressAt: ranksAt}
		v := withLadder(ranksView(), lr)
		v.Warnings = []commander.Warning{{Kind: commander.WarnRankNotInTable, Count: 1}}
		_, got := answerTo(t, &fakeTracker{ranks: v}, commanderRanks, map[string]any{})
		row := rowWith(t, rowsOf(t, got, "ranks"), "ladder", "combat")
		if row["rank"] != 14.0 || row["at_top"] != true {
			t.Errorf("combat 14 = %v, want the number, at the top", row)
		}
		for _, absent := range []string{"name", "next_name"} {
			if _, ok := row[absent]; ok {
				t.Errorf("combat 14 has a %s: %v", absent, row)
			}
		}
		if ws := warningsOf(t, got); len(ws) != 1 || !strings.Contains(ws[0], "rank names table") {
			t.Errorf("warnings = %q, want the one for the number the table lacks", ws)
		}
	})

	t.Run("not_known", func(t *testing.T) {
		for _, k := range []commander.Known{commander.NotInJournals, commander.BeyondLookBack, commander.NotWrittenYet} {
			v := commander.RanksView{Meta: commander.Meta{TakenAt: fixedNow, Game: commander.GameIsStarting}, Ranks: commander.Ranks{Known: k}}
			_, got := answerTo(t, &fakeTracker{ranks: v}, commanderRanks, map[string]any{})
			if rows := rowsOf(t, got, "ranks"); len(rows) != 0 {
				t.Errorf("%v: ranks = %v, want an empty list", k, rows)
			}
			if _, ok := got["ranks_as_of"]; ok {
				t.Errorf("%v: ranks_as_of is given", k)
			}
			if e := notKnownEntry(t, got, "ranks"); e["why"] == "" || e["how_to_get_it"] == "" {
				t.Errorf("%v: not_known = %v, want why and how to get the ranks", k, e)
			}
		}

		// The ranks known, the progress not: the rows have no percentage,
		// and not_known says why.
		v := ranksView()
		v.Ranks.ProgressKnown, v.Ranks.ProgressListedAt = commander.NotWrittenYet, time.Time{}
		for i := range v.Ranks.Ladders {
			v.Ranks.Ladders[i].Progress, v.Ranks.Ladders[i].ProgressAt = commander.Opt[int]{}, time.Time{}
		}
		_, got := answerTo(t, &fakeTracker{ranks: v}, commanderRanks, map[string]any{})
		for _, row := range rowsOf(t, got, "ranks") {
			if _, ok := row["progress_percent"]; ok {
				t.Errorf("a row has a percentage with no progress list: %v", row)
			}
		}
		if e := notKnownEntry(t, got, "ranks.progress_percent"); e["why"] != "The game has not written it yet." {
			t.Errorf("not_known = %v, want the progress not written yet", e)
		}

		// A ladder a list left out: its row has no rank, or no percentage,
		// and not_known says so.
		v = ranksView()
		v.Ranks.Ladders[3] = commander.LadderRank{Ladder: commander.LadderMercenary, RankAt: ranksAt, ProgressAt: ranksAt}
		_, got = answerTo(t, &fakeTracker{ranks: v}, commanderRanks, map[string]any{})
		if row := rowWith(t, rowsOf(t, got, "ranks"), "ladder", "mercenary"); len(row) != 1 {
			t.Errorf("mercenary, left out of the lists = %v, want its ladder alone", row)
		}
		if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"ranks.rank", "ranks.progress_percent"}) {
			t.Errorf("not_known parts = %v, want the rank and the percentage of a ladder left out", parts)
		}
	})
}

// largestCommanderRanks is every ladder known, at a rank with the longest
// names, with every warning given.
func largestCommanderRanks(t *testing.T) {
	v := ranksView()
	for i, lr := range v.Ranks.Ladders {
		lr.Name, lr.NextName = commander.Some(longText(60)), commander.Some(longText(60))
		lr.Rank, lr.Progress = commander.Some(999999999), commander.Some(100)
		v.Ranks.Ladders[i] = lr
	}
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	text, got := answerTo(t, &fakeTracker{ranks: v}, commanderRanks, map[string]any{})
	if n := len(rowsOf(t, got, "ranks")); n != len(commander.AllLadders()) {
		t.Fatalf("the answer lists %d ranks, want %d", n, len(commander.AllLadders()))
	}
	fitsBudget(t, text)
}

// commanderRanksFields are the property paths commander_ranks may answer
// with.
var commanderRanksFields = append([]string{
	"ranks_as_of", "ranks", "ranks[]", "ranks[].ladder", "ranks[].rank", "ranks[].name", "ranks[].progress_percent",
	"ranks[].progress_as_of", "ranks[].next_name", "ranks[].at_top",
}, envelopeFields...)

// onlyListedCommanderRanks fills a ranks view with a marker in every text it
// can hold, and checks that the answer holds only commander_ranks' fields,
// each marker only where its field goes.
func onlyListedCommanderRanks(t *testing.T) {
	v := ranksView()
	v.Ranks.Ladders = []commander.LadderRank{{
		Ladder: "M-ladder", Rank: commander.Some(9101), RankAt: ranksAt, Name: commander.Some("M-rankname"),
		NextName: commander.Some("M-nextname"), Progress: commander.Some(9102), ProgressAt: ranksAt,
	}}
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	requireEveryStringMarked(t, reflect.ValueOf(v), "RanksView")

	text, got := answerTo(t, &fakeTracker{ranks: v}, commanderRanks, map[string]any{})
	onlyListed(t, text, got, commanderRanksFields, map[string]string{
		"M-ladder": "ranks[].ladder", "M-rankname": "ranks[].name", "M-nextname": "ranks[].next_name",
	})
}

// commanderRanksDescriptionRules checks what commander_ranks's description
// must say.
func commanderRanksDescriptionRules(t *testing.T) {
	descriptionRules(t, &fakeTracker{ranks: ranksView()}, commanderRanks,
		"Reports the player's pilot ranks in Elite Dangerous",
		strings.Join(ladderNames[:len(ladderNames)-1], ", ")+" and empire", "toward the next rank", // what it answers
		"journal files on this pc", "a table bundled with the server", "changes nothing", "calls no outside service", // where each part comes from
		"those of the last login, with every promotion since applied", // how old the ranks are
		"short of a promotion, is not known until the next login",     // what cannot be known
		"mercenary and exobiologist are the on-foot ladders",
		"male form", "female commander", // the Empire's names
		"reputation with the superpowers", "powerplay, are not shown", // what is not shown
		"at_top", "next_name",
		"as_of is the time of the newest journal line",
	)
}
