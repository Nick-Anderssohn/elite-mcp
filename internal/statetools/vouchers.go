package statetools

import (
	"context"
	"strconv"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// unclaimedVouchersName is the tool's name.
const unclaimedVouchersName = "unclaimed_vouchers"

// unclaimedVouchersDescription is what the model reads to decide when and how
// to call the tool. Its first two sentences say that the figures are an
// estimate, and of what. It then says why the true figure can differ, that a
// death clears the vouchers, what brokersShareSentence says of a broker's
// share, that vouchers of other kinds are not counted, the limit of rows, and
// ends with one example call.
var unclaimedVouchersDescription = "Estimates how much the player holds in unclaimed bounties and combat bonds in Elite Dangerous, by faction; every figure is an estimate, not the game's own count. " +
	"The figures are the awards the journal recorded since counts_from, less what the journal shows as redeemed, by faction. " +
	"The game awards some vouchers without writing a line, and redeems some without naming a faction, so the true figure can be higher or lower; " +
	"redemptions_naming_no_faction counts the parts of redemptions that named none, which may still be counted here. " +
	"A death clears every voucher, so the estimate counts from the last death; with no death in the journal files read, from the oldest of them. " +
	"counts_from_reason says which: last_death, oldest_journal, the oldest journal file on this PC, or look_back_limit, the oldest of the last " + strconv.Itoa(lookBackDays) + " days, older files not being read. " +
	brokersShareSentence +
	"Vouchers of other kinds, such as trade, exploration data, codex, settlement and scan data vouchers, are not counted. " +
	"It reads the game's own journal files on this PC, and changes nothing; it calls no outside service. " +
	"At most " + strconv.Itoa(commander.MaxVoucherRows) + " factions of each kind are listed, the largest first; rows_left_out and left_out_cr say what is left out, and the sums count it. " +
	envelopeSentences + "\n" +
	`Example: {}`

// brokersShareSentence is what unclaimed_vouchers says of a broker's share of
// a redemption. commander takes off the amount before the share, which is a
// rule of the server; that the game's update 4.5.0.0 removed Interstellar
// Factors, a broker, is a fact of the game, from Frontier's update notes. It
// says what a redemption line gives, not what the player can do now, and
// does not say that Interstellar Factors was the only broker.
const brokersShareSentence = "Where a redemption line gives a broker's share, the estimate takes off the amount before the share, " +
	"so that redemption paid out less than the estimate fell by; the game's update 4.5.0.0 removed Interstellar Factors, which was such a broker, " +
	"and the server does not know whether a redemption of a later build gives a share. "

// unclaimedVouchersInput is the tool's arguments: none.
type unclaimedVouchersInput struct{}

// unclaimedVouchersOutput is the tool's answer. A part that is not known is
// left out and listed in not_known.
type unclaimedVouchersOutput struct {
	CountsFrom                 string          `json:"counts_from,omitempty" jsonschema:"The time the estimate counts from, in UTC, RFC 3339: the last death, or the start of the oldest journal file read."`
	CountsFromReason           string          `json:"counts_from_reason,omitempty" jsonschema:"Why the estimate counts from counts_from: last_death, oldest_journal or look_back_limit."`
	Bounties                   []voucherOutput `json:"bounties" jsonschema:"One row for each faction with unclaimed bounties, the largest first. Empty when there are none, or when the vouchers are not known."`
	CombatBonds                []voucherOutput `json:"combat_bonds" jsonschema:"One row for each faction with unclaimed combat bonds, the largest first. Empty when there are none, or when the vouchers are not known."`
	EstimatedBountiesCr        *int64          `json:"estimated_bounties_cr,omitempty" jsonschema:"The estimated bounties of every faction added up, those left out included, in credits."`
	EstimatedCombatBondsCr     *int64          `json:"estimated_combat_bonds_cr,omitempty" jsonschema:"The estimated combat bonds of every faction added up, those left out included, in credits."`
	EstimatedTotalCr           *int64          `json:"estimated_total_cr,omitempty" jsonschema:"estimated_bounties_cr plus estimated_combat_bonds_cr, in credits."`
	RowsLeftOut                *int            `json:"rows_left_out,omitempty" jsonschema:"How many factions' rows are not listed, of both kinds, past the most one answer lists. Present only then."`
	LeftOutCr                  *int64          `json:"left_out_cr,omitempty" jsonschema:"The estimates of the rows left out, added up, in credits. Present with rows_left_out."`
	RedemptionsNamingNoFaction *int            `json:"redemptions_naming_no_faction,omitempty" jsonschema:"How many parts of redemptions since counts_from named no faction, so took from no row: the estimate may still hold vouchers they paid. Present only when above zero."`
	envelope
}

// voucherOutput is one faction's unclaimed vouchers of one kind.
type voucherOutput struct {
	Faction     string `json:"faction" jsonschema:"The faction that awarded the vouchers, as the game names it; the Pilots' Federation, which pays the bonds for Thargoid kills, is PilotsFederation."`
	EstimatedCr int64  `json:"estimated_cr" jsonschema:"The estimate of the faction's unclaimed vouchers of this kind, in credits."`
}

// vouchersPart is the vouchers when they are not known.
var vouchersPart = part{
	name:     "vouchers",
	how:      "The game writes a commander's awards and redemptions from their login on.",
	arriving: "The game writes them as the login loads; ask again in a moment.",
}

// unclaimedVouchersDef returns the tool's Def. It takes no argument. The tool
// reads files on this PC only, so it is not open-world.
func unclaimedVouchersDef() toolkit.Def {
	return toolkit.Def{
		Name:        unclaimedVouchersName,
		Description: unclaimedVouchersDescription,
		OpenWorld:   false,
	}
}

func addUnclaimedVouchers(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, unclaimedVouchersDef(), func(ctx context.Context, _ unclaimedVouchersInput) (unclaimedVouchersOutput, error) {
		v, err := ask(ctx, e, t.Vouchers, func(v commander.VouchersView) commander.Meta { return v.Meta })
		if err != nil {
			return unclaimedVouchersOutput{}, err
		}
		return vouchersOut(v), nil
	})
}

// vouchersOut maps a view to the answer, field by field. Only the fields
// named here reach the model. Every figure and the order are commander's.
func vouchersOut(v commander.VouchersView) unclaimedVouchersOutput {
	out := unclaimedVouchersOutput{Bounties: []voucherOutput{}, CombatBonds: []voucherOutput{}}
	l := v.Vouchers
	if l.Known != commander.KnownYes {
		out.envelope = newEnvelope(v.Meta, []notKnown{vouchersPart.missing(l.Known)})
		return out
	}
	if !l.CountsFrom.IsZero() {
		out.CountsFrom = timestamp(l.CountsFrom)
	}
	out.CountsFromReason = string(l.CountsFromReason)
	out.Bounties, out.CombatBonds = voucherRows(l.Bounties), voucherRows(l.CombatBonds)
	out.EstimatedBountiesCr, out.EstimatedCombatBondsCr = ptr(l.Bounties.Sum), ptr(l.CombatBonds.Sum)
	out.EstimatedTotalCr = ptr(l.Total)
	if n := l.Bounties.LeftOut + l.CombatBonds.LeftOut; n > 0 {
		out.RowsLeftOut = ptr(n)
		out.LeftOutCr = ptr(l.Bounties.LeftOutSum + l.CombatBonds.LeftOutSum)
	}
	if l.RedemptionsNamingNoFaction > 0 {
		out.RedemptionsNamingNoFaction = ptr(l.RedemptionsNamingNoFaction)
	}
	out.envelope = newEnvelope(v.Meta, nil)
	return out
}

// voucherRows maps one kind's rows, in commander's order.
func voucherRows(l commander.VoucherLedger) []voucherOutput {
	out := make([]voucherOutput, 0, len(l.Rows))
	for _, r := range l.Rows {
		out = append(out, voucherOutput{Faction: r.Faction, EstimatedCr: r.Estimated})
	}
	return out
}
