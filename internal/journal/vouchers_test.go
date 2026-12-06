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

	t.Run("faction_symbol_is_its_name", func(t *testing.T) {
		// The game names the faction of a bond for a Thargoid kill by its
		// symbol, and the redemption of it by the bare name: both decode to
		// the bare name. The localised name beside it is not read.
		bond := decodeOne(t, `{ "timestamp":"2026-12-01T18:00:00Z", "event":"FactionKillBond", "Reward":80000, `+
			`"AwardingFaction":"$faction_PilotsFederation;", "AwardingFaction_Localised":"Pilots' Federation", `+
			`"VictimFaction":"$faction_Thargoid;", "VictimFaction_Localised":"Thargoids" }`).(commander.VoucherAwarded)
		if want := []commander.FactionAmount{{Faction: "PilotsFederation", Amount: 80000}}; !reflect.DeepEqual(bond.Awards, want) {
			t.Errorf("a Thargoid bond = %+v, want %+v", bond.Awards, want)
		}
		redeemed := decodeOne(t, journaltest.RedeemVoucher{Type: "CombatBond", Faction: "PilotsFederation", Amount: 80000}.Line()).(commander.VouchersRedeemed)
		if want := []commander.FactionAmount{{Faction: "PilotsFederation", Amount: 80000}}; !reflect.DeepEqual(redeemed.Parts, want) {
			t.Errorf("its redemption = %+v, want %+v", redeemed.Parts, want)
		}
		// Every faction field of a voucher line reads the symbol the same
		// way; a name that is not a symbol is kept as it is.
		bounty := decodeOne(t, journaltest.Bounty{Rewards: []journaltest.BountyReward{
			{Faction: "$faction_Federation;", Reward: 100}, {Faction: "$faction_;", Reward: 200}, {Faction: "Mother Gaia", Reward: 300},
		}}.Line()).(commander.VoucherAwarded)
		if want := amountsOf("Federation", 100, "$faction_;", 200, "Mother Gaia", 300); !reflect.DeepEqual(bounty.Awards, want) {
			t.Errorf("bounty rewards = %+v, want %+v", bounty.Awards, want)
		}
		other := decodeOne(t, journaltest.FactionBounty{Faction: "$faction_Empire;", Reward: 50}.Line()).(commander.VoucherAwarded)
		parts := decodeOne(t, journaltest.RedeemVoucher{Factions: []journaltest.RedeemedFaction{{Faction: "$faction_Empire;", Amount: 50}}}.Line()).(commander.VouchersRedeemed)
		if other.Awards[0].Faction != "Empire" || parts.Parts[0].Faction != "Empire" {
			t.Errorf("a bounty of one faction = %+v, a redemption's list = %+v; want each named Empire", other.Awards, parts.Parts)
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

// amountsOf turns pairs of a faction and an amount into FactionAmounts.
func amountsOf(pairs ...any) []commander.FactionAmount {
	var out []commander.FactionAmount
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, commander.FactionAmount{Faction: pairs[i].(string), Amount: int64(pairs[i+1].(int))})
	}
	return out
}

// TestTrackerThargoidBondRedeemed runs the vouchers question on a folder in
// which a bond for a Thargoid kill, named by the game's symbol, is redeemed
// under the bare name: the redemption takes it, so nothing is left.
func TestTrackerThargoidBondRedeemed(t *testing.T) {
	day := clock(2026, 12, 1, 12, 0)
	f := journaltest.New(t)
	f.Journal(journaltest.Name(day, 1), append(append([]string{header(day)}, loginBlock(day, "Sol")...),
		`{ "timestamp":"`+day.Add(time.Minute).Format(time.RFC3339)+`", "event":"FactionKillBond", "Reward":80000, `+
			`"AwardingFaction":"$faction_PilotsFederation;", "AwardingFaction_Localised":"Pilots' Federation", `+
			`"VictimFaction":"$faction_Thargoid;", "VictimFaction_Localised":"Thargoids" }`,
		journaltest.FactionKillBond{At: day.Add(2 * time.Minute), AwardingFaction: "$faction_PilotsFederation;", Reward: 20000}.Line(),
		journaltest.RedeemVoucher{At: day.Add(3 * time.Minute), Type: "CombatBond", Faction: "PilotsFederation", Amount: 80000}.Line())...)
	v, err := trackerOn(f, day.Add(time.Hour)).Vouchers(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if want := []commander.VoucherRow{{Faction: "PilotsFederation", Estimated: 20000}}; !reflect.DeepEqual(v.Vouchers.CombatBonds.Rows, want) {
		t.Errorf("combat bonds = %+v, want %+v: the redemption takes from the award", v.Vouchers.CombatBonds.Rows, want)
	}
	if v.Vouchers.Total != 20000 || v.Vouchers.RedemptionsNamingNoFaction != 0 {
		t.Errorf("total %d, %d parts naming no faction; want 20000 and 0", v.Vouchers.Total, v.Vouchers.RedemptionsNamingNoFaction)
	}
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
