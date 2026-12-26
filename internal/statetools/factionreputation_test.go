package statetools_test

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/statetools"
)

// factionReputation is the tool's name, as a client calls it.
const factionReputation = "faction_reputation"

// The made-up times of a view of the faction record: it counts from
// factionsFrom, and the two places its figures are from.
var (
	factionsFrom = fixedNow.Add(-400 * time.Hour)
	solAt        = fixedNow.Add(-200 * time.Hour)
	centauriAt   = fixedNow.Add(-2 * time.Hour)
)

// theFactions are four made-up figures, highest first, as commander gives
// them: two equal, and one below 0.
func theFactions() []commander.FactionRecord {
	return []commander.FactionRecord{
		{Faction: "Mother Gaia", Reputation: 42.123456, System: "Sol", SeenAt: solAt},
		{Faction: "Example Alliance", Reputation: 7.5, System: "Alpha Centauri", SeenAt: centauriAt},
		{Faction: "Example Bureau", Reputation: 7.5, System: "Sol", SeenAt: solAt},
		{Faction: "Example Cartel", Reputation: -12.25, System: "Alpha Centauri", SeenAt: centauriAt},
	}
}

// factionsView is a view of the record with the factions given, of a query
// with no name, with three factions at 0, counting from the oldest journal.
func factionsView(records ...commander.FactionRecord) commander.FactionReputationView {
	return commander.FactionReputationView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 300, FilesWalked: 6}},
		Factions: commander.FactionReputations{
			Known: commander.KnownYes, Records: records, AtZero: 3,
			CountsFrom: factionsFrom, CountsFromReason: commander.CrimesCountFromOldestJournal,
		},
	}
}

// namedFactionsView is a view of a query with names: the factions found and
// the names not seen, with no count of those at 0.
func namedFactionsView(notSeen []string, records ...commander.FactionRecord) commander.FactionReputationView {
	v := factionsView(records...)
	v.Factions.AtZero, v.Factions.NotSeen = 0, notSeen
	return v
}

// factionsNotKnown is a view in which the record is not known, for the reason
// k.
func factionsNotKnown(k commander.Known) commander.FactionReputationView {
	return commander.FactionReputationView{
		Meta:     commander.Meta{TakenAt: fixedNow, Game: commander.GameIsStarting},
		Factions: commander.FactionReputations{Known: k},
	}
}

// factionsAnswer is the answer of faction_reputation to args, given v.
func factionsAnswer(t *testing.T, v commander.FactionReputationView, args map[string]any) (string, map[string]any) {
	t.Helper()
	return answerTo(t, &fakeTracker{factions: v}, factionReputation, args)
}

func TestFactionReputationBuildsOutput(t *testing.T) {
	t.Run("every_property", func(t *testing.T) {
		cs, logs := connect(t, &fakeTracker{factions: factionsView(theFactions()...)})
		text, got := mcptest.Answer(t, callTool(t, cs, factionReputation, map[string]any{"limit": 2}))
		want := map[string]any{
			"counts_from": timestamp(factionsFrom), "counts_from_reason": "oldest_journal",
			"faction_records": decodeList(`[
				{"faction": "Mother Gaia", "reputation": 42.123456, "system": "Sol", "seen_at": "` + timestamp(solAt) + `"},
				{"faction": "Example Alliance", "reputation": 7.5, "system": "Alpha Centauri", "seen_at": "` + timestamp(centauriAt) + `"}
			]`),
			"total": 4.0, "page": 0.0, "next_page": 1.0, "at_zero": 3.0,
		}
		if own := ownProperties(got); !reflect.DeepEqual(own, want) {
			t.Errorf("answer = %v\nwant     %v", own, want)
		}
		if !strings.Contains(text, `"reputation":42.123456`) {
			t.Errorf("the text does not hold the figure as the game wrote it: %s", text)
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
		for _, value := range []string{"Mother Gaia", "Example", "Sol", "Alpha Centauri", "42.12"} {
			if strings.Contains(line, value) {
				t.Errorf("the log line holds %q, a value of the answer: %s", value, line)
			}
		}
		// The other reason, and a file whose first line gave no time.
		v := factionsView()
		v.Factions.CountsFrom, v.Factions.CountsFromReason = time.Time{}, commander.CrimesCountFromLookBackLimit
		_, got = factionsAnswer(t, v, map[string]any{})
		if got["counts_from_reason"] != "look_back_limit" {
			t.Errorf("counts_from_reason = %v, want look_back_limit", got["counts_from_reason"])
		}
		requireAbsent(t, got, "counts_from")
	})

	t.Run("names_given", func(t *testing.T) {
		atZero := commander.FactionRecord{Faction: "Example Neutrals", System: "Sol", SeenAt: solAt}
		_, got := factionsAnswer(t, namedFactionsView([]string{"Example Strangers", "mothr gaia"}, theFactions()[0], atZero),
			map[string]any{"factions": []string{"mother gaia", "example neutrals", "Example Strangers", "mothr gaia"}})
		rows := rowsOf(t, got, "faction_records")
		if len(rows) != 2 || rows[1]["faction"] != "Example Neutrals" || rows[1]["reputation"] != 0.0 {
			t.Errorf("faction_records = %v, want the two found, the one at 0 with its figure", rows)
		}
		if !reflect.DeepEqual(got["not_seen"], []any{"Example Strangers", "mothr gaia"}) || got["total"] != 2.0 {
			t.Errorf("not_seen %v, total %v; want the view's names in its order, and 2", got["not_seen"], got["total"])
		}
		requireAbsent(t, got, "at_zero")
		// Every name found gives an empty not_seen, not none.
		_, got = factionsAnswer(t, namedFactionsView([]string{}, theFactions()[0]), map[string]any{"factions": []string{"Mother Gaia"}})
		if !reflect.DeepEqual(got["not_seen"], []any{}) {
			t.Errorf("not_seen = %v, want an empty list", got["not_seen"])
		}
	})

	t.Run("no_names_given", func(t *testing.T) {
		_, got := factionsAnswer(t, factionsView(theFactions()...), map[string]any{})
		names := fieldsOf(rowsOf(t, got, "faction_records"), "faction")
		if want := []any{"Mother Gaia", "Example Alliance", "Example Bureau", "Example Cartel"}; !reflect.DeepEqual(names, want) {
			t.Errorf("factions = %v, want the view's order, %v", names, want)
		}
		requireAbsent(t, got, "not_seen", "next_page")
		// None at 0 is a count of 0, and a record with no faction is known.
		v := factionsView()
		v.Factions.AtZero = 0
		_, got = factionsAnswer(t, v, map[string]any{})
		if got["at_zero"] != 0.0 || got["total"] != 0.0 || len(rowsOf(t, got, "faction_records")) != 0 || len(notKnownParts(t, got)) != 0 {
			t.Errorf("answer = %v, want no faction, at_zero and total 0, and nothing in not_known", got)
		}
	})

	t.Run("the_page", func(t *testing.T) {
		v := factionsView(theFactions()...)
		_, got := factionsAnswer(t, v, map[string]any{"limit": 3, "page": 1})
		rows := rowsOf(t, got, "faction_records")
		if len(rows) != 1 || rows[0]["faction"] != "Example Cartel" || got["total"] != 4.0 || got["page"] != 1.0 || got["at_zero"] != 3.0 {
			t.Errorf("page 1 of 3 = %v, total %v, page %v, at_zero %v; want the last alone, 4, 1 and 3", rows, got["total"], got["page"], got["at_zero"])
		}
		requireAbsent(t, got, "next_page")
		// The default limit is commander's.
		var many []commander.FactionRecord
		for range commander.DefaultFactionReputationRows + 1 {
			many = append(many, theFactions()[0])
		}
		_, got = factionsAnswer(t, factionsView(many...), map[string]any{})
		if n := len(rowsOf(t, got, "faction_records")); n != commander.DefaultFactionReputationRows || got["next_page"] != 1.0 {
			t.Errorf("a call with no limit gives %d factions and next_page %v, want %d and 1", n, got["next_page"], commander.DefaultFactionReputationRows)
		}
	})

	t.Run("past_the_last_page", func(t *testing.T) {
		_, got := factionsAnswer(t, factionsView(theFactions()...), map[string]any{"page": 5})
		if rows := rowsOf(t, got, "faction_records"); len(rows) != 0 || got["total"] != 4.0 || got["page"] != 5.0 {
			t.Errorf("a page past the last lists %v, total %v, page %v; want none, 4, 5", rows, got["total"], got["page"])
		}
		requireAbsent(t, got, "next_page")
	})

	t.Run("record_not_known", func(t *testing.T) {
		for _, k := range []commander.Known{commander.NotInJournals, commander.BeyondLookBack, commander.NotWrittenYet} {
			for _, args := range []map[string]any{{"limit": 2, "page": 1}, {"factions": []string{"Mother Gaia"}}} {
				_, got := factionsAnswer(t, factionsNotKnown(k), args)
				if own := ownProperties(got); !reflect.DeepEqual(own, map[string]any{"faction_records": []any{}}) {
					t.Errorf("%v: answer = %v, want an empty faction_records alone", k, own)
				}
				if parts := notKnownParts(t, got); !slices.Equal(parts, []string{"faction_records"}) {
					t.Fatalf("%v: not_known parts = %v, want faction_records", k, parts)
				}
				if e := notKnownEntry(t, got, "faction_records"); e["why"] == "" || e["how_to_get_it"] == "" {
					t.Errorf("%v: not_known entry %v lacks why or how", k, e)
				}
			}
		}
	})

	t.Run("query_passed_on", func(t *testing.T) {
		for _, c := range []struct {
			args map[string]any
			want []string
		}{
			{map[string]any{}, nil},
			{map[string]any{"factions": []string{}}, nil},
			{map[string]any{"factions": []string{" mother  GAIA ", "Example Bureau", "example bureau"}, "limit": 1}, []string{" mother  GAIA ", "Example Bureau", "example bureau"}},
		} {
			fake := &fakeTracker{factions: factionsView(theFactions()...)}
			cs, _ := connect(t, fake)
			mcptest.Answer(t, callTool(t, cs, factionReputation, c.args))
			if len(fake.factionQueries) != 1 || !slices.Equal(fake.factionQueries[0].Factions, c.want) {
				t.Errorf("%v: the queries = %+v, want one of %q, as typed", c.args, fake.factionQueries, c.want)
			}
		}
	})
}

func TestFactionReputationArguments(t *testing.T) {
	checkNameArguments(t, factionReputation, "factions", commander.MaxNamedFactions, statetools.FactionReputationRefusals, map[string]string{
		"blankName": "A name of factions is empty or only spaces. Give each faction by its name, such as Mother Gaia, or leave factions out for every faction whose last figure is not 0.",
		"longName":  "A name of factions has more than 100 characters, the most a name may have. Give each faction by its name, such as Mother Gaia.",
	}, func() *fakeTracker { return &fakeTracker{factions: factionsView(theFactions()...)} })
}

// TestFactionReputationTexts checks each statement the texts of
// faction_reputation must make, that none gives a word for a figure, and that
// the tool is read-only and local.
func TestFactionReputationTexts(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{factions: factionsView(theFactions()...)})
	tool := listedTool(t, cs, factionReputation)
	for name, wants := range map[string][]string{
		"what_it_reports": {
			"also with those of systems the player is not in: the last figure the game wrote for each faction, with the star system and the time it was written",
			"With factions it answers for the factions named, one at 0 included; without, it lists every faction whose last figure is not 0, highest first, a page at a time",
			fmt.Sprintf("every one inside its look-back of %d days", int(commander.LookBack/(24*time.Hour))),
		},
		"how_old_a_figure_is": {
			"in the line that places the player there, at a jump, at a login and after a death",
			"a figure is as old as seen_at says, and what changed it since is not in it",
			"Jumping to a system the faction is in, or logging in there, writes it again",
			"The newest figure counts, whichever system it was written in",
			"counts_from says from when the files read count",
		},
		"not_seen_is_not_zero": {
			"not_seen lists each faction named that no journal file read gives a figure for, a misspelt name among them: the reputation with it is not known, which is not a reputation of 0",
		},
		"no_word_for_a_figure": {
			"reputation is the number the game wrote, which community tools read on a scale from -100 to 100; the server gives no word for it",
		},
		"names_and_page": {
			fmt.Sprintf("factions takes up to %d names, matched ignoring case and extra spaces", commander.MaxNamedFactions),
			fmt.Sprintf("faction_records is one page of the factions, limit at a time, at most %d; total, page and next_page page through them", commander.MaxFactionReputationRows),
			"at_zero counts the factions left out because their last figure is 0",
		},
		"where_the_rest_is": {
			"The reputation with the superpowers is in commander_ranks, and the factions of the system the player is in, with their influence and states, are in current_system_politics",
		},
	} {
		t.Run(name, func(t *testing.T) {
			for _, want := range wants {
				if !strings.Contains(tool.Description, want) {
					t.Errorf("the description does not say %q", want)
				}
			}
			if name != "no_word_for_a_figure" {
				return
			}
			texts := listedTexts(t, tool)
			for _, k := range []commander.Known{commander.NotInJournals, commander.NotWrittenYet} {
				_, got := factionsAnswer(t, factionsNotKnown(k), map[string]any{})
				texts = append(texts, fmt.Sprint(got["not_known"]))
			}
			for _, text := range texts {
				for _, band := range gamedata.ReputationBands() {
					if strings.Contains(strings.ToLower(text), strings.ToLower(band)) {
						t.Errorf("a text holds %q, a word of a superpower's standing: %q", band, text)
					}
				}
			}
		})
	}

	t.Run("schema_texts", func(t *testing.T) {
		for _, c := range []struct {
			schema any
			path   []string
			wants  []string
		}{
			{tool.InputSchema, []string{"factions"}, []string{"such as Mother Gaia", "one whose last figure is 0 included", "ignoring case and extra spaces", "Every faction whose last figure is not 0 when absent"}},
			{tool.OutputSchema, []string{"counts_from"}, []string{"the start of the oldest journal file read"}},
			{tool.OutputSchema, []string{"counts_from_reason"}, []string{"oldest_journal, the oldest journal file on this PC", "look_back_limit, the oldest inside the look-back"}},
			{tool.OutputSchema, []string{"faction_records"}, []string{"highest first, then by name", "below 0 come last", "when the record is not known"}},
			{tool.OutputSchema, []string{"faction_records", "[]", "faction"}, []string{"as the game names it"}},
			{tool.OutputSchema, []string{"faction_records", "[]", "reputation"}, []string{"as the game last wrote it", "a number community tools read on a scale from -100 to 100, with no word"}},
			{tool.OutputSchema, []string{"faction_records", "[]", "system"}, []string{"The star system of the line that gave the figure"}},
			{tool.OutputSchema, []string{"faction_records", "[]", "seen_at"}, []string{"at a jump, at a login and after a death"}},
			{tool.OutputSchema, []string{"total"}, []string{"on every page"}},
			{tool.OutputSchema, []string{"at_zero"}, []string{"left out of the list, 0 included", "Given only when no faction was named"}},
			{tool.OutputSchema, []string{"not_seen"}, []string{"a misspelt name among them", "not known, which is not a reputation of 0", "Empty when every name was found"}},
		} {
			text := schemaTextAt(t, c.schema, c.path...)
			for _, want := range c.wants {
				if !strings.Contains(text, want) {
					t.Errorf("the schema text of %s %q does not say %q", strings.Join(c.path, "."), text, want)
				}
			}
		}
	})

	t.Run("read_only_and_local", func(t *testing.T) {
		requireReadOnlyAndLocal(t, tool)
		for _, want := range []string{"journal files on this PC", "changes nothing", "calls no outside service"} {
			if !strings.Contains(tool.Description, want) {
				t.Errorf("the description does not say %q", want)
			}
		}
	})
}

// schemaOfFactionReputation checks that the most names of factions and the
// page's limits and default are commander's, and that the schema refuses what
// it limits before the tracker is asked.
func schemaOfFactionReputation(t *testing.T) {
	fake := &fakeTracker{factions: factionsView(theFactions()...)}
	cs, _ := connect(t, fake)
	props := viewOf(t, listedTool(t, cs, factionReputation).InputSchema).Properties
	limit := props["limit"]
	if limit.Minimum == nil || *limit.Minimum != 1 || limit.Maximum == nil || *limit.Maximum != commander.MaxFactionReputationRows {
		t.Errorf("limit minimum, maximum = %v, %v; want 1, %d", limit.Minimum, limit.Maximum, commander.MaxFactionReputationRows)
	}
	if limit.Default != float64(commander.DefaultFactionReputationRows) {
		t.Errorf("limit default = %v, want %d", limit.Default, commander.DefaultFactionReputationRows)
	}
	page := props["page"]
	if page.Minimum == nil || *page.Minimum != 0 || page.Default != 0.0 {
		t.Errorf("page minimum, default = %v, %v; want 0, 0", page.Minimum, page.Default)
	}
	factions := props["factions"]
	if factions.MaxItems == nil || *factions.MaxItems != commander.MaxNamedFactions {
		t.Errorf("factions maxItems = %v, want %d", factions.MaxItems, commander.MaxNamedFactions)
	}
	if factions.Items == nil || factions.Items.Type != "string" {
		t.Errorf("factions items = %+v, want strings", factions.Items)
	}
	if len(props) != 3 {
		t.Errorf("the schema has %d properties, want factions, limit and page", len(props))
	}
	refusedUnasked(t, cs, fake, factionReputation, []map[string]any{
		{"limit": commander.MaxFactionReputationRows + 1}, {"limit": 0}, {"page": -1},
		{"factions": exampleNames(commander.MaxNamedFactions + 1)}, {"factions": "Mother Gaia"},
	})
}

// factionReputationDescriptionRules checks what faction_reputation's
// description must say. TestFactionReputationTexts holds each statement in
// full.
func factionReputationDescriptionRules(t *testing.T) {
	descriptionRules(t, &fakeTracker{factions: factionsView(theFactions()...)}, factionReputation,
		"Reports the player's reputation with minor factions in Elite Dangerous",
		"systems the player is not in", "highest first", // what it reports
		"journal files on this pc", "changes nothing", "calls no outside service", // what it reads
		"as old as seen_at says", "not_seen", "not a reputation of 0", "gives no word for it",
		"commander_ranks", "current_system_politics", "total, page and next_page",
		"as_of is the time of the newest journal line",
	)
}

// largestFactionReputation is a full page of factions with more past it,
// every name 60 characters and every figure as wide as a number is written,
// asked with names, the most of them not seen, and with none, and with every
// warning.
func largestFactionReputation(t *testing.T) {
	var records []commander.FactionRecord
	for i := range commander.MaxFactionReputationRows + 1 {
		records = append(records, commander.FactionRecord{
			Faction: longText(58) + fmt.Sprintf("%02d", i), Reputation: -1.2345678901234567e-300, System: longText(60), SeenAt: solAt,
		})
	}
	var notSeen []string
	for i := range commander.MaxNamedFactions {
		notSeen = append(notSeen, longText(statetools.MaxNameRunes-2)+fmt.Sprintf("%02d", i))
	}
	v := namedFactionsView(notSeen, records...)
	v.Factions.CountsFromReason = commander.CrimesCountFromLookBackLimit
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	text, got := factionsAnswer(t, v, map[string]any{"limit": commander.MaxFactionReputationRows, "factions": notSeen})
	if n := len(rowsOf(t, got, "faction_records")); n != commander.MaxFactionReputationRows || got["next_page"] == nil {
		t.Fatalf("the answer lists %d factions, next_page %v; want %d and more", n, got["next_page"], commander.MaxFactionReputationRows)
	}
	if n := len(got["not_seen"].([]any)); n != commander.MaxNamedFactions || got["counts_from"] == nil || len(warningsOf(t, got)) != len(largestWarnings()) {
		t.Fatalf("not_seen has %d names, or the answer lacks counts_from or a warning, so it is not the largest", n)
	}
	fitsBudget(t, text)

	// With no name, at_zero stands in place of not_seen, and is shorter.
	v.Factions.NotSeen, v.Factions.AtZero = nil, math.MaxInt64
	unnamed, got := factionsAnswer(t, v, map[string]any{"limit": commander.MaxFactionReputationRows})
	if got["at_zero"] == nil || len(unnamed) >= len(text) {
		t.Errorf("the answer with no name has at_zero %v and %d characters; want it given, and fewer than %d", got["at_zero"], len(unnamed), len(text))
	}
}

// factionReputationFields are the property paths faction_reputation may answer
// with.
var factionReputationFields = append([]string{
	"counts_from", "counts_from_reason", "total", "page", "next_page", "at_zero", "not_seen", "not_seen[]",
	"faction_records", "faction_records[]", "faction_records[].faction", "faction_records[].reputation",
	"faction_records[].system", "faction_records[].seen_at",
}, envelopeFields...)

// onlyListedFactionReputation fills a view with a marker in every text it can
// hold, and checks that the answer holds only faction_reputation's fields and
// each marker only where its field goes.
func onlyListedFactionReputation(t *testing.T) {
	record := commander.FactionRecord{Faction: "M-faction", Reputation: 9101, System: "M-system", SeenAt: solAt}
	v := namedFactionsView([]string{"M-notseen"}, record, record)
	v.Factions.CountsFromReason = "M-reason"
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	requireEveryStringMarked(t, reflect.ValueOf(v.Factions), "Factions")

	text, got := factionsAnswer(t, v, map[string]any{"factions": []string{"M-notseen"}, "limit": 1})
	markers := map[string]string{
		"M-faction": "faction_records[].faction", "M-system": "faction_records[].system", "M-reason": "counts_from_reason", "M-notseen": "not_seen[]",
	}
	onlyListed(t, text, got, factionReputationFields, markers)
	reached := leaves(got, "")

	// With no name, at_zero in place of not_seen.
	v.Factions.NotSeen, v.Factions.AtZero = nil, 9102
	text, got = factionsAnswer(t, v, map[string]any{"limit": 1})
	delete(markers, "M-notseen")
	onlyListed(t, text, got, factionReputationFields, markers)
	for path, value := range leaves(got, "") {
		reached[path] = value
	}
	for _, path := range factionReputationFields {
		if _, ok := reached[path]; !ok && !slices.Contains(envelopeFields, path) {
			t.Errorf("no answer has %s: the test no longer reaches every field", path)
		}
	}
	if reached["faction_records[].reputation"] != 9101.0 || reached["at_zero"] != 9102.0 {
		t.Errorf("reputation %v, at_zero %v; want 9101 and 9102", reached["faction_records[].reputation"], reached["at_zero"])
	}
}
