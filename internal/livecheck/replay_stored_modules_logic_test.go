package livecheck

import (
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestReplayStoredModulesLogic checks the stored-module replay on folders
// built by hand. Each folder is a login docked at a station, aboard a ship
// whose loadout the game wrote, the game's first list of stored modules, a
// store, and a second list. The second list agrees with the store in the
// matching folder; in each other folder one thing it is compared on is
// planted wrong, and must be reported; and what the replay leaves out is
// shown to be left out, and nothing more. The build PC holds no engineered
// stored module, so this test is what proves the comparison of a stored
// module's engineering.
func TestReplayStoredModulesLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }

	start := []string{
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at}.Line(),
		journaltest.LoadGame{At: at}.Line(),
		journaltest.Location{At: sec(1), Docked: true}.Line(),
		journaltest.Missions{At: sec(1)}.Line(),
		journaltest.Loadout{At: sec(2), Modules: []journaltest.Module{
			{Slot: "PowerPlant", Item: "int_powerplant_size2_class1"},
			{Slot: journaltest.DefaultModuleSlot, Item: journaltest.DefaultModuleItem},
		}}.Line(),
	}
	// The modules of the lists: an engineered drive here, a weapon stored
	// elsewhere, and the shield generator the store puts here.
	drive := func() journaltest.ListedModule {
		return journaltest.ListedModule{Name: journaltest.DefaultCraftItem, StorageSlot: 1,
			Engineering: journaltest.StoredEngineering{Blueprint: "FSD_LongRange", Level: 5, Quality: 0.5}}
	}
	remote := func() journaltest.ListedModule {
		return journaltest.ListedModule{Name: journaltest.DefaultWeapon, StorageSlot: 2,
			StarSystem: journaltest.DefaultRemoteSystem, MarketID: journaltest.DefaultRemoteMarketID, TransferCost: 1500, TransferTime: 600}
	}
	shield := func() journaltest.ListedModule {
		return journaltest.ListedModule{Name: journaltest.DefaultModuleItem, StorageSlot: 3}
	}
	first := journaltest.StoredModules{At: sec(3), Items: []journaltest.ListedModule{drive(), remote()}}.Line()
	store := journaltest.ModuleStore{At: sec(4)}.Line()
	// folder returns the lines of a folder: the start, the first list, the
	// store, and a second list of the modules given.
	folder := func(second ...journaltest.ListedModule) []string {
		lines := append(append([]string{}, start...), first, store)
		return append(lines, journaltest.StoredModules{At: sec(10), Items: second}.Line())
	}
	// withDrive and withRemote return a folder whose second list has the
	// drive, or the remote weapon, changed.
	withDrive := func(change func(m *journaltest.ListedModule)) []string {
		d := drive()
		change(&d)
		return folder(d, remote(), shield())
	}
	withRemote := func(change func(m *journaltest.ListedModule)) []string {
		r := remote()
		change(&r)
		return folder(drive(), r, shield())
	}
	// inBuild returns the lines of a folder whose one file has a header that
	// gives the game version version, or no header when version is "": the
	// start, a first list that also holds a Kill Warrant Scanner, of a kind
	// the game's update 4.5.0.0 removed, the store, and a second list of the
	// modules given.
	inBuild := func(version string, second ...journaltest.ListedModule) []string {
		var lines []string
		if version != "" {
			lines = append(lines, journaltest.Fileheader{At: at, GameVersion: version}.Line())
		}
		lines = append(lines, start[1:]...)
		scanner := journaltest.ListedModule{Name: "hpt_crimescanner_size0_class3", StorageSlot: 4}
		return append(lines,
			journaltest.StoredModules{At: sec(3), Items: []journaltest.ListedModule{drive(), remote(), scanner}}.Line(),
			store,
			journaltest.StoredModules{At: sec(10), Items: second}.Line())
	}
	one := storedModulesCount{Cases: 1, SetAside: 1, ModulesCompared: 3}
	with := func(c storedModulesCount, change func(c *storedModulesCount)) storedModulesCount {
		change(&c)
		return c
	}

	cases := []struct {
		name  string
		lines []string
		want  storedModulesCount
	}{
		{
			// In another order than the modules held: the lists are compared
			// as wholes.
			name:  "matching",
			lines: folder(shield(), remote(), drive()),
			want:  with(one, func(c *storedModulesCount) { c.Matched = 1 }),
		},
		{
			name:  "wrong_code",
			lines: withRemote(func(m *journaltest.ListedModule) { m.Name = "hpt_pulselaser_gimbal_medium" }),
			want:  with(one, func(c *storedModulesCount) { c.WrongCode = 1 }),
		},
		{
			name: "wrong_place",
			lines: withRemote(func(m *journaltest.ListedModule) {
				m.StarSystem, m.MarketID = "Barnard's Star", journaltest.DefaultRemoteMarketID+97
			}),
			want: with(one, func(c *storedModulesCount) { c.WrongPlace = 1 }),
		},
		{
			name:  "wrong_blueprint",
			lines: withDrive(func(m *journaltest.ListedModule) { m.Engineering.Blueprint = "FSD_FastBoot" }),
			want:  with(one, func(c *storedModulesCount) { c.WrongBlueprint = 1 }),
		},
		{
			name:  "wrong_grade",
			lines: withDrive(func(m *journaltest.ListedModule) { m.Engineering.Level = 4 }),
			want:  with(one, func(c *storedModulesCount) { c.WrongGrade = 1 }),
		},
		{
			name:  "wrong_progress",
			lines: withDrive(func(m *journaltest.ListedModule) { m.Engineering.Quality = 0.6 }),
			want:  with(one, func(c *storedModulesCount) { c.WrongProgress = 1 }),
		},
		{
			// A list of a build before 4.5.0.0 that calls a module hot: the
			// server no longer reads Hot, so it is not compared.
			name:  "hot_is_not_compared",
			lines: withRemote(func(m *journaltest.ListedModule) { m.Hot = true }),
			want:  with(one, func(c *storedModulesCount) { c.Matched = 1 }),
		},
		{
			name:  "module_held_and_not_listed",
			lines: folder(drive(), remote()),
			want:  with(one, func(c *storedModulesCount) { c.HeldAndNotListed = 1 }),
		},
		{
			name: "module_listed_and_not_held",
			lines: folder(drive(), remote(), shield(),
				journaltest.ListedModule{Name: "int_fuelscoop_size3_class5", StorageSlot: 4}),
			want: with(one, func(c *storedModulesCount) { c.ModulesCompared, c.ListedAndNotHeld = 4, 1 }),
		},
		{
			// A fetch due at the very second of the next list: the list says
			// it is still in transit, and the modules held, judged at the
			// list's time and not on the clock of the test, agree. One second
			// later it has arrived.
			name: "in_transit_is_judged_at_the_time_of_the_list",
			lines: append(append(append([]string{}, start...), first),
				journaltest.FetchRemoteModule{At: sec(20), StorageSlot: 2, StoredItem: journaltest.DefaultWeapon, TransferTime: 600}.Line(),
				journaltest.StoredModules{At: sec(620), Items: []journaltest.ListedModule{
					drive(), {Name: journaltest.DefaultWeapon, StorageSlot: 2, InTransit: true},
				}}.Line(),
				journaltest.StoredModules{At: sec(621), Items: []journaltest.ListedModule{
					drive(), {Name: journaltest.DefaultWeapon, StorageSlot: 2},
				}}.Line(),
			),
			want: storedModulesCount{Cases: 2, Matched: 2, SetAside: 1, ModulesCompared: 4},
		},
		{
			// A shield generator bought: its engineering is not known, so
			// the stored one's is not either, and the list's is not compared.
			// Its code and place still are: the list puts it at another
			// market.
			name: "engineering_not_known_is_not_compared",
			lines: append(append(append([]string{}, start...), first),
				journaltest.ModuleBuy{At: sec(4), SellItem: journaltest.DefaultModuleItem}.Line(),
				journaltest.ModuleStore{At: sec(5), Engineering: journaltest.StoredEngineering{Blueprint: "ShieldGenerator_Reinforced", Level: 3, Quality: 0.5}}.Line(),
				journaltest.StoredModules{At: sec(10), Items: []journaltest.ListedModule{
					drive(), remote(),
					{Name: journaltest.DefaultModuleItem, StorageSlot: 3,
						StarSystem: "Barnard's Star", MarketID: journaltest.DefaultMarketID + 97,
						Engineering: journaltest.StoredEngineering{Blueprint: "ShieldGenerator_Thermic", Level: 1, Quality: 0.1}},
				}}.Line(),
			),
			want: with(one, func(c *storedModulesCount) { c.WrongPlace = 1 }),
		},
		{
			// A module the first list names as in transit, with no fetch held:
			// where it is going is not known, and its place is not compared.
			name: "in_transit_with_no_fetch_held_is_not_compared",
			lines: append(append([]string{}, start...),
				journaltest.StoredModules{At: sec(3), Items: []journaltest.ListedModule{
					drive(), {Name: journaltest.DefaultWeapon, StorageSlot: 2, InTransit: true},
				}}.Line(),
				journaltest.StoredModules{At: sec(10), Items: []journaltest.ListedModule{drive(), remote()}}.Line(),
			),
			want: storedModulesCount{Cases: 1, Matched: 1, SetAside: 1, ModulesCompared: 2},
		},
		{
			// Each commander's first list: this commander's, then another's.
			name: "first_list_is_set_aside",
			lines: append(append(append([]string{}, start...), first),
				journaltest.Commander{At: sec(20), FID: "F0000002", Name: "Other Pilot"}.Line(),
				journaltest.LoadGame{At: sec(20), FID: "F0000002", Commander: "Other Pilot"}.Line(),
				journaltest.StoredModules{At: sec(21)}.Line(),
			),
			want: storedModulesCount{SetAside: 2},
		},
		{
			// The game's update 4.5.0.0 took the scanner without a line: a
			// list of that build lacks it. It is set aside and counted in
			// removed_kind alone.
			name:  "removed_kind_is_set_aside",
			lines: inBuild("4.5.0.0", drive(), remote(), shield()),
			want:  with(one, func(c *storedModulesCount) { c.Matched, c.RemovedKind = 1, 1 }),
		},
		{
			// A hotfix of the removing update is at least it.
			name:  "removed_kind_in_a_later_build_is_set_aside",
			lines: inBuild("4.5.0.1", drive(), remote(), shield()),
			want:  with(one, func(c *storedModulesCount) { c.Matched, c.RemovedKind = 1, 1 }),
		},
		{
			// A build before the update had the scanner: a list of it that
			// lacks the scanner is a mismatch.
			name:  "removed_kind_in_an_older_build_fails",
			lines: inBuild("4.4.2.1", drive(), remote(), shield()),
			want:  with(one, func(c *storedModulesCount) { c.ModulesCompared, c.HeldAndNotListed = 4, 1 }),
		},
		{
			// A file whose header is not known sets nothing aside.
			name:  "header_not_known_fails",
			lines: inBuild("", drive(), remote(), shield()),
			want:  with(one, func(c *storedModulesCount) { c.ModulesCompared, c.HeldAndNotListed = 4, 1 }),
		},
		{
			// In the removing build, the shield generator held and not listed
			// is still a mismatch: only the scanner is set aside.
			name:  "another_kind_not_listed_fails",
			lines: inBuild("4.5.0.0", drive(), remote()),
			want:  with(one, func(c *storedModulesCount) { c.HeldAndNotListed, c.RemovedKind = 1, 1 }),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(at, 1), tc.lines...)
			got, err := replayStoredModulesFolder(t.Context(), f.Dir())
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("replayStoredModulesFolder = %+v, want %+v", got, tc.want)
			}
		})
	}

	// A list before any login, or in a file of the Legacy galaxy, is no case
	// and is not set aside.
	t.Run("lines_not_applied_are_no_case", func(t *testing.T) {
		f := journaltest.New(t)
		legacy := append([]string{journaltest.Fileheader{At: at, GameVersion: "3.8.0.407"}.Line()}, start[1:]...)
		f.Journal(journaltest.Name(at, 1), append(legacy, first, journaltest.StoredModules{At: sec(10)}.Line())...)
		f.Journal(journaltest.Name(at.Add(time.Hour), 1), journaltest.Fileheader{At: at.Add(time.Hour)}.Line(), journaltest.StoredModules{At: at.Add(time.Hour)}.Line())
		got, err := replayStoredModulesFolder(t.Context(), f.Dir())
		if err != nil {
			t.Fatal(err)
		}
		if got != (storedModulesCount{}) {
			t.Errorf("replayStoredModulesFolder = %+v, want nothing counted", got)
		}
	})

	t.Run("count_line", func(t *testing.T) {
		c := storedModulesCount{Cases: 62, Matched: 62, SetAside: 1, ModulesCompared: 1240, RemovedKind: 2}
		if got, want := c.String(), "replay stored modules: cases=62 matched=62 set_aside=1 modules_compared=1240 removed_kind=2"; got != want {
			t.Errorf("String() = %q, want %q", got, want)
		}
		c = storedModulesCount{WrongCode: 1, WrongPlace: 2, WrongBlueprint: 3, WrongGrade: 4, WrongProgress: 5, HeldAndNotListed: 6, ListedAndNotHeld: 7, RemovedKind: 8}
		if got, want := c.mismatches(), "code=1 place=2 blueprint=3 grade=4 progress=5 held_and_not_listed=6 listed_and_not_held=7"; got != want {
			t.Errorf("mismatches() = %q, want %q", got, want)
		}
	})
}
