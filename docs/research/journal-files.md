# Elite Dangerous journal and companion files: research for a local MCP server

**Research date:** 2026-12-02
**Scope:** reading the player's local journal on Windows 11 so that an AI assistant knows the player's current state, cheaply, while the game runs. Go is the likely implementation language.

**Evidence labels used throughout**

- **VERIFIED**: confirmed in primary documentation (Frontier's Player Journal manual, Microsoft docs, the tool's own source code) or by looking at real files on this machine.
- **DOCUMENTED**: stated by a secondary source (community docs, forum posts, release notes summarised by a third party, search-result snippets).
- **INFERRED**: my reasoning from the evidence. Not confirmed.

> **Spot-check, 2026-12-02.** 54 claims were re-derived from the 21 real journals on this PC and from primary sources: 39 confirmed, 10 partly wrong, none wrong, 5 could not be checked. The game was closed, so live-write behaviour (open handle, partial lines, share mode) is still untested. The full table is in `docs/research/verification/journal-files.md`. The partly-wrong items are corrected in place below and marked "(corrected 2026-12-02)". The file format, the numbers in section 10 and the material delta list all held: a replay across 25 intervals between snapshots matched once the cap rule below is applied.
>
> Four corrections change the reading strategy:
>
> - **The login block does not always contain `Loadout` and `Cargo`.** They are written only when the player loads in a ship: `Loadout` was in 21 of 27 login blocks. On-foot loads write neither; an SRV load writes no `Loadout`, and its `Cargo` describes the SRV. So carry the last known `Loadout` forward (possibly from an older journal) and do not reset it at login.
> - **The login block takes up to about a minute to arrive**, and `Resurrect` writes a partial block with no `Commander`. Do not blank state while a block is still arriving.
> - **Clamp material counts to the cap after every event, not once at the end.** The game logs `MaterialCollected` with the full count even when the material is already at its cap.
> - **An on-foot load inside a station has `Docked:false` and no station name or market id.** The station is only in `Body`, with `BodyType` "Station".

---

## Summary

- The journal is a set of line-delimited JSON files (`Journal.<local-datestamp>.<part>.log`) in `%USERPROFILE%\Saved Games\Frontier Developments\Elite Dangerous`, plus about ten small "companion" JSON files that the game rewrites in full (Status, Cargo, ShipLocker, Backpack, Market, Outfitting, Shipyard, ModulesInfo, NavRoute, FCMaterials). VERIFIED (manual v38 and this machine).
- A new journal file starts each time the game client starts. Every "load game" (including returning to the main menu and loading again) writes a block of **snapshot events**: Commander, Materials, LoadGame, Rank, Progress, Reputation, EngineerProgress, Statistics, Location, ShipLocker, Missions (27 of 27 login blocks on this machine). `Loadout` and `Cargo` are written at load only when the player loads in a ship (corrected 2026-12-02: `Loadout` in 21 of 27 blocks). On foot, SuitLoadout and Backpack come instead; in the SRV, `Cargo` describes the SRV and there is no `Loadout`. Powerplay, Passengers, SquadronStartup and Friends are conditional. VERIFIED on this machine.
- **Cheap to get** (newest journal plus companion files only): materials (snapshot + a short list of deltas), ship cargo (Cargo.json), Odyssey ship locker and backpack (ShipLocker.json, Backpack.json), location and docked/landed state, current ship and full loadout including engineering (usually; after an on-foot or SRV load the ship's `Loadout` is not re-sent until the player boards, so it may only be in an earlier block or an older journal; corrected 2026-12-02), engineer progress (ship and on-foot engineers), ranks/progress/superpower reputation, credits at login, active mission IDs and names, live cockpit state while playing (Status.json).
- **Needs older journals**: stored ships and stored modules (written only when visiting a shipyard or outfitting, never at login), fleet carrier stats (only when the owner opens carrier management; the carrier's location may be cheaper, see the `CarrierLocation` note in section 3), full mission details, all owned suits/weapons and suit loadouts, unsold exploration and organic data, scan data for systems visited in earlier sessions.
- **Not available in the journal at all**: fleet carrier cargo/market contents as a snapshot, a full list of minor-faction reputations, and anything Frontier only exposes through its Companion API (INFERRED from the event list).
- **Recommended reading strategy**: no always-on file watcher. On each request (with a 1 to 2 second cache), find the newest journal, read only the bytes appended since the last read through an open file handle, apply complete lines to an in-memory state, and re-read the small companion files (retrying if a file is mid-rewrite). Build a "history index" of older journals once, in the background, and cache it on disk. This mirrors how EDMC and EDDI read the journal's contents (both poll; corrected 2026-12-02, see section 6.2 for what the sources do and do not say about notifications), and avoids Windows directory notifications, which are not reliable for a file another process keeps open.
- **The official manual lags the game.** The newest Frontier manual is v38 ("up to update26, May 2026"). The game on this machine is 4.4.2.1 and writes events and fields that v38 does not document (Powerplay 2.0 fields, GameModeChange, ShipRedeemed, ShipyardRedeem, MercCoins fields). The community mirror (elite-journal.readthedocs.io) is based on v37 (May 2023).

---

## 1. Documentation used and its version

| Source | Version / date | Notes | Label |
|---|---|---|---|
| Frontier Player Journal manual v38 (PDF, 109 pages) at `hosting.zaonce.net/community/journal/v38/Journal_Manual_v38.pdf` | Changelog: "Version 38 – Changes for Odyssey up to update26 (May 2026)" | Newest version I could find. `v39` and `v40` at the same URL pattern return 404. I extracted its text locally; extraction lost some formatted runs, so a few changelog lines are incomplete. The v38 changelog visibly mentions only additions to the Statistics "Passengers" section. | VERIFIED |
| Frontier manual v37 (PDF, 108 pages) | "Changes for Odyssey up to update14 (May 2023)" | Used to cross-check. | VERIFIED |
| elite-journal.readthedocs.io (community mirror, VitePress) | Latest changelog entry is Version 37 (May 2023) | Pages: `/en/latest/File%20Format.html`, `/Startup.html`, `/Powerplay.html`. Same content as Frontier's manual, no Powerplay 2.0 or Colonisation events. | VERIFIED (fetched) |
| Game version on this machine | `gameversion` 4.4.2.1, `build` "r334925/r0 " | From Fileheader and LoadGame. | VERIFIED |

Events and fields seen locally but **not found in the v38 manual text**: `GameModeChange`, `ShipRedeemed`, `ShipyardRedeem`; Location/FSDJump fields `ControllingPower`, `PowerplayStateControlProgress`, `PowerplayStateReinforcement`, `PowerplayStateUndermining`, `PowerplayConflictProgress`; `Statistics.Bank_Account.MercCoins_*`, `Spent_On_Premium_Stock`, `Premium_Stock_Bought`; `Outfitting.json` item field `BuyMercCoinsPrice`; `ScanOrganic.WasLogged`. VERIFIED by searching the extracted text (with the caveat that extraction was slightly lossy). The manual also spells the targeting event `ShipTargetted` while the game writes `ShipTargeted` (VERIFIED), and shows `"event":"fileheader"` / `"odyssey"` while the game writes `Fileheader` / `Odyssey` (VERIFIED).

Powerplay 2.0 events (`PowerplayMerits` with `TotalMerits`, `PowerplayRank` with `Rank`) are handled in EDMC's `monitor.py` (VERIFIED in source) but are not in the manual. Colonisation events (`ColonisationConstructionDepot`, `ColonisationContribution`, `ColonisationSystemClaim`, `ColonisationSystemClaimRelease`, `ColonisationBeaconDeployed`) are reported by players since April 2025 (DOCUMENTED, community posts only).

---

## 2. Files and layout

### 2.1 Location

- `C:\Users\<user>\Saved Games\Frontier Developments\Elite Dangerous\` (manual §2.1). VERIFIED in manual and on this machine.
- The folder is the Windows "Saved Games" known folder, which users can relocate (for example into OneDrive). Resolve it with `SHGetKnownFolderPath(FOLDERID_SavedGames)` (Go: `golang.org/x/sys/windows.KnownFolderPath`) and allow a config override. INFERRED (standard Windows practice). kayahr/ed-journal also supports an override via `$ED_JOURNAL_DIR` and auto-detects Steam Proton paths (DOCUMENTED, README).
- Everything is in one flat folder; there are no subfolders on this machine. VERIFIED.

### 2.2 Journal file naming, rotation, parts

| Aspect | Detail | Label |
|---|---|---|
| Pattern | `Journal.<datestamp>.<part>.log` (manual §2.1). | VERIFIED |
| Current datestamp format | `Journal.2026-12-01T233654.01.log` (`YYYY-MM-DDTHHMMSS`). | VERIFIED (local) |
| Datestamp time zone | **Local time**. The file above has a Fileheader timestamp of `2026-12-02T07:36:50Z`; the machine is on Pacific Standard Time (UTC-8). | VERIFIED (local) |
| Old format | `Journal.YYMMDDHHMMSS.01.log`. EDMC's regex accepts both: `^Journal(Alpha|Beta)?\.[0-9]{2,4}(-)?[0-9]{2}(-)?[0-9]{2}(T)?[0-9]{2}[0-9]{2}[0-9]{2}\.[0-9]{2}\.log$`. | VERIFIED (EDMC source) |
| When the format changed | With the Odyssey Update 11 client (2022). EDMC 5.3.3 release notes say name sorting broke because new-style names "would always sort as 'oldest'". | DOCUMENTED |
| Beta/alpha clients | `JournalBeta.` / `JournalAlpha.` prefixes (EDMC regex); `gameversion` contains "beta"/"alpha" (EDMC `is_beta`). | DOCUMENTED (EDMC code) |
| New file per session | A new file is created each time the game client starts, even if the player quits at the main menu (three 221-byte files here contain only `Fileheader` + `Shutdown`). | VERIFIED (local) |
| Multiple loads per file | Returning to the main menu and loading again writes a new Commander/Materials/LoadGame block **into the same file**. The newest file here has 3 LoadGame blocks. | VERIFIED (local) |
| Continuation | "if the journal file grows to 500k lines, we write this event [`Continued`], close the file, and start a new one" with an incremented part number; every part starts with a Fileheader (manual §2.2, §13.6). | VERIFIED (manual) |
| Continuation in practice | All 21 local files are `part=1`; the longest has 2,613 lines. Continuation is very rare. | VERIFIED (local) |
| Deletion | The game never deletes journals; players report files back to 2016. | DOCUMENTED (Frontier forum thread "game journal files seem to stick around forever") |

Newest-file detection: do not sort by name alone (two formats). EDMC uses `max(..., key=getctime)` (creation time); EDDI sorts by `LastWriteTime`; kayahr sorts by name with "longer name is newer". VERIFIED (sources). Recommendation: parse both filename formats into a timestamp and break ties with creation time. INFERRED.

### 2.3 Encoding and line format

- UTF-8, no BOM; each line is one JSON object; lines end with CRLF (1,437 CRLFs in a 1,437-line file; last bytes `0D 0A`). VERIFIED (local).
- Manual: "line-delimited JSON", localised strings "UTF8 encoded". VERIFIED (manual §2, §2.4).
- Longest line seen: 10,092 characters (a `Loadout` event). VERIFIED (local).
- Timestamps: ISO 8601 UTC with `Z`, one-second resolution; many events share a second, so order is file order. Timestamps never went backwards in the newest file. VERIFIED (local, manual §2.2–2.3).

### 2.4 Fileheader

Fields: `timestamp, event, part, language, Odyssey, gameversion, build` (for example `language` "English/UK", `Odyssey` true, `gameversion` "4.4.2.1", `build` "r334925/r0 " with a trailing space). VERIFIED (local). The manual lists the same fields (§2.2). LoadGame repeats `language`, `gameversion`, `build` since manual v32. VERIFIED.

### 2.5 Companion files

All companion files are rewritten in full (not appended), are pretty-printed over several lines except Status.json, and end with `}\r\n` on this machine. VERIFIED (local). kayahr/ed-journal treats a file that does not end in `}\r\n` as mid-rewrite and retries after 25 ms (VERIFIED, source).

| File | Contents (top-level fields seen locally) | When written (manual) | Journal event written alongside | Label |
|---|---|---|---|---|
| `Status.json` | `timestamp, event:"Status", Flags, Flags2, Pips, FireGroup, GuiFocus, Fuel{FuelMain,FuelReservoir}, Cargo (tons), LegalState, Latitude/Longitude/Altitude/Heading, BodyName, PlanetRadius, Balance, Destination{System,Body,Name}`; on foot also `Oxygen, Health, Temperature, SelectedWeapon, Gravity` | "updated every few seconds", "when the data changes" (§2.1, §14); lat/long changes of 0.02° (flying) or 0.0005° (SRV) trigger updates | none | VERIFIED (manual) |
| `Status.json` after game exit | `{ "timestamp":..., "event":"Status", "Flags":0 }` written 1 s after `Shutdown` | | | VERIFIED (local) |
| `Cargo.json` | `timestamp, event:"Cargo", Vessel ("Ship" or "SRV"), Count, Inventory[{Name, Name_Localised, Count, Stolen, MissionID?}]` | whenever cargo changes (§3.1) | `Cargo` (no Inventory, except at loads in a ship or SRV and after `Resurrect`; corrected 2026-12-02) | VERIFIED (manual + local) |
| `ShipLocker.json` | `Items[], Components[], Consumables[], Data[]`, each `{Name, Name_Localised, OwnerID, MissionID?, Count}` | "updated when the locker contents are changed" (§12.27) | `ShipLocker` | VERIFIED |
| `Backpack.json` | same four arrays as ShipLocker | when backpack changes (§12.1); the manual calls it `backpack.json`, the real file is `Backpack.json` | `Backpack`, `BackpackChange` | VERIFIED |
| `Market.json` | `MarketID, StationName, StationType, StarSystem, Items[{id, Name, Name_Localised, Category, Category_Localised, BuyPrice, SellPrice, MeanPrice, StockBracket, DemandBracket, Stock, Demand, Consumer, Producer, Rare}]` (120 KB here, 366 items) | "when opening commodity interaction screen" (§2.1, §8.17) | `Market` (MarketID, StationName, StationType, StarSystem only) | VERIFIED |
| `Outfitting.json` | `MarketID, StationName, StarSystem, Horizons, Items[{id, Name, BuyPrice, BuyMercCoinsPrice}]` | "when opening outfitting interaction" (§8.31) | `Outfitting` | VERIFIED (`BuyMercCoinsPrice` is undocumented) |
| `Shipyard.json` | `MarketID, StationName, StarSystem, Horizons, AllowCobraMkIV, PriceList[{id, ShipType, ShipType_Localised, ShipPrice}]` | "when opening shipyard screen" (§8.46) | `Shipyard` | VERIFIED |
| `ModulesInfo.json` | `Modules[{Slot, Item, Power, Priority}]` (power draw only, no engineering) | "when looking at the cockpit RHS modules info panel, if data has changed" (§13.28) | `ModuleInfo` (no parameters) | VERIFIED |
| `NavRoute.json` | `Route[{StarSystem, SystemAddress, StarPos, StarClass}]` | when plotting a multi-jump route (§4.18); cleared when the route is cleared, since v35. After clearing, the file here holds `"event":"NavRouteClear"` and an empty `Route`. | `NavRoute` (no route data), `NavRouteClear` | VERIFIED |
| `FCMaterials.json` | `MarketID, CarrierName, CarrierID, Items[{id, Name, Name_Localised, Price, Stock, Demand}]` | when trading with a fleet carrier bartender (§12.18) | `FCMaterials` | VERIFIED (manual); not present on this machine |

No other companion files were found locally or in the manual. There is **no** materials file, no stored-ships file and no missions file. VERIFIED.

---

## 3. State coverage: where each piece of player state comes from

"Snapshot" means the event carries the full current value. "Delta" means it changes a value you must already have.

| Player state | Snapshot source (when written) | Delta events / overlays | Key fields | Needs older journals? | Label |
|---|---|---|---|---|---|
| Raw / manufactured / encoded material counts | `Materials` event, at every load (manual §3.5) | `MaterialCollected` (+), `MaterialDiscarded` (−), `MaterialTrade` (Paid −, Received +), `EngineerCraft` (Ingredients −), `EngineerContribution` when it has a `Material` field (−; the manual spells the `Type` value lower-case `materials`, so test for the field or compare case-insensitively; corrected 2026-12-02), `Synthesis` (−), `TechnologyBroker` (Materials −), `MissionCompleted.MaterialsReward` (+), `ScientificResearch` (−) | `Raw[]`, `Manufactured[]`, `Encoded[]` each `{Name, Name_Localised?, Count}`; deltas use `Category`, `Name`, `Count` | No (snapshot at each load). Falls back one file if the newest journal has no LoadGame. | VERIFIED (manual; deltas also VERIFIED in EDMC `monitor.py`) |
| Material storage caps | Not in the journal | | grade 1 = 300, 2 = 250, 3 = 200, 4 = 150, 5 = 100 per material | n/a | DOCUMENTED (community/forum; not official) |
| Ship cargo | `Cargo.json` (rewritten on change, the reliable source); `Cargo` event with `Inventory` at loads in a ship or SRV and after `Resurrect`, not at on-foot loads (corrected 2026-12-02) | Prefer the file. Without it: CollectCargo, EjectCargo, MarketBuy/Sell, MiningRefined, CargoDepot, CargoTransfer, MissionCompleted.CommodityReward, Buy/SellDrones, LaunchDrone, TechnologyBroker, EngineerContribution, PowerplayCollect/Deliver, etc. | `Vessel`, `Count`, `Inventory[{Name, Count, Stolen, MissionID}]` | No | VERIFIED |
| Odyssey on-foot goods/components/data/consumables (ship locker) | `ShipLocker.json`; `ShipLocker` event with contents at startup and at many transitions | CollectItems, DropItems, Buy/Sell/Trade/TransferMicroResources, UseConsumable, UpgradeSuit/UpgradeWeapon (resources used) | `Items/Components/Consumables/Data[{Name, OwnerID, MissionID?, Count}]` | No | VERIFIED |
| Odyssey backpack | `Backpack.json`; `Backpack` event | `BackpackChange` (`Added[]` / `Removed[]`) | same arrays | No | VERIFIED |
| Current system / body / station | `Location` at startup and on resurrection (§4.12). At an on-foot load inside a station, `Docked` is false and `StationName`, `StationType` and `MarketID` are absent; use `BodyType` "Station" plus `Body` (corrected 2026-12-02) | `FSDJump`, `CarrierJump`, `Docked`/`Undocked`, `SupercruiseEntry/Exit`, `ApproachBody`/`LeaveBody`, `Touchdown`/`Liftoff`, `Embark`/`Disembark`, `ApproachSettlement`; `Status.json` while running | `StarSystem, SystemAddress, StarPos, Body, BodyID, BodyType, Docked, StationName, StationType, MarketID, Taxi, Multicrew, InSRV, OnFoot` | No | VERIFIED |
| Docked / landed / on foot right now | `Status.json` `Flags` bit 0 Docked, bit 1 Landed, bit 26 In SRV; `Flags2` bit 0 OnFoot, bit 3 OnFootInStation, bit 4 OnFootOnPlanet | journal events above when the game is closed | | No | VERIFIED (manual §14) |
| Current ship + full loadout incl. engineering and experimentals | `Loadout` at startup in a ship, when switching ships, after outfitting changes, when docking the SRV (§3.4), and on `Embark`, which neither the manual nor the original report lists (39 of the 90 `Loadout` events here follow `Embark`). Not written at on-foot or SRV loads, where `LoadGame.Ship` names the suit or SRV; keep the last `Loadout` from earlier blocks or files (corrected 2026-12-02) | `EngineerCraft` (patch module in `Slot`: BlueprintName, Level, Quality, Modifiers, ApplyExperimentalEffect); ModuleBuy/Sell/Swap/Store/Retrieve; `ShipyardSwap` | `Ship, ShipID, ShipName, ShipIdent, HullValue, ModulesValue, HullHealth, UnladenMass, CargoCapacity, MaxJumpRange, FuelCapacity, Rebuy, Modules[{Slot, Item, On, Priority, Health, Value, AmmoInClip, AmmoInHopper, Engineering{Engineer, EngineerID, BlueprintID, BlueprintName, Level, Quality, ExperimentalEffect, ExperimentalEffect_Localised, Modifiers[{Label, Value, OriginalValue, LessIsGood}]}}]` | No | VERIFIED. Note: no new `Loadout` follows `EngineerCraft` (VERIFIED locally), so apply EngineerCraft yourself. |
| Stored ships | `StoredShips` "when visiting shipyard" (§8.53) | ShipyardBuy, ShipyardNew, ShipyardSell, ShipyardSwap, ShipyardTransfer, SellShipOnRebuy, ShipyardRedeem/ShipRedeemed (undocumented) | `ShipsHere[{ShipID, ShipType, Name, Value, Hot}]`, `ShipsRemote[{…, StarSystem, ShipMarketID, TransferPrice, TransferTime, InTransit}]` | **Yes** | VERIFIED |
| Stored modules | `StoredModules`: the manual says "when first visiting Outfitting, and when the set of stored modules has changed" (§8.52), but the game writes it every time the Outfitting screen opens (45 of 45 here) and after ModuleRetrieve, ModuleSellRemote and FetchRemoteModule; never at login (corrected 2026-12-02) | ModuleStore, MassModuleStore, ModuleRetrieve, ModuleSellRemote, FetchRemoteModule | `Items[{Name, StarSystem, MarketID, StorageSlot, TransferCost, TransferTime, BuyPrice, Hot, EngineerModifications, Level, Quality, InTransit}]` (blueprint name only, no modifier values) | **Yes** | VERIFIED |
| Engineer unlock and rank progress | `EngineerProgress` with `Engineers[]` at every load (§8.15); includes on-foot engineers (IDs 4xxxxx) | single-engineer `EngineerProgress` updates; `EngineerContribution` | `Engineer, EngineerID, Progress (Known/Invited/Acquainted/Unlocked/Barred), Rank, RankProgress` | No | VERIFIED (manual; Odyssey IDs and the "Known" value VERIFIED locally) |
| Pilot ranks and progress | `Rank`, `Progress` at load (§3.11–3.12) | `Promotion` | `Combat, Trade, Explore, Soldier, Exobiologist, Empire, Federation, CQC` | No | VERIFIED |
| Superpower reputation | `Reputation` at load (§3.13) | none | `Empire, Federation, Independent, Alliance` (−100..+100) | No | VERIFIED |
| Minor-faction reputation | No snapshot. Only factions in the current system: `Location`/`FSDJump` `Factions[]` (MyReputation per manual) | MissionCompleted `FactionEffects` (trend only) | | Partial only | VERIFIED (manual) / INFERRED (no global list) |
| Credits | `LoadGame.Credits`, `LoadGame.Loan` at load; `Status.json` `Balance` while running | every money event (too many to track exactly) | | No, but post-login value is approximate when the game is closed | VERIFIED (fields) / INFERRED (approximation) |
| Statistics | `Statistics` at load (§3.14), can arrive ~50 s after LoadGame | | `Bank_Account{Current_Wealth, … Suits_Owned, Weapons_Owned, MercCoins_*}`, `Crafting`, `Exploration`, … | No | VERIFIED |
| Active missions | `Missions` at load: `Active/Failed/Complete[{MissionID, Name, PassengerMission, Expires}]` (§3.6) | MissionAccepted, MissionCompleted, MissionFailed, MissionAbandoned, MissionRedirected, CargoDepot | Destination, commodity, reward, target are **only** in `MissionAccepted` | **Yes** for details | VERIFIED |
| Passengers | `Passengers` at load (§3.9) | | `Manifest[{MissionID, Type, VIP, Wanted, Count}]` | No | VERIFIED (manual; not seen locally) |
| Powerplay | `Powerplay` at load "if player has pledged" (§3.10): `Power, Rank, Merits, Votes, TimePledged` | `PowerplayMerits` (`TotalMerits`), `PowerplayRank` (Powerplay 2.0), PowerplayJoin/Leave/Defect/Salary/… | System state: `Location`/`FSDJump` `Powers, ControllingPower, PowerplayState, PowerplayStateControlProgress, PowerplayStateReinforcement, PowerplayStateUndermining, PowerplayConflictProgress` | Only if not reloaded since pledging | VERIFIED (manual for startup event; PP2 events in EDMC source; PP2 system fields seen locally) |
| Squadron | `SquadronStartup` at load: `SquadronName, CurrentRank` (§10.11) | Squadron events | | No | VERIFIED (manual; not seen locally) |
| Fleet carrier | Added 2026-12-02: an undocumented `CarrierLocation` event (`CarrierID, CarrierType, StarSystem, SystemAddress, BodyID`) is written at startup according to EDDI's source, which would make the carrier's location cheap; not seen on this machine, which has no carrier. `CarrierStats` "when owner opens carrier management" (§11.3): `CarrierID, Callsign, Name, DockingAccess, FuelLevel, JumpRangeCurr/Max, SpaceUsage{…}, Finance{…}, Crew[], ShipPacks[], ModulePacks[]` | CarrierJumpRequest, CarrierJump, CarrierBuy, CarrierFinance, CarrierBankTransfer, CarrierDepositFuel, CarrierTradeOrder, CargoTransfer, CarrierCrewServices, CarrierNameChanged, CarrierDecommission | `FCMaterials.json` only for the bartender price list | **Yes**; carrier cargo/market contents have no snapshot | VERIFIED (manual) / INFERRED (no cargo snapshot) |
| Bodies scanned, surface materials, signals | `Scan` (Detailed/AutoScan/NavBeaconDetail): `Materials[{Name, Percent}]`, `Composition{Ice, Rock, Metal}`, `Landable`, `PlanetClass`, `Atmosphere*`, `Volcanism`, `Rings`, `WasDiscovered`, `WasMapped`, `WasFootfalled`; `FSSBodySignals.Signals[{Type, Type_Localised, Count}]`; `SAASignalsFound.Signals[]` + `Genuses[{Genus, Genus_Localised}]`; `SAAScanComplete`; `FSSDiscoveryScan`; `FSSAllBodiesFound`; `ScanOrganic`; `CodexEntry` | | Materials only appear on detailed scans (manual §6.3) | Yes for earlier sessions | VERIFIED |
| Unsold exploration data | No snapshot | Scans since the last `SellExplorationData` / `MultiSellExplorationData` (lists `Discovered[{SystemName, NumBodies}]`) and since the last `Died`; organic: `ScanOrganic` (ScanType Analyse) minus `SellOrganicData.BioData` | | **Yes** (can span many files on a long trip) | VERIFIED (events) / INFERRED (algorithm, death rule) |
| Suit and weapon loadouts | `SuitLoadout` (startup when on foot, and on disembark): `SuitID, SuitName, SuitMods, LoadoutID, LoadoutName, Modules[{SlotName, SuitModuleID, ModuleName, Class, WeaponMods}]` | CreateSuitLoadout, SwitchSuitLoadout, LoadoutEquipModule, LoadoutRemoveModule, RenameSuitLoadout, DeleteSuitLoadout, BuySuit/SellSuit, BuyWeapon/SellWeapon, UpgradeSuit/UpgradeWeapon | Only the *current* loadout is a snapshot; counts in `Statistics.Bank_Account.Suits_Owned/Weapons_Owned` | **Yes** for the full set | VERIFIED (events) / INFERRED (no full-inventory snapshot) |
| Current market / outfitting / shipyard prices | `Market.json`, `Outfitting.json`, `Shipyard.json` | | check `MarketID` against the docked station; files are stale otherwise | No | VERIFIED / INFERRED (staleness check) |
| Plotted route | `NavRoute.json` | `NavRouteClear`, `FSDTarget.RemainingJumpsInRoute` | | No | VERIFIED |

---

## 4. Snapshots versus deltas

### 4.1 Startup block order (observed)

Observed on this machine (noise events such as Music, ReceiveText, FSSSignalDiscovered removed):

```
Fileheader                                   (once per file)
Commander  Materials  LoadGame  GameModeChange  Rank  Progress  Reputation  EngineerProgress   (order of these varies)
Statistics                                   (sometimes ~50 s later)
Location
[SuitLoadout  Backpack]                      (only when starting on foot)
ShipLocker  Missions  Loadout  Cargo
```

Corrected 2026-12-02: the last line holds only for loads in a ship. Across all 27 login blocks, `Loadout` follows in 21. The 5 on-foot loads write neither `Loadout` nor `Cargo`, and the 1 SRV load writes no `Loadout` and a `Cargo` with `Vessel` "SRV". The whole block can take up to about a minute to arrive.

VERIFIED (local; two orderings of the first line seen, 27 load blocks across 21 files). `Commander` is "written before the inventory, loadout, etc" (manual §3.3). EDDI's LogMonitor finds "the latest "Commander" event" to replay the last load (VERIFIED, source).

### 4.2 Snapshot events

| Event | Written | Label |
|---|---|---|
| Commander, LoadGame, Materials, Rank, Progress, Reputation, Statistics, Missions, EngineerProgress (summary), Location, Passengers, Powerplay, SquadronStartup, Friends (online friends) | at every load from the main menu | VERIFIED (manual; most also local) |
| Loadout | at load in a ship (not on foot or in the SRV), ship switch, after outfitting, SRV docking, and `Embark` (corrected 2026-12-02) | VERIFIED |
| Cargo (with Inventory) | at load in a ship or SRV and after `Resurrect`; Cargo.json on every change (corrected 2026-12-02) | VERIFIED |
| ShipLocker (with contents) | manual: "at startup (if in a ship) and when boarding a ship". **Observed far more often**: 51 of 92 ShipLocker events in the newest file carried full contents, after FSDJump, StartJump, SupercruiseEntry/Exit, Location, Loadout, ShipyardSwap, LaunchSRV. ShipLocker events after MaterialTrade, EngineerCraft, DatalinkScan, DataScanned and Disembark had no contents. | VERIFIED (manual + local; corrects the manual) |
| SuitLoadout, Backpack | startup on foot, disembark | VERIFIED |
| StoredShips | visiting shipyard | VERIFIED |
| StoredModules | every time Outfitting opens, and after ModuleRetrieve, ModuleSellRemote and FetchRemoteModule (corrected 2026-12-02) | VERIFIED |
| CarrierStats | owner opens carrier management | VERIFIED (manual) |
| Status.json, Cargo.json, ShipLocker.json, Backpack.json | rewritten on change | VERIFIED |

### 4.3 Material deltas (exact handling)

| Event | Effect | Notes | Label |
|---|---|---|---|
| MaterialCollected | `+Count` to `Category`/`Name` | Category is "Raw"/"Manufactured"/"Encoded" here | VERIFIED |
| MaterialDiscarded | `−Count` | | VERIFIED (manual) |
| MaterialTrade | `−Paid.Quantity` of `Paid.Material`; `+Received.Quantity` of `Received.Material` | The manual's example omits `Received.Category`; look up the category by name in the static table | VERIFIED (manual) / INFERRED (lookup) |
| EngineerCraft | `−Count` for each `Ingredients[]` | Ingredients have no Category; look up by name. Also updates the module in `Slot`. | VERIFIED |
| EngineerContribution | `−Quantity` of `Material` when the event has a `Material` field (the documented `Type` value is lower-case `materials`; EDMC tests for the field, not the type) | | VERIFIED (manual, EDMC source) |
| Synthesis | `−Count` for each `Materials[]` | no Category | VERIFIED (manual) |
| TechnologyBroker | `−Count` for `Materials[]` (has Category); commodities come from cargo | | VERIFIED (manual) |
| MissionCompleted | `+Count` for each `MaterialsReward[]` | Category is a symbol such as `$MICRORESOURCE_CATEGORY_Encoded;`; EDMC maps "Elements" to Raw | VERIFIED (manual; EDMC source) |
| ScientificResearch | `−Count` | EDMC treats it like MaterialDiscarded | VERIFIED (EDMC source) |
| MaterialDiscovered | no count change | first-time discovery only | VERIFIED |

Clamp each count to `[0, cap(grade)]` after **every** delta event, in file order (corrected 2026-12-02). The game logs `MaterialCollected` with the full count even when the material is already at its cap, so clamping only at the end gives the wrong answer. VERIFIED by replaying the real journals: per-event clamping at 100 for a grade-5 material matched the next `Materials` snapshot exactly in two sessions. Only the grade-5 cap was exercised; the caps for grades 1–4 are still community figures.

---

## 5. Reconstructing current state cheaply

### 5.1 Minimal algorithm (fast path, every request)

```
dir   := KnownFolder(SavedGames)\Frontier Developments\Elite Dangerous   (config override allowed)
files := entries matching ^Journal\.(\d{12}|\d{4}-\d{2}-\d{2}T\d{6})\.\d{2}\.log$   (ignore Beta/Alpha unless enabled)
sort files by parsed datestamp (local time), tie-break on creation time

1. Bootstrap file: walk back from the newest file to the first file whose text contains
   `"event":"Commander"` (usually the newest; skips 2-line stub files from launches that
   never reached the game).
2. In that file, find the LAST `Commander` line. Reset state for that FID. Parse from there
   to EOF, then continue through any newer files (they can only be stubs or a session that
   has not loaded yet).
3. Snapshot events replace state: Commander, LoadGame, Materials, Rank, Progress, Reputation,
   EngineerProgress(summary), Statistics, Location, SuitLoadout, Backpack, ShipLocker(with
   contents), Missions, Loadout, Cargo(with Inventory), Powerplay, SquadronStartup.
4. Apply deltas in file order (table 4.3, location events, EngineerCraft -> module patch,
   EngineerProgress single updates, Promotion, Mission*, PowerplayMerits/Rank, ...).
5. Overlay companion files when their timestamp is >= the latest related journal event and
   >= the last LoadGame: Cargo.json (only if Vessel == "Ship"; keep SRV cargo separate),
   ShipLocker.json, Backpack.json. Use Status.json only if the game is running (Flags != 0
   and no Shutdown after its timestamp).
6. Remember (file, byte offset after the last complete line). Next request: read only the
   appended bytes; if a new file appeared or a new Commander block arrived, redo from step 2.
```

**Corrections to this algorithm (2026-12-02).** Step 2's "reset state" is too broad, in three ways:

- At the last `Commander`, reset only the state the block always re-sends: Materials, Rank, Progress, Reputation, EngineerProgress, Statistics, Missions, Location, ShipLocker. Carry the last known `Loadout` (and Cargo.json) forward from earlier blocks or older files until a new `Loadout` arrives, because on-foot and SRV loads do not re-send it.
- The block is spread over up to about a minute (Statistics can arrive ~50 s late). Treat it as incomplete until `Missions` or the first non-startup event has been read, and keep serving the previous values for anything not yet re-sent.
- `Died` followed by `Resurrect` writes a partial block (Location, ShipLocker, Missions, Loadout, Cargo with Inventory) with no `Commander`. Treat a `Location` after `Resurrect` as a partial re-snapshot.

Cost: the newest journal here is 459 KB / 1,437 lines; parsing only from the last Commander line is typically a few hundred KB. INFERRED: tens of milliseconds in Go with `encoding/json`, and incremental updates are near-free. A substring check on `"event":"X"` before decoding lets you skip noise events (FSSSignalDiscovered was 57% of lines in the newest file and Music 7.5%, VERIFIED).

### 5.2 History index (slow path, once, background, cached)

Needed for state that is not re-written at load. Scan older journals newest to oldest with the substring prefilter and stop per item once found:

| Item | Find | Then apply later deltas | Label |
|---|---|---|---|
| Stored ships | latest `StoredShips` | ShipyardBuy/New/Sell/Swap/Transfer, SellShipOnRebuy, ShipyardRedeem, ShipRedeemed | INFERRED |
| Stored modules | latest `StoredModules` | ModuleStore, MassModuleStore, ModuleRetrieve, ModuleSellRemote, FetchRemoteModule | INFERRED |
| Mission details | `MissionAccepted` for each MissionID in the latest `Missions.Active` | | INFERRED |
| Fleet carrier | latest `CarrierStats` | Carrier* events, CargoTransfer | INFERRED |
| Suits / weapons / loadouts | all Buy/Sell/Upgrade Suit/Weapon and *SuitLoadout events since the start of history | | INFERRED |
| Unsold exploration | Scan/FSSBodySignals/SAASignalsFound/ScanOrganic since the last death, minus systems in later (Multi)SellExplorationData and SellOrganicData | | INFERRED |
| Body knowledge | Scan/FSSBodySignals/SAASignalsFound keyed by SystemAddress + BodyID | | INFERRED |
| Powerplay / squadron | latest `Powerplay` / `SquadronStartup` | PowerplayMerits/Rank, Join/Leave/Defect | INFERRED |

Cache per-file results keyed by (name, size, mtime) in a small file under `%LOCALAPPDATA%`, so restarts only parse new files. INFERRED.

### 5.3 Not recoverable without older journals (or at all)

- Stored ships and stored modules until the player next opens a shipyard / outfitting. VERIFIED (write triggers in manual).
- Full mission details (Missions at load only has ID, Name, PassengerMission, Expires). VERIFIED.
- Fleet carrier stats until the owner opens carrier management; carrier cargo and market stock have no snapshot event. VERIFIED / INFERRED. The carrier's location may be recoverable from a startup `CarrierLocation` event (per EDDI's source; not seen here; added 2026-12-02).
- Owned suits/weapons and non-active suit loadouts. INFERRED.
- Unsold exploration and organic data. INFERRED.
- Engineering modifier values of stored modules (only blueprint name, level, quality). VERIFIED.
- Minor-faction reputation outside the current system. INFERRED.
- Exact credits after login when the game is closed (Status.json is reset to `Flags:0` at exit). VERIFIED (reset) / INFERRED (consequence).
- If journals were deleted (new PC), none of the history items can be rebuilt; materials, engineers, ranks and loadout come back at the next login. INFERRED.

---

## 6. Reading while the game is running

### 6.1 How the game writes

| Aspect | Finding | Label |
|---|---|---|
| Journal | Append-only, one JSON object per line, CRLF terminated; the file stays open while the client runs and is closed after `Shutdown`. | VERIFIED (format) / INFERRED (handle kept open, consistent with all tools tailing it) |
| Flushing / partial lines | Not documented by Frontier. EDMC and EDDI both read appended byte ranges without a remainder buffer, so a half-written line would surface as a broken JSON line (EDMC's `parse_entry` returns `{'event': None}` on a parse error). | VERIFIED (sources) / not verified live |
| Sharing mode | Not documented. Tools open the live journal successfully with: Python default `open()` (EDMC), .NET `FileShare.ReadWrite` (EDDI). Go's `os.Open` on Windows uses `FILE_SHARE_READ | FILE_SHARE_WRITE` and no `FILE_SHARE_DELETE`. | VERIFIED (sources) / INFERRED (compatibility) |
| Companion files | Rewritten in place; readers can see an empty or half-written file. EDMC: Status.json "Can be empty if polling while the file is being re-written"; ShipLocker.json retried 5 times with 10 ms sleeps; kayahr retries until the file ends with `}\r\n`. | VERIFIED (sources) |
| Status.json frequency | "updated every few seconds" / "when the data changes". | VERIFIED (manual) |

INFERRED: because Go's `os.Open` does not pass `FILE_SHARE_DELETE`, holding a companion-file handle open could make the game's rewrite fail if it ever replaces files by delete/rename. Read each companion file in one go and close it immediately. For the journal (append only) a long-lived handle is fine, as EDMC and EDDI show.

### 6.2 Why directory change notifications are unreliable here

- Microsoft: for `FILE_NOTIFY_CHANGE_SIZE` and `FILE_NOTIFY_CHANGE_LAST_WRITE`, "the operating system detects a change in file size only when the file is written to the disk. For operating systems that use extensive caching, detection occurs only when the cache is sufficiently flushed." The notification buffer can also overflow, in which case all queued changes are discarded. VERIFIED (ReadDirectoryChangesW docs).
- Raymond Chen (The Old New Thing, 2011): NTFS keeps a copy of size and timestamps in the directory entry; since Windows Vista that copy is refreshed when the last handle is closed, so a file that is still being written shows a stale size in directory listings. `GetFileSize` on a handle returns the real size. VERIFIED (Microsoft blog).
- Consequence: comparing directory-listing sizes/mtimes can miss appends to the open journal (Chen), and "modified" notifications can be delayed until the cache is flushed or dropped if the buffer overflows (Microsoft). Reading from a handle always returns the new bytes. INFERRED from the two sources above.
- Corrected 2026-12-02: the summary's wording, that notifications are "not reliable for a file another process keeps open", overstates this. Neither source says notifications fail for an open file; Chen's article is about directory listings, not notifications. EDMC on Windows does rely on notifications for new journal files and for Status.json, and kayahr tails the journal with `fs.watch`. What holds is narrower: EDMC and EDDI both poll the journal's contents, and an on-demand server needs no notifications at all.
- fsnotify (Go) uses ReadDirectoryChangesW on Windows with a 64 KB default buffer; it warns that a Write event "does *not* mean the write has finished". VERIFIED (fsnotify docs).

### 6.3 What established tools do

| Tool | New-file detection | New-line detection | Interval | Label |
|---|---|---|---|---|
| ED Market Connector (`monitor.py`) | watchdog Observer on the folder on Windows (`on_created`); falls back to re-listing if the watchdog thread dies | **polls**: `seek` + read appended lines each loop, unbuffered binary file | `_POLL = 1` s while the game runs ("Polling while running is cheap, so do it often"), `_INACTIVE_POLL = 10` s otherwise | VERIFIED (source) |
| EDMC `dashboard.py` (Status.json) | watchdog `on_modified`, plus a 1 s poll that stops once watchdog is confirmed alive; non-Windows always polls | re-reads the whole file; ignores empty reads | 1 s | VERIFIED (source) |
| EDDI (`LogMonitor.cs`) | no FileSystemWatcher; polling loop re-lists the folder, newest by LastWriteTime | compares file length, reads appended bytes with `FileShare.ReadWrite` | 100 ms while the game runs, 5000 ms otherwise | VERIFIED (source) |
| kayahr/ed-journal (TypeScript) | `fs.watch` on the folder | `fs.watch` events; companion files retried until they end with `}\r\n` | event driven, 25 ms retry | VERIFIED (source) |
| EDDiscovery | Could not check: its core library (`EliteDangerousCore`) moved to Codeberg (per EDDiscovery's `.gitmodules`) and Codeberg returned 404/429 to automated requests. | | | NOT VERIFIED |

### 6.4 Recommendation for an on-demand server

1. **No always-on watcher is required.** All state lives in files, and the journal is append-only, so reading lazily at request time gives the same result as watching continuously. The only thing lost is transient Status.json values between requests, which an assistant does not need. INFERRED.
2. Per request (cache the result for 1 to 2 s): list the folder (cheap), detect a new newest file, open the journal, seek to the saved offset, read to EOF, consume only up to the last `\n`, apply lines, close (or keep the handle). Re-read Status.json / Cargo.json / ShipLocker.json / Backpack.json (all under 1 KB here) in full each time; read Market/Outfitting/Shipyard (up to ~120 KB) only when asked. Validate: starts with `{`, ends with `}\r\n`, parses; otherwise retry up to ~5 times at 20–50 ms. INFERRED (based on EDMC/kayahr patterns).
3. Never use directory-entry size or mtime to decide whether the journal grew; just try the read. INFERRED (section 6.2).
4. At server start, build the history index (5.2) in a low-priority goroutine and cache it on disk. INFERRED.
5. Optional: if push-style features are added later, poll every 1–2 s only while the game process is running (EDDI checks whether the game runs to pick its interval; the process name is `EliteDangerous64.exe`, INFERRED) and use an fsnotify watch only to notice new journal files (file-name changes are not affected by the caching caveat). INFERRED.
6. Detect "game running" from the newest journal not ending in `Shutdown` combined with a process check; Status.json being `{"Flags":0}` means the game has exited. VERIFIED (Shutdown semantics in manual; Flags:0 after exit locally) / INFERRED (combination).

### 6.5 File sizes and counts

- This machine (commander created 2026-11-11, so about three weeks of play): 21 journal files, 5,278,934 bytes total; min 221 B, max 748,782 B, average about 251 KB; at most 2,613 lines per file. VERIFIED.
- Players report journals going back to 2016 and nothing is ever deleted. DOCUMENTED.
- A long-time player can be expected to have thousands of files and hundreds of MB to a few GB (INFERRED by extrapolating roughly 0.2–1 MB per session and 1–2 sessions per play day over many years). A one-time history scan therefore needs the prefilter and on-disk cache, but stays affordable.

---

## 7. Pitfalls

1. **Multiple commanders.** All commanders on one Windows account share the folder. Key all state by `FID` from `Commander`/`LoadGame`. Companion files belong to whoever played last; discard them if their timestamp is older than that commander's last LoadGame. INFERRED (folder layout VERIFIED).
2. **Live vs Legacy galaxy.** Since Update 14 (Nov 2022) the 3.8 Horizons client plays in a separate "Legacy" galaxy (DOCUMENTED, Frontier news + EDMC wiki). EDMC treats `gameversion` below `4.0.0` as Legacy (`live_galaxy_base_version = Version('4.0.0')`, VERIFIED in source). Keep Legacy sessions out of Live state. Whether Legacy is still playable in 2026: NOT VERIFIED.
3. **Horizons vs Odyssey.** `LoadGame.Horizons`, `LoadGame.Odyssey` and `Fileheader.Odyssey` tell you which client ran (VERIFIED). A 4.x Horizons-only player will not have on-foot data (INFERRED).
4. **Localised names.** `X_Localised` holds text in the player's game language and is omitted when it equals the symbol. Locally, raw materials in `Materials` and many `EngineerCraft` ingredients have no `Name_Localised` (e.g. `iron` vs `Iron`), so the comparison appears to be case-insensitive (VERIFIED observation / INFERRED rule). Never use `_Localised` as a key; ship your own display-name table.
5. **Symbol formats vary by event.** Lowercase (`iron`, `healthpack`), mixed case (`DisruptedWakeEchoes` in `MaterialsReward`), `$..._name;` wrappers (`$int_engine_size3_class5_name;` in StoredModules, `$platinum_name;` in Market.json), `$SAA_SignalType_Geological;`, `$MICRORESOURCE_CATEGORY_Encoded;` vs `Encoded`, and FDevIDs uses `Int_Hyperdrive_Size5_Class5`. Normalise: lowercase, strip leading `$` and trailing `_name;` or `;`. VERIFIED (examples in manual and local files).
6. **Timestamps.** Event timestamps are UTC with one-second resolution; filenames are local time (DST changes can reorder names by an hour once a year). Order events by file position, not timestamp. VERIFIED / INFERRED (DST).
7. **64-bit identifiers.** `SystemAddress`, `MarketID`, `MissionID`, `CarrierID` exceed 2^53 in some cases; decode into `int64`/`uint64`, never `float64` (avoid `map[string]any` with default decoding; use typed structs or `json.Number`). kayahr parses them as BigInt for the same reason. VERIFIED (kayahr README) / INFERRED (Go advice).
8. **Cargo.json can describe the SRV.** `Vessel` is "Ship" or "SRV"; 5 of 12 Cargo events in the newest file were SRV. VERIFIED.
9. **Stale companion files.** Market/Outfitting/Shipyard reflect the last station whose screen was opened; ModulesInfo.json only updates when the right-hand panel is viewed; NavRoute.json may be cleared. Check `MarketID` and timestamps. VERIFIED (triggers) / INFERRED (checks).
10. **Stub journals and multiple loads per file.** Files with only Fileheader + Shutdown exist; a file can hold several load blocks. VERIFIED.
11. **Loadout does not follow engineering.** Apply `EngineerCraft` to the module in its `Slot` (BlueprintName, Level, Quality, Modifiers, ApplyExperimentalEffect). VERIFIED (local sequence check).
12. **Events change across versions.** Examples: filename format (Update 11); ShipLocker listing (v32); NavRoute.json clearing + NavRouteClear (v35); MissionAccepted only on acceptance for negotiated missions (v35); MissionFailed timing and CarrierJump replacing Location (v37); Powerplay 2.0 (Oct 2024) fields and events; Colonisation events (2025); undocumented GameModeChange, ShipRedeemed, ShipyardRedeem and MercCoins fields (2026). Parse defensively: unknown events and fields must be ignored, missing fields tolerated. VERIFIED (changelogs, local files) / DOCUMENTED (PP2 date, Colonisation).
13. **Material categories.** Use "Raw/Manufactured/Encoded" internally; map "Elements" and `$MICRORESOURCE_CATEGORY_*;` variants. VERIFIED (EDMC mapping, manual example).
14. **Death.** `Died` then `Resurrect` (with `Option`, `Cost`, `Bankrupt`); unsold exploration data and cargo are lost (INFERRED from game rules, not from the manual).
15. **Privacy-sensitive data.** Commander name and FID (`Commander`, `LoadGame`, `NewCommander`, `ClearSavedGame`); friends (`Friends`); chat and other players' names (`ReceiveText`, `SendText`, `WingAdd`, `WingInvite`, `WingJoin`, crew events); private group name (`LoadGame.Group`); squadron name; carrier name, callsign and crew names (`CarrierStats`); user ship names (`ShipName`, `ShipIdent`); wealth (`Statistics`, `Credits`); a location trail. VERIFIED (field lists). Recommendation: whitelist the fields the assistant needs, drop `ReceiveText`/`SendText`/`Friends`/wing events entirely, and never forward raw journal lines to the model. INFERRED.
16. **Saved Games relocation** (see 2.1). INFERRED.

---

## 8. Static reference data

| Dataset | What it has | Format | Currency | Licence | Label |
|---|---|---|---|---|---|
| **EDCD/FDevIDs** `material.csv` | 137 engineering materials: `id, symbol, rarity (1–5 = grade), type (Raw/Manufactured/Encoded), category, name`. Raw categories are 1–7; others are named groups (e.g. "Encoded Firmware", "Shield Data"). | CSV | Repo updated 2026-10-30 (new ship and CAPI changes) | No licence file detected by GitHub (license API 404); data is Frontier's | VERIFIED |
| EDCD/FDevIDs `microresources.csv` | 196 Odyssey items: `id, symbol, category (Component/Data/Consumable/Item), English name` | CSV | same | same | VERIFIED |
| EDCD/FDevIDs others | `commodity.csv`, `rare_commodity.csv`, `outfitting.csv`, `shipyard.csv`, `engineers.csv`, rank CSVs, `economy.csv`, `government.csv`, `security.csv`, etc. README: "These collections are incomplete". | CSV | same | same | VERIFIED (file list) |
| **EDCD/coriolis-data** `modifications/blueprints.json` | Blueprint keyed by journal `BlueprintName` (e.g. `FSD_LongRange`) → `grades["1".."5"]` → `components` {display name: count} + `features` ranges. Example: FSD_LongRange grade 5 components are Arsenic, Chemical Manipulators, Datamined Wake Exceptions, 1 each. Also `specials.json` (experimental effects), `modules.json`, `modifications.json`. | JSON | Last commit 2026-04-24 | Code MIT; data and JSON "intellectual property and copyright of Frontier Developments plc" | VERIFIED |
| **msarilar/EDEngineer** `EDEngineer/Resources/Data/` | `blueprints.json` (`Type, Name, Grade, Engineers[], Ingredients[{Name, Size}], Effects[], CoriolisGuid`), `entryData.json` (materials and Odyssey ingredients with `Rarity`, `Kind`, `Subkind`, `Group`, some `MaximumCapacity`), `localization.json` | JSON | **Archived 2025-07-04**, read-only, so frozen | MIT | VERIFIED |
| jixxed/ed-odyssey-materials-helper | Odyssey suit/weapon upgrades, engineer unlocks, blueprint material lists; data is embedded in the Java application rather than published as a dataset (INFERRED) | app source | active (3,092 commits) | Code MIT; official binaries contain proprietary parts | VERIFIED (page) / INFERRED (data layout) |
| taleden/EDSY | Outfitting simulator; game data in `eddb.js` (INFERRED from file name) | JS | | No licence visible on the repo page | VERIFIED (page) |
| Material storage caps | 300 / 250 / 200 / 150 / 100 for grades 1–5 | | | | DOCUMENTED (forum/Steam posts; Frontier dev post that tier sets the cap). Not confirmed by an official table. |

Recommendation (INFERRED): join everything on the normalised journal symbol. Use FDevIDs for symbol → display name, grade, type and category; coriolis-data `blueprints.json` (keyed by the same `BlueprintName` the journal uses) for ingredient lists per grade, mapping its display-name components back to symbols through FDevIDs; add a hand-maintained cap table by grade; use EDEngineer only as a frozen cross-check (and for engineer-per-blueprint lists). For Odyssey suit/weapon upgrades there is no clean maintained dataset; expect to hand-curate or extract from ed-odyssey-materials-helper (MIT). Because the underlying data is Frontier's, bundle it with attribution and keep it updatable.

Example the assistant must support ("what am I missing for grade 5 FSD range?"): `blueprints.json["FSD_LongRange"].grades["5"].components` → per-roll needs → compare to reconstructed `Materials` counts → multiply by rolls needed (number of rolls per grade is not in coriolis-data's components; NOT VERIFIED where to get it).

---

## 9. Existing libraries

| Language | Library | Status | Licence | Completeness / notes | Label |
|---|---|---|---|---|---|
| Go | OmegaRogue/eliteJournal | Last commit 2021-06-25; 4 stars | LGPL-3.0 / GPL-3.0 | Small; no releases | VERIFIED |
| Go | BenJuan26/elite | Last commit 2023-01-26 (v0.1.3); 7 stars | MIT | Reads journal + status for a controller project; narrow | VERIFIED |
| Go | CmdrVasquess/goedx | Last published Jul 2020 | GPL-3.0 | Framework, not a parser | DOCUMENTED |
| Go | peterbn/EDx52display `edreader` | internal package of an app | not checked | App-specific | DOCUMENTED |
| Rust | rster2002/ed-journals | v0.14.0 (2026-10-21), last commit 2026-11-15; "in beta", breaking changes likely; ~25% documented | MIT | Serde models for journal entries, reader (sync and async), Market/Status file parsing, journal dir detection, exobiology helpers; repo also has an `ed-state` folder | VERIFIED |
| Rust | edjr, elite_journal | not assessed | | | — |
| TypeScript | @kayahr/ed-journal | npm 3.9.1 (2026-03-29), last commit 2026-08-21; 13 stars | MIT | Typings for all events, renames old event/field names to current ones, reads and watches journal and the ten companion files, position save/resume, BigInt IDs, **JSON schemas** for events and companion files | VERIFIED |

Assessment (INFERRED): no Go library is worth adopting (stale, narrow, or GPL). Hand-writing typed Go structs for the roughly 40–60 events needed (startup snapshots, material deltas, location, loadout/engineering, stored ships/modules, missions, Odyssey inventory, carrier, exploration) is simpler than adapting any of them, and keeps unknown events harmless. Use kayahr's MIT JSON schemas as the field reference (and optionally to generate structs or validation tests). If the project switches to Rust, ed-journals would save real modelling work but is beta. EDMC's `monitor.py` is the best reference for state-tracking semantics (which events change what).

---

## 10. Observed on this machine (read-only)

Nothing in the journal folder was modified, moved or copied; files were opened read-only with read/write/delete sharing. Personal values (commander name, FID, ship names, systems, chat) are deliberately omitted.

- Folder exists: `%USERPROFILE%\Saved Games\Frontier Developments\Elite Dangerous`. No subfolders.
- Companion files present: Backpack.json (488 B), Cargo.json (404 B), Market.json (120,740 B), ModulesInfo.json (1,248 B), NavRoute.json (83 B), Outfitting.json (6,030 B), ShipLocker.json (490 B), Shipyard.json (383 B), Status.json (69 B). No FCMaterials.json. All last written between 00:01 and 01:27 on 2026-12-02.
- Journals: 21 files, 2026-11-11 to 2026-12-02, 5.28 MB total, all `part=1`, all ending with `Shutdown`, all `gameversion` 4.4.2.1 / `build` "r334925/r0 ", `Odyssey` true, language English/UK. Three files are 221-byte stubs (Fileheader + Shutdown). One file contains a `NewCommander` event (new player).
- The game was not running during the check (no Elite process; Status.json was `{"Flags":0}`).
- **Newest journal** (`Journal.2026-12-01T233654.01.log`, 459,445 B, 1,437 lines, 0 unparseable lines): 3 load blocks (LoadGame at lines 4, 43, 714). Snapshot events near the top: Fileheader, Commander, Materials, LoadGame, GameModeChange, Rank, Progress, Reputation, EngineerProgress, Statistics, Location, ShipLocker, Missions, Loadout, Cargo.
- Event counts in the newest journal: FSSSignalDiscovered 822, Music 108, ShipLocker 92, Scan 54, ReceiveText 41, MaterialCollected 38, FSDTarget 24, StartJump 21, FSDJump 17, DatalinkScan 15, MaterialTrade 13, Cargo 12, FuelScoop 12, FSSDiscoveryScan 12, EngineerCraft 11, Loadout 6, NavRoute 5, ScanBaryCentre 5, ShipTargeted 5, SupercruiseExit 5, ReservoirReplenished 5; 75 distinct event types in total, 54 of them with 1–4 occurrences (including 3 each of the startup snapshot events, and Docked, Undocked, Touchdown, Liftoff, Embark, Disembark, SAASignalsFound, FSSBodySignals, StoredShips, StoredModules, Outfitting, Shipyard, ShipyardSwap, Market, MultiSellExplorationData, SuitLoadout, Backpack, Shutdown, …).
- Across all 21 journals, 124 distinct event types; the most frequent are FSSSignalDiscovered (6,768), Music (1,943), ReceiveText (1,422), ShipLocker (1,140), Scan (845).
- Field-level confirmations: Materials raw entries `{Name, Count}`, encoded `{Name, Name_Localised, Count}`; EngineerProgress summary of 14 engineers with Progress values Unlocked/Known/Invited, including on-foot engineers (IDs 4xxxxx); Loadout modules with `Engineering{…, ExperimentalEffect, ExperimentalEffect_Localised, Modifiers[{Label, Value, OriginalValue, LessIsGood}]}`; planet Scan with `Materials[{Name, Percent}]` and `Composition{Ice, Rock, Metal}`; ScanTypes AutoScan, Detailed, NavBeaconDetail; MaterialTrade `Paid`/`Received` `{Material, Material_Localised, Category, Quantity}`; Cargo events with Inventory only at load (3 of 12), Vessel Ship (7) / SRV (5).
- **Corrections to the documentation**: ShipLocker events carry full contents much more often than the manual says (see 4.2); no Loadout follows EngineerCraft; undocumented events/fields listed in section 1; manual spelling/case differences (`ShipTargetted`, `fileheader`, `odyssey`, `backpack.json`).

---

## 11. Could not verify / open questions

- **Live write behaviour** (partial lines, flush timing, the game's exact share mode, whether fsnotify Write events fire for the open journal): not tested because the game was not running. Suggested test: run the game, tail the journal with a 100 ms poll, and log whether reads ever end mid-line; try opening the journal with `FILE_SHARE_READ` only to see whether it fails; run an fsnotify watcher and compare its events to actual appends.
- **EDDiscovery's approach**: source on Codeberg was not reachable by automated fetch; not verified.
- **Official material caps** and the number of engineering rolls per grade: only community sources.
- **Powerplay 2.0 and Colonisation event schemas**: not in Frontier's manual; field names come from EDMC source (PowerplayMerits/PowerplayRank) and community posts (Colonisation).
- **Meaning of MercCoins fields** (Statistics, Outfitting.json `BuyMercCoinsPrice`) and the `GameModeChange`, `ShipRedeemed`, `ShipyardRedeem` events: seen locally, undocumented.
- **Whether the Legacy galaxy still runs** in 2026.
- **Long-time player file counts and sizes**: extrapolated, not measured.

---

## 12. Sources

Primary documentation
- Frontier, Player Journal manual v38: https://hosting.zaonce.net/community/journal/v38/Journal_Manual_v38.pdf
- Frontier, Player Journal manual v37: https://hosting.zaonce.net/community/journal/v37/Journal_Manual_v37.pdf
- Frontier, Player Journal manual v30 (older): https://hosting.zaonce.net/community/journal/v30/Journal_Manual_v30.pdf
- Community mirror (based on v37): https://elite-journal.readthedocs.io/en/latest/ , https://elite-journal.readthedocs.io/en/latest/File%20Format.html , https://elite-journal.readthedocs.io/en/latest/Startup.html , https://elite-journal.readthedocs.io/en/latest/Powerplay.html
- Frontier news, Live and Legacy modes: https://www.elitedangerous.com/news/elite-dangerous-update-14-and-beyond-live-and-legacy-modes
- Microsoft, ReadDirectoryChangesW: https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-readdirectorychangesw
- Raymond Chen, "Why is the file size reported incorrectly for files that are still being written to?": https://devblogs.microsoft.com/oldnewthing/20111226-00/?p=8813
- Go `syscall` Windows Open share mode: https://github.com/golang/go/blob/master/src/syscall/syscall_windows.go
- fsnotify docs: https://pkg.go.dev/github.com/fsnotify/fsnotify

Tool source code
- EDMC `monitor.py`: https://github.com/EDCD/EDMarketConnector/blob/main/monitor.py
- EDMC `dashboard.py`: https://github.com/EDCD/EDMarketConnector/blob/main/dashboard.py
- EDMC wiki (Live/Legacy): https://github.com/EDCD/EDMarketConnector/wiki
- EDMC 5.3.3 release notes (journal filename change): https://newreleases.io/project/github/EDCD/EDMarketConnector/release/Release%2F5.3.3
- EDDI `LogMonitor.cs`: https://github.com/EDCD/EDDI/blob/develop/JournalMonitor/LogMonitor.cs
- EDDI `JournalMonitor.cs`: https://github.com/EDCD/EDDI/blob/develop/JournalMonitor/JournalMonitor.cs
- EDDiscovery submodules (EliteDangerousCore on Codeberg): https://github.com/EDDiscovery/EDDiscovery/blob/master/.gitmodules
- kayahr/ed-journal: https://github.com/kayahr/ed-journal , https://github.com/kayahr/ed-journal/blob/main/src/main/Journal.ts , https://registry.npmjs.org/@kayahr/ed-journal

Reference data
- EDCD/FDevIDs: https://github.com/EDCD/FDevIDs (https://github.com/EDCD/FDevIDs/blob/master/material.csv , https://github.com/EDCD/FDevIDs/blob/master/microresources.csv)
- EDCD/coriolis-data: https://github.com/EDCD/coriolis-data (https://github.com/EDCD/coriolis-data/blob/master/modifications/blueprints.json , https://github.com/EDCD/coriolis-data/blob/master/LICENSE.md)
- msarilar/EDEngineer: https://github.com/msarilar/EDEngineer (https://github.com/msarilar/EDEngineer/tree/master/EDEngineer/Resources/Data)
- jixxed/ed-odyssey-materials-helper: https://github.com/jixxed/ed-odyssey-materials-helper
- taleden/EDSY: https://github.com/taleden/EDSY

Libraries
- https://github.com/OmegaRogue/eliteJournal
- https://github.com/BenJuan26/elite
- https://pkg.go.dev/github.com/CmdrVasquess/goedx
- https://pkg.go.dev/github.com/peterbn/EDx52display/edreader
- https://github.com/rster2002/ed-journals , https://docs.rs/crate/ed-journals/latest

Secondary / community (search results; pages not all fetched)
- Material storage caps: https://steamcommunity.com/app/359320/discussions/0/1694914735991203803 , https://forums.frontier.co.uk/goto/post?id=6451437
- Journals never deleted: https://forums.frontier.co.uk/threads/be-aware-game-journal-files-seem-to-stick-around-forever.585033
- Powerplay merits only logged at login (pre-PP2 events): https://forums.frontier.co.uk/threads/log-merits-in-the-journal-file.629315
- Colonisation journal events (player report): https://reddit.birdcat.cafe/r/EliteDangerous/comments/1jv8yv3/we_have_a_new_journal_event

Not used: inara.cz (blocks automated access, excluded by instruction); Fandom wiki (returned HTTP 402); Frontier forum post pages (HTTP 403); Codeberg (HTTP 404/429).
