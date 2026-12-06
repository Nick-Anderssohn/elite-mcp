package commander

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"
)

// Every amount of these tests is made up; the factions are well-known public
// ones.

// The made-up factions of the voucher tests.
const (
	gaia    = "Mother Gaia"
	workers = "Sol Workers' Party"
	consti  = "Sol Constitution Party"
)

// awarded returns an award of a kind, at a minute, of each faction and
// amount given in pairs.
func awarded(minutes int, kind VoucherKind, pairs ...any) VoucherAwarded {
	return VoucherAwarded{Stamp: st(minutes), Kind: kind, Awards: amounts(pairs...)}
}

// redeemed returns a redemption of a kind, at a minute, of each faction and
// amount given in pairs, with the total of the amounts.
func redeemed(minutes int, kind VoucherKind, pairs ...any) VouchersRedeemed {
	parts := amounts(pairs...)
	var total int64
	for _, p := range parts {
		total += p.Amount
	}
	return VouchersRedeemed{Stamp: st(minutes), Kind: kind, Amount: total, Parts: parts}
}

// amounts turns pairs of a faction and an amount into FactionAmounts.
func amounts(pairs ...any) []FactionAmount {
	var out []FactionAmount
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, FactionAmount{Faction: pairs[i].(string), Amount: int64(pairs[i+1].(int))})
	}
	return out
}

// withVouchers returns a State with a login of the default commander, then
// each event in order.
func withVouchers(events ...Event) *State {
	return applied(append([]Event{login(0, pilot, pilotFID), LoginListsArrived{Stamp: st(0)}}, events...)...)
}

// vouchersOf returns the vouchers of the State, and fails the test when they
// are not known.
func vouchersOf(t *testing.T, s *State) Vouchers {
	t.Helper()
	v := s.Vouchers()
	if v.Known != KnownYes {
		t.Fatalf("vouchers not known: %v", v.Known)
	}
	return v
}

// rowsAre fails the test when a ledger's rows are not want, in order.
func rowsAre(t *testing.T, what string, l VoucherLedger, want ...VoucherRow) {
	t.Helper()
	if want == nil {
		want = []VoucherRow{}
	}
	if !reflect.DeepEqual(l.Rows, want) {
		t.Errorf("%s = %+v, want %+v", what, l.Rows, want)
	}
}

func TestVoucherKindsAndLimits(t *testing.T) {
	want := []CountsFromReason{"last_death", "oldest_journal", "look_back_limit"}
	got := AllCountsFromReasons()
	if !slices.Equal(got, want) {
		t.Errorf("reasons = %v, want %v", got, want)
	}
	got[0] = "changed"
	if AllCountsFromReasons()[0] != CountsFromLastDeath {
		t.Error("changing the slice returned changed the list")
	}
	if MaxVoucherRows != 50 {
		t.Errorf("MaxVoucherRows = %d, want 50", MaxVoucherRows)
	}
	for k, name := range map[VoucherKind]string{VoucherBounty: "bounty", VoucherCombatBond: "combat bond", VoucherOfAnotherKind: "another kind"} {
		if k.String() != name {
			t.Errorf("%d.String() = %q, want %q", k, k.String(), name)
		}
	}
}

func TestVoucherLedger(t *testing.T) {
	t.Run("bounty_adds_by_faction", func(t *testing.T) {
		v := vouchersOf(t, withVouchers(
			awarded(1, VoucherBounty, gaia, 10000, workers, 5000),
			awarded(2, VoucherBounty, gaia, 2500),
		))
		rowsAre(t, "bounties", v.Bounties, VoucherRow{gaia, 12500}, VoucherRow{workers, 5000})
		rowsAre(t, "combat bonds", v.CombatBonds)
		if v.Bounties.Sum != 17500 || v.Total != 17500 || v.CombatBonds.Sum != 0 {
			t.Errorf("sums = %d bounties, %d bonds, %d in all; want 17500, 0, 17500", v.Bounties.Sum, v.CombatBonds.Sum, v.Total)
		}
		// An amount of zero or below adds nothing.
		v = vouchersOf(t, withVouchers(awarded(1, VoucherBounty, gaia, 0, workers, -5)))
		rowsAre(t, "bounties of no amount", v.Bounties)
	})

	t.Run("bounty_in_its_other_shape", func(t *testing.T) {
		// The decoder gives a bounty of one faction, the other shape of the
		// line, as one award of one faction: the rule is the same.
		v := vouchersOf(t, withVouchers(awarded(1, VoucherBounty, workers, 1000), awarded(2, VoucherBounty, workers, 1000)))
		rowsAre(t, "bounties", v.Bounties, VoucherRow{workers, 2000})
		// A bounty that names no faction is kept under no name.
		v = vouchersOf(t, withVouchers(awarded(1, VoucherBounty, "", 700)))
		rowsAre(t, "a bounty of no faction", v.Bounties, VoucherRow{"", 700})
	})

	t.Run("combat_bond_adds", func(t *testing.T) {
		v := vouchersOf(t, withVouchers(awarded(1, VoucherCombatBond, consti, 20000), awarded(2, VoucherCombatBond, consti, 15000)))
		rowsAre(t, "combat bonds", v.CombatBonds, VoucherRow{consti, 35000})
		rowsAre(t, "bounties", v.Bounties)
		if v.Total != 35000 {
			t.Errorf("total = %d, want 35000", v.Total)
		}
	})

	t.Run("capital_ship_bond_adds", func(t *testing.T) {
		// A capital ship bond is a combat bond, as the decoder gives it.
		v := vouchersOf(t, withVouchers(awarded(1, VoucherCombatBond, consti, 20000), awarded(2, VoucherCombatBond, gaia, 2000000)))
		rowsAre(t, "combat bonds", v.CombatBonds, VoucherRow{gaia, 2000000}, VoucherRow{consti, 20000})
	})

	t.Run("redemption_takes_what_it_names", func(t *testing.T) {
		s := withVouchers(
			awarded(1, VoucherBounty, gaia, 10000, workers, 5000),
			awarded(2, VoucherCombatBond, gaia, 7000),
			redeemed(3, VoucherBounty, gaia, 4000),
		)
		v := vouchersOf(t, s)
		rowsAre(t, "bounties", v.Bounties, VoucherRow{gaia, 6000}, VoucherRow{workers, 5000})
		rowsAre(t, "combat bonds, which a redemption of bounties leaves", v.CombatBonds, VoucherRow{gaia, 7000})
		// A faction redeemed whole is no longer listed.
		s.Apply(redeemed(4, VoucherBounty, gaia, 6000, workers, 5000))
		s.Apply(redeemed(5, VoucherCombatBond, gaia, 7000))
		if v := vouchersOf(t, s); len(v.Bounties.Rows) != 0 || len(v.CombatBonds.Rows) != 0 || v.Total != 0 {
			t.Errorf("after redeeming everything: %+v, want nothing", v)
		}
	})

	t.Run("redemption_never_goes_below_zero", func(t *testing.T) {
		s := withVouchers(awarded(1, VoucherBounty, gaia, 1000), redeemed(2, VoucherBounty, gaia, 5000, workers, 3000))
		v := vouchersOf(t, s)
		rowsAre(t, "bounties", v.Bounties)
		if v.Bounties.Sum != 0 || v.Total != 0 {
			t.Errorf("sums = %d, %d; want 0", v.Bounties.Sum, v.Total)
		}
		// An award after it counts from zero.
		s.Apply(awarded(3, VoucherBounty, gaia, 800))
		rowsAre(t, "bounties after a new award", vouchersOf(t, s).Bounties, VoucherRow{gaia, 800})
	})

	t.Run("redemption_never_adds", func(t *testing.T) {
		// A part of a negative amount, of a kind no award of which is held,
		// changes nothing and does not panic.
		v := vouchersOf(t, withVouchers(redeemed(1, VoucherCombatBond, gaia, -5)))
		if len(v.CombatBonds.Rows) != 0 || v.Total != 0 || v.RedemptionsNamingNoFaction != 0 {
			t.Errorf("after a negative redemption with nothing held: %+v, want nothing", v)
		}
		// Of a faction that is held, a part of 0 or less takes nothing and
		// adds nothing; nor does one through a broker.
		withBroker := redeemed(3, VoucherBounty, gaia, -5000)
		withBroker.BrokerPercent = Some(25.0)
		v = vouchersOf(t, withVouchers(awarded(1, VoucherBounty, gaia, 1000), redeemed(2, VoucherBounty, gaia, -500, gaia, 0), withBroker))
		rowsAre(t, "bounties after parts of 0 or less", v.Bounties, VoucherRow{gaia, 1000})
		// A part of a faction with no entry makes none, though another kind
		// holds one of that faction.
		v = vouchersOf(t, withVouchers(awarded(1, VoucherBounty, gaia, 1000), redeemed(2, VoucherCombatBond, gaia, 300), redeemed(3, VoucherBounty, workers, 200)))
		rowsAre(t, "bounties", v.Bounties, VoucherRow{gaia, 1000})
		rowsAre(t, "combat bonds", v.CombatBonds)
	})

	t.Run("redemption_through_a_broker", func(t *testing.T) {
		// 7500 paid out after a 25 percent cut was 10000 before it.
		broker := func(minutes int, percent float64, pairs ...any) VouchersRedeemed {
			r := redeemed(minutes, VoucherBounty, pairs...)
			r.BrokerPercent = Some(percent)
			return r
		}
		v := vouchersOf(t, withVouchers(awarded(1, VoucherBounty, gaia, 12000, workers, 10000), broker(2, 25, gaia, 7500, workers, 7500)))
		rowsAre(t, "bounties", v.Bounties, VoucherRow{gaia, 2000})
		// Whole credits, rounded to the nearest: 1000 after a 30 percent cut
		// is 1428.57 before it.
		v = vouchersOf(t, withVouchers(awarded(1, VoucherBounty, gaia, 2000), broker(2, 30, gaia, 1000)))
		rowsAre(t, "bounties after a cut of 30 percent", v.Bounties, VoucherRow{gaia, 571})
		// A share of 100 percent or more, or of 0 or less, is ignored.
		for _, percent := range []float64{100, 150, 0, -10} {
			v = vouchersOf(t, withVouchers(awarded(1, VoucherBounty, gaia, 2000), broker(2, percent, gaia, 1000)))
			rowsAre(t, fmt.Sprintf("bounties after a share of %v percent", percent), v.Bounties, VoucherRow{gaia, 1000})
		}
		if got := beforeTheCut(1000, Opt[float64]{}); got != 1000 {
			t.Errorf("with no broker: %d, want 1000", got)
		}
	})

	t.Run("part_naming_no_faction", func(t *testing.T) {
		noParts := VouchersRedeemed{Stamp: st(3), Kind: VoucherCombatBond, Amount: 9000}
		s := withVouchers(
			awarded(1, VoucherBounty, gaia, 10000), awarded(1, VoucherCombatBond, consti, 9000),
			redeemed(2, VoucherBounty, gaia, 1000, "", 4000, "", 500), noParts,
		)
		v := vouchersOf(t, s)
		rowsAre(t, "bounties", v.Bounties, VoucherRow{gaia, 9000})
		rowsAre(t, "combat bonds", v.CombatBonds, VoucherRow{consti, 9000})
		if v.RedemptionsNamingNoFaction != 3 {
			t.Errorf("parts naming no faction = %d, want 3: two parts and a line with none", v.RedemptionsNamingNoFaction)
		}
		if w := voucherWarnings(v); !reflect.DeepEqual(w, []Warning{{Kind: WarnRedemptionsNamingNoFaction, Count: 3}}) {
			t.Errorf("warnings = %+v, want one for the three parts", w)
		}
		if w := voucherWarnings(vouchersOf(t, withVouchers(awarded(1, VoucherBounty, gaia, 1)))); w != nil {
			t.Errorf("warnings with every part named = %+v, want none", w)
		}
	})

	t.Run("other_kinds_of_voucher", func(t *testing.T) {
		s := withVouchers(
			awarded(1, VoucherBounty, gaia, 10000),
			VouchersRedeemed{Stamp: st(2), Kind: VoucherOfAnotherKind, Amount: 10000, Parts: amounts(gaia, 10000)},
			VouchersRedeemed{Stamp: st(3), Kind: VoucherOfAnotherKind, Amount: 500},
			awarded(4, VoucherOfAnotherKind, gaia, 300),
		)
		v := vouchersOf(t, s)
		rowsAre(t, "bounties", v.Bounties, VoucherRow{gaia, 10000})
		if v.RedemptionsNamingNoFaction != 0 || v.Total != 10000 {
			t.Errorf("after vouchers of another kind: %+v, want them to change nothing", v)
		}
	})

	t.Run("death_clears", func(t *testing.T) {
		s := withVouchers(
			awarded(1, VoucherBounty, gaia, 10000), awarded(2, VoucherCombatBond, consti, 20000),
			redeemed(3, VoucherBounty, "", 100),
			Died{Stamp: st(4)},
		)
		v := vouchersOf(t, s)
		if len(v.Bounties.Rows) != 0 || len(v.CombatBonds.Rows) != 0 || v.Total != 0 || v.RedemptionsNamingNoFaction != 0 {
			t.Errorf("after a death: %+v, want every entry and count cleared", v)
		}
		if v.CountsFromReason != CountsFromLastDeath || !v.CountsFrom.Equal(at(4)) {
			t.Errorf("counts from %v, %v; want the death at %v", v.CountsFrom, v.CountsFromReason, at(4))
		}
		s.Apply(awarded(5, VoucherBounty, workers, 300))
		rowsAre(t, "bounties after the death", vouchersOf(t, s).Bounties, VoucherRow{workers, 300})
	})
}

func TestVoucherRows(t *testing.T) {
	t.Run("largest_first", func(t *testing.T) {
		v := vouchersOf(t, withVouchers(awarded(1, VoucherBounty, "B Made Up", 100, "A Made Up", 100, workers, 5000, gaia, 300)))
		rowsAre(t, "bounties", v.Bounties,
			VoucherRow{workers, 5000}, VoucherRow{gaia, 300}, VoucherRow{"A Made Up", 100}, VoucherRow{"B Made Up", 100})
	})
	t.Run("more_than_the_limit", func(t *testing.T) {
		var pairs []any
		for i := range MaxVoucherRows + 3 {
			pairs = append(pairs, fmt.Sprintf("Made Up Faction %03d", i), 1000+i)
		}
		v := vouchersOf(t, withVouchers(awarded(1, VoucherCombatBond, pairs...)))
		l := v.CombatBonds
		if len(l.Rows) != MaxVoucherRows || l.LeftOut != 3 || l.LeftOutSum != 1000+1001+1002 {
			t.Fatalf("%d rows, %d left out of %d; want %d, 3 of 3003", len(l.Rows), l.LeftOut, l.LeftOutSum, MaxVoucherRows)
		}
		var sum int64
		for i := range MaxVoucherRows + 3 {
			sum += int64(1000 + i)
		}
		if l.Sum != sum || v.Total != sum {
			t.Errorf("sum %d, total %d; want %d, the factions left out included", l.Sum, v.Total, sum)
		}
		if l.Rows[0].Estimated != int64(1000+MaxVoucherRows+2) || l.Rows[MaxVoucherRows-1].Estimated != 1003 {
			t.Errorf("rows from %d to %d, want the largest", l.Rows[0].Estimated, l.Rows[MaxVoucherRows-1].Estimated)
		}
		// At the limit, nothing is left out.
		v = vouchersOf(t, withVouchers(awarded(1, VoucherCombatBond, pairs[:2*MaxVoucherRows]...)))
		if v.CombatBonds.LeftOut != 0 || v.CombatBonds.LeftOutSum != 0 || len(v.CombatBonds.Rows) != MaxVoucherRows {
			t.Errorf("at the limit: %d rows, %d left out", len(v.CombatBonds.Rows), v.CombatBonds.LeftOut)
		}
	})
}

func TestVouchersView(t *testing.T) {
	if v := NewState().Vouchers(); v.Known != NotInJournals || v.Bounties.Rows != nil {
		t.Errorf("no commander: %+v, want not in the journals", v)
	}
	// An award before any login is no one's.
	s := applied(awarded(0, VoucherBounty, gaia, 1000), login(1, pilot, pilotFID))
	if v := vouchersOf(t, s); v.Total != 0 || len(v.Bounties.Rows) != 0 {
		t.Errorf("an award before any login: %+v, want nothing", v)
	}
	// With nothing, the lists are empty and the sums 0: that is an answer.
	if v := vouchersOf(t, withVouchers()); v.Bounties.Rows == nil || v.CombatBonds.Rows == nil || v.Total != 0 {
		t.Errorf("nothing unclaimed: %+v, want empty lists", v)
	}
	// During a login still arriving, the ledger is known.
	if v := applied(login(0, pilot, pilotFID), awarded(1, VoucherBounty, gaia, 10)).Vouchers(); v.Known != KnownYes || v.Total != 10 {
		t.Errorf("during a login: %+v, want the ledger", v)
	}
	// A copy.
	s = withVouchers(awarded(1, VoucherBounty, gaia, 10000))
	v := s.Vouchers()
	v.Bounties.Rows[0].Estimated = 1
	if vouchersOf(t, s).Bounties.Rows[0].Estimated != 10000 {
		t.Error("changing a copy changed the state")
	}
	// The ledger counts from the start of the oldest file applied: the first
	// whose header was read.
	s = replay(held(file(-2), file(-1, login(-1440, pilot, pilotFID)), file(0, login(0, pilot, pilotFID))))
	if v := vouchersOf(t, s); v.CountsFromReason != CountsFromOldestJournal || !v.CountsFrom.Equal(t0.AddDate(0, 0, -2)) {
		t.Errorf("counts from %v, %v; want the oldest journal's start", v.CountsFrom, v.CountsFromReason)
	}
	unread := NewState()
	unread.ApplyBatch(Batch{File: FileRef{NameTime: t0, Part: 1}, Unreadable: true})
	unread.ApplyBatch(held(file(1, login(1440, pilot, pilotFID)))[0])
	if v := vouchersOf(t, unread); !v.CountsFrom.Equal(t0.AddDate(0, 0, 1)) {
		t.Errorf("after a file whose header was not read: counts from %v, want the next file's start", v.CountsFrom)
	}
}

// The needs and the walk of the vouchers question, run as subtests of
// TestNeeds and TestWalkBack.

func needVouchersTest(t *testing.T) {
	for name, h := range map[string][]Batch{
		"a death":                  held(file(0, login(0, pilot, pilotFID), Died{Stamp: st(1)})),
		"a death in an older file": held(file(0, login(0, pilot, pilotFID), Died{Stamp: st(1)}), file(1, login(1440, pilot, pilotFID))),
		"a death, then another commander's session": held(file(0, login(0, pilot, pilotFID), Died{Stamp: st(1)},
			login(2, other, otherFID), login(3, pilot, pilotFID))),
	} {
		if !found(needVouchersSinceDeath, h) {
			t.Errorf("%s did not meet the need", name)
		}
	}
	for name, h := range map[string][]Batch{
		"no death":                  held(file(0, login(0, pilot, pilotFID), awarded(1, VoucherBounty, gaia, 10))),
		"a death before any login":  held(file(0, Died{Stamp: st(0)}, login(1, pilot, pilotFID))),
		"another commander's death": held(file(0, login(0, other, otherFID), Died{Stamp: st(1)}, login(2, pilot, pilotFID))),
		"a death in a Legacy file": held(legacyFile(0, login(0, pilot, pilotFID), Died{Stamp: st(1)}),
			file(1, login(1440, pilot, pilotFID))),
		"a resurrection alone": held(file(0, login(0, pilot, pilotFID), Resurrected{Stamp: st(1)})),
	} {
		if found(needVouchersSinceDeath, h) {
			t.Errorf("%s met the need", name)
		}
	}
}

// vouchersFrom asks a Tracker for Vouchers and fails the test on an error.
func vouchersFrom(t *testing.T, tr *Tracker) VouchersView {
	t.Helper()
	v, err := tr.Vouchers(t.Context())
	if err != nil {
		t.Fatalf("Vouchers: %v", err)
	}
	return v
}

func walkVouchersStopAtADeath(t *testing.T) {
	src := source(
		file(-2, login(-2880, pilot, pilotFID), awarded(-2870, VoucherBounty, gaia, 99999)),
		file(-1, login(-1440, pilot, pilotFID), awarded(-1430, VoucherBounty, gaia, 1000), Died{Stamp: st(-1420)},
			awarded(-1410, VoucherBounty, workers, 2000)),
		file(0, login(0, pilot, pilotFID), awarded(5, VoucherCombatBond, consti, 3000)),
	)
	v := vouchersFrom(t, track(src))
	if src.olderCalls != 1 || v.Counts.FilesWalked != 2 {
		t.Errorf("%d Older calls, %d files walked; want 1 and 2: the walk stops at the death", src.olderCalls, v.Counts.FilesWalked)
	}
	rowsAre(t, "bounties", v.Vouchers.Bounties, VoucherRow{workers, 2000})
	rowsAre(t, "combat bonds", v.Vouchers.CombatBonds, VoucherRow{consti, 3000})
	if v.Vouchers.CountsFromReason != CountsFromLastDeath || !v.Vouchers.CountsFrom.Equal(at(-1420)) {
		t.Errorf("counts from %v, %v; want the death", v.Vouchers.CountsFrom, v.Vouchers.CountsFromReason)
	}
	// With the death in the newest file, nothing older is read.
	src = source(file(-1, login(-1440, pilot, pilotFID), awarded(-1430, VoucherBounty, gaia, 1000)),
		file(0, login(0, pilot, pilotFID), Died{Stamp: st(1)}))
	if v := vouchersFrom(t, track(src)); src.olderCalls != 0 || v.Vouchers.Total != 0 {
		t.Errorf("%d Older calls, total %d; want none and 0", src.olderCalls, v.Vouchers.Total)
	}
}

func walkVouchersGoToTheLookBack(t *testing.T) {
	src := source(
		file(-200, login(-200*1440, pilot, pilotFID), awarded(-200*1440+1, VoucherBounty, gaia, 99999)),
		file(-170, login(-170*1440, pilot, pilotFID), awarded(-170*1440+1, VoucherBounty, gaia, 1000)),
		file(-10, login(-10*1440, pilot, pilotFID), awarded(-10*1440+1, VoucherBounty, workers, 2000)),
		file(0, login(0, pilot, pilotFID)),
	)
	v := vouchersFrom(t, track(src))
	if v.Counts.FilesWalked != 3 || src.olderCalls != 3 {
		t.Errorf("%d files walked after %d Older calls, want 3 and 3: every file inside the cap, not the one past it", v.Counts.FilesWalked, src.olderCalls)
	}
	rowsAre(t, "bounties", v.Vouchers.Bounties, VoucherRow{workers, 2000}, VoucherRow{gaia, 1000})
	if v.Vouchers.CountsFromReason != CountsFromLookBackLimit || !v.Vouchers.CountsFrom.Equal(t0.AddDate(0, 0, -170)) {
		t.Errorf("counts from %v, %v; want the start of the oldest file inside the cap, %v", v.Vouchers.CountsFrom, v.Vouchers.CountsFromReason, t0.AddDate(0, 0, -170))
	}
}

func TestVouchersCountFrom(t *testing.T) {
	t.Run("last_death", func(t *testing.T) {
		src := source(file(-1, login(-1440, pilot, pilotFID), Died{Stamp: st(-1000)}), file(0, login(0, pilot, pilotFID)))
		v := vouchersFrom(t, track(src)).Vouchers
		if v.CountsFromReason != CountsFromLastDeath || !v.CountsFrom.Equal(at(-1000)) {
			t.Errorf("counts from %v, %v; want the death at %v", v.CountsFrom, v.CountsFromReason, at(-1000))
		}
		// The last of two deaths.
		src = source(file(0, login(0, pilot, pilotFID), Died{Stamp: st(5)}, Resurrected{Stamp: st(6)}, Died{Stamp: st(9)}))
		if v := vouchersFrom(t, track(src)).Vouchers; !v.CountsFrom.Equal(at(9)) {
			t.Errorf("counts from %v, want the last death at %v", v.CountsFrom, at(9))
		}
	})
	t.Run("oldest_journal", func(t *testing.T) {
		src := source(file(-3, login(-3*1440, pilot, pilotFID)), file(-1), file(0, login(0, pilot, pilotFID)))
		v := vouchersFrom(t, track(src))
		if v.Vouchers.CountsFromReason != CountsFromOldestJournal || !v.Vouchers.CountsFrom.Equal(t0.AddDate(0, 0, -3)) {
			t.Errorf("counts from %v, %v; want the oldest file's start %v", v.Vouchers.CountsFrom, v.Vouchers.CountsFromReason, t0.AddDate(0, 0, -3))
		}
		if src.olderCalls != 3 || v.Counts.FilesWalked != 3 {
			t.Errorf("%d Older calls, %d files walked; want 3 and 3: every file read", src.olderCalls, v.Counts.FilesWalked)
		}
		// One file alone: it is the oldest.
		src = source(file(0, login(0, pilot, pilotFID)))
		if v := vouchersFrom(t, track(src)).Vouchers; v.CountsFromReason != CountsFromOldestJournal || !v.CountsFrom.Equal(t0) {
			t.Errorf("one file: counts from %v, %v; want its start", v.CountsFrom, v.CountsFromReason)
		}
	})
	t.Run("look_back_limit", func(t *testing.T) {
		src := source(file(-181, login(-181*1440, pilot, pilotFID), Died{Stamp: st(-181*1440 + 5)}), file(-2, login(-2880, pilot, pilotFID)),
			file(0, login(0, pilot, pilotFID)))
		v := vouchersFrom(t, track(src)).Vouchers
		if v.CountsFromReason != CountsFromLookBackLimit || !v.CountsFrom.Equal(t0.AddDate(0, 0, -2)) {
			t.Errorf("counts from %v, %v; want the start of the oldest file inside the cap, %v", v.CountsFrom, v.CountsFromReason, t0.AddDate(0, 0, -2))
		}
	})
}

// TestVoucherLedgerDoesNotDependOnTheWalk checks that the answer is the same
// whichever question was asked before it: no other question's walk, shorter
// or deeper, changes what the ledger counts.
func TestVoucherLedgerDoesNotDependOnTheWalk(t *testing.T) {
	folders := map[string]func() *fakeSource{
		// A death in the newest file, awards before it in an older one that
		// the missions question reads.
		"a_death_in_reach": func() *fakeSource {
			return source(
				file(-2, login(-2880, pilot, pilotFID), locatedDocked(-2880, "Sol", "Abraham Lincoln", "Orbis"), activeList(-2880),
					acceptance(-2870, 1, 6000), awarded(-2860, VoucherBounty, gaia, 50000)),
				file(-1, login(-1440, pilot, pilotFID), awarded(-1430, VoucherCombatBond, consti, 7000)),
				file(0, login(0, pilot, pilotFID), awarded(1, VoucherBounty, gaia, 1000), Died{Stamp: st(2)},
					awarded(3, VoucherBounty, workers, 5000), activeList(4, listEntry(1, 0))),
			)
		},
		// No death: the vouchers question reads every file inside the cap.
		"no_death_in_reach": func() *fakeSource {
			return source(
				file(-200, login(-200*1440, pilot, pilotFID), awarded(-200*1440+1, VoucherBounty, gaia, 99999)),
				file(-2, login(-2880, pilot, pilotFID), awarded(-2870, VoucherBounty, gaia, 50000),
					awarded(-2860, VoucherCombatBond, consti, 7000)),
				file(0, onFootLogin(0, "Sol")...),
			)
		},
	}
	asked := map[string]func(t *testing.T, tr *Tracker){
		"status":   func(t *testing.T, tr *Tracker) { status(t, tr) },
		"place":    func(t *testing.T, tr *Tracker) { place(t, tr) },
		"missions": func(t *testing.T, tr *Tracker) { missionsOf(t, tr) },
		"ranks": func(t *testing.T, tr *Tracker) {
			if _, err := tr.Ranks(t.Context()); err != nil {
				t.Fatal(err)
			}
		},
		"vouchers": func(t *testing.T, tr *Tracker) { vouchersFrom(t, tr) },
	}
	for name, folder := range folders {
		t.Run(name, func(t *testing.T) {
			first := vouchersFrom(t, track(folder())).Vouchers
			if first.Total == 0 {
				t.Fatalf("the folder's ledger is empty: %+v; the test compares nothing", first)
			}
			for question, ask := range asked {
				tr := track(folder())
				ask(t, tr)
				if got := vouchersFrom(t, tr).Vouchers; !reflect.DeepEqual(got, first) {
					t.Errorf("after %s: %+v\nwant %+v, as when asked first", question, got, first)
				}
			}
		})
	}
}

func TestTrackerVouchers(t *testing.T) {
	src := source(file(0, login(0, pilot, pilotFID), awarded(1, VoucherBounty, gaia, 10000, workers, 5000),
		awarded(2, VoucherCombatBond, consti, 20000), redeemed(3, VoucherBounty, gaia, 10000, "", 100)))
	v := vouchersFrom(t, track(src))
	if src.statusCalls+src.modulePowerCalls+src.routeCalls+src.cargoCalls != 0 {
		t.Error("the vouchers question read a side file")
	}
	rowsAre(t, "bounties", v.Vouchers.Bounties, VoucherRow{workers, 5000})
	rowsAre(t, "combat bonds", v.Vouchers.CombatBonds, VoucherRow{consti, 20000})
	if v.Vouchers.Total != 25000 || v.Vouchers.CountsFromReason != CountsFromOldestJournal || !v.Vouchers.CountsFrom.Equal(t0) {
		t.Errorf("vouchers = %+v, want 25000 from the start of the one file", v.Vouchers)
	}
	if !slices.Contains(v.Warnings, Warning{Kind: WarnRedemptionsNamingNoFaction, Count: 1}) {
		t.Errorf("the view's warnings = %+v, want one for the part naming no faction", v.Warnings)
	}
	if !v.TakenAt.Equal(t0.Add(24 * time.Hour)) {
		t.Errorf("taken at %v, want the Tracker's clock", v.TakenAt)
	}
}
