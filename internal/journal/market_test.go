package journal

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// The keys of Market.json and of one of its items, in the game's order, with
// a raw JSON value each, for the tests below to change one at a time. Every
// value is made up.
var (
	marketTopOrder = []string{
		"timestamp", "event", "MarketID", "StationName", "StationName_Localised",
		"StationType", "CarrierDockingAccess", "StarSystem", "Items",
	}
	marketTop = map[string]string{
		"timestamp":   `"2026-12-01T18:00:00Z"`,
		"event":       `"Market"`,
		"MarketID":    `3000000001`,
		"StationName": `"Abraham Lincoln"`,
		"StationType": `"Orbis"`,
		"StarSystem":  `"Sol"`,
	}
	marketItemOrder = []string{
		"id", "Name", "Name_Localised", "Category", "Category_Localised",
		"BuyPrice", "SellPrice", "MeanPrice", "StockBracket", "DemandBracket", "Stock", "Demand",
		"Consumer", "Producer", "Rare", "IllegalElsewhere",
	}
	marketItem = map[string]string{
		"id":                 `1`,
		"Name":               `"$gold_name;"`,
		"Name_Localised":     `"Gold"`,
		"Category":           `"$MARKET_category_metals;"`,
		"Category_Localised": `"Metals"`,
		"BuyPrice":           `9000`,
		"SellPrice":          `8800`,
		"MeanPrice":          `8900`,
		"StockBracket":       `2`,
		"DemandBracket":      `0`,
		"Stock":              `500`,
		"Demand":             `1`,
		"Consumer":           `false`,
		"Producer":           `true`,
		"Rare":               `false`,
		"IllegalElsewhere":   `false`,
	}
)

// marketJSON writes a Market.json with one item, from the keys above, each
// changed to its raw value in top or item; a value "-" leaves the key out.
func marketJSON(top, item map[string]string) string {
	value := func(defaults, changes map[string]string, key string) (string, bool) {
		if v, ok := changes[key]; ok {
			return v, v != "-"
		}
		v, ok := defaults[key]
		return v, ok
	}
	var it []string
	for _, k := range marketItemOrder {
		if v, ok := value(marketItem, item, k); ok {
			it = append(it, `"`+k+`":`+v)
		}
	}
	defaults := map[string]string{"Items": "[ " + journaltest.CRLF + "{ " + strings.Join(it, ", ") + " }" + journaltest.CRLF + " ]"}
	for k, v := range marketTop {
		defaults[k] = v
	}
	var parts []string
	for _, k := range marketTopOrder {
		if v, ok := value(defaults, top, k); ok {
			parts = append(parts, `"`+k+`":`+v)
		}
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

// goldItem is the item marketJSON writes when nothing is changed.
func goldItem() commander.MarketItem {
	return commander.MarketItem{
		Name:             "$gold_name;",
		DisplayName:      commander.Some("Gold"),
		Category:         commander.Some("$MARKET_category_metals;"),
		CategoryText:     commander.Some("Metals"),
		BuyPrice:         commander.Some[int64](9000),
		SellPrice:        commander.Some[int64](8800),
		MeanPrice:        commander.Some[int64](8900),
		Stock:            commander.Some[int64](500),
		Demand:           commander.Some[int64](1),
		StockBracket:     commander.Some[int64](2),
		DemandBracket:    commander.Some[int64](0),
		Consumer:         commander.Some(false),
		Producer:         commander.Some(true),
		Rare:             commander.Some(false),
		IllegalElsewhere: commander.Some(false),
	}
}

// goldMarket is the file marketJSON writes when nothing is changed.
func goldMarket() commander.MarketFile {
	return commander.MarketFile{
		MarketID:    commander.Some(commander.MarketID(journaltest.DefaultMarketID)),
		Station:     commander.Some(journaltest.DefaultStation),
		StationType: commander.Some(journaltest.DefaultStationType),
		System:      commander.Some(journaltest.DefaultSystem),
		Items:       []commander.MarketItem{goldItem()},
	}
}

// TestMarketFile checks what is kept of Market.json: the market id, the
// station, its type and its system, and each item's code, category, seven
// figures and four flags, each as written and in the file's order, with the
// three display texts beside their values, and the file's own time; what it
// requires and nothing else; and that a value of another type than its key's
// makes a whole file unusable.
func TestMarketFile(t *testing.T) {
	at := clock(2026, 12, 1, 18, 0)
	read := func(t *testing.T, content string) commander.SideFile[commander.MarketFile] {
		t.Helper()
		f := journaltest.New(t)
		f.WriteSide(journaltest.MarketFile, content)
		w := &waits{}
		got, err := sideReader(f, w).Market(t.Context())
		if err != nil {
			t.Fatalf("Market: %v", err)
		}
		if len(w.asked) != 0 {
			t.Errorf("a whole file was waited for: %v", w.asked)
		}
		return got
	}
	present := func(t *testing.T, content string, want commander.MarketFile) {
		t.Helper()
		got := read(t, content)
		if got.State != commander.SidePresent || got.At != at || !reflect.DeepEqual(got.Value, want) {
			t.Errorf("Market = %+v,\nwant present at %v with %+v", got, at, want)
		}
	}
	unusable := func(t *testing.T, name, content string) {
		t.Helper()
		if got := read(t, content); got.State != commander.SideUnusable || !got.At.IsZero() || !reflect.DeepEqual(got.Value, commander.MarketFile{}) {
			t.Errorf("%s: Market = %+v, want unusable, giving nothing", name, got)
		}
	}

	t.Run("a_whole_file", func(t *testing.T) {
		present(t, marketJSON(nil, nil), goldMarket())

		// The builder's file, of the package's default station.
		got := read(t, journaltest.Market{At: at}.Content())
		if got.State != commander.SidePresent || got.At != at || len(got.Value.Items) != len(journaltest.DefaultMarketItems) ||
			got.Value.MarketID != commander.Some(commander.MarketID(journaltest.DefaultMarketID)) ||
			got.Value.Station != commander.Some(journaltest.DefaultStation) || got.Value.StationText.Given {
			t.Errorf("the builder's Market.json = %+v, want present at %v with its %d items", got, at, len(journaltest.DefaultMarketItems))
		}

		// A figure is kept as the file writes it, whatever its size or sign,
		// and an id above 2^53 is kept whole.
		want := goldMarket()
		want.MarketID = commander.Some(commander.MarketID(18446744073709551615))
		want.Items[0].BuyPrice = commander.Some[int64](-5)
		want.Items[0].SellPrice = commander.Some[int64](9223372036854775807)
		want.Items[0].MeanPrice = commander.Some[int64](-9223372036854775808)
		want.Items[0].StockBracket = commander.Some[int64](-1)
		want.Items[0].DemandBracket = commander.Some[int64](40)
		present(t, marketJSON(map[string]string{"MarketID": "18446744073709551615"}, map[string]string{
			"BuyPrice": "-5", "SellPrice": "9223372036854775807", "MeanPrice": "-9223372036854775808",
			"StockBracket": "-1", "DemandBracket": "40",
		}), want)
	})

	t.Run("the_order", func(t *testing.T) {
		// The items keep the file's order: not by id, by name or by
		// category.
		got := read(t, journaltest.Market{At: at, Items: []journaltest.MarketItem{
			{ID: 30, Name: "$water_name;", Category: "$MARKET_category_chemicals;"},
			{ID: 10, Name: "$bauxite_name;", Category: "$MARKET_category_minerals;"},
			{ID: 20, Name: "$tritium_name;", Category: "$MARKET_category_chemicals;"},
			{ID: 5, Name: "$gold_name;", Category: "$MARKET_category_metals;"},
		}}.Content())
		var names []string
		for _, it := range got.Value.Items {
			names = append(names, it.Name)
		}
		if want := []string{"$water_name;", "$bauxite_name;", "$tritium_name;", "$gold_name;"}; got.State != commander.SidePresent || !reflect.DeepEqual(names, want) {
			t.Errorf("items %q (%v), want %q, the file's order", names, got.State, want)
		}
	})

	t.Run("an_empty_list", func(t *testing.T) {
		got := read(t, journaltest.Market{At: at, Items: []journaltest.MarketItem{}}.Content())
		if got.State != commander.SidePresent || got.Value.Items == nil || len(got.Value.Items) != 0 {
			t.Errorf("a file with an empty list = %+v, want present with an empty list", got)
		}
	})

	t.Run("requires_the_timestamp", func(t *testing.T) {
		for name, ts := range map[string]string{"absent": "-", "null": "null", "a word": `"soon"`, "a number": "7"} {
			unusable(t, name, marketJSON(map[string]string{"timestamp": ts}, nil))
		}
		unusable(t, "the builder's, without", journaltest.Market{Omit: []string{"timestamp"}}.Content())
	})

	t.Run("requires_the_list", func(t *testing.T) {
		for name, items := range map[string]string{
			"absent": "-", "null": "null", "an object": `{ "Name":"$gold_name;" }`, "a text": `"none"`, "a number": "0",
		} {
			unusable(t, name, marketJSON(map[string]string{"Items": items}, nil))
		}
		unusable(t, "the builder's, without", journaltest.Market{Omit: []string{"Items"}}.Content())
	})

	t.Run("requires_each_name", func(t *testing.T) {
		for name, value := range map[string]string{
			"absent": "-", "null": "null", "empty": `""`, "only spaces": `"   "`, "a number": "7", "a list": `["$gold_name;"]`,
		} {
			unusable(t, name, marketJSON(nil, map[string]string{"Name": value}))
		}
		unusable(t, "an item null", marketJSON(map[string]string{"Items": "[ null ]"}, nil))
		unusable(t, "an item a number", marketJSON(map[string]string{"Items": "[ 7 ]"}, nil))
		// One item without a name refuses the file, whatever the others hold.
		unusable(t, "the second item without", journaltest.Market{Items: []journaltest.MarketItem{
			{Name: "$gold_name;"}, {Name: "$water_name;", Omit: []string{"Name"}},
		}}.Content())
		// A name is kept as written, spaces and all.
		got := read(t, marketJSON(nil, map[string]string{"Name": `" $gold_name; "`}))
		if got.State != commander.SidePresent || got.Value.Items[0].Name != " $gold_name; " {
			t.Errorf("a name with spaces around it = %+v, want it kept as written", got)
		}
	})

	t.Run("a_key_not_given", func(t *testing.T) {
		// Every key but the three required ones may be left out.
		top := map[string]string{}
		for _, k := range []string{"event", "MarketID", "StationName", "StationType", "StarSystem"} {
			top[k] = "-"
		}
		item := map[string]string{}
		for _, k := range marketItemOrder {
			if k != "Name" {
				item[k] = "-"
			}
		}
		want := commander.MarketFile{Items: []commander.MarketItem{{Name: "$gold_name;"}}}
		present(t, marketJSON(top, item), want)

		// Each optional key left out alone leaves the rest as they were.
		for _, k := range []string{"MarketID", "StationName", "StationType", "StarSystem"} {
			got := read(t, marketJSON(map[string]string{k: "-"}, nil))
			if got.State != commander.SidePresent || len(got.Value.Items) != 1 || !reflect.DeepEqual(got.Value.Items[0], goldItem()) {
				t.Errorf("without %s: %+v, want present with its item whole", k, got)
			}
		}
		for _, k := range []string{"BuyPrice", "Stock", "Demand", "Producer", "IllegalElsewhere"} {
			got := read(t, marketJSON(nil, map[string]string{k: "-"}))
			if got.State != commander.SidePresent || !reflect.DeepEqual(got.Value.Station, commander.Some(journaltest.DefaultStation)) {
				t.Errorf("an item without %s: %+v, want present", k, got)
			}
		}
	})

	t.Run("null_is_not_given", func(t *testing.T) {
		top := map[string]string{}
		for _, k := range []string{"MarketID", "StationName", "StationName_Localised", "StationType", "StarSystem"} {
			top[k] = "null"
		}
		item := map[string]string{}
		for _, k := range marketItemOrder {
			if k != "Name" && k != "id" {
				item[k] = "null"
			}
		}
		present(t, marketJSON(top, item), commander.MarketFile{Items: []commander.MarketItem{{Name: "$gold_name;"}}})
	})

	t.Run("a_value_of_another_type_is_unusable", func(t *testing.T) {
		for key, values := range map[string][]string{
			"MarketID":    {`"3000000001"`, "1.5", "-1", "18446744073709551616", "true"},
			"StationName": {"7", "true", `["Abraham Lincoln"]`},
			"StationType": {"7", "false"},
			"StarSystem":  {"7", `{ "Name":"Sol" }`},
		} {
			for _, v := range values {
				unusable(t, key+" "+v, marketJSON(map[string]string{key: v}, nil))
			}
		}
		for key, values := range map[string][]string{
			"Category":         {"7", "true"},
			"BuyPrice":         {`"9000"`, "9000.5", "true", "9223372036854775808"},
			"SellPrice":        {`"8800"`, "1.5"},
			"MeanPrice":        {"true", "1e3"},
			"Stock":            {`"3"`, "2.5"},
			"Demand":           {`"1"`, "0.5"},
			"StockBracket":     {`"1"`, "1.5"},
			"DemandBracket":    {"1.5", `"0"`},
			"Consumer":         {"1", `"true"`},
			"Producer":         {`"false"`, "0"},
			"Rare":             {"0", `"no"`},
			"IllegalElsewhere": {`"false"`, "1"},
		} {
			for _, v := range values {
				unusable(t, key+" "+v, marketJSON(nil, map[string]string{key: v}))
			}
		}
		unusable(t, "the builder's, a price as text", journaltest.Market{Items: []journaltest.MarketItem{{Name: "$gold_name;", BuyPrice: "9000"}}}.Content())
		unusable(t, "the builder's, a stock as a fraction", journaltest.Market{Items: []journaltest.MarketItem{{Name: "$gold_name;", Stock: 1.5}}}.Content())
		unusable(t, "the builder's, a flag as a number", journaltest.Market{Items: []journaltest.MarketItem{{Name: "$gold_name;", Rare: 1}}}.Content())
		unusable(t, "the builder's, a market id as text", journaltest.Market{MarketID: "3000000001"}.Content())
	})

	t.Run("display_texts_beside_their_values", func(t *testing.T) {
		// Each display text is given beside its plain value, never in its
		// place.
		want := goldMarket()
		want.Station = commander.Some("$EXT_PANEL_ColonisationShip;")
		want.StationText = commander.Some("Made Up Station Text")
		want.Items[0].DisplayName = commander.Some("Made Up Gold")
		want.Items[0].CategoryText = commander.Some("Made Up Metals")
		present(t, marketJSON(
			map[string]string{"StationName": `"$EXT_PANEL_ColonisationShip;"`, "StationName_Localised": `"Made Up Station Text"`},
			map[string]string{"Name_Localised": `"Made Up Gold"`, "Category_Localised": `"Made Up Metals"`},
		), want)

		// The builder writes the station's display text after its name.
		got := read(t, journaltest.Market{At: at, StationLocalised: "Made Up Station Text"}.Content())
		if got.Value.StationText != commander.Some("Made Up Station Text") || got.Value.Station != commander.Some(journaltest.DefaultStation) {
			t.Errorf("the builder's station text = %+v, want it beside the station's name", got.Value)
		}
	})

	t.Run("a_display_text_of_another_type_is_not_given", func(t *testing.T) {
		for _, v := range []string{"7", "true", `["Gold"]`, `{ "Text":"Gold" }`} {
			want := goldMarket()
			want.Items[0].DisplayName = commander.Opt[string]{}
			want.Items[0].CategoryText = commander.Opt[string]{}
			present(t, marketJSON(
				map[string]string{"StationName_Localised": v},
				map[string]string{"Name_Localised": v, "Category_Localised": v},
			), want)
		}
	})

	t.Run("blank_texts_are_not_given", func(t *testing.T) {
		for _, v := range []string{`""`, `"   "`} {
			want := goldMarket()
			want.Station, want.StationType, want.System = commander.Opt[string]{}, commander.Opt[string]{}, commander.Opt[string]{}
			want.Items[0].Category = commander.Opt[string]{}
			want.Items[0].DisplayName = commander.Opt[string]{}
			want.Items[0].CategoryText = commander.Opt[string]{}
			present(t, marketJSON(
				map[string]string{"StationName": v, "StationName_Localised": v, "StationType": v, "StarSystem": v},
				map[string]string{"Category": v, "Name_Localised": v, "Category_Localised": v},
			), want)
		}
		got := read(t, journaltest.Market{At: at, Station: journaltest.Empty, StationType: journaltest.Empty, System: journaltest.Empty}.Content())
		if got.State != commander.SidePresent || got.Value.Station.Given || got.Value.StationType.Given || got.Value.System.Given {
			t.Errorf("the builder's empty texts = %+v, want present with none given", got)
		}
	})

	t.Run("unread_keys", func(t *testing.T) {
		// The event, an item's id, CarrierDockingAccess and every other key
		// are not read, whatever they hold.
		for name, content := range map[string]string{
			"no event":                marketJSON(map[string]string{"event": "-"}, nil),
			"another event":           marketJSON(map[string]string{"event": `"Outfitting"`}, nil),
			"an event a number":       marketJSON(map[string]string{"event": "7"}, nil),
			"no id":                   marketJSON(nil, map[string]string{"id": "-"}),
			"an id a text":            marketJSON(nil, map[string]string{"id": `"one"`}),
			"carrier docking access":  marketJSON(map[string]string{"CarrierDockingAccess": `"all"`}, nil),
			"a docking access a list": marketJSON(map[string]string{"CarrierDockingAccess": `[1]`}, nil),
			"keys of no source": strings.Replace(marketJSON(nil, nil), `"event":"Market"`,
				`"event":"Market", "Unread_Text":"made up", "Unread_Nested":{ "List":[1,2.5,"three"] }`, 1),
		} {
			t.Run(name, func(t *testing.T) { present(t, content, goldMarket()) })
		}
		// The builder writes Unread keys too, and its file is read whole.
		if got := read(t, journaltest.Market{At: at}.Content()); got.State != commander.SidePresent {
			t.Errorf("the builder's file with its unread keys = %+v, want present", got)
		}
	})
}

// FuzzMarketFile checks that no content of Market.json, however malformed,
// makes its decoding panic; that content that does not decode gives nothing;
// that content that decodes gives a list, possibly empty, each item with a
// name of more than spaces; and that a value not given holds no value.
func FuzzMarketFile(f *testing.F) {
	whole := journaltest.Market{}.Content()
	for _, seed := range []string{
		whole,
		whole + journaltest.CRLF,
		whole[:len(whole)/2],
		journaltest.Market{Items: []journaltest.MarketItem{}}.Content(),
		journaltest.Market{Omit: []string{"Items"}}.Content(),
		journaltest.Market{Omit: []string{"timestamp", "MarketID"}}.Content(),
		journaltest.Market{StationLocalised: 7, Items: []journaltest.MarketItem{{Name: "$gold_name;", NameLocalised: "", CategoryLocalised: true, Omit: []string{"Category", "Stock"}}}}.Content(),
		journaltest.Market{Items: []journaltest.MarketItem{{Name: "$gold_name;", BuyPrice: 1.5}}}.Content(),
		journaltest.Market{Items: []journaltest.MarketItem{{Name: "  ", Rare: "yes"}}}.Content(),
		marketJSON(map[string]string{"MarketID": "null", "StationName": "null"}, map[string]string{"Stock": "null", "Consumer": "null"}),
		marketJSON(map[string]string{"Items": "[ null ]"}, nil),
		marketJSON(map[string]string{"Items": `{ "Name":"$gold_name;" }`}, nil),
		marketJSON(map[string]string{"MarketID": "-1"}, map[string]string{"Demand": "1e400"}),
		journaltest.NotJSON,
		`{}`, `[]`, `null`, ``,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		at, v, ok := decodeMarketFile(data)
		if !ok && (!at.IsZero() || !reflect.DeepEqual(v, commander.MarketFile{})) {
			t.Fatalf("content that did not decode gave %v and %+v", at, v)
		}
		if ok && v.Items == nil {
			t.Fatalf("content that decoded gave no list")
		}
		notGiven := func(o any) bool {
			r := reflect.ValueOf(o)
			return !r.FieldByName("Given").Bool() && r.FieldByName("Value").IsZero()
		}
		for _, o := range []any{v.MarketID, v.Station, v.StationText, v.StationType, v.System} {
			if !reflect.ValueOf(o).FieldByName("Given").Bool() && !notGiven(o) {
				t.Fatalf("a value not given was kept: %+v", v)
			}
		}
		for _, it := range v.Items {
			if strings.TrimSpace(it.Name) == "" {
				t.Fatalf("an item with no name was kept: %+v", it)
			}
			for _, o := range []any{
				it.DisplayName, it.Category, it.CategoryText,
				it.BuyPrice, it.SellPrice, it.MeanPrice, it.Stock, it.Demand, it.StockBracket, it.DemandBracket,
				it.Consumer, it.Producer, it.Rare, it.IllegalElsewhere,
			} {
				if !reflect.ValueOf(o).FieldByName("Given").Bool() && !notGiven(o) {
					t.Fatalf("a value not given was kept: %+v", it)
				}
			}
		}
	})
}
