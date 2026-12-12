package app

import (
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// TestDisplayTextsThroughTheReader checks, end to end through the real reader
// and on both protocol paths, the four display texts the game writes beside
// a value it can write as a symbol. Every symbol and display text is made up,
// in the form the game writes them.
//
//   - station: the player docks at a station a Docked line names by a symbol,
//     with its display text, takes a mission there, is sent back there by a
//     redirect that names the symbol, and opens the shipyard there, whose
//     list names the symbol and holds a ship stored there. Every answer shows
//     the display text, and none the symbol; the mission sent back is ready
//     to hand in.
//   - mission: a login's list names two missions whose acceptance is in no
//     file, one with a title: its name is the title, the other's its code.
//   - stake: a conflict with the display text on one side: that side's stake
//     is the text, the other's the plain stake.
//   - modified_value: a module with two values given as text, one with its
//     display text left out: the first is shown by its display text, the
//     second as the game wrote it.
func TestDisplayTextsThroughTheReader(t *testing.T) {
	at := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	askedAt := sec(600)

	const (
		symbol      = "$MADE_UP_Station:#index=1;"
		stationText = "Made Up Station"
		market      = 3700000001
	)
	// login returns a login block, in space in Sol, its location carrying the
	// politics given, and its mission list the missions given.
	login := func(politics journaltest.Politics, listed ...journaltest.ListedMission) []string {
		return []string{
			journaltest.Fileheader{At: at}.Line(),
			journaltest.Commander{At: sec(1)}.Line(),
			journaltest.LoadGame{At: sec(1)}.Line(),
			journaltest.Location{At: sec(5), Politics: politics}.Line(),
			journaltest.Missions{At: sec(10), Active: listed}.Line(),
		}
	}
	ask := func(t *testing.T, lines []string, check func(t *testing.T, ask func(tool string, args map[string]any) (string, map[string]any))) {
		t.Helper()
		f := journaltest.New(t)
		f.Journal(journaltest.Name(at, 1), lines...)
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			cs, _ := connectToJournals(t, f.Dir(), askedAt, p)
			check(t, func(tool string, args map[string]any) (string, map[string]any) {
				return mcptest.Answer(t, callTool(t, cs, tool, args))
			})
		})
	}

	t.Run("station", func(t *testing.T) {
		lines := append(login(journaltest.Politics{}),
			journaltest.Docked{At: sec(20), StationName: symbol, StationNameLocalised: stationText, StationType: "Coriolis", MarketID: market}.Line(),
			journaltest.MissionAccepted{At: sec(30)}.Line(),
			journaltest.MissionRedirected{At: sec(40), NewDestinationSystem: journaltest.DefaultSystem, NewDestinationStation: symbol}.Line(),
			journaltest.StoredShips{At: sec(50), StationName: symbol, MarketID: market,
				ShipsHere: []journaltest.ListedShip{{ShipID: 7, ShipType: "eagle", ShipTypeLocalised: "Eagle"}}, ShipsRemote: []journaltest.ListedShip{}}.Line(),
		)
		ask(t, lines, func(t *testing.T, ask func(string, map[string]any) (string, map[string]any)) {
			status, got := ask("commander_status", map[string]any{})
			if got["station"] != stationText {
				t.Errorf("commander_status station = %v, want %q: %s", got["station"], stationText, status)
			}
			text, got := ask("missions", map[string]any{})
			rows, _ := got["missions"].([]any)
			if len(rows) != 1 {
				t.Fatalf("missions = %v, want one row: %s", got["missions"], text)
			}
			row, _ := rows[0].(map[string]any)
			if row["origin_station"] != stationText || row["destination_station"] != stationText || row["status"] != "ready_to_hand_in" {
				t.Errorf("mission = %v, want its origin and destination shown by %q, ready to hand in", row, stationText)
			}
			stored, got := ask("stored_ships", map[string]any{})
			ships, _ := got["ships"].([]any)
			quoted, _ := got["transfers_quoted_to"].(map[string]any)
			if len(ships) != 1 || ships[0].(map[string]any)["station"] != stationText || quoted["station"] != stationText {
				t.Errorf("stored_ships = %s, want the ship's station and transfers_quoted_to shown by %q", stored, stationText)
			}
			for name, answer := range map[string]string{"commander_status": status, "missions": text, "stored_ships": stored} {
				if strings.Contains(answer, "MADE_UP") {
					t.Errorf("%s holds the symbol: %s", name, answer)
				}
			}
		})
	})

	t.Run("mission", func(t *testing.T) {
		lines := login(journaltest.Politics{},
			journaltest.ListedMission{MissionID: 11, Name: "Mission_Made_Up_Titled", NameLocalised: "Made Up Mission Title", Expires: 3600},
			journaltest.ListedMission{MissionID: 12, Name: "Mission_Made_Up_Untitled", Expires: 7200},
		)
		ask(t, lines, func(t *testing.T, ask func(string, map[string]any) (string, map[string]any)) {
			text, got := ask("missions", map[string]any{})
			names := map[any]any{}
			rows, _ := got["missions"].([]any)
			for _, r := range rows {
				row, _ := r.(map[string]any)
				names[row["name"]] = row["details_known"]
			}
			if len(names) != 2 || names["Made Up Mission Title"] != false || names["Mission_Made_Up_Untitled"] != false {
				t.Errorf("missions = %s, want the title of the one and the code of the other, each with details_known false", text)
			}
		})
	})

	t.Run("stake", func(t *testing.T) {
		lines := login(journaltest.Politics{Conflicts: []journaltest.Conflict{{
			Faction1: journaltest.ConflictSide{Name: "Made Up Faction", Stake: "$MADE_UP_Stake;", StakeLocalised: "Made Up Port", WonDays: 1},
			Faction2: journaltest.ConflictSide{Name: "Another Made Up Faction", Stake: "Made Up Outpost"},
		}}})
		ask(t, lines, func(t *testing.T, ask func(string, map[string]any) (string, map[string]any)) {
			text, got := ask("current_system_politics", map[string]any{})
			conflicts, _ := got["conflicts"].([]any)
			if len(conflicts) != 1 {
				t.Fatalf("conflicts = %v, want one: %s", got["conflicts"], text)
			}
			c, _ := conflicts[0].(map[string]any)
			one, _ := c["faction_1"].(map[string]any)
			two, _ := c["faction_2"].(map[string]any)
			if one["stake"] != "Made Up Port" || two["stake"] != "Made Up Outpost" {
				t.Errorf("stakes = %v and %v, want the display text of the first side and the plain stake of the second", one["stake"], two["stake"])
			}
		})
	})

	t.Run("modified_value", func(t *testing.T) {
		lines := append(login(journaltest.Politics{}),
			journaltest.Loadout{At: sec(15), Modules: []journaltest.Module{
				{Slot: "PowerPlant", Item: "int_powerplant_size2_class1", Priority: 1},
				{Slot: "MediumHardpoint1", Item: "hpt_pulselaser_fixed_medium", Engineering: &journaltest.Engineering{
					BlueprintName: "Weapon_Efficient", Level: 1, Quality: 0.5,
					Modifiers: []journaltest.Modifier{
						{Label: "WeaponMode", ValueStr: "$MADE_UP_Mode;", ValueStrLocalised: "Made Up Mode"},
						{Label: "DamageType", ValueStr: "$MADE_UP_Damage;", Omit: []string{"ValueStr_Localised"}},
					},
				}},
			}}.Line())
		ask(t, lines, func(t *testing.T, ask func(string, map[string]any) (string, map[string]any)) {
			text, got := ask("ship_loadout", map[string]any{"modules": []string{"MediumHardpoint1"}})
			modules, _ := got["modules"].([]any)
			if len(modules) != 1 {
				t.Fatalf("modules = %v, want the one asked for: %s", got["modules"], text)
			}
			values, _ := modules[0].(map[string]any)["modified_values"].([]any)
			texts := map[any]any{}
			for _, v := range values {
				m, _ := v.(map[string]any)
				texts[m["label"]] = m["value_text"]
			}
			if texts["WeaponMode"] != "Made Up Mode" || texts["DamageType"] != "$MADE_UP_Damage;" {
				t.Errorf("value_text = %v, want the display text of the first value and the plain text of the second: %s", texts, text)
			}
		})
	})
}
