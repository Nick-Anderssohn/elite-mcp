package journal

import (
	"encoding/json"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The decoder of the engineer progress line. It follows the rules of the
// decoders in events.go.
//
// The game writes one event name, EngineerProgress, in two forms: at every
// login, a list of the player's progress with every engineer they have dealt
// with, under the Engineers key; and between logins, a line for one engineer
// with what changed. The decoder tells them apart by the Engineers key. Only
// the engineer's id is required, in either form: engineers are matched by
// id, and every other field may be left out.

// rawEngineer is the progress a line gives with one engineer: an entry of a
// list, or the fields of a single line.
type rawEngineer struct {
	Engineer     field[string]               `json:"Engineer"`
	EngineerID   field[commander.EngineerID] `json:"EngineerID"`
	Progress     field[string]               `json:"Progress"`
	Rank         field[int]                  `json:"Rank"`
	RankProgress field[int]                  `json:"RankProgress"`
}

// report returns the engineer's progress. ok is false when the id is not
// given.
func (r rawEngineer) report() (commander.EngineerReport, bool) {
	if !required(r.EngineerID) {
		return commander.EngineerReport{}, false
	}
	return commander.EngineerReport{
		ID:           r.EngineerID.Value,
		Name:         r.Engineer.opt(),
		Stage:        r.Progress.opt(),
		Rank:         r.Rank.opt(),
		RankProgress: r.RankProgress.opt(),
	}, true
}

// decodeEngineerProgress decodes an EngineerProgress line: into an
// EngineersListed when it has an Engineers list, and into an EngineerUpdated
// otherwise.
func decodeEngineerProgress(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		Engineers field[[]field[rawEngineer]] `json:"Engineers"`
		rawEngineer
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	if !raw.Engineers.Given {
		r, ok := raw.report()
		if !ok {
			return nil, false
		}
		return []commander.Event{commander.EngineerUpdated{Stamp: raw.stamp(), EngineerReport: r}}, true
	}
	list := make([]commander.EngineerReport, 0, len(raw.Engineers.Value))
	for _, entry := range raw.Engineers.Value {
		if !entry.Given {
			return nil, false
		}
		r, ok := entry.Value.report()
		if !ok {
			return nil, false
		}
		list = append(list, r)
	}
	return []commander.Event{commander.EngineersListed{Stamp: raw.stamp(), Engineers: list}}, true
}
