package statetools_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// unclaimedVouchers is the tool's name, as a client calls it.
const unclaimedVouchers = "unclaimed_vouchers"

// countsFrom is the made-up time a vouchers view counts from.
var countsFrom = fixedNow.Add(-26 * time.Hour)

// ledger is a ledger of the rows given, in order, with their sum.
func ledger(rows ...commander.VoucherRow) commander.VoucherLedger {
	l := commander.VoucherLedger{Rows: rows}
	for _, r := range rows {
		l.Sum += r.Estimated
	}
	return l
}

// vouchersView is a view of the bounties and combat bonds given, counting
// from the oldest journal, every part known. Every amount is made up; the
// factions are well-known public ones.
func vouchersView(bounties, bonds commander.VoucherLedger) commander.VouchersView {
	return commander.VouchersView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 300, FilesWalked: 6}},
		Vouchers: commander.Vouchers{
			Known: commander.KnownYes, CountsFrom: countsFrom, CountsFromReason: commander.CountsFromOldestJournal,
			Bounties: bounties, CombatBonds: bonds, Total: bounties.Sum + bonds.Sum,
		},
	}
}

// uv1View is the view of UV1's folder: 5,000 of bounties from Sol Workers'
// Party and 20,000 of combat bonds from Sol Constitution Party.
func uv1View() commander.VouchersView {
	return vouchersView(
		ledger(commander.VoucherRow{Faction: "Sol Workers' Party", Estimated: 5000}),
		ledger(commander.VoucherRow{Faction: "Sol Constitution Party", Estimated: 20000}),
	)
}

func TestUnclaimedVouchersBuildsOutput(t *testing.T) {
	t.Run("both_kinds", func(t *testing.T) {
		v := vouchersView(
			ledger(commander.VoucherRow{Faction: "Mother Gaia", Estimated: 12000}, commander.VoucherRow{Faction: "Sol Workers' Party", Estimated: 5000}),
			ledger(commander.VoucherRow{Faction: "Sol Constitution Party", Estimated: 20000}),
		)
		_, got := answerTo(t, &fakeTracker{vouchers: v}, unclaimedVouchers, map[string]any{})
		wantBounties := []map[string]any{
			{"faction": "Mother Gaia", "estimated_cr": 12000.0}, {"faction": "Sol Workers' Party", "estimated_cr": 5000.0},
		}
		if rows := rowsOf(t, got, "bounties"); !reflect.DeepEqual(rows, wantBounties) {
			t.Errorf("bounties = %v\nwant %v", rows, wantBounties)
		}
		if rows := rowsOf(t, got, "combat_bonds"); !reflect.DeepEqual(rows, []map[string]any{{"faction": "Sol Constitution Party", "estimated_cr": 20000.0}}) {
			t.Errorf("combat_bonds = %v", rows)
		}
		if got["estimated_bounties_cr"] != 17000.0 || got["estimated_combat_bonds_cr"] != 20000.0 || got["estimated_total_cr"] != 37000.0 {
			t.Errorf("sums = %v, %v, %v; want 17000, 20000, 37000", got["estimated_bounties_cr"], got["estimated_combat_bonds_cr"], got["estimated_total_cr"])
		}
		if got["counts_from"] != timestamp(countsFrom) || got["counts_from_reason"] != "oldest_journal" {
			t.Errorf("counts_from %v, %v; want the view's", got["counts_from"], got["counts_from_reason"])
		}
		for _, absent := range []string{"rows_left_out", "left_out_cr", "redemptions_naming_no_faction"} {
			if _, ok := got[absent]; ok {
				t.Errorf("%s is given with nothing to say: %v", absent, got[absent])
			}
		}
		if len(notKnownParts(t, got)) != 0 || len(warningsOf(t, got)) != 0 {
			t.Errorf("not_known %v, warnings %v; want neither", got["not_known"], got["warnings"])
		}
	})

	t.Run("nothing_unclaimed", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{vouchers: vouchersView(ledger(), ledger())}, unclaimedVouchers, map[string]any{})
		if len(rowsOf(t, got, "bounties")) != 0 || len(rowsOf(t, got, "combat_bonds")) != 0 {
			t.Errorf("rows = %v, %v; want both lists empty", got["bounties"], got["combat_bonds"])
		}
		for _, sum := range []string{"estimated_bounties_cr", "estimated_combat_bonds_cr", "estimated_total_cr"} {
			if got[sum] != 0.0 {
				t.Errorf("%s = %v, want 0: nothing unclaimed is an answer", sum, got[sum])
			}
		}
		if len(notKnownParts(t, got)) != 0 {
			t.Errorf("not_known = %v, want nothing", got["not_known"])
		}
	})

	t.Run("counts_from_a_death", func(t *testing.T) {
		v := uv1View()
		v.Vouchers.CountsFrom, v.Vouchers.CountsFromReason = fixedNow.Add(-time.Hour), commander.CountsFromLastDeath
		_, got := answerTo(t, &fakeTracker{vouchers: v}, unclaimedVouchers, map[string]any{})
		if got["counts_from"] != timestamp(fixedNow.Add(-time.Hour)) || got["counts_from_reason"] != "last_death" {
			t.Errorf("counts_from %v, %v; want the death", got["counts_from"], got["counts_from_reason"])
		}
	})

	t.Run("counts_from_the_look_back", func(t *testing.T) {
		v := uv1View()
		v.Vouchers.CountsFromReason = commander.CountsFromLookBackLimit
		_, got := answerTo(t, &fakeTracker{vouchers: v}, unclaimedVouchers, map[string]any{})
		if got["counts_from"] != timestamp(countsFrom) || got["counts_from_reason"] != "look_back_limit" {
			t.Errorf("counts_from %v, %v; want the look-back limit", got["counts_from"], got["counts_from_reason"])
		}
		// A start no file gave is left out.
		v.Vouchers.CountsFrom = time.Time{}
		if _, got := answerTo(t, &fakeTracker{vouchers: v}, unclaimedVouchers, map[string]any{}); got["counts_from"] != nil || got["counts_from_reason"] != "look_back_limit" {
			t.Errorf("counts_from %v, %v; want no time, and the reason", got["counts_from"], got["counts_from_reason"])
		}
	})

	t.Run("redemptions_naming_no_faction", func(t *testing.T) {
		v := uv1View()
		v.Vouchers.RedemptionsNamingNoFaction = 3
		v.Warnings = []commander.Warning{{Kind: commander.WarnRedemptionsNamingNoFaction, Count: 3}}
		_, got := answerTo(t, &fakeTracker{vouchers: v}, unclaimedVouchers, map[string]any{})
		if got["redemptions_naming_no_faction"] != 3.0 {
			t.Errorf("redemptions_naming_no_faction = %v, want 3", got["redemptions_naming_no_faction"])
		}
		if ws := warningsOf(t, got); len(ws) != 1 || !strings.Contains(ws[0], "named no faction") {
			t.Errorf("warnings = %q, want the one for parts naming no faction", ws)
		}
	})

	t.Run("more_than_the_row_limit", func(t *testing.T) {
		rows := make([]commander.VoucherRow, commander.MaxVoucherRows)
		for i := range rows {
			rows[i] = commander.VoucherRow{Faction: fmt.Sprintf("Made Up Faction %02d", i), Estimated: int64(10000 - i)}
		}
		bounties, bonds := ledger(rows...), ledger(rows[:2]...)
		bounties.LeftOut, bounties.LeftOutSum, bounties.Sum = 4, 1234, bounties.Sum+1234
		bonds.LeftOut, bonds.LeftOutSum, bonds.Sum = 1, 66, bonds.Sum+66
		_, got := answerTo(t, &fakeTracker{vouchers: vouchersView(bounties, bonds)}, unclaimedVouchers, map[string]any{})
		if n := len(rowsOf(t, got, "bounties")); n != commander.MaxVoucherRows {
			t.Errorf("the answer lists %d bounties, want %d", n, commander.MaxVoucherRows)
		}
		if got["rows_left_out"] != 5.0 || got["left_out_cr"] != 1300.0 {
			t.Errorf("rows_left_out %v, left_out_cr %v; want 5 and 1300, of both kinds", got["rows_left_out"], got["left_out_cr"])
		}
		if got["estimated_total_cr"] != float64(bounties.Sum+bonds.Sum) {
			t.Errorf("estimated_total_cr = %v, want %d, the rows left out included", got["estimated_total_cr"], bounties.Sum+bonds.Sum)
		}
	})

	t.Run("not_known", func(t *testing.T) {
		for _, k := range []commander.Known{commander.NotInJournals, commander.BeyondLookBack, commander.NotWrittenYet} {
			v := commander.VouchersView{Meta: commander.Meta{TakenAt: fixedNow, Game: commander.GameIsStarting}, Vouchers: commander.Vouchers{Known: k}}
			_, got := answerTo(t, &fakeTracker{vouchers: v}, unclaimedVouchers, map[string]any{})
			if len(rowsOf(t, got, "bounties")) != 0 || len(rowsOf(t, got, "combat_bonds")) != 0 {
				t.Errorf("%v: rows = %v, %v; want both empty", k, got["bounties"], got["combat_bonds"])
			}
			for _, absent := range []string{"counts_from", "counts_from_reason", "estimated_bounties_cr", "estimated_combat_bonds_cr", "estimated_total_cr"} {
				if _, ok := got[absent]; ok {
					t.Errorf("%v: %s is given", k, absent)
				}
			}
			if e := notKnownEntry(t, got, "vouchers"); e["why"] == "" || e["how_to_get_it"] == "" {
				t.Errorf("%v: not_known = %v, want why and how to get the vouchers", k, e)
			}
		}
	})
}

// TestUnclaimedVouchersDescriptionSaysItIsAnEstimate checks that the
// description says, in its first two sentences, that the figures are an
// estimate and of what, and why the true figure can differ.
func TestUnclaimedVouchersDescriptionSaysItIsAnEstimate(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{vouchers: uv1View()})
	d := strings.ToLower(listedTool(t, cs, unclaimedVouchers).Description)
	t.Run("in_the_first_two_sentences", func(t *testing.T) {
		sentences := strings.SplitAfterN(d, ". ", 3)
		if len(sentences) < 3 {
			t.Fatalf("description has fewer than three sentences: %q", d)
		}
		first := sentences[0] + sentences[1]
		for _, want := range []string{"estimate", "awards the journal recorded since counts_from", "less what the journal shows as redeemed", "by faction"} {
			if !strings.Contains(first, want) {
				t.Errorf("the first two sentences do not say %q: %q", want, first)
			}
		}
	})
	for name, wants := range map[string][]string{
		"awards_without_a_line": {"awards some vouchers without writing a line", "redeems some without naming a faction", "higher or lower", "a death clears every voucher"},
		"broker_cut":            {"where a redemption line gives a broker's share", "takes off the amount before the share"},
		"other_kinds":           {"vouchers of other kinds", "are not counted"},
	} {
		t.Run(name, func(t *testing.T) {
			for _, want := range wants {
				if !strings.Contains(d, want) {
					t.Errorf("description does not say %q", want)
				}
			}
		})
	}
	// Every reason the estimate counts from is named.
	for _, r := range commander.AllCountsFromReasons() {
		if !strings.Contains(d, string(r)) {
			t.Errorf("description does not name the reason %s", r)
		}
	}
}

// largestUnclaimedVouchers is the most rows an answer lists of both kinds,
// every faction's name long and every figure the largest, with every
// warning.
func largestUnclaimedVouchers(t *testing.T) {
	rows := make([]commander.VoucherRow, commander.MaxVoucherRows)
	for i := range rows {
		rows[i] = commander.VoucherRow{Faction: longText(60), Estimated: 1<<63 - 1}
	}
	l := commander.VoucherLedger{Rows: rows, Sum: 1<<63 - 1, LeftOut: 999999999, LeftOutSum: 1<<63 - 1}
	v := vouchersView(l, l)
	v.Vouchers.Total, v.Vouchers.RedemptionsNamingNoFaction = 1<<63-1, 999999999
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	text, got := answerTo(t, &fakeTracker{vouchers: v}, unclaimedVouchers, map[string]any{})
	if len(rowsOf(t, got, "bounties")) != commander.MaxVoucherRows || len(rowsOf(t, got, "combat_bonds")) != commander.MaxVoucherRows {
		t.Fatalf("the answer is not the largest: %d and %d rows", len(rowsOf(t, got, "bounties")), len(rowsOf(t, got, "combat_bonds")))
	}
	fitsBudget(t, text)
}

// unclaimedVouchersFields are the property paths unclaimed_vouchers may
// answer with.
var unclaimedVouchersFields = append([]string{
	"counts_from", "counts_from_reason",
	"bounties", "bounties[]", "bounties[].faction", "bounties[].estimated_cr",
	"combat_bonds", "combat_bonds[]", "combat_bonds[].faction", "combat_bonds[].estimated_cr",
	"estimated_bounties_cr", "estimated_combat_bonds_cr", "estimated_total_cr",
	"rows_left_out", "left_out_cr", "redemptions_naming_no_faction",
}, envelopeFields...)

// onlyListedUnclaimedVouchers fills a vouchers view with a marker in every
// text it can hold, and checks that the answer holds only
// unclaimed_vouchers' fields, each marker only where its field goes.
func onlyListedUnclaimedVouchers(t *testing.T) {
	bounties := ledger(commander.VoucherRow{Faction: "M-bountyfaction", Estimated: 9101})
	bounties.LeftOut, bounties.LeftOutSum = 1, 9102
	bonds := ledger(commander.VoucherRow{Faction: "M-bondfaction", Estimated: 9103})
	v := vouchersView(bounties, bonds)
	v.Vouchers.CountsFromReason = "M-reason"
	v.Vouchers.RedemptionsNamingNoFaction = 9104
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	requireEveryStringMarked(t, reflect.ValueOf(v.Vouchers), "Vouchers")

	text, got := answerTo(t, &fakeTracker{vouchers: v}, unclaimedVouchers, map[string]any{})
	onlyListed(t, text, got, unclaimedVouchersFields, map[string]string{
		"M-bountyfaction": "bounties[].faction", "M-bondfaction": "combat_bonds[].faction", "M-reason": "counts_from_reason",
	})
	if got["rows_left_out"] != 1.0 || got["left_out_cr"] != 9102.0 || got["redemptions_naming_no_faction"] != 9104.0 {
		t.Errorf("rows_left_out %v, left_out_cr %v, redemptions_naming_no_faction %v; the test no longer reaches them",
			got["rows_left_out"], got["left_out_cr"], got["redemptions_naming_no_faction"])
	}
}

// unclaimedVouchersDescriptionRules checks what unclaimed_vouchers'
// description must say.
func unclaimedVouchersDescriptionRules(t *testing.T) {
	descriptionRules(t, &fakeTracker{vouchers: uv1View()}, unclaimedVouchers,
		"Estimates how much the player holds in unclaimed bounties and combat bonds in Elite Dangerous",
		"by faction", "an estimate", // what it answers
		"journal files on this pc", "changes nothing", "calls no outside service", // what it reads
		"higher or lower", "a death clears every voucher", "counts_from_reason", // why it is an estimate
		"where a redemption line gives a broker's share", "vouchers of other kinds",
		fmt.Sprintf("at most %d factions of each kind", commander.MaxVoucherRows), // the limit, from commander
		"as_of is the time of the newest journal line",
	)
}

// TestVoucherTextOnABrokersShare checks what the description of
// unclaimed_vouchers says of a broker's share: that where a redemption line
// gives one, the estimate takes off the amount before it, so the redemption
// paid out less than the estimate fell by; that the game's update 4.5.0.0
// removed Interstellar Factors, which was such a broker; and that the server
// does not know whether a later build's redemption gives a share. It no
// longer speaks of a redemption through a broker as a thing the player can do
// now, and does not say Interstellar Factors was the only broker.
func TestVoucherTextOnABrokersShare(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{vouchers: uv1View()})
	d := listedTool(t, cs, unclaimedVouchers).Description
	for _, want := range []string{
		"Where a redemption line gives a broker's share, the estimate takes off the amount before the share",
		"so that redemption paid out less than the estimate fell by",
		"the game's update 4.5.0.0 removed Interstellar Factors, which was such a broker",
		"the server does not know whether a redemption of a later build gives a share",
	} {
		if !strings.Contains(d, want) {
			t.Errorf("the description does not say %q: %s", want, d)
		}
	}
	lower := strings.ToLower(d)
	for _, not := range []string{
		"a redemption through a broker pays less", "a broker's cut is not taken off",
		"only broker", "the one broker", "no other broker",
	} {
		if strings.Contains(lower, not) {
			t.Errorf("the description says %q: %s", not, d)
		}
	}
}
