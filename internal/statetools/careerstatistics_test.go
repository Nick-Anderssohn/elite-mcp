package statetools_test

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/statetools"
)

// careerStatistics is the tool's name, as a client calls it.
const careerStatistics = "career_statistics"

// statsAt is the made-up time of the statistics line of a view.
var statsAt = fixedNow.Add(-26 * time.Hour)

// section is a section of the statistics with figures given as name and
// number in turn, in order of name.
func section(name string, notShown int, figures ...any) commander.StatisticsSection {
	s := commander.StatisticsSection{Name: name, NotShown: notShown}
	for i := 0; i < len(figures); i += 2 {
		s.Figures = append(s.Figures, commander.StatisticsFigure{Name: figures[i].(string), Value: figures[i+1].(float64)})
	}
	return s
}

// statsView is a view of statistics with the sections given, as commander
// gives it, listed at statsAt.
func statsView(sections ...commander.StatisticsSection) commander.StatisticsView {
	return commander.StatisticsView{
		Meta:       commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 120, FilesWalked: 1}},
		Statistics: commander.Statistics{Known: commander.KnownYes, ListedAt: statsAt, Sections: sections},
	}
}

// madeUpStatistics are three sections of made-up figures, one of them a
// section and a figure the game has never been seen to write.
func madeUpStatistics() []commander.StatisticsSection {
	return []commander.StatisticsSection{
		section("Bank_Account", 0, "MercCoins_Current", 42.0),
		section("Example_Section", 0, "Example_Figure", 3.0),
		section("Exploration", 0, "Example_Count", 123456789.0, "Example_Distance", 0.123456789012),
	}
}

// statsNotKnown is a view in which the statistics are not known, for the
// reason k.
func statsNotKnown(k commander.Known) commander.StatisticsView {
	return commander.StatisticsView{
		Meta:       commander.Meta{TakenAt: fixedNow, Game: commander.GameIsStarting},
		Statistics: commander.Statistics{Known: k},
	}
}

// statsAnswer is the answer of career_statistics to args, given v.
func statsAnswer(t *testing.T, v commander.StatisticsView, args map[string]any) (string, map[string]any) {
	t.Helper()
	return answerTo(t, &fakeTracker{statistics: v}, careerStatistics, args)
}

// sectionsNamed is the arguments that name sections.
func sectionsNamed(names ...string) map[string]any { return map[string]any{"sections": names} }

func TestCareerStatisticsBuildsOutput(t *testing.T) {
	t.Run("every_property", func(t *testing.T) {
		v := statsView(append(madeUpStatistics(), section("Example_Short", 2, "Example_Figure", -1.5))...)
		v.Statistics.ValuesOutside = 3
		cs, logs := connect(t, &fakeTracker{statistics: v})
		text, got := mcptest.Answer(t, callTool(t, cs, careerStatistics, sectionsNamed("exploration", "example short", "Piracy")))
		want := map[string]any{
			"statistics_as_of": timestamp(statsAt),
			"statistics": decodeList(`[
				{"section": "Exploration", "figures": {"Example_Count": 123456789, "Example_Distance": 0.123456789012}},
				{"section": "Example_Short", "figures": {"Example_Figure": -1.5}, "not_shown": 2}
			]`),
			"values_outside_sections": 3.0,
			"sections_not_found":      []any{"Piracy"},
			"section_names":           []any{"Bank_Account", "Example_Section", "Exploration", "Example_Short"},
		}
		if own := ownProperties(got); !reflect.DeepEqual(own, want) {
			t.Errorf("answer = %v\nwant     %v", own, want)
		}
		// The figures reach the text with the digits the game wrote.
		for _, digits := range []string{`"Example_Count":123456789`, `"Example_Distance":0.123456789012`} {
			if !strings.Contains(text, digits) {
				t.Errorf("the text does not hold %s: %s", digits, text)
			}
		}
		if len(notKnownParts(t, got)) != 0 || len(warningsOf(t, got)) != 0 {
			t.Errorf("not_known %v, warnings %v; want neither", got["not_known"], got["warnings"])
		}
		// The call's log line holds counts, and no value of the answer or of
		// the call.
		recs := logs.ToolCalls(t)
		if len(recs) != 1 {
			t.Fatalf("got %d tool call log lines, want 1", len(recs))
		}
		line := fmt.Sprint(recs[0])
		for _, value := range []string{"Exploration", "Piracy", "Example_", "123456789"} {
			if strings.Contains(line, value) {
				t.Errorf("the log line holds %q: %s", value, line)
			}
		}
	})

	t.Run("a_section_with_no_figure", func(t *testing.T) {
		text, got := statsAnswer(t, statsView(section("Example_Empty", 0)), map[string]any{})
		if !strings.Contains(text, `"figures":{}`) {
			t.Errorf("the text does not hold an empty object of figures: %s", text)
		}
		if rows := rowsOf(t, got, "statistics"); !reflect.DeepEqual(rows, []map[string]any{{"section": "Example_Empty", "figures": map[string]any{}}}) {
			t.Errorf("statistics = %v, want the section with no figure", rows)
		}
	})

	t.Run("left_out_counts_only_above_zero", func(t *testing.T) {
		_, got := statsAnswer(t, statsView(madeUpStatistics()...), map[string]any{})
		requireAbsent(t, got, "sections_left_out", "values_outside_sections")
		for _, r := range rowsOf(t, got, "statistics") {
			requireAbsent(t, r, "not_shown")
		}
		// Past each bound the count is the choice's.
		var sections []commander.StatisticsSection
		for i := range commander.MaxStatisticsSections + 2 {
			sections = append(sections, section(fmt.Sprintf("Example_%02d", i), 1))
		}
		for i := range commander.MaxStatisticsFigures + 5 {
			sections[0].Figures = append(sections[0].Figures, commander.StatisticsFigure{Name: fmt.Sprintf("Figure_%03d", i), Value: float64(i)})
		}
		v := statsView(sections...)
		v.Statistics.ValuesOutside = 4
		_, got = statsAnswer(t, v, map[string]any{})
		rows := rowsOf(t, got, "statistics")
		if len(rows) != commander.MaxStatisticsSections || got["sections_left_out"] != 2.0 || got["values_outside_sections"] != 4.0 {
			t.Errorf("%d sections, sections_left_out %v, values_outside_sections %v; want %d, 2 and 4",
				len(rows), got["sections_left_out"], got["values_outside_sections"], commander.MaxStatisticsSections)
		}
		if n := len(rows[0]["figures"].(map[string]any)); n != commander.MaxStatisticsFigures || rows[0]["not_shown"] != 6.0 {
			t.Errorf("the first section has %d figures, not_shown %v; want %d and 6", n, rows[0]["not_shown"], commander.MaxStatisticsFigures)
		}
	})

	t.Run("names_not_found", func(t *testing.T) {
		v := statsView(madeUpStatistics()...)
		_, got := statsAnswer(t, v, sectionsNamed(" Piracy ", "bank account", "PIRACY", "Example Other"))
		if !reflect.DeepEqual(got["sections_not_found"], []any{"Piracy", "Example Other"}) {
			t.Errorf("sections_not_found = %v, want each name not found once, trimmed, in the order typed", got["sections_not_found"])
		}
		if !reflect.DeepEqual(got["section_names"], []any{"Bank_Account", "Example_Section", "Exploration"}) {
			t.Errorf("section_names = %v, want the line's own", got["section_names"])
		}
		if rows := rowsOf(t, got, "statistics"); len(rows) != 1 || rows[0]["section"] != "Bank_Account" {
			t.Errorf("statistics = %v, want Bank_Account alone", rows)
		}
		// None found: an empty list, with nothing in not_known.
		_, got = statsAnswer(t, v, sectionsNamed("Piracy"))
		if rows := rowsOf(t, got, "statistics"); len(rows) != 0 || len(notKnownParts(t, got)) != 0 {
			t.Errorf("statistics = %v, not_known %v; want both empty", rows, got["not_known"])
		}
		// Every name found: an empty list of names, and no section names.
		_, got = statsAnswer(t, v, sectionsNamed("Exploration"))
		if !reflect.DeepEqual(got["sections_not_found"], []any{}) {
			t.Errorf("sections_not_found = %v, want an empty list", got["sections_not_found"])
		}
		requireAbsent(t, got, "section_names")
		// A line with no section at all has no name to choose from.
		_, got = statsAnswer(t, statsView(), sectionsNamed("Exploration"))
		if !reflect.DeepEqual(got["sections_not_found"], []any{"Exploration"}) || !reflect.DeepEqual(got["section_names"], []any{}) {
			t.Errorf("sections_not_found %v, section_names %v; want the name and an empty list", got["sections_not_found"], got["section_names"])
		}
	})

	t.Run("no_names_given", func(t *testing.T) {
		for _, args := range []map[string]any{{}, sectionsNamed()} {
			_, got := statsAnswer(t, statsView(madeUpStatistics()...), args)
			if sections := fieldsOf(rowsOf(t, got, "statistics"), "section"); !reflect.DeepEqual(sections, []any{"Bank_Account", "Example_Section", "Exploration"}) {
				t.Errorf("%v: sections = %v, want every one in order", args, sections)
			}
			requireAbsent(t, got, "sections_not_found", "section_names")
		}
	})

	t.Run("statistics_not_known", func(t *testing.T) {
		for _, k := range []commander.Known{commander.NotInJournals, commander.BeyondLookBack} {
			_, got := statsAnswer(t, statsNotKnown(k), sectionsNamed("Exploration"))
			if own := ownProperties(got); !reflect.DeepEqual(own, map[string]any{"statistics": []any{}}) {
				t.Errorf("%v: answer = %v, want an empty statistics alone", k, own)
			}
			if parts := notKnownParts(t, got); !slices.Equal(parts, []string{"statistics"}) {
				t.Fatalf("%v: not_known parts = %v, want statistics", k, parts)
			}
			e := notKnownEntry(t, got, "statistics")
			if e["why"] == "" || e["how_to_get_it"] != "The game writes the career statistics at each login: going to the main menu and back into the game is a login." {
				t.Errorf("%v: not_known entry = %v", k, e)
			}
		}
	})

	t.Run("a_login_arriving", func(t *testing.T) {
		v := statsNotKnown(commander.NotWrittenYet)
		v.LoginArriving = true
		v.Warnings = []commander.Warning{{Kind: commander.WarnLoginArriving}}
		_, got := statsAnswer(t, v, map[string]any{})
		e := notKnownEntry(t, got, "statistics")
		if e["how_to_get_it"] != "The game writes them up to about a minute into a login; ask again then." {
			t.Errorf("not_known entry = %v, want to ask again when the login has loaded", e)
		}
		if got["login_in_progress"] != true || len(warningsOf(t, got)) != 1 {
			t.Errorf("login_in_progress %v, warnings %v; want the view's", got["login_in_progress"], got["warnings"])
		}
		// With an earlier login's line held, its figures are given as of it.
		v = statsView(madeUpStatistics()...)
		v.LoginArriving = true
		_, got = statsAnswer(t, v, map[string]any{})
		if got["statistics_as_of"] != timestamp(statsAt) || len(rowsOf(t, got, "statistics")) != 3 {
			t.Errorf("answer = %v, want the earlier login's figures and its time", ownProperties(got))
		}
	})
}

// exampleNames returns n made-up names that all differ.
func exampleNames(n int) []string {
	var out []string
	for i := range n {
		out = append(out, fmt.Sprintf("Example %d", i))
	}
	return out
}

// checkNameArguments checks how the tool refuses a list of names: more than
// most by the schema, and a blank name and one of more than MaxNameRunes
// characters in the words of refusals, each before the tracker is asked, and
// in words that hold nothing typed.
func checkNameArguments(t *testing.T, tool, argument string, most int, refusals, want map[string]string, fake func() *fakeTracker) {
	t.Helper()
	if !reflect.DeepEqual(refusals, want) {
		t.Fatalf("the refusals = %v\nwant %v", refusals, want)
	}
	named := func(names ...string) map[string]any { return map[string]any{argument: names} }
	accepted := func(t *testing.T, args map[string]any) {
		t.Helper()
		f := fake()
		cs, _ := connect(t, f)
		mcptest.Answer(t, callTool(t, cs, tool, args))
		if f.calls != 1 {
			t.Errorf("%v asked the tracker %d times, want once", args, f.calls)
		}
	}
	refused := func(t *testing.T, args map[string]any, refusal string) {
		t.Helper()
		f := fake()
		if text := errorTextOf(t, f, tool, args); text != want[refusal] {
			t.Errorf("%v is refused with %q, want %q", args, text, want[refusal])
		}
		if f.calls != 0 {
			t.Errorf("%v asked the tracker %d times, want none", args, f.calls)
		}
	}
	t.Run("too_many_names", func(t *testing.T) {
		f := fake()
		cs, _ := connect(t, f)
		refusedUnasked(t, cs, f, tool, []map[string]any{named(exampleNames(most + 1)...)})
		accepted(t, named(exampleNames(most)...))
	})
	t.Run("a_blank_name", func(t *testing.T) {
		for _, name := range []string{"", "   ", "\t"} {
			refused(t, named("Example", name), "blankName")
		}
	})
	t.Run("a_name_too_long", func(t *testing.T) {
		// Counted in characters, not bytes.
		for _, c := range []string{"a", "é"} {
			accepted(t, named(strings.Repeat(c, statetools.MaxNameRunes)))
			refused(t, named(strings.Repeat(c, statetools.MaxNameRunes+1)), "longName")
		}
	})
	t.Run("refusals_name_no_value", func(t *testing.T) {
		const marker = "MARKERVALUE"
		for _, args := range []map[string]any{named(marker, " "), named(marker + strings.Repeat("a", statetools.MaxNameRunes))} {
			if text := errorTextOf(t, fake(), tool, args); strings.Contains(strings.ToLower(text), strings.ToLower(marker)) {
				t.Errorf("the refusal of %v holds what was typed: %q", args, text)
			}
		}
	})
}

func TestCareerStatisticsArguments(t *testing.T) {
	checkNameArguments(t, careerStatistics, "sections", commander.MaxNamedSections, statetools.CareerStatisticsRefusals, map[string]string{
		"blankName": "A name of sections is empty or only spaces. Give each section by the game's name for it, such as Exploration, or leave sections out for every section.",
		"longName":  "A name of sections has more than 100 characters, the most a name may have. Give each section by the game's name for it, such as Exploration.",
	}, func() *fakeTracker { return &fakeTracker{statistics: statsView(madeUpStatistics()...)} })
}

// figureNames finds what is written as the game writes the name of a figure
// or a section: capitalised words joined by underscores.
var figureNames = regexp.MustCompile(`[A-Z][A-Za-z]*(_[A-Za-z]+)+`)

// TestCareerStatisticsTexts checks each statement the texts of
// career_statistics must make, that one sentence alone names a figure, and
// that the tool is read-only and local.
func TestCareerStatisticsTexts(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{statistics: statsView(madeUpStatistics()...)})
	tool := listedTool(t, cs, careerStatistics)
	for name, wants := range map[string][]string{
		"as_of_the_last_login": {
			"The game writes them at each login, so every figure is as of statistics_as_of, the time of its last such line, and nothing the player did since is in any of them",
			"going to the main menu and back into the game is a login, which writes them again",
			"They are totals and records as of that login",
		},
		"not_owed_or_held_now": {
			"those of crime are not what the player owes now, nor those of the bank what they hold now",
			"fines_and_bounties reports the fines and bounties the journal recorded, and commander_status gives the credits",
		},
		"no_list_kept": {
			"Each section and each figure has the game's own name, and each value is the number the game wrote, with no unit",
			"the server keeps no list of them, so one a game update adds is shown too",
		},
		"names_and_bounds": {
			fmt.Sprintf("sections keeps the sections named, up to %d, matched ignoring case, extra spaces and whether a space or an underscore joins the words", commander.MaxNamedSections),
			"sections_not_found lists each name the line has no section of, and section_names then gives the sections to choose from",
			fmt.Sprintf("An answer holds at most %d sections and %d figures and counts what it leaves out; name sections to see the rest", commander.MaxStatisticsSections, commander.MaxStatisticsFigures),
		},
	} {
		t.Run(name, func(t *testing.T) {
			for _, want := range wants {
				if !strings.Contains(tool.Description, want) {
					t.Errorf("the description does not say %q", want)
				}
			}
		})
	}

	t.Run("merc_coin_figure", func(t *testing.T) {
		const want = "MercCoins_Current is by its name the player's Merc Coin at that login; the game writes it, and Frontier does not document it. "
		if statetools.MercCoinFigureSentence != want {
			t.Errorf("mercCoinFigureSentence = %q, want %q", statetools.MercCoinFigureSentence, want)
		}
		if n := strings.Count(tool.Description, want); n != 1 {
			t.Errorf("the description holds the sentence %d times, want once", n)
		}
	})

	t.Run("names_no_other_figure", func(t *testing.T) {
		texts := listedTexts(t, tool)
		texts[0] = strings.Replace(texts[0], statetools.MercCoinFigureSentence, "", 1)
		for _, k := range []commander.Known{commander.NotInJournals, commander.NotWrittenYet} {
			_, got := statsAnswer(t, statsNotKnown(k), map[string]any{})
			texts = append(texts, fmt.Sprint(got["not_known"]))
		}
		for _, text := range statetools.CareerStatisticsRefusals {
			texts = append(texts, text)
		}
		for _, text := range texts {
			if found := figureNames.FindAllString(text, -1); len(found) != 0 {
				t.Errorf("a text names %v: %q", found, text)
			}
			if strings.Contains(strings.ToLower(text), "notoriety") {
				t.Errorf("a text names a notoriety: %q", text)
			}
		}
		if !figureNames.MatchString(statetools.MercCoinFigureSentence) {
			t.Error("the pattern does not find the figure the one sentence names")
		}
	})

	t.Run("schema_texts", func(t *testing.T) {
		for _, c := range []struct {
			schema any
			path   []string
			wants  []string
		}{
			{tool.InputSchema, []string{"sections"}, []string{"by the game's name for it, such as Exploration", "Every section when absent"}},
			{tool.OutputSchema, []string{"statistics_as_of"}, []string{"The game writes the statistics at each login", "nothing the player did since is in them", "Absent when the statistics are not known"}},
			{tool.OutputSchema, []string{"statistics"}, []string{"in order of name", "none of the sections asked for", "when the statistics are not known"}},
			{tool.OutputSchema, []string{"statistics", "[]", "section"}, []string{"as the game names it"}},
			{tool.OutputSchema, []string{"statistics", "[]", "figures"}, []string{"by the game's own name, with the number the game wrote and no unit", "An empty object when the section has none"}},
			{tool.OutputSchema, []string{"statistics", "[]", "not_shown"}, []string{
				"a value that is no number", "a number too large to pass on unaltered", "whose name is blank or too long",
				"the figures past the most one answer holds", "Present only above 0",
			}},
			{tool.OutputSchema, []string{"sections_left_out"}, []string{"than one answer holds", "Present only above 0"}},
			{tool.OutputSchema, []string{"values_outside_sections"}, []string{"a value that is no object", "a section whose name is blank or too long", "Present only above 0"}},
			{tool.OutputSchema, []string{"sections_not_found"}, []string{"each name the line has no section of, as typed", "Empty when every name was found"}},
			{tool.OutputSchema, []string{"section_names"}, []string{"to choose from", "Given only when sections_not_found is not empty"}},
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
		for _, want := range []string{"journal files on this PC, and changes nothing", "calls no outside service"} {
			if !strings.Contains(tool.Description, want) {
				t.Errorf("the description does not say %q", want)
			}
		}
	})
}

// schemaOfCareerStatistics checks that the most names of sections is
// commander's, that figures is an object of numbers, and that the schema
// refuses what it limits before the tracker is asked.
func schemaOfCareerStatistics(t *testing.T) {
	fake := &fakeTracker{statistics: statsView(madeUpStatistics()...)}
	cs, _ := connect(t, fake)
	tool := listedTool(t, cs, careerStatistics)
	props := viewOf(t, tool.InputSchema).Properties
	sections := props["sections"]
	if sections.MaxItems == nil || *sections.MaxItems != commander.MaxNamedSections {
		t.Errorf("sections maxItems = %v, want %d", sections.MaxItems, commander.MaxNamedSections)
	}
	if sections.Items == nil || sections.Items.Type != "string" {
		t.Errorf("sections items = %+v, want strings", sections.Items)
	}
	if len(props) != 1 {
		t.Errorf("the schema has %d properties, want sections alone", len(props))
	}
	b, err := json.Marshal(tool.OutputSchema)
	if err != nil {
		t.Fatalf("marshal schema: %v", err)
	}
	if want := `"additionalProperties":{"type":"number"}`; !strings.Contains(string(b), want) {
		t.Errorf("the output schema does not hold %s for figures: %s", want, b)
	}
	refusedUnasked(t, cs, fake, careerStatistics, []map[string]any{
		sectionsNamed(exampleNames(commander.MaxNamedSections + 1)...), {"sections": "Exploration"}, {"limit": 5},
	})
}

// careerStatisticsDescriptionRules checks what career_statistics' description
// must say. TestCareerStatisticsTexts holds each statement in full.
func careerStatisticsDescriptionRules(t *testing.T) {
	descriptionRules(t, &fakeTracker{statistics: statsView(madeUpStatistics()...)}, careerStatistics,
		"Reports the player's career statistics in Elite Dangerous",
		"the lifetime figures the game itself keeps, section by section", "how far from the start they have been", // what it reports
		"journal files on this pc", "changes nothing", "calls no outside service", // what it reads
		"at each login", "statistics_as_of", "not what the player owes now", "keeps no list of them",
		"sections_not_found", "section_names",
		"as_of is the time of the newest journal line",
	)
}

// largestCareerStatistics is an answer with every list at its bound: the most
// sections and figures with more past each, every name as long as the reader
// keeps one and every figure as wide as a number is written, every count, the
// most names not found with the sections to choose from, and every warning.
func largestCareerStatistics(t *testing.T) {
	const bits = 6 // enough letters whose case tells the sections apart
	base := longText(commander.MaxStatisticsNameBytes)
	var sections []commander.StatisticsSection
	for i := range commander.MaxStatisticsSections + 2 {
		// One name typed keeps every section, since they differ in case alone.
		name := []byte(base)
		for b := range bits {
			if i>>b&1 == 1 {
				name[b] = 'w'
			}
		}
		s := commander.StatisticsSection{Name: string(name), NotShown: 1 << 60}
		for j := range commander.MaxStatisticsFigures/commander.MaxStatisticsSections + 1 {
			s.Figures = append(s.Figures, commander.StatisticsFigure{
				Name: longText(commander.MaxStatisticsNameBytes-2) + fmt.Sprintf("%02d", j), Value: -1.2345678901234567e-300,
			})
		}
		sections = append(sections, s)
	}
	v := statsView(sections...)
	v.Statistics.ValuesOutside = math.MaxInt64
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	names := []string{base}
	for i := range commander.MaxNamedSections - 1 {
		names = append(names, longText(statetools.MaxNameRunes-2)+fmt.Sprintf("%02d", i))
	}
	text, got := statsAnswer(t, v, sectionsNamed(names...))
	rows, figures := rowsOf(t, got, "statistics"), 0
	for _, r := range rows {
		figures += len(r["figures"].(map[string]any))
	}
	if len(rows) != commander.MaxStatisticsSections || figures != commander.MaxStatisticsFigures {
		t.Fatalf("the answer has %d sections and %d figures, want %d and %d", len(rows), figures, commander.MaxStatisticsSections, commander.MaxStatisticsFigures)
	}
	for _, r := range rows {
		if r["not_shown"] == nil {
			t.Fatalf("a section lacks not_shown, so the answer is not the largest: %v", r["section"])
		}
	}
	if n, m := len(got["sections_not_found"].([]any)), len(got["section_names"].([]any)); n != commander.MaxNamedSections-1 || m != commander.MaxStatisticsSections {
		t.Fatalf("%d names not found and %d section names, want %d and %d", n, m, commander.MaxNamedSections-1, commander.MaxStatisticsSections)
	}
	if got["sections_left_out"] != 2.0 || got["values_outside_sections"] == nil || len(warningsOf(t, got)) != len(largestWarnings()) {
		t.Fatalf("the answer lacks a count or a warning, so it is not the largest")
	}
	fitsBudget(t, text)
}

// careerStatisticsFields are the property paths career_statistics may answer
// with, but for the names of figures, which are the game's.
var careerStatisticsFields = append([]string{
	"statistics_as_of", "statistics", "statistics[]", "statistics[].section", "statistics[].figures", "statistics[].not_shown",
	"sections_left_out", "values_outside_sections", "sections_not_found", "sections_not_found[]", "section_names", "section_names[]",
}, envelopeFields...)

// onlyListedCareerStatistics fills a view with a marker in every text it can
// hold, and checks that the answer holds only career_statistics' fields, each
// marker only where its field goes, and a figure's name as a key of figures
// alone.
func onlyListedCareerStatistics(t *testing.T) {
	var sections []commander.StatisticsSection
	for range commander.MaxStatisticsSections + 1 {
		sections = append(sections, section("M-section", 9101, "M-figure", 9102.0))
	}
	v := statsView(sections...)
	v.Statistics.ValuesOutside = 9103
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	requireEveryStringMarked(t, reflect.ValueOf(v.Statistics), "Statistics")

	// Asked with no name, a section's name is in its row alone.
	fields := append([]string{"statistics[].figures.M-figure"}, careerStatisticsFields...)
	text, got := statsAnswer(t, v, map[string]any{})
	onlyListed(t, text, got, fields, map[string]string{"M-section": "statistics[].section"})
	reached := leaves(got, "")
	// Asked for a name the line lacks, it is among those to choose from alone.
	text, got = statsAnswer(t, v, sectionsNamed("M-noname"))
	onlyListed(t, text, got, fields, map[string]string{"M-section": "section_names[]", "M-noname": "sections_not_found[]"})
	for path, value := range leaves(got, "") {
		reached[path] = value
	}

	for _, path := range fields {
		if _, ok := reached[path]; !ok && !slices.Contains(envelopeFields, path) {
			t.Errorf("no answer has %s: the test no longer reaches every field", path)
		}
	}
	for path, want := range map[string]float64{"statistics[].not_shown": 9101, "statistics[].figures.M-figure": 9102, "values_outside_sections": 9103, "sections_left_out": 1} {
		if reached[path] != want {
			t.Errorf("%s = %v, want %v", path, reached[path], want)
		}
	}
}
