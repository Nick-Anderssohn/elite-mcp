# Proposal: refuse a name the list lacks, and show the valid names

**Read this as a record.** It was written before the plan, and parts of it were overtaken: the names tool was dropped, the commodity list is held back, and both points it lists as waiting are decided. What was decided is in `docs/decisions.md`, "A name a list lacks is refused, with the names to choose from".

**Status:** written by Claude on 2026-12-07, after the owner questioned the final `s` rule of cycle 24. Amended on 2026-12-08, when the owner asked whether the names tool is needed: Claude now leaves it out. **On 2026-12-08 the owner approved the direction** ("Yes, draft it"): the decision is in `docs/decisions.md`, "A name a list lacks is refused, with the names to choose from", and the plan is drafted as `plans/25-refused-names.md`. The owner approved the plan the same day, with `FSD` refused in the searches and the state tools' final `s` left as it is. This document changes no code; cycle 25 does.

**What the plan changed in this proposal, after measuring and on the owner's word.** A list of at most 200 names is given whole in a refusal, after the closest names; nine of the ten lists are so. The commodity list, 411 names and 8,170 characters, is larger than a normal answer, so it is held back when between 1 and 25 names share a word with the typed name or fit by a final `s`, and given whole otherwise. A refusal also offers the names that share a word, after the names close by letters, for which `internal/match` gains one function. The rest of this document is as it was written before the plan.

## In short

- Cycle 24 made every search read a typed name again with a final `s` dropped from each word. One cycle later that rule quietly searched for the wrong kind of star.
- The owner asked whether the approach itself is wrong: a person at a search box sees the valid names through autocomplete, and the server could give an agent something like it, such as a tool that lists the valid terms.
- Claude's view: the owner is right. The rule saved one call and cost a quiet wrong search, and it cannot be measured safe.
- The proposal has two parts: the searches read a name as typed and refuse anything else; the refusal lists the valid names. A tool that lists the names of a list on request was a third part. It is left out, unless a blind test after the cycle shows a gap.
- It would replace the third decision of 2026-12-07 ("Every Spansh list") and take one cycle. The standing PR #33 to `main` would wait for it.

## What led here

Cycle 24 merged into `feat/searches` as `f03bab6`. Its own review found that the final `s` rule also covers the kinds of body of `find_bodies`, whose list holds star kinds:

| Typed | Now searched | Why |
|---|---|---|
| `M-type Star` | "MS-type Star" | Spansh spells the red dwarf "M (Red dwarf) Star", so the typed name fits only once the `S` of `MS` is dropped |
| `CS Star` | "C Star" | Spansh lists no "CS Star" |

Both were refused with suggestions before the cycle. The cycle kept the rule as decided and pinned it in `TestANameWithAFinalS/star_class_letter` (`internal/search/looser_names_test.go`).

Claude first offered three ways to patch the rule: drop an `s` only from a word of three or more letters, leave the kinds of body out, or keep it. The owner then said, in short, that dropping or adding an `s` is "kind of sneaky", that a person knows whether a term is plural because autocomplete shows the valid options, and asked whether something akin to that can be done at the MCP level.

## Why the rule was a poor trade

- **What it bought: one call.** The blind test's finding 3 (`docs/blind-test.md`) was that `Void Opals` was refused with the closest name, "Void Opal", "so it costs one more call".
- **What it cost: a quiet wrong search.** A refused name costs one more call. A wrong search gives an answer the user may never question.
- **It cannot be measured safe.** Before the launch Claude measured that no two listed names collide once an `s` is dropped. The star class case came from a real name the list lacks, and there is no end to those. The patch of three letters or more would be a second rule on top of a guess.

For an agent, the refused call is the dropdown: a person sees the valid names before they submit, an agent sees them after a refusal. The project has treated a refusal as a failure to avoid.

## What was checked on 2026-12-07

**How a name is resolved today.** `resolveName` in `internal/search/service.go` takes three steps and stops at the first that finds a name: as typed (`match.Match`); with a final `s` dropped (`match.MatchDroppingS`); and, for a module, with its abbreviations written out. It serves ten lists: commodity, ship, module, material, ring hotspot mineral, body subtype, Power, faction state, kind of volcanism and kind of atmosphere. A station's and a system's name take no such step.

**What a refusal gives today.** At most five names (`match.MaxSuggestions`). `closest` in `internal/match/match.go` ranks a name that holds the typed key, or is held by it, first, then by edit distance, and offers only a name of which at least half survives the edits. Two weak cases:

- `FSD` was offered "Guardian FSD Booster" and "Rocket Propelled FSD Disruptor" before cycle 24 (blind test, finding 2).
- `M-type Star` would not be offered "M (Red dwarf) Star" at all: the two keys are too far apart for `closest`. This is Claude's reading of the code, worked by hand, not a run.

**How long the lists are.** Counted in the recorded lists under `internal/spansh/testdata/replay/responses/`, which the replay manifest may have edited, so a plan would count them live:

| List | Names |
|---|---|
| commodity | 411 |
| module | 153 |
| kind of atmosphere | 78 |
| body subtype | 61 |
| ship | 49 |
| ring hotspot mineral | 30 |
| material | 25 |
| kind of volcanism | 22 |
| Power | 12 |
| faction state | not counted |

**What an answer says of the name it searched.** `find_commodity_markets` has a field for it, `commodity`. The answers of `find_bodies`, `find_ships_and_modules`, `find_stations` and `find_systems` have none: only their rows hold names.

**What MCP offers.** MCP has a completion request, but it refers to a prompt or a resource template only. In the SDK the project builds on (`github.com/modelcontextprotocol/go-sdk` v1.9.0, `mcp/protocol.go`, `CompleteReference`) the two types are `ref/prompt` and `ref/resource`; there is none for a tool's argument. A person's client calls it while they type, and the model does not see it. So a model can see valid names in two ways: a tool that lists them, or the refusal of a call.

## The proposal

1. **One rule for Spansh's names.** A name is read as typed, ignoring case, spaces and punctuation, as before cycle 24. Anything else is refused. The server never searches for a name the caller did not give.
2. **A refusal that works as a dropdown.**
   - For a short list, the refusal gives the whole list. Every list counted but commodities and modules holds 78 names or fewer.
   - For commodities and modules, it gives the closest names, ranked so that a guess in a player's own words finds the name. Closeness of letters alone does not do that; how to rank is for the plan.
   - What the project knows about plurals and about `FSD` ranks those names first. It no longer chooses for the caller: `Void Opals` is offered "Void Opal" first, and `FSD` the three models of frame shift drive.
   - It names every name of the call that the list lacks. Today `resolveNames` stops at the first, so a call with three slips would take three refusals.
   - The descriptions say that a name the list lacks is refused with the valid names, so a caller who is unsure of a name types its best guess. Without that sentence a caller does not know the dropdown is there. One blind-test reader said it could not search for the overcharge drive, not knowing its name, and made no guess.

**No names tool, unless a test shows the need.** The first version of this proposal had a third part: one tool that takes a list and an optional word and returns the valid names. The owner asked on 2026-12-08 whether the refusal makes it unnecessary, and Claude agrees that it does:

- A refused guess costs the one call a look-up would cost, and a right guess costs none. A look-up first costs a call every time.
- Agents guess a name before they look one up. A tool few calls reach is text in every session and one more description to keep right.
- What the tool alone would give is a look through a long list without a guess. Claude judges that rare.

A blind test after the cycle measures whether a gap is left. A reader who cannot reach a name through a refusal is the finding that would bring the tool back.

## Considered and not recommended

- **Keep the forgiving read and say what was read.** The wrong search has already run, and the model has to notice.
- **Drop an `s` only from a word of three or more letters.** It fixes the two star cases and leaves the rule a guess.
- **Leave the kinds of body out of the rule.** The same guess stays in nine lists.
- **Put the lists in the schemas as enums.** The ten lists are fetched from Spansh while the program runs and change with the game, which is why they are not enums today.

## What else it touches, each a decision for the owner

- **`FSD`.** Cycle 24 reads `FSD` as the plain Frame Shift Drive. Under the proposed rule it would be refused, with the three drives offered first. Claude leans that way: the blind test noted that a player who asks for "a 5A FSD" today may well want the overcharge drive.
- **The state tools' final `s`, from cycle 23.** Claude would leave it. Those tables are the project's own and are checked against outside sources and the journals, so a real name matches as typed and the step fires only on a slip; and the answer names every row it shows. Leaving it brings back the difference the blind test's finding 3 named, state names forgiven and Spansh's not, so the descriptions would have to say it.
- **The whole kind** (the first decision of 2026-12-07) is not touched: a kind's own name finds every module of the kind, and the answer shows what it found.

## What a plan would have to settle

- How large a refusal may be, and whether it stays inside the result budget with a whole list in it.
- How the closest names of the two long lists are ranked, and how a refusal words several unknown names of one call.
- The texts: one constant in `searchtools`, `namesMatchedIgnoring`, gives four descriptions their words on matching, so the rule changes in one place; the golden schemas change with it.
- What becomes of `TestLiveLooserNames`, `TestANameWithAFinalS` and the scenarios cycle 24 added.
- `match.MatchDroppingS` stays: the state tools use it, and the refusal would use it to rank.
- The nit of PR #32: a `searchtools` test (`bodies_test.go`) uses "Water Geyser" as its unknown volcanism, a name that resolves under cycle 24's rule. Taking the rule out makes it unknown again.

## What is not known

- **Whether a refusal alone gets a reader to a name it does not know**, in the two long lists above all. The blind-test harness (`plans/blind-test/`) can measure it after the cycle.
- The suggestions for `M-type Star` were worked by hand, as said above.
- The size of the faction state list.

## Waiting for the owner

One at a time, in this order:

1. The direction: searches refuse a name the list lacks, and the refusal lists the valid names; no names tool. Yes or no.
2. If yes: what `FSD` does.
3. If yes: whether the state tools keep their final `s`.

Until then PR #33 is best left unmerged, so that `main` never has the final `s` rule in the searches. On a yes, the decision is recorded in `docs/decisions.md`, a plan for cycle 25 is drafted and reviewed, and it comes back for approval before any launch.
