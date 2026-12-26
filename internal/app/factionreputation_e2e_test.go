package app

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// factionReputationTool is the tool these tests ask.
const factionReputationTool = "faction_reputation"

// TestFactionReputationThroughTheReader checks faction_reputation end to end,
// through the real reader and commander on a fixed clock and on both protocol
// paths: a figure only an older file holds is found by the walk; it and
// current_system_politics give one figure for each faction of the current
// system's place line; a faction listed with no figure is not known, not at
// 0; a faction's name is matched ignoring case and runs of spaces; the answer
// does not depend on what was asked before; and no faction, no system, no
// figure and no name typed reaches the log, which holds counts only.
func TestFactionReputationThroughTheReader(t *testing.T) {
	older := time.Date(2026, 12, 9, 19, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 12, 11, 18, 0, 0, 0, time.UTC)
	asked := newer.Add(time.Hour)
	const centauri = journaltest.DefaultSystemAddress + 1

	// login returns the lines of a login in Alpha Centauri that starts at
	// base, its place line listing factions.
	login := func(base time.Time, factions ...journaltest.Faction) []string {
		return []string{
			journaltest.Fileheader{At: base}.Line(),
			journaltest.Commander{At: base.Add(5 * time.Second)}.Line(),
			journaltest.LoadGame{At: base.Add(5 * time.Second)}.Line(),
			journaltest.Location{
				At: base.Add(10 * time.Second), StarSystem: "Alpha Centauri", SystemAddress: centauri, Body: "Alpha Centauri", BodyType: "Star",
				Politics: journaltest.Politics{Factions: factions},
			}.Line(),
			journaltest.Missions{At: base.Add(15 * time.Second)}.Line(),
		}
	}
	// folder writes the folder most of these tests ask: in the older file a
	// jump to Sol gives the figures of Mother Gaia and of a faction the newer
	// file gives a newer one for; the newer logs in in Alpha Centauri, with
	// that faction, one at 0, one below 0 and one with no figure.
	folder := func(t *testing.T) string {
		t.Helper()
		f := journaltest.New(t)
		f.Journal(journaltest.Name(older, 1), append(login(older),
			journaltest.FSDJump{At: older.Add(20 * time.Minute), Politics: journaltest.Politics{Factions: []journaltest.Faction{
				{Name: "Mother Gaia", Influence: 0.6, MyReputation: 62.5},
				{Name: "Example Traders Guild", Influence: 0.4, MyReputation: 45},
			}}}.Line(),
			journaltest.Shutdown{At: older.Add(40 * time.Minute)}.Line(),
		)...)
		f.Journal(journaltest.Name(newer, 1), login(newer,
			journaltest.Faction{Name: "Example Traders Guild", Influence: 0.4, MyReputation: 20.25},
			journaltest.Faction{Name: "Example Dock Workers", Influence: 0.3, MyReputation: 0},
			journaltest.Faction{Name: "Example Corsairs", Influence: 0.2, MyReputation: -12.5},
			journaltest.Faction{Name: "Example Nomads", Influence: 0.1, Omit: []string{"MyReputation"}},
		)...)
		return f.Dir()
	}
	ask := func(t *testing.T, dir string, p mcptest.Path, args map[string]any) (string, map[string]any) {
		t.Helper()
		cs, _ := connectToJournals(t, dir, asked, p)
		return mcptest.Answer(t, callTool(t, cs, factionReputationTool, args))
	}

	t.Run("a_figure_in_an_older_file", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			text, got := ask(t, folder(t), p, map[string]any{"factions": []string{"Mother Gaia"}})
			rows := crimeList(t, got, "faction_records", text)
			if len(rows) != 1 {
				t.Fatalf("%d factions, want Mother Gaia: %s", len(rows), text)
			}
			fieldsAre(t, "Mother Gaia", rows[0], text, map[string]any{
				"faction": "Mother Gaia", "reputation": 62.5, "system": "Sol", "seen_at": "2026-12-09T19:20:00Z",
			})
			fieldsAre(t, "the answer", got, text, map[string]any{
				"counts_from": "2026-12-09T19:00:00Z", "counts_from_reason": "oldest_journal", "total": 1.0, "at_zero": nil,
			})
		})
	})

	t.Run("agrees_with_current_system_politics", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			cs, _ := connectToJournals(t, folder(t), asked, p)
			politicsText, politics := mcptest.Answer(t, callTool(t, cs, "current_system_politics", map[string]any{}))
			want := map[any]any{}
			var names []any
			for _, f := range crimeList(t, politics, "factions", politicsText) {
				if figure, given := f["reputation"]; given {
					want[f["name"]] = figure
					names = append(names, f["name"])
				}
			}
			if len(want) != 3 {
				t.Fatalf("current_system_politics gives %d figures, want 3: %s", len(want), politicsText)
			}
			text, got := mcptest.Answer(t, callTool(t, cs, factionReputationTool, map[string]any{"factions": names}))
			rows := crimeList(t, got, "faction_records", text)
			if len(rows) != len(want) {
				t.Errorf("%d factions, want %d: %s", len(rows), len(want), text)
			}
			for _, r := range rows {
				fieldsAre(t, "a faction of the current system", r, text, map[string]any{
					"reputation": want[r["faction"]], "system": politics["system"], "seen_at": politics["politics_as_of"],
				})
			}
		})
	})

	t.Run("a_faction_listed_with_no_figure", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			dir := folder(t)
			text, got := ask(t, dir, p, map[string]any{"factions": []string{"Example Nomads"}})
			if rows := crimeList(t, got, "faction_records", text); len(rows) != 0 {
				t.Errorf("the faction with no figure has a row: %s", text)
			}
			if want := []any{"Example Nomads"}; !reflect.DeepEqual(got["not_seen"], want) {
				t.Errorf("not_seen is %v, want %v: %s", got["not_seen"], want, text)
			}
			// And with no name it is not counted among those at 0, of which
			// the folder has one.
			text, got = ask(t, dir, p, map[string]any{})
			fieldsAre(t, "the answer", got, text, map[string]any{"at_zero": 1.0, "total": 3.0, "not_seen": nil})
		})
	})

	t.Run("names_matched_ignoring_case_and_spaces", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			text, got := ask(t, folder(t), p, map[string]any{"factions": []string{"  mother   GAIA ", "EXAMPLE dock  workers", " Example  Typo "}})
			var names []any
			for _, r := range crimeList(t, got, "faction_records", text) {
				names = append(names, r["faction"])
			}
			if want := []any{"Mother Gaia", "Example Dock Workers"}; !reflect.DeepEqual(names, want) {
				t.Errorf("the factions are %v, want %v: %s", names, want, text)
			}
			if want := []any{"Example  Typo"}; !reflect.DeepEqual(got["not_seen"], want) {
				t.Errorf("not_seen is %q, want %q, as typed but its outer spaces: %s", got["not_seen"], want, text)
			}
		})
	})

	t.Run("the_same_whatever_was_asked_before", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			dir := folder(t)
			text, alone := ask(t, dir, p, map[string]any{})
			if n := len(crimeList(t, alone, "faction_records", text)); n != 3 {
				t.Errorf("%d factions, want both files': %s", n, text)
			}
			// commander_status reads less, since the newer file answers it;
			// trade_log reads the whole look-back, no less than this tool.
			for _, before := range []string{"commander_status", "trade_log"} {
				cs, _ := connectToJournals(t, dir, asked, p)
				mcptest.Answer(t, callTool(t, cs, before, map[string]any{}))
				afterText, after := mcptest.Answer(t, callTool(t, cs, factionReputationTool, map[string]any{}))
				if !reflect.DeepEqual(alone, after) {
					t.Errorf("the answers differ:\n asked first: %s\n asked after %s: %s", text, before, afterText)
				}
			}
		})
	})

	t.Run("no_journal_value_in_the_log", func(t *testing.T) {
		const marker = "MARKER"
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(newer, 1), append(login(newer),
				journaltest.FSDJump{
					At: newer.Add(5 * time.Minute), StarSystem: marker + " System", Body: marker + " Star",
					Politics: journaltest.Politics{Factions: []journaltest.Faction{
						{Name: marker + " Faction", Influence: 1, MyReputation: 31.415926},
					}},
				}.Line(),
			)...)
			cs, logs := connectToJournals(t, f.Dir(), asked, p)
			text, got := mcptest.Answer(t, callTool(t, cs, factionReputationTool, map[string]any{
				"factions": []string{marker + " faction", marker + " Typed Name"},
			}))
			rows := crimeList(t, got, "faction_records", text)
			if len(rows) != 1 {
				t.Fatalf("%d factions, want the marked one: %s", len(rows), text)
			}
			fieldsAre(t, "the marked faction", rows[0], text, map[string]any{
				"faction": marker + " Faction", "reputation": 31.415926, "system": marker + " System",
			})
			if want := []any{marker + " Typed Name"}; !reflect.DeepEqual(got["not_seen"], want) {
				t.Errorf("not_seen is %v, want %v: %s", got["not_seen"], want, text)
			}
			checkReadCounts(t, oneToolCall(t, logs))
			for _, value := range []string{marker, "31.415926"} {
				if strings.Contains(strings.ToUpper(logs.String()), value) {
					t.Errorf("the log holds a value of the journal or a name typed:\n%s", logs.String())
				}
			}
		})
	})
}
