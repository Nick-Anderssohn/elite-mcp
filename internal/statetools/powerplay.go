package statetools

import (
	"context"
	"fmt"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// powerplayStatusName is the tool's name.
const powerplayStatusName = "powerplay_status"

// powerplayStatusDescription is what the model reads to decide when and how
// to call the tool. What the tool does comes first. It then says when pledged
// is false and how far back the server read, that the server holds a pledge
// until a line says the player left, whose the rank and the merits are, what
// a rank of 0 is, the rule of the merits of a rank, the rule of the weekly
// cycle and why the merits of a cycle are an estimate, what is not shown, and
// where the system's Powerplay state is, and ends with one example call.
var powerplayStatusDescription = "Reports the player's Powerplay pledge in Elite Dangerous: the Power the player is pledged to, with their rank and merits, " +
	"since when they are pledged, the merits the next rank takes, the merits earned in the current weekly cycle and when the cycle ends. " +
	"It reads the game's own journal files on this PC, and changes nothing; it calls no outside service. " +
	"pledged is false when the last journal line about the pledge says the player left their Power, " +
	"or when no journal file the server read holds a line of the player that says anything of a pledge (" + powerplayLinesListed + "); " +
	"no_powerplay_line_since then says how far back it read. " +
	"The game does not write the pledge at every login, so the server holds a pledge until a line says the player left. " +
	"The rank and the merits are the game's own, as of the last line that gave each, which rank_as_of and merits_as_of give. " +
	"A rank of 0 is what the game writes before ranking starts for a newly pledged player, and the answer then has no next_rank_merits. " +
	powerplayRankRuleSentence +
	powerplayCycleSentence +
	"The weekly assignments are not shown, because the journal does not hold them, and what a rank unlocks is not shown. " +
	"The Powerplay state of the system the player is in is in current_system_politics. " +
	envelopeSentences + "\n" +
	`Example: {}`

// powerplayLinesListed names the six journal lines that say anything of a
// pledge, as the description and the schema text of no_powerplay_line_since
// list them.
const powerplayLinesListed = "Powerplay, PowerplayJoin, PowerplayLeave, PowerplayDefect, PowerplayMerits or PowerplayRank"

// powerplayRankRuleSentence is what powerplay_status says of the merits of a
// rank: gamedata.PowerplayRankMerits in numbers, read from the rule itself,
// whose rule it is, and what merits_to_next_rank is.
var powerplayRankRuleSentence = func() string {
	m := func(rank int) int64 {
		v, _ := gamedata.PowerplayRankMerits(rank)
		return v
	}
	return fmt.Sprintf("next_rank_merits is the total merits the next rank takes, by the community's rule, bundled with the server: "+
		"%s for rank 2, %s for rank 3, %s for rank 4, %s for rank 5, and %s more for each rank above; Frontier has published none. ",
		thousands(m(2)), thousands(m(3)), thousands(m(4)), thousands(m(5)), thousands(m(6)-m(5))) +
		"merits_to_next_rank is what the merits still lack, and 0 when the merits are there and the game has not written the new rank. "
}()

// powerplayCycleSentence is what powerplay_status says of the weekly cycle:
// the rule of gamedata.PowerplayCycleStart, whose rule it is, what
// merits_this_cycle sums, and why it is an estimate.
const powerplayCycleSentence = "The server takes the weekly cycle to turn over on Thursdays at 07:00 UTC, when Frontier's weekly maintenance starts, " +
	"a rule bundled with the server; Frontier gives no minute. " +
	"merits_this_cycle is the sum of the gains of the merits lines of the current pledge since the cycle's start, " +
	"or since cycle_merits_counted_from when the journals read do not reach back that far, and it is an estimate: " +
	"merits the game gives without writing a merits line are not in it, and Frontier pays some during the maintenance, " +
	"where no source says whether a line is written for them. "

// thousands writes n, a number not below zero, with a comma between each
// group of three digits.
func thousands(n int64) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// powerplayStatusInput is the tool's arguments: none.
type powerplayStatusInput struct{}

// powerplayStatusOutput is the tool's answer. Each property is left out when
// it has no value; a part that is not known is also listed in not_known.
type powerplayStatusOutput struct {
	Pledged                      *bool  `json:"pledged,omitempty" jsonschema:"Whether the player is pledged to a Power. Absent and listed in not_known when not known."`
	PledgeAsOf                   string `json:"pledge_as_of,omitempty" jsonschema:"The time of the last journal line that said whether the player is pledged, in UTC, RFC 3339. The game writes such a line when the player joins or leaves a Power, gains merits or changes rank, and, for a pledged player, at some logins. Absent when no line did."`
	NoPowerplayLineSince         string `json:"no_powerplay_line_since,omitempty" jsonschema:"Present only when pledged is false because no journal file the server read holds a line of the player that says anything of a pledge (Powerplay, PowerplayJoin, PowerplayLeave, PowerplayDefect, PowerplayMerits or PowerplayRank): the start of the oldest journal file read, in UTC, RFC 3339."`
	NoPowerplayLineSinceReason   string `json:"no_powerplay_line_since_reason,omitempty" jsonschema:"Why the server read no further back than no_powerplay_line_since: oldest_journal, the oldest journal file on this PC, or look_back_limit, older files not being read. Present with no_powerplay_line_since."`
	PledgedPower                 string `json:"pledged_power,omitempty" jsonschema:"The Power the player is pledged to, as the game names it."`
	Rank                         *int   `json:"rank,omitempty" jsonschema:"The player's Powerplay rank with the Power, as the game wrote it. 0 before ranking starts for a newly pledged player."`
	RankAsOf                     string `json:"rank_as_of,omitempty" jsonschema:"The time of the line that gave rank, in UTC, RFC 3339. The game writes the rank when it changes, and in its Powerplay line at some logins."`
	Merits                       *int64 `json:"merits,omitempty" jsonschema:"The player's total merits with the Power, as the game wrote it."`
	MeritsAsOf                   string `json:"merits_as_of,omitempty" jsonschema:"The time of the line that gave merits, in UTC, RFC 3339. The game writes the total each time the player gains merits, and in its Powerplay line at some logins."`
	PledgedSince                 string `json:"pledged_since,omitempty" jsonschema:"When the player pledged to the Power, in UTC, RFC 3339."`
	NextRankMerits               *int64 `json:"next_rank_merits,omitempty" jsonschema:"The total merits the next rank takes, by the community's rule bundled with the server. Absent at rank 0."`
	MeritsToNextRank             *int64 `json:"merits_to_next_rank,omitempty" jsonschema:"next_rank_merits less merits, never below 0."`
	CycleStarted                 string `json:"cycle_started,omitempty" jsonschema:"When the current weekly Powerplay cycle started, by the server's rule: the last Thursday 07:00 UTC at or before the call, in UTC, RFC 3339."`
	CycleEnds                    string `json:"cycle_ends,omitempty" jsonschema:"When the current weekly cycle ends, seven days after cycle_started, in UTC, RFC 3339."`
	MeritsThisCycle              *int64 `json:"merits_this_cycle,omitempty" jsonschema:"An estimate of the merits earned in the current cycle: the gains of the merits lines of the current pledge since cycle_merits_counted_from. Present only when pledged."`
	CycleMeritsCountedFrom       string `json:"cycle_merits_counted_from,omitempty" jsonschema:"The time merits_this_cycle counts from, in UTC, RFC 3339: the cycle's start, or the start of the oldest journal file read when the journals read do not reach back that far."`
	CycleMeritsCountedFromReason string `json:"cycle_merits_counted_from_reason,omitempty" jsonschema:"Why merits_this_cycle counts from cycle_merits_counted_from: cycle_start; oldest_journal, the oldest journal file on this PC; or look_back_limit, older files not being read."`
	envelope
}

// pledgePart is the pledge when it is not known, which is when no commander
// is.
var pledgePart = part{
	name:     "pledged",
	how:      "The game writes the commander at each login.",
	arriving: "The game writes it as the login loads; ask again in a moment.",
}

// What makes the game write each figure of a pledge that no line read gave,
// and the why they share. pledgedPowerHow is also current_system_politics'.
const (
	pledgeFigureWhy    = "The player is pledged, and no journal line of the current pledge that the server read gives it."
	pledgedPowerHow    = "The game names the Power in each line of merits or rank, and in its Powerplay line at some logins."
	pledgeRankHow      = "The game writes the rank when it changes, and in its Powerplay line at some logins."
	pledgeMeritsHow    = "The game writes the total merits each time the player gains merits, and in its Powerplay line at some logins."
	pledgedSinceHow    = "The game writes when the player pledged when they join a Power, and in its Powerplay line at some logins."
	rankZeroWhy        = "The game writes rank 0 before ranking starts for a newly pledged player, and the rule of merits starts at rank 1."
	rankZeroHow        = "The game writes the new rank when ranking starts."
	rankBeyondRuleWhy  = "The server's rule of merits gives no figure for a rank this high."
	nextRankMeritsPart = "next_rank_merits"
)

// powerplayStatusDef returns the tool's Def. It takes no argument. The tool
// reads files on this PC only, so it is not open-world.
func powerplayStatusDef() toolkit.Def {
	return toolkit.Def{
		Name:        powerplayStatusName,
		Description: powerplayStatusDescription,
		OpenWorld:   false,
	}
}

func addPowerplayStatus(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, powerplayStatusDef(), func(ctx context.Context, _ powerplayStatusInput) (powerplayStatusOutput, error) {
		v, err := ask(ctx, e, t.Pledge, func(v commander.PledgeView) commander.Meta { return v.Meta })
		if err != nil {
			return powerplayStatusOutput{}, err
		}
		return pledgeOut(v), nil
	})
}

// pledgeOut maps a view to the answer, field by field. Only the fields named
// here reach the model. Every figure is commander's, and every rule
// gamedata's.
func pledgeOut(v commander.PledgeView) powerplayStatusOutput {
	var out powerplayStatusOutput
	p := v.Pledge
	if !p.CycleStart.IsZero() {
		out.CycleStarted, out.CycleEnds = timestamp(p.CycleStart), timestamp(p.CycleEnd)
	}
	if p.Known != commander.KnownYes {
		out.envelope = newEnvelope(v.Meta, []notKnown{pledgePart.missing(p.Known)})
		return out
	}
	out.Pledged = ptr(p.Pledged)
	if p.LineSaid {
		out.PledgeAsOf = timestamp(p.At)
	} else {
		if !p.NoLineSince.IsZero() {
			out.NoPowerplayLineSince = timestamp(p.NoLineSince)
		}
		out.NoPowerplayLineSinceReason = string(p.NoLineReason)
	}
	if !p.Pledged {
		out.envelope = newEnvelope(v.Meta, nil)
		return out
	}
	var missing []notKnown
	gap := func(name, how string) {
		missing = append(missing, notKnown{Part: name, Why: pledgeFigureWhy, HowToGetIt: how})
	}
	if p.Power.Given {
		out.PledgedPower = p.Power.Value
	} else {
		gap("pledged_power", pledgedPowerHow)
	}
	if p.Rank.Given {
		out.Rank, out.RankAsOf = ptr(p.Rank.Value), timestamp(p.RankAt)
	} else {
		gap("rank", pledgeRankHow)
	}
	if p.Merits.Given {
		out.Merits, out.MeritsAsOf = ptr(p.Merits.Value), timestamp(p.MeritsAt)
	} else {
		gap("merits", pledgeMeritsHow)
	}
	if p.Since.Given {
		out.PledgedSince = timestamp(p.Since.Value)
	} else {
		gap("pledged_since", pledgedSinceHow)
	}
	out.NextRankMerits, out.MeritsToNextRank = optPtr(p.NextRankMerits), optPtr(p.MeritsToNextRank)
	if gap, ok := nextRankMeritsMissing(p.NextRankGap); ok {
		missing = append(missing, gap)
	}
	if p.CycleMerits.Given {
		out.MeritsThisCycle = ptr(p.CycleMerits.Value)
		if !p.CycleMeritsFrom.IsZero() {
			out.CycleMeritsCountedFrom = timestamp(p.CycleMeritsFrom)
		}
		out.CycleMeritsCountedFromReason = string(p.CycleMeritsReason)
	}
	out.envelope = newEnvelope(v.Meta, missing)
	return out
}

// nextRankMeritsMissing words next_rank_merits for a rank that is given and
// has no figure of the rank above, by the reason commander gives for it:
// before ranking starts, or above the highest rank the rule holds. It decides
// nothing from the rank itself; ok is false when there is nothing to word.
func nextRankMeritsMissing(gap commander.NextRankGap) (entry notKnown, ok bool) {
	switch gap {
	case commander.RankingNotStarted:
		return notKnown{Part: nextRankMeritsPart, Why: rankZeroWhy, HowToGetIt: rankZeroHow}, true
	case commander.RankBeyondRule:
		return notKnown{Part: nextRankMeritsPart, Why: rankBeyondRuleWhy}, true
	}
	return notKnown{}, false
}
