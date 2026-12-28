package spansh

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/upstream"
)

// The paths of the requests this package makes, below the base URL. Each
// kind of search has its own value lists, under its own path.
const (
	systemLookupPath       = "/api/search/systems"         // GET ?q=<name>
	stationFieldValuesPath = "/api/stations/field_values/" // GET <field>
	stationSearchPath      = "/api/stations/search"        // POST
	bodyFieldValuesPath    = "/api/bodies/field_values/"   // GET <field>
	bodySearchPath         = "/api/bodies/search"          // POST
	systemFieldValuesPath  = "/api/systems/field_values/"  // GET <field>
	systemSearchPath       = "/api/systems/search"         // POST

	// stationNameLookupPath sits among the station value lists but is not
	// one: it answers a name with the names of stations like it.
	stationNameLookupPath = stationFieldValuesPath + "name" // GET ?q=<name>
	// factionNameLookupPath sits among the system value lists but is not
	// one: it answers a name with the names of minor factions like it.
	factionNameLookupPath = systemFieldValuesPath + "minor_faction_presences/name" // GET ?q=<name>
	// bodyNameLookupPath sits among the body value lists but is not one: it
	// answers a name with the bodies of names like it.
	bodyNameLookupPath = bodyFieldValuesPath + "name" // GET ?q=<name>
)

// listField is one list of values Spansh keeps for a field of one kind of
// search, which this package checks values against before it writes them
// into a request. The list is fetched from dir+name. A simple list holds its
// values as {"values": [...]}. A combined list holds one list per key, as
// {"values": {"name": [...], "class": [...]}}, and key says which of them
// this is.
type listField struct {
	dir     string // the path of the search kind's value lists, such as stationFieldValuesPath
	name    string // the field, as in the value list's path and in a filter
	key     string // in a combined list, the key of these values; "" for a simple list
	numbers bool   // the values are whole numbers, kept as their decimal text
}

// The value lists a station search needs.
var (
	fieldType             = listField{dir: stationFieldValuesPath, name: "type"}
	fieldServices         = listField{dir: stationFieldValuesPath, name: "services", key: "name"}
	fieldMaterialTrader   = listField{dir: stationFieldValuesPath, name: "material_trader"}
	fieldTechnologyBroker = listField{dir: stationFieldValuesPath, name: "technology_broker"}
	fieldMarket           = listField{dir: stationFieldValuesPath, name: "market"}               // the commodity names
	fieldShips            = listField{dir: stationFieldValuesPath, name: "ships", key: "name"}   // the ship names
	fieldModules          = listField{dir: stationFieldValuesPath, name: "modules", key: "name"} // the module names
	fieldModuleClass      = listField{dir: stationFieldValuesPath, name: "modules", key: "class", numbers: true}
	fieldModuleRating     = listField{dir: stationFieldValuesPath, name: "modules", key: "rating"}
	// fieldGovernment is the governments of what controls a station;
	// fieldProhibitedCommodities the goods Spansh lists stations as
	// prohibiting, the name key of a combined list whose other keys it has
	// sent empty.
	fieldGovernment            = listField{dir: stationFieldValuesPath, name: "government"}
	fieldProhibitedCommodities = listField{dir: stationFieldValuesPath, name: "prohibited_commodities", key: "name"}
	// fieldStationAllegiance is the allegiances of what controls a station, a
	// list of its own beside the systems' (fieldAllegiance). It holds one word
	// the domain does not know, Frontline Solutions, and Independent, which
	// two stations have and which is not what search.AllegianceIndependent
	// asks for.
	fieldStationAllegiance = listField{dir: stationFieldValuesPath, name: "allegiance"}
	// fieldEconomies is the economies a station can have a share of.
	fieldEconomies = listField{dir: stationFieldValuesPath, name: "economies"}
)

// The value lists a body search and a star search need. Spansh's signals
// list holds the surface signal kinds and also every ring hotspot mineral;
// ring_signals holds the hotspot minerals alone, and is the one their names
// come from. The subtype list holds the star subtypes as well as the planet
// ones; the type list holds Planet and Star. The volcanism list names each
// strength of a kind on its own, and holds No volcanism; the atmosphere list
// holds No atmosphere, which is every star's. system_power_state and
// system_controlling_power are the lists of the two keys a body record
// carries of its system's Powerplay: the states, and the Powers, which
// have been the same twelve names as the systems search's
// controlling_power list, the one the Power vocabulary is read from.
// genuses is the genera of organic life Spansh lists for bodies, by its own
// names (see genusNames).
var (
	fieldMaterials   = listField{dir: bodyFieldValuesPath, name: "materials"}      // the raw material names
	fieldSignals     = listField{dir: bodyFieldValuesPath, name: "signals"}        // the surface signal kinds
	fieldRingSignals = listField{dir: bodyFieldValuesPath, name: "ring_signals"}   // the hotspot minerals
	fieldRings       = listField{dir: bodyFieldValuesPath, name: "rings"}          // the ring types
	fieldSubtype     = listField{dir: bodyFieldValuesPath, name: "subtype"}        // the body subtypes
	fieldBodyType    = listField{dir: bodyFieldValuesPath, name: "type"}           // the body types
	fieldVolcanism   = listField{dir: bodyFieldValuesPath, name: "volcanism_type"} // the kinds of volcanism
	fieldAtmosphere  = listField{dir: bodyFieldValuesPath, name: "atmosphere"}     // the kinds of atmosphere

	fieldSystemPowerState       = listField{dir: bodyFieldValuesPath, name: "system_power_state"}       // the Powerplay states of a body's system
	fieldSystemControllingPower = listField{dir: bodyFieldValuesPath, name: "system_controlling_power"} // the Powers that control a body's system

	fieldGenuses = listField{dir: bodyFieldValuesPath, name: "genuses"} // the genera of organic life

	fieldSpectralClass   = listField{dir: bodyFieldValuesPath, name: "spectral_class"}   // the stars' spectral classes, such as M5
	fieldLuminosityClass = listField{dir: bodyFieldValuesPath, name: "luminosity_class"} // the stars' luminosity classes, such as Va

	fieldAtmosphereComposition = listField{dir: bodyFieldValuesPath, name: "atmosphere_composition"} // the gases of an atmosphere
	fieldSolidComposition      = listField{dir: bodyFieldValuesPath, name: "solid_composition"}      // the parts of a solid body
)

// The value lists a system search needs. A value of Spansh's security list
// that no Security maps to is never sent, and a row holding one decodes with
// no security. minor_faction_presences is a combined list: its states,
// governments and allegiances of a faction are read, and its name key, which
// is empty, is not. power is the list of the field that holds a system's whole
// list of Powers; it has held the same twelve names as controlling_power,
// which the Power vocabulary is read from. stations is a combined list of the
// stations a system record embeds: its type key has held the same types as the
// station search's type list, and its services key the services spelled as the
// station search's services list; its other keys are not read. government is
// the systems' own list: it has held 13 of the 16 values of the station
// search's list of the same name (fieldGovernment), which is fetched from
// another path.
var (
	fieldAllegiance        = listField{dir: systemFieldValuesPath, name: "allegiance"}
	fieldSecurity          = listField{dir: systemFieldValuesPath, name: "security"}
	fieldPowerState        = listField{dir: systemFieldValuesPath, name: "power_state"}
	fieldControllingPower  = listField{dir: systemFieldValuesPath, name: "controlling_power"}                          // the Power names
	fieldPower             = listField{dir: systemFieldValuesPath, name: "power"}                                      // the Power names of a system's list
	fieldFactionStates     = listField{dir: systemFieldValuesPath, name: "minor_faction_presences", key: "state"}      // the faction states
	fieldFactionGovernment = listField{dir: systemFieldValuesPath, name: "minor_faction_presences", key: "government"} // the governments of a faction
	fieldFactionAllegiance = listField{dir: systemFieldValuesPath, name: "minor_faction_presences", key: "allegiance"} // the allegiances of a faction
	fieldStationTypes      = listField{dir: systemFieldValuesPath, name: "stations", key: "type"}                      // the types of a system's stations
	fieldStationServices   = listField{dir: systemFieldValuesPath, name: "stations", key: "services"}                  // the services of a system's stations
	fieldSystemGovernment  = listField{dir: systemFieldValuesPath, name: "government"}                                 // the governments of a system
	fieldPrimaryEconomy    = listField{dir: systemFieldValuesPath, name: "primary_economy"}
)

// listFields is every value list this package reads. The lists that share a
// path come from one answer, fetched once.
var listFields = []listField{
	fieldType, fieldServices, fieldMaterialTrader, fieldTechnologyBroker, fieldMarket,
	fieldShips, fieldModules, fieldModuleClass, fieldModuleRating, fieldGovernment, fieldProhibitedCommodities,
	fieldStationAllegiance, fieldEconomies,
	fieldMaterials, fieldSignals, fieldRingSignals, fieldRings, fieldSubtype, fieldBodyType,
	fieldVolcanism, fieldAtmosphere, fieldSystemPowerState, fieldSystemControllingPower, fieldGenuses,
	fieldSpectralClass, fieldLuminosityClass, fieldAtmosphereComposition, fieldSolidComposition,
	fieldAllegiance, fieldSecurity, fieldPowerState, fieldControllingPower, fieldPower, fieldFactionStates,
	fieldFactionGovernment, fieldFactionAllegiance,
	fieldStationTypes, fieldStationServices, fieldSystemGovernment, fieldPrimaryEconomy,
}

// path is where the list is fetched from, below the base URL. It is also
// the key the list is kept under.
func (f listField) path() string { return f.dir + f.name }

// fieldsAt returns the value lists of listFields fetched from path.
func fieldsAt(path string) []listField {
	var out []listField
	for _, f := range listFields {
		if f.path() == path {
			out = append(out, f)
		}
	}
	return out
}

// String names the list in an error: the field, and the key of a combined
// list's values other than its names.
func (f listField) String() string {
	if f.key == "" || f.key == "name" {
		return f.name
	}
	return f.name + " " + f.key
}

// Client is the Spansh adapter. It is safe for concurrent use.
type Client struct {
	http    *upstream.Client
	base    string
	lists   memo[map[listField][]string] // value lists, by path
	systems memo[[]search.System]        // system lookups, by the name given
	// sortables are the lists of sortable fields, by path (see sortable).
	sortables memo[[]string]
}

var _ search.Source = (*Client)(nil)

// New returns a Client that sends its requests through http to the Spansh
// API at baseURL, such as https://spansh.co.uk.
func New(http *upstream.Client, baseURL string) *Client {
	return &Client{http: http, base: strings.TrimRight(baseURL, "/")}
}

// FindSystems looks name up with Spansh's system name lookup. The lookup is
// fuzzy: it returns at most ten systems, best first, and a misspelt name
// returns its near match. Each name's answer is kept for the life of the
// process.
func (c *Client) FindSystems(ctx context.Context, name string) ([]search.System, error) {
	found, err := c.systems.get(ctx, name, func(ctx context.Context) ([]search.System, error) {
		var raw json.RawMessage
		if err := c.http.GetJSON(ctx, c.base+systemLookupPath+"?q="+queryEscape(name), &raw); err != nil {
			return nil, err
		}
		return decodeSystemLookup(raw)
	})
	if err != nil {
		return nil, failure("the system lookup", err)
	}
	return slices.Clone(found), nil
}

// FindStationNames looks name up with Spansh's station name lookup, which
// ignores case and matches whole words loosely. It returns at most 20 names,
// best first, and gives a name once for each station that has it. A name
// with no station like it gets no names and no error. Unlike a system lookup
// the answer is not kept: stations are added every day, and a kept miss
// would hide a new station for the life of the process.
func (c *Client) FindStationNames(ctx context.Context, name string) ([]string, error) {
	var raw json.RawMessage
	if err := c.http.GetJSON(ctx, c.base+stationNameLookupPath+"?q="+queryEscape(name), &raw); err != nil {
		return nil, failure("the station name lookup", err)
	}
	return decodeStationNames(raw)
}

// FindFactionNames looks name up with Spansh's minor faction name lookup,
// which ignores case and matches the beginnings of words. It returns at most
// 1,000 names, in an order that does not put the best first, and may leave
// out a name written exactly as given. A name with no faction like it gets
// no names and no error. As with a station name lookup the answer is not
// kept: a kept miss would hide a new faction for the life of the process.
func (c *Client) FindFactionNames(ctx context.Context, name string) ([]string, error) {
	var raw json.RawMessage
	if err := c.http.GetJSON(ctx, c.base+factionNameLookupPath+"?q="+queryEscape(name), &raw); err != nil {
		return nil, failure("the faction name lookup", err)
	}
	return decodeFactionNames(raw)
}

// FindBodies looks name up with Spansh's body name lookup, which ignores case
// and matches words loosely. It returns at most 20 bodies, planets, moons and
// stars alike, best first, each with the id a station search asks for. A name
// with no body like it gets none and no error. As with a station name lookup
// the answer is not kept: players scan new bodies every day.
func (c *Client) FindBodies(ctx context.Context, name string) ([]search.NamedBody, error) {
	var raw json.RawMessage
	if err := c.http.GetJSON(ctx, c.base+bodyNameLookupPath+"?q="+queryEscape(name), &raw); err != nil {
		return nil, failure("the body name lookup", err)
	}
	return decodeBodyNames(raw)
}

// Names returns Spansh's list for the open vocabulary v, less the names of
// another list where the first mixes two kinds (vocabWithout), fetching each on
// first use and keeping it for the life of the process. Each call returns a new
// slice, so a caller cannot change the kept list.
func (c *Client) Names(ctx context.Context, v search.OpenVocabulary) ([]string, error) {
	field, ok := vocabFields[v]
	if !ok {
		return nil, fmt.Errorf("spansh: no list for the vocabulary %q", v)
	}
	names, err := c.list(ctx, field)
	if err != nil {
		return nil, err
	}
	names = slices.Clone(names)
	without, ok := vocabWithout[v]
	if !ok {
		return names, nil
	}
	others, err := c.list(ctx, without)
	if err != nil {
		return nil, err
	}
	names = slices.DeleteFunc(names, func(name string) bool { return slices.Contains(others, name) })
	if len(names) == 0 {
		return nil, contractError(fmt.Sprintf("Spansh's %s list holds nothing its %s list lacks", field, without), nil)
	}
	return names, nil
}

// Stations runs a station search. q must be normalised, with its reference
// system already resolved to the canonical name and the spellings of its
// station name, when it has one, names FindStationNames returned. Before
// anything is sent, every value the request would carry is checked against
// Spansh's list for its field; a value missing from its list is a
// *search.SourceValueMissingError, a contract error, and no search is sent.
// The reference system, the station's spellings, the ids of its body and the
// controlling faction's spellings have no list to be checked against: each is
// written as given. A price limit stands in the entry of the offer it is
// about, beside the quantity, the class or the rating. A search for the
// stations of search.AllegianceIndependent asks for no allegiance (see
// allegianceFilter). A query for the stations rare goods come from is sent
// with the marketplace filter, narrowed to what its RareGood gives, and each
// row then holds every market entry Spansh marks both as a rare good and as
// coming from that station; a market offer of any search carries Spansh's two
// marks. A query that asks for the whole market
// (search.StationQuery.WholeMarket), which only search.Service builds, is sent
// as the station search by name is, with its page of one row, and no filter of
// its own: each row then holds every entry of its market, with its category,
// in Spansh's order. A query that reads them
// (search.StationQuery.ReadsProhibitedCommodities), the whole-market query and
// one with a prohibited commodity, gets each row's goods Spansh lists as
// prohibited, from prohibited_commodities; no other query reads that list, and
// only the whole-market query reads the whole market, so no other search fails
// on them. Every row holds the station's government, allegiance and type as
// the domain's values, empty for one the mappings lack, an allegiance so
// lacking in Spansh's own word beside it, and the body Spansh names. The
// page's Unmapped holds a note for each filter of the government, the material
// trader and the technology broker the search sent whose list, as the client
// already holds it, has values the mapping lacks, in that order (see
// noteUnmapped).
//
// The rows are in the order of the query's Sort. As for a system search, for any
// order but distance and price the field Spansh sorts by must be in its list of
// sortable fields, asked for once in the life of the process, and one the list
// lacks is a *search.SourceOrderMissingError with no search sent. Each row then
// holds what it was sorted by, read from the key Spansh sorted by. A limit on a
// visit figure is sent as a range, and each row of such a query holds the
// figures its limits name that Spansh gives for the station. No other search
// reads either.
func (c *Client) Stations(ctx context.Context, q search.StationQuery) (search.StationPage, error) {
	body, notes, err := c.stationSearch(ctx, q)
	if err != nil {
		return search.StationPage{}, err
	}
	sel, err := selectionOf(q)
	if err != nil {
		return search.StationPage{}, err
	}
	var raw json.RawMessage
	if err := c.http.PostJSON(ctx, c.base+stationSearchPath, body, &raw); err != nil {
		return search.StationPage{}, failure("the station search", err)
	}
	page, err := decodeStations(raw, sel)
	if err != nil {
		return search.StationPage{}, err
	}
	page.Unmapped = notes
	return page, nil
}

// Bodies runs a body search. q must be normalised, with its reference system
// resolved to the canonical name, its materials, hotspot minerals, subtypes,
// kinds of volcanism and atmospheres resolved to Spansh's own spellings, and
// the spellings of its body name, when it has one, names FindBodies returned.
// Before anything is sent, every value the request would carry is checked
// against Spansh's list for its field; a mapped value missing from its list is
// a *search.SourceValueMissingError, a contract error, and no search is sent.
// A controlling Power of the body's system that the Power vocabulary's list,
// Spansh's systems controlling_power list, holds and its bodies
// system_controlling_power list lacks is a contract error too, and no search
// is sent. Genera are sent under Spansh's own names (genusNames), each checked
// against its genuses list. The rows hold every material, ring and ring
// hotspot Spansh lists, with signal kinds and ring types as the domain's
// values, the volcanism and atmosphere as Spansh names them, and the system's
// Powerplay state as the domain's value and its controlling Power as Spansh
// names it. Only for a query that reads genera (search.BodyQuery.ReadsGenera)
// do the rows hold the genera Spansh lists, as the domain's values, each once,
// a name the mapping lacks left out; for any other query a row's genuses are
// never read, whatever their shape. The page's Unmapped holds a note for the
// filter of the system's Powerplay state when the search sent it and its list,
// as the client already holds it, has values the mapping lacks (see
// noteUnmapped).
//
// The rows are in the order of the query's Sort. As for a system search, for any
// order but distance the field Spansh sorts by must be in its list of the
// bodies' sortable fields, which a star search shares, and one the list lacks is
// a *search.SourceOrderMissingError with no search sent. Each row then holds
// what it was sorted by, read from the key Spansh sorted by; no other search
// reads one for it.
func (c *Client) Bodies(ctx context.Context, q search.BodyQuery) (search.BodyPage, error) {
	body, notes, err := c.bodySearch(ctx, q)
	if err != nil {
		return search.BodyPage{}, err
	}
	var raw json.RawMessage
	if err := c.http.PostJSON(ctx, c.base+bodySearchPath, body, &raw); err != nil {
		return search.BodyPage{}, failure("the body search", err)
	}
	values, err := decodeBodySortValues(raw, q.Sort)
	if err != nil {
		return search.BodyPage{}, err
	}
	page, err := decodeBodies(raw, q.ReadsGenera())
	if err != nil {
		return search.BodyPage{}, err
	}
	for i, v := range values {
		page.Bodies[i].SortValue = v
	}
	page.Unmapped = notes
	return page, nil
}

// Systems runs a system search. q must be normalised, with its reference
// system resolved to the canonical name, its faction states and Powers
// resolved to Spansh's own spellings, and each faction it names, and the name
// of a station, resolved by search.Service to every spelling of it, which are
// written as given: there is no list of every faction or station. Before
// anything is sent, every value the request would carry is checked against
// Spansh's list for its field; a mapped value missing from its list is a
// *search.SourceValueMissingError, a contract error, and no search is sent; so
// is a Power of the system's list that Spansh's power list lacks while its
// controlling_power list holds it. A role is asked for by the rule
// search.SystemQuery holds: reinforcement with controlling_power holding the
// Power, undermining with controlling_power holding every other name of
// Spansh's list, each with power_state holding every state but Unoccupied
// unless the query names its own, and acquisition with power_state holding
// Unoccupied and power holding the Power. When a state of the role's own is
// missing from Spansh's list, the error's value is the role. A query no system
// can match, undermining when Spansh's list holds no other Power, sends no
// search and answers with an empty page. A RolePower with no role filters
// nothing.
//
// What is asked of one faction shares one entry of the minor_faction_presences
// filter, with the names of the factions that may meet it (see
// factionFilter), and what is asked of one station one entry of the stations
// filter, with every type of Spansh's stations list but those of fleet carriers
// and settlements (see stationFilter).
//
// The rows hold every faction, every Power and every entry of conflict
// progress Spansh lists, with allegiance, security and Power state as the
// domain's values, and the government, a faction's too, and the primary
// economy both in Spansh's own words, mapped or not, and as the domain's
// values, empty for a word the mappings lack. The stations each record embeds
// are decoded only for a query that asks about one
// (search.SystemQuery.AsksAboutStation), so no other search fails on them; the
// bodies are never decoded. The page's Unmapped holds a note for each filter
// of the allegiance, the security, the Powerplay state, the government and the
// primary economy the search sent whose list, as the client already holds it,
// has values the mapping lacks, in that order (see noteUnmapped): the
// Powerplay state's under PowerStates when the query names states, under
// PledgeRole when they are those of a role of reinforcement or undermining,
// and none for acquisition. A query that sends no search has an empty page
// with no note.
//
// The rows are in the order of the query's Sort. For any order but distance the
// field Spansh sorts by must be in its list of sortable fields, asked for once
// in the life of the process: one the list lacks is a
// *search.SourceOrderMissingError, a contract error, and no search is sent (see
// sortKeys). Each row then holds what it was sorted by, read from that field's
// key (see decodeSortValues); no other search reads such a key.
func (c *Client) Systems(ctx context.Context, q search.SystemQuery) (search.SystemPage, error) {
	body, notes, err := c.systemSearch(ctx, q)
	if errors.Is(err, errNoSystemCanMatch) {
		return search.SystemPage{}, nil
	}
	if err != nil {
		return search.SystemPage{}, err
	}
	var raw json.RawMessage
	if err := c.http.PostJSON(ctx, c.base+systemSearchPath, body, &raw); err != nil {
		return search.SystemPage{}, failure("the system search", err)
	}
	page, err := decodeSystems(raw, q.AsksAboutStation())
	if err != nil {
		return search.SystemPage{}, err
	}
	// systemSearch has refused an order with no field.
	if field := systemSortFields[q.Sort.By]; field.name != distanceField {
		values, err := decodeSortValues(raw, field, q.Sort.Direction)
		if err != nil {
			return search.SystemPage{}, err
		}
		for i := range page.Systems {
			page.Systems[i].SortValue = values[i]
		}
	}
	page.Unmapped = notes
	return page, nil
}

// Stars runs a star search, which is a body search for stars only. q must be
// normalised, with its reference system resolved to the canonical name, its
// classes to Spansh's own spellings, and the spellings of its star name, when
// it has one, names FindBodies returned. Before anything is sent, Star is
// checked against Spansh's type list and every subtype of every kind asked for
// against its subtype list; a value missing from its list is a
// *search.SourceValueMissingError, a contract error, and no search is sent.
// Each row's kind is the domain's value for its subtype, empty for a subtype
// the mapping lacks. A row that is not a star proves Spansh ignored the type
// filter, and fails the whole answer with a *search.SourceContractError. The
// order of the query's Sort is sent, and what each row was sorted by read, as
// for a body search.
func (c *Client) Stars(ctx context.Context, q search.StarQuery) (search.StarPage, error) {
	body, err := c.starSearch(ctx, q)
	if err != nil {
		return search.StarPage{}, err
	}
	var raw json.RawMessage
	if err := c.http.PostJSON(ctx, c.base+bodySearchPath, body, &raw); err != nil {
		return search.StarPage{}, failure("the star search", err)
	}
	values, err := decodeBodySortValues(raw, recordSort(q.Sort))
	if err != nil {
		return search.StarPage{}, err
	}
	page, err := decodeStars(raw)
	if err != nil {
		return search.StarPage{}, err
	}
	for i, v := range values {
		page.Stars[i].SortValue = v
	}
	return page, nil
}

// starSearch builds the request for q. This is the one place the star filter
// table is applied. It always asks for stars; the main-star filter is sent
// only as true, because Spansh writes a star that is not the main star as
// false in some records and as null in others, and a false filter would miss
// the null ones. A kind with no subtypes in the mapping is the caller's bug,
// not a contract error: Normalize lets no such kind through.
func (c *Client) starSearch(ctx context.Context, q search.StarQuery) (starSearch, error) {
	types, err := c.list(ctx, fieldBodyType)
	if err != nil {
		return starSearch{}, err
	}
	if !slices.Contains(types, starType) {
		return starSearch{}, missingValue(fieldBodyType, starType, "")
	}
	f := starFilters{Type: anyOf(starType), Name: bodyNamed(q.SearchedBodyNames())}

	if q.MaxDistanceLY > 0 {
		f.Distance = distanceUpTo(q.MaxDistanceLY)
	}
	if len(q.Kinds) > 0 {
		subtypes, err := mappedMany(ctx, c, fieldSubtype, q.Kinds, starSubtypes)
		if err != nil {
			return starSearch{}, err
		}
		f.Subtype = anyOf(subtypes...)
	}
	if f.SpectralClass, err = c.resolvedAnyOf(ctx, fieldSpectralClass, q.SpectralClasses); err != nil {
		return starSearch{}, err
	}
	if f.LuminosityClass, err = c.resolvedAnyOf(ctx, fieldLuminosityClass, q.LuminosityClasses); err != nil {
		return starSearch{}, err
	}
	if f.UpdatedAt, err = updatedSince(q.UpdatedAfter, q.UpdatedWindow); err != nil {
		return starSearch{}, err
	}
	if q.MainStarOnly {
		f.IsMainStar = flagIs(true)
	}
	if q.MaxArrivalLS > 0 {
		f.DistanceToArrival = between(0, q.MaxArrivalLS)
	}
	f.SystemName = inReference(q.ReferenceSystemOnly, q.ReferenceSystem)
	sort, err := c.bodySortKeys(ctx, recordSort(q.Sort))
	if err != nil {
		return starSearch{}, err
	}
	return starSearch{
		Filters:         f,
		Sort:            sort,
		Size:            q.Limit,
		Page:            q.Page,
		ReferenceSystem: q.ReferenceSystem,
	}, nil
}

// systemSearch builds the request for q, and the notes of the covered lists
// whose filters it writes (see noteUnmapped). This is the one place the system
// filter table is applied. A faction state or Power the service resolves that
// is not in Spansh's list is the caller's bug, not a contract error: neither
// can come from search.Service.
func (c *Client) systemSearch(ctx context.Context, q search.SystemQuery) (systemSearch, []search.UnmappedNote, error) {
	var f systemFilters
	var notes []search.UnmappedNote
	if q.MaxDistanceLY > 0 {
		f.Distance = distanceUpTo(q.MaxDistanceLY)
	}
	if len(q.Allegiances) > 0 {
		names, err := mapped(ctx, c, fieldAllegiance, q.Allegiances, allegianceNames)
		if err != nil {
			return systemSearch{}, nil, err
		}
		f.Allegiance = anyOf(names...)
		if notes, err = c.noteUnmapped(ctx, coveredAllegiance, "Allegiances", notes); err != nil {
			return systemSearch{}, nil, err
		}
	}
	if len(q.Securities) > 0 {
		names, err := mappedSpellings(ctx, c, fieldSecurity, q.Securities, securityNames)
		if err != nil {
			return systemSearch{}, nil, err
		}
		f.Security = anyOf(names...)
		if notes, err = c.noteUnmapped(ctx, coveredSecurity, "Securities", notes); err != nil {
			return systemSearch{}, nil, err
		}
	}
	var err error
	if f.MinorFactionPresences, err = c.factionFilter(ctx, q); err != nil {
		return systemSearch{}, nil, err
	}
	// The controlling faction has a filter of its own, whatever is asked of it:
	// every spelling search.Service resolved, written as given, as there is no
	// list of every faction to check them against.
	if q.ControllingFaction != "" {
		f.ControllingMinorFaction = controlledBy(q.SearchedFactionNames(q.ControllingFaction)...)
	}
	if f.ControllingPower, err = c.controllingPowerFilter(ctx, q); err != nil {
		return systemSearch{}, nil, err
	}
	if powers := q.SearchedPowers(); len(powers) > 0 {
		if err := c.powersListed(ctx, fieldPower, powers); err != nil {
			return systemSearch{}, nil, err
		}
		f.Power = anyOf(powers...)
	}
	if states := q.SearchedPowerStates(); len(states) > 0 {
		names, err := mapped(ctx, c, fieldPowerState, states, powerStateNames)
		if err != nil {
			return systemSearch{}, nil, roleValueMissing(err, q)
		}
		f.PowerState = anyOf(names...)
		if field := powerStateNoteField(q); field != "" {
			if notes, err = c.noteUnmapped(ctx, coveredPowerState, field, notes); err != nil {
				return systemSearch{}, nil, err
			}
		}
	}
	// The government and the primary economy are built after the Powerplay
	// state, in the order of their notes.
	if len(q.Governments) > 0 {
		names, err := mapped(ctx, c, fieldSystemGovernment, q.Governments, systemGovernmentNames)
		if err != nil {
			return systemSearch{}, nil, err
		}
		f.Government = anyOf(names...)
		if notes, err = c.noteUnmapped(ctx, coveredSystemGovernment, "Governments", notes); err != nil {
			return systemSearch{}, nil, err
		}
	}
	if len(q.PrimaryEconomies) > 0 {
		names, err := mapped(ctx, c, fieldPrimaryEconomy, q.PrimaryEconomies, economyNames)
		if err != nil {
			return systemSearch{}, nil, err
		}
		f.PrimaryEconomy = anyOf(names...)
		if notes, err = c.noteUnmapped(ctx, coveredPrimaryEconomy, "PrimaryEconomies", notes); err != nil {
			return systemSearch{}, nil, err
		}
	}
	if q.MinPopulation > 0 {
		f.Population = populationAtLeast(q.MinPopulation)
	}
	f.PowerStateControlProgress = controlProgressBetween(q.MinPowerControlPercent, q.MaxPowerControlPercent)
	f.PowerStateReinforcement = controlPointsBetween(q.MinPowerReinforcement, q.MaxPowerReinforcement)
	f.PowerStateUndermining = controlPointsBetween(q.MinPowerUndermining, q.MaxPowerUndermining)
	if q.AsksAboutStation() {
		if f.Stations, err = c.stationFilter(ctx, q); err != nil {
			return systemSearch{}, nil, err
		}
	}
	if f.UpdatedAt, err = updatedSince(q.UpdatedAfter, q.UpdatedWindow); err != nil {
		return systemSearch{}, nil, err
	}
	// A system row is the system itself, so its own name is filtered on.
	f.Name = inReference(q.ReferenceSystemOnly, q.ReferenceSystem)
	field, err := systemSort(q)
	if err != nil {
		return systemSearch{}, nil, err
	}
	sort, err := c.sortKeys(ctx, sortableSystems, string(q.Sort.By), field.name, "", q.Sort.Direction)
	if err != nil {
		return systemSearch{}, nil, err
	}
	return systemSearch{
		Filters:         f,
		Sort:            sort,
		Size:            q.Limit,
		Page:            q.Page,
		ReferenceSystem: q.ReferenceSystem,
	}, notes, nil
}

// powerStateNoteField is the query field the note of the Powerplay state
// filter of q is made under, by its Go name, or "" for none: PowerStates when
// the caller named states; PledgeRole when the states are those of a role of
// reinforcement or undermining (search.SystemQuery.RolePowerStates), which
// the caller asked for by the role; and none for acquisition's own state,
// Unoccupied, since a system of a value the mapping lacks is no system to
// acquire either way.
func powerStateNoteField(q search.SystemQuery) string {
	switch {
	case !q.RolePowerStates():
		return "PowerStates"
	case q.PledgeRole == search.RoleAcquisition:
		return ""
	default:
		return "PledgeRole"
	}
}

// factionFilter builds the minor_faction_presences filter of a system search,
// nil when q asks for no faction but a controlling one with no condition. All
// that q asks of one faction (search.SystemQuery.AsksOfOneFaction) stands in the
// first entry, which one faction must meet, with every spelling of the factions
// that may meet it (search.SystemQuery.SearchedConditionFactions) when q names
// any; then each faction that must be present has an entry of its own. The
// states, the governments and the allegiances are checked against their lists;
// a name is written as given, as there is no list of every faction.
func (c *Client) factionFilter(ctx context.Context, q search.SystemQuery) ([]factionEntry, error) {
	var entries []factionEntry
	if q.AsksOfOneFaction() {
		if err := c.resolved(ctx, fieldFactionStates, q.FactionStates...); err != nil {
			return nil, err
		}
		governments, err := mapped(ctx, c, fieldFactionGovernment, q.FactionGovernments, factionGovernmentNames)
		if err != nil {
			return nil, err
		}
		allegiances, err := mapped(ctx, c, fieldFactionAllegiance, q.FactionAllegiances, factionAllegianceNames)
		if err != nil {
			return nil, err
		}
		entries = append(entries, factionMeeting(factionConditions{
			names:        q.SearchedConditionFactions(),
			states:       q.FactionStates,
			governments:  governments,
			allegiances:  allegiances,
			minInfluence: q.MinFactionInfluencePercent,
			maxInfluence: q.MaxFactionInfluencePercent,
		}))
	}
	for _, name := range q.FactionsPresent {
		entries = append(entries, factionNamed(q.SearchedFactionNames(name)...))
	}
	return entries, nil
}

// stationFilter builds the stations filter of a system search that asks about
// a station (search.SystemQuery.AsksAboutStation): one entry, so that one
// station must be of an allowed type and meet all that is asked. The types are
// those of Spansh's stations list of the systems search less the types of the
// classes a station search leaves out by default, fleet carriers and
// settlements, by the rule search.SystemQuery.MatchesStation reads (see
// allowedTypes, which requires both of those types to be in the list). One
// service, because what two values in one services entry mean was not settled.
// The station's name is written in every spelling search.Service resolved, as
// a station search writes it. A type or the service's string missing from the
// list is a *search.SourceValueMissingError, the service's naming the service.
func (c *Client) stationFilter(ctx context.Context, q search.SystemQuery) ([]stationEntry, error) {
	types, err := c.list(ctx, fieldStationTypes)
	if err != nil {
		return nil, err
	}
	conditions := stationConditions{
		names:        q.SearchedStationNames(),
		maxArrivalLS: q.MaxStationArrivalLS,
		largePad:     q.StationLargePadOnly,
	}
	if conditions.types, err = allowedTypes(fieldStationTypes, types, search.StationQuery{}); err != nil {
		return nil, err
	}
	if q.StationService != "" {
		names, err := mapped(ctx, c, fieldStationServices, []search.StationService{q.StationService}, serviceNames)
		if err != nil {
			return nil, err
		}
		conditions.service = names[0]
	}
	return stationMeeting(conditions), nil
}

// errNoSystemCanMatch is systemSearch's error for a query no system can
// match, such as undermining for a Power when Spansh's list of controlling
// Powers holds no other: a group filter is never written with no value, so
// no search is sent, and Systems answers with an empty page.
var errNoSystemCanMatch = errors.New("spansh: no system can match the query")

// controllingPowerFilter builds the controlling_power filter of q, or nil
// when q asks for none, from q.SearchedControllingPowers, which holds the
// rule of a role: for undermining it is every name of Spansh's
// controlling_power list but the role's Power. Every name it writes, and the
// role's Power, must be in that list: one that is not did not come through
// Names, the caller's bug. A role whose list is empty can match no system,
// errNoSystemCanMatch, but acquisition, which asks for systems no Power
// controls and has no such filter.
func (c *Client) controllingPowerFilter(ctx context.Context, q search.SystemQuery) (*groupFilter, error) {
	if len(q.ControllingPowers) == 0 && q.PledgeRole == "" {
		return nil, nil
	}
	all, err := c.list(ctx, fieldControllingPower)
	if err != nil {
		return nil, err
	}
	if q.PledgeRole != "" {
		if err := c.resolved(ctx, fieldControllingPower, q.RolePower); err != nil {
			return nil, err
		}
	}
	powers := q.SearchedControllingPowers(all)
	if err := c.resolved(ctx, fieldControllingPower, powers...); err != nil {
		return nil, err
	}
	switch {
	case len(powers) > 0:
		return anyOf(powers...), nil
	case q.PledgeRole == search.RoleAcquisition:
		return nil, nil
	default:
		return nil, errNoSystemCanMatch
	}
}

// roleValueMissing returns err, an error of mapping q's searched Powerplay
// states, with the value of a *search.SourceValueMissingError set to q's
// role when the states are the role's own rather than ones the caller named
// (see search.SystemQuery.RolePowerStates): the caller named the role, not
// the state Spansh no longer lists.
func roleValueMissing(err error, q search.SystemQuery) error {
	var missing *search.SourceValueMissingError
	if q.RolePowerStates() && errors.As(err, &missing) {
		missing.Value = string(q.PledgeRole)
	}
	return err
}

// powersListed checks that each of powers, Power names the service resolved
// through the Power vocabulary, Spansh's systems controlling_power list, is
// in field too, the list of the field a filter on them is written to: the
// systems search's power, or the bodies search's system_controlling_power.
// One the controlling_power list lacks did not come through Names: the
// caller's bug. One field lacks while the controlling_power list holds it is
// a contract error: the two lists disagree, and a filter on a name Spansh's
// field does not hold would find nothing.
func (c *Client) powersListed(ctx context.Context, field listField, powers []string) error {
	if err := c.resolved(ctx, fieldControllingPower, powers...); err != nil {
		return err
	}
	listed, err := c.list(ctx, field)
	if err != nil {
		return err
	}
	for _, p := range powers {
		if !slices.Contains(listed, p) {
			return contractError(fmt.Sprintf("%q is in Spansh's %s list and not in its %s list", p, fieldControllingPower, field), nil)
		}
	}
	return nil
}

// bodySearch builds the request for q, and the note of the covered list whose
// filter it writes (see noteUnmapped). This is the one place the body filter
// table is applied. A value the service resolves that is not in Spansh's
// list, and a minimum count below 1, are the caller's bugs, not contract
// errors: neither can come from search.Service.
func (c *Client) bodySearch(ctx context.Context, q search.BodyQuery) (bodySearch, []search.UnmappedNote, error) {
	f := bodyFilters{Name: bodyNamed(q.SearchedBodyNames())}
	var notes []search.UnmappedNote
	if q.BodyType != "" {
		names, err := mapped(ctx, c, fieldBodyType, []search.BodyType{q.BodyType}, bodyTypeNames)
		if err != nil {
			return bodySearch{}, nil, err
		}
		f.Type = anyOf(names...)
	}
	var err error
	if f.UpdatedAt, err = updatedSince(q.UpdatedAfter, q.UpdatedWindow); err != nil {
		return bodySearch{}, nil, err
	}
	if q.MaxDistanceLY > 0 {
		f.Distance = distanceUpTo(q.MaxDistanceLY)
	}
	if q.Landable != nil {
		f.IsLandable = flagIs(*q.Landable)
	}
	if len(q.Subtypes) > 0 {
		if err := c.resolved(ctx, fieldSubtype, q.Subtypes...); err != nil {
			return bodySearch{}, nil, err
		}
		f.Subtype = anyOf(q.Subtypes...)
	}
	for _, m := range q.Materials {
		if err := c.resolved(ctx, fieldMaterials, m.Name); err != nil {
			return bodySearch{}, nil, err
		}
		f.Materials = append(f.Materials, shareAtLeast(m.Name, m.MinPercent))
	}
	for _, s := range q.Signals {
		names, err := mapped(ctx, c, fieldSignals, []search.BodySignal{s.Kind}, signalNames)
		if err != nil {
			return bodySearch{}, nil, err
		}
		if err := atLeastOne(s.MinCount, names[0]+" signals"); err != nil {
			return bodySearch{}, nil, err
		}
		f.Signals = append(f.Signals, countAtLeast(names[0], s.MinCount))
	}
	for _, h := range q.Hotspots {
		if err := c.resolved(ctx, fieldRingSignals, h.Mineral); err != nil {
			return bodySearch{}, nil, err
		}
		if err := atLeastOne(h.MinCount, h.Mineral+" hotspots"); err != nil {
			return bodySearch{}, nil, err
		}
		f.RingSignals = append(f.RingSignals, countAtLeast(h.Mineral, h.MinCount))
	}
	if len(q.RingTypes) > 0 {
		names, err := mapped(ctx, c, fieldRings, q.RingTypes, ringTypeNames)
		if err != nil {
			return bodySearch{}, nil, err
		}
		f.Rings = ringOfAnyType(names...)
	}
	if q.MaxGravityG > 0 {
		f.Gravity = between(0, q.MaxGravityG)
	}
	if q.MaxArrivalLS > 0 {
		f.DistanceToArrival = between(0, q.MaxArrivalLS)
	}
	if len(q.Volcanism) > 0 {
		if err := c.resolved(ctx, fieldVolcanism, q.Volcanism...); err != nil {
			return bodySearch{}, nil, err
		}
		f.VolcanismType = anyOf(q.Volcanism...)
	}
	if len(q.Atmospheres) > 0 {
		if err := c.resolved(ctx, fieldAtmosphere, q.Atmospheres...); err != nil {
			return bodySearch{}, nil, err
		}
		f.Atmosphere = anyOf(q.Atmospheres...)
	}
	if len(q.Genera) > 0 {
		names, err := mapped(ctx, c, fieldGenuses, q.Genera, genusNames)
		if err != nil {
			return bodySearch{}, nil, err
		}
		f.Genuses = anyOf(names...)
	}
	if len(q.SystemPowerStates) > 0 {
		names, err := mapped(ctx, c, fieldSystemPowerState, q.SystemPowerStates, powerStateNames)
		if err != nil {
			return bodySearch{}, nil, err
		}
		f.SystemPowerState = anyOf(names...)
		if notes, err = c.noteUnmapped(ctx, coveredSystemPowerState, "SystemPowerStates", notes); err != nil {
			return bodySearch{}, nil, err
		}
	}
	if len(q.SystemControllingPowers) > 0 {
		if err := c.powersListed(ctx, fieldSystemControllingPower, q.SystemControllingPowers); err != nil {
			return bodySearch{}, nil, err
		}
		f.SystemControllingPower = anyOf(q.SystemControllingPowers...)
	}
	f.SystemName = inReference(q.ReferenceSystemOnly, q.ReferenceSystem)
	sort, err := c.bodySortKeys(ctx, q.Sort)
	if err != nil {
		return bodySearch{}, nil, err
	}
	return bodySearch{
		Filters:         f,
		Sort:            sort,
		Size:            q.Limit,
		Page:            q.Page,
		ReferenceSystem: q.ReferenceSystem,
	}, notes, nil
}

// stationSearch builds the request for q, and the notes of the covered lists
// whose filters it writes, in the order of its filters of the government, the
// material trader and the technology broker (see noteUnmapped). This is the
// one place the filter table is applied. Its sort is stationSortKeys'.
func (c *Client) stationSearch(ctx context.Context, q search.StationQuery) (stationSearch, []search.UnmappedNote, error) {
	allowed, err := c.stationTypes(ctx, q)
	if err != nil {
		return stationSearch{}, nil, err
	}
	f := stationFilters{Type: anyOf(allowed...)}
	var notes []search.UnmappedNote

	if q.MaxDistanceLY > 0 {
		f.Distance = distanceUpTo(q.MaxDistanceLY)
	}
	if len(q.Services) > 0 {
		names, err := mapped(ctx, c, fieldServices, q.Services, serviceNames)
		if err != nil {
			return stationSearch{}, nil, err
		}
		f.Services = eachRequired(names...)
	}
	// The government, the material trader and the technology broker are
	// built in the order of their notes.
	if len(q.Governments) > 0 {
		names, err := mapped(ctx, c, fieldGovernment, q.Governments, governmentNames)
		if err != nil {
			return stationSearch{}, nil, err
		}
		f.Government = anyOf(names...)
		if notes, err = c.noteUnmapped(ctx, coveredGovernment, "Governments", notes); err != nil {
			return stationSearch{}, nil, err
		}
	}
	if len(q.MaterialTraders) > 0 {
		names, err := mapped(ctx, c, fieldMaterialTrader, q.MaterialTraders, traderNames)
		if err != nil {
			return stationSearch{}, nil, err
		}
		f.MaterialTrader = anyOf(names...)
		if notes, err = c.noteUnmapped(ctx, coveredMaterialTrader, "MaterialTraders", notes); err != nil {
			return stationSearch{}, nil, err
		}
	}
	if len(q.TechBrokers) > 0 {
		names, err := mapped(ctx, c, fieldTechnologyBroker, q.TechBrokers, brokerNames)
		if err != nil {
			return stationSearch{}, nil, err
		}
		f.TechnologyBroker = anyOf(names...)
		if notes, err = c.noteUnmapped(ctx, coveredTechnologyBroker, "TechBrokers", notes); err != nil {
			return stationSearch{}, nil, err
		}
	}
	if q.ProhibitedCommodity != "" {
		// Spansh's own spelling, which search.Service resolved through Names.
		if err := c.resolved(ctx, fieldProhibitedCommodities, q.ProhibitedCommodity); err != nil {
			return stationSearch{}, nil, err
		}
		f.ProhibitedCommodities = eachRequired(q.ProhibitedCommodity)
	}
	if f.Allegiance, err = c.stationAllegiance(ctx, q); err != nil {
		return stationSearch{}, nil, err
	}
	if q.BodyName != "" {
		// Asked for by id alone: Spansh ignores a filter on the body's name.
		if len(q.NamedBodies) == 0 {
			return stationSearch{}, nil, fmt.Errorf("spansh: the query for stations on the body %q holds no id of it; did it come from search.Service?", q.BodyName)
		}
		ids := make([]uint64, len(q.NamedBodies))
		for i, b := range q.NamedBodies {
			ids[i] = b.ID
		}
		f.BodyID64 = anyID(ids...)
	}
	if f.UpdatedAt, err = updatedSince(q.UpdatedAfter, q.UpdatedWindow); err != nil {
		return stationSearch{}, nil, err
	}
	if q.LargePadOnly {
		f.HasLargePad = flagIs(true)
	}
	if q.MaxArrivalLS > 0 {
		f.DistanceToArrival = between(0, q.MaxArrivalLS)
	}
	if names := q.SearchedStationNames(); len(names) > 0 {
		// Every spelling of the name, each one FindStationNames gave, written
		// as given and in the query's order: the filter is exact, and there
		// is no list of every station to check them against. One filter
		// holds them all, so one request is sent.
		f.Name = anyOf(names...)
	}
	if q.ControllingFaction != "" {
		// Every spelling search.Service resolved, written as given: there is
		// no list of every faction to check them against.
		f.ControllingMinorFaction = controlledBy(q.SearchedFactionNames(q.ControllingFaction)...)
	}
	f.SystemName = inReference(q.ReferenceSystemOnly, q.ReferenceSystem)
	loc, ok := locationRules[q.Location]
	if !ok {
		return stationSearch{}, nil, fmt.Errorf("spansh: no mapping for the location %q; was the query normalised?", q.Location)
	}
	if loc.filter {
		f.IsPlanetary = flagIs(loc.planetary)
	}
	if q.Market != nil {
		if f.Market, f.MarketUpdatedAt, err = c.marketFilters(ctx, q); err != nil {
			return stationSearch{}, nil, err
		}
	}
	if q.HomeRareGoods {
		if f.Marketplace, f.MarketUpdatedAt, err = c.rareGoodsFilters(ctx, q); err != nil {
			return stationSearch{}, nil, err
		}
	}
	if len(q.Ships) > 0 {
		if f.Ships, f.ShipyardUpdatedAt, err = c.shipFilters(ctx, q); err != nil {
			return stationSearch{}, nil, err
		}
	}
	if len(q.Modules) > 0 {
		if f.Modules, f.OutfittingUpdatedAt, err = c.moduleFilters(ctx, q); err != nil {
			return stationSearch{}, nil, err
		}
	}
	for _, l := range q.Visits {
		filter := f.visits(l.Figure)
		if filter == nil {
			return stationSearch{}, nil, fmt.Errorf("spansh: no filter for the visit figure %q; was the query normalised?", l.Figure)
		}
		*filter = visitsBetween(l.Min, l.Max)
	}
	sort, err := c.stationSortKeys(ctx, q)
	if err != nil {
		return stationSearch{}, nil, err
	}

	return stationSearch{
		Filters:         f,
		Sort:            sort,
		Size:            q.Limit,
		Page:            q.Page,
		ReferenceSystem: q.ReferenceSystem,
	}, notes, nil
}

// stationSortKeys returns the sort keys of q. By price that key stands alone, as
// it did before there were other orders, and needs no list of sortable fields;
// every other order's are sortKeys'. The name an order takes is checked against
// the list of its vocabulary first, and the commodity of an order by one was by
// marketFilters, so a name Spansh does not list is never sent.
func (c *Client) stationSortKeys(ctx context.Context, q search.StationQuery) ([]sortKey, error) {
	order, err := stationOrderOf(q)
	if err != nil {
		return nil, err
	}
	if err := c.sortNameListed(ctx, q.Sort.By.NameVocabulary(), q.Sort.Name); err != nil {
		return nil, err
	}
	if q.Sort.By == search.SortPrice {
		direction, ok := sortDirections[q.Sort.Direction]
		if !ok {
			return nil, noDirection(q.Sort.Direction)
		}
		return []sortKey{byEntry(order.field, direction, order.entry)}, nil
	}
	return c.sortKeys(ctx, sortableStations, string(q.Sort.By), order.field, order.entry, q.Sort.Direction)
}

// stationAllegiance builds the allegiance filter of q, or nil when q asks for
// none: no allegiance at all for search.AllegianceIndependent, which Normalize
// lets stand only alone, and otherwise Spansh's words for the values, each
// checked against the stations' own allegiance list.
func (c *Client) stationAllegiance(ctx context.Context, q search.StationQuery) (*allegianceFilter, error) {
	switch {
	case len(q.Allegiances) == 0:
		return nil, nil
	case !q.AsksForNoAllegiance():
		names, err := mapped(ctx, c, fieldStationAllegiance, q.Allegiances, stationAllegianceNames)
		if err != nil {
			return nil, err
		}
		return allegianceAnyOf(names...), nil
	case len(q.Allegiances) > 1:
		return nil, fmt.Errorf("spansh: independent cannot be asked for beside another allegiance, in %v; was the query normalised?", q.Allegiances)
	}
	return noAllegiance(), nil
}

// bodyNamed builds the name filter of a body or a star search: every spelling
// of the name, written as given, since there is no list of every body to check
// them against; or nil for none. It is always a list (see bodyFilters).
func bodyNamed(spellings []string) *groupFilter {
	if len(spellings) == 0 {
		return nil
	}
	return anyOf(spellings...)
}

// stationTypes returns the type list of a station search for q: every type
// of Spansh's type list that the query admits (see allowedTypes). Each type
// q asks for is first checked against that list as a mapped value is, so a
// type Spansh no longer lists is a *search.SourceValueMissingError naming the
// domain's value, and no search is sent.
func (c *Client) stationTypes(ctx context.Context, q search.StationQuery) ([]string, error) {
	types, err := c.list(ctx, fieldType)
	if err != nil {
		return nil, err
	}
	if len(q.StationTypes) > 0 {
		if _, err := mapped(ctx, c, fieldType, q.StationTypes, stationTypeNames); err != nil {
			return nil, err
		}
	}
	return allowedTypes(fieldType, types, q)
}

// marketFilters builds the market filter and the freshness filter of q,
// which has a market part. A market search never runs without its window,
// and only search.Service sets one, so a query without it is refused. The
// commodity must be Spansh's own spelling, already resolved by the service.
// These are the caller's bugs, not Spansh's, so none is a contract error.
func (c *Client) marketFilters(ctx context.Context, q search.StationQuery) ([]marketEntry, *rangeFilter[rangeTime], error) {
	m := q.Market
	window, ok := q.MarketWindow()
	if !ok {
		return nil, nil, fmt.Errorf("spansh: the market query for %q has no market window; did it come from search.Service?", m.Commodity)
	}
	fields, ok := marketFields[m.Side]
	if !ok {
		return nil, nil, fmt.Errorf("spansh: no mapping for the trade side %q; was the query normalised?", m.Side)
	}
	if m.MinQuantity < 1 {
		return nil, nil, fmt.Errorf("spansh: a minimum quantity of %d would admit stations with none; was the query normalised?", m.MinQuantity)
	}
	if err := c.resolved(ctx, fieldMarket, m.Commodity); err != nil {
		return nil, nil, err
	}
	price := priceUpTo(m.MaxPrice)
	if m.Side == search.SideSell {
		price = priceFrom(m.MinPrice)
	}
	return tradesAtLeast(m.Commodity, fields, m.MinQuantity, price), updatedWithin(window), nil
}

// rareGoodsFilters builds the marketplace filter and the market freshness
// filter of q, which asks for the stations rare goods come from. As with a
// market search, such a search never runs without its window, and only
// search.Service sets one, so a query without it is refused: the caller's
// bug, not a contract error. The two marks are Spansh's own keys and have no
// list to be checked against; the name of a rare good is checked against the
// commodity list, as any commodity's is.
func (c *Client) rareGoodsFilters(ctx context.Context, q search.StationQuery) ([]homeRareGoodEntry, *rangeFilter[rangeTime], error) {
	window, ok := q.MarketWindow()
	if !ok {
		return nil, nil, fmt.Errorf("spansh: the query for the stations rare goods come from has no market window; did it come from search.Service?")
	}
	if q.RareGood != nil && q.RareGood.Commodity != "" {
		if err := c.resolved(ctx, fieldMarket, q.RareGood.Commodity); err != nil {
			return nil, nil, err
		}
	}
	return comesFromHere(q.RareGood), updatedWithin(window), nil
}

// shipFilters builds the ships filter and the shipyard freshness filter of q,
// which asks for ships: one entry per ship, so a station must sell every one,
// each within the query's price. As with a market search, a query without its
// window, or with a ship name not in Spansh's own spelling, is the caller's
// bug and is refused.
func (c *Client) shipFilters(ctx context.Context, q search.StationQuery) ([]shipEntry, *rangeFilter[rangeTime], error) {
	window, ok := q.ShipyardWindow()
	if !ok {
		return nil, nil, fmt.Errorf("spansh: the query for the ships %q has no shipyard window; did it come from search.Service?", q.Ships)
	}
	if err := c.resolved(ctx, fieldShips, q.Ships...); err != nil {
		return nil, nil, err
	}
	return sellsEachShip(q.MaxShipPrice, q.Ships...), updatedWithin(window), nil
}

// moduleFilters builds the modules filter and the outfitting freshness filter
// of q, which asks for modules: one entry per module filter, so a station must
// sell a module answering every one, with the class, the rating and the price
// inside the entry so that all must match the same module. A class or a rating
// Spansh's list does not hold is a *search.SourceValueMissingError, as for any
// mapped value. A query without its window, or with a module name not in
// Spansh's own spelling, is the caller's bug and is refused.
func (c *Client) moduleFilters(ctx context.Context, q search.StationQuery) ([]moduleEntry, *rangeFilter[rangeTime], error) {
	window, ok := q.OutfittingWindow()
	if !ok {
		return nil, nil, fmt.Errorf("spansh: the query for modules has no outfitting window; did it come from search.Service?")
	}
	entries := make([]moduleEntry, 0, len(q.Modules))
	for _, m := range q.Modules {
		if err := c.resolved(ctx, fieldModules, m.Name); err != nil {
			return nil, nil, err
		}
		if m.Class != nil {
			classes, err := c.list(ctx, fieldModuleClass)
			if err != nil {
				return nil, nil, err
			}
			if class := strconv.Itoa(*m.Class); !slices.Contains(classes, class) {
				return nil, nil, missingValue(fieldModuleClass, class, class)
			}
		}
		rating := ""
		if m.Rating != "" {
			names, err := mapped(ctx, c, fieldModuleRating, []search.ModuleRating{m.Rating}, ratingNames)
			if err != nil {
				return nil, nil, err
			}
			rating = names[0]
		}
		entries = append(entries, sellsModule(m.Name, m.Class, rating, m.MaxPrice))
	}
	return entries, updatedWithin(window), nil
}

// inReference builds the filter that keeps a search inside the reference
// system, or returns nil when only is false. reference is the canonical name
// search.Service took from Spansh's own lookup, written as given: the filter
// is exact, capitals included, and there is no list of every system to check
// it against. A distance limit of 0 cannot stand in for it: Spansh ignores a
// distance filter whose max is 0.
func inReference(only bool, reference string) *groupFilter {
	if !only {
		return nil
	}
	return anyOf(reference)
}

// atLeastOne refuses a minimum count below 1, which would admit bodies with
// none of what a filter asks for. Normalize never gives one.
func atLeastOne(min int, of string) error {
	if min < 1 {
		return fmt.Errorf("spansh: a minimum of %d %s would admit bodies with none; was the query normalised?", min, of)
	}
	return nil
}

// resolved checks that each of names, an open name the service resolved, is
// in Spansh's list for field. One that is not did not come through Names:
// the caller's bug, so not a contract error. No names need no list, and none is
// fetched.
func (c *Client) resolved(ctx context.Context, field listField, names ...string) error {
	if len(names) == 0 {
		return nil
	}
	list, err := c.list(ctx, field)
	if err != nil {
		return err
	}
	for _, name := range names {
		if !slices.Contains(list, name) {
			return fmt.Errorf("spansh: %q is not in Spansh's %s list; was it resolved through Names?", name, field)
		}
	}
	return nil
}

// resolvedAnyOf builds the group filter of names, open names the service
// resolved through field's list, or nil for none, after checking them as
// resolved does.
func (c *Client) resolvedAnyOf(ctx context.Context, field listField, names []string) (*groupFilter, error) {
	if len(names) == 0 {
		return nil, nil
	}
	if err := c.resolved(ctx, field, names...); err != nil {
		return nil, err
	}
	return anyOf(names...), nil
}

// updatedSince builds the filter on a record's own time of a query whose
// UpdatedAfter is after, or nil when it has none. updated is the query's
// UpdatedWindow: only search.Service sets the window, so a query without it
// is refused, the caller's bug and not a contract error.
func updatedSince(after time.Time, updated func() (search.TimeWindow, bool)) (*rangeFilter[rangeTime], error) {
	if after.IsZero() {
		return nil, nil
	}
	window, ok := updated()
	if !ok {
		return nil, fmt.Errorf("spansh: the query for records updated after %s has no window of it; did it come from search.Service?",
			after.UTC().Format(time.RFC3339))
	}
	return updatedWithin(window), nil
}

// updatedWithin builds the freshness filter for window: the range of update
// times it allows.
func updatedWithin(window search.TimeWindow) *rangeFilter[rangeTime] {
	from, to := wholeSeconds(window)
	return between(from, to)
}

// wholeSeconds returns w's ends as range bounds on whole seconds, each moved
// inward: Spansh's times have no fraction of a second, and the window sent
// must never reach outside the one the rows are verified against.
func wholeSeconds(w search.TimeWindow) (from, to rangeTime) {
	start := w.From.Truncate(time.Second)
	if start.Before(w.From) {
		start = start.Add(time.Second)
	}
	return rangeTime(start), rangeTime(w.To.Truncate(time.Second))
}

// allowedTypes is types, Spansh's list for field, less the types q does not
// admit, by search.StationQuery.IncludesStation, in the list's order: the
// station search's type list, or the type key of the systems search's
// stations list, which a system search for a station's service reads with a
// query that includes neither fleet carriers nor settlements and names no
// type. Spansh has no "not" filter, so the search sends this allow-list, and
// a type a game update adds is included, when q names no type, rather than
// silently dropped; when q names types, the list holds those types and the
// classes its two switches add. Each class's type must be in the list even when it
// is not excluded: if one were renamed, its stations would pass as ordinary
// stations and the exclusion would silently stop working. A missing type's
// error names field, the list it is missing from.
func allowedTypes(field listField, types []string, q search.StationQuery) ([]string, error) {
	for _, class := range search.AllStationClasses() {
		if typ, ok := classTypes[class]; ok && !slices.Contains(types, typ) {
			return nil, missingValue(field, typ, "")
		}
	}
	var allowed []string
	for _, t := range types {
		if q.IncludesStation(classOf(t), stationTypesByName[t]) {
			allowed = append(allowed, t)
		}
	}
	return allowed, nil
}

// mapped returns Spansh's string for each of values, in order, after
// checking that the field's list contains each one.
func mapped[T comparable](ctx context.Context, c *Client, field listField, values []T, names map[T]string) ([]string, error) {
	return mappedEach(ctx, c, field, values, func(v T) ([]string, bool) {
		name, ok := names[v]
		return []string{name}, ok
	})
}

// mappedMany returns Spansh's strings for each of values, where one value
// stands for several strings: every string of the first value, then every
// string of the next, after checking that the field's list contains each one.
// A value mapped to no string is unmapped.
func mappedMany[T comparable](ctx context.Context, c *Client, field listField, values []T, names map[T][]string) ([]string, error) {
	return mappedEach(ctx, c, field, values, func(v T) ([]string, bool) {
		strs, ok := names[v]
		return strs, ok && len(strs) > 0
	})
}

// mappedSpellings returns Spansh's strings for each of values, where one
// value has several spellings of the same thing: its current name first,
// which the field's list must hold, as mappedEach checks, and then each older
// spelling the list still holds, in the mapping's order. An older spelling
// the list no longer holds is left out, not refused: Spansh's list has been
// seen to drop a value once no record held it, so leaving it out is expected
// to lose no row, while a current name gone from the list means Spansh
// renamed it. mappedMany is for
// strings that each name something of their own, every one of which is
// needed. A value mapped to no string is unmapped.
func mappedSpellings[T comparable](ctx context.Context, c *Client, field listField, values []T, spellings map[T][]string) ([]string, error) {
	list, err := c.list(ctx, field)
	if err != nil {
		return nil, err
	}
	return mappedEach(ctx, c, field, values, func(v T) ([]string, bool) {
		strs, ok := spellings[v]
		if !ok || len(strs) == 0 {
			return nil, false
		}
		out := []string{strs[0]}
		for _, s := range strs[1:] {
			if slices.Contains(list, s) {
				out = append(out, s)
			}
		}
		return out, true
	})
}

// mappedEach holds the two rules of every mapping, whether a value stands for
// one string or for several: a value with no mapping is the caller's bug, not
// a contract error, because Normalize lets no such value through; and a
// mapped string missing from the field's list is a
// *search.SourceValueMissingError that names the value, a contract error,
// because the mapping is out of date. lookup gives a value's strings, and
// whether it has any; mappedSpellings gives it no older spelling the list
// lacks, so only a current name can be missing there. No values need no list,
// and none is fetched.
func mappedEach[T comparable](ctx context.Context, c *Client, field listField, values []T, lookup func(T) ([]string, bool)) ([]string, error) {
	if len(values) == 0 {
		return nil, nil
	}
	list, err := c.list(ctx, field)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(values))
	for _, v := range values {
		strs, ok := lookup(v)
		if !ok {
			return nil, fmt.Errorf("spansh: no mapping for the %s value %v; was the query normalised?", field, v)
		}
		for _, s := range strs {
			if !slices.Contains(list, s) {
				return nil, missingValue(field, s, fmt.Sprint(v))
			}
			out = append(out, s)
		}
	}
	return out, nil
}

// missingValue reports that missing, a string the search needs, is not in
// Spansh's list for its field: the mapping is out of date, most likely
// because Spansh renamed the string. value is the domain's value that maps
// to missing, as a caller writes it in an argument, or "" for a string
// checked for the adapter's own sake, such as the station type of a class
// the query may not name or the body type Star, which no value the caller
// named need map to.
func missingValue(field listField, missing, value string) error {
	return &search.SourceValueMissingError{
		SourceContractError: *contractError(fmt.Sprintf("%q is not in Spansh's %s list", missing, field), nil),
		List:                field.String(),
		Missing:             missing,
		Value:               value,
	}
}

// noteUnmapped returns notes with the note of l appended when l's list, as
// the client already holds it, has values the mapping lacks: the query field
// the filter came from, field, by its Go name, the list's word, and those
// values in the list's order. It returns notes as they are otherwise. It is
// called where each covered filter is built, after the filter's values were
// checked against that list, never in mapped or mappedEach, so a note is made
// only for a covered filter the search sends, and it fetches nothing.
func (c *Client) noteUnmapped(ctx context.Context, l coveredList, field string, notes []search.UnmappedNote) ([]search.UnmappedNote, error) {
	list, err := c.list(ctx, l.field)
	if err != nil {
		return nil, err
	}
	values := l.unmapped(list)
	if len(values) == 0 {
		return notes, nil
	}
	return append(notes, search.UnmappedNote{Field: field, List: l.field.String(), Values: values}), nil
}

// list returns Spansh's value list for field, fetching it on first use. One
// fetch of a path decodes every list of listFields at that path, so the
// module names, classes and ratings come from one request, and a broken
// answer for any of them is not kept.
func (c *Client) list(ctx context.Context, field listField) ([]string, error) {
	lists, err := c.lists.get(ctx, field.path(), func(ctx context.Context) (map[listField][]string, error) {
		var raw json.RawMessage
		if err := c.http.GetJSON(ctx, c.base+field.path(), &raw); err != nil {
			return nil, err
		}
		return decodeValueLists(raw, fieldsAt(field.path()))
	})
	if err != nil {
		return nil, failure("the "+field.name+" value list", err)
	}
	values, ok := lists[field]
	if !ok {
		return nil, fmt.Errorf("spansh: the value list %+v is not in listFields", field)
	}
	return values, nil
}

// queryEscape escapes s for a URL query, writing a space as %20.
func queryEscape(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}
