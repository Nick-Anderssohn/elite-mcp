package journal

import (
	"encoding/json"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The decoders of the exobiology lines: ScanOrganic, one use of the organic
// sampling tool, into a commander.OrganicScanned; SellOrganicData, analysed
// species sold at Vista Genomics, into a commander.OrganicDataSold; and
// SAASignalsFound, the signals the surface scanner found on a body, into a
// commander.SurfaceSignalsFound. Their keys, places and JSON types are those
// of Frontier's journal manual v38 (§12.22, §12.24 and §6.15) and its
// examples.
//
// ScanOrganic requires its time, the ScanType, a text kept as written, the
// Species, a text of more than spaces, the SystemAddress and the Body, the
// body's id, a whole number. Its Genus and Variant are optional texts, not
// given when empty or only spaces, and its three display texts are read
// through displayText. WasLogged is not read.
//
// SellOrganicData requires its time and its BioData, a JSON array, which may
// be empty. Each item must be a JSON object with a Species text of more than
// spaces and a Value and a Bonus, whole numbers read into 64-bit integers of
// any size and sign: an item that is not, or lacks one, drops the whole line,
// since a sale read in part would leave an analysis unsold that was sold.
// Each item's Genus and Variant are optional texts and its three display
// texts are read through displayText. The MarketID is not read.
//
// SAASignalsFound requires its time, the SystemAddress and the BodyID. Its
// BodyName is an optional text, not given when empty or only spaces. Its
// Genuses are read apart, so that no value of them drops the line: given when
// the key holds a JSON array, whatever its length, each entry that is a JSON
// object with a Genus text of more than spaces giving one genus, with its
// Genus_Localised through displayText, and any other entry giving none; not
// given when the key is absent or holds anything else. Signals is not read.
//
// A symbol is given as the line writes it: commander keeps its normal form.

// organic is the part a ScanOrganic line and an item of a SellOrganicData
// line share: the species, genus and variant, each with its display text.
type organic struct {
	Genus            field[string]   `json:"Genus"`
	GenusLocalised   json.RawMessage `json:"Genus_Localised"` // read through displayText
	Species          field[string]   `json:"Species"`
	SpeciesLocalised json.RawMessage `json:"Species_Localised"` // read through displayText
	Variant          field[string]   `json:"Variant"`
	VariantLocalised json.RawMessage `json:"Variant_Localised"` // read through displayText
}

// species reports whether the Species is given and holds more than spaces.
func (o organic) species() bool {
	return o.Species.Given && strings.TrimSpace(o.Species.Value) != ""
}

// decodeScanOrganic decodes a ScanOrganic line into an OrganicScanned.
func decodeScanOrganic(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		organic
		ScanType      field[string]                  `json:"ScanType"`
		SystemAddress field[commander.SystemAddress] `json:"SystemAddress"`
		Body          field[commander.BodyID]        `json:"Body"`
	}
	if json.Unmarshal(line, &raw) != nil ||
		!required(raw.Timestamp, raw.ScanType, raw.Species, raw.SystemAddress, raw.Body) || !raw.species() {
		return nil, false
	}
	return []commander.Event{commander.OrganicScanned{
		Stamp:       raw.stamp(),
		ScanType:    raw.ScanType.Value,
		Address:     raw.SystemAddress.Value,
		Body:        raw.Body.Value,
		Species:     raw.Species.Value,
		SpeciesText: displayText(raw.SpeciesLocalised),
		Genus:       text(raw.Genus.opt()),
		GenusText:   displayText(raw.GenusLocalised),
		Variant:     text(raw.Variant.opt()),
		VariantText: displayText(raw.VariantLocalised),
	}}, true
}

// decodeSellOrganicData decodes a SellOrganicData line into an
// OrganicDataSold.
func decodeSellOrganicData(line []byte) ([]commander.Event, bool) {
	// An item that is null decodes to the zero item, whose Species is not
	// given, and an item of another JSON type fails to decode: either drops
	// the line.
	type item struct {
		organic
		Value field[int64] `json:"Value"`
		Bonus field[int64] `json:"Bonus"`
	}
	var raw struct {
		stamped
		BioData field[[]item] `json:"BioData"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.BioData) {
		return nil, false
	}
	items := make([]commander.OrganicItem, 0, len(raw.BioData.Value))
	for _, it := range raw.BioData.Value {
		if !required(it.Species, it.Value, it.Bonus) || !it.species() {
			return nil, false
		}
		items = append(items, commander.OrganicItem{
			Species:     it.Species.Value,
			SpeciesText: displayText(it.SpeciesLocalised),
			Genus:       text(it.Genus.opt()),
			GenusText:   displayText(it.GenusLocalised),
			Variant:     text(it.Variant.opt()),
			VariantText: displayText(it.VariantLocalised),
			Value:       it.Value.Value,
			Bonus:       it.Bonus.Value,
		})
	}
	return []commander.Event{commander.OrganicDataSold{Stamp: raw.stamp(), Items: items}}, true
}

// decodeSAASignalsFound decodes an SAASignalsFound line into a
// SurfaceSignalsFound.
func decodeSAASignalsFound(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		SystemAddress field[commander.SystemAddress] `json:"SystemAddress"`
		BodyID        field[commander.BodyID]        `json:"BodyID"`
		BodyName      field[string]                  `json:"BodyName"`
		Genuses       json.RawMessage                `json:"Genuses"` // read apart, through surfaceGenera
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.SystemAddress, raw.BodyID) {
		return nil, false
	}
	return []commander.Event{commander.SurfaceSignalsFound{
		Stamp:    raw.stamp(),
		Address:  raw.SystemAddress.Value,
		Body:     raw.BodyID.Value,
		BodyName: text(raw.BodyName.opt()),
		Genera:   surfaceGenera(raw.Genuses),
	}}, true
}

// surfaceGenera reads the raw Genuses of an SAASignalsFound line, apart from
// the rest of the line: given when it is a JSON array, whatever its length,
// each entry that is a JSON object with a Genus text of more than spaces
// giving one genus in the list's order, and any other entry giving none; not
// given when the line lacks the key or holds anything but an array.
func surfaceGenera(raw json.RawMessage) commander.Opt[[]commander.SurfaceGenus] {
	var entries []json.RawMessage
	if !present(raw) || json.Unmarshal(raw, &entries) != nil {
		return commander.Opt[[]commander.SurfaceGenus]{}
	}
	genera := make([]commander.SurfaceGenus, 0, len(entries))
	for _, entry := range entries {
		var e struct {
			Genus          json.RawMessage `json:"Genus"`
			GenusLocalised json.RawMessage `json:"Genus_Localised"`
		}
		// An entry that is null decodes to no Genus, and one of another
		// JSON type than an object fails to decode: neither gives a genus.
		if json.Unmarshal(entry, &e) != nil {
			continue
		}
		symbol := text(loosely[string](e.Genus))
		if !symbol.Given {
			continue
		}
		genera = append(genera, commander.SurfaceGenus{Genus: symbol.Value, Text: displayText(e.GenusLocalised)})
	}
	return commander.Some(genera)
}
