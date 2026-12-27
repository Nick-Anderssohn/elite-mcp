package archtest

// sdk is the module of the official MCP Go SDK.
const sdk = "github.com/modelcontextprotocol/go-sdk"

// jsonschema is the module of the JSON-schema library the SDK uses.
const jsonschema = "github.com/google/jsonschema-go"

// xsys is the module of Go's system calls. journal asks Windows for the Saved
// Games folder through it, in a file built for Windows only.
const xsys = "golang.org/x/sys"

// projectRules is the source of truth for what each package of this module
// may import. Package keys and project imports are directories relative to
// the module root. The standard library is always allowed, except net/http
// and the packages under it, which need NetHTTP.
//
// A new package gets a row. An existing row is not widened to make a failing
// import pass: the boundaries are a decision, not a record of the code.
var projectRules = rules{
	Packages: map[string]allowance{
		"cmd/elite-mcp": {
			Project:    []string{"internal/app", "internal/config", "internal/buildinfo"},
			ThirdParty: []string{sdk},
		},
		// The release files. It knows the server only as a built program: it
		// asks buildinfo for the name and address the manifest carries and
		// config for the name of the flag.
		"cmd/pack": {
			Project: []string{"internal/config", "internal/buildinfo"},
		},
		// The wiring: it builds every dependency, of the searches and of the
		// player's state, and connects them.
		"internal/app": {
			Project: []string{
				"internal/config", "internal/buildinfo", "internal/toolkit",
				"internal/searchtools", "internal/search", "internal/spansh", "internal/upstream",
				"internal/journal", "internal/commander", "internal/gamedata", "internal/statetools",
			},
			ThirdParty: []string{sdk},
		},
		"internal/buildinfo": {},
		"internal/config":    {},
		"internal/toolkit": {
			ThirdParty: []string{sdk, jsonschema},
		},
		"internal/mcptest": {
			ThirdParty: []string{sdk},
		},
		"internal/archtest": {},
		"internal/match":    {},
		// The formula of the jump range, both ways: pure functions over
		// plain numbers. It knows no drive, no table and no journal.
		"internal/jumprange": {},
		// The search domain. The rules for a route's ship ask jumprange for
		// each range and each optimal mass.
		"internal/search": {
			Project: []string{"internal/match", "internal/jumprange"},
		},
		"internal/upstream": {NetHTTP: true},
		"internal/spansh": {
			Project: []string{"internal/search", "internal/upstream"},
		},
		"internal/spansh/spanshtest": {NetHTTP: true},
		"internal/searchtools": {
			Project:    []string{"internal/search", "internal/toolkit"},
			ThirdParty: []string{sdk},
		},
		"internal/journal": {
			Project:    []string{"internal/commander"},
			ThirdParty: []string{xsys},
		},
		"internal/scenarios": {},
		// The player's state. It asks gamedata for the normal form of a
		// symbol and for which vessel codes are not a ship, and jumprange
		// for the optimal mass a loadout line's range contains.
		"internal/commander": {
			Project: []string{"internal/gamedata", "internal/jumprange"},
		},
		"internal/journal/journaltest": {},
		// The edge between the player's state and the model: the state
		// tools. It reaches the journal files only through commander's
		// Tracker, never through journal, and hands engineering plain values.
		"internal/statetools": {
			Project:    []string{"internal/commander", "internal/engineering", "internal/gamedata", "internal/toolkit"},
			ThirdParty: []string{sdk},
		},
		// The game facts the journal does not state outright, and the normal
		// form of a game symbol. It looks a typed name up loosely through
		// match, and imports nothing else of the project.
		"internal/gamedata": {
			Project: []string{"internal/match"},
		},
		// The engineering planner's arithmetic: pure functions over
		// gamedata's rows and plain values. It knows nothing of the journal,
		// the Tracker or MCP, and it and commander do not import each other.
		"internal/engineering": {
			Project: []string{"internal/gamedata"},
		},
		// Test files only, and nothing imports it. Its tests read the real
		// journal folder through journal, replay it through commander, check
		// gamedata's vessel rule against it, check every past roll against
		// engineering's roll rule, hold jumprange's formula to the game's own
		// ranges, and download public reference tables.
		"internal/livecheck": {
			Project: []string{"internal/journal", "internal/commander", "internal/gamedata", "internal/engineering", "internal/jumprange"},
			NetHTTP: true,
		},
	},

	// Test support. Only test files may import these.
	TestOnly: []string{
		"internal/mcptest", "internal/spansh/spanshtest", "internal/scenarios",
		"internal/journal/journaltest",
	},

	// Every test file may import these on top of its package's row and its
	// own package. The replay helper is here, not in any row, because it is
	// how the tests of packages without net/http get their HTTP answers. The
	// scenarios are here because the tests of app and cmd/elite-mcp run the
	// same ones against the same recorded sets. The journal folder writer is
	// here because it is the one way a test, at any level, gets a journal
	// folder.
	TestExtra: allowance{
		Project: []string{
			"internal/mcptest", "internal/spansh/spanshtest", "internal/scenarios",
			"internal/journal/journaltest",
		},
		ThirdParty: []string{sdk},
	},
}
