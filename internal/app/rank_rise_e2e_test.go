package app

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// TestRankRisesThroughTheReader checks, end to end through the real reader
// and on both protocol paths, that engineering_plan counts the player's rank
// with an engineer rising along the plan, and that material_trade, passed the
// same plan, says when its count is an estimate: each tool's note at rank 3
// and neither at rank 5; two entries that share the rank; what to do first,
// extra rolls or a later entry, when the ship's drive is at grade 3, full,
// and the rank does not reach grade 4; and a login with no list of engineers.
// Every rank, grade and count of materials is made up.
func TestRankRisesThroughTheReader(t *testing.T) {
	at := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	askedAt := sec(600)

	const (
		planTool, tradeTool = "engineering_plan", "material_trade"
		// noList is the rank of a folder whose login has no list of engineers.
		noList = 0
		// fsdLongRangeGrade3 is the game's id of FSD_LongRange at grade 3.
		fsdLongRangeGrade3 = 128673692
	)
	// entry is an entry of the default engineer's blueprint for a frame shift
	// drive, to grade: on a drive the ship does not have, or on the fitted one.
	entry := func(on string, grade int, label string) map[string]any {
		return map[string]any{"label": label, "blueprint": "Increased Range", "target_grade": grade, on: "frame shift drive", "engineer": journaltest.DefaultEngineer}
	}
	fromNothing := entry("module_kind", 5, "first drive")

	// folder writes a login whose list of engineers has the default engineer
	// unlocked at rank, whose list of materials is the builder's own, and
	// whose ship's drive is at grade 3 of the blueprint, full.
	folder := func(t *testing.T, rank int) string {
		t.Helper()
		lines := []string{
			journaltest.Fileheader{At: at}.Line(),
			journaltest.Commander{At: sec(1)}.Line(),
			journaltest.Materials{At: sec(1)}.Line(),
			journaltest.LoadGame{At: sec(1)}.Line(),
		}
		if rank != noList {
			lines = append(lines, journaltest.EngineerProgress{At: sec(2), Engineers: []journaltest.EngineerEntry{{
				Engineer: journaltest.DefaultEngineer, EngineerID: journaltest.DefaultEngineerID, Progress: "Unlocked", Rank: rank, RankProgress: 0,
			}}}.Line())
		}
		lines = append(lines,
			journaltest.Location{At: sec(5), Docked: true}.Line(),
			journaltest.Missions{At: sec(10)}.Line(),
			journaltest.Loadout{At: sec(15), Modules: []journaltest.Module{{
				Slot: "FrameShiftDrive", Item: "int_hyperdrive_size5_class5",
				Engineering: &journaltest.Engineering{BlueprintID: fsdLongRangeGrade3, BlueprintName: "FSD_LongRange", Level: 3, Quality: 1},
			}}}.Line(),
		)
		f := journaltest.New(t)
		f.Journal(journaltest.Name(at, 1), lines...)
		return f.Dir()
	}
	// ask asks tool of the plan entries, on each path, of a folder whose
	// player is at rank with the engineer, and hands check the answer.
	ask := func(t *testing.T, rank int, tool string, entries []any, check func(t *testing.T, got map[string]any)) {
		t.Helper()
		args := map[string]any{"entries": entries}
		if tool == tradeTool {
			args = map[string]any{"material": "Iron", "count": 1, "plan": entries}
		}
		dir := folder(t, rank)
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			cs, _ := connectToJournals(t, dir, askedAt, p)
			text, got := mcptest.Answer(t, callTool(t, cs, tool, args))
			check(t, got)
			if t.Failed() {
				t.Logf("the answer: %s", text)
			}
		})
	}
	// is checks a field of an answer or of an entry; want nil is no such field.
	is := func(t *testing.T, obj map[string]any, field string, want any) {
		t.Helper()
		if got := obj[field]; got != want {
			t.Errorf("%s = %v, want %v", field, got, want)
		}
	}
	// note checks a tool's note, which it returns: that it holds each of
	// holds, or, with none given, that there is no such note.
	note := func(t *testing.T, got map[string]any, field string, holds ...string) string {
		t.Helper()
		s, present := got[field].(string)
		if present != (len(holds) > 0) {
			t.Errorf("%s = %v, want one: %v", field, got[field], len(holds) > 0)
		}
		for _, h := range holds {
			if !strings.Contains(s, h) {
				t.Errorf("%s lacks %q: %s", field, h, s)
			}
		}
		return s
	}
	// entriesOf returns the entries of a plan's answer, of which there must
	// be n.
	entriesOf := func(t *testing.T, got map[string]any, n int) []map[string]any {
		t.Helper()
		list, _ := got["entries"].([]any)
		if len(list) != n {
			t.Fatalf("the answer has %d entries, want %d: %v", len(list), n, got)
		}
		out := make([]map[string]any, n)
		for i, e := range list {
			out[i], _ = e.(map[string]any)
		}
		return out
	}
	// grades checks an entry's rolls by grade, lowest first, and which grades
	// are marked rank_must_rise_first.
	grades := func(t *testing.T, e map[string]any, rolls []float64, marked ...float64) {
		t.Helper()
		var gotRolls, gotMarked []float64
		list, _ := e["grades"].([]any)
		for _, v := range list {
			g := v.(map[string]any)
			gotRolls = append(gotRolls, g["rolls"].(float64))
			if g["rank_must_rise_first"] == true {
				gotMarked = append(gotMarked, g["grade"].(float64))
			}
		}
		if !slices.Equal(gotRolls, rolls) || !slices.Equal(gotMarked, marked) {
			t.Errorf("the grades take %v rolls with %v marked, want %v with %v", gotRolls, gotMarked, rolls, marked)
		}
	}

	// The third roll of the grade equal to the rank raises it, at grade 3 and
	// again at grade 4, so no grade waits for the rank.
	t.Run(planTool, func(t *testing.T) {
		ask(t, 3, planTool, []any{fromNothing}, func(t *testing.T, got map[string]any) {
			e := entriesOf(t, got, 1)[0]
			grades(t, e, []float64{3, 4, 5, 5, 5})
			is(t, e, "engineer_rank", 3.0)
			is(t, e, "estimate", true)
			is(t, got, "estimate", true)
			is(t, got, "rolls_total", 22.0)
			if s := note(t, got, "rank_rise_note", "are an estimate", "third roll of the grade equal to it", "the server's own"); strings.Contains(s, "rank_must_rise_first") {
				t.Errorf("rank_rise_note speaks of a marked grade, and none is: %s", s)
			}
		})
	})
	t.Run(tradeTool, func(t *testing.T) {
		ask(t, 3, tradeTool, []any{fromNothing}, func(t *testing.T, got map[string]any) {
			if s := note(t, got, "kept_for_plan_note", "is an estimate", "can need less"); strings.Contains(s, "rank_must_rise_first") {
				t.Errorf("kept_for_plan_note speaks of a marked grade, and none is: %s", s)
			}
		})
	})
	t.Run("rank_5_is_exact", func(t *testing.T) {
		t.Run(planTool, func(t *testing.T) {
			ask(t, 5, planTool, []any{fromNothing}, func(t *testing.T, got map[string]any) {
				e := entriesOf(t, got, 1)[0]
				grades(t, e, []float64{1, 2, 3, 4, 5})
				is(t, e, "estimate", false)
				is(t, got, "estimate", false)
				is(t, got, "rolls_total", 15.0)
				note(t, got, "rank_rise_note")
			})
		})
		t.Run(tradeTool, func(t *testing.T) {
			ask(t, 5, tradeTool, []any{fromNothing}, func(t *testing.T, got map[string]any) {
				note(t, got, "kept_for_plan_note")
			})
		})
	})
	// The first drive leaves the rank at 5, so the second takes the least
	// rolls: 22 and 15, not twice 22.
	t.Run("two_entries_share_the_rank", func(t *testing.T) {
		ask(t, 3, planTool, []any{fromNothing, entry("module_kind", 5, "second drive")}, func(t *testing.T, got map[string]any) {
			es := entriesOf(t, got, 2)
			grades(t, es[0], []float64{3, 4, 5, 5, 5})
			grades(t, es[1], []float64{1, 2, 3, 4, 5})
			is(t, es[1], "estimate", true)
			is(t, got, "rolls_total", 37.0)
		})
	})
	// The fitted drive has no roll of grade 3 left to raise the rank with, and
	// no other entry does: three rolls on another module, in no total.
	t.Run("extra_rolls", func(t *testing.T) {
		fitted := []any{entry("fitted_module", 5, "my drive")}
		ask(t, 3, planTool, fitted, func(t *testing.T, got map[string]any) {
			e := entriesOf(t, got, 1)[0]
			grades(t, e, []float64{5, 5}, 4)
			is(t, e, "estimate", true)
			is(t, e, "do_first", nil)
			is(t, e, "rolls", 10.0)
			is(t, got, "rolls_total", 10.0)
			extra, _ := e["extra_rolls"].([]any)
			if len(extra) != 1 {
				t.Fatalf("extra_rolls = %v, want one row", e["extra_rolls"])
			}
			row, _ := extra[0].(map[string]any)
			is(t, row, "grade", 3.0)
			is(t, row, "rolls", 3.0)
			note(t, got, "rank_rise_note", "rank_must_rise_first", "extra_rolls")
		})
		t.Run(tradeTool, func(t *testing.T) {
			ask(t, 3, tradeTool, fitted, func(t *testing.T, got map[string]any) {
				note(t, got, "kept_for_plan_note", "is an estimate", "marks 1 grade of it rank_must_rise_first")
			})
		})
	})
	// The later entry has rolls of grade 3 that raise the rank to 4.
	t.Run("do_first", func(t *testing.T) {
		entries := []any{entry("fitted_module", 5, "my drive"), entry("module_kind", 3, "spare drive")}
		ask(t, 3, planTool, entries, func(t *testing.T, got map[string]any) {
			es := entriesOf(t, got, 2)
			grades(t, es[0], []float64{5, 5}, 4)
			is(t, es[0], "do_first", "spare drive")
			is(t, es[0], "extra_rolls", nil)
			grades(t, es[1], []float64{1, 2, 3})
			is(t, es[1], "do_first", nil)
			is(t, es[1], "extra_rolls", nil)
			is(t, got, "rolls_total", 16.0)
			note(t, got, "rank_rise_note", "rank_must_rise_first", "do_first")
		})
	})
	// With no list of engineers the count starts at rank 1, and says so.
	t.Run("progress_not_known", func(t *testing.T) {
		ask(t, noList, planTool, []any{fromNothing}, func(t *testing.T, got map[string]any) {
			e := entriesOf(t, got, 1)[0]
			grades(t, e, []float64{5, 5, 5, 5, 5})
			is(t, e, "engineer_rank", nil)
			is(t, e, "estimate", true)
			is(t, got, "estimate", true)
			is(t, got, "rolls_total", 25.0)
			note(t, got, "rank_rise_note", "from rank 1 where the server knows no rank")
			missing, _ := got["not_known"].([]any)
			if !slices.ContainsFunc(missing, func(v any) bool {
				m, _ := v.(map[string]any)
				return m["part"] == "engineer_progress"
			}) {
				t.Errorf("not_known lacks engineer_progress: %v", missing)
			}
		})
	})
}
