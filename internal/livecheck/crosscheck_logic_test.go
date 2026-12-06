package livecheck

import (
	"fmt"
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
}
