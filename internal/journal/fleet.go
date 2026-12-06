package journal

import (
	"encoding/json"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The decoders of the lines of the player's fleet: the two lists of what is
// in storage, and the ship and module lines that change it between two
// lists. They follow the rules of the decoders in events.go. Sale and
// purchase prices are never read, nor are the keys that name the ship flown
// on a module line, which no rule of storage uses.

// decodeStoredShips decodes a StoredShips line into a StoredShipsListed.
// Both lists are required, since the line replaces every ship held, and
// each ship's id and type.
func decodeStoredShips(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		listedAt
		ShipsHere   field[[]rawListedShip] `json:"ShipsHere"`
		ShipsRemote field[[]rawListedShip] `json:"ShipsRemote"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.ShipsHere, raw.ShipsRemote) {
		return nil, false
	}
	here, ok := listedShips(raw.ShipsHere.Value)
	if !ok {
		return nil, false
	}
	remote, ok := listedShips(raw.ShipsRemote.Value)
	if !ok {
		return nil, false
	}
	return []commander.Event{commander.StoredShipsListed{
		Stamp:       raw.stamp(),
		StationName: raw.StationName.opt(),
		System:      raw.StarSystem.opt(),
		MarketID:    raw.MarketID.opt(),
		Here:        here,
		Remote:      remote,
	}}, true
}

// rawListedShip is one ship of a StoredShips line. ShipID and ShipType are
// required; the keys from StarSystem on are a remote ship's.
type rawListedShip struct {
	ShipID            field[commander.ShipID]   `json:"ShipID"`
	ShipType          field[string]             `json:"ShipType"`
	ShipTypeLocalised field[string]             `json:"ShipType_Localised"`
	Name              field[string]             `json:"Name"`
	Value             field[int64]              `json:"Value"`
	Hot               field[bool]               `json:"Hot"`
	StarSystem        field[string]             `json:"StarSystem"`
	ShipMarketID      field[commander.MarketID] `json:"ShipMarketID"`
	TransferPrice     field[int64]              `json:"TransferPrice"`
	TransferTime      field[int64]              `json:"TransferTime"`
	InTransit         field[bool]               `json:"InTransit"`
}

// listedShips turns the ships of a list into commander's. ok is false when
// a ship lacks its id or its type.
func listedShips(raw []rawListedShip) ([]commander.ListedShip, bool) {
	out := make([]commander.ListedShip, 0, len(raw))
	for _, s := range raw {
		if !required(s.ShipID, s.ShipType) {
			return nil, false
		}
		out = append(out, commander.ListedShip{
			ShipID:        s.ShipID.Value,
			TypeCode:      s.ShipType.Value,
			TypeName:      s.ShipTypeLocalised.opt(),
			Name:          s.Name.opt(),
			Value:         s.Value.opt(),
			Hot:           s.Hot.opt(),
			System:        s.StarSystem.opt(),
			MarketID:      s.ShipMarketID.opt(),
			TransferPrice: s.TransferPrice.opt(),
			TransferTime:  s.TransferTime.opt(),
			InTransit:     s.InTransit.opt(),
		})
	}
	return out, true
}

// decodeStoredModules decodes a StoredModules line into a
// StoredModulesListed. Items is required, since the line replaces every
// module held, and each module's code.
func decodeStoredModules(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		listedAt
		Items field[[]struct {
			storedState
			Name         field[string]             `json:"Name"`
			StorageSlot  field[int]                `json:"StorageSlot"`
			StarSystem   field[string]             `json:"StarSystem"`
			MarketID     field[commander.MarketID] `json:"MarketID"`
			TransferCost field[int64]              `json:"TransferCost"`
			TransferTime field[int64]              `json:"TransferTime"`
			InTransit    field[bool]               `json:"InTransit"`
		}] `json:"Items"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.Items) {
		return nil, false
	}
	items := make([]commander.ListedModule, 0, len(raw.Items.Value))
	for _, it := range raw.Items.Value {
		if !required(it.Name) {
			return nil, false
		}
		items = append(items, commander.ListedModule{
			Name:         it.Name.Value,
			StorageSlot:  it.StorageSlot.opt(),
			System:       it.StarSystem.opt(),
			MarketID:     it.MarketID.opt(),
			TransferCost: it.TransferCost.opt(),
			TransferTime: it.TransferTime.opt(),
			Hot:          it.Hot.opt(),
			InTransit:    it.InTransit.opt(),
			Engineering:  it.engineering(),
		})
	}
	return []commander.Event{commander.StoredModulesListed{
		Stamp:       raw.stamp(),
		StationName: raw.StationName.opt(),
		System:      raw.StarSystem.opt(),
		MarketID:    raw.MarketID.opt(),
		Items:       items,
	}}, true
}

// decodeShipyardBuy decodes a ShipyardBuy line into a ShipBought.
func decodeShipyardBuy(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		oldShip
		ShipType field[string] `json:"ShipType"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.ShipType) {
		return nil, false
	}
	return []commander.Event{commander.ShipBought{
		Stamp:        raw.stamp(),
		TypeCode:     raw.ShipType.Value,
		StoreShipID:  raw.StoreShipID.opt(),
		StoreOldShip: raw.StoreOldShip.opt(),
		SellShipID:   raw.SellShipID.opt(),
		MarketID:     raw.MarketID.opt(),
	}}, true
}

// decodeShipyardSell decodes a ShipyardSell line into a ShipSold.
func decodeShipyardSell(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		SellShipID field[commander.ShipID]   `json:"SellShipID"`
		MarketID   field[commander.MarketID] `json:"MarketID"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.SellShipID) {
		return nil, false
	}
	return []commander.Event{commander.ShipSold{
		Stamp:    raw.stamp(),
		ShipID:   raw.SellShipID.Value,
		MarketID: raw.MarketID.opt(),
	}}, true
}

// decodeSellShipOnRebuy decodes a SellShipOnRebuy line into a ShipSold. The
// game spells its key SellShipId, and names no market.
func decodeSellShipOnRebuy(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		SellShipID field[commander.ShipID] `json:"SellShipId"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.SellShipID) {
		return nil, false
	}
	return []commander.Event{commander.ShipSold{
		Stamp:  raw.stamp(),
		ShipID: raw.SellShipID.Value,
	}}, true
}

// decodeShipyardTransfer decodes a ShipyardTransfer line into a
// ShipTransferStarted.
func decodeShipyardTransfer(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		ShipID       field[commander.ShipID]   `json:"ShipID"`
		ShipType     field[string]             `json:"ShipType"`
		TransferTime field[int64]              `json:"TransferTime"`
		MarketID     field[commander.MarketID] `json:"MarketID"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.ShipID) {
		return nil, false
	}
	return []commander.Event{commander.ShipTransferStarted{
		Stamp:        raw.stamp(),
		ShipID:       raw.ShipID.Value,
		TypeCode:     raw.ShipType.opt(),
		TransferTime: raw.TransferTime.opt(),
		MarketID:     raw.MarketID.opt(),
	}}, true
}

// decodeShipRedeemed decodes a ShipRedeemed line into a ShipRedeemed.
func decodeShipRedeemed(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		ShipType          field[string]           `json:"ShipType"`
		ShipTypeLocalised field[string]           `json:"ShipType_Localised"`
		NewShipID         field[commander.ShipID] `json:"NewShipID"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.ShipType, raw.NewShipID) {
		return nil, false
	}
	return []commander.Event{commander.ShipRedeemed{
		Stamp:    raw.stamp(),
		TypeCode: raw.ShipType.Value,
		TypeName: raw.ShipTypeLocalised.opt(),
		ShipID:   raw.NewShipID.Value,
	}}, true
}

// decodeModuleSellRemote decodes a ModuleSellRemote line into a
// StoredModuleSold.
func decodeModuleSellRemote(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		StorageSlot field[int]    `json:"StorageSlot"`
		SellItem    field[string] `json:"SellItem"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.StorageSlot, raw.SellItem) {
		return nil, false
	}
	return []commander.Event{commander.StoredModuleSold{
		Stamp:       raw.stamp(),
		StorageSlot: raw.StorageSlot.Value,
		SellItem:    raw.SellItem.Value,
	}}, true
}

// decodeFetchRemoteModule decodes a FetchRemoteModule line into a
// StoredModuleFetched.
func decodeFetchRemoteModule(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		StorageSlot  field[int]    `json:"StorageSlot"`
		StoredItem   field[string] `json:"StoredItem"`
		TransferTime field[int64]  `json:"TransferTime"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.StorageSlot, raw.StoredItem) {
		return nil, false
	}
	return []commander.Event{commander.StoredModuleFetched{
		Stamp:        raw.stamp(),
		StorageSlot:  raw.StorageSlot.Value,
		StoredItem:   raw.StoredItem.Value,
		TransferTime: raw.TransferTime.opt(),
	}}, true
}

// decodeModuleBuyAndStore decodes a ModuleBuyAndStore line into a
// ModuleBoughtIntoStorage.
func decodeModuleBuyAndStore(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		BuyItem  field[string]             `json:"BuyItem"`
		MarketID field[commander.MarketID] `json:"MarketID"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.BuyItem) {
		return nil, false
	}
	return []commander.Event{commander.ModuleBoughtIntoStorage{
		Stamp:    raw.stamp(),
		BuyItem:  raw.BuyItem.Value,
		MarketID: raw.MarketID.opt(),
	}}, true
}

// listedAt is the station a StoredShips or StoredModules line was written
// at.
type listedAt struct {
	StationName field[string]             `json:"StationName"`
	StarSystem  field[string]             `json:"StarSystem"`
	MarketID    field[commander.MarketID] `json:"MarketID"`
}

// oldShip is what a ShipyardSwap or ShipyardBuy line says of the ship flown
// before, stored or sold, and the market of the shipyard.
type oldShip struct {
	StoreShipID  field[commander.ShipID]   `json:"StoreShipID"`
	StoreOldShip field[string]             `json:"StoreOldShip"`
	SellShipID   field[commander.ShipID]   `json:"SellShipID"`
	MarketID     field[commander.MarketID] `json:"MarketID"`
}
