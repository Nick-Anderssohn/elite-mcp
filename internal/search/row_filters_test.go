package search_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// rowSource is a source in Sol with the names the tests of the filters on
// what a row shows ask for.
func rowSource() *fakeSource {
	src := shipModuleSource(search.StationPage{})
	src.names[search.VocabCommodity] = append(slices.Clone(commodityNames), "Indi Bourbon", "Lavian Brandy")
	src.names[search.VocabSpectralClass] = []string{"M", "M4", "M5"}
	src.names[search.VocabLuminosityClass] = []string{"V", "Va"}
	return src
}

// askStations runs q from Sol, on fixedNow, against a source that answers
// with rows, and returns the page.
func askStations(t *testing.T, q search.StationQuery, rows ...search.Station) (search.StationPage, *fakeSource, error) {
	t.Helper()
	src := rowSource()
	src.page = search.StationPage{Stations: rows, Total: len(rows)}
	q.ReferenceSystem = "Sol"
	p, err := search.NewService(src, fixedNow).Stations(context.Background(), q)
	return p, src, err
}

// passes and breaks say what askStations must answer: the rows, or a contract
// error whose detail holds text, and no row.
func passes(t *testing.T, q search.StationQuery, rows ...search.Station) search.StationPage {
	t.Helper()
	p, _, err := askStations(t, q, rows...)
	if err != nil {
		t.Errorf("error = %v, want the row to pass", err)
	}
	return p
}

func breaks(t *testing.T, text string, q search.StationQuery, rows ...search.Station) {
	t.Helper()
	p, _, err := askStations(t, q, rows...)
	isBreach(t, err, text)
	if len(p.Stations) != 0 {
		t.Errorf("%d rows returned with the error", len(p.Stations))
	}
}

func isBreach(t *testing.T, err error, text string) {
	t.Helper()
	var ce *search.SourceContractError
	if !errors.As(err, &ce) || !strings.Contains(ce.Detail, text) {
		t.Errorf("error = %v, want a contract error that says %q", err, text)
	}
}

// refused checks that q is refused with exactly want before any call.
func refused(t *testing.T, q search.StationQuery, want search.InvalidQueryError) {
	t.Helper()
	_, src, err := askStations(t, q)
	isRefusal(t, err, want)
	if len(src.calls) != 0 {
		t.Errorf("calls = %q for a refused query, want none", src.calls)
	}
}

func isRefusal(t *testing.T, err error, want search.InvalidQueryError) {
	t.Helper()
	var iq *search.InvalidQueryError
	if !errors.As(err, &iq) || *iq != want {
		t.Errorf("error = %v, want %v", err, &want)
	}
}

func fresh() time.Time { return fixedNow().Add(-time.Hour) }

// trading is a station with one offer for a commodity.
func trading(o search.MarketOffer) search.Station {
	return search.Station{Name: "A", Class: search.ClassStation, Market: &o, MarketUpdatedAt: fresh()}
}

// TestMarketPriceLimit checks a price limit on a commodity: the most to pay
// when buying, the least to be paid when selling, met by the offer that meets
// the quantity, and refused on the other side.
func TestMarketPriceLimit(t *testing.T) {
	buy := func(most int) search.StationQuery {
		return search.StationQuery{Market: &search.MarketFilter{Commodity: "tritium", Side: search.SideBuy, MinQuantity: 100, MaxPrice: ptr(most)}}
	}
	sell := func(least int) search.StationQuery {
		return search.StationQuery{Market: &search.MarketFilter{Commodity: "tritium", Side: search.SideSell, MinQuantity: 100, MinPrice: ptr(least)}}
	}
	tritium := func(buyPrice, sellPrice, quantity int) search.Station {
		return trading(search.MarketOffer{Commodity: "Tritium", BuyPrice: buyPrice, SellPrice: sellPrice, Supply: quantity, Demand: quantity})
	}
	t.Run("most_to_pay", func(t *testing.T) {
		p := passes(t, buy(51000), tritium(51000, 90000, 100))
		if m := p.Market; m == nil || m.Commodity != "Tritium" || m.MaxPrice == nil || *m.MaxPrice != 51000 {
			t.Errorf("the page's market part = %+v, want the one searched with", m)
		}
		passes(t, buy(51000), tritium(1, 0, 100))
		breaks(t, "the buy price 51001 is not from 1 to 51000", buy(51000), tritium(51001, 1, 100))
		// A good listed at 0 is not on sale.
		breaks(t, "the buy price 0", buy(51000), tritium(0, 1, 100))
	})
	t.Run("least_to_be_paid", func(t *testing.T) {
		passes(t, sell(50000), tritium(0, 50000, 100))
		breaks(t, "the sell price 49999 is below the least of 50000", sell(50000), tritium(90000, 49999, 100))
	})
	t.Run("price_and_quantity_in_one_offer", func(t *testing.T) {
		breaks(t, "supply", buy(51000), tritium(50000, 0, 99))
		breaks(t, "the buy price", buy(51000), tritium(52000, 0, 500))
		// Both limits reach the source, in the one market part.
		_, src, err := askStations(t, buy(51000), tritium(50000, 0, 100))
		if err != nil {
			t.Fatal(err)
		}
		want := search.MarketFilter{Commodity: "Tritium", Side: search.SideBuy, MinQuantity: 100, MaxPrice: ptr(51000)}
		if got := src.queries[0].Market; !reflect.DeepEqual(*got, want) {
			t.Errorf("the source got %+v, want %+v", *got, want)
		}
	})
	t.Run("the_wrong_limit_is_refused", func(t *testing.T) {
		q := sell(1)
		q.Market.MinPrice, q.Market.MaxPrice = nil, ptr(5)
		refused(t, q, search.InvalidQueryError{Field: "MaxPrice", Problem: search.ProblemWrongSide, Value: "5", Other: "MinPrice"})
		q = buy(1)
		q.Market.MaxPrice, q.Market.MinPrice = nil, ptr(5)
		refused(t, q, search.InvalidQueryError{Field: "MinPrice", Problem: search.ProblemWrongSide, Value: "5", Other: "MaxPrice"})
		for value, problem := range map[int]search.Problem{
			-1: search.ProblemNegative, 0: search.ProblemBelowMin, search.MaxPriceCR + 1: search.ProblemAboveMax,
		} {
			for field, q := range map[string]search.StationQuery{"MaxPrice": buy(value), "MinPrice": sell(value)} {
				refused(t, q, search.InvalidQueryError{Field: field, Problem: problem, Value: strconv.Itoa(value)})
			}
		}
	})
	t.Run("either_order", func(t *testing.T) {
		for _, sort := range []search.StationSort{search.SortDistance, search.SortPrice} {
			q := buy(51000)
			q.Market.MinQuantity = 1
			q.Sort.By = sort
			passes(t, q, tritium(40000, 0, 1), tritium(50000, 0, 1))
			breaks(t, "the buy price 60000", q, tritium(40000, 0, 1), tritium(60000, 0, 1))
		}
	})
	t.Run("no_limit_changes_nothing", func(t *testing.T) {
		q := buy(1)
		q.Market.MaxPrice = nil
		passes(t, q, tritium(0, 0, 100))
		q = sell(1)
		q.Market.MinPrice = nil
		passes(t, q, tritium(0, 0, 100))
	})
	t.Run("the_callers_limit_is_copied", func(t *testing.T) {
		q := buy(51000)
		q.ReferenceSystem = "Sol"
		n, err := q.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		*q.Market.MaxPrice = 1
		if *n.Market.MaxPrice != 51000 {
			t.Error("changing the caller's limit changed the normalised query")
		}
	})
}

// TestRareGoodsNarrowed checks a rare goods search narrowed to a name, a
// supply and a price: one good must meet all of them, and a row shows only
// the goods that do.
func TestRareGoodsNarrowed(t *testing.T) {
	good := func(name string, supply, price int) search.MarketOffer {
		return search.MarketOffer{Commodity: name, Supply: supply, BuyPrice: price, Rare: true, HomeStation: true}
	}
	home := func(goods ...search.MarketOffer) search.Station {
		return search.Station{Name: "A", Class: search.ClassStation, RareGoods: goods, MarketUpdatedAt: fresh()}
	}
	narrowed := func(f search.RareGoodFilter) search.StationQuery {
		return search.StationQuery{HomeRareGoods: true, RareGood: &f}
	}
	bourbon, brandy := good("Indi Bourbon", 6, 166), good("Lavian Brandy", 0, 0)
	t.Run("by_name", func(t *testing.T) {
		p := passes(t, narrowed(search.RareGoodFilter{Commodity: " lavian brandy"}), home(bourbon, brandy))
		if p.RareGood == nil || p.RareGood.Commodity != "Lavian Brandy" {
			t.Errorf("the page's rare good = %+v, want the resolved name", p.RareGood)
		}
		breaks(t, "none of the 1 rare goods that come from it is Lavian Brandy, supply from 0",
			narrowed(search.RareGoodFilter{Commodity: "Lavian Brandy"}), home(bourbon))
		_, src, err := askStations(t, narrowed(search.RareGoodFilter{Commodity: "Lavian Brandi"}))
		var unknown *search.UnknownNamesError
		if !errors.As(err, &unknown) || unknown.Names[0].Vocabulary != search.VocabCommodity || slices.Contains(src.calls, "Stations") {
			t.Errorf("a misspelt good: error = %v, calls %q; want an unknown commodity and no search", err, src.calls)
		}
	})
	t.Run("by_supply", func(t *testing.T) {
		q := narrowed(search.RareGoodFilter{MinQuantity: 6})
		passes(t, q, home(bourbon))
		breaks(t, "any rare good, supply from 6", q, home(good("Indi Bourbon", 5, 166), brandy))
	})
	t.Run("by_price", func(t *testing.T) {
		q := narrowed(search.RareGoodFilter{MaxPrice: ptr(166)})
		passes(t, q, home(bourbon))
		breaks(t, "at most 166 credits", q, home(good("Indi Bourbon", 6, 167)))
		// Out of stock and listed at 0.
		breaks(t, "at most 166 credits", q, home(brandy))
	})
	t.Run("all_of_one_good", func(t *testing.T) {
		// One good meets the supply and the other the price.
		q := narrowed(search.RareGoodFilter{MinQuantity: 6, MaxPrice: ptr(100)})
		breaks(t, "none of the 2 rare goods", q, home(bourbon, good("Lavian Brandy", 1, 90)))
		passes(t, q, home(bourbon, good("Lavian Brandy", 7, 90)))
	})
	t.Run("only_matching_goods_are_shown", func(t *testing.T) {
		p := passes(t, narrowed(search.RareGoodFilter{MinQuantity: 1}), home(brandy, bourbon))
		if got := p.Stations[0]; !reflect.DeepEqual(got.RareGoods, []search.MarketOffer{bourbon}) || got.RareGoodsOmitted != 0 {
			t.Errorf("goods %+v, %d left out; want the one that meets the search and none left out", got.RareGoods, got.RareGoodsOmitted)
		}
		var many []search.MarketOffer
		for range search.MaxRareGoods + 2 {
			many = append(many, bourbon, brandy)
		}
		p = passes(t, narrowed(search.RareGoodFilter{MinQuantity: 1}), home(many...))
		if got := p.Stations[0]; len(got.RareGoods) != search.MaxRareGoods || got.RareGoodsOmitted != 2 {
			t.Errorf("%d goods, %d left out; want %d and the 2 more that meet the search", len(got.RareGoods), got.RareGoodsOmitted, search.MaxRareGoods)
		}
		// Every good listed still has to come from the station.
		foreign := bourbon
		foreign.HomeStation = false
		breaks(t, "Indi Bourbon", narrowed(search.RareGoodFilter{MinQuantity: 1}), home(bourbon, foreign))
	})
	t.Run("selling_is_refused", func(t *testing.T) {
		// A rare goods search has no side, and only what a player pays limits
		// it. Beside a market part it is refused as before.
		q := narrowed(search.RareGoodFilter{Commodity: "Indi Bourbon"})
		q.Market = &search.MarketFilter{Commodity: "Indi Bourbon", Side: search.SideSell}
		refused(t, q, search.InvalidQueryError{Field: "HomeRareGoods", Problem: search.ProblemNotInSet, Value: "true"})
		refused(t, search.StationQuery{RareGood: &search.RareGoodFilter{Commodity: "Indi Bourbon"}},
			search.InvalidQueryError{Field: "RareGood", Problem: search.ProblemNeedsOther, Value: "Indi Bourbon", Other: "HomeRareGoods"})
		refused(t, narrowed(search.RareGoodFilter{MinQuantity: -1}),
			search.InvalidQueryError{Field: "MinQuantity", Problem: search.ProblemNegative, Value: "-1"})
		refused(t, narrowed(search.RareGoodFilter{MaxPrice: ptr(0)}),
			search.InvalidQueryError{Field: "MaxPrice", Problem: search.ProblemBelowMin, Value: "0"})
	})
	t.Run("a_filter_that_gives_nothing_is_none", func(t *testing.T) {
		p := passes(t, narrowed(search.RareGoodFilter{Commodity: "  "}), home(bourbon, brandy))
		if p.RareGood != nil || len(p.Stations[0].RareGoods) != 2 {
			t.Errorf("rare good %+v and goods %+v, want none and both", p.RareGood, p.Stations[0].RareGoods)
		}
	})
}

// TestOfferPriceLimits checks the most to pay for ships and for a module.
func TestOfferPriceLimits(t *testing.T) {
	selling := func(ships []search.ShipOffer, modules []search.ModuleOffer) search.Station {
		return search.Station{Name: "A", Class: search.ClassStation, Ships: ships, Modules: modules,
			ShipyardUpdatedAt: fresh(), OutfittingUpdatedAt: fresh()}
	}
	t.Run("each_ship", func(t *testing.T) {
		q := search.StationQuery{Ships: []string{"python", "anaconda"}, MaxShipPrice: ptr(100)}
		passes(t, q, selling([]search.ShipOffer{shipOffer("Python", 100), shipOffer("Anaconda", 1)}, nil))
		breaks(t, "does not sell the ship Anaconda, at most 100 credits", q,
			selling([]search.ShipOffer{shipOffer("Python", 100), shipOffer("Anaconda", 101)}, nil))
		// The offer shown is the one that meets the limit.
		q.Ships = q.Ships[:1]
		p := passes(t, q, selling([]search.ShipOffer{shipOffer("Python", 500), shipOffer("Python", 90)}, nil))
		if got := p.Stations[0].Ships; len(got) != 1 || *got[0].Price != 90 {
			t.Errorf("ships %+v, want the offer within the limit alone", got)
		}
	})
	t.Run("one_module_offer", func(t *testing.T) {
		f := module("Fuel Scoop", 5, search.RatingA)
		f.MaxPrice = ptr(100)
		q := search.StationQuery{Modules: []search.ModuleFilter{f}}
		passes(t, q, selling(nil, []search.ModuleOffer{offer("Fuel Scoop", 5, search.RatingA, 100)}))
		// The cheap offer is of another class: no one offer meets both.
		breaks(t, "Fuel Scoop, class 5, rating A, at most 100 credits", q,
			selling(nil, []search.ModuleOffer{offer("Fuel Scoop", 1, search.RatingA, 50), offer("Fuel Scoop", 5, search.RatingA, 101)}))
		// Two filters that differ in their price alone are two.
		g := f
		g.MaxPrice = ptr(50)
		n, err := search.StationQuery{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{f, g, f}}.Normalize()
		if err != nil || len(n.Modules) != 2 {
			t.Errorf("%d module filters, %v; want the two that differ", len(n.Modules), err)
		}
		f.MaxPrice = ptr(0)
		refused(t, search.StationQuery{Modules: []search.ModuleFilter{f}},
			search.InvalidQueryError{Field: "Modules.MaxPrice", Problem: search.ProblemBelowMin, Value: "0"})
	})
	t.Run("no_price_meets_no_limit", func(t *testing.T) {
		unpriced := selling([]search.ShipOffer{{Name: "Python"}}, []search.ModuleOffer{{Name: "Fuel Scoop", Class: 5, Rating: search.RatingA}})
		ship, mod := unpriced, unpriced
		ship.Modules, mod.Ships = nil, nil
		breaks(t, "does not sell the ship Python", search.StationQuery{Ships: []string{"Python"}, MaxShipPrice: ptr(search.MaxPriceCR)}, ship)
		passes(t, search.StationQuery{Ships: []string{"Python"}}, ship)
		breaks(t, "Fuel Scoop", search.StationQuery{Modules: []search.ModuleFilter{{Name: "Fuel Scoop", MaxPrice: ptr(search.MaxPriceCR)}}}, mod)
		passes(t, search.StationQuery{Modules: []search.ModuleFilter{{Name: "Fuel Scoop"}}}, mod)
	})
	t.Run("a_ship_price_without_ships_is_refused", func(t *testing.T) {
		refused(t, search.StationQuery{MaxShipPrice: ptr(100)},
			search.InvalidQueryError{Field: "MaxShipPrice", Problem: search.ProblemNeedsOther, Value: "100", Other: "Ships"})
		refused(t, search.StationQuery{Modules: []search.ModuleFilter{{Name: "Fuel Scoop"}}, MaxShipPrice: ptr(100)},
			search.InvalidQueryError{Field: "MaxShipPrice", Problem: search.ProblemNeedsOther, Value: "100", Other: "Ships"})
		refused(t, search.StationQuery{Ships: []string{"Python"}, MaxShipPrice: ptr(-1)},
			search.InvalidQueryError{Field: "MaxShipPrice", Problem: search.ProblemNegative, Value: "-1"})
	})
}

// TestStationAllegiance checks a station search by allegiance, and that
// independent means a station the source gives none.
func TestStationAllegiance(t *testing.T) {
	station := func(a search.Allegiance, unknown string) search.Station {
		return search.Station{Name: "A", Class: search.ClassStation, Allegiance: a, UnknownAllegiance: unknown}
	}
	asking := func(as ...search.Allegiance) search.StationQuery { return search.StationQuery{Allegiances: as} }
	t.Run("any_of_several", func(t *testing.T) {
		q := asking(search.AllegianceEmpire, search.AllegianceAlliance, search.AllegianceEmpire)
		passes(t, q, station(search.AllegianceEmpire, ""), station(search.AllegianceAlliance, ""))
		breaks(t, "does not answer [empire alliance]", q, station(search.AllegianceFederation, ""))
		breaks(t, "does not answer", q, station("", ""))
		if q.AsksForNoAllegiance() {
			t.Error("a query for two allegiances asks for none")
		}
	})
	t.Run("independent_is_none_given", func(t *testing.T) {
		q := asking(search.AllegianceIndependent)
		passes(t, q, station("", ""))
		breaks(t, "does not answer [independent]", q, station(search.AllegianceFederation, ""))
		// The source's own word is a word, and not none.
		breaks(t, "does not answer [independent]", q, station(search.AllegianceIndependent, ""))
	})
	t.Run("an_unmapped_word_is_not_independent", func(t *testing.T) {
		breaks(t, "Frontline Solutions", asking(search.AllegianceIndependent), station("", "Frontline Solutions"))
		breaks(t, "Frontline Solutions", asking(search.AllegianceFederation), station("", "Frontline Solutions"))
	})
	t.Run("independent_with_another_is_refused", func(t *testing.T) {
		refused(t, asking(search.AllegianceFederation, search.AllegianceIndependent),
			search.InvalidQueryError{Field: "Allegiances", Problem: search.ProblemOnlyAlone, Value: "independent"})
		refused(t, asking("guardian"), search.InvalidQueryError{Field: "Allegiances", Problem: search.ProblemNotInSet, Value: "guardian"})
		// Given twice it is still alone.
		passes(t, asking(search.AllegianceIndependent, search.AllegianceIndependent), station("", ""))
	})
}

// TestBodyNames checks a body asked for by its name, in the three searches
// that take one.
func TestBodyNames(t *testing.T) {
	ctx := context.Background()
	named := func(names ...string) []search.NamedBody {
		var out []search.NamedBody
		for i, n := range names {
			out = append(out, search.NamedBody{ID: uint64(1)<<60 + uint64(i), Name: n})
		}
		return out
	}
	t.Run("every_spelling", func(t *testing.T) {
		src := rowSource()
		src.bodies = named("Example 1", "Example 1 a", "EXAMPLE 1")
		src.bodies = append(src.bodies, src.bodies[0]) // the lookup may repeat one
		want := []search.NamedBody{src.bodies[0], src.bodies[2]}
		src.bodyPage = search.BodyPage{Bodies: []search.Body{{Name: "Example 1"}, {Name: "EXAMPLE 1"}}}
		src.starPage = search.StarPage{Stars: []search.Star{{Name: "EXAMPLE 1"}}}
		svc := search.NewService(src, fixedNow)
		if _, err := svc.Bodies(ctx, search.BodyQuery{ReferenceSystem: "Sol", BodyName: " example 1 "}); err != nil {
			t.Fatal(err)
		}
		if _, err := svc.Stars(ctx, search.StarQuery{ReferenceSystem: "Sol", StarName: "example 1"}); err != nil {
			t.Fatal(err)
		}
		b, s := src.bodyQueries[0], src.starQueries[0]
		if !slices.Equal(b.NamedBodies, want) || !slices.Equal(s.NamedBodies, want) || b.BodyName != "Example 1" || s.StarName != "Example 1" {
			t.Errorf("the source got %q %v and %q %v, want both bodies %v", b.BodyName, b.NamedBodies, s.StarName, s.NamedBodies, want)
		}
		if got := b.SearchedBodyNames(); !slices.Equal(got, []string{"Example 1", "EXAMPLE 1"}) {
			t.Errorf("searched names = %q", got)
		}
		if !slices.Equal(src.bodyLooks, []string{"example 1", "example 1"}) {
			t.Errorf("lookups = %q, want one for each search, of the name alone", src.bodyLooks)
		}
	})
	t.Run("a_space_makes_another_body", func(t *testing.T) {
		src := rowSource()
		src.bodies = named("Example A 1", "ExampleA1", "Example A1")
		src.bodyPage = search.BodyPage{Bodies: []search.Body{{Name: "Example A1"}}}
		if _, err := search.NewService(src, fixedNow).Bodies(ctx, search.BodyQuery{ReferenceSystem: "Sol", BodyName: "example a1"}); err != nil {
			t.Fatal(err)
		}
		if got := src.bodyQueries[0].NamedBodies; !slices.Equal(got, src.bodies[2:]) {
			t.Errorf("resolved to %v, want the one body of that name", got)
		}
	})
	t.Run("unknown_name", func(t *testing.T) {
		src := rowSource()
		src.bodies = named("Example 1", "Example 2", "Example 1", "Example 3", "Example 4", "Example 5", "Example 6")
		svc := search.NewService(src, fixedNow)
		for _, run := range []func() error{
			func() error {
				_, err := svc.Stations(ctx, search.StationQuery{ReferenceSystem: "Sol", BodyName: "Exmple 1"})
				return err
			},
			func() error {
				_, err := svc.Bodies(ctx, search.BodyQuery{ReferenceSystem: "Sol", BodyName: "Exmple 1"})
				return err
			},
			func() error {
				_, err := svc.Stars(ctx, search.StarQuery{ReferenceSystem: "Sol", StarName: "Exmple 1"})
				return err
			},
		} {
			var unknown *search.UnknownNameError
			if err := run(); !errors.As(err, &unknown) {
				t.Fatalf("error = %v, want an *UnknownNameError", err)
			}
			want := []string{"Example 1", "Example 2", "Example 3", "Example 4", "Example 5", "Example 6"}[:search.MaxSuggestions]
			if unknown.Vocabulary != search.VocabBody || unknown.Name != "Exmple 1" || !slices.Equal(unknown.Suggestions, want) {
				t.Errorf("error = %+v, want the lookup's names, each once, as suggestions", unknown)
			}
		}
		if n := len(src.queries) + len(src.bodyQueries) + len(src.starQueries); n != 0 {
			t.Errorf("%d searches sent for a name the lookup does not know", n)
		}
		src.bodyErr = errors.New("down")
		if _, err := svc.Bodies(ctx, search.BodyQuery{ReferenceSystem: "Sol", BodyName: "Example 1"}); !errors.Is(err, src.bodyErr) {
			t.Errorf("error = %v, want the source's", err)
		}
	})
	onMercury := func(rows ...search.Station) (search.StationPage, *fakeSource, error) {
		src := rowSource()
		src.bodies = named("Mercury")
		src.page = search.StationPage{Stations: rows}
		p, err := search.NewService(src, fixedNow).Stations(ctx, search.StationQuery{ReferenceSystem: "Sol", BodyName: "mercury"})
		return p, src, err
	}
	t.Run("a_station_on_the_body", func(t *testing.T) {
		p, src, err := onMercury(search.Station{Name: "A", Class: search.ClassStation, Planetary: true, Body: "Mercury"})
		if err != nil || len(p.Stations) != 1 {
			t.Fatalf("%d rows, %v; want the station", len(p.Stations), err)
		}
		if got := src.queries[0]; got.BodyName != "Mercury" || !slices.Equal(got.NamedBodies, src.bodies) {
			t.Errorf("the source got %q, %v; want the body and its id", got.BodyName, got.NamedBodies)
		}
	})
	t.Run("a_station_in_space_fails", func(t *testing.T) {
		_, _, err := onMercury(search.Station{Name: "A", Class: search.ClassStation})
		isBreach(t, err, `is on the body ""`)
	})
	t.Run("another_body_fails", func(t *testing.T) {
		_, _, err := onMercury(search.Station{Name: "A", Class: search.ClassStation, Planetary: true, Body: "Venus"})
		isBreach(t, err, `is on the body "Venus"`)
		src := rowSource()
		src.bodies = named("Mercury")
		src.bodyPage = search.BodyPage{Bodies: []search.Body{{Name: "Mercury 2"}}}
		src.starPage = search.StarPage{Stars: []search.Star{{Name: "mercury"}}}
		svc := search.NewService(src, fixedNow)
		_, err = svc.Bodies(ctx, search.BodyQuery{ReferenceSystem: "Sol", BodyName: "Mercury"})
		isBreach(t, err, `is named "Mercury 2"`)
		_, err = svc.Stars(ctx, search.StarQuery{ReferenceSystem: "Sol", StarName: "Mercury"})
		isBreach(t, err, `is named "mercury"`)
	})
	t.Run("a_name_normalize_alone_prepared", func(t *testing.T) {
		n, err := search.BodyQuery{ReferenceSystem: "Sol", BodyName: " Example 1 "}.Normalize()
		if err != nil || !slices.Equal(n.SearchedBodyNames(), []string{"Example 1"}) {
			t.Errorf("searched names %q, %v; want the name as given", n.SearchedBodyNames(), err)
		}
		if got := (search.StarQuery{}).SearchedBodyNames(); got != nil {
			t.Errorf("a query with no name searches for %q", got)
		}
	})
}

// TestBodyTypeAndClasses checks a body asked for by its type and a star by its
// exact classes.
func TestBodyTypeAndClasses(t *testing.T) {
	ctx := context.Background()
	src := rowSource()
	svc := search.NewService(src, fixedNow)
	planets := search.BodyQuery{ReferenceSystem: "Sol", BodyType: search.BodyTypePlanet}
	src.bodyPage = search.BodyPage{Bodies: []search.Body{{Name: "A", Type: "Planet", TypeValue: search.BodyTypePlanet}}}
	if _, err := svc.Bodies(ctx, planets); err != nil {
		t.Error(err)
	}
	src.bodyPage = search.BodyPage{Bodies: []search.Body{{Name: "A", Type: "Barycentre"}}}
	_, err := svc.Bodies(ctx, planets)
	isBreach(t, err, `"Barycentre"`)
	_, err = svc.Bodies(ctx, search.BodyQuery{ReferenceSystem: "Sol", BodyType: "moon"})
	isRefusal(t, err, search.InvalidQueryError{Field: "BodyType", Problem: search.ProblemNotInSet, Value: "moon"})

	classes := search.StarQuery{ReferenceSystem: "Sol", SpectralClasses: []string{" m5", "M4", "M5"}, LuminosityClasses: []string{"va"}}
	src.starPage = search.StarPage{Stars: []search.Star{{Name: "A", SpectralClass: "M4", LuminosityClass: "Va"}}}
	if _, err := svc.Stars(ctx, classes); err != nil {
		t.Error(err)
	}
	if q := src.starQueries[0]; !slices.Equal(q.SpectralClasses, []string{"M5", "M4"}) || !slices.Equal(q.LuminosityClasses, []string{"Va"}) {
		t.Errorf("the source got %q and %q, want its own spellings, each once", q.SpectralClasses, q.LuminosityClasses)
	}
	src.starPage.Stars[0].SpectralClass = "M"
	_, err = svc.Stars(ctx, classes)
	isBreach(t, err, `spectral class "M"`)
	src.starPage.Stars[0] = search.Star{Name: "A", SpectralClass: "M5", LuminosityClass: "V"}
	_, err = svc.Stars(ctx, classes)
	isBreach(t, err, `luminosity class "V"`)

	sent := len(src.starQueries)
	_, err = svc.Stars(ctx, search.StarQuery{ReferenceSystem: "Sol", SpectralClasses: []string{"Q9"}, LuminosityClasses: []string{"Vq"}})
	var unknown *search.UnknownNamesError
	if !errors.As(err, &unknown) || len(unknown.Names) != 2 ||
		unknown.Names[0].Vocabulary != search.VocabSpectralClass || unknown.Names[1].Vocabulary != search.VocabLuminosityClass {
		t.Errorf("error = %v, want both unknown classes in one", err)
	}
	src.namesErr = errors.New("down")
	for _, q := range []search.StarQuery{{SpectralClasses: []string{"M5"}}, {LuminosityClasses: []string{"Va"}}} {
		q.ReferenceSystem = "Sol"
		if _, err := svc.Stars(ctx, q); !errors.Is(err, src.namesErr) {
			t.Errorf("error = %v, want the source's", err)
		}
	}
	many := make([]string, search.MaxStarClasses+1)
	for field, q := range map[string]search.StarQuery{"SpectralClasses": {SpectralClasses: many}, "LuminosityClasses": {LuminosityClasses: many}} {
		q.ReferenceSystem = "Sol"
		_, err := svc.Stars(ctx, q)
		isRefusal(t, err, search.InvalidQueryError{Field: field, Problem: search.ProblemAboveMax, Value: "11"})
	}
	if len(src.starQueries) != sent {
		t.Errorf("%d searches sent for refused queries", len(src.starQueries)-sent)
	}
}

// TestUpdatedAfterOfEveryQuery checks UpdatedAfter in the three searches that
// gained it: the window the source gets, a row at its edges and past them, a
// window that holds no whole second, and a query with no window, which is the
// caller's bug.
func TestUpdatedAfterOfEveryQuery(t *testing.T) {
	ctx := context.Background()
	since := time.Date(2026, 12, 1, 0, 0, 0, 0, time.FixedZone("", 3600))
	window := search.TimeWindow{From: since.UTC(), To: fixedNow()}
	// Each kind asks svc for records since after, the source answering with
	// one row updated at. It returns how many rows came back, the window the
	// source was asked with, and how many searches reached it.
	type kind struct {
		ask func(svc *search.Service, src *fakeSource, after, at time.Time) (rows int, err error)
		got func(src *fakeSource) (search.TimeWindow, bool, int)
		// unwindowed verifies a query that has the time and no window.
		unwindowed func() error
	}
	for name, k := range map[string]kind{
		"bodies": {
			func(svc *search.Service, src *fakeSource, after, at time.Time) (int, error) {
				src.bodyPage = search.BodyPage{Bodies: []search.Body{{Name: "A", UpdatedAt: at}}}
				p, err := svc.Bodies(ctx, search.BodyQuery{ReferenceSystem: "Sol", UpdatedAfter: after})
				return len(p.Bodies), err
			},
			func(src *fakeSource) (search.TimeWindow, bool, int) {
				w, ok := src.bodyQueries[0].UpdatedWindow()
				return w, ok, len(src.bodyQueries)
			},
			func() error {
				return search.VerifyBodies(search.BodyQuery{UpdatedAfter: since, Limit: 1}, search.BodyPage{})
			},
		},
		"stars": {
			func(svc *search.Service, src *fakeSource, after, at time.Time) (int, error) {
				src.starPage = search.StarPage{Stars: []search.Star{{Name: "A", UpdatedAt: at}}}
				p, err := svc.Stars(ctx, search.StarQuery{ReferenceSystem: "Sol", UpdatedAfter: after})
				return len(p.Stars), err
			},
			func(src *fakeSource) (search.TimeWindow, bool, int) {
				w, ok := src.starQueries[0].UpdatedWindow()
				return w, ok, len(src.starQueries)
			},
			func() error {
				return search.VerifyStars(search.StarQuery{UpdatedAfter: since, Limit: 1}, search.StarPage{})
			},
		},
		"systems": {
			func(svc *search.Service, src *fakeSource, after, at time.Time) (int, error) {
				src.systemPage = search.SystemPage{Systems: []search.SystemInfo{{Name: "A", UpdatedAt: at}}}
				p, err := svc.Systems(ctx, search.SystemQuery{ReferenceSystem: "Sol", UpdatedAfter: after})
				return len(p.Systems), err
			},
			func(src *fakeSource) (search.TimeWindow, bool, int) {
				w, ok := src.systemQueries[0].UpdatedWindow()
				return w, ok, len(src.systemQueries)
			},
			func() error {
				return search.VerifySystems(search.SystemQuery{UpdatedAfter: since, Limit: 1}, search.SystemPage{})
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			src := rowSource()
			svc := search.NewService(src, fixedNow)
			for _, at := range []time.Time{window.From, window.To} {
				if rows, err := k.ask(svc, src, since, at); err != nil || rows != 1 {
					t.Errorf("a record of %s: %d rows, %v; want it", at, rows, err)
				}
			}
			if w, ok, _ := k.got(src); !ok || w != window {
				t.Errorf("the source got the window %v (%t), want %v", w, ok, window)
			}
			for _, at := range []time.Time{window.From.Add(-time.Second), {}} {
				rows, err := k.ask(svc, src, since, at)
				isBreach(t, err, "record")
				if rows != 0 {
					t.Errorf("%d rows returned with the error", rows)
				}
			}
			_, _, sent := k.got(src)
			rows, err := k.ask(svc, src, fixedNow().Add(time.Hour), fixedNow())
			if _, _, n := k.got(src); err != nil || rows != 0 || n != sent {
				t.Errorf("since an hour from now: %d rows, %v, %d searches; want an empty page and no search", rows, err, n-sent)
			}
			var ce *search.SourceContractError
			if err := k.unwindowed(); err == nil || errors.As(err, &ce) {
				t.Errorf("no window: error = %v, want a plain one", err)
			}
		})
	}
	t.Run("an_empty_window_keeps_what_the_page_says", func(t *testing.T) {
		src := rowSource()
		src.factionNames = map[string][]string{"Mother Gaia": {"Mother Gaia"}}
		p, err := search.NewService(src, fixedNow).Systems(ctx, search.SystemQuery{
			ReferenceSystem: "Sol", FactionsAbsent: []string{"Mother Gaia"}, UpdatedAfter: fixedNow().Add(time.Hour)})
		if err != nil || p.Absent == nil || *p.Absent != (search.AbsentScan{}) || p.Reference != sol {
			t.Errorf("page %+v, %v; want an empty one that says no system was looked at", p, err)
		}
	})
}
