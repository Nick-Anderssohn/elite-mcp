package commander

import (
	"context"
	"reflect"
	"slices"
	"testing"
)

// The made-up market ids of the market tests.
const (
	fileMarket MarketID = 3000000001
	elseMarket MarketID = 3000000002
)

// marketItem returns a commodity of a market file with a stock and a demand,
// and nothing else given.
func marketItem(name string, stock, demand int64) MarketItem {
	return MarketItem{Name: name, Stock: Some(stock), Demand: Some(demand)}
}

// marketFile returns a Market.json written at a minute, of Abraham Lincoln,
// an Orbis in Sol, of a market id, with items.
func marketFile(minutes int, id Opt[MarketID], items ...MarketItem) SideFile[MarketFile] {
	return SideFile[MarketFile]{State: SidePresent, At: at(minutes), Value: MarketFile{
		MarketID: id, Station: Some("Abraham Lincoln"), StationType: Some("Orbis"), System: Some("Sol"),
		Items: items,
	}}
}

// dockedOfMarket returns a Docked at a station of Sol, of a market id.
func dockedOfMarket(minutes int, station string, id Opt[MarketID]) Docked {
	return Docked{Stamp: st(minutes), System: Some("Sol"), StationName: station, StationType: Some("Orbis"), MarketID: id}
}

// onFootIn returns a Located of an on-foot login in a station of Sol, which
// names the station as its body, with a market id or none.
func onFootIn(minutes int, station string, id Opt[MarketID]) Located {
	return Located{Stamp: st(minutes), System: "Sol", Body: Some(station), BodyType: Some("Station"),
		Docked: Some(false), OnFoot: Some(true), MarketID: id}
}

// askMarket asks Market of a Tracker and fails the test on an error.
func askMarket(t *testing.T, tr *Tracker) MarketView {
	t.Helper()
	v, err := tr.Market(t.Context())
	if err != nil {
		t.Fatalf("Market: %v", err)
	}
	return v
}

// marketFrom asks Market of a Tracker over files, oldest first, with a
// Market.json, and checks that the question read Market.json once and no
// other side file.
func marketFrom(t *testing.T, f SideFile[MarketFile], files ...*fakeFile) (MarketView, *fakeSource) {
	t.Helper()
	src := source(files...)
	src.market = f
	v := askMarket(t, track(src))
	if src.marketCalls != 1 || src.statusCalls+src.modulePowerCalls+src.routeCalls+src.cargoCalls != 0 {
		t.Errorf("side files read: market %d, others %d; want Market.json once and no other",
			src.marketCalls, src.statusCalls+src.modulePowerCalls+src.routeCalls+src.cargoCalls)
	}
	return v, src
}

// dockedHere is a session in Sol followed by a docking at Abraham Lincoln, of
// fileMarket, in one file.
func dockedHere() *fakeFile {
	return file(0, append(session(0, pilot, pilotFID, "Sol", 1000), dockedOfMarket(5, "Abraham Lincoln", Some(fileMarket)))...)
}

// rowCodes returns the codes of rows, in order.
func rowCodes(rows []MarketRow) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.Code
	}
	return out
}

// marketWarnings returns the warnings of a list that name Market.json.
func marketWarnings(ws []Warning) []Warning {
	var out []Warning
	for _, w := range ws {
		if w.File == MarketSideFile {
			out = append(out, w)
		}
	}
	return out
}

func TestMarketLimits(t *testing.T) {
	if DefaultMarketRows != 100 || MaxMarketRows != 100 {
		t.Errorf("limits %d and %d, want 100 and 100", DefaultMarketRows, MaxMarketRows)
	}
}

// TestMarket checks the judge of Market.json and the needs of the question:
// the market not known for a file absent, not ready, unusable, with no
// commander or of another commander; the commodities traded in the file's
// order, the others counted, every figure as written; the station as the
// file names it; and whether the player is at its station, by market id
// alone, from a walk that reaches no further than a place and the station's
// market id need.
func TestMarket(t *testing.T) {
	gold := marketItem("$gold_name;", 1200, 1)
	present := marketFile(10, Some(fileMarket), gold)

	t.Run("absent", func(t *testing.T) {
		v, _ := marketFrom(t, SideFile[MarketFile]{}, dockedHere())
		if !reflect.DeepEqual(v.Market, Market{Known: NotWrittenYet}) || len(v.Warnings) != 0 {
			t.Errorf("market %+v, warnings %+v; want not written yet with no warning", v.Market, v.Warnings)
		}
	})
	t.Run("not_ready", func(t *testing.T) {
		v, _ := marketFrom(t, SideFile[MarketFile]{State: SideNotReady}, dockedHere())
		if !reflect.DeepEqual(v.Market, Market{Known: NotWrittenYet}) {
			t.Errorf("market %+v, want not written yet", v.Market)
		}
		if want := []Warning{{Kind: WarnSideFileNotReady, File: MarketSideFile}}; !reflect.DeepEqual(v.Warnings, want) {
			t.Errorf("warnings %+v, want %+v", v.Warnings, want)
		}
	})
	t.Run("unusable", func(t *testing.T) {
		v, _ := marketFrom(t, SideFile[MarketFile]{State: SideUnusable}, dockedHere())
		if !reflect.DeepEqual(v.Market, Market{Known: NotWrittenYet}) {
			t.Errorf("market %+v, want not written yet", v.Market)
		}
		if want := []Warning{{Kind: WarnSideFileUnusable, File: MarketSideFile}}; !reflect.DeepEqual(v.Warnings, want) {
			t.Errorf("warnings %+v, want %+v", v.Warnings, want)
		}
	})
	t.Run("no_commander", func(t *testing.T) {
		v, _ := marketFrom(t, present, file(0, locatedIn(1, "Sol")))
		if !reflect.DeepEqual(v.Market, Market{Known: NotInJournals}) || len(marketWarnings(v.Warnings)) != 0 {
			t.Errorf("market %+v, warnings %+v; want not in the journals, the walk's reason, with no warning", v.Market, v.Warnings)
		}
	})
	t.Run("of_another_commander", func(t *testing.T) {
		discarded := []Warning{{Kind: WarnSideFileOfAnotherCommander, File: MarketSideFile}}
		for name, events := range map[string][]Event{
			// Written while the other commander played.
			"written_while_another_played": append(session(0, other, otherFID, "Achenar", 9000), session(20, pilot, pilotFID, "Sol", 1000)...),
			// Written while this commander played, and another played after.
			"another_played_after": slices.Concat(session(0, pilot, pilotFID, "Sol", 1000), session(15, other, otherFID, "Achenar", 9000),
				session(30, pilot, pilotFID, "Sol", 1000)),
		} {
			v, _ := marketFrom(t, present, file(0, events...))
			if !reflect.DeepEqual(v.Market, Market{Known: NotWrittenYet}) {
				t.Errorf("%s: market %+v, want not written yet", name, v.Market)
			}
			if got := marketWarnings(v.Warnings); !reflect.DeepEqual(got, discarded) {
				t.Errorf("%s: warnings %+v, want %+v", name, got, discarded)
			}
		}
		// This commander's own file is used.
		v, _ := marketFrom(t, marketFile(25, Some(fileMarket), gold),
			file(0, append(session(0, other, otherFID, "Achenar", 9000), session(20, pilot, pilotFID, "Sol", 1000)...)...))
		if v.Market.Known != KnownYes || len(marketWarnings(v.Warnings)) != 0 {
			t.Errorf("market %+v, warnings %+v; want this commander's own file used", v.Market, v.Warnings)
		}
	})
	t.Run("traded_and_not", func(t *testing.T) {
		v, _ := marketFrom(t, marketFile(10, Some(fileMarket),
			gold,
			marketItem("$bauxite_name;", 0, 0),
			marketItem("$tobacco_name;", 0, 2400),
			MarketItem{Name: "$narcotics_name;", BuyPrice: Some[int64](9800), SellPrice: Some[int64](9600)}, // neither given
			marketItem("$water_name;", -5, 0),                            // below 0
			MarketItem{Name: "$tritium_name;", Demand: Some[int64](800)}, // the demand alone
			MarketItem{Name: "$silver_name;", Stock: Some[int64](300)},   // the stock alone
		), dockedHere())
		m := v.Market
		if m.Known != KnownYes {
			t.Fatalf("market %+v, want known", m)
		}
		if got, want := rowCodes(m.Rows), []string{"gold", "tobacco", "tritium", "silver"}; !slices.Equal(got, want) {
			t.Errorf("rows %v, want %v", got, want)
		}
		if m.NotTraded != 3 {
			t.Errorf("not traded %d, want 3", m.NotTraded)
		}
		// None traded: no row, every item counted.
		v, _ = marketFrom(t, marketFile(10, Some(fileMarket), marketItem("$bauxite_name;", 0, 0)), dockedHere())
		if len(v.Market.Rows) != 0 || v.Market.NotTraded != 1 || v.Market.Known != KnownYes {
			t.Errorf("market %+v, want known with no row and 1 not traded", v.Market)
		}
		// An empty list: known, no row, none left out.
		v, _ = marketFrom(t, marketFile(10, Some(fileMarket)), dockedHere())
		if len(v.Market.Rows) != 0 || v.Market.NotTraded != 0 || v.Market.Known != KnownYes {
			t.Errorf("market %+v, want known with no row and none not traded", v.Market)
		}
	})
	t.Run("the_files_order", func(t *testing.T) {
		v, _ := marketFrom(t, marketFile(10, Some(fileMarket),
			marketItem("$water_name;", 0, 15000),
			marketItem("$bauxite_name;", 0, 0),
			gold,
			marketItem("$tritium_name;", 0, 800),
			marketItem("$aluminium_name;", 40, 1),
		), dockedHere())
		if got, want := rowCodes(v.Market.Rows), []string{"water", "gold", "tritium", "aluminium"}; !slices.Equal(got, want) {
			t.Errorf("rows %v, want the file's order %v", got, want)
		}
	})
	t.Run("figures_as_written", func(t *testing.T) {
		whole := MarketItem{
			Name: "$tobacco_name;", DisplayName: Some("Tobacco"),
			Category: Some("$MARKET_category_drugs;"), CategoryText: Some("Legal Drugs"),
			BuyPrice: Some[int64](0), SellPrice: Some[int64](5300), MeanPrice: Some[int64](-7),
			Stock: Some[int64](0), Demand: Some[int64](9_999_999_999), StockBracket: Some[int64](0), DemandBracket: Some[int64](3),
			Producer: Some(false), Consumer: Some(true), Rare: Some(false), IllegalElsewhere: Some(true),
		}
		sparse := MarketItem{Name: "$gold_name;", Stock: Some[int64](5)}
		v, _ := marketFrom(t, marketFile(10, Some(fileMarket), whole, sparse), dockedHere())
		want := []MarketRow{
			{
				Code: "tobacco", DisplayName: Some("Tobacco"),
				Category: Some("market_category_drugs"), CategoryText: Some("Legal Drugs"),
				BuyPrice: Some[int64](0), SellPrice: Some[int64](5300), MeanPrice: Some[int64](-7),
				Stock: Some[int64](0), Demand: Some[int64](9_999_999_999), StockBracket: Some[int64](0), DemandBracket: Some[int64](3),
				Producer: Some(false), Consumer: Some(true), Rare: Some(false), IllegalElsewhere: Some(true),
			},
			// What the file leaves out is not given: nothing is filled in.
			{Code: "gold", Stock: Some[int64](5)},
		}
		if !reflect.DeepEqual(v.Market.Rows, want) {
			t.Errorf("rows\n%+v\nwant\n%+v", v.Market.Rows, want)
		}
	})
	t.Run("codes_in_normal_form", func(t *testing.T) {
		v, _ := marketFrom(t, marketFile(10, Some(fileMarket),
			MarketItem{Name: "$Gold_Name;", Category: Some("$MARKET_category_metals;"), Stock: Some[int64](1)},
			MarketItem{Name: "Tritium", Demand: Some[int64](1)},
		), dockedHere())
		r := v.Market.Rows
		if len(r) != 2 || r[0].Code != "gold" || r[0].Category != Some("market_category_metals") || r[1].Code != "tritium" || r[1].Category.Given {
			t.Errorf("rows %+v; want gold of market_category_metals, and tritium of no category", r)
		}
	})
	t.Run("station_name_as_the_file_gives_it", func(t *testing.T) {
		// The journal gives the station a display text, which the state
		// keeps by its name: the market's station is still named as the file
		// names it.
		docked := dockedOfMarket(5, "Abraham Lincoln", Some(fileMarket))
		docked.StationText = Some("Made Up Text")
		f := file(0, append(session(0, pilot, pilotFID, "Sol", 1000), docked)...)
		v, _ := marketFrom(t, present, f)
		m := v.Market
		if m.Station != Some("Abraham Lincoln") || m.StationType != Some("Orbis") || m.System != Some("Sol") {
			t.Errorf("station %+v, type %+v, system %+v; want Abraham Lincoln, an Orbis in Sol, as the file writes them",
				m.Station, m.StationType, m.System)
		}
		if !m.AsOf.Equal(at(10)) {
			t.Errorf("as of %v, want the file's own time %v", m.AsOf, at(10))
		}
		// A file that names no station, type or system gives none.
		bare := SideFile[MarketFile]{State: SidePresent, At: at(10), Value: MarketFile{MarketID: Some(fileMarket), Items: []MarketItem{gold}}}
		v, _ = marketFrom(t, bare, dockedHere())
		if m := v.Market; m.Known != KnownYes || m.Station.Given || m.StationType.Given || m.System.Given {
			t.Errorf("market %+v; want known, with no station, type or system", m)
		}
	})
	t.Run("display_text_of_the_file", func(t *testing.T) {
		f := marketFile(10, Some(fileMarket), gold)
		f.Value.Station = Some("$made_up_station:#INDEX=1;")
		f.Value.StationText = Some("Made Up Ship")
		v, _ := marketFrom(t, f, dockedHere())
		if v.Market.Station != Some("Made Up Ship") {
			t.Errorf("station %+v, want the file's display text", v.Market.Station)
		}
		// The text alone names it.
		f.Value.Station = Opt[string]{}
		v, _ = marketFrom(t, f, dockedHere())
		if v.Market.Station != Some("Made Up Ship") {
			t.Errorf("station %+v, want the file's display text", v.Market.Station)
		}
	})
	t.Run("does_not_depend_on_what_was_asked_before", func(t *testing.T) {
		folders := map[string]func() *fakeSource{
			// An on-foot login at the station of a Docked in an older file:
			// the login's line gives no market id.
			"on_foot_login_at_an_older_docking": func() *fakeSource {
				return source(
					file(-1, append(session(-1440, pilot, pilotFID, "Sol", 1000),
						dockedOfMarket(-1430, "Abraham Lincoln", Some(fileMarket)), GameClosed{Stamp: st(-1420)})...),
					file(0, login(0, pilot, pilotFID), loadedIn(0, pilot, pilotFID, "FlightSuit", 1000),
						onFootIn(1, "Abraham Lincoln", Opt[MarketID]{}), LoginListsArrived{Stamp: st(1)}),
				)
			},
			// The same, at the station of another market.
			"on_foot_login_at_another_market": func() *fakeSource {
				return source(
					file(-1, append(session(-1440, pilot, pilotFID, "Sol", 1000),
						dockedOfMarket(-1430, "Abraham Lincoln", Some(elseMarket)), GameClosed{Stamp: st(-1420)})...),
					file(0, login(0, pilot, pilotFID), loadedIn(0, pilot, pilotFID, "FlightSuit", 1000),
						onFootIn(1, "Abraham Lincoln", Opt[MarketID]{}), LoginListsArrived{Stamp: st(1)}),
				)
			},
			// Docked in the newest file, with older files left.
			"docked": func() *fakeSource {
				return source(file(-1, session(-1440, pilot, pilotFID, "Sol", 1000)...), dockedHere())
			},
			// In space, with older files left.
			"in_space": func() *fakeSource {
				return source(file(-1, append(session(-1440, pilot, pilotFID, "Sol", 1000),
					dockedOfMarket(-1430, "Abraham Lincoln", Some(fileMarket)))...),
					file(0, session(0, pilot, pilotFID, "Sol", 1000)...))
			},
		}
		for name, folder := range folders {
			ask := func(before func(*Tracker)) Market {
				src := folder()
				src.market = present
				tr := track(src)
				before(tr)
				return askMarket(t, tr).Market
			}
			alone := ask(func(*Tracker) {})
			after := ask(func(tr *Tracker) {
				if _, err := tr.FinesAndBounties(t.Context()); err != nil {
					t.Fatalf("FinesAndBounties: %v", err)
				}
			})
			if !reflect.DeepEqual(alone, after) {
				t.Errorf("%s: asked alone %+v, after the whole look-back %+v", name, alone, after)
			}
			if alone.Known != KnownYes || alone.PlayerAtStationKnown != KnownYes {
				t.Errorf("%s: market %+v, want known with whether the player is there", name, alone)
			}
		}
		// The first case is at the file's station, the second is not.
		src := folders["on_foot_login_at_an_older_docking"]()
		src.market = present
		if m := askMarket(t, track(src)).Market; !m.PlayerAtStation {
			t.Errorf("market %+v, want the player at its station", m)
		}
	})
	t.Run("here_docked", func(t *testing.T) {
		v, _ := marketFrom(t, present, dockedHere())
		if m := v.Market; m.PlayerAtStationKnown != KnownYes || !m.PlayerAtStation {
			t.Errorf("at the station %v (%v), want true", m.PlayerAtStation, m.PlayerAtStationKnown)
		}
	})
	t.Run("here_on_foot", func(t *testing.T) {
		for name, events := range map[string][]Event{
			"login_on_foot": {login(0, pilot, pilotFID), loadedIn(0, pilot, pilotFID, "FlightSuit", 1000),
				onFootIn(1, "Abraham Lincoln", Some(fileMarket)), LoginListsArrived{Stamp: st(1)}},
			"disembarked": append(session(0, pilot, pilotFID, "Sol", 1000), dockedOfMarket(5, "Abraham Lincoln", Some(fileMarket)),
				Disembarked{Stamp: st(6), OnStation: Some(true), System: Some("Sol"), StationName: Some("Abraham Lincoln"),
					MarketID: Some(fileMarket)}),
		} {
			v, _ := marketFrom(t, present, file(0, events...))
			if m := v.Market; m.PlayerAtStationKnown != KnownYes || !m.PlayerAtStation {
				t.Errorf("%s: at the station %v (%v), want true", name, m.PlayerAtStation, m.PlayerAtStationKnown)
			}
		}
	})
	t.Run("another_station", func(t *testing.T) {
		f := file(0, append(session(0, pilot, pilotFID, "Sol", 1000), dockedOfMarket(5, "Made Up Port", Some(elseMarket)))...)
		v, _ := marketFrom(t, present, f)
		m := v.Market
		if m.PlayerAtStationKnown != KnownYes || m.PlayerAtStation {
			t.Errorf("at the station %v (%v), want false", m.PlayerAtStation, m.PlayerAtStationKnown)
		}
		// The market is still the file's.
		if m.Known != KnownYes || m.Station != Some("Abraham Lincoln") || !slices.Equal(rowCodes(m.Rows), []string{"gold"}) {
			t.Errorf("market %+v, want the file's", m)
		}
	})
	t.Run("at_no_station", func(t *testing.T) {
		for name, events := range map[string][]Event{
			"in_space": session(0, pilot, pilotFID, "Sol", 1000),
			"undocked": append(session(0, pilot, pilotFID, "Sol", 1000), dockedOfMarket(5, "Abraham Lincoln", Some(fileMarket)),
				Undocked{Stamp: st(6), StationName: Some("Abraham Lincoln"), MarketID: Some(fileMarket)}),
			"jumped": append(session(0, pilot, pilotFID, "Sol", 1000), dockedOfMarket(5, "Abraham Lincoln", Some(fileMarket)),
				Undocked{Stamp: st(6)}, jumped(8, "Alpha Centauri")),
			"on_foot_on_a_planet": append(session(0, pilot, pilotFID, "Sol", 1000),
				Disembarked{Stamp: st(6), OnPlanet: Some(true), System: Some("Sol"), Body: Some("Earth")}),
			"died": append(session(0, pilot, pilotFID, "Sol", 1000), dockedOfMarket(5, "Abraham Lincoln", Some(fileMarket)), Died{Stamp: st(6)}),
		} {
			v, _ := marketFrom(t, present, file(0, events...))
			if m := v.Market; m.PlayerAtStationKnown != KnownYes || m.PlayerAtStation {
				t.Errorf("%s: at the station %v (%v), want false", name, m.PlayerAtStation, m.PlayerAtStationKnown)
			}
		}
	})
	t.Run("place_not_known", func(t *testing.T) {
		f := file(0, login(0, pilot, pilotFID), loadedShip(0, pilot, pilotFID, 1000), LoginListsArrived{Stamp: st(1)})
		v, _ := marketFrom(t, present, f)
		m := v.Market
		if m.Known != KnownYes || m.PlayerAtStationKnown != NotInJournals || m.PlayerAtStation {
			t.Errorf("market %+v; want known, and whether the player is there not in the journals, the place's reason", m)
		}
		// While the login arrives the place is not written yet.
		f = file(0, login(0, pilot, pilotFID), loadedShip(0, pilot, pilotFID, 1000))
		v, _ = marketFrom(t, present, f)
		if m := v.Market; m.Known != KnownYes || m.PlayerAtStationKnown != NotWrittenYet {
			t.Errorf("market %+v; want known, and whether the player is there not written yet", m)
		}
	})
	t.Run("file_gives_no_market_id", func(t *testing.T) {
		v, _ := marketFrom(t, marketFile(10, Opt[MarketID]{}, gold), dockedHere())
		if m := v.Market; m.Known != KnownYes || m.PlayerAtStationKnown != MarketIDNotGiven || m.PlayerAtStation {
			t.Errorf("market %+v; want known, and whether the player is there open: market id not given", m)
		}
		// Even at no station: the file's id is judged first.
		v, _ = marketFrom(t, marketFile(10, Opt[MarketID]{}, gold), file(0, session(0, pilot, pilotFID, "Sol", 1000)...))
		if m := v.Market; m.PlayerAtStationKnown != MarketIDNotGiven {
			t.Errorf("market %+v; want market id not given", m)
		}
	})
	t.Run("station_gives_no_market_id", func(t *testing.T) {
		// No line of the station gives its market id: the walk reads every
		// file, and the judgement is left open.
		v, src := marketFrom(t, present,
			file(-1, session(-1440, pilot, pilotFID, "Sol", 1000)...),
			file(0, append(session(0, pilot, pilotFID, "Sol", 1000), dockedOfMarket(5, "Abraham Lincoln", Opt[MarketID]{}))...))
		if m := v.Market; m.Known != KnownYes || m.PlayerAtStationKnown != MarketIDNotGiven || m.PlayerAtStation {
			t.Errorf("market %+v; want known, and whether the player is there open: market id not given", m)
		}
		if v.Counts.FilesWalked != 2 || src.olderCalls != 2 {
			t.Errorf("%d files walked, %d Older calls; want both files and the end of the journals", v.Counts.FilesWalked, src.olderCalls)
		}
	})
	t.Run("same_name_another_market", func(t *testing.T) {
		f := file(0, append(session(0, pilot, pilotFID, "Sol", 1000), dockedOfMarket(5, "Abraham Lincoln", Some(elseMarket)))...)
		v, _ := marketFrom(t, present, f)
		if m := v.Market; m.PlayerAtStationKnown != KnownYes || m.PlayerAtStation {
			t.Errorf("a station of the file's name but another market: at the station %v (%v), want false",
				m.PlayerAtStation, m.PlayerAtStationKnown)
		}
	})
	t.Run("another_name_same_market", func(t *testing.T) {
		f := file(0, append(session(0, pilot, pilotFID, "Sol", 1000), dockedOfMarket(5, "Made Up Port", Some(fileMarket)))...)
		v, _ := marketFrom(t, present, f)
		if m := v.Market; m.PlayerAtStationKnown != KnownYes || !m.PlayerAtStation {
			t.Errorf("a station of another name but the file's market: at the station %v (%v), want true",
				m.PlayerAtStation, m.PlayerAtStationKnown)
		}
	})
	t.Run("no_walk_to_the_files_time", func(t *testing.T) {
		// The file is days older than the newest journal file, which holds
		// the login, the place and the station's market id: no older file is
		// read for it.
		old := marketFile(-3*1440, Some(fileMarket), gold)
		v, src := marketFrom(t, old,
			file(-4, session(-4*1440, pilot, pilotFID, "Sol", 1000)...),
			file(-3, session(-3*1440, pilot, pilotFID, "Sol", 1000)...),
			dockedHere())
		if src.olderCalls != 0 || v.Counts.FilesWalked != 1 {
			t.Errorf("%d Older calls, %d files walked; want the newest file alone", src.olderCalls, v.Counts.FilesWalked)
		}
		if m := v.Market; m.Known != KnownYes || !m.AsOf.Equal(at(-3*1440)) || !m.PlayerAtStation {
			t.Errorf("market %+v; want the old file used, of the station the player is at", m)
		}
		// Nor in space.
		v, src = marketFrom(t, old,
			file(-4, session(-4*1440, pilot, pilotFID, "Sol", 1000)...),
			file(0, session(0, pilot, pilotFID, "Sol", 1000)...))
		if src.olderCalls != 0 || v.Counts.FilesWalked != 1 || v.Market.Known != KnownYes {
			t.Errorf("%d Older calls, %d files walked, market %+v; want the newest file alone", src.olderCalls, v.Counts.FilesWalked, v.Market)
		}
	})
}

// TestMarketFileIsReadByTheMarketQuestionAlone asks every question that takes
// a context alone, found by reflection so that a question added later is
// asked too, each of a Tracker of its own over a folder with a Market.json,
// and checks that Market reads the file once and no other question reads it.
func TestMarketFileIsReadByTheMarketQuestionAlone(t *testing.T) {
	ctxType := reflect.TypeFor[context.Context]()
	errType := reflect.TypeFor[error]()
	trType := reflect.TypeFor[*Tracker]()
	asked := 0
	for i := range trType.NumMethod() {
		m := trType.Method(i)
		ft := m.Type // the receiver is its first argument
		if ft.NumIn() != 2 || ft.In(1) != ctxType || ft.NumOut() != 2 || ft.Out(1) != errType {
			continue
		}
		src := source(dockedHere())
		src.market = marketFile(10, Some(fileMarket), marketItem("$gold_name;", 1200, 1))
		res := reflect.ValueOf(track(src)).Method(i).Call([]reflect.Value{reflect.ValueOf(t.Context())})
		if err, _ := res[1].Interface().(error); err != nil {
			t.Fatalf("%s: %v", m.Name, err)
		}
		asked++
		want := 0
		if m.Name == "Market" {
			want = 1
		}
		if src.marketCalls != want {
			t.Errorf("%s read Market.json %d times, want %d", m.Name, src.marketCalls, want)
		}
	}
	if asked < 2 {
		t.Fatalf("asked %d questions; the reflection found too few", asked)
	}
}
