package commander

import (
	"cmp"
	"math"
	"slices"
	"time"
)

// The player's unclaimed vouchers, and the rules of the ledger that estimates
// them. The game writes no list of them, so the server adds up the awards and
// takes off the redemptions. Each rule is a row of docs/plan-milestone-2.md (in git at 2ee39ee),
// section 5.4 ("Engineers, missions, ranks and vouchers"), or a rule of the
// missions, ranks and vouchers cycle's plan:
//
//   - The ledger is kept by kind and by faction. Two kinds are kept: bounties
//     and combat bonds. An award adds its amount to its faction's entry.
//   - A redemption takes from each faction it names the amount it names for
//     it, and an entry never goes below zero. A redemption of another kind
//     of voucher changes nothing. A part of 0 credits or less, or of a
//     faction with no entry, takes nothing: a redemption never adds to the
//     ledger.
//   - A redemption through a broker names what was paid out, after the
//     broker's cut: every amount on such a line is taken to be after the cut.
//     The amount taken from a faction's entry is the amount before the cut:
//     its amount on the line divided by one less the broker's share, in whole
//     credits, rounded to the nearest. A share of 100 percent or more, or of
//     0 or less, is ignored, as a line that cannot be right.
//   - A part of a redemption that names no faction is taken from nothing, and
//     counted, so that an answer can say the estimate may still hold vouchers
//     it paid.
//   - A death clears every entry, and the count of parts naming no faction.
//   - The ledger counts from the last death, or from the start of the oldest
//     journal file in reach, and from nowhere else: the question's need walks
//     back to a death, or to the oldest file or the look-back cap, so the
//     answer does not depend on what other questions were asked before it.
//   - The total is an estimate: the game awards some vouchers with no line,
//     and redeems some without naming a faction.
//
// The ledger is kept by commander, as every part of the state is.

// MaxVoucherRows is the most factions a view lists of each kind of voucher.
const MaxVoucherRows = 50

// VoucherKind is a kind of voucher, by this project's name for it.
type VoucherKind int

// The kinds of voucher. The zero value is a kind the ledger does not keep.
const (
	// VoucherOfAnotherKind is a voucher the ledger does not keep: trade,
	// exploration data, codex, settlement or scan data.
	VoucherOfAnotherKind VoucherKind = iota
	// VoucherBounty is a bounty voucher.
	VoucherBounty
	// VoucherCombatBond is a combat bond, from a combat zone or a capital
	// ship.
	VoucherCombatBond
)

// String returns the kind's name, for logs and test failures.
func (k VoucherKind) String() string {
	switch k {
	case VoucherBounty:
		return "bounty"
	case VoucherCombatBond:
		return "combat bond"
	}
	return "another kind"
}

// FactionAmount is an amount of credits of one faction, as a voucher line
// names it. Faction is empty when the line names none.
type FactionAmount struct {
	Faction string
	Amount  int64
}

// VoucherAwarded is a Bounty, FactionKillBond or CapShipBond line: the player
// was awarded vouchers, of one faction or of several. Who the target was is
// never read.
type VoucherAwarded struct {
	Stamp
	Kind   VoucherKind
	Awards []FactionAmount
}

// VouchersRedeemed is a RedeemVoucher line: the player cashed in vouchers.
type VouchersRedeemed struct {
	Stamp
	// Kind is the kind redeemed; VoucherOfAnotherKind for a kind the ledger
	// does not keep.
	Kind VoucherKind
	// Amount is the total the line names.
	Amount int64
	// BrokerPercent is the broker's share, in percent, of a redemption
	// through a broker: every amount on the line is after it.
	BrokerPercent Opt[float64]
	// Parts are the amounts the line names for each faction: each of its
	// Factions, or its one Faction with the total. Empty when the line names
	// no faction at all.
	Parts []FactionAmount
}

// CountsFromReason is why the ledger counts from the time it does, by this
// project's name for it.
type CountsFromReason string

// The reasons the ledger counts from where it does.
const (
	// CountsFromLastDeath is a ledger that counts from the last death: a
	// death clears every voucher.
	CountsFromLastDeath CountsFromReason = "last_death"
	// CountsFromOldestJournal is a ledger that counts from the start of the
	// oldest journal file on the PC: no death is in the files.
	CountsFromOldestJournal CountsFromReason = "oldest_journal"
	// CountsFromLookBackLimit is a ledger that counts from the start of the
	// oldest journal file inside the look-back cap: no death is in them, and
	// older files are not read.
	CountsFromLookBackLimit CountsFromReason = "look_back_limit"
)

// AllCountsFromReasons returns the closed list of reasons: last_death,
// oldest_journal, look_back_limit. Each call returns a new slice.
func AllCountsFromReasons() []CountsFromReason {
	return []CountsFromReason{CountsFromLastDeath, CountsFromOldestJournal, CountsFromLookBackLimit}
}

// heldVouchers is one commander's ledger.
type heldVouchers struct {
	byKind  map[VoucherKind]map[string]int64 // the entries above zero, by kind and faction
	died    bool                             // a death is held
	diedAt  time.Time                        // the time of the last death
	unnamed int                              // parts of redemptions since the last death that named no faction
}

// kept says whether the ledger keeps a kind.
func kept(k VoucherKind) bool { return k == VoucherBounty || k == VoucherCombatBond }

// award applies an award: each amount above zero is added to its faction's
// entry.
func (h *heldVouchers) award(e VoucherAwarded) {
	if !kept(e.Kind) {
		return
	}
	for _, a := range e.Awards {
		if a.Amount <= 0 {
			continue
		}
		if h.byKind == nil {
			h.byKind = map[VoucherKind]map[string]int64{}
		}
		if h.byKind[e.Kind] == nil {
			h.byKind[e.Kind] = map[string]int64{}
		}
		h.byKind[e.Kind][a.Faction] += a.Amount
	}
}

// redeem applies a redemption: each part that names a faction takes its
// amount before the broker's cut from that faction's entry, which never goes
// below zero; a part that names none, or a line with no part, is counted. A
// part of 0 credits or less takes nothing, as an award of that much adds
// nothing, and a part of a faction with no entry has nothing to take from:
// a redemption never adds to an entry, nor makes one.
func (h *heldVouchers) redeem(e VouchersRedeemed) {
	if !kept(e.Kind) {
		return
	}
	if len(e.Parts) == 0 {
		h.unnamed++
		return
	}
	entries := h.byKind[e.Kind]
	for _, p := range e.Parts {
		if p.Faction == "" {
			h.unnamed++
			continue
		}
		held, ok := entries[p.Faction]
		if !ok || p.Amount <= 0 {
			continue
		}
		left := held - beforeTheCut(p.Amount, e.BrokerPercent)
		if left > 0 {
			entries[p.Faction] = left
		} else {
			delete(entries, p.Faction)
		}
	}
}

// beforeTheCut returns what an amount paid out after a broker's share was
// before it, in whole credits, rounded to the nearest. A share not given, of
// 0 or less, or of 100 percent or more, is ignored.
func beforeTheCut(amount int64, percent Opt[float64]) int64 {
	if !percent.Given || percent.Value <= 0 || percent.Value >= 100 {
		return amount
	}
	return int64(math.Round(float64(amount) / (1 - percent.Value/100)))
}

// die applies a death: every entry is cleared, and the ledger counts from it.
func (h *heldVouchers) die(at time.Time) {
	*h = heldVouchers{died: true, diedAt: at}
}

// VoucherRow is one faction's unclaimed vouchers of one kind.
type VoucherRow struct {
	Faction string
	// Estimated is the awards since the ledger counts from, less what the
	// redemptions since took, in credits: always above zero.
	Estimated int64
}

// VoucherLedger is the unclaimed vouchers of one kind.
type VoucherLedger struct {
	// Rows are at most MaxVoucherRows factions, the largest first, then by
	// name.
	Rows []VoucherRow
	// Sum is every faction's estimate added up, those left out included.
	Sum int64
	// LeftOut is how many factions Rows leaves out, and LeftOutSum their
	// estimates added up.
	LeftOut    int
	LeftOutSum int64
}

// Vouchers is the estimate of the player's unclaimed bounties and combat
// bonds. Its values are set only when Known is KnownYes, which is once a
// commander is held.
type Vouchers struct {
	Known Known
	// CountsFrom is the time the ledger counts from, and CountsFromReason
	// why. CountsFrom is zero when no journal file read gave its start.
	CountsFrom       time.Time
	CountsFromReason CountsFromReason
	Bounties         VoucherLedger
	CombatBonds      VoucherLedger
	// Total is Bounties.Sum plus CombatBonds.Sum.
	Total int64
	// RedemptionsNamingNoFaction is how many parts of redemptions since
	// CountsFrom named no faction: each took from no entry.
	RedemptionsNamingNoFaction int
}

// Vouchers returns the estimate of the current commander's unclaimed
// vouchers. When no commander is held, it is not found, for the reason the
// walk back ended. It counts from the commander's last death; with none held,
// from the start of the oldest journal file applied, which the reason the
// walk back ended says is the oldest on the PC or the oldest inside the
// look-back cap.
func (s *State) Vouchers() Vouchers {
	c := s.current
	if c == nil {
		return Vouchers{Known: s.reason(c, false)}
	}
	h := c.vouchers
	out := Vouchers{
		Known:                      KnownYes,
		Bounties:                   ledgerOf(h.byKind[VoucherBounty]),
		CombatBonds:                ledgerOf(h.byKind[VoucherCombatBond]),
		RedemptionsNamingNoFaction: h.unnamed,
	}
	out.Total = out.Bounties.Sum + out.CombatBonds.Sum
	switch {
	case h.died:
		out.CountsFrom, out.CountsFromReason = h.diedAt, CountsFromLastDeath
	case s.walkStoppedAtLookBack():
		out.CountsFrom, out.CountsFromReason = s.oldestStart, CountsFromLookBackLimit
	default:
		out.CountsFrom, out.CountsFromReason = s.oldestStart, CountsFromOldestJournal
	}
	return out
}

// ledgerOf returns the entries of one kind as a view shows them: the largest
// first, then by name, at most MaxVoucherRows, with what is left out.
func ledgerOf(entries map[string]int64) VoucherLedger {
	rows := make([]VoucherRow, 0, len(entries))
	var out VoucherLedger
	for faction, amount := range entries {
		rows = append(rows, VoucherRow{Faction: faction, Estimated: amount})
		out.Sum += amount
	}
	slices.SortFunc(rows, func(a, b VoucherRow) int {
		if c := cmp.Compare(b.Estimated, a.Estimated); c != 0 {
			return c
		}
		return cmp.Compare(a.Faction, b.Faction)
	})
	if len(rows) > MaxVoucherRows {
		for _, r := range rows[MaxVoucherRows:] {
			out.LeftOutSum += r.Estimated
		}
		out.LeftOut = len(rows) - MaxVoucherRows
		rows = rows[:MaxVoucherRows]
	}
	out.Rows = rows
	return out
}

// voucherWarnings returns the warnings of the vouchers shown: how many parts
// of redemptions named no faction.
func voucherWarnings(v Vouchers) []Warning {
	if v.RedemptionsNamingNoFaction == 0 {
		return nil
	}
	return []Warning{{Kind: WarnRedemptionsNamingNoFaction, Count: v.RedemptionsNamingNoFaction}}
}

// diedHeld says whether a death of the current commander is held.
func (s *State) diedHeld() bool {
	return s.current != nil && s.current.vouchers.died
}
