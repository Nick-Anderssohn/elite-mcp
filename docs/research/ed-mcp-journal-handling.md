# How ed-mcp reads the journal: what it adds to our research

**Date:** 2026-12-05
**Subject:** `pilotso11/ed-mcp` (TypeScript, MIT), version 0.12.0, commit `0081e8b44f133c9986c4dc7bb4a95bf5e9e08ef1` (2026-12-05). The code was read, not installed or run. All paths below are relative to the root of that repository.
**Baseline:** `docs/research/journal-files.md` and `docs/research/verification/journal-files.md`. Where ed-mcp only agrees with them, this report says so in one line.

**Labels**

- **VERIFIED**: read in ed-mcp's code or tests at the commit above; `path:line` given.
- **DOCUMENTED**: ed-mcp's docs, code comments, commit messages or pull-request threads say so; the place is given. A claim about the game is the author's claim unless evidence is named.
- **INFERRED**: my reasoning; the basis is given.

Nothing from ed-mcp's code, fixtures or wording is copied here beyond identifiers.

## Summary

- ed-mcp was built first for a Mac that reads a Syncthing copy of the journal; the Windows folder is only the default. Several of its rules (ignore a companion file older than the newest matching journal event) exist because sync delivers files out of order. The same rules guard against the game's own write order on one PC.
- It reads on demand with a 1 s memo and no watcher, like our plan. But it re-reads every changed file in full, keyed on `stat` size and mtime, and replays 14 days of events on each call. It keeps no disk cache and runs no background work.
- It has no login-block concept and no commander separation. Each snapshot event replaces only its own slice. That alone covers a block that arrives over a minute and the partial block after `Resurrect`.
- New to us: a stored-modules algorithm replayed against 1,002 real cases; `MaxJumpRange` means unladen with one jump's fuel, reserve excluded; `Missions.Expires` is seconds left; `ShipRedeemed` puts the ship in storage; `ModuleRetrieve` has no `StorageSlot`; a rolled-over part file has no location event; `EngineerCraft` names no ship.
- Contradicts us: its docs say `StoredModules` is written at login (we saw never). A comment says `Loadout` is written only on leaving outfitting (we saw it after `Embark`, `DockSRV` and at login).
- Weaker than ours: no material caps, no `Elements` category mapping, a case-sensitive `EngineerContribution` type test, silent loss of bad lines, a whole-file reread that trusts `stat`, and raw events (chat included) reachable by the model through `journal_events`.
- Not covered at all: `Status.json`, `NavRoute.json`, `ModulesInfo.json`, ranks, reputation, unclaimed bounties and bonds, stored ships, the fleet carrier, Legacy and beta clients.

---

## 1. Finding the journal folder

| Finding | Where | Label | Against our research |
|---|---|---|---|
| On Windows the default is the home directory plus `Saved Games\Frontier Developments\Elite Dangerous`, built from `os.homedir()`, not from the Saved Games known folder. | `src/config.ts:122-126` | VERIFIED | Ours recommends the known-folder API plus an override (§2.1). ed-mcp misses a relocated folder unless the user sets the override, as its README tells them to (`README.md:185`). |
| On other systems there is no default; every journal tool returns a "not configured" error that names `ED_JOURNAL_DIR`. | `src/config.ts:124-126`, `src/journal/service.ts:135-138` | VERIFIED | Not relevant to us (Windows only). |
| Override: `ED_JOURNAL_DIR`. A leading `~` is expanded; a relative path is refused, because the client's working directory is often `/`. | `src/paths.ts:6-12`, `src/config.ts:71-79` | VERIFIED | We plan an override; agrees. |
| Missing folder, a path that is a file, or an unreadable folder: `journal_status` returns a warning naming the case and the error code; the state tools throw a user error that points to `journal_status`. | `src/journal/service.ts:144-162`, `164-197`, `246-258` | VERIFIED | Ours does not say how to report it. Worth copying in our own words. |
| An empty folder that has an `Options` subfolder gets a hint: it is probably the settings folder under `%LOCALAPPDATA%`, which has the same name. The author says the real journal folder never has `Options` (PR #4 thread). | `src/journal/service.ts:189-195`, `484-491` | VERIFIED (code) / DOCUMENTED (claim) | Ours has the flat folder (§2.1) but not this common mistake. |

## 2. Which files, in what order

| Finding | Where | Label | Against our research |
|---|---|---|---|
| Two name patterns, new `YYYY-MM-DDTHHMMSS` and old `YYMMDDHHMMSS`, each with a two-digit part. A two-digit year becomes 20yy. | `src/journal/files.ts:12-13`, `20` | VERIFIED | Agrees. |
| Both patterns start with `Journal\.`, so `JournalBeta.` and `JournalAlpha.` files are never listed. | `src/journal/files.ts:12-13` | VERIFIED | Agrees with "ignore unless enabled". |
| Order: name time, then part, then mtime. Name times are parsed as if UTC and compared only with each other. The mtime tie-break is there for the hour the clock repeats when daylight saving ends. | `src/journal/files.ts:15-16`, `21`, `53-59` | VERIFIED | Ours: name time, ties by creation time. Both break exact ties only. INFERRED: in the repeated hour, two different names can still sort the wrong way round (a session started at 01:50 before the change sorts after one started at 01:10 after it). |
| The current file is the last one in that order. `journal_status` lists only the files that share the newest name time, that is all parts of the newest session. | `src/journal/service.ts:167`, `187`; `src/journal/files.ts:37-41` | VERIFIED | Agrees. |
| Continuation: no `Continued` handling. Parts sort after part 1 and their events are simply concatenated. The tests assume part 2 keeps part 1's datestamp. | `src/journal/service.ts:262-269`; `test/journal/files.test.ts:23-38`; `test/journal/status.test.ts:69-81` | VERIFIED (code, tests) / INFERRED (that the game does keep the datestamp: no evidence given) | Ours does not say which datestamp part 2 gets. |
| A new file is noticed because the folder is listed again on every state build; there is no watcher. A file that vanishes between listing and `stat` is skipped. | `src/journal/service.ts:248`; `src/journal/files.ts:32`, `45-50` | VERIFIED | Agrees with "no watcher". |

## 3. Reading new content

| Finding | Where | Label | Against our research |
|---|---|---|---|
| On demand only. A state build is reused for 1 s. Watching files is out of scope in its design. | `src/journal/service.ts:37`, `235-244`; `docs/superpowers/specs/2026-10-13-journal-source-design.md:137` | VERIFIED / DOCUMENTED | Agrees with our fixed design point. |
| It does **not** read only what was added. Each file is cached with the size and mtime from `stat`. When either differs, the whole file is read and parsed again. Then every kept event of the 14-day window is replayed into a fresh state. | `src/journal/reader.ts:19-24`, `38`; `src/journal/service.ts:261-271`; `src/journal/state.ts:207` | VERIFIED | Disagrees with our plan (append-only reads from a saved offset, applied once). It also trusts `stat` to change while the game holds the file open, which our §6.2 calls into doubt. Whether Node's `stat` on Windows reads the directory entry or the open file: not checked. |
| Half-written last line: any line that fails to parse is skipped. Because the whole file is read again once it grows, the line is picked up when complete. | `src/journal/reader.ts:26-34`; test `test/journal/reader.test.ts:10-26` | VERIFIED | Our offset reader gets the same safety only if it never moves past the last newline. Agrees with our plan. |
| Line endings: split on an optional CR before LF. The test fixtures use LF only. | `src/journal/reader.ts:24`; `test/helpers/journal.ts:13` | VERIFIED | Ours: the game writes CRLF. Our fixtures should use CRLF. |
| Byte-order mark: not handled; the text is parsed as read. | `src/journal/reader.ts:24`, `28` | VERIFIED (no handling) / INFERRED (a BOM would make the first line, the `Fileheader`, fail and vanish silently) | Ours saw no BOM. Stripping one is cheap. |
| Numbers above 2^53: plain JSON parsing, no reviver, so ids become doubles. Ids are compared as numbers: mission ids as map keys, market ids, system addresses. | `src/journal/reader.ts:28`; `src/journal/state.ts:127`, `327-333`, `699-700`; `src/journal/bodies.ts:27-35` | VERIFIED (code) / INFERRED (precision loss above 2^53) | Ours advises int64 (§7.7). Nothing new. |
| Very large files: the whole file is held as one string. A fix avoids spreading a huge array into a call, which overflowed the stack. A test reads a 200,000-line file. The reader keeps only named events, plus each file's last event to date it. | `src/journal/service.ts:264-265`; `test/journal/service.test.ts:149-154`; `src/journal/reader.ts:31`, `36-37`; `src/journal/service.ts:70-79` | VERIFIED | Ours avoids the problem by reading appended bytes. |
| A line that does not parse, or lacks a string `event` or `timestamp`, is dropped with no count and no warning. Unknown events are dropped by the keep set or ignored by the state switch. | `src/journal/reader.ts:29`, `31-34`; `src/journal/state.ts:419-805` | VERIFIED | Ours says ignore unknown events; it does not say whether to report bad lines. |
| A file that cannot be read becomes a warning; the other files are still used. | `src/journal/service.ts:262-269`; test `test/journal/service.test.ts:156-170` | VERIFIED | Ours lacks it; worth copying. |

## 4. Start-up

| Finding | Where | Label | Against our research |
|---|---|---|---|
| How far back: every file whose name time is within 14 days of the newest name time. The filter runs on names before any `stat`, so old files cost nothing. | `src/journal/service.ts:35`, `248`; `src/journal/files.ts:26-41` | VERIFIED | Ours: from the newest `Commander`, plus a history index. Different approach. |
| State not written at login: stored modules come from the newest `StoredModules` in the window, else null. A mission listed by `Missions` whose `MissionAccepted` is older than the window becomes a stub flagged as missing details. Suits and weapons appear only if an event in the window names them. Stored ships, the carrier and unclaimed bounties are not built at all. | `src/journal/state.ts:113-114`, `502-529`, `754-796`; `src/tools/journal.ts:113`, `182` | VERIFIED | A bounded look-back instead of an index. See design item 13. |
| No disk cache. All caches are per process and in memory: parsed files, a second reader for raw events that holds the two newest files, and the 1 s state memo. Files that leave the window are dropped. Nothing under `src/journal` writes a file. | `src/journal/reader.ts:8-11`, `42-45`; `src/journal/service.ts:38-39`, `122`, `125`, `270`, `331` | VERIFIED | Ours proposes an on-disk cache under `%LOCALAPPDATA%`. |
| Start-up time is not measured anywhere in the repository. A reviewer on PR #4 warned that the first 14-day read can exceed a 3 s ship-lookup timeout on a large folder; there was no reply. | PR #4 review thread; `src/stations/search.ts:29` | DOCUMENTED (reviewer's claim) | Ours: "tens of milliseconds" for one file, INFERRED. Still unmeasured. |
| One long-time player's history: 796 journal files from 2018 to 2026, and 846 in a later count. | `docs/research/travel-time.md:386`; PR #109 body | DOCUMENTED | Ours extrapolated "thousands of files" (§6.5). This is the first real figure, from one player. |

## 5. The login block

| Finding | Where | Label | Against our research |
|---|---|---|---|
| Nothing is reset at `Commander` or `LoadGame`. Each snapshot replaces only its own slice: `Materials` (cleared, then filled), `EngineerProgress` with an `Engineers` list, `Missions` (prunes and adds stubs), `Cargo` with `Inventory` for the ship, `Loadout`, `StoredModules`, `Location`. | `src/journal/state.ts:420-442`, `459-486`, `502-529`, `614-629`, `754-804` | VERIFIED | Our fixed point says "not a full reset". ed-mcp goes further: no reset at all. |
| `LoadGame` sets commander and credits. If `Ship` names a suit, taxi, fighter or SRV (one pattern), the ship is left alone. Otherwise it sets type, `ShipID`, name and ident, and clears jump range, cargo capacity and fuel capacity when the type differs from the known ship. | `src/journal/state.ts:133`, `423-439`; tests `test/journal/state.test.ts:81-122` | VERIFIED | Agrees with our correction about on-foot and SRV loads. Adds the clear-on-different-hull rule. |
| A block that arrives over time needs no special case: until an event of the new block arrives, its slice keeps the previous session's value. | from the row above | INFERRED | Ours asks for an "incomplete block" rule; per-slice replacement gives it for free. |
| `Died` and `Resurrect` get no handling in the state. `Died` is read only by the exobiology code. The `Location`, `Loadout`, `Cargo` and `Missions` that follow `Resurrect` apply like any other snapshot. | `src/journal/bodies.ts:15`, `152`; no case in `src/journal/state.ts` | VERIFIED (absence) / INFERRED (effect) | Ours wants a "partial re-snapshot" rule; per-slice replacement covers it too. |

## 6. More than one commander, and game versions

| Finding | Where | Label | Against our research |
|---|---|---|---|
| Commanders are not kept apart. `FID` is never read (no match in `src/`). All files in the window feed one state; the commander's name is the last `Commander.Name` or `LoadGame.Commander`. | `src/journal/state.ts:420-425` | VERIFIED | Ours keys state by FID. |
| Effect after a switch: the other commander's missions, stored modules and suits linger until the new commander's snapshots replace them. Suits and weapons never go, because the on-foot state has no reset. | `src/journal/foot.ts:105-249` | INFERRED from the code | Confirms that ours needs the FID rule and a test for it. |
| Legacy against Live: not handled. `Fileheader.gameversion` is only shown by `journal_status`. | `src/journal/service.ts:219-220` | VERIFIED | Ours: `gameversion` below 4.0.0 is Legacy. |
| Horizons against Odyssey: not handled. A missing `ShipLocker.json` is treated as normal (no Odyssey, or never on foot). | `src/journal/service.ts:374-375` | VERIFIED | Ours uses `LoadGame.Horizons`, `LoadGame.Odyssey`, `Fileheader.Odyssey`. |

## 7. Companion files

| File | Read? | When, and how a bad file is treated | How it is reconciled with the journal | Where | Label |
|---|---|---|---|---|---|
| `Status.json` | No | Its design lists it as out of scope. | n/a | `docs/superpowers/specs/2026-10-13-journal-source-design.md:135`; no reader in `src/` | VERIFIED |
| `Cargo.json` | Yes | On every state build. Missing or unparseable: silently ignored (a reviewer asked for a warning on PR #4; no change). | Used only if `Vessel` is `Ship` or absent **and** its `timestamp` is not older than the newest `Cargo` event (string comparison). Otherwise the cargo is the last `Cargo` event with `Inventory` for the ship. | `src/journal/service.ts:272-278`, `335-358`; `src/journal/state.ts:614-619`; tests `test/journal/service.test.ts:46-67`, `141-147` | VERIFIED |
| `ShipLocker.json`, `Backpack.json` | Yes | On every state build. Missing: null, no warning. Unreadable or unparseable: null with a warning. Items owned by a mission are left out. The `ShipLocker` and `Backpack` journal events are never used: the author says they repeat the whole list (about 20 KB) too often to keep. | The value is used, but a warning is added when the file is older than the newest event that changes it (two fixed lists of events). | `src/journal/service.ts:50-68`, `275-276`, `360-391`; `src/journal/foot.ts:251-286` | VERIFIED / DOCUMENTED (the 20 KB reason) |
| `Market.json`, `Outfitting.json`, `Shipyard.json` | Yes | On demand, at every call. Null unless the file has `StationName`, `StarSystem`, a numeric `MarketID` and a parseable `timestamp`. | None; the tools compare the file's station with where the player is. A market `Demand` of 1 with `DemandBracket` 0 means no demand (found in the author's own file, PR #28). | `src/journal/service.ts:393-423`, `477-482` | VERIFIED / DOCUMENTED (the quirk) |
| `NavRoute.json`, `ModulesInfo.json`, `FCMaterials.json` | No | | | no reader in `src/` | VERIFIED |

Against our research: ours already prefers the files for cargo, locker and backpack. ed-mcp adds the timestamp comparison as the reconciliation rule. It does not retry a half-written file within a call; the next call tries again (`src/journal/service.ts:354-356`, `381-384`, `399-401`). Ours retries up to about five times. When `Cargo.json` describes the SRV, ed-mcp falls back to the last ship `Cargo` event with `Inventory`, which can date from the login (INFERRED from `service.ts:347-349` and `state.ts:614-619`). Ours keeps SRV cargo separate.

## 8. Current location

| Finding | Where | Label | Against our research |
|---|---|---|---|
| Events: `Location` (docked as the event says), `FSDJump` (not docked), `CarrierJump` (docked as the event says), `Docked`, `Undocked`. Fields: `StarSystem`, `StationName`, `StationType`, `MarketID`, `DistFromStarLS`. | `src/journal/state.ts:393-400`, `440-458` | VERIFIED | Agrees; ours has more events. |
| A carrier jump while docked keeps the player docked and moves the system. | `src/journal/state.ts:446-448` | VERIFIED | Agrees. No test covers it. |
| On foot: no `Embark` or `Disembark`, no `BodyType`, no `Status.json`. An on-foot `Location` inside a station (`Docked:false`) therefore reports no station. | `src/journal/state.ts:393-400`, `440-442` | INFERRED from the code | Ours has the correction (use `BodyType` "Station" and `Body`). |
| Taxi and fighter: a `LoadGame` naming one leaves the ship alone. `Taxi` and `Multicrew` flags are not read. | `src/journal/state.ts:133`, `428` | VERIFIED | Ours lists the flags. |
| Death: no handling; the `Location` after `Resurrect` sets the place. | no case in `src/journal/state.ts` | INFERRED | |
| Supercruise and body approach: no body is tracked. `SupercruiseEntry`, `SupercruiseExit`, `ApproachBody`, `Touchdown` are not read. | no match in `src/` | VERIFIED | Ours lists them. |
| A rolled-over part file starts with no location event, so code that resets per file loses the current system. ed-mcp's raw-event filter takes each file's starting system from the newest location event before it. `StartJump` names the destination, so it is placed where the jump starts. | `src/journal/service.ts:309-313`, `323-325`; `src/journal/events.ts:40-45`, `64`; PR #83 thread | VERIFIED / DOCUMENTED | Ours lacks this. Our carried state handles it, but a test is worth having. |

## 9. Ship and loadout

| Finding | Where | Label | Against our research |
|---|---|---|---|
| The state keeps `Ship`, `ShipID`, `ShipName`, `ShipIdent`, `MaxJumpRange`, `CargoCapacity`, `FuelCapacity.Main`, and per slot the item and `BlueprintName`, `Level`, `Quality`, `ExperimentalEffect`. | `src/journal/state.ts:459-477` | VERIFIED | Agrees. |
| For build statistics it hands over the newest raw `Loadout` in the window. That reader uses `Slot`, `Item`, `On`, `Priority`, `BlueprintName`, `Level`, `ExperimentalEffect` and `Modifiers`; it does not use `Quality`. Each modifier becomes `Value / OriginalValue`, or an absolute value for some features (percentages divided by 100); `DamagePerSecond` is treated specially. | `src/journal/service.ts:285`, `460-463`; `src/tools/build.ts:148-157`; `src/ships/build.ts:413-462`; `src/ships/engineering.ts:223-251` | VERIFIED | Ours lists the fields; this is one way to read `Modifiers`. |
| That raw `Loadout` is not patched with later `EngineerCraft` or module events, so build statistics lag until the game writes the next `Loadout`. Its stored-module code does patch a per-slot model (section 11). | `src/tools/build.ts:150-156` | INFERRED from the code | Ours says apply `EngineerCraft` yourself (§3, §7.11). ed-mcp shows the cost of not doing so in one place. |
| `ShipyardSwap` and `ShipyardNew` start a ship whose loadout is unknown until its `Loadout`. `ShipRedeemed` does not change the ship flown: a redeemed ship goes into storage. | `src/journal/state.ts:275-283`, `487-501` | VERIFIED / DOCUMENTED (the game rule, commit `852b6a9` message) | Ours lists `ShipRedeemed` as undocumented with no meaning. Adds the meaning. |
| `MaxJumpRange` is the range with no cargo and only one jump's fuel, and the reserve tank is left out of the mass. The author's formulas matched the game's value for four real `Loadout` events to about 1e-5. The travel default uses 85 % of it because it is a best case. | `src/ships/calc/core.ts:154-155`, `171`; PR #33 body; `docs/tools.md:604` | DOCUMENTED (claim with evidence) | Ours lists the field without its meaning. Adds it. |
| Power is computed from module data (downloaded coriolis-data), by priority, retracted and deployed. `ModulesInfo.json` is not read. | `src/ships/calc/core.ts:72-129` | VERIFIED | Ours (group A) uses `ModulesInfo.json` plus a small power-plant table. |
| Credits come from `LoadGame.Credits` only. They are not labelled as the value at login. | `src/journal/state.ts:425` | VERIFIED | Ours notes the same limit and `Status.json` `Balance`. |
| One real 2026 `Loadout` fixture has no `HullValue`. | `test/fixtures/builds/loadout-corsair.json` (no `HullValue` key) | VERIFIED (fixture) / cause unknown | Ours lists `HullValue` as a field. Do not require it. |

## 10. Materials and cargo

| Event | Effect in ed-mcp | Where | Against our research |
|---|---|---|---|
| `Materials` | clear all three kinds, then fill | `src/journal/state.ts:620-629` | Agrees |
| `MaterialCollected` / `MaterialDiscarded` | + / − `Count` | `630-635` | Agrees |
| `MaterialTrade` | − `Paid.Quantity`, + `Received.Quantity` | `636-652` | Agrees |
| `EngineerCraft` | − each of `Ingredients` | `673-675` | Agrees |
| `Synthesis`, `TechnologyBroker` | − each of `Materials` | `678-683` | Agrees |
| `ScientificResearch` | − `Count` | `684-686` | Agrees |
| `EngineerContribution` | − `Quantity` of `Material`, only when `Type` is exactly `Material` or `Materials` | `687-691` | **Disagrees.** The manual spells the value `materials` (lower case). Ours tests for the `Material` field. |
| `MissionCompleted` | + each of `MaterialsReward`; also ends the mission | `692-697` | Agrees |

Other findings (all VERIFIED unless marked):

- The category is matched by substring, ignoring case, against raw, manufactured and encoded (`src/journal/state.ts:137-142`). There is no mapping for `Elements`. With no usable category, the material is looked up among those already held; a material not held is dropped (`state.ts:357-363`; test `test/journal/state.test.ts:825-832` pins the drop). INFERRED: a raw reward tagged `Elements` for a material at zero is lost. Ours maps `Elements` to Raw and can look categories up in a table.
- No caps. Counts are only kept at zero or above, and a zero entry is removed (`state.ts:367-369`; no cap anywhere in `src/materials` or the catalog code). **Disagrees** with ours: clamp to the cap after every event.
- No drift check. The next `Materials` snapshot simply replaces everything (`state.ts:620-629`).
- `TechnologyBroker` in a real 4.4 journal carries `Materials` with `Category`, and no `ItemsPaid`. Two automated reviewers on PR #4 claimed the opposite from older documentation and withdrew when the author quoted a real event; a test now pins the shape (`test/journal/state.test.ts:805-823`). DOCUMENTED. Agrees with ours; also a warning that community docs carry beta-era shapes.
- Cargo comes from `Cargo.json` or the last ship `Cargo` event with `Inventory` (section 7). No cargo deltas. `Stolen` counts as true when it is 1 or `true`; `MissionID` is kept (`state.ts:144-151`). Agrees with ours.

## 11. Engineers, missions, ranks, bounties and bonds, fleet

**Engineers.** A list snapshot replaces all engineers; a single-engineer update merges into the known entry and keeps rank fields it leaves out. Engineers are keyed by name. (`src/journal/state.ts:402-414`, `797-804`; tests `test/journal/state.test.ts:1143`, `1182`.) VERIFIED. The comment that single updates can omit rank fields (`state.ts:405`) is DOCUMENTED. Agrees with ours and adds that omission.

**Missions.** VERIFIED in `src/journal/state.ts`:

- `MissionAccepted` gives the details: faction, destination, expiry, reward, passengers, commodity, count, kill count, target faction, wing, type, and as origin the system and station where the player was (`698-725`).
- `MissionCompleted`, `MissionFailed` and `MissionAbandoned` remove it (`692-697`, `750-753`).
- The `Missions` snapshot drops every mission it does not list as active or complete, marks the complete ones, and adds a stub for any listed mission whose details are not in the window (`754-796`).
- In that snapshot `Expires` is taken as seconds left, and complete entries carry 0, meaning no expiry (`767-779`). The meaning is the author's claim: DOCUMENTED.
- `MissionRedirected` updates the destination. Back to the origin means complete; anywhere else means active (`735-749`; fixed after a review on PR #6).
- `CargoDepot` gives delivery progress (`726-734`).

Ours lacks the `Expires` unit and the redirect rule; the rest agrees.

**Ranks, reputation, statistics, Powerplay, squadron:** not read (no match in `src/`). VERIFIED.

**Bounties and bonds.** `Bounty` and `FactionKillBond` are counted only for massacre missions, by `VictimFaction` (`src/journal/massacre.ts:5-9`, `76-91`). `RedeemVoucher` only marks a plan step done (`src/actionEvents.ts:18`). There is no unclaimed total. VERIFIED. Nothing to learn for group A.

**Stored ships and the fleet carrier:** not read. VERIFIED.

**Stored modules.** The most valuable part for our fleet cycle. The commit message of `852b6a9` and `docs/tools.md:521` say that a replay over the author's journals from 2018 to 2026 matched the game's next `StoredModules` in all 1,002 cases (34 differed before the fix). DOCUMENTED. The rules, all VERIFIED in `src/journal/state.ts`:

| Event | Rule | Lines |
|---|---|---|
| `StoredModules` | replaces the whole list; an item in transit has no place | `502-529` |
| `ModuleStore`, `MassModuleStore` | add at the event's market, in the current system, with no storage slot until the next `StoredModules` | `286-304`, `530-539` |
| `ModuleBuyAndStore` | adds | `552-554` |
| `ModuleBuy` | stores the old module when `StoredItem` is present, with the engineering the slot had | `555-565` |
| `ModuleRetrieve` | removes the retrieved module, then stores the swapped-out one, unless it came with a redeemed ship (the game drops those) | `324-355`, `566-585` |
| `ModuleSellRemote` | removes, by storage slot or, for one stored since the snapshot, by symbol | `313-322`, `586-590` |
| `FetchRemoteModule` | marks it in transit; it arrives at the station docked at when fetched, after `TransferTime` seconds | `376-391`, `591-613` |
| `EngineerCraft` | names no ship: applies to the current ship's slot; keeps blueprint, grade and quality the event omits; a new blueprint clears the experimental | `653-672` |
| `ModuleSwap` | an empty slot is named `Null` | `256`, `543-551` |

Evidence the author gives from real journals (DOCUMENTED, PR #109 thread): none of 251 `ModuleRetrieve` events carried a `StorageSlot`; for engineered ones, `Quality` matched the stored module in 82 of 82 cases, so it is the tie-breaker. All 91 `EngineerCraft` events that applied an experimental also carried `BlueprintName`, `Level` and `Quality`. A fetched module is still listed in transit at the very second it is due (`state.ts:380`).

**Contradiction.** `docs/tools.md:521` says the game writes `StoredModules` at login. Our verification found it in no login block (row 29: never at load). ed-mcp's code does not rely on the claim.

**Gaps ed-mcp documents:** missions accepted before the window have only name and expiry (`src/tools/journal.ts:182`); suits and weapons not used lately can be missing (`src/tools/journal.ts:113`); massacre counts are an estimate (`src/tools/journal.ts:20-23`); the locker warning ignores `Embark`, `Died` and mission rewards (PR #115, deferred); old depot missions get no delivery step (PR #112, deferred).

## 12. Privacy

| Finding | Where | Label |
|---|---|---|
| The commander's name reaches the model through `journal_status` and `journal_commander`; so do the ship's name and ident, credits, location and mission factions. | `src/journal/service.ts:212-218`; `src/tools/journal.ts:89-99`; `src/journal/state.ts:99-108`, `436-437` | VERIFIED |
| `journal_events` returns raw events of any type as the game wrote them, newest first, filtered by name, time and system, with arrays cut at 20 entries. Its reader has no keep filter, so chat, friends and wing events are reachable. | `src/tools/journal.ts:317-350`; `src/journal/events.ts:3-16`; `src/journal/service.ts:122` | VERIFIED (code) / INFERRED (nothing excludes those events) |
| Nothing is dropped for privacy. The state reader drops unneeded events only to save memory. | `src/journal/service.ts:70-79`; `src/journal/reader.ts:13` comment | VERIFIED |
| The privacy page says nothing goes to the author and journal values are used as search inputs; it lists `Cargo.json` and the three station files but not `ShipLocker.json` or `Backpack.json`, which the code also reads. | `PRIVACY.md:7`, `22` | DOCUMENTED |

Against ours: our fixed design point (no raw line reaches the model; chat, friends and wing dropped at decoding) is stricter. ed-mcp is not a model here.

## 13. Tests

**Fixtures.** Hand-made. A helper writes one JSON object per line with LF endings (`test/helpers/journal.ts:4-20`), with placeholder names. A few event shapes were taken from real events with the values replaced (comments at `test/journal/state.test.ts:530`, `724`, `806`). The build fixtures `test/fixtures/builds/loadout-*.json` are real `Loadout` events with the ship name and ident removed (`test/fixtures/builds/README.md:6`). One SLEF fixture, `test/fixtures/slef/journal-loadout-typex.json`, still has `ShipName` and `ShipIdent` keys; I did not look at their values. PR #83 says its fixtures carry no commander name, FID or real faction. Nothing was copied.

Edge cases its tests name. "Ours" marks the ones worth a test of our own.

| Edge case | ed-mcp test | Ours |
|---|---|---|
| Both name formats; non-journal names ignored | `test/journal/files.test.ts:8`, `23` | yes |
| Ties on name time and part broken by mtime | `test/journal/files.test.ts:40` | yes (DST) |
| Window keeps only names within N days of the newest | `test/journal/files.test.ts:53` | if we adopt a window |
| Invalid and partial lines skipped; a grown file re-read | `test/journal/reader.test.ts:10` | yes, as "a line completed by a later append is applied once" |
| 200,000-line file | `test/journal/service.test.ts:149` | yes, as a size test |
| One unreadable file becomes a warning; the rest is used | `test/journal/service.test.ts:156` | yes |
| Missing folder, empty folder, a path that is a file, the settings folder | `test/journal/status.test.ts:20`, `83`, `91`, `96` | yes |
| Commander found in an earlier file when the newest has none | `test/journal/status.test.ts:57` | yes |
| Highest part of a session is the current file | `test/journal/status.test.ts:69` | yes |
| Newest file has no readable events; last timestamp does not parse; clock behind the journal | `test/journal/status.test.ts:134`, `140`, `48`; `test/journal/service.test.ts:261` | yes |
| A part file after rollover starts in the previous file's system | `test/journal/service.test.ts:382`; `test/journal/events.test.ts:45` | yes |
| `Cargo.json` older than the newest `Cargo` event is ignored; no `Cargo.json` at all | `test/journal/service.test.ts:55`, `141` | yes |
| Locker file older than a change in the journal warns; unreadable warns; missing does not | `test/journal/service.test.ts:91`, `112`, `121` | yes |
| Station file missing, invalid JSON, or without a station gives nothing | `test/journal/station-files.test.ts:45`, `52` | yes |
| `LoadGame` naming a suit, taxi, fighter or SRV keeps the ship | `test/journal/state.test.ts:107` | yes |
| `LoadGame` with a different hull clears loadout facts; a swap clears them | `test/journal/state.test.ts:43`, `81` | yes |
| Every material delta applied to a snapshot; `TechnologyBroker` in the live shape; never below zero; a second snapshot replaces all | `test/journal/state.test.ts:770`, `805`, `825`, `834` | yes, plus caps |
| Missions across files; pruned by `Missions`; kept when complete; stub before the window; redirect to origin completes, elsewhere reactivates | `test/journal/state.test.ts:911`, `969`, `978`, `990`, `1102`, `999`, `1031` | yes |
| Engineers: snapshot plus updates; an update without rank fields | `test/journal/state.test.ts:1143`, `1182` | yes |
| Stored modules: null before the first snapshot; engineering of a stored module from the fitted slot; experimental keeps engineering; found by symbol before it has a slot; fetch arrives after transfer time; redeemed ship's modules dropped; two alike modules told apart by quality | `test/journal/state.test.ts:243`, `347`, `432`, `509`, `550`, `584`, `608`, `690` | yes, for the fleet cycle |
| `as_of` is the newest event; no events at all | `test/journal/state.test.ts:1212` | yes |

## 14. History

The issue tracker has nothing journal-specific (19 issues; the only related one, #18, asked to read the station files). The journal pitfalls are in the pull-request threads and the squash-commit messages. Each row is DOCUMENTED at the place given.

| Pitfall found | Where | Cause in one line |
|---|---|---|
| A reviewer told the author to read `ItemsPaid` for `TechnologyBroker` | PR #4 | Community docs keep a 3.0-beta shape; live 4.4 writes `Materials` with `Category`. |
| Cargo from an old `Cargo.json` next to a newer journal | PR #4 thread | Sync delivered the log before the file; fixed by comparing timestamps. |
| `journal_status` could report part 1 while part 2 held the newest data | PR #4 | Only the newest name time was opened; a test now covers two parts. |
| Users syncing the wrong "Elite Dangerous" folder | PR #4, `src/journal/service.ts:484-491` | The settings folder under `%LOCALAPPDATA%` has the same name. |
| Stack overflow on very long journals | squash `e79245b` | A huge event array was spread into one call. |
| Ship facts wrong after loading on foot or in a taxi, fighter or SRV | squash `e79245b` | `LoadGame.Ship` names the suit or vehicle, not the ship. |
| Completed missions and old missions vanished | squash `e79245b` | `Missions` lists complete-but-not-handed-in missions, and missions older than the window. |
| Single-engineer updates wiped known rank data | squash `e79245b` | The update can omit rank fields; merge instead of replace. |
| A mission stayed complete after a second redirect | PR #6 | Only "back to origin" means complete; every redirect must set the status. |
| Events after a log rollover were placed in no system | PR #83 | A part file starts with `Fileheader`, not a location event. |
| Biological signals not counted from the FSS on non-English clients | PR #83 | FSS and surface scans use different `Type` symbols; `_Localised` is in the game language. |
| A second organic sample counted as the first | PR #83 | Its `Log` was outside the window. |
| Stale organic sampling progress | PR #85 | Starting another species or dying drops an unfinished sample. |
| A first-mapped bonus reported for a body already mapped | PR #91 | Scans of one body disagree; any true `WasMapped` must win over a later false. |
| Massacre kills credited to expired missions | PR #103 | The game fails a mission at expiry before the journal says so. |
| Stored modules wrong in 34 of 1,002 replays | squash `852b6a9` | Engineering read only from `Loadout`, which lags module changes; new storage has no slot; fetches are in transit; redeemed-ship modules are dropped. |
| `ShipRedeemed` handled as a new ship flown | squash `852b6a9` | A redeemed ship goes into storage. |
| An experimental could wipe a slot's engineering | PR #109 | Guard for an event that omits the blueprint fields (none of 91 real ones did). |
| The wrong one of two alike stored modules removed | PR #109 | `ModuleRetrieve` has no `StorageSlot`; match on `Quality`. |
| Locker warnings for changes that never touch the locker | PR #115 | Ship-side `TechnologyBroker`, `EngineerContribution` and `Synthesis` spend ship materials only. |
| Exported goods counted as wanted | PR #28 | `Market.json` writes `Demand` 1 with `DemandBracket` 0 for exports. |
| Suit type unknown after `BuySuit` (reviewer, rated High) | PR #115 thread, `src/journal/foot.ts:112` | The reviewer says `SuitName` holds an unresolved `$..._name;` token there. No reply; the code still prefers `SuitName`. Unconfirmed. |

## 15. How the game writes its files: ed-mcp's claims

None of these comes with evidence from a running game unless noted.

| Claim | Where | Label |
|---|---|---|
| The game appends while it runs, so the last line may be incomplete. | `src/journal/reader.ts:26`; design spec line 40 | DOCUMENTED (claim) |
| Companion files can be caught half-written while the game saves them; the next call reads them again. | `src/journal/service.ts:355`, `382`, `400` | DOCUMENTED (claim) |
| A companion file that cannot be opened for a reason other than "missing" may be held by the game. | `src/journal/service.ts:374` | DOCUMENTED (claim) |
| `ShipLocker.json` and `Backpack.json` are rewritten in full on every change; their journal events repeat the list. | `src/journal/service.ts:360-363`; `src/journal/foot.ts:1-4` | DOCUMENTED (claim) |
| The station files are rewritten each time their screen opens. | `src/journal/service.ts:393` | DOCUMENTED (claim); agrees with ours |
| Newer builds keep the cargo list in `Cargo.json` and leave it out of the `Cargo` event. | `src/journal/service.ts:335`; `src/journal/state.ts:615` | DOCUMENTED (claim); agrees with ours |
| The game writes a `Loadout` only on leaving outfitting. | `src/journal/state.ts:234-237`; `docs/tools.md:521` | DOCUMENTED (claim). **Too narrow** against ours: we saw `Loadout` after `Embark`, `DockSRV`, `ShipyardSwap` and at login. Whether one is also written inside outfitting right after a purchase is open. |
| `StoredModules` is written at login. | `docs/tools.md:521` | DOCUMENTED (claim). **Contradicts** ours (never at load). |
| A file can vanish between listing and `stat` while the game or sync runs. | `src/journal/files.ts:45` | DOCUMENTED (claim). For the game alone this contradicts ours (journals are never deleted); likely a sync effect. INFERRED. |
| The order of writes between a journal event and its companion file can differ on the reader's side. | `src/journal/service.ts:335-336`, `361-363` | DOCUMENTED, but about Syncthing, not about the game. |
| File locking and sharing on Windows. | nothing in the journal code | Not addressed. INFERRED: Node opens and closes each file per read (`readFile`), so it never holds a handle on the game's files; libuv's share flags were not checked. |
| Flush timing. | nothing | Not addressed. |

---

## What this adds or changes for our design

Each item names the package from `docs/plan.md` §9.1 or the open question from §9.5. None reopens a fixed design point.

1. **`commander`: replace per slice, never per block.** Treat each snapshot event as replacing only its own slice, and reset nothing at `Commander` or `LoadGame` within one FID. ed-mcp shows that this makes the "block arrives over a minute" and "partial block after `Resurrect`" rules fall out with no extra state. Reason: fewer rules, same behaviour as our fixed point ("not a full reset; previous values served meanwhile"). Keep the FID switch as the only reset.
2. **`commander`: keep the FID rule.** ed-mcp merges commanders and leaks missions, stored modules and suits across them. Add a test with two commanders' sessions interleaved in one folder.
3. **`commander`: carry the loadout per `ShipID`.** ed-mcp clears loadout facts when `LoadGame` names a different hull. Stronger: keep the last `Loadout` keyed by `ShipID` and serve it only while the current `ShipID` (from `LoadGame`, `ShipyardSwap`, `ShipyardNew`) matches; otherwise say the loadout is not known yet. Reason: a swap or a load in another hull must not show the old ship's engineering.
4. **`commander`: patch the loadout between `Loadout` events.** Apply `EngineerCraft` (it names no ship, so it is the current ship's), `ModuleBuy`, `ModuleSell`, `ModuleSwap` (empty slot `Null`), `ModuleStore`, `MassModuleStore` and `ModuleRetrieve`. Mark which values were patched rather than written by the game. Reason: ed-mcp's build statistics lag because it does not; its stored-module code had to.
5. **`commander` and `gamedata`: keep our material rules.** Per-event clamp to the cap, `Elements` mapped to Raw, `EngineerContribution` by field. Never drop a delta for a material not held: look its category up in `gamedata`. Add tests for a `MaterialTrade` received without `Category` and a `MissionCompleted` reward tagged `Elements`, both for a material at zero.
6. **`commander`: missions.** Adopt the structure: details from `MissionAccepted`; the `Missions` snapshot prunes, marks complete, and adds stubs flagged as missing details; `Expires` read as seconds left; a redirect back to the origin means complete. Reason: proven on real play and matches §9.4 cycle 5. The `Expires` unit still needs one live check (see below).
7. **`commander` (fleet cycle): stored modules.** Use ed-mcp's rule table in section 11 as the starting specification, written in our own words and tested with our own fixtures. Reason: it is the only design here backed by a replay over many real cases. Do not rely on `StoredModules` at login.
8. **`journal`: offset reading needs a remainder.** ed-mcp's partial-line safety comes from rereading whole files. Ours must keep the offset at the last newline, and must read from the handle, never gate a read on `stat` size or mtime. Test: a line split across two appends is applied exactly once.
9. **`journal`: report what is dropped.** Count lines that do not parse and surface the count once (a warning field or the per-call log line). Strip a leading BOM. Turn an unreadable file into a warning and go on. Reason: ed-mcp drops all three silently, and a lost `Materials` or `Loadout` line would be invisible.
10. **`journal`: file order around daylight saving.** Sort by name time and part, but resolve files whose name times are less than an hour apart by their `Fileheader` UTC timestamp (one line each). Reason: both ed-mcp's tie-break and ours catch exact ties only.
11. **`journal` and `commander`: companion-file freshness.** `journal` returns each companion file with its own `timestamp`; `commander` decides. Use `Cargo.json` only when its timestamp is not older than the newest `Cargo` event applied, and only for the vessel it names; keep SRV cargo apart instead of falling back to an old ship event. Do the same for `ShipLocker.json` and `Backpack.json`. Report a parse failure as a warning, not silently. Reason: ed-mcp's rule, tested; one PC can still see a file and its event in either order.
12. **`journal`: folder errors.** Distinguish missing, not a folder, unreadable, and empty; add the hint for the same-named settings folder under `%LOCALAPPDATA%`. Keep the known-folder lookup, which ed-mcp lacks.
13. **§9.5, the history index: consider a bounded look-back first.** ed-mcp reads a fixed window (14 days) in memory on the first call, keeps no disk cache and runs no background work, and flags what falls outside ("details missing"). For mission details and stored modules this answers both sub-questions of §9.5 without a shared cache or a goroutine, at the cost of gaps for old missions. It does not cover stored ships or the carrier, whose snapshots can be far older. Measure the first-call cost before deciding: one real player has about 800 to 850 files over eight years. INFERRED; ed-mcp gives no timing.
14. **`statetools`: say what `MaxJumpRange` is.** The tool must call it the unladen best case with fuel for one jump. A laden range needs the FSD formula and its constants in `gamedata`; do not invent one.
15. **`statetools`: freshness on every answer.** Return the time of the newest event read and its age, and say when it is old. Label credits as of login unless `Status.json` is fresher. Reason: ed-mcp does the first well and misses the second.
16. **`statetools`: privacy.** ed-mcp lets the commander's name, ship names and raw events reach the model. Our fixed point already forbids raw lines. Still open for the owner: whether the commander's name and ship name and ident are returned at all.
17. **§9.5, reference tables: a data point only.** ed-mcp does not bundle coriolis-data or FDevIDs; it downloads them at run time into the user's cache and states that the data is Frontier's (`src/catalog/data/SOURCES.md:11-24`; `src/catalog/service.ts:14-22`). Its engineer list comes from EDDiscovery's core under Apache-2.0 (`SOURCES.md:7`). This does not fit §9.1, where `gamedata` is compiled into the binary; it is recorded for the owner's decision, not as a recommendation.
18. **`commander`: things ed-mcp does not cover, still needed for group A.** Ranks and progress, unclaimed bounties and bonds, `NavRoute.json`, `ModulesInfo.json`, `Status.json`, on-foot location by `BodyType`, Legacy and Horizons. Our own research stays the source for these.

## Still unknown: needs a test with the game running

1. While the game writes the journal, watch whether `os.Stat` on the path reports the new size and mtime, compared with the size from an open handle. (ed-mcp's cache depends on it.)
2. Tail the journal every 100 ms and record whether any read ends inside a line, and how long after an action its line appears.
3. Watch `Cargo.json`, `ShipLocker.json` and `Backpack.json` beside their journal events: which is written first, and whether the file's `timestamp` always equals the event's.
4. Read the companion files in a tight loop while they change: are they ever empty or cut short, and does the rewrite truncate in place or replace the file? Does opening them without delete sharing ever make the game fail or stall?
5. Buy a module in outfitting, then apply an engineering roll and an experimental: is a `Loadout` written before leaving the screen, after leaving it, or not at all?
6. Log in with stored modules and stored ships: is a `StoredModules` written in the login block?
7. Accept a mission, relog, and compare `Missions` `Expires` with the time left in `MissionAccepted.Expiry`.
8. Contribute materials to an engineer: what does `EngineerContribution.Type` say, and in what case?
9. Rank up with an engineer: does the single-engineer `EngineerProgress` carry `Rank` and `RankProgress`?
10. Compare `Loadout.MaxJumpRange` with the galaxy map's range, empty and with cargo and a full tank.
11. Drive the SRV with cargo: what do `Cargo.json` and the `Cargo` event say for the ship's own hold meanwhile?
12. Buy a suit: does `BuySuit.SuitName` hold an unresolved `$..._name;` token? (Only if on-foot gear enters scope.)

## Not checked

- ed-mcp was not installed, built or run; its tests were not run.
- Whether Node's `fs.stat` on Windows reads the directory entry or the open file, and the share flags libuv uses when Node opens a file. Both were left as INFERRED.
- The ED Chat repository, which uses ed-mcp's journal library, was not read.
- Pull-request review threads were read for PRs #4, #6, #28, #33, #83, #84, #85, #88, #91, #98, #104, #109, #112 and #115 only, and their bodies for #4, #28, #33, #83, #85, #91, #103, #109, #112 and #115. The sub-commit hashes named in those threads were not looked up; they are not on `main` after the squash merges.
- The exobiology, exploration, prediction and value code (`src/journal/bodies.ts`, `predict.ts`, `values.ts`) was read only where it touches death, scans and system addresses. The ship calculation code was read only for jump range and power.
- The plans under `docs/superpowers/plans/` and ed-mcp's other research files were not read, apart from the journal design spec and the journal section of `docs/research/travel-time.md`.
- Whether the High-rated `BuySuit` finding on PR #115 was right: no real journal was consulted.
- How ed-mcp behaves on Legacy or beta journals, beyond the absence of any handling.
