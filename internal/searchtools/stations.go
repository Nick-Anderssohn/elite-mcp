package searchtools

import (
	"context"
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
	carrierAccessSentence +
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

// criminalGovernmentSentence is what find_stations says of the government
// criminal: the game's word since its update 4.5.0.0 for the government that
// Spansh, on its rows and in its filter, and the game's symbol still call
// Anarchy. The schema text of government says it too, with that anarchy is
// no government here.
const criminalGovernmentSentence = "criminal is the government the game has shown as Criminal since its update 4.5.0.0, " +
	"which " + sourceName + " and the game's symbol still call Anarchy. "

// findStationsInput is the tool's arguments: the shared station arguments,
// the settlements switch, the shared station filters and, its own, the
// station's name.
type findStationsInput struct {
	stationArgs
	settlementArg
	stationFilterArgs
	// StationName's description promises "ignoring case" and no more: the
	// lookup matches whole words, so a name written without its spaces is
	// not found. Every spelling the lookup returns that matches the name is
	// searched (search.Service holds the rule).
	StationName string `json:"station_name,omitempty" jsonschema:"The station's name, for example Jameson Memorial. Matched against Spansh's station names ignoring case; when stations carry the name in more than one spelling, every spelling is searched. An unknown name gets the closest names back."`
}

// findStationsOutput is the tool's answer.
type findStationsOutput struct {
	ReferenceSystem string `json:"reference_system" jsonschema:"The canonical name of the system the search measured distance from."`
	playerLocation
	Stations []stationRow `json:"stations" jsonschema:"The stations found, nearest first. Empty when nothing matched, or when carrier_docking_access left out every station of the page."`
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
var stationQueryFields = with(stationArgFields, stationFilterFields, map[string]string{
	"StationName": "station_name",
})

// stationWarnings is what find_stations' warnings say that is its own: a row
// has a property for each covered filter, and leaves it out for a value the
// server does not map.
var stationWarnings = stationFilterWarnings(stationQueryFields, rowsShowNo)

// findStationsDef returns the tool's Def. Every enum list, limit and default
// comes from package search.
func findStationsDef() toolkit.Def {
	return toolkit.Def{
		Name:        findStationsName,
		Description: findStationsDescription,
		OpenWorld:   true,
		Props:       with(stationArgProps(), settlementArgProps(), stationFilterProps()),
	}
}

func addFindStations(s *mcp.Server, svc Searcher, now func() time.Time, st starts) error {
	return toolkit.Add(s, findStationsDef(), func(ctx context.Context, in findStationsInput) (findStationsOutput, error) {
		// The tools' own rules of updated_after come first, and then the
		// domain's rules of the arguments, checked with a stand-in for a
		// system the call did not name: a call either refuses reads no
		// journal file and sends nothing.
		after, err := readUpdatedAfter(in.UpdatedAfter, now())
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

// stationQuery maps the arguments to the domain query, field by field, with
// updatedAfter, the time updated_after was read as, the zero time for none.
func stationQuery(in findStationsInput, updatedAfter time.Time) search.StationQuery {
	q := in.stationArgs.query()
	in.settlementArg.apply(&q)
	in.stationFilterArgs.apply(&q, updatedAfter)
	q.StationName = in.StationName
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
// it, so only a name with text in it is something to leave out.
func widenStations(in findStationsInput) []string {
	var own []string
	if strings.TrimSpace(in.StationName) != "" {
		own = append(own, "leave station_name out")
	}
	own = append(own, in.stationFilterArgs.widen()...)
	return append(in.stationArgs.widen(own...), in.settlementArg.widen()...)
}
