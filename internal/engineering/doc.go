// Package engineering is the engineering planner's arithmetic: how many rolls
// a grade takes at a rank with an engineer, where an entry of a plan starts,
// which engineer is assumed, and what a plan needs in all; the material
// trader's rates, with the options for a trade; and the synthesis count, how
// many times each synthesis recipe can be made from what is held. It holds
// every pure function that sets a recipe of gamedata against the holdings by
// symbol.
//
// It is handed plain values and returns plain values. It knows nothing of the
// journal, the Tracker or MCP, takes no type of commander, and does no name
// matching: the caller resolves what the model typed into gamedata's rows
// first.
//
// In full, it is the engineering planner's arithmetic, pure functions over
// plain values.
//
// # The roll rule and the plan
//
// The roll rule: a grade takes 5 − rank + grade rolls with an engineer
// (`RollsForGrade`), one roll's rise in progress (`RollStep`), and the rolls
// left from a progress within `ProgressTolerance` (`RollsLeft`).
//
// `Plan` and `Needs` take resolved entries (`Entry`, with the fitted module's
// engineering as `Fitted`), the player's `Standing` with each engineer by
// `gamedata.EngineerID`, and the holdings by symbol: where each entry starts,
// the engineer named or assumed (the highest-ranked unlocked one who offers
// the kind of module to the grade, the first by name) or the ones to unlock,
// the rolls and materials of each grade and of the effect, and for the plan
// each material's need, holding, shortfall and cap, the rolls, the Merc Coin,
// the recipes not agreed and the rows in doubt; the total is the full path,
// with a note when a grade takes `EarlyMoveRolls` or more. A plan holds at most
// `MaxPlanEntries`.
//
// The rank rises along the plan: the third roll of the grade equal to the rank
// (`RankRiseRolls`) raises the rank with that engineer by one, up to 5. The
// rolls with one engineer, named or assumed, count together over the entries,
// in the order given; a roll of a lower grade and an experimental effect count
// for nothing. It is the server's own rule, measured on real journals: no rank
// there took more such rolls, and some rose sooner. A count starts at the
// player's rank with no roll made at it, since the journals do not say how many
// were, and at rank 1 where there is no rank to start from: an engineer not
// unlocked, a rank not known, and an entry with no engineer to name, which is
// counted alone. After a rise in the middle of a grade the progress reached is
// kept, and each later roll adds the step of the new rank. Which engineer is
// assumed is decided once, by the ranks the player has now.
//
// An entry is an estimate (`EntryResult.Estimate`) when it has a grade to do
// and its count started from rank 1 for want of a rank, or one of its grades is
// above the rank the player has now, or would take another number of rolls if
// the rank stayed as it is or had already had two such rolls when the plan
// began. Every other count is exact. A plan is an estimate
// (`Result.Estimate`) when one of its entries is.
//
// A grade with rolls left that the rank counted so far does not reach is marked
// (`GradeStep.RankMustRiseFirst`), and the count goes on as if the rank had
// just risen to it. An entry with a marked grade says what to do first, by
// exactly one of two: `DoFirst`, the first later entry with the same engineer,
// on another module, that has no marked grade when done just before this one
// and leaves this one none; or, when there is no such entry, `ExtraRolls`, the
// rolls of each grade, on another module, that raise the rank and that no total
// and no material counts.
//
// `Needs` gives, from the same planning as `Plan`, the needs by symbol, whether
// the plan is an estimate and how many of its grades are marked
// (`Result.GradesMarked`); on an error it gives none of them. So a plan is
// counted once, and never in two ways.
//
// # The material trader
//
// The material trader's rates are rules, not a table: `TradeRate` gives the
// batch for paying with one material to get another, whole numbers in lowest
// terms (6 for 1 a grade up, 3 for 1 a grade down, 6 for 1 between groups of
// one category, multiplied together), and none across categories, for a
// material with no trader group, for a target whose grade is in doubt, or for
// a material itself; `Trade` works out, for one target, a count and the
// holdings, the options each paying with one source, never spending below what
// `Reserved` (a plan's `Needs`) keeps, the count cut to the room under the
// cap, ordered by whole count, cost, units paid and name, at most
// `MaxTradeOptions` with the number left out, or the reason there is none; the
// trader's group is `gamedata`'s.
//
// `TradeResult.RuledOutByPlan` is how many materials, of every one, are no
// option with what `Reserved` keeps of them and would be one, for at least one
// batch, if it kept nothing, with the same count and the same room under the
// cap: `options_ruled_out_by_plan` of `material_trade`. A material the plan
// only makes worse is an option and is not counted, and neither is one that
// could not pay without the plan. It is 0 when nothing is kept, and when the
// trade was not worked out, for a target that cannot be traded, whose grade is
// in doubt or that is at its cap.
//
// # Synthesis
//
// `Synthesis` sets the recipes of `gamedata`'s synthesis table it is given, in
// the order given, against the holdings by symbol, nil meaning not known and a
// count below 0 counting as 0: a recipe can be made as many times as its
// scarcest ingredient allows, the smallest of held divided by needed, rounded
// down, each recipe counted alone from everything held; an ingredient's
// missing count is what one making needs beyond what is held, never below 0; a
// recipe with no ingredient or a count below 1 is made 0 times; with the
// holdings not known no row has a held count, a missing count or times, and
// with only the recipes that can be made wanted none is kept; at most
// `MaxSynthesisRows`, 75, are returned with the number left out, and
// `MaxSynthesisKinds`, 10, is the most kinds one call may name.
//
// # Errors and imports
//
// Its errors are typed and carry data; `statetools` words them. Does no name
// matching. Imports `gamedata` alone; knows nothing of the journal, the
// `Tracker` or MCP.
package engineering
