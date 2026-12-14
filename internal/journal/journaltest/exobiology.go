package journaltest

import "time"

// The builders of the exobiology lines: ScanOrganic, one use of the organic
// sampling tool; SellOrganicData, analysed species sold at Vista Genomics;
// and SAASignalsFound, the signals the surface scanner found on a body. They
// follow the rules of the builders in lines.go: the game's key names in the
// game's order, a zero value means the default, Omit leaves keys out, and the
// Unread keys come last. Each also writes the keys of the game's own that the
// reader does not read: WasLogged, MarketID and Signals.
//
// Every id, value, bonus and count is a field of type any, written as given,
// so that a test can write a text or a fraction; nil writes the default. A
// text field left "" writes its default, and Empty writes an empty text. The
// defaults are the symbols, texts, value and bonus of the examples of
// Frontier's journal manual v38 (Tubus Conifer); every id is made up.

// The defaults of the exobiology lines.
const (
	// DefaultScanType is the ScanType of a ScanOrganic line: the first
	// sample of a species.
	DefaultScanType = "Log"
	// DefaultGenus, DefaultSpecies and DefaultVariant are the symbols of the
	// genus, species and variant of the manual's examples, and each
	// ...Localised its display text.
	DefaultGenus            = "$Codex_Ent_Tubus_Genus_Name;"
	DefaultGenusLocalised   = "Tubus"
	DefaultSpecies          = "$Codex_Ent_Tubus_01_Name;"
	DefaultSpeciesLocalised = "Tubus Conifer"
	DefaultVariant          = "$Codex_Ent_Tubus_01_A_Name;"
	DefaultVariantLocalised = "Tubus Conifer - Indigo"
	// DefaultOrganicValue and DefaultOrganicBonus are the Value and Bonus of
	// an item of a SellOrganicData line, those of the manual's example.
	DefaultOrganicValue = 2415500
	DefaultOrganicBonus = 9662000
	// DefaultSurfaceSignalType is the Type of a signal of an SAASignalsFound
	// line, DefaultSurfaceSignalTypeLocalised its display text and
	// DefaultSurfaceSignalCount its Count.
	DefaultSurfaceSignalType          = "$SAA_SignalType_Biological;"
	DefaultSurfaceSignalTypeLocalised = "Biological"
	DefaultSurfaceSignalCount         = 1
)

// ScanOrganic is the line the game writes when the player uses the organic
// sampling tool: Log for the first sample of a species, Sample for the second
// and third, and Analyse once the species is analysed.
type ScanOrganic struct {
	At               time.Time
	ScanType         string // "" means DefaultScanType; Empty writes an empty text
	Genus            string // "" means DefaultGenus; Empty writes an empty text
	GenusLocalised   string // "" means DefaultGenusLocalised; Empty writes an empty text
	Species          string // "" means DefaultSpecies; Empty writes an empty text
	SpeciesLocalised string // "" means DefaultSpeciesLocalised; Empty writes an empty text
	Variant          string // "" means DefaultVariant; Empty writes an empty text
	VariantLocalised string // "" means DefaultVariantLocalised; Empty writes an empty text
	SystemAddress    any    // nil means DefaultSystemAddress
	Body             any    // the body's id; nil means DefaultBodyID
	WasLogged        any    // nil means false
	Omit             []string
}

// Line returns the line.
func (s ScanOrganic) Line() string {
	fields := []KeyValue{{"ScanType", orText(s.ScanType, DefaultScanType)}}
	fields = append(fields, organicKeys(s.Genus, s.GenusLocalised, s.Species, s.SpeciesLocalised, s.Variant, s.VariantLocalised)...)
	fields = append(fields,
		KeyValue{"SystemAddress", orAny(s.SystemAddress, DefaultSystemAddress)},
		KeyValue{"Body", orAny(s.Body, DefaultBodyID)},
		KeyValue{"WasLogged", orAny(s.WasLogged, false)},
	)
	return build(s.At, "ScanOrganic", s.Omit, fields...)
}

// SellOrganicData is the line the game writes when the player sells the data
// of analysed species at Vista Genomics.
type SellOrganicData struct {
	At       time.Time
	MarketID any // nil means DefaultMarketID
	// Items are the line's BioData: nil writes one default item, and an
	// empty list writes an empty BioData.
	Items []OrganicItem
	Omit  []string
}

// OrganicItem is one item of a SellOrganicData line's BioData.
type OrganicItem struct {
	Genus            string // "" means DefaultGenus; Empty writes an empty text
	GenusLocalised   string // "" means DefaultGenusLocalised; Empty writes an empty text
	Species          string // "" means DefaultSpecies; Empty writes an empty text
	SpeciesLocalised string // "" means DefaultSpeciesLocalised; Empty writes an empty text
	Variant          string // "" means DefaultVariant; Empty writes an empty text
	VariantLocalised string // "" means DefaultVariantLocalised; Empty writes an empty text
	Value            any    // nil means DefaultOrganicValue
	Bonus            any    // nil means DefaultOrganicBonus
	Omit             []string
}

// Line returns the line.
func (s SellOrganicData) Line() string {
	items := s.Items
	if items == nil {
		items = []OrganicItem{{}}
	}
	return build(s.At, "SellOrganicData", s.Omit,
		KeyValue{"MarketID", orAny(s.MarketID, DefaultMarketID)},
		KeyValue{"BioData", objects(items, OrganicItem.object)},
	)
}

// object writes the item as the game writes one on the line.
func (i OrganicItem) object() string {
	fields := organicKeys(i.Genus, i.GenusLocalised, i.Species, i.SpeciesLocalised, i.Variant, i.VariantLocalised)
	fields = append(fields,
		KeyValue{"Value", orAny(i.Value, DefaultOrganicValue)},
		KeyValue{"Bonus", orAny(i.Bonus, DefaultOrganicBonus)},
	)
	return object(i.Omit, fields...)
}

// SAASignalsFound is the line the game writes when the surface scanner has
// found the signals of a body, and again at login and at other moments.
type SAASignalsFound struct {
	At            time.Time
	SystemAddress any    // nil means DefaultSystemAddress
	BodyID        any    // nil means DefaultBodyID
	BodyName      string // "" means DefaultBody; Empty writes an empty text
	// Signals are the line's Signals: nil writes one default signal, and an
	// empty list writes an empty Signals.
	Signals []SAASignal
	// Genuses are the line's Genuses: nil writes one default genus, and an
	// empty list writes an empty Genuses.
	Genuses []SAAGenus
	Omit    []string
}

// SAASignal is one signal of an SAASignalsFound line's Signals.
type SAASignal struct {
	Type          string // "" means DefaultSurfaceSignalType; Empty writes an empty text
	TypeLocalised string // "" means DefaultSurfaceSignalTypeLocalised; Empty writes an empty text
	Count         any    // nil means DefaultSurfaceSignalCount
	Omit          []string
}

// SAAGenus is one genus of an SAASignalsFound line's Genuses.
type SAAGenus struct {
	Genus          string // "" means DefaultGenus; Empty writes an empty text
	GenusLocalised string // "" means DefaultGenusLocalised; Empty writes an empty text
	Omit           []string
}

// Line returns the line.
func (s SAASignalsFound) Line() string {
	signals, genuses := s.Signals, s.Genuses
	if signals == nil {
		signals = []SAASignal{{}}
	}
	if genuses == nil {
		genuses = []SAAGenus{{}}
	}
	return build(s.At, "SAASignalsFound", s.Omit,
		KeyValue{"SystemAddress", orAny(s.SystemAddress, DefaultSystemAddress)},
		KeyValue{"BodyID", orAny(s.BodyID, DefaultBodyID)},
		KeyValue{"BodyName", orText(s.BodyName, DefaultBody)},
		KeyValue{"Signals", objects(signals, SAASignal.object)},
		KeyValue{"Genuses", objects(genuses, SAAGenus.object)},
	)
}

// object writes the signal as the game writes one on the line.
func (g SAASignal) object() string {
	return object(g.Omit,
		KeyValue{"Type", orText(g.Type, DefaultSurfaceSignalType)},
		KeyValue{"Type_Localised", orText(g.TypeLocalised, DefaultSurfaceSignalTypeLocalised)},
		KeyValue{"Count", orAny(g.Count, DefaultSurfaceSignalCount)},
	)
}

// object writes the genus as the game writes one on the line.
func (g SAAGenus) object() string {
	return object(g.Omit,
		KeyValue{"Genus", orText(g.Genus, DefaultGenus)},
		KeyValue{"Genus_Localised", orText(g.GenusLocalised, DefaultGenusLocalised)},
	)
}

// organicKeys are the keys a ScanOrganic line and an item of a
// SellOrganicData line share: the genus, species and variant, each with its
// display text.
func organicKeys(genus, genusText, species, speciesText, variant, variantText string) []KeyValue {
	return []KeyValue{
		{"Genus", orText(genus, DefaultGenus)},
		{"Genus_Localised", orText(genusText, DefaultGenusLocalised)},
		{"Species", orText(species, DefaultSpecies)},
		{"Species_Localised", orText(speciesText, DefaultSpeciesLocalised)},
		{"Variant", orText(variant, DefaultVariant)},
		{"Variant_Localised", orText(variantText, DefaultVariantLocalised)},
	}
}

// objects writes a list of objects as the game writes it on a line: [ a, b ],
// and [] for an empty list.
func objects[T any](items []T, write func(T) string) any {
	if len(items) == 0 {
		return []any{}
	}
	written := make([]string, len(items))
	for i, item := range items {
		written[i] = write(item)
	}
	return list(written)
}
