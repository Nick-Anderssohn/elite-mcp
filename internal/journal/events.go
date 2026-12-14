package journal

import (
	"encoding/json"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The decoders of the table in decode.go, one for each journal line the
// reader decodes. Each reads into a struct that names only the keys its
// event keeps, so every other key of the line, anything naming another
// player among it, is never decoded. Each requires the timestamp and only
// the fields commander declares as required; every other field is a
// field[T] turned into a commander.Opt.
//
// The three place lines, Location, FSDJump and CarrierJump, also give the
// politics of the system, read apart from the place in politics.go: the
// system's allegiance, government, security and controlling faction, its
// Powerplay state, its factions and its conflicts. Of a faction, its name,
// state, government, influence, allegiance, happiness, the player's
// reputation with it and its lists of states are read, and never its
// SquadronFaction, HomeSystem or HappiestSystem.
//
// Docked, Location and CarrierJump also give the station's government, its
// StationGovernment_Localised text or else its StationGovernment symbol,
// through localised, as a system's government is read: both keys are kept as
// raw values, read apart from the rest of the line, so that no value of them
// drops the line or changes what else it decodes. On a CarrierJump the keys
// are those of the journal's documentation and the community's schemas
// alone, and no real line of it has been seen.

// decodeLoadGame decodes a LoadGame line into a GameLoaded.
func decodeLoadGame(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		FID           field[string]           `json:"FID"`
		Commander     field[string]           `json:"Commander"`
		Ship          field[string]           `json:"Ship"`
		ShipLocalised field[string]           `json:"Ship_Localised"`
		ShipID        field[commander.ShipID] `json:"ShipID"`
		ShipName      field[string]           `json:"ShipName"`
		ShipIdent     field[string]           `json:"ShipIdent"`
		Credits       field[int64]            `json:"Credits"`
		Loan          field[int64]            `json:"Loan"`
		StartLanded   field[bool]             `json:"StartLanded"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.Commander, raw.Credits, raw.Loan) {
		return nil, false
	}
	return []commander.Event{commander.GameLoaded{
		Stamp:         raw.stamp(),
		AccountID:     raw.FID.opt(),
		Name:          raw.Commander.Value,
		Vessel:        raw.Ship.opt(),
		VesselName:    raw.ShipLocalised.opt(),
		ShipID:        raw.ShipID.opt(),
		ShipName:      raw.ShipName.opt(),
		ShipIdent:     raw.ShipIdent.opt(),
		Credits:       raw.Credits.Value,
		Loan:          raw.Loan.Value,
		StartedLanded: raw.StartLanded.opt(),
	}}, true
}

// decodeLocation decodes a Location line into a Located.
func decodeLocation(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		place
		station
		StationNameLocalised json.RawMessage `json:"StationName_Localised"` // read through displayText
		OnFoot               field[bool]     `json:"OnFoot"`
		InSRV                field[bool]     `json:"InSRV"`
		Taxi                 field[bool]     `json:"Taxi"`
		Multicrew            field[bool]     `json:"Multicrew"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.StarSystem, raw.SystemAddress) {
		return nil, false
	}
	return []commander.Event{commander.Located{
		Stamp:             raw.stamp(),
		System:            raw.StarSystem.Value,
		Address:           raw.SystemAddress.Value,
		Body:              raw.Body.opt(),
		BodyType:          raw.BodyType.opt(),
		Docked:            raw.Docked.opt(),
		StationName:       raw.StationName.opt(),
		StationText:       displayText(raw.StationNameLocalised),
		StationType:       raw.StationType.opt(),
		MarketID:          raw.MarketID.opt(),
		StationGovernment: raw.government(),
		OnFoot:            raw.OnFoot.opt(),
		InSRV:             raw.InSRV.opt(),
		Taxi:              raw.Taxi.opt(),
		Multicrew:         raw.Multicrew.opt(),
		Politics:          politicsOf(line),
	}}, true
}

// decodeFSDJump decodes an FSDJump line into a Jumped.
func decodeFSDJump(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		place
		Taxi      field[bool] `json:"Taxi"`
		Multicrew field[bool] `json:"Multicrew"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.StarSystem, raw.SystemAddress) {
		return nil, false
	}
	return []commander.Event{commander.Jumped{
		Stamp:     raw.stamp(),
		System:    raw.StarSystem.Value,
		Address:   raw.SystemAddress.Value,
		Body:      raw.Body.opt(),
		BodyType:  raw.BodyType.opt(),
		Taxi:      raw.Taxi.opt(),
		Multicrew: raw.Multicrew.opt(),
		Politics:  politicsOf(line),
	}}, true
}

// decodeCarrierJump decodes a CarrierJump line into a CarrierJumped.
func decodeCarrierJump(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		place
		station
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.StarSystem, raw.SystemAddress) {
		return nil, false
	}
	return []commander.Event{commander.CarrierJumped{
		Stamp:             raw.stamp(),
		System:            raw.StarSystem.Value,
		Address:           raw.SystemAddress.Value,
		Body:              raw.Body.opt(),
		BodyType:          raw.BodyType.opt(),
		Docked:            raw.Docked.opt(),
		StationName:       raw.StationName.opt(),
		StationType:       raw.StationType.opt(),
		MarketID:          raw.MarketID.opt(),
		StationGovernment: raw.government(),
		Politics:          politicsOf(line),
	}}, true
}

// decodeDocked decodes a Docked line into a Docked.
func decodeDocked(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		StarSystem           field[string]                  `json:"StarSystem"`
		SystemAddress        field[commander.SystemAddress] `json:"SystemAddress"`
		StationName          field[string]                  `json:"StationName"`
		StationNameLocalised json.RawMessage                `json:"StationName_Localised"` // read through displayText
		StationType          field[string]                  `json:"StationType"`
		MarketID             field[commander.MarketID]      `json:"MarketID"`
		Taxi                 field[bool]                    `json:"Taxi"`
		Multicrew            field[bool]                    `json:"Multicrew"`
		stationGovernment
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.StationName) {
		return nil, false
	}
	return []commander.Event{commander.Docked{
		Stamp:             raw.stamp(),
		System:            raw.StarSystem.opt(),
		Address:           raw.SystemAddress.opt(),
		StationName:       raw.StationName.Value,
		StationText:       displayText(raw.StationNameLocalised),
		StationType:       raw.StationType.opt(),
		MarketID:          raw.MarketID.opt(),
		StationGovernment: raw.government(),
		Taxi:              raw.Taxi.opt(),
		Multicrew:         raw.Multicrew.opt(),
	}}, true
}

// decodeUndocked decodes an Undocked line into an Undocked.
func decodeUndocked(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		StationName          field[string]             `json:"StationName"`
		StationNameLocalised json.RawMessage           `json:"StationName_Localised"` // read through displayText
		MarketID             field[commander.MarketID] `json:"MarketID"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	return []commander.Event{commander.Undocked{
		Stamp:       raw.stamp(),
		StationName: raw.StationName.opt(),
		StationText: displayText(raw.StationNameLocalised),
		MarketID:    raw.MarketID.opt(),
	}}, true
}

// decodeSupercruiseEntry decodes a SupercruiseEntry line into a
// SupercruiseEntered.
func decodeSupercruiseEntry(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		system
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	return []commander.Event{commander.SupercruiseEntered{
		Stamp:   raw.stamp(),
		System:  raw.StarSystem.opt(),
		Address: raw.SystemAddress.opt(),
	}}, true
}

// decodeSupercruiseExit decodes a SupercruiseExit line into a
// SupercruiseLeft.
func decodeSupercruiseExit(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		place
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	return []commander.Event{commander.SupercruiseLeft{
		Stamp:    raw.stamp(),
		System:   raw.StarSystem.opt(),
		Address:  raw.SystemAddress.opt(),
		Body:     raw.Body.opt(),
		BodyType: raw.BodyType.opt(),
	}}, true
}

// decodeApproachBody decodes an ApproachBody line into a BodyApproached. Its
// BodyID is optional and read as every decoder reads an id: a value of the
// wrong type drops the line.
func decodeApproachBody(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		system
		Body   field[string]           `json:"Body"`
		BodyID field[commander.BodyID] `json:"BodyID"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.Body) {
		return nil, false
	}
	return []commander.Event{commander.BodyApproached{
		Stamp:   raw.stamp(),
		System:  raw.StarSystem.opt(),
		Address: raw.SystemAddress.opt(),
		Body:    raw.Body.Value,
		BodyID:  raw.BodyID.opt(),
	}}, true
}

// decodeLeaveBody decodes a LeaveBody line into a BodyLeft.
func decodeLeaveBody(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		system
		Body field[string] `json:"Body"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	return []commander.Event{commander.BodyLeft{
		Stamp:   raw.stamp(),
		System:  raw.StarSystem.opt(),
		Address: raw.SystemAddress.opt(),
		Body:    raw.Body.opt(),
	}}, true
}

// landing is the part of a Touchdown or Liftoff line that is kept.
type landing struct {
	stamped
	Body             field[string] `json:"Body"`
	PlayerControlled field[bool]   `json:"PlayerControlled"`
	OnStation        field[bool]   `json:"OnStation"`
	OnPlanet         field[bool]   `json:"OnPlanet"`
}

// decodeTouchdown decodes a Touchdown line into a TouchedDown.
func decodeTouchdown(line []byte) ([]commander.Event, bool) {
	var raw landing
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	return []commander.Event{commander.TouchedDown{
		Stamp:            raw.stamp(),
		Body:             raw.Body.opt(),
		PlayerControlled: raw.PlayerControlled.opt(),
		OnStation:        raw.OnStation.opt(),
		OnPlanet:         raw.OnPlanet.opt(),
	}}, true
}

// decodeLiftoff decodes a Liftoff line into a LiftedOff.
func decodeLiftoff(line []byte) ([]commander.Event, bool) {
	var raw landing
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	return []commander.Event{commander.LiftedOff{
		Stamp:            raw.stamp(),
		Body:             raw.Body.opt(),
		PlayerControlled: raw.PlayerControlled.opt(),
		OnStation:        raw.OnStation.opt(),
		OnPlanet:         raw.OnPlanet.opt(),
	}}, true
}

// boarding is the part of an Embark or Disembark line that is kept.
type boarding struct {
	stamped
	system
	SRV         field[bool]               `json:"SRV"`
	Taxi        field[bool]               `json:"Taxi"`
	Multicrew   field[bool]               `json:"Multicrew"`
	OnStation   field[bool]               `json:"OnStation"`
	OnPlanet    field[bool]               `json:"OnPlanet"`
	Body        field[string]             `json:"Body"`
	StationName field[string]             `json:"StationName"`
	StationType field[string]             `json:"StationType"`
	MarketID    field[commander.MarketID] `json:"MarketID"`
}

// decodeEmbark decodes an Embark line into a Boarded.
func decodeEmbark(line []byte) ([]commander.Event, bool) {
	var raw boarding
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	return []commander.Event{commander.Boarded{
		Stamp:       raw.stamp(),
		SRV:         raw.SRV.opt(),
		Taxi:        raw.Taxi.opt(),
		Multicrew:   raw.Multicrew.opt(),
		OnStation:   raw.OnStation.opt(),
		OnPlanet:    raw.OnPlanet.opt(),
		System:      raw.StarSystem.opt(),
		Address:     raw.SystemAddress.opt(),
		Body:        raw.Body.opt(),
		StationName: raw.StationName.opt(),
		StationType: raw.StationType.opt(),
		MarketID:    raw.MarketID.opt(),
	}}, true
}

// decodeDisembark decodes a Disembark line into a Disembarked.
func decodeDisembark(line []byte) ([]commander.Event, bool) {
	var raw boarding
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	return []commander.Event{commander.Disembarked{
		Stamp:       raw.stamp(),
		SRV:         raw.SRV.opt(),
		Taxi:        raw.Taxi.opt(),
		Multicrew:   raw.Multicrew.opt(),
		OnStation:   raw.OnStation.opt(),
		OnPlanet:    raw.OnPlanet.opt(),
		System:      raw.StarSystem.opt(),
		Address:     raw.SystemAddress.opt(),
		Body:        raw.Body.opt(),
		StationName: raw.StationName.opt(),
		StationType: raw.StationType.opt(),
		MarketID:    raw.MarketID.opt(),
	}}, true
}

// decodeShipyardSwap decodes a ShipyardSwap line into a ShipSwitched, with
// what became of the ship flown before.
func decodeShipyardSwap(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		oldShip
		ShipType          field[string]           `json:"ShipType"`
		ShipTypeLocalised field[string]           `json:"ShipType_Localised"`
		ShipID            field[commander.ShipID] `json:"ShipID"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.ShipType, raw.ShipID) {
		return nil, false
	}
	return []commander.Event{commander.ShipSwitched{
		Stamp:        raw.stamp(),
		TypeCode:     raw.ShipType.Value,
		TypeName:     raw.ShipTypeLocalised.opt(),
		ShipID:       raw.ShipID.Value,
		StoreShipID:  raw.StoreShipID.opt(),
		StoreOldShip: raw.StoreOldShip.opt(),
		SellShipID:   raw.SellShipID.opt(),
		MarketID:     raw.MarketID.opt(),
	}}, true
}

// decodeShipyardNew decodes a ShipyardNew line into a ShipSwitched: a ship
// just bought is the ship flown.
func decodeShipyardNew(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		ShipType          field[string]           `json:"ShipType"`
		ShipTypeLocalised field[string]           `json:"ShipType_Localised"`
		NewShipID         field[commander.ShipID] `json:"NewShipID"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.ShipType, raw.NewShipID) {
		return nil, false
	}
	return []commander.Event{commander.ShipSwitched{
		Stamp:    raw.stamp(),
		TypeCode: raw.ShipType.Value,
		TypeName: raw.ShipTypeLocalised.opt(),
		ShipID:   raw.NewShipID.Value,
	}}, true
}

// decodeSetUserShipName decodes a SetUserShipName line into a ShipRenamed.
func decodeSetUserShipName(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		ShipID       field[commander.ShipID] `json:"ShipID"`
		UserShipName field[string]           `json:"UserShipName"`
		UserShipID   field[string]           `json:"UserShipId"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.ShipID) {
		return nil, false
	}
	return []commander.Event{commander.ShipRenamed{
		Stamp:     raw.stamp(),
		ShipID:    raw.ShipID.Value,
		ShipName:  raw.UserShipName.opt(),
		ShipIdent: raw.UserShipID.opt(),
	}}, true
}

// timeOnly returns the decoder of a line whose event keeps only its time.
// It reads the timestamp alone: nothing else of the line, KillerName of a
// Died line among it, is decoded.
func timeOnly(event func(commander.Stamp) commander.Event) decoder {
	return func(line []byte) ([]commander.Event, bool) {
		var raw stamped
		if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
			return nil, false
		}
		return []commander.Event{event(raw.stamp())}, true
	}
}

// system is the system a line names, by name and id.
type system struct {
	StarSystem    field[string]                  `json:"StarSystem"`
	SystemAddress field[commander.SystemAddress] `json:"SystemAddress"`
}

// place is the system and body a line names.
type place struct {
	system
	Body     field[string] `json:"Body"`
	BodyType field[string] `json:"BodyType"`
}

// station is the station a Location or CarrierJump line names, when the
// player is docked.
type station struct {
	Docked      field[bool]               `json:"Docked"`
	StationName field[string]             `json:"StationName"`
	StationType field[string]             `json:"StationType"`
	MarketID    field[commander.MarketID] `json:"MarketID"`
	stationGovernment
}

// stationGovernment is the station's government a Docked, Location or
// CarrierJump line gives, kept as raw values to be read apart: no value of
// either key drops the line.
type stationGovernment struct {
	StationGovernment          json.RawMessage `json:"StationGovernment"`
	StationGovernmentLocalised json.RawMessage `json:"StationGovernment_Localised"` // read through displayText, by localised
}

// government returns the station's government: the _Localised text, or the
// symbol when the line has no such text, as a system's government is read.
func (g stationGovernment) government() commander.Opt[string] {
	return localised(g.StationGovernmentLocalised, g.StationGovernment)
}
