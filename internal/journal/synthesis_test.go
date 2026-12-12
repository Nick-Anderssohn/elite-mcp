package journal

import (
	"reflect"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestDecodeSynthesis checks that a Synthesis line that lists materials
// gives two events, what it spent and a Synthesised that says it was a
// synthesis, and that nothing else of the decoding of the material lines
// changes: a line with no list gives none, a material without its count drops
// the line, the line's Name is never read, and a TechnologyBroker line still
// gives one event.
func TestDecodeSynthesis(t *testing.T) {
	at := clock(2026, 12, 1, 18, 0)
	stamp := commander.Stamp{At: at}
	amt := func(name string, count int) commander.MaterialAmount {
		return commander.MaterialAmount{Name: name, Count: count}
	}
	// The materials as the game may write them: in its own spelling, in
	// capitals and wrapped as a symbol, each kept as written.
	written := []journaltest.Material{{Name: "iron", Count: 2}, {Name: "Nickel", Count: 1}, {Name: "$tg_weaponparts_name;", Count: 3}}
	want := []commander.Event{
		commander.MaterialsChanged{Stamp: stamp, Changes: []commander.MaterialAmount{amt("iron", -2), amt("Nickel", -1), amt("$tg_weaponparts_name;", -3)}},
		commander.Synthesised{Stamp: stamp, Materials: []commander.MaterialAmount{amt("iron", 2), amt("Nickel", 1), amt("$tg_weaponparts_name;", 3)}},
	}
	decoded := func(t *testing.T, line string) []commander.Event {
		t.Helper()
		events, known, ok := decodeLine([]byte(line))
		if !known || !ok {
			t.Fatalf("decodeLine: known=%v ok=%v, want true true, for %s", known, ok, line)
		}
		return events
	}

	t.Run("two_events", func(t *testing.T) {
		if got := decoded(t, journaltest.Synthesis{At: at, Materials: written}.Line()); !reflect.DeepEqual(got, want) {
			t.Errorf("decoded\n%+v\nwant\n%+v", got, want)
		}
	})
	t.Run("no_list_gives_none", func(t *testing.T) {
		for _, line := range []string{
			journaltest.Synthesis{At: at, Omit: []string{"Materials"}}.Line(),
			`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Synthesis", "Name":"Made Up", "Materials":null }`,
		} {
			if got := decoded(t, line); got != nil {
				t.Errorf("%s: %+v, want no event", line, got)
			}
		}
	})
	t.Run("an_empty_list_gives_none", func(t *testing.T) {
		if got := decoded(t, journaltest.Synthesis{At: at, Materials: []journaltest.Material{}}.Line()); got != nil {
			t.Errorf("%+v, want no event", got)
		}
	})
	t.Run("a_material_without_a_count_drops_the_line", func(t *testing.T) {
		for _, key := range []string{"Count", "Name"} {
			line := journaltest.Synthesis{At: at, Materials: []journaltest.Material{
				{Name: "iron", Count: 2}, {Name: "nickel", Count: 1, Omit: []string{key}},
			}}.Line()
			if events, known, ok := decodeLine([]byte(line)); !known || ok || events != nil {
				t.Errorf("a material without its %s: known=%v ok=%v events=%+v, want the line dropped", key, known, ok, events)
			}
		}
	})
	t.Run("the_name_is_not_read", func(t *testing.T) {
		for _, line := range []string{
			journaltest.Synthesis{At: at, Materials: written, Omit: []string{"Name"}}.Line(),
			`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Synthesis", "Name":7, "Materials":[ ` +
				`{ "Name":"iron", "Count":2 }, { "Name":"Nickel", "Count":1 }, { "Name":"$tg_weaponparts_name;", "Count":3 } ] }`,
		} {
			if got := decoded(t, line); !reflect.DeepEqual(got, want) {
				t.Errorf("%s:\n%+v\nwant\n%+v", line, got, want)
			}
		}
	})
	t.Run("a_technology_broker_line_gives_one", func(t *testing.T) {
		got := decoded(t, journaltest.TechnologyBroker{At: at, Materials: []journaltest.Material{{Name: "iron", Count: 2}, {Name: "Nickel", Count: 1}}}.Line())
		wantBroker := []commander.Event{commander.MaterialsChanged{Stamp: stamp, Changes: []commander.MaterialAmount{amt("iron", -2), amt("Nickel", -1)}}}
		if !reflect.DeepEqual(got, wantBroker) {
			t.Errorf("decoded\n%+v\nwant\n%+v", got, wantBroker)
		}
	})
}
