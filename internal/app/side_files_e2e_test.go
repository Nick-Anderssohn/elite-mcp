package app

import (
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// TestSideFilesTheServerCannotUse checks, end to end through the real
// reader, the answer of each tool that reads a side file when that file is
// whole and its decoder refuses it: the answer carries the warning that the
// file is complete and this version of the server cannot read it, naming the
// file, and none that says the game was rewriting it; plotted_route lists
// the route as not known and does not answer that no route is plotted; and
// current_market lists the market as not known.
func TestSideFilesTheServerCannotUse(t *testing.T) {
	start := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	written := start.Add(5 * time.Minute)
	askedAt := start.Add(10 * time.Minute)

	stop := journaltest.DefaultRoute[0]
	stop.Omit = []string{"StarSystem"}
	for _, c := range []struct {
		tool, file, content string
		// check holds what the tool's answer says beside the warning.
		check func(t *testing.T, got map[string]any)
	}{
		{
			tool: "commander_status", file: journaltest.StatusFile,
			content: journaltest.Status{At: written, Omit: []string{"timestamp"}}.Line(),
			check: func(t *testing.T, got map[string]any) {
				const why = "The game writes it only while it runs, and it has not written it, or its Status.json could not be used; " +
					"the warnings say why when there is a reason."
				if w := notKnownWhy(got, "legal_state"); w != why {
					t.Errorf("not_known's why of legal_state = %v, want %q; not_known: %v", w, why, got["not_known"])
				}
			},
		},
		{
			tool: "ship_loadout", file: journaltest.ModulesInfoFile,
			content: journaltest.ModulesInfo{At: written, Modules: []journaltest.ModuleDraw{
				{Item: "int_lifesupport_size1_class1", Power: 0.25, Omit: []string{"Slot"}},
			}}.Content(),
			check: func(t *testing.T, got map[string]any) {
				if !notKnownNames(got, "power.draw_mw") {
					t.Errorf("not_known does not name power.draw_mw: %v", got["not_known"])
				}
			},
		},
		{
			tool: "plotted_route", file: journaltest.NavRouteFile,
			content: journaltest.NavRoute{At: written, Route: []journaltest.RouteStop{stop}}.Content(),
			check: func(t *testing.T, got map[string]any) {
				if !notKnownNames(got, "route") {
					t.Errorf("not_known does not name route: %v", got["not_known"])
				}
				if has, ok := got["has_route"]; ok {
					t.Errorf("has_route = %v, and the route is not known: no route plotted is not the answer", has)
				}
			},
		},
		{
			tool: "ship_cargo", file: journaltest.CargoFile,
			content: journaltest.Cargo{At: written, Inventory: []journaltest.CargoItem{{Count: 1, Omit: []string{"Name"}}}}.Content(),
		},
		{
			tool: "current_market", file: journaltest.MarketFile,
			content: journaltest.Market{At: written, Items: []journaltest.MarketItem{{ID: 1, Omit: []string{"Name"}}}}.Content(),
			check: func(t *testing.T, got map[string]any) {
				if !notKnownNames(got, "market") {
					t.Errorf("not_known does not name market: %v", got["not_known"])
				}
			},
		},
	} {
		t.Run(c.tool, func(t *testing.T) {
			mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
				f := journaltest.New(t)
				f.Journal(journaltest.Name(start, 1),
					journaltest.Fileheader{At: start}.Line(),
					journaltest.Commander{At: start.Add(5 * time.Second)}.Line(),
					journaltest.LoadGame{At: start.Add(5 * time.Second)}.Line(),
					journaltest.Location{At: start.Add(10 * time.Second), Docked: true}.Line(),
					journaltest.Missions{At: start.Add(15 * time.Second)}.Line(),
					journaltest.Loadout{At: start.Add(16 * time.Second)}.Line(),
				)
				f.WriteSide(c.file, c.content)
				cs, _ := connectToJournals(t, f.Dir(), askedAt, p)
				_, got := mcptest.Answer(t, callTool(t, cs, c.tool, map[string]any{}))

				want := "The game's " + c.file + " file is complete, and this version of the server cannot read it: " +
					"it lacks something the server requires, or holds a value of a kind the server does not expect. " +
					"What the file supplies is from the journal, or not known. " +
					"Asking again will not change that until the game writes the file again; if it stays so, the server must be updated to read it."
				warnings, _ := got["warnings"].([]any)
				found := false
				for _, w := range warnings {
					s, _ := w.(string)
					if s == want {
						found = true
					}
					if strings.Contains(s, "was being rewritten") {
						t.Errorf("a warning says the file was being rewritten: %q", s)
					}
				}
				if !found {
					t.Errorf("warnings %q, want %q", warnings, want)
				}
				if c.check != nil {
					c.check(t, got)
				}
			})
		})
	}
}

// notKnownWhy returns the why of the part an answer's not_known names, or
// nil when it names none.
func notKnownWhy(got map[string]any, part string) any {
	list, _ := got["not_known"].([]any)
	for _, e := range list {
		if m, _ := e.(map[string]any); m["part"] == part {
			return m["why"]
		}
	}
	return nil
}
