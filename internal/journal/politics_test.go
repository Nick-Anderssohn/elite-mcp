package journal

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// The tests of the politics of a place line. Every Power and faction is made
// up.

// placeLines are the three place lines, each built with the politics given.
var placeLines = []struct {
	name string
	line func(p journaltest.Politics) string
}{
	{"location", func(p journaltest.Politics) string { return journaltest.Location{Docked: true, Politics: p}.Line() }},
	{"fsd_jump", func(p journaltest.Politics) string { return journaltest.FSDJump{Politics: p}.Line() }},
	{"carrier_jump", func(p journaltest.Politics) string { return journaltest.CarrierJump{Docked: true, Politics: p}.Line() }},
}

// splitPlace returns the place an event of a place line gives, with no
// politics, and its politics.
func splitPlace(t *testing.T, e commander.Event) (commander.Event, commander.Politics) {
	t.Helper()
	switch e := e.(type) {
	case commander.Located:
		p := e.Politics
		e.Politics = commander.Politics{}
		return e, p
	case commander.Jumped:
		p := e.Politics
		e.Politics = commander.Politics{}
		return e, p
	case commander.CarrierJumped:
		p := e.Politics
		e.Politics = commander.Politics{}
		return e, p
	}
	t.Fatalf("%T is not the event of a place line", e)
	return nil, commander.Politics{}
}

// politicsOfLine decodes a place line and returns its politics, failing the
// test unless the line gives the same place as the line base, which has no
// politics.
func politicsOfLine(t *testing.T, line, base string) commander.Politics {
	t.Helper()
	place, politics := splitPlace(t, decodeOne(t, line))
	want, none := splitPlace(t, decodeOne(t, base))
	if !reflect.DeepEqual(place, want) {
		t.Errorf("the politics changed the place:\n got %+v\nwant %+v", place, want)
	}
	if !reflect.DeepEqual(none, commander.Politics{}) {
		t.Errorf("a line with no politics gave %+v", none)
	}
	return politics
}

// override returns line with key set to the raw JSON value: a key written a
// second time, after the first, is the one a decoder reads.
func override(line, key, value string) string {
	return strings.TrimSuffix(line, " }") + `, "` + key + `":` + value + " }"
}

// fullPolitics is politics with every key, and want what a decoder gives of
// them.
func fullPolitics() (journaltest.Politics, commander.Politics) {
	str := commander.Some[string]
	f := commander.Some[float64]
	p := journaltest.Politics{
		Allegiance:              "Federation",
		Government:              "$government_Democracy;",
		GovernmentLocalised:     "Democracy",
		Security:                "$SYSTEM_SECURITY_high;",
		SecurityLocalised:       "High Security",
		ControllingFaction:      "Made Up Faction",
		ControllingFactionState: "Boom",
		Powerplay: &journaltest.SystemPowerplay{
			State: "Fortified", ControllingPower: journaltest.DefaultPower,
			Powers:          []string{journaltest.DefaultPower, journaltest.OtherPower},
			ControlProgress: 0.75, Reinforcement: 1200, Undermining: 300,
		},
		Factions: []journaltest.Faction{
			{Name: "Made Up Faction", FactionState: "Boom", Government: "Corporate", Influence: 0.45, Allegiance: "Federation",
				HappinessLocalised: "Elated", MyReputation: 35,
				ActiveStates: []string{"Boom", "Expansion"}, PendingStates: []string{"War"}, RecoveringStates: []string{"Election"}},
			{Name: "Another Made Up Faction", Influence: 0.55, MyReputation: -12.5},
		},
		Conflicts: []journaltest.Conflict{{
			WarType: "election", Status: "pending",
			Faction1: journaltest.ConflictSide{Name: "Made Up Faction", Stake: "Made Up Port", WonDays: 1},
			Faction2: journaltest.ConflictSide{Name: "Another Made Up Faction"},
		}},
	}
	want := commander.Politics{
		Allegiance:         str("Federation"),
		Government:         str("Democracy"),
		Security:           str("High Security"),
		ControllingFaction: str("Made Up Faction"),
		PowerplayPart:      commander.PartGiven,
		Powerplay: commander.SystemPowerplay{
			State: str("Fortified"), ControllingPower: str(journaltest.DefaultPower),
			Powers:          []string{journaltest.DefaultPower, journaltest.OtherPower},
			ControlProgress: f(0.75), Reinforcement: commander.Some[int64](1200), Undermining: commander.Some[int64](300),
		},
		FactionsPart: commander.PartGiven,
		Factions: []commander.Faction{
			{Name: "Made Up Faction", State: str("Boom"), Government: str("Corporate"), Influence: f(0.45), Allegiance: str("Federation"),
				Happiness: str("Elated"), Reputation: f(35),
				ActiveStates: []string{"Boom", "Expansion"}, PendingStates: []string{"War"}, RecoveringStates: []string{"Election"}},
			{Name: "Another Made Up Faction", State: str("None"), Government: str("Democracy"), Influence: f(0.55),
				Allegiance: str("Independent"), Happiness: str("Happy"), Reputation: f(-12.5)},
		},
		ConflictsPart: commander.PartGiven,
		Conflicts: []commander.Conflict{{
			WarType: str("election"), Status: str("pending"),
			Faction1: commander.ConflictSide{Name: "Made Up Faction", Stake: str("Made Up Port"), WonDays: commander.Some(1)},
			Faction2: commander.ConflictSide{Name: "Another Made Up Faction", WonDays: commander.Some(0)},
		}},
	}
	return p, want
}

// TestDecodePolitics checks that each place line gives the politics of its
// system, read apart from the place: each part given, absent or unreadable,
// each text given or not, and every name as the line writes it.
func TestDecodePolitics(t *testing.T) {
	full, fullWant := fullPolitics()
	at := func(name string) func(journaltest.Politics) string {
		for _, p := range placeLines {
			if p.name == name {
				return p.line
			}
		}
		t.Fatalf("no place line %s", name)
		return nil
	}
	base := func(line func(journaltest.Politics) string) string { return line(journaltest.Politics{}) }

	t.Run("location", func(t *testing.T) {
		line := at("location")
		if got := politicsOfLine(t, line(full), base(line)); !reflect.DeepEqual(got, fullWant) {
			t.Errorf("got\n%+v\nwant\n%+v", got, fullWant)
		}
	})

	t.Run("fsd_jump", func(t *testing.T) {
		// A jump into a system no Power controls, which two Powers are
		// trying to take, one past what taking it needs.
		line := at("fsd_jump")
		p := journaltest.Politics{Allegiance: "Independent", Powerplay: &journaltest.SystemPowerplay{
			State: "Unoccupied", Powers: []string{journaltest.DefaultPower, journaltest.OtherPower},
			ConflictProgress: []journaltest.ConflictProgress{
				{Power: journaltest.DefaultPower, Progress: 0.25}, {Power: journaltest.OtherPower, Progress: 1.5},
			},
		}}
		want := commander.Politics{
			Allegiance:    commander.Some("Independent"),
			PowerplayPart: commander.PartGiven,
			Powerplay: commander.SystemPowerplay{
				State:  commander.Some("Unoccupied"),
				Powers: []string{journaltest.DefaultPower, journaltest.OtherPower},
				ConflictProgress: []commander.PowerProgress{
					{Power: journaltest.DefaultPower, Progress: commander.Some(0.25)},
					{Power: journaltest.OtherPower, Progress: commander.Some(1.5)},
				},
			},
		}
		if got := politicsOfLine(t, line(p), base(line)); !reflect.DeepEqual(got, want) {
			t.Errorf("got\n%+v\nwant\n%+v", got, want)
		}
		if got := politicsOfLine(t, line(full), base(line)); !reflect.DeepEqual(got, fullWant) {
			t.Errorf("got\n%+v\nwant\n%+v", got, fullWant)
		}
	})

	t.Run("carrier_jump", func(t *testing.T) {
		line := at("carrier_jump")
		if got := politicsOfLine(t, line(full), base(line)); !reflect.DeepEqual(got, fullWant) {
			t.Errorf("got\n%+v\nwant\n%+v", got, fullWant)
		}
		// A control progress the game wrote wrongly, in the thousands, and
		// one below 0, are passed on as written.
		for _, v := range []float64{4294.25, -0.5} {
			got := politicsOfLine(t, line(journaltest.Politics{Powerplay: &journaltest.SystemPowerplay{ControlProgress: v}}), base(line))
			if got.PowerplayPart != commander.PartGiven || got.Powerplay.ControlProgress != commander.Some(v) {
				t.Errorf("a control progress of %v gave %+v", v, got)
			}
		}
	})

	t.Run("no_politics_keys", func(t *testing.T) {
		for _, p := range placeLines {
			if got := politicsOfLine(t, base(p.line), base(p.line)); !reflect.DeepEqual(got, commander.Politics{}) {
				t.Errorf("%s: a line with no politics gave %+v", p.name, got)
			}
			// A part whose key is null is absent too, and a part's other keys
			// without it give nothing: Powers without a PowerplayState.
			line := override(override(override(base(p.line), "PowerplayState", "null"), "Factions", "null"), "Conflicts", "null")
			line = override(line, "Powers", `[ "`+journaltest.DefaultPower+`" ]`)
			if got := politicsOfLine(t, line, base(p.line)); !reflect.DeepEqual(got, commander.Politics{}) {
				t.Errorf("%s: a line with null parts gave %+v", p.name, got)
			}
		}
		// The texts alone, and no part.
		line := at("fsd_jump")
		got := politicsOfLine(t, line(journaltest.Politics{Allegiance: "Alliance", Security: "$SYSTEM_SECURITY_low;"}), base(line))
		want := commander.Politics{Allegiance: commander.Some("Alliance"), Security: commander.Some("$SYSTEM_SECURITY_low;")}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})

	t.Run("empty_texts", func(t *testing.T) {
		line := at("location")
		p := journaltest.Politics{
			Allegiance:          journaltest.Empty,
			Government:          "$government_Democracy;",
			GovernmentLocalised: journaltest.Empty, // the symbol stands in for an empty text
			Security:            "   ",
			ControllingFaction:  journaltest.Empty,
			Powerplay:           &journaltest.SystemPowerplay{State: journaltest.Empty},
			Factions: []journaltest.Faction{{Name: "Made Up Faction", Happiness: journaltest.Empty, HappinessLocalised: journaltest.Empty,
				ActiveStates: []string{"", "Boom", "  "}}},
			Conflicts: []journaltest.Conflict{{Status: journaltest.Empty,
				Faction1: journaltest.ConflictSide{Name: "A", Stake: " "}, Faction2: journaltest.ConflictSide{Name: "B"}}},
		}
		got := politicsOfLine(t, line(p), base(line))
		str := commander.Some[string]
		want := commander.Politics{
			Government:    str("$government_Democracy;"),
			PowerplayPart: commander.PartGiven,
			FactionsPart:  commander.PartGiven,
			Factions: []commander.Faction{{Name: "Made Up Faction", State: str("None"), Government: str("Democracy"),
				Influence: commander.Some(0.0), Allegiance: str("Independent"), Reputation: commander.Some(0.0),
				ActiveStates: []string{"Boom"}}},
			ConflictsPart: commander.PartGiven,
			Conflicts: []commander.Conflict{{WarType: str("war"),
				Faction1: commander.ConflictSide{Name: "A", WonDays: commander.Some(0)},
				Faction2: commander.ConflictSide{Name: "B", WonDays: commander.Some(0)}}},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got\n%+v\nwant\n%+v", got, want)
		}
		// A faction's other texts, empty or of spaces, are not given.
		line2 := override(base(line), "Factions", `[ { "Name":"A", "FactionState":"", "Government":" ", "Allegiance":"", "Happiness_Localised":"  " } ]`)
		got = politicsOfLine(t, line2, base(line))
		if want := []commander.Faction{{Name: "A"}}; got.FactionsPart != commander.PartGiven || !reflect.DeepEqual(got.Factions, want) {
			t.Errorf("a faction of empty texts gave %v %+v, want %+v", got.FactionsPart, got.Factions, want)
		}
		// A text of the system of the wrong type is not given, and the rest
		// is read.
		line3 := override(override(line(full), "SystemAllegiance", "7"), "SystemFaction", `"Made Up Faction"`)
		got = politicsOfLine(t, line3, base(line))
		wantWrong := fullWant
		wantWrong.Allegiance, wantWrong.ControllingFaction = commander.Opt[string]{}, commander.Opt[string]{}
		if !reflect.DeepEqual(got, wantWrong) {
			t.Errorf("texts of the wrong type gave\n%+v\nwant\n%+v", got, wantWrong)
		}
		line4 := override(override(line(full), "SystemGovernment_Localised", "[]"), "SystemFaction", `{ "Name":3 }`)
		got = politicsOfLine(t, line4, base(line))
		wantWrong = fullWant
		wantWrong.Government, wantWrong.ControllingFaction = str("$government_Democracy;"), commander.Opt[string]{}
		if !reflect.DeepEqual(got, wantWrong) {
			t.Errorf("a localised text of the wrong type gave\n%+v\nwant\n%+v", got, wantWrong)
		}
	})

	// unreadable checks that each value of key, set on a line with full
	// politics, makes exactly the part of part unreadable, holding nothing,
	// and leaves the rest as it was.
	unreadable := func(t *testing.T, key string, values []string, part func(*commander.Politics) *commander.Part) {
		t.Helper()
		for _, p := range placeLines {
			for _, v := range values {
				got := politicsOfLine(t, override(p.line(full), key, v), base(p.line))
				want := fullWant
				*part(&want) = commander.PartUnreadable
				switch key {
				case "Factions":
					want.Factions = nil
				case "Conflicts":
					want.Conflicts = nil
				default:
					want.Powerplay = commander.SystemPowerplay{}
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("%s with %s %s:\n got %+v\nwant %+v", p.name, key, v, got, want)
				}
			}
		}
	}
	powerplayPart := func(p *commander.Politics) *commander.Part { return &p.PowerplayPart }
	factionsPart := func(p *commander.Politics) *commander.Part { return &p.FactionsPart }
	conflictsPart := func(p *commander.Politics) *commander.Part { return &p.ConflictsPart }

	t.Run("unreadable_powerplay", func(t *testing.T) {
		for key, values := range map[string][]string{
			"PowerplayState":                {"7", "[]", "{}"},
			"ControllingPower":              {"7", `[ "x" ]`},
			"Powers":                        {`"Made Up Power"`, "[ 1 ]", "[ null ]", "{}"},
			"PowerplayStateControlProgress": {`"half"`, "[]"},
			"PowerplayStateReinforcement":   {"1.5", `"1200"`},
			"PowerplayStateUndermining":     {"true", "{}"},
			"PowerplayConflictProgress": {"{}", `"x"`, "[ null ]", `[ { "ConflictProgress":0.5 } ]`,
				`[ { "Power":"Made Up Power", "ConflictProgress":"far" } ]`, `[ { "Power":3, "ConflictProgress":0.5 } ]`},
		} {
			unreadable(t, key, values, powerplayPart)
		}
	})

	t.Run("unreadable_factions", func(t *testing.T) {
		unreadable(t, "Factions", []string{
			"{}", `"Made Up Faction"`, "[ 1 ]",
			`[ { "Name":"A", "Influence":"high" } ]`,
			`[ { "Name":"A", "MyReputation":"friendly" } ]`,
			`[ { "Name":"A", "FactionState":7 } ]`,
			`[ { "Name":"A", "Happiness_Localised":[] } ]`,
			`[ { "Name":"A", "ActiveStates":"Boom" } ]`,
			`[ { "Name":"A", "PendingStates":[ { "State":3, "Trend":0 } ] } ]`,
			`[ { "Name":"A", "RecoveringStates":{} } ]`,
			`[ { "Name":7 } ]`,
		}, factionsPart)
	})

	t.Run("unreadable_conflicts", func(t *testing.T) {
		side := `{ "Name":"B", "Stake":"", "WonDays":0 }`
		unreadable(t, "Conflicts", []string{
			"{}", `"war"`, "[ 1 ]",
			`[ { "WarType":1, "Status":"active", "Faction1":` + side + `, "Faction2":` + side + ` } ]`,
			`[ { "WarType":"war", "Status":[], "Faction1":` + side + `, "Faction2":` + side + ` } ]`,
			`[ { "WarType":"war", "Status":"active", "Faction1":"A", "Faction2":` + side + ` } ]`,
			`[ { "WarType":"war", "Status":"active", "Faction1":{ "Name":"A", "WonDays":1.5 }, "Faction2":` + side + ` } ]`,
			`[ { "WarType":"war", "Status":"active", "Faction1":{ "Name":"A", "Stake":3 }, "Faction2":` + side + ` } ]`,
			`[ { "WarType":"war", "Status":"active", "Faction1":{ "Stake":"", "WonDays":1 }, "Faction2":` + side + ` } ]`,
			`[ { "WarType":"war", "Status":"active", "Faction1":` + side + ` } ]`,
			`[ { "WarType":"war", "Status":"active", "Faction1":` + side + `, "Faction2":null } ]`,
			"[ null ]",
		}, conflictsPart)
		// Built with a builder: a side with no name, and a conflict with no
		// second side.
		for _, c := range []journaltest.Conflict{
			{Faction1: journaltest.ConflictSide{Omit: []string{"Name"}}, Faction2: journaltest.ConflictSide{Name: "B"}},
			{Faction1: journaltest.ConflictSide{Name: "A"}, Omit: []string{"Faction2"}},
		} {
			line := at("fsd_jump")
			got := politicsOfLine(t, line(journaltest.Politics{Conflicts: []journaltest.Conflict{c}}), base(line))
			if got.ConflictsPart != commander.PartUnreadable || got.Conflicts != nil {
				t.Errorf("%+v gave %v %+v, want the conflicts unreadable", c, got.ConflictsPart, got.Conflicts)
			}
		}
	})

	t.Run("a_list_over_its_bound", func(t *testing.T) {
		line := at("fsd_jump")
		names := func(n int, prefix string) []string {
			out := make([]string, n)
			for i := range out {
				out[i] = fmt.Sprintf("%s %d", prefix, i+1)
			}
			return out
		}
		factions := func(n int) []journaltest.Faction {
			out := make([]journaltest.Faction, n)
			for i, name := range names(n, "Made Up Faction") {
				out[i] = journaltest.Faction{Name: name}
			}
			return out
		}
		progress := func(n int) []journaltest.ConflictProgress {
			out := make([]journaltest.ConflictProgress, n)
			for i, name := range names(n, "Made Up Power") {
				out[i] = journaltest.ConflictProgress{Power: name, Progress: 0.5}
			}
			return out
		}
		conflicts := func(n int) []journaltest.Conflict {
			out := make([]journaltest.Conflict, n)
			for i := range out {
				out[i] = journaltest.Conflict{Faction1: journaltest.ConflictSide{Name: "A"}, Faction2: journaltest.ConflictSide{Name: "B"}}
			}
			return out
		}
		states := func(n int) []string { return names(n, "State") }
		for _, c := range []struct {
			name     string
			at, over journaltest.Politics
			part     func(*commander.Politics) *commander.Part
		}{
			{"factions", journaltest.Politics{Factions: factions(commander.MaxFactions)},
				journaltest.Politics{Factions: factions(commander.MaxFactions + 1)}, factionsPart},
			{"active_states",
				journaltest.Politics{Factions: []journaltest.Faction{{Name: "A", ActiveStates: states(commander.MaxFactionStates)}}},
				journaltest.Politics{Factions: []journaltest.Faction{{Name: "A", ActiveStates: states(commander.MaxFactionStates + 1)}}}, factionsPart},
			{"pending_states",
				journaltest.Politics{Factions: []journaltest.Faction{{Name: "A", PendingStates: states(commander.MaxFactionStates)}}},
				journaltest.Politics{Factions: []journaltest.Faction{{Name: "A", PendingStates: states(commander.MaxFactionStates + 1)}}}, factionsPart},
			{"recovering_states",
				journaltest.Politics{Factions: []journaltest.Faction{{Name: "A", RecoveringStates: states(commander.MaxFactionStates)}}},
				journaltest.Politics{Factions: []journaltest.Faction{{Name: "A", RecoveringStates: states(commander.MaxFactionStates + 1)}}}, factionsPart},
			{"powers",
				journaltest.Politics{Powerplay: &journaltest.SystemPowerplay{Powers: names(commander.MaxPowers, "Made Up Power")}},
				journaltest.Politics{Powerplay: &journaltest.SystemPowerplay{Powers: names(commander.MaxPowers+1, "Made Up Power")}}, powerplayPart},
			{"conflict_progress",
				journaltest.Politics{Powerplay: &journaltest.SystemPowerplay{State: "Unoccupied", ConflictProgress: progress(commander.MaxPowers)}},
				journaltest.Politics{Powerplay: &journaltest.SystemPowerplay{State: "Unoccupied", ConflictProgress: progress(commander.MaxPowers + 1)}}, powerplayPart},
			{"conflicts", journaltest.Politics{Conflicts: conflicts(commander.MaxConflicts)},
				journaltest.Politics{Conflicts: conflicts(commander.MaxConflicts + 1)}, conflictsPart},
		} {
			got := politicsOfLine(t, line(c.at), base(line))
			if *c.part(&got) != commander.PartGiven {
				t.Errorf("%s at its bound: %v, want given", c.name, *c.part(&got))
			}
			got = politicsOfLine(t, line(c.over), base(line))
			if *c.part(&got) != commander.PartUnreadable {
				t.Errorf("%s over its bound: %v, want unreadable", c.name, *c.part(&got))
			}
			if got.Factions != nil || got.Conflicts != nil || !reflect.DeepEqual(got.Powerplay, commander.SystemPowerplay{}) {
				t.Errorf("%s over its bound holds %+v, want nothing", c.name, got)
			}
		}
		// At its bound, every entry is kept.
		got := politicsOfLine(t, line(journaltest.Politics{Factions: factions(commander.MaxFactions)}), base(line))
		if len(got.Factions) != commander.MaxFactions || got.Factions[commander.MaxFactions-1].Name != fmt.Sprintf("Made Up Faction %d", commander.MaxFactions) {
			t.Errorf("%d factions at the bound, want %d in the line's order", len(got.Factions), commander.MaxFactions)
		}
	})

	t.Run("a_faction_without_a_name", func(t *testing.T) {
		for _, p := range placeLines {
			got := politicsOfLine(t, p.line(journaltest.Politics{Factions: []journaltest.Faction{
				{Name: "Made Up Faction"}, {Name: "Another Made Up Faction", Omit: []string{"Name"}},
			}}), base(p.line))
			if got.FactionsPart != commander.PartUnreadable || got.Factions != nil {
				t.Errorf("%s: a faction without a name gave %v %+v, want the factions unreadable", p.name, got.FactionsPart, got.Factions)
			}
			got = politicsOfLine(t, override(base(p.line), "Factions", `[ { "Name":"A" }, null ]`), base(p.line))
			if got.FactionsPart != commander.PartUnreadable {
				t.Errorf("%s: a null faction gave %v, want the factions unreadable", p.name, got.FactionsPart)
			}
		}
	})

	t.Run("an_empty_name_is_kept", func(t *testing.T) {
		line := at("location")
		got := politicsOfLine(t, line(journaltest.Politics{
			Powerplay: &journaltest.SystemPowerplay{State: "Exploited", ControllingPower: journaltest.Empty, Powers: []string{"", " "},
				ConflictProgress: []journaltest.ConflictProgress{{Power: "", Progress: 0.5}}},
			Factions:  []journaltest.Faction{{Name: ""}, {Name: " Made Up Faction "}},
			Conflicts: []journaltest.Conflict{{Faction1: journaltest.ConflictSide{Name: ""}, Faction2: journaltest.ConflictSide{Name: " "}}},
		}), base(line))
		if got.PowerplayPart != commander.PartGiven || got.Powerplay.ControllingPower != commander.Some("") ||
			!reflect.DeepEqual(got.Powerplay.Powers, []string{"", " "}) ||
			!reflect.DeepEqual(got.Powerplay.ConflictProgress, []commander.PowerProgress{{Power: "", Progress: commander.Some(0.5)}}) {
			t.Errorf("the Powerplay part = %v %+v, want every Power as written", got.PowerplayPart, got.Powerplay)
		}
		if got.FactionsPart != commander.PartGiven || len(got.Factions) != 2 || got.Factions[0].Name != "" || got.Factions[1].Name != " Made Up Faction " {
			t.Errorf("the factions = %v %+v, want every name as written", got.FactionsPart, got.Factions)
		}
		if got.ConflictsPart != commander.PartGiven || len(got.Conflicts) != 1 ||
			got.Conflicts[0].Faction1.Name != "" || got.Conflicts[0].Faction2.Name != " " {
			t.Errorf("the conflicts = %v %+v, want every name as written", got.ConflictsPart, got.Conflicts)
		}
	})
}

// TestPoliticsNeverChangesThePlace checks that a place line whose every key
// of the politics is malformed decodes to the same place as the line without
// them, with every part unreadable and no text given; that a line its place
// decoder drops is dropped whatever its politics; and that no key of the
// politics is required.
func TestPoliticsNeverChangesThePlace(t *testing.T) {
	malformed := map[string]string{
		"SystemAllegiance": "1", "SystemGovernment": "[]", "SystemGovernment_Localised": "{}",
		"SystemSecurity": "true", "SystemSecurity_Localised": "2", "SystemFaction": `"Made Up Faction"`,
		"PowerplayState": "3", "ControllingPower": "4", "Powers": `"x"`, "PowerplayStateControlProgress": `"x"`,
		"PowerplayStateReinforcement": "[]", "PowerplayStateUndermining": "{}", "PowerplayConflictProgress": `"x"`,
		"Factions": `"x"`, "Conflicts": "7",
	}
	allUnreadable := commander.Politics{
		PowerplayPart: commander.PartUnreadable, FactionsPart: commander.PartUnreadable, ConflictsPart: commander.PartUnreadable,
	}
	full, fullWant := fullPolitics()
	for _, p := range placeLines {
		t.Run(p.name, func(t *testing.T) {
			base := p.line(journaltest.Politics{})
			bad := base
			for key, value := range malformed {
				bad = override(bad, key, value)
			}
			if got := politicsOfLine(t, bad, base); !reflect.DeepEqual(got, allUnreadable) {
				t.Errorf("every key malformed gave %+v, want every part unreadable", got)
			}
			// Malformed after a well-formed line's keys: the same.
			bad = p.line(full)
			for key, value := range malformed {
				bad = override(bad, key, value)
			}
			if got := politicsOfLine(t, bad, base); !reflect.DeepEqual(got, allUnreadable) {
				t.Errorf("every key of a full line malformed gave %+v, want every part unreadable", got)
			}
			// Well formed, the place is the same too.
			if got := politicsOfLine(t, p.line(full), base); !reflect.DeepEqual(got, fullWant) {
				t.Errorf("got %+v, want %+v", got, fullWant)
			}
			// No key of the politics is required.
			for key := range malformed {
				line := strings.Replace(p.line(full), `"`+key+`":`, `"Unread_`+key+`":`, 1)
				if _, known, ok := decodeLine([]byte(line)); !known || !ok {
					t.Errorf("without %s the line was dropped", key)
				}
			}
			// A line its place decoder drops stays dropped, whatever its
			// politics.
			for _, dropped := range []string{
				override(p.line(full), "StarSystem", "7"),
				override(p.line(full), "SystemAddress", `"1"`),
				override(p.line(full), "Body", "[]"),
				override(bad, "timestamp", `"yesterday"`),
				strings.Replace(p.line(full), `"StarSystem":`, `"Unread_StarSystem":`, 1),
			} {
				if events, _, ok := decodeLine([]byte(dropped)); ok || events != nil {
					t.Errorf("kept, want the line dropped: %s", dropped)
				}
			}
		})
	}
}
