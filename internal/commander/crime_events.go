package commander

// The events of the crime and payment lines, contract 1 of the plan of cycle
// 33. A crime line is a CommitCrime, CrimeConfirm, CrimeBountyPayoff or
// Surrender line; a payment line is a PayFines or PayBounties line.
//
// The game has written a crime in two forms. The old form, of the builds
// before update 4.5.0.0, which the journal's documentation describes, is a
// CommitCrime line's own Faction with its Fine or Bounty. The new form is a
// crime line's Jurisdictions list, which the community's journal schemas
// (jixxed/ed-journal-schemas, commit 128c100, 2026-12-11) give for update
// 4.5.0.0: only the names, places and JSON types of its keys are taken from
// them. No source states what the figures of the new form mean.
//
// Each of these events requires its time alone: every other part is given
// only when the line gives it, and a key whose value is not of its type is
// not given. A text that is empty or only spaces is not given. No field that
// can name a pilot is held: not a crime's Victim, and not the name of an
// entry of a Jurisdictions list whose Type is neither Faction nor Power.

// CrimeKind is the kind of what a crime gave the player, or of what a payment
// paid: fines or bounties.
type CrimeKind int

// The kinds. The zero value is no kind.
const (
	// CrimeFine is a fine.
	CrimeFine CrimeKind = iota + 1
	// CrimeBounty is a bounty on the player.
	CrimeBounty
)

// String returns the kind's name, for logs and test failures.
func (k CrimeKind) String() string {
	switch k {
	case CrimeFine:
		return "fines"
	case CrimeBounty:
		return "bounties"
	}
	return "unknown crime kind"
}

// CrimeLine is a crime or payment line, by the journal's own name of it.
type CrimeLine string

// The six crime and payment lines.
const (
	CommitCrimeLine       CrimeLine = "CommitCrime"
	CrimeConfirmLine      CrimeLine = "CrimeConfirm"
	CrimeBountyPayoffLine CrimeLine = "CrimeBountyPayoff"
	SurrenderLine         CrimeLine = "Surrender"
	PayFinesLine          CrimeLine = "PayFines"
	PayBountiesLine       CrimeLine = "PayBounties"
)

// Jurisdiction is one entry of a crime line's Jurisdictions list, as the line
// wrote it. Each part is given only when the entry gives it; an entry that is
// not a JSON object gives nothing.
type Jurisdiction struct {
	Type Opt[string] // Type: the game's word, as written
	// Name is the entry's Name_Localised, or its Name when it has none, with
	// the game's symbol form of a faction's name taken off its Name. It is
	// given only when Type is Faction or Power, compared without regard to
	// case: a name of another kind could be a pilot's.
	Name            Opt[string]
	Fine            Opt[int64] // Fine
	Bounty          Opt[int64] // Bounty
	Confirmed       Opt[bool]  // Confirmed
	ConfirmedFine   Opt[int64] // ConfirmedFine
	ConfirmedBounty Opt[int64] // ConfirmedBounty
}

// CrimeCommitted is a CommitCrime line, in either form or in both: one line
// gives one event, whatever it holds.
type CrimeCommitted struct {
	Stamp
	// Faction is the line's own Faction, with the game's symbol form of a
	// faction's name taken off: the old form.
	Faction Opt[string]
	Fine    Opt[int64] // Fine: the old form
	Bounty  Opt[int64] // Bounty: the old form
	// Jurisdictions is the line's Jurisdictions list, the new form: given
	// when its value is a JSON array, whatever its length, with one entry
	// for each of the array's, in the line's order.
	Jurisdictions Opt[[]Jurisdiction]
}

// CrimePaid is a PayFines or PayBounties line, whichever build wrote it.
type CrimePaid struct {
	Stamp
	Kind CrimeKind // CrimeFine for a PayFines line, CrimeBounty for a PayBounties line
	// AllFines is the line's AllFines, as written.
	AllFines Opt[bool]
	// Faction is the line's Faction, with the game's symbol form of a
	// faction's name taken off.
	Faction Opt[string]
}

// Line returns which of the two payment lines e is, by the contract of its
// Kind: a PayBounties line for CrimeBounty, and a PayFines line otherwise.
// It is the one place a payment's kind is turned back into the journal's
// name of its line, beside the contract that pairs the two.
func (e CrimePaid) Line() CrimeLine {
	if e.Kind == CrimeBounty {
		return PayBountiesLine
	}
	return PayFinesLine
}

// CrimeRecorded is a CrimeConfirm, CrimeBountyPayoff or Surrender line, each
// of which the community's journal schemas give for update 4.5.0.0.
type CrimeRecorded struct {
	Stamp
	// Line is which of the three lines it is: CrimeConfirmLine,
	// CrimeBountyPayoffLine or SurrenderLine.
	Line CrimeLine
	// Jurisdictions is the line's Jurisdictions list, read as a
	// CrimeCommitted reads its own.
	Jurisdictions Opt[[]Jurisdiction]
}
