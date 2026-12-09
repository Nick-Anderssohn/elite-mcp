# Cycle 23: Tuning from live use, part two: materials the game does not log, what `as_of` is, a name that differs by an `s`, and a word for several kinds of module

**Promote:** yes — four fixes to tools that are already built, and one rule of a live check. No tool is added or removed.

## Goal

The owner's chat session reported four things on 2026-12-06, the first evening the built server was used at length (`docs/feature-requests.md`, "Third round"). This cycle fixes them, and gives the materials replay the rule it needs since the first of them.

1. **Materials the game does not log.** The game writes no journal line for the materials of a Powerplay rank reward. The server's counts are then below the game's until the next login. Nothing can be applied, so the three tools that show the counts say it: always in their descriptions, and in a warning when the player's Powerplay rank changed since the game last listed the materials. The materials replay stops failing on such a gain for a pledged commander, and counts it.
2. **What `as_of` is.** Three calls two minutes apart had the same `as_of`, and the chat session read that as a cached answer. The one sentence every state description ends with says what `as_of` is.
3. **A name that differs by an `s`.** A material typed as the game's own message spells it was not found, because the table's name has one `s` fewer. The table names each material as the game displays it, a live check holds it to that, and a typed name of a material, a module or a kind of module may differ from the table's by a final `s`.
4. **A word for several kinds of module.** `limpet controller` found nothing with a collector limpet controller fitted, because each limpet controller is a kind of its own. A word that several kinds share finds the modules of all of them.

The decisions are in `docs/decisions.md`, "The materials replay and a gain the game does not log" (owner, 2026-12-06).

## Read first

- `CLAUDE.md`.
- `docs/decisions.md`: "The materials replay and a gain the game does not log", "Tuning from live use", "The tuning cycle", and "Milestone 2: the plan's decisions" for the privacy rules.
- `docs/feature-requests.md`: "Third round: a bug report from live use".
- `docs/plan-milestone-2.md`: section 5.4, the rows on materials; section 10 (privacy); section 11 (the test strategy, and its table of what each replay compares).
- The code this cycle changes or builds on:
  - `internal/journal`: `decode.go` (the decoder table), `events.go` (`timeOnly`), `decode_test.go` (`TestEveryBuilderWritesALineItsDecoderReads`, `FuzzDecodeLine`).
  - `internal/journal/journaltest`: `events.go` (`Died`, the pattern for a line read by its time alone; `Every`).
  - `internal/commander`: `materials.go` (`heldMaterials`, `Materials`, `MaterialCounts`), `events.go` (`Died`), `views.go` (the warning kinds, `MaterialsView`, `EngineeringInputsView`), `tracker.go` (`Materials`, `EngineeringInputs`), `state.go`.
  - `internal/statetools`: `envelope.go` (`envelopeSentences`, the schema texts of `as_of` and `age_seconds`, `warningParts`, `warningText`), `materials.go` (`materialsDescription`, `materialsPart`), `engineeringplan.go` (`holdingsPart`, the description), `materialtrade.go`, `fitted.go` (`findModules`, `findFitted`), `loadout.go`, `storedmodules.go`, `engineers.go` (`engineersQueryOf`), `planentries.go` (`resolvePlanEntry`), `status.go` (`legalStateSentences`, the pattern for words several descriptions share), `envelope_test.go` (`envelopeText`, `warningKinds`, `TestWarningWording`, `TestEveryStateDescriptionSharesTheEnvelopeSentence`), `envelope_internal_test.go` (`TestWarningsEndWithTheirPartsAction`), `tools_shared_test.go` (`largestWarnings`, `sideFileKinds`), `status_test.go` (`TestDescriptionRules`, `TestLargestAnswerFitsBudget`).
  - `internal/match`: `match.go`, `match_test.go` (`FuzzMatch`).
  - `internal/gamedata`: `table.go` (`findLoose`, `findInGroup`, `fitsWords`, `wordsOf`), `groups.go`, `materials.go` (`FindMaterial`), `modules.go` (`FindModule`), `data/materials.tsv`, `data/manifest.json`.
  - `internal/livecheck`: `replay_materials_test.go` and `replay_materials_logic_test.go`; `symbols_test.go` (`checkSymbols`, `starClassesOf`, the pattern for reading a key from the raw lines) and `symbols_logic_test.go`; `crosscheck_test.go` (`coriolisMaterialNames`); `doc.go`.
  - `internal/app`: the golden schemas; `state_e2e_test.go`.

## Builds on

Everything merged through cycle 22 (`e57a12c`, in `main` as `31ba1a1`). Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

It uses these things earlier cycles made:

- the one sentence about the envelope that all thirteen state descriptions share (`envelopeSentences`), its second copy in the tests (`envelopeText`), and `TestEveryStateDescriptionSharesTheEnvelopeSentence`;
- the rule that a warning naming something the player can do ends with its part's action, the table that maps those warning kinds to their parts (`warningParts`, five kinds today), and `TestWarningsEndWithTheirPartsAction`, which requires the table to hold exactly the kinds it names;
- `largestWarnings`, by which every largest answer holds every warning kind, and `largestPlanWarnings`, which leaves out the kinds of `sideFileKinds`;
- the words about the legal state, one value that two descriptions share (`legalStateSentences`): the pattern for item 1's words;
- `fitsWords`, by which a typed blueprint name fits a name by some of its words, kept in their order;
- the materials replay, and section 11 of `docs/plan-milestone-2.md`, which fixes what it compares.

The server offers twenty tools and `docs/acceptance-questions.md` holds fifty questions. This cycle changes neither count.

## What was measured

Read-only probes of the real journal folder of the build PC on 2026-12-06, 30 journal files, and the merged code. Counts, key names, event names and game words only. The last of the 36 logins came after the owner had pledged to a Power and claimed two rank rewards; the 35 before it came before the pledge.

**Materials and Powerplay**

- The game writes the full list of materials at a login and at no other time: 36 lists, 36 logins, each list within 5 seconds of its login. A login's lines start `Commander`, `Materials`, `LoadGame`. The folder beside the journals has no file for ship materials.
- The replay sets the first list aside and judges 35. The first 34 agreed, material for material, with the counts the server held just before each. So until the pledge every gain and every spend had a line.
- The owner claimed two Powerplay rank rewards. From the line that changed the Powerplay rank to the calls of `materials` minutes later, no line of any kind names a material. The game wrote two `ShipLocker` lines with no content while docked; the folder holds hundreds of such lines, so they mark nothing.
- **The 36th list, the first after the two rewards, differs from the counts held in ten materials, each by exactly 5 above the count held.** No count of the list is below the count held, and the list names every material held. Five of the ten were held at zero. On the merged code the replay prints `replay materials: cases=35 matched=34 set_aside=1 counts_compared=1009` and fails with `wrong_count=5 held_and_not_listed=0 listed_and_not_held=5`. Under contract 1 that list is one list with ten unlogged gains, and it matches.
- The Powerplay lines in the folder: `PowerplayJoin` 1, `PowerplayRank` 2, `PowerplayMerits` 30, `Powerplay` 2, `PowerplayCollect` 1, `PowerplayDeliver` 1. All but one `Powerplay` line stand between the 35th list and the 36th. The first `PowerplayRank` line stands just before `PowerplayJoin`. One `Powerplay` line came after a jump.
- **A login of a pledged commander writes a `Powerplay` line.** Seen at the one login since the pledge: it stands after `Location` and before `ShipLocker` and `Missions`, so among the login's lines and after the login's list of materials. A pledged commander therefore has a Powerplay line after every list, and the replay judges every later list of theirs by the second column of contract 1's table. That is the rule the owner chose. The login's `Powerplay` line is not a rank line, so it sets no warning.
- None of the Powerplay lines is decoded today.

**`as_of`**

- `as_of` is the time of the newest journal line read, and its schema text says so. `age_seconds` is how long ago that was. The game wrote nothing between the three calls.
- The sentence every state description ends with begins "Every answer says how old it is, in as_of and age_seconds".

**Names**

- The materials table names `compactemissionsdata` "Abnormal Compact Emission Data", which is EDDI's name. **The game writes "Abnormal Compact Emissions Data":** the 36th list gives that as the material's display name. FDevIDs' `material.csv` and coriolis-data spell it with the `s` too, and `coriolisMaterialNames` in `livecheck` treats coriolis-data's spelling as that source's own. So the table is the one that is wrong.
- The journals give a display name (`Name_Localised`) for 54 of the table's 147 materials, one name each. 53 equal the table's name exactly, character for character, and this one does not.
- The old name stands in four files and no other: `data/materials.tsv`, `livecheck`'s `crosscheck_test.go` and `crosscheck_engineering_logic_test.go`, and `docs/feature-requests.md`. No golden schema and no scenario output holds it. The cross-check of the materials table compares the grade, the category and the trader group, and no name; the cross-check of the blueprints reads coriolis-data's recipes by material name, through `coriolisMaterialNames`.
- `match.Match` finds a name by equality once case, spaces and punctuation are set aside. `gamedata.findLoose` uses it for materials, module names, kinds of module and engineers. The searches use `Match` and `AllMatches` for the names of stations.

**Kinds of module**

- Each limpet controller is a module group of its own: eight groups, and a ninth for the multi limpet controllers. No group is named "limpet controller". "Pulse Laser" is one group.
- `gamedata.FindModuleGroup` has three callers: `findModules` (the modules of `ship_loadout` and `stored_modules`, and the fitted module of an `engineering_plan` entry), `offers` of `engineers`, and `module_kind` of an `engineering_plan` entry.

**Sizes, after cycle 22** (`e57a12c`)

- Largest answers, of 45,000 characters allowed: `commander_status` 4,592; `ship_cargo` 24,356; `stored_ships` 36,516; `stored_modules` 40,514; `engineering_plan` 43,842.
- Descriptions, of under 4,000 allowed: `materials` 1,611; `material_trade` 1,828; `engineering_plan` 2,514; `stored_modules` 2,658; `ship_loadout` 3,329. The envelope sentence is in each.
- No stored scenario output holds the sentence "The game writes the full list of materials at each login."

## What changes

| Path | What it is |
|---|---|
| `internal/journal` | Four rows of the decoder table, each read by its time alone: `Powerplay`, `PowerplayJoin`, `PowerplayMerits` and `PowerplayRank`. Tests. |
| `internal/journal/journaltest` | One builder for each of the four lines, with made-up values, each in `Every`. One field of `Material` for its display name. No default changes. |
| `internal/commander` | Two events. For each commander, since the last full list of materials: whether a Powerplay line was applied, and whether a Powerplay rank line was. One new warning kind, in the views that show the materials. What the materials replay reads also says the first of the two. Tests. |
| `internal/statetools` | The envelope sentence and the schema texts of `as_of` and `age_seconds`. The words about a gain the game does not log, written once and used by `materials`, `engineering_plan` and `material_trade`. The words of the new warning; its row in `warningParts`. The sentence on how the materials are refreshed, written once. A word that several kinds share, in `findModules` and in the errors of the two callers that need one kind. The texts of `ship_loadout`, `stored_modules`, `engineers` and `engineering_plan` on how a word is read. Tests. |
| `internal/match` | One new function: a name that equals exactly one candidate once a final `s` is dropped from each word of both. `Match` and `AllMatches` do not change. Tests and a fuzz test. |
| `internal/gamedata` | The plural step in the lookups of materials, module names and kinds of module. A lookup of every kind a word names. One row of `data/materials.tsv`, and the note of its `name` column in the manifest. Tests. |
| `internal/livecheck` | The materials replay's rule for a pledged commander, and its count line. `TestLiveSymbols` also checks the display names of materials. `coriolisMaterialNames` loses one entry, and the logic test that used it takes the other. The package doc. |
| `internal/app` | The thirteen golden schemas of the state tools. Two end-to-end tests. No scenario output changes. |
| `docs/features.md` | The materials: what the game does not log, and the warning. What `as_of` is. That a typed name may differ by a final `s`, and that a word can name several kinds of module. |
| `docs/plan-milestone-2.md` | Section 11: the row of the materials replay, with the owner's decision. Section 5.4: a row on the gain the game does not log. Section 5.4, "Stored ships and stored modules": the first row says that the two lists are read with every journal file inside the look-back, as cycle 22 built it (a nit of that cycle's review). |
| `CLAUDE.md` | The lines for `journal`, `journaltest`, `commander`, `statetools`, `match`, `gamedata` and `livecheck`. The sentence on what a journal check may print: also the symbol of a material whose display name differs from the table's. In the line for `commander`, a stored list is read with every journal file inside the look-back (the same nit). |

No new package and no new import, so the `archtest` table does not change. No scenario is added. The server instructions do not change (contract 2 says why).

## Contracts

The rules marked `PROTECTED` are decisions. No change in this or a later cycle may weaken them.

### 1. Materials the game does not log

**The decisions (owner, 2026-12-06):** the materials replay allows a gain the game did not log, for a pledged commander; and an answer warns only when the Powerplay rank changed since the list. <!-- PROTECTED -->

#### The lines (`internal/journal`)

- The decoder table gains four rows: `Powerplay`, `PowerplayJoin`, `PowerplayMerits` and `PowerplayRank`. Each is read by its time alone, as `Died` is, and requires only the time.
- **No key of these lines is read:** not `Power`, `Rank`, `Merits`, `MeritsGained`, `TotalMerits` or `TimePledged`. The Power a player is pledged to is a personal value, and no event of this cycle can hold it. <!-- PROTECTED -->
- `Powerplay`, `PowerplayJoin` and `PowerplayMerits` each give one event, `PowerplaySeen`: a line the game writes only for a commander pledged to a Power. `PowerplayRank` gives `PowerplayRankChanged`. Both hold the time and nothing else.
- The other Powerplay lines the documentation lists stay undecoded. They are for the cycle that builds a Powerplay tool.

#### The rule (`internal/commander`)

- For each commander, the state keeps two facts about the time since the game's last full list of materials:
  - **a Powerplay line was applied:** a `PowerplaySeen` or a `PowerplayRankChanged`;
  - **the Powerplay rank changed:** a `PowerplayRankChanged`.
- A full list clears both. A line that comes while no list is held changes nothing. A line belongs to the commander who is current when it is applied, as every line does.
- **The two lines change no count,** and are not counted in `ChangesSinceList`.
- `Materials` says whether the rank changed since the list. What the materials replay reads (`MaterialCounts` today) also says whether a Powerplay line was applied since the list. The form is the implementer's choice.
- **One new warning kind, `WarnRankRewardNotCounted`,** is in the `Meta` of `MaterialsView` and of `EngineeringInputsView` when the materials are known and the rank changed since the list. It holds no count and no value. It is made in `commander`, so `materials`, `engineering_plan` and `material_trade` all carry it and none of them decides it.
- **For the list an answer shows, the two facts do not depend on what was asked before.** Every line after that list is in a file the walk has read once it holds the list. Which list is held is decided as today, and this cycle does not change it. <!-- PROTECTED -->
- Nothing else about the materials changes: the list, the changes, the clamp and the caps.

#### The words (`internal/statetools`)

- **The words about a gain the game does not log are written once,** as one value that the descriptions of `materials`, `engineering_plan` and `material_trade` all use. It says:
  - that the game has been seen to write no journal line for the materials of a Powerplay rank reward, which the game calls a care package;
  - that the counts therefore leave such materials out until the game writes its next full list, at the next login;
  - that a warning says so when the player's Powerplay rank changed since the list, because a reward may then have been claimed, and that a reward claimed in a later session gets no warning.
- **No text says that a reward was claimed, and none gives a count of what is missing.** The server cannot know either. <!-- PROTECTED -->
- The words of `WarnRankRewardNotCounted`: the player's Powerplay rank changed after the game last listed the materials; the game writes no journal line for the materials of a rank reward; so one claimed since then is not in these counts. It is in `warningParts`, mapped to the part of the materials, so it ends with that part's action, word for word, as the five kinds there do.
- **The sentence on how the materials are refreshed is written once.** Today `materialsPart` and `holdingsPart` each hold it. It says that the game writes the full list of materials at each login, and that going to the main menu and back into the game is a login.
- No property is added to or removed from any answer.

#### The replay (`internal/livecheck`)

- The materials replay compares every full list the game wrote with the counts the server held just before it, as today. One thing changes:

  | A material of a list the replay judges | No Powerplay line of the commander since the list before | A Powerplay line of the commander since the list before |
  |---|---|---|
  | The list's count equals the count held | agrees | agrees |
  | The list's count is above the count held | disagrees, as today | **an unlogged gain: counted, and the list still matches** |
  | The list's count is below the count held, or the list does not name a material held above zero | disagrees, as today | disagrees, as today |

- The replay reads the fact from the state, just before it applies the list. It never works it out from the lines by itself.
- Its count line gains two numbers at its end: `unlogged_gain_lists=`, the lists with at least one unlogged gain, and `unlogged_gains=`, the materials counted so, over every list. `cases`, `matched`, `set_aside` and `counts_compared` keep their meaning, and the test still passes only when every case matches and there is at least one.
- **This is the owner's change to section 11 of `docs/plan-milestone-2.md`,** which says that what a replay compares may never change to get a pass. The row of that section's table says, under "Not compared, and why": for a commander with a Powerplay line since the list before, a count the list holds above the count held, because the game writes no line for the materials of a Powerplay rank reward; it is counted and reported. No other replay changes, and no agent may widen this rule. <!-- PROTECTED -->

### 2. What `as_of` is

- **The sentence every state description ends with says what `as_of` is.** `envelopeSentences` says:
  - that `as_of` is the time of the newest journal line the server has read, and `age_seconds` how long ago that was;
  - that every call reads what the game has written since the call before, so an `as_of` that has not moved between two calls means the game has written nothing in between;
  - and, as now, that `not_known` lists each part the server could not find, with why, instead of guessing, and that a warning that a part may be out of date says what the player can do in the game to refresh it.
- **It does not say "how old it is" of an answer.** No text of a state tool calls `as_of` the time or the age of the answer. <!-- PROTECTED -->
- **The server instructions keep their clause,** "every answer says how old it is and what it could not find" (`internal/app/app.go`). It is a summary that names no field, and `as_of` is defined where it is named, in the descriptions. The instructions have 2,997 of the 3,000 characters `TestInstructionsRules` allows, so a clearer clause would mean rewording other parts of them, which this cycle does not do. That test keeps requiring the clause.
- The schema text of `as_of` also says that it stays the same from call to call while the game writes nothing. The schema text of `age_seconds` says it is the age of that line, not of the answer.
- The sentence is still written once and still ends every state description before its example.
- No value of any answer changes.

### 3. A name that differs by an `s`

#### The table (`internal/gamedata`)

- **The materials table names each material as the game displays it.** The row of `compactemissionsdata` is named "Abnormal Compact Emissions Data", the game's display name. No other row changes, and no other column of that row.
- The manifest says where that one name came from: the game's own display name, seen in the journal, where EDDI's has one `s` fewer. It says so in the note of the `name` column, as the note of the `grade` column does for the one grade settled by hand.
- `coriolisMaterialNames` loses its second entry, since coriolis-data's spelling is now the table's, and the comment above it is corrected.

#### The matcher (`internal/match`, `internal/gamedata`)

- `match` gains one function. It finds, among candidates, the one name that equals the typed name once case, spaces and punctuation are set aside **and a final `s` is dropped from each word of both.** A word is a run of letters and digits. When no candidate fits, or more than one does, it finds none.
- `gamedata` uses it in three lookups, as a second step when the first finds nothing: a material's name (`FindMaterial`), a module's name (`FindModule`) and a kind of module (`FindModuleGroup`, and the new lookup of contract 4). When two names fit, the lookup finds nothing and suggests both.
- **`match.Match` and `match.AllMatches` do not change, and no other lookup drops an `s`:** not an engineer's name, a blueprint's or an effect's, and never the name of a station or a system. A typed "Smith Port" must not find "Smiths Port". <!-- PROTECTED -->
- No two names of one of the three tables are equal once the step is applied. A test holds that, so the step can never pick between two real names.
- A typed name that is empty once the `s` is dropped, such as `s` alone, finds nothing.
- A name typed with its words run together is one word, so only its last `s` is dropped. That limit is accepted.
- **The helpers other lookups share keep their behaviour.** `findLoose` also finds engineers, and `fitsWords`, through `findInGroup`, also finds blueprints and effects by their words. The `s` is dropped in the three lookups, or in a function of their own, never inside those helpers.

#### The live check (`internal/livecheck`)

- `TestLiveSymbols` gains one more list, `material_names`: every material a full list of the journals names with a display name (`Name_Localised`), read from the raw lines as the star classes are. A material is known when the table's name equals a display name the game wrote for its symbol exactly, character for character. Nothing is matched loosely and no `s` is dropped, so the check needs no matcher and `livecheck` gains no import. One whose name differs fails the subtest, and its symbol is printed, one on a line, as a code a table lacks is. The display name is not printed.
- A symbol the table does not hold is the `materials` list's to report, not this one's.
- With no display name seen, the subtest fails, as `materials` does when no material is seen: the build PC has them.
- `TestLiveSymbolsLogic` gains a folder whose list gives a material another display name than the table's, and one whose names agree.
- **A test must be able to write a display name.** Today `journaltest.Material` writes the same made-up display name for every material. It gains one field for the display name; left empty, it writes today's made-up text, so no default changes. Every case of `TestLiveSymbolsLogic` whose list names a material the table holds gives it the table's name through that field, `all_known` among them; a case about a material the table lacks needs none, because a symbol the table does not hold is not this list's to judge.

### 4. A word for several kinds of module

#### The lookup (`internal/gamedata`)

- `gamedata` gains one lookup that returns every kind of module a typed word names, in the groups' fixed order:

  | The word | The kinds |
  |---|---|
  | Is one kind's name, by today's rule or with a final `s` dropped | that kind alone |
  | Is no kind's name, and fits the names of one or more kinds by their words | every such kind |
  | Fits none | none, with the closest names, as today |

- A word fits a name by its words as a typed blueprint name does (`fitsWords`): it is some of the name's words, kept in their order. A final `s` is dropped from each word of both, as in contract 3. So "limpet controller" and "limpet controllers" name the nine kinds whose names hold both words, "laser" names four, and "cannon" names the kind Cannon alone, because it is that kind's own name.
- **A kind's own name always wins.** A word that is one kind's name never names another kind. <!-- PROTECTED -->
- `FindModuleGroup`, which returns one kind, finds the kind when the word names exactly one. When it names several it finds none, and its suggestions are the kinds the word names, every one, in the groups' order, in place of the closest names.
- **As built (added after the cycle, 2026-12-06; not part of what the owner approved).** The cycle's review found that the second row of the table reads "FSD" as Guardian FSD Booster, the one kind whose name holds the word. The fix put one step between the first row and the second: a kind's common abbreviation names that kind (`groupAbbreviations` in `internal/gamedata/groups.go`). It has one row, "fsd" for Frame Shift Drive, and takes a row only when the word-fit step would otherwise read the abbreviation as another kind. "fsd booster" still names the booster.

#### The tools (`internal/statetools`)

- `findModules` reads a word as today, and takes the kinds from the new lookup: the modules of that name; else the modules of every kind the word names. So `ship_loadout` and `stored_modules` show the modules of all the kinds. It is still the one reading of a word as a module.
- A word that names kinds of which none is fitted, or none is stored, is answered as a kind that is not fitted or not stored is today.
- `ship_loadout` still lists at most `MaxDetailedModules` modules in full. A word that finds more is refused as today, with the slots.
- The fitted module of an `engineering_plan` entry is still one module. A word that finds several is refused as today, with their slots.
- `offers` of `engineers` and `module_kind` of an `engineering_plan` entry still need one kind. A word that names several is refused, and the error lists the kinds it names.
- **The texts.** The descriptions and schema texts of `modules` in `ship_loadout` and of `module` in `stored_modules` say that a word several kinds share, such as limpet controller, finds the modules of all of them. The schema texts of `offers` and `module_kind` say that the word must name one kind.

## Rules and traps

- **No personal data enters the repository.** No commander name, account id, ship name, ship ident, visited system, station, power, faction or real journal line, in code, fixtures, docs, commit messages or pull request text. The Power the owner is pledged to, and their Powerplay rank and merits, are not recorded anywhere, and must not be. A fixture names a Power that does not exist in the game. <!-- PROTECTED -->
- **A guard hit stops the cycle for the owner.** No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **A live test prints counts, ids, durations and the names of checks and fields, and nothing else of the real journals,** but for the exceptions the owner approved: a symbol check may print a game code its table lacks, and a legal state word its list lacks. This plan adds one exception, which the owner approves with it: the new `material_names` list prints the symbol of a material the table holds whose display name differs from the table's. A symbol is a game code. It never prints a display name. `docs/decisions.md` records the approval; the sentence of `CLAUDE.md` on what a journal check may print gains it in this cycle. <!-- PROTECTED -->
- **No test, rule or Validation step is weakened to get a pass.** The replay's new rule is the one in contract 1 and no wider. If the replay or the new subtest of `TestLiveSymbols` fails on the real folder, report its count line and what it printed. <!-- PROTECTED -->
- **On the base branch the materials replay fails on the build PC,** with `cases=35 matched=34` and `wrong_count=5 held_and_not_listed=0 listed_and_not_held=5`. That failure is why this cycle exists. It is not a fault of the folder, and nothing is done to the folder.
- **The answer budget.** One warning kind is added, and it is not a side-file kind: `EngineeringInputs` can carry it, so the largest `engineering_plan` answer holds it, as every largest answer does. That answer is 43,842 of 45,000 characters today. Keep the whole text of the new warning, its part's action included, under 400 characters, and measure before and after with `go test ./internal/statetools -run '^TestLargestAnswerFitsBudget$' -v`. The budget does not change, and no largest answer stops holding a kind it held.
- **The description budget.** A state description stays under 4,000 characters. `ship_loadout` is 3,329 today and gains words under contracts 2 and 4.
- **The warning is made in `commander`, not in `statetools`.** Several `statetools` tests build a view by hand; they get no extra warning, because a view built by hand carries only the warnings it was given.
- **A login's lines start `Commander`, `Materials`, `LoadGame`.** The list comes before every other line of its login, so a `Powerplay` line of the same login falls after the list, into the time the next list is judged by. A test folder is built in that order.
- **Tests from earlier cycles assert what this cycle changes on purpose:**
  - `statetools`' `TestEveryStateDescriptionSharesTheEnvelopeSentence` holds the old sentence in `envelopeText`, and counts the words "Every answer says how old it is".
  - These tests also require the words "says how old it is" of a description: `TestDescriptionRules` (eight of its cases, in `status_test.go`), `TestMissionsDescriptionSaysWhatItsStatusesMean`, `TestCommanderRanksBuildsOutput`, `TestStoredModulesUnknownName`, `TestFleetDescriptionsSayWhereATransferIsQuotedTo` and `TestUnclaimedVouchersDescriptionSaysItIsAnEstimate`. Each requires words of the new sentence in their place.
  - `livecheck`'s `TestLiveSymbolsLogic/all_known`, and every other case of that test whose list names a material the table holds: `journaltest` gives each the same made-up display name today, which the new list would report.
  - `TestWarningsEndWithTheirPartsAction` requires `warningParts` to hold exactly five kinds. It holds six.
  - `warningKinds`, the list every warning test walks, gains the new kind, and so does `largestWarningsOfEveryKind`.
  - `livecheck`'s `TestReplayMaterialsLogic/line` holds the old count line. Its other subtests keep their counts: the two new numbers are zero in them.
  - `livecheck`'s `TestLiveSymbolsLogic/every_table_is_checked` compares the lists the check walks with a list of nine, which gains the material names.
  - `gamedata`'s `TestFindModuleGroup` may hold a word that now names one kind by its words.
  - The descriptions and schema texts of the thirteen golden schemas of the state tools.
  - `livecheck`'s `crosscheck_engineering_logic_test.go` holds the material's old name. The subtest `their_names` of the blueprint cross-check's logic test shows coriolis-data's own spelling of a material with it. With the table's name changed it would still pass and show nothing. It takes the entry `coriolisMaterialNames` keeps, on a grade of a blueprint that needs that material.
  Look for others before the first full test run.
- **Tests that must still pass unchanged:** every case `match`'s `TestMatch` has today, to which one is added, and `TestAllMatches`; `commander`'s tests of the materials rules, in everything they assert (a call may change its form, if what the replay reads changes its form); every subtest of `TestReplayMaterialsLogic` but `line`; `gamedata`'s `TestFindLoose`, `TestTableIntegrity` and the tests of `FindBlueprint`, `FindEffect` and `FindEngineer`; `statetools`' `TestShipLoadoutTooManyModulesFound`; `app`'s `TestInstructionsRules`, which requires "every answer says how old it is" of the server instructions, and they keep it.
- **The searches do not change.** `search` reads names through `Match` and `AllMatches`, which keep their rule. No recorded answer and no golden request body changes.
- **No scenario output changes.** No stored journal folder holds a Powerplay line, so no scenario answer gains the warning, and no stored output holds the sentence on how the materials are refreshed.
- **On the build PC the newest list may be followed by a rank line.** The live state scenarios of `materials`, `engineering_plan` and `material_trade` may then carry the new warning. No live check forbids a warning, and none may be changed to.
- **The schemas change in thirteen files and no other:** the thirteen state tools, for the envelope sentence; among them `materials`, `engineering_plan`, `material_trade`, `ship_loadout`, `stored_modules` and `engineers` for more. No search tool's schema changes. Regenerate with `-update` and read the difference.
- **A journal file's name holds local time; its header and every line hold UTC.**
- **No test waits real time** beyond the pauses the live suite already has, no goroutine is started, and nothing is kept under a `testdata/fuzz` folder.

## Out of scope

- Applying a rank reward to the counts, a count of what is missing, and a table of what a reward holds.
- A warning on every answer while the commander is pledged, and a warning for a reward claimed in a later session than the rank changed in. The owner chose the warning after a rank line alone.
- Reading any key of a Powerplay line, the other Powerplay lines, and every request of `docs/feature-requests.md`, "The Powerplay requests", and request 7 of the second round.
- Any other gain the game might not log. None is known.
- A change to any other replay or live comparison.
- Dropping an `s` in the name of an engineer, a blueprint, an effect, a station or a system; any other loosening of the matcher, such as a missing word in a material's name.
- A word that names several kinds in `offers` of `engineers` or in `module_kind`: both keep one kind.
- A module's name read by its words. Only a kind is.
- The four code nits of cycle 22's review (`docs/status.md`): the timestamps `TestLiveStations` compares, the blank-name rule applied twice, the blank check beside its helper, and the legal state's words written out by hand.
- A new property in any answer, a change to the server instructions, and a change to a default of `journaltest` or to a stored journal folder.

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | Each of the four lines is decoded by its time alone into its event, and a line without a time is dropped. The events hold nothing but the time. Every builder writes a line its decoder reads | `journal`: `TestDecodePowerplayLines` with subtests `powerplay`, `powerplay_join`, `powerplay_merits`, `powerplay_rank`, `no_time`; `TestEveryBuilderWritesALineItsDecoderReads`; `FuzzDecodeLine` |
| 2 | A rank line after the list sets both facts and the warning; a `PowerplaySeen` alone sets the first fact and no warning; a line before the list, a line with no list held, and a line of another commander set nothing for this one; a new list clears both; no count and no `ChangesSinceList` changes; `EngineeringInputs` carries the warning as `Materials` does; the materials not known carry none | `commander`: `TestRankRewardRule` with subtests `rank_line_after_the_list`, `powerplay_line_alone`, `line_before_the_list`, `no_list_held`, `another_commanders_line`, `a_new_list_clears_both`, `counts_do_not_change`, `engineering_inputs_carries_it`, `materials_not_known` |
| 3 | The two facts are the same whatever was asked before: asked first, after `Status`, after `Vouchers` and twice, over a folder whose list and rank line are in an older file than the newest | `commander`: `TestRankRewardRule` with the subtest `same_whatever_was_asked_before` |
| 4 | The warning has its words, ends with the action of the materials' part, and holds no value; `warningParts` holds exactly six kinds | `statetools`: `TestWarningWording` with a case `rank_reward_not_counted`; `TestWarningsEndWithTheirPartsAction` |
| 5 | The descriptions of `materials`, `engineering_plan` and `material_trade` hold the one value about a gain the game does not log; it names the Powerplay rank reward, says no journal line is written, that the next login's list has the materials, and when a warning says so; no text says a reward was claimed or how much is missing. The sentence on how the materials are refreshed is one value, used by both parts, and names the main menu | `statetools`: `TestMaterialTextsSayWhatTheGameDoesNotLog` with subtests `materials`, `engineering_plan`, `material_trade`, `refreshed_at_a_login` |
| 6 | Through the tools: with the rank changed since the list, each of the three answers carries the warning once; without it, none does | `statetools`: `TestRankRewardWarningReachesTheAnswer` with subtests `materials`, `engineering_plan`, `material_trade`, each with cases `rank_changed`, `not_changed` |
| 7 | End to end through the real reader: a folder with a login, its list and a later `PowerplayRank` line gives the warning in all three tools; a second login with its list after that line gives none; a `PowerplayMerits` line alone gives none | `app`: `TestRankRewardThroughTheReader` with subtests `rank_line_after_the_list`, `a_later_list`, `merits_alone`, each for the three tools, each (both) |
| 8 | The replay counts a gain after a Powerplay line and still matches; a count held above the list's still fails after one; a gain with no Powerplay line fails; a Powerplay line before the earlier list, and one of another commander, allow nothing; the count line holds the two new numbers | `livecheck`: `TestReplayMaterialsLogic` with subtests `unlogged_gain_after_a_powerplay_line`, `held_above_the_list_after_a_powerplay_line`, `gain_with_no_powerplay_line`, `powerplay_line_before_the_earlier_list`, `another_commanders_powerplay_line`, `line`, and its seven subtests of today |
| 9 | The envelope sentence says what `as_of` and `age_seconds` are, that every call reads what the game has written since, and what an `as_of` that has not moved means; it keeps its words on `not_known` and on warnings; every state description ends with it, once; no state tool's text holds "how old it is"; the server instructions are unchanged; the two schema texts say what contract 2 says | `statetools`: `TestEnvelopeSentenceSaysWhatAsOfIs`; `TestEveryStateDescriptionSharesTheEnvelopeSentence` with its thirteen subtests; `TestDescriptionRules`; `app`: `TestInstructionsRules`; step 11 |
| 10 | The new function finds a name that differs by a final `s` on one word, on several, and on either side; finds none when two candidates fit, when a letter other than a final `s` differs, for a name with no letters or digits, and for a name that is empty once the `s` is dropped; `Match` and `AllMatches` do not drop an `s` | `match`: `TestMatchDroppingS` with subtests `an_s_too_many`, `an_s_too_few`, `on_several_words`, `two_candidates_fit`, `another_letter_differs`, `no_letters`, `only_an_s`; `TestMatch` with a case `a_final_s_is_not_dropped`; `TestAllMatches`; a fuzz test of the new function, `FuzzMatchDroppingS` |
| 11 | A material, a module and a kind of module are each found by a name with an `s` too many or too few; both spellings of the reported material find its row; an engineer, a blueprint, a blueprint typed by some of its words, and an effect are not found so; no two names of one of the three tables are equal once the step is applied | `gamedata`: `TestFindMaterial`, `TestFindModule` and `TestFindModuleGroup`, each with a subtest `a_final_s`; `TestOnlyThreeLookupsDropAnS` with subtests `engineer`, `blueprint`, `blueprint_by_its_words`, `effect`; `TestDroppingAnSKeepsNamesApart` with subtests `materials`, `modules`, `module_groups` |
| 12 | The table names the reported material as the game displays it, and no other row or column changed; the manifest says where that name came from; the table's integrity holds; `coriolisMaterialNames` holds one entry, and the blueprint cross-check still reads coriolis-data's own spelling of a material as the table's | `gamedata`: `TestTableIntegrity`, and `TestFindMaterial` with a subtest `the_games_name`; `livecheck`: `TestCrossCheckLogic/blueprints/their_names` and `TestCrossCheckLogic/experimental_effects/their_names`; the one changed row, the old name gone and the manifest's note, by step 10; live, `TestCrossCheck` with its eight subtests (step 17) |
| 13 | The live symbol check judges the display names of materials: a name that differs fails and names the symbol, names that agree pass, and nothing but a symbol is printed | `livecheck`: `TestLiveSymbolsLogic` with subtests `material_name_differs`, `material_names_agree`, `every_table_is_checked` |
| 14 | The lookup of every kind returns one kind for a kind's name, with or without a final `s`; every kind whose name holds the typed words, in the groups' order; one kind for a kind's own name that other kinds' names hold; none, with the closest names, for a word that fits nothing. `FindModuleGroup` finds the one kind a word names by its words, and for a word that names several finds none and suggests them all | `gamedata`: `TestFindModuleGroups` with subtests `a_kinds_name`, `several_kinds_by_their_words`, `with_a_final_s`, `a_kinds_own_name_wins`, `fits_nothing`; `TestFindModuleGroup` with subtests `one_kind_by_its_words`, `several_kinds_are_suggested` |
| 15 | `findModules` finds the modules of every kind a word names, after a module's name and never before it; a word whose kinds are not among the modules is named and finds none | `statetools`: `TestFindModules` with subtests `several_kinds`, `several_kinds_none_held`, `a_name_before_the_kinds`; `TestFindFittedModules` with a subtest `several_kinds` |
| 16 | Through the tools: `ship_loadout` lists in full both of two fitted limpet controllers of different kinds for `limpet controller`, and `stored_modules` keeps both of two stored ones; `engineering_plan` refuses the word as a fitted module with the two slots; `offers` of `engineers` and `module_kind` refuse it and list the kinds it names | `statetools`: `TestAWordForSeveralKinds` with subtests `ship_loadout`, `stored_modules`, `engineering_plan_fitted_module`, `engineers_offers`, `engineering_plan_module_kind` |
| 17 | The texts of `ship_loadout` and `stored_modules` say that a word several kinds share finds the modules of all of them; the schema texts of `offers` and `module_kind` say the word must name one kind | `statetools`: `TestTextsSayAWordCanNameSeveralKinds` with subtests `ship_loadout`, `stored_modules`, `engineers`, `engineering_plan` |
| 18 | End to end through the real reader: a ship with two limpet controllers of different kinds has both listed in full by `ship_loadout` for `limpet controller` | `app`: `TestAWordForSeveralKindsThroughTheReader` (both) |
| 19 | Every largest answer fits the budget and holds the new warning, as it holds every kind; every state description is under 4,000 characters | `statetools`: `TestLargestAnswerFitsBudget` with its fifteen subtests; `TestDescriptionRules` |
| 20 | The thirteen changed schemas match their golden files, the tool list still names twenty, and every scenario still passes with its golden output unchanged | `app`: `TestToolSchemasMatchGolden` (both); `TestScenarios` (both) |
| 21 | The import rules hold, unchanged | `archtest`: `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements`, `TestCheckerCatchesViolations` |
| 22 | As a child process, every tool still answers | `cmd/elite-mcp`: `TestProcess`, under both `newest` and `older` |
| 23 | Live, against the real journal folder: every list of materials matches under the replay's rule, and the replay says how many unlogged gains it counted; every display name of a material is the table's; the checks and replays of earlier cycles still pass | `livecheck`: `TestReplayMaterials`, `TestLiveSymbols`, the eleven `TestLive…` comparisons and the four other replays; `cmd/elite-mcp`: `TestLiveState` |
| 24 | Live: no personal value from the real journals is in the working tree or the branch's commit messages | `livecheck`: `TestGuard` |

Suggested split, as a hint: the four lines in `journal` and `journaltest` with the rule in `commander`; then the words, the warning and the replay, with the `app` test; then the envelope sentence; then `match`, the plural step in `gamedata` and the live check of display names; then the lookup of several kinds, `findModules` and its texts, with the `app` test; then the docs.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- This cycle changes no search code and no adapter, so no step calls Spansh. `go test ./...` runs every search test against the recorded answers.
- Steps 14 to 16 read the real journal folder of this PC, read-only. No step sends anything from it anywhere.
- No step changes any shared state.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The owner may be playing the game while these steps run. That is expected. A new login may then be written, and the counts of the `replay materials:` line may be higher than this plan's.
- A step that reads the real journals prints counts only, except that a symbol check also prints a game code or a legal state word its list lacks. If one fails, report the count line and what it printed. Do not copy any other value from a journal into a result, a comment or a commit.
- The owner's own copy of the server is named `elite-mcp-stable.exe` and may be running. It is not this cycle's, and no step looks for it. Leave it alone.
- This cycle adds four decoders and one function of the matcher, so step 13 fuzzes both.
- One row of the materials table changes, so step 17 runs the cross-check. It is the only step that uses the network: read-only fetches from raw.githubusercontent.com.
- Step 18 fails if any `elite-mcp.exe` is running on this PC, whoever started it.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `go test ./internal/journal/... ./internal/commander -count=1 -v -run '^(TestDecodePowerplayLines|TestEveryBuilderWritesALineItsDecoderReads|TestRankRewardRule)$'`. The output has a `--- PASS:` line for each of the three tests and for every subtest named in criteria 1, 2 and 3, each under its own test. There is no `--- FAIL` line.
7. Run `go test ./internal/statetools -count=1 -v -run '^(TestWarningWording|TestWarningsEndWithTheirPartsAction|TestMaterialTextsSayWhatTheGameDoesNotLog|TestRankRewardWarningReachesTheAnswer|TestEnvelopeSentenceSaysWhatAsOfIs|TestEveryStateDescriptionSharesTheEnvelopeSentence|TestDescriptionRules|TestFindModules|TestFindFittedModules|TestAWordForSeveralKinds|TestTextsSayAWordCanNameSeveralKinds|TestShipLoadoutTooManyModulesFound|TestLargestAnswerFitsBudget)$'`. The output has a `--- PASS:` line for each of the thirteen tests; for every subtest named in criteria 5, 6, 15, 16 and 17; for `TestWarningWording/rank_reward_not_counted`; for thirteen subtests of `TestEveryStateDescriptionSharesTheEnvelopeSentence`; and for fifteen subtests of `TestLargestAnswerFitsBudget`. There is no `--- FAIL` line. Record in the results the lines `largest answer:` of `TestLargestAnswerFitsBudget/materials`, `/material_trade`, `/stored_modules` and `/engineering_plan`.
8. Run `go test ./internal/match ./internal/gamedata -count=1 -v -run '^(TestMatchDroppingS|TestMatch|TestAllMatches|TestFindMaterial|TestFindModule|TestFindModuleGroup|TestFindModuleGroups|TestOnlyThreeLookupsDropAnS|TestDroppingAnSKeepsNamesApart|TestFindLoose|TestTableIntegrity)$'`. The output has a `--- PASS:` line for each of the eleven tests, for every subtest named in criteria 10, 11 and 14, and for `TestFindMaterial/the_games_name`. There is no `--- FAIL` line.
9. Run `go test ./internal/app ./internal/livecheck ./internal/scenarios -count=1 -v -run '^(TestRankRewardThroughTheReader|TestAWordForSeveralKindsThroughTheReader|TestInstructionsRules|TestToolSchemasMatchGolden|TestScenarios|TestReplayMaterialsLogic|TestLiveSymbolsLogic|TestCrossCheckLogic|TestStoredJournalsMatchTheirBuilders)$'`. The output has a `--- PASS:` line for each of the nine tests; for every subtest named in criterion 7 under both `/newest` and `/older`; for `TestAWordForSeveralKindsThroughTheReader/newest` and `/older`; for the twelve subtests of `TestReplayMaterialsLogic` that criterion 8 names, the five new ones and the seven of today, `line` among those seven; for `TestLiveSymbolsLogic/material_name_differs`, `/material_names_agree` and `/every_table_is_checked`; and for `TestCrossCheckLogic/blueprints/their_names` and `TestCrossCheckLogic/experimental_effects/their_names`. There is no `--- FAIL` line.
10. Run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/ internal/app/testdata/scenarios/`. It prints exactly thirteen lines, each starting with `M`, and each names the schema of a state tool: `commander_ranks.json`, `commander_status.json`, `engineering_plan.json`, `engineers.json`, `material_trade.json`, `materials.json`, `missions.json`, `plotted_route.json`, `ship_cargo.json`, `ship_loadout.json`, `stored_modules.json`, `stored_ships.json` and `unclaimed_vouchers.json`. No scenario output changed. Then run `git diff --exit-code origin/feat/searches -- internal/scenarios/testdata internal/spansh/testdata internal/search internal/searchtools internal/spansh`. It exits 0 and prints nothing: no stored journal folder, no recorded answer and no search code changed. Then run `git diff --numstat origin/feat/searches -- internal/gamedata/data/materials.tsv`. It prints one line, which starts with `1`, a tab and `1`: one row changed. Then run `grep -c "Abnormal Compact Emission Data" internal/gamedata/data/materials.tsv`, then `grep -c "Abnormal Compact Emissions Data" internal/gamedata/data/materials.tsv`, then `grep -c "Abnormal Compact" internal/livecheck/crosscheck_test.go`, then `grep -c "Abnormal Compact Emissions Data" internal/gamedata/data/manifest.json`. They print `0`, `1`, `0`, and `1` or more: the table holds the game's name alone, `coriolisMaterialNames` no longer holds the material, and the manifest names the corrected name. (`grep -c` exits 1 when it prints `0`, which is expected.)
11. Run `grep -rn --exclude='*_test.go' --exclude='app.go' -e "says how old it is" internal/statetools internal/app CLAUDE.md README.md docs/features.md`. It prints nothing (`grep` exits 1 here, which is expected). Test files are left out, because a test that asserts the words are gone holds them. `app.go` is left out too: the server instructions keep the words, by contract 2. Then run `git diff --exit-code origin/feat/searches -- internal/app/app.go`. It exits 0 and prints nothing: the server instructions and the wiring did not change.
12. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `git diff --exit-code origin/feat/searches -- internal/archtest/rules_test.go`. It exits 0 and prints nothing: no import rule changed. Then run `go test -cover ./internal/searchtools ./internal/search ./internal/spansh ./internal/upstream ./internal/toolkit ./internal/commander ./internal/journal ./internal/gamedata ./internal/engineering ./internal/statetools ./internal/match`. Each of the eleven lines reports coverage of 85.0% of statements or more.
13. Run `go test ./internal/journal -run '^$' -fuzz '^FuzzDecodeLine$' -fuzztime 20s`, then `go test ./internal/match -run '^$' -fuzz '^FuzzMatchDroppingS$' -fuzztime 20s`. Each output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step. Then run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -count=1 -run '^(TestProcess|TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestSearchLiveTestLeavesStateScenariosOut)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including one `…_answers` subtest for each of the twenty tools, and for the three other tests named. There is no `--- FAIL` line.
14. Run `go test ./internal/livecheck -count=1 -run '^(TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers|Ranks|Missions|StoredShips|Power|Stations)|TestReplay(StoredModules|Loadout|Materials|Recipes|Rolls))$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for each of the sixteen tests, for `TestLiveSymbols/legal_states` and for `TestLiveSymbols/material_names`, and no `--- SKIP` line. The line that starts `live read:` has `dropped=0` and `unreadable=0`. In each line that starts `replay`, `cases=` is followed by a number above 0 and `matched=` by the same number. The line that starts `replay materials:` ends with `unlogged_gain_lists=` and `unlogged_gains=`, each followed by a number. On the build PC `unlogged_gain_lists=` is at least 1 and `unlogged_gains=` at least 10: the first list after the two rank rewards has ten. There is one line that starts `live stations:` and one that starts `live power:`. Record every `live` and `replay` line in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
15. Run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. Reads the real journal folder through the built program. The output has a `--- PASS:` line for each of the twenty-four state scenarios (`CS1` to `CS3`, `SL1` to `SL4`, `PR1`, `MA1` to `MA3`, `CG1`, `CG2`, `EN1` to `EN3`, `EP1`, `EP2`, `TR1`, `MI1`, `RK1`, `UV1`, `SS1`, `SM1`) and no `--- SKIP` line. Each has a line that starts `live state:` and ends in `pass`. If the output has the words `journal folder not found`, this step could not run; it has not failed.
16. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Rules and traps". If the test says the journal folder was not found, this step could not run; it has not failed.
17. Run `go test ./internal/livecheck -run '^TestCrossCheck$' -v -args -network`. Uses the network: read-only fetches from raw.githubusercontent.com. The output has a `--- PASS:` line for `TestCrossCheck/materials` and for every other subtest, and no `--- SKIP` line. In the line that starts `cross-check materials:`, `unknown=0`, and the same number follows `differences=` as `accepted=`. Record every `cross-check` line in the results. If raw.githubusercontent.com cannot be reached, this step could not run; it has not failed.
18. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
19. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`.
20. Run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
21. Run `grep -c "^| [A-Z]\{1,2\}[0-9] |" docs/acceptance-questions.md`. It prints `50`. Then run `grep -ci "rank reward" docs/features.md`. It prints `1` or more. Then run `grep -c "unlogged" docs/plan-milestone-2.md`. It prints `1` or more. Then run `grep -c "PowerplayRank" CLAUDE.md`. It prints `1` or more. Then run `grep -c "unlogged" internal/livecheck/doc.go`. It prints `1` or more.
