package livecheck

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestLiveShipLoadoutsLogic checks the ship loadout comparison's judge on
// views built by hand: views that agree pass, and views with each thing the
// judge looks at planted wrong fail, with a difference that names the list,
// the position and the field and holds no value; and a list with nothing
// stored, or no list, passes. It also checks what is one reading and the
// line, and runs the comparison over a journal folder built by hand, as
// TestLiveShipLoadouts runs it over the real one, with readers whose wait
// returns at once.
func TestLiveShipLoadoutsLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	listed := at.Add(-time.Hour)
	// The made-up values of the views. The station is a well-known public
	// one; every name, ident, id and figure is made up.
	const (
		hutton      = "Hutton Orbital"
		storedName  = "Made Up Three"
		storedIdent = "TP-03"
		flownName   = "Made Up One"
		flownIdent  = "TP-01"
	)
	module := func(slot, code string) commander.Fitted {
		return commander.Fitted{Slot: slot, Code: code, OnKnown: commander.KnownYes, On: commander.Some(true),
			Engineering: commander.FittedEngineering{Known: commander.KnownYes, EffectKnown: commander.KnownYes, ValuesKnown: commander.KnownYes}}
	}
	place := commander.StoredPlace{Station: commander.Station{System: commander.Some("Alpha Centauri"),
		Name: commander.Some(hutton), MarketID: commander.Some(commander.MarketID(3000000002))}}

	// ships returns a list of stored ships: an Asp Explorer, named, with an
	// ident and a rebuy cost; and a Type-6 with no loadout held, so no
	// rebuy cost.
	ships := func() commander.StoredShips {
		return commander.StoredShips{Known: commander.KnownYes, ListedAt: listed, Ships: []commander.StoredShip{
			{TypeCode: "asp", TypeName: "Asp Explorer", ID: 3, Name: commander.Some(storedName), Ident: commander.Some(storedIdent),
				Place: place, Rebuy: commander.Some(int64(1500)), RebuyAsOf: commander.Some(listed)},
			{TypeCode: "type6", TypeName: "Type-6 Transporter", ID: 4, Place: place},
		}}
	}
	// storedLoadout is the loadout held under the Asp Explorer's id.
	storedLoadout := func() commander.Loadout {
		return commander.Loadout{Known: commander.KnownYes, ShipID: 3, AsOf: listed,
			Figures: commander.ShipFigures{MaxJumpRange: commander.Some(30.25), Rebuy: commander.Some(int64(1500))},
			Modules: []commander.Fitted{
				module("PowerPlant", "int_powerplant_size5_class2"),
				module("FrameShiftDrive", "int_hyperdrive_size5_class5"),
			}}
	}
	fullLoadouts := func(l map[commander.ShipID]commander.Loadout) func(commander.ShipID) (commander.Loadout, bool) {
		return func(id commander.ShipID) (commander.Loadout, bool) {
			v, ok := l[id]
			return v, ok
		}
	}
	held := func() map[commander.ShipID]commander.Loadout {
		return map[commander.ShipID]commander.Loadout{3: storedLoadout()}
	}
	stored := commander.Power{Capacity: commander.KnownYes, CapacityMW: 15.5, CapacitySource: commander.CapacityFromTable,
		Draw: commander.NotTheShipFlown}
	// byID returns the views of the two stored ships asked by their ids.
	byID := func() []commander.LoadoutView {
		s := ships().Ships
		return []commander.LoadoutView{
			{Whose: commander.ShipInStorage, Loadout: storedLoadout(), Power: stored,
				Ship: commander.ShipIdentity{Known: commander.KnownYes, TypeCode: "asp", TypeName: "Asp Explorer",
					ID: commander.Some(s[0].ID), Name: s[0].Name, Ident: s[0].Ident}},
			{Whose: commander.ShipInStorage, Loadout: commander.Loadout{Known: commander.NotInJournals},
				Power: commander.Power{Draw: commander.NotTheShipFlown},
				Ship:  commander.ShipIdentity{Known: commander.KnownYes, TypeCode: "type6", TypeName: "Type-6 Transporter", ID: commander.Some(s[1].ID)}},
		}
	}
	// flown returns the view of Loadout: a Sidewinder whose modules take
	// their figures from the power file.
	flown := func() commander.LoadoutView {
		l := commander.Loadout{Known: commander.KnownYes, ShipID: 1, AsOf: at.Add(-time.Minute),
			Figures: commander.ShipFigures{Rebuy: commander.Some(int64(2500))},
			Modules: []commander.Fitted{
				module("PowerPlant", "int_powerplant_size2_class1"),
				module("FrameShiftDrive", "int_hyperdrive_size2_class1"),
			}}
		l.Modules[1].PowerMW = commander.Some(0.16)
		return commander.LoadoutView{Whose: commander.TheShipFlown, Loadout: l,
			Ship: commander.ShipIdentity{Known: commander.KnownYes, TypeCode: "sidewinder", TypeName: "Sidewinder",
				ID: commander.Some(commander.ShipID(1)), Name: commander.Some(flownName), Ident: commander.Some(flownIdent)},
			Power: commander.Power{Capacity: commander.KnownYes, CapacityMW: 6.4, CapacitySource: commander.CapacityFromTable,
				Draw: commander.KnownYes, DrawMW: 0.16, DrawAsOf: at}}
	}
	// flownByID returns the view of the ship flown asked by its id: the same
	// but for a module's figure and the draw, which are not compared.
	flownByID := func() *commander.LoadoutView {
		v := flown()
		v.Loadout.Modules = slices.Clone(v.Loadout.Modules)
		v.Loadout.Modules[1].PowerMW = commander.Opt[float64]{}
		v.Power.Draw, v.Power.DrawMW = commander.PowerFileOfAnotherShip, 0
		return &v
	}
	noList := commander.StoredShips{Known: commander.NotInJournals}

	type views struct {
		ships, full commander.StoredShips
		byID        []commander.LoadoutView
		held        map[commander.ShipID]commander.Loadout
		flown       commander.LoadoutView
		flownByID   *commander.LoadoutView
	}
	agreeing := func() views {
		return views{ships: ships(), full: ships(), byID: byID(), held: held(), flown: flown(), flownByID: flownByID()}
	}
	judge := func(v views) shipLoadoutsCount {
		c := judgeShipLoadouts(v.ships, v.byID, v.full, fullLoadouts(v.held), v.flown, v.flownByID)
		c.Stable = true
		return c
	}
	// The values no difference may hold.
	values := []string{hutton, "Alpha Centauri", storedName, storedIdent, flownName, flownIdent, "Made Up",
		"asp", "Asp Explorer", "type6", "Type-6", "sidewinder", "Sidewinder", "powerplant", "hyperdrive"}

	cases := []struct {
		name   string
		change func(v *views)
		want   []string // the differences wanted; none when it passes
		equal  int      // the stored ships that passed every rule
		flown  bool     // whether the ship flown agreed
	}{
		{name: "agrees", change: func(*views) {}, equal: 2, flown: true},
		{
			name: "a_loadout_differs",
			change: func(v *views) {
				v.byID[0].Loadout.Modules[1].Code = "int_hyperdrive_size5_class4"
			},
			want:  []string{"stored ships, position 0: loadout"},
			equal: 1, flown: true,
		},
		{
			name: "a_loadout_with_a_figure",
			change: func(v *views) {
				v.byID[0].Loadout.Modules[1].PowerMW = commander.Some(0.5)
			},
			want:  []string{"stored ships, position 0: loadout"},
			equal: 1, flown: true,
		},
		{
			name: "a_loadout_of_another_time",
			change: func(v *views) {
				v.byID[0].Loadout.AsOf = listed.Add(time.Second)
			},
			want:  []string{"stored ships, position 0: loadout"},
			equal: 1, flown: true,
		},
		{
			name: "a_loadout_held_on_one_side_only",
			change: func(v *views) {
				v.byID[1].Loadout = storedLoadout()
				v.byID[1].Loadout.ShipID = 4
				delete(v.held, 3)
			},
			want: []string{
				"stored ships, position 0: loadout held on one side only",
				"stored ships, position 1: loadout held on one side only",
			},
			equal: 0, flown: true,
		},
		{
			name: "a_ship_differs",
			change: func(v *views) {
				v.byID[0].Ship.Ident = commander.Opt[string]{}
				v.byID[1].Ship.ID = commander.Some(commander.ShipID(3))
			},
			want:  []string{"stored ships, position 0: ship", "stored ships, position 1: ship"},
			equal: 0, flown: true,
		},
		{
			name: "not_a_ship_in_storage",
			change: func(v *views) {
				v.byID[1].Whose = commander.ShipCannotBeTold
			},
			want:  []string{"stored ships, position 1: whose"},
			equal: 1, flown: true,
		},
		{
			name: "not_in_the_full_read",
			change: func(v *views) {
				v.full.Ships = v.full.Ships[:1]
			},
			want:  []string{"stored ships, position 1: not in the full read"},
			equal: 1, flown: true,
		},
		{
			name: "not_asked",
			change: func(v *views) {
				v.byID = v.byID[:1]
			},
			want:  []string{"stored ships, position 1: not asked"},
			equal: 1, flown: true,
		},
		{
			name: "a_rebuy_differs",
			change: func(v *views) {
				v.full.Ships[0].Rebuy = commander.Some(int64(1600))
				v.ships.Ships[1].RebuyAsOf = commander.Some(listed)
			},
			want:  []string{"stored ships, position 0: rebuy", "stored ships, position 1: rebuy"},
			equal: 0, flown: true,
		},
		{
			name: "a_draw_is_given",
			change: func(v *views) {
				v.byID[0].Power.Draw, v.byID[0].Power.DrawMW = commander.KnownYes, 3.5
				v.byID[1].Power.Draw = commander.NotWrittenYet
			},
			want:  []string{"stored ships, position 0: draw", "stored ships, position 1: draw"},
			equal: 0, flown: true,
		},
		{
			name: "the_ship_flown_differs",
			change: func(v *views) {
				v.flownByID.Whose = commander.ShipInStorage
				v.flownByID.Ship.Name = commander.Some("")
				v.flownByID.Loadout.Modules[0].Code = "int_powerplant_size2_class2"
				v.flownByID.Power.CapacityMW = 7.5
			},
			want:  []string{"ship flown: whose", "ship flown: ship", "ship flown: loadout", "ship flown: capacity"},
			equal: 2, flown: false,
		},
		{
			name: "the_ship_flown_not_asked",
			change: func(v *views) {
				v.flownByID = nil
			},
			equal: 2, flown: false,
		},
		{
			name: "nothing_stored_passes",
			change: func(v *views) {
				v.ships.Ships, v.full.Ships, v.byID, v.held = nil, nil, nil, nil
			},
			equal: 0, flown: true,
		},
		{
			name: "no_list_passes",
			change: func(v *views) {
				v.ships, v.full, v.byID, v.held = noList, noList, nil, nil
			},
			equal: 0, flown: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := agreeing()
			tc.change(&v)
			c := judge(v)
			if f := c.failures(); !slices.Equal(f, tc.want) {
				t.Errorf("failures = %q, want %q", f, tc.want)
			}
			if c.Equal != tc.equal || c.FlownEqual != tc.flown {
				t.Errorf("equal = %d and flown_equal = %t, want %d and %t", c.Equal, c.FlownEqual, tc.equal, tc.flown)
			}
			if c.FlownAsked != (v.flownByID != nil) {
				t.Errorf("flown_asked = %t with the ship flown asked: %t", c.FlownAsked, v.flownByID != nil)
			}
			// A difference names a list, a position and a field: no name,
			// ident, type or code of a ship or a module.
			for _, f := range c.failures() {
				for _, value := range values {
					if strings.Contains(f, value) {
						t.Errorf("failure %q holds the value %q", f, value)
					}
				}
			}
		})
	}

	t.Run("not_the_same_reading", func(t *testing.T) {
		full := commander.NewState()
		full.ApplyBatch(commander.Batch{File: commander.FileRef{NameTime: at, Part: 1}, Newest: at})
		meta := commander.Meta{AsOf: full.AsOf()}
		taking := func() shipLoadoutsTaking {
			flownByID := commander.LoadoutView{Meta: meta}
			return shipLoadoutsTaking{
				ships:     commander.StoredShipsView{Meta: meta},
				byID:      []commander.LoadoutView{{Meta: meta}, {Meta: meta}},
				flown:     commander.LoadoutView{Meta: meta},
				flownByID: &flownByID,
				full:      full,
			}
		}
		if !oneShipLoadoutsReading(taking()) {
			t.Fatal("a taking that read the same line is not taken as one reading")
		}
		withoutFlown := taking()
		withoutFlown.flownByID = nil
		if !oneShipLoadoutsReading(withoutFlown) {
			t.Error("a taking that read the same line, with the ship flown not asked by its id, is not taken as one reading")
		}
		later := full.AsOf().Add(time.Second)
		for name, change := range map[string]func(p *shipLoadoutsTaking){
			"later_ships":       func(p *shipLoadoutsTaking) { p.ships.AsOf = later },
			"later_by_id":       func(p *shipLoadoutsTaking) { p.byID[1].AsOf = later },
			"later_flown":       func(p *shipLoadoutsTaking) { p.flown.AsOf = later },
			"later_flown_by_id": func(p *shipLoadoutsTaking) { p.flownByID.AsOf = later },
			"later_than_the_full_read": func(p *shipLoadoutsTaking) {
				p.ships.AsOf, p.flown.AsOf, p.flownByID.AsOf = later, later, later
				for i := range p.byID {
					p.byID[i].AsOf = later
				}
			},
		} {
			p := taking()
			change(&p)
			if oneShipLoadoutsReading(p) {
				t.Errorf("%s: taken as one reading", name)
			}
		}
		// A count of no stable taking passes, and says so.
		c := shipLoadoutsCount{Tries: shipLoadoutsTries, Differences: []string{"stored ships, position 0: loadout"}}
		if f := c.failures(); len(f) != 0 {
			t.Errorf("failures with no stable taking = %q, want none", f)
		}
		if !strings.Contains(c.String(), "stable=0 tries=3") {
			t.Errorf("line = %q, want it to say no stable taking was read in 3 tries", c.String())
		}
	})

	t.Run("line_holds_counts_only", func(t *testing.T) {
		c := judge(agreeing())
		c.Tries, c.Walked = 1, 4
		want := "live ship loadouts: stable=1 tries=1 ship_list=1 stored=2 asked=2 equal=2 held=1 not_held=1 " +
			"with_rebuy=1 flown_asked=1 flown_equal=1 walked=4"
		if c.String() != want {
			t.Errorf("line = %q, want %q", c.String(), want)
		}
		v := agreeing()
		v.ships, v.full, v.byID, v.held, v.flownByID = noList, noList, nil, nil, nil
		if c := judge(v); !strings.Contains(c.String(), "ship_list=0 stored=0 asked=0") || !strings.Contains(c.String(), "flown_asked=0 flown_equal=0") {
			t.Errorf("line = %q, want it to say no list is held and the ship flown was not asked", c.String())
		}
	})

	t.Run("folder_built_by_hand", func(t *testing.T) {
		// In the older file the commander logs in aboard the Sidewinder,
		// whose loadout, with a rebuy cost, the game writes; the list of
		// stored ships names the Eagle here, an Asp Explorer at another
		// station and a Type-6 in transit; the commander swaps into the
		// Eagle, which stores the Sidewinder, and the game writes the
		// Eagle's loadout. In the newest file the commander logs in aboard
		// the Eagle, and the power file is written aboard it after its
		// loadout. The Sidewinder has the same frame shift drive in the same
		// slot as the power file lists, which it must not take a figure
		// from.
		older := time.Date(2026, 11, 20, 18, 0, 0, 0, time.UTC)
		newest := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
		modules := []journaltest.Module{
			{Slot: "PowerPlant", Item: "int_powerplant_size2_class1", Priority: 1},
			{Slot: "MainEngines", Item: "int_engine_size2_class1"},
			{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size2_class1"},
		}
		const eagle = journaltest.DefaultOtherShipID
		eagleLoadout := func(at time.Time) string {
			return journaltest.Loadout{At: at, Ship: journaltest.DefaultOtherShip, ShipID: eagle, Rebuy: 2500, Modules: modules}.Line()
		}
		f := journaltest.New(t)
		f.Journal(journaltest.Name(older, 1),
			journaltest.Fileheader{At: older}.Line(),
			journaltest.Commander{At: older}.Line(),
			journaltest.LoadGame{At: older}.Line(),
			journaltest.Location{At: older.Add(time.Second), Docked: true}.Line(),
			journaltest.Missions{At: older.Add(2 * time.Second)}.Line(),
			journaltest.Loadout{At: older.Add(3 * time.Second), Rebuy: 1500, Modules: modules}.Line(),
			journaltest.StoredShips{At: older.Add(time.Minute)}.Line(),
			journaltest.ShipyardSwap{At: older.Add(2 * time.Minute)}.Line(),
			eagleLoadout(older.Add(2*time.Minute+time.Second)),
		)
		f.Journal(journaltest.Name(newest, 1),
			journaltest.Fileheader{At: newest}.Line(),
			journaltest.Commander{At: newest}.Line(),
			journaltest.LoadGame{At: newest, Ship: "Eagle", ShipLocalised: journaltest.DefaultOtherShipLocalised, ShipID: eagle}.Line(),
			journaltest.Location{At: newest.Add(time.Second), Docked: true}.Line(),
			journaltest.Missions{At: newest.Add(2 * time.Second)}.Line(),
			eagleLoadout(newest.Add(3*time.Second)),
		)
		f.WriteSide(journaltest.ModulesInfoFile, journaltest.ModulesInfo{At: newest.Add(time.Minute), Modules: append(
			[]journaltest.ModuleDraw{{Slot: "PowerPlant", Item: "int_powerplant_size2_class1", Priority: 1}},
			journaltest.DefaultModuleDraws...)}.Content())

		c, err := liveShipLoadoutsFolder(t.Context(), noWaitOptions(f.Dir()), func() time.Time { return newest.Add(time.Hour) })
		if err != nil {
			t.Fatal(err)
		}
		if f := c.failures(); len(f) != 0 {
			t.Errorf("failures = %q, want none", f)
		}
		// The Sidewinder, stored with its loadout and rebuy cost; the Asp
		// Explorer and the Type-6, with no loadout line; and the Eagle,
		// flown, asked by its id. The questions by an id read both files.
		want := "live ship loadouts: stable=1 tries=1 ship_list=1 stored=3 asked=3 equal=3 held=1 not_held=2 " +
			"with_rebuy=1 flown_asked=1 flown_equal=1 walked=2"
		if c.String() != want {
			t.Errorf("line = %q, want %q", c.String(), want)
		}
	})
}
