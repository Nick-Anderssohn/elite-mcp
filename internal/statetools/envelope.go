package statetools

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// This file holds what every state tool's answer shares: the envelope, the
// words of the parts that are not known and of each warning, and the one
// path a question takes from the Tracker to the call's log line.

// dataSource is the data_source property of every state answer.
const dataSource = "The game's own journal files on this PC, read when the call was made. Nothing is sent to any outside service."

// envelopeSentences is what every state tool's description says of the
// envelope. It is written once, here: every state tool's description ends
// with it, before its example call.
const envelopeSentences = "In every answer, as_of is the time of the newest journal line the server has read, " +
	"and age_seconds how long ago that was. " +
	"Every call reads what the game has written since the call before, " +
	"so an as_of that has not moved between two calls means the game has written nothing in between. " +
	"Every answer lists in not_known each part it could not find, with why, instead of guessing. " +
	"A warning that a part may be out of date says what the player can do in the game to refresh it."

// envelope is what every state tool's answer holds beside its own fields.
// It is built in one place, newEnvelope.
type envelope struct {
	AsOf            string     `json:"as_of,omitempty" jsonschema:"The time of the newest journal line the server has read, in UTC, RFC 3339. It stays the same from call to call while the game writes nothing. Absent when no line was read."`
	AgeSeconds      *int64     `json:"age_seconds,omitempty" jsonschema:"How long ago the line of as_of was written, in whole seconds; never below zero. It is the age of that line, not of the answer. Absent with as_of."`
	GameState       string     `json:"game_state" jsonschema:"The game's state, from its journal: closed, starting or open. open is also a game that crashed, because a crash writes no closing line."`
	LoginInProgress bool       `json:"login_in_progress" jsonschema:"True while a login is still arriving; parts of the answer are then from before it."`
	NotKnown        []notKnown `json:"not_known" jsonschema:"Each part of the answer that is not known and is left out of it, with why. Empty when every part is known."`
	Warnings        []string   `json:"warnings" jsonschema:"Things to know about this answer. One that says a part may not match the game ends with what the player can do in the game to refresh it. Empty when there are none."`
	DataSource      string     `json:"data_source" jsonschema:"Where the data comes from."`
}

// notKnown is one part of an answer that is not known.
type notKnown struct {
	Part       string `json:"part" jsonschema:"The property of the answer that is left out, such as place or ship.name."`
	Why        string `json:"why" jsonschema:"Why it is not known."`
	HowToGetIt string `json:"how_to_get_it,omitempty" jsonschema:"What makes the game write it, when something does."`
}

// newEnvelope builds the envelope of an answer from the view's Meta and the
// parts the tool found not known. It is the only place an envelope is built.
func newEnvelope(m commander.Meta, missing []notKnown) envelope {
	e := envelope{
		GameState:       gameStateWord(m.Game),
		LoginInProgress: m.LoginArriving,
		NotKnown:        append([]notKnown{}, missing...),
		Warnings:        make([]string, 0, len(m.Warnings)),
		DataSource:      dataSource,
	}
	if !m.AsOf.IsZero() {
		e.AsOf = timestamp(m.AsOf)
		age := int64(m.Age() / time.Second)
		e.AgeSeconds = &age
	}
	for _, w := range m.Warnings {
		e.Warnings = append(e.Warnings, warningText(w))
	}
	return e
}

// gameStateWord is the wire value of a game state. Any state but closed and
// starting is open, as commander defines it: a game that crashed is open.
func gameStateWord(g commander.GameState) string {
	switch g {
	case commander.GameIsClosed:
		return "closed"
	case commander.GameIsStarting:
		return "starting"
	}
	return "open"
}

// sideFileNames names each side file as the player sees it in the folder,
// for the words of a warning.
var sideFileNames = map[commander.SideFileKind]string{
	commander.StatusSideFile:      "Status.json",
	commander.ModulePowerSideFile: "ModulesInfo.json",
	commander.RouteSideFile:       "NavRoute.json",
	commander.CargoSideFile:       "Cargo.json",
	commander.MarketSideFile:      "Market.json",
}

// sideFileName names a side file; one this version has no name for is
// called a side file.
func sideFileName(k commander.SideFileKind) string {
	if n, ok := sideFileNames[k]; ok {
		return "The game's " + n + " file"
	}
	return "One of the game's side files"
}

// warningParts maps each kind of warning that a part may not match the game
// to that part. Such a warning ends with the part's how, word for word, so
// that what the player can do to refresh the part is worded once, in its
// part, and reads the same here and in not_known. It is the one table of
// them: no warning words an action of its own.
var warningParts = map[commander.WarningKind]part{
	commander.WarnPowerDrawStale:            drawPart,
	commander.WarnFiguresOlderThanModules:   loadoutPart,
	commander.WarnRoutePlottedElsewhere:     routePart,
	commander.WarnCargoFileOfTheSRV:         cargoPart,
	commander.WarnStoredEngineeringNotKnown: storedModulesPart,
	commander.WarnRankRewardNotCounted:      materialsPart,
	commander.WarnCreditsFromLogin:          creditsPart,
}

// warningText is what the model reads for a warning: why, and for a kind
// warningParts maps to a part, then that part's how.
func warningText(w commander.Warning) string {
	text := warningWhy(w)
	if p, ok := warningParts[w.Kind]; ok {
		text += " " + p.how
	}
	return text
}

// warningWhy is the sentence of a warning that says what is wrong.
func warningWhy(w commander.Warning) string {
	switch w.Kind {
	case commander.WarnLinesDropped:
		return fmt.Sprintf("%s of the journal files could not be read and %s skipped, so the answer may miss what %s.",
			plural(w.Count, "line", "lines"), isAre(w.Count, "was", "were"), isAre(w.Count, "it said", "they said"))
	case commander.WarnFilesUnreadable:
		return fmt.Sprintf("%s could not be opened and %s skipped, so the answer may miss what %s.",
			plural(w.Count, "journal file", "journal files"), isAre(w.Count, "was", "were"), isAre(w.Count, "it holds", "they hold"))
	case commander.WarnLoginArriving:
		return "A login is still arriving: the game writes a login's lines over up to a minute, so parts of this answer may be from before it. Ask again in a minute."
	case commander.WarnSideFileNotReady:
		return sideFileName(w.File) + " was being rewritten by the game and could not be read, so what it supplies is from the journal, or not known. Ask again in a moment."
	case commander.WarnSideFileUnusable:
		// In no row of warningParts: nothing the player does in the game is
		// known to change it.
		return sideFileName(w.File) + " is complete, and this version of the server cannot read it: " +
			"it lacks something the server requires, or holds a value of a kind the server does not expect. " +
			"What the file supplies is from the journal, or not known. " +
			"Asking again will not change that until the game writes the file again; if it stays so, the server must be updated to read it."
	case commander.WarnSideFileOfAnotherCommander:
		return sideFileName(w.File) + " was written while another commander was playing, so it was not used."
	case commander.WarnFiguresOlderThanModules:
		return "A module changed after the game last wrote this ship's loadout, so the jump range, masses, capacities and rebuy cost are the game's figures from before that change, until its next loadout writes them again."
	case commander.WarnPowerDrawStale:
		return "The power draw may be out of date: a module changed, or the player left the ship for another and came back, after the game last wrote its power figures, " +
			"or the journals read do not show the player's ship at that time, and then cannot show what changed since or which ship the figures are of."
	case commander.WarnModuleNotInTable:
		return fmt.Sprintf("%s a code the server's tables do not know, so %s shown by %s code alone.",
			plural(w.Count, "module has", "modules have"), isAre(w.Count, "it is", "they are"), isAre(w.Count, "its", "their"))
	case commander.WarnRoutePlottedElsewhere:
		return "The player's system is not on this route: it was plotted from another system, so no jumps left are given and the stops listed are the whole route."
	case commander.WarnMaterialNotInTable:
		return fmt.Sprintf("%s a symbol the server's materials table does not know, so %s shown by %s symbol alone, with no cap.",
			plural(w.Count, "material has", "materials have"), isAre(w.Count, "it is", "they are"), isAre(w.Count, "its", "their"))
	case commander.WarnMaterialUnsure:
		return fmt.Sprintf("The server's materials table marks %s as in doubt, so no cap is given for it. %s", materialName(w.Symbol), w.Reason)
	case commander.WarnCargoFileOfTheSRV:
		return "The game's Cargo.json file lists the SRV's hold, not the ship's, so it was not used: the ship's cargo is the last a journal line listed, which may be older."
	case commander.WarnEngineerNotInTable:
		return fmt.Sprintf("%s an id the server's engineers table does not know, so %s shown by the name the journal gives, with nothing from the table.",
			plural(w.Count, "engineer has", "engineers have"), isAre(w.Count, "it is", "they are"))
	case commander.WarnEngineerStageUnknown:
		return fmt.Sprintf("%s a stage of progress the server does not know, so %s shown with the game's own word for it.",
			plural(w.Count, "engineer has", "engineers have"), isAre(w.Count, "it is", "they are"))
	case commander.WarnEngineerUnsure:
		return fmt.Sprintf("The server's engineers table marks %s as in doubt. %s", engineerName(w.Engineer), w.Reason)
	case commander.WarnOfferUnsure:
		return fmt.Sprintf("The server's table of who works on what marks the highest grade %s offers on the %s as in doubt. %s",
			engineerName(w.Engineer), moduleGroupName(w.Group), w.Reason)
	case commander.WarnBlueprintNotInTable:
		return fmt.Sprintf("%s a blueprint the server's blueprints table does not know, so %s shown by the journal's name alone, with no blueprint_name.",
			plural(w.Count, "module has", "modules have"), isAre(w.Count, "it is", "they are"))
	case commander.WarnRankNotInTable:
		return fmt.Sprintf("%s not in the rank names table, so %s no name.",
			plural(w.Count, "rank number is", "rank numbers are"), isAre(w.Count, "it has", "they have"))
	case commander.WarnMissionWithoutDetails:
		return fmt.Sprintf("%s shown with name, status and expiry alone: %s acceptance is in no journal read.",
			plural(w.Count, "mission is", "missions are"), isAre(w.Count, "its", "their"))
	case commander.WarnRedemptionsNamingNoFaction:
		// The words of the three kinds of this cycle are short: the largest
		// engineering_plan answer, which carries every kind its view can,
		// was near the budget of 45,000 characters the tools then had.
		return fmt.Sprintf("%s named no faction: the estimates may still hold vouchers %s paid.",
			plural(w.Count, "redemption part", "redemption parts"), isAre(w.Count, "it", "they"))
	case commander.WarnStationNotNamed:
		return fmt.Sprintf("%s at a station no journal read names, so only %s system is given.",
			plural(w.Count, "stored item is", "stored items are"), isAre(w.Count, "its", "their"))
	case commander.WarnStoredEngineeringNotKnown:
		return fmt.Sprintf("%s engineering that is not known; the game's next list of stored modules gives it.",
			plural(w.Count, "stored module has", "stored modules have"))
	case commander.WarnLegalStateNotListed:
		// It holds no word: a warning never holds a journal value.
		return "legal_state holds a word that is not on the server's list, and it is passed on as the game wrote it."
	case commander.WarnRankRewardNotCounted:
		// It says no reward was claimed and gives no count: the server can
		// know neither.
		return "The player's Powerplay rank changed after the game last listed the materials, " +
			"and the game writes no journal line for the materials of a rank reward, so one claimed since then is not in these counts."
	case commander.WarnGameNewerThanChecked:
		return newerGameSentence
	case commander.WarnSignalTypeNotListed:
		// It holds no word and names no action: nothing the player does in
		// the game changes the type the game writes.
		return fmt.Sprintf("%s of a type that is not on the server's list, so %s shown by the game's word for its type, with no name.",
			plural(w.Count, "signal row of this answer is", "signal rows of this answer are"), isAre(w.Count, "it is", "each is"))
	case commander.WarnCrimeLinesNotRead:
		// The three kinds of fines_and_bounties are in no row of
		// warningParts: nothing the player does in the game refreshes them.
		return plural(w.Count, "crime line", "crime lines") + " gave nothing this server reads: " +
			"neither a faction with a fine or a bounty above zero, nor an entry of a list of jurisdictions. " +
			"Nothing of such a line is in this answer."
	case commander.WarnPaymentsMatchingNothing:
		return plural(w.Count, "payment line", "payment lines") + " cleared no row: " +
			"the estimate did not hold what such a line paid, holds it under another name, " +
			"or the line named no faction and did not say it paid all."
	case commander.WarnCreditsFromLogin:
		return creditsFromLoginSentence
	case commander.WarnDeathsNotFollowed:
		return plural(w.Count, "death", "deaths") + " came after the earliest crime line of the rows and records, " +
			"and the server does not follow what a death clears: what is shown may be paid already."
	}
	return "The server noted something about this answer that this version has no words for."
}

// creditsFromLoginSentence is the words of WarnCreditsFromLogin, before the
// credits' action. It names no line and no amount, and does not say the
// balance changed: the server does not know.
const creditsFromLoginSentence = "The credits are the balance the game wrote at the last login, at credits_as_of, " +
	"and the server does not add the purchases, sales, rewards or costs the journal shows since, so the credits may be out of date."

// newerGameSentence is the words of WarnGameNewerThanChecked. It names no
// action, and the kind is not in warningParts: nothing the player does in
// the game changes it, so it never says that a part is out of date, the
// words every state description gives to a warning the player can act on.
// It holds no version read from a journal, only the checked one. It is kept
// short: every state answer can carry it, the largest engineering_plan
// answer among them, which was near the budget of 45,000 characters the
// tools had when it was written.
const newerGameSentence = "The game has been updated since this server was last checked against it, at game version " +
	gamedata.CheckedGameVersion + ", so what the server knows of engineers, blueprints, modules and the game's rules may no longer match the game. " +
	"What this answer read from the journal is as the game wrote it."

// materialName is a material's name and symbol, by its symbol, or the symbol
// alone when no table holds it.
func materialName(symbol string) string {
	if m, ok := gamedata.MaterialBySymbol(symbol); ok {
		return m.Name + " (" + m.Symbol + ")"
	}
	return symbol
}

// engineerName is an engineer's name, by the id, or the id alone when no
// table holds it.
func engineerName(id commander.EngineerID) string {
	if e, ok := gamedata.EngineerByID(id); ok {
		return e.Name
	}
	return fmt.Sprintf("the engineer of id %d", id)
}

// moduleGroupName is a module group's name, or its key when it has none.
func moduleGroupName(g gamedata.ModuleGroup) string {
	if n := g.Name(); n != "" {
		return n
	}
	return string(g)
}

// plural writes a count with the noun that fits it.
func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// isAre picks the form that fits a count of n.
func isAre(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// lookBackDays is the walk's cap in whole days, as the model reads it.
var lookBackDays = int(commander.LookBack / (24 * time.Hour))

// part says how a part of an answer that is not known is worded: its
// property, and what makes the game write it.
type part struct {
	name string
	// how is what makes the game write the part; "" when nothing does.
	how string
	// arriving is what to do while the game has not written it yet; ""
	// means how.
	arriving string
	// notWritten is why, when the game has not written it yet; "" means
	// the reason every part shares.
	notWritten string
	// notLookedFor is why, when older journal files were not searched for
	// it; "" means the reason every part shares.
	notLookedFor string
}

// missing words a part that is not known, for the reason k.
func (p part) missing(k commander.Known) notKnown {
	n := notKnown{Part: p.name, HowToGetIt: p.how}
	switch k {
	case commander.NotInJournals:
		n.Why = "It is in no journal file on this PC."
	case commander.BeyondLookBack:
		n.Why = fmt.Sprintf("It is not in the journal files of the last %d days, and older files are not read.", lookBackDays)
	case commander.NotWrittenYet:
		n.Why = "The game has not written it yet."
		if p.notWritten != "" {
			n.Why = p.notWritten
		}
		if p.arriving != "" {
			n.HowToGetIt = p.arriving
		}
	case commander.NotKnownSinceAChange:
		n.Why = "A module changed after the game last wrote this ship's loadout, and the line of that change does not say it."
	case commander.NotInTable:
		n.Why = "The game does not state it, and the server's tables have no figure for this module's code."
	case commander.NotLookedFor:
		n.Why = "It is not in the journal files read, and older files were not searched for it."
		if p.notLookedFor != "" {
			n.Why = p.notLookedFor
		}
	case commander.PowerFileOfAnotherShip:
		n.Why = "The journals show that the game's power file, ModulesInfo.json, was last written while the player's ship was another than the one flown now, " +
			"so its figures are not this ship's and are left out."
	case commander.PowerPlantNotListed:
		n.Why = "The game's power file, ModulesInfo.json, does not list this ship's power plant, " +
			"so it was last written in another vessel, such as the SRV, or there is no loadout to check it against."
	case commander.NotTheShipFlown:
		n.Why = "This ship is in storage, and the game keeps one power file, ModulesInfo.json, which it writes for the ship the player is aboard, " +
			"so the server gives no draw for a ship in storage."
	case commander.MarketIDNotGiven:
		n.Why = "The game's Market.json, or the journal line that placed the player at their station, gives no market id, " +
			"so the server cannot tell whether they are the same station."
	default:
		n.Why = "It was not found in the journal files."
	}
	return n
}

// ask runs one state question: it asks, turns an error into the text the
// model reads, and adds the view's read counts to the call's log line. Every
// state tool's handler goes through it.
func ask[V any](ctx context.Context, e errorTexts, question func(context.Context) (V, error), meta func(V) commander.Meta) (V, error) {
	v, err := question(ctx)
	if err != nil {
		var zero V
		return zero, e.toolError(err)
	}
	CountReads(ctx, meta(v).Counts)
	return v, nil
}

// CountReads adds what one call read to the call's log line, under the names
// every call that reads the journal uses: a state call, and a search that
// starts from the player's system. It is the one place those names are
// written. It adds counts only, never a journal value.
func CountReads(ctx context.Context, c commander.ReadCounts) {
	toolkit.Count(ctx, countLinesRead, int64(c.Lines))
	toolkit.Count(ctx, countLinesDropped, int64(c.Dropped))
	toolkit.Count(ctx, countFilesWalked, int64(c.FilesWalked))
}

// The names of the counts a call that reads the journal adds to its log line.
const (
	countLinesRead    = "lines_read"
	countLinesDropped = "lines_dropped"
	countFilesWalked  = "files_walked"
)

// timestamp writes t as an answer does: in UTC, RFC 3339.
func timestamp(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

// round2 is how an answer shows a figure commander worked out as a sum or a
// length: to two decimals, so that the noise of adding floats does not reach
// the model. A figure the game wrote is shown as it wrote it.
func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// ptr returns a pointer to a copy of v, for an optional field of an answer.
func ptr[T any](v T) *T { return &v }

// optPtr returns a pointer to an optional value, or nil when it is not
// given.
func optPtr[T any](o commander.Opt[T]) *T {
	if !o.Given {
		return nil
	}
	return ptr(o.Value)
}

// textGiven returns a text that is given, and "" for one that is not, which the
// answer leaves out.
func textGiven(o commander.Opt[string]) string {
	if !o.Given {
		return ""
	}
	return o.Value
}

// listGiven returns a pointer to a copy of a list, an empty one included, and
// nil for a nil one, so that the answer holds the list exactly when the view
// gives it.
func listGiven(list []string) *[]string {
	if list == nil {
		return nil
	}
	return ptr(append([]string{}, list...))
}

// aboveZero returns a pointer to a count above zero, and nil otherwise, so
// that the answer holds the count only when there is something to count.
func aboveZero(n int) *int {
	if n <= 0 {
		return nil
	}
	return ptr(n)
}

// displayOr is the text the game wrote for a player to read, in its
// language, or the plain value when it wrote none: a thing's name or else
// its code, and the display text beside a value or else the value.
func displayOr(display commander.Opt[string], plain string) string {
	if display.Given && display.Value != "" {
		return display.Value
	}
	return plain
}
