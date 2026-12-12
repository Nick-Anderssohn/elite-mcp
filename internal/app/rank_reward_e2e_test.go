package app

import (
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// rankRewardWords begins the warning that the Powerplay rank changed since
// the game last listed the materials.
const rankRewardWords = "The player's Powerplay rank changed after the game last listed the materials"

// TestRankRewardThroughTheReader checks, end to end through the real reader,
// the warning about a Powerplay rank reward the game does not log: a login
// with its list of materials and a later PowerplayRank line give the warning
// in materials, engineering_plan, material_trade and synthesis; a second
// login with its list after that line gives none; and a PowerplayMerits line
// alone gives none. A login's lines start Commander, Materials, LoadGame, as
// the game writes them.
func TestRankRewardThroughTheReader(t *testing.T) {
	at := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	askedAt := sec(600)

	// login is a login block at n seconds, with its list of materials.
	login := func(n int) []string {
		return []string{
			journaltest.Commander{At: sec(n)}.Line(),
			journaltest.Materials{At: sec(n)}.Line(),
			journaltest.LoadGame{At: sec(n)}.Line(),
			journaltest.Location{At: sec(n + 5), Docked: true}.Line(),
			journaltest.Missions{At: sec(n + 10)}.Line(),
		}
	}
	folder := func(blocks ...[]string) []string {
		lines := []string{journaltest.Fileheader{At: at}.Line()}
		for _, b := range blocks {
			lines = append(lines, b...)
		}
		return lines
	}

	cases := []struct {
		name  string
		lines []string
		want  int // how many times each answer gives the warning
	}{
		{
			name:  "rank_line_after_the_list",
			lines: folder(login(1), []string{journaltest.PowerplayRank{At: sec(60)}.Line()}),
			want:  1,
		},
		{
			name: "a_later_list",
			lines: folder(login(1), []string{journaltest.PowerplayRank{At: sec(60)}.Line()},
				login(120), []string{journaltest.PowerplayMerits{At: sec(180)}.Line()}),
			want: 0,
		},
		{
			name:  "merits_alone",
			lines: folder(login(1), []string{journaltest.PowerplayMerits{At: sec(60)}.Line(), journaltest.Powerplay{At: sec(70)}.Line()}),
			want:  0,
		},
	}
	tools := []struct {
		name string
		args map[string]any
	}{
		{"materials", map[string]any{}},
		{"engineering_plan", map[string]any{"entries": []any{
			map[string]any{"blueprint": "Increased Range", "target_grade": 3, "module_kind": "frame shift drive"},
		}}},
		{"material_trade", map[string]any{"material": "Iron", "count": 1}},
		{"synthesis", map[string]any{}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(at, 1), c.lines...)
			for _, tool := range tools {
				t.Run(tool.name, func(t *testing.T) {
					mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
						cs, _ := connectToJournals(t, f.Dir(), askedAt, p)
						text, got := mcptest.Answer(t, callTool(t, cs, tool.name, tool.args))
						ws, _ := got["warnings"].([]any)
						n := 0
						for _, w := range ws {
							if s, _ := w.(string); strings.HasPrefix(s, rankRewardWords) {
								n++
							}
						}
						if n != c.want {
							t.Errorf("%s gives the warning %d times, want %d: %s", tool.name, n, c.want, text)
						}
					})
				})
			}
		})
	}
}
