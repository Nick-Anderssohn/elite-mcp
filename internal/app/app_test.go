package app

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Nick-Anderssohn/elite-mcp/internal/buildinfo"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// maxInstructionsChars is one more than the most characters the server
// instructions may have: every check is n >= maxInstructionsChars, so the
// text stays at most 4,089 characters. Claude Code cuts instructions at
// 4,096 characters, and each new tool is named in them.
const maxInstructionsChars = 4_090

func TestServerIdentity(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		cs := mcptest.Connect(t, newServer(t), p)
		info := cs.InitializeResult().ServerInfo
		if info == nil {
			t.Fatal("the server sent no server info")
		}
		if info.Name != buildinfo.Name || info.Version != buildinfo.Version {
			t.Errorf("server info = %q %q, want %q %q", info.Name, info.Version, buildinfo.Name, buildinfo.Version)
		}
	})
}

func TestInstructionsAreSent(t *testing.T) {
	if instructions == "" {
		t.Fatal("the instructions text is empty")
	}
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		cs := mcptest.Connect(t, newServer(t), p)
		if got := cs.InitializeResult().Instructions; got != instructions {
			t.Errorf("instructions = %q, want %q", got, instructions)
		}
	})
}

// TestInstructionsRules checks the server instructions against the rules
// they are written to: key words first, under the length limit, and each
// thing a model must know before it calls a tool. They say where a search
// starts: from the system the user names, or else from the system the
// player is in. They no longer tell the model to find or ask for a system
// first, or say the server does not know where the player is.
func TestInstructionsRules(t *testing.T) {
	if n := utf8.RuneCountInString(instructions); n >= maxInstructionsChars {
		t.Errorf("the instructions have %d characters, want under %d", n, maxInstructionsChars)
	}
	if !strings.HasPrefix(instructions, "Elite Dangerous") {
		t.Errorf("the instructions do not start with their key words, Elite Dangerous: %q", instructions)
	}
	for _, want := range []string{
		"finds stations",           // what the server is for
		"Spansh",                   // where the search data comes from
		"reported by players",      // who reports it
		"hours or days old",        // how old it can be
		"journal files on this PC", // where the player's state comes from
		"every answer says how old it is",
		"A search starts from the system the user names",                 // where a search starts
		"when none is named, it starts from the system the player is in", // and when none is named
		"the answer says so",
	} {
		if !strings.Contains(instructions, want) {
			t.Errorf("the instructions lack %q: %q", want, instructions)
		}
	}
	for _, unwanted := range []string{
		"Every search needs a reference system",
		"does not start from the player's position by itself",
		"for the system the player is in, or ask for it",
		"ask for it rather than guessing",
		"must be named",
		"does not know where the player is",
		"does not yet know where the player is",
		"does not know where you are",
	} {
		if strings.Contains(instructions, unwanted) {
			t.Errorf("the instructions say %q, which is no longer true: %q", unwanted, instructions)
		}
	}
}

// TestInstructionsSayToPassOnARefresh checks that the server instructions
// tell the model to pass on to the user what a state answer says refreshes a
// value the question needs, in the sentence about the player's state, and
// that they stay under the length limit.
func TestInstructionsSayToPassOnARefresh(t *testing.T) {
	if n := utf8.RuneCountInString(instructions); n >= maxInstructionsChars {
		t.Errorf("the instructions have %d characters, want under %d", n, maxInstructionsChars)
	}
	_, state, ok := strings.Cut(instructions, "That state is read from the game's own journal files on this PC")
	if !ok {
		t.Fatalf("the instructions have no sentence about the player's state: %q", instructions)
	}
	state, _, _ = strings.Cut(state, ". ")
	for _, want := range []string{"how to refresh a value", "the question needs", "tell the user"} {
		if !strings.Contains(state, want) {
			t.Errorf("the sentence about the player's state lacks %q: %q", want, state)
		}
	}
}

// factionSearchRuns are the two runs of words the instructions gained for
// the minor faction searches: the systems by a faction present, absent or
// in control, after the faction state, and every faction of one system,
// system_factions, before the sentence's full stop.
var factionSearchRuns = []string{
	", by a minor faction present, absent or in control",
	"; and every minor faction of one system",
}

// maxFactionSearchChars is the most characters the two runs of
// factionSearchRuns may add together.
const maxFactionSearchChars = 110

// TestInstructionsNameTheFactionSearches checks that the instructions name
// the minor faction searches in their two runs of words, each in its place
// in the sentence of the systems search, and that the two add at most
// maxFactionSearchChars characters together.
func TestInstructionsNameTheFactionSearches(t *testing.T) {
	const sentence = "and star systems by faction state, by a minor faction present, absent or in control, " +
		"allegiance, security level or Powerplay; and every minor faction of one system. "
	if n := strings.Count(instructions, sentence); n != 1 {
		t.Errorf("the instructions hold the sentence of the systems search %d times, want once: %q", n, instructions)
	}
	total := 0
	for _, run := range factionSearchRuns {
		if n := strings.Count(instructions, run); n != 1 {
			t.Errorf("the instructions hold %q %d times, want once", run, n)
		}
		total += utf8.RuneCountInString(run)
	}
	if total > maxFactionSearchChars {
		t.Errorf("the two runs have %d characters, want at most %d", total, maxFactionSearchChars)
	}
	if n := utf8.RuneCountInString(instructions); n >= maxInstructionsChars {
		t.Errorf("the instructions have %d characters, want under %d", n, maxInstructionsChars)
	}
}

// TestInstructionsNameEveryTool checks that the server instructions name
// the kind of question each tool answers, and that every tool the server
// offers is in that list, so a new tool cannot be added without its words.
func TestInstructionsNameEveryTool(t *testing.T) {
	words := map[string][]string{
		"find_stations":          {"finds stations", "government or prohibited commodity"},
		"find_commodity_markets": {"commodity markets", "buy or sell"},
		"station_market":         {"one named station's market", "the goods it prohibits"},
		"find_ships_and_modules": {"ships and modules"},
		"find_bodies":            {"planets, moons and stars"},
		"find_systems":           {"star systems", "faction state", "minor faction present, absent or in control", "allegiance", "security level", "Powerplay"},
		"find_stars":             {"stars by kind", "scoop fuel", "main star"},
		"system_distance":        {"distance between two systems", "least number of jumps"},
		"system_factions":        {"every minor faction of one system"},
		"commander_status":       {"commander_status", "where the player is right now", "what ship they are flying", "how many credits"},
		"ship_loadout":           {"ship_loadout", "what is fitted to that ship", "engineering", "jump range", "power its modules draw"},
		"plotted_route":          {"plotted_route", "how many jumps are left", "route plotted in the galaxy map", "scoop fuel"},
		"materials":              {"materials", "raw, manufactured and encoded material the player holds", "its cap and the room left"},
		"ship_cargo":             {"ship_cargo", "cargo hold", "how much room is left", "stolen", "legal state"},
		"current_market":         {"current_market", "last commodity market opened"},
		"engineers":              {"engineers", "unlocked", "at what rank", "how to unlock them", "which kinds of module each works on"},
		"engineering_plan":       {"engineering_plan", "engineering plan", "rolls and materials", "experimental effect", "what the player holds and the shortfall"},
		"material_trade":         {"material_trade", "cheapest material trader trade", "from what the player holds", "trader's rates", "what an engineering plan needs"},
		"synthesis":              {"synthesis", "what the player can synthesise from the materials held", "how many times"},
		"missions":               {"missions", "the player's missions", "where each sends them", "which expires first"},
		"commander_ranks":        {"commander_ranks", "pilot ranks", "progress toward each next rank", "reputation with the superpowers"},
		"unclaimed_vouchers":     {"unclaimed_vouchers", "estimate", "unclaimed bounties and combat bonds", "by faction"},
		"stored_ships":           {"stored_ships", "ships in storage", "where each is"},
		"stored_modules":         {"stored_modules", "modules in storage", "by name, class and rating"},
		"powerplay_status":       {"powerplay_status", "the Power the player is pledged to", "Powerplay rank and merits", "the merits the next rank takes", "current weekly cycle"},
		"current_system_politics": {
			"current_system_politics", "politics of the system the player is in", "Powerplay state", "whether the player's Power controls it",
			"factions with their influence", "reputation with each",
		},
		"current_system_signals": {"current_system_signals", "the signals the game has listed in the system the player is in"},
		"fines_and_bounties":     {"fines_and_bounties", finesAndBountiesWords},
		"trade_log":              {"trade_log", "market purchases and sales", "profit", "smuggling prices"},
	}
	for tool, ws := range words {
		for _, w := range ws {
			if !strings.Contains(instructions, w) {
				t.Errorf("the instructions lack %q, for %s: %q", w, tool, instructions)
			}
		}
	}
	cs := mcptest.Connect(t, newServer(t), mcptest.Newest)
	for _, name := range toolNames(listTools(t, cs)) {
		if _, ok := words[name]; !ok {
			t.Errorf("the server offers %s, which this test does not know the words for", name)
		}
	}
}

// maxToolClauseChars is the most characters the clause of the instructions
// that names current_system_signals, or fines_and_bounties, may have,
// counted from the first letter of the tool's name up to the "; " or ". "
// that ends it.
const maxToolClauseChars = 120

// TestSignalsClauseOfTheInstructions checks the clause of the instructions
// that names current_system_signals: it comes after that of
// current_system_politics, starts with the tool's name, says what it lists,
// and is at most maxToolClauseChars long.
func TestSignalsClauseOfTheInstructions(t *testing.T) {
	const name = "current_system_signals"
	start := strings.Index(instructions, name+", ")
	if start < 0 {
		t.Fatalf("no clause of the instructions starts with %s: %q", name, instructions)
	}
	if politics := strings.Index(instructions, "current_system_politics, "); politics < 0 || politics > start {
		t.Errorf("the clause of %s does not come after that of current_system_politics: %q", name, instructions)
	}
	clause := instructions[start:]
	end := len(clause)
	for _, sep := range []string{"; ", ". "} {
		if i := strings.Index(clause, sep); i >= 0 && i < end {
			end = i
		}
	}
	clause = clause[:end]
	if want := "the signals the game has listed in the system the player is in"; !strings.Contains(clause, want) {
		t.Errorf("the clause lacks %q: %q", want, clause)
	}
	if n := utf8.RuneCountInString(clause); n > maxToolClauseChars {
		t.Errorf("the clause has %d characters, want at most %d: %q", n, maxToolClauseChars, clause)
	}
}

// finesAndBountiesWords are the words of the instructions that say what
// fines_and_bounties answers.
const finesAndBountiesWords = "the fines and bounties on the player as the journal recorded them, by faction or Power and system"

// TestInstructionsWordsForFinesAndBounties checks the clause of the
// instructions that names fines_and_bounties: it is among the state tools'
// clauses, after that of unclaimed_vouchers, the earnings it is not; it is the
// tool's name and its words; and it is at most maxToolClauseChars long,
// counted from the first letter of the tool's name up to the semicolon that
// ends it. The instructions stay under maxInstructionsChars.
func TestInstructionsWordsForFinesAndBounties(t *testing.T) {
	const name = "fines_and_bounties"
	start := strings.Index(instructions, name+", ")
	if start < 0 {
		t.Fatalf("no clause of the instructions starts with %s: %q", name, instructions)
	}
	if vouchers := strings.Index(instructions, "unclaimed_vouchers, "); vouchers < 0 || vouchers > start {
		t.Errorf("the clause of %s does not come after that of unclaimed_vouchers: %q", name, instructions)
	}
	clause, _, ended := strings.Cut(instructions[start:], ";")
	if !ended {
		t.Fatalf("no semicolon ends the clause of %s: %q", name, instructions[start:])
	}
	if want := name + ", " + finesAndBountiesWords; clause != want {
		t.Errorf("the clause is %q, want %q", clause, want)
	}
	if n := utf8.RuneCountInString(clause); n > maxToolClauseChars {
		t.Errorf("the clause has %d characters, want at most %d: %q", n, maxToolClauseChars, clause)
	}
	if n := utf8.RuneCountInString(instructions); n >= maxInstructionsChars {
		t.Errorf("the instructions have %d characters, want under %d", n, maxInstructionsChars)
	}
}

// maxTradeLogWordsChars is the most characters the words of the
// instructions that name trade_log may have, counted from the space before
// the tool's name up to the semicolon that ends them.
const maxTradeLogWordsChars = 90

// TestInstructionsNameTheTradeLogBriefly checks the words of the
// instructions that name trade_log: they are exactly the words planned, once,
// right after the semicolon that ends the clause of fines_and_bounties and
// before the space that starts the next clause; they are at most
// maxTradeLogWordsChars long; and the instructions stay under
// maxInstructionsChars.
func TestInstructionsNameTheTradeLogBriefly(t *testing.T) {
	const want = " trade_log, the player's market purchases and sales, their profit, and smuggling prices;"
	if tradeLogWords != want {
		t.Errorf("tradeLogWords is %q, want %q", tradeLogWords, want)
	}
	if n := strings.Count(instructions, want); n != 1 {
		t.Fatalf("the instructions hold the words %d times, want once: %q", n, instructions)
	}
	const after = "fines_and_bounties, " + finesAndBountiesWords + ";"
	if !strings.Contains(instructions, after+want+" ") {
		t.Errorf("the words do not come right after the clause of fines_and_bounties: %q", instructions)
	}
	if n := utf8.RuneCountInString(want); n > maxTradeLogWordsChars {
		t.Errorf("the words have %d characters, want at most %d: %q", n, maxTradeLogWordsChars, want)
	}
	if n := utf8.RuneCountInString(instructions); n >= maxInstructionsChars {
		t.Errorf("the instructions have %d characters, want under %d", n, maxInstructionsChars)
	}
}

// maxMarketWordsChars is the most characters the words of the instructions
// that name current_market may have, counted from the space before the
// tool's name up to the semicolon that ends them.
const maxMarketWordsChars = 80

// TestInstructionsNameCurrentMarketBriefly checks the words of the
// instructions that name current_market: they are exactly the words planned,
// once, right after the semicolon that ends the clause of ship_cargo and
// before the space that starts the next clause; they are at most
// maxMarketWordsChars long; and the instructions stay under
// maxInstructionsChars.
func TestInstructionsNameCurrentMarketBriefly(t *testing.T) {
	const want = " current_market, prices, stock and demand at the last commodity market opened;"
	if marketWords != want {
		t.Errorf("marketWords is %q, want %q", marketWords, want)
	}
	if n := strings.Count(instructions, want); n != 1 {
		t.Fatalf("the instructions hold the words %d times, want once: %q", n, instructions)
	}
	start := strings.Index(instructions, "ship_cargo, ")
	if start < 0 {
		t.Fatalf("no clause of the instructions starts with ship_cargo: %q", instructions)
	}
	clause, _, ended := strings.Cut(instructions[start:], ";")
	if !ended {
		t.Fatalf("no semicolon ends the clause of ship_cargo: %q", instructions[start:])
	}
	if !strings.Contains(instructions, clause+";"+want+" ") {
		t.Errorf("the words do not come right after the clause of ship_cargo: %q", instructions)
	}
	if n := utf8.RuneCountInString(want); n > maxMarketWordsChars {
		t.Errorf("the words have %d characters, want at most %d: %q", n, maxMarketWordsChars, want)
	}
	if n := utf8.RuneCountInString(instructions); n >= maxInstructionsChars {
		t.Errorf("the instructions have %d characters, want under %d", n, maxInstructionsChars)
	}
	t.Logf("the instructions have %d characters", utf8.RuneCountInString(instructions))
}

// maxSynthesisWordsChars is the most characters the words of the
// instructions that name synthesis may have, counted from the space before
// the tool's name up to the semicolon that ends them.
const maxSynthesisWordsChars = 90

// TestInstructionsNameSynthesisBriefly checks the words of the instructions
// that name synthesis: they are exactly the words planned, once, right after
// those of material_trade, whose recipes the player's materials also feed;
// they are at most maxSynthesisWordsChars long; and the instructions stay
// under maxInstructionsChars.
func TestInstructionsNameSynthesisBriefly(t *testing.T) {
	const want = " synthesis, what the player can synthesise from the materials held, and how many times;"
	if synthesisWords != want {
		t.Errorf("synthesisWords is %q, want %q", synthesisWords, want)
	}
	if n := strings.Count(instructions, want); n != 1 {
		t.Fatalf("the instructions hold the words %d times, want once: %q", n, instructions)
	}
	const after = "leaving alone what an engineering plan needs;"
	if !strings.Contains(instructions, after+want+" ") {
		t.Errorf("the words do not come right after those of material_trade: %q", instructions)
	}
	if n := utf8.RuneCountInString(want); n > maxSynthesisWordsChars {
		t.Errorf("the words have %d characters, want at most %d: %q", n, maxSynthesisWordsChars, want)
	}
	if n := utf8.RuneCountInString(instructions); n >= maxInstructionsChars {
		t.Errorf("the instructions have %d characters, want under %d", n, maxInstructionsChars)
	}
	t.Logf("the instructions have %d characters", utf8.RuneCountInString(instructions))
}

// maxRolePowerSentenceChars is the most characters the sentence of the
// instructions on a search by Powerplay role may have.
const maxRolePowerSentenceChars = 100

// TestInstructionsSayWhereTheRolePowerComesFrom checks the sentence of the
// instructions on a search by Powerplay role that names no Power: it is
// word for word the one sentence planned, once, right after the sentence
// that says where a search starts, at most maxRolePowerSentenceChars long;
// and the instructions stay under maxInstructionsChars.
func TestInstructionsSayWhereTheRolePowerComesFrom(t *testing.T) {
	const want = "A search by Powerplay role takes the pledged Power from those files when no Power is named."
	if n := strings.Count(instructions, want); n != 1 {
		t.Fatalf("the instructions hold the sentence %d times, want once: %q", n, instructions)
	}
	if got := strings.TrimSpace(rolePowerSentence); got != want {
		t.Errorf("rolePowerSentence is %q, want %q", got, want)
	}
	if n := utf8.RuneCountInString(want); n > maxRolePowerSentenceChars {
		t.Errorf("the sentence has %d characters, want at most %d", n, maxRolePowerSentenceChars)
	}
	const before = "A search starts from the system the user names; when none is named, it starts from the system the player is in, " +
		"read from those journal files, and the answer says so. "
	if !strings.Contains(instructions, before+want) {
		t.Errorf("the sentence does not come right after the one that says where a search starts: %q", instructions)
	}
	if n := utf8.RuneCountInString(instructions); n >= maxInstructionsChars {
		t.Errorf("the instructions have %d characters, want under %d", n, maxInstructionsChars)
	}
}

// maxStationMarketWordsChars is the most characters the words of the
// instructions that name station_market may have, counted from the space
// before them up to the semicolon that ends them.
const maxStationMarketWordsChars = 60

// TestInstructionsNameTheStationMarket checks the words of the instructions
// that name station_market: they are exactly the words planned, once, right
// after those of the commodity market search; they are at most
// maxStationMarketWordsChars long; and the instructions stay under
// maxInstructionsChars.
func TestInstructionsNameTheStationMarket(t *testing.T) {
	const want = " one named station's market and the goods it prohibits;"
	if stationMarketWords != want {
		t.Errorf("stationMarketWords is %q, want %q", stationMarketWords, want)
	}
	if n := strings.Count(instructions, want); n != 1 {
		t.Fatalf("the instructions hold the words %d times, want once: %q", n, instructions)
	}
	const after = "commodity markets to buy or sell at;"
	if !strings.Contains(instructions, after+want+" ") {
		t.Errorf("the words do not come right after those of the commodity market search: %q", instructions)
	}
	if n := utf8.RuneCountInString(want); n > maxStationMarketWordsChars {
		t.Errorf("the words have %d characters, want at most %d: %q", n, maxStationMarketWordsChars, want)
	}
	if n := utf8.RuneCountInString(instructions); n >= maxInstructionsChars {
		t.Errorf("the instructions have %d characters, want under %d", n, maxInstructionsChars)
	}
}

// maxStationFiltersAddedChars is the most characters the clause of the
// instructions that names find_stations' filters may have gained when the
// government and the prohibited commodity joined it.
const maxStationFiltersAddedChars = 40

// TestInstructionsNameTheStationFilters checks the clause of the
// instructions that names the filters of find_stations: it is exactly the
// clause planned, once, the clause it replaced is gone, it is at most
// maxStationFiltersAddedChars longer than that clause, and the instructions
// stay under maxInstructionsChars.
func TestInstructionsNameTheStationFilters(t *testing.T) {
	const (
		was = "such as the nearest one with a given service, material trader, technology broker or large landing pad; "
		is  = "such as the nearest one with a given service, material trader, technology broker, large landing pad, government or prohibited commodity; "
	)
	if n := strings.Count(instructions, is); n != 1 {
		t.Fatalf("the instructions hold the clause %d times, want once: %q", n, instructions)
	}
	if strings.Contains(instructions, was) {
		t.Errorf("the instructions still hold the clause it replaced: %q", was)
	}
	if !strings.Contains(instructions, "finds stations near a star system, "+is) {
		t.Errorf("the clause does not follow the words that name find_stations: %q", instructions)
	}
	if added := utf8.RuneCountInString(is) - utf8.RuneCountInString(was); added > maxStationFiltersAddedChars {
		t.Errorf("the clause gained %d characters, want at most %d", added, maxStationFiltersAddedChars)
	}
	if n := utf8.RuneCountInString(instructions); n >= maxInstructionsChars {
		t.Errorf("the instructions have %d characters, want under %d", n, maxInstructionsChars)
	}
}

// shortenedWords are the fifteen runs of the instructions that were
// shortened to make room for new tools: each run that went, and the run
// that came in its place. Each tool keeps its name and the kind of question
// it answers.
var shortenedWords = []struct{ gone, came string }{
	{"commodity markets to buy or sell a commodity at; ", "commodity markets to buy or sell at; "},
	{"such as neutron stars or the stars a ship can scoop fuel from, ", "such as neutron stars or stars to scoop fuel from, "},
	{
		"It also gives the straight-line distance between two systems, and the least number of jumps at a given jump range. ",
		"It also gives the straight-line distance between two systems and the least number of jumps at a jump range. ",
	},
	{
		"The search data comes from Spansh (spansh.co.uk), a community site, and is reported by players, " +
			"so it can be hours or days old: every row says when it was last updated, and an answer should say how old its data is. ",
		"Search data comes from Spansh (spansh.co.uk) and is reported by players, " +
			"so it can be hours or days old: every row says when it was updated, and an answer should say how old its data is. ",
	},
	{"commander_status tells where the player is right now, ", "commander_status, where the player is right now, "},
	{
		"ship_loadout, what is fitted to that ship: its modules and their engineering, its jump range, " +
			"and the power its modules draw against what its power plant gives; ",
		"ship_loadout, what is fitted to that ship: modules, engineering, jump range, " +
			"and the power its modules draw against what its power plant gives; ",
	},
	{"and which stars on it a ship can scoop fuel from; ", "and which stars on it to scoop fuel from; "},
	{"ship_cargo, what is in the ship's cargo hold, ", "ship_cargo, what is in the cargo hold, "},
	{
		"engineers, which engineers the player has met, been invited by or unlocked, at what rank and how far through it, " +
			"where each engineer is, how to unlock them, and which kinds of module each works on, to which grade; ",
		"engineers, which engineers the player has met, been invited by or unlocked, at what rank, " +
			"where each is, how to unlock them, and which kinds of module each works on, to which grade; ",
	},
	{"engineering_plan, what an engineering plan for the ship takes: ", "engineering_plan, what an engineering plan takes: "},
	{
		"the merits the next rank takes and the merits earned in the current weekly cycle; ",
		"the merits the next rank takes and those of the current weekly cycle; ",
	},
	{
		"its Powerplay state, the Powers there and whether the player's Power controls it, ",
		"its Powerplay state, its Powers and whether the player's Power controls it, ",
	},
	{
		"commander_ranks, the player's pilot ranks and the progress toward each next rank, and their reputation with the superpowers; ",
		"commander_ranks, the player's pilot ranks, the progress toward each next rank and their reputation with the superpowers; ",
	},
	{"the player holds, with its cap and the room left; ", "the player holds, its cap and the room left; "},
	{
		"The server only reads data, and changes nothing in the game or on any website.",
		"The server only reads data and changes nothing in the game or on any website.",
	},
}

// minShortenedChars is the fewest characters the runs of shortenedWords
// that went may hold more than the runs that came in their place.
const minShortenedChars = 160

// TestInstructionsShortenedWords checks the fifteen shortened runs of the
// instructions: each run that came is in them exactly once, no run that went
// is in them, the runs that went hold at least minShortenedChars characters
// more than those that came, and the instructions stay under
// maxInstructionsChars.
func TestInstructionsShortenedWords(t *testing.T) {
	if len(shortenedWords) != 15 {
		t.Errorf("the table has %d rows, want 15", len(shortenedWords))
	}
	saved := 0
	for _, w := range shortenedWords {
		if n := strings.Count(instructions, w.came); n != 1 {
			t.Errorf("the instructions hold %q %d times, want once", w.came, n)
		}
		if strings.Contains(instructions, w.gone) {
			t.Errorf("the instructions still hold %q", w.gone)
		}
		saved += utf8.RuneCountInString(w.gone) - utf8.RuneCountInString(w.came)
	}
	if saved < minShortenedChars {
		t.Errorf("the runs that went hold %d characters more than those that came, want at least %d", saved, minShortenedChars)
	}
	if n := utf8.RuneCountInString(instructions); n >= maxInstructionsChars {
		t.Errorf("the instructions have %d characters, want under %d", n, maxInstructionsChars)
	}
}

// TestToolListIsStatic checks that the server advertises a tools capability
// without list-changed notifications and serves the same list each time.
// It replaces cycle 1's TestListsNoToolsWithStaticList, whose other half,
// that the list is empty, stopped being true when the first tool arrived.
func TestToolListIsStatic(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		cs := mcptest.Connect(t, newServer(t), p)

		caps := cs.InitializeResult().Capabilities
		if caps == nil || caps.Tools == nil {
			t.Fatalf("the server advertises no tools capability: %+v", caps)
		}
		if caps.Tools.ListChanged {
			t.Error("the tools capability announces list-changed notifications; the list is static")
		}

		first, second := toolNames(listTools(t, cs)), toolNames(listTools(t, cs))
		if len(first) == 0 {
			t.Fatal("tools/list returned no tools")
		}
		if !slices.Equal(first, second) {
			t.Errorf("tools/list changed between two calls: %v, then %v", first, second)
		}
	})
}

// stateTools are the tools that answer from the game's journal files on
// this PC. Every other tool searches, or measures, through Spansh.
var stateTools = map[string]bool{
	"commander_status":        true,
	"ship_loadout":            true,
	"plotted_route":           true,
	"materials":               true,
	"ship_cargo":              true,
	"engineers":               true,
	"engineering_plan":        true,
	"material_trade":          true,
	"synthesis":               true,
	"missions":                true,
	"commander_ranks":         true,
	"unclaimed_vouchers":      true,
	"stored_ships":            true,
	"stored_modules":          true,
	"powerplay_status":        true,
	"current_system_politics": true,
	"current_system_signals":  true,
	"fines_and_bounties":      true,
	"trade_log":               true,
	"current_market":          true,
}

// TestToolAnnotations checks that every tool is marked read-only, and that
// the tools that call Spansh are marked open-world and the state tools,
// which read files on this PC alone, are not.
func TestToolAnnotations(t *testing.T) {
	cs := mcptest.Connect(t, newServer(t), mcptest.Newest)
	for _, tool := range listTools(t, cs) {
		t.Run(tool.Name, func(t *testing.T) {
			a := tool.Annotations
			if a == nil {
				t.Fatal("the tool has no annotations")
			}
			if !a.ReadOnlyHint {
				t.Error("the tool is not marked read-only")
			}
			wantOpen := !stateTools[tool.Name]
			if a.OpenWorldHint == nil || *a.OpenWorldHint != wantOpen {
				t.Errorf("the tool's open-world hint is %v, want %t", a.OpenWorldHint, wantOpen)
			}
			if a.DestructiveHint != nil && *a.DestructiveHint {
				t.Error("the tool is marked destructive")
			}
		})
	}
}

// TestNewWithoutLogger checks that a nil logger is allowed: New must not
// need one to build a working server. The options are zero but for the
// journal folder of the test's own that testServer gives.
func TestNewWithoutLogger(t *testing.T) {
	cs := mcptest.Connect(t, testServer(t, Options{}), mcptest.Newest)
	if _, err := cs.ListTools(context.Background(), nil); err != nil {
		t.Fatalf("tools/list: %v", err)
	}
}

// TestEveryRequestIsProtected checks that New installs toolkit.Protect. An
// unknown tool name stays a protocol error, and only Protect writes the
// "tool call" log line, so its presence proves the wiring without a tool.
func TestEveryRequestIsProtected(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		logs := &mcptest.LogBuffer{}
		s := testServer(t, Options{Config: parseConfig(t), Logger: slog.New(slog.NewJSONHandler(logs, nil))})
		cs := mcptest.Connect(t, s, p)

		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "no_such_tool", Arguments: map[string]any{}})
		var wireErr *jsonrpc.Error
		if !errors.As(err, &wireErr) {
			t.Fatalf("calling an unknown tool: result %+v, error %T (%v); want a *jsonrpc.Error", res, err, err)
		}

		calls := logs.ToolCalls(t)
		if len(calls) != 1 || calls[0]["tool"] != "no_such_tool" || calls[0]["outcome"] != "error" {
			t.Errorf("tool call log lines = %v, want one for no_such_tool with outcome error", calls)
		}
	})
}

func toolNames(tools []*mcp.Tool) []string {
	names := make([]string, len(tools))
	for i, tool := range tools {
		names[i] = tool.Name
	}
	return names
}
