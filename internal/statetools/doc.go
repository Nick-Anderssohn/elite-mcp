// Package statetools is the edge between the player's state and the model: the
// tools that answer from the game's journal files on this PC.
//
// Each tool asks a Tracker one question, and turns the view or the error into
// what the model reads.
//
// In full, it is the player-state tools, the edge between `commander` and the
// model: `commander_status`, `ship_loadout`, `plotted_route`, `materials`,
// `ship_cargo`, `engineers`, `engineering_plan`, `material_trade`,
// `synthesis`, `missions`, `commander_ranks`, `unclaimed_vouchers`,
// `stored_ships`, `stored_modules`, `powerplay_status`,
// `current_system_politics`, `current_system_signals`,
// `fines_and_bounties`, `trade_log`, `current_market`, `exobiology_log`,
// `career_statistics` and `faction_reputation`. Each tool asks a `Tracker`
// interface (which `*commander.Tracker` satisfies) for a view and turns it
// into what the model reads.
//
// # The answer envelope and warnings
//
// Owns, in one place, the envelope every state answer carries (`as_of`,
// `age_seconds`, `game_state`, `login_in_progress`, `not_known`, `warnings`,
// `data_source`), the text about it that every state description ends with,
// which says that `as_of` is the time of the newest journal line the server
// has read, `age_seconds` how long ago that was, and that an `as_of` that has
// not moved between two calls means the game wrote nothing in between, and
// never calls either the time or the age of the answer, the words of each
// warning kind, among them `newerGameSentence`, the words of
// `commander.WarnGameNewerThanChecked`, which name
// `gamedata.CheckedGameVersion` from the constant, say that what the server
// knows of engineers, blueprints, modules and the game's rules may no longer
// match the game and that what the answer read from the journal is as the game
// wrote it, never say "out of date" and name no action, the kind being in no
// part's row, the one table from the kind of a warning that a part may be out
// of date to that part, by which the warning ends with the part's action word
// for word, the action `not_known` gives for it, one text for each journal
// folder problem, which names `--journal-dir` and never the path, and the text
// for a call out of time.
//
// # Shared wording and the ship's name
//
// Writes once the words about the legal state that `commander_status` and
// `ship_cargo` share, `legalStateSentences`, which name every word of
// `commander.AllLegalStateWords`, say that Frontier's journal manual lists the
// first seven and that `Allied` and `Thargoid` are in the community's
// documentation of the journal, explain none of them and say only what has
// been seen of `Allied` and `Hostile`; the two `legal_state` schema texts say
// whose list each part is too, and the warning for a word the list lacks says
// it is not on the server's list.
//
// `ship_cargo` shows each row's `powerplay_good` and the hold's
// `powerplay_total`, both `commander`'s, and its description holds
// `powerplayGoodsSentences` once, between the row limit and the legal state:
// the mark is that the goods' code is on EDDI's list of the commodities of the
// game's Powerplay category, which the server bundles, EDDI is a community
// tool, and its list says neither which Power a good belongs to nor what it is
// for and may hold goods the game no longer hands out; the server does not
// judge whether carrying such goods is a risk, and who controls the system is
// in `current_system_politics`. No text names a Power for a good, says what a
// good is for, or says that carrying it is or is not a risk; a test holds the
// sentences and the two schema texts word for word.
//
// Holds the one helper that decides what `commander_status`, `ship_loadout`,
// `engineering_plan` and `stored_ships` show of a ship's name and ident: a
// ship with no name has no name in the answer and nothing in `not_known`, and
// a name or ident that is empty or only spaces is never shown; the ident is
// the player's own or the one the game gave the ship; in the `ship` of the
// first three, for `engineering_plan` only with `ship_id`, a name or ident the
// journal has not given is listed in `not_known`, as not written yet for the
// ship flown, and, for a ship in storage, as given by no journal file the
// server read (`shipOutOf`), while a row of `stored_ships` lists nothing. Only fields of a tool's output type
// reach the model: no raw line, no account id, no folder path. Adds the call's
// read counts to its log line through `toolkit.Count`.
//
// Three answers show a ship by its type and id alone: `ship_cargo`, always;
// `material_trade`, when an entry of its plan names a `fitted_module`; and
// `engineering_plan` without `ship_id`, when an entry does. They say which ship
// the figures are of, from the snapshot the figures are of, and its id is the
// one `ship_loadout` and `engineering_plan` take in `ship_id`. The ship's name
// and ident are personal values, so none of the three gives one or lists one
// in `not_known`; `engineering_plan` gives them only with `ship_id`.
// `shortShipOf` works out a ship's type and id once, for these and for
// `shipOutOf`; `shortShipFlown` words the property, a ship not known being
// listed as `ship` in `ship_loadout`'s words, and one with no id shown by its
// type with `ship.id` listed. The texts of `engineering_plan`'s `ship`, which
// say what is given only with `ship_id`, are its own (`planShipOutput`), since
// those of `shipOutput` serve `commander_status` and `ship_loadout`, where they
// would not be true.
//
// Only fields of a tool's output type reach the model. No raw journal line, no
// account id and no folder path is ever part of an answer: the views hold none
// of the first two, and the path of a folder error goes to the log alone,
// through the error's cause.
//
// # Finding modules
//
// Holds the one helper that finds the fitted modules a typed word means: the
// slot of that name, else every module of the kind whose own name the word is
// (`gamedata.ModuleGroupNamed`), whatever its model, so that frame shift drive
// finds a plain drive and one with supercruise overcharge alike, else the
// modules of that name in the module table, so that a model's full name finds
// that model alone, else the modules of every kind the word names through
// `gamedata.FindModuleGroups`, by an abbreviation or by its words, so that a
// word several kinds share, such as limpet controller, finds the modules of
// all of them; the reading by a kind's own name, then by name and then by
// kind, `findModules`, is shared with `stored_modules`, and every paged tool
// pages through `pageOf`.
//
// The `page` text of each of the eight, `plotted_route`, `stored_ships`,
// `stored_modules`, `current_system_signals`, `trade_log`,
// `current_market`, `exobiology_log` and `faction_reputation`, ends with one
// sentence, that `limit` must stay the same from page to page because a page
// starts at `page` times `limit`; a struct tag cannot hold a constant, so a
// test holds the eight to
// the same words and
// every tool with both `limit` and `page` to the list. No text of
// `stored_modules`, `ship_loadout` or `fitted_module` gives a kind's own name
// as an example of one module's name. Where one kind is needed, `offers` of
// `engineers` and `module_kind` of an `engineering_plan` entry, `oneKind`
// reads the word the same way and refuses one that names several kinds,
// listing them.
//
// # What a filter leaves out because it is not known
//
// A filter can ask about a value the server does not know of an item, and the
// item is then left out though it may be what was asked for. An answer says so
// in one of two ways, by who can fill the gap. `not_known` is for what the game
// has still to write: `ship_loadout` names there each module its `engineering`
// filter could not judge, whose engineering the game's next loadout line gives,
// with what makes the game write it. A count is for what the server's tables do
// not hold, which nothing the player does will change: `left_out_not_known` of
// `stored_modules`, for a module whose code tells no class or no rating and one
// no table holds, and of `materials`, for a held material whose cap is not known
// because its grade is in doubt and one no table holds.
//
// The count is of the items that no filter given rules out on a value the server
// knows and that at least one filter given cannot judge: one with two values not
// known counts once, and one that a known value rules out is not counted. It is
// over every page and given only above 0, so a call without a filter gives none.
// Each filter judges an item once, as kept, ruled out or not to be told
// (`verdict`, in `filters.go`), and `sift` takes both the list and the count
// from that, so the two cannot disagree. In `materials` a material the player
// holds none of is at no cap, so `at_cap_only` rules it out whatever its cap,
// a grade in doubt is the table's grade to `grade`, and `names` only picks what
// is judged.
//
// # Typed names that are echoed
//
// `bodies` of `exobiology_log`, `sections` of `career_statistics` and
// `factions` of `faction_reputation` each take a list of names, of which the
// answer gives back those that were not found. `refuseNames`, in `names.go`,
// is the one check of such a list: it refuses, with a `toolkit.UserError` in
// each tool's own words, which hold nothing typed, a name that is empty or
// only spaces and one of more than `maxNameRunes`, 100, characters, counted in
// runes, before the tracker is asked. How many names a call may hold is
// `commander`'s, through the schema's `maxItems`.
//
// # Removed kinds and kinds of unknown engineering
//
// A kind of module the game has removed (`gamedata.RemovedIn`) is worded once,
// `removedKindSentence`: `engineers` leaves it out of what a named engineer
// works on, with no warning about its pair, and refuses it in `offers` with
// the removal and no closest names; a plan entry of one, named by
// `module_kind` or found by `fitted_module`, is refused by the resolver with a
// `*removedKindError`, before its blueprint is looked up, in
// `engineering_plan` and in `material_trade`'s plan; the descriptions of
// `engineers` and `engineering_plan` name the removed kinds from `gamedata`'s
// list. `ship_loadout`, `stored_modules` and `material_trade` without a plan
// show a module of a removed kind as the journal recorded it.
//
// A kind of module whose engineering no source read settles
// (`gamedata.EngineeringNotKnown`) is neither a removed kind nor an unknown
// one, and is worded once, in `unknown_engineering.go`:
// `unknownEngineeringSentence` says that the server's tables hold no engineer
// and no blueprint for it, which the game added in the update `gamedata`
// names, and that the server does not know whether it can be engineered;
// `engineers` refuses it in `offers` with that sentence and no closest names;
// a plan entry of one, named by `module_kind` or found by `fitted_module`, is
// refused by the resolver with an `*unknownEngineeringError`, before its
// blueprint is looked up, in `engineering_plan` and in `material_trade`'s
// plan, with the sentence and that the call is made again without the entry;
// and the descriptions of `engineers` and `engineering_plan` name the kinds
// from `gamedata`'s list in one sentence each,
// `kindsOfUnknownEngineeringSentence`. No text says that no engineer works on
// such a kind or that it cannot be engineered, and `ship_loadout`,
// `stored_modules` and `material_trade` without a plan show a module of one by
// its name, as any other.
//
// # Materials and engineers
//
// Writes once the words about a gain of materials the game does not log,
// `unloggedGainSentences`, which the descriptions of `materials`,
// `engineering_plan`, `material_trade` and `synthesis` share: the game writes
// no journal line for the materials of a Powerplay rank reward, so the counts
// leave them out until the next login's list, and a warning says so when the
// Powerplay rank changed since the list; no text says a reward was claimed or
// how much is missing. Writes once the sentence on how the materials are
// refreshed, `materialsRefreshedAtLogin`, the action of both parts that are
// the materials. `WarnRankRewardNotCounted` is `commander`'s, in the view's
// `Meta`, and ends with the materials' action.
//
// `materials` finds the materials a name means in the materials table before
// it asks, and adds the warnings of the rows it shows itself, through
// `commander.MaterialWarnings`. `engineers` joins the player's progress, by
// id, with the engineers table and the table of who works on what, finds a
// typed engineer and kind of module in those tables before it asks, keeps an
// engineer named, at a stage or working on a kind of module, and adds the
// warnings of what it shows itself, through `commander.EngineerWarnings`.
// `offers_read_as` is the English name of the one kind `offers` was read as,
// given whenever the call gives `offers`, also when no engineer is listed or the
// player's progress is not known: a word such as weapon can name a kind no
// engineer works on, and an empty list alone would not say so. A full
// row says in `how_to_raise_rank` what raises the player's rank: the table's
// text, for an engineer on foot, for whom the table has none, a sentence that it
// is not known, and nothing for an engineer the table does not hold.
// `raisesRankSentence`, in the description, and the schema text say that it is
// the community's reading; no text gives an amount.
//
// # Ship loadout
//
// `ship_loadout` names each blueprint by the journal's name and by the
// blueprints table's English name on that kind of module. It also shows,
// mapped from the `commander.Loadout` alone by the code that maps its other
// figures and modules (`loadoutOut`, `moduleOut`), the rebuy cost the game's
// last loadout line gave, `rebuy_cost_cr`, listed in `not_known` when the line
// gave none, with `rebuy_cost_note` exactly when it is 0, which passes the 0
// on as written; and each module's `ammo_in_clip` and `ammo_in_hopper` as that
// line gave them, with `ammunition_note` exactly when a row of the answer has
// one, which says they are not the counts now. For a module that entered its
// slot after the line, `modules[].ammo_in_clip` and `modules[].ammo_in_hopper`
// follow `modules[].priority` in `not_known`, in the words of `modules[].on`,
// but for a passenger cabin, for which it asks `commander.TakesNoAmmunition`.
// The warning that the figures are older than the modules and the schema text
// of `modules_changed_at` name the rebuy cost among those figures; the
// description of `ship_loadout` names neither the rebuy cost nor the
// ammunition.
//
// # The plotted route
//
// `plotted_route`, in `route.go`, asks `Route` and maps the route `commander`
// judged against the player's system. `player_system` names that system, on the
// route or not, whenever a route is plotted. When it is not known it is left out
// and listed in `not_known` under its own name, in the place's words
// (`playerSystemPart`), and `on_route` is left out too, since `false` would say
// that the route was plotted from elsewhere and nobody knows that; the stops are
// then the whole route, with no warning. With no route plotted, or a route not
// known, neither is given and `player_system` is not listed.
//
// # A ship named by its id
//
// `ship_loadout` and `engineering_plan` take `ship_id`, the id `stored_ships`
// gives in `id` and in `flying.id`, a whole number of 0 or more
// (`shipIDProp`), 0 being a ship's id: left out or null, each asks `Loadout`
// or `EngineeringInputs`, once, and answers as it would without the argument;
// given, it asks `LoadoutOfShip` or `EngineeringInputsOfShip`, and decides
// nothing of whose ship the id is. What the two share about a ship named by
// its id is in `anothership.go`: the two refusals, each a `toolkit.UserError`
// worded once for both tools (`refuseShip`), one for
// `commander.NotThePlayersShip`, which says that a ship that was sold is no
// longer the player's and to call `stored_ships` for the ids, and one for
// `commander.ShipCannotBeTold`, which names the look-back's days;
// `ship_in_storage`, present and true only for a ship in storage
// (`inStorage`); and the why of a ship's name or ident that no journal file
// read gives, for a ship in storage, in place of "The game has not written it
// yet.".
//
// `loadoutOutput` is the one mapping of a `LoadoutView`, whatever ship it is
// of: an answer of a ship in storage adds `ship_in_storage`, holds no draw,
// lists `power.draw_mw` in `not_known` with the words of
// `commander.NotTheShipFlown`, gives no row a `power_mw`, words a name or
// ident not given as above, and differs in nothing else. The description of
// `ship_loadout` says that it reports the stored ship of `ship_id` too, and
// that a stored ship gets no draw.
//
// # Engineering plans
//
// `engineering_plan` asks `EngineeringInputs`, or `EngineeringInputsOfShip`
// with `ship_id`, turns the entries the model typed into `engineering.Entry`
// values through the one resolver a later tool reuses (a fitted module through
// the same helper as `ship_loadout`, a kind of module, blueprint, effect and
// engineer through `gamedata`'s lookups), hands them to `engineering` with the
// standings and holdings copied out as plain values, and words the result,
// every error of the resolver and of `engineering`, and every row in doubt the
// plan used; it checks that a plan has an entry and that no label is over 40
// characters before it asks, and refuses an id before it resolves an entry.
//
// Its entries are resolved against the loadout of the view it asked for,
// whatever ship that is of. With `ship_id` it gives `ship` whole, mapped by the
// one helper for a ship's name and ident, `loadout_as_of` and
// `ship_in_storage`, and lists a loadout that is not known once, as `loadout`,
// whether or not an entry names a fitted module (`planShipOut`). Without it, it
// gives `ship` by type and id alone, and neither of the other two, when an entry
// names a `fitted_module` (`namesFittedModule`), also when the loadout is not
// known and there is no plan. A plan whose entries all name a kind of module
// uses no ship: without `ship_id` it gives none and lists none, and it is worked
// out whatever is known of the loadout. Its description names
// `ship_id` in one sentence alone, which says that the ship's name and ident
// then leave the PC with the answer. The texts of a plan's entry, which
// `engineering_plan` and `material_trade` share, the text of `fitted_module`
// and the errors of an entry, name the ship the plan is for, never the ship
// flown, and an error that sends the caller to `ship_loadout` says to call it
// with the plan's `ship_id` if it has one.
//
// The player's rank with an engineer rises along the plan, by `engineering`'s
// rule and count. `estimate`, of the plan and of each entry, is `engineering`'s
// `Estimate`: false says that a count is exact. `rankRiseSentences` states the
// rule in the description, and `rank_rise_note`, given exactly when the plan is
// an estimate, says it in full, calls it the server's own and says what can make
// the plan take fewer rolls; it goes on to say what to do first when a grade is
// marked `rank_must_rise_first`. An entry with a marked grade gives exactly one
// of `do_first`, the label of a later entry to do before it, and `extra_rolls`,
// the rolls to make on another module, which no total and no material counts; an
// entry with none marked gives neither. `engineer_rank` is left out when there is
// no rank to give. An entry's notes say when its count starts at rank 1 and why,
// told apart by whether the player's progress is known, whether an engineer is
// named and whether they are unlocked, and only when it has a grade to do. No
// text says that the rank rule is the game's.
//
// A plan's cost in Merc Coin is compared with nothing: the description and the
// schema text of `merc_coin_total` name `MercCoins_Current`, the game's figure
// that `career_statistics` gives, and say that Frontier does not document it.
//
// # Material trade
//
// `material_trade` finds the material in the materials table before it asks,
// asks `Materials`, or `EngineeringInputs` when a plan is passed, whose
// entries have `engineering_plan`'s one schema and resolver and whose
// `engineering.Needs` it hands to `engineering.Trade` as what to keep, and
// words the trade, with the warning of each row in doubt it shows. It takes no
// ship: a plan passed to it is for the ship the player flies, and its
// description and the text of `plan` say so and that it takes no `ship_id`.
// When the plan names a `fitted_module` the answer gives that ship by type and
// id, also when the loadout is not known and there is no trade.
// `options_ruled_out_by_plan` is `engineering`'s count of the materials that
// could pay but for what the plan keeps of them, given only above 0, so never
// without a plan or when the trade was not worked out; `no_trade_reason` says
// the same with it and without it.
// `kept_for_plan_note` is given exactly when a plan was passed, its needs were
// worked out and `engineering.Needs` calls them an estimate: it says that what is
// kept is one too, counted as `engineering_plan` counts the plan, that the plan
// can need less and, with a grade marked `rank_must_rise_first`, that it can need
// more.
//
// # Synthesis
//
// `synthesis`, in `synthesis.go`, lists the recipes of `gamedata`'s synthesis
// table, each with its kind and grade, EDEngineer's text for what it gives,
// absent where it gives none, its ingredients with the count needed and held
// and, where held is below needed, missing, and the times it can be made, set
// against the materials the player holds: it finds the kinds `kinds` names
// through `gamedata.FindSynthesisKinds`, each kind once and at most
// `engineering.MaxSynthesisKinds`, before it asks, asks `Materials` once,
// hands `engineering.Synthesis` the recipes and `holdingCounts`, or nil when
// the materials are not known, and maps its rows, `can_make_only` keeping
// those made once or more, so every figure is `engineering`'s; when the
// materials are not known the recipes have `needed` alone and `not_known`
// lists `holdings` in `engineering_plan`'s words. It reads nothing of the
// ship.
//
// Every answer carries `recipes_note`, `synthesisListNote`, that the recipes
// are EDEngineer's list of the date `gamedata` gives and that the server's
// list holding no recipe for something does not mean that the game has none,
// and an answer with a recipe's times carries `times_possible_note`,
// `synthesisTimesNote`, that each recipe is counted alone, so recipes that
// share a material cannot all be made that many times; the description says
// both in the same words, with the kinds of
// `gamedata.SynthesisKindsNotInTable`, and its counts of recipes and kinds are
// taken from the table. Its warnings are the view's own, then those of the
// distinct ingredients shown through `commander.MaterialWarnings`, then one
// for each recipe shown that the table holds in doubt, which names the kind
// and the grade, says that its `times_possible` may be wrong and repeats the
// reason; such a recipe is still counted.
//
// A name in `kinds` that names no kind is refused before the tracker is asked,
// with every such name as typed, each once, every kind's name, the note on the
// list and the kinds it lacks, that the server holds no recipe for what was
// named, which does not mean that it cannot be synthesised, and what to do. No
// text of the tool says that something cannot be synthesised, or that the game
// has no recipe for something because the server's list holds none.
//
// # Missions, ranks and vouchers
//
// `missions` asks `Missions` and maps each row as `commander` gives it, its
// status already judged by the `Tracker`'s clock, an expired mission among
// them, and words why a mission has no details: not in the journals, beyond
// the look-back, or, for one the game listed as failed, not looked for.
//
// `commander_ranks` asks `Ranks` and maps each ladder, with the names
// `commander` took from `gamedata`'s rank names table, and words a ladder a
// list left out; it also maps the reputation with the four superpowers, a row
// for each in `commander.AllSuperpowers`' order with the game's number and the
// word `commander` took from `gamedata.ReputationBand`, and words a superpower
// the list left out, and its description says the six words with their
// thresholds once, `reputationBandsSentence`, which a test holds to
// `gamedata`'s rule, and that the reputation with a minor faction is in
// `faction_reputation` and the pledge in `powerplay_status`.
// `unclaimed_vouchers` asks `Vouchers` and maps `commander`'s ledger, its
// estimates, sums, rows left out, where it counts from and why, and the
// redemptions that named no faction. The warnings of all three are
// `commander`'s, in the view's `Meta`.
//
// # Fines and bounties
//
// `fines_and_bounties`, in `finesandbounties.go`, asks `FinesAndBounties` and
// maps `commander`'s view: where it counts from and why; the rows of `fines`
// and of `bounties_on_player`, a name kept apart from the `bounties` of
// `unclaimed_vouchers`, each with its faction, system, estimate, crime lines,
// latest time and game version; the three sums, left out when `commander` says
// they are not given, `not_known` then listing `estimated_owed_cr` with the
// words of `sumsNotGivenWhy` and no action; the rows and records left out, the
// number and the sum of the rows left out of both kinds being `commander`'s;
// the `crime_records`, each with its line, time, system and game version and,
// as the line wrote them, the entry's type, name, fine, bounty, confirmed,
// confirmed fine and confirmed bounty, or a payment's faction and `all_fines`;
// and the three counts, each present only above zero and each with its
// warning, `commander`'s `WarnCrimeLinesNotRead`,
// `WarnPaymentsMatchingNothing` and `WarnDeathsNotFollowed`, worded in
// `warningWhy` and in no part's row, since nothing the player does in the game
// refreshes them. It takes no argument and does not page.
//
// Its description writes the look-back, `commander.MaxCrimeRows` and
// `commander.MaxCrimeRecords` from their constants, and four stretches of it,
// each one constant written once, state the game's rules or what the reading
// rests on: `crimeLinesSentences`, that the rules of the estimate are those of
// the builds before update 4.5.0.0, that a `Jurisdictions` list is the form
// the community's documentation of the journal gives for that update, as of a
// dated commit, not Frontier's, read with no real line of that form at hand,
// and that no source says what its figures mean, so no record is added up or
// clears a row; `unconfirmedBountySentence`, what Frontier's notes on update
// 4.5.0.0 say of an unconfirmed bounty; `deathNotFollowedSentence`, that a
// death is not followed, since who destroyed a ship, a key that can name a
// pilot, is never read; and `notorietySentence`, that notoriety belongs to a
// ship since that update and that no journal line of it the server knows gives
// it. No text of the tool names a search tool, says that a death clears
// anything, gives notoriety a figure, says what a record's figures add up to
// or that a record is paid or still standing, or calls a jurisdiction hostile.
//
// # Powerplay status
//
// `powerplay_status` asks `Pledge` and maps the pledge in four cases, pledged,
// left, no line and not known: a figure of a pledge that no line gave is
// listed in `not_known` with what makes the game write it, and so is
// `next_rank_merits` at rank 0 and above the highest rank the rule holds, each
// worded from `commander`'s `NextRankGap` and never judged from the rank here;
// a player of whom no line says anything of a pledge is not pledged, and the
// answer says from when the journals were read and why.
//
// Its description names the six lines that say anything of a pledge,
// `powerplayLinesListed`, says that the server holds a pledge until a line
// says the player left, and writes the two rules of `gamedata` it rests on
// once each: `powerplayRankRuleSentence`, the merits of each rank, built from
// `gamedata.PowerplayRankMerits` itself, the community's rule, Frontier having
// published none; and `powerplayCycleSentence`, the cycle turning over on
// Thursdays at 07:00 UTC by `gamedata.PowerplayCycleStart`, and the merits of
// a cycle an estimate that leaves out merits the game gives with no merits
// line; a test holds the cycle sentence to the rule.
//
// # Politics of the current system
//
// `current_system_politics` asks `Politics` and maps the politics of the last
// place line, and tells three cases apart for the Powerplay part, the factions
// and the conflicts, as `shipOutput` does for a ship's name: given, in the
// answer; absent from the game's line, left out or empty with nothing in
// `not_known`; and not known or unreadable, left out or empty and listed in
// `not_known`, an unreadable part with why. `powerplay.pledged_power` follows
// the same rule, and `controlled_by_pledged_power` and `pledged_power_present`
// are given only when the player is pledged to a known Power. Every word is
// the game's own, passed on unchanged, and every number the one the game
// wrote; a faction's `reputation` has no word.
//
// A conflict side's `stake`, like `value_text` of `ship_loadout`, shows the
// display text the game wrote beside the value first, through `displayOr`, and
// the plain value when there is none. Its description says once what community
// tools take the control figures to mean, said as their reading,
// `politicsProgressSentences`, and that Frontier documents none of them. It
// says that the system's economy is not shown and that
// `current_system_signals` lists the signals of the system.
//
// # Signals of the current system
//
// `current_system_signals` asks `Signals` and maps `commander`'s rows in its
// order: each by the game's type word and name, a carrier's row and a row of a
// type `commander.AllSignalTypes` lacks with no name, as `commander` gives
// them; its count; the times of its first and newest line; and of an
// unidentified signal source its kind, threat level, expiry, `expired` as
// `commander` judged it at the view's clock, and what spawned it.
//
// `types` keeps the rows of the words it names, the words of its schema being
// `commander.AllSignalTypes`, so a row of a type the list lacks is kept by no
// filter; the rows are paged through `pageOf`, by
// `commander.DefaultSignalRows` and `MaxSignalRows`; and it adds the warning
// of the rows it shows through `commander.SignalWarnings`, worded as
// `WarnSignalTypeNotListed`, the number of such rows, with no word of the
// journal and no action. When the signals are not known, `system` and
// `signals` are listed in `not_known` and `signals` is empty; an empty
// `signals` with nothing in `not_known` is a list the game has written nothing
// into since `listed_since`.
//
// Its description says that the list is what the game wrote, not what is there
// now; when the game writes signals, `signalsWrittenSentence`, which the
// schema text of `signals_as_of` says shorter; that an empty list does not
// mean the system has none; that `count` is the largest number listed at one
// time, not a sum; that a carrier's name is another player's and is not read;
// that an expired signal source stays in the list, marked; that the Powers of
// a Power conflict zone are not in a signal's line; and the bound
// `commander.MaxSignalsHeld`, read from the constant.
//
// # The trade log
//
// `trade_log`, in `tradelog.go`, asks `Trades` and maps what
// `commander.SummariseTrades` gives of the trades the filters keep: the
// trades, newest first, a page at a time through `pageOf`, by
// `commander.DefaultTradeRows` and `MaxTradeRows`; `totals`, of every trade
// kept, on every page; `commodity_totals`, at most
// `commander.MaxTradeCommodities`, and `latest_smuggling_prices`, at most
// `commander.MaxSmugglingPrices`, each with the count of what it leaves out,
// given only above zero; and where the trades count from and why, in the
// words of `fines_and_bounties`. A trade's `profit_cr` and `not_bought` are
// `commander`'s `MarketTrade.Profit` and `NotBought`, and every sum is
// `commander`'s: the tool adds, subtracts and multiplies nothing. A station,
// its government, a system and its security are shown as `commander` copied
// them when the trade's line was applied, each left out when not known, and
// no market id reaches the answer or the log. Its `Meta` carries no warning of
// its own.
//
// `since` is a time in RFC 3339 or a date read as its start in UTC, and any
// other text is refused with a `toolkit.UserError` before the tracker is
// asked, in words that name no journal value; `commodity` is passed to
// `commander.TradeFilter`, which matches it, once trimmed; and the words of
// `only` are `commander.AllTradeMarks`. When the trades are not known,
// `trades` is listed in `not_known` with what makes the game write it, the
// three lists are empty and nothing else of the tool's own is given; an empty
// `trades` with nothing in `not_known` is a log the filters keep nothing of.
//
// Its description says whose figures they are and the profit rule, at the
// game's own average price paid and never the revenue less the cost; and
// three stretches of it, each one constant written once, state a rule:
// `notBoughtSentence`, that a sale whose average price paid is 0 or less is of
// goods the player did not buy, counted apart and never as profit;
// `tradeMarksSentences`, that the game writes the three marks of a sale only
// when they are true, by Frontier's journal manual, and that by Frontier's
// notes on update 4.5.0.0 criminal factions take stolen goods on their open
// market, as a journal of that update showed; and `governmentWordsSentence`,
// that the station's government and the system's security are the game's
// own words, two of which update 4.5.0.0 renamed. It writes the look-back and
// the bounds from their constants, says that a smuggling price is what the
// player was paid, not what a market pays now, and says nothing of what any
// other source holds of black market prices; a test holds each statement and
// the three constants word for word.
//
// # The current market
//
// `current_market`, in `currentmarket.go`, asks `Market` and maps
// `commander`'s market, the last commodity market the player opened, read
// from the game's `Market.json`: the station as `commander` names it, its type
// and system as the file writes them, `market_as_of`, the file's own time,
// and `player_at_this_station`, `commander`'s judgement by market id; the
// rows, the commodities `commander` judged traded, in the file's order, a
// page at a time through `pageOf`, by `commander.DefaultMarketRows` and
// `MaxMarketRows`; `total`, the number of those rows; and `not_traded`,
// `commander`'s count of the others, given whenever the market is known, 0
// included. A row shows the display name, or the code when the game wrote
// none, and the category's display text, or its code, through `displayOr`;
// each of its seven figures and four flags is given exactly when the file
// gave it, a 0 and a `false` among them, and a key the file does not give is
// left out with nothing in `not_known`. Which commodities are traded, their
// order and every figure and count are `commander`'s: the tool pages and maps
// and decides nothing of them. No market id reaches the answer or the log.
//
// When the market is not known, `market` is listed in `not_known`, with what
// makes the game write `Market.json`, `commodities` is empty and nothing else
// of the market is given. When it is known and `player_at_this_station` is
// not, that part is listed: for the place's reasons in the shared words, and
// for `commander.MarketIDNotGiven` in the words `part.missing` gives it, that
// the file's market id or that of the station the player is at was given by
// no line, so the server cannot tell whether they are one station. The
// warnings are the view's own, among them those of a market file that
// `sideFileNames` names `Market.json`; the tool adds none.
//
// Its description says what the tool reports and reads; that the game writes
// the file each time the player opens a commodity market, so the figures are
// as of `market_as_of`; that the market is the last one opened, whatever
// station it is of, and the figures can be from an earlier visit even at that
// station; that whether opening a black market writes the file is not known;
// what the two prices are, a price being shown even where the station has no
// stock or no demand; that the levels and three of the flags are the game's
// own, which no documentation explains; that the commodities the station does
// not trade are left out and counted, a price alone not meaning a station
// trades a commodity; and the bound `commander.MaxMarketRows`, read from the
// constant. Two stretches of it, each one constant written once, say what is
// and is not known of a key no source explains: `meanPriceSentence`, that
// neither Frontier's journal manual nor any other documentation explains
// `MeanPrice`, that in one check in the game, on 2026-12-13, at one market,
// it matched the galactic average the market screen shows on each of the six
// rows compared (`docs/research/trade-and-smuggling.md`, section 3.6), that
// the average is a figure Frontier sets and has changed, and that no source
// ties a black market's price to it; and
// `illegalElsewhereSentence`, that `IllegalElsewhere` is named neither by
// Frontier's journal manual nor by the community's journal schemas, was first
// seen in the files of update 4.5.0.0, means what is not known, does not say
// whether a commodity is legal at the station, and that no file of the game
// says what a station prohibits. The schema texts of `mean_price_cr` and
// `illegal_elsewhere` say the same, shorter. No text of the tool says that
// `MeanPrice` is the galactic average as a fact, or that Frontier documents
// it, or what `IllegalElsewhere` means as a fact, or that a commodity is
// legal, illegal or prohibited at the station; a test holds each statement,
// the two constants word for word, and a list of words no text may hold.
//
// # The exobiology log
//
// `exobiology_log`, in `exobiologylog.go`, asks `Exobiology` once with the
// query its arguments give, `system`, `bodies` and `unsold_only` passed as
// typed, and maps `commander`'s exobiology ledger: the bodies the query keeps,
// in the view's order, newest first, a page at a time through `pageOf`, by
// `commander.DefaultExobiologyRows` and `MaxExobiologyRows`; for each body its
// system and its name, or its `body_id` when no line named it, whether it was
// mapped, the names the view gives its genera and the genera no analysed
// species of it has, the latter only for a body mapped, and its species, each
// with its genus, species and variant as the view names them, its progress in
// the five words of `commander.AllExobiologyProgress`, its base value and why
// it is in doubt, and, of an analysed species, whether it was sold, with the
// sale's time, value and bonus; the view's bounds, `MaxExobiologyGenera` on
// each of a body's two genus lists and `MaxExobiologySpecies` on its species,
// with the view's count of what each leaves out, given only above zero;
// `unsold`, the view's totals of the analysed species not sold on the bodies
// kept, on every page, zeros included; `unmatched_sales`, the view's sale
// items matched to no analysis, given only when there is one;
// `removed_by_deaths`, the view's figures of the analysed species not sold that
// deaths took out, on the bodies `system` and `bodies` keep, the same on every
// page and whatever `unsold_only`, with the time of the last such death, given
// only when there is one, its two counts of values not known and in doubt only
// above zero; `no_record`,
// the names of `bodies` the view matched to no body, given, possibly empty,
// exactly when the view answers a query by `bodies`; and where the log counts
// from and why, in the words of `fines_and_bounties`. Every figure, sum,
// count, bound, match, order and judgement is `commander`'s, the name fold
// among them: the tool pages and maps, and trims, adds, compares and matches
// nothing. Its `Meta` carries no warning of its own, and the tool adds none.
//
// Refused with a `toolkit.UserError` before the tracker is asked, in words
// that hold no name typed and no journal value: a name of `bodies` that
// `refuseNames` refuses; and `bodies` given with a
// `system` that is not empty or only spaces, or with `unsold_only`, since
// `bodies` gives every species of each body named, sold or not, whatever its
// system. More names than `commander.MaxNamedBodies` are refused by the
// schema's `maxItems`. When the log is not known, `body_records` is listed in
// `not_known` with what makes the game write it, `body_records` is empty and
// nothing else of the tool's own is given; an empty `body_records` with
// nothing in `not_known` is a log the query keeps nothing of.
//
// Its description writes the look-back and every bound from their constants,
// and five stretches of it, each one constant written once, state a rule of
// the game or the server's own, each held to section 6 of
// `docs/research/exobiology.md`: `samplingSentences`, the three samples, the
// journal's lines for them, the progress words, and that logging another
// species drops the unfinished one, with the drop by a `Log` on another body
// said to be the server's own; `mappingSentence`, that mapping with the
// Detailed Surface Scanner gives a body's genera and the full spectrum scan
// only a count; `saleSentences`, that organic data is sold at Vista Genomics,
// that a sale line names no body and need not cover all unsold data, and
// that the server's matching of an item to the oldest unsold analysis of its
// species is its own guess; `deathSentence`, that a death losing all unsold
// data is the server's assumption, from Frontier's guide on a lost ship and
// players' reports, that such species leave the log and `removed_by_deaths`
// counts the analysed ones, and that unsold data survives logging out, boarding
// and changing ships; and `bonusSentence`,
// that a base value has no bonus and comes from a table bundled with the
// server, copied from EDDI, that `value_unsure` says why the sources dispute
// one, and that a bonus, when not zero, has been 4 times the value, what earns
// it not being settled, so `unsold` counts base values only. No text of the
// tool says that the game removed data, or that the player lost it as a fact:
// `removed_by_deaths` says that the server took it out, by its own assumption. No
// text says anything of `find_bodies` or of Spansh, nor what section 6 says a
// text must not state; a test holds each statement, the five constants word
// for word, and a list of words no text may hold: `waslogged`, `was_logged`,
// `footfall`, `first to`, `first-time`, `first time`, `first discover`,
// `75%`, `spansh`, `find_bodies`, `within seconds`, `$codex_ent_`, `no life`
// and `fresh mapping`.
//
// # Career statistics
//
// `career_statistics`, in `careerstatistics.go`, asks `Statistics` and maps
// what `commander.ChooseStatistics` gives of the game's last statistics line
// for the names of `sections`, passed on as typed: a row for each section
// kept, with its name, its `figures`, an object of the game's own names with
// the numbers the game wrote, `{}` and never null for a section with none, and
// `not_shown`; `sections_left_out`; and, when a name was typed,
// `sections_not_found`, with `section_names` when it is not empty. Beside them
// it gives `statistics_as_of`, the time of the line, and
// `values_outside_sections`. The three counts are given only above zero. Which
// sections are kept, how names are compared, the order, the bounds,
// `MaxStatisticsSections` and `MaxStatisticsFigures`, and every count are
// `commander`'s. No figure is rounded, added up, given a unit or explained,
// and no list of sections or figures is kept here. An empty list of `sections`
// is none. When the statistics are not known, `statistics` is empty and listed
// in `not_known`, and nothing else of the tool's own is given. The tool adds
// no warning.
//
// Its description says that the figures are those of the last login and what
// writes them again; that those of crime are not what the player owes now, nor
// those of the bank what they hold now, and which tools give those; and that
// the server keeps no list of the names. `mercCoinFigureSentence`, one
// constant written once, is the only text of the tool that names a figure,
// `MercCoins_Current`: it says that its meaning is by its name alone and that
// Frontier does not document it. A test holds the sentence word for word, and
// that no other text names a figure.
//
// # Reputation with minor factions
//
// `faction_reputation`, in `factionreputation.go`, asks `FactionReputation`
// once with the names of `factions` as typed, and maps `commander`'s record: a
// page of the factions the query keeps, in the view's order, through `pageOf`,
// by `commander.DefaultFactionReputationRows` and `MaxFactionReputationRows`,
// each with the number the game wrote, not rounded, and the system and time of
// its line; `total`; where the record counts from and why, in the words of
// `fines_and_bounties`; `not_seen`, given, possibly empty, exactly when the
// view answers a query with names; and `at_zero`, given, 0 included, exactly
// when it answers one with none. Every figure, count, match and order is
// `commander`'s. When the record is not known, `faction_records` is empty and
// listed in `not_known`, and nothing else of the tool's own is given; an empty
// `faction_records` with nothing in `not_known` is a page with no faction. The
// tool adds no warning.
//
// Its rows are `faction_records`, not `factions`, the argument's name and
// `current_system_politics`' list. Its texts say that a faction of `not_seen`
// is one whose reputation is not known, which is not a reputation of 0; that a
// figure is as old as `seen_at`; and that community tools read the number on a
// scale from -100 to 100. No property and no text gives a word for a figure,
// since no source gives a faction's thresholds; a test holds each statement,
// and that none of the words of `commander_ranks`' standings is in a text.
//
// # The broker's share
//
// Writes once what `unclaimed_vouchers` says of a broker's share,
// `brokersShareSentence`: where a redemption line gives one, the estimate
// takes off the amount before the share; the game's update 4.5.0.0 removed
// Interstellar Factors, which was such a broker; and the server does not know
// whether a redemption of a later build gives a share.
//
// # Stored ships and modules
//
// `stored_ships` and `stored_modules` each ask their question and map
// `commander`'s list as it orders it, page it, say where every transfer cost
// and time is quoted to, say in one shared sentence that the server reads
// every journal file inside its look-back for the answer, show a station only
// by the name a journal line gave its market and never a market id, and add
// the warnings of the rows they show through `commander.StoredShipWarnings`
// and `commander.StoredModuleWarnings`; `stored_modules` filters by a module's
// name or kind, read as `ship_loadout` reads a word, and by class and rating,
// whose bounds and letters come from `gamedata`, and counts in
// `left_out_not_known` the modules those filters could not judge.
//
// `stored_ships` gives each row the rebuy cost `commander` holds for it,
// `rebuy_cost_cr`, with `rebuy_as_of`, when the game wrote that loadout; when
// a row of the page shown has none, `not_known` holds one entry for the page,
// `ships[].rebuy_cost_cr`, whatever the number of such rows; `rebuy_cost_note`
// is given exactly when a row shown has a rebuy cost of 0, its second sentence
// `rebuyZeroSeen`, which `ship_loadout`'s `rebuy_cost_note` shares; `flying`
// gives no rebuy cost; and the description and the text of a row's `id` say
// that `ship_loadout` and `engineering_plan` take the id in `ship_id`. Neither
// `stored_modules` nor `stored_ships` shows a `hot`, which `commander` does
// not hold: the game's update 4.5.0.0 did away with hot modules, and its
// journal writes the key nowhere; no text of either speaks of a module or a
// ship being hot or wanted.
//
// `ship_loadout` says that a `modules` filter leaves none of the ship's
// figures out, `stored_ships` that `flying` gives no value and that the rebuy
// cost of the ship the player flies is in `ship_loadout`, and
// `commander_status` that a bounty or a fine on the player is not shown there
// and that `fines_and_bounties` reports what the journal recorded of them; a
// test holds each answer to its sentence.
//
// # Sums and imports
//
// Sums nothing: every figure is `commander`'s or `engineering`'s. Imports
// `commander`, `engineering`, `gamedata` and `toolkit`; never `journal` or
// `searchtools`.
//
// It imports no adapter: it reaches the journal files only through the
// Tracker.
package statetools
