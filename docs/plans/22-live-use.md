# Cycle 22: Tuning from live use: the legal state's words, a ship with no name, and the stations of stored things

**Promote:** yes — three fixes to tools that are already built. No tool is added or removed.

## Goal

The owner used the built server for the first time while playing, and three answers were wrong or hard to read. This cycle fixes them.

1. **The legal state's words.** `commander_status` and `ship_cargo` pass on the game's own word for the legal state. The game wrote `Allied`, and the server's texts name only `Clean` and `Wanted`. The texts name every word the game's documentation lists and say that it explains none. A word the documentation does not list is still passed on, with a warning.
2. **A ship with no name.** The game writes an unnamed ship three ways, and today an answer can hold a name of `""` or of one space. An answer leaves the name out when the ship has none. The ident is described as what it is, and a login no longer blanks it.
3. **The stations of stored things.** `stored_modules` and `stored_ships` name a station only from a journal line the server has read. They read too few files, so most stations have no name. Both now read every journal file inside the look-back, so a station has its name whenever a file names it, and nothing in the two answers depends on what was asked before.

All three were decided on 2026-12-06 (`docs/decisions.md`, "Tuning from live use"). The findings are in `docs/feature-requests.md`, "Second round, from live use".

## Read first

- `CLAUDE.md`.
- `docs/decisions.md`: "Tuning from live use", "The tuning cycle", and "Milestone 2: the plan's decisions" for the privacy rules.
- `docs/feature-requests.md`: "Second round, from live use".
- `docs/plan-milestone-2.md`: section 5.4, the rows under "Stored ships and stored modules"; section 10 (privacy); section 11 (the test strategy).
- The code this cycle changes or builds on:
  - `internal/commander`: `state.go` (`fly`, `renamed`, `gameLoaded`, `judgeStatus`, `nameStations` is called from it), `stored_ships.go` (`listedShip`, `StoredShips`), `stored_modules.go`, `storage.go` (the station names and `storedWarningsOf`), `needs.go`, `tracker.go` (`ask`, the questions), `views.go` (`LegalState`, `ShipIdentity`, the warning kinds), `engineers.go` (`AllEngineerStages` and `InList`, the pattern for a closed list of the game's words), `events.go` and `fleet_events.go` (the comments on a ship's name and ident).
  - `internal/statetools`: `status.go` (`shipOutAs`, the legal state), `cargo.go`, `loadout.go`, `storedships.go`, `storedmodules.go`, `stored.go`, `envelope.go` (`warningText`, `part`), `missions_test.go` (`TestMissionsDescriptionSaysWhatItsStatusesMean`, the pattern for holding a text to a closed list), `status_test.go` (`TestDescriptionNamesWhatLeavesThePC`, `TestLargestAnswerFitsBudget`, `TestOnlyListedFieldsReachTheModel`), `envelope_test.go` (`warningKinds`, `TestWarningWording`), `tools_shared_test.go` (`largestWarnings`).
  - `internal/journal/journaltest`: `events.go`, `ships.go`, `fleet.go`, `side.go`, `lines.go` (`or`, `Omit`).
  - `internal/scenarios`: `scenarios.go` (the `LiveCheck` of `CS1` to `CS3`, `SL1` to `SL4`, `SS1`), `livecheck.go`, `livecheck_test.go`.
  - `internal/livecheck`: `symbols_test.go` and `symbols_logic_test.go`; one live comparison with its `Logic` test, for example `stored_ships_test.go` and `stored_ships_logic_test.go`; `doc.go`.
  - `internal/app`: the golden schemas; `state_e2e_test.go`.

## Builds on

Everything merged through cycle 21. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

This plan was written while cycle 21 was being built, and checked against it once it had merged (`79d56b8`). It uses four things cycle 21 made:

- the one sentence about the envelope that all thirteen state descriptions share, and its test `TestEveryStateDescriptionSharesTheEnvelopeSentence`;
- the rule that a warning naming something the player can do ends with its part's action, the table that maps those warning kinds to their parts (`warningParts` in `statetools`), and `TestWarningsEndWithTheirPartsAction`, which requires the table to hold exactly the five kinds it names;
- the warning kinds the largest `engineering_plan` answer leaves out because its view can never carry them, and `TestEngineeringInputsCarryNoSideFileWarning` in `commander`. Cycle 21 wrote that list of kinds twice: `sideFileWarningKinds` in `commander`'s `engineering_inputs_test.go`, and `sideFileKinds` in `statetools`' `tools_shared_test.go`, from which `largestPlanWarnings` is made. A kind that joins the list joins both;
- `TestLivePower` in `livecheck`, and `Power` in the first journal command of `CLAUDE.md`.

The server offers twenty tools and `docs/acceptance-questions.md` holds fifty questions. This cycle changes neither count.

## What was measured

Read-only probes of the real journal folder of the build PC on 2026-12-06, 29 journal files, the game's journal documentation (elite-journal.readthedocs.io), and measurements of the code before cycle 21. Counts, key names and game words only.

**The legal state**

- The documentation lists nine values of `LegalState` in `Status.json`: `Clean`, `IllegalCargo`, `Speeding`, `Wanted`, `Hostile`, `PassengerWanted`, `Warrant`, `Allied` and `Thargoid`. It gives no meaning for any of them.
- The game wrote `Allied`. A watcher read `Status.json` every five seconds while the owner played: the word was `Allied` in two systems that the player's own Powerplay power controls, docked and in flight. The player's standing with the faction that controls the system was below the game's "allied" level in one of them, so the word is not that standing.
- Later the same day the word was `Hostile` in one system that another Powerplay power controls, in flight and docked. The player's standing with the faction that controls that system was neutral, and the line of the jump into it carried no wanted flag. No reading was taken in a system no power controls.
- The game writes one word at a time. On leaving a station the word was `Speeding` for about 25 seconds and then `Allied` again.
- The two schema texts say "such as Clean or Wanted", and no other text names a value.
- An empty word would be dropped without a trace: it is held as known, the answer's field is left out because it is empty, and nothing lists it in `not_known`. Whether the game ever writes one is not known.

**A ship's name and ident**

- An unnamed ship's name is written three ways:

  | Line | What the game writes | Count |
  |---|---|---|
  | `LoadGame` | `"ShipName":""` | 35 of 35 |
  | `Loadout` | `"ShipName":""` | 84 of 106 |
  | `Loadout`, 20 of them the one that follows a login | `"ShipName":" "`, one space | 22 of 106 |
  | `StoredShips`, a ship at another station | `"Name":""` | 22 of 22 |
  | `StoredShips`, a ship at the station the list was written at | no `Name` key | 14 of 14 |

  No ship in the folder has a name, so how the game lists a named ship at the station the list was written at was not seen. The documentation says `Name (if named)` for both lists.
- `LoadGame` wrote `"ShipIdent":""` on all 35 lines. Every `Loadout` line of the same three ships carried a six-character ident. The folder has no `SetUserShipName` line, and one of the three ships was bought inside it. So the ident on a `Loadout` line is the one the game gave the ship when the player set none, and a `LoadGame` line gives the player's own or nothing.
- On this PC the three idents the game gave start with the first two letters of the commander's name. An ident is therefore still a personal value.
- Today a `LoadGame` line's empty ident replaces the ident held, until the login's `Loadout` line arrives.

**The stations of stored things**

- The newest list of stored modules named 10 stations by market id. The journal lines that name those stations lay 0, 3, 6, 13, 14, 17, 19, 23, 23 and 23 files back, all inside the look-back.
- `stored_modules` reads back only until it holds the list, which was in the newest file. In live use it said that 24 of 25 items were at a station no journal read names.
- So the answer depends on what was asked before: after a question that reads further back, more stations have names.
- A list gives neither a system nor a market for a thing it names as in transit. The server takes the destination and the arrival from the line that sent for the thing, and a list keeps them. In the folder, none of 26 lists of stored ships and 2 of 64 lists of stored modules named something in transit, three modules in all, and each time the fetch was in the same file as the list. A sending line in an older file than its list was not seen; it takes a transfer ordered in one session and a shipyard or outfitting opened in a later one while the thing is still on its way.
- Whether a retrieval stores the module it swaps out depends on whether the ship was redeemed (`cameWithRedeemedShip`), which only a `ShipRedeemed` line and the ship's first loadout say. Both can be in an older file than the list. `TestModuleOfARedeemedShip` holds both outcomes.
- A list gives a stored ship at its own station no name, and gives no ship an ident. Both come from the loadout lines of when the ship was last flown, which can be many files back.
- The whole folder is 6.9 MB.
- **Tried in a throwaway copy of `00006ee`:** a need that is never met, added to both questions. On the real folder (counts only): 25 of 25 stored modules and 2 of 2 stored ships then have a station name, and both ships an ident; as merged it is 1 of 25, 1 of 2 and 1 of 2. The first question walks 29 files in about 0.1 seconds, where it read 1 file in 3 milliseconds. `go test ./...` then fails in two subtests of `TestWalkBack` and nowhere else ("Rules and traps"), and every scenario output is unchanged.

**Sizes, before cycle 21**

- Largest answers, of 45,000 characters allowed: `commander_status` 4,148; `ship_cargo` 23,980; `ship_loadout` 38,550; `stored_ships` 36,072; `stored_modules` 40,070; `engineering_plan` 44,983.
- Descriptions, of 4,000 allowed: `commander_status` 991; `ship_cargo` 1,317; `ship_loadout` 3,137; `stored_ships` 1,428.

**Sizes, after cycle 21** (`79d56b8`)

- Largest answers: `commander_status` 4,483; `ship_cargo` 24,247; `ship_loadout` 38,817; `stored_ships` 36,407; `stored_modules` 40,405; `engineering_plan` 43,842.

## What changes

| Path | What it is |
|---|---|
| `internal/commander` | The closed list of the legal state's words and one new warning kind for a word outside it; an empty word is not a legal state. One rule for what a line's ship name and ident mean, used wherever a line names a ship. One new need, never met, so that the two stored questions read every journal file inside the look-back. Corrected comments on the ident. Tests. |
| `internal/statetools` | The words about the legal state, written once and used by `commander_status` and `ship_cargo`; the schema text of `legal_state`; the words of the new warning. A ship's name is left out when it has none; the texts of a ship's name and ident in three tools. The sentence about station names in the two stored tools. Tests. |
| `internal/journal/journaltest` | The builders can write an empty ship name, a name of one space, an empty ident, an empty name of a listed ship and an empty legal state. No default changes. |
| `internal/scenarios` | The `LiveCheck` of `CS1` to `CS3`, `SL1` to `SL4` and `SS1` also requires that a ship's name or ident, when the answer holds one, is not empty and not only spaces. No `Check` changes and no stored journal folder changes. |
| `internal/livecheck` | `TestLiveSymbols` also checks the legal state of `Status.json`. `TestLiveStations` and `TestLiveStationsLogic`. The package doc. |
| `internal/app` | Five golden schemas: `commander_status`, `ship_cargo`, `ship_loadout`, `stored_ships` and `stored_modules`. Two end-to-end tests. No scenario output changes. |
| `docs/features.md` | The legal state names every listed word and says none is explained. A ship with no name has no name in the answer; the ident is the player's own or the game's. The two stored tools read every journal file inside the look-back, so their answers do not depend on what was asked before; the legal state's line also says what was seen of `Allied` and of `Hostile`. |
| `docs/plan-milestone-2.md` | Section 5.4, "Stored ships and stored modules", has no row on station names today. Its table gains one, in its three columns: the two stored questions read every journal file inside the look-back, and why. |
| `CLAUDE.md` | The lines for `commander`, `statetools`, `journaltest` and `livecheck`. The first journal command names `Stations`. |

No new package and no new import, so the `archtest` table does not change. No decoder changes, no table changes and no scenario is added. The server instructions do not change.

## Contracts

The rules marked `PROTECTED` are decisions. No change in this or a later cycle may weaken them.

### 1. The legal state's words

#### The list and the rule (`internal/commander`)

- **`commander` owns the closed list of the words the game's documentation lists for the legal state:** the nine above, spelled as the documentation spells them, in its order, returned by one function, as `AllEngineerStages` returns the stages.
- **The server passes on the word the game wrote, unchanged.** It never maps one word to another, and never drops or replaces a word because it is not on the list. <!-- PROTECTED -->
- `judgeStatus` judges the word of a status file that is used:

  | The file's `LegalState` | The view |
  |---|---|
  | A word on the list, compared without regard to case | known, as written |
  | A word not on the list | known, as written, with one new warning kind, `WarnLegalStateNotListed` |
  | Empty, or only spaces | not known, for the reason a file that holds no legal state gives today |
  | Not held | not known, as today |

- The warning is in the judgement's warnings, so both `Status` and `Cargo` carry it. It holds no word: a warning never holds a journal value.
- The rules for a file that is absent, not ready or another commander's do not change.

#### The words (`internal/statetools`)

- **The words about the legal state are written once,** as one value that the descriptions of `commander_status` and `ship_cargo` both use. It says:
  - that `legal_state` is the game's own word, passed on unchanged;
  - the nine words;
  - that the game's documentation lists them and does not say what they mean;
  - that the game writes one word at a time, so a passing one such as `Speeding` takes the place of the word before it;
  - what has been seen of `Allied`: the game has written it while the player was in systems their own Powerplay power controls. It is worded as something seen, not as a rule;
  - what has been seen of `Hostile` (owner, 2026-12-06): the game has written it while the player was in a system another Powerplay power controls, with no sign in the journal that the player was wanted there. It is worded the same way, as something seen and not as a rule, and it does not say the player is wanted or is not;
  - and, as now, that the legal state is known only while the game runs.
- **No text gives any other word a meaning,** and no text says what `Allied` or `Hostile` means beyond what was seen. <!-- PROTECTED -->
- The schema text of `legal_state`, the same in both tools, names the nine words and says the word is passed on unchanged and is not explained. A struct tag is a fixed string, so the words are typed in each tag; one test holds both tags and the shared value to the list in `commander`.
- The words of `WarnLegalStateNotListed`: `legal_state` holds a word the game's documentation does not list, and it is passed on as the game wrote it. It names nothing the player can do, so it is not in cycle 21's table of warnings that end with an action.
- No property is added to or removed from any answer.

#### The live check (`internal/livecheck`)

- `TestLiveSymbols` gains one more list, `legal_states`: the word of `Status.json`, read through `journal`, when the file is there and holds one. A word the list lacks fails the subtest and is printed, one on a line, as a code a table lacks is.
- With no file, or a file with no legal state, the subtest passes with nothing seen.
- `TestLiveSymbolsLogic` gains a folder whose `Status.json` holds a word the list lacks, and one whose word it holds.

### 2. A ship with no name

#### The rule (`internal/commander`)

One function says what a journal line's ship name and ident mean, and every place that takes them from a line uses it: a login, a loadout line, a rename, and an entry of a list of stored ships.

| What the line gives | What it means |
|---|---|
| A name with a character that is not a space | The ship has that name, as written |
| A name that is empty or only spaces | The ship has no name |
| No name key | Nothing: the name held for the ship stays |
| An ident with a character that is not a space | The ship has that ident, as written |
| An ident that is empty or only spaces, or no ident key | Nothing: the ident held for the ship stays |

- **A view never holds a name that is only spaces.** A name that is given and empty means the ship has no name; a name that is not given means the journals read have not said. `ShipIdentity` and `StoredShip` keep their fields and types. <!-- PROTECTED -->
- **A view never holds an ident that is given and empty.** A login's empty ident no longer replaces the one a loadout line gave.
- An entry of a list of stored ships with no `Name` key still changes nothing, as today: `TestStoredShipNames/from_a_loadout` holds that, and it stays. How the game lists a named ship at the station the list was written at has not been seen, so the missing key is not read as "no name".
- The comments on the events and the views say what the ident is: the player's own, or the one the game gave the ship.
- Nothing else about a ship's identity changes: which ship is flown, when a switch is counted, and the names kept for each ship's id.

#### The answer (`internal/statetools`)

- **An answer never holds a ship's name or ident that is empty or only spaces.** <!-- PROTECTED -->
- In `ship` of `commander_status` and `ship_loadout`, and in `flying` of `stored_ships`:

  | The view's name | The answer |
  |---|---|
  | A name | `name` holds it |
  | Given and empty: the ship has no name | no `name`, and nothing in `not_known` |
  | Not given | no `name`, and the part is listed in `not_known`, as today |

  The ident is shown when given, and listed in `not_known` when not, as today.
- In a row of `stored_ships`, `name` is left out when the ship has no name or the journals have given none, and `ident` when the journals have given none. A row lists nothing in `not_known`, as today.
- One helper decides what a name shows, and the three tools use it.
- **The texts.** Each of the three descriptions says that a ship the player has not named has no name in the answer. The schema text of `name` says the same and says when it is listed in `not_known` instead. The schema text of `ident` says it is the ship's ident: the player's own, or the one the game gave the ship.
- **No text says the player chose or gave the ident.** The sentence that says which names leave the PC still names the ship's name and ident, because the ident the game gives is made from the commander's name.
- This is the convention `body` and `station` already follow in `commander_status`: absent means there is none, and what is not known is listed in `not_known`.

#### The fixtures (`internal/journal/journaltest`)

- The builders of `LoadGame`, `Loadout` and `SetUserShipName` can write an empty name, a name of one space and an empty ident. The builder of a listed ship can write `"Name":""`. The builder of `Status.json` can write an empty `LegalState`.
- **No default changes,** and `Every` holds what it held, so no stored journal folder changes. How a builder is told to write an empty value is the implementer's choice.

#### The live checks (`internal/scenarios`)

- The `LiveCheck` of each state scenario whose answer holds a ship gains one rule: a `name` or an `ident` the answer holds is text that is not empty and not only spaces. That is `ship` in `CS1` to `CS3` and `SL1` to `SL4`, and `flying` and every row of `ships` in `SS1`.
- A finding holds the name of the check and the field, and never the value, as every finding does.
- No `Check` changes.

### 3. The stations of stored things

**The decision (owner, 2026-12-06):** the two stored questions read every journal file inside the look-back. No outside source is asked. <!-- PROTECTED -->

This is the plan's third form of the item. The first read back until every station of a list had a name. The run's reconciler stopped on it: the destination of a thing in transit comes from an older line too. The second form also read back for that line, and the reconciler stopped again: whether a retrieval stores the module it swaps out depends on whether the ship was redeemed, which an older line says; and a stored ship's name and ident come from older lines as well. A stored answer is the game's last list patched by the lines since, and too many of its parts come from before the list to chase one at a time.

- **One new need in `internal/commander`,** "every journal file inside the look-back", which `StoredModules` and `StoredShips` each have beside the needs they have today. It is never met. The walk therefore goes on to the look-back cap or the oldest file, as the walk for the vouchers does when no death is held. Like every need it is a name and a pure function of the state and the batches held, and it has its own test.
- **The two answers do not depend on what was asked before.** Asked at one clock time, `StoredModules` and `StoredShips` each give the same stored things, every one with the same place, engineering, name and ident, whether asked first, after any other question, or twice. Only what the call read differs. <!-- PROTECTED -->
- So everything an older line gives is found when a file inside the look-back holds that line:
  - the name of a station;
  - the destination and arrival of a thing a list names as in transit, from the line that sent for it;
  - whether a ship was redeemed, which decides whether a module that a retrieval swaps out of it is stored;
  - the engineering of a module stored since the list, from the loadout held when its line is applied;
  - the name and ident of a stored ship.
- What no file inside the look-back gives is shown as today: a station none names by its system alone, with `WarnStationNotNamed`; a thing in transit that none sent for, in transit with no destination and no warning; a stored ship no line names, with no name or ident.
- **The rules that build the stored things from the lines do not change:** which lines name a station, which give a thing in transit its place and what a list keeps of it, what a retrieval stores, and where a stored module's engineering comes from. Only how far the walk goes changes.
- No other question walks further than it did. `EngineeringInputs`, `Status` and the rest have the needs they had. After a stored question has walked, what it read serves them, as after any deeper question today.
- A market id is still never shown in place of a name. The words of `WarnStationNotNamed` do not change: after this cycle "no journal read" is every journal inside the look-back.
- **The descriptions of `stored_modules` and `stored_ships`** say, in place of "A station is named only when the journal has named it": that the server reads every journal file inside its look-back for the answer, and that a station none of them names is shown by its system alone, with a warning. The schema texts of `system`, `station` and `arrives_at` already say what is absent when a thing in transit has no destination held, and they stay.
- `ReadCounts.FilesWalked` counts the files the walk took.

#### The live check (`internal/livecheck`)

`TestLiveStations` runs with `-journal`. It is a live comparison like the others of the package: a function over a journal folder, and a test named `TestLiveStationsLogic` that runs without a flag.

- It asks one `Tracker` over the folder for the stored modules and another for the stored ships. It also replays, through one `commander.State` as the replays do, every journal file the walk's cap admits (those whose name time is no more than `LookBack` before the newest file's), and asks that state for the same two lists at the same clock time (`State.StoredModules`, `State.StoredShips`).
- The judge is a pure function of the two `Tracker` lists and the state's two. It passes when each pair is equal: the same stored things, every one with the same place (system, station name or none, in transit or not, arrival), the same engineering, and for a ship the same name and ident. A finding names the list, the position and the field, never a value.
- **The owner may be playing while it runs.** Both sides must come from the same lines: a list or a docking written between the two reads would make them differ for a reason that is not the rule's. The form is the implementer's choice; `TestLivePower` of cycle 21 reads twice and tries again when the folder changed between.
- With no list held it passes, and its count line says so.
- It logs one line that starts `live stations:` and holds counts only: the stored modules and ships seen, how many have a market id, how many of those have a name, how many are in transit, how many of those have a destination, how many ships have an ident, and how many files each `Tracker` walked.
- `TestLiveStationsLogic` hands the judge lists built by hand: one that passes, one with a thing left unnamed that the state names, one with a thing named that the state does not name, one with a name that differs, one with a thing in transit left without the destination the state gives, one with a stored thing more than the state holds, one with a ship whose ident differs, and one with nothing stored. A judge that looks at nothing cannot pass it.

## Rules and traps

- **No personal data enters the repository.** No commander name, account id, ship name, ship ident, visited system, power, faction or real journal line, in code, fixtures, docs, commit messages or pull request text. The systems, the power and the factions of the measurements above are not recorded anywhere, and must not be. <!-- PROTECTED -->
- **A guard hit stops the cycle for the owner.** No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **A live test prints counts, ids, durations and the names of checks and fields, and nothing else of the real journals,** but for the one exception the owner approved on 2026-12-05: a symbol check may print a game code its table lacks. On 2026-12-06 the owner extended it to a legal state word the list lacks, which is a word of the game and not of the player. `TestLiveStations` prints counts only. <!-- PROTECTED -->
- **No test, rule or Validation step is weakened to get a pass.** If `TestLiveStations` or the new subtest of `TestLiveSymbols` fails on the real folder, report its count line and what it printed. <!-- PROTECTED -->
- **The answer budget.** One warning kind is added. Every largest answer but one holds it, as it holds every kind: with a sentence of 106 characters each grows by 109, and the largest of them, `stored_modules`, is then 40,514 of 45,000. No largest answer stops holding a kind it held. The one exception is the largest `engineering_plan` answer: the new kind joins the kinds cycle 21 made that answer leave out, in both copies of that list ("Builds on"), because `Tracker.EngineeringInputs` reads no status file and so can never carry it; `TestEngineeringInputsCarryNoSideFileWarning` holds that for the new kind too. That answer now has room for the sentence (it would be 43,951), so the budget test does not notice a kind left out of only one copy: check both. Measure before and after with `go test ./internal/statetools -run '^TestLargestAnswerFitsBudget$' -v`. The budget does not change.
- **The warning for a word not on the list is made in `commander`, not in `statetools`.** Several `statetools` tests build a view by hand with a made-up legal state: `TestOnlyListedFieldsReachTheModel` plants a marker, and `TestLargestAnswerFitsBudget/commander_status` plants sixty letters and counts its warnings. They get no extra warning, because a view built by hand carries only the warnings it was given.
- **Tests from earlier cycles assert what this cycle changes on purpose:**
  - `statetools`' `TestCommanderStatusBuildsOutput/ship_names_not_given` expects an ident that is given and empty to be shown as `""`. Under the new rule a view never holds one.
  - `TestDescriptionNamesWhatLeavesThePC` requires the words "which the player chose" in three descriptions. It keeps "the ship's name and ident", "the ships' names and idents" and "leave the pc".
  - `TestDescriptionRules/stored_modules` and `/stored_ships` require the words "a station is named only when the journal has named it", which item 3 replaces.
  - `commander`'s `TestWalkBack/stored_modules_in_an_older_file` and `/stored_ships_in_an_older_file`: the walk now asks for one more file after the oldest, and is told there is none. The first expects three `Older` calls where it expected two. The second expects three where it expected two in its first case, and two where it expected one in its second. The files walked stay as they are, and nothing else of the two changes. Measured in the throwaway copy.
  - `livecheck`'s `TestLiveSymbolsLogic/every_table_is_checked` compares the lists the check walks with a list of eight, which gains the legal states.
  - The descriptions and schema texts of the five golden schemas.
  Look for others before the first full test run.
- **Tests that must still pass unchanged:** `commander`'s `TestStoredShipNames` with its three subtests, `TestShipIdentity`, `TestLegalState`, `TestModuleOfARedeemedShip`, every subtest of `TestNeeds` that exists today, and every subtest of `TestWalkBack` but the two named above, `no_list_inside_the_look_back` among them.
- **A view in a marker test cannot hold an empty name.** `requireEveryStringMarked` requires a marker in every string of the view. The tests of an unnamed ship build their own views.
- **Many tests compare `ShipIdentity` and `StoredShip` whole.** The rule above adds no field to either, so those comparisons keep their literals.
- **`fly` takes the name and the ident on one path for a login, a loadout line and a switch of ship;** `renamed` and `listedShip` are two more. The rule applies on all of them, through the one function.
- **A switch of ship gives no name or ident,** so the ship takes those held for its id. A ship bought new has neither until its loadout line.
- **The first stored question of a session reads every file inside the look-back.** That is the rule, not a fault: `unclaimed_vouchers` does the same when no death is held. The walk is the one every question takes; no second path through the five steps is added, and the walk's own code does not change.
- **A fetch places a module only when the module is already held,** from a list or a store before it (`fetched`); the transfer of a ship needs nothing before it. So a test folder for a module in transit has a list before the fetch.
- **A list keeps the place of a thing in transit only when the line that sent for it gave a transfer time** (`inTransitOf`). That does not change.
- **No scenario output changes.** The stored scenario folders give the same answers when every one of their files is read; that was measured in the throwaway copy, with `TestScenarios` and `TestProcess`.
- **A journal file's name holds local time; its header and every line hold UTC.**
- **The schemas change in five files and no other:** `commander_status` and `ship_cargo` for the legal state; `commander_status`, `ship_loadout` and `stored_ships` for a ship's name and ident; `stored_ships` and `stored_modules` for the station names. Regenerate with `-update` and read the difference.
- **No test waits real time** beyond the pauses the live suite already has, no goroutine is started, and nothing is kept under a `testdata/fuzz` folder.

## Out of scope

- What any legal state word means, a mapping of one word to another, and a yes or no for "is the player wanted".
- The legal status of a targeted ship (`ShipTargeted`), which no decoder reads.
- A status file whose `LegalState` is not text. The whole file is then not ready, as today.
- The other requests of `docs/feature-requests.md`, "Second round": another ship's loadout, Powerplay and the factions of a system, the rebuy cost, ammunition and synthesis, and the rolls that raise an engineer's rank.
- Asking Spansh or any outside source for a station's name.
- A warning or a `not_known` entry for a thing in transit with no destination.
- A change to any rule that builds the stored things from the lines, to the look-back, or to how the walk replays what it holds.
- An entry in `not_known` for a row of `stored_ships`.
- A change to a default of `journaltest` or to a stored journal folder.
- A new property in any answer, and a change to the server instructions.

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | The list holds the nine words in the documentation's order. A listed word is known and passed on as written, whatever its case, with no warning; a word not listed is known, passed on as written, and carries the warning in both the status and the cargo view; an empty word and a word of spaces are not known for the reason a file with no legal state gives, with no warning | `commander`: `TestLegalStateWords` with subtests `the_list`, `listed`, `listed_in_another_case`, `not_listed`, `not_listed_reaches_the_cargo_view`, `empty`, `only_spaces`; the existing `TestLegalState` |
| 2 | The warning has its words, holds no word of the game's, and is in the list every warning test walks | `statetools`: `TestWarningWording` with a case `legal_state_not_listed`; `TestLegalStateWarningHoldsNoWord` |
| 3 | The descriptions of `commander_status` and `ship_cargo` hold the one value about the legal state; that value and both schema texts name every word of the list; the value says the words are not explained, that one word is written at a time, and what was seen of `Allied` and of `Hostile`; neither tool's texts hold "such as Clean or Wanted" | `statetools`: `TestLegalStateTextsNameEveryWord` with subtests `commander_status`, `ship_cargo`; `TestDescriptionRules` |
| 4 | Through the tools: `Allied` is passed on with no warning; a word not on the list is passed on with the warning; an empty word is left out and `legal_state` is listed in `not_known` | `statetools`: `TestLegalStateIsPassedOn` with subtests `allied`, `not_listed`, `empty`, each for `commander_status` and `ship_cargo` |
| 5 | A line's name and ident mean what the rule says, on every path: a login, a loadout line, a rename and a listed ship. An empty name and a name of one space both mean no name; a login's empty ident keeps the ident a loadout line gave; an empty ident on a loadout line or a rename keeps the one held; a listed ship with an empty name has no name, and one with no name key keeps the name held | `commander`: `TestShipNameRule` with subtests `login_empty_name`, `loadout_empty_name`, `loadout_name_of_one_space`, `rename_to_an_empty_name`, `listed_with_an_empty_name`, `listed_with_no_name_key`, `login_empty_ident_keeps_the_loadouts`, `loadout_empty_ident_keeps_the_one_held`, `rename_with_an_empty_ident_keeps_the_one_held`, `a_name_is_kept_as_written`; the existing `TestShipIdentity` and `TestStoredShipNames` |
| 6 | An answer leaves out the name of a ship that has none and lists nothing for it; lists a name that is not known; and never holds an empty ident. In a stored row the name is left out in both cases | `statetools`: `TestShipWithNoName` with subtests `commander_status`, `ship_loadout`, `stored_ships_flying`, `stored_ships_row`, each with cases `no_name`, `name_not_known`, `named`; `TestCommanderStatusBuildsOutput` |
| 7 | The three descriptions say that a ship the player has not named has no name in the answer; the schema texts of `name` and `ident` say what they are; no text of the three tools says the player chose or gave the ident; the sentence on what leaves the PC still names the ship's name and ident | `statetools`: `TestShipTextsSayWhatANameAndAnIdentAre` with subtests `commander_status`, `ship_loadout`, `stored_ships`; `TestDescriptionNamesWhatLeavesThePC` |
| 8 | The builders write the game's spellings, and every stored journal folder still equals its builder's output | `journaltest`: `TestBuildersWriteAnEmptyNameAndIdent` with subtests `load_game`, `loadout`, `loadout_name_of_one_space`, `set_user_ship_name`, `listed_ship`, `status_legal_state`; `scenarios`: `TestStoredJournalsMatchTheirBuilders` |
| 9 | End to end through the real reader: a ship whose lines give an empty name, then a name of one space, with a later login that gives an empty ident, has no `name` and no entry for it in `not_known`, and the loadout line's ident, in `commander_status`, `ship_loadout` and `stored_ships`; a stored ship listed with an empty name has no `name` | `app`: `TestShipWithNoNameThroughTheReader` with subtests `commander_status`, `ship_loadout`, `stored_ships`, each (both) |
| 10 | The live rule fails on an empty name, on a name of one space and on an empty ident, in `ship`, in `flying` and in a row, and passes when the name is absent | `scenarios`: `TestLiveChecks` with cases `empty_ship_name`, `ship_name_of_one_space`, `empty_ship_ident` for `CS3` and `SL1`, and `empty_flying_name`, `empty_row_name`, `empty_row_ident` for `SS1`; `TestLiveChecksNeverCarryAValue` |
| 11 | The new need has its own test: it is not met, whatever the state and the batches hold | `commander`: `TestNeeds` with the subtest `every_journal_file_inside_the_look_back` |
| 12 | `StoredModules` and `StoredShips` walk to the oldest file, and stop at the look-back cap, also when the newest file holds the list and names every station. What an older file inside the look-back gives is in the answer: a station's name, with no warning; the destination and arrival of a thing in transit; that a ship was redeemed, so the module a retrieval swaps out of it after the list is not stored; the name and ident of a stored ship. What no file gives is shown as today: a station none names by its system with the warning, and a thing in transit none sent for with no destination | `commander`: `TestStoredStationWalk` with subtests `walks_to_the_oldest_file`, `stops_at_the_look_back`, `a_station_named_in_an_older_file`, `a_station_no_file_names`, `in_transit_sent_for_in_an_older_file`, `in_transit_with_no_sending_line`, each for modules and for ships; `a_ship_redeemed_in_an_older_file`, for modules; `a_ships_name_and_ident_from_an_older_file`, for ships |
| 13 | Each answer is the same whatever was asked before: asked first, after `Status`, after `Vouchers` and twice, over a folder that holds each case of criterion 12 in a file older than the list, the stored things, their places, engineering, names and idents are equal. No other question walks further than it did | `commander`: `TestStoredStationWalk` with subtests `same_answer_whatever_was_asked_before`, for modules and for ships, and `other_questions_walk_no_further` |
| 14 | The descriptions of the two stored tools say that the server reads every journal file inside its look-back for the answer, and what is shown for a station none names; the warning's words are unchanged | `statetools`: `TestStoredDescriptionsSayStationsAreReadBackFor` with subtests `stored_modules`, `stored_ships`; `TestWarningWording` |
| 15 | End to end through the real reader: a stored module and a stored ship whose station is named only in a journal file older than the one that holds the list are shown with that station, and with no warning; one whose station no file names is shown by its system with the warning; one the list names as in transit, sent for in an older file than the list, is shown with its destination and its arrival; a stored ship whose ident only an older file gives is shown with it | `app`: `TestStoredThingsNameTheirStations` with subtests `named_in_an_older_file`, `named_in_no_file`, `in_transit_sent_for_in_an_older_file`, each for `stored_modules` and `stored_ships`, and `ident_from_an_older_file` for `stored_ships`, each (both) |
| 16 | The live comparison's judge passes on equal lists and fails on each thing it looks at planted wrong, and no finding holds a value | `livecheck`: `TestLiveStationsLogic` with subtests `agrees`, `left_unnamed`, `named_where_the_state_names_none`, `a_name_differs`, `in_transit_without_its_destination`, `one_more_stored_thing`, `a_ships_ident_differs`, `nothing_stored` |
| 17 | The live symbol check judges the legal state of `Status.json` | `livecheck`: `TestLiveSymbolsLogic` with subtests `legal_state_not_listed`, `legal_state_listed` |
| 18 | Every largest answer fits the budget; every largest answer but that of `engineering_plan` holds the new warning, as it holds every kind; the kinds the largest `engineering_plan` answer leaves out, the new one among them, are kinds its view never carries | `statetools`: `TestLargestAnswerFitsBudget` with its fifteen subtests; `commander`: `TestEngineeringInputsCarryNoSideFileWarning` |
| 19 | The five changed schemas match their golden files, the tool list still names twenty, and every scenario still passes with its golden output unchanged | `app`: `TestToolSchemasMatchGolden` (both); `TestScenarios` (both) |
| 20 | The import rules hold, unchanged | `archtest`: `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements`, `TestCheckerCatchesViolations` |
| 21 | As a child process, every tool still answers | `cmd/elite-mcp`: `TestProcess`, under both `newest` and `older` |
| 22 | Live, against the real journal folder: the legal state the game wrote is on the list; the two stored answers equal what a full read of the look-back gives; no answer holds an empty or blank ship name or ident; the checks and replays of earlier cycles still pass | `livecheck`: `TestLiveSymbols`, `TestLiveStations`, the nine other `TestLive…` comparisons and the five replays; `cmd/elite-mcp`: `TestLiveState` |
| 23 | Live: no personal value from the real journals is in the working tree or the branch's commit messages | `livecheck`: `TestGuard` |

Suggested split, as a hint: the ship name rule in `commander` with the `journaltest` builders, then its answer and texts in `statetools`, the live rule in `scenarios` and the `app` test; then the legal state across `commander`, `statetools` and `livecheck`; then the need and the walk tests in `commander`, with the `app` test and the live check, which is now more tests than code; then the docs.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- This cycle changes no search code and no adapter, so no step calls Spansh. `go test ./...` runs every search test against the recorded answers.
- Steps 13 to 15 read the real journal folder of this PC, read-only. No step sends anything from it anywhere.
- No step changes any shared state.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The owner may be playing the game while these steps run. That is expected. The legal state may then be any word, and the stored lists may be minutes or weeks old.
- A step that reads the real journals prints counts only, except that a symbol check also prints a game code or a legal state word its list lacks. If one fails, report the count line and what it printed. Do not copy any other value from a journal into a result, a comment or a commit.
- The owner's own copy of the server is named `elite-mcp-stable.exe` and may be running. It is not this cycle's, and no step looks for it. Leave it alone.
- This cycle adds no decoder and no table, so there is no fuzzing step and no cross-check step.
- Step 16 fails if any `elite-mcp.exe` is running on this PC, whoever started it.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `go test ./internal/commander -count=1 -v -run '^(TestLegalStateWords|TestLegalState|TestShipNameRule|TestShipIdentity|TestStoredShipNames|TestNeeds|TestStoredStationWalk|TestEngineeringInputsCarryNoSideFileWarning)$'`. The output has a `--- PASS:` line for each of the eight tests and for every subtest named in criteria 1, 5, 11, 12 and 13, each under its own test; for `TestStoredShipNames/from_the_list`, `/from_a_loadout` and `/no_name`; and no `--- FAIL` line.
7. Run `go test ./internal/statetools -count=1 -v -run '^(TestWarningWording|TestLegalStateWarningHoldsNoWord|TestLegalStateTextsNameEveryWord|TestLegalStateIsPassedOn|TestShipWithNoName|TestCommanderStatusBuildsOutput|TestShipTextsSayWhatANameAndAnIdentAre|TestDescriptionNamesWhatLeavesThePC|TestDescriptionRules|TestStoredDescriptionsSayStationsAreReadBackFor|TestWarningsEndWithTheirPartsAction|TestEveryStateDescriptionSharesTheEnvelopeSentence|TestLargestAnswerFitsBudget|TestOnlyListedFieldsReachTheModel)$'`. The output has a `--- PASS:` line for each of the fourteen tests; for every subtest named in criteria 3, 4, 6, 7 and 14; for `TestWarningWording/legal_state_not_listed`; for thirteen subtests of `TestEveryStateDescriptionSharesTheEnvelopeSentence`; and for fifteen subtests of `TestLargestAnswerFitsBudget`. There is no `--- FAIL` line. Record in the results the lines `largest answer:` of `TestLargestAnswerFitsBudget/commander_status`, `/ship_cargo`, `/stored_ships`, `/stored_modules` and `/engineering_plan`.
8. Run `go test ./internal/journal/... ./internal/scenarios ./internal/app ./internal/livecheck -count=1 -v -run '^(TestBuildersWriteAnEmptyNameAndIdent|TestStoredJournalsMatchTheirBuilders|TestLiveChecks|TestLiveChecksNeverCarryAValue|TestShipWithNoNameThroughTheReader|TestStoredThingsNameTheirStations|TestToolSchemasMatchGolden|TestScenarios|TestLiveStationsLogic|TestLiveSymbolsLogic)$'`. The output has a `--- PASS:` line for each of the ten tests; for the six subtests of `TestBuildersWriteAnEmptyNameAndIdent`; for the cases of `TestLiveChecks` named in criterion 10; for every subtest named in criteria 9 and 15 under both `/newest` and `/older`; for the eight subtests of `TestLiveStationsLogic`; and for `TestLiveSymbolsLogic/legal_state_not_listed` and `/legal_state_listed`. There is no `--- FAIL` line.
9. Run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/ internal/app/testdata/scenarios/`. It prints exactly five lines, each starting with `M`, and each names a schema: `commander_status.json`, `ship_cargo.json`, `ship_loadout.json`, `stored_modules.json` and `stored_ships.json`. No scenario output changed. Then run `git diff --exit-code origin/feat/searches -- internal/scenarios/testdata internal/spansh/testdata`. It exits 0 and prints nothing: no stored journal folder and no recorded answer changed.
10. Run `grep -rn --exclude='*_test.go' -e "empty when it has none" -e "such as Clean or Wanted" -e "ident the player gave" -e "which the player chose" -e "name and ident the player gave" -e "named only when the journal has named it" -e "named only when a journal line has named its market" internal/commander internal/statetools internal/app CLAUDE.md README.md docs/features.md`. It prints nothing (`grep` exits 1 here, which is expected). Test files are left out, because a test that asserts the words are gone holds them. Before this cycle the same command prints about thirty lines (31 on `c48ba52`), from `internal/statetools`, `internal/commander`, the golden schemas and `docs/features.md`.
11. Run `git diff --exit-code origin/feat/searches -- internal/app/app.go`. It exits 0 and prints nothing: the server instructions and the wiring did not change.
12. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `git diff --exit-code origin/feat/searches -- internal/archtest/rules_test.go`. It exits 0 and prints nothing: no import rule changed. Then run `go test -cover ./internal/searchtools ./internal/search ./internal/spansh ./internal/upstream ./internal/toolkit ./internal/commander ./internal/journal ./internal/gamedata ./internal/engineering ./internal/statetools ./internal/match`. Each of the eleven lines reports coverage of 85.0% of statements or more. Then run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -count=1 -run '^(TestProcess|TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestSearchLiveTestLeavesStateScenariosOut)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including one `…_answers` subtest for each of the twenty tools, and for the three other tests named. There is no `--- FAIL` line.
13. Run `go test ./internal/livecheck -count=1 -run '^(TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers|Ranks|Missions|StoredShips|Power|Stations)|TestReplay(StoredModules|Loadout|Materials|Recipes|Rolls))$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for each of the sixteen tests and for `TestLiveSymbols/legal_states`, and no `--- SKIP` line. The line that starts `live read:` has `dropped=0` and `unreadable=0`. In each line that starts `replay`, `cases=` is followed by a number above 0 and `matched=` by the same number. There is one line that starts `live stations:` and one that starts `live power:`. Record every `live` and `replay` line in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
14. Run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. Reads the real journal folder through the built program. The output has a `--- PASS:` line for each of the twenty-four state scenarios (`CS1` to `CS3`, `SL1` to `SL4`, `PR1`, `MA1` to `MA3`, `CG1`, `CG2`, `EN1` to `EN3`, `EP1`, `EP2`, `TR1`, `MI1`, `RK1`, `UV1`, `SS1`, `SM1`) and no `--- SKIP` line. Each has a line that starts `live state:` and ends in `pass`. If the output has the words `journal folder not found`, this step could not run; it has not failed.
15. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Rules and traps". If the test says the journal folder was not found, this step could not run; it has not failed.
16. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
17. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`.
18. Run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
19. Run `grep -c "^| [A-Z]\{1,2\}[0-9] |" docs/acceptance-questions.md`. It prints `50`. Then run `grep -c "PassengerWanted" docs/features.md`. It prints `1` or more. Then run `grep -ci "no name" docs/features.md`. It prints `1` or more. Then run `grep -c "TestLiveStations" CLAUDE.md internal/livecheck/doc.go`. Each of the two lines ends in a number above 0.
