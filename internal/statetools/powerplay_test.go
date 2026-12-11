package statetools_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// powerplayStatus is the tool's name, as a client calls it.
const powerplayStatus = "powerplay_status"

// examplePower and otherPower are made-up Powers: neither exists in the
// game.
const (
	examplePower = "Example Power One"
	otherPower   = "Example Power Two"
)

// The made-up times of a pledge view.
var (
	pledgeLineAt = fixedNow.Add(-20 * time.Minute)
	pledgeRankAt = fixedNow.Add(-26 * time.Hour)
	pledgedAt    = fixedNow.Add(-40 * 24 * time.Hour)
	noLineSince  = fixedNow.Add(-90 * 24 * time.Hour)
	cycleStart   = gamedata.PowerplayCycleStart(fixedNow)
	cycleEnd     = cycleStart.Add(gamedata.PowerplayCycleLength)
)

// pledgeView is a view of a commander pledged to examplePower at rank 3 with
// 7,250 merits, every figure given: the next rank takes 9,000 merits by
// gamedata's rule, and 1,200 merits were gained this cycle.
func pledgeView() commander.PledgeView {
	next, _ := gamedata.PowerplayRankMerits(4)
	return commander.PledgeView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 80, FilesWalked: 3}},
		Pledge: commander.Pledge{
			Known: commander.KnownYes, Pledged: true, LineSaid: true, At: pledgeLineAt,
			Power: commander.Some(examplePower),
			Rank:  commander.Some(3), RankAt: pledgeRankAt,
			Merits: commander.Some(int64(7250)), MeritsAt: pledgeLineAt,
			Since:          commander.Some(pledgedAt),
			NextRankMerits: commander.Some(next), MeritsToNextRank: commander.Some(next - 7250),
			CycleStart: cycleStart, CycleEnd: cycleEnd,
			CycleMerits: commander.Some(int64(1200)), CycleMeritsFrom: cycleStart, CycleMeritsReason: commander.PledgeCountsFromCycleStart,
		},
	}
}

// notPledgedView is a view of a commander who is not pledged, with only the
// cycle; the test sets why.
func notPledgedView() commander.PledgeView {
	v := pledgeView()
	v.Pledge = commander.Pledge{Known: commander.KnownYes, CycleStart: cycleStart, CycleEnd: cycleEnd}
	return v
}

// pledgeFigures are the properties of a pledge that an answer gives only
// when the player is pledged.
var pledgeFigures = []string{
	"pledged_power", "rank", "rank_as_of", "merits", "merits_as_of", "pledged_since", "next_rank_merits", "merits_to_next_rank",
	"merits_this_cycle", "cycle_merits_counted_from", "cycle_merits_counted_from_reason",
}

// ownProperties returns got without the envelope's properties.
func ownProperties(got map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range got {
		if !slices.Contains(envelopeKeys, k) {
			out[k] = v
		}
	}
	return out
}

func TestPowerplayStatusOutput(t *testing.T) {
	t.Run("pledged", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{pledge: pledgeView()}, powerplayStatus, map[string]any{})
		want := map[string]any{
			"pledged": true, "pledge_as_of": timestamp(pledgeLineAt),
			"pledged_power": examplePower,
			"rank":          3.0, "rank_as_of": timestamp(pledgeRankAt),
			"merits": 7250.0, "merits_as_of": timestamp(pledgeLineAt),
			"pledged_since":    timestamp(pledgedAt),
			"next_rank_merits": 9000.0, "merits_to_next_rank": 1750.0,
			"cycle_started": timestamp(cycleStart), "cycle_ends": timestamp(cycleEnd),
			"merits_this_cycle": 1200.0, "cycle_merits_counted_from": timestamp(cycleStart), "cycle_merits_counted_from_reason": "cycle_start",
		}
		if own := ownProperties(got); !reflect.DeepEqual(own, want) {
			t.Errorf("answer = %v\nwant     %v", own, want)
		}
		if len(notKnownParts(t, got)) != 0 || len(warningsOf(t, got)) != 0 {
			t.Errorf("not_known %v, warnings %v; want neither", got["not_known"], got["warnings"])
		}
	})

	t.Run("counts_from_the_oldest_journal", func(t *testing.T) {
		v := pledgeView()
		v.Pledge.CycleMeritsFrom, v.Pledge.CycleMeritsReason = cycleStart.Add(36*time.Hour), commander.PledgeCountsFromOldestJournal
		_, got := answerTo(t, &fakeTracker{pledge: v}, powerplayStatus, map[string]any{})
		if got["cycle_merits_counted_from"] != timestamp(cycleStart.Add(36*time.Hour)) || got["cycle_merits_counted_from_reason"] != "oldest_journal" {
			t.Errorf("counted from %v, %v; want the oldest journal's start", got["cycle_merits_counted_from"], got["cycle_merits_counted_from_reason"])
		}
	})

	t.Run("left", func(t *testing.T) {
		v := notPledgedView()
		v.Pledge.LineSaid, v.Pledge.At = true, pledgeLineAt
		_, got := answerTo(t, &fakeTracker{pledge: v}, powerplayStatus, map[string]any{})
		want := map[string]any{
			"pledged": false, "pledge_as_of": timestamp(pledgeLineAt),
			"cycle_started": timestamp(cycleStart), "cycle_ends": timestamp(cycleEnd),
		}
		if own := ownProperties(got); !reflect.DeepEqual(own, want) {
			t.Errorf("answer = %v\nwant     %v", own, want)
		}
		if parts := notKnownParts(t, got); len(parts) != 0 {
			t.Errorf("not_known = %v, want nothing: no figure of a pledge is missing when there is none", parts)
		}
	})

	t.Run("no_line", func(t *testing.T) {
		for _, reason := range []commander.PledgeCountsFromReason{commander.PledgeCountsFromOldestJournal, commander.PledgeCountsFromLookBackLimit} {
			v := notPledgedView()
			v.Pledge.NoLineSince, v.Pledge.NoLineReason = noLineSince, reason
			_, got := answerTo(t, &fakeTracker{pledge: v}, powerplayStatus, map[string]any{})
			want := map[string]any{
				"pledged":                 false,
				"no_powerplay_line_since": timestamp(noLineSince), "no_powerplay_line_since_reason": string(reason),
				"cycle_started": timestamp(cycleStart), "cycle_ends": timestamp(cycleEnd),
			}
			if own := ownProperties(got); !reflect.DeepEqual(own, want) {
				t.Errorf("%s: answer = %v\nwant     %v", reason, own, want)
			}
			if parts := notKnownParts(t, got); len(parts) != 0 {
				t.Errorf("%s: not_known = %v, want nothing", reason, parts)
			}
		}
		// A start no file gave is left out, and the reason stays.
		v := notPledgedView()
		v.Pledge.NoLineReason = commander.PledgeCountsFromOldestJournal
		_, got := answerTo(t, &fakeTracker{pledge: v}, powerplayStatus, map[string]any{})
		if _, ok := got["no_powerplay_line_since"]; ok || got["no_powerplay_line_since_reason"] != "oldest_journal" {
			t.Errorf("no_powerplay_line_since %v, %v; want no time, and the reason", got["no_powerplay_line_since"], got["no_powerplay_line_since_reason"])
		}
	})

	t.Run("not_known", func(t *testing.T) {
		for _, k := range []commander.Known{commander.NotInJournals, commander.BeyondLookBack, commander.NotWrittenYet} {
			v := commander.PledgeView{
				Meta:   commander.Meta{TakenAt: fixedNow, Game: commander.GameIsStarting},
				Pledge: commander.Pledge{Known: k, CycleStart: cycleStart, CycleEnd: cycleEnd},
			}
			_, got := answerTo(t, &fakeTracker{pledge: v}, powerplayStatus, map[string]any{})
			want := map[string]any{"cycle_started": timestamp(cycleStart), "cycle_ends": timestamp(cycleEnd)}
			if own := ownProperties(got); !reflect.DeepEqual(own, want) {
				t.Errorf("%v: answer = %v\nwant the cycle alone, %v", k, own, want)
			}
			if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"pledged"}) {
				t.Errorf("%v: not_known parts = %v, want pledged", k, parts)
			}
			if e := notKnownEntry(t, got, "pledged"); e["why"] == "" || e["how_to_get_it"] == "" {
				t.Errorf("%v: not_known = %v, want why and how", k, e)
			}
		}
	})

	t.Run("rank_zero", func(t *testing.T) {
		v := pledgeView()
		v.Pledge.Rank, v.Pledge.NextRankGap = commander.Some(0), commander.RankingNotStarted
		v.Pledge.NextRankMerits, v.Pledge.MeritsToNextRank = commander.Opt[int64]{}, commander.Opt[int64]{}
		_, got := answerTo(t, &fakeTracker{pledge: v}, powerplayStatus, map[string]any{})
		if got["rank"] != 0.0 {
			t.Errorf("rank = %v, want 0: the game's own rank", got["rank"])
		}
		for _, absent := range []string{"next_rank_merits", "merits_to_next_rank"} {
			if _, ok := got[absent]; ok {
				t.Errorf("%s is given at rank 0: %v", absent, got[absent])
			}
		}
		if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"next_rank_merits"}) {
			t.Errorf("not_known parts = %v, want next_rank_merits", parts)
		}
		if e := notKnownEntry(t, got, "next_rank_merits"); !strings.Contains(e["why"].(string), "rank 0 before ranking starts") {
			t.Errorf("next_rank_merits' why = %v, want why rank 0 has none", e["why"])
		}
	})

	// A rank so high that the rule of merits gives no figure for the rank
	// above: the why says so, and nothing the game writes gives it.
	t.Run("rank_beyond_the_rule", func(t *testing.T) {
		v := pledgeView()
		v.Pledge.Rank, v.Pledge.NextRankGap = commander.Some(1_000_000), commander.RankBeyondRule
		v.Pledge.NextRankMerits, v.Pledge.MeritsToNextRank = commander.Opt[int64]{}, commander.Opt[int64]{}
		_, got := answerTo(t, &fakeTracker{pledge: v}, powerplayStatus, map[string]any{})
		if got["rank"] != 1_000_000.0 {
			t.Errorf("rank = %v, want 1000000: the rank held", got["rank"])
		}
		for _, absent := range []string{"next_rank_merits", "merits_to_next_rank"} {
			if _, ok := got[absent]; ok {
				t.Errorf("%s is given beyond the rule: %v", absent, got[absent])
			}
		}
		if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"next_rank_merits"}) {
			t.Errorf("not_known parts = %v, want next_rank_merits", parts)
		}
		e := notKnownEntry(t, got, "next_rank_merits")
		if why, _ := e["why"].(string); !strings.Contains(why, "rule of merits gives no figure for a rank this high") {
			t.Errorf("next_rank_merits' why = %v, want why the rule gives none", e["why"])
		}
		if how, ok := e["how_to_get_it"]; ok {
			t.Errorf("next_rank_merits' how_to_get_it = %v, want none: no line the game writes gives it", how)
		}
	})

	t.Run("a_part_no_line_gave", func(t *testing.T) {
		v := pledgeView()
		v.Pledge.Power, v.Pledge.Since = commander.Opt[string]{}, commander.Opt[time.Time]{}
		v.Pledge.Merits, v.Pledge.MeritsAt, v.Pledge.MeritsToNextRank = commander.Opt[int64]{}, time.Time{}, commander.Opt[int64]{}
		_, got := answerTo(t, &fakeTracker{pledge: v}, powerplayStatus, map[string]any{})
		for _, absent := range []string{"pledged_power", "pledged_since", "merits", "merits_as_of", "merits_to_next_rank"} {
			if _, ok := got[absent]; ok {
				t.Errorf("%s is given, and no line gave it: %v", absent, got[absent])
			}
		}
		if got["rank"] != 3.0 || got["next_rank_merits"] != 9000.0 {
			t.Errorf("rank %v, next_rank_merits %v; want what a line gave", got["rank"], got["next_rank_merits"])
		}
		if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"pledged_power", "merits", "pledged_since"}) {
			t.Errorf("not_known parts = %v, want each figure no line gave", parts)
		}
		for _, e := range notKnownEntries(t, got) {
			if e["why"] == "" || e["how_to_get_it"] == "" {
				t.Errorf("not_known entry %v lacks why or what makes the game write it", e)
			}
		}
		// The rank too.
		v = pledgeView()
		v.Pledge.Rank, v.Pledge.RankAt = commander.Opt[int]{}, time.Time{}
		v.Pledge.NextRankMerits, v.Pledge.MeritsToNextRank = commander.Opt[int64]{}, commander.Opt[int64]{}
		_, got = answerTo(t, &fakeTracker{pledge: v}, powerplayStatus, map[string]any{})
		if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"rank"}) {
			t.Errorf("not_known parts = %v, want the rank alone: next_rank_merits follows it", parts)
		}
	})
}

// TestPowerplayStatusTexts checks what the texts of powerplay_status say:
// each statement its description must make, the rule of the merits of a rank
// and of the weekly cycle against gamedata, the six lines of a pledge in the
// description and in the schema text of no_powerplay_line_since, the reasons
// in their schema texts, and that the tool is read-only, local and takes no
// argument.
func TestPowerplayStatusTexts(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{pledge: pledgeView()})
	tool := listedTool(t, cs, powerplayStatus)
	d := tool.Description
	says := func(t *testing.T, text string, wants ...string) {
		t.Helper()
		for _, want := range wants {
			if !strings.Contains(strings.ToLower(text), strings.ToLower(want)) {
				t.Errorf("%q does not say %q", text, want)
			}
		}
	}

	t.Run("what_it_gives", func(t *testing.T) {
		says(t, d, "the Power the player is pledged to, with their rank and merits", "journal files on this PC", "calls no outside service")
	})
	t.Run("when_not_pledged", func(t *testing.T) {
		says(t, d,
			"pledged is false when the last journal line about the pledge says the player left their Power",
			"no journal file the server read holds a line of the player that says anything of a pledge",
			"no_powerplay_line_since then says how far back it read",
			"the game does not write the pledge at every login, so the server holds a pledge until a line says the player left")
	})
	t.Run("the_six_lines", func(t *testing.T) {
		since := schemaTextAt(t, tool.OutputSchema, "no_powerplay_line_since")
		for _, line := range []string{"Powerplay,", "PowerplayJoin", "PowerplayLeave", "PowerplayDefect", "PowerplayMerits", "PowerplayRank"} {
			if !strings.Contains(d, line) {
				t.Errorf("the description does not name %s", line)
			}
			if !strings.Contains(since, line) {
				t.Errorf("the text of no_powerplay_line_since does not name %s: %q", line, since)
			}
		}
	})
	t.Run("the_game_s_own", func(t *testing.T) {
		says(t, d, "the rank and the merits are the game's own, as of the last line that gave each",
			"a rank of 0 is what the game writes before ranking starts for a newly pledged player, and the answer then has no next_rank_merits")
	})
	t.Run("rank_rule_in_numbers", func(t *testing.T) {
		var parts []string
		for rank := 2; rank <= 5; rank++ {
			m, ok := gamedata.PowerplayRankMerits(rank)
			if !ok {
				t.Fatalf("gamedata gives no merits for rank %d", rank)
			}
			parts = append(parts, fmt.Sprintf("%s for rank %d", withCommas(m), rank))
		}
		five, _ := gamedata.PowerplayRankMerits(5)
		six, _ := gamedata.PowerplayRankMerits(6)
		hundred, _ := gamedata.PowerplayRankMerits(100)
		if hundred-five != 95*(six-five) {
			t.Fatalf("gamedata's step above rank 5 is not even: %d", hundred-five)
		}
		says(t, d, strings.Join(parts, ", ")+", and "+withCommas(six-five)+" more for each rank above")
		says(t, d, "2,000 for rank 2, 5,000 for rank 3, 9,000 for rank 4, 15,000 for rank 5, and 8,000 more")
		says(t, d, "the community's rule, bundled with the server", "frontier has published none",
			"merits_to_next_rank is what the merits still lack, and 0 when the merits are there and the game has not written the new rank")
	})
	t.Run("cycle_rule", func(t *testing.T) {
		says(t, d, "turn over on thursdays at 07:00 utc, when frontier's weekly maintenance starts", "a rule bundled with the server",
			"frontier gives no minute")
		turn := time.Date(2026, time.December, 10, 7, 0, 0, 0, time.UTC)
		if turn.Weekday() != time.Thursday || !gamedata.PowerplayCycleStart(turn).Equal(turn) ||
			!gamedata.PowerplayCycleStart(turn.Add(-time.Second)).Equal(turn.Add(-gamedata.PowerplayCycleLength)) {
			t.Errorf("gamedata's cycle does not turn over on Thursdays at 07:00 UTC, as the description says")
		}
		says(t, d, "merits_this_cycle is the sum of the gains of the merits lines of the current pledge since the cycle's start",
			"or since cycle_merits_counted_from when the journals read do not reach back that far", "an estimate",
			"merits the game gives without writing a merits line are not in it", "frontier pays some during the maintenance",
			"no source says whether a line is written for them")
	})
	t.Run("not_shown", func(t *testing.T) {
		says(t, d, "the weekly assignments are not shown, because the journal does not hold them", "what a rank unlocks is not shown",
			"the powerplay state of the system the player is in is in current_system_politics")
	})
	t.Run("reasons", func(t *testing.T) {
		counted := schemaTextAt(t, tool.OutputSchema, "cycle_merits_counted_from_reason")
		for _, r := range commander.AllPledgeCountsFromReasons() {
			if !strings.Contains(counted, string(r)) {
				t.Errorf("the text of cycle_merits_counted_from_reason does not name %s: %q", r, counted)
			}
		}
		noLine := schemaTextAt(t, tool.OutputSchema, "no_powerplay_line_since_reason")
		for _, r := range []commander.PledgeCountsFromReason{commander.PledgeCountsFromOldestJournal, commander.PledgeCountsFromLookBackLimit} {
			if !strings.Contains(noLine, string(r)) {
				t.Errorf("the text of no_powerplay_line_since_reason does not name %s: %q", r, noLine)
			}
		}
	})
	t.Run("read_only_and_local", func(t *testing.T) {
		readOnlyAndLocal(t, tool)
	})
}

// withCommas writes n with a comma between each group of three digits, as
// the descriptions write a number of merits.
func withCommas(n int64) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// readOnlyAndLocal checks that tool is read-only, not open-world, and takes
// no argument.
func readOnlyAndLocal(t *testing.T, tool *mcp.Tool) {
	t.Helper()
	if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
		t.Errorf("annotations = %+v, want read-only", tool.Annotations)
	}
	if tool.Annotations == nil || tool.Annotations.OpenWorldHint == nil || *tool.Annotations.OpenWorldHint {
		t.Errorf("annotations = %+v, want open-world false: the tool calls no outside service", tool.Annotations)
	}
	b, err := json.Marshal(tool.InputSchema)
	if err != nil {
		t.Fatalf("marshal input schema: %v", err)
	}
	var schema struct {
		Type       string         `json:"type"`
		Properties map[string]any `json:"properties"`
	}
	if err := json.Unmarshal(b, &schema); err != nil {
		t.Fatalf("decode input schema: %v", err)
	}
	if schema.Type != "object" || len(schema.Properties) != 0 {
		t.Errorf("input schema = %s, want an object with no properties", b)
	}
}

// largestPowerplayStatus is a pledge with every figure given, each the
// largest, the Power's name long, with every warning given.
func largestPowerplayStatus(t *testing.T) {
	v := pledgeView()
	big := int64(1<<63 - 1)
	v.Pledge.Power = commander.Some(longText(60))
	v.Pledge.Rank = commander.Some(999999999)
	v.Pledge.Merits, v.Pledge.NextRankMerits, v.Pledge.MeritsToNextRank = commander.Some(big), commander.Some(big), commander.Some(big)
	v.Pledge.CycleMerits, v.Pledge.CycleMeritsReason = commander.Some(big), commander.PledgeCountsFromLookBackLimit
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	text, got := answerTo(t, &fakeTracker{pledge: v}, powerplayStatus, map[string]any{})
	for _, f := range pledgeFigures {
		if _, ok := got[f]; !ok {
			t.Fatalf("the answer has no %s: it is not the largest", f)
		}
	}
	fitsBudget(t, text)
}

// powerplayStatusFields are the property paths powerplay_status may answer
// with.
var powerplayStatusFields = append([]string{
	"pledged", "pledge_as_of", "no_powerplay_line_since", "no_powerplay_line_since_reason",
	"pledged_power", "rank", "rank_as_of", "merits", "merits_as_of", "pledged_since", "next_rank_merits", "merits_to_next_rank",
	"cycle_started", "cycle_ends", "merits_this_cycle", "cycle_merits_counted_from", "cycle_merits_counted_from_reason",
}, envelopeFields...)

// onlyListedPowerplayStatus fills a pledge view with a marker in every text it
// can hold, pledged and with no line, and checks that each answer holds only
// powerplay_status' fields, each marker only where its field goes.
func onlyListedPowerplayStatus(t *testing.T) {
	v := pledgeView()
	v.Pledge.Power = commander.Some("M-power")
	v.Pledge.CycleMeritsReason = "M-cyclereason"
	v.Pledge.NoLineReason = "M-nolinereason"
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	requireEveryStringMarked(t, reflect.ValueOf(v), "PledgeView")
	text, got := answerTo(t, &fakeTracker{pledge: v}, powerplayStatus, map[string]any{})
	onlyListed(t, text, got, powerplayStatusFields, map[string]string{
		"M-power": "pledged_power", "M-cyclereason": "cycle_merits_counted_from_reason",
	})
	if strings.Contains(text, "M-nolinereason") {
		t.Errorf("a pledged answer holds the reason no line was found")
	}

	// Not pledged, with no line: a Power held by the view is not shown.
	v.Pledge = commander.Pledge{
		Known: commander.KnownYes, CycleStart: cycleStart, CycleEnd: cycleEnd, Power: commander.Some("M-power"),
		NoLineSince: noLineSince, NoLineReason: "M-nolinereason", CycleMeritsReason: "M-cyclereason",
	}
	requireEveryStringMarked(t, reflect.ValueOf(v), "PledgeView")
	text, got = answerTo(t, &fakeTracker{pledge: v}, powerplayStatus, map[string]any{})
	onlyListed(t, text, got, powerplayStatusFields, map[string]string{"M-nolinereason": "no_powerplay_line_since_reason"})
	for _, hidden := range []string{"M-cyclereason", "M-power"} {
		if strings.Contains(text, hidden) {
			t.Errorf("an answer with no pledge holds %s", hidden)
		}
	}
}

// powerplayStatusDescriptionRules checks what powerplay_status' description
// must say. TestPowerplayStatusTexts holds each statement in full.
func powerplayStatusDescriptionRules(t *testing.T) {
	descriptionRules(t, &fakeTracker{pledge: pledgeView()}, powerplayStatus,
		"Reports the player's Powerplay pledge in Elite Dangerous",
		"the power the player is pledged to", "rank and merits", "the merits the next rank takes", "when the cycle ends", // what it answers
		"journal files on this pc", "changes nothing", "calls no outside service", // what it reads
		"pledged is false", "no_powerplay_line_since", "holds a pledge until a line says the player left", // when not pledged
		"a rank of 0", "the community's rule", "thursdays at 07:00 utc", "an estimate", // the rules
		"weekly assignments are not shown", "current_system_politics",
		"as_of is the time of the newest journal line",
	)
}
