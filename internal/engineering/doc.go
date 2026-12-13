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
// the rolls and materials of each grade and of the effect, a grade above the
// rank counted at its own rank, how many grades are so counted
// (`Result.GradesAboveRank`, which `Needs` also returns beside the needs, both
// from the one planning of the entries), and for the plan each material's
// need, holding, shortfall and cap, the rolls, the Merc Coin, the recipes not
// agreed and the rows in doubt; the total is the full path, with a note when a
// grade takes `EarlyMoveRolls` or more. A plan holds at most `MaxPlanEntries`.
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
