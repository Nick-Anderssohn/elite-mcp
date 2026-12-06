# Test with the game running: how the game writes its files, and the table checks

**Date:** 2026-12-05
**What this is:** the second input the milestone 2 plan was waiting for (`docs/plan.md` §9). The owner played while a recorder watched the journal folder, and followed a checklist one step at a time. It answers the twelve questions at the end of `docs/research/ed-mcp-journal-handling.md`, row 54 of `docs/research/verification/journal-files.md`, and the in-game checks of decision 7 in `docs/decisions.md` ("The reference tables: seven decisions").
**Baseline:** `docs/research/journal-files.md`, `docs/research/ed-mcp-journal-handling.md` and `docs/research/reference-data-sources.md`. Where this test only agrees with them, it says so in one line.

**Labels**

- **VERIFIED**: seen in this session, by the recorder, in the journals written during it, or on the game's screen (the owner sent screenshots).
- **VERIFIED (history)**: counted over every journal file on this PC (25 files), not only this session's.
- **INFERRED**: my reasoning; the basis is given.
- **NOT SETTLED**: looked at, and still open.

## How it was done

- **The recorder** is a small Go program kept outside the repo. Every 50 ms it read the newest journal through one handle it kept open, and opened, read and closed each of ten side files. It logged only event names, event timestamps, sizes, file ids and its own clock. No journal value was logged.
- **It could not block the game.** Every file was opened for reading with read, write and delete sharing. The one exception was a single probe of the journal at start, described in section 1.
- **It was proven first** against a stand-in writer that held a journal open, split one line across two writes, emptied and refilled a side file, replaced a side file with a new file, and started a second journal. The recorder reported each of the five correctly.
- **The session** ran for 1 h 9 min and never fell behind its schedule (no tick took longer than four intervals). It covered: sitting docked at a planetary outpost that has an engineer, the inventory panel, the commodities market, outfitting with a purchase, the engineer's workshop with five rolls, a flight within the system, docking at a starport, the market, outfitting and shipyard there, the mission board with one mission accepted, a quit to the desktop, a fresh start of the game and the login, and then ordinary play: two jumps, a navigation-beacon scan, combat, a completed mission and a second quit. The recorder saw 53 different event names.
- **Environment:** Go 1.27.4 on Windows 11, the game's Odyssey build, one commander on this PC.

## Summary

1. The game holds the journal open for writing. Go's plain `os.Open` reads it. VERIFIED.
2. No read ended inside a line, in 163 reads, two of them bursts of about 140 lines. The sample is still small, so the remainder rule stays. NOT SETTLED as a guarantee.
3. Side files are rewritten in place: emptied, then filled a few milliseconds later. A reader caught four different files empty. None was ever caught half-filled. VERIFIED.
4. A side file is written before its journal line, by 40 to 200 ms, and carries the same timestamp. VERIFIED.
5. The game writes a `Loadout` when the player leaves outfitting, and none after engineering. The server must apply `EngineerCraft` itself. VERIFIED.
6. `StoredModules` and `StoredShips` are never written at login. VERIFIED, and VERIFIED (history).
7. The login block takes about a minute after a fresh start, and `Status.json` is not rewritten until it ends. VERIFIED.
8. `Missions.Expires` is the number of seconds left. VERIFIED (one mission).
9. `Loadout.MaxJumpRange` is the figure the game's screens label MAX. VERIFIED.
10. Material caps are 300, 250, 200, 150 and 100 for grades 1 to 5. VERIFIED on the game's screen.
11. Engineering rolls are fixed: each raises the grade's progress by 1 / (5 − rank + grade). VERIFIED (history), 127 rolls, none off.
12. One roll does not unlock the next grade. The mark lies above 66.5% and at or below 85%. VERIFIED as a bracket; the exact mark is NOT SETTLED.
13. The 2026 blueprints cost a currency, Merc Coin, besides materials. VERIFIED (one recipe). The journal's name for them is NOT SETTLED.

## 1. The journal file

| Question | What was seen | Label |
|---|---|---|
| Does the game keep the journal open? | An attempt to open it while refusing to share write access failed with Windows error 32 (sharing violation). So another process holds it open for writing. This was the one probe made without full sharing, once, at start. | VERIFIED |
| Can Go's standard library read it meanwhile? | `os.Open` succeeded. It shares read and write, and that is enough. | VERIFIED |
| Does a read ever end inside a line? | 163 reads brought 511 whole lines. No read ended inside a line, and every line parsed. | VERIFIED for this sample |
| Does the game write line by line or in batches? | Mostly one event at a time: 120 of the 163 reads held a single line. A burst arrives in one piece: the two largest reads held 138 and 139 lines (26,319 and 29,477 bytes, the list of signals on arriving in a system), and both ended at a line end. One read held lines stamped with two different seconds. | VERIFIED |
| Does `os.Stat` on the path lag behind the open handle? | The two sizes were equal at every read. | VERIFIED for Go 1.27 on this PC |
| How soon is a line readable? | See "Timestamps" below: within about 0.1 s of being written. | INFERRED |

**The remainder rule stays.** A sample of this size cannot show that a line is never split, though a burst of 29,000 bytes arriving whole makes a split less likely than the other tools' comments suggest. The stand-in test showed what a split looks like to a reader, and the rule costs nothing: keep the read position at the last newline, and read from the handle.

**Timestamps run ahead of the clock.** Of 510 lines, 483 were read before their own timestamp. Wall clock minus timestamp ranged from -0.93 s to +0.13 s, median -0.29 s. The spread is what you get if the game stamps a line with the next whole second and the line is readable within about 0.1 s. INFERRED from the spread; the game's rule itself was not seen. The consequence is certain either way: "now minus timestamp" can be negative by up to a second, so an age must be floored at zero.

**A new journal file starts empty.** After the restart the new file was seen with size 0, and its first line could be read 17.6 s later. That line, the `Fileheader`, is stamped 4 s before the file was first seen, and 3 s before the time in the file's name. One observation. VERIFIED. So an empty newest file is a normal state that means "the game is starting", and the header's timestamp is close to the name's time but not equal to it.

**Folder listings.** In the live run the listing never showed a size more than one refresh old, but the recorder's own `os.Stat` calls may have refreshed it, so the run cannot show a lag. In the stand-in test, a listing taken 0.8 s after a write showed size 0 for a file that held 177 bytes and that no reader had opened yet. INFERRED: a folder listing's size must never decide whether to read.

## 2. The side files

"Whole" counts the changed states the recorder read as valid JSON, after the state found at start.

| File | Whole rewrites seen | Caught empty | Caught half-filled | Distinct file ids |
|---|---|---|---|---|
| `Backpack.json` | 0 | 0 | 0 | 1 |
| `Cargo.json` | 1 | 0 | 0 | 1 |
| `Market.json` | 2 | 0 | 0 | 1 |
| `ModulesInfo.json` | 2 | 0 | 0 | 1 |
| `NavRoute.json` | 4 | 1 | 0 | 1 |
| `Outfitting.json` | 3 | 0 | 0 | 1 |
| `ShipLocker.json` | 18 | 1 | 0 | 1 |
| `Shipyard.json` | 1 | 1 | 0 | 1 |
| `Status.json` | 293 | 29 | 0 | 1 |

- **Rewritten in place.** No file's id ever changed, so the game truncates the file and writes it again; it does not replace it with a new file. VERIFIED. This is the first live observation; `verification/journal-files.md` row 44 could only infer it.
- **Caught empty, never half-filled.** Four different files were read with length 0, 32 times in all. `Status.json` was empty in about one read in ten of its changes. The next read, 50 ms later, was whole in all but 2 cases; the longest gap was 202 ms, at a shutdown. No read ever returned a non-empty file that failed to parse. VERIFIED. Half-filled is still possible in principle, so the read routine treats both the same way.
- **The file comes first.** For every rewrite that has a journal line of the same event name, the timestamps were equal (31 pairs). `Cargo.json`, `Market.json`, `ModulesInfo.json`, `NavRoute.json`, `ShipLocker.json` and `Shipyard.json` were seen 40 to 200 ms before their line. `Outfitting.json` and its line appeared within the same 50 ms. VERIFIED.
- **Sharing.** Because the rewrite is in place, a reader needs to share write access, which Go's `os.Open` does. Whether a reader that refuses write sharing makes the game's rewrite fail was deliberately not tested.
- **`FCMaterials.json` does not exist** on this PC; the owner has no carrier.

**`Status.json` around a restart.** VERIFIED, two shutdowns and one restart:

| Moment | What the file held |
|---|---|
| In flight | Rewritten whenever a value changed: 293 rewrites in the session. |
| At `Shutdown` | Read empty once, then `timestamp`, `event` and `Flags: 0`, stamped 1 s after the `Shutdown` line. The same at both shutdowns. |
| At the main menu | Not rewritten. |
| During the login block | Not rewritten. |
| In the ship | First rewrite, one second after the `Location` line. |

So `Flags: 0` with three keys means "closed, at the menu, or loading". It cannot tell them apart. This answers the open half of row 45.

**The owner's decision, 2026-12-05:** the retry applies to every side file the code reads, not only `Status.json`. One shared read routine owns it.

## 3. What the game writes, and when

**`Loadout`.**

- After a purchase in outfitting, the `Loadout` came 30 s and 20 s after the `ModuleBuy`, when the owner backed out of the screen. Nothing was written while the screen stayed open. VERIFIED, two purchases.
- After five engineering rolls, no `Loadout` was written: not after a roll, not on leaving the workshop, not on launch, in flight or on docking. The next one came from the next visit to outfitting. VERIFIED.
- Over all journals, the event after an `EngineerCraft` is `ShipLocker` (129 times) or `ShieldState` (5), never `Loadout`. VERIFIED (history).
- Events seen directly before a `Loadout` in all journals, chat and music lines skipped: `Embark` 39, `Missions` 21 (the login block), `ModuleBuy` 15, `ShipLocker` 6, `DockSRV` 5, `SAASignalsFound` 5, `StoredModules` 4, `ShieldState` 2, `RestockVehicle` 1. VERIFIED (history).

So ed-mcp's comment "only on leaving outfitting" is right about outfitting and wrong as a general rule, and its patching of the loadout from `EngineerCraft` is necessary, not optional.

**`StoredModules` and `StoredShips`.** Neither was in the login block. Over all journals, `StoredModules` follows `Outfitting` 52 times, `ModuleRetrieve` 7, `FetchRemoteModule` 2 and `ModuleSellRemote` 2; `StoredShips` follows `Shipyard` 17 times. None of the 31 login blocks holds a `StoredModules` without an `Outfitting` line before it. VERIFIED (history). ed-mcp's "written at login" is wrong for this account.

**A swap in outfitting is one `ModuleBuy`.** It names the old module either as `StoredItem` (27 in all journals) or as `SellItem` with `SellPrice` (3), or neither for an empty slot (12). No `ModuleStore` and no new `StoredModules` is written for a store made this way, so the stored list must be patched from `StoredItem`. VERIFIED. All 3 sales on this account record a price of 0; the reason is not known. NOT SETTLED.

**`ShipLocker`.** The event and its file are written after every `EngineerCraft` and at every entry to and exit from supercruise, although neither touches the locker. VERIFIED. This agrees with ed-mcp's history (its PR #115).

**The login block.** VERIFIED for the order, one login; VERIFIED (history) for the timing.

| Seconds after `Commander` | Lines |
|---|---|
| 0 | `Commander`, `Materials`, `LoadGame`, `GameModeChange` |
| 1 | `Rank`, `Progress`, `Reputation`, `EngineerProgress` |
| 52 | `Statistics` |
| 57 | `Location`, `ShipLocker`, `Missions`, `Loadout` |
| 59 | `Cargo`, with `Cargo.json` just before it |

Over 31 login blocks there are two kinds. After a fresh start of the game, `Commander` to `Location` takes 48 to 57 s. After a return to the main menu without quitting, it takes 4 to 15 s. So for up to a minute the journal holds the new session's materials and ranks but the old session's location, loadout, missions and cargo. The fixed design point "the previous values are served meanwhile" is confirmed as needed.

**`Missions.Expires`.** The mission accepted in the session had `Expiry` exactly 1 day 12 h 41 min after acceptance, which is what the mission board showed as time left. After the restart, `Expires` in the `Missions` line equalled the seconds from that line's timestamp to `Expiry`, to the second. VERIFIED, one mission. The entry's keys are `Expires`, `MissionID`, `Name` and `PassengerMission`.

**Items the session did not trigger, answered from the older journals.** VERIFIED (history):

| Question | Answer |
|---|---|
| The single-engineer `EngineerProgress` | Three shapes: `Progress` alone (4, for Known and Invited), `Progress` with `Rank` (5, on unlocking), and `Rank` alone (8, on a rank-up). None carries `RankProgress`. |
| `EngineerContribution.Type` | One event, with the value `Commodity`, capital C. A contribution of materials was never made. NOT SETTLED for materials. |
| `BuySuit.SuitName` | Three events. None has a `SuitName` key; `Name` is plain text, not a `$…;` token. |
| `Cargo` while in the SRV | 11 `Cargo` lines name the SRV as the vessel. What the ship's own hold shows meanwhile was not examined. NOT SETTLED. |

## 4. The table checks

**Material caps.** The inventory panel shows each material as held / cap. Twelve materials were read off two screenshots. The grade of each is our table's; the screen's grade icons were not read.

| Category | Grade 1 | Grade 2 | Grade 3 | Grade 4 | Grade 5 |
|---|---|---|---|---|---|
| Raw | 300 (Carbon) | 250 (Arsenic) | 200 (Cadmium) | not seen | no such grade |
| Manufactured | not seen | 250 (Chemical Processors) | 200 (Chemical Distillery) | 150 (Chemical Manipulators) | not seen |
| Encoded | 300 (Atypical Disrupted Wake Echoes) | 250 (Anomalous FSD Telemetry) | 200 (Cracked Industrial Firmware) | 150 (Aberrant Shield Pattern Analysis, Atypical Encryption Archives) | 100 (Adaptive Encryptors Capture) |

VERIFIED. This closes the open question in `docs/plan.md` §9.5: the caps depend on grade alone, as EDDI and EDEngineer compute them.

**`MaxJumpRange`.** The outfitting screen shows three figures, labelled JUMP MIN / CURRENT / MAX. The journal's `MaxJumpRange` equalled MAX to the screen's two decimals, on two different loadouts. The mission board shows CURRENT / MAX. VERIFIED. With no cargo rack fitted, CURRENT was 0.03 to 0.04 ly below MIN; a difference of that size fits the fuel in the reserve tank being counted in CURRENT only. INFERRED.

**Rolls are fixed.** Every `EngineerCraft` in the journals was tested against the community formula: one roll raises the grade's progress by 1 / (5 − rank + grade), where rank is the player's rank with that engineer at the time, and progress stops at 1. VERIFIED (history):

| `EngineerCraft` events | Count |
|---|---|
| Raised progress by exactly that step | 127 |
| Left progress unchanged (an experimental effect, or a roll on a finished grade) | 7 |
| Fit neither | 0 |

The rolls cover 15 different pairs of rank and grade, from rank 1 to rank 5. Frontier's update note of August 2024 says rolls are fixed; this is the first check of the step size against data of our own. One account, two engineers.

**When the next grade unlocks.** VERIFIED on the game's screen, on a module with no engineering, at rank 5:

| State of the module | Next grade |
|---|---|
| No engineering | Only grade 1 is offered. Access to grade 5 does not let a fresh module start higher. |
| Grade 1 finished (one roll) | Grade 2 unlocked. |
| Grade 2 at 50% (one roll of two) | Grade 3 locked. |
| Grade 2 finished | Grade 3 unlocked. |
| Grade 3 at 66.5% (two rolls of three) | Grade 4 locked. |

In the older journals the player moved up a grade 28 times: 25 times with the lower grade finished, and 3 times with it at 85%. VERIFIED (history). So the mark is above 66.5% and at or below 85%. The 70% that one source gives fits; "one roll and move on", which another source gives, does not. The exact mark is NOT SETTLED. The only values between the two bounds that fixed steps can produce are 75% and 80%.

**What this does to decision 6.** The decision defines the least path as "one roll on each lower grade". That path does not exist. The least path can only be "each lower grade raised past the mark", and whatever the mark is, it saves at most one roll per grade, and only on a grade that takes four or five rolls. The owner decided the same day: one total, the full path, with a note that the game may allow moving up one roll early (`docs/decisions.md`, "The test with the game running").

**The 2026 blueprints.** One was seen in the engineer's list for a pulse laser: Plasma Conversion, four grades, drawn in a different colour from the others. Its grade 1 costs 1 Phosphorus, 1 Heat Conduction Wiring and, under a separate heading "other requirements", 10 Merc Coin. VERIFIED, one recipe. The owner held no Merc Coin, so no roll was made and the journal's `BlueprintName` is still NOT SETTLED. Outfitting shows the same currency: a group named Merc Gear and modules "available for Merc Coin". The blueprint table needs a column for a cost that is not a material.

**One price.** A module price returned by our own `find_ships_and_modules` tool, from Spansh data about four hours old, equalled the price on the game's outfitting screen.

**Not checked:** the recipes of Dazzle Shell and Drag Munitions (no engineer who offers them was visited), any disputed engineer and grade pair, and the caps of the ten newer Thargoid-war materials.

## 5. What this changes in the design

The numbers refer to the eighteen items in `docs/research/ed-mcp-journal-handling.md`.

1. **Item 4 becomes a requirement.** `commander` must patch the loadout from `EngineerCraft`, because the game writes no `Loadout` after engineering. The same goes for the stored list and `ModuleBuy.StoredItem`.
2. **Item 7 is confirmed.** Nothing may rely on `StoredModules` or `StoredShips` at login.
3. **Item 8 stands, with two facts added.** Read from the handle; keep the position at the last newline. Go's `os.Open` is enough for the journal. A new journal file can be empty for many seconds.
4. **Item 10 gets a number.** The `Fileheader` timestamp was 3 s earlier than the time in the file's name.
5. **Item 11 is confirmed and widened.** Every side file is read through one routine that treats an empty or unparsable file as "not ready" and tries again (the owner's decision). A file and its event carry the same timestamp, and the file is written first, so "use the file only when its timestamp is not older than the newest event applied" works on one PC.
6. **Item 15 needs a floor.** A line's timestamp can be up to a second ahead of the PC clock, so an age is never shown below zero.
7. **`Status.json` cannot say whether the game is running.** `Flags: 0` covers closed, the main menu and the login. The plan must not use it for that.
8. **The login gap is real.** For up to a minute after a fresh start, the new block has arrived only in part. The rule "replace per slice" (item 1) handles it with no extra state.
9. **`gamedata`: caps are a function of grade.** 350 − 50 × grade, confirmed in game.
10. **`gamedata`: rolls are a function of rank and grade.** 5 − rank + grade rolls finish a grade. The answer can state an exact count, and say it was measured on real rolls.
11. **`gamedata`: the blueprint table needs a non-material cost.**

## 6. Still not settled

- Whether a journal line can ever be read in two parts. Not seen in 163 reads.
- The exact mark at which the next grade unlocks, between 66.5% and 85%.
- The journal's name for a 2026 blueprint, and whether its rolls follow the same step.
- `EngineerContribution.Type` for materials.
- Why every module sale on this account records a price of 0.
- What the ship's hold shows in `Cargo.json` while the player drives the SRV.
- Whether a reader that refuses write sharing disturbs the game.
- Anything about a second commander, a fleet carrier, Powerplay or the Legacy galaxy.

## 7. What is not in this report

No commander name, ship name, ship type, system, station, engineer's name, account id, journal line or time of play. Material and blueprint names are the game's own. The recorder's log and the screenshots stay outside the repo.
