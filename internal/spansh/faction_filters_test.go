package spansh

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// lookupSource is a querySource whose faction name lookup is the adapter's
// own, against the replay server, so that a query search.Service hands on
// holds the spellings the recorded lookup gives.
type lookupSource struct {
	*querySource
	client *Client
}

func (s lookupSource) FindFactionNames(ctx context.Context, name string) ([]string, error) {
	return s.client.FindFactionNames(ctx, name)
}

// TestFactionFilterBuilders checks that each faction filter is built in
// exactly the shape measured against the live service: one name entry of
// minor_faction_presences for each faction that must be present, after the
// entry of what one of them must meet, holding every spelling of its name, and a
// controlling_minor_faction filter holding every spelling of the faction in
// control; and that a query that names no faction writes none of them.
func TestFactionFilterBuilders(t *testing.T) {
	ctx := context.Background()
	t.Run("one_entry_for_each_present_faction", func(t *testing.T) {
		b := buildSystem(t, search.SystemQuery{ReferenceSystem: "Sol", FactionsPresent: []string{"Mother Gaia", "Sol Workers' Party"}})
		sameJSON(t, b.filter(t, "minor_faction_presences"),
			`[{"name":{"value":["Mother Gaia"]}},{"name":{"value":["Sol Workers' Party"]}}]`)
		b.onlyFilters(t, "minor_faction_presences")
	})
	t.Run("spellings_share_an_entry", func(t *testing.T) {
		// The recorded lookup of example union gives one name in two
		// spellings, and a third name that does not match: the entry holds
		// the two, in the lookup's order, and the filter in control holds
		// them too.
		r := newReplay(t)
		src := lookupSource{querySource: recordedSource(t), client: r.client}
		q := search.SystemQuery{ReferenceSystem: "Sol", FactionsPresent: []string{"example union"}, ControllingFaction: "example union"}
		if _, err := search.NewService(src, nil).Systems(ctx, q); err != nil {
			t.Fatal(err)
		}
		if src.gotSystem == nil {
			t.Fatal("no search reached the source")
		}
		req, _, err := seededClient(t).systemSearch(ctx, *src.gotSystem)
		if err != nil {
			t.Fatal(err)
		}
		b := marshalBuilt(t, req)
		sameJSON(t, b.filter(t, "minor_faction_presences"), `[{"name":{"value":["Example Union","EXAMPLE UNION"]}}]`)
		sameJSON(t, b.filter(t, "controlling_minor_faction"), `{"value":["Example Union","EXAMPLE UNION"]}`)
		b.onlyFilters(t, "minor_faction_presences", "controlling_minor_faction")
	})
	t.Run("state_entry_beside_name_entries", func(t *testing.T) {
		// The entry of the states comes first and holds the names too, so that
		// one of the two is in one of them; each name then has its own entry.
		b := buildSystem(t, search.SystemQuery{
			ReferenceSystem: "Sol", FactionStates: []string{"boom", "None"},
			FactionsPresent: []string{"Mother Gaia", "Sol Workers' Party"},
		})
		sameJSON(t, b.filter(t, "minor_faction_presences"),
			`[{"name":{"value":["Mother Gaia","Sol Workers' Party"]},"state":{"value":["Boom","None"]}},
				{"name":{"value":["Mother Gaia"]}},{"name":{"value":["Sol Workers' Party"]}}]`)
		b.onlyFilters(t, "minor_faction_presences")
	})
	t.Run("controlling_faction_of_a_system", func(t *testing.T) {
		b := buildSystem(t, search.SystemQuery{ReferenceSystem: "Sol", ControllingFaction: " Mother Gaia "})
		sameJSON(t, b.filter(t, "controlling_minor_faction"), `{"value":["Mother Gaia"]}`)
		b.onlyFilters(t, "controlling_minor_faction")
	})
	t.Run("controlling_faction_of_a_station", func(t *testing.T) {
		b := build(t, search.StationQuery{ReferenceSystem: "Sol", ControllingFaction: "Mother Gaia"})
		sameJSON(t, b.filter(t, "controlling_minor_faction"), `{"value":["Mother Gaia"]}`)
		b.onlyFilters(t, "controlling_minor_faction", "type")
		// Every spelling of the name, in the query's order.
		q, err := search.StationQuery{
			ReferenceSystem: "Sol", ControllingFaction: "Example Union",
			FactionSpellings: search.FactionSpellings{"Example Union": {"Example Union", "EXAMPLE UNION"}},
		}.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		req, _, err := seededClient(t).stationSearch(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		sameJSON(t, marshalBuilt(t, req).filter(t, "controlling_minor_faction"), `{"value":["Example Union","EXAMPLE UNION"]}`)
	})
	t.Run("no_faction_writes_nothing", func(t *testing.T) {
		// A query that names no faction writes no name entry and no filter
		// in control, so the body of every existing search is unchanged:
		// TestSystemRequestsMatchGolden and TestStationRequestsMatchGolden
		// hold every such body to its golden file.
		b := buildSystem(t, search.SystemQuery{ReferenceSystem: "Sol", FactionStates: []string{"Boom"}})
		sameJSON(t, b.filter(t, "minor_faction_presences"), `[{"state":{"value":["Boom"]}}]`)
		b.onlyFilters(t, "minor_faction_presences")
		buildSystem(t, search.SystemQuery{ReferenceSystem: "Sol"}).onlyFilters(t)
		build(t, search.StationQuery{ReferenceSystem: "Sol"}).onlyFilters(t, "type")
	})
}

// marshalBuilt returns a request built by the adapter as JSON.
func marshalBuilt(t *testing.T, req any) built {
	t.Helper()
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	var b built
	if err := json.Unmarshal(data, &b); err != nil {
		t.Fatal(err)
	}
	return b
}
