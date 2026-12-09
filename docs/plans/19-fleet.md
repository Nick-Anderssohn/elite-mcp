# Cycle 19: Fleet — `stored_ships`, `stored_modules`

**Promote:** yes — the last two state tools; the eighteen earlier tools keep their behaviour, their schemas and their answers.

## Goal

Claude can answer "where are my ships stored?" and "do I have a 5A frame shift drive in storage, and where?".

The game never writes either list at a login. It writes the list of stored ships when the player opens a shipyard, and the list of stored modules when the player opens outfitting. So each list is found by the walk back, in whichever file last held one, and then brought up to date with every line since that stores, retrieves, buys, sells or moves a ship or a module.

Whether those rules are right is judged by the game: each list the game writes later must equal the list the server held just before it. Both tests run against the real journals.

## Read first

- `CLAUDE.md`.
- `docs/plan-milestone-2.md`: sections 4, 5.3 (the walk back), 5.4 ("Stored ships and stored modules"), 10 and 11 (with the table of what each replay compares).
- `docs/research/ed-mcp-journal-handling.md`, section 11: the table of rules for stored modules, and the evidence under it. It is the starting specification. Write the rules in our own words and our own code; copy nothing.
- `docs/research/live-game-test.md`, section 3: when the game writes each list, and what a swap in outfitting writes.
- `docs/research/reference-data-sources.md`, section 6.2: ships bought pre-built.
- The code this cycle builds on: `internal/commander` (the needs and the walk back; the loadout as patched, with what is "not known"; the ship's identity and the display name remembered for each type of ship; the place the player is at; the state exported for a replay), `internal/journal` (the decode table; the module lines cycle 13 already decodes), `internal/gamedata` (module names; `BlueprintByJournal`), `internal/statetools` (`plotted_route` for a paged answer; `ship_loadout` for a module row), `internal/livecheck` (the loadout replay, as the model).

## Builds on

Everything merged through cycle 18. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

Before this cycle the server offers eighteen tools and `docs/acceptance-questions.md` holds forty-six questions. If the merged code has other counts, the code is right and this plan's numbers move with it.

## What changes

| Path | What it is |
|---|---|
| `internal/commander` | Stored ships and stored modules: two parts of the state, two questions, two needs. The names of the stations the journal has named, by market id. New warning kinds. |
| `internal/journal` | Decoder rows for the two lists and for the ship and module lines that change them. Two existing events gain fields. |
| `internal/journal/journaltest` | Builders for the new lines. |
| `internal/statetools` | The tools `stored_ships` and `stored_modules`. |
| `internal/scenarios` | Scenarios SS1 and SM1, with one hand-built folder. |
| `internal/app` | The server instructions name the two tools. Tests and golden files. |
| `internal/livecheck` | The stored-module replay and the stored-ship check. The module subtest of the symbol check also reads stored modules. |
| `cmd/elite-mcp` | Tests only. |
| `docs/acceptance-questions.md` | Sections `stored_ships` (SS1) and `stored_modules` (SM1). |
| `docs/features.md` | The status rows for stored ships and stored modules say "Built"; sections for the two tools. |
| `README.md` | The tool list gains the two tools. |
| `CLAUDE.md` | The commands section names the new replay and check. |

No new package, no new import and no new table, so the `archtest` table does not change. On 2026-12-05 every module code in the build PC's journals, the stored-module lists among them, was in EDDI's list, so no row is expected to be added to the module table. If a code is missing all the same, its row comes from EDDI by the rules of cycle 13, and `TestTableIntegrity/modules` covers it; the FDevIDs cross-check of cycle 13 is not run again here.

## Contracts

No later cycle is written against this one. The contracts here are the rules of state and what the tools promise the model.

The rules marked `PROTECTED` are decisions. No change in this or a later cycle may weaken them.

### `internal/journal` and `internal/commander`: new lines

Key names are the game's. Those of `ShipyardSell`, `ShipyardTransfer`, `SellShipOnRebuy` and `ModuleBuyAndStore` come from the journal manual: the build PC holds no such line. Nor does it hold a `ModuleStore` or a `MassModuleStore`, which cycle 13 decoded from the manual.

| Journal line | Event | Fields kept |
|---|---|---|
| `StoredShips` | `StoredShipsListed` | `StationName`, `StarSystem`, `MarketID`; for each of `ShipsHere`: `ShipID`, `ShipType`, `ShipType_Localised`, `Name`, `Value`, `Hot`; for each of `ShipsRemote`: those, and `StarSystem`, `ShipMarketID`, `TransferPrice`, `TransferTime`, `InTransit` |
| `StoredModules` | `StoredModulesListed` | `StationName`, `StarSystem`, `MarketID`; for each of `Items`: `Name`, `StorageSlot`, `StarSystem`, `MarketID`, `TransferCost`, `TransferTime`, `Hot`, `InTransit`, `EngineerModifications`, `Level`, `Quality` |
| `ShipyardSwap` | the cycle 12 event, extended | also `StoreShipID`, `StoreOldShip`, `SellShipID`, `MarketID` |
| `ShipyardBuy` | `ShipBought` | `ShipType`, `StoreShipID`, `StoreOldShip`, `SellShipID`, `MarketID` |
| `ShipyardSell` | `ShipSold` | `SellShipID`, `MarketID` |
| `SellShipOnRebuy` | `ShipSold` | `SellShipId` |
| `ShipyardTransfer` | `ShipTransferStarted` | `ShipID`, `ShipType`, `TransferTime`, `MarketID` |
| `ShipRedeemed` | `ShipRedeemed` | `ShipType`, `ShipType_Localised`, `NewShipID` |
| `ModuleSellRemote` | `StoredModuleSold` | `StorageSlot`, `SellItem` |
| `FetchRemoteModule` | `StoredModuleFetched` | `StorageSlot`, `StoredItem`, `TransferTime` |
| `ModuleBuyAndStore` | `ModuleBoughtIntoStorage` | `BuyItem`, `MarketID` |

- The module lines of cycle 13 (`ModuleBuy`, `ModuleStore`, `MassModuleStore`, `ModuleRetrieve`) already carry what this cycle needs: the market, the module stored or retrieved, its engineering and whether it is hot. They get no new event.
- The events that say the player has docked keep the station's market id, if an earlier cycle did not.
- An optional field may be absent on any of these lines. A list entry in transit has no system and no market id.
- Sale and purchase prices are not read.

### `internal/commander`: stored modules

```go
func (t *Tracker) StoredModules(ctx context.Context) (StoredModulesView, error)
```

One new need: **the last list of stored modules**, found when a `StoredModulesListed` is held for the current commander. When the walk ends without one, the list is not known, for the reason cycle 12 gives; the way to make the game write it is to open outfitting at any station.

The rules. Each is a row of `docs/plan-milestone-2.md`, section 5.4, or of the starting specification.

- **A list replaces everything held.** Each module has its code, its storage slot, where it is (a system and a market id) or that it is in transit, the cost and time of a transfer, whether it is hot, and its blueprint, grade and progress when the list gives them.
- **A module the list names as in transit keeps the arrival time and place the server held for it,** matched on storage slot and code. The list itself gives neither. On the build PC this rule alone turned one mismatch into a match. <!-- PROTECTED -->
- **A store** (`ModuleStored`, and each item of `ModulesStored`) adds the module at the line's market, in the system the player is in. It has no storage slot until the next list.
- **A purchase that names a stored module** stores the module that was in the slot, at the line's market. In outfitting a swap is this one line; no store line follows. <!-- PROTECTED -->
- **A purchase into storage** (`ModuleBoughtIntoStorage`) adds a module with no engineering.
- **A retrieval** removes the module retrieved, then stores the module it replaced, when the line names one.
- **A retrieval names no storage slot.** The module removed is one of that code at the player's station; among several alike, the one whose blueprint, grade and progress equal the line's. <!-- PROTECTED -->
- **A module that came with a redeemed ship is not stored when a retrieval replaces it:** the game discards it. Such a module is one still in the slot it had in the first loadout the game wrote for a ship that a `ShipRedeemed` line named. This is about retrievals only. A purchase that names a stored module stores it, whatever ship it came with: there the game's own line says so.
- **A remote sale** removes the module with the line's storage slot, or, when no module held has that slot, one of that code stored since the last list.
- **A fetch** puts the module in transit. It arrives at the station the player is docked at when the line is written, `TransferTime` seconds later. **Until the clock has passed that time it is in transit, with its arrival time; at that very second it is still in transit.** <!-- PROTECTED -->
- **A stored module takes the engineering of the slot it came from, as the server held it:** blueprint, grade, progress and experimental effect. Where the slot's engineering was "not known" (the table of cycle 13), the stored module's is not known either. <!-- PROTECTED -->
- A roll, a swap between two slots, and the sale of a module out of a slot change nothing in storage.
- **A transfer cost and time are those of the last list,** quoted to the station where that list was written. A module stored since then has neither.
- The view holds the time of the last list, the station and system it was written at, how many later lines were applied, and every module.

### `internal/commander`: stored ships

```go
func (t *Tracker) StoredShips(ctx context.Context) (StoredShipsView, error)
```

One new need: **the last list of stored ships**, found when a `StoredShipsListed` is held for the current commander. The way to make the game write it is to open the shipyard at any station.

**The needs of the two questions.** `StoredModules` uses a login and the last list of stored modules. `StoredShips` uses a login, the last list of stored ships, and the ship (cycle 12), which `flying` shows: after a login on foot the ship is in an older file.

- **A list replaces everything held.** A ship listed as here is at the list's own station. A remote ship has a system and a market id, or is in transit, and has the price and time of a transfer.
- A ship the list names as in transit keeps the arrival time and place the server held for it, matched on ship id.
- **The ship being flown is never in the list.**
- **A swap** takes the ship named out of storage and stores the ship flown before at the line's market, when the line says it was stored; it removes that ship when the line says it was sold. **A purchase** does the same with the ship flown before.
- **A sale** removes the ship.
- **A transfer** puts the ship in transit to the station the player is docked at, for `TransferTime` seconds, by the rule of a fetched module.
- **A redeemed ship goes into storage at the station the player is docked at. It is not the ship flown.** <!-- PROTECTED -->
- A ship's name and ident are those the journal has given for its id: on a list, a loadout line or a rename. The type is shown by the rule of cycle 12.
- **A transfer price and time are those of the last list,** quoted to the station where that list was written. A ship stored since then has neither.

### `internal/commander`: station names

- A list gives a remote ship or module a system and a market id, and no station name.
- **`commander` keeps the name of every station the journal has named with its market id:** on a docking, on a login while docked, and at the head of each of the two lists. A stored ship or module shows its station's name only when that market id is among them. Otherwise the answer gives the system and says the station's name is not known. <!-- PROTECTED -->
- No table of stations is bundled, and Spansh is not asked.

The limits of a page are constants here: `DefaultStoredRows`, 50, and `MaxStoredRows`, 100.

New warning kinds, two: a stored ship or module whose station is not named in the journals; a stored module whose engineering is not known. A module code that is in no table is not a new kind: the stored-module answer gives the existing `commander.WarnModuleNotInTable`, with the count of the stored modules it shows by their code alone, and that kind's doc is widened to name stored modules beside fitted ones. Its words in `statetools` already fit and stay as they are, so the fact has one kind and one sentence across `ship_loadout` and `stored_modules`.

### The tool `stored_ships`

Input: `limit` (1 to `commander.MaxStoredRows`, default `commander.DefaultStoredRows`) and `page` (from 0).

Output, beside the envelope:

| Property | Meaning |
|---|---|
| `list_as_of` | When the game last wrote the list, at a shipyard. |
| `changes_since_list` | How many later lines the answer includes. |
| `transfers_quoted_to` | `system` and `station`: where the list was written. Every transfer cost and time in the answer is for a transfer to that station. |
| `flying` | The ship the player is flying, which is in no list: `type`, `type_code`, `name`, `ident`, `id` |
| `ships` | One row for each stored ship: `type`, `type_code`, `name`, `ident`, `id`, `system`, `station`, `in_transit`, `arrives_at`, `transfer_cost_cr`, `transfer_time_s`, `value_cr`, `hot` |
| `total`, `page`, `next_page` | As in `plotted_route`. |

- Rows are ordered by system, then by station, then by type; ships in transit come last.
- `station` is absent when the journal has not named that market id. `transfer_cost_cr` and `transfer_time_s` are absent for a ship stored since the list, and for one in transit.
- `value_cr` is the value the list gave.
- **The description says:** what the tool lists; that the list is as old as the player's last visit to a shipyard, with later swaps, purchases, sales and transfers applied; **that a transfer cost and time are for a transfer to the station in `transfers_quoted_to`, not to where the player is now;** that a station is named only when the journal has named it; that the tool returns ships' names and idents; that it reads the game's journal files and changes nothing; and one example call.

### The tool `stored_modules`

Input properties:

| Property | Type | Meaning |
|---|---|---|
| `module` | string, optional | A module by its name, or a kind of module, matched loosely. |
| `class` | 0 to 8, optional | Only this class. |
| `rating` | one of the rating letters `gamedata` knows, optional | Only this rating. |
| `limit`, `page` | as in `stored_ships` | |

With no filter, every stored module is listed.

Output, beside the envelope:

| Property | Meaning |
|---|---|
| `list_as_of`, `changes_since_list`, `transfers_quoted_to` | As in `stored_ships`, for outfitting. |
| `modules` | One row for each: `name`, `class`, `rating`, `mount`, `code`, `system`, `station`, `in_transit`, `arrives_at`, `transfer_cost_cr`, `transfer_time_s`, `hot`, `blueprint`, `blueprint_name`, `grade`, `grade_progress_percent`, `experimental_effect`, `engineering_not_known` |
| `stored_total` | Every stored module, whatever the filters. |
| `total`, `page`, `next_page` | The modules the filters leave, and the page. |

- A module is shown by its English name, class and rating from the table, with the game's code beside it, by the rule of `ship_loadout`. `blueprint_name` is the table's English name (cycle 16).
- `module` is matched as the name of a module in the table, then as a module group. A word that matches neither gets the closest names back, in an error result.
- The enums and bounds of `class` and `rating` come from `gamedata`.
- Rows are ordered as in `stored_ships`, then by name.
- **The description says:** what the tool lists; that the list is as old as the player's last visit to outfitting, with later stores, retrievals, purchases, sales and fetches applied; that a transfer cost and time are for a transfer to the station in `transfers_quoted_to`; that a station is named only when the journal has named it; that the modified values of a stored module are not shown; and one example call.
- **Both largest answers must fit the budget:** `MaxStoredRows` rows with every field present and every name at its longest. If one does not fit, lower `MaxStoredRows`; do not drop a field.

### Scenarios

The cycle adds these two sections to `docs/acceptance-questions.md`, after the last tool's section, with these words:

`stored_ships`:

| Id | Question | What it exercises |
|---|---|---|
| SS1 | Where are my ships stored? | A list from an older file; a swap since; a remote ship |

`stored_modules`:

| Id | Question | What it exercises |
|---|---|---|
| SM1 | Do I have a 5A frame shift drive in storage, and where? | A list from an older file; the filters; a station the journal named and one it did not |

Only the tables above go in that file. The table below is for `internal/scenarios`. Both share one folder, `fleet`. Systems and stations are well-known public ones; the ships' names, the market ids and every figure are made up.

The folder. An older file: the commander `Test Pilot` logs in aboard a Cobra Mk III named `Made Up`, docks at Hutton Orbital in Alpha Centauri, then docks at Abraham Lincoln in Sol. There the game writes a list of stored ships: an Asp Explorer here, with no name on its entry, and a Type-6 Transporter at Hutton Orbital's market id, with a transfer price of 12,345 and a time of 600 seconds. It also writes a list of stored modules: a `int_hyperdrive_size5_class5` here, with `FSD_LongRange` at grade 5 and progress 1; another `int_hyperdrive_size5_class5`, not engineered, at Hutton Orbital's market id; and an `int_fuelscoop_size3_class5` in Barnard's Star at a market id no line names. The game is closed. The newest file: a login docked at Abraham Lincoln; a purchase of a power distributor that names `int_powerdistributor_size4_class1` as the module stored; then a swap into the Asp Explorer that stores the Cobra; then the loadout line the game writes for the Asp Explorer, which names it `Made Up Two`.

| ID | Call | `Check` | `LiveCheck` |
|---|---|---|---|
| SS1 | `{}` | `flying.name` is `Made Up Two`; `ships` has two rows, in the order the ordering rule gives: the Type-6 in `Alpha Centauri` at `Hutton Orbital`, with `transfer_cost_cr` 12345; then the Cobra in `Sol` at `Abraham Lincoln`, with no `transfer_cost_cr`; `transfers_quoted_to.station` is `Abraham Lincoln`; `changes_since_list` is above 0 | `ships` is a list, or `not_known` names the stored ships; every row has a `type`, and a `system` or `in_transit` true; `total` is not below the number of rows |
| SM1 | `module` `frame shift drive`, `class` 5, `rating` `A` | two rows, found by their system and not by their place in the list: one in `Sol` at `Abraham Lincoln` with `blueprint` `FSD_LongRange` and `grade` 5; one in `Alpha Centauri` at `Hutton Orbital` with no `blueprint`; `total` is 2 and `stored_total` is 4 | `modules` is a list, or `not_known` names the stored modules; every row has `class` 5 and `rating` `A`; `total` is not above `stored_total` |

SS1 is the swap: the Cobra is stored and the Asp Explorer flown only because of a line written after the list. SM1's `stored_total` of 4 counts the power distributor, which no list has named yet.

### `internal/livecheck`: live

- `TestLiveSymbols/modules` also reads the codes in the stored-module lists.
- **`TestReplayStoredModules`, the stored-module replay.** It replays every journal file in order, through the state `commander` exports for a replay. A case is a list of stored modules the game wrote for a commander whose stored modules the server already held. It compares the two lists as wholes, whatever their order: each module's code; where it is, as a market id, or that it is in transit; its blueprint, grade and progress; and whether it is hot. It does not compare the storage slot, which a module stored since the last list does not have, nor the transfer cost and time, which depend on where the list was written. Not compared, and nothing else: the engineering of a module held as "not known"; the place of a module held as in transit with no arrival, because its fetch was not held. The first list of a commander is set aside. **Whether a module is in transit is judged at the time of the list line being compared, never on the clock of the test:** the game can write a list seconds after a fetch, and by the time the test runs every fetch has long arrived. It passes when every case matches and there is at least one. It logs:

  ```
  replay stored modules: cases=62 matched=62 set_aside=1 modules_compared=1240
  ```

- **`TestLiveStoredShips`.** The same replay. A case is a list of stored ships for a commander whose stored ships the server already held. It matches when the two hold the same ship ids, each at the same market id or in transit, judged at the time of the list line as in the replay above. The first list of a commander is set aside. It passes when every case matches and there is at least one. It logs:

  ```
  live stored ships: cases=18 matched=18 set_aside=1
  ```

- **Each comparison is itself tested, without a flag,** by the rule of cycle 12: the comparison is a function over a journal folder, and a test named for it with `Logic` at the end hands it folders built with `journaltest`. `TestReplayStoredModulesLogic` has the subtests `matching`; `wrong_code`, `wrong_place`, `wrong_blueprint`, `wrong_grade`, `wrong_progress`, `wrong_hot`, `module_held_and_not_listed` and `module_listed_and_not_held`, each of which must be reported as a mismatch; `in_transit_is_judged_at_the_time_of_the_list`; and `engineering_not_known_is_not_compared`, `in_transit_with_no_fetch_held_is_not_compared` and `first_list_is_set_aside`. `TestLiveStoredShipsLogic` has `matching`, `ship_held_and_not_listed`, `ship_listed_and_not_held`, `wrong_place` and `first_list_is_set_aside`. A comparison that looks at nothing cannot pass. This test is also what proves the comparison of a stored module's engineering, which the build PC's lists cannot. <!-- PROTECTED -->
- On 2026-12-05 a plain replay of these rules matched 62 of 62 lists of stored modules and 18 of 18 lists of stored ships on the build PC.
- **No stored module on the build PC is engineered.** There the replay's comparison of blueprint, grade and progress has only empty cases, and the rules for a stored module's engineering are proved by the hand-built tests alone. The pull request description says so.

## Rules and traps

- **No personal data enters the repository.** No commander name, account id, ship name, ship ident, visited system or real journal line, in code, fixtures, docs, commit messages or pull request text. <!-- PROTECTED -->
- **A guard hit stops the cycle for the owner.** No agent edits, deletes or rewrites anything to clear it. <!-- PROTECTED -->
- **A live test prints counts, ids, durations and the names of checks and fields. Nothing else,** but for one exception the owner approved on 2026-12-05: a symbol check may print a game code its table lacks. Where a ship is stored is a value from a journal. <!-- PROTECTED -->
- **A replay mismatch is a bug in our rules until shown otherwise.** Fix it by changing a rule, with a hand-built fixture that shows the case. Never change what a replay compares, and never add a "not known" rule or a set-aside rule this plan does not name. A mismatch that cannot be explained stops the cycle for the owner, reported in counts only. <!-- PROTECTED -->
- **No test, rule or Validation step is weakened to get a pass.** <!-- PROTECTED -->
- **The reference project's rules are read, not copied.** Its table is a specification of the game's behaviour. Write each rule in our own code, with a test named for it.
- **The loadout replay must pass as before.** `ShipyardSwap` and the module lines now change two parts of the state, the ship and the storage. Neither change may disturb the other.
- **The place of a store, a fetch, a transfer and a redeemed ship is read from the state at the moment of the line,** not from the newest place.
- **The arrival of a fetch or a transfer depends on the clock.** Every test of it fixes the clock, and tests the second before, the very second, and the second after.
- **Two alike modules are common,** and the rule that tells them apart is progress. A test stores two modules of one code and one blueprint at different progress, retrieves one, and checks which is left.
- **A market id is not a station's name.** Never show a market id in place of a name; show the system and say the station is not known.
- **The needs are deep on a PC whose owner has not opened a shipyard or outfitting lately.** The walk goes to the look-back cap, once. The answer then says the list was not found in the last 180 days, and what to do.
- **A test from an earlier cycle that asserts what this cycle changes on purpose:** the golden list of tools names eighteen; `app`'s test of the instructions; any test of the event `ShipyardSwap` gives; the fixed list of what `TestLiveSymbols/modules` reads. Look for others before the first full test run.
- **The server instructions stay under 3,000 characters** with twenty tools named.
- **Fixture ships and modules are the game's own types and codes; names, ids and figures are made up.**
- **No test waits real time,** no goroutine is started, and nothing is kept under a `testdata/fuzz` folder.

## Out of scope

- The fleet carrier, and anything stored on one.
- The modified values of a stored module. The lists do not hold them.
- What a transfer would cost to where the player is now. The game quotes it only at a shipyard or in outfitting.
- Marking a ship as bought pre-built. The line that redeems one is read only to put the ship in storage and to know which modules came with it.
- A stored ship's loadout.
- A table of ship types or of stations.
- Suits and hand weapons.

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | Each new line decodes, with its optional fields absent or present; the two extended events keep their earlier fields | `journal`: `TestDecodeTable` with the new subtests `StoredShips`, `StoredShips_in_transit`, `StoredModules`, `StoredModules_in_transit`, `StoredModules_engineered`, `ShipyardSwap_stores_the_old_ship`, `ShipyardSwap_sells_the_old_ship`, `ShipyardBuy`, `ShipyardSell`, `SellShipOnRebuy`, `ShipyardTransfer`, `ShipRedeemed`, `ModuleSellRemote`, `FetchRemoteModule`, `ModuleBuyAndStore`, `Docked_keeps_the_market_id` |
| 2 | Each of the two needs is a pure test over the events held; the walk finds each list in an older file, and says "not in the last 180 days" when it ends at the cap | `commander`: `TestNeeds` with the new subtests `stored_ship_list`, `stored_module_list`; `TestWalkBack` with the new subtests `stored_modules_in_an_older_file`, `stored_ships_in_an_older_file`, `no_list_inside_the_look_back` |
| 3 | A list of stored modules replaces everything; a module it names as in transit keeps the arrival held for it | `commander`: `TestStoredModuleList` with subtests `replaces_everything`, `in_transit_keeps_its_arrival`, `in_transit_with_no_fetch_held` |
| 4 | Each kind of line changes the stored modules as specified | `commander`: `TestStoredModuleLines` with subtests `store`, `mass_store`, `purchase_that_stores_the_old_module`, `purchase_into_storage`, `retrieve`, `retrieve_that_stores_the_replaced_module`, `remote_sale_by_slot`, `remote_sale_by_code`, `fetch`, `roll_changes_nothing`, `slot_swap_changes_nothing`, `sale_from_a_slot_changes_nothing` |
| 5 | A retrieval among alike modules removes the one whose progress matches; a module that came with a redeemed ship is not stored when replaced, and one fitted to that ship later is | `commander`: `TestRetrievalAmongAlikeModules`; `TestModuleOfARedeemedShip` with subtests `original_module_is_discarded`, `module_fitted_later_is_stored` |
| 6 | A fetched module is in transit until the clock has passed its arrival, and then at the station where it was fetched | `commander`: `TestFetchedModuleArrival` with subtests `the_second_before`, `the_very_second`, `the_second_after` |
| 7 | A stored module has the engineering of its slot as held, effect included; "not known" stays not known | `commander`: `TestStoredModuleEngineering` with subtests `from_a_store_line`, `from_a_purchase_that_stores`, `after_a_roll_on_the_slot`, `slot_engineering_not_known` |
| 8 | A list of stored ships replaces everything; the ship flown is never in it; each kind of line changes the stored ships as specified | `commander`: `TestStoredShipList` with subtests `replaces_everything`, `here_and_remote`, `in_transit_keeps_its_arrival`; `TestStoredShipLines` with subtests `swap_stores_the_old_ship`, `swap_sells_the_old_ship`, `purchase_stores_the_old_ship`, `purchase_sells_the_old_ship`, `sale`, `sale_on_rebuy`, `transfer`, `redeemed_ship_is_stored_not_flown`; `TestShipFlownIsNeverStored` |
| 9 | A transferred ship is in transit until the clock has passed its arrival; a ship's name is the one the journal gave for its id | `commander`: `TestTransferredShipArrival` with subtests `the_second_before`, `the_very_second`, `the_second_after`; `TestStoredShipNames` with subtests `from_the_list`, `from_a_loadout`, `no_name` |
| 10 | A station is named only when the journal named its market id; a transfer cost and time are the list's, and absent for what was stored since | `commander`: `TestStationNamesByMarketID` with subtests `from_a_docking`, `from_a_list`, `never_named`; `TestTransferQuotes` with subtests `from_the_list`, `stored_since_the_list` |
| 11 | Stored ships and modules are kept by commander; the loadout rules of cycle 13 are undisturbed | `commander`: `TestStorageIsKeptByCommander`; every test of criteria 7 to 9 of cycle 13, which still pass |
| 12 | `stored_ships` maps a view to the specified output, with its page | `statetools`: `TestStoredShipsBuildsOutput` with subtests `here_and_remote`, `in_transit`, `stored_since_the_list`, `station_not_named`, `flying_ship`, `list_not_known`, `second_page`; `TestSchemaComesFromDomain/stored_ships` |
| 13 | `stored_modules` maps a view to the specified output: each filter alone and together; a module by name and by kind; engineering shown, and not known; its page | `statetools`: `TestStoredModulesBuildsOutput` with subtests `no_filter`, `by_name`, `by_kind`, `class`, `rating`, `filters_together`, `engineered`, `engineering_not_known`, `in_transit`, `station_not_named`, `code_in_no_table`, `list_not_known`, `second_page`; `TestStoredModulesUnknownName`; `TestSchemaComesFromDomain/stored_modules` |
| 14 | Both descriptions meet the rules, say where a transfer is quoted to, and their examples are calls the tools accept; `stored_ships` says which names it returns; both largest answers fit the budget; only listed fields reach the model | `statetools`: `TestDescriptionRules/stored_ships` and `/stored_modules`; `TestDescriptionNamesWhatLeavesThePC/stored_ships`; `TestFleetDescriptionsSayWhereATransferIsQuotedTo` with subtests `stored_ships`, `stored_modules`; `TestLargestAnswerFitsBudget/stored_ships` and `/stored_modules`; `TestOnlyListedFieldsReachTheModel/stored_ships` and `/stored_modules` |
| 15 | SS1 and SM1 pass their `Check`, and each `Check` fails on an answer that breaks it; the stored folder is what its builder writes | `scenarios`: `TestChecks` with at least one passing and one failing case under each of `TestChecks/SS1/` and `/SM1/`; `TestStoredJournalsMatchTheirBuilders`; `TestLiveChecksNeverCarryAValue` |
| 16 | In-process, on a fixed clock: the two scenarios pass and match their golden output; every earlier scenario still does, with its golden output unchanged | `app`: `TestScenarios` with subtests `SS1` and `SM1`, each (both), beside the forty-six earlier ones |
| 17 | Both schemas match their golden files; the golden list of tools names twenty; both tools are read-only and not open-world; the instructions name both tools' kinds of question and stay under 3,000 characters | `app`: `TestToolSchemasMatchGolden/stored_ships`, `/stored_modules` and `/tool_list` (both); `TestToolAnnotations/stored_ships` and `/stored_modules`; `TestInstructionsNameEveryTool`; `TestInstructionsRules`; `TestServerOffersExactlyTheQuestionedTools` (both); `TestEveryQuestionHasAScenario` |
| 18 | As a child process, each tool answers its scenario from the folder moved in time | `cmd/elite-mcp`: `TestProcess` with the new subtests `stored_ships_answers` and `stored_modules_answers`, under both `newest` and `older` |
| 19 | Malformed input never panics | `journal`: `FuzzDecodeLine`, whose seeds now include the new lines |
| 20 | The import rules hold, unchanged | `archtest`: `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements`, `TestCheckerCatchesViolations` |
| 21 | Live: every stored module's code in the real journals is in the module table | `livecheck`: `TestLiveSymbols/modules` |
| 22 | Live: every list of stored modules the game wrote equals the one the server held just before it; every list of stored ships does too; the checks and replays of earlier cycles still pass | `livecheck`: `TestReplayStoredModules`, `TestLiveStoredShips`, `TestReplayLoadout`, `TestReplayMaterials`, `TestReplayRecipes`, `TestReplayRolls`, `TestLivePlace`, `TestLiveEngineers`, `TestLiveRanks`, `TestLiveMissions` |
| 23 | Live, through the built program: the two scenarios each return without error and pass their `LiveCheck` | `cmd/elite-mcp`: `TestLiveState` with subtests `SS1` and `SM1`, beside those of earlier cycles |
| 24 | Live: no personal value from the real journals is in the working tree or the branch's commit messages | `livecheck`: `TestGuard` |
| 25 | The two comparisons of this cycle can fail: each passes a matching folder, reports each planted mismatch, and leaves out only what its rules name | `livecheck`: `TestReplayStoredModulesLogic` with subtests `matching`, `wrong_code`, `wrong_place`, `wrong_blueprint`, `wrong_grade`, `wrong_progress`, `wrong_hot`, `module_held_and_not_listed`, `module_listed_and_not_held`, `in_transit_is_judged_at_the_time_of_the_list`, `engineering_not_known_is_not_compared`, `in_transit_with_no_fetch_held_is_not_compared`, `first_list_is_set_aside`; `TestLiveStoredShipsLogic` with subtests `matching`, `ship_held_and_not_listed`, `ship_listed_and_not_held`, `wrong_place`, `first_list_is_set_aside` |

Suggested split, as a hint: the decoders; then the stored modules with their replay (the hardest part; needs the strongest model); then the stored ships with their check; then the two tools with their scenarios, the docs and the process and live tests.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Steps 14 to 17 read the real journal folder of this PC, read-only. No step uses the network, and no step changes any shared state.
- This cycle adds no table, so there is no cross-check step.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The owner may be playing the game while these steps run. That is expected.
- A live step prints counts only, except that a symbol check also prints a game code its table lacks. If a live step fails, report the count line and the names it printed. Do not copy a value from a journal into a result, a comment or a commit.
- Step 18 fails if any `elite-mcp.exe` is running on this PC, whoever started it.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./...`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `go test ./internal/journal/... -v`. The output has a `--- PASS:` line for each of the sixteen new subtests of `TestDecodeTable` named in criterion 1. There is no `--- FAIL` line.
7. Run `go test -count=1 ./internal/commander -v`. The output has a `--- PASS:` line for every `commander` test named in criteria 2 to 11, including each subtest listed, and for `TestLoadoutBelongsToOneShip`, `TestEngineeringRollIsApplied`, `TestModuleLinesPatchTheLoadout` and `TestWhatAPatchCannotKnow`. There is no `--- FAIL` line, and the time on the package's `ok` line is under 20 seconds.
8. Run `go test ./internal/statetools -v`. The output has a `--- PASS:` line for every `statetools` test named in criteria 12 to 14, including each subtest listed and each test or subtest whose name ends `/stored_ships` or `/stored_modules`. There is no `--- FAIL` line.
9. Run `go test ./internal/scenarios ./internal/app -v`. The output has a `--- PASS:` line for every `scenarios` and `app` test named in criteria 15 to 17; under both `/newest` and `/older` for `TestScenarios/SS1` and `/SM1` and for each of the forty-six earlier scenarios (`S1` to `S5`, `M1` to `M3`, `P1` to `P3`, `B1` to `B4`, `Y1` to `Y4`, `T1` to `T3`, `D1`, `D2`, `CS1` to `CS3`, `SL1` to `SL4`, `PR1`, `MA1` to `MA3`, `CG1`, `CG2`, `EN1` to `EN3`, `EP1`, `EP2`, `TR1`, `MI1`, `RK1`, `UV1`); and at least two `--- PASS:` lines whose name starts with each of `TestChecks/SS1/` and `TestChecks/SM1/`. There is no `--- FAIL` line.
10. Run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/ internal/app/testdata/scenarios/`. It prints exactly four lines, each starting with `A`: `schemas/stored_ships.json`, `schemas/stored_modules.json`, `scenarios/SS1.json` and `scenarios/SM1.json`. No earlier tool's schema and no earlier scenario's golden output changed.
11. Run `go test ./internal/archtest -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `go test ./internal/livecheck -run 'Logic$' -v`. It needs no flag and reads no real journal. The output has a `--- PASS:` line for `TestReplayStoredModulesLogic` and `TestLiveStoredShipsLogic` and for each subtest named in criterion 25, and no `--- FAIL` line. Then run `git diff --exit-code origin/feat/searches -- internal/archtest/rules_test.go`. It exits 0 and prints nothing: no import rule changed.
12. Run `go test -cover ./internal/commander ./internal/journal ./internal/gamedata ./internal/engineering ./internal/statetools ./internal/match`. Each of the six lines reports coverage of 85.0% of statements or more.
13. Run `go test ./internal/journal -run '^$' -fuzz '^FuzzDecodeLine$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`; it ends with `PASS` and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step. Then run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run `go test ./cmd/elite-mcp -run '^(TestProcess|TestLiveStatePrintsNoValue)$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including `stored_ships_answers`, `stored_modules_answers` and one `…_answers` subtest for each of the eighteen earlier tools; and for `TestLiveStatePrintsNoValue`. There is no `--- FAIL` line.
14. Run `go test ./internal/livecheck -run '^TestLive(Read|Tracker|Vessels|Place|Symbols|Engineers|Ranks|Missions|StoredShips)$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for each of the nine tests and for `TestLiveSymbols/modules`, and no `--- SKIP` line. The line that starts `live read:` has `dropped=0` and `unreadable=0`. Each line that starts `live symbols` has `unknown=0`. In the line that starts `live stored ships:`, `cases=` is followed by a number above 0 and `matched=` by the same number. Record every `live` line in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
15. Run `go test ./internal/livecheck -run '^TestReplay(StoredModules|Loadout|Materials|Recipes|Rolls)$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for each of the five tests, and no `--- SKIP` line. In each of the lines that start `replay stored modules:`, `replay loadout:`, `replay materials:`, `replay recipes:` and `replay rolls:`, `cases=` is followed by a number above 0 and `matched=` by the same number. Record the five lines in the results. If a test says the journal folder was not found, this step could not run; it has not failed.
16. Run `go test ./cmd/elite-mcp -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp.exe`. Reads the real journal folder through the built program. The output has a `--- PASS:` line for `TestLiveState/SS1` and `/SM1`, and for each subtest of earlier cycles (`CS1` to `CS3`, `SL1` to `SL4`, `PR1`, `MA1` to `MA3`, `CG1`, `CG2`, `EN1` to `EN3`, `EP1`, `EP2`, `TR1`, `MI1`, `RK1`, `UV1`), and no `--- SKIP` line. Each has a line that starts `live state:` and ends in `pass`. Record in the results the time each call took. If the output has the words `journal folder not found`, this step could not run; it has not failed.
17. Run `go test ./internal/livecheck -run '^TestGuard$' -v -args -journal`. Reads the real journal folder. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that starts `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line in the results. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: see "Rules and traps". If the test says the journal folder was not found, this step could not run; it has not failed.
18. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
19. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`.
20. Run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
21. Run `grep -c "stored_ships\|stored_modules" docs/acceptance-questions.md README.md docs/features.md`. Each of the three lines ends in a number above 1. Then run `grep -c "^| SS1 |\|^| SM1 |" docs/acceptance-questions.md`. It prints `2`. Then run `grep -c "^| [A-Z]\{1,2\}[0-9] |" docs/acceptance-questions.md`. It prints `48`. Then run `grep -c "^### \`stored_ships\` (built)\|^### \`stored_modules\` (built)" docs/features.md`. It prints `2`.
