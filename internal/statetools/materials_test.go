package statetools_test

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The name of the tool, as a client calls it.
const materials = "materials"

// The made-up times of a materials view.
var (
	materialsListedAt = fixedNow.Add(-2 * time.Hour)
	materialChangedAt = fixedNow.Add(-10 * time.Minute)
)

// holding is what the player holds of the material sym, as a view of the
// Tracker gives it: what the table says of it, and its cap and room when it
// has one.
func holding(sym string, count int) commander.MaterialHolding {
	h := commander.MaterialHolding{Symbol: sym, Count: count, At: materialChangedAt}
	h.Material, h.InTable = gamedata.MaterialBySymbol(sym)
	if !h.InTable {
		h.Material = gamedata.Material{Symbol: sym}
	}
	if limit, ok := gamedata.MaterialCap(h.Material); ok {
		h.Cap, h.Room, h.AtCap = commander.Some(limit), commander.Some(limit-count), count >= limit
	}
	return h
}

// materialsView is a view of the player's materials, with made-up counts, in
// commander's order: Iron at its cap, Arsenic below it, Nickel held at zero,
// two grade 5 encoded materials and one grade 5 manufactured, a material
// whose row is in doubt, and one no table holds.
func materialsView() commander.MaterialsView {
	return commander.MaterialsView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 30, FilesWalked: 1}},
		Materials: commander.Materials{
			Known: commander.KnownYes, ListedAt: materialsListedAt, ChangesSinceList: 2,
			Held: []commander.MaterialHolding{
				holding("iron", 300),
				holding("nickel", 0),
				holding("arsenic", 103),
				holding("tg_abrasion02", 5),
				holding("militarygradealloys", 4),
				holding("adaptiveencryptors", 7),
				holding("dataminedwake", 2),
				holding("madeupmaterial", 9),
			},
		},
	}
}

// symbolsOf returns the symbol of every row of an answer's materials.
func symbolsOf(t *testing.T, got map[string]any) []any {
	t.Helper()
	return fieldsOf(rowsOf(t, got, "materials"), "symbol")
}

// TestMaterialsBuildsOutput checks that materials maps a view to the answer
// it specifies, for each filter alone and together.
func TestMaterialsBuildsOutput(t *testing.T) {
	t.Run("no_arguments", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{materials: materialsView()}, materials, map[string]any{})
		if got["list_as_of"] != timestamp(materialsListedAt) || got["changes_since_list"] != 2.0 {
			t.Errorf("list_as_of, changes_since_list = %v, %v; want %s, 2", got["list_as_of"], got["changes_since_list"], timestamp(materialsListedAt))
		}
		// Every material held at least one of, in commander's order; Nickel,
		// at zero, is left out.
		want := []any{"iron", "arsenic", "tg_abrasion02", "militarygradealloys", "adaptiveencryptors", "dataminedwake", "madeupmaterial"}
		if s := symbolsOf(t, got); !reflect.DeepEqual(s, want) {
			t.Errorf("symbols = %v, want %v", s, want)
		}
		if got["total_kinds"] != 7.0 {
			t.Errorf("total_kinds = %v, want 7", got["total_kinds"])
		}
		arsenic := rowWith(t, rowsOf(t, got, "materials"), "symbol", "arsenic")
		want2 := map[string]any{
			"name": "Arsenic", "symbol": "arsenic", "category": "raw", "grade": 2.0, "count": 103.0,
			"cap": 250.0, "room": 147.0, "at_cap": false, "tradeable": true,
		}
		if !reflect.DeepEqual(arsenic, want2) {
			t.Errorf("Arsenic's row = %v, want %v", arsenic, want2)
		}
		if nk := notKnownEntries(t, got); len(nk) != 0 {
			t.Errorf("not_known = %v, want none", nk)
		}
	})

	t.Run("names", func(t *testing.T) {
		// Loosely, by name and by symbol, in the order given, each once.
		_, got := answerTo(t, &fakeTracker{materials: materialsView()}, materials,
			map[string]any{"names": []string{"datamined wake exceptions", "ARSENIC", "arsenic"}})
		if s := symbolsOf(t, got); !reflect.DeepEqual(s, []any{"dataminedwake", "arsenic"}) {
			t.Errorf("symbols = %v, want dataminedwake and arsenic", s)
		}
		if got["total_kinds"] != 2.0 {
			t.Errorf("total_kinds = %v, want 2", got["total_kinds"])
		}
	})

	t.Run("named_material_at_zero", func(t *testing.T) {
		// Nickel was listed at zero; Carbon no line named.
		_, got := answerTo(t, &fakeTracker{materials: materialsView()}, materials, map[string]any{"names": []string{"Nickel", "Carbon"}})
		rows := rowsOf(t, got, "materials")
		if len(rows) != 2 {
			t.Fatalf("rows = %v, want Nickel and Carbon", rows)
		}
		for i, sym := range []string{"nickel", "carbon"} {
			if rows[i]["symbol"] != sym || rows[i]["count"] != 0.0 || rows[i]["room"] != 300.0 || rows[i]["at_cap"] != false {
				t.Errorf("row %d = %v, want %s at 0 with room 300", i, rows[i], sym)
			}
		}
	})

	t.Run("category", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{materials: materialsView()}, materials, map[string]any{"category": "encoded"})
		if s := symbolsOf(t, got); !reflect.DeepEqual(s, []any{"adaptiveencryptors", "dataminedwake"}) {
			t.Errorf("symbols = %v, want the two encoded materials", s)
		}
	})

	t.Run("grade", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{materials: materialsView()}, materials, map[string]any{"grade": 5})
		if s := symbolsOf(t, got); !reflect.DeepEqual(s, []any{"militarygradealloys", "adaptiveencryptors", "dataminedwake"}) {
			t.Errorf("symbols = %v, want the three of grade 5", s)
		}
	})

	t.Run("at_cap_only", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{materials: materialsView()}, materials, map[string]any{"at_cap_only": true})
		rows := rowsOf(t, got, "materials")
		if len(rows) != 1 || rows[0]["symbol"] != "iron" || rows[0]["count"] != 300.0 || rows[0]["room"] != 0.0 || rows[0]["at_cap"] != true {
			t.Errorf("rows = %v, want Iron alone, at 300 with no room", rows)
		}
	})

	t.Run("category_and_grade", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{materials: materialsView()}, materials, map[string]any{"category": "manufactured", "grade": 5})
		if s := symbolsOf(t, got); !reflect.DeepEqual(s, []any{"militarygradealloys"}) {
			t.Errorf("symbols = %v, want militarygradealloys", s)
		}
		// Named, and filtered: a name the filters leave out is not listed.
		_, got = answerTo(t, &fakeTracker{materials: materialsView()}, materials,
			map[string]any{"names": []string{"Arsenic", "Military Grade Alloys"}, "category": "manufactured", "grade": 5})
		if s := symbolsOf(t, got); !reflect.DeepEqual(s, []any{"militarygradealloys"}) {
			t.Errorf("named and filtered, symbols = %v, want militarygradealloys", s)
		}
	})

	t.Run("row_in_doubt", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{materials: materialsView()}, materials, map[string]any{"names": []string{"Phasing Membrane Residue"}})
		row := rowWith(t, rowsOf(t, got, "materials"), "symbol", "tg_abrasion02")
		m, _ := gamedata.MaterialBySymbol("tg_abrasion02")
		if row["unsure"] != m.Unsure || m.Unsure == "" {
			t.Errorf("unsure = %v, want the table's reason %q", row["unsure"], m.Unsure)
		}
		for _, field := range []string{"cap", "room", "at_cap"} {
			if _, ok := row[field]; ok {
				t.Errorf("a row in doubt has %s: %v", field, row)
			}
		}
		if row["count"] != 5.0 || row["name"] != "Phasing Membrane Residue" {
			t.Errorf("row = %v, want its name and count", row)
		}
		if w := warningsOf(t, got); len(w) != 1 || !strings.Contains(w[0], "in doubt") || !strings.Contains(w[0], m.Unsure) {
			t.Errorf("warnings = %q, want the one that the row is in doubt, with its reason", w)
		}

		// The warning is given only when an answer shows the row.
		_, other := answerTo(t, &fakeTracker{materials: materialsView()}, materials, map[string]any{"names": []string{"Arsenic"}})
		if w := warningsOf(t, other); len(w) != 0 {
			t.Errorf("an answer without the row has warnings %q", w)
		}
	})

	t.Run("material_in_no_table", func(t *testing.T) {
		v := materialsView()
		v.Warnings = []commander.Warning{{Kind: commander.WarnLoginArriving}}
		_, got := answerTo(t, &fakeTracker{materials: v}, materials, map[string]any{})
		row := rowWith(t, rowsOf(t, got, "materials"), "symbol", "madeupmaterial")
		if !reflect.DeepEqual(row, map[string]any{"symbol": "madeupmaterial", "count": 9.0}) {
			t.Errorf("row = %v, want its symbol and count alone", row)
		}
		w := warningsOf(t, got)
		if len(w) != 3 || !strings.Contains(w[0], "login is still arriving") || !strings.Contains(w[1], "1 material has a symbol") {
			t.Errorf("warnings = %q, want the view's, then the one of a material in no table, then the one of the row in doubt", w)
		}
		if !reflect.DeepEqual(v.Warnings, []commander.Warning{{Kind: commander.WarnLoginArriving}}) {
			t.Errorf("the view's warnings were changed: %v", v.Warnings)
		}

		// A filter on category or grade leaves it out: it has neither.
		_, filtered := answerTo(t, &fakeTracker{materials: v}, materials, map[string]any{"grade": 1})
		if s := symbolsOf(t, filtered); !reflect.DeepEqual(s, []any{"iron"}) {
			t.Errorf("symbols of grade 1 = %v, want iron alone", s)
		}
	})

	t.Run("materials_not_known", func(t *testing.T) {
		v := materialsView()
		v.Materials = commander.Materials{Known: commander.NotWrittenYet}
		_, got := answerTo(t, &fakeTracker{materials: v}, materials, map[string]any{"names": []string{"Arsenic"}})
		if rows := rowsOf(t, got, "materials"); len(rows) != 0 || got["total_kinds"] != 0.0 {
			t.Errorf("rows, total_kinds = %v, %v; want none", rows, got["total_kinds"])
		}
		for _, field := range []string{"list_as_of", "changes_since_list"} {
			if _, ok := got[field]; ok {
				t.Errorf("the answer has %s, and the materials are not known", field)
			}
		}
		if e := notKnownEntry(t, got, "materials"); !strings.Contains(e["how_to_get_it"].(string), "login") {
			t.Errorf("the materials' entry = %v, want what makes the game write them", e)
		}
	})
}

// TestMaterialsUnknownName checks that a name that matches no material of
// the table and no row of the player's materials gets the closest names
// back, in an error result.
func TestMaterialsUnknownName(t *testing.T) {
	fake := &fakeTracker{materials: materialsView()}
	text := errorTextOf(t, fake, materials, map[string]any{"names": []string{"Arsenic", "Arsenik"}})
	for _, want := range []string{`"Arsenik"`, "closest names", `"Arsenic"`} {
		if !strings.Contains(text, want) {
			t.Errorf("the error lacks %q: %s", want, text)
		}
	}

	t.Run("nothing_close", func(t *testing.T) {
		text := errorTextOf(t, &fakeTracker{materials: materialsView()}, materials, map[string]any{"names": []string{"qqqqqqqqqqqqqqqqqqqq"}})
		if !strings.Contains(text, `No material is named "qqqqqqqqqqqqqqqqqqqq"`) || !strings.Contains(text, "without names") {
			t.Errorf("the error = %q, want one that names it and says to call without names", text)
		}
	})

	t.Run("materials_not_known", func(t *testing.T) {
		// A symbol no table holds cannot be checked against rows that are
		// not known.
		v := materialsView()
		v.Materials = commander.Materials{Known: commander.NotWrittenYet}
		text := errorTextOf(t, &fakeTracker{materials: v}, materials, map[string]any{"names": []string{"madeupmaterial"}})
		if !strings.Contains(text, `No material is named "madeupmaterial"`) {
			t.Errorf("the error = %q, want one that names madeupmaterial", text)
		}
	})
}

// TestMaterialsNamesSymbolNotInTable checks that a material the table does
// not know, which an answer shows by its symbol alone, can be named by that
// symbol, in any of the journal's forms, beside a material the table knows.
func TestMaterialsNamesSymbolNotInTable(t *testing.T) {
	for _, name := range []string{"madeupmaterial", "MadeUpMaterial", "$madeupmaterial_name;"} {
		t.Run(name, func(t *testing.T) {
			_, got := answerTo(t, &fakeTracker{materials: materialsView()}, materials,
				map[string]any{"names": []string{name, "Arsenic", "madeupmaterial"}})
			rows := rowsOf(t, got, "materials")
			if len(rows) != 2 || !reflect.DeepEqual(rows[0], map[string]any{"symbol": "madeupmaterial", "count": 9.0}) || rows[1]["symbol"] != "arsenic" {
				t.Errorf("rows = %v, want madeupmaterial by its symbol and count alone, then arsenic", rows)
			}
			if w := warningsOf(t, got); len(w) != 1 || !strings.Contains(w[0], "1 material has a symbol") {
				t.Errorf("warnings = %q, want the one of a material in no table", w)
			}
		})
	}
}

// schemaOfMaterials checks the schema of materials: each limit, list and
// default from commander or gamedata, and that the schema refuses what it
// limits before the tracker is asked.
func schemaOfMaterials(t *testing.T) {
	fake := &fakeTracker{materials: materialsView()}
	cs, _ := connect(t, fake)
	props := viewOf(t, listedTool(t, cs, materials).InputSchema).Properties

	names := props["names"]
	if names.MaxItems == nil || *names.MaxItems != commander.MaxNamedMaterials || names.Items == nil || names.Items.Type != "string" {
		t.Errorf("names maxItems, items = %v, %+v; want %d strings", names.MaxItems, names.Items, commander.MaxNamedMaterials)
	}
	var categories []any
	for _, c := range gamedata.AllMaterialCategories() {
		categories = append(categories, string(c))
	}
	if !reflect.DeepEqual(props["category"].Enum, categories) {
		t.Errorf("category enum = %v, want %v", props["category"].Enum, categories)
	}
	grade := props["grade"]
	if grade.Minimum == nil || *grade.Minimum != gamedata.MinMaterialGrade || grade.Maximum == nil || *grade.Maximum != gamedata.MaxMaterialGrade {
		t.Errorf("grade minimum, maximum = %v, %v; want %d, %d", grade.Minimum, grade.Maximum, gamedata.MinMaterialGrade, gamedata.MaxMaterialGrade)
	}
	if props["at_cap_only"].Default != false {
		t.Errorf("at_cap_only default = %v, want false", props["at_cap_only"].Default)
	}
	if len(props) != 4 {
		t.Errorf("the schema has %d properties, want names, category, grade and at_cap_only", len(props))
	}

	var tooMany []string
	for i := range commander.MaxNamedMaterials + 1 {
		tooMany = append(tooMany, fmt.Sprintf("Material %d", i))
	}
	for _, args := range []map[string]any{
		{"names": tooMany}, {"category": "Raw"}, {"category": "elements"},
		{"grade": gamedata.MinMaterialGrade - 1}, {"grade": gamedata.MaxMaterialGrade + 1}, {"at_cap_only": "yes"},
	} {
		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: materials, Arguments: args})
		if err == nil && !res.IsError {
			t.Errorf("the call %v was accepted", args)
		}
	}
	if fake.calls != 0 {
		t.Errorf("the tracker was asked %d times, want none", fake.calls)
	}
}

// largestMaterials is every material in the table, each with a name of 60
// characters and a reason in doubt of 200, the largest counts, and every
// warning.
func largestMaterials(t *testing.T) {
	v := materialsView()
	v.Materials.Held = nil
	for _, m := range gamedata.AllMaterials() {
		h := holding(m.Symbol, 99)
		h.Material.Name = longText(60)
		if h.Material.Unsure != "" {
			h.Material.Unsure = longText(200)
		}
		v.Materials.Held = append(v.Materials.Held, h)
	}
	v.Materials.ChangesSinceList = 999999999
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	text, got := answerTo(t, &fakeTracker{materials: v}, materials, map[string]any{})
	if n := len(rowsOf(t, got, "materials")); n != len(gamedata.AllMaterials()) {
		t.Fatalf("the answer lists %d materials, want every one of the table's %d", n, len(gamedata.AllMaterials()))
	}
	fitsBudget(t, text)
}

// materialsFields are the property paths materials may answer with.
var materialsFields = append([]string{
	"list_as_of", "changes_since_list", "total_kinds", "left_out_not_known",
	"materials", "materials[]", "materials[].name", "materials[].symbol", "materials[].category", "materials[].grade",
	"materials[].count", "materials[].cap", "materials[].room", "materials[].at_cap", "materials[].tradeable", "materials[].unsure",
}, envelopeFields...)

// onlyListedMaterials is onlyListedShipLoadout for materials: a material
// whose every text is a marker, and none of what the table says that the
// answer does not show.
func onlyListedMaterials(t *testing.T) {
	v := materialsView()
	v.Materials.Held = []commander.MaterialHolding{{
		Symbol: "M-symbol", InTable: true, Count: 9901, At: materialChangedAt,
		Material: gamedata.Material{
			Symbol: "M-tablesymbol", Name: "M-name", Category: "M-category", Grade: 3,
			TraderGroup: "M-tradergroup", Unsure: "M-unsure",
		},
		Cap: commander.Some(9902), Room: commander.Some(9903),
	}}
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	requireEveryStringMarked(t, reflect.ValueOf(v), "MaterialsView")

	text, got := answerTo(t, &fakeTracker{materials: v}, materials, map[string]any{})
	// The row in doubt gives a warning that names its symbol and repeats its
	// reason: those two markers are in the warnings too, and the rest of the
	// answer is checked without them.
	ws := warningsOf(t, got)
	if !slices.ContainsFunc(ws, func(w string) bool { return strings.Contains(w, "M-symbol") && strings.Contains(w, "M-unsure") }) {
		t.Errorf("no warning names the row in doubt with its reason: %q", ws)
	}
	rest := maps.Clone(got)
	rest["warnings"] = []any{}
	onlyListed(t, text, rest, materialsFields, map[string]string{
		"M-symbol": "materials[].symbol", "M-name": "materials[].name", "M-category": "materials[].category",
		"M-unsure": "materials[].unsure",
	})
	for _, hidden := range []string{"M-tablesymbol", "M-tradergroup"} {
		if strings.Contains(text, hidden) {
			t.Errorf("the answer holds %s, which no field shows", hidden)
		}
	}

	// A material whose cap is not known, asked for at its cap: the count of
	// those left out is given, and nothing of them.
	v.Materials.Held = slices.Clone(v.Materials.Held)
	v.Materials.Held[0].Cap, v.Materials.Held[0].Room = commander.Opt[int]{}, commander.Opt[int]{}
	text, got = answerTo(t, &fakeTracker{materials: v}, materials, map[string]any{"at_cap_only": true})
	onlyListed(t, text, got, materialsFields, nil)
	if got["left_out_not_known"] != 1.0 || strings.Contains(text, "M-symbol") {
		t.Errorf("left_out_not_known = %v; want 1, and nothing of the material: %s", got["left_out_not_known"], text)
	}
}

// TestMaterialsLeftOutNotKnown checks left_out_not_known: the materials no
// filter rules out on a value the server knows and at least one filter cannot
// judge, given only above 0.
func TestMaterialsLeftOutNotKnown(t *testing.T) {
	const data, otherData = "tg_shipflightdata", "tg_interdictiondata"
	for _, sym := range []string{data, otherData} {
		if m := mustMaterial(t, sym); m.Unsure == "" || m.Category != gamedata.CategoryEncoded || m.Grade != 3 {
			t.Fatalf("%s is %+v, want an encoded material of grade 3 in doubt", sym, m)
		}
	}
	v := materialsView()
	v.Materials.Held = []commander.MaterialHolding{
		holding("iron", 300), holding(data, 6), holding(otherData, 0), holding("madeupmaterial", 4), holding("othermadeup", 0),
	}
	for _, c := range []struct {
		name    string
		args    map[string]any
		symbols []any
		count   any // nil for none given
	}{
		{"at_cap_only", map[string]any{"at_cap_only": true}, []any{"iron"}, 2.0},
		{"category", map[string]any{"category": "raw"}, []any{"iron"}, 1.0},
		{"grade", map[string]any{"grade": 3}, []any{data}, 1.0},
		{"category_raw_at_cap", map[string]any{"category": "raw", "at_cap_only": true}, []any{"iron"}, 1.0},
		{"category_encoded_at_cap", map[string]any{"category": "encoded", "at_cap_only": true}, []any{}, 2.0},
		{"category_and_grade", map[string]any{"category": "encoded", "grade": 5}, []any{}, 1.0},
		{"names_in_doubt_at_cap", map[string]any{"names": []string{data, otherData}, "at_cap_only": true}, []any{}, 1.0},
		{"name_in_no_table_at_zero", map[string]any{"names": []string{"othermadeup"}, "category": "raw"}, []any{}, 1.0},
		{"name_in_no_table_at_zero_at_cap", map[string]any{"names": []string{"othermadeup"}, "category": "raw", "at_cap_only": true}, []any{}, nil},
		{"no_filter", map[string]any{}, []any{"iron", data, "madeupmaterial"}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, got := answerTo(t, &fakeTracker{materials: v}, materials, c.args)
			if s := symbolsOf(t, got); !reflect.DeepEqual(s, c.symbols) {
				t.Errorf("symbols = %v, want %v", s, c.symbols)
			}
			if got["total_kinds"] != float64(len(c.symbols)) {
				t.Errorf("total_kinds = %v, want %d", got["total_kinds"], len(c.symbols))
			}
			if n, given := got["left_out_not_known"]; n != c.count || given != (c.count != nil) {
				t.Errorf("left_out_not_known = %v, given %v; want %v", n, given, c.count)
			}
		})
	}
}

// TestMaterialsAnswerWarnsOfWhatItShows checks that only the rows the
// answer shows give their warnings: a material in doubt, or in no table, that
// a filter leaves out gives none.
func TestMaterialsAnswerWarnsOfWhatItShows(t *testing.T) {
	_, got := answerTo(t, &fakeTracker{materials: materialsView()}, materials, map[string]any{"category": "raw"})
	if w := warningsOf(t, got); len(w) != 0 {
		t.Errorf("warnings = %q, want none: the raw materials are all in the table and none is in doubt", w)
	}
	if s := symbolsOf(t, got); !slices.Equal(s, []any{"iron", "arsenic"}) {
		t.Errorf("symbols = %v, want iron and arsenic", s)
	}
}
