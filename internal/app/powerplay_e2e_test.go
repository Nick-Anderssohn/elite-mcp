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

// TestAPowerOfNoNameThroughTheReader checks, end to end through the real
// reader on a fixed clock, a Powerplay line whose Power is an empty text,
// which the game is not known to write: it names no Power. After a pledge to
// a named Power the line speaks of that Power, so the pledge is kept whole in
// powerplay_status and in current_system_politics. With no pledge held, the
// player is pledged to a Power that is not known: each tool lists it in
// not_known, and neither gives an empty name or judges the system by one.
func TestAPowerOfNoNameThroughTheReader(t *testing.T) {
	at := time.Date(2026, 12, 8, 18, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	askedAt := sec(600)

	// login is a login in a system the made-up Power controls.
	login := []string{
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: sec(1)}.Line(),
		journaltest.LoadGame{At: sec(1)}.Line(),
		journaltest.Location{At: sec(5), Docked: true, Politics: journaltest.Politics{
			Powerplay: &journaltest.SystemPowerplay{ControllingPower: journaltest.DefaultPower, Powers: []string{journaltest.DefaultPower}},
		}}.Line(),
		journaltest.Missions{At: sec(10)}.Line(),
	}
	unnamed := journaltest.PowerplayMerits{At: sec(60), Power: journaltest.Empty, MeritsGained: 50, TotalMerits: 1284}.Line()

	t.Run("after_a_named_pledge", func(t *testing.T) {
		f := journaltest.New(t)
		f.Journal(journaltest.Name(at, 1), append(append([]string{}, login...), journaltest.Powerplay{At: sec(20)}.Line(), unnamed)...)
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			cs, _ := connectToJournals(t, f.Dir(), askedAt, p)
			text, got := mcptest.Answer(t, callTool(t, cs, "powerplay_status", map[string]any{}))
			for key, want := range map[string]any{
				"pledged": true, "pledged_power": journaltest.DefaultPower,
				"rank": 3.0, "merits": 1284.0, "merits_this_cycle": 50.0,
			} {
				if got[key] != want {
					t.Errorf("%s is %v, want %v: the line names no Power, and speaks of the one held: %s", key, got[key], want, text)
				}
			}
			if list, _ := got["not_known"].([]any); len(list) != 0 {
				t.Errorf("not_known lists %v, want nothing: %s", list, text)
			}

			text, got = mcptest.Answer(t, callTool(t, cs, "current_system_politics", map[string]any{}))
			pp, _ := got["powerplay"].(map[string]any)
			if pp["pledged_power"] != journaltest.DefaultPower || pp["controlled_by_pledged_power"] != true || pp["pledged_power_present"] != true {
				t.Errorf("powerplay is %v, want the pledged Power, which controls the system and is present: %s", pp, text)
			}
			if list, _ := got["not_known"].([]any); len(list) != 0 {
				t.Errorf("not_known lists %v, want nothing: %s", list, text)
			}
		})
	})

	t.Run("with_no_pledge_held", func(t *testing.T) {
		f := journaltest.New(t)
		f.Journal(journaltest.Name(at, 1), append(append([]string{}, login...), unnamed)...)
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			cs, _ := connectToJournals(t, f.Dir(), askedAt, p)
			text, got := mcptest.Answer(t, callTool(t, cs, "powerplay_status", map[string]any{}))
			if got["pledged"] != true || got["merits"] != 1284.0 {
				t.Errorf("pledged %v, merits %v; want pledged, with the line's merits: %s", got["pledged"], got["merits"], text)
			}
			if power, ok := got["pledged_power"]; ok {
				t.Errorf("pledged_power is %q, want none: no line names the Power: %s", power, text)
			}
			if !notKnownNames(got, "pledged_power") {
				t.Errorf("not_known does not list pledged_power: %s", text)
			}

			text, got = mcptest.Answer(t, callTool(t, cs, "current_system_politics", map[string]any{}))
			pp, _ := got["powerplay"].(map[string]any)
			if pp == nil {
				t.Fatalf("no powerplay, want the system's: %s", text)
			}
			for _, absent := range []string{"pledged_power", "controlled_by_pledged_power", "pledged_power_present"} {
				if v, ok := pp[absent]; ok {
					t.Errorf("powerplay.%s is %v, want none: the pledged Power is not known: %s", absent, v, text)
				}
			}
			if !notKnownNames(got, "powerplay.pledged_power") {
				t.Errorf("not_known does not list powerplay.pledged_power: %s", text)
			}
		})
	})
}
