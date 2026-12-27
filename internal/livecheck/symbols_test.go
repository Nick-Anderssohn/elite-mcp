package livecheck

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal"
)

// The live check that every game symbol of a kind gamedata has a table for,
// as the real journals write it, is in that table. It is a function over a
// journal folder, checkSymbols, which TestLiveSymbols hands the real folder
// and TestLiveSymbolsLogic folders built by hand.
//
// What it reads, for each table:
//
//   - materials: the symbol of every material a line lists, adds or spends:
//     the game's full lists and the nine kinds of line that change them,
//     read through journal's decoders.
//   - modules: the code of every module in a slot that is not cosmetic, on
//     every Loadout line and every module line: the code a roll names, and
//     each code a purchase, sale, swap, store or retrieval names, the empty
//     slot of a swap aside; and the code of every stored module: each module
//     of a list of stored modules, and the module a remote sale, a fetch or
//     a purchase into storage names. It reads them through journal's
//     decoders, so that it sees what the server sees.
//   - power_plants: the code of every power plant fitted on a Loadout line
//     whose engineering states no PowerCapacity: the plants whose capacity
//     the server takes from the table.
//   - frame_shift_drives and guardian_fsd_boosters: the code of every module
//     fitted on a Loadout line that the module table says is of that kind,
//     engineered or not: the server takes figures of each from its table.
//   - star_classes: every StarClass of a journal line, read from the raw
//     lines by its key, as no decoder reads the lines that hold it, and every
//     star class of NavRoute.json.
//   - engineers: the id of every engineer a line names: each entry of a
//     login's list of engineer progress, each line of progress with one
//     engineer, each roll, and each engineered module of a Loadout line,
//     read through journal's decoders. Its code is the id in base 10.
//   - blueprints: the blueprint of every roll and of every engineered module
//     of a Loadout line, read through journal's decoders, judged by
//     gamedata.BlueprintByJournal as the server judges it: by its id, and by
//     its name when the id is unknown. Its code is the id in base 10, a
//     slash and the name, or the name alone when the line gives no id.
//   - experimental_effects: the symbol of every effect a roll applied or
//     names, and of every engineered module of a Loadout line, read through
//     journal's decoders.
//   - ranks: every rank a login's rank list or a promotion gives, read
//     through journal's decoders. Its code is the ladder, a slash and the
//     number, as the rank names table keys it. A percentage of a progress
//     list is no rank, and is not looked up.
//   - legal_states: the legal state of Status.json, read through journal,
//     when the file is there and holds one that is not empty or only spaces,
//     judged against commander.AllLegalStateWords without regard to case. Its
//     code is the word as the game wrote it.
//   - material_names: the display name (Name_Localised) the game wrote for
//     every material of its full lists of materials, read from the raw lines
//     by its key, as no decoder reads it. Only a material the materials
//     table holds is judged: one it lacks is the materials list's to report.
//     A material is known when every display name the game wrote for its
//     symbol is the table's name, character for character: nothing is
//     matched loosely and no "s" is dropped. Its code is the symbol, in
//     normal form; the display name is never printed.
//   - signal_types: the type of every signal line, read through journal,
//     judged against commander.AllSignalTypes as the server compares it, as
//     written, case and all. Its code is the word as the game wrote it. A
//     signal's name is never read here.
//
// It also counts, and reports without asserting, the four display texts the
// reader gives beside a plain value (display_texts): the twin of a station's
// name on Docked, Location and Undocked, of a listed mission's name on
// Missions, of a conflict's stake on the three place lines, and of a modified
// value given as text on a Loadout module and on EngineerCraft. Each _raw
// figure counts, from the raw bytes of the journal files and with no decoder
// of journal, the twins at those places that hold a text that is not empty
// or only spaces; each _given figure counts the display texts in the events
// the reader gave. Its line holds counts only, and makes no test fail: the
// check takes one reading while the owner may be playing, and a line the
// reader dropped is another check's to fail. The game had written none of the
// four twins on the build PC when the count was added, so the line is there
// for the first such line to show whether the reader took it.
//
// It is the one check allowed to print a value: a game code its table
// lacks, a legal state word the list lacks, the symbol of a material whose
// display name is not the table's name, or a signal type word the list
// lacks, one on a line, and nothing else of the line or file it stood in
// (approved by the owner on 2026-12-05, for the legal state on 2026-12-06,
// for the material names with the plan of cycle 23, and for the signal types
// with the plan of cycle 32, docs/decisions.md): a signal type is a word the
// game defines and no player types.

// The tables the check covers, in the order it reports them.
const (
	tableMaterials     = "materials"
	tableModules       = "modules"
	tablePowerPlants   = "power_plants"
	tableDrives        = "frame_shift_drives"
	tableBoosters      = "guardian_fsd_boosters"
	tableStarClasses   = "star_classes"
	tableEngineers     = "engineers"
	tableBlueprints    = "blueprints"
	tableEffects       = "experimental_effects"
	tableRanks         = "ranks"
	tableLegal         = "legal_states"
	tableMaterialNames = "material_names"
	tableSignalTypes   = "signal_types"
)

// symbolTables are the tables, in report order.
var symbolTables = []string{tableMaterials, tableModules, tablePowerPlants, tableDrives, tableBoosters, tableStarClasses, tableEngineers, tableBlueprints, tableEffects, tableRanks, tableLegal, tableMaterialNames, tableSignalTypes}

// powerCapacityLabel is the label of a modified value that states a power
// plant's capacity.
const powerCapacityLabel = "PowerCapacity"

// starClassKey is the key under which a journal line writes a star class.
const starClassKey = "StarClass"

// materialsEvent is the event of the game's full list of materials, and
// materialListKeys the keys of its three lists.
const materialsEvent = "Materials"

var materialListKeys = []string{"Raw", "Manufactured", "Encoded"}

// The kinds of module, in the module table, of a frame shift drive and of a
// Guardian FSD booster.
const (
	driveGroup      gamedata.ModuleGroup = "frame_shift_drive"
	fsdBoosterGroup gamedata.ModuleGroup = "guardian_fsd_booster"
)

// symbolCount is what the check found for one table.
type symbolCount struct {
	Table   string
	Seen    int      // distinct codes seen, in normal form
	Unknown []string // the codes the table lacks, in normal form, sorted
}

// String is the line the check logs for one table. It holds counts only.
func (c symbolCount) String() string {
	return fmt.Sprintf("live symbols %s: seen=%d unknown=%d", c.Table, c.Seen, len(c.Unknown))
}

// symbolReading is what one reading of a journal folder gave the check.
type symbolReading struct {
	Tables       map[string]symbolCount // by table name, one for each of symbolTables
	DisplayTexts displayTextCount       // reported, never asserted
	Unreadable   int                    // journal files that could not be read raw
	Dropped      int                    // lines journal could not decode
}

// displayTextCount is what the check counted of the four display texts: for
// each, the twins of the raw lines that hold a text, and the display texts
// the reader gave.
type displayTextCount struct {
	StationRaw, StationGiven int
	MissionRaw, MissionGiven int
	StakeRaw, StakeGiven     int
	ValueRaw, ValueGiven     int
}

// String is the line the check logs for the display texts. It holds counts
// only.
func (c displayTextCount) String() string {
	return fmt.Sprintf("live symbols display_texts: station_raw=%d station_given=%d mission_raw=%d mission_given=%d "+
		"stake_raw=%d stake_given=%d value_raw=%d value_given=%d",
		c.StationRaw, c.StationGiven, c.MissionRaw, c.MissionGiven, c.StakeRaw, c.StakeGiven, c.ValueRaw, c.ValueGiven)
}

// codeSet collects the codes of one table, in normal form.
type codeSet map[string]bool

// add adds a code, unless it is empty or names an empty slot.
func (s codeSet) add(code string) {
	n := gamedata.Normalize(code)
	if n == "" || n == gamedata.Normalize(commander.EmptyItem) {
		return
	}
	s[n] = true
}

// count judges the codes against a table's lookup.
func (s codeSet) count(table string, known func(code string) bool) symbolCount {
	c := symbolCount{Table: table, Seen: len(s)}
	for _, code := range slices.Sorted(maps.Keys(s)) {
		if !known(code) {
			c.Unknown = append(c.Unknown, code)
		}
	}
	return c
}

// checkSymbols runs the check over a journal folder: its journal files
// through journal and raw, and its NavRoute.json and Status.json through
// journal. Its error is journal's or the folder listing's; word it with
// folderFailure.
func checkSymbols(ctx context.Context, dir string) (symbolReading, error) {
	batches, err := readFolder(ctx, dir)
	if err != nil {
		return symbolReading{}, err
	}
	files, unreadable, err := rawJournals(dir)
	if err != nil {
		return symbolReading{}, err
	}
	side := journal.New(journal.Options{Dir: dir})
	route, err := side.Route(ctx)
	if err != nil {
		return symbolReading{}, err
	}
	status, err := side.Status(ctx)
	if err != nil {
		return symbolReading{}, err
	}

	materials, modules, plants, stars, engineers := codeSet{}, codeSet{}, codeSet{}, codeSet{}, codeSet{}
	blueprints, effects, ranks, legal, signalTypes := codeSet{}, codeSet{}, codeSet{}, codeSet{}, codeSet{}
	drives, boosters := codeSet{}, codeSet{}
	displayNames := map[string]map[string]bool{}
	r := symbolReading{Unreadable: unreadable}
	for _, b := range batches {
		r.Dropped += b.Dropped
		for _, e := range b.Events {
			moduleCodes(e, modules, plants)
			fittedOfKind(e, driveGroup, drives)
			fittedOfKind(e, fsdBoosterGroup, boosters)
			materialSymbols(e, materials)
			engineerIDs(e, engineers)
			engineeringCodes(e, blueprints, effects)
			rankCodes(e, ranks)
			signalTypeOf(e, signalTypes)
			givenDisplayTexts(e, &r.DisplayTexts)
		}
	}
	for _, data := range files {
		starClassesOf(data, stars)
		materialNamesOf(data, displayNames)
		rawDisplayTexts(data, &r.DisplayTexts)
	}
	names := codeSet{}
	for symbol := range displayNames {
		if _, ok := gamedata.MaterialBySymbol(symbol); ok {
			names.add(symbol)
		}
	}
	for _, s := range route.Value.Stops {
		stars.add(s.StarClass)
	}
	legalStateOf(status, legal)

	r.Tables = map[string]symbolCount{
		tableMaterials: materials.count(tableMaterials, func(code string) bool {
			_, ok := gamedata.MaterialBySymbol(code)
			return ok
		}),
		tableModules: modules.count(tableModules, func(code string) bool {
			_, ok := gamedata.ModuleByCode(code)
			return ok
		}),
		tablePowerPlants: plants.count(tablePowerPlants, func(code string) bool {
			_, ok := gamedata.StockPowerCapacity(code)
			return ok
		}),
		tableDrives: drives.count(tableDrives, func(code string) bool {
			_, ok := gamedata.FrameShiftDriveByCode(code)
			return ok
		}),
		tableBoosters: boosters.count(tableBoosters, func(code string) bool {
			_, ok := gamedata.GuardianFSDBoosterByCode(code)
			return ok
		}),
		tableStarClasses: stars.count(tableStarClasses, func(code string) bool {
			_, ok := gamedata.StarClassOf(code)
			return ok
		}),
		tableEngineers: engineers.count(tableEngineers, func(code string) bool {
			id, err := strconv.ParseUint(code, 10, 64)
			if err != nil {
				return false
			}
			_, ok := gamedata.EngineerByID(commander.EngineerID(id))
			return ok
		}),
		tableBlueprints: blueprints.count(tableBlueprints, knownBlueprint),
		tableEffects: effects.count(tableEffects, func(code string) bool {
			_, ok := gamedata.EffectBySymbol(code)
			return ok
		}),
		tableRanks: ranks.count(tableRanks, knownRank),
		tableLegal: legal.count(tableLegal, listedLegalState),
		tableMaterialNames: names.count(tableMaterialNames, func(code string) bool {
			m, _ := gamedata.MaterialBySymbol(code)
			for name := range displayNames[code] {
				if name != m.Name {
					return false
				}
			}
			return true
		}),
		tableSignalTypes: signalTypes.count(tableSignalTypes, commander.SignalTypeListed),
	}
	return r, nil
}

// moduleCodes adds the module codes an event names in slots that are not
// cosmetic, and in storage, to modules, and the stock power plants a loadout
// fits to plants.
func moduleCodes(e commander.Event, modules, plants codeSet) {
	inSlot := func(slot string, codes ...string) {
		if gamedata.SlotKindOf(slot) == gamedata.SlotCosmetic {
			return
		}
		for _, code := range codes {
			modules.add(code)
		}
	}
	switch e := e.(type) {
	case commander.ShipSeen:
		for _, m := range e.Modules.Value {
			inSlot(m.Slot, m.Item)
			if gamedata.Normalize(m.Slot) == "powerplant" && !statesCapacity(m.Engineering) {
				plants.add(m.Item)
			}
		}
	case commander.ModuleEngineered:
		inSlot(e.Slot, e.Module)
	case commander.ModuleBought:
		inSlot(e.Slot, e.BuyItem, e.SellItem.Value, e.StoredItem.Value)
	case commander.ModuleSold:
		inSlot(e.Slot, e.SellItem.Value)
	case commander.ModulesSwapped:
		inSlot(e.FromSlot, e.FromItem.Value)
		inSlot(e.ToSlot, e.ToItem.Value)
	case commander.ModuleStored:
		inSlot(e.Slot, e.StoredItem, e.ReplacementItem.Value)
	case commander.ModulesStored:
		for _, it := range e.Items {
			inSlot(it.Slot, it.Name)
		}
	case commander.ModuleRetrieved:
		inSlot(e.Slot, e.RetrievedItem, e.SwapOutItem.Value)
	case commander.StoredModulesListed:
		for _, it := range e.Items {
			modules.add(it.Name)
		}
	case commander.StoredModuleSold:
		modules.add(e.SellItem)
	case commander.StoredModuleFetched:
		modules.add(e.StoredItem)
	case commander.ModuleBoughtIntoStorage:
		modules.add(e.BuyItem)
	}
}

// fittedOfKind adds the code of every module a loadout fits that the module
// table says is of a kind to codes.
func fittedOfKind(e commander.Event, kind gamedata.ModuleGroup, codes codeSet) {
	line, ok := e.(commander.ShipSeen)
	if !ok {
		return
	}
	for _, m := range line.Modules.Value {
		if k, ok := gamedata.ModuleByCode(m.Item); ok && k.Group == kind {
			codes.add(m.Item)
		}
	}
}

// materialSymbols adds the symbol of every material an event lists, adds or
// spends to materials.
func materialSymbols(e commander.Event, materials codeSet) {
	var amounts []commander.MaterialAmount
	switch e := e.(type) {
	case commander.MaterialsListed:
		amounts = e.Materials
	case commander.MaterialsChanged:
		amounts = e.Changes
	}
	for _, m := range amounts {
		materials.add(m.Name)
	}
}

// engineerIDs adds the id of every engineer an event names to engineers:
// those of a list of progress, of a line of progress with one engineer, of a
// roll, and of the engineered modules of a loadout.
func engineerIDs(e commander.Event, engineers codeSet) {
	add := func(id commander.EngineerID) { engineers.add(strconv.FormatUint(uint64(id), 10)) }
	switch e := e.(type) {
	case commander.EngineersListed:
		for _, r := range e.Engineers {
			add(r.ID)
		}
	case commander.EngineerUpdated:
		add(e.ID)
	case commander.ModuleEngineered:
		if e.Engineering.EngineerID.Given {
			add(e.Engineering.EngineerID.Value)
		}
	case commander.ShipSeen:
		for _, m := range e.Modules.Value {
			if id := m.Engineering.Value.EngineerID; m.Engineering.Given && id.Given {
				add(id.Value)
			}
		}
	}
}

// blueprintCode is the code of a blueprint a line names: the id in base 10,
// a slash and the name, or the name alone when the line gives no id.
func blueprintCode(e commander.Engineering) string {
	if !e.BlueprintID.Given {
		return e.BlueprintName.Value
	}
	return strconv.FormatUint(uint64(e.BlueprintID.Value), 10) + blueprintCodeSeparator + e.BlueprintName.Value
}

// blueprintCodeSeparator parts the id and the name in a blueprint's code.
const blueprintCodeSeparator = "/"

// knownBlueprint reports whether gamedata.BlueprintByJournal finds the
// blueprint a code of blueprintCode names.
func knownBlueprint(code string) bool {
	var id uint64
	name := code
	if before, after, ok := strings.Cut(code, blueprintCodeSeparator); ok {
		n, err := strconv.ParseUint(before, 10, 64)
		if err != nil {
			return false
		}
		id, name = n, after
	}
	_, ok := gamedata.BlueprintByJournal(gamedata.BlueprintID(id), name)
	return ok
}

// engineeringCodes adds the blueprint and the experimental effect of every
// roll and of every engineered module of a loadout to blueprints and
// effects.
func engineeringCodes(e commander.Event, blueprints, effects codeSet) {
	add := func(en commander.Engineering) {
		if en.BlueprintID.Given || en.BlueprintName.Value != "" {
			blueprints.add(blueprintCode(en))
		}
		effects.add(en.ExperimentalEffect.Value)
	}
	switch e := e.(type) {
	case commander.ModuleEngineered:
		add(e.Engineering)
		effects.add(e.ApplyExperimentalEffect.Value)
	case commander.ShipSeen:
		for _, m := range e.Modules.Value {
			if m.Engineering.Given {
				add(m.Engineering.Value)
			}
		}
	}
}

// rankCodeSeparator parts the ladder and the number in a rank's code.
const rankCodeSeparator = "/"

// rankCodes adds the code of every rank a rank list or a promotion gives to
// ranks.
func rankCodes(e commander.Event, ranks codeSet) {
	var given map[commander.Ladder]int
	switch e := e.(type) {
	case commander.RanksListed:
		given = e.Ranks
	case commander.Promoted:
		given = e.Ranks
	}
	for l, n := range given {
		ranks.add(string(l) + rankCodeSeparator + strconv.Itoa(n))
	}
}

// knownRank reports whether the rank names table holds the rank a code of
// rankCodes names.
func knownRank(code string) bool {
	ladder, number, ok := strings.Cut(code, rankCodeSeparator)
	n, err := strconv.Atoi(number)
	if !ok || err != nil {
		return false
	}
	_, known := gamedata.RankName(ladder, n)
	return known
}

// legalStateOf adds the legal state of a Status.json to legal, as the game
// wrote it: not in normal form, so that a word the list lacks is printed as
// written. A file that is absent or not ready, and a word that is empty or
// only spaces, add nothing: the server holds none of them as a legal state.
func legalStateOf(f commander.SideFile[commander.Status], legal codeSet) {
	if f.State != commander.SidePresent || !f.Value.HasLegalState || strings.TrimSpace(f.Value.LegalState) == "" {
		return
	}
	legal[f.Value.LegalState] = true
}

// listedLegalState reports whether a word is one of
// commander.AllLegalStateWords, compared without regard to case, as the
// server compares it.
func listedLegalState(word string) bool {
	return slices.ContainsFunc(commander.AllLegalStateWords(), func(w string) bool { return strings.EqualFold(w, word) })
}

// signalTypeOf adds the type of a signal line to signalTypes, as the game
// wrote it: not in normal form, as the server compares it as written, so
// that a word the list lacks is printed as written. A line with no type adds
// nothing: the reader gives none for a type that is empty or only spaces.
func signalTypeOf(e commander.Event, signalTypes codeSet) {
	if s, ok := e.(commander.SignalDiscovered); ok && s.Type.Given {
		signalTypes[s.Type.Value] = true
	}
}

// statesCapacity reports whether a module's engineering states its power
// capacity among its modified values.
func statesCapacity(e commander.Opt[commander.Engineering]) bool {
	return slices.ContainsFunc(e.Value.Modifiers.Value, func(m commander.Modifier) bool {
		return m.Label == powerCapacityLabel && m.Value.Given
	})
}

// starClassesOf adds every StarClass a raw journal file writes to stars. A
// line that does not parse is skipped: TestLiveRead counts those.
func starClassesOf(data []byte, stars codeSet) {
	data = bytes.TrimPrefix(data, byteOrderMark)
	key := []byte(`"` + starClassKey + `"`)
	for line := range bytes.SplitSeq(data, []byte("\n")) {
		if !bytes.Contains(line, key) {
			continue
		}
		var fields map[string]json.RawMessage
		if json.Unmarshal(bytes.TrimSpace(line), &fields) != nil {
			continue
		}
		stars.add(stringOf(fields[starClassKey]))
	}
}

// materialNamesOf adds the display name of every material a full list of
// materials in a raw journal file names with one to names, by the
// material's symbol in normal form. A line that does not parse is skipped:
// TestLiveRead counts those. A display name that is empty or only spaces is
// none.
func materialNamesOf(data []byte, names map[string]map[string]bool) {
	data = bytes.TrimPrefix(data, byteOrderMark)
	key := []byte(`"` + materialsEvent + `"`)
	for line := range bytes.SplitSeq(data, []byte("\n")) {
		if !bytes.Contains(line, key) {
			continue
		}
		var fields map[string]json.RawMessage
		if json.Unmarshal(bytes.TrimSpace(line), &fields) != nil || stringOf(fields["event"]) != materialsEvent {
			continue
		}
		for _, list := range materialListKeys {
			var items []map[string]json.RawMessage
			if json.Unmarshal(fields[list], &items) != nil {
				continue
			}
			for _, it := range items {
				symbol := gamedata.Normalize(stringOf(it["Name"]))
				name := stringOf(it["Name_Localised"])
				if symbol == "" || strings.TrimSpace(name) == "" {
					continue
				}
				if names[symbol] == nil {
					names[symbol] = map[string]bool{}
				}
				names[symbol][name] = true
			}
		}
	}
}

// givenDisplayTexts counts the display texts an event the reader gave holds,
// at the places of the four twins.
func givenDisplayTexts(e commander.Event, c *displayTextCount) {
	count := func(n *int, text commander.Opt[string]) {
		if text.Given {
			*n++
		}
	}
	stakes := func(p commander.Politics) {
		for _, cf := range p.Conflicts {
			count(&c.StakeGiven, cf.Faction1.StakeText)
			count(&c.StakeGiven, cf.Faction2.StakeText)
		}
	}
	values := func(e commander.Engineering) {
		for _, m := range e.Modifiers.Value {
			count(&c.ValueGiven, m.ValueStrText)
		}
	}
	switch e := e.(type) {
	case commander.Docked:
		count(&c.StationGiven, e.StationText)
	case commander.Undocked:
		count(&c.StationGiven, e.StationText)
	case commander.Located:
		count(&c.StationGiven, e.StationText)
		stakes(e.Politics)
	case commander.Jumped:
		stakes(e.Politics)
	case commander.CarrierJumped:
		stakes(e.Politics)
	case commander.LoginListsArrived:
		l := e.Missions.Value
		for _, m := range slices.Concat(l.Active, l.Failed, l.Complete) {
			count(&c.MissionGiven, m.Title)
		}
	case commander.ShipSeen:
		for _, m := range e.Modules.Value {
			values(m.Engineering.Value)
		}
	case commander.ModuleEngineered:
		values(e.Engineering)
	}
}

// rawDisplayTexts counts, in a raw journal file, with no decoder of journal,
// the twins at the places of the four display texts that hold a text that is
// not empty or only spaces. It reads the lines wholeRawLines gives: as the
// reader does, only whole lines, so a last line still being written is not
// counted. A line that does not parse is skipped: TestLiveRead counts those.
func rawDisplayTexts(data []byte, c *displayTextCount) {
	type object = map[string]json.RawMessage
	holdsText := func(raw json.RawMessage) bool { return strings.TrimSpace(stringOf(raw)) != "" }
	list := func(raw json.RawMessage) []object {
		var items []object
		if json.Unmarshal(raw, &items) != nil {
			return nil
		}
		return items
	}
	values := func(modifiers json.RawMessage) {
		for _, m := range list(modifiers) {
			if holdsText(m["ValueStr_Localised"]) {
				c.ValueRaw++
			}
		}
	}
	for _, line := range wholeRawLines(data) {
		if !bytes.Contains(line, []byte("_Localised")) {
			continue
		}
		var fields object
		if json.Unmarshal(line, &fields) != nil {
			continue
		}
		event := stringOf(fields["event"])
		switch event {
		case "Docked", "Undocked", "Location":
			if holdsText(fields["StationName_Localised"]) {
				c.StationRaw++
			}
		case "Missions":
			for _, key := range []string{"Active", "Failed", "Complete"} {
				for _, m := range list(fields[key]) {
					if holdsText(m["Name_Localised"]) {
						c.MissionRaw++
					}
				}
			}
		case "Loadout":
			for _, m := range list(fields["Modules"]) {
				var e object
				if json.Unmarshal(m["Engineering"], &e) == nil {
					values(e["Modifiers"])
				}
			}
		case "EngineerCraft":
			values(fields["Modifiers"])
		}
		switch event {
		case "Location", "FSDJump", "CarrierJump":
			for _, cf := range list(fields["Conflicts"]) {
				for _, side := range []string{"Faction1", "Faction2"} {
					var s object
					if json.Unmarshal(cf[side], &s) == nil && holdsText(s["Stake_Localised"]) {
						c.StakeRaw++
					}
				}
			}
		}
	}
}

// TestLiveSymbols runs the symbol check over the real journal folder, with
// one subtest for each table. Each subtest logs its line and passes when
// its table lacks no code seen; when it lacks some, it also prints each, one
// on a line, and nothing else. The materials, modules, frame_shift_drives,
// engineers, blueprints, experimental_effects, ranks and material_names subtests also need one of
// their kind to have been seen; legal_states passes with nothing seen, when
// there is no Status.json or it holds no legal state, signal_types with no
// signal line, and guardian_fsd_boosters with no booster fitted. The check needs every
// journal file to be read and every line to be decoded, or it could miss a
// code. It also logs the line of the display texts, which no subtest
// asserts.
func TestLiveSymbols(t *testing.T) {
	dir := journalFolder(t)
	r, err := checkSymbols(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	if r.Unreadable > 0 {
		t.Errorf("%d journal files could not be read", r.Unreadable)
	}
	if r.Dropped > 0 {
		t.Errorf("%d lines could not be decoded", r.Dropped)
	}
	t.Log(r.DisplayTexts) // reported, never asserted
	for _, table := range symbolTables {
		t.Run(table, func(t *testing.T) {
			c := r.Tables[table]
			t.Log(c)
			for _, code := range c.Unknown {
				t.Log(code)
			}
			if len(c.Unknown) > 0 {
				t.Errorf("%d codes seen in the journals are not in the %s table", len(c.Unknown), table)
			}
			if slices.Contains([]string{tableModules, tableDrives, tableMaterials, tableEngineers, tableBlueprints, tableEffects, tableRanks, tableMaterialNames}, table) && c.Seen == 0 {
				t.Errorf("nothing of the %s table was seen, so the table was not tested", table)
			}
		})
	}
}
