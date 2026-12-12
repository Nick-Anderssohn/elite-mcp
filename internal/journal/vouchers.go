package journal

import (
	"encoding/json"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The decoders of the voucher lines: the awards (Bounty, FactionKillBond,
// CapShipBond) and the redemption (RedeemVoucher). They follow the rules of
// the decoders in events.go: each requires the time and the amount, and
// reads only the keys its event keeps. A faction's name is game data and is
// kept; a line that names none gives an empty name, never a dropped line.
//
// A faction's name goes through voucherFaction, the one place that reads the
// game's symbol form of it: the game names the Pilots' Federation, which pays
// the bonds for Thargoid kills, "$faction_PilotsFederation;" on the bond and
// "PilotsFederation" on its redemption. Both are kept as "PilotsFederation",
// so the redemption takes from the award.
//
// No field that can name a pilot is read: a bounty's Target and PilotName,
// which name who was killed, have no key here, so they are never decoded.
//
// The game writes Bounty in two shapes: for a ship, a Rewards list of each
// faction's reward; for another target, such as a skimmer, one Faction and
// its Reward. RedeemVoucher has two too: a Factions list for bounties, and
// one Faction, with the total, for combat bonds. The decoders tell the shapes
// apart by the list's key.

// rawFactionAmount is one faction's amount in a list of a voucher line: a
// bounty's reward, under Reward, or a redemption's part, under Amount.
type rawFactionAmount struct {
	Faction field[string] `json:"Faction"`
	Reward  field[int64]  `json:"Reward"`
	Amount  field[int64]  `json:"Amount"`
}

// factionAmounts returns the entries of a list, each with the amount the
// list keeps it under. ok is false when an entry is null or lacks its amount.
func factionAmounts(entries []field[rawFactionAmount], amount func(rawFactionAmount) field[int64]) ([]commander.FactionAmount, bool) {
	out := make([]commander.FactionAmount, 0, len(entries))
	for _, e := range entries {
		if !e.Given {
			return nil, false
		}
		a := amount(e.Value)
		if !required(a) {
			return nil, false
		}
		out = append(out, commander.FactionAmount{Faction: voucherFaction(e.Value.Faction.Value), Amount: a.Value})
	}
	return out, true
}

// voucherFaction returns a faction's name as a voucher line gives it, with
// the game's symbol form taken off: "$faction_X;" is "X". Any other name is
// kept as it is. It is the one place that takes the symbol form off: the
// crime and payment lines, in crimes.go, read a faction's name through it
// too.
func voucherFaction(name string) string {
	if inner, ok := strings.CutPrefix(name, "$faction_"); ok {
		if inner, ok = strings.CutSuffix(inner, ";"); ok && inner != "" {
			return inner
		}
	}
	return name
}

// decodeBounty decodes a Bounty line, in either shape, into a VoucherAwarded
// of bounties.
func decodeBounty(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		Rewards field[[]field[rawFactionAmount]] `json:"Rewards"`
		Faction field[string]                    `json:"Faction"`
		Reward  field[int64]                     `json:"Reward"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	var awards []commander.FactionAmount
	if raw.Rewards.Given {
		var ok bool
		if awards, ok = factionAmounts(raw.Rewards.Value, func(r rawFactionAmount) field[int64] { return r.Reward }); !ok {
			return nil, false
		}
	} else {
		if !required(raw.Reward) {
			return nil, false
		}
		awards = []commander.FactionAmount{{Faction: voucherFaction(raw.Faction.Value), Amount: raw.Reward.Value}}
	}
	return []commander.Event{commander.VoucherAwarded{Stamp: raw.stamp(), Kind: commander.VoucherBounty, Awards: awards}}, true
}

// decodeBond decodes a FactionKillBond or a CapShipBond line into a
// VoucherAwarded of combat bonds.
func decodeBond(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		AwardingFaction field[string] `json:"AwardingFaction"`
		Reward          field[int64]  `json:"Reward"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.Reward) {
		return nil, false
	}
	return []commander.Event{commander.VoucherAwarded{
		Stamp:  raw.stamp(),
		Kind:   commander.VoucherCombatBond,
		Awards: []commander.FactionAmount{{Faction: voucherFaction(raw.AwardingFaction.Value), Amount: raw.Reward.Value}},
	}}, true
}

// voucherTypes are the kinds of voucher the ledger keeps, by the word a
// RedeemVoucher line's Type gives, in lower case. Every other word is a kind
// it does not keep.
var voucherTypes = map[string]commander.VoucherKind{
	"bounty":     commander.VoucherBounty,
	"combatbond": commander.VoucherCombatBond,
}

// decodeRedeemVoucher decodes a RedeemVoucher line, in either shape, into a
// VouchersRedeemed. A line with neither a Factions list nor a Faction names
// no faction: it gives no part.
func decodeRedeemVoucher(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		Type             field[string]                    `json:"Type"`
		Amount           field[int64]                     `json:"Amount"`
		Factions         field[[]field[rawFactionAmount]] `json:"Factions"`
		Faction          field[string]                    `json:"Faction"`
		BrokerPercentage field[float64]                   `json:"BrokerPercentage"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp, raw.Type, raw.Amount) {
		return nil, false
	}
	var parts []commander.FactionAmount
	switch {
	case raw.Factions.Given:
		var ok bool
		if parts, ok = factionAmounts(raw.Factions.Value, func(r rawFactionAmount) field[int64] { return r.Amount }); !ok {
			return nil, false
		}
	case raw.Faction.Given:
		parts = []commander.FactionAmount{{Faction: voucherFaction(raw.Faction.Value), Amount: raw.Amount.Value}}
	}
	return []commander.Event{commander.VouchersRedeemed{
		Stamp:         raw.stamp(),
		Kind:          voucherTypes[strings.ToLower(raw.Type.Value)],
		Amount:        raw.Amount.Value,
		BrokerPercent: raw.BrokerPercentage.opt(),
		Parts:         parts,
	}}, true
}
