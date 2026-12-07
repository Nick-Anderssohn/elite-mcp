package searchtools

import (
	"context"
	"fmt"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// findCommodityMarketsName is the tool's name.
const findCommodityMarketsName = "find_commodity_markets"

// findCommodityMarketsDescription is what the model reads to decide when and
// how to call the tool. Key words come first; it ends with one example call.
// The per-side defaults of min_quantity are stated here, from package search,
// because a schema default cannot depend on intent.
var findCommodityMarketsDescription = "Finds Elite Dangerous station markets near a reference system where the player can buy or sell a commodity, " +
	"best price first unless sort_by is distance: cheapest when buying, best-paying when selling. " +
	"With intent buy, a row is a station that sells the commodity: price_cr is what the player pays per unit, and quantity is the station's stock. " +
	"With intent sell, a row is a station that buys it: price_cr is what the player is paid per unit, and quantity is the station's demand. " +
	fmt.Sprintf("Left out, min_quantity is %d when buying and %d when selling: ", search.SideBuy.DefaultMinQuantity(), search.SideSell.DefaultMinQuantity()) +
	sourceName + " reports a station that does not buy the commodity as a demand of 1, so a sell row with quantity 1 means the station states no demand. " +
	"The commodity is matched against " + sourceName + "'s list of names, " + namesMatchedIgnoring + "; an unknown name gets the closest names back. " +
	"Market data older than max_age_days is never shown, so an empty answer can mean only that no recent data was reported. " +
	"The data comes from " + sourceName + " and is reported by players: each row gives market_updated_at and market_age_hours, and an answer should say how old its data is. " +
	"Fleet carriers and Odyssey on-foot settlements are left out unless include_fleet_carriers or include_settlements is true; " +
	"carrier prices and stock change quickly, and carriers move. " +
	referenceSystemOnlySentence +
	referenceSystemSentence +
	"Results come in pages of at most limit rows; next_page, when present, is the page to ask for next.\n" +
	`Example: {"reference_system": "Sol", "commodity": "Tritium", "intent": "buy", "min_quantity": 1000, "max_distance_ly": 50}`

// findCommodityMarketsInput is the tool's arguments: the shared station
// arguments, the settlements switch, and the market question.
type findCommodityMarketsInput struct {
	stationArgs
	settlementArg
	Commodity   string             `json:"commodity" jsonschema:"The commodity's name, for example Tritium. It is matched against Spansh's names, ignoring case, spaces and punctuation, and a final s on a word."`
	Intent      search.TradeSide   `json:"intent" jsonschema:"buy: the player wants to buy the commodity, so find stations that sell it. sell: the player wants to sell it, so find stations that buy it."`
	MinQuantity int                `json:"min_quantity,omitempty" jsonschema:"Least stock when buying, or least demand when selling, in units. The default depends on intent, as the tool description says."`
	MaxAgeDays  int                `json:"max_age_days,omitempty" jsonschema:"How old the market data may be, in days. Older data is never shown."`
	SortBy      search.StationSort `json:"sort_by,omitempty" jsonschema:"price: cheapest first when buying, best-paying first when selling. distance: nearest first."`
}

// findCommodityMarketsOutput is the tool's answer.
type findCommodityMarketsOutput struct {
	ReferenceSystem string `json:"reference_system" jsonschema:"The canonical name of the system the search measured distance from."`
	playerLocation
	Commodity string           `json:"commodity" jsonschema:"Spansh's exact name for the commodity the search matched."`
	Intent    search.TradeSide `json:"intent" jsonschema:"buy or sell, as asked."`
	Stations  []marketRow      `json:"stations" jsonschema:"The stations found, in the order asked for. Empty when nothing matched."`
	pageInfo
}

// marketRow is one station's market for the commodity. It carries names and
// no ids.
type marketRow struct {
	stationBase
	PriceCR         int    `json:"price_cr" jsonschema:"Credits per unit: what the player pays when buying, or is paid when selling."`
	Quantity        int    `json:"quantity" jsonschema:"Units the station has to sell when buying, or will buy when selling."`
	MarketUpdatedAt string `json:"market_updated_at" jsonschema:"When the station's market data was last reported, in UTC (RFC 3339)."`
	MarketAgeHours  int64  `json:"market_age_hours" jsonschema:"Whole hours since market_updated_at."`
}

// marketQueryFields maps each StationQuery and MarketFilter field
// find_commodity_markets sets, by its Go name, to the property that sets it,
// for error wording.
var marketQueryFields = with(stationArgFields, map[string]string{
	"Commodity":   "commodity",
	"Side":        "intent",
	"MinQuantity": "min_quantity",
	"MaxAgeDays":  "max_age_days",
	"Sort":        "sort_by",
})

// The floor of min_quantity. Normalize reads 0 as the default and rejects
// negatives, so a floor of 1 cannot disagree with it. A minimum quantity of
// 0 would admit stations that list the commodity with none. min_quantity has
// no schema default: it depends on intent, so the description states it.
var floorQuantity = 1.0

// findCommodityMarketsDef returns the tool's Def. Every enum list, limit and
// default comes from package search.
func findCommodityMarketsDef() toolkit.Def {
	maxAge := float64(search.MaxAgeDaysLimit)
	return toolkit.Def{
		Name:        findCommodityMarketsName,
		Description: findCommodityMarketsDescription,
		OpenWorld:   true,
		Props: with(stationArgProps(), settlementArgProps(), map[string]toolkit.Prop{
			"intent":       {Enum: strs(search.AllTradeSides())},
			"min_quantity": {Min: &floorQuantity},
			"max_age_days": {Min: &floorAgeDays, Max: &maxAge, Default: search.DefaultMarketMaxAgeDays},
			// Normalize makes price the default for a query with a market part.
			"sort_by": {Enum: strs(search.AllStationSorts()), Default: string(search.SortPrice)},
		}),
	}
}

func addFindCommodityMarkets(s *mcp.Server, svc Searcher, now func() time.Time, st starts) error {
	return toolkit.Add(s, findCommodityMarketsDef(), func(ctx context.Context, in findCommodityMarketsInput) (findCommodityMarketsOutput, error) {
		ref, from, err := st.resolve(ctx, in.ReferenceSystem, referenceArg)
		if err != nil {
			return findCommodityMarketsOutput{}, err
		}
		in.ReferenceSystem = ref
		p, err := svc.Stations(ctx, marketQuery(in))
		if err != nil {
			return findCommodityMarketsOutput{}, from.toolError(err, marketQueryFields)
		}
		at := now()
		out, err := marketsOutput(in, p, at)
		if err != nil {
			return findCommodityMarketsOutput{}, from.toolError(err, marketQueryFields)
		}
		out.playerLocation = from.reference(at)
		return out, nil
	})
}

// marketQuery maps the arguments to the domain query, field by field.
func marketQuery(in findCommodityMarketsInput) search.StationQuery {
	q := in.stationArgs.query()
	in.settlementArg.apply(&q)
	q.Market = &search.MarketFilter{
		Commodity:   in.Commodity,
		Side:        in.Intent,
		MinQuantity: in.MinQuantity,
	}
	q.MaxAgeDays = in.MaxAgeDays
	q.Sort = in.SortBy
	return q
}

// marketsOutput maps a page to the answer. now is the time ages are measured
// from. The commodity and the side come from the page, as the search ran
// them, so the answer shows the source's exact name even with no rows. A
// page without its market part, or a row without its offer, cannot come from
// search.Service, which verifies both; either is an error.
func marketsOutput(in findCommodityMarketsInput, p search.StationPage, now time.Time) (findCommodityMarketsOutput, error) {
	if p.Market == nil {
		return findCommodityMarketsOutput{}, fmt.Errorf("searchtools: the page of a market search has no market part")
	}
	out := findCommodityMarketsOutput{
		ReferenceSystem: p.Reference.Name,
		Commodity:       p.Market.Commodity,
		Intent:          p.Market.Side,
		Stations:        make([]marketRow, 0, len(p.Stations)), // never nil: nil encodes as null
		pageInfo:        pageInfoOf(p, widenMarkets(in)),
	}
	for i, st := range p.Stations {
		if st.Market == nil {
			return findCommodityMarketsOutput{}, fmt.Errorf("searchtools: row %d (%q) of a market search has no offer", i, st.Name)
		}
		out.Stations = append(out.Stations, marketRowOf(st, p.Market.Side, now))
	}
	return out, nil
}

func marketRowOf(st search.Station, side search.TradeSide, now time.Time) marketRow {
	price, quantity := st.Market.For(side)
	return marketRow{
		stationBase:     stationBaseOf(st),
		PriceCR:         price,
		Quantity:        quantity,
		MarketUpdatedAt: timestamp(st.MarketUpdatedAt),
		MarketAgeHours:  ageHours(st.MarketUpdatedAt, now),
	}
}

// widenMarkets lists what to change to widen a find_commodity_markets search
// that found nothing. An absent value is the default.
func widenMarkets(in findCommodityMarketsInput) []string {
	var own []string
	if in.MaxAgeDays < search.MaxAgeDaysLimit {
		own = append(own, fmt.Sprintf("raise max_age_days, up to %d, though older prices may have changed", search.MaxAgeDaysLimit))
	}
	if in.MinQuantity > in.Intent.DefaultMinQuantity() {
		own = append(own, "lower min_quantity")
	}
	return append(in.stationArgs.widen(own...), in.settlementArg.widen()...)
}
