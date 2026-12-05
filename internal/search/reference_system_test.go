package search_test

import (
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// The tests of this file cover searches kept inside the reference system.

func TestReferenceSystemOnly(t *testing.T) {
	// verify runs the kind's verify function on a query from Sol, kept inside
	// it when only is set, against two rows: one of Sol and one of the system
	// other.
	kinds := []struct {
		name   string
		verify func(only bool, other string) error
	}{
		{"stations", func(only bool, other string) error {
			q, err := search.StationQuery{ReferenceSystem: "Sol", ReferenceSystemOnly: only}.Normalize()
			if err != nil {
				return err
			}
			row := func(id uint64, system string) search.Station {
				return search.Station{MarketID: id, Name: "Example Port", Class: search.ClassStation, SystemName: system, LargestPad: search.PadLarge}
			}
			return search.VerifyStations(q, search.StationPage{Stations: []search.Station{row(1, "Sol"), row(2, other)}})
		}},
		{"bodies", func(only bool, other string) error {
			q, err := search.BodyQuery{ReferenceSystem: "Sol", ReferenceSystemOnly: only}.Normalize()
			if err != nil {
				return err
			}
			b := volcanicBody(2, 0, "", "No atmosphere")
			b.SystemName = other
			return search.VerifyBodies(q, search.BodyPage{Bodies: []search.Body{volcanicBody(1, 0, "", "No atmosphere"), b}})
		}},
		{"systems", func(only bool, other string) error {
			q, err := search.SystemQuery{ReferenceSystem: "Sol", ReferenceSystemOnly: only}.Normalize()
			if err != nil {
				return err
			}
			return search.VerifySystems(q, search.SystemPage{Systems: []search.SystemInfo{{ID: 1, Name: "Sol"}, {ID: 2, Name: other}}})
		}},
		{"stars", func(only bool, other string) error {
			q, err := search.StarQuery{ReferenceSystem: "Sol", ReferenceSystemOnly: only}.Normalize()
			if err != nil {
				return err
			}
			return search.VerifyStars(q, search.StarPage{Stars: []search.Star{
				{ID: 1, Name: "Sol", SystemName: "Sol", Kind: search.StarG},
				{ID: 2, Name: "Example Star", SystemName: other, Kind: search.StarM},
			}})
		}},
	}
	for _, k := range kinds {
		t.Run(k.name, func(t *testing.T) {
			t.Run("accepts", func(t *testing.T) {
				if err := k.verify(true, "Sol"); err != nil {
					t.Error(err)
				}
			})
			t.Run("rejects_another_system", func(t *testing.T) {
				// The name must be the reference's exactly, capitals included.
				for _, other := range []string{"Alpha Centauri", "sol"} {
					err := k.verify(true, other)
					wantBreach(t, err, "row 1")
					wantBreach(t, err, `in the system "`+other+`"`)
				}
			})
			t.Run("unset_accepts_any", func(t *testing.T) {
				if err := k.verify(false, "Alpha Centauri"); err != nil {
					t.Error(err)
				}
			})
		})
	}
}
