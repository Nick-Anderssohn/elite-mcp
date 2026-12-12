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
	"a material trader or technology broker of a given kind, a large landing pad, or a given location, nearest first, " +
	"or a station by its name. " +
	servicesAfterTheUpdate +
	blackMarketsAfterTheUpdate +
	"Fleet carriers and Odyssey on-foot settlements are left out unless include_fleet_carriers or include_settlements is true. " +
	"station_name finds a station by its name, for example to see its services; " +
	"a fleet carrier is found by name only with include_fleet_carriers true, and a settlement only with include_settlements true. " +
	controllingFactionSentences +
	referenceSystemOnlySentence +
	"The data comes from " + sourceName + " and is reported by players, so it can be hours or days old: " +
	"each row gives updated_at and age_hours, and an answer should say how old its data is. " +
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

// findStationsInput is the tool's arguments: the shared station arguments,
// the settlements switch, the station's name, and the services a station
// must offer.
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
}

// findStationsOutput is the tool's answer.
type findStationsOutput struct {
	ReferenceSystem string `json:"reference_system" jsonschema:"The canonical name of the system the search measured distance from."`
	playerLocation
	Stations []stationRow `json:"stations" jsonschema:"The stations found, nearest first. Empty when nothing matched."`
	pageInfo
}

// stationRow is one station in the answer. It carries names and no ids.
type stationRow struct {
	stationBase
	Services         []search.StationService `json:"services"`
	MaterialTrader   search.MaterialTrader   `json:"material_trader,omitempty" jsonschema:"The kind of material trader. Absent when the station has none."`
	TechnologyBroker search.TechBroker       `json:"technology_broker,omitempty" jsonschema:"The kind of technology broker. Absent when the station has none."`
	// ControllingFaction is find_stations' own: the rows of the market and
	// the ship and module searches do not carry it.
	ControllingFaction string `json:"controlling_faction,omitempty" jsonschema:"What Spansh names as controlling the station: most often a minor faction, and it can be a name that is no faction of the station's system, such as the word FleetCarrier on a fleet carrier. Absent when Spansh gives none."`
	UpdatedAt          string `json:"updated_at" jsonschema:"When Spansh's record of the station was last reported, in UTC (RFC 3339). It is one time for the whole record."`
	AgeHours           int64  `json:"age_hours" jsonschema:"Whole hours since updated_at."`
}

// stationQueryFields maps each StationQuery field find_stations sets, by its
// Go name, to the property that sets it, for error wording.
var stationQueryFields = with(stationArgFields, map[string]string{
	"StationName":        "station_name",
	"Services":           "services",
	"MaterialTraders":    "material_trader",
	"TechBrokers":        "technology_broker",
	"ControllingFaction": "controlling_faction",
})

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
		}),
	}
}

func addFindStations(s *mcp.Server, svc Searcher, now func() time.Time, st starts) error {
	return toolkit.Add(s, findStationsDef(), func(ctx context.Context, in findStationsInput) (findStationsOutput, error) {
		unread := in
		unread.ReferenceSystem = orStandIn(in.ReferenceSystem)
		ref, from, err := checkedStart(ctx, st, stationQuery(unread), stationQueryFields, in.ReferenceSystem, referenceArg)
		if err != nil {
			return findStationsOutput{}, err
		}
		in.ReferenceSystem = ref
		p, err := svc.Stations(ctx, stationQuery(in))
		if err != nil {
			return findStationsOutput{}, from.toolError(err, stationQueryFields)
		}
		at := now()
		out := stationsOutput(in, p, at)
		out.playerLocation = from.reference(at)
		return out, nil
	})
}

// stationQuery maps the arguments to the domain query, field by field.
func stationQuery(in findStationsInput) search.StationQuery {
	q := in.stationArgs.query()
	in.settlementArg.apply(&q)
	q.StationName = in.StationName
	q.Services = in.Services
	q.MaterialTraders = in.MaterialTrader
	q.TechBrokers = in.TechnologyBroker
	q.ControllingFaction = in.ControllingFaction
	return q
}

// stationsOutput maps a page to the answer. now is the time ages are
// measured from.
func stationsOutput(in findStationsInput, p search.StationPage, now time.Time) findStationsOutput {
	out := findStationsOutput{
		ReferenceSystem: p.Reference.Name,
		Stations:        make([]stationRow, 0, len(p.Stations)), // never nil: nil encodes as null
		pageInfo:        pageInfoOf(p, widenStations(in)),
	}
	for _, st := range p.Stations {
		out.Stations = append(out.Stations, stationRowOf(st, now))
	}
	return out
}

func stationRowOf(st search.Station, now time.Time) stationRow {
	services := make([]search.StationService, len(st.Services)) // never nil
	copy(services, st.Services)
	return stationRow{
		stationBase:        stationBaseOf(st),
		Services:           services,
		MaterialTrader:     st.MaterialTrader,
		TechnologyBroker:   st.TechBroker,
		ControllingFaction: st.ControllingFaction,
		UpdatedAt:          timestamp(st.UpdatedAt),
		AgeHours:           ageHours(st.UpdatedAt, now),
	}
}

// widenStations lists what to change to widen a find_stations search that
// found nothing. A blank station name means any station, as Normalize reads
// it, so only a name with text in it is something to leave out; so with a
// controlling faction.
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
	return append(in.stationArgs.widen(own...), in.settlementArg.widen()...)
}
