package journaltest

import "time"

// The builders of a ship's modules: the modules a Loadout line lists, and
// the lines that change them between two Loadout lines. Each follows the
// rules of the builders in lines.go: the game's key names in the game's
// order, a zero value means the made-up default, Omit leaves keys out, and
// the Unread keys come last. Each also writes a few keys of the game's own
// that the reader does not read.
//
// Module codes are the game's own, given plain ("int_hyperdrive_size5_class5").
// A Loadout or EngineerCraft line writes a code plain, as the game does; a
// purchase, sale, swap, store or retrieval line writes it wrapped, as
// Wrapped gives it, as the game does.
//
// A blueprint id is written only when it is given, and a test gives the
// game's real id for that blueprint and grade or none: a later cycle looks a
// blueprint up by its id.

// Made-up defaults of the module lines. The engineer is a public one of the
// game, with the game's id for them; the codes are the game's own.
const (
	DefaultEngineer   = "Felicity Farseer"
	DefaultEngineerID = 300100
	DefaultBlueprint  = "FSD_LongRange"
	DefaultLevel      = 5
	DefaultCraftSlot  = "FrameShiftDrive"
	DefaultCraftItem  = "int_hyperdrive_size5_class5"
	DefaultModuleSlot = "Slot03_Size2"
	DefaultModuleItem = "int_shieldgenerator_size2_class3_fast"
	DefaultFromSlot   = "MediumHardpoint1"
	DefaultToSlot     = "MediumHardpoint2"
	DefaultWeapon     = "hpt_pulselaser_fixed_medium"
	// EmptySlot is what a ModuleSwap line names for an empty slot.
	EmptySlot = "Null"
	// FSDLongRangeGrade5 and FSDLongRangeGrade4 are the game's ids of the
	// blueprint FSD_LongRange at grades 5 and 4.
	FSDLongRangeGrade5 = 128673694
	FSDLongRangeGrade4 = 128673693
)

// DefaultModifiers are the modified values an Engineering writes when it is
// given none: made-up figures of a frame shift drive.
var DefaultModifiers = []Modifier{
	{Label: "Mass", Value: 26, OriginalValue: 20, LessIsGood: true},
	{Label: "FSDOptimalMass", Value: 1500.5, OriginalValue: 1050},
}

// Wrapped returns a module code as a purchase, sale, swap, store or
// retrieval line writes it: "$int_…_name;". EmptySlot is written as it is.
func Wrapped(code string) string {
	if code == EmptySlot {
		return code
	}
	return "$" + code + "_name;"
}

// Module is one module of a Loadout line. Write its object with Object.
//
// AmmoInClip and AmmoInHopper are each written as given, so that a test can
// write a text, a fraction or a number below 0, after Priority and before
// Health, where the game writes them; nil leaves the key out, as the game
// does for a module with no ammunition, and as the builder did before the
// fields were added.
type Module struct {
	Slot         string       // written as given
	Item         string       // the module's code, written as given
	Off          bool         // On is written as false; the default is on
	Priority     int          // written as given
	AmmoInClip   any          // written as given; nil leaves the key out
	AmmoInHopper any          // written as given; nil leaves the key out
	Engineering  *Engineering // nil: the module has none, and the key is left out
	Omit         []string     // keys of the module left out
}

// Object returns the module as a Loadout line writes it, with its health
// and value, which the reader does not read.
func (m Module) Object() string {
	fields := []KeyValue{
		{"Slot", m.Slot},
		{"Item", m.Item},
		{"On", !m.Off},
		{"Priority", m.Priority},
	}
	if m.AmmoInClip != nil {
		fields = append(fields, KeyValue{"AmmoInClip", m.AmmoInClip})
	}
	if m.AmmoInHopper != nil {
		fields = append(fields, KeyValue{"AmmoInHopper", m.AmmoInHopper})
	}
	fields = append(fields,
		KeyValue{"Health", 1.0},
		KeyValue{"Value", 1000},
	)
	if m.Engineering != nil {
		fields = append(fields, KeyValue{"Engineering", verbatim(object(m.Engineering.Omit, m.Engineering.keys("")...))})
	}
	return object(m.Omit, fields...)
}

// Engineering is the engineering of a module, as a Loadout line nests it
// under a module and an EngineerCraft line writes it at its top level.
type Engineering struct {
	Engineer      string  // "" means DefaultEngineer
	EngineerID    uint64  // 0 means DefaultEngineerID
	BlueprintID   uint64  // 0 leaves the key out; give the game's real id or none
	BlueprintName string  // "" means DefaultBlueprint
	Level         int     // 0 means DefaultLevel
	Quality       float64 // the progress through the grade, written as given
	// ExperimentalEffect is the effect's code; "" leaves it and
	// ExperimentalEffect_Localised out.
	ExperimentalEffect          string
	ExperimentalEffectLocalised string     // written beside ExperimentalEffect
	Modifiers                   []Modifier // nil means DefaultModifiers
	Omit                        []string   // keys left out when it is nested in a Loadout module
}

// keys returns the engineering's keys in the game's order. A roll that
// applied an experimental effect writes ApplyExperimentalEffect among them,
// before the effect: apply is its code, and "" leaves it out.
func (e Engineering) keys(apply string) []KeyValue {
	fields := []KeyValue{
		{"Engineer", or(e.Engineer, DefaultEngineer)},
		{"EngineerID", or(e.EngineerID, DefaultEngineerID)},
	}
	if e.BlueprintID != 0 {
		fields = append(fields, KeyValue{"BlueprintID", e.BlueprintID})
	}
	fields = append(fields,
		KeyValue{"BlueprintName", or(e.BlueprintName, DefaultBlueprint)},
		KeyValue{"Level", or(e.Level, DefaultLevel)},
		KeyValue{"Quality", e.Quality},
	)
	if apply != "" {
		fields = append(fields, KeyValue{"ApplyExperimentalEffect", apply})
	}
	if e.ExperimentalEffect != "" {
		fields = append(fields,
			KeyValue{"ExperimentalEffect", e.ExperimentalEffect},
			KeyValue{"ExperimentalEffect_Localised", e.ExperimentalEffectLocalised},
		)
	}
	mods := e.Modifiers
	if mods == nil {
		mods = DefaultModifiers
	}
	items := make([]string, len(mods))
	for i, m := range mods {
		items[i] = m.object()
	}
	return append(fields, KeyValue{"Modifiers", list(items)})
}

// Modifier is one modified value. With ValueStr set it is written as the
// game writes a value given as text: its label and ValueStr, with the text's
// display form, ValueStr_Localised, and no number. Otherwise its label,
// Value, OriginalValue and LessIsGood, which the game writes as 1 or 0.
type Modifier struct {
	Label         string
	Value         float64
	OriginalValue float64
	LessIsGood    bool
	ValueStr      string
	// ValueStrLocalised is the display text of ValueStr, written as given;
	// nil writes "Made Up", as the line of before. Omit leaves it out.
	ValueStrLocalised any
	Omit              []string
}

// object returns the modifier as the game writes it.
func (m Modifier) object() string {
	if m.ValueStr != "" {
		return object(m.Omit,
			KeyValue{"Label", m.Label},
			KeyValue{"ValueStr", m.ValueStr},
			KeyValue{"ValueStr_Localised", orAny(m.ValueStrLocalised, "Made Up")},
		)
	}
	less := 0
	if m.LessIsGood {
		less = 1
	}
	return object(m.Omit,
		KeyValue{"Label", m.Label},
		KeyValue{"Value", m.Value},
		KeyValue{"OriginalValue", m.OriginalValue},
		KeyValue{"LessIsGood", less},
	)
}

// EngineerCraft is the line the game writes for an engineering roll on a
// module of the ship flown. It names no ship.
type EngineerCraft struct {
	At          time.Time
	Slot        string // "" means DefaultCraftSlot
	Module      string // "" means DefaultCraftItem
	Engineering Engineering
	// ApplyExperimentalEffect is the code of the effect the roll applied;
	// "" leaves the key out.
	ApplyExperimentalEffect string
	// Ingredients are the materials the roll spent; nil means
	// DefaultIngredients. They carry no category, as the game writes them.
	Ingredients []Material
	Omit        []string // keys left out, the engineering's among them
}

// Line returns the line.
func (c EngineerCraft) Line() string {
	fields := []KeyValue{
		{"Slot", or(c.Slot, DefaultCraftSlot)},
		{"Module", or(c.Module, DefaultCraftItem)},
		{"Ingredients", materialList(c.Ingredients, DefaultIngredients, "")},
	}
	fields = append(fields, c.Engineering.keys(c.ApplyExperimentalEffect)...)
	return build(c.At, "EngineerCraft", c.Omit, fields...)
}

// ModuleBuy is the line the game writes when the player buys a module into
// a slot of the ship flown. The module that was in the slot is sold
// (SellItem) or stored (StoredItem); with neither, the slot was empty.
type ModuleBuy struct {
	At         time.Time
	Slot       string // "" means DefaultModuleSlot
	BuyItem    string // "" means DefaultModuleItem; written wrapped
	SellItem   string // "" leaves it out; written wrapped
	StoredItem string // "" leaves it out; written wrapped
	MarketID   uint64 // 0 means DefaultMarketID
	ShipID     uint64 // 0 means DefaultShipID
	Omit       []string
}

// Line returns the line.
func (b ModuleBuy) Line() string {
	fields := []KeyValue{
		{"Slot", or(b.Slot, DefaultModuleSlot)},
		{"BuyItem", Wrapped(or(b.BuyItem, DefaultModuleItem))},
		{"BuyItem_Localised", "Made Up Module"},
		{"MarketID", or(b.MarketID, DefaultMarketID)},
		{"BuyPrice", 1000},
	}
	if b.SellItem != "" {
		fields = append(fields,
			KeyValue{"SellItem", Wrapped(b.SellItem)},
			KeyValue{"SellItem_Localised", "Made Up Module"},
			KeyValue{"SellPrice", 500},
		)
	}
	if b.StoredItem != "" {
		fields = append(fields,
			KeyValue{"StoredItem", Wrapped(b.StoredItem)},
			KeyValue{"StoredItem_Localised", "Made Up Module"},
		)
	}
	fields = append(fields, shipKeys(b.ShipID)...)
	return build(b.At, "ModuleBuy", b.Omit, fields...)
}

// ModuleSell is the line the game writes when the player sells the module
// in a slot of the ship flown.
type ModuleSell struct {
	At       time.Time
	Slot     string // "" means DefaultModuleSlot
	SellItem string // "" means DefaultModuleItem; written wrapped
	MarketID uint64 // 0 means DefaultMarketID
	ShipID   uint64 // 0 means DefaultShipID
	Omit     []string
}

// Line returns the line.
func (s ModuleSell) Line() string {
	fields := []KeyValue{
		{"MarketID", or(s.MarketID, DefaultMarketID)},
		{"Slot", or(s.Slot, DefaultModuleSlot)},
		{"SellItem", Wrapped(or(s.SellItem, DefaultModuleItem))},
		{"SellItem_Localised", "Made Up Module"},
		{"SellPrice", 500},
	}
	return build(s.At, "ModuleSell", s.Omit, append(fields, shipKeys(s.ShipID)...)...)
}

// ModuleSwap is the line the game writes when the player swaps the modules
// of two slots of the ship flown. An empty slot is named EmptySlot.
type ModuleSwap struct {
	At       time.Time
	FromSlot string // "" means DefaultFromSlot
	ToSlot   string // "" means DefaultToSlot
	FromItem string // "" means DefaultWeapon; written wrapped
	ToItem   string // "" means EmptySlot; written wrapped
	MarketID uint64 // 0 means DefaultMarketID
	ShipID   uint64 // 0 means DefaultShipID
	Omit     []string
}

// Line returns the line.
func (s ModuleSwap) Line() string {
	fields := []KeyValue{
		{"MarketID", or(s.MarketID, DefaultMarketID)},
		{"FromSlot", or(s.FromSlot, DefaultFromSlot)},
		{"ToSlot", or(s.ToSlot, DefaultToSlot)},
		{"FromItem", Wrapped(or(s.FromItem, DefaultWeapon))},
		{"FromItem_Localised", "Made Up Module"},
		{"ToItem", Wrapped(or(s.ToItem, EmptySlot))},
	}
	return build(s.At, "ModuleSwap", s.Omit, append(fields, shipKeys(s.ShipID)...)...)
}

// StoredEngineering is the engineering a store or a retrieval line gives a
// module. With Blueprint "" the module has none, and none of its three keys
// is written, as the game does.
type StoredEngineering struct {
	Blueprint string // the blueprint's journal name, written as EngineerModifications
	Level     int
	Quality   float64
}

// keys returns the engineering's keys, after Hot, as the game writes them.
func (e StoredEngineering) keys(hot bool) []KeyValue {
	fields := []KeyValue{{"Hot", hot}}
	if e.Blueprint == "" {
		return fields
	}
	return append(fields,
		KeyValue{"EngineerModifications", e.Blueprint},
		KeyValue{"Level", e.Level},
		KeyValue{"Quality", e.Quality},
	)
}

// ModuleStore is the line the game writes when the player puts the module
// in a slot of the ship flown into storage. For a core slot it names the
// module the game fits in its place.
type ModuleStore struct {
	At              time.Time
	Slot            string // "" means DefaultModuleSlot
	StoredItem      string // "" means DefaultModuleItem; written wrapped
	Engineering     StoredEngineering
	Hot             bool
	ReplacementItem string // "" leaves it out; written wrapped
	MarketID        uint64 // 0 means DefaultMarketID
	ShipID          uint64 // 0 means DefaultShipID
	Omit            []string
}

// Line returns the line.
func (s ModuleStore) Line() string {
	fields := []KeyValue{
		{"MarketID", or(s.MarketID, DefaultMarketID)},
		{"Slot", or(s.Slot, DefaultModuleSlot)},
		{"StoredItem", Wrapped(or(s.StoredItem, DefaultModuleItem))},
		{"StoredItem_Localised", "Made Up Module"},
	}
	fields = append(fields, shipKeys(s.ShipID)...)
	fields = append(fields, s.Engineering.keys(s.Hot)...)
	if s.ReplacementItem != "" {
		fields = append(fields,
			KeyValue{"ReplacementItem", Wrapped(s.ReplacementItem)},
			KeyValue{"ReplacementItem_Localised", "Made Up Module"},
		)
	}
	return build(s.At, "ModuleStore", s.Omit, fields...)
}

// StoredModule is one module of a MassModuleStore line.
type StoredModule struct {
	Slot        string // written as given
	Name        string // the module's code; written wrapped
	Engineering StoredEngineering
	Hot         bool
	Omit        []string // keys of the item left out
}

// DefaultStoredModules are the modules a MassModuleStore line stores when it
// is given none: two weapons, one of them engineered.
var DefaultStoredModules = []StoredModule{
	{Slot: DefaultFromSlot, Name: DefaultWeapon, Engineering: StoredEngineering{Blueprint: "Weapon_Overcharged", Level: 2, Quality: 0.5}},
	{Slot: DefaultToSlot, Name: DefaultWeapon},
}

// MassModuleStore is the line the game writes when the player puts the
// modules of several slots of the ship flown into storage at once.
type MassModuleStore struct {
	At       time.Time
	Items    []StoredModule // nil means DefaultStoredModules
	MarketID uint64         // 0 means DefaultMarketID
	ShipID   uint64         // 0 means DefaultShipID
	Omit     []string
}

// Line returns the line.
func (s MassModuleStore) Line() string {
	stored := s.Items
	if stored == nil {
		stored = DefaultStoredModules
	}
	items := make([]string, len(stored))
	for i, it := range stored {
		fields := []KeyValue{
			{"Slot", it.Slot},
			{"Name", Wrapped(it.Name)},
			{"Name_Localised", "Made Up Module"},
		}
		items[i] = object(it.Omit, append(fields, it.Engineering.keys(it.Hot)...)...)
	}
	fields := []KeyValue{{"MarketID", or(s.MarketID, DefaultMarketID)}}
	fields = append(fields, shipKeys(s.ShipID)...)
	fields = append(fields, KeyValue{"Items", list(items)})
	return build(s.At, "MassModuleStore", s.Omit, fields...)
}

// ModuleRetrieve is the line the game writes when the player takes a module
// out of storage into a slot of the ship flown. The module that was in the
// slot, SwapOutItem, goes into storage in its place.
type ModuleRetrieve struct {
	At            time.Time
	Slot          string // "" means DefaultModuleSlot
	RetrievedItem string // "" means DefaultModuleItem; written wrapped
	Engineering   StoredEngineering
	Hot           bool
	SwapOutItem   string // "" leaves it out; written wrapped
	MarketID      uint64 // 0 means DefaultMarketID
	ShipID        uint64 // 0 means DefaultShipID
	Omit          []string
}

// Line returns the line.
func (r ModuleRetrieve) Line() string {
	fields := []KeyValue{
		{"MarketID", or(r.MarketID, DefaultMarketID)},
		{"Slot", or(r.Slot, DefaultModuleSlot)},
		{"RetrievedItem", Wrapped(or(r.RetrievedItem, DefaultModuleItem))},
		{"RetrievedItem_Localised", "Made Up Module"},
	}
	fields = append(fields, shipKeys(r.ShipID)...)
	fields = append(fields, r.Engineering.keys(r.Hot)...)
	if r.SwapOutItem != "" {
		fields = append(fields,
			KeyValue{"SwapOutItem", Wrapped(r.SwapOutItem)},
			KeyValue{"SwapOutItem_Localised", "Made Up Module"},
		)
	}
	fields = append(fields, KeyValue{"Cost", 0})
	return build(r.At, "ModuleRetrieve", r.Omit, fields...)
}

// shipKeys are the keys a module line names the ship by.
func shipKeys(id uint64) []KeyValue {
	return []KeyValue{
		{"Ship", DefaultShipCode},
		{"ShipID", or(id, DefaultShipID)},
	}
}
