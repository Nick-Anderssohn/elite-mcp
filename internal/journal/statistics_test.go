package journal

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestDecodeStatistics checks that a Statistics line decodes to one event
// with every section and figure it holds, under the game's own names and as
// the numbers the game wrote, and that whatever cannot be passed on is
// counted and drops nothing else.
func TestDecodeStatistics(t *testing.T) {
	at := clock(2026, 12, 1, 18, 0)
	quiet := []string{"Unread_Text", "Unread_Nested"}
	type kv = journaltest.KeyValue
	type section = journaltest.StatisticsSection
	fig := func(name string, v float64) commander.StatisticsFigure {
		return commander.StatisticsFigure{Name: name, Value: v}
	}
	decode := func(t *testing.T, line string) commander.StatisticsListed {
		t.Helper()
		e, ok := decodeOne(t, line).(commander.StatisticsListed)
		if !ok {
			t.Fatalf("not a StatisticsListed: %s", line)
		}
		if e.At != at {
			t.Errorf("the time is %v, want %v", e.At, at)
		}
		return e
	}
	// check decodes a line of sections and keys outside them, with no Unread
	// key, and compares the whole event.
	check := func(t *testing.T, sections []section, outside []kv, want []commander.StatisticsSection, wantOutside int) {
		t.Helper()
		line := journaltest.Statistics{At: at, Sections: sections, Outside: outside, Omit: quiet}.Line()
		wanted := commander.StatisticsListed{Stamp: commander.Stamp{At: at}, Sections: want, ValuesOutside: wantOutside}
		if got := decode(t, line); !reflect.DeepEqual(got, wanted) {
			t.Errorf("decoded\n%+v\nwant\n%+v\nfrom %s", got, wanted, line)
		}
	}
	// one is a line of one section, Crime, with the figures given.
	one := func(t *testing.T, figures []kv, want []commander.StatisticsFigure, notShown int) {
		t.Helper()
		check(t, []section{{Name: "Crime", Figures: figures}}, nil,
			[]commander.StatisticsSection{{Name: "Crime", Figures: want, NotShown: notShown}}, 0)
	}

	t.Run("sections_and_figures", func(t *testing.T) {
		// The builder's default line, with its Unread keys, which this line's
		// rule reads: a text outside any section, and an object with a list
		// and a flag.
		got := decode(t, journaltest.Statistics{At: at}.Line())
		want := commander.StatisticsListed{Stamp: commander.Stamp{At: at}, ValuesOutside: 1, Sections: []commander.StatisticsSection{
			{Name: "Bank_Account", Figures: []commander.StatisticsFigure{fig("Current_Wealth", 123456789), fig("Insurance_Claims", 2), fig("MercCoins_Current", 40)}},
			{Name: "Crime", Figures: []commander.StatisticsFigure{fig("Fines", 3), fig("Total_Fines", 1500)}},
			{Name: "Exploration", Figures: []commander.StatisticsFigure{fig("Greatest_Distance_From_Start", 1234.567891), fig("Systems_Visited", 12)}},
			{Name: "Unread_Nested", NotShown: 2},
		}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("decoded\n%+v\nwant\n%+v", got, want)
		}
	})
	t.Run("a_section_and_a_figure_never_seen", func(t *testing.T) {
		check(t, []section{
			{Name: "Made_Up_Pastime", Figures: []kv{{Key: "Made_Up_Total", Value: 7}}},
			{Name: "Crime", Figures: []kv{{Key: "Notoriety", Value: 3}, {Key: "Made up, with words", Value: 1}}},
			// A name that differs from the line's own keys in case alone is a
			// section like any other.
			{Name: "Timestamp", Figures: []kv{{Key: "event", Value: 5}}},
		}, nil, []commander.StatisticsSection{
			{Name: "Crime", Figures: []commander.StatisticsFigure{fig("Made up, with words", 1), fig("Notoriety", 3)}},
			{Name: "Made_Up_Pastime", Figures: []commander.StatisticsFigure{fig("Made_Up_Total", 7)}},
			{Name: "Timestamp", Figures: []commander.StatisticsFigure{fig("event", 5)}},
		}, 0)
	})
	t.Run("whole_numbers_and_decimals_unchanged", func(t *testing.T) {
		for _, digits := range []string{
			"0", "1", "-1", "123456789", "-123456789012345", "9007199254740991", "-9007199254740991",
			"3.25", "0.123456789012", "1234567890.12345", "-0.000001",
		} {
			got := decode(t, journaltest.Statistics{At: at, Omit: quiet,
				Sections: []section{{Name: "Crime", Figures: []kv{{Key: "Made_Up", Value: json.Number(digits)}}}}}.Line())
			if len(got.Sections) != 1 || len(got.Sections[0].Figures) != 1 {
				t.Errorf("%s: %+v, want the one figure", digits, got.Sections)
				continue
			}
			if text, _ := json.Marshal(got.Sections[0].Figures[0].Value); string(text) != digits {
				t.Errorf("%s reads back as %s", digits, text)
			}
		}
		// Only the form of a number can change.
		one(t, []kv{{Key: "a", Value: json.Number("1.50")}, {Key: "b", Value: json.Number("2e3")}},
			[]commander.StatisticsFigure{fig("a", 1.5), fig("b", 2000)}, 0)
	})
	t.Run("a_number_out_of_range", func(t *testing.T) {
		for _, digits := range []string{
			"9007199254740992", "9007199254740993", "-9007199254740992", "9007199254740991.25", "-9007199254740991.0001",
			"18446744073709551616", "1e300", "1e400", "-1e400",
		} {
			one(t, []kv{{Key: "Made_Up", Value: json.Number(digits)}, {Key: "Fines", Value: 3}}, []commander.StatisticsFigure{fig("Fines", 3)}, 1)
		}
		// The bound itself, in another form.
		one(t, []kv{{Key: "a", Value: json.Number("9007199254740991.0")}, {Key: "b", Value: json.Number("9.007199254740991e15")}},
			[]commander.StatisticsFigure{fig("a", 9007199254740991), fig("b", 9007199254740991)}, 0)
	})
	t.Run("values_that_are_no_number", func(t *testing.T) {
		one(t, []kv{
			{Key: "text", Value: "12"}, {Key: "true", Value: true}, {Key: "false", Value: false}, {Key: "null", Value: nil},
			{Key: "list", Value: []int{1, 2, 3}}, {Key: "object", Value: map[string]int{"a": 1, "b": 2}},
			{Key: "Fines", Value: 3},
		}, []commander.StatisticsFigure{fig("Fines", 3)}, 6)
	})
	t.Run("an_empty_section", func(t *testing.T) {
		check(t, []section{{Name: "Crime"}}, nil, []commander.StatisticsSection{{Name: "Crime"}}, 0)
	})
	t.Run("no_section_at_all", func(t *testing.T) {
		check(t, []section{}, nil, nil, 0)
	})
	t.Run("a_value_outside_a_section", func(t *testing.T) {
		check(t, []section{{Name: "Crime", Figures: []kv{{Key: "Fines", Value: 3}}}},
			[]kv{{Key: "a", Value: 7}, {Key: "b", Value: "text"}, {Key: "c", Value: nil}, {Key: "d", Value: []any{map[string]int{"x": 1}}}, {Key: "e", Value: true}},
			[]commander.StatisticsSection{{Name: "Crime", Figures: []commander.StatisticsFigure{fig("Fines", 3)}}}, 5)
	})
	t.Run("names_blank_or_too_long", func(t *testing.T) {
		longest := strings.Repeat("n", commander.MaxStatisticsNameBytes)
		// The bound is in bytes: 41 letters of two bytes each are past it.
		wide := strings.Repeat("é", commander.MaxStatisticsNameBytes/2+1)
		if commander.MaxStatisticsNameBytes != 80 {
			t.Errorf("a name may have %d bytes, want 80", commander.MaxStatisticsNameBytes)
		}
		one(t, []kv{{Key: "", Value: 1}, {Key: "  ", Value: 2}, {Key: longest + "n", Value: 3}, {Key: wide, Value: "text"}, {Key: longest, Value: 4}},
			[]commander.StatisticsFigure{fig(longest, 4)}, 4)
		figures := []kv{{Key: "Fines", Value: 3}, {Key: "text", Value: "x"}}
		check(t, []section{{Name: "", Figures: figures}, {Name: " \t", Figures: figures}, {Name: longest + "n", Figures: figures}, {Name: wide}, {Name: longest}},
			[]kv{{Key: "   ", Value: 1}}, []commander.StatisticsSection{{Name: longest}}, 5)
	})
	t.Run("a_name_written_twice", func(t *testing.T) {
		one(t, []kv{{Key: "Fines", Value: 3}, {Key: "Fines", Value: 9}, {Key: "text", Value: 1}, {Key: "text", Value: "later"}},
			[]commander.StatisticsFigure{fig("Fines", 9)}, 1)
		check(t, []section{{Name: "Crime", Figures: []kv{{Key: "Fines", Value: 3}}}, {Name: "Crime", Figures: []kv{{Key: "Total_Fines", Value: 5}}}}, nil,
			[]commander.StatisticsSection{{Name: "Crime", Figures: []commander.StatisticsFigure{fig("Total_Fines", 5)}}}, 0)
	})
	t.Run("order_of_names", func(t *testing.T) {
		// Byte by byte: capitals before "_", "_" before small letters.
		check(t, []section{
			{Name: "b", Figures: []kv{{Key: "z", Value: 1}, {Key: "Z", Value: 2}, {Key: "_", Value: 3}, {Key: "10", Value: 4}, {Key: "9", Value: 5}}},
			{Name: "a"}, {Name: "_c"}, {Name: "B"},
		}, nil, []commander.StatisticsSection{
			{Name: "B"}, {Name: "_c"}, {Name: "a"},
			{Name: "b", Figures: []commander.StatisticsFigure{fig("10", 4), fig("9", 5), fig("Z", 2), fig("_", 3), fig("z", 1)}},
		}, 0)
	})
	t.Run("no_time_drops_the_line", func(t *testing.T) {
		for _, line := range []string{
			journaltest.Statistics{Omit: []string{"timestamp"}}.Line(),
			`{ "timestamp":"yesterday", "event":"Statistics", "Crime":{ "Fines":3 } }`,
			`{ "timestamp":null, "event":"Statistics", "Crime":{ "Fines":3 } }`,
			`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Statistics", "Crime":{ "Fines":3 `,
		} {
			if events, known, ok := decodeLine([]byte(line)); !known || ok || events != nil {
				t.Errorf("known=%v ok=%v and %d events, want the line dropped: %s", known, ok, len(events), line)
			}
		}
	})
}
