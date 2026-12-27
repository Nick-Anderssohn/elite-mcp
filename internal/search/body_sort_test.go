package search_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// The tests of this file cover the order of a body and of a star search: which
// orders each has, the defaults and refusals, the name an order takes, the check
// that a page is in it, whether nothing found has a value to sort by, and what a
// row keeps of its rings. Every body here is made up.

// bodiesBy and starsBy are an order of a body and of a star search.
func bodiesBy(by search.BodyOrder, d search.SortDirection, name string) search.SortOrder[search.BodyOrder] {
	return search.SortOrder[search.BodyOrder]{By: by, Direction: d, Name: name}
}

func starsBy(by search.StarOrder, d search.SortDirection, name string) search.SortOrder[search.StarOrder] {
	return search.SortOrder[search.StarOrder]{By: by, Direction: d, Name: name}
}

// The lists the orders that take a name read it from, as the source gives them.
var (
	gasNames    = []string{"Ammonia", "Argon", "Carbon dioxide", "Water"}
	solidNames  = []string{"Ice", "Metal", "Rock"}
	signalKinds = []string{"Biological", "Human", "Planetary Mining Location"}
)

// bodySortSource is bodySource with every list an order can take a name from.
func bodySortSource(page search.BodyPage) *fakeSource {
	src := bodySource(page)
	src.names[search.VocabAtmosphereGas] = gasNames
	src.names[search.VocabSolidPart] = solidNames
	src.names[search.VocabSurfaceSignal] = signalKinds
	return src
}

// The orders of the two searches but distance, written out apart from the
// domain's lists.
var (
	wantBodyOrders = strings.Fields(`
		age_million_years arg_of_periapsis_deg arrival_ls ascending_node_deg atmosphere atmosphere_percent axis_tilt_deg
		belt_inner_radius_km belt_outer_radius_km earth_masses estimated_mapping_value_cr estimated_scan_value_cr gravity_g
		landmark_value_cr luminosity_class material_percent mean_anomaly_deg name orbital_eccentricity orbital_inclination_deg
		orbital_period_days orbital_synchronicity_days radius_km reserve_level ring_hotspots ring_inner_radius_km
		ring_outer_radius_km rotational_period_days semi_major_axis_au signal_count signals_of_kind signals_updated_at
		solar_masses solar_radius solid_percent spectral_class subtype surface_pressure_atm surface_temperature_k system
		system_controlling_power system_power_state system_region system_x_ly system_y_ly system_z_ly terraforming_state type
		updated_at volcanism`)
	wantStarOrders = strings.Fields(`
		age_million_years arg_of_periapsis_deg arrival_ls ascending_node_deg axis_tilt_deg belt_inner_radius_km
		belt_outer_radius_km estimated_mapping_value_cr estimated_scan_value_cr luminosity_class mean_anomaly_deg name
		orbital_eccentricity orbital_inclination_deg orbital_period_days orbital_synchronicity_days ring_hotspots
		ring_inner_radius_km ring_outer_radius_km rotational_period_days semi_major_axis_au solar_masses solar_radius
		spectral_class subtype surface_temperature_k system system_controlling_power system_power_state system_region
		system_x_ly system_y_ly system_z_ly updated_at`)
)

// textsOf returns the names of orders.
func textsOf[O ~string](orders []O) []string {
	out := make([]string, len(orders))
	for i, o := range orders {
		out[i] = string(o)
	}
	return out
}

func TestBodyAndStarOrders(t *testing.T) {
	check := func(name string, all, want []string, count int) {
		t.Run(name, func(t *testing.T) {
			if len(want) != count {
				t.Fatalf("the test lists %d orders, want %d", len(want), count)
			}
			if !slices.Equal(all, append([]string{"distance"}, want...)) {
				t.Errorf("orders = %q, want distance and %q", all, want)
			}
		})
	}
	check("of_a_body_search", textsOf(search.AllBodyOrders()), wantBodyOrders, 50)
	check("of_a_star_search", textsOf(search.AllStarOrders()), wantStarOrders, 34)

	for _, by := range []search.StarOrder{"gravity_g", "type", "material_percent"} {
		t.Run("a_star_search_refuses_"+string(by), func(t *testing.T) {
			src := starSource(strictStarPage())
			_, err := search.NewService(src, fixedNow).Stars(context.Background(),
				search.StarQuery{ReferenceSystem: "Sol", Sort: starsBy(by, search.SortDescending, "")})
			wantRefusal(t, src, err, search.InvalidQueryError{Field: "Sort.By", Problem: search.ProblemNotInSet, Value: string(by)})
		})
	}
	t.Run("which_take_a_name", func(t *testing.T) {
		want := map[string]search.OpenVocabulary{
			"material_percent": "material", "ring_hotspots": "ring hotspot mineral", "atmosphere_percent": "gas of an atmosphere",
			"solid_percent": "part of a solid body", "signals_of_kind": "kind of surface signal",
		}
		for _, by := range search.AllBodyOrders() {
			if got := by.NameVocabulary(); got != want[string(by)] {
				t.Errorf("%s of a body search takes a name of %q, want %q", by, got, want[string(by)])
			}
		}
		for _, by := range search.AllStarOrders() {
			if got := by.NameVocabulary(); got != want[string(by)] {
				t.Errorf("%s of a star search takes a name of %q, want %q", by, got, want[string(by)])
			}
		}
	})
}

// wantRefusal fails the test unless err is the refusal want and src was asked
// nothing.
func wantRefusal(t *testing.T, src *fakeSource, err error, want search.InvalidQueryError) {
	t.Helper()
	var iq *search.InvalidQueryError
	if !errors.As(err, &iq) {
		t.Fatalf("error = %v, want *InvalidQueryError", err)
	}
	if *iq != want {
		t.Errorf("error = %+v, want %+v", *iq, want)
	}
	if len(src.calls) != 0 {
		t.Errorf("calls = %q, want none", src.calls)
	}
}

// TestBodyAndStarOrderDefaultsAndRefusals checks the shared rule in both
// searches: each case is asked of each.
func TestBodyAndStarOrderDefaultsAndRefusals(t *testing.T) {
	refused := func(by string, p search.Problem, other string) *search.InvalidQueryError {
		return &search.InvalidQueryError{Field: "Sort.By", Problem: p, Value: by, Other: other}
	}
	for _, c := range []struct {
		name     string
		by       string
		d        search.SortDirection
		sortName string
		wantBy   string
		wantD    search.SortDirection
		wantName string
		refusal  *search.InvalidQueryError
	}{
		{name: "nothing_given", wantBy: "distance", wantD: search.SortAscending},
		{name: "descending_alone", d: search.SortDescending, wantBy: "distance", wantD: search.SortDescending},
		{name: "a_blank_name", by: "solar_masses", d: search.SortDescending, sortName: " ", wantBy: "solar_masses", wantD: search.SortDescending},
		{name: "a_name_with_spaces_around", by: "ring_hotspots", d: search.SortDescending, sortName: " painite ",
			wantBy: "ring_hotspots", wantD: search.SortDescending, wantName: "Painite"},
		{name: "no_direction", by: "solar_masses", refusal: refused("solar_masses", search.ProblemNeedsDirection, "Sort.Direction")},
		{name: "no_name", by: "ring_hotspots", d: search.SortDescending, refusal: refused("ring_hotspots", search.ProblemNeedsName, "Sort.Name")},
		{name: "a_name_with_an_order_that_takes_none", by: "solar_masses", d: search.SortDescending, sortName: "Painite",
			refusal: refused("solar_masses", search.ProblemTakesNoName, "Sort.Name")},
		{name: "a_name_with_no_order", sortName: "Painite", refusal: refused("distance", search.ProblemTakesNoName, "Sort.Name")},
	} {
		t.Run("bodies/"+c.name, func(t *testing.T) {
			src := bodySortSource(search.BodyPage{})
			_, err := search.NewService(src, fixedNow).Bodies(context.Background(),
				search.BodyQuery{ReferenceSystem: "Sol", Sort: bodiesBy(search.BodyOrder(c.by), c.d, c.sortName)})
			if c.refusal != nil {
				wantRefusal(t, src, err, *c.refusal)
				return
			}
			if want := bodiesBy(search.BodyOrder(c.wantBy), c.wantD, c.wantName); err != nil || len(src.bodyQueries) != 1 || src.bodyQueries[0].Sort != want {
				t.Errorf("the source was asked %+v, %v; want one search in the order %+v", src.bodyQueries, err, want)
			}
		})
		t.Run("stars/"+c.name, func(t *testing.T) {
			src := starSource(search.StarPage{})
			src.names = map[search.OpenVocabulary][]string{search.VocabRingHotspot: hotspotNames}
			_, err := search.NewService(src, fixedNow).Stars(context.Background(),
				search.StarQuery{ReferenceSystem: "Sol", Sort: starsBy(search.StarOrder(c.by), c.d, c.sortName)})
			if c.refusal != nil {
				wantRefusal(t, src, err, *c.refusal)
				return
			}
			if want := starsBy(search.StarOrder(c.wantBy), c.wantD, c.wantName); err != nil || len(src.starQueries) != 1 || src.starQueries[0].Sort != want {
				t.Errorf("the source was asked %+v, %v; want one search in the order %+v", src.starQueries, err, want)
			}
		})
	}
}

// sortedAt is what a row was sorted by, and how far it is.
type sortedAt struct {
	value search.SortValue
	ly    float64
}

// checkedBodies runs a body search in the order o whose source answers with rows
// at those values and distances, and checks that a page returned holds them all
// and a refused one none.
func checkedBodies(t *testing.T, o search.SortOrder[search.BodyOrder], rows ...sortedAt) error {
	t.Helper()
	var page search.BodyPage
	for i, r := range rows {
		b := strictBody(uint64(i+1), r.ly)
		b.SortValue = r.value
		page.Bodies = append(page.Bodies, b)
	}
	got, err := search.NewService(bodySortSource(page), fixedNow).Bodies(context.Background(), search.BodyQuery{ReferenceSystem: "Sol", Sort: o})
	if err != nil {
		if !reflect.DeepEqual(got, search.BodyPage{}) {
			t.Errorf("page = %+v, want empty: rows must not reach the caller", got)
		}
		return err
	}
	if len(got.Bodies) != len(rows) {
		t.Fatalf("%d rows, want %d", len(got.Bodies), len(rows))
	}
	for i, r := range rows {
		if got.Bodies[i].SortValue != r.value {
			t.Errorf("row %d has the value %s, want %s", i, got.Bodies[i].SortValue, r.value)
		}
	}
	return nil
}

// checkedStars is checkedBodies for a star search.
func checkedStars(t *testing.T, o search.SortOrder[search.StarOrder], rows ...sortedAt) error {
	t.Helper()
	var page search.StarPage
	for i, r := range rows {
		s := strictStar(uint64(i+1), r.ly)
		s.SortValue = r.value
		page.Stars = append(page.Stars, s)
	}
	got, err := search.NewService(starSource(page), fixedNow).Stars(context.Background(), search.StarQuery{ReferenceSystem: "Sol", Sort: o})
	if err != nil {
		if !reflect.DeepEqual(got, search.StarPage{}) {
			t.Errorf("page = %+v, want empty: rows must not reach the caller", got)
		}
		return err
	}
	if len(got.Stars) != len(rows) {
		t.Fatalf("%d rows, want %d", len(got.Stars), len(rows))
	}
	for i, r := range rows {
		if got.Stars[i].SortValue != r.value {
			t.Errorf("row %d has the value %s, want %s", i, got.Stars[i].SortValue, r.value)
		}
	}
	return nil
}

// wantOrder fails the test unless err is nil for an empty refusal, and otherwise
// a *SourceContractError whose detail holds it.
func wantOrder(t *testing.T, err error, refusal string) {
	t.Helper()
	if refusal == "" {
		if err != nil {
			t.Error(err)
		}
		return
	}
	wantBreach(t, err, refusal)
}

func TestBodyAndStarOrderIsChecked(t *testing.T) {
	v := func(n, ly float64) sortedAt { return sortedAt{search.SortNumber(n), ly} }
	none := func(ly float64) sortedAt { return sortedAt{noValue, ly} }
	for _, c := range []struct {
		name string
		rows []sortedAt
		want string // in the refusal's detail; empty when the page passes
	}{
		{"in_order", []sortedAt{v(300, 20), v(200, 5), v(200, 9), none(3), none(1)}, ""},
		{"a_lower_value_first", []sortedAt{v(200, 5), v(300, 20)}, "rows 0 and 1 are not in descending order of"},
		{"equal_values_farther_first", []sortedAt{v(300, 20), v(200, 9), v(200, 5)}, "rows 1 and 2 are not in order of distance: 9 ly before 5 ly"},
		{"no_value_before_one", []sortedAt{none(1), v(300, 20)}, "row 0 has no value to sort by"},
	} {
		t.Run("bodies/"+c.name, func(t *testing.T) {
			wantOrder(t, checkedBodies(t, bodiesBy(search.BodyOrderSurfaceTemperature, search.SortDescending, ""), c.rows...), c.want)
		})
		t.Run("stars/"+c.name, func(t *testing.T) {
			wantOrder(t, checkedStars(t, starsBy(search.StarOrderSolarMasses, search.SortDescending, ""), c.rows...), c.want)
		})
	}
	t.Run("by_distance_farthest_first", func(t *testing.T) {
		wantOrder(t, checkedBodies(t, bodiesBy("", search.SortDescending, ""), none(9), none(5)), "")
		wantOrder(t, checkedBodies(t, bodiesBy("", search.SortDescending, ""), none(5), none(9)), "not in order of distance: 5 ly before 9 ly")
		wantOrder(t, checkedStars(t, starsBy("", search.SortDescending, ""), none(5), none(9)), "not in order of distance: 5 ly before 9 ly")
	})
	t.Run("a_query_not_normalised_is_the_callers_bug", func(t *testing.T) {
		var ce *search.SourceContractError
		if err := search.VerifyBodies(search.BodyQuery{ReferenceSystem: "Sol", Limit: 3}, search.BodyPage{}); err == nil || errors.As(err, &ce) {
			t.Errorf("bodies: error = %v, want one that is no contract error", err)
		}
		if err := search.VerifyStars(search.StarQuery{ReferenceSystem: "Sol", Limit: 3}, search.StarPage{}); err == nil || errors.As(err, &ce) {
			t.Errorf("stars: error = %v, want one that is no contract error", err)
		}
	})
}

// TestShareOrderAllowance checks the allowance of the three orders by a share,
// which the source sorts rounded, and that no other order has any.
func TestShareOrderAllowance(t *testing.T) {
	const up, down = search.SortAscending, search.SortDescending
	atmosphere := func(d search.SortDirection) search.SortOrder[search.BodyOrder] {
		return bodiesBy(search.BodyOrderAtmospherePercent, d, "Carbon dioxide")
	}
	material := bodiesBy(search.BodyOrderMaterialPercent, down, "Iron")
	solid := func(d search.SortDirection) search.SortOrder[search.BodyOrder] {
		return bodiesBy(search.BodyOrderSolidPercent, d, "Rock")
	}
	const refused = "are not in"
	for _, c := range []struct {
		name   string
		order  search.SortOrder[search.BodyOrder]
		shares []float64
		want   string
	}{
		{"atmosphere_ascending_within", atmosphere(up), []float64{0.060425, 0.060387}, ""},
		{"atmosphere_ascending_beyond", atmosphere(up), []float64{0.0606, 0.0604}, "rows 0 and 1 are not in ascending order of atmosphere_percent: 0.0606 before 0.0604"},
		{"material_descending_within", material, []float64{2.09261, 2.09268}, ""},
		{"material_descending_beyond", material, []float64{2.0921, 2.0927}, refused},
		{"solid_ascending_within", solid(up), []float64{66.60005, 66.6}, ""},
		{"solid_ascending_beyond", solid(up), []float64{66.6005, 66.6}, refused},
		{"solid_descending_within", solid(down), []float64{66.6, 66.60005}, ""},
		{"solid_descending_beyond", solid(down), []float64{66.6, 66.6005}, refused},
		{"exactly_the_allowance", material, []float64{2.0921, 2.0922}, ""},
		// Each row is within the allowance of the next, and the last is not of
		// the first: no rounding puts them so.
		{"a_drift_down_the_page", atmosphere(up), []float64{0.06049, 0.06042, 0.06035}, "rows 0 and 2 are not in ascending order"},

		{"temperature_has_none", bodiesBy(search.BodyOrderSurfaceTemperature, up, ""), []float64{50.63802, 50.63798}, refused},
		{"eccentricity_has_none", bodiesBy(search.BodyOrderOrbitalEccentricity, up, ""), []float64{0.02882, 0.02880}, refused},
	} {
		t.Run(c.name, func(t *testing.T) {
			var rows []sortedAt
			for _, s := range c.shares {
				rows = append(rows, sortedAt{search.SortNumber(s), 5})
			}
			wantOrder(t, checkedBodies(t, c.order, rows...), c.want)
		})
	}
	t.Run("equal_shares_in_any_order_of_distance", func(t *testing.T) {
		rows := []sortedAt{{search.SortNumber(2.5), 9}, {search.SortNumber(2.5), 5}, {noValue, 1}}
		wantOrder(t, checkedBodies(t, material, rows...), "")
	})
	t.Run("a_share_after_no_value", func(t *testing.T) {
		wantOrder(t, checkedBodies(t, material, sortedAt{noValue, 5}, sortedAt{search.SortNumber(0), 5}), "row 0 has no value to sort by material_percent")
	})
	t.Run("only_the_three", func(t *testing.T) {
		for _, by := range search.AllBodyOrders()[1:] {
			o := bodiesBy(by, up, map[search.OpenVocabulary]string{
				search.VocabMaterial: "Iron", search.VocabRingHotspot: "Painite", search.VocabAtmosphereGas: "Argon",
				search.VocabSolidPart: "Rock", search.VocabSurfaceSignal: "Human",
			}[by.NameVocabulary()])
			err := checkedBodies(t, o, sortedAt{search.SortNumber(1.00005), 5}, sortedAt{search.SortNumber(1), 5})
			if share := slices.Contains([]string{"material_percent", "atmosphere_percent", "solid_percent"}, string(by)); (err == nil) != share {
				t.Errorf("%s ascending with 1.00005 before 1: %v", by, err)
			}
		}
	})
}

// TestBodySortNames checks, for each order that takes a name, that it reaches
// the source in the source's spelling and that an unknown one is refused with
// its whole list and never searched for.
func TestBodySortNames(t *testing.T) {
	const down = search.SortDescending
	refuse := func(t *testing.T, src *fakeSource, err error, want ...search.UnknownNameError) {
		t.Helper()
		var all *search.UnknownNamesError
		if !errors.As(err, &all) || len(all.Names) != len(want) {
			t.Fatalf("error = %v, want *UnknownNamesError with %d names", err, len(want))
		}
		for i, w := range want {
			got := all.Names[i]
			if got.Name != w.Name || got.Vocabulary != w.Vocabulary || !slices.Equal(got.Listed, w.Listed) {
				t.Errorf("name %d = %+v, want %+v", i, *got, w)
			}
		}
		if len(src.bodyQueries)+len(src.starQueries) != 0 {
			t.Error("a search was made with an unknown name")
		}
	}
	for _, c := range []struct {
		by          search.BodyOrder
		typed, want string
		vocabulary  search.OpenVocabulary
		list        []string
	}{
		{"material_percent", "pOLONIUM", "Polonium", "material", materialNames},
		{"ring_hotspots", "low temperature DIAMONDS", "Low Temperature Diamonds", "ring hotspot mineral", hotspotNames},
		{"atmosphere_percent", "carbon Dioxide", "Carbon dioxide", "gas of an atmosphere", gasNames},
		{"solid_percent", "rock", "Rock", "part of a solid body", solidNames},
		{"signals_of_kind", "planetary mining location", "Planetary Mining Location", "kind of surface signal", signalKinds},
	} {
		t.Run(string(c.by), func(t *testing.T) {
			src := bodySortSource(search.BodyPage{})
			q := search.BodyQuery{ReferenceSystem: "Sol", Sort: bodiesBy(c.by, down, c.typed)}
			if _, err := search.NewService(src, fixedNow).Bodies(context.Background(), q); err != nil {
				t.Fatal(err)
			}
			if len(src.bodyQueries) != 1 || src.bodyQueries[0].Sort.Name != c.want {
				t.Errorf("the source was asked %+v, want one search by %q", src.bodyQueries, c.want)
			}
			if !slices.Equal(src.vocabs, []search.OpenVocabulary{c.vocabulary}) {
				t.Errorf("lists asked for = %q, want that of %s alone", src.vocabs, c.vocabulary)
			}

			src = bodySortSource(search.BodyPage{})
			q.Sort.Name = "Kryptonite"
			_, err := search.NewService(src, fixedNow).Bodies(context.Background(), q)
			refuse(t, src, err, search.UnknownNameError{Vocabulary: c.vocabulary, Name: "Kryptonite", Listed: c.list})
		})
	}
	t.Run("ring_hotspots_of_a_star_search", func(t *testing.T) {
		source := func() *fakeSource {
			src := starSource(search.StarPage{})
			src.names = map[search.OpenVocabulary][]string{search.VocabRingHotspot: hotspotNames}
			return src
		}
		src := source()
		q := search.StarQuery{ReferenceSystem: "Sol", Sort: starsBy(search.StarOrderRingHotspots, down, "PAINITE")}
		if _, err := search.NewService(src, fixedNow).Stars(context.Background(), q); err != nil {
			t.Fatal(err)
		}
		if len(src.starQueries) != 1 || src.starQueries[0].Sort.Name != "Painite" {
			t.Errorf("the source was asked %+v, want one search by Painite", src.starQueries)
		}
		src = source()
		q.Sort.Name = "Kryptonite"
		_, err := search.NewService(src, fixedNow).Stars(context.Background(), q)
		refuse(t, src, err, search.UnknownNameError{Vocabulary: search.VocabRingHotspot, Name: "Kryptonite", Listed: hotspotNames})
	})
	t.Run("a_hotspot_mineral_is_no_surface_signal", func(t *testing.T) {
		src := bodySortSource(search.BodyPage{})
		_, err := search.NewService(src, fixedNow).Bodies(context.Background(),
			search.BodyQuery{ReferenceSystem: "Sol", Sort: bodiesBy(search.BodyOrderSignalsOfKind, down, "Painite")})
		refuse(t, src, err, search.UnknownNameError{Vocabulary: search.VocabSurfaceSignal, Name: "Painite", Listed: signalKinds})
	})
	t.Run("two_unknown_names_are_one_refusal", func(t *testing.T) {
		src := bodySortSource(search.BodyPage{})
		_, err := search.NewService(src, fixedNow).Bodies(context.Background(), search.BodyQuery{
			ReferenceSystem: "Sol", Materials: []search.MaterialFilter{{Name: "Unobtainium"}},
			Sort: bodiesBy(search.BodyOrderSolidPercent, down, "Kryptonite"),
		})
		refuse(t, src, err,
			search.UnknownNameError{Vocabulary: search.VocabMaterial, Name: "Unobtainium", Listed: materialNames},
			search.UnknownNameError{Vocabulary: search.VocabSolidPart, Name: "Kryptonite", Listed: solidNames})
	})
	t.Run("a_list_that_cannot_be_fetched", func(t *testing.T) {
		cause := &search.SourceUnavailableError{Source: "test", Err: errors.New("503")}
		src := bodySortSource(search.BodyPage{})
		src.namesErr = cause
		_, err := search.NewService(src, fixedNow).Bodies(context.Background(),
			search.BodyQuery{ReferenceSystem: "Sol", Sort: bodiesBy(search.BodyOrderSolidPercent, down, "Rock")})
		if !errors.Is(err, cause) || len(src.bodyQueries) != 0 {
			t.Errorf("error = %v and %d searches, want the source's error and none", err, len(src.bodyQueries))
		}
	})
}

// TestSortValueSurvivesTheCutting checks that a row keeps what it was sorted by
// though the material or the ring it is of leaves the row.
func TestSortValueSurvivesTheCutting(t *testing.T) {
	run := func(t *testing.T, o search.SortOrder[search.BodyOrder], value search.SortValue) search.Body {
		t.Helper()
		b := strictBody(1, 4.5)
		b.SortValue = value
		p, err := search.NewService(bodySortSource(search.BodyPage{Bodies: []search.Body{b}, Total: 1}), fixedNow).Bodies(
			context.Background(), search.BodyQuery{ReferenceSystem: "Sol", Sort: o})
		if err != nil {
			t.Fatal(err)
		}
		return p.Bodies[0]
	}
	t.Run("material_percent", func(t *testing.T) {
		got := run(t, bodiesBy(search.BodyOrderMaterialPercent, search.SortDescending, "Polonium"), search.SortNumber(1.2))
		if got.SortValue != search.SortNumber(1.2) || got.Materials != nil {
			t.Errorf("sorted by %s with the materials %v, want 1.2 and none", got.SortValue, got.Materials)
		}
	})
	t.Run("ring_hotspots", func(t *testing.T) {
		got := run(t, bodiesBy(search.BodyOrderRingHotspots, search.SortDescending, "Painite"), search.SortNumber(2))
		if got.SortValue != search.SortNumber(2) || got.Rings != nil || got.RingsOmitted != 0 {
			t.Errorf("sorted by %s with the rings %v and %d omitted, want 2 and none", got.SortValue, got.Rings, got.RingsOmitted)
		}
	})
}

// TestBodyAndStarNoSortValueFound checks when a page says that nothing of the
// whole search has a value to sort by.
func TestBodyAndStarNoSortValueFound(t *testing.T) {
	for _, c := range []struct {
		name  string
		by    string
		page  int
		value search.SortValue
		want  bool
	}{
		{"no_value", "solar_masses", 0, noValue, true},
		{"a_value_of_0", "solar_masses", 0, search.SortNumber(0), false},
		{"a_later_page", "solar_masses", 1, noValue, false},
		{"by_distance", "distance", 0, noValue, false},
	} {
		t.Run("bodies/"+c.name, func(t *testing.T) {
			b := strictBody(1, 4.5)
			b.SortValue = c.value
			// What a source says is never taken.
			src := bodySortSource(search.BodyPage{Bodies: []search.Body{b}, NoSortValueFound: !c.want})
			p, err := search.NewService(src, fixedNow).Bodies(context.Background(),
				search.BodyQuery{ReferenceSystem: "Sol", Page: c.page, Sort: bodiesBy(search.BodyOrder(c.by), search.SortDescending, "")})
			if err != nil || p.NoSortValueFound != c.want {
				t.Errorf("NoSortValueFound = %t, %v; want %t", p.NoSortValueFound, err, c.want)
			}
		})
		t.Run("stars/"+c.name, func(t *testing.T) {
			s := strictStar(1, 4.5)
			s.SortValue = c.value
			src := starSource(search.StarPage{Stars: []search.Star{s}, NoSortValueFound: !c.want})
			p, err := search.NewService(src, fixedNow).Stars(context.Background(),
				search.StarQuery{ReferenceSystem: "Sol", Page: c.page, Sort: starsBy(search.StarOrder(c.by), search.SortDescending, "")})
			if err != nil || p.NoSortValueFound != c.want {
				t.Errorf("NoSortValueFound = %t, %v; want %t", p.NoSortValueFound, err, c.want)
			}
		})
	}
	t.Run("a_window_of_no_second", func(t *testing.T) {
		src := bodySortSource(strictBodyPage())
		p, err := search.NewService(src, fixedNow).Bodies(context.Background(), search.BodyQuery{
			ReferenceSystem: "Sol", UpdatedAfter: fixedNow().Add(time.Hour), Sort: bodiesBy(search.BodyOrderGravity, search.SortDescending, "")})
		if err != nil || p.NoSortValueFound || len(src.bodyQueries) != 0 {
			t.Errorf("page = %+v, %v, after %d searches; want none, and nothing said", p, err, len(src.bodyQueries))
		}
	})
}

// TestHotspotsOfRingsFoundByType checks which hotspots a ring of a row lists, by
// what the query asked of rings.
func TestHotspotsOfRingsFoundByType(t *testing.T) {
	rocky := ring("A Ring", search.RingRocky, "Alexandrite", 8)
	icy := ring("B Ring", search.RingIcy, "Alexandrite", 1, "Bromellite", 4, "Grandidierite", 4,
		"Low Temperature Diamonds", 2, "Void Opal", 6, "Tritium", 1)
	most := ring("B Ring", search.RingIcy, "Void Opal", 6, "Bromellite", 4, "Grandidierite", 4, "Low Temperature Diamonds", 2)
	most.HotspotsOmitted = 2
	four := ring("B Ring", search.RingIcy, "Painite", 1, "Tritium", 3, "Bromellite", 2, "Alexandrite", 3)
	fourRanked := ring("B Ring", search.RingIcy, "Tritium", 3, "Alexandrite", 3, "Bromellite", 2, "Painite", 1)
	twice := ring("B Ring", search.RingIcy, "Tritium", 1, "Painite", 2, "Tritium", 3)
	metallic := ring("C Ring", search.RingMetallic, "Painite", 3)
	plain := ring("B Ring", search.RingIcy)

	icyRings := []search.RingType{search.RingIcy}
	mineral := func(name string) []search.HotspotFilter { return []search.HotspotFilter{{Mineral: name}} }
	for _, c := range []struct {
		name  string
		query search.BodyQuery
		rings []search.Ring
		want  []search.Ring
	}{
		{"the_most_numerous_first", search.BodyQuery{RingTypes: icyRings}, []search.Ring{rocky, icy}, []search.Ring{most}},
		{"exactly_four_kinds", search.BodyQuery{RingTypes: icyRings}, []search.Ring{four}, []search.Ring{fourRanked}},
		{"no_hotspots", search.BodyQuery{RingTypes: icyRings}, []search.Ring{rocky, plain}, []search.Ring{plain}},
		{"a_mineral_listed_twice", search.BodyQuery{RingTypes: icyRings}, []search.Ring{twice},
			[]search.Ring{ring("B Ring", search.RingIcy, "Tritium", 3, "Painite", 2)}},
		{"with_a_mineral_of_the_ring", search.BodyQuery{RingTypes: icyRings, Hotspots: mineral("Tritium")}, []search.Ring{rocky, icy},
			[]search.Ring{ring("B Ring", search.RingIcy, "Tritium", 1)}},
		{"with_a_mineral_of_another_ring", search.BodyQuery{RingTypes: icyRings, Hotspots: mineral("Painite")}, []search.Ring{icy, metallic},
			[]search.Ring{plain, metallic}},
		{"by_a_mineral_alone", search.BodyQuery{Hotspots: mineral("Void Opal")}, []search.Ring{rocky, icy},
			[]search.Ring{ring("B Ring", search.RingIcy, "Void Opal", 6)}},
		{"sorted_by_hotspots_alone", search.BodyQuery{Sort: bodiesBy(search.BodyOrderRingHotspots, search.SortDescending, "Void Opal")},
			[]search.Ring{rocky, icy}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := strictBody(1, 4.5)
			b.Rings = c.rings
			before := make([]search.Ring, len(c.rings))
			for i, r := range c.rings {
				before[i] = r
				before[i].Hotspots = slices.Clone(r.Hotspots)
			}
			src := bodySortSource(search.BodyPage{Bodies: []search.Body{b}, Total: 1})
			src.names[search.VocabRingHotspot] = []string{"Alexandrite", "Bromellite", "Grandidierite", "Low Temperature Diamonds", "Painite", "Tritium", "Void Opal"}
			c.query.ReferenceSystem = "Sol"
			p, err := search.NewService(src, fixedNow).Bodies(context.Background(), c.query)
			if err != nil {
				t.Fatal(err)
			}
			got := p.Bodies[0]
			if !reflect.DeepEqual(got.Rings, c.want) || got.RingsOmitted != 0 {
				t.Errorf("Rings, RingsOmitted = %+v, %d; want %+v, 0", got.Rings, got.RingsOmitted, c.want)
			}
			if !reflect.DeepEqual(src.bodyPage.Bodies[0].Rings, before) {
				t.Errorf("the source's rings became %+v, were %+v", src.bodyPage.Bodies[0].Rings, before)
			}
		})
	}
}
