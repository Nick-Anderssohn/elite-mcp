package searchtools

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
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
	"systems where a minor faction is in a given state such as Boom or Civil War, systems a named minor faction is in, is absent from or controls, systems of a given allegiance and security level, " +
	"systems a given Power controls, systems in a given Powerplay state, systems that list a given Power, and systems with at least a given population. " +
	"Several values in one list mean any of them, apart from factions_present and factions_absent; different properties must all hold. " +
	securityAfterTheUpdate +
	"A faction state is matched against each faction's main state, and a system matches when some faction in it is in any of the states asked for. " +
	"None is a state too: asking for it finds systems with a faction in no state. " +
	"power_state is the system's Powerplay state, which is not a faction's state. " +
	"controlling_power alone finds the systems a Power controls in any Powerplay state; power_state narrows them. " +
	"Faction states and Power names are matched against " + sourceName + "'s lists, " + namesMatchedIgnoring + "; " + nameRefused + ". " +
	fmt.Sprintf("A row lists at most %d factions: those named in factions_present, the one controlling_faction names, then those in an asked state, each with at most %d of its active states, the asked ones kept; factions_omitted counts the factions in an asked state left out. ", search.MaxFactions, search.MaxActiveStates) +
	fmt.Sprintf("powers lists the Powers %s lists for the system, at most %d. ", sourceName, search.MaxPowers) +
	referenceSystemOnlySentence +
	"On this tool it returns the reference system's own row, which is the way to ask about one system: its security level, allegiance, population and Powerplay. " +
	"That row holds no stations and no bodies, which find_stations, find_bodies and find_stars list with the same switch; system_factions lists all the factions of one system. " +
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

// findSystemsInput is the tool's arguments. The texts of factions_present,
// controlling_faction and factions_absent end with the words every argument
// that names a minor faction shares, which promise "ignoring case" and no more: a faction's name
// is matched against the names Spansh's lookup offers, not against a whole
// list (search.Service holds the rule). A struct tag takes no constant, so
// TestFactionNameTexts holds the texts to the same words, and the 2 of
// factions_present to search.MaxFactions.
type findSystemsInput struct {
	originArgs
	Allegiance       []search.Allegiance `json:"allegiance,omitempty" jsonschema:"Allegiances; the system must have one of them."`
	Security         []search.Security   `json:"security,omitempty" jsonschema:"Security levels; the system must have one of them."`
	FactionStates    []string            `json:"faction_states,omitempty" jsonschema:"States of a minor faction; some faction in the system must be in one of them. Each is matched against Spansh's faction states, ignoring case, spaces and punctuation, for example Boom or Civil War."`
	ControllingPower []string            `json:"controlling_power,omitempty" jsonschema:"Powers; one of them must control the system. Each is matched against Spansh's Power names, ignoring case, spaces and punctuation, for example Jerome Archer."`
	Powers           []string            `json:"powers,omitempty" jsonschema:"Powers; the system's list of Powers must hold one of them, whoever controls the system. Each is matched against Spansh's Power names, ignoring case, spaces and punctuation, for example Jerome Archer. Spansh's list has been seen to leave out the Power that controls a system, so controlling_power is the way to ask for a Power's own systems."`
	PowerState       []search.PowerState `json:"power_state,omitempty" jsonschema:"Powerplay states of the system; it must be in one of them. Not a faction's state."`
	MinPopulation    int64               `json:"min_population,omitempty" jsonschema:"Least population. No limit when absent."`
	FactionsPresent  []string            `json:"factions_present,omitempty" jsonschema:"Minor factions that must all be present in the system, each by its name, for example Mother Gaia. With controlling_faction they may name at most 2 different factions together. Each name is matched against Spansh's faction names ignoring case, or, when Spansh's name lookup does not offer it, taken as typed if a system lists a faction named exactly so; an unknown name gets the closest names back; the name is sent to Spansh."`
	// ControllingFaction is blank or absent for none, as Normalize reads it.
	ControllingFaction string `json:"controlling_faction,omitempty" jsonschema:"The minor faction that must control the system, by its name. The name is matched against Spansh's faction names ignoring case, or, when Spansh's name lookup does not offer it, taken as typed if a system lists a faction named exactly so; an unknown name gets the closest names back; the name is sent to Spansh."`
	// FactionsAbsent is never handed to Spansh as a filter: search.Service
	// leaves the systems that hold one out of each page itself.
	FactionsAbsent []string `json:"factions_absent,omitempty" jsonschema:"Minor factions none of which may be present in the system, each by its name. Spansh has no filter for this, so the server leaves such systems out itself, from each page of Spansh's answer: a page can then hold fewer rows than limit, or none, while next_page says the search goes on, and total counts the systems before any was left out. A faction named here may not be named in factions_present or controlling_faction too. Each name is matched against Spansh's faction names ignoring case, or, when Spansh's name lookup does not offer it, taken as typed if a system lists a faction named exactly so; an unknown name gets the closest names back; the name is sent to Spansh."`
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
// systems, and, for a search with factions_absent alone, how many systems
// the page looked at and left out. The two counts are pointers, so that a
// true 0 is shown and a search without factions_absent shows neither.
type systemPageInfo struct {
	Total          int  `json:"total" jsonschema:"How many systems matched the filters Spansh applied. With factions_absent it is counted before the server left any system out."`
	SystemsScanned *int `json:"systems_scanned,omitempty" jsonschema:"Present only with factions_absent: how many systems of Spansh's answer this page looked at."`
	SystemsDropped *int `json:"systems_dropped,omitempty" jsonschema:"Present only with factions_absent: how many of the systems this page looked at hold a faction named there and were left out."`
	pageNav
}

// systemRow is one system in the answer. It carries names and no ids. Its
// factions are present only when the search asked about factions, and its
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
	Factions           []factionOut      `json:"factions,omitempty" jsonschema:"The system's factions the search asked about: each one named in factions_present, the controlling faction when controlling_faction was given, and factions in a state asked for; the named ones are always shown. When more factions are in a state asked for than fit, those whose main state was asked for are kept before those in it only as an active state, then those of more influence. Absent when the search asked about no faction."`
	FactionsOmitted    int               `json:"factions_omitted,omitempty" jsonschema:"How many more of the system's factions are in a state asked for, left out to keep the answer short. Absent when none was left out."`
	ControllingPower   string            `json:"controlling_power,omitempty" jsonschema:"Spansh's name for the Power that controls the system. Absent when no Power controls it."`
	Powers             []string          `json:"powers,omitempty" jsonschema:"Spansh's names for the Powers its record lists for the system, whoever controls it, in Spansh's order; Spansh's list has been seen to leave out the Power that controls a system. At most 12, none with a name of more than 24 characters: when Spansh lists more, the controlling Power and those of the input's powers are kept first, and powers_omitted counts the rest. Absent when Spansh lists none, as for a system without Powerplay."`
	PowersOmitted      int               `json:"powers_omitted,omitempty" jsonschema:"How many more Powers Spansh lists for the system, left out to keep the answer short. Absent when none was left out."`
	PowerState         search.PowerState `json:"power_state,omitempty" jsonschema:"The system's Powerplay state, as the input's power_state names it. Absent when the system has no Powerplay, or Spansh gives a state this server does not know."`
	// The three Powerplay figures measure the controlling Power's hold, so
	// they are shown only when a Power controls the system. Pointers, so that
	// a true 0 is shown and an absent figure is not.
	PowerControlPercent *float64 `json:"power_control_percent,omitempty" jsonschema:"Spansh's control progress of the system, in percent, to one decimal: its figure times 100. This and the other Powerplay figures are Spansh's, from the game, and Frontier documents none of them. Community tools read the figure, before it is made a percentage, as a fraction of the control points of the system's state. Absent when no Power controls the system."`
	PowerReinforcement  *int64   `json:"power_reinforcement,omitempty" jsonschema:"Spansh's reinforcement figure of the system. This and the other Powerplay figures are Spansh's, from the game, and Frontier documents none of them. Community tools read it as the control points of the current cycle. Absent when no Power controls the system."`
	PowerUndermining    *int64   `json:"power_undermining,omitempty" jsonschema:"Spansh's undermining figure of the system. This and the other Powerplay figures are Spansh's, from the game, and Frontier documents none of them. Community tools read it as the control points of the current cycle. Absent when no Power controls the system."`
	// Conflict progress is shown only when Spansh gives it, which it has been
	// seen to do for a system in the unoccupied state alone.
	ConflictProgress        []conflictProgressOut `json:"conflict_progress,omitempty" jsonschema:"Spansh's conflict progress of the system's Powers, which it has been seen to give for a system in the unoccupied state alone; at most 5 entries: those of the Powers of the input's powers first, then those of the highest progress, ordered highest first. Absent when Spansh gives none."`
	ConflictProgressOmitted int                   `json:"conflict_progress_omitted,omitempty" jsonschema:"How many more Powers have an entry of conflict progress, left out to keep the answer short. Absent when none was left out."`
	UpdatedAt               string                `json:"updated_at" jsonschema:"When Spansh's record of the system was last reported, in UTC (RFC 3339). It is one time for the whole record: Spansh gives none for the factions alone."`
	AgeHours                int64                 `json:"age_hours" jsonschema:"Whole hours since updated_at."`
}

// conflictProgressOut is one Power's entry of a system row's conflict
// progress.
type conflictProgressOut struct {
	Power   string  `json:"power" jsonschema:"Spansh's name for the Power."`
	Percent float64 `json:"percent" jsonschema:"The Power's conflict progress, in percent, to one decimal: Spansh's figure times 100. This and the other Powerplay figures are Spansh's, from the game, and Frontier documents none of them. Community tools read the figure, before it is made a percentage, as a fraction of what taking the system needs."`
}

// factionOut is one minor faction of a system row. It shows no pending and no
// recovering states, which only system_factions shows: with them the largest
// page would grow by more than a row may.
type factionOut struct {
	Name             string   `json:"name"`
	State            string   `json:"state" jsonschema:"Spansh's name for the faction's main state."`
	ActiveStates     []string `json:"active_states,omitempty" jsonschema:"Spansh's names for the faction's active states. When there are more than fit, those asked for are kept. Absent when it has none."`
	InfluencePercent float64  `json:"influence_percent" jsonschema:"The faction's influence in the system, in percent, to one decimal."`
	factionTraits
}

// systemQueryFields maps each SystemQuery field find_systems sets, by its
// Go name, to the property that sets it, for error wording.
var systemQueryFields = with(originArgFields, pageArgFields, map[string]string{
	"Allegiances":        "allegiance",
	"Securities":         "security",
	"FactionStates":      "faction_states",
	"ControllingPowers":  "controlling_power",
	"Powers":             "powers",
	"PowerStates":        "power_state",
	"MinPopulation":      "min_population",
	"FactionsPresent":    "factions_present",
	"ControllingFaction": "controlling_faction",
	"FactionsAbsent":     "factions_absent",
})

// maxFactionsPresent is the most names factions_present holds: with
// controlling_faction it may name at most search.MaxFactions factions.
var maxFactionsPresent = search.MaxFactions

// maxFactionsAbsent is the most names factions_absent holds.
var maxFactionsAbsent = search.MaxFactionsAbsent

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
			"allegiance":       {Enum: strs(search.AllAllegiances())},
			"security":         {Enum: strs(search.AllSecurities())},
			"power_state":      {Enum: strs(search.AllPowerStates())},
			"min_population":   {Min: &floorPopulation},
			"factions_present": {MaxItems: &maxFactionsPresent},
			"factions_absent":  {MaxItems: &maxFactionsAbsent},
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
		Powers:              slices.Clone(in.Powers),
		PowerStates:         slices.Clone(in.PowerState),
		MinPopulation:       in.MinPopulation,
		FactionsPresent:     slices.Clone(in.FactionsPresent),
		ControllingFaction:  in.ControllingFaction,
		FactionsAbsent:      slices.Clone(in.FactionsAbsent),
		Limit:               in.Limit,
		Page:                in.Page,
	}
}

// systemsOutput maps a page to the answer. now is the time ages are measured
// from. Which rules apply is the domain's to say: the query's
// AsksAboutFactions and EveryRowListsAFaction, and the page's Absent. With
// absent factions applied, the page envelope follows the rows Spansh
// returned, not the rows shown: next_page is given when Spansh's answer goes
// on, however many rows were left out, and the answer says how many systems
// the page looked at and left out (see absentHint). A row without a faction
// of a query whose every row lists one cannot come from search.Service,
// which verifies every row and keeps every named faction; it is an error.
func systemsOutput(in findSystemsInput, p search.SystemPage, now time.Time) (findSystemsOutput, error) {
	f := pageFacts{
		reference: p.Reference.Name,
		total:     p.Total, totalIsCapped: p.TotalIsCapped,
		page: p.Page, limit: p.Limit,
		rows: len(p.Systems),
	}
	if p.Absent != nil {
		f.rows = p.Absent.Scanned
	}
	out := findSystemsOutput{
		ReferenceSystem: p.Reference.Name,
		Systems:         make([]systemRow, 0, len(p.Systems)), // never nil: nil encodes as null
		systemPageInfo:  systemPageInfo{Total: p.Total, pageNav: f.nav(systemKind, widenSystems(in))},
	}
	if p.Absent != nil {
		scanned, dropped := p.Absent.Scanned, p.Absent.Dropped
		out.SystemsScanned, out.SystemsDropped = &scanned, &dropped
		if scanned > 0 {
			out.Hint = absentHint(scanned, dropped, out.NextPage != nil)
		}
	}
	q := systemQuery(in)
	factions, mustHave := q.AsksAboutFactions(), q.EveryRowListsAFaction()
	for i, s := range p.Systems {
		if mustHave && len(s.Factions) == 0 {
			return findSystemsOutput{}, fmt.Errorf("searchtools: row %d (%q) of a faction search has no faction", i, s.Name)
		}
		out.Systems = append(out.Systems, systemRowOf(s, factions, now))
	}
	return out, nil
}

// absentHint is the hint of a page of a search with factions_absent that
// looked at scanned systems of Spansh's answer and left out dropped of them:
// what it looked at and left out, what total counts, and whether Spansh's
// answer goes on after the page, which more says. It claims nothing of a
// system the page did not look at. A page that looked at none has the hint
// of an empty page instead.
func absentHint(scanned, dropped int, more bool) string {
	hint := fmt.Sprintf("This page looked at %d systems of %s's answer and left out %d that hold a faction named in factions_absent. "+
		"total counts the systems before any was left out. ", scanned, sourceName, dropped)
	if more {
		return hint + "The scan stopped at the end of this page and says nothing of the systems after it: ask for next_page to go on."
	}
	return hint + "The scan reached the end of " + sourceName + "'s answer for this search."
}

// systemRowOf maps one system to a row, with its factions when the search
// asked about factions; whether a faction controls the system is the
// domain's to say. Each Powerplay property is shown by its own presence; the
// three figures only when a Power controls the system, and the conflict
// progress only when the source gives it.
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
	for _, e := range s.ConflictProgress {
		row.ConflictProgress = append(row.ConflictProgress, conflictProgressOut{Power: e.Power, Percent: round1(e.Progress * 100)})
	}
	row.ConflictProgressOmitted = s.ConflictProgressOmitted
	if factions {
		for _, f := range s.Factions {
			row.Factions = append(row.Factions, factionOut{
				Name:             f.Name,
				State:            f.State,
				ActiveStates:     slices.Clone(f.ActiveStates),
				InfluencePercent: round1(f.Influence * 100),
				factionTraits:    factionTraitsOf(f, s.ControlledBy(f)),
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
	if len(in.FactionsPresent) > 0 {
		widen = append(widen, "leave factions_present out")
	}
	if strings.TrimSpace(in.ControllingFaction) != "" {
		widen = append(widen, "leave controlling_faction out")
	}
	if len(in.ControllingPower) > 0 {
		widen = append(widen, "allow more Powers in controlling_power or leave it out")
	}
	if len(in.Powers) > 0 {
		widen = append(widen, "allow more Powers in powers or leave it out")
	}
	if narrows(in.PowerState, search.AllPowerStates()) {
		widen = append(widen, "allow more power_state values")
	}
	return widen
}
