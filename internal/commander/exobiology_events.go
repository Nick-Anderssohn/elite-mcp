package commander

// The events of the exobiology lines: a ScanOrganic line, one use of the
// organic sampling tool; a SellOrganicData line, analysed species sold at
// Vista Genomics; and an SAASignalsFound line, the signals the surface scanner
// found on a body, with the genera of its life. Their keys are those of
// Frontier's journal manual v38 (§12.22, §12.24 and §6.15) and its examples.
//
// Every symbol is kept as the line writes it, such as
// "$Codex_Ent_Tubus_01_Name;": the state puts it in the normal form of
// gamedata.Normalize. Each display text, the line's _Localised twin of a
// symbol, is given beside its symbol and never in its place.

// OrganicScanned is a ScanOrganic line: the player took a sample of a
// species on a body, or the sample was analysed.
type OrganicScanned struct {
	Stamp
	// ScanType is the line's ScanType as it writes it: Log for the first
	// sample, Sample for the second and third, and Analyse once the species
	// is analysed.
	ScanType string
	Address  SystemAddress // SystemAddress: the body's system
	Body     BodyID        // Body: the body's id, a number, never its name
	// Species is the line's Species, the game's symbol of the species, which
	// holds more than spaces.
	Species     string
	SpeciesText Opt[string] // Species_Localised: the species' display text
	Genus       Opt[string] // Genus: the game's symbol of the genus
	GenusText   Opt[string] // Genus_Localised: the genus's display text
	Variant     Opt[string] // Variant: the game's symbol of the variant
	VariantText Opt[string] // Variant_Localised: the variant's display text
}

// OrganicDataSold is a SellOrganicData line: the player sold the data of
// analysed species. It names no body and no system.
type OrganicDataSold struct {
	Stamp
	// Items are the line's BioData, one for each analysed species sold, in
	// the line's order; a sale of none holds none.
	Items []OrganicItem
}

// OrganicItem is one item of a SellOrganicData line's BioData.
type OrganicItem struct {
	// Species is the item's Species, the game's symbol of the species, which
	// holds more than spaces.
	Species     string
	SpeciesText Opt[string] // Species_Localised: the species' display text
	Genus       Opt[string] // Genus: the game's symbol of the genus
	GenusText   Opt[string] // Genus_Localised: the genus's display text
	Variant     Opt[string] // Variant: the game's symbol of the variant
	VariantText Opt[string] // Variant_Localised: the variant's display text
	Value       int64       // Value: the credits paid, the species' base value
	Bonus       int64       // Bonus: the credits paid above the value
}

// SurfaceSignalsFound is an SAASignalsFound line: the surface scanner found
// the signals of a body. The game writes it again at login and at other
// moments, so it does not say the body was mapped just then.
type SurfaceSignalsFound struct {
	Stamp
	Address  SystemAddress // SystemAddress: the body's system
	Body     BodyID        // BodyID: the body's id
	BodyName Opt[string]   // BodyName: the body's name, which holds more than spaces
	// Genera are the line's Genuses, in the line's order, given when the
	// line holds a list, an empty one among them: a body with no life, or a
	// ring.
	Genera Opt[[]SurfaceGenus]
}

// SurfaceGenus is one genus of an SAASignalsFound line's Genuses.
type SurfaceGenus struct {
	Genus string      // Genus: the game's symbol of the genus, which holds more than spaces
	Text  Opt[string] // Genus_Localised: the genus's display text
}
