# Spot-check of `reference-data-sources.md`

**Date:** 2026-12-05.
**What this is:** a light check by Claude of the claims in `docs/research/reference-data-sources.md` that the owner's choice of sources rests on. It is not a second pass over the whole report. Six claims were checked at their source; the rest stand as the report labels them.

## Checked and confirmed

| Claim in the report | How it was checked | Result |
|---|---|---|
| EDEngineer is MIT-licensed and archived; its last commit is 2024-03-22 | GitHub API, repository `msarilar/EDEngineer` | Confirmed: licence MIT, archived, last push 2024-03-22. |
| coriolis-data's MIT grant covers code only, and its data is declared Frontier's | Read `LICENSE.md` of `EDCD/coriolis-data` | Confirmed. Its first paragraph says all data and the associated JSON files are Frontier's intellectual property under Frontier's terms; the MIT text that follows names "Javascript, CSS, HTML, and SVG files only". |
| FDevIDs grants no licence | GitHub API, repository `EDCD/FDevIDs` | Confirmed: no licence detected. |
| EDDI is Apache-2.0 | Read the head of `LICENSE.md` of `EDCD/EDDI` | Confirmed: the file is the Apache License, version 2.0. The GitHub API does not classify it (it reports no known licence), so the file itself is the evidence. |
| EDSY's code is under a non-commercial licence, and it says its game data stays Frontier's | Read the header of `edsy.js` and `eddb.js` in `taleden/EDSY` | Confirmed: Creative Commons Attribution-NonCommercial 4.0 for design, markup and script code; the data "remains the property of Frontier Developments plc". The repository has no licence file; the header is the statement. |
| Since update 18.08 (August 2024) the number of rolls for a grade is fixed by the grade and the player's rank with the engineer | One web search; Frontier's own update notes for 4.0.18.08 came up, and a player discussion of the same day | Confirmed as to the change. The exact figure, rolls = 5 − (rank − grade), comes from the community wiki and was **not** checked. |

## Not checked

- The cross-check counts between sources (for example 291 of 291 grade recipes agreeing between EDDI and EDSY).
- The journal manual's content: no event for pinning a blueprint, and the two undocumented redeem events.
- The text of Frontier's end user licence agreement and of its media usage rules.
- Anything about EDDiscovery's EliteDangerousCore, which the report itself could not reach.

## What this means for the owner's decision

The licence picture the report's recommendation rests on holds up: of the candidate sources, EDDI (Apache-2.0) and EDEngineer (MIT) are the ones whose compilers allow copying, coriolis-data and FDevIDs grant nothing, and EDSY forbids commercial use. That is a statement about the compilers' licences only. Whether Frontier's own terms allow the game facts to be bundled is the question the report could not settle, and it stays the owner's to weigh.
