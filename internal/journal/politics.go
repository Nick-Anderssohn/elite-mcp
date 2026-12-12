package journal

import (
	"encoding/json"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The politics of a place line: Location, FSDJump and CarrierJump. They are
// read apart from the place, as missionLists reads a Missions line's lists
// apart from its time: the place decoders require and read their keys
// exactly as they would without them, and no problem of the politics drops
// the line or changes the place it decodes.
//
// The politics are four texts of the system and three parts, each read on
// its own:
//
//   - the texts: the allegiance, the government and the security (the
//     _Localised text, or the symbol when the line has no such text), and
//     the controlling faction's name. A text of the wrong type, empty or
//     only spaces is not given.
//   - the Powerplay part, absent when the line lacks PowerplayState;
//   - the factions, absent when the line lacks Factions;
//   - the conflicts, absent when the line lacks Conflicts.
//
// A part is unreadable when one of its keys holds a value of the wrong type,
// when a faction, a side of a conflict or an entry of conflict progress has
// no name, or when a list is longer than its bound in commander. An
// unreadable part holds nothing. Within a part, a text that is empty or only
// spaces is not given, and a name, of a faction, of a side of a conflict or
// of a Power, is kept as the line writes it. Every number is the one the
// line holds, whatever its size or sign. A side's stake also gives the
// display text of its Stake_Localised, through displayText, beside the stake;
// no value of it makes the conflicts unreadable.
//
// No key that can name a pilot is read, and none of a faction's
// SquadronFaction, HomeSystem or HappiestSystem: they have no field here.

// rawPolitics is the raw value of each top-level key of a place line that
// the politics read, kept to be read apart.
type rawPolitics struct {
	SystemAllegiance          json.RawMessage `json:"SystemAllegiance"`
	SystemGovernment          json.RawMessage `json:"SystemGovernment"`
	SystemGovernmentLocalised json.RawMessage `json:"SystemGovernment_Localised"`
	SystemSecurity            json.RawMessage `json:"SystemSecurity"`
	SystemSecurityLocalised   json.RawMessage `json:"SystemSecurity_Localised"`
	SystemFaction             json.RawMessage `json:"SystemFaction"`
	PowerplayState            json.RawMessage `json:"PowerplayState"`
	Factions                  json.RawMessage `json:"Factions"`
	Conflicts                 json.RawMessage `json:"Conflicts"`
}

// politicsOf reads the politics of a place line. A line that is not a JSON
// object gives none: its place decoder has dropped it already.
func politicsOf(line []byte) commander.Politics {
	var raw rawPolitics
	if json.Unmarshal(line, &raw) != nil {
		return commander.Politics{}
	}
	p := commander.Politics{
		Allegiance:         text(loosely[string](raw.SystemAllegiance)),
		Government:         localised(raw.SystemGovernmentLocalised, raw.SystemGovernment),
		Security:           localised(raw.SystemSecurityLocalised, raw.SystemSecurity),
		ControllingFaction: controllingFaction(raw.SystemFaction),
	}
	if present(raw.PowerplayState) {
		p.PowerplayPart, p.Powerplay = powerplayPart(line)
	}
	if present(raw.Factions) {
		p.FactionsPart, p.Factions = factionsPart(raw.Factions)
	}
	if present(raw.Conflicts) {
		p.ConflictsPart, p.Conflicts = conflictsPart(raw.Conflicts)
	}
	return p
}

// present reports whether a line holds a key, with a value that is not
// null.
func present(raw json.RawMessage) bool {
	return len(raw) > 0 && string(raw) != "null"
}

// text returns a text that holds more than spaces, as the line writes it;
// an empty text, or one of only spaces, is not given.
func text(t commander.Opt[string]) commander.Opt[string] {
	if !t.Given || strings.TrimSpace(t.Value) == "" {
		return commander.Opt[string]{}
	}
	return t
}

// displayText is the one rule for the twin of a value the game can write as
// a symbol of the form "$…;": a key of the same name with _Localised at its
// end, which holds the text a player sees. The twin gives a display text when
// it holds a JSON text that is not empty or only spaces, and the display text
// is that text as the line writes it. A line without the key, null, an empty
// text, a text of only spaces and a value of any other JSON type give none.
// The twin is read as a raw value, apart from the rest of its line, so that
// no value of it drops the line or the part of it the twin sits in.
//
// Besides the twins of a system's government and security, which localised
// reads, and the Name_Localised of an entry of a crime line's Jurisdictions
// list, which jurisdictionName reads in place of its Name in the same way,
// four twins are read through it, each given beside the plain value
// and never in its place: StationName_Localised of Docked, Location and
// Undocked; Name_Localised of each mission of the three lists of Missions;
// Stake_Localised of both sides of each conflict of a place line; and
// ValueStr_Localised of each modified value of a Loadout module and of
// EngineerCraft. The names and places of those four keys are those the
// community's journal schemas give (jixxed/ed-journal-schemas, commit
// 128c100, read on 2026-12-11).
func displayText(raw json.RawMessage) commander.Opt[string] {
	return text(loosely[string](raw))
}

// localised returns the _Localised text of a symbol, or the symbol when the
// line has no such text. Nothing compares the government or the security, so
// the display text takes the symbol's place.
func localised(localisedRaw, symbolRaw json.RawMessage) commander.Opt[string] {
	if t := displayText(localisedRaw); t.Given {
		return t
	}
	return text(loosely[string](symbolRaw))
}

// controllingFaction returns the name of SystemFaction, as a text of the
// system.
func controllingFaction(raw json.RawMessage) commander.Opt[string] {
	var f struct {
		Name field[string] `json:"Name"`
	}
	if !present(raw) || json.Unmarshal(raw, &f) != nil {
		return commander.Opt[string]{}
	}
	return text(f.Name.opt())
}

// rawPowerProgress is one entry of PowerplayConflictProgress.
type rawPowerProgress struct {
	Power            field[string]  `json:"Power"`
	ConflictProgress field[float64] `json:"ConflictProgress"`
}

// powerplayPart reads the Powerplay part of a line that holds
// PowerplayState.
func powerplayPart(line []byte) (commander.Part, commander.SystemPowerplay) {
	var raw struct {
		State            field[string]             `json:"PowerplayState"`
		ControllingPower field[string]             `json:"ControllingPower"`
		Powers           field[[]field[string]]    `json:"Powers"`
		ControlProgress  field[float64]            `json:"PowerplayStateControlProgress"`
		Reinforcement    field[int64]              `json:"PowerplayStateReinforcement"`
		Undermining      field[int64]              `json:"PowerplayStateUndermining"`
		ConflictProgress field[[]rawPowerProgress] `json:"PowerplayConflictProgress"`
	}
	if json.Unmarshal(line, &raw) != nil ||
		len(raw.Powers.Value) > commander.MaxPowers || len(raw.ConflictProgress.Value) > commander.MaxPowers {
		return commander.PartUnreadable, commander.SystemPowerplay{}
	}
	out := commander.SystemPowerplay{
		State:            text(raw.State.opt()),
		ControllingPower: raw.ControllingPower.opt(),
		ControlProgress:  raw.ControlProgress.opt(),
		Reinforcement:    raw.Reinforcement.opt(),
		Undermining:      raw.Undermining.opt(),
	}
	for _, power := range raw.Powers.Value {
		if !power.Given {
			return commander.PartUnreadable, commander.SystemPowerplay{}
		}
		out.Powers = append(out.Powers, power.Value)
	}
	for _, entry := range raw.ConflictProgress.Value {
		if !entry.Power.Given {
			return commander.PartUnreadable, commander.SystemPowerplay{}
		}
		out.ConflictProgress = append(out.ConflictProgress, commander.PowerProgress{
			Power: entry.Power.Value, Progress: entry.ConflictProgress.opt(),
		})
	}
	return commander.PartGiven, out
}

// rawFaction is one entry of Factions: only the keys a Faction keeps.
type rawFaction struct {
	Name               field[string]     `json:"Name"`
	FactionState       field[string]     `json:"FactionState"`
	Government         field[string]     `json:"Government"`
	Influence          field[float64]    `json:"Influence"`
	Allegiance         field[string]     `json:"Allegiance"`
	HappinessLocalised field[string]     `json:"Happiness_Localised"`
	MyReputation       field[float64]    `json:"MyReputation"`
	ActiveStates       field[[]rawState] `json:"ActiveStates"`
	PendingStates      field[[]rawState] `json:"PendingStates"`
	RecoveringStates   field[[]rawState] `json:"RecoveringStates"`
}

// rawState is one entry of a faction's list of states. Its Trend is not
// read.
type rawState struct {
	State field[string] `json:"State"`
}

// factionsPart reads the value of Factions.
func factionsPart(list json.RawMessage) (commander.Part, []commander.Faction) {
	var raw []rawFaction
	if json.Unmarshal(list, &raw) != nil || len(raw) > commander.MaxFactions {
		return commander.PartUnreadable, nil
	}
	var out []commander.Faction
	for _, f := range raw {
		if !f.Name.Given {
			return commander.PartUnreadable, nil
		}
		active, okActive := statesOf(f.ActiveStates)
		pending, okPending := statesOf(f.PendingStates)
		recovering, okRecovering := statesOf(f.RecoveringStates)
		if !okActive || !okPending || !okRecovering {
			return commander.PartUnreadable, nil
		}
		out = append(out, commander.Faction{
			Name:             f.Name.Value,
			State:            text(f.FactionState.opt()),
			Government:       text(f.Government.opt()),
			Influence:        f.Influence.opt(),
			Allegiance:       text(f.Allegiance.opt()),
			Happiness:        text(f.HappinessLocalised.opt()),
			Reputation:       f.MyReputation.opt(),
			ActiveStates:     active,
			PendingStates:    pending,
			RecoveringStates: recovering,
		})
	}
	return commander.PartGiven, out
}

// statesOf returns the state of each entry of a faction's list of states,
// leaving out an entry with no state or an empty one. ok is false when the
// list is longer than its bound.
func statesOf(list field[[]rawState]) (states []string, ok bool) {
	if len(list.Value) > commander.MaxFactionStates {
		return nil, false
	}
	for _, s := range list.Value {
		if t := text(s.State.opt()); t.Given {
			states = append(states, t.Value)
		}
	}
	return states, true
}

// rawConflict is one entry of Conflicts.
type rawConflict struct {
	WarType  field[string]  `json:"WarType"`
	Status   field[string]  `json:"Status"`
	Faction1 field[rawSide] `json:"Faction1"`
	Faction2 field[rawSide] `json:"Faction2"`
}

// rawSide is one side of a conflict.
type rawSide struct {
	Name           field[string]   `json:"Name"`
	Stake          field[string]   `json:"Stake"`
	StakeLocalised json.RawMessage `json:"Stake_Localised"` // read through displayText
	WonDays        field[int]      `json:"WonDays"`
}

// conflictsPart reads the value of Conflicts.
func conflictsPart(list json.RawMessage) (commander.Part, []commander.Conflict) {
	var raw []rawConflict
	if json.Unmarshal(list, &raw) != nil || len(raw) > commander.MaxConflicts {
		return commander.PartUnreadable, nil
	}
	var out []commander.Conflict
	for _, c := range raw {
		one, ok := sideOf(c.Faction1)
		two, okTwo := sideOf(c.Faction2)
		if !ok || !okTwo {
			return commander.PartUnreadable, nil
		}
		out = append(out, commander.Conflict{
			WarType:  text(c.WarType.opt()),
			Status:   text(c.Status.opt()),
			Faction1: one,
			Faction2: two,
		})
	}
	return commander.PartGiven, out
}

// sideOf returns one side of a conflict. ok is false when it has no name,
// or the line has no such side.
func sideOf(side field[rawSide]) (commander.ConflictSide, bool) {
	if !side.Value.Name.Given {
		return commander.ConflictSide{}, false
	}
	return commander.ConflictSide{
		Name:      side.Value.Name.Value,
		Stake:     text(side.Value.Stake.opt()),
		StakeText: displayText(side.Value.StakeLocalised),
		WonDays:   side.Value.WonDays.opt(),
	}, true
}
