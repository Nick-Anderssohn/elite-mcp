package statetools_test

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// storedShips is the tool's name, as a client calls it.
const storedShips = "stored_ships"

// The made-up times and markets of a view of stored ships or modules. The
// systems and stations are well-known public ones.
var (
	storedListAt  = fixedNow.Add(-26 * time.Hour)
	rebuyAt       = fixedNow.Add(-30 * time.Hour)
	arrivesAt     = fixedNow.Add(10 * time.Minute)
	solMarket     = commander.MarketID(3000000001)
	huttonMarket  = commander.MarketID(3000000002)
	unnamedMarket = commander.MarketID(3000000099)
)

// station returns a station of a system; name "" leaves its name not
// given, as for a market id no journal line has named.
func station(system, name string, market commander.MarketID) commander.Station {
	s := commander.Station{System: commander.Some(system), MarketID: commander.Some(market)}
	if name != "" {
		s.Name = commander.Some(name)
	}
	return s
}

// storedAt is the place of a thing stored at a station.
func storedAt(s commander.Station) commander.StoredPlace {
	return commander.StoredPlace{Station: s}
}

// The places the views use.
var (
	atSol    = storedAt(station("Sol", "Abraham Lincoln", solMarket))
	atHutton = storedAt(station("Alpha Centauri", "Hutton Orbital", huttonMarket))
	unnamed  = storedAt(station("Barnard's Star", "", unnamedMarket))
	moving   = commander.StoredPlace{InTransit: true, ArrivesAt: commander.Some(arrivesAt), Station: station("Sol", "Abraham Lincoln", solMarket)}
)

// flyingShip is the ship the views' player flies.
func flyingShip() commander.ShipIdentity {
	return commander.ShipIdentity{
		Known: commander.KnownYes, TypeCode: "asp", TypeName: "Asp Explorer",
		ID: commander.Some(commander.ShipID(3)), Name: commander.Some("Made Up Two"), Ident: commander.Some("EX-02"),
	}
}

// storedShipsView is a view of the stored ships given, the list written at
// Abraham Lincoln, two lines applied since.
func storedShipsView(ships ...commander.StoredShip) commander.StoredShipsView {
	return commander.StoredShipsView{
		Meta:   commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 30, FilesWalked: 2}},
		Flying: flyingShip(),
		StoredShips: commander.StoredShips{
			Known: commander.KnownYes, ListedAt: storedListAt, QuotedTo: station("Sol", "Abraham Lincoln", solMarket),
			ChangesSinceList: 2, Ships: ships,
		},
	}
}

// listedShip is a ship as the list gave it: with its value, the rebuy cost
// of its last loadout held, and at a remote place, with the list's transfer
// quote.
func listedShip(id uint64, code, name string, place commander.StoredPlace) commander.StoredShip {
	s := commander.StoredShip{
		TypeCode: code, TypeName: code + " name", ID: commander.ShipID(id), Place: place,
		Value: commander.Some(int64(1000000 + id)),
		Rebuy: commander.Some(int64(50000 + id)), RebuyAsOf: commander.Some(rebuyAt),
	}
	if name != "" {
		s.Name = commander.Some(name)
	}
	if place.Station.Name.Value != "Abraham Lincoln" && !place.InTransit {
		s.TransferCost, s.TransferTime = commander.Some(int64(12345)), commander.Some(int64(600))
	}
	return s
}

func TestStoredShipsBuildsOutput(t *testing.T) {
	t.Run("here_and_remote", func(t *testing.T) {
		v := storedShipsView(
			listedShip(4, "type6", "", atHutton),
			listedShip(5, "cobramkiii", "Made Up", atSol),
		)
		_, got := answerTo(t, &fakeTracker{ships: v}, storedShips, map[string]any{})
		rows := rowsOf(t, got, "ships")
		if len(rows) != 2 {
			t.Fatalf("ships = %v, want two rows", rows)
		}
		if !reflect.DeepEqual(fieldsOf(rows, "id"), []any{4.0, 5.0}) {
			t.Errorf("the ships are %v, want commander's order, 4 then 5", fieldsOf(rows, "id"))
		}
		remote := rows[0]
		want := map[string]any{
			"type": "type6 name", "type_code": "type6", "id": 4.0, "system": "Alpha Centauri", "station": "Hutton Orbital",
			"in_transit": false, "transfer_cost_cr": 12345.0, "transfer_time_s": 600.0, "value_cr": 1000004.0,
			"rebuy_cost_cr": 50004.0, "rebuy_as_of": timestamp(rebuyAt),
		}
		if !reflect.DeepEqual(remote, want) {
			t.Errorf("the remote ship is %v, want %v", remote, want)
		}
		here := rows[1]
		if here["name"] != "Made Up" || here["station"] != "Abraham Lincoln" || here["transfer_cost_cr"] != nil {
			t.Errorf("the ship here is %v, want its name, its station and no transfer quote", here)
		}
		if got["list_as_of"] != timestamp(storedListAt) || got["changes_since_list"] != 2.0 || got["total"] != 2.0 || got["page"] != 0.0 {
			t.Errorf("list_as_of %v, changes_since_list %v, total %v, page %v", got["list_as_of"], got["changes_since_list"], got["total"], got["page"])
		}
		if q := got["transfers_quoted_to"]; !reflect.DeepEqual(q, map[string]any{"system": "Sol", "station": "Abraham Lincoln"}) {
			t.Errorf("transfers_quoted_to = %v, want the list's station", q)
		}
		if _, ok := got["next_page"]; ok {
			t.Errorf("next_page = %v on the only page", got["next_page"])
		}
		if w := warningsOf(t, got); len(w) != 0 {
			t.Errorf("warnings = %q, want none", w)
		}
		if n := notKnownParts(t, got); len(n) != 0 {
			t.Errorf("not_known = %v, want none", n)
		}
	})

	t.Run("in_transit", func(t *testing.T) {
		withArrival := listedShip(6, "python", "", moving)
		noArrival := listedShip(7, "eagle", "", commander.StoredPlace{InTransit: true})
		_, got := answerTo(t, &fakeTracker{ships: storedShipsView(withArrival, noArrival)}, storedShips, map[string]any{})
		rows := rowsOf(t, got, "ships")
		sent := rowWith(t, rows, "id", 6.0)
		if sent["in_transit"] != true || sent["arrives_at"] != timestamp(arrivesAt) || sent["system"] != "Sol" || sent["station"] != "Abraham Lincoln" {
			t.Errorf("the ship sent for is %v, want in transit to Abraham Lincoln, arriving at %s", sent, timestamp(arrivesAt))
		}
		lost := rowWith(t, rows, "id", 7.0)
		for _, absent := range []string{"arrives_at", "system", "station", "transfer_cost_cr", "transfer_time_s"} {
			if _, ok := lost[absent]; ok {
				t.Errorf("a ship in transit with no line that sent for it has %s: %v", absent, lost)
			}
		}
		if lost["in_transit"] != true {
			t.Errorf("in_transit = %v, want true", lost["in_transit"])
		}
	})

	t.Run("stored_since_the_list", func(t *testing.T) {
		since := commander.StoredShip{
			TypeCode: "cobramkiii", TypeName: "Cobra Mk III", ID: 1, Place: atSol,
			Name: commander.Some("Made Up"), Ident: commander.Some("TP-01"),
		}
		_, got := answerTo(t, &fakeTracker{ships: storedShipsView(since)}, storedShips, map[string]any{})
		row := rowsOf(t, got, "ships")[0]
		for _, absent := range []string{"transfer_cost_cr", "transfer_time_s", "value_cr"} {
			if _, ok := row[absent]; ok {
				t.Errorf("a ship stored since the list has %s: %v", absent, row)
			}
		}
		if row["name"] != "Made Up" || row["ident"] != "TP-01" || row["type"] != "Cobra Mk III" {
			t.Errorf("the ship is %v, want its name, ident and type", row)
		}
	})

	t.Run("station_not_named", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{ships: storedShipsView(listedShip(8, "anaconda", "", unnamed))}, storedShips, map[string]any{})
		row := rowsOf(t, got, "ships")[0]
		if row["system"] != "Barnard's Star" {
			t.Errorf("system = %v, want Barnard's Star", row["system"])
		}
		if _, ok := row["station"]; ok {
			t.Errorf("a station no line named has a station: %v", row)
		}
		if strings.Contains(fmt.Sprint(row), fmt.Sprint(uint64(unnamedMarket))) {
			t.Errorf("the row shows the market id: %v", row)
		}
		want := []string{"1 stored item is at a station no journal read names, so only its system is given."}
		if w := warningsOf(t, got); !reflect.DeepEqual(w, want) {
			t.Errorf("warnings = %q, want %q", w, want)
		}
	})

	t.Run("flying_ship", func(t *testing.T) {
		v := storedShipsView()
		_, got := answerTo(t, &fakeTracker{ships: v}, storedShips, map[string]any{})
		want := map[string]any{"type": "Asp Explorer", "type_code": "asp", "name": "Made Up Two", "ident": "EX-02", "id": 3.0}
		if !reflect.DeepEqual(got["flying"], want) {
			t.Errorf("flying = %v, want %v", got["flying"], want)
		}
		if rows := rowsOf(t, got, "ships"); len(rows) != 0 || got["total"] != 0.0 {
			t.Errorf("ships %v, total %v; want none", rows, got["total"])
		}

		// The ship's name not given is named under flying.
		v.Flying.Name = commander.Opt[string]{}
		_, got = answerTo(t, &fakeTracker{ships: v}, storedShips, map[string]any{})
		if e := notKnownEntry(t, got, "flying.name"); e["why"] == "" {
			t.Errorf("not_known = %v, want why flying.name is not known", e)
		}

		// The ship not known at all.
		v.Flying = commander.ShipIdentity{Known: commander.NotInJournals}
		_, got = answerTo(t, &fakeTracker{ships: v}, storedShips, map[string]any{})
		if _, ok := got["flying"]; ok {
			t.Errorf("flying = %v, want it left out", got["flying"])
		}
		if e := notKnownEntry(t, got, "flying"); e["how_to_get_it"] == "" {
			t.Errorf("not_known = %v, want how to get the ship flown", e)
		}
	})

	t.Run("list_not_known", func(t *testing.T) {
		for _, k := range []commander.Known{commander.NotInJournals, commander.BeyondLookBack} {
			v := storedShipsView()
			v.StoredShips = commander.StoredShips{Known: k}
			_, got := answerTo(t, &fakeTracker{ships: v}, storedShips, map[string]any{})
			if rows := rowsOf(t, got, "ships"); len(rows) != 0 {
				t.Errorf("%v: ships = %v, want an empty list", k, rows)
			}
			for _, absent := range []string{"list_as_of", "changes_since_list", "transfers_quoted_to", "total", "next_page"} {
				if _, ok := got[absent]; ok {
					t.Errorf("%v: %s is given", k, absent)
				}
			}
			e := notKnownEntry(t, got, "ships")
			if how, _ := e["how_to_get_it"].(string); !strings.Contains(how, "opens the shipyard") {
				t.Errorf("%v: how_to_get_it = %q, want what makes the game write the list", k, how)
			}
			if k == commander.BeyondLookBack && !strings.Contains(e["why"].(string), "180 days") {
				t.Errorf("why = %q, want the look-back", e["why"])
			}
			if got["flying"] == nil {
				t.Errorf("%v: flying is left out with the list", k)
			}
		}
	})

	t.Run("second_page", func(t *testing.T) {
		var ships []commander.StoredShip
		for i := range 5 {
			ships = append(ships, listedShip(uint64(10+i), "eagle", "", atHutton))
		}
		fake := &fakeTracker{ships: storedShipsView(ships...)}
		_, got := answerTo(t, fake, storedShips, map[string]any{"limit": 2, "page": 1})
		if ids := fieldsOf(rowsOf(t, got, "ships"), "id"); !reflect.DeepEqual(ids, []any{12.0, 13.0}) {
			t.Errorf("page 1 holds %v, want 12 and 13", ids)
		}
		if got["page"] != 1.0 || got["next_page"] != 2.0 || got["total"] != 5.0 {
			t.Errorf("page %v, next_page %v, total %v; want 1, 2 and 5", got["page"], got["next_page"], got["total"])
		}
		_, got = answerTo(t, fake, storedShips, map[string]any{"limit": 2, "page": 2})
		if ids := fieldsOf(rowsOf(t, got, "ships"), "id"); !reflect.DeepEqual(ids, []any{14.0}) {
			t.Errorf("the last page holds %v, want 14", ids)
		}
		if _, ok := got["next_page"]; ok {
			t.Errorf("the last page has next_page %v", got["next_page"])
		}
		_, got = answerTo(t, fake, storedShips, map[string]any{"limit": 2, "page": 9})
		if rows := rowsOf(t, got, "ships"); len(rows) != 0 || got["total"] != 5.0 {
			t.Errorf("a page past the last holds %v, total %v; want none, and 5", rows, got["total"])
		}
	})
}

// TestFleetDescriptionsSayWhereATransferIsQuotedTo checks that each fleet
// tool says that a transfer cost and time are for a transfer to the station
// where the game wrote the list, and not to where the player is now.
func TestFleetDescriptionsSayWhereATransferIsQuotedTo(t *testing.T) {
	cases := []struct {
		name string
		fake *fakeTracker
	}{
		{storedShips, &fakeTracker{ships: storedShipsView()}},
		{storedModules, &fakeTracker{modules: storedModulesView()}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cs, _ := connect(t, c.fake)
			d := strings.ToLower(listedTool(t, cs, c.name).Description)
			for _, want := range []string{
				"a transfer cost and time are what the game quoted for a transfer to the station in transfers_quoted_to",
				"where it wrote the list", "not to where the player is now",
			} {
				if !strings.Contains(d, want) {
					t.Errorf("description does not say %q", want)
				}
			}
		})
	}
}

// schemaOfStoredShips checks that stored_ships' page limits and default are
// commander's, and that the schema refuses what it limits.
func schemaOfStoredShips(t *testing.T) {
	fake := &fakeTracker{ships: storedShipsView()}
	cs, _ := connect(t, fake)
	props := viewOf(t, listedTool(t, cs, storedShips).InputSchema).Properties
	checkStoredPage(t, props)
	if len(props) != 2 {
		t.Errorf("the schema has %d properties, want limit and page", len(props))
	}
	refusedUnasked(t, cs, fake, storedShips, []map[string]any{{"limit": commander.MaxStoredRows + 1}, {"limit": 0}, {"page": -1}})

	// The default limit is commander's.
	var ships []commander.StoredShip
	for i := range commander.DefaultStoredRows + 1 {
		ships = append(ships, listedShip(uint64(10+i), "eagle", "", atHutton))
	}
	_, got := answerTo(t, &fakeTracker{ships: storedShipsView(ships...)}, storedShips, map[string]any{})
	if n := len(rowsOf(t, got, "ships")); n != commander.DefaultStoredRows || got["next_page"] != 1.0 {
		t.Errorf("a call with no limit gives %d ships and next_page %v, want %d and 1", n, got["next_page"], commander.DefaultStoredRows)
	}
}

// checkStoredPage checks the limit and page of a fleet tool's schema
// against commander's.
func checkStoredPage(t *testing.T, props map[string]schemaView) {
	t.Helper()
	limit := props["limit"]
	if limit.Minimum == nil || *limit.Minimum != 1 || limit.Maximum == nil || *limit.Maximum != commander.MaxStoredRows {
		t.Errorf("limit minimum, maximum = %v, %v; want 1, %d", limit.Minimum, limit.Maximum, commander.MaxStoredRows)
	}
	if limit.Default != float64(commander.DefaultStoredRows) {
		t.Errorf("limit default = %v, want %d", limit.Default, commander.DefaultStoredRows)
	}
	page := props["page"]
	if page.Minimum == nil || *page.Minimum != 0 || page.Default != 0.0 {
		t.Errorf("page minimum, default = %v, %v; want 0, 0", page.Minimum, page.Default)
	}
}

// refusedUnasked checks that each of calls is refused before the tracker is
// asked.
func refusedUnasked(t *testing.T, cs *mcp.ClientSession, fake *fakeTracker, tool string, calls []map[string]any) {
	t.Helper()
	for _, args := range calls {
		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: args})
		if err == nil && !res.IsError {
			t.Errorf("the call %v was accepted", args)
		}
	}
	if fake.calls != 0 {
		t.Errorf("the tracker was asked %d times, want none", fake.calls)
	}
}

// storedShipsDescriptionRules checks what stored_ships' description must
// say.
func storedShipsDescriptionRules(t *testing.T) {
	descriptionRules(t, &fakeTracker{ships: storedShipsView()}, storedShips,
		"Lists the ships the player has in storage in Elite Dangerous",
		"the system and station it is stored at", "in transit and when it arrives", "its value", // what it lists
		"in flying, the ship the player flies, which is never in the list",
		"journal files on this pc", "changes nothing", "calls no outside service", // what it reads
		"as old as the player's last visit to a shipyard", "swap, purchase, sale and transfer", // how old the list is
		"list_as_of", "changes_since_list",
		"transfers_quoted_to", "not to where the player is now", // where a transfer is quoted to
		"every journal file inside its look-back", "shown by its system alone, with a warning", // which files are read, and a station not named
		"total, page and next_page",
		"rebuy_cost_cr is a stored ship's rebuy cost", "the rebuy cost of the ship the player flies is in ship_loadout", // the rebuy cost
		"ship_loadout and engineering_plan take in ship_id", // where an id goes
		"as_of is the time of the newest journal line",
	)
}

// storedShipsNamesWhatLeavesThePC checks that stored_ships says the ships'
// names and idents leave the PC.
func storedShipsNamesWhatLeavesThePC(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{ships: storedShipsView()})
	d := strings.ToLower(listedTool(t, cs, storedShips).Description)
	for _, want := range []string{"the ships' names and idents", "leave the pc"} {
		if !strings.Contains(d, want) {
			t.Errorf("description does not say %q", want)
		}
	}
}

// largestStoredShips is the most ships one page lists, every name long and
// every field present, the flying ship too, with every warning kind.
func largestStoredShips(t *testing.T) {
	long := longText(60)
	var ships []commander.StoredShip
	for i := range commander.MaxStoredRows {
		ships = append(ships, commander.StoredShip{
			TypeCode: long, TypeName: long, ID: commander.ShipID(1<<63 + uint64(i)),
			Name: commander.Some(long), Ident: commander.Some(long),
			Place: commander.StoredPlace{Station: station(long, long, commander.MarketID(1<<63))},
			// A ship at a station has no arrival, and one in transit no
			// quote: each is given here all the same, as the largest row.
			TransferCost: commander.Some(int64(1<<63 - 1)), TransferTime: commander.Some(int64(1<<63 - 1)),
			Value: commander.Some(int64(1<<63 - 1)),
			Rebuy: commander.Some(int64(1<<63 - 1)), RebuyAsOf: commander.Some(rebuyAt),
		})
		ships[i].Place.InTransit, ships[i].Place.ArrivesAt = true, commander.Some(arrivesAt)
	}
	// One rebuy cost of 0 brings the note, and one row without a rebuy cost
	// the entry of not_known.
	last := len(ships) - 1
	ships[last].Rebuy = commander.Some(int64(0))
	ships[last-1].Rebuy, ships[last-1].RebuyAsOf = commander.Opt[int64]{}, commander.Opt[time.Time]{}
	v := storedShipsView(ships...)
	v.Flying = commander.ShipIdentity{
		Known: commander.KnownYes, TypeCode: long, TypeName: long,
		ID: commander.Some(commander.ShipID(1<<63 + 12345)), Name: commander.Some(long), Ident: commander.Some(long),
	}
	v.StoredShips.QuotedTo = station(long, long, 1)
	v.StoredShips.ChangesSinceList = 999999999
	v.LoginArriving = true
	v.Warnings = largestWarningsOfEveryKind()
	text, got := answerTo(t, &fakeTracker{ships: v}, storedShips, map[string]any{"limit": commander.MaxStoredRows})
	rows := rowsOf(t, got, "ships")
	if len(rows) != commander.MaxStoredRows {
		t.Fatalf("the answer lists %d ships, want %d", len(rows), commander.MaxStoredRows)
	}
	for _, field := range []string{"arrives_at", "transfer_cost_cr", "station", "value_cr", "rebuy_cost_cr", "rebuy_as_of"} {
		if _, ok := rows[0][field]; !ok {
			t.Fatalf("a row lacks %s, so the answer is not the largest: %v", field, rows[0])
		}
	}
	if got["rebuy_cost_note"] == nil || !slices.Contains(notKnownParts(t, got), "ships[].rebuy_cost_cr") {
		t.Fatalf("the answer lacks its rebuy_cost_note or the rebuy cost's entry of not_known")
	}
	fitsBudget(t, text)
}

// storedShipsFields are the property paths stored_ships may answer with.
var storedShipsFields = append([]string{
	"list_as_of", "changes_since_list", "transfers_quoted_to", "transfers_quoted_to.system", "transfers_quoted_to.station",
	"flying", "flying.type", "flying.type_code", "flying.name", "flying.ident", "flying.id",
	"ships", "ships[]", "ships[].type", "ships[].type_code", "ships[].name", "ships[].ident", "ships[].id",
	"ships[].system", "ships[].station", "ships[].in_transit", "ships[].arrives_at",
	"ships[].transfer_cost_cr", "ships[].transfer_time_s", "ships[].value_cr", "ships[].rebuy_cost_cr", "ships[].rebuy_as_of",
	"total", "page", "next_page", "rebuy_cost_note",
}, envelopeFields...)

// onlyListedStoredShips fills a view of stored ships with a marker in every
// text it can hold, and checks that the answer holds only stored_ships'
// fields, each marker only where its field goes, and no market id.
func onlyListedStoredShips(t *testing.T) {
	ship := commander.StoredShip{
		TypeCode: "M-typecode", TypeName: "M-typename", ID: 9101,
		Name: commander.Some("M-shipname"), Ident: commander.Some("M-shipident"),
		Place: commander.StoredPlace{
			InTransit: true, ArrivesAt: commander.Some(arrivesAt),
			Station: commander.Station{System: commander.Some("M-system"), Name: commander.Some("M-station"), MarketID: commander.Some(commander.MarketID(9102))},
		},
		TransferCost: commander.Some(int64(9103)), TransferTime: commander.Some(int64(9104)),
		Value: commander.Some(int64(9105)),
		Rebuy: commander.Some(int64(0)), RebuyAsOf: commander.Some(rebuyAt),
	}
	v := storedShipsView(ship, ship)
	v.Flying = commander.ShipIdentity{
		Known: commander.KnownYes, TypeCode: "M-flyingcode", TypeName: "M-flyingtype",
		ID: commander.Some(commander.ShipID(9106)), Name: commander.Some("M-flyingname"), Ident: commander.Some("M-flyingident"),
	}
	v.StoredShips.QuotedTo = commander.Station{System: commander.Some("M-quotedsystem"), Name: commander.Some("M-quotedstation"), MarketID: commander.Some(commander.MarketID(9107))}
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	requireEveryStringMarked(t, reflect.ValueOf(v.StoredShips), "StoredShips")
	requireEveryStringMarked(t, reflect.ValueOf(v.Flying), "Flying")

	text, got := answerTo(t, &fakeTracker{ships: v}, storedShips, map[string]any{"limit": 1})
	onlyListed(t, text, got, storedShipsFields, map[string]string{
		"M-typecode": "ships[].type_code", "M-typename": "ships[].type", "M-shipname": "ships[].name", "M-shipident": "ships[].ident",
		"M-system": "ships[].system", "M-station": "ships[].station",
		"M-flyingcode": "flying.type_code", "M-flyingtype": "flying.type", "M-flyingname": "flying.name", "M-flyingident": "flying.ident",
		"M-quotedsystem": "transfers_quoted_to.system", "M-quotedstation": "transfers_quoted_to.station",
	})
	for _, n := range []int{9102, 9107} {
		if strings.Contains(text, fmt.Sprint(n)) {
			t.Errorf("the answer holds %d, a market id, which no field shows", n)
		}
	}
	if got["next_page"] != 1.0 {
		t.Errorf("next_page = %v; the test no longer reaches it", got["next_page"])
	}
	if got["rebuy_cost_note"] == nil {
		t.Errorf("the answer has no rebuy_cost_note; the test no longer reaches it")
	}
}

// TestStoredShipsSayNothingOfHot checks that stored_ships shows no hot and
// that no text of it speaks of a ship being hot or wanted: the game's update
// 4.5.0.0 writes whether a ship is hot nowhere.
func TestStoredShipsSayNothingOfHot(t *testing.T) {
	hotOrWanted := regexp.MustCompile(`(?i)\b(hot|wanted)\b`)
	ship := listedShip(4, "type6", "", atHutton)
	text, got := answerTo(t, &fakeTracker{ships: storedShipsView(ship, listedShip(5, "asp", "Made Up", atSol))}, storedShips, map[string]any{})
	for _, row := range rowsOf(t, got, "ships") {
		if _, ok := row["hot"]; ok {
			t.Errorf("a stored ship shows hot: %v", row)
		}
	}
	if hotOrWanted.MatchString(text) {
		t.Errorf("the answer speaks of hot or wanted: %s", text)
	}

	cs, _ := connect(t, &fakeTracker{})
	tool := listedTool(t, cs, storedShips)
	for what, v := range map[string]any{"description": tool.Description, "input schema": tool.InputSchema, "output schema": tool.OutputSchema} {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("marshal %s: %v", what, err)
		}
		if m := hotOrWanted.FindString(string(b)); m != "" {
			t.Errorf("the %s of stored_ships speaks of %q: %s", what, m, b)
		}
	}
}
