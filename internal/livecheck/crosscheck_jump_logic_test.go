package livecheck

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The code of an ordinary class 8 drive, which the table marks as resting on
// one source, and of an ordinary row of each table.
const (
	crossMarkedDrive = "int_hyperdrive_size8_class5"
	crossDrive       = "int_hyperdrive_overcharge_size5_class5"
	crossBooster     = "int_guardianfsdbooster_size3"
)

// crossDriveChange is what a source built by hand gives in place of the
// table's figures of one drive.
type crossDriveChange struct {
	leaveOut              bool
	power, mult, maxFuelT float64
}

// crossCheckFrameShiftDrivesLogic hands the drives' comparison sources built
// by hand from the table: one set that matches, written as each source writes
// it, and one with each thing it looks at planted wrong.
func crossCheckFrameShiftDrivesLogic(t *testing.T) {
	type changes map[string]crossDriveChange
	// each calls add with every row a source gives: every row of the table but
	// the marked ones, and those the changes say.
	each := func(change changes, add func(code string, power, mult, maxFuelT float64)) {
		for _, d := range gamedata.FrameShiftDrives() {
			v, changed := change[d.Code]
			switch {
			case changed && !v.leaveOut:
				add(d.Code, v.power, v.mult, v.maxFuelT)
			case !changed && d.MaxFuelOneSource == "":
				add(d.Code, d.FuelPower, d.FuelMultiplier, d.MaxFuelPerJump)
			}
		}
	}
	// coriolis writes frame_shift_drive.json: the rows, the entry that is not
	// a module, and a pre-engineered drive under the ordinary one's code with
	// another multiplier.
	coriolis := func(change changes, extra ...string) []byte {
		parts := []string{
			`{"symbol": "Int_Missing_Hyperdrive", "fuelpower": 0, "fuelmul": 0, "maxfuel": 0}`,
			`{"symbol": "Int_Hyperdrive_Overcharge_Size5_Class5", "fuelpower": 2.45, "fuelmul": 0.012, "maxfuel": 5.2, "preEngineered": {"grade": 5}}`,
		}
		each(change, func(code string, power, mult, maxFuelT float64) {
			parts = append(parts, fmt.Sprintf(`{"symbol": %q, "fuelpower": %v, "fuelmul": %v, "maxfuel": %v}`, strings.ToUpper(code[:1])+code[1:], power, mult, maxFuelT))
		})
		return []byte(`{"fsd": [` + strings.Join(append(parts, extra...), ",") + `]}`)
	}
	// edsy writes eddb.js: the rows, the marked drives commented out with a
	// blank for the maximum fuel, and an entry that is no drive.
	edsy := func(change changes, extra ...string) []byte {
		lines := []string{"var eddb = {", "\t\t9 : { mtype:'x', maxfuel: 1.0, fdname:'special_not_a_drive' },"}
		each(change, func(code string, power, mult, maxFuelT float64) {
			lines = append(lines, fmt.Sprintf("\t\t1 : { mtype:'cfsd', scofuel:0.08, maxfuel:%5.2f, fuelmul:%5.3f, fuelpower:%6.4f, fdname:'%s' },", maxFuelT, mult, power, code))
		})
		for _, d := range gamedata.FrameShiftDrives() {
			if d.MaxFuelOneSource != "" {
				lines = append(lines, fmt.Sprintf("\t//\t2 : { mtype:'cfsd', maxfuel:     , fuelmul:%5.3f, fuelpower:%4.2f, fdname:'%s' },", d.FuelMultiplier, d.FuelPower, d.Code))
			}
		}
		return []byte(strings.Join(append(lines, extra...), "\n") + "\n}\n")
	}
	// outfitting writes outfitting.csv: every drive, the alias of one, another
	// module, and the codes given.
	outfitting := func(extra ...string) []byte {
		lines := []string{"id,symbol,category,name", "1,Int_Powerplant_Size2_Class1,standard,Power Plant", "2,Int_Hyperdrive_Size2_Class1_free,standard,Frame Shift Drive"}
		for _, d := range gamedata.FrameShiftDrives() {
			extra = append(extra, d.Code)
		}
		for _, code := range extra {
			lines = append(lines, "3,"+code+",standard,Frame Shift Drive")
		}
		return []byte(strings.Join(lines, "\n") + "\n")
	}
	gained := changes{crossMarkedDrive: {power: 2.9, mult: 0.012, maxFuelT: 20.4}}

	t.Run("matching", func(t *testing.T) {
		c, err := crossCheckFrameShiftDrives(coriolis(nil), edsy(nil), outfitting(), nil)
		if err != nil {
			t.Fatal(err)
		}
		want := "cross-check frame_shift_drives: source=coriolis-data,edsy,fdevids rows=71 compared=66 unknown=0 differences=0 accepted=0 edsy_compared=66 fdevids_codes=72"
		if c.String() != want || len(c.Problems) != 0 || len(c.Gained) != 0 {
			t.Errorf("got %v with problems %q and gained %q, want %s and nothing wrong", c, c.Problems, c.Gained, want)
		}
	})
	leftOut := changes{crossDrive: {leaveOut: true}}
	for _, tc := range []struct {
		name                       string
		coriolis, edsy, outfitting []byte
		want                       []string // how each problem starts, in order
	}{
		{"wrong_power_in_coriolis", coriolis(changes{crossDrive: {power: 2.6, mult: 0.013, maxFuelT: 5.2}}), edsy(nil), outfitting(), []string{crossDrive + ": fuel_power"}},
		{"wrong_multiplier_in_coriolis", coriolis(changes{crossDrive: {power: 2.45, mult: 0.012, maxFuelT: 5.2}}), edsy(nil), outfitting(), []string{crossDrive + ": fuel_multiplier"}},
		{"wrong_max_fuel_in_coriolis", coriolis(changes{crossDrive: {power: 2.45, mult: 0.013, maxFuelT: 5.3}}), edsy(nil), outfitting(), []string{crossDrive + ": max_fuel_t"}},
		{"wrong_power_in_edsy", coriolis(nil), edsy(changes{crossDrive: {power: 2.6, mult: 0.013, maxFuelT: 5.2}}), outfitting(), []string{crossDrive + ": fuel_power"}},
		{"wrong_multiplier_in_edsy", coriolis(nil), edsy(changes{crossDrive: {power: 2.45, mult: 0.012, maxFuelT: 5.2}}), outfitting(), []string{crossDrive + ": fuel_multiplier"}},
		{"wrong_max_fuel_in_edsy", coriolis(nil), edsy(changes{crossDrive: {power: 2.45, mult: 0.013, maxFuelT: 5.3}}), outfitting(), []string{crossDrive + ": max_fuel_t"}},
		{"code_only_fdevids_lists", coriolis(nil), edsy(nil), outfitting("Int_Hyperdrive_Overcharge_Size9_Class5"), []string{madeUpDrive + ": in fdevids, not in the table"}},
		{"family_only_fdevids_lists", coriolis(nil), edsy(nil), outfitting("Int_Hyperdrive_MadeUp_Size5_Class5"), []string{"int_hyperdrive_madeup_size5_class5: in fdevids"}},
		{"row_no_source_has", coriolis(leftOut), edsy(leftOut), outfitting(), []string{crossDrive + ": not in coriolis-data", crossDrive + ": not in edsy"}},
		{"row_not_in_coriolis", coriolis(leftOut), edsy(nil), outfitting(), []string{crossDrive + ": not in coriolis-data"}},
		{"row_not_in_edsy", coriolis(nil), edsy(leftOut), outfitting(), []string{crossDrive + ": not in edsy"}},
		{"code_only_coriolis_lists", coriolis(nil, `{"symbol": "Int_Hyperdrive_Overcharge_Size9_Class5", "fuelpower": 3, "fuelmul": 0.013, "maxfuel": 30}`), edsy(nil), outfitting(),
			[]string{madeUpDrive + ": in coriolis-data, not in the table"}},
		{"code_only_edsy_lists", coriolis(nil), edsy(nil, "\t\t3 : { maxfuel:30.00, fuelmul:0.013, fuelpower:3.00, fdname:'Int_Hyperdrive_Overcharge_Size9_Class5' },"), outfitting(),
			[]string{madeUpDrive + ": in edsy, not in the table"}},
		{"marked_row_gained_with_another_figure", coriolis(changes{crossMarkedDrive: {power: 2.9, mult: 0.012, maxFuelT: 20}}), edsy(nil), outfitting(),
			[]string{crossMarkedDrive + ": max_fuel_t"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := crossCheckFrameShiftDrives(tc.coriolis, tc.edsy, tc.outfitting, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.EqualFunc(c.Problems, tc.want, strings.HasPrefix) {
				t.Errorf("problems %q, want ones that start %q", c.Problems, tc.want)
			}
		})
	}
	t.Run("marked_row_gained", func(t *testing.T) {
		c, err := crossCheckFrameShiftDrives(coriolis(gained), edsy(gained), outfitting(), nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Compared != 67 || c.EDSYCompared != 67 || len(c.Problems) != 0 || len(c.Gained) != 2 {
			t.Errorf("got %v with problems %q and gained %q, want the row compared with both and noted", c, c.Problems, c.Gained)
		}
	})
	t.Run("accepted_difference", func(t *testing.T) {
		accepted := []gamedata.AcceptedDifference{
			{Source: "edsy", Code: crossDrive, Field: "max_fuel_t", Ours: "5.2", Theirs: "5.3", Reason: "test"},
			{Source: "coriolis-data", Code: crossDrive, Field: "max_fuel_t", Ours: "5.2", Theirs: "5.3", Reason: "test"},
		}
		c, err := crossCheckFrameShiftDrives(coriolis(nil), edsy(changes{crossDrive: {power: 2.45, mult: 0.013, maxFuelT: 5.3}}), outfitting(), accepted)
		if err != nil {
			t.Fatal(err)
		}
		if c.Differences != 1 || c.Accepted != 1 || len(c.Problems) != 0 || len(c.Stale) != 1 || !strings.HasSuffix(c.Stale[0], "coriolis-data") {
			t.Errorf("got %v with problems %q and stale %q, want one difference accepted and the other stale", c, c.Problems, c.Stale)
		}
	})
	t.Run("bad_source", func(t *testing.T) {
		good := outfitting()
		for name, src := range map[string][3][]byte{
			"not JSON":              {[]byte("not json"), edsy(nil), good},
			"a drive lacks figures": {coriolis(nil, `{"symbol": "Int_Hyperdrive_Size9_Class1", "fuelpower": 2, "fuelmul": 0.01}`), edsy(nil), good},
			"an ordinary drive given twice": {coriolis(nil, `{"symbol": "Int_Hyperdrive_Overcharge_Size5_Class5", "fuelpower": 2.45, "fuelmul": 0.012, "maxfuel": 5.2}`),
				edsy(nil), good},
			"no symbol column": {coriolis(nil), edsy(nil), []byte("id,name\n1,x\n")},
			"a broken row":     {coriolis(nil), edsy(nil), []byte("id,symbol\n1\n")},
			"no drive listed":  {coriolis(nil), edsy(nil), []byte("id,symbol\n1,Int_Powerplant_Size2_Class1\n")},
		} {
			if _, err := crossCheckFrameShiftDrives(src[0], src[1], src[2], nil); err == nil {
				t.Errorf("%s gave no error", name)
			}
		}
	})
}

// crossCheckGuardianFSDBoostersLogic hands the boosters' comparison sources
// built by hand from the table: one pair that matches and one with each thing
// it looks at planted wrong.
func crossCheckGuardianFSDBoostersLogic(t *testing.T) {
	// each calls add with every row of the table, but for the bonuses changed;
	// a bonus of -1 leaves the row out.
	each := func(change map[string]float64, add func(code string, bonus float64)) {
		for _, b := range gamedata.GuardianFSDBoosters() {
			bonus := b.BonusLY
			if v, ok := change[b.Code]; ok {
				bonus = v
			}
			if bonus >= 0 {
				add(b.Code, bonus)
			}
		}
	}
	coriolis := func(change map[string]float64, extra ...string) []byte {
		var parts []string
		each(change, func(code string, bonus float64) {
			parts = append(parts, fmt.Sprintf(`{"symbol": %q, "jumpboost": %v}`, strings.ToUpper(code[:1])+code[1:], bonus))
		})
		return []byte(`{"gfsb": [` + strings.Join(append(parts, extra...), ",") + `]}`)
	}
	edsy := func(change map[string]float64) []byte {
		lines := []string{"var eddb = {"}
		each(change, func(code string, bonus float64) {
			lines = append(lines, fmt.Sprintf("\t\t1 : { mtype:'ifsdb', jumpbst:%5.2f, limit:'ifsdb', fdname:'%s' }, // tech broker", bonus, code))
		})
		return []byte(strings.Join(lines, "\n") + "\n}\n")
	}

	t.Run("matching", func(t *testing.T) {
		c, err := crossCheckGuardianFSDBoosters(coriolis(nil), edsy(nil), nil)
		if err != nil {
			t.Fatal(err)
		}
		want := "cross-check guardian_fsd_boosters: source=coriolis-data,edsy rows=5 compared=5 unknown=0 differences=0 accepted=0 edsy_compared=5"
		if c.String() != want || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want %s and nothing wrong", c, c.Problems, want)
		}
	})
	wrong, leftOut := map[string]float64{crossBooster: 8}, map[string]float64{crossBooster: -1}
	for _, tc := range []struct {
		name           string
		coriolis, edsy []byte
		want           []string // how each problem starts, in order
	}{
		{"wrong_in_coriolis", coriolis(wrong), edsy(nil), []string{crossBooster + ": bonus_ly"}},
		{"wrong_in_edsy", coriolis(nil), edsy(wrong), []string{crossBooster + ": bonus_ly"}},
		{"row_no_source_has", coriolis(leftOut), edsy(leftOut), []string{crossBooster + ": not in coriolis-data", crossBooster + ": not in edsy"}},
		{"code_the_table_lacks", coriolis(nil, `{"symbol": "Int_GuardianFSDBooster_Size6", "jumpboost": 12}`), edsy(nil), []string{madeUpBooster + ": in coriolis-data"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := crossCheckGuardianFSDBoosters(tc.coriolis, tc.edsy, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.EqualFunc(c.Problems, tc.want, strings.HasPrefix) {
				t.Errorf("problems %q, want ones that start %q", c.Problems, tc.want)
			}
		})
	}
	t.Run("bad_source", func(t *testing.T) {
		for _, src := range []string{"not json", `{"gfsb": [{"symbol": "Int_GuardianFSDBooster_Size1"}]}`} {
			if _, err := crossCheckGuardianFSDBoosters([]byte(src), edsy(nil), nil); err == nil {
				t.Errorf("source %q gave no error", src)
			}
		}
	})
}
