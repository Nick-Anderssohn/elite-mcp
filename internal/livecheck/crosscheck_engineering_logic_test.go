package livecheck

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// coriolisComponents writes a recipe as coriolis-data does: each material by
// its English name, with its count, and Merc Coin among them.
func coriolisComponents(t *testing.T, in []gamedata.Ingredient, mercCoin int) map[string]int {
	t.Helper()
	out := map[string]int{}
	for _, x := range in {
		m, ok := gamedata.MaterialBySymbol(x.Material)
		if !ok {
			t.Fatalf("material %s is not in the table", x.Material)
		}
		out[m.Name] = x.Count
	}
	if mercCoin > 0 {
		out[coriolisMercCoin] = mercCoin
	}
	return out
}

// coriolisBlueprintEntry writes a blueprint as coriolis-data's
// blueprints.json does, named fdname: every grade with an agreed recipe.
func coriolisBlueprintEntry(t *testing.T, fdname string, b gamedata.Blueprint) map[string]any {
	t.Helper()
	grades := map[string]any{}
	for _, g := range b.Grades {
		grades[strconv.Itoa(g.Grade)] = map[string]any{"components": coriolisComponents(t, g.Ingredients, g.MercCoin)}
	}
	return map[string]any{"fdname": fdname, "grades": grades}
}

// marshal writes v as JSON.
func marshal(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// crossCheckBlueprintsLogic hands the blueprints' cross-check sources built
// from the table by hand, without the network: a pair that matches, and
// pairs with each thing it looks at planted wrong. A comparison that looks at
// nothing cannot pass it. TestCrossCheckLogic runs it.
func crossCheckBlueprintsLogic(t *testing.T) {
	// sources builds master, with every blueprint but those of 2026 under
	// its key, and develop, with those of 2026 under coriolis2026's names.
	// change edits the two before they are written.
	sources := func(change func(master, develop map[string]any)) ([]byte, []byte) {
		master, develop := map[string]any{}, map[string]any{}
		for _, b := range gamedata.AllBlueprints() {
			if name, ok := coriolis2026[b.Key]; ok {
				develop[name] = coriolisBlueprintEntry(t, name, b)
				continue
			}
			master[b.Key] = coriolisBlueprintEntry(t, b.Key, b)
		}
		if change != nil {
			change(master, develop)
		}
		return marshal(t, master), marshal(t, develop)
	}
	// run runs the check on the sources change gives.
	run := func(change func(master, develop map[string]any), accepted []gamedata.AcceptedDifference) (crossCount, error) {
		m, d := sources(change)
		return crossCheckBlueprints(m, d, accepted)
	}
	grade := func(entry any, g string) map[string]int {
		return entry.(map[string]any)["grades"].(map[string]any)[g].(map[string]any)["components"].(map[string]int)
	}
	var grades int
	for _, b := range gamedata.AllBlueprints() {
		grades += len(b.Grades)
	}
	all := len(gamedata.AllBlueprints())

	t.Run("matching", func(t *testing.T) {
		c, err := run(nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Rows != all || c.Compared != grades || grades == 0 || c.Unknown != 0 || c.Differences != 0 || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want %d blueprints and %d grades compared and nothing wrong", c, c.Problems, all, grades)
		}
	})
	t.Run("their_names", func(t *testing.T) {
		// coriolis-data's own name for a family, its own spelling of a
		// material, and a name with a space at its end.
		c, err := run(func(master, _ map[string]any) {
			long := master["sensorlongrange"]
			delete(master, "sensorlongrange")
			long.(map[string]any)["fdname"] = "Scanner_LongRange "
			g5 := grade(long, "5")
			n := g5["Niobium"]
			delete(g5, "Niobium")
			g5["Niobium "] = n
			master["Scanner_LongRange"] = long
			misspelt := grade(master["sensorfastscan"], "5")
			delete(misspelt, "Adaptive Encryptors Capture")
			misspelt["Adaptive Encyptors Capture"] = 1
		}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Rows != all || c.Compared != grades || c.Unknown != 0 || c.Differences != 0 || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want coriolis-data's names read as the table's", c, c.Problems)
		}
	})
	for _, tc := range []struct {
		name   string
		change func(master, develop map[string]any)
		want   string
	}{
		{"unknown", func(master, _ map[string]any) {
			master["Made_Up"] = map[string]any{"fdname": "Made_Up", "grades": map[string]any{}}
		}, "made_up: not in the table"},
		{"wrong_recipe", func(master, _ map[string]any) {
			grade(master["fsdlongrange"], "3")["Phosphorus"] = 2
		}, `fsdlongrange: grade_3 is "chemicalprocessors:1 phosphorus:1 wakesolutions:1" here and "chemicalprocessors:1 phosphorus:2 wakesolutions:1"`},
		{"grade_the_table_lacks", func(master, _ map[string]any) {
			master["shieldcellbankrapid"].(map[string]any)["grades"].(map[string]any)["5"] = map[string]any{"components": map[string]int{"Iron": 1}}
		}, `shieldcellbankrapid: grade_5 is "" here and "iron:1"`},
		{"merc_coin", func(_, develop map[string]any) {
			grade(develop["FuelScoop_ScoopRateEnhanced"], "1")[coriolisMercCoin] = 99
		}, `fuelscoopefficiency: grade_1 is "gridresistors:1 phosphorus:1, 10 Merc Coin" here and "gridresistors:1 phosphorus:1, 99 Merc Coin"`},
		{"unknown_material", func(master, _ map[string]any) {
			grade(master["fsdlongrange"], "1")["Made Up Material"] = 1
		}, `fsdlongrange: grade 1: material "Made Up Material"`},
		{"2026_not_in_develop", func(_, develop map[string]any) {
			delete(develop, "Weapon_DragSeeker")
		}, "seekermissilerackdrag: a blueprint of 2026"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := run(tc.change, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(c.Problems) != 1 || !strings.HasPrefix(c.Problems[0], tc.want) {
				t.Errorf("problems %q, want one that starts %q", c.Problems, tc.want)
			}
		})
	}
	t.Run("unknown_are_counted", func(t *testing.T) {
		c, err := run(func(master, develop map[string]any) {
			master["Made_Up"] = map[string]any{"fdname": "Made_Up"}
			delete(develop, "Weapon_DragSeeker")
		}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Unknown != 2 {
			t.Errorf("unknown=%d, want 2", c.Unknown)
		}
	})
	t.Run("accepted_difference", func(t *testing.T) {
		accepted := []gamedata.AcceptedDifference{
			{Source: sourceCoriolis, Code: "fsdlongrange", Field: "grade_3", Ours: "chemicalprocessors:1 phosphorus:1 wakesolutions:1", Theirs: "chemicalprocessors:1 phosphorus:2 wakesolutions:1", Reason: "test"},
			{Source: sourceCoriolisDevelop, Code: "fuelscoopefficiency", Field: "grade_5", Ours: "", Theirs: "iron:1", Reason: "test"},
			{Source: "edsy", Code: "fsdlongrange", Field: "grade_3", Ours: "a", Theirs: "b", Reason: "test"},
		}
		c, err := run(func(master, _ map[string]any) {
			grade(master["fsdlongrange"], "3")["Phosphorus"] = 2
		}, accepted)
		if err != nil {
			t.Fatal(err)
		}
		if c.Differences != 1 || c.Accepted != 1 || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want one difference, accepted", c, c.Problems)
		}
		if len(c.Stale) != 1 || !strings.HasPrefix(c.Stale[0], "fuelscoopefficiency") {
			t.Errorf("stale %q, want the unused accepted difference of these sources", c.Stale)
		}
	})
	t.Run("bad_source", func(t *testing.T) {
		m, d := sources(nil)
		bad := map[string][2][]byte{
			"master not JSON":  {[]byte("not json"), d},
			"develop not JSON": {m, []byte("not json")},
			"master empty":     {[]byte("{}"), d},
			"bad grade":        {[]byte(`{"FSD_LongRange": {"fdname": "FSD_LongRange", "grades": {"six": {"components": {"Iron": 1}}}}}`), d},
			"grade too high":   {[]byte(`{"FSD_LongRange": {"fdname": "FSD_LongRange", "grades": {"9": {"components": {"Iron": 1}}}}}`), d},
		}
		for _, name := range slices.Sorted(maps.Keys(bad)) {
			if _, err := crossCheckBlueprints(bad[name][0], bad[name][1], nil); err == nil {
				t.Errorf("%s gave no error", name)
			}
		}
	})
}

// crossCheckEffectsLogic hands the experimental effects' cross-check sources
// built from the table by hand, without the network: a pair that matches,
// and pairs with each thing it looks at planted wrong. TestCrossCheckLogic
// runs it.
func crossCheckEffectsLogic(t *testing.T) {
	// keyOf is the first coriolis-data key, in sorted order, of each module
	// group the check maps.
	keyOf := map[gamedata.ModuleGroup]string{}
	for _, key := range slices.Sorted(maps.Keys(coriolisOfferGroups)) {
		if _, ok := keyOf[coriolisOfferGroups[key]]; !ok {
			keyOf[coriolisOfferGroups[key]] = key
		}
	}
	// sources builds specials.json with every effect of the table, and
	// modules.json with a specials list for each group that takes one, under
	// keyOf's key. change edits the two before they are written.
	sources := func(change func(specials map[string]any, lists map[string][]string)) ([]byte, []byte) {
		specials, lists := map[string]any{}, map[string][]string{}
		for _, e := range gamedata.AllEffects() {
			entry := map[string]any{"edname": e.Symbol, "name": e.Name}
			if len(e.Ingredients) > 0 {
				entry["components"] = coriolisComponents(t, e.Ingredients, 0)
			}
			specials[e.Symbol] = entry
			for _, g := range e.Groups {
				key, ok := keyOf[g]
				if !ok {
					t.Fatalf("no coriolis-data key maps to %s, which takes %s", g, e.Symbol)
				}
				lists[key] = append(lists[key], e.Symbol)
			}
		}
		if change != nil {
			change(specials, lists)
		}
		modules := map[string]any{"xx": map[string]any{"modifications": []string{"mass"}}}
		for key, list := range lists {
			modules[key] = map[string]any{"specials": list}
		}
		return marshal(t, specials), marshal(t, modules)
	}
	run := func(change func(specials map[string]any, lists map[string][]string), accepted []gamedata.AcceptedDifference) (crossCount, error) {
		sp, mods := sources(change)
		return crossCheckEffects(sp, mods, accepted)
	}
	components := func(specials map[string]any, symbol string) map[string]int {
		return specials[symbol].(map[string]any)["components"].(map[string]int)
	}
	all := len(gamedata.AllEffects())

	t.Run("matching", func(t *testing.T) {
		c, err := run(nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Rows != all || c.Compared != all || all == 0 || c.Unknown != 0 || c.Differences != 0 || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want %d effects compared and nothing wrong", c, c.Problems, all)
		}
		want := "cross-check experimental_effects: source=coriolis-data rows=" + strconv.Itoa(all) + " compared=" + strconv.Itoa(all) + " unknown=0 differences=0 accepted=0"
		if c.String() != want {
			t.Errorf("line %q, want %q", c.String(), want)
		}
	})
	t.Run("their_names", func(t *testing.T) {
		// coriolis-data's spelling of a material, a name with a space at its
		// end, and three kinds of shield generator that are one group.
		c, err := run(func(specials map[string]any, lists map[string][]string) {
			comp := components(specials, "special_lock_breaker")
			delete(comp, "Adaptive Encryptors Capture")
			comp["Adaptive Encyptors Capture"] = 1
			n := comp["Selenium"]
			delete(comp, "Selenium")
			comp["Selenium "] = n
			lists["psg"] = lists["bsg"]
			lists["sg"] = lists["bsg"]
		}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Compared != all || c.Differences != 0 || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want coriolis-data's names read as the table's", c, c.Problems)
		}
	})
	for _, tc := range []struct {
		name   string
		change func(specials map[string]any, lists map[string][]string)
		want   string
	}{
		{"wrong_recipe", func(specials map[string]any, _ map[string][]string) {
			components(specials, "special_fsd_heavy")["Galvanising Alloys"] = 4
		}, `special_fsd_heavy: recipe is "disruptedwakeechoes:5 galvanisingalloys:3 hyperspacetrajectories:1" here and "disruptedwakeechoes:5 galvanisingalloys:4 hyperspacetrajectories:1"`},
		{"recipe_the_table_lacks", func(specials map[string]any, _ map[string][]string) {
			specials["special_plasma_slug"].(map[string]any)["components"] = map[string]int{"Mercury": 4}
		}, `special_plasma_slug: recipe is "" here and "mercury:4"`},
		{"unknown_material", func(specials map[string]any, _ map[string][]string) {
			components(specials, "special_fsd_heavy")["Made Up Material"] = 1
		}, `special_fsd_heavy: material "Made Up Material"`},
		{"row_the_table_lacks", func(specials map[string]any, lists map[string][]string) {
			specials["special_made_up"] = map[string]any{"edname": "special_made_up", "components": map[string]int{"Iron": 1}}
			lists[keyOf["frame_shift_drive"]] = append(lists[keyOf["frame_shift_drive"]], "special_made_up")
		}, `special_made_up: row is "no" here and "yes"`},
		{"symbol_only_in_a_list", func(_ map[string]any, lists map[string][]string) {
			lists[keyOf["frame_shift_drive"]] = append(lists[keyOf["frame_shift_drive"]], "special_made_up")
		}, `special_made_up: row is "no" here and "yes"`},
		{"group_takes_one_more_there", func(_ map[string]any, lists map[string][]string) {
			lists[keyOf["thrusters"]] = append(lists[keyOf["thrusters"]], "special_fsd_heavy")
		}, `special_fsd_heavy/thrusters: takes is "no" here and "yes"`},
		{"group_takes_one_more_here", func(_ map[string]any, lists map[string][]string) {
			key := keyOf["frame_shift_drive"]
			lists[key] = slices.DeleteFunc(lists[key], func(s string) bool { return s == "special_fsd_heavy" })
		}, `special_fsd_heavy/frame_shift_drive: takes is "yes" here and "no"`},
		{"unknown_kind_of_module", func(_ map[string]any, lists map[string][]string) {
			lists["zz"] = []string{"special_fsd_heavy"}
		}, "zz: a kind of module"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := run(tc.change, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(c.Problems) != 1 || !strings.HasPrefix(c.Problems[0], tc.want) {
				t.Errorf("problems %q, want one that starts %q", c.Problems, tc.want)
			}
		})
	}
	t.Run("groups_with_no_list_are_not_compared", func(t *testing.T) {
		c, err := run(func(_ map[string]any, lists map[string][]string) {
			delete(lists, keyOf["missile_rack"])
		}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Differences != 0 || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want a group with no list left uncompared", c, c.Problems)
		}
	})
	t.Run("unknown_are_counted", func(t *testing.T) {
		c, err := run(func(_ map[string]any, lists map[string][]string) {
			lists["zz"] = []string{"special_fsd_heavy", "special_fsd_cooled"}
		}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Unknown != 2 {
			t.Errorf("unknown=%d, want 2", c.Unknown)
		}
	})
	t.Run("accepted_difference", func(t *testing.T) {
		accepted := []gamedata.AcceptedDifference{
			{Source: sourceCoriolis, Code: "special_fsd_heavy/thrusters", Field: "takes", Ours: "no", Theirs: "yes", Reason: "test"},
			{Source: sourceCoriolis, Code: "special_made_up", Field: "row", Ours: "no", Theirs: "yes", Reason: "test"},
			{Source: "edsy", Code: "special_fsd_heavy/thrusters", Field: "takes", Ours: "no", Theirs: "yes", Reason: "test"},
		}
		c, err := run(func(_ map[string]any, lists map[string][]string) {
			lists[keyOf["thrusters"]] = append(lists[keyOf["thrusters"]], "special_fsd_heavy")
		}, accepted)
		if err != nil {
			t.Fatal(err)
		}
		if c.Differences != 1 || c.Accepted != 1 || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want one difference, accepted", c, c.Problems)
		}
		if len(c.Stale) != 1 || !strings.HasPrefix(c.Stale[0], "special_made_up") {
			t.Errorf("stale %q, want the unused accepted difference of this source", c.Stale)
		}
	})
	t.Run("bad_source", func(t *testing.T) {
		sp, mods := sources(nil)
		bad := map[string][2][]byte{
			"specials not JSON": {[]byte("not json"), mods},
			"modules not JSON":  {sp, []byte("not json")},
			"specials empty":    {[]byte("{}"), mods},
			"modules empty":     {sp, []byte("{}")},
		}
		for _, name := range slices.Sorted(maps.Keys(bad)) {
			if _, err := crossCheckEffects(bad[name][0], bad[name][1], nil); err == nil {
				t.Errorf("%s gave no error", name)
			}
		}
	})
}
