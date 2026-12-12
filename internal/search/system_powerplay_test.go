package search_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// unoccupiedSystem is a system no Power controls: its Powers are listed, and
// each has an entry of conflict progress.
func unoccupiedSystem(id uint64, distance float64, powers ...string) search.SystemInfo {
	s := strictSystem(id, distance)
	s.ControllingPower, s.PowerState = "", search.PowerStateUnoccupied
	s.PowerControlProgress, s.PowerReinforcement, s.PowerUndermining = 0, 0, 0
	s.Powers = slices.Clone(powers)
	for i, p := range powers {
		s.ConflictProgress = append(s.ConflictProgress, search.PowerProgress{Power: p, Progress: float64(i) / 100})
	}
	return s
}

// madeUpPowers returns n names in the shape of a Power's, none of the game's,
// each of at most MaxPowerNameChars characters.
func madeUpPowers(n int) []string {
	var out []string
	for i := range n {
		out = append(out, "Made Up Power "+string(rune('A'+i)))
	}
	return out
}

// TestNormalizeSystemPowerplay checks how Normalize reads the Powerplay
// fields of a system query.
func TestNormalizeSystemPowerplay(t *testing.T) {
	t.Run("powers_trimmed_once_each", func(t *testing.T) {
		given := []string{" Jerome Archer ", "Jerome Archer", "li yong-rui"}
		before := slices.Clone(given)
		n, err := search.SystemQuery{ReferenceSystem: "Sol", Powers: given}.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"Jerome Archer", "li yong-rui"}; !slices.Equal(n.Powers, want) {
			t.Errorf("Powers = %q, want %q", n.Powers, want)
		}
		n.Powers[0] = "changed"
		if !slices.Equal(given, before) {
			t.Errorf("the caller's Powers changed to %q", given)
		}
	})
	t.Run("blank_power_refused", func(t *testing.T) {
		_, err := search.SystemQuery{ReferenceSystem: "Sol", Powers: []string{"Jerome Archer", "  "}}.Normalize()
		var iq *search.InvalidQueryError
		if !errors.As(err, &iq) || iq.Field != "Powers" || iq.Problem != search.ProblemMissing || iq.Value != "  " {
			t.Errorf("error = %v, want ProblemMissing for Powers with the value as given", err)
		}
	})
	t.Run("no_powers_is_none", func(t *testing.T) {
		n, err := search.SystemQuery{ReferenceSystem: "Sol"}.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		if n.Powers != nil {
			t.Errorf("Powers = %q, want nil", n.Powers)
		}
	})

	// refused checks that q is refused for field with problem and value.
	refused := func(t *testing.T, q search.SystemQuery, field string, problem search.Problem, value string) {
		t.Helper()
		q.ReferenceSystem = "Sol"
		_, err := q.Normalize()
		var iq *search.InvalidQueryError
		if !errors.As(err, &iq) {
			t.Fatalf("error = %v, want *InvalidQueryError", err)
		}
		if want := (search.InvalidQueryError{Field: field, Problem: problem, Value: value}); *iq != want {
			t.Errorf("error = %+v, want %+v", *iq, want)
		}
	}
	t.Run("role_needs_a_power", func(t *testing.T) {
		for _, role := range search.AllPledgeRoles() {
			refused(t, search.SystemQuery{PledgeRole: role}, "RolePower", search.ProblemMissing, "")
			// Nothing is left of a name of spaces once trimmed.
			refused(t, search.SystemQuery{PledgeRole: role, RolePower: "   "}, "RolePower", search.ProblemMissing, "")
		}
	})
	t.Run("role_outside_the_set", func(t *testing.T) {
		refused(t, search.SystemQuery{PledgeRole: "contested", RolePower: "Jerome Archer"}, "PledgeRole", search.ProblemNotInSet, "contested")
	})
	t.Run("role_with_controlling_power", func(t *testing.T) {
		for _, role := range search.AllPledgeRoles() {
			refused(t, search.SystemQuery{PledgeRole: role, RolePower: "Jerome Archer", ControllingPowers: []string{" Li Yong-Rui ", "Yuri Grom"}},
				"ControllingPowers", search.ProblemNotWithRole, "Li Yong-Rui")
		}
	})
	t.Run("acquisition_with_power_state", func(t *testing.T) {
		for _, state := range search.AllPowerStates() {
			refused(t, search.SystemQuery{PledgeRole: search.RoleAcquisition, RolePower: "Jerome Archer", PowerStates: []search.PowerState{state}},
				"PowerStates", search.ProblemNotWithRole, string(state))
		}
	})
	t.Run("acquisition_with_powers", func(t *testing.T) {
		refused(t, search.SystemQuery{PledgeRole: search.RoleAcquisition, RolePower: "Jerome Archer", Powers: []string{" Yuri Grom", "Jerome Archer"}},
			"Powers", search.ProblemNotWithRole, "Yuri Grom")
	})
	t.Run("controlled_role_with_unoccupied", func(t *testing.T) {
		for _, role := range []search.PledgeRole{search.RoleReinforcement, search.RoleUndermining} {
			refused(t, search.SystemQuery{PledgeRole: role, RolePower: "Jerome Archer",
				PowerStates: []search.PowerState{search.PowerStateFortified, search.PowerStateUnoccupied}},
				"PowerStates", search.ProblemNotWithRole, string(search.PowerStateUnoccupied))
		}
	})
	t.Run("controlled_role_narrowed", func(t *testing.T) {
		// The states a Power holds a system in, and a system's list of
		// Powers, narrow a search for reinforcement or undermining.
		for _, role := range []search.PledgeRole{search.RoleReinforcement, search.RoleUndermining} {
			q := search.SystemQuery{ReferenceSystem: "Sol", PledgeRole: role, RolePower: " Jerome Archer ",
				PowerStates: []search.PowerState{search.PowerStateFortified, search.PowerStateStronghold}, Powers: []string{"Yuri Grom"}}
			n, err := q.Normalize()
			if err != nil {
				t.Fatalf("%s: %v", role, err)
			}
			if n.PledgeRole != role || n.RolePower != "Jerome Archer" {
				t.Errorf("%s: role, Power = %q, %q", role, n.PledgeRole, n.RolePower)
			}
		}
	})
	t.Run("role_power_alone", func(t *testing.T) {
		// A Power with no role is trimmed and kept, with anything else.
		q := search.SystemQuery{ReferenceSystem: "Sol", RolePower: "  jerome archer ", ControllingPowers: []string{"Yuri Grom"},
			PowerStates: []search.PowerState{search.PowerStateUnoccupied}, Powers: []string{"Li Yong-Rui"}}
		n, err := q.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		if n.RolePower != "jerome archer" || n.PledgeRole != "" {
			t.Errorf("role, Power = %q, %q, want none, %q", n.PledgeRole, n.RolePower, "jerome archer")
		}
		// A blank one is none.
		if n, err = (search.SystemQuery{ReferenceSystem: "Sol", RolePower: "   "}).Normalize(); err != nil || n.RolePower != "" {
			t.Errorf("a blank Power: %q, %v; want none and no error", n.RolePower, err)
		}
	})
	t.Run("station_service_outside_the_set", func(t *testing.T) {
		refused(t, search.SystemQuery{StationService: "interstellar_factors"}, "StationService", search.ProblemNotInSet, "interstellar_factors")
		// Every service of the closed set is kept, with any role; none is
		// none.
		for _, svc := range search.AllStationServices() {
			n, err := search.SystemQuery{ReferenceSystem: "Sol", StationService: svc,
				PledgeRole: search.RoleAcquisition, RolePower: "Jerome Archer"}.Normalize()
			if err != nil || n.StationService != svc {
				t.Errorf("%s: %q, %v; want it kept", svc, n.StationService, err)
			}
		}
		if n, err := (search.SystemQuery{ReferenceSystem: "Sol"}).Normalize(); err != nil || n.StationService != "" {
			t.Errorf("no service: %q, %v; want none", n.StationService, err)
		}
	})
}

// marketStation is a station a system row embeds, of a type that makes an
// ordinary station, offering a market and repair.
func marketStation(name string, arrivalLS float64) search.SystemStation {
	return search.SystemStation{
		MarketID: 1, Name: name, Type: "Coriolis Starport", Class: search.ClassStation, ArrivalLS: arrivalLS,
		LargestPad: search.PadLarge, Services: []search.StationService{search.ServiceMarket, search.ServiceRepair},
	}
}

// TestResolveSystemPowerplayNames checks that every Power a system query
// names is resolved to Spansh's spelling through the one Power list, fetched
// once, and that every unknown name of the call is in one refusal.
func TestResolveSystemPowerplayNames(t *testing.T) {
	t.Run("powers_and_role_power", func(t *testing.T) {
		got, src := resolvedSystemQuery(t, search.SystemQuery{
			ControllingPowers: []string{"jerome archer"},
			Powers:            []string{"li yong rui", "A Lavigny Duval", "LI YONG-RUI"},
			RolePower:         "zemina  torval",
		})
		if got.RolePower != "Zemina Torval" {
			t.Errorf("RolePower = %q, want Zemina Torval", got.RolePower)
		}
		if want := []string{"Li Yong-Rui", "A. Lavigny-Duval"}; !slices.Equal(got.Powers, want) {
			t.Errorf("Powers = %q, want %q", got.Powers, want)
		}
		if want := []string{"Jerome Archer"}; !slices.Equal(got.ControllingPowers, want) {
			t.Errorf("ControllingPowers = %q, want %q", got.ControllingPowers, want)
		}
		// One list for all three: each list of a call is fetched once.
		if !slices.Equal(src.vocabs, []search.OpenVocabulary{search.VocabPower}) {
			t.Errorf("vocabularies fetched = %q, want the Power list once", src.vocabs)
		}

		// The role's Power alone, with its role: the same list, once.
		got, src = resolvedSystemQuery(t, search.SystemQuery{PledgeRole: search.RoleUndermining, RolePower: "jerome archer"})
		if got.RolePower != "Jerome Archer" || got.PledgeRole != search.RoleUndermining {
			t.Errorf("role, Power = %q, %q, want undermining, Jerome Archer", got.PledgeRole, got.RolePower)
		}
		if !slices.Equal(src.vocabs, []search.OpenVocabulary{search.VocabPower}) {
			t.Errorf("vocabularies fetched = %q, want the Power list once", src.vocabs)
		}
	})
	t.Run("every_unknown_name_in_one_refusal", func(t *testing.T) {
		src := systemSource(strictSystemPage())
		_, err := search.NewService(src, fixedNow).Systems(context.Background(), search.SystemQuery{
			ReferenceSystem:   "Sol",
			FactionStates:     []string{"Boon"},
			ControllingPowers: []string{"Archer"},
			Powers:            []string{"Jerome Archer", "Made Up Power", "Archer"},
			RolePower:         "Other Made Up Power",
		})
		var all *search.UnknownNamesError
		if !errors.As(err, &all) {
			t.Fatalf("error = %v, want *UnknownNamesError", err)
		}
		var got []string
		for _, u := range all.Names {
			got = append(got, string(u.Vocabulary)+":"+u.Name)
		}
		// Archer is typed twice and refused once; the role's Power is last.
		want := []string{string(search.VocabFactionState) + ":Boon", string(search.VocabPower) + ":Archer",
			string(search.VocabPower) + ":Made Up Power", string(search.VocabPower) + ":Other Made Up Power"}
		if !slices.Equal(got, want) {
			t.Errorf("refused names = %q, want %q", got, want)
		}
		if slices.Contains(src.calls, "Systems") {
			t.Errorf("calls = %q, want no search", src.calls)
		}

		// The Power list cannot be fetched: the source's error, and no
		// search, whichever field first needs the list.
		for name, q := range map[string]search.SystemQuery{
			"powers":     {ReferenceSystem: "Sol", Powers: []string{"Jerome Archer"}},
			"role_power": {ReferenceSystem: "Sol", PledgeRole: search.RoleReinforcement, RolePower: "Jerome Archer"},
		} {
			cause := &search.SourceUnavailableError{Source: "test", RetryLater: true, Err: errors.New("503")}
			src := systemSource(strictSystemPage())
			src.namesErr = cause
			if _, err := search.NewService(src, fixedNow).Systems(context.Background(), q); !errors.Is(err, cause) {
				t.Errorf("%s: error = %v, want the source's error", name, err)
			}
			if slices.Contains(src.calls, "Systems") {
				t.Errorf("%s: the search ran after the names could not be fetched", name)
			}
		}

		// The role's Power alone unknown, beside a known Power: one refusal,
		// and no search.
		src = systemSource(strictSystemPage())
		_, err = search.NewService(src, fixedNow).Systems(context.Background(), search.SystemQuery{
			ReferenceSystem: "Sol", Powers: []string{"Jerome Archer"}, RolePower: "Made Up Power",
		})
		if !errors.As(err, &all) || len(all.Names) != 1 || all.Names[0].Name != "Made Up Power" || all.Names[0].Vocabulary != search.VocabPower {
			t.Errorf("error = %v, want one refusal of Made Up Power", err)
		}
		if slices.Contains(src.calls, "Systems") {
			t.Errorf("calls = %q, want no search", src.calls)
		}
	})
}

// TestVerifySystemsPowerplay checks that verification accepts a row that
// answers the Powerplay filters and rejects one that does not.
func TestVerifySystemsPowerplay(t *testing.T) {
	q := systemServiced(t, search.SystemQuery{ReferenceSystem: "Sol", Powers: []string{"jerome archer", "Yuri Grom"}})
	t.Run("powers_accepts", func(t *testing.T) {
		p := search.SystemPage{Systems: []search.SystemInfo{
			unoccupiedSystem(1, 1, "Aisling Duval", "Jerome Archer"),
			unoccupiedSystem(2, 2, "Yuri Grom"),
			// Controlled by another Power, and listing one asked for.
			strictSystem(3, 3),
		}}
		p.Systems[2].Powers = []string{"Li Yong-Rui", "Yuri Grom"}
		if err := search.VerifySystems(q, p); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("powers_rejects", func(t *testing.T) {
		for _, c := range []struct {
			name   string
			powers []string
			detail string
		}{
			{"another_power", []string{"Aisling Duval"}, `lists the Powers ["Aisling Duval"], none of ["Jerome Archer" "Yuri Grom"]`},
			{"no_powers", nil, `lists the Powers [], none of ["Jerome Archer" "Yuri Grom"]`},
			// Spansh's spelling, exactly.
			{"another_spelling", []string{"jerome archer"}, `none of ["Jerome Archer" "Yuri Grom"]`},
		} {
			t.Run(c.name, func(t *testing.T) {
				row := unoccupiedSystem(1, 1, c.powers...)
				err := search.VerifySystems(q, search.SystemPage{Systems: []search.SystemInfo{row}})
				var ce *search.SourceContractError
				if !errors.As(err, &ce) {
					t.Fatalf("error = %v, want a contract error", err)
				}
				if !strings.Contains(ce.Detail, c.detail) {
					t.Errorf("detail = %q, want it to hold %q", ce.Detail, c.detail)
				}
			})
		}
	})
	t.Run("role_accepts", func(t *testing.T) {
		for _, c := range roleRows() {
			if c.role == "" {
				continue
			}
			q := systemServiced(t, search.SystemQuery{ReferenceSystem: "Sol", PledgeRole: c.role, RolePower: "jerome archer"})
			if err := search.VerifySystems(q, search.SystemPage{Systems: []search.SystemInfo{c.row}}); err != nil {
				t.Errorf("%s, asked for %s: %v", c.name, c.role, err)
			}
		}
	})
	t.Run("role_rejects", func(t *testing.T) {
		// Every row whose role by the rule is not the one asked for.
		for _, role := range search.AllPledgeRoles() {
			q := systemServiced(t, search.SystemQuery{ReferenceSystem: "Sol", PledgeRole: role, RolePower: "jerome archer"})
			for _, c := range roleRows() {
				if c.role == role {
					continue
				}
				err := search.VerifySystems(q, search.SystemPage{Systems: []search.SystemInfo{c.row}})
				var ce *search.SourceContractError
				if !errors.As(err, &ce) {
					t.Errorf("%s, asked for %s: error = %v, want a contract error", c.name, role, err)
					continue
				}
				has := "has no role"
				if c.role != "" {
					has = "has the role " + string(c.role)
				}
				if want := has + ` for "Jerome Archer"`; !strings.Contains(ce.Detail, want) || !strings.Contains(ce.Detail, string(role)+" was asked for") {
					t.Errorf("%s, asked for %s: detail = %q, want it to hold %q and the role asked for", c.name, role, ce.Detail, want)
				}
			}
		}
	})
	market := systemServiced(t, search.SystemQuery{ReferenceSystem: "Sol", StationService: search.ServiceMarket})
	// rejected checks that a row whose stations are stations fails a search
	// for a market, naming the service.
	rejected := func(t *testing.T, stations ...search.SystemStation) {
		t.Helper()
		row := strictSystem(1, 1)
		row.Stations = stations
		err := search.VerifySystems(market, search.SystemPage{Systems: []search.SystemInfo{row}})
		var ce *search.SourceContractError
		if !errors.As(err, &ce) {
			t.Fatalf("error = %v, want a contract error", err)
		}
		if want := "offers the service market"; !strings.Contains(ce.Detail, want) {
			t.Errorf("detail = %q, want it to hold %q", ce.Detail, want)
		}
	}
	t.Run("station_service_accepts", func(t *testing.T) {
		// One station of the row answers: an ordinary station, a planetary
		// port and an outpost alike, among stations that do not.
		var rows []search.SystemInfo
		for i, typ := range []string{"Coriolis Starport", "Planetary Port", "Outpost"} {
			row := strictSystem(uint64(i+1), float64(i+1))
			st := marketStation("Example Station", 100)
			st.Type = typ
			row.Stations = []search.SystemStation{{Name: "Example Carrier", Type: "Drake-Class Carrier", Class: search.ClassFleetCarrier,
				Services: []search.StationService{search.ServiceMarket}}, st}
			rows = append(rows, row)
		}
		if err := search.VerifySystems(market, search.SystemPage{Systems: rows}); err != nil {
			t.Fatal(err)
		}
		// A query with no service reads no station: a row with none passes.
		q := systemServiced(t, search.SystemQuery{ReferenceSystem: "Sol"})
		if err := search.VerifySystems(q, search.SystemPage{Systems: []search.SystemInfo{strictSystem(1, 1)}}); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("station_service_rejects_carriers_and_settlements", func(t *testing.T) {
		carrier := marketStation("Example Carrier", 10)
		carrier.Type, carrier.Class = "Drake-Class Carrier", search.ClassFleetCarrier
		settlement := marketStation("Example Settlement", 20)
		settlement.Type, settlement.Class = "Settlement", search.ClassSettlement
		rejected(t, carrier)
		rejected(t, settlement)
		rejected(t, carrier, settlement)
	})
	t.Run("station_service_rejects_a_station_without_it", func(t *testing.T) {
		repairOnly := marketStation("Example Station", 10)
		repairOnly.Services = []search.StationService{search.ServiceRepair}
		rejected(t, repairOnly)
		// A station with no type never answers: Spansh's filter on a type
		// cannot match it.
		untyped := marketStation("Example Station", 10)
		untyped.Type = ""
		rejected(t, untyped)
		// No station at all.
		rejected(t)
	})
	t.Run("role_power_alone_rejects_nothing", func(t *testing.T) {
		// A Power with no role filters nothing: every row passes.
		q := systemServiced(t, search.SystemQuery{ReferenceSystem: "Sol", RolePower: "jerome archer"})
		var rows []search.SystemInfo
		for _, c := range roleRows() {
			rows = append(rows, c.row)
		}
		if err := search.VerifySystems(q, search.SystemPage{Systems: rows}); err != nil {
			t.Fatal(err)
		}
	})
}

// roleRow is a system row and its role for a pilot pledged to Jerome Archer,
// by the rule of SystemInfo.RoleFor.
type roleRow struct {
	name string
	row  search.SystemInfo
	role search.PledgeRole
}

// roleRows returns one row of each case of the rule, nearest first, each
// with its role for Jerome Archer.
func roleRows() []roleRow {
	controlledBy := func(id uint64, power string, state search.PowerState, powers ...string) search.SystemInfo {
		s := strictSystem(id, float64(id))
		s.ControllingPower, s.PowerState, s.Powers = power, state, powers
		return s
	}
	noPowerplay := strictSystem(4, 4)
	noPowerplay.ControllingPower, noPowerplay.PowerState, noPowerplay.Powers = "", "", nil
	noPowerplay.PowerControlProgress, noPowerplay.PowerReinforcement, noPowerplay.PowerUndermining = 0, 0, 0
	// Spansh has been seen to name a controlling Power on a row of a system
	// in the unoccupied state: the state decides.
	namingAController := unoccupiedSystem(7, 7, "Yuri Grom", "Jerome Archer")
	namingAController.ControllingPower = "Yuri Grom"
	namingItself := unoccupiedSystem(8, 8, "Yuri Grom", "Jerome Archer")
	namingItself.ControllingPower = "Jerome Archer"
	return []roleRow{
		{"reinforcement", controlledBy(1, "Jerome Archer", search.PowerStateFortified, "Jerome Archer", "Yuri Grom"), search.RoleReinforcement},
		{"undermining", controlledBy(2, "Yuri Grom", search.PowerStateStronghold, "Yuri Grom", "Jerome Archer"), search.RoleUndermining},
		{"acquisition", unoccupiedSystem(3, 3, "Yuri Grom", "Jerome Archer"), search.RoleAcquisition},
		{"no_powerplay", noPowerplay, ""},
		{"unoccupied_and_not_listed", unoccupiedSystem(5, 5, "Yuri Grom", "Li Yong-Rui"), ""},
		// Spansh's list has been seen to leave out the controlling Power.
		{"controlled_and_not_on_its_own_list", controlledBy(6, "Jerome Archer", search.PowerStateExploited, "Yuri Grom"), search.RoleReinforcement},
		{"unoccupied_naming_another_controller", namingAController, search.RoleAcquisition},
		{"unoccupied_naming_the_power_as_controller", namingItself, search.RoleAcquisition},
	}
}

// TestPledgeRoleOfARow checks the rule of a row's role for a pledge, one
// subtest for each of its cases.
func TestPledgeRoleOfARow(t *testing.T) {
	for _, c := range roleRows() {
		t.Run(c.name, func(t *testing.T) {
			if got := c.row.RoleFor("Jerome Archer"); got != c.role {
				t.Errorf("RoleFor(Jerome Archer) = %q, want %q", got, c.role)
			}
			if got := c.row.RoleFor(""); got != "" {
				t.Errorf("RoleFor of no Power = %q, want none", got)
			}
		})
	}
	// Powers are compared exactly, as Spansh spells them.
	t.Run("another_spelling_is_another_power", func(t *testing.T) {
		row := roleRows()[0].row
		if got := row.RoleFor("jerome archer"); got != search.RoleUndermining {
			t.Errorf("RoleFor(jerome archer) = %q, want undermining: the row's controlling Power is spelt otherwise", got)
		}
		if got := roleRows()[2].row.RoleFor("jerome archer"); got != "" {
			t.Errorf("RoleFor(jerome archer) of an unoccupied row = %q, want none", got)
		}
	})
}

// TestSearchedPowerplayFilters checks the filters a source writes for a role
// search, which follow the rule of SystemInfo.RoleFor, and for a search with
// no role.
func TestSearchedPowerplayFilters(t *testing.T) {
	controlled := []search.PowerState{search.PowerStateExploited, search.PowerStateFortified, search.PowerStateStronghold}
	for _, c := range []struct {
		name        string
		q           search.SystemQuery
		controlling []string
		powers      []string
		states      []search.PowerState
		roleStates  bool
	}{
		{"reinforcement", search.SystemQuery{PledgeRole: search.RoleReinforcement, RolePower: "Jerome Archer"},
			[]string{"Jerome Archer"}, nil, controlled, true},
		{"undermining", search.SystemQuery{PledgeRole: search.RoleUndermining, RolePower: "Jerome Archer"},
			[]string{"A. Lavigny-Duval", "Aisling Duval", "Archon Delaine", "Denton Patreus", "Edmund Mahon", "Felicia Winters",
				"Li Yong-Rui", "Nakato Kaine", "Pranav Antal", "Yuri Grom", "Zemina Torval"}, nil, controlled, true},
		{"acquisition", search.SystemQuery{PledgeRole: search.RoleAcquisition, RolePower: "Jerome Archer"},
			nil, []string{"Jerome Archer"}, []search.PowerState{search.PowerStateUnoccupied}, true},
		{"reinforcement_narrowed", search.SystemQuery{PledgeRole: search.RoleReinforcement, RolePower: "Jerome Archer",
			PowerStates: []search.PowerState{search.PowerStateStronghold}, Powers: []string{"Yuri Grom"}},
			[]string{"Jerome Archer"}, []string{"Yuri Grom"}, []search.PowerState{search.PowerStateStronghold}, false},
		{"no_role", search.SystemQuery{ControllingPowers: []string{"Yuri Grom"}, Powers: []string{"Li Yong-Rui"},
			PowerStates: []search.PowerState{search.PowerStateFortified}},
			[]string{"Yuri Grom"}, []string{"Li Yong-Rui"}, []search.PowerState{search.PowerStateFortified}, false},
		{"role_power_alone_filters_nothing", search.SystemQuery{RolePower: "Jerome Archer"}, nil, nil, nil, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := c.q.SearchedControllingPowers(powerNames); !slices.Equal(got, c.controlling) {
				t.Errorf("SearchedControllingPowers = %q, want %q", got, c.controlling)
			}
			if got := c.q.SearchedPowers(); !slices.Equal(got, c.powers) {
				t.Errorf("SearchedPowers = %q, want %q", got, c.powers)
			}
			if got := c.q.SearchedPowerStates(); !slices.Equal(got, c.states) {
				t.Errorf("SearchedPowerStates = %q, want %q", got, c.states)
			}
			if got := c.q.RolePowerStates(); got != c.roleStates {
				t.Errorf("RolePowerStates = %t, want %t", got, c.roleStates)
			}
			// Each state asked for is one a row of the role can be in.
			for _, st := range c.q.SearchedPowerStates() {
				if c.q.PledgeRole == "" {
					break
				}
				row := unoccupiedSystem(1, 1, "Jerome Archer")
				if st != search.PowerStateUnoccupied {
					row.ControllingPower = "Yuri Grom"
					if c.q.PledgeRole == search.RoleReinforcement {
						row.ControllingPower = "Jerome Archer"
					}
				}
				row.PowerState = st
				if got := row.RoleFor(c.q.RolePower); got != c.q.PledgeRole {
					t.Errorf("a row in the state %s has the role %q, want %q", st, got, c.q.PledgeRole)
				}
			}
		})
	}
	t.Run("undermining_with_no_other_power", func(t *testing.T) {
		q := search.SystemQuery{PledgeRole: search.RoleUndermining, RolePower: "Jerome Archer"}
		if got := q.SearchedControllingPowers([]string{"Jerome Archer"}); len(got) != 0 {
			t.Errorf("SearchedControllingPowers = %q, want none", got)
		}
		if got := q.SearchedControllingPowers(nil); len(got) != 0 {
			t.Errorf("SearchedControllingPowers of no list = %q, want none", got)
		}
	})
	t.Run("the_query_is_not_changed", func(t *testing.T) {
		q := search.SystemQuery{Powers: []string{"Li Yong-Rui"}, PowerStates: []search.PowerState{search.PowerStateFortified}, ControllingPowers: []string{"Yuri Grom"}}
		q.SearchedPowers()[0] = "changed"
		q.SearchedPowerStates()[0] = "changed"
		q.SearchedControllingPowers(nil)[0] = "changed"
		if q.Powers[0] != "Li Yong-Rui" || q.PowerStates[0] != search.PowerStateFortified || q.ControllingPowers[0] != "Yuri Grom" {
			t.Errorf("the query changed: %+v", q)
		}
	})
}

// TestServiceTrimsSystemPowerplay checks how Service cuts a row's Powers and
// its conflict progress after verification.
func TestServiceTrimsSystemPowerplay(t *testing.T) {
	trimmed := func(t *testing.T, q search.SystemQuery, s search.SystemInfo) search.SystemInfo {
		t.Helper()
		q.ReferenceSystem = "Sol"
		src := systemSource(search.SystemPage{Systems: []search.SystemInfo{s}, Total: 1})
		src.names[search.VocabPower] = append(slices.Clone(powerNames), madeUpPowers(search.MaxPowers+3)...)
		p, err := search.NewService(src, fixedNow).Systems(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Systems) != 1 {
			t.Fatalf("got %d rows, want 1", len(p.Systems))
		}
		return p.Systems[0]
	}

	t.Run("every_power_kept", func(t *testing.T) {
		// Every Power of the game: none is left out, and the order is the
		// source's, the controlling Power where the source put it.
		s := strictSystem(1, 4.5)
		s.Powers = slices.Clone(powerNames)
		got := trimmed(t, search.SystemQuery{}, s)
		if !slices.Equal(got.Powers, powerNames) || got.PowersOmitted != 0 {
			t.Errorf("Powers, PowersOmitted = %q, %d, want every Power, 0", got.Powers, got.PowersOmitted)
		}
	})
	t.Run("beyond_the_most", func(t *testing.T) {
		// Three more than fit: the controlling Power and the one asked for
		// are kept although they come last, then the first of the rest; the
		// kept ones stay in the source's order.
		extra := madeUpPowers(search.MaxPowers + 3)
		s := strictSystem(1, 4.5)
		s.ControllingPower = extra[len(extra)-1]
		s.Powers = slices.Clone(extra)
		got := trimmed(t, search.SystemQuery{Powers: []string{strings.ToLower(extra[len(extra)-2])}}, s)
		want := append(slices.Clone(extra[:search.MaxPowers-2]), extra[len(extra)-2], extra[len(extra)-1])
		if !slices.Equal(got.Powers, want) || got.PowersOmitted != 3 {
			t.Errorf("Powers, PowersOmitted = %q, %d, want %q, 3", got.Powers, got.PowersOmitted, want)
		}
	})
	t.Run("name_longer_than_the_bound", func(t *testing.T) {
		long := strings.Repeat("W", search.MaxPowerNameChars+1)
		atBound := strings.Repeat("é", search.MaxPowerNameChars) // characters, not bytes
		s := unoccupiedSystem(1, 4.5, "Jerome Archer", long, atBound)
		got := trimmed(t, search.SystemQuery{}, s)
		if want := []string{"Jerome Archer", atBound}; !slices.Equal(got.Powers, want) || got.PowersOmitted != 1 {
			t.Errorf("Powers, PowersOmitted = %q, %d, want %q, 1", got.Powers, got.PowersOmitted, want)
		}
		var kept []string
		for _, e := range got.ConflictProgress {
			kept = append(kept, e.Power)
		}
		if want := []string{atBound, "Jerome Archer"}; !slices.Equal(kept, want) || got.ConflictProgressOmitted != 1 {
			t.Errorf("conflict progress of %q, %d left out, want %q, 1", kept, got.ConflictProgressOmitted, want)
		}
	})
	t.Run("conflict_leaders_and_asked_powers", func(t *testing.T) {
		// Seven entries: the one asked for is kept despite the least
		// progress, then the four highest; the kept ones are ordered
		// highest first, ties in the source's order.
		s := unoccupiedSystem(1, 4.5, "Aisling Duval", "Archon Delaine", "Denton Patreus", "Edmund Mahon",
			"Felicia Winters", "Jerome Archer", "Li Yong-Rui")
		s.ConflictProgress = []search.PowerProgress{
			{Power: "Aisling Duval", Progress: 0.2},
			{Power: "Archon Delaine", Progress: 0},
			{Power: "Denton Patreus", Progress: 1.096875},
			{Power: "Edmund Mahon", Progress: 0.2},
			{Power: "Felicia Winters", Progress: 0.0056},
			{Power: "Jerome Archer", Progress: 0},
			{Power: "Li Yong-Rui", Progress: 0.3},
		}
		got := trimmed(t, search.SystemQuery{Powers: []string{"Jerome Archer"}}, s)
		want := []search.PowerProgress{
			{Power: "Denton Patreus", Progress: 1.096875},
			{Power: "Li Yong-Rui", Progress: 0.3},
			{Power: "Aisling Duval", Progress: 0.2},
			{Power: "Edmund Mahon", Progress: 0.2},
			{Power: "Jerome Archer", Progress: 0},
		}
		if !reflect.DeepEqual(got.ConflictProgress, want) || got.ConflictProgressOmitted != 2 {
			t.Errorf("ConflictProgress, omitted = %+v, %d, want %+v, 2", got.ConflictProgress, got.ConflictProgressOmitted, want)
		}
	})
	t.Run("conflict_within_the_most", func(t *testing.T) {
		s := unoccupiedSystem(1, 4.5, "Aisling Duval", "Jerome Archer", "Yuri Grom")
		s.ConflictProgress = []search.PowerProgress{
			{Power: "Aisling Duval", Progress: 0.1}, {Power: "Jerome Archer", Progress: 0.5}, {Power: "Yuri Grom", Progress: 0.1},
		}
		got := trimmed(t, search.SystemQuery{}, s)
		want := []search.PowerProgress{
			{Power: "Jerome Archer", Progress: 0.5}, {Power: "Aisling Duval", Progress: 0.1}, {Power: "Yuri Grom", Progress: 0.1},
		}
		if !reflect.DeepEqual(got.ConflictProgress, want) || got.ConflictProgressOmitted != 0 {
			t.Errorf("ConflictProgress, omitted = %+v, %d, want %+v, 0", got.ConflictProgress, got.ConflictProgressOmitted, want)
		}
	})
	t.Run("no_conflict_progress_is_none", func(t *testing.T) {
		got := trimmed(t, search.SystemQuery{}, strictSystem(1, 4.5))
		if got.ConflictProgress != nil || got.ConflictProgressOmitted != 0 {
			t.Errorf("ConflictProgress, omitted = %+v, %d, want nil, 0", got.ConflictProgress, got.ConflictProgressOmitted)
		}
	})
	t.Run("matching_station", func(t *testing.T) {
		// Of five stations, three answer: the nearest of them to the arrival
		// star is kept, the first of two at the same distance, and all three
		// are counted. A fleet carrier and a station without the service are
		// nearer, and neither kept nor counted.
		carrier := marketStation("Example Carrier", 1)
		carrier.Type, carrier.Class = "Drake-Class Carrier", search.ClassFleetCarrier
		repairOnly := marketStation("Example Repair", 2)
		repairOnly.Services = []search.StationService{search.ServiceRepair}
		s := strictSystem(1, 4.5)
		s.Stations = []search.SystemStation{marketStation("Example Far", 900), carrier, repairOnly,
			marketStation("Example Near", 50), marketStation("Example Also Near", 50)}
		got := trimmed(t, search.SystemQuery{StationService: search.ServiceMarket}, s)
		want := marketStation("Example Near", 50)
		if got.MatchingStation == nil || !reflect.DeepEqual(*got.MatchingStation, want) || got.MatchingStations != 3 {
			t.Errorf("MatchingStation, MatchingStations = %+v, %d; want %+v, 3", got.MatchingStation, got.MatchingStations, want)
		}
		// The stations themselves are dropped once the match is kept.
		if got.Stations != nil {
			t.Errorf("Stations = %+v, want them dropped", got.Stations)
		}
		// The kept station shares nothing with the source's.
		got.MatchingStation.Services[0] = search.ServiceShipyard
		if s.Stations[3].Services[0] != search.ServiceMarket {
			t.Error("the kept station shares its services with the source's row")
		}

		// With no service asked for, neither is given, whatever the source
		// returned.
		got = trimmed(t, search.SystemQuery{}, s)
		if got.MatchingStation != nil || got.MatchingStations != 0 || got.Stations != nil {
			t.Errorf("no service asked for: %+v, %d, %+v; want none", got.MatchingStation, got.MatchingStations, got.Stations)
		}
	})
	t.Run("role_on_every_row", func(t *testing.T) {
		// A Power with no role marks every row with its role, worked out
		// before the row's Powers are cut, and gives the page the Power in
		// Spansh's spelling.
		var rows []search.SystemInfo
		var want []search.PledgeRole
		for _, c := range roleRows() {
			rows = append(rows, c.row)
			want = append(want, c.role)
		}
		// The Power comes last of thirteen: it is kept, and the row is
		// marked by the list as the source returned it.
		crowded := unoccupiedSystem(9, 9, append(madeUpPowers(search.MaxPowers), "Jerome Archer")...)
		rows = append(rows, crowded)
		want = append(want, search.RoleAcquisition)
		src := systemSource(search.SystemPage{Systems: rows, Total: len(rows), RolePower: "set by the source"})
		src.names[search.VocabPower] = append(slices.Clone(powerNames), madeUpPowers(search.MaxPowers)...)
		p, err := search.NewService(src, fixedNow).Systems(context.Background(), search.SystemQuery{
			ReferenceSystem: "Sol", RolePower: "jerome archer", Limit: search.MaxLimit,
		})
		if err != nil {
			t.Fatal(err)
		}
		if p.RolePower != "Jerome Archer" {
			t.Errorf("RolePower = %q, want Jerome Archer", p.RolePower)
		}
		var got []search.PledgeRole
		for _, s := range p.Systems {
			got = append(got, s.PledgeRole)
		}
		if !slices.Equal(got, want) {
			t.Errorf("roles = %q, want %q", got, want)
		}
		last := p.Systems[len(p.Systems)-1]
		if !slices.Contains(last.Powers, "Jerome Archer") || last.PowersOmitted != 1 {
			t.Errorf("Powers, PowersOmitted = %q, %d; want the role's Power kept and one left out", last.Powers, last.PowersOmitted)
		}
		if !slices.ContainsFunc(last.ConflictProgress, func(e search.PowerProgress) bool { return e.Power == "Jerome Archer" }) {
			t.Errorf("conflict progress %+v leaves out the role's Power", last.ConflictProgress)
		}
		// The source's rows are not marked.
		for _, s := range src.systemPage.Systems {
			if s.PledgeRole != "" {
				t.Errorf("the source's row %s was marked %q", s.Name, s.PledgeRole)
			}
		}
	})
	t.Run("role_search_marks_its_rows", func(t *testing.T) {
		src := systemSource(search.SystemPage{Systems: []search.SystemInfo{roleRows()[1].row}, Total: 1})
		p, err := search.NewService(src, fixedNow).Systems(context.Background(), search.SystemQuery{
			ReferenceSystem: "Sol", PledgeRole: search.RoleUndermining, RolePower: "Jerome Archer",
		})
		if err != nil {
			t.Fatal(err)
		}
		if p.RolePower != "Jerome Archer" || len(p.Systems) != 1 || p.Systems[0].PledgeRole != search.RoleUndermining {
			t.Errorf("RolePower %q, rows %+v; want each row marked undermining", p.RolePower, p.Systems)
		}
	})
	t.Run("no_role_without_a_power", func(t *testing.T) {
		// With no Power in play no row has a role and the page no Power,
		// whatever the source set.
		marked := roleRows()[0].row
		marked.PledgeRole = search.RoleReinforcement
		src := systemSource(search.SystemPage{Systems: []search.SystemInfo{marked}, Total: 1, RolePower: "Jerome Archer"})
		p, err := search.NewService(src, fixedNow).Systems(context.Background(), search.SystemQuery{
			ReferenceSystem: "Sol", ControllingPowers: []string{"Jerome Archer"},
		})
		if err != nil {
			t.Fatal(err)
		}
		if p.RolePower != "" || len(p.Systems) != 1 || p.Systems[0].PledgeRole != "" {
			t.Errorf("RolePower %q, role %q; want neither", p.RolePower, p.Systems[0].PledgeRole)
		}
	})
	t.Run("the_source's_rows_are_not_changed", func(t *testing.T) {
		s := unoccupiedSystem(1, 4.5, madeUpPowers(search.MaxPowers+2)...)
		before := unoccupiedSystem(1, 4.5, madeUpPowers(search.MaxPowers+2)...)
		src := systemSource(search.SystemPage{Systems: []search.SystemInfo{s}, Total: 1})
		if _, err := search.NewService(src, fixedNow).Systems(context.Background(), search.SystemQuery{ReferenceSystem: "Sol"}); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(src.systemPage.Systems[0], before) {
			t.Errorf("trimming changed the source's row:\n%+v\nwas\n%+v", src.systemPage.Systems[0], before)
		}
	})
}
