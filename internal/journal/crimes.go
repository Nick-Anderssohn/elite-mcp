package journal

import (
	"encoding/json"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The decoders of the crime lines (CommitCrime, CrimeConfirm,
// CrimeBountyPayoff, Surrender) and of the payment lines (PayFines,
// PayBounties). They follow the rules of the Powerplay decoders: each
// requires its time alone, and reads every other key apart, through loosely,
// so that a key the line lacks, or whose value is not of its type, is not
// given and never drops the line. One line gives one event, whatever it
// holds; the ledger counts a crime line it can read nothing of.
//
// A CommitCrime line is read in both forms the game has written: the old
// form, its own Faction with its Fine or Bounty, and the new form, its
// Jurisdictions list; a line that holds both gives one event with both. The
// keys of the new form, and their places and JSON types, are those the
// community's journal schemas (jixxed/ed-journal-schemas, commit 128c100,
// 2026-12-11) give for update 4.5.0.0; nothing is taken from their lists of
// required keys. A fine and a bounty are whole numbers, 64 bits wide, the
// number the line holds whatever its size or sign.
//
// A faction's name, the Faction of a CommitCrime or payment line and the Name
// of an entry, goes through voucherFaction, the one place that takes the
// game's symbol form of it off.
//
// No field that can name a pilot is read: a crime's Victim and
// Victim_Localised have no key here, and an entry's name is read only when
// its Type is Faction or Power, since the server does not know every kind of
// jurisdiction the game can name. Nor is any other key read: not CrimeType;
// not a payment's Amount, BrokerPercentage, ShipID or Faction_Localised; not
// a payoff's WasGlobalPayoff or MaxTierPaidOff; and not an entry's FactionID,
// PowerID, Hostile or CrimeTier.

// The two Types of an entry whose name is read, compared without regard to
// case.
const (
	jurisdictionFaction = "Faction"
	jurisdictionPower   = "Power"
)

// decodeCommitCrime decodes a CommitCrime line into a CrimeCommitted.
func decodeCommitCrime(line []byte) ([]commander.Event, bool) {
	var raw struct {
		stamped
		Faction       json.RawMessage `json:"Faction"`
		Fine          json.RawMessage `json:"Fine"`
		Bounty        json.RawMessage `json:"Bounty"`
		Jurisdictions json.RawMessage `json:"Jurisdictions"`
	}
	if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
		return nil, false
	}
	return []commander.Event{commander.CrimeCommitted{
		Stamp:         raw.stamp(),
		Faction:       factionName(raw.Faction),
		Fine:          loosely[int64](raw.Fine),
		Bounty:        loosely[int64](raw.Bounty),
		Jurisdictions: jurisdictionsOf(raw.Jurisdictions),
	}}, true
}

// payment returns the decoder of a payment line of the kind it pays: a
// PayFines or PayBounties line into a CrimePaid.
func payment(kind commander.CrimeKind) decoder {
	return func(line []byte) ([]commander.Event, bool) {
		var raw struct {
			stamped
			AllFines json.RawMessage `json:"AllFines"`
			Faction  json.RawMessage `json:"Faction"`
		}
		if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
			return nil, false
		}
		return []commander.Event{commander.CrimePaid{
			Stamp:    raw.stamp(),
			Kind:     kind,
			AllFines: loosely[bool](raw.AllFines),
			Faction:  factionName(raw.Faction),
		}}, true
	}
}

// crimeRecorded returns the decoder of a CrimeConfirm, CrimeBountyPayoff or
// Surrender line, which it names, into a CrimeRecorded.
func crimeRecorded(which commander.CrimeLine) decoder {
	return func(line []byte) ([]commander.Event, bool) {
		var raw struct {
			stamped
			Jurisdictions json.RawMessage `json:"Jurisdictions"`
		}
		if json.Unmarshal(line, &raw) != nil || !required(raw.Timestamp) {
			return nil, false
		}
		return []commander.Event{commander.CrimeRecorded{
			Stamp:         raw.stamp(),
			Line:          which,
			Jurisdictions: jurisdictionsOf(raw.Jurisdictions),
		}}, true
	}
}

// factionName reads a faction's name as a crime or payment line gives it,
// with the game's symbol form taken off; a name that is not a text, or that
// is empty or only spaces, is not given.
func factionName(raw json.RawMessage) commander.Opt[string] {
	name := loosely[string](raw)
	if name.Given {
		name.Value = voucherFaction(name.Value)
	}
	return text(name)
}

// jurisdictionsOf reads a Jurisdictions list: given when its value is a JSON
// array, whatever its length, and not given for any other value. Each entry
// of the array gives one entry, in the line's order.
func jurisdictionsOf(raw json.RawMessage) commander.Opt[[]commander.Jurisdiction] {
	var entries []json.RawMessage
	if !present(raw) || json.Unmarshal(raw, &entries) != nil {
		return commander.Opt[[]commander.Jurisdiction]{}
	}
	out := make([]commander.Jurisdiction, 0, len(entries))
	for _, entry := range entries {
		out = append(out, jurisdictionOf(entry))
	}
	return commander.Some(out)
}

// rawJurisdiction is the raw value of each key of an entry of a
// Jurisdictions list that the reader reads, kept to be read apart.
type rawJurisdiction struct {
	Type            json.RawMessage `json:"Type"`
	Name            json.RawMessage `json:"Name"`
	NameLocalised   json.RawMessage `json:"Name_Localised"`
	Fine            json.RawMessage `json:"Fine"`
	Bounty          json.RawMessage `json:"Bounty"`
	Confirmed       json.RawMessage `json:"Confirmed"`
	ConfirmedFine   json.RawMessage `json:"ConfirmedFine"`
	ConfirmedBounty json.RawMessage `json:"ConfirmedBounty"`
}

// jurisdictionOf reads one entry of a Jurisdictions list. An entry that is
// not a JSON object gives an entry with nothing.
func jurisdictionOf(entry json.RawMessage) commander.Jurisdiction {
	var raw rawJurisdiction
	if json.Unmarshal(entry, &raw) != nil {
		return commander.Jurisdiction{}
	}
	kind := text(loosely[string](raw.Type))
	j := commander.Jurisdiction{
		Type:            kind,
		Fine:            loosely[int64](raw.Fine),
		Bounty:          loosely[int64](raw.Bounty),
		Confirmed:       loosely[bool](raw.Confirmed),
		ConfirmedFine:   loosely[int64](raw.ConfirmedFine),
		ConfirmedBounty: loosely[int64](raw.ConfirmedBounty),
	}
	if kind.Given && (strings.EqualFold(kind.Value, jurisdictionFaction) || strings.EqualFold(kind.Value, jurisdictionPower)) {
		j.Name = jurisdictionName(raw)
	}
	return j
}

// jurisdictionName returns an entry's name: its Name_Localised, through
// displayText, when it gives one, or else its Name, through factionName.
func jurisdictionName(raw rawJurisdiction) commander.Opt[string] {
	if t := displayText(raw.NameLocalised); t.Given {
		return t
	}
	return factionName(raw.Name)
}
