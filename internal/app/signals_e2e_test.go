package app

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// signalsTool is the tool these tests ask.
const signalsTool = "current_system_signals"

// The systems of these tests, each with an address of its own: the
// builders of place lines give every system the default address unless
// told otherwise.
const (
	solAddress  = journaltest.DefaultSystemAddress
	laveAddress = journaltest.DefaultSystemAddress + 2
)

// signalLine returns the line of a signal of the system at address, with
// the name given and no name text.
func signalLine(at time.Time, address uint64, kind, name string) string {
	return journaltest.FSSSignalDiscovered{At: at, SystemAddress: address, SignalType: kind, SignalName: name}.Line()
}

// conflictZoneLine returns the line of a conflict zone of Lave, by its
// symbol with an index and the game's English text for it.
func conflictZoneLine(at time.Time, index string) string {
	return journaltest.FSSSignalDiscovered{
		At: at, SystemAddress: laveAddress, SignalType: "Combat",
		SignalName: "$Warzone_PointRace_Low:#index=" + index + ";", SignalNameLocalised: "Conflict Zone [Low Intensity]",
	}.Line()
}

// signalRows returns the rows of an answer of current_system_signals.
func signalRows(t *testing.T, got map[string]any, text string) []map[string]any {
	t.Helper()
	list, ok := got["signals"].([]any)
	if !ok {
		t.Fatalf("signals is %T, want a list: %s", got["signals"], text)
	}
	rows := make([]map[string]any, len(list))
	for i, v := range list {
		rows[i], _ = v.(map[string]any)
	}
	return rows
}

// rowsAre requires the rows to have the types and names given, in order;
// a name of "" is a row with no name.
func rowsAre(t *testing.T, rows []map[string]any, text string, want ...[2]string) {
	t.Helper()
	var got [][2]string
	for _, r := range rows {
		kind, _ := r["type"].(string)
		name, _ := r["name"].(string)
		got = append(got, [2]string{kind, name})
	}
	if !reflect.DeepEqual(got, want) && !(len(got) == 0 && len(want) == 0) {
		t.Errorf("the rows are %v, want %v: %s", got, want, text)
	}
}

// TestSignalsThroughTheReader checks current_system_signals end to end,
// through the real reader on a fixed clock and on both protocol paths: a
// list written before the line of its jump is shown under the system jumped
// into and only once that line is read; a login starts the list anew; no
// carrier's name reaches the answer or the log; a signal source expires on
// the server's clock; and the answer does not depend on what was asked
// before.
func TestSignalsThroughTheReader(t *testing.T) {
	at := time.Date(2026, 12, 8, 18, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	stamp := func(tm time.Time) string { return tm.UTC().Format(time.RFC3339) }

	// login is a login in Sol, with a list of Sol's signals before its
	// Location.
	login := func(base int) []string {
		return []string{
			journaltest.Commander{At: sec(base + 1)}.Line(),
			journaltest.LoadGame{At: sec(base + 1)}.Line(),
			signalLine(sec(base+5), solAddress, "StationONeilOrbis", "Abraham Lincoln"),
			journaltest.Location{At: sec(base + 5), StarSystem: "Sol", SystemAddress: solAddress}.Line(),
			journaltest.Missions{At: sec(base + 10)}.Line(),
		}
	}

	t.Run("a_batch_before_its_jump_line", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			f := journaltest.New(t)
			file := f.Start(journaltest.Name(at, 1))
			file.Line(journaltest.Fileheader{At: at}.Line())
			file.Lines(login(0)...)
			// The game writes Lave's list while the journal still places
			// the player in Sol.
			file.Lines(
				signalLine(sec(300), laveAddress, "StationCoriolis", "Lave Station"),
				conflictZoneLine(sec(300), "1"),
				conflictZoneLine(sec(300), "2"),
			)
			cs, _ := connectToJournals(t, f.Dir(), sec(400), p)

			text, got := mcptest.Answer(t, callTool(t, cs, signalsTool, map[string]any{}))
			if got["system"] != "Sol" {
				t.Errorf("system is %v, want Sol, where the journal places the player: %s", got["system"], text)
			}
			rowsAre(t, signalRows(t, got, text), text, [2]string{"StationONeilOrbis", "Abraham Lincoln"})

			file.Line(journaltest.FSDJump{At: sec(300), StarSystem: "Lave", SystemAddress: laveAddress}.Line())
			text, got = mcptest.Answer(t, callTool(t, cs, signalsTool, map[string]any{}))
			if got["system"] != "Lave" {
				t.Errorf("system is %v, want Lave, the system jumped into: %s", got["system"], text)
			}
			rows := signalRows(t, got, text)
			rowsAre(t, rows, text,
				[2]string{"StationCoriolis", "Lave Station"},
				[2]string{"Combat", "Conflict Zone [Low Intensity]"},
			)
			if len(rows) == 2 && rows[1]["count"] != 2.0 {
				t.Errorf("the conflict zones' count is %v, want 2: %s", rows[1]["count"], text)
			}
			for key, want := range map[string]any{"listed_since": stamp(sec(300)), "signals_as_of": stamp(sec(300)), "signals_total": 2.0} {
				if got[key] != want {
					t.Errorf("%s is %v, want %v: %s", key, got[key], want, text)
				}
			}
		})
	})

	t.Run("a_login_starts_the_list_anew", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			f := journaltest.New(t)
			lines := append([]string{journaltest.Fileheader{At: at}.Line()}, login(0)...)
			lines = append(lines,
				signalLine(sec(60), solAddress, "Installation", "Made Up Installation"),
				journaltest.Shutdown{At: sec(120)}.Line(),
			)
			// The second login places the player in Sol again, and the game
			// writes no signal of it.
			lines = append(lines,
				journaltest.Commander{At: sec(600)}.Line(),
				journaltest.LoadGame{At: sec(600)}.Line(),
				journaltest.Location{At: sec(605), StarSystem: "Sol", SystemAddress: solAddress}.Line(),
				journaltest.Missions{At: sec(610)}.Line(),
			)
			f.Journal(journaltest.Name(at, 1), lines...)
			cs, _ := connectToJournals(t, f.Dir(), sec(700), p)

			text, got := mcptest.Answer(t, callTool(t, cs, signalsTool, map[string]any{}))
			rowsAre(t, signalRows(t, got, text), text)
			for key, want := range map[string]any{"system": "Sol", "listed_since": stamp(sec(600)), "signals_total": 0.0} {
				if got[key] != want {
					t.Errorf("%s is %v, want %v: %s", key, got[key], want, text)
				}
			}
			if v, ok := got["signals_as_of"]; ok {
				t.Errorf("signals_as_of is %v, want none: the game wrote no signal since the login: %s", v, text)
			}
			if notKnownNames(got, "signals") || notKnownNames(got, "system") {
				t.Errorf("not_known lists the signals or the system, which are known: %s", text)
			}
		})
	})

	t.Run("no_carrier_name_in_the_answer_or_the_log", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			f := journaltest.New(t)
			lines := append([]string{journaltest.Fileheader{At: at}.Line()}, login(0)...)
			for _, name := range []string{journaltest.MadeUpFleetCarrier, journaltest.OtherMadeUpFleetCarrier} {
				lines = append(lines, journaltest.FSSSignalDiscovered{
					At: sec(60), SystemAddress: solAddress, SignalType: journaltest.FleetCarrierSignal, SignalName: name, IsStation: true,
				}.Line())
			}
			lines = append(lines, journaltest.FSSSignalDiscovered{
				At: sec(60), SystemAddress: solAddress, SignalType: journaltest.SquadronCarrierSignal,
				SignalName: journaltest.MadeUpSquadronCarrier, IsStation: true,
			}.Line())
			f.Journal(journaltest.Name(at, 1), lines...)
			cs, logs := connectToJournals(t, f.Dir(), sec(120), p)

			text, got := mcptest.Answer(t, callTool(t, cs, signalsTool, map[string]any{}))
			rows := signalRows(t, got, text)
			rowsAre(t, rows, text,
				[2]string{"StationONeilOrbis", "Abraham Lincoln"},
				[2]string{journaltest.FleetCarrierSignal, ""},
				[2]string{journaltest.SquadronCarrierSignal, ""},
			)
			if len(rows) == 3 && (rows[1]["count"] != 2.0 || rows[2]["count"] != 1.0) {
				t.Errorf("the carriers' counts are %v and %v, want 2 and 1: %s", rows[1]["count"], rows[2]["count"], text)
			}
			for _, name := range journaltest.MadeUpCarrierNames() {
				for _, part := range []string{name, strings.Fields(name)[len(strings.Fields(name))-1]} {
					if strings.Contains(text, part) {
						t.Errorf("the answer holds %q of a carrier's name: %s", part, text)
					}
					if strings.Contains(logs.String(), part) {
						t.Errorf("the log holds %q of a carrier's name:\n%s", part, logs.String())
					}
				}
			}
		})
	})

	t.Run("expired_on_the_clock", func(t *testing.T) {
		// A signal source written at sec(60) with ten minutes left expires at
		// sec(660).
		expires := sec(660)
		cases := []struct {
			name    string
			now     time.Time
			expired bool
		}{
			{"before", expires.Add(-time.Minute), false},
			{"at_the_very_second", expires, false},
			{"after", expires.Add(time.Second), true},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
					f := journaltest.New(t)
					lines := append([]string{journaltest.Fileheader{At: at}.Line()}, login(0)...)
					lines = append(lines, journaltest.FSSSignalDiscovered{
						At: sec(60), SystemAddress: solAddress, SignalType: "USS",
						SignalName: "$USS;", SignalNameLocalised: "Unidentified signal source",
						USSType: "$USS_Type_Salvage;", USSTypeLocalised: "Degraded emissions", ThreatLevel: 1, TimeRemaining: 600.0,
					}.Line())
					f.Journal(journaltest.Name(at, 1), lines...)
					cs, _ := connectToJournals(t, f.Dir(), c.now, p)

					text, got := mcptest.Answer(t, callTool(t, cs, signalsTool, map[string]any{"types": []any{"USS"}}))
					rows := signalRows(t, got, text)
					if len(rows) != 1 {
						t.Fatalf("%d rows, want the one signal source: %s", len(rows), text)
					}
					if rows[0]["expires_at"] != stamp(expires) || rows[0]["expired"] != c.expired {
						t.Errorf("expires_at %v, expired %v; want %s and %t: %s", rows[0]["expires_at"], rows[0]["expired"], stamp(expires), c.expired, text)
					}
				})
			})
		}
	})

	t.Run("the_same_whatever_was_asked_before", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			older, newest := at.Add(-24*time.Hour), at
			f := journaltest.New(t)
			f.Journal(journaltest.Name(older, 1),
				journaltest.Fileheader{At: older}.Line(),
				journaltest.Commander{At: older.Add(time.Second)}.Line(),
				journaltest.LoadGame{At: older.Add(time.Second)}.Line(),
				signalLine(older.Add(5*time.Second), laveAddress, "StationCoriolis", "Lave Station"),
				journaltest.Location{At: older.Add(5 * time.Second), StarSystem: "Lave", SystemAddress: laveAddress}.Line(),
				journaltest.Missions{At: older.Add(10 * time.Second)}.Line(),
			)
			f.Journal(journaltest.Name(newest, 1), append([]string{journaltest.Fileheader{At: newest}.Line()}, login(0)...)...)

			// One server is asked for the signals first; another reads every
			// journal file inside the look-back for the ships in storage,
			// and is asked for the signals then.
			first, _ := connectToJournals(t, f.Dir(), sec(120), p)
			text, alone := mcptest.Answer(t, callTool(t, first, signalsTool, map[string]any{}))
			after, _ := connectToJournals(t, f.Dir(), sec(120), p)
			mcptest.Answer(t, callTool(t, after, "stored_ships", map[string]any{}))
			afterText, afterWalk := mcptest.Answer(t, callTool(t, after, signalsTool, map[string]any{}))

			if !reflect.DeepEqual(alone, afterWalk) {
				t.Errorf("the answers differ:\n asked first: %s\n asked after a walk: %s", text, afterText)
			}
			rowsAre(t, signalRows(t, alone, text), text, [2]string{"StationONeilOrbis", "Abraham Lincoln"})
			if alone["system"] != "Sol" {
				t.Errorf("system is %v, want Sol, the last login's: %s", alone["system"], text)
			}
		})
	})
}
