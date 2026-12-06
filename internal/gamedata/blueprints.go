package gamedata

import (
	"cmp"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"
)

// BlueprintID is the game's id of an engineering blueprint at one grade, as
// the journal writes it in BlueprintID: an unsigned 64-bit integer. It is the
// one representation of a blueprint's id in the project: commander's
// BlueprintID is this type.
type BlueprintID uint64

// The lowest and highest grade of a blueprint.
const (
	MinBlueprintGrade = 1
	MaxBlueprintGrade = 5
)

// BlueprintGrade is one grade of a blueprint that has an agreed recipe: what
// one roll of that grade spends.
type BlueprintGrade struct {
	// Grade is 1 to 5.
	Grade int
	// Ingredients are the materials one roll spends, in the table's order.
	// They are never empty for a grade that has a row: a grade with no
	// agreed recipe has no BlueprintGrade at all.
	Ingredients []Ingredient
	// MercCoin is what one roll costs in Merc Coin, 0 for all but the
	// blueprints of 2026. Merc Coin is a cost of a grade, never a material:
	// it is in no table of materials and is never compared with what the
	// player holds.
	MercCoin int
}

// Blueprint is what the blueprints table says about one blueprint: a recipe
// family, as the module group it was looked up for shows it.
//
// Several kinds of module share one recipe family, as every weapon's
// Overcharged does, and each kind gives it its own English name. Name is the
// name on the group the lookup was made for; a blueprint found by the
// journal's name alone has its family's name.
type Blueprint struct {
	// Key is the recipe family, as the table stores it: EDDI's name for it,
	// in normal form ("fsdlongrange").
	Key string
	// Name is the English name: on the module group the lookup was made for,
	// or the family's own.
	Name string
	// Groups are the module groups the blueprint fits, in the order of
	// ModuleGroups.
	Groups []ModuleGroup
	// Grades are the grades with an agreed recipe, lowest first. A grade
	// from 1 to TopGrade that is not here has no agreed recipe; it is never
	// guessed.
	Grades []BlueprintGrade
	// TopGrade is the blueprint's own highest grade, 1 to 5, whether or not
	// its recipe is agreed. Most blueprints have five grades; a few have
	// fewer.
	TopGrade int
	// Unsure is empty, or why the row is in doubt. An answer that uses a row
	// in doubt repeats the reason as a warning.
	Unsure string
}

// Recipe returns the blueprint's recipe for one grade. ok is false for a
// grade with no agreed recipe, and for a grade the blueprint does not have.
func (b Blueprint) Recipe(grade int) (g BlueprintGrade, ok bool) {
	i := slices.IndexFunc(b.Grades, func(g BlueprintGrade) bool { return g.Grade == grade })
	if i < 0 {
		return BlueprintGrade{}, false
	}
	return b.Grades[i], true
}

// The blueprints table. It has two kinds of row, keyed by the family and the
// module group.
//
// A family's own row has an empty module_group. It holds the family's
// English name; the ids whose name says no single kind of module; the top
// grade; the recipe of each grade with an agreed one; the Merc Coin cost of a
// grade; and why the row is in doubt.
//
// A family's row for a module group it fits holds the blueprint's English
// name on that group, the journal's per-module names for it there, and the
// ids of that group. Such a row fills no column of the family's own.
var blueprintsDef = tableDef{
	name: "blueprints",
	file: "blueprints.tsv",
	key:  []string{"family", "module_group"},
	columns: []column{
		{"family", true},
		{"module_group", false},
		{"name", true},
		// journal_names are the journal's names for the blueprint on this
		// group other than the family's own, in the form journalKey gives,
		// with a space between two.
		{"journal_names", false},
		// ids are the blueprint ids, each as "grade:id", with a space
		// between two.
		{"ids", false},
		{"top_grade", false},
		{"grade_1", false},
		{"grade_2", false},
		{"grade_3", false},
		{"grade_4", false},
		{"grade_5", false},
		// merc_coin is the Merc Coin cost of a grade, each as
		// "grade:count", with a space between two.
		{"merc_coin", false},
		{"unsure", false},
	},
}

// gradeColumns are the columns of a family's recipe, one for each grade.
var gradeColumns = []string{"grade_1", "grade_2", "grade_3", "grade_4", "grade_5"}

// familyColumns are the columns only a family's own row fills, and
// groupColumns those only a row for a module group fills.
var (
	familyColumns = append([]string{"top_grade", "merc_coin", "unsure"}, gradeColumns...)
	groupColumns  = []string{"journal_names"}
)

// journalKey is the form in which a journal's blueprint name is compared:
// the normal form with its underscores and spaces taken out. The journal
// writes "FSD_LongRange" where EDDI writes "FSDLongRange"; both give
// "fsdlongrange".
func journalKey(name string) string {
	return strings.NewReplacer("_", "", " ", "").Replace(Normalize(name))
}

// blueprintFamily is one recipe family of the table.
type blueprintFamily struct {
	key      string
	name     string
	topGrade int
	grades   []BlueprintGrade
	unsure   string
	groups   []ModuleGroup          // in the order of ModuleGroups
	names    map[ModuleGroup]string // the English name on each group
	codes    map[ModuleGroup][]string
}

// blueprint returns the family as a Blueprint, named for group, or with its
// own name when group is "". Each call returns new slices.
func (f *blueprintFamily) blueprint(group ModuleGroup) Blueprint {
	b := Blueprint{Key: f.key, Name: f.name, Groups: slices.Clone(f.groups), TopGrade: f.topGrade, Unsure: f.unsure}
	if n, ok := f.names[group]; ok {
		b.Name = n
	}
	for _, g := range f.grades {
		b.Grades = append(b.Grades, BlueprintGrade{Grade: g.Grade, Ingredients: slices.Clone(g.Ingredients), MercCoin: g.MercCoin})
	}
	return b
}

// blueprintRef is what an id stands for: a family, and the module group its
// name says, or "" when it says no single one.
type blueprintRef struct {
	family *blueprintFamily
	group  ModuleGroup
}

// blueprintIndex is the blueprints table, ready for lookups.
type blueprintIndex struct {
	families []*blueprintFamily // in key order
	byID     map[BlueprintID]blueprintRef
	// byJournalName holds each family by its key and by each of its
	// per-module names, all in the form journalKey gives.
	byJournalName map[string]*blueprintFamily
	// byGroup holds, for each module group, the families that fit it, by
	// their English name on the group.
	byGroup map[ModuleGroup][]*blueprintFamily
}

// parseGradePairs reads "grade:number" pairs, such as "1:128673690
// 5:128673694". Each grade is 1 to 5 and each number reads as an unsigned
// 64-bit integer.
func parseGradePairs(s string) ([][2]uint64, error) {
	var out [][2]uint64
	for _, pair := range strings.Fields(s) {
		g, n, ok := strings.Cut(pair, ":")
		grade, err1 := strconv.Atoi(g)
		num, err2 := strconv.ParseUint(n, 10, 64)
		if !ok || err1 != nil || err2 != nil || grade < MinBlueprintGrade || grade > MaxBlueprintGrade {
			return nil, fmt.Errorf("%q: want grade:number pairs, each grade from %d to %d", s, MinBlueprintGrade, MaxBlueprintGrade)
		}
		out = append(out, [2]uint64{uint64(grade), num})
	}
	return out, nil
}

// loadBlueprints reads the blueprints table from fsys. A family's own row
// comes before its rows for module groups.
func loadBlueprints(fsys fs.FS) (*blueprintIndex, error) {
	rows, err := readTable(fsys, blueprintsDef)
	if err != nil {
		return nil, err
	}
	idx := &blueprintIndex{
		byID:          map[BlueprintID]blueprintRef{},
		byJournalName: map[string]*blueprintFamily{},
		byGroup:       map[ModuleGroup][]*blueprintFamily{},
	}
	byKey := map[string]*blueprintFamily{}
	addIDs := func(r row, ref blueprintRef) error {
		pairs, err := parseGradePairs(r.fields["ids"])
		if err != nil {
			return fmt.Errorf("table blueprints, line %d: ids %w", r.line, err)
		}
		for _, p := range pairs {
			id := BlueprintID(p[1])
			if _, dup := idx.byID[id]; dup {
				return fmt.Errorf("table blueprints, line %d: id %d is given twice", r.line, id)
			}
			if int(p[0]) > ref.family.topGrade {
				return fmt.Errorf("table blueprints, line %d: id %d is grade %d, above the top grade", r.line, id, p[0])
			}
			idx.byID[id] = ref
		}
		return nil
	}
	addName := func(r row, name string, f *blueprintFamily) error {
		if other, dup := idx.byJournalName[name]; dup && other != f {
			return fmt.Errorf("table blueprints, line %d: the journal name %s is given to two families", r.line, name)
		}
		idx.byJournalName[name] = f
		return nil
	}
	for _, r := range rows {
		key := r.fields["family"]
		if key != journalKey(key) {
			return nil, fmt.Errorf("table blueprints, line %d: family %q is not in the form of a journal name", r.line, key)
		}
		if r.fields["module_group"] == "" {
			f, err := familyOf(r)
			if err != nil {
				return nil, err
			}
			if _, dup := byKey[key]; dup {
				return nil, fmt.Errorf("table blueprints, line %d: family %s is given twice", r.line, key)
			}
			byKey[key] = f
			idx.families = append(idx.families, f)
			if err := addName(r, key, f); err != nil {
				return nil, err
			}
			if err := addIDs(r, blueprintRef{family: f}); err != nil {
				return nil, err
			}
			continue
		}
		f, ok := byKey[key]
		if !ok {
			return nil, fmt.Errorf("table blueprints, line %d: the row for a module group comes before its family's own row", r.line)
		}
		for _, c := range familyColumns {
			if r.fields[c] != "" {
				return nil, fmt.Errorf("table blueprints, line %d: a row for a module group fills %s, a column of the family's own row", r.line, c)
			}
		}
		g := ModuleGroup(r.fields["module_group"])
		if !g.Valid() {
			return nil, fmt.Errorf("table blueprints, line %d: module_group %q is not a module group", r.line, g)
		}
		if _, dup := f.names[g]; dup {
			return nil, fmt.Errorf("table blueprints, line %d: family %s fits %s twice", r.line, key, g)
		}
		f.groups = append(f.groups, g)
		f.names[g] = r.fields["name"]
		for _, n := range strings.Fields(r.fields["journal_names"]) {
			if n != journalKey(n) {
				return nil, fmt.Errorf("table blueprints, line %d: journal name %q is not in the form of a journal name", r.line, n)
			}
			f.codes[g] = append(f.codes[g], n)
			if err := addName(r, n, f); err != nil {
				return nil, err
			}
		}
		if err := addIDs(r, blueprintRef{family: f, group: g}); err != nil {
			return nil, err
		}
	}
	order := map[ModuleGroup]int{}
	for i, g := range ModuleGroups() {
		order[g] = i
	}
	for _, f := range idx.families {
		slices.SortFunc(f.groups, func(a, b ModuleGroup) int { return cmp.Compare(order[a], order[b]) })
		for _, g := range f.groups {
			idx.byGroup[g] = append(idx.byGroup[g], f)
		}
	}
	for g, fams := range idx.byGroup {
		slices.SortStableFunc(fams, func(a, b *blueprintFamily) int { return cmp.Compare(a.names[g], b.names[g]) })
	}
	slices.SortFunc(idx.families, func(a, b *blueprintFamily) int { return cmp.Compare(a.key, b.key) })
	return idx, nil
}

// familyOf reads a family's own row.
func familyOf(r row) (*blueprintFamily, error) {
	for _, c := range groupColumns {
		if r.fields[c] != "" {
			return nil, fmt.Errorf("table blueprints, line %d: a family's own row fills %s, a column of a row for a module group", r.line, c)
		}
	}
	top, err := strconv.Atoi(r.fields["top_grade"])
	if err != nil || top < MinBlueprintGrade || top > MaxBlueprintGrade {
		return nil, fmt.Errorf("table blueprints, line %d: top_grade %q is not a whole number from %d to %d", r.line, r.fields["top_grade"], MinBlueprintGrade, MaxBlueprintGrade)
	}
	f := &blueprintFamily{
		key:      r.fields["family"],
		name:     r.fields["name"],
		topGrade: top,
		unsure:   r.fields["unsure"],
		names:    map[ModuleGroup]string{},
		codes:    map[ModuleGroup][]string{},
	}
	merc, err := parseGradePairs(r.fields["merc_coin"])
	if err != nil {
		return nil, fmt.Errorf("table blueprints, line %d: merc_coin %w", r.line, err)
	}
	for i, c := range gradeColumns {
		grade := i + 1
		ingredients, err := parseIngredients(r.fields[c])
		if err != nil {
			return nil, fmt.Errorf("table blueprints, line %d: %s %w", r.line, c, err)
		}
		var coin int
		for _, m := range merc {
			if int(m[0]) == grade {
				coin = int(m[1])
			}
		}
		if len(ingredients) == 0 {
			if coin != 0 {
				return nil, fmt.Errorf("table blueprints, line %d: grade %d has a Merc Coin cost and no recipe", r.line, grade)
			}
			continue
		}
		if grade > top {
			return nil, fmt.Errorf("table blueprints, line %d: grade %d has a recipe above the top grade %d", r.line, grade, top)
		}
		f.grades = append(f.grades, BlueprintGrade{Grade: grade, Ingredients: ingredients, MercCoin: coin})
	}
	return f, nil
}

// blueprints is the blueprints table, read at its first use.
var blueprints = newLazy(func() (*blueprintIndex, error) { return loadBlueprints(dataFiles) })

// BlueprintByJournal finds the blueprint a roll or a loadout line names: by
// its BlueprintID, and by its BlueprintName when the table does not know the
// id. The id wins over the name.
//
// Found by its id, the blueprint has its English name on the module group
// the id's name says, or its family's name when that says no single group.
// Found by its name, it has its family's name. A name is compared in the
// form journalKey gives, against each family's name and each per-module
// name, so "FSD_LongRange", "fsdlongrange" and "ChaffLauncher_LightWeight"
// are all found.
//
// It returns false when neither is known. That is not an error: the caller
// keeps the blueprint, by the name the journal gives, with a warning.
func BlueprintByJournal(id BlueprintID, name string) (Blueprint, bool) {
	idx := blueprints.get()
	if ref, ok := idx.byID[id]; ok {
		return ref.family.blueprint(ref.group), true
	}
	if f, ok := idx.byJournalName[journalKey(name)]; ok {
		return f.blueprint(""), true
	}
	return Blueprint{}, false
}

// FindBlueprint finds a blueprint of one module group from a name a person
// typed: its English name on the group, matched loosely; the journal's name
// for it; or words of its English name that fit no other blueprint of the
// group, so "Increased Range" finds "Increased FSD Range" on a frame shift
// drive. The blueprint has its English name on the group.
//
// When none is found, or the words fit two, it returns the name of every
// blueprint of the group as suggestions: a group has few. A blueprint that
// exists only for another group is not found.
func FindBlueprint(group ModuleGroup, name string) (b Blueprint, ok bool, suggestions []string) {
	fams := blueprints.get().byGroup[group]
	f, ok, suggestions := findInGroup(name, fams,
		func(f *blueprintFamily) string { return f.names[group] },
		func(f *blueprintFamily) []string { return append([]string{f.key}, f.codes[group]...) })
	if !ok {
		return Blueprint{}, false, suggestions
	}
	return f.blueprint(group), true, nil
}

// BlueprintsFor returns every blueprint that fits a module group, each with
// its English name on the group, in the order of those names. It is empty
// for a group with none. Each call returns new slices.
func BlueprintsFor(group ModuleGroup) []Blueprint {
	var out []Blueprint
	for _, f := range blueprints.get().byGroup[group] {
		out = append(out, f.blueprint(group))
	}
	return out
}

// AllBlueprints returns every recipe family of the table, each with its
// family's name, in the order of their keys. Each call returns new slices.
func AllBlueprints() []Blueprint {
	var out []Blueprint
	for _, f := range blueprints.get().families {
		out = append(out, f.blueprint(""))
	}
	return out
}
