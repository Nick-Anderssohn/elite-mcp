package journal

import (
	"encoding/json"
	"errors"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The decoders of the Cargo line and of Cargo.json, which list a hold in the
// same shape. They follow the rules of the decoders in events.go.

// rawHold is a hold as a Cargo line and Cargo.json write it: the time, the
// vessel, the tons and the list of goods.
type rawHold struct {
	stamped
	Vessel    field[string]         `json:"Vessel"`
	Count     field[int]            `json:"Count"`
	Inventory field[[]rawCargoItem] `json:"Inventory"`
}

// rawCargoItem is one kind of goods of a Cargo line or of Cargo.json. Its
// code and count are required.
type rawCargoItem struct {
	Name          field[string]              `json:"Name"`
	NameLocalised field[string]              `json:"Name_Localised"`
	MissionID     field[commander.MissionID] `json:"MissionID"`
	Count         field[int]                 `json:"Count"`
	Stolen        field[stolen]              `json:"Stolen"`
}

// stolen is a Stolen value: the game writes how many units are stolen, and
// older versions wrote true or false, for all of them or none. Any other
// value, a negative number or a fraction among them, is of the wrong type.
type stolen struct {
	units int  // the number written
	all   bool // true was written: every unit is stolen
}

// errNotStolen is the error of a Stolen value that is not a count, true or
// false. It holds nothing of the line.
var errNotStolen = errors.New("journal: a Stolen value is not a count, true or false")

// UnmarshalJSON reads a count of units, true or false.
func (s *stolen) UnmarshalJSON(data []byte) error {
	switch string(data) {
	case "true":
		*s = stolen{all: true}
		return nil
	case "false":
		*s = stolen{}
		return nil
	}
	var n int
	if err := json.Unmarshal(data, &n); err != nil || n < 0 {
		return errNotStolen
	}
	*s = stolen{units: n}
	return nil
}

// cargoItems turns a list of goods into commander's. A Stolen of true is
// every unit of the item, and false or none is none. ok is false when an item
// lacks its code or its count.
func cargoItems(raw []rawCargoItem) ([]commander.CargoItem, bool) {
	out := make([]commander.CargoItem, 0, len(raw))
	for _, it := range raw {
		if !required(it.Name, it.Count) {
			return nil, false
		}
		n := it.Stolen.Value.units
		if it.Stolen.Value.all {
			n = it.Count.Value
		}
		out = append(out, commander.CargoItem{
			Name:        it.Name.Value,
			DisplayName: it.NameLocalised.opt(),
			Count:       it.Count.Value,
			Stolen:      n,
			MissionID:   it.MissionID.opt(),
		})
	}
	return out, true
}

// decodeCargo decodes a Cargo line into a CargoListed. Only the time is
// required: the vessel, the count and the list may each be absent, and the
// game leaves the list out of most cargo lines.
func decodeCargo(line []byte) ([]commander.Event, bool) {
	var raw rawHold
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	e := commander.CargoListed{Stamp: raw.stamp(), Vessel: raw.Vessel.opt(), Count: raw.Count.opt()}
	if raw.Inventory.Given {
		items, ok := cargoItems(raw.Inventory.Value)
		if !ok {
			return nil, false
		}
		e.Inventory = commander.Some(items)
	}
	return []commander.Event{e}, true
}
