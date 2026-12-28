package spansh

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
)

// seed is one recorded answer used as a fuzz seed.
type seed struct {
	name string // the file's path within the set
	data []byte
}

// seeds lists every recorded answer of a kind: each .json file in the set's
// responses/<kind> folder. The folder is listed, not named file by file, so
// a fixture added later becomes a seed with no change here.
func seeds(t testing.TB, set, kind string) []seed {
	t.Helper()
	dir := path.Join("responses", kind)
	entries, err := os.ReadDir(path.Join(set, dir))
	if err != nil {
		t.Fatal(err)
	}
	var out []seed
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		name := path.Join(dir, e.Name())
		data, err := os.ReadFile(path.Join(set, name))
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, seed{name: name, data: data})
	}
	return out
}

// orderSeeds returns the numbers that pick each of a search's orders in each
// direction, for a fuzz target that takes the order from the remainder of the
// number by orders, how many there are, and the direction from the quotient. It
// fails when they are more than a uint8 holds.
func orderSeeds(t testing.TB, orders int) []uint8 {
	t.Helper()
	n := orders * len(search.AllSortDirections())
	if n > math.MaxUint8+1 {
		t.Fatalf("%d orders in every direction are %d seeds, more than a uint8 holds", orders, n)
	}
	out := make([]uint8, n)
	for i := range out {
		out[i] = uint8(i)
	}
	return out
}

// FuzzDecodeStations checks that no input makes the station decoder panic,
// that a failure is always a contract error, and that a decoded row only
// ever holds values of the domain's closed sets, its government, allegiance,
// station type and docking access each empty or one of its set, the access
// never unknown, which only the domain decides, and, at most, the offers
// asked for: the offer for the commodity, the rare goods that come from the
// station, each marked both as a rare good and as coming from it, and none
// unless they were asked for, the entries of the whole market only when it
// was asked for, the prohibited goods only when they were read, none of them
// without text, offers for the ship, and module offers that answer the
// module filter. sort picks an order, a direction and a trade side, and visit a
// visit figure or none (see seedOrder and seedVisits): a row holds a value it
// was sorted by only for an order that has one, never an empty word, and no
// figure but the one asked for; and an answer that decodes with them decodes
// without them, since no other search reads those keys.
func FuzzDecodeStations(f *testing.F) {
	answers := seeds(f, replayDir, kindStations)
	// One recorded answer, prohibited_narcotics.json, holds prohibited lists;
	// these written ones seed what it does not: a list with a market, one
	// with names without text, and one of another shape.
	for i, data := range writtenStationAnswers {
		answers = append(answers, seed{name: "written " + strconv.Itoa(i), data: []byte(data)})
	}
	for _, s := range answers {
		for _, sel := range seedSelections {
			f.Add(s.data, sel.commodity, sel.homeRareGoods, sel.wholeMarket, sel.prohibited, sel.ship, sel.module, sel.class, sel.rating, uint8(0), uint8(0))
		}
		for _, n := range orderSeeds(f, len(search.AllStationSorts())) {
			f.Add(s.data, "Tritium", false, false, false, "", "", -1, "", n, n)
		}
	}
	f.Fuzz(func(t *testing.T, data []byte, commodity string, homeRareGoods, wholeMarket, prohibited bool, ship, module string, class int, rating string, sort, visit uint8) {
		sel := seedSelection{commodity, homeRareGoods, wholeMarket, prohibited, ship, module, class, rating}
		want := sel.selection()
		_, plainErr := decodeStations(data, want)
		order, d := seedOrder(t, sort, commodity)
		want.sorted, want.direction, want.visits = order.value, d, seedVisits(visit)
		page, err := decodeStations(data, want)
		for _, err := range []error{plainErr, err} {
			var ce *search.SourceContractError
			if err != nil && !errors.As(err, &ce) {
				t.Fatalf("error %v (%T) is not a contract error", err, err)
			}
		}
		if err != nil {
			return
		}
		if plainErr != nil {
			t.Errorf("the answer decodes with a sort by %s and the figures %v and not without them: %v", order.field, want.visits, plainErr)
		}
		if page.TotalIsCapped != (page.Total >= countCap) {
			t.Errorf("total %d, capped %t", page.Total, page.TotalIsCapped)
		}
		for _, s := range page.Stations {
			if !slices.Contains(search.AllStationClasses(), s.Class) {
				t.Errorf("class %q", s.Class)
			}
			if !slices.Contains(search.AllPadSizes(), s.LargestPad) {
				t.Errorf("pad %q", s.LargestPad)
			}
			if s.MaterialTrader != "" && !slices.Contains(search.AllMaterialTraders(), s.MaterialTrader) {
				t.Errorf("trader %q", s.MaterialTrader)
			}
			if s.TechBroker != "" && !slices.Contains(search.AllTechBrokers(), s.TechBroker) {
				t.Errorf("broker %q", s.TechBroker)
			}
			if s.Government != "" && !slices.Contains(search.AllGovernments(), s.Government) {
				t.Errorf("government %q", s.Government)
			}
			if s.Allegiance != "" && !slices.Contains(search.AllAllegiances(), s.Allegiance) {
				t.Errorf("allegiance %q", s.Allegiance)
			}
			if s.StationType != "" && !slices.Contains(search.AllStationTypes(), s.StationType) {
				t.Errorf("station type %q", s.StationType)
			}
			if a := s.CarrierDockingAccess; a != "" && (a == search.DockingUnknown || !slices.Contains(search.AllCarrierDockingAccesses(), a)) {
				t.Errorf("docking access %q", a)
			}
			for i, svc := range s.Services {
				if !slices.Contains(search.AllStationServices(), svc) || slices.Contains(s.Services[:i], svc) {
					t.Errorf("services %q", s.Services)
				}
			}
			if order.value.read == nil && !s.SortValue.IsNone() {
				t.Errorf("sorted by %s, which no row's value is read for, and by %s", order.field, s.SortValue)
			}
			if w, ok := s.SortValue.Word(); ok && w == "" {
				t.Errorf("sorted by an empty word of %s", order.field)
			}
			if len(s.Visits) > len(want.visits) || (len(s.Visits) == 1 && s.Visits[0].Figure != want.visits[0]) {
				t.Errorf("visits %v, when %v were asked for", s.Visits, want.visits)
			}
			if s.Market != nil && (commodity == "" || s.Market.Commodity != commodity) {
				t.Errorf("offer for %q, when %q was asked for", s.Market.Commodity, commodity)
			}
			if !homeRareGoods && s.RareGoods != nil {
				t.Errorf("rare goods %+v, when none were asked for", s.RareGoods)
			}
			if s.RareGoods != nil && len(s.RareGoods) == 0 {
				t.Error("rare goods are an empty list, not nil")
			}
			for _, o := range s.RareGoods {
				if !o.Rare || !o.HomeStation {
					t.Errorf("rare good %+v is not marked both as a rare good and as coming from the station", o)
				}
			}
			if s.RareGoodsOmitted != 0 {
				t.Errorf("%d rare goods omitted; only the service trims", s.RareGoodsOmitted)
			}
			if !wholeMarket && s.MarketEntries != nil {
				t.Errorf("%d market entries, when the whole market was not asked for", len(s.MarketEntries))
			}
			if s.MarketEntries != nil && len(s.MarketEntries) == 0 {
				t.Error("market entries are an empty list, not nil")
			}
			if !prohibited && s.ProhibitedCommodities != nil {
				t.Errorf("prohibited goods %q, when they were not read", s.ProhibitedCommodities)
			}
			if s.ProhibitedCommodities != nil && len(s.ProhibitedCommodities) == 0 {
				t.Error("prohibited goods are an empty list, not nil")
			}
			for _, name := range s.ProhibitedCommodities {
				if strings.TrimSpace(name) == "" {
					t.Errorf("prohibited goods %q hold a name without text", s.ProhibitedCommodities)
				}
			}
			if s.ProhibitedCommoditiesOmitted != 0 {
				t.Errorf("%d prohibited goods omitted; only the service trims", s.ProhibitedCommoditiesOmitted)
			}
			for _, o := range s.Ships {
				if !slices.Contains(want.ships, o.Name) {
					t.Errorf("ship offer %+v, when %q was asked for", o, want.ships)
				}
			}
			for _, o := range s.Modules {
				if !slices.Contains(search.AllModuleRatings(), o.Rating) {
					t.Errorf("module offer %+v has a rating outside the domain's", o)
				}
				if !slices.ContainsFunc(want.modules, func(f search.ModuleFilter) bool { return f.Matches(o) }) {
					t.Errorf("module offer %+v answers none of %+v", o, want.modules)
				}
			}
		}
	})
}

// seedOrder is the order, the direction and, for a figure of commodity, the side
// that n picks: the orders come first, then the directions, then the sides, so a
// small n is an ascending order by its place in search.AllStationSorts.
func seedOrder(t *testing.T, n uint8, commodity string) (spanshOrder, search.SortDirection) {
	orders, directions, sides := search.AllStationSorts(), search.AllSortDirections(), search.AllTradeSides()
	i := int(n)
	q := search.StationQuery{Sort: search.SortOrder[search.StationSort]{By: orders[i%len(orders)], Name: "Refinery"}}
	i /= len(orders)
	q.Sort.Direction = directions[i%len(directions)]
	i /= len(directions)
	q.Market = &search.MarketFilter{Commodity: commodity, Side: sides[i%len(sides)]}
	order, err := stationOrderOf(q)
	if err != nil {
		t.Fatal(err)
	}
	return order, q.Sort.Direction
}

// seedVisits is the visit figure n picks, or none.
func seedVisits(n uint8) []search.VisitFigure {
	figures := search.AllVisitFigures()
	if i := int(n) % (len(figures) + 1); i < len(figures) {
		return figures[i : i+1]
	}
	return nil
}

// seedSelection is a selection in the fuzz target's arguments: a commodity,
// whether the home rare goods, the whole market and the prohibited goods are
// asked for, a ship and one module filter, each empty for none, with no class
// when class is negative.
type seedSelection struct {
	commodity     string
	homeRareGoods bool
	wholeMarket   bool
	prohibited    bool
	ship, module  string
	class         int
	rating        string
}

// selection returns the selection s stands for.
func (s seedSelection) selection() selection {
	sel := selection{commodity: s.commodity, homeRareGoods: s.homeRareGoods, wholeMarket: s.wholeMarket, prohibited: s.prohibited}
	if s.ship != "" {
		sel.ships = []string{s.ship}
	}
	if s.module != "" {
		m := search.ModuleFilter{Name: s.module, Rating: search.ModuleRating(s.rating)}
		if s.class >= 0 {
			class := s.class
			m.Class = &class
		}
		sel.modules = []search.ModuleFilter{m}
	}
	return sel
}

// seedSelections are the selections each recorded answer is fuzzed with:
// none, as for a search that asks for no offer; each commodity the recorded
// market answers were searched for; the home rare goods, alone and with a
// rare good named; the whole market with the prohibited goods, as the
// station market query asks, and each of the two alone; and the ships and
// modules the recorded ship and module answers were searched for, with a
// module named alone.
var seedSelections = []seedSelection{
	{class: -1},
	{commodity: "Tritium", class: -1},
	{commodity: "Gold", class: -1},
	{homeRareGoods: true, class: -1},
	{commodity: "Indi Bourbon", homeRareGoods: true, class: -1},
	{wholeMarket: true, prohibited: true, class: -1},
	{wholeMarket: true, class: -1},
	{prohibited: true, class: -1},
	{ship: "Anaconda", class: -1},
	{ship: "Python", class: -1},
	{ship: "Python MkII", class: -1},
	{module: "Frame Shift Drive", class: 5, rating: "A"},
	{module: "Fuel Scoop", class: 6, rating: "A"},
	{module: "Life Support", class: 5, rating: "D"},
	{module: "Fuel Scoop", class: -1},
}

// writtenStationAnswers are station search answers written by hand, with
// made-up names, that seed what no recorded answer holds: a row with a
// prohibited list and a market with categories, one whose list holds names
// without text, and one whose list is of another shape.
var writtenStationAnswers = []string{
	`{"count":1,"results":[{"name":"Example Port","type":"Coriolis Starport","market":[{"commodity":"Example Ore","category":"Example Metals","supply":5,"demand":1},{"commodity":"Example Brandy","category":"Example Foods","demand":40,"is_rare":true,"is_home_station":true}],"prohibited_commodities":[{"name":"Example Narcotics"},{"name":"Example Slaves"}]}]}`,
	`{"count":2,"results":[{"name":"Example Port","prohibited_commodities":[{"name":""},{"name":" "},{},null,{"name":"Example Arms"}]}]}`,
	`{"count":1,"results":[{"name":"Example Port","market":[],"prohibited_commodities":{"name":"Example Slaves"}}]}`,
}

// FuzzDecodeBodies checks that no input makes the body decoder panic, that
// a failure is always a contract error, and that a decoded row only ever
// holds values of the domain's closed sets: every signal of a kind the
// domain knows, every ring of a known type or of none, a system Power state
// the domain knows or none, and genera each of the domain's set, none twice.
// It decodes each input both ways, for a query that reads genera and for one
// that does not: the second never holds a genus and fails on no answer the
// first decodes, and the two give the same rows apart from their genera. It
// also reads what each row was sorted by, for one order, which which picks (see
// fuzzedBodySort): one value for each row.
func FuzzDecodeBodies(f *testing.F) {
	for _, s := range seeds(f, replayDir, kindBodies) {
		for _, n := range orderSeeds(f, len(search.AllBodyOrders())) {
			f.Add(s.data, n)
		}
	}
	// The recorded answers with genera hold neither a repeated nor an
	// unknown name, nor a genuses of another shape; these written ones do.
	for _, data := range writtenBodyAnswers {
		f.Add([]byte(data), uint8(0))
	}
	f.Fuzz(func(t *testing.T, data []byte, which uint8) {
		sorted, sortedErr := fuzzedBodySort(t, data, which)
		withGenera, generaErr := decodeBodies(data, true)
		if generaErr != nil {
			var ce *search.SourceContractError
			if !errors.As(generaErr, &ce) {
				t.Fatalf("error %v (%T) is not a contract error", generaErr, generaErr)
			}
		}
		page, err := decodeBodies(data, false)
		if err != nil {
			var ce *search.SourceContractError
			if !errors.As(err, &ce) {
				t.Fatalf("error %v (%T) is not a contract error", err, err)
			}
			if generaErr == nil {
				t.Errorf("the answer decodes with its genera and not without them: %v", err)
			}
			return
		}
		if page.TotalIsCapped != (page.Total >= countCap) {
			t.Errorf("total %d, capped %t", page.Total, page.TotalIsCapped)
		}
		if page.Bodies == nil {
			t.Error("rows are nil, not an empty list")
		}
		if sortedErr == nil && sorted != nil && len(sorted) != len(page.Bodies) {
			t.Errorf("%d sort values for %d rows", len(sorted), len(page.Bodies))
		}
		for i, b := range page.Bodies {
			if b.Genera != nil {
				t.Errorf("row %d holds genera %q, which were not read", i, b.Genera)
			}
			for _, s := range b.Signals {
				if !slices.Contains(search.AllBodySignals(), s.Kind) {
					t.Errorf("signal kind %q", s.Kind)
				}
			}
			for _, r := range b.Rings {
				if r.Type != "" && !slices.Contains(search.AllRingTypes(), r.Type) {
					t.Errorf("ring type %q", r.Type)
				}
			}
			if b.SystemPowerState != "" && !slices.Contains(search.AllPowerStates(), b.SystemPowerState) {
				t.Errorf("system Power state %q", b.SystemPowerState)
			}
		}
		if generaErr != nil {
			return
		}
		if len(withGenera.Bodies) != len(page.Bodies) {
			t.Fatalf("%d rows with the genera, %d without", len(withGenera.Bodies), len(page.Bodies))
		}
		for i, b := range withGenera.Bodies {
			if b.Genera != nil && len(b.Genera) == 0 {
				t.Errorf("row %d: genera are an empty list, not nil", i)
			}
			for j, g := range b.Genera {
				if !slices.Contains(search.AllGenera(), g) || slices.Contains(b.Genera[:j], g) {
					t.Errorf("row %d: genera %q", i, b.Genera)
				}
			}
			b.Genera = nil
			if !reflect.DeepEqual(b, page.Bodies[i]) {
				t.Errorf("row %d differs, apart from its genera:\n%+v\n%+v", i, b, page.Bodies[i])
			}
		}
	})
}

// fuzzedBodySort reads what each row of data was sorted by, for the order and
// the direction which picks, by the body search's list, which holds every order
// of a star search too. It checks that a failure is a contract error with no
// value beside it, and that no value is an empty word; by distance there is
// none.
func fuzzedBodySort(t *testing.T, data []byte, which uint8) ([]search.SortValue, error) {
	t.Helper()
	orders, directions := search.AllBodyOrders(), search.AllSortDirections()
	o := search.SortOrder[search.BodyOrder]{
		By:        orders[int(which)%len(orders)],
		Direction: directions[int(which)/len(orders)%len(directions)],
	}
	o.Name = map[search.OpenVocabulary]string{
		search.VocabMaterial: "Iron", search.VocabRingHotspot: "Painite", search.VocabAtmosphereGas: "Helium",
		search.VocabSolidPart: "Rock", search.VocabSurfaceSignal: "Human",
	}[o.By.NameVocabulary()]
	sorted, err := decodeBodySortValues(data, o)
	if err != nil {
		var ce *search.SourceContractError
		if !errors.As(err, &ce) || sorted != nil {
			t.Fatalf("error %v (%T) is not a contract error, or has %d values beside it", err, err, len(sorted))
		}
	}
	if o.By == search.BodyOrderDistance && sorted != nil {
		t.Errorf("%d values of a search by distance", len(sorted))
	}
	for i, v := range sorted {
		if w, ok := v.Word(); ok && w == "" {
			t.Errorf("row %d was sorted by an empty word", i)
		}
	}
	return sorted, err
}

// writtenBodyAnswers are body search answers written by hand, with made-up
// names, that seed what no recorded answer holds: genera with a name given
// twice, a name the mapping lacks, an entry of another shape and null, and a
// genuses that is not a list.
var writtenBodyAnswers = []string{
	`{"count":2,"results":[{"name":"Example 1","type":"Planet","genuses":[{"name":"Stratum"},{"name":"Radicoida"},{"name":"Stratum"},{},null,{"name":"Bacterial"}]},{"name":"Example 2","genuses":[]}]}`,
	`{"count":1,"results":[{"name":"Example 1","genuses":["Bacterial"]}]}`,
	`{"count":1,"results":[{"name":"Example 1","genuses":{"name":"Bacterial"}}]}`,
}

// FuzzDecodeSystems checks that no input makes the system search decoder
// panic, that a failure is always a contract error, and that a decoded row
// only ever holds values of the domain's closed sets or none: allegiance,
// security, Power state, government and primary economy, the last two only
// beside the word of Spansh's they are read from, and each embedded station's
// services and class.
// A list Spansh sends empty is no list. It runs the systems search's
// decoder, not the name lookup's, both for a search with a station service,
// which reads the stations, and for one without, which never reads them and
// so fails on no answer the other decodes. It also reads what each row was
// sorted by, for one order and direction, which which picks: one value for each
// row, each none or of the kind the order's field is read as.
func FuzzDecodeSystems(f *testing.F) {
	orders, directions := search.AllSystemOrders()[1:], search.AllSortDirections()
	for _, s := range seeds(f, replayDir, kindSystemSearch) {
		for _, n := range orderSeeds(f, len(orders)) {
			f.Add(s.data, n)
		}
	}
	f.Fuzz(func(t *testing.T, data []byte, which uint8) {
		field, d := systemSortFields[orders[int(which)%len(orders)]], directions[int(which)/len(orders)%len(directions)]
		sorted, sortedErr := decodeSortValues(data, field, d)
		if sortedErr != nil {
			var ce *search.SourceContractError
			if !errors.As(sortedErr, &ce) || sorted != nil {
				t.Fatalf("error %v (%T) is not a contract error, or has %d values beside it", sortedErr, sortedErr, len(sorted))
			}
		}
		for i, v := range sorted {
			if w, ok := v.Word(); ok && w == "" {
				t.Errorf("row %d was sorted by an empty word", i)
			}
		}
		withStations, stationsErr := decodeSystems(data, true)
		if stationsErr != nil {
			var ce *search.SourceContractError
			if !errors.As(stationsErr, &ce) {
				t.Fatalf("error %v (%T) is not a contract error", stationsErr, stationsErr)
			}
		}
		page, err := decodeSystemSearch(data)
		if err != nil {
			var ce *search.SourceContractError
			if !errors.As(err, &ce) {
				t.Fatalf("error %v (%T) is not a contract error", err, err)
			}
			if stationsErr == nil {
				t.Errorf("the answer decodes with its stations and not without them: %v", err)
			}
			return
		}
		if sortedErr == nil && len(sorted) != len(page.Systems) {
			t.Errorf("%d sort values for %d rows", len(sorted), len(page.Systems))
		}
		for i, s := range page.Systems {
			if s.Stations != nil {
				t.Errorf("row %d holds stations, which were not asked for", i)
			}
		}
		if stationsErr == nil {
			if len(withStations.Systems) != len(page.Systems) {
				t.Fatalf("%d rows with the stations, %d without", len(withStations.Systems), len(page.Systems))
			}
			for i, s := range withStations.Systems {
				for _, st := range s.Stations {
					if st.Class != classOf(st.Type) {
						t.Errorf("row %d: station %q of type %q has the class %q", i, st.Name, st.Type, st.Class)
					}
					if !slices.Contains(search.AllPadSizes(), st.LargestPad) {
						t.Errorf("row %d: station %q has the pad %q", i, st.Name, st.LargestPad)
					}
					for _, svc := range st.Services {
						if !slices.Contains(search.AllStationServices(), svc) {
							t.Errorf("row %d: station %q offers %q", i, st.Name, svc)
						}
					}
				}
				s.Stations = nil
				if !reflect.DeepEqual(s, page.Systems[i]) {
					t.Errorf("row %d differs, apart from its stations:\n%+v\n%+v", i, s, page.Systems[i])
				}
			}
		}
		if page.TotalIsCapped != (page.Total >= countCap) {
			t.Errorf("total %d, capped %t", page.Total, page.TotalIsCapped)
		}
		if page.Systems == nil {
			t.Error("rows are nil, not an empty list")
		}
		for _, s := range page.Systems {
			if s.Allegiance != "" && !slices.Contains(search.AllAllegiances(), s.Allegiance) {
				t.Errorf("allegiance %q", s.Allegiance)
			}
			if s.Security != "" && !slices.Contains(search.AllSecurities(), s.Security) {
				t.Errorf("security %q", s.Security)
			}
			if s.PowerState != "" && !slices.Contains(search.AllPowerStates(), s.PowerState) {
				t.Errorf("Power state %q", s.PowerState)
			}
			if s.GovernmentValue != "" && (!slices.Contains(search.AllSystemGovernments(), s.GovernmentValue) ||
				systemGovernmentNames[s.GovernmentValue] != s.Government) {
				t.Errorf("government %q beside the word %q", s.GovernmentValue, s.Government)
			}
			if s.PrimaryEconomyValue != "" && (!slices.Contains(search.AllEconomies(), s.PrimaryEconomyValue) ||
				economyNames[s.PrimaryEconomyValue] != s.PrimaryEconomy) {
				t.Errorf("primary economy %q beside the word %q", s.PrimaryEconomyValue, s.PrimaryEconomy)
			}
			if s.Powers != nil && len(s.Powers) == 0 {
				t.Error("Powers is an empty list, not nil")
			}
			if s.ConflictProgress != nil && len(s.ConflictProgress) == 0 {
				t.Error("ConflictProgress is an empty list, not nil")
			}
			if s.FactionsOmitted != 0 || s.PowersOmitted != 0 || s.ConflictProgressOmitted != 0 {
				t.Errorf("omitted counts %d, %d and %d; only the service trims", s.FactionsOmitted, s.PowersOmitted, s.ConflictProgressOmitted)
			}
			for _, f := range s.Factions {
				if f.ActiveStates != nil && len(f.ActiveStates) == 0 {
					t.Errorf("faction %q: active states are an empty list, not nil", f.Name)
				}
			}
		}
	})
}

// FuzzDecodeStars checks that no input makes the star decoder panic, that a
// failure is always a contract error, and that a decoded row only ever holds
// a kind of the domain's closed set, the one its subtype maps to, or none for
// a subtype the mapping lacks. Its seeds are the body search answers, the
// star answers among them: a star search is a body search, and its answers
// are kept in the same folder. It also reads what each row was sorted by, as
// FuzzDecodeBodies does.
func FuzzDecodeStars(f *testing.F) {
	for _, s := range seeds(f, replayDir, kindBodies) {
		for _, n := range orderSeeds(f, len(search.AllBodyOrders())) {
			f.Add(s.data, n)
		}
	}
	f.Fuzz(func(t *testing.T, data []byte, which uint8) {
		sorted, sortedErr := fuzzedBodySort(t, data, which)
		page, err := decodeStars(data)
		if err != nil {
			var ce *search.SourceContractError
			if !errors.As(err, &ce) {
				t.Fatalf("error %v (%T) is not a contract error", err, err)
			}
			if len(page.Stars) != 0 {
				t.Errorf("%d rows returned with the error", len(page.Stars))
			}
			return
		}
		if page.TotalIsCapped != (page.Total >= countCap) {
			t.Errorf("total %d, capped %t", page.Total, page.TotalIsCapped)
		}
		if page.Stars == nil {
			t.Error("rows are nil, not an empty list")
		}
		if sortedErr == nil && sorted != nil && len(sorted) != len(page.Stars) {
			t.Errorf("%d sort values for %d rows", len(sorted), len(page.Stars))
		}
		for _, s := range page.Stars {
			if s.Kind != "" && !slices.Contains(search.AllStarKinds(), s.Kind) {
				t.Errorf("kind %q", s.Kind)
			}
			if want := starKindsBySubtype[s.Subtype]; s.Kind != want {
				t.Errorf("kind %q for the subtype %q, want %q", s.Kind, s.Subtype, want)
			}
		}
	})
}

// FuzzDecodeValueList checks that no input makes the value-list decoder
// panic, for any list this package reads, and that a failure is always a
// contract error.
func FuzzDecodeValueList(f *testing.F) {
	for _, kind := range []string{kindFieldValues, kindBodyFieldValues, kindSystemFieldValues} {
		for _, s := range seeds(f, replayDir, kind) {
			for i := range listFields {
				f.Add(s.data, uint8(i))
			}
		}
	}
	f.Fuzz(func(t *testing.T, data []byte, which uint8) {
		field := listFields[int(which)%len(listFields)]
		values, err := decodeValueList(data, field)
		if err != nil {
			var ce *search.SourceContractError
			if !errors.As(err, &ce) {
				t.Fatalf("error %v (%T) is not a contract error", err, err)
			}
			return
		}
		if len(values) == 0 {
			t.Errorf("%s: no values and no error", field)
		}
		if field.numbers {
			for _, v := range values {
				if _, err := strconv.Atoi(v); err != nil {
					t.Errorf("%s: %q is not a whole number", field, v)
				}
			}
		}
	})
}

// FuzzDecodeSortableFields checks that no input makes the decoder of a list of
// sortable fields panic, that a failure is always a contract error with no
// fields, and that a list it returns holds some, each with a name. Its seeds are
// the recorded lists, which have a folder of their own.
func FuzzDecodeSortableFields(f *testing.F) {
	for _, s := range seeds(f, replayDir, kindSortableFields) {
		f.Add(s.data)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		fields, err := decodeSortableFields(data)
		if err != nil {
			var ce *search.SourceContractError
			if !errors.As(err, &ce) {
				t.Fatalf("error %v (%T) is not a contract error", err, err)
			}
			if fields != nil {
				t.Errorf("%d fields returned with the error", len(fields))
			}
			return
		}
		if len(fields) == 0 || slices.Contains(fields, "") {
			t.Errorf("fields = %q, want some, each with a name", fields)
		}
	})
}

// FuzzDecodeStationNames checks that no input makes the station name lookup's
// decoder panic, and that a failure is always a contract error with no names.
// Its seeds are the recorded lookups, which have a folder of their own.
func FuzzDecodeStationNames(f *testing.F) {
	for _, s := range seeds(f, replayDir, kindStationNames) {
		f.Add(s.data)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		names, err := decodeStationNames(data)
		if err != nil {
			var ce *search.SourceContractError
			if !errors.As(err, &ce) {
				t.Fatalf("error %v (%T) is not a contract error", err, err)
			}
			if names != nil {
				t.Errorf("%d names returned with the error", len(names))
			}
		}
	})
}

// FuzzDecodeFactionNames checks that no input makes the faction name
// lookup's decoder panic, and that a failure is always a contract error with
// no names. Its seeds are the recorded lookups, which have a folder of their
// own.
func FuzzDecodeFactionNames(f *testing.F) {
	for _, s := range seeds(f, replayDir, kindFactionNames) {
		f.Add(s.data)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		names, err := decodeFactionNames(data)
		if err != nil {
			var ce *search.SourceContractError
			if !errors.As(err, &ce) {
				t.Fatalf("error %v (%T) is not a contract error", err, err)
			}
			if names != nil {
				t.Errorf("%d names returned with the error", len(names))
			}
		}
	})
}

// FuzzDecodeBodyNames checks that no input makes the body name lookup's
// decoder panic, that a failure is always a contract error with no bodies,
// and that every body it returns has a name and an id. Its seeds are the
// recorded lookups, which have a folder of their own.
func FuzzDecodeBodyNames(f *testing.F) {
	for _, s := range seeds(f, replayDir, kindBodyNames) {
		f.Add(s.data)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		bodies, err := decodeBodyNames(data)
		if err != nil {
			var ce *search.SourceContractError
			if !errors.As(err, &ce) {
				t.Fatalf("error %v (%T) is not a contract error", err, err)
			}
			if bodies != nil {
				t.Errorf("%d bodies returned with the error", len(bodies))
			}
		}
		for _, b := range bodies {
			if b.ID == 0 || b.Name == "" {
				t.Errorf("a body with no id or no name: %+v", b)
			}
		}
	})
}

// FuzzDecodeRoutePlot checks that no input makes the decoder of a plot's
// answer panic, that a failure is always a contract error with nothing beside
// it, and that a plot is in a state of the domain's: a found one with stops,
// each of a named system, the settings of its echo of the domain's sets, and
// one without a route, or still running, with no stop and no time it ended.
// Its seeds are the recorded answers, which have a folder of their own.
func FuzzDecodeRoutePlot(f *testing.F) {
	for _, s := range seeds(f, replayDir, kindRoutePlots) {
		f.Add(s.data)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		p, err := decodeRoutePlot(data)
		if err != nil {
			var ce *search.SourceContractError
			if !errors.As(err, &ce) {
				t.Fatalf("error %v (%T) is not a contract error", err, err)
			}
			if !reflect.DeepEqual(p, search.RoutePlot{}) {
				t.Errorf("%+v returned with the error", p)
			}
			return
		}
		switch p.State {
		case search.PlotRunning, search.PlotNoRoute:
			if p.Stops != nil || !p.EndedAt.IsZero() {
				t.Errorf("a plot that is %s has %d stops and ended at %v", p.State, len(p.Stops), p.EndedAt)
			}
			return
		case search.PlotFound:
		default:
			t.Fatalf("state %q", p.State)
		}
		if len(p.Stops) == 0 {
			t.Error("a found route has no stops")
		}
		for i, s := range p.Stops {
			if s.System.ID == 0 || s.System.Name == "" || s.Scoopable == nil {
				t.Errorf("stop %d is not whole: %+v", i, s)
			}
		}
		set := p.Request.Settings
		if p.Request.From.ID == 0 || p.Request.To.ID == 0 ||
			!slices.Contains(search.AllRouteStyles(), set.Style) || !slices.Contains(search.AllFSDInjections(), set.Injections) ||
			(set.Injections == search.InjectionsNone) != (set.InjectionGrade == "") {
			t.Errorf("the echo is not whole: %+v", p.Request)
		}
	})
}

// TestFuzzSeedsComeFromFixtures checks that the fuzz targets' seeds are the
// recorded answers: every answer the manifest serves is in the folder of its
// kind, so it is a seed, and a file added to a folder becomes a seed with no
// change to the code.
func TestFuzzSeedsComeFromFixtures(t *testing.T) {
	t.Run("ManifestAnswersAreSeeds", func(t *testing.T) {
		var m struct {
			Routes []spanshtest.Route `json:"routes"`
		}
		if err := json.Unmarshal(readFile(t, spanshtest.ManifestName), &m); err != nil {
			t.Fatal(err)
		}
		byKind := map[string][]string{}
		for _, kind := range []string{kindStations, kindFieldValues, kindStationNames, kindBodies, kindBodyFieldValues,
			kindBodyNames, kindSystemLookup, kindSystemSearch, kindSystemFieldValues, kindFactionNames,
			kindSortableFields, kindRouteStarts, kindRoutePlots, kindErrors} {
			for _, s := range seeds(t, replayDir, kind) {
				byKind[kind] = append(byKind[kind], s.name)
			}
		}
		for _, kind := range []string{kindStations, kindFieldValues, kindStationNames, kindBodies, kindBodyFieldValues,
			kindBodyNames, kindSystemSearch, kindSystemFieldValues, kindFactionNames, kindSortableFields, kindRoutePlots} {
			if len(byKind[kind]) == 0 {
				t.Errorf("no %s seeds", kind)
			}
		}
		for _, r := range m.Routes {
			for _, a := range r.Answers {
				if a.File == "" {
					continue
				}
				kind := answerKind(r, a)
				if !slices.Contains(byKind[kind], a.File) {
					t.Errorf("%s %s answers with %s, which is not in responses/%s", r.Method, r.Path, a.File, kind)
				}
			}
		}
	})
	t.Run("HandEditedAnswersAreSeeds", func(t *testing.T) {
		var names []string
		for _, s := range seeds(t, replayDir, kindStations) {
			names = append(names, s.name)
		}
		for _, f := range []string{"large_market_id.json", "no_results_key.json", "services_filter_ignored.json", "unknown_sort_unordered.json", "no_pad_counts.json", "market_window_ignored.json", "modules_class_and_rating_ignored.json", "rare_goods_filter_ignored.json", "carrier_docking_access.json"} {
			if !slices.Contains(names, "responses/stations/"+f) {
				t.Errorf("%s is not a seed", f)
			}
		}
		// The answer no golden request gets is a seed too.
		var bodies []string
		for _, s := range seeds(t, replayDir, kindBodies) {
			bodies = append(bodies, s.name)
		}
		for _, f := range []string{"materials_filter_ignored.json", "stars_subtype_filter_ignored.json",
			"planets_in_star_answer.json", "stars_unknown_subtype.json",
			"volcanism_filter_ignored.json", "atmosphere_filter_ignored.json",
			"system_power_state_filter_ignored.json", "system_controlling_power_filter_ignored.json",
			"genera_filter_ignored.json"} {
			if !slices.Contains(bodies, "responses/bodies/"+f) {
				t.Errorf("%s is not a seed", f)
			}
		}
		// So is the faction name lookup written by hand.
		var factions []string
		for _, s := range seeds(t, replayDir, kindFactionNames) {
			factions = append(factions, s.name)
		}
		if !slices.Contains(factions, "responses/faction_names/example_spellings.json") {
			t.Error("example_spellings.json is not a seed")
		}
		// So are the system answers no golden request gets.
		var systems []string
		for _, s := range seeds(t, replayDir, kindSystemSearch) {
			systems = append(systems, s.name)
		}
		for _, f := range []string{"allegiance_filter_ignored.json", "junk_security.json", "unoccupied.json", "empty_system.json"} {
			if !slices.Contains(systems, "responses/system_search/"+f) {
				t.Errorf("%s is not a seed", f)
			}
		}
	})
	t.Run("AddedFileBecomesSeed", func(t *testing.T) {
		set := t.TempDir()
		dir := path.Join(set, "responses", kindStations)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"added_later.json", "notes.txt"} {
			if err := os.WriteFile(path.Join(dir, name), []byte(`{"count":0}`), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		got := seeds(t, set, kindStations)
		if len(got) != 1 || got[0].name != "responses/stations/added_later.json" {
			t.Errorf("seeds = %v, want only the added .json file", got)
		}
	})
}

// answerKind is the folder an answer belongs in: an error status in errors;
// otherwise the kind of request it answers.
func answerKind(r spanshtest.Route, a spanshtest.Answer) string {
	switch {
	case a.Status >= 300:
		return kindErrors
	case r.Path == stationSearchPath:
		return kindStations
	case r.Path == stationNameLookupPath:
		// It sits among the station value lists but answers in its own way.
		return kindStationNames
	case strings.HasPrefix(r.Path, stationFieldValuesPath):
		return kindFieldValues
	case r.Path == bodySearchPath:
		return kindBodies
	case r.Path == bodyNameLookupPath:
		// It sits among the body value lists but answers in its own way.
		return kindBodyNames
	case strings.HasPrefix(r.Path, bodyFieldValuesPath):
		return kindBodyFieldValues
	case r.Path == systemLookupPath:
		return kindSystemLookup
	case r.Path == systemSearchPath:
		return kindSystemSearch
	case r.Path == factionNameLookupPath:
		// It sits among the system value lists but answers in its own way.
		return kindFactionNames
	case strings.HasPrefix(r.Path, systemFieldValuesPath):
		return kindSystemFieldValues
	case r.Path == sortableSystems.path, r.Path == sortableStations.path, r.Path == sortableBodies.path:
		return kindSortableFields
	case r.Path == routeStartPath:
		return kindRouteStarts
	case strings.HasPrefix(r.Path, plotResultsPath):
		return kindRoutePlots
	default:
		return "unknown"
	}
}
