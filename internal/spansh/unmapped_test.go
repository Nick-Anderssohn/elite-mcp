package spansh

import (
	"context"
	"reflect"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// TestUnmappedValuesAreNoted runs whole searches through search.Service and
// the replay server, some lists held by the client as edited in memory, and
// checks the notes of the values a covered list holds that the mapping lacks:
// one for each covered filter the search sends whose list has such values,
// in the order of the filters, under the query field the filter came from;
// none for a value any spelling of the mapping holds, for a covered list
// whose filter the search does not send, for acquisition's Powerplay state,
// or for a list that is not covered. Each also shows that no request was
// added: a list the test placed in the client's memory is never asked for,
// and a list the replay server serves is asked for once, as before the notes.
func TestUnmappedValuesAreNoted(t *testing.T) {
	type edits = map[listField]func([]string) []string
	stations := func(r replay, q search.StationQuery) ([]search.UnmappedNote, error) {
		p, err := r.svc.Stations(context.Background(), q)
		return p.Unmapped, err
	}
	systems := func(r replay, q search.SystemQuery) ([]search.UnmappedNote, error) {
		p, err := r.svc.Systems(context.Background(), q)
		return p.Unmapped, err
	}
	bodies := func(r replay, q search.BodyQuery) ([]search.UnmappedNote, error) {
		p, err := r.svc.Bodies(context.Background(), q)
		return p.Unmapped, err
	}
	madeUpSecurityNote := search.UnmappedNote{Field: "Securities", List: "security", Values: []string{madeUpSecurity}}

	cases := []struct {
		name   string
		replay func(t *testing.T) replay
		held   edits       // lists the client holds as edited, never asked for
		served []listField // lists the replay server serves, asked for once
		run    func(r replay) ([]search.UnmappedNote, error)
		want   []search.UnmappedNote
	}{
		{
			name:   "security_made_up_value",
			served: []listField{fieldSecurity},
			run:    func(r replay) ([]search.UnmappedNote, error) { return systems(r, criminalSecurityQuery()) },
			want:   []search.UnmappedNote{madeUpSecurityNote},
		},
		{
			// The list less its made-up value still holds the three raw keys
			// and the three new names, every one of them mapped.
			name: "raw_criminal_keys_never_noted",
			held: edits{fieldSecurity: func(list []string) []string {
				for _, s := range mapManyValues(securityNames) {
					if !slices.Contains(list, s) {
						t.Fatalf("the recorded security list %q lacks %q; the test proves nothing", list, s)
					}
				}
				return slices.DeleteFunc(list, func(v string) bool { return v == madeUpSecurity })
			}},
			run: func(r replay) ([]search.UnmappedNote, error) { return systems(r, criminalSecurityQuery()) },
		},
		{
			name: "allegiance_clean",
			held: edits{fieldSecurity: func(list []string) []string {
				return slices.DeleteFunc(list, func(v string) bool { return v == madeUpSecurity })
			}},
			served: []listField{fieldAllegiance},
			run:    func(r replay) ([]search.UnmappedNote, error) { return systems(r, empireHighQuery()) },
		},
		{
			// Allegiance, then security: the order of the filters.
			name:   "allegiance_edited",
			held:   edits{fieldAllegiance: adding("Made Up Allegiance")},
			served: []listField{fieldSecurity},
			run:    func(r replay) ([]search.UnmappedNote, error) { return systems(r, empireHighQuery()) },
			want: []search.UnmappedNote{
				{Field: "Allegiances", List: "allegiance", Values: []string{"Made Up Allegiance"}},
				madeUpSecurityNote,
			},
		},
		{
			name:   "power_state_edited",
			held:   edits{fieldPowerState: adding("Made Up State")},
			served: []listField{fieldControllingPower},
			run:    func(r replay) ([]search.UnmappedNote, error) { return systems(r, systemCases[3].query) },
			want:   []search.UnmappedNote{{Field: "PowerStates", List: "power_state", Values: []string{"Made Up State"}}},
		},
		{
			// The states are the role's own: the caller asked for the role.
			name:   "role_undermining_names_pledge_role",
			held:   edits{fieldPowerState: adding("Made Up State")},
			served: []listField{fieldControllingPower},
			run:    func(r replay) ([]search.UnmappedNote, error) { return systems(r, roleUnderminingQuery()) },
			want:   []search.UnmappedNote{{Field: "PledgeRole", List: "power_state", Values: []string{"Made Up State"}}},
		},
		{
			name:   "role_acquisition_notes_nothing",
			held:   edits{fieldPowerState: adding("Made Up State")},
			served: []listField{fieldControllingPower, fieldPower, fieldStationTypes},
			run:    func(r replay) ([]search.UnmappedNote, error) { return systems(r, acquisitionWithAMarketQuery()) },
		},
		{
			// Engineer is mapped for a station, and not for a system.
			name:   "system_government_edited",
			held:   edits{fieldSystemGovernment: func(list []string) []string { return append(list, "Engineer", "Made Up Government") }},
			served: []listField{fieldPrimaryEconomy},
			run: func(r replay) ([]search.UnmappedNote, error) {
				return systems(r, criminalExtractionOrRefineryQuery())
			},
			want: []search.UnmappedNote{{Field: "Governments", List: "government", Values: []string{"Engineer", "Made Up Government"}}},
		},
		{
			// The government, then the primary economy: the order of the filters.
			name: "primary_economy_edited",
			held: edits{
				fieldSystemGovernment: adding("Made Up Government"),
				fieldPrimaryEconomy:   adding("Made Up Economy"),
			},
			run: func(r replay) ([]search.UnmappedNote, error) {
				return systems(r, criminalExtractionOrRefineryQuery())
			},
			want: []search.UnmappedNote{
				{Field: "Governments", List: "government", Values: []string{"Made Up Government"}},
				{Field: "PrimaryEconomies", List: "primary_economy", Values: []string{"Made Up Economy"}},
			},
		},
		{
			name:   "body_system_power_state_edited",
			held:   edits{fieldSystemPowerState: adding("Made Up State")},
			served: []listField{fieldRings},
			run:    func(r replay) ([]search.UnmappedNote, error) { return bodies(r, icyRingsInUnoccupiedSystemsQuery()) },
			want:   []search.UnmappedNote{{Field: "SystemPowerStates", List: "system_power_state", Values: []string{"Made Up State"}}},
		},
		{
			// The one recorded station body with a government filter, on its
			// own clock.
			name:   "government_edited",
			replay: func(t *testing.T) replay { return newReplayAt(t, criminalSurfaceSinceSentAt) },
			held:   edits{fieldGovernment: adding("Made Up Government")},
			served: []listField{fieldType},
			run:    func(r replay) ([]search.UnmappedNote, error) { return stations(r, criminalSurfaceSinceQuery()) },
			want:   []search.UnmappedNote{{Field: "Governments", List: "government", Values: []string{"Made Up Government"}}},
		},
		{
			name:   "material_trader_edited",
			held:   edits{fieldMaterialTrader: adding("Made Up Trader")},
			served: []listField{fieldType},
			run:    func(r replay) ([]search.UnmappedNote, error) { return stations(r, rawTraderQuery(0)) },
			want:   []search.UnmappedNote{{Field: "MaterialTraders", List: "material_trader", Values: []string{"Made Up Trader"}}},
		},
		{
			name:   "technology_broker_edited",
			held:   edits{fieldTechnologyBroker: adding("Made Up Broker")},
			served: []listField{fieldType},
			run:    func(r replay) ([]search.UnmappedNote, error) { return stations(r, stationCases[1].query) },
			want:   []search.UnmappedNote{{Field: "TechBrokers", List: "technology_broker", Values: []string{"Made Up Broker"}}},
		},
		{
			// Every covered list of both searches holds a value the mapping
			// lacks, and neither search sends a covered filter.
			name: "unused_filter_notes_nothing",
			held: edits{
				fieldGovernment:       adding("Made Up Government"),
				fieldMaterialTrader:   adding("Made Up Trader"),
				fieldTechnologyBroker: adding("Made Up Broker"),
				fieldAllegiance:       adding("Made Up Allegiance"),
				fieldPowerState:       adding("Made Up State"),
				fieldSystemGovernment: adding("Made Up Government"),
				fieldPrimaryEconomy:   adding("Made Up Economy"),
			},
			served: []listField{fieldType, fieldServices, fieldFactionStates},
			run: func(r replay) ([]search.UnmappedNote, error) {
				notes, err := stations(r, repairQuery())
				if err != nil {
					return nil, err
				}
				more, err := systems(r, systemCases[0].query)
				return append(notes, more...), err
			},
		},
		{
			// Spansh's services list holds many values the mapping leaves out
			// on purpose, and is not covered.
			name: "services_are_not_covered",
			held: edits{fieldServices: func(list []string) []string {
				if len(unmappedBy(servicesByName)(list)) == 0 {
					t.Fatalf("the recorded services list %q holds no value the mapping lacks; the test proves nothing", list)
				}
				return list
			}},
			served: []listField{fieldType},
			run:    func(r replay) ([]search.UnmappedNote, error) { return stations(r, stationCases[3].query) },
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newReplay(t)
			if c.replay != nil {
				r = c.replay(t)
			}
			holdLists(t, r, c.held)
			got, err := c.run(r)
			if err != nil {
				t.Fatalf("search: %v", err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("notes =\n %+v\nwant\n %+v", got, c.want)
			}
			for f := range c.held {
				if n := r.srv.RequestsTo(f.path()); n != 0 {
					t.Errorf("%d requests for the %s list the client held, want none", n, f)
				}
			}
			for _, f := range c.served {
				if n := r.srv.RequestsTo(f.path()); n != 1 {
					t.Errorf("%d requests for the %s list, want 1", n, f)
				}
			}
		})
	}
}

// TestSystemNotesInTheOrderOfTheFilters builds a system search with all five
// covered filters, each list holding a value its mapping lacks, and checks the
// order of the notes: the allegiance, the security, the Powerplay state, the
// government and the primary economy.
func TestSystemNotesInTheOrderOfTheFilters(t *testing.T) {
	c := seededClientEditing(t, func(lists map[listField][]string) {
		for f, v := range map[listField]string{
			fieldAllegiance: "Made Up Allegiance", fieldPowerState: "Made Up State",
			fieldSystemGovernment: "Made Up Government", fieldPrimaryEconomy: "Made Up Economy",
		} {
			if list, ok := lists[f]; ok {
				lists[f] = append(slices.Clone(list), v)
			}
		}
	})
	_, notes, err := c.systemSearch(context.Background(), servicedSystem(t, search.SystemQuery{
		ReferenceSystem:  "Sol",
		PrimaryEconomies: []search.Economy{search.EconomyService},
		Governments:      []search.Government{search.GovernmentDemocracy},
		PowerStates:      []search.PowerState{search.PowerStateFortified},
		Securities:       []search.Security{search.SecurityHigh},
		Allegiances:      []search.Allegiance{search.AllegianceFederation},
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := []search.UnmappedNote{
		{Field: "Allegiances", List: "allegiance", Values: []string{"Made Up Allegiance"}},
		{Field: "Securities", List: "security", Values: []string{madeUpSecurity}},
		{Field: "PowerStates", List: "power_state", Values: []string{"Made Up State"}},
		{Field: "Governments", List: "government", Values: []string{"Made Up Government"}},
		{Field: "PrimaryEconomies", List: "primary_economy", Values: []string{"Made Up Economy"}},
	}
	if !reflect.DeepEqual(notes, want) {
		t.Errorf("notes =\n %+v\nwant\n %+v", notes, want)
	}
}

// TestCoveredLists checks the table of covered lists: the nine lists the
// warning covers, each by its field, and that the recorded lists hold no
// value the mappings lack but the made-up security value.
func TestCoveredLists(t *testing.T) {
	var fields []listField
	for _, l := range coveredLists {
		fields = append(fields, l.field)
	}
	want := []listField{fieldAllegiance, fieldSecurity, fieldPowerState, fieldSystemGovernment, fieldPrimaryEconomy,
		fieldSystemPowerState,
		fieldGovernment, fieldMaterialTrader, fieldTechnologyBroker}
	if !slices.Equal(fields, want) {
		t.Errorf("covered lists %v, want %v", fields, want)
	}
	for _, l := range coveredLists {
		got := l.unmapped(recordedList(t, l.field))
		var wantUnmapped []string
		if l.field == fieldSecurity {
			wantUnmapped = []string{madeUpSecurity}
		}
		if !slices.Equal(got, wantUnmapped) {
			t.Errorf("%s: unmapped %q, want %q", l.field, got, wantUnmapped)
		}
	}
}
