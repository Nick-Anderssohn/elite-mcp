package statetools

import (
	"context"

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
	"The answer holds the commander's name and the ship's name and ident, which the player chose, so they leave the PC with the answer. " +
	"game_state says whether the game is closed, starting or open; open can also be a game that crashed, because a crash writes no closing line. " +
	"Credits are as of the last login unless the game is running and has written a newer balance; credits_source says which. " +
	"The legal state is known only while the game runs. " +
	envelopeSentences + "\n" +
	`Example: {}`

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
	LegalState    string      `json:"legal_state,omitempty" jsonschema:"The player's legal state, as the game names it, such as Clean or Wanted."`
	envelope
}

// shipOutput is which ship the player flies.
type shipOutput struct {
	Type     string  `json:"type" jsonschema:"The ship's type, by the name the journal gives it, or by its code when the journal gives none."`
	TypeCode string  `json:"type_code" jsonschema:"The game's code of the ship's type."`
	Name     *string `json:"name,omitempty" jsonschema:"The name the player gave the ship; empty when it has none. Absent when not known."`
	Ident    *string `json:"ident,omitempty" jsonschema:"The ident the player gave the ship; empty when it has none. Absent when not known."`
	ID       *uint64 `json:"id,omitempty" jsonschema:"The game's id of the ship among the player's ships. Absent when not known."`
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
		notWritten: "The game writes it only while it runs, and it has not written it.",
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
		ship, gaps := shipOut(sh)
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

// shipOut maps a known ship to its part of the answer, the property ship,
// and lists the parts of it the journal has not given.
func shipOut(sh commander.ShipIdentity) (shipOutput, []notKnown) {
	return shipOutAs("ship", sh)
}

// shipOutAs maps a known ship to the property prop of the answer, and lists
// the parts of it the journal has not given, each named under prop.
func shipOutAs(prop string, sh commander.ShipIdentity) (shipOutput, []notKnown) {
	gap := func(field string) notKnown {
		return part{name: prop + "." + field, how: shipLoadoutHow}.missing(commander.NotWrittenYet)
	}
	out := shipOutput{Type: sh.TypeName, TypeCode: sh.TypeCode}
	if out.Type == "" {
		out.Type = sh.TypeCode
	}
	var gaps []notKnown
	if sh.Name.Given {
		name := sh.Name.Value
		out.Name = &name
	} else {
		gaps = append(gaps, gap("name"))
	}
	if sh.Ident.Given {
		ident := sh.Ident.Value
		out.Ident = &ident
	} else {
		gaps = append(gaps, gap("ident"))
	}
	if sh.ID.Given {
		id := uint64(sh.ID.Value)
		out.ID = &id
	} else {
		gaps = append(gaps, gap("id"))
	}
	return out, gaps
}
