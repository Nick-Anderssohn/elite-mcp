# Verification: `docs/research/exobiology.md`

**Date:** 2026-12-13
**Method:** an independent reviewer re-checked every claim it could reach in a primary source, by reading and counting, never by trusting the report. The sources were the clones the research used, with their commits confirmed and unchanged (ed-journals `900028d`, ed-journal-schemas `128c100`, EDMC-BioScan `fc6b85c`, EDDN `1c8dbb0`, bioforge `079c571`, EDDI `develop` at `2673f0f`), plus a fresh copy of EDDI at `6e73a37`. It also read Frontier's journal manual v38, the Odyssey guide, the Update 14 notes and GalNet, the GitHub API and the community wiki's API, and made 6 calls to Spansh with a generic User-Agent. Its counting scripts printed only counts and the game's own words. It did not open the build PC's journal folder, so sections 1.1 and 1.3, the build-PC column of 1.2 and the "only 2 of the 8 genera" line of 4.2 were not re-checked.

## Overall verdict

The claims a plan rests on hold. The manual quotes, the schema types, EDDI's rows and keys, the four disputed values, the bonus ratio, the run sequences, the drop and restart counts, the body keys and all six Spansh claims recount exactly. Four findings changed the report:

1. **Radicoida Unica.** The draft the reviewer read settled the row at 119,037. Its own evidence says otherwise: a real sale line of 2026-01-17 in EDDI's samples pays 952,296, and EDDI set that value on purpose in commit `a9a05be` (2026-03-30). The two sources that give 119,037 are not copy sources. The reason given for the gap, a community goal that raised payouts, has no source. The owner had already settled the row at 952,296, marked in doubt, while the check ran. The report now gives EDDI's commit as the reason and calls the community goal unchecked.
2. **The bonus.** "Frontier says only 'first-time organic scans'" was wrong. The Odyssey guide, which is older than Update 14, also says the payout is much higher for the first to scan the body, make a footfall there and register the lifeform. What earns the bonus is still not settled. Section 3.4 and must-not item 12 now say this.
3. **Variants.** The count of species sold in two or more variants is 26, not 42. The 42 came from counting a missing `Variant` key as a variant. The conclusion holds: each species sold was sold at one value.
4. **The Horizons anemone line.** It was labelled as seen in the public journals. It is EDDI's sample sale line; the public journals hold no `Sphere` symbol.

Counts: of 55 claims, 49 confirmed (several with a note), 2 wrong in a figure, 1 wrong in its source, 2 partly confirmed, and 1 stronger than its evidence. Of the ten things a text may state, 9 are supported and 1 was worded too strongly.

## Claims checked

| # | Claim | Verdict | Evidence |
|---|---|---|---|
| 1 | Manual v38 is the newest; v39 to v42 answer 404 | CONFIRMED | v38 200; v39 to v42 404 at the same address pattern |
| 2 | §12.22: written when the player uses the Organic Sampling Tool; the Log / sample / analyse quote; the keys; `Body` an integer in the example; no `WasLogged` | CONFIRMED | Manual v38 §12.22 |
| 3 | §12.24: keys with no meanings; example `Bonus` = 4 × `Value`; Tubus Conifer 2,415,500 | CONFIRMED | 9,662,000 = 4 × 2,415,500; example dated 2022-12-07 |
| 4 | §6.15 wording; `Genuses`; v35 changelog (Update 13) added the genera | CONFIRMED | Manual v38 §6.15 and changelog |
| 5 | §6.5 `FSSBodySignals` gives a count, no genera | CONFIRMED | Manual v38 §6.5 |
| 6 | §2.4: a separate `_Localised` key, left out when equal to the symbol | CONFIRMED | That the symbol is the same in every language is implied, not stated; the report now marks it INFERRED |
| 7 | `Variant` added in manual v37 (May 2023) | CONFIRMED | Manual v38 changelog |
| 8 | Schema types at `128c100` for `ScanOrganic`, `SellOrganicData`, `SAASignalsFound`, `Died` | CONFIRMED, every key | `schemas/<Event>/<Event>.json` |
| 9 | `WasLogged` added to the schemas on 2025-09-29 in `63074de` | CONFIRMED | GitHub API |
| 10 | The schemas' example values are from before Update 14 | CONFIRMED | Values with `Bonus` equal to `Value` |
| 11 | Public journals: 1,363 files; 10,879 `ScanOrganic`, 26 `SellOrganicData`, 2,479 `SAASignalsFound`; no 4.5.0.0 build | CONFIRMED | ed-journals `test-files/journals` |
| 11b | Their range is 2022-10 to 2026-09, builds 3.8 to 4.4.1.1 | WRONG, immaterial | First lines from 2020-09; builds include the Fleet Carriers Update patches. Corrected |
| 12 | The game's English names of 19 genera; Sphere, Tubers and Vents not seen | CONFIRMED | All 19 symbol-to-name pairs match, one name per symbol |
| 13 | The anemone line with genus `$Codex_Ent_Sphere_Name;`, "VERIFIED (journals)" | Substance CONFIRMED, source WRONG | It is EDDI's sample line in `Events/OrganicDataSoldEvent.cs`. Corrected |
| 14 | `WasLogged` false on all 142 public lines that have it | CONFIRMED | Public journals |
| 15 | `Variant` appears from build 4.0.0.1500 | CONFIRMED | First on 2023-05-09 |
| 16 | A non-zero `Bonus` is 4 × `Value` in all 769 items, 2023-01 to 2025-02; 77 at 0 | CONFIRMED exactly | Public journals |
| 17 | 2,701 of about 2,754 runs are `Log, Sample, Sample, Analyse`; none is `Log, Sample, Analyse` | CONFIRMED within 0.2% | 2,704 of 2,758 by the reviewer's grouping; none `Log, Sample, Analyse` |
| 18 | `Analyse` within 5 s of the third sample in 2,634 of 2,705; 12 over 30 s, the longest 2,435 s | CONFIRMED exactly | The longest crosses an `FSDJump` |
| 19 | Logging another species drops the unfinished one (45 cases; 35 rescans began with `Log`); 4 same-species restarts | CONFIRMED exactly | Public journals; ed-mcp PR #85 states the same |
| 20 | Unfinished sampling survives `Embark`, `Liftoff`, `SupercruiseEntry` and a relog; none carried on after `LeaveBody` or a jump | CONFIRMED | The one run crossing a jump had all three samples before it |
| 21 | Unsold data kept across logout, boarding and a ship change | CONFIRMED in kind | The counts depend on how items are matched |
| 22 | A ship death: 24 unsold species, "none of them in the next sale of 85" | PARTLY | 24 and 85 confirmed, and 94 later analyses explain the sale; but a sale names no body, so "none" cannot be shown. Reworded |
| 23 | A respawn without a death: the 9 species before it were sold 1.5 h later | ROUGHLY CONFIRMED | 12 pending species, sold 1.4 h later, by a simpler count |
| 24 | 7 sale lines within 5 minutes, of 1 to 124 items | CONFIRMED | Span 306 s |
| 25 | At a fleet carrier, 488 of 488 items match the table | CONFIRMED | Every value equals EDDI's |
| 26 | 53,242 of 53,243 body pairs give one name; 1,240 of 1,241 sampled bodies named by another line | CONFIRMED | Exactly one pair with two names; the total differs by method. `Location` and `SupercruiseExit` can name a station |
| 27 | The 12 events that give a body name with its id | CONFIRMED | Schemas `128c100` |
| 28 | Spansh's body `id64` = system `id64` + `body_id << 55` | CONFIRMED | `internal/spansh/testdata/replay/responses/bodies/biological_signals.json` |
| 29 | The Odyssey guide on three samples, the distance between them, and claims lost with the ship | CONFIRMED | The guide also has the first-scan, footfall and registration sentence the report left out (see 2 above) |
| 30 | GalNet 29 Nov 3308 on where Vista Genomics buys | CONFIRMED | GalNet |
| 31 | Update 14 on base payouts and the multiplier from 2 to 5 | CONFIRMED verbatim | Update 14 notes, 29 Nov 2022 |
| 32 | EDDI `6e73a37`: 151 rows, 118 with a value, 33 at 50,000; identical at `develop` on 2026-12-12 | CONFIRMED | A later `develop` commit, `b0781bc`, changes no row |
| 33 | The key: the `Species` symbol without `$Codex_Ent_` and `_Name;`, case-blind | CONFIRMED | `NormalizeSpecies`, `FromEDName` |
| 34 | 28 keys are not `<Genus>_<NN>` | CONFIRMED | 8 `Sphere…`, 8 `Seed…`, 8 `Tube…`, `Vents`, `Cone`, `Ground_Struct_Ice`, `Ingensradices_Unicus` |
| 35 | EDDI's values of the four disputed rows | CONFIRMED | `OrganicSpecies.cs` |
| 36 | ed-journals: 118 values plus 5 barnacles; differs from EDDI on two rows | CONFIRMED | `species.rs` at `900028d` |
| 37 | BioScan: 118 values; its three differences | CONFIRMED | `src/bio_scan/bio_data/` at `fc6b85c` |
| 38 | EDDI, ed-journals and BioScan agree on 115 of 118 | CONFIRMED | As above |
| 39 | Canonn's 96 names all equal EDDI; the wiki's "Vista Genomics" page agrees and cites it | CONFIRMED | The wiki gives no value for Radicoida at all |
| 40 | A wiki summary gives 16,777,215 for two species | CONFIRMED | Wiki revid 170549 |
| 41 | Radicoida Unica settled at 119,037 by most sources | STRONGER THAN ITS EVIDENCE | See 1 above. Whether a community goal ran on 2026-01-17 could not be checked. The row now follows the owner's decision |
| 42 | Real sale lines confirm 81 values: 76 from the public journals, 5 from EDDI's samples, and the manual's example | CONFIRMED | The 5: Cone, Ingensradices_Unicus, Sphere, SphereEFGH, Stratum_01 |
| 43 | 42 species sold in two or more variants | WRONG | 26 by the `Variant` symbol. Corrected |
| 44 | EDDI's genus ednames and English names, `GroundStructIce` among them | CONFIRMED, all 22 rows | `OrganicGenus.cs`, `OrganicGenus.resx` |
| 45 | `field_values/genuses`: 21 names, 788 to about 2.9 million bodies, no Radicoida | CONFIRMED | Spansh |
| 46 | `genuses` is a group, multiple, subfield `name` | CONFIRMED | Spansh |
| 47 | `["Stratum"]` from Sol: 3,858 bodies within 200 ly, each holding Stratum | CONFIRMED | Spansh |
| 48 | Two values mean any | CONFIRMED | 96 rows Bacterial only, 1 Stratum only, 3 both |
| 49 | Case matters | CONFIRMED | `["stratum"]` gives 0 |
| 50 | `count` stops at 10,000 | CONFIRMED in effect | Two searches each gave exactly 10,000 |
| 51 | 99 of 100 bodies with biological signals have genera, each list as long as the count | CONFIRMED exactly | Spansh |
| 52 | EDDN carries `SAASignalsFound`; `fssbodysignals/1` has no genera | CONFIRMED | The inference left out `codexentry/1`, another way genera could reach Spansh. Added |
| 53 | `docs/decisions.md`, 2026-12-05, decision 1, and the rule for disputed values | CONFIRMED | `docs/decisions.md` |
| 54 | Licences: EDDI Apache-2.0, ed-journals MIT, BioScan GPL-2.0 | CONFIRMED | Each repository's licence file |

## What a text may state

Items 1 to 6, 8, 9 and 10 of the report's list are supported. Item 10 is supported as an assumption; the forum threads behind it could not be read (a bot check). Item 7 said "what the game paid", which is more than is known, since what a fleet carrier pays is unknown; it now says "what the sale line records".

## Not checked

The forum threads; EliteNexus PR #7; a note in BioScan that `WasLogged` is buggy (none is in the repository at `fc6b85c`, so the report's claim rests on an outside source only); that the update notes from 4.2.0.0 to 4.5.0.0 say nothing of organics; the report of `$Codex_Ent_Tube_Name;`; the community goal; the 75% at a fleet carrier; and the build PC's journals.

## Corrections made to the report

Made on 2026-12-13, after this check: the public journals' dates and builds (1.1); the symbol across languages marked inferred, and the note on `WasLogged` attributed to BioScan said not to be in its repository (1.2); the death case reworded (3.2); the Odyssey guide's sentence on the bonus (3.4); the Radicoida row's reason (4.1); 26 species in two or more variants (4.1); the anemone line's source (4.2); EDDN's codex feed (5); may-state item 7; must-not item 12; and a new must-not item 14, that only mapping gives Spansh a body's genera, or that a body with no genera on Spansh has no life.
