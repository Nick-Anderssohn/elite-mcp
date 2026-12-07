package journal

import (
	"reflect"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestDecodePowerplayLines checks that each of the four Powerplay lines the
// reader decodes gives its event with the line's time and nothing else, that
// no other key of the line is read, so that even a value of a type the game
// never writes changes nothing, and that a line without a time is dropped.
func TestDecodePowerplayLines(t *testing.T) {
	at := clock(2026, 12, 1, 18, 0)
	stamp := commander.Stamp{At: at}
	cases := []struct {
		name  string
		event string
		line  func(omit ...string) string
		want  commander.Event
	}{
		{"powerplay", "Powerplay", func(omit ...string) string { return journaltest.Powerplay{At: at, Omit: omit}.Line() },
			commander.PowerplaySeen{Stamp: stamp}},
		{"powerplay_join", "PowerplayJoin", func(omit ...string) string { return journaltest.PowerplayJoin{At: at, Omit: omit}.Line() },
			commander.PowerplaySeen{Stamp: stamp}},
		{"powerplay_merits", "PowerplayMerits", func(omit ...string) string { return journaltest.PowerplayMerits{At: at, Omit: omit}.Line() },
			commander.PowerplaySeen{Stamp: stamp}},
		{"powerplay_rank", "PowerplayRank", func(omit ...string) string { return journaltest.PowerplayRank{At: at, Omit: omit}.Line() },
			commander.PowerplayRankChanged{Stamp: stamp}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, known, ok := decodeLine([]byte(tc.line()))
			if !known || !ok || !reflect.DeepEqual(got, []commander.Event{tc.want}) {
				t.Fatalf("decoded known=%v ok=%v %+v, want %+v alone", known, ok, got, tc.want)
			}
			// Every key but the time and the event may be left out: none is
			// required, and none is read.
			for _, key := range keysOf(t, tc.line()) {
				if key == "timestamp" || key == "event" {
					continue
				}
				if got, _, ok := decodeLine([]byte(tc.line(key))); !ok || !reflect.DeepEqual(got, []commander.Event{tc.want}) {
					t.Errorf("without %s: ok=%v %+v, want %+v", key, ok, got, tc.want)
				}
			}
			// A line of the time and the event alone, and one whose other
			// keys hold values of types the game never writes, give the same
			// event: nothing else of the line is decoded.
			for _, line := range []string{
				`{ "timestamp":"2026-12-01T18:00:00Z", "event":"` + tc.event + `" }`,
				`{ "timestamp":"2026-12-01T18:00:00Z", "event":"` + tc.event + `", "Power":7, "Rank":"high", ` +
					`"Merits":[1], "MeritsGained":{}, "TotalMerits":null, "TimePledged":"long" }`,
			} {
				if got, _, ok := decodeLine([]byte(line)); !ok || !reflect.DeepEqual(got, []commander.Event{tc.want}) {
					t.Errorf("%s: ok=%v %+v, want %+v", line, ok, got, tc.want)
				}
			}
		})
	}
	t.Run("no_time", func(t *testing.T) {
		for _, tc := range cases {
			for _, line := range []string{
				tc.line("timestamp"),
				`{ "timestamp":"yesterday", "event":"` + tc.event + `" }`,
				`{ "timestamp":null, "event":"` + tc.event + `" }`,
			} {
				if events, known, ok := decodeLine([]byte(line)); !known || ok || events != nil {
					t.Errorf("%s: known=%v ok=%v %d events, want the line dropped", line, known, ok, len(events))
				}
			}
		}
	})
}
