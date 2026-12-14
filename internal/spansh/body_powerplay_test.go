package spansh

import (
	"context"
	"errors"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// TestDecodeBodySystemPowerplay checks that a body row decodes the two keys
// of its system's Powerplay: the state as the domain's value, and the
// controlling Power as Spansh names it.
func TestDecodeBodySystemPowerplay(t *testing.T) {
	for _, c := range []struct {
		file  string
		state search.PowerState
		power string
	}{
		// Spansh names a controlling Power for some systems in the
		// unoccupied state, as it does for Lopu Maris; the row keeps it as
		// given.
		{"icy_rings_in_unoccupied_systems.json", search.PowerStateUnoccupied, "Zemina Torval"},
		{"icy_rings_in_a_powers_systems.json", search.PowerStateStronghold, "Jerome Archer"},
	} {
		page := decodeBodyFile(t, c.file)
		if len(page.Bodies) != 3 {
			t.Fatalf("%s: %d rows, want 3", c.file, len(page.Bodies))
		}
		for _, b := range page.Bodies {
			if b.SystemPowerState != c.state || b.SystemControllingPower != c.power {
				t.Errorf("%s: %s's system is %q, controlled by %q; want %q, %q",
					c.file, b.Name, b.SystemPowerState, b.SystemControllingPower, c.state, c.power)
			}
		}
	}

	// A state the domain does not know decodes as none; so do a key left out
	// and null. The Power is kept as Spansh writes it.
	page, err := decodeBodies([]byte(`{"results":[
		{"name":"A","system_power_state":"Contested","system_controlling_power":"Made Up Power"},
		{"name":"B"},
		{"name":"C","system_power_state":null,"system_controlling_power":null},
		{"name":"D","system_power_state":"Fortified"}]}`), false)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []search.Body{
		{Name: "A", SystemControllingPower: "Made Up Power"},
		{Name: "B"},
		{Name: "C"},
		{Name: "D", SystemPowerState: search.PowerStateFortified},
	} {
		if got := page.Bodies[i]; got.SystemPowerState != want.SystemPowerState || got.SystemControllingPower != want.SystemControllingPower {
			t.Errorf("row %s: %q, %q; want %q, %q", want.Name, got.SystemPowerState, got.SystemControllingPower,
				want.SystemPowerState, want.SystemControllingPower)
		}
	}

	// A value of the wrong type is not an answer.
	for _, data := range []string{
		`{"results":[{"system_power_state":1}]}`,
		`{"results":[{"system_controlling_power":["Jerome Archer"]}]}`,
	} {
		_, err := decodeBodies([]byte(data), false)
		if ce := asContract(t, err); ce.Source != sourceName {
			t.Errorf("%s: source = %q", data, ce.Source)
		}
	}
}

// TestIgnoredBodySystemPowerplayFilterIsCaught serves, for each of the two
// filters on a body's system's Powerplay, an answer made by hand from a
// recorded one, as Spansh would give it had it ignored the filter. Through
// the real decoder and search.Service each must be a contract error with no
// rows.
func TestIgnoredBodySystemPowerplayFilterIsCaught(t *testing.T) {
	for _, c := range []struct {
		name, golden, answer string
		query                search.BodyQuery
		detail               string
	}{
		{"system_power_state", "icy_rings_in_unoccupied_systems", "bodies/system_power_state_filter_ignored.json",
			icyRingsInUnoccupiedSystemsQuery(), `system Power state "exploited" is not one of [unoccupied]`},
		{"system_controlling_power", "icy_rings_in_a_powers_systems", "bodies/system_controlling_power_filter_ignored.json",
			icyRingsInAPowersSystemsQuery(), `system controlling Power "Yuri Grom" is not one of ["Jerome Archer"]`},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newReplay(t)
			r.answerBodySearch(t, c.golden, file(200, c.answer))

			page, err := r.svc.Bodies(context.Background(), c.query)
			ce := asContract(t, err)
			wantDetail(t, ce, "row 1")
			wantDetail(t, ce, c.detail)
			if len(page.Bodies) != 0 {
				t.Errorf("%d rows returned with the error", len(page.Bodies))
			}
		})
	}
}

// TestBodyPowerListsDisagree checks that a Power the Power vocabulary holds,
// Spansh's systems controlling_power list, and the bodies search's
// system_controlling_power list lacks stops the body search with a contract
// error, before any search is sent.
func TestBodyPowerListsDisagree(t *testing.T) {
	r := newReplay(t)
	r.answerGet(t, fieldSystemControllingPower.path(), "",
		file(200, "body_field_values/system_controlling_power_without_jerome_archer.json"))

	page, err := r.svc.Bodies(context.Background(), icyRingsInAPowersSystemsQuery())
	ce := asContract(t, err)
	if ce.Source != sourceName {
		t.Errorf("source = %q, want %q", ce.Source, sourceName)
	}
	wantDetail(t, ce, `"Jerome Archer" is in Spansh's controlling_power list and not in its system_controlling_power list`)
	var missing *search.SourceValueMissingError
	if errors.As(err, &missing) {
		t.Errorf("error = %v; a list that disagrees with another is not a value Spansh no longer lists", err)
	}
	if len(page.Bodies) != 0 {
		t.Errorf("%d rows returned with the error", len(page.Bodies))
	}
	if n := r.srv.RequestsTo(bodySearchPath); n != 0 {
		t.Errorf("%d searches sent, want none", n)
	}
}

// TestMissingSystemPowerStateIsTyped checks that a Powerplay state missing
// from the bodies search's system_power_state list stops the search with a
// *search.SourceValueMissingError that names the list, the string and the
// state the caller asked for, before any search is sent.
func TestMissingSystemPowerStateIsTyped(t *testing.T) {
	r := newReplay(t)
	r.answerGet(t, fieldSystemPowerState.path(), "", file(200, "body_field_values/system_power_state_without_unoccupied.json"))

	_, err := r.svc.Bodies(context.Background(), icyRingsInUnoccupiedSystemsQuery())
	var vm *search.SourceValueMissingError
	if !errors.As(err, &vm) {
		t.Fatalf("error = %v (%T), want a *search.SourceValueMissingError", err, err)
	}
	if vm.List != "system_power_state" || vm.Missing != "Unoccupied" || vm.Value != string(search.PowerStateUnoccupied) {
		t.Errorf("list, missing, value = %q, %q, %q; want system_power_state, Unoccupied, unoccupied", vm.List, vm.Missing, vm.Value)
	}
	if n := r.srv.RequestsTo(bodySearchPath); n != 0 {
		t.Errorf("%d searches sent, want none", n)
	}
}
