package app

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// careerTool is the tool these tests ask.
const careerTool = "career_statistics"

// TestCareerStatisticsThroughTheReader checks career_statistics end to end,
// through the real reader and commander on a fixed clock and on both protocol
// paths: every figure is in the answer with the digits the game wrote; a
// section and a figure of names the server has never seen are given as any
// other; a login cut off before its statistics line gives those of the login
// before, with their own time; and no section, no figure and no name typed
// reaches the log, which holds counts only.
func TestCareerStatisticsThroughTheReader(t *testing.T) {
	older := time.Date(2026, 12, 9, 19, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 12, 11, 18, 0, 0, 0, time.UTC)
	asked := newer.Add(time.Hour)

	// login returns the lines of a login that starts at base, with the
	// statistics line given, and without one when it is "".
	login := func(base time.Time, statistics string) []string {
		lines := []string{
			journaltest.Fileheader{At: base}.Line(),
			journaltest.Commander{At: base.Add(5 * time.Second)}.Line(),
			journaltest.LoadGame{At: base.Add(5 * time.Second)}.Line(),
			journaltest.Location{At: base.Add(10 * time.Second)}.Line(),
		}
		if statistics != "" {
			lines = append(lines, statistics)
		}
		return append(lines, journaltest.Missions{At: base.Add(15 * time.Second)}.Line())
	}
	statistics := func(base time.Time, sections ...journaltest.StatisticsSection) string {
		return journaltest.Statistics{At: base.Add(12 * time.Second), Sections: sections}.Line()
	}

	t.Run("numbers_unchanged", func(t *testing.T) {
		// The digits as the game writes them, looked for in the raw text of
		// the answer: a decoded value would hide a number written in another
		// form.
		figures := []journaltest.KeyValue{
			{Key: "Example_Whole", Value: json.Number("123456789")},
			{Key: "Example_Long_Whole", Value: json.Number("100000000000000")},
			{Key: "Example_Decimal", Value: json.Number("1234.567891")},
			{Key: "Example_Twelve_Places", Value: json.Number("0.123456789012")},
			{Key: "Example_Below_Zero", Value: json.Number("-42")},
			{Key: "Example_Zero", Value: json.Number("0")},
		}
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(newer, 1),
				login(newer, statistics(newer, journaltest.StatisticsSection{Name: "Example_Numbers", Figures: figures}))...)
			cs, _ := connectToJournals(t, f.Dir(), asked, p)
			text, _ := mcptest.Answer(t, callTool(t, cs, careerTool, map[string]any{"sections": []string{"example numbers"}}))
			for _, figure := range figures {
				written := `"` + figure.Key + `":` + figure.Value.(json.Number).String()
				if !strings.Contains(text, written+",") && !strings.Contains(text, written+"}") {
					t.Errorf("the answer lacks %s: %s", written, text)
				}
			}
		})
	})

	t.Run("a_section_an_update_adds", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			f := journaltest.New(t)
			sections := append(journaltest.DefaultStatistics(), journaltest.StatisticsSection{
				Name: "Made_Up_By_An_Update", Figures: []journaltest.KeyValue{{Key: "Made_Up_Figure", Value: 5}},
			})
			f.Journal(journaltest.Name(newer, 1), login(newer, statistics(newer, sections...))...)
			cs, _ := connectToJournals(t, f.Dir(), asked, p)

			text, got := mcptest.Answer(t, callTool(t, cs, careerTool, map[string]any{}))
			var names []any
			for _, row := range crimeList(t, got, "statistics", text) {
				names = append(names, row["section"])
			}
			// The last is the object that ends every line journaltest builds.
			if want := []any{"Bank_Account", "Crime", "Exploration", "Made_Up_By_An_Update", "Unread_Nested"}; !reflect.DeepEqual(names, want) {
				t.Errorf("the sections are %v, want %v: %s", names, want, text)
			}

			text, got = mcptest.Answer(t, callTool(t, cs, careerTool, map[string]any{"sections": []string{"made up by an update"}}))
			rows := crimeList(t, got, "statistics", text)
			if len(rows) != 1 || !reflect.DeepEqual(rows[0]["figures"], map[string]any{"Made_Up_Figure": 5.0}) {
				t.Errorf("the statistics are %v, want the made-up section with its figure: %s", rows, text)
			}
		})
	})

	t.Run("a_login_cut_off_before_its_line", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(older, 1), login(older, statistics(older, journaltest.DefaultStatistics()...))...)
			f.Journal(journaltest.Name(newer, 1), login(newer, "")...)
			cs, _ := connectToJournals(t, f.Dir(), asked, p)
			text, got := mcptest.Answer(t, callTool(t, cs, careerTool, map[string]any{"sections": []string{"Bank_Account"}}))
			fieldsAre(t, "the answer", got, text, map[string]any{
				"statistics_as_of": "2026-12-09T19:00:12Z", "as_of": "2026-12-11T18:00:15Z",
			})
			rows := crimeList(t, got, "statistics", text)
			if len(rows) != 1 {
				t.Fatalf("%d sections, want the older login's bank account: %s", len(rows), text)
			}
			figures, _ := rows[0]["figures"].(map[string]any)
			fieldsAre(t, "the bank account", figures, text, map[string]any{"Current_Wealth": 123456789.0, "MercCoins_Current": 40.0})
			if why := notKnownWhy(got, "statistics"); why != nil {
				t.Errorf("not_known lists the statistics, %v: %s", why, text)
			}
		})
	})

	t.Run("no_journal_value_in_the_log", func(t *testing.T) {
		const marker = "MARKER"
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(newer, 1), login(newer, statistics(newer,
				journaltest.StatisticsSection{Name: marker + "_Section", Figures: []journaltest.KeyValue{{Key: marker + "_Figure", Value: 918273645}}},
				journaltest.StatisticsSection{Name: marker + "_Other", Figures: []journaltest.KeyValue{{Key: marker + "_Text", Value: marker + " text"}}},
			))...)
			cs, logs := connectToJournals(t, f.Dir(), asked, p)
			text, got := mcptest.Answer(t, callTool(t, cs, careerTool, map[string]any{
				"sections": []string{marker + " section", marker + " other", marker + " Typed Name"},
			}))
			rows := crimeList(t, got, "statistics", text)
			if len(rows) != 2 {
				t.Fatalf("%d sections, want the two marked ones: %s", len(rows), text)
			}
			fieldsAre(t, "the section with a text", rows[0], text, map[string]any{"section": marker + "_Other", "not_shown": 1.0})
			if want := map[string]any{marker + "_Figure": 918273645.0}; !reflect.DeepEqual(rows[1]["figures"], want) {
				t.Errorf("the figures are %v, want %v: %s", rows[1]["figures"], want, text)
			}
			if want := []any{marker + " Typed Name"}; !reflect.DeepEqual(got["sections_not_found"], want) {
				t.Errorf("sections_not_found is %v, want %v: %s", got["sections_not_found"], want, text)
			}
			checkReadCounts(t, oneToolCall(t, logs))
			for _, value := range []string{marker, "918273645"} {
				if strings.Contains(strings.ToUpper(logs.String()), value) {
					t.Errorf("the log holds a value of the journal or a name typed:\n%s", logs.String())
				}
			}
		})
	})
}
