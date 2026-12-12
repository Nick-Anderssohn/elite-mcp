package statetools_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// currentSystemSignals is the tool's name, as a client calls it.
const currentSystemSignals = "current_system_signals"

// The made-up times of a signals view: the list counts from signalsSince,
// its first line was written at signalsFirst and its newest at signalsNewest.
var (
	signalsSince  = fixedNow.Add(-2 * time.Hour)
	signalsFirst  = fixedNow.Add(-1 * time.Hour)
	signalsNewest = fixedNow.Add(-20 * time.Minute)
)

// The made-up expiries of the three signal sources of signalsView.
var (
	sourceSoonest = fixedNow.Add(30 * time.Minute)
	sourceLater   = fixedNow.Add(45 * time.Minute)
	sourceGone    = fixedNow.Add(-10 * time.Minute)
)

// signalRow is a row that is not a signal source, as commander gives it.
func signalRow(kind, name string, count int) commander.SignalRow {
	r := commander.SignalRow{Type: kind, Count: count, FirstListed: signalsFirst, LastListed: signalsNewest}
	if name != "" {
		r.Name = commander.Some(name)
	}
	return r
}

// signalSource is a row of a signal source that expires at expires, as
// commander gives it, judged at fixedNow.
func signalSource(ussType string, threat int, expires time.Time) commander.SignalRow {
	return commander.SignalRow{
		Type: "USS", Name: commander.Some("Unidentified signal source"), Count: 1,
		FirstListed: signalsFirst, LastListed: signalsFirst,
		USSType: commander.Some(ussType), ThreatLevel: commander.Some(threat),
		Expires: commander.Some(expires), Expired: fixedNow.After(expires),
	}
}

// signalsView is a view of a made-up system's signals, in commander's
// order: a station, two extraction sites of one name, three conflict zones of
// one name, two fleet carriers and a squadron carrier with no name, and three
// signal sources: one of a faction, one of a Power and one expired.
func signalsView() commander.SignalsView {
	faction := signalSource("High grade emissions", 2, sourceSoonest)
	faction.SpawningState = commander.Some("A made-up sentence about the state.")
	faction.SpawningFaction = commander.Some("Made Up Party")
	power := signalSource("Degraded emissions", 3, sourceLater)
	power.SpawningPower, power.OpposingPower = commander.Some(examplePower), commander.Some(otherPower)
	gone := signalSource("Encoded emissions", 0, sourceGone)
	gone.SpawningState, gone.SpawningFaction = commander.Some("None"), commander.Some("None")
	return commander.SignalsView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 60, FilesWalked: 1}},
		Signals: commander.Signals{
			Known: commander.KnownYes, System: "Example System", Since: signalsSince, NewestLine: commander.Some(signalsNewest),
			Rows: []commander.SignalRow{
				signalRow("StationCoriolis", "Example Port", 1),
				signalRow("ResourceExtraction", "Resource Extraction Site [Low]", 2),
				signalRow("Combat", "Conflict Zone [Low Intensity]", 3),
				signalRow("FleetCarrier", "", 2),
				signalRow("SquadronCarrier", "", 1),
				faction, power, gone,
			},
		},
	}
}

// signalsOfView returns the view's rows of the types named, in order.
func signalsOfView(v commander.SignalsView, kinds ...string) []commander.SignalRow {
	var out []commander.SignalRow
	for _, r := range v.Signals.Rows {
		if slices.Contains(kinds, r.Type) {
			out = append(out, r)
		}
	}
	return out
}

func TestSystemSignalsOutput(t *testing.T) {
	t.Run("listed", func(t *testing.T) {
		cs, logs := connect(t, &fakeTracker{signals: signalsView()})
		_, got := mcptest.Answer(t, callTool(t, cs, currentSystemSignals, map[string]any{}))
		want := decode(t, `{
			"system": "Example System", "listed_since": "`+timestamp(signalsSince)+`", "signals_as_of": "`+timestamp(signalsNewest)+`",
			"signals_total": 8, "total": 8, "page": 0,
			"signals": [
				{"type": "StationCoriolis", "name": "Example Port", "count": 1, "first_listed": "`+timestamp(signalsFirst)+`", "last_listed": "`+timestamp(signalsNewest)+`"},
				{"type": "ResourceExtraction", "name": "Resource Extraction Site [Low]", "count": 2, "first_listed": "`+timestamp(signalsFirst)+`", "last_listed": "`+timestamp(signalsNewest)+`"},
				{"type": "Combat", "name": "Conflict Zone [Low Intensity]", "count": 3, "first_listed": "`+timestamp(signalsFirst)+`", "last_listed": "`+timestamp(signalsNewest)+`"},
				{"type": "FleetCarrier", "count": 2, "first_listed": "`+timestamp(signalsFirst)+`", "last_listed": "`+timestamp(signalsNewest)+`"},
				{"type": "SquadronCarrier", "count": 1, "first_listed": "`+timestamp(signalsFirst)+`", "last_listed": "`+timestamp(signalsNewest)+`"},
				{"type": "USS", "name": "Unidentified signal source", "count": 1, "first_listed": "`+timestamp(signalsFirst)+`", "last_listed": "`+timestamp(signalsFirst)+`",
				 "uss_type": "High grade emissions", "threat_level": 2, "expires_at": "`+timestamp(sourceSoonest)+`", "expired": false,
				 "spawning_state": "A made-up sentence about the state.", "spawning_faction": "Made Up Party"},
				{"type": "USS", "name": "Unidentified signal source", "count": 1, "first_listed": "`+timestamp(signalsFirst)+`", "last_listed": "`+timestamp(signalsFirst)+`",
				 "uss_type": "Degraded emissions", "threat_level": 3, "expires_at": "`+timestamp(sourceLater)+`", "expired": false,
				 "spawning_power": "`+examplePower+`", "opposing_power": "`+otherPower+`"},
				{"type": "USS", "name": "Unidentified signal source", "count": 1, "first_listed": "`+timestamp(signalsFirst)+`", "last_listed": "`+timestamp(signalsFirst)+`",
				 "uss_type": "Encoded emissions", "threat_level": 0, "expires_at": "`+timestamp(sourceGone)+`", "expired": true,
				 "spawning_state": "None", "spawning_faction": "None"}
			]
		}`)
		if own := ownProperties(got); !reflect.DeepEqual(own, want) {
			t.Errorf("answer = %v\nwant     %v", own, want)
		}
		if len(notKnownParts(t, got)) != 0 || len(warningsOf(t, got)) != 0 {
			t.Errorf("not_known %v, warnings %v; want neither", got["not_known"], got["warnings"])
		}
		// The call's log line holds counts, and no value of the answer.
		recs := logs.ToolCalls(t)
		if len(recs) != 1 {
			t.Fatalf("got %d tool call log lines, want 1", len(recs))
		}
		line := fmt.Sprint(recs[0])
		for _, value := range []string{"Example System", "Example Port", "Made Up Party", examplePower, "Conflict Zone"} {
			if strings.Contains(line, value) {
				t.Errorf("the log line holds %q, a value of the answer: %s", value, line)
			}
		}
	})

	t.Run("carriers_have_no_name", func(t *testing.T) {
		// Even were commander to give a carrier's row a name, which its rule
		// never does, the tool shows what commander gives: this test holds
		// the rows commander gives, with no name.
		_, got := answerTo(t, &fakeTracker{signals: signalsView()}, currentSystemSignals, map[string]any{"types": []string{"FleetCarrier", "SquadronCarrier"}})
		rows := rowsOf(t, got, "signals")
		if !reflect.DeepEqual(fieldsOf(rows, "type"), []any{"FleetCarrier", "SquadronCarrier"}) {
			t.Fatalf("types = %v, want one row of each carrier type", fieldsOf(rows, "type"))
		}
		for _, r := range rows {
			if _, ok := r["name"]; ok {
				t.Errorf("a carrier's row has a name: %v", r)
			}
		}
		if !reflect.DeepEqual(fieldsOf(rows, "count"), []any{2.0, 1.0}) {
			t.Errorf("counts = %v, want 2 and 1", fieldsOf(rows, "count"))
		}
	})

	t.Run("a_signal_source", func(t *testing.T) {
		v := signalsView()
		v.Signals.Rows = signalsOfView(v, "USS")[1:2]
		_, got := answerTo(t, &fakeTracker{signals: v}, currentSystemSignals, map[string]any{})
		r := rowsOf(t, got, "signals")[0]
		for k, want := range map[string]any{
			"type": "USS", "count": 1.0, "uss_type": "Degraded emissions", "threat_level": 3.0,
			"expires_at": timestamp(sourceLater), "expired": false, "spawning_power": examplePower, "opposing_power": otherPower,
		} {
			if r[k] != want {
				t.Errorf("%s = %v, want %v", k, r[k], want)
			}
		}
		for _, absent := range []string{"spawning_state", "spawning_faction"} {
			if _, ok := r[absent]; ok {
				t.Errorf("a source of a Power has %s: %v", absent, r)
			}
		}
		// A source whose line gave no time left has no expiry, and so no
		// expired.
		v.Signals.Rows[0].Expires, v.Signals.Rows[0].Expired = commander.Opt[time.Time]{}, false
		_, got = answerTo(t, &fakeTracker{signals: v}, currentSystemSignals, map[string]any{})
		r = rowsOf(t, got, "signals")[0]
		for _, absent := range []string{"expires_at", "expired"} {
			if _, ok := r[absent]; ok {
				t.Errorf("a source with no time left has %s: %v", absent, r)
			}
		}
	})

	t.Run("expired", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{signals: signalsView()}, currentSystemSignals, map[string]any{"types": []string{"USS"}})
		rows := rowsOf(t, got, "signals")
		if !reflect.DeepEqual(fieldsOf(rows, "expired"), []any{false, false, true}) {
			t.Errorf("expired = %v, want the two not expired, then the one expired, which stays in the list", fieldsOf(rows, "expired"))
		}
		if rows[2]["expires_at"] != timestamp(sourceGone) {
			t.Errorf("the expired row's expires_at = %v, want %s", rows[2]["expires_at"], timestamp(sourceGone))
		}
	})

	t.Run("filtered_by_type", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{signals: signalsView()}, currentSystemSignals, map[string]any{"types": []string{"USS", "Combat"}})
		rows := rowsOf(t, got, "signals")
		if !reflect.DeepEqual(fieldsOf(rows, "type"), []any{"Combat", "USS", "USS", "USS"}) {
			t.Errorf("types = %v, want the Combat row and the three sources, in commander's order", fieldsOf(rows, "type"))
		}
		if got["total"] != 4.0 || got["signals_total"] != 8.0 {
			t.Errorf("total %v, signals_total %v; want 4 and 8", got["total"], got["signals_total"])
		}
		// An empty list keeps every row, as no filter does.
		_, got = answerTo(t, &fakeTracker{signals: signalsView()}, currentSystemSignals, map[string]any{"types": []string{}})
		if got["total"] != 8.0 {
			t.Errorf("types [] keeps %v rows, want all 8", got["total"])
		}
		// A type the list holds no row of keeps none.
		_, got = answerTo(t, &fakeTracker{signals: signalsView()}, currentSystemSignals, map[string]any{"types": []string{"Megaship"}})
		if rows := rowsOf(t, got, "signals"); len(rows) != 0 || got["total"] != 0.0 || got["signals_total"] != 8.0 {
			t.Errorf("signals %v, total %v, signals_total %v; want none kept of 8", rows, got["total"], got["signals_total"])
		}
	})

	t.Run("paged", func(t *testing.T) {
		v := signalsView()
		_, got := answerTo(t, &fakeTracker{signals: v}, currentSystemSignals, map[string]any{"limit": 3})
		if rows := rowsOf(t, got, "signals"); !reflect.DeepEqual(fieldsOf(rows, "type"), []any{"StationCoriolis", "ResourceExtraction", "Combat"}) {
			t.Errorf("page 0 = %v, want the first three rows", fieldsOf(rows, "type"))
		}
		if got["page"] != 0.0 || got["next_page"] != 1.0 || got["total"] != 8.0 {
			t.Errorf("page %v, next_page %v, total %v; want 0, 1 and 8", got["page"], got["next_page"], got["total"])
		}
		_, got = answerTo(t, &fakeTracker{signals: v}, currentSystemSignals, map[string]any{"limit": 3, "page": 2})
		if rows := rowsOf(t, got, "signals"); len(rows) != 2 || rows[1]["expired"] != true {
			t.Errorf("page 2 = %v, want the last two rows", rows)
		}
		if _, ok := got["next_page"]; ok || got["page"] != 2.0 {
			t.Errorf("page %v, next_page %v; want 2 and none", got["page"], got["next_page"])
		}
		_, got = answerTo(t, &fakeTracker{signals: v}, currentSystemSignals, map[string]any{"limit": 3, "page": 9})
		if rows := rowsOf(t, got, "signals"); len(rows) != 0 || got["total"] != 8.0 {
			t.Errorf("a page past the last = %v, total %v; want none, and the total", rows, got["total"])
		}
	})

	t.Run("nothing_listed", func(t *testing.T) {
		v := signalsView()
		v.Signals.Rows, v.Signals.NewestLine = nil, commander.Opt[time.Time]{}
		_, got := answerTo(t, &fakeTracker{signals: v}, currentSystemSignals, map[string]any{})
		want := map[string]any{
			"system": "Example System", "listed_since": timestamp(signalsSince),
			"signals": []any{}, "signals_total": 0.0, "total": 0.0, "page": 0.0,
		}
		if own := ownProperties(got); !reflect.DeepEqual(own, want) {
			t.Errorf("answer = %v\nwant     %v", own, want)
		}
		if parts := notKnownParts(t, got); len(parts) != 0 {
			t.Errorf("not_known = %v, want nothing: an empty list is known", parts)
		}
	})

	t.Run("not_known", func(t *testing.T) {
		for _, k := range []commander.Known{commander.NotInJournals, commander.BeyondLookBack, commander.NotWrittenYet} {
			v := commander.SignalsView{Meta: commander.Meta{TakenAt: fixedNow, Game: commander.GameIsStarting}, Signals: commander.Signals{Known: k}}
			_, got := answerTo(t, &fakeTracker{signals: v}, currentSystemSignals, map[string]any{"limit": 5})
			if own := ownProperties(got); !reflect.DeepEqual(own, map[string]any{"signals": []any{}, "page": 0.0}) {
				t.Errorf("%v: answer = %v, want an empty signals and the page alone", k, own)
			}
			if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"system", "signals"}) {
				t.Errorf("%v: not_known parts = %v, want system and signals", k, parts)
			}
			for _, e := range notKnownEntries(t, got) {
				if e["why"] == "" || e["how_to_get_it"] == "" {
					t.Errorf("%v: not_known entry %v lacks why or how", k, e)
				}
			}
		}
	})

	t.Run("a_type_not_on_the_list", func(t *testing.T) {
		v := signalsView()
		v.Signals.Rows = append(slices.Clone(v.Signals.Rows[:5]), signalRow("MadeUpType", "", 1), signalRow("OtherMadeUpType", "", 4))
		_, got := answerTo(t, &fakeTracker{signals: v}, currentSystemSignals, map[string]any{})
		rows := rowsOf(t, got, "signals")
		for _, kind := range []string{"MadeUpType", "OtherMadeUpType"} {
			if r := rowWith(t, rows, "type", kind); r["name"] != nil {
				t.Errorf("a row of a type not on the list has a name: %v", r)
			}
		}
		want := "2 signal rows of this answer are of a type that is not on the server's list, so each is shown by the game's word for its type, with no name."
		if ws := warningsOf(t, got); !reflect.DeepEqual(ws, []string{want}) {
			t.Errorf("warnings = %q, want [%q]", ws, want)
		}
		for _, w := range warningsOf(t, got) {
			if strings.Contains(w, "MadeUpType") {
				t.Errorf("the warning holds the game's word: %q", w)
			}
		}
	})

	t.Run("a_filter_that_leaves_out_the_unlisted_type_gives_no_warning", func(t *testing.T) {
		v := signalsView()
		v.Signals.Rows = append(slices.Clone(v.Signals.Rows), signalRow("MadeUpType", "", 1))
		_, got := answerTo(t, &fakeTracker{signals: v}, currentSystemSignals, map[string]any{"types": []string{"Combat"}})
		if ws := warningsOf(t, got); len(ws) != 0 {
			t.Errorf("warnings = %q, want none: no row shown is of a type not on the list", ws)
		}
		// A page that leaves it out gives none either.
		_, got = answerTo(t, &fakeTracker{signals: v}, currentSystemSignals, map[string]any{"limit": 2})
		if ws := warningsOf(t, got); len(ws) != 0 {
			t.Errorf("warnings on page 0 = %q, want none", ws)
		}
		// The page that shows it warns.
		_, got = answerTo(t, &fakeTracker{signals: v}, currentSystemSignals, map[string]any{"limit": 2, "page": 4})
		if ws := warningsOf(t, got); len(ws) != 1 {
			t.Errorf("warnings on the page of the row = %q, want one", ws)
		}
	})

	t.Run("a_full_list", func(t *testing.T) {
		v := signalsView()
		v.Signals.Rows = nil
		for i := range commander.MaxSignalsHeld {
			v.Signals.Rows = append(v.Signals.Rows, signalRow("Combat", fmt.Sprintf("Conflict Zone %03d", i), 1))
		}
		v.Signals.LinesNotHeld = 7
		_, got := answerTo(t, &fakeTracker{signals: v}, currentSystemSignals, map[string]any{})
		if got["lines_not_held"] != 7.0 || got["signals_total"] != float64(commander.MaxSignalsHeld) {
			t.Errorf("lines_not_held %v, signals_total %v; want 7 and %d", got["lines_not_held"], got["signals_total"], commander.MaxSignalsHeld)
		}
		if n := len(rowsOf(t, got, "signals")); n != commander.DefaultSignalRows || got["next_page"] != 1.0 {
			t.Errorf("a call with no limit gives %d rows and next_page %v, want %d and 1", n, got["next_page"], commander.DefaultSignalRows)
		}
		// With every line held, lines_not_held is left out.
		v.Signals.LinesNotHeld = 0
		_, got = answerTo(t, &fakeTracker{signals: v}, currentSystemSignals, map[string]any{})
		if _, ok := got["lines_not_held"]; ok {
			t.Errorf("lines_not_held = %v with every line held, want it left out", got["lines_not_held"])
		}
	})
}

// TestSystemSignalsTexts checks each statement current_system_signals'
// description must make, each schema text the plan names, and that the tool
// is read-only and local.
func TestSystemSignalsTexts(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{signals: signalsView()})
	tool := listedTool(t, cs, currentSystemSignals)
	d := strings.ToLower(tool.Description)
	for name, wants := range map[string][]string{
		"what_it_gives": {
			"lists the signals the game has listed in the star system the player is in",
			"each by the game's type and name, with how many of it the game listed at one time and when",
			"for an unidentified signal source its kind, its threat level, when it expires and what spawned it",
			"journal files on this pc and changes nothing", "calls no outside service",
		},
		"what_was_written_not_what_is_there": {
			"the list is what the game wrote, not what is there now",
			"signals expire and new ones appear, and a signal that has gone stays in the list",
		},
		"when_the_game_writes_signals": {
			"as a list just before the line of an arrival, of a login, of a discovery scan and of leaving supercruise",
			"though not at each of them, and line by line in between",
			"of the four, a discovery scan was seen to bring a list most often",
		},
		"an_empty_list": {"an empty signals does not mean the system has none"},
		"starts_anew": {
			"the list starts anew at each login and each time the player arrives in another system",
			"listed_since says from when it counts",
		},
		"types": {
			"type is the game's own word, such as", "combat", "resourceextraction", "uss", "fleetcarrier",
			"types keeps the rows of the words it names",
		},
		"names": {
			"name is the game's own english text where its line gives one",
			"otherwise the name as the game wrote it",
		},
		"count": {
			"the game's line does not tell two signals of one type and name apart, so they share a row",
			"count is the largest number of them the game listed at one time, not a sum",
		},
		"carriers": {
			"a fleet carrier's or a squadron carrier's name is another player's, so the server does not read it",
			"the carriers of each type are one row with a count and no name",
		},
		"a_type_not_on_the_list": {
			"a signal of a type that is not on the server's list is shown by its type alone, with a warning",
		},
		"signal_sources": {
			"an unidentified signal source, type uss, has a row for each line the game wrote of one",
			"expires_at is the time of its line plus the time left the line gave",
			"expired is the server's reading of the clock", "an expired one stays in the list, marked",
		},
		"power_conflict_zones": {
			"which powers fight in a power conflict zone is not in the signal's line",
			"current_system_politics gives the system's powers",
		},
		"not_shown": {
			"where in the system a signal is, the signals of other systems and the surface signals of bodies are not shown",
			"find_bodies searches bodies by surface signal",
		},
		"paging_and_bound": {
			"signals is one page of the rows the filter keeps, limit at a time",
			"signals_total counts every row of the list", "total, page and next_page page through the rows kept",
			fmt.Sprintf("the list holds at most %d rows", commander.MaxSignalsHeld), "lines_not_held",
		},
	} {
		t.Run(name, func(t *testing.T) {
			for _, want := range wants {
				if !strings.Contains(d, want) {
					t.Errorf("the description does not say %q", want)
				}
			}
		})
	}
	schemaTexts := map[string]struct {
		text  string
		wants []string
	}{
		"schema_signals_as_of": {schemaTextAt(t, tool.OutputSchema, "signals_as_of"), []string{
			"the time of the newest signal line in the list",
			"just before the line of an arrival, of a login, of a discovery scan or of leaving supercruise",
			"line by line in between", "absent when it has written none since listed_since",
		}},
		"schema_spawning_state": {schemaTextAt(t, tool.OutputSchema, "signals", "[]", "spawning_state"), []string{
			"the game's text for it, which is a sentence about the state, or none",
		}},
		"schema_count": {schemaTextAt(t, tool.OutputSchema, "signals", "[]", "count"), []string{
			"at one time", "not a sum over time",
		}},
		"schema_name": {schemaTextAt(t, tool.OutputSchema, "signals", "[]", "name"), []string{
			"absent for a fleet carrier's or a squadron carrier's row", "another player's and is not read",
			"a row of a type that is not on the server's list",
		}},
		"schema_types": {schemaTextAt(t, tool.InputSchema, "types"), []string{
			"the game's word", "every row when absent",
			"a row of a type that is not on the server's list is shown only without this filter",
		}},
	}
	for name, s := range schemaTexts {
		t.Run(name, func(t *testing.T) {
			for _, want := range s.wants {
				if !strings.Contains(strings.ToLower(s.text), want) {
					t.Errorf("the schema text %q does not say %q", s.text, want)
				}
			}
		})
	}
	t.Run("description_is_ascii", func(t *testing.T) {
		// descriptionRules counts bytes; a character outside ASCII costs more.
		for i, r := range tool.Description {
			if r > 127 {
				t.Fatalf("the description holds %q at %d", r, i)
			}
		}
	})
	t.Run("read_only_and_local", func(t *testing.T) {
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("annotations = %+v, want read-only", tool.Annotations)
		}
		if tool.Annotations == nil || tool.Annotations.OpenWorldHint == nil || *tool.Annotations.OpenWorldHint {
			t.Errorf("annotations = %+v, want open-world false: the tool calls no outside service", tool.Annotations)
		}
	})
}

// schemaOfCurrentSystemSignals checks that the words types takes are
// commander's closed list, that the page's limits and default are
// commander's, and that the schema refuses what it limits before the tracker
// is asked.
func schemaOfCurrentSystemSignals(t *testing.T) {
	fake := &fakeTracker{signals: signalsView()}
	cs, _ := connect(t, fake)
	props := viewOf(t, listedTool(t, cs, currentSystemSignals).InputSchema).Properties
	limit := props["limit"]
	if limit.Minimum == nil || *limit.Minimum != 1 || limit.Maximum == nil || *limit.Maximum != commander.MaxSignalRows {
		t.Errorf("limit minimum, maximum = %v, %v; want 1, %d", limit.Minimum, limit.Maximum, commander.MaxSignalRows)
	}
	if limit.Default != float64(commander.DefaultSignalRows) {
		t.Errorf("limit default = %v, want %d", limit.Default, commander.DefaultSignalRows)
	}
	page := props["page"]
	if page.Minimum == nil || *page.Minimum != 0 || page.Default != 0.0 {
		t.Errorf("page minimum, default = %v, %v; want 0, 0", page.Minimum, page.Default)
	}
	types := props["types"]
	var words []any
	for _, w := range commander.AllSignalTypes() {
		words = append(words, w)
	}
	if types.Items == nil || !reflect.DeepEqual(types.Items.Enum, words) {
		t.Errorf("types items = %+v, want commander's list %v", types.Items, words)
	}
	if types.MaxItems == nil || *types.MaxItems != len(words) {
		t.Errorf("types maxItems = %v, want %d", types.MaxItems, len(words))
	}
	if len(props) != 3 {
		t.Errorf("the schema has %d properties, want types, limit and page", len(props))
	}
	refusedUnasked(t, cs, fake, currentSystemSignals, []map[string]any{
		{"limit": commander.MaxSignalRows + 1}, {"limit": 0}, {"page": -1},
		{"types": []string{"MadeUpType"}}, {"types": []string{"combat"}}, {"types": "Combat"},
	})
}

// currentSystemSignalsDescriptionRules checks what current_system_signals'
// description must say. TestSystemSignalsTexts holds each statement in full.
func currentSystemSignalsDescriptionRules(t *testing.T) {
	descriptionRules(t, &fakeTracker{signals: signalsView()}, currentSystemSignals,
		"Lists the signals the game has listed in the star system the player is in, in Elite Dangerous",
		"type and name", "unidentified signal source", // what it answers
		"journal files on this pc", "changes nothing", "calls no outside service", // what it reads
		"not what is there now", "starts anew", "not a sum", "another player's",
		"current_system_politics", "find_bodies", "total, page and next_page",
		"as_of is the time of the newest journal line",
	)
}

// largestCurrentSystemSignals is a page of MaxSignalRows rows, each with
// every property and every text long, and every warning given.
func largestCurrentSystemSignals(t *testing.T) {
	long := longText(80)
	v := signalsView()
	v.Signals.System = long
	v.Signals.LinesNotHeld = 999999999
	v.Signals.Rows = nil
	for range commander.MaxSignalsHeld {
		r := signalSource(long, 999999999, sourceSoonest)
		r.Name = commander.Some(long)
		r.SpawningState, r.SpawningFaction = commander.Some(long+long), commander.Some(long)
		r.SpawningPower, r.OpposingPower = commander.Some(long), commander.Some(long)
		r.Count = 999999999
		v.Signals.Rows = append(v.Signals.Rows, r)
	}
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	text, got := answerTo(t, &fakeTracker{signals: v}, currentSystemSignals, map[string]any{"limit": commander.MaxSignalRows})
	rows := rowsOf(t, got, "signals")
	if len(rows) != commander.MaxSignalRows {
		t.Fatalf("the answer lists %d rows, want %d", len(rows), commander.MaxSignalRows)
	}
	for _, field := range []string{"name", "uss_type", "threat_level", "expires_at", "expired", "spawning_state", "spawning_faction", "spawning_power", "opposing_power"} {
		if _, ok := rows[0][field]; !ok {
			t.Fatalf("a row lacks %s, so the answer is not the largest: %v", field, rows[0])
		}
	}
	if _, ok := got["lines_not_held"]; !ok {
		t.Fatalf("the answer lacks lines_not_held, so it is not the largest")
	}
	fitsBudget(t, text)
}

// currentSystemSignalsFields are the property paths current_system_signals
// may answer with.
var currentSystemSignalsFields = append([]string{
	"system", "listed_since", "signals_as_of", "signals_total", "total", "page", "next_page", "lines_not_held",
	"signals", "signals[]", "signals[].type", "signals[].name", "signals[].count", "signals[].first_listed", "signals[].last_listed",
	"signals[].uss_type", "signals[].threat_level", "signals[].expires_at", "signals[].expired",
	"signals[].spawning_state", "signals[].spawning_faction", "signals[].spawning_power", "signals[].opposing_power",
}, envelopeFields...)

// onlyListedCurrentSystemSignals fills a signals view with a marker in every
// text it can hold, and checks that the answer holds only
// current_system_signals' fields, each marker only where its field goes.
func onlyListedCurrentSystemSignals(t *testing.T) {
	v := signalsView()
	l := &v.Signals
	l.System = "M-system"
	l.LinesNotHeld = 9101
	r := commander.SignalRow{
		Type: "M-type", Name: commander.Some("M-name"), Count: 9102, FirstListed: signalsFirst, LastListed: signalsNewest,
		USSType: commander.Some("M-usstype"), ThreatLevel: commander.Some(9103), Expires: commander.Some(sourceLater), Expired: true,
		SpawningState: commander.Some("M-spawnstate"), SpawningFaction: commander.Some("M-spawnfaction"),
		SpawningPower: commander.Some("M-spawnpower"), OpposingPower: commander.Some("M-opposingpower"),
	}
	l.Rows = []commander.SignalRow{r, r}
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	requireEveryStringMarked(t, reflect.ValueOf(v), "SignalsView")

	text, got := answerTo(t, &fakeTracker{signals: v}, currentSystemSignals, map[string]any{"limit": 1})
	onlyListed(t, text, got, currentSystemSignalsFields, map[string]string{
		"M-system": "system", "M-type": "signals[].type", "M-name": "signals[].name",
		"M-usstype": "signals[].uss_type", "M-spawnstate": "signals[].spawning_state", "M-spawnfaction": "signals[].spawning_faction",
		"M-spawnpower": "signals[].spawning_power", "M-opposingpower": "signals[].opposing_power",
	})
	for _, figure := range []string{"9101", "9102", "9103"} {
		if !strings.Contains(text, figure) {
			t.Errorf("the answer does not hold %s: the test no longer reaches every figure", figure)
		}
	}
	for _, path := range []string{"listed_since", "signals_as_of", "next_page", "signals[].first_listed", "signals[].last_listed", "signals[].expires_at", "signals[].expired"} {
		if _, ok := leaves(got, "")[path]; !ok {
			t.Errorf("the answer has no %s: the test no longer reaches every field", path)
		}
	}
}
