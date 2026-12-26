package livecheck

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestLiveStatisticsLogic checks the check of the Statistics line on folders
// built by hand and on what a decoder with a fault would give. The matching
// folder holds two files: the builder's own three sections; and a section and
// a figure never seen, numbers in every form JSON has and at both ends of the
// range, an empty section, values that are no number, numbers out of range,
// names blank and at and past the bound, one name written twice, values
// outside a section, and a line with no section. Every section, figure and
// value but the builder's is made up.
//
// The two keys every builder writes and no reader knows count on each line:
// Unread_Text is one value outside a section, and Unread_Nested a section
// with no figure and two values that are none.
func TestLiveStatisticsLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	later := at.Add(24 * time.Hour)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	number := func(digits string) json.Number { return json.Number(digits) }

	login := func(at time.Time) []string {
		return []string{
			journaltest.Fileheader{At: at}.Line(),
			journaltest.Commander{At: at}.Line(),
			journaltest.LoadGame{At: at}.Line(),
		}
	}
	everyRule := journaltest.Statistics{
		At: later,
		Sections: []journaltest.StatisticsSection{
			{Name: "Made_Up_Section", Figures: []journaltest.KeyValue{
				{Key: "Never_Seen", Value: number("987654321")},
				{Key: "Trailing_Zero", Value: number("1.50")},
				{Key: "With_Exponent", Value: number("12.5E+2")},
				{Key: "Small", Value: number("1e-7")},
				{Key: "Below_Zero", Value: number("-0.25")},
				{Key: "Zero", Value: number("-0.0")},
				{Key: "Largest", Value: number("9007199254740991")},
				{Key: "Smallest", Value: number("-9007199254740991")},
				{Key: strings.Repeat("a", 80), Value: 1},
				// Values that are no figure: ten.
				{Key: "Too_Large", Value: number("9007199254740992")},
				{Key: "Too_Small", Value: number("-9007199254740992")},
				{Key: "Just_Too_Large", Value: number("9007199254740991.1")},
				{Key: "Text", Value: "5"},
				{Key: "Flag", Value: true},
				{Key: "Null", Value: nil},
				{Key: "List", Value: []int{1, 2, 3}},
				{Key: "Nested", Value: map[string]int{"One": 1, "Two": 2}},
				{Key: "  ", Value: 2},
				{Key: strings.Repeat("b", 81), Value: 3},
			}},
			{Name: "Made_Up_Empty"},
			{Name: "Made_Up_Twice", Figures: []journaltest.KeyValue{{Key: "One", Value: 1}, {Key: "One", Value: 2}}},
			{Name: strings.Repeat("c", 80), Figures: []journaltest.KeyValue{{Key: "One", Value: 1}}},
			// Sections whose names are not kept: two values outside.
			{Name: "", Figures: []journaltest.KeyValue{{Key: "One", Value: 1}}},
			{Name: strings.Repeat("d", 81), Figures: []journaltest.KeyValue{{Key: "One", Value: 1}}},
		},
		// Four more values outside.
		Outside: []journaltest.KeyValue{
			{Key: "Made_Up_Number", Value: 7}, {Key: "Made_Up_List", Value: []int{1}},
			{Key: "Made_Up_Null", Value: nil}, {Key: "Made_Up_Flag", Value: false},
		},
	}.Line()
	noSection := journaltest.Statistics{
		At: later.Add(time.Hour), Sections: []journaltest.StatisticsSection{}, Omit: []string{"Unread_Text", "Unread_Nested"},
	}.Line()

	// folder builds the two files, the older with the extra lines at its end.
	folder := func(t *testing.T, extra ...string) string {
		t.Helper()
		f := journaltest.New(t)
		f.Journal(journaltest.Name(at, 1), append(append(login(at), journaltest.Statistics{At: sec(50)}.Line()), extra...)...)
		f.Journal(journaltest.Name(later, 1), append(login(later), everyRule, noSection)...)
		return f.Dir()
	}
	check := func(t *testing.T, dir string) statisticsCount {
		t.Helper()
		got, err := checkStatisticsFolder(t.Context(), dir)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	// The builder's line: 3 sections of 3, 2 and 2 figures, with its unread
	// keys; then the line of every rule; then the line with nothing.
	totals := statisticsTotals{
		Lines:      3,
		Sections:   (3 + 1) + (4 + 1) + 0,
		Figures:    7 + (9 + 1 + 1),
		NotFigures: 2 + (10 + 2),
		Outside:    1 + (2 + 4 + 1),
	}
	matching := statisticsCount{Got: totals, Raw: totals}

	// failsOn checks that a count fails on exactly the figures named.
	failsOn := func(t *testing.T, c statisticsCount, figures ...string) {
		t.Helper()
		f := c.failures()
		if len(f) != len(figures) {
			t.Fatalf("failures = %q, want one for each of %q", f, figures)
		}
		for i, figure := range figures {
			if !strings.HasPrefix(f[i], figure+":") {
				t.Errorf("failure %d = %q, want one of %s", i, f[i], figure)
			}
		}
	}

	t.Run("matching", func(t *testing.T) {
		got := check(t, folder(t))
		if got != matching {
			t.Errorf("checkStatisticsFolder = %+v, want %+v", got, matching)
		}
		failsOn(t, got)
	})

	t.Run("no_statistics_line_passes", func(t *testing.T) {
		f := journaltest.New(t)
		f.Journal(journaltest.Name(at, 1), login(at)...)
		got := check(t, f.Dir())
		if got != (statisticsCount{}) {
			t.Errorf("checkStatisticsFolder = %+v, want no count", got)
		}
		failsOn(t, got)
	})

	t.Run("a_dropped_line_fails", func(t *testing.T) {
		// A line with no time, which the reader drops.
		got := check(t, folder(t, journaltest.Statistics{At: sec(60), Omit: []string{"timestamp"}}.Line()))
		want := matching
		want.Raw.Lines += 1
		want.Raw.Sections += 4
		want.Raw.Figures += 7
		want.Raw.NotFigures += 2
		want.Raw.Outside += 1
		if got != want {
			t.Errorf("checkStatisticsFolder = %+v, want %+v", got, want)
		}
		failsOn(t, got, "lines", "sections", "figures", "not_figures", "outside")
	})

	t.Run("a_decimal_a_float64_cannot_hold_fails", func(t *testing.T) {
		// More digits than a float64 holds: the reader gives the nearest it
		// can, which is another number.
		got := check(t, folder(t, journaltest.Statistics{At: sec(60), Sections: []journaltest.StatisticsSection{
			{Name: "Made_Up", Figures: []journaltest.KeyValue{{Key: "Long", Value: number("0.12345678901234567891")}}},
		}}.Line()))
		if got.ValuesChanged != 1 || got.Got != got.Raw {
			t.Errorf("checkStatisticsFolder = %+v, want one value changed and every pair equal", got)
		}
		failsOn(t, got, "values_changed")
	})

	// What a decoder with a fault would give of the matching folder: its
	// batches, changed by hand, judged against its raw lines.
	for _, tc := range []struct {
		name string
		// change returns what the fault gives in place of the event of the
		// builder's own line.
		change func(e commander.StatisticsListed) []commander.Event
		want   []string
	}{
		{"a_line_not_read_fails", func(commander.StatisticsListed) []commander.Event {
			return nil
		}, []string{"lines", "sections", "figures", "not_figures", "outside"}},
		{"a_section_left_out_fails", func(e commander.StatisticsListed) []commander.Event {
			e.Sections = e.Sections[1:]
			return []commander.Event{e}
		}, []string{"sections", "figures"}},
		{"a_figure_left_out_fails", func(e commander.StatisticsListed) []commander.Event {
			e.Sections[0].Figures = e.Sections[0].Figures[1:]
			return []commander.Event{e}
		}, []string{"figures"}},
		{"a_value_not_counted_fails", func(e commander.StatisticsListed) []commander.Event {
			e.Sections[len(e.Sections)-1].NotShown--
			return []commander.Event{e}
		}, []string{"not_figures"}},
		{"a_value_outside_not_counted_fails", func(e commander.StatisticsListed) []commander.Event {
			e.ValuesOutside = 0
			return []commander.Event{e}
		}, []string{"outside"}},
		{"a_changed_number_fails", func(e commander.StatisticsListed) []commander.Event {
			e.Sections[0].Figures[0].Value++
			return []commander.Event{e}
		}, []string{"values_changed"}},
		{"a_changed_name_fails", func(e commander.StatisticsListed) []commander.Event {
			e.Sections[0].Figures[0].Name += "_"
			return []commander.Event{e}
		}, []string{"values_changed"}},
		{"another_lines_figures_fail", func(e commander.StatisticsListed) []commander.Event {
			e.At = later // the time of the line of every rule
			return []commander.Event{e}
		}, []string{"values_changed"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := folder(t)
			batches, err := readFolder(t.Context(), dir)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := readRawStatistics(dir)
			if err != nil {
				t.Fatal(err)
			}
			changed := 0
			events := batches[0].Events
			for i, e := range events {
				if line, ok := e.(commander.StatisticsListed); ok {
					batches[0].Events = slices.Concat(events[:i], tc.change(line), events[i+1:])
					changed++
				}
			}
			if changed != 1 {
				t.Fatalf("the older file gave %d statistics events, want 1", changed)
			}
			failsOn(t, judgeStatistics(batches, raw), tc.want...)
		})
	}

	t.Run("exact_decimals", func(t *testing.T) {
		for _, same := range [][]string{
			{"0", "-0", "0.000", "0e9", "-0E-9"},
			{"1500", "1500.0", "1.5e3", "1.5E+3", "15e2", "150000e-2"},
			{"-0.00025", "-2.5e-4", "-25E-5"},
		} {
			for _, text := range same[1:] {
				if a, b := decimalOf(same[0]), decimalOf(text); a != b {
					t.Errorf("%s = %+v and %s = %+v, want one number", same[0], a, text, b)
				}
			}
		}
		for _, two := range [][2]string{{"1", "-1"}, {"1", "10"}, {"0.1", "0.10000000000000000001"}, {"9007199254740993", "9007199254740992"}} {
			if decimalOf(two[0]) == decimalOf(two[1]) {
				t.Errorf("%s and %s are read as one number", two[0], two[1])
			}
		}
		limit := decimalOf(statisticsLimit)
		for text, want := range map[string]bool{
			"0": true, "1e-99999999999999999999": true, "-9007199254740991.0": true, "9.007199254740991e15": true,
			"9007199254740991.0000000000000000001": false, "9007199254740992": false, "-1e16": false, "1e99999999999999999999": false,
		} {
			if got := decimalOf(text).within(limit); got != want {
				t.Errorf("%s within the limit = %t, want %t", text, got, want)
			}
		}
	})

	t.Run("count_line", func(t *testing.T) {
		c := statisticsCount{
			Got:           statisticsTotals{Lines: 1, Sections: 3, Figures: 5, NotFigures: 7, Outside: 9},
			Raw:           statisticsTotals{Lines: 2, Sections: 4, Figures: 6, NotFigures: 8, Outside: 10},
			ValuesChanged: 11,
		}
		want := "live statistics: lines=1 raw_lines=2 sections=3 raw_sections=4 figures=5 raw_figures=6 not_figures=7 raw_not_figures=8 outside=9 raw_outside=10 values_changed=11"
		if got := c.String(); got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
	})
}
