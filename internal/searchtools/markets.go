package searchtools

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// findCommodityMarketsName is the tool's name.
const findCommodityMarketsName = "find_commodity_markets"

// rareGoodsSentences say what the tool knows of rare goods: the two marks
// Spansh puts on a row of a named commodity, the search for the stations
// rare goods come from with the arguments it refuses, the two default ages
// of max_age_days, taken from package search, that Spansh holds no
// allocation limit, and what a search to sell a rare good was seen to find,
// dated, since it is what Spansh held that day and not a rule of the game.
// The server holds no list of rare goods: every word here rests on Spansh's
// marks.
var rareGoodsSentences = "A row of a named commodity has rare_good true when " + sourceName + " marks the commodity as a rare good, " +
	"and home_station true when " + sourceName + " marks the station as the one that rare good comes from. " +
	"With rare_goods true and no commodity, the search is instead for the stations that rare goods come from, nearest first: " +
	"each row lists in home_rare_goods the rare goods that come from the station, each with the price and the supply " + sourceName + " last had for it, either of which can be 0. " +
	"commodity, min_quantity, intent sell and sort_by price are then refused. " +
	fmt.Sprintf("Left out, max_age_days is %d for a named commodity and %d with rare_goods. ", search.DefaultMarketMaxAgeDays, search.DefaultRareGoodsMaxAgeDays) +
	sourceName + " holds no allocation limit: for a rare good it has the supply, demand and prices it has for any commodity and nothing more, " +
	"and what the supply of a rare good means is not known. " +
	"Frontier has said that each commander has a personal allocation of a rare good; nothing this server reads gives it. " +
	"To sell a rare good, name it with intent sell. " +
	"On 2026-12-11 such a search, with fleet carriers and settlements left out, found no station for any of the four rare goods tried, " +
	"because no station of the other types listed a demand of 2 or more for them; that is what " + sourceName + " held that day, not a rule of the game."

// findCommodityMarketsDescription is what the model reads to decide when and
// how to call the tool. Key words come first; it ends with one example call.
// The per-side defaults of min_quantity, and the defaults of max_age_days
// and sort_by, which depend on what is searched for, are stated here, from
// package search, because a schema default cannot depend on another
// argument.
var findCommodityMarketsDescription = "Finds Elite Dangerous station markets near a reference system where the player can buy or sell a commodity, " +
	"best price first unless sort_by is distance: cheapest when buying, best-paying when selling. " +
	"With intent buy, a row is a station that sells the commodity: price_cr is what the player pays per unit, and quantity is the station's stock. " +
	"With intent sell, a row is a station that buys it: price_cr is what the player is paid per unit, and quantity is the station's demand. " +
	fmt.Sprintf("Left out, min_quantity is %d when buying and %d when selling: ", search.SideBuy.DefaultMinQuantity(), search.SideSell.DefaultMinQuantity()) +
	sourceName + " reports a station that does not buy the commodity as a demand of 1, so a sell row with quantity 1 means the station states no demand. " +
	"The commodity is matched against " + sourceName + "'s list of names, " + namesMatchedIgnoring + "; " + nameRefused + ". " +
	rareGoodsSentences + " " +
	"Market data older than max_age_days is never shown, so an empty answer can mean only that no recent data was reported. " +
	"The data comes from " + sourceName + " and is reported by players: each row gives market_updated_at and market_age_hours, and an answer should say how old its data is. " +
	ageUnknownSentence +
	stationFiltersSentence +
	"Fleet carriers and Odyssey on-foot settlements are left out unless include_fleet_carriers or include_settlements is true; " +
	"carrier prices and stock change quickly, and carriers move. " +
	carrierAccessSentence +
	referenceSystemOnlySentence +
	referenceSystemSentence +
	"Results come in pages of at most limit rows; next_page, when present, is the page to ask for next.\n" +
	`Example: {"reference_system": "Sol", "commodity": "Tritium", "intent": "buy", "min_quantity": 1000, "max_distance_ly": 50}`

// noMarketQuestion is the error a call that names no commodity and does not
// set rare_goods gets. The rule is this tool's: the schema requires neither,
// since a rare goods search names no commodity.
const noMarketQuestion = "The call names no commodity and does not set rare_goods, so there is nothing to search for. " +
	"Name a commodity and an intent, or set rare_goods to true for the stations that rare goods come from, and call again."

// findCommodityMarketsInput is the tool's arguments: the shared station
// arguments, the settlements switch, the shared station filters, and the
// market question: one commodity to buy or sell, or the stations rare goods
// come from. commodity, intent, max_age_days and sort_by have no schema
// default, so a call that leaves one out reaches the handler as zero, and
// Normalize applies the default of the search asked for.
type findCommodityMarketsInput struct {
	stationArgs
	settlementArg
	stationFilterArgs
	Commodity   string             `json:"commodity,omitempty" jsonschema:"The commodity's name, for example Tritium. It is matched against Spansh's names, ignoring case, spaces and punctuation. Left out when rare_goods is true."`
	Intent      search.TradeSide   `json:"intent,omitempty" jsonschema:"buy: the player wants to buy the commodity, so find stations that sell it. sell: the player wants to sell it, so find stations that buy it. Required with a commodity; with rare_goods it is left out or buy."`
	MinQuantity int                `json:"min_quantity,omitempty" jsonschema:"Least stock when buying, or least demand when selling, in units. The default depends on intent, as the tool description says. Refused with rare_goods."`
	MaxAgeDays  int                `json:"max_age_days,omitempty" jsonschema:"How old the market data may be, in days. Older data is never shown. Left out, it is 3 for a named commodity and 30 with rare_goods."`
	SortBy      search.StationSort `json:"sort_by,omitempty" jsonschema:"price: cheapest first when buying, best-paying first when selling. distance: nearest first. Left out, it is price for a named commodity; with rare_goods rows are nearest first, and price is refused."`
	RareGoods   bool               `json:"rare_goods,omitempty" jsonschema:"True: instead of one commodity, find the stations that rare goods come from, nearest first, each row with the rare goods that come from it. Spansh marks which goods are rare and where each comes from; the server holds no list of them."`
}

// findCommodityMarketsOutput is the tool's answer.
type findCommodityMarketsOutput struct {
	ReferenceSystem string `json:"reference_system" jsonschema:"The canonical name of the system the search measured distance from."`
	playerLocation
	Commodity string           `json:"commodity,omitempty" jsonschema:"Spansh's exact name for the commodity the search matched. Absent for a rare goods search."`
	Intent    search.TradeSide `json:"intent" jsonschema:"buy or sell, as asked; buy for a rare goods search."`
	RareGoods bool             `json:"rare_goods,omitempty" jsonschema:"True when the search was for the stations that rare goods come from. Absent otherwise."`
	Stations  []marketRow      `json:"stations" jsonschema:"The stations found, in the order asked for. Empty when nothing matched, or when carrier_docking_access left out every station of the page."`
	unmappedWarnings
	pageInfo
}

// marketRow is one station's market for the commodity, or, in a rare goods
// search, the rare goods that come from the station. It carries names and
// no ids. A price or a quantity of 0 is shown: only a row of a rare goods
// search has neither.
type marketRow struct {
	stationBase
	PriceCR              *int           `json:"price_cr,omitempty" jsonschema:"Credits per unit: what the player pays when buying, or is paid when selling. Absent for a rare goods search, where each good of home_rare_goods has its own."`
	Quantity             *int           `json:"quantity,omitempty" jsonschema:"Units the station has to sell when buying, or will buy when selling. Absent for a rare goods search."`
	RareGood             bool           `json:"rare_good,omitempty" jsonschema:"True when Spansh marks the commodity as a rare good. Absent otherwise."`
	HomeStation          bool           `json:"home_station,omitempty" jsonschema:"True when Spansh marks this station as the one the rare good comes from. Absent otherwise."`
	MarketUpdatedAt      string         `json:"market_updated_at" jsonschema:"When the station's market data was last reported, in UTC (RFC 3339)."`
	MarketAgeHours       *int64         `json:"market_age_hours,omitempty" jsonschema:"Whole hours since market_updated_at. Absent when market_updated_at lies more than five minutes in the future: the age is then unknown."`
	HomeRareGoods        []homeRareGood `json:"home_rare_goods,omitempty" jsonschema:"The rare goods that come from this station, as Spansh marks them, in Spansh's order: at most 4. Present only for a rare goods search."`
	HomeRareGoodsOmitted int            `json:"home_rare_goods_omitted,omitempty" jsonschema:"How many more rare goods come from this station than home_rare_goods lists. Present only then."`
}

// homeRareGood is one rare good that comes from a station, with what Spansh
// last had for it there. Each figure is shown when it is 0.
type homeRareGood struct {
	Commodity string `json:"commodity" jsonschema:"Spansh's name for the rare good."`
	PriceCR   int    `json:"price_cr" jsonschema:"Credits per unit the player pays, as Spansh last had it. It can be 0."`
	Supply    int    `json:"supply" jsonschema:"The supply Spansh last had for the good at this station, which can be 0. Spansh holds no allocation limit, and whether this figure is the station's stock, the most one commander may buy or something else is not known."`
}

// marketQueryFields maps each StationQuery and MarketFilter field
// find_commodity_markets sets, by its Go name, to the property that sets it,
// for error wording.
var marketQueryFields = with(stationArgFields, stationFilterFields, map[string]string{
	"Commodity":     "commodity",
	"Side":          "intent",
	"MinQuantity":   "min_quantity",
	"MaxAgeDays":    "max_age_days",
	"Sort":          "sort_by",
	"HomeRareGoods": "rare_goods",
})

// marketWarnings is what find_commodity_markets' warnings say that is its
// own, for either search: no row has a property of a covered filter.
var marketWarnings = stationFilterWarnings(marketQueryFields, rowsNeverHaveIt)

// The floor of min_quantity. Normalize reads 0 as the default and rejects
// negatives, so a floor of 1 cannot disagree with it. A minimum quantity of
// 0 would admit stations that list the commodity with none. min_quantity has
// no schema default: it depends on intent, so the description states it.
var floorQuantity = 1.0

// findCommodityMarketsDef returns the tool's Def. Every enum list, limit and
// default comes from package search. max_age_days and sort_by have no schema
// default: each default depends on whether a commodity or the rare goods are
// searched for, and the SDK would fill a schema default in before the
// handler could tell it from a value the caller gave. The description and
// the schema texts state them, and Normalize applies them.
func findCommodityMarketsDef() toolkit.Def {
	maxAge := float64(search.MaxAgeDaysLimit)
	return toolkit.Def{
		Name:        findCommodityMarketsName,
		Description: findCommodityMarketsDescription,
		OpenWorld:   true,
		Props: with(stationArgProps(), settlementArgProps(), stationFilterProps(), map[string]toolkit.Prop{
			"intent":       {Enum: strs(search.AllTradeSides())},
			"min_quantity": {Min: &floorQuantity},
			"max_age_days": {Min: &floorAgeDays, Max: &maxAge},
			"sort_by":      {Enum: strs(search.AllStationSorts())},
			"rare_goods":   {Default: search.StationQuery{}.HomeRareGoods},
		}),
	}
}

func addFindCommodityMarkets(s *mcp.Server, svc Searcher, now func() time.Time, st starts) error {
	return toolkit.Add(s, findCommodityMarketsDef(), func(ctx context.Context, in findCommodityMarketsInput) (findCommodityMarketsOutput, error) {
		// The tool's own question comes first, then the rules of
		// updated_after, and then the domain's rules of the arguments, such
		// as a commodity with no intent, checked with a stand-in for a
		// system the call did not name: a call any of them refuses reads no
		// journal file and sends nothing.
		if err := in.check(); err != nil {
			return findCommodityMarketsOutput{}, err
		}
		after, err := readUpdatedAfter(in.UpdatedAfter, now())
		if err != nil {
			return findCommodityMarketsOutput{}, err
		}
		unread := in
		unread.ReferenceSystem = orStandIn(in.ReferenceSystem)
		ref, from, err := checkedStart(ctx, st, marketQuery(unread, after), marketQueryFields, in.ReferenceSystem, referenceArg)
		if err != nil {
			return findCommodityMarketsOutput{}, err
		}
		in.ReferenceSystem = ref
		p, err := svc.Stations(ctx, marketQuery(in, after))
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

// check applies the tool's own rules of the call: a call asks for a
// commodity or for the rare goods, and a rare goods search takes none of the
// arguments that belong to one commodity. A commodity with no intent is
// left to Normalize, whose rule and words it is, and which the handler runs
// before it reads a journal file.
func (in findCommodityMarketsInput) check() error {
	if !in.RareGoods {
		if in.Commodity == "" {
			return toolkit.UserError(noMarketQuestion)
		}
		return nil
	}
	if refused := in.refusedWithRareGoods(); len(refused) > 0 {
		return toolkit.UserError("With rare_goods true the search is for the stations that rare goods come from, " +
			"and these arguments do not apply to it: " + strings.Join(refused, ", ") + ". " +
			"Leave them out and call again; to buy or sell one rare good, name it in commodity and leave rare_goods out.")
	}
	return nil
}

// rareGoodsRefusals is the one list of the arguments a rare goods search
// does not take, in the order a refusal names them: the words that name
// each, and whether a call gave it. refusedWithRareGoods reads it, and a
// test holds the sentence of rareGoodsSentences that lists them to its
// words, so the description cannot name another list than the tool refuses.
var rareGoodsRefusals = []struct {
	words string
	given func(findCommodityMarketsInput) bool
}{
	{"commodity", func(in findCommodityMarketsInput) bool { return in.Commodity != "" }},
	{"intent sell", func(in findCommodityMarketsInput) bool { return in.Intent == search.SideSell }},
	{"min_quantity", func(in findCommodityMarketsInput) bool { return in.MinQuantity != 0 }},
	{"sort_by price", func(in findCommodityMarketsInput) bool { return in.SortBy == search.SortPrice }},
}

// refusedWithRareGoods returns the arguments of the call that a rare goods
// search does not take, as the refusal names them, in the list's order.
func (in findCommodityMarketsInput) refusedWithRareGoods() []string {
	var refused []string
	for _, r := range rareGoodsRefusals {
		if r.given(in) {
			refused = append(refused, r.words)
		}
	}
	return refused
}

// marketQuery maps the arguments to the domain query, field by field: a
// market part for a commodity, or HomeRareGoods with no market part.
// updatedAfter is the time updated_after was read as, the zero time for none.
func marketQuery(in findCommodityMarketsInput, updatedAfter time.Time) search.StationQuery {
	q := in.stationArgs.query()
	in.settlementArg.apply(&q)
	in.stationFilterArgs.apply(&q, updatedAfter)
	if in.RareGoods {
		q.HomeRareGoods = true
	} else {
		q.Market = &search.MarketFilter{
			Commodity:   in.Commodity,
			Side:        in.Intent,
			MinQuantity: in.MinQuantity,
		}
	}
	q.MaxAgeDays = in.MaxAgeDays
	q.Sort = in.SortBy
	return q
}

// marketsOutput maps a page to the answer, with a warning for each of the
// page's notes. now is the time ages are measured from. The commodity and the
// side come from the page, as the search ran them, so the answer shows the
// source's exact name even with no rows. A page without its market part, or a
// row without its offer, cannot come from search.Service, which verifies both;
// either is an error. A rare goods search has a mapping of its own.
func marketsOutput(in findCommodityMarketsInput, p search.StationPage, now time.Time) (findCommodityMarketsOutput, error) {
	list, err := warningsOf(p.Unmapped, marketWarnings)
	if err != nil {
		return findCommodityMarketsOutput{}, err
	}
	warnings := unmappedWarnings{Warnings: list}
	if in.RareGoods {
		return rareGoodsOutput(in, p, warnings, now)
	}
	if p.Market == nil {
		return findCommodityMarketsOutput{}, fmt.Errorf("searchtools: the page of a market search has no market part")
	}
	out := findCommodityMarketsOutput{
		ReferenceSystem:  p.Reference.Name,
		Commodity:        p.Market.Commodity,
		Intent:           p.Market.Side,
		Stations:         make([]marketRow, 0, len(p.Stations)), // never nil: nil encodes as null
		unmappedWarnings: warnings,
		pageInfo:         pageInfoOf(p, widenMarkets(in)),
	}
	for i, st := range p.Stations {
		if st.Market == nil {
			return findCommodityMarketsOutput{}, fmt.Errorf("searchtools: row %d (%q) of a market search has no offer", i, st.Name)
		}
		out.Stations = append(out.Stations, marketRowOf(st, p.Market.Side, now))
	}
	return out, nil
}

// rareGoodsOutput maps the page of a search for the stations rare goods come
// from, with warnings, those of the page. A page with a market part, or a row
// with no rare good, cannot come from search.Service, which refuses the one
// and verifies the other; either is an error.
func rareGoodsOutput(in findCommodityMarketsInput, p search.StationPage, warnings unmappedWarnings, now time.Time) (findCommodityMarketsOutput, error) {
	if p.Market != nil {
		return findCommodityMarketsOutput{}, fmt.Errorf("searchtools: the page of a rare goods search has a market part")
	}
	out := findCommodityMarketsOutput{
		ReferenceSystem:  p.Reference.Name,
		Intent:           search.SideBuy,
		RareGoods:        true,
		Stations:         make([]marketRow, 0, len(p.Stations)), // never nil: nil encodes as null
		unmappedWarnings: warnings,
		pageInfo:         pageInfoOf(p, widenMarkets(in)),
	}
	for i, st := range p.Stations {
		if len(st.RareGoods) == 0 {
			return findCommodityMarketsOutput{}, fmt.Errorf("searchtools: row %d (%q) of a rare goods search has no rare good", i, st.Name)
		}
		out.Stations = append(out.Stations, rareGoodsRowOf(st, now))
	}
	return out, nil
}

func marketRowOf(st search.Station, side search.TradeSide, now time.Time) marketRow {
	price, quantity := st.Market.For(side)
	return marketRow{
		stationBase:     stationBaseOf(st),
		PriceCR:         &price,
		Quantity:        &quantity,
		RareGood:        st.Market.Rare,
		HomeStation:     st.Market.HomeStation,
		MarketUpdatedAt: timestamp(st.MarketUpdatedAt),
		MarketAgeHours:  ageHours(st.MarketUpdatedAt, now),
	}
}

// rareGoodsRowOf maps one row of a rare goods search: the station, the age
// of its market, and each rare good with the price the player pays and the
// supply.
func rareGoodsRowOf(st search.Station, now time.Time) marketRow {
	goods := make([]homeRareGood, len(st.RareGoods))
	for i, o := range st.RareGoods {
		goods[i] = homeRareGood{Commodity: o.Commodity, PriceCR: o.BuyPrice, Supply: o.Supply}
	}
	return marketRow{
		stationBase:          stationBaseOf(st),
		MarketUpdatedAt:      timestamp(st.MarketUpdatedAt),
		MarketAgeHours:       ageHours(st.MarketUpdatedAt, now),
		HomeRareGoods:        goods,
		HomeRareGoodsOmitted: st.RareGoodsOmitted,
	}
}

// widenMarkets lists what to change to widen a find_commodity_markets search
// that found nothing. An absent value is the default. A rare goods search
// takes no min_quantity, so it is never told to lower one.
func widenMarkets(in findCommodityMarketsInput) []string {
	var own []string
	if in.MaxAgeDays < search.MaxAgeDaysLimit {
		own = append(own, fmt.Sprintf("raise max_age_days, up to %d, though older prices may have changed", search.MaxAgeDaysLimit))
	}
	if !in.RareGoods && in.MinQuantity > in.Intent.DefaultMinQuantity() {
		own = append(own, "lower min_quantity")
	}
	own = append(own, in.stationFilterArgs.widen()...)
	return append(in.stationArgs.widen(own...), in.settlementArg.widen()...)
}
