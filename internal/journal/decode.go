package journal

import (
	"encoding/json"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// decoder turns one raw line into the events it reports, in commander's
// vocabulary: none for a line that holds nothing a rule uses, such as an
// EngineerContribution of credits, and two for an engineering roll, which
// changes a module and spends materials, and for a completed mission, which
// rewards materials and ends the mission. ok is false when the line lacks a
// field the decoder requires
// or holds a value of the wrong type; the reader then counts the line as
// dropped. A decoder returns no error, so that nothing of the line can
// leave the package in one.
//
// A decoder requires only the fields a rule cannot work without. Every
// other field it keeps is a field[T] turned into a commander.Opt: absent,
// it is "not given", never a reason to drop the line. It reads only the
// fields its event keeps: the other keys of the line are never decoded.
type decoder func(line []byte) (events []commander.Event, ok bool)

// decoders is the one table from an event name to its decoder. A line whose
// event is not here is skipped without being parsed.
//
// Later cycles add rows here and change nothing else in the reader. No row
// is ever added for a chat, friends or wing line: having no decoder is what
// keeps those lines out. A line that can name another player, such as Died
// with its KillerName, Bounty with its PilotName or CommitCrime with its
// Victim, is decoded only into fields that never do.
var decoders = map[string]decoder{
	"Commander":        decodeCommander,
	"LoadGame":         decodeLoadGame,
	"Location":         decodeLocation,
	"FSDJump":          decodeFSDJump,
	"CarrierJump":      decodeCarrierJump,
	"Docked":           decodeDocked,
	"Undocked":         decodeUndocked,
	"SupercruiseEntry": decodeSupercruiseEntry,
	"SupercruiseExit":  decodeSupercruiseExit,
	"ApproachBody":     decodeApproachBody,
	"LeaveBody":        decodeLeaveBody,
	"Touchdown":        decodeTouchdown,
	"Liftoff":          decodeLiftoff,
	"Embark":           decodeEmbark,
	"Disembark":        decodeDisembark,
	"Died":             timeOnly(func(s commander.Stamp) commander.Event { return commander.Died{Stamp: s} }),
	"Resurrect":        timeOnly(func(s commander.Stamp) commander.Event { return commander.Resurrected{Stamp: s} }),
	"Shutdown":         timeOnly(func(s commander.Stamp) commander.Event { return commander.GameClosed{Stamp: s} }),
	"Missions":         decodeMissions,
	"Loadout":          decodeLoadout,
	"ShipyardSwap":     decodeShipyardSwap,
	"ShipyardNew":      decodeShipyardNew,
	"SetUserShipName":  decodeSetUserShipName,
	"EngineerCraft":    decodeEngineerCraft,
	"ModuleBuy":        decodeModuleBuy,
	"ModuleSell":       decodeModuleSell,
	"ModuleSwap":       decodeModuleSwap,
	"ModuleStore":      decodeModuleStore,
	"MassModuleStore":  decodeMassModuleStore,
	"ModuleRetrieve":   decodeModuleRetrieve,

	"StoredShips":       decodeStoredShips,
	"StoredModules":     decodeStoredModules,
	"ShipyardBuy":       decodeShipyardBuy,
	"ShipyardSell":      decodeShipyardSell,
	"SellShipOnRebuy":   decodeSellShipOnRebuy,
	"ShipyardTransfer":  decodeShipyardTransfer,
	"ShipRedeemed":      decodeShipRedeemed,
	"ModuleSellRemote":  decodeModuleSellRemote,
	"FetchRemoteModule": decodeFetchRemoteModule,
	"ModuleBuyAndStore": decodeModuleBuyAndStore,

	"Materials":            decodeMaterials,
	"MaterialCollected":    oneMaterial(adds),
	"MaterialDiscarded":    oneMaterial(spends),
	"MaterialTrade":        decodeMaterialTrade,
	"EngineerContribution": decodeEngineerContribution,
	"Synthesis":            decodeSynthesis,
	"TechnologyBroker":     decodeMaterialsSpent,
	"ScientificResearch":   oneMaterial(spends),
	"MissionCompleted":     decodeMissionCompleted,

	"Cargo": decodeCargo,

	"EngineerProgress": decodeEngineerProgress,

	"Rank":      decodeRank,
	"Progress":  decodeProgress,
	"Promotion": decodePromotion,

	"MissionAccepted":   decodeMissionAccepted,
	"MissionFailed":     missionEnd(commander.MissionWasFailed),
	"MissionAbandoned":  missionEnd(commander.MissionWasAbandoned),
	"MissionRedirected": decodeMissionRedirected,
	"CargoDepot":        decodeCargoDepot,

	"Bounty":          decodeBounty,
	"FactionKillBond": decodeBond,
	"CapShipBond":     decodeBond,
	"RedeemVoucher":   decodeRedeemVoucher,

	// The Powerplay lines and the reputation with the superpowers, in
	// powerplay.go. Each requires its time alone. The other Powerplay lines
	// have no row.
	"Powerplay":       decodePowerplay,
	"PowerplayJoin":   decodePowerplayJoin,
	"PowerplayLeave":  decodePowerplayLeave,
	"PowerplayDefect": decodePowerplayDefect,
	"PowerplayMerits": decodePowerplayMerits,
	"PowerplayRank":   decodePowerplayRank,
	"Reputation":      decodeReputation,

	// One signal of a system, in signals.go. It requires its time alone,
	// and never reads the name of a carrier, which is another player's.
	"FSSSignalDiscovered": decodeSignal,

	// The crime and payment lines, in crimes.go. Each requires its time
	// alone, and none reads a crime's Victim, which can name a pilot.
	// CrimeVictim, a crime against the player, has no row.
	"CommitCrime":       decodeCommitCrime,
	"PayFines":          payment(commander.CrimeFine),
	"PayBounties":       payment(commander.CrimeBounty),
	"CrimeConfirm":      crimeRecorded(commander.CrimeConfirmLine),
	"CrimeBountyPayoff": crimeRecorded(commander.CrimeBountyPayoffLine),
	"Surrender":         crimeRecorded(commander.SurrenderLine),

	// The market trade lines, in trades.go. Each requires its time, the
	// commodity, the count and the line's figures; the marks of a sale and
	// the display name are read apart.
	"MarketBuy":  decodeMarketBuy,
	"MarketSell": decodeMarketSell,

	// The exobiology lines, in exobiology.go. A scan requires its time, its
	// ScanType, its Species, its SystemAddress and its Body; a sale its
	// BioData, each item whole; a mapping its SystemAddress and BodyID, its
	// Genuses read apart. No Scan line has a row.
	"ScanOrganic":     decodeScanOrganic,
	"SellOrganicData": decodeSellOrganicData,
	"SAASignalsFound": decodeSAASignalsFound,

	// The game's lifetime statistics of the player, in statistics.go. The
	// line requires its time alone, and keeps every section and figure it
	// holds, under the game's own names.
	"Statistics": decodeStatistics,
}

// decodeLine decodes one line through the table. known is false for a line
// whose event has no decoder; ok is false for a line that could not be
// decoded: one that is not a JSON object, has no event name, or that its
// decoder refused.
func decodeLine(line []byte) (events []commander.Event, known, ok bool) {
	name, ok := eventName(line)
	return decodeNamed(line, name, ok)
}

// decodeNamed is decodeLine for a line whose event name has been read:
// named is false when the line has none.
func decodeNamed(line []byte, name string, named bool) (events []commander.Event, known, ok bool) {
	if !named {
		return nil, true, false
	}
	decode, known := decoders[name]
	if !known {
		return nil, false, true
	}
	events, ok = decode(line)
	return events, true, ok
}

// decodeCommander decodes a Commander line into a Login.
func decodeCommander(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		FID  field[string] `json:"FID"`
		Name field[string] `json:"Name"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.Name) {
		return nil, false
	}
	return []commander.Event{commander.Login{
		Stamp:     raw.stamp(),
		AccountID: raw.FID.opt(),
		Name:      raw.Name.Value,
	}}, true
}
