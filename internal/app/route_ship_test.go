package app

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/searchtools"
)

// The tests of what this package hands plan_route, and of the figures its
// texts state, which only this package can hold to gamedata's tables.

// TestEveryFigureReasonReachesTheTool walks commander's closed list of reasons
// (E9): each reaches the tool, on a figure, the drive and the hold alike, as
// the reason of search of the same name, since the two lists write the same
// words, and no two become one.
func TestEveryFigureReasonReachesTheTool(t *testing.T) {
	known := search.AllFigureReasons()
	for _, reason := range commander.AllJumpReasons() {
		t.Run(string(reason), func(t *testing.T) {
			none := commander.JumpFigure{Reason: reason}
			s := shipForRoute(commander.JumpShipView{
				Whose: commander.TheShipFlown,
				Figures: commander.JumpFigures{
					Drive: commander.JumpDrive{Reason: reason}, UnladenMass: none, MainTank: none,
					OptimalMass: none, MaxFuelPerJump: none, BoosterBonus: none,
				},
				Hold: commander.JumpHold{Reason: reason},
			})
			want := search.FigureReason(reason)
			if !slices.Contains(known, want) {
				t.Fatalf("search has no reason %q", want)
			}
			lost := search.PlayerFigure{Reason: want}
			if wantShip := (search.PlayerShip{
				Standing: search.ShipFlown, Drive: search.PlayerDrive{Reason: want}, Hold: search.PlayerHold{Reason: want},
				UnladenMass: lost, MainTank: lost, OptimalMass: lost, MaxFuelPerJump: lost, BoosterBonus: lost,
			}); !reflect.DeepEqual(s, wantShip) {
				t.Errorf("the ship is %+v\nwant        %+v", s, wantShip)
			}
		})
	}
}

// TestShipForRoute checks that every figure of a ship reaches its own place,
// that a ship's id of 0 and an empty hold are values, and that each of
// commander's four cases of a ship has its standing.
func TestShipForRoute(t *testing.T) {
	at := time.Date(3311, time.March, 14, 12, 0, 0, 0, time.UTC)
	row, ok := gamedata.FrameShiftDriveByCode("int_hyperdrive_size8_class5")
	if !ok {
		t.Fatal("the drive table has no 8A")
	}
	is := func(v float64) commander.JumpFigure { return commander.JumpFigure{Value: commander.Some(v)} }
	got := shipForRoute(commander.JumpShipView{
		Whose: commander.ShipInStorage,
		Ship: commander.ShipIdentity{
			Known: commander.KnownYes, TypeCode: "example_type", TypeName: "Example Hauler", ID: commander.Some(commander.ShipID(0)),
			Name: commander.Some("Example Name"), Ident: commander.Some("EX-01"),
		},
		Figures: commander.JumpFigures{
			AsOf: at, ModulesChangedAt: at.Add(time.Hour), Drive: commander.JumpDrive{Row: commander.Some(row)},
			UnladenMass: is(1), MainTank: is(2), OptimalMass: is(3), MaxFuelPerJump: is(4), MaxFuelFromTable: true, BoosterBonus: is(0),
			FuelScoop: commander.Some(false),
		},
		Hold: commander.JumpHold{Tonnes: commander.Some(0), AsOf: at.Add(2 * time.Hour)},
	})
	want := search.PlayerShip{
		Standing: search.ShipStored, TypeName: "Example Hauler", ID: new(uint64(0)),
		LoadoutAsOf: at, ModulesChangedAt: at.Add(time.Hour),
		Drive: search.PlayerDrive{Drive: &search.Drive{
			Name: "8A", FuelPower: 2.9, FuelMultiplier: 0.012, MaxFuelPerJump: 20.4, MaxFuelOneSource: true, NeutronFactor: 4,
		}},
		UnladenMass: search.PlayerFigure{Value: new(1.0)}, MainTank: search.PlayerFigure{Value: new(2.0)},
		OptimalMass: search.PlayerFigure{Value: new(3.0)}, MaxFuelPerJump: search.PlayerFigure{Value: new(4.0)},
		MaxFuelFromTable: true, BoosterBonus: search.PlayerFigure{Value: new(0.0)},
		Hold: search.PlayerHold{Tonnes: new(0), AsOf: at.Add(2 * time.Hour)}, FuelScoop: new(false),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the ship is %+v\nwant        %+v", got, want)
	}

	standings := map[search.ShipStanding]bool{}
	for _, whose := range []commander.WhoseShip{
		commander.TheShipFlown, commander.ShipInStorage, commander.NotThePlayersShip, commander.ShipCannotBeTold,
	} {
		standings[shipForRoute(commander.JumpShipView{Whose: whose}).Standing] = true
	}
	for _, s := range search.AllShipStandings() {
		if !standings[s] {
			t.Errorf("no case of commander's has the standing %q", s)
		}
	}
}

// TestPlayerShipThatCannotBeRead checks the two reasons the player's ship
// cannot be given: a folder problem, and any other error.
func TestPlayerShipThatCannotBeRead(t *testing.T) {
	tracker := commander.NewTracker(journal.New(journal.Options{Dir: missingJournalDir(t), Wait: noWait{}.Sleep}), time.Now)
	ended, cancel := context.WithCancel(context.Background())
	cancel()
	for _, c := range []struct {
		name string
		ctx  context.Context
		want searchtools.NoPlayerShip
	}{
		{"no_folder", context.Background(), searchtools.NoShipJournalFolder},
		{"the_calls_time_ended", ended, searchtools.ShipCouldNotBeRead},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := playerShip(tracker)(c.ctx, nil)
			var ns *searchtools.NoPlayerShipError
			if !errors.As(err, &ns) || ns.Reason != c.want {
				t.Errorf("error = %v, want one of %q", err, c.want)
			}
		})
	}
}

// TestDriveByName checks that a drive is found as gamedata finds it, that a
// drive whose maximum fuel rests on one source says so, and that a name that
// fits none always has names to offer.
func TestDriveByName(t *testing.T) {
	for name, want := range map[string]struct {
		drive     string
		oneSource bool
	}{
		"5a sco": {"5A SCO", false}, "SCO 6A": {"6A SCO", false}, "8A": {"8A", true}, "8A SCO": {"8A SCO", false},
	} {
		d, ok, _ := driveByName(name)
		if !ok || d.Name != want.drive || d.MaxFuelOneSource != want.oneSource {
			t.Errorf("%q is %+v, %t; want %s with one source %t", name, d, ok, want.drive, want.oneSource)
		}
	}
	for _, name := range []string{"9A", "5A SCO V1", "Fuel Scoop", "???"} {
		if d, ok, offer := driveByName(name); ok || len(offer) == 0 {
			t.Errorf("%q is %+v, %t, with the names %v to offer; want no drive and some names", name, d, ok, offer)
		}
	}
}

// TestRouteTextsAgreeWithTheTables holds the figures of the game that the
// schema of plan_route states to gamedata's tables (E5): searchtools may not
// import them.
func TestRouteTextsAgreeWithTheTables(t *testing.T) {
	var props map[string]any
	for _, tool := range listTools(t, mcptest.Connect(t, newServer(t), mcptest.Newest)) {
		if tool.Name == "plan_route" {
			props = asJSON(t, tool.InputSchema).(map[string]any)["properties"].(map[string]any)
		}
	}
	holds := func(t *testing.T, arg, want string) {
		t.Helper()
		p, _ := props[arg].(map[string]any)
		if d, _ := p["description"].(string); !strings.Contains(d, want) {
			t.Errorf("the text of %s lacks %q: %q", arg, want, d)
		}
	}
	number := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

	t.Run("guardian_booster_ly", func(t *testing.T) {
		// The table goes by size, from 1.
		var bonuses []string
		for i, b := range gamedata.GuardianFSDBoosters() {
			if want := fmt.Sprintf("int_guardianfsdbooster_size%d", i+1); b.Code != want {
				t.Fatalf("booster %d of the table is %s, want %s", i, b.Code, want)
			}
			bonuses = append(bonuses, number(b.BonusLY))
		}
		last := len(bonuses) - 1
		holds(t, "guardian_booster_ly", fmt.Sprintf("%s or %s for sizes 1 to %d,", strings.Join(bonuses[:last], ", "), bonuses[last], last+1))
	})
	t.Run("neutron_boost_factor", func(t *testing.T) {
		mkII, others := map[float64]bool{}, map[float64]bool{}
		for _, d := range gamedata.FrameShiftDrives() {
			if strings.HasSuffix(d.Name, " Mk II") {
				mkII[d.NeutronFactor] = true
			} else {
				others[d.NeutronFactor] = true
			}
		}
		if len(mkII) != 1 || len(others) != 1 {
			t.Fatalf("the factors are %v for the Mk II drive and %v for the others; the text gives one for each", mkII, others)
		}
		for special := range mkII {
			for other := range others {
				holds(t, "neutron_boost_factor", fmt.Sprintf("%s for the Mk II drive, %s for any other the server knows", number(special), number(other)))
			}
		}
		holds(t, "neutron_boost_factor", fmt.Sprintf("given by its figures alone it is %d.", search.DefaultNeutronFactor))
	})
	t.Run("fsd_injection_grade", func(t *testing.T) {
		percent := map[string]string{}
		for _, r := range gamedata.AllSynthesisRecipes() {
			if r.Kind != "fsd_injection" {
				continue
			}
			p, ok := strings.CutSuffix(strings.TrimPrefix(r.Effect, "+"), "% Jump Range")
			if !ok {
				t.Fatalf("the effect of %s FSD injection is %q, want a percentage of the jump range", r.Grade, r.Effect)
			}
			percent[r.Grade] = p
		}
		if len(percent) != len(search.AllInjectionGrades()) {
			t.Fatalf("the synthesis table has the grades %v, and search %v", percent, search.AllInjectionGrades())
		}
		holds(t, "fsd_injection_grade", fmt.Sprintf("basic lengthens a jump by %s percent, standard by %s, premium by %s.",
			percent["basic"], percent["standard"], percent["premium"]))
	})
	t.Run("drive", func(t *testing.T) {
		examples := []string{"5A", "5A SCO"}
		holds(t, "drive", "such as "+strings.Join(examples, " or ")+",")
		for _, name := range examples {
			if !slices.Contains(gamedata.FrameShiftDriveNames(), name) {
				t.Errorf("the drive table has no %s, which the text gives as an example", name)
			}
		}
	})
	t.Run("a_drives_figures", func(t *testing.T) {
		// The texts of the two constants give the 5A's as examples.
		d, _, _ := gamedata.FindFrameShiftDrive("5A")
		holds(t, "fuel_power", "such as "+number(d.FuelPower)+".")
		holds(t, "fuel_multiplier", "such as "+number(d.FuelMultiplier)+".")
	})
}
