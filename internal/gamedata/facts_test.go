package gamedata

import (
	"slices"
	"testing"
)

// TestStockPowerCapacity checks the stock power plant table: every row has a
// capacity, the _free alias gives its row's, every form of a code is found,
// and an unknown code is not.
func TestStockPowerCapacity(t *testing.T) {
	codes := StockPowerPlantCodes()
	if len(codes) != 42 {
		t.Fatalf("%d power plants, want 42", len(codes))
	}
	for _, code := range codes {
		if mw, ok := StockPowerCapacity(code); !ok || mw <= 0 {
			t.Errorf("StockPowerCapacity(%q) = %v, %v, want a positive capacity", code, mw, ok)
		}
	}
	if slices.Contains(codes, "int_powerplant_size2_class1_free") {
		t.Error("the alias is listed as a row of its own")
	}
	for code, want := range map[string]float64{
		"int_powerplant_size2_class1":        6.4,
		"Int_PowerPlant_Size2_Class1_free":   6.4,
		"$int_powerplant_size5_class5_name;": 20.4,
		"Int_Powerplant_Size8_Class5":        36,
		"int_guardianpowerplant_size2":       12.7,
		"Int_GuardianPowerplant_Size8":       47.5,
	} {
		if mw, ok := StockPowerCapacity(code); !ok || mw != want {
			t.Errorf("StockPowerCapacity(%q) = %v, %v, want %v", code, mw, ok, want)
		}
	}
	for _, code := range []string{"int_powerplant_size9_class1", "int_hyperdrive_size5_class5", ""} {
		if mw, ok := StockPowerCapacity(code); ok {
			t.Errorf("StockPowerCapacity(%q) = %v, want not found", code, mw)
		}
	}
	codes[0] = "changed"
	if StockPowerPlantCodes()[0] == "changed" {
		t.Error("StockPowerPlantCodes returns the table's own slice")
	}
}

// TestStarClass checks the star class table on each sort of code.
func TestStarClass(t *testing.T) {
	type want struct {
		star  bool
		kind  string
		scoop bool
	}
	for _, tc := range []struct {
		name  string
		codes map[string]want
	}{
		{"main_sequence", map[string]want{
			"K": {true, "k", true}, "G": {true, "g", true}, "M": {true, "m", true},
			"O": {true, "o", true}, "a": {true, "a", true},
			"L": {true, "brown_dwarf", false}, "TTS": {true, "t_tauri", false}, "AeBe": {true, "herbig_ae_be", false},
		}},
		{"giant", map[string]want{
			"K_OrangeGiant": {true, "k", true}, "M_RedSuperGiant": {true, "m", true},
			"M_RedGiant": {true, "m", true}, "A_BlueWhiteSuperGiant": {true, "a", true},
		}},
		{"white_dwarf", map[string]want{
			"D": {true, "white_dwarf", false}, "DA": {true, "white_dwarf", false}, "DAZ": {true, "white_dwarf", false},
		}},
		{"neutron_star", map[string]want{
			"N": {true, "neutron_star", false},
		}},
		{"not_a_star", map[string]want{
			"Nebula": {false, "", false}, "RoguePlanet": {false, "", false}, "StellarRemnantNebula": {false, "", false},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for code, w := range tc.codes {
				sc, ok := StarClassOf(code)
				if !ok {
					t.Errorf("StarClassOf(%q) is not found", code)
					continue
				}
				if sc.Code != Normalize(code) || sc.IsStar != w.star || sc.Kind != w.kind || sc.Scoopable != w.scoop {
					t.Errorf("StarClassOf(%q) = %+v, want star %v kind %q scoopable %v", code, sc, w.star, w.kind, w.scoop)
				}
			}
		})
	}
	t.Run("unknown", func(t *testing.T) {
		for _, code := range []string{"Q", "", "K_YellowGiant"} {
			if sc, ok := StarClassOf(code); ok {
				t.Errorf("StarClassOf(%q) = %+v, want not found", code, sc)
			}
		}
	})
	all := StarClasses()
	if len(all) == 0 {
		t.Fatal("StarClasses is empty")
	}
	all[0].Kind = "changed"
	if StarClasses()[0].Kind == "changed" {
		t.Error("StarClasses returns the table's own slice")
	}
}
