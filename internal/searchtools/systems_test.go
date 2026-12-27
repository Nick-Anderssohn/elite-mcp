package searchtools_test

import (
	"encoding/json"
	"fmt"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/searchtools"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// findSystems is the tool's name, as a client calls it.
const findSystems = "find_systems"

// emptySystemPage is a page from Sol with no rows, which answers any call.
func emptySystemPage() search.SystemPage {
	return search.SystemPage{Reference: search.System{Name: "Sol"}, Limit: search.DefaultLimit}
}

func TestFindSystemsBuildsQuery(t *testing.T) {
	cases := []struct {
		name  string
		args  map[string]any // over {"reference_system": "Sol"}
		check func(t *testing.T, q search.SystemQuery)
	}{
		{"reference_system", nil, func(t *testing.T, q search.SystemQuery) {
			if q.ReferenceSystem != "Sol" {
				t.Errorf("ReferenceSystem = %q, want Sol", q.ReferenceSystem)
			}
		}},
		{"max_distance_ly", map[string]any{"max_distance_ly": 42.5}, func(t *testing.T, q search.SystemQuery) {
			if q.MaxDistanceLY != 42.5 {
				t.Errorf("MaxDistanceLY = %v, want 42.5", q.MaxDistanceLY)
			}
		}},
		{"allegiance", map[string]any{"allegiance": []string{"empire", "pilots_federation"}}, func(t *testing.T, q search.SystemQuery) {
			if want := []search.Allegiance{search.AllegianceEmpire, search.AllegiancePilotsFederation}; !reflect.DeepEqual(q.Allegiances, want) {
				t.Errorf("Allegiances = %v, want %v", q.Allegiances, want)
			}
		}},
		{"security", map[string]any{"security": []string{"high", "anarchy"}}, func(t *testing.T, q search.SystemQuery) {
			if want := []search.Security{search.SecurityHigh, search.SecurityAnarchy}; !reflect.DeepEqual(q.Securities, want) {
				t.Errorf("Securities = %v, want %v", q.Securities, want)
			}
		}},
		{"government", map[string]any{"government": []string{"criminal", "none"}}, func(t *testing.T, q search.SystemQuery) {
			if want := []search.Government{search.GovernmentCriminal, search.GovernmentNone}; !reflect.DeepEqual(q.Governments, want) {
				t.Errorf("Governments = %v, want %v", q.Governments, want)
			}
		}},
		{"primary_economy", map[string]any{"primary_economy": []string{"high_tech", "refinery"}}, func(t *testing.T, q search.SystemQuery) {
			if want := []search.Economy{search.EconomyHighTech, search.EconomyRefinery}; !reflect.DeepEqual(q.PrimaryEconomies, want) {
				t.Errorf("PrimaryEconomies = %v, want %v", q.PrimaryEconomies, want)
			}
		}},
		{"faction_states", map[string]any{"faction_states": []string{" boom ", "CIVIL WAR"}}, func(t *testing.T, q search.SystemQuery) {
			// The tool passes the caller's text on; the service resolves it.
			if want := []string{" boom ", "CIVIL WAR"}; !reflect.DeepEqual(q.FactionStates, want) {
				t.Errorf("FactionStates = %q, want %q", q.FactionStates, want)
			}
		}},
		{"controlling_power", map[string]any{"controlling_power": []string{"lavigny duval", "Jerome Archer"}}, func(t *testing.T, q search.SystemQuery) {
			if want := []string{"lavigny duval", "Jerome Archer"}; !reflect.DeepEqual(q.ControllingPowers, want) {
				t.Errorf("ControllingPowers = %q, want %q", q.ControllingPowers, want)
			}
		}},
		{"powers", map[string]any{"powers": []string{"lavigny duval", "Jerome Archer"}}, func(t *testing.T, q search.SystemQuery) {
			// The tool passes the caller's text on; the service resolves it.
			if want := []string{"lavigny duval", "Jerome Archer"}; !reflect.DeepEqual(q.Powers, want) {
				t.Errorf("Powers = %q, want %q", q.Powers, want)
			}
			if q.ControllingPowers != nil {
				t.Errorf("ControllingPowers = %q, want none: a Power of the list is not a controlling Power", q.ControllingPowers)
			}
		}},
		{"pledge_role", map[string]any{"pledge_role": "undermining", "role_power": "jerome archer"}, func(t *testing.T, q search.SystemQuery) {
			// The tool passes the caller's Power on; the service resolves it.
			if q.PledgeRole != search.RoleUndermining || q.RolePower != "jerome archer" {
				t.Errorf("PledgeRole, RolePower = %q, %q; want undermining, jerome archer", q.PledgeRole, q.RolePower)
			}
			if q.ControllingPowers != nil || q.Powers != nil || q.PowerStates != nil {
				t.Errorf("the role is passed on as other filters too: %+v", q)
			}
		}},
		{"role_power", map[string]any{"role_power": " jerome archer "}, func(t *testing.T, q search.SystemQuery) {
			// A Power with no role marks the rows and filters nothing.
			if q.RolePower != " jerome archer " || q.PledgeRole != "" {
				t.Errorf("RolePower, PledgeRole = %q, %q; want the text as typed and no role", q.RolePower, q.PledgeRole)
			}
		}},
		{"station_service", map[string]any{"station_service": "market"}, func(t *testing.T, q search.SystemQuery) {
			if q.StationService != search.ServiceMarket {
				t.Errorf("StationService = %q, want market", q.StationService)
			}
		}},
		{"power_state", map[string]any{"power_state": []string{"stronghold", "unoccupied"}}, func(t *testing.T, q search.SystemQuery) {
			if want := []search.PowerState{search.PowerStateStronghold, search.PowerStateUnoccupied}; !reflect.DeepEqual(q.PowerStates, want) {
				t.Errorf("PowerStates = %v, want %v", q.PowerStates, want)
			}
		}},
		{"min_population", map[string]any{"min_population": 5000000000}, func(t *testing.T, q search.SystemQuery) {
			// Above 2^31, so the property is not read as a 32-bit integer.
			if q.MinPopulation != 5000000000 {
				t.Errorf("MinPopulation = %d, want 5000000000", q.MinPopulation)
			}
		}},
		{"sort_by_and_sort_direction", map[string]any{"sort_by": "power_undermining", "sort_direction": "descending"}, func(t *testing.T, q search.SystemQuery) {
			if want := (search.SortOrder[search.SystemOrder]{By: search.SystemOrderPowerUndermining, Direction: search.SortDescending}); q.Sort != want {
				t.Errorf("Sort = %+v, want %+v", q.Sort, want)
			}
		}},
		{"sort_direction_alone", map[string]any{"sort_direction": "descending"}, func(t *testing.T, q search.SystemQuery) {
			// Passed on as given: the default order is the domain's to fill in.
			if want := (search.SortOrder[search.SystemOrder]{Direction: search.SortDescending}); q.Sort != want {
				t.Errorf("Sort = %+v, want %+v", q.Sort, want)
			}
		}},
		{"limit", map[string]any{"limit": search.MaxLimit}, func(t *testing.T, q search.SystemQuery) {
			if q.Limit != search.MaxLimit {
				t.Errorf("Limit = %d, want %d", q.Limit, search.MaxLimit)
			}
		}},
		{"page", map[string]any{"page": 3}, func(t *testing.T, q search.SystemQuery) {
			if q.Page != 3 {
				t.Errorf("Page = %d, want 3", q.Page)
			}
		}},
		{"absent_values", nil, func(t *testing.T, q search.SystemQuery) {
			// Absent values mean "no limit", "any" and "the default".
			// Whether the SDK filled a schema default in or not, the query
			// must normalise to the same as one that gives only the system.
			got, err := q.Normalize()
			if err != nil {
				t.Fatalf("Normalize: %v", err)
			}
			want, err := search.SystemQuery{ReferenceSystem: "Sol"}.Normalize()
			if err != nil {
				t.Fatalf("Normalize: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("normalised query = %+v, want %+v", got, want)
			}
			if q.Allegiances != nil || q.Securities != nil || q.Governments != nil || q.PrimaryEconomies != nil || q.FactionStates != nil || q.ControllingPowers != nil || q.Powers != nil || q.PowerStates != nil || q.MinPopulation != 0 ||
				q.PledgeRole != "" || q.RolePower != "" || q.StationService != "" || q.Sort != (search.SortOrder[search.SystemOrder]{}) {
				t.Errorf("query has a filter that was not asked for: %+v", q)
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeSearcher{systemPage: emptySystemPage()}
			cs, _ := connect(t, fake, fixedNow)
			args := map[string]any{"reference_system": "Sol"}
			for k, v := range c.args {
				args[k] = v
			}
			mcptest.Answer(t, callTool(t, cs, findSystems, args))
			c.check(t, fake.lastSystemQuery(t))
		})
	}
}

// systemsPage returns a three-row page of systems from Sol, holding
// everything a row can show, whatever the call asked for, as search.Service
// returns it after its trim. The first system is a real one with made-up
// factions; the others are made up.
func systemsPage() search.SystemPage {
	// A time zone other than UTC, to show updated_at is written in UTC.
	cet := time.FixedZone("CET", 3600)
	return search.SystemPage{
		Reference: search.System{ID: 10477373803, Name: "Sol"},
		Systems: []search.SystemInfo{
			{
				// Powerplay, a Power in control, and a faction in Boom as its
				// main state, with one more matching faction left out.
				ID: 18263140541865, Name: "Barnard's Star", DistanceLY: 5.95466269510709,
				Allegiance: search.AllegianceIndependent, Government: "Cooperative", Security: search.SecurityMedium,
				PrimaryEconomy: "Refinery", Population: 1256069, ControllingFaction: "Test Faction One",
				Factions: []search.FactionPresence{
					{Name: "Test Faction One", State: "Boom", ActiveStates: []string{"Boom", "Civil Liberty"}, Influence: 0.584585},
				},
				FactionsOmitted:      1,
				ControllingPower:     "Jerome Archer",
				Powers:               []string{"Edmund Mahon", "Jerome Archer"},
				PowersOmitted:        4,
				PowerState:           search.PowerStateStronghold,
				PowerControlProgress: 0.849143,
				PowerReinforcement:   29973,
				PowerUndermining:     150030,
				UpdatedAt:            fixedNow.Add(-(49*time.Hour + 59*time.Minute)).In(cet),
			},
			{
				// No Powerplay at all, nothing Spansh may leave out, and a
				// faction matched only through an active state.
				ID: 1, Name: "Test System", DistanceLY: 7.0,
				Factions: []search.FactionPresence{
					{Name: "Test Faction Two", State: "War", ActiveStates: []string{"Boom"}, Influence: 0.10049},
				},
				// A source clock ahead of ours, within the skew: the row is 0 hours old.
				UpdatedAt: fixedNow.Add(4 * time.Minute),
			},
			{
				// Unoccupied: Powers present, none in control, so none of
				// the three figures; a faction in Boom with no active state.
				ID: 2, Name: "Test System 2", DistanceLY: 9.999,
				Allegiance: search.AllegianceFederation, Government: "Democracy", Security: search.SecurityLow,
				PrimaryEconomy: "Agriculture", Population: 7000, ControllingFaction: "Test Faction Three",
				Factions: []search.FactionPresence{
					{Name: "Test Faction Three", State: "Boom", Influence: 1},
				},
				Powers:     []string{"Yuri Grom"},
				PowerState: search.PowerStateUnoccupied,
				UpdatedAt:  fixedNow.Add(-time.Hour),
			},
		},
		Total: 31, Page: 1, Limit: 3,
	}
}

func TestFindSystemsBuildsOutput(t *testing.T) {
	base := []map[string]any{
		{
			"name": "Barnard's Star", "distance_ly": 5.95, "allegiance": "independent", "security": "medium",
			"government": "Cooperative", "primary_economy": "Refinery", "population": 1256069.0,
			"controlling_faction": "Test Faction One",
			"controlling_power":   "Jerome Archer", "powers": []any{"Edmund Mahon", "Jerome Archer"},
			"powers_omitted": 4.0, "power_state": "stronghold",
			"power_control_percent": 84.9, "power_reinforcement": 29973.0, "power_undermining": 150030.0,
			"updated_at": "3311-03-12T10:01:00Z", "age_hours": 49.0,
		},
		{
			// No allegiance, security, government, economy, controlling
			// faction or Powerplay property: the source gives none.
			"name": "Test System", "distance_ly": 7.0, "population": 0.0,
			"updated_at": "3311-03-14T12:04:00Z", "age_hours": 0.0,
		},
		{
			// Powers and a Power state, but no Power in control, so none of
			// the three figures.
			"name": "Test System 2", "distance_ly": 10.0, "allegiance": "federation", "security": "low",
			"government": "Democracy", "primary_economy": "Agriculture", "population": 7000.0,
			"controlling_faction": "Test Faction Three",
			"powers":              []any{"Yuri Grom"}, "power_state": "unoccupied",
			"updated_at": "3311-03-14T11:00:00Z", "age_hours": 1.0,
		},
	}
	factionPart := []map[string]any{
		{"factions": []any{map[string]any{
			// The system's controlling faction, so it is marked.
			"name": "Test Faction One", "state": "Boom", "active_states": []any{"Boom", "Civil Liberty"}, "influence_percent": 58.5,
			"controls_system": true,
		}}, "factions_omitted": 1.0},
		{"factions": []any{map[string]any{
			"name": "Test Faction Two", "state": "War", "active_states": []any{"Boom"}, "influence_percent": 10.0,
		}}},
		{"factions": []any{map[string]any{
			// No active states: the key is absent.
			"name": "Test Faction Three", "state": "Boom", "influence_percent": 100.0, "controls_system": true,
		}}},
	}
	merge := func(i int, parts ...[]map[string]any) map[string]any {
		out := map[string]any{}
		for _, p := range append([][]map[string]any{base}, parts...) {
			for k, v := range p[i] {
				out[k] = v
			}
		}
		return out
	}
	rows := func(parts ...[]map[string]any) []any {
		var out []any
		for i := range base {
			out = append(out, merge(i, parts...))
		}
		return out
	}

	cases := []struct {
		name string
		args map[string]any
		want []any
	}{
		// Factions are present only when faction states were asked for,
		// whatever the page's rows hold.
		{"no_faction_states", nil, rows()},
		{"other_filters", map[string]any{"allegiance": []string{"independent"}, "controlling_power": []string{"jerome archer"}}, rows()},
		// The caller writes the state differently from Spansh. The tool shows
		// what the page holds, which search.Service cut to the factions in
		// an asked state.
		{"faction_states", map[string]any{"faction_states": []string{" boom "}}, rows(factionPart)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cs, _ := connect(t, &fakeSearcher{systemPage: systemsPage()}, fixedNow)
			args := map[string]any{"reference_system": "sol", "page": 1, "limit": 3}
			for k, v := range c.args {
				args[k] = v
			}
			_, got := mcptest.Answer(t, callTool(t, cs, findSystems, args))
			want := map[string]any{
				"reference_system": "Sol",
				"systems":          c.want,
				"total":            31.0,
				"total_is_capped":  false,
				"page":             1.0,
				"next_page":        2.0,
				"data_source":      got["data_source"], // checked below
			}
			if !reflect.DeepEqual(got, want) {
				gb, _ := json.MarshalIndent(got, "", "  ")
				wb, _ := json.MarshalIndent(want, "", "  ")
				t.Errorf("output:\n%s\nwant:\n%s", gb, wb)
			}
			if ds, _ := got["data_source"].(string); !strings.Contains(ds, "Spansh") || !strings.Contains(ds, "players") {
				t.Errorf("data_source = %q, want it to name Spansh and say the data is reported by players", ds)
			}
			s := fmt.Sprint(got)
			for _, id := range []string{"10477373803", "18263140541865"} {
				if strings.Contains(s, id) {
					t.Errorf("output carries the id %s: %v", id, got)
				}
			}
		})
	}

	t.Run("zero_figures_are_shown", func(t *testing.T) {
		// A Power in control with figures of 0: they are true values, so
		// they are shown, not left out as if absent.
		p := systemsPage()
		p.Systems = p.Systems[:1]
		p.Systems[0].PowerControlProgress, p.Systems[0].PowerReinforcement, p.Systems[0].PowerUndermining = 0, 0, 0
		cs, _ := connect(t, &fakeSearcher{systemPage: p}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{"reference_system": "Sol"}))
		row := got["systems"].([]any)[0].(map[string]any)
		for _, key := range []string{"power_control_percent", "power_reinforcement", "power_undermining"} {
			if v, ok := row[key]; !ok || v != 0.0 {
				t.Errorf("%s = %v (present %t), want 0", key, v, ok)
			}
		}
	})

	t.Run("percent_to_one_decimal", func(t *testing.T) {
		for _, c := range []struct {
			progress, influence  float64
			wantControl, wantInf float64
		}{
			{0.849143, 0.584585, 84.9, 58.5},
			{1.23456, 0.00049, 123.5, 0.0},
			{-0.0123, 0.99999, -1.2, 100.0},
		} {
			p := systemsPage()
			p.Systems = p.Systems[:1]
			p.Systems[0].PowerControlProgress = c.progress
			p.Systems[0].Factions[0].Influence = c.influence
			cs, _ := connect(t, &fakeSearcher{systemPage: p}, fixedNow)
			_, got := mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{"reference_system": "Sol", "faction_states": []string{"Boom"}}))
			row := got["systems"].([]any)[0].(map[string]any)
			if row["power_control_percent"] != c.wantControl {
				t.Errorf("progress %v shows as %v, want %v", c.progress, row["power_control_percent"], c.wantControl)
			}
			if inf := row["factions"].([]any)[0].(map[string]any)["influence_percent"]; inf != c.wantInf {
				t.Errorf("influence %v shows as %v, want %v", c.influence, inf, c.wantInf)
			}
		}
	})

	// A row with no faction cannot come from search.Service for a search of
	// factions present or with a condition one faction must meet, whose every row it verifies to
	// list one: the tool does not guess. A search for a controlling faction
	// alone checks the row's controlling faction, not its list, so such a
	// row is shown, with no factions.
	t.Run("faction_row_without_faction", func(t *testing.T) {
		for _, c := range []struct {
			name string
			args map[string]any
			fail bool
		}{
			{"faction_states", map[string]any{"faction_states": []string{"Boom"}}, true},
			{"factions_present", map[string]any{"factions_present": []string{"Test Faction Two"}}, true},
			{"controlling_faction", map[string]any{"controlling_faction": "Test Faction Two"}, false},
			{"influence", map[string]any{"min_faction_influence_percent": 1}, true},
			{"controlling_faction_of_a_government", map[string]any{"controlling_faction": "Test Faction Two", "faction_government": []string{"democracy"}}, true},
		} {
			t.Run(c.name, func(t *testing.T) {
				p := systemsPage()
				p.Systems[1].Factions = nil
				cs, logs := connect(t, &fakeSearcher{systemPage: p}, fixedNow)
				c.args["reference_system"] = "Sol"
				res := callTool(t, cs, findSystems, c.args)
				recs := logs.ToolCalls(t)
				if c.fail {
					if !res.IsError || mcptest.OnlyText(t, res) != toolkit.GenericFailure {
						t.Errorf("result = %s (error %t), want the generic failure", mcptest.OnlyText(t, res), res.IsError)
					}
					if len(recs) != 1 || recs[0]["level"] != "ERROR" {
						t.Errorf("log lines = %v, want one at error level", recs)
					}
					return
				}
				_, got := mcptest.Answer(t, res)
				rows, _ := got["systems"].([]any)
				if len(rows) != len(p.Systems) {
					t.Fatalf("the answer shows %d rows, want %d", len(rows), len(p.Systems))
				}
				if row := rows[1].(map[string]any); row["name"] != p.Systems[1].Name {
					t.Errorf("row 1 is %v, want %s", row["name"], p.Systems[1].Name)
				} else if f, ok := row["factions"]; ok {
					t.Errorf("row 1 gives factions %v, want the key absent", f)
				}
				if len(recs) != 1 || recs[0]["level"] == "ERROR" {
					t.Errorf("log lines = %v, want one, not at error level", recs)
				}
			})
		}
	})

	t.Run("next_page", func(t *testing.T) {
		for _, c := range []struct {
			name         string
			total, page  int
			rows, limit  int
			capped       bool
			wantNextPage any // nil when absent
		}{
			{"more_after_first", 30, 0, 2, 2, false, 1.0},
			{"last_page_full", 4, 1, 2, 2, false, nil},
			{"capped_full_page", 4, 1, 2, 2, true, 2.0},
			{"capped_short_page", 5, 2, 1, 2, true, nil},
		} {
			t.Run(c.name, func(t *testing.T) {
				p := systemsPage()
				p.Systems = p.Systems[:c.rows]
				p.Total, p.TotalIsCapped, p.Page, p.Limit = c.total, c.capped, c.page, c.limit
				cs, _ := connect(t, &fakeSearcher{systemPage: p}, fixedNow)
				_, got := mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{"reference_system": "Sol", "page": c.page, "limit": c.limit}))
				next, present := got["next_page"]
				if c.wantNextPage == nil && present {
					t.Errorf("next_page = %v, want it absent", next)
				}
				if c.wantNextPage != nil && next != c.wantNextPage {
					t.Errorf("next_page = %v, want %v", next, c.wantNextPage)
				}
				if got["total_is_capped"] != c.capped {
					t.Errorf("total_is_capped = %v, want %v", got["total_is_capped"], c.capped)
				}
				if _, ok := got["hint"]; ok {
					t.Errorf("a page with rows has a hint: %v", got["hint"])
				}
			})
		}
	})
}

func TestFindSystemsZeroResults(t *testing.T) {
	cases := []struct {
		name     string
		args     map[string]any
		page     search.SystemPage
		wantHint []string // each must appear in the hint
		notHint  []string // none may appear in the hint
	}{
		{
			name: "narrow_search",
			args: map[string]any{
				"reference_system": "Sol", "max_distance_ly": 10, "min_population": 1000,
				"allegiance": []string{"empire"}, "security": []string{"high"},
				"faction_states": []string{"Boom"}, "controlling_power": []string{"Jerome Archer"},
				"powers": []string{"Yuri Grom"}, "power_state": []string{"stronghold"},
			},
			page: emptySystemPage(),
			wantHint: []string{"No system matched", "Sol", "max_distance_ly", "min_population", "allegiance",
				"security", "faction_states", "controlling_power", "allow more Powers in powers", "power_state"},
			notHint: []string{"station", "body"},
		},
		{
			name: "role",
			args: map[string]any{
				"reference_system": "Sol", "max_distance_ly": 10,
				"pledge_role": "undermining", "role_power": "Jerome Archer",
			},
			page:     emptySystemPage(),
			wantHint: []string{"No system matched", "max_distance_ly", "ask for another pledge_role or leave it out"},
			notHint:  []string{"role_power", "controlling_power", "station_service"},
		},
		{
			name:     "station_service",
			args:     map[string]any{"reference_system": "Sol", "max_distance_ly": 10, "station_service": "shipyard"},
			page:     emptySystemPage(),
			wantHint: []string{"No system matched", "max_distance_ly", "ask for another station_service or leave it out"},
			notHint:  []string{"pledge_role"},
		},
		{
			// A Power with no role leaves no row out: nothing to widen.
			name:     "role_power_alone",
			args:     map[string]any{"reference_system": "Sol", "max_distance_ly": 10, "role_power": "Jerome Archer"},
			page:     emptySystemPage(),
			wantHint: []string{"No system matched", "max_distance_ly"},
			notHint:  []string{"pledge_role", "role_power"},
		},
		{
			name: "every_value_allowed",
			args: map[string]any{
				"reference_system": "Sol",
				"allegiance":       strs(search.AllAllegiances()),
				"security":         strs(search.AllSecurities()),
				"power_state":      strs(search.AllPowerStates()),
			},
			page:     emptySystemPage(),
			wantHint: []string{"No system matched", "no filter left to widen"},
			notHint:  []string{"allegiance", "security", "power_state"},
		},
		{
			// One value named as often as its set has values is still one
			// value.
			name: "repeated_values_still_narrow",
			args: map[string]any{
				"reference_system": "Sol",
				"allegiance":       repeated(search.AllAllegiances()[0], len(search.AllAllegiances())),
				"security":         repeated(search.AllSecurities()[0], len(search.AllSecurities())),
				"power_state":      repeated(search.AllPowerStates()[0], len(search.AllPowerStates())),
			},
			page:     emptySystemPage(),
			wantHint: []string{"allow more allegiance values", "allow more security levels", "allow more power_state values"},
			notHint:  []string{"no filter left to widen"},
		},
		{
			name:     "page_past_the_end",
			args:     map[string]any{"reference_system": "Sol", "page": 5},
			page:     search.SystemPage{Reference: search.System{Name: "Sol"}, Total: 12, Page: 5, Limit: search.DefaultLimit},
			wantHint: []string{"Page 5 is past the end", "12 systems", "pages 0 to 1"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cs, logs := connect(t, &fakeSearcher{systemPage: c.page}, fixedNow)
			text, got := mcptest.Answer(t, callTool(t, cs, findSystems, c.args)) // not an error, and it passed the output schema

			// A nil slice would encode as null and still pass the schema.
			if !strings.Contains(text, `"systems":[]`) {
				t.Errorf("result text has no empty systems list:\n%s", text)
			}
			if _, ok := got["next_page"]; ok {
				t.Errorf("next_page = %v, want it absent", got["next_page"])
			}
			hint, _ := got["hint"].(string)
			if hint == "" {
				t.Fatalf("no hint in %s", text)
			}
			for _, w := range c.wantHint {
				if !strings.Contains(hint, w) {
					t.Errorf("hint %q does not mention %q", hint, w)
				}
			}
			for _, w := range c.notHint {
				if strings.Contains(hint, w) {
					t.Errorf("hint %q mentions %q, which the search did not use", hint, w)
				}
			}
			if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["outcome"] != "ok" {
				t.Errorf("log lines = %v, want one with outcome ok", recs)
			}
		})
	}
}

// TestSystemsErrorWording checks the wording of the domain's errors that
// find_systems' calls can reach: the schema lets a blank name through, and
// only the source knows which names exist.
func TestSystemsErrorWording(t *testing.T) {
	cases := []struct {
		name string
		args map[string]any
		err  error
		want string
	}{
		{
			name: "blank_faction_state",
			args: map[string]any{"reference_system": "Sol", "faction_states": []string{"  "}},
			want: `The argument faction_states has the value "  ", which is empty, and a value is required. Give it a value and call again.`,
		},
		{
			name: "blank_power",
			args: map[string]any{"reference_system": "Sol", "controlling_power": []string{""}},
			want: `The argument controlling_power has the value "", which is empty, and a value is required. Give it a value and call again.`,
		},
		{
			name: "blank_power_of_a_list",
			args: map[string]any{"reference_system": "Sol", "powers": []string{" "}},
			want: `The argument powers has the value " ", which is empty, and a value is required. Give it a value and call again.`,
		},
		{
			name: "unknown_faction_state",
			args: map[string]any{"reference_system": "Sol", "faction_states": []string{"Boon"}},
			err: refused(&search.UnknownNameError{Vocabulary: search.VocabFactionState, Name: "Boon", Suggestions: []string{"Boom"},
				Listed: []string{"Boom", "Bust"}, ListSize: 2}),
			want: `No faction state is named "Boon". Its closest names are: "Boom". ` + closeMeansText +
				` Every faction state Spansh lists, 2 names: "Boom", "Bust". ` + refusalEndOne,
		},
		{
			name: "unknown_power",
			args: map[string]any{"reference_system": "Sol", "controlling_power": []string{"Lavigny Duval"}},
			err: refused(&search.UnknownNameError{Vocabulary: search.VocabPower, Name: "Lavigny Duval", Suggestions: []string{"A. Lavigny-Duval"},
				Listed: []string{"A. Lavigny-Duval", "Aisling Duval"}, ListSize: 2}),
			want: `No Power is named "Lavigny Duval". Its closest names are: "A. Lavigny-Duval". ` + closeMeansText +
				` Every Power Spansh lists, 2 names: "A. Lavigny-Duval", "Aisling Duval". ` + refusalEndOne,
		},
		{
			// Two present and a third in control: within the schema's two
			// names of factions_present, and above what the two arguments
			// may name together. The domain names factions_present.
			name: "too_many_factions_named_together",
			args: map[string]any{"reference_system": "Sol", "factions_present": []string{"Mother Gaia", "Sol Workers' Party"}, "controlling_faction": "Federal Congress"},
			want: `The argument factions_present has the value "3", which is the number of different minor factions factions_present and controlling_faction name together, ` +
				`above the 2 they may name together. Name at most 2 different factions in factions_present and controlling_faction together, and call again.`,
		},
		{
			name: "blank_faction_present",
			args: map[string]any{"reference_system": "Sol", "factions_present": []string{" "}},
			want: `The argument factions_present has the value " ", which is empty, and a value is required. Give it a value and call again.`,
		},
		{
			// The service finds it once both names are resolved; the value is
			// the absent name as typed.
			name: "named_both_ways",
			args: map[string]any{"reference_system": "Sol", "factions_present": []string{"Mother Gaia"}, "factions_absent": []string{"mother gaia"}},
			err:  &search.InvalidQueryError{Field: "FactionsAbsent", Problem: search.ProblemContradicts, Value: "mother gaia"},
			want: `The argument factions_absent has the value "mother gaia", which names a faction the same call asks to be present or in control. ` +
				`A faction cannot be asked for both ways: name it in one place, and call again.`,
		},
		{
			// The role says who controls the system.
			name: "role_with_controlling_power",
			args: map[string]any{"reference_system": "Sol", "pledge_role": "reinforcement", "role_power": "Jerome Archer", "controlling_power": []string{"Jerome Archer"}},
			want: `The argument controlling_power has the value "Jerome Archer", which cannot be given together with the pledge_role asked for. ` +
				`Leave one of the two out and call again.`,
		},
		{
			// Acquisition is the unoccupied systems that list the Power.
			name: "acquisition_with_power_state",
			args: map[string]any{"reference_system": "Sol", "pledge_role": "acquisition", "role_power": "Jerome Archer", "power_state": []string{"unoccupied"}},
			want: `The argument power_state has the value "unoccupied", which cannot be given together with the pledge_role asked for. ` +
				`Leave one of the two out and call again.`,
		},
		{
			name: "acquisition_with_powers",
			args: map[string]any{"reference_system": "Sol", "pledge_role": "acquisition", "role_power": "Jerome Archer", "powers": []string{"Aisling Duval"}},
			want: `The argument powers has the value "Aisling Duval", which cannot be given together with the pledge_role asked for. ` +
				`Leave one of the two out and call again.`,
		},
		{
			// A Power controls every system of these two roles.
			name: "controlled_role_with_unoccupied",
			args: map[string]any{"reference_system": "Sol", "pledge_role": "undermining", "role_power": "Jerome Archer", "power_state": []string{"fortified", "unoccupied"}},
			want: `The argument power_state has the value "unoccupied", which cannot be given together with the pledge_role asked for. ` +
				`Leave one of the two out and call again.`,
		},
		{
			name: "blank_faction_absent",
			args: map[string]any{"reference_system": "Sol", "factions_absent": []string{""}},
			want: `The argument factions_absent has the value "", which is empty, and a value is required. Give it a value and call again.`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cs, logs := connect(t, &fakeSearcher{err: c.err}, fixedNow)
			res := callTool(t, cs, findSystems, c.args)
			if !res.IsError {
				t.Fatalf("result is not an error: %s", mcptest.OnlyText(t, res))
			}
			if got := mcptest.OnlyText(t, res); got != c.want {
				t.Errorf("text = %q\nwant   %q", got, c.want)
			}
			if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["level"] != "INFO" {
				t.Errorf("log lines = %v, want one at info level", recs)
			}
		})
	}

	// Every field name the domain gives a system query error has a property
	// to name, so no wording falls back to a Go name.
	for _, q := range []search.SystemQuery{
		{ReferenceSystem: ""},
		{ReferenceSystem: "Sol", MaxDistanceLY: -1},
		{ReferenceSystem: "Sol", MaxDistanceLY: math.Inf(1)},
		{ReferenceSystem: "Sol", MinPopulation: -1},
		{ReferenceSystem: "Sol", Allegiances: []search.Allegiance{"x"}},
		{ReferenceSystem: "Sol", Securities: []search.Security{"x"}},
		{ReferenceSystem: "Sol", Governments: []search.Government{"x"}},
		{ReferenceSystem: "Sol", PrimaryEconomies: []search.Economy{"x"}},
		{ReferenceSystem: "Sol", FactionStates: []string{""}},
		{ReferenceSystem: "Sol", ControllingPowers: []string{""}},
		{ReferenceSystem: "Sol", Powers: []string{""}},
		{ReferenceSystem: "Sol", PowerStates: []search.PowerState{"x"}},
		{ReferenceSystem: "Sol", StationService: "x"},
		{ReferenceSystem: "Sol", MaxStationArrivalLS: -1},
		{ReferenceSystem: "Sol", FactionGovernments: []search.Government{"x"}},
		{ReferenceSystem: "Sol", FactionAllegiances: []search.Allegiance{"x"}},
		{ReferenceSystem: "Sol", MinFactionInfluencePercent: ptr(-1.0)},
		{ReferenceSystem: "Sol", MaxFactionInfluencePercent: ptr(101.0)},
		{ReferenceSystem: "Sol", MinFactionInfluencePercent: ptr(2.0), MaxFactionInfluencePercent: ptr(1.0)},
		{ReferenceSystem: "Sol", MinPowerControlPercent: ptr(math.NaN())},
		{ReferenceSystem: "Sol", MaxPowerControlPercent: ptr(math.Inf(1))},
		{ReferenceSystem: "Sol", MinPowerControlPercent: ptr(2.0), MaxPowerControlPercent: ptr(1.0)},
		{ReferenceSystem: "Sol", MinPowerReinforcement: ptr(int64(-1))},
		{ReferenceSystem: "Sol", MaxPowerReinforcement: ptr(int64(-1))},
		{ReferenceSystem: "Sol", MinPowerReinforcement: ptr(int64(2)), MaxPowerReinforcement: ptr(int64(1))},
		{ReferenceSystem: "Sol", MinPowerUndermining: ptr(int64(-1))},
		{ReferenceSystem: "Sol", MaxPowerUndermining: ptr(int64(-1))},
		{ReferenceSystem: "Sol", MinPowerUndermining: ptr(int64(2)), MaxPowerUndermining: ptr(int64(1))},
		{ReferenceSystem: "Sol", PledgeRole: "x", RolePower: "A"},
		{ReferenceSystem: "Sol", PledgeRole: search.RoleReinforcement},
		{ReferenceSystem: "Sol", PledgeRole: search.RoleReinforcement, RolePower: "A", ControllingPowers: []string{"A"}},
		{ReferenceSystem: "Sol", FactionsPresent: []string{""}},
		{ReferenceSystem: "Sol", FactionsPresent: []string{"A", "B"}, ControllingFaction: "C"},
		{ReferenceSystem: "Sol", FactionsAbsent: []string{""}},
		{ReferenceSystem: "Sol", FactionsAbsent: []string{"A", "B", "C", "D"}},
		{ReferenceSystem: "Sol", Limit: search.MaxLimit + 1},
		{ReferenceSystem: "Sol", Page: -1},
		{ReferenceSystem: "Sol", Sort: search.SortOrder[search.SystemOrder]{By: "x"}},
		{ReferenceSystem: "Sol", Sort: search.SortOrder[search.SystemOrder]{Direction: "x"}},
		{ReferenceSystem: "Sol", Sort: search.SortOrder[search.SystemOrder]{By: search.SystemOrderPopulation}},
	} {
		_, err := q.Normalize()
		if err == nil {
			t.Errorf("Normalize accepted %+v", q)
			continue
		}
		cs, _ := connect(t, &fakeSearcher{err: err}, fixedNow)
		text := mcptest.OnlyText(t, callTool(t, cs, findSystems, map[string]any{"reference_system": "Sol"}))
		field := err.(*search.InvalidQueryError).Field
		if !strings.HasPrefix(text, "The argument ") || strings.Contains(text, "argument "+field+" ") {
			t.Errorf("the wording of %v names the Go field: %s", err, text)
		}
		if other := err.(*search.InvalidQueryError).Other; other != "" && strings.Contains(text, other) {
			t.Errorf("the wording of %v names the Go field %s: %s", err, other, text)
		}
	}
}

// testSystemsSchemaComesFromDomain is TestSchemaComesFromDomain for
// find_systems.
func testSystemsSchemaComesFromDomain(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{systemPage: emptySystemPage()}, fixedNow)
	schema := viewOf(t, listedToolNamed(t, cs, findSystems).InputSchema)
	props := schema.Properties

	// reference_system is optional: left out, the search starts from the
	// player's system.
	if len(schema.Required) != 0 {
		t.Errorf("required = %v, want none", schema.Required)
	}
	for name, want := range map[string][]any{
		"allegiance":      anyStrings(search.AllAllegiances()),
		"security":        anyStrings(search.AllSecurities()),
		"government":      anyStrings(search.AllSystemGovernments()),
		"primary_economy": anyStrings(search.AllEconomies()),
		"power_state":     anyStrings(search.AllPowerStates()),

		"faction_government": anyStrings(search.AllFactionGovernments()),
		"faction_allegiance": anyStrings(search.AllFactionAllegiances()),
	} {
		if p := props[name]; p.Items == nil || !reflect.DeepEqual(p.Items.Enum, want) {
			t.Errorf("%s items = %+v, want enum %v", name, p.Items, want)
		}
	}
	// One role, from the domain's closed set, with no default: absent is
	// no role.
	if r := props["pledge_role"]; r.Type != "string" || !reflect.DeepEqual(r.Enum, anyStrings(search.AllPledgeRoles())) || r.Default != nil {
		t.Errorf("pledge_role = %+v, want a string of the enum %v with no default", r, search.AllPledgeRoles())
	}
	if r := props["role_power"]; r.Type != "string" || r.Enum != nil || r.Default != nil {
		t.Errorf("role_power = %+v, want a free string with no default", r)
	}
	// One service, from the domain's closed set, with no default: absent is
	// none.
	if s := props["station_service"]; s.Type != "string" || !reflect.DeepEqual(s.Enum, anyStrings(search.AllStationServices())) || s.Default != nil {
		t.Errorf("station_service = %+v, want a string of the enum %v with no default", s, search.AllStationServices())
	}
	// The orders and the directions, from the domain's closed lists. Neither
	// has a default: the SDK would fill it in, and the domain could no longer
	// tell a direction that was given from one that was not.
	for name, want := range map[string][]any{
		"sort_by":        anyStrings(search.AllSystemOrders()),
		"sort_direction": anyStrings(search.AllSortDirections()),
	} {
		if p := props[name]; p.Type != "string" || !reflect.DeepEqual(p.Enum, want) || p.Default != nil {
			t.Errorf("%s = %+v, want a string of the enum %v with no default", name, p, want)
		}
	}
	for _, name := range []string{"faction_states", "controlling_power", "powers", "factions_present", "factions_absent"} {
		if p := props[name]; p.Items == nil || p.Items.Type != "string" || p.Items.Enum != nil {
			t.Errorf("%s items = %+v, want free strings", name, p.Items)
		}
	}
	// factions_present holds at most as many names as a row shows factions:
	// with controlling_faction, the domain refuses more.
	if m := props["factions_present"].MaxItems; m == nil || *m != search.MaxFactions {
		t.Errorf("factions_present maxItems = %v, want %d", m, search.MaxFactions)
	}
	if m := props["factions_absent"].MaxItems; m == nil || *m != search.MaxFactionsAbsent {
		t.Errorf("factions_absent maxItems = %v, want %d", m, search.MaxFactionsAbsent)
	}
	if c := props["controlling_faction"]; c.Type != "string" || c.Enum != nil || c.Default != nil {
		t.Errorf("controlling_faction = %+v, want a free string with no default", c)
	}
	// Each end of a pair may be 0, so none has a default and each may be
	// absent.
	for name, ends := range map[string][2]float64{
		"faction_influence_percent": {0, search.MaxInfluencePercent},
		"power_control_percent":     {-search.MaxControlFigure, search.MaxControlFigure},
		"power_reinforcement":       {0, search.MaxControlFigure},
		"power_undermining":         {0, search.MaxControlFigure},
	} {
		kind := "number"
		if !strings.HasSuffix(name, "_percent") {
			kind = "integer"
		}
		for _, end := range []string{"min_", "max_"} {
			p := props[end+name]
			if !reflect.DeepEqual(p.Type, []any{"null", kind}) || p.Default != nil ||
				p.Minimum == nil || *p.Minimum != ends[0] || p.Maximum == nil || *p.Maximum != ends[1] {
				t.Errorf("%s%s = %+v, want %s from %v to %v that may be absent, with no default", end, name, p, kind, ends[0], ends[1])
			}
		}
	}
	if p := props["station_name"]; p.Type != "string" || p.Enum != nil || p.Default != nil {
		t.Errorf("station_name = %+v, want a free string with no default", p)
	}
	if p := props["max_station_arrival_ls"]; p.Type != "number" || p.ExclusiveMinimum == nil || *p.ExclusiveMinimum != 0 {
		t.Errorf("max_station_arrival_ls = %+v, want a number above 0", p)
	}
	if p := props["station_large_pad_only"]; p.Type != "boolean" || p.Default != false {
		t.Errorf("station_large_pad_only = %+v, want a boolean with the default false", p)
	}
	pop := props["min_population"]
	if pop.Type != "integer" || pop.Minimum == nil || *pop.Minimum != 1 || pop.Default != nil {
		t.Errorf("min_population = %+v, want an integer from 1 with no default", pop)
	}
	if m := props["max_distance_ly"].ExclusiveMinimum; m == nil || *m != 0 {
		t.Errorf("max_distance_ly exclusiveMinimum = %v, want 0", m)
	}

	// The shared properties are built by the same code as find_stations'
	// own, so their schemas are the same.
	stations := viewOf(t, listedToolNamed(t, cs, findStations).InputSchema).Properties
	shared := []string{"reference_system", "max_distance_ly", "reference_system_only", "limit", "page"}
	for _, name := range shared {
		if !reflect.DeepEqual(props[name], stations[name]) {
			t.Errorf("%s = %+v; find_stations has %+v", name, props[name], stations[name])
		}
	}
	wantProps := append(shared, "allegiance", "security", "government", "primary_economy", "faction_states", "controlling_power", "powers", "power_state", "min_population",
		"pledge_role", "role_power", "station_service", "factions_present", "controlling_faction", "factions_absent", "updated_after",
		"faction_government", "faction_allegiance", "min_faction_influence_percent", "max_faction_influence_percent",
		"min_power_control_percent", "max_power_control_percent", "min_power_reinforcement", "max_power_reinforcement",
		"min_power_undermining", "max_power_undermining", "station_name", "max_station_arrival_ls", "station_large_pad_only",
		"sort_by", "sort_direction")
	if len(props) != len(wantProps) {
		t.Errorf("input has %d properties, want %d: %v", len(props), len(wantProps), props)
	}
	for _, name := range wantProps {
		if _, ok := props[name]; !ok {
			t.Errorf("input has no property %q", name)
		}
	}
}

// testSystemsDescriptionRules is TestDescriptionRules for find_systems.
func testSystemsDescriptionRules(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{systemPage: emptySystemPage()}, fixedNow)
	d := listedToolNamed(t, cs, findSystems).Description

	t.Logf("description: %d bytes", len(d))
	if len(d) >= 4000 {
		t.Errorf("description is %d bytes, want under 4000", len(d))
	}
	if !strings.HasPrefix(d, "Finds Elite Dangerous star systems") {
		t.Errorf("description does not start with what the tool finds: %q", d)
	}
	body, examples, ok := strings.Cut(d, "\nExample: ")
	if !ok {
		t.Fatalf("description does not end with example calls: %q", d)
	}
	if n := strings.Count(body, ". ") + 1; n < 4 || !strings.HasSuffix(body, ".") {
		t.Errorf("description body has %d sentences, want at least 4 ending in a full stop: %q", n, body)
	}
	for _, want := range []string{
		"matched against each faction's main state",                                    // what Spansh's filter matches
		"several values in one list mean any of them",                                  // a list is "any of"
		"systems of a given allegiance, security level, government or primary economy", // the filters on a system's own facts
		"systems that list a given Power",                                              // the filter on a system's Powers
		"systems by their role for a Powerplay pledge",                                 // the role
		"such as Boom or Civil War or has a given influence",                           // the filters on one faction
		"one faction, one asked for by name if any, must meet every faction filter",    // which faction must meet them
		"systems with a given station, or one that offers a given service",             // the station
		"near a reference system, nearest first or by sort_by: ",                       // the order
		"pledge_role finds the systems of one role for a pledge to role_power",         // what the role finds
		"the server works the role out from the row",                                   // whose working it is
		"power_state is the system's Powerplay state", "not a faction's state",         // the two kinds of state
		fmt.Sprintf("at most %d factions", search.MaxFactions), "factions_omitted", // the trims
		fmt.Sprintf("at most %d of its active states", search.MaxActiveStates),
		fmt.Sprintf("powers lists the Powers Spansh lists for the system, at most %d.", search.MaxPowers),
		"ignoring case, spaces and punctuation",
		"reported by players", "updated_at", "age_hours",
		"reference_system may be left out", "sent to spansh", // where a search starts
	} {
		if !strings.Contains(strings.ToLower(body), strings.ToLower(want)) {
			t.Errorf("description does not say %q", want)
		}
	}

	// The two passages this text had on the Powerplay properties are gone:
	// each property's own text says when it is absent, and every Power a
	// system lists is shown.
	for _, gone := range []string{"appear only for systems that have Powerplay", "of the Powers present, keeping the controlling Power"} {
		if strings.Contains(body, gone) {
			t.Errorf("description still says %q", gone)
		}
	}

	// Two examples, one call per line, each accepted by the tool: one for a
	// faction state and one for a Power.
	lines := strings.Split(examples, "\nExample: ")
	if len(lines) != 2 {
		t.Fatalf("description has %d examples, want 2: %q", len(lines), examples)
	}
	for i, want := range []string{"faction_states", "controlling_power"} {
		var args map[string]any
		if err := json.Unmarshal([]byte(lines[i]), &args); err != nil {
			t.Fatalf("example %d is not a JSON object: %v: %q", i, err, lines[i])
		}
		if _, ok := args["reference_system"]; !ok {
			t.Errorf("example %d names no reference_system: %q", i, lines[i])
		}
		if _, ok := args[want]; !ok {
			t.Errorf("example %d does not ask for %s: %q", i, want, lines[i])
		}
		mcptest.Answer(t, callTool(t, cs, findSystems, args))
	}
}

// TestFindSystemsAcceptsNone checks that the faction state None, a faction
// in no state, is passed on like any other state, and that the text of
// faction_states says it is one, which the description leaves to it. spansh's
// TestLiveSearchAdditions/faction_state_none checks that Spansh answers it.
func TestFindSystemsAcceptsNone(t *testing.T) {
	t.Run("query", func(t *testing.T) {
		fake := &fakeSearcher{systemPage: emptySystemPage()}
		cs, _ := connect(t, fake, fixedNow)
		mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{
			"reference_system": "Sol", "max_distance_ly": 25, "faction_states": []string{"none"},
		}))
		q := fake.lastSystemQuery(t)
		if want := []string{"none"}; !reflect.DeepEqual(q.FactionStates, want) {
			t.Errorf("FactionStates = %q, want %q", q.FactionStates, want)
		}
		if _, err := q.Normalize(); err != nil {
			t.Errorf("Normalize refuses the state none: %v", err)
		}
	})
	t.Run("description", func(t *testing.T) {
		cs, _ := connect(t, &fakeSearcher{systemPage: emptySystemPage()}, fixedNow)
		tool := listedToolNamed(t, cs, findSystems)
		const none = "None is a state too"
		text, _ := propertyDescription(t, tool, "faction_states")
		if want := ". " + none + ": asking for it finds systems with a faction in no state."; !strings.HasSuffix(text, want) {
			t.Errorf("the text of faction_states does not end with %q: %q", want, text)
		}
		if strings.Contains(tool.Description, none) {
			t.Errorf("the description still says %q, which the text of faction_states says", none)
		}
	})
}

// TestSystemTextsAfterTheUpdate checks what the find_systems description
// says of the security levels since the game's update 4.5.0.0: what anarchy
// means now, the three criminal levels, and why an inhabited system may still
// be listed as anarchy; that it claims no change of every inhabited system
// and says nothing of what a criminal level does to a player; and that the
// schema offers the three criminal levels.
func TestSystemTextsAfterTheUpdate(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{systemPage: emptySystemPage()}, fixedNow)
	tool := listedToolNamed(t, cs, findSystems)
	d := tool.Description

	anarchy := sentenceStarting(t, d, "anarchy is")
	for _, want := range []string{"a system with no police", "un-policed", "update 4.5.0.0 of December 2026"} {
		if !strings.Contains(anarchy, want) {
			t.Errorf("the sentence on anarchy does not say %q: %q", want, anarchy)
		}
	}
	levels := sentenceStarting(t, d, "That update gave")
	for _, want := range []string{
		"inhabited anarchy systems one of the three criminal levels", "low_criminal, medium_criminal and high_criminal",
		"Spansh's data gives a system its new level when a player next visits it",
		"an inhabited system nobody has visited since may still be listed as anarchy",
	} {
		if !strings.Contains(levels, want) {
			t.Errorf("the sentence on the criminal levels does not say %q: %q", want, levels)
		}
	}
	for _, unwanted := range []string{
		"every inhabited", "all inhabited", "every system", "every criminal", "record cleaner",
		"bount", "fine", "notoriety", "crime",
	} {
		if strings.Contains(strings.ToLower(d), unwanted) {
			t.Errorf("the description says %q: %q", unwanted, d)
		}
	}

	security, ok := viewOf(t, tool.InputSchema).Properties["security"]
	if !ok || security.Items == nil {
		t.Fatal("the schema has no list of security levels")
	}
	for _, s := range []search.Security{search.SecurityLowCriminal, search.SecurityMediumCriminal, search.SecurityHighCriminal} {
		if !slices.Contains(security.Items.Enum, any(string(s))) {
			t.Errorf("security offers %v, which lacks %s", security.Items.Enum, s)
		}
	}
}

// TestFindSystemsDescriptionExplainsOneSystem checks that the find_systems
// description says what reference_system_only gives on this tool: the
// reference system's own row, the way to ask about one system, and what
// that row does not hold: no list of stations, since with a filter on
// a station it holds the matching station alone.
func TestFindSystemsDescriptionExplainsOneSystem(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{systemPage: emptySystemPage()}, fixedNow)
	d := listedToolNamed(t, cs, findSystems).Description

	row := sentenceStarting(t, d, "On this tool it returns")
	for _, want := range []string{"the reference system's own row", "the way to ask about one system",
		"its security level, allegiance, government, primary economy, population and Powerplay."} {
		if !strings.Contains(row, want) {
			t.Errorf("the sentence on one system's row does not say %q: %q", want, row)
		}
	}
	lacks := sentenceStarting(t, d, "That row holds")
	for _, want := range []string{"no list of stations and no bodies", "find_stations, find_bodies and find_stars list with the same switch",
		"system_factions lists all the factions of one system"} {
		if !strings.Contains(lacks, want) {
			t.Errorf("the sentence on what the row holds does not say %q: %q", want, lacks)
		}
	}
	// "it" is reference_system_only, so the shared sentence comes just
	// before.
	if !strings.Contains(d, referenceSystemOnlySentence+" "+row) {
		t.Errorf("the sentence on one system's row does not follow the shared sentence on reference_system_only: %q", d)
	}
}

// testSystemsLargestAnswerFitsBudget is TestLargestAnswerFitsBudget for
// find_systems. It builds the true maximum the domain's bounds allow: the
// most rows; faction states, factions present and a controlling faction
// asked for, so that factions are present; in every row Powerplay with a
// Power in control, the most Powers a row keeps, each with a name at
// search.MaxPowerNameChars, the longest a row keeps, the most entries of
// conflict progress a row keeps, each with such a name, the widest role
// for a pledge, a matching station with a name as long as any other and the
// widest pad, and the most factions, each named, with the most active states, a government as long as
// a name, the widest allegiance and controls_system true; every omitted count, the count of matching stations,
// population, Powerplay figure and conflict progress at its widest; the
// widest closed-set values; and every other name, states included, longer
// than any in the game. Both factions carry the controlling faction's name,
// which no real row does, so that each shows controls_system. No real row
// has both a Power in control and conflict progress; the largest page has
// both. The search is sorted by a word, as long as any other name, which is
// wider than any number or time. The call asks for a role and names no Power, so the answer holds the
// three properties of a Power read from the journal, the Power's name at 60
// characters, as a name outside a row's lists is.
// absentNames returns search.MaxFactionsAbsent different names, each as
// long as long, none of them long itself.
func absentNames(long string) []string {
	var out []string
	for i := range search.MaxFactionsAbsent {
		out = append(out, fmt.Sprintf("%s%d", long[1:], i))
	}
	return out
}

func testSystemsLargestAnswerFitsBudget(t *testing.T) {
	text, _ := largestSystemsAnswer(t)
	t.Logf("largest answer: %d characters of a budget of %d", len(text), toolkit.ResultBudgetChars)
	if len(text) > toolkit.ResultBudgetChars {
		t.Errorf("largest answer is %d characters, over the budget of %d", len(text), toolkit.ResultBudgetChars)
	}
}

// largestSystemsAnswer returns the text and the decoded answer of the
// largest answer find_systems can give: the most rows, each with every list
// at its bound and every property present, the longest role, and the covered
// filters of allegiance, security, government, primary economy and the role's
// Powerplay states in the call, the five a call can use at once, with a note
// of each at its bound. It fails the test when the answer lacks any of these.
func largestSystemsAnswer(t *testing.T) (string, map[string]any) {
	t.Helper()
	long := strings.Repeat("W", 60)
	p := search.SystemPage{
		Reference: search.System{Name: long},
		Total:     999999, TotalIsCapped: true, Page: 999, Limit: search.MaxLimit,
		// A search with factions_absent that left nothing out of a full
		// page: every row shown, both counts and the longer of its hints.
		Absent:    &search.AbsentScan{Scanned: search.MaxLimit, Dropped: 0},
		RolePower: long,
		// The role is reinforcement or undermining, so its Powerplay states
		// are noted under PledgeRole.
		Unmapped: []search.UnmappedNote{
			notesAtTheBound("Allegiances", "allegiance"),
			notesAtTheBound("Securities", "security"),
			notesAtTheBound("PledgeRole", "power_state"),
			notesAtTheBound("Governments", "government"),
			notesAtTheBound("PrimaryEconomies", "primary_economy"),
		},
	}
	var widestRole search.PledgeRole
	for _, r := range search.AllPledgeRoles() {
		if len(r) > len(widestRole) {
			widestRole = r
		}
	}
	var states []string
	for i := range search.MaxActiveStates {
		states = append(states, fmt.Sprintf("%s%d", long, i))
	}
	var factions []search.FactionPresence
	for range search.MaxFactions {
		// An influence whose percent shows with one decimal and three digits.
		factions = append(factions, search.FactionPresence{
			Name: long, State: long, ActiveStates: states, Influence: 0.999,
			Government: long, Allegiance: widestAllegiance(),
			// Shown in no row of find_systems, so they add nothing.
			PendingStates: states, RecoveringStates: states,
		})
	}
	powerName := strings.Repeat("W", search.MaxPowerNameChars)
	var powers []string
	for range search.MaxPowers {
		powers = append(powers, powerName)
	}
	var conflict []search.PowerProgress
	for range search.MaxConflictPowers {
		conflict = append(conflict, search.PowerProgress{Power: powerName, Progress: -123.456}) // shown as -12345.6
	}
	for i := range search.MaxLimit {
		p.Systems = append(p.Systems, search.SystemInfo{
			ID: math.MaxUint64, Name: long, DistanceLY: 12345.67 + float64(i),
			Allegiance: search.AllegiancePilotsFederation, Government: long, Security: search.SecurityMediumCriminal,
			PrimaryEconomy: long, Population: math.MaxInt64, ControllingFaction: long,
			Factions: factions, FactionsOmitted: 999999,
			ControllingPower: long, Powers: powers, PowersOmitted: 999999,
			PowerState:           search.PowerStateStronghold,
			PowerControlProgress: -123.456, // shown as -12345.6
			PowerReinforcement:   math.MinInt64,
			PowerUndermining:     math.MinInt64,
			ConflictProgress:     conflict, ConflictProgressOmitted: 999999,
			PledgeRole: widestRole,
			MatchingStation: &search.SystemStation{
				Name: long, Type: long, Class: search.ClassStation, ArrivalLS: 99999999, LargestPad: widestPad(),
				Services: search.AllStationServices(), // shown in no row, so they add nothing
			},
			MatchingStations: 999999,
			UpdatedAt:        fixedNow.Add(-99999 * time.Hour),
			SortValue:        search.SortWord(long),
		})
	}
	pledge := &fakePledge{power: searchtools.PledgedPower{Name: long, AsOf: fixedNow.Add(-99999 * time.Hour)}}
	cs, _ := connectWithJournal(t, &fakeSearcher{systemPage: p}, fixedNow, nil, pledge.get)
	text, got := mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{
		"reference_system": long, "faction_states": []string{long}, "limit": search.MaxLimit,
		"factions_present": []string{long}, "controlling_faction": long,
		"factions_absent": absentNames(long), "pledge_role": string(widestRole),
		"station_service": string(search.ServiceMarket),
		"allegiance":      []string{string(widestAllegiance())},
		"security":        []string{string(search.SecurityMediumCriminal)},
		"government":      []string{string(search.GovernmentCriminal)},
		"primary_economy": []string{string(search.EconomyRefinery)},
		"sort_by":         string(search.SystemOrderName),
		"sort_direction":  string(search.SortAscending),
	}))
	rows, _ := got["systems"].([]any)
	if len(rows) != search.MaxLimit {
		t.Fatalf("answer has %d rows, want %d", len(rows), search.MaxLimit)
	}
	for i, r := range rows {
		if r, _ := r.(map[string]any); r["sort_value"] != long {
			t.Fatalf("row %d has the sort_value %v, want %q", i, r["sort_value"], long)
		}
	}
	row, _ := rows[0].(map[string]any)
	f, _ := row["factions"].([]any)
	if len(f) != search.MaxFactions {
		t.Fatalf("a row has %d factions, want %d", len(f), search.MaxFactions)
	}
	for _, e := range f {
		entry, _ := e.(map[string]any)
		if a, _ := entry["active_states"].([]any); len(a) != search.MaxActiveStates {
			t.Fatalf("a faction has %d active states, want %d", len(a), search.MaxActiveStates)
		}
		for _, key := range []string{"government", "allegiance", "controls_system"} {
			if _, ok := entry[key]; !ok {
				t.Fatalf("a faction has no %s: %v", key, entry)
			}
		}
	}
	if pw, _ := row["powers"].([]any); len(pw) != search.MaxPowers {
		t.Fatalf("a row has %d Powers, want %d", len(pw), search.MaxPowers)
	}
	if cp, _ := row["conflict_progress"].([]any); len(cp) != search.MaxConflictPowers {
		t.Fatalf("a row has %d entries of conflict progress, want %d", len(cp), search.MaxConflictPowers)
	}
	for _, key := range []string{"factions_omitted", "powers_omitted", "conflict_progress_omitted",
		"power_control_percent", "power_reinforcement", "power_undermining", "pledge_role", "matching_station", "matching_stations"} {
		if _, ok := row[key]; !ok {
			t.Fatalf("a row has no %s: %v", key, row)
		}
	}
	for _, key := range []string{"systems_scanned", "systems_dropped", "next_page", "role_power", "role_power_is_pledged_power", "pledge_as_of"} {
		if _, ok := got[key]; !ok {
			t.Fatalf("the answer has no %s", key)
		}
	}
	if hint, _ := got["hint"].(string); !strings.Contains(hint, "ask for next_page to go on") {
		t.Fatalf("hint %q, want the hint of a scan that goes on", hint)
	}
	return text, got
}

// widestAllegiance returns the allegiance whose value is the longest, as an
// answer writes it.
func widestAllegiance() search.Allegiance {
	var widest search.Allegiance
	for _, a := range search.AllAllegiances() {
		if len(a) > len(widest) {
			widest = a
		}
	}
	return widest
}

// widestPad returns the pad size whose value is the longest, as an answer
// writes it.
func widestPad() search.PadSize {
	var widest search.PadSize
	for _, p := range search.AllPadSizes() {
		if len(p) > len(widest) {
			widest = p
		}
	}
	return widest
}
