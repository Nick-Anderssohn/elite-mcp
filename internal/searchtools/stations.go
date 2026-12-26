package searchtools

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// findStationsName is the tool's name.
const findStationsName = "find_stations"

// findStationsDescription is what the model reads to decide when and how to
// call the tool. Key words come first; it ends with three example calls, the
// second a station found by name, the third from the system the player is
// in.
const findStationsDescription = "Finds Elite Dangerous stations near a reference system that offer given services, " +
	"a material trader or technology broker of a given kind, a large landing pad, a given location, type or government, " +
	"or that prohibit a commodity, nearest first, or a station by its name. " +
	servicesAfterTheUpdate +
	blackMarketsAfterTheUpdate +
	criminalGovernmentSentence +
	sourceName + " lists prohibited goods for only some stations. " +
	"updated_after keeps stations whose record " + sourceName + " updated since a given time. " +
	"Each row gives the station's government and allegiance, each when " + sourceName + " gives one this server knows, " +
	"and, on a planet's surface, the body " + sourceName + " names. " +
	"Fleet carriers and Odyssey on-foot settlements are left out unless include_fleet_carriers or include_settlements is true. " +
	"station_name finds a station by its name, for example to see its services; " +
	"a fleet carrier is found by name only with include_fleet_carriers true, and a settlement only with include_settlements true. " +
	controllingFactionSentences +
	referenceSystemOnlySentence +
	"The data comes from " + sourceName + " and is reported by players, so it can be hours or days old: " +
	"each row gives updated_at and age_hours, and an answer should say how old its data is. " +
	ageUnknownSentence +
	referenceSystemSentence +
	"Results come in pages of at most limit rows; next_page, when present, is the page to ask for next.\n" +
	`Example: {"reference_system": "Sol", "material_trader": ["raw"], "large_pad_only": true}` + "\n" +
	`Example: {"reference_system": "Shinrarta Dezhra", "station_name": "Jameson Memorial", "reference_system_only": true}` + "\n" +
	`Example: {"material_trader": ["raw"], "large_pad_only": true}`

// controllingFactionSentences is what find_stations says of controlling_faction,
// the argument and the property of a row: a search for the stations a named
// minor faction controls sends the name to Spansh; a row names what Spansh
// says controls the station, which need not be a faction of its system; and
// Spansh cannot search stations by the factions present in their system, so
// the way to leave out the systems a faction is in goes through find_systems.
const controllingFactionSentences = "controlling_faction finds the stations a named minor faction controls, and the faction's name is sent to " + sourceName + ". " +
	"A row gives controlling_faction when " + sourceName + " names what controls the station: most often a minor faction, " +
	"and it can be a name that is no faction of the station's system, such as the word FleetCarrier on a fleet carrier. " +
	sourceName + " cannot search stations by the factions present in their system: " +
	"to leave out the systems a faction is in, search find_systems with factions_absent, then find_stations inside a system it returns. "

// servicesAfterTheUpdate is what find_stations says of the services the
// game's update 4.5.0.0 removed and added. It names the removed service in
// English, as the game did, because it is no value of services.
const servicesAfterTheUpdate = "The game's update 4.5.0.0 of December 2026 removed Interstellar Factors, so no service of that name can be asked for. " +
	"record_cleaner is the Record Cleaner, the contact that clears the most serious bounties and a ship's notoriety, " +
	"found only in some systems of medium or high criminal security. "

// blackMarketsAfterTheUpdate is what find_stations says of the black markets
// the game's update 4.5.0.0 made depend on the system. It says nothing of
// which security levels or factions, or of any other service: no source read
// says more.
const blackMarketsAfterTheUpdate = "Since the game's update 4.5.0.0, released on 9 December 2026, where a black market is depends on the system's security level and on the criminal factions in it, " +
	"so a row last updated before that day can list black_market for a station that no longer has one. "

// criminalGovernmentSentence is what find_stations says of the government
// criminal: the game's word since its update 4.5.0.0 for the government that
// Spansh, on its rows and in its filter, and the game's symbol still call
// Anarchy. The schema text of government says it too, with that anarchy is
// no government here.
const criminalGovernmentSentence = "criminal is the government the game has shown as Criminal since its update 4.5.0.0, " +
	"which " + sourceName + " and the game's symbol still call Anarchy. "

// findStationsInput is the tool's arguments: the shared station arguments,
// the settlements switch, the station's name, the services a station must
// offer, and the station's government, type, a commodity it prohibits and
// the time its record was last updated.
type findStationsInput struct {
	stationArgs
	settlementArg
	// StationName's description promises "ignoring case" and no more: the
	// lookup matches whole words, so a name written without its spaces is
	// not found. Every spelling the lookup returns that matches the name is
	// searched (search.Service holds the rule).
	StationName      string                  `json:"station_name,omitempty" jsonschema:"The station's name, for example Jameson Memorial. Matched against Spansh's station names ignoring case; when stations carry the name in more than one spelling, every spelling is searched. An unknown name gets the closest names back."`
	Services         []search.StationService `json:"services,omitempty" jsonschema:"Services the station must offer; it must offer every one."`
	MaterialTrader   []search.MaterialTrader `json:"material_trader,omitempty" jsonschema:"Kinds of material trader; the station must have one of these."`
	TechnologyBroker []search.TechBroker     `json:"technology_broker,omitempty" jsonschema:"Kinds of technology broker; the station must have one of these."`
	// ControllingFaction ends with the words every argument that names a
	// minor faction shares, which find_systems' faction arguments hold too;
	// TestFactionNameTexts holds them to the same words. Blank or absent
	// means any.
	ControllingFaction string `json:"controlling_faction,omitempty" jsonschema:"The minor faction that must control the station, by its name, for example Mother Gaia. The name is matched against Spansh's faction names ignoring case, or, when Spansh's name lookup does not offer it, taken as typed if a system lists a faction named exactly so; an unknown name gets the closest names back; the name is sent to Spansh."`
	// Government's text says what criminalGovernmentSentence says, and
	// that anarchy is no value here.
	Government   []search.Government  `json:"government,omitempty" jsonschema:"Governments of what controls the station, most often a minor faction; it must have one of them. Each is Spansh's name for the government in lower case with _ for a space, but criminal, which Spansh and the game's symbol still call Anarchy and the game has shown as Criminal since its update 4.5.0.0. anarchy is no government here: in find_systems it is the security level of a system with no police. find_systems and system_factions show Spansh's own word for a government, such as Anarchy."`
	StationTypes []search.StationType `json:"station_types,omitempty" jsonschema:"Types of station; the station must be of one of them. Each is Spansh's name for the type, as a row's type gives it, in lower case with _ for a space, for example planetary_port for Planetary Port. Fleet carriers and on-foot settlements are no types here: include_fleet_carriers and include_settlements add them to the types given."`
	// ProhibitedCommodity is passed on as typed; the service resolves it
	// against Spansh's list of prohibited goods.
	ProhibitedCommodity string `json:"prohibited_commodity,omitempty" jsonschema:"A commodity the station must prohibit, by its name, for example Narcotics. It is matched against Spansh's list of prohibited goods, ignoring case, spaces and punctuation; a name the list lacks is refused, and the refusal gives the names to choose from. Spansh lists prohibited goods for only some stations, so a station it leaves out may prohibit the commodity too. A row does not list the goods a station prohibits."`
	// UpdatedAfter is read by the tool's own rules (updatedAfter), before
	// anything else is checked.
	UpdatedAfter string `json:"updated_after,omitempty" jsonschema:"Only stations whose record Spansh last updated at or after this time and no later than now, so a record dated in the future is left out. Give a time with its zone, for example 2026-12-09T07:00:00Z, or a date, for example 2026-12-09, read as the start of that day in UTC. A time later than now is refused."`
}

// findStationsOutput is the tool's answer.
type findStationsOutput struct {
	ReferenceSystem string `json:"reference_system" jsonschema:"The canonical name of the system the search measured distance from."`
	playerLocation
	Stations []stationRow `json:"stations" jsonschema:"The stations found, nearest first. Empty when nothing matched."`
	unmappedWarnings
	pageInfo
}

// stationRow is one station in the answer. It carries names and no ids.
type stationRow struct {
	stationBase
	Services         []search.StationService `json:"services"`
	MaterialTrader   search.MaterialTrader   `json:"material_trader,omitempty" jsonschema:"The kind of material trader. Absent when the station has none."`
	TechnologyBroker search.TechBroker       `json:"technology_broker,omitempty" jsonschema:"The kind of technology broker. Absent when the station has none."`
	// Government, Allegiance and Body are find_stations' own, as
	// ControllingFaction is: the rows of the other station tools share
	// stationBase, which does not carry them.
	Government search.Government `json:"government,omitempty" jsonschema:"The government of what controls the station, most often a minor faction, in the words of the input's government: criminal for what Spansh calls Anarchy. Absent when Spansh gives none, or gives one this server does not know."`
	Allegiance search.Allegiance `json:"allegiance,omitempty" jsonschema:"The allegiance of what controls the station, most often a minor faction, in the words of find_systems' allegiance. Absent when Spansh gives none, as it does for nearly every station of an independent faction, so an absent allegiance does not mean there is none; absent too when Spansh gives one this server does not know."`
	Body       string            `json:"body,omitempty" jsonschema:"The body a station on a planet's surface is on, by Spansh's name for it. Present only when planetary is true and Spansh names the body; Spansh has been seen to name no body for a station in space."`
	// ControllingFaction is find_stations' own: the rows of the market and
	// the ship and module searches do not carry it.
	ControllingFaction string `json:"controlling_faction,omitempty" jsonschema:"What Spansh names as controlling the station: most often a minor faction, and it can be a name that is no faction of the station's system, such as the word FleetCarrier on a fleet carrier. Absent when Spansh gives none."`
	UpdatedAt          string `json:"updated_at" jsonschema:"When Spansh's record of the station was last reported, in UTC (RFC 3339). It is one time for the whole record."`
	AgeHours           *int64 `json:"age_hours,omitempty" jsonschema:"Whole hours since updated_at. Absent when updated_at lies more than five minutes in the future: the age is then unknown."`
}

// stationQueryFields maps each StationQuery field find_stations sets, by its
// Go name, to the property that sets it, for error wording.
var stationQueryFields = with(stationArgFields, map[string]string{
	"StationName":         "station_name",
	"Services":            "services",
	"MaterialTraders":     "material_trader",
	"TechBrokers":         "technology_broker",
	"ControllingFaction":  "controlling_faction",
	"Governments":         "government",
	"StationTypes":        "station_types",
	"ProhibitedCommodity": "prohibited_commodity",
	"UpdatedAfter":        "updated_after",
})

// stationWarnings is what find_stations' warnings say that is its own.
var stationWarnings = warningWords{
	subject: "stations with such a value",
	args:    stationQueryFields,
	rows: map[string]string{
		"Governments":     rowsShowNo("government"),
		"MaterialTraders": rowsShowNo("material_trader"),
		"TechBrokers":     rowsShowNo("technology_broker"),
	},
}

// findStationsDef returns the tool's Def. Every enum list, limit and default
// comes from package search.
func findStationsDef() toolkit.Def {
	return toolkit.Def{
		Name:        findStationsName,
		Description: findStationsDescription,
		OpenWorld:   true,
		Props: with(stationArgProps(), settlementArgProps(), map[string]toolkit.Prop{
			"services":          {Enum: strs(search.AllStationServices())},
			"material_trader":   {Enum: strs(search.AllMaterialTraders())},
			"technology_broker": {Enum: strs(search.AllTechBrokers())},
			"government":        {Enum: strs(search.AllGovernments())},
			"station_types":     {Enum: strs(search.AllStationTypes())},
		}),
	}
}

func addFindStations(s *mcp.Server, svc Searcher, now func() time.Time, st starts) error {
	return toolkit.Add(s, findStationsDef(), func(ctx context.Context, in findStationsInput) (findStationsOutput, error) {
		// The tool's own rules of updated_after come first, and then the
		// domain's rules of the arguments, checked with a stand-in for a
		// system the call did not name: a call either refuses reads no
		// journal file and sends nothing.
		after, err := in.updatedAfter(now())
		if err != nil {
			return findStationsOutput{}, err
		}
		unread := in
		unread.ReferenceSystem = orStandIn(in.ReferenceSystem)
		ref, from, err := checkedStart(ctx, st, stationQuery(unread, after), stationQueryFields, in.ReferenceSystem, referenceArg)
		if err != nil {
			return findStationsOutput{}, err
		}
		in.ReferenceSystem = ref
		p, err := svc.Stations(ctx, stationQuery(in, after))
		if err != nil {
			return findStationsOutput{}, from.toolError(err, stationQueryFields)
		}
		at := now()
		out, err := stationsOutput(in, p, at)
		if err != nil {
			return findStationsOutput{}, from.toolError(err, stationQueryFields)
		}
		out.playerLocation = from.reference(at)
		return out, nil
	})
}

// updatedAfterNotATime and updatedAfterLater are the refusals of the tool's
// own rules of updated_after, each with the value as given.
const (
	updatedAfterNotATime = "The argument updated_after has the value %q, which is not a time this tool reads. " +
		"Give a time with its zone, for example 2026-12-09T07:00:00Z, or a date, for example 2026-12-09, and call again."
	updatedAfterLater = "The argument updated_after has the value %q, which is later than now, so no record can have been updated since. " +
		"Give an earlier time, or leave updated_after out, and call again."
)

// updatedAfter reads updated_after by the tool's own rules, against now, the
// tool's clock: a value blank once trimmed is none, the zero time; any other,
// once trimmed, is an RFC 3339 time with its zone, or a date YYYY-MM-DD, read
// as 00:00:00 UTC of that day, and no later than now. Any other value is
// refused, in the words of updatedAfterNotATime or updatedAfterLater, which
// quote the value as given. The rules are the tool's, as
// find_commodity_markets' check is: the domain keeps UpdatedAfter as given,
// and its window, from UpdatedAfter to its own now, is never sent inverted.
func (in findStationsInput) updatedAfter(now time.Time) (time.Time, error) {
	v := strings.TrimSpace(in.UpdatedAfter)
	if v == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		t, err = time.Parse(time.DateOnly, v)
	}
	if err != nil {
		return time.Time{}, toolkit.UserError(fmt.Sprintf(updatedAfterNotATime, in.UpdatedAfter))
	}
	if t.After(now) {
		return time.Time{}, toolkit.UserError(fmt.Sprintf(updatedAfterLater, in.UpdatedAfter))
	}
	return t, nil
}

// stationQuery maps the arguments to the domain query, field by field, with
// updatedAfter, the time updated_after was read as, the zero time for none.
func stationQuery(in findStationsInput, updatedAfter time.Time) search.StationQuery {
	q := in.stationArgs.query()
	in.settlementArg.apply(&q)
	q.StationName = in.StationName
	q.Services = in.Services
	q.MaterialTraders = in.MaterialTrader
	q.TechBrokers = in.TechnologyBroker
	q.ControllingFaction = in.ControllingFaction
	q.Governments = in.Government
	q.StationTypes = in.StationTypes
	q.ProhibitedCommodity = in.ProhibitedCommodity
	q.UpdatedAfter = updatedAfter
	return q
}

// stationsOutput maps a page to the answer, with a warning for each of the
// page's notes. now is the time ages are measured from.
func stationsOutput(in findStationsInput, p search.StationPage, now time.Time) (findStationsOutput, error) {
	warnings, err := warningsOf(p.Unmapped, stationWarnings)
	if err != nil {
		return findStationsOutput{}, err
	}
	out := findStationsOutput{
		ReferenceSystem:  p.Reference.Name,
		Stations:         make([]stationRow, 0, len(p.Stations)), // never nil: nil encodes as null
		unmappedWarnings: unmappedWarnings{Warnings: warnings},
		pageInfo:         pageInfoOf(p, widenStations(in)),
	}
	for _, st := range p.Stations {
		out.Stations = append(out.Stations, stationRowOf(st, now))
	}
	return out, nil
}

func stationRowOf(st search.Station, now time.Time) stationRow {
	services := make([]search.StationService, len(st.Services)) // never nil
	copy(services, st.Services)
	return stationRow{
		stationBase:        stationBaseOf(st),
		Services:           services,
		MaterialTrader:     st.MaterialTrader,
		TechnologyBroker:   st.TechBroker,
		Government:         st.Government,
		Allegiance:         st.Allegiance,
		Body:               surfaceBody(st),
		ControllingFaction: st.ControllingFaction,
		UpdatedAt:          timestamp(st.UpdatedAt),
		AgeHours:           ageHours(st.UpdatedAt, now),
	}
}

// surfaceBody is the body a row shows: the source's name for the body a
// station on a planet's surface is on, and none for a station in space,
// whatever the source gives.
func surfaceBody(st search.Station) string {
	if !st.Planetary {
		return ""
	}
	return st.Body
}

// widenStations lists what to change to widen a find_stations search that
// found nothing. A blank station name means any station, as Normalize reads
// it, so only a name with text in it is something to leave out; so with a
// controlling faction and a prohibited commodity. A list of governments or
// types that names every value narrows nothing, and is not suggested.
func widenStations(in findStationsInput) []string {
	var own []string
	if strings.TrimSpace(in.StationName) != "" {
		own = append(own, "leave station_name out")
	}
	if strings.TrimSpace(in.ControllingFaction) != "" {
		own = append(own, "leave controlling_faction out")
	}
	if len(in.Services) > 0 {
		own = append(own, "ask for fewer services")
	}
	if narrows(in.MaterialTrader, search.AllMaterialTraders()) {
		own = append(own, "allow more kinds of material_trader")
	}
	if narrows(in.TechnologyBroker, search.AllTechBrokers()) {
		own = append(own, "allow more kinds of technology_broker")
	}
	if narrows(in.Government, search.AllGovernments()) {
		own = append(own, "allow more governments or leave government out")
	}
	if narrows(in.StationTypes, search.AllStationTypes()) {
		own = append(own, "allow more station_types or leave them out")
	}
	if strings.TrimSpace(in.ProhibitedCommodity) != "" {
		own = append(own, "leave prohibited_commodity out")
	}
	if strings.TrimSpace(in.UpdatedAfter) != "" {
		own = append(own, "give an earlier updated_after or leave it out")
	}
	return append(in.stationArgs.widen(own...), in.settlementArg.widen()...)
}
