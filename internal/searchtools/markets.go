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
// rare goods come from with the arguments that narrow it and those it
// refuses, the two default ages
// of max_age_days, taken from package search, that Spansh holds no
// allocation limit, and what a search to sell a rare good was seen to find,
// dated, since it is what Spansh held that day and not a rule of the game.
// The server holds no list of rare goods: every word here rests on Spansh's
// marks.
var rareGoodsSentences = "A row of a named commodity has rare_good true when " + sourceName + " marks the commodity as a rare good, " +
	"and home_station true when " + sourceName + " marks the station as the one that rare good comes from. " +
	"With rare_goods true, the search is instead for the stations that rare goods come from, nearest first by default: " +
	"each row lists in home_rare_goods the rare goods that come from the station and meet the search, each with the price and the supply " + sourceName + " last had for it, either of which can be 0. " +
	"commodity, min_quantity and max_price_cr then narrow the goods; intent sell, min_price_cr, sort_by price and sort_by quantity are refused. " +
	fmt.Sprintf("Left out, max_age_days is %d, and %d with rare_goods. ", search.DefaultMarketMaxAgeDays, search.DefaultRareGoodsMaxAgeDays) +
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
	"best price first by default: cheapest when buying, best-paying when selling. " +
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
// since a rare goods search need not name a commodity, and a search for one
// commodity sets no rare_goods.
const noMarketQuestion = "The call names no commodity and does not set rare_goods, so there is nothing to search for. " +
	"Name a commodity and an intent, or set rare_goods to true for the stations that rare goods come from, and call again."

// homeStationNotListedHint is the sentence of the hint of a rare goods search
// that found nothing at all. Spansh's rare good and home station marks stand on
// the entries of a station's market, so a home station whose market does not
// list its good now is not found, however wide the search.
const homeStationNotListedHint = "Spansh marks a rare good's home station on that station's market data, " +
	"so a home station whose market does not list the good now is not found."

// findCommodityMarketsInput is the tool's arguments: the shared station
// arguments, the settlements switch, the shared station filters, the order, and
// the market question: one commodity to buy or sell, or the stations rare goods
// come from, which commodity, min_quantity and max_price_cr then narrow. The
// price limits are pointers, so that a given 0 is refused and never read as
// no limit. commodity, intent, max_age_days and sort_by have no schema
// default, so a call that leaves one out reaches the handler as zero, and
// Normalize applies the default of the search asked for.
type findCommodityMarketsInput struct {
	stationArgs
	settlementArg
	stationFilterArgs
	marketSortArgs
	Commodity   string           `json:"commodity,omitempty" jsonschema:"The commodity's name, for example Tritium. It is matched against Spansh's names, ignoring case, spaces and punctuation. With rare_goods it may be left out; given, it names the one rare good to find the station of."`
	Intent      search.TradeSide `json:"intent,omitempty" jsonschema:"buy: the player wants to buy the commodity, so find stations that sell it. sell: the player wants to sell it, so find stations that buy it. Required unless rare_goods is true; it is then left out or buy."`
	MinQuantity int              `json:"min_quantity,omitempty" jsonschema:"Least stock when buying, or least demand when selling, in units. The default depends on intent, as the tool description says. With rare_goods it is the least supply Spansh last had for the rare good, with no default."`
	MaxPriceCR  *int             `json:"max_price_cr,omitempty" jsonschema:"Buying: the most to pay for one unit, in credits. With rare_goods it is the most to pay for the rare good, and a good listed at price 0 is not found by it. Refused with intent sell, where min_price_cr is the limit. No limit when absent."`
	MinPriceCR  *int             `json:"min_price_cr,omitempty" jsonschema:"Selling: the least to be paid for one unit, in credits. Refused with intent buy and with rare_goods, where max_price_cr is the limit. No limit when absent."`
	MaxAgeDays  int              `json:"max_age_days,omitempty" jsonschema:"How old the market data may be, in days. Older data is never shown. Left out, it is 3, and 30 with rare_goods."`
	RareGoods   bool             `json:"rare_goods,omitempty" jsonschema:"True: find the stations that rare goods come from, nearest first by default, each row with the rare goods that come from it and meet commodity, min_quantity and max_price_cr, when given. Spansh marks which goods are rare and where each comes from; the server holds no list of them. A station is found only while the market data Spansh has for it lists the good, so a rare good's home station can be missing from an answer."`
}

// findCommodityMarketsOutput is the tool's answer.
type findCommodityMarketsOutput struct {
	ReferenceSystem string `json:"reference_system" jsonschema:"The canonical name of the system the search measured distance from."`
	playerLocation
	Commodity string           `json:"commodity,omitempty" jsonschema:"Spansh's exact name for the commodity the search matched. Absent for a rare goods search that names none."`
	Intent    search.TradeSide `json:"intent" jsonschema:"buy or sell, as asked; buy for a rare goods search."`
	RareGoods bool             `json:"rare_goods,omitempty" jsonschema:"True when the search was for the stations that rare goods come from. Absent otherwise."`
	Stations  []marketRow      `json:"stations" jsonschema:"The stations found, in the order asked for. Empty when nothing matched, or when carrier_docking_access left out every station of the page."`
	ageLimitOut
	unmappedWarnings
	pageInfo
}

// marketRow is one station's market for the commodity, or, in a rare goods
// search, the rare goods that come from the station. It carries names and
// no ids. A price or a quantity of 0 is shown: only a row of a rare goods
// search has neither. Its RareGood and HomeStation are set when the search
// names the good, as a row of a named commodity has them. Of what the station
// filters asked it shows only what the call's filters matched it on
// (matchedOut).
type marketRow struct {
	stationBase
	matchedOut
	visitsOut
	sortValueOut
	PriceCR              *int           `json:"price_cr,omitempty" jsonschema:"Credits per unit: what the player pays when buying, or is paid when selling. Absent for a rare goods search, where each good of home_rare_goods has its own."`
	Quantity             *int           `json:"quantity,omitempty" jsonschema:"Units the station has to sell when buying, or will buy when selling. Absent for a rare goods search."`
	RareGood             bool           `json:"rare_good,omitempty" jsonschema:"True when Spansh marks the commodity as a rare good. Absent otherwise."`
	HomeStation          bool           `json:"home_station,omitempty" jsonschema:"True when Spansh marks this station as the one the rare good comes from. Absent otherwise."`
	MarketUpdatedAt      string         `json:"market_updated_at" jsonschema:"When the station's market data was last reported, in UTC (RFC 3339)."`
	MarketAgeHours       *int64         `json:"market_age_hours,omitempty" jsonschema:"Whole hours since market_updated_at. Absent when market_updated_at lies more than five minutes in the future: the age is then unknown."`
	HomeRareGoods        []homeRareGood `json:"home_rare_goods,omitempty" jsonschema:"The rare goods that come from this station, as Spansh marks them, and meet the search, in Spansh's order: at most 4. Present only for a rare goods search."`
	HomeRareGoodsOmitted int            `json:"home_rare_goods_omitted,omitempty" jsonschema:"How many more rare goods that come from this station meet the search than home_rare_goods lists. Present only then."`
}

// homeRareGood is one rare good that comes from a station, with what Spansh
// last had for it there. Each figure is shown when it is 0.
type homeRareGood struct {
	Commodity string `json:"commodity" jsonschema:"Spansh's name for the rare good."`
	PriceCR   int    `json:"price_cr" jsonschema:"Credits per unit the player pays, as Spansh last had it. It can be 0."`
	Supply    int    `json:"supply" jsonschema:"The supply Spansh last had for the good at this station, which can be 0. Spansh holds no allocation limit, and whether this figure is the station's stock, the most one commander may buy or something else is not known."`
}

// marketQueryFields maps each StationQuery, MarketFilter and RareGoodFilter
// field find_commodity_markets sets, by its Go name, to the property that sets
// it, for error wording.
var marketQueryFields = with(stationArgFields, stationFilterFields, stationSortFields, map[string]string{
	"Commodity":     "commodity",
	"Side":          "intent",
	"MinQuantity":   "min_quantity",
	"MaxPrice":      "max_price_cr",
	"MinPrice":      "min_price_cr",
	"MaxAgeDays":    "max_age_days",
	"HomeRareGoods": "rare_goods",
})

// marketWarnings is what find_commodity_markets' warnings say that is its
// own, for either search.
var marketWarnings = stationFilterWarnings(marketQueryFields)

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
		Props: with(stationArgProps(), settlementArgProps(), stationFilterProps(), sortArgProps(search.StationSortsFor(true)), map[string]toolkit.Prop{
			"intent":       {Enum: strs(search.AllTradeSides())},
			"min_quantity": {Min: &floorQuantity},
			"max_price_cr": priceProp(),
			"min_price_cr": priceProp(),
			"max_age_days": {Min: &floorAgeDays, Max: &maxAge},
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
// commodity or for the rare goods, and a rare goods search, which buys and
// whose rows have no price or quantity of their own to sort by, takes none of
// the arguments that ask otherwise. A
// commodity with no intent, and a price limit of the other intent, are left to
// Normalize, whose rule and words it is, and which the handler runs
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
// Its orders are those that need a commodity (marketSortRefusals).
var rareGoodsRefusals = append([]rareGoodsRefusal{
	{"intent sell", func(in findCommodityMarketsInput) bool { return in.Intent == search.SideSell }},
	{"min_price_cr", func(in findCommodityMarketsInput) bool { return in.MinPriceCR != nil }},
}, marketSortRefusals()...)

// rareGoodsRefusal is one argument a rare goods search does not take.
type rareGoodsRefusal struct {
	words string
	given func(findCommodityMarketsInput) bool
}

// marketSortRefusals returns a refusal for each order that needs a commodity,
// by the domain's one rule of which do (search.StationSort.NeedsMarket): a rare
// goods search has no market part to sort by.
func marketSortRefusals() []rareGoodsRefusal {
	var refusals []rareGoodsRefusal
	for _, by := range search.AllStationSorts() {
		if by.NeedsMarket() {
			refusals = append(refusals, rareGoodsRefusal{
				sortByArg + " " + string(by),
				func(in findCommodityMarketsInput) bool { return in.SortBy == by },
			})
		}
	}
	return refusals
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
// market part for a commodity, or HomeRareGoods, narrowed by RareGood, with no
// market part. A RareGood that gives nothing is none, as Normalize reads it.
// updatedAfter is the time updated_after was read as, the zero time for none.
func marketQuery(in findCommodityMarketsInput, updatedAfter time.Time) search.StationQuery {
	q := in.stationArgs.query()
	in.settlementArg.apply(&q)
	in.stationFilterArgs.apply(&q, updatedAfter)
	if in.RareGoods {
		q.HomeRareGoods = true
		q.RareGood = &search.RareGoodFilter{
			Commodity:   in.Commodity,
			MinQuantity: in.MinQuantity,
			MaxPrice:    clonePtr(in.MaxPriceCR),
		}
	} else {
		q.Market = &search.MarketFilter{
			Commodity:   in.Commodity,
			Side:        in.Intent,
			MinQuantity: in.MinQuantity,
			MaxPrice:    clonePtr(in.MaxPriceCR),
			MinPrice:    clonePtr(in.MinPriceCR),
		}
	}
	q.MaxAgeDays = in.MaxAgeDays
	q.Sort = in.marketSortArgs.order()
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
		ageLimitOut:      ageLimitOf(in.MaxAgeDays, p),
		pageInfo:         pageInfoOf(p, widenMarkets(in), in.marketSortArgs.order()),
	}
	for i, st := range p.Stations {
		if st.Market == nil {
			return findCommodityMarketsOutput{}, fmt.Errorf("searchtools: row %d (%q) of a market search has no offer", i, st.Name)
		}
		out.Stations = append(out.Stations, marketRowOf(st, in, p.Market.Side, now))
	}
	return out, nil
}

// rareGoodsOutput maps the page of a search for the stations rare goods come
// from, with warnings, those of the page. The good's name comes from the page,
// as the search ran it, so the answer shows the source's exact name even with
// no rows. A page with a market part, a page without the good the call names,
// or a row with no rare good cannot come from search.Service; each is an
// error.
func rareGoodsOutput(in findCommodityMarketsInput, p search.StationPage, warnings unmappedWarnings, now time.Time) (findCommodityMarketsOutput, error) {
	if p.Market != nil {
		return findCommodityMarketsOutput{}, fmt.Errorf("searchtools: the page of a rare goods search has a market part")
	}
	var good string
	if in.namesRareGood() {
		if p.RareGood == nil || p.RareGood.Commodity == "" {
			return findCommodityMarketsOutput{}, fmt.Errorf("searchtools: the page of a search for one rare good does not name it")
		}
		good = p.RareGood.Commodity
	}
	out := findCommodityMarketsOutput{
		ReferenceSystem:  p.Reference.Name,
		Commodity:        good,
		Intent:           search.SideBuy,
		RareGoods:        true,
		Stations:         make([]marketRow, 0, len(p.Stations)), // never nil: nil encodes as null
		unmappedWarnings: warnings,
		ageLimitOut:      ageLimitOf(in.MaxAgeDays, p),
		pageInfo:         pageInfoOf(p, widenMarkets(in), in.marketSortArgs.order()),
	}
	// Not for a page past the end, nor for one whose fleet carriers were left
	// out: both have a total.
	if p.Total == 0 {
		out.Hint = addHint(out.Hint, homeStationNotListedHint)
	}
	for i, st := range p.Stations {
		if len(st.RareGoods) == 0 {
			return findCommodityMarketsOutput{}, fmt.Errorf("searchtools: row %d (%q) of a rare goods search has no rare good", i, st.Name)
		}
		out.Stations = append(out.Stations, rareGoodsRowOf(st, in, good != "", now))
	}
	return out, nil
}

// marketRowOf maps one row of a search for a named commodity on side. in are the
// call's arguments, read for the filters the station was matched on.
func marketRowOf(st search.Station, in findCommodityMarketsInput, side search.TradeSide, now time.Time) marketRow {
	price, quantity := st.Market.For(side)
	return marketRow{
		stationBase:     stationBaseOf(st),
		matchedOut:      in.matchedOn(st),
		visitsOut:       visitsOf(st),
		sortValueOut:    sortValueOf(st.SortValue),
		PriceCR:         &price,
		Quantity:        &quantity,
		RareGood:        st.Market.Rare,
		HomeStation:     st.Market.HomeStation,
		MarketUpdatedAt: timestamp(st.MarketUpdatedAt),
		MarketAgeHours:  ageHours(st.MarketUpdatedAt, now),
	}
}

// rareGoodsRowOf maps one row of a rare goods search: the station, the age
// of its market, and each rare good that meets the search with the price the
// player pays and the supply. With named, the search names the good, so every
// good of the row is that one, and the row is marked as one of a named
// commodity is.
func rareGoodsRowOf(st search.Station, in findCommodityMarketsInput, named bool, now time.Time) marketRow {
	goods := make([]homeRareGood, len(st.RareGoods))
	for i, o := range st.RareGoods {
		goods[i] = homeRareGood{Commodity: o.Commodity, PriceCR: o.BuyPrice, Supply: o.Supply}
	}
	return marketRow{
		stationBase:          stationBaseOf(st),
		matchedOut:           in.matchedOn(st),
		visitsOut:            visitsOf(st),
		sortValueOut:         sortValueOf(st.SortValue),
		RareGood:             named,
		HomeStation:          named,
		MarketUpdatedAt:      timestamp(st.MarketUpdatedAt),
		MarketAgeHours:       ageHours(st.MarketUpdatedAt, now),
		HomeRareGoods:        goods,
		HomeRareGoodsOmitted: st.RareGoodsOmitted,
	}
}

// namesRareGood says whether the call asks for the station of one rare good.
// A blank name is none, as Normalize reads it.
func (in findCommodityMarketsInput) namesRareGood() bool {
	return in.RareGoods && strings.TrimSpace(in.Commodity) != ""
}

// widenMarkets lists what to change to widen a find_commodity_markets search
// that found nothing. An absent value is the default; a rare goods search has
// no default of min_quantity, so any value narrows it. The source does not say
// which commodities are rare, so a search for one rare good that found nothing
// may have named another commodity.
func widenMarkets(in findCommodityMarketsInput) []string {
	var own []string
	if in.namesRareGood() {
		own = append(own, "leave commodity out, as it may be no rare good: a search for it without rare_goods, with intent buy, finds where it is sold")
	}
	if in.MaxAgeDays < search.MaxAgeDaysLimit {
		own = append(own, fmt.Sprintf("raise max_age_days, up to %d, though older prices may have changed", search.MaxAgeDaysLimit))
	}
	switch {
	case in.RareGoods && in.MinQuantity > 0:
		own = append(own, "lower min_quantity or leave it out")
	case !in.RareGoods && in.MinQuantity > in.Intent.DefaultMinQuantity():
		own = append(own, "lower min_quantity")
	}
	if in.MaxPriceCR != nil {
		own = append(own, "raise max_price_cr or leave it out")
	}
	if in.MinPriceCR != nil {
		own = append(own, "lower min_price_cr or leave it out")
	}
	own = append(own, in.stationFilterArgs.widen()...)
	return append(in.stationArgs.widen(own...), in.settlementArg.widen()...)
}
