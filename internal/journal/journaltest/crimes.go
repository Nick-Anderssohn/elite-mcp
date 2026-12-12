package journaltest

import (
	"strings"
	"time"
)

// The builders of the crime lines (CommitCrime, in its old form and its new,
// CrimeConfirm, CrimeBountyPayoff and Surrender), of the payment lines
// (PayFines and PayBounties) and of an entry of a crime line's Jurisdictions
// list. They follow the rules of the builders in lines.go: the game's key
// names, a zero value means the made-up default, Omit leaves keys out, and
// the Unread keys come last. Each also writes keys of the game's own that the
// reader does not read: a crime's Victim, a made-up name, and its CrimeType;
// a payment's Amount, ShipID and, when given, BrokerPercentage; a payoff's
// WasGlobalPayoff and MaxTierPaidOff; an entry's FactionID or PowerID, and,
// when given, its Hostile and CrimeTier.
//
// The factions of the old form are well-known public ones, as in the voucher
// builders. A jurisdiction's default name is made up, and a Power is
// DefaultPower or OtherPower, which do not exist in the game. Every amount is
// made up. A number or a yes-or-no of an entry, and of a line's own Fine,
// Bounty, AllFines, BrokerPercentage, WasGlobalPayoff and MaxTierPaidOff, is a
// field of type any, written as given, so that a test can write a value of a
// type the game never writes; nil writes the default, or no key where the
// field's comment says so.

// The made-up defaults of the crime and payment lines.
const (
	// DefaultCrimeFaction is the faction of a crime or payment line of the
	// old form: a well-known public one.
	DefaultCrimeFaction = "Sol Workers' Party"
	// DefaultCrimeType is a crime line's CrimeType, which the reader never
	// reads.
	DefaultCrimeType = "assault"
	// DefaultCrimeVictim is a crime line's Victim: a made-up pilot, whom the
	// reader never reads.
	DefaultCrimeVictim = "Made Up Victim"
	// DefaultCrimeFine and DefaultCrimeBounty are the amounts a builder
	// writes for a fine and a bounty when it writes one with no value.
	DefaultCrimeFine   = 400
	DefaultCrimeBounty = 1000
	// DefaultCrimePayment is a payment line's Amount, which the reader never
	// reads.
	DefaultCrimePayment = 1250
	// DefaultJurisdiction is the name of an entry of a Jurisdictions list
	// whose Type is Faction: a made-up faction.
	DefaultJurisdiction = "Made Up Jurisdiction"
	// DefaultFactionID and DefaultPowerID are the made-up ids an entry
	// writes as its FactionID or PowerID.
	DefaultFactionID = 75
	DefaultPowerID   = 7
)

// The keys of Every for the three forms of CommitCrime: the old form with a
// fine, the old form with a bounty, and the new form, a Jurisdictions list
// with no top-level Faction, Fine or Bounty.
const (
	EveryCommitCrimeFine          = "CommitCrime" + formSeparator + "fine"
	EveryCommitCrimeBounty        = "CommitCrime" + formSeparator + "bounty"
	EveryCommitCrimeJurisdictions = "CommitCrime" + formSeparator + "jurisdictions"
)

// The two Types of an entry the builders give an id key for.
const (
	jurisdictionFaction = "Faction"
	jurisdictionPower   = "Power"
)

// Jurisdiction is one entry of a crime line's Jurisdictions list. Its keys
// are those the community's journal schemas (jixxed/ed-journal-schemas,
// commit 128c100, 2026-12-11) give for update 4.5.0.0; no such line had been
// seen in a real journal when this builder was written, and its values show
// no rule of the game.
//
// The entry writes FactionID when its Type is Faction, PowerID when it is
// Power, both compared without regard to case, and neither for another Type.
type Jurisdiction struct {
	Type          string // "" means "Faction"; Empty writes an empty text
	Name          string // "" means DefaultJurisdiction, or DefaultPower for a Power; Empty writes an empty name
	NameLocalised string // written only when given; Empty writes an empty text
	ID            any    // the FactionID or PowerID; nil means DefaultFactionID or DefaultPowerID
	// Each of these is written only when given, as given.
	Fine, Bounty, Confirmed, Hostile, ConfirmedBounty, ConfirmedFine, CrimeTier any
	Omit                                                                        []string
}

// Entry returns the entry, as a JSON object.
func (j Jurisdiction) Entry() string {
	kind := orText(j.Type, jurisdictionFaction)
	name := DefaultJurisdiction
	if strings.EqualFold(kind, jurisdictionPower) {
		name = DefaultPower
	}
	fields := []KeyValue{{"Type", kind}, {"Name", orText(j.Name, name)}}
	if j.NameLocalised != "" {
		fields = append(fields, KeyValue{"Name_Localised", orText(j.NameLocalised, "")})
	}
	switch {
	case strings.EqualFold(kind, jurisdictionFaction):
		fields = append(fields, KeyValue{"FactionID", orAny(j.ID, DefaultFactionID)})
	case strings.EqualFold(kind, jurisdictionPower):
		fields = append(fields, KeyValue{"PowerID", orAny(j.ID, DefaultPowerID)})
	}
	for _, kv := range []KeyValue{
		{"Fine", j.Fine}, {"Bounty", j.Bounty}, {"Confirmed", j.Confirmed}, {"Hostile", j.Hostile},
		{"ConfirmedBounty", j.ConfirmedBounty}, {"ConfirmedFine", j.ConfirmedFine}, {"CrimeTier", j.CrimeTier},
	} {
		if kv.Value != nil {
			fields = append(fields, kv)
		}
	}
	return object(j.Omit, fields...)
}

// jurisdictions writes a Jurisdictions list: [ ] for an empty one.
func jurisdictions(entries []Jurisdiction) verbatim {
	items := make([]string, len(entries))
	for i, e := range entries {
		items[i] = e.Entry()
	}
	return list(items)
}

// CommitCrime is the line the game writes when a crime is recorded against
// the player. With no Jurisdictions it is the old form, of the builds before
// update 4.5.0.0, which the journal's documentation describes: its own
// Faction with a Fine or a Bounty. With Jurisdictions, even an empty list, it
// is the new form, whose keys are those the community's journal schemas
// (jixxed/ed-journal-schemas, commit 128c100, 2026-12-11) give for update
// 4.5.0.0: no such line had been seen in a real journal when this builder was
// written, and its values show no rule of the game. The new form writes no
// Faction, Fine or Bounty of its own unless given, so a line of both forms
// can be written.
type CommitCrime struct {
	At        time.Time
	CrimeType string // "" means DefaultCrimeType
	// Faction "" means DefaultCrimeFaction in the old form, and no Faction in
	// the new; Empty writes an empty name.
	Faction string
	// Fine and Bounty are written only when given; in the old form, both nil
	// write a Fine of DefaultCrimeFine.
	Fine, Bounty    any
	Victim          string // "" means DefaultCrimeVictim
	VictimLocalised string // written only when given
	// Jurisdictions nil writes the old form, with no list; any other value
	// writes the list, the new form.
	Jurisdictions []Jurisdiction
	Omit          []string
}

// Line returns the line.
func (c CommitCrime) Line() string {
	oldForm := c.Jurisdictions == nil
	fine, bounty := c.Fine, c.Bounty
	if oldForm && fine == nil && bounty == nil {
		fine = DefaultCrimeFine
	}
	fields := []KeyValue{{"CrimeType", or(c.CrimeType, DefaultCrimeType)}}
	if oldForm || c.Faction != "" {
		fields = append(fields, KeyValue{"Faction", orText(c.Faction, DefaultCrimeFaction)})
	}
	fields = append(fields, KeyValue{"Victim", or(c.Victim, DefaultCrimeVictim)})
	if c.VictimLocalised != "" {
		fields = append(fields, KeyValue{"Victim_Localised", c.VictimLocalised})
	}
	if fine != nil {
		fields = append(fields, KeyValue{"Fine", fine})
	}
	if bounty != nil {
		fields = append(fields, KeyValue{"Bounty", bounty})
	}
	if !oldForm {
		fields = append(fields, KeyValue{"Jurisdictions", jurisdictions(c.Jurisdictions)})
	}
	return build(c.At, "CommitCrime", c.Omit, fields...)
}

// CrimeConfirm is a line of update 4.5.0.0. Its keys are those the
// community's journal schemas (jixxed/ed-journal-schemas, commit 128c100,
// 2026-12-11) give for it: no such line had been seen in a real journal when
// this builder was written, and its values show no rule of the game.
type CrimeConfirm struct {
	At time.Time
	// Jurisdictions nil means one entry of DefaultJurisdiction with a
	// ConfirmedBounty of DefaultCrimeBounty and a ConfirmedFine of 0.
	Jurisdictions []Jurisdiction
	Omit          []string
}

// Line returns the line.
func (c CrimeConfirm) Line() string {
	entries := c.Jurisdictions
	if entries == nil {
		entries = []Jurisdiction{{ConfirmedBounty: DefaultCrimeBounty, ConfirmedFine: 0}}
	}
	return build(c.At, "CrimeConfirm", c.Omit, KeyValue{"Jurisdictions", jurisdictions(entries)})
}

// CrimeBountyPayoff is a line of update 4.5.0.0, which the community's
// journal schemas say is written when a bounty is paid off. Its keys are
// those the community's journal schemas (jixxed/ed-journal-schemas, commit
// 128c100, 2026-12-11) give for it: no such line had been seen in a real
// journal when this builder was written, and its values show no rule of the
// game.
type CrimeBountyPayoff struct {
	At              time.Time
	WasGlobalPayoff any // nil means 0
	MaxTierPaidOff  any // nil means 1
	// Jurisdictions nil means one entry of DefaultJurisdiction with a
	// CrimeTier of 1, a Bounty of DefaultCrimeBounty and a Fine of 0.
	Jurisdictions []Jurisdiction
	Omit          []string
}

// Line returns the line.
func (c CrimeBountyPayoff) Line() string {
	entries := c.Jurisdictions
	if entries == nil {
		entries = []Jurisdiction{{CrimeTier: 1, Bounty: DefaultCrimeBounty, Fine: 0}}
	}
	return build(c.At, "CrimeBountyPayoff", c.Omit,
		KeyValue{"WasGlobalPayoff", orAny(c.WasGlobalPayoff, 0)},
		KeyValue{"MaxTierPaidOff", orAny(c.MaxTierPaidOff, 1)},
		KeyValue{"Jurisdictions", jurisdictions(entries)},
	)
}

// Surrender is a line of update 4.5.0.0, of which the community's journal
// schemas say they do not know when it is written. Its keys are those the
// community's journal schemas (jixxed/ed-journal-schemas, commit 128c100,
// 2026-12-11) give for it: no such line had been seen in a real journal when
// this builder was written, and its values show no rule of the game.
type Surrender struct {
	At time.Time
	// Jurisdictions nil means one entry of DefaultJurisdiction, with no
	// figure.
	Jurisdictions []Jurisdiction
	Omit          []string
}

// Line returns the line.
func (s Surrender) Line() string {
	entries := s.Jurisdictions
	if entries == nil {
		entries = []Jurisdiction{{}}
	}
	return build(s.At, "Surrender", s.Omit, KeyValue{"Jurisdictions", jurisdictions(entries)})
}

// Payment is what a PayFines or a PayBounties line holds: the two have the
// same keys. A payment can be written with a faction, with AllFines true, or
// with neither.
type Payment struct {
	At               time.Time
	Amount           int64  // 0 means DefaultCrimePayment
	AllFines         any    // nil means false
	Faction          string // written only when given; Empty writes an empty name
	FactionLocalised string // written only when given
	ShipID           uint64 // 0 means DefaultShipID
	BrokerPercentage any    // written only when given
	Omit             []string
}

// PayFines is the line the game writes when the player pays fines.
type PayFines Payment

// Line returns the line.
func (p PayFines) Line() string { return Payment(p).line("PayFines") }

// PayBounties is the line the game writes when the player pays bounties.
type PayBounties Payment

// Line returns the line.
func (p PayBounties) Line() string { return Payment(p).line("PayBounties") }

// line writes a payment line of the event named.
func (p Payment) line(event string) string {
	fields := []KeyValue{
		{"Amount", or(p.Amount, DefaultCrimePayment)},
		{"AllFines", orAny(p.AllFines, false)},
	}
	if p.Faction != "" {
		fields = append(fields, KeyValue{"Faction", orText(p.Faction, "")})
	}
	if p.FactionLocalised != "" {
		fields = append(fields, KeyValue{"Faction_Localised", p.FactionLocalised})
	}
	fields = append(fields, KeyValue{"ShipID", or(p.ShipID, DefaultShipID)})
	if p.BrokerPercentage != nil {
		fields = append(fields, KeyValue{"BrokerPercentage", p.BrokerPercentage})
	}
	return build(p.At, event, p.Omit, fields...)
}

// everyEntries are the entries of the new-form lines of Every: one of a
// faction, named in the game's symbol form with its display text, and one of
// a Power, so that between them the lines write every key the community's
// journal schemas list for their entries. Each argument gives its entry's
// figures.
func everyEntries(faction, power Jurisdiction) []Jurisdiction {
	faction.Name, faction.NameLocalised = "$faction_"+DefaultJurisdiction+";", DefaultJurisdiction
	power.Type = jurisdictionPower
	return []Jurisdiction{faction, power}
}
