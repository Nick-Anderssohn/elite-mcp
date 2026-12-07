package livecheck

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestLiveStationsLogic checks the station comparison's judge on lists built
// by hand: lists that agree pass, and lists with each thing the judge looks
// at planted wrong fail, with a difference that names the list, the position
// and the field and holds no value; and lists with nothing stored pass. It
// also checks what is one reading, the cap the full read keeps to, the line,
// and runs the comparison over a journal folder built by hand, as
// TestLiveStations runs it over the real one.
func TestLiveStationsLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	// The made-up values of the lists. The systems and stations are
	// well-known public ones; the market ids are made up.
	const (
		lincoln       = "Abraham Lincoln"
		hutton        = "Hutton Orbital"
		lincolnMarket = commander.MarketID(3000000001)
		huttonMarket  = commander.MarketID(3000000002)
		ident         = "TP-03"
	)
	station := func(system string, name string, market commander.MarketID) commander.Station {
		s := commander.Station{System: commander.Some(system), MarketID: commander.Some(market)}
		if name != "" {
			s.Name = commander.Some(name)
		}
		return s
	}
	atStation := func(system, name string, market commander.MarketID) commander.StoredPlace {
		return commander.StoredPlace{Station: station(system, name, market)}
	}
	sentHere := commander.StoredPlace{InTransit: true, ArrivesAt: commander.Some(at.Add(time.Hour)), Station: station("Sol", lincoln, lincolnMarket)}
	engineering := commander.FittedEngineering{Known: commander.KnownYes, Blueprint: commander.Some("FSD_LongRange"),
		Grade: commander.Some(5), Progress: commander.Some(1.0), EffectKnown: commander.NotKnownSinceAChange}

	// modules returns a list of stored modules: one at Hutton Orbital,
	// engineered; one in transit to Abraham Lincoln.
	modules := func() commander.StoredModules {
		return commander.StoredModules{Known: commander.KnownYes, ListedAt: at, Modules: []commander.StoredModule{
			{Code: "int_hyperdrive_size5_class5", StorageSlot: commander.Some(1), Place: atStation("Alpha Centauri", hutton, huttonMarket), Engineering: engineering},
			{Code: "int_fuelscoop_size3_class5", StorageSlot: commander.Some(2), Place: sentHere,
				Engineering: commander.FittedEngineering{Known: commander.KnownYes, EffectKnown: commander.KnownYes}},
		}}
	}
	// ships returns a list of stored ships: one at Hutton Orbital, named,
	// with an ident; one in transit to Abraham Lincoln.
	ships := func() commander.StoredShips {
		return commander.StoredShips{Known: commander.KnownYes, ListedAt: at, Ships: []commander.StoredShip{
			{TypeCode: "asp", TypeName: "Asp Explorer", ID: 3, Name: commander.Some("Made Up Three"), Ident: commander.Some(ident),
				Place: atStation("Alpha Centauri", hutton, huttonMarket)},
			{TypeCode: "type6", TypeName: "Type-6 Transporter", ID: 4, Place: sentHere},
		}}
	}
	none := commander.StoredModules{Known: commander.NotInJournals}
	noShips := commander.StoredShips{Known: commander.NotInJournals}

	cases := []struct {
		name                  string
		modules, fullModules  commander.StoredModules
		ships, fullShips      commander.StoredShips
		want                  []string // the differences wanted; none when it passes
		wantModules, wantShip int      // the stored things counted
	}{
		{
			name: "agrees", modules: modules(), fullModules: modules(), ships: ships(), fullShips: ships(),
			wantModules: 2, wantShip: 2,
		},
		{
			name: "left_unnamed",
			modules: func() commander.StoredModules {
				m := modules()
				m.Modules[0].Place.Station.Name = commander.Opt[string]{}
				return m
			}(),
			fullModules: modules(), ships: ships(), fullShips: ships(),
			want:        []string{"stored modules, position 0: station"},
			wantModules: 2, wantShip: 2,
		},
		{
			name: "named_where_the_state_names_none", modules: modules(), ships: ships(), fullShips: ships(),
			fullModules: func() commander.StoredModules {
				m := modules()
				m.Modules[0].Place.Station.Name = commander.Opt[string]{}
				return m
			}(),
			want:        []string{"stored modules, position 0: station"},
			wantModules: 2, wantShip: 2,
		},
		{
			name: "a_name_differs", modules: modules(), fullModules: modules(), fullShips: ships(),
			ships: func() commander.StoredShips {
				s := ships()
				s.Ships[0].Place.Station.Name = commander.Some(lincoln)
				return s
			}(),
			want:        []string{"stored ships, position 0: station"},
			wantModules: 2, wantShip: 2,
		},
		{
			name: "in_transit_without_its_destination", fullModules: modules(), ships: ships(), fullShips: ships(),
			modules: func() commander.StoredModules {
				m := modules()
				m.Modules[1].Place = commander.StoredPlace{InTransit: true}
				return m
			}(),
			want: []string{
				"stored modules, position 1: system", "stored modules, position 1: station",
				"stored modules, position 1: market", "stored modules, position 1: arrives_at",
			},
			wantModules: 2, wantShip: 2,
		},
		{
			name: "one_more_stored_thing", modules: modules(), fullModules: modules(), fullShips: ships(),
			ships: func() commander.StoredShips {
				s := ships()
				s.Ships = append(s.Ships, commander.StoredShip{TypeCode: "eagle", TypeName: "Eagle", ID: 5, Place: atStation("Sol", lincoln, lincolnMarket)})
				return s
			}(),
			want:        []string{"stored ships: 3 stored things where the full read holds 2"},
			wantModules: 2, wantShip: 3,
		},
		{
			name: "a_ships_ident_differs", modules: modules(), fullModules: modules(), ships: ships(),
			fullShips: func() commander.StoredShips {
				s := ships()
				s.Ships[0].Ident = commander.Opt[string]{}
				return s
			}(),
			want:        []string{"stored ships, position 0: ident"},
			wantModules: 2, wantShip: 2,
		},
		{
			name: "nothing_stored", modules: none, fullModules: none, ships: noShips, fullShips: noShips,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := judgeStations(tc.modules, tc.ships, tc.fullModules, tc.fullShips)
			c.Stable = true
			if f := c.failures(); !slices.Equal(f, tc.want) {
				t.Errorf("failures = %q, want %q", f, tc.want)
			}
			if c.Modules != tc.wantModules || c.Ships != tc.wantShip {
				t.Errorf("counted %d modules and %d ships, want %d and %d", c.Modules, c.Ships, tc.wantModules, tc.wantShip)
			}
			// A difference names a list, a position and a field: no name,
			// system, ident or code of a stored thing.
			for _, f := range c.failures() {
				for _, value := range []string{lincoln, hutton, "Sol", "Alpha Centauri", ident, "Made Up", "asp", "type6", "hyperdrive", "fuelscoop"} {
					if strings.Contains(f, value) {
						t.Errorf("failure %q holds the value %q", f, value)
					}
				}
			}
		})
	}

	t.Run("a_list_held_on_one_side_only", func(t *testing.T) {
		c := judgeStations(modules(), noShips, none, noShips)
		c.Stable = true
		want := []string{"stored modules: list held on one side only", "stored modules: 2 stored things where the full read holds 0"}
		if f := c.failures(); !slices.Equal(f, want) {
			t.Errorf("failures = %q, want %q", f, want)
		}
	})

	t.Run("not_the_same_reading", func(t *testing.T) {
		full := commander.NewState()
		full.ApplyBatch(commander.Batch{File: commander.FileRef{NameTime: at, Part: 1}, Newest: at})
		p := stationsTaking{
			modules: commander.StoredModulesView{Meta: commander.Meta{AsOf: full.AsOf()}},
			ships:   commander.StoredShipsView{Meta: commander.Meta{AsOf: full.AsOf()}},
			full:    full,
		}
		if !oneStationsReading(p) {
			t.Fatal("a taking that read the same line is not taken as one reading")
		}
		laterShips := p
		laterShips.ships.AsOf = full.AsOf().Add(time.Second)
		laterModules := p
		laterModules.modules.AsOf = full.AsOf().Add(time.Second)
		laterBoth := p
		laterBoth.modules.AsOf, laterBoth.ships.AsOf = full.AsOf().Add(time.Second), full.AsOf().Add(time.Second)
		for name, q := range map[string]stationsTaking{"later_ships": laterShips, "later_modules": laterModules, "later_than_the_full_read": laterBoth} {
			if oneStationsReading(q) {
				t.Errorf("%s: taken as one reading", name)
			}
		}
		// A count of no stable taking passes, and says so.
		c := stationsCount{Tries: stationsTries, Differences: []string{"stored ships, position 0: ident"}}
		if f := c.failures(); len(f) != 0 {
			t.Errorf("failures with no stable taking = %q, want none", f)
		}
		if !strings.Contains(c.String(), "stable=0 tries=3") {
			t.Errorf("line = %q, want it to say no stable taking was read in 3 tries", c.String())
		}
	})

	t.Run("the_full_read_keeps_to_the_look_back", func(t *testing.T) {
		batch := func(days int) commander.Batch {
			return commander.Batch{File: commander.FileRef{NameTime: at.AddDate(0, 0, days), Part: 1}}
		}
		batches := []commander.Batch{batch(-200), batch(-181), batch(-180), batch(-3), batch(0)}
		got := withinLookBack(batches)
		if len(got) != 3 || !got[0].File.NameTime.Equal(at.AddDate(0, 0, -180)) {
			t.Errorf("kept %d files from %v, want 3 from the one exactly the look-back before the newest", len(got), got[0].File.NameTime)
		}
		if withinLookBack(nil) != nil {
			t.Error("kept files of an empty folder")
		}
	})

	t.Run("line_holds_counts_only", func(t *testing.T) {
		c := judgeStations(modules(), ships(), modules(), ships())
		c.Stable, c.Tries, c.WalkedModules, c.WalkedShips = true, 1, 4, 5
		want := "live stations: stable=1 tries=1 module_list=1 ship_list=1 modules=2 ships=2 with_market=4 named=4 " +
			"in_transit=2 with_destination=2 ships_with_ident=1 walked_modules=4 walked_ships=5"
		if c.String() != want {
			t.Errorf("line = %q, want %q", c.String(), want)
		}
		if c := judgeStations(none, noShips, none, noShips); !strings.Contains(c.String(), "module_list=0 ship_list=0") {
			t.Errorf("line = %q, want it to say no list is held", c.String())
		}
	})

	t.Run("folder_built_by_hand", func(t *testing.T) {
		// Hutton Orbital is named in an older file than the lists; the
		// newest file holds both lists, written at Abraham Lincoln.
		older := time.Date(2026, 11, 20, 18, 0, 0, 0, time.UTC)
		newest := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
		login := func(at time.Time) []string {
			return []string{
				journaltest.Fileheader{At: at}.Line(),
				journaltest.Commander{At: at}.Line(),
				journaltest.LoadGame{At: at}.Line(),
				journaltest.Location{At: at.Add(time.Second), Docked: true}.Line(),
				journaltest.Missions{At: at.Add(2 * time.Second)}.Line(),
				journaltest.Loadout{At: at.Add(3 * time.Second)}.Line(),
			}
		}
		f := journaltest.New(t)
		f.Journal(journaltest.Name(older, 1), append(login(older),
			journaltest.Docked{At: older.Add(time.Hour), StationName: hutton, StarSystem: journaltest.DefaultRemoteSystem,
				MarketID: journaltest.DefaultRemoteMarketID}.Line())...)
		f.Journal(journaltest.Name(newest, 1), append(login(newest),
			journaltest.StoredModules{At: newest.Add(time.Minute)}.Line(),
			journaltest.StoredShips{At: newest.Add(2 * time.Minute)}.Line())...)

		c, err := liveStationsFolder(t.Context(), f.Dir(), func() time.Time { return newest.Add(time.Hour) })
		if err != nil {
			t.Fatal(err)
		}
		if f := c.failures(); len(f) != 0 {
			t.Errorf("failures = %q, want none", f)
		}
		// The default lists hold, each, one thing here, one at Hutton
		// Orbital and one in transit sent for by no line.
		want := stationsCount{Stable: true, Tries: 1, ModuleList: true, ShipList: true, Modules: 3, Ships: 3,
			WithMarket: 4, Named: 4, InTransit: 2, WalkedModules: 2, WalkedShips: 2}
		c.Differences = nil
		if !equalCounts(c, want) {
			t.Errorf("count = %v, want %v", c, want)
		}
	})
}

// equalCounts says whether two counts are equal, differences aside.
func equalCounts(a, b stationsCount) bool {
	a.Differences, b.Differences = nil, nil
	return a.String() == b.String()
}
