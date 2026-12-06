package journal

import (
	"encoding/json"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The decoders of the rank lines. They follow the rules of the decoders in
// events.go.
//
// The game writes three lines about the pilot ranks, each with one key for
// each ladder it gives: Rank, the rank of every ladder, and Progress, the
// percentage toward the next rank of every ladder, both at every login; and
// Promotion, the new rank of the ladder the player rose on. Only the time is
// required: a ladder the line leaves out is not given.

// rawLadders is the keys of the ladders a rank line may give, each under
// the key the journal writes it, and nothing else of the line.
type rawLadders struct {
	Combat       field[int] `json:"Combat"`
	Trade        field[int] `json:"Trade"`
	Explore      field[int] `json:"Explore"`
	Soldier      field[int] `json:"Soldier"`
	Exobiologist field[int] `json:"Exobiologist"`
	CQC          field[int] `json:"CQC"`
	Federation   field[int] `json:"Federation"`
	Empire       field[int] `json:"Empire"`
}

// ladderFields is the one table from a ladder to its field of rawLadders. A
// test checks that it names every ladder commander lists, once.
var ladderFields = []struct {
	ladder commander.Ladder
	of     func(*rawLadders) field[int]
}{
	{commander.LadderCombat, func(r *rawLadders) field[int] { return r.Combat }},
	{commander.LadderTrade, func(r *rawLadders) field[int] { return r.Trade }},
	{commander.LadderExploration, func(r *rawLadders) field[int] { return r.Explore }},
	{commander.LadderMercenary, func(r *rawLadders) field[int] { return r.Soldier }},
	{commander.LadderExobiologist, func(r *rawLadders) field[int] { return r.Exobiologist }},
	{commander.LadderCQC, func(r *rawLadders) field[int] { return r.CQC }},
	{commander.LadderFederation, func(r *rawLadders) field[int] { return r.Federation }},
	{commander.LadderEmpire, func(r *rawLadders) field[int] { return r.Empire }},
}

// values returns the value of each ladder the line gives.
func (r *rawLadders) values() map[commander.Ladder]int {
	out := map[commander.Ladder]int{}
	for _, l := range ladderFields {
		if f := l.of(r); f.Given {
			out[l.ladder] = f.Value
		}
	}
	return out
}

// decodeLadders reads a rank line: its time and the value of each ladder it
// gives. ok is false when the line has no time or a value is not a whole
// number.
func decodeLadders(line []byte) (commander.Stamp, map[commander.Ladder]int, bool) {
	var raw struct {
		stamped
		rawLadders
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return commander.Stamp{}, nil, false
	}
	return raw.stamp(), raw.values(), true
}

// decodeRank decodes a Rank line into a RanksListed.
func decodeRank(line []byte) ([]commander.Event, bool) {
	s, v, ok := decodeLadders(line)
	if !ok {
		return nil, false
	}
	return []commander.Event{commander.RanksListed{Stamp: s, Ranks: v}}, true
}

// decodeProgress decodes a Progress line into a RankProgressListed.
func decodeProgress(line []byte) ([]commander.Event, bool) {
	s, v, ok := decodeLadders(line)
	if !ok {
		return nil, false
	}
	return []commander.Event{commander.RankProgressListed{Stamp: s, Percent: v}}, true
}

// decodePromotion decodes a Promotion line into a Promoted.
func decodePromotion(line []byte) ([]commander.Event, bool) {
	s, v, ok := decodeLadders(line)
	if !ok {
		return nil, false
	}
	return []commander.Event{commander.Promoted{Stamp: s, Ranks: v}}, true
}
