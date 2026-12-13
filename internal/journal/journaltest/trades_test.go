package journaltest

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestTradeBuildersWriteWhatTheyAreGiven checks that the MarketBuy and
// MarketSell builders write each key as given, a value of a type the game
// never writes among them, and their defaults when given none; that a mark
// and a display name left unset write no key; and that the government of a
// Docked, Location or CarrierJump line is written as given, after the
// station's keys, and not at all when left unset.
func TestTradeBuildersWriteWhatTheyAreGiven(t *testing.T) {
	// has checks that a line holds each key with the value wanted, and none
	// of the keys absent names.
	has := func(t *testing.T, line string, want map[string]any, absent ...string) {
		t.Helper()
		got := decodeLine(t, line)
		for k, v := range want {
			if g, _ := json.Marshal(got[k]); string(g) != mustJSON(t, v) {
				t.Errorf("%s = %s, want %s: %s", k, g, mustJSON(t, v), line)
			}
		}
		for _, k := range absent {
			if _, ok := got[k]; ok {
				t.Errorf("the line holds %s, want no such key: %s", k, line)
			}
		}
	}
	// inOrder checks that the keys stand in the line in the order given.
	inOrder := func(t *testing.T, line string, keys ...string) {
		t.Helper()
		last := -1
		for _, k := range keys {
			i := strings.Index(line, `"`+k+`":`)
			if i <= last {
				t.Errorf("%s is not where the game writes it: %s", k, line)
				return
			}
			last = i
		}
	}
	marks := []string{"StolenGoods", "IllegalGoods", "BlackMarket"}

	t.Run("market_buy", func(t *testing.T) {
		has(t, MarketBuy{}.Line(), map[string]any{
			"MarketID": DefaultMarketID, "Type": DefaultCommodity, "Count": DefaultTradeCount,
			"BuyPrice": DefaultBuyPrice, "TotalCost": DefaultBuyTotal,
		}, "Type_Localised")
		line := MarketBuy{MarketID: 7, Type: "MadeUpGoods", TypeLocalised: "Made Up Goods", Count: 0, BuyPrice: -5, TotalCost: 2.5}.Line()
		has(t, line, map[string]any{
			"MarketID": 7, "Type": "MadeUpGoods", "Type_Localised": "Made Up Goods", "Count": 0, "BuyPrice": -5, "TotalCost": 2.5,
		})
		inOrder(t, line, "timestamp", "event", "MarketID", "Type", "Type_Localised", "Count", "BuyPrice", "TotalCost", "Unread_Text")
		has(t, MarketBuy{Type: Empty, TypeLocalised: 7, Count: "four", BuyPrice: true, TotalCost: []int{1}}.Line(), map[string]any{
			"Type": "", "Type_Localised": 7, "Count": "four", "BuyPrice": true, "TotalCost": []int{1},
		})
	})

	t.Run("market_sell", func(t *testing.T) {
		has(t, MarketSell{}.Line(), map[string]any{
			"MarketID": DefaultMarketID, "Type": DefaultCommodity, "Count": DefaultTradeCount,
			"SellPrice": DefaultSellPrice, "TotalSale": DefaultSellTotal, "AvgPricePaid": DefaultAvgPricePaid,
		}, append([]string{"Type_Localised"}, marks...)...)
		line := MarketSell{MarketID: 9, Type: "MadeUpGoods", TypeLocalised: "", Count: 3, SellPrice: 10, TotalSale: 30, AvgPricePaid: 0,
			StolenGoods: true, IllegalGoods: true, BlackMarket: true}.Line()
		has(t, line, map[string]any{
			"MarketID": 9, "Type": "MadeUpGoods", "Type_Localised": "", "Count": 3, "SellPrice": 10, "TotalSale": 30, "AvgPricePaid": 0,
		})
		inOrder(t, line, "timestamp", "event", "MarketID", "Type", "Type_Localised", "Count", "SellPrice", "TotalSale", "AvgPricePaid",
			"StolenGoods", "IllegalGoods", "BlackMarket", "Unread_Text")
		has(t, MarketSell{Count: 1.5, SellPrice: "ten", TotalSale: nil, AvgPricePaid: map[string]any{"a": 1.0}}.Line(), map[string]any{
			"Count": 1.5, "SellPrice": "ten", "TotalSale": DefaultSellTotal, "AvgPricePaid": map[string]any{"a": 1.0},
		})
	})

	t.Run("marks", func(t *testing.T) {
		for _, value := range []any{true, false, "yes", 1, []bool{true}} {
			has(t, MarketSell{StolenGoods: value, IllegalGoods: value, BlackMarket: value}.Line(),
				map[string]any{"StolenGoods": value, "IllegalGoods": value, "BlackMarket": value})
		}
		for _, mark := range marks {
			s := MarketSell{}
			switch mark {
			case "StolenGoods":
				s.StolenGoods = true
			case "IllegalGoods":
				s.IllegalGoods = true
			case "BlackMarket":
				s.BlackMarket = true
			}
			var absent []string
			for _, other := range marks {
				if other != mark {
					absent = append(absent, other)
				}
			}
			has(t, s.Line(), map[string]any{mark: true}, absent...)
		}
		// Every writes the sale with all three, and the purchase with none.
		has(t, Every()["MarketSell"](), map[string]any{
			"StolenGoods": true, "IllegalGoods": true, "BlackMarket": true, "Type_Localised": DefaultCommodityLocalised,
		})
		has(t, Every()["MarketBuy"](), map[string]any{"Type_Localised": DefaultCommodityLocalised}, marks...)
	})

	// government checks the two keys of a station's government on a line
	// written with each value, after the key the station's keys end with.
	government := func(t *testing.T, write func(symbol, text any) string, after string) {
		t.Helper()
		has(t, write(nil, nil), nil, "StationGovernment", "StationGovernment_Localised")
		for name, value := range map[string]any{
			"text": "Made Up Government", "empty": "", "spaces": "  ", "number": 7, "object": map[string]any{"a": 1.0}, "boolean": true,
		} {
			line := write("$government_"+name+";", value)
			has(t, line, map[string]any{"StationGovernment": "$government_" + name + ";", "StationGovernment_Localised": value})
			inOrder(t, line, after, "StationGovernment", "StationGovernment_Localised", "Unread_Text")
		}
		has(t, write("$government_Democracy;", nil), map[string]any{"StationGovernment": "$government_Democracy;"}, "StationGovernment_Localised")
		has(t, write(nil, "Made Up"), map[string]any{"StationGovernment_Localised": "Made Up"}, "StationGovernment")
	}

	t.Run("government_of_docked", func(t *testing.T) {
		government(t, func(s, x any) string { return Docked{StationGovernment: s, StationGovernmentLocalised: x}.Line() }, "MarketID")
		inOrder(t, Docked{StationGovernment: "x"}.Line(), "MarketID", "StationGovernment", "StationServices")
		has(t, Every()["Docked"](), map[string]any{
			"StationGovernment": EveryStationGovernment, "StationGovernment_Localised": EveryStationGovernmentText,
		})
	})
	t.Run("government_of_location", func(t *testing.T) {
		government(t, func(s, x any) string {
			return Location{Docked: true, StationGovernment: s, StationGovernmentLocalised: x}.Line()
		}, "StationFaction")
		// Off a station the line holds no station key, as the game writes it.
		has(t, Location{StationGovernment: "x", StationGovernmentLocalised: "y"}.Line(), nil, "StationGovernment", "StationGovernment_Localised")
		has(t, Every()["Location"](), map[string]any{
			"StationGovernment": EveryStationGovernment, "StationGovernment_Localised": EveryStationGovernmentText,
		})
	})
	t.Run("government_of_carrier_jump", func(t *testing.T) {
		government(t, func(s, x any) string {
			return CarrierJump{Docked: true, StationGovernment: s, StationGovernmentLocalised: x}.Line()
		}, "StationFaction")
		has(t, CarrierJump{StationGovernment: "x", StationGovernmentLocalised: "y"}.Line(), nil, "StationGovernment", "StationGovernment_Localised")
		has(t, Every()["CarrierJump"](), map[string]any{
			"StationGovernment": EveryCarrierGovernment, "StationGovernment_Localised": EveryCarrierGovernmentText,
		})
	})
}
