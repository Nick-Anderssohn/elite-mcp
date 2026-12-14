package statetools

import (
	"context"
	"strconv"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// currentMarketName is the tool's name.
const currentMarketName = "current_market"

// currentMarketDescription is what the model reads to decide when and how to
// call the tool. What the tool does comes first, then what it reads; when the
// game writes the file and whose station it is of, judged by market id; what
// the two prices are; what one check in the game found of the mean price,
// meanPriceSentence; the game's levels and flags; what is known of
// IllegalElsewhere, illegalElsewhereSentence; the commodities left out and
// counted; the page, whose bound is commander's; and one example call. No
// text of the tool says that MeanPrice is the galactic average as a fact, or
// that Frontier documents it, or what IllegalElsewhere means as a fact, or
// that a commodity is legal or illegal at the station: no source says any of
// them.
var currentMarketDescription = "Reports the commodity market the player last opened in Elite Dangerous: " +
	"each commodity the station trades, with the price the player pays for one unit, the price the station pays for one, " +
	"the mean price the game gives beside them, the stock and the demand; the station and its star system; " +
	"when the game wrote it; and whether the player is at that station now. " +
	"It reads the game's own Market.json file and journal files on this PC and changes nothing; it calls no outside service. " +
	"The game writes Market.json each time the player opens a commodity market, so market_as_of says when the figures were taken, " +
	"and prices, stock and demand change after it. " +
	"The market shown is the last one opened, whatever station it is of: " +
	"player_at_this_station says whether the player is docked at, or on foot in, that station now, judged by the station's market id, " +
	"and the figures can be from an earlier visit even then. " +
	"Whether opening a black market writes the file is not known. " +
	"buy_price_cr is the price the player pays the station for one unit, and sell_price_cr the price the station pays the player for one unit, in credits; " +
	"a price is shown even where the station has no stock or no demand. " +
	meanPriceSentence +
	"stock_bracket and demand_bracket are the game's own levels, and producer, consumer and rare the game's own flags; " +
	"no documentation says what they mean, and they are passed on as written. " +
	illegalElsewhereSentence +
	"The file also lists commodities the station does not trade, with a stock and a demand of 0 and a price above 0: " +
	"they are left out and counted in not_traded, so a price alone does not mean that a station trades a commodity. " +
	"Whether a commodity the list leaves out is illegal at the station is not in the file. " +
	"commodities is one page of the commodities the station trades, in the file's order, limit at a time, " +
	"at most " + strconv.Itoa(commander.MaxMarketRows) + "; total counts them, and total, page and next_page page through them. " +
	envelopeSentences + "\n" +
	`Example: {"page": 1}`

// meanPriceSentence is what current_market says of the game's MeanPrice:
// neither Frontier's journal manual nor any other documentation explains it;
// in one check in the game, on 2026-12-13, at one market, it matched the
// galactic average the market screen shows on each of the six rows compared
// (docs/research/trade-and-smuggling.md, section 3.6); and no source ties a
// black market's price to that average. It says what one check found, not
// what the key means. It is read again when the game updates, and the check is
// made again in the game when an update changes the market screen.
const meanPriceSentence = "mean_price_cr is the game's MeanPrice, which neither Frontier's journal manual nor any other documentation explains: " +
	"in one check in the game, on 2026-12-13, at one market, it matched the galactic average the market screen shows on each of the six rows compared. " +
	"That average is a figure Frontier sets and has changed in its updates, " +
	"and no source the server knows of ties a black market's price to it. "

// illegalElsewhereSentence is what current_market says of the game's
// IllegalElsewhere: no documentation names it, its meaning is not known, it
// does not say whether a commodity is legal at the station, and no file of
// the game says what a station prohibits. It is read again when the game
// updates.
const illegalElsewhereSentence = "illegal_elsewhere is the game's IllegalElsewhere, a key that neither Frontier's journal manual " +
	"nor the community's journal schemas name, first seen in the files of the game's update 4.5.0.0: " +
	"what it means is not known; by its name it would say that the commodity is illegal somewhere other than this station, " +
	"and it does not say whether the commodity is legal here. " +
	"No file of the game on this PC says which commodities a station prohibits. "

// currentMarketInput is the tool's arguments.
type currentMarketInput struct {
	Limit int `json:"limit,omitempty" jsonschema:"Most commodities on one page."`
	Page  int `json:"page,omitempty" jsonschema:"Which page of commodities, from 0. Keep limit the same from page to page: a page starts at page times limit, so a later page asked with another limit skips or repeats rows."`
}

// currentMarketOutput is the tool's answer. When the market is not known,
// market is listed in not_known, commodities is empty and nothing else of the
// market is given.
type currentMarketOutput struct {
	Station             string                  `json:"station,omitempty" jsonschema:"The station the market is of, by the name the game's Market.json gives it: its display text when the file gives one, and otherwise its name. Absent when the file gives neither, or the market is not known."`
	StationType         string                  `json:"station_type,omitempty" jsonschema:"The station's type, the game's own word, as Market.json writes it. Absent when the file gives none, or the market is not known."`
	System              string                  `json:"system,omitempty" jsonschema:"The star system of the station, as Market.json writes it. Absent when the file gives none, or the market is not known."`
	MarketAsOf          string                  `json:"market_as_of,omitempty" jsonschema:"When the game wrote Market.json, in UTC, RFC 3339: it writes the file each time the player opens a commodity market, so the figures are as of then. Absent when the market is not known."`
	PlayerAtThisStation *bool                   `json:"player_at_this_station,omitempty" jsonschema:"Whether the player is docked at, or on foot in, the station of this market now, judged by the station's market id and never by its name. Absent when it is not known."`
	Commodities         []marketCommodityOutput `json:"commodities" jsonschema:"One page of the commodities the station trades, each with a stock or a demand above 0, in the file's order. Empty when the station trades none, when the page is past the last, or when the market is not known."`
	Total               *int                    `json:"total,omitempty" jsonschema:"How many commodities the station trades, on every page. Absent when the market is not known."`
	NotTraded           *int                    `json:"not_traded,omitempty" jsonschema:"How many commodities the file lists that the station does not trade, with neither a stock nor a demand above 0, left out of every page. Given whenever the market is known, 0 included."`
	Page                int                     `json:"page" jsonschema:"This page, from 0."`
	NextPage            *int                    `json:"next_page,omitempty" jsonschema:"The page to ask for next. Absent when there are no more commodities."`
	envelope
}

// marketCommodityOutput is one commodity the station trades. Each figure and
// flag is given exactly when the file gives it, a 0 and a false among them.
type marketCommodityOutput struct {
	Name             string `json:"name" jsonschema:"The display name the game wrote beside the commodity's code, in the game's language; the code when it wrote none."`
	Code             string `json:"code" jsonschema:"The game's code of the commodity, in lower case."`
	Category         string `json:"category,omitempty" jsonschema:"The commodity's category: the display text the game wrote, or the category's code, in lower case, when it wrote none. Absent when the file gives neither."`
	BuyPriceCr       *int64 `json:"buy_price_cr,omitempty" jsonschema:"The price the player pays the station for one unit, in credits, as the game wrote it. Absent when the file gives none."`
	SellPriceCr      *int64 `json:"sell_price_cr,omitempty" jsonschema:"The price the station pays the player for one unit, in credits, as the game wrote it. Absent when the file gives none."`
	MeanPriceCr      *int64 `json:"mean_price_cr,omitempty" jsonschema:"The game's MeanPrice for one unit, in credits, as written. No documentation explains it; in one check in the game, on 2026-12-13, it matched the galactic average the market screen shows on six rows of one market. Absent when the file gives none."`
	Stock            *int64 `json:"stock,omitempty" jsonschema:"The station's stock, in units, as the game wrote it. Absent when the file gives none."`
	Demand           *int64 `json:"demand,omitempty" jsonschema:"The station's demand, in units, as the game wrote it. A commodity the station has in stock has been seen with a demand of 1. Absent when the file gives none."`
	StockBracket     *int64 `json:"stock_bracket,omitempty" jsonschema:"The game's own level of the stock, as written; no documentation says what it means. Absent when the file gives none."`
	DemandBracket    *int64 `json:"demand_bracket,omitempty" jsonschema:"The game's own level of the demand, as written; no documentation says what it means. Absent when the file gives none."`
	Producer         *bool  `json:"producer,omitempty" jsonschema:"The game's own Producer flag, as written; no documentation says what it means. Absent when the file gives none."`
	Consumer         *bool  `json:"consumer,omitempty" jsonschema:"The game's own Consumer flag, as written; no documentation says what it means. Absent when the file gives none."`
	Rare             *bool  `json:"rare,omitempty" jsonschema:"The game's own Rare flag, as written; no documentation says what it means. Absent when the file gives none."`
	IllegalElsewhere *bool  `json:"illegal_elsewhere,omitempty" jsonschema:"The game's IllegalElsewhere, as written: a key no documentation names, whose meaning is not known. By its name it would say that the commodity is illegal somewhere other than this station; it does not say whether the commodity is legal here. Absent when the file gives none."`
}

// The parts of current_market that can be not known: the market, for the
// reason the market is, and whether the player is at its station, for the
// place's reason or MarketIDNotGiven, whose words are part.missing's.
var (
	marketPart = part{
		name:       "market",
		how:        "The game writes Market.json each time the player opens a station's commodity market.",
		notWritten: "The game has not written its Market.json, or the file could not be used, and a warning then says why.",
	}
	playerAtThisStationPart = part{
		name:     "player_at_this_station",
		how:      "The game writes where the player is at each login, jump and docking.",
		arriving: "The game writes it about a minute into a login; ask again then.",
	}
)

// currentMarketDef returns the tool's Def. The page's limits and default come
// from commander. The tool reads files on this PC only, so it is not
// open-world.
func currentMarketDef() toolkit.Def {
	minLimit, maxLimit, minPage := 1.0, float64(commander.MaxMarketRows), 0.0
	return toolkit.Def{
		Name:        currentMarketName,
		Description: currentMarketDescription,
		OpenWorld:   false,
		Props: map[string]toolkit.Prop{
			"limit": {Min: &minLimit, Max: &maxLimit, Default: commander.DefaultMarketRows},
			"page":  {Min: &minPage, Default: 0},
		},
	}
}

func addCurrentMarket(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, currentMarketDef(), func(ctx context.Context, in currentMarketInput) (currentMarketOutput, error) {
		v, err := ask(ctx, e, t.Market, func(v commander.MarketView) commander.Meta { return v.Meta })
		if err != nil {
			return currentMarketOutput{}, err
		}
		return marketOut(v, in), nil
	})
}

// marketOut maps a view to the answer, field by field, with the page the
// arguments ask for. Only the fields named here reach the model. Which
// commodities are traded, their order, every figure, the total's rows and
// the count left out are commander's: this pages and maps.
func marketOut(v commander.MarketView, in currentMarketInput) currentMarketOutput {
	out := currentMarketOutput{Commodities: []marketCommodityOutput{}, Page: in.Page}
	m := v.Market
	if m.Known != commander.KnownYes {
		out.envelope = newEnvelope(v.Meta, []notKnown{marketPart.missing(m.Known)})
		return out
	}
	out.Station, out.StationType, out.System = textGiven(m.Station), textGiven(m.StationType), textGiven(m.System)
	out.MarketAsOf = timestamp(m.AsOf)
	var missing []notKnown
	if m.PlayerAtStationKnown == commander.KnownYes {
		out.PlayerAtThisStation = ptr(m.PlayerAtStation)
	} else {
		missing = append(missing, playerAtThisStationPart.missing(m.PlayerAtStationKnown))
	}
	out.Total, out.NotTraded = ptr(len(m.Rows)), ptr(m.NotTraded)
	limit := in.Limit
	if limit <= 0 {
		limit = commander.DefaultMarketRows
	}
	shown, next := pageOf(m.Rows, limit, in.Page)
	out.NextPage = next
	for _, r := range shown {
		out.Commodities = append(out.Commodities, marketCommodityOut(r))
	}
	out.envelope = newEnvelope(v.Meta, missing)
	return out
}

// marketCommodityOut maps one commodity: its name or else its code, its
// category's text or else its code, and every figure and flag as given.
func marketCommodityOut(r commander.MarketRow) marketCommodityOutput {
	return marketCommodityOutput{
		Name: displayOr(r.DisplayName, r.Code), Code: r.Code,
		Category:   displayOr(r.CategoryText, textGiven(r.Category)),
		BuyPriceCr: optPtr(r.BuyPrice), SellPriceCr: optPtr(r.SellPrice), MeanPriceCr: optPtr(r.MeanPrice),
		Stock: optPtr(r.Stock), Demand: optPtr(r.Demand),
		StockBracket: optPtr(r.StockBracket), DemandBracket: optPtr(r.DemandBracket),
		Producer: optPtr(r.Producer), Consumer: optPtr(r.Consumer), Rare: optPtr(r.Rare), IllegalElsewhere: optPtr(r.IllegalElsewhere),
	}
}
