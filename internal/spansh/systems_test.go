package spansh

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
)

// systemCase is one system search of the golden set. The live tests run the
// same queries against the real Spansh.
type systemCase struct {
	name   string // the subtest's name
	golden string // the golden body and answer: requests/systems/<golden>.json
	query  search.SystemQuery
}

// systemCases are the searches of acceptance criterion 7, each within 50 ly
// with a page of 3: Empire and high security from Achenar, the rest from
// Sol; and, appended last because other tests take a case by its place in
// the list, the three criminal security levels within 100 ly of Sol, then
// the systems where the minor faction Mother Gaia is present, and those it
// controls, nearest Sol first with a page of 3; then the unoccupied systems
// within 50 ly of Sol that list Jerome Archer among their Powers, and the
// systems within 50 ly of Sol a pilot pledged to Jerome Archer could
// undermine, each with a page of 3; then those he could acquire that have a
// station with a market; and the systems within 60 ly of Sol with a criminal
// government and an extraction or refinery economy. Some names are written as
// a caller might, not as Spansh spells them.
var systemCases = []systemCase{
	{"FactionInBoom", "boom", search.SystemQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 50, Limit: 3,
		FactionStates: []string{"boom"},
	}},
	{"EmpireAndHighSecurity", "empire_high", empireHighQuery()},
	{"ControllingPower", "jerome_archer", search.SystemQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 50, Limit: 3,
		ControllingPowers: []string{"jerome archer"},
	}},
	{"PowerWithPowerState", "jerome_archer_stronghold", search.SystemQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 50, Limit: 3,
		ControllingPowers: []string{"Jerome Archer"},
		PowerStates:       []search.PowerState{search.PowerStateStronghold},
	}},
	{"MinimumPopulation", "population_1_billion", search.SystemQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 50, Limit: 3,
		MinPopulation: 1000000000,
	}},
	{"CriminalSecurity", "criminal_security", criminalSecurityQuery()},
	{"FactionPresent", "faction_present", factionPresentQuery()},
	{"FactionControls", "faction_controls", factionControlsQuery()},
	{"PowersOnUnoccupied", "powers_on_unoccupied", powersOnUnoccupiedQuery()},
	{"RoleUndermining", "role_undermining", roleUnderminingQuery()},
	{"AcquisitionWithAMarket", "acquisition_with_a_market", acquisitionWithAMarketQuery()},
	{"CriminalExtractionOrRefinery", "criminal_extraction_or_refinery", criminalExtractionOrRefineryQuery()},
}

// criminalExtractionOrRefineryQuery is a search for the systems within 60 ly
// of Sol with a criminal government, sent as Anarchy, and an extraction or
// refinery primary economy, with a page of 3.
func criminalExtractionOrRefineryQuery() search.SystemQuery {
	return search.SystemQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 60, Limit: 3,
		Governments:      []search.Government{search.GovernmentCriminal},
		PrimaryEconomies: []search.Economy{search.EconomyExtraction, search.EconomyRefinery},
	}
}

// acquisitionWithAMarketQuery is a search for the systems within 50 ly of
// Sol that Jerome Archer could acquire and that have a station with a
// market, the Power typed as a caller might, with a page of 3.
func acquisitionWithAMarketQuery() search.SystemQuery {
	return search.SystemQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 50, Limit: 3,
		PledgeRole: search.RoleAcquisition, RolePower: "jerome archer",
		StationService: search.ServiceMarket,
	}
}

// roleUnderminingQuery is a search for the systems within 50 ly of Sol that
// a pilot pledged to Jerome Archer could undermine, the Power typed as a
// caller might, with a page of 3.
func roleUnderminingQuery() search.SystemQuery {
	return search.SystemQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 50, Limit: 3,
		PledgeRole: search.RoleUndermining, RolePower: "jerome archer",
	}
}

// powersOnUnoccupiedQuery is a search for the unoccupied systems within 50 ly
// of Sol whose list of Powers holds Jerome Archer, typed as a caller might,
// with a page of 3.
func powersOnUnoccupiedQuery() search.SystemQuery {
	return search.SystemQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 50, Limit: 3,
		Powers:      []string{"jerome archer"},
		PowerStates: []search.PowerState{search.PowerStateUnoccupied},
	}
}

// factionPresentQuery is a search for the systems where the minor faction
// Mother Gaia is present, nearest Sol first, with a page of 3. The name is
// typed as a caller might; the recorded lookup of mother gaia gives
// Spansh's spelling.
func factionPresentQuery() search.SystemQuery {
	return search.SystemQuery{ReferenceSystem: "Sol", Limit: 3, FactionsPresent: []string{"mother gaia"}}
}

// factionControlsQuery is a search for the systems the minor faction Mother
// Gaia controls, nearest Sol first, with a page of 3.
func factionControlsQuery() search.SystemQuery {
	return search.SystemQuery{ReferenceSystem: "Sol", Limit: 3, ControllingFaction: "mother gaia"}
}

// criminalSecurityQuery is a search for systems of any of the three
// criminal security levels within 100 ly of Sol, with a page of 3.
func criminalSecurityQuery() search.SystemQuery {
	return search.SystemQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 100, Limit: 3,
		Securities: criminalLevels(),
	}
}

// criminalLevels are the three security levels the game's update 4.5.0.0
// added.
func criminalLevels() []search.Security {
	return []search.Security{search.SecurityLowCriminal, search.SecurityMediumCriminal, search.SecurityHighCriminal}
}

// madeUpSecurity is a security value in the shape of Spansh's raw game text
// keys that no list holds: the made-up unknown value of the security
// fixtures, which the adapter must neither send nor decode.
const madeUpSecurity = "$GALAXY_MAP_SECURITY_made_up;"

// empireHighQuery is a search for Empire systems with high security within
// 50 ly of Achenar, with a page of 3.
func empireHighQuery() search.SystemQuery {
	return search.SystemQuery{
		ReferenceSystem: "Achenar", MaxDistanceLY: 50, Limit: 3,
		Allegiances: []search.Allegiance{search.AllegianceEmpire},
		Securities:  []search.Security{search.SecurityHigh},
	}
}

// buildSystem passes q through search.Service, builds the request the
// service's query makes against the recorded value lists, and returns it as
// JSON.
func buildSystem(t *testing.T, q search.SystemQuery) built {
	t.Helper()
	return buildSystemWith(t, seededClient(t), q)
}

// buildSystemWith is buildSystem on the client c, whose value lists a test
// may have edited.
func buildSystemWith(t *testing.T, c *Client, q search.SystemQuery) built {
	t.Helper()
	req, _, err := c.systemSearch(context.Background(), servicedSystem(t, q))
	if err != nil {
		t.Fatal(err)
	}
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

// TestSystemFilterBuilders checks that each row of the system filter table
// is built in exactly the shape verified against the live service, one
// subtest per row. Each request is built from the query search.Service hands
// to the source, so faction states and Powers are Spansh's own spellings.
func TestSystemFilterBuilders(t *testing.T) {
	base := search.SystemQuery{ReferenceSystem: "Sol"}
	with := func(change func(*search.SystemQuery)) search.SystemQuery {
		q := base
		change(&q)
		return q
	}

	t.Run("Allegiances", func(t *testing.T) {
		// Any of them: one group, in Spansh's spelling.
		b := buildSystem(t, with(func(q *search.SystemQuery) {
			q.Allegiances = []search.Allegiance{search.AllegianceEmpire, search.AllegiancePilotsFederation}
		}))
		sameJSON(t, b.filter(t, "allegiance"), `{"value":["Empire","Pilots Federation"]}`)
		b.onlyFilters(t, "allegiance")
	})
	t.Run("Securities", func(t *testing.T) {
		b := buildSystem(t, with(func(q *search.SystemQuery) {
			q.Securities = []search.Security{search.SecurityHigh, search.SecurityAnarchy}
		}))
		sameJSON(t, b.filter(t, "security"), `{"value":["High","Anarchy"]}`)
		b.onlyFilters(t, "security")
	})
	t.Run("FactionStates", func(t *testing.T) {
		// One state: one entry.
		sameJSON(t, buildSystem(t, with(func(q *search.SystemQuery) {
			q.FactionStates = []string{"boom"}
		})).filter(t, "minor_faction_presences"), `[{"state":{"value":["Boom"]}}]`)

		// Several states are one entry holding all of them, which means any
		// of them. Two entries would ask for a faction in each.
		b := buildSystem(t, with(func(q *search.SystemQuery) {
			q.FactionStates = []string{"Boom", "civil  war", "None"}
		}))
		sameJSON(t, b.filter(t, "minor_faction_presences"), `[{"state":{"value":["Boom","Civil War","None"]}}]`)
		b.onlyFilters(t, "minor_faction_presences")
	})
	t.Run("ControllingPowers", func(t *testing.T) {
		b := buildSystem(t, with(func(q *search.SystemQuery) {
			q.ControllingPowers = []string{"li yong rui", "A Lavigny Duval", "Jerome Archer"}
		}))
		sameJSON(t, b.filter(t, "controlling_power"), `{"value":["Li Yong-Rui","A. Lavigny-Duval","Jerome Archer"]}`)
		b.onlyFilters(t, "controlling_power")
	})
	t.Run("Powers", func(t *testing.T) {
		// Any of them: one group on the system's list of Powers, in Spansh's
		// spelling, and no controlling_power filter.
		b := buildSystem(t, with(func(q *search.SystemQuery) {
			q.Powers = []string{"jerome archer", "A Lavigny Duval"}
		}))
		sameJSON(t, b.filter(t, "power"), `{"value":["Jerome Archer","A. Lavigny-Duval"]}`)
		b.onlyFilters(t, "power")

		// With controlling_power each has its own filter, and both must hold.
		b = buildSystem(t, with(func(q *search.SystemQuery) {
			q.ControllingPowers = []string{"Li Yong-Rui"}
			q.Powers = []string{"Jerome Archer"}
		}))
		sameJSON(t, b.filter(t, "controlling_power"), `{"value":["Li Yong-Rui"]}`)
		sameJSON(t, b.filter(t, "power"), `{"value":["Jerome Archer"]}`)
		b.onlyFilters(t, "controlling_power", "power")
	})
	t.Run("RoleReinforcement", func(t *testing.T) {
		// The systems the Power controls: controlling_power holds it, never
		// the system's list, and power_state every state but Unoccupied.
		b := buildSystem(t, with(func(q *search.SystemQuery) {
			q.PledgeRole, q.RolePower = search.RoleReinforcement, "jerome archer"
		}))
		sameJSON(t, b.filter(t, "controlling_power"), `{"value":["Jerome Archer"]}`)
		sameJSON(t, b.filter(t, "power_state"), `{"value":["Exploited","Fortified","Stronghold"]}`)
		b.onlyFilters(t, "controlling_power", "power_state")

		// The states and the Powers asked for narrow it.
		b = buildSystem(t, with(func(q *search.SystemQuery) {
			q.PledgeRole, q.RolePower = search.RoleReinforcement, "Jerome Archer"
			q.PowerStates = []search.PowerState{search.PowerStateStronghold}
			q.Powers = []string{"yuri grom"}
		}))
		sameJSON(t, b.filter(t, "controlling_power"), `{"value":["Jerome Archer"]}`)
		sameJSON(t, b.filter(t, "power_state"), `{"value":["Stronghold"]}`)
		sameJSON(t, b.filter(t, "power"), `{"value":["Yuri Grom"]}`)
		b.onlyFilters(t, "controlling_power", "power_state", "power")
	})
	t.Run("RoleUndermining", func(t *testing.T) {
		// Spansh has no "not": controlling_power holds every other name of
		// its own list, in the list's order.
		var others []string
		for _, p := range recordedList(t, fieldControllingPower) {
			if p != "Jerome Archer" {
				others = append(others, p)
			}
		}
		if len(others) != len(recordedList(t, fieldControllingPower))-1 {
			t.Fatalf("the recorded controlling_power list %q does not hold Jerome Archer once", recordedList(t, fieldControllingPower))
		}
		value, err := json.Marshal(others)
		if err != nil {
			t.Fatal(err)
		}
		b := buildSystem(t, with(func(q *search.SystemQuery) {
			q.PledgeRole, q.RolePower = search.RoleUndermining, "Jerome Archer"
		}))
		sameJSON(t, b.filter(t, "controlling_power"), `{"value":`+string(value)+`}`)
		sameJSON(t, b.filter(t, "power_state"), `{"value":["Exploited","Fortified","Stronghold"]}`)
		b.onlyFilters(t, "controlling_power", "power_state")
	})
	t.Run("RoleAcquisition", func(t *testing.T) {
		// The unoccupied systems whose list of Powers holds the Power: no
		// controlling_power filter.
		b := buildSystem(t, with(func(q *search.SystemQuery) {
			q.PledgeRole, q.RolePower = search.RoleAcquisition, "jerome archer"
		}))
		sameJSON(t, b.filter(t, "power_state"), `{"value":["Unoccupied"]}`)
		sameJSON(t, b.filter(t, "power"), `{"value":["Jerome Archer"]}`)
		b.onlyFilters(t, "power_state", "power")
	})
	t.Run("StationService", func(t *testing.T) {
		// One entry, met by one station: every type of the systems search's
		// own stations list but the fleet carrier's and the settlement's, in
		// the list's order, and the one service in Spansh's spelling.
		var types []string
		for _, typ := range recordedList(t, fieldStationTypes) {
			if typ != classTypes[search.ClassFleetCarrier] && typ != classTypes[search.ClassSettlement] {
				types = append(types, typ)
			}
		}
		if len(types) != len(recordedList(t, fieldStationTypes))-2 {
			t.Fatalf("the recorded stations list %q does not hold both left-out types once", recordedList(t, fieldStationTypes))
		}
		value, err := json.Marshal(types)
		if err != nil {
			t.Fatal(err)
		}
		b := buildSystem(t, with(func(q *search.SystemQuery) { q.StationService = search.ServiceMarket }))
		sameJSON(t, b.filter(t, "stations"), `[{"type":{"value":`+string(value)+`},"services":{"value":["Market"]}}]`)
		b.onlyFilters(t, "stations")

		// The Record Cleaner, by Spansh's raw value, beside a role.
		b = buildSystem(t, with(func(q *search.SystemQuery) {
			q.StationService = search.ServiceRecordCleaner
			q.PledgeRole, q.RolePower = search.RoleAcquisition, "Jerome Archer"
		}))
		sameJSON(t, b.filter(t, "stations"), `[{"type":{"value":`+string(value)+`},"services":{"value":["Record Cleaner"]}}]`)
		b.onlyFilters(t, "power_state", "power", "stations")

		// No service asked for: no filter.
		buildSystem(t, base).onlyFilters(t)
	})
	t.Run("RolePowerAlone", func(t *testing.T) {
		// A Power with no role filters nothing.
		buildSystem(t, with(func(q *search.SystemQuery) { q.RolePower = "Jerome Archer" })).onlyFilters(t)
	})
	t.Run("PowerStates", func(t *testing.T) {
		b := buildSystem(t, with(func(q *search.SystemQuery) {
			q.PowerStates = []search.PowerState{search.PowerStateStronghold, search.PowerStateUnoccupied}
		}))
		sameJSON(t, b.filter(t, "power_state"), `{"value":["Stronghold","Unoccupied"]}`)
		b.onlyFilters(t, "power_state")
	})
	t.Run("Governments", func(t *testing.T) {
		// Any of them: one group, in Spansh's spelling, criminal as Anarchy.
		b := buildSystem(t, with(func(q *search.SystemQuery) {
			q.Governments = []search.Government{search.GovernmentCriminal, search.GovernmentPrisonColony, search.GovernmentCriminal}
		}))
		sameJSON(t, b.filter(t, "government"), `{"value":["Anarchy","Prison Colony"]}`)
		b.onlyFilters(t, "government")

		// The security level anarchy is another filter, and both must hold.
		b = buildSystem(t, with(func(q *search.SystemQuery) {
			q.Governments = []search.Government{search.GovernmentNone}
			q.Securities = []search.Security{search.SecurityAnarchy}
		}))
		sameJSON(t, b.filter(t, "government"), `{"value":["None"]}`)
		sameJSON(t, b.filter(t, "security"), `{"value":["Anarchy"]}`)
		b.onlyFilters(t, "government", "security")
	})
	t.Run("PrimaryEconomies", func(t *testing.T) {
		b := buildSystem(t, with(func(q *search.SystemQuery) {
			q.PrimaryEconomies = []search.Economy{search.EconomyHighTech, search.EconomyNone}
		}))
		sameJSON(t, b.filter(t, "primary_economy"), `{"value":["High Tech","None"]}`)
		b.onlyFilters(t, "primary_economy")
	})
	t.Run("MinPopulation", func(t *testing.T) {
		b := buildSystem(t, with(func(q *search.SystemQuery) { q.MinPopulation = 1000000000 }))
		sameJSON(t, b.filter(t, "population"), `{"comparison":"<=>","value":[1000000000,1000000000000]}`)
		b.onlyFilters(t, "population")

		sameJSON(t, buildSystem(t, with(func(q *search.SystemQuery) { q.MinPopulation = 1 })).filter(t, "population"),
			`{"comparison":"<=>","value":[1,1000000000000]}`)

		// Above the ceiling, the range is never inverted: it asks for exactly
		// that many people.
		sameJSON(t, buildSystem(t, with(func(q *search.SystemQuery) { q.MinPopulation = 5000000000000 })).filter(t, "population"),
			`{"comparison":"<=>","value":[5000000000000,5000000000000]}`)

		// No minimum: no filter.
		buildSystem(t, base).onlyFilters(t)
	})
	t.Run("DistanceSortPagingAndReference", func(t *testing.T) {
		b := buildSystem(t, search.SystemQuery{ReferenceSystem: "Achenar", MaxDistanceLY: 12.5, Limit: 7, Page: 2})
		sameJSON(t, b.filter(t, "distance"), `{"min":0,"max":12.5}`)
		b.onlyFilters(t, "distance")
		sameJSON(t, b.Sort, `[{"distance":{"direction":"asc"}}]`)
		sameJSON(t, b.Size, `7`)
		sameJSON(t, b.Page, `2`)
		sameJSON(t, b.ReferenceSystem, `"Achenar"`)

		// Nearest first when no order is given; Normalize's default page
		// size is written.
		b = buildSystem(t, base)
		sameJSON(t, b.Sort, `[{"distance":{"direction":"asc"}}]`)
		sameJSON(t, b.Size, `10`)
		sameJSON(t, b.Page, `0`)
	})
	t.Run("EveryFilterTogether", func(t *testing.T) {
		buildSystem(t, search.SystemQuery{
			ReferenceSystem: "Sol", MaxDistanceLY: 50,
			Allegiances:       []search.Allegiance{search.AllegianceFederation},
			Securities:        []search.Security{search.SecurityHigh},
			FactionStates:     []string{"Boom"},
			ControllingPowers: []string{"Jerome Archer"},
			Powers:            []string{"Yuri Grom"},
			PowerStates:       []search.PowerState{search.PowerStateStronghold},
			Governments:       []search.Government{search.GovernmentCorporate},
			PrimaryEconomies:  []search.Economy{search.EconomyIndustrial},
			MinPopulation:     1,
			StationService:    search.ServiceShipyard,
		}).onlyFilters(t, "distance", "allegiance", "security", "minor_faction_presences", "controlling_power",
			"power", "power_state", "government", "primary_economy", "population", "stations")
	})
	t.Run("EntryKeepsItsOwnStates", func(t *testing.T) {
		states := []string{"Boom"}
		entries := []factionEntry{factionMeeting(factionConditions{states: states})}
		states[0] = "War"
		data, err := json.Marshal(entries)
		if err != nil {
			t.Fatal(err)
		}
		sameJSON(t, data, `[{"state":{"value":["Boom"]}}]`)
	})
}

// TestSystemRequestsMatchGolden runs each system search of the golden set
// through search.Service and the adapter. The replay server fails the test
// when a request body differs from its golden file; the recorded answer must
// then decode and pass verification.
func TestSystemRequestsMatchGolden(t *testing.T) {
	for _, c := range systemCases {
		t.Run(c.name, func(t *testing.T) {
			r := newReplay(t)
			page, err := r.svc.Systems(context.Background(), c.query)
			if err != nil {
				t.Fatalf("Systems: %v", err)
			}
			if len(page.Systems) == 0 {
				t.Error("no rows; every recorded answer of the golden set has some")
			}
			if page.Reference.Name != c.query.ReferenceSystem || page.Reference.ID == 0 {
				t.Errorf("reference = %+v, want %s", page.Reference, c.query.ReferenceSystem)
			}
			if page.Limit != 3 || page.Page != 0 {
				t.Errorf("page %d of size %d, want 0 of 3", page.Page, page.Limit)
			}
			if n := r.srv.RequestsTo(systemSearchPath); n != 1 {
				t.Errorf("%d searches sent, want 1", n)
			}
			// The service's names and the adapter's checks share one fetch of
			// each list, and a list is fetched only when the query uses it.
			q := c.query
			for _, list := range []struct {
				field listField
				used  bool
			}{
				{fieldAllegiance, len(q.Allegiances) > 0},
				{fieldSecurity, len(q.Securities) > 0},
				{fieldFactionStates, len(q.FactionStates) > 0 || len(q.FactionGovernments) > 0 || len(q.FactionAllegiances) > 0},
				{fieldControllingPower, len(q.ControllingPowers) > 0 || len(q.Powers) > 0 || q.RolePower != ""},
				{fieldPower, len(q.Powers) > 0 || q.PledgeRole == search.RoleAcquisition},
				{fieldPowerState, len(q.PowerStates) > 0 || q.PledgeRole != ""},
				// The types and the services come from one answer.
				{fieldStationTypes, q.AsksAboutStation()},
				{fieldSystemGovernment, len(q.Governments) > 0},
				{fieldPrimaryEconomy, len(q.PrimaryEconomies) > 0},
			} {
				want := 0
				if list.used {
					want = 1
				}
				if n := r.srv.RequestsTo(list.field.path()); n != want {
					t.Errorf("%d requests for the %s list, want %d", n, list.field, want)
				}
			}
		})
	}
}

// decodeSystemSearch decodes the answer of a system search that asked about
// no station, as the adapter does: the stations each record embeds are not
// read. It is the tests' shorthand for decodeSystems, the one entry point.
func decodeSystemSearch(data []byte) (search.SystemPage, error) {
	return decodeSystems(data, false)
}

// decodeSystemFile decodes a recorded system search answer.
func decodeSystemFile(t *testing.T, name string) search.SystemPage {
	t.Helper()
	page, err := decodeSystemSearch(readFile(t, "responses/system_search/"+name))
	if err != nil {
		t.Fatalf("decoding %s: %v", name, err)
	}
	return page
}

// TestDecodeSystems checks that recorded system search answers decode into
// the domain's types, one subtest per case, with allegiance, security and
// Power state as the domain's values. Every faction and every Power is kept;
// the service trims them.
func TestDecodeSystems(t *testing.T) {
	t.Run("WithPowerplay", func(t *testing.T) {
		page := decodeSystemFile(t, "boom.json")
		if page.Total != 291 || page.TotalIsCapped || len(page.Systems) != 3 {
			t.Fatalf("total %d, capped %t, %d rows; want 291, not capped, 3", page.Total, page.TotalIsCapped, len(page.Systems))
		}
		want := search.SystemInfo{
			ID:                  1178708478315,
			Name:                "Alpha Centauri",
			DistanceLY:          4.37712002205788,
			Allegiance:          search.AllegianceIndependent,
			Government:          "Cooperative",
			GovernmentValue:     search.GovernmentCooperative,
			Security:            search.SecurityMedium,
			PrimaryEconomy:      "Extraction",
			PrimaryEconomyValue: search.EconomyExtraction,
			Population:          106811,
			ControllingFaction:  "Hutton Orbital Truckers Co-Operative",
			Factions: []search.FactionPresence{
				{Name: "Alpha Centauri Advanced Corp.", State: "Infrastructure Failure", ActiveStates: []string{"Infrastructure Failure"}, Influence: 0.109109,
					Government: "Corporate", GovernmentValue: search.GovernmentCorporate, Allegiance: search.AllegianceFederation},
				{Name: "Alpha Centauri Freedom Party", State: "None", Influence: 0.064064,
					Government: "Dictatorship", GovernmentValue: search.GovernmentDictatorship, Allegiance: search.AllegianceIndependent},
				{Name: "Alpha Centauri Gold Brotherhood", State: "Bust", ActiveStates: []string{"Bust"}, RecoveringStates: []string{"Drought"}, Influence: 0.01001,
					Government: "Anarchy", GovernmentValue: search.GovernmentCriminal, Allegiance: search.AllegianceIndependent},
				{Name: "Alpha Centauri Liberals", State: "Election", ActiveStates: []string{"Election"}, Influence: 0.116116,
					Government: "Democracy", GovernmentValue: search.GovernmentDemocracy, Allegiance: search.AllegianceFederation},
				{Name: "Hutton Orbital Truckers Co-Operative", State: "Boom", ActiveStates: []string{"Boom"},
					PendingStates: []string{"Expansion"}, RecoveringStates: []string{"Public Holiday"}, Influence: 0.584585,
					Government: "Cooperative", GovernmentValue: search.GovernmentCooperative, Allegiance: search.AllegianceIndependent},
				{Name: "Partnership of Alpha Centauri", State: "Election", ActiveStates: []string{"Election"}, Influence: 0.116116,
					Government: "Confederacy", GovernmentValue: search.GovernmentConfederacy, Allegiance: search.AllegianceFederation},
			},
			ControllingPower:     "Aisling Duval",
			Powers:               []string{"Aisling Duval", "Edmund Mahon", "Li Yong-Rui", "Yuri Grom", "Zemina Torval", "Jerome Archer"},
			PowerState:           search.PowerStateStronghold,
			PowerControlProgress: 0.23665,
			PowerReinforcement:   864,
			PowerUndermining:     2814,
			UpdatedAt:            time.Date(2026, 12, 5, 3, 0, 40, 0, time.UTC),
		}
		if got := page.Systems[0]; !reflect.DeepEqual(got, want) {
			t.Errorf("row 0 =\n %+v\nwant\n %+v", got, want)
		}
	})
	t.Run("EmbeddedBodiesAndStationsAreSkipped", func(t *testing.T) {
		// The recorded row keeps a body and a station; the decoded row has
		// nowhere to put them. A row whose bodies and stations are of no
		// shape the package knows still decodes, so neither is read.
		raw := readFile(t, "responses/system_search/boom.json")
		var rows struct {
			Results []struct {
				Bodies   []json.RawMessage `json:"bodies"`
				Stations []json.RawMessage `json:"stations"`
			} `json:"results"`
		}
		if err := json.Unmarshal(raw, &rows); err != nil {
			t.Fatal(err)
		}
		if len(rows.Results[0].Bodies) == 0 || len(rows.Results[0].Stations) == 0 {
			t.Fatal("the recorded first row lost its body and station")
		}
		page, err := decodeSystemSearch([]byte(`{"count":1,"results":[{"name":"A","population":5,
			"bodies":"not a list","stations":{"name":7}}]}`))
		if err != nil {
			t.Fatal(err)
		}
		if want := (search.SystemInfo{Name: "A", Population: 5}); !reflect.DeepEqual(page.Systems[0], want) {
			t.Errorf("row = %+v, want %+v", page.Systems[0], want)
		}
	})
	t.Run("DomainValues", func(t *testing.T) {
		// Spansh's Empire, High and Stronghold arrive as the domain's values.
		row := decodeSystemFile(t, "empire_high.json").Systems[0]
		if row.Name != "Achenar" || row.Allegiance != search.AllegianceEmpire || row.Security != search.SecurityHigh ||
			row.PowerState != search.PowerStateStronghold || row.ControllingPower != "A. Lavigny-Duval" {
			t.Errorf("row 0 = %+v, want Achenar: empire, high, stronghold, A. Lavigny-Duval", row)
		}
		// A population above 2^31 is kept whole.
		if row.Population != 16380054761 {
			t.Errorf("population = %d, want 16380054761", row.Population)
		}
		page, err := decodeSystemSearch([]byte(`{"results":[{"allegiance":"Pilots Federation","security":"Anarchy","power_state":"Exploited"},
			{"allegiance":"None","security":"anarchy","power_state":"Contested"}]}`))
		if err != nil {
			t.Fatal(err)
		}
		if s := page.Systems[0]; s.Allegiance != search.AllegiancePilotsFederation || s.Security != search.SecurityAnarchy || s.PowerState != search.PowerStateExploited {
			t.Errorf("row 0 = %+v", s)
		}
		// A value the domain does not know, in any spelling, decodes as empty.
		if s := page.Systems[1]; s.Allegiance != "" || s.Security != "" || s.PowerState != "" {
			t.Errorf("row 1 = %+v, want no allegiance, security or Power state", s)
		}
	})
	t.Run("WithoutPowerplay", func(t *testing.T) {
		// The junk system Test has none of the six Powerplay keys.
		row := decodeSystemFile(t, "empty_system.json").Systems[0]
		if row.ControllingPower != "" || row.Powers != nil || row.PowerState != "" ||
			row.PowerControlProgress != 0 || row.PowerReinforcement != 0 || row.PowerUndermining != 0 {
			t.Errorf("row = %+v, want no Powerplay", row)
		}
	})
	t.Run("UnoccupiedHasNoControllingPower", func(t *testing.T) {
		// An Unoccupied system lists the Powers present and its Power state,
		// with no controlling Power and no progress.
		for _, row := range decodeSystemFile(t, "unoccupied.json").Systems {
			if row.PowerState != search.PowerStateUnoccupied || row.ControllingPower != "" || len(row.Powers) == 0 ||
				row.PowerControlProgress != 0 || row.PowerReinforcement != 0 || row.PowerUndermining != 0 {
				t.Errorf("%s = %+v, want unoccupied, with Powers and no controlling Power", row.Name, row)
			}
		}
	})
	t.Run("FactionWithActiveStates", func(t *testing.T) {
		row := decodeSystemFile(t, "unoccupied.json").Systems[0]
		want := []search.FactionPresence{
			{Name: "Blood Brothers from Alrai", State: "Expansion", ActiveStates: []string{"Lockdown", "Expansion"}, Influence: 0.322355,
				Government: "Democracy", GovernmentValue: search.GovernmentDemocracy, Allegiance: search.AllegianceFederation},
			{Name: "C.O.N.T.R.A.I.L", State: "Civil Unrest", ActiveStates: []string{"Bust", "Civil Unrest", "Outbreak"}, Influence: 0.520958,
				Government: "Democracy", GovernmentValue: search.GovernmentDemocracy, Allegiance: search.AllegianceIndependent},
			// No active states: the key is missing.
			{Name: "Democrats of LHS 71", State: "None", Influence: 0.156687,
				Government: "Democracy", GovernmentValue: search.GovernmentDemocracy, Allegiance: search.AllegianceFederation},
		}
		if !reflect.DeepEqual(row.Factions, want) {
			t.Errorf("%s's factions = %+v, want %+v", row.Name, row.Factions, want)
		}
		// A faction in Boom with no active states: the filter matched its
		// main state.
		wise := decodeSystemFile(t, "boom.json").Systems[2]
		if f := wise.Factions[1]; f.State != "Boom" || f.ActiveStates != nil {
			t.Errorf("%s's faction = %+v, want Boom with no active states", wise.Name, f)
		}
	})
	t.Run("EmptySystemLacksAllegianceAndFactions", func(t *testing.T) {
		row := decodeSystemFile(t, "empty_system.json").Systems[0]
		want := search.SystemInfo{
			ID: 7780433924818, Name: "Test", DistanceLY: 1,
			UpdatedAt: time.Date(2023, 10, 23, 5, 49, 31, 0, time.UTC),
		}
		if !reflect.DeepEqual(row, want) {
			t.Errorf("row = %+v, want %+v", row, want)
		}
	})
	t.Run("JunkSecurityDecodesAsEmpty", func(t *testing.T) {
		page := decodeSystemFile(t, "junk_security.json")
		if len(page.Systems) != 2 {
			t.Fatalf("%d rows, want the 2 recorded", len(page.Systems))
		}
		for _, row := range page.Systems {
			if row.Security != "" || row.Allegiance != search.AllegianceIndependent || row.Population == 0 {
				t.Errorf("%s = %+v, want no security, and the rest of the row kept", row.Name, row)
			}
		}
	})
	t.Run("EmptyResult", func(t *testing.T) {
		// Thargoid systems within 50 ly of Sol: none, which is a normal
		// answer.
		r := newReplay(t)
		page, err := r.svc.Systems(context.Background(), search.SystemQuery{
			ReferenceSystem: "Sol", MaxDistanceLY: 50, Limit: 3,
			Allegiances: []search.Allegiance{search.AllegianceThargoid},
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Systems) != 0 || page.Systems == nil || page.Total != 0 || page.TotalIsCapped {
			t.Errorf("page = %+v, want an empty list", page)
		}
		if page, err := decodeSystemSearch([]byte(`{"count":0}`)); err != nil || page.Systems == nil || len(page.Systems) != 0 {
			t.Errorf("no results key: %+v, %v", page, err)
		}
	})
	t.Run("CappedCount", func(t *testing.T) {
		page, err := decodeSystemSearch([]byte(`{"count":10000,"results":[]}`))
		if err != nil {
			t.Fatal(err)
		}
		if page.Total != countCap || !page.TotalIsCapped {
			t.Errorf("total = %d, capped %t; want %d, capped", page.Total, page.TotalIsCapped, countCap)
		}
	})
	t.Run("MissingOrNullKeysAreZero", func(t *testing.T) {
		page, err := decodeSystemSearch([]byte(`{"results":[{"name":"A"},
			{"name":"B","allegiance":null,"population":null,"minor_faction_presences":null,"power":null,"power_state":null},
			{"name":"C","power":[],"minor_faction_presences":[]}]}`))
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range page.Systems {
			if want := (search.SystemInfo{Name: row.Name}); !reflect.DeepEqual(row, want) {
				t.Errorf("row = %+v, want %+v", row, want)
			}
		}
		page, err = decodeSystemSearch([]byte(`{"results":[{"minor_faction_presences":[{"name":"F","active_states":[]}]}]}`))
		if err != nil {
			t.Fatal(err)
		}
		if f := page.Systems[0].Factions[0]; f.ActiveStates != nil {
			t.Errorf("faction = %+v, want no active states", f)
		}
	})
	t.Run("EveryRecordedAnswer", func(t *testing.T) {
		for _, s := range seeds(t, replayDir, kindSystemSearch) {
			if _, err := decodeSystemSearch(s.data); err != nil {
				t.Errorf("%s: %v", s.name, err)
			}
		}
	})
	t.Run("NotAnAnswer", func(t *testing.T) {
		for _, data := range []string{
			`[]`, `{"count":"many"}`, `{"results":{}}`, `{"results":[{"id64":-1}]}`,
			`{"results":[{"id64":1.5}]}`, `{"results":[{"updated_at":"yesterday"}]}`,
			`{"results":[{"population":1.5}]}`, `{"results":[{"population":"many"}]}`,
			`{"results":[{"power":"Jerome Archer"}]}`, `{"results":[{"power":[1]}]}`,
			`{"results":[{"minor_faction_presences":{}}]}`,
			`{"results":[{"minor_faction_presences":[{"influence":"most"}]}]}`,
			`{"results":[{"minor_faction_presences":[{"active_states":"Boom"}]}]}`,
			`{"results":[{"minor_faction_presences":[{"pending_states":"Expansion"}]}]}`,
			`{"results":[{"minor_faction_presences":[{"recovering_states":[7]}]}]}`,
			`{"results":[{"minor_faction_presences":[{"government":7}]}]}`,
			`{"results":[{"minor_faction_presences":[{"allegiance":["Federation"]}]}]}`,
			`{"results":[{"power_state_reinforcement":0.5}]}`, `{"results":[{"allegiance":7}]}`,
		} {
			_, err := decodeSystemSearch([]byte(data))
			if ce := asContract(t, err); ce.Source != sourceName {
				t.Errorf("%s: source = %q", data, ce.Source)
			}
		}
	})
}

// TestDecodeSystemValueLists checks that the twelve system value lists decode
// from the recorded answers, with Spansh's own spellings, and that Names
// serves the two open vocabularies read from them.
func TestDecodeSystemValueLists(t *testing.T) {
	for _, c := range []struct {
		field listField
		count int
		holds []string
	}{
		{fieldAllegiance, 7, mapValues(allegianceNames)},
		// The ten strings of the seven levels and one made-up value.
		{fieldSecurity, 11, mapManyValues(securityNames)},
		{fieldPowerState, 4, mapValues(powerStateNames)},
		{fieldControllingPower, 12, []string{"A. Lavigny-Duval", "Jerome Archer", "Li Yong-Rui"}},
		{fieldPower, 12, []string{"A. Lavigny-Duval", "Jerome Archer", "Li Yong-Rui"}},
		{fieldFactionStates, 21, []string{"Boom", "Civil War", "None", "Infrastructure Failure"}},
		// Both hold the mapped names of a faction and no other.
		{fieldFactionGovernment, 11, mapValues(factionGovernmentNames)},
		{fieldFactionAllegiance, 5, mapValues(factionAllegianceNames)},
		// The two keys of the stations list a search for a station's service
		// reads: every type the classes name, and every mapped service.
		{fieldStationTypes, 15, mapValues(classTypes)},
		{fieldStationServices, 43, mapValues(serviceNames)},
		// Both lists hold the mapped names and no other.
		{fieldSystemGovernment, 13, mapValues(systemGovernmentNames)},
		{fieldPrimaryEconomy, 11, mapValues(economyNames)},
	} {
		t.Run(c.field.String(), func(t *testing.T) {
			list := recordedList(t, c.field)
			if len(list) != c.count {
				t.Errorf("%d values, want the %d recorded", len(list), c.count)
			}
			for _, want := range c.holds {
				if !slices.Contains(list, want) {
					t.Errorf("the list lacks %q", want)
				}
			}
		})
	}
	t.Run("FactionNamesAreNotRead", func(t *testing.T) {
		// The combined list's name key is empty: reading it would fail the
		// whole answer, so no list reads it, but only the three of its keys
		// that hold values of a faction.
		data := readFile(t, listFile(t, fieldFactionStates))
		if _, err := decodeValueList(data, listField{dir: systemFieldValuesPath, name: "minor_faction_presences", key: "name"}); err == nil {
			t.Error("the faction name list has values; the research found it empty")
		}
		for _, f := range fieldsAt(fieldFactionStates.path()) {
			if !slices.Contains([]string{"state", "government", "allegiance"}, f.key) {
				t.Errorf("the list %+v is read from minor_faction_presences", f)
			}
		}
	})
	t.Run("NamesServesThem", func(t *testing.T) {
		r := newReplay(t)
		ctx := context.Background()
		for v, field := range map[search.OpenVocabulary]listField{
			search.VocabPower: fieldControllingPower, search.VocabFactionState: fieldFactionStates,
		} {
			for range 2 {
				got, err := r.client.Names(ctx, v)
				if err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(got, recordedList(t, field)) {
					t.Errorf("%s names = %q, want the recorded list's", v, got)
				}
			}
			if n := r.srv.RequestsTo(field.path()); n != 1 {
				t.Errorf("%d requests for the %s list, want 1", n, field)
			}
		}
	})
}

// TestJunkSecurityValuesAreNeverSent checks that a value of Spansh's
// security list the adapter does not map is never written into a request,
// and that a row holding one decodes with no security. The recorded list
// holds one, made up, in the shape of the raw game text keys.
func TestJunkSecurityValuesAreNeverSent(t *testing.T) {
	// The made-up value, and any other the recorded list holds.
	junk := []string{madeUpSecurity}
	mappedNames := mapManyValues(securityNames)
	recorded := 0
	for _, v := range recordedList(t, fieldSecurity) {
		if !slices.Contains(mappedNames, v) {
			if !strings.HasPrefix(v, "$GALAXY_MAP_SECURITY_") {
				t.Errorf("the security list holds %q, which is neither mapped nor a junk key", v)
			}
			recorded++
			if !slices.Contains(junk, v) {
				junk = append(junk, v)
			}
		}
	}
	if recorded == 0 {
		t.Error("the recorded security list holds no junk value; the test proves nothing")
	}
	for _, v := range junk {
		if s, ok := securitiesByName[v]; ok {
			t.Errorf("%q decodes as %v", v, s)
		}
		page, err := decodeSystemSearch([]byte(`{"results":[{"security":` + strconv.Quote(v) + `}]}`))
		if err != nil {
			t.Fatal(err)
		}
		if s := page.Systems[0].Security; s != "" {
			t.Errorf("a row with %q has the security %q", v, s)
		}
	}
	// Asking for every level sends the ten mapped strings, in the domain's
	// order of the levels and each level's strings in the mapping's order,
	// and nothing else.
	b := buildSystem(t, search.SystemQuery{ReferenceSystem: "Sol", Securities: search.AllSecurities()})
	sameJSON(t, b.filter(t, "security"), `{"value":["Anarchy","Low","Medium","High",`+
		`"Low Criminal","$GALAXY_MAP_SECURITY_low_criminal;",`+
		`"Medium Criminal","$GALAXY_MAP_SECURITY_medium_criminal;",`+
		`"High Criminal","$GALAXY_MAP_SECURITY_high_criminal;"]}`)
}

// TestCriminalSecurityLevels checks that a search for a criminal security
// level sends both of Spansh's spellings of it while its list holds both, as
// the recorded list does, its new name first and then its raw game text key,
// and that a row holding either spelling shows the level.
func TestCriminalSecurityLevels(t *testing.T) {
	spellings := map[search.Security][]string{
		search.SecurityLowCriminal:    {"Low Criminal", "$GALAXY_MAP_SECURITY_low_criminal;"},
		search.SecurityMediumCriminal: {"Medium Criminal", "$GALAXY_MAP_SECURITY_medium_criminal;"},
		search.SecurityHighCriminal:   {"High Criminal", "$GALAXY_MAP_SECURITY_high_criminal;"},
	}
	t.Run("sent", func(t *testing.T) {
		for _, level := range criminalLevels() {
			b := buildSystem(t, search.SystemQuery{ReferenceSystem: "Sol", Securities: []search.Security{level}})
			names := spellings[level]
			sameJSON(t, b.filter(t, "security"), `{"value":[`+strconv.Quote(names[0])+`,`+strconv.Quote(names[1])+`]}`)
		}
	})
	t.Run("read", func(t *testing.T) {
		for _, level := range criminalLevels() {
			for _, name := range spellings[level] {
				page, err := decodeSystemSearch([]byte(`{"results":[{"security":` + strconv.Quote(name) + `}]}`))
				if err != nil {
					t.Fatal(err)
				}
				if s := page.Systems[0].Security; s != level {
					t.Errorf("a row with %q has the security %q, want %q", name, s, level)
				}
			}
		}
		// The recorded answer to the golden search holds both spellings:
		// a new name on one row and raw keys on the others.
		raw := decodeSystemSearchRaw(t, "criminal_security.json")
		var newNames, rawKeys int
		for _, v := range raw {
			switch {
			case strings.HasPrefix(v, "$GALAXY_MAP_SECURITY_"):
				rawKeys++
			case strings.HasSuffix(v, " Criminal"):
				newNames++
			}
		}
		if newNames == 0 || rawKeys == 0 {
			t.Errorf("the recorded answer's securities %q hold %d new names and %d raw keys; want both", raw, newNames, rawKeys)
		}
		for _, row := range decodeSystemFile(t, "criminal_security.json").Systems {
			if !slices.Contains(criminalLevels(), row.Security) {
				t.Errorf("%s has the security %q, want a criminal level", row.Name, row.Security)
			}
		}
	})
}

// decodeSystemSearchRaw returns the security string of each row of a
// recorded system search answer, as Spansh wrote it.
func decodeSystemSearchRaw(t *testing.T, name string) []string {
	t.Helper()
	var answer struct {
		Results []struct {
			Security string `json:"security"`
		} `json:"results"`
	}
	if err := json.Unmarshal(readFile(t, "responses/system_search/"+name), &answer); err != nil {
		t.Fatal(err)
	}
	out := make([]string, 0, len(answer.Results))
	for _, r := range answer.Results {
		out = append(out, r.Security)
	}
	return out
}

// TestCriminalLevelMissingFromTheList checks that a criminal level's new
// name missing from Spansh's security list refuses a search for the level,
// though its raw key is still listed, since a new name gone from the list
// means Spansh renamed it: with the recorded list less Low Criminal, a search
// for low_criminal is a *search.SourceValueMissingError that names the string
// and the level, and no search is sent.
func TestCriminalLevelMissingFromTheList(t *testing.T) {
	r := newReplay(t)
	ctx := context.Background()
	// The recorded lists at the security list's path, the security list less
	// Low Criminal, held by the client as if Spansh had answered so.
	lists, err := decodeValueLists(readFile(t, listFile(t, fieldSecurity)), fieldsAt(fieldSecurity.path()))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(lists[fieldSecurity], "Low Criminal") {
		t.Fatalf("the recorded security list %q lacks Low Criminal; the test proves nothing", lists[fieldSecurity])
	}
	lists[fieldSecurity] = slices.DeleteFunc(slices.Clone(lists[fieldSecurity]), func(v string) bool { return v == "Low Criminal" })
	if !slices.Contains(lists[fieldSecurity], "$GALAXY_MAP_SECURITY_low_criminal;") {
		t.Fatalf("the edited security list %q lacks the raw key of low_criminal; the test proves nothing", lists[fieldSecurity])
	}
	if _, err := r.client.lists.get(ctx, fieldSecurity.path(), func(context.Context) (map[listField][]string, error) {
		return lists, nil
	}); err != nil {
		t.Fatal(err)
	}

	q := criminalSecurityQuery()
	q.Securities = []search.Security{search.SecurityLowCriminal}
	page, err := r.svc.Systems(ctx, q)
	var missing *search.SourceValueMissingError
	if !errors.As(err, &missing) {
		t.Fatalf("error = %v (%T), want a *search.SourceValueMissingError", err, err)
	}
	if missing.List != fieldSecurity.String() || missing.Missing != "Low Criminal" || missing.Value != string(search.SecurityLowCriminal) {
		t.Errorf("list, missing, value = %q, %q, %q; want %q, %q, %q",
			missing.List, missing.Missing, missing.Value, fieldSecurity.String(), "Low Criminal", search.SecurityLowCriminal)
	}
	if len(page.Systems) != 0 {
		t.Errorf("%d rows returned with the error", len(page.Systems))
	}
	if n := r.srv.RequestsTo(systemSearchPath); n != 0 {
		t.Errorf("%d searches sent, want none", n)
	}
}

// TestOlderSpellingLeftOutOnceUnlisted checks that a criminal level's raw key
// gone from Spansh's security list is left out of a search, which is still
// sent with the level's new name, since Spansh's list has been seen to drop a
// value once no record held it: with the recorded list less one raw key, a
// search for every level sends every other string as before, and with it less
// all three, a search for the criminal levels sends their new names alone.
func TestOlderSpellingLeftOutOnceUnlisted(t *testing.T) {
	// without is a client whose security list is the recorded one less gone.
	without := func(t *testing.T, gone ...string) *Client {
		t.Helper()
		return seededClientEditing(t, func(lists map[listField][]string) {
			list, ok := lists[fieldSecurity]
			if !ok {
				return
			}
			for _, g := range gone {
				if !slices.Contains(list, g) {
					t.Fatalf("the recorded security list %q lacks %q; the test proves nothing", list, g)
				}
			}
			lists[fieldSecurity] = slices.DeleteFunc(slices.Clone(list), func(v string) bool { return slices.Contains(gone, v) })
		})
	}
	t.Run("one raw key gone", func(t *testing.T) {
		c := without(t, "$GALAXY_MAP_SECURITY_high_criminal;")
		b := buildSystemWith(t, c, search.SystemQuery{ReferenceSystem: "Sol", Securities: search.AllSecurities()})
		sameJSON(t, b.filter(t, "security"), `{"value":["Anarchy","Low","Medium","High",`+
			`"Low Criminal","$GALAXY_MAP_SECURITY_low_criminal;",`+
			`"Medium Criminal","$GALAXY_MAP_SECURITY_medium_criminal;",`+
			`"High Criminal"]}`)
	})
	t.Run("every raw key gone", func(t *testing.T) {
		c := without(t, "$GALAXY_MAP_SECURITY_low_criminal;", "$GALAXY_MAP_SECURITY_medium_criminal;", "$GALAXY_MAP_SECURITY_high_criminal;")
		b := buildSystemWith(t, c, search.SystemQuery{ReferenceSystem: "Sol", Securities: criminalLevels()})
		sameJSON(t, b.filter(t, "security"), `{"value":["Low Criminal","Medium Criminal","High Criminal"]}`)
	})
}

// TestIgnoredSystemFilterIsCaught serves, for the Empire and high security
// search, the answer Spansh gave when the allegiance filter was sent under a
// key it does not know: it ignored the filter, and one of the rows is an
// Independent system. Through the real decoder and search.Service that must
// be a contract error with no rows.
func TestIgnoredSystemFilterIsCaught(t *testing.T) {
	r := newReplay(t)
	r.answerSystemSearch(t, "empire_high", file(200, "system_search/allegiance_filter_ignored.json"))

	page, err := r.svc.Systems(context.Background(), empireHighQuery())
	ce := asContract(t, err)
	wantDetail(t, ce, `allegiance "independent" is not one of [empire]`)
	if len(page.Systems) != 0 {
		t.Errorf("%d rows returned with the error", len(page.Systems))
	}
}

// TestSystemGovernmentAndEconomyRows checks how a system row's government and
// primary economy are read: Spansh's own words, kept whether mapped or not,
// beside the domain's values, which verification compares with the query.
func TestSystemGovernmentAndEconomyRows(t *testing.T) {
	// filtered is the recorded search's query as a source receives it.
	filtered := servicedSystem(t, criminalExtractionOrRefineryQuery())

	t.Run("the_words_are_the_stations_words", func(t *testing.T) {
		// A government means the same in both searches: one Spansh name, sent
		// and read, for every government a system can have.
		for _, g := range search.AllSystemGovernments() {
			name := systemGovernmentNames[g]
			if name == "" || name != governmentNames[g] {
				t.Errorf("%s is %q to a system search and %q to a station search", g, name, governmentNames[g])
			}
			if systemGovernmentsByName[name] != g || governmentsByName[name] != g {
				t.Errorf("%q decodes as %q on a system and %q on a station, want %s", name,
					systemGovernmentsByName[name], governmentsByName[name], g)
			}
		}
		if got := systemGovernmentNames[search.GovernmentCriminal]; got != "Anarchy" {
			t.Errorf("criminal maps to %q, want Anarchy", got)
		}
		for _, row := range decodeSystemFile(t, "criminal_extraction_or_refinery.json").Systems {
			if row.Government != "Anarchy" || row.GovernmentValue != search.GovernmentCriminal {
				t.Errorf("%s: government %q (%q), want Anarchy and criminal", row.Name, row.Government, row.GovernmentValue)
			}
			if !slices.Contains(filtered.PrimaryEconomies, row.PrimaryEconomyValue) || economyNames[row.PrimaryEconomyValue] != row.PrimaryEconomy {
				t.Errorf("%s: primary economy %q (%q), want extraction or refinery with its own word", row.Name,
					row.PrimaryEconomy, row.PrimaryEconomyValue)
			}
		}
	})
	t.Run("a_word_the_mapping_lacks_is_kept_as_written", func(t *testing.T) {
		// Engineer is a government of stations alone.
		for _, words := range [][2]string{
			{"Made Up Government", "Made Up Economy"}, {"Engineer", "Mining"}, {"anarchy", "high_tech"}, {"Criminal", "refinery"},
		} {
			page, err := decodeSystemSearch([]byte(`{"count":1,"results":[{"name":"A","distance":5,"government":` +
				strconv.Quote(words[0]) + `,"primary_economy":` + strconv.Quote(words[1]) + `}]}`))
			if err != nil {
				t.Fatal(err)
			}
			want := search.SystemInfo{Name: "A", DistanceLY: 5, Government: words[0], PrimaryEconomy: words[1]}
			if !reflect.DeepEqual(page.Systems[0], want) {
				t.Errorf("row = %+v, want the words kept and no value: %+v", page.Systems[0], want)
			}
			// Such a row never answers a search that filters on either.
			wantDetail(t, asContract(t, search.VerifySystems(filtered, page)), `government "" (`+strconv.Quote(words[0])+`) is not one of [criminal]`)
		}
	})
	t.Run("an_ignored_filter_is_caught", func(t *testing.T) {
		// Recorded answers of other searches, as if Spansh had ignored a
		// filter: Alpha Centauri is a Cooperative with an Extraction economy,
		// and WISE J0254+0223 an Anarchy with a Service economy.
		for answer, detail := range map[string]string{
			"boom.json":              `government "cooperative" ("Cooperative") is not one of [criminal]`,
			"criminal_security.json": `primary economy "service" ("Service") is not one of [extraction refinery]`,
		} {
			r := newReplay(t)
			r.answerSystemSearch(t, "criminal_extraction_or_refinery", file(200, "system_search/"+answer))
			page, err := r.svc.Systems(context.Background(), criminalExtractionOrRefineryQuery())
			wantDetail(t, asContract(t, err), detail)
			if len(page.Systems) != 0 {
				t.Errorf("%s: %d rows returned with the error", answer, len(page.Systems))
			}
		}
	})
}

// TestMissingSystemMappedValueStopsSearch checks, one subtest per closed set,
// that a list lacking the string a value maps to stops the search with a
// contract error before any search request is sent.
func TestMissingSystemMappedValueStopsSearch(t *testing.T) {
	for _, c := range []struct {
		name    string
		field   listField
		edited  string // the recorded list, minus the string
		missing string
		value   string // the value the caller gave that maps to the string
		query   search.SystemQuery
	}{
		{"Allegiance", fieldAllegiance, "allegiance_without_empire", `"Empire" is not in Spansh's allegiance list`, "empire", empireHighQuery()},
		{"Security", fieldSecurity, "security_without_high", `"High" is not in Spansh's security list`, "high", empireHighQuery()},
		{"PowerState", fieldPowerState, "power_state_without_stronghold", `"Stronghold" is not in Spansh's power_state list`, "stronghold", systemCases[3].query},
		// The state is the role's own: the caller named the role.
		{"RoleAcquisition", fieldPowerState, "power_state_without_unoccupied", `"Unoccupied" is not in Spansh's power_state list`, "acquisition",
			search.SystemQuery{ReferenceSystem: "Sol", MaxDistanceLY: 50, Limit: 3, PledgeRole: search.RoleAcquisition, RolePower: "Jerome Archer"}},
		{"RoleUnderminingState", fieldPowerState, "power_state_without_stronghold", `"Stronghold" is not in Spansh's power_state list`, "undermining", roleUnderminingQuery()},
		// A state the caller named keeps its own name beside a role.
		{"PowerStateBesideARole", fieldPowerState, "power_state_without_stronghold", `"Stronghold" is not in Spansh's power_state list`, "stronghold",
			search.SystemQuery{ReferenceSystem: "Sol", MaxDistanceLY: 50, Limit: 3, PledgeRole: search.RoleReinforcement, RolePower: "Jerome Archer",
				PowerStates: []search.PowerState{search.PowerStateStronghold}}},
		// The service's string, from the services of the systems search's
		// stations list, names the service.
		{"StationService", fieldStationServices, "stations_without_market", `"Market" is not in Spansh's stations services list`, "market",
			acquisitionWithAMarketQuery()},
		// A type of a class left out is checked for the adapter's own sake,
		// so it names no value; its list is the systems search's, not the
		// station search's.
		{"StationType", fieldStationTypes, "stations_without_drake_class_carrier", `"Drake-Class Carrier" is not in Spansh's stations type list`, "",
			acquisitionWithAMarketQuery()},
		// The value is the caller's word, criminal, for the string it maps to.
		{"Government", fieldSystemGovernment, "government_without_anarchy", `"Anarchy" is not in Spansh's government list`, "criminal",
			criminalExtractionOrRefineryQuery()},
		{"PrimaryEconomy", fieldPrimaryEconomy, "primary_economy_without_refinery", `"Refinery" is not in Spansh's primary_economy list`, "refinery",
			criminalExtractionOrRefineryQuery()},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newReplay(t)
			r.answerGet(t, c.field.path(), "", file(200, "system_field_values/"+c.edited+".json"))

			page, err := r.svc.Systems(context.Background(), c.query)
			ce := asContract(t, err)
			if ce.Source != sourceName {
				t.Errorf("source = %q, want %q", ce.Source, sourceName)
			}
			wantDetail(t, ce, c.missing)
			var missing *search.SourceValueMissingError
			if !errors.As(err, &missing) || missing.List != c.field.String() || missing.Value != c.value {
				t.Errorf("error = %#v, want a value missing from the %s list for the value %q", err, c.field, c.value)
			}
			if len(page.Systems) != 0 {
				t.Errorf("%d rows returned with the error", len(page.Systems))
			}
			if n := r.srv.RequestsTo(systemSearchPath); n != 0 {
				t.Errorf("%d searches sent, want none", n)
			}
		})
	}
}

// TestSystemSearchRejectsUnnormalisedQuery checks that a query the service
// did not prepare is reported rather than written: Systems takes the
// service's queries only, so this is a caller's bug, not a contract error.
func TestSystemSearchRejectsUnnormalisedQuery(t *testing.T) {
	c := seededClient(t)
	ctx := context.Background()
	// every returns the service's query asking for one of everything, with
	// change made to it.
	every := func(change func(*search.SystemQuery)) search.SystemQuery {
		q := servicedSystem(t, search.SystemQuery{
			ReferenceSystem:   "Sol",
			Allegiances:       []search.Allegiance{search.AllegianceFederation},
			Securities:        []search.Security{search.SecurityHigh},
			FactionStates:     []string{"Boom"},
			ControllingPowers: []string{"Jerome Archer"},
			PowerStates:       []search.PowerState{search.PowerStateStronghold},
		})
		if _, _, err := c.systemSearch(ctx, q); err != nil {
			t.Fatalf("the service's own query: %v", err)
		}
		q.Allegiances, q.Securities, q.PowerStates = slices.Clone(q.Allegiances), slices.Clone(q.Securities), slices.Clone(q.PowerStates)
		q.FactionStates, q.ControllingPowers = slices.Clone(q.FactionStates), slices.Clone(q.ControllingPowers)
		change(&q)
		return q
	}
	for name, q := range map[string]search.SystemQuery{
		"UnresolvedFactionState": every(func(q *search.SystemQuery) { q.FactionStates[0] = "boom" }),
		"UnresolvedPower":        every(func(q *search.SystemQuery) { q.ControllingPowers[0] = "jerome archer" }),
		"UnresolvedPowerOfAList": every(func(q *search.SystemQuery) { q.Powers = []string{"jerome archer"} }),
		"UnresolvedRolePower": every(func(q *search.SystemQuery) {
			q.ControllingPowers, q.PledgeRole, q.RolePower = nil, search.RoleUndermining, "jerome archer"
		}),
		"UnresolvedRolePowerOfAcquisition": every(func(q *search.SystemQuery) {
			q.ControllingPowers, q.PowerStates, q.PledgeRole, q.RolePower = nil, nil, search.RoleAcquisition, "jerome archer"
		}),
		"UnmappedAllegiance": every(func(q *search.SystemQuery) { q.Allegiances[0] = "republic" }),
		"UnmappedSecurity":   every(func(q *search.SystemQuery) { q.Securities[0] = madeUpSecurity }),
		"UnmappedPowerState": every(func(q *search.SystemQuery) { q.PowerStates[0] = "contested" }),
		// A government of stations alone has no mapping for a system.
		"UnmappedGovernment":     every(func(q *search.SystemQuery) { q.Governments = []search.Government{search.GovernmentEngineer} }),
		"UnmappedPrimaryEconomy": every(func(q *search.SystemQuery) { q.PrimaryEconomies = []search.Economy{"mining"} }),
		// Interstellar Factors has no mapping, as the update removed it.
		// A faction has no government of a prison, and no allegiance to Thargoids.
		"UnmappedFactionGovernment": every(func(q *search.SystemQuery) { q.FactionGovernments = []search.Government{search.GovernmentPrison} }),
		"UnmappedFactionAllegiance": every(func(q *search.SystemQuery) { q.FactionAllegiances = []search.Allegiance{search.AllegianceThargoid} }),
		"UnmappedOrder":             every(func(q *search.SystemQuery) { q.Sort.By = "" }),
		"UnmappedDirection":         every(func(q *search.SystemQuery) { q.Sort.Direction = "asc" }),
		"UnmappedStationService":    every(func(q *search.SystemQuery) { q.StationService = "interstellar_factors" }),
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := c.systemSearch(ctx, q)
			if err == nil {
				t.Fatal("no error")
			}
			if isContract(err) {
				t.Errorf("error = %v; an unmapped value is the caller's bug, not Spansh's", err)
			}
		})
	}
}

// TestSystemSearchErrors checks how a failed system search is reported: a
// 400 is a contract error and is not retried, and a value list that cannot
// be fetched stops the search before it is sent.
func TestSystemSearchErrors(t *testing.T) {
	t.Run("400IsContractError", func(t *testing.T) {
		r := newReplay(t)
		r.answerSystemSearch(t, "empire_high", file(400, "errors/invalid_request.json"))

		_, err := r.svc.Systems(context.Background(), empireHighQuery())
		ce := asContract(t, err)
		wantDetail(t, ce, "system search")
		if n := r.srv.RequestsTo(systemSearchPath); n != 1 {
			t.Errorf("%d searches sent, want 1: a 4xx is not retried", n)
		}
	})
	t.Run("ValueListRefusedIsContractError", func(t *testing.T) {
		r := newReplay(t)
		r.answerGet(t, fieldSecurity.path(), "", spanshtest.Answer{Status: 404})

		_, err := r.svc.Systems(context.Background(), empireHighQuery())
		wantDetail(t, asContract(t, err), "security value list")
		if n := r.srv.RequestsTo(systemSearchPath); n != 0 {
			t.Errorf("%d searches sent, want none", n)
		}
	})
	t.Run("FactionStateListRefusedIsContractError", func(t *testing.T) {
		r := newReplay(t)
		r.answerGet(t, fieldFactionStates.path(), "", spanshtest.Answer{Status: 404})

		_, err := r.svc.Systems(context.Background(), systemCases[0].query)
		wantDetail(t, asContract(t, err), "minor_faction_presences value list")
		if n := r.srv.RequestsTo(systemSearchPath); n != 0 {
			t.Errorf("%d searches sent, want none", n)
		}
	})
}
