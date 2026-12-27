package searchtools

import (
	"slices"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// This file is the one definition of the station filters that find_stations,
// find_commodity_markets and find_ships_and_modules share, whatever else each
// asks for. A filter added here appears in the three tools with one name, one
// closed list, one refusal, one hint and one schema text. For each filter it
// holds the argument with its text and what a value means (stationFilterArgs),
// its closed list (stationFilterProps), its name in a refusal and in a warning
// (stationFilterFields, stationFilterWarnings), its mapping to the domain query
// (apply) and its hint for an empty answer (widen). How updated_after is read
// is one rule with the other searches' and stands in updated_after.go.
//
// It holds too what a row of find_commodity_markets or find_ships_and_modules
// was matched on (matchedOut), which a row of find_stations always shows.
//
// carrier_docking_access is the one filter the server applies itself
// (search.StationQuery.CarrierDockingAccesses), so its answer carries counts
// and a hint of its own, which are the page envelope's (pageInfoOf), and widen
// suggests nothing for it.
//
// A sentence here is read in three tools, so it must be true in each: the rows
// of find_commodity_markets and find_ships_and_modules show no services,
// controlling faction or body, and a government, an allegiance or a time of
// record only when the call filters on it, and find_ships_and_modules has no
// include_settlements.

// stationFilterArgs are the shared station filters. A tool that embeds it
// embeds stationArgs too. A zero value means any.
type stationFilterArgs struct {
	// StationName's description promises "ignoring case" and no more: the
	// lookup matches whole words, so a name written without its spaces is
	// not found. Every spelling the lookup returns that matches the name is
	// searched (search.Service holds the rule).
	StationName string `json:"station_name,omitempty" jsonschema:"The station's name, for example Jameson Memorial. Matched against Spansh's station names ignoring case; when stations carry the name in more than one spelling, every spelling is searched. An unknown name gets the closest names back. A fleet carrier or an on-foot settlement is found by its name only in a search that includes them."`
	// Services' text ends with servicesAfterTheUpdate and
	// blackMarketsAfterTheUpdate, word for word: a struct tag takes no
	// constant, so TestSharedStationFilterTexts holds it to them.
	Services         []search.StationService `json:"services,omitempty" jsonschema:"Services the station must offer; it must offer every one. The game's update 4.5.0.0 of December 2026 removed Interstellar Factors, so no service of that name can be asked for. record_cleaner is the Record Cleaner, the contact that clears the most serious bounties and a ship's notoriety, found only in some systems of medium or high criminal security. Since the game's update 4.5.0.0, released on 9 December 2026, where a black market is depends on the system's security level and on the criminal factions in it, so a station whose record Spansh last updated before that day can be listed with black_market though it no longer has one."`
	MaterialTrader   []search.MaterialTrader `json:"material_trader,omitempty" jsonschema:"Kinds of material trader; the station must have one of these."`
	TechnologyBroker []search.TechBroker     `json:"technology_broker,omitempty" jsonschema:"Kinds of technology broker; the station must have one of these."`
	// ControllingFaction ends with the words every argument that names a
	// minor faction shares, which find_systems' faction arguments hold too;
	// TestFactionNameTexts holds them to the same words. Blank or absent
	// means any.
	ControllingFaction string `json:"controlling_faction,omitempty" jsonschema:"The minor faction that must control the station, by its name, for example Mother Gaia. The name is matched against Spansh's faction names ignoring case, or, when Spansh's name lookup does not offer it, taken as typed if a system lists a faction named exactly so; an unknown name gets the closest names back; the name is sent to Spansh."`
	// Government's text says what criminalGovernmentSentence says, and
	// that anarchy is no value here.
	Government []search.Government `json:"government,omitempty" jsonschema:"Governments of what controls the station, most often a minor faction; it must have one of them. Each is Spansh's name for the government in lower case with _ for a space, but criminal, which Spansh and the game's symbol still call Anarchy and the game has shown as Criminal since its update 4.5.0.0. anarchy is no government here: in find_systems it is the security level of a system with no police. find_systems and system_factions show Spansh's own word for a government, such as Anarchy."`
	// Allegiance's text says what independent finds, since Spansh gives no
	// allegiance to more than the stations of independent factions, and that
	// it is given alone: the domain refuses it beside another
	// (search.ProblemOnlyAlone).
	Allegiance []search.Allegiance `json:"allegiance,omitempty" jsonschema:"Allegiances of what controls the station, any of these. independent finds the stations Spansh gives no allegiance: nearly every station of an independent faction, but construction sites, engineers' bases, prison ships and fleet carriers have none either and can be among the rows. independent is given alone; for it and another allegiance, search twice. A row it finds shows no allegiance."`
	// BodyName is resolved by the service, which looks the name up.
	BodyName string `json:"body_name,omitempty" jsonschema:"The body the station stands on, by its full name, for example Mercury. Matched against Spansh's body names ignoring case; an unknown name gets the closest names back. Spansh names no body for a station in space, so this finds stations on a surface alone."`
	// StationTypes' text names include_settlements as a switch only some of
	// the tools have.
	StationTypes []search.StationType `json:"station_types,omitempty" jsonschema:"Types of station; the station must be of one of them. Each is Spansh's name for the type, as a row's type gives it, in lower case with _ for a space, for example planetary_port for Planetary Port. Fleet carriers and on-foot settlements are no types here: include_fleet_carriers adds carriers to the types given, and include_settlements, in the tools that have it, adds settlements."`
	// ProhibitedCommodity is passed on as typed; the service resolves it
	// against Spansh's list of prohibited goods.
	ProhibitedCommodity string `json:"prohibited_commodity,omitempty" jsonschema:"A commodity the station must prohibit, by its name, for example Narcotics. It is matched against Spansh's list of prohibited goods, ignoring case, spaces and punctuation; a name the list lacks is refused, and the refusal gives the names to choose from. Spansh lists prohibited goods for only some stations, so a station it leaves out may prohibit the commodity too. A row does not list the goods a station prohibits."`
	// UpdatedAfter is read by the tools' own rules (readUpdatedAfter),
	// before the domain checks anything.
	UpdatedAfter string `json:"updated_after,omitempty" jsonschema:"Only stations whose record Spansh last updated at or after this time and no later than now, so a record dated in the future is left out. It is the time of the station's whole record, which a row of find_stations gives as updated_at; the age of its market, shipyard or outfitting data is max_age_days', in the tools that have it. Give a time with its zone, for example 2026-12-09T07:00:00Z, or a date, for example 2026-12-09, read as the start of that day in UTC. A time later than now is refused."`
	// CarrierDockingAccess is in the words of a row's property of the same
	// name (stationBase). The domain refuses it without
	// include_fleet_carriers and leaves the other carriers out itself.
	CarrierDockingAccess []search.CarrierDockingAccess `json:"carrier_docking_access,omitempty" jsonschema:"Docking accesses, in the words of a row's carrier_docking_access; a fleet carrier must have one of them. It narrows the fleet carriers alone, every other station stays, and it needs include_fleet_carriers true. A carrier of unknown access is kept only when unknown is given. The server leaves the other carriers out itself, after Spansh has answered, so a page can hold fewer rows than limit, or none, and still have a next_page; stations_scanned and stations_dropped say how many stations the page looked at and left out."`
}

// servicesAfterTheUpdate is what the text of services and the description of
// find_stations say of the services the game's update 4.5.0.0 removed and
// added. It names the removed service in English, as the game did, because it
// is no value of services.
const servicesAfterTheUpdate = "The game's update 4.5.0.0 of December 2026 removed Interstellar Factors, so no service of that name can be asked for. " +
	"record_cleaner is the Record Cleaner, the contact that clears the most serious bounties and a ship's notoriety, " +
	"found only in some systems of medium or high criminal security. "

// blackMarketsAfterTheUpdate is what the text of services and the description
// of find_stations say of the black markets the game's update 4.5.0.0 made
// depend on the system. It speaks of the station's record and of no row, since
// a row may list no services. It says nothing of which security levels or
// factions, or of any other service: no source read says more.
const blackMarketsAfterTheUpdate = "Since the game's update 4.5.0.0, released on 9 December 2026, where a black market is depends on the system's security level and on the criminal factions in it, " +
	"so a station whose record " + sourceName + " last updated before that day can be listed with black_market though it no longer has one. "

// stationFiltersSentence is what the descriptions of find_commodity_markets
// and find_ships_and_modules say of the shared filters, directly before the
// sentence on fleet carriers. Their rows show no services, and the other two
// only when the call filters on them, so it sends a question about them to the
// tool whose rows show them all.
const stationFiltersSentence = "The station filters, such as services, government and material_trader, must hold together with the rest; " +
	"find_stations with station_name shows all three for a station. "

// carrierAccessSentence is what the descriptions of the three tools say of who
// may dock at a fleet carrier, directly after the sentence that says fleet
// carriers are left out unless include_fleet_carriers is true. station_market,
// which has no such argument, has a sentence of its own.
const carrierAccessSentence = "A fleet carrier's row says who may dock in carrier_docking_access; unknown there does not mean open. " +
	"The argument of that name narrows the fleet carriers alone. "

// stationFilterFields maps each StationQuery field the shared filters set, by
// its Go name, to the property that sets it, for the wording of errors and
// warnings.
var stationFilterFields = with(updatedAfterFields, map[string]string{
	"StationName":            "station_name",
	"Services":               "services",
	"MaterialTraders":        "material_trader",
	"TechBrokers":            "technology_broker",
	"ControllingFaction":     "controlling_faction",
	"Governments":            "government",
	"Allegiances":            "allegiance",
	"BodyName":               "body_name",
	"StationTypes":           "station_types",
	"ProhibitedCommodity":    "prohibited_commodity",
	"CarrierDockingAccesses": "carrier_docking_access",
})

// stationFilterProps returns the schema refinements of stationFilterArgs.
// Every closed list comes from package search.
func stationFilterProps() map[string]toolkit.Prop {
	return map[string]toolkit.Prop{
		"services":               {Enum: strs(search.AllStationServices())},
		"material_trader":        {Enum: strs(search.AllMaterialTraders())},
		"technology_broker":      {Enum: strs(search.AllTechBrokers())},
		"government":             {Enum: strs(search.AllGovernments())},
		"allegiance":             {Enum: strs(search.AllStationAllegiances())},
		"station_types":          {Enum: strs(search.AllStationTypes())},
		"carrier_docking_access": {Enum: strs(search.AllCarrierDockingAccesses())},
	}
}

// apply sets the filters in q, field by field. updatedAfter is the time
// updated_after was read as, the zero time for none.
func (f stationFilterArgs) apply(q *search.StationQuery, updatedAfter time.Time) {
	q.StationName = f.StationName
	q.Services = f.Services
	q.MaterialTraders = f.MaterialTrader
	q.TechBrokers = f.TechnologyBroker
	q.ControllingFaction = f.ControllingFaction
	q.Governments = f.Government
	q.Allegiances = f.Allegiance
	q.BodyName = f.BodyName
	q.StationTypes = f.StationTypes
	q.ProhibitedCommodity = f.ProhibitedCommodity
	q.UpdatedAfter = updatedAfter
	q.CarrierDockingAccesses = f.CarrierDockingAccess
}

// widen lists what to change in the filters to widen a search that found
// nothing, only for a filter the call gave. A blank name or time is none, as
// the domain and readUpdatedAfter read it, and a list of traders, brokers,
// governments or types that names every value narrows nothing: neither is
// suggested. allegiance always narrows, since no list of it holds every value
// (widenStationAllegiance). Nothing is ever suggested for
// carrier_docking_access: widen is read only for a page that looked at no
// station, from which it left nothing out.
func (f stationFilterArgs) widen() []string {
	var widen []string
	if strings.TrimSpace(f.StationName) != "" {
		widen = append(widen, "leave station_name out")
	}
	if strings.TrimSpace(f.ControllingFaction) != "" {
		widen = append(widen, "leave controlling_faction out")
	}
	if len(f.Services) > 0 {
		widen = append(widen, "ask for fewer services")
	}
	if narrows(f.MaterialTrader, search.AllMaterialTraders()) {
		widen = append(widen, "allow more kinds of material_trader")
	}
	if narrows(f.TechnologyBroker, search.AllTechBrokers()) {
		widen = append(widen, "allow more kinds of technology_broker")
	}
	if narrows(f.Government, search.AllGovernments()) {
		widen = append(widen, "allow more governments or leave government out")
	}
	widen = append(widen, widenStationAllegiance(f.Allegiance)...)
	if strings.TrimSpace(f.BodyName) != "" {
		widen = append(widen, "leave body_name out")
	}
	if narrows(f.StationTypes, search.AllStationTypes()) {
		widen = append(widen, "allow more station_types or leave them out")
	}
	if strings.TrimSpace(f.ProhibitedCommodity) != "" {
		widen = append(widen, "leave prohibited_commodity out")
	}
	return append(widen, widenUpdatedAfter(f.UpdatedAfter)...)
}

// widenStationAllegiance is what a hint suggests for the allegiances asked
// for. More values are suggested only when one can be added: independent is
// given alone, and a call with all the others has none left. Leaving
// allegiance out widens every search with one.
func widenStationAllegiance(asked []search.Allegiance) []string {
	if len(asked) == 0 {
		return nil
	}
	others := slices.DeleteFunc(search.AllStationAllegiances(), func(a search.Allegiance) bool { return a == search.AllegianceIndependent })
	if slices.Contains(asked, search.AllegianceIndependent) || !narrows(asked, others) {
		return []string{"leave allegiance out"}
	}
	return []string{"allow more allegiance values or leave allegiance out"}
}

// matchedOut is what a row of find_commodity_markets or find_ships_and_modules
// shows of what the call's filters matched it on, each property only when the
// call filters on it. The request leaves each open, since the filter takes any
// of several values or any later time. A row of find_stations has properties of
// the same names, which are always there, so these stand neither in its row nor
// in stationBase, which is station_market's too.
//
// Each text says first when the property is given and then has the words of the
// same property of stationRow, which TestMatchedOnTexts holds it to.
type matchedOut struct {
	Government       search.Government     `json:"government,omitempty" jsonschema:"Given only when the call gives government. The government of what controls the station, most often a minor faction, in the words of the input's government: criminal for what Spansh calls Anarchy. Absent when Spansh gives none, or gives one this server does not know."`
	Allegiance       search.Allegiance     `json:"allegiance,omitempty" jsonschema:"Given only when the call gives allegiance. The allegiance of what controls the station, most often a minor faction, in the words of find_systems' allegiance. Absent when Spansh gives none, as it does for nearly every station of an independent faction, so an absent allegiance does not mean there is none; absent too when Spansh gives one this server does not know."`
	MaterialTrader   search.MaterialTrader `json:"material_trader,omitempty" jsonschema:"Given only when the call gives material_trader. The kind of material trader. Absent when the station has none."`
	TechnologyBroker search.TechBroker     `json:"technology_broker,omitempty" jsonschema:"Given only when the call gives technology_broker. The kind of technology broker. Absent when the station has none."`
	UpdatedAt        string                `json:"updated_at,omitempty" jsonschema:"Given only when the call gives updated_after. When Spansh's record of the station was last reported, in UTC (RFC 3339). It is one time for the whole record."`
}

// matchedOn returns what a row for st shows of what f matched it on. A list of
// every value is a filter, since it leaves out the stations with none; an empty
// list and a blank updated_after are none, as the domain and readUpdatedAfter
// read them.
func (f stationFilterArgs) matchedOn(st search.Station) matchedOut {
	var out matchedOut
	if len(f.Government) > 0 {
		out.Government = st.Government
	}
	if len(f.Allegiance) > 0 {
		out.Allegiance = st.Allegiance
	}
	if len(f.MaterialTrader) > 0 {
		out.MaterialTrader = st.MaterialTrader
	}
	if len(f.TechnologyBroker) > 0 {
		out.TechnologyBroker = st.TechBroker
	}
	if strings.TrimSpace(f.UpdatedAfter) != "" {
		out.UpdatedAt = timestamp(st.UpdatedAt)
	}
	return out
}

// coveredStationFilters are the query fields of the shared filters whose list
// of the source's a page's notes can speak of (search.UnmappedNote).
var coveredStationFilters = []string{"Governments", "MaterialTraders", "TechBrokers"}

// stationFilterWarnings returns what the warnings of a tool with the shared
// filters say that is its own. args is the tool's map of query fields. Every
// tool's row has a property for each of these filters, at least when the call
// filters on it, and leaves it out for a value the server does not map.
func stationFilterWarnings(args map[string]string) warningWords {
	w := warningWords{subject: "stations with such a value", args: args, rows: map[string]string{}}
	for _, field := range coveredStationFilters {
		w.rows[field] = rowsShowNo(stationFilterFields[field])
	}
	return w
}
