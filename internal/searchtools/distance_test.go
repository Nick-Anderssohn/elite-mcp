package searchtools_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// systemDistance is the tool's name, as a client calls it.
const systemDistance = "system_distance"

// Three systems by the game's names, with the coordinates Spansh gives them.
var (
	solSystem     = search.System{ID: 10477373803, Name: "Sol"}
	achenarSystem = search.System{Name: "Achenar", X: 67.5, Y: -119.46875, Z: 24.84375}
	coloniaSystem = search.System{Name: "Colonia", X: -9530.5, Y: -910.28125, Z: 19808.125}
)

// distanceOf is the answer search.Service gives for from and to at rangeLY,
// worked out by the domain's own functions.
func distanceOf(from, to search.System, rangeLY float64) search.SystemDistance {
	ly := from.DistanceTo(to)
	return search.SystemDistance{From: from, To: to, LY: ly, JumpRangeLY: rangeLY, MinJumps: search.MinJumps(ly, rangeLY)}
}

func TestSystemDistanceBuildsQuery(t *testing.T) {
	cases := []struct {
		name  string
		args  map[string]any // over {"from_system": "Sol", "to_system": "Achenar"}
		check func(t *testing.T, q search.DistanceQuery)
	}{
		{"from_system", nil, func(t *testing.T, q search.DistanceQuery) {
			if q.From != "Sol" {
				t.Errorf("From = %q, want Sol", q.From)
			}
		}},
		{"to_system", nil, func(t *testing.T, q search.DistanceQuery) {
			if q.To != "Achenar" {
				t.Errorf("To = %q, want Achenar", q.To)
			}
		}},
		{"names_as_written", map[string]any{"from_system": " sol ", "to_system": "achenar"}, func(t *testing.T, q search.DistanceQuery) {
			// The tool passes the caller's text on; the service resolves it.
			if q.From != " sol " || q.To != "achenar" {
				t.Errorf("From, To = %q, %q; want %q, %q", q.From, q.To, " sol ", "achenar")
			}
		}},
		{"jump_range_ly", map[string]any{"jump_range_ly": 42.5}, func(t *testing.T, q search.DistanceQuery) {
			if q.JumpRangeLY != 42.5 {
				t.Errorf("JumpRangeLY = %v, want 42.5", q.JumpRangeLY)
			}
		}},
		{"jump_range_at_least", map[string]any{"jump_range_ly": search.MinJumpRangeLY}, func(t *testing.T, q search.DistanceQuery) {
			if q.JumpRangeLY != search.MinJumpRangeLY {
				t.Errorf("JumpRangeLY = %v, want %v", q.JumpRangeLY, search.MinJumpRangeLY)
			}
		}},
		{"absent_range", nil, func(t *testing.T, q search.DistanceQuery) {
			if q.JumpRangeLY != 0 {
				t.Errorf("JumpRangeLY = %v, want 0, which means not given", q.JumpRangeLY)
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeSearcher{distance: distanceOf(solSystem, achenarSystem, 0)}
			cs, _ := connect(t, fake, fixedNow)
			args := map[string]any{"from_system": "Sol", "to_system": "Achenar"}
			for k, v := range c.args {
				args[k] = v
			}
			mcptest.Answer(t, callTool(t, cs, systemDistance, args))
			c.check(t, fake.lastDistanceQuery(t))
		})
	}
}

func TestSystemDistanceBuildsOutput(t *testing.T) {
	cases := []struct {
		name string
		args map[string]any
		d    search.SystemDistance
		want map[string]any // without data_source, which is checked apart
	}{
		{
			name: "without_range",
			// The caller's spelling; the answer has the source's.
			args: map[string]any{"from_system": "sol", "to_system": "ACHENAR"},
			d:    distanceOf(solSystem, achenarSystem, 0),
			want: map[string]any{"from_system": "Sol", "to_system": "Achenar", "distance_ly": 139.45},
		},
		{
			name: "with_range",
			args: map[string]any{"from_system": "Sol", "to_system": "Colonia", "jump_range_ly": 60},
			d:    distanceOf(solSystem, coloniaSystem, 60),
			want: map[string]any{"from_system": "Sol", "to_system": "Colonia", "distance_ly": 22000.47, "min_jumps": 367.0},
		},
		{
			// A count of 0 is still a count: present, because a range was
			// given.
			name: "same_system_with_range",
			args: map[string]any{"from_system": "Sol", "to_system": "sol", "jump_range_ly": 60},
			d:    distanceOf(solSystem, solSystem, 60),
			want: map[string]any{"from_system": "Sol", "to_system": "Sol", "distance_ly": 0.0, "min_jumps": 0.0},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cs, logs := connect(t, &fakeSearcher{distance: c.d}, fixedNow)
			_, got := mcptest.Answer(t, callTool(t, cs, systemDistance, c.args))
			ds, _ := got["data_source"].(string)
			if !strings.Contains(ds, "Spansh") || !strings.Contains(ds, "coordinates") {
				t.Errorf("data_source = %q, want it to name Spansh and the coordinates", ds)
			}
			// Coordinates do not change, so the answer does not say its data
			// can be old.
			if strings.Contains(ds, "old") || strings.Contains(ds, "players") {
				t.Errorf("data_source = %q says the data can be old; coordinates do not change", ds)
			}
			delete(got, "data_source")
			if !reflect.DeepEqual(got, c.want) {
				gb, _ := json.MarshalIndent(got, "", "  ")
				wb, _ := json.MarshalIndent(c.want, "", "  ")
				t.Errorf("output:\n%s\nwant:\n%s", gb, wb)
			}
			if s := fmt.Sprint(got); strings.Contains(s, "10477373803") {
				t.Errorf("output carries an id: %v", got)
			}
			if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["outcome"] != "ok" {
				t.Errorf("log lines = %v, want one with outcome ok", recs)
			}
		})
	}

	// The count comes from the distance as it is. Where the two-decimal
	// figure would give another count, distance_ly is shown as it is, so the
	// two never disagree; where it gives the same count, it is rounded.
	t.Run("rounding_keeps_the_count", func(t *testing.T) {
		origin := search.System{Name: "Sol"}
		for _, c := range []struct {
			x          float64 // the other system's X; Y and Z are 0
			wantShown  float64
			wantJumps  float64
			unrounded  bool
			rangeLY    float64
			wantReason string
		}{
			// 120.004 ly needs 3 jumps of 60; 120.00 would need 2.
			{x: 120.004, wantShown: 120.004, wantJumps: 3, unrounded: true, rangeLY: 60, wantReason: "rounding would drop a jump"},
			// 119.996 ly and 120.00 both need 2 jumps of 60.
			{x: 119.996, wantShown: 120, wantJumps: 2, rangeLY: 60, wantReason: "rounding keeps the count"},
			// Without a range there is no count to keep.
			{x: 120.004, wantShown: 120, rangeLY: 0, wantReason: "no range"},
		} {
			d := distanceOf(origin, search.System{Name: "Example", X: c.x}, c.rangeLY)
			args := map[string]any{"from_system": "Sol", "to_system": "Example"}
			if c.rangeLY > 0 {
				args["jump_range_ly"] = c.rangeLY
			}
			cs, _ := connect(t, &fakeSearcher{distance: d}, fixedNow)
			_, got := mcptest.Answer(t, callTool(t, cs, systemDistance, args))
			want := c.wantShown
			if c.unrounded {
				want = d.LY
			}
			if got["distance_ly"] != want {
				t.Errorf("%s: distance_ly = %v, want %v", c.wantReason, got["distance_ly"], want)
			}
			jumps, has := got["min_jumps"]
			if c.rangeLY == 0 {
				if has {
					t.Errorf("%s: min_jumps = %v, want it absent", c.wantReason, jumps)
				}
				continue
			}
			if jumps != c.wantJumps {
				t.Errorf("%s: min_jumps = %v, want %v", c.wantReason, jumps, c.wantJumps)
			}
			// What the answer shows agrees with itself.
			if shown, _ := got["distance_ly"].(float64); float64(search.MinJumps(shown, c.rangeLY)) != jumps {
				t.Errorf("%s: distance_ly %v at %v ly needs %d jumps, but min_jumps is %v",
					c.wantReason, shown, c.rangeLY, search.MinJumps(shown, c.rangeLY), jumps)
			}
		}
	})
}

// TestUnknownSystemTextNamesTheArgument checks that the text for an unknown
// system names the argument the name came from, with the lookup's names: the
// reference system in a search tool, and either end in system_distance.
func TestUnknownSystemTextNamesTheArgument(t *testing.T) {
	for _, c := range []struct {
		name  string
		tool  string
		args  map[string]any
		field string // the Go field search.Service names
		arg   string // the property the text must name
	}{
		{"reference_system", findStars, map[string]any{"reference_system": "Shinrata Dezra"}, "ReferenceSystem", "reference_system"},
		{"from_system", systemDistance, map[string]any{"from_system": "Shinrata Dezra", "to_system": "Sol"}, "From", "from_system"},
		{"to_system", systemDistance, map[string]any{"from_system": "Sol", "to_system": "Shinrata Dezra"}, "To", "to_system"},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, k := range []struct {
				name       string
				candidates []string
				want       string
			}{
				{"candidates", []string{"Shinrarta Dezhra"},
					`No system is named exactly "Shinrata Dezra". Spansh offered these names instead: "Shinrarta Dezhra". ` +
						`If one of them is the system the user meant, call again with it as ` + c.arg + `; otherwise check the spelling with the user.`},
				{"no_candidates", nil,
					`No system is named exactly "Shinrata Dezra", and Spansh offered no similar names. ` +
						`Check the spelling of ` + c.arg + ` with the user and call again.`},
			} {
				t.Run(k.name, func(t *testing.T) {
					err := &search.UnknownSystemError{Field: c.field, Name: "Shinrata Dezra", Candidates: k.candidates}
					cs, logs := connect(t, &fakeSearcher{err: err}, fixedNow)
					res := callTool(t, cs, c.tool, c.args)
					if !res.IsError {
						t.Fatalf("result is not an error: %s", mcptest.OnlyText(t, res))
					}
					if got := mcptest.OnlyText(t, res); got != k.want {
						t.Errorf("text = %q\nwant   %q", got, k.want)
					}
					if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["level"] != "INFO" {
						t.Errorf("log lines = %v, want one at info level", recs)
					}
				})
			}
		})
	}
}

// TestSystemDistanceErrorWording checks the wording of each kind of error a
// system_distance call can reach.
func TestSystemDistanceErrorWording(t *testing.T) {
	// The schema keeps a range below the least out, so the domain's own
	// rejection of one reaches the tool only from a fake.
	_, belowMin := search.DistanceQuery{From: "Sol", To: "Achenar", JumpRangeLY: 0.5}.Normalize()
	if belowMin == nil {
		t.Fatal("Normalize accepted a jump range of 0.5")
	}
	sol := map[string]any{"from_system": "Sol", "to_system": "Achenar"}
	cases := []struct {
		name      string
		args      map[string]any
		err       error
		want      string
		wantLevel string
	}{
		{
			// A blank from_system means the player's system, which this
			// server, given no way to read it, cannot supply.
			name: "blank_from_system",
			args: map[string]any{"from_system": "  ", "to_system": "Achenar"},
			want: `No from_system was named, and the server cannot supply the system the player is in: ` +
				`this server was started with no way to read the player's position. ` +
				`Ask the user which system to start from, and call again with it as from_system.`,
			wantLevel: "INFO",
		},
		{
			name:      "blank_to_system",
			args:      map[string]any{"from_system": "Sol", "to_system": ""},
			want:      `The argument to_system has the value "", which is empty, and a value is required. Give it a value and call again.`,
			wantLevel: "INFO",
		},
		{
			name:      "range_below_minimum",
			args:      sol,
			err:       belowMin,
			want:      `The argument jump_range_ly has the value "0.5", which is below the least value allowed. Use a value no lower than the minimum the tool's input schema gives, or leave it out.`,
			wantLevel: "INFO",
		},
		{
			name:      "unknown_from_system",
			args:      map[string]any{"from_system": "Sool", "to_system": "Achenar"},
			err:       &search.UnknownSystemError{Field: "From", Name: "Sool", Candidates: []string{"Sol", "Solati"}},
			want:      `No system is named exactly "Sool". Spansh offered these names instead: "Sol", "Solati". If one of them is the system the user meant, call again with it as from_system; otherwise check the spelling with the user.`,
			wantLevel: "INFO",
		},
		{
			name:      "unknown_to_system",
			args:      map[string]any{"from_system": "Sol", "to_system": "Achenr"},
			err:       &search.UnknownSystemError{Field: "To", Name: "Achenr"},
			want:      `No system is named exactly "Achenr", and Spansh offered no similar names. Check the spelling of to_system with the user and call again.`,
			wantLevel: "INFO",
		},
		{
			name:      "source_unavailable",
			args:      sol,
			err:       &search.SourceUnavailableError{Source: "spansh", RetryLater: true, Err: errors.New("HTTP status 503")},
			want:      "Spansh could not be reached, or is limiting requests, so the search did not run. Try again shortly.",
			wantLevel: "INFO",
		},
		{
			name: "source_contract",
			args: sol,
			err:  &search.SourceContractError{Source: "spansh", Detail: "the system lookup answer does not decode"},
			want: "Spansh returned something that does not match the search, so nothing is shown. " +
				"Its search format may have changed. The details are in the server's log; tell the user, so they can check it.",
			wantLevel: "WARN",
		},
		{
			name:      "unexpected",
			args:      sol,
			err:       errors.New("search: something no one planned for"),
			want:      toolkit.GenericFailure,
			wantLevel: "ERROR",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cs, logs := connect(t, &fakeSearcher{err: c.err}, fixedNow)
			res := callTool(t, cs, systemDistance, c.args)
			if !res.IsError {
				t.Fatalf("result is not an error: %s", mcptest.OnlyText(t, res))
			}
			if got := mcptest.OnlyText(t, res); got != c.want {
				t.Errorf("text = %q\nwant   %q", got, c.want)
			}
			if res.StructuredContent != nil {
				t.Errorf("an error result has structured content: %v", res.StructuredContent)
			}
			if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["outcome"] != "error" || recs[0]["level"] != c.wantLevel {
				t.Errorf("log lines = %v, want one with outcome error at level %s", recs, c.wantLevel)
			}
		})
	}

	// Every field name the domain gives a distance query error has a property
	// to name, and every problem it reports has its own text, so no wording
	// falls back to a Go name or to the text for an unknown problem.
	for _, q := range []search.DistanceQuery{
		{From: "", To: "Sol"},
		{From: "Sol", To: " "},
		{From: "Sol", To: "Achenar", JumpRangeLY: -1},
		{From: "Sol", To: "Achenar", JumpRangeLY: math.NaN()},
		{From: "Sol", To: "Achenar", JumpRangeLY: math.Inf(1)},
		{From: "Sol", To: "Achenar", JumpRangeLY: math.Nextafter(search.MinJumpRangeLY, 0)},
	} {
		_, err := q.Normalize()
		if err == nil {
			t.Errorf("Normalize accepted %+v", q)
			continue
		}
		cs, _ := connect(t, &fakeSearcher{err: err}, fixedNow)
		text := mcptest.OnlyText(t, callTool(t, cs, systemDistance, sol))
		field := err.(*search.InvalidQueryError).Field
		if !strings.HasPrefix(text, "The argument ") || strings.Contains(text, "argument "+field+" ") {
			t.Errorf("the wording of %v names the Go field: %s", err, text)
		}
		if strings.Contains(text, "is not valid (") {
			t.Errorf("the problem of %v has no text of its own: %s", err, text)
		}
	}
}

// testDistanceSchemaComesFromDomain is TestSchemaComesFromDomain for
// system_distance.
func testDistanceSchemaComesFromDomain(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{distance: distanceOf(solSystem, achenarSystem, 0)}, fixedNow)
	schema := viewOf(t, listedToolNamed(t, cs, systemDistance).InputSchema)
	props := schema.Properties

	// from_system is optional: left out, the distance is measured from the
	// player's system.
	if !reflect.DeepEqual(schema.Required, []string{"to_system"}) {
		t.Errorf("required = %v, want [to_system]", schema.Required)
	}
	for _, name := range []string{"from_system", "to_system"} {
		if p := props[name]; p.Type != "string" || p.Enum != nil || p.Default != nil {
			t.Errorf("%s = %+v, want a free string with no default", name, p)
		}
	}
	r := props["jump_range_ly"]
	if r.Type != "number" {
		t.Errorf("jump_range_ly type = %v, want number", r.Type)
	}
	if r.Minimum == nil || *r.Minimum != search.MinJumpRangeLY {
		t.Errorf("jump_range_ly minimum = %v, want %v", r.Minimum, search.MinJumpRangeLY)
	}
	if r.ExclusiveMinimum != nil || r.Maximum != nil || r.Default != nil {
		t.Errorf("jump_range_ly = %+v, want only a minimum, and no default: absent means not given", r)
	}
	// The least range the schema allows is one the domain accepts, and
	// anything below it but above 0 the domain rejects.
	if _, err := (search.DistanceQuery{From: "Sol", To: "Sol", JumpRangeLY: *r.Minimum}).Normalize(); err != nil {
		t.Errorf("the domain rejects the schema's least range %v: %v", *r.Minimum, err)
	}
	if _, err := (search.DistanceQuery{From: "Sol", To: "Sol", JumpRangeLY: math.Nextafter(*r.Minimum, 0)}).Normalize(); err == nil {
		t.Errorf("the domain accepts a range below the schema's least, %v", *r.Minimum)
	}
	if len(props) != 3 {
		t.Errorf("input has %d properties, want 3: %v", len(props), props)
	}
}

// testDistanceDescriptionRules is TestDescriptionRules for system_distance.
func testDistanceDescriptionRules(t *testing.T) {
	fake := &fakeSearcher{distance: distanceOf(solSystem, coloniaSystem, 60)}
	player := atHome()
	cs, _ := connectWithPlayer(t, fake, fixedNow, player.system)
	d := listedToolNamed(t, cs, systemDistance).Description

	if len(d) >= 4000 {
		t.Errorf("description is %d characters, want under 4000", len(d))
	}
	// The first system may be left out, so the first sentence no longer
	// says both are named.
	if !strings.HasPrefix(d, "Measures the straight-line distance in light years between two Elite Dangerous star systems, "+
		"the first of which may be left out for the system the player is in") {
		t.Errorf("description does not start with what the tool does: %q", d)
	}
	body, examples, ok := strings.Cut(d, "\nExample: ")
	if !ok {
		t.Fatalf("description does not end with an example call: %q", d)
	}
	if n := strings.Count(body, ". ") + 1; n < 4 || !strings.HasSuffix(body, ".") {
		t.Errorf("description body has %d sentences, want at least 4 ending in a full stop: %q", n, body)
	}
	for _, want := range []string{
		"when jump_range_ly is given, min_jumps",        // what the range adds
		"not a route planner",                           // what the tool is not
		"from_system may be left out", "sent to spansh", // where a distance starts
		"for a station, name the system it is in",
		"spansh",
	} {
		if !strings.Contains(strings.ToLower(body), want) {
			t.Errorf("description does not say %q", want)
		}
	}

	// Two examples, each a call the tool accepts: the first names both
	// systems and gives a jump range; the second names only to_system, and
	// measures from the player's system.
	lines := strings.Split(examples, "\nExample: ")
	if len(lines) != 2 {
		t.Fatalf("description has %d examples, want 2: %q", len(lines), examples)
	}
	var args map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &args); err != nil {
		t.Fatalf("the first example is not a JSON object: %v: %q", err, lines[0])
	}
	_, got := mcptest.Answer(t, callTool(t, cs, systemDistance, args))
	q := fake.lastDistanceQuery(t)
	if q.From == "" || q.To == "" || q.JumpRangeLY <= 0 {
		t.Errorf("the first example asks for %+v, want two systems and a jump range", q)
	}
	if _, ok := got["min_jumps"]; !ok {
		t.Errorf("the first example's answer has no min_jumps: %v", got)
	}

	args = nil
	if err := json.Unmarshal([]byte(lines[1]), &args); err != nil {
		t.Fatalf("the second example is not a JSON object: %v: %q", err, lines[1])
	}
	if _, ok := args["from_system"]; ok {
		t.Errorf("the second example names from_system: %q", lines[1])
	}
	_, got = mcptest.Answer(t, callTool(t, cs, systemDistance, args))
	if got["from_is_player_location"] != true || player.callCount() != 1 {
		t.Errorf("the second example does not measure from the player's system: %v", got)
	}
}

// TestSystemDistanceDescriptionQualifiesMinJumps checks that the description
// says what min_jumps counts and both ways a real route differs from it, so
// that it never reads as a bound it is not.
func TestSystemDistanceDescriptionQualifiesMinJumps(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	d := listedToolNamed(t, cs, systemDistance).Description

	t.Run("no_jump_longer_than_the_range", func(t *testing.T) {
		s := sentenceStarting(t, d, "min_jumps counts")
		if !strings.Contains(s, "in a straight line") || !strings.Contains(s, "none longer than jump_range_ly") {
			t.Errorf("the sentence on what min_jumps counts does not say straight-line jumps none longer than the range: %q", s)
		}
	})
	t.Run("can_need_more", func(t *testing.T) {
		s := sentenceStarting(t, d, "A real route")
		if !strings.Contains(s, "from star to star") || !strings.Contains(s, "can need more jumps") {
			t.Errorf("the sentence on a real route does not say it can need more jumps: %q", s)
		}
	})
	t.Run("boost_can_need_fewer", func(t *testing.T) {
		s := sentenceStarting(t, d, "A boost")
		for _, want := range []string{"neutron star", "white dwarf", "longer than the range", "can need fewer"} {
			if !strings.Contains(s, want) {
				t.Errorf("the sentence on boosts does not say %q: %q", want, s)
			}
		}
		// With boosts, min_jumps is not a lower bound.
		if strings.Contains(strings.ToLower(d), "lower bound") || strings.Contains(strings.ToLower(d), "at least") {
			t.Errorf("the description calls min_jumps a bound: %q", d)
		}
	})
}

// testDistanceLargestAnswerFitsBudget is TestLargestAnswerFitsBudget for
// system_distance: both names longer than any in the game, a range given so
// that min_jumps is present, and a distance shown unrounded, at its widest.
func testDistanceLargestAnswerFitsBudget(t *testing.T) {
	long := strings.Repeat("W", 60)
	// Rounded, 99999.004123456789 ly would need a jump fewer at 1 ly, so it
	// is shown with every digit.
	ly := 99999.004123456789
	d := search.SystemDistance{
		From: search.System{ID: math.MaxUint64, Name: long}, To: search.System{ID: math.MaxUint64, Name: long},
		LY: ly, JumpRangeLY: search.MinJumpRangeLY, MinJumps: search.MinJumps(ly, search.MinJumpRangeLY),
	}
	cs, _ := connect(t, &fakeSearcher{distance: d}, fixedNow)
	text, got := mcptest.Answer(t, callTool(t, cs, systemDistance, map[string]any{
		"from_system": long, "to_system": long, "jump_range_ly": search.MinJumpRangeLY,
	}))
	if got["distance_ly"] != ly {
		t.Fatalf("distance_ly = %v, want %v unrounded, the widest", got["distance_ly"], ly)
	}
	if _, ok := got["min_jumps"]; !ok {
		t.Fatalf("the answer has no min_jumps: %v", got)
	}
	t.Logf("largest answer: %d characters of a budget of %d", len(text), toolkit.ResultBudgetChars)
	if len(text) > toolkit.ResultBudgetChars {
		t.Errorf("largest answer is %d characters, over the budget of %d", len(text), toolkit.ResultBudgetChars)
	}
}
