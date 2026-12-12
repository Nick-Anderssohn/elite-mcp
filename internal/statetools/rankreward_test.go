package statetools_test

import (
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// rankRewardWarning is the whole text of WarnRankRewardNotCounted, its
// part's action included, as the model reads it.
const rankRewardWarning = "The player's Powerplay rank changed after the game last listed the materials, " +
	"and the game writes no journal line for the materials of a rank reward, so one claimed since then is not in these counts. " +
	"The game writes the full list of materials at each login: going to the main menu and back into the game is a login."

// TestRankRewardWarningReachesTheAnswer checks, through each tool that shows
// the materials, that a view whose Powerplay rank changed since the list,
// which commander gives a WarnRankRewardNotCounted, is answered with that
// warning once; and that a view whose rank did not change is answered with
// none. material_trade is asked without a plan, from Materials, and with one,
// from EngineeringInputs; synthesis is asked from Materials.
func TestRankRewardWarningReachesTheAnswer(t *testing.T) {
	// marked gives a view's materials and Meta what commander gives them when
	// the rank changed since the list.
	marked := func(m *commander.Materials, meta *commander.Meta, changed bool) {
		m.RankChangedSinceList = changed
		if changed {
			meta.Warnings = append(meta.Warnings, commander.Warning{Kind: commander.WarnRankRewardNotCounted})
		}
	}
	materialsOf := func(changed bool) commander.MaterialsView {
		v := tradeView(tradeHoldings()...)
		marked(&v.Materials, &v.Meta, changed)
		return v
	}
	inputsOf := func(changed bool) commander.EngineeringInputsView {
		v := tradeInputsView()
		marked(&v.Materials, &v.Meta, changed)
		return v
	}

	type call struct {
		fake *fakeTracker
		tool string
		args map[string]any
	}
	tools := []struct {
		name  string
		calls func(changed bool) []call
	}{
		{"materials", func(changed bool) []call {
			return []call{{&fakeTracker{materials: materialsOf(changed)}, materials, map[string]any{}}}
		}},
		{"engineering_plan", func(changed bool) []call {
			return []call{{&fakeTracker{inputs: inputsOf(changed)}, engineeringPlan, map[string]any{"entries": []any{rangeEntry()}}}}
		}},
		{"material_trade", func(changed bool) []call {
			return []call{
				{&fakeTracker{materials: materialsOf(changed)}, materialTrade, tr1Args()},
				{&fakeTracker{inputs: inputsOf(changed)}, materialTrade, withPlan(tr1Args(), rangeEntry())},
			}
		}},
		{"synthesis", func(changed bool) []call {
			return []call{{&fakeTracker{materials: materialsOf(changed)}, synthesis, map[string]any{}}}
		}},
	}
	for _, tool := range tools {
		t.Run(tool.name, func(t *testing.T) {
			for _, c := range []struct {
				name    string
				changed bool
				want    int
			}{
				{"rank_changed", true, 1},
				{"not_changed", false, 0},
			} {
				t.Run(c.name, func(t *testing.T) {
					for _, call := range tool.calls(c.changed) {
						text, got := answerTo(t, call.fake, call.tool, call.args)
						n := 0
						for _, w := range warningsOf(t, got) {
							if w == rankRewardWarning {
								n++
							} else if strings.Contains(w, "Powerplay") {
								t.Errorf("a warning names Powerplay in other words: %q", w)
							}
						}
						if n != c.want {
							t.Errorf("%s answers with the warning %d times, want %d: %s", call.tool, n, c.want, text)
						}
					}
				})
			}
		})
	}
}
