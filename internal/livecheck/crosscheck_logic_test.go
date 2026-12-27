package livecheck

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// TestCrossCheckLogic hands the cross-check's comparisons sources built by
// hand, without the network: one that matches, and one with each thing they
// look at planted wrong. A comparison that looks at nothing cannot pass it.
func TestCrossCheckLogic(t *testing.T) {
	const header = "id,symbol,category,name,mount,guidance,ship,class,rating,entitlement\n"
	good := header +
		"1,Int_Hyperdrive_Size5_Class5,standard,Frame Shift Drive,,,,5,A,\n" +
		"2,Hpt_PulseLaser_Gimbal_Medium,hardpoint,Pulse Laser,Gimballed,,,2,F,\n" +
		"3,Int_BuggyBay_Size2_Class1,internal,Planetary Vehicle Hangar,,,,2,H,\n" +
		"4,Hpt_HeatSinkLauncher_Turret_Tiny,utility,Heat Sink Launcher,,,,0,I,\n"

	t.Run("modules_matching", func(t *testing.T) {
		c, err := crossCheckModules([]byte("\xef\xbb\xbf"+good), nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Rows != 4 || c.Compared != 4 || c.Unknown != 0 || c.Differences != 0 || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want 4 rows compared and nothing wrong", c, c.Problems)
		}
		if want := "cross-check modules: source=fdevids rows=4 compared=4 unknown=0 differences=0 accepted=0"; c.String() != want {
			t.Errorf("line %q, want %q", c.String(), want)
		}
	})
	for _, tc := range []struct {
		name, line, want string
	}{
		{"modules_unknown", "9,Int_MadeUp_Size1_Class1,internal,Made Up,,,,1,E,\n", "int_madeup_size1_class1: not in the table"},
		{"modules_wrong_class", "9,Int_Sensors_Size3_Class2,standard,Sensors,,,,4,D,\n", "int_sensors_size3_class2: class"},
		{"modules_wrong_rating", "9,Int_BuggyBay_Size4_Class2,internal,Planetary Vehicle Hangar,,,,4,E,\n", "int_buggybay_size4_class2: rating"},
		{"modules_wrong_mount", "9,Hpt_BeamLaser_Turret_Large,hardpoint,Beam Laser,Fixed,,,3,C,\n", "hpt_beamlaser_turret_large: mount"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := crossCheckModules([]byte(good+tc.line), nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(c.Problems) != 1 || !strings.HasPrefix(c.Problems[0], tc.want) {
				t.Errorf("problems %q, want one that starts %q", c.Problems, tc.want)
			}
		})
	}
	t.Run("modules_accepted_difference", func(t *testing.T) {
		line := "9,Int_Sensors_Size3_Class2,standard,Sensors,,,,4,D,\n"
		accepted := []gamedata.AcceptedDifference{
			{Source: "fdevids", Code: "int_sensors_size3_class2", Field: "class", Ours: "3", Theirs: "4", Reason: "test"},
			{Source: "fdevids", Code: "int_sensors_size1_class1", Field: "class", Ours: "1", Theirs: "2", Reason: "test"},
		}
		c, err := crossCheckModules([]byte(good+line), accepted)
		if err != nil {
			t.Fatal(err)
		}
		if c.Differences != 1 || c.Accepted != 1 || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want one difference, accepted", c, c.Problems)
		}
		if len(c.Stale) != 1 || !strings.HasPrefix(c.Stale[0], "int_sensors_size1_class1") {
			t.Errorf("stale %q, want the unused accepted difference", c.Stale)
		}
	})
	t.Run("modules_bad_source", func(t *testing.T) {
		for _, src := range []string{"", "id,name\n1,x\n", header + "1,a\n"} {
			if _, err := crossCheckModules([]byte(src), nil); err == nil {
				t.Errorf("source %q gave no error", src)
			}
		}
	})

	// coriolis builds a power_plant.json with every row of the table at its
	// own capacity, but for the changes given; a capacity of -1 leaves the
	// row out.
	coriolis := func(change map[string]float64, extra string) []byte {
		var parts []string
		for _, code := range gamedata.StockPowerPlantCodes() {
			mw, _ := gamedata.StockPowerCapacity(code)
			if v, ok := change[code]; ok {
				mw = v
			}
			if mw < 0 {
				continue
			}
			parts = append(parts, fmt.Sprintf(`{"symbol": %q, "pgen": %v}`, strings.ToUpper(code[:1])+code[1:], mw))
		}
		parts = append(parts, `{"symbol": "Int_Missing_Powerplant", "pgen": 0}`)
		if extra != "" {
			parts = append(parts, extra)
		}
		return []byte(`{"pp": [` + strings.Join(parts, ",") + `]}`)
	}
	edsy := func(change map[string]float64) []byte {
		var b strings.Builder
		b.WriteString("var eddb = {\n")
		for i, code := range gamedata.StockPowerPlantCodes() {
			mw, _ := gamedata.StockPowerCapacity(code)
			if v, ok := change[code]; ok {
				mw = v
			}
			fmt.Fprintf(&b, "\t\t%d : { mtype:'cpp', pwrcap:%5.2f, fdname:'%s' },\n", i, mw, code)
		}
		b.WriteString("\t\t9 : { mtype:'x', pwrcap: 5.0, fdname:'special_not_a_plant' },\n}\n")
		return []byte(b.String())
	}
	const plant = "int_powerplant_size5_class3"

	t.Run("power_plants_matching", func(t *testing.T) {
		c, err := crossCheckPowerPlants(coriolis(nil, ""), edsy(nil), nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Rows != 42 || c.Compared != 42 || c.EDSYCompared != 42 || c.Unknown != 0 || c.Differences != 0 || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want 42 rows compared with both and nothing wrong", c, c.Problems)
		}
		if want := "cross-check power_plants: source=coriolis-data,edsy rows=42 compared=42 unknown=0 differences=0 accepted=0 edsy_compared=42"; c.String() != want {
			t.Errorf("line %q, want %q", c.String(), want)
		}
	})
	for _, tc := range []struct {
		name          string
		coriolis, eds []byte
		want          string
	}{
		{"power_plants_wrong_in_coriolis", coriolis(map[string]float64{plant: 99}, ""), edsy(nil), plant + ": capacity_mw"},
		{"power_plants_wrong_in_edsy", coriolis(nil, ""), edsy(map[string]float64{plant: 99}), plant + ": capacity_mw"},
		{"power_plants_row_not_in_coriolis", coriolis(map[string]float64{plant: -1}, ""), edsy(nil), plant + ": not in coriolis-data"},
		{"power_plants_unknown_in_coriolis", coriolis(nil, `{"symbol": "Int_PowerPlant_Size9_Class1", "pgen": 40}`), edsy(nil), "int_powerplant_size9_class1: in coriolis-data"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := crossCheckPowerPlants(tc.coriolis, tc.eds, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(c.Problems) != 1 || !strings.HasPrefix(c.Problems[0], tc.want) {
				t.Errorf("problems %q, want one that starts %q", c.Problems, tc.want)
			}
		})
	}
	t.Run("power_plants_bad_source", func(t *testing.T) {
		if _, err := crossCheckPowerPlants([]byte("not json"), edsy(nil), nil); err == nil {
			t.Error("a source that is not JSON gave no error")
		}
		if _, err := crossCheckPowerPlants([]byte(`{"pp": [{"symbol": "Int_Powerplant_Size2_Class1"}]}`), edsy(nil), nil); err == nil {
			t.Error("a plant with no pgen gave no error")
		}
	})

	// A material.csv in FDevIDs' form: a raw, a manufactured and an encoded
	// material, and one no trader deals in.
	const matHeader = "id,symbol,rarity,type,category,name\n"
	matGood := matHeader +
		"1,Arsenic,2,Raw,6,Arsenic\n" +
		"2,MilitaryGradeAlloys,5,Manufactured,Thermic,Military Grade Alloys\n" +
		"3,DataminedWake,5,Encoded,Wake Scans,Datamined Wake Exceptions\n" +
		"4,TG_ShipFlightData,3,Encoded,None,Ship Flight Data\n"

	t.Run("materials_matching", func(t *testing.T) {
		c, err := crossCheckMaterials([]byte("\xef\xbb\xbf"+matGood), nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Rows != 4 || c.Compared != 4 || c.Unknown != 0 || c.Differences != 0 || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want 4 rows compared and nothing wrong", c, c.Problems)
		}
		if want := "cross-check materials: source=fdevids rows=4 compared=4 unknown=0 differences=0 accepted=0"; c.String() != want {
			t.Errorf("line %q, want %q", c.String(), want)
		}
	})
	for _, tc := range []struct {
		name, line, want string
	}{
		{"materials_unknown", "9,MadeUpMaterial,1,Raw,1,Made Up\n", "madeupmaterial: not in the table"},
		{"materials_wrong_grade", "9,Iron,2,Raw,4,Iron\n", "iron: grade"},
		{"materials_wrong_category", "9,Iron,1,Manufactured,4,Iron\n", "iron: category"},
		{"materials_wrong_trader_group", "9,Iron,1,Raw,5,Iron\n", "iron: trader_group"},
		{"materials_tradeable_here_not_there", "9,Iron,1,Raw,None,Iron\n", "iron: trader_group"},
		{"materials_tradeable_there_not_here", "9,UnknownCarapace,2,Manufactured,Alloys,Thargoid Carapace\n", "unknowncarapace: trader_group"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := crossCheckMaterials([]byte(matGood+tc.line), nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(c.Problems) != 1 || !strings.HasPrefix(c.Problems[0], tc.want) {
				t.Errorf("problems %q, want one that starts %q", c.Problems, tc.want)
			}
		})
	}
	t.Run("materials_accepted_difference", func(t *testing.T) {
		line := "9,Iron,2,Raw,4,Iron\n"
		accepted := []gamedata.AcceptedDifference{
			{Source: "fdevids", Code: "iron", Field: "grade", Ours: "1", Theirs: "2", Reason: "test"},
			{Source: "fdevids", Code: "zinc", Field: "grade", Ours: "2", Theirs: "3", Reason: "test"},
			{Source: "edsy", Code: "iron", Field: "grade", Ours: "1", Theirs: "2", Reason: "test"},
		}
		c, err := crossCheckMaterials([]byte(matGood+line), accepted)
		if err != nil {
			t.Fatal(err)
		}
		if c.Differences != 1 || c.Accepted != 1 || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want one difference, accepted", c, c.Problems)
		}
		if len(c.Stale) != 1 || !strings.HasPrefix(c.Stale[0], "zinc") {
			t.Errorf("stale %q, want the unused accepted difference of this source", c.Stale)
		}
	})
	t.Run("materials_bad_source", func(t *testing.T) {
		for _, src := range []string{"", "id,symbol,rarity\n1,Iron,1\n", matHeader + "1,Iron\n"} {
			if _, err := crossCheckMaterials([]byte(src), nil); err == nil {
				t.Errorf("source %q gave no error", src)
			}
		}
	})

	// engineersCSV builds an engineers.csv in FDevIDs' form with every row of
	// the table, but for the names changed and the ids left out (a name of
	// "") and with the extra lines given.
	engineersCSV := func(change map[gamedata.EngineerID]string, extra string) []byte {
		var b strings.Builder
		b.WriteString("id,system_address,market_id,name\n")
		for _, e := range gamedata.AllEngineers() {
			name := e.Name
			if v, ok := change[e.ID]; ok {
				name = v
			}
			if name == "" {
				continue
			}
			fmt.Fprintf(&b, "%d,1,2,%s\n", e.ID, name)
		}
		b.WriteString(extra)
		return []byte(b.String())
	}
	const farseer gamedata.EngineerID = 300100

	t.Run("engineers_matching", func(t *testing.T) {
		c, err := crossCheckEngineers(append([]byte("\xef\xbb\xbf"), engineersCSV(nil, "")...), nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Rows != 38 || c.Compared != 38 || c.Unknown != 0 || c.Differences != 0 || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want 38 rows compared and nothing wrong", c, c.Problems)
		}
		if want := "cross-check engineers: source=fdevids rows=38 compared=38 unknown=0 differences=0 accepted=0"; c.String() != want {
			t.Errorf("line %q, want %q", c.String(), want)
		}
	})
	for _, tc := range []struct {
		name string
		src  []byte
		want string
	}{
		{"engineers_unknown", engineersCSV(nil, "999999,1,2,Made Up\n"), "999999: not in the table"},
		{"engineers_wrong_name", engineersCSV(map[gamedata.EngineerID]string{farseer: "Felicity Farsight"}, ""), "300100: name"},
		{"engineers_row_not_in_source", engineersCSV(map[gamedata.EngineerID]string{farseer: ""}, ""), "300100: not in fdevids"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := crossCheckEngineers(tc.src, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(c.Problems) != 1 || !strings.HasPrefix(c.Problems[0], tc.want) {
				t.Errorf("problems %q, want one that starts %q", c.Problems, tc.want)
			}
		})
	}
	t.Run("engineers_accepted_difference", func(t *testing.T) {
		accepted := []gamedata.AcceptedDifference{
			{Source: "fdevids", Code: "300100", Field: "name", Ours: "Felicity Farseer", Theirs: "Felicity Farsight", Reason: "test"},
			{Source: "fdevids", Code: "300000", Field: "name", Ours: "Didi Vatermann", Theirs: "Didi", Reason: "test"},
		}
		c, err := crossCheckEngineers(engineersCSV(map[gamedata.EngineerID]string{farseer: "Felicity Farsight"}, ""), accepted)
		if err != nil {
			t.Fatal(err)
		}
		if c.Differences != 1 || c.Accepted != 1 || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want one difference, accepted", c, c.Problems)
		}
		if len(c.Stale) != 1 || !strings.HasPrefix(c.Stale[0], "300000") {
			t.Errorf("stale %q, want the unused accepted difference", c.Stale)
		}
	})
	t.Run("engineers_bad_source", func(t *testing.T) {
		for _, src := range []string{"", "id,system_address\n1,2\n", "id,name\nthree,A\n", "id,name\n1\n"} {
			if _, err := crossCheckEngineers([]byte(src), nil); err == nil {
				t.Errorf("source %q gave no error", src)
			}
		}
	})

	// offerKeyOf is the first coriolis-data key, in sorted order, of each
	// module group the check maps.
	offerKeyOf := map[gamedata.ModuleGroup]string{}
	for _, key := range slices.Sorted(maps.Keys(coriolisOfferGroups)) {
		if _, ok := offerKeyOf[coriolisOfferGroups[key]]; !ok {
			offerKeyOf[coriolisOfferGroups[key]] = key
		}
	}
	type offer struct {
		key, name string
		grade     int
	}
	// offersJSON builds a modifications/modules.json in coriolis-data's form
	// that holds every offer of the table, each under the key offerKeyOf
	// gives its group, but for the offers changed (by the pair's OfferKey; a
	// grade of 0 leaves it out) and with the extra offers given. Each
	// engineer is offered every grade up to the highest, as coriolis-data
	// writes it.
	offersJSON := func(change map[string]int, extra ...offer) []byte {
		var offers []offer
		for _, e := range gamedata.AllEngineers() {
			for _, o := range gamedata.OffersOf(e.ID) {
				g := o.MaxGrade
				if v, ok := change[gamedata.OfferKey(o.EngineerID, o.Group)]; ok {
					g = v
				}
				if g > 0 {
					offers = append(offers, offer{offerKeyOf[o.Group], e.Name, g})
				}
			}
		}
		offers = append(offers, extra...)
		grades := map[string]map[int][]string{}
		for _, o := range offers {
			if grades[o.key] == nil {
				grades[o.key] = map[int][]string{}
			}
			for g := 1; g <= o.grade; g++ {
				grades[o.key][g] = append(grades[o.key][g], o.name)
			}
		}
		src := map[string]any{"xx": map[string]any{"blueprints": map[string]any{}, "modifications": []string{"mass"}}}
		for key, byGrade := range grades {
			gs := map[string]any{}
			for g, names := range byGrade {
				gs[fmt.Sprint(g)] = map[string]any{"engineers": names, "components": map[string]int{"Iron": 1}}
			}
			src[key] = map[string]any{"blueprints": map[string]any{"Some_Blueprint": map[string]any{"grades": gs}}}
		}
		b, err := json.Marshal(src)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	var tableOffers int
	for _, e := range gamedata.AllEngineers() {
		tableOffers += len(gamedata.OffersOf(e.ID))
	}

	t.Run("offers_every_key_maps_to_a_group", func(t *testing.T) {
		for key, g := range coriolisOfferGroups {
			if !g.Valid() {
				t.Errorf("key %s maps to %q, which is not a module group", key, g)
			}
		}
		for _, e := range gamedata.AllEngineers() {
			for _, o := range gamedata.OffersOf(e.ID) {
				if _, ok := offerKeyOf[o.Group]; !ok {
					t.Errorf("no coriolis-data key maps to %s, which the table offers", o.Group)
				}
			}
		}
	})
	t.Run("offers_matching", func(t *testing.T) {
		c, err := crossCheckEngineerOffers(offersJSON(nil), nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Rows != tableOffers || c.Compared != tableOffers || c.Unknown != 0 || c.Differences != 0 || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want %d pairs compared and nothing wrong", c, c.Problems, tableOffers)
		}
		want := fmt.Sprintf("cross-check engineer_offers: source=coriolis-data rows=%d compared=%d unknown=0 differences=0 accepted=0", tableOffers, tableOffers)
		if c.String() != want {
			t.Errorf("line %q, want %q", c.String(), want)
		}
	})
	t.Run("offers_spelled_their_way", func(t *testing.T) {
		src := offersJSON(map[string]int{"300100/frame_shift_drive": 0, "300260/multi_cannon": 0},
			offer{"fsd", "Felicty Farseer", 5}, offer{"mc", `Tod "The Blaster" McQuinn`, 5})
		c, err := crossCheckEngineerOffers(src, nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Compared != tableOffers || c.Unknown != 0 || c.Differences != 0 || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want the two names read as the table's", c, c.Problems)
		}
	})
	t.Run("offers_two_keys_of_one_group", func(t *testing.T) {
		src := offersJSON(nil, offer{"psg", "Lei Cheung", 5}, offer{"sg", "Lei Cheung", 4})
		c, err := crossCheckEngineerOffers(src, nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Compared != tableOffers+2 || len(c.Problems) != 1 || !strings.HasPrefix(c.Problems[0], "300120/shield_generator: max_grade is \"5\" here and \"4\"") {
			t.Errorf("got %v with problems %q, want each key compared and the one that differs reported", c, c.Problems)
		}
	})
	for _, tc := range []struct {
		name string
		src  []byte
		want string
	}{
		{"offers_wrong_grade", offersJSON(map[string]int{"300100/frame_shift_drive": 4}), `300100/frame_shift_drive: max_grade is "5" here and "4"`},
		{"offers_pair_not_in_table", offersJSON(nil, offer{"pl", "Felicity Farseer", 2}), `300100/pulse_laser: max_grade is "" here and "2"`},
		{"offers_pair_not_in_source", offersJSON(map[string]int{"300100/frame_shift_drive": 0}), `300100/frame_shift_drive: max_grade is "5" here and ""`},
		{"offers_unknown_engineer", offersJSON(nil, offer{"fsd", "Made Up", 5}), `fsd: engineer "Made Up"`},
		{"offers_unknown_key", offersJSON(nil, offer{"zz", "Felicity Farseer", 5}), "zz: a kind of module"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := crossCheckEngineerOffers(tc.src, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(c.Problems) != 1 || !strings.HasPrefix(c.Problems[0], tc.want) {
				t.Errorf("problems %q, want one that starts %q", c.Problems, tc.want)
			}
		})
	}
	t.Run("offers_unknown_are_counted", func(t *testing.T) {
		c, err := crossCheckEngineerOffers(offersJSON(nil, offer{"fsd", "Made Up", 5}, offer{"zz", "Felicity Farseer", 5}), nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Unknown != 2 {
			t.Errorf("unknown=%d, want 2", c.Unknown)
		}
	})
	t.Run("offers_accepted_difference", func(t *testing.T) {
		accepted := []gamedata.AcceptedDifference{
			{Source: "coriolis-data", Code: "300100/pulse_laser", Field: "max_grade", Ours: "", Theirs: "2", Reason: "test"},
			{Source: "coriolis-data", Code: "300100/thrusters", Field: "max_grade", Ours: "3", Theirs: "5", Reason: "test"},
			{Source: "fdevids", Code: "300100/pulse_laser", Field: "max_grade", Ours: "", Theirs: "2", Reason: "test"},
		}
		c, err := crossCheckEngineerOffers(offersJSON(nil, offer{"pl", "Felicity Farseer", 2}), accepted)
		if err != nil {
			t.Fatal(err)
		}
		if c.Differences != 1 || c.Accepted != 1 || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want one difference, accepted", c, c.Problems)
		}
		if len(c.Stale) != 1 || !strings.HasPrefix(c.Stale[0], "300100/thrusters") {
			t.Errorf("stale %q, want the unused accepted difference of this source", c.Stale)
		}
	})
	t.Run("frame_shift_drives", crossCheckFrameShiftDrivesLogic)
	t.Run("guardian_fsd_boosters", crossCheckGuardianFSDBoostersLogic)
	t.Run("ranks", crossCheckRanksLogic)
	t.Run("blueprints", crossCheckBlueprintsLogic)
	t.Run("experimental_effects", crossCheckEffectsLogic)
	t.Run("offers_bad_source", func(t *testing.T) {
		for _, src := range []string{"", "not json", "{}", `{"fsd": {"blueprints": {"X": {"grades": {"six": {"engineers": ["Felicity Farseer"]}}}}}}`,
			`{"fsd": {"blueprints": {"X": {"grades": {"9": {"engineers": ["Felicity Farseer"]}}}}}}`} {
			if _, err := crossCheckEngineerOffers([]byte(src), nil); err == nil {
				t.Errorf("source %q gave no error", src)
			}
		}
	})
}
