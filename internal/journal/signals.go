package journal

import (
	"encoding/json"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The decoder of the FSSSignalDiscovered line, one signal of a system. It
// follows the rules of the Powerplay decoders: it requires its time alone,
// and reads every other key apart, through loosely, so that a key the line
// lacks, or whose value is not of its type, is not given and never drops the
// line. The owner's folder holds thousands of these lines.
//
// Each of the four texts of two keys, the name, the kind of signal source,
// the spawning state and the spawning faction, follows the rule localised
// holds for a system's government: the game's English text, or the symbol
// when the line has no such text. Every text that is empty or only spaces is
// not given; the type and the Powers are otherwise kept as written.
//
// The name is read only for a type commander.SignalNameRead allows: never a
// carrier's, whose name is another player's, nor one of a type the closed
// list lacks, nor one of a line with no type. IsStation is not read: the type
// says what a signal is, and the flag is absent on an outpost.

// decodeSignal decodes an FSSSignalDiscovered line into a SignalDiscovered.
func decodeSignal(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		SystemAddress            json.RawMessage `json:"SystemAddress"`
		SignalType               json.RawMessage `json:"SignalType"`
		SignalName               json.RawMessage `json:"SignalName"`
		SignalNameLocalised      json.RawMessage `json:"SignalName_Localised"`
		USSType                  json.RawMessage `json:"USSType"`
		USSTypeLocalised         json.RawMessage `json:"USSType_Localised"`
		ThreatLevel              json.RawMessage `json:"ThreatLevel"`
		TimeRemaining            json.RawMessage `json:"TimeRemaining"`
		SpawningState            json.RawMessage `json:"SpawningState"`
		SpawningStateLocalised   json.RawMessage `json:"SpawningState_Localised"`
		SpawningFaction          json.RawMessage `json:"SpawningFaction"`
		SpawningFactionLocalised json.RawMessage `json:"SpawningFaction_Localised"`
		SpawningPower            json.RawMessage `json:"SpawningPower"`
		OpposingPower            json.RawMessage `json:"OpposingPower"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	signalType := text(loosely[string](raw.SignalType))
	e := commander.SignalDiscovered{
		Stamp:           raw.stamp(),
		Address:         loosely[commander.SystemAddress](raw.SystemAddress),
		Type:            signalType,
		USSType:         localised(raw.USSTypeLocalised, raw.USSType),
		ThreatLevel:     loosely[int](raw.ThreatLevel),
		SecondsLeft:     loosely[float64](raw.TimeRemaining),
		SpawningState:   localised(raw.SpawningStateLocalised, raw.SpawningState),
		SpawningFaction: localised(raw.SpawningFactionLocalised, raw.SpawningFaction),
		SpawningPower:   text(loosely[string](raw.SpawningPower)),
		OpposingPower:   text(loosely[string](raw.OpposingPower)),
	}
	if signalType.Given && commander.SignalNameRead(signalType.Value) {
		e.Name = localised(raw.SignalNameLocalised, raw.SignalName)
	}
	return []commander.Event{e}, true
}
