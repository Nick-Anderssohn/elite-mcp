package livecheck

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// The codes of the made-up ships' drives and booster. The codes are the
// game's own.
const (
	jumpDrive5ASCO = "int_hyperdrive_overcharge_size5_class5"
	jumpDrive8A    = "int_hyperdrive_size8_class5" // its maximum fuel rests on one source
	jumpBooster5   = "int_guardianfsdbooster_size5"
)

// The MAX ranges of the made-up ship, 400 t unladen with a main tank of 32 t
// and a 5A SCO drive, for some optimal masses. Each was worked out apart from
// the project's code, from the formula the plan gives.
const (
	rangeStock1175        = 33.452897 // no engineering
	rangeStock1175Lighter = 38.161920 // 350 t unladen, a main tank of 16 t
	rangeStock1200Lighter = 38.973875 // the same with an optimal mass that is not the drive's
	rangeStock1175Booster = 43.952897
	rangeOwn1500          = 42.705826
	rangeOwn1800          = 51.246991
	rangeOwn1800Fuel572   = 53.211606 // and a maximum fuel of its own, 5.72 t
	rangeMadeUp           = 20.25     // the range of no figures here
)

// TestLiveJumpFiguresLogic checks the check of the jump figures on folders
// built by hand: a matching folder passes; each thing it asserts, planted
// wrong, fails it and nothing else; each line it only reports is counted and
// fails nothing, though its range does not agree; and Tracker.JumpShip gives
// the same figures through the real reader. Every ship and figure is made up.
func TestLiveJumpFiguresLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	start := []string{
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at}.Line(),
		journaltest.LoadGame{At: at}.Line(),
		journaltest.Location{At: sec(1), Docked: true}.Line(),
		journaltest.Missions{At: sec(1)}.Line(),
	}

	// own is the engineering of a drive with the modified values given, by
	// label.
	own := func(values ...journaltest.Modifier) *journaltest.Engineering {
		return &journaltest.Engineering{BlueprintID: journaltest.FSDLongRangeGrade5, Level: 5, Quality: 1, Modifiers: values}
	}
	mass := func(tonnes float64) journaltest.Modifier {
		return journaltest.Modifier{Label: "FSDOptimalMass", Value: tonnes, OriginalValue: 1175}
	}
	maxFuel := journaltest.Modifier{Label: "MaxFuelPerJump", Value: 5.72, OriginalValue: 5.2}
	drive := func(code string, e *journaltest.Engineering) journaltest.Module {
		return journaltest.Module{Slot: journaltest.DefaultCraftSlot, Item: code, Engineering: e}
	}
	stock := drive(jumpDrive5ASCO, nil)
	booster := journaltest.Module{Slot: "Slot03_Size5", Item: jumpBooster5}
	// line is a loadout line of the made-up ship at second n, with a jump
	// range and its modules.
	line := func(n int, maxRange float64, modules ...journaltest.Module) journaltest.Loadout {
		return journaltest.Loadout{At: sec(n), UnladenMass: 400, FuelMain: 32, MaxJumpRange: maxRange, Modules: modules}
	}
	roll := func(n int, optimalMass float64) string {
		return journaltest.EngineerCraft{At: sec(n), Module: jumpDrive5ASCO, Engineering: *own(mass(optimalMass))}.Line()
	}
	// another is a second ship of the player's, lighter and with a smaller
	// tank, that has the same stock drive.
	another := func(n int, maxRange float64) []string {
		l := line(n, maxRange, stock)
		l.Ship, l.ShipID, l.UnladenMass, l.FuelMain = journaltest.DefaultOtherShip, journaltest.DefaultOtherShipID, 350, 16
		return []string{journaltest.ShipyardSwap{At: sec(n)}.Line(), l.Line()}
	}
	// matching is the matching folder: a stock drive, a roll on it, the line
	// that agrees with the roll, and a second ship with the same stock drive.
	matching := slices.Concat(start, []string{
		line(2, rangeStock1175, stock).Line(),
		roll(3, 1500),
		line(4, rangeOwn1500, drive(jumpDrive5ASCO, own(mass(1500)))).Line(),
	}, another(5, rangeStock1175Lighter))
	matched := jumpCount{Lines: 3, Engineered: 1, EngineeredAgreeing: 1, Stock: 2, StockAgreeing: 2, StockDrives: 1,
		Held: 1, HeldAgreeing: 1, Rolled: 1}
	// with returns the matching folder and more lines after it, on the second
	// ship but for a line that names another.
	with := func(more ...string) []string { return slices.Concat(matching, more) }
	// also returns the counts of the matching folder, changed.
	also := func(change func(c *jumpCount)) jumpCount {
		c := matched
		change(&c)
		return c
	}
	// newShip is a loadout line at second 10 of a third ship, whose loadout
	// was not held.
	newShip := func(maxRange float64, change func(*journaltest.Loadout), modules ...journaltest.Module) string {
		l := line(10, maxRange, modules...)
		l.ShipID = 3
		if change != nil {
			change(&l)
		}
		return l.Line()
	}
	off := func(m journaltest.Module) journaltest.Module {
		m.Off = true
		return m
	}
	setAside := also(func(c *jumpCount) { c.Lines, c.SetAside = 4, 1 })

	cases := []struct {
		name  string
		lines []string
		want  jumpCount
		// fails is how each failure starts, in order; none when the folder
		// passes.
		fails []string
	}{
		{name: "matching", lines: matching, want: matched},
		{
			// A booster and a maximum fuel of the drive's own are in the range.
			name: "booster_and_own_fuel_match",
			lines: with(newShip(rangeStock1175Booster, nil, stock, booster),
				newShip(rangeOwn1800Fuel572, func(l *journaltest.Loadout) { l.ShipID = 4 }, drive(jumpDrive5ASCO, own(mass(1800), maxFuel)))),
			want: also(func(c *jumpCount) {
				c.Lines, c.Stock, c.StockAgreeing, c.Engineered, c.EngineeredAgreeing = 5, 3, 3, 2, 2
			}),
		},
		{
			name:  "engineered_range_not_the_games",
			lines: with(newShip(rangeOwn1800*1.0001, nil, drive(jumpDrive5ASCO, own(mass(1800))))),
			want:  also(func(c *jumpCount) { c.Lines, c.Engineered = 4, 2 }),
			fails: []string{"engineered: the figures give the game's own range for 1 of 2 lines"},
		},
		{
			name: "stock_drive_with_two_optimal_masses",
			lines: slices.Concat(matching[:len(matching)-2],
				another(5, rangeStock1200Lighter)),
			want:  also(func(c *jumpCount) { c.StockAgreeing = 1 }),
			fails: []string{"stock: 1 of 2 lines"},
		},
		{
			name: "held_after_a_roll_not_the_next_lines",
			lines: slices.Concat(start, []string{
				line(2, rangeStock1175, stock).Line(),
				roll(3, 1500),
				line(4, rangeOwn1800, drive(jumpDrive5ASCO, own(mass(1800)))).Line(),
			}),
			want:  jumpCount{Lines: 2, Engineered: 1, EngineeredAgreeing: 1, Stock: 1, StockAgreeing: 1, StockDrives: 1, Held: 1, Rolled: 1},
			fails: []string{"held: the figures held before 1 of 1 lines"},
		},
		{
			// The optimal mass agrees and the maximum fuel does not.
			name: "held_fuel_not_the_next_lines",
			lines: slices.Concat(start, []string{
				line(2, rangeStock1175, stock).Line(),
				roll(3, 1800),
				line(4, rangeOwn1800Fuel572, drive(jumpDrive5ASCO, own(mass(1800), maxFuel))).Line(),
			}),
			want:  jumpCount{Lines: 2, Engineered: 1, EngineeredAgreeing: 1, Stock: 1, StockAgreeing: 1, StockDrives: 1, Held: 1, Rolled: 1},
			fails: []string{"held: the figures held before 1 of 1 lines"},
		},
		{
			name:  "no_engineered_line",
			lines: slices.Concat(start, []string{line(2, rangeStock1175, stock).Line()}),
			want:  jumpCount{Lines: 1, Stock: 1, StockAgreeing: 1, StockDrives: 1},
			fails: []string{"engineered: 0 lines", "rolled: 0 lines"},
		},
		{
			name: "no_stock_line",
			lines: slices.Concat(start, []string{
				line(2, rangeOwn1500, drive(jumpDrive5ASCO, own(mass(1500)))).Line(),
				roll(3, 1800),
				line(4, rangeOwn1800, drive(jumpDrive5ASCO, own(mass(1800)))).Line(),
			}),
			want:  jumpCount{Lines: 2, Engineered: 2, EngineeredAgreeing: 2, Held: 1, HeldAgreeing: 1, Rolled: 1},
			fails: []string{"stock: 0 lines"},
		},
		{
			// A roll on another module is no roll on the drive.
			name: "no_drive_rolled",
			lines: slices.Concat(start, []string{
				line(2, rangeOwn1500, drive(jumpDrive5ASCO, own(mass(1500)))).Line(),
				journaltest.EngineerCraft{At: sec(3), Slot: "PowerPlant", Module: "int_powerplant_size2_class1"}.Line(),
				line(4, rangeOwn1500, drive(jumpDrive5ASCO, own(mass(1500)))).Line(),
			}, another(5, rangeStock1175Lighter)),
			want: jumpCount{Lines: 3, Engineered: 2, EngineeredAgreeing: 2, Stock: 1, StockAgreeing: 1, StockDrives: 1,
				Held: 1, HeldAgreeing: 1},
			fails: []string{"rolled: 0 lines"},
		},
		{
			// A roll before the ship's last line but one is not counted again.
			name: "roll_of_an_earlier_line",
			lines: slices.Concat(matching[:len(matching)-2], []string{
				line(5, rangeOwn1500, drive(jumpDrive5ASCO, own(mass(1500)))).Line(),
			}),
			want: jumpCount{Lines: 3, Engineered: 2, EngineeredAgreeing: 2, Stock: 1, StockAgreeing: 1, StockDrives: 1,
				Held: 2, HeldAgreeing: 2, Rolled: 1},
		},
		{
			name: "drive_bought_is_held_not_known",
			lines: with(journaltest.ModuleBuy{At: sec(6), Slot: journaltest.DefaultCraftSlot, BuyItem: jumpDrive5ASCO, ShipID: journaltest.DefaultOtherShipID}.Line(),
				another(7, rangeStock1175Lighter)[1]),
			want: also(func(c *jumpCount) {
				c.Lines, c.Stock, c.StockAgreeing, c.Held, c.HeldNotKnown = 4, 3, 3, 2, 1
			}),
		},
		{
			name: "small_tank",
			lines: with(newShip(rangeMadeUp, func(l *journaltest.Loadout) { l.FuelMain = 4 },
				drive(jumpDrive5ASCO, own(mass(1800))))),
			want: also(func(c *jumpCount) { c.Lines, c.SmallTank = 4, 1 }),
		},
		{
			name:  "booster_switched_off",
			lines: with(newShip(rangeMadeUp, nil, drive(jumpDrive5ASCO, own(mass(1800))), off(booster))),
			want:  also(func(c *jumpCount) { c.Lines, c.BoosterOff = 4, 1 }),
		},
		{
			name:  "ordinary_class_8_drive",
			lines: with(newShip(rangeMadeUp, func(l *journaltest.Loadout) { l.FuelMain = 128 }, drive(jumpDrive8A, own(mass(5000))))),
			want:  also(func(c *jumpCount) { c.Lines, c.OneSource = 4, 1 }),
		},
		{
			name:  "drive_switched_off",
			lines: with(newShip(rangeMadeUp, nil, off(drive(jumpDrive5ASCO, own(mass(1800)))))),
			want:  setAside,
		},
		{
			// The mass held is worked out from the line's range, which it
			// would agree with whatever it was.
			name:  "engineered_with_no_optimal_mass",
			lines: with(newShip(rangeMadeUp, nil, drive(jumpDrive5ASCO, own(maxFuel)))),
			want:  setAside,
		},
		{
			name:  "drive_the_table_lacks",
			lines: with(newShip(rangeMadeUp, nil, drive(madeUpDrive, own(mass(1800), maxFuel)))),
			want:  setAside,
		},
		{
			name:  "no_unladen_mass",
			lines: with(newShip(rangeMadeUp, func(l *journaltest.Loadout) { l.Omit = []string{"UnladenMass"} }, stock)),
			want:  setAside,
		},
		{
			name:  "no_range_on_the_line",
			lines: with(newShip(rangeMadeUp, func(l *journaltest.Loadout) { l.Omit = []string{"MaxJumpRange"} }, drive(jumpDrive5ASCO, own(mass(1800))))),
			want:  setAside,
		},
		{
			// A line before any login is not applied, and not counted.
			name:  "nothing_applied",
			lines: []string{start[0], line(2, rangeStock1175, stock).Line()},
			fails: []string{"engineered: 0 lines", "stock: 0 lines", "rolled: 0 lines"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(at, 1), tc.lines...)
			got, err := checkJumpFiguresFolder(t.Context(), f.Dir())
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("counts\n got %+v\nwant %+v", got, tc.want)
			}
			fails := got.failures()
			if !slices.EqualFunc(fails, tc.fails, strings.HasPrefix) {
				t.Errorf("failures %q, want ones that start %q", fails, tc.fails)
			}
		})
	}

	t.Run("jump_ship_through_the_reader", func(t *testing.T) {
		f := journaltest.New(t)
		f.Journal(journaltest.Name(at, 1), slices.Concat(start, []string{line(2, rangeStock1175, stock).Line(), roll(3, 1500)})...)
		f.WriteSide(journaltest.CargoFile, journaltest.Cargo{At: sec(4), Inventory: []journaltest.CargoItem{{Name: "gold", Count: 16}}}.Content())
		for name, id := range map[string]commander.Opt[commander.ShipID]{
			"flown": {}, "by_id": commander.Some(commander.ShipID(journaltest.DefaultShipID)),
		} {
			tr := commander.NewTracker(journal.New(noWaitOptions(f.Dir())), func() time.Time { return sec(60) })
			v, err := tr.JumpShip(t.Context(), id)
			if err != nil {
				t.Fatal(err)
			}
			g := v.Figures
			if v.Whose != commander.TheShipFlown || !g.AsOf.Equal(sec(2)) || !g.ModulesChangedAt.Equal(sec(3)) {
				t.Errorf("%s: whose %v, loadout at %v, changed at %v, want the ship flown, its line and the roll", name, v.Whose, g.AsOf, g.ModulesChangedAt)
			}
			for what, fig := range map[string]struct {
				got  commander.JumpFigure
				want float64
			}{
				"optimal mass": {g.OptimalMass, 1500}, "maximum fuel": {g.MaxFuelPerJump, 5.2}, "unladen mass": {g.UnladenMass, 400},
				"main tank": {g.MainTank, 32}, "booster": {g.BoosterBonus, 0},
			} {
				if !fig.got.Value.Given || math.Abs(fig.got.Value.Value-fig.want) > 1e-9 {
					t.Errorf("%s: %s %+v, want %v", name, what, fig.got, fig.want)
				}
			}
			if !v.Hold.Tonnes.Given || v.Hold.Tonnes.Value != 16 || !v.Hold.AsOf.Equal(sec(4)) {
				t.Errorf("%s: hold %+v, want 16 t at the file's time", name, v.Hold)
			}
		}
	})

	t.Run("line", func(t *testing.T) {
		c := jumpCount{Lines: 1, SetAside: 2, SmallTank: 3, BoosterOff: 4, OneSource: 5, Engineered: 6, EngineeredAgreeing: 7,
			Stock: 8, StockAgreeing: 9, StockDrives: 10, Held: 11, HeldAgreeing: 12, HeldNotKnown: 13, Rolled: 14}
		want := "live jump figures: lines=1 set_aside=2 small_tank=3 booster_off=4 one_source=5 engineered=6 engineered_agreeing=7 " +
			"stock=8 stock_agreeing=9 stock_drives=10 held=11 held_agreeing=12 held_not_known=13 rolled=14"
		if got := c.String(); got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
	})
}
