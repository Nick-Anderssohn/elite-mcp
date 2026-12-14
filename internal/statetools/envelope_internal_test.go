package statetools

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// TestWarningsEndWithTheirPartsAction checks that each warning that a part
// may not match the game ends with that part's how, word for word, which is
// also the how_to_get_it of the part in not_known; and that the table that
// maps a kind to its part holds exactly those kinds.
func TestWarningsEndWithTheirPartsAction(t *testing.T) {
	cases := []struct {
		name string
		kind commander.WarningKind
		part string // the property the warning is about
	}{
		{"power_draw_stale", commander.WarnPowerDrawStale, "power.draw_mw"},
		{"figures_older_than_modules", commander.WarnFiguresOlderThanModules, "loadout"},
		{"route_plotted_elsewhere", commander.WarnRoutePlottedElsewhere, "route"},
		{"cargo_file_of_the_srv", commander.WarnCargoFileOfTheSRV, "cargo"},
		{"stored_engineering_not_known", commander.WarnStoredEngineeringNotKnown, "modules"},
		{"rank_reward_not_counted", commander.WarnRankRewardNotCounted, "materials"},
		{"credits_from_login", commander.WarnCreditsFromLogin, "credits"},
	}

	var kinds []commander.WarningKind
	for _, c := range cases {
		kinds = append(kinds, c.kind)
	}
	if got := slices.Sorted(maps.Keys(warningParts)); !slices.Equal(got, slices.Sorted(slices.Values(kinds))) {
		t.Errorf("warningParts maps %v, want exactly %v", got, kinds)
	}
	if len(warningParts) != 7 {
		t.Errorf("warningParts holds %d kinds, want 7", len(warningParts))
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, ok := warningParts[c.kind]
			if !ok {
				t.Fatalf("warningParts has no part for %v", c.kind)
			}
			if p.name != c.part {
				t.Errorf("%v is mapped to %s, want %s", c.kind, p.name, c.part)
			}
			if p.how == "" {
				t.Fatalf("the part %s has no how", p.name)
			}
			for _, count := range []int{1, 2} {
				text := warningText(commander.Warning{Kind: c.kind, Count: count})
				why, how, ok := strings.Cut(text, " "+p.how)
				if !ok || how != "" {
					t.Errorf("warning %q does not end with its part's how %q", text, p.how)
				}
				// The why says what is wrong, ends a sentence, and words no
				// action of its own: the part's how is not in it.
				if why == "" || !strings.HasSuffix(why, ".") || strings.Contains(why, p.how) {
					t.Errorf("warning %q has no sentence of its own before the how", text)
				}
			}
			// The same words are the part's how_to_get_it in not_known.
			if got := p.missing(commander.NotInJournals).HowToGetIt; got != p.how {
				t.Errorf("not_known gives how_to_get_it %q, want %q", got, p.how)
			}
		})
	}

	t.Run("no_other_kind_ends_with_a_how", func(t *testing.T) {
		// Every other kind is its why alone.
		for k := commander.WarningKind(1); !strings.HasPrefix(k.String(), "unknown"); k++ {
			if _, ok := warningParts[k]; ok {
				continue
			}
			w := commander.Warning{Kind: k, Count: 2, File: commander.StatusSideFile}
			if got, want := warningText(w), warningWhy(w); got != want {
				t.Errorf("warning of %v = %q, want its why alone %q", k, got, want)
			}
		}
	})
}
