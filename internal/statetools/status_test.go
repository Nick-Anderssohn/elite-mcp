package statetools_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/engineering"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/statetools"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestCommanderStatusBuildsOutput checks how commander_status maps a view to
// its answer, and that a part that is not known is left out and listed in
// not_known.
func TestCommanderStatusBuildsOutput(t *testing.T) {
	t.Run("everything_known", func(t *testing.T) {
		_, got := answerOf(t, knownView())
		want := decode(t, `{
			"commander": "Test Pilot",
			"system": "Sol",
			"system_seen_at": "`+seenAt.Format(time.RFC3339)+`",
			"body": "Earth",
			"station": "Abraham Lincoln",
			"station_type": "Orbis",
			"docked": true,
			"landed": false,
			"on_foot": false,
			"ship": {"type": "Cobra Mk III", "type_code": "cobramkiii", "name": "Example Wanderer", "ident": "EX-01", "id": 7},
			"credits": 1234567,
			"credits_as_of": "`+creditsAt.Format(time.RFC3339)+`",
			"credits_source": "login",
			"legal_state": "Clean",
			"as_of": "`+asOf.Format(time.RFC3339)+`",
			"age_seconds": 90,
			"game_state": "open",
			"login_in_progress": false,
			"not_known": [],
			"warnings": [],
			"data_source": "The game's own journal files on this PC, read when the call was made. Nothing is sent to any outside service."
		}`)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("answer differs:\n got %v\nwant %v", got, want)
		}
	})

	t.Run("on_foot_in_a_station", func(t *testing.T) {
		// An on-foot login inside a station: not docked, and the station is
		// named, as commander takes it from the body.
		v := knownView()
		v.Place = commander.Place{
			Known: commander.KnownYes, System: "Sol", SeenAt: seenAt,
			Body: "Abraham Lincoln", Station: "Abraham Lincoln", StationType: "Station",
			OnFoot: true,
		}
		_, got := answerOf(t, v)
		for k, want := range map[string]any{
			"station": "Abraham Lincoln", "station_type": "Station", "body": "Abraham Lincoln",
			"docked": false, "landed": false, "on_foot": true,
		} {
			if got[k] != want {
				t.Errorf("%s = %v, want %v", k, got[k], want)
			}
		}
		// The ship is still the ship, not the suit.
		if ship, _ := got["ship"].(map[string]any); ship["type"] != "Cobra Mk III" {
			t.Errorf("ship = %v, want the ship carried across the login", got["ship"])
		}
	})

	t.Run("in_space", func(t *testing.T) {
		// No body and no station: both are left out, and not listed as not
		// known, because there is none.
		v := knownView()
		v.Place = commander.Place{Known: commander.KnownYes, System: "Sol", SeenAt: seenAt}
		_, got := answerOf(t, v)
		for _, k := range []string{"body", "station", "station_type"} {
			if _, ok := got[k]; ok {
				t.Errorf("answer has %s with none: %v", k, got[k])
			}
		}
		for _, k := range []string{"docked", "landed", "on_foot"} {
			if got[k] != false {
				t.Errorf("%s = %v, want false", k, got[k])
			}
		}
		if parts := notKnownParts(t, got); len(parts) != 0 {
			t.Errorf("not_known = %v, want empty", parts)
		}
	})

	t.Run("place_not_known", func(t *testing.T) {
		v := knownView()
		v.Place = commander.Place{Known: commander.NotInJournals}
		_, got := answerOf(t, v)
		for _, k := range []string{"system", "system_seen_at", "body", "station", "station_type", "docked", "landed", "on_foot"} {
			if _, ok := got[k]; ok {
				t.Errorf("answer has %s with the place not known", k)
			}
		}
		e := notKnownEntry(t, got, "place")
		if e["why"] != "It is in no journal file on this PC." {
			t.Errorf("place's why = %v", e["why"])
		}
		if e["how_to_get_it"] != "The game writes it at each login and at each jump." {
			t.Errorf("place's how_to_get_it = %v", e["how_to_get_it"])
		}
	})

	t.Run("ship_not_known", func(t *testing.T) {
		v := knownView()
		v.Ship = commander.ShipIdentity{Known: commander.BeyondLookBack}
		_, got := answerOf(t, v)
		if _, ok := got["ship"]; ok {
			t.Errorf("answer has a ship that is not known: %v", got["ship"])
		}
		if parts := notKnownParts(t, got); !slices.Equal(parts, []string{"ship"}) {
			t.Errorf("not_known parts = %v, want [ship]", parts)
		}
		e := notKnownEntry(t, got, "ship")
		if why, _ := e["why"].(string); !strings.Contains(why, "last 180 days") {
			t.Errorf("ship's why = %q, want that it is not in the last 180 days", why)
		}
		if how, _ := e["how_to_get_it"].(string); !strings.Contains(how, "boards or changes ship") {
			t.Errorf("ship's how_to_get_it = %q", how)
		}
	})

	t.Run("ship_names_not_given", func(t *testing.T) {
		// After a switch, a ship whose name, ident and id the journal has not
		// given: they are left out and listed. A ship with no name is
		// TestShipWithNoName's.
		v := knownView()
		v.Ship.Name = commander.Opt[string]{}
		v.Ship.Ident = commander.Opt[string]{}
		v.Ship.ID = commander.Opt[commander.ShipID]{}
		_, got := answerOf(t, v)
		ship, _ := got["ship"].(map[string]any)
		for _, k := range []string{"name", "ident", "id"} {
			if _, ok := ship[k]; ok {
				t.Errorf("ship has a %s the journal did not give: %v", k, ship)
			}
		}
		if parts := notKnownParts(t, got); !slices.Equal(parts, []string{"ship.name", "ship.ident", "ship.id"}) {
			t.Errorf("not_known parts = %v, want [ship.name ship.ident ship.id]", parts)
		}
	})

	t.Run("type_shown_by_code_without_a_name", func(t *testing.T) {
		v := knownView()
		v.Ship.TypeName = ""
		_, got := answerOf(t, v)
		if ship, _ := got["ship"].(map[string]any); ship["type"] != "cobramkiii" {
			t.Errorf("ship type = %v, want the code when there is no name", ship["type"])
		}
	})

	t.Run("credits_from_the_status_file", func(t *testing.T) {
		v := knownView()
		at := fixedNow.Add(-10 * time.Second)
		v.Credits = commander.Credits{Known: commander.KnownYes, Amount: 7654321, At: at, FromStatusFile: true}
		_, got := answerOf(t, v)
		if got["credits"] != 7654321.0 || got["credits_source"] != "status_file" || got["credits_as_of"] != at.Format(time.RFC3339) {
			t.Errorf("credits %v, source %v, as of %v; want 7654321, status_file, %s",
				got["credits"], got["credits_source"], got["credits_as_of"], at.Format(time.RFC3339))
		}
	})

	t.Run("credits_not_known", func(t *testing.T) {
		v := knownView()
		v.Credits = commander.Credits{Known: commander.NotWrittenYet}
		_, got := answerOf(t, v)
		for _, k := range []string{"credits", "credits_as_of", "credits_source"} {
			if _, ok := got[k]; ok {
				t.Errorf("answer has %s with the credits not known", k)
			}
		}
		e := notKnownEntry(t, got, "credits")
		if e["how_to_get_it"] != "The game writes them as the login loads; ask again in a moment." {
			t.Errorf("credits' how_to_get_it = %v", e["how_to_get_it"])
		}
	})

	t.Run("legal_state_not_known", func(t *testing.T) {
		v := knownView()
		v.LegalState = commander.LegalState{Known: commander.NotWrittenYet}
		_, got := answerOf(t, v)
		if _, ok := got["legal_state"]; ok {
			t.Errorf("answer has a legal state that is not known: %v", got["legal_state"])
		}
		e := notKnownEntry(t, got, "legal_state")
		if e["why"] != "The game writes it only while it runs, and it has not written it, or its Status.json could not be used; the warnings say why when there is a reason." {
			t.Errorf("legal_state's why = %v", e["why"])
		}
		if e["how_to_get_it"] != "Start the game; it writes the legal state while it runs." {
			t.Errorf("legal_state's how_to_get_it = %v", e["how_to_get_it"])
		}
	})

	t.Run("commander_not_known", func(t *testing.T) {
		// With no login held, the commander is missing for the reason the
		// walk ended, which every part shares.
		_, got := answerOf(t, unknownView(commander.BeyondLookBack))
		e := notKnownEntry(t, got, "commander")
		if why, _ := e["why"].(string); !strings.Contains(why, "last 180 days") {
			t.Errorf("commander's why = %q, want the look-back", why)
		}
	})
}

// decode decodes a JSON object written in a test.
func decode(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("decode: %v\n%s", err, s)
	}
	return m
}

// commanderStatusFields are the property paths commander_status may answer
// with: its output type's, and nothing else. A list's items are written
// with [].
var commanderStatusFields = []string{
	"commander", "system", "system_seen_at", "body", "station", "station_type",
	"docked", "landed", "on_foot",
	"ship", "ship.type", "ship.type_code", "ship.name", "ship.ident", "ship.id",
	"credits", "credits_as_of", "credits_source", "legal_state",
	"as_of", "age_seconds", "game_state", "login_in_progress",
	"not_known", "not_known[]", "not_known[].part", "not_known[].why", "not_known[].how_to_get_it",
	"warnings", "warnings[]", "data_source",
}

// TestOnlyListedFieldsReachTheModel fills a view with a marker in every
// value it can hold, and checks that the answer holds only the listed
// fields, and each marker only where its field goes.
func TestOnlyListedFieldsReachTheModel(t *testing.T) {
	t.Run("commander_status", func(t *testing.T) {
		v := markedView()
		requireEveryStringMarked(t, reflect.ValueOf(v), "StatusView")
		// Where each marker may go.
		allowed := map[string]string{
			"M-commander": "commander", "M-system": "system", "M-body": "body",
			"M-station": "station", "M-kind-of-station": "station_type",
			"M-type-code": "ship.type_code", "M-type-name": "ship.type",
			"M-ship-name": "ship.name", "M-ship-ident": "ship.ident", "M-legal": "legal_state",
		}

		text, got := answerOf(t, v)
		for path, value := range leaves(got, "") {
			if !slices.Contains(commanderStatusFields, path) {
				t.Errorf("answer has %s, which is not a listed field", path)
			}
			s, ok := value.(string)
			if !ok {
				continue
			}
			for marker, want := range allowed {
				if strings.Contains(s, marker) && path != want {
					t.Errorf("%s holds %s, which belongs in %s", path, marker, want)
				}
			}
		}
		for marker := range allowed {
			if !strings.Contains(text, marker) {
				t.Errorf("answer does not hold %s: the test no longer reaches every field", marker)
			}
		}
	})
	t.Run("ship_loadout", onlyListedShipLoadout)
	t.Run("plotted_route", onlyListedPlottedRoute)
	t.Run("materials", onlyListedMaterials)
	t.Run("ship_cargo", onlyListedShipCargo)
	t.Run("engineers", onlyListedEngineers)
	t.Run("engineering_plan", onlyListedEngineeringPlan)
	t.Run("material_trade", onlyListedMaterialTrade)
	t.Run("synthesis", onlyListedSynthesis)
	t.Run("commander_ranks", onlyListedCommanderRanks)
	t.Run("missions", onlyListedMissions)
	t.Run("unclaimed_vouchers", onlyListedUnclaimedVouchers)
	t.Run("fines_and_bounties", onlyListedFinesAndBounties)
	t.Run("stored_ships", onlyListedStoredShips)
	t.Run("stored_modules", onlyListedStoredModules)
	t.Run("powerplay_status", onlyListedPowerplayStatus)
	t.Run("current_system_politics", onlyListedCurrentSystemPolitics)
	t.Run("current_system_signals", onlyListedCurrentSystemSignals)
	t.Run("trade_log", onlyListedTradeLog)
	t.Run("current_market", onlyListedCurrentMarket)
	t.Run("exobiology_log", onlyListedExobiologyLog)
	t.Run("career_statistics", onlyListedCareerStatistics)
	t.Run("faction_reputation", onlyListedFactionReputation)
}

// onlyListed checks an answer against the fields its tool may answer
// with, and each marker of allowed against the one field it belongs in.
func onlyListed(t *testing.T, text string, got map[string]any, fields []string, allowed map[string]string) {
	t.Helper()
	for path, value := range leaves(got, "") {
		if !slices.Contains(fields, path) {
			t.Errorf("answer has %s, which is not a listed field", path)
		}
		s, ok := value.(string)
		if !ok {
			continue
		}
		for marker, want := range allowed {
			if strings.Contains(s, marker) && path != want {
				t.Errorf("%s holds %s, which belongs in %s", path, marker, want)
			}
		}
	}
	for marker := range allowed {
		if !strings.Contains(text, marker) {
			t.Errorf("answer does not hold %s: the test no longer reaches every field", marker)
		}
	}
}

// markedView is a view with every part known and every value a marker: a
// string is its own marker, and the numbers are figures no default holds.
func markedView() commander.StatusView {
	return commander.StatusView{
		Meta: commander.Meta{
			AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, LoginArriving: true,
			Warnings: []commander.Warning{
				markedWarning(commander.Warning{Kind: commander.WarnLinesDropped, Count: 9101}),
				markedWarning(commander.Warning{Kind: commander.WarnFilesUnreadable, Count: 9102}),
				markedWarning(commander.Warning{Kind: commander.WarnLoginArriving}),
				markedWarning(commander.Warning{Kind: commander.WarnSideFileNotReady, File: commander.StatusSideFile}),
				markedWarning(commander.Warning{Kind: commander.WarnSideFileOfAnotherCommander, File: commander.StatusSideFile}),
			},
			Counts: commander.ReadCounts{Lines: 9201, Dropped: 9202, FilesWalked: 9203},
		},
		Commander: "M-commander",
		Place: commander.Place{
			Known: commander.KnownYes, System: "M-system", SeenAt: seenAt,
			Body: "M-body", Station: "M-station", StationType: "M-kind-of-station",
			Docked: true, Landed: true, OnFoot: true,
		},
		Ship: commander.ShipIdentity{
			Known: commander.KnownYes, TypeCode: "M-type-code", TypeName: "M-type-name",
			ID: commander.Some(commander.ShipID(9301)), Name: commander.Some("M-ship-name"), Ident: commander.Some("M-ship-ident"),
		},
		Credits:    commander.Credits{Known: commander.KnownYes, Amount: 9401, At: creditsAt, FromStatusFile: true},
		LegalState: commander.LegalState{Known: commander.KnownYes, Value: "M-legal", At: legalAt},
	}
}

// requireEveryStringMarked fails the test for a string anywhere in v that
// does not start with the marker prefix, so that a string field added to a
// view later is either marked here or noticed.
func requireEveryStringMarked(t *testing.T, v reflect.Value, path string) {
	t.Helper()
	switch v.Kind() {
	case reflect.String:
		if !strings.HasPrefix(v.String(), "M-") {
			t.Errorf("%s = %q holds no marker", path, v.String())
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				requireEveryStringMarked(t, v.Field(i), path+"."+v.Type().Field(i).Name)
			}
		}
	case reflect.Slice:
		for i := range v.Len() {
			requireEveryStringMarked(t, v.Index(i), fmt.Sprintf("%s[%d]", path, i))
		}
	}
}

// leaves returns every property path of a decoded answer with its value,
// objects and lists included. A list's items are written with [].
func leaves(v any, path string) map[string]any {
	out := map[string]any{}
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			p := k
			if path != "" {
				p = path + "." + k
			}
			out[p] = e
			for q, f := range leaves(e, p) {
				out[q] = f
			}
		}
	case []any:
		for _, e := range x {
			out[path+"[]"] = e
			for q, f := range leaves(e, path+"[]") {
				out[q] = f
			}
		}
	}
	return out
}

// TestDescriptionRules checks what a state tool's description must say.
func TestDescriptionRules(t *testing.T) {
	t.Run("commander_status", func(t *testing.T) {
		descriptionRules(t, &fakeTracker{view: knownView()}, commanderStatus,
			"Reports where the player is in Elite Dangerous",
			"where the player is", "what they are flying", "how many credits", // what it answers
			"journal files on this pc", "changes nothing", // what it reads, and that it writes nothing
			"open can also be a game that crashed",                        // the game's state
			"credits are as of the last login unless the game is running", // the credits' age
			"as_of is the time of the newest journal line", "not_known",   // what as_of is, and what it could not find
			"legal_state is the game's own word", "the legal state is known only while the game runs", // the legal state
		)
		noLegalStateExample(t, &fakeTracker{view: knownView()}, commanderStatus)
	})
	t.Run("ship_loadout", func(t *testing.T) {
		descriptionRules(t, &fakeTracker{loadout: loadoutView()}, shipLoadout,
			"Reports what is fitted to the ship the player flies in Elite Dangerous",
			"english name, class and rating", "the game's code", "engineering", "blueprint", "experimental effect", // the modules
			"blueprint is the journal's own name", "blueprint_name is its english name", "a table bundled with the server", // which name is which
			"jump range", "power its modules draw", // the figures
			"journal files on this pc", "changes nothing", "calls no outside service",
			"the server keeps the loadout itself", "listed in not_known, never guessed", // the loadout held
			"modules_changed_at", "cosmetic slots are not listed",
			"or to the stored ship of ship_id", "a stored ship gets no draw", // a ship named by its id
			fmt.Sprintf("name up to %d modules", commander.MaxDetailedModules), // the limit, from commander
			"as_of is the time of the newest journal line",
		)
	})
	t.Run("plotted_route", func(t *testing.T) {
		descriptionRules(t, &fakeTracker{route: routeView()}, plottedRoute,
			"Reports the route the player plotted in Elite Dangerous's galaxy map",
			"how many jumps are left", "scoop fuel", // what it answers
			"navroute.json file on this pc", "changes nothing", "calls no outside service", // what it reads
			"not a route the server plans",                     // whose route it is
			"star class of a stop is that of its arrival star", // what a star class is
			"from an earlier session", "plotted_at",            // how old the route can be
			"plotted from elsewhere", "stops_total, page and next_page",
			"as_of is the time of the newest journal line",
		)
	})
	t.Run("materials", func(t *testing.T) {
		descriptionRules(t, &fakeTracker{materials: materialsView()}, materials,
			"Reports the materials the player holds in Elite Dangerous",
			"raw, manufactured and encoded", "how many the player holds", // what it lists
			"journal files on this pc", "changes nothing", "calls no outside service", // what it reads
			"the game's last full list", "with every later change applied", // what the counts are
			"cap is the most of that material the player can hold", "room is what is left", // what cap and room are
			"absent for a material whose grade is in doubt", "unsure",
			fmt.Sprintf("name up to %d materials", commander.MaxNamedMaterials), // the limit, from commander
			"as_of is the time of the newest journal line",
		)
	})
	t.Run("ship_cargo", func(t *testing.T) {
		descriptionRules(t, &fakeTracker{cargo: cargoView()}, shipCargo,
			"Reports what is in the cargo hold of the ship the player flies in Elite Dangerous",
			"stolen", "room left", "legal state", // what it answers
			"journal files and its cargo.json on this pc", "changes nothing", "calls no outside service", // what it reads
			"the ship's hold, never the srv's",     // whose hold it is
			"capacity_t", "as old as that loadout", // how old the capacity is
			"the legal state is known only while the game runs",              // when the legal state is known
			fmt.Sprintf("at most %d kinds of goods", commander.MaxCargoRows), // the limit, from commander
			"as_of is the time of the newest journal line",
			"legal_state is the game's own word",
		)
		noLegalStateExample(t, &fakeTracker{cargo: cargoView()}, shipCargo)
	})
	t.Run("engineers", func(t *testing.T) {
		descriptionRules(t, &fakeTracker{engineers: engineersView()}, engineers,
			"Lists the engineers of Elite Dangerous with the player's progress with each",
			"rank", "how far through that rank", // what it answers
			"journal files on this pc", "a table bundled with the server", "changes nothing", "calls no outside service", // where each part comes from
			"rank_progress_percent", "one step behind the game", "pinned", "on-foot engineers", // what it cannot know
			fmt.Sprintf("name up to %d engineers", commander.MaxNamedEngineers), // the limit, from commander
			"not_met", "narrow the list together",
			"as_of is the time of the newest journal line",
		)
	})
	t.Run("engineering_plan", func(t *testing.T) {
		descriptionRules(t, &fakeTracker{inputs: planInputsView()}, engineeringPlan,
			"Works out what an engineering plan for the player's ship in Elite Dangerous takes",
			"rolls and materials of each grade", "the shortfall", // what it works out
			fmt.Sprintf("up to %d entries", engineering.MaxPlanEntries), "nothing is stored", // the limit, from engineering
			"journal files on this pc", "a table bundled with the server", "changes nothing", "calls no outside service", // where each part comes from
			"5 - rank + grade", "full path", "is assumed", "third roll of the grade equal to it", "merc coin", "ship modules only",
			"with ship_id it plans for that ship", // a ship named by its id
			"as_of is the time of the newest journal line",
		)
	})
	t.Run("material_trade", func(t *testing.T) {
		descriptionRules(t, &fakeTracker{materials: tradeView(tradeHoldings()...)}, materialTrade,
			"Works out the cheapest trade at a material trader in Elite Dangerous",
			"how many units that pays", "how many it gets", "how many are left after", // what it works out
			"journal files on this pc", "changes nothing", "calls no outside service", // what it reads
			"6 for 1 a grade up", "one kind of material only", "pays with one material alone", // the rates and the trader
			fmt.Sprintf("at most %d options", engineering.MaxTradeOptions), // the limit, from engineering
			"in the form engineering_plan takes", "no_trade_reason",
			"this tool takes no ship_id", // whose ship the plan is for
			"as_of is the time of the newest journal line",
		)
	})
	t.Run("synthesis", synthesisDescriptionRules)
	t.Run("commander_ranks", commanderRanksDescriptionRules)
	t.Run("missions", missionsDescriptionRules)
	t.Run("unclaimed_vouchers", unclaimedVouchersDescriptionRules)
	t.Run("fines_and_bounties", finesAndBountiesDescriptionRules)
	t.Run("stored_ships", storedShipsDescriptionRules)
	t.Run("stored_modules", storedModulesDescriptionRules)
	t.Run("powerplay_status", powerplayStatusDescriptionRules)
	t.Run("current_system_politics", currentSystemPoliticsDescriptionRules)
	t.Run("current_system_signals", currentSystemSignalsDescriptionRules)
	t.Run("trade_log", tradeLogDescriptionRules)
	t.Run("current_market", currentMarketDescriptionRules)
	t.Run("exobiology_log", exobiologyLogDescriptionRules)
	t.Run("career_statistics", careerStatisticsDescriptionRules)
	t.Run("faction_reputation", factionReputationDescriptionRules)
}

// noLegalStateExample checks that neither the description nor the output
// schema of tool says "such as Clean or Wanted": the texts name every word
// of the list instead, and explain none.
func noLegalStateExample(t *testing.T, fake *fakeTracker, tool string) {
	t.Helper()
	cs, _ := connect(t, fake)
	listed := listedTool(t, cs, tool)
	schema, err := json.Marshal(listed.OutputSchema)
	if err != nil {
		t.Fatalf("marshal the output schema: %v", err)
	}
	for what, text := range map[string]string{"description": listed.Description, "output schema": string(schema)} {
		if strings.Contains(strings.ToLower(text), "such as clean or wanted") {
			t.Errorf("the %s says \"such as Clean or Wanted\"", what)
		}
	}
}

// descriptionRules checks a state tool's description: under 4000
// characters, opening with what the tool does, at least four sentences that
// say each of wants, in lower case, and one example that is a call the tool
// accepts and answers by asking the tracker once.
func descriptionRules(t *testing.T, fake *fakeTracker, tool, opening string, wants ...string) {
	t.Helper()
	cs, _ := connect(t, fake)
	d := listedTool(t, cs, tool).Description

	if len(d) >= 4000 {
		t.Errorf("description is %d characters, want under 4000", len(d))
	}
	if !strings.HasPrefix(d, opening) {
		t.Errorf("description does not start with what the tool does: %q", d)
	}
	body, example, ok := strings.Cut(d, "\nExample: ")
	if !ok {
		t.Fatalf("description does not end with an example call: %q", d)
	}
	if n := strings.Count(body, ". ") + 1; n < 4 || !strings.HasSuffix(body, ".") {
		t.Errorf("description body has %d sentences, want at least 4 ending in a full stop: %q", n, body)
	}
	for _, want := range wants {
		if !strings.Contains(strings.ToLower(body), want) {
			t.Errorf("description does not say %q", want)
		}
	}

	// One example, a call the tool accepts.
	if strings.Contains(example, "\nExample: ") {
		t.Fatalf("description has more than one example: %q", example)
	}
	var args map[string]any
	if err := json.Unmarshal([]byte(example), &args); err != nil {
		t.Fatalf("the example is not a JSON object: %v: %q", err, example)
	}
	mcptest.Answer(t, callTool(t, cs, tool, args))
	if fake.calls != 1 {
		t.Errorf("the example asked the tracker %d times, want 1", fake.calls)
	}
}

// TestDescriptionNamesWhatLeavesThePC checks that a tool returning the
// commander's name or a ship's name and ident says in its description that
// they leave the PC. The ident the game gives is made from the commander's
// name, so it is named too, though the player may not have chosen it.
func TestDescriptionNamesWhatLeavesThePC(t *testing.T) {
	t.Run("commander_status", func(t *testing.T) {
		cs, _ := connect(t, &fakeTracker{view: knownView()})
		d := strings.ToLower(listedStatusTool(t, cs).Description)
		for _, want := range []string{"the commander's name", "the ship's name and ident", "leave the pc"} {
			if !strings.Contains(d, want) {
				t.Errorf("description does not say %q", want)
			}
		}
	})
	t.Run("ship_loadout", func(t *testing.T) {
		cs, _ := connect(t, &fakeTracker{loadout: loadoutView()})
		d := strings.ToLower(listedTool(t, cs, shipLoadout).Description)
		for _, want := range []string{"the ship's name and ident", "leave the pc"} {
			if !strings.Contains(d, want) {
				t.Errorf("description does not say %q", want)
			}
		}
	})
	t.Run("engineering_plan", func(t *testing.T) {
		cs, _ := connect(t, &fakeTracker{inputs: planInputsView()})
		d := strings.ToLower(listedTool(t, cs, engineeringPlan).Description)
		for _, want := range []string{"with ship_id it plans for that ship", "the ship's name and ident then leave the pc"} {
			if !strings.Contains(d, want) {
				t.Errorf("description does not say %q", want)
			}
		}
	})
	t.Run("stored_ships", storedShipsNamesWhatLeavesThePC)
}

// TestLargestAnswerFitsBudget checks that the largest answer a state tool
// can give fits the result budget.
func TestLargestAnswerFitsBudget(t *testing.T) {
	t.Run("commander_status", func(t *testing.T) {
		// Every name is 60 characters, longer than any in the game, every
		// part is present, and every warning is given.
		long := strings.Repeat("W", 60)
		v := knownView()
		v.Commander = long
		v.Place = commander.Place{
			Known: commander.KnownYes, System: long, SeenAt: seenAt,
			Body: long, Station: long, StationType: long, Docked: true, Landed: true, OnFoot: true,
		}
		v.Ship = commander.ShipIdentity{
			Known: commander.KnownYes, TypeCode: long, TypeName: long,
			ID: commander.Some(commander.ShipID(1<<63 + 12345)), Name: commander.Some(long), Ident: commander.Some(long),
		}
		v.Credits = commander.Credits{Known: commander.KnownYes, Amount: 1<<63 - 1, At: creditsAt, FromStatusFile: true}
		v.LegalState = commander.LegalState{Known: commander.KnownYes, Value: long, At: legalAt}
		v.LoginArriving = true
		for _, k := range warningKinds {
			v.Warnings = append(v.Warnings, commander.Warning{Kind: k.kind, Count: 999999999, File: commander.StatusSideFile})
		}
		text, got := answerOf(t, v)
		if got["commander"] != long || len(warningsOf(t, got)) != len(warningKinds) {
			t.Fatalf("answer is not the largest: %s", text)
		}
		t.Logf("largest answer: %d characters of a budget of %d", len(text), toolkit.ResultBudgetChars)
		if len(text) > toolkit.ResultBudgetChars {
			t.Errorf("largest answer is %d characters, over the budget of %d", len(text), toolkit.ResultBudgetChars)
		}
	})
	t.Run("ship_loadout", largestShipLoadout)
	t.Run("ship_loadout_detailed", largestShipLoadoutDetailed)
	t.Run("plotted_route", largestPlottedRoute)
	t.Run("materials", largestMaterials)
	t.Run("ship_cargo", largestShipCargo)
	t.Run("engineers", largestEngineers)
	t.Run("engineers_named", largestEngineersNamed)
	t.Run("engineering_plan", largestEngineeringPlan)
	t.Run("material_trade", largestMaterialTrade)
	t.Run("synthesis", largestSynthesis)
	t.Run("commander_ranks", largestCommanderRanks)
	t.Run("missions", largestMissions)
	t.Run("unclaimed_vouchers", largestUnclaimedVouchers)
	t.Run("fines_and_bounties", largestFinesAndBounties)
	t.Run("stored_ships", largestStoredShips)
	t.Run("stored_modules", largestStoredModules)
	t.Run("powerplay_status", largestPowerplayStatus)
	t.Run("current_system_politics", largestCurrentSystemPolitics)
	t.Run("current_system_signals", largestCurrentSystemSignals)
	t.Run("trade_log", largestTradeLog)
	t.Run("current_market", largestCurrentMarket)
	t.Run("exobiology_log", largestExobiologyLog)
	t.Run("career_statistics", largestCareerStatistics)
	t.Run("faction_reputation", largestFactionReputation)
}

// TestCommanderStatusIsReadOnlyAndLocal checks the tool's annotations and
// that it takes no argument.
func TestCommanderStatusIsReadOnlyAndLocal(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{view: knownView()})
	tool := listedStatusTool(t, cs)
	if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
		t.Errorf("annotations = %+v, want read-only", tool.Annotations)
	}
	if tool.Annotations == nil || tool.Annotations.OpenWorldHint == nil || *tool.Annotations.OpenWorldHint {
		t.Errorf("annotations = %+v, want open-world false: the tool calls no outside service", tool.Annotations)
	}
	b, err := json.Marshal(tool.InputSchema)
	if err != nil {
		t.Fatalf("marshal input schema: %v", err)
	}
	var schema struct {
		Type       string         `json:"type"`
		Properties map[string]any `json:"properties"`
	}
	if err := json.Unmarshal(b, &schema); err != nil {
		t.Fatalf("decode input schema: %v", err)
	}
	if schema.Type != "object" || len(schema.Properties) != 0 {
		t.Errorf("input schema = %s, want an object with no properties", b)
	}
}

func TestRegisterChecksItsArguments(t *testing.T) {
	s := mcp.NewServer(&mcp.Implementation{Name: "statetools-test", Version: "v0.0.0"}, nil)
	if err := statetools.Register(nil, &fakeTracker{}, journalDirFlag); err == nil {
		t.Error("Register accepted a nil server")
	}
	if err := statetools.Register(s, nil, journalDirFlag); err == nil {
		t.Error("Register accepted a nil tracker")
	}
	if err := statetools.Register(s, &fakeTracker{}, ""); err == nil {
		t.Error("Register accepted no flag name")
	}
}
