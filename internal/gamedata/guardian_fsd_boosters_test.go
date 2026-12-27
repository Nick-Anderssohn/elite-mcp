package gamedata

import "testing"

// checkGuardianFSDBoosterRows checks what is particular to the booster table:
// five rows, each a Guardian FSD booster of the module table.
func checkGuardianFSDBoosterRows(t *testing.T, rows []row) {
	if len(rows) != 5 {
		t.Errorf("%d rows, want 5", len(rows))
	}
	for _, r := range rows {
		if m, ok := ModuleByCode(r.fields["code"]); !ok || m.Group != "guardian_fsd_booster" {
			t.Errorf("line %d: %q is not a Guardian FSD booster in the module table", r.line, r.fields["code"])
		}
	}
}

// TestGuardianFSDBoosters checks the bonus of each size, that any form of a
// code is found, and that a code the table lacks is not.
func TestGuardianFSDBoosters(t *testing.T) {
	want := []GuardianFSDBooster{
		{"int_guardianfsdbooster_size1", 4},
		{"int_guardianfsdbooster_size2", 6},
		{"int_guardianfsdbooster_size3", 7.75},
		{"int_guardianfsdbooster_size4", 9.25},
		{"int_guardianfsdbooster_size5", 10.5},
	}
	rows := GuardianFSDBoosters()
	if len(rows) != len(want) {
		t.Fatalf("%d boosters, want %d", len(rows), len(want))
	}
	for i, w := range want {
		if rows[i] != w {
			t.Errorf("row %d is %+v, want %+v", i, rows[i], w)
		}
		if got, ok := GuardianFSDBoosterByCode(w.Code); !ok || got != w {
			t.Errorf("GuardianFSDBoosterByCode(%q) = %+v, %v, want %+v", w.Code, got, ok, w)
		}
	}
	if got, ok := GuardianFSDBoosterByCode("$Int_GuardianFSDBooster_Size5_Name;"); !ok || got != want[4] {
		t.Errorf("a wrapped code gives %+v, %v, want %+v", got, ok, want[4])
	}
	for _, code := range []string{"int_guardianfsdbooster_size6", "int_hyperdrive_size5_class5", ""} {
		if got, ok := GuardianFSDBoosterByCode(code); ok || got != (GuardianFSDBooster{}) {
			t.Errorf("GuardianFSDBoosterByCode(%q) = %+v, %v, want none", code, got, ok)
		}
	}
	rows[0].BonusLY = 99
	if GuardianFSDBoosters()[0].BonusLY == 99 {
		t.Error("GuardianFSDBoosters returns the table's own slice")
	}
}
