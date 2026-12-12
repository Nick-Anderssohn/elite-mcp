package journal

import (
	"encoding/json"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The decoders of the mission lines. They follow the rules of the decoders in
// events.go: each requires the time and the mission's id, and reads only the
// keys its event keeps.
//
// No field that can name a pilot is read: Target, which on an assassination
// mission is the pilot to kill, has no key here, so it is never decoded.
//
// The Missions line, which ends a login, is the one exception to the rule
// that a line lacking a field it keeps is dropped: it is decoded with its
// time alone, so that it always ends the login, and its lists are read
// apart. A list it lacks, or one that cannot be read, leaves the lists not
// given, and the line changes no mission.

// rawListedMission is one mission of a login's list. Its id is required. Its
// Name_Localised, the title, is read through displayText, so that no value
// of it leaves the lists not given.
type rawListedMission struct {
	MissionID     field[commander.MissionID] `json:"MissionID"`
	Name          field[string]              `json:"Name"`
	NameLocalised json.RawMessage            `json:"Name_Localised"`
	Expires       field[int64]               `json:"Expires"`
}

// decodeMissions decodes a Missions line into a LoginListsArrived, with its
// three lists when it holds them all.
func decodeMissions(line []byte) ([]commander.Event, bool) {
	var raw stamped
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	return []commander.Event{commander.LoginListsArrived{Stamp: raw.stamp(), Missions: missionLists(line)}}, true
}

// missionLists reads the three lists of a Missions line. They are not given
// when the line lacks one, or one cannot be read: a value of the wrong type,
// or a mission without its id.
func missionLists(line []byte) commander.Opt[commander.MissionLists] {
	var raw struct {
		Active   field[[]rawListedMission] `json:"Active"`
		Failed   field[[]rawListedMission] `json:"Failed"`
		Complete field[[]rawListedMission] `json:"Complete"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Active, raw.Failed, raw.Complete) {
		return commander.Opt[commander.MissionLists]{}
	}
	var out commander.MissionLists
	for _, l := range []struct {
		raw []rawListedMission
		out *[]commander.ListedMission
	}{{raw.Active.Value, &out.Active}, {raw.Failed.Value, &out.Failed}, {raw.Complete.Value, &out.Complete}} {
		*l.out = make([]commander.ListedMission, 0, len(l.raw))
		for _, m := range l.raw {
			if !required(m.MissionID) {
				return commander.Opt[commander.MissionLists]{}
			}
			*l.out = append(*l.out, commander.ListedMission{
				ID: m.MissionID.Value, Name: m.Name.opt(), Title: displayText(m.NameLocalised), SecondsLeft: m.Expires.opt(),
			})
		}
	}
	return commander.Some(out)
}

// decodeMissionAccepted decodes a MissionAccepted line.
func decodeMissionAccepted(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		MissionID             field[commander.MissionID] `json:"MissionID"`
		Name                  field[string]              `json:"Name"`
		LocalisedName         field[string]              `json:"LocalisedName"`
		Faction               field[string]              `json:"Faction"`
		DestinationSystem     field[string]              `json:"DestinationSystem"`
		DestinationStation    field[string]              `json:"DestinationStation"`
		DestinationSettlement field[string]              `json:"DestinationSettlement"`
		Expiry                field[time.Time]           `json:"Expiry"`
		Reward                field[int64]               `json:"Reward"`
		Commodity             field[string]              `json:"Commodity"`
		CommodityLocalised    field[string]              `json:"Commodity_Localised"`
		Count                 field[int]                 `json:"Count"`
		KillCount             field[int]                 `json:"KillCount"`
		TargetType            field[string]              `json:"TargetType"`
		TargetTypeLocalised   field[string]              `json:"TargetType_Localised"`
		TargetFaction         field[string]              `json:"TargetFaction"`
		Wing                  field[bool]                `json:"Wing"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.MissionID) {
		return nil, false
	}
	expiry := raw.Expiry.opt()
	expiry.Value = expiry.Value.UTC()
	return []commander.Event{commander.MissionAccepted{
		Stamp:                 raw.stamp(),
		ID:                    raw.MissionID.Value,
		Name:                  raw.Name.opt(),
		Title:                 raw.LocalisedName.opt(),
		Faction:               raw.Faction.opt(),
		DestinationSystem:     raw.DestinationSystem.opt(),
		DestinationStation:    raw.DestinationStation.opt(),
		DestinationSettlement: raw.DestinationSettlement.opt(),
		Expiry:                expiry,
		Reward:                raw.Reward.opt(),
		Commodity:             raw.Commodity.opt(),
		CommodityName:         raw.CommodityLocalised.opt(),
		Count:                 raw.Count.opt(),
		KillCount:             raw.KillCount.opt(),
		TargetType:            raw.TargetType.opt(),
		TargetTypeName:        raw.TargetTypeLocalised.opt(),
		TargetFaction:         raw.TargetFaction.opt(),
		Wing:                  raw.Wing.opt(),
	}}, true
}

// missionEnd returns the decoder of a line that ends a mission the way how:
// MissionFailed and MissionAbandoned.
func missionEnd(how commander.MissionEnd) decoder {
	return func(line []byte) ([]commander.Event, bool) {
		var raw struct {
			stamped
			MissionID field[commander.MissionID] `json:"MissionID"`
		}
		if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.MissionID) {
			return nil, false
		}
		return []commander.Event{commander.MissionEnded{Stamp: raw.stamp(), ID: raw.MissionID.Value, How: how}}, true
	}
}

// decodeMissionRedirected decodes a MissionRedirected line. The old
// destination is not read: the state holds it.
func decodeMissionRedirected(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		MissionID             field[commander.MissionID] `json:"MissionID"`
		NewDestinationSystem  field[string]              `json:"NewDestinationSystem"`
		NewDestinationStation field[string]              `json:"NewDestinationStation"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.MissionID) {
		return nil, false
	}
	return []commander.Event{commander.MissionRedirected{
		Stamp:      raw.stamp(),
		ID:         raw.MissionID.Value,
		NewSystem:  raw.NewDestinationSystem.opt(),
		NewStation: raw.NewDestinationStation.opt(),
	}}, true
}

// decodeCargoDepot decodes a CargoDepot line into a MissionCargoMoved.
func decodeCargoDepot(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		MissionID           field[commander.MissionID] `json:"MissionID"`
		ItemsCollected      field[int]                 `json:"ItemsCollected"`
		ItemsDelivered      field[int]                 `json:"ItemsDelivered"`
		TotalItemsToDeliver field[int]                 `json:"TotalItemsToDeliver"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.MissionID) {
		return nil, false
	}
	return []commander.Event{commander.MissionCargoMoved{
		Stamp:     raw.stamp(),
		ID:        raw.MissionID.Value,
		Collected: raw.ItemsCollected.opt(),
		Delivered: raw.ItemsDelivered.opt(),
		Total:     raw.TotalItemsToDeliver.opt(),
	}}, true
}
