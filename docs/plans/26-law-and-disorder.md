# Cycle 26: Say what the game is after update 4.5.0.0, where the update notes settle it

**Promote:** yes — every change makes an answer or a text true of the game as it is now, and none leaves a half-built thing a user can reach.

## Goal

The game's update 4.5.0.0, "Law & Disorder", was released on 2026-12-09. This cycle changes what Frontier's update notes and Spansh's data settle. What needs a journal of the new build is a later cycle's.

1. `find_stations` no longer offers Interstellar Factors, which the game removed, and offers the Record Cleaner.
2. `find_systems` knows the three criminal security levels, and says what `anarchy` means now.
3. `engineers`, `engineering_plan` and `material_trade` treat a kind of module the game removed, today the Kill Warrant Scanner, as removed.
4. `stored_modules` no longer says whether a module is hot.
5. Acceptance question S3 asks for the nearest Record Cleaner, and a new question, Y5, asks for systems of a criminal security level.

The decisions are in `docs/decisions.md`, "The Law & Disorder update: what changes now" (2026-12-09).

## Read first

- `CLAUDE.md`, whole.
- `docs/decisions.md`, the entry named above.
- `docs/research/law-and-disorder-impact.md`, sections 1, 3.0, 3.1, 3.3, 3.4 and 3.5, and the second check in `docs/research/verification/law-and-disorder.md`.
- `internal/search/vocab.go`: `StationService`, `AllStationServices`, `Security`, `AllSecurities`. `internal/search/vocab_test.go`: `TestClosedSetsAreStable`.
- `internal/spansh/vocab.go`: `serviceNames`, `securityNames` and the comment above it. `internal/spansh/decode.go`: how a row's services and security are read. `internal/spansh/spansh.go`: the rule that no value is written into a request unless Spansh's own list for its field holds it.
- `internal/spansh/live_test.go`: `TestLiveValueLists` and `TestLiveSystemLists`, which already require every mapped string to be in Spansh's list today.
- `internal/spansh/testdata/replay/replay.json` and one set of `internal/scenarios/testdata/`, for how a recorded answer is recorded, trimmed and described.
- `internal/searchtools/stations.go` and `systems.go`: the descriptions and schema texts.
- `internal/scenarios/scenarios.go`: scenarios S3 and Y2, and `check.go`.
- `internal/gamedata/groups.go`: `moduleGroups` and `groupAbbreviations`, the one table kept in code today.
- `internal/statetools/engineers.go`: `engineersQueryOf` and `engineersOut`. `internal/statetools/planentries.go`: `resolvePlanEntry`. `internal/statetools/engineeringplan.go`: `entryErrorText`. `internal/statetools/fitted.go`: `oneKind`. `internal/statetools/storedmodules.go`.

These do not change: `internal/journal`, `internal/commander`, `internal/engineering`, `internal/livecheck`, `internal/match`, `internal/upstream`, `internal/toolkit`, `internal/config`, `internal/archtest/rules_test.go`, and every file under `internal/gamedata/data/`.

## Builds on

Written against `feat/searches` at the commit that records the decisions named above. Its code is that of `a21b7b0`, cycle 25.

Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

## What was measured

All on 2026-12-09, by Claude, against the real Spansh and the code at `a21b7b0`. Times are UTC.

| What | How | Result |
|---|---|---|
| Frontier's update notes of 4.5.0.0 | Read whole in a browser, 16:55 | Interstellar Factors removed. The Kill Warrant Scanner removed from the game. Hot modules no longer exist; notoriety is on the ship. Seven security levels: high, medium, low, un-policed, and low, medium and high criminal. Record Cleaners only in some systems of medium or high criminal security; crimes of tiers 4 and 5 are cleared at one, and a ship's notoriety is removed there. Nothing about the journal. |
| Spansh's list of station services | `GET /api/stations/field_values/services`, 16:57 | 43 names. It holds "Interstellar Factors Contact" and `UnderworldContact`. |
| Stations with `UnderworldContact` | Station search, filter in the adapter's shape, about 17:15 | 57 stations in 43 systems, none listing Interstellar Factors. 54 are in a system of medium or high criminal security; 3 in a system Spansh had not updated since before the release. |
| The request scenario S3 would send, with `UnderworldContact` in place of "Interstellar Factors Contact" | `POST /api/stations/search`, reference system Deciat, 17:26 | 51 stations. The nearest is 56.6 ly from Deciat. |
| Interstellar Factors in Spansh's stations | Station search by update time, eight kinds of port | Updated in the 16.5 hours before the downtime: 2,284 of 5,375 ports list it. Updated between 14:30 and 17:00: 14 of 1,181. |
| Spansh's list of security levels | `GET /api/systems/field_values/security`, 16:57 | `Anarchy`, `High`, `Low`, `Medium`, `$GALAXY_MAP_SECURITY_low_criminal;`, `$GALAXY_MAP_SECURITY_medium_criminal;`, `$GALAXY_MAP_SECURITY_high_criminal;`. No un-policed value. |
| Systems by security | System search, 17:00 | Low criminal 59, medium criminal 31, high criminal 25. Inhabited systems with the government "Anarchy": 115 with a criminal level, 8,230 still with "Anarchy". Of those updated after 14:30: 114 with a criminal level, none with "Anarchy". |
| The request scenario Y5 would send | `POST /api/systems/search`, reference system Sol, the three raw values, 17:26 | 2 systems within 50 ly, 22 within 100 ly, 48 within 150 ly. |
| Spansh's list of governments | `GET /api/systems/field_values/government`, 16:57 | 13 names; "Anarchy" among them, no "Criminal". |
| Where the removed service is named in the code | `grep` at `a21b7b0` | 16 Go files, 13 of them test files, and 27 JSON files under `testdata`. Eight of the JSON files are request bodies: four golden bodies of `internal/spansh`, one of `internal/app`, the one of scenario S3, and two under `requests/raw/` that were sent by hand to record negative cases. |
| The recorded lists of security levels | `grep` at `a21b7b0` | Every recorded list holds `$GALAXY_MAP_SECURITY_low_criminal;` and neither of the other two raw values. The fixture `junk_security.json` uses that value as its unknown one. |
| The lengths of the descriptions the cycle touches | The golden schemas | `find_stations` 1,799 characters, `find_systems` 3,147, `engineers` 2,199, `engineering_plan` 3,192, `stored_modules` 3,160. The limit is 4,000. |
| The Record Cleaner from Sol | A reviewer's station search, 17:46 | The nearest is 47.9 ly from Sol, and 71 are within 500 ly. Only 3 stations within 200 ly have both a Record Cleaner and a black market, the nearest at 80.8 ly. |
| The same lists and requests, again | Fetched and sent again, 22:50 | No list had changed: the same 43 services, `UnderworldContact` still raw and "Interstellar Factors Contact" still listed; the same seven security values; no new government, ship or module name. The counts had grown: 311, 91 and 61 systems of low, medium and high criminal security; 212 stations with `UnderworldContact`; 25 of the 4,339 ports updated since 14:30 list Interstellar Factors. Scenario S3's request found 173 stations, the nearest 38.8 ly from Deciat. Scenario Y5's request found 87 systems. |
| A trial build | A reviewer, in a throwaway worktree at `37eb392`: the two lists changed, their Spansh names added, `hot` dropped from the answer, a trial `gamedata.RemovedIn` and the two refusals | The tests that failed are the ones "Rules and traps" lists, and no other. The two refusals broke no test. `gamedata.RemovedIn` collides with no name. With the new names mapped, `TestLiveValueLists` and `TestLiveSystemLists` passed against the real Spansh. The largest `find_systems` answer is 38,614 of 45,000 characters. |

## What changes

| Path | What happens |
|---|---|
| `internal/search/vocab.go` | `interstellar_factors` leaves the services and `record_cleaner` joins them. Three security levels join the four. |
| `internal/search/*_test.go` | The tests that pin the two lists change. The tests that used the removed service as their example use another. |
| `internal/spansh/vocab.go` | The mappings of the new service and the three new levels, and the comment above `securityNames`. |
| `internal/spansh/*_test.go`, `internal/spansh/testdata/replay/` | Tests and golden requests that sent the removed service send another (contract 1.6). The recorded lists of station services gain `UnderworldContact`. The recorded lists of security levels keep the raw value they hold and gain the two they lack and one made-up value (contract 2.3). Two searches are recorded new (contract 7.2). The manifest says what was recorded and what was edited by hand. |
| `internal/searchtools/stations.go`, `systems.go`, their tests | The texts of contract 3. |
| `internal/scenarios/scenarios.go`, `check.go` if a rule is missing, `scenarios_test.go`, `internal/scenarios/testdata/S3/`, `internal/scenarios/testdata/Y5/` (new) | S3 as contract 6 gives it, Y5 new, each with a set recorded from the real Spansh. |
| `internal/gamedata/groups.go` or a new file beside it, and a test | The kinds of module the game has removed (contract 4). |
| `internal/statetools/engineers.go`, `planentries.go`, `engineeringplan.go`, `storedmodules.go`, a helper, their tests | Contracts 4 and 5. |
| `internal/app/testdata/schemas/` | Exactly five golden schemas change: `find_stations.json`, `find_systems.json`, `engineers.json`, `engineering_plan.json`, `stored_modules.json`. |
| `internal/app/testdata/scenarios/` | `S3.json` changes, `Y5.json` is new, and each scenario output that shows a stored module loses `hot`. |
| `internal/app/*_test.go`, `internal/app/testdata/replay/`, `cmd/elite-mcp/*_test.go` | Whatever named the removed service: `e2e_test.go`, `current_system_e2e_test.go`, the golden request `requests/ignored_filter.json`, and the recorded list `responses/services.json` if its test asks for the Record Cleaner. |
| `docs/acceptance-questions.md` | S3 reworded as contract 6 gives it. Y5 added. 51 questions. |
| `docs/features.md` | The services of `find_stations`, with the Record Cleaner by that name and without Interstellar Factors; the security levels of `find_systems`, with the three criminal ones; the example question that names Interstellar Factors; and what `engineers` and `stored_modules` no longer say. |
| `CLAUDE.md` | The package layout: `gamedata` owns the list of removed kinds and names `RemovedIn`; `statetools` leaves a removed kind out of `engineers`, refuses it in a plan, and shows no `hot` for a stored module. |

Nothing else changes. No file under `internal/gamedata/data/` changes: the Kill Warrant Scanner keeps its module row, its five rows of who works on what and its six blueprint rows.

## Contracts

The names fixed here are `search.ServiceRecordCleaner`, `search.SecurityLowCriminal`, `search.SecurityMediumCriminal`, `search.SecurityHighCriminal`, `gamedata.RemovedIn`, the scenario ids S3 and Y5, the case names `RecordCleaner` and `CriminalSecurity` of contract 7.2, and the test names of the acceptance criteria. Every other name is the implementer's choice.

An implementer may change a contract when the code or Spansh demands it, and then says what changed and why in the pull request.

### 1. The station services

1. `interstellar_factors` is no longer a station service: the constant, its place in `AllStationServices` and its Spansh name are removed. <!-- PROTECTED --> The decision (owner, 2026-12-09): the game removed the service, so the tool must not offer it.
2. `search.ServiceRecordCleaner` has the value `record_cleaner`. `AllStationServices` stays in alphabetical order of the values, so it comes after `pioneer_supplies` and before `redemption_office`. There are still 18 services.
3. Its Spansh name is `UnderworldContact`, written exactly so. A comment says that the name is Spansh's raw value and that EDDI and EDDiscovery read it as the Record Cleaner. <!-- PROTECTED --> The decision (owner, 2026-12-09): the service is added now, on that reading.
4. No request the program builds names "Interstellar Factors Contact", and no golden request body that a test compares the program's requests with holds the string. The two bodies under `internal/spansh/testdata/replay/requests/raw/`, which were sent by hand to record negative cases, keep it.
5. A recorded answer may still hold "Interstellar Factors Contact", on a row or in a list of services, because Spansh still sends it. A row that lists it decodes without that service and with its other services, by the existing rule that a service the adapter does not know is left out. A test shows it with that very string.
6. A test that used the removed service only as its example of a service filter, and needs every recorded row to pass, uses a service every one of its recorded rows already holds, so that the recorded answer stays as it is, or its answer is recorded again. Either way a search of the golden set must still return rows from the real Spansh (step 13). A test that shows an ignored filter being caught needs the opposite, a service some recorded row lacks: `TestIgnoredFilterIsCaught` of `internal/spansh` and `TestIgnoredFilterEndToEnd` of `internal/app` ask for `record_cleaner`, which no recorded row holds, under a golden request of their own. Today three tests of `internal/spansh` share one golden request, and no one service serves all three. Where a test sends `record_cleaner`, the recorded list of station services it reads gains `UnderworldContact`, by hand or by recording the list again. A test, a helper or a golden file named for the removed service is renamed for what it now holds.

### 2. The security levels

1. Three levels join the four: `search.SecurityLowCriminal` with the value `low_criminal`, `search.SecurityMediumCriminal` with `medium_criminal`, and `search.SecurityHighCriminal` with `high_criminal`. `AllSecurities` returns `anarchy`, `low`, `medium`, `high`, `low_criminal`, `medium_criminal`, `high_criminal`, in that order. Its comment, which says the order runs from none to the highest, is reworded to fit.
2. Their Spansh names are the raw values `$GALAXY_MAP_SECURITY_low_criminal;`, `$GALAXY_MAP_SECURITY_medium_criminal;` and `$GALAXY_MAP_SECURITY_high_criminal;`, each with its `$` and its `;`. The comment above `securityNames`, which calls such values junk that is never sent, is reworded: the three are the game's criminal levels, as Spansh has them today.
3. A row with one of the three values decodes with its level. A row with a value the adapter does not know still decodes with no security: the rule stays, on one made-up value that starts with `$GALAXY_MAP_SECURITY_`, as `TestJunkSecurityValuesAreNeverSent` requires of an unmapped value. The made-up value takes the place of `$GALAXY_MAP_SECURITY_low_criminal;` in the fixtures named `junk_security.json`, the raw request and its answer, and in that test's own list of unknown values, in place of the two it names today. The recorded lists of security levels keep `$GALAXY_MAP_SECURITY_low_criminal;`, which is now mapped, and gain the two raw values they lack and the made-up one.
4. `anarchy` keeps its name and its Spansh name, "Anarchy". <!-- PROTECTED --> The decision (owner, 2026-12-09): Spansh still names the level so, and no un-policed value is in its list.
5. The output field `government` is Spansh's own word and is passed on as before. Nothing is said of it.

### 3. The texts of the two search tools

Each statement below is held by a test. The new sentences go in the two tools' descriptions, not in a schema text: a schema text is a struct tag and cannot hold a constant.

1. `find_stations` says, in its description: the game's update 4.5.0.0 of December 2026 removed Interstellar Factors, so no service of that name can be asked for; and `record_cleaner` is the Record Cleaner, the contact that clears the most serious bounties and a ship's notoriety, found only in some systems of medium or high criminal security. The text writes the removed service as Interstellar Factors, in English, never as `interstellar_factors`.
2. `find_systems` says, in its description: `anarchy` is the level of a system with no police, which the game calls un-policed since its update 4.5.0.0 of December 2026; that update gave inhabited Anarchy systems one of the three criminal levels; and Spansh's data gives a system its new level when a player next visits it, so an inhabited system nobody has visited since may still be listed as `anarchy`.
3. Neither text says that every inhabited system has changed, that a Record Cleaner is in every criminal system, or what a criminal level does to a player.
4. The texts of `find_systems`' output field `security` stay true as they are: the level is absent when Spansh gives none, or one the server does not know.
5. Every description stays within 4,000 characters.

### 4. A kind of module the game has removed

1. `gamedata` owns the fact. It holds one list, in code, of the kinds of module the game has removed, each with the update that removed it. Today it has one entry: `kill_warrant_scanner`, removed in `4.5.0.0`. `gamedata.RemovedIn(g ModuleGroup) (update string, ok bool)` answers for one kind. A comment names the source: Frontier's update notes of 4.5.0.0.
2. The tables keep every row of a removed kind, and `ModuleByCode`, `FindModule`, `FindModuleGroup`, `FindModuleGroups`, `ModuleGroupNamed`, `OffersOf`, `OffersFor`, `BlueprintByJournal`, `BlueprintsFor` and `FindBlueprint` answer for it as before. <!-- PROTECTED --> The decision (owner, 2026-12-09): the rows stay, because journal lines inside the look-back still name the module, and the removal is one fact beside them.
3. `statetools` words it, once, in one helper that `engineers` and the plan entries share. The sentence names the kind by its English name and the update, and says the game removed it.
4. `engineers`: the list of what a named engineer works on leaves out a removed kind, so no warning about a pair in doubt of that kind is added. `offers` with a word that names a removed kind is refused with the helper's sentence and the words that no engineer works on it now. A word that names several kinds is refused as today.
5. `engineering_plan`, and `material_trade` with a plan: an entry whose kind is removed is refused, whether `module_kind` names the kind or `fitted_module` names a fitted module of it. The check is made in `resolvePlanEntry`, once the kind is known and before the blueprint is looked up, as a typed error that `entryErrorText` words with the entry, the helper's sentence and the words that it cannot be engineered. `engineering` does not change and learns nothing of removed kinds.
6. `ship_loadout`, `stored_modules` and `material_trade` without a plan do not change for a removed kind: they show what the journal recorded, a Kill Warrant Scanner by its name among it.
7. The descriptions of `engineers` and `engineering_plan` each say that a kind of module the game has removed is not offered, and name the removed kinds and their update from `gamedata`'s list, not from a literal, so that the sentence stays true when the list grows. The schema texts of a plan entry do not change, so the schema of `material_trade` does not change.

### 5. `hot` of a stored module

1. The answer of `stored_modules` has no `hot`, and no text of the tool speaks of a hot module.
2. `journal` and `commander` go on reading and holding the value, and the stored-module replay of `livecheck` goes on comparing it. <!-- PROTECTED --> The decision (owner, 2026-12-09): what the journal of the new build writes is not known, and the later cycle decides it.
3. `stored_ships` keeps its `hot` and its text.

### 6. The scenarios

1. S3. Question: "Where is the nearest Record Cleaner to Deciat? I do not want a fleet carrier." <!-- PROTECTED --> The decision (owner, 2026-12-09). Tool `find_stations`, arguments `{"reference_system": "Deciat", "services": ["record_cleaner"]}`. It wants rows. Its check: rows in order of distance, each with `record_cleaner` among its services, none a fleet carrier.
2. Y5. Question: "Which systems within 100 ly of Sol have a criminal security level?" Tool `find_systems`, arguments `{"reference_system": "Sol", "max_distance_ly": 100, "security": ["low_criminal", "medium_criminal", "high_criminal"]}`. It wants rows. Its check: every system has one of the three levels and is at most 100 ly away.
3. Each has a set of answers recorded from the real Spansh by sending the requests the program builds, then trimmed by hand, as the note of each existing set describes. The note of each new set says when and how.
4. `docs/acceptance-questions.md` holds 51 questions: S3 with its new words and what it exercises, and Y5 after Y4.

### 7. The live checks

1. `TestLiveValueLists` and `TestLiveSystemLists` already require every mapped string to be in Spansh's list. With the new mappings they also hold `UnderworldContact` and the three raw values, and they no longer ask for "Interstellar Factors Contact". They need no new assertion.
2. `stationCases` and `systemCases` of `internal/spansh` are the searches its golden tests replay and its live tests send. `stationCases` gains the case `RecordCleaner`: the Record Cleaner within 100 ly of Sol. `systemCases` gains the case `CriminalSecurity`: the three criminal levels within 100 ly of Sol. Each is appended at the end of its list, because other tests take a case by its place in the list. Each has a golden request and an answer recorded from the real Spansh, trimmed and described as the others are.
3. `TestLiveScenarios` asks S3 and Y5 of the built program.

## Rules and traps

- No test, rule or Validation step is weakened to get a pass.
- **The one live failure this cycle fixes.** If a live step fails because Spansh's list no longer holds `UnderworldContact` or one of the three raw security values, and holds a new name that plainly stands for it, Spansh has renamed it. Then map the new name, change the recorded lists and golden requests to it, and say so in the pull request. Any other live failure that the real Spansh causes is reported, not worked around.
- **Tests that fail on purpose.** A reviewer's trial build found these, and no other:
  - `search`: `TestClosedSetsAreStable/StationService` and `/Security`; `TestVerifyStationsRejects/missing_required_service`.
  - `searchtools`: `TestFindStationsBuildsQuery/services`.
  - `spansh`: `TestEveryDomainValueIsMapped/StationService` and `/Security`; `TestFilterBuilders/Services`; `TestStationRequestsMatchGolden/InterstellarFactors` and `/TwoServices`; `TestIgnoredSearchAdditionIsCaught/station_name` and `/stations_reference_system_only`; `TestMissingMappedValueStopsSearch/services`; `TestIgnoredFilterIsCaught`; `TestUnorderedResultIsCaught`; `TestDecodeSystems/JunkSecurityDecodesAsEmpty`; `TestDecodeSystemValueLists/security`; `TestJunkSecurityValuesAreNeverSent`.
  - `statetools`: `TestStoredModulesBuildsOutput/no_filter`, `/engineered` and `/code_in_no_table`.
  - `app`: `TestScenarios/S3` and `TestScenarios/SM1`, each under `newest` and `older`; `TestIgnoredFilterEndToEnd`; `TestToolSchemasMatchGolden` for `find_stations`, `find_systems` and `stored_modules`, and for `engineers` and `engineering_plan` once their descriptions change.
  - Before any test runs, eight test files stop compiling once the constant is gone: `normalize_test.go` and `verify_test.go` of `internal/search`; `stations_test.go` of `internal/searchtools`; `filters_test.go`, `helpers_test.go` and `stations_test.go` of `internal/spansh`; `e2e_test.go` and `current_system_e2e_test.go` of `internal/app`. `go vet` reports only the first of each package.
  - `TestChecks` of `internal/scenarios` fails once S3's arguments change. Nothing counts the scenarios or pins their ids.
- **Tests that must pass unchanged:** `TestTableIntegrity`, `TestEngineerOffers`, `TestFindModuleGroups` and `TestModuleGroupNamed` of `gamedata`; every test of `internal/journal`, `internal/commander`, `internal/engineering` and `internal/livecheck`.
- **Recorded files.** A recorded answer is edited by hand only where this plan says so (contracts 1.6 and 2.3), and the manifest that lists it says what was edited. A recorded row keeps the services Spansh sent, the removed one among them. Swapping the Record Cleaner into the old searches in place does not work: from Sol there is none within 15 ly, and almost none with a black market (see "What was measured").
- **Recording.** A set is recorded with the User-Agent the existing notes name, by the requests the program builds. Nothing from the journal folder is sent anywhere. The recorded files hold what Spansh publishes about systems and stations, and nothing of the player.
- **Budgets.** `TestDescriptionRules` holds each description to 4,000 characters. `engineering_plan` is the nearest to it, at 3,192 today, and `find_systems` has 852 characters of room for the sentences of contract 3.2. `TestLargestAnswerFitsBudget` of both tool packages must pass. In `searchtools` it builds its `find_systems` rows with the longest security level, which is `medium_criminal` after this cycle, so that it still measures the largest answer. `stored_modules` loses a field and gains none.
- **A removed kind is not an unknown kind.** A word that names the Kill Warrant Scanner is found by `oneKind` as today. The refusal says the game removed it. It does not say no kind has that name, and it offers no closest names.
- **Do not delete what looks unused.** `commander`'s value for a stored module's `hot` has no reader in `statetools` after this cycle. It stays (contract 5.2).
- **The privacy guard.** A `guard:` line with `hits` above 0 stops the work for the owner. No agent edits, deletes or rewrites anything to clear it.
- **The shell.** Every `go build`, `go test` and fuzz run is in the foreground with a timeout of 600000 ms. No `go test -race`.
- **The owner's copy.** `elite-mcp-stable.exe` may be running. Leave it alone.

## Out of scope

- Everything that needs a journal of the new build: the `Hot` keys in `journal` and `commander`, `hot` of `stored_ships`, the legal state words and the texts about them, the sentence of `unclaimed_vouchers` about a broker's cut, and whether a death still clears vouchers. The later cycle follows the owner's first session in the new build.
- The wording "the game's documentation lists" nine legal state words. It is corrected with the texts above, in that later cycle.
- Rows for the new modules, the Copperhead's armour and the new power plant. FDevIDs, which the cross-check compares the module table with, has none of them yet.
- A warning on a loadout or a stored module that is of a removed kind. The next login's loadout line and the next list of stored modules drop it.
- Renaming `anarchy`, and an un-policed level. Spansh has neither.
- The government "Criminal". Spansh's word is still "Anarchy", and the server passes Spansh's word on.
- The Administrative Contact and the Syndicate Administrator as services. Spansh's list has no name for either.
- A tool for the player's own fines and bounties.

## Acceptance criteria

| # | Criterion | Held by |
|---|---|---|
| 1 | The services are the 18 of contract 1, in order. | `TestClosedSetsAreStable/StationService` (`search`) |
| 2 | Every service and security level has a Spansh name, and the new ones have the names of contracts 1.3 and 2.2. | `TestEveryDomainValueIsMapped` (`spansh`); `TestTheUpdatesSpanshNames` (`spansh`, new) with the subtests `record_cleaner`, `low_criminal`, `medium_criminal`, `high_criminal` |
| 3 | No golden request names the removed service. | Validation step 7 |
| 4 | A row that lists the removed service decodes without it. | `TestARemovedServiceOfARowIsLeftOut` (`spansh`, new) |
| 5 | The security levels are the seven of contract 2.1, in order. | `TestClosedSetsAreStable/Security` (`search`) |
| 6 | A search for a criminal level sends its raw value, and a row with the raw value shows the level. | `TestCriminalSecurityLevels` (`spansh`, new) with the subtests `sent` and `read` |
| 7 | A security value the adapter does not know is never sent and decodes as none. | `TestJunkSecurityValuesAreNeverSent`, `TestDecodeSystems` (`spansh`) |
| 8 | The two search tools say what contract 3 gives them, and nothing contract 3.3 forbids. | `TestStationTextsAfterTheUpdate`, `TestSystemTextsAfterTheUpdate` (`searchtools`, new); `TestDescriptionRules` |
| 9 | `gamedata` gives the Kill Warrant Scanner as removed in 4.5.0.0, no other kind as removed, and its tables still hold the kind's rows. | `TestRemovedKinds` (`gamedata`, new) with the subtests `kill_warrant_scanner`, `a_kind_not_removed`, `every_removed_kind_is_a_kind`, `tables_keep_their_rows` |
| 10 | `engineers` leaves a removed kind out of a named engineer's list, and refuses it in `offers` with the removal. | `TestEngineersAndARemovedKind` (`statetools`, new) with the subtests `not_listed`, `offers_refused`, `no_warning_for_its_pair` |
| 11 | A plan entry of a removed kind is refused with the removal, by kind and by fitted module, in `engineering_plan` and in `material_trade`. | `TestPlanRefusesARemovedKind` (`statetools`, new) with the subtests `module_kind`, `fitted_module`, `material_trade` |
| 12 | The descriptions of `engineers` and `engineering_plan` name the removed kinds from `gamedata`'s list. | `TestTextsNameTheRemovedKinds` (`statetools`, new) |
| 13 | `stored_modules` shows no `hot` and says nothing of one; `stored_ships` still shows it. | `TestStoredModulesSayNothingOfHot` (`statetools`, new); Validation step 10 |
| 14 | S3 and Y5 pass in process on their recorded answers, on both protocol paths, and their checks can fail. | `TestScenarios/S3/newest`, `/S3/older`, `/Y5/newest`, `/Y5/older` (`app`); `TestChecks`, `TestAllIsComplete`, `TestEveryScenarioHasItsData` (`scenarios`) |
| 15 | The golden set holds the two new searches, and they return rows from the real Spansh. | `TestStationRequestsMatchGolden/RecordCleaner`, `TestSystemRequestsMatchGolden/CriminalSecurity`, `TestLiveStationSearches/RecordCleaner`, `TestLiveSystemSearches/CriminalSecurity` (`spansh`) |
| 16 | The built program answers S3 and Y5 from the real Spansh, and every mapped string is in Spansh's lists. | Validation steps 13 and 14 |
| 17 | The docs say what is built. | Validation step 19 |

A suggested split into parts, as a hint only: (a) the two lists, their Spansh names, the recorded files, the texts of the two search tools, and every test file that names the removed constant, the two of `internal/app` among them, so that the tree compiles; (b) the removed kinds in `gamedata` and `statetools`, and `hot`; (c) the scenarios with their recorded sets, the golden files of `app`, and the docs. Parts (a) and (b) share no file. Part (c) follows both. Each is well specified once this plan is read; (a) touches many test files and recorded files and is where care is needed.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Steps 13 and 14 call the real Spansh API, read-only. They send the name of no system but Sol, Deciat and the systems the scenarios name.
- Steps 15 and 16 read the real journal folder of this PC, read-only. No step sends anything from it anywhere.
- No step changes any shared state.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The journal checks of `internal/livecheck` (`TestLive…` and `TestReplay…` behind `-journal`) are not steps of this cycle, by the owner's decision: step 6 proves the cycle changed nothing they read, and the owner may be playing the game's new build while these steps run, which those checks are expected to flag.
- A step that reads the real journals prints counts and the names of checks and fields only. If one fails, report what it printed. Do not copy any other value from a journal into a result, a comment or a commit.
- The owner's own copy of the server is named `elite-mcp-stable.exe` and may be running. It is not this cycle's, and no step looks for it. Leave it alone.
- This cycle changes no table of `gamedata`, so no step runs the cross-check.
- Step 17 fails if any `elite-mcp.exe` is running on this PC, whoever started it.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `git diff --exit-code origin/feat/searches -- internal/journal internal/commander internal/engineering internal/livecheck internal/match internal/upstream internal/toolkit internal/config internal/gamedata/data internal/archtest/rules_test.go`. It exits 0 and prints nothing: the journal side, the tables and the import rules did not change.
7. Run `grep -rl "Interstellar Factors Contact" internal --include=*.json`. Every path it prints contains `/responses/` or `/requests/raw/`: no golden request names the removed service. Then run `grep -rn "ServiceInterstellarFactors" internal cmd --include=*.go`. It prints nothing (`grep` exits 1 when it prints nothing, which is expected). Then run `grep -c "interstellar_factors" internal/app/testdata/schemas/find_stations.json`. It prints `0`. Then run `grep -c "record_cleaner" internal/app/testdata/schemas/find_stations.json`. It prints `1` or more.
8. Run `go test ./internal/search ./internal/spansh -count=1 -v -run '^(TestClosedSetsAreStable|TestEveryDomainValueIsMapped|TestTheUpdatesSpanshNames|TestARemovedServiceOfARowIsLeftOut|TestCriminalSecurityLevels|TestJunkSecurityValuesAreNeverSent|TestDecodeSystems|TestSystemRequestsMatchGolden)$'`. The output has a `--- PASS:` line for each of the eight tests, for `TestClosedSetsAreStable/StationService` and `/Security`, for `TestSystemRequestsMatchGolden/CriminalSecurity`, and for every subtest named in criteria 2 and 6. There is no `--- FAIL` line. Then run `go test ./internal/spansh -count=1 -v -run '^(TestStationRequestsMatchGolden|TestDecodeSystemValueLists)$'`. The output has a `--- PASS:` line for both tests and for `TestStationRequestsMatchGolden/RecordCleaner`, and no `--- FAIL` line. Then run `grep -c "low_criminal" internal/app/testdata/schemas/find_systems.json`, and the same for `medium_criminal` and `high_criminal`. Each prints `1` or more.
9. Run `go test ./internal/searchtools -count=1 -v -run '^(TestStationTextsAfterTheUpdate|TestSystemTextsAfterTheUpdate|TestDescriptionRules|TestLargestAnswerFitsBudget)$'`. The output has a `--- PASS:` line for each of the four tests and no `--- FAIL` line. Record in the results the lines `largest answer:` of `TestLargestAnswerFitsBudget`.
10. Run `go test ./internal/gamedata ./internal/statetools -count=1 -v -run '^(TestRemovedKinds|TestTableIntegrity|TestEngineerOffers|TestFindModuleGroups|TestModuleGroupNamed|TestEngineersAndARemovedKind|TestPlanRefusesARemovedKind|TestTextsNameTheRemovedKinds|TestStoredModulesSayNothingOfHot|TestDescriptionRules|TestLargestAnswerFitsBudget)$'`. The output has a `--- PASS:` line for each of the eleven tests and for every subtest named in criteria 9, 10 and 11. There is no `--- FAIL` line. Then run `grep -ci "hot" internal/app/testdata/schemas/stored_modules.json`. It prints `0` (`grep -c` exits 1 when it prints `0`, which is expected). Then run `grep -c '"hot"' internal/app/testdata/schemas/stored_ships.json`. It prints `1` or more.
11. Run `go test ./internal/app ./internal/scenarios -count=1 -v -run '^(TestScenarios|TestToolListIsStatic|TestToolSchemasMatchGolden|TestInstructionsRules|TestChecks|TestAllIsComplete|TestEveryScenarioHasItsData|TestStoredJournalsMatchTheirBuilders)$'`. The output has a `--- PASS:` line for each of the eight tests, and for `TestScenarios/S3/newest`, `TestScenarios/S3/older`, `TestScenarios/Y5/newest` and `TestScenarios/Y5/older`. There is no `--- FAIL` line. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/`. It prints exactly five lines, each starting with `M`, and they name `engineering_plan.json`, `engineers.json`, `find_stations.json`, `find_systems.json` and `stored_modules.json`. Then run `git diff --exit-code origin/feat/searches -- internal/app/testdata/tool_list.json`. It exits 0 and prints nothing: no tool was added, removed or renamed. Then run `ls internal/app/testdata/scenarios | wc -l`. It prints `51`.
12. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `go test -cover ./internal/searchtools ./internal/search ./internal/spansh ./internal/upstream ./internal/toolkit ./internal/commander ./internal/journal ./internal/gamedata ./internal/engineering ./internal/statetools ./internal/match`. Each of the eleven lines reports coverage of 85.0% of statements or more.
13. Run `go test ./internal/spansh -count=1 -run '^TestLive' -v -args -live`. It calls the real Spansh API. The output has a `--- PASS:` line for `TestLiveValueLists`, `TestLiveSystemLists`, `TestLiveStationSearches`, `TestLiveSystemSearches`, `TestLiveStationSearches/RecordCleaner` and `TestLiveSystemSearches/CriminalSecurity`, no `--- FAIL` line and no `--- SKIP` line, and its package line starts with `ok`. If Spansh cannot be reached, this step could not run; it has not failed. If it fails because Spansh renamed a value, see "Rules and traps".
14. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -count=1 -run '^(TestProcess|TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestSearchLiveTestLeavesStateScenariosOut)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, and for the three other tests named. There is no `--- FAIL` line. Then run `go test ./cmd/elite-mcp -count=1 -run '^(TestLiveScenarios|TestLiveFromCurrentSystem|TestLiveRefusedNames)$' -v -args -live -exe=bin/elite-mcp.exe`. It calls the real Spansh API through the built program. The output has a `--- PASS:` line for each of the three tests, for `TestLiveScenarios/S3` and `TestLiveScenarios/Y5`, and for a subtest of `TestLiveScenarios` for each other scenario that names its systems, and no `--- SKIP` line and no `--- FAIL` line. If Spansh cannot be reached, this step could not run; it has not failed. A call that fails once with the words "could not be reached, or is limiting requests" may be run again once.
15. Run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. Reads the real journal folder through the built program. The output has a `--- PASS:` line for each of the twenty-four state scenarios (`CS1` to `CS3`, `SL1` to `SL4`, `PR1`, `MA1` to `MA3`, `CG1`, `CG2`, `EN1` to `EN3`, `EP1`, `EP2`, `TR1`, `MI1`, `RK1`, `UV1`, `SS1`, `SM1`) and no `--- SKIP` line. Each has a line that starts `live state:` and ends in `pass`. If the output has the words `journal folder not found`, this step could not run; it has not failed.
16. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Rules and traps". If the test says the journal folder was not found, this step could not run; it has not failed.
17. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
18. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. Then run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
19. Run `grep -c "^| [A-Z]\{1,2\}[0-9] |" docs/acceptance-questions.md`. It prints `51`. Then run `grep -c "Interstellar Factors" docs/acceptance-questions.md`. It prints `0` (`grep -c` exits 1 when it prints `0`, which is expected). Then run `grep -n "Interstellar Factors" docs/features.md`. It prints nothing, or only lines that say the game removed the service. Then run `grep -c "Record Cleaner" docs/acceptance-questions.md docs/features.md`. Every line it prints ends in a number of `1` or more. Then run `grep -ci "criminal" docs/features.md`, then `grep -c "RemovedIn" CLAUDE.md`. Each prints `1` or more.
