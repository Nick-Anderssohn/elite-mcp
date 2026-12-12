package app

import (
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// TestRankRiseNoteThroughTheReader checks, end to end through the real
// reader and on both protocol paths, the notes that a plan's totals leave
// out the rolls that raise a rank with an engineer. One plan's target grade
// is two above the player's rank with the engineer it names: with the
// player at rank 3, engineering_plan gives rank_rise_note and material_trade,
// passed the same plan, gives kept_for_plan_note, each starting "2 grades";
// with the player at rank 5, neither answer has its note. Every count and
// rank is made up.
func TestRankRiseNoteThroughTheReader(t *testing.T) {
	at := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	askedAt := sec(600)

	// plan is grade 5 of a frame shift drive's blueprint with the default
	// engineer, by the kind of module, so that no loadout is needed.
	plan := []any{map[string]any{
		"blueprint": "Increased Range", "target_grade": 5, "module_kind": "frame shift drive", "engineer": journaltest.DefaultEngineer,
	}}
	// folder writes a login whose list of engineers has the default engineer
	// unlocked at rank, and whose list of materials is the builder's own.
	folder := func(t *testing.T, rank int) string {
		t.Helper()
		f := journaltest.New(t)
		f.Journal(journaltest.Name(at, 1),
			journaltest.Fileheader{At: at}.Line(),
			journaltest.Commander{At: sec(1)}.Line(),
			journaltest.Materials{At: sec(1)}.Line(),
			journaltest.LoadGame{At: sec(1)}.Line(),
			journaltest.EngineerProgress{At: sec(2), Engineers: []journaltest.EngineerEntry{{
				Engineer: journaltest.DefaultEngineer, EngineerID: journaltest.DefaultEngineerID, Progress: "Unlocked", Rank: rank, RankProgress: 0,
			}}}.Line(),
			journaltest.Location{At: sec(5), Docked: true}.Line(),
			journaltest.Missions{At: sec(10)}.Line(),
			journaltest.Loadout{At: sec(15)}.Line(),
		)
		return f.Dir()
	}
	type tool struct {
		name string
		args map[string]any
		note string
	}
	plans := tool{"engineering_plan", map[string]any{"entries": plan}, "rank_rise_note"}
	trades := tool{"material_trade", map[string]any{"material": "Iron", "count": 1, "plan": plan}, "kept_for_plan_note"}
	// ask asks tool, on each path, of a folder whose player is at rank with
	// the engineer, and hands check the tool's note and its answer.
	ask := func(t *testing.T, rank int, tl tool, check func(t *testing.T, note any, present bool, text string)) {
		t.Helper()
		dir := folder(t, rank)
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			cs, _ := connectToJournals(t, dir, askedAt, p)
			text, got := mcptest.Answer(t, callTool(t, cs, tl.name, tl.args))
			note, present := got[tl.note]
			check(t, note, present, text)
		})
	}
	twoGrades := func(t *testing.T, note any, present bool, text string) {
		t.Helper()
		if s, _ := note.(string); !present || !strings.HasPrefix(s, "2 grades") {
			t.Errorf("the note = %v, want one that starts \"2 grades\": %s", note, text)
		}
	}

	t.Run("engineering_plan", func(t *testing.T) {
		ask(t, 3, plans, twoGrades)
	})
	t.Run("material_trade", func(t *testing.T) {
		ask(t, 3, trades, twoGrades)
	})
	t.Run("no_grade_above_the_rank", func(t *testing.T) {
		for _, tl := range []tool{plans, trades} {
			t.Run(tl.name, func(t *testing.T) {
				ask(t, 5, tl, func(t *testing.T, note any, present bool, text string) {
					if present {
						t.Errorf("%s = %v, want none at rank 5: %s", tl.note, note, text)
					}
				})
			})
		}
	})
}
