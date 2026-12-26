package searchtools_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/searchtools"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// The tests of system_factions, the tool that lists every minor faction of
// one system. Every faction name here is made up.

// systemFactions is the tool's name, as a client calls it.
const systemFactions = "system_factions"

// solFactions is what search.Service gives for Sol: four made-up factions,
// by influence, the second controlling the system, with every list of states
// a faction can have, and a record time in a zone other than UTC.
func solFactions() search.SystemFactions {
	zone := time.FixedZone("UTC+2", 2*3600)
	return search.SystemFactions{
		System:             solSystem,
		ControllingFaction: "Example Union",
		UpdatedAt:          fixedNow.Add(-49*time.Hour - 30*time.Minute).In(zone),
		Factions: []search.FactionPresence{
			{
				Name: "Example Workers", State: "Expansion", Influence: 0.4123, ActiveStates: []string{"Expansion", "Boom", "Investment"},
				Government: "Democracy", Allegiance: search.AllegianceFederation,
			},
			{
				Name: "Example Union", State: "None", Influence: 0.29681, PendingStates: []string{"Expansion"},
				RecoveringStates: []string{"War", "Election"}, Government: "Corporate", Allegiance: search.AllegianceFederation,
			},
			// A faction the source gives no government or allegiance for, and
			// one whose allegiance the domain does not know.
			{Name: "Example Party", State: "None", Influence: 0.2},
			{Name: "Example League", State: "Civil War", Influence: 0.09, Government: "Patronage"},
		},
	}
}

// solFactionsAnswer is the answer system_factions gives for solFactions at
// fixedNow, data_source left out.
func solFactionsAnswer() map[string]any {
	return map[string]any{
		"system":              "Sol",
		"controlling_faction": "Example Union",
		"factions": []any{
			map[string]any{
				"name": "Example Workers", "influence_percent": 41.2, "state": "Expansion",
				"active_states": []any{"Expansion", "Boom", "Investment"},
				"government":    "Democracy", "allegiance": "federation",
			},
			map[string]any{
				"name": "Example Union", "influence_percent": 29.7, "state": "None",
				"pending_states": []any{"Expansion"}, "recovering_states": []any{"War", "Election"},
				"government": "Corporate", "allegiance": "federation", "controls_system": true,
			},
			map[string]any{"name": "Example Party", "influence_percent": 20.0, "state": "None"},
			map[string]any{"name": "Example League", "influence_percent": 9.0, "state": "Civil War", "government": "Patronage"},
		},
		"updated_at": "3311-03-12T10:30:00Z",
		"age_hours":  49.0,
	}
}

func TestSystemFactionsBuildsQuery(t *testing.T) {
	for _, c := range []struct {
		name string
		args map[string]any
		want string
	}{
		{"named", map[string]any{"system": "Sol"}, "Sol"},
		// The tool passes the caller's text on; the service resolves it.
		{"as_written", map[string]any{"system": " sol "}, " sol "},
	} {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeSearcher{factions: solFactions()}
			cs, _ := connect(t, fake, fixedNow)
			mcptest.Answer(t, callTool(t, cs, systemFactions, c.args))
			if got := fake.lastFactionsSystem(t); got != c.want {
				t.Errorf("the factions of %q were asked for, want %q", got, c.want)
			}
		})
	}
}

func TestSystemFactionsBuildsOutput(t *testing.T) {
	answer := func(t *testing.T, f search.SystemFactions) (string, map[string]any) {
		t.Helper()
		cs, logs := connect(t, &fakeSearcher{factions: f}, fixedNow)
		text, got := mcptest.Answer(t, callTool(t, cs, systemFactions, map[string]any{"system": "sol"}))
		if ds, _ := got["data_source"].(string); !strings.Contains(ds, "Spansh") || !strings.Contains(ds, "hours or days old") {
			t.Errorf("data_source = %q, want it to name Spansh and say the data can be old", ds)
		}
		if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["outcome"] != "ok" {
			t.Errorf("log lines = %v, want one with outcome ok", recs)
		}
		delete(got, "data_source")
		return text, got
	}

	t.Run("every_faction", func(t *testing.T) {
		text, got := answer(t, solFactions())
		if want := solFactionsAnswer(); !reflect.DeepEqual(got, want) {
			gb, _ := json.MarshalIndent(got, "", "  ")
			wb, _ := json.MarshalIndent(want, "", "  ")
			t.Errorf("output:\n%s\nwant:\n%s", gb, wb)
		}
		if strings.Contains(text, "10477373803") {
			t.Errorf("the answer carries an id: %s", text)
		}
		// Every faction is shown with every state, however many: the tool
		// cuts nothing.
		f := solFactions()
		for i := range 3 * search.MaxFactions {
			f.Factions = append(f.Factions, search.FactionPresence{
				Name: "Example More", State: "None",
				ActiveStates: []string{"A", "B", "C", "D"}, PendingStates: []string{"A", "B", "C"}, RecoveringStates: []string{"A", "B", "C"},
				Influence: float64(i) / 1000,
			})
		}
		_, got = answer(t, f)
		rows, _ := got["factions"].([]any)
		if len(rows) != len(f.Factions) {
			t.Fatalf("%d factions shown, want every one of the %d", len(rows), len(f.Factions))
		}
		last, _ := rows[len(rows)-1].(map[string]any)
		for _, list := range []string{"active_states", "pending_states", "recovering_states"} {
			if states, _ := last[list].([]any); len(states) < 3 {
				t.Errorf("%s = %v, want every state", list, last[list])
			}
		}
	})

	t.Run("controls_marked_once", func(t *testing.T) {
		_, got := answer(t, solFactions())
		var controls []any
		for _, r := range got["factions"].([]any) {
			if r.(map[string]any)["controls_system"] == true {
				controls = append(controls, r.(map[string]any)["name"])
			}
		}
		if !reflect.DeepEqual(controls, []any{got["controlling_faction"]}) {
			t.Errorf("the factions marked controls_system are %v, want the controlling faction %v alone", controls, got["controlling_faction"])
		}
		// With no controlling faction, none is marked, and the property is
		// absent.
		f := solFactions()
		f.ControllingFaction = ""
		_, got = answer(t, f)
		if _, ok := got["controlling_faction"]; ok {
			t.Errorf("controlling_faction = %v, want it absent", got["controlling_faction"])
		}
		for _, r := range got["factions"].([]any) {
			if _, ok := r.(map[string]any)["controls_system"]; ok {
				t.Errorf("a faction is marked controls_system with no controlling faction: %v", r)
			}
		}
	})

	t.Run("no_faction_hint", func(t *testing.T) {
		text, got := answer(t, search.SystemFactions{System: search.System{Name: "Test"}, UpdatedAt: fixedNow})
		if rows, ok := got["factions"].([]any); !ok || len(rows) != 0 {
			t.Errorf("factions = %v, want an empty list, never null: %s", got["factions"], text)
		}
		if want := "Spansh lists no minor faction for Test, as for a system nobody lives in."; got["hint"] != want {
			t.Errorf("hint = %v, want %q", got["hint"], want)
		}
		_, got = answer(t, solFactions())
		if _, ok := got["hint"]; ok {
			t.Errorf("a system with factions has a hint: %v", got["hint"])
		}
	})

	t.Run("record_time", func(t *testing.T) {
		// updated_at is the record's one time, in UTC, and age_hours is
		// counted from it; nothing else in the answer is a time.
		_, got := answer(t, solFactions())
		if got["updated_at"] != "3311-03-12T10:30:00Z" || got["age_hours"] != 49.0 {
			t.Errorf("updated_at, age_hours = %v, %v; want the record's time in UTC and 49 whole hours", got["updated_at"], got["age_hours"])
		}
		var walk func(path string, v any)
		walk = func(path string, v any) {
			switch v := v.(type) {
			case map[string]any:
				for k, x := range v {
					p := path + "." + k
					if (strings.HasSuffix(k, "_at") || strings.Contains(k, "age") || strings.Contains(k, "time")) && p != ".updated_at" && p != ".age_hours" {
						t.Errorf("the answer gives the time %s = %v, beside the record's", p, x)
					}
					walk(p, x)
				}
			case []any:
				for _, x := range v {
					walk(path+"[]", x)
				}
			}
		}
		walk("", got)
	})
}

func TestSystemFactionsErrorWording(t *testing.T) {
	sol := map[string]any{"system": "Sol"}
	cases := []struct {
		name      string
		args      map[string]any
		err       error
		want      string
		wantLevel string
	}{
		{
			// A blank system means the player's system, which this server,
			// given no way to read it, cannot supply.
			name: "blank_system",
			args: map[string]any{"system": "  "},
			want: `No system was named, and the server cannot supply the system the player is in: ` +
				`this server was started with no way to read the player's position. ` +
				`Ask the user which system to start from, and call again with it as system.`,
			wantLevel: "INFO",
		},
		{
			name:      "blank_from_the_domain",
			args:      sol,
			err:       &search.InvalidQueryError{Field: "System", Problem: search.ProblemMissing, Value: ""},
			want:      `The argument system has the value "", which is empty, and a value is required. Give it a value and call again.`,
			wantLevel: "INFO",
		},
		{
			name:      "unknown_system",
			args:      map[string]any{"system": "Sool"},
			err:       &search.UnknownSystemError{Field: "System", Name: "Sool", Candidates: []string{"Sol", "Solati"}},
			want:      `No system is named exactly "Sool". Spansh offered these names instead: "Sol", "Solati". If one of them is the system the user meant, call again with it as system; otherwise check the spelling with the user.`,
			wantLevel: "INFO",
		},
		{
			name:      "unknown_system_no_names",
			args:      map[string]any{"system": "Qwxzzy"},
			err:       &search.UnknownSystemError{Field: "System", Name: "Qwxzzy"},
			want:      `No system is named exactly "Qwxzzy", and Spansh offered no similar names. Check the spelling of system with the user and call again.`,
			wantLevel: "INFO",
		},
		{
			name:      "source_unavailable",
			args:      sol,
			err:       &search.SourceUnavailableError{Source: "spansh", RetryLater: true, Err: errors.New("HTTP status 503")},
			want:      "Spansh could not be reached, or is limiting requests, so the search did not run. Try again shortly.",
			wantLevel: "INFO",
		},
		{
			name: "source_contract",
			args: sol,
			err:  &search.SourceContractError{Source: "spansh", Detail: `0 rows for the system "Sol" itself, want exactly one`},
			want: "Spansh returned something that does not match the search, so nothing is shown. " +
				"Its search format may have changed. The details are in the server's log; tell the user, so they can check it.",
			wantLevel: "WARN",
		},
		{
			name:      "unexpected",
			args:      sol,
			err:       errors.New("search: something no one planned for"),
			want:      toolkit.GenericFailure,
			wantLevel: "ERROR",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cs, logs := connect(t, &fakeSearcher{err: c.err}, fixedNow)
			res := callTool(t, cs, systemFactions, c.args)
			if !res.IsError {
				t.Fatalf("result is not an error: %s", mcptest.OnlyText(t, res))
			}
			if got := mcptest.OnlyText(t, res); got != c.want {
				t.Errorf("text = %q\nwant   %q", got, c.want)
			}
			if res.StructuredContent != nil {
				t.Errorf("an error result has structured content: %v", res.StructuredContent)
			}
			if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["outcome"] != "error" || recs[0]["level"] != c.wantLevel {
				t.Errorf("log lines = %v, want one with outcome error at level %s", recs, c.wantLevel)
			}
		})
	}
}

// testSystemFactionsSchemaComesFromDomain is TestSchemaComesFromDomain for
// system_factions: one optional argument, a free string, and no paging.
func testSystemFactionsSchemaComesFromDomain(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{factions: solFactions()}, fixedNow)
	tool := listedToolNamed(t, cs, systemFactions)
	in := viewOf(t, tool.InputSchema)
	if len(in.Required) != 0 {
		t.Errorf("required = %v, want none: system may be left out", in.Required)
	}
	if len(in.Properties) != 1 {
		t.Errorf("input has %d properties, want only system: %v", len(in.Properties), in.Properties)
	}
	if p := in.Properties["system"]; p.Type != "string" || p.Enum != nil || p.Default != nil {
		t.Errorf("system = %+v, want a free string with no default", p)
	}
	out := viewOf(t, tool.OutputSchema)
	for _, unwanted := range []string{"limit", "page", "next_page", "total"} {
		if _, ok := out.Properties[unwanted]; ok {
			t.Errorf("the answer has %s; nothing is cut, so nothing pages", unwanted)
		}
	}
	entry := out.Properties["factions"].Items
	if entry == nil {
		t.Fatal("factions is not a list")
	}
	want := []string{"name", "influence_percent", "state", "active_states", "pending_states", "recovering_states", "government", "allegiance", "controls_system"}
	if len(entry.Properties) != len(want) {
		t.Errorf("a faction has %d properties, want %d: %v", len(entry.Properties), len(want), entry.Properties)
	}
	for _, name := range want {
		if _, ok := entry.Properties[name]; !ok {
			t.Errorf("a faction has no property %s", name)
		}
	}
}

// testSystemFactionsDescriptionRules is TestDescriptionRules for
// system_factions.
func testSystemFactionsDescriptionRules(t *testing.T) {
	fake := &fakeSearcher{factions: solFactions()}
	player := atHome()
	cs, _ := connectWithPlayer(t, fake, fixedNow, player.system)
	d := listedToolNamed(t, cs, systemFactions).Description

	if len(d) > 3999 {
		t.Errorf("description is %d bytes, want at most 3999", len(d))
	}
	for i, r := range d {
		if r > 127 {
			t.Errorf("description holds a character that is not ASCII at %d: %q", i, r)
		}
	}
	if !strings.HasPrefix(d, "Lists every minor faction of one Elite Dangerous star system") {
		t.Errorf("description does not start with what the tool lists: %q", d)
	}
	body, examples, ok := strings.Cut(d, "\nExample: ")
	if !ok {
		t.Fatalf("description does not end with example calls: %q", d)
	}
	if n := strings.Count(body, ". ") + 1; n < 4 || !strings.HasSuffix(body, ".") {
		t.Errorf("description body has %d sentences, want at least 4 ending in a full stop: %q", n, body)
	}
	for _, want := range []string{
		"no faction is left out", "pending and recovering states", // what it lists, whole
		"reported by players", "updated_at", "age_hours", "whole record", // the data's age
		"system may be left out", "sent to spansh", // where it starts
		"find_systems", "current_system_politics", // where else to look
	} {
		if !strings.Contains(strings.ToLower(body), want) {
			t.Errorf("description does not say %q", want)
		}
	}

	// Two examples, each a call the tool accepts: the first names Sol, the
	// second names no system and lists the player's system's factions.
	lines := strings.Split(examples, "\nExample: ")
	if len(lines) != 2 {
		t.Fatalf("description has %d examples, want 2: %q", len(lines), examples)
	}
	var args map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &args); err != nil {
		t.Fatalf("the first example is not a JSON object: %v: %q", err, lines[0])
	}
	mcptest.Answer(t, callTool(t, cs, systemFactions, args))
	if got := fake.lastFactionsSystem(t); got != "Sol" {
		t.Errorf("the first example asks for the factions of %q, want Sol", got)
	}
	args = nil
	if err := json.Unmarshal([]byte(lines[1]), &args); err != nil {
		t.Fatalf("the second example is not a JSON object: %v: %q", err, lines[1])
	}
	if len(args) != 0 {
		t.Errorf("the second example names arguments: %q", lines[1])
	}
	_, got := mcptest.Answer(t, callTool(t, cs, systemFactions, args))
	if got["system_is_player_location"] != true || player.callCount() != 1 {
		t.Errorf("the second example does not list the player's system's factions: %v", got)
	}
}

// testSystemFactionsLargestAnswerFitsBudget is TestLargestAnswerFitsBudget
// for system_factions, which cuts nothing: three times the most factions
// seen in a system, each with 8 states in each of its three lists, every name
// and every text 60 characters, the longest allegiance, each marked as
// controlling, and the answer from the player's system.
func testSystemFactionsLargestAnswerFitsBudget(t *testing.T) {
	long := strings.Repeat("W", 60)
	states := make([]string, 8)
	for i := range states {
		states[i] = long
	}
	longest := slices.MaxFunc(search.AllAllegiances(), func(a, b search.Allegiance) int { return len(a) - len(b) })
	f := search.SystemFactions{System: search.System{Name: long}, ControllingFaction: long, UpdatedAt: fixedNow.Add(-99999 * time.Hour)}
	for range 24 {
		f.Factions = append(f.Factions, search.FactionPresence{
			Name: long, State: long, Influence: 0.123456,
			ActiveStates: states, PendingStates: states, RecoveringStates: states,
			Government: long, Allegiance: longest,
		})
	}
	player := &fakePlayer{cur: searchtools.CurrentSystem{Name: long, SeenAt: fixedNow}}
	cs, _ := connectWithPlayer(t, &fakeSearcher{factions: f}, fixedNow, player.system)
	text, got := mcptest.Answer(t, callTool(t, cs, systemFactions, map[string]any{}))
	if rows, _ := got["factions"].([]any); len(rows) != 24 {
		t.Fatalf("answer has %d factions, want 24", len(rows))
	}
	t.Logf("largest answer: %d characters of a budget of %d", len(text), toolkit.ResultBudgetChars)
	if len(text) > toolkit.ResultBudgetChars {
		t.Errorf("largest answer is %d characters, over the budget of %d", len(text), toolkit.ResultBudgetChars)
	}
}

// The words of contract 6 of system_factions, as a model reads them.
const (
	systemFactionsDescriptionWords = "Lists every minor faction of one Elite Dangerous star system, the faction of most influence first: " +
		"each faction's name, its influence, its main state, its active, pending and recovering states, its government and allegiance, " +
		"and whether it controls the system. " +
		"No faction is left out and no list is cut short, as find_systems cuts a row's factions to keep a page small. " +
		"A system nobody lives in has no factions, and the answer then lists none. " +
		"The data comes from Spansh and is reported by players, so it can be hours or days old. " +
		"updated_at and age_hours are those of Spansh's whole record of the system: " +
		"Spansh gives one time for the record and none for its factions, so the answer cannot say how old the faction data itself is, " +
		"and an answer should say so. " +
		"An age is absent when its time lies over five minutes in the future: it is then unknown, and an answer should say so. " +
		"system may be left out: the factions are then those of the system the player is in, read from the game's journal files on this PC, " +
		"and the answer says so in system_is_player_location, " +
		"with player_location_seen_at and player_location_age_seconds saying how old that position is. " +
		playerSystemSentSentence + " " +
		"To find the systems a faction is in, is absent from or controls, use find_systems; " +
		"the player's own reputation with the factions of the system they are in is current_system_politics's.\n" +
		`Example: {"system": "Sol"}` + "\n" +
		`Example: {}`
	systemArgWords = "The star system whose factions to list, by its exact name, for example Sol. " +
		"Left out, it is the system the player is in, where the game's journal last placed them, and that system's name is sent to Spansh."
)

// TestFactionTextsOfTheTools checks the texts of contract 6 that speak of
// minor factions, tool by tool, and that every time a tool shows beside
// faction data is the record's updated_at, worded as the time of the whole
// record.
func TestFactionTextsOfTheTools(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)

	t.Run("system_factions", func(t *testing.T) {
		tool := listedToolNamed(t, cs, systemFactions)
		if tool.Description != systemFactionsDescriptionWords {
			t.Errorf("the description is\n%q\nwant\n%q", tool.Description, systemFactionsDescriptionWords)
		}
		if d, _ := propertyDescription(t, tool, "system"); d != systemArgWords {
			t.Errorf("the text of system is %q, want %q", d, systemArgWords)
		}
		texts := schemaTexts(t, tool.OutputSchema)
		for prop, want := range map[string]string{
			"factions.government":        "Spansh's name for the faction's government. Absent when Spansh gives none.",
			"factions.allegiance":        "The faction's allegiance, as the allegiance argument of find_systems names it. Absent when Spansh gives none, or one this server does not know.",
			"factions.controls_system":   "True when this faction is the system's controlling faction. Absent when it is not.",
			"factions.pending_states":    "Spansh's names for the faction's pending states. Absent when the faction has none.",
			"factions.recovering_states": "Spansh's names for the faction's recovering states. Absent when the faction has none.",
		} {
			if texts[prop] != want {
				t.Errorf("the text of %s is %q, want %q", prop, texts[prop], want)
			}
		}
		// No text says what a pending or a recovering state does in the game.
		for prop, text := range texts {
			lower := strings.ToLower(text)
			for _, unwanted := range []string{"will ", "about to", "is ending", "recovering from", "coming"} {
				if strings.Contains(lower, unwanted) {
					t.Errorf("the text of %s says %q: %q", prop, unwanted, text)
				}
			}
		}
	})

	t.Run("find_systems", func(t *testing.T) { testFindSystemsFactionTexts(t, cs) })
	t.Run("find_stations", func(t *testing.T) { testFindStationsFactionTexts(t, cs) })
	t.Run("no_removed_service", func(t *testing.T) { testNoRemovedServiceInFactionTexts(t, cs) })

	t.Run("record_time", func(t *testing.T) {
		for _, c := range []struct {
			tool, updatedAt string
			factions        bool // the tool shows faction entries
		}{
			{systemFactions, "updated_at", true},
			{findSystems, "systems.updated_at", true},
			{findStations, "stations.updated_at", false},
		} {
			texts := schemaTexts(t, listedToolNamed(t, cs, c.tool).OutputSchema)
			text := texts[c.updatedAt]
			for _, want := range []string{"Spansh's record", "last reported", "one time for the whole record"} {
				if !strings.Contains(text, want) {
					t.Errorf("%s: the text of %s does not say %q: %q", c.tool, c.updatedAt, want, text)
				}
			}
			if says := strings.Contains(text, "Spansh gives none for the factions alone"); says != c.factions {
				t.Errorf("%s: the text of %s says Spansh gives no time for the factions alone: %t, want %t: %q", c.tool, c.updatedAt, says, c.factions, text)
			}
			// No other property of the answer is a time, beside the record's
			// and that of the player's position. A row of find_stations gives
			// the record's time a second time for a fleet carrier, beside its
			// docking access, as every station tool's row does.
			for prop := range texts {
				if c.tool == findStations && prop == "stations.carrier_record_updated_at" {
					continue
				}
				name := prop[strings.LastIndex(prop, ".")+1:]
				if strings.HasSuffix(name, "_at") && prop != c.updatedAt && name != "player_location_seen_at" {
					t.Errorf("%s: the answer has another time, %s", c.tool, prop)
				}
			}
		}
	})
}

// schemaTexts returns the description of every property of schema, those of
// a list's items and of an object's properties among them, keyed by its path,
// as propertyTexts keys them. A property with no description is left out.
func schemaTexts(t *testing.T, schema any) map[string]string {
	t.Helper()
	var s map[string]any
	asJSONInto(t, schema, &s)
	out := map[string]string{}
	var walk func(prefix string, s map[string]any)
	walk = func(prefix string, s map[string]any) {
		props, _ := s["properties"].(map[string]any)
		for name, p := range props {
			ps, _ := p.(map[string]any)
			path := prefix + name
			if d, _ := ps["description"].(string); d != "" {
				out[path] = d
			}
			walk(path+".", ps)
			if items, ok := ps["items"].(map[string]any); ok {
				walk(path+".", items)
			}
		}
	}
	walk("", s)
	return out
}
