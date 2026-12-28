package statetools

import (
	"context"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// commanderStatusName is the tool's name.
const commanderStatusName = "commander_status"

// commanderStatusDescription is what the model reads to decide when and how
// to call the tool. What the tool does comes first; it says which names
// leave the PC, and ends with one example call.
const commanderStatusDescription = "Reports where the player is in Elite Dangerous right now, what they are flying and how many credits they have: " +
	"the commander's name; the system, body and station they are in, and whether they are docked, landed or on foot; " +
	"the ship's type, name and ident; the credit balance; and the legal state. " +
	"It reads the game's own journal files on this PC and changes nothing; it calls no outside service. " +
	"The answer holds the commander's name and the ship's name and ident, and these leave the PC with the answer. " +
	"A ship the player has not named has no name in the answer. " +
	"game_state says whether the game is closed, starting or open; open can also be a game that crashed, because a crash writes no closing line. " +
	"Credits are as of the last login unless the game is running and has written a newer balance; credits_source says which. " +
	"A balance of the last login comes with a warning that it may be out of date: the server does not add up what the journal shows since. " +
	"A bounty or a fine on the player is not shown here; fines_and_bounties reports what the journal recorded of them. " +
	legalStateSentences +
	envelopeSentences + "\n" +
	`Example: {}`

// legalStateSentences is what the descriptions of commander_status and
// ship_cargo say of legal_state. It is written once, here. It names every
// word of commander.AllLegalStateWords, says whose list each part is, gives
// none of them a meaning, and words what has been seen of Allied and Hostile
// as seen, not as a rule. The schema text of legal_state, the same in both
// tools, is typed in each struct tag, since a tag is a fixed string; a test
// holds both tags and this value to the list.
const legalStateSentences = "legal_state is the game's own word for the player's legal state, passed on unchanged. " +
	"The server knows the words Clean, IllegalCargo, Speeding, Wanted, Hostile, PassengerWanted, Warrant, Allied and Thargoid: " +
	"Frontier's journal manual lists the first seven, and Allied and Thargoid are in the community's documentation of the journal; " +
	"neither says what they mean, and the server explains none of them. " +
	"The game writes one word at a time, so a passing one such as Speeding takes the place of the word before it. " +
	"What has been seen, not a rule: the game has written Allied while the player was in systems their own Powerplay power controls, " +
	"and Hostile while the player was in a system another Powerplay power controls, with no sign in the journal that the player was wanted there. " +
	"The legal state is known only while the game runs. "

// commanderStatusInput is the tool's arguments: none.
type commanderStatusInput struct{}

// commanderStatusOutput is the tool's answer. A part that is not known is
// left out and listed in not_known.
type commanderStatusOutput struct {
	Commander     string      `json:"commander,omitempty" jsonschema:"The commander's name, as the player chose it."`
	System        string      `json:"system,omitempty" jsonschema:"The star system the player is in."`
	SystemSeenAt  string      `json:"system_seen_at,omitempty" jsonschema:"When the journal last said the player was in system, in UTC, RFC 3339. The game writes it at each login and at each jump."`
	Body          string      `json:"body,omitempty" jsonschema:"The body the player is at or near. Absent when there is none."`
	Station       string      `json:"station,omitempty" jsonschema:"The station the player is docked at or on foot in. Absent when there is none."`
	StationType   string      `json:"station_type,omitempty" jsonschema:"The station's type, as the game names it."`
	Docked        *bool       `json:"docked,omitempty" jsonschema:"Whether the ship is docked, from the journal's events. Absent when the place is not known."`
	Landed        *bool       `json:"landed,omitempty" jsonschema:"Whether the ship is landed on a body, from the journal's events. Absent when the place is not known."`
	OnFoot        *bool       `json:"on_foot,omitempty" jsonschema:"Whether the player is on foot, from the journal's events. Absent when the place is not known."`
	Ship          *shipOutput `json:"ship,omitempty" jsonschema:"The ship the player flies. It stays the ship while the player is on foot, in the SRV, in a taxi or in a fighter."`
	Credits       *int64      `json:"credits,omitempty" jsonschema:"The credit balance."`
	CreditsAsOf   string      `json:"credits_as_of,omitempty" jsonschema:"When the game wrote the balance, in UTC, RFC 3339. It writes it at each login, and while it runs, a newer one in its Status.json file."`
	CreditsSource string      `json:"credits_source,omitempty" jsonschema:"Where the balance comes from: login, the balance the game wrote at the last login; or status_file, the newer one the running game wrote."`
	LegalState    string      `json:"legal_state,omitempty" jsonschema:"The player's legal state, as the game's own word, passed on unchanged and not explained. The server knows Clean, IllegalCargo, Speeding, Wanted, Hostile, PassengerWanted, Warrant, Allied and Thargoid: Frontier's journal manual lists the first seven, and Allied and Thargoid are in the community's documentation of the journal."`
	envelope
}

// shipOutput is which ship the player flies.
type shipOutput struct {
	Type     string  `json:"type" jsonschema:"The ship's type, by the name the journal gives it, or by its code when the journal gives none."`
	TypeCode string  `json:"type_code" jsonschema:"The game's code of the ship's type."`
	Name     *string `json:"name,omitempty" jsonschema:"The ship's name, as the player named it. Absent when the player has not named the ship, and then not listed in not_known; absent and listed in not_known when the journal has not given it."`
	Ident    *string `json:"ident,omitempty" jsonschema:"The ship's ident: the player's own, or the one the game gave the ship. Absent and listed in not_known when the journal has not given it."`
	ID       *uint64 `json:"id,omitempty" jsonschema:"The game's id of the ship among the player's ships. Absent when not known."`
}

// shortShipOutput is which ship the figures of an answer are of, by its type
// and id alone: the ship of ship_cargo and of material_trade. It holds no name
// and no ident, which are personal values these tools do not send.
type shortShipOutput struct {
	Type string  `json:"type" jsonschema:"The ship's type, by the name the journal gives it, or by its code when the journal gives none."`
	ID   *uint64 `json:"id,omitempty" jsonschema:"The game's id of the ship among the player's ships, which ship_loadout and engineering_plan take in ship_id. Absent and listed in not_known when the journal has not given it."`
}

// The values of credits_source.
const (
	creditsFromLogin      = "login"
	creditsFromStatusFile = "status_file"
)

// The parts of commander_status that can be not known, and how each is
// worded.
var (
	commanderPart = part{name: "commander", how: "The game writes it at each login."}
	placePart     = part{
		name:     "place",
		how:      "The game writes it at each login and at each jump.",
		arriving: "The game writes it about a minute into a login; ask again then.",
	}
	shipPart = part{
		name:     "ship",
		how:      "The game writes it at each login aboard a ship, and when the player boards or changes ship.",
		arriving: "The game writes it as the login loads; ask again in a moment.",
	}
	creditsPart = part{
		name:     "credits",
		how:      "The game writes them at each login.",
		arriving: "The game writes them as the login loads; ask again in a moment.",
	}
	legalStatePart = part{
		name:       "legal_state",
		how:        "Start the game; it writes the legal state while it runs.",
		notWritten: "The game writes it only while it runs, and it has not written it, or its Status.json could not be used; the warnings say why when there is a reason.",
	}
)

// shipLoadoutHow is what makes the game name the ship again.
const shipLoadoutHow = "The game writes it with the ship's loadout: at the next login aboard the ship, or when the player boards it."

// commanderStatusDef returns the tool's Def. The tool reads files on this PC
// only, so it is not open-world.
func commanderStatusDef() toolkit.Def {
	return toolkit.Def{
		Name:        commanderStatusName,
		Description: commanderStatusDescription,
		OpenWorld:   false,
	}
}

func addCommanderStatus(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, commanderStatusDef(), func(ctx context.Context, _ commanderStatusInput) (commanderStatusOutput, error) {
		v, err := ask(ctx, e, t.Status, func(v commander.StatusView) commander.Meta { return v.Meta })
		if err != nil {
			return commanderStatusOutput{}, err
		}
		return statusOutput(v), nil
	})
}

// statusOutput maps a view to the answer, field by field. Only the fields
// named here reach the model.
func statusOutput(v commander.StatusView) commanderStatusOutput {
	var out commanderStatusOutput
	var missing []notKnown

	if v.Commander != "" {
		out.Commander = v.Commander
	} else {
		missing = append(missing, commanderPart.missing(commanderReason(v)))
	}

	if p := v.Place; p.Known == commander.KnownYes {
		out.System = p.System
		if !p.SeenAt.IsZero() {
			out.SystemSeenAt = timestamp(p.SeenAt)
		}
		out.Body, out.Station, out.StationType = p.Body, p.Station, p.StationType
		out.Docked, out.Landed, out.OnFoot = &p.Docked, &p.Landed, &p.OnFoot
	} else {
		missing = append(missing, placePart.missing(p.Known))
	}

	if sh := v.Ship; sh.Known == commander.KnownYes {
		ship, gaps := shipOutOf("ship", sh, commander.TheShipFlown)
		out.Ship = &ship
		missing = append(missing, gaps...)
	} else {
		missing = append(missing, shipPart.missing(sh.Known))
	}

	if c := v.Credits; c.Known == commander.KnownYes {
		amount := c.Amount
		out.Credits = &amount
		if !c.At.IsZero() {
			out.CreditsAsOf = timestamp(c.At)
		}
		out.CreditsSource = creditsFromLogin
		if c.FromStatusFile {
			out.CreditsSource = creditsFromStatusFile
		}
	} else {
		missing = append(missing, creditsPart.missing(c.Known))
	}

	if l := v.LegalState; l.Known == commander.KnownYes {
		out.LegalState = l.Value
	} else {
		missing = append(missing, legalStatePart.missing(l.Known))
	}

	out.envelope = newEnvelope(v.Meta, missing)
	return out
}

// commanderReason is why the commander is not known. A view has no reason
// of its own for the commander: with no login held, every part is missing
// for the one reason the walk ended, and the place carries it.
func commanderReason(v commander.StatusView) commander.Known {
	if k := v.Place.Known; k != commander.KnownYes {
		return k
	}
	return commander.NotInJournals
}

// shipOutOf maps a known ship of whose case to the property prop of the
// answer, and lists the parts of it the journal has not given, each named
// under prop: the one helper that shows a ship with its name and ident.
func shipOutOf(prop string, sh commander.ShipIdentity, whose commander.WhoseShip) (shipOutput, []notKnown) {
	short, idGaps := shortShipOf(prop, sh, whose)
	out := shipOutput{Type: short.Type, TypeCode: sh.TypeCode, ID: short.ID}
	var gaps []notKnown
	name, given := shipNameOut(sh.Name)
	out.Name = name
	if !given {
		gaps = append(gaps, shipFieldMissing(prop, "name", whose))
	}
	if out.Ident = shipIdentOut(sh.Ident); out.Ident == nil {
		gaps = append(gaps, shipFieldMissing(prop, "ident", whose))
	}
	return out, append(gaps, idGaps...)
}

// shortShipOf is what a known ship's type and id are, for every tool that
// shows a ship: the type by the name the journal gives it, or else by its
// code, and the id, listed under prop when the journal has not given it. It
// says nothing of a name or an ident.
func shortShipOf(prop string, sh commander.ShipIdentity, whose commander.WhoseShip) (shortShipOutput, []notKnown) {
	out := shortShipOutput{Type: sh.TypeName}
	if out.Type == "" {
		out.Type = sh.TypeCode
	}
	if !sh.ID.Given {
		return out, []notKnown{shipFieldMissing(prop, "id", whose)}
	}
	out.ID = ptr(uint64(sh.ID.Value))
	return out, nil
}

// shipFieldMissing words a field of a known ship of whose case, shown as prop,
// that the journal has not given. It is "not written yet" of the ship flown,
// as just after a swap; of a ship in storage, which no login still arriving
// writes, it is a part no journal file read gives.
func shipFieldMissing(prop, field string, whose commander.WhoseShip) notKnown {
	notWritten := ""
	if whose == commander.ShipInStorage {
		notWritten = storedShipNotGiven
	}
	return part{name: prop + "." + field, how: shipLoadoutHow, notWritten: notWritten}.missing(commander.NotWrittenYet)
}

// shortShipFlown is the ship property of an answer whose figures are of the
// ship the player flies, by type and id alone, with what to list in not_known:
// the ship when it is not known, and nil is then its property, or its id.
func shortShipFlown(sh commander.ShipIdentity) (*shortShipOutput, []notKnown) {
	if sh.Known != commander.KnownYes {
		return nil, []notKnown{shipPart.missing(sh.Known)}
	}
	ship, gaps := shortShipOf("ship", sh, commander.TheShipFlown)
	return &ship, gaps
}

// shipNameOut decides what an answer shows of a ship's name, for every tool
// that shows one: the name when the ship has one; nothing when it has none,
// which commander holds as given and empty; nothing when the journals have
// not said. given says whether they have, so that a part shows a name not
// known in not_known and a ship with none not at all. A name of only spaces
// is shown as none: an answer never holds one.
func shipNameOut(name commander.Opt[string]) (shown *string, given bool) {
	return nonBlank(name), name.Given
}

// shipIdentOut returns what an answer shows of a ship's ident: the ident when
// the journals have given one, and nothing otherwise. An ident that is empty
// or only spaces is no ident: an answer never holds one.
func shipIdentOut(ident commander.Opt[string]) *string { return nonBlank(ident) }

// nonBlank returns a pointer to a text that is given and holds a character
// that is not a space, and nil otherwise.
func nonBlank(v commander.Opt[string]) *string {
	if !v.Given || strings.TrimSpace(v.Value) == "" {
		return nil
	}
	text := v.Value
	return &text
}
