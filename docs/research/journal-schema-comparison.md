# How far `jixxed/ed-journal-schemas` matches this PC's journals

Research of 2026-12-11, read-only. The question: may a plan build on this repository's description of journal lines that this PC has never written, above all the crime lines of update 4.5.0.0? The owner's test: "if it matches us perfectly, we can consider it reliable".

Everything below that comes from the journals is a count, an event name, a key path, a JSON type name or a build version. No value of a journal line is in this report.

## Verdict

**By the letter of the test it does not match perfectly: 45 of 26,362 lines fail.** All 45 fail for one kind of reason, a slip in the repository: the `required` list of two schemas names a key that the schema itself does not have, so no line of those two events can ever pass.

**In what a plan would take from it, the names of keys, their nesting and their JSON types, it matched without one exception**: all 135 kinds of event this PC holds have a schema; all 1,596 key paths the journals hold are in the schemas; 368,018 values were checked against their type and none differs; no line holds a key a schema does not know. That holds for both builds, and it holds for every key that update 4.5.0.0 added to a line this PC has written.

Where it is not exact:

1. **Wrong (2 slips, 45 lines).** `GameModeChange` requires `Scooped`, a key of `FuelScoop`; `ShipyardRedeem` requires `NewShipID`, a key of `ShipyardNew`. A third schema, `ModuleBuyAndStore`, has the same slip (`Slot`); this PC holds no line of it.
2. **Behind (2 marks, 1 text; no line fails).** Update 4.5.0.0 removed nine key paths from lines this PC holds in both builds. The repository marks seven of them "Removed in the Law and Disorder update" and leaves two unmarked: `Statistics.Crime.Notoriety` and `ShipTargeted.Bounty`. Its free-text list of station services still names a word that no 4.5.0.0 line here holds and lacks one that three 4.5.0.0 lines hold.
3. **Looser than the game (by its own design).** It has no `enum` at all, so no word is ever checked. 233 keys that are in every line or entry here that could hold them (counting only those with at least 20) are optional in the schema. The keys it does require were right every time: 1,007 required key paths could be tested, and each is in every object that should hold it. A removed key stays in the schema as optional, so the old and the new form of a line are one schema: a `CommitCrime` line with neither the old keys nor `Jurisdictions` passes. The six new keys of `ShipTargeted` are typed `number` where the game writes whole numbers.
4. **Not standard JSON Schema as written.** Read by the letter of JSON Schema 2020-12, 40 of the 26,362 lines pass, because the base schema forbids every key but `timestamp` and `event`. The figures above read the files the way the repository's own build script does: the base's keys merged into each event.

**What this says of the crime lines.** The repository tracked update 4.5.0.0 quickly and correctly in the lines this PC could check: all 34 key paths the update added there are in the schema with a matching type, and no "Removed" mark is contradicted. That is good evidence that its keys and types for `CommitCrime`, `CrimeConfirm`, `CrimeBountyPayoff` and `Surrender` come from real lines too. Two things it cannot give for those lines yet: **which keys are always written** (the `required` list of a new schema is a first reading: the one of `CommitCrime`'s `Jurisdictions` entries lost `Bounty` on 2026-12-09, two days after it was written) and **whether the list of keys is complete** (the crime schemas were changed on five of the last seven days, the last time on 2026-12-10). A plan can take a key's name, place and type from it; it should treat every key as one the line may lack, and expect keys the schema does not list yet.

## What was compared

**The repository.** `https://github.com/jixxed/ed-journal-schemas`, commit `128c100` (2026-12-11T19:44:02Z), which is the tip a shallow clone gave. It holds 280 JSON files under `schemas/`, not 579: 278 event schemas (`schemas/<Event>/<Event>.json`), the base `schemas/_Event.json` with `timestamp` and `event`, and `schemas/common/ShipLockerBackpack.json` with shared definitions. Nothing of it was run.

How it is made and kept, from its README, its files and its commit list:

- The README says the schemas "reflect the events that occur in the journal since the Odyssey release", hold fields and events "that are not in the official documentation provided by Frontier", and fields that are documented "but appear unused"; that there is "a minimal amount of fields that have validation" and that "No enums have been used for better future compatability". So they are written from what journals hold, with Frontier's manual beside them, and kept loose on purpose.
- They are written for code generation: the base schema carries a `javaType` and every event an `extends`, which JSON Schema does not have. That explains the fourth point of the verdict.
- They are kept by hand, mostly by one person: 92 of the last 100 commits (back to 2024-10-23) carry one author name. A commit names the game update it follows ("Trailblazers Update 3", "Nomad update", "Rhino update", "Law and Disorder update").
- A change of an update is marked only in a key's `description`, in words, with no version number: "Removed in the Law and Disorder update" on 16 keys, "Added in the Rhino update" on two keys and one event. A removed key stays in the schema, made optional. **A key that update 4.5.0.0 added carries no mark**; only the commit messages name those.

The commits for update 4.5.0.0 (from `api.github.com`, nine requests):

| Commit | Time (UTC) | What its message says |
|---|---|---|
| `63af85e` | 2026-12-05T01:05 | Add `CrimeBountyPayoff`; remove `Hot` from modules and ships; add `GlobalFine`, `GlobalBounty`, `LocalUnconfirmedFactionFine`, `LocalUnconfirmedFactionBounty` to `ShipTargeted` |
| `7688c0f` | 2026-12-06T15:22 | Remove a duplicate type and add `PowerID` to `CrimeBountyPayoff` |
| `3fba298` | 2026-12-07T18:39 | Add `CrimeConfirm`; add `Jurisdictions` to `CommitCrime` and "deprecate old fields"; `Statistics` new and deprecated fields; add `LocalUnconfirmedPowerFine` and `LocalUnconfirmedPowerBounty` to `ShipTargeted` |
| `1d8bf3d` | 2026-12-09T19:40 | Add `Jurisdictions` to `CrimeVictim`; add `Fine` to `CommitCrime`; add `Name_Localised` to all crime lines |
| `784123a` | 2026-12-10T23:20 | Add `MaxTierPaidOff` to `CrimeBountyPayoff`; add `Surrender` |
| `128c100` | 2026-12-11T19:44 | `Bounty`: add `Faction_Localised` |

Commit dates of the crime schemas:

| Schema | Commits that touched it |
|---|---|
| `CommitCrime` | 2022-12-07, 2026-12-07, 2026-12-09 |
| `CrimeConfirm` | 2026-12-07 (added), 2026-12-09 |
| `CrimeBountyPayoff` | 2026-12-05 (added), 2026-12-06, 2026-12-09, 2026-12-10 |
| `Surrender` | 2026-12-10 (added) |
| `PayFines` | 2022-12-07 only |
| `PayBounties` | 2022-12-07 only |

The patch of `1d8bf3d` shows how the crime schemas grow: in `CommitCrime`'s `Jurisdictions` entries it added `Fine` and `Name_Localised`, changed the example of `Name` to the game's symbol form, and took `Bounty` out of `required`. The schema of 2026-12-07 refuses an entry that holds a `Fine` or a `Name_Localised`, or that lacks a `Bounty`; the schema of 2026-12-09 accepts it. `PayFines` and `PayBounties` have not been touched for update 4.5.0.0 at all.

**The journals.** The journal folder of this PC, found as `internal/journal/dir_windows.go` finds it. 37 `Journal.*.log` files, 26,362 lines, every line one JSON object with an `event`; no line unparseable, none with a key written twice. Each file has one `Fileheader`, and its `gameversion` is the build of the file's lines: 32 files of **4.4.2.1** (24,429 lines) and 5 files of **4.5.0.0** (1,933 lines). Every file has `Odyssey` true. So "before 4.5.0.0" below is one build, 4.4.2.1. The side files were not opened.

**The validator.** Python, standard library only, in the scratch folder. The repository's files use these JSON Schema keywords, and the validator supports each: `type` (2,847 uses: object, array, string, integer, number, boolean, never a list of types), `properties` (416), `required` (415), `additionalProperties` (414, always `false`), `items` (139, always one schema), `$ref` (566: 556 to the base, 8 into the shared definitions, 2 inside a file), `allOf` (278, each only the base), `anyOf` (1), `minimum` and `maximum` (28 each), `minItems` and `maxItems` (4 each), `format` (4, always `date-time`), `definitions` (2). `enum`, `oneOf`, `const` and `pattern` are used nowhere. `title`, `description`, `examples`, `default`, `$schema`, `javaType` and `extends` assert nothing and were ignored. `format: date-time` was enforced, which is stricter than JSON Schema's default.

Two readings were run:

- **Merged**, the one every figure uses unless it says otherwise: an event's schema is its own `properties` and `required` plus the base's, with no other key allowed. This is what `extends` means and what the repository's `scripts/build.js` does.
- **By the letter of JSON Schema 2020-12**: `allOf` applies the base schema as it stands, and the base has `additionalProperties: false`, so any line with a key besides `timestamp` and `event` fails it; and an event's own `additionalProperties: false` refuses `timestamp` and `event`. 40 lines pass: the 36 `Shutdown` and 4 `HeatWarning` lines, whose schemas list nothing.

An `integer` is a JSON number with no fraction, as JSON Schema says; no value under an `integer` schema was written with a fraction or an exponent, so the stricter reading gives the same figures.

The validator was tested on made-up values, with no journal: for each of the 278 schemas it built an instance, which passes for 275 (the other three are the `required` slips), then broke it at every place. It caught 3,158 of 3,161 values of a wrong type (the three it cannot catch: two inside `Died.Killers[]`, which the schema leaves unchecked, and one `anyOf` of string or number), 427 of 431 unknown keys (the four are the open objects listed under "Other defects"), every non-whole number under `integer`, and 1,902 removals of a required key.

## Totals

| | Whole folder | 4.4.2.1 (before 4.5.0.0) | 4.5.0.0 |
|---|---:|---:|---:|
| Journal files | 37 | 32 | 5 |
| Lines | 26,362 | 24,429 | 1,933 |
| Kinds of event | 135 | 132 | 82 |
| Kinds with a schema | 135 | 132 | 82 |
| Kinds with no schema | 0 | 0 | 0 |
| Lines checked | 26,362 | 24,429 | 1,933 |
| Lines valid | 26,317 | 24,390 | 1,927 |
| Lines failing | 45 | 39 | 6 |
| Share valid (cut, not rounded) | 99.829% | 99.840% | 99.689% |
| Kinds of event with no failure | 133 | 130 | 81 |
| Kinds of event with a failure | 2 | 2 | 1 |
| Values checked against a type | 368,018 | 326,679 | 41,339 |
| Distinct key paths in the journals | 1,596 | 1,544 | 991 |
| of them known to the schema | 1,596 | 1,544 | 991 |
| Lines valid by the letter of JSON Schema | 40 | 36 | 4 |

79 kinds of event occur in both builds, 53 only in 4.4.2.1 (985 lines) and 3 only in 4.5.0.0 (`Interdiction`, `PowerplayLeave`, `Synthesis`; all pass). 143 of the repository's 278 event schemas are of events this PC has never written.

## Every failing rule

| Event | Key path | Kind of failure | 4.4.2.1 lines | 4.5.0.0 lines |
|---|---|---|---:|---:|
| `GameModeChange` | `Scooped` | required key missing | 38 of 38 | 6 of 6 |
| `ShipyardRedeem` | `NewShipID` | required key missing | 1 of 1 | 0 of 0 |

There is no other failure: no key the schema does not know, no type that differs, no value outside a `minimum` or `maximum`, no array of the wrong length, no malformed `timestamp`, and, the repository having no `enum`, no enumerated value it lacks.

Both are errors of the repository, not changes of the game:

- `GameModeChange.json` has one property, `GameMode`, and `"required": ["Scooped"]`. The 44 lines hold exactly `timestamp`, `event` and `GameMode`. `Scooped` is a key of `FuelScoop`.
- `ShipyardRedeem.json` has `ShipType`, `ShipType_Localised`, `BundleID` and `MarketID`, and `"required": ["ShipType", "NewShipID"]`. The one line holds exactly those four keys with `timestamp` and `event`. `NewShipID` is a key of `ShipyardNew`.

## Every kind of event

| Event | 4.4.2.1 lines | pass | fail | 4.5.0.0 lines | pass | fail |
|---|---:|---:|---:|---:|---:|---:|
| `ApproachBody` | 42 | 42 | 0 | 0 | 0 | 0 |
| `ApproachSettlement` | 33 | 33 | 0 | 0 | 0 | 0 |
| `Backpack` | 50 | 50 | 0 | 0 | 0 | 0 |
| `BackpackChange` | 8 | 8 | 0 | 0 | 0 | 0 |
| `Bounty` | 62 | 62 | 0 | 6 | 6 | 0 |
| `BuyAmmo` | 26 | 26 | 0 | 5 | 5 | 0 |
| `BuyDrones` | 10 | 10 | 0 | 4 | 4 | 0 |
| `BuySuit` | 3 | 3 | 0 | 0 | 0 | 0 |
| `BuyWeapon` | 2 | 2 | 0 | 0 | 0 | 0 |
| `Cargo` | 131 | 131 | 0 | 101 | 101 | 0 |
| `CargoDepot` | 2 | 2 | 0 | 0 | 0 | 0 |
| `CodexEntry` | 38 | 38 | 0 | 0 | 0 | 0 |
| `CollectCargo` | 19 | 19 | 0 | 64 | 64 | 0 |
| `CollectItems` | 7 | 7 | 0 | 0 | 0 | 0 |
| `Commander` | 38 | 38 | 0 | 6 | 6 | 0 |
| `CommitCrime` | 4 | 4 | 0 | 0 | 0 | 0 |
| `CreateSuitLoadout` | 3 | 3 | 0 | 0 | 0 | 0 |
| `CrimeVictim` | 5 | 5 | 0 | 0 | 0 | 0 |
| `DataScanned` | 4 | 4 | 0 | 0 | 0 | 0 |
| `DatalinkScan` | 15 | 15 | 0 | 0 | 0 | 0 |
| `Died` | 3 | 3 | 0 | 0 | 0 | 0 |
| `Disembark` | 40 | 40 | 0 | 0 | 0 | 0 |
| `DockSRV` | 5 | 5 | 0 | 0 | 0 | 0 |
| `Docked` | 93 | 93 | 0 | 12 | 12 | 0 |
| `DockingDenied` | 8 | 8 | 0 | 0 | 0 | 0 |
| `DockingGranted` | 93 | 93 | 0 | 12 | 12 | 0 |
| `DockingRequested` | 97 | 97 | 0 | 12 | 12 | 0 |
| `EjectCargo` | 2 | 2 | 0 | 4 | 4 | 0 |
| `Embark` | 41 | 41 | 0 | 0 | 0 | 0 |
| `EngineerContribution` | 2 | 2 | 0 | 0 | 0 | 0 |
| `EngineerCraft` | 226 | 226 | 0 | 0 | 0 | 0 |
| `EngineerProgress` | 69 | 69 | 0 | 6 | 6 | 0 |
| `FSDJump` | 272 | 272 | 0 | 14 | 14 | 0 |
| `FSDTarget` | 328 | 328 | 0 | 16 | 16 | 0 |
| `FSSAllBodiesFound` | 69 | 69 | 0 | 2 | 2 | 0 |
| `FSSBodySignals` | 24 | 24 | 0 | 0 | 0 | 0 |
| `FSSDiscoveryScan` | 203 | 203 | 0 | 8 | 8 | 0 |
| `FSSSignalDiscovered` | 9,426 | 9,426 | 0 | 208 | 208 | 0 |
| `FactionKillBond` | 45 | 45 | 0 | 0 | 0 | 0 |
| `FetchRemoteModule` | 2 | 2 | 0 | 0 | 0 | 0 |
| `Fileheader` | 32 | 32 | 0 | 5 | 5 | 0 |
| `FuelScoop` | 195 | 195 | 0 | 7 | 7 | 0 |
| `GameModeChange` | 38 | 0 | 38 | 6 | 0 | 6 |
| `HeatWarning` | 4 | 4 | 0 | 0 | 0 | 0 |
| `HullDamage` | 26 | 26 | 0 | 0 | 0 | 0 |
| `Interdicted` | 1 | 1 | 0 | 1 | 1 | 0 |
| `Interdiction` | 0 | 0 | 0 | 6 | 6 | 0 |
| `LaunchDrone` | 36 | 36 | 0 | 22 | 22 | 0 |
| `LaunchSRV` | 6 | 6 | 0 | 0 | 0 | 0 |
| `LeaveBody` | 32 | 32 | 0 | 0 | 0 | 0 |
| `Liftoff` | 35 | 35 | 0 | 0 | 0 | 0 |
| `LoadGame` | 38 | 38 | 0 | 6 | 6 | 0 |
| `Loadout` | 114 | 114 | 0 | 11 | 11 | 0 |
| `LoadoutEquipModule` | 2 | 2 | 0 | 0 | 0 | 0 |
| `Location` | 41 | 41 | 0 | 6 | 6 | 0 |
| `Market` | 15 | 15 | 0 | 5 | 5 | 0 |
| `MarketBuy` | 2 | 2 | 0 | 1 | 1 | 0 |
| `MarketSell` | 4 | 4 | 0 | 5 | 5 | 0 |
| `MaterialCollected` | 325 | 325 | 0 | 15 | 15 | 0 |
| `MaterialDiscovered` | 45 | 45 | 0 | 4 | 4 | 0 |
| `MaterialTrade` | 72 | 72 | 0 | 0 | 0 | 0 |
| `Materials` | 38 | 38 | 0 | 6 | 6 | 0 |
| `MissionAbandoned` | 1 | 1 | 0 | 0 | 0 | 0 |
| `MissionAccepted` | 12 | 12 | 0 | 1 | 1 | 0 |
| `MissionCompleted` | 11 | 11 | 0 | 0 | 0 | 0 |
| `MissionRedirected` | 5 | 5 | 0 | 0 | 0 | 0 |
| `Missions` | 41 | 41 | 0 | 6 | 6 | 0 |
| `ModuleBuy` | 42 | 42 | 0 | 5 | 5 | 0 |
| `ModuleInfo` | 73 | 73 | 0 | 15 | 15 | 0 |
| `ModuleRetrieve` | 7 | 7 | 0 | 0 | 0 | 0 |
| `ModuleSellRemote` | 2 | 2 | 0 | 0 | 0 | 0 |
| `MultiSellExplorationData` | 16 | 16 | 0 | 2 | 2 | 0 |
| `Music` | 2,747 | 2,747 | 0 | 270 | 270 | 0 |
| `NavBeaconScan` | 24 | 24 | 0 | 8 | 8 | 0 |
| `NavRoute` | 102 | 102 | 0 | 13 | 13 | 0 |
| `NavRouteClear` | 89 | 89 | 0 | 11 | 11 | 0 |
| `NewCommander` | 1 | 1 | 0 | 0 | 0 | 0 |
| `Outfitting` | 54 | 54 | 0 | 8 | 8 | 0 |
| `PayBounties` | 3 | 3 | 0 | 0 | 0 | 0 |
| `PayFines` | 1 | 1 | 0 | 0 | 0 | 0 |
| `Powerplay` | 4 | 4 | 0 | 3 | 3 | 0 |
| `PowerplayCollect` | 1 | 1 | 0 | 1 | 1 | 0 |
| `PowerplayDeliver` | 1 | 1 | 0 | 1 | 1 | 0 |
| `PowerplayJoin` | 1 | 1 | 0 | 1 | 1 | 0 |
| `PowerplayLeave` | 0 | 0 | 0 | 1 | 1 | 0 |
| `PowerplayMerits` | 50 | 50 | 0 | 43 | 43 | 0 |
| `PowerplayRank` | 2 | 2 | 0 | 2 | 2 | 0 |
| `Progress` | 38 | 38 | 0 | 6 | 6 | 0 |
| `Promotion` | 9 | 9 | 0 | 1 | 1 | 0 |
| `Rank` | 38 | 38 | 0 | 6 | 6 | 0 |
| `ReceiveText` | 1,950 | 1,950 | 0 | 205 | 205 | 0 |
| `RedeemVoucher` | 15 | 15 | 0 | 2 | 2 | 0 |
| `RefuelAll` | 82 | 82 | 0 | 12 | 12 | 0 |
| `Repair` | 15 | 15 | 0 | 4 | 4 | 0 |
| `RepairAll` | 18 | 18 | 0 | 3 | 3 | 0 |
| `RepairDrone` | 4 | 4 | 0 | 0 | 0 | 0 |
| `Reputation` | 38 | 38 | 0 | 6 | 6 | 0 |
| `ReservoirReplenished` | 172 | 172 | 0 | 11 | 11 | 0 |
| `RestockVehicle` | 2 | 2 | 0 | 0 | 0 | 0 |
| `Resurrect` | 3 | 3 | 0 | 0 | 0 | 0 |
| `SAAScanComplete` | 25 | 25 | 0 | 1 | 1 | 0 |
| `SAASignalsFound` | 30 | 30 | 0 | 0 | 0 | 0 |
| `SRVDestroyed` | 1 | 1 | 0 | 0 | 0 | 0 |
| `Scan` | 1,418 | 1,418 | 0 | 160 | 160 | 0 |
| `ScanBaryCentre` | 88 | 88 | 0 | 9 | 9 | 0 |
| `ScanOrganic` | 29 | 29 | 0 | 0 | 0 | 0 |
| `Scanned` | 104 | 104 | 0 | 23 | 23 | 0 |
| `SearchAndRescue` | 3 | 3 | 0 | 4 | 4 | 0 |
| `SellDrones` | 3 | 3 | 0 | 1 | 1 | 0 |
| `SellOrganicData` | 3 | 3 | 0 | 0 | 0 | 0 |
| `ShieldState` | 55 | 55 | 0 | 6 | 6 | 0 |
| `ShipLocker` | 1,691 | 1,691 | 0 | 110 | 110 | 0 |
| `ShipRedeemed` | 1 | 1 | 0 | 0 | 0 | 0 |
| `ShipTargeted` | 1,121 | 1,121 | 0 | 207 | 207 | 0 |
| `Shipyard` | 29 | 29 | 0 | 6 | 6 | 0 |
| `ShipyardBuy` | 1 | 1 | 0 | 0 | 0 | 0 |
| `ShipyardNew` | 1 | 1 | 0 | 0 | 0 | 0 |
| `ShipyardRedeem` | 1 | 0 | 1 | 0 | 0 | 0 |
| `ShipyardSwap` | 12 | 12 | 0 | 2 | 2 | 0 |
| `ShipyardTransfer` | 2 | 2 | 0 | 1 | 1 | 0 |
| `Shutdown` | 32 | 32 | 0 | 4 | 4 | 0 |
| `StartJump` | 408 | 408 | 0 | 38 | 38 | 0 |
| `Statistics` | 38 | 38 | 0 | 6 | 6 | 0 |
| `StoredModules` | 65 | 65 | 0 | 8 | 8 | 0 |
| `StoredShips` | 29 | 29 | 0 | 6 | 6 | 0 |
| `SuitLoadout` | 50 | 50 | 0 | 0 | 0 | 0 |
| `SupercruiseDestinationDrop` | 135 | 135 | 0 | 26 | 26 | 0 |
| `SupercruiseEntry` | 136 | 136 | 0 | 24 | 24 | 0 |
| `SupercruiseExit` | 193 | 193 | 0 | 33 | 33 | 0 |
| `SwitchSuitLoadout` | 4 | 4 | 0 | 0 | 0 | 0 |
| `Synthesis` | 0 | 0 | 0 | 1 | 1 | 0 |
| `Touchdown` | 35 | 35 | 0 | 0 | 0 | 0 |
| `USSDrop` | 19 | 19 | 0 | 5 | 5 | 0 |
| `UnderAttack` | 246 | 246 | 0 | 7 | 7 | 0 |
| `Undocked` | 96 | 96 | 0 | 12 | 12 | 0 |
| **all 135 kinds** | **24,429** | **24,390** | **39** | **1,933** | **1,927** | **6** |

## The update test

### (a) What the repository says an update changed, against the journals

Every key whose description names an update, in all 278 schemas. "Key in / objects" counts the objects that could hold the key (the lines, or for `Items[].Hot` the entries of `Items`) and how many of them do.

| Event | Key path | Mark | 4.4.2.1: key in / objects that could hold it | 4.5.0.0: key in / objects | Result |
|---|---|---|---:|---:|---|
| `CommitCrime` | `Bounty` | Removed in the Law and Disorder update | 4 / 4 | 0 / 0 | no 4.5.0.0 line of this event: not checkable (key present in older lines, as a removal needs) |
| `CommitCrime` | `Faction` | Removed in the Law and Disorder update | 4 / 4 | 0 / 0 | no 4.5.0.0 line of this event: not checkable (key present in older lines, as a removal needs) |
| `CommitCrime` | `Fine` | Removed in the Law and Disorder update | 0 / 4 | 0 / 0 | no 4.5.0.0 line of this event: not checkable (key in no older line either) |
| `CrimeVictim` | `Bounty` | Removed in the Law and Disorder update | 4 / 5 | 0 / 0 | no 4.5.0.0 line of this event: not checkable (key present in older lines, as a removal needs) |
| `CrimeVictim` | `Fine` | Removed in the Law and Disorder update | 1 / 5 | 0 / 0 | no 4.5.0.0 line of this event: not checkable (key present in older lines, as a removal needs) |
| `LaunchFighter` | `FighterType` | Added in the Rhino update. Shows up as a blank field, so field name is assumed. | 0 / 0 | 0 / 0 | event not in these journals: not checkable |
| `LaunchFighter` | `FighterType_Localised` | Added in the Rhino update. Shows up as _Localised, so field name is assumed. | 0 / 0 | 0 / 0 | event not in these journals: not checkable |
| `Loadout` | `Hot` | Removed in the Law and Disorder update | 1 / 114 | 0 / 11 | consistent, but the key was rare before too (1 of 114): no proof |
| `MassModuleStore` | `Items[].Hot` | Removed in the Law and Disorder update | 0 / 0 | 0 / 0 | event not in these journals: not checkable |
| `ModuleRetrieve` | `Hot` | Removed in the Law and Disorder update | 7 / 7 | 0 / 0 | no 4.5.0.0 line of this event: not checkable (key present in older lines, as a removal needs) |
| `ModuleStore` | `Hot` | Removed in the Law and Disorder update | 0 / 0 | 0 / 0 | event not in these journals: not checkable |
| `Statistics` | `Smuggling.Average_Profit` | Removed in the Law and Disorder update | 38 / 38 | 0 / 6 | confirmed |
| `Statistics` | `Smuggling.Black_Markets_Profits` | Removed in the Law and Disorder update | 38 / 38 | 0 / 6 | confirmed |
| `Statistics` | `Smuggling.Highest_Single_Transaction` | Removed in the Law and Disorder update | 38 / 38 | 0 / 6 | confirmed |
| `Statistics` | `Smuggling.Resources_Smuggled` | Removed in the Law and Disorder update | 38 / 38 | 0 / 6 | confirmed |
| `StoredModules` | `Items[].Hot` | Removed in the Law and Disorder update | 1296 / 1296 | 0 / 206 | confirmed |
| `StoredShips` | `ShipsHere[].Hot` | Removed in the Law and Disorder update | 18 / 18 | 0 / 5 | confirmed |
| `StoredShips` | `ShipsRemote[].Hot` | Removed in the Law and Disorder update | 28 / 28 | 0 / 7 | confirmed |

Read together:

- 16 keys are marked "Removed in the Law and Disorder update". **8 are on events this PC holds in both builds: 7 are confirmed** (in every older object, in no 4.5.0.0 object) **and 1 is consistent but proves nothing**, `Loadout.Hot`, which only 1 of 114 older lines held. **None is contradicted.**
- 6 are on events this PC holds only in the older build (`CommitCrime` ×3, `CrimeVictim` ×2, `ModuleRetrieve.Hot`): the key is in the older lines, as a removal needs, except `CommitCrime.Fine`, which no line here holds. Whether 4.5.0.0 writes them cannot be checked here.
- 2 are on events this PC does not hold (`MassModuleStore`, `ModuleStore`).
- The marks of the Rhino update are on `LaunchFighter` and `LaunchVessel`, which this PC does not hold.

Other texts that state a fact about what the game writes, not tied to an update: `EngineerProgress.RankProgress` "is never logged, but specified in the official journal docs" (in 0 of 75 lines here: agrees); three keys "Documented, but appears to be unused" on `ModuleStore` and `PowerplayVote` (events not held).

### (b) What the journals say changed, against the repository

For the 63 kinds of event with at least 3 lines in each build, and, flagged, the 16 with lines in both but fewer in one (`EjectCargo`, `FSSAllBodiesFound`, `Interdicted`, `MarketBuy`, `MissionAccepted`, `MultiSellExplorationData`, `PowerplayCollect`, `PowerplayDeliver`, `PowerplayJoin`, `PowerplayRank`, `Promotion`, `RedeemVoucher`, `SAAScanComplete`, `SellDrones`, `ShipyardSwap`, `ShipyardTransfer`): every key path that occurs in one build's lines and in none of the other's, where the object that would hold it does occur in the other build. 95 key paths.

"Chance of none there by luck" is the chance that the key would be missing from all of the other build's objects if the game still wrote it as often as before, taking the objects as independent. They are not independent (lines come in runs from one system or one session), so a figure such as 0.01 proves nothing; only the rows at "<0.000001" are read as changes of the update.

| Event | Key path | Seen in | Key in / objects, that build | Objects in the other build | Chance of none there by luck | Schema | Reading |
|---|---|---|---:|---:|---:|---|---|
| `ShipTargeted` | `Bounty` | 4.4.2.1 only | 160 / 1121 | 207 | <0.000001 | known, no mark | change of the update |
| `ShipTargeted` | `GlobalBounty` | 4.5.0.0 only | 91 / 207 | 1121 | <0.000001 | known, no mark | change of the update |
| `ShipTargeted` | `GlobalFine` | 4.5.0.0 only | 91 / 207 | 1121 | <0.000001 | known, no mark | change of the update |
| `ShipTargeted` | `LocalUnconfirmedFactionBounty` | 4.5.0.0 only | 146 / 207 | 1121 | <0.000001 | known, no mark | change of the update |
| `ShipTargeted` | `LocalUnconfirmedFactionFine` | 4.5.0.0 only | 146 / 207 | 1121 | <0.000001 | known, no mark | change of the update |
| `ShipTargeted` | `LocalUnconfirmedPowerBounty` | 4.5.0.0 only | 71 / 207 | 1121 | <0.000001 | known, no mark | change of the update |
| `ShipTargeted` | `LocalUnconfirmedPowerFine` | 4.5.0.0 only | 71 / 207 | 1121 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Crime.Notoriety` | 4.4.2.1 only | 38 / 38 | 6 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Smuggling.Average_Profit` | 4.4.2.1 only | 38 / 38 | 6 | <0.000001 | known, marked removed | change of the update |
| `Statistics` | `Smuggling.Black_Markets_Profits` | 4.4.2.1 only | 38 / 38 | 6 | <0.000001 | known, marked removed | change of the update |
| `Statistics` | `Smuggling.Highest_Single_Transaction` | 4.4.2.1 only | 38 / 38 | 6 | <0.000001 | known, marked removed | change of the update |
| `Statistics` | `Smuggling.Resources_Smuggled` | 4.4.2.1 only | 38 / 38 | 6 | <0.000001 | known, marked removed | change of the update |
| `Statistics` | `Crime.PP2_Bounties_Received` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Crime.PP2_Fines` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Crime.PP2_Highest_Bounty` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Crime.PP2_Total_Bounties` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Crime.PP2_Total_Fines` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Crime.Payoff_contact_Count` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Crime.Payoff_contact_Total` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Crime.Payoff_shipscan_Count` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Crime.Payoff_shipscan_Total` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Crime.Payoff_underworld_Count` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Crime.Payoff_underworld_Total` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Crime.Piracy_Demands_Total` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Crime.Piracy_Demands_Trustworthy` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Crime.Total_Cleared_Unclaimed_Bounties` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Crime.Total_Cleared_Unclaimed_Crimes` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Crime.pfb_highest` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Crime.pfb_received` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Crime.pfb_total` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Smuggling.illegalGoods_Average_Profit` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Smuggling.illegalGoods_Highest_ProfitPerItem` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Smuggling.illegalGoods_Highest_Single_Transaction` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Smuggling.illegalGoods_Profits` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Smuggling.illegalGoods_Qty` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Smuggling.stolenGoods_Average_Profit` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Smuggling.stolenGoods_Highest_ProfitPerItem` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Smuggling.stolenGoods_Highest_Single_Transaction` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Smuggling.stolenGoods_Profits` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `Statistics` | `Smuggling.stolenGoods_Qty` | 4.5.0.0 only | 6 / 6 | 38 | <0.000001 | known, no mark | change of the update |
| `StoredModules` | `Items[].Hot` | 4.4.2.1 only | 1296 / 1296 | 206 | <0.000001 | known, marked removed | change of the update |
| `StoredShips` | `ShipsHere[].Hot` | 4.4.2.1 only | 18 / 18 | 5 | <0.000001 | known, marked removed | change of the update |
| `StoredShips` | `ShipsRemote[].Hot` | 4.4.2.1 only | 28 / 28 | 7 | <0.000001 | known, marked removed | change of the update |
| `Docked` | `ActiveFine` | 4.4.2.1 only | 1 / 93 | 12 | 0.878 | known, no mark | not shown to be a change |
| `Docked` | `StationAllegiance` | 4.4.2.1 only | 23 / 93 | 12 | 0.033 | known, no mark | not shown to be a change |
| `EjectCargo` | `Type_Localised` | 4.4.2.1 only | 1 / 2 | 4 | 0.062 | known, no mark | not shown to be a change (event has fewer than 3 lines in one build) |
| `EngineerProgress` | `Engineer` | 4.4.2.1 only | 31 / 69 | 6 | 0.028 | known, no mark | not shown to be a change |
| `EngineerProgress` | `EngineerID` | 4.4.2.1 only | 31 / 69 | 6 | 0.028 | known, no mark | not shown to be a change |
| `EngineerProgress` | `Progress` | 4.4.2.1 only | 16 / 69 | 6 | 0.205 | known, no mark | not shown to be a change |
| `EngineerProgress` | `Rank` | 4.4.2.1 only | 22 / 69 | 6 | 0.100 | known, no mark | not shown to be a change |
| `FSDJump` | `Conflicts` | 4.4.2.1 only | 63 / 272 | 14 | 0.025 | known, no mark | not shown to be a change |
| `FSSSignalDiscovered` | `OpposingPower` | 4.4.2.1 only | 1 / 9426 | 208 | 0.978 | known, no mark | not shown to be a change |
| `FSSSignalDiscovered` | `SpawningFaction` | 4.4.2.1 only | 94 / 9426 | 208 | 0.124 | known, no mark | not shown to be a change |
| `FSSSignalDiscovered` | `SpawningFaction_Localised` | 4.4.2.1 only | 31 / 9426 | 208 | 0.504 | known, no mark | not shown to be a change |
| `FSSSignalDiscovered` | `SpawningPower` | 4.4.2.1 only | 8 / 9426 | 208 | 0.838 | known, no mark | not shown to be a change |
| `FSSSignalDiscovered` | `SpawningState` | 4.4.2.1 only | 94 / 9426 | 208 | 0.124 | known, no mark | not shown to be a change |
| `FSSSignalDiscovered` | `SpawningState_Localised` | 4.4.2.1 only | 66 / 9426 | 208 | 0.232 | known, no mark | not shown to be a change |
| `FSSSignalDiscovered` | `ThreatLevel` | 4.4.2.1 only | 102 / 9426 | 208 | 0.104 | known, no mark | not shown to be a change |
| `FSSSignalDiscovered` | `TimeRemaining` | 4.4.2.1 only | 102 / 9426 | 208 | 0.104 | known, no mark | not shown to be a change |
| `FSSSignalDiscovered` | `USSType` | 4.4.2.1 only | 102 / 9426 | 208 | 0.104 | known, no mark | not shown to be a change |
| `FSSSignalDiscovered` | `USSType_Localised` | 4.4.2.1 only | 102 / 9426 | 208 | 0.104 | known, no mark | not shown to be a change |
| `Interdicted` | `CombatRank` | 4.4.2.1 only | 1 / 1 | 1 | <0.000001 | known, no mark | not shown to be a change (event has fewer than 3 lines in one build) |
| `Interdicted` | `Faction` | 4.5.0.0 only | 1 / 1 | 1 | <0.000001 | known, no mark | not shown to be a change (event has fewer than 3 lines in one build) |
| `Interdicted` | `Interdictor_Localised` | 4.5.0.0 only | 1 / 1 | 1 | <0.000001 | known, no mark | not shown to be a change (event has fewer than 3 lines in one build) |
| `LoadGame` | `StartLanded` | 4.4.2.1 only | 3 / 38 | 6 | 0.611 | known, no mark | not shown to be a change |
| `Loadout` | `Hot` | 4.4.2.1 only | 1 / 114 | 11 | 0.908 | known, marked removed | not shown to be a change |
| `Location` | `Conflicts` | 4.4.2.1 only | 21 / 41 | 6 | 0.013 | known, no mark | not shown to be a change |
| `Location` | `Factions[].PendingStates` | 4.4.2.1 only | 32 / 227 | 31 | 0.009 | known, no mark | not shown to be a change |
| `Location` | `InSRV` | 4.4.2.1 only | 1 / 41 | 6 | 0.862 | known, no mark | not shown to be a change |
| `Location` | `Latitude` | 4.4.2.1 only | 3 / 41 | 6 | 0.634 | known, no mark | not shown to be a change |
| `Location` | `Longitude` | 4.4.2.1 only | 3 / 41 | 6 | 0.634 | known, no mark | not shown to be a change |
| `Location` | `OnFoot` | 4.4.2.1 only | 5 / 41 | 6 | 0.458 | known, no mark | not shown to be a change |
| `Location` | `StationAllegiance` | 4.4.2.1 only | 7 / 41 | 6 | 0.325 | known, no mark | not shown to be a change |
| `Market` | `CarrierDockingAccess` | 4.4.2.1 only | 3 / 15 | 5 | 0.328 | known, no mark | not shown to be a change |
| `MarketSell` | `StolenGoods` | 4.5.0.0 only | 4 / 5 | 4 | 0.002 | known, no mark | not shown to be a change |
| `MissionAccepted` | `Commodity` | 4.4.2.1 only | 5 / 12 | 1 | 0.583 | known, no mark | not shown to be a change (event has fewer than 3 lines in one build) |
| `MissionAccepted` | `Commodity_Localised` | 4.4.2.1 only | 5 / 12 | 1 | 0.583 | known, no mark | not shown to be a change (event has fewer than 3 lines in one build) |
| `MissionAccepted` | `Count` | 4.4.2.1 only | 5 / 12 | 1 | 0.583 | known, no mark | not shown to be a change (event has fewer than 3 lines in one build) |
| `MissionAccepted` | `DestinationSettlement` | 4.4.2.1 only | 3 / 12 | 1 | 0.750 | known, no mark | not shown to be a change (event has fewer than 3 lines in one build) |
| `MissionAccepted` | `DestinationStation` | 4.4.2.1 only | 9 / 12 | 1 | 0.250 | known, no mark | not shown to be a change (event has fewer than 3 lines in one build) |
| `MissionAccepted` | `Expiry` | 4.4.2.1 only | 12 / 12 | 1 | <0.000001 | known, no mark | not shown to be a change (event has fewer than 3 lines in one build) |
| `MissionAccepted` | `KillCount` | 4.4.2.1 only | 2 / 12 | 1 | 0.833 | known, no mark | not shown to be a change (event has fewer than 3 lines in one build) |
| `MissionAccepted` | `TargetFaction` | 4.4.2.1 only | 9 / 12 | 1 | 0.250 | known, no mark | not shown to be a change (event has fewer than 3 lines in one build) |
| `MissionAccepted` | `TargetType` | 4.4.2.1 only | 1 / 12 | 1 | 0.917 | known, no mark | not shown to be a change (event has fewer than 3 lines in one build) |
| `MissionAccepted` | `TargetType_Localised` | 4.4.2.1 only | 1 / 12 | 1 | 0.917 | known, no mark | not shown to be a change (event has fewer than 3 lines in one build) |
| `MissionAccepted` | `Target_Localised` | 4.5.0.0 only | 1 / 1 | 12 | <0.000001 | known, no mark | not shown to be a change (event has fewer than 3 lines in one build) |
| `ModuleBuy` | `SellItem` | 4.4.2.1 only | 3 / 42 | 5 | 0.690 | known, no mark | not shown to be a change |
| `ModuleBuy` | `SellItem_Localised` | 4.4.2.1 only | 3 / 42 | 5 | 0.690 | known, no mark | not shown to be a change |
| `ModuleBuy` | `SellPrice` | 4.4.2.1 only | 3 / 42 | 5 | 0.690 | known, no mark | not shown to be a change |
| `Promotion` | `Combat` | 4.4.2.1 only | 2 / 9 | 1 | 0.778 | known, no mark | not shown to be a change (event has fewer than 3 lines in one build) |
| `Promotion` | `Exobiologist` | 4.4.2.1 only | 1 / 9 | 1 | 0.889 | known, no mark | not shown to be a change (event has fewer than 3 lines in one build) |
| `Promotion` | `Explore` | 4.4.2.1 only | 4 / 9 | 1 | 0.556 | known, no mark | not shown to be a change (event has fewer than 3 lines in one build) |
| `RedeemVoucher` | `BrokerPercentage` | 4.4.2.1 only | 1 / 15 | 2 | 0.871 | known, no mark | not shown to be a change (event has fewer than 3 lines in one build) |
| `RedeemVoucher` | `Faction` | 4.4.2.1 only | 3 / 15 | 2 | 0.640 | known, no mark | not shown to be a change (event has fewer than 3 lines in one build) |
| `StoredModules` | `Items[].InTransit` | 4.4.2.1 only | 3 / 1296 | 206 | 0.620 | known, no mark | not shown to be a change |

Read together:

- **Removed by 4.5.0.0, as the journals show: 9 key paths. The schema marks 7 of them and knows the other 2 without a mark**: `Statistics.Crime.Notoriety` (in 38 of 38 older lines, 0 of 6) and `ShipTargeted.Bounty`.
  - `ShipTargeted.Bounty` more exactly: 381 older lines hold `LegalStatus`, and 160 of them `Bounty`; 146 lines of 4.5.0.0 hold `LegalStatus`, none `Bounty`, 91 `GlobalBounty` and all 146 `LocalUnconfirmedFactionBounty`. The schema still describes `Bounty` as "If Scan stage >= 3".
  - A likely reason, not a certain one: neither key was ever in a `required` list, so no line failed when the game stopped writing it. The commit of 2026-12-07 took the four `Smuggling` keys and `CommitCrime.Faction` out of their `required` lists and marked them; a key that was only optional can vanish with nothing to show it. That is not the whole rule (`Loadout.Hot` and `CommitCrime.Bounty` were optional and are marked). What follows either way: **a mark is reliable where it stands; the lack of a mark does not show that a key is still written.**
- **Added by 4.5.0.0: 34 key paths, all 34 known to the schema, each with a type the journal's values fit**: 6 on `ShipTargeted`, 18 in `Statistics.Crime`, 10 in `Statistics.Smuggling`. None carries a mark, since the repository marks no addition of this update. The six on `ShipTargeted` are typed `number`; all 616 values here are whole numbers.
- **Not known to the schema: 0.**
- The other 52 rows are keys the game writes only in some situations (a station with an allegiance, a system in conflict, an engineer's single update, stolen goods sold, a mission of some kind), or rows of an event with one or two lines in a build. Their absence from one build's few lines is not shown to be a change, and, `Loadout.Hot` apart, no schema text claims one.
- `Hot`, as the project found it: gone from `StoredModules.Items[]` (1,296 of 1,296 older entries, 0 of 206), from `StoredShips.ShipsHere[]` (18 of 18, 0 of 5) and `ShipsRemote[]` (28 of 28, 0 of 7), all marked; on `Loadout` the mark stands and the journals can neither confirm nor refute it.

**Values, not keys: the station services of `Docked`.** The schema gives `StationServices` no `enum`, only a text that lists words. Counting, for each word of that text and of Frontier's manual, the `Docked` lines that hold it: `facilitator` is in 21 of 93 older lines and in 0 of 12 lines of 4.5.0.0 (and in 6 of 27 and 0 of 4 `Location` lines); by the lines alone that could be luck (chance about 0.05), but it is the token of Interstellar Factors, which update 4.5.0.0 removed. The repository's text still lists "Facilitator". One word occurs only in 4.5.0.0, in 3 `Docked` lines; it is in no text of the repository. (It is a value read from the journal, so this report does not print it.) Neither is a failure of validation; both show that the repository's free text was not brought up to 4.5.0.0.

## The crime lines this PC holds

All are of build 4.4.2.1. All pass.

| Event | Lines | Pass | Keys the lines hold (lines with the key) | Schema keys no line here holds |
|---|---:|---:|---|---|
| `CommitCrime` | 4 | 4 | `CrimeType` 4, `Faction` 4, `Victim` 4, `Bounty` 4, `Victim_Localised` 1 | `Fine`, `Jurisdictions` and its nine keys |
| `PayFines` | 1 | 1 | `AllFines` 1, `Amount` 1, `Faction` 1, `ShipID` 1 | `BrokerPercentage`, `Faction_Localised` |
| `PayBounties` | 3 | 3 | `AllFines` 3, `Amount` 3, `BrokerPercentage` 3, `ShipID` 3 | `Faction`, `Faction_Localised` |
| `CrimeVictim` | 5 | 5 | `CrimeType` 5, `Offender` 5, `Bounty` 4, `Fine` 1 | `Offender_Localised`, `Jurisdictions` and its nine keys |

Key for key, the schema's old form matches: every key these lines hold is in the schema with the same JSON type (`Bounty`, `Fine`, `Amount`, `ShipID` integer; `BrokerPercentage` number; `AllFines` boolean; the rest string), and every key the schema requires (`CommitCrime`: `CrimeType`; `PayFines` and `PayBounties`: `Amount`, `ShipID`; `CrimeVictim`: `CrimeType`, `Offender`) is in every line. The three keys of `CommitCrime` the schema marks as removed are the old form's own: `Faction` and `Bounty` are in all four lines, `Fine` in none (these four crimes drew a bounty).

Two limits of this match. The schema of `CommitCrime` is looser than the old game was: `Faction` was required until the commit of 2026-12-07 and is optional now, because old and new form share one schema. And thirteen lines are a small sample.

## Other defects found in the repository

Found by reading the schema files, whether or not this PC holds the event:

- `ModuleBuyAndStore`: `required` names `Slot`, which is not among its properties. No line can pass. Not held here.
- `Died`: the keys of a `Killers` entry are written straight under `items` instead of under `items.properties`, and `required` sits on the array. A validator checks nothing inside `Killers`. The 3 `Died` lines here hold no `Killers`.
- Three objects allow any key: the entries of `ColonisationConstructionDepot.ResourcesRequired` and of `ColonisationContribution.Contributions` lack `additionalProperties: false`, and `NavRouteClear.Route[]` is an object with no properties at all (the 100 `NavRouteClear` lines here hold no `Route`).
- `LaunchFighter`: `FighterType` and `FighterType_Localised` have the titles `VesselType` and `VesselType_Localised`, and their descriptions say "field name is assumed". The repository says so itself when it guesses.
- No schema file fails to parse, and none writes a key twice.

How loose the schemas are, on the events held: of the 1,944 key paths their schemas list, 1,596 occur in these journals and 348 do not, which the comparison can say nothing about (122 of them are in `Statistics`, such as the fleet carrier block). Their schemas require 1,091 key paths; for 1,007 of them the object that holds the key occurs here, and the key is in every such object. Of the 589 optional key paths seen, 305 are in every object that could hold them (233 of those have at least 20 such objects).

## What the comparison cannot show

- It cannot prove the schema of a line this PC has never written. `CommitCrime` in its 4.5.0.0 form, `CrimeConfirm`, `CrimeBountyPayoff` and `Surrender` are all such lines. It shows how carefully the repository describes the lines it could be checked on, and that it followed update 4.5.0.0 in those.
- It checks a schema only as far as these journals go: 135 of 278 events, 1,596 of 1,944 key paths of those events, one older build, 1,933 lines of 4.5.0.0 from 5 files. A key the game writes rarely, or only in a situation this player was not in, was not tested.
- It cannot test what the schemas do not state. They have no `enum`, so no word of the game (a `CrimeType`, a `Type` of jurisdiction) is described beyond examples; examples were not compared with journal values.
- A passing line shows the schema is not too strict for it. It does not show the schema is strict enough: 305 of the 589 optional key paths seen here are in every object that could hold them, and a line that lacked one of those would pass too. The update test, part (b), is what covers that side, and only for keys that differ between the two builds.
- The marks of removal on `CommitCrime`, `CrimeVictim` and `ModuleRetrieve` could be checked only on their older half: the keys are there in 4.4.2.1. That 4.5.0.0 no longer writes them is the repository's word.
- The repository changed its crime schemas on 2026-12-05, 06, 07, 09 and 10. A comparison with the commit of one day says nothing of the next.

## How it was done

A scratch folder outside the repository, not kept: `repo/` is the clone; `scripts/` holds `survey.py` (keywords used), `validate.py` (the validator and the counts by build), `selftest.py`, `schemapaths.py` (the schemas as key paths, and the lint), `updatetest.py`, `keyforkey.py`, `secondpass.py` and `unlisted.py` (station service words; key counts of `ShipTargeted`), `genreport.py`; `out/` holds the two aggregate files they write, which contain counts, event names, key paths, type names and the two build versions only; `api/` holds the nine answers of `api.github.com`. Python ran with `-I`. Nothing was written into the journal folder, and nothing into the repository but this report.
