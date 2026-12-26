package search_test

import (
	"context"
	"errors"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// The tests of this file cover what a system search asks of one faction, of
// the three Powerplay control figures and of one station.

// askSystems runs q from Sol against a source that answers with rows, whose
// lookups offer each name q gives as itself, and each name of spellings, keyed
// by the name typed, with its spellings.
func askSystems(t *testing.T, q search.SystemQuery, spellings map[string][]string, rows ...search.SystemInfo) (search.SystemPage, *fakeSource, error) {
	t.Helper()
	q.ReferenceSystem = "Sol"
	lookups := map[string][]string{}
	for _, name := range append(slices.Clone(q.FactionsPresent), q.ControllingFaction, strings.TrimSpace(q.StationName)) {
		lookups[name] = []string{name}
	}
	for name, found := range spellings {
		lookups[name] = found
	}
	src := factionSource(factionPage(rows...), lookups)
	src.stationNames = lookups[strings.TrimSpace(q.StationName)]
	p, err := search.NewService(src, fixedNow).Systems(context.Background(), q)
	return p, src, err
}

// meets checks that q takes row and returns it as the service gives it.
func meets(t *testing.T, q search.SystemQuery, row search.SystemInfo) search.SystemInfo {
	t.Helper()
	p, _, err := askSystems(t, q, nil, row)
	if err != nil {
		t.Errorf("error = %v, want the row to pass", err)
	}
	if len(p.Systems) != 1 {
		return search.SystemInfo{}
	}
	return p.Systems[0]
}

// fails checks that row is a breach of q that says text, and is not shown.
func fails(t *testing.T, text string, q search.SystemQuery, row search.SystemInfo) {
	t.Helper()
	p, _, err := askSystems(t, q, nil, row)
	isBreach(t, err, text)
	if len(p.Systems) != 0 {
		t.Errorf("%d rows returned with the error", len(p.Systems))
	}
}

// refusedSystems checks that q is refused with exactly want before any call.
func refusedSystems(t *testing.T, q search.SystemQuery, want search.InvalidQueryError) {
	t.Helper()
	_, src, err := askSystems(t, q, nil)
	isRefusal(t, err, want)
	if len(src.calls) != 0 {
		t.Errorf("calls = %q for a refused query, want none", src.calls)
	}
}

// TestOneFactionMeetsAll checks that all a search asks of a faction is met by
// one and the same faction, one of those it names when it names some, and that
// the row shows it. Each breach has a second faction that meets what the first
// lacks.
func TestOneFactionMeetsAll(t *testing.T) {
	faction := func(name, state string, percent float64, g search.Government, a search.Allegiance) search.FactionPresence {
		return search.FactionPresence{Name: name, State: state, Influence: percent / 100, GovernmentValue: g, Allegiance: a}
	}
	// Red and Blue each meet what the other lacks.
	red := faction("Red", "Boom", 60, search.GovernmentCorporate, search.AllegianceEmpire)
	blue := faction("Blue", "War", 10, search.GovernmentDemocracy, search.AllegianceFederation)
	grey := faction("Grey", "Boom", 30, search.GovernmentDemocracy, search.AllegianceIndependent)
	row := func(controlling string, factions ...search.FactionPresence) search.SystemInfo {
		return search.SystemInfo{ID: 1, Name: "System A", ControllingFaction: controlling, Factions: factions}
	}
	shows := func(t *testing.T, got search.SystemInfo, omitted int, names ...string) {
		t.Helper()
		var shown []string
		for _, f := range got.Factions {
			shown = append(shown, f.Name)
		}
		if !slices.Equal(shown, names) || got.FactionsOmitted != omitted {
			t.Errorf("shows %q and %d left out, want %q and %d", shown, got.FactionsOmitted, names, omitted)
		}
	}
	corporate := []search.Government{search.GovernmentCorporate}
	democracy := []search.Government{search.GovernmentDemocracy}
	federal := []search.Allegiance{search.AllegianceFederation}

	t.Run("two_factions_do_not_add_up", func(t *testing.T) {
		both := row("Red", red, blue)
		for name, q := range map[string]search.SystemQuery{
			"government and allegiance": {FactionGovernments: corporate, FactionAllegiances: federal},
			"government and influence":  {FactionGovernments: democracy, MinFactionInfluencePercent: ptr(50.0)},
			"allegiance and influence":  {FactionAllegiances: federal, MinFactionInfluencePercent: ptr(50.0)},
			"the two ends of influence": {MinFactionInfluencePercent: ptr(20.0), MaxFactionInfluencePercent: ptr(50.0)},
		} {
			t.Run(name, func(t *testing.T) {
				fails(t, "no faction has a", q, both)
			})
		}
		shows(t, meets(t, search.SystemQuery{FactionGovernments: corporate, FactionAllegiances: []search.Allegiance{search.AllegianceEmpire},
			MinFactionInfluencePercent: ptr(50.0)}, both), 0, "Red")
	})
	t.Run("with_a_state", func(t *testing.T) {
		q := search.SystemQuery{FactionStates: []string{"boom"}, FactionGovernments: democracy}
		fails(t, `no faction is in any of the states ["Boom"] and has a government of [democracy]`, q, row("Red", red, blue))
		// An active state counts, of the same faction.
		active := blue
		active.ActiveStates = []string{"Boom"}
		shows(t, meets(t, q, row("Red", red, active)), 0, "Blue")
	})
	t.Run("with_a_named_faction", func(t *testing.T) {
		q := search.SystemQuery{FactionsPresent: []string{"Blue"}, MinFactionInfluencePercent: ptr(50.0)}
		fails(t, `no faction named "Blue" has an influence of at least 50 percent`, q, row("Red", red, blue))
		q.MinFactionInfluencePercent = ptr(10.0)
		shows(t, meets(t, q, row("Red", red, blue)), 0, "Blue")
	})
	t.Run("a_state_of_the_named_faction", func(t *testing.T) {
		q := search.SystemQuery{FactionsPresent: []string{"Blue"}, FactionStates: []string{"Boom"}}
		fails(t, `no faction named "Blue" is in any of the states ["Boom"]`, q, row("Red", red, blue))
		q.FactionStates = []string{"War"}
		shows(t, meets(t, q, row("Red", red, blue)), 0, "Blue")
	})
	t.Run("one_of_several_names", func(t *testing.T) {
		q := search.SystemQuery{FactionsPresent: []string{"Blue", "Red"}, FactionStates: []string{"Boom"}, MinFactionInfluencePercent: ptr(50.0)}
		shows(t, meets(t, q, row("Red", red, blue, grey)), 0, "Red", "Blue")
		// Neither meets both, though each meets one of the two.
		poor, quiet := red, blue
		poor.Influence, quiet.Influence = 0.1, 0.6
		fails(t, `no faction named one of ["Blue" "Red"]`, q, row("Red", poor, quiet))
		// Every spelling of a name counts.
		p, src, err := askSystems(t, search.SystemQuery{FactionsPresent: []string{"red", "Blue"}, FactionStates: []string{"Boom"}},
			map[string][]string{"red": {"RED", "Red"}}, row("Red", red, blue))
		if err != nil || len(p.Systems) != 1 {
			t.Fatalf("%d rows, %v; want the row", len(p.Systems), err)
		}
		if got, want := src.systemQueries[0].SearchedConditionFactions(), []string{"RED", "Red", "Blue"}; !slices.Equal(got, want) {
			t.Errorf("the names that may meet the conditions = %q, want %q", got, want)
		}
	})
	t.Run("every_name_is_still_present", func(t *testing.T) {
		q := search.SystemQuery{FactionsPresent: []string{"Red", "Blue"}, FactionStates: []string{"Boom"}}
		fails(t, `lists no faction named "Blue"`, q, row("Red", red, grey))
	})
	t.Run("the_controlling_faction", func(t *testing.T) {
		q := search.SystemQuery{ControllingFaction: "Blue", FactionStates: []string{"Boom"}}
		fails(t, `no faction named "Blue" that controls it is in any of the states ["Boom"]`, q, row("Blue", red, blue))
		q.FactionStates = []string{"War"}
		shows(t, meets(t, q, row("Blue", red, blue)), 0, "Blue")
		// The faction must control the system still.
		_, _, err := askSystems(t, q, nil, row("Red", red, blue))
		isBreach(t, err, "Blue")
		// Another faction of a spelling of the name is not the one in control.
		shouted := blue
		shouted.Name, shouted.State = "BLUE", "Boom"
		q.FactionStates = []string{"Boom"}
		_, _, err = askSystems(t, q, map[string][]string{"Blue": {"Blue", "BLUE"}}, row("Blue", shouted, blue))
		isBreach(t, err, "that controls it is in any of the states")
	})
	t.Run("present_beside_controlling", func(t *testing.T) {
		// The one present must meet them, whoever is in control.
		q := search.SystemQuery{FactionsPresent: []string{"Blue"}, ControllingFaction: "Red", FactionStates: []string{"Boom"}}
		fails(t, `no faction named "Blue" is in any`, q, row("Red", red, blue))
		q.FactionStates = []string{"War"}
		shows(t, meets(t, q, row("Red", red, blue, grey)), 0, "Red", "Blue")
		// And the other must still control the system.
		fails(t, `is controlled by the faction "Grey"`, q, row("Grey", red, blue, grey))
	})
	t.Run("states_alone_stay_as_they_were", func(t *testing.T) {
		p, src, err := askSystems(t, search.SystemQuery{FactionStates: []string{"boom"}}, nil, row("Blue", red, blue, grey, red))
		if err != nil {
			t.Fatal(err)
		}
		shows(t, p.Systems[0], 1, "Red", "Red")
		want, err := search.SystemQuery{ReferenceSystem: "Sol", FactionStates: []string{"Boom"}}.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		if got := src.systemQueries[0]; !reflect.DeepEqual(got, want) {
			t.Errorf("the source got %+v, want %+v", got, want)
		}
	})
	t.Run("the_row_shows_it", func(t *testing.T) {
		// Of four that meet the conditions the two of most influence are
		// shown, in the source's order, and the other two counted.
		of := func(name string, percent float64) search.FactionPresence {
			return faction(name, "None", percent, search.GovernmentDemocracy, search.AllegianceFederation)
		}
		q := search.SystemQuery{FactionGovernments: democracy, MaxFactionInfluencePercent: ptr(40.0)}
		shows(t, meets(t, q, row("Red", of("A", 5), of("B", 15), red, of("C", 8), of("D", 12))), 2, "B", "D")
	})
	t.Run("no_other_faction_beside_a_named_one", func(t *testing.T) {
		q := search.SystemQuery{FactionsPresent: []string{"Grey"}, FactionStates: []string{"Boom"}}
		shows(t, meets(t, q, row("Red", red, blue, grey)), 0, "Grey")
	})
	t.Run("just_below_the_limit_fails", func(t *testing.T) {
		q := search.SystemQuery{MinFactionInfluencePercent: ptr(70.0)}
		small := faction("Small", "None", 5, "", "")
		fails(t, "at least 70 percent", q, row("Red", small, faction("Big", "None", 69.96, "", "")))
		meets(t, q, row("Red", small, faction("Big", "None", 70, "", "")))
		// What a fraction loses to rounding does not cost a row.
		meets(t, q, row("Red", small, search.FactionPresence{Name: "Big", Influence: 0.7 - 1e-9}))
		q = search.SystemQuery{MaxFactionInfluencePercent: ptr(5.0)}
		meets(t, q, row("Red", red, small))
		fails(t, "at most 5 percent", q, row("Red", red, faction("Small", "None", 5.04, "", "")))
		// 0 is a limit, not the lack of one.
		q.MaxFactionInfluencePercent = ptr(0.0)
		fails(t, "at most 0 percent", q, row("Red", red, small))
	})
	t.Run("least_above_most_is_refused", func(t *testing.T) {
		refusedSystems(t, search.SystemQuery{MinFactionInfluencePercent: ptr(50.5), MaxFactionInfluencePercent: ptr(50.0)},
			search.InvalidQueryError{Field: "MinFactionInfluencePercent", Problem: search.ProblemLeastAboveMost, Value: "50.5", Other: "MaxFactionInfluencePercent"})
		meets(t, search.SystemQuery{MinFactionInfluencePercent: ptr(60.0), MaxFactionInfluencePercent: ptr(60.0)}, row("Red", red, blue))
	})
	t.Run("values_outside_their_sets_are_refused", func(t *testing.T) {
		refusedSystems(t, search.SystemQuery{FactionGovernments: []search.Government{search.GovernmentCriminal, search.GovernmentPrison}},
			search.InvalidQueryError{Field: "FactionGovernments", Problem: search.ProblemNotInSet, Value: "prison"})
		refusedSystems(t, search.SystemQuery{FactionAllegiances: []search.Allegiance{search.AllegianceGuardian}},
			search.InvalidQueryError{Field: "FactionAllegiances", Problem: search.ProblemNotInSet, Value: "guardian"})
		for value, problem := range map[float64]search.Problem{-0.5: search.ProblemNegative, 100.5: search.ProblemAboveMax, math.Inf(1): search.ProblemNotFinite} {
			for field, q := range map[string]search.SystemQuery{
				"MinFactionInfluencePercent": {MinFactionInfluencePercent: ptr(value)},
				"MaxFactionInfluencePercent": {MaxFactionInfluencePercent: ptr(value)},
			} {
				q.ReferenceSystem = "Sol"
				var iq *search.InvalidQueryError
				if _, err := q.Normalize(); !errors.As(err, &iq) || iq.Field != field || iq.Problem != problem {
					t.Errorf("%s of %g: error = %v, want %s", field, value, err, problem)
				}
			}
		}
	})
}

// TestControlFigureLimits checks the limits of the three figures of a Power's
// hold on a system.
func TestControlFigureLimits(t *testing.T) {
	held := func(progress float64, reinforcement, undermining int64) search.SystemInfo {
		return search.SystemInfo{ID: 1, Name: "System A", ControllingPower: "Jerome Archer",
			PowerControlProgress: progress, PowerReinforcement: reinforcement, PowerUndermining: undermining}
	}
	all := search.SystemQuery{
		MinPowerControlPercent: ptr(10.0), MaxPowerControlPercent: ptr(90.0),
		MinPowerReinforcement: ptr[int64](100), MaxPowerReinforcement: ptr[int64](200),
		MinPowerUndermining: ptr[int64](5), MaxPowerUndermining: ptr[int64](50),
	}
	t.Run("within", func(t *testing.T) {
		got := meets(t, all, held(0.5, 150, 20))
		if got.PowerControlProgress != 0.5 || got.PowerReinforcement != 150 || got.PowerUndermining != 20 {
			t.Errorf("the row = %+v, want its figures kept", got)
		}
		meets(t, all, held(0.1, 100, 5))
		meets(t, all, held(0.9, 200, 50))
		fails(t, "Power control progress in percent 95, and 10 to 90 was asked for", all, held(0.95, 150, 20))
		fails(t, "Power reinforcement 201, and 100 to 200 was asked for", all, held(0.5, 201, 20))
		fails(t, "Power undermining 51, and 5 to 50 was asked for", all, held(0.5, 150, 51))
	})
	t.Run("zero_is_a_limit", func(t *testing.T) {
		untouched := search.SystemQuery{MaxPowerUndermining: ptr[int64](0)}
		meets(t, untouched, held(0.5, 150, 0))
		fails(t, "Power undermining 1, and at most 0 was asked for", untouched, held(0.5, 150, 1))
		fails(t, "Power control progress in percent -1, and at least 0 was asked for", search.SystemQuery{MinPowerControlPercent: ptr(0.0)}, held(-0.01, 0, 0))
	})
	t.Run("below_0_and_above_100", func(t *testing.T) {
		q := search.SystemQuery{MaxPowerControlPercent: ptr(-0.5)}
		meets(t, q, held(-0.02, 0, 0))
		fails(t, "at most -0.5", q, held(0, 0, 0))
		q = search.SystemQuery{MinPowerControlPercent: ptr(100.5)}
		meets(t, q, held(1.2, 0, 0))
		fails(t, "at least 100.5", q, held(1, 0, 0))
		for _, edge := range []float64{-search.MaxControlFigure, search.MaxControlFigure} {
			if _, err := (search.SystemQuery{ReferenceSystem: "Sol", MinPowerControlPercent: ptr(edge)}).Normalize(); err != nil {
				t.Errorf("a least of %g: %v", edge, err)
			}
		}
		refusedSystems(t, search.SystemQuery{MinPowerControlPercent: ptr(-1000000000.0)},
			search.InvalidQueryError{Field: "MinPowerControlPercent", Problem: search.ProblemBelowMin, Value: "-1e+09"})
		refusedSystems(t, search.SystemQuery{MaxPowerControlPercent: ptr(1000000000.0)},
			search.InvalidQueryError{Field: "MaxPowerControlPercent", Problem: search.ProblemAboveMax, Value: "1e+09"})
		refusedSystems(t, search.SystemQuery{MinPowerControlPercent: ptr(math.Inf(-1))},
			search.InvalidQueryError{Field: "MinPowerControlPercent", Problem: search.ProblemNotFinite, Value: "-Inf"})
		refusedSystems(t, search.SystemQuery{MaxPowerControlPercent: ptr(math.NaN())},
			search.InvalidQueryError{Field: "MaxPowerControlPercent", Problem: search.ProblemNotFinite, Value: "NaN"})
		// The two counts of points are never below 0.
		refusedSystems(t, search.SystemQuery{MinPowerReinforcement: ptr[int64](-1)},
			search.InvalidQueryError{Field: "MinPowerReinforcement", Problem: search.ProblemNegative, Value: "-1"})
		refusedSystems(t, search.SystemQuery{MaxPowerUndermining: ptr[int64](search.MaxControlFigure + 1)},
			search.InvalidQueryError{Field: "MaxPowerUndermining", Problem: search.ProblemAboveMax, Value: "1000000000"})
	})
	t.Run("just_below_the_limit_fails", func(t *testing.T) {
		fails(t, "at least 70", search.SystemQuery{MinPowerControlPercent: ptr(70.0)}, held(0.6996, 0, 0))
		// A count is whole and exact, however large.
		q := search.SystemQuery{MinPowerReinforcement: ptr[int64](5000001)}
		fails(t, "Power reinforcement 5000000, and at least 5000001 was asked for", q, held(0, 5000000, 0))
		meets(t, q, held(0, 5000001, 0))
	})
	t.Run("no_figure_fails", func(t *testing.T) {
		// The figures of a system no Power controls read as 0, which is none.
		free := search.SystemInfo{ID: 1, Name: "System A", PowerState: search.PowerStateUnoccupied}
		for name, q := range map[string]search.SystemQuery{
			"control progress": {MaxPowerControlPercent: ptr(50.0)},
			"reinforcement":    {MinPowerReinforcement: ptr[int64](0)},
			"undermining":      {MaxPowerUndermining: ptr[int64](0)},
		} {
			fails(t, "has no Power "+name, q, free)
		}
		meets(t, search.SystemQuery{}, free)
	})
	t.Run("least_above_most_is_refused", func(t *testing.T) {
		for _, c := range []struct {
			q                  search.SystemQuery
			least, value, most string
		}{
			{search.SystemQuery{MinPowerControlPercent: ptr(0.0), MaxPowerControlPercent: ptr(-5.0)}, "MinPowerControlPercent", "0", "MaxPowerControlPercent"},
			{search.SystemQuery{MinPowerReinforcement: ptr[int64](5000000), MaxPowerReinforcement: ptr[int64](1)}, "MinPowerReinforcement", "5000000", "MaxPowerReinforcement"},
			{search.SystemQuery{MinPowerUndermining: ptr[int64](1), MaxPowerUndermining: ptr[int64](0)}, "MinPowerUndermining", "1", "MaxPowerUndermining"},
		} {
			refusedSystems(t, c.q, search.InvalidQueryError{Field: c.least, Problem: search.ProblemLeastAboveMost, Value: c.value, Other: c.most})
		}
	})
	t.Run("the_callers_limits_are_copied", func(t *testing.T) {
		q := search.SystemQuery{ReferenceSystem: "Sol", MinPowerUndermining: ptr[int64](5), MaxFactionInfluencePercent: ptr(5.0)}
		n, err := q.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		*q.MinPowerUndermining, *q.MaxFactionInfluencePercent = 6, 6
		if *n.MinPowerUndermining != 5 || *n.MaxFactionInfluencePercent != 5 {
			t.Error("changing the caller's limits changed the normalised query")
		}
	})
}

// TestMatchingStationMeetsAll checks that all a search asks of a station is met
// by one and the same station, which is the one the row shows.
func TestMatchingStationMeetsAll(t *testing.T) {
	// near has the service and no large pad; far has the pad and not the
	// service.
	near, far := marketStation("Example Near", 50), marketStation("Example Far", 900)
	near.LargestPad = search.PadMedium
	far.Services = []search.StationService{search.ServiceRepair}
	row := func(stations ...search.SystemStation) search.SystemInfo {
		return search.SystemInfo{ID: 1, Name: "System A", Stations: stations}
	}
	shows := func(t *testing.T, got search.SystemInfo, name string, count int) {
		t.Helper()
		if got.MatchingStation == nil || got.MatchingStation.Name != name || got.MatchingStations != count {
			t.Errorf("matching station %+v of %d, want %s of %d", got.MatchingStation, got.MatchingStations, name, count)
		}
	}
	t.Run("two_stations_do_not_add_up", func(t *testing.T) {
		for name, q := range map[string]search.SystemQuery{
			"service and pad":      {StationService: search.ServiceMarket, StationLargePadOnly: true},
			"service and name":     {StationService: search.ServiceMarket, StationName: "Example Far"},
			"distance and pad":     {MaxStationArrivalLS: 100, StationLargePadOnly: true},
			"distance and name":    {MaxStationArrivalLS: 100, StationName: "Example Far"},
			"all four, of the far": {StationService: search.ServiceRepair, StationName: "Example Far", MaxStationArrivalLS: 100, StationLargePadOnly: true},
		} {
			t.Run(name, func(t *testing.T) { fails(t, "lists 2 stations, and none", q, row(near, far)) })
		}
		fails(t, `offers the service market and is named "Example Far" and is at most 100 ls from the arrival star and has a large pad`,
			search.SystemQuery{StationService: search.ServiceMarket, StationName: "Example Far", MaxStationArrivalLS: 100, StationLargePadOnly: true}, row(near, far))
		shows(t, meets(t, search.SystemQuery{StationService: search.ServiceRepair, StationName: "Example Far", MaxStationArrivalLS: 900, StationLargePadOnly: true},
			row(near, far)), "Example Far", 1)
	})
	t.Run("by_name_alone", func(t *testing.T) {
		shows(t, meets(t, search.SystemQuery{StationName: " Example Far "}, row(near, far)), "Example Far", 1)
		fails(t, `is named "Example Other"`, search.SystemQuery{StationName: "Example Other"}, row(near, far))
		// Resolved as a station's name is, to every spelling, between the
		// names of the lists and the factions.
		shouted := marketStation("EXAMPLE FAR", 10)
		p, src, err := askSystems(t, search.SystemQuery{StationName: "example far", FactionStates: []string{"Boom"}, FactionsPresent: []string{"Red"}},
			map[string][]string{"example far": {"Example Far", "EXAMPLE FAR", "Example Fair"}},
			search.SystemInfo{ID: 1, Name: "System A", Stations: []search.SystemStation{far, shouted}, Factions: []search.FactionPresence{{Name: "Red", State: "Boom"}}})
		if err != nil {
			t.Fatal(err)
		}
		shows(t, p.Systems[0], "EXAMPLE FAR", 2)
		if q := src.systemQueries[0]; q.StationName != "Example Far" || !slices.Equal(q.SearchedStationNames(), []string{"Example Far", "EXAMPLE FAR"}) {
			t.Errorf("the source got the name %q and the spellings %q", q.StationName, q.StationSpellings)
		}
		if want := []string{"FindSystems", "Names", "FindStationNames", "FindFactionNames", "Systems"}; !slices.Equal(src.calls, want) {
			t.Errorf("calls = %q, want %q", src.calls, want)
		}
		// An unknown name ends the call with the lookup's names and no search.
		_, src, err = askSystems(t, search.SystemQuery{StationName: "Exampel"}, map[string][]string{"Exampel": {"Example Far"}})
		var unknown *search.UnknownNameError
		if !errors.As(err, &unknown) || unknown.Vocabulary != search.VocabStation || !slices.Equal(unknown.Suggestions, []string{"Example Far"}) {
			t.Errorf("error = %v, want an unknown station with the lookup's name", err)
		}
		if slices.Contains(src.calls, "Systems") {
			t.Errorf("calls = %q, want no search", src.calls)
		}
		// A blank one asks for no station, and spellings a query brought are
		// never searched for.
		p, src, err = askSystems(t, search.SystemQuery{StationName: "  ", StationSpellings: []string{"Example Far"}}, nil, row(near, far))
		if err != nil || p.Systems[0].MatchingStation != nil || slices.Contains(src.calls, "FindStationNames") || src.systemQueries[0].StationSpellings != nil {
			t.Errorf("a blank name: %v, page %+v, calls %q", err, p, src.calls)
		}
	})
	t.Run("by_distance_and_pad", func(t *testing.T) {
		shows(t, meets(t, search.SystemQuery{MaxStationArrivalLS: 50}, row(near, far)), "Example Near", 1)
		shows(t, meets(t, search.SystemQuery{StationLargePadOnly: true}, row(near, far)), "Example Far", 1)
		unknown := far
		unknown.LargestPad = search.PadUnknown
		fails(t, "has a large pad", search.SystemQuery{StationLargePadOnly: true}, row(near, unknown))
		fails(t, "is at most 49.5 ls", search.SystemQuery{MaxStationArrivalLS: 49.5}, row(near, far))
		refusedSystems(t, search.SystemQuery{MaxStationArrivalLS: -1},
			search.InvalidQueryError{Field: "MaxStationArrivalLS", Problem: search.ProblemNegative, Value: "-1"})
	})
	t.Run("the_nearest_is_shown", func(t *testing.T) {
		// The nearest that meets all of it, not the nearest station.
		farther := marketStation("Example Farther", 950)
		shows(t, meets(t, search.SystemQuery{StationLargePadOnly: true}, row(farther, near, far)), "Example Far", 2)
	})
	t.Run("a_carrier_does_not_count", func(t *testing.T) {
		carrier, settlement, untyped := marketStation("Example Carrier", 1), marketStation("Example Settlement", 2), marketStation("Example Untyped", 3)
		carrier.Class, settlement.Class, untyped.Type = search.ClassFleetCarrier, search.ClassSettlement, ""
		for name, q := range map[string]search.SystemQuery{
			"distance": {MaxStationArrivalLS: 100}, "pad": {StationLargePadOnly: true}, "name": {StationName: "Example Carrier"},
		} {
			t.Run(name, func(t *testing.T) { fails(t, "lists 3 stations, and none", q, row(carrier, settlement, untyped)) })
		}
		shows(t, meets(t, search.SystemQuery{MaxStationArrivalLS: 100}, row(carrier, settlement, untyped, near)), "Example Near", 1)
	})
}
