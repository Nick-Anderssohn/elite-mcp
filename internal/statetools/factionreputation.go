package statetools

import (
	"context"
	"strconv"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// factionReputationName is the tool's name.
const factionReputationName = "faction_reputation"

// factionReputationDescription is what the model reads to decide when and how
// to call the tool. What the tool reports comes first, for the factions named
// and for none; what it reads and from when; which line gives a figure, how
// old one is, what writes it again and which one counts; that a faction not
// seen is not one at 0; what the number is, with no word for it; the names,
// the page and the bounds; which tools have the rest; and one example call.
// The look-back and every bound are read from their constants.
var factionReputationDescription = "Reports the player's reputation with minor factions in Elite Dangerous, also with those of systems the player is not in: " +
	"the last figure the game wrote for each faction, with the star system and the time it was written. " +
	"With factions it answers for the factions named, one at 0 included; " +
	"without, it lists every faction whose last figure is not 0, highest first, a page at a time. " +
	"It reads the game's journal files on this PC, every one inside its look-back of " + strconv.Itoa(lookBackDays) + " days, and changes nothing; it calls no outside service. " +
	"The game writes the figure for each faction of a system in the line that places the player there, at a jump, at a login and after a death: " +
	"a figure is as old as seen_at says, and what changed it since is not in it. " +
	"Jumping to a system the faction is in, or logging in there, writes it again. " +
	"The newest figure counts, whichever system it was written in. " +
	"not_seen lists each faction named that no journal file read gives a figure for, a misspelt name among them: " +
	"the reputation with it is not known, which is not a reputation of 0. " +
	"counts_from says from when the files read count. " +
	"reputation is the number the game wrote, which community tools read on a scale from -100 to 100; the server gives no word for it. " +
	"factions takes up to " + strconv.Itoa(commander.MaxNamedFactions) + " names, matched ignoring case and extra spaces. " +
	"faction_records is one page of the factions, limit at a time, at most " + strconv.Itoa(commander.MaxFactionReputationRows) + "; " +
	"total, page and next_page page through them, and at_zero counts the factions left out because their last figure is 0. " +
	"The reputation with the superpowers is in commander_ranks, " +
	"and the factions of the system the player is in, with their influence and states, are in current_system_politics. " +
	envelopeSentences + "\n" +
	`Example: {"factions": ["Mother Gaia"]}`

// The refusals of a name of factions. Neither holds a name typed.
var (
	blankFactionNameRefused = "A name of factions is empty or only spaces. " +
		"Give each faction by its name, such as Mother Gaia, or leave factions out for every faction whose last figure is not 0."
	longFactionNameRefused = "A name of factions has more than " + strconv.Itoa(maxNameRunes) + " characters, the most a name may have. " +
		"Give each faction by its name, such as Mother Gaia."
)

// factionReputationInput is the tool's arguments.
type factionReputationInput struct {
	Factions []string `json:"factions,omitempty" jsonschema:"Only these minor factions, each by its name, such as Mother Gaia, one whose last figure is 0 included. Matched ignoring case and extra spaces. Every faction whose last figure is not 0 when absent."`
	Limit    int      `json:"limit,omitempty" jsonschema:"Most factions on one page."`
	Page     int      `json:"page,omitempty" jsonschema:"Which page of factions, from 0. Keep limit the same from page to page: a page starts at page times limit, so a later page asked with another limit skips or repeats rows."`
}

// factionReputationOutput is the tool's answer. When the record is not known,
// faction_records is empty and listed in not_known, and nothing else of the
// tool's own is given.
type factionReputationOutput struct {
	CountsFrom       string                `json:"counts_from,omitempty" jsonschema:"The time the record counts from, in UTC, RFC 3339: the start of the oldest journal file read. Absent when that file's first line gave no time, or the record is not known."`
	CountsFromReason string                `json:"counts_from_reason,omitempty" jsonschema:"Which file that is: oldest_journal, the oldest journal file on this PC, or look_back_limit, the oldest inside the look-back, older files not being read. Absent when the record is not known."`
	FactionRecords   []factionRecordOutput `json:"faction_records" jsonschema:"One page of the factions, by reputation, highest first, then by name; those below 0 come last. Empty when there is none on the page, or when the record is not known, which not_known then says."`
	Total            *int                  `json:"total,omitempty" jsonschema:"How many factions there are on every page: with factions, those the names match; without, those whose last figure is not 0. Absent when the record is not known."`
	Page             *int                  `json:"page,omitempty" jsonschema:"This page, from 0. Absent when the record is not known."`
	NextPage         *int                  `json:"next_page,omitempty" jsonschema:"The page to ask for next. Absent when there are no more factions."`
	AtZero           *int                  `json:"at_zero,omitempty" jsonschema:"How many factions have a last figure of 0 and are left out of the list, 0 included. Given only when no faction was named."`
	NotSeen          *[]string             `json:"not_seen,omitempty" jsonschema:"Given when factions names any: each name, as typed, its outer spaces trimmed, that no journal file read gives a figure for, a misspelt name among them. The reputation with it is not known, which is not a reputation of 0. Empty when every name was found."`
	envelope
}

// factionRecordOutput is the last figure of one faction.
type factionRecordOutput struct {
	Faction    string  `json:"faction" jsonschema:"The minor faction, as the game names it."`
	Reputation float64 `json:"reputation" jsonschema:"The player's reputation with the faction, as the game last wrote it: a number community tools read on a scale from -100 to 100, with no word."`
	System     string  `json:"system" jsonschema:"The star system of the line that gave the figure. The reputation is with the faction, in every system it is in."`
	SeenAt     string  `json:"seen_at" jsonschema:"The time of that line, in UTC, RFC 3339. The game writes such a line at a jump, at a login and after a death, for the factions of the system the player is then in."`
}

// factionRecordsPart is the record when it is not known.
var factionRecordsPart = part{
	name:     "faction_records",
	how:      "The game writes the reputation with each faction of a system when it places the player there, at a jump, at a login and after a death.",
	arriving: "The game writes it about a minute into a login; ask again then.",
}

// factionReputationDef returns the tool's Def. The most names of factions and
// the page's limits and default come from commander. The tool reads files on
// this PC only, so it is not open-world.
func factionReputationDef() toolkit.Def {
	minLimit, maxLimit, minPage := 1.0, float64(commander.MaxFactionReputationRows), 0.0
	maxNames := commander.MaxNamedFactions
	return toolkit.Def{
		Name:        factionReputationName,
		Description: factionReputationDescription,
		OpenWorld:   false,
		Props: map[string]toolkit.Prop{
			"factions": {MaxItems: &maxNames},
			"limit":    {Min: &minLimit, Max: &maxLimit, Default: commander.DefaultFactionReputationRows},
			"page":     {Min: &minPage, Default: 0},
		},
	}
}

func addFactionReputation(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, factionReputationDef(), func(ctx context.Context, in factionReputationInput) (factionReputationOutput, error) {
		if err := refuseNames(in.Factions, blankFactionNameRefused, longFactionNameRefused); err != nil {
			return factionReputationOutput{}, err
		}
		q := commander.FactionReputationQuery{Factions: in.Factions}
		question := func(ctx context.Context) (commander.FactionReputationView, error) { return t.FactionReputation(ctx, q) }
		v, err := ask(ctx, e, question, func(v commander.FactionReputationView) commander.Meta { return v.Meta })
		if err != nil {
			return factionReputationOutput{}, err
		}
		return factionReputationOut(v, in.Limit, in.Page), nil
	})
}

// factionReputationOut maps a view to the answer, field by field, with the
// page of factions the arguments ask for. Which factions are kept, their
// order, every figure and every count are commander's: this pages and maps,
// and gives no word for a figure. The view gives the names not seen exactly
// when factions were named, and then no count of those at 0 is shown.
func factionReputationOut(v commander.FactionReputationView, limit, page int) factionReputationOutput {
	out := factionReputationOutput{FactionRecords: []factionRecordOutput{}}
	f := v.Factions
	if f.Known != commander.KnownYes {
		out.envelope = newEnvelope(v.Meta, []notKnown{factionRecordsPart.missing(f.Known)})
		return out
	}
	if !f.CountsFrom.IsZero() {
		out.CountsFrom = timestamp(f.CountsFrom)
	}
	out.CountsFromReason = string(f.CountsFromReason)
	out.Total, out.Page = ptr(len(f.Records)), ptr(page)
	if limit <= 0 {
		limit = commander.DefaultFactionReputationRows
	}
	shown, next := pageOf(f.Records, limit, page)
	out.NextPage = next
	for _, r := range shown {
		out.FactionRecords = append(out.FactionRecords, factionRecordOutput{
			Faction: r.Faction, Reputation: r.Reputation, System: r.System, SeenAt: timestamp(r.SeenAt),
		})
	}
	out.NotSeen = listGiven(f.NotSeen)
	if out.NotSeen == nil {
		out.AtZero = ptr(f.AtZero)
	}
	out.envelope = newEnvelope(v.Meta, nil)
	return out
}
