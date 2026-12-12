package journal

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// Every symbol and display text of these tests is made up, in the form the
// game writes a value it names by a symbol.

// twinPlace is one place a twin of the four display texts sits at: the line
// that holds it there, with the twin's value as given (nil writes no key),
// and what the display text sets in the events of that line written with no
// twin.
type twinPlace struct {
	line func(twin any) string
	with func(events []commander.Event, text commander.Opt[string]) []commander.Event
}

// twinPlaces are the places of the four display texts, by name: the station's
// name on the three lines that give it, the title of a listed mission, the
// stake of a conflict on the three place lines, and a modified value given as
// text on a Loadout module and on EngineerCraft.
func twinPlaces() map[string]twinPlace {
	const symbol = "$MADE_UP_Station:#index=1;"
	conflict := func(twin any) []journaltest.Conflict {
		return []journaltest.Conflict{{
			Faction1: journaltest.ConflictSide{Name: "Made Up Faction", Stake: "$MADE_UP_Stake;", StakeLocalised: twin, WonDays: 1},
			Faction2: journaltest.ConflictSide{Name: "Another Made Up Faction", Stake: "$MADE_UP_Stake;", StakeLocalised: twin},
		}}
	}
	stakes := func(p *commander.Politics, text commander.Opt[string]) {
		p.Conflicts[0].Faction1.StakeText, p.Conflicts[0].Faction2.StakeText = text, text
	}
	modifiers := func(twin any) []journaltest.Modifier {
		m := journaltest.Modifier{Label: "WeaponMode", ValueStr: "$MADE_UP_Mode;", ValueStrLocalised: twin}
		if twin == nil {
			m.Omit = []string{"ValueStr_Localised"}
		}
		return []journaltest.Modifier{{Label: "Mass", Value: 26, OriginalValue: 20}, m}
	}
	valueText := func(e *commander.Engineering, text commander.Opt[string]) {
		e.Modifiers.Value[1].ValueStrText = text
	}
	listed := func(twin any) []journaltest.ListedMission {
		return []journaltest.ListedMission{{MissionID: 1, Name: "Mission_Made_Up", NameLocalised: twin, Expires: 600}}
	}
	return map[string]twinPlace{
		"docked": {
			line: func(twin any) string {
				return journaltest.Docked{StationName: symbol, StationNameLocalised: twin}.Line()
			},
			with: func(events []commander.Event, text commander.Opt[string]) []commander.Event {
				e := events[0].(commander.Docked)
				e.StationText = text
				return []commander.Event{e}
			},
		},
		"undocked": {
			line: func(twin any) string {
				return journaltest.Undocked{StationName: symbol, StationNameLocalised: twin}.Line()
			},
			with: func(events []commander.Event, text commander.Opt[string]) []commander.Event {
				e := events[0].(commander.Undocked)
				e.StationText = text
				return []commander.Event{e}
			},
		},
		"location": {
			line: func(twin any) string {
				return journaltest.Location{Docked: true, StationName: symbol, StationNameLocalised: twin,
					Politics: journaltest.Politics{Conflicts: conflict(nil)}}.Line()
			},
			with: func(events []commander.Event, text commander.Opt[string]) []commander.Event {
				e := events[0].(commander.Located)
				e.StationText = text
				return []commander.Event{e}
			},
		},
		"listed_mission": {
			line: func(twin any) string {
				return journaltest.Missions{Active: listed(twin), Failed: listed(twin), Complete: listed(twin)}.Line()
			},
			with: func(events []commander.Event, text commander.Opt[string]) []commander.Event {
				e := events[0].(commander.LoginListsArrived)
				lists := e.Missions.Value
				lists.Active = []commander.ListedMission{lists.Active[0]}
				lists.Failed = []commander.ListedMission{lists.Failed[0]}
				lists.Complete = []commander.ListedMission{lists.Complete[0]}
				lists.Active[0].Title, lists.Failed[0].Title, lists.Complete[0].Title = text, text, text
				e.Missions = commander.Some(lists)
				return []commander.Event{e}
			},
		},
		"stake_location": {
			line: func(twin any) string {
				return journaltest.Location{Politics: journaltest.Politics{Conflicts: conflict(twin)}}.Line()
			},
			with: func(events []commander.Event, text commander.Opt[string]) []commander.Event {
				e := events[0].(commander.Located)
				e.Politics.Conflicts = append([]commander.Conflict(nil), e.Politics.Conflicts...)
				stakes(&e.Politics, text)
				return []commander.Event{e}
			},
		},
		"stake_fsd_jump": {
			line: func(twin any) string {
				return journaltest.FSDJump{Politics: journaltest.Politics{Conflicts: conflict(twin)}}.Line()
			},
			with: func(events []commander.Event, text commander.Opt[string]) []commander.Event {
				e := events[0].(commander.Jumped)
				e.Politics.Conflicts = append([]commander.Conflict(nil), e.Politics.Conflicts...)
				stakes(&e.Politics, text)
				return []commander.Event{e}
			},
		},
		"stake_carrier_jump": {
			line: func(twin any) string {
				return journaltest.CarrierJump{Politics: journaltest.Politics{Conflicts: conflict(twin)}}.Line()
			},
			with: func(events []commander.Event, text commander.Opt[string]) []commander.Event {
				e := events[0].(commander.CarrierJumped)
				e.Politics.Conflicts = append([]commander.Conflict(nil), e.Politics.Conflicts...)
				stakes(&e.Politics, text)
				return []commander.Event{e}
			},
		},
		"modified_value_loadout": {
			line: func(twin any) string {
				return journaltest.Loadout{Modules: []journaltest.Module{{Slot: "MediumHardpoint1", Item: "hpt_pulselaser_fixed_medium",
					Engineering: &journaltest.Engineering{Modifiers: modifiers(twin)}}}}.Line()
			},
			with: func(events []commander.Event, text commander.Opt[string]) []commander.Event {
				e := events[0].(commander.ShipSeen)
				m := e.Modules.Value[0]
				eng := m.Engineering.Value
				eng.Modifiers = commander.Some(append([]commander.Modifier(nil), eng.Modifiers.Value...))
				valueText(&eng, text)
				m.Engineering = commander.Some(eng)
				e.Modules = commander.Some([]commander.FittedModule{m})
				return []commander.Event{e}
			},
		},
		"modified_value_roll": {
			line: func(twin any) string {
				return journaltest.EngineerCraft{Engineering: journaltest.Engineering{Modifiers: modifiers(twin)}}.Line()
			},
			with: func(events []commander.Event, text commander.Opt[string]) []commander.Event {
				e := events[0].(commander.ModuleEngineered)
				e.Engineering.Modifiers = commander.Some(append([]commander.Modifier(nil), e.Engineering.Modifiers.Value...))
				valueText(&e.Engineering, text)
				return append([]commander.Event{e}, events[1:]...)
			},
		},
	}
}

// decodeAll decodes a line that must be kept.
func decodeAll(t *testing.T, line string) []commander.Event {
	t.Helper()
	events, known, ok := decodeLine([]byte(line))
	if !known || !ok || len(events) == 0 {
		t.Fatalf("decodeLine: known=%v ok=%v events=%d, want the line kept, for %s", known, ok, len(events), line)
	}
	return events
}

// TestDisplayTexts checks that the reader gives each of the four display
// texts beside its plain value, by one rule: a twin that holds a text that
// is not empty or only spaces gives that text, any other twin gives none and
// changes nothing else of its line, and a line with no twin decodes as it
// did before the twins were read.
func TestDisplayTexts(t *testing.T) {
	const text = "Made Up Display Text"
	given := func(t *testing.T, places ...string) {
		t.Helper()
		all := twinPlaces()
		for _, name := range places {
			p := all[name]
			without := decodeAll(t, p.line(nil))
			want := p.with(decodeAll(t, p.line(nil)), commander.Some(text))
			if got := decodeAll(t, p.line(text)); !reflect.DeepEqual(got, want) {
				t.Errorf("%s with a display text:\n got %+v\nwant %+v", name, got, want)
			}
			// The plain value stays as the line writes it: decoding the line
			// with no twin gives the very events but for the display text.
			if again := p.with(decodeAll(t, p.line(nil)), commander.Opt[string]{}); !reflect.DeepEqual(again, without) {
				t.Errorf("%s: setting no display text changed the events: %+v", name, again)
			}
		}
	}

	t.Run("station_name", func(t *testing.T) { given(t, "docked", "undocked", "location") })
	t.Run("listed_mission", func(t *testing.T) { given(t, "listed_mission") })
	t.Run("stake", func(t *testing.T) { given(t, "stake_location", "stake_fsd_jump", "stake_carrier_jump") })
	t.Run("modified_value", func(t *testing.T) { given(t, "modified_value_loadout", "modified_value_roll") })

	t.Run("a_twin_that_holds_no_text_changes_nothing", func(t *testing.T) {
		for value, twin := range map[string]any{
			"empty": "", "spaces": "   ", "null": json.RawMessage("null"), "number": 7.5,
			"object": map[string]any{"Text": "Made Up"}, "boolean": true,
		} {
			for name, p := range twinPlaces() {
				want := decodeAll(t, p.line(nil))
				if got := decodeAll(t, p.line(twin)); !reflect.DeepEqual(got, want) {
					t.Errorf("%s with a twin that is %s:\n got %+v\nwant the line with no twin %+v", name, value, got, want)
				}
			}
		}
		// None makes a part of the politics unreadable or leaves the mission
		// lists not given.
		for _, twin := range []any{7.5, map[string]any{}, true, []any{"x"}} {
			located := decodeAll(t, twinPlaces()["stake_location"].line(twin))[0].(commander.Located)
			if located.Politics.ConflictsPart != commander.PartGiven || len(located.Politics.Conflicts) != 1 {
				t.Errorf("a stake's twin %v: conflicts %v, want given", twin, located.Politics.ConflictsPart)
			}
			lists := decodeAll(t, twinPlaces()["listed_mission"].line(twin))[0].(commander.LoginListsArrived)
			if !lists.Missions.Given || len(lists.Missions.Value.Active) != 1 {
				t.Errorf("a listed mission's twin %v: lists %+v, want given", twin, lists.Missions)
			}
		}
	})

	t.Run("a_line_without_a_twin_decodes_as_before", func(t *testing.T) {
		docked := decodeOne(t, journaltest.Docked{}.Line()).(commander.Docked)
		if docked.StationName != journaltest.DefaultStation || docked.StationText.Given {
			t.Errorf("a Docked with no twin = %+v, want its name and no display text", docked)
		}
		located := decodeOne(t, journaltest.Location{Docked: true}.Line()).(commander.Located)
		if located.StationName != commander.Some(journaltest.DefaultStation) || located.StationText.Given {
			t.Errorf("a Location with no twin = %+v, want its station's name and no display text", located)
		}
		undocked := decodeOne(t, journaltest.Undocked{}.Line()).(commander.Undocked)
		if undocked.StationName != commander.Some(journaltest.DefaultStation) || undocked.StationText.Given {
			t.Errorf("an Undocked with no twin = %+v, want its name and no display text", undocked)
		}
		lists := decodeOne(t, journaltest.Missions{Active: []journaltest.ListedMission{{MissionID: 9}}}.Line()).(commander.LoginListsArrived)
		if m := lists.Missions.Value.Active[0]; m.Name != commander.Some(journaltest.DefaultMissionName) || m.Title.Given {
			t.Errorf("a listed mission with no twin = %+v, want its code and no title", m)
		}
		jumped := decodeOne(t, journaltest.FSDJump{Politics: journaltest.Politics{Conflicts: []journaltest.Conflict{{
			Faction1: journaltest.ConflictSide{Name: "A", Stake: "Made Up Port"}, Faction2: journaltest.ConflictSide{Name: "B"},
		}}}}.Line()).(commander.Jumped)
		if side := jumped.Politics.Conflicts[0].Faction1; side.Stake != commander.Some("Made Up Port") || side.StakeText.Given {
			t.Errorf("a stake with no twin = %+v, want the stake and no display text", side)
		}
		roll := decodeRoll(t, journaltest.EngineerCraft{Engineering: journaltest.Engineering{Modifiers: []journaltest.Modifier{
			{Label: "WeaponMode", ValueStr: "$MADE_UP_Mode;", Omit: []string{"ValueStr_Localised"}},
		}}}.Line())
		if m := roll.Engineering.Modifiers.Value[0]; m.ValueStr != commander.Some("$MADE_UP_Mode;") || m.ValueStrText.Given {
			t.Errorf("a modified value with no twin = %+v, want its text and no display text", m)
		}
		// CarrierJump, Embark, Disembark and the stored lists have no twin of
		// a station's name: one written there changes nothing.
		for name, line := range map[string][2]string{
			"carrier_jump": {journaltest.CarrierJump{Docked: true}.Line(),
				`{ "timestamp":"2026-12-01T12:00:00Z", "event":"CarrierJump", "Docked":true, "StationName":"X0X-00X", "StationName_Localised":"Made Up", "StarSystem":"Sol", "SystemAddress":10000000001 }`},
			"embark": {journaltest.Embark{OnStation: true}.Line(),
				`{ "timestamp":"2026-12-01T12:00:00Z", "event":"Embark", "StationName":"Abraham Lincoln", "StationName_Localised":"Made Up" }`},
		} {
			with := decodeAll(t, line[1])
			if name == "carrier_jump" {
				if e := with[0].(commander.CarrierJumped); e.StationName != commander.Some(journaltest.DefaultCarrier) {
					t.Errorf("%s with a twin = %+v, want its plain name", name, e)
				}
			} else if e := with[0].(commander.Boarded); e.StationName != commander.Some(journaltest.DefaultStation) {
				t.Errorf("%s with a twin = %+v, want its plain name", name, e)
			}
			decodeAll(t, line[0])
		}
	})
}
