package livecheck

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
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
//   - modules: the code of every module in a slot that is not cosmetic, on
//     every Loadout line and every module line: the code a roll names, and
//     each code a purchase, sale, swap, store or retrieval names, the empty
//     slot of a swap aside. It reads them through journal's decoders, so
//     that it sees what the server sees.
//   - power_plants: the code of every power plant fitted on a Loadout line
//     whose engineering states no PowerCapacity: the plants whose capacity
//     the server takes from the table.
//   - star_classes: every StarClass of a journal line, read from the raw
//     lines by its key, as no decoder reads the lines that hold it, and every
//     star class of NavRoute.json.
//
// It is the one check allowed to print a value: a game code its table
// lacks, one on a line, and nothing else of the line it stood on (approved
// by the owner on 2026-12-05, docs/decisions.md).

// The tables the check covers, in the order it reports them.
const (
	tableModules     = "modules"
	tablePowerPlants = "power_plants"
	tableStarClasses = "star_classes"
)

// symbolTables are the tables, in report order.
var symbolTables = []string{tableModules, tablePowerPlants, tableStarClasses}

// powerCapacityLabel is the label of a modified value that states a power
// plant's capacity.
const powerCapacityLabel = "PowerCapacity"

// starClassKey is the key under which a journal line writes a star class.
const starClassKey = "StarClass"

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
	Tables     map[string]symbolCount // by table name, one for each of symbolTables
	Unreadable int                    // journal files that could not be read raw
	Dropped    int                    // lines journal could not decode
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
// through journal and raw, and its NavRoute.json through journal. Its error
// is journal's or the folder listing's; word it with folderFailure.
func checkSymbols(ctx context.Context, dir string) (symbolReading, error) {
	batches, err := readFolder(ctx, dir)
	if err != nil {
		return symbolReading{}, err
	}
	files, unreadable, err := rawJournals(dir)
	if err != nil {
		return symbolReading{}, err
	}
	route, err := journal.New(journal.Options{Dir: dir}).Route(ctx)
	if err != nil {
		return symbolReading{}, err
	}

	modules, plants, stars := codeSet{}, codeSet{}, codeSet{}
	r := symbolReading{Unreadable: unreadable}
	for _, b := range batches {
		r.Dropped += b.Dropped
		for _, e := range b.Events {
			moduleCodes(e, modules, plants)
		}
	}
	for _, data := range files {
		starClassesOf(data, stars)
	}
	for _, s := range route.Value.Stops {
		stars.add(s.StarClass)
	}

	r.Tables = map[string]symbolCount{
		tableModules: modules.count(tableModules, func(code string) bool {
			_, ok := gamedata.ModuleByCode(code)
			return ok
		}),
		tablePowerPlants: plants.count(tablePowerPlants, func(code string) bool {
			_, ok := gamedata.StockPowerCapacity(code)
			return ok
		}),
		tableStarClasses: stars.count(tableStarClasses, func(code string) bool {
			_, ok := gamedata.StarClassOf(code)
			return ok
		}),
	}
	return r, nil
}

// moduleCodes adds the module codes an event names in slots that are not
// cosmetic to modules, and the stock power plants a loadout fits to plants.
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

// TestLiveSymbols runs the symbol check over the real journal folder, with
// one subtest for each table. Each subtest logs its line and passes when
// its table lacks no code seen; when it lacks some, it also prints each, one
// on a line, and nothing else. The modules subtest also needs a module to
// have been seen. The check needs every journal file to be read and every
// line to be decoded, or it could miss a code.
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
			if table == tableModules && c.Seen == 0 {
				t.Error("no module was seen, so the table was not tested")
			}
		})
	}
}
