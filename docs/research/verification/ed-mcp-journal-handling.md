# Spot-check of `ed-mcp-journal-handling.md`

**Date:** 2026-12-05.
**What this is:** a light check by Claude of the claims in `docs/research/ed-mcp-journal-handling.md` that the milestone 2 design would rest on. It is not a second pass over the whole report. Sixteen claims were checked at their source: the clone of `pilotso11/ed-mcp` at commit `0081e8b44f133c9986c4dc7bb4a95bf5e9e08ef1`, its commit log, and its pull requests on GitHub. The rest stand as the report labels them. Nothing was run, and no real journal file was read.

## Checked and confirmed

| Claim in the report | How it was checked | Result |
|---|---|---|
| The commit read is `0081e8b…`, version 0.12.0, dated 2026-12-05 | `git rev-parse HEAD`, `git log -1`, `package.json` | Confirmed. |
| Files are cached on `stat` size and mtime; a changed file is read and parsed again in full | Read `src/journal/reader.ts:18-40` | Confirmed. A line that fails to parse is skipped with no count. |
| Two name patterns, both starting `Journal.`; order is name time, part, then mtime; the look-back filter runs on names before any `stat` | Read `src/journal/files.ts:12-61` | Confirmed. |
| The look-back is 14 days and a state build is reused for 1 second | Read `src/journal/service.ts:35-37` | Confirmed. |
| Commanders are not kept apart: `FID` is never read | Searched `src/` for `FID` | Confirmed: no match. |
| `Status.json`, `NavRoute.json` and `ModulesInfo.json` are never read | Searched `src/` for the three names | Confirmed: one comment in the plans schema, no reader. |
| Nothing is reset at `Commander` or `LoadGame`; a `LoadGame` naming a suit, taxi, fighter or SRV leaves the ship alone; a different hull clears jump range, cargo capacity and fuel capacity | Read `src/journal/state.ts:420-439` | Confirmed. |
| `Materials` clears all three kinds and fills them again; there is no cap, only a floor of zero; a material with no usable category that is not already held is dropped | Read `src/journal/state.ts:357-370` and `620-629` | Confirmed. |
| `EngineerContribution` is applied only when `Type` is exactly `Material` or `Materials` | Read `src/journal/state.ts:687-691` | Confirmed. Our own research (`journal-files.md`, line 115) records that the manual spells the value in lower case, so the disagreement is real. |
| `EngineerCraft` names no ship and is applied to the ship flown; it keeps the blueprint, grade and quality the event leaves out | Read `src/journal/state.ts:653-676` | Confirmed. |
| In the `Missions` snapshot `Expires` is read as seconds left, and 0 means no expiry | Read `src/journal/state.ts:754-779` | Confirmed as what the code does. That the game means seconds left is the author's claim. |
| `Cargo.json` is used only for the ship and only when its `timestamp` is not older than the newest `Cargo` event; a failed read is silent | Read `src/journal/service.ts:335-358` | Confirmed. The comment gives sync order as the reason. |
| `MaxJumpRange` is modelled as unladen with fuel for one jump, the reserve tank left out; the formulas matched four real `Loadout` events | Read `src/ships/calc/core.ts:148-175`; read the body of PR #33 | Confirmed. The PR names four ships and a match to about 1e-5. A code comment says "three golden Loadouts"; the PR body is the later and fuller statement. |
| The stored-modules replay matched the game's next `StoredModules` in all 1,002 cases (34 differed before the fix); `ShipRedeemed` puts the ship in storage; none of 251 `ModuleRetrieve` events carries a `StorageSlot`; `Quality` matched in all 82 engineered cases; all 91 experimental `EngineerCraft` events carry blueprint, grade and quality | Read the message of commit `852b6a9`, `docs/tools.md:521`, and the inline review replies on PR #109 | Confirmed as the author's statements. The counts are the author's, from the author's own journals; nobody else has checked them. |
| ed-mcp's docs say the game writes `StoredModules` at login, and a comment says it writes `Loadout` only on leaving outfitting | Read `docs/tools.md:521` and `src/journal/state.ts:234-237` | Confirmed that it says so. Both disagree with our verified local data: see below. |
| `journal_events` returns raw events of any type, through a reader with no keep filter | Read `src/tools/journal.ts:317-350` and `src/journal/service.ts:121-122` | Confirmed. The tool's own description says "as the game wrote them". |

## What our own data already says about two of the report's open points

- **`StoredModules` at login.** Our verification (`verification/journal-files.md`, row 29) found it at every opening of the outfitting screen and after `ModuleRetrieve`, `ModuleSellRemote` and `FetchRemoteModule`, and never at a load. ed-mcp's author says "at login". One account each. The live test (item 6 of the report's list) settles it; until then the design must not rely on a `StoredModules` at login.
- **`Loadout` only on leaving outfitting.** Our verification (`verification/journal-files.md`, row 23) counted 90 `Loadout` events: 39 after `Embark`, 21 in the load block, 12 after `ModuleBuy`, 5 after `DockSRV`, 4 after `ShipyardSwap`, 4 after `StoredModules`, and others. So the comment is too narrow, as the report says. The 12 after `ModuleBuy` partly answer the report's live-test item 5: a `Loadout` does follow a purchase. Whether it is written inside the screen or on leaving it, and whether one follows an engineering roll, is still open.

## Not checked

- Every line reference outside the sixteen claims above: the stored-module rule table, the mission and engineer rules, the on-foot code, the test list in section 13, and the history table in section 14 except commit `852b6a9` and PRs #33 and #109.
- The figure of about 800 to 850 journal files for one long-time player.
- Anything about how Node reads a file the game holds open. The report leaves this as inferred, and it is one of the items for the live test.
- The report's eighteen design items. They are recommendations, not facts; they are weighed when the milestone 2 plan is written.

## What this means for the milestone 2 plan

The report can be used as written. Its facts about ed-mcp's code held at every point checked. Its claims about the game are of two kinds, and the plan must keep them apart:

1. **Backed by counts from real play** (the stored-module rules, `MaxJumpRange`, the `TechnologyBroker` shape). These are one player's data, stated by that player. They are good starting rules, to be tested with our own hand-made fixtures.
2. **Stated without evidence** (`Missions.Expires` as seconds left, `StoredModules` at login, `Loadout` only on leaving outfitting, the case of `EngineerContribution.Type`). Each is on the report's list for the test with the game running. Two of them disagree with our own verified data.

No personal data is in the report: no commander name, ship name, account id or journal line. Ship types and event names only.

## Settled later by the test with the game running (2026-12-05)

`docs/research/live-game-test.md` checked the four claims listed above as stated without evidence:

- **`Missions.Expires` is seconds left:** right. It matched the mission's `Expiry` to the second.
- **`StoredModules` at login:** wrong for this account. It is written with the outfitting screen and never in a login block.
- **`Loadout` only on leaving outfitting:** right about outfitting, where it is written on leaving the screen and not on the purchase. Wrong as a general rule, and none is written after engineering.
- **The case of `EngineerContribution.Type`:** the one event on this account says `Commodity`, with a capital. A contribution of materials has not been seen.
