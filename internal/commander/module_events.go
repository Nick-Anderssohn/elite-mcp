package commander

import "github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"

// The events of a ship's modules: the modules a Loadout line lists, and the
// lines that change them between two Loadout lines (an engineering roll, a
// purchase, a sale, a swap, a store and a retrieval).
//
// A module's code is kept as the line writes it. Some lines wrap it
// ("$int_powerplant_size2_class1_name;") and others do not
// ("int_powerplant_size2_class1"), and a slot's or a blueprint's name can
// come in different capitals on two lines: compare the normal form of each
// (gamedata.Normalize), never the text as written.

type (
	// EngineerID is the game's id of an engineer. It is gamedata's type, so
	// that the id the journal gives and the engineers table's key are one
	// type.
	EngineerID = gamedata.EngineerID
	// BlueprintID is the game's id of an engineering blueprint at one grade.
	// It is gamedata's type, so that the id the journal gives and the
	// blueprints table's id are one type.
	BlueprintID = gamedata.BlueprintID
)

// EmptyItem is the item a ModuleSwap line names for an empty slot.
const EmptyItem = "Null"

// FittedModule is one slot of a Loadout line and the module in it, as the
// line gives it. The ammunition is the line's figure for any module: the
// journal's documentation says that a passenger cabin's AmmoInClip is the
// number of places in the cabin, and the rule that holds none for a cabin is
// the loadout's.
type FittedModule struct {
	Slot     string    // Slot
	Item     string    // Item: the module's code
	On       Opt[bool] // On: whether the module is switched on
	Priority Opt[int]  // Priority: its power priority, counted from 0
	// AmmoInClip and AmmoInHopper are the ammunition in the module's clip
	// and in its hopper, as the game wrote them with this loadout: each a
	// whole number not below 0, and not given for a module the line gives
	// no such number for.
	AmmoInClip   Opt[int]
	AmmoInHopper Opt[int]
	Engineering  Opt[Engineering] // Engineering: left out for a module with none
}

// Engineering is the engineering of a module as a Loadout or an
// EngineerCraft line gives it.
type Engineering struct {
	Engineer      Opt[string]      // Engineer: the engineer's name
	EngineerID    Opt[EngineerID]  // EngineerID
	BlueprintID   Opt[BlueprintID] // BlueprintID: the blueprint at its grade
	BlueprintName Opt[string]      // BlueprintName: the journal's own name for it, such as FSD_LongRange
	Level         Opt[int]         // Level: the grade, 1 to 5
	Quality       Opt[float64]     // Quality: the progress through the grade, 0 to 1
	// ExperimentalEffect is the code of the experimental effect, such as
	// special_fsd_heavy.
	ExperimentalEffect Opt[string]
	// ExperimentalEffectName is ExperimentalEffect_Localised: the effect's
	// name in the player's language.
	ExperimentalEffectName Opt[string]
	// Modifiers are the modified values, as the line lists them.
	Modifiers Opt[[]Modifier]
}

// Modifier is one modified value of an engineered module. A value comes as
// a number, or as text where a number is usual: either may be given, and
// neither is required.
type Modifier struct {
	Label         string       // Label: what is modified, such as Mass or PowerCapacity
	Value         Opt[float64] // Value: the value as modified
	OriginalValue Opt[float64] // OriginalValue: the module's value before engineering
	LessIsGood    Opt[bool]    // LessIsGood: a lower value is better
	ValueStr      Opt[string]  // ValueStr: the value as text, where the game gives it so
	ValueStrText  Opt[string]  // ValueStr_Localised: the display text of ValueStr, beside it
}

// ModuleEngineered is an EngineerCraft line: an engineering roll on a
// module of the current ship. It names no ship.
type ModuleEngineered struct {
	Stamp
	Slot        string      // Slot
	Module      string      // Module: the module's code
	Engineering Engineering // the module's engineering after the roll
	// ApplyExperimentalEffect is the code of the experimental effect this
	// roll applied, when it applied one.
	ApplyExperimentalEffect Opt[string]
	// Ingredients are what the roll spent, as the line's Ingredients list
	// gives them, each with its count as written (above zero); none when it
	// lists none. They say which roll a spend belongs to, so that a replay
	// can compare a roll with its recipe. No rule of state reads them: the
	// line's MaterialsChanged, decoded from the same list, is what spends
	// the materials held.
	Ingredients []MaterialAmount
}

// ModuleBought is a ModuleBuy line: a module bought into a slot. The module
// that was in the slot is sold (SellItem) or stored (StoredItem), or the
// slot was empty.
type ModuleBought struct {
	Stamp
	MarketID   Opt[MarketID] // MarketID
	Slot       string        // Slot
	BuyItem    string        // BuyItem: the code of the module bought
	SellItem   Opt[string]   // SellItem: the code of the module sold out of the slot
	StoredItem Opt[string]   // StoredItem: the code of the module stored out of the slot
	ShipID     Opt[ShipID]   // ShipID
}

// ModuleSold is a ModuleSell line: the module in a slot was sold, and the
// slot is empty.
type ModuleSold struct {
	Stamp
	MarketID Opt[MarketID] // MarketID
	Slot     string        // Slot
	SellItem Opt[string]   // SellItem: the code of the module sold
	ShipID   Opt[ShipID]   // ShipID
}

// ModulesSwapped is a ModuleSwap line: the modules of two slots changed
// places. An empty slot's item is EmptyItem.
type ModulesSwapped struct {
	Stamp
	FromSlot string      // FromSlot
	ToSlot   string      // ToSlot
	FromItem Opt[string] // FromItem: the code of the module that was in FromSlot
	ToItem   Opt[string] // ToItem: the code of the module that was in ToSlot, or EmptyItem
	ShipID   Opt[ShipID] // ShipID
}

// StoredEngineering is the engineering a store or a retrieval line gives a
// module: its blueprint, grade and progress, without the modified values or
// the experimental effect.
type StoredEngineering struct {
	Blueprint Opt[string]  // EngineerModifications: the blueprint's journal name
	Level     Opt[int]     // Level: the grade
	Quality   Opt[float64] // Quality: the progress through the grade, 0 to 1
}

// ModuleStored is a ModuleStore line: the module in a slot was put into
// storage. The game fits ReplacementItem in its place when the slot is a
// core one; a line that names none leaves the slot empty.
type ModuleStored struct {
	Stamp
	MarketID        Opt[MarketID]     // MarketID
	Slot            string            // Slot
	StoredItem      string            // StoredItem: the code of the module stored
	Engineering     StoredEngineering // the stored module's engineering
	ReplacementItem Opt[string]       // ReplacementItem: the code of the module fitted in its place
	ShipID          Opt[ShipID]       // ShipID
}

// ModulesStored is a MassModuleStore line: the modules of several slots were
// put into storage at once, and their slots are empty.
type ModulesStored struct {
	Stamp
	MarketID Opt[MarketID] // MarketID
	ShipID   Opt[ShipID]   // ShipID
	Items    []MassStoredModule
}

// MassStoredModule is one module of a MassModuleStore line.
type MassStoredModule struct {
	Slot        string            // Slot
	Name        string            // Name: the module's code
	Engineering StoredEngineering // its engineering
}

// ModuleRetrieved is a ModuleRetrieve line: a module was taken out of
// storage into a slot. The module that was in the slot, SwapOutItem, went
// into storage in its place.
type ModuleRetrieved struct {
	Stamp
	MarketID      Opt[MarketID]     // MarketID
	Slot          string            // Slot
	RetrievedItem string            // RetrievedItem: the code of the module retrieved
	SwapOutItem   Opt[string]       // SwapOutItem: the code of the module that was in the slot
	Engineering   StoredEngineering // the retrieved module's engineering; no blueprint means it has none
	ShipID        Opt[ShipID]       // ShipID
}
