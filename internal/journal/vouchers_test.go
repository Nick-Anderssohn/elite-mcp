package journal

import (
	"reflect"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestVoucherLineShapes checks what the voucher lines keep of the shapes the
// game writes: the kind of a redemption by its Type, in any case; a faction
// left out, which is an empty name and never drops the line; and the lines a
// list that cannot be read drops.
func TestVoucherLineShapes(t *testing.T) {
	t.Run("redemption_kinds", func(t *testing.T) {
		for word, want := range map[string]commander.VoucherKind{
			"bounty": commander.VoucherBounty, "Bounty": commander.VoucherBounty,
			"CombatBond": commander.VoucherCombatBond, "combatbond": commander.VoucherCombatBond,
			"trade": commander.VoucherOfAnotherKind, "settlement": commander.VoucherOfAnotherKind,
			"scannable": commander.VoucherOfAnotherKind, "codex": commander.VoucherOfAnotherKind, "": commander.VoucherOfAnotherKind,
		} {
			line := `{ "timestamp":"2026-12-01T18:00:00Z", "event":"RedeemVoucher", "Type":"` + word + `", "Amount":100, "Faction":"Mother Gaia" }`
			if got := decodeOne(t, line).(commander.VouchersRedeemed).Kind; got != want {
				t.Errorf("Type %q = %v, want %v", word, got, want)
			}
		}
	})

	t.Run("no_faction_is_an_empty_name", func(t *testing.T) {
		bond := decodeOne(t, journaltest.FactionKillBond{Reward: 700, Omit: []string{"AwardingFaction"}}.Line()).(commander.VoucherAwarded)
		if want := []commander.FactionAmount{{Amount: 700}}; !reflect.DeepEqual(bond.Awards, want) {
			t.Errorf("a bond with no faction = %+v, want %+v", bond.Awards, want)
		}
		bounty := decodeOne(t, journaltest.FactionBounty{Reward: 300, Omit: []string{"Faction"}}.Line()).(commander.VoucherAwarded)
		if want := []commander.FactionAmount{{Amount: 300}}; !reflect.DeepEqual(bounty.Awards, want) {
			t.Errorf("a bounty with no faction = %+v, want %+v", bounty.Awards, want)
		}
		// A redemption with neither a list nor a faction gives no part; one
		// with an empty list, none either.
		none := decodeOne(t, journaltest.RedeemVoucher{Amount: 900, Omit: []string{"Faction"}}.Line()).(commander.VouchersRedeemed)
		if none.Parts != nil || none.Amount != 900 || none.BrokerPercent.Given {
			t.Errorf("a redemption naming no faction = %+v, want no part, its total, no broker", none)
		}
		empty := decodeOne(t, journaltest.RedeemVoucher{Amount: 900, Factions: []journaltest.RedeemedFaction{}}.Line()).(commander.VouchersRedeemed)
		if len(empty.Parts) != 0 {
			t.Errorf("a redemption with an empty list = %+v, want no part", empty)
		}
		// A list is read before a faction beside it.
		both := `{ "timestamp":"2026-12-01T18:00:00Z", "event":"RedeemVoucher", "Type":"bounty", "Amount":10, ` +
			`"Factions":[ { "Faction":"Mother Gaia", "Amount":10 } ], "Faction":"Sol Workers' Party" }`
		if got := decodeOne(t, both).(commander.VouchersRedeemed).Parts; !reflect.DeepEqual(got, []commander.FactionAmount{{Faction: "Mother Gaia", Amount: 10}}) {
			t.Errorf("a redemption with a list and a faction = %+v, want the list's", got)
		}
	})

	t.Run("dropped", func(t *testing.T) {
		for name, line := range map[string]string{
			"a_reward_with_no_amount": journaltest.Bounty{Rewards: []journaltest.BountyReward{{Faction: "Mother Gaia", Omit: []string{"Reward"}}}}.Line(),
			"a_null_reward":           `{ "timestamp":"2026-12-01T18:00:00Z", "event":"Bounty", "Rewards":[ null ] }`,
			"rewards_that_are_no_list": `{ "timestamp":"2026-12-01T18:00:00Z", "event":"Bounty", "Rewards":{ "Faction":"Mother Gaia" }, ` +
				`"Reward":5 }`,
			"a_reward_as_text":       `{ "timestamp":"2026-12-01T18:00:00Z", "event":"FactionKillBond", "Reward":"5", "AwardingFaction":"Mother Gaia" }`,
			"a_part_with_no_amount":  journaltest.RedeemVoucher{Factions: []journaltest.RedeemedFaction{{Faction: "Mother Gaia", Omit: []string{"Amount"}}}}.Line(),
			"a_null_part":            `{ "timestamp":"2026-12-01T18:00:00Z", "event":"RedeemVoucher", "Type":"bounty", "Amount":5, "Factions":[ null ] }`,
			"a_broker_share_as_text": `{ "timestamp":"2026-12-01T18:00:00Z", "event":"RedeemVoucher", "Type":"bounty", "Amount":5, "BrokerPercentage":"25" }`,
			"an_amount_with_a_fraction": `{ "timestamp":"2026-12-01T18:00:00Z", "event":"RedeemVoucher", "Type":"bounty", ` +
				`"Amount":5.5 }`,
		} {
			if events, _, ok := decodeLine([]byte(line)); ok || events != nil {
				t.Errorf("%s: kept, want the line dropped", name)
			}
		}
	})
}

// TestTrackerVouchersOnAFolder runs the vouchers question on a folder
// written as the game writes it: awards and a redemption in an older file,
// more in the newest, and no death, so the walk reads both and the ledger
// counts from the oldest file.
func TestTrackerVouchersOnAFolder(t *testing.T) {
	day1 := clock(2026, 12, 1, 12, 0)
	day2 := clock(2026, 12, 2, 12, 0)
	f := journaltest.New(t)
	f.Journal(journaltest.Name(day1, 1), append(append([]string{header(day1)}, loginBlock(day1, "Sol")...),
		journaltest.Bounty{At: day1.Add(time.Minute), Rewards: []journaltest.BountyReward{
			{Faction: "Mother Gaia", Reward: 10000}, {Faction: "Sol Workers' Party", Reward: 5000},
		}}.Line(),
		journaltest.RedeemVoucher{At: day1.Add(2 * time.Minute), Factions: []journaltest.RedeemedFaction{{Faction: "Mother Gaia", Amount: 10000}}}.Line(),
		journaltest.Shutdown{At: day1.Add(time.Hour)}.Line())...)
	f.Journal(journaltest.Name(day2, 1), append(append([]string{header(day2)}, loginBlock(day2, "Sol")...),
		journaltest.FactionKillBond{At: day2.Add(time.Minute), AwardingFaction: "Sol Constitution Party", Reward: 20000}.Line(),
		journaltest.RedeemVoucher{At: day2.Add(2 * time.Minute), Type: "codex", Amount: 500}.Line())...)
	v, err := trackerOn(f, day2.Add(time.Hour)).Vouchers(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	got := v.Vouchers
	if got.Known != commander.KnownYes || v.Counts.FilesWalked != 2 {
		t.Fatalf("vouchers = %+v after %d files, want them known after both", got, v.Counts.FilesWalked)
	}
	if want := []commander.VoucherRow{{Faction: "Sol Workers' Party", Estimated: 5000}}; !reflect.DeepEqual(got.Bounties.Rows, want) {
		t.Errorf("bounties = %+v, want %+v", got.Bounties.Rows, want)
	}
	if want := []commander.VoucherRow{{Faction: "Sol Constitution Party", Estimated: 20000}}; !reflect.DeepEqual(got.CombatBonds.Rows, want) {
		t.Errorf("combat bonds = %+v, want %+v", got.CombatBonds.Rows, want)
	}
	if got.Total != 25000 || got.CountsFromReason != commander.CountsFromOldestJournal || !got.CountsFrom.Equal(day1) {
		t.Errorf("total %d from %v, %v; want 25000 from the oldest file's start %v", got.Total, got.CountsFrom, got.CountsFromReason, day1)
	}
}
