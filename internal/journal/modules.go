package journal

import (
	"encoding/json"
	"errors"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The decoders of the lines that describe a ship's modules: the Loadout
// line, and the lines that change a module between two of them. They follow
// the rules of the decoders in events.go. A module's code is kept as the
// line writes it, wrapped in "$…_name;" or not: commander stores and
// compares its normal form.

// decodeLoadout decodes a Loadout line into a ShipSeen: the ship's identity,
// its figures, its rebuy cost and its modules, each with its ammunition.
// The rebuy cost and the ammunition are read apart from the rest of the
// line, through wholeCount, so that no value of them drops the line or
// changes anything else it decodes. HullValue, ModulesValue, HullHealth, and
// each module's Health and Value are not read, and a line without any of
// them, or without the rebuy cost or the ammunition, is an ordinary one.
func decodeLoadout(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		Ship          field[string]           `json:"Ship"`
		ShipID        field[commander.ShipID] `json:"ShipID"`
		ShipName      field[string]           `json:"ShipName"`
		ShipIdent     field[string]           `json:"ShipIdent"`
		MaxJumpRange  field[float64]          `json:"MaxJumpRange"`
		UnladenMass   field[float64]          `json:"UnladenMass"`
		CargoCapacity field[int]              `json:"CargoCapacity"`
		FuelCapacity  field[struct {
			Main    field[float64] `json:"Main"`
			Reserve field[float64] `json:"Reserve"`
		}] `json:"FuelCapacity"`
		Rebuy   json.RawMessage    `json:"Rebuy"`
		Modules field[[]rawFitted] `json:"Modules"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.Ship, raw.ShipID) {
		return nil, false
	}
	modules, ok := fittedModules(raw.Modules)
	if !ok {
		return nil, false
	}
	return []commander.Event{commander.ShipSeen{
		Stamp:         raw.stamp(),
		TypeCode:      raw.Ship.Value,
		ShipID:        raw.ShipID.Value,
		ShipName:      raw.ShipName.opt(),
		ShipIdent:     raw.ShipIdent.opt(),
		MaxJumpRange:  raw.MaxJumpRange.opt(),
		UnladenMass:   raw.UnladenMass.opt(),
		CargoCapacity: raw.CargoCapacity.opt(),
		FuelMain:      raw.FuelCapacity.Value.Main.opt(),
		FuelReserve:   raw.FuelCapacity.Value.Reserve.opt(),
		Rebuy:         wholeCount[int64](raw.Rebuy),
		Modules:       modules,
	}}, true
}

// wholeCount reads one key's raw value as a whole number not below 0, apart
// from the rest of its line, as loosely does: given when the key holds an
// integer as JSON writes one, with no decimal point and no exponent, that is
// not below 0 and fits a T, a 0 among them; not given when the line lacks the
// key, or it holds null, a number written with a decimal point or an
// exponent, a number below 0 or too large for a T, or a value that is no
// number.
func wholeCount[T int | int64](raw json.RawMessage) commander.Opt[T] {
	v := loosely[T](raw)
	if !v.Given || v.Value < 0 {
		return commander.Opt[T]{}
	}
	return v
}

// rawFitted is one module of a Loadout line. Slot and Item are required. The
// ammunition is read apart, through wholeCount, so that no value of it drops
// the line.
type rawFitted struct {
	Slot         field[string]         `json:"Slot"`
	Item         field[string]         `json:"Item"`
	On           field[bool]           `json:"On"`
	Priority     field[int]            `json:"Priority"`
	AmmoInClip   json.RawMessage       `json:"AmmoInClip"`
	AmmoInHopper json.RawMessage       `json:"AmmoInHopper"`
	Engineering  field[rawEngineering] `json:"Engineering"`
}

// fittedModules turns the modules of a Loadout line into commander's. ok is
// false when a module lacks its slot or its code, or a modified value its
// label.
func fittedModules(raw field[[]rawFitted]) (commander.Opt[[]commander.FittedModule], bool) {
	if !raw.Given {
		return commander.Opt[[]commander.FittedModule]{}, true
	}
	out := make([]commander.FittedModule, 0, len(raw.Value))
	for _, m := range raw.Value {
		if !required(m.Slot, m.Item) {
			return commander.Opt[[]commander.FittedModule]{}, false
		}
		fitted := commander.FittedModule{
			Slot:         m.Slot.Value,
			Item:         m.Item.Value,
			On:           m.On.opt(),
			Priority:     m.Priority.opt(),
			AmmoInClip:   wholeCount[int](m.AmmoInClip),
			AmmoInHopper: wholeCount[int](m.AmmoInHopper),
		}
		if m.Engineering.Given {
			e, ok := m.Engineering.Value.engineering()
			if !ok {
				return commander.Opt[[]commander.FittedModule]{}, false
			}
			fitted.Engineering = commander.Some(e)
		}
		out = append(out, fitted)
	}
	return commander.Some(out), true
}

// rawEngineering is the engineering of a module as a Loadout line nests it
// and an EngineerCraft line writes it at its top level. Every field may be
// absent.
type rawEngineering struct {
	Engineer                    field[string]                `json:"Engineer"`
	EngineerID                  field[commander.EngineerID]  `json:"EngineerID"`
	BlueprintID                 field[commander.BlueprintID] `json:"BlueprintID"`
	BlueprintName               field[string]                `json:"BlueprintName"`
	Level                       field[int]                   `json:"Level"`
	Quality                     field[float64]               `json:"Quality"`
	ExperimentalEffect          field[string]                `json:"ExperimentalEffect"`
	ExperimentalEffectLocalised field[string]                `json:"ExperimentalEffect_Localised"`
	Modifiers                   field[[]rawModifier]         `json:"Modifiers"`
}

// engineering turns the raw engineering into commander's. ok is false when a
// modified value lacks its label.
func (e rawEngineering) engineering() (commander.Engineering, bool) {
	out := commander.Engineering{
		Engineer:               e.Engineer.opt(),
		EngineerID:             e.EngineerID.opt(),
		BlueprintID:            e.BlueprintID.opt(),
		BlueprintName:          e.BlueprintName.opt(),
		Level:                  e.Level.opt(),
		Quality:                e.Quality.opt(),
		ExperimentalEffect:     e.ExperimentalEffect.opt(),
		ExperimentalEffectName: e.ExperimentalEffectLocalised.opt(),
	}
	if !e.Modifiers.Given {
		return out, true
	}
	mods := make([]commander.Modifier, 0, len(e.Modifiers.Value))
	for _, m := range e.Modifiers.Value {
		if !required(m.Label) {
			return commander.Engineering{}, false
		}
		mods = append(mods, commander.Modifier{
			Label:         m.Label.Value,
			Value:         m.Value.opt(),
			OriginalValue: m.OriginalValue.opt(),
			LessIsGood:    commander.Opt[bool]{Value: bool(m.LessIsGood.Value), Given: m.LessIsGood.Given},
			ValueStr:      m.ValueStr.opt(),
			ValueStrText:  displayText(m.ValueStrLocalised),
		})
	}
	out.Modifiers = commander.Some(mods)
	return out, true
}

// rawModifier is one modified value. Label is required; a value may come as
// a number, as text, or both. The display text of a value given as text,
// ValueStr_Localised, is read through displayText, so that no value of it
// drops the line.
type rawModifier struct {
	Label             field[string]   `json:"Label"`
	Value             field[float64]  `json:"Value"`
	OriginalValue     field[float64]  `json:"OriginalValue"`
	LessIsGood        field[flag]     `json:"LessIsGood"`
	ValueStr          field[string]   `json:"ValueStr"`
	ValueStrLocalised json.RawMessage `json:"ValueStr_Localised"`
}

// flag is a yes or no the game writes as the number 1 or 0. true and false
// are read too; any other value is of the wrong type.
type flag bool

// errNotAFlag is the error of a flag that is not 0, 1, true or false. It
// holds nothing of the line.
var errNotAFlag = errors.New("journal: a flag is not 0, 1, true or false")

// UnmarshalJSON reads 1, 0, true or false.
func (f *flag) UnmarshalJSON(data []byte) error {
	switch string(data) {
	case "1", "true":
		*f = true
	case "0", "false":
		*f = false
	default:
		return errNotAFlag
	}
	return nil
}

// decodeEngineerCraft decodes an EngineerCraft line into a ModuleEngineered
// that carries its ingredients and, when it lists any, a MaterialsChanged
// that spends them. A line whose ingredient lacks its symbol or count is
// dropped whole.
func decodeEngineerCraft(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		rawEngineering
		Slot                    field[string] `json:"Slot"`
		Module                  field[string] `json:"Module"`
		ApplyExperimentalEffect field[string] `json:"ApplyExperimentalEffect"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.Slot, raw.Module) {
		return nil, false
	}
	e, ok := raw.engineering()
	if !ok {
		return nil, false
	}
	ingredients, spent, ok := craftIngredients(line, raw.stamp())
	if !ok {
		return nil, false
	}
	return append([]commander.Event{commander.ModuleEngineered{
		Stamp:                   raw.stamp(),
		Slot:                    raw.Slot.Value,
		Module:                  raw.Module.Value,
		Engineering:             e,
		ApplyExperimentalEffect: raw.ApplyExperimentalEffect.opt(),
		Ingredients:             ingredients,
	}}, spent...), true
}

// decodeModuleBuy decodes a ModuleBuy line into a ModuleBought.
func decodeModuleBuy(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		shipAtMarket
		Slot       field[string] `json:"Slot"`
		BuyItem    field[string] `json:"BuyItem"`
		SellItem   field[string] `json:"SellItem"`
		StoredItem field[string] `json:"StoredItem"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.Slot, raw.BuyItem) {
		return nil, false
	}
	return []commander.Event{commander.ModuleBought{
		Stamp:      raw.stamp(),
		MarketID:   raw.MarketID.opt(),
		Slot:       raw.Slot.Value,
		BuyItem:    raw.BuyItem.Value,
		SellItem:   raw.SellItem.opt(),
		StoredItem: raw.StoredItem.opt(),
		ShipID:     raw.ShipID.opt(),
	}}, true
}

// decodeModuleSell decodes a ModuleSell line into a ModuleSold.
func decodeModuleSell(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		shipAtMarket
		Slot     field[string] `json:"Slot"`
		SellItem field[string] `json:"SellItem"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.Slot) {
		return nil, false
	}
	return []commander.Event{commander.ModuleSold{
		Stamp:    raw.stamp(),
		MarketID: raw.MarketID.opt(),
		Slot:     raw.Slot.Value,
		SellItem: raw.SellItem.opt(),
		ShipID:   raw.ShipID.opt(),
	}}, true
}

// decodeModuleSwap decodes a ModuleSwap line into a ModulesSwapped.
func decodeModuleSwap(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		FromSlot field[string]           `json:"FromSlot"`
		ToSlot   field[string]           `json:"ToSlot"`
		FromItem field[string]           `json:"FromItem"`
		ToItem   field[string]           `json:"ToItem"`
		ShipID   field[commander.ShipID] `json:"ShipID"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.FromSlot, raw.ToSlot) {
		return nil, false
	}
	return []commander.Event{commander.ModulesSwapped{
		Stamp:    raw.stamp(),
		FromSlot: raw.FromSlot.Value,
		ToSlot:   raw.ToSlot.Value,
		FromItem: raw.FromItem.opt(),
		ToItem:   raw.ToItem.opt(),
		ShipID:   raw.ShipID.opt(),
	}}, true
}

// decodeModuleStore decodes a ModuleStore line into a ModuleStored.
func decodeModuleStore(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		shipAtMarket
		storedState
		Slot            field[string] `json:"Slot"`
		StoredItem      field[string] `json:"StoredItem"`
		ReplacementItem field[string] `json:"ReplacementItem"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.Slot, raw.StoredItem) {
		return nil, false
	}
	return []commander.Event{commander.ModuleStored{
		Stamp:           raw.stamp(),
		MarketID:        raw.MarketID.opt(),
		Slot:            raw.Slot.Value,
		StoredItem:      raw.StoredItem.Value,
		Engineering:     raw.engineering(),
		ReplacementItem: raw.ReplacementItem.opt(),
		ShipID:          raw.ShipID.opt(),
	}}, true
}

// decodeMassModuleStore decodes a MassModuleStore line into a ModulesStored.
// Items is required, and each item's slot and code.
func decodeMassModuleStore(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		shipAtMarket
		Items field[[]struct {
			storedState
			Slot field[string] `json:"Slot"`
			Name field[string] `json:"Name"`
		}] `json:"Items"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.Items) {
		return nil, false
	}
	items := make([]commander.MassStoredModule, 0, len(raw.Items.Value))
	for _, it := range raw.Items.Value {
		if !required(it.Slot, it.Name) {
			return nil, false
		}
		items = append(items, commander.MassStoredModule{
			Slot:        it.Slot.Value,
			Name:        it.Name.Value,
			Engineering: it.engineering(),
		})
	}
	return []commander.Event{commander.ModulesStored{
		Stamp:    raw.stamp(),
		MarketID: raw.MarketID.opt(),
		ShipID:   raw.ShipID.opt(),
		Items:    items,
	}}, true
}

// decodeModuleRetrieve decodes a ModuleRetrieve line into a ModuleRetrieved.
func decodeModuleRetrieve(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		shipAtMarket
		storedState
		Slot          field[string] `json:"Slot"`
		RetrievedItem field[string] `json:"RetrievedItem"`
		SwapOutItem   field[string] `json:"SwapOutItem"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.Slot, raw.RetrievedItem) {
		return nil, false
	}
	return []commander.Event{commander.ModuleRetrieved{
		Stamp:         raw.stamp(),
		MarketID:      raw.MarketID.opt(),
		Slot:          raw.Slot.Value,
		RetrievedItem: raw.RetrievedItem.Value,
		SwapOutItem:   raw.SwapOutItem.opt(),
		Engineering:   raw.engineering(),
		ShipID:        raw.ShipID.opt(),
	}}, true
}

// shipAtMarket is the market and the ship a module line names.
type shipAtMarket struct {
	MarketID field[commander.MarketID] `json:"MarketID"`
	ShipID   field[commander.ShipID]   `json:"ShipID"`
}

// storedState is what a store or a retrieval line says of a module's
// engineering.
type storedState struct {
	EngineerModifications field[string]  `json:"EngineerModifications"`
	Level                 field[int]     `json:"Level"`
	Quality               field[float64] `json:"Quality"`
}

// engineering returns the blueprint, grade and progress the line gives.
func (s storedState) engineering() commander.StoredEngineering {
	return commander.StoredEngineering{
		Blueprint: s.EngineerModifications.opt(),
		Level:     s.Level.opt(),
		Quality:   s.Quality.opt(),
	}
}
