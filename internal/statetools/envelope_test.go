package statetools_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// TestEnvelope checks the envelope every state answer holds: each property,
// and that not_known and warnings are lists even when they are empty.
func TestEnvelope(t *testing.T) {
	t.Run("all_known", func(t *testing.T) {
		text, got := answerOf(t, knownView())
		for _, k := range envelopeKeys {
			if _, ok := got[k]; !ok {
				t.Errorf("answer has no %s: %s", k, text)
			}
		}
		if got["as_of"] != asOf.Format(time.RFC3339) {
			t.Errorf("as_of = %v, want %s", got["as_of"], asOf.Format(time.RFC3339))
		}
		if got["age_seconds"] != 90.0 {
			t.Errorf("age_seconds = %v, want 90", got["age_seconds"])
		}
		if got["game_state"] != "open" {
			t.Errorf("game_state = %v, want open", got["game_state"])
		}
		if got["login_in_progress"] != false {
			t.Errorf("login_in_progress = %v, want false", got["login_in_progress"])
		}
		ds, _ := got["data_source"].(string)
		if !strings.Contains(ds, "journal files on this PC") || !strings.Contains(ds, "Nothing is sent") {
			t.Errorf("data_source = %q, want the game's journal files on this PC, and that nothing is sent", ds)
		}
		// Empty, and still lists: [] in the text, never null or absent.
		if parts := notKnownEntries(t, got); len(parts) != 0 {
			t.Errorf("not_known = %v, want empty", parts)
		}
		if ws := warningsOf(t, got); len(ws) != 0 {
			t.Errorf("warnings = %v, want empty", ws)
		}
		for _, want := range []string{`"not_known":[]`, `"warnings":[]`} {
			if !strings.Contains(text, want) {
				t.Errorf("answer text does not hold %s: %s", want, text)
			}
		}
	})

	t.Run("nothing_known", func(t *testing.T) {
		text, got := answerOf(t, unknownView(commander.NotInJournals))
		// No line was read: no as_of, and no age of it.
		for _, k := range []string{"as_of", "age_seconds"} {
			if _, ok := got[k]; ok {
				t.Errorf("answer has %s with no line read: %s", k, text)
			}
		}
		if got["game_state"] != "starting" {
			t.Errorf("game_state = %v, want starting", got["game_state"])
		}
		want := []string{"commander", "place", "ship", "credits", "legal_state"}
		if parts := notKnownParts(t, got); !slices.Equal(parts, want) {
			t.Errorf("not_known parts = %v, want %v", parts, want)
		}
		for _, e := range notKnownEntries(t, got) {
			if why, _ := e["why"].(string); why == "" {
				t.Errorf("not_known entry %v says no why", e)
			}
		}
		if ws := warningsOf(t, got); len(ws) != 0 {
			t.Errorf("warnings = %v, want empty", ws)
		}
		// Only the envelope: every part of the tool's own is left out.
		for k := range got {
			if !slices.Contains(envelopeKeys, k) {
				t.Errorf("answer has %s, which is not known: %s", k, text)
			}
		}
	})

	t.Run("login_arriving", func(t *testing.T) {
		v := knownView()
		v.LoginArriving = true
		v.Warnings = []commander.Warning{{Kind: commander.WarnLoginArriving}}
		// The place comes about a minute into a login.
		v.Place = commander.Place{Known: commander.NotWrittenYet}
		_, got := answerOf(t, v)
		if got["login_in_progress"] != true {
			t.Errorf("login_in_progress = %v, want true", got["login_in_progress"])
		}
		ws := warningsOf(t, got)
		if len(ws) != 1 || !strings.HasPrefix(ws[0], "A login is still arriving") {
			t.Errorf("warnings = %q, want the one that says a login is still arriving", ws)
		}
		place := notKnownEntry(t, got, "place")
		if place["why"] != "The game has not written it yet." {
			t.Errorf("place's why = %v, want that the game has not written it yet", place["why"])
		}
		if how, _ := place["how_to_get_it"].(string); !strings.Contains(how, "about a minute into a login") {
			t.Errorf("place's how_to_get_it = %q, want to ask again a minute into the login", how)
		}
		// What arrived earlier is still served.
		if got["commander"] != "Test Pilot" || got["credits"] != 1234567.0 {
			t.Errorf("commander %v and credits %v, want the earlier values served", got["commander"], got["credits"])
		}
	})

	t.Run("age_floor", func(t *testing.T) {
		// A line's timestamp can be up to a second ahead of the PC's clock.
		v := knownView()
		v.AsOf = fixedNow.Add(time.Second)
		_, got := answerOf(t, v)
		if got["age_seconds"] != 0.0 {
			t.Errorf("age_seconds = %v for a line a second ahead of the clock, want 0", got["age_seconds"])
		}
		if got["as_of"] != v.AsOf.Format(time.RFC3339) {
			t.Errorf("as_of = %v, want %s", got["as_of"], v.AsOf.Format(time.RFC3339))
		}
	})

	t.Run("game_states", func(t *testing.T) {
		for g, want := range map[commander.GameState]string{
			commander.GameIsClosed:   "closed",
			commander.GameIsStarting: "starting",
			commander.GameIsOpen:     "open",
		} {
			v := knownView()
			v.Game = g
			if _, got := answerOf(t, v); got["game_state"] != want {
				t.Errorf("game_state for %v = %v, want %s", g, got["game_state"], want)
			}
		}
	})

	t.Run("as_of_in_utc", func(t *testing.T) {
		v := knownView()
		v.AsOf = asOf.In(time.FixedZone("UTC+2", 2*60*60))
		if _, got := answerOf(t, v); got["as_of"] != asOf.Format(time.RFC3339) {
			t.Errorf("as_of = %v, want %s in UTC", got["as_of"], asOf.Format(time.RFC3339))
		}
	})
}

// namedKind is a warning kind and the name of its subtest.
type namedKind struct {
	name string
	kind commander.WarningKind
}

// warningKinds lists every warning kind with its subtest name. It is
// complete: TestWarningWording fails on a kind commander defines that it
// does not list.
var warningKinds = []namedKind{
	{"lines_dropped", commander.WarnLinesDropped},
	{"files_unreadable", commander.WarnFilesUnreadable},
	{"login_arriving", commander.WarnLoginArriving},
	{"side_file_not_ready", commander.WarnSideFileNotReady},
	{"side_file_of_another_commander", commander.WarnSideFileOfAnotherCommander},
	{"figures_older_than_modules", commander.WarnFiguresOlderThanModules},
	{"power_draw_stale", commander.WarnPowerDrawStale},
	{"module_not_in_table", commander.WarnModuleNotInTable},
	{"route_plotted_elsewhere", commander.WarnRoutePlottedElsewhere},
	{"material_not_in_table", commander.WarnMaterialNotInTable},
	{"material_unsure", commander.WarnMaterialUnsure},
	{"cargo_file_of_the_srv", commander.WarnCargoFileOfTheSRV},
	{"engineer_not_in_table", commander.WarnEngineerNotInTable},
	{"engineer_stage_unknown", commander.WarnEngineerStageUnknown},
	{"engineer_unsure", commander.WarnEngineerUnsure},
	{"offer_unsure", commander.WarnOfferUnsure},
	{"blueprint_not_in_table", commander.WarnBlueprintNotInTable},
	{"rank_not_in_table", commander.WarnRankNotInTable},
	{"mission_without_details", commander.WarnMissionWithoutDetails},
	{"redemptions_naming_no_faction", commander.WarnRedemptionsNamingNoFaction},
	{"station_not_named", commander.WarnStationNotNamed},
	{"stored_engineering_not_known", commander.WarnStoredEngineeringNotKnown},
	{"legal_state_not_listed", commander.WarnLegalStateNotListed},
	{"rank_reward_not_counted", commander.WarnRankRewardNotCounted},
	{"game_newer_than_checked", commander.WarnGameNewerThanChecked},
	{"side_file_unusable", commander.WarnSideFileUnusable},
	{"signal_type_not_listed", commander.WarnSignalTypeNotListed},
	{"crime_lines_not_read", commander.WarnCrimeLinesNotRead},
	{"payments_matching_nothing", commander.WarnPaymentsMatchingNothing},
	{"deaths_not_followed", commander.WarnDeathsNotFollowed},
	{"credits_from_login", commander.WarnCreditsFromLogin},
}

// TestWarningWording checks the sentence of each kind of warning, as the
// model reads it in an answer.
func TestWarningWording(t *testing.T) {
	// Every kind commander defines has a String other than its fallback.
	for k := commander.WarningKind(1); !strings.HasPrefix(k.String(), "unknown"); k++ {
		if !slices.ContainsFunc(warningKinds, func(w namedKind) bool { return w.kind == k }) {
			t.Errorf("warning kind %v has no case here", k)
		}
	}

	cases := map[string][]struct {
		w    commander.Warning
		want string
	}{
		"lines_dropped": {
			{commander.Warning{Kind: commander.WarnLinesDropped, Count: 1},
				"1 line of the journal files could not be read and was skipped, so the answer may miss what it said."},
			{commander.Warning{Kind: commander.WarnLinesDropped, Count: 3},
				"3 lines of the journal files could not be read and were skipped, so the answer may miss what they said."},
		},
		"files_unreadable": {
			{commander.Warning{Kind: commander.WarnFilesUnreadable, Count: 1},
				"1 journal file could not be opened and was skipped, so the answer may miss what it holds."},
			{commander.Warning{Kind: commander.WarnFilesUnreadable, Count: 2},
				"2 journal files could not be opened and were skipped, so the answer may miss what they hold."},
		},
		"login_arriving": {
			{commander.Warning{Kind: commander.WarnLoginArriving},
				"A login is still arriving: the game writes a login's lines over up to a minute, so parts of this answer may be from before it. Ask again in a minute."},
		},
		"side_file_not_ready": {
			{commander.Warning{Kind: commander.WarnSideFileNotReady, File: commander.StatusSideFile},
				"The game's Status.json file was being rewritten by the game and could not be read, so what it supplies is from the journal, or not known. Ask again in a moment."},
		},
		"side_file_unusable": {
			{commander.Warning{Kind: commander.WarnSideFileUnusable, File: commander.StatusSideFile},
				"The game's Status.json file is complete, and this version of the server cannot read it: it lacks something the server requires, or holds a value of a kind the server does not expect. What the file supplies is from the journal, or not known. Asking again will not change that until the game writes the file again; if it stays so, the server must be updated to read it."},
			{commander.Warning{Kind: commander.WarnSideFileUnusable, File: commander.ModulePowerSideFile},
				"The game's ModulesInfo.json file is complete, and this version of the server cannot read it: it lacks something the server requires, or holds a value of a kind the server does not expect. What the file supplies is from the journal, or not known. Asking again will not change that until the game writes the file again; if it stays so, the server must be updated to read it."},
			{commander.Warning{Kind: commander.WarnSideFileUnusable, File: commander.RouteSideFile},
				"The game's NavRoute.json file is complete, and this version of the server cannot read it: it lacks something the server requires, or holds a value of a kind the server does not expect. What the file supplies is from the journal, or not known. Asking again will not change that until the game writes the file again; if it stays so, the server must be updated to read it."},
			{commander.Warning{Kind: commander.WarnSideFileUnusable, File: commander.CargoSideFile},
				"The game's Cargo.json file is complete, and this version of the server cannot read it: it lacks something the server requires, or holds a value of a kind the server does not expect. What the file supplies is from the journal, or not known. Asking again will not change that until the game writes the file again; if it stays so, the server must be updated to read it."},
		},
		"side_file_of_another_commander": {
			{commander.Warning{Kind: commander.WarnSideFileOfAnotherCommander, File: commander.StatusSideFile},
				"The game's Status.json file was written while another commander was playing, so it was not used."},
			{commander.Warning{Kind: commander.WarnSideFileOfAnotherCommander, File: commander.ModulePowerSideFile},
				"The game's ModulesInfo.json file was written while another commander was playing, so it was not used."},
			{commander.Warning{Kind: commander.WarnSideFileOfAnotherCommander, File: commander.RouteSideFile},
				"The game's NavRoute.json file was written while another commander was playing, so it was not used."},
			{commander.Warning{Kind: commander.WarnSideFileOfAnotherCommander, File: commander.CargoSideFile},
				"The game's Cargo.json file was written while another commander was playing, so it was not used."},
		},
		"figures_older_than_modules": {
			{commander.Warning{Kind: commander.WarnFiguresOlderThanModules},
				"A module changed after the game last wrote this ship's loadout, so the jump range, masses, capacities and rebuy cost are the game's figures from before that change, until its next loadout writes them again. The game writes the ship's next loadout when the player leaves outfitting, boards the ship or logs in aboard it."},
		},
		"power_draw_stale": {
			{commander.Warning{Kind: commander.WarnPowerDrawStale},
				"The power draw may be out of date: a module changed, or the player left the ship for another and came back, after the game last wrote its power figures, or the journals read do not show the player's ship at that time, and then cannot show what changed since or which ship the figures are of. Open the right-hand modules panel aboard the ship, not in the SRV: the game writes ModulesInfo.json when the panel is opened and a figure has changed."},
		},
		"module_not_in_table": {
			{commander.Warning{Kind: commander.WarnModuleNotInTable, Count: 1},
				"1 module has a code the server's tables do not know, so it is shown by its code alone."},
			{commander.Warning{Kind: commander.WarnModuleNotInTable, Count: 2},
				"2 modules have a code the server's tables do not know, so they are shown by their code alone."},
		},
		"route_plotted_elsewhere": {
			{commander.Warning{Kind: commander.WarnRoutePlottedElsewhere},
				"The player's system is not on this route: it was plotted from another system, so no jumps left are given and the stops listed are the whole route. The game writes NavRoute.json when the player plots a route in the galaxy map."},
		},
		"material_not_in_table": {
			{commander.Warning{Kind: commander.WarnMaterialNotInTable, Count: 1},
				"1 material has a symbol the server's materials table does not know, so it is shown by its symbol alone, with no cap."},
			{commander.Warning{Kind: commander.WarnMaterialNotInTable, Count: 2},
				"2 materials have a symbol the server's materials table does not know, so they are shown by their symbol alone, with no cap."},
		},
		"cargo_file_of_the_srv": {
			{commander.Warning{Kind: commander.WarnCargoFileOfTheSRV},
				"The game's Cargo.json file lists the SRV's hold, not the ship's, so it was not used: the ship's cargo is the last a journal line listed, which may be older. Open the inventory panel aboard the ship, or change the ship's cargo: the game then writes Cargo.json."},
		},
		"engineer_not_in_table": {
			{commander.Warning{Kind: commander.WarnEngineerNotInTable, Count: 1},
				"1 engineer has an id the server's engineers table does not know, so it is shown by the name the journal gives, with nothing from the table."},
			{commander.Warning{Kind: commander.WarnEngineerNotInTable, Count: 2},
				"2 engineers have an id the server's engineers table does not know, so they are shown by the name the journal gives, with nothing from the table."},
		},
		"engineer_stage_unknown": {
			{commander.Warning{Kind: commander.WarnEngineerStageUnknown, Count: 1},
				"1 engineer has a stage of progress the server does not know, so it is shown with the game's own word for it."},
			{commander.Warning{Kind: commander.WarnEngineerStageUnknown, Count: 3},
				"3 engineers have a stage of progress the server does not know, so they are shown with the game's own word for it."},
		},
		"engineer_unsure": {
			{commander.Warning{Kind: commander.WarnEngineerUnsure, Engineer: 300010, Reason: "Made up."},
				"The server's engineers table marks Bill Turner as in doubt. Made up."},
			{commander.Warning{Kind: commander.WarnEngineerUnsure, Engineer: 999999, Reason: "Made up."},
				"The server's engineers table marks the engineer of id 999999 as in doubt. Made up."},
		},
		"offer_unsure": {
			{commander.Warning{Kind: commander.WarnOfferUnsure, Engineer: 300010, Group: "manifest_scanner", Reason: "Made up."},
				"The server's table of who works on what marks the highest grade Bill Turner offers on the Manifest Scanner as in doubt. Made up."},
			{commander.Warning{Kind: commander.WarnOfferUnsure, Engineer: 999999, Group: "made_up_group", Reason: "Made up."},
				"The server's table of who works on what marks the highest grade the engineer of id 999999 offers on the made_up_group as in doubt. Made up."},
		},
		"blueprint_not_in_table": {
			{commander.Warning{Kind: commander.WarnBlueprintNotInTable, Count: 1},
				"1 module has a blueprint the server's blueprints table does not know, so it is shown by the journal's name alone, with no blueprint_name."},
			{commander.Warning{Kind: commander.WarnBlueprintNotInTable, Count: 2},
				"2 modules have a blueprint the server's blueprints table does not know, so they are shown by the journal's name alone, with no blueprint_name."},
		},
		"rank_not_in_table": {
			{commander.Warning{Kind: commander.WarnRankNotInTable, Count: 1},
				"1 rank number is not in the rank names table, so it has no name."},
			{commander.Warning{Kind: commander.WarnRankNotInTable, Count: 2},
				"2 rank numbers are not in the rank names table, so they have no name."},
		},
		"mission_without_details": {
			{commander.Warning{Kind: commander.WarnMissionWithoutDetails, Count: 1},
				"1 mission is shown with name, status and expiry alone: its acceptance is in no journal read."},
			{commander.Warning{Kind: commander.WarnMissionWithoutDetails, Count: 2},
				"2 missions are shown with name, status and expiry alone: their acceptance is in no journal read."},
		},
		"redemptions_naming_no_faction": {
			{commander.Warning{Kind: commander.WarnRedemptionsNamingNoFaction, Count: 1},
				"1 redemption part named no faction: the estimates may still hold vouchers it paid."},
			{commander.Warning{Kind: commander.WarnRedemptionsNamingNoFaction, Count: 4},
				"4 redemption parts named no faction: the estimates may still hold vouchers they paid."},
		},
		"station_not_named": {
			{commander.Warning{Kind: commander.WarnStationNotNamed, Count: 1},
				"1 stored item is at a station no journal read names, so only its system is given."},
			{commander.Warning{Kind: commander.WarnStationNotNamed, Count: 3},
				"3 stored items are at a station no journal read names, so only their system is given."},
		},
		"stored_engineering_not_known": {
			{commander.Warning{Kind: commander.WarnStoredEngineeringNotKnown, Count: 1},
				"1 stored module has engineering that is not known; the game's next list of stored modules gives it. The game writes its list of stored modules when the player opens outfitting at any station."},
			{commander.Warning{Kind: commander.WarnStoredEngineeringNotKnown, Count: 2},
				"2 stored modules have engineering that is not known; the game's next list of stored modules gives it. The game writes its list of stored modules when the player opens outfitting at any station."},
		},
		"legal_state_not_listed": {
			{commander.Warning{Kind: commander.WarnLegalStateNotListed},
				"legal_state holds a word that is not on the server's list, and it is passed on as the game wrote it."},
		},
		"rank_reward_not_counted": {
			// It ends with the action of the materials' part, and holds no
			// count and no value.
			{commander.Warning{Kind: commander.WarnRankRewardNotCounted},
				"The player's Powerplay rank changed after the game last listed the materials, and the game writes no journal line for the materials of a rank reward, so one claimed since then is not in these counts. The game writes the full list of materials at each login: going to the main menu and back into the game is a login."},
			{commander.Warning{Kind: commander.WarnRankRewardNotCounted, Count: 7, Symbol: "M-symbol", Reason: "M-reason"},
				"The player's Powerplay rank changed after the game last listed the materials, and the game writes no journal line for the materials of a rank reward, so one claimed since then is not in these counts. The game writes the full list of materials at each login: going to the main menu and back into the game is a login."},
		},
		"game_newer_than_checked": {
			// It names the checked version from gamedata's constant, ends
			// with no action, and holds no value.
			{commander.Warning{Kind: commander.WarnGameNewerThanChecked},
				"The game has been updated since this server was last checked against it, at game version " + gamedata.CheckedGameVersion +
					", so what the server knows of engineers, blueprints, modules and the game's rules may no longer match the game. " +
					"What this answer read from the journal is as the game wrote it."},
			{commander.Warning{Kind: commander.WarnGameNewerThanChecked, Count: 7, Symbol: "M-symbol", Reason: "M-reason"},
				"The game has been updated since this server was last checked against it, at game version " + gamedata.CheckedGameVersion +
					", so what the server knows of engineers, blueprints, modules and the game's rules may no longer match the game. " +
					"What this answer read from the journal is as the game wrote it."},
		},
		"signal_type_not_listed": {
			// It holds no word and names no action.
			{commander.Warning{Kind: commander.WarnSignalTypeNotListed, Count: 1},
				"1 signal row of this answer is of a type that is not on the server's list, so it is shown by the game's word for its type, with no name."},
			{commander.Warning{Kind: commander.WarnSignalTypeNotListed, Count: 2},
				"2 signal rows of this answer are of a type that is not on the server's list, so each is shown by the game's word for its type, with no name."},
		},
		"crime_lines_not_read": {
			// The three kinds of fines_and_bounties name no action.
			{commander.Warning{Kind: commander.WarnCrimeLinesNotRead, Count: 1},
				"1 crime line gave nothing this server reads: neither a faction with a fine or a bounty above zero, nor an entry of a list of jurisdictions. Nothing of such a line is in this answer."},
			{commander.Warning{Kind: commander.WarnCrimeLinesNotRead, Count: 3},
				"3 crime lines gave nothing this server reads: neither a faction with a fine or a bounty above zero, nor an entry of a list of jurisdictions. Nothing of such a line is in this answer."},
		},
		"payments_matching_nothing": {
			{commander.Warning{Kind: commander.WarnPaymentsMatchingNothing, Count: 1},
				"1 payment line cleared no row: the estimate did not hold what such a line paid, holds it under another name, or the line named no faction and did not say it paid all."},
			{commander.Warning{Kind: commander.WarnPaymentsMatchingNothing, Count: 3},
				"3 payment lines cleared no row: the estimate did not hold what such a line paid, holds it under another name, or the line named no faction and did not say it paid all."},
		},
		"deaths_not_followed": {
			{commander.Warning{Kind: commander.WarnDeathsNotFollowed, Count: 1},
				"1 death came after the earliest crime line of the rows and records, and the server does not follow what a death clears: what is shown may be paid already."},
			{commander.Warning{Kind: commander.WarnDeathsNotFollowed, Count: 3},
				"3 deaths came after the earliest crime line of the rows and records, and the server does not follow what a death clears: what is shown may be paid already."},
		},
		"credits_from_login": {
			// It ends with the credits' action, as every warning that a part
			// may be out of date does.
			{commander.Warning{Kind: commander.WarnCreditsFromLogin, Count: 7},
				"The credits are the balance the game wrote at the last login, at credits_as_of, and the server does not add the purchases, sales, rewards or costs the journal shows since, so the credits may be out of date. The game writes them at each login."},
		},
		"material_unsure": {
			{commander.Warning{Kind: commander.WarnMaterialUnsure, Symbol: "tg_abrasion02", Reason: "The sources disagree on its grade."},
				"The server's materials table marks Phasing Membrane Residue (tg_abrasion02) as in doubt, so no cap is given for it. The sources disagree on its grade."},
			{commander.Warning{Kind: commander.WarnMaterialUnsure, Symbol: "madeupmaterial", Reason: "Made up."},
				"The server's materials table marks madeupmaterial as in doubt, so no cap is given for it. Made up."},
		},
	}
	for _, k := range warningKinds {
		t.Run(k.name, func(t *testing.T) {
			cs := cases[k.name]
			if len(cs) == 0 {
				t.Fatalf("no case for %s", k.name)
			}
			for _, c := range cs {
				if c.w.Kind != k.kind {
					t.Fatalf("case %v is not of kind %v", c.w, k.kind)
				}
				v := knownView()
				v.Warnings = []commander.Warning{c.w}
				_, got := answerOf(t, v)
				if ws := warningsOf(t, got); len(ws) != 1 || ws[0] != c.want {
					t.Errorf("warnings = %q\nwant      [%q]", ws, c.want)
				}
			}
		})
	}

	// The three warnings a market file can give, each naming Market.json.
	for name, c := range map[string]struct {
		w    commander.Warning
		want string
	}{
		"market_file_not_ready": {commander.Warning{Kind: commander.WarnSideFileNotReady, File: commander.MarketSideFile},
			"The game's Market.json file was being rewritten by the game and could not be read, so what it supplies is from the journal, or not known. Ask again in a moment."},
		"market_file_unusable": {commander.Warning{Kind: commander.WarnSideFileUnusable, File: commander.MarketSideFile},
			"The game's Market.json file is complete, and this version of the server cannot read it: it lacks something the server requires, or holds a value of a kind the server does not expect. What the file supplies is from the journal, or not known. Asking again will not change that until the game writes the file again; if it stays so, the server must be updated to read it."},
		"market_file_of_another_commander": {commander.Warning{Kind: commander.WarnSideFileOfAnotherCommander, File: commander.MarketSideFile},
			"The game's Market.json file was written while another commander was playing, so it was not used."},
	} {
		t.Run(name, func(t *testing.T) {
			v := knownView()
			v.Warnings = []commander.Warning{c.w}
			_, got := answerOf(t, v)
			if ws := warningsOf(t, got); len(ws) != 1 || ws[0] != c.want {
				t.Errorf("warnings = %q\nwant      [%q]", ws, c.want)
			}
		})
	}

	t.Run("in_order", func(t *testing.T) {
		v := knownView()
		for _, k := range warningKinds {
			v.Warnings = append(v.Warnings, commander.Warning{Kind: k.kind, Count: 2, File: commander.StatusSideFile})
		}
		_, got := answerOf(t, v)
		if ws := warningsOf(t, got); len(ws) != len(warningKinds) {
			t.Errorf("answer has %d warnings, want %d, one for each: %q", len(ws), len(warningKinds), ws)
		}
	})

	t.Run("unworded", func(t *testing.T) {
		// A kind or a side file with no words still gives a sentence, and
		// names no figure it cannot explain.
		v := knownView()
		v.Warnings = []commander.Warning{
			{Kind: commander.WarningKind(1000), Count: 42},
			{Kind: commander.WarnSideFileNotReady, File: commander.SideFileKind(1000)},
		}
		_, got := answerOf(t, v)
		ws := warningsOf(t, got)
		if len(ws) != 2 {
			t.Fatalf("warnings = %q, want 2", ws)
		}
		for _, w := range ws {
			if w == "" || strings.Contains(w, "42") || strings.Contains(w, "1000") {
				t.Errorf("warning %q is empty or carries a figure it cannot explain", w)
			}
		}
		if !strings.HasPrefix(ws[1], "One of the game's side files") {
			t.Errorf("warning for an unnamed side file = %q", ws[1])
		}
	})
}

// TestCountsReachTheLogLine checks that a state call's one log line holds
// the view's read counts, as numbers, and nothing of the answer.
func TestCountsReachTheLogLine(t *testing.T) {
	v := knownView()
	v.Counts = commander.ReadCounts{Lines: 2204, Dropped: 3, FilesWalked: 2}
	cs, logs := connect(t, &fakeTracker{view: v})
	mcptest.Answer(t, callStatus(t, cs))

	recs := logs.ToolCalls(t)
	if len(recs) != 1 {
		t.Fatalf("got %d tool call log lines, want 1", len(recs))
	}
	counts, ok := recs[0]["counts"].(map[string]any)
	if !ok {
		t.Fatalf("log line has no counts group: %v", recs[0])
	}
	want := map[string]float64{"lines_read": 2204, "lines_dropped": 3, "files_walked": 2}
	if len(counts) != len(want) {
		t.Errorf("counts = %v, want %v", counts, want)
	}
	for k, n := range want {
		if counts[k] != n {
			t.Errorf("counts[%s] = %v, want %v", k, counts[k], n)
		}
	}
	line := fmt.Sprint(recs[0])
	for _, value := range []string{"Test Pilot", "Sol", "Example Wanderer", "EX-01", "1234567"} {
		if strings.Contains(line, value) {
			t.Errorf("the log line holds %q, a value of the answer: %s", value, line)
		}
	}
}

// envelopeText is what every state description says of the envelope, last
// before its example call.
const envelopeText = "In every answer, as_of is the time of the newest journal line the server has read, " +
	"and age_seconds how long ago that was. " +
	"Every call reads what the game has written since the call before, " +
	"so an as_of that has not moved between two calls means the game has written nothing in between. " +
	"Every answer lists in not_known each part it could not find, with why, instead of guessing. " +
	"A warning that a part may be out of date says what the player can do in the game to refresh it."

// envelopeStart is the first words of the envelope's text, which a
// description holds once.
const envelopeStart = "In every answer, as_of is the time of the newest journal line"

// stateTools are the state tools, every one Register adds.
var stateTools = []string{
	"commander_status", "ship_loadout", "plotted_route", "materials", "ship_cargo", "engineers", "engineering_plan",
	"material_trade", "synthesis", "missions", "commander_ranks", "unclaimed_vouchers", "fines_and_bounties", "stored_ships", "stored_modules",
	"powerplay_status", "current_system_politics", "current_system_signals", "trade_log",
	"current_market", "exobiology_log", "career_statistics", "faction_reputation",
}

// TestEveryStateDescriptionSharesTheEnvelopeSentence checks that each state
// tool's description ends, before its example, with the one text about the
// envelope, which says that a warning names how to refresh a part, and says
// it once.
func TestEveryStateDescriptionSharesTheEnvelopeSentence(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{})
	res, err := cs.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	var listed []string
	for _, tool := range res.Tools {
		listed = append(listed, tool.Name)
	}
	if !slices.Equal(slices.Sorted(slices.Values(listed)), slices.Sorted(slices.Values(stateTools))) {
		t.Fatalf("the state tools are %v, want %v", listed, stateTools)
	}
	for _, name := range stateTools {
		t.Run(name, func(t *testing.T) {
			d := listedTool(t, cs, name).Description
			body, _, ok := strings.Cut(d, "\nExample: ")
			if !ok {
				t.Fatalf("description has no example: %q", d)
			}
			if !strings.HasSuffix(body, " "+envelopeText) {
				t.Errorf("description does not end with the envelope's text before its example: %q", body)
			}
			if n := strings.Count(d, envelopeStart); n != 1 {
				t.Errorf("description says what as_of is %d times, want once", n)
			}
		})
	}
}

// TestEnvelopeSentenceSaysWhatAsOfIs checks that the one text about the
// envelope says what as_of and age_seconds are, that every call reads what
// the game has written since the call before, and what an as_of that has
// not moved means; that it keeps its words on not_known and on warnings;
// that no text of a state tool calls as_of the age of the answer; and that
// the schema texts of as_of and age_seconds say what they are.
func TestEnvelopeSentenceSaysWhatAsOfIs(t *testing.T) {
	t.Run("the_sentence", func(t *testing.T) {
		for _, words := range []string{
			"as_of is the time of the newest journal line the server has read", // what as_of is
			"age_seconds how long ago that was",                                // what age_seconds is
			"Every call reads what the game has written since the call before", // every call reads
			"an as_of that has not moved between two calls means the game has written nothing in between",
			"lists in not_known each part it could not find, with why, instead of guessing",
			"A warning that a part may be out of date says what the player can do in the game to refresh it",
		} {
			if !strings.Contains(envelopeText, words) {
				t.Errorf("the envelope's text does not say %q: %q", words, envelopeText)
			}
		}
	})
	cs, _ := connect(t, &fakeTracker{})
	for _, name := range stateTools {
		t.Run(name, func(t *testing.T) {
			tool := listedTool(t, cs, name)
			b, err := json.Marshal(tool)
			if err != nil {
				t.Fatalf("marshal tool: %v", err)
			}
			text := strings.ToLower(string(b))
			for _, words := range []string{"how old it is", "how old the answer is", "age of the answer is", "time of the answer"} {
				if strings.Contains(text, words) {
					t.Errorf("a text of %s says %q", name, words)
				}
			}
			asOf := schemaTextAt(t, tool.OutputSchema, "as_of")
			for _, words := range []string{"the newest journal line the server has read", "stays the same from call to call while the game writes nothing"} {
				if !strings.Contains(asOf, words) {
					t.Errorf("the text of as_of does not say %q: %q", words, asOf)
				}
			}
			age := schemaTextAt(t, tool.OutputSchema, "age_seconds")
			for _, words := range []string{"How long ago the line of as_of was written", "the age of that line, not of the answer"} {
				if !strings.Contains(age, words) {
					t.Errorf("the text of age_seconds does not say %q: %q", words, age)
				}
			}
		})
	}
}

// timePropertyWords holds, for each time property of a state answer that
// dates a part, a few words of what makes the game write it, by tool and
// path. The time of one event, such as accepted_at, is not a dated part.
var timePropertyWords = map[string]map[string]string{
	"commander_status": {"system_seen_at": "at each jump", "credits_as_of": "at each login"},
	"ship_loadout":     {"loadout_as_of": "leaves outfitting", "power.draw_as_of": "modules panel is opened"},
	"plotted_route":    {"plotted_at": "plots a route"},
	"materials":        {"list_as_of": "at every login"},
	"ship_cargo":       {"cargo_as_of": "inventory panel", "capacity_as_of": "leaves outfitting"},
	"engineers": {
		"progress_as_of": "at every login", "engineers[].status_as_of": "at each login",
		"engineers[].rank_progress_as_of": "last login",
	},
	"engineering_plan": {"holdings_as_of": "at every login", "loadout_as_of": "leaves outfitting"},
	"material_trade":   {"holdings_as_of": "at every login"},
	"synthesis":        {"holdings_as_of": "at every login"},
	"missions":         {"list_as_of": "at a login"},
	"commander_ranks": {
		"ranks_as_of": "at a login", "ranks[].progress_as_of": "promotion", "reputation_as_of": "at each login",
	},
	"unclaimed_vouchers": {},
	"fines_and_bounties": {},
	"stored_ships":       {"list_as_of": "at a shipyard", "ships[].rebuy_as_of": "leaves outfitting"},
	"stored_modules":     {"list_as_of": "in outfitting"},
	"powerplay_status": {
		"pledge_as_of": "joins or leaves a Power", "rank_as_of": "when it changes", "merits_as_of": "gains merits",
	},
	"current_system_politics": {"politics_as_of": "at a jump, at a login and after a death"},
	"current_system_signals":  {"signals_as_of": "just before the line of an arrival, of a login, of a discovery scan or of leaving supercruise"},
	"trade_log":               {},
	"current_market":          {"market_as_of": "opens a commodity market"},
	"exobiology_log":          {},
	"career_statistics":       {"statistics_as_of": "at each login"},
	"faction_reputation":      {"faction_records[].seen_at": "at a jump, at a login and after a death"},
}

// eventTimes are the time properties that each give the time of one event,
// not of a part the game writes again.
var eventTimes = []string{"accepted_at", "expires_at", "arrives_at", "modules_changed_at", "counts_from", "latest_crime_at", "written_at", "traded_at", "last_traded_at", "sold_at", "last_death_at"}

// TestEveryTimePropertySaysWhatWritesIt checks that the schema text of every
// time property of a state answer that dates a part says what makes the game
// write it, and that no such property is left out of timePropertyWords.
func TestEveryTimePropertySaysWhatWritesIt(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{})
	for _, name := range stateTools {
		t.Run(name, func(t *testing.T) {
			b, err := json.Marshal(listedTool(t, cs, name).OutputSchema)
			if err != nil {
				t.Fatalf("marshal schema: %v", err)
			}
			var schema map[string]any
			if err := json.Unmarshal(b, &schema); err != nil {
				t.Fatalf("decode schema: %v", err)
			}
			texts := map[string]string{}
			timeProperties(schema, "", texts)
			want := timePropertyWords[name]
			for path, text := range texts {
				words, ok := want[path]
				if !ok {
					t.Errorf("%s is a time property this test has no words for: %q", path, text)
					continue
				}
				if !strings.Contains(text, words) {
					t.Errorf("the text of %s does not say %q: %q", path, words, text)
				}
			}
			for path := range want {
				if _, ok := texts[path]; !ok {
					t.Errorf("the schema has no time property %s", path)
				}
			}
		})
	}
}

// timeProperties adds to out the schema text of every property under s, by
// its path, that is a text whose name ends in _as_of or _at and that is not
// the time of one event. The envelope's as_of is the time of the newest line
// read, not of a part.
func timeProperties(s map[string]any, path string, out map[string]string) {
	if items, ok := s["items"].(map[string]any); ok {
		timeProperties(items, path+"[]", out)
	}
	props, _ := s["properties"].(map[string]any)
	for name, v := range props {
		p, _ := v.(map[string]any)
		full := name
		if path != "" {
			full = path + "." + name
		}
		timeLike := strings.HasSuffix(name, "_as_of") || strings.HasSuffix(name, "_at")
		if timeLike && p["type"] == "string" && !slices.Contains(eventTimes, name) {
			text, _ := p["description"].(string)
			out[full] = text
		}
		timeProperties(p, full, out)
	}
}
