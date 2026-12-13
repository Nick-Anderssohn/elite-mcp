package commander

import (
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The commodity market the player last opened, read from Market.json. The
// game writes the file each time the player opens a commodity market, so it
// is of the last market opened, whatever station that is, and not of the
// station the player is at. The rules:
//
//   - A file absent is a market not written yet, with no warning; a file not
//     ready or unusable is not known either, with the warning
//     sideFileWarnings gives; with no commander the market is not known, for
//     the reason the walk gives; and a file stamped while another commander
//     was playing, or that another commander played after, is discarded,
//     with a warning, as every side file is.
//   - The station is named as the file names it: its display text when the
//     file gives one, and otherwise its name. It is not looked up in the
//     display texts the state keeps by name: the lines of the file's station
//     may lie beyond what the question reads, and the answer would then
//     depend on what was asked before. The station's type and the system are
//     as the file writes them.
//   - A commodity is traded when its stock or its demand is given and above
//     0; the file also lists commodities a station does not trade, with both
//     at 0 and prices above 0, so a price says nothing of it, and neither do
//     the game's Producer and Consumer flags. The traded keep the file's
//     order; the others are counted. Every figure and flag is as the file
//     writes it, given exactly when the file gives it.
//   - Whether the player is at the file's station is judged by market id
//     alone, never by a name: a station's name can be a display text, a
//     carrier's callsign or a colonisation ship's symbol. "At a station" is
//     what dockedAt reads: docked, or on foot in the station.

// DefaultMarketRows and MaxMarketRows are the default and the largest number
// of commodities of one page of the market.
const (
	DefaultMarketRows = 100
	MaxMarketRows     = 100
)

// Market is the commodity market the player last opened. Its values are set
// only when Known is KnownYes.
type Market struct {
	// Known is KnownYes when Market.json was read and used, and NotWrittenYet
	// when it is absent, not ready, unusable or another commander's. With no
	// commander it is the reason the walk gives.
	Known Known
	// AsOf is the file's own time: when the game wrote it.
	AsOf time.Time
	// Station is the station's display text the file gives, or its name
	// when it gives none; not given when it gives neither.
	Station Opt[string]
	// StationType is the station's type, the game's word, and System the star
	// system, each as the file writes it.
	StationType Opt[string]
	System      Opt[string]
	// Rows is the commodities the station trades, in the file's order.
	Rows []MarketRow
	// NotTraded is how many commodities the file lists that the station does
	// not trade, left out of Rows.
	NotTraded int
	// PlayerAtStationKnown says whether PlayerAtStation is known, and when it
	// is not, why: the place's reason when the place is not known, and
	// MarketIDNotGiven when the file's market id or that of the station the
	// player is at was given by no line.
	PlayerAtStationKnown Known
	// PlayerAtStation says whether the player is docked at, or on foot in,
	// the file's station now, judged by market id. Set only when
	// PlayerAtStationKnown is KnownYes.
	PlayerAtStation bool
}

// MarketRow is one commodity the station trades, with the game's figures and
// flags as the file writes them, each given exactly when the file gives it.
type MarketRow struct {
	// Code is the commodity's code, in normal form.
	Code string
	// DisplayName is the name the game wrote beside the code.
	DisplayName Opt[string]
	// Category is the category's code, in normal form, and CategoryText the
	// display text the game wrote beside it.
	Category     Opt[string]
	CategoryText Opt[string]
	// The figures: the prices in credits for one unit, BuyPrice what the
	// player pays and SellPrice what the station pays; the stock and the
	// demand in units; and the game's two levels. No documentation says
	// what MeanPrice or the levels are.
	BuyPrice      Opt[int64]
	SellPrice     Opt[int64]
	MeanPrice     Opt[int64]
	Stock         Opt[int64]
	Demand        Opt[int64]
	StockBracket  Opt[int64]
	DemandBracket Opt[int64]
	// The game's four flags. No documentation says what they mean.
	Producer         Opt[bool]
	Consumer         Opt[bool]
	Rare             Opt[bool]
	IllegalElsewhere Opt[bool]
}

// judgeMarket judges Market.json against the state: the market, and the
// warnings about it. Only a file read and used gives a market known.
func (s *State) judgeMarket(f SideFile[MarketFile]) (Market, []Warning) {
	switch f.State {
	case SideAbsent:
		return Market{Known: NotWrittenYet}, nil
	case SidePresent:
	default:
		return Market{Known: NotWrittenYet}, sideFileWarnings(f.State, MarketSideFile)
	}
	if s.current == nil {
		return Market{Known: s.reason(nil, false)}, nil
	}
	if s.ofAnotherCommander(f.At) {
		return Market{Known: NotWrittenYet}, []Warning{{Kind: WarnSideFileOfAnotherCommander, File: MarketSideFile}}
	}
	v := f.Value
	m := Market{
		Known:       KnownYes,
		AsOf:        f.At,
		Station:     v.Station,
		StationType: v.StationType,
		System:      v.System,
	}
	if v.StationText.Given {
		m.Station = v.StationText
	}
	for _, it := range v.Items {
		if !traded(it) {
			m.NotTraded++
			continue
		}
		m.Rows = append(m.Rows, marketRow(it))
	}
	m.PlayerAtStationKnown, m.PlayerAtStation = s.atMarket(v.MarketID)
	return m, nil
}

// traded says whether the station trades a commodity of the file: its stock
// or its demand is given and above 0.
func traded(it MarketItem) bool {
	return (it.Stock.Given && it.Stock.Value > 0) || (it.Demand.Given && it.Demand.Value > 0)
}

// marketRow returns the row of a commodity of the file, its codes in normal
// form and everything else as written.
func marketRow(it MarketItem) MarketRow {
	r := MarketRow{
		Code:             gamedata.Normalize(it.Name),
		DisplayName:      it.DisplayName,
		CategoryText:     it.CategoryText,
		BuyPrice:         it.BuyPrice,
		SellPrice:        it.SellPrice,
		MeanPrice:        it.MeanPrice,
		Stock:            it.Stock,
		Demand:           it.Demand,
		StockBracket:     it.StockBracket,
		DemandBracket:    it.DemandBracket,
		Producer:         it.Producer,
		Consumer:         it.Consumer,
		Rare:             it.Rare,
		IllegalElsewhere: it.IllegalElsewhere,
	}
	if it.Category.Given {
		r.Category = Some(gamedata.Normalize(it.Category.Value))
	}
	return r
}

// atMarket says whether the current commander is at the station of a market
// id, by market id alone: not known for the place's reason when the place is
// not; MarketIDNotGiven when the file gives no market id, or the player is
// at a station whose market id no line gave; false at no station; and
// otherwise whether the two ids are one. It needs a current commander.
func (s *State) atMarket(file Opt[MarketID]) (Known, bool) {
	if p := s.Place(); p.Known != KnownYes {
		return p.Known, false
	}
	if !file.Given {
		return MarketIDNotGiven, false
	}
	c := s.current
	if !c.atStation() {
		return KnownYes, false
	}
	_, held := c.dockedAt()
	if !held.Given {
		return MarketIDNotGiven, false
	}
	return KnownYes, held.Value == file.Value
}
