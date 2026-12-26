package spansh

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// shipModuleCases are the ship and module searches of the golden set, each
// within 100 ly of Shinrarta Dezhra with a page of 3. The live tests run the
// same queries against the real Spansh.
var shipModuleCases = []stationCase{
	{"OneShip", "anaconda", shipsAndModules([]string{"Anaconda"})},
	{"TwoShips", "anaconda_and_python", shipsAndModules([]string{"Anaconda", "Python"})},
	{"OneModuleWithClassAndRating", "fsd_5a", shipsAndModules(nil, fsd5A())},
	{"TwoModules", "fuel_scoop_6a_and_life_support_5d", shipsAndModules(nil, fuelScoop6A(), lifeSupport5D())},
	// Both written as a caller might: Spansh spells the ship Python MkII.
	{"ShipAndModule", "python_mk_ii_and_fsd_5a", shipsAndModules([]string{"python mk ii"}, module(" frame shift drive ", 5, search.RatingA))},
}

// shipsAndModules is a search for stations within 100 ly of Shinrarta
// Dezhra that sell ships and modules, with a page of 3.
func shipsAndModules(ships []string, modules ...search.ModuleFilter) search.StationQuery {
	return search.StationQuery{
		ReferenceSystem: "Shinrarta Dezhra", MaxDistanceLY: 100, Limit: 3,
		Ships: ships, Modules: modules,
	}
}

// module is a module filter with a class and a rating.
func module(name string, class int, rating search.ModuleRating) search.ModuleFilter {
	return search.ModuleFilter{Name: name, Class: &class, Rating: rating}
}

func fsd5A() search.ModuleFilter         { return module("Frame Shift Drive", 5, search.RatingA) }
func fuelScoop6A() search.ModuleFilter   { return module("Fuel Scoop", 6, search.RatingA) }
func lifeSupport5D() search.ModuleFilter { return module("Life Support", 5, search.RatingD) }

// price returns a pointer to p, for an offer's price.
func price(p int) *int { return &p }

// TestShipAndModuleFilterBuilders checks that the ship and module filters
// and the two freshness filters are built in exactly the shapes verified
// against the live service, one subtest per case. Each request is built from
// the query search.Service hands to the source, so the names are Spansh's
// own spellings and the window is the service's own.
func TestShipAndModuleFilterBuilders(t *testing.T) {
	base := search.StationQuery{ReferenceSystem: "Sol"}
	withShips := func(ships ...string) search.StationQuery {
		q := base
		q.Ships = ships
		return q
	}
	withModules := func(modules ...search.ModuleFilter) search.StationQuery {
		q := base
		q.Modules = modules
		return q
	}

	t.Run("OneShip", func(t *testing.T) {
		sameJSON(t, build(t, withShips("Anaconda")).filter(t, "ships"),
			`[{"name":{"value":["Anaconda"]}}]`)
	})
	t.Run("TwoShipsAreTwoEntries", func(t *testing.T) {
		// One entry per ship: two entries means a station sells both.
		sameJSON(t, build(t, withShips("Anaconda", "Python")).filter(t, "ships"),
			`[{"name":{"value":["Anaconda"]}},{"name":{"value":["Python"]}}]`)
	})
	t.Run("ShipInSpanshSpelling", func(t *testing.T) {
		// The caller's spelling is resolved to Spansh's, and never to the
		// other Python.
		sameJSON(t, build(t, withShips("Python Mk II")).filter(t, "ships"),
			`[{"name":{"value":["Python MkII"]}}]`)
		sameJSON(t, build(t, withShips("python")).filter(t, "ships"),
			`[{"name":{"value":["Python"]}}]`)
	})
	t.Run("ModuleWithClassAndRating", func(t *testing.T) {
		// Class and rating sit inside the one entry; the class is a number.
		sameJSON(t, build(t, withModules(fsd5A())).filter(t, "modules"),
			`[{"name":{"value":["Frame Shift Drive"]},"class":{"value":[5]},"rating":{"value":["A"]}}]`)
	})
	t.Run("ModuleNameOnly", func(t *testing.T) {
		sameJSON(t, build(t, withModules(search.ModuleFilter{Name: "fuel scoop"})).filter(t, "modules"),
			`[{"name":{"value":["Fuel Scoop"]}}]`)
	})
	t.Run("ModuleClassOnly", func(t *testing.T) {
		class := 6
		sameJSON(t, build(t, withModules(search.ModuleFilter{Name: "Fuel Scoop", Class: &class})).filter(t, "modules"),
			`[{"name":{"value":["Fuel Scoop"]},"class":{"value":[6]}}]`)
	})
	t.Run("ModuleRatingOnly", func(t *testing.T) {
		sameJSON(t, build(t, withModules(search.ModuleFilter{Name: "Fuel Scoop", Rating: search.RatingA})).filter(t, "modules"),
			`[{"name":{"value":["Fuel Scoop"]},"rating":{"value":["A"]}}]`)
	})
	t.Run("ClassZeroIsWritten", func(t *testing.T) {
		// Class 0 is a real class, not "no class".
		sameJSON(t, build(t, withModules(module("Cargo Scanner", 0, search.RatingE))).filter(t, "modules"),
			`[{"name":{"value":["Cargo Scanner"]},"class":{"value":[0]},"rating":{"value":["E"]}}]`)
	})
	t.Run("TwoModulesAreTwoEntries", func(t *testing.T) {
		sameJSON(t, build(t, withModules(fuelScoop6A(), lifeSupport5D())).filter(t, "modules"),
			`[{"name":{"value":["Fuel Scoop"]},"class":{"value":[6]},"rating":{"value":["A"]}},`+
				`{"name":{"value":["Life Support"]},"class":{"value":[5]},"rating":{"value":["D"]}}]`)
	})
	t.Run("ShipyardFreshness", func(t *testing.T) {
		// The default age limit, 30 days, from 30 days before the clock to
		// one day after it, in UTC.
		b := build(t, withShips("Anaconda"))
		sameJSON(t, b.filter(t, "shipyard_updated_at"),
			`{"comparison":"<=>","value":["2026-11-04T23:25:00Z","2026-12-05T23:25:00Z"]}`)
		b.onlyFilters(t, "ships", "shipyard_updated_at", "type")

		q := withShips("Anaconda")
		q.MaxAgeDays = 7
		sameJSON(t, build(t, q).filter(t, "shipyard_updated_at"),
			`{"comparison":"<=>","value":["2026-11-27T23:25:00Z","2026-12-05T23:25:00Z"]}`)

		// Between seconds and in another zone: whole seconds, moved inward.
		now := builderNow.Add(500 * time.Millisecond).In(time.FixedZone("UTC-8", -8*60*60))
		sameJSON(t, buildAt(t, withShips("Anaconda"), now).filter(t, "shipyard_updated_at"),
			`{"comparison":"<=>","value":["2026-11-04T23:25:01Z","2026-12-05T23:25:00Z"]}`)
	})
	t.Run("OutfittingFreshness", func(t *testing.T) {
		b := build(t, withModules(fsd5A()))
		sameJSON(t, b.filter(t, "outfitting_updated_at"),
			`{"comparison":"<=>","value":["2026-11-04T23:25:00Z","2026-12-05T23:25:00Z"]}`)
		b.onlyFilters(t, "modules", "outfitting_updated_at", "type")

		q := withModules(fsd5A())
		q.MaxAgeDays = 365
		sameJSON(t, build(t, q).filter(t, "outfitting_updated_at"),
			`{"comparison":"<=>","value":["2025-12-04T23:25:00Z","2026-12-05T23:25:00Z"]}`)
	})
	t.Run("ShipsAndModulesTogether", func(t *testing.T) {
		q := withShips("Anaconda")
		q.Modules = []search.ModuleFilter{fsd5A()}
		q.LargePadOnly = true
		b := build(t, q)
		b.onlyFilters(t, "ships", "shipyard_updated_at", "modules", "outfitting_updated_at", "has_large_pad", "type")
		// One window, sent on both kinds of data.
		sameJSON(t, b.filter(t, "shipyard_updated_at"), string(b.filter(t, "outfitting_updated_at")))
		sameJSON(t, b.Sort, `[{"distance":{"direction":"asc"}}]`)
	})
	t.Run("EntryKeepsItsOwnClass", func(t *testing.T) {
		class := 5
		e := sellsModule("Frame Shift Drive", &class, "A", nil)
		class = 6
		data, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		sameJSON(t, data, `{"name":{"value":["Frame Shift Drive"]},"class":{"value":[5]},"rating":{"value":["A"]}}`)
	})
}

// TestShipAndModuleRequestsMatchGolden runs each ship and module search of
// the golden set through search.Service and the adapter. The replay server
// fails the test when a request body differs from its golden file; the
// recorded answer must then decode and pass verification, the ship, module
// and freshness checks included.
func TestShipAndModuleRequestsMatchGolden(t *testing.T) {
	for _, c := range shipModuleCases {
		t.Run(c.name, func(t *testing.T) {
			r := newReplay(t)
			page, err := r.svc.Stations(context.Background(), c.query)
			if err != nil {
				t.Fatalf("Stations: %v", err)
			}
			if len(page.Stations) == 0 {
				t.Error("no rows; every recorded answer of the golden set has some")
			}
			if page.Reference.Name != "Shinrarta Dezhra" {
				t.Errorf("reference = %+v, want Shinrarta Dezhra", page.Reference)
			}
			for i, s := range page.Stations {
				if len(s.Ships) != len(c.query.Ships) {
					t.Errorf("row %d's ships = %+v, want one offer for each of %q", i, s.Ships, c.query.Ships)
				}
				if len(c.query.Modules) > 0 && len(s.Modules) == 0 {
					t.Errorf("row %d has no module offer", i)
				}
			}
			if n := r.srv.RequestsTo(stationSearchPath); n != 1 {
				t.Errorf("%d searches sent, want 1", n)
			}
			// The service's names and the adapter's checks share one fetch of
			// each list: the module names, classes and ratings are one list.
			for _, list := range []struct {
				field listField
				asked bool
			}{{fieldShips, len(c.query.Ships) > 0}, {fieldModules, len(c.query.Modules) > 0}} {
				want := 0
				if list.asked {
					want = 1
				}
				if n := r.srv.RequestsTo(stationFieldValuesPath + list.field.name); n != want {
					t.Errorf("%d requests for the %s list, want %d", n, list.field.name, want)
				}
			}
		})
	}
}

// TestDecodeShipAndModuleLists checks that the ship list and the module
// lists decode from the recorded answers, with Spansh's own spellings, and
// that Names serves them.
func TestDecodeShipAndModuleLists(t *testing.T) {
	t.Run("Ships", func(t *testing.T) {
		ships := recordedList(t, fieldShips)
		if len(ships) != 49 {
			t.Errorf("%d ships, want the 49 recorded", len(ships))
		}
		// Spansh's spacing is not the game's, and not consistent.
		for _, want := range []string{"Python", "Python MkII", "Anaconda", "Anaconda Mk II", "Krait MkII", "Cobra MkIII"} {
			if !slices.Contains(ships, want) {
				t.Errorf("the ship list lacks %q", want)
			}
		}
		if _, err := decodeValueList(readFile(t, "responses/field_values/ships.json"), fieldType); err == nil {
			t.Error("the ship list decoded in the simple shape")
		}
	})
	t.Run("ModuleNames", func(t *testing.T) {
		names := recordedList(t, fieldModules)
		if len(names) != 153 {
			t.Errorf("%d module names, want the 153 recorded", len(names))
		}
		for _, want := range []string{"Frame Shift Drive", "Frame Shift Drive (SCO)", "Fuel Scoop", "Life Support"} {
			if !slices.Contains(names, want) {
				t.Errorf("the module list lacks %q", want)
			}
		}
	})
	t.Run("ModuleClasses", func(t *testing.T) {
		// Numbers in the answer, in no order; kept as their decimal text.
		got := recordedList(t, fieldModuleClass)
		slices.Sort(got)
		if want := []string{"0", "1", "2", "3", "4", "5", "6", "7", "8"}; !slices.Equal(got, want) {
			t.Errorf("classes = %q, want %q", got, want)
		}
	})
	t.Run("ModuleRatings", func(t *testing.T) {
		got := recordedList(t, fieldModuleRating)
		slices.Sort(got)
		if want := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I"}; !slices.Equal(got, want) {
			t.Errorf("ratings = %q, want %q", got, want)
		}
	})
	t.Run("NamesServesThem", func(t *testing.T) {
		r := newReplay(t)
		ctx := context.Background()
		for v, field := range map[search.OpenVocabulary]listField{search.VocabShip: fieldShips, search.VocabModule: fieldModules} {
			got, err := r.client.Names(ctx, v)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, recordedList(t, field)) {
				t.Errorf("%s names = %q, want the recorded list's", v, got)
			}
		}
		// The classes and ratings come from the answer already fetched.
		for _, f := range []listField{fieldModuleClass, fieldModuleRating} {
			if _, err := r.client.list(ctx, f); err != nil {
				t.Fatal(err)
			}
		}
		if n := r.srv.RequestsTo(stationFieldValuesPath + "modules"); n != 1 {
			t.Errorf("%d requests for the modules list, want 1", n)
		}
	})
	t.Run("BrokenClassListIsNotKept", func(t *testing.T) {
		// A list whose classes are not numbers fails the whole answer, the
		// names included, so the next call fetches it again.
		r := newReplay(t)
		ctx := context.Background()
		r.answerGet(t, stationFieldValuesPath+"modules", "",
			file(200, "field_values/services.json"), file(200, "field_values/modules.json"))
		if _, err := r.client.Names(ctx, search.VocabModule); err == nil {
			t.Fatal("a modules list with no classes gave names")
		}
		if _, err := r.client.Names(ctx, search.VocabModule); err != nil {
			t.Fatalf("second call: %v", err)
		}
		if n := r.srv.RequestsTo(stationFieldValuesPath + "modules"); n != 2 {
			t.Errorf("%d requests for the modules list, want 2", n)
		}
	})
}

// TestDecodeShipAndModuleRows checks that a row's ship and module offers and
// their times decode from recorded rows, keeping only the offers that answer
// the search, one subtest per case.
func TestDecodeShipAndModuleRows(t *testing.T) {
	t.Run("ShipOffers", func(t *testing.T) {
		page := decodeSelected(t, "anaconda_and_python.json", selection{ships: []string{"Anaconda", "Python"}})
		row := page.Stations[0]
		want := []search.ShipOffer{{Name: "Anaconda", Price: price(132272505)}, {Name: "Python", Price: price(51280362)}}
		if !reflect.DeepEqual(row.Ships, want) {
			t.Errorf("%s's ships = %s, want %s", row.Name, offersText(row.Ships), offersText(want))
		}
		if at := time.Date(2026, 12, 5, 1, 24, 17, 0, time.UTC); !row.ShipyardUpdatedAt.Equal(at) {
			t.Errorf("%s's shipyard time = %v, want %v", row.Name, row.ShipyardUpdatedAt, at)
		}
		// The row also sells the Adder and the Python MkII; neither was asked
		// for. Nor were modules.
		for _, s := range page.Stations {
			if len(s.Ships) != 2 || s.Modules != nil {
				t.Errorf("%s: ships %s, modules %+v", s.Name, offersText(s.Ships), s.Modules)
			}
		}
	})
	t.Run("PythonIsNotPythonMkII", func(t *testing.T) {
		row := decodeSelected(t, "anaconda.json", selection{ships: []string{"Python MkII"}}).Stations[0]
		want := []search.ShipOffer{{Name: "Python MkII", Price: price(60774624)}}
		if !reflect.DeepEqual(row.Ships, want) {
			t.Errorf("%s's ships = %s, want %s", row.Name, offersText(row.Ships), offersText(want))
		}
	})
	t.Run("ModuleOffers", func(t *testing.T) {
		page := decodeSelected(t, "fsd_5a.json", selection{modules: []search.ModuleFilter{fsd5A()}})
		row := page.Stations[1]
		// The row lists the drive in every rating of class 5 and in rating A
		// of every class; only 5A answers.
		want := []search.ModuleOffer{{Name: "Frame Shift Drive", Class: 5, Rating: search.RatingA, Price: price(4593557)}}
		if !reflect.DeepEqual(row.Modules, want) {
			t.Errorf("%s's modules = %s, want %s", row.Name, offersText(row.Modules), offersText(want))
		}
		if at := time.Date(2026, 12, 5, 1, 27, 13, 0, time.UTC); !row.OutfittingUpdatedAt.Equal(at) {
			t.Errorf("%s's outfitting time = %v, want %v", row.Name, row.OutfittingUpdatedAt, at)
		}
		for _, s := range page.Stations {
			if len(s.Modules) != 1 || s.Ships != nil {
				t.Errorf("%s: modules %s, ships %+v", s.Name, offersText(s.Modules), s.Ships)
			}
		}
	})
	t.Run("ClassAndRatingOnOneOffer", func(t *testing.T) {
		// Jameson Base sells a 6B and a 6D Fuel Scoop, and A-rated scoops of
		// other classes: it has no 6A offer.
		const name = "modules_class_and_rating_ignored.json"
		row := decodeSelected(t, name, selection{modules: []search.ModuleFilter{fuelScoop6A()}}).Stations[1]
		if row.Name != "Jameson Base" || row.Modules != nil {
			t.Errorf("%s's 6A offers = %s, want none", row.Name, offersText(row.Modules))
		}
		nameOnly := decodeSelected(t, name, selection{modules: []search.ModuleFilter{{Name: "Fuel Scoop"}}}).Stations[1]
		var sold []string
		for _, o := range nameOnly.Modules {
			sold = append(sold, strconv.Itoa(o.Class)+string(o.Rating))
		}
		if want := []string{"1A", "2A", "3A", "4A", "6D", "6B"}; !slices.Equal(sold, want) {
			t.Errorf("%s's Fuel Scoops = %q, want %q", nameOnly.Name, sold, want)
		}
	})
	t.Run("EachOfSeveralFilters", func(t *testing.T) {
		row := decodeSelected(t, "fuel_scoop_6a_and_life_support_5d.json",
			selection{modules: []search.ModuleFilter{fuelScoop6A(), lifeSupport5D()}}).Stations[0]
		want := []search.ModuleOffer{
			{Name: "Fuel Scoop", Class: 6, Rating: search.RatingA, Price: price(25887249)},
			{Name: "Life Support", Class: 5, Rating: search.RatingD, Price: price(71499)},
		}
		if !reflect.DeepEqual(row.Modules, want) {
			t.Errorf("%s's modules = %s, want %s", row.Name, offersText(row.Modules), offersText(want))
		}
	})
	t.Run("MissingPriceIsAbsent", func(t *testing.T) {
		// About one module entry in twenty has no price: still an offer,
		// with no price, not a price of 0.
		hangar := module("Mk II Vessel Hangar", 5, search.RatingD)
		for _, row := range decodeSelected(t, "anaconda.json", selection{modules: []search.ModuleFilter{hangar}}).Stations {
			want := []search.ModuleOffer{{Name: "Mk II Vessel Hangar", Class: 5, Rating: search.RatingD}}
			if !reflect.DeepEqual(row.Modules, want) {
				t.Errorf("%s's modules = %s, want %s", row.Name, offersText(row.Modules), offersText(want))
			}
		}
	})
	t.Run("NothingAskedNothingKept", func(t *testing.T) {
		for _, row := range decodeFile(t, "python_mk_ii_and_fsd_5a.json").Stations {
			if row.Ships != nil || row.Modules != nil {
				t.Errorf("%s: ships %+v, modules %+v with none asked for", row.Name, row.Ships, row.Modules)
			}
			if row.ShipyardUpdatedAt.IsZero() || row.OutfittingUpdatedAt.IsZero() {
				t.Errorf("%s has no shipyard or outfitting time", row.Name)
			}
		}
	})
	t.Run("NoShipyardTime", func(t *testing.T) {
		// A station with outfitting and no shipyard has no shipyard time.
		row := decodeFile(t, "modules_class_and_rating_ignored.json").Stations[0]
		if !row.ShipyardUpdatedAt.IsZero() || row.OutfittingUpdatedAt.IsZero() {
			t.Errorf("%s: shipyard %v, outfitting %v", row.Name, row.ShipyardUpdatedAt, row.OutfittingUpdatedAt)
		}
	})
	t.Run("ArmourShipAndWeaponMount", func(t *testing.T) {
		// Armour is sold once per ship and a weapon once per mount: offers
		// with one name, class and rating, told apart by ship or mount.
		// Neither narrows what the filter keeps.
		data := []byte(`{"count":1,"results":[{"name":"A","modules":[
			{"name":"Military Grade Composite","class":1,"rating":"I","price":71127,"ship":"Adder","ed_symbol":"Adder_Armour_Grade3"},
			{"name":"Military Grade Composite","class":1,"rating":"I","price":1000,"ship":"Anaconda"},
			{"name":"Pulse Laser","class":1,"rating":"G","price":2,"weapon_mode":"Gimbal"},
			{"name":"Pulse Laser","class":1,"rating":"G","price":3,"weapon_mode":"Turret"},
			{"name":"Fuel Scoop","class":6,"rating":"A","price":4}]}]}`)
		filters := []search.ModuleFilter{{Name: "Military Grade Composite"}, {Name: "Pulse Laser"}, {Name: "Fuel Scoop"}}
		page, err := decodeStations(data, selection{modules: filters})
		if err != nil {
			t.Fatal(err)
		}
		want := []search.ModuleOffer{
			{Name: "Military Grade Composite", Class: 1, Rating: search.RatingI, Price: price(71127), Ship: "Adder"},
			{Name: "Military Grade Composite", Class: 1, Rating: search.RatingI, Price: price(1000), Ship: "Anaconda"},
			{Name: "Pulse Laser", Class: 1, Rating: search.RatingG, Price: price(2), Mount: "Gimbal"},
			{Name: "Pulse Laser", Class: 1, Rating: search.RatingG, Price: price(3), Mount: "Turret"},
			{Name: "Fuel Scoop", Class: 6, Rating: search.RatingA, Price: price(4)},
		}
		if got := page.Stations[0].Modules; !reflect.DeepEqual(got, want) {
			t.Errorf("modules = %+v, want %+v", got, want)
		}
	})
	t.Run("UnknownRatingAnswersNothing", func(t *testing.T) {
		data := []byte(`{"count":1,"results":[{"name":"A","modules":[
			{"name":"Fuel Scoop","class":6,"rating":"Z","price":1},
			{"name":"Fuel Scoop","class":6,"rating":"a","price":2},
			{"name":"Fuel Scoop","class":6,"rating":"A"}]}]}`)
		page, err := decodeStations(data, selection{modules: []search.ModuleFilter{{Name: "Fuel Scoop"}}})
		if err != nil {
			t.Fatal(err)
		}
		want := []search.ModuleOffer{{Name: "Fuel Scoop", Class: 6, Rating: search.RatingA}}
		if got := page.Stations[0].Modules; !reflect.DeepEqual(got, want) {
			t.Errorf("modules = %s, want %s", offersText(got), offersText(want))
		}
	})
	t.Run("OffersReadOnlyWhenAsked", func(t *testing.T) {
		// A search that asks for no ship or module never fails on shipyard
		// or outfitting data it does not use.
		data := []byte(`{"count":1,"results":[{"name":"A","ships":{},"modules":"many"}]}`)
		if _, err := decodeStations(data, selection{commodity: "Tritium"}); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("NotAnAnswer", func(t *testing.T) {
		ships := selection{ships: []string{"Anaconda"}}
		modules := selection{modules: []search.ModuleFilter{fsd5A()}}
		for _, c := range []struct {
			data string
			sel  selection
			part string
		}{
			{`{"results":[{"ships":{}}]}`, ships, "shipyard of row 0"},
			{`{"results":[{"ships":[{"name":"Anaconda","price":"a lot"}]}]}`, ships, "shipyard of row 0"},
			{`{"results":[{"modules":[{"name":"Frame Shift Drive","class":"5"}]}]}`, modules, "outfitting of row 0"},
			{`{"results":[{},{"modules":[{"name":"Frame Shift Drive","price":1.5}]}]}`, modules, "outfitting of row 1"},
			{`{"results":[{"shipyard_updated_at":"yesterday"}]}`, ships, "does not decode"},
			{`{"results":[{"outfitting_updated_at":"yesterday"}]}`, modules, "does not decode"},
		} {
			_, err := decodeStations([]byte(c.data), c.sel)
			wantDetail(t, asContract(t, err), c.part)
		}
	})
}

// offersText writes offers for a failure message, with each price shown.
func offersText[T search.ShipOffer | search.ModuleOffer](offers []T) string {
	data, err := json.Marshal(offers)
	if err != nil {
		return err.Error()
	}
	return string(data)
}

// TestUnknownClassOrRatingStopsSearch checks, one subtest each, that a class
// or a rating Spansh's modules list does not hold stops the search with a
// contract error before any search request is sent.
func TestUnknownClassOrRatingStopsSearch(t *testing.T) {
	for _, c := range []struct {
		name    string
		edited  string // the recorded modules list, minus the value
		missing string
	}{
		{"Class", "modules_without_class_5", `"5" is not in Spansh's modules class list`},
		{"Rating", "modules_without_rating_a", `"A" is not in Spansh's modules rating list`},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newReplay(t)
			r.answerGet(t, stationFieldValuesPath+"modules", "", file(200, "field_values/"+c.edited+".json"))

			page, err := r.svc.Stations(context.Background(), shipModuleCases[2].query)
			ce := asContract(t, err)
			if ce.Source != sourceName {
				t.Errorf("source = %q, want %q", ce.Source, sourceName)
			}
			wantDetail(t, ce, c.missing)
			if len(page.Stations) != 0 {
				t.Errorf("%d rows returned with the error", len(page.Stations))
			}
			if n := r.srv.RequestsTo(stationSearchPath); n != 0 {
				t.Errorf("%d searches sent, want none", n)
			}
		})
	}
}

// TestMissingModuleIsCaught serves, for the search for a 6A Fuel Scoop and a
// 5D Life Support, the answer Spansh gave to the same search with class and
// rating left out: stations that sell some Fuel Scoop and some Life
// Support, not those two. Through the real decoder and search.Service that
// must be a contract error with no rows.
func TestMissingModuleIsCaught(t *testing.T) {
	r := newReplay(t)
	r.answerSearch(t, "fuel_scoop_6a_and_life_support_5d", file(200, "stations/modules_class_and_rating_ignored.json"))

	page, err := r.svc.Stations(context.Background(), shipModuleCases[3].query)
	ce := asContract(t, err)
	wantDetail(t, ce, "does not sell the module Fuel Scoop, class 6, rating A")
	if len(page.Stations) != 0 {
		t.Errorf("%d rows returned with the error", len(page.Stations))
	}
}
