package journaltest

import "time"

// The builders of the lines that list, add or spend materials. Each follows
// the rules of the builders in lines.go: the game's key names in the game's
// order, a zero value means the made-up default, Omit leaves keys out, and
// the Unread keys come last. Each also writes the keys of the game's own
// that the reader does not read: the category above all, which the reader
// never reads, as a line can leave it out or write it as Elements or as a
// "$…;" symbol.
//
// A material is named by the game's own symbol, written as given ("iron",
// "Iron", "$dataminedwake_name;"); every count is made up.

// Material is one material of a line's list: its symbol, its count, its
// display name and, where the line writes one, its category.
type Material struct {
	Name        string // the material's symbol, written as given
	Count       int    // written as given
	DisplayName string // the Name_Localised written, where the line writes one; "" means DefaultMaterialDisplayName
	Category    string // written only by the lines whose items carry one; "" means the line's default
	Omit        []string
}

// DefaultMaterialDisplayName is the display name a material of a list is
// written with when it is given none. It is no material's name.
const DefaultMaterialDisplayName = "Made Up Material"

// item returns the material as a list item: its symbol, its display name,
// which the reader does not read, and its count. With a category it also
// writes the category before the count, as the game does for an item that
// carries one; "" writes none.
func (m Material) item(category string) string {
	fields := []KeyValue{
		{"Name", m.Name},
		{"Name_Localised", or(m.DisplayName, DefaultMaterialDisplayName)},
	}
	if category != "" {
		fields = append(fields,
			KeyValue{"Category", or(m.Category, category)},
			KeyValue{"Category_Localised", "Made Up Category"},
		)
	}
	fields = append(fields, KeyValue{"Count", m.Count})
	return object(m.Omit, fields...)
}

// materialList writes a list of materials, or def when it is nil, each with
// a category when category is not "".
func materialList(ms, def []Material, category string) verbatim {
	if ms == nil {
		ms = def
	}
	items := make([]string, len(ms))
	for i, m := range ms {
		items[i] = m.item(category)
	}
	return list(items)
}

// The default lists of materials the builders write when given none.
var (
	DefaultRawMaterials          = []Material{{Name: "iron", Count: 120}, {Name: "nickel", Count: 30}}
	DefaultManufacturedMaterials = []Material{{Name: "chemicalprocessors", Count: 12}}
	DefaultEncodedMaterials      = []Material{{Name: "dataminedwake", Count: 4}}
	// DefaultIngredients are what an EngineerCraft line spends when it is
	// given none.
	DefaultIngredients = []Material{{Name: "chemicalprocessors", Count: 1}}
	// DefaultSynthesised are what a Synthesis line spends when it is given
	// none: the game's recipe of basic limpets.
	DefaultSynthesised = []Material{{Name: "iron", Count: 10}, {Name: "nickel", Count: 10}}
	// DefaultUnlockMaterials are what a TechnologyBroker line spends when it
	// is given none.
	DefaultUnlockMaterials = []Material{{Name: "shieldsoakanalysis", Count: 15}, {Name: "focuscrystals", Count: 10}}
	// DefaultReward is what a MissionCompleted line rewards when it is given
	// none.
	DefaultReward = []Material{{Name: "dataminedwake", Count: 3}}
)

// The made-up defaults of the material lines.
const (
	DefaultMaterial         = "iron"
	DefaultMaterialCategory = "Raw"
	DefaultMaterialCount    = 3
	// DefaultMissionID is the id of the mission a MissionCompleted line
	// ends.
	DefaultMissionID = 900000001
)

// Materials is the line the game writes at every login with the full list
// of the player's materials, in three lists. The lists carry no category.
type Materials struct {
	At           time.Time
	Raw          []Material // nil means DefaultRawMaterials; written without a display name, as the game does
	Manufactured []Material // nil means DefaultManufacturedMaterials
	Encoded      []Material // nil means DefaultEncodedMaterials
	Omit         []string
}

// Line returns the line.
func (m Materials) Line() string {
	raw := m.Raw
	if raw == nil {
		raw = DefaultRawMaterials
	}
	items := make([]string, len(raw))
	for i, r := range raw {
		items[i] = object(r.Omit, KeyValue{"Name", r.Name}, KeyValue{"Count", r.Count})
	}
	return build(m.At, "Materials", m.Omit,
		KeyValue{"Raw", list(items)},
		KeyValue{"Manufactured", materialList(m.Manufactured, DefaultManufacturedMaterials, "")},
		KeyValue{"Encoded", materialList(m.Encoded, DefaultEncodedMaterials, "")},
	)
}

// oneMaterialLine writes a line that names one material with its category
// and count: MaterialCollected, MaterialDiscarded and ScientificResearch.
func oneMaterialLine(at time.Time, event string, omit []string, before []KeyValue, category, name string, count int) string {
	fields := append(before,
		KeyValue{"Category", or(category, DefaultMaterialCategory)},
		KeyValue{"Name", or(name, DefaultMaterial)},
		KeyValue{"Name_Localised", "Made Up Material"},
		KeyValue{"Count", or(count, DefaultMaterialCount)},
	)
	return build(at, event, omit, fields...)
}

// MaterialCollected is the line the game writes when the player collects a
// material, even one already at its cap.
type MaterialCollected struct {
	At       time.Time
	Category string // "" means DefaultMaterialCategory
	Name     string // "" means DefaultMaterial
	Count    int    // 0 means DefaultMaterialCount
	Omit     []string
}

// Line returns the line.
func (c MaterialCollected) Line() string {
	return oneMaterialLine(c.At, "MaterialCollected", c.Omit, nil, c.Category, c.Name, c.Count)
}

// MaterialDiscarded is the line the game writes when the player discards a
// material.
type MaterialDiscarded struct {
	At       time.Time
	Category string // "" means DefaultMaterialCategory
	Name     string // "" means DefaultMaterial
	Count    int    // 0 means DefaultMaterialCount
	Omit     []string
}

// Line returns the line.
func (d MaterialDiscarded) Line() string {
	return oneMaterialLine(d.At, "MaterialDiscarded", d.Omit, nil, d.Category, d.Name, d.Count)
}

// ScientificResearch is the line the game writes when the player donates a
// material to research.
type ScientificResearch struct {
	At       time.Time
	Category string // "" means DefaultMaterialCategory
	Name     string // "" means DefaultMaterial
	Count    int    // 0 means DefaultMaterialCount
	MarketID uint64 // 0 means DefaultMarketID
	Omit     []string
}

// Line returns the line.
func (r ScientificResearch) Line() string {
	before := []KeyValue{{"MarketID", or(r.MarketID, DefaultMarketID)}}
	return oneMaterialLine(r.At, "ScientificResearch", r.Omit, before, r.Category, r.Name, r.Count)
}

// TradeSide is what a MaterialTrade line pays or receives.
type TradeSide struct {
	Material string // the material's symbol, written as given
	Category string // written as given; "" writes Manufactured
	Quantity int    // written as given
	Omit     []string
}

// DefaultPaid and DefaultReceived are what a MaterialTrade line pays and
// receives when it is given neither: six of a grade 2 material for one of
// grade 3 of the same group.
var (
	DefaultPaid     = TradeSide{Material: "chemicalprocessors", Quantity: 6}
	DefaultReceived = TradeSide{Material: "chemicaldistillery", Quantity: 1}
)

// object returns the side as the game writes it.
func (s TradeSide) object() verbatim {
	return verbatim(object(s.Omit,
		KeyValue{"Material", s.Material},
		KeyValue{"Material_Localised", "Made Up Material"},
		KeyValue{"Category", or(s.Category, "Manufactured")},
		KeyValue{"Category_Localised", "Made Up Category"},
		KeyValue{"Quantity", s.Quantity},
	))
}

// MaterialTrade is the line the game writes when the player trades materials
// at a material trader.
type MaterialTrade struct {
	At       time.Time
	Paid     TradeSide // the zero value means DefaultPaid
	Received TradeSide // the zero value means DefaultReceived
	MarketID uint64    // 0 means DefaultMarketID
	Omit     []string
}

// Line returns the line.
func (m MaterialTrade) Line() string {
	paid, got := m.Paid, m.Received
	if paid.Material == "" && paid.Quantity == 0 {
		paid = DefaultPaid
	}
	if got.Material == "" && got.Quantity == 0 {
		got = DefaultReceived
	}
	return build(m.At, "MaterialTrade", m.Omit,
		KeyValue{"MarketID", or(m.MarketID, DefaultMarketID)},
		KeyValue{"TraderType", "manufactured"},
		KeyValue{"Paid", paid.object()},
		KeyValue{"Received", got.object()},
	)
}

// EngineerContribution is the line the game writes when the player gives an
// engineer something to unlock them: a material, a commodity, credits or
// bounty vouchers. Only a material's line names a Material.
type EngineerContribution struct {
	At       time.Time
	Type     string // "" means "Materials"; the game has written other spellings
	Material string // "" means DefaultMaterial; leave it out with Omit for a line of another kind
	Quantity int    // 0 means DefaultMaterialCount
	Omit     []string
}

// Line returns the line.
func (c EngineerContribution) Line() string {
	return build(c.At, "EngineerContribution", c.Omit,
		KeyValue{"Engineer", DefaultEngineer},
		KeyValue{"EngineerID", DefaultEngineerID},
		KeyValue{"Type", or(c.Type, "Materials")},
		KeyValue{"Material", or(c.Material, DefaultMaterial)},
		KeyValue{"Material_Localised", "Made Up Material"},
		KeyValue{"Quantity", or(c.Quantity, DefaultMaterialCount)},
		KeyValue{"TotalQuantity", 50},
	)
}

// Synthesis is the line the game writes when the player synthesises
// something from materials. Its materials carry no category.
type Synthesis struct {
	At        time.Time
	Materials []Material // nil means DefaultSynthesised
	Omit      []string
}

// Line returns the line.
func (s Synthesis) Line() string {
	ms := s.Materials
	if ms == nil {
		ms = DefaultSynthesised
	}
	items := make([]string, len(ms))
	for i, m := range ms {
		items[i] = object(m.Omit, KeyValue{"Name", m.Name}, KeyValue{"Count", m.Count})
	}
	return build(s.At, "Synthesis", s.Omit,
		KeyValue{"Name", "Limpet Basic"},
		KeyValue{"Materials", list(items)},
	)
}

// TechnologyBroker is the line the game writes when the player unlocks an
// item at a technology broker. The commodities it spends are not materials.
type TechnologyBroker struct {
	At        time.Time
	Materials []Material // nil means DefaultUnlockMaterials; each written with a category, "" meaning Encoded
	MarketID  uint64     // 0 means DefaultMarketID
	Omit      []string
}

// Line returns the line.
func (b TechnologyBroker) Line() string {
	return build(b.At, "TechnologyBroker", b.Omit,
		KeyValue{"BrokerType", "human"},
		KeyValue{"MarketID", or(b.MarketID, DefaultMarketID)},
		KeyValue{"ItemsUnlocked", []any{map[string]any{"Name": "Hpt_PlasmaShockCannon_Fixed_Medium", "Name_Localised": "Made Up Weapon"}}},
		KeyValue{"Commodities", []any{map[string]any{"Name": "iondistributor", "Name_Localised": "Made Up Commodity", "Count": 6}}},
		KeyValue{"Materials", materialList(b.Materials, DefaultUnlockMaterials, "Encoded")},
	)
}

// MissionCompleted is the line the game writes when the player hands in a
// mission. It is written here with the materials the mission rewarded, each
// with a category, "" meaning the game's symbol for encoded.
type MissionCompleted struct {
	At              time.Time
	MissionID       uint64     // 0 means DefaultMissionID
	MaterialsReward []Material // nil means DefaultReward
	Omit            []string
}

// Line returns the line.
func (m MissionCompleted) Line() string {
	return build(m.At, "MissionCompleted", m.Omit,
		KeyValue{"Faction", "Made Up Faction"},
		KeyValue{"Name", "Mission_Delivery_name"},
		KeyValue{"MissionID", or(m.MissionID, DefaultMissionID)},
		KeyValue{"Reward", 10000},
		KeyValue{"MaterialsReward", materialList(m.MaterialsReward, DefaultReward, "$MICRORESOURCE_CATEGORY_Encoded;")},
	)
}
