package app

import (
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/scenarios"
)

// The merits of the newer file of the stored folder powerplay, as its builder
// in internal/scenarios writes them: two lines, of 300 and 150 merits, after
// the cycle turned over on Thursday 2026-12-10 at 07:00 UTC. The older file's
// gain, on the Wednesday before, is of the cycle before.
const powerplayNewerFileGains = 300 + 150

// TestCycleMeritsThroughTheReader checks, end to end through the real reader
// on the stored folder powerplay and a fixed clock, the merits of the weekly
// cycle: the walk finds the rank in the older file and reaches the cycle's
// start, so the week it is asked gives the cycle from Thursday 07:00 UTC to
// the next, the newer file's gains alone and the reason cycle_start; and a
// clock seven days later gives the next cycle, in which no merits were
// gained.
func TestCycleMeritsThroughTheReader(t *testing.T) {
	jf, err := scenarios.Journals("powerplay")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name         string
		now          time.Time
		start, ends  string
		meritsInWeek float64
	}{
		{
			name: "the_week_it_is_asked", now: jf.AskedAt,
			start: "2026-12-10T07:00:00Z", ends: "2026-12-17T07:00:00Z", meritsInWeek: powerplayNewerFileGains,
		},
		{
			name: "the_week_after", now: jf.AskedAt.AddDate(0, 0, 7),
			start: "2026-12-17T07:00:00Z", ends: "2026-12-24T07:00:00Z", meritsInWeek: 0,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
				folder := journaltest.WriteStored(t, jf.Files)
				cs, _ := connectToJournals(t, folder.Dir(), c.now, p)
				text, got := mcptest.Answer(t, callTool(t, cs, "powerplay_status", map[string]any{}))
				for key, want := range map[string]any{
					"pledged":                          true,
					"rank":                             4.0, // the older file's, found by the walk
					"cycle_started":                    c.start,
					"cycle_ends":                       c.ends,
					"merits_this_cycle":                c.meritsInWeek,
					"cycle_merits_counted_from":        c.start,
					"cycle_merits_counted_from_reason": "cycle_start",
				} {
					if got[key] != want {
						t.Errorf("%s is %v, want %v: %s", key, got[key], want, text)
					}
				}
			})
		})
	}
}
