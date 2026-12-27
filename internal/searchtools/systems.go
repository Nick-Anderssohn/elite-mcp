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
var findSystemsDescription = "Finds Elite Dangerous star systems near a reference system, nearest first or by sort_by: " +
	"systems where a minor faction is in a given state such as Boom or Civil War or has a given influence, systems a named minor faction is in, is absent from or controls, systems of a given allegiance, security level, government or primary economy, " +
	"systems a given Power controls, systems in a given Powerplay state, systems that list a given Power, systems by their role for a Powerplay pledge, systems with a given station, or one that offers a given service, and systems with at least a given population. " +
	"Several values in one list mean any of them, apart from factions_present and factions_absent; different properties must all hold. " +
	securityAfterTheUpdate +
	"A faction state is matched against each faction's main state, and one faction, one asked for by name if any, must meet every faction filter but the names. " +
	"power_state is the system's Powerplay state, which is not a faction's state. " +
	"controlling_power alone finds the systems a Power controls in any Powerplay state; power_state narrows them. " +
	"Faction states and Power names are matched against " + sourceName + "'s lists, " + namesMatchedIgnoring + "; " + nameRefused + ". " +
	fmt.Sprintf("A row lists at most %d factions: those named in factions_present, the one controlling_faction names, or, with none named, those that meet the faction filters, each with at most %d of its active states, the asked ones kept; factions_omitted counts the rest of those. ", search.MaxFactions, search.MaxActiveStates) +
	fmt.Sprintf("powers lists the Powers %s lists for the system, at most %d. ", sourceName, search.MaxPowers) +
	pledgeRoleSentence +
	pledgedPowerSentence +
	referenceSystemOnlySentence +
	"On this tool it returns the reference system's own row, which is the way to ask about one system: its security level, allegiance, government, primary economy, population and Powerplay. " +
	"That row holds no list of stations and no bodies, which find_stations, find_bodies and find_stars list with the same switch; system_factions lists all the factions of one system. " +
	"The data comes from " + sourceName + " and is reported by players: each row gives updated_at and age_hours, and an answer should say how old its data is. " +
	ageUnknownSentence +
	referenceSystemSentence +
	"Results come in pages of at most limit rows; next_page, when present, is the page to ask for next.\n" +
	`Example: {"reference_system": "Sol", "max_distance_ly": 30, "faction_states": ["Boom"]}` + "\n" +
	`Example: {"reference_system": "Sol", "max_distance_ly": 40, "controlling_power": ["Jerome Archer"], "power_state": ["fortified", "stronghold"]}`

// pledgeRoleSentence is what find_systems says of a search by role: what
// pledge_role finds, and that the role is the server's own working, which
// says nothing of what a role allows. The rule and what Frontier says of the
// range of acquisition are in the text of the argument.
const pledgeRoleSentence = "pledge_role finds the systems of one role for a pledge to role_power; " +
	"the server works the role out from the row, and no data it reads says what a role allows in a system. "

// pledgedPowerSentence is what find_systems says of a search by role that
// names no Power: where the Power comes from, that the answer says so, and
// that its name goes to the source.
const pledgedPowerSentence = "With pledge_role and no role_power, the Power is the one the game's journal says the player is pledged to: " +
	"the answer says so, and its name is sent to " + sourceName + ". "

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
	Allegiance []search.Allegiance `json:"allegiance,omitempty" jsonschema:"Allegiances; the system must have one of them."`
	Security   []search.Security   `json:"security,omitempty" jsonschema:"Security levels; the system must have one of them."`
	// Government and PrimaryEconomy are closed lists of a system's own, while
	// a row shows Spansh's word for each, so both texts say how the two
	// relate, and what none is: Spansh's value, not a missing one. criminal
	// here and anarchy in Security are both Anarchy to Spansh, in two lists.
	Government     []search.Government `json:"government,omitempty" jsonschema:"Governments; the system must have one of them. Each is Spansh's name for the government in lower case with _ for a space, but criminal, which Spansh and the game's symbol still call Anarchy and the game has shown as Criminal since its update 4.5.0.0. anarchy is no government here: it is a level of security, that of a system with no police. none is Spansh's None, seen on systems with no population; a system for which Spansh gives no government is found by no value here. A row shows Spansh's own word, such as Anarchy."`
	PrimaryEconomy []search.Economy    `json:"primary_economy,omitempty" jsonschema:"Primary economies; the system must have one of them. Each is Spansh's name for the economy in lower case with _ for a space, for example high_tech for High Tech. none is Spansh's None, seen on systems with no population; a system for which Spansh gives no primary economy is found by no value here. A row shows Spansh's own word."`
	FactionStates  []string            `json:"faction_states,omitempty" jsonschema:"States of a minor faction, any of these. Each is matched against Spansh's faction states, ignoring case, spaces and punctuation, for example Boom or Civil War. One and the same faction must meet faction_states, faction_government, faction_allegiance and the influence limits, as far as they are given: with factions_present one of those it names, else with controlling_faction that one, else any faction of the system. None is a state too: asking for it finds systems with a faction in no state."`
	// These four describe, with FactionStates, one minor faction: the rule is
	// search.SystemQuery's MatchesFaction. The five texts hold one sentence of
	// it word for word (TestRowFilterTexts). The limits are pointers, so that
	// a given 0 is one.
	FactionGovernment          []search.Government `json:"faction_government,omitempty" jsonschema:"Governments of a minor faction, any of these. Each is Spansh's name for the government in lower case with _ for a space, but criminal, which Spansh and the game's symbol still call Anarchy and the game has shown as Criminal since its update 4.5.0.0. One and the same faction must meet faction_states, faction_government, faction_allegiance and the influence limits, as far as they are given: with factions_present one of those it names, else with controlling_faction that one, else any faction of the system. A row's factions show Spansh's own word, such as Anarchy."`
	FactionAllegiance          []search.Allegiance `json:"faction_allegiance,omitempty" jsonschema:"Allegiances of a minor faction, any of these; independent finds the factions Spansh calls Independent. One and the same faction must meet faction_states, faction_government, faction_allegiance and the influence limits, as far as they are given: with factions_present one of those it names, else with controlling_faction that one, else any faction of the system."`
	MinFactionInfluencePercent *float64            `json:"min_faction_influence_percent,omitempty" jsonschema:"Least influence of a minor faction in the system, in percent. One and the same faction must meet faction_states, faction_government, faction_allegiance and the influence limits, as far as they are given: with factions_present one of those it names, else with controlling_faction that one, else any faction of the system. No limit when absent."`
	MaxFactionInfluencePercent *float64            `json:"max_faction_influence_percent,omitempty" jsonschema:"Greatest influence of a minor faction in the system, in percent. One and the same faction must meet faction_states, faction_government, faction_allegiance and the influence limits, as far as they are given: with factions_present one of those it names, else with controlling_faction that one, else any faction of the system. No limit when absent."`
	ControllingPower           []string            `json:"controlling_power,omitempty" jsonschema:"Powers; one of them must control the system. Each is matched against Spansh's Power names, ignoring case, spaces and punctuation, for example Jerome Archer."`
	Powers                     []string            `json:"powers,omitempty" jsonschema:"Powers; the system's list of Powers must hold one of them, whoever controls the system. Each is matched against Spansh's Power names, ignoring case, spaces and punctuation, for example Jerome Archer. Spansh's list has been seen to leave out the Power that controls a system, so controlling_power is the way to ask for a Power's own systems."`
	PowerState                 []search.PowerState `json:"power_state,omitempty" jsonschema:"Powerplay states of the system; it must be in one of them. Not a faction's state."`
	// The limits on the three control figures a row shows. Pointers, so that a
	// given 0 is one: the systems nobody undermines are asked for with a most
	// of 0. No text says what a figure means beyond the row's.
	MinPowerControlPercent *float64 `json:"min_power_control_percent,omitempty" jsonschema:"Least control progress of the system, in percent, the figure a row gives as power_control_percent. The figure can be below 0 and above 100. A system no Power controls has no such figure and is never found by this. No limit when absent."`
	MaxPowerControlPercent *float64 `json:"max_power_control_percent,omitempty" jsonschema:"Greatest control progress of the system, in percent, the figure a row gives as power_control_percent. The figure can be below 0 and above 100. A system no Power controls has no such figure and is never found by this. No limit when absent."`
	MinPowerReinforcement  *int64   `json:"min_power_reinforcement,omitempty" jsonschema:"Least reinforcement figure of the system, the one a row gives as power_reinforcement. A system no Power controls has no such figure and is never found by this. No limit when absent."`
	MaxPowerReinforcement  *int64   `json:"max_power_reinforcement,omitempty" jsonschema:"Greatest reinforcement figure of the system, the one a row gives as power_reinforcement; 0 is a limit too. A system no Power controls has no such figure and is never found by this. No limit when absent."`
	MinPowerUndermining    *int64   `json:"min_power_undermining,omitempty" jsonschema:"Least undermining figure of the system, the one a row gives as power_undermining. A system no Power controls has no such figure and is never found by this. No limit when absent."`
	MaxPowerUndermining    *int64   `json:"max_power_undermining,omitempty" jsonschema:"Greatest undermining figure of the system, the one a row gives as power_undermining; 0 is a limit too. A system no Power controls has no such figure and is never found by this. No limit when absent."`
	MinPopulation          int64    `json:"min_population,omitempty" jsonschema:"Least population. No limit when absent."`
	// The four filters on one station of the system. search.SystemQuery's
	// MatchesStation holds the rule a station counts by; the four texts hold
	// one run of words on it (TestRowFilterTexts). StationService is one
	// service: what several mean in one entry of Spansh's filter is not
	// settled. StationName is resolved by the service.
	StationService      search.StationService `json:"station_service,omitempty" jsonschema:"A service one of the system's stations must offer. One and the same station must meet station_service, station_name, max_station_arrival_ls and station_large_pad_only, as far as they are given. Fleet carriers and on-foot settlements do not count, nor does a station whose type Spansh does not give. Each row then gives matching_station, the nearest such station to the arrival star, and matching_stations, how many there are; find_stations with reference_system_only lists them all."`
	StationName         string                `json:"station_name,omitempty" jsonschema:"The name of one of the system's stations, for example Abraham Lincoln. Matched against Spansh's station names ignoring case; when stations carry the name in more than one spelling, every spelling is searched. An unknown name gets the closest names back. One and the same station must meet station_service, station_name, max_station_arrival_ls and station_large_pad_only, as far as they are given. Fleet carriers and on-foot settlements do not count, nor does a station whose type Spansh does not give. Each row then gives matching_station and matching_stations, as station_service says."`
	MaxStationArrivalLS float64               `json:"max_station_arrival_ls,omitempty" jsonschema:"Greatest distance of one of the system's stations from the arrival star, in light seconds. One and the same station must meet station_service, station_name, max_station_arrival_ls and station_large_pad_only, as far as they are given. Fleet carriers and on-foot settlements do not count, nor does a station whose type Spansh does not give. Each row then gives matching_station and matching_stations, as station_service says. No limit when absent."`
	StationLargePadOnly bool                  `json:"station_large_pad_only,omitempty" jsonschema:"Only systems with a station that has a large landing pad. The search asks by the number of large pads, which Spansh does not give for some stations, such as some megaships, so a system whose only such station is one of them can be missing. One and the same station must meet station_service, station_name, max_station_arrival_ls and station_large_pad_only, as far as they are given. Fleet carriers and on-foot settlements do not count, nor does a station whose type Spansh does not give. Each row then gives matching_station and matching_stations, as station_service says."`
	// PledgeRole and RolePower: the rule of a role is search.SystemInfo's
	// RoleFor, and the texts say it in words. A RolePower that is blank once
	// trimmed is none: with a role, the Power is then the pledged one.
	PledgeRole      search.PledgeRole `json:"pledge_role,omitempty" jsonschema:"Only systems of this role for a pilot pledged to role_power. The server works the role out from Spansh's row by one rule; no data it reads gives the role. reinforcement: a system role_power controls. undermining: a system another Power controls. acquisition: a system in the unoccupied state whose list of Powers holds role_power. A system in the unoccupied state is never of the first two, whatever controlling Power Spansh names for it, as it does for some. Frontier's in-game manual, as players quote it, lets a Power acquire an unoccupied system only inside the control range of one of its Fortified or Stronghold systems, and gives no distance; on 2026-12-11 Spansh's lists fitted the community's figures for that range, 20 ly from a Fortified system and 30 ly from a Stronghold, in every case checked; that is what was seen that day, not a rule the server holds. pledge_role cannot be given with controlling_power, since the role says who controls the system; acquisition cannot be given with power_state or powers; reinforcement and undermining cannot be given with the unoccupied power_state, and power_state and powers narrow them. Without role_power, the Power is the one the game's journal says the player is pledged to."`
	RolePower       string            `json:"role_power,omitempty" jsonschema:"The Power each row's role is for, by its name. The name is matched against Spansh's Power names, ignoring case, spaces and punctuation, for example Jerome Archer. With pledge_role and no role_power, it is the Power the game's journal says the player is pledged to, and that Power's name is then sent to Spansh: for undermining, as the one Power the search leaves out of the Powers it asks for. Given without pledge_role, it marks every row with its role for the Power and leaves no row out."`
	FactionsPresent []string          `json:"factions_present,omitempty" jsonschema:"Minor factions that must all be present in the system, each by its name, for example Mother Gaia. With controlling_faction they may name at most 2 different factions together. At least one of them must meet faction_states, faction_government, faction_allegiance and the influence limits that are given. Each name is matched against Spansh's faction names ignoring case, or, when Spansh's name lookup does not offer it, taken as typed if a system lists a faction named exactly so; an unknown name gets the closest names back; the name is sent to Spansh."`
	// ControllingFaction is blank or absent for none, as Normalize reads it.
	ControllingFaction string `json:"controlling_faction,omitempty" jsonschema:"The minor faction that must control the system, by its name. Without factions_present, it must meet them itself: faction_states, faction_government, faction_allegiance and the influence limits that are given. The name is matched against Spansh's faction names ignoring case, or, when Spansh's name lookup does not offer it, taken as typed if a system lists a faction named exactly so; an unknown name gets the closest names back; the name is sent to Spansh."`
	// FactionsAbsent is never handed to Spansh as a filter: search.Service
	// leaves the systems that hold one out of each page itself.
	FactionsAbsent []string `json:"factions_absent,omitempty" jsonschema:"Minor factions none of which may be present in the system, each by its name. Spansh has no filter for this, so the server leaves such systems out itself, from each page of Spansh's answer: a page can then hold fewer rows than limit, or none, while next_page says the search goes on, and total counts the systems before any was left out. A faction named here may not be named in factions_present or controlling_faction too. Each name is matched against Spansh's faction names ignoring case, or, when Spansh's name lookup does not offer it, taken as typed if a system lists a faction named exactly so; an unknown name gets the closest names back; the name is sent to Spansh."`
	// UpdatedAfter is read by the searches' one rule (readUpdatedAfter),
	// before the domain checks anything.
	UpdatedAfter string `json:"updated_after,omitempty" jsonschema:"Only systems whose record Spansh last updated at or after this time and no later than now, so a record dated in the future is left out. A row gives that time as updated_at. Give a time with its zone, for example 2026-12-09T07:00:00Z, or a date, for example 2026-12-09, read as the start of that day in UTC. A time later than now is refused."`
	// SortBy and the direction beside it. search.SystemQuery's Normalize holds
	// the rule for what is left out.
	SortBy search.SystemOrder `json:"sort_by,omitempty" jsonschema:"The order of the rows. Left out, by distance: nearest first, unless sort_direction is descending. Every order but distance needs sort_direction, and each row then gives in sort_value what it was sorted by. A name that is also a property of the row sorts by that property; the others, such as body_count, region or estimated_scan_value_cr, sort by a figure or word of Spansh's that the row may show nowhere but in sort_value; x_ly, y_ly and z_ly are the system's coordinates. Rows for which Spansh has no value stand last in both directions, as a system no Power controls does under power_control_percent, power_reinforcement and power_undermining. Rows with the same value are nearest first. Words are in the order of Spansh's own words, character by character, capitals before small letters: so security and power_state go by the word and not by how safe or how strongly held a system is. powers goes by the one of the system's Powers that comes first in that order when ascending, and by the one that comes last when descending. updated_at is when Spansh's record was updated, not when a player was there. Keep sort_by and sort_direction the same from page to page: a later page asked with another order skips or repeats rows."`
	sortDirectionArgs
	pageArgs
}

// systemKind is what a system search finds, for the envelope's wording.
var systemKind = searchKind{one: "system", many: "systems"}

// absentLeftOut says what a search with factions_absent leaves out, for the
// hint of its pages.
const absentLeftOut = "that hold a faction named in factions_absent"

// findSystemsOutput is the tool's answer.
type findSystemsOutput struct {
	ReferenceSystem string `json:"reference_system" jsonschema:"The canonical name of the system the search measured distance from."`
	playerLocation
	pledgeOut
	Systems []systemRow `json:"systems" jsonschema:"The systems found, in the order asked for, nearest first when the call asks for none. Empty when nothing matched."`
	unmappedWarnings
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
	Government         string            `json:"government,omitempty" jsonschema:"Spansh's own name for the system's government, so Anarchy for the input's criminal. Absent when Spansh gives none."`
	PrimaryEconomy     string            `json:"primary_economy,omitempty" jsonschema:"Spansh's name for the system's primary economy. Absent when Spansh gives none."`
	Population         int64             `json:"population"`
	ControllingFaction string            `json:"controlling_faction,omitempty" jsonschema:"The minor faction that controls the system. Absent when Spansh gives none."`
	Factions           []factionOut      `json:"factions,omitempty" jsonschema:"The system's factions the search asked about: each one named in factions_present and the one controlling_faction names. When the call names neither, those that meet the faction filters; when it names one, no other faction is listed, though others may meet them, and system_factions lists them all. When more meet them than fit, those whose main state was asked for are kept before those in it only as an active state, then those of more influence. Absent when the search asked about no faction."`
	FactionsOmitted    int               `json:"factions_omitted,omitempty" jsonschema:"How many more of the system's factions meet the faction filters, left out to keep the answer short. Absent when none was left out, and when the call names a faction as present or in control: the others are then not counted."`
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
	// The matching station is shown only for a search that asks about one.
	MatchingStation  *matchingStationOut `json:"matching_station,omitempty" jsonschema:"The station nearest the arrival star of the system's stations that meet every one given of the input's station_service, station_name, max_station_arrival_ls and station_large_pad_only, fleet carriers, on-foot settlements and stations whose type Spansh does not give not counted, as Spansh's record of the system embeds them. Absent when the search gave none of the four."`
	MatchingStations int                 `json:"matching_stations,omitempty" jsonschema:"How many of the system's stations meet every one given of the input's station_service, station_name, max_station_arrival_ls and station_large_pad_only, fleet carriers, on-foot settlements and stations whose type Spansh does not give not counted; find_stations with reference_system_only lists them. Absent when the search gave none of the four."`
	PledgeRole       search.PledgeRole   `json:"pledge_role,omitempty" jsonschema:"The system's role for a pilot pledged to the answer's role_power, worked out by the server from Spansh's row by the rule the input's pledge_role gives: reinforcement, undermining or acquisition. Absent when the system has none of the three for that Power, and when the answer has no role_power."`
	UpdatedAt        string              `json:"updated_at" jsonschema:"When Spansh's record of the system was last reported, in UTC (RFC 3339). It is one time for the whole record: Spansh gives none for the factions alone."`
	AgeHours         *int64              `json:"age_hours,omitempty" jsonschema:"Whole hours since updated_at. Absent when updated_at lies more than five minutes in the future: the age is then unknown."`
	sortValueOut
}

// conflictProgressOut is one Power's entry of a system row's conflict
// progress.
type conflictProgressOut struct {
	Power   string  `json:"power" jsonschema:"Spansh's name for the Power."`
	Percent float64 `json:"percent" jsonschema:"The Power's conflict progress, in percent, to one decimal: Spansh's figure times 100. This and the other Powerplay figures are Spansh's, from the game, and Frontier documents none of them. Community tools read the figure, before it is made a percentage, as a fraction of what taking the system needs."`
}

// matchingStationOut is the station of a system row that answers all the
// search asks of one station, nearest the arrival star.
type matchingStationOut struct {
	Name       string         `json:"name"`
	ArrivalLS  int64          `json:"arrival_ls" jsonschema:"Distance from the arrival star, in light seconds."`
	LargestPad search.PadSize `json:"largest_pad" jsonschema:"small, medium, large or unknown."`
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
var systemQueryFields = with(originArgFields, pageArgFields, updatedAfterFields, sortArgFields, map[string]string{
	"Allegiances":                "allegiance",
	"Securities":                 "security",
	"Governments":                "government",
	"PrimaryEconomies":           "primary_economy",
	"FactionStates":              "faction_states",
	"ControllingPowers":          "controlling_power",
	"Powers":                     "powers",
	"PowerStates":                "power_state",
	"PledgeRole":                 "pledge_role",
	"RolePower":                  rolePowerArg,
	"MinPopulation":              "min_population",
	"StationService":             "station_service",
	"StationName":                "station_name",
	"MaxStationArrivalLS":        "max_station_arrival_ls",
	"StationLargePadOnly":        "station_large_pad_only",
	"FactionGovernments":         "faction_government",
	"FactionAllegiances":         "faction_allegiance",
	"MinFactionInfluencePercent": "min_faction_influence_percent",
	"MaxFactionInfluencePercent": "max_faction_influence_percent",
	"MinPowerControlPercent":     "min_power_control_percent",
	"MaxPowerControlPercent":     "max_power_control_percent",
	"MinPowerReinforcement":      "min_power_reinforcement",
	"MaxPowerReinforcement":      "max_power_reinforcement",
	"MinPowerUndermining":        "min_power_undermining",
	"MaxPowerUndermining":        "max_power_undermining",
	"FactionsPresent":            "factions_present",
	"ControllingFaction":         "controlling_faction",
	"FactionsAbsent":             "factions_absent",
})

// systemWarnings is what find_systems' warnings say that is its own. A note
// of a role's Powerplay states names pledge_role, the argument that sent
// them, and the row property their list fills, power_state. A row's government
// and primary economy are Spansh's own words, so a value the server does not
// map is shown.
var systemWarnings = warningWords{
	subject: "systems with such a value",
	args:    systemQueryFields,
	rows: map[string]string{
		"Allegiances":      rowsShowNo("allegiance"),
		"Securities":       rowsShowNo("security"),
		"Governments":      rowsShowSpanshsWord,
		"PrimaryEconomies": rowsShowSpanshsWord,
		"PowerStates":      rowsShowNo("power_state"),
		"PledgeRole":       rowsShowNo("power_state"),
	},
}

// maxFactionsPresent is the most names factions_present holds: with
// controlling_faction it may name at most search.MaxFactions factions.
var maxFactionsPresent = search.MaxFactions

// maxFactionsAbsent is the most names factions_absent holds.
var maxFactionsAbsent = search.MaxFactionsAbsent

// floorPopulation is the floor of min_population: Normalize reads 0 as no
// limit and rejects a negative, so the least limit worth giving is 1.
var floorPopulation = 1.0

// The ends of the limits on a faction's influence and on the control figures,
// from package search. Normalize refuses a value outside them, so the schema
// and the domain cannot disagree. None has a default: absent is no limit, and
// a given 0 is one.
var (
	minInfluence     = 0.0
	maxInfluence     = float64(search.MaxInfluencePercent)
	minControl       = -float64(search.MaxControlFigure)
	minControlPoints = 0.0
	maxControlFigure = float64(search.MaxControlFigure)
)

// findSystemsDef returns the tool's Def. Every enum list, limit and default
// comes from package search.
func findSystemsDef() toolkit.Def {
	influence := toolkit.Prop{Min: &minInfluence, Max: &maxInfluence}
	control := toolkit.Prop{Min: &minControl, Max: &maxControlFigure}
	points := toolkit.Prop{Min: &minControlPoints, Max: &maxControlFigure}
	return toolkit.Def{
		Name:        findSystemsName,
		Description: findSystemsDescription,
		OpenWorld:   true,
		Props: with(originArgProps(), pageArgProps(), sortArgProps(search.AllSystemOrders()), map[string]toolkit.Prop{
			"allegiance":                    {Enum: strs(search.AllAllegiances())},
			"security":                      {Enum: strs(search.AllSecurities())},
			"government":                    {Enum: strs(search.AllSystemGovernments())},
			"primary_economy":               {Enum: strs(search.AllEconomies())},
			"power_state":                   {Enum: strs(search.AllPowerStates())},
			"pledge_role":                   {Enum: strs(search.AllPledgeRoles())},
			"station_service":               {Enum: strs(search.AllStationServices())},
			"max_station_arrival_ls":        {ExclusiveMin: &floorAboveZero},
			"station_large_pad_only":        {Default: search.SystemQuery{}.StationLargePadOnly},
			"faction_government":            {Enum: strs(search.AllFactionGovernments())},
			"faction_allegiance":            {Enum: strs(search.AllFactionAllegiances())},
			"min_faction_influence_percent": influence,
			"max_faction_influence_percent": influence,
			"min_power_control_percent":     control,
			"max_power_control_percent":     control,
			"min_power_reinforcement":       points,
			"max_power_reinforcement":       points,
			"min_power_undermining":         points,
			"max_power_undermining":         points,
			"min_population":                {Min: &floorPopulation},
			"factions_present":              {MaxItems: &maxFactionsPresent},
			"factions_absent":               {MaxItems: &maxFactionsAbsent},
		}),
	}
}

func addFindSystems(s *mcp.Server, svc Searcher, now func() time.Time, st starts) error {
	return toolkit.Add(s, findSystemsDef(), func(ctx context.Context, in findSystemsInput) (findSystemsOutput, error) {
		// The rules of updated_after come first, and then the domain's
		// rules of the arguments, so a call either refuses, such as a role with what it cannot be given with, reads
		// no journal file: the pledged Power of a commander no line shows
		// as pledged takes every journal file inside the look-back.
		after, err := readUpdatedAfter(in.UpdatedAfter, now())
		if err != nil {
			return findSystemsOutput{}, err
		}
		ref, from, err := checkedStart(ctx, st, systemQuery(in.withStandIns(), after), systemQueryFields, in.ReferenceSystem, referenceArg)
		if err != nil {
			return findSystemsOutput{}, err
		}
		in.ReferenceSystem = ref
		power, role, err := st.resolveRolePower(ctx, in.PledgeRole, in.RolePower)
		if err != nil {
			return findSystemsOutput{}, err
		}
		in.RolePower = power
		p, err := svc.Systems(ctx, systemQuery(in, after))
		if err != nil {
			return findSystemsOutput{}, role.toolError(from, err, systemQueryFields)
		}
		at := now()
		out, err := systemsOutput(in, p, at)
		if err != nil {
			return findSystemsOutput{}, role.toolError(from, err, systemQueryFields)
		}
		out.playerLocation = from.reference(at)
		out.pledgeOut = role.out(p.RolePower)
		return out, nil
	})
}

// withStandIns returns the arguments with a stand-in for each name the
// journal files would give: the reference system when the call names none,
// and the role's Power when the call gives a role and names none.
func (in findSystemsInput) withStandIns() findSystemsInput {
	in.ReferenceSystem = orStandIn(in.ReferenceSystem)
	if in.PledgeRole != "" {
		in.RolePower = orStandIn(in.RolePower)
	}
	return in
}

// systemQuery maps the arguments to the domain query, field by field. Names
// are passed on as the caller wrote them; the service resolves them.
// updatedAfter is the time updated_after was read as, the zero time for none.
func systemQuery(in findSystemsInput, updatedAfter time.Time) search.SystemQuery {
	return search.SystemQuery{
		ReferenceSystem:     in.ReferenceSystem,
		MaxDistanceLY:       in.MaxDistanceLY,
		ReferenceSystemOnly: in.ReferenceSystemOnly,
		Allegiances:         slices.Clone(in.Allegiance),
		Securities:          slices.Clone(in.Security),
		Governments:         slices.Clone(in.Government),
		PrimaryEconomies:    slices.Clone(in.PrimaryEconomy),
		FactionStates:       slices.Clone(in.FactionStates),
		ControllingPowers:   slices.Clone(in.ControllingPower),
		Powers:              slices.Clone(in.Powers),
		PowerStates:         slices.Clone(in.PowerState),
		MinPopulation:       in.MinPopulation,
		StationService:      in.StationService,
		StationName:         in.StationName,
		MaxStationArrivalLS: in.MaxStationArrivalLS,
		StationLargePadOnly: in.StationLargePadOnly,
		PledgeRole:          in.PledgeRole,
		RolePower:           in.RolePower,
		FactionsPresent:     slices.Clone(in.FactionsPresent),
		ControllingFaction:  in.ControllingFaction,
		FactionsAbsent:      slices.Clone(in.FactionsAbsent),
		UpdatedAfter:        updatedAfter,

		FactionGovernments:         slices.Clone(in.FactionGovernment),
		FactionAllegiances:         slices.Clone(in.FactionAllegiance),
		MinFactionInfluencePercent: clonePtr(in.MinFactionInfluencePercent),
		MaxFactionInfluencePercent: clonePtr(in.MaxFactionInfluencePercent),
		MinPowerControlPercent:     clonePtr(in.MinPowerControlPercent),
		MaxPowerControlPercent:     clonePtr(in.MaxPowerControlPercent),
		MinPowerReinforcement:      clonePtr(in.MinPowerReinforcement),
		MaxPowerReinforcement:      clonePtr(in.MaxPowerReinforcement),
		MinPowerUndermining:        clonePtr(in.MinPowerUndermining),
		MaxPowerUndermining:        clonePtr(in.MaxPowerUndermining),

		Sort:  search.SortOrder[search.SystemOrder]{By: in.SortBy, Direction: in.SortDirection},
		Limit: in.Limit,
		Page:  in.Page,
	}
}

// systemsOutput maps a page to the answer, with a warning for each of the
// page's notes. now is the time ages are measured from. Which rules apply is the domain's to say: the query's
// AsksAboutFactions and EveryRowListsAFaction, and the page's Absent. With
// absent factions applied, the page envelope follows the rows Spansh
// returned, by the rule of pageFacts.scanNav; that nothing found has a value to
// sort by is the domain's to say too, and is added to the hint. A row without a faction of a
// query whose every row lists one cannot come from search.Service, which
// verifies every row and keeps every named faction; it is an error.
func systemsOutput(in findSystemsInput, p search.SystemPage, now time.Time) (findSystemsOutput, error) {
	f := pageFacts{
		reference: p.Reference.Name,
		total:     p.Total, totalIsCapped: p.TotalIsCapped,
		page: p.Page, limit: p.Limit,
		rows: len(p.Systems),
	}
	warnings, err := warningsOf(p.Unmapped, systemWarnings)
	if err != nil {
		return findSystemsOutput{}, err
	}
	nav, scanned, dropped := f.scanNav(systemKind, widenSystems(in), p.Absent, absentLeftOut)
	if p.NoSortValueFound {
		nav.Hint = addHint(nav.Hint, noSortValueHint(string(in.SortBy), systemKind))
	}
	out := findSystemsOutput{
		ReferenceSystem:  p.Reference.Name,
		Systems:          make([]systemRow, 0, len(p.Systems)), // never nil: nil encodes as null
		unmappedWarnings: unmappedWarnings{Warnings: warnings},
		systemPageInfo:   systemPageInfo{Total: p.Total, SystemsScanned: scanned, SystemsDropped: dropped, pageNav: nav},
	}
	q := systemQuery(in, time.Time{}) // neither rule reads the time
	factions, mustHave := q.AsksAboutFactions(), q.EveryRowListsAFaction()
	for i, s := range p.Systems {
		if mustHave && len(s.Factions) == 0 {
			return findSystemsOutput{}, fmt.Errorf("searchtools: row %d (%q) of a faction search has no faction", i, s.Name)
		}
		out.Systems = append(out.Systems, systemRowOf(s, in, factions, now))
	}
	return out, nil
}

// systemRowOf maps one system to a row, its government and primary economy in
// Spansh's own words, mapped or not, with its factions when the search
// asked about factions; whether a faction controls the system is the
// domain's to say. Each Powerplay property is shown by its own presence; the
// three figures only when a Power controls the system, and the conflict
// progress only when the source gives it. The matching station and its count
// are shown only for a search that asks about a station, which alone gives a
// row one. What the row was sorted by is shown whenever the source has a value
// for it, also beside the row's own property of the same name. in are the call's arguments, read only for its limits: a figure is
// never rounded across one of them.
func systemRowOf(s search.SystemInfo, in findSystemsInput, factions bool, now time.Time) systemRow {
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
		PledgeRole:         s.PledgeRole,
		UpdatedAt:          timestamp(s.UpdatedAt),
		AgeHours:           ageHours(s.UpdatedAt, now),
		sortValueOut:       sortValueOf(s.SortValue),
	}
	if s.ControllingPower != "" {
		percent := percentBeside(s.PowerControlProgress*100, in.MinPowerControlPercent, in.MaxPowerControlPercent)
		reinforcement, undermining := s.PowerReinforcement, s.PowerUndermining
		row.PowerControlPercent, row.PowerReinforcement, row.PowerUndermining = &percent, &reinforcement, &undermining
	}
	for _, e := range s.ConflictProgress {
		row.ConflictProgress = append(row.ConflictProgress, conflictProgressOut{Power: e.Power, Percent: round1(e.Progress * 100)})
	}
	row.ConflictProgressOmitted = s.ConflictProgressOmitted
	if st := s.MatchingStation; st != nil {
		row.MatchingStation = &matchingStationOut{Name: st.Name, ArrivalLS: arrivalWithin(st.ArrivalLS, in.MaxStationArrivalLS), LargestPad: st.LargestPad}
		row.MatchingStations = s.MatchingStations
	}
	if factions {
		for _, f := range s.Factions {
			row.Factions = append(row.Factions, factionOut{
				Name:             f.Name,
				State:            f.State,
				ActiveStates:     slices.Clone(f.ActiveStates),
				InfluencePercent: percentBeside(f.Influence*100, in.MinFactionInfluencePercent, in.MaxFactionInfluencePercent),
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

// limitNoise is the part of a percentage that is the noise of multiplying a
// fraction by 100: 0.57 times 100 is a little under 57.
const limitNoise = 1e-9

// maxShownDecimals is the most decimals percentBeside tries before it shows a
// percentage as it is.
const maxShownDecimals = 9

// percentBeside is how a percentage is shown beside the limits a call gave on
// it, least and most, each nil for none: to one decimal, or to as many as keep
// it on its own side of each limit. So 69.96 percent is shown as 69.96 where 70
// is the least, whether the row was found by the limit or, as another faction
// of the row, does not meet it, and never as 70.
func percentBeside(v float64, least, most *float64) float64 {
	noise := limitNoise * max(1, math.Abs(v))
	for decimals := 1; decimals <= maxShownDecimals; decimals++ {
		scale := math.Pow10(decimals)
		shown := math.Round(v*scale) / scale
		if (least == nil || (shown >= *least) == (v >= *least-noise)) &&
			(most == nil || (shown <= *most) == (v <= *most+noise)) {
			return shown
		}
	}
	return v
}

// arrivalWithin is how the distance of a matching station from the arrival star
// is shown: in whole light seconds, and never above most, the limit asked for,
// 0 for none, which the station meets.
func arrivalWithin(ls, most float64) int64 {
	if shown := math.Round(ls); most <= 0 || shown <= most {
		return int64(shown)
	}
	return int64(math.Floor(min(ls, most)))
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
	if narrows(in.Government, search.AllSystemGovernments()) {
		widen = append(widen, "allow more governments or leave government out")
	}
	if narrows(in.PrimaryEconomy, search.AllEconomies()) {
		widen = append(widen, "allow more primary_economy values or leave it out")
	}
	if len(in.FactionStates) > 0 {
		widen = append(widen, "allow more faction_states or leave them out")
	}
	widen = append(widen, widenList("faction_government", in.FactionGovernment, search.AllFactionGovernments())...)
	widen = append(widen, widenList("faction_allegiance", in.FactionAllegiance, search.AllFactionAllegiances())...)
	widen = append(widen, widenLimit("lower", "min_faction_influence_percent", in.MinFactionInfluencePercent, minInfluence)...)
	widen = append(widen, widenLimit("raise", "max_faction_influence_percent", in.MaxFactionInfluencePercent, maxInfluence)...)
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
	const highest = search.MaxControlFigure
	widen = append(widen, widenLimit("lower", "min_power_control_percent", in.MinPowerControlPercent, -highest)...)
	widen = append(widen, widenLimit("raise", "max_power_control_percent", in.MaxPowerControlPercent, highest)...)
	widen = append(widen, widenLimit("lower", "min_power_reinforcement", in.MinPowerReinforcement, 0)...)
	widen = append(widen, widenLimit("raise", "max_power_reinforcement", in.MaxPowerReinforcement, highest)...)
	widen = append(widen, widenLimit("lower", "min_power_undermining", in.MinPowerUndermining, 0)...)
	widen = append(widen, widenLimit("raise", "max_power_undermining", in.MaxPowerUndermining, highest)...)
	if in.PledgeRole != "" {
		widen = append(widen, "ask for another pledge_role or leave it out")
	}
	if in.StationService != "" {
		widen = append(widen, "ask for another station_service or leave it out")
	}
	if strings.TrimSpace(in.StationName) != "" {
		widen = append(widen, "leave station_name out")
	}
	if in.MaxStationArrivalLS > 0 {
		widen = append(widen, "raise max_station_arrival_ls or leave it out")
	}
	if in.StationLargePadOnly {
		widen = append(widen, "set station_large_pad_only to false, if a smaller ship will do")
	}
	return append(widen, widenUpdatedAfter(in.UpdatedAfter)...)
}
