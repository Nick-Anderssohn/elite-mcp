package engineering

import (
	"cmp"
	"slices"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// MaxTradeOptions is the most options Trade returns. The rest are counted in
// TradeResult.OptionsLeftOut.
const MaxTradeOptions = 10

// The trader's factors. One grade up costs upFactor for 1; one grade down
// gives downFactor for 1; another group of the same category costs
// groupFactor for 1 at the same grade. The factors multiply.
const (
	upFactor    = 6
	downFactor  = 3
	groupFactor = 6
)

// TradeRate returns the trader's batch for paying with one material to get
// another: pay units of from give receive units of to, the pair in lowest
// terms. With up the grades to is above from and down the grades it is below,
// from pays 6^up, times 6 when the two are in different trader groups, and
// receives 3^down.
//
// ok is false when the two cannot be traded for each other: they are of
// different categories; either has no trader group; to's grade is in doubt
// (it has no cap), since the rate depends on the grade; either grade is not
// 1 to 5; or they are the same material, which within one group is the same
// grade. A from whose grade is in doubt can still pay, when it has a trader
// group.
func TradeRate(from, to gamedata.Material) (pay, receive int, ok bool) {
	if from.Category != to.Category || from.TraderGroup == "" || to.TraderGroup == "" {
		return 0, 0, false
	}
	if !validGrade(from.Grade) || !validGrade(to.Grade) {
		return 0, 0, false
	}
	if _, capped := gamedata.MaterialCap(to); !capped {
		return 0, 0, false
	}
	sameGroup := from.TraderGroup == to.TraderGroup
	if from.Symbol == to.Symbol || (sameGroup && from.Grade == to.Grade) {
		return 0, 0, false
	}
	pay, receive = 1, 1
	for range max(to.Grade-from.Grade, 0) {
		pay *= upFactor
	}
	for range max(from.Grade-to.Grade, 0) {
		receive *= downFactor
	}
	if !sameGroup {
		pay *= groupFactor
	}
	d := gcd(pay, receive)
	return pay / d, receive / d, true
}

// validGrade says whether g is a material's grade, 1 to 5.
func validGrade(g int) bool {
	return g >= gamedata.MinMaterialGrade && g <= gamedata.MaxMaterialGrade
}

// gcd returns the greatest common divisor of two numbers above 0.
func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// TradeRequest is what Trade works on.
type TradeRequest struct {
	// Target is the material wanted.
	Target gamedata.Material
	// Count is how many units are wanted, 1 or more. A count below 1 is
	// taken as 1, the least a trade can ask for.
	Count int
	// Holdings is what the player holds, by material symbol in any of the
	// journal's forms. A count below 0 counts as 0.
	Holdings map[string]int
	// Reserved is what a plan needs of each material, by symbol: never
	// spent. Nil or empty when the call carries no plan. A count below 0
	// counts as 0.
	Reserved map[string]int
}

// NoTradeReason says why a trade has no option. Its values are words for the
// model.
type NoTradeReason string

// The reasons a trade has no option, in the order Trade checks them: the
// first that fits is given.
const (
	// NoTradeCannotBeTraded: the target has no trader group; no trader
	// deals in it.
	NoTradeCannotBeTraded NoTradeReason = "cannot_be_traded"
	// NoTradeGradeInDoubt: the target has a trader group but its grade is in
	// doubt, so it has no cap and the rate is not known.
	NoTradeGradeInDoubt NoTradeReason = "grade_in_doubt"
	// NoTradeAtCap: the player holds the target's cap or more.
	NoTradeAtCap NoTradeReason = "at_cap"
	// NoTradeNothingToPayWith: nothing the player holds, less what the plan
	// keeps, can pay for one batch that fits under the cap.
	NoTradeNothingToPayWith NoTradeReason = "nothing_to_pay_with"
)

// TradeOption is one source material paying for the target.
type TradeOption struct {
	// Source is the material paid with.
	Source gamedata.Material
	// Pay is the units of Source paid; Receive the units of the target
	// received. Each is a whole number of batches, and each is 1 or more.
	Pay, Receive int
	// GivesWholeCount is true when Receive is at least the count planned.
	GivesWholeCount bool
	// BatchPay for BatchReceive is the trader's batch, TradeRate's pair.
	BatchPay, BatchReceive int
	// Held is what the player holds of Source; Kept what the plan keeps of
	// it, 0 with no plan; LeftAfter what the player holds of it after the
	// trade, never below Kept.
	Held, Kept, LeftAfter int
	// Cost is Pay × 6^(Source's grade − 1): every unit counted as the grade
	// 1 units it would take to trade up to it within a group. The options
	// that give the whole count are ordered by it.
	Cost int
}

// TradeResult is what Trade works out.
type TradeResult struct {
	// Target is the material wanted, as asked.
	Target gamedata.Material
	// Held is what the player holds of the target.
	Held int
	// Cap is the most of the target a player can hold, and Room the cap less
	// Held, never below 0. Both are 0, and HasCap false, when the target's
	// grade is in doubt.
	Cap, Room int
	HasCap    bool
	// CountAsked is the count asked for; CountPlanned the count the options
	// are worked out for: CountAsked, or Room when that is smaller.
	// CutToRoom is true when the room made CountPlanned smaller.
	CountAsked, CountPlanned int
	CutToRoom                bool
	// Options are at most MaxTradeOptions, in order: those that give the
	// whole count first, the lowest Cost first, then the fewest units paid,
	// then by the source's name; then those that do not, the one that
	// receives most first. OptionsLeftOut counts the options past the limit.
	Options        []TradeOption
	OptionsLeftOut int
	// RuledOutByPlan counts the materials that are no option with what
	// Reserved keeps of them and would be one, for the same count and the same
	// room, if it kept nothing. They are neither in Options nor in
	// OptionsLeftOut. It is 0 when the trade was not worked out: when NoTrade
	// is any reason but NoTradeNothingToPayWith.
	RuledOutByPlan int
	// NoTrade is why there is no option. It is empty when Options is not.
	NoTrade NoTradeReason
}

// Trade works out the options for getting Count units of Target from what the
// player holds, each paying with one source material at the trader's rate.
//
// An option takes the fewest batches that give at least the count planned;
// if those would pass the room under the target's cap, the most batches that
// fit. It pays with what the player holds of the source less what Reserved
// keeps of it, and when that cannot pay for the batches it takes the most it
// can pay for. A source that cannot pay for one batch, or whose one batch
// would pass the room, is no option. No option spends a material below what
// Reserved keeps of it. A source that is no option only because of what
// Reserved keeps is counted in RuledOutByPlan.
//
// Trade changes none of its arguments, and gives the same result for the same
// arguments.
func Trade(req TradeRequest) TradeResult {
	held := symbolCounts(req.Holdings)
	kept := symbolCounts(req.Reserved)
	target := req.Target
	res := TradeResult{
		Target:     target,
		Held:       held[gamedata.Normalize(target.Symbol)],
		CountAsked: max(req.Count, 1),
	}
	limit, capped := gamedata.MaterialCap(target)
	if capped {
		res.Cap, res.HasCap = limit, true
		res.Room = max(limit-res.Held, 0)
		res.CountPlanned = min(res.CountAsked, res.Room)
		res.CutToRoom = res.CountPlanned < res.CountAsked
	}
	switch {
	case target.TraderGroup == "":
		res.NoTrade = NoTradeCannotBeTraded
		return res
	case !capped:
		res.NoTrade = NoTradeGradeInDoubt
		return res
	case res.Room == 0:
		res.NoTrade = NoTradeAtCap
		return res
	}
	var options []TradeOption
	for _, source := range gamedata.AllMaterials() {
		optionKeeping := func(keep int) (TradeOption, bool) {
			return tradeOption(source, target, res.CountPlanned, res.Room, held[source.Symbol], keep)
		}
		if o, ok := optionKeeping(kept[source.Symbol]); ok {
			options = append(options, o)
		} else if _, ok := optionKeeping(0); ok {
			res.RuledOutByPlan++
		}
	}
	if len(options) == 0 {
		res.NoTrade = NoTradeNothingToPayWith
		return res
	}
	slices.SortFunc(options, compareOptions)
	if len(options) > MaxTradeOptions {
		res.OptionsLeftOut = len(options) - MaxTradeOptions
		options = options[:MaxTradeOptions]
	}
	res.Options = options
	return res
}

// tradeOption works out the option of paying with source for planned units
// of target, with room under the target's cap and held and kept of source.
// ok is false when source cannot be traded for target, cannot pay for one
// batch, or one batch would pass the room.
func tradeOption(source, target gamedata.Material, planned, room, held, kept int) (TradeOption, bool) {
	batchPay, batchReceive, ok := TradeRate(source, target)
	if !ok {
		return TradeOption{}, false
	}
	free := max(held-kept, 0)
	batches := (planned + batchReceive - 1) / batchReceive
	if batches*batchReceive > room {
		batches = room / batchReceive
	}
	batches = min(batches, free/batchPay)
	if batches < 1 {
		return TradeOption{}, false
	}
	o := TradeOption{
		Source:       source,
		Pay:          batches * batchPay,
		Receive:      batches * batchReceive,
		BatchPay:     batchPay,
		BatchReceive: batchReceive,
		Held:         held,
		Kept:         kept,
	}
	o.GivesWholeCount = o.Receive >= planned
	o.LeftAfter = held - o.Pay
	o.Cost = o.Pay
	for range source.Grade - gamedata.MinMaterialGrade {
		o.Cost *= upFactor
	}
	return o, true
}

// compareOptions orders two options: those that give the whole count first,
// the lowest cost first, then the fewest units paid; then those that do not,
// the one that receives most first; then by the source's name, then its
// symbol.
func compareOptions(a, b TradeOption) int {
	if a.GivesWholeCount != b.GivesWholeCount {
		if a.GivesWholeCount {
			return -1
		}
		return 1
	}
	if !a.GivesWholeCount {
		if c := cmp.Compare(b.Receive, a.Receive); c != 0 {
			return c
		}
	}
	return cmp.Or(
		cmp.Compare(a.Cost, b.Cost),
		cmp.Compare(a.Pay, b.Pay),
		cmp.Compare(a.Source.Name, b.Source.Name),
		cmp.Compare(a.Source.Symbol, b.Source.Symbol),
	)
}

// symbolCounts returns counts by symbol in normal form, each 0 or more. Two
// keys of one symbol are added together.
func symbolCounts(counts map[string]int) map[string]int {
	out := make(map[string]int, len(counts))
	for symbol, n := range counts {
		out[gamedata.Normalize(symbol)] += n
	}
	for symbol, n := range out {
		out[symbol] = max(n, 0)
	}
	return out
}
