package searchtools_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// powerplayFigureTexts are the output properties of find_systems that are
// Spansh's Powerplay figures, by path, each with the words of the reading
// community tools give it, as current_system_politics gives the journal's
// figures (statetools' politicsProgressSentences).
var powerplayFigureTexts = map[string]string{
	"systems.power_control_percent":     "a fraction of the control points of the system's state",
	"systems.power_reinforcement":       "the control points of the current cycle",
	"systems.power_undermining":         "the control points of the current cycle",
	"systems.conflict_progress.percent": "a fraction of what taking the system needs",
}

// TestFindSystemsPowerplayOutput checks what a row shows of a system's Powers
// and conflict progress, each part by its own presence.
func TestFindSystemsPowerplayOutput(t *testing.T) {
	answer := func(t *testing.T, s search.SystemInfo, args map[string]any) map[string]any {
		t.Helper()
		p := emptySystemPage()
		p.Systems = []search.SystemInfo{s}
		p.Total = 1
		cs, _ := connect(t, &fakeSearcher{systemPage: p}, fixedNow)
		call := map[string]any{"reference_system": "Sol"}
		for k, v := range args {
			call[k] = v
		}
		_, got := mcptest.Answer(t, callTool(t, cs, findSystems, call))
		rows, _ := got["systems"].([]any)
		if len(rows) != 1 {
			t.Fatalf("answer has %d rows, want 1", len(rows))
		}
		return rows[0].(map[string]any)
	}
	unoccupied := func() search.SystemInfo {
		return search.SystemInfo{
			ID: 1, Name: "Test System", DistanceLY: 26.1, PowerState: search.PowerStateUnoccupied,
			UpdatedAt: fixedNow,
		}
	}

	t.Run("every_power", func(t *testing.T) {
		// As search.Service keeps them: every Power of the row, in its order,
		// and the count of those left out.
		s := unoccupied()
		for i := range search.MaxPowers {
			s.Powers = append(s.Powers, fmt.Sprintf("Made Up Power %c", 'A'+i))
		}
		s.PowersOmitted = 2
		row := answer(t, s, map[string]any{"powers": []string{"made up power a"}})
		var want []any
		for _, p := range s.Powers {
			want = append(want, p)
		}
		if !reflect.DeepEqual(row["powers"], want) {
			t.Errorf("powers = %v, want %v", row["powers"], want)
		}
		if row["powers_omitted"] != 2.0 {
			t.Errorf("powers_omitted = %v, want 2", row["powers_omitted"])
		}
		if _, ok := row["controlling_power"]; ok {
			t.Errorf("a system no Power controls shows controlling_power %v", row["controlling_power"])
		}
	})
	t.Run("conflict_progress", func(t *testing.T) {
		s := unoccupied()
		s.Powers = []string{"Made Up Power", "Other Made Up Power"}
		s.ConflictProgress = []search.PowerProgress{
			{Power: "Made Up Power", Progress: 0.658583},
			{Power: "Other Made Up Power", Progress: 1.096875},
			{Power: "Third Made Up Power", Progress: 0},
		}
		s.ConflictProgressOmitted = 4
		row := answer(t, s, nil)
		want := []any{
			map[string]any{"power": "Made Up Power", "percent": 65.9},
			map[string]any{"power": "Other Made Up Power", "percent": 109.7},
			// A true 0 is shown.
			map[string]any{"power": "Third Made Up Power", "percent": 0.0},
		}
		if !reflect.DeepEqual(row["conflict_progress"], want) {
			gb, _ := json.Marshal(row["conflict_progress"])
			t.Errorf("conflict_progress = %s, want %v", gb, want)
		}
		if row["conflict_progress_omitted"] != 4.0 {
			t.Errorf("conflict_progress_omitted = %v, want 4", row["conflict_progress_omitted"])
		}
		// No Power controls the system, so none of the three figures.
		for _, key := range []string{"power_control_percent", "power_reinforcement", "power_undermining"} {
			if _, ok := row[key]; ok {
				t.Errorf("a system no Power controls shows %s", key)
			}
		}
	})
	t.Run("role_on_each_row", func(t *testing.T) {
		// As search.Service marks them: each row with its own role for the
		// Power, and a row with none without one; the answer names the
		// Power in Spansh's spelling.
		p := emptySystemPage()
		p.RolePower = "Made Up Power"
		for i, role := range []search.PledgeRole{search.RoleReinforcement, search.RoleUndermining, search.RoleAcquisition, ""} {
			s := unoccupied()
			s.ID, s.DistanceLY, s.PledgeRole = uint64(i+1), float64(i+1), role
			p.Systems = append(p.Systems, s)
		}
		p.Total = len(p.Systems)
		cs, _ := connect(t, &fakeSearcher{systemPage: p}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findSystems, map[string]any{"reference_system": "Sol", "role_power": "made up power"}))
		if got["role_power"] != "Made Up Power" {
			t.Errorf("role_power = %v, want Made Up Power", got["role_power"])
		}
		rows, _ := got["systems"].([]any)
		if len(rows) != 4 {
			t.Fatalf("the answer has %d rows, want 4", len(rows))
		}
		for i, want := range []any{"reinforcement", "undermining", "acquisition", nil} {
			v, ok := rows[i].(map[string]any)["pledge_role"]
			if want == nil && ok || want != nil && v != want {
				t.Errorf("row %d's pledge_role = %v (given %t), want %v", i, v, ok, want)
			}
		}
	})
	t.Run("matching_station", func(t *testing.T) {
		// As search.Service keeps it: the nearest matching station, with its
		// name, distance from the arrival star in whole light seconds and
		// largest pad, and the count of all that match. Its type and services
		// are not shown.
		s := unoccupied()
		s.MatchingStation = &search.SystemStation{
			MarketID: 1, Name: "Example Terminal", Type: "Outpost", Class: search.ClassStation, ArrivalLS: 6.5,
			LargestPad: search.PadMedium, Services: []search.StationService{search.ServiceMarket},
		}
		s.MatchingStations = 3
		row := answer(t, s, map[string]any{"station_service": "market"})
		want := map[string]any{"name": "Example Terminal", "arrival_ls": 7.0, "largest_pad": "medium"}
		if !reflect.DeepEqual(row["matching_station"], want) {
			t.Errorf("matching_station = %v, want %v", row["matching_station"], want)
		}
		if row["matching_stations"] != 3.0 {
			t.Errorf("matching_stations = %v, want 3", row["matching_stations"])
		}

		// The texts say what counts, and when each is absent.
		cs, _ := connect(t, &fakeSearcher{systemPage: emptySystemPage()}, fixedNow)
		tool := listedToolNamed(t, cs, findSystems)
		texts := schemaTexts(t, tool.OutputSchema)
		for _, path := range []string{"systems.matching_station", "systems.matching_stations"} {
			for _, want := range []string{"every one given of the input's station_service, station_name, max_station_arrival_ls and station_large_pad_only",
				"fleet carriers, on-foot settlements and stations whose type Spansh does not give not counted",
				"Absent when the search gave none of the four"} {
				if !strings.Contains(texts[path], want) {
					t.Errorf("the text of %s does not say %q: %q", path, want, texts[path])
				}
			}
		}
		in, _ := propertyDescription(t, tool, "station_service")
		for _, want := range []string{"one of the system's stations must offer", "Fleet carriers and on-foot settlements do not count",
			"matching_station", "matching_stations"} {
			if !strings.Contains(in, want) {
				t.Errorf("the text of the argument station_service does not say %q: %q", want, in)
			}
		}
	})
	t.Run("absent_when_not_asked", func(t *testing.T) {
		// A controlled system: no conflict progress, and nothing left out.
		s := unoccupied()
		s.ControllingPower, s.PowerState, s.Powers = "Made Up Power", search.PowerStateFortified, []string{"Made Up Power"}
		row := answer(t, s, nil)
		for _, key := range []string{"conflict_progress", "conflict_progress_omitted", "powers_omitted", "pledge_role",
			"matching_station", "matching_stations"} {
			if v, ok := row[key]; ok {
				t.Errorf("%s = %v, want it absent", key, v)
			}
		}
		// No Powerplay at all: no Powerplay property.
		row = answer(t, search.SystemInfo{ID: 2, Name: "Empty", UpdatedAt: fixedNow}, nil)
		for key := range row {
			if strings.HasPrefix(key, "power") || strings.HasPrefix(key, "conflict") || key == "controlling_power" {
				t.Errorf("a system without Powerplay shows %s", key)
			}
		}
	})
	t.Run("texts_give_the_bounds", func(t *testing.T) {
		cs, _ := connect(t, &fakeSearcher{systemPage: emptySystemPage()}, fixedNow)
		texts := schemaTexts(t, listedToolNamed(t, cs, findSystems).OutputSchema)
		for path, want := range map[string]string{
			"systems.powers": fmt.Sprintf("At most %d, none with a name of more than %d characters",
				search.MaxPowers, search.MaxPowerNameChars),
			"systems.conflict_progress": fmt.Sprintf("at most %d entries", search.MaxConflictPowers),
		} {
			if !strings.Contains(texts[path], want) {
				t.Errorf("the text of %s does not say %q: %q", path, want, texts[path])
			}
		}
		for _, path := range []string{"systems.powers", "systems.powers_omitted", "systems.conflict_progress",
			"systems.conflict_progress_omitted"} {
			if !strings.Contains(texts[path], "Absent when") {
				t.Errorf("the text of %s does not say when it is absent: %q", path, texts[path])
			}
		}
		in, _ := propertyDescription(t, listedToolNamed(t, cs, findSystems), "powers")
		for _, want := range []string{"must hold one of them, whoever controls the system", "seen to leave out the Power that controls a system",
			"controlling_power is the way to ask for a Power's own systems"} {
			if !strings.Contains(in, want) {
				t.Errorf("the text of the argument powers does not say %q: %q", want, in)
			}
		}
	})
}

// TestPowerplayFigureTextsGiveTheCommunitysReading checks that the text of
// each of find_systems' four Powerplay figures says that it is Spansh's
// figure, that Frontier documents none of them, and what community tools
// read it as, in the words current_system_politics uses of the journal's
// figures; and that none says it more surely than a reading.
func TestPowerplayFigureTextsGiveTheCommunitysReading(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{systemPage: emptySystemPage()}, fixedNow)
	texts := schemaTexts(t, listedToolNamed(t, cs, findSystems).OutputSchema)
	for path, reading := range powerplayFigureTexts {
		text, ok := texts[path]
		if !ok {
			t.Errorf("the answer has no %s", path)
			continue
		}
		for _, want := range []string{"Spansh's", "Frontier documents none of them", "Community tools read", reading} {
			if !strings.Contains(text, want) {
				t.Errorf("the text of %s does not say %q: %q", path, want, text)
			}
		}
		for _, unwanted := range []string{"threshold", "contested", "means", "is defined"} {
			if strings.Contains(strings.ToLower(text), unwanted) {
				t.Errorf("the text of %s says %q: %q", path, unwanted, text)
			}
		}
	}
}
