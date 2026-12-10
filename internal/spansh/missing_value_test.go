package spansh

import (
	"context"
	"errors"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// TestMissingValueIsTyped checks, through search.Service, that each of the
// four checks of a string against Spansh's list stops the search with a
// *search.SourceValueMissingError that names the list and the string, and
// the domain's value only where the caller named one that maps to it: a
// mapped value and a module's class do, the station type of a class and the
// body type Star do not. The error is still a contract error, from Spansh,
// with the detail it always had, and no search is sent.
func TestMissingValueIsTyped(t *testing.T) {
	for _, c := range []struct {
		name    string
		path    string // the value list's path
		edited  string // the recorded list, minus the string
		run     func(replay) error
		search  string // the search path no request may reach
		list    string
		missing string
		value   string
	}{
		{"mapped_value", fieldMaterialTrader.path(), "field_values/material_trader_without_raw", func(r replay) error {
			_, err := r.svc.Stations(context.Background(), rawTraderQuery(0))
			return err
		}, stationSearchPath, "material_trader", "Raw", string(search.TraderRaw)},
		{"station_type", fieldType.path(), "field_values/type_without_carrier", func(r replay) error {
			_, err := r.svc.Stations(context.Background(), repairQuery())
			return err
		}, stationSearchPath, "type", "Drake-Class Carrier", ""},
		{"star_type", fieldBodyType.path(), "body_field_values/type_without_star", func(r replay) error {
			_, err := r.svc.Stars(context.Background(), anyStarQuery())
			return err
		}, bodySearchPath, "type", starType, ""},
		{"module_class", fieldModuleClass.path(), "field_values/modules_without_class_5", func(r replay) error {
			_, err := r.svc.Stations(context.Background(), shipModuleCases[2].query)
			return err
		}, stationSearchPath, "modules class", "5", "5"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newReplay(t)
			r.answerGet(t, c.path, "", file(200, c.edited+".json"))

			err := c.run(r)
			var vm *search.SourceValueMissingError
			if !errors.As(err, &vm) {
				t.Fatalf("error = %v (%T), want a *search.SourceValueMissingError", err, err)
			}
			if vm.List != c.list || vm.Missing != c.missing || vm.Value != c.value {
				t.Errorf("list, missing, value = %q, %q, %q; want %q, %q, %q",
					vm.List, vm.Missing, vm.Value, c.list, c.missing, c.value)
			}
			ce := asContract(t, err)
			if ce.Source != sourceName || vm.Source != sourceName {
				t.Errorf("source = %q and %q, want %q", ce.Source, vm.Source, sourceName)
			}
			wantDetail(t, ce, `"`+c.missing+`" is not in Spansh's `+c.list+` list`)
			if n := r.srv.RequestsTo(c.search); n != 0 {
				t.Errorf("%d searches sent, want none", n)
			}
		})
	}
}
