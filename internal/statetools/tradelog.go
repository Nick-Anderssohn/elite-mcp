package statetools

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// tradeLogName is the tool's name.
const tradeLogName = "trade_log"

// tradeLogDescription is what the model reads to decide when and how to call
// the tool. What the tool does comes first, then what it reads and from
// when; whose figures they are and the profit rule; what notBoughtSentence
// and tradeMarksSentences say; what the station, the system and their words
// are, with governmentWordsSentence; the filters; the two sections, with
// their order and their bounds; the paging; what is not shown; and one
// example call. The look-back and the bounds are commander's.
var tradeLogDescription = "Lists the player's commodity market purchases and sales in Elite Dangerous, newest first, " +
	"with their totals, the profit on each commodity, and the latest prices their smuggled goods fetched. " +
	"It reads the game's journal files on this PC, every one inside its look-back of " + strconv.Itoa(lookBackDays) + " days, and changes nothing; it calls no outside service. " +
	"counts_from says from when the trades are counted. " +
	"Every figure of a trade but profit_cr is the game's own. " +
	"profit_cr is total_cr less avg_price_paid_cr times count, at the game's own average price paid; " +
	"it is not the revenue less the cost, so goods bought and not sold among the trades kept are in cost_cr and take nothing from the profit. " +
	notBoughtSentence +
	tradeMarksSentences +
	"station is the station the journal held the player at when the trade's line was written, when its market is the trade's; " +
	"otherwise station and station_government are left out. " +
	"system is the system the journal last placed the player in, and system_security the security that place line gave. " +
	governmentWordsSentence +
	"since keeps the trades at or after a time; commodity keeps those of one commodity, matched against its code and its name ignoring case, spaces and punctuation; " +
	"only keeps the sales with one mark: smuggled, any of the three, black_market, stolen or illegal, a filter by a mark leaving out every purchase. " +
	"Every figure of the answer, totals, commodity_totals and latest_smuggling_prices included, is of the trades the filters keep: " +
	"a commodity no trade has gives an empty answer, and a call without commodity shows every commodity traded. " +
	"commodity_totals has one row per commodity, the commodity of the newest trade kept first, at most " + strconv.Itoa(commander.MaxTradeCommodities) + " commodities; " +
	"commodities_left_out counts the commodities past them. " +
	"latest_smuggling_prices has, for each commodity and market, the newest sale kept that carries any of the three marks, the newest first, " +
	"at most " + strconv.Itoa(commander.MaxSmugglingPrices) + " rows, with how many such sales there are; smuggling_prices_left_out counts the rows past them. " +
	"A smuggling price is the price the player was paid, as the journal recorded it, not what such a market pays now. " +
	"trades is one page of the trades kept, limit at a time; total counts them, and page and next_page page through them. " +
	"Market ids, what a market buys or sells now, and goods never sold are not shown. " +
	envelopeSentences + "\n" +
	`Example: {"only": "smuggled"}`

// notBoughtSentence is what trade_log says of a sale of goods the player did
// not buy: the owner's rule, which commander's MarketTrade.NotBought holds.
// It is read again when the game updates.
const notBoughtSentence = "A sale whose avg_price_paid_cr is 0 or less is of goods the player did not buy, such as goods stolen or collected: " +
	"it has no profit_cr, is marked not_bought, and is counted apart, in sold_not_bought_t and revenue_not_bought_cr, never as profit. "

// tradeMarksSentences is what trade_log says of the three marks of a sale:
// the game writes each only when it is true, by Frontier's journal manual,
// and by Frontier's notes on update 4.5.0.0 stolen goods are now sold at a
// criminal faction's open market, as a journal of that update showed. It is
// read again against Frontier's notes and a journal of the new build when
// the game updates.
const tradeMarksSentences = "The game writes a sale's black market, stolen and illegal marks only when they are true, " +
	"Frontier's journal manual saying they are not always present, so a sale without one is taken as not so marked. " +
	"By Frontier's notes on update 4.5.0.0, criminal factions now take stolen goods on their open commodity market: " +
	"the sales of stolen goods seen in a journal of that update, on 2026-12-12, were marked stolen and not black market. "

// governmentWordsSentence is what trade_log says of the words of a station's
// government and a system's security: they are the game's own, and update
// 4.5.0.0 renamed two of them. It is read again when the game updates.
const governmentWordsSentence = "station_government and system_security are the game's own words, passed on as it displayed them: " +
	"since update 4.5.0.0 it displays the government whose symbol is $government_Anarchy; as Criminal, where it wrote Anarchy before, " +
	"and the security it displayed as Anarchy as Un-policed, so one government or security can show either word by the build that wrote the line. "

// sinceRefused is the refusal of a since that is neither a time nor a date.
// It names no journal value, nor the text typed.
const sinceRefused = "since is neither a time nor a date. Give a time in RFC 3339, such as 2026-12-01T18:00:00Z, " +
	"or a date, such as 2026-12-01, which is read as its start in UTC; or leave since out for every trade inside the look-back."

// tradeLogInput is the tool's arguments.
type tradeLogInput struct {
	Since     string `json:"since,omitempty" jsonschema:"Only the trades at or after this time: a time in RFC 3339, such as 2026-12-01T18:00:00Z, or a date, such as 2026-12-01, read as its start in UTC. Every trade inside the look-back when absent."`
	Commodity string `json:"commodity,omitempty" jsonschema:"Only the trades of this commodity, matched against its code and its name, ignoring case, spaces and punctuation, such as gold or Battle Weapons. Every commodity when absent."`
	Only      string `json:"only,omitempty" jsonschema:"Only the sales with this mark: smuggled, any of the three; black_market, a sale at a black market; stolen, a sale of stolen goods; illegal, a sale of goods illegal at the market. A purchase carries no mark, so this keeps no purchase. Every trade when absent."`
	Limit     int    `json:"limit,omitempty" jsonschema:"Most trades on one page."`
	Page      int    `json:"page,omitempty" jsonschema:"Which page of trades, from 0. Keep limit the same from page to page: a page starts at page times limit, so a later page asked with another limit skips or repeats rows."`
}

// tradeLogOutput is the tool's answer. When the trades are not known, trades
// is listed in not_known, the three lists are empty and nothing else of the
// tool's own is given.
type tradeLogOutput struct {
	CountsFrom             string                 `json:"counts_from,omitempty" jsonschema:"The time the trades count from, in UTC, RFC 3339: the start of the oldest journal file read. Absent when that file's first line gave no time."`
	CountsFromReason       string                 `json:"counts_from_reason,omitempty" jsonschema:"Which file that is: oldest_journal, the oldest journal file on this PC, or look_back_limit, the oldest inside the look-back, older files not being read."`
	Trades                 []tradeOutput          `json:"trades" jsonschema:"One page of the trades the filters keep, newest first. Empty when none is kept, or when the trades are not known."`
	Total                  *int                   `json:"total,omitempty" jsonschema:"How many trades the filters keep, on every page. Absent when the trades are not known."`
	Page                   *int                   `json:"page,omitempty" jsonschema:"This page, from 0. Absent when the trades are not known."`
	NextPage               *int                   `json:"next_page,omitempty" jsonschema:"The page to ask for next. Absent when there are no more trades."`
	Totals                 *tradeTotalsOutput     `json:"totals,omitempty" jsonschema:"The figures of every trade the filters keep, on every page, not of this page alone. Absent when the trades are not known."`
	CommodityTotals        []commodityTotalOutput `json:"commodity_totals" jsonschema:"The figures of each commodity of the trades the filters keep, one row per commodity: the commodity of the newest trade kept first, then by code. Empty when none is kept, or when the trades are not known."`
	CommoditiesLeftOut     *int                   `json:"commodities_left_out,omitempty" jsonschema:"How many commodities are not listed in commodity_totals, past the most one answer lists. Present only then."`
	LatestSmugglingPrices  []smugglingPriceOutput `json:"latest_smuggling_prices" jsonschema:"Made of the sales the filters keep that the game marked as at a black market, of stolen goods or of illegal goods, any of the three: for each commodity and market, the newest such sale, the newest first, then by code. Empty when there is none, or when the trades are not known."`
	SmugglingPricesLeftOut *int                   `json:"smuggling_prices_left_out,omitempty" jsonschema:"How many rows are not listed in latest_smuggling_prices, past the most one answer lists. Present only then."`
	envelope
}

// tradeOutput is one trade: a purchase or a sale at a commodity market.
type tradeOutput struct {
	TradedAt          string `json:"traded_at" jsonschema:"The time of the trade's line, in UTC, RFC 3339."`
	Kind              string `json:"kind" jsonschema:"buy, a purchase, or sell, a sale."`
	Commodity         string `json:"commodity" jsonschema:"The commodity's name: the display name the game last wrote beside its code on a trade line, in the game's language, or the code when it wrote none."`
	CommodityCode     string `json:"commodity_code" jsonschema:"The game's code of the commodity, in lower case."`
	Count             int64  `json:"count" jsonschema:"How many units were traded, which are tons."`
	PriceCr           int64  `json:"price_cr" jsonschema:"The price of one unit, in credits, as the game wrote it."`
	TotalCr           int64  `json:"total_cr" jsonschema:"What the whole trade cost or paid, in credits, as the game wrote it."`
	AvgPricePaidCr    *int64 `json:"avg_price_paid_cr,omitempty" jsonschema:"Of a sale, the average price the player paid for one unit of these goods, in credits, as the game wrote it: 0 for goods the player did not buy. Absent on a purchase."`
	ProfitCr          *int64 `json:"profit_cr,omitempty" jsonschema:"Of a sale of goods bought, total_cr less avg_price_paid_cr times count, in credits: the profit at the game's own average price paid. Absent on a purchase and on a sale marked not_bought."`
	NotBought         bool   `json:"not_bought,omitempty" jsonschema:"True on a sale whose avg_price_paid_cr is 0 or less: goods the player did not buy, such as goods stolen or collected, which have no profit_cr and are counted apart, never as profit. Absent otherwise."`
	BlackMarket       bool   `json:"black_market,omitempty" jsonschema:"True when the game marked the sale as made at a black market. Absent otherwise: the game writes the mark only when it is true."`
	Stolen            bool   `json:"stolen,omitempty" jsonschema:"True when the game marked the sale as of stolen goods. Absent otherwise: the game writes the mark only when it is true."`
	Illegal           bool   `json:"illegal,omitempty" jsonschema:"True when the game marked the sale as of goods illegal at the market. Absent otherwise: the game writes the mark only when it is true."`
	Station           string `json:"station,omitempty" jsonschema:"The station the journal held the player at when the trade's line was written, by the name a journal line gave it. Absent when the trade's market was not that station's, or no station was held."`
	System            string `json:"system,omitempty" jsonschema:"The system the journal last placed the player in before the trade's line, which names none. Absent when no line had placed the player."`
	StationGovernment string `json:"station_government,omitempty" jsonschema:"The station's government, the game's own word: the one the last line that named that station's market with a government gave before the trade, a docking, a login docked there or a carrier jump docked on it. Absent with station, and when no such line gave one."`
	SystemSecurity    string `json:"system_security,omitempty" jsonschema:"The system's security, the game's own word, as the line that last placed the player gave it. Absent when that line gave none."`
}

// tradeFiguresOutput are the figures a set of trades has, in the totals and
// in each row of commodity_totals.
type tradeFiguresOutput struct {
	Buys               int   `json:"buys" jsonschema:"How many purchases."`
	Sales              int   `json:"sales" jsonschema:"How many sales, of goods bought and not bought."`
	BoughtT            int64 `json:"bought_t" jsonschema:"The tons bought."`
	CostCr             int64 `json:"cost_cr" jsonschema:"What the purchases cost, in credits, whether their goods were sold since or not."`
	SoldT              int64 `json:"sold_t" jsonschema:"The tons of the sales of goods bought."`
	RevenueCr          int64 `json:"revenue_cr" jsonschema:"What the sales of goods bought paid, in credits."`
	ProfitCr           int64 `json:"profit_cr" jsonschema:"The profit of the sales of goods bought added up, each its total_cr less its avg_price_paid_cr times its count, in credits: not revenue_cr less cost_cr."`
	SoldNotBoughtT     int64 `json:"sold_not_bought_t" jsonschema:"The tons of the sales marked not_bought, counted apart."`
	RevenueNotBoughtCr int64 `json:"revenue_not_bought_cr" jsonschema:"What the sales marked not_bought paid, in credits, counted apart and never as profit."`
}

// tradeTotalsOutput is the figures of every trade the filters keep.
type tradeTotalsOutput struct {
	Trades int `json:"trades" jsonschema:"How many trades the filters keep: buys plus sales."`
	tradeFiguresOutput
}

// commodityTotalOutput is the figures of the trades of one commodity.
type commodityTotalOutput struct {
	Commodity     string `json:"commodity" jsonschema:"The commodity's name: the display name the game last wrote beside its code on a trade line, in the game's language, or the code when it wrote none."`
	CommodityCode string `json:"commodity_code" jsonschema:"The game's code of the commodity, in lower case."`
	LastTradedAt  string `json:"last_traded_at" jsonschema:"The time of the commodity's newest trade kept, in UTC, RFC 3339."`
	tradeFiguresOutput
}

// smugglingPriceOutput is the newest sale with a mark of one commodity at one
// market.
type smugglingPriceOutput struct {
	Commodity         string `json:"commodity" jsonschema:"The commodity's name: the display name the game last wrote beside its code on a trade line, in the game's language, or the code when it wrote none."`
	CommodityCode     string `json:"commodity_code" jsonschema:"The game's code of the commodity, in lower case."`
	Station           string `json:"station,omitempty" jsonschema:"The station of that sale, as on its trade. Absent when the sale's market was not the station the journal held the player at, or no station was held."`
	System            string `json:"system,omitempty" jsonschema:"The system of that sale, as on its trade. Absent when no line had placed the player."`
	StationGovernment string `json:"station_government,omitempty" jsonschema:"The government of that sale's station, the game's own word, as on its trade. Absent with station, and when no line gave one."`
	SystemSecurity    string `json:"system_security,omitempty" jsonschema:"The security of that sale's system, the game's own word, as on its trade. Absent when the place line gave none."`
	PriceCr           int64  `json:"price_cr" jsonschema:"What the newest such sale paid for one unit, in credits, as the journal recorded it: not what the market pays now."`
	SoldAt            string `json:"sold_at" jsonschema:"The time of that sale's line, in UTC, RFC 3339."`
	BlackMarket       bool   `json:"black_market,omitempty" jsonschema:"True when the game marked that sale as made at a black market. Absent otherwise."`
	Stolen            bool   `json:"stolen,omitempty" jsonschema:"True when the game marked that sale as of stolen goods. Absent otherwise."`
	Illegal           bool   `json:"illegal,omitempty" jsonschema:"True when the game marked that sale as of goods illegal at the market. Absent otherwise."`
	Sales             int    `json:"sales" jsonschema:"How many sales the filters keep of this commodity at this market that carry any of the three marks."`
}

// tradesPart is the trades when they are not known.
var tradesPart = part{
	name:     "trades",
	how:      "The game writes a line for each purchase and sale at a commodity market, from a commander's login on.",
	arriving: "The game writes a commander's lines as the login loads; ask again in a moment.",
}

// tradeLogDef returns the tool's Def. The words only takes and the page's
// limits and default come from commander. The tool reads files on this PC
// only, so it is not open-world.
func tradeLogDef() toolkit.Def {
	minLimit, maxLimit, minPage := 1.0, float64(commander.MaxTradeRows), 0.0
	var marks []string
	for _, m := range commander.AllTradeMarks() {
		marks = append(marks, string(m))
	}
	return toolkit.Def{
		Name:        tradeLogName,
		Description: tradeLogDescription,
		OpenWorld:   false,
		Props: map[string]toolkit.Prop{
			"only":  {Enum: marks},
			"limit": {Min: &minLimit, Max: &maxLimit, Default: commander.DefaultTradeRows},
			"page":  {Min: &minPage, Default: 0},
		},
	}
}

func addTradeLog(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, tradeLogDef(), func(ctx context.Context, in tradeLogInput) (tradeLogOutput, error) {
		since, err := readSince(in.Since)
		if err != nil {
			return tradeLogOutput{}, err
		}
		v, err := ask(ctx, e, t.Trades, func(v commander.TradesView) commander.Meta { return v.Meta })
		if err != nil {
			return tradeLogOutput{}, err
		}
		f := commander.TradeFilter{Since: since, Commodity: strings.TrimSpace(in.Commodity), Only: commander.TradeMark(in.Only)}
		return tradeLogOut(v, f, in.Limit, in.Page), nil
	})
}

// readSince reads the since argument: a time in RFC 3339, or a date read as
// its start in UTC. A text that is empty or only spaces is none, the zero
// time; any other text is refused.
func readSince(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	if t, err := time.ParseInLocation(time.DateOnly, s, time.UTC); err == nil {
		return t, nil
	}
	return time.Time{}, toolkit.UserError(sinceRefused)
}

// tradeLogOut maps a view to the answer, field by field, through
// commander's summary of the trades the filter keeps, with the page the
// arguments ask for. Only the fields named here reach the model. Every
// figure, sum and order is commander's: this adds, subtracts and multiplies
// nothing.
func tradeLogOut(v commander.TradesView, f commander.TradeFilter, limit, page int) tradeLogOutput {
	out := tradeLogOutput{Trades: []tradeOutput{}, CommodityTotals: []commodityTotalOutput{}, LatestSmugglingPrices: []smugglingPriceOutput{}}
	m := v.MarketTrades
	if m.Known != commander.KnownYes {
		out.envelope = newEnvelope(v.Meta, []notKnown{tradesPart.missing(m.Known)})
		return out
	}
	if !m.CountsFrom.IsZero() {
		out.CountsFrom = timestamp(m.CountsFrom)
	}
	out.CountsFromReason = string(m.CountsFromReason)

	s := commander.SummariseTrades(m, f)
	out.Total, out.Page = ptr(len(s.Trades)), ptr(page)
	if limit <= 0 {
		limit = commander.DefaultTradeRows
	}
	shown, next := pageOf(s.Trades, limit, page)
	out.NextPage = next
	for _, t := range shown {
		out.Trades = append(out.Trades, marketTradeOut(t))
	}
	out.Totals = &tradeTotalsOutput{Trades: s.Totals.Trades, tradeFiguresOutput: tradeFigures(s.Totals)}
	for _, c := range s.Commodities {
		out.CommodityTotals = append(out.CommodityTotals, commodityTotalOutput{
			Commodity: c.Name, CommodityCode: c.Code, LastTradedAt: timestamp(c.LastTradedAt),
			tradeFiguresOutput: tradeFigures(c.TradeTotals),
		})
	}
	out.CommoditiesLeftOut = aboveZero(s.CommoditiesLeftOut)
	for _, p := range s.SmugglingPrices {
		out.LatestSmugglingPrices = append(out.LatestSmugglingPrices, smugglingPriceOut(p))
	}
	out.SmugglingPricesLeftOut = aboveZero(s.SmugglingPricesLeftOut)
	out.envelope = newEnvelope(v.Meta, nil)
	return out
}

// marketTradeOut maps one trade. The average price paid is a sale's alone; the
// profit and whether the goods were bought are commander's.
func marketTradeOut(t commander.MarketTrade) tradeOutput {
	row := tradeOutput{
		TradedAt: timestamp(t.At), Kind: string(t.Kind), Commodity: t.Name, CommodityCode: t.Code,
		Count: t.Count, PriceCr: t.Price, TotalCr: t.Total,
		ProfitCr: optPtr(t.Profit()), NotBought: t.NotBought(),
		BlackMarket: t.BlackMarket, Stolen: t.Stolen, Illegal: t.Illegal,
		Station: textGiven(t.Station), System: textGiven(t.System),
		StationGovernment: textGiven(t.StationGovernment), SystemSecurity: textGiven(t.SystemSecurity),
	}
	if t.Kind == commander.TradeSell {
		row.AvgPricePaidCr = ptr(t.AvgPricePaid)
	}
	return row
}

// tradeFigures maps the figures of a set of trades, as commander gives them.
func tradeFigures(s commander.TradeTotals) tradeFiguresOutput {
	return tradeFiguresOutput{
		Buys: s.Buys, Sales: s.Sales, BoughtT: s.BoughtT, CostCr: s.Cost, SoldT: s.SoldT, RevenueCr: s.Revenue,
		ProfitCr: s.Profit, SoldNotBoughtT: s.SoldNotBoughtT, RevenueNotBoughtCr: s.RevenueNotBought,
	}
}

// smugglingPriceOut maps one row of the latest smuggling prices.
func smugglingPriceOut(p commander.SmugglingPrice) smugglingPriceOutput {
	return smugglingPriceOutput{
		Commodity: p.Name, CommodityCode: p.Code,
		Station: textGiven(p.Station), System: textGiven(p.System),
		StationGovernment: textGiven(p.StationGovernment), SystemSecurity: textGiven(p.SystemSecurity),
		PriceCr: p.Price, SoldAt: timestamp(p.SoldAt),
		BlackMarket: p.BlackMarket, Stolen: p.Stolen, Illegal: p.Illegal, Sales: p.Sales,
	}
}
