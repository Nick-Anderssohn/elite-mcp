package statetools

import (
	"context"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// commanderRanksName is the tool's name.
const commanderRanksName = "commander_ranks"

// commanderRanksDescription is what the model reads to decide when and how
// to call the tool. What the tool does comes first. It says how old the
// ranks and the progress are, what cannot be known between two logins, which
// ladders are on foot, which form the Empire's names take, what the
// reputation is and the words of its standing, where the reputation with a
// faction and the Powerplay pledge are, and ends with one example call.
const commanderRanksDescription = "Reports the player's pilot ranks in Elite Dangerous: for each of the eight ladders, " +
	"combat, trade, exploration, mercenary, exobiologist, cqc, federation and empire, the rank's number and name, " +
	"how far the player is toward the next rank in percent, and the next rank's name; and the player's reputation with the four superpowers. " +
	"It reads the game's own journal files on this PC, and the names from a table bundled with the server; it changes nothing and calls no outside service. " +
	"The ranks and the progress toward the next are those of the last login, with every promotion since applied: " +
	"a promotion sets its ladder's progress_percent to 0, with the promotion's time in progress_as_of. " +
	"Progress made since the last login, short of a promotion, is not known until the next login, because the game writes no line for it. " +
	"mercenary and exobiologist are the on-foot ladders; federation and empire are the navies of the superpowers. " +
	"The Empire's ranks are named in their male form, where the game shows a female commander another name for some of them, such as Baroness for Baron. " +
	"At the top of a ladder at_top is true and there is no next_name. " +
	"reputation gives the player's reputation with the federation, the empire, the alliance and the independents, " +
	"each a number on a scale from -100 to 100 as the game wrote it at the last login, with standing, its word. " +
	reputationBandsSentence +
	"The reputation with a faction is in current_system_politics, for the factions of the system the player is in, " +
	"and the Powerplay pledge is in powerplay_status. " +
	envelopeSentences + "\n" +
	`Example: {}`

// reputationBandsSentence is what commander_ranks says of the words of a
// reputation with a superpower: the six words of gamedata.ReputationBand with
// their thresholds, whose rule they are, and which word a number on a
// threshold is given. A test holds each threshold to gamedata's rule.
const reputationBandsSentence = "The words are hostile below -90, unfriendly from -90, neutral from -35, cordial from 4, friendly from 35 and allied from 90, " +
	"from Frontier's journal manual, which gives each threshold to two words; a number on a threshold is given the higher word. "

// commanderRanksInput is the tool's arguments: none.
type commanderRanksInput struct{}

// commanderRanksOutput is the tool's answer. A part that is not known is
// left out and listed in not_known.
type commanderRanksOutput struct {
	RanksAsOf string       `json:"ranks_as_of,omitempty" jsonschema:"When the game last wrote the ranks, at a login, in UTC, RFC 3339."`
	Ranks     []rankOutput `json:"ranks" jsonschema:"One row for each of the eight ladders, in the order combat, trade, exploration, mercenary, exobiologist, cqc, federation, empire. Empty when the ranks are not known."`
	// The reputation with the superpowers.
	ReputationAsOf string             `json:"reputation_as_of,omitempty" jsonschema:"When the game last wrote the reputation with the superpowers, which it does at each login, in UTC, RFC 3339."`
	Reputation     []reputationOutput `json:"reputation" jsonschema:"One row for each superpower, in the order federation, empire, alliance, independent. Empty when the reputation is not known."`
	envelope
}

// reputationOutput is the player's reputation with one superpower.
type reputationOutput struct {
	Superpower string   `json:"superpower" jsonschema:"The superpower: federation, empire, alliance or independent."`
	Value      *float64 `json:"value,omitempty" jsonschema:"The reputation, as the game wrote it, on a scale from -100 to 100. Absent when the game's last list did not give it."`
	Standing   string   `json:"standing,omitempty" jsonschema:"The word for value: hostile, unfriendly, neutral, cordial, friendly or allied, by the thresholds of Frontier's journal manual, a number on a threshold given the higher word. Absent with value."`
}

// rankOutput is the player's rank on one ladder.
type rankOutput struct {
	Ladder          string `json:"ladder" jsonschema:"The ladder: combat, trade, exploration, mercenary, exobiologist, cqc, federation or empire."`
	Rank            *int   `json:"rank,omitempty" jsonschema:"The rank's number, as the game writes it, from 0."`
	Name            string `json:"name,omitempty" jsonschema:"The rank's English name, such as Competent. Absent when the server's table does not know the number."`
	ProgressPercent *int   `json:"progress_percent,omitempty" jsonschema:"How far the player is toward the next rank, 0 to 100, as the game wrote it at the last login, or 0 after a promotion since."`
	ProgressAsOf    string `json:"progress_as_of,omitempty" jsonschema:"When progress_percent was set: the last login, or the promotion since, in UTC, RFC 3339."`
	NextName        string `json:"next_name,omitempty" jsonschema:"The English name of the next rank. Absent at the top of the ladder."`
	AtTop           *bool  `json:"at_top,omitempty" jsonschema:"True when the rank is the highest of its ladder. Absent when the rank is not known."`
}

// ranksPart is the ranks when they are not known.
var ranksPart = part{
	name:     "ranks",
	how:      "The game writes the player's ranks at each login.",
	arriving: "The game writes them as the login loads; ask again in a moment.",
}

// rankProgressPart is the progress toward the next ranks when it is not
// known.
var rankProgressPart = part{
	name:     "ranks.progress_percent",
	how:      "The game writes the progress toward each next rank at each login.",
	arriving: "The game writes it as the login loads; ask again in a moment.",
}

// reputationPart is the reputation with the superpowers when it is not
// known.
var reputationPart = part{
	name:     "reputation",
	how:      "The game writes the player's reputation with the superpowers at each login.",
	arriving: "The game writes it as the login loads; ask again in a moment.",
}

// The words of a ladder or a superpower a list left out, which no Known
// reason covers.
const (
	rankLeftOutWhy       = "The game's last list of ranks did not give it for every ladder; the rows without a rank are those ladders."
	progressLeftOutWhy   = "The game's last list of progress did not give it for every ladder; the rows without a progress_percent are those ladders."
	rankListedAgainHint  = "The game writes them again at the next login."
	reputationLeftOutWhy = "The game's last list of reputation did not give it for every superpower; the rows without a value are those superpowers."
)

// commanderRanksDef returns the tool's Def. It takes no argument. The tool
// reads files on this PC only, so it is not open-world.
func commanderRanksDef() toolkit.Def {
	return toolkit.Def{
		Name:        commanderRanksName,
		Description: commanderRanksDescription,
		OpenWorld:   false,
	}
}

func addCommanderRanks(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, commanderRanksDef(), func(ctx context.Context, _ commanderRanksInput) (commanderRanksOutput, error) {
		v, err := ask(ctx, e, t.Ranks, func(v commander.RanksView) commander.Meta { return v.Meta })
		if err != nil {
			return commanderRanksOutput{}, err
		}
		return ranksOut(v), nil
	})
}

// ranksOut maps a view to the answer, field by field. Only the fields named
// here reach the model. Every name is commander's, from the table, and every
// word of standing commander's, from gamedata's rule.
func ranksOut(v commander.RanksView) commanderRanksOutput {
	out := commanderRanksOutput{Ranks: []rankOutput{}, Reputation: []reputationOutput{}}
	missing := ladderRows(v.Ranks, &out)
	missing = append(missing, reputationRows(v.Reputation, &out)...)
	out.envelope = newEnvelope(v.Meta, missing)
	return out
}

// reputationRows maps the reputation with the superpowers into out, and
// returns the parts of it that are not known.
func reputationRows(r commander.Reputation, out *commanderRanksOutput) []notKnown {
	if r.Known != commander.KnownYes {
		return []notKnown{reputationPart.missing(r.Known)}
	}
	out.ReputationAsOf = timestamp(r.ListedAt)
	leftOut := false
	for _, sr := range r.Superpowers {
		row := reputationOutput{Superpower: string(sr.Superpower), Standing: sr.Band.Value}
		if sr.Value.Given {
			row.Value = ptr(sr.Value.Value)
		} else {
			leftOut = true
		}
		out.Reputation = append(out.Reputation, row)
	}
	if leftOut {
		return []notKnown{{Part: "reputation.value", Why: reputationLeftOutWhy, HowToGetIt: rankListedAgainHint}}
	}
	return nil
}

// ladderRows maps the ranks into out, and returns the parts of them that are
// not known.
func ladderRows(r commander.Ranks, out *commanderRanksOutput) []notKnown {
	if r.Known != commander.KnownYes {
		return []notKnown{ranksPart.missing(r.Known)}
	}
	var missing []notKnown
	out.RanksAsOf = timestamp(r.ListedAt)
	rankLeftOut, progressLeftOut := false, false
	for _, lr := range r.Ladders {
		row := rankOutput{Ladder: string(lr.Ladder)}
		if lr.Rank.Given {
			row.Rank = ptr(lr.Rank.Value)
			row.Name = lr.Name.Value
			row.NextName = lr.NextName.Value
			row.AtTop = ptr(lr.AtTop)
		} else {
			rankLeftOut = true
		}
		if lr.Progress.Given {
			row.ProgressPercent = ptr(lr.Progress.Value)
			row.ProgressAsOf = timestamp(lr.ProgressAt)
		} else {
			progressLeftOut = true
		}
		out.Ranks = append(out.Ranks, row)
	}
	if rankLeftOut {
		missing = append(missing, notKnown{Part: "ranks.rank", Why: rankLeftOutWhy, HowToGetIt: rankListedAgainHint})
	}
	switch {
	case r.ProgressKnown != commander.KnownYes:
		missing = append(missing, rankProgressPart.missing(r.ProgressKnown))
	case progressLeftOut:
		missing = append(missing, notKnown{Part: rankProgressPart.name, Why: progressLeftOutWhy, HowToGetIt: rankListedAgainHint})
	}
	return missing
}
