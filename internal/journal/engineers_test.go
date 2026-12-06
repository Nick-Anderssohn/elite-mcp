package journal

import (
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestEngineerProgressForms checks how the two forms of the engineer
// progress line are told apart, by the Engineers key, and what drops each:
// an entry or a single line without its id, a null entry, or a value of the
// wrong type.
func TestEngineerProgressForms(t *testing.T) {
	t.Run("an_empty_list_is_a_list", func(t *testing.T) {
		got := decodeOne(t, journaltest.EngineerProgress{Engineers: []journaltest.EngineerEntry{}}.Line())
		if l, ok := got.(commander.EngineersListed); !ok || len(l.Engineers) != 0 {
			t.Errorf("an empty list = %#v, want a list of none", got)
		}
	})
	t.Run("a_null_list_is_a_single_line", func(t *testing.T) {
		line := `{ "timestamp":"2026-12-01T18:00:00Z", "event":"EngineerProgress", "Engineers":null, "EngineerID":300100, "Rank":2 }`
		got := decodeOne(t, line)
		if u, ok := got.(commander.EngineerUpdated); !ok || u.ID != 300100 || u.Rank != commander.Some(2) || u.Name.Given || u.Stage.Given {
			t.Errorf("a null list = %#v, want the single line of 300100 at rank 2", got)
		}
	})
	t.Run("an_entry_needs_only_its_id", func(t *testing.T) {
		got := decodeOne(t, journaltest.EngineerProgress{Engineers: []journaltest.EngineerEntry{
			{Engineer: "Made Up", EngineerID: 300100, Omit: []string{"Engineer"}},
		}}.Line()).(commander.EngineersListed)
		if want := (commander.EngineerReport{ID: 300100}); len(got.Engineers) != 1 || got.Engineers[0] != want {
			t.Errorf("an entry with its id alone = %+v, want %+v", got.Engineers, want)
		}
	})
	t.Run("a_large_id_decodes_exactly", func(t *testing.T) {
		const top = ^uint64(0)
		got := decodeOne(t, journaltest.EngineerUpdate{EngineerID: top, Progress: "Known"}.Line()).(commander.EngineerUpdated)
		if got.ID != commander.EngineerID(top) {
			t.Errorf("id = %d, want %d", got.ID, top)
		}
	})
	for name, line := range map[string]string{
		"entry_without_an_id": journaltest.EngineerProgress{Engineers: []journaltest.EngineerEntry{
			{Engineer: "Felicity Farseer", EngineerID: 300100, Progress: "Known"},
			{Engineer: "The Dweller", EngineerID: 300180, Progress: "Known", Omit: []string{"EngineerID"}},
		}}.Line(),
		"single_line_without_an_id": journaltest.EngineerUpdate{Progress: "Known", Omit: []string{"EngineerID"}}.Line(),
		"null_entry":                `{ "timestamp":"2026-12-01T18:00:00Z", "event":"EngineerProgress", "Engineers":[ null ] }`,
		"list_that_is_an_object":    `{ "timestamp":"2026-12-01T18:00:00Z", "event":"EngineerProgress", "Engineers":{ "EngineerID":300100 } }`,
		"rank_as_text":              journaltest.EngineerUpdate{Rank: "3"}.Line(),
		"percentage_with_a_fraction": journaltest.EngineerProgress{Engineers: []journaltest.EngineerEntry{
			{Engineer: "Felicity Farseer", EngineerID: 300100, Progress: "Unlocked", Rank: 3, RankProgress: 62.5},
		}}.Line(),
		"stage_as_a_number": `{ "timestamp":"2026-12-01T18:00:00Z", "event":"EngineerProgress", "EngineerID":300100, "Progress":4 }`,
		"negative_id":       `{ "timestamp":"2026-12-01T18:00:00Z", "event":"EngineerProgress", "EngineerID":-300100, "Rank":1 }`,
	} {
		t.Run("dropped_"+name, func(t *testing.T) {
			if events, known, ok := decodeLine([]byte(line)); !known || ok || events != nil {
				t.Errorf("known=%v ok=%v and %d events, want the line dropped", known, ok, len(events))
			}
		})
	}
}

// TestTrackerEngineersOnAFolder runs the engineers question on a folder
// written as the game writes it: a login's list, then a single line for an
// engineer the list named as invited.
func TestTrackerEngineersOnAFolder(t *testing.T) {
	day := clock(2026, 12, 1, 12, 0)
	later := day.Add(10 * time.Minute)
	f := journaltest.New(t)
	lines := []string{header(day), journaltest.Commander{At: day}.Line(), journaltest.EngineerProgress{At: day}.Line()}
	lines = append(lines, loginBlock(day, "Sol")[1:]...)
	lines = append(lines, journaltest.EngineerUpdate{At: later, Engineer: "Marco Qwent", EngineerID: 300200, Progress: "Unlocked", Rank: 1}.Line())
	f.Journal(journaltest.Name(day, 1), lines...)

	v, err := trackerOn(f, later).Engineers(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	e := v.Engineers
	if e.Known != commander.KnownYes || !e.ListedAt.Equal(day) || len(e.Named) != len(journaltest.DefaultEngineers) {
		t.Fatalf("engineers = %+v, want the login's list", e)
	}
	if q, _ := e.Of(300200); q.Stage != commander.Some(commander.StageUnlocked) || q.Rank != commander.Some(1) || !q.RankAt.Equal(later) {
		t.Errorf("Marco Qwent = %+v, want unlocked at rank 1 by the line after the list", q)
	}
	if f, _ := e.Of(journaltest.DefaultEngineerID); f.Rank != commander.Some(3) || f.RankProgress != commander.Some(62) || !f.RankProgressAt.Equal(day) {
		t.Errorf("the default engineer = %+v, want rank 3 at 62 percent as of the list", f)
	}
	if d, named := e.Of(300160); named || d.Stage != commander.Some(commander.StageNotMet) {
		t.Errorf("an engineer the list does not name = %+v, want not met", d)
	}
}
