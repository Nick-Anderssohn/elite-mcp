package journal

import (
	"encoding/json"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The decoders of the lines that list, add or spend materials. They follow
// the rules of the decoders in events.go.
//
// This is the one place that knows which line adds and which spends: each
// gives its amounts their sign, and commander sees amounts with a sign only.
//
// The category on a line is never read: no decoder here names a Category
// key, so it is never decoded. A line can leave it out, or write it as
// Elements or as a "$…;" symbol; commander takes a material's category from
// the table, by its symbol.
//
// A line that names no material gives no material event: an
// EngineerContribution of credits or of a commodity, a mission completed
// with no materials rewarded, or a synthesis or an unlock with no list.

// The sign of an amount: what a line adds is positive, what it spends
// negative.
const (
	adds   = 1
	spends = -1
)

// rawAmount is one material of a line: its symbol and its count. Both are
// required.
type rawAmount struct {
	Name  field[string] `json:"Name"`
	Count field[int]    `json:"Count"`
}

// amounts turns a line's list of materials into amounts of the given sign.
// ok is false when a material lacks its symbol or its count.
func amounts(raw field[[]rawAmount], sign int) ([]commander.MaterialAmount, bool) {
	out := make([]commander.MaterialAmount, 0, len(raw.Value))
	for _, m := range raw.Value {
		if !required(m.Name, m.Count) {
			return nil, false
		}
		out = append(out, commander.MaterialAmount{Name: m.Name.Value, Count: sign * m.Count.Value})
	}
	return out, true
}

// changed returns the events of a line that changes the amounts given: one
// MaterialsChanged, or none when the line names no material.
func changed(s commander.Stamp, changes []commander.MaterialAmount) []commander.Event {
	if len(changes) == 0 {
		return nil
	}
	return []commander.Event{commander.MaterialsChanged{Stamp: s, Changes: changes}}
}

// decodeMaterials decodes a Materials line into a MaterialsListed. Its three
// lists are required: a list replaces every count, so one missing would
// read as none held.
func decodeMaterials(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		Raw          field[[]rawAmount] `json:"Raw"`
		Manufactured field[[]rawAmount] `json:"Manufactured"`
		Encoded      field[[]rawAmount] `json:"Encoded"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.Raw, raw.Manufactured, raw.Encoded) {
		return nil, false
	}
	var all []commander.MaterialAmount
	for _, list := range []field[[]rawAmount]{raw.Raw, raw.Manufactured, raw.Encoded} {
		got, ok := amounts(list, adds)
		if !ok {
			return nil, false
		}
		all = append(all, got...)
	}
	return []commander.Event{commander.MaterialsListed{Stamp: raw.stamp(), Materials: all}}, true
}

// oneMaterial returns the decoder of a line that names one material by Name
// with its Count, which it adds or spends: MaterialCollected,
// MaterialDiscarded and ScientificResearch.
func oneMaterial(sign int) decoder {
	return func(line []byte) ([]commander.Event, bool) {
		var raw struct {
			stamped
			rawAmount
		}
		if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.Name, raw.Count) {
			return nil, false
		}
		return changed(raw.stamp(), []commander.MaterialAmount{{Name: raw.Name.Value, Count: sign * raw.Count.Value}}), true
	}
}

// decodeMaterialsSpent decodes a TechnologyBroker line, which spends each
// material of its Materials list, each by Name with its Count. The list may
// be absent; then the line changes no material.
func decodeMaterialsSpent(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		Materials field[[]rawAmount] `json:"Materials"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	return changedBy(raw.stamp(), raw.Materials, spends)
}

// decodeSynthesis decodes a Synthesis line into two events, as a roll gives
// two: the MaterialsChanged that spends each material of its Materials list,
// each by Name with its Count, and the Synthesised that says the spend was a
// synthesis, with the materials as the line lists them. The list may be
// absent or empty; then the line gives neither. Its Name is not read: no
// table names a recipe by it.
func decodeSynthesis(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		Materials field[[]rawAmount] `json:"Materials"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	s := raw.stamp()
	listed, spent, ok := listedAndSpent(raw.Materials, s)
	if !ok {
		return nil, false
	}
	if len(listed) == 0 {
		return nil, true
	}
	return append(spent, commander.Synthesised{Stamp: s, Materials: listed}), true
}

// decodeMissionCompleted decodes a MissionCompleted line into two events: the
// materials it rewarded, each of its MaterialsReward list by Name with its
// Count, and the end of the mission, by its MissionID. The list may be
// absent; then the line changes no material. The id may be absent too; then
// the line ends no mission, and still gives its materials.
func decodeMissionCompleted(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		MissionID       field[commander.MissionID] `json:"MissionID"`
		MaterialsReward field[[]rawAmount]         `json:"MaterialsReward"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	events, ok := changedBy(raw.stamp(), raw.MaterialsReward, adds)
	if !ok {
		return nil, false
	}
	if raw.MissionID.Given {
		events = append(events, commander.MissionEnded{Stamp: raw.stamp(), ID: raw.MissionID.Value, How: commander.MissionWasCompleted})
	}
	return events, true
}

// changedBy returns the events of a line that changes each material of a
// list by its count, with the given sign. ok is false when a material lacks
// its symbol or its count.
func changedBy(s commander.Stamp, list field[[]rawAmount], sign int) ([]commander.Event, bool) {
	got, ok := amounts(list, sign)
	if !ok {
		return nil, false
	}
	return changed(s, got), true
}

// tradeSide is what a MaterialTrade line gives or gets: a material by its
// symbol, and how many. Both are required.
type tradeSide struct {
	Material field[string] `json:"Material"`
	Quantity field[int]    `json:"Quantity"`
}

// decodeMaterialTrade decodes a MaterialTrade line: it spends what it paid
// and adds what it received.
func decodeMaterialTrade(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		Paid     field[tradeSide] `json:"Paid"`
		Received field[tradeSide] `json:"Received"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.Paid, raw.Received) {
		return nil, false
	}
	paid, got := raw.Paid.Value, raw.Received.Value
	if !required(paid.Material, paid.Quantity, got.Material, got.Quantity) {
		return nil, false
	}
	return changed(raw.stamp(), []commander.MaterialAmount{
		{Name: paid.Material.Value, Count: spends * paid.Quantity.Value},
		{Name: got.Material.Value, Count: adds * got.Quantity.Value},
	}), true
}

// decodeEngineerContribution decodes an EngineerContribution line. It
// spends Quantity of Material, and is known as a material's by its Material
// key, not by the spelling of its Type: a line without that key gave the
// engineer credits or a commodity, and changes no material.
func decodeEngineerContribution(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		tradeSide
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	if !raw.Material.Given {
		return nil, true
	}
	if !required(raw.Quantity) {
		return nil, false
	}
	return changed(raw.stamp(), []commander.MaterialAmount{{Name: raw.Material.Value, Count: spends * raw.Quantity.Value}}), true
}

// craftIngredients returns an EngineerCraft line's ingredients, which the
// roll spent: as the line lists them, for the roll to carry, and as the
// MaterialsChanged that spends them. Both are none when it lists none. ok is
// false when an ingredient lacks its symbol or its count.
func craftIngredients(line []byte, s commander.Stamp) (listed []commander.MaterialAmount, spent []commander.Event, ok bool) {
	var raw struct {
		Ingredients field[[]rawAmount] `json:"Ingredients"`
	}
	if json.Unmarshal(line, &raw) != nil {
		return nil, nil, false
	}
	return listedAndSpent(raw.Ingredients, s)
}

// listedAndSpent returns a list of materials a line spent: as the line lists
// them, for the event that says what spent them to carry, and as the
// MaterialsChanged that spends them. Both are none when the list is absent or
// empty. ok is false when a material lacks its symbol or its count.
func listedAndSpent(list field[[]rawAmount], s commander.Stamp) (listed []commander.MaterialAmount, spent []commander.Event, ok bool) {
	listed, ok = amounts(list, adds)
	if !ok {
		return nil, nil, false
	}
	if len(listed) == 0 {
		return nil, nil, true
	}
	changes := make([]commander.MaterialAmount, len(listed))
	for i, m := range listed {
		changes[i] = commander.MaterialAmount{Name: m.Name, Count: spends * m.Count}
	}
	return listed, changed(s, changes), true
}
