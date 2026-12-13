package journal

import (
	"encoding/json"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestDecodeTrades checks that the two market trade lines decode to their
// events: each figure as the line holds it, the display name beside the
// code, each mark of a sale given only for a JSON true or false, and a line
// that lacks its commodity, its count or a figure, or holds a value of the
// wrong type in one, dropped.
func TestDecodeTrades(t *testing.T) {
	at := clock(2026, 12, 1, 18, 0)
	stamp := commander.Stamp{At: at}
	market := commander.Some(commander.MarketID(journaltest.DefaultMarketID))
	yes, no := commander.Some(true), commander.Some(false)

	// check decodes a line that must give exactly want.
	check := func(t *testing.T, line string, want commander.Event) {
		t.Helper()
		if got := decodeOne(t, line); !reflect.DeepEqual(got, want) {
			t.Errorf("decoded\n%+v\nwant\n%+v\nfrom %s", got, want, line)
		}
	}
	// dropped checks that a line is known and dropped, with no event.
	dropped := func(t *testing.T, line string) {
		t.Helper()
		if events, known, ok := decodeLine([]byte(line)); !known || ok || events != nil {
			t.Errorf("known=%v ok=%v and %d events, want the line dropped: %s", known, ok, len(events), line)
		}
	}
	// sold is the default sale, at the line's time, with the marks given.
	sold := func(black, stolen, illegal commander.Opt[bool]) commander.CommoditySold {
		return commander.CommoditySold{Stamp: stamp, Code: journaltest.DefaultCommodity, Count: journaltest.DefaultTradeCount,
			Price: journaltest.DefaultSellPrice, Total: journaltest.DefaultSellTotal, MarketID: market,
			AvgPricePaid: journaltest.DefaultAvgPricePaid, BlackMarket: black, Stolen: stolen, Illegal: illegal}
	}
	// sale decodes a sale that must be kept.
	sale := func(t *testing.T, s journaltest.MarketSell) commander.CommoditySold {
		t.Helper()
		got, isSale := decodeOne(t, s.Line()).(commander.CommoditySold)
		if !isSale {
			t.Fatalf("a MarketSell line did not give a CommoditySold")
		}
		return got
	}
	var none commander.Opt[bool]

	t.Run("a_purchase", func(t *testing.T) {
		check(t, journaltest.MarketBuy{At: at, MarketID: 3000000077, Type: "Tritium", TypeLocalised: "Made Up Fuel", Count: 25,
			BuyPrice: 40000, TotalCost: 1000000}.Line(),
			commander.CommodityBought{Stamp: stamp, Code: "Tritium", Name: commander.Some("Made Up Fuel"), Count: 25, Price: 40000,
				Total: 1000000, MarketID: commander.Some(commander.MarketID(3000000077))})
	})
	t.Run("a_sale", func(t *testing.T) {
		check(t, journaltest.MarketSell{At: at, Type: "palladium", Count: 3, SellPrice: 50000, TotalSale: 150000, AvgPricePaid: 45000}.Line(),
			commander.CommoditySold{Stamp: stamp, Code: "palladium", Count: 3, Price: 50000, Total: 150000, MarketID: market, AvgPricePaid: 45000})
	})
	t.Run("every_mark", func(t *testing.T) {
		check(t, journaltest.MarketSell{At: at, BlackMarket: true, StolenGoods: true, IllegalGoods: true}.Line(), sold(yes, yes, yes))
		check(t, journaltest.MarketSell{At: at, StolenGoods: true}.Line(), sold(none, yes, none))
		check(t, journaltest.MarketSell{At: at, BlackMarket: true}.Line(), sold(yes, none, none))
		check(t, journaltest.MarketSell{At: at, IllegalGoods: true}.Line(), sold(none, none, yes))
	})
	t.Run("a_mark_given_false", func(t *testing.T) {
		check(t, journaltest.MarketSell{At: at, BlackMarket: false, StolenGoods: false, IllegalGoods: false}.Line(), sold(no, no, no))
		check(t, journaltest.MarketSell{At: at, BlackMarket: false, IllegalGoods: true}.Line(), sold(no, none, yes))
	})
	t.Run("a_mark_left_out_is_not_given", func(t *testing.T) {
		check(t, journaltest.MarketSell{At: at}.Line(), sold(none, none, none))
		every := journaltest.Every()["MarketSell"]
		for _, mark := range []string{"BlackMarket", "StolenGoods", "IllegalGoods"} {
			got, _ := decodeOne(t, every(mark)).(commander.CommoditySold)
			marks := map[string]commander.Opt[bool]{"BlackMarket": got.BlackMarket, "StolenGoods": got.Stolen, "IllegalGoods": got.Illegal}
			for key, value := range marks {
				want := yes
				if key == mark {
					want = none
				}
				if value != want {
					t.Errorf("a sale without %s: %s = %+v, want %+v", mark, key, value, want)
				}
			}
		}
	})
	t.Run("a_mark_of_another_type_is_not_given", func(t *testing.T) {
		for _, value := range []any{"true", 1, 0, json.RawMessage("null"), []bool{true}, map[string]any{}} {
			got := sale(t, journaltest.MarketSell{At: at, BlackMarket: value, StolenGoods: value, IllegalGoods: value})
			if want := sold(none, none, none); !reflect.DeepEqual(got, want) {
				t.Errorf("marks written as %v: %+v, want the sale with no mark", value, got)
			}
		}
	})
	t.Run("a_display_name_beside_the_code", func(t *testing.T) {
		buy := decodeOne(t, journaltest.MarketBuy{At: at, Type: "$basicnarcotics_name;", TypeLocalised: "Made Up Name"}.Line()).(commander.CommodityBought)
		if buy.Code != "$basicnarcotics_name;" || buy.Name != commander.Some("Made Up Name") {
			t.Errorf("a purchase with a display name: code %q, name %+v; want the code as written and the name beside it", buy.Code, buy.Name)
		}
		got := sale(t, journaltest.MarketSell{At: at, Type: "BasicNarcotics", TypeLocalised: "Made Up Name"})
		if got.Code != "BasicNarcotics" || got.Name != commander.Some("Made Up Name") {
			t.Errorf("a sale with a display name: code %q, name %+v; want the code as written and the name beside it", got.Code, got.Name)
		}
	})
	t.Run("a_blank_display_name", func(t *testing.T) {
		for _, value := range []any{"", "   ", 7, json.RawMessage("null"), []string{"Gold"}, true} {
			buy := decodeOne(t, journaltest.MarketBuy{At: at, TypeLocalised: value}.Line()).(commander.CommodityBought)
			if buy.Name.Given || buy.Code != journaltest.DefaultCommodity {
				t.Errorf("a purchase whose display name is %v = %+v, want the code and no name", value, buy)
			}
			if got := sale(t, journaltest.MarketSell{At: at, TypeLocalised: value}); got.Name.Given || got.Code != journaltest.DefaultCommodity {
				t.Errorf("a sale whose display name is %v = %+v, want the code and no name", value, got)
			}
		}
	})
	t.Run("no_market", func(t *testing.T) {
		buy := decodeOne(t, journaltest.MarketBuy{At: at, Omit: []string{"MarketID"}}.Line()).(commander.CommodityBought)
		if buy.MarketID.Given {
			t.Errorf("a purchase with no market gave one: %+v", buy)
		}
		if got := sale(t, journaltest.MarketSell{At: at, Omit: []string{"MarketID"}}); got.MarketID.Given {
			t.Errorf("a sale with no market gave one: %+v", got)
		}
		line := strings.Replace(journaltest.MarketSell{At: at}.Line(), `"MarketID":3000000001`, `"MarketID":null`, 1)
		if got := decodeOne(t, line).(commander.CommoditySold); got.MarketID.Given {
			t.Errorf("a sale whose market is null gave one: %+v", got)
		}
		// A market of the wrong type drops the line, as on Docked.
		dropped(t, strings.Replace(journaltest.MarketBuy{At: at}.Line(), `"MarketID":3000000001`, `"MarketID":"3000000001"`, 1))
		dropped(t, strings.Replace(journaltest.MarketSell{At: at}.Line(), `"MarketID":3000000001`, `"MarketID":-1`, 1))
	})
	t.Run("each_required_key_drops_the_line", func(t *testing.T) {
		for _, key := range []string{"Type", "Count", "BuyPrice", "TotalCost"} {
			dropped(t, journaltest.MarketBuy{At: at, Omit: []string{key}}.Line())
			dropped(t, strings.Replace(journaltest.MarketBuy{At: at}.Line(), `"`+key+`":`, `"`+key+`":null, "Was`+key+`":`, 1))
		}
		for _, key := range []string{"Type", "Count", "SellPrice", "TotalSale", "AvgPricePaid"} {
			dropped(t, journaltest.MarketSell{At: at, Omit: []string{key}}.Line())
			dropped(t, strings.Replace(journaltest.MarketSell{At: at}.Line(), `"`+key+`":`, `"`+key+`":null, "Was`+key+`":`, 1))
		}
	})
	t.Run("a_blank_type_drops_the_line", func(t *testing.T) {
		for _, kind := range []string{journaltest.Empty, " ", "\t  "} {
			dropped(t, journaltest.MarketBuy{At: at, Type: kind, TypeLocalised: "Made Up Name"}.Line())
			dropped(t, journaltest.MarketSell{At: at, Type: kind, TypeLocalised: "Made Up Name"}.Line())
		}
	})
	t.Run("a_figure_of_the_wrong_type_drops_the_line", func(t *testing.T) {
		for _, value := range []any{1.5, "4", true, []int{4}, map[string]any{"a": 1}, 1e19} {
			dropped(t, journaltest.MarketBuy{At: at, Count: value}.Line())
			dropped(t, journaltest.MarketBuy{At: at, BuyPrice: value}.Line())
			dropped(t, journaltest.MarketBuy{At: at, TotalCost: value}.Line())
			dropped(t, journaltest.MarketSell{At: at, Count: value}.Line())
			dropped(t, journaltest.MarketSell{At: at, SellPrice: value}.Line())
			dropped(t, journaltest.MarketSell{At: at, TotalSale: value}.Line())
			dropped(t, journaltest.MarketSell{At: at, AvgPricePaid: value}.Line())
		}
		// A Type that is not a text drops the line too.
		dropped(t, strings.Replace(journaltest.MarketBuy{At: at}.Line(), `"Type":"gold"`, `"Type":7`, 1))
		dropped(t, strings.Replace(journaltest.MarketSell{At: at}.Line(), `"Type":"gold"`, `"Type":["gold"]`, 1))
	})
	t.Run("figures_of_any_size_and_sign", func(t *testing.T) {
		const top, bottom = int64(math.MaxInt64), int64(math.MinInt64)
		check(t, journaltest.MarketBuy{At: at, Count: top, BuyPrice: bottom, TotalCost: 0}.Line(),
			commander.CommodityBought{Stamp: stamp, Code: journaltest.DefaultCommodity, Count: top, Price: bottom, Total: 0, MarketID: market})
		check(t, journaltest.MarketSell{At: at, Count: -3, SellPrice: 0, TotalSale: top, AvgPricePaid: bottom}.Line(),
			commander.CommoditySold{Stamp: stamp, Code: journaltest.DefaultCommodity, Count: -3, Price: 0, Total: top, MarketID: market,
				AvgPricePaid: bottom})
		check(t, journaltest.MarketSell{At: at, AvgPricePaid: -1}.Line(),
			commander.CommoditySold{Stamp: stamp, Code: journaltest.DefaultCommodity, Count: journaltest.DefaultTradeCount,
				Price: journaltest.DefaultSellPrice, Total: journaltest.DefaultSellTotal, MarketID: market, AvgPricePaid: -1})
	})
	t.Run("no_timestamp_is_dropped", func(t *testing.T) {
		for _, build := range []func(omit ...string) string{journaltest.Every()["MarketBuy"], journaltest.Every()["MarketSell"]} {
			dropped(t, build("timestamp"))
			dropped(t, strings.Replace(build(), journaltest.DefaultTime.Format("2006-01-02T15:04:05Z"), "yesterday", 1))
		}
	})
}

// TestDecodeStationGovernment checks that a Docked line, a Location docked
// at a station and a CarrierJump docked on a carrier give the station's
// government, its display text or else its symbol, by the rule of a system's
// government, and that no value of either key drops the line or changes
// anything else it decodes.
func TestDecodeStationGovernment(t *testing.T) {
	const symbol, text = "$government_Anarchy;", "Made Up Criminal"

	// place is one of the three lines: how to write it with the two keys,
	// and how to read the government from what it decodes to and to set it.
	type place struct {
		line func(symbol, text any) string
		get  func(commander.Event) commander.Opt[string]
		set  func(commander.Event, commander.Opt[string]) commander.Event
	}
	places := map[string]place{
		"docked": {
			line: func(s, x any) string {
				return journaltest.Docked{StationGovernment: s, StationGovernmentLocalised: x}.Line()
			},
			get: func(e commander.Event) commander.Opt[string] { return e.(commander.Docked).StationGovernment },
			set: func(e commander.Event, g commander.Opt[string]) commander.Event {
				d := e.(commander.Docked)
				d.StationGovernment = g
				return d
			},
		},
		"docked_location": {
			line: func(s, x any) string {
				return journaltest.Location{Docked: true, StationGovernment: s, StationGovernmentLocalised: x}.Line()
			},
			get: func(e commander.Event) commander.Opt[string] { return e.(commander.Located).StationGovernment },
			set: func(e commander.Event, g commander.Opt[string]) commander.Event {
				l := e.(commander.Located)
				l.StationGovernment = g
				return l
			},
		},
		"docked_carrier_jump": {
			line: func(s, x any) string {
				return journaltest.CarrierJump{Docked: true, StationGovernment: s, StationGovernmentLocalised: x}.Line()
			},
			get: func(e commander.Event) commander.Opt[string] { return e.(commander.CarrierJumped).StationGovernment },
			set: func(e commander.Event, g commander.Opt[string]) commander.Event {
				c := e.(commander.CarrierJumped)
				c.StationGovernment = g
				return c
			},
		},
	}
	// gives checks that the line of p written with the two values decodes to
	// the line written with neither, but for the government want.
	gives := func(t *testing.T, name string, p place, s, x any, want commander.Opt[string]) {
		t.Helper()
		without := decodeOne(t, p.line(nil, nil))
		got := decodeOne(t, p.line(s, x))
		if g := p.get(got); g != want {
			t.Errorf("%s with %v and %v: government %+v, want %+v", name, s, x, g, want)
		}
		if again := p.set(got, commander.Opt[string]{}); !reflect.DeepEqual(again, without) {
			t.Errorf("%s with %v and %v: the rest of the line changed:\n got %+v\nwant %+v", name, s, x, again, without)
		}
	}

	for name, p := range places {
		t.Run(name, func(t *testing.T) {
			gives(t, name, p, symbol, text, commander.Some(text))
		})
	}
	t.Run("the_symbol_when_no_text", func(t *testing.T) {
		for name, p := range places {
			gives(t, name, p, symbol, nil, commander.Some(symbol))
			for _, blank := range []any{"", "  ", 7, json.RawMessage("null"), []string{text}} {
				gives(t, name, p, symbol, blank, commander.Some(symbol))
			}
		}
	})
	t.Run("blank_texts_give_none", func(t *testing.T) {
		for name, p := range places {
			gives(t, name, p, "", "", commander.Opt[string]{})
			gives(t, name, p, "   ", " ", commander.Opt[string]{})
			gives(t, name, p, nil, "\t", commander.Opt[string]{})
		}
	})
	t.Run("a_value_of_another_type_changes_nothing", func(t *testing.T) {
		for name, p := range places {
			for _, value := range []any{7, 2.5, true, json.RawMessage("null"), []string{symbol}, map[string]any{"Name": symbol}} {
				gives(t, name, p, value, value, commander.Opt[string]{})
				gives(t, name, p, value, text, commander.Some(text))
			}
		}
	})
	t.Run("absent", func(t *testing.T) {
		for name, p := range places {
			if g := p.get(decodeOne(t, p.line(nil, nil))); g.Given {
				t.Errorf("%s with no government gave one: %+v", name, g)
			}
		}
		// A Location and a CarrierJump off a station hold none, and a line
		// of either that holds one still gives it.
		if g := decodeOne(t, journaltest.Location{}.Line()).(commander.Located).StationGovernment; g.Given {
			t.Errorf("a Location off a station gave a government: %+v", g)
		}
		line := strings.Replace(journaltest.Location{}.Line(), `"Docked":false,`, `"Docked":false, "StationGovernment":"`+symbol+`",`, 1)
		if g := decodeOne(t, line).(commander.Located).StationGovernment; g != commander.Some(symbol) {
			t.Errorf("a Location off a station that holds a government gave %+v, want %q", g, symbol)
		}
		if g := decodeOne(t, journaltest.CarrierJump{}.Line()).(commander.CarrierJumped).StationGovernment; g.Given {
			t.Errorf("a CarrierJump off a carrier gave a government: %+v", g)
		}
	})
}
