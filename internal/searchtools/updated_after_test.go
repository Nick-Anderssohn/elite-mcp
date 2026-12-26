package searchtools_test

import (
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// updatedAfterSearches are the six searches that take updated_after, each with
// the schema text of the argument and the time its last query holds.
var updatedAfterSearches = []struct {
	tool string
	text string
	last func(*testing.T, *fakeSearcher) time.Time
}{
	{findStations, updatedAfterText, stationUpdatedAfter},
	{findCommodityMarkets, updatedAfterText, stationUpdatedAfter},
	{findShipsAndModules, updatedAfterText, stationUpdatedAfter},
	{findBodies, updatedAfterTextOf("bodies"), func(t *testing.T, f *fakeSearcher) time.Time { return f.lastBodyQuery(t).UpdatedAfter }},
	{findStars, updatedAfterTextOf("stars"), func(t *testing.T, f *fakeSearcher) time.Time { return f.lastStarQuery(t).UpdatedAfter }},
	{findSystems, updatedAfterTextOf("systems"), func(t *testing.T, f *fakeSearcher) time.Time { return f.lastSystemQuery(t).UpdatedAfter }},
}

func stationUpdatedAfter(t *testing.T, f *fakeSearcher) time.Time { return f.lastQuery(t).UpdatedAfter }

// updatedAfterTextOf is the schema text of updated_after in a search for many,
// whose rows give the time it filters on.
func updatedAfterTextOf(many string) string {
	return "Only " + many + " whose record Spansh last updated at or after this time and no later than now, " +
		"so a record dated in the future is left out. A row gives that time as updated_at. " +
		"Give a time with its zone, for example 2026-12-09T07:00:00Z, " +
		"or a date, for example 2026-12-09, read as the start of that day in UTC. A time later than now is refused."
}

// TestUpdatedAfterInEveryTool checks that updated_after is one rule in the six
// searches: how a value is read, the two refusals, which read no journal file
// and send nothing, the argument's name in a refusal of the domain's, the hint
// of an empty answer, and the text, which names the tool's own record.
func TestUpdatedAfterInEveryTool(t *testing.T) {
	const hint = "give an earlier updated_after or leave it out"
	for _, s := range updatedAfterSearches {
		t.Run(s.tool, func(t *testing.T) {
			given := func(value string) map[string]any { return map[string]any{"updated_after": value} }

			for _, c := range []struct {
				name, value string
				want        time.Time
			}{
				{"a_time", "2026-12-09T07:00:00+02:00", time.Date(2026, 12, 9, 5, 0, 0, 0, time.UTC)},
				{"a_padded_date", " 2026-12-09 ", time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)},
				{"now", "3311-03-14T12:00:00Z", fixedNow},
				{"blank", "  ", time.Time{}},
			} {
				f := answering("Sol")
				cs, _ := connect(t, f, fixedNow)
				args := namedArgs(s.tool, "Sol")
				maps.Copy(args, given(c.value))
				_, got := mcptest.Answer(t, callTool(t, cs, s.tool, args))
				if after := s.last(t, f); !after.Equal(c.want) || after.IsZero() != c.want.IsZero() {
					t.Errorf("%s: UpdatedAfter = %v, want %v", c.name, after, c.want)
				}
				// The page is empty, so it has a hint, which names the
				// argument only when it narrowed the search.
				text, _ := got["hint"].(string)
				if n := strings.Count(text, hint); text == "" || n != map[bool]int{true: 1}[!c.want.IsZero()] {
					t.Errorf("%s: hint %q says %q %d times", c.name, text, hint, n)
				}
			}

			for _, c := range []struct{ value, want string }{
				{"yesterday", updatedAfterNotATime("yesterday")},
				{"2026-12-09T07:00:00", updatedAfterNotATime("2026-12-09T07:00:00")},
				{"3311-03-14T12:00:01Z", updatedAfterLater("3311-03-14T12:00:01Z")},
			} {
				f, player := answering(playerHome), atHome()
				cs, _ := connectWithPlayer(t, f, fixedNow, player.system)
				if got := errorResultText(t, callTool(t, cs, s.tool, argsFor(s.tool, given(c.value)))); got != c.want {
					t.Errorf("refusal = %q\nwant      %q", got, c.want)
				}
				if n, asked := player.callCount(), f.startsOf(); n != 0 || len(asked) != 0 {
					t.Errorf("with %q the player's system was asked for %d times and the searcher asked %v, want neither", c.value, n, asked)
				}
			}

			f := &fakeSearcher{err: &search.InvalidQueryError{Field: "UpdatedAfter", Problem: search.ProblemNotInSet, Value: "Example"}}
			cs, _ := connect(t, f, fixedNow)
			if got := errorResultText(t, callTool(t, cs, s.tool, namedArgs(s.tool, "Sol"))); !strings.HasPrefix(got, "The argument updated_after has") {
				t.Errorf("a refusal of the domain's does not name the argument: %q", got)
			}

			tool := listedToolNamed(t, cs, s.tool)
			if got, _ := propertyDescription(t, tool, "updated_after"); got != s.text {
				t.Errorf("the text of updated_after is\n%q\nwant\n%q", got, s.text)
			}
			if p := viewOf(t, tool.InputSchema).Properties["updated_after"]; p.Type != "string" || p.Enum != nil || p.Default != nil {
				t.Errorf("updated_after = %+v, want a free string with no default", p)
			}
		})
	}
}
