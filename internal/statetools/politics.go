package statetools

import (
	"context"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// currentSystemPoliticsName is the tool's name.
const currentSystemPoliticsName = "current_system_politics"

// currentSystemPoliticsDescription is what the model reads to decide when and
// how to call the tool. What the tool does comes first. It then says which
// line the politics come from and when the game writes it, the three cases of
// a part, that every word is the game's own, what community tools take the
// control figures to mean, when the answers about the pledged Power are
// given, what influence and reputation are, and what is not shown, and ends
// with one example call.
const currentSystemPoliticsDescription = "Reports the politics of the star system the player is in, in Elite Dangerous: " +
	"its allegiance, government, security and controlling faction; its Powerplay state, the Powers there, and whether the controlling Power is the one the player is pledged to; " +
	"each faction with its influence, its state and the player's reputation with it; and the conflicts between factions. " +
	"It reads the game's own journal files on this PC, and changes nothing; it calls no outside service. " +
	"The politics are what the game wrote in its last line that placed the player in the system, which it writes at a jump, at a login and after a death, " +
	"so they do not change in the answer while the player stays; politics_as_of says when that line was written. " +
	"powerplay is left out, and not listed in not_known, when the game's line gives no Powerplay state: a system can have none. " +
	"It is left out and listed in not_known, with why, when it is not known or when the game's line holds it in a form this version of the server cannot read. " +
	"factions and conflicts follow the same three cases, as empty lists when left out. " +
	"Every word is the game's own, passed on unchanged: a Power, a faction, a state, a government, an allegiance, a happiness; " +
	"the Powerplay states seen are Unoccupied, Exploited, Fortified and Stronghold. " +
	politicsProgressSentences +
	"controlled_by_pledged_power and pledged_power_present are given only when the player is pledged; " +
	"what the game does to a pledged player in another Power's system is not shown. " +
	"influence is a fraction of 1, and reputation is a number community tools read on a scale from -100 to 100, within which every value seen lies. " +
	"Other systems, the stations' owners, the system's economy and its signals are not shown; find_systems searches other systems. " +
	envelopeSentences + "\n" +
	`Example: {}`

// politicsProgressSentences is what current_system_politics says of the
// control figures: that they are passed on as the game wrote them, what
// community tools take them to mean, said as their reading, and that Frontier
// documents none of them.
const politicsProgressSentences = "control_progress, reinforcement, undermining and conflict_progress are passed on as the game wrote them, " +
	"and Frontier documents none of them. " +
	"Community tools read them so: control_progress is a fraction of the control points of the system's state, " +
	"below 0 when the system is set to fall a state at the cycle's end and above 1 when set to rise, " +
	"and a value in the thousands is a negative number the game wrote wrongly; " +
	"reinforcement and undermining are the control points of the current cycle; " +
	"and a conflict progress is a fraction of what taking the system needs, above 1 once passed. "

// currentSystemPoliticsInput is the tool's arguments: none.
type currentSystemPoliticsInput struct{}

// currentSystemPoliticsOutput is the tool's answer. A part that is not known
// is left out and listed in not_known.
type currentSystemPoliticsOutput struct {
	System             string                 `json:"system,omitempty" jsonschema:"The star system the politics are of: the one the game's line placed the player in."`
	PoliticsAsOf       string                 `json:"politics_as_of,omitempty" jsonschema:"The time of the line the politics come from, in UTC, RFC 3339. The game writes such a line at a jump, at a login and after a death."`
	Allegiance         string                 `json:"allegiance,omitempty" jsonschema:"The system's allegiance, as the game wrote it. Absent when the line gives none, as for a system with no population."`
	Government         string                 `json:"government,omitempty" jsonschema:"The system's government, as the game wrote it. Absent when the line gives none."`
	Security           string                 `json:"security,omitempty" jsonschema:"The system's security, as the game wrote it. Absent when the line gives none."`
	ControllingFaction string                 `json:"controlling_faction,omitempty" jsonschema:"The faction that controls the system, as the game names it. Absent when the line gives none."`
	Powerplay          *systemPowerplayOutput `json:"powerplay,omitempty" jsonschema:"The system's Powerplay. Absent, and not listed in not_known, when the game's line gives no Powerplay state; absent and listed in not_known when it is not known or cannot be read."`
	Factions           []factionOutput        `json:"factions" jsonschema:"The system's factions, by influence, highest first. Empty when the line gives none; also listed in not_known when they are not known or cannot be read."`
	Conflicts          []conflictOutput       `json:"conflicts" jsonschema:"The conflicts between the system's factions, in the game's order. Empty when the line gives none; also listed in not_known when they are not known or cannot be read."`
	envelope
}

// systemPowerplayOutput is the system's Powerplay.
type systemPowerplayOutput struct {
	State                    string                `json:"state,omitempty" jsonschema:"The system's Powerplay state, the game's word, such as Unoccupied, Exploited, Fortified or Stronghold."`
	ControllingPower         string                `json:"controlling_power,omitempty" jsonschema:"The Power that controls the system, as the game names it. Absent when no Power controls it."`
	Powers                   []string              `json:"powers" jsonschema:"The Powers present in the system, as the game lists them."`
	ControlProgress          *float64              `json:"control_progress,omitempty" jsonschema:"The game's control progress of the system, as it wrote it. Community tools read it as a fraction of the control points of the system's state."`
	Reinforcement            *int64                `json:"reinforcement,omitempty" jsonschema:"The game's reinforcement of the system, as it wrote it. Community tools read it as the control points of the current cycle."`
	Undermining              *int64                `json:"undermining,omitempty" jsonschema:"The game's undermining of the system, as it wrote it. Community tools read it as the control points of the current cycle."`
	ConflictProgress         []powerProgressOutput `json:"conflict_progress" jsonschema:"Each Power's progress toward taking the system, as the game wrote it, in its order. Empty when it gives none."`
	PledgedPower             string                `json:"pledged_power,omitempty" jsonschema:"The Power the player is pledged to, as the game names it. Absent when the player is not pledged; absent and listed in not_known when they are pledged and no line read names the Power."`
	ControlledByPledgedPower *bool                 `json:"controlled_by_pledged_power,omitempty" jsonschema:"Whether controlling_power is the Power the player is pledged to; false in a system no Power controls. Given only when the player is pledged to a known Power."`
	PledgedPowerPresent      *bool                 `json:"pledged_power_present,omitempty" jsonschema:"Whether the Power the player is pledged to is one of powers. Given only when the player is pledged to a known Power."`
}

// powerProgressOutput is one Power's progress toward taking the system.
type powerProgressOutput struct {
	Power    string   `json:"power" jsonschema:"The Power, as the game names it."`
	Progress *float64 `json:"progress,omitempty" jsonschema:"Its progress, as the game wrote it. Community tools read it as a fraction of what taking the system needs, above 1 once passed."`
}

// factionOutput is one faction of the system.
type factionOutput struct {
	Name             string   `json:"name" jsonschema:"The faction, as the game names it."`
	Influence        *float64 `json:"influence,omitempty" jsonschema:"The faction's influence in the system, a fraction of 1."`
	State            string   `json:"state,omitempty" jsonschema:"The faction's state, the game's word."`
	Government       string   `json:"government,omitempty" jsonschema:"The faction's government, the game's word."`
	Allegiance       string   `json:"allegiance,omitempty" jsonschema:"The faction's allegiance, the game's word."`
	Happiness        string   `json:"happiness,omitempty" jsonschema:"The faction's happiness, the game's own text."`
	Reputation       *float64 `json:"reputation,omitempty" jsonschema:"The player's reputation with the faction, as the game wrote it: a number community tools read on a scale from -100 to 100, with no word."`
	ControlsSystem   bool     `json:"controls_system" jsonschema:"True for the faction that controls the system."`
	ActiveStates     []string `json:"active_states" jsonschema:"The faction's active states, the game's words."`
	PendingStates    []string `json:"pending_states" jsonschema:"The faction's pending states, the game's words."`
	RecoveringStates []string `json:"recovering_states" jsonschema:"The faction's recovering states, the game's words."`
}

// conflictOutput is one conflict between two factions of the system.
type conflictOutput struct {
	Type     string             `json:"type,omitempty" jsonschema:"The kind of conflict, the game's word, such as war, civilwar or election."`
	Status   string             `json:"status,omitempty" jsonschema:"The conflict's status, the game's word, such as active or pending."`
	Faction1 conflictSideOutput `json:"faction_1" jsonschema:"One side of the conflict."`
	Faction2 conflictSideOutput `json:"faction_2" jsonschema:"The other side of the conflict."`
}

// conflictSideOutput is one side of a conflict.
type conflictSideOutput struct {
	Name    string `json:"name" jsonschema:"The faction, as the game names it."`
	Stake   string `json:"stake,omitempty" jsonschema:"The asset at stake for the faction, as the game names it."`
	DaysWon *int   `json:"days_won,omitempty" jsonschema:"The days of the conflict the faction has won."`
}

// politicsHow is what makes the game write the politics of the system.
const politicsHow = "The game writes the politics of the system at each jump, at each login and after a death."

// The parts of current_system_politics that can be not known. Each is not
// known for the reason the place is not, and the three parts of a line also
// when the line holds them in a form the server cannot read.
var (
	politicsSystemPart = part{name: "system", how: politicsHow, arriving: "The game writes it about a minute into a login; ask again then."}
	powerplayPart      = part{name: "powerplay", how: politicsHow, arriving: "The game writes it about a minute into a login; ask again then."}
	factionsPart       = part{name: "factions", how: politicsHow, arriving: "The game writes them about a minute into a login; ask again then."}
	conflictsPart      = part{name: "conflicts", how: politicsHow, arriving: "The game writes them about a minute into a login; ask again then."}
)

// unreadablePartWhy is why a part the game's line holds in a form the server
// cannot read is not known.
const unreadablePartWhy = "The game's line holds it in a form this version of the server cannot read."

// pledgedPowerNotKnownWhy is why powerplay.pledged_power is not known.
const pledgedPowerNotKnownWhy = "The player is pledged, and no journal line of the pledge that the server read names the Power."

// currentSystemPoliticsDef returns the tool's Def. It takes no argument. The
// tool reads files on this PC only, so it is not open-world.
func currentSystemPoliticsDef() toolkit.Def {
	return toolkit.Def{
		Name:        currentSystemPoliticsName,
		Description: currentSystemPoliticsDescription,
		OpenWorld:   false,
	}
}

func addCurrentSystemPolitics(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, currentSystemPoliticsDef(), func(ctx context.Context, _ currentSystemPoliticsInput) (currentSystemPoliticsOutput, error) {
		v, err := ask(ctx, e, t.Politics, func(v commander.PoliticsView) commander.Meta { return v.Meta })
		if err != nil {
			return currentSystemPoliticsOutput{}, err
		}
		return politicsOut(v), nil
	})
}

// politicsOut maps a view to the answer, field by field. Only the fields
// named here reach the model. Every word and figure is the game's, and the
// order of the factions and what the pledge adds are commander's.
func politicsOut(v commander.PoliticsView) currentSystemPoliticsOutput {
	out := currentSystemPoliticsOutput{Factions: []factionOutput{}, Conflicts: []conflictOutput{}}
	p := v.Politics
	if p.Known != commander.KnownYes {
		var missing []notKnown
		for _, pt := range []part{politicsSystemPart, powerplayPart, factionsPart, conflictsPart} {
			missing = append(missing, pt.missing(p.Known))
		}
		out.envelope = newEnvelope(v.Meta, missing)
		return out
	}
	out.System, out.PoliticsAsOf = p.System, timestamp(p.At)
	out.Allegiance, out.Government = p.Allegiance.Value, p.Government.Value
	out.Security, out.ControllingFaction = p.Security.Value, p.ControllingFaction.Value

	var missing []notKnown
	unreadable := func(pt part, given commander.Part) bool {
		if given == commander.PartUnreadable {
			missing = append(missing, notKnown{Part: pt.name, Why: unreadablePartWhy, HowToGetIt: pt.how})
		}
		return given == commander.PartGiven
	}
	if unreadable(powerplayPart, p.PowerplayPart) {
		pp, gaps := powerplayOut(p)
		out.Powerplay = &pp
		missing = append(missing, gaps...)
	}
	if unreadable(factionsPart, p.FactionsPart) {
		for _, f := range p.Factions {
			out.Factions = append(out.Factions, factionOut(f))
		}
	}
	if unreadable(conflictsPart, p.ConflictsPart) {
		for _, c := range p.Conflicts {
			out.Conflicts = append(out.Conflicts, conflictOutput{
				Type: c.WarType.Value, Status: c.Status.Value,
				Faction1: conflictSideOut(c.Faction1), Faction2: conflictSideOut(c.Faction2),
			})
		}
	}
	out.envelope = newEnvelope(v.Meta, missing)
	return out
}

// powerplayOut maps the system's Powerplay part, with what the pledge adds,
// and lists the pledged Power when the player is pledged and it is not known.
func powerplayOut(p commander.SystemPolitics) (systemPowerplayOutput, []notKnown) {
	pp := p.Powerplay
	out := systemPowerplayOutput{
		State: pp.State.Value, ControllingPower: pp.ControllingPower.Value,
		Powers:           append([]string{}, pp.Powers...),
		ConflictProgress: make([]powerProgressOutput, 0, len(pp.ConflictProgress)),
	}
	if pp.ControlProgress.Given {
		out.ControlProgress = ptr(pp.ControlProgress.Value)
	}
	if pp.Reinforcement.Given {
		out.Reinforcement = ptr(pp.Reinforcement.Value)
	}
	if pp.Undermining.Given {
		out.Undermining = ptr(pp.Undermining.Value)
	}
	for _, c := range pp.ConflictProgress {
		row := powerProgressOutput{Power: c.Power}
		if c.Progress.Given {
			row.Progress = ptr(c.Progress.Value)
		}
		out.ConflictProgress = append(out.ConflictProgress, row)
	}
	if p.ControlledByPledgedPower.Given {
		out.ControlledByPledgedPower = ptr(p.ControlledByPledgedPower.Value)
	}
	if p.PledgedPowerPresent.Given {
		out.PledgedPowerPresent = ptr(p.PledgedPowerPresent.Value)
	}
	if !p.Pledged {
		return out, nil
	}
	if !p.PledgedPower.Given {
		return out, []notKnown{{Part: "powerplay.pledged_power", Why: pledgedPowerNotKnownWhy, HowToGetIt: pledgedPowerHow}}
	}
	out.PledgedPower = p.PledgedPower.Value
	return out, nil
}

// factionOut maps one faction.
func factionOut(f commander.SystemFaction) factionOutput {
	out := factionOutput{
		Name: f.Name, State: f.State.Value, Government: f.Government.Value, Allegiance: f.Allegiance.Value,
		Happiness: f.Happiness.Value, ControlsSystem: f.ControlsSystem,
		ActiveStates:     append([]string{}, f.ActiveStates...),
		PendingStates:    append([]string{}, f.PendingStates...),
		RecoveringStates: append([]string{}, f.RecoveringStates...),
	}
	if f.Influence.Given {
		out.Influence = ptr(f.Influence.Value)
	}
	if f.Reputation.Given {
		out.Reputation = ptr(f.Reputation.Value)
	}
	return out
}

// conflictSideOut maps one side of a conflict.
func conflictSideOut(s commander.ConflictSide) conflictSideOutput {
	out := conflictSideOutput{Name: s.Name, Stake: s.Stake.Value}
	if s.WonDays.Given {
		out.DaysWon = ptr(s.WonDays.Value)
	}
	return out
}
