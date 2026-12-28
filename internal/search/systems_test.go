package search_test

import (
	"context"
	"errors"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// powerNames is Spansh's systems controlling_power list.
var powerNames = []string{
	"A. Lavigny-Duval", "Aisling Duval", "Archon Delaine", "Denton Patreus", "Edmund Mahon", "Felicia Winters",
	"Jerome Archer", "Li Yong-Rui", "Nakato Kaine", "Pranav Antal", "Yuri Grom", "Zemina Torval",
}

// factionStateNames is the state list of Spansh's systems
// minor_faction_presences values.
var factionStateNames = []string{
	"Blight", "Boom", "Bust", "Civil Liberty", "Civil Unrest", "Civil War", "Drought", "Election",
	"Expansion", "Famine", "Infrastructure Failure", "Investment", "Lockdown", "Natural Disaster", "None",
	"Outbreak", "Pirate Attack", "Public Holiday", "Retreat", "Terrorist Attack", "War",
}

func systemSource(page search.SystemPage) *fakeSource {
	return &fakeSource{
		systems:    []search.System{sol},
		systemPage: page,
		names: map[search.OpenVocabulary][]string{
			search.VocabPower:        powerNames,
			search.VocabFactionState: factionStateNames,
		},
	}
}

// strictSystemRaw asks for something of every kind VerifySystems checks, as
// a caller writes it.
func strictSystemRaw() search.SystemQuery {
	return search.SystemQuery{
		ReferenceSystem:   "  SOL ",
		MaxDistanceLY:     50,
		Allegiances:       []search.Allegiance{search.AllegianceEmpire, search.AllegianceFederation},
		Securities:        []search.Security{search.SecurityHigh, search.SecurityMedium},
		Governments:       []search.Government{search.GovernmentPatronage, search.GovernmentCriminal},
		PrimaryEconomies:  []search.Economy{search.EconomyIndustrial, search.EconomyHighTech},
		FactionStates:     []string{"boom", " civil  war"},
		ControllingPowers: []string{"jerome archer", "Li Yong Rui"},
		PowerStates:       []search.PowerState{search.PowerStateFortified, search.PowerStateStronghold},
		MinPopulation:     1000,
		Limit:             3,
	}
}

// strictSystemQuery is strictSystemRaw as the source receives it:
// normalised, with its faction states and Powers in Spansh's spelling.
func strictSystemQuery(t *testing.T) search.SystemQuery {
	t.Helper()
	return systemServiced(t, strictSystemRaw())
}

// systemServiced returns q as a Service hands it to the source.
func systemServiced(t *testing.T, q search.SystemQuery) search.SystemQuery {
	t.Helper()
	src := systemSource(search.SystemPage{})
	if _, err := search.NewService(src, fixedNow).Systems(context.Background(), q); err != nil {
		t.Fatal(err)
	}
	if len(src.systemQueries) != 1 {
		t.Fatalf("source queried %d times, want once", len(src.systemQueries))
	}
	return src.systemQueries[0]
}

// strictSystem satisfies strictSystemQuery at the given distance. Its first
// faction is in Boom; its second is in Civil War only as an active state; its
// third is in no asked state.
func strictSystem(id uint64, distance float64) search.SystemInfo {
	return search.SystemInfo{
		ID:                  10477373803 + id,
		Name:                "System " + string(rune('A'+id%26)),
		DistanceLY:          distance,
		Allegiance:          search.AllegianceEmpire,
		Government:          "Patronage",
		GovernmentValue:     search.GovernmentPatronage,
		Security:            search.SecurityHigh,
		PrimaryEconomy:      "Industrial",
		PrimaryEconomyValue: search.EconomyIndustrial,
		Population:          5000,
		ControllingFaction:  "Faction One",
		Factions: []search.FactionPresence{
			{Name: "Faction One", State: "Boom", ActiveStates: []string{"Boom", "Election"}, Influence: 0.4},
			{Name: "Faction Two", State: "None", ActiveStates: []string{"Civil War"}, Influence: 0.35},
			{Name: "Faction Three", State: "Expansion", Influence: 0.25},
		},
		ControllingPower:     "Jerome Archer",
		Powers:               []string{"Jerome Archer", "Nakato Kaine"},
		PowerState:           search.PowerStateFortified,
		PowerControlProgress: 0.48,
		PowerReinforcement:   1200,
		PowerUndermining:     300,
		UpdatedAt:            time.Date(2026, 12, 4, 15, 8, 17, 0, time.UTC),
	}
}

// strictSystemPage holds three rows that satisfy strictSystemQuery. Row 1
// answers the faction states only through an active state.
func strictSystemPage() search.SystemPage {
	only := strictSystem(2, 4.5)
	only.Factions = []search.FactionPresence{
		{Name: "Faction Two", State: "None", ActiveStates: []string{"Civil War"}, Influence: 0.6},
		{Name: "Faction Three", State: "Expansion", Influence: 0.4},
	}
	only.ControllingPower = "Li Yong-Rui"
	only.Powers = []string{"Li Yong-Rui"}
	only.Allegiance = search.AllegianceFederation
	only.Security = search.SecurityMedium
	only.PowerState = search.PowerStateStronghold
	return search.SystemPage{
		Systems: []search.SystemInfo{strictSystem(1, 4.5), only, strictSystem(3, 40)},
		Total:   42,
		Limit:   3,
	}
}

// nearestSystems is the order Normalize gives a system query that names none.
var nearestSystems = search.SortOrder[search.SystemOrder]{By: search.SystemOrderDistance, Direction: search.SortAscending}

func TestNormalizeSystemDefaults(t *testing.T) {
	tests := []struct {
		name string
		in   search.SystemQuery
		want search.SystemQuery
	}{
		{
			name: "bare query",
			in:   search.SystemQuery{ReferenceSystem: "Sol"},
			want: search.SystemQuery{ReferenceSystem: "Sol", Limit: search.DefaultLimit, Sort: nearestSystems},
		},
		{
			name: "names trimmed",
			in: search.SystemQuery{
				ReferenceSystem:   " Sol\t",
				FactionStates:     []string{" boom "},
				ControllingPowers: []string{"\tJerome Archer "},
			},
			want: search.SystemQuery{
				ReferenceSystem:   "Sol",
				FactionStates:     []string{"boom"},
				ControllingPowers: []string{"Jerome Archer"},
				Limit:             search.DefaultLimit,
				Sort:              nearestSystems,
			},
		},
		{
			name: "given values kept",
			in: search.SystemQuery{
				ReferenceSystem:   "Achenar",
				MaxDistanceLY:     50,
				Allegiances:       []search.Allegiance{search.AllegianceEmpire, search.AllegiancePilotsFederation},
				Securities:        []search.Security{search.SecurityHigh, search.SecurityAnarchy},
				FactionStates:     []string{"Boom", "Civil War"},
				ControllingPowers: []string{"Li Yong-Rui"},
				PowerStates:       []search.PowerState{search.PowerStateUnoccupied, search.PowerStateExploited},
				MinPopulation:     1_000_000_000,
				Limit:             search.MaxLimit,
				Page:              3,
			},
			want: search.SystemQuery{
				ReferenceSystem:   "Achenar",
				MaxDistanceLY:     50,
				Allegiances:       []search.Allegiance{search.AllegianceEmpire, search.AllegiancePilotsFederation},
				Securities:        []search.Security{search.SecurityHigh, search.SecurityAnarchy},
				FactionStates:     []string{"Boom", "Civil War"},
				ControllingPowers: []string{"Li Yong-Rui"},
				PowerStates:       []search.PowerState{search.PowerStateUnoccupied, search.PowerStateExploited},
				MinPopulation:     1_000_000_000,
				Limit:             search.MaxLimit,
				Page:              3,
				Sort:              nearestSystems,
			},
		},
		{
			name: "repeats asked for once, at the first place",
			in: search.SystemQuery{
				ReferenceSystem:   "Sol",
				Allegiances:       []search.Allegiance{search.AllegianceEmpire, search.AllegianceAlliance, search.AllegianceEmpire},
				Securities:        []search.Security{search.SecurityLow, search.SecurityLow},
				FactionStates:     []string{"Boom", "War", " Boom"},
				ControllingPowers: []string{"Yuri Grom", "Yuri Grom "},
				PowerStates:       []search.PowerState{search.PowerStateFortified, search.PowerStateFortified},
			},
			want: search.SystemQuery{
				ReferenceSystem:   "Sol",
				Allegiances:       []search.Allegiance{search.AllegianceEmpire, search.AllegianceAlliance},
				Securities:        []search.Security{search.SecurityLow},
				FactionStates:     []string{"Boom", "War"},
				ControllingPowers: []string{"Yuri Grom"},
				PowerStates:       []search.PowerState{search.PowerStateFortified},
				Limit:             search.DefaultLimit,
				Sort:              nearestSystems,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.in.Normalize()
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Normalize =\n%+v\nwant\n%+v", got, tc.want)
			}
			again, err := got.Normalize()
			if err != nil || !reflect.DeepEqual(again, got) {
				t.Errorf("Normalize is not idempotent: %+v, %v", again, err)
			}
		})
	}
	t.Run("the caller's query is not shared", func(t *testing.T) {
		in := strictSystemRaw()
		before := strictSystemRaw()
		got, err := in.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		got.Allegiances[0] = search.AllegianceGuardian
		got.Securities[0] = search.SecurityAnarchy
		got.Governments[0] = search.GovernmentNone
		got.PrimaryEconomies[0] = search.EconomyNone
		got.FactionStates[0] = "changed"
		got.ControllingPowers[0] = "changed"
		got.PowerStates[0] = search.PowerStateUnoccupied
		if !reflect.DeepEqual(in, before) {
			t.Errorf("changing the normalised query changed the caller's:\n%+v\nwas\n%+v", in, before)
		}
	})
}

func TestNormalizeSystemRejects(t *testing.T) {
	with := func(mod func(q *search.SystemQuery)) search.SystemQuery {
		q := search.SystemQuery{ReferenceSystem: "Sol"}
		mod(&q)
		return q
	}
	tests := []struct {
		name    string
		in      search.SystemQuery
		field   string
		problem search.Problem
		value   string
	}{
		{"no reference system", search.SystemQuery{ReferenceSystem: " \t"},
			"ReferenceSystem", search.ProblemMissing, " \t"},
		{"negative distance", with(func(q *search.SystemQuery) { q.MaxDistanceLY = -1 }),
			"MaxDistanceLY", search.ProblemNegative, "-1"},
		{"distance not a number", with(func(q *search.SystemQuery) { q.MaxDistanceLY = math.NaN() }),
			"MaxDistanceLY", search.ProblemNotFinite, "NaN"},
		{"infinite distance", with(func(q *search.SystemQuery) { q.MaxDistanceLY = math.Inf(1) }),
			"MaxDistanceLY", search.ProblemNotFinite, "+Inf"},
		{"negative population", with(func(q *search.SystemQuery) { q.MinPopulation = -5 }),
			"MinPopulation", search.ProblemNegative, "-5"},
		{"allegiance outside its set", with(func(q *search.SystemQuery) {
			q.Allegiances = []search.Allegiance{search.AllegianceEmpire, "Empire"}
		}), "Allegiances", search.ProblemNotInSet, "Empire"},
		{"security outside its set", with(func(q *search.SystemQuery) {
			q.Securities = []search.Security{"$GAME_SECURITY_HIGH;"}
		}), "Securities", search.ProblemNotInSet, "$GAME_SECURITY_HIGH;"},
		{"the security level anarchy as a government", with(func(q *search.SystemQuery) {
			q.Governments = []search.Government{search.GovernmentCriminal, "anarchy"}
		}), "Governments", search.ProblemNotInSet, "anarchy"},
		{"primary economy outside its set", with(func(q *search.SystemQuery) {
			q.PrimaryEconomies = []search.Economy{"High Tech"}
		}), "PrimaryEconomies", search.ProblemNotInSet, "High Tech"},
		{"Power state outside its set", with(func(q *search.SystemQuery) {
			q.PowerStates = []search.PowerState{"contested"}
		}), "PowerStates", search.ProblemNotInSet, "contested"},
		{"empty faction state", with(func(q *search.SystemQuery) { q.FactionStates = []string{"Boom", "  "} }),
			"FactionStates", search.ProblemMissing, "  "},
		{"empty Power", with(func(q *search.SystemQuery) { q.ControllingPowers = []string{""} }),
			"ControllingPowers", search.ProblemMissing, ""},
		{"negative limit", with(func(q *search.SystemQuery) { q.Limit = -1 }),
			"Limit", search.ProblemNegative, "-1"},
		{"limit above the most", with(func(q *search.SystemQuery) { q.Limit = search.MaxLimit + 1 }),
			"Limit", search.ProblemAboveMax, "26"},
		{"negative page", with(func(q *search.SystemQuery) { q.Page = -1 }),
			"Page", search.ProblemNegative, "-1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.in.Normalize()
			var iq *search.InvalidQueryError
			if !errors.As(err, &iq) {
				t.Fatalf("Normalize error = %v, want *InvalidQueryError", err)
			}
			if iq.Field != tc.field || iq.Problem != tc.problem || iq.Value != tc.value {
				t.Errorf("error = %+v, want field %q, problem %q, value %q", *iq, tc.field, tc.problem, tc.value)
			}
			if !reflect.DeepEqual(got, search.SystemQuery{}) {
				t.Errorf("Normalize returned a query with its error: %+v", got)
			}
			src := systemSource(strictSystemPage())
			p, err := search.NewService(src, fixedNow).Systems(context.Background(), tc.in)
			if !errors.As(err, &iq) {
				t.Errorf("Service error = %v, want *InvalidQueryError", err)
			}
			if len(src.calls) != 0 {
				t.Errorf("calls = %q, want none", src.calls)
			}
			if !reflect.DeepEqual(p, search.SystemPage{}) {
				t.Errorf("page = %+v, want empty", p)
			}
		})
	}
}

// resolvedSystemQuery runs q through a Service and returns the query the
// source received and the calls made.
func resolvedSystemQuery(t *testing.T, q search.SystemQuery) (search.SystemQuery, *fakeSource) {
	t.Helper()
	q.ReferenceSystem = "Sol"
	src := systemSource(search.SystemPage{})
	if _, err := search.NewService(src, fixedNow).Systems(context.Background(), q); err != nil {
		t.Fatal(err)
	}
	if len(src.systemQueries) != 1 {
		t.Fatalf("source queried %d times, want once", len(src.systemQueries))
	}
	return src.systemQueries[0], src
}

func TestResolvePowerNames(t *testing.T) {
	for _, tc := range []struct {
		name  string
		given []string
		want  []string
	}{
		{"in lower case", []string{"jerome archer"}, []string{"Jerome Archer"}},
		{"without the hyphen", []string{"Li Yong Rui"}, []string{"Li Yong-Rui"}},
		{"without the initial's punctuation", []string{"a lavigny duval"}, []string{"A. Lavigny-Duval"}},
		{"run together", []string{"ALavignyDuval"}, []string{"A. Lavigny-Duval"}},
		{"the exact spelling", []string{"Aisling Duval"}, []string{"Aisling Duval"}},
		{"two Powers, in the caller's order", []string{"zemina torval", "denton patreus"}, []string{"Zemina Torval", "Denton Patreus"}},
		{"two spellings of one Power asked for once", []string{"li yong-rui", "Pranav Antal", "LI YONG RUI"},
			[]string{"Li Yong-Rui", "Pranav Antal"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := search.SystemQuery{ControllingPowers: tc.given}
			before := slices.Clone(tc.given)
			got, src := resolvedSystemQuery(t, raw)
			if !slices.Equal(got.ControllingPowers, tc.want) {
				t.Errorf("source searched for Powers %q, want %q", got.ControllingPowers, tc.want)
			}
			if !slices.Equal(src.calls, []string{"FindSystems", "Names", "Systems"}) {
				t.Errorf("calls = %q, want the Power list fetched once, before the search", src.calls)
			}
			if !slices.Equal(src.vocabs, []search.OpenVocabulary{search.VocabPower}) {
				t.Errorf("vocabularies fetched = %q, want the Power list", src.vocabs)
			}
			if !slices.Equal(raw.ControllingPowers, before) {
				t.Errorf("the caller's Powers changed to %q", raw.ControllingPowers)
			}
		})
	}
	// match.Match ignores case, spaces and punctuation, and nothing more: a name
	// that leaves out part of a Power's name resolves to no Power at all,
	// and the closest names are offered instead.
	for _, tc := range []struct {
		given       string
		suggestions []string
	}{
		{"Lavigny Duval", []string{"A. Lavigny-Duval", "Aisling Duval"}},
		{"Duval", []string{"Aisling Duval", "A. Lavigny-Duval"}},
		{"Archer", []string{"Jerome Archer"}},
	} {
		t.Run(tc.given+" does not resolve", func(t *testing.T) {
			src := systemSource(strictSystemPage())
			_, err := search.NewService(src, fixedNow).Systems(context.Background(),
				search.SystemQuery{ReferenceSystem: "Sol", ControllingPowers: []string{tc.given}})
			var un *search.UnknownNameError
			if !errors.As(err, &un) {
				t.Fatalf("error = %v, want *UnknownNameError", err)
			}
			if un.Vocabulary != search.VocabPower || un.Name != tc.given || !slices.Equal(un.Suggestions, tc.suggestions) {
				t.Errorf("error = %+v, want vocabulary %s, name %q, suggestions %q", *un, search.VocabPower, tc.given, tc.suggestions)
			}
		})
	}
	t.Run("no list fetched without Powers or faction states", func(t *testing.T) {
		_, src := resolvedSystemQuery(t, search.SystemQuery{
			Allegiances: []search.Allegiance{search.AllegianceEmpire},
			PowerStates: []search.PowerState{search.PowerStateFortified},
		})
		if !slices.Equal(src.calls, []string{"FindSystems", "Systems"}) {
			t.Errorf("calls = %q, want no names fetched", src.calls)
		}
	})
}

func TestResolveFactionStates(t *testing.T) {
	for _, tc := range []struct {
		name  string
		given []string
		want  []string
	}{
		{"in lower case", []string{"boom"}, []string{"Boom"}},
		{"of two words, spaced oddly", []string{"civil  war"}, []string{"Civil War"}},
		{"run together", []string{"CivilWar"}, []string{"Civil War"}},
		{"the state named None", []string{"none"}, []string{"None"}},
		{"two states, in the caller's order", []string{"war", "boom"}, []string{"War", "Boom"}},
		{"two spellings of one state asked for once", []string{"boom", "investment", "BOOM"}, []string{"Boom", "Investment"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := search.SystemQuery{FactionStates: tc.given}
			before := slices.Clone(tc.given)
			got, src := resolvedSystemQuery(t, raw)
			if !slices.Equal(got.FactionStates, tc.want) {
				t.Errorf("source searched for faction states %q, want %q", got.FactionStates, tc.want)
			}
			if !slices.Equal(src.vocabs, []search.OpenVocabulary{search.VocabFactionState}) {
				t.Errorf("vocabularies fetched = %q, want the faction state list", src.vocabs)
			}
			if !slices.Equal(raw.FactionStates, before) {
				t.Errorf("the caller's faction states changed to %q", raw.FactionStates)
			}
		})
	}
	t.Run("faction states, then Powers, each list once", func(t *testing.T) {
		got, src := resolvedSystemQuery(t, search.SystemQuery{
			FactionStates:     []string{"boom", "election"},
			ControllingPowers: []string{"felicia winters", "edmund mahon"},
		})
		if !slices.Equal(src.calls, []string{"FindSystems", "Names", "Names", "Systems"}) {
			t.Errorf("calls = %q, want the system, two lists, then the search", src.calls)
		}
		if !slices.Equal(src.vocabs, []search.OpenVocabulary{search.VocabFactionState, search.VocabPower}) {
			t.Errorf("vocabularies fetched = %q, want faction states, then Powers", src.vocabs)
		}
		if !slices.Equal(got.FactionStates, []string{"Boom", "Election"}) ||
			!slices.Equal(got.ControllingPowers, []string{"Felicia Winters", "Edmund Mahon"}) {
			t.Errorf("source searched for %q and %q", got.FactionStates, got.ControllingPowers)
		}
	})
	t.Run("an unknown state stops the search", func(t *testing.T) {
		src := systemSource(strictSystemPage())
		p, err := search.NewService(src, fixedNow).Systems(context.Background(),
			search.SystemQuery{ReferenceSystem: "Sol", FactionStates: []string{"Boom", "Civil Wr"}})
		var un *search.UnknownNameError
		if !errors.As(err, &un) {
			t.Fatalf("error = %v, want *UnknownNameError", err)
		}
		if un.Vocabulary != search.VocabFactionState || un.Name != "Civil Wr" || len(un.Suggestions) == 0 || un.Suggestions[0] != "Civil War" {
			t.Errorf("error = %+v, want the faction state list, the name, and Civil War first", *un)
		}
		if slices.Contains(src.calls, "Systems") {
			t.Error("the search ran with a state the source does not list")
		}
		if !reflect.DeepEqual(p, search.SystemPage{}) {
			t.Errorf("page = %+v, want empty", p)
		}
	})
}

func TestUnknownPowerStopsSearch(t *testing.T) {
	for _, tc := range []struct {
		name        string
		query       search.SystemQuery
		given       string
		suggestions []string
	}{
		{"misspelt Power", search.SystemQuery{ControllingPowers: []string{"Jerome Archr"}},
			"Jerome Archr", []string{"Jerome Archer"}},
		{"unknown second Power", search.SystemQuery{ControllingPowers: []string{"Yuri Grom", "Zzzzqqq"}},
			"Zzzzqqq", nil},
		{"a faction name is not a Power", search.SystemQuery{ControllingPowers: []string{"Mother Gaia"}},
			"Mother Gaia", nil},
		{"unknown Power after a known faction state", search.SystemQuery{
			FactionStates:     []string{"Boom"},
			ControllingPowers: []string{"Qqqzzz"},
		}, "Qqqzzz", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := tc.query
			q.ReferenceSystem = "Sol"
			src := systemSource(strictSystemPage())
			p, err := search.NewService(src, fixedNow).Systems(context.Background(), q)
			var un *search.UnknownNameError
			if !errors.As(err, &un) {
				t.Fatalf("error = %v, want *UnknownNameError", err)
			}
			if un.Vocabulary != search.VocabPower || un.Name != tc.given || !slices.Equal(un.Suggestions, tc.suggestions) {
				t.Errorf("error = %+v, want vocabulary %s, name %q, suggestions %q", *un, search.VocabPower, tc.given, tc.suggestions)
			}
			if slices.Contains(src.calls, "Systems") {
				t.Error("the search ran with a Power the source does not list")
			}
			if !reflect.DeepEqual(p, search.SystemPage{}) {
				t.Errorf("page = %+v, want empty", p)
			}
		})
	}
	t.Run("an error fetching names passes through, and no search runs", func(t *testing.T) {
		cause := &search.SourceUnavailableError{Source: "test", RetryLater: true, Err: errors.New("503")}
		src := systemSource(strictSystemPage())
		src.namesErr = cause
		_, err := search.NewService(src, fixedNow).Systems(context.Background(),
			search.SystemQuery{ReferenceSystem: "Sol", ControllingPowers: []string{"Yuri Grom"}})
		if !errors.Is(err, cause) {
			t.Fatalf("error = %v, want the source's error", err)
		}
		if slices.Contains(src.calls, "Systems") {
			t.Error("the search ran after the names could not be fetched")
		}
	})
}

func TestVerifySystemsAccepts(t *testing.T) {
	t.Run("rows that satisfy every filter, one only through an active state", func(t *testing.T) {
		if err := search.VerifySystems(strictSystemQuery(t), strictSystemPage()); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("empty page", func(t *testing.T) {
		if err := search.VerifySystems(strictSystemQuery(t), search.SystemPage{}); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("limits and minimums met exactly or within rounding", func(t *testing.T) {
		p := strictSystemPage()
		p.Systems[0].Population = 1000
		p.Systems[2].DistanceLY = 50.0001
		if err := search.VerifySystems(strictSystemQuery(t), p); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("a row matched only through an active state, the main state matching nothing", func(t *testing.T) {
		q := systemServiced(t, search.SystemQuery{ReferenceSystem: "Sol", FactionStates: []string{"Boom"}})
		row := search.SystemInfo{ID: 1, Name: "X", Factions: []search.FactionPresence{
			{Name: "F", State: "Expansion", ActiveStates: []string{"Expansion", "Boom"}},
		}}
		if err := search.VerifySystems(q, search.SystemPage{Systems: []search.SystemInfo{row}}); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("rows with more factions and Powers than a row keeps", func(t *testing.T) {
		p := strictSystemPage()
		p.Systems[0].Factions = append(p.Systems[0].Factions,
			search.FactionPresence{Name: "Faction Four", State: "Boom"},
			search.FactionPresence{Name: "Faction Five", State: "Civil War"})
		p.Systems[0].Powers = slices.Clone(powerNames)
		if err := search.VerifySystems(strictSystemQuery(t), p); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("a query with no filters takes any system", func(t *testing.T) {
		q := systemServiced(t, search.SystemQuery{ReferenceSystem: "Sol"})
		p := strictSystemPage()
		p.Systems[1] = search.SystemInfo{ID: 2, Name: "Empty", DistanceLY: 4.5}
		if err := search.VerifySystems(q, p); err != nil {
			t.Fatal(err)
		}
	})
}

func TestVerifySystemsRejects(t *testing.T) {
	tests := []struct {
		name   string
		mod    func(q *search.SystemQuery, p *search.SystemPage)
		detail string // part of the error's Detail
	}{
		{"a row beyond the distance", func(_ *search.SystemQuery, p *search.SystemPage) {
			p.Systems[2].DistanceLY = 50.5
		}, `row 2 (system 10477373806, "System D"): distance 50.5 ly is beyond the limit of 50 ly`},
		{"the wrong allegiance", func(_ *search.SystemQuery, p *search.SystemPage) {
			p.Systems[1].Allegiance = search.AllegianceAlliance
		}, `row 1 (system 10477373805, "System C"): allegiance "alliance" is not one of [empire federation]`},
		{"an allegiance the domain does not know", func(_ *search.SystemQuery, p *search.SystemPage) {
			p.Systems[0].Allegiance = ""
		}, `allegiance "" is not one of [empire federation]`},
		{"the wrong security level", func(_ *search.SystemQuery, p *search.SystemPage) {
			p.Systems[0].Security = search.SecurityLow
		}, `security "low" is not one of [high medium]`},
		{"a junk security value, decoded as empty", func(_ *search.SystemQuery, p *search.SystemPage) {
			p.Systems[2].Security = ""
		}, `security "" is not one of [high medium]`},
		{"the wrong government", func(_ *search.SystemQuery, p *search.SystemPage) {
			p.Systems[0].Government, p.Systems[0].GovernmentValue = "Feudal", search.GovernmentFeudal
		}, `government "feudal" ("Feudal") is not one of [patronage criminal]`},
		{"a primary economy the domain does not know", func(_ *search.SystemQuery, p *search.SystemPage) {
			p.Systems[2].PrimaryEconomy, p.Systems[2].PrimaryEconomyValue = "Made Up Economy", ""
		}, `primary economy "" ("Made Up Economy") is not one of [industrial high_tech]`},
		{"no faction in an asked state", func(_ *search.SystemQuery, p *search.SystemPage) {
			p.Systems[1].Factions[0].ActiveStates = []string{"Election"}
		}, `row 1 (system 10477373805, "System C"): no faction is in any of the states ["Boom" "Civil War"]`},
		{"no factions at all", func(_ *search.SystemQuery, p *search.SystemPage) {
			p.Systems[0].Factions = nil
		}, `no faction is in any of the states`},
		{"the wrong controlling Power", func(_ *search.SystemQuery, p *search.SystemPage) {
			p.Systems[2].ControllingPower = "Nakato Kaine"
		}, `controlling Power "Nakato Kaine" is not one of ["Jerome Archer" "Li Yong-Rui"]`},
		{"no Powerplay", func(_ *search.SystemQuery, p *search.SystemPage) {
			p.Systems[0].ControllingPower = ""
		}, `controlling Power "" is not one of`},
		{"the wrong Power state", func(_ *search.SystemQuery, p *search.SystemPage) {
			p.Systems[0].PowerState = search.PowerStateExploited
		}, `Power state "exploited" is not one of [fortified stronghold]`},
		{"too small a population", func(_ *search.SystemQuery, p *search.SystemPage) {
			p.Systems[1].Population = 999
		}, "population 999 is below the minimum of 1000"},
		{"rows out of order", func(_ *search.SystemQuery, p *search.SystemPage) {
			p.Systems[1].DistanceLY = 45
		}, "rows 1 and 2 are not in order of distance: 45 ly before 40 ly"},
		{"more rows than the limit", func(_ *search.SystemQuery, p *search.SystemPage) {
			p.Systems = append(p.Systems, strictSystem(4, 45))
		}, "4 rows on a page of at most 3"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q, p := strictSystemQuery(t), strictSystemPage()
			if err := search.VerifySystems(q, p); err != nil {
				t.Fatalf("the unchanged page fails: %v", err)
			}
			tc.mod(&q, &p)
			err := search.VerifySystems(q, p)
			var ce *search.SourceContractError
			if !errors.As(err, &ce) {
				t.Fatalf("VerifySystems = %v, want *SourceContractError", err)
			}
			if ce.Source != "" {
				t.Errorf("Source = %q, want empty: verification does not know the source", ce.Source)
			}
			if !strings.Contains(ce.Detail, tc.detail) {
				t.Errorf("Detail = %q, want it to contain %q", ce.Detail, tc.detail)
			}
		})
	}
}

func TestServiceSystemsSteps(t *testing.T) {
	t.Run("in order, with the canonical name and the source's spellings", func(t *testing.T) {
		src := systemSource(strictSystemPage())
		src.systems = []search.System{solati, sol}
		q := strictSystemRaw()
		q.Page = 2
		p, err := search.NewService(src, fixedNow).Systems(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(src.calls, []string{"FindSystems", "Names", "Names", "Systems"}) {
			t.Errorf("calls = %q, want the system, the two lists, then the search", src.calls)
		}
		if !slices.Equal(src.lookups, []string{"SOL"}) {
			t.Errorf("lookups = %q, want the normalised name", src.lookups)
		}
		want := search.SystemQuery{
			ReferenceSystem:   "Sol",
			MaxDistanceLY:     50,
			Allegiances:       []search.Allegiance{search.AllegianceEmpire, search.AllegianceFederation},
			Securities:        []search.Security{search.SecurityHigh, search.SecurityMedium},
			Governments:       []search.Government{search.GovernmentPatronage, search.GovernmentCriminal},
			PrimaryEconomies:  []search.Economy{search.EconomyIndustrial, search.EconomyHighTech},
			FactionStates:     []string{"Boom", "Civil War"},
			ControllingPowers: []string{"Jerome Archer", "Li Yong-Rui"},
			PowerStates:       []search.PowerState{search.PowerStateFortified, search.PowerStateStronghold},
			MinPopulation:     1000,
			Limit:             3,
			Page:              2,
			Sort:              nearestSystems,
		}
		if len(src.systemQueries) != 1 || !reflect.DeepEqual(src.systemQueries[0], want) {
			t.Errorf("source query =\n%+v\nwant\n%+v", src.systemQueries, want)
		}
		if p.Reference != sol || p.Page != 2 || p.Limit != 3 || p.Total != 42 || p.TotalIsCapped || len(p.Systems) != 3 {
			t.Errorf("page = %+v, want Sol, page 2, limit 3, the source's total and its three rows", p)
		}
		// Each row keeps only its factions in an asked state.
		wantRow := strictSystem(1, 4.5)
		wantRow.Factions = wantRow.Factions[:2]
		if !reflect.DeepEqual(p.Systems[0], wantRow) {
			t.Errorf("row 0 =\n%+v\nwant\n%+v", p.Systems[0], wantRow)
		}
		if !reflect.DeepEqual(src.systemPage, strictSystemPage()) {
			t.Error("trimming changed the source's rows")
		}
	})
	t.Run("invalid query stops before the source", func(t *testing.T) {
		src := systemSource(strictSystemPage())
		_, err := search.NewService(src, fixedNow).Systems(context.Background(), search.SystemQuery{ReferenceSystem: "Sol", Limit: -1})
		var iq *search.InvalidQueryError
		if !errors.As(err, &iq) {
			t.Fatalf("error = %v, want *InvalidQueryError", err)
		}
		if len(src.calls) != 0 {
			t.Errorf("calls = %q, want none", src.calls)
		}
	})
	t.Run("an unknown system stops before the search", func(t *testing.T) {
		src := systemSource(strictSystemPage())
		src.systems = []search.System{solati}
		p, err := search.NewService(src, fixedNow).Systems(context.Background(), strictSystemRaw())
		var us *search.UnknownSystemError
		if !errors.As(err, &us) {
			t.Fatalf("error = %v, want *UnknownSystemError", err)
		}
		if !slices.Equal(src.calls, []string{"FindSystems"}) {
			t.Errorf("calls = %q, want the lookup only", src.calls)
		}
		if !reflect.DeepEqual(p, search.SystemPage{}) {
			t.Errorf("page = %+v, want empty", p)
		}
	})
	t.Run("lookup error passes through", func(t *testing.T) {
		cause := &search.SourceUnavailableError{Source: "test", RetryLater: true, Err: errors.New("timeout")}
		src := systemSource(strictSystemPage())
		src.systemsErr = cause
		p, err := search.NewService(src, fixedNow).Systems(context.Background(), strictSystemRaw())
		if !errors.Is(err, cause) {
			t.Fatalf("error = %v, want the source's error", err)
		}
		if !reflect.DeepEqual(p, search.SystemPage{}) {
			t.Errorf("page = %+v, want empty", p)
		}
		if slices.Contains(src.calls, "Systems") {
			t.Error("the search ran after the lookup failed")
		}
	})
	t.Run("search error passes through with no rows", func(t *testing.T) {
		cause := &search.SourceUnavailableError{Source: "test", Err: errors.New("503")}
		src := systemSource(strictSystemPage())
		src.systemSearchErr = cause
		p, err := search.NewService(src, fixedNow).Systems(context.Background(), strictSystemRaw())
		if !errors.Is(err, cause) {
			t.Fatalf("error = %v, want the source's error", err)
		}
		if !reflect.DeepEqual(p, search.SystemPage{}) {
			t.Errorf("page = %+v, want empty", p)
		}
	})
}

func TestServiceSystemsReturnsNothingOnContractError(t *testing.T) {
	// The source ignored the allegiance filter: one row is an Alliance system.
	page := strictSystemPage()
	page.Systems[2].Allegiance = search.AllegianceAlliance
	src := systemSource(page)
	p, err := search.NewService(src, fixedNow).Systems(context.Background(), strictSystemRaw())
	var ce *search.SourceContractError
	if !errors.As(err, &ce) {
		t.Fatalf("error = %v, want *SourceContractError", err)
	}
	if !strings.Contains(ce.Detail, `allegiance "alliance" is not one of`) {
		t.Errorf("Detail = %q, want it to name the allegiance", ce.Detail)
	}
	if !reflect.DeepEqual(p, search.SystemPage{}) {
		t.Errorf("page = %+v, want empty: rows must not reach the caller", p)
	}
	if !slices.Equal(src.calls, []string{"FindSystems", "Names", "Names", "Systems"}) {
		t.Errorf("calls = %q", src.calls)
	}
}

// TestServiceTrimsSystems checks that after verification each row keeps only
// the factions in an asked state, within the bounds that keep a full page
// small. TestServiceTrimsSystemPowerplay checks the trims of its Powers and
// its conflict progress.
func TestServiceTrimsSystems(t *testing.T) {
	trimmed := func(t *testing.T, q search.SystemQuery, s search.SystemInfo) search.SystemInfo {
		t.Helper()
		q.ReferenceSystem = "Sol"
		src := systemSource(search.SystemPage{Systems: []search.SystemInfo{s}, Total: 1})
		p, err := search.NewService(src, fixedNow).Systems(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Systems) != 1 {
			t.Fatalf("got %d rows, want 1", len(p.Systems))
		}
		return p.Systems[0]
	}
	system := func(factions ...search.FactionPresence) search.SystemInfo {
		s := strictSystem(1, 4.5)
		s.Factions = factions
		return s
	}
	faction := func(name, state string, influence float64, active ...string) search.FactionPresence {
		return search.FactionPresence{Name: name, State: state, ActiveStates: active, Influence: influence}
	}

	t.Run("no faction state asked for, no factions kept", func(t *testing.T) {
		got := trimmed(t, search.SystemQuery{}, strictSystem(1, 4.5))
		if got.Factions != nil || got.FactionsOmitted != 0 {
			t.Errorf("Factions, FactionsOmitted = %+v, %d, want nil, 0", got.Factions, got.FactionsOmitted)
		}
	})
	t.Run("only factions in an asked state, matched by main or active state", func(t *testing.T) {
		got := trimmed(t, search.SystemQuery{FactionStates: []string{"civil war", "BOOM"}}, system(
			faction("A", "None", 0.1),
			faction("B", "Expansion", 0.2, "Expansion", "Civil War"),
			faction("C", "Boom", 0.3),
		))
		want := []search.FactionPresence{
			faction("B", "Expansion", 0.2, "Expansion", "Civil War"),
			faction("C", "Boom", 0.3),
		}
		if !reflect.DeepEqual(got.Factions, want) || got.FactionsOmitted != 0 {
			t.Errorf("Factions, FactionsOmitted = %+v, %d, want %+v, 0", got.Factions, got.FactionsOmitted, want)
		}
	})
	t.Run("beyond the most, main-state matches first, then by influence, kept in the source's order", func(t *testing.T) {
		// B is kept for its main state despite the least influence, and A
		// for the most influence of the rest; A stays before B.
		got := trimmed(t, search.SystemQuery{FactionStates: []string{"Boom"}}, system(
			faction("A", "None", 0.5, "Boom"),
			faction("B", "Boom", 0.05),
			faction("C", "Election", 0.3, "Boom"),
			faction("E", "Investment", 0.1, "Boom"),
		))
		want := []search.FactionPresence{
			faction("A", "None", 0.5, "Boom"),
			faction("B", "Boom", 0.05),
		}
		if !reflect.DeepEqual(got.Factions, want) || got.FactionsOmitted != 2 {
			t.Errorf("Factions, FactionsOmitted = %+v, %d, want %+v, 2", got.Factions, got.FactionsOmitted, want)
		}
	})
	t.Run("active states beyond the most keep the asked ones first, in the source's order", func(t *testing.T) {
		got := trimmed(t, search.SystemQuery{FactionStates: []string{"Expansion"}}, system(
			faction("A", "Boom", 0.5, "Boom", "Election", "Expansion", "Investment"),
			faction("B", "Expansion", 0.3, "Expansion", "Boom", "Election"),
		))
		want := []search.FactionPresence{
			faction("A", "Boom", 0.5, "Boom", "Expansion"),
			faction("B", "Expansion", 0.3, "Expansion", "Boom"),
		}
		if !reflect.DeepEqual(got.Factions, want) {
			t.Errorf("Factions = %+v, want %+v", got.Factions, want)
		}
	})
	t.Run("a system without Powerplay keeps no Powers", func(t *testing.T) {
		s := strictSystem(1, 4.5)
		s.ControllingPower, s.Powers, s.PowerState = "", nil, ""
		got := trimmed(t, search.SystemQuery{}, s)
		if got.Powers != nil || got.PowersOmitted != 0 {
			t.Errorf("Powers, PowersOmitted = %q, %d, want nil, 0", got.Powers, got.PowersOmitted)
		}
	})
	t.Run("the source's rows are not changed", func(t *testing.T) {
		s := system(faction("A", "Boom", 0.5, "Boom", "Election", "Expansion"), faction("B", "None", 0.5))
		s.Powers = slices.Clone(powerNames)
		src := systemSource(search.SystemPage{Systems: []search.SystemInfo{s}, Total: 1})
		before := search.SystemPage{Systems: []search.SystemInfo{s}, Total: 1}
		before.Systems[0].Factions = slices.Clone(s.Factions)
		before.Systems[0].Factions[0].ActiveStates = slices.Clone(s.Factions[0].ActiveStates)
		before.Systems[0].Powers = slices.Clone(s.Powers)
		if _, err := search.NewService(src, fixedNow).Systems(context.Background(),
			search.SystemQuery{ReferenceSystem: "Sol", FactionStates: []string{"Boom"}}); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(src.systemPage, before) {
			t.Errorf("trimming changed the source's rows:\n%+v\nwas\n%+v", src.systemPage, before)
		}
	})
}

func TestFactionInAnyState(t *testing.T) {
	f := search.FactionPresence{Name: "F", State: "Boom", ActiveStates: []string{"Election", "Expansion"}}
	for _, tc := range []struct {
		states []string
		want   bool
	}{
		{[]string{"Boom"}, true},
		{[]string{"War", "Expansion"}, true},
		{[]string{"War"}, false},
		{[]string{"boom"}, false}, // the source's exact spelling, as Service resolves it
		{nil, false},
	} {
		if got := f.InAnyState(tc.states); got != tc.want {
			t.Errorf("InAnyState(%q) = %t, want %t", tc.states, got, tc.want)
		}
	}
}
