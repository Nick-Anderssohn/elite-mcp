package scenarios

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The properties of an answer that hold its rows.
const (
	stationRows  = "stations"
	bodyRows     = "bodies"
	systemRows   = "systems"
	starRows     = "stars"
	moduleRows   = "modules"
	stopRows     = "stops"
	materialRows = "materials"
	cargoRows    = "items"
	engineerRows = "engineers"
	planRows     = "entries"
	tradeRows    = "options"
	missionRows  = "missions"
	rankRows     = "ranks"
	shipRows     = "ships"
	factionRows  = "factions"
	signalRows   = "signals"
	recipeRows   = "recipes"
	// The commodities of one station's market: of station_market, from
	// Spansh, and of current_market, from the game's Market.json.
	commodityRows = "commodities"
)

// The properties of an answer that hold lists beside its rows: the
// reputation with the superpowers of commander_ranks, and the conflicts of
// current_system_politics.
const (
	reputationRows = "reputation"
	conflictRows   = "conflicts"
)

// motherGaia is the minor faction the faction scenarios name, as Spansh
// spells it: a faction of the game's own story that controls Sol.
const motherGaia = "Mother Gaia"

// rowsKeys names, for each tool, the property of its answer that holds the
// rows.
var rowsKeys = map[string]string{
	"find_stations":           stationRows,
	"find_commodity_markets":  stationRows,
	"station_market":          commodityRows,
	"find_ships_and_modules":  stationRows,
	"find_bodies":             bodyRows,
	"find_systems":            systemRows,
	"find_stars":              starRows,
	"system_factions":         factionRows,
	"ship_loadout":            moduleRows,
	"plan_route":              stopRows,
	"plotted_route":           stopRows,
	"materials":               materialRows,
	"ship_cargo":              cargoRows,
	"engineers":               engineerRows,
	"engineering_plan":        planRows,
	"material_trade":          tradeRows,
	"synthesis":               recipeRows,
	"missions":                missionRows,
	"commander_ranks":         rankRows,
	"career_statistics":       statisticsRows,
	"faction_reputation":      factionRecordRows,
	"stored_ships":            shipRows,
	"stored_modules":          moduleRows,
	"current_system_politics": factionRows,
	"current_system_signals":  signalRows,
	"trade_log":               marketTradeRows,
	"current_market":          commodityRows,
	"exobiology_log":          bodyRecordRows,
}

// rowlessTools are the tools whose answer has no rows on purpose: it is one
// figure, or figures and lists of which none is the answer's rows, as
// unclaimed_vouchers' two lists of bounties and combat bonds beside their
// sums, and fines_and_bounties' two lists of rows and its records. Rows
// returns nil for each of them. A tool is in this set or in rowsKeys, never
// in both.
var rowlessTools = map[string]bool{
	"system_distance":    true,
	"commander_status":   true,
	"unclaimed_vouchers": true,
	"powerplay_status":   true,
	"fines_and_bounties": true,
}

// Scenario is one of the owner's questions as a tool call.
type Scenario struct {
	ID       string         // as in docs/acceptance-questions.md
	Question string         // the question, word for word
	Tool     string         // the tool a model should call for it
	Args     map[string]any // the call a model would make for this question
	WantRows bool           // true when a correct answer today has at least one row
	// Check reports what is wrong with a successful result, decoded from its
	// JSON text, or nil when it could be a correct answer. It asserts only
	// what is true of any correct answer. A search's check asserts no
	// count, name or price that the question does not give: those change
	// daily. A question about one thing has one row, as a body by its name,
	// or at most one, as the station a rare good comes from, which is found
	// only while its market lists the good. A distance's check
	// asserts the exact figures, because a system's coordinates, and so the
	// distance between two systems, do not change. A route's check asserts its
	// ends, the figures it was plotted with and what follows from them, and not
	// the way it takes, which Spansh can find anew. A state scenario's check
	// asserts exact values, because its journal folder is ours, and nothing
	// that depends on the clock: its golden output, taken on a fixed clock,
	// holds those.
	Check func(result map[string]any) error
	// SetOf names the scenario whose recorded set this one is asked
	// against, when the two send Spansh the same requests; "" for the
	// scenario's own set, or none. S6 is asked against S1's set: it is S1's
	// call from the player's system, which is S1's system. No recording is
	// copied for it. RT2 is asked against RT1's: it is the same route, with
	// its start and its ship from the journals.
	SetOf string
	// Journals names the stored journal folder the question is asked
	// against, testdata/journals/<name>/, read through Journals; "" for
	// none. Several scenarios may share one folder. A scenario with both a
	// recorded set and a journal folder is asked at the time its set was
	// recorded: a test writes the folder moved in time, so that the time
	// its questions are asked at becomes that time.
	Journals string
	// LiveCheck reports what is wrong with a successful result given from
	// any real journal folder, or nil when it could be right. Each finding
	// names a check and a field, never a value, so that a live test can
	// print it: the player's journal is private. A scenario with a journal
	// folder and no recorded set has one. A scenario with a recorded set
	// has none: it is never asked against the real journal folder, whose
	// player's system would then be sent to Spansh.
	LiveCheck func(result map[string]any) []Finding
	// ShipFromFolder says that the call names a ship of its hand-built
	// folder by its id, in ship_id, and that, asked of a real journal
	// folder, it takes its ship from that folder instead: the live test
	// first calls ShipListTool with no argument, of the same program, and
	// makes the call with the arguments LiveArgs gives from that answer. An
	// id of a hand-built folder is no ship of the real player's.
	ShipFromFolder bool
}

// ShipListTool is the tool a live call that takes its ship from the real
// journal folder asks first, with no argument: its answer gives the ids of
// the player's ships, in ships and in flying. It is a state tool, never a
// search.
const ShipListTool = "stored_ships"

// shipIDArg is the argument that names a ship by its id.
const shipIDArg = "ship_id"

// ErrNoLiveShipID is LiveArgs' error when the answer it is given names a
// ship by an id that is not a whole number of 0 or more. Its text holds no
// value of the answer.
var ErrNoLiveShipID = errors.New("scenarios: the answer of " + ShipListTool + " gives a ship id that is not a whole number of 0 or more")

// LiveArgs returns the arguments of s's call as it is asked of a real
// journal folder, given the answer of ShipListTool asked of the same program
// first, decoded from its JSON text, with numbers as float64 or as
// json.Number. For a scenario that takes its ship from the folder, ship_id
// is the id of the first row of ships; with no row, the id of flying; and
// with neither, ship_id is left out. The id is passed on as the whole number
// the answer gave, without loss, as a uint64, and 0 as 0; the hand-built
// folder's id is never passed on. Every other argument is s's own. For
// another scenario, the arguments are s's own, whatever the answer. It
// returns ErrNoLiveShipID when the id it would pass on is not a whole number
// of 0 or more.
func (s Scenario) LiveArgs(shipList map[string]any) (map[string]any, error) {
	if !s.ShipFromFolder {
		return maps.Clone(s.Args), nil
	}
	args := make(map[string]any, len(s.Args))
	for k, v := range s.Args {
		if k != shipIDArg {
			args[k] = v
		}
	}
	raw, named := liveShipID(shipList)
	if !named {
		return args, nil
	}
	id, ok := wholeID(raw)
	if !ok {
		return nil, ErrNoLiveShipID
	}
	args[shipIDArg] = id
	return args, nil
}

// liveShipID returns the id an answer of ShipListTool names a ship by: that
// of the first row of ships, or, with no row, that of flying; false when it
// has neither. A flying that holds no id names no ship: the tool leaves the
// id out when the journals have not given the id of the ship flown.
func liveShipID(answer map[string]any) (any, bool) {
	if rows, ok := answer[shipRows].([]any); ok && len(rows) > 0 {
		row, _ := rows[0].(map[string]any)
		return row["id"], true
	}
	if flying, ok := answer["flying"].(map[string]any); ok {
		if id, present := flying["id"]; present {
			return id, true
		}
	}
	return nil, false
}

// maxExactFloat is the largest whole number a float64 holds with every whole
// number below it: 2^53.
const maxExactFloat = 1 << 53

// wholeID returns raw as a ship's id: a json.Number that is a whole number
// of 0 or more that fits a uint64, or a float64 that is a whole number from
// 0 to 2^53, below which a float64 loses none. It is false for anything
// else.
func wholeID(raw any) (uint64, bool) {
	switch v := raw.(type) {
	case json.Number:
		n, err := strconv.ParseUint(string(v), 10, 64)
		return n, err == nil
	case float64:
		if v >= 0 && v <= maxExactFloat && v == math.Trunc(v) {
			return uint64(v), true
		}
	}
	return 0, false
}

// SetID returns the id under which the scenario's recorded set is kept, for
// Set: the scenario named by SetOf, or else the scenario's own.
func (s Scenario) SetID() string {
	if s.SetOf != "" {
		return s.SetOf
	}
	return s.ID
}

// HasSet reports whether the scenario has a recorded Spansh set, which
// Set(s.SetID()) returns. A scenario has a recorded set, a journal folder,
// or both.
func (s Scenario) HasSet() bool {
	_, err := Set(s.SetID())
	return err == nil
}

// HasRows reports whether s.Tool's answers hold a list of rows. A tool whose
// answer is one figure, such as a distance, has none.
func (s Scenario) HasRows() bool {
	_, ok := rowsKeys[s.Tool]
	return ok
}

// Rows returns the rows of result, an answer to s's call decoded from its
// JSON text: the list under the property that s.Tool's answers hold their
// rows in. It returns nil when result has no such list, and always for a
// tool whose answer has no rows.
func (s Scenario) Rows(result map[string]any) []any {
	if !s.HasRows() {
		return nil
	}
	rows, _ := result[rowsKeys[s.Tool]].([]any)
	return rows
}

// All returns every scenario, in the order of docs/acceptance-questions.md.
func All() []Scenario {
	return []Scenario{
		{
			ID:       "S1",
			Question: "Where is the nearest raw material trader to Sol with a large landing pad?",
			Tool:     "find_stations",
			Args: map[string]any{
				"reference_system": "Sol",
				"material_trader":  []string{"raw"},
				"large_pad_only":   true,
			},
			WantRows: true,
			Check:    nearestRawTraderWithLargePad,
		},
		{
			ID:       "S2",
			Question: "Is there a Guardian technology broker within 100 ly of Shinrarta Dezhra that is not on a planet and is less than 2,000 ls from the star?",
			Tool:     "find_stations",
			Args: map[string]any{
				"reference_system":  "Shinrarta Dezhra",
				"technology_broker": []string{"guardian"},
				"max_distance_ly":   100,
				"location":          "orbital",
				"max_arrival_ls":    2000,
			},
			WantRows: false,
			Check: eachRow(anyOrder,
				fieldIs("technology_broker", "guardian"),
				atMost("distance_ly", 100),
				fieldIs("planetary", false),
				atMost("arrival_ls", 2000),
			),
		},
		{
			ID:       "S3",
			Question: "Where is the nearest Record Cleaner to Deciat? I do not want a fleet carrier.",
			Tool:     "find_stations",
			Args: map[string]any{
				"reference_system": "Deciat",
				"services":         []string{"record_cleaner"},
			},
			WantRows: true,
			Check: eachRow(byDistance,
				listHas("services", "record_cleaner"),
				fieldIsNot("kind", "fleet_carrier"),
			),
		},
		{
			ID:       "S4",
			Question: "Which stations in Sol have a shipyard?",
			Tool:     "find_stations",
			Args: map[string]any{
				"reference_system":      "Sol",
				"reference_system_only": true,
				"services":              []string{"shipyard"},
			},
			WantRows: true,
			Check: eachRow(anyOrder,
				fieldIs("system", "Sol"),
				atMost("distance_ly", 0),
				listHas("services", "shipyard"),
			),
		},
		{
			ID:       "S5",
			Question: "What services does Jameson Memorial in Shinrarta Dezhra offer?",
			Tool:     "find_stations",
			Args: map[string]any{
				"reference_system":      "Shinrarta Dezhra",
				"station_name":          "Jameson Memorial",
				"reference_system_only": true,
			},
			WantRows: true,
			Check: eachRow(anyOrder,
				fieldIs("name", "Jameson Memorial"),
				fieldIs("system", "Shinrarta Dezhra"),
			),
		},
		{
			ID:       "S6",
			Question: "Where is the nearest raw material trader with a large landing pad?",
			Tool:     "find_stations",
			// S1's call with no reference system: the player is in Sol, S1's
			// system, so the server sends Spansh S1's requests, body for
			// body, and S1's set answers them.
			Args: map[string]any{
				"material_trader": []string{"raw"},
				"large_pad_only":  true,
			},
			WantRows: true,
			SetOf:    "S1",
			Journals: currentSystemFolder,
			Check: all(
				nearestRawTraderWithLargePad,
				startedFromThePlayersSystem("find_stations"),
			),
		},
		{
			ID:       "S7",
			Question: "Which stations in Sol does the faction Mother Gaia control?",
			Tool:     "find_stations",
			Args: map[string]any{
				"reference_system":      "Sol",
				"reference_system_only": true,
				"controlling_faction":   "Mother Gaia",
			},
			WantRows: true,
			Check: eachRow(anyOrder,
				fieldIs("system", "Sol"),
				fieldIs("controlling_faction", motherGaia),
			),
		},
		{
			ID:       "S8",
			Question: "Which stations within 30 ly of Sol prohibit Narcotics?",
			Tool:     "find_stations",
			Args: map[string]any{
				"reference_system":     "Sol",
				"max_distance_ly":      30,
				"prohibited_commodity": "Narcotics",
			},
			WantRows: true,
			// The search uses no filter whose list the warning covers, so a
			// right answer has no warnings.
			Check: all(
				eachRow(byDistance,
					atMost("distance_ly", 30),
					fieldIs("kind", "station"),
					bodyOnlyOnASurface,
				),
				resultLacks("warnings"),
			),
		},
		{
			ID:       "S9",
			Question: "Which surface outposts and ports within 60 ly of Sol have a criminal government and data reported since 9 December 2026, and on which body is each?",
			Tool:     "find_stations",
			Args: map[string]any{
				"reference_system": "Sol",
				"max_distance_ly":  60,
				"station_types":    []string{"planetary_outpost", "planetary_port"},
				"government":       []string{"criminal"},
				"updated_after":    "2026-12-09",
			},
			WantRows: true,
			// Nothing is asserted of warnings: a right answer holds one if
			// Spansh's government list gains a value the server does not map.
			Check: eachRow(byDistance,
				atMost("distance_ly", 60),
				fieldIsOneOf("type", "Planetary Outpost", "Planetary Port"),
				fieldIs("government", "criminal"),
				notBefore("updated_at", time.Date(2026, time.December, 9, 0, 0, 0, 0, time.UTC)),
				bodyOnlyOnASurface,
			),
		},
		{
			// The access narrows the fleet carriers alone: an ordinary
			// station stays, and has no access. The server leaves the other
			// carriers out of the page itself, so an answer can show fewer
			// rows than the ten its page looked at.
			ID:       "S10",
			Question: "Which stations within 20 ly of Colonia can repair my ship? Count a fleet carrier only if anyone may dock at it.",
			Tool:     "find_stations",
			Args: map[string]any{
				"reference_system":       "Colonia",
				"max_distance_ly":        20,
				"services":               []string{"repair"},
				"include_fleet_carriers": true,
				"carrier_docking_access": []string{"all"},
			},
			WantRows: true,
			Check: all(
				eachRow(byDistance,
					atMost("distance_ly", 20),
					listHas("services", "repair"),
					fieldIsOneOf("kind", "station", "fleet_carrier"),
					carrierAccessIsOneOf("all"),
				),
				resultPasses(atLeast("stations_scanned", 1)),
				scannedIsShownPlusDropped(stationRows, 10),
			),
		},
		{
			// The body's name is looked up and the stations asked by its id, so
			// it may be typed in any capitals. A body is named for a station on
			// a surface alone.
			ID:       "S11",
			Question: "Which stations are on the surface of Mercury?",
			Tool:     "find_stations",
			Args: map[string]any{
				"reference_system": "Sol",
				"body_name":        "mercury",
				"max_distance_ly":  20,
			},
			WantRows: true,
			Check: eachRow(byDistance,
				atMost("distance_ly", 20),
				fieldIs("body", "Mercury"),
				fieldIs("planetary", true),
			),
		},
		{
			// Sorted by a visit figure, the highest first. A row shows the
			// figure in sort_value alone, since the call sorts by it and sets
			// no limit on it.
			ID:       "S12",
			Question: "Which stations within 50 ly of Sol were visited most in the last six hours?",
			Tool:     "find_stations",
			Args: map[string]any{
				"reference_system": "Sol",
				"max_distance_ly":  50,
				"sort_by":          "visits_6h",
				"sort_direction":   "descending",
			},
			WantRows: true,
			Check: eachRow(falling("sort_value"),
				atMost("distance_ly", 50),
				atLeast("sort_value", 0),
			),
		},
		{
			ID:       "M1",
			Question: "Where can I buy Tritium cheapest within 50 ly of Sol, with at least 1,000 in stock?",
			Tool:     "find_commodity_markets",
			Args: map[string]any{
				"reference_system": "Sol",
				"commodity":        "Tritium",
				"intent":           "buy",
				"min_quantity":     1000,
				"max_distance_ly":  50,
			},
			WantRows: true,
			Check: all(
				resultIs("commodity", "Tritium"),
				eachRow(rising("price_cr"),
					atLeast("quantity", 1000),
					atMost("distance_ly", 50),
					atMost("market_age_hours", 72),
					fieldIs("kind", "station"),
				),
			),
		},
		{
			ID:       "M2",
			Question: "Where is the best place to sell Platinum within 100 ly of Sol? I need a large pad and demand for at least 500.",
			Tool:     "find_commodity_markets",
			Args: map[string]any{
				"reference_system": "Sol",
				"commodity":        "Platinum",
				"intent":           "sell",
				"min_quantity":     500,
				"max_distance_ly":  100,
				"large_pad_only":   true,
			},
			WantRows: true,
			Check: all(
				resultIs("commodity", "Platinum"),
				eachRow(falling("price_cr"),
					atLeast("quantity", 500),
					atMost("distance_ly", 100),
					fieldIs("largest_pad", "large"),
				),
			),
		},
		{
			ID:       "M3",
			Question: "I need 200 Agronomic Treatment. Which is the nearest station to Lave that sells it, going by data no more than a day old?",
			Tool:     "find_commodity_markets",
			Args: map[string]any{
				"reference_system": "Lave",
				"commodity":        "Agronomic Treatment",
				"intent":           "buy",
				"min_quantity":     200,
				"max_age_days":     1,
				"sort_by":          "distance",
			},
			WantRows: false,
			Check: eachRow(byDistance,
				atLeast("quantity", 200),
				atMost("market_age_hours", 24),
			),
		},
		{
			ID:       "M4",
			Question: "Which rare goods can I buy within 30 ly of Lave, and at which stations?",
			Tool:     "find_commodity_markets",
			Args: map[string]any{
				"reference_system": "Lave",
				"rare_goods":       true,
				"max_distance_ly":  30,
			},
			// A day on which no home station's market lists its rare good is
			// a correct empty answer: Spansh's marks stand on the entries of
			// a market.
			WantRows: false,
			Check: all(
				resultIs("rare_goods", true),
				eachRow(byDistance,
					atMost("distance_ly", 30),
					fieldIsNot("kind", "fleet_carrier"),
					// 30 days, the default age of a rare goods search.
					atMost("market_age_hours", 720),
					eachEntry("home_rare_goods",
						fieldHasText("commodity"),
						atLeast("price_cr", 0),
						atLeast("supply", 0),
					),
				),
			),
		},
		{
			ID:       "M5",
			Question: "Where can I buy Lavian Brandy within 30 ly of Lave, and is that the station it comes from?",
			Tool:     "find_commodity_markets",
			Args: map[string]any{
				"reference_system": "Lave",
				"commodity":        "Lavian Brandy",
				"intent":           "buy",
				"max_distance_ly":  30,
				"sort_by":          "distance",
			},
			// A day on which the one station lists no supply is a correct
			// empty answer.
			WantRows: false,
			Check: all(
				resultIs("commodity", "Lavian Brandy"),
				eachRow(byDistance,
					atMost("distance_ly", 30),
					fieldIsNot("kind", "fleet_carrier"),
					fieldIs("rare_good", true),
				),
			),
		},
		{
			// Station filters joined with a commodity, in one search. A row
			// shows the trader it was matched on and not the services, so the
			// golden request and the server's own check of each row hold
			// them.
			ID:       "M6",
			Question: "Where within 60 ly of Sol can I sell Gold at a station that also has Universal Cartographics and a raw material trader?",
			Tool:     "find_commodity_markets",
			Args: map[string]any{
				"reference_system": "Sol",
				"commodity":        "Gold",
				"intent":           "sell",
				"max_distance_ly":  60,
				"services":         []string{"universal_cartographics"},
				"material_trader":  []string{"raw"},
			},
			WantRows: true,
			Check: all(
				resultIs("commodity", "Gold"),
				eachRow(falling("price_cr"),
					atMost("distance_ly", 60),
					atLeast("quantity", 2),
					atMost("market_age_hours", 72),
					fieldIs("kind", "station"),
					fieldIs("material_trader", "raw"),
				),
			),
		},
		{
			// A carrier of unknown access is kept because the call asks for
			// it, and its row says unknown, never that it is open.
			ID:       "M7",
			Question: "Where within 100 ly of Colonia can I buy at least 1,000 Tritium cheapest, going by data up to 30 days old? Show up to 25, and count a fleet carrier if anyone may dock at it or if it is not known who may.",
			Tool:     "find_commodity_markets",
			Args: map[string]any{
				"reference_system":       "Colonia",
				"commodity":              "Tritium",
				"intent":                 "buy",
				"min_quantity":           1000,
				"max_distance_ly":        100,
				"max_age_days":           30,
				"limit":                  25,
				"include_fleet_carriers": true,
				"carrier_docking_access": []string{"all", "unknown"},
			},
			WantRows: true,
			Check: all(
				resultIs("commodity", "Tritium"),
				eachRow(rising("price_cr"),
					atLeast("quantity", 1000),
					atMost("distance_ly", 100),
					atMost("market_age_hours", 720),
					fieldIsOneOf("kind", "station", "fleet_carrier"),
					carrierAccessIsOneOf("all", "unknown"),
				),
				resultPasses(atLeast("stations_scanned", 1)),
				scannedIsShownPlusDropped(stationRows, 25),
			),
		},
		{
			// The price and the stock are those of the same offer, and with a
			// limit on the price the nearest station that meets it comes first.
			ID:       "M8",
			Question: "Where is the nearest station to Sol that sells at least 10,000 tons of Tritium for at most 51,000 credits a ton?",
			Tool:     "find_commodity_markets",
			Args: map[string]any{
				"reference_system": "Sol",
				"commodity":        "Tritium",
				"intent":           "buy",
				"min_quantity":     10000,
				"max_price_cr":     51000,
				"max_distance_ly":  50,
				"sort_by":          "distance",
			},
			WantRows: true,
			Check: all(
				resultIs("commodity", "Tritium"),
				eachRow(byDistance,
					atMost("distance_ly", 50),
					atLeast("price_cr", 1),
					atMost("price_cr", 51000),
					atLeast("quantity", 10000),
					atMost("market_age_hours", 72),
				),
			),
		},
		{
			// A rare good named in a rare goods search: the one station it
			// comes from, whether it has any in stock or not, with no other
			// rare good of that station beside it.
			ID:       "M9",
			Question: "Which station does Lavian Brandy come from?",
			Tool:     "find_commodity_markets",
			Args: map[string]any{
				"reference_system": "Sol",
				"rare_goods":       true,
				"commodity":        "Lavian Brandy",
			},
			// A day on which the home station's market does not list the good
			// is a correct empty answer, as for M4.
			WantRows: false,
			Check: all(
				resultIs("rare_goods", true),
				resultIs("commodity", "Lavian Brandy"),
				rowCountAtMost(stationRows, 1),
				eachRow(anyOrder,
					listFieldsAre("home_rare_goods", "commodity", "Lavian Brandy"),
					fieldIs("rare_good", true),
					fieldIs("home_station", true),
				),
			),
		},
		{
			ID:       "MK1",
			Question: "What does Daedalus in Sol buy and sell?",
			Tool:     "station_market",
			Args: map[string]any{
				"station_name":     "Daedalus",
				"reference_system": "Sol",
			},
			WantRows: true,
			Check:    marketOf("Daedalus"),
		},
		{
			ID:       "MK2",
			Question: "Which goods are banned at Abraham Lincoln in Sol?",
			Tool:     "station_market",
			Args: map[string]any{
				"station_name":     "Abraham Lincoln",
				"reference_system": "Sol",
			},
			// The question is of the goods banned, which Spansh lists for
			// only some stations: an answer with no commodity can be right.
			WantRows: false,
			Check:    all(marketOf("Abraham Lincoln"), prohibitedListOrNote),
		},
		{
			ID:       "P1",
			Question: "Which is the nearest station to Sol that sells a Python Mk II?",
			Tool:     "find_ships_and_modules",
			Args: map[string]any{
				"reference_system": "Sol",
				"ships":            []string{"Python Mk II"},
			},
			WantRows: true,
			Check: eachRow(byDistance,
				// Spansh spells it without a space, and Python is another ship.
				listHasEntry("ships", map[string]any{"name": "Python MkII"}),
				atMost("shipyard_age_days", 30),
			),
		},
		{
			ID:       "P2",
			Question: "Where is the nearest 5A frame shift drive to Deciat?",
			Tool:     "find_ships_and_modules",
			Args: map[string]any{
				"reference_system": "Deciat",
				"modules":          []any{map[string]any{"name": "Frame Shift Drive", "class": 5, "rating": "A"}},
			},
			WantRows: true,
			Check: eachRow(byDistance,
				listHasEntry("modules", map[string]any{"name": "Frame Shift Drive", "class": 5.0, "rating": "A"}),
				atMost("outfitting_age_days", 30),
			),
		},
		{
			ID:       "P3",
			Question: "Where near Sol can I buy a 6A fuel scoop and a 5D life support in one stop, with a large pad?",
			Tool:     "find_ships_and_modules",
			Args: map[string]any{
				"reference_system": "Sol",
				"modules": []any{
					map[string]any{"name": "Fuel Scoop", "class": 6, "rating": "A"},
					map[string]any{"name": "Life Support", "class": 5, "rating": "D"},
				},
				"large_pad_only": true,
			},
			WantRows: true,
			Check: eachRow(anyOrder,
				listHasEntry("modules", map[string]any{"name": "Fuel Scoop", "class": 6.0, "rating": "A"}),
				listHasEntry("modules", map[string]any{"name": "Life Support", "class": 5.0, "rating": "D"}),
				fieldIs("largest_pad", "large"),
			),
		},
		{
			// A station filter joined with a module, in one search. A row
			// shows the broker it was matched on.
			ID:       "P4",
			Question: "Which stations within 60 ly of Sol sell a 5A frame shift drive and have a human technology broker?",
			Tool:     "find_ships_and_modules",
			Args: map[string]any{
				"reference_system":  "Sol",
				"modules":           []any{map[string]any{"name": "Frame Shift Drive", "class": 5, "rating": "A"}},
				"max_distance_ly":   60,
				"technology_broker": []string{"human"},
			},
			WantRows: true,
			Check: eachRow(byDistance,
				atMost("distance_ly", 60),
				listHasEntry("modules", map[string]any{"name": "Frame Shift Drive", "class": 5.0, "rating": "A"}),
				atMost("outfitting_age_days", 30),
				fieldIs("technology_broker", "human"),
			),
		},
		{
			// An offer for which Spansh gives no price meets no limit, so each
			// row gives the ship's price.
			ID:       "P5",
			Question: "Where within 50 ly of Sol can I buy a Python for less than 50 million credits?",
			Tool:     "find_ships_and_modules",
			Args: map[string]any{
				"reference_system":  "Sol",
				"ships":             []string{"Python"},
				"max_ship_price_cr": 50000000,
				"max_distance_ly":   50,
			},
			WantRows: true,
			Check: eachRow(byDistance,
				atMost("distance_ly", 50),
				listHasEntryThat("ships",
					fieldsAre(map[string]any{"name": "Python"}),
					numberAtLeast("price_cr", 1),
					numberAtMost("price_cr", 50000000),
				),
				atMost("shipyard_age_days", 30),
			),
		},
		{
			ID:       "B1",
			Question: "Which landable bodies within 50 ly of Sol have at least 1% Polonium?",
			Tool:     "find_bodies",
			Args: map[string]any{
				"reference_system": "Sol",
				"max_distance_ly":  50,
				"landable":         true,
				"materials":        []any{map[string]any{"name": "Polonium", "min_percent": 1}},
			},
			WantRows: true,
			Check: eachBody(byDistance,
				fieldIs("landable", true),
				atMost("distance_ly", 50),
				listHasEntryThat("materials", fieldsAre(map[string]any{"name": "Polonium"}), numberAtLeast("percent", 1)),
			),
		},
		{
			ID:       "B2",
			Question: "Which bodies within 100 ly of Sol have three or more biological signals?",
			Tool:     "find_bodies",
			Args: map[string]any{
				"reference_system": "Sol",
				"max_distance_ly":  100,
				"signals":          []any{map[string]any{"kind": "biological", "min_count": 3}},
			},
			WantRows: true,
			Check: eachBody(anyOrder,
				atMost("distance_ly", 100),
				listHasEntryThat("signals", fieldsAre(map[string]any{"kind": "biological"}), numberAtLeast("count", 3)),
			),
		},
		{
			ID:       "B3",
			Question: "Where are the nearest Painite hotspots to Sol?",
			Tool:     "find_bodies",
			Args: map[string]any{
				"reference_system": "Sol",
				"ring_hotspots":    []any{map[string]any{"mineral": "Painite"}},
			},
			WantRows: true,
			Check: eachBody(byDistance,
				// One ring must hold the hotspot: hotspots of two rings are
				// not added together.
				listHasEntryThat("rings", holding("hotspots", fieldsAre(map[string]any{"mineral": "Painite"}), numberAtLeast("count", 1))),
			),
		},
		{
			ID:       "B4",
			Question: "Which landable bodies within 100 ly of Sol have water geysers and no atmosphere?",
			Tool:     "find_bodies",
			Args: map[string]any{
				"reference_system": "Sol",
				"max_distance_ly":  100,
				"landable":         true,
				// Each strength of a kind of volcanism is a name of its own.
				"volcanism":   []string{"Major Water Geysers", "Water Geysers", "Minor Water Geysers"},
				"atmospheres": []string{"No atmosphere"},
			},
			WantRows: true,
			Check: eachBody(byDistance,
				fieldIs("landable", true),
				atMost("distance_ly", 100),
				fieldIs("atmosphere", "No atmosphere"),
				fieldIsOneOf("volcanism", "Major Water Geysers", "Water Geysers", "Minor Water Geysers"),
			),
		},
		{
			// A ring type with the Powerplay state of the body's system. A
			// body's row has no list of the system's Powers, and Spansh names
			// a controlling Power for some unoccupied systems, so the check
			// asks nothing of system_controlling_power.
			ID:       "B5",
			Question: "Which bodies within 100 ly of Sol have an icy ring and lie in a system no Power controls?",
			Tool:     "find_bodies",
			Args: map[string]any{
				"reference_system":   "Sol",
				"max_distance_ly":    100,
				"ring_types":         []string{"icy"},
				"system_power_state": []string{"unoccupied"},
			},
			WantRows: true,
			Check: eachBody(byDistance,
				atMost("distance_ly", 100),
				fieldIs("system_power_state", "unoccupied"),
				listHasEntryThat("rings", fieldsAre(map[string]any{"type": "icy"})),
			),
		},
		{
			// A ring type with the controlling Power of the body's system,
			// whatever its Powerplay state.
			ID:       "B6",
			Question: "Which bodies within 20 ly of Sol have an icy ring and lie in a system Jerome Archer controls?",
			Tool:     "find_bodies",
			Args: map[string]any{
				"reference_system":         "Sol",
				"max_distance_ly":          20,
				"ring_types":               []string{"icy"},
				"system_controlling_power": []string{"Jerome Archer"},
			},
			WantRows: true,
			Check: eachBody(byDistance,
				atMost("distance_ly", 20),
				fieldIs("system_controlling_power", "Jerome Archer"),
				listHasEntryThat("rings", fieldsAre(map[string]any{"type": "icy"})),
			),
		},
		{
			// Genera by the names exobiology_log gives, which the server
			// sends to Spansh under Spansh's own names; two genera mean
			// either. The check asserts no count and no body's name.
			ID:       "B7",
			Question: "Which bodies within 50 ly of Sol have Bacterium or Fungoida?",
			Tool:     "find_bodies",
			Args: map[string]any{
				"reference_system": "Sol",
				"max_distance_ly":  50,
				"genera":           []string{"bacterium", "fungoida"},
			},
			WantRows: true,
			Check: eachBody(byDistance,
				atMost("distance_ly", 50),
				listHasOneOf("genera", "bacterium", "fungoida"),
			),
		},
		{
			// Every word of the name is in the names of the system's other
			// bodies too, so more than one row means that the name was not
			// matched as a whole.
			ID:       "B8",
			Question: "What is known of the body Shinrarta Dezhra A 1?",
			Tool:     "find_bodies",
			Args: map[string]any{
				"reference_system": "Shinrarta Dezhra",
				"body_name":        "shinrarta dezhra a 1",
			},
			WantRows: true,
			Check: all(
				rowCount(bodyRows, 1),
				eachBody(anyOrder,
					fieldIs("name", "Shinrarta Dezhra A 1"),
					fieldIs("system", "Shinrarta Dezhra"),
				),
			),
		},
		{
			// Sorted by the share of one material, the highest first, with no
			// materials filter: a row shows the share in sort_value alone.
			// Spansh sorts a share by a rounded value, so a row may stand
			// before one whose share is higher by up to 0.0001.
			ID:       "B9",
			Question: "Which landable bodies within 50 ly of Sol have the highest share of Polonium?",
			Tool:     "find_bodies",
			Args: map[string]any{
				"reference_system": "Sol",
				"max_distance_ly":  50,
				"landable":         true,
				"sort_by":          "material_percent",
				"sort_name":        "Polonium",
				"sort_direction":   "descending",
			},
			WantRows: true,
			Check: eachBody(fallingThenWithout("sort_value", 0.0001),
				fieldIs("landable", true),
				atMost("distance_ly", 50),
			),
		},
		{
			ID:       "Y1",
			Question: "Which systems within 30 ly of Sol have a faction in Boom?",
			Tool:     "find_systems",
			Args: map[string]any{
				"reference_system": "Sol",
				"max_distance_ly":  30,
				"faction_states":   []string{"Boom"},
			},
			WantRows: true,
			Check: eachSystem(byDistance,
				atMost("distance_ly", 30),
				// Spansh's filter matches a faction's main state; a faction
				// whose active states hold Boom is in Boom too.
				listHasEntryThat("factions", either(
					fieldsAre(map[string]any{"state": "Boom"}),
					entryListHas("active_states", "Boom"),
				)),
			),
		},
		{
			ID:       "Y2",
			Question: "Which high-security Empire systems are within 50 ly of Achenar?",
			Tool:     "find_systems",
			Args: map[string]any{
				"reference_system": "Achenar",
				"max_distance_ly":  50,
				"allegiance":       []string{"empire"},
				"security":         []string{"high"},
			},
			WantRows: true,
			Check: eachSystem(anyOrder,
				fieldIs("allegiance", "empire"),
				fieldIs("security", "high"),
				atMost("distance_ly", 50),
			),
		},
		{
			ID:       "Y3",
			Question: "Which systems within 40 ly of Sol does Jerome Archer control?",
			Tool:     "find_systems",
			Args: map[string]any{
				"reference_system":  "Sol",
				"max_distance_ly":   40,
				"controlling_power": []string{"Jerome Archer"},
			},
			WantRows: true,
			Check: eachSystem(anyOrder,
				fieldIs("controlling_power", "Jerome Archer"),
				atMost("distance_ly", 40),
			),
		},
		{
			ID:       "Y4",
			Question: "What is the security level of Achenar, and which Power controls it?",
			Tool:     "find_systems",
			Args: map[string]any{
				"reference_system":      "Achenar",
				"reference_system_only": true,
			},
			WantRows: true,
			Check: eachSystem(anyOrder,
				fieldIs("name", "Achenar"),
				atMost("distance_ly", 0),
			),
		},
		{
			ID:       "Y5",
			Question: "Which systems within 100 ly of Sol have a criminal security level?",
			Tool:     "find_systems",
			Args: map[string]any{
				"reference_system": "Sol",
				"max_distance_ly":  100,
				"security":         []string{"low_criminal", "medium_criminal", "high_criminal"},
			},
			WantRows: true,
			Check: eachSystem(anyOrder,
				fieldIsOneOf("security", "low_criminal", "medium_criminal", "high_criminal"),
				atMost("distance_ly", 100),
			),
		},
		{
			ID:       "Y6",
			Question: "Which systems is the faction Mother Gaia in, nearest to Sol first?",
			Tool:     "find_systems",
			Args: map[string]any{
				"reference_system": "Sol",
				"factions_present": []string{"Mother Gaia"},
			},
			WantRows: true,
			Check: eachSystem(byDistance,
				listHasEntryThat("factions", fieldsAre(map[string]any{"name": motherGaia})),
			),
		},
		{
			ID:       "Y7",
			Question: "Which systems does the faction Mother Gaia control, nearest to Sol first?",
			Tool:     "find_systems",
			Args: map[string]any{
				"reference_system":    "Sol",
				"controlling_faction": "Mother Gaia",
			},
			WantRows: true,
			Check: eachSystem(byDistance,
				fieldIs("controlling_faction", motherGaia),
				listHasEntryThat("factions", fieldsAre(map[string]any{"name": motherGaia, "controls_system": true})),
			),
		},
		{
			// Spansh has no filter for a faction that must be absent: the
			// server leaves the systems that list it out of the page. Mother
			// Gaia is Sol's own faction, so Sol is never shown.
			ID:       "Y8",
			Question: "Which systems within 15 ly of Sol is the faction Mother Gaia not in?",
			Tool:     "find_systems",
			Args: map[string]any{
				"reference_system": "Sol",
				"max_distance_ly":  15,
				"factions_absent":  []string{"Mother Gaia"},
			},
			WantRows: true,
			Check: all(
				eachSystem(byDistance,
					atMost("distance_ly", 15),
					fieldIsNot("name", "Sol"),
				),
				scannedIsShownPlusDropped(systemRows, 10),
			),
		},
		{
			// A system's whole list of Powers, whoever controls it. Spansh
			// names a controlling Power for some unoccupied systems, so the
			// check asks nothing of controlling_power.
			ID:       "Y9",
			Question: "Which unoccupied systems within 50 ly of Sol list Jerome Archer among their Powers?",
			Tool:     "find_systems",
			Args: map[string]any{
				"reference_system": "Sol",
				"max_distance_ly":  50,
				"power_state":      []string{"unoccupied"},
				"powers":           []string{"Jerome Archer"},
			},
			WantRows: true,
			Check: eachSystem(byDistance,
				atMost("distance_ly", 50),
				fieldIs("power_state", "unoccupied"),
				listHas("powers", "Jerome Archer"),
			),
		},
		{
			// A role for a named Power: every other Power's systems, in a
			// state a Power controls. The check states the rule itself.
			ID:       "Y10",
			Question: "Which systems within 15 ly of Sol could a pilot pledged to Jerome Archer undermine?",
			Tool:     "find_systems",
			Args: map[string]any{
				"reference_system": "Sol",
				"max_distance_ly":  15,
				"pledge_role":      "undermining",
				"role_power":       "Jerome Archer",
			},
			WantRows: true,
			Check: all(
				eachSystem(byDistance,
					atMost("distance_ly", 15),
					fieldIs("pledge_role", "undermining"),
					roleFollowsTheRule("Jerome Archer"),
				),
				rolePowerNamed("Jerome Archer"),
			),
		},
		{
			// Acquisition with a station's service: the unoccupied systems
			// that list the Power, each with a station that offers a market
			// and counts for it, which the row names. The check states the
			// rule of a role itself.
			ID:       "Y11",
			Question: "Which systems within 50 ly of Sol can Jerome Archer acquire that have a station with a market?",
			Tool:     "find_systems",
			Args: map[string]any{
				"reference_system": "Sol",
				"max_distance_ly":  50,
				"pledge_role":      "acquisition",
				"role_power":       "Jerome Archer",
				"station_service":  "market",
			},
			WantRows: true,
			Check: all(
				eachSystem(byDistance,
					atMost("distance_ly", 50),
					fieldIs("power_state", "unoccupied"),
					listHas("powers", "Jerome Archer"),
					fieldIs("pledge_role", "acquisition"),
					roleFollowsTheRule("Jerome Archer"),
					matchingStationGiven,
				),
				rolePowerNamed("Jerome Archer"),
			),
		},
		{
			// No system and no Power named: the search starts from the
			// player's system and is for the Power they are pledged to, both
			// read from the folder powerplay, whose player is in Sol and
			// pledged to a Power that does not exist in the game. Its set is
			// Y3's, edited by hand for that Power; nothing was recorded.
			ID:       "Y12",
			Question: "Which systems within 40 ly does my Power control?",
			Tool:     "find_systems",
			Args: map[string]any{
				"max_distance_ly": 40,
				"pledge_role":     "reinforcement",
			},
			WantRows: true,
			Journals: powerplayFolder,
			Check: all(
				eachSystem(byDistance,
					atMost("distance_ly", 40),
					fieldIs("controlling_power", powerplayPower),
					fieldIs("pledge_role", "reinforcement"),
					roleFollowsTheRule(powerplayPower),
				),
				startedFromThePlayersSystem("find_systems"),
				pledgedPowerGiven(powerplayPower),
			),
		},
		{
			// One system's row, marked with its role for a named Power,
			// which leaves no row out.
			ID:       "Y13",
			Question: "What role does Sol have for a pilot pledged to Jerome Archer?",
			Tool:     "find_systems",
			Args: map[string]any{
				"reference_system":      "Sol",
				"reference_system_only": true,
				"role_power":            "Jerome Archer",
			},
			WantRows: true,
			Check: all(
				eachSystem(anyOrder,
					fieldIs("name", "Sol"),
					atMost("distance_ly", 0),
					roleFollowsTheRule("Jerome Archer"),
				),
				rolePowerNamed("Jerome Archer"),
			),
		},
		{
			// A row shows Spansh's own words: Anarchy for the government the
			// input, and the game, call criminal.
			ID:       "Y14",
			Question: "Which systems within 60 ly of Sol have a criminal government and an extraction or refinery economy?",
			Tool:     "find_systems",
			Args: map[string]any{
				"reference_system": "Sol",
				"max_distance_ly":  60,
				"government":       []string{"criminal"},
				"primary_economy":  []string{"extraction", "refinery"},
			},
			WantRows: true,
			Check: eachSystem(byDistance,
				atMost("distance_ly", 60),
				fieldIs("government", "Anarchy"),
				fieldIsOneOf("primary_economy", "Extraction", "Refinery"),
			),
		},
		{
			// The faction that has the influence is among those the row lists.
			ID:       "Y15",
			Question: "In which systems within 60 ly of Sol does one minor faction hold at least 70% of the influence?",
			Tool:     "find_systems",
			Args: map[string]any{
				"reference_system":              "Sol",
				"max_distance_ly":               60,
				"min_faction_influence_percent": 70,
			},
			WantRows: true,
			Check: eachSystem(byDistance,
				atMost("distance_ly", 60),
				listHasEntryThat("factions", numberAtLeast("influence_percent", 70)),
			),
		},
		{
			// One and the same station has the shipyard, the pad and the
			// distance. A row does not show the service, so the golden request
			// and the adapter's own check of each row hold it.
			ID:       "Y16",
			Question: "Which systems within 50 ly of Sol have a shipyard with a large pad within 100 ls of the arrival star?",
			Tool:     "find_systems",
			Args: map[string]any{
				"reference_system":       "Sol",
				"max_distance_ly":        50,
				"station_service":        "shipyard",
				"station_large_pad_only": true,
				"max_station_arrival_ls": 100,
			},
			WantRows: true,
			Check: eachSystem(byDistance,
				atMost("distance_ly", 50),
				matchingStationGiven,
				objectPasses("matching_station",
					numberAtMost("arrival_ls", 100),
					fieldsAre(map[string]any{"largest_pad": "large"}),
				),
			),
		},
		{
			// Sorted by a control figure, the highest first. Just after the
			// weekly reset every figure can be 0, so the check asks for none
			// above it; a system no Power controls has no figure, and stands
			// after every one that has.
			ID:       "Y17",
			Question: "Which systems within 50 ly of Sol are being undermined the most?",
			Tool:     "find_systems",
			Args: map[string]any{
				"reference_system": "Sol",
				"max_distance_ly":  50,
				"sort_by":          "power_undermining",
				"sort_direction":   "descending",
			},
			WantRows: true,
			Check: eachSystem(falling("sort_value"),
				atMost("distance_ly", 50),
				fieldHasText("controlling_power"),
				fieldsAgree("sort_value", "power_undermining"),
			),
		},
		{
			ID:       "T1",
			Question: "Where is the nearest neutron star to Sol that is the main star of its system?",
			Tool:     "find_stars",
			Args: map[string]any{
				"reference_system": "Sol",
				"kinds":            []string{"neutron_star"},
				"main_star_only":   true,
			},
			WantRows: true,
			Check: eachStar(byDistance,
				fieldIs("kind", "neutron_star"),
				fieldIs("main_star", true),
			),
		},
		{
			ID:       "T2",
			Question: "Which white dwarfs are within 100 ly of Achenar?",
			Tool:     "find_stars",
			Args: map[string]any{
				"reference_system": "Achenar",
				"max_distance_ly":  100,
				"kinds":            []string{"white_dwarf"},
			},
			WantRows: true,
			Check: eachStar(anyOrder,
				// One kind that is eleven subtypes: the row's subtype names
				// its class, and its kind is the one asked for.
				fieldIs("kind", "white_dwarf"),
				atMost("distance_ly", 100),
			),
		},
		{
			ID:       "T3",
			Question: "Which systems within 15 ly of Barnard's Star have a main star I can scoop fuel from?",
			Tool:     "find_stars",
			Args: map[string]any{
				"reference_system": "Barnard's Star",
				"max_distance_ly":  15,
				// The scoopable kinds, written out: this package imports no
				// project package, so it cannot ask search for them.
				"kinds":          []string{"o", "b", "a", "f", "g", "k", "m"},
				"main_star_only": true,
			},
			WantRows: true,
			Check: eachStar(anyOrder,
				fieldIs("scoopable", true),
				fieldIs("main_star", true),
				atMost("distance_ly", 15),
			),
		},
		{
			// Sorted by mass, which no property of a row shows but
			// sort_value.
			ID:       "T4",
			Question: "Which are the most massive stars within 100 ly of Sol?",
			Tool:     "find_stars",
			Args: map[string]any{
				"reference_system": "Sol",
				"max_distance_ly":  100,
				"sort_by":          "solar_masses",
				"sort_direction":   "descending",
			},
			WantRows: true,
			Check: eachStar(fallingThenWithout("sort_value", 0),
				atMost("distance_ly", 100),
			),
		},
		{
			ID:       "SF1",
			Question: "Which minor factions are in Sol, and which of them controls it?",
			Tool:     "system_factions",
			Args: map[string]any{
				"system": "Sol",
			},
			WantRows: true,
			Check:    everyFactionOf("Sol"),
		},
		{
			ID:       "D1",
			Question: "How far is Colonia from Sol, and how many jumps is that at 60 ly a jump?",
			Tool:     "system_distance",
			Args: map[string]any{
				"from_system":   "Sol",
				"to_system":     "Colonia",
				"jump_range_ly": 60,
			},
			WantRows: false,
			// Spansh gives Sol as 0, 0, 0 and Colonia as -9530.5, -910.28125,
			// 19808.125: 22000.474 ly, which at 60 ly a jump is 366.67 jumps,
			// so 367.
			Check: all(
				resultIs("from_system", "Sol"),
				resultIs("to_system", "Colonia"),
				resultNear("distance_ly", solToColoniaLy, 0.01),
				resultIs("min_jumps", 367.0),
			),
		},
		{
			ID:       "D2",
			Question: "How far is Achenar from Sol?",
			Tool:     "system_distance",
			Args: map[string]any{
				"from_system": "Sol",
				"to_system":   "Achenar",
			},
			WantRows: false,
			// Spansh gives Achenar as 67.5, -119.46875, 24.84375: 139.4498 ly.
			// No jump range was given, so the answer has no jump count.
			Check: all(
				resultIs("from_system", "Sol"),
				resultIs("to_system", "Achenar"),
				resultNear("distance_ly", 139.45, 0.01),
				resultLacks("min_jumps"),
			),
		},
		{
			ID:       "D3",
			Question: "How far is Colonia from where I am?",
			Tool:     "system_distance",
			// D1's call with no first system and no jump range: the player is
			// in Sol, so the server makes D1's two system lookups, and D1's
			// set answers them.
			Args: map[string]any{
				"to_system": "Colonia",
			},
			WantRows: false,
			SetOf:    "D1",
			Journals: currentSystemFolder,
			// No jump range was given, so the answer has no jump count.
			Check: all(
				resultIs("from_system", "Sol"),
				resultIs("to_system", "Colonia"),
				resultNear("distance_ly", solToColoniaLy, 0.01),
				resultLacks("min_jumps"),
				startedFromThePlayersSystem("system_distance"),
			),
		},
		{
			ID: "RT1",
			Question: "Plot me a route from Sol to Maia with neutron star boosts, for a ship of 400 t with a 32 t tank, " +
				"a 5A SCO drive of 1,821.25 t optimal mass, a size 5 Guardian booster and 64 t of cargo, " +
				"refuelling at every star I can scoop from.",
			Tool: "plan_route",
			// Every figure the route needs is in the call, so no ship is read.
			Args: map[string]any{
				"from_system":                 "Sol",
				"to_system":                   "Maia",
				"use_neutron_stars":           true,
				"unladen_mass_t":              400,
				"fuel_capacity_t":             32,
				"drive":                       "5A SCO",
				"optimal_mass_t":              1821.25,
				"guardian_booster_ly":         10.5,
				"cargo_t":                     64,
				"refuel_every_scoopable_star": true,
			},
			WantRows: true,
			Check: all(
				solToMaiaRoute("given"),
				resultLacks("ship"),
			),
		},
		{
			ID:       "RT2",
			Question: "Plot a route to Maia with neutron star boosts for my ship, refuelling at every star I can scoop from.",
			Tool:     "plan_route",
			// RT1's route, with its start and every figure from the journals:
			// the player is in Sol and flies a ship of RT1's figures, so the
			// server sends RT1's requests, and RT1's set answers them.
			Args: map[string]any{
				"to_system":                   "Maia",
				"use_neutron_stars":           true,
				"refuel_every_scoopable_star": true,
			},
			WantRows: true,
			SetOf:    "RT1",
			Journals: routeShipFolder,
			Check: all(
				solToMaiaRoute("ship"),
				startedFromThePlayersSystem("plan_route"),
				resultHas("ship",
					fieldsAre(map[string]any{"id": float64(routeShipID), "type": routeShipType, "fuel_scoop_fitted": false}),
					entryTest(fieldHasText("loadout_as_of")),
					entryTest(fieldHasText("cargo_as_of")),
					entryTest(fieldAbsent("modules_changed_at")),
				),
				warningNames("no fuel scoop"),
				noTextHolds(routeShipName, routeShipIdent),
			),
		},
		{
			ID:       "CS1",
			Question: "Where am I right now, and am I docked?",
			Tool:     "commander_status",
			Args:     map[string]any{},
			Journals: commanderFolder,
			// The player logged in on foot in the station: the login says not
			// docked and names the station as the body.
			Check: all(
				resultIs("system", commanderSystem),
				resultIs("station", commanderStation),
				resultIs("docked", false),
				resultIs("on_foot", true),
				resultIs("game_state", "open"),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				knownOrListed("system", "place", nonEmptyText),
				shipNamesNotBlank("ship"),
			),
		},
		{
			ID:       "CS2",
			Question: "How many credits do I have?",
			Tool:     "commander_status",
			Args:     map[string]any{},
			Journals: commanderFolder,
			// Status.json is the closed game's, older than the login, so the
			// balance is the login's.
			Check: all(
				resultIs("credits", float64(commanderCredits)),
				resultIs("credits_source", "login"),
			),
			LiveCheck: liveChecks(
				knownOrListed("credits", "credits", numberNotBelowZero),
				creditsSourceIsASource,
				shipNamesNotBlank("ship"),
			),
		},
		{
			ID:       "CS3",
			Question: "What ship am I flying?",
			Tool:     "commander_status",
			Args:     map[string]any{},
			Journals: commanderFolder,
			// The newest login is on foot, so the ship is the one the older
			// file names, which the walk back finds.
			Check: resultHas("ship", fieldsAre(map[string]any{
				"name":  commanderShipName,
				"ident": commanderShipIdent,
				"type":  commanderShipType,
			})),
			LiveCheck: liveChecks(
				knownOrListed("ship", "ship", objectWithText("type")),
				shipNamesNotBlank("ship"),
			),
		},
		{
			ID:       "SL1",
			Question: "What engineering does my frame shift drive have, and how far through its grade is it?",
			Tool:     "ship_loadout",
			Args:     map[string]any{"modules": []string{"frame shift drive"}},
			Journals: loadoutFolder,
			WantRows: true,
			// The game's loadout has the drive at grade 4; the roll after it,
			// which no loadout line states, takes it to grade 5 at 20
			// percent, and keeps its experimental effect. The blueprint's
			// English name is the blueprints table's for FSD_LongRange.
			Check: all(
				rowFieldsAre(moduleRows, "slot", "FrameShiftDrive"),
				eachRowOf(moduleRows, anyOrder,
					fieldIs("blueprint", loadoutDriveBlueprint),
					fieldIsText("blueprint_name", loadoutDriveBlueprintName),
					fieldIs("grade", 5.0),
					fieldIs("grade_progress_percent", 20.0),
					fieldIs("experimental_effect", loadoutDriveEffect),
					listNotEmpty("modified_values"),
				),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				knownOrListed(moduleRows, "loadout", isList),
				rowsHaveText(moduleRows, "slot", "code"),
				rowNumberWithin(moduleRows, "grade", 1, 5),
				rowNumberWithin(moduleRows, "grade_progress_percent", 0, 100),
				shipNamesNotBlank("ship"),
			),
		},
		{
			ID:       "SL2",
			Question: "Which of my modules are not engineered yet?",
			Tool:     "ship_loadout",
			Args:     map[string]any{"engineering": "not_engineered"},
			Journals: loadoutFolder,
			WantRows: true,
			Check: all(
				rowFieldsAre(moduleRows, "slot", loadoutPlainSlots...),
				eachRowOf(moduleRows, anyOrder, fieldAbsent("blueprint")),
			),
			LiveCheck: liveChecks(
				knownOrListed(moduleRows, "loadout", isList),
				rowsLack(moduleRows, "blueprint"),
				shipNamesNotBlank("ship"),
			),
		},
		{
			ID:       "SL3",
			Question: "How much power do my modules draw, against what my power plant gives?",
			Tool:     "ship_loadout",
			Args:     map[string]any{},
			Journals: loadoutFolder,
			WantRows: true,
			// The plant is a stock one, so its capacity is the table's; the
			// file was written after the roll, so its draw is not stale.
			Check: resultHas("power", fieldsAre(map[string]any{
				"capacity_mw":     loadoutPlantCapacity,
				"capacity_source": "table",
				"draw_mw":         loadoutDraw,
				"draw_is_stale":   false,
			})),
			LiveCheck: liveChecks(
				powerIsSound,
				shipNamesNotBlank("ship"),
			),
		},
		{
			ID:       "SL4",
			Question: "What is my ship's jump range?",
			Tool:     "ship_loadout",
			Args:     map[string]any{},
			Journals: loadoutFolder,
			WantRows: true,
			// The roll after the game's loadout makes the figures older than
			// the modules, and the answer says from when.
			Check: all(
				resultIs("max_jump_range_ly", loadoutMaxJumpRange),
				resultGives("modules_changed_at"),
			),
			LiveCheck: liveChecks(
				knownOrAnyListed("max_jump_range_ly", []string{"loadout", "max_jump_range_ly"}, numberAboveZero),
				shipNamesNotBlank("ship"),
			),
		},
		{
			ID:       "SL5",
			Question: "What would it cost to rebuy my ship?",
			Tool:     "ship_loadout",
			Args:     map[string]any{},
			Journals: loadoutFolder,
			WantRows: true,
			// The rebuy cost is the game's loadout line's, which is not 0, so
			// no note is given; the roll after that line makes it older than
			// the modules, and the answer says from when.
			Check: all(
				resultIs("rebuy_cost_cr", float64(loadoutRebuy)),
				resultLacks("rebuy_cost_note"),
				resultGives("modules_changed_at"),
			),
			LiveCheck: liveChecks(
				knownOrAnyListed("rebuy_cost_cr", []string{"loadout", "rebuy_cost_cr"}, wholeNumberNotBelowZero),
				noteExactlyWhen("rebuy_cost_note", checkNoteWithZero, rebuyCostIsZero),
			),
		},
		{
			ID:       "SL6",
			Question: "How much ammunition do my weapons have?",
			Tool:     "ship_loadout",
			Args:     map[string]any{},
			Journals: loadoutFolder,
			WantRows: true,
			// The multi-cannon's clip and hopper are as the loadout line gave
			// them, and the roll on the drive after that line keeps them; the
			// pulse laser has none, and the answer says how old the figures
			// are.
			Check: all(
				someRowOf(moduleRows,
					fieldIs("slot", loadoutCannonSlot),
					fieldIs("ammo_in_clip", float64(loadoutCannonClip)),
					fieldIs("ammo_in_hopper", float64(loadoutCannonHopper)),
				),
				someRowOf(moduleRows,
					fieldIs("slot", loadoutLaserSlot),
					fieldAbsent("ammo_in_clip"),
					fieldAbsent("ammo_in_hopper"),
				),
				resultPasses(fieldHasText("ammunition_note")),
			),
			LiveCheck: liveChecks(
				knownOrListed(moduleRows, "loadout", isList),
				rowsWholeNotBelowZero(moduleRows, "ammo_in_clip", "ammo_in_hopper"),
				noteExactlyWhen("ammunition_note", checkNoteWithAmmunition, aRowHasAmmunition),
			),
		},
		{
			ID:       "SL7",
			Question: "What is fitted to my ship in storage, and how old is that?",
			Tool:     "ship_loadout",
			Args:     map[string]any{shipIDArg: hangarStoredID},
			Journals: hangarFolder,
			WantRows: true,
			// The stored ship's loadout is only in the older file: the game's
			// line has its drive at grade 3, and the roll after it, which no
			// loadout line states, takes it to grade 4, one roll of four done.
			// Its plant is a stock one, so its capacity is the table's; the
			// power file is the ship flown's, so no draw is given.
			Check: all(
				resultHas("ship", fieldsAre(map[string]any{
					"type": hangarStoredType, "name": hangarStoredName, "id": float64(hangarStoredID),
				})),
				resultIs("ship_in_storage", true),
				someRowOf(moduleRows,
					fieldIs("slot", "FrameShiftDrive"), fieldIs("blueprint", hangarDriveBlueprint),
					fieldIs("grade", 4.0), fieldIs("grade_progress_percent", hangarDriveProgress),
				),
				eachRowOf(moduleRows, anyOrder, fieldAbsent("power_mw")),
				resultGives("modules_changed_at"),
				resultGives("loadout_as_of"),
				resultHas("power",
					fieldsAre(map[string]any{"capacity_mw": hangarPlantCapacity, "capacity_source": "table"}),
					entryTest(fieldAbsent("draw_mw")),
					entryTest(fieldAbsent("draw_retracted_mw")),
					entryTest(fieldAbsent("draw_as_of")),
					entryTest(fieldAbsent("draw_is_stale")),
				),
				listedInNotKnown("power.draw_mw"),
				resultIs("rebuy_cost_cr", float64(hangarStoredRebuy)),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				knownOrListed("ship", "ship", objectWithText("type")),
				shipNamesNotBlank("ship"),
				knownOrListed(moduleRows, "loadout", isList),
				powerIsSound,
				storageFlagIsTrue,
				noDrawForAShipInStorage,
			),
			ShipFromFolder: true,
		},
		{
			ID:       "PR1",
			Question: "How many jumps are left on my plotted route, and which stars on it can I scoop fuel from?",
			Tool:     "plotted_route",
			Args:     map[string]any{},
			Journals: routeFolder,
			WantRows: true,
			// The route was plotted from its first stop, and the player has
			// made one jump of it, so the jumps are counted from its second.
			Check: all(
				resultIs("has_route", true),
				resultIs("on_route", true),
				resultIs("jumps_left", 3.0),
				resultIs("scoopable_stops_left", 1.0),
				rowFieldsAre(stopRows, "system", routeStopsAhead...),
				rowFieldsAre(stopRows, "scoopable", true, false, false),
				resultIs("player_system", routePlayerSystem),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				knownOrListed("has_route", "route", isBool),
				routeIsSound,
				playerSystemGivenWithARoute,
			),
		},
		{
			ID:       "MA1",
			Question: "How much Arsenic do I have, and how much more can I hold?",
			Tool:     "materials",
			Args:     map[string]any{"names": []string{"Arsenic"}},
			Journals: materialsFolder,
			WantRows: true,
			// The login's list holds 100 and a collection adds 3; Arsenic is
			// of grade 2, whose cap is 250.
			Check: all(
				rowFieldsAre(materialRows, "symbol", "arsenic"),
				eachRowOf(materialRows, anyOrder,
					fieldIs("count", float64(materialsArsenic)),
					fieldIs("cap", 250.0),
					fieldIs("room", 250.0-materialsArsenic),
					fieldIs("at_cap", false),
				),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				knownOrListed(materialRows, "materials", isList),
				rowCountUnlessListed(materialRows, "materials", 1),
				materialRowsAreSound,
				wholeAboveZeroWhenGiven("left_out_not_known"),
			),
		},
		{
			ID:       "MA2",
			Question: "Which of my materials are at their cap?",
			Tool:     "materials",
			Args:     map[string]any{"at_cap_only": true},
			Journals: materialsFolder,
			WantRows: true,
			// The clamp: 299 Iron and 3 collected is 300, the cap of a grade 1
			// material, not 302. The cap of the Ship Flight Data held is not
			// known, so it may be at its cap too: it is left out and counted.
			Check: all(
				rowFieldsAre(materialRows, "symbol", "iron"),
				eachRowOf(materialRows, anyOrder,
					fieldIs("count", 300.0),
					fieldIs("room", 0.0),
					fieldIs("at_cap", true),
				),
				resultIs("left_out_not_known", 1.0),
			),
			LiveCheck: liveChecks(
				knownOrListed(materialRows, "materials", isList),
				rowsFieldIs(materialRows, "at_cap", true),
				rowsFieldIs(materialRows, "room", 0.0),
				materialRowsAreSound,
				wholeAboveZeroWhenGiven("left_out_not_known"),
			),
		},
		{
			ID:       "MA3",
			Question: "Which grade 5 encoded materials do I have?",
			Tool:     "materials",
			Args:     map[string]any{"category": "encoded", "grade": 5},
			Journals: materialsFolder,
			WantRows: true,
			// The two grade 5 encoded materials of the list, by name; the
			// grade 5 manufactured one is left out.
			Check: all(
				rowFieldsAre(materialRows, "symbol", materialsGrade5Encoded...),
				rowFieldsAre(materialRows, "count", 7.0, 2.0),
			),
			LiveCheck: liveChecks(
				knownOrListed(materialRows, "materials", isList),
				rowsFieldIs(materialRows, "category", "encoded"),
				rowsFieldIs(materialRows, "grade", 5.0),
				materialRowsAreSound,
				wholeAboveZeroWhenGiven("left_out_not_known"),
			),
		},
		{
			ID:       "CG1",
			Question: "What is in my cargo hold, and how much room is left?",
			Tool:     "ship_cargo",
			Args:     map[string]any{},
			Journals: cargoFolder,
			WantRows: true,
			// Cargo.json is newer than the login's cargo line, so it is the
			// cargo; the capacity is the loadout's. The ship has a name and an
			// ident in the folder, and the answer gives neither.
			Check: all(
				shipIsTypeAndIDAlone(cargoShipType, cargoShipID),
				resultIs("cargo_source", "cargo_file"),
				resultIs("used_t", 10.0),
				resultIs("capacity_t", float64(cargoCapacity)),
				resultIs("room_t", float64(cargoCapacity)-10),
				rowFieldsAre(cargoRows, "code", "gold", "painite"),
				rowFieldsAre(cargoRows, "count", 8.0, 2.0),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				shipKnownOrListed,
				knownOrListed(cargoRows, "cargo", isList),
				cargoIsSound,
			),
		},
		{
			ID:       "CG2",
			Question: "Is any of my cargo stolen, and am I wanted?",
			Tool:     "ship_cargo",
			Args:     map[string]any{},
			Journals: cargoFolder,
			WantRows: true,
			// The painite is stolen; Status.json, written after the login,
			// says Clean.
			Check: all(
				shipIsTypeAndIDAlone(cargoShipType, cargoShipID),
				resultIs("stolen_total", 2.0),
				rowFieldsAre(cargoRows, "stolen_count", 0.0, 2.0),
				resultIs("legal_state", "Clean"),
			),
			LiveCheck: liveChecks(
				shipKnownOrListed,
				knownOrListed(cargoRows, "cargo", isList),
				stolenIsSound,
				knownOrListed("legal_state", "legal_state", nonEmptyText),
			),
		},
		{
			ID:       "CG3",
			Question: "Am I carrying any Powerplay goods?",
			Tool:     "ship_cargo",
			Args:     map[string]any{},
			Journals: powerplayCargoFolder,
			WantRows: true,
			// Cargo.json lists 6 units of a code of the Powerplay goods table,
			// with no display name, and 4 of gold, which is not on it.
			Check: all(
				shipIsTypeAndIDAlone(cargoShipType, powerplayCargoShipID),
				rowFieldsAre(cargoRows, "code", powerplayCargoGood, "gold"),
				rowFieldsAre(cargoRows, "powerplay_good", true, false),
				resultIs("powerplay_total", float64(powerplayCargoUnits)),
			),
			LiveCheck: liveChecks(
				shipKnownOrListed,
				knownOrListed(cargoRows, "cargo", isList),
				powerplayGoodsAreSound,
			),
		},
		{
			ID:       "EN1",
			Question: "Which engineers have I unlocked, and at what rank?",
			Tool:     "engineers",
			Args:     map[string]any{"status": "unlocked"},
			Journals: engineersFolder,
			WantRows: true,
			// The login's list unlocks two; Marco Qwent, invited in the list,
			// is unlocked at rank 1 by the line the game wrote after it, which
			// the list alone would not show.
			Check: all(
				rowFieldsAre(engineerRows, "name", "Elvira Martuuk", "Felicity Farseer", "Marco Qwent"),
				rowFieldsAre(engineerRows, "rank", 5.0, 3.0, 1.0),
				eachRowOf(engineerRows, anyOrder, fieldIs("status", "unlocked")),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				isAListOfRows(engineerRows),
				rowsFieldIs(engineerRows, "status", "unlocked"),
				rowNumberWithin(engineerRows, "rank", 0, 5),
				textWhenGiven("offers_read_as"),
			),
		},
		{
			ID:       "EN2",
			Question: "How far am I from rank 5 with Felicity Farseer?",
			Tool:     "engineers",
			Args:     map[string]any{"names": []string{"Felicity Farseer"}},
			Journals: engineersFolder,
			WantRows: true,
			// Her row in full: the rank and the percentage of the login's
			// list, and the table's grade for her frame shift drives.
			Check: all(
				rowFieldsAre(engineerRows, "name", "Felicity Farseer"),
				eachRowOf(engineerRows, anyOrder,
					fieldIs("status", "unlocked"),
					fieldIs("rank", 3.0),
					fieldIs("rank_progress_percent", 62.0),
					listHasEntry("offers", map[string]any{"module_group": "Frame Shift Drive", "max_grade": 5.0}),
				),
			),
			LiveCheck: liveChecks(
				rowCountIs(engineerRows, 1),
				knownOrListed("progress_as_of", "progress", nonEmptyText),
				rowsGivenUnlessListed(engineerRows, "status", "progress"),
				rowNumberWithin(engineerRows, "rank_progress_percent", 0, 100),
				textWhenGiven("offers_read_as"),
			),
		},
		{
			ID:       "EN3",
			Question: "Where is The Dweller, and how do I unlock them?",
			Tool:     "engineers",
			Args:     map[string]any{"names": []string{"The Dweller"}},
			Journals: engineersFolder,
			WantRows: true,
			// Known and not yet unlocked: no rank, and the table says where
			// and how.
			Check: all(
				rowFieldsAre(engineerRows, "name", "The Dweller"),
				eachRowOf(engineerRows, anyOrder,
					fieldIs("status", "known"),
					fieldIs("system", "Wyrd"),
					fieldHasText("base"),
					fieldHasText("how_to_get_invited"),
					fieldHasText("how_to_unlock"),
					fieldAbsent("rank"),
				),
			),
			LiveCheck: liveChecks(
				rowCountIs(engineerRows, 1),
				rowsHaveText(engineerRows, "system", "how_to_unlock"),
				textWhenGiven("offers_read_as"),
			),
		},
		{
			ID:       "EN4",
			Question: "What raises my rank with Felicity Farseer, and with Domino Green?",
			Tool:     "engineers",
			Args:     map[string]any{"names": []string{"Felicity Farseer", "Domino Green"}},
			Journals: engineersFolder,
			WantRows: true,
			// The table has a text for Felicity Farseer, who works on ships,
			// and none for Domino Green, who works on suits and hand weapons
			// on foot: his row says that it is not known.
			Check: all(
				rowFieldsAre(engineerRows, "name", "Domino Green", "Felicity Farseer"),
				rowFieldsAre(engineerRows, "on_foot", true, false),
				rowOf(engineerRows, 0, fieldStartsWith("how_to_raise_rank", "Not known")),
				rowOf(engineerRows, 1, fieldHolds("how_to_raise_rank", "exploration data")),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				isAListOfRows(engineerRows),
				rowsHaveText(engineerRows, "how_to_raise_rank"),
				textWhenGiven("offers_read_as"),
			),
		},
		{
			ID:       "EN5",
			Question: "Which engineers can work on my generator, and to what grade?",
			Tool:     "engineers",
			Args:     map[string]any{"offers": "generator"},
			Journals: engineersFolder,
			WantRows: true,
			// "generator" is read as Shield Generator, and the answer says so:
			// a player who meant the power plant can tell. The table has four
			// engineers who work on shield generators, by name, each with the
			// highest grade they offer on them.
			Check: all(
				resultIs("offers_read_as", engineersOffersReadAs),
				rowFieldsAre(engineerRows, "name", "Didi Vatermann", "Elvira Martuuk", "Lei Cheung", "Mel Brandon"),
				rowFieldsAre(engineerRows, "offers_max_grade", 3.0, 3.0, 5.0, 5.0),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				isAListOfRows(engineerRows),
				rowsHaveText(engineerRows, "name"),
				rowNumberWithin(engineerRows, "offers_max_grade", 1, 5),
				givenText("offers_read_as"),
			),
		},
		{
			ID:       "EP1",
			Question: "What am I missing to take my frame shift drive to grade 5 Increased Range with Mass Manager?",
			Tool:     "engineering_plan",
			Args: map[string]any{"entries": []any{map[string]any{
				"blueprint": "Increased Range", "target_grade": 5, "fitted_module": "frame shift drive", "experimental_effect": "Mass Manager",
			}}},
			Journals: planFolder,
			WantRows: true,
			// One of grade 3's three rolls is done, so two are left, then
			// four and five at rank 5, then one for the effect. Felicity
			// Farseer is the one unlocked engineer who offers the drive to
			// grade 5.
			Check: all(
				rowFieldsAre(planRows, "engineer", "Felicity Farseer"),
				eachRowOf(planRows, anyOrder,
					fieldIs("engineer_assumed", true),
					fieldIs("estimate", false),
					objectFieldsAre("starts_at", map[string]any{"grade": 3.0, "from": "loadout"}),
					listFieldsAre("grades", "rolls", 2.0, 4.0, 5.0),
					objectFieldsAre("experimental_effect", map[string]any{"rolls": 1.0}),
				),
				resultIs("rolls_total", 12.0),
				someRowOf(materialRows, above("shortfall", 0)),
				eachRowOf(materialRows, anyOrder, shortfallIsNeedLessHeld),
				// Every engineer of the folder is at rank 5, which rises no
				// more, so the count is exact.
				resultIs("estimate", false),
				resultLacks("rank_rise_note"),
				// The ship flown has a name and an ident in the folder, and a
				// call without ship_id gives neither.
				shipIsTypeAndIDAlone(planShipType, planShipID),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				shipKnownOrListed,
				knownOrListed(planRows, "loadout", isList),
				knownOrListed("rolls_total", "loadout", numberNotBelowZero),
				planMaterialsAreSound,
				estimatesAreSound,
				rankRiseNoteExactlyWhenEstimated,
				markedEntriesSayWhatToDoFirst,
			),
		},
		{
			ID:       "EP2",
			Question: "I want grade 5 Dirty Drive Tuning with Drag Drives on my thrusters and grade 5 Overcharged on my power plant. What do I need in all, and how many rolls?",
			Tool:     "engineering_plan",
			Args: map[string]any{"entries": []any{
				map[string]any{"blueprint": "Dirty Drive Tuning", "target_grade": 5, "fitted_module": "thrusters", "experimental_effect": "Drag Drives"},
				map[string]any{"blueprint": "Overcharged", "target_grade": 5, "fitted_module": "power plant"},
			}},
			Journals: planFolder,
			WantRows: true,
			// Neither module is engineered, so each takes 1 to 5 rolls at
			// rank 5, 15 each, and one more for the effect: 31. Professor
			// Palin is the one unlocked engineer who offers thrusters to grade
			// 5, and Hera Tani the one who offers power plants.
			Check: all(
				rowFieldsAre(planRows, "engineer", "Professor Palin", "Hera Tani"),
				eachRowOf(planRows, anyOrder,
					fieldIs("engineer_assumed", true),
					fieldIs("estimate", false),
					listFieldsAre("grades", "rolls", 1.0, 2.0, 3.0, 4.0, 5.0),
				),
				resultIs("rolls_total", 31.0),
				resultPasses(above("kinds_short", 0)),
				resultGives("early_move_note"),
				eachRowOf(materialRows, anyOrder, shortfallIsNeedLessHeld),
				// Both engineers are at rank 5, so the count is exact.
				resultIs("estimate", false),
				resultLacks("rank_rise_note"),
				shipIsTypeAndIDAlone(planShipType, planShipID),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				shipKnownOrListed,
				rowCountUnlessListed(planRows, "loadout", 2),
				knownOrListed("rolls_total", "loadout", numberNotBelowZero),
				planMaterialsAreSound,
				estimatesAreSound,
				rankRiseNoteExactlyWhenEstimated,
				markedEntriesSayWhatToDoFirst,
			),
		},
		{
			ID:       "EP3",
			Question: "What would it take to engineer a frame shift drive to grade 5 Increased Range with Felicity Farseer?",
			Tool:     "engineering_plan",
			Args: map[string]any{"entries": []any{map[string]any{
				"blueprint": "Increased Range", "target_grade": 5, "module_kind": "frame shift drive", "engineer": "Felicity Farseer",
			}}},
			Journals: engineersFolder,
			WantRows: true,
			// The player is at rank 3 with her, so grades 1 and 2 take 3 and 4
			// rolls. The third roll of grade 3 raises the rank to 4, and the
			// third of grade 4 to 5, so grades 3, 4 and 5 take 5 rolls each:
			// 22 in all. The plan's own rolls raise the rank to every grade,
			// so none is marked, and the count, which rests on the rises, is
			// an estimate. A kind of module needs no loadout.
			Check: all(
				rowFieldsAre(planRows, "engineer", "Felicity Farseer"),
				eachRowOf(planRows, anyOrder,
					fieldIs("engineer_rank", 3.0),
					fieldIs("estimate", true),
					listFieldsAre("grades", "rolls", 3.0, 4.0, 5.0, 5.0, 5.0),
					noGradeMarked,
				),
				resultIs("rolls_total", 22.0),
				resultIs("estimate", true),
				resultPasses(fieldHasText("rank_rise_note")),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				hasAtLeastOneRow(planRows),
				givenNumberNotBelowZero("rolls_total"),
				planMaterialsAreSound,
				estimatesAreSound,
				rankRiseNoteExactlyWhenEstimated,
				markedEntriesSayWhatToDoFirst,
			),
		},
		{
			ID:       "EP4",
			Question: "What would it take to get the frame shift drive of my ship in storage to grade 5 Increased Range?",
			Tool:     "engineering_plan",
			Args: map[string]any{shipIDArg: hangarStoredID, "entries": []any{map[string]any{
				"blueprint": "Increased Range", "target_grade": 5, "fitted_module": "frame shift drive",
			}}},
			Journals: hangarFolder,
			WantRows: true,
			// The stored ship's drive is at grade 4, one roll of four done, so
			// three are left, then five for grade 5 at rank 5: 8. On the ship
			// flown, whose drive has no engineering, the same entry would
			// start from nothing. Felicity Farseer is the one unlocked
			// engineer, and she offers the drive to grade 5.
			Check: all(
				rowFieldsAre(planRows, "engineer", "Felicity Farseer"),
				eachRowOf(planRows, anyOrder,
					fieldIs("estimate", false),
					objectFieldsAre("starts_at", map[string]any{"grade": 4.0, "from": "loadout"}),
					listFieldsAre("grades", "rolls", 3.0, 5.0),
				),
				resultIs("rolls_total", 8.0),
				resultIs("estimate", false),
				resultLacks("rank_rise_note"),
				resultHas("ship", fieldsAre(map[string]any{
					"type": hangarStoredType, "name": hangarStoredName, "id": float64(hangarStoredID),
				})),
				resultIs("ship_in_storage", true),
				resultGives("loadout_as_of"),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				knownOrListed(planRows, "loadout", isList),
				knownOrListed("rolls_total", "loadout", numberNotBelowZero),
				planMaterialsAreSound,
				estimatesAreSound,
				rankRiseNoteExactlyWhenEstimated,
				markedEntriesSayWhatToDoFirst,
				shipKnownOrListed,
				shipNamesNotBlank("ship"),
				storageFlagIsTrue,
			),
			ShipFromFolder: true,
		},
		{
			ID:       "EP5",
			Question: "I want two frame shift drives at grade 5 Increased Range from Felicity Farseer. How many rolls will both take?",
			Tool:     "engineering_plan",
			Args: map[string]any{"entries": []any{
				map[string]any{"label": "first drive", "blueprint": "Increased Range", "target_grade": 5, "module_kind": "frame shift drive", "engineer": "Felicity Farseer"},
				map[string]any{"label": "second drive", "blueprint": "Increased Range", "target_grade": 5, "module_kind": "frame shift drive", "engineer": "Felicity Farseer"},
			}},
			Journals: engineersFolder,
			WantRows: true,
			// The first drive takes the rank with her from 3 to 5, as in EP3,
			// so the second takes 1 to 5 rolls: 22 and 15, 37 in all. Counted
			// apart, each at rank 3, they would come out at 44. Every grade is
			// reached by the plan's own rolls, so there is nothing to do
			// first.
			Check: all(
				rowFieldsAre(planRows, "label", "first drive", "second drive"),
				rowOf(planRows, 0, listFieldsAre("grades", "rolls", 3.0, 4.0, 5.0, 5.0, 5.0)),
				rowOf(planRows, 1, listFieldsAre("grades", "rolls", 1.0, 2.0, 3.0, 4.0, 5.0)),
				eachRowOf(planRows, anyOrder,
					fieldIs("engineer", "Felicity Farseer"),
					fieldIs("estimate", true),
					noGradeMarked,
					fieldAbsent("extra_rolls"),
					fieldAbsent("do_first"),
				),
				resultIs("rolls_total", 37.0),
				resultIs("estimate", true),
				resultPasses(fieldHasText("rank_rise_note")),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				hasAtLeastOneRow(planRows),
				givenNumberNotBelowZero("rolls_total"),
				planMaterialsAreSound,
				estimatesAreSound,
				rankRiseNoteExactlyWhenEstimated,
				markedEntriesSayWhatToDoFirst,
			),
		},
		{
			ID:       "TR1",
			Question: "I need 10 more Datamined Wake Exceptions. What is the cheapest trade from what I hold?",
			Tool:     "material_trade",
			Args:     map[string]any{"material": "Datamined Wake Exceptions", "count": 10},
			Journals: tradeFolder,
			WantRows: true,
			// Sixty of the grade 4 of the target's group pay for ten of its
			// grade 5 at 6 for 1, the whole count; thirty of another encoded
			// group's grade 5 pay for five at 6 for 1. Twelve of the group's
			// grade 1 cannot pay for one unit, which costs 1,296, and iron is a
			// raw material.
			Check: all(
				resultHas("target", fieldsAre(map[string]any{"symbol": tradeTarget, "held": 0.0})),
				resultIs("trader_kind", "encoded"),
				resultIs("count_planned", 10.0),
				firstRowOf(tradeRows,
					objectFieldsAre("pay", map[string]any{"symbol": tradeGradeUp}),
					fieldIs("pay_count", 60.0), fieldIs("receive_count", 10.0),
					fieldIs("gives_whole_count", true), fieldIs("left_after", 0.0),
				),
				someRowOf(tradeRows,
					objectFieldsAre("pay", map[string]any{"symbol": tradeOtherGroup}),
					fieldIs("pay_count", 30.0), fieldIs("receive_count", 5.0), fieldIs("gives_whole_count", false),
				),
				eachRowOf(tradeRows, anyOrder, objectFieldIsNoneOf("pay", "symbol", tradeLeftOut...)),
				// No plan is passed, so nothing is kept for one.
				resultLacks("kept_for_plan_note"),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				knownOrListed("target", "holdings", isObject),
				tradeHasOptionsOrReason,
				tradeOptionsAreSound,
				absentWithoutAPlan("kept_for_plan_note"),
				wholeAboveZeroWhenGiven("options_ruled_out_by_plan"),
			),
		},
		{
			ID:       "TR2",
			Question: "I need 3 more Rhenium. What can I trade for it and still have what my frame shift drive needs for grade 5 Increased Range with Mass Manager?",
			Tool:     "material_trade",
			Args: map[string]any{"material": "Rhenium", "count": 3, "plan": []any{map[string]any{
				"blueprint": "Increased Range", "target_grade": 5, "fitted_module": "frame shift drive", "experimental_effect": "Mass Manager",
			}}},
			Journals: planFolder,
			// The one raw material held is 2 Arsenic, of which one would pay for
			// all 3, and the plan, that of EP1, needs more than those 2: so
			// nothing is left to pay with, and the plan alone is why.
			Check: all(
				resultHas("target", fieldsAre(map[string]any{"symbol": "rhenium", "held": 0.0})),
				resultIs("trader_kind", "raw"),
				resultLacks(tradeRows),
				resultIs("no_trade_reason", "nothing_to_pay_with"),
				resultIs("options_ruled_out_by_plan", 1.0),
				shipIsTypeAndIDAlone(planShipType, planShipID),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				shipKnownOrListed,
				knownOrAnyListed("target", []string{"holdings", "loadout"}, isObject),
				tradeHasOptionsOrReason,
				tradeOptionsAreSound,
				wholeAboveZeroWhenGiven("options_ruled_out_by_plan"),
			),
		},
		{
			ID:       "SY1",
			Question: "What can I synthesise right now, and how many times each?",
			Tool:     "synthesis",
			Args:     map[string]any{"can_make_only": true},
			Journals: synthesisFolder,
			WantRows: true,
			// After the synthesis the player holds 20 Carbon, 12 Vanadium, 12
			// Germanium, 4 Cadmium, 4 Niobium, 47 Iron, 30 Nickel, 7
			// Manganese, 5 Focus Crystals, 6 Guardian Power Conduit and 9
			// Guardian Sentinel Wreckage Components, and no Polonium: seven
			// recipes of the table can be made, each counted alone, by kind
			// and then grade. The Guardian recipe is one the table holds in
			// doubt.
			Check: all(
				rowsExactly(recipeRows, []string{"kind", "grade", "times_possible"},
					map[string]any{"kind": synthesisFSD, "grade": "basic", "times_possible": 12.0},
					map[string]any{"kind": synthesisFSD, "grade": "standard", "times_possible": 4.0},
					map[string]any{"kind": synthesisGauss, "grade": "basic", "times_possible": 2.0},
					map[string]any{"kind": synthesisVelocity, "grade": "basic", "times_possible": 12.0},
					map[string]any{"kind": synthesisLife, "grade": "basic", "times_possible": 23.0},
					map[string]any{"kind": synthesisLimpets, "grade": "basic", "times_possible": 3.0},
					map[string]any{"kind": synthesisSRV, "grade": "basic", "times_possible": 23.0},
				),
				textOnlyInRows(recipeRows, "unsure", 2),
				resultIs("changes_since_list", 1.0),
				resultPasses(fieldHasText("times_possible_note")),
				resultPasses(fieldHasText("recipes_note")),
				resultLacks("recipes_left_out"),
			),
			LiveCheck: synthesisLiveCheckWith(rowsTimesAtLeastOne),
		},
		{
			ID:       "SY2",
			Question: "How many FSD injections can I make?",
			Tool:     "synthesis",
			Args:     map[string]any{"kinds": []string{"FSD Injection"}},
			Journals: synthesisFolder,
			WantRows: true,
			// The three recipes of FSD Injection, with EDEngineer's effects.
			// The basic one is limited by the 12 Vanadium and Germanium left
			// after the synthesis, the standard one by the 4 Cadmium and
			// Niobium, and the premium one needs the Polonium the player does
			// not hold.
			Check: all(
				rowsExactly(recipeRows, synthesisRecipeFields,
					map[string]any{"kind": synthesisFSD, "grade": "basic", "effect": "+25% Jump Range", "times_possible": 12.0},
					map[string]any{"kind": synthesisFSD, "grade": "standard", "effect": "+50% Jump Range", "times_possible": 4.0},
					map[string]any{"kind": synthesisFSD, "grade": "premium", "effect": "+100% Jump Range", "times_possible": 0.0},
				),
				rowOf(recipeRows, 2, listHasEntry("ingredients", map[string]any{"name": "Polonium", "needed": 1.0, "held": 0.0, "missing": 1.0})),
				onlyIngredientsMissing("Polonium"),
				resultIs("changes_since_list", 1.0),
				resultPasses(fieldHasText("recipes_note")),
			),
			LiveCheck: synthesisLiveCheckWith(rowsShareAKind),
		},
		{
			ID:       "SY3",
			Question: "Can I synthesise ammunition for a Guardian gauss cannon?",
			Tool:     "synthesis",
			Args:     map[string]any{"kinds": []string{"gauss cannon"}},
			Journals: synthesisFolder,
			WantRows: true,
			// Two words of its name find Guardian Gauss Cannon Munitions. Its
			// basic recipe, which names no effect and which the table holds in
			// doubt, can be made twice from 7 Manganese, 5 Focus Crystals, 6
			// Guardian Power Conduit and 9 Guardian Sentinel Wreckage
			// Components; the other two need materials the player does not
			// hold. The warning on the recipe in doubt names the kind.
			Check: all(
				rowsExactly(recipeRows, synthesisRecipeFields,
					map[string]any{"kind": synthesisGauss, "grade": "basic", "times_possible": 2.0},
					map[string]any{"kind": synthesisGauss, "grade": "standard", "effect": "+15% Damage Boost", "times_possible": 0.0},
					map[string]any{"kind": synthesisGauss, "grade": "premium", "effect": "+30% Damage Boost", "times_possible": 0.0},
				),
				textOnlyInRows(recipeRows, "unsure", 0),
				warningNames(synthesisGauss),
				resultPasses(fieldHasText("recipes_note")),
			),
			LiveCheck: synthesisLiveCheckWith(rowsShareAKind),
		},
		{
			ID:       "MI1",
			Question: "Which missions do I have, where do they send me, and which expires first?",
			Tool:     "missions",
			Args:     map[string]any{},
			Journals: missionsFolder,
			WantRows: true,
			// E's time ran out an hour ago, though the game has not called it
			// failed, so it is first. A's details are in the older file, which
			// the walk back reads; Z's are in no file. C was redirected to
			// where it was taken, so it is ready to hand in.
			Check: all(
				rowFieldsAre(missionRows, "name", missionE, missionB, missionZ, missionA, missionC),
				someRowOf(missionRows, fieldIs("name", missionE), fieldIs("status", "expired")),
				someRowOf(missionRows,
					fieldIs("name", missionB), fieldIs("status", "active"), fieldIs("destination_system", missionBSystem),
				),
				someRowOf(missionRows, fieldIs("name", missionZ), fieldIs("details_known", false), fieldAbsent("destination_system")),
				someRowOf(missionRows,
					fieldIs("name", missionA), fieldIs("destination_system", "Barnard's Star"),
					fieldIs("destination_station", "Miller Depot"), fieldIs("origin_station", "Abraham Lincoln"),
				),
				someRowOf(missionRows,
					fieldIs("name", missionC), fieldIs("status", "ready_to_hand_in"), fieldIs("destination_station", "Abraham Lincoln"),
				),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				knownOrListed(missionRows, "missions", isList),
				rowsFieldIsOneOf(missionRows, "status", missionStatuses...),
				totalCoversRows(missionRows, "missions"),
			),
		},
		{
			ID:       "RK1",
			Question: "What are my ranks, and how far am I to the next combat rank?",
			Tool:     "commander_ranks",
			Args:     map[string]any{},
			Journals: ranksFolder,
			WantRows: true,
			// The login's lists give combat 3 at 41 percent; the promotion
			// since raises trade from 5 to 6, at 0 percent, which the lists
			// alone would not show.
			Check: all(
				rowFieldsAre(rankRows, "ladder", rankLadders...),
				someRowOf(rankRows,
					fieldIs("ladder", "combat"), fieldIs("rank", 3.0), fieldIs("name", "Competent"),
					fieldIs("next_name", "Expert"), fieldIs("progress_percent", 41.0),
				),
				someRowOf(rankRows,
					fieldIs("ladder", "trade"), fieldIs("rank", 6.0), fieldIs("name", "Entrepreneur"),
					fieldIs("progress_percent", 0.0),
				),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				rowCountUnlessListed(rankRows, "ranks", len(rankLadders)),
				rowNumberWithin(rankRows, "rank", 0, math.MaxInt32),
				rowNumberWithin(rankRows, "progress_percent", 0, 100),
			),
		},
		{
			ID:       "RK2",
			Question: "How do I stand with the Federation and the Empire?",
			Tool:     "commander_ranks",
			Args:     map[string]any{},
			Journals: powerplayFolder,
			WantRows: true,
			// The newer login's Reputation line: the federation exactly on the
			// threshold of friendly, which a number on a threshold is given.
			Check: all(
				rowFieldsAre(reputationRows, "superpower", superpowers...),
				rowFieldsAre(reputationRows, "value", powerplayReputation...),
				rowFieldsAre(reputationRows, "standing", powerplayStandings...),
				resultGives("reputation_as_of"),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				reputationIsSound,
			),
		},
		{
			ID:       "UV1",
			Question: "How much do I have in unclaimed bounties and combat bonds, and with which factions?",
			Tool:     "unclaimed_vouchers",
			Args:     map[string]any{},
			Journals: vouchersFolder,
			// The bounty's 10,000 from Mother Gaia was redeemed, so only Sol
			// Workers' Party's 5,000 is left of it; the combat bond was not.
			// The folder holds no death, so the estimate counts from its one
			// file, the oldest.
			Check: all(
				rowFieldsAre(bountyRows, "faction", voucherWorkers),
				someRowOf(bountyRows, fieldIs("faction", voucherWorkers), fieldIs("estimated_cr", 5000.0)),
				rowFieldsAre(bondRows, "faction", voucherConstitution),
				someRowOf(bondRows, fieldIs("faction", voucherConstitution), fieldIs("estimated_cr", 20000.0)),
				resultIs("estimated_bounties_cr", 5000.0),
				resultIs("estimated_combat_bonds_cr", 20000.0),
				resultIs("estimated_total_cr", 25000.0),
				resultIs("counts_from_reason", "oldest_journal"),
				resultGives("counts_from"),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				isAListOfRows(bountyRows),
				isAListOfRows(bondRows),
				rowsAboveZero(bountyRows, "estimated_cr"),
				rowsAboveZero(bondRows, "estimated_cr"),
				knownOrListed("counts_from_reason", "vouchers", isOneOf(countsFromReasons...)),
				knownOrListed("estimated_total_cr", "vouchers", numberNotBelowZero),
				voucherSumsAreSound,
			),
		},
		{
			ID:       "SS1",
			Question: "Where are my ships stored?",
			Tool:     "stored_ships",
			Args:     map[string]any{},
			Journals: fleetFolder,
			WantRows: true,
			// The list, in the older file, names the Asp Explorer here and
			// the Type-6 at Hutton Orbital. The swap since stores the Cobra
			// at Abraham Lincoln and flies the Asp Explorer, so only lines
			// written after the list say where the Cobra is. The Type-6 is
			// in Alpha Centauri, so it comes first, with the list's quote;
			// the Cobra, stored since the list, has none.
			Check: all(
				resultHas("flying", fieldsAre(map[string]any{"name": fleetFlyingName})),
				rowFieldsAre(shipRows, "type", fleetType6, fleetCobra),
				someRowOf(shipRows,
					fieldIs("type", fleetType6), fieldIs("system", fleetRemoteSystem), fieldIs("station", fleetRemoteStation),
					fieldIs("transfer_cost_cr", float64(fleetTransferPrice)),
				),
				someRowOf(shipRows,
					fieldIs("type", fleetCobra), fieldIs("system", fleetHomeSystem), fieldIs("station", fleetHomeStation),
					fieldAbsent("transfer_cost_cr"),
				),
				resultHas("transfers_quoted_to", fieldsAre(map[string]any{"station": fleetHomeStation})),
				resultPasses(above("changes_since_list", 0)),
			),
			LiveCheck: storedShipsLiveCheck,
		},
		{
			ID:       "SS2",
			Question: "What would it cost to rebuy each of my stored ships?",
			Tool:     "stored_ships",
			Args:     map[string]any{},
			Journals: hangarFolder,
			WantRows: true,
			// The ship stored by the swap has the rebuy cost of its loadout
			// line in the older file; the ship at the other station has no
			// loadout line, so it has none, and not_known says so once. No
			// rebuy cost listed is 0, so there is no note; the ship flown's
			// rebuy cost is ship_loadout's, never flying's.
			Check: all(
				resultHas("flying",
					fieldsAre(map[string]any{"type": hangarFlownType, "name": hangarFlownName, "id": float64(hangarFlownID)}),
					entryTest(fieldAbsent("rebuy_cost_cr")),
				),
				rowCount(shipRows, 2),
				someRowOf(shipRows,
					fieldIs("id", float64(hangarStoredID)), fieldIs("type", hangarStoredType),
					fieldIs("rebuy_cost_cr", float64(hangarStoredRebuy)), fieldHasText("rebuy_as_of"),
				),
				someRowOf(shipRows,
					fieldIs("id", float64(hangarRemoteID)), fieldIs("type", hangarRemoteType),
					fieldAbsent("rebuy_cost_cr"), fieldAbsent("rebuy_as_of"),
				),
				listedInNotKnown("ships[].rebuy_cost_cr"),
				resultLacks("rebuy_cost_note"),
			),
			LiveCheck: storedShipsLiveCheck,
		},
		{
			ID:       "SM1",
			Question: "Do I have a 5A frame shift drive in storage, and where?",
			Tool:     "stored_modules",
			Args:     map[string]any{"module": "frame shift drive", "class": 5, "rating": "A"},
			Journals: fleetFolder,
			WantRows: true,
			// The list names two 5A drives, one engineered at Abraham
			// Lincoln and one plain at Hutton Orbital, and a fuel scoop at a
			// station no line names, and a beam laser. The purchase since
			// stores the Cobra's power distributor, which no list has named
			// yet: five modules are stored, and the filters keep the two
			// drives. The laser, whose rating is not known, is ruled out by
			// its kind and its class, so nothing is counted as left out.
			Check: all(
				rowCount(moduleRows, 2),
				someRowOf(moduleRows,
					fieldIs("system", fleetHomeSystem), fieldIs("station", fleetHomeStation),
					fieldIs("blueprint", fleetDriveBlueprint), fieldIs("grade", 5.0),
				),
				someRowOf(moduleRows,
					fieldIs("system", fleetRemoteSystem), fieldIs("station", fleetRemoteStation), fieldAbsent("blueprint"),
				),
				resultIs("total", 2.0),
				resultIs("stored_total", 5.0),
				resultLacks("left_out_not_known"),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				knownOrListed(moduleRows, "modules", isList),
				rowsFieldIs(moduleRows, "class", 5.0),
				rowsFieldIs(moduleRows, "rating", "A"),
				totalNotAboveStoredTotal("modules"),
				wholeAboveZeroWhenGiven("left_out_not_known"),
			),
		},
		{
			ID:       "SM2",
			Question: "Which A-rated modules do I have in storage?",
			Tool:     "stored_modules",
			Args:     map[string]any{"rating": "A"},
			Journals: fleetFolder,
			WantRows: true,
			// Of the five modules stored, the two 5A drives and the 3A fuel
			// scoop, whose station no line names; the power distributor is of
			// another rating; and no source gives the beam laser's, so it is
			// left out and counted.
			Check: all(
				rowCount(moduleRows, 3),
				eachRowOf(moduleRows, anyOrder, fieldIs("rating", "A")),
				someRowOf(moduleRows, fieldIs("name", fleetDrive), fieldIs("class", 5.0), fieldIs("station", fleetHomeStation)),
				someRowOf(moduleRows, fieldIs("name", fleetDrive), fieldIs("class", 5.0), fieldIs("station", fleetRemoteStation)),
				someRowOf(moduleRows, fieldIs("name", fleetScoop), fieldIs("class", 3.0), fieldAbsent("station")),
				resultIs("total", 3.0),
				resultIs("stored_total", 5.0),
				resultIs("left_out_not_known", 1.0),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				knownOrListed(moduleRows, "modules", isList),
				rowsFieldIs(moduleRows, "rating", "A"),
				totalNotAboveStoredTotal("modules"),
				wholeAboveZeroWhenGiven("left_out_not_known"),
			),
		},
		{
			ID:       "PP1",
			Question: "Which Power am I pledged to, what is my rank, and how many merits until the next?",
			Tool:     "powerplay_status",
			Args:     map[string]any{},
			Journals: powerplayFolder,
			// The newer login has no Powerplay line: its merits lines give the
			// Power and the total, and the rank is found only by the walk into
			// the older file. Rank 5 takes 15,000 merits by the rule. The cycle
			// and its sum depend on the day the question is asked, so only
			// their shape is checked here; PP1's golden output holds them on
			// a fixed clock.
			Check: all(
				resultIs("pledged", true),
				resultIs("pledged_power", powerplayPower),
				resultIs("rank", float64(powerplayRank)),
				resultIs("merits", float64(powerplayMerits)),
				resultIs("next_rank_merits", float64(powerplayNextRankMerits)),
				resultIs("merits_to_next_rank", float64(powerplayNextRankMerits-powerplayMerits)),
				resultGives("pledged_since"),
				cycleIsAWeek,
				resultPasses(fieldIsOneOf("cycle_merits_counted_from_reason", pledgeCountsFromReasons...)),
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				knownOrListed("pledged", "pledged", isBool),
				liveCycleIsAWeek,
				pledgeIsSound,
			),
		},
		{
			ID:       "PP2",
			Question: "Am I pledged to a Power?",
			Tool:     "powerplay_status",
			Args:     map[string]any{},
			Journals: ranksFolder,
			// The folder holds no Powerplay line, so the server reads to its
			// oldest file and says the player is not pledged, and since when
			// it read.
			Check: all(
				resultIs("pledged", false),
				resultLacks("pledged_power"),
				resultLacks("pledge_as_of"),
				resultIs("no_powerplay_line_since_reason", "oldest_journal"),
				resultGives("no_powerplay_line_since"),
				notListed(pledgeParts...),
				cycleIsAWeek,
			),
			LiveCheck: liveChecks(
				gameStateIsAState,
				ageIsNotBelowZero,
				knownOrListed("pledged", "pledged", isBool),
				liveCycleIsAWeek,
				pledgeIsSound,
			),
		},
		{
			ID:       "PO1",
			Question: "Who controls this system, and is it my Power?",
			Tool:     "current_system_politics",
			Args:     map[string]any{},
			Journals: powerplayFolder,
			WantRows: true,
			// The newer login's place line: the player's own Power controls
			// the system, the line lists the factions out of the order of
			// their influence, and two of them are at war.
			Check: all(
				resultIs("system", powerplaySystem),
				resultIs("controlling_faction", politicsControllingFaction),
				resultHas("powerplay", fieldsAre(map[string]any{
					"state":                       powerplayState,
					"controlling_power":           powerplayPower,
					"pledged_power":               powerplayPower,
					"controlled_by_pledged_power": true,
					"pledged_power_present":       true,
				})),
				rowFieldsAre(factionRows, "name", politicsFactionsByInfluence...),
				rowFieldsAre(factionRows, "controls_system", true, false, false),
				someRowOf(factionRows, fieldIs("name", politicsPendingFaction), listHas("pending_states", politicsPendingState)),
				rowFieldsAre(conflictRows, "type", "war"),
				firstRowOf(conflictRows,
					objectFieldsAre("faction_1", map[string]any{"name": politicsFactionsByInfluence[0]}),
					objectFieldsAre("faction_2", map[string]any{"name": politicsFactionsByInfluence[1]}),
				),
			),
			LiveCheck: politicsLiveCheck,
		},
		{
			ID:       "PO2",
			Question: "Which Powers are trying to take this system?",
			Tool:     "current_system_politics",
			Args:     map[string]any{},
			Journals: unoccupiedFolder,
			WantRows: true,
			// The jump's line: no Power controls the system, and the two Powers
			// with conflict progress, the player's among them, are its Powers.
			Check: all(
				resultIs("system", unoccupiedSystem),
				resultHas("powerplay",
					fieldsAre(map[string]any{
						"state":                       "Unoccupied",
						"pledged_power":               powerplayPower,
						"controlled_by_pledged_power": false,
						"pledged_power_present":       true,
					}),
					entryTest(fieldAbsent("controlling_power")),
					entryTest(listFieldsAre("conflict_progress", "power", unoccupiedPowers...)),
					entryTest(listFieldsAre("conflict_progress", "progress", unoccupiedProgress...)),
				),
			),
			LiveCheck: politicsLiveCheck,
		},
		{
			ID:       "PO3",
			Question: "What are the politics here?",
			Tool:     "current_system_politics",
			Args:     map[string]any{},
			Journals: commanderFolder,
			// The place line gives no politics at all: each part is absent
			// from the game's line, and none is said to be not known.
			Check: all(
				resultIs("system", commanderSystem),
				resultLacks("powerplay"),
				rowCount(factionRows, 0),
				rowCount(conflictRows, 0),
				notListed("powerplay", "factions", "conflicts"),
			),
			LiveCheck: politicsLiveCheck,
		},
		{
			ID:       "SG1",
			Question: "Which signals has the game listed in this system, and is there a Power conflict zone?",
			Tool:     "current_system_signals",
			Args:     map[string]any{},
			Journals: signalsFolder,
			WantRows: true,
			// The list written before the jump into Lave, written again forty
			// minutes before the question with a third fleet carrier and a
			// third conflict zone, and one carrier's line since: each row
			// counts the most lines of one second, never a sum. The carriers
			// are a row a type with no name. Of the three signal sources the
			// Power's expires first; the faction's whose time ran out is
			// last, marked. Nothing of Sol or Alpha Centauri is shown.
			Check: all(
				resultIs("system", signalsSystem),
				rowFieldsAre(signalRows, "type", signalsTypes...),
				rowFieldsAre(signalRows, "name", signalsNames...),
				rowFieldsAre(signalRows, "count", signalsCounts...),
				rowFieldsAre(signalRows, "expired", signalsExpired...),
				rowFieldsAre(signalRows, "spawning_power", signalsSpawningPowers...),
				resultIs("signals_total", float64(len(signalsTypes))),
				resultIs("total", float64(len(signalsTypes))),
				resultGives("listed_since"),
				resultGives("signals_as_of"),
				noTextHolds(signalsCarriers...),
				noTextHolds(signalsOtherSystemsNames...),
			),
			LiveCheck: signalsLiveCheckWith(),
		},
		{
			ID:       "SG2",
			Question: "Are there unidentified signal sources here, and how long do they last?",
			Tool:     "current_system_signals",
			Args:     map[string]any{"types": []any{signalSourceType}},
			Journals: signalsFolder,
			WantRows: true,
			// The filter keeps the three signal sources of Lave, and the list
			// still holds every row.
			Check: all(
				eachRowOf(signalRows, anyOrder, fieldIs("type", signalSourceType), expiresUnlessExpired),
				rowCount(signalRows, 3),
				resultIs("total", 3.0),
				resultIs("signals_total", float64(len(signalsTypes))),
				someRowOf(signalRows, fieldIs("spawning_power", powerplayPower), fieldIs("opposing_power", powerplayRival)),
				someRowOf(signalRows, fieldIs("spawning_faction", signalsSpawningFaction), fieldIs("spawning_state", signalsSpawningState)),
			),
			LiveCheck: signalsLiveCheckWith(rowsFieldIs(signalRows, "type", signalSourceType)),
		},
		{
			ID:       "SG3",
			Question: "Has the game listed any signals where I am?",
			Tool:     "current_system_signals",
			Args:     map[string]any{},
			Journals: commanderFolder,
			// The login placed the player in Sol, and the game has written no
			// signal of it since: an empty list, known, from the login.
			Check: all(
				resultIs("system", commanderSystem),
				rowCount(signalRows, 0),
				resultIs("signals_total", 0.0),
				resultGives("listed_since"),
				resultLacks("signals_as_of"),
				notListed("system", "signals"),
			),
			LiveCheck: signalsLiveCheckWith(),
		},
		{
			ID:       "LS1",
			Question: "What fines and bounties do I have on me, with which factions and in which systems?",
			Tool:     "fines_and_bounties",
			Args:     map[string]any{},
			Journals: crimesFolder,
			// Every crime line is in the older file, so every row is found
			// only by the walk. The first faction's fine is in Sol; the
			// second faction's two bounties in Sol are one row, and its
			// bounty after the jump a row of Alpha Centauri, the largest
			// first. The third faction's bounties were paid by its name, so
			// it has no row. The fines paid to the fourth faction, which
			// fined nothing, cleared no row: a record with no figure, and the
			// sums are still given.
			Check: all(
				rowsExactly(fineRows, crimeRowFields, map[string]any{
					"faction": crimesFirstFaction, "system": crimesFirstSystem, "estimated_cr": 500.0, "crimes": 1.0,
					"game_version": crimesOldGameVersion,
				}),
				rowsExactly(bountyOnPlayerRows, crimeRowFields,
					map[string]any{
						"faction": crimesSecondFaction, "system": crimesSecondSystem, "estimated_cr": 4000.0, "crimes": 1.0,
						"game_version": crimesOldGameVersion,
					},
					map[string]any{
						"faction": crimesSecondFaction, "system": crimesFirstSystem, "estimated_cr": 3000.0, "crimes": 2.0,
						"game_version": crimesOldGameVersion,
					},
				),
				eachRowOf(fineRows, anyOrder, fieldHasText("latest_crime_at")),
				eachRowOf(bountyOnPlayerRows, anyOrder, fieldHasText("latest_crime_at")),
				resultIs("estimated_fines_cr", 500.0),
				resultIs("estimated_bounties_on_player_cr", 7000.0),
				resultIs("estimated_owed_cr", 7500.0),
				rowsExactly(crimeRecordRows, crimeRecordFields, map[string]any{
					"line": "PayFines", "system": crimesSecondSystem, "game_version": crimesOldGameVersion,
					"jurisdiction": crimesFourthFaction, "all_fines": false,
				}),
				eachRowOf(crimeRecordRows, anyOrder, fieldHasText("written_at")),
				resultIs("payments_matching_nothing", 1.0),
				resultLacks("crime_lines_not_read"),
				resultLacks("deaths_not_followed"),
				resultLacks("rows_left_out"),
				resultLacks("records_left_out"),
				resultIs("counts_from_reason", "oldest_journal"),
				resultGives("counts_from"),
				notListed(crimeSumsPart, crimesPart),
			),
			LiveCheck: finesAndBountiesLiveCheck,
		},
		{
			ID:       "LS2",
			Question: "Do I have any fines or bounties on me?",
			Tool:     "fines_and_bounties",
			Args:     map[string]any{},
			Journals: crimesNewFormFolder,
			// Every crime line of the folder is of the new form: each entry
			// of its list is a record, the newest line first and a line's
			// entries in its order, with the figures the line wrote. No
			// record is added up, so there is no row and no sum, and
			// not_known says why.
			Check: all(
				rowCount(fineRows, 0),
				rowCount(bountyOnPlayerRows, 0),
				resultLacks("estimated_fines_cr"),
				resultLacks("estimated_bounties_on_player_cr"),
				resultLacks("estimated_owed_cr"),
				notKnownIsExactly(crimeSumsPart),
				rowsExactly(crimeRecordRows, crimeRecordFields,
					map[string]any{
						"line": "CrimeBountyPayoff", "system": crimesSecondSystem, "game_version": crimesNewGameVersion,
						"jurisdiction_type": "Faction", "jurisdiction": crimesSyndicate, "bounty": 1000.0, "fine": 0.0,
					},
					map[string]any{
						"line": "CommitCrime", "system": crimesSecondSystem, "game_version": crimesNewGameVersion,
						"jurisdiction_type": "Faction", "jurisdiction": crimesCartel, "fine": 300.0, "bounty": 0.0, "confirmed": true,
					},
					map[string]any{
						"line": "CrimeConfirm", "system": crimesFirstSystem, "game_version": crimesNewGameVersion,
						"jurisdiction_type": "Faction", "jurisdiction": crimesSyndicate, "confirmed_bounty": 1000.0, "confirmed_fine": 0.0,
					},
					map[string]any{
						"line": "CommitCrime", "system": crimesFirstSystem, "game_version": crimesNewGameVersion,
						"jurisdiction_type": "Faction", "jurisdiction": crimesSyndicate, "fine": 0.0, "bounty": 1000.0, "confirmed": false,
					},
					map[string]any{
						"line": "CommitCrime", "system": crimesFirstSystem, "game_version": crimesNewGameVersion,
						"jurisdiction_type": "Power", "jurisdiction": crimesPower, "fine": 0.0, "bounty": 500.0, "confirmed": false,
					},
				),
				eachRowOf(crimeRecordRows, anyOrder, fieldHasText("written_at")),
				resultLacks("crime_lines_not_read"),
				resultLacks("payments_matching_nothing"),
				resultLacks("deaths_not_followed"),
				resultLacks("records_left_out"),
				resultIs("counts_from_reason", "oldest_journal"),
			),
			LiveCheck: finesAndBountiesLiveCheck,
		},
		{
			ID:       "TL1",
			Question: "What have I bought and sold at markets, and what profit did I make on each commodity?",
			Tool:     "trade_log",
			Args:     map[string]any{},
			Journals: marketTradesFolder,
			WantRows: true,
			// Every trade of both files, the older found only by the walk,
			// newest first. The sale at a market that is not the station
			// held has its system and security and no station or
			// government; the sale whose line named no commodity is shown by
			// the name the next line gave its code; the sale of goods not
			// bought has no profit and is counted apart. The station of a
			// login docked is the station of its Location. Each smuggling
			// price is the newest marked sale of its commodity and market,
			// the stolen sale with no black market mark among them.
			Check: all(
				rowsExactly(marketTradeRows, tradeRowFields, marketTrades()...),
				eachRowOf(marketTradeRows, anyOrder, fieldHasText("traded_at")),
				resultHas("totals", fieldsAre(tradeTotals(9, 3, 6, 22, 134000, 24, 193000, 41000, 3, 12000))),
				rowsExactly(commodityTotalRows, commodityTotalFields,
					commodityTotal(tradesGoldName, tradesGold, 1, 2, 10, 90000, 12, 119000, 11000, 0, 0),
					commodityTotal(tradesNarcoticsName, tradesNarcotics, 1, 2, 8, 16000, 8, 38000, 22000, 0, 0),
					commodityTotal(tradesPersonalWeaponsName, tradesPersonalWeapons, 0, 1, 0, 0, 0, 0, 0, 3, 12000),
					commodityTotal(tradesBattleWeaponsName, tradesBattleWeapons, 1, 1, 4, 28000, 4, 36000, 8000, 0, 0),
				),
				eachRowOf(commodityTotalRows, anyOrder, fieldHasText("last_traded_at")),
				rowsExactly(smugglingPriceRows, smugglingPriceFields, smugglingPrices()...),
				eachRowOf(smugglingPriceRows, anyOrder, fieldHasText("sold_at")),
				resultIs("total", 9.0),
				resultIs("page", 0.0),
				resultLacks("next_page"),
				resultLacks("commodities_left_out"),
				resultLacks("smuggling_prices_left_out"),
				resultIs("counts_from_reason", "oldest_journal"),
				resultGives("counts_from"),
				notListed(tradesPart),
			),
			LiveCheck: tradeLogLiveCheckWith(),
		},
		{
			ID:       "TL2",
			Question: "Where have I sold smuggled goods, and what did each sale pay?",
			Tool:     "trade_log",
			Args:     map[string]any{"only": "smuggled"},
			Journals: marketTradesFolder,
			WantRows: true,
			// The four sales with a mark, the stolen sale with no black
			// market mark among them, and no purchase: every figure is of
			// those four alone, and the smuggling prices are TL1's.
			Check: all(
				rowsExactly(marketTradeRows, tradeRowFields, pick(marketTrades(), 1, 2, 4, 5)...),
				resultHas("totals", fieldsAre(tradeTotals(4, 0, 4, 0, 0, 12, 74000, 30000, 3, 12000))),
				rowsExactly(commodityTotalRows, commodityTotalFields,
					commodityTotal(tradesNarcoticsName, tradesNarcotics, 0, 2, 0, 0, 8, 38000, 22000, 0, 0),
					commodityTotal(tradesPersonalWeaponsName, tradesPersonalWeapons, 0, 1, 0, 0, 0, 0, 0, 3, 12000),
					commodityTotal(tradesBattleWeaponsName, tradesBattleWeapons, 0, 1, 0, 0, 4, 36000, 8000, 0, 0),
				),
				rowsExactly(smugglingPriceRows, smugglingPriceFields, smugglingPrices()...),
				resultIs("total", 4.0),
				resultIs("counts_from_reason", "oldest_journal"),
				notListed(tradesPart),
			),
			LiveCheck: tradeLogLiveCheckWith(tradesAreMarkedSales),
		},
		{
			ID:       "TL3",
			Question: "What profit did I make on narcotics?",
			Tool:     "trade_log",
			Args:     map[string]any{"commodity": "narcotics"},
			Journals: marketTradesFolder,
			WantRows: true,
			// The commodity is matched against the name shown, so the sale
			// whose line named none is kept with the other two; the figures
			// are of those three alone.
			Check: all(
				rowsExactly(marketTradeRows, tradeRowFields, pick(marketTrades(), 1, 2, 3)...),
				resultHas("totals", fieldsAre(tradeTotals(3, 1, 2, 8, 16000, 8, 38000, 22000, 0, 0))),
				rowsExactly(commodityTotalRows, commodityTotalFields,
					commodityTotal(tradesNarcoticsName, tradesNarcotics, 1, 2, 8, 16000, 8, 38000, 22000, 0, 0),
				),
				rowsExactly(smugglingPriceRows, smugglingPriceFields, pick(smugglingPrices(), 0)...),
				resultIs("total", 3.0),
				resultIs("counts_from_reason", "oldest_journal"),
				notListed(tradesPart),
			),
			LiveCheck: tradeLogLiveCheckWith(),
		},
		{
			ID:       "CM1",
			Question: "What does the market here sell and buy, and at what prices?",
			Tool:     "current_market",
			Args:     map[string]any{},
			Journals: marketFileFolder,
			WantRows: true,
			// The player is docked at the station Market.json is of, by its
			// market id. Of the eight items the five with a stock or a demand
			// above 0 are shown, in the file's order, with every figure and
			// flag as the file wrote it, a 0 and a false among them; the
			// three others, a rare good and one marked illegal elsewhere
			// among them, are counted and left out.
			Check: all(
				resultIs("station", marketFileStation),
				resultIs("station_type", marketFileStationType),
				resultIs("system", marketFileSystem),
				resultIs("player_at_this_station", true),
				resultGives("market_as_of"),
				rowFieldsAre(commodityRows, "code", marketFileTradedCodes...),
				rowsExactly(commodityRows, marketRowFields, marketFileRows()...),
				resultIs("total", float64(len(marketFileTradedCodes))),
				resultIs("not_traded", 3.0),
				resultIs("page", 0.0),
				resultLacks("next_page"),
				noRowOf(commodityRows, "code", marketFileNotTradedCodes...),
				notListed(marketPart, playerAtThisStationPart),
			),
			LiveCheck: marketLiveCheckWith(),
		},
		{
			ID:       "CM2",
			Question: "Show me more of that market's commodities.",
			Tool:     "current_market",
			Args:     map[string]any{"limit": 2, "page": 1},
			Journals: marketFileFolder,
			WantRows: true,
			// The second page of two: the third and fourth commodities
			// traded, in the file's order, with the total of every page.
			Check: all(
				rowsExactly(commodityRows, marketRowFields, pick(marketFileRows(), 2, 3)...),
				resultIs("total", float64(len(marketFileTradedCodes))),
				resultIs("not_traded", 3.0),
				resultIs("page", 1.0),
				resultIs("next_page", 2.0),
			),
			LiveCheck: marketLiveCheckWith(rowsAtMost(commodityRows, 2)),
		},
		{
			ID:       "CM3",
			Question: "What does the commodity market here trade?",
			Tool:     "current_market",
			Args:     map[string]any{},
			Journals: commanderFolder,
			// The folder holds no Market.json: the market is not known, with
			// how the game comes to write the file, and nothing of a market
			// is given.
			Check: all(
				listedInNotKnown(marketPart),
				notKnownHowHolds(marketPart, "Market.json", "commodity market"),
				rowCount(commodityRows, 0),
				resultLacks("station"),
				resultLacks("station_type"),
				resultLacks("system"),
				resultLacks("market_as_of"),
				resultLacks("total"),
				resultLacks("not_traded"),
				resultLacks("player_at_this_station"),
			),
			LiveCheck: marketLiveCheckWith(),
		},
		{
			ID:       "EX1",
			Question: "Which bodies have I sampled or mapped for exobiology, how far did I get with each species, and what have I sold?",
			Tool:     "exobiology_log",
			Args:     map[string]any{},
			Journals: exobiologyFolder,
			WantRows: true,
			// Every body sampled, or mapped with genera, of both files, the
			// older found only by the walk, newest first: the death cleared
			// Europa's analysis and kept the body; the sale matched the older
			// analysis of its species, on Mars, and the Log of another
			// species dropped the one on Mars before its third sample.
			// Ganymede, mapped with no genera, is in no list but one that
			// names it. The sale item of the species the death cleared is
			// matched to no analysis, and what the death took out says that it
			// did.
			Check: all(
				exobiologyRecordsAre(exobiologyBodies()...),
				resultIs("total", 6.0),
				resultIs("page", 0.0),
				resultLacks("next_page"),
				resultHas("unsold", fieldsAre(exobiologyUnsold(4, exoAurasusValue+exoFractusValue+exoBiconcavisValue, 1, 1))),
				resultHas("unmatched_sales", fieldsAre(exobiologyUnmatched)),
				removedByDeathsIs(1, exoPennataValue, exoDeathBeforeAsOf),
				resultLacks("no_record"),
				resultIs("counts_from_reason", "oldest_journal"),
				resultGives("counts_from"),
				notListed(bodyRecordsPart),
			),
			LiveCheck: exobiologyLiveCheckWith(),
		},
		{
			ID:       "EX2",
			Question: "What exobiology data have I not sold yet, and what is it worth?",
			Tool:     "exobiology_log",
			Args:     map[string]any{"unsold_only": true},
			Journals: exobiologyFolder,
			WantRows: true,
			// The bodies that hold an analysed species not sold, each with
			// those species alone, and its genera as in EX1: the figures are
			// those of EX1, which counts the same species, and so is what the
			// death took out, though Europa, where it was, is not listed.
			Check: all(
				exobiologyRecordsAre(unsoldOnly(pick(exobiologyBodies(), 1, 2, 3))...),
				resultIs("total", 3.0),
				resultHas("unsold", fieldsAre(exobiologyUnsold(4, exoAurasusValue+exoFractusValue+exoBiconcavisValue, 1, 1))),
				resultHas("unmatched_sales", fieldsAre(exobiologyUnmatched)),
				removedByDeathsIs(1, exoPennataValue, exoDeathBeforeAsOf),
				resultLacks("no_record"),
				resultIs("counts_from_reason", "oldest_journal"),
				notListed(bodyRecordsPart),
			),
			LiveCheck: exobiologyLiveCheckWith(exobiologySpeciesAnalysedNotSold),
		},
		{
			ID:       "EX3",
			Question: "What exobiology have I done in Alpha Centauri?",
			Tool:     "exobiology_log",
			Args:     map[string]any{"system": "alpha centauri"},
			Journals: exobiologyFolder,
			WantRows: true,
			// The system is matched ignoring case: the two bodies of Alpha
			// Centauri, and the figures of those alone, but the unmatched
			// sale, which names no body, of the whole look-back. What the
			// death took out was on Europa, so nothing is said of it.
			Check: all(
				exobiologyRecordsAre(pick(exobiologyBodies(), 0, 1)...),
				resultIs("total", 2.0),
				resultHas("unsold", fieldsAre(exobiologyUnsold(2, exoBiconcavisValue, 1, 1))),
				resultHas("unmatched_sales", fieldsAre(exobiologyUnmatched)),
				resultLacks("removed_by_deaths"),
				resultLacks("no_record"),
				notListed(bodyRecordsPart),
			),
			LiveCheck: exobiologyLiveCheckWith(),
		},
		{
			ID:       "EX4",
			Question: "Have I already analysed anything on Mars, Titan or Pluto?",
			Tool:     "exobiology_log",
			Args:     map[string]any{"bodies": []string{"mars", "Titan", "Pluto"}},
			Journals: exobiologyFolder,
			WantRows: true,
			// Each name is matched ignoring case: Mars and Titan, newest
			// first, with the figures of those two, and Pluto, of which the
			// folder holds nothing, as typed in no_record.
			Check: all(
				exobiologyRecordsAre(pick(exobiologyBodies(), 2, 3)...),
				textsAre("no_record", "Pluto"),
				resultIs("total", 2.0),
				resultHas("unsold", fieldsAre(exobiologyUnsold(2, exoAurasusValue+exoFractusValue, 0, 0))),
				resultHas("unmatched_sales", fieldsAre(exobiologyUnmatched)),
				resultLacks("removed_by_deaths"),
				notListed(bodyRecordsPart),
			),
			LiveCheck: exobiologyLiveCheckWith(namesGivenWithAtMost("no_record", bodyRecordsPart, 3)),
		},
		{
			ID:       "EX5",
			Question: "Which of Mars, Ganymede and Callisto have I mapped, which genera are on them, and which genera have I not analysed yet?",
			Tool:     "exobiology_log",
			Args:     map[string]any{"bodies": []string{"Mars", "Ganymede", "Callisto"}},
			Journals: exobiologyFolder,
			WantRows: true,
			// A body named is given whatever it holds: Ganymede, mapped with
			// no genera, no genus not analysed and no species, beside Mars
			// and Callisto as in EX1; every name found, so no_record is
			// empty.
			Check: all(
				exobiologyRecordsAre(exobiologyBodies()[3], exobiologyBodies()[4], exobiologyGanymede()),
				textsAre("no_record"),
				resultIs("total", 3.0),
				resultHas("unsold", fieldsAre(exobiologyUnsold(1, exoFractusValue, 0, 0))),
				resultLacks("removed_by_deaths"),
				notListed(bodyRecordsPart),
			),
			LiveCheck: exobiologyLiveCheckWith(namesGivenWithAtMost("no_record", bodyRecordsPart, 3)),
		},
		{
			ID:       "ST1",
			Question: "How far from the start have I been?",
			Tool:     "career_statistics",
			Args:     map[string]any{"sections": []string{"exploration"}},
			Journals: careerFolder,
			WantRows: true,
			// The section is matched ignoring case, and its figures are those
			// of the newer login's line, a decimal with every digit the game
			// wrote; statistics_as_of is that line's time.
			Check: all(
				careerSectionsAre(pick(careerSections(), 3)...),
				resultIsBeforeAsOf("statistics_as_of", careerLastLineAt.Sub(careerStatisticsAt)),
				textsAre("sections_not_found"),
				resultLacks("section_names"),
				resultLacks("sections_left_out"),
				notListed(statisticsPart),
			),
			LiveCheck: careerStatisticsLiveCheckWith(
				namesGivenWithAtMost("sections_not_found", statisticsPart, 1), rowsAtMost(statisticsRows, 1),
			),
		},
		{
			ID:       "ST2",
			Question: "What are my career statistics in the game?",
			Tool:     "career_statistics",
			Args:     map[string]any{},
			Journals: careerFolder,
			WantRows: true,
			// Every section of the newer login's line in order of name, which
			// is not the line's order, with every figure: the whole number of
			// nine digits, a section of a made-up name, and one that holds no
			// number, whose two values are counted. The one value of the line
			// that is no section is counted too.
			Check: all(
				careerSectionsAre(careerSections()...),
				resultIsBeforeAsOf("statistics_as_of", careerLastLineAt.Sub(careerStatisticsAt)),
				resultIs("values_outside_sections", 1.0),
				resultLacks("sections_not_found"),
				resultLacks("section_names"),
				resultLacks("sections_left_out"),
				notListed(statisticsPart),
			),
			LiveCheck: careerStatisticsLiveCheckWith(),
		},
		{
			ID:       "ST3",
			Question: "What do my statistics say about my bank account and about piracy?",
			Tool:     "career_statistics",
			Args:     map[string]any{"sections": []string{"bank account", "Piracy"}},
			Journals: careerFolder,
			WantRows: true,
			// The name of two words finds the section the game joins with an
			// underscore, the Merc Coin among its figures; the other, of
			// which the line has no section, is given back as typed, with the
			// names of every section to choose from.
			Check: all(
				careerSectionsAre(pick(careerSections(), 0)...),
				textsAre("sections_not_found", "Piracy"),
				textsAre("section_names", careerBankAccount, careerCombat, careerMadeUpSection, careerExploration, careerNoFigures),
				resultLacks("sections_left_out"),
				notListed(statisticsPart),
			),
			LiveCheck: careerStatisticsLiveCheckWith(
				namesGivenWithAtMost("sections_not_found", statisticsPart, 2), rowsAtMost(statisticsRows, 2),
			),
		},
		{
			ID:       "FR1",
			Question: "What is my reputation with Mother Gaia?",
			Tool:     "faction_reputation",
			Args:     map[string]any{"factions": []string{"mother gaia"}},
			Journals: careerFolder,
			WantRows: true,
			// The faction is matched ignoring case, and its figure is found
			// in the older file, with the system and the time of the jump
			// that gave it: the player is in another system now.
			Check: all(
				careerRecordsAre(careerGaia),
				rowsAreBeforeAsOf(factionRecordRows, "seen_at", careerLastLineAt.Sub(careerJumpedAt)),
				textsAre("not_seen"),
				resultLacks("at_zero"),
				resultIs("total", 1.0),
				resultIs("page", 0.0),
				resultLacks("next_page"),
				resultIs("counts_from_reason", "oldest_journal"),
				resultGives("counts_from"),
				notListed(factionRecordsPart),
			),
			LiveCheck: factionReputationLiveCheckWith(
				namesGivenWithAtMost("not_seen", factionRecordsPart, 1), rowsAtMost(factionRecordRows, 1),
			),
		},
		{
			ID:       "FR2",
			Question: "Which minor factions do I have a reputation with?",
			Tool:     "faction_reputation",
			Args:     map[string]any{},
			Journals: careerFolder,
			WantRows: true,
			// Every faction of both files whose last figure is not 0, highest
			// first: two equal figures in order of name, the newer figure of
			// the faction both files give one for, and the faction below 0
			// last. The two at 0 are counted.
			Check: all(
				careerRecordsAre(careerFactions()...),
				rowsAreBeforeAsOf(factionRecordRows, "seen_at",
					careerLastLineAt.Sub(careerJumpedAt), careerLastLineAt.Sub(careerPlacedAt), careerLastLineAt.Sub(careerJumpedAt),
					careerLastLineAt.Sub(careerPlacedAt), careerLastLineAt.Sub(careerJumpedAt)),
				resultIs("at_zero", 2.0),
				resultLacks("not_seen"),
				resultIs("total", 5.0),
				resultIs("page", 0.0),
				resultLacks("next_page"),
				resultIs("counts_from_reason", "oldest_journal"),
				notListed(factionRecordsPart),
			),
			LiveCheck: factionReputationLiveCheckWith(
				reputationsAreRanked, knownOrListed("at_zero", factionRecordsPart, numberNotBelowZero),
			),
		},
		{
			ID:       "FR3",
			Question: "How do I stand with Mother Gaia, Example Dock Workers and Example Nomads?",
			Tool:     "faction_reputation",
			Args:     map[string]any{"factions": []string{"Mother Gaia", "Example Dock Workers", "Example Nomads"}},
			Journals: careerFolder,
			WantRows: true,
			// A faction named is given whatever its last figure is, 0 among
			// them; the one no line gave a figure for is given back as typed,
			// and has no row and no figure of 0.
			Check: all(
				careerRecordsAre(careerGaia, careerDockWorkers),
				textsAre("not_seen", "Example Nomads"),
				resultLacks("at_zero"),
				resultIs("total", 2.0),
				notListed(factionRecordsPart),
			),
			LiveCheck: factionReputationLiveCheckWith(
				namesGivenWithAtMost("not_seen", factionRecordsPart, 3), rowsAtMost(factionRecordRows, 3),
			),
		},
		{
			ID:       "FR4",
			Question: "Show me more of those factions.",
			Tool:     "faction_reputation",
			Args:     map[string]any{"limit": 2, "page": 1},
			Journals: careerFolder,
			WantRows: true,
			// The second page of two of FR2's rows: the total and the count
			// of those at 0 are of every page, and there is a third.
			Check: all(
				careerRecordsAre(pick(careerFactions(), 2, 3)...),
				resultIs("total", 5.0),
				resultIs("page", 1.0),
				resultIs("next_page", 2.0),
				resultIs("at_zero", 2.0),
				resultLacks("not_seen"),
				notListed(factionRecordsPart),
			),
			LiveCheck: factionReputationLiveCheckWith(
				reputationsAreRanked, knownOrListed("at_zero", factionRecordsPart, numberNotBelowZero), rowsAtMost(factionRecordRows, 2),
			),
		},
	}
}

// careerStatisticsLiveCheckWith returns the LiveCheck of ST1 to ST3, what
// holds of any answer of career_statistics, with the rules of extra after it:
// statistics_as_of a text unless the statistics are listed in not_known; the
// sections a list, each sound by statisticsAreSound; each count, when given,
// a whole number above 0; and each list of names, when given, a list of
// texts. It requires no number of sections and no section or figure by name.
func careerStatisticsLiveCheckWith(extra ...liveRule) func(map[string]any) []Finding {
	rules := []liveRule{
		gameStateIsAState,
		ageIsNotBelowZero,
		knownOrListed("statistics_as_of", statisticsPart, nonEmptyText),
		isAListOfRows(statisticsRows),
		statisticsAreSound,
		wholeAboveZeroWhenGiven("sections_left_out"),
		wholeAboveZeroWhenGiven("values_outside_sections"),
		textsWhenGiven("sections_not_found"),
		textsWhenGiven("section_names"),
	}
	return liveChecks(append(rules, extra...)...)
}

// factionReputationLiveCheckWith returns the LiveCheck of FR1 to FR4, what
// holds of any answer of faction_reputation, with the rules of extra after
// it: where the record counts from one of its two reasons, or the record
// listed in not_known; the factions a list, each with its name, its system
// and its time as texts and its reputation a number; total not below the
// rows shown unless the record is listed; at_zero, when given, not below 0;
// and not_seen, when given, a list of texts. It requires no number of
// factions and no range of a reputation.
func factionReputationLiveCheckWith(extra ...liveRule) func(map[string]any) []Finding {
	rules := []liveRule{
		gameStateIsAState,
		ageIsNotBelowZero,
		knownOrListed("counts_from_reason", factionRecordsPart, isOneOf(factionCountsFromReasons...)),
		isAListOfRows(factionRecordRows),
		rowsHaveText(factionRecordRows, "faction", "system", "seen_at"),
		rowsAreNumbers(factionRecordRows, "reputation"),
		totalCoversRows(factionRecordRows, factionRecordsPart),
		notBelowZeroWhenGiven("at_zero"),
		textsWhenGiven("not_seen"),
	}
	return liveChecks(append(rules, extra...)...)
}

// exobiologyLiveCheckWith returns the LiveCheck of EX1 to EX5, what holds of
// any answer of exobiology_log, with the rules of extra after it: where the
// log counts from one of its two reasons, or the log listed in not_known; the
// records a list, each sound by exobiologyRecordsAreSound; total not below the
// records shown unless the log is listed; unsold, unless the log is listed, an
// object of four whole numbers not below 0, the counts of values not known and
// in doubt each not above its species; unmatched_sales, when given, with one
// item or more and values not below 0; removed_by_deaths, when given, sound by
// removedByDeathsAreSound; and no_record, when given, a list of texts. It
// requires no number of records.
func exobiologyLiveCheckWith(extra ...liveRule) func(map[string]any) []Finding {
	rules := []liveRule{
		gameStateIsAState,
		ageIsNotBelowZero,
		knownOrListed("counts_from_reason", bodyRecordsPart, isOneOf(exobiologyCountsFromReasons...)),
		isAListOfRows(bodyRecordRows),
		exobiologyRecordsAreSound,
		totalCoversRows(bodyRecordRows, bodyRecordsPart),
		exobiologyUnsoldIsSound,
		unmatchedSalesAreSound,
		removedByDeathsAreSound,
		textsWhenGiven("no_record"),
	}
	return liveChecks(append(rules, extra...)...)
}

// marketLiveCheckWith returns the LiveCheck of CM1 to CM3, what holds of any
// answer of current_market, with the rules of extra after it: market_as_of a
// text unless the market is listed in not_known; the commodities a list;
// every row with a name and a code, each figure it gives a whole number not
// below 0, and a stock or a demand above 0; total not below the rows shown
// unless the market is listed; not_traded, when given, not below 0; and
// player_at_this_station true or false unless it or the market is listed. It
// requires no number of rows and no bracket's range.
func marketLiveCheckWith(extra ...liveRule) func(map[string]any) []Finding {
	rules := []liveRule{
		gameStateIsAState,
		ageIsNotBelowZero,
		knownOrListed("market_as_of", marketPart, nonEmptyText),
		isAListOfRows(commodityRows),
		rowsHaveText(commodityRows, "name", "code"),
		rowsWholeNotBelowZero(commodityRows, marketFigureFields...),
		marketRowsAreTraded,
		totalCoversRows(commodityRows, marketPart),
		notBelowZeroWhenGiven("not_traded"),
		knownOrAnyListed("player_at_this_station", []string{playerAtThisStationPart, marketPart}, isBool),
	}
	return liveChecks(append(rules, extra...)...)
}

// tradeLogLiveCheckWith returns the LiveCheck of TL1 to TL3, what holds of
// any answer of trade_log, with the rules of extra after it: where it counts
// from one of its reasons, or the trades listed in not_known; its three lists
// lists; every trade a buy or a sell, with a commodity and its code, and a
// count, a price and a total that are numbers; no not_bought on a purchase,
// and no profit_cr beside not_bought; total not below the number of trades
// shown; the totals, where given, an object whose trades is its buys plus
// its sales; and every smuggling price with a commodity, a price, one sale
// or more and a mark. It requires no number of rows.
func tradeLogLiveCheckWith(extra ...liveRule) func(map[string]any) []Finding {
	rules := []liveRule{
		gameStateIsAState,
		ageIsNotBelowZero,
		knownOrListed("counts_from_reason", tradesPart, isOneOf(tradeCountsFromReasons...)),
		isAListOfRows(marketTradeRows),
		isAListOfRows(commodityTotalRows),
		isAListOfRows(smugglingPriceRows),
		rowsFieldIsOneOf(marketTradeRows, "kind", tradeKinds...),
		rowsHaveText(marketTradeRows, "commodity", "commodity_code"),
		rowsAreNumbers(marketTradeRows, "count", "price_cr", "total_cr"),
		tradeRowsAreSound,
		totalCoversRows(marketTradeRows, tradesPart),
		tradeTotalsAreSound,
		rowsHaveText(smugglingPriceRows, "commodity"),
		smugglingPricesAreSound,
	}
	return liveChecks(append(rules, extra...)...)
}

// finesAndBountiesLiveCheck is the LiveCheck of LS1 and LS2: what holds of
// any answer of fines_and_bounties. Its three lists are lists; every row has
// a faction, and an estimate and a number of crime lines above zero; every
// record is of one of the six lines; where it counts from is one of its
// reasons, or the whole is listed in not_known; the sums, where given, add up
// and are left out once a listed record is of a crime line or a crime line
// could not be read; and where they are left out, not_known says so. It
// requires no number of rows or records.
var finesAndBountiesLiveCheck = liveChecks(
	gameStateIsAState,
	ageIsNotBelowZero,
	isAListOfRows(fineRows),
	isAListOfRows(bountyOnPlayerRows),
	isAListOfRows(crimeRecordRows),
	rowsHaveText(fineRows, "faction"),
	rowsHaveText(bountyOnPlayerRows, "faction"),
	rowsAboveZero(fineRows, "estimated_cr"),
	rowsAboveZero(fineRows, "crimes"),
	rowsAboveZero(bountyOnPlayerRows, "estimated_cr"),
	rowsAboveZero(bountyOnPlayerRows, "crimes"),
	rowsFieldIsOneOf(crimeRecordRows, "line", crimeLines...),
	knownOrListed("counts_from_reason", crimesPart, isOneOf(crimeCountsFromReasons...)),
	knownOrAnyListed("estimated_owed_cr", []string{crimeSumsPart, crimesPart}, numberNotBelowZero),
	crimeSumsAreSound,
	crimeSumsLeftOutAfterACrimeRecord,
)

// politicsLiveCheck is the LiveCheck of PO1 to PO3: what holds of any answer
// of current_system_politics.
var politicsLiveCheck = liveChecks(
	gameStateIsAState,
	ageIsNotBelowZero,
	knownOrListed("system", "system", nonEmptyText),
	isAListOfRows(factionRows),
	isAListOfRows(conflictRows),
	factionsAreSound,
	conflictsAreSound,
	systemPowerplayIsSound,
)

// signalsLiveCheckWith returns the LiveCheck of SG1 to SG3, what holds of
// any answer of current_system_signals, with the rules of extra after it:
// the system and the time the list counts from given, or the system and the
// signals listed in not_known; every row with a type and a count above 0; no
// carrier's row with a name; and total not above signals_total.
func signalsLiveCheckWith(extra ...liveRule) func(map[string]any) []Finding {
	rules := []liveRule{
		gameStateIsAState,
		ageIsNotBelowZero,
		knownOrListed("system", "system", nonEmptyText),
		knownOrListed("listed_since", "signals", nonEmptyText),
		isAListOfRows(signalRows),
		rowsHaveText(signalRows, "type"),
		rowsAboveZero(signalRows, "count"),
		carrierRowsHaveNoName,
		totalNotAbove("signals_total", checkNotAboveSignals, "signals"),
	}
	return liveChecks(append(rules, extra...)...)
}

// synthesisLiveCheckWith returns the LiveCheck of SY1 to SY3, what holds of
// any answer of synthesis, with the rules of extra after it: the recipes a
// list; every recipe with a kind, a grade of the three and one ingredient or
// more, each needed once or more; a recipe's times_possible, where given,
// the times its own needed and held give, and absent only when the holdings
// are listed in not_known; times_possible_note given exactly when a recipe
// has times_possible; and recipes_note given.
func synthesisLiveCheckWith(extra ...liveRule) func(map[string]any) []Finding {
	rules := []liveRule{
		gameStateIsAState,
		ageIsNotBelowZero,
		isAListOfRows(recipeRows),
		rowsHaveText(recipeRows, "kind"),
		rowsFieldIsOneOf(recipeRows, "grade", synthesisGrades...),
		synthesisRowsAreSound,
		noteExactlyWhen("times_possible_note", checkNoteWithTimes, aRecipeHasTimes),
		givenText("recipes_note"),
	}
	return liveChecks(append(rules, extra...)...)
}

// storedShipsLiveCheck is the LiveCheck of SS1 and SS2: what holds of any
// answer of stored_ships, its rebuy costs among it.
var storedShipsLiveCheck = liveChecks(
	gameStateIsAState,
	ageIsNotBelowZero,
	knownOrListed(shipRows, "ships", isList),
	rowsHaveText(shipRows, "type"),
	rowsPlacedOrInTransit(shipRows),
	totalCoversRows(shipRows, "ships"),
	shipNamesNotBlank("flying"),
	rowShipNamesNotBlank(shipRows),
	storedRebuyIsSound,
	storedRebuyListedWhenARowLacksIt,
	noteExactlyWhen("rebuy_cost_note", checkNoteWithRowZero, aStoredRebuyIsZero),
)

// nearestRawTraderWithLargePad is what any correct answer to S1 and to S6
// must be: raw material traders at stations with a large pad, nearest
// first.
var nearestRawTraderWithLargePad = eachRow(byDistance,
	fieldIs("material_trader", "raw"),
	fieldIs("largest_pad", "large"),
	fieldIs("kind", "station"),
)

// solToColoniaLy is the distance from Sol to Colonia that D1 and D3 assert:
// Spansh gives Sol as 0, 0, 0 and Colonia as -9530.5, -910.28125,
// 19808.125, which are 22000.474 ly apart.
const solToColoniaLy = 22000.47

// solToMaiaLy is the distance from Sol to Maia that RT1 and RT2 assert: Spansh
// gives Sol as 0, 0, 0 and Maia as -81.78125, -149.4375, -343.375, which are
// 383.309 ly apart.
const solToMaiaLy = 383.31

// solToMaiaRoute is what any correct answer to RT1 and to RT2 must be: a
// complete route from Sol to Maia for one made-up ship, whose own figures came
// from from, given for RT1, whose call types them, and ship for RT2. It asserts
// the ends, the settings, every figure with its origin and what follows from
// them, which no other route Spansh may find changes, and of the route itself
// only that it is whole.
//
// The ship is 400 t with a tank of 32 t and 64 t of cargo; its drive burns at
// most 5.2 t a jump, at a power of 2.45 and a multiplier of 0.013, has an
// optimal mass of 1,821.25 t, and has a booster of 10.5 ly beside it. So it
// jumps 62.35 ly with no cargo and fuel for one jump, 52.86 ly with its cargo
// and a full tank, and 55.28 ly with its cargo and fuel for one jump: the
// distance is 6.93 of those jumps, so min_jumps is 7.
func solToMaiaRoute(from string) func(map[string]any) error {
	figure := func(name string, value float64, from string) map[string]any {
		return map[string]any{"figure": name, "value": value, "from": from}
	}
	return all(
		resultIs("status", "complete"),
		resultPasses(fieldHasText("plot_id")),
		resultLacks("hint"),
		resultIs("from_system", "Sol"),
		resultIs("to_system", "Maia"),
		resultNear("distance_ly", solToMaiaLy, 0.01),
		resultIs("use_neutron_stars", true),
		resultHas("settings",
			fieldsAre(map[string]any{
				"refuel_every_scoopable_star": true,
				"min_fuel_left_t":             0.0,
				"fsd_injections":              "none",
				"already_supercharged":        false,
				"ignore_secondary_stars":      false,
				"route_style":                 "beam",
			}),
			entryTest(fieldAbsent("fsd_injection_grade")),
		),
		rowsExactly("figures", []string{"figure", "value", "from"},
			figure("unladen_mass_t", 400, from),
			figure("fuel_capacity_t", 32, from),
			figure("optimal_mass_t", 1821.25, from),
			figure("max_fuel_per_jump_t", 5.2, "drive_table"),
			figure("fuel_power", 2.45, "drive_table"),
			figure("fuel_multiplier", 0.013, "drive_table"),
			figure("guardian_booster_ly", 10.5, from),
			figure("neutron_boost_factor", 4, "drive_table"),
			figure("cargo_t", 64, from),
		),
		resultIs("drive", "5A SCO"),
		resultNear("max_jump_range_ly", 62.35, 0.01),
		resultNear("full_tank_jump_range_ly", 52.86, 0.01),
		resultIs("min_jumps", 7.0),
		routeIsWhole,
		resultPasses(fieldHasText("plotted_at")),
		warningNames("full main tank"),
	)
}

// The stored journal folder of RT2, and its ship: a made-up name, ident and id,
// and the figures of RT1's call. The player is in Sol, as in currentSystemFolder.
// Its builder, in this package's tests, writes the same values.
const (
	routeShipFolder = "route_ship"
	routeShipType   = "Asp Explorer"
	routeShipID     = 7305
	routeShipName   = "Example Pathfinder"
	routeShipIdent  = "EX-73"
)

// The stored journal folder of S6 and D3, and where its player is: the
// commander logs in docked at a well-known public station in Sol, and the
// login has finished. Its builder, in this package's tests, writes the same
// values.
const (
	currentSystemFolder  = "current_system"
	currentSystem        = "Sol"
	currentSystemStation = "Abraham Lincoln"
)

// startingSystem is how a tool's call names the system it starts from, and
// how its answer says that system is where the player is.
type startingSystem struct {
	arg  string // the argument that names it
	flag string // the property of the answer that is true when it was not named
}

// startingSystems holds the starting system of each tool whose call starts
// from one: the seven searches, the distance between two systems, a route
// between two systems and the factions of one system.
var startingSystems = map[string]startingSystem{
	"find_stations":          {"reference_system", "reference_is_player_location"},
	"find_commodity_markets": {"reference_system", "reference_is_player_location"},
	"station_market":         {"reference_system", "reference_is_player_location"},
	"find_ships_and_modules": {"reference_system", "reference_is_player_location"},
	"find_bodies":            {"reference_system", "reference_is_player_location"},
	"find_systems":           {"reference_system", "reference_is_player_location"},
	"find_stars":             {"reference_system", "reference_is_player_location"},
	"system_distance":        {"from_system", "from_is_player_location"},
	"plan_route":             {"from_system", "from_is_player_location"},
	"system_factions":        {"system", "system_is_player_location"},
}

// startedFromThePlayersSystem returns a Check that requires an answer of
// tool to have started from the player's system, which is Sol in every folder
// a search is asked against: the answer names Sol as its starting system, says that
// it was the player's, and says when the journal placed the player there
// and how long ago, an age never below zero.
func startedFromThePlayersSystem(tool string) func(map[string]any) error {
	start, ok := startingSystems[tool]
	if !ok {
		return func(map[string]any) error {
			return fmt.Errorf("%s starts from no system", tool)
		}
	}
	return all(
		resultIs(start.arg, currentSystem),
		resultIs(start.flag, true),
		resultPasses(fieldHasText("player_location_seen_at")),
		resultPasses(atLeast("player_location_age_seconds", 0)),
	)
}

// AskedFromThePlayersSystem returns s as a player in s's starting system
// asks it without naming that system: the same call with its starting
// system left out, asked against the folder current_system, whose player is
// in Sol, and s's recorded set. Its ID is s's with "_from_the_players_system"
// after it. The server must send Spansh exactly what it sends for s, which
// is why s's set answers it; its Check is s's, and also requires that the
// answer started from the player's system.
//
// It returns an error when s's tool starts from no system, when s's call
// does not start from Sol, or when s has a journal folder or no recorded
// set.
func (s Scenario) AskedFromThePlayersSystem() (Scenario, error) {
	start, ok := startingSystems[s.Tool]
	if !ok {
		return Scenario{}, fmt.Errorf("scenarios: %s calls %s, which starts from no system", s.ID, s.Tool)
	}
	if name, _ := s.Args[start.arg].(string); name != currentSystem {
		return Scenario{}, fmt.Errorf("scenarios: %s's %s is %v; the player of %s is in %s", s.ID, start.arg, s.Args[start.arg], currentSystemFolder, currentSystem)
	}
	if s.Journals != "" || !s.HasSet() {
		return Scenario{}, fmt.Errorf("scenarios: %s is not a search asked against a recorded set alone", s.ID)
	}
	args := make(map[string]any, len(s.Args))
	for k, v := range s.Args {
		if k != start.arg {
			args[k] = v
		}
	}
	asked := s
	asked.ID = s.ID + "_from_the_players_system"
	asked.Args = args
	asked.SetOf = s.SetID()
	asked.Journals = currentSystemFolder
	asked.Check = all(s.Check, startedFromThePlayersSystem(s.Tool))
	return asked, nil
}

// FromThePlayersSystem returns, for each tool whose call starts from a
// system, in the order of All, the first scenario of All with that tool
// whose call starts from Sol, asked from the player's system as
// AskedFromThePlayersSystem gives it: one for each of the seven searches, one
// for the distance between two systems, one for a route between two systems
// and one for the factions of one system.
func FromThePlayersSystem() []Scenario {
	var out []Scenario
	done := map[string]bool{}
	for _, s := range All() {
		if done[s.Tool] {
			continue
		}
		asked, err := s.AskedFromThePlayersSystem()
		if err != nil {
			continue
		}
		done[s.Tool] = true
		out = append(out, asked)
	}
	return out
}

// The stored journal folder of CS1 to CS3, and the made-up values it holds
// that their checks assert. Its builder, in this package's tests, writes the
// same values.
const (
	commanderFolder    = "commander"
	commanderSystem    = "Sol"
	commanderStation   = "Abraham Lincoln"
	commanderCredits   = 1234567
	commanderShipCode  = "CobraMkIII"
	commanderShipType  = "Cobra Mk III"
	commanderShipName  = "Example Voyager"
	commanderShipIdent = "EX-01"
)

// The stored journal folder of SL1 to SL6, and the made-up values it holds
// that their checks assert. The plant's capacity is the stock power plant
// table's figure for the folder's plant, and the draw the sum of the
// folder's ModulesInfo.json. The rebuy cost is the loadout line's, and the
// two counts of ammunition those of its multi-cannon. Its builder, in this
// package's tests, writes the same values.
const (
	loadoutFolder         = "loadout"
	loadoutDriveBlueprint = "FSD_LongRange"
	// loadoutDriveBlueprintName is the blueprints table's English name for
	// loadoutDriveBlueprint on a frame shift drive, which is EDDI's.
	loadoutDriveBlueprintName = "Increased FSD Range"
	loadoutDriveEffect        = "Mass Manager"
	loadoutMaxJumpRange       = 38.75
	loadoutPlantCapacity      = 15.3
	loadoutDraw               = 9.75
	loadoutRebuy              = 1234500
	loadoutCannonClip         = 90
	loadoutCannonHopper       = 2100
)

// The slots of the folder's two weapons: the multi-cannon, with ammunition,
// and the pulse laser, with none.
const (
	loadoutCannonSlot = "MediumHardpoint2"
	loadoutLaserSlot  = "MediumHardpoint1"
)

// loadoutPlainSlots are the slots of the folder's three modules with no
// engineering, in the loadout's order.
var loadoutPlainSlots = []any{"PowerPlant", "LifeSupport", "FuelTank"}

// The stored journal folder of PR1. routePlayerSystem is the system the player
// is in, the second stop of its route; routeStopsAhead are the systems after
// it, in the route's order.
const (
	routeFolder       = "route"
	routePlayerSystem = "Orange Example"
)

var routeStopsAhead = []any{"Red Example", "Neutron Example", "Dwarf Example"}

// The stored journal folder of MA1 to MA3, and the made-up count its checks
// assert: the Arsenic the player holds after the collection.
const (
	materialsFolder  = "materials"
	materialsArsenic = 103
)

// materialsGrade5Encoded are the symbols of the folder's two grade 5 encoded
// materials, in the order of their names.
var materialsGrade5Encoded = []any{"adaptiveencryptors", "dataminedwake"}

// The stored journal folder of CG1 and CG2, the type and the id of its ship,
// and the size of the ship's hold. The ship of the folder powerplay_cargo is of
// the same type.
const (
	cargoFolder   = "cargo"
	cargoShipType = "Type-6 Transporter"
	cargoShipID   = 12
	cargoCapacity = 64
)

// The stored journal folder of CG3, the id of its ship, the code of the
// Powerplay goods its Cargo.json lists, a code of the bundled table whose name
// names no Power, and how many units of them. Its builder, in this package's
// tests, writes them.
const (
	powerplayCargoFolder = "powerplay_cargo"
	powerplayCargoShipID = 36
	powerplayCargoGood   = "restrictedpackage"
	powerplayCargoUnits  = 6
)

// The stored journal folder of EN1 to EN5, and of EP3 and EP5, and the kind of
// module EN5's word is read as, by its English name.
const (
	engineersFolder       = "engineers"
	engineersOffersReadAs = "Shield Generator"
)

// The stored journal folder of EP1, EP2 and TR2, and the type and the id of
// its ship.
const (
	planFolder   = "plan"
	planShipType = "Asp Explorer"
	planShipID   = 13
)

// The stored journal folder of TR1, and the symbols its check asserts: the
// material wanted, the source of its own group a grade below it, and the
// source of another encoded group at its grade. Its builder, in this
// package's tests, writes them, with the counts the check asserts.
const (
	tradeFolder     = "trade"
	tradeTarget     = "dataminedwake"
	tradeGradeUp    = "hyperspacetrajectories"
	tradeOtherGroup = "adaptiveencryptors"
)

// The stored journal folder of MI1, and its missions as an answer names
// them: each by the title the game gave it, and Z, which the folder holds
// no acceptance of, by the code its login's list gives.
const (
	missionsFolder = "missions"
	missionA       = "Deliver 20 units of Gold"
	missionB       = "Kill 12 pirates in Alpha Centauri"
	missionC       = "Courier data to Wolf 359"
	missionE       = "Courier data to Barnard's Star"
	missionZ       = "Mission_Collect"
	missionBSystem = "Alpha Centauri"
)

// missionStatuses are the statuses a row of an answer of missions can have.
var missionStatuses = []any{"active", "ready_to_hand_in", "failed", "expired"}

// The stored journal folder of RK1, which PP2 is asked against too.
const ranksFolder = "ranks"

// The stored journal folder of PP1, PO1 and RK2, and the made-up values it
// holds that their checks assert. The Power is one that does not exist in
// the game; the system and the factions are well-known public ones, with
// made-up politics. Its builder, in this package's tests, writes the same
// values.
const (
	powerplayFolder = "powerplay"
	// powerplayPower is the Power the player is pledged to, which controls
	// the system: journaltest's DefaultPower.
	powerplayPower = "Made Up Power"
	// powerplayRival is the other Power present: journaltest's OtherPower.
	powerplayRival = "Another Made Up Power"
	// powerplayRank is the rank the older file's Powerplay line gives.
	powerplayRank = 4
	// powerplayMerits is the total of the newer file's last merits line.
	powerplayMerits = 10650
	// powerplayNextRankMerits is what rank 5 takes by the community's rule.
	powerplayNextRankMerits = 15000
	powerplaySystem         = "Sol"
	powerplayState          = "Fortified"
	// politicsControllingFaction controls the system.
	politicsControllingFaction = "Mother Gaia"
	// politicsPendingFaction has politicsPendingState pending.
	politicsPendingFaction = "Sol Constitution Party"
	politicsPendingState   = "Boom"
)

// politicsFactionsByInfluence are the factions of the folder's place line,
// highest influence first; the line lists them in another order. The first
// two are at war, in that order.
var politicsFactionsByInfluence = []any{politicsControllingFaction, politicsPendingFaction, "Sol Workers' Party"}

// powerplayReputation and powerplayStandings are the reputation with the
// superpowers of the newer login, in the order of superpowers, and the word
// of each: 35 is the threshold of friendly.
var (
	powerplayReputation = []any{35.0, 12.5, -50.0, 0.5}
	powerplayStandings  = []any{"friendly", "cordial", "unfriendly", "neutral"}
)

// superpowers are the superpowers of an answer of commander_ranks, in its
// order.
var superpowers = []any{"federation", "empire", "alliance", "independent"}

// The stored journal folder of PO2, and the system its player jumps into,
// a well-known public one with made-up politics: no Power controls it, and
// its Powers are the two with conflict progress, in the line's order, with
// the progress of each.
const (
	unoccupiedFolder = "unoccupied"
	unoccupiedSystem = "Alpha Centauri"
)

var (
	unoccupiedPowers   = []any{powerplayRival, powerplayPower}
	unoccupiedProgress = []any{0.5, 0.25}
)

// The stored journal folder of SG1 and SG2, and the values it holds that
// their checks assert. Its systems and its station are well-known public
// ones; its installation, its faction and its Powers are made up, and its
// carriers are named by journaltest's made-up names. Its builder, in this
// package's tests, writes the same values.
const (
	signalsFolder = "signals"
	// signalsSystem is the system the player jumps into, an hour before the
	// question.
	signalsSystem               = "Lave"
	signalsStation              = "Lave Station"
	signalsInstallation         = "Made Up Installation"
	signalsNavBeacon            = "Nav Beacon"
	signalsExtractionSite       = "Resource Extraction Site [Low]"
	signalsConflictZone         = "Conflict Zone [Low Intensity]"
	signalsPowerConflictZone    = "Power Conflict Zone [Medium Intensity]"
	signalsSignalSource         = "Unidentified signal source"
	signalsSpawningFaction      = "Made Up Signal Faction"
	signalsSpawningState        = "This made up faction is in a made up boom."
	signalsSolStation           = "Abraham Lincoln"
	signalsAlphaCentauriOutpost = "Hutton Orbital"
	// signalSourceType is the game's type of an unidentified signal source.
	signalSourceType = "USS"
)

// The rows of SG1's answer, in order, field by field: the station, the
// installation, the nav beacon, the extraction sites, the conflict zones
// and the Power conflict zone, the fleet carriers and the squadron carrier,
// each a row of its type and name with the most of its lines of one second;
// then the signal sources, the Power's first, which expires twenty-five
// minutes after the question, the faction's that expires thirty minutes
// after it, and the faction's whose time ran out forty minutes before it.
var (
	signalsTypes = []any{
		"StationCoriolis", "Installation", "NavBeacon", "ResourceExtraction", "Combat", "Combat",
		"FleetCarrier", "SquadronCarrier", signalSourceType, signalSourceType, signalSourceType,
	}
	signalsNames = []any{
		signalsStation, signalsInstallation, signalsNavBeacon, signalsExtractionSite, signalsConflictZone, signalsPowerConflictZone,
		nil, nil, signalsSignalSource, signalsSignalSource, signalsSignalSource,
	}
	signalsCounts         = []any{1.0, 1.0, 1.0, 2.0, 3.0, 1.0, 3.0, 1.0, 1.0, 1.0, 1.0}
	signalsExpired        = []any{nil, nil, nil, nil, nil, nil, nil, nil, false, false, true}
	signalsSpawningPowers = []any{nil, nil, nil, nil, nil, nil, nil, nil, powerplayPower, nil, nil}
)

// signalsCarriers are the names the folder's carrier lines give: journaltest's
// made-up ones, which no answer may hold. signalsOtherSystemsNames are the
// names of the signals the folder lists in Sol and in Alpha Centauri, which
// an answer in Lave does not show.
var (
	signalsCarriers = []string{
		"MADE UP CARRIER ONE XXX-001", "MADE UP CARRIER TWO XXX-002",
		"MADE UP CARRIER THREE XXX-003", "MADE UP SQUADRON CARRIER XXX-004",
	}
	signalsOtherSystemsNames = []string{signalsSolStation, signalsAlphaCentauriOutpost}
)

// pledgeCountsFromReasons are the reasons an answer of powerplay_status can
// give for the time a figure counts from.
var pledgeCountsFromReasons = []any{"cycle_start", "oldest_journal", "look_back_limit"}

// pledgeParts are the parts of an answer of powerplay_status that say
// something of the pledge, which not_known lists only when the player is
// pledged, or when the pledge is not known.
var pledgeParts = []string{"pledged", "pledged_power", "rank", "merits", "pledged_since", "next_rank_merits"}

// The stored journal folders of LS1 and LS2, the lists of an answer of
// fines_and_bounties, and the values its folders hold that their checks
// assert. The systems and the factions of crimes are well-known public ones,
// the three the folder vouchers names and one more; the factions of
// crimes_new_form are made up, and its Power is journaltest's DefaultPower.
// Every amount is made up and shows no rule of the game. Their builders, in
// this package's tests, write the same values.
const (
	crimesFolder        = "crimes"
	crimesNewFormFolder = "crimes_new_form"
	fineRows            = "fines"
	bountyOnPlayerRows  = "bounties_on_player"
	crimeRecordRows     = "crime_records"
	// crimesPart is the part not_known lists when the fines and bounties are
	// not known, and crimeSumsPart the part it lists when the sums are not
	// given.
	crimesPart    = "fines_and_bounties"
	crimeSumsPart = "estimated_owed_cr"
	// crimesOldGameVersion is the game version of the two files of crimes,
	// a build before update 4.5.0.0; crimesNewGameVersion that of the one
	// file of crimes_new_form.
	crimesOldGameVersion = "4.4.2.1"
	crimesNewGameVersion = "4.5.0.0"
	// The commander logs in in crimesFirstSystem and jumps to
	// crimesSecondSystem.
	crimesFirstSystem  = "Sol"
	crimesSecondSystem = "Alpha Centauri"
	// crimesFirstFaction fines the player; crimesSecondFaction puts
	// bounties on them in both systems; crimesThirdFaction's bounties are
	// paid by its name; and crimesFourthFaction, which fined nothing, is
	// paid fines.
	crimesFirstFaction  = voucherGaia
	crimesSecondFaction = voucherWorkers
	crimesThirdFaction  = voucherConstitution
	crimesFourthFaction = "Alpha Centauri Inc"
	// The jurisdictions of crimes_new_form: two made-up factions and a
	// made-up Power.
	crimesSyndicate = "Made Up Syndicate"
	crimesCartel    = "Made Up Cartel"
	crimesPower     = "Made Up Power"
)

// crimeRowFields are the fields of a row of fines_and_bounties that are no
// time; crimeRecordFields those of a record.
var (
	crimeRowFields    = []string{"faction", "system", "estimated_cr", "crimes", "game_version"}
	crimeRecordFields = []string{
		"line", "system", "game_version", "jurisdiction_type", "jurisdiction",
		"fine", "bounty", "confirmed", "confirmed_fine", "confirmed_bounty", "all_fines",
	}
)

// crimeLines are the lines a record of fines_and_bounties can be of, by the
// journal's own names; crimeLinesOfACrime are those of them that are crime
// lines, the others being payment lines.
var (
	crimeLines         = []any{"CommitCrime", "CrimeConfirm", "CrimeBountyPayoff", "Surrender", "PayFines", "PayBounties"}
	crimeLinesOfACrime = crimeLines[:4]
)

// crimeCountsFromReasons are the reasons an answer of fines_and_bounties can
// give for the time it counts from.
var crimeCountsFromReasons = []any{"oldest_journal", "look_back_limit"}

// The stored journal folder of TL1 to TL3, the lists of an answer of
// trade_log, and the values its folder holds that their checks assert. The
// systems and stations are well-known public ones, and the commodities are
// the game's own; every count and price is made up and shows no rule of the
// game, and each station's government is one of the game's words assigned by
// hand, which shows no real station's government. Its builder, in this
// package's tests, writes the same values.
const (
	marketTradesFolder = "market_trades"
	marketTradeRows    = "trades"
	commodityTotalRows = "commodity_totals"
	smugglingPriceRows = "latest_smuggling_prices"
	// tradesPart is the part not_known lists when the trades are not known.
	tradesPart = "trades"
	// tradesOldGameVersion is the game version of the older file of
	// market_trades, a build before update 4.5.0.0, and tradesNewGameVersion
	// that of the newer file.
	tradesOldGameVersion = "4.4.2.1"
	tradesNewGameVersion = "4.5.0.0"
	// The systems of the folder, and the station of each that the player
	// docks at.
	tradesSol              = "Sol"
	tradesSolStation       = "Abraham Lincoln"
	tradesLave             = "Lave"
	tradesLaveStation      = "Lave Station"
	tradesShinrarta        = "Shinrarta Dezhra"
	tradesShinrartaStation = "Jameson Memorial"
	tradesCentauri         = "Alpha Centauri"
	tradesCentauriStation  = "Hutton Orbital"
	// The display texts of the securities of the four systems, as the game
	// writes them.
	tradesSolSecurity       = "High Security"
	tradesLaveSecurity      = "Low Security"
	tradesShinrartaSecurity = "Medium Criminal"
	tradesCentauriSecurity  = "Medium Security"
	// The display texts of the governments of the four stations. Lave
	// Station's and Jameson Memorial's are the one symbol,
	// $government_Anarchy;, which the build before update 4.5.0.0 writes as
	// Anarchy and update 4.5.0.0 as Criminal.
	tradesSolGovernment       = "Democracy"
	tradesLaveGovernment      = "Anarchy"
	tradesShinrartaGovernment = "Criminal"
	tradesCentauriGovernment  = "Corporate"
	// The codes of the commodities traded, and their display names.
	tradesGold                = "gold"
	tradesGoldName            = "Gold"
	tradesBattleWeapons       = "battleweapons"
	tradesBattleWeaponsName   = "Battle Weapons"
	tradesPersonalWeapons     = "personalweapons"
	tradesPersonalWeaponsName = "Personal Weapons"
	tradesNarcotics           = "basicnarcotics"
	tradesNarcoticsName       = "Narcotics"
)

// tradeRowFields are the fields of a trade of trade_log that are no time;
// commodityTotalFields those of a row of commodity_totals, and
// smugglingPriceFields those of a row of latest_smuggling_prices.
var (
	tradeRowFields = []string{
		"kind", "commodity", "commodity_code", "count", "price_cr", "total_cr", "avg_price_paid_cr", "profit_cr", "not_bought",
		"black_market", "stolen", "illegal", "station", "system", "station_government", "system_security",
	}
	commodityTotalFields = append([]string{"commodity", "commodity_code"}, tradeFigureFields...)
	smugglingPriceFields = []string{
		"commodity", "commodity_code", "station", "system", "station_government", "system_security",
		"price_cr", "black_market", "stolen", "illegal", "sales",
	}
)

// tradeFigureFields are the figures of a set of trades, in totals and in a
// row of commodity_totals, in the order tradeTotals and commodityTotal take
// them.
var tradeFigureFields = []string{
	"buys", "sales", "bought_t", "cost_cr", "sold_t", "revenue_cr", "profit_cr", "sold_not_bought_t", "revenue_not_bought_cr",
}

// tradeKinds are the kinds of a trade of trade_log.
var tradeKinds = []any{"buy", "sell"}

// tradeCountsFromReasons are the reasons an answer of trade_log can give for
// the time it counts from: those of fines_and_bounties, whose ledger counts
// from the same journal files.
var tradeCountsFromReasons = crimeCountsFromReasons

// tradeMarks are the three marks of a sale of trade_log.
var tradeMarks = []string{"black_market", "stolen", "illegal"}

// marketTrades returns the nine trades of the folder market_trades as
// trade_log shows them, newest first, each with the fields of tradeRowFields
// it has: the gold sold at a market that was not the station held, in Alpha
// Centauri; the two sales of narcotics at Hutton Orbital, the older of whose
// lines named no commodity; the narcotics bought and the personal weapons,
// not bought, sold at Jameson Memorial; the battle weapons and the gold sold
// at Lave Station; and the battle weapons and the gold bought at Abraham
// Lincoln.
func marketTrades() []map[string]any {
	at := func(station, system, government, security string) map[string]any {
		place := map[string]any{"system": system, "system_security": security}
		if station != "" {
			place["station"], place["station_government"] = station, government
		}
		return place
	}
	hutton := at(tradesCentauriStation, tradesCentauri, tradesCentauriGovernment, tradesCentauriSecurity)
	jameson := at(tradesShinrartaStation, tradesShinrarta, tradesShinrartaGovernment, tradesShinrartaSecurity)
	lave := at(tradesLaveStation, tradesLave, tradesLaveGovernment, tradesLaveSecurity)
	lincoln := at(tradesSolStation, tradesSol, tradesSolGovernment, tradesSolSecurity)
	trade := func(kind, name, code string, count, price float64, place map[string]any, more map[string]any) map[string]any {
		row := map[string]any{"kind": kind, "commodity": name, "commodity_code": code, "count": count, "price_cr": price, "total_cr": count * price}
		maps.Copy(row, place)
		maps.Copy(row, more)
		return row
	}
	smuggled := map[string]any{"black_market": true, "illegal": true}
	sold := func(paid, profit float64, marks map[string]any) map[string]any {
		out := map[string]any{"avg_price_paid_cr": paid, "profit_cr": profit}
		maps.Copy(out, marks)
		return out
	}
	return []map[string]any{
		trade("sell", tradesGoldName, tradesGold, 2, 9500, at("", tradesCentauri, "", tradesCentauriSecurity), sold(9000, 1000, nil)),
		trade("sell", tradesNarcoticsName, tradesNarcotics, 4, 4500, hutton, sold(2000, 10000, smuggled)),
		trade("sell", tradesNarcoticsName, tradesNarcotics, 4, 5000, hutton, sold(2000, 12000, smuggled)),
		trade("buy", tradesNarcoticsName, tradesNarcotics, 8, 2000, jameson, nil),
		trade("sell", tradesPersonalWeaponsName, tradesPersonalWeapons, 3, 4000, jameson,
			map[string]any{"avg_price_paid_cr": 0.0, "not_bought": true, "stolen": true}),
		trade("sell", tradesBattleWeaponsName, tradesBattleWeapons, 4, 9000, lave, sold(7000, 8000, smuggled)),
		trade("sell", tradesGoldName, tradesGold, 10, 10000, lave, sold(9000, 10000, nil)),
		trade("buy", tradesBattleWeaponsName, tradesBattleWeapons, 4, 7000, lincoln, nil),
		trade("buy", tradesGoldName, tradesGold, 10, 9000, lincoln, nil),
	}
}

// smugglingPrices returns the three rows of latest_smuggling_prices of the
// folder market_trades, newest first: the narcotics at Hutton Orbital, the
// newer of two sales; the stolen personal weapons at Jameson Memorial, with
// no black market mark; and the battle weapons at Lave Station.
func smugglingPrices() []map[string]any {
	return []map[string]any{
		{
			"commodity": tradesNarcoticsName, "commodity_code": tradesNarcotics, "station": tradesCentauriStation, "system": tradesCentauri,
			"station_government": tradesCentauriGovernment, "system_security": tradesCentauriSecurity,
			"price_cr": 4500.0, "black_market": true, "illegal": true, "sales": 2.0,
		},
		{
			"commodity": tradesPersonalWeaponsName, "commodity_code": tradesPersonalWeapons, "station": tradesShinrartaStation, "system": tradesShinrarta,
			"station_government": tradesShinrartaGovernment, "system_security": tradesShinrartaSecurity,
			"price_cr": 4000.0, "stolen": true, "sales": 1.0,
		},
		{
			"commodity": tradesBattleWeaponsName, "commodity_code": tradesBattleWeapons, "station": tradesLaveStation, "system": tradesLave,
			"station_government": tradesLaveGovernment, "system_security": tradesLaveSecurity,
			"price_cr": 9000.0, "black_market": true, "illegal": true, "sales": 1.0,
		},
	}
}

// pick returns the rows of rows at the places given, in that order.
func pick[T any](rows []T, places ...int) []T {
	out := make([]T, len(places))
	for i, p := range places {
		out[i] = rows[p]
	}
	return out
}

// tradeFigures returns the nine figures of tradeFigureFields, in its order.
func tradeFigures(figures ...float64) map[string]any {
	out := map[string]any{}
	for i, f := range figures {
		out[tradeFigureFields[i]] = f
	}
	return out
}

// tradeTotals returns the totals of an answer of trade_log: how many trades,
// and the nine figures of tradeFigureFields, in its order.
func tradeTotals(trades float64, figures ...float64) map[string]any {
	out := tradeFigures(figures...)
	out["trades"] = trades
	return out
}

// commodityTotal returns a row of commodity_totals: the commodity's name and
// code, and the nine figures of tradeFigureFields, in its order.
func commodityTotal(name, code string, figures ...float64) map[string]any {
	out := tradeFigures(figures...)
	out["commodity"], out["commodity_code"] = name, code
	return out
}

// The stored journal folder of CM1 and CM2, the parts of an answer of
// current_market that can be not known, and the values the folder holds that
// their checks assert. The station is a well-known public one, the
// commodities and categories are the game's own, and every id and figure is
// made up and shows no rule of the game. Its builder, in this package's
// tests, writes the same values.
const (
	marketFileFolder = "market_file"
	// marketPart is the part not_known lists when the market is not known,
	// and playerAtThisStationPart the part it lists when whether the player
	// is at the market's station is not.
	marketPart              = "market"
	playerAtThisStationPart = "player_at_this_station"
	// The station Market.json is of, the one the player is docked at.
	marketFileStation     = "Abraham Lincoln"
	marketFileStationType = "Orbis"
	marketFileSystem      = "Sol"
)

// marketFileTradedCodes are the codes of the commodities the station of
// market_file trades, in the file's order; marketFileNotTradedCodes those of
// the items it lists and does not trade: a stock and a demand of 0, with
// prices above 0, a commodity marked illegal elsewhere and a rare good among
// them.
var (
	marketFileTradedCodes    = []any{"gold", "silver", "tobacco", "tritium", "water"}
	marketFileNotTradedCodes = []any{"bauxite", "basicnarcotics", "lavianbrandy"}
)

// marketFigureFields are the seven figures of a row of current_market, each
// a whole number; marketRowFields every field of a row.
var (
	marketFigureFields = []string{
		"buy_price_cr", "sell_price_cr", "mean_price_cr", "stock", "demand", "stock_bracket", "demand_bracket",
	}
	marketRowFields = append([]string{"name", "code", "category"}, append(marketFigureFields,
		"producer", "consumer", "rare", "illegal_elsewhere")...)
)

// marketFileRows returns the five commodities current_market shows of the
// folder market_file, in the file's order, each with every field of
// marketRowFields: the gold and the silver in stock, and the tobacco, the
// tritium and the water the station wants.
func marketFileRows() []map[string]any {
	r := func(name, code, category string, figures [7]float64, flags [4]bool) map[string]any {
		row := map[string]any{"name": name, "code": code, "category": category}
		for i, f := range marketFigureFields {
			row[f] = figures[i]
		}
		for i, f := range []string{"producer", "consumer", "rare", "illegal_elsewhere"} {
			row[f] = flags[i]
		}
		return row
	}
	return []map[string]any{
		r("Gold", "gold", "Metals", [7]float64{9500, 9100, 9400, 1200, 1, 2, 0}, [4]bool{true, false, false, false}),
		r("Silver", "silver", "Metals", [7]float64{4800, 4600, 4700, 300, 1, 1, 0}, [4]bool{true, false, false, false}),
		r("Tobacco", "tobacco", "Legal Drugs", [7]float64{0, 5300, 5000, 0, 2400, 0, 3}, [4]bool{false, true, false, true}),
		r("Tritium", "tritium", "Chemicals", [7]float64{0, 51000, 49000, 0, 800, 0, 2}, [4]bool{false, true, false, false}),
		r("Water", "water", "Chemicals", [7]float64{0, 300, 260, 0, 15000, 0, 3}, [4]bool{false, true, false, false}),
	}
}

// The stored journal folder of EX1 to EX5, the list of an answer of
// exobiology_log, the part not_known lists when the log is not known, and
// the values the folder holds that their checks assert. The systems and
// bodies are well-known public ones, the genera and species the game's own
// but one made-up species and its genus, and every id, time, sale value and
// bonus is made up. Its builder, in this package's tests, writes the same
// values.
const (
	exobiologyFolder = "exobiology"
	bodyRecordRows   = "body_records"
	bodyRecordsPart  = "body_records"
	// The two systems of the folder, and its bodies: Europa, Ganymede,
	// Callisto, Mars and Titan in Sol, A 1 and B 2 in Alpha Centauri.
	exoSol      = "Sol"
	exoCentauri = "Alpha Centauri"
	exoEuropa   = "Europa"
	exoGanymede = "Ganymede"
	exoCallisto = "Callisto"
	exoMars     = "Mars"
	exoTitan    = "Titan"
	exoA1       = "Alpha Centauri A 1"
	exoB2       = "Alpha Centauri B 2"
	// The genera, by the English names of the genus table of gamedata, and
	// the made-up genus, which the table lacks, by its line's own text.
	exoBacterium  = "Bacterium"
	exoFungoida   = "Fungoida"
	exoOsseus     = "Osseus"
	exoStratum    = "Stratum"
	exoTussock    = "Tussock"
	exoConcha     = "Concha"
	exoFonticulua = "Fonticulua"
	exoExampla    = "Exampla"
	// The species, by the English names their lines give, and the made-up
	// species, which the species table lacks.
	exoAurasus    = "Bacterium Aurasus"
	exoSetisis    = "Fungoida Setisis"
	exoFractus    = "Osseus Fractus"
	exoPennata    = "Tussock Pennata"
	exoBiconcavis = "Concha Biconcavis"
	exoTectonicas = "Stratum Tectonicas"
	exoPrima      = "Exampla Prima"
	// The base values of the species table of gamedata, which copies
	// EDDI's, in credits. This package imports no project package, so they
	// are written out here. Concha Biconcavis' is one the sources dispute.
	exoAurasusValue    = 1000000
	exoSetisisValue    = 1670100
	exoFractusValue    = 4027800
	exoPennataValue    = 5853800
	exoBiconcavisValue = 19010800
	exoTectonicasValue = 19010800
	// The bonus the sale line records for Bacterium Aurasus, 4 times its
	// value; the one it records for Tussock Pennata is 0.
	exoAurasusBonus = 4000000
	// exoDeathBeforeAsOf is how long before the folder's last line, its
	// third sample of Stratum Tectonicas, the death was that took out the
	// analysis on Europa.
	exoDeathBeforeAsOf = 48*time.Hour + 33*time.Minute
)

// exobiologyCountsFromReasons are the reasons an answer of exobiology_log
// can give for the time it counts from: those of fines_and_bounties, whose
// ledger counts from the same journal files.
var exobiologyCountsFromReasons = crimeCountsFromReasons

// exobiologyProgress are the five words of a species' progress in an answer
// of exobiology_log.
var exobiologyProgress = []any{"logged", "sampled_once", "sampled_twice", "analysed", "dropped"}

// exobiologySpeciesFields are the fields of a species of exobiology_log that
// the checks of EX1 to EX5 assert exactly. value_unsure is asserted as a text
// given or none, its words being the species table's, and sold_at as a time
// given exactly when the species is sold.
var exobiologySpeciesFields = []string{"genus", "species", "progress", "base_value_cr", "sold", "sale_value_cr", "sale_bonus_cr"}

// exobiologyUnmatched is the unmatched_sales of every answer of the folder
// exobiology: the sale item of Tussock Pennata, whose analysis the death
// cleared, at its value and a bonus of 0.
var exobiologyUnmatched = map[string]any{"items": 1.0, "value_cr": float64(exoPennataValue), "bonus_cr": 0.0}

// removedByDeathsIs returns a Check that requires removed_by_deaths of an
// answer of exobiology_log to be exactly species species, of value credits in
// all, and the time of a death before before as_of: no other property, so that
// no value of them is not known or in doubt.
func removedByDeathsIs(species, value float64, before time.Duration) func(map[string]any) error {
	const field = "removed_by_deaths"
	return func(result map[string]any) error {
		removed, ok := result[field].(map[string]any)
		if !ok {
			return fmt.Errorf("the result's %s is %v, want an object", field, result[field])
		}
		want := map[string]any{"species": species, "base_value_cr": value, "last_death_at": removed["last_death_at"]}
		if err := fieldsAreExactly(want)(removed); err != nil {
			return fmt.Errorf("the result's %s: %w", field, err)
		}
		if err := isBeforeAsOf(result, removed["last_death_at"], before); err != nil {
			return fmt.Errorf("the last_death_at of the result's %s %w", field, err)
		}
		return nil
	}
}

// exoBody is a record of exobiology_log as a check of EX1 to EX5 asserts
// it: the body's system and name, and no body_id; whether it was mapped; its
// genera and the genera not analysed, in any order, the latter nil when the
// record has none; and its species, in any order, each with the fields of
// exobiologySpeciesFields it has, and value_unsure true when the species'
// value is in doubt. No record has a count left out.
type exoBody struct {
	system, body string
	mapped       bool
	genera       []string
	notAnalysed  []string
	species      []map[string]any
}

// exobiologyBodies returns the six records of the folder exobiology as
// exobiology_log shows them with no filter, newest first: B 2, not mapped,
// with Stratum Tectonicas after three samples; A 1, with Concha Biconcavis,
// whose value is in doubt, and the made-up Exampla Prima, which has no
// value, analysed and not sold; Titan, with Bacterium Aurasus analysed and
// not sold, the sale having matched the older analysis on Mars; Mars, with
// that Bacterium Aurasus sold, Fungoida Setisis dropped by the Log of
// another species, and Osseus Fractus analysed and not sold; and Callisto
// and Europa, mapped with no species, Europa's analysis cleared by the
// death.
func exobiologyBodies() []exoBody {
	species := func(genus, name, progress string, value float64, more map[string]any) map[string]any {
		s := map[string]any{"genus": genus, "species": name, "progress": progress}
		if value > 0 {
			s["base_value_cr"] = value
		}
		maps.Copy(s, more)
		return s
	}
	notSold := map[string]any{"sold": false}
	return []exoBody{
		{exoCentauri, exoB2, false, []string{}, nil, []map[string]any{
			species(exoStratum, exoTectonicas, "sampled_twice", exoTectonicasValue, nil),
		}},
		{exoCentauri, exoA1, true, []string{exoConcha, exoStratum, exoExampla}, []string{exoStratum}, []map[string]any{
			species(exoConcha, exoBiconcavis, "analysed", exoBiconcavisValue, map[string]any{"sold": false, "value_unsure": true}),
			species(exoExampla, exoPrima, "analysed", 0, notSold),
		}},
		{exoSol, exoTitan, true, []string{exoBacterium}, []string{}, []map[string]any{
			species(exoBacterium, exoAurasus, "analysed", exoAurasusValue, notSold),
		}},
		{exoSol, exoMars, true, []string{exoBacterium, exoFungoida, exoOsseus, exoStratum}, []string{exoFungoida, exoStratum}, []map[string]any{
			species(exoBacterium, exoAurasus, "analysed", exoAurasusValue, map[string]any{
				"sold": true, "sale_value_cr": float64(exoAurasusValue), "sale_bonus_cr": float64(exoAurasusBonus),
			}),
			species(exoFungoida, exoSetisis, "dropped", exoSetisisValue, nil),
			species(exoOsseus, exoFractus, "analysed", exoFractusValue, notSold),
		}},
		{exoSol, exoCallisto, true, []string{exoBacterium, exoFonticulua}, []string{exoBacterium, exoFonticulua}, nil},
		{exoSol, exoEuropa, true, []string{exoTussock}, []string{exoTussock}, nil},
	}
}

// exobiologyGanymede is the record of Ganymede, which only a question that
// names it shows: mapped with no genera, so none not analysed, and no
// species.
func exobiologyGanymede() exoBody {
	return exoBody{exoSol, exoGanymede, true, []string{}, []string{}, nil}
}

// unsoldOnly returns the records with only their analysed species not sold:
// what unsold_only keeps of each body it shows.
func unsoldOnly(bodies []exoBody) []exoBody {
	out := make([]exoBody, len(bodies))
	for i, b := range bodies {
		kept := b
		kept.species = nil
		for _, s := range b.species {
			if s["progress"] == "analysed" && s["sold"] == false {
				kept.species = append(kept.species, s)
			}
		}
		out[i] = kept
	}
	return out
}

// exobiologyUnsold returns the unsold figures of an answer of
// exobiology_log: how many analysed species are not sold, their base values
// added up, and how many have no value and how many a value in doubt.
func exobiologyUnsold(species, value, notKnown, unsure float64) map[string]any {
	return map[string]any{"species": species, "base_value_cr": value, "values_not_known": notKnown, "values_unsure": unsure}
}

// exobiologyRecordsAre returns a Check that requires the result's
// body_records to be exactly the records of want, in order, each as
// exoBodyIs asserts it.
func exobiologyRecordsAre(want ...exoBody) func(map[string]any) error {
	return func(result map[string]any) error {
		rows, err := rowsUnder(result, bodyRecordRows)
		if err != nil {
			return err
		}
		if len(rows) != len(want) {
			return fmt.Errorf("the result's %s has %d records, want %d: %v", bodyRecordRows, len(rows), len(want), rows)
		}
		for i, row := range rows {
			if err := exoBodyIs(row, want[i]); err != nil {
				return fmt.Errorf("record %d of the result's %s (%v): %w", i, bodyRecordRows, row["body"], err)
			}
		}
		return nil
	}
}

// exoBodyIs reports what keeps a record of exobiology_log from being the
// one want gives, or nil.
func exoBodyIs(row map[string]any, want exoBody) error {
	for _, f := range []struct {
		field string
		want  any
	}{{"system", want.system}, {"body", want.body}, {"mapped", want.mapped}} {
		if got := row[f.field]; got != f.want {
			return fmt.Errorf("%s is %v, want %v", f.field, got, f.want)
		}
	}
	for _, f := range []string{"body_id", "genera_left_out", "genera_not_analysed_left_out", "species_left_out"} {
		if got, given := row[f]; given {
			return fmt.Errorf("has %s %v, want none", f, got)
		}
	}
	if err := namesAre(row, "genera", want.genera); err != nil {
		return err
	}
	if want.notAnalysed == nil {
		if got, given := row["genera_not_analysed"]; given {
			return fmt.Errorf("has genera_not_analysed %v, want none", got)
		}
	} else if err := namesAre(row, "genera_not_analysed", want.notAnalysed); err != nil {
		return err
	}
	species, err := rowsUnder(row, "species")
	if err != nil {
		return err
	}
	if len(species) != len(want.species) {
		return fmt.Errorf("has %d species, want %d: %v", len(species), len(want.species), species)
	}
	for _, w := range want.species {
		if err := speciesIs(species, w); err != nil {
			return err
		}
	}
	return nil
}

// speciesIs reports what keeps the species of a record from holding exactly
// one species named as want names it, with, of exobiologySpeciesFields,
// exactly the fields want gives, a value_unsure text exactly when want's
// value_unsure is true, and a sold_at text exactly when want's sold is
// true; nil when it holds one.
func speciesIs(species []map[string]any, want map[string]any) error {
	var got map[string]any
	for _, s := range species {
		if s["species"] != want["species"] {
			continue
		}
		if got != nil {
			return fmt.Errorf("species %v is shown twice", want["species"])
		}
		got = s
	}
	if got == nil {
		return fmt.Errorf("has no species %v", want["species"])
	}
	for _, f := range exobiologySpeciesFields {
		w, wanted := want[f]
		g, given := got[f]
		switch {
		case wanted && !given:
			return fmt.Errorf("species %v has no %s, want %v", want["species"], f, w)
		case !wanted && given:
			return fmt.Errorf("species %v has %s %v, want none", want["species"], f, g)
		case wanted && !reflect.DeepEqual(g, w):
			return fmt.Errorf("species %v has %s %v, want %v", want["species"], f, g, w)
		}
	}
	for _, f := range []struct {
		field, given string
		want         any
	}{{"value_unsure", "value_unsure", true}, {"sold_at", "sold", true}} {
		v, has := got[f.field]
		switch wantText := want[f.given] == f.want; {
		case wantText && !nonEmptyText(v):
			return fmt.Errorf("species %v has %s %v, want a text", want["species"], f.field, v)
		case !wantText && has:
			return fmt.Errorf("species %v has %s %v, want none", want["species"], f.field, v)
		}
	}
	return nil
}

// namesAre reports what keeps the record's list field from holding exactly
// the names of want, in any order, or nil.
func namesAre(row map[string]any, field string, want []string) error {
	raw, ok := row[field].([]any)
	if !ok {
		return fmt.Errorf("%s is %T, want a list", field, row[field])
	}
	got := make([]string, len(raw))
	for i, v := range raw {
		s, ok := v.(string)
		if !ok {
			return fmt.Errorf("an entry of %s is %T, want a text", field, v)
		}
		got[i] = s
	}
	if !sameNames(got, want) {
		return fmt.Errorf("%s is %v, want %v in any order", field, got, want)
	}
	return nil
}

// sameNames says whether two lists hold the same names, each as many times,
// in any order.
func sameNames(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

// The stored journal folder of ST1 to ST3 and FR1 to FR4, the lists of the
// answers of career_statistics and faction_reputation, the parts not_known
// lists when either is not known, and the values the folder holds that their
// checks assert. The systems are well-known public ones, Mother Gaia is a
// faction of the game's own story, and every other faction, one section of
// the statistics, and every time, figure and reputation is made up. Its
// builder, in this package's tests, writes the same values.
const (
	careerFolder       = "career"
	statisticsRows     = "statistics"
	statisticsPart     = "statistics"
	factionRecordRows  = "faction_records"
	factionRecordsPart = "faction_records"

	// The sections of the newer login's statistics, in order of name: four
	// the builder writes, one of them of a made-up name, and the object with
	// no number in it that ends every line journaltest builds.
	careerBankAccount   = "Bank_Account"
	careerCombat        = "Combat"
	careerMadeUpSection = "Example_Section"
	careerExploration   = "Exploration"
	careerNoFigures     = "Unread_Nested"
	// Their figures: a whole number of nine digits and decimals among them.
	careerWealth          = 987654321
	careerMercCoins       = 60
	careerBountiesClaimed = 12
	careerBountyProfit    = 250000.5
	careerMadeUpFigure    = 7
	careerSystemsVisited  = 345
	careerDistance        = 2345.678912

	// The two systems of the folder: the player jumps to Sol in the older
	// file and logs in in Alpha Centauri in the newer.
	careerSol      = "Sol"
	careerCentauri = "Alpha Centauri"
	// careerOlderTradersFigure is the figure the older file gives the
	// faction both files give one for, and no answer shows.
	careerOlderTradersFigure = 45.0
)

// The times of the folder career: the jump that gives the figures of Sol, in
// the older file; and in the newer the login's statistics, its place line and
// the folder's newest line, which as_of gives. A check compares the time
// between two of them, since a test may ask the folder moved in time.
var (
	careerJumpedAt     = time.Date(2026, 12, 9, 19, 20, 0, 0, time.UTC)
	careerLoggedInAt   = time.Date(2026, 12, 11, 18, 0, 0, 0, time.UTC)
	careerStatisticsAt = careerLoggedInAt.Add(7 * time.Second)
	careerPlacedAt     = careerLoggedInAt.Add(10 * time.Second)
	careerLastLineAt   = careerLoggedInAt.Add(15 * time.Second)
)

// factionCountsFromReasons are the reasons an answer of faction_reputation
// can give for the time it counts from.
var factionCountsFromReasons = []any{"oldest_journal", "look_back_limit"}

// careerSections returns the rows of career_statistics for the newer login's
// line of the folder career, in order of name.
func careerSections() []map[string]any {
	return []map[string]any{
		{"section": careerBankAccount, "figures": map[string]any{"Current_Wealth": float64(careerWealth), "MercCoins_Current": float64(careerMercCoins)}},
		{"section": careerCombat, "figures": map[string]any{"Bounties_Claimed": float64(careerBountiesClaimed), "Bounty_Hunting_Profit": careerBountyProfit}},
		{"section": careerMadeUpSection, "figures": map[string]any{"Example_Figure": float64(careerMadeUpFigure)}},
		{"section": careerExploration, "figures": map[string]any{"Systems_Visited": float64(careerSystemsVisited), "Greatest_Distance_From_Start": careerDistance}},
		{"section": careerNoFigures, "figures": map[string]any{}, "not_shown": 2.0},
	}
}

// careerSectionsAre returns a Check that requires the statistics to be
// exactly the rows of want, in order, each with every figure and its count of
// values not shown.
func careerSectionsAre(want ...map[string]any) func(map[string]any) error {
	return rowsExactly(statisticsRows, []string{"section", "figures", "not_shown"}, want...)
}

// careerFaction is one faction of the folder career: its name, its last
// figure, and the system of the line that gave it.
type careerFaction struct {
	name       string
	reputation float64
	system     string
}

// The factions of the folder career, each with its last figure: the first
// five not at 0 and the other two at 0.
var (
	careerGaia        = careerFaction{motherGaia, 62.5, careerSol}
	careerLeague      = careerFaction{"Example Centauri League", 35, careerCentauri}
	careerMiners      = careerFaction{"Example Miners Union", 35, careerSol}
	careerTraders     = careerFaction{"Example Traders Guild", 20.25, careerCentauri}
	careerCorsairs    = careerFaction{"Example Corsairs", -12.5, careerSol}
	careerRangers     = careerFaction{"Example Rangers", 0, careerSol}
	careerDockWorkers = careerFaction{"Example Dock Workers", 0, careerCentauri}
)

// careerFactions returns the factions of the folder career not at 0, highest
// first and then by name.
func careerFactions() []careerFaction {
	return []careerFaction{careerGaia, careerLeague, careerMiners, careerTraders, careerCorsairs}
}

// careerRecordsAre returns a Check that requires the factions of an answer of
// faction_reputation to be exactly want, in order, each with its figure and
// its system.
func careerRecordsAre(want ...careerFaction) func(map[string]any) error {
	rows := make([]map[string]any, len(want))
	for i, f := range want {
		rows[i] = map[string]any{"faction": f.name, "reputation": f.reputation, "system": f.system}
	}
	return rowsExactly(factionRecordRows, []string{"faction", "reputation", "system"}, rows...)
}

// The stored journal folder of UV1, its two lists of rows, and the factions
// it awards vouchers of, well-known public ones.
const (
	vouchersFolder      = "vouchers"
	bountyRows          = "bounties"
	bondRows            = "combat_bonds"
	voucherGaia         = "Mother Gaia"
	voucherWorkers      = "Sol Workers' Party"
	voucherConstitution = "Sol Constitution Party"
)

// The stored journal folder of SS1, SM1 and SM2, and the made-up values and
// the well-known public places it holds that their checks assert. Its builder,
// in this package's tests, writes the same values.
const (
	fleetFolder        = "fleet"
	fleetFlyingName    = "Made Up Two"
	fleetType6         = "Type-6 Transporter"
	fleetCobra         = "Cobra Mk III"
	fleetHomeSystem    = "Sol"
	fleetHomeStation   = "Abraham Lincoln"
	fleetRemoteSystem  = "Alpha Centauri"
	fleetRemoteStation = "Hutton Orbital"
	fleetTransferPrice = 12345
	// fleetDriveBlueprint is the blueprint of the engineered drive the
	// list names.
	fleetDriveBlueprint = "FSD_LongRange"
	// fleetDrive and fleetScoop are the names an answer gives the stored
	// drives and the stored fuel scoop.
	fleetDrive = "Frame Shift Drive"
	fleetScoop = "Fuel Scoop"
)

// The stored journal folder of SL7, EP4 and SS2, and the made-up values and
// the well-known public places it holds that their checks assert. The first
// ship is in storage, with a loadout only the older file holds; the second
// is flown; the third is in storage at another station, with no loadout
// line. No ship has the id 0. Its builder, in this package's tests, writes
// the same values.
const (
	hangarFolder = "hangar"
	// The first ship, stored by the swap into the second.
	hangarStoredID    = 21
	hangarStoredCode  = "asp"
	hangarStoredType  = "Asp Explorer"
	hangarStoredName  = "Example Stowaway"
	hangarStoredIdent = "EX-21"
	hangarStoredRebuy = 1765000
	// The second ship, flown.
	hangarFlownID    = 22
	hangarFlownCode  = "python"
	hangarFlownType  = "Python"
	hangarFlownName  = "Example Flagship"
	hangarFlownIdent = "EX-22"
	hangarFlownRebuy = 2860000
	// The third ship, at another station.
	hangarRemoteID       = 23
	hangarRemoteCode     = "type6"
	hangarRemoteType     = "Type-6 Transporter"
	hangarTransferPrice  = 23456
	hangarDriveBlueprint = "FSD_LongRange"
	// hangarDriveProgress is the progress, in percent, of the first ship's
	// drive through grade 4: one roll of the four it takes at rank 5.
	hangarDriveProgress = 25.0
	// hangarPlantCapacity is the stock power plant table's figure for the
	// first ship's plant, int_powerplant_size5_class2.
	hangarPlantCapacity = 15.3
)

// countsFromReasons are the reasons an answer of unclaimed_vouchers can give
// for the time its estimate counts from.
var countsFromReasons = []any{"last_death", "oldest_journal", "look_back_limit"}

// rankLadders are the ladders of an answer of commander_ranks, in its
// order.
var rankLadders = []any{"combat", "trade", "exploration", "mercenary", "exobiologist", "cqc", "federation", "empire"}

// tradeLeftOut are the symbols of the folder's two materials no option may
// pay with: the grade 1 of the target's group, too few to pay for one unit,
// and a raw material.
var tradeLeftOut = []any{"disruptedwakeechoes", "iron"}

// The stored journal folder of SY1 to SY3. Its builder, in this package's
// tests, writes a login with a list of materials and one synthesis that
// spends 1 Carbon, 1 Vanadium and 1 Germanium.
const synthesisFolder = "synthesis"

// The names of the kinds of synthesis the checks of SY1 to SY3 assert, as
// the bundled synthesis table of gamedata gives them, which copies
// EDEngineer's. This package imports no project package, so they are
// written out here.
const (
	synthesisFSD      = "FSD Injection"
	synthesisGauss    = "Guardian Gauss Cannon Munitions"
	synthesisVelocity = "High Velocity Munitions"
	synthesisLife     = "Life Support"
	synthesisLimpets  = "Limpets"
	synthesisSRV      = "SRV Repair"
)

// synthesisGrades are the grades of a synthesis recipe, lowest first, as an
// answer of synthesis names them.
var synthesisGrades = []any{"basic", "standard", "premium"}

// synthesisRecipeFields are the fields of a recipe of an answer of synthesis
// that the checks of SY1 to SY3 assert.
var synthesisRecipeFields = []string{"kind", "grade", "effect", "times_possible"}

// recorded holds one replay set per scenario that has its own,
// testdata/<id>/,
// each with its own manifest at its root, and the stored journal folders,
// testdata/journals/<name>/.
//
//go:embed testdata
var recorded embed.FS

// journalsDir is the folder of the stored journal folders, in recorded.
const journalsDir = "testdata/journals"

// askedAtFile is the file, inside a stored journal folder, that holds the
// time the folder's questions are asked at, in RFC 3339. It is not one of the
// game's files, so Journals leaves it out of the files it hands a test.
const askedAtFile = "asked-at.txt"

// JournalFolder is a stored journal folder, as a test needs it.
type JournalFolder struct {
	// Files are the game's files of the folder, each line ending in LF as
	// the repository stores it, for journaltest.WriteStored or
	// WriteStoredMoved, which add the CR LF.
	Files fs.FS
	// AskedAt is the time the folder's questions are asked at: the clock of
	// a test that writes the folder as stored. A test on the real clock
	// moves the folder by the time since it.
	AskedAt time.Time
}

// Journals returns the stored journal folder name: its game files and the
// time its questions are asked at. No file is shared between two folders.
func Journals(name string) (JournalFolder, error) {
	if name == "" || strings.ContainsAny(name, `/\.`) {
		return JournalFolder{}, fmt.Errorf("scenarios: %q is not the name of a stored journal folder", name)
	}
	sub, err := fs.Sub(recorded, journalsDir+"/"+name)
	if err != nil {
		return JournalFolder{}, err
	}
	data, err := fs.ReadFile(sub, askedAtFile)
	if err != nil {
		return JournalFolder{}, fmt.Errorf("scenarios: no stored journal folder %q: %w", name, err)
	}
	at, err := time.Parse(time.RFC3339, strings.TrimSpace(string(data)))
	if err != nil {
		return JournalFolder{}, fmt.Errorf("scenarios: the time of the stored journal folder %q: %w", name, err)
	}
	return JournalFolder{Files: gameFiles{sub}, AskedAt: at}, nil
}

// gameFiles is a stored journal folder without its asked-at file: only the
// game's own files.
type gameFiles struct{ fsys fs.FS }

// Open opens a file of the folder; the asked-at file is not there.
func (g gameFiles) Open(name string) (fs.File, error) {
	if name == askedAtFile {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return g.fsys.Open(name)
}

// ReadDir lists a folder of the folder, without the asked-at file.
func (g gameFiles) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := fs.ReadDir(g.fsys, name)
	if err != nil {
		return nil, err
	}
	out := entries[:0:0]
	for _, e := range entries {
		if name == "." && e.Name() == askedAtFile {
			continue
		}
		out = append(out, e)
	}
	return out, nil
}

// Set returns the recorded Spansh answers kept under the scenario id, as a
// replay set for spanshtest: the manifest at its root, the golden request
// bodies and the recorded responses. A scenario's set is the one under its
// SetID.
func Set(id string) (fs.FS, error) {
	sub, err := fs.Sub(recorded, "testdata/"+id)
	if err != nil {
		return nil, err
	}
	if _, err := fs.Stat(sub, "replay.json"); err != nil {
		return nil, fmt.Errorf("scenarios: no recorded set for %q: %w", id, err)
	}
	return sub, nil
}
