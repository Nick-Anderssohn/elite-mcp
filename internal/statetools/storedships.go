package statetools

import (
	"context"
	"fmt"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// storedShipsName is the tool's name.
const storedShipsName = "stored_ships"

// storedShipsDescription is what the model reads to decide when and how to
// call the tool. What the tool does comes first. It says how old the list
// is and what is applied to it, where a transfer is quoted to, which journal
// files are read for it and when a station is named, which names leave the
// PC, what a row's rebuy cost is and where its id goes, and ends with one
// example call.
var storedShipsDescription = "Lists the ships the player has in storage in Elite Dangerous, and where each is: " +
	"its type, name and ident, the system and station it is stored at, or that it is in transit and when it arrives, its value, " +
	"and what a transfer of it costs and how long it takes. " +
	"It also gives, in flying, the ship the player flies, which is never in the list; flying says which ship it is and gives no value for it. " +
	"rebuy_cost_cr is a stored ship's rebuy cost as the game wrote it with that ship's last loadout, and rebuy_as_of says when; " +
	"a ship with no loadout in the journal files read has neither, and not_known says so once. " +
	"The rebuy cost of the ship the player flies is in ship_loadout. " +
	"A ship's id is what ship_loadout and engineering_plan take in ship_id to answer for that ship. " +
	"It reads the game's own journal files on this PC and changes nothing; it calls no outside service. " +
	"The answer holds the ships' names and idents, and these leave the PC with the answer. " +
	"A ship the player has not named has no name in the answer. " +
	"The game writes its list of stored ships only when the player opens a shipyard, " +
	"so the list is as old as the player's last visit to a shipyard, with every later swap, purchase, sale and transfer applied: " +
	"list_as_of says when the game wrote it, and changes_since_list how many later lines are applied. " +
	"A transfer cost and time are what the game quoted for a transfer to the station in transfers_quoted_to, where it wrote the list, " +
	"not to where the player is now; a ship stored since the list, or in transit, has neither. " +
	storedStationSentences +
	"ships is one page of the stored ships, limit at a time; total, page and next_page page through them. " +
	envelopeSentences + "\n" +
	`Example: {}`

// storedShipsInput is the tool's arguments.
type storedShipsInput struct {
	Limit int `json:"limit,omitempty" jsonschema:"Most ships on one page."`
	Page  int `json:"page,omitempty" jsonschema:"Which page of ships, from 0. Keep limit the same from page to page: a page starts at page times limit, so a later page asked with another limit skips or repeats rows."`
}

// storedShipsOutput is the tool's answer. A part that is not known is left
// out and listed in not_known.
type storedShipsOutput struct {
	ListAsOf          string             `json:"list_as_of,omitempty" jsonschema:"When the game last wrote its list of stored ships, at a shipyard, in UTC, RFC 3339."`
	ChangesSinceList  *int               `json:"changes_since_list,omitempty" jsonschema:"How many journal lines written after the list change what is stored; the answer applies each."`
	TransfersQuotedTo *quotedToOutput    `json:"transfers_quoted_to,omitempty" jsonschema:"Where the game wrote the list: every transfer cost and time in the answer is for a transfer to this station, not to where the player is now."`
	Flying            *shipOutput        `json:"flying,omitempty" jsonschema:"The ship the player flies, which is in no list of stored ships."`
	Ships             []storedShipOutput `json:"ships" jsonschema:"One page of the stored ships: those at a station first, by system, station and type; then those in transit. Empty when there are none, or when they are not known."`
	Total             *int               `json:"total,omitempty" jsonschema:"How many ships are stored, on every page. Absent when they are not known."`
	Page              int                `json:"page" jsonschema:"This page, from 0."`
	NextPage          *int               `json:"next_page,omitempty" jsonschema:"The page to ask for next. Absent when there are no more ships."`
	RebuyCostNote     string             `json:"rebuy_cost_note,omitempty" jsonschema:"Present only when a ship listed has a rebuy_cost_cr of 0: what is known of a 0 the game writes, and what makes it write the ship's next loadout."`
	envelope
}

// storedShipOutput is one stored ship.
type storedShipOutput struct {
	Type     string  `json:"type" jsonschema:"The ship's type, by the name the journal gives it, or by its code when the journal gives none."`
	TypeCode string  `json:"type_code,omitempty" jsonschema:"The game's code of the ship's type."`
	Name     *string `json:"name,omitempty" jsonschema:"The ship's name, as the journal last gave it for the ship's id. Absent when the player has not named the ship, and when the journal has given no name for it; a row lists nothing in not_known."`
	Ident    *string `json:"ident,omitempty" jsonschema:"The ship's ident, as the journal last gave it for the ship's id: the player's own, or the one the game gave the ship. Absent when the journal has given none."`
	ID       uint64  `json:"id" jsonschema:"The game's id of the ship among the player's ships. ship_loadout and engineering_plan take it in ship_id."`
	storedPlaceOutput
	ValueCr     *int64 `json:"value_cr,omitempty" jsonschema:"The ship's value in credits, as the game's list gave it. Absent for a ship stored since the list."`
	RebuyCostCR *int64 `json:"rebuy_cost_cr,omitempty" jsonschema:"The ship's rebuy cost in credits, as the game wrote it with the last loadout of the ship that the journal files read hold. Absent when they hold no loadout of the ship, or one that gives no rebuy cost; not_known then says so once for the page. A 0 is the game's own figure, passed on as written; rebuy_cost_note then says what is known of it."`
	RebuyAsOf   string `json:"rebuy_as_of,omitempty" jsonschema:"When the game wrote that loadout, in UTC, RFC 3339. It writes a ship's next loadout when the player leaves outfitting, boards the ship or logs in aboard it. Absent with rebuy_cost_cr."`
}

// The parts of stored_ships that can be not known, and how each is worded.
var (
	storedShipsPart = part{
		name: "ships",
		how:  "The game writes its list of stored ships when the player opens the shipyard at any station.",
	}
	flyingPart = part{name: "flying", how: shipPart.how, arriving: shipPart.arriving}
)

// storedRebuyHow is what makes the game write a stored ship's rebuy cost.
const storedRebuyHow = "The game writes a ship's loadout, with its rebuy cost, when the player boards the ship."

// storedRebuyMissing is the one entry of not_known for the rows of a page
// that have no rebuy cost, whatever their number.
func storedRebuyMissing() notKnown {
	return notKnown{
		Part: "ships[].rebuy_cost_cr",
		Why: fmt.Sprintf("A ship listed without it has no loadout in the journal files read, those of the last %d days, or one that gives no rebuy cost: "+
			"the game writes a ship's rebuy cost only with the ship's loadout.", lookBackDays),
		HowToGetIt: storedRebuyHow,
	}
}

// storedRebuyNote is rebuy_cost_note of stored_ships: what is known of a
// rebuy cost of 0 the game wrote with a stored ship's last loadout. Its
// second sentence is ship_loadout's, rebuyZeroSeen.
const storedRebuyNote = "The game wrote a rebuy cost of 0 with the last loadout of a ship listed. " + rebuyZeroSeen + storedRebuyHow

// storedShipsDef returns the tool's Def. The page's limits and default come
// from commander. The tool reads files on this PC only, so it is not
// open-world.
func storedShipsDef() toolkit.Def {
	return toolkit.Def{
		Name:        storedShipsName,
		Description: storedShipsDescription,
		OpenWorld:   false,
		Props:       storedPageProps(),
	}
}

func addStoredShips(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, storedShipsDef(), func(ctx context.Context, in storedShipsInput) (storedShipsOutput, error) {
		v, err := ask(ctx, e, t.StoredShips, func(v commander.StoredShipsView) commander.Meta { return v.Meta })
		if err != nil {
			return storedShipsOutput{}, err
		}
		return storedShipsOut(v, in), nil
	})
}

// storedShipsOut maps a view to the answer, field by field, with the page
// the arguments ask for and the warnings of the ships it shows. Only the
// fields named here reach the model. The order and every figure are
// commander's.
func storedShipsOut(v commander.StoredShipsView, in storedShipsInput) storedShipsOutput {
	out := storedShipsOutput{Ships: []storedShipOutput{}, Page: in.Page}
	var missing []notKnown

	if sh := v.Flying; sh.Known == commander.KnownYes {
		ship, gaps := shipOutOf("flying", sh, commander.TheShipFlown)
		out.Flying = &ship
		missing = append(missing, gaps...)
	} else {
		missing = append(missing, flyingPart.missing(sh.Known))
	}

	l := v.StoredShips
	if l.Known != commander.KnownYes {
		out.envelope = newEnvelope(v.Meta, append(missing, storedShipsPart.missing(l.Known)))
		return out
	}
	out.ListAsOf = timestamp(l.ListedAt)
	out.ChangesSinceList = ptr(l.ChangesSinceList)
	out.TransfersQuotedTo = quotedToOut(l.QuotedTo)
	out.Total = ptr(len(l.Ships))
	shown, next := pageOf(l.Ships, storedLimit(in.Limit), in.Page)
	withoutRebuy := false
	for _, sh := range shown {
		row := storedShipOut(sh)
		withoutRebuy = withoutRebuy || row.RebuyCostCR == nil
		if row.RebuyCostCR != nil && *row.RebuyCostCR == 0 {
			out.RebuyCostNote = storedRebuyNote
		}
		out.Ships = append(out.Ships, row)
	}
	if withoutRebuy {
		missing = append(missing, storedRebuyMissing())
	}
	out.NextPage = next
	out.envelope = newEnvelope(withWarnings(v.Meta, commander.StoredShipWarnings(shown)...), missing)
	return out
}

// storedShipOut maps one stored ship to its row. A row lists nothing in
// not_known: its name is left out alike when the ship has none and when the
// journals have given none. No row says whether the ship is hot: the game's
// update 4.5.0.0 writes that nowhere.
func storedShipOut(sh commander.StoredShip) storedShipOutput {
	name, _ := shipNameOut(sh.Name)
	row := storedShipOutput{
		Type: sh.TypeName, TypeCode: sh.TypeCode, ID: uint64(sh.ID),
		Name: name, Ident: shipIdentOut(sh.Ident),
		storedPlaceOutput: storedPlaceOut(sh.Place, sh.TransferCost, sh.TransferTime),
		ValueCr:           optPtr(sh.Value),
		RebuyCostCR:       optPtr(sh.Rebuy),
	}
	if sh.RebuyAsOf.Given {
		row.RebuyAsOf = timestamp(sh.RebuyAsOf.Value)
	}
	if row.Type == "" {
		row.Type = sh.TypeCode
	}
	return row
}
