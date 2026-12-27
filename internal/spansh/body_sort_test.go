package spansh

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
)

// The tests of this file cover the orders of a body and a star search: the keys
// each sends, what each reads from a row, and the recorded sorted searches.

// bodiesBy and starsBy are an order of a body and of a star search.
func bodiesBy(by search.BodyOrder, d search.SortDirection, name string) search.SortOrder[search.BodyOrder] {
	return search.SortOrder[search.BodyOrder]{By: by, Direction: d, Name: name}
}

func starsBy(by search.StarOrder, d search.SortDirection, name string) search.SortOrder[search.StarOrder] {
	return search.SortOrder[search.StarOrder]{By: by, Direction: d, Name: name}
}

// miningLocation is the kind of surface signal the signal filter does not know.
const miningLocation = "Planetary Mining Location"

// sortedBodyCase is one recorded body search by an order. Its golden body and
// answer are requests/bodies/<golden>.json and responses/bodies/<golden>.json.
type sortedBodyCase struct {
	golden string // the subtest's name too
	query  search.BodyQuery
	want   []search.SortValue // of the rows kept
}

// bodiesFromSol is a body search within maxLY of Sol in an order.
func bodiesFromSol(maxLY float64, limit int, order search.SortOrder[search.BodyOrder]) search.BodyQuery {
	return search.BodyQuery{ReferenceSystem: "Sol", MaxDistanceLY: maxLY, Limit: limit, Sort: order}
}

// painiteStars is the recorded star search by an order, and painiteStarsGolden
// names its golden body and answer.
const painiteStarsGolden = "stars_sorted_by_ring_hotspots"

func painiteStars() search.StarQuery {
	return search.StarQuery{ReferenceSystem: "Sol", MaxDistanceLY: 100, Limit: 3,
		Sort: starsBy(search.StarOrderRingHotspots, search.SortDescending, "painite")}
}

// painiteStarsWant is what its rows were sorted by.
var painiteStarsWant = numbers(7, 6, 5)

// sortedBodyCases are the recorded body searches by an order: by a figure of
// several rings, by a share, whose second and third row stand the wrong way
// round on the figures shown, and by a count of a named entry.
var sortedBodyCases = []sortedBodyCase{
	{"sorted_by_ring_outer_radius", bodiesFromSol(30, 3, bodiesBy(search.BodyOrderRingOuterRadius, search.SortDescending, "")),
		numbers(8960000, 5138200, 3043200)},
	{"sorted_by_atmosphere_percent", bodiesFromSol(150, 25, bodiesBy(search.BodyOrderAtmospherePercent, search.SortAscending, "carbon dioxide")),
		numbers(0.060095, 0.060425, 0.060387)},
	{"sorted_by_signals_of_kind", bodiesFromSol(100, 3, bodiesBy(search.BodyOrderSignalsOfKind, search.SortDescending, "planetary mining location")),
		numbers(35, 35, 35)},
}

// recordedBody is one row of a recorded body or star answer.
type recordedBody struct {
	answer string // responses/bodies/<answer>.json
	row    int
}

// The recorded rows the orders are read from: a gas giant with two rings, two
// planets with an atmosphere, a landable body with surface signals, Sol, whose
// record holds a belt, and a brown dwarf with two rings of hotspots.
var (
	ringedGiant   = recordedBody{"sorted_by_ring_outer_radius", 0}
	terraforming  = recordedBody{"sorted_by_atmosphere_percent", 0}
	argonWorld    = recordedBody{"sorted_by_atmosphere_percent", 1}
	silicateWorld = recordedBody{"sorted_by_atmosphere_percent", 2}
	minedWorld    = recordedBody{"sorted_by_signals_of_kind", 0}
	solRecord     = recordedBody{"stars_any", 0}
	brownDwarf    = recordedBody{painiteStarsGolden, 1}
)

// json returns the row as Spansh sent it.
func (r recordedBody) json(t *testing.T) string {
	t.Helper()
	var answer struct {
		Results []json.RawMessage `json:"results"`
	}
	if err := json.Unmarshal(readFile(t, "responses/bodies/"+r.answer+".json"), &answer); err != nil {
		t.Fatal(err)
	}
	return string(answer.Results[r.row])
}

// bodySortCase is what one order is at Spansh and what it reads from a recorded
// row, written out here apart from the adapter's own table.
type bodySortCase struct {
	field string // Spansh's, as measured
	name  string // the name the order is given, if it takes one, in Spansh's spelling
	from  recordedBody
	d     search.SortDirection
	want  search.SortValue
}

const up, down = search.SortAscending, search.SortDescending

// num, word and at are the sort values a case is written with.
func num(v float64) search.SortValue { return search.SortNumber(v) }
func word(w string) search.SortValue { return search.SortWord(w) }
func at(text string) search.SortValue {
	when, err := time.Parse(time.RFC3339, text)
	if err != nil {
		panic(err)
	}
	return search.SortTime(when)
}

// measuredBodySorts is every order of a body search but distance.
var measuredBodySorts = map[search.BodyOrder]bodySortCase{
	"age_million_years":          {"age", "", solRecord, up, num(4792)},
	"arg_of_periapsis_deg":       {"arg_of_periapsis", "", ringedGiant, up, num(323.694358)},
	"arrival_ls":                 {"distance_to_arrival", "", ringedGiant, up, num(2481.817017)},
	"ascending_node_deg":         {"ascending_node", "", ringedGiant, up, num(9.544926)},
	"atmosphere":                 {"atmosphere", "", argonWorld, up, word("Thin Argon")},
	"atmosphere_percent":         {"atmosphere_composition", "Argon", argonWorld, up, num(99.939575)},
	"axis_tilt_deg":              {"axis_tilt", "", solRecord, up, num(-12.583012617765576)},
	"belt_inner_radius_km":       {"belts_inner_radius", "", solRecord, up, num(308170000)},
	"belt_outer_radius_km":       {"belts_outer_radius", "", solRecord, up, num(489190000)},
	"earth_masses":               {"earth_masses", "", ringedGiant, up, num(98.843849)},
	"estimated_mapping_value_cr": {"estimated_mapping_value", "", ringedGiant, up, num(17353)},
	"estimated_scan_value_cr":    {"estimated_scan_value", "", ringedGiant, up, num(4004)},
	"gravity_g":                  {"gravity", "", ringedGiant, up, num(2.29142122973386)},
	"landmark_value_cr":          {"landmark_value", "", minedWorld, up, num(0)},
	"luminosity_class":           {"luminosity_class", "", solRecord, up, word("V")},
	"material_percent":           {"materials", "Iron", minedWorld, up, num(21.134958)},
	"mean_anomaly_deg":           {"mean_anomaly", "", ringedGiant, up, num(148.933369)},
	"name":                       {"name", "", ringedGiant, up, word("Luyten 347-14 8")},
	"orbital_eccentricity":       {"orbital_eccentricity", "", ringedGiant, up, num(0.000689)},
	"orbital_inclination_deg":    {"orbital_inclination", "", ringedGiant, up, num(0.304718)},
	"orbital_period_days":        {"orbital_period", "", ringedGiant, up, num(6071.2554388576)},
	"orbital_synchronicity_days": {"orbital_synchronicity", "", ringedGiant, up, num(6068.46002476223)},
	"radius_km":                  {"radius", "", ringedGiant, up, num(41870.58)},
	"reserve_level":              {"reserve_level", "", ringedGiant, up, word("Depleted")},
	"ring_hotspots":              {"ring_signal", "Void Opal", ringedGiant, down, num(1)},
	"ring_inner_radius_km":       {"rings_inner_radius", "", ringedGiant, up, num(69086)},
	"ring_outer_radius_km":       {"rings_outer_radius", "", ringedGiant, down, num(8960000)},
	"rotational_period_days":     {"rotational_period", "", ringedGiant, up, num(2.79541409537037)},
	"semi_major_axis_au":         {"semi_major_axis", "", ringedGiant, up, num(4.97059861459161)},
	"signal_count":               {"signal_count", "", minedWorld, up, num(41)},
	"signals_of_kind":            {"signal", miningLocation, minedWorld, up, num(35)},
	"signals_updated_at":         {"signals_updated_at", "", minedWorld, up, at("2026-10-04T14:17:00Z")},
	"solar_masses":               {"solar_masses", "", brownDwarf, up, num(0.015625)},
	"solar_radius":               {"solar_radius", "", solRecord, up, num(0.999999953989935)},
	"solid_percent":              {"solid_composition", "Rock", minedWorld, up, num(66.6361)},
	"spectral_class":             {"spectral_class", "", solRecord, up, word("G2")},
	"subtype":                    {"subtype", "", ringedGiant, up, word("Class I gas giant")},
	"surface_pressure_atm":       {"surface_pressure", "", argonWorld, up, num(0.0607591550653837)},
	"surface_temperature_k":      {"surface_temperature", "", ringedGiant, up, num(59.56197)},
	"system":                     {"system_name", "", ringedGiant, up, word("Luyten 347-14")},
	"system_controlling_power":   {"system_controlling_power", "", ringedGiant, up, word("Yuri Grom")},
	"system_power_state":         {"system_power_state", "", ringedGiant, up, word("Exploited")},
	"system_region":              {"system_region", "", ringedGiant, up, word("Inner Orion Spur")},
	"system_x_ly":                {"system_x", "", ringedGiant, up, num(2.21875)},
	"system_y_ly":                {"system_y", "", ringedGiant, up, num(-7.53125)},
	"system_z_ly":                {"system_z", "", ringedGiant, up, num(16.8125)},
	"terraforming_state":         {"terraforming_state", "", terraforming, up, word("Terraforming")},
	"type":                       {"type", "", ringedGiant, up, word("Planet")},
	"updated_at":                 {"updated_at", "", ringedGiant, up, at("2026-11-29T19:15:57Z")},
	"volcanism":                  {"volcanism_type", "", silicateWorld, up, word("Major Silicate Vapour Geysers")},
}

// measuredStarSorts is every order of a star search but distance.
var measuredStarSorts = map[search.StarOrder]bodySortCase{
	"age_million_years":          {"age", "", brownDwarf, up, num(7432)},
	"arg_of_periapsis_deg":       {"arg_of_periapsis", "", brownDwarf, up, num(98.468221)},
	"arrival_ls":                 {"distance_to_arrival", "", brownDwarf, up, num(3371.61256)},
	"ascending_node_deg":         {"ascending_node", "", brownDwarf, up, num(-101.426445)},
	"axis_tilt_deg":              {"axis_tilt", "", brownDwarf, up, num(-87.38437164547993)},
	"belt_inner_radius_km":       {"belts_inner_radius", "", solRecord, up, num(308170000)},
	"belt_outer_radius_km":       {"belts_outer_radius", "", solRecord, up, num(489190000)},
	"estimated_mapping_value_cr": {"estimated_mapping_value", "", solRecord, up, num(1218)},
	"estimated_scan_value_cr":    {"estimated_scan_value", "", brownDwarf, up, num(1200)},
	"luminosity_class":           {"luminosity_class", "", brownDwarf, up, word("V")},
	"mean_anomaly_deg":           {"mean_anomaly", "", brownDwarf, up, num(145.557703)},
	"name":                       {"name", "", brownDwarf, up, word("Tetrian 8")},
	"orbital_eccentricity":       {"orbital_eccentricity", "", brownDwarf, up, num(0.004255)},
	"orbital_inclination_deg":    {"orbital_inclination", "", brownDwarf, up, num(2.738727)},
	"orbital_period_days":        {"orbital_period", "", brownDwarf, up, num(5406.2709764198)},
	"orbital_synchronicity_days": {"orbital_synchronicity", "", brownDwarf, up, num(5406.10267160545)},
	"ring_hotspots":              {"ring_signal", "Painite", brownDwarf, down, num(6)},
	"ring_inner_radius_km":       {"rings_inner_radius", "", brownDwarf, up, num(93472)},
	"ring_outer_radius_km":       {"rings_outer_radius", "", brownDwarf, down, num(641180)},
	"rotational_period_days":     {"rotational_period", "", solRecord, up, num(2.58327451196759)},
	"semi_major_axis_au":         {"semi_major_axis", "", brownDwarf, up, num(6.73300861681017)},
	"solar_masses":               {"solar_masses", "", brownDwarf, up, num(0.015625)},
	"solar_radius":               {"solar_radius", "", brownDwarf, up, num(0.081451410496046)},
	"spectral_class":             {"spectral_class", "", brownDwarf, up, word("Y4")},
	"subtype":                    {"subtype", "", brownDwarf, up, word("Y (Brown dwarf) Star")},
	"surface_temperature_k":      {"surface_temperature", "", solRecord, up, num(5778)},
	"system":                     {"system_name", "", brownDwarf, up, word("Tetrian")},
	"system_controlling_power":   {"system_controlling_power", "", brownDwarf, up, word("A. Lavigny-Duval")},
	"system_power_state":         {"system_power_state", "", solRecord, up, word("Stronghold")},
	"system_region":              {"system_region", "", brownDwarf, up, word("Inner Orion Spur")},
	"system_x_ly":                {"system_x", "", brownDwarf, up, num(63.125)},
	"system_y_ly":                {"system_y", "", brownDwarf, up, num(-50.28125)},
	"system_z_ly":                {"system_z", "", brownDwarf, up, num(38.21875)},
	"updated_at":                 {"updated_at", "", brownDwarf, up, at("2026-12-01T15:32:45Z")},
}

// bodiesAnswering and starsAnswering are answering for one search.
func bodiesAnswering(t *testing.T, q search.BodyQuery, answer []byte) replay {
	t.Helper()
	req, _, err := seededClient(t).bodySearch(context.Background(), servicedBody(t, q))
	if err != nil {
		t.Fatal(err)
	}
	return answering(t, bodySearchPath, req, answer, nil)
}

func starsAnswering(t *testing.T, q search.StarQuery, answer []byte) replay {
	t.Helper()
	req, err := seededClient(t).starSearch(context.Background(), servicedStar(t, q))
	if err != nil {
		t.Fatal(err)
	}
	return answering(t, bodySearchPath, req, answer, nil)
}

// bodyValue returns what the adapter says row, the one row of an answer to a
// body search in the order o, was sorted by, before the domain checks it.
func bodyValue(t *testing.T, o search.SortOrder[search.BodyOrder], row string) (search.SortValue, error) {
	t.Helper()
	q := search.BodyQuery{ReferenceSystem: "Sol", Sort: o}
	page, err := bodiesAnswering(t, q, oneRow(row)).client.Bodies(context.Background(), servicedBody(t, q))
	if err != nil {
		if len(page.Bodies) != 0 {
			t.Errorf("%d rows returned with the error", len(page.Bodies))
		}
		return search.SortValue{}, err
	}
	if len(page.Bodies) != 1 {
		t.Fatalf("%d rows, want 1", len(page.Bodies))
	}
	return page.Bodies[0].SortValue, nil
}

// starValue is bodyValue for a star search.
func starValue(t *testing.T, o search.SortOrder[search.StarOrder], row string) (search.SortValue, error) {
	t.Helper()
	q := search.StarQuery{ReferenceSystem: "Sol", Sort: o}
	page, err := starsAnswering(t, q, oneRow(row)).client.Stars(context.Background(), servicedStar(t, q))
	if err != nil {
		if len(page.Stars) != 0 {
			t.Errorf("%d rows returned with the error", len(page.Stars))
		}
		return search.SortValue{}, err
	}
	if len(page.Stars) != 1 {
		t.Fatalf("%d rows, want 1", len(page.Stars))
	}
	return page.Stars[0].SortValue, nil
}

// sortKeysJSON is the sort of a request as contract 2 of the orders has it.
func (c bodySortCase) sortKeysJSON(d search.SortDirection) string {
	direction := map[search.SortDirection]string{up: "asc", down: "desc"}[d]
	key := `{"direction":"` + direction + `"}`
	if c.name != "" {
		key = `[{"name":"` + c.name + `","direction":"` + direction + `"}]`
	}
	return `[{"` + c.field + `":` + key + `},{"distance":{"direction":"asc"}}]`
}

// check checks the keys both directions send, that the field stands in the
// recorded list, and what the order reads from its row.
func (c bodySortCase) check(t *testing.T, sort func(search.SortDirection) json.RawMessage, value func(row string) (search.SortValue, error)) {
	t.Helper()
	if !slices.Contains(recordedSortableFields(t, sortableBodies), c.field) {
		t.Errorf("Spansh's list does not hold %q", c.field)
	}
	for _, d := range search.AllSortDirections() {
		sameJSON(t, sort(d), c.sortKeysJSON(d))
	}
	got, err := value(c.from.json(t))
	if err != nil {
		t.Fatal(err)
	}
	if got != c.want || c.want.IsNone() {
		t.Errorf("the row was sorted by %s, want %s, and a value", got, c.want)
	}
}

// TestBodySortOrders checks every order of a body search but distance: the
// request's sort and the value read from a recorded row.
func TestBodySortOrders(t *testing.T) {
	orders := search.AllBodyOrders()[1:]
	if len(orders) != 50 || len(measuredBodySorts) != 50 {
		t.Errorf("%d orders and %d measured, want 50 of each", len(orders), len(measuredBodySorts))
	}
	for _, by := range orders {
		t.Run(string(by), func(t *testing.T) {
			c := measuredBodySorts[by]
			c.check(t, func(d search.SortDirection) json.RawMessage {
				b := buildBody(t, search.BodyQuery{ReferenceSystem: "Sol", Sort: bodiesBy(by, d, c.name)})
				b.onlyFilters(t)
				return b.Sort
			}, func(row string) (search.SortValue, error) { return bodyValue(t, bodiesBy(by, c.d, c.name), row) })
		})
	}
}

// TestStarSortOrders is TestBodySortOrders for a star search.
func TestStarSortOrders(t *testing.T) {
	orders := search.AllStarOrders()[1:]
	if len(orders) != 34 || len(measuredStarSorts) != 34 {
		t.Errorf("%d orders and %d measured, want 34 of each", len(orders), len(measuredStarSorts))
	}
	for _, by := range orders {
		t.Run(string(by), func(t *testing.T) {
			c := measuredStarSorts[by]
			c.check(t, func(d search.SortDirection) json.RawMessage {
				b := buildStar(t, search.StarQuery{ReferenceSystem: "Sol", Sort: starsBy(by, d, c.name)})
				b.onlyFilters(t, "type")
				return b.Sort
			}, func(row string) (search.SortValue, error) { return starValue(t, starsBy(by, c.d, c.name), row) })
		})
	}
}

// TestBodySortValues checks what is and is not a value of a row, which of
// several entries gives it, and its unit.
func TestBodySortValues(t *testing.T) {
	none := search.SortValue{}
	painite := func(d search.SortDirection) search.SortOrder[search.BodyOrder] {
		return bodiesBy(search.BodyOrderRingHotspots, d, "Painite")
	}
	by := func(o search.BodyOrder) search.SortOrder[search.BodyOrder] { return bodiesBy(o, up, "") }
	const twoRings = `{"rings":[{"inner_radius":92000000,"outer_radius":117500000},{"inner_radius":74500000,"outer_radius":91000000},{"name":"No radius"}]}`
	const threeRings = `{"rings":[{"signals":[{"name":"Painite","count":3},{"name":"Platinum","count":9}]},{"signals":[{"name":"Painite","count":1}]},{"signals":[{"name":"Platinum","count":4}]},{}]}`
	for _, c := range []struct {
		name  string
		order search.SortOrder[search.BodyOrder]
		row   string
		want  search.SortValue
	}{
		// The domain's row holds 0 and an empty word for these.
		{"no_gravity_of_a_star", by(search.BodyOrderGravity), solRecord.json(t), none},
		{"no_volcanism_of_a_star", by(search.BodyOrderVolcanism), solRecord.json(t), none},
		{"no_polonium_among_other_materials", bodiesBy(search.BodyOrderMaterialPercent, down, "Polonium"), minedWorld.json(t), none},
		{"rings_with_other_minerals", painite(down), ringedGiant.json(t), none},
		{"rings_without_signals", painite(down), recordedBody{"sorted_by_ring_outer_radius", 2}.json(t), none},
		{"an_empty_belts", by(search.BodyOrderBeltInnerRadius), `{"belts":[]}`, none},
		{"a_field_that_is_null", by(search.BodyOrderEarthMasses), `{"earth_masses":null}`, none},
		{"a_list_that_is_null", bodiesBy(search.BodyOrderSolidPercent, up, "Rock"), `{"solid_composition":null}`, none},
		{"an_empty_word", by(search.BodyOrderReserveLevel), `{"reserve_level":""}`, none},
		{"rings_without_radii", by(search.BodyOrderRingOuterRadius), `{"rings":[{"name":"A Ring"},{"outer_radius":null}]}`, none},
		{"an_entry_without_its_share", bodiesBy(search.BodyOrderMaterialPercent, up, "Iron"), `{"materials":[{"name":"Iron"},{"share":3},{"name":null,"share":3}]}`, none},

		{"a_landmark_value_of_0", by(search.BodyOrderLandmarkValue), minedWorld.json(t), num(0)},
		{"a_surface_pressure_of_0", by(search.BodyOrderSurfacePressure), minedWorld.json(t), num(0)},
		{"a_share_of_0", bodiesBy(search.BodyOrderSolidPercent, up, "Ice"), minedWorld.json(t), num(0)},

		{"the_lowest_inner_radius_ascending", bodiesBy(search.BodyOrderRingInnerRadius, up, ""), twoRings, num(74500)},
		{"the_highest_inner_radius_descending", bodiesBy(search.BodyOrderRingInnerRadius, down, ""), twoRings, num(92000)},
		{"the_fewest_hotspots_ascending", painite(up), threeRings, num(1)},
		{"the_most_hotspots_descending", painite(down), threeRings, num(3)},
		{"entries_of_one_name_ascending", bodiesBy(search.BodyOrderSignalsOfKind, up, "Human"), `{"signals":[{"name":"Human","count":4},{"name":"Human","count":2}]}`, num(2)},
		{"entries_of_one_name_descending", bodiesBy(search.BodyOrderSignalsOfKind, down, "Human"), `{"signals":[{"name":"Human","count":2},{"name":"Human","count":4}]}`, num(4)},

		{"an_impossible_share", bodiesBy(search.BodyOrderSolidPercent, down, "Rock"), `{"solid_composition":[{"name":"Rock","share":651.59}]}`, num(651.59)},
		// The word is Spansh's, where the row holds the domain's.
		{"spanshs_own_power_state", by(search.BodyOrderSystemPowerState), `{"system_power_state":"Stronghold"}`, word("Stronghold")},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := bodyValue(t, c.order, c.row)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("sorted by %s, want %s", got, c.want)
			}
		})
	}
	for text, want := range map[string]float64{"0.5": 28.65, "-0.219615": -12.58} {
		t.Run("a_tilt_of_"+text, func(t *testing.T) {
			got, err := bodyValue(t, by(search.BodyOrderAxisTilt), `{"axis_tilt":`+text+`}`)
			if err != nil {
				t.Fatal(err)
			}
			if v, ok := got.Number(); !ok || math.Abs(v-want) > 0.01 {
				t.Errorf("sorted by %s, want %g degrees", got, want)
			}
		})
	}
	t.Run("distance_reads_none", func(t *testing.T) {
		got, err := bodyValue(t, bodiesBy(search.BodyOrderDistance, down, ""), minedWorld.json(t))
		if err != nil || !got.IsNone() {
			t.Errorf("value = %s, %v; want none", got, err)
		}
	})
}

// TestBodySortKeyOfAnotherType checks that a key Spansh writes as another type
// fails the search sorted by it, naming the row, and, when only sorting needs
// the key, no other.
func TestBodySortKeyOfAnotherType(t *testing.T) {
	iron := bodiesBy(search.BodyOrderMaterialPercent, up, "Iron")
	for _, c := range []struct {
		name   string
		order  search.SortOrder[search.BodyOrder]
		row    string
		detail string // empty when the search must not fail
	}{
		{"rings_that_are_a_text", bodiesBy(search.BodyOrderRingInnerRadius, up, ""), `{"rings":"many"}`, "the rings of row 0"},
		{"rings_that_are_a_text_by_hotspots", bodiesBy(search.BodyOrderRingHotspots, up, "Painite"), `{"rings":"many"}`, "the rings of row 0"},
		{"a_radius_that_is_a_text", bodiesBy(search.BodyOrderBeltOuterRadius, up, ""), `{"belts":[{"outer_radius":"wide"}]}`, "the belts of row 0"},
		{"hotspots_that_are_a_text", bodiesBy(search.BodyOrderRingHotspots, up, "Painite"), `{"rings":[{"signals":"many"}]}`, "the rings of row 0"},
		{"materials_that_are_a_text", iron, `{"materials":"many"}`, "the materials of row 0"},
		{"a_material_whose_name_is_a_number", iron, `{"materials":[{"name":7,"share":1}]}`, "the materials of row 0"},
		{"a_share_that_is_a_text", iron, `{"materials":[{"name":"Iron","share":"1"}]}`, "the materials of row 0"},
		{"a_tilt_that_is_a_text", bodiesBy(search.BodyOrderAxisTilt, up, ""), `{"axis_tilt":"0.5"}`, "the axis_tilt of row 0"},

		{"belts_that_are_a_text_by_name", bodiesBy(search.BodyOrderName, up, ""), `{"name":"A","belts":"many","axis_tilt":"0.5"}`, ""},
		{"belts_that_are_a_text_with_no_order", bodiesBy("", "", ""), `{"name":"A","belts":"many","axis_tilt":"0.5"}`, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := bodyValue(t, c.order, c.row)
			if c.detail == "" {
				if err != nil {
					t.Error(err)
				}
				return
			}
			wantDetail(t, asContract(t, err), c.detail)
		})
	}
	t.Run("rings_of_a_star_that_are_a_text", func(t *testing.T) {
		_, err := starValue(t, starsBy(search.StarOrderRingInnerRadius, up, ""), `{"type":"Star","rings":"many"}`)
		wantDetail(t, asContract(t, err), "the rings of row 0")
	})
}

// TestBodySortableFieldsList checks when Spansh's list of the bodies' sortable
// fields is asked for, that both searches share it, and that a field it lacks is
// never sent.
func TestBodySortableFieldsList(t *testing.T) {
	ctx := context.Background()
	painite := bodiesFromSol(100, 3, bodiesBy(search.BodyOrderRingHotspots, search.SortDescending, "Painite"))
	wantSent := func(t *testing.T, r replay, lists, searches int) {
		t.Helper()
		if l, s := r.srv.RequestsTo(sortableBodies.path), r.srv.RequestsTo(bodySearchPath); l != lists || s != searches {
			t.Errorf("%d requests for the list and %d searches, want %d and %d", l, s, lists, searches)
		}
	}
	without := func(t *testing.T, field string) replay {
		t.Helper()
		r := newReplay(t)
		fields := recordedSortableFields(t, sortableBodies)
		left := slices.DeleteFunc(slices.Clone(fields), func(f string) bool { return f == field })
		if len(left) != len(fields)-1 {
			t.Fatalf("%d of %d fields left, want one gone", len(left), len(fields))
		}
		if _, err := r.client.sortables.get(ctx, sortableBodies.path, func(context.Context) ([]string, error) { return left, nil }); err != nil {
			t.Fatal(err)
		}
		return r
	}
	for name, run := range map[string]func(r replay) (int, error){
		"bodies": func(r replay) (int, error) { p, err := r.svc.Bodies(ctx, painite); return len(p.Bodies), err },
		"stars":  func(r replay) (int, error) { p, err := r.svc.Stars(ctx, painiteStars()); return len(p.Stars), err },
	} {
		t.Run("a_field_the_list_lacks/"+name, func(t *testing.T) {
			r := without(t, "ring_signal")
			rows, err := run(r)
			var gone *search.SourceOrderMissingError
			if !errors.As(err, &gone) {
				t.Fatalf("error = %v (%T), want a *search.SourceOrderMissingError", err, err)
			}
			if gone.Order != "ring_hotspots" || gone.Field != "ring_signal" || gone.List != "bodies sortable_fields" || gone.Source != sourceName {
				t.Errorf("error = %+v, want the order, its field and the list", *gone)
			}
			wantDetail(t, asContract(t, err), `"ring_signal" is not in Spansh's bodies sortable_fields list`)
			var value *search.SourceValueMissingError
			if errors.As(err, &value) {
				t.Error("the error is a *search.SourceValueMissingError")
			}
			if rows != 0 {
				t.Errorf("%d rows returned with the error", rows)
			}
			wantSent(t, r, 0, 0)
		})
	}
	t.Run("not_asked_for_without_an_order", func(t *testing.T) {
		r := newReplay(t)
		if _, err := r.svc.Bodies(ctx, bodyCases[0].query); err != nil {
			t.Fatal(err)
		}
		if _, err := r.svc.Stars(ctx, starCases[0].query); err != nil {
			t.Fatal(err)
		}
		wantSent(t, r, 0, 2)
	})
	t.Run("not_asked_for_by_distance_descending", func(t *testing.T) {
		const farthest = `[{"distance":{"direction":"desc"}}]`
		row := oneRow(`{"name":"A","type":"Star","distance":4}`)
		bodies := search.BodyQuery{ReferenceSystem: "Sol", Sort: bodiesBy("", search.SortDescending, "")}
		sameJSON(t, buildBody(t, bodies).Sort, farthest)
		r := bodiesAnswering(t, bodies, row)
		if _, err := r.svc.Bodies(ctx, bodies); err != nil {
			t.Fatal(err)
		}
		wantSent(t, r, 0, 1)
		stars := search.StarQuery{ReferenceSystem: "Sol", Sort: starsBy(search.StarOrderDistance, search.SortDescending, "")}
		sameJSON(t, buildStar(t, stars).Sort, farthest)
		r = starsAnswering(t, stars, row)
		if _, err := r.svc.Stars(ctx, stars); err != nil {
			t.Fatal(err)
		}
		wantSent(t, r, 0, 1)
	})
	t.Run("asked_for_once_by_both", func(t *testing.T) {
		r := newReplay(t)
		if _, err := r.svc.Bodies(ctx, sortedBodyCases[0].query); err != nil {
			t.Fatal(err)
		}
		if _, err := r.svc.Stars(ctx, painiteStars()); err != nil {
			t.Fatal(err)
		}
		wantSent(t, r, 1, 2)
	})
}

// TestBodySortNames checks the names each order that takes one is offered, and
// that a name of another list reaches no request.
func TestBodySortNames(t *testing.T) {
	ctx := context.Background()
	gases := []string{"Ammonia", "Argon", "Carbon dioxide", "Helium", "Hydrogen", "Iron", "Methane", "Neon", "Nitrogen",
		"Oxygen", "Silicates", "Sulphur dioxide", "Water"}
	kinds := []string{"Biological", "Geological", "Guardian", "Human", "Major Anomaly", "Other", miningLocation, "Thargoid"}
	for v, want := range map[search.OpenVocabulary][]string{
		search.VocabAtmosphereGas: gases,
		search.VocabSolidPart:     {"Ice", "Metal", "Rock"},
		search.VocabSurfaceSignal: kinds,
	} {
		t.Run(string(v), func(t *testing.T) {
			r := newReplay(t)
			got, err := r.client.Names(ctx, v)
			if err != nil {
				t.Fatal(err)
			}
			slices.Sort(got)
			if !slices.Equal(got, want) {
				t.Errorf("names = %q, want %q", got, want)
			}
			// The caller may change what it was given.
			got[0] = "changed"
			again, err := r.client.Names(ctx, v)
			if err != nil || slices.Contains(again, "changed") {
				t.Errorf("names = %q, %v; the kept list was changed", again, err)
			}
		})
	}
	t.Run("nothing_left_of_the_signals", func(t *testing.T) {
		r := newReplay(t)
		minerals := "responses/body_field_values/ring_signals.json"
		r.answerGet(t, fieldSignals.path(), "", spanshtest.Answer{File: minerals})
		_, err := r.client.Names(ctx, search.VocabSurfaceSignal)
		wantDetail(t, asContract(t, err), "holds nothing its ring_signals list lacks")
	})
	t.Run("a_list_that_cannot_be_fetched", func(t *testing.T) {
		r := newReplay(t)
		r.answerGet(t, fieldRingSignals.path(), "", spanshtest.Answer{Status: 503})
		_, err := r.client.Names(ctx, search.VocabSurfaceSignal)
		asUnavailable(t, err)
	})
	// A query search.Service did not prepare is the caller's bug.
	for name, o := range map[string]search.SortOrder[search.BodyOrder]{
		"painite_as_a_surface_signal": bodiesBy(search.BodyOrderSignalsOfKind, up, "Painite"),
		"a_name_not_resolved":         bodiesBy(search.BodyOrderSolidPercent, up, "rock"),
		"no_name":                     bodiesBy(search.BodyOrderMaterialPercent, up, ""),
		"an_unmapped_order":           bodiesBy("colour", up, ""),
		"no_direction":                bodiesBy(search.BodyOrderGravity, "", ""),
	} {
		t.Run(name, func(t *testing.T) {
			q := servicedBody(t, search.BodyQuery{ReferenceSystem: "Sol"})
			q.Sort = o
			if _, _, err := seededClient(t).bodySearch(ctx, q); err == nil || isContract(err) {
				t.Errorf("error = %v, want one that is no contract error", err)
			}
		})
	}
}

// TestSortedBodyRequestsMatchGolden runs each recorded sorted search through
// search.Service and the adapter. The replay server fails the test when the
// request body differs from its golden file; the recorded answer must then pass
// verification, in its order, with every row and what it was sorted by.
func TestSortedBodyRequestsMatchGolden(t *testing.T) {
	check := func(t *testing.T, r replay, got, want []search.SortValue, noValue bool) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Errorf("sorted by %v, want %v", got, want)
		}
		if noValue {
			t.Error("the page says that nothing found has a value")
		}
		if n := r.srv.RequestsTo(bodySearchPath); n != 1 {
			t.Errorf("%d searches sent, want 1", n)
		}
	}
	for _, c := range sortedBodyCases {
		t.Run(c.golden, func(t *testing.T) {
			r := newReplay(t)
			page, err := r.svc.Bodies(context.Background(), c.query)
			if err != nil {
				t.Fatal(err)
			}
			var got []search.SortValue
			for _, b := range page.Bodies {
				got = append(got, b.SortValue)
				if b.Materials != nil || b.Rings != nil {
					t.Errorf("%s shows materials %v and rings %v, which no filter asked about", b.Name, b.Materials, b.Rings)
				}
			}
			check(t, r, got, c.want, page.NoSortValueFound)
		})
	}
	t.Run(painiteStarsGolden, func(t *testing.T) {
		r := newReplay(t)
		page, err := r.svc.Stars(context.Background(), painiteStars())
		if err != nil {
			t.Fatal(err)
		}
		var got []search.SortValue
		for _, s := range page.Stars {
			got = append(got, s.SortValue)
		}
		check(t, r, got, painiteStarsWant, page.NoSortValueFound)
	})
	t.Run("a_row_of_several_rings", func(t *testing.T) {
		var row struct {
			Rings []json.RawMessage `json:"rings"`
		}
		if err := json.Unmarshal([]byte(ringedGiant.json(t)), &row); err != nil {
			t.Fatal(err)
		}
		if len(row.Rings) < 2 {
			t.Errorf("%d rings, want several", len(row.Rings))
		}
	})
	t.Run("two_shares_the_wrong_way_round", func(t *testing.T) {
		pairs := 0
		values := sortedBodyCases[1].want
		for i := 1; i < len(values); i++ {
			a, _ := values[i-1].Number()
			b, _ := values[i].Number()
			if a > b && a-b < 0.0001 {
				pairs++
			}
		}
		if pairs == 0 {
			t.Errorf("no two neighbours of %v stand the wrong way round by less than 0.0001", values)
		}
	})
	t.Run("rows_out_of_order_are_refused", func(t *testing.T) {
		q := sortedBodyCases[0].query
		var answer map[string]any
		if err := json.Unmarshal(readFile(t, "responses/bodies/"+sortedBodyCases[0].golden+".json"), &answer); err != nil {
			t.Fatal(err)
		}
		slices.Reverse(answer["results"].([]any))
		data, err := json.Marshal(answer)
		if err != nil {
			t.Fatal(err)
		}
		page, err := bodiesAnswering(t, q, data).svc.Bodies(context.Background(), q)
		wantDetail(t, asContract(t, err), "not in descending order of ring_outer_radius_km")
		if len(page.Bodies) != 0 {
			t.Errorf("%d rows returned with the error", len(page.Bodies))
		}
	})
}

// TestRecordedSortedBodiesEmbedNoStation checks that no recorded row of a sorted
// search holds the stations Spansh embeds in a body, whose names players can
// have chosen.
func TestRecordedSortedBodiesEmbedNoStation(t *testing.T) {
	files := []string{painiteStarsGolden}
	for _, c := range sortedBodyCases {
		files = append(files, c.golden)
	}
	for _, f := range files {
		if strings.Contains(string(readFile(t, "responses/bodies/"+f+".json")), `"stations"`) {
			t.Errorf("%s holds the stations of a body", f)
		}
	}
}
