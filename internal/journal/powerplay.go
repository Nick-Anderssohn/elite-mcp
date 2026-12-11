package journal

import (
	"encoding/json"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The decoders of the Powerplay lines and of the Reputation line. They follow
// the rules of the decoders in events.go but for one: each requires its time
// alone, and reads every other key it keeps apart, through loosely, so that a
// key the line lacks, or whose value is not of its type, is not given and
// never drops the line. The materials rule rests on that: every Powerplay
// line is decoded, whatever it holds.
//
// A Power is kept as the line names it. A rank is an int, merits and seconds
// are an int64, and a reputation is a float64.

// loosely reads one key's raw value as a T, apart from the rest of its line:
// not given when the line lacks the key, holds null, or holds a value that
// is not a T.
func loosely[T any](raw json.RawMessage) commander.Opt[T] {
	var f field[T]
	if len(raw) == 0 || json.Unmarshal(raw, &f) != nil {
		return commander.Opt[T]{}
	}
	return f.opt()
}

// decodePowerplay decodes a Powerplay line into a PledgeListed.
func decodePowerplay(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		Power       json.RawMessage `json:"Power"`
		Rank        json.RawMessage `json:"Rank"`
		Merits      json.RawMessage `json:"Merits"`
		TimePledged json.RawMessage `json:"TimePledged"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	return []commander.Event{commander.PledgeListed{
		Stamp:          raw.stamp(),
		Power:          loosely[string](raw.Power),
		Rank:           loosely[int](raw.Rank),
		Merits:         loosely[int64](raw.Merits),
		SecondsPledged: loosely[int64](raw.TimePledged),
	}}, true
}

// onePower is a line that names one Power, and nothing else a rule reads.
type onePower struct {
	stamped
	Power json.RawMessage `json:"Power"`
}

// decodePowerplayJoin decodes a PowerplayJoin line into a PledgeJoined.
func decodePowerplayJoin(line []byte) ([]commander.Event, bool) {
	var raw onePower
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	return []commander.Event{commander.PledgeJoined{Stamp: raw.stamp(), Power: loosely[string](raw.Power)}}, true
}

// decodePowerplayLeave decodes a PowerplayLeave line into a PledgeLeft.
func decodePowerplayLeave(line []byte) ([]commander.Event, bool) {
	var raw onePower
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	return []commander.Event{commander.PledgeLeft{Stamp: raw.stamp(), Power: loosely[string](raw.Power)}}, true
}

// decodePowerplayDefect decodes a PowerplayDefect line into a PledgeDefected.
func decodePowerplayDefect(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		FromPower json.RawMessage `json:"FromPower"`
		ToPower   json.RawMessage `json:"ToPower"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	return []commander.Event{commander.PledgeDefected{
		Stamp:     raw.stamp(),
		FromPower: loosely[string](raw.FromPower),
		ToPower:   loosely[string](raw.ToPower),
	}}, true
}

// decodePowerplayMerits decodes a PowerplayMerits line into a MeritsGained.
func decodePowerplayMerits(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		Power        json.RawMessage `json:"Power"`
		MeritsGained json.RawMessage `json:"MeritsGained"`
		TotalMerits  json.RawMessage `json:"TotalMerits"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	return []commander.Event{commander.MeritsGained{
		Stamp:  raw.stamp(),
		Power:  loosely[string](raw.Power),
		Gained: loosely[int64](raw.MeritsGained),
		Total:  loosely[int64](raw.TotalMerits),
	}}, true
}

// decodePowerplayRank decodes a PowerplayRank line into a
// PowerplayRankChanged.
func decodePowerplayRank(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		Power json.RawMessage `json:"Power"`
		Rank  json.RawMessage `json:"Rank"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	return []commander.Event{commander.PowerplayRankChanged{
		Stamp: raw.stamp(),
		Power: loosely[string](raw.Power),
		Rank:  loosely[int](raw.Rank),
	}}, true
}

// decodeReputation decodes a Reputation line into a ReputationListed.
func decodeReputation(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		Empire      json.RawMessage `json:"Empire"`
		Federation  json.RawMessage `json:"Federation"`
		Alliance    json.RawMessage `json:"Alliance"`
		Independent json.RawMessage `json:"Independent"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	return []commander.Event{commander.ReputationListed{
		Stamp:       raw.stamp(),
		Empire:      loosely[float64](raw.Empire),
		Federation:  loosely[float64](raw.Federation),
		Alliance:    loosely[float64](raw.Alliance),
		Independent: loosely[float64](raw.Independent),
	}}, true
}
