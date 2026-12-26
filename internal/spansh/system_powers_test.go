package spansh

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// TestDecodeSystemPowerplay checks that a system row decodes its conflict
// progress, every entry as Spansh gives it and in its order, and that a row
// of a system in a controlled state, fortified or stronghold, has none.
func TestDecodeSystemPowerplay(t *testing.T) {
	t.Run("conflict_progress", func(t *testing.T) {
		page := decodeSystemFile(t, "powers_on_unoccupied.json")
		if len(page.Systems) != 3 {
			t.Fatalf("%d rows, want 3", len(page.Systems))
		}
		first := page.Systems[0]
		wantPowers := []string{"Aisling Duval", "Edmund Mahon", "Yuri Grom", "Nakato Kaine", "Jerome Archer"}
		if first.Name != "LHS 3558" || first.ControllingPower != "" || first.PowerState != search.PowerStateUnoccupied ||
			!slices.Equal(first.Powers, wantPowers) {
			t.Errorf("row 0 = %q, controlled by %q, %s, Powers %q; want LHS 3558, unoccupied, Powers %q",
				first.Name, first.ControllingPower, first.PowerState, first.Powers, wantPowers)
		}
		want := []search.PowerProgress{
			{Power: "Aisling Duval", Progress: 0.121575},
			{Power: "Edmund Mahon", Progress: 0.004475},
			{Power: "Yuri Grom", Progress: 0.040133},
			{Power: "Nakato Kaine", Progress: 0.024208},
			{Power: "Jerome Archer", Progress: 0.658583},
		}
		if !reflect.DeepEqual(first.ConflictProgress, want) {
			t.Errorf("conflict progress = %+v, want %+v", first.ConflictProgress, want)
		}
		// One entry for each Power of the row's list, on every row.
		for _, s := range page.Systems {
			var powers []string
			for _, e := range s.ConflictProgress {
				powers = append(powers, e.Power)
			}
			if !slices.Equal(powers, s.Powers) {
				t.Errorf("%s: conflict progress of %q, Powers %q", s.Name, powers, s.Powers)
			}
			if s.ConflictProgressOmitted != 0 {
				t.Errorf("%s: %d entries omitted; only the service trims", s.Name, s.ConflictProgressOmitted)
			}
		}
		// A figure above 1 and one of 0 are kept as given.
		page, err := decodeSystemSearch([]byte(`{"results":[{"power":["A","B"],"power_conflict_progress":[` +
			`{"power":"A","progress":1.096875},{"power":"B","progress":0}]}]}`))
		if err != nil {
			t.Fatal(err)
		}
		if got, want := page.Systems[0].ConflictProgress, []search.PowerProgress{{Power: "A", Progress: 1.096875}, {Power: "B"}}; !reflect.DeepEqual(got, want) {
			t.Errorf("conflict progress = %+v, want %+v", got, want)
		}
	})
	t.Run("controlled_row_has_none", func(t *testing.T) {
		page := decodeSystemFile(t, "jerome_archer.json")
		for _, s := range page.Systems {
			if s.ControllingPower == "" {
				t.Errorf("%s has no controlling Power; the answer is of controlled systems", s.Name)
			}
			if s.ConflictProgress != nil {
				t.Errorf("%s: conflict progress %+v, want none", s.Name, s.ConflictProgress)
			}
		}
		page, err := decodeSystemSearch([]byte(`{"results":[{"power_conflict_progress":[]}]}`))
		if err != nil {
			t.Fatal(err)
		}
		if page.Systems[0].ConflictProgress != nil {
			t.Errorf("an empty list decodes as %+v, want none", page.Systems[0].ConflictProgress)
		}
	})
	t.Run("embedded_stations", func(t *testing.T) {
		page, err := decodeSystems(readFile(t, "responses/system_search/acquisition_with_a_market.json"), true)
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Systems) != 3 {
			t.Fatalf("%d rows, want 3", len(page.Systems))
		}
		// Its services are plain names; those the domain does not know, such
		// as Dock and System Colonisation, are dropped.
		want := []search.SystemStation{{
			MarketID: 4208746755, Name: "Example Terminal", Type: "Outpost", Class: search.ClassStation,
			ArrivalLS: 6.211252, LargestPad: search.PadMedium,
			Services: []search.StationService{search.ServiceBlackMarket, search.ServiceMarket, search.ServiceUniversalCartographics,
				search.ServiceRestock, search.ServiceRefuel, search.ServiceRepair, search.ServiceSearchAndRescue},
		}}
		if got := page.Systems[0].Stations; !reflect.DeepEqual(got, want) {
			t.Errorf("row 0's stations =\n %+v\nwant\n %+v", got, want)
		}
		// Every row of the answer has a station with a market.
		for _, s := range page.Systems {
			if !slices.ContainsFunc(s.Stations, func(st search.SystemStation) bool {
				return slices.Contains(st.Services, search.ServiceMarket)
			}) {
				t.Errorf("%s: stations %+v, none with a market", s.Name, s.Stations)
			}
		}

		// A fleet carrier and a settlement get their classes; a station with
		// no type, pad counts or services keeps what it has; a service is
		// kept once; a record with no stations has none.
		page, err = decodeSystems([]byte(`{"results":[{"name":"A","stations":[`+
			`{"name":"Example Carrier","market_id":1,"type":"Drake-Class Carrier","has_large_pad":true,"services":["Market","Market"]},`+
			`{"name":"Example Settlement","type":"Settlement","small_pads":1,"services":["Shipyard"]},`+
			`{"name":"Example Station","distance_to_arrival":12.5}]},{"name":"B","stations":[]},{"name":"C"}]}`), true)
		if err != nil {
			t.Fatal(err)
		}
		wantRows := [][]search.SystemStation{
			{
				{MarketID: 1, Name: "Example Carrier", Type: "Drake-Class Carrier", Class: search.ClassFleetCarrier, LargestPad: search.PadLarge,
					Services: []search.StationService{search.ServiceMarket}},
				{Name: "Example Settlement", Type: "Settlement", Class: search.ClassSettlement, LargestPad: search.PadSmall,
					Services: []search.StationService{search.ServiceShipyard}},
				{Name: "Example Station", Class: search.ClassStation, ArrivalLS: 12.5, LargestPad: search.PadUnknown},
			},
			nil, nil,
		}
		for i, want := range wantRows {
			if got := page.Systems[i].Stations; !reflect.DeepEqual(got, want) {
				t.Errorf("row %d's stations =\n %+v\nwant\n %+v", i, got, want)
			}
		}
	})
	t.Run("stations_only_when_asked", func(t *testing.T) {
		// Without a station service the stations are never read: the
		// recorded rows hold none, and a row whose stations are of no shape
		// the package knows still decodes.
		page := decodeSystemFile(t, "acquisition_with_a_market.json")
		for _, s := range page.Systems {
			if s.Stations != nil {
				t.Errorf("%s: stations %+v, which were not asked for", s.Name, s.Stations)
			}
		}
		broken := []byte(`{"results":[{"name":"A","stations":{"name":7}}]}`)
		if _, err := decodeSystemSearch(broken); err != nil {
			t.Errorf("without a station service: %v", err)
		}
		// With one, such stations are a contract error that names the row.
		_, err := decodeSystems(broken, true)
		wantDetail(t, asContract(t, err), "the stations of row 0 do not decode")

		// Through the adapter: a search that names no service leaves every
		// row without stations, and one that names one fills them in.
		r := newReplay(t)
		ctx := context.Background()
		q := servicedSystem(t, acquisitionWithAMarketQuery())
		with, err := r.client.Systems(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range with.Systems {
			if len(s.Stations) == 0 {
				t.Errorf("%s: no stations, and a station service was asked for", s.Name)
			}
		}
		without, err := r.client.Systems(ctx, servicedSystem(t, roleUnderminingQuery()))
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range without.Systems {
			if s.Stations != nil {
				t.Errorf("%s: stations %+v, which were not asked for", s.Name, s.Stations)
			}
		}
	})
}

// TestStationServiceRows checks that the recorded rows of the acquisition
// search with a market come back, through the service, each with its
// matching station and their count, and no list of stations.
func TestStationServiceRows(t *testing.T) {
	r := newReplay(t)
	page, err := r.svc.Systems(context.Background(), acquisitionWithAMarketQuery())
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Systems) != 3 {
		t.Fatalf("%d rows, want 3", len(page.Systems))
	}
	for _, s := range page.Systems {
		if s.MatchingStation == nil || s.MatchingStations != 1 || s.Stations != nil {
			t.Errorf("%s: matching station %+v, %d matching, stations %+v; want one, 1, none", s.Name, s.MatchingStation, s.MatchingStations, s.Stations)
			continue
		}
		if !strings.HasPrefix(s.MatchingStation.Name, "Example ") || !slices.Contains(s.MatchingStation.Services, search.ServiceMarket) {
			t.Errorf("%s: matching station %+v", s.Name, s.MatchingStation)
		}
		if s.PledgeRole != search.RoleAcquisition {
			t.Errorf("%s: role %q, want acquisition", s.Name, s.PledgeRole)
		}
	}
}

// TestRecordedSystemRowsNameNoPlayersStation walks every recorded answer of
// the systems search and holds the name of each station a row embeds to a
// made-up one that starts with "Example", but for the game's own two, Hutton
// Orbital, which boom.json keeps, and Abraham Lincoln, which named_station.json
// is a search for: a system near Sol that no Power controls
// is often a player's colony, whose stations carry names a player chose.
func TestRecordedSystemRowsNameNoPlayersStation(t *testing.T) {
	seen := 0
	for _, s := range seeds(t, replayDir, kindSystemSearch) {
		for _, name := range embeddedStationNames(t, s.name, s.data) {
			seen++
			if problem := stationNameProblem(name); problem != "" {
				t.Errorf("%s: %s", s.name, problem)
			}
		}
	}
	if seen < 4 {
		t.Errorf("%d embedded stations seen, want at least the 4 recorded", seen)
	}
	t.Run("the_check_can_fail", func(t *testing.T) {
		for _, name := range []string{"Elias Terminal", "Example", "example Terminal", "X-Example Base", "Abraham Lincoln Port"} {
			if stationNameProblem(name) == "" {
				t.Errorf("%q passes", name)
			}
		}
	})
}

// embeddedStationNames returns the name of every station the rows of data, a
// recorded system search answer named name, embed.
func embeddedStationNames(t *testing.T, name string, data []byte) []string {
	t.Helper()
	var answer struct {
		Results []struct {
			Stations []struct {
				Name string `json:"name"`
			} `json:"stations"`
		} `json:"results"`
	}
	if err := json.Unmarshal(data, &answer); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	var out []string
	for _, r := range answer.Results {
		for _, st := range r.Stations {
			out = append(out, st.Name)
		}
	}
	return out
}

// stationNameProblem says why name, a station a recorded system row embeds,
// may be a name a player chose, or "" when it is a made-up name that starts
// with "Example " or one of the game's own stations the answers keep.
func stationNameProblem(name string) string {
	if name == "Hutton Orbital" || name == "Abraham Lincoln" || strings.HasPrefix(name, "Example ") {
		return ""
	}
	return fmt.Sprintf("the embedded station %q is neither made up, starting with Example, nor Hutton Orbital or Abraham Lincoln", name)
}

// TestIgnoredSystemPowerplayFilterIsCaught serves, for each Powerplay filter,
// an answer made by hand from a recorded one, as Spansh would give it had it
// ignored the filter. Through the real decoder and search.Service each must
// be a contract error with no rows.
func TestIgnoredSystemPowerplayFilterIsCaught(t *testing.T) {
	t.Run("powers", func(t *testing.T) {
		r := newReplay(t)
		r.answerSystemSearch(t, "powers_on_unoccupied", file(200, "system_search/powers_filter_ignored.json"))

		page, err := r.svc.Systems(context.Background(), powersOnUnoccupiedQuery())
		ce := asContract(t, err)
		wantDetail(t, ce, `row 1`)
		wantDetail(t, ce, `none of ["Jerome Archer"]`)
		if len(page.Systems) != 0 {
			t.Errorf("%d rows returned with the error", len(page.Systems))
		}
	})
	t.Run("role", func(t *testing.T) {
		// A row the Power itself controls, among the systems to undermine.
		r := newReplay(t)
		r.answerSystemSearch(t, "role_undermining", file(200, "system_search/role_filter_ignored.json"))

		page, err := r.svc.Systems(context.Background(), roleUnderminingQuery())
		ce := asContract(t, err)
		wantDetail(t, ce, `row 1`)
		wantDetail(t, ce, `has the role reinforcement for "Jerome Archer"`)
		wantDetail(t, ce, `undermining was asked for`)
		if len(page.Systems) != 0 {
			t.Errorf("%d rows returned with the error", len(page.Systems))
		}
	})
	t.Run("station_service", func(t *testing.T) {
		// A row whose one station offers no market.
		r := newReplay(t)
		r.answerSystemSearch(t, "acquisition_with_a_market", file(200, "system_search/station_filter_ignored.json"))

		page, err := r.svc.Systems(context.Background(), acquisitionWithAMarketQuery())
		ce := asContract(t, err)
		wantDetail(t, ce, `row 1`)
		wantDetail(t, ce, `offers the service market`)
		if len(page.Systems) != 0 {
			t.Errorf("%d rows returned with the error", len(page.Systems))
		}
	})
}

// TestRoleSearchRows checks that the recorded rows of the undermining search
// each come back marked with their role, and the page with the Power in
// Spansh's spelling.
func TestRoleSearchRows(t *testing.T) {
	r := newReplay(t)
	page, err := r.svc.Systems(context.Background(), roleUnderminingQuery())
	if err != nil {
		t.Fatal(err)
	}
	if page.RolePower != "Jerome Archer" {
		t.Errorf("RolePower = %q, want Jerome Archer", page.RolePower)
	}
	for _, s := range page.Systems {
		if s.PledgeRole != search.RoleUndermining || s.ControllingPower == "" || s.ControllingPower == "Jerome Archer" ||
			s.PowerState == search.PowerStateUnoccupied {
			t.Errorf("%s: role %q, controlled by %q, %s; want undermining, by another Power", s.Name, s.PledgeRole, s.ControllingPower, s.PowerState)
		}
	}
}

// TestUnderminingWithNoOtherPowerSendsNoSearch checks that a search for the
// systems to undermine, when Spansh's controlling_power list holds no Power
// but the one pledged to, sends no search and answers with an empty page: a
// group filter is never written with no value.
func TestUnderminingWithNoOtherPowerSendsNoSearch(t *testing.T) {
	r := newReplay(t)
	r.answerGet(t, fieldControllingPower.path(), "", file(200, "system_field_values/controlling_power_only_jerome_archer.json"))

	page, err := r.svc.Systems(context.Background(), roleUnderminingQuery())
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Systems) != 0 || page.Total != 0 || page.TotalIsCapped {
		t.Errorf("page = %+v, want no rows", page)
	}
	if page.RolePower != "Jerome Archer" {
		t.Errorf("RolePower = %q, want Jerome Archer", page.RolePower)
	}
	if n := r.srv.RequestsTo(systemSearchPath); n != 0 {
		t.Errorf("%d searches sent, want none", n)
	}
}

// TestPowerListsDisagree checks that a Power the Power vocabulary holds,
// Spansh's controlling_power list, and its power list lacks stops a search on
// a system's Powers with a contract error, before any search is sent.
func TestPowerListsDisagree(t *testing.T) {
	r := newReplay(t)
	r.answerGet(t, fieldPower.path(), "", file(200, "system_field_values/power_without_jerome_archer.json"))

	page, err := r.svc.Systems(context.Background(), powersOnUnoccupiedQuery())
	ce := asContract(t, err)
	if ce.Source != sourceName {
		t.Errorf("source = %q, want %q", ce.Source, sourceName)
	}
	wantDetail(t, ce, `"Jerome Archer" is in Spansh's controlling_power list and not in its power list`)
	if len(page.Systems) != 0 {
		t.Errorf("%d rows returned with the error", len(page.Systems))
	}
	if n := r.srv.RequestsTo(systemSearchPath); n != 0 {
		t.Errorf("%d searches sent, want none", n)
	}
}

// TestRecordedPowerListFitsTheBounds holds the recorded power list to what a
// row can show of it: at most search.MaxPowers names, each of at most
// search.MaxPowerNameChars characters, and the same names as the
// controlling_power list. TestLiveSystemLists holds the real list to the
// same.
func TestRecordedPowerListFitsTheBounds(t *testing.T) {
	if problems := powerListProblems(recordedList(t, fieldPower), recordedList(t, fieldControllingPower)); len(problems) > 0 {
		t.Errorf("the recorded power list: %q", problems)
	}
	t.Run("the_check_can_fail", func(t *testing.T) {
		long := "A Power Whose Name Is Far Too Long"
		for name, c := range map[string]struct{ power, controlling []string }{
			"too_many":  {append(slices.Clone(recordedList(t, fieldPower)), "Made Up Power"), nil},
			"too_long":  {[]string{long}, []string{long}},
			"disagrees": {[]string{"Made Up Power"}, []string{"Other Made Up Power"}},
		} {
			if c.controlling == nil {
				c.controlling = c.power
			}
			if len(powerListProblems(c.power, c.controlling)) == 0 {
				t.Errorf("%s: no problem found", name)
			}
		}
	})
}

// powerListProblems returns what is wrong with power, Spansh's power list,
// for a row to show it whole: more names than search.MaxPowers, a name longer
// than search.MaxPowerNameChars characters, or a name that controlling, the
// controlling_power list, does not share.
func powerListProblems(power, controlling []string) []string {
	var problems []string
	if len(power) > search.MaxPowers {
		problems = append(problems, "more names than search.MaxPowers")
	}
	for _, p := range power {
		if utf8.RuneCountInString(p) > search.MaxPowerNameChars {
			problems = append(problems, p+" is longer than search.MaxPowerNameChars")
		}
	}
	a, b := slices.Sorted(slices.Values(power)), slices.Sorted(slices.Values(controlling))
	if !slices.Equal(a, b) {
		problems = append(problems, "the power and controlling_power lists differ")
	}
	return problems
}
