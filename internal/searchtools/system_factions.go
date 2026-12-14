package searchtools

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// systemFactionsName is the tool's name.
const systemFactionsName = "system_factions"

// systemFactionsDescription is what the model reads to decide when and how
// to call the tool. What the tool lists comes first; it ends with two example
// calls, the second from the system the player is in. It says that the one
// time an answer gives is the whole record's, so that the model never reads
// it as the age of the faction data.
const systemFactionsDescription = "Lists every minor faction of one Elite Dangerous star system, the faction of most influence first: " +
	"each faction's name, its influence, its main state, its active, pending and recovering states, its government and allegiance, " +
	"and whether it controls the system. " +
	"No faction is left out and no list is cut short, as find_systems cuts a row's factions to keep a page small. " +
	"A system nobody lives in has no factions, and the answer then lists none. " +
	"The data comes from " + sourceName + " and is reported by players, so it can be hours or days old. " +
	"updated_at and age_hours are those of " + sourceName + "'s whole record of the system: " +
	sourceName + " gives one time for the record and none for its factions, so the answer cannot say how old the faction data itself is, " +
	"and an answer should say so. " +
	ageUnknownSentence +
	"system may be left out: the factions are then those of the system the player is in, read from the game's journal files on this PC, " +
	"and the answer says so in system_is_player_location, " +
	"with player_location_seen_at and player_location_age_seconds saying how old that position is. " +
	playerSystemSentSentence +
	"To find the systems a faction is in, is absent from or controls, use find_systems; " +
	"the player's own reputation with the factions of the system they are in is current_system_politics's.\n" +
	`Example: {"system": "Sol"}` + "\n" +
	`Example: {}`

// systemFactionsInput is the tool's arguments.
type systemFactionsInput struct {
	System string `json:"system,omitempty" jsonschema:"The star system whose factions to list, by its exact name, for example Sol. Left out, it is the system the player is in, where the game's journal last placed them, and that system's name is sent to Spansh."`
}

// systemFactionsOutput is the tool's answer. It has no page: nothing is cut.
type systemFactionsOutput struct {
	System string `json:"system" jsonschema:"The canonical name of the system whose factions are listed."`
	systemPlayerLocation
	ControllingFaction string             `json:"controlling_faction,omitempty" jsonschema:"Spansh's name for the minor faction that controls the system. Absent when Spansh gives none."`
	Factions           []systemFactionOut `json:"factions" jsonschema:"Every minor faction Spansh lists for the system, the one of most influence first, each with every state of its lists. Empty when Spansh lists none."`
	UpdatedAt          string             `json:"updated_at" jsonschema:"When Spansh's record of the system was last reported, in UTC (RFC 3339). It is one time for the whole record: Spansh gives none for the factions alone."`
	AgeHours           *int64             `json:"age_hours,omitempty" jsonschema:"Whole hours since updated_at. Absent when updated_at lies more than five minutes in the future: the age is then unknown."`
	Hint               string             `json:"hint,omitempty" jsonschema:"Advice on the answer: present only when Spansh lists no faction for the system."`
	DataSource         string             `json:"data_source" jsonschema:"Where the data comes from."`
}

// systemFactionOut is one minor faction of the system, whole.
type systemFactionOut struct {
	Name             string   `json:"name"`
	InfluencePercent float64  `json:"influence_percent" jsonschema:"The faction's influence in the system, in percent, to one decimal."`
	State            string   `json:"state" jsonschema:"Spansh's name for the faction's main state."`
	ActiveStates     []string `json:"active_states,omitempty" jsonschema:"Spansh's names for the faction's active states, every one. Absent when it has none."`
	PendingStates    []string `json:"pending_states,omitempty" jsonschema:"Spansh's names for the faction's pending states. Absent when the faction has none."`
	RecoveringStates []string `json:"recovering_states,omitempty" jsonschema:"Spansh's names for the faction's recovering states. Absent when the faction has none."`
	factionTraits
}

// factionTraits are what a faction entry says of a faction beside its
// influence and states: its government, its allegiance, and whether it
// controls its system. The entries of system_factions and the factions of a
// find_systems row embed it, so that the two say the same of a faction.
type factionTraits struct {
	Government     string            `json:"government,omitempty" jsonschema:"Spansh's name for the faction's government. Absent when Spansh gives none."`
	Allegiance     search.Allegiance `json:"allegiance,omitempty" jsonschema:"The faction's allegiance, as the allegiance argument of find_systems names it. Absent when Spansh gives none, or one this server does not know."`
	ControlsSystem bool              `json:"controls_system,omitempty" jsonschema:"True when this faction is the system's controlling faction. Absent when it is not."`
}

// factionTraitsOf maps what f says of itself beside its influence and states;
// controls is whether it controls its system, as search decides it.
func factionTraitsOf(f search.FactionPresence, controls bool) factionTraits {
	return factionTraits{Government: f.Government, Allegiance: f.Allegiance, ControlsSystem: controls}
}

// systemFactionsQueryFields maps the one field of a SystemFactions error, by
// its Go name, to the property that sets it, for error wording.
var systemFactionsQueryFields = map[string]string{"System": "system"}

// systemFactionsDef returns the tool's Def. It has no limit and no page.
func systemFactionsDef() toolkit.Def {
	return toolkit.Def{
		Name:        systemFactionsName,
		Description: systemFactionsDescription,
		OpenWorld:   true,
	}
}

func addSystemFactions(s *mcp.Server, svc Searcher, now func() time.Time, st starts) error {
	return toolkit.Add(s, systemFactionsDef(), func(ctx context.Context, in systemFactionsInput) (systemFactionsOutput, error) {
		name, from, err := st.resolve(ctx, in.System, systemArg)
		if err != nil {
			return systemFactionsOutput{}, err
		}
		f, err := svc.SystemFactions(ctx, name)
		if err != nil {
			return systemFactionsOutput{}, from.toolError(err, systemFactionsQueryFields)
		}
		at := now()
		out := systemFactionsOutputOf(f, at)
		out.systemPlayerLocation = from.system(at)
		return out, nil
	})
}

// systemFactionsOutputOf maps the factions of one system to the answer. now
// is the time the age is measured from. Every faction is shown, whole, in the
// domain's order; which one controls the system is the domain's to say.
func systemFactionsOutputOf(f search.SystemFactions, now time.Time) systemFactionsOutput {
	out := systemFactionsOutput{
		System:             f.System.Name,
		ControllingFaction: f.ControllingFaction,
		Factions:           make([]systemFactionOut, 0, len(f.Factions)), // never nil: nil encodes as null
		UpdatedAt:          timestamp(f.UpdatedAt),
		AgeHours:           ageHours(f.UpdatedAt, now),
		DataSource:         dataSource,
	}
	for _, fp := range f.Factions {
		out.Factions = append(out.Factions, systemFactionOut{
			Name:             fp.Name,
			InfluencePercent: round1(fp.Influence * 100),
			State:            fp.State,
			ActiveStates:     slices.Clone(fp.ActiveStates),
			PendingStates:    slices.Clone(fp.PendingStates),
			RecoveringStates: slices.Clone(fp.RecoveringStates),
			factionTraits:    factionTraitsOf(fp, f.ControlledBy(fp)),
		})
	}
	if len(out.Factions) == 0 {
		out.Hint = noFactionHint(out.System)
	}
	return out
}

// noFactionHint is the hint of a system for which the source lists no
// faction.
func noFactionHint(system string) string {
	return fmt.Sprintf("%s lists no minor faction for %s, as for a system nobody lives in.", sourceName, system)
}
