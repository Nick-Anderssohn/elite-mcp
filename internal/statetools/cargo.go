package statetools

import (
	"context"
	"strconv"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// shipCargoName is the tool's name.
const shipCargoName = "ship_cargo"

// shipCargoDescription is what the model reads to decide when and how to
// call the tool. What the tool does comes first. It says that the hold is the
// ship's and never the SRV's, that capacity_t is as old as the last loadout,
// what powerplayGoodsSentences says of the Powerplay goods, what
// legalStateSentences says of the legal state, and ends with one example
// call.
var shipCargoDescription = "Reports what is in the cargo hold of the ship the player flies in Elite Dangerous: " +
	"each kind of goods with its tons, how many of them are stolen and whether they are for a mission; " +
	"the tons in the hold, the hold's capacity and the room left; the stolen units in all; and the player's legal state. " +
	"It reads the game's own journal files and its Cargo.json on this PC, and changes nothing; it calls no outside service. " +
	"It is the ship's hold, never the SRV's: a cargo list of the SRV is not used. " +
	"The cargo is the game's Cargo.json when that lists the ship's hold and is not older than the journal's last cargo line, " +
	"and otherwise the last journal line that listed the hold; cargo_source says which, and cargo_as_of when it was written. " +
	"capacity_t is the cargo capacity the game wrote with the ship's last loadout, so it is as old as that loadout, which capacity_as_of gives. " +
	"The name of goods is the display name the game wrote beside their code, in the game's language, or the code when the game wrote none. " +
	"At most " + strconv.Itoa(commander.MaxCargoRows) + " kinds of goods are listed, the largest first; kinds_left_out and tons_left_out count the rest. " +
	powerplayGoodsSentences +
	legalStateSentences +
	envelopeSentences + "\n" +
	`Example: {}`

// powerplayGoodsSentences is what ship_cargo says of the Powerplay goods: what
// the list that marks them is, whose it is, and what it does not say. It
// names no Power for a good, no purpose and no risk: the list holds none of
// them, and whether carrying such goods is a risk is the game's rule, which
// the server does not judge.
const powerplayGoodsSentences = "powerplay_good is true for goods whose code is on EDDI's list of the commodities of the game's Powerplay category, which the server bundles, " +
	"and powerplay_total is the units of such goods in the hold, kinds left out included. " +
	"EDDI is a community tool: its list says neither which Power a good belongs to nor what it is for, and it may hold goods the game no longer hands out. " +
	"The server does not judge whether carrying such goods is a risk where the player is; who controls the system the player is in is in current_system_politics. "

// shipCargoInput is the tool's arguments: none.
type shipCargoInput struct{}

// shipCargoOutput is the tool's answer. A part that is not known is left out
// and listed in not_known.
type shipCargoOutput struct {
	Ship           *shortShipOutput   `json:"ship,omitempty" jsonschema:"The ship whose hold this is, by type and id: the ship the player flies, which stays the ship while the player is on foot, in the SRV, in a taxi or in a fighter. Absent and listed in not_known when it is not known."`
	CargoAsOf      string             `json:"cargo_as_of,omitempty" jsonschema:"When the game wrote the cargo listed, in UTC, RFC 3339. It lists the hold in the journal at each login, and writes Cargo.json when the inventory panel is opened aboard the ship or the ship's cargo changes."`
	CargoSource    string             `json:"cargo_source,omitempty" jsonschema:"Where the cargo comes from: cargo_file, the game's Cargo.json; or journal, the last journal line that listed the hold."`
	UsedT          *int               `json:"used_t,omitempty" jsonschema:"The tons in the hold, of every kind of goods, those left out included."`
	CapacityT      *int               `json:"capacity_t,omitempty" jsonschema:"The size of the hold, in tons, as the game wrote it with the ship's last loadout."`
	CapacityAsOf   string             `json:"capacity_as_of,omitempty" jsonschema:"When the game wrote that loadout, in UTC, RFC 3339. It writes the ship's next loadout when the player leaves outfitting, boards the ship or logs in aboard it."`
	RoomT          *int               `json:"room_t,omitempty" jsonschema:"The tons free in the hold: capacity_t minus used_t. Absent when either is not known."`
	Items          *[]cargoItemOutput `json:"items,omitempty" jsonschema:"The goods in the hold, one row for each kind, the largest count first. Empty when the hold is empty. Absent when the cargo is not known."`
	KindsLeftOut   *int               `json:"kinds_left_out,omitempty" jsonschema:"How many kinds of goods the hold holds past the rows listed. Present only then."`
	TonsLeftOut    *int               `json:"tons_left_out,omitempty" jsonschema:"The tons of the kinds left out. Present with kinds_left_out."`
	StolenTotal    *int               `json:"stolen_total,omitempty" jsonschema:"The stolen units in the hold, of every kind of goods."`
	PowerplayTotal *int               `json:"powerplay_total,omitempty" jsonschema:"The units in the hold of goods whose code is on EDDI's list of the commodities of the game's Powerplay category, of every kind of goods, those left out included. Absent when the cargo is not known."`
	LegalState     string             `json:"legal_state,omitempty" jsonschema:"The player's legal state, as the game's own word, passed on unchanged and not explained. The server knows Clean, IllegalCargo, Speeding, Wanted, Hostile, PassengerWanted, Warrant, Allied and Thargoid: Frontier's journal manual lists the first seven, and Allied and Thargoid are in the community's documentation of the journal."`
	envelope
}

// cargoItemOutput is one kind of goods in the hold.
type cargoItemOutput struct {
	Name          string `json:"name" jsonschema:"The display name the game wrote beside the goods' code, in the game's language; the code when it wrote none."`
	Code          string `json:"code" jsonschema:"The game's code of the goods, in lower case."`
	Count         int    `json:"count" jsonschema:"How many units, which are tons."`
	StolenCount   int    `json:"stolen_count" jsonschema:"How many of the units are stolen."`
	ForAMission   bool   `json:"for_a_mission" jsonschema:"Whether the goods are for a mission."`
	PowerplayGood bool   `json:"powerplay_good" jsonschema:"True when the goods' code is on EDDI's list of the commodities of the game's Powerplay category, which the server bundles. False means only that the code is not on that list."`
}

// The values of cargo_source, by where commander took the cargo from.
var cargoSources = map[commander.CargoSource]string{
	commander.CargoFromFile:    "cargo_file",
	commander.CargoFromJournal: "journal",
}

// The parts of ship_cargo that can be not known, and how each is worded.
var (
	cargoPart = part{
		name:       "cargo",
		how:        "Open the inventory panel aboard the ship, or change the ship's cargo: the game then writes Cargo.json.",
		notWritten: "The game has not listed the ship's hold since the player logged in or switched to it, or its Cargo.json could not be used; the warnings say why when there is a reason.",
	}
	capacityTPart = part{
		name:       "capacity_t",
		how:        loadoutHow,
		notWritten: "The game has not written this ship's loadout since the player switched to it or logged in.",
	}
)

// shipCargoDef returns the tool's Def. The tool reads files on this PC only,
// so it is not open-world.
func shipCargoDef() toolkit.Def {
	return toolkit.Def{
		Name:        shipCargoName,
		Description: shipCargoDescription,
		OpenWorld:   false,
	}
}

func addShipCargo(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, shipCargoDef(), func(ctx context.Context, _ shipCargoInput) (shipCargoOutput, error) {
		v, err := ask(ctx, e, t.Cargo, func(v commander.CargoView) commander.Meta { return v.Meta })
		if err != nil {
			return shipCargoOutput{}, err
		}
		return cargoOutput(v), nil
	})
}

// cargoOutput maps a view to the answer, field by field. Only the fields
// named here reach the model. Every sum is commander's.
func cargoOutput(v commander.CargoView) shipCargoOutput {
	var out shipCargoOutput
	var missing []notKnown
	out.Ship, missing = shortShipFlown(v.Ship)

	c := v.Cargo
	if c.Known == commander.KnownYes {
		out.CargoAsOf = timestamp(c.AsOf)
		out.CargoSource = cargoSources[c.Source]
		out.UsedT = ptr(c.UsedT)
		out.StolenTotal = ptr(c.StolenTotal)
		out.PowerplayTotal = ptr(c.PowerplayTotal)
		items := make([]cargoItemOutput, len(c.Items))
		for i, r := range c.Items {
			items[i] = cargoItemOut(r)
		}
		out.Items = &items
		if c.KindsLeftOut > 0 {
			out.KindsLeftOut = ptr(c.KindsLeftOut)
			out.TonsLeftOut = ptr(c.TonsLeftOut)
		}
	} else {
		missing = append(missing, cargoPart.missing(c.Known))
	}

	h := v.Capacity
	if h.Known == commander.KnownYes {
		out.CapacityT = ptr(h.Tons)
		out.CapacityAsOf = timestamp(h.AsOf)
	} else {
		missing = append(missing, capacityTPart.missing(h.Known))
	}

	switch {
	case v.RoomT.Given:
		out.RoomT = ptr(v.RoomT.Value)
	case c.Known == commander.KnownYes && h.Known == commander.KnownYes:
		// Both are known, and the hold holds more than the capacity.
		missing = append(missing, notKnown{
			Part:       "room_t",
			Why:        "The hold holds more tons than the capacity the ship's last loadout gave, so that capacity is older than the cargo.",
			HowToGetIt: loadoutHow,
		})
	}

	if l := v.LegalState; l.Known == commander.KnownYes {
		out.LegalState = l.Value
	} else {
		missing = append(missing, legalStatePart.missing(l.Known))
	}

	out.envelope = newEnvelope(v.Meta, missing)
	return out
}

// cargoItemOut maps one kind of goods to its row: its name is the display
// name the game wrote, or its code.
func cargoItemOut(r commander.CargoRow) cargoItemOutput {
	name := r.Code
	if r.DisplayName.Given && r.DisplayName.Value != "" {
		name = r.DisplayName.Value
	}
	return cargoItemOutput{Name: name, Code: r.Code, Count: r.Count, StolenCount: r.Stolen, ForAMission: r.ForAMission(), PowerplayGood: r.PowerplayGood}
}
