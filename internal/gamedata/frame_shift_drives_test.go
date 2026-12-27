package gamedata

import (
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/match"
)

// oneSourceDrives are the ordinary drives of class 8, whose maximum fuel no
// source but EDDI gives.
var oneSourceDrives = []string{
	"int_hyperdrive_size8_class1",
	"int_hyperdrive_size8_class2",
	"int_hyperdrive_size8_class3",
	"int_hyperdrive_size8_class4",
	"int_hyperdrive_size8_class5",
}

const (
	drive6A     = "int_hyperdrive_size6_class5"
	drive6ASCO  = "int_hyperdrive_overcharge_size6_class5"
	driveMkII   = "int_hyperdrive_overcharge_size8_class5_overchargebooster_mkii"
	drive2EFree = "int_hyperdrive_size2_class1_free"
)

// checkFrameShiftDriveRows checks what is particular to the drive table: 71
// rows, every code and alias a frame shift drive of the module table, one
// alias, the marked rows exactly the five that rest on one source, and the
// mark's one home the table, not the manifest.
func checkFrameShiftDriveRows(t *testing.T, rows []row) {
	if len(rows) != 71 {
		t.Errorf("%d rows, want 71", len(rows))
	}
	var aliases, marked []string
	for _, r := range rows {
		if a := r.fields["alias"]; a != "" {
			aliases = append(aliases, a)
		}
		if r.fields["max_fuel_one_source"] != "" {
			marked = append(marked, r.fields["code"])
		}
		for _, code := range []string{r.fields["code"], r.fields["alias"]} {
			if code == "" {
				continue
			}
			if m, ok := ModuleByCode(code); !ok || m.Group != "frame_shift_drive" {
				t.Errorf("line %d: %q is not a frame shift drive in the module table", r.line, code)
			}
		}
	}
	if !slices.Equal(aliases, []string{drive2EFree}) {
		t.Errorf("aliases %q, want %s alone", aliases, drive2EFree)
	}
	if !slices.Equal(marked, oneSourceDrives) {
		t.Errorf("rows marked as resting on one source %q, want %q", marked, oneSourceDrives)
	}
	man, err := readManifest(dataFiles)
	if err != nil {
		t.Fatal(err)
	}
	entry := man.Tables["frame_shift_drives"]
	if n := len(entry.UnsureRows); n != 0 {
		t.Errorf("the manifest lists %d unsure drives; the reason belongs in the table's own column alone", n)
	}
	if want := []string{"int_hyperdrive_overcharge_size8_class1"}; !slices.Equal(entry.HandWrittenRows, want) {
		t.Errorf("hand_written_rows = %q, want %q", entry.HandWrittenRows, want)
	}
}

// TestFrameShiftDriveByCode checks the figures of one row of each sort, that
// any form of a code is found, and that a code the table lacks is not.
func TestFrameShiftDriveByCode(t *testing.T) {
	for _, tc := range []struct {
		name, code string
		want       FrameShiftDrive
	}{
		{"5A_SCO", "int_hyperdrive_overcharge_size5_class5",
			FrameShiftDrive{Code: "int_hyperdrive_overcharge_size5_class5", Name: "5A SCO", FuelPower: 2.45, FuelMultiplier: 0.013, MaxFuelPerJump: 5.2, NeutronFactor: 4}},
		{"8E_SCO_written_by_hand", "int_hyperdrive_overcharge_size8_class1",
			FrameShiftDrive{Code: "int_hyperdrive_overcharge_size8_class1", Name: "8E SCO", FuelPower: 2.9, FuelMultiplier: 0.008, MaxFuelPerJump: 13.6, NeutronFactor: 4}},
		{"8A_Mk_II", driveMkII,
			FrameShiftDrive{Code: driveMkII, Name: "8A Mk II", FuelPower: 2.5025, FuelMultiplier: 0.011, MaxFuelPerJump: 6.8, NeutronFactor: 6}},
		{"alias_of_the_2E", drive2EFree,
			FrameShiftDrive{Code: "int_hyperdrive_size2_class1", Name: "2E", FuelPower: 2, FuelMultiplier: 0.011, MaxFuelPerJump: 0.6, NeutronFactor: 4}},
		{"wrapped_with_capitals", "$Int_Hyperdrive_Size6_Class5_Name;",
			FrameShiftDrive{Code: drive6A, Name: "6A", FuelPower: 2.6, FuelMultiplier: 0.012, MaxFuelPerJump: 8, NeutronFactor: 4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, ok := FrameShiftDriveByCode(tc.code); !ok || got != tc.want {
				t.Errorf("FrameShiftDriveByCode(%q) = %+v, %v, want %+v", tc.code, got, ok, tc.want)
			}
		})
	}
	for name, code := range map[string]string{
		"class_the_table_lacks": "int_hyperdrive_overcharge_size9_class5",
		"another_module":        "int_powerplant_size5_class5",
		"empty":                 "",
	} {
		t.Run(name, func(t *testing.T) {
			if got, ok := FrameShiftDriveByCode(code); ok || got != (FrameShiftDrive{}) {
				t.Errorf("FrameShiftDriveByCode(%q) = %+v, %v, want none", code, got, ok)
			}
		})
	}
}

// TestDriveConstantsFollowTheirRule checks the fuel power and multiplier of
// every row against the rule the sources give: a power for each class and a
// multiplier for each family and rating. So one row that was copied wrong is
// seen.
func TestDriveConstantsFollowTheirRule(t *testing.T) {
	power := map[byte]float64{'2': 2, '3': 2.15, '4': 2.3, '5': 2.45, '6': 2.6, '7': 2.75, '8': 2.9}
	multiplier := map[string]map[byte]float64{
		"":     {'E': 0.011, 'D': 0.01, 'C': 0.008, 'B': 0.01, 'A': 0.012},
		" SCO": {'E': 0.008, 'D': 0.012, 'C': 0.012, 'B': 0.012, 'A': 0.013},
	}
	checked := 0
	for _, d := range FrameShiftDrives() {
		if d.Code == driveMkII {
			continue
		}
		class, rating, family := d.Name[0], d.Name[1], d.Name[2:]
		if d.FuelPower != power[class] || d.FuelMultiplier != multiplier[family][rating] || d.NeutronFactor != 4 {
			t.Errorf("%s: power %v, multiplier %v, neutron factor %v, want %v, %v and 4",
				d.Name, d.FuelPower, d.FuelMultiplier, d.NeutronFactor, power[class], multiplier[family][rating])
		}
		checked++
	}
	if checked != 70 {
		t.Errorf("%d drives checked, want 70", checked)
	}
}

// TestMaxFuelRestsOnOneSource checks that exactly the five ordinary drives of
// class 8 say that their maximum fuel rests on one source.
func TestMaxFuelRestsOnOneSource(t *testing.T) {
	var marked []string
	for _, d := range FrameShiftDrives() {
		if d.MaxFuelOneSource != "" {
			marked = append(marked, d.Code)
		}
	}
	if !slices.Equal(marked, oneSourceDrives) {
		t.Errorf("marked %q, want %q", marked, oneSourceDrives)
	}
}

// TestFindFrameShiftDrive checks the typed names of a drive: what each finds,
// and what finds none.
func TestFindFrameShiftDrive(t *testing.T) {
	for _, tc := range []struct {
		name  string
		code  string
		typed []string
	}{
		{"N1_6A_SCO", drive6ASCO, []string{
			"6A SCO", "6a sco", "SCO 6A", "6A FSD SCO", "6A FSD (SCO)",
			"6A Frame Shift Drive with Supercruise Overcharge", drive6ASCO,
			// Beyond the plain forms: a wrapped code, words run together.
			" $Int_Hyperdrive_Overcharge_Size6_Class5_Name; ", "6ASCO", "6-A SCO",
		}},
		{"N2_ordinary_6A", drive6A, []string{"6A", "6A FSD", "6A Frame Shift Drive", "fsd, 6a"}},
		{"N3_8A_Mk_II", driveMkII, []string{
			"8A Mk II", "8A MkII", "8A SCO Mk II",
			"8A Supercharge Optimized Frame Shift Drive with Supercruise Overcharge",
			"Mk II 8A SCO", "8AMkII",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, typed := range tc.typed {
				t.Run(typed, func(t *testing.T) {
					d, ok, suggestions := FindFrameShiftDrive(typed)
					if !ok || d.Code != tc.code || suggestions != nil {
						t.Errorf("FindFrameShiftDrive(%q) = %+v, %v, %q, want %s", typed, d, ok, suggestions, tc.code)
					}
				})
			}
		})
	}
	names := FrameShiftDriveNames()
	t.Run("N4_none", func(t *testing.T) {
		for _, tc := range []struct {
			name, typed string
			// suggests is a name that must be among the closest, or "" when
			// none has to be offered.
			suggests string
		}{
			{"6F", "6F", "6A"},
			{"9A_SCO", "9A SCO", "6A SCO"},
			{"6A_Mk_II", "6A Mk II", "8A Mk II"},
			{"SCO", "SCO", ""},
			{"FSD", "FSD", ""},
			{"5A_SCO_V1", "5A SCO V1", "5A SCO"},
			{"6A_power_plant", "6A power plant", "6A"},
			{"empty", "", ""},
			{"two_classes", "5A 6A SCO", ""},
			{"Mk_without_II", "8A Mk", ""},
			{"Mk_I", "8A Mk I", ""},
			{"only_punctuation", " - ", ""},
			{"9A_in_full", "9A Frame Shift Drive with Supercruise Overcharge", "6A SCO"},
			{"a_code_the_table_lacks", "int_hyperdrive_overcharge_size9_class5", ""},
		} {
			t.Run(tc.name, func(t *testing.T) {
				d, ok, suggestions := FindFrameShiftDrive(tc.typed)
				if ok || d != (FrameShiftDrive{}) {
					t.Errorf("FindFrameShiftDrive(%q) found %+v, want none", tc.typed, d)
				}
				if len(suggestions) > match.MaxSuggestions {
					t.Errorf("%d names suggested, want at most %d", len(suggestions), match.MaxSuggestions)
				}
				for _, s := range suggestions {
					if !slices.Contains(names, s) {
						t.Errorf("%q is suggested and is no name of the table", s)
					}
				}
				if tc.suggests != "" && !slices.Contains(suggestions, tc.suggests) {
					t.Errorf("suggested %q, want %q among them", suggestions, tc.suggests)
				}
			})
		}
	})
}

// TestEveryDriveNameFindsItsRow checks that each of the 71 names finds its own
// row, and so does the name the module table gives the drive with its class
// and rating before it: the words FindFrameShiftDrive knows are all the
// module table uses.
func TestEveryDriveNameFindsItsRow(t *testing.T) {
	names, drives := FrameShiftDriveNames(), FrameShiftDrives()
	if len(names) != 71 || len(drives) != 71 {
		t.Fatalf("%d names and %d drives, want 71 of each", len(names), len(drives))
	}
	for i, want := range drives {
		if names[i] != want.Name {
			t.Errorf("name %d is %q, want the row's %q", i, names[i], want.Name)
		}
		m, ok := ModuleByCode(want.Code)
		if !ok {
			t.Fatalf("%s is not in the module table", want.Code)
		}
		for _, typed := range []string{names[i], want.Name[:2] + " " + m.Name} {
			if got, ok, _ := FindFrameShiftDrive(typed); !ok || got != want {
				t.Errorf("FindFrameShiftDrive(%q) = %+v, %v, want %+v", typed, got, ok, want)
			}
		}
	}
	names[0], drives[0].Name = "changed", "changed"
	if FrameShiftDriveNames()[0] == "changed" || FrameShiftDrives()[0].Name == "changed" {
		t.Error("a caller can change the table through what it returns")
	}
}
