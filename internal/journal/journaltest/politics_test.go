package journaltest

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestNewFieldsAtZeroWriteTheLineOfBefore checks that a place builder whose
// politics are left at their zero value, a Powerplay builder whose fields
// are, a Loadout whose rebuy cost is and a Module whose ammunition is,
// writes byte for byte the line it wrote before the field was added: the
// stored journal folders and every test built on these lines stay as they
// were. Each case is a subtest of its name.
func TestNewFieldsAtZeroWriteTheLineOfBefore(t *testing.T) {
	const unread = `"Unread_Text":"made up", "Unread_Nested":{"Flag":true,"List":[1,2.5,"three"]} }`
	const head = `{ "timestamp":"2026-12-01T12:00:00Z", "event":`
	for name, c := range map[string]struct{ got, want string }{
		"location": {Location{}.Line(), head + `"Location", "DistFromStarLS":500.25, "Docked":false, "Taxi":false, "Multicrew":false, ` +
			`"StarSystem":"Sol", "SystemAddress":10000000001, "StarPos":[0,0,0], "Body":"Earth", "BodyID":3, "BodyType":"Planet", ` +
			`"OnFoot":false, "InSRV":false, ` + unread},
		"location_docked": {Location{Docked: true, OnFoot: true}.Line(), head + `"Location", "DistFromStarLS":500.25, "Docked":true, ` +
			`"StationName":"Abraham Lincoln", "StationType":"Orbis", "MarketID":3000000001, "StationFaction":{"Name":"Made Up Faction"}, ` +
			`"Taxi":false, "Multicrew":false, "StarSystem":"Sol", "SystemAddress":10000000001, "StarPos":[0,0,0], "Body":"Earth", "BodyID":3, ` +
			`"BodyType":"Planet", "OnFoot":true, "InSRV":false, ` + unread},
		"fsd_jump": {FSDJump{}.Line(), head + `"FSDJump", "Taxi":false, "Multicrew":false, "StarSystem":"Sol", "SystemAddress":10000000001, ` +
			`"StarPos":[0,0,0], "Body":"Sol", "BodyID":0, "BodyType":"Star", "JumpDist":8.25, "FuelUsed":0.5, "FuelLevel":1.5, ` + unread},
		"carrier_jump": {CarrierJump{}.Line(), head + `"CarrierJump", "Docked":false, "Taxi":false, "Multicrew":false, "StarSystem":"Sol", ` +
			`"SystemAddress":10000000001, "StarPos":[0,0,0], "Body":"Earth", "BodyID":3, "BodyType":"Planet", ` + unread},
		"carrier_jump_docked": {CarrierJump{Docked: true}.Line(), head + `"CarrierJump", "Docked":true, "StationName":"X0X-00X", ` +
			`"StationType":"FleetCarrier", "MarketID":3000000001, "StationFaction":{"Name":"Made Up Faction"}, "Taxi":false, ` +
			`"Multicrew":false, "StarSystem":"Sol", "SystemAddress":10000000001, "StarPos":[0,0,0], "Body":"Earth", "BodyID":3, ` +
			`"BodyType":"Planet", ` + unread},
		"powerplay":      {Powerplay{}.Line(), head + `"Powerplay", "Power":"Made Up Power", "Rank":3, "Merits":1234, "TimePledged":86400, ` + unread},
		"powerplay_join": {PowerplayJoin{}.Line(), head + `"PowerplayJoin", "Power":"Made Up Power", ` + unread},
		"powerplay_merits": {PowerplayMerits{}.Line(), head + `"PowerplayMerits", "Power":"Made Up Power", "MeritsGained":50, ` +
			`"TotalMerits":1284, ` + unread},
		"powerplay_rank": {PowerplayRank{}.Line(), head + `"PowerplayRank", "Power":"Made Up Power", "Rank":4, ` + unread},
		"loadout": {Loadout{}.Line(), head + `"Loadout", "Ship":"sidewinder", "ShipID":1, "ShipName":"Made Up", "ShipIdent":"TP-01", ` +
			`"ModulesValue":0, "HullValue":0, "HullHealth":1, "UnladenMass":26.5, "CargoCapacity":4, "MaxJumpRange":9.25, ` +
			`"FuelCapacity":{"Main":2,"Reserve":0.25}, "Rebuy":0, ` +
			`"Modules":[{"Health":1,"Item":"int_powerplant_size2_class1","On":true,"Priority":1,"Slot":"PowerPlant"}], ` + unread},
		"module": {Module{Slot: "MediumHardpoint2", Item: "hpt_multicannon_gimbal_medium", Priority: 2}.Object(),
			`{ "Slot":"MediumHardpoint2", "Item":"hpt_multicannon_gimbal_medium", "On":true, "Priority":2, "Health":1, "Value":1000 }`},
		"docked": {Docked{}.Line(), head + `"Docked", "StationName":"Abraham Lincoln", "StationType":"Orbis", "Taxi":false, ` +
			`"Multicrew":false, "StarSystem":"Sol", "SystemAddress":10000000001, "MarketID":3000000001, "StationServices":["dock","refuel"], ` +
			`"DistFromStarLS":500.25, ` + unread},
		"undocked": {Undocked{}.Line(), head + `"Undocked", "StationName":"Abraham Lincoln", "StationType":"Orbis", ` +
			`"MarketID":3000000001, "Taxi":false, "Multicrew":false, ` + unread},
		"listed_mission": {Missions{Active: []ListedMission{{MissionID: 5, Expires: 60}}}.Line(), head + `"Missions", ` +
			`"Active":[ { "MissionID":5, "Name":"Mission_Delivery", "PassengerMission":false, "Expires":60 } ], "Failed":[], "Complete":[], ` + unread},
		"conflict_side": {ConflictSide{Name: "A", Stake: "Made Up Port", WonDays: 1}.object(),
			`{ "Name":"A", "Stake":"Made Up Port", "WonDays":1 }`},
		"modified_value_as_text": {Modifier{Label: "WeaponMode", ValueStr: "$MADE_UP_Mode;"}.object(),
			`{ "Label":"WeaponMode", "ValueStr":"$MADE_UP_Mode;", "ValueStr_Localised":"Made Up" }`},
	} {
		t.Run(name, func(t *testing.T) {
			if c.got != c.want {
				t.Errorf("\n got %s\nwant %s", c.got, c.want)
			}
		})
	}
}

// TestLoadoutBuildersWriteWhatTheyAreGiven checks that the rebuy cost of a
// Loadout and the ammunition of a Module are written as given, a value of a
// type the game never writes among them, and that a module's two keys stand
// after Priority and before Health, where the game writes them.
func TestLoadoutBuildersWriteWhatTheyAreGiven(t *testing.T) {
	for name, c := range map[string]struct {
		rebuy, clip, hopper any
	}{
		"numbers":     {1234500, 90, 2100},
		"zero":        {0, 0, 0},
		"fraction":    {2.5, 1.5, -1},
		"wrong_types": {"lots", true, map[string]any{"a": 1.0}},
	} {
		t.Run(name, func(t *testing.T) {
			m := Module{Slot: "MediumHardpoint2", Item: "hpt_multicannon_gimbal_medium", AmmoInClip: c.clip, AmmoInHopper: c.hopper}
			got := decodeLine(t, Loadout{Rebuy: c.rebuy, Modules: []Module{m}}.Line())
			if g, _ := json.Marshal(got["Rebuy"]); string(g) != mustJSON(t, c.rebuy) {
				t.Errorf("Rebuy = %s, want %s", g, mustJSON(t, c.rebuy))
			}
			module := got["Modules"].([]any)[0].(map[string]any)
			for key, want := range map[string]any{"AmmoInClip": c.clip, "AmmoInHopper": c.hopper} {
				if g, _ := json.Marshal(module[key]); string(g) != mustJSON(t, want) {
					t.Errorf("%s = %s, want %s", key, g, mustJSON(t, want))
				}
			}
			object := m.Object()
			order := []int{
				strings.Index(object, `"Priority"`), strings.Index(object, `"AmmoInClip"`),
				strings.Index(object, `"AmmoInHopper"`), strings.Index(object, `"Health"`),
			}
			for i := 1; i < len(order); i++ {
				if order[i-1] < 0 || order[i] <= order[i-1] {
					t.Errorf("keys out of the game's order: %s", object)
					break
				}
			}
		})
	}
}

// TestDisplayTextBuildersWriteWhatTheyAreGiven checks that each of the four
// display texts a builder can write, the twin of a station's name, of a
// listed mission's name, of a stake and of a modified value given as text,
// is written as given, a value of a type the game never writes among them,
// directly after the key it is the twin of.
func TestDisplayTextBuildersWriteWhatTheyAreGiven(t *testing.T) {
	for name, value := range map[string]any{
		"text": "Made Up Text", "empty": "", "spaces": "  ", "number": 7, "object": map[string]any{"a": 1.0}, "boolean": true,
	} {
		t.Run(name, func(t *testing.T) {
			for line, c := range map[string]struct {
				object       string
				key, twinKey string
			}{
				"docked":         {Docked{StationNameLocalised: value}.Line(), "StationName", "StationName_Localised"},
				"undocked":       {Undocked{StationNameLocalised: value}.Line(), "StationName", "StationName_Localised"},
				"location":       {Location{Docked: true, StationNameLocalised: value}.Line(), "StationName", "StationName_Localised"},
				"listed_mission": {onlyItem(listedMissions([]ListedMission{{NameLocalised: value}})), "Name", "Name_Localised"},
				"conflict_side":  {ConflictSide{Name: "A", Stake: "B", StakeLocalised: value}.object(), "Stake", "Stake_Localised"},
				"modified_value": {Modifier{Label: "WeaponMode", ValueStr: "$MADE_UP_Mode;", ValueStrLocalised: value}.object(),
					"ValueStr", "ValueStr_Localised"},
			} {
				var got map[string]any
				if err := json.Unmarshal([]byte(c.object), &got); err != nil {
					t.Fatalf("%s: %v: %s", line, err, c.object)
				}
				if g, _ := json.Marshal(got[c.twinKey]); string(g) != mustJSON(t, value) {
					t.Errorf("%s: %s = %s, want %s", line, c.twinKey, g, mustJSON(t, value))
				}
				if i, j := strings.Index(c.object, `"`+c.key+`":`), strings.Index(c.object, `"`+c.twinKey+`":`); i < 0 || j < i ||
					!strings.HasPrefix(c.object[i:], `"`+c.key+`":`+encode(got[c.key])+`, "`+c.twinKey+`":`) {
					t.Errorf("%s: %s is not directly after %s: %s", line, c.twinKey, c.key, c.object)
				}
			}
		})
	}
	// Omit leaves out a modified value's display text, which is written
	// otherwise even when given none.
	if got := (Modifier{Label: "WeaponMode", ValueStr: "x", Omit: []string{"ValueStr_Localised"}}).object(); strings.Contains(got, "_Localised") {
		t.Errorf("a modified value with its display text left out: %s", got)
	}
}

// onlyItem returns the one object of a list a builder wrote.
func onlyItem(l any) string {
	return strings.TrimSuffix(strings.TrimPrefix(string(l.(verbatim)), "[ "), " ]")
}

// TestPowerplayBuildersWriteWhatTheyAreGiven checks that each field of the
// Powerplay and Reputation builders writes its key, a rank of 0 and an empty
// Power among them, and that the two made-up Powers differ.
func TestPowerplayBuildersWriteWhatTheyAreGiven(t *testing.T) {
	if DefaultPower == OtherPower {
		t.Fatalf("the two made-up Powers are both %q", DefaultPower)
	}
	for name, c := range map[string]struct {
		line string
		want map[string]any
	}{
		"powerplay": {Powerplay{Power: OtherPower, Rank: 0, Merits: 15000, TimePledged: -1}.Line(),
			map[string]any{"Power": OtherPower, "Rank": 0.0, "Merits": 15000.0, "TimePledged": -1.0}},
		"powerplay_wrong_types": {Powerplay{Power: Empty, Rank: "high", Merits: []int{1}}.Line(),
			map[string]any{"Power": "", "Rank": "high", "Merits": []any{1.0}, "TimePledged": 86400.0}},
		"join":     {PowerplayJoin{Power: OtherPower}.Line(), map[string]any{"Power": OtherPower}},
		"leave":    {PowerplayLeave{}.Line(), map[string]any{"Power": DefaultPower}},
		"leave_of": {PowerplayLeave{Power: OtherPower}.Line(), map[string]any{"Power": OtherPower}},
		"defect":   {PowerplayDefect{}.Line(), map[string]any{"FromPower": DefaultPower, "ToPower": OtherPower}},
		"defect_back": {PowerplayDefect{FromPower: OtherPower, ToPower: DefaultPower}.Line(),
			map[string]any{"FromPower": OtherPower, "ToPower": DefaultPower}},
		"merits": {PowerplayMerits{Power: OtherPower, MeritsGained: 7, TotalMerits: 0}.Line(),
			map[string]any{"Power": OtherPower, "MeritsGained": 7.0, "TotalMerits": 0.0}},
		"rank": {PowerplayRank{Rank: 0}.Line(), map[string]any{"Power": DefaultPower, "Rank": 0.0}},
		"reputation": {Reputation{Empire: 90, Federation: -90, Alliance: 0, Independent: 100}.Line(),
			map[string]any{"Empire": 90.0, "Federation": -90.0, "Alliance": 0.0, "Independent": 100.0}},
		"reputation_defaults": {Reputation{}.Line(),
			map[string]any{"Empire": 12.5, "Federation": 45.25, "Alliance": -3.75, "Independent": 0.5}},
	} {
		got := decodeLine(t, c.line)
		for k, want := range c.want {
			if g, _ := json.Marshal(got[k]); string(g) != mustJSON(t, want) {
				t.Errorf("%s: %s = %s, want %s", name, k, g, mustJSON(t, want))
			}
		}
	}
}

// TestPlacePoliticsAreWrittenAsTheGameDoes checks that the politics of a
// place line are written with the game's keys, each where the game writes
// it, and only when given.
func TestPlacePoliticsAreWrittenAsTheGameDoes(t *testing.T) {
	p := everyPolitics()
	for name, line := range map[string]string{
		"location":     Location{Politics: p}.Line(),
		"fsd_jump":     FSDJump{Politics: p}.Line(),
		"carrier_jump": CarrierJump{Politics: p}.Line(),
	} {
		got := decodeLine(t, line)
		for _, key := range []string{
			"SystemAllegiance", "SystemGovernment", "SystemGovernment_Localised", "SystemSecurity", "SystemSecurity_Localised",
			"SystemFaction", "ControllingPower", "Powers", "PowerplayState", "PowerplayStateControlProgress",
			"PowerplayStateReinforcement", "PowerplayStateUndermining", "Factions", "Conflicts",
		} {
			if _, ok := got[key]; !ok {
				t.Errorf("%s: the line lacks %s: %s", name, key, line)
			}
		}
		// The place's keys come before the politics' and the Unread keys
		// last, as for every builder.
		if i, j := strings.Index(line, `"StarPos"`), strings.Index(line, `"SystemAllegiance"`); i < 0 || j < i {
			t.Errorf("%s: the system's texts are not after StarPos: %s", name, line)
		}
		if !strings.HasSuffix(line, `"Unread_Nested":{"Flag":true,"List":[1,2.5,"three"]} }`) {
			t.Errorf("%s: the Unread keys are not last: %s", name, line)
		}
	}

	t.Run("each_key_of_a_faction_and_a_conflict", func(t *testing.T) {
		line := FSDJump{Politics: Politics{
			Factions: []Faction{{Name: "Made Up Faction", Influence: 0.25, MyReputation: 35,
				ActiveStates: []string{"Boom"}, PendingStates: []string{"War"}, RecoveringStates: []string{}}},
			Conflicts: []Conflict{{Status: Empty, Faction1: ConflictSide{Name: "A"}, Faction2: ConflictSide{Name: "B", Stake: "Made Up Port", WonDays: 3}}},
		}}.Line()
		var raw struct {
			Factions  []map[string]any
			Conflicts []map[string]any
		}
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			t.Fatal(err)
		}
		f := raw.Factions[0]
		for k, want := range map[string]any{
			"Name": "Made Up Faction", "FactionState": "None", "Government": "Democracy", "Influence": 0.25,
			"Allegiance": "Independent", "Happiness": "$Faction_HappinessBand2;", "Happiness_Localised": "Happy", "MyReputation": 35.0,
			"ActiveStates": []any{map[string]any{"State": "Boom"}}, "PendingStates": []any{map[string]any{"State": "War", "Trend": 0.0}},
			"RecoveringStates": []any{},
		} {
			if g, _ := json.Marshal(f[k]); string(g) != mustJSON(t, want) {
				t.Errorf("the faction's %s = %s, want %s", k, g, mustJSON(t, want))
			}
		}
		c := raw.Conflicts[0]
		for k, want := range map[string]any{
			"WarType": "war", "Status": "",
			"Faction1": map[string]any{"Name": "A", "Stake": "", "WonDays": 0.0},
			"Faction2": map[string]any{"Name": "B", "Stake": "Made Up Port", "WonDays": 3.0},
		} {
			if g, _ := json.Marshal(c[k]); string(g) != mustJSON(t, want) {
				t.Errorf("the conflict's %s = %s, want %s", k, g, mustJSON(t, want))
			}
		}
	})

	t.Run("unoccupied", func(t *testing.T) {
		line := FSDJump{Politics: Politics{Powerplay: &SystemPowerplay{
			State: "Unoccupied", Powers: []string{DefaultPower, OtherPower},
			ConflictProgress: []ConflictProgress{{Power: DefaultPower, Progress: 0.5}, {Power: OtherPower, Progress: 1.25}},
		}}}.Line()
		got := decodeLine(t, line)
		if _, ok := got["ControllingPower"]; ok {
			t.Errorf("an unoccupied system has a controlling Power: %s", line)
		}
		want := []any{map[string]any{"Power": DefaultPower, "ConflictProgress": 0.5}, map[string]any{"Power": OtherPower, "ConflictProgress": 1.25}}
		if g, _ := json.Marshal(got["PowerplayConflictProgress"]); string(g) != mustJSON(t, want) {
			t.Errorf("conflict progress = %s, want %s", g, mustJSON(t, want))
		}
	})

	t.Run("empty_texts", func(t *testing.T) {
		got := decodeLine(t, Location{Politics: Politics{Allegiance: Empty, ControllingFaction: Empty, Powerplay: &SystemPowerplay{State: Empty}}}.Line())
		for k, want := range map[string]any{
			"SystemAllegiance": "", "SystemFaction": map[string]any{"Name": ""}, "PowerplayState": "",
		} {
			if g, _ := json.Marshal(got[k]); string(g) != mustJSON(t, want) {
				t.Errorf("%s = %s, want %s", k, g, mustJSON(t, want))
			}
		}
	})
}

// mustJSON returns v as JSON.
func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
