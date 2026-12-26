package journaltest

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestStatisticsBuilderWritesWhatItIsGiven checks that the Statistics builder
// writes its default sections when given none, and otherwise the sections,
// the figures and the keys outside them as given and in the order given: a
// value of a type the game never writes, an empty name, a name written twice
// and the very digits of a number among them.
func TestStatisticsBuilderWritesWhatItIsGiven(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		line := Statistics{}.Line()
		hasKeys(t, decodeLine(t, line), map[string]any{
			"timestamp": "2026-12-01T12:00:00Z", "event": "Statistics",
			"Bank_Account": map[string]any{"Current_Wealth": 123456789, "Insurance_Claims": 2, "MercCoins_Current": 40},
			"Crime":        map[string]any{"Fines": 3, "Total_Fines": 1500},
			"Exploration":  map[string]any{"Systems_Visited": 12, "Greatest_Distance_From_Start": 1234.567891},
		})
		keysInOrder(t, line, "timestamp", "event", "Bank_Account", "Crime", "Exploration", "Unread_Text", "Unread_Nested")
	})
	t.Run("as_given", func(t *testing.T) {
		line := Statistics{At: DefaultTime.AddDate(0, 0, 1), Sections: []StatisticsSection{
			{Name: "Made_Up", Figures: []KeyValue{{"b", json.Number("1.50")}, {"a", "text"}, {"b", []int{1}}, {"", nil}}},
			{Name: ""},
			{Name: "Aardvarks", Figures: []KeyValue{{"n", json.Number("9007199254740993")}}},
		}, Outside: []KeyValue{{"Loose", 7}}}.Line()
		want := `{ "timestamp":"2026-12-02T12:00:00Z", "event":"Statistics", "Made_Up":{ "b":1.50, "a":"text", "b":[1], "":null }, ` +
			`"":{  }, "Aardvarks":{ "n":9007199254740993 }, "Loose":7, "Unread_Text":`
		if !strings.HasPrefix(line, want) {
			t.Errorf("the line is\n%s\nwant it to start\n%s", line, want)
		}
		decodeLine(t, line) // fails on a line that is not JSON
	})
	t.Run("no_section_and_keys_left_out", func(t *testing.T) {
		if got, want := (Statistics{Sections: []StatisticsSection{}, Omit: []string{"timestamp", "Unread_Text", "Unread_Nested"}}).Line(),
			`{ "event":"Statistics" }`; got != want {
			t.Errorf("the line is %s, want %s", got, want)
		}
		hasKeys(t, decodeLine(t, Statistics{Omit: []string{"Crime"}}.Line()), nil, "Crime")
	})
	t.Run("the_default_is_new_each_time", func(t *testing.T) {
		d := DefaultStatistics()
		d[0].Name, d[1].Figures[0].Value = "Changed", 99
		if again := DefaultStatistics(); again[0].Name != "Bank_Account" || again[1].Figures[0].Value != 3 {
			t.Errorf("changing the default changed the next: %+v", again)
		}
	})
}
