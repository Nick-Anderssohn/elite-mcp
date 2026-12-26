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

// stationMarketName is the tool's name.
const stationMarketName = "station_market"

// stationMarketDescription is what the model reads to decide when and how to
// call the tool. What the tool gives comes first; it ends with two example
// calls, the second from the system the player is in. The demand from which a
// commodity is wanted is search.DefaultMinDemand; "above 0" is
// search.DefaultMinSupply, which a test holds to 1. It never says that a
// station prohibits nothing because Spansh lists no prohibited goods for it:
// Spansh's list is partial.
var stationMarketDescription = "Gives the commodity market of one Elite Dangerous station, found by its name: " +
	"the commodities it sells and buys, each with its category, prices, supply and demand, " +
	"and the goods " + sourceName + " lists the station as prohibiting. " +
	"station_name is matched as find_stations matches it. " +
	"Fleet carriers and Odyssey on-foot settlements are left out unless include_fleet_carriers or include_settlements is true. " +
	"For a fleet carrier, station says who may dock in carrier_docking_access; unknown there does not mean open. " +
	"When more than one station of the kinds searched carries the name, the answer is the one nearest reference_system, " +
	"and other_stations_named counts the others: find_stations with station_name lists them, " +
	"and to read the market of another, name a system near it in reference_system. " +
	"A commodity is for_sale when its supply is above 0: the station sells it, and buy_price_cr is what the player pays per unit. " +
	fmt.Sprintf("It is wanted when its demand is %d or more: the station buys it, and sell_price_cr is what the player is paid per unit. ", search.DefaultMinDemand) +
	sourceName + " lists a commodity the station sells with a demand of 1, which is no demand. " +
	sourceName + " can list commodities at a station that are neither for sale nor wanted: they are left out, and not_traded counts them. " +
	"total is how many commodities are for sale or wanted; they come ordered by category and then by name, in pages of at most limit, " +
	"and next_page, when present, is the page to ask for next. " +
	"rare_good and home_station are " + sourceName + "'s marks of a rare good and of the station it comes from. " +
	"prohibited_commodities are the goods " + sourceName + " lists the station as prohibiting, as " + sourceName + " names them. " +
	sourceName + " has such a list for only some stations: when it has none for this one, prohibited_note says so, " +
	"and that does not mean that the station prohibits nothing. " +
	sourceName + " holds no galactic average price, so none is shown. " +
	"The data comes from " + sourceName + " and is reported by players, so it can be hours or days old: " +
	"market_updated_at and market_age_hours say when the market was last reported, and an answer should say how old its data is. " +
	ageUnknownSentence +
	"When " + sourceName + " holds no market for the station, the answer lists no commodity and hint says so. " +
	strings.TrimSuffix(referenceSystemSentence, " ") + "\n" +
	`Example: {"station_name": "Daedalus", "reference_system": "Sol"}` + "\n" +
	`Example: {"station_name": "Abraham Lincoln"}`

// stationMarketInput is the tool's arguments. It takes none of stationArgs'
// filters, which a station found by its name has no use for: it shares the
// settlements switch and the paging arguments, and states the others itself.
// StationName's text is find_stations', word for word but for the last
// sentence there, which this tool's description says of both kinds of station,
// and IncludeFleetCarriers' that of stationArgs; a test holds each to it, since a
// struct tag cannot take a constant.
type stationMarketInput struct {
	StationName          string `json:"station_name" jsonschema:"The station's name, for example Jameson Memorial. Matched against Spansh's station names ignoring case; when stations carry the name in more than one spelling, every spelling is searched. An unknown name gets the closest names back."`
	ReferenceSystem      string `json:"reference_system,omitempty" jsonschema:"The star system to measure distance from, by its exact name, for example Sol; when more than one station carries the name, the one nearest this system is shown. Left out, the search starts from the system the player is in, where the game's journal last placed them, and that system's name is sent to Spansh."`
	IncludeFleetCarriers bool   `json:"include_fleet_carriers,omitempty" jsonschema:"Include fleet carriers, which are owned by players and move."`
	settlementArg
	pageArgs
}

// stationMarketOutput is the tool's answer: one station's market, a page of
// it.
type stationMarketOutput struct {
	ReferenceSystem string `json:"reference_system" jsonschema:"The canonical name of the system the search measured distance from."`
	playerLocation
	Station            stationBase `json:"station" jsonschema:"The station whose market this is: of the stations that carry station_name, the one nearest reference_system."`
	OtherStationsNamed int         `json:"other_stations_named" jsonschema:"How many other stations of the kinds searched carry the name, 0 when none does. find_stations with station_name lists them."`
	MarketUpdatedAt    string      `json:"market_updated_at,omitempty" jsonschema:"When the station's market data was last reported, in UTC (RFC 3339). Absent when Spansh gives no time for it."`
	// MarketAgeHours is a pointer so that an age of 0 is shown, and is
	// absent with MarketUpdatedAt and when that time lies more than
	// futureSkew after now.
	MarketAgeHours               *int64            `json:"market_age_hours,omitempty" jsonschema:"Whole hours since market_updated_at. Absent with it, and when it lies more than five minutes in the future: the age is then unknown."`
	Commodities                  []marketCommodity `json:"commodities" jsonschema:"The commodities that are for sale or wanted at the station, ordered by category and then by name: those of this page. Empty when there are none, or the page is past the end."`
	Total                        int               `json:"total" jsonschema:"How many commodities are for sale or wanted at the station, over every page."`
	NotTraded                    int               `json:"not_traded" jsonschema:"How many more commodities Spansh lists at the station with no supply and a demand below 2: they are neither for sale nor wanted, and are left out."`
	ProhibitedCommodities        []string          `json:"prohibited_commodities,omitempty" jsonschema:"The goods Spansh lists the station as prohibiting, as Spansh names them, in Spansh's order: at most 25. Absent when Spansh lists none, which does not mean that the station prohibits nothing."`
	ProhibitedCommoditiesOmitted int               `json:"prohibited_commodities_omitted,omitempty" jsonschema:"How many more prohibited goods Spansh lists for the station than prohibited_commodities holds. Present only then."`
	ProhibitedNote               string            `json:"prohibited_note,omitempty" jsonschema:"Present exactly when prohibited_commodities is absent: that Spansh lists no prohibited goods for the station, which does not mean that it prohibits none."`
	Page                         int               `json:"page" jsonschema:"This page, from 0."`
	NextPage                     *int              `json:"next_page,omitempty" jsonschema:"The page to ask for next. Absent when there are no more commodities."`
	Hint                         string            `json:"hint,omitempty" jsonschema:"Advice on the answer: present only when commodities is empty."`
	DataSource                   string            `json:"data_source" jsonschema:"Where the data comes from."`
}

// marketCommodity is one commodity of the station's market that is for sale
// or wanted. Its two marks are the domain's (search.MarketOffer.ForSale and
// Wanted): the tool compares no figure itself. rare_good and home_station
// keep the texts of find_commodity_markets' row.
type marketCommodity struct {
	Commodity   string `json:"commodity" jsonschema:"Spansh's name for the commodity."`
	Category    string `json:"category,omitempty" jsonschema:"Spansh's name for the commodity's category. Absent when Spansh gives none."`
	ForSale     bool   `json:"for_sale" jsonschema:"True when the supply is above 0: the station sells the commodity."`
	BuyPriceCR  int    `json:"buy_price_cr" jsonschema:"Credits per unit the player pays, as Spansh last had it. It can be 0."`
	Supply      int    `json:"supply" jsonschema:"Units the station has to sell, as Spansh last had it."`
	Wanted      bool   `json:"wanted" jsonschema:"True when the demand is 2 or more: the station buys the commodity. Spansh lists a commodity the station sells with a demand of 1, which is no demand."`
	SellPriceCR int    `json:"sell_price_cr" jsonschema:"Credits per unit the player is paid, as Spansh last had it. It can be 0."`
	Demand      int    `json:"demand" jsonschema:"Units the station will buy, as Spansh last had it. A demand of 1 is no demand."`
	RareGood    bool   `json:"rare_good,omitempty" jsonschema:"True when Spansh marks the commodity as a rare good. Absent otherwise."`
	HomeStation bool   `json:"home_station,omitempty" jsonschema:"True when Spansh marks this station as the one the rare good comes from. Absent otherwise."`
}

// prohibitedNote is the answer's prohibited_note: present exactly when
// prohibited_commodities is absent. Spansh's list is partial, so it never
// says that the station prohibits nothing.
const prohibitedNote = sourceName + " lists no prohibited goods for this station. " +
	"That does not mean it prohibits none: " + sourceName + " has such a list for only some stations."

// stationMarketQueryFields maps each StationMarketQuery field the tool sets,
// by its Go name, to the property that sets it, for error wording.
var stationMarketQueryFields = with(pageArgFields, map[string]string{
	"ReferenceSystem": "reference_system",
	"StationName":     "station_name",
})

// stationMarketDef returns the tool's Def. The limits and defaults come from
// package search: limit's from the market's own page size, page's and the
// switches' from a zero query.
func stationMarketDef() toolkit.Def {
	maxEntries := float64(search.MaxMarketEntries)
	return toolkit.Def{
		Name:        stationMarketName,
		Description: stationMarketDescription,
		OpenWorld:   true,
		Props: with(pageArgProps(), settlementArgProps(), map[string]toolkit.Prop{
			"limit":                  {Min: &floorLimit, Max: &maxEntries, Default: search.DefaultMarketEntries},
			"include_fleet_carriers": {Default: search.StationMarketQuery{}.IncludeFleetCarriers},
		}),
	}
}

func addStationMarket(s *mcp.Server, svc Searcher, now func() time.Time, st starts) error {
	return toolkit.Add(s, stationMarketDef(), func(ctx context.Context, in stationMarketInput) (stationMarketOutput, error) {
		unread := in
		unread.ReferenceSystem = orStandIn(in.ReferenceSystem)
		ref, from, err := checkedStart(ctx, st, stationMarketQuery(unread), stationMarketQueryFields, in.ReferenceSystem, referenceArg)
		if err != nil {
			return stationMarketOutput{}, err
		}
		in.ReferenceSystem = ref
		m, err := svc.StationMarket(ctx, stationMarketQuery(in))
		if err != nil {
			return stationMarketOutput{}, from.toolError(err, stationMarketQueryFields)
		}
		at := now()
		out := stationMarketOutputOf(m, at)
		out.playerLocation = from.reference(at)
		return out, nil
	})
}

// stationMarketQuery maps the arguments to the domain query, field by field.
// The station's name goes on as typed: the service resolves it.
func stationMarketQuery(in stationMarketInput) search.StationMarketQuery {
	return search.StationMarketQuery{
		ReferenceSystem:      in.ReferenceSystem,
		StationName:          in.StationName,
		IncludeFleetCarriers: in.IncludeFleetCarriers,
		IncludeSettlements:   in.IncludeSettlements,
		Limit:                in.Limit,
		Page:                 in.Page,
	}
}

// stationMarketOutputOf maps a station's market to the answer. now is the
// time the market's age is measured from. Which entries are shown, their
// order and their page are the domain's; so are the two marks of each.
func stationMarketOutputOf(m search.StationMarket, now time.Time) stationMarketOutput {
	out := stationMarketOutput{
		ReferenceSystem:              m.Reference.Name,
		Station:                      stationBaseOf(m.Station),
		OtherStationsNamed:           m.OthersNamed,
		Commodities:                  make([]marketCommodity, 0, len(m.Commodities)), // never nil: nil encodes as null
		Total:                        m.Total,
		NotTraded:                    m.NotTraded,
		ProhibitedCommodities:        m.Station.ProhibitedCommodities,
		ProhibitedCommoditiesOmitted: m.Station.ProhibitedCommoditiesOmitted,
		Page:                         m.Page,
		DataSource:                   dataSource,
	}
	if !m.Station.MarketUpdatedAt.IsZero() {
		out.MarketUpdatedAt, out.MarketAgeHours = timestamp(m.Station.MarketUpdatedAt), ageHours(m.Station.MarketUpdatedAt, now)
	}
	for _, e := range m.Commodities {
		out.Commodities = append(out.Commodities, marketCommodity{
			Commodity:   e.Commodity,
			Category:    e.Category,
			ForSale:     e.ForSale(),
			BuyPriceCR:  e.BuyPrice,
			Supply:      e.Supply,
			Wanted:      e.Wanted(),
			SellPriceCR: e.SellPrice,
			Demand:      e.Demand,
			RareGood:    e.Rare,
			HomeStation: e.HomeStation,
		})
	}
	if len(out.ProhibitedCommodities) == 0 {
		out.ProhibitedCommodities = nil
		out.ProhibitedNote = prohibitedNote
	}
	f := pageFacts{total: m.Total, page: m.Page, limit: m.Limit, rows: len(out.Commodities)}
	if f.hasMore() {
		next := m.Page + 1
		out.NextPage = &next
	}
	if len(out.Commodities) == 0 {
		out.Hint = noCommodityHint(m)
	}
	return out
}

// noCommodityHint is the hint of an answer that lists no commodity: a page
// past the end, a market with nothing for sale or wanted, or no market.
// These are the tool's own: pageFacts' empty hint says no station matched,
// which is untrue of a market.
func noCommodityHint(m search.StationMarket) string {
	switch {
	case m.Total > 0:
		last := (m.Total - 1) / max(m.Limit, 1)
		return fmt.Sprintf("Page %d is past the end: %d commodities are for sale or wanted at this station, on pages 0 to %d. Ask for an earlier page.",
			m.Page, m.Total, last)
	case m.NotTraded > 0:
		return fmt.Sprintf("%s lists %d commodities at this station, and none of them is for sale or wanted as %s last had them, so none is shown.",
			sourceName, m.NotTraded, sourceName)
	default:
		return sourceName + " holds no market for this station, so no commodity is shown."
	}
}

// noStationOfTheNameText is the text of a station name the source's lookup
// offered but whose station search found no station of the kinds searched:
// which kinds were left out, and the switch that adds each, or, when every
// kind was searched, to check the name; and that no market was read.
func noStationOfTheNameText(e *search.NoStationOfTheNameError) string {
	msg := fmt.Sprintf("%s's station name lookup offers %q, but its station search found no station of that name among the kinds searched.", sourceName, e.Name)
	switch {
	case !e.IncludeFleetCarriers && !e.IncludeSettlements:
		msg += " Fleet carriers are searched only with include_fleet_carriers true, and Odyssey settlements only with include_settlements true: " +
			"if the user means one, call again with that switch."
	case !e.IncludeFleetCarriers:
		msg += " Fleet carriers are searched only with include_fleet_carriers true: if the user means one, call again with it."
	case !e.IncludeSettlements:
		msg += " Odyssey settlements are searched only with include_settlements true: if the user means one, call again with it."
	default:
		msg += " Check the name with the user."
	}
	return msg + " No market was read."
}
