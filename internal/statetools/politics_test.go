package statetools_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// currentSystemPolitics is the tool's name, as a client calls it.
const currentSystemPolitics = "current_system_politics"

// politicsAt is the made-up time of the line a politics view comes from.
var politicsAt = fixedNow.Add(-45 * time.Minute)

// systemFaction is a faction as commander gives it, with every text given.
func systemFaction(name string, influence float64, state string, controls bool) commander.SystemFaction {
	return commander.SystemFaction{
		Faction: commander.Faction{
			Name: name, State: commander.Some(state), Government: commander.Some("Democracy"),
			Influence: commander.Some(influence), Allegiance: commander.Some("Federation"),
			Happiness: commander.Some("Happy"), Reputation: commander.Some(12.5),
			ActiveStates: []string{state},
		},
		ControlsSystem: controls,
	}
}

// politicsView is a view of a system examplePower controls, Fortified, with
// three made-up factions by influence, one with a pending war, and a war
// between the second and the third; the player is pledged to examplePower.
func politicsView() commander.PoliticsView {
	party := systemFaction("Made Up Party", 0.5, "Boom", true)
	union := systemFaction("Made Up Union", 0.3, "War", false)
	union.PendingStates = []string{"Expansion"}
	league := systemFaction("Made Up League", 0.2, "War", false)
	league.Reputation, league.Happiness = commander.Opt[float64]{}, commander.Opt[string]{}
	league.RecoveringStates = []string{"Outbreak"}
	return commander.PoliticsView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 30, FilesWalked: 2}},
		Politics: commander.SystemPolitics{
			Known: commander.KnownYes, System: "Example System", At: politicsAt,
			Allegiance: commander.Some("Federation"), Government: commander.Some("Democracy"),
			Security: commander.Some("High Security"), ControllingFaction: commander.Some("Made Up Party"),
			PowerplayPart: commander.PartGiven,
			Powerplay: commander.SystemPowerplay{
				State: commander.Some("Fortified"), ControllingPower: commander.Some(examplePower),
				Powers:          []string{examplePower, otherPower},
				ControlProgress: commander.Some(0.42), Reinforcement: commander.Some(int64(1200)), Undermining: commander.Some(int64(300)),
			},
			FactionsPart:  commander.PartGiven,
			Factions:      []commander.SystemFaction{party, union, league},
			ConflictsPart: commander.PartGiven,
			Conflicts: []commander.Conflict{{
				WarType: commander.Some("war"), Status: commander.Some("active"),
				Faction1: commander.ConflictSide{Name: "Made Up Union", Stake: commander.Some("Made Up Port"), WonDays: commander.Some(2)},
				Faction2: commander.ConflictSide{Name: "Made Up League", WonDays: commander.Some(1)},
			}},
			Pledged: true, PledgedPower: commander.Some(examplePower),
			ControlledByPledgedPower: commander.Some(true), PledgedPowerPresent: commander.Some(true),
		},
	}
}

// powerplayOf returns the powerplay object of an answer, failing the test
// when there is none.
func powerplayOf(t *testing.T, got map[string]any) map[string]any {
	t.Helper()
	pp, ok := got["powerplay"].(map[string]any)
	if !ok {
		t.Fatalf("powerplay = %v, want an object", got["powerplay"])
	}
	return pp
}

func TestSystemPoliticsOutput(t *testing.T) {
	t.Run("controlled", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{politics: politicsView()}, currentSystemPolitics, map[string]any{})
		want := decode(t, `{
			"system": "Example System", "politics_as_of": "`+timestamp(politicsAt)+`",
			"allegiance": "Federation", "government": "Democracy", "security": "High Security", "controlling_faction": "Made Up Party",
			"powerplay": {
				"state": "Fortified", "controlling_power": "`+examplePower+`", "powers": ["`+examplePower+`", "`+otherPower+`"],
				"control_progress": 0.42, "reinforcement": 1200, "undermining": 300, "conflict_progress": [],
				"pledged_power": "`+examplePower+`", "controlled_by_pledged_power": true, "pledged_power_present": true
			},
			"factions": [
				{"name": "Made Up Party", "influence": 0.5, "state": "Boom", "government": "Democracy", "allegiance": "Federation",
				 "happiness": "Happy", "reputation": 12.5, "controls_system": true,
				 "active_states": ["Boom"], "pending_states": [], "recovering_states": []},
				{"name": "Made Up Union", "influence": 0.3, "state": "War", "government": "Democracy", "allegiance": "Federation",
				 "happiness": "Happy", "reputation": 12.5, "controls_system": false,
				 "active_states": ["War"], "pending_states": ["Expansion"], "recovering_states": []},
				{"name": "Made Up League", "influence": 0.2, "state": "War", "government": "Democracy", "allegiance": "Federation",
				 "controls_system": false,
				 "active_states": ["War"], "pending_states": [], "recovering_states": ["Outbreak"]}
			],
			"conflicts": [
				{"type": "war", "status": "active",
				 "faction_1": {"name": "Made Up Union", "stake": "Made Up Port", "days_won": 2},
				 "faction_2": {"name": "Made Up League", "days_won": 1}}
			]
		}`)
		if own := ownProperties(got); !reflect.DeepEqual(own, want) {
			t.Errorf("answer = %v\nwant     %v", own, want)
		}
		if len(notKnownParts(t, got)) != 0 || len(warningsOf(t, got)) != 0 {
			t.Errorf("not_known %v, warnings %v; want neither", got["not_known"], got["warnings"])
		}
	})

	t.Run("stake_by_its_display_text", func(t *testing.T) {
		v := politicsView()
		v.Politics.Conflicts = []commander.Conflict{{
			WarType: commander.Some("war"), Status: commander.Some("active"),
			Faction1: commander.ConflictSide{Name: "Made Up Union", Stake: commander.Some("$MADE_UP_Stake;"), StakeText: commander.Some("Made Up Port")},
			Faction2: commander.ConflictSide{Name: "Made Up League", Stake: commander.Some("Made Up Outpost")},
		}}
		_, got := answerTo(t, &fakeTracker{politics: v}, currentSystemPolitics, map[string]any{})
		c := rowsOf(t, got, "conflicts")[0]
		one, _ := c["faction_1"].(map[string]any)
		two, _ := c["faction_2"].(map[string]any)
		if one["stake"] != "Made Up Port" || two["stake"] != "Made Up Outpost" {
			t.Errorf("stakes = %v and %v, want the display text of the first and the plain stake of the second", one["stake"], two["stake"])
		}
	})

	t.Run("unoccupied", func(t *testing.T) {
		v := politicsView()
		v.Politics.Powerplay = commander.SystemPowerplay{
			State:  commander.Some("Unoccupied"),
			Powers: []string{otherPower, examplePower},
			ConflictProgress: []commander.PowerProgress{
				{Power: otherPower, Progress: commander.Some(0.61)},
				{Power: examplePower, Progress: commander.Some(1.2)},
			},
		}
		v.Politics.ControlledByPledgedPower = commander.Some(false)
		_, got := answerTo(t, &fakeTracker{politics: v}, currentSystemPolitics, map[string]any{})
		pp := powerplayOf(t, got)
		if pp["state"] != "Unoccupied" || pp["controlled_by_pledged_power"] != false || pp["pledged_power_present"] != true {
			t.Errorf("powerplay = %v, want Unoccupied, not controlled by the pledged Power, which is present", pp)
		}
		if _, ok := pp["controlling_power"]; ok {
			t.Errorf("powerplay has a controlling_power in a system no Power controls: %v", pp)
		}
		want := []map[string]any{{"power": otherPower, "progress": 0.61}, {"power": examplePower, "progress": 1.2}}
		if rows := rowsOf(t, pp, "conflict_progress"); !reflect.DeepEqual(rows, want) {
			t.Errorf("conflict_progress = %v\nwant %v, in the game's order", rows, want)
		}
		if len(notKnownParts(t, got)) != 0 {
			t.Errorf("not_known = %v, want nothing", got["not_known"])
		}
	})

	t.Run("no_politics_in_the_line", func(t *testing.T) {
		v := politicsView()
		v.Politics = commander.SystemPolitics{Known: commander.KnownYes, System: "Example System", At: politicsAt, Pledged: true, PledgedPower: commander.Some(examplePower)}
		_, got := answerTo(t, &fakeTracker{politics: v}, currentSystemPolitics, map[string]any{})
		want := map[string]any{"system": "Example System", "politics_as_of": timestamp(politicsAt), "factions": []any{}, "conflicts": []any{}}
		if own := ownProperties(got); !reflect.DeepEqual(own, want) {
			t.Errorf("answer = %v\nwant     %v", own, want)
		}
		if parts := notKnownParts(t, got); len(parts) != 0 {
			t.Errorf("not_known = %v, want nothing: a line with no politics leaves nothing unknown", parts)
		}
	})

	t.Run("unreadable_part", func(t *testing.T) {
		for _, tc := range []struct {
			part string
			set  func(*commander.SystemPolitics)
		}{
			{"powerplay", func(p *commander.SystemPolitics) {
				p.PowerplayPart, p.Powerplay = commander.PartUnreadable, commander.SystemPowerplay{}
				p.ControlledByPledgedPower, p.PledgedPowerPresent = commander.Opt[bool]{}, commander.Opt[bool]{}
			}},
			{"factions", func(p *commander.SystemPolitics) { p.FactionsPart, p.Factions = commander.PartUnreadable, nil }},
			{"conflicts", func(p *commander.SystemPolitics) { p.ConflictsPart, p.Conflicts = commander.PartUnreadable, nil }},
		} {
			v := politicsView()
			tc.set(&v.Politics)
			_, got := answerTo(t, &fakeTracker{politics: v}, currentSystemPolitics, map[string]any{})
			if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{tc.part}) {
				t.Errorf("%s unreadable: not_known parts = %v, want %s alone", tc.part, parts, tc.part)
				continue
			}
			e := notKnownEntry(t, got, tc.part)
			if e["why"] != "The game's line holds it in a form this version of the server cannot read." || e["how_to_get_it"] == "" {
				t.Errorf("%s unreadable: not_known = %v", tc.part, e)
			}
			switch tc.part {
			case "powerplay":
				if _, ok := got["powerplay"]; ok {
					t.Errorf("powerplay unreadable is given: %v", got["powerplay"])
				}
				if len(rowsOf(t, got, "factions")) != 3 || len(rowsOf(t, got, "conflicts")) != 1 {
					t.Errorf("an unreadable powerplay took the other parts with it")
				}
			default:
				if rows := rowsOf(t, got, tc.part); len(rows) != 0 {
					t.Errorf("%s unreadable = %v, want an empty list", tc.part, rows)
				}
				powerplayOf(t, got)
			}
		}
	})

	t.Run("not_known", func(t *testing.T) {
		for _, k := range []commander.Known{commander.NotInJournals, commander.BeyondLookBack, commander.NotWrittenYet} {
			v := commander.PoliticsView{Meta: commander.Meta{TakenAt: fixedNow, Game: commander.GameIsStarting}, Politics: commander.SystemPolitics{Known: k}}
			_, got := answerTo(t, &fakeTracker{politics: v}, currentSystemPolitics, map[string]any{})
			if own := ownProperties(got); !reflect.DeepEqual(own, map[string]any{"factions": []any{}, "conflicts": []any{}}) {
				t.Errorf("%v: answer = %v, want two empty lists alone", k, own)
			}
			if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"system", "powerplay", "factions", "conflicts"}) {
				t.Errorf("%v: not_known parts = %v, want the system and the three parts", k, parts)
			}
			for _, e := range notKnownEntries(t, got) {
				if e["why"] == "" || e["how_to_get_it"] == "" {
					t.Errorf("%v: not_known entry %v lacks why or how", k, e)
				}
			}
		}
	})

	t.Run("not_pledged", func(t *testing.T) {
		v := politicsView()
		v.Politics.Pledged, v.Politics.PledgedPower = false, commander.Opt[string]{}
		v.Politics.ControlledByPledgedPower, v.Politics.PledgedPowerPresent = commander.Opt[bool]{}, commander.Opt[bool]{}
		_, got := answerTo(t, &fakeTracker{politics: v}, currentSystemPolitics, map[string]any{})
		pp := powerplayOf(t, got)
		for _, absent := range []string{"pledged_power", "controlled_by_pledged_power", "pledged_power_present"} {
			if _, ok := pp[absent]; ok {
				t.Errorf("powerplay.%s is given and the player is not pledged: %v", absent, pp)
			}
		}
		if pp["controlling_power"] != examplePower {
			t.Errorf("powerplay = %v, want the controlling Power still given", pp)
		}
		if len(notKnownParts(t, got)) != 0 {
			t.Errorf("not_known = %v, want nothing", got["not_known"])
		}
	})

	t.Run("pledged_power_not_known", func(t *testing.T) {
		v := politicsView()
		v.Politics.PledgedPower = commander.Opt[string]{}
		v.Politics.ControlledByPledgedPower, v.Politics.PledgedPowerPresent = commander.Opt[bool]{}, commander.Opt[bool]{}
		_, got := answerTo(t, &fakeTracker{politics: v}, currentSystemPolitics, map[string]any{})
		pp := powerplayOf(t, got)
		for _, absent := range []string{"pledged_power", "controlled_by_pledged_power", "pledged_power_present"} {
			if _, ok := pp[absent]; ok {
				t.Errorf("powerplay.%s is given with the pledged Power not known: %v", absent, pp)
			}
		}
		if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"powerplay.pledged_power"}) {
			t.Errorf("not_known parts = %v, want powerplay.pledged_power", parts)
		}
		if e := notKnownEntry(t, got, "powerplay.pledged_power"); e["why"] == "" || e["how_to_get_it"] == "" {
			t.Errorf("not_known = %v, want why and how", e)
		}
	})
}

// TestSystemPoliticsTexts checks each statement current_system_politics'
// description must make, and that the tool is read-only, local and takes no
// argument.
func TestSystemPoliticsTexts(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{politics: politicsView()})
	tool := listedTool(t, cs, currentSystemPolitics)
	d := tool.Description
	for name, wants := range map[string][]string{
		"what_it_gives": {
			"the politics of the star system the player is in", "the player's reputation with it",
			"journal files on this pc", "calls no outside service",
		},
		"which_line": {
			"what the game wrote in its last line that placed the player in the system",
			"at a jump, at a login and after a death", "they do not change in the answer while the player stays",
		},
		"three_cases": {
			"powerplay is left out, and not listed in not_known, when the game's line gives no powerplay state",
			"a system can have none",
			"left out and listed in not_known, with why, when it is not known or when the game's line holds it in a form this version of the server cannot read",
			"factions and conflicts follow the same three cases",
		},
		"the_game_s_words": {
			"every word is the game's own, passed on unchanged",
			"the powerplay states seen are unoccupied, exploited, fortified and stronghold",
		},
		"control_figures": {
			"control_progress, reinforcement, undermining and conflict_progress are passed on as the game wrote them",
			"frontier documents none of them", "community tools read them so",
			"a fraction of the control points of the system's state", "below 0 when the system is set to fall a state at the cycle's end",
			"above 1 when set to rise", "a value in the thousands is a negative number the game wrote wrongly",
			"reinforcement and undermining are the control points of the current cycle",
			"a fraction of what taking the system needs, above 1 once passed",
		},
		"the_pledge": {
			"controlled_by_pledged_power and pledged_power_present are given only when the player is pledged",
			"what the game does to a pledged player in another power's system is not shown",
		},
		"influence_and_reputation": {
			"influence is a fraction of 1", "a number community tools read on a scale from -100 to 100, within which every value seen lies",
		},
		"not_shown": {
			"other systems, the stations' owners and the system's economy are not shown", "find_systems searches other systems",
			"current_system_signals lists the signals of this one",
		},
	} {
		t.Run(name, func(t *testing.T) {
			for _, want := range wants {
				if !strings.Contains(strings.ToLower(d), want) {
					t.Errorf("the description does not say %q", want)
				}
			}
		})
	}
	t.Run("no_word_for_a_faction", func(t *testing.T) {
		text := schemaTextAt(t, tool.OutputSchema, "factions", "[]", "reputation")
		if !strings.Contains(text, "with no word") {
			t.Errorf("the text of a faction's reputation = %q, want that it has no word", text)
		}
	})
	t.Run("read_only_and_local", func(t *testing.T) { readOnlyAndLocal(t, tool) })
}

// largestCurrentSystemPolitics is every list at its bound, every text long
// and every figure the largest, with every warning given.
func largestCurrentSystemPolitics(t *testing.T) {
	v := politicsView()
	long := longText(60)
	p := &v.Politics
	p.System, p.Allegiance, p.Government, p.Security, p.ControllingFaction = long, commander.Some(long), commander.Some(long), commander.Some(long), commander.Some(long)
	p.Powerplay = commander.SystemPowerplay{
		State: commander.Some(long), ControllingPower: commander.Some(long),
		ControlProgress: commander.Some(-123456.789012345), Reinforcement: commander.Some(int64(1<<63 - 1)), Undermining: commander.Some(int64(1<<63 - 1)),
	}
	for range commander.MaxPowers {
		p.Powerplay.Powers = append(p.Powerplay.Powers, long)
		p.Powerplay.ConflictProgress = append(p.Powerplay.ConflictProgress, commander.PowerProgress{Power: long, Progress: commander.Some(-123456.789012345)})
	}
	p.PledgedPower = commander.Some(long)
	states := make([]string, commander.MaxFactionStates)
	for i := range states {
		states[i] = long
	}
	p.Factions = nil
	for range commander.MaxFactions {
		f := systemFaction(long, 0.123456789012345, long, true)
		f.Government, f.Allegiance, f.Happiness = commander.Some(long), commander.Some(long), commander.Some(long)
		f.Reputation = commander.Some(-99.123456789012345)
		f.ActiveStates, f.PendingStates, f.RecoveringStates = states, states, states
		p.Factions = append(p.Factions, f)
	}
	p.Conflicts = nil
	side := commander.ConflictSide{Name: long, Stake: commander.Some(long), WonDays: commander.Some(999999999)}
	for range commander.MaxConflicts {
		p.Conflicts = append(p.Conflicts, commander.Conflict{WarType: commander.Some(long), Status: commander.Some(long), Faction1: side, Faction2: side})
	}
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	text, got := answerTo(t, &fakeTracker{politics: v}, currentSystemPolitics, map[string]any{})
	if len(rowsOf(t, got, "factions")) != commander.MaxFactions || len(rowsOf(t, got, "conflicts")) != commander.MaxConflicts ||
		len(rowsOf(t, powerplayOf(t, got), "conflict_progress")) != commander.MaxPowers {
		t.Fatalf("the answer is not the largest: %d factions, %d conflicts", len(rowsOf(t, got, "factions")), len(rowsOf(t, got, "conflicts")))
	}
	fitsBudget(t, text)
}

// currentSystemPoliticsFields are the property paths current_system_politics
// may answer with.
var currentSystemPoliticsFields = append([]string{
	"system", "politics_as_of", "allegiance", "government", "security", "controlling_faction",
	"powerplay", "powerplay.state", "powerplay.controlling_power", "powerplay.powers", "powerplay.powers[]",
	"powerplay.control_progress", "powerplay.reinforcement", "powerplay.undermining",
	"powerplay.conflict_progress", "powerplay.conflict_progress[]", "powerplay.conflict_progress[].power", "powerplay.conflict_progress[].progress",
	"powerplay.pledged_power", "powerplay.controlled_by_pledged_power", "powerplay.pledged_power_present",
	"factions", "factions[]", "factions[].name", "factions[].influence", "factions[].state", "factions[].government",
	"factions[].allegiance", "factions[].happiness", "factions[].reputation", "factions[].controls_system",
	"factions[].active_states", "factions[].active_states[]", "factions[].pending_states", "factions[].pending_states[]",
	"factions[].recovering_states", "factions[].recovering_states[]",
	"conflicts", "conflicts[]", "conflicts[].type", "conflicts[].status",
	"conflicts[].faction_1", "conflicts[].faction_1.name", "conflicts[].faction_1.stake", "conflicts[].faction_1.days_won",
	"conflicts[].faction_2", "conflicts[].faction_2.name", "conflicts[].faction_2.stake", "conflicts[].faction_2.days_won",
}, envelopeFields...)

// onlyListedCurrentSystemPolitics fills a politics view with a marker in
// every text it can hold, and checks that the answer holds only
// current_system_politics' fields, each marker only where its field goes.
func onlyListedCurrentSystemPolitics(t *testing.T) {
	v := politicsView()
	p := &v.Politics
	p.System, p.Allegiance, p.Government = "M-system", commander.Some("M-allegiance"), commander.Some("M-government")
	p.Security, p.ControllingFaction = commander.Some("M-security"), commander.Some("M-controlling")
	p.Powerplay = commander.SystemPowerplay{
		State: commander.Some("M-ppstate"), ControllingPower: commander.Some("M-controlpower"), Powers: []string{"M-presentpower"},
		ControlProgress: commander.Some(9101.5), Reinforcement: commander.Some(int64(9102)), Undermining: commander.Some(int64(9103)),
		ConflictProgress: []commander.PowerProgress{{Power: "M-progresspower", Progress: commander.Some(9104.5)}},
	}
	p.PledgedPower = commander.Some("M-pledgedpower")
	f := commander.SystemFaction{Faction: commander.Faction{
		Name: "M-factionname", State: commander.Some("M-factionstate"), Government: commander.Some("M-factiongov"),
		Influence: commander.Some(0.9105), Allegiance: commander.Some("M-factionallegiance"), Happiness: commander.Some("M-happiness"),
		Reputation: commander.Some(91.06), ActiveStates: []string{"M-active"}, PendingStates: []string{"M-pending"}, RecoveringStates: []string{"M-recovering"},
	}, ControlsSystem: true}
	p.Factions = []commander.SystemFaction{f}
	p.Conflicts = []commander.Conflict{{
		WarType: commander.Some("M-wartype"), Status: commander.Some("M-status"),
		Faction1: commander.ConflictSide{Name: "M-side1", Stake: commander.Some("M-stake1"), StakeText: commander.Some("M-stakedisplay1"), WonDays: commander.Some(9107)},
		Faction2: commander.ConflictSide{Name: "M-side2", Stake: commander.Some("M-stake2"), StakeText: commander.Some("M-stakedisplay2"), WonDays: commander.Some(9108)},
	}}
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	requireEveryStringMarked(t, reflect.ValueOf(v), "PoliticsView")
	// The second side has no display text, so its plain stake is shown; the
	// first is shown by its display text alone.
	v.Politics.Conflicts[0].Faction2.StakeText = commander.Opt[string]{}

	text, got := answerTo(t, &fakeTracker{politics: v}, currentSystemPolitics, map[string]any{})
	onlyListed(t, text, got, currentSystemPoliticsFields, map[string]string{
		"M-system": "system", "M-allegiance": "allegiance", "M-government": "government", "M-security": "security",
		"M-controlling": "controlling_faction", "M-ppstate": "powerplay.state", "M-controlpower": "powerplay.controlling_power",
		"M-presentpower": "powerplay.powers[]", "M-progresspower": "powerplay.conflict_progress[].power",
		"M-pledgedpower": "powerplay.pledged_power",
		"M-factionname":  "factions[].name", "M-factionstate": "factions[].state", "M-factiongov": "factions[].government",
		"M-factionallegiance": "factions[].allegiance", "M-happiness": "factions[].happiness",
		"M-active": "factions[].active_states[]", "M-pending": "factions[].pending_states[]", "M-recovering": "factions[].recovering_states[]",
		"M-wartype": "conflicts[].type", "M-status": "conflicts[].status",
		"M-side1": "conflicts[].faction_1.name", "M-stakedisplay1": "conflicts[].faction_1.stake",
		"M-side2": "conflicts[].faction_2.name", "M-stake2": "conflicts[].faction_2.stake",
	})
	for _, hidden := range []string{"M-stake1", "M-stakedisplay2"} {
		if strings.Contains(text, hidden) {
			t.Errorf("the answer holds %s, which no field shows", hidden)
		}
	}
	for _, figure := range []string{"9101.5", "9102", "9103", "9104.5", "0.9105", "91.06", "9107", "9108"} {
		if !strings.Contains(text, figure) {
			t.Errorf("the answer does not hold %s: the test no longer reaches every figure", figure)
		}
	}
}

// currentSystemPoliticsDescriptionRules checks what current_system_politics'
// description must say. TestSystemPoliticsTexts holds each statement in full.
func currentSystemPoliticsDescriptionRules(t *testing.T) {
	descriptionRules(t, &fakeTracker{politics: politicsView()}, currentSystemPolitics,
		"Reports the politics of the star system the player is in, in Elite Dangerous",
		"powerplay state", "each faction", "reputation", // what it answers
		"journal files on this pc", "changes nothing", "calls no outside service", // what it reads
		"last line that placed the player in the system", "not listed in not_known", "game's own",
		"community tools read them so", "influence is a fraction of 1", "find_systems searches other systems",
		"as_of is the time of the newest journal line",
	)
}
