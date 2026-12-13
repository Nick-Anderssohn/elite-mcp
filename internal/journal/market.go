package journal

import (
	"encoding/json"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// decodeMarketFile decodes Market.json, the commodity market the player last
// opened. The names, places and JSON types of its keys are those the
// community's journal schemas give (jixxed/ed-journal-schemas, commit
// 128c100), and those of IllegalElsewhere, which they do not name, those of
// the files of update 4.5.0.0. Nothing is required because the schemas
// require it.
//
// It requires the file's timestamp; Items, a JSON array, which may be empty;
// and in each item a Name that is a text, not empty and not only spaces,
// kept as written. Content that lacks any of these is refused.
//
// Each other key it reads is not given when the file lacks it or holds null:
// the MarketID, a whole number of 64 bits; the StationName, StationType and
// StarSystem, each a text, not given when empty or only spaces; and in each
// item the Category, a text, not given when empty or only spaces, as written;
// the BuyPrice, SellPrice, MeanPrice, Stock, Demand, StockBracket and
// DemandBracket, whole numbers of 64 bits kept whatever their size or sign;
// and the Consumer, Producer, Rare and IllegalElsewhere flags. A value of
// another JSON type than its key's, a text for a number, a fraction for a
// whole number or a number for a text, refuses the file, as a Power that is
// not a number does ModulesInfo.json.
//
// Three display texts are read through displayText, each as a raw value
// beside its plain value and never in its place, so that no value of them
// refuses the file: StationName_Localised, and each item's Name_Localised and
// Category_Localised. The event, an item's id, CarrierDockingAccess and every
// other key are not read. The items keep the file's order. Nothing is put in
// its normal form here: commander owns the codes' normal form.
func decodeMarketFile(data []byte) (time.Time, commander.MarketFile, bool) {
	var raw struct {
		stamped
		MarketID             field[commander.MarketID] `json:"MarketID"`
		StationName          field[string]             `json:"StationName"`
		StationNameLocalised json.RawMessage           `json:"StationName_Localised"` // read through displayText
		StationType          field[string]             `json:"StationType"`
		StarSystem           field[string]             `json:"StarSystem"`
		Items                field[[]struct {
			Name              field[string]   `json:"Name"`
			NameLocalised     json.RawMessage `json:"Name_Localised"` // read through displayText
			Category          field[string]   `json:"Category"`
			CategoryLocalised json.RawMessage `json:"Category_Localised"` // read through displayText
			BuyPrice          field[int64]    `json:"BuyPrice"`
			SellPrice         field[int64]    `json:"SellPrice"`
			MeanPrice         field[int64]    `json:"MeanPrice"`
			Stock             field[int64]    `json:"Stock"`
			Demand            field[int64]    `json:"Demand"`
			StockBracket      field[int64]    `json:"StockBracket"`
			DemandBracket     field[int64]    `json:"DemandBracket"`
			Consumer          field[bool]     `json:"Consumer"`
			Producer          field[bool]     `json:"Producer"`
			Rare              field[bool]     `json:"Rare"`
			IllegalElsewhere  field[bool]     `json:"IllegalElsewhere"`
		}] `json:"Items"`
	}
	if json.Unmarshal(data, &raw) != nil || !required(raw.Timestamp, raw.Items) {
		return time.Time{}, commander.MarketFile{}, false
	}
	items := make([]commander.MarketItem, 0, len(raw.Items.Value))
	for _, it := range raw.Items.Value {
		name := text(it.Name.opt())
		if !name.Given {
			return time.Time{}, commander.MarketFile{}, false
		}
		items = append(items, commander.MarketItem{
			Name:             name.Value,
			DisplayName:      displayText(it.NameLocalised),
			Category:         text(it.Category.opt()),
			CategoryText:     displayText(it.CategoryLocalised),
			BuyPrice:         it.BuyPrice.opt(),
			SellPrice:        it.SellPrice.opt(),
			MeanPrice:        it.MeanPrice.opt(),
			Stock:            it.Stock.opt(),
			Demand:           it.Demand.opt(),
			StockBracket:     it.StockBracket.opt(),
			DemandBracket:    it.DemandBracket.opt(),
			Consumer:         it.Consumer.opt(),
			Producer:         it.Producer.opt(),
			Rare:             it.Rare.opt(),
			IllegalElsewhere: it.IllegalElsewhere.opt(),
		})
	}
	return raw.stamp().At, commander.MarketFile{
		MarketID:    raw.MarketID.opt(),
		Station:     text(raw.StationName.opt()),
		StationText: displayText(raw.StationNameLocalised),
		StationType: text(raw.StationType.opt()),
		System:      text(raw.StarSystem.opt()),
		Items:       items,
	}, true
}
