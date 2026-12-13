package journaltest

import "time"

// The builder of Market.json, the side file of the commodity market the
// player last opened, which the game rewrites each time the player opens
// one. It follows the rules of the builders in lines.go and side.go: the
// game's key names in the game's order, a zero value means the made-up
// default, Omit leaves keys out, the Unread keys come after the game's, and
// the file is written one item on a line with CR LF ends. It is a side
// file's builder, not a journal line's, so it is not in Every.
//
// The keys the reader does not read are written too: the event, and each
// item's id. Each figure and flag of an item is a field of type any, written
// as given, so that a test can write a text, a fraction or a number of any
// size; nil writes 0 or false. Each display text is an any too, written as
// given directly after the key it is the twin of, nil writing no key.
// Commodities are named by the game's own codes; every id and figure is made
// up and shows no rule of the game.

// MarketFile is the name of the side file the game writes the commodity
// market the player last opened to.
const MarketFile = "Market.json"

// MarketItem is one commodity of Market.json.
type MarketItem struct {
	ID       uint64 // the item's id, written as given; the reader does not read it
	Name     string // the commodity's code, a symbol such as "$gold_name;", written as given
	Category string // the category's code, a symbol such as "$MARKET_category_metals;", written as given
	// NameLocalised and CategoryLocalised are the display texts, each
	// written after its plain key as given; nil writes no key.
	NameLocalised     any
	CategoryLocalised any
	// The figures and the flags, each written as given; nil writes 0 for a
	// figure and false for a flag.
	BuyPrice, SellPrice, MeanPrice any
	StockBracket, DemandBracket    any
	Stock, Demand                  any
	Consumer, Producer, Rare       any
	IllegalElsewhere               any
	Omit                           []string
}

// object returns the item as the game writes it.
func (it MarketItem) object() string {
	fields := []KeyValue{{"id", it.ID}, {"Name", it.Name}}
	if it.NameLocalised != nil {
		fields = append(fields, KeyValue{"Name_Localised", it.NameLocalised})
	}
	fields = append(fields, KeyValue{"Category", it.Category})
	if it.CategoryLocalised != nil {
		fields = append(fields, KeyValue{"Category_Localised", it.CategoryLocalised})
	}
	fields = append(fields,
		KeyValue{"BuyPrice", orAny(it.BuyPrice, 0)},
		KeyValue{"SellPrice", orAny(it.SellPrice, 0)},
		KeyValue{"MeanPrice", orAny(it.MeanPrice, 0)},
		KeyValue{"StockBracket", orAny(it.StockBracket, 0)},
		KeyValue{"DemandBracket", orAny(it.DemandBracket, 0)},
		KeyValue{"Stock", orAny(it.Stock, 0)},
		KeyValue{"Demand", orAny(it.Demand, 0)},
		KeyValue{"Consumer", orAny(it.Consumer, false)},
		KeyValue{"Producer", orAny(it.Producer, false)},
		KeyValue{"Rare", orAny(it.Rare, false)},
		KeyValue{"IllegalElsewhere", orAny(it.IllegalElsewhere, false)},
	)
	return object(it.Omit, fields...)
}

// DefaultMarketItems are the commodities Market lists when it is given none:
// one the station has in stock, one it wants, and one it does not trade,
// which the file lists with a stock and a demand of 0 and prices above 0.
var DefaultMarketItems = []MarketItem{
	{
		ID: 9001, Name: "$gold_name;", NameLocalised: "Gold",
		Category: "$MARKET_category_metals;", CategoryLocalised: "Metals",
		BuyPrice: 9000, SellPrice: 8800, MeanPrice: 8900, StockBracket: 2, DemandBracket: 0,
		Stock: 500, Demand: 1, Consumer: false, Producer: true, Rare: false, IllegalElsewhere: false,
	},
	{
		ID: 9002, Name: "$water_name;", NameLocalised: "Water",
		Category: "$MARKET_category_chemicals;", CategoryLocalised: "Chemicals",
		BuyPrice: 0, SellPrice: 320, MeanPrice: 270, StockBracket: 0, DemandBracket: 3,
		Stock: 0, Demand: 9000, Consumer: true, Producer: false, Rare: false, IllegalElsewhere: false,
	},
	{
		ID: 9003, Name: "$bauxite_name;", NameLocalised: "Bauxite",
		Category: "$MARKET_category_minerals;", CategoryLocalised: "Minerals",
		BuyPrice: 410, SellPrice: 390, MeanPrice: 400, StockBracket: 0, DemandBracket: 0,
		Stock: 0, Demand: 0, Consumer: false, Producer: false, Rare: false, IllegalElsewhere: false,
	},
}

// Market is the content of Market.json, which the game writes each time the
// player opens a station's commodity market. Its defaults are the station of
// the package's defaults, so that a default docked Location or Docked line
// and a default Market.json are of one station. Write it with
// Folder.WriteSide.
type Market struct {
	At       time.Time
	MarketID any    // nil means DefaultMarketID; written as given
	Station  string // StationName; "" means DefaultStation; Empty writes an empty name
	// StationLocalised is StationName_Localised, written after StationName
	// as given; nil writes no key.
	StationLocalised any
	StationType      string       // "" means DefaultStationType; Empty writes an empty text
	System           string       // StarSystem; "" means DefaultSystem; Empty writes an empty name
	Items            []MarketItem // nil means DefaultMarketItems
	Omit             []string
}

// Content returns the file's content, without its last line end: the top
// keys and the list's opening on the first line, then one item on a line, as
// the game writes the file.
func (m Market) Content() string {
	items := m.Items
	if items == nil {
		items = DefaultMarketItems
	}
	written := make([]string, len(items))
	for i, it := range items {
		written[i] = it.object()
	}
	fields := []KeyValue{
		{"MarketID", orAny(m.MarketID, DefaultMarketID)},
		{"StationName", orText(m.Station, DefaultStation)},
	}
	if m.StationLocalised != nil {
		fields = append(fields, KeyValue{"StationName_Localised", m.StationLocalised})
	}
	fields = append(fields,
		KeyValue{"StationType", orText(m.StationType, DefaultStationType)},
		KeyValue{"StarSystem", orText(m.System, DefaultSystem)},
		KeyValue{"Items", fileList(written)},
	)
	return build(m.At, "Market", m.Omit, fields...)
}
