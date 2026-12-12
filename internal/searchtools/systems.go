package searchtools

import (
	"context"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// findSystemsName is the tool's name.
const findSystemsName = "find_systems"

// findSystemsDescription is what the model reads to decide when and how to
// call the tool. Key words come first; it ends with two example calls. The
// limits it states come from package search.
var findSystemsDescription = "Finds Elite Dangerous star systems near a reference system, nearest first: " +
	"systems where a minor faction is in a given state such as Boom or Civil War, systems of a given allegiance and security level, " +
	"systems a given Power controls, systems in a given Powerplay state, and systems with at least a given population. " +
	"Several values in one list mean any of them; different properties must all hold. " +
	securityAfterTheUpdate +
	"A faction state is matched against each faction's main state, and a system matches when some faction in it is in any of the states asked for. " +
	"None is a state too: asking for it finds systems with a faction in no state. " +
	"power_state is the system's Powerplay state, which is not a faction's state. " +
	"controlling_power alone finds the systems a Power controls in any Powerplay state; power_state narrows them. " +
	"Faction states and Power names are matched against " + sourceName + "'s lists, " + namesMatchedIgnoring + "; " + nameRefused + ". " +
	"The Powerplay properties of a row (controlling_power, powers, power_state, and the control, reinforcement and undermining figures) appear only for systems that have Powerplay. " +
	fmt.Sprintf("A row lists factions only when faction_states were asked for: at most %d factions in an asked state, those whose main state was asked for chosen first, each with at most %d of its active states, the asked ones kept; factions_omitted counts the factions left out. ", search.MaxFactions, search.MaxActiveStates) +
	fmt.Sprintf("controlling_power names the Power that controls the system. powers lists at most %d of the Powers present, keeping the controlling Power when it is among them, and powers_omitted counts the others. ", search.MaxPowers) +
	referenceSystemOnlySentence +
	"On this tool it returns the reference system's own row, which is the way to ask about one system: its security level, allegiance, population and Powerplay. " +
	"That row holds no stations and no bodies, which find_stations, find_bodies and find_stars list with the same switch, and it lists factions only when faction_states are given. " +
	"The data comes from " + sourceName + " and is reported by players: each row gives updated_at and age_hours, and an answer should say how old its data is. " +
	referenceSystemSentence +
	"Results come in pages of at most limit rows; next_page, when present, is the page to ask for next.\n" +
	`Example: {"reference_system": "Sol", "max_distance_ly": 30, "faction_states": ["Boom"]}` + "\n" +
	`Example: {"reference_system": "Sol", "max_distance_ly": 40, "controlling_power": ["Jerome Archer"], "power_state": ["fortified", "stronghold"]}`

// securityAfterTheUpdate is what find_systems says of the security levels
// since the game's update 4.5.0.0.
const securityAfterTheUpdate = "anarchy is the security level of a system with no police, which the game calls un-policed since its update 4.5.0.0 of December 2026. " +
	"That update gave inhabited anarchy systems one of the three criminal levels, low_criminal, medium_criminal and high_criminal; " +
	sourceName + "'s data gives a system its new level when a player next visits it, " +
	"so an inhabited system nobody has visited since may still be listed as anarchy. "

// findSystemsInput is the tool's arguments.
type findSystemsInput struct {
	originArgs
	Allegiance       []search.Allegiance `json:"allegiance,omitempty" jsonschema:"Allegiances; the system must have one of them."`
	Security         []search.Security   `json:"security,omitempty" jsonschema:"Security levels; the system must have one of them."`
	FactionStates    []string            `json:"faction_states,omitempty" jsonschema:"States of a minor faction; some faction in the system must be in one of them. Each is matched against Spansh's faction states, ignoring case, spaces and punctuation, for example Boom or Civil War."`
	ControllingPower []string            `json:"controlling_power,omitempty" jsonschema:"Powers; one of them must control the system. Each is matched against Spansh's Power names, ignoring case, spaces and punctuation, for example Jerome Archer."`
	PowerState       []search.PowerState `json:"power_state,omitempty" jsonschema:"Powerplay states of the system; it must be in one of them. Not a faction's state."`
	MinPopulation    int64               `json:"min_population,omitempty" jsonschema:"Least population. No limit when absent."`
	pageArgs
}

// systemKind is what a system search finds, for the envelope's wording.
var systemKind = searchKind{one: "system", many: "systems"}

// findSystemsOutput is the tool's answer.
type findSystemsOutput struct {
	ReferenceSystem string `json:"reference_system" jsonschema:"The canonical name of the system the search measured distance from."`
	playerLocation
	Systems []systemRow `json:"systems" jsonschema:"The systems found, nearest first. Empty when nothing matched."`
	systemPageInfo
}

// systemPageInfo is the envelope of a system search: pageInfo, worded for
// systems.
type systemPageInfo struct {
	Total int `json:"total" jsonschema:"How many systems matched."`
	pageNav
}

// systemRow is one system in the answer. It carries names and no ids. Its
// factions are present only when faction states were asked for, and its
// Powerplay properties only when it has Powerplay.
type systemRow struct {
	Name               string            `json:"name"`
	DistanceLY         float64           `json:"distance_ly" jsonschema:"Distance from the reference system, in light years."`
	Allegiance         search.Allegiance `json:"allegiance,omitempty" jsonschema:"The system's allegiance, as the input's allegiance names it. Absent when Spansh gives none, or one this server does not know."`
	Security           search.Security   `json:"security,omitempty" jsonschema:"The system's security level, as the input's security names it. Absent when Spansh gives none, or one this server does not know."`
	Government         string            `json:"government,omitempty" jsonschema:"Spansh's name for the system's government. Absent when Spansh gives none."`
	PrimaryEconomy     string            `json:"primary_economy,omitempty" jsonschema:"Spansh's name for the system's primary economy. Absent when Spansh gives none."`
	Population         int64             `json:"population"`
	ControllingFaction string            `json:"controlling_faction,omitempty" jsonschema:"The minor faction that controls the system. Absent when Spansh gives none."`
	Factions           []factionOut      `json:"factions,omitempty" jsonschema:"The system's factions in a state asked for. When there are more than fit, those whose main state was asked for are kept before those in it only as an active state, then those of more influence. Absent when no faction state was asked for."`
	FactionsOmitted    int               `json:"factions_omitted,omitempty" jsonschema:"How many more of the system's factions are in a state asked for, left out to keep the answer short. Absent when none was left out."`
	ControllingPower   string            `json:"controlling_power,omitempty" jsonschema:"Spansh's name for the Power that controls the system. Absent when no Power controls it."`
	Powers             []string          `json:"powers,omitempty" jsonschema:"Spansh's names for the Powers present in the system. When there are more than fit, the controlling Power is kept if it is among them. Absent when the system has no Powerplay."`
	PowersOmitted      int               `json:"powers_omitted,omitempty" jsonschema:"How many more Powers are present, left out to keep the answer short. Absent when none was left out."`
	PowerState         search.PowerState `json:"power_state,omitempty" jsonschema:"The system's Powerplay state, as the input's power_state names it. Absent when the system has no Powerplay, or Spansh gives a state this server does not know."`
	// The three Powerplay figures measure the controlling Power's hold, so
	// they are shown only when a Power controls the system. Pointers, so that
	// a true 0 is shown and an absent figure is not.
	PowerControlPercent *float64 `json:"power_control_percent,omitempty" jsonschema:"The controlling Power's progress in its Powerplay state, in percent, to one decimal. Absent when no Power controls the system."`
	PowerReinforcement  *int64   `json:"power_reinforcement,omitempty" jsonschema:"Reinforcement of the controlling Power in this cycle. Absent when no Power controls the system."`
	PowerUndermining    *int64   `json:"power_undermining,omitempty" jsonschema:"Undermining of the controlling Power in this cycle. Absent when no Power controls the system."`
	UpdatedAt           string   `json:"updated_at" jsonschema:"When Spansh's record of the system was last reported, in UTC (RFC 3339). It is one time for the whole record: Spansh gives none for the factions alone."`
	AgeHours            int64    `json:"age_hours" jsonschema:"Whole hours since updated_at."`
}

// factionOut is one minor faction of a system.
type factionOut struct {
	Name             string   `json:"name"`
	State            string   `json:"state" jsonschema:"Spansh's name for the faction's main state."`
	ActiveStates     []string `json:"active_states,omitempty" jsonschema:"Spansh's names for the faction's active states. When there are more than fit, those asked for are kept. Absent when it has none."`
	InfluencePercent float64  `json:"influence_percent" jsonschema:"The faction's influence in the system, in percent, to one decimal."`
}

// systemQueryFields maps each SystemQuery field find_systems sets, by its
// Go name, to the property that sets it, for error wording.
var systemQueryFields = with(originArgFields, pageArgFields, map[string]string{
	"Allegiances":       "allegiance",
	"Securities":        "security",
	"FactionStates":     "faction_states",
	"ControllingPowers": "controlling_power",
	"PowerStates":       "power_state",
	"MinPopulation":     "min_population",
})

// floorPopulation is the floor of min_population: Normalize reads 0 as no
// limit and rejects a negative, so the least limit worth giving is 1.
var floorPopulation = 1.0

// findSystemsDef returns the tool's Def. Every enum list, limit and default
// comes from package search.
func findSystemsDef() toolkit.Def {
	return toolkit.Def{
		Name:        findSystemsName,
		Description: findSystemsDescription,
		OpenWorld:   true,
		Props: with(originArgProps(), pageArgProps(), map[string]toolkit.Prop{
			"allegiance":     {Enum: strs(search.AllAllegiances())},
			"security":       {Enum: strs(search.AllSecurities())},
			"power_state":    {Enum: strs(search.AllPowerStates())},
			"min_population": {Min: &floorPopulation},
		}),
	}
}

func addFindSystems(s *mcp.Server, svc Searcher, now func() time.Time, st starts) error {
	return toolkit.Add(s, findSystemsDef(), func(ctx context.Context, in findSystemsInput) (findSystemsOutput, error) {
		ref, from, err := st.resolve(ctx, in.ReferenceSystem, referenceArg)
		if err != nil {
			return findSystemsOutput{}, err
		}
		in.ReferenceSystem = ref
		p, err := svc.Systems(ctx, systemQuery(in))
		if err != nil {
			return findSystemsOutput{}, from.toolError(err, systemQueryFields)
		}
		at := now()
		out, err := systemsOutput(in, p, at)
		if err != nil {
			return findSystemsOutput{}, from.toolError(err, systemQueryFields)
		}
		out.playerLocation = from.reference(at)
		return out, nil
	})
}

// systemQuery maps the arguments to the domain query, field by field. Names
// are passed on as the caller wrote them; the service resolves them.
func systemQuery(in findSystemsInput) search.SystemQuery {
	return search.SystemQuery{
		ReferenceSystem:     in.ReferenceSystem,
		MaxDistanceLY:       in.MaxDistanceLY,
		ReferenceSystemOnly: in.ReferenceSystemOnly,
		Allegiances:         slices.Clone(in.Allegiance),
		Securities:          slices.Clone(in.Security),
		FactionStates:       slices.Clone(in.FactionStates),
		ControllingPowers:   slices.Clone(in.ControllingPower),
		PowerStates:         slices.Clone(in.PowerState),
		MinPopulation:       in.MinPopulation,
		Limit:               in.Limit,
		Page:                in.Page,
	}
}

// systemsOutput maps a page to the answer. now is the time ages are measured
// from. A row without a faction when faction states were asked for cannot
// come from search.Service, which verifies every row; it is an error.
func systemsOutput(in findSystemsInput, p search.SystemPage, now time.Time) (findSystemsOutput, error) {
	f := pageFacts{
		reference: p.Reference.Name,
		total:     p.Total, totalIsCapped: p.TotalIsCapped,
		page: p.Page, limit: p.Limit,
		rows: len(p.Systems),
	}
	out := findSystemsOutput{
		ReferenceSystem: p.Reference.Name,
		Systems:         make([]systemRow, 0, len(p.Systems)), // never nil: nil encodes as null
		systemPageInfo:  systemPageInfo{Total: p.Total, pageNav: f.nav(systemKind, widenSystems(in))},
	}
	factions := len(in.FactionStates) > 0
	for i, s := range p.Systems {
		if factions && len(s.Factions) == 0 {
			return findSystemsOutput{}, fmt.Errorf("searchtools: row %d (%q) of a faction state search has no faction", i, s.Name)
		}
		out.Systems = append(out.Systems, systemRowOf(s, factions, now))
	}
	return out, nil
}

// systemRowOf maps one system to a row, with its factions when faction
// states were asked for. Each Powerplay property is shown by its own
// presence; the three figures only when a Power controls the system.
func systemRowOf(s search.SystemInfo, factions bool, now time.Time) systemRow {
	row := systemRow{
		Name:               s.Name,
		DistanceLY:         round2(s.DistanceLY),
		Allegiance:         s.Allegiance,
		Security:           s.Security,
		Government:         s.Government,
		PrimaryEconomy:     s.PrimaryEconomy,
		Population:         s.Population,
		ControllingFaction: s.ControllingFaction,
		ControllingPower:   s.ControllingPower,
		Powers:             slices.Clone(s.Powers),
		PowersOmitted:      s.PowersOmitted,
		PowerState:         s.PowerState,
		UpdatedAt:          timestamp(s.UpdatedAt),
		AgeHours:           ageHours(s.UpdatedAt, now),
	}
	if s.ControllingPower != "" {
		percent := round1(s.PowerControlProgress * 100)
		reinforcement, undermining := s.PowerReinforcement, s.PowerUndermining
		row.PowerControlPercent, row.PowerReinforcement, row.PowerUndermining = &percent, &reinforcement, &undermining
	}
	if factions {
		for _, f := range s.Factions {
			row.Factions = append(row.Factions, factionOut{
				Name:             f.Name,
				State:            f.State,
				ActiveStates:     slices.Clone(f.ActiveStates),
				InfluencePercent: round1(f.Influence * 100),
			})
		}
		row.FactionsOmitted = s.FactionsOmitted
	}
	return row
}

// round1 rounds v to one decimal, as an answer shows a percentage.
func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

// widenSystems lists what to change to widen a find_systems search that
// found nothing.
func widenSystems(in findSystemsInput) []string {
	widen := in.originArgs.widen()
	if in.MinPopulation > 0 {
		widen = append(widen, "lower min_population or leave it out")
	}
	if narrows(in.Allegiance, search.AllAllegiances()) {
		widen = append(widen, "allow more allegiance values")
	}
	if narrows(in.Security, search.AllSecurities()) {
		widen = append(widen, "allow more security levels")
	}
	if len(in.FactionStates) > 0 {
		widen = append(widen, "allow more faction_states or leave them out")
	}
	if len(in.ControllingPower) > 0 {
		widen = append(widen, "allow more Powers in controlling_power or leave it out")
	}
	if narrows(in.PowerState, search.AllPowerStates()) {
		widen = append(widen, "allow more power_state values")
	}
	return widen
}
