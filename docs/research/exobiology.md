# Exobiology: what the journal, the game's sources and Spansh hold

**Research:** 2026-12-13, for the sixth round of requests (`docs/feature-requests.md`, "Sixth round: exobiology" and its addendum, in git at `7eb83e1`).
**Status:** the journal parts and the Spansh part are measurements. The game-rules part (section 3) rests on sources that are labelled one by one. Spot-check: `docs/research/verification/exobiology.md`.

**Four parts:**

1. **The journal files on the build PC**, read-only: event names, key names, counts, the order of lines and whether a body id resolves to a name. Nothing else was printed or kept. Also Frontier's journal manual, the community's journal schemas, and a public set of players' journals.
2. **The game's rules** for sampling, losing and selling organic data, and the bonus.
3. **The value of each species**, and where a table of values may be copied from.
4. **Spansh's genus data**: 10 read-only calls.

Every figure is labelled **VERIFIED** (counted in files, seen in an answer, or read in a named primary source), **INFERRED** (reasoning, or a community claim) or **UNKNOWN**.

## 1. The journal

### 1.1 What was read

- **The build PC's journals:** 44 files. 66 `ScanOrganic` lines at the first count, the oldest 21 days old, all inside the 180-day look-back; 70 at a later count the same day. VERIFIED.
- **Frontier's journal manual v38** (`https://hosting.zaonce.net/community/journal/v38/Journal_Manual_v38.pdf`), the newest; v39 to v42 at the same address pattern answer 404. VERIFIED.
- **The community's journal schemas**, `jixxed/ed-journal-schemas` at `128c100eff4dfbf414e921784744348ecf8cdd25`. As `journal-schema-comparison.md` found, only key names, places and types are taken from them. VERIFIED.
- **A public set of players' journals**: `rster2002/ed-journals` at `900028d91f560c5afc537533188d3b9a823103e1`, folder `test-files/journals`, 1,363 files from 2020-09 to 2026-09, game builds from the Fleet Carriers Update patches of 2020 to 4.4.1.1, none of 4.5.0.0. It holds 10,879 `ScanOrganic`, 26 `SellOrganicData` and 2,479 `SAASignalsFound` lines. They are real players' journals: only counts and the game's own words were taken from them, and nothing from them may go into a fixture. Called "the public journals" below. VERIFIED.

### 1.2 The lines

| Line | Keys on the build PC (VERIFIED) | Manual v38 | Schemas `128c100` (types) |
|---|---|---|---|
| `ScanOrganic` | `ScanType`, `Genus`, `Genus_Localised`, `Species`, `Species_Localised`, `Variant`, `Variant_Localised`, `SystemAddress`, `Body`, `WasLogged` | §12.22: written "when the player uses the Organic Sampling Tool"; "The first scan is 'Log', subsequent scans are 'sample' until fully scanned, final scan is 'analyse'". `Body` is an integer (the body id) in the example | `Body` and `SystemAddress` integers; `WasLogged` boolean; the rest strings |
| `SellOrganicData` | `MarketID`, `BioData[]`; items `Genus`, `Genus_Localised`, `Species`, `Species_Localised`, `Variant`, `Variant_Localised`, `Value`, `Bonus` | §12.24: the keys, no meanings. The example has `Bonus` = 4 × `Value` | `MarketID`, `Value`, `Bonus` integers |
| `SAASignalsFound` | `SystemAddress`, `BodyID`, `BodyName`, `Signals[{Type, Type_Localised, Count}]`, `Genuses[{Genus, Genus_Localised}]` | §6.15: "when using SAA scanner on a planet or rings"; v35 changelog (Update 13, July 2022): "Extended the SAASignalsFound event to include the genuses" | `Genuses` optional; `BodyID` integer |
| `FSSBodySignals` | `SystemAddress`, `BodyID`, `BodyName`, `Signals[]` | §6.5: a count of signals; no genera | |
| `Died` | killer keys only | no body, no system, no rule on data | requires nothing |

- `Variant` was added in manual v37 (May 2023), and appears in the public journals from build 4.0.0.1500. VERIFIED.
- `WasLogged` is not in manual v38. The schemas added it on 2025-09-29 (commit `63074de`). On the build PC it was true on 1 `Sample` and 1 `Analyse` line and false on the rest; in the public journals it was false on all 142 lines that have it. Its meaning is UNKNOWN: one player says it is true once the data was sold, and it is said to be buggy, in a note attributed to EDMC-BioScan that is not in its repository at `fc6b85c`.
- **Localised keys** (manual §2.4): a symbol value gets a separate `<Key>_Localised` key, in the game's language, left out when it equals the symbol. VERIFIED. That the `$…;` symbol is the same in every language the manual implies but does not state: INFERRED.

### 1.3 Counts on the build PC (first count, 2026-12-13)

- `ScanType`: `Log` 18, `Sample` 32, `Analyse` 16. Per species on a body: `Log, Sample, Sample, Analyse` 16 times; `Log` alone 2 times, both when the player moved on to another species. No death came while a species was unfinished. VERIFIED.
- `SellOrganicData`: 6 lines of 1 to 3 items, 13 items in all, every `Bonus` 0. VERIFIED.
- `SAASignalsFound`: 27 right after the `SAAScanComplete` of the same body, 15 at other moments; 18 with an empty genus list; on each of the 24 with biological signals, the number of genera equalled the biological count. VERIFIED.
- Every genus symbol had the form `$Codex_Ent_<X>_Genus_Name;` (8 distinct). VERIFIED.
- Every body of every `ScanOrganic` line was named by an `ApproachBody` line, and also by an `SAASignalsFound` line (70 of 70 at the later count). VERIFIED.
- All 16 analysed species were on a body with an `SAASignalsFound` line. VERIFIED.

## 2. Body names

- A body is keyed by `SystemAddress` + `BodyID`. In the public journals, 53,242 of 53,243 such pairs gave one name, and 1,240 of the 1,241 bodies of `ScanOrganic` lines were named by another line. VERIFIED.
- Lines that give a name with its id: `Scan`, `SAASignalsFound`, `FSSBodySignals`, `SAAScanComplete`, `ApproachBody`, `LeaveBody`, `Touchdown`, `Liftoff`, `Embark`, `Disembark`, `SupercruiseExit`, `Location`. VERIFIED (manual and schemas).
- Spansh keys a body the same way: its `id64` is the system's `id64` plus `body_id << 55`, true for the 3 bodies of the recording `internal/spansh/testdata/replay/responses/bodies/biological_signals.json`. VERIFIED.

## 3. The game's rules

### 3.1 Sampling

- **Three samples** per species: Frontier's Odyssey guide (`https://www.elitedangerous.com/en-US/news/odyssey-guide`), "You will need to collect three samples of each lifeform". VERIFIED.
- **The lines:** the first sample writes `Log`, the second and third `Sample`, and `Analyse` follows the third once the analysis is done. In the public journals, 2,701 of about 2,754 runs had exactly that sequence and none was `Log, Sample, Analyse`. `Analyse` came within 5 s of the third `Sample` in 2,634 of 2,705 cases, and in 12 more than 30 s later (up to 2,435 s), after lines such as `Embark`, `Liftoff`, `FSDJump`. VERIFIED (journals). The manual's sentence is ambiguous on whether `Analyse` is a fourth line.
- **Another species before finishing:** logging a different species drops the unfinished one. 45 cases in the public journals; each of the 35 dropped species scanned again later began with a new `Log`. Logging the same species again restarts it (4 cases). No line marks the drop. VERIFIED (journals); the same is said by ed-mcp PR #85 and players.
- **What unfinished sampling survives:** `Embark`, `Liftoff`, `SupercruiseEntry` and a relog, in the public journals. After `LeaveBody` or a jump, no case of sampling carrying on was seen. Leaving the body or the system: UNKNOWN.
- **The distance between samples** ("some hundreds of metres", guide) is in no journal line; `ScanOrganic` has no position. VERIFIED.

### 3.2 Losing and keeping unsold data

- **A lost ship:** the guide says "if you lose your ship on the return journey, all your claims will be lost to the void". VERIFIED.
- **A death on foot or in the SRV:** players report all unsold exobiology data is lost (`https://forums.frontier.co.uk/threads/exobiology-and-codex-data-lost-on-foot-or-srv-death.589199/`, 2021; `https://forums.frontier.co.uk/threads/is-your-exobio-data-banked-when-you-board-your-ship-now.600962/`, 2022). No statement from Frontier was found. INFERRED. One public case fits it: 24 analysed species were unsold at a ship death, and the next sale, of 85 items, is wholly explained by the 94 analyses made after the death. Since a sale line names no body, it cannot show that none of the 24 was sold.
- **A respawn without a death** (`Resurrect` with no `Died`, such as a fleet carrier escape pod): UNKNOWN. In one public case, the 9 species analysed before such a respawn were all sold 1.5 hours after it.
- **Kept:** across logging out (352 sold items had been analysed in an earlier session), boarding (412), and changing ships (19). VERIFIED (journals).

### 3.3 Selling

- At Vista Genomics, on "the concourses of ports, megaships and fleet carriers which have an active Vista Genomics vendor" (GalNet, 29 Nov 3308). VERIFIED.
- Sales come in parts: 7 sale lines within 5 minutes, of 1 to 124 items, on one day. Whether one chosen species can be sold alone: UNKNOWN. VERIFIED (journals).
- **A sale line names no body and no system**, only each item's genus, species, variant, value and bonus, one item per analysed sample. Matching a sale to a body is possible only by species, and is ambiguous when one species was analysed on several bodies. VERIFIED.
- At a fleet carrier, the journal writes the full value (488 of 488 items matched the table). Players say the seller is paid 75% there: UNKNOWN.

### 3.4 The bonus

- Update 14 (29 Nov 2022, `https://www.elitedangerous.com/news/elite-dangerous-update-14-release-notes`): "Increases have been made to the base payout for scanning organics", and "the multiplier for first-time organic scans from 2 to 5". VERIFIED.
- A non-zero `Bonus` is exactly 4 × `Value` (so 5 × in all) in all 769 such public items, January 2023 to February 2025, and in the manual's example; 77 items had 0. VERIFIED.
- **What earns it is not settled.** Update 14 says "first-time organic scans". Frontier's Odyssey guide, older than Update 14, says the payout is much higher for the first to scan the body, the first to make a footfall there and the first to register the lifeform, without saying what each adds. Community evidence ties it to a first footfall in an unpopulated system (EliteNexus PR #7; EDMC-BioScan). INFERRED. One sale can hold the same species with a bonus and without one.

## 4. The value of each species

### 4.1 The sources

| Source | Licence | File and commit | Keyed by | Rows with a value |
|---|---|---|---|---|
| **EDDI** | Apache-2.0, a copy source of this project | `DataDefinitions/OrganicSpecies.cs` at `6e73a37d5308cf8e65bd715f4b2edb5e5c0d34ea` (rows identical at `develop` on 2026-12-12) | the `Species` symbol without `$Codex_Ent_` and `_Name;`, case-blind | 118, plus 33 at a placeholder 50,000 (space organisms, Thargoid barnacle) |
| ed-journals | MIT | `ed-journals/src/modules/exobiology/models/species.rs` at `900028d` | the symbol | 118 plus 5 barnacles |
| EDMC-BioScan | GPL-2.0, check only | `src/bio_scan/bio_data/` at `fc6b85c3de48c8fb79fa9e4f79ad780e48f56629` | the full symbol | 118 |
| Canonn's price list | Canonn's | bioforge `data/samples.json` at `079c571836250b320f2e579ff04f73ca0b59d78e`, and the community wiki's "Vista Genomics" page (revid 161878), which cites it | English names | 96 names (three Horizons families lumped) |

- `docs/decisions.md` (2026-12-05, decision 1) names EDDI, EliteDangerousCore and EDEngineer as the compilations that may be copied. EDDI needs no new decision; ed-journals would be a fourth source and is not used.
- **Agreement:** EDDI, ed-journals and BioScan agree on 115 of 118. Canonn and the wiki agree with EDDI on every row they hold. VERIFIED.
- **Disputed:**

| Species (EDDI key) | EDDI | Others | Settled at |
|---|---|---|---|
| Radicoida Unica (`Ingensradices_Unicus`) | 952,296 | ed-journals and BioScan 119,037, neither a copy source; the wiki gives no value. 952,296 is 8 × 119,037; why the two differ is not known (a community goal that raised payouts for a while was offered as the reason, unchecked) | 952,296, in doubt: the owner's decision of 2026-12-13. EDDI set it on purpose (commit `a9a05be`, 2026-03-30, "Tidy value for radicoida organic"), and a real sale line of 2026-01-17 in EDDI's samples paid it |
| Concha Biconcavis (`Conchas_04`) | 19,010,800 | Canonn, wiki, ed-journals agree; BioScan and a wiki summary 16,777,215 | 19,010,800, in doubt |
| Fonticulua Fluctus (`Fonticulus_05`) | 20,000,000 | all agree but a wiki summary, 16,777,215 | 20,000,000, in doubt |
| Bacterium Omentum (`Bacterial_11`) | 4,638,900 | all agree but ed-journals, 4,689,800 | 4,638,900, in doubt |

  The rule is that of `docs/decisions.md` (2026-12-05): "A value the sources dispute is settled by what most of them and the current wiki say, and the answer marks it as in doubt." Radicoida is the one exception, by the owner's decision. 16,777,215 is 2^24 − 1.
- **Current:** real sale lines confirm 81 of the 118 values, with no difference: the public journals (76 species, 2023-01 to 2025-02), EDDI's sample lines in `Events/OrganicDataSoldEvent.cs` (5 more), and the manual's example (Tubus Conifer 2,415,500). No update notes from 4.2.0.0 to 4.5.0.0 mention organics or payouts. The values in the community schemas' examples are from before Update 14 and must not be used. VERIFIED.
- **Variant** does not change the value: 26 species were sold in two or more variants (told apart by the `Variant` symbol), and each of the 76 species sold was sold at one value. VERIFIED (journals).
- **Keys that are not `<Genus>_<NN>`:** 28, the Horizons families (`Sphere…`, `Seed…`, `Tube…`), `Vents`, `Cone`, `Ground_Struct_Ice` and `Ingensradices_Unicus`. VERIFIED.

### 4.2 Genus names

The game's English genus names (`Genus_Localised`) were read from the public journals for 19 genera, and EDDI's sample lines (`Events/ScanOrganicEvent.cs`, `Events/OrganicDataSoldEvent.cs`) give `Brain Trees` for Brancae and a species name for Sphere; EDDI's English names are in `DataDefinitions/Properties/OrganicGenus.resx`. Each EDDI species row names its genus (`OrganicGenus.cs`).

| EDDI genus edname | Journal symbol | The game's English name | EDDI's name | Spansh's name |
|---|---|---|---|---|
| Aleoids | `$Codex_Ent_Aleoids_Genus_Name;` | Aleoida | Aleoida | Aleoids |
| Bacterial | `$Codex_Ent_Bacterial_Genus_Name;` | Bacterium | Bacterium | Bacterial |
| Brancae | `$Codex_Ent_Brancae_Name;` | Brain Trees | Brain Tree | Brain Trees |
| Cactoid | `$Codex_Ent_Cactoid_Genus_Name;` | Cactoida | Cactoida | Cactoids |
| Clypeus | `$Codex_Ent_Clypeus_Genus_Name;` | Clypeus | Clypeus | Clypeus |
| Conchas | `$Codex_Ent_Conchas_Genus_Name;` | Concha | Concha | Conchas |
| Cone | `$Codex_Ent_Cone_Name;` | Bark Mounds | Bark Mounds | Bark Mounds |
| Electricae | `$Codex_Ent_Electricae_Genus_Name;` | Electricae | Electricae | Electricae |
| Fonticulus | `$Codex_Ent_Fonticulus_Genus_Name;` | Fonticulua | Fonticulua | Fonticulus |
| Fumerolas | `$Codex_Ent_Fumerolas_Genus_Name;` | Fumerola | Fumerola | Fumerolas |
| Fungoids | `$Codex_Ent_Fungoids_Genus_Name;` | Fungoida | Fungoida | Fungoids |
| Ground_Struct_Ice | `$Codex_Ent_Ground_Struct_Ice_Name;` | Crystalline Shards | Crystalline Shards (resx key `GroundStructIce`) | Crystalline Shards |
| Ingensradices | `$Codex_Ent_Ingensradices_Genus_Name;` | Radicoida | Radicoida | none |
| Osseus | `$Codex_Ent_Osseus_Genus_Name;` | Osseus | Osseus | Osseus |
| Recepta | `$Codex_Ent_Recepta_Genus_Name;` | Recepta | Recepta | Recepta |
| Shrubs | `$Codex_Ent_Shrubs_Genus_Name;` | Frutexa | Frutexa | Shrubs |
| Sphere | `$Codex_Ent_Sphere_Name;` (EDDI's sample lines) | not a genus name: the line's genus text is a species name, "Luteolum Anemone" | Anemone | Anemones |
| Stratum | `$Codex_Ent_Stratum_Genus_Name;` | Stratum | Stratum | Stratum |
| Tubers | not seen (one report: `$Codex_Ent_Tube_Name;`) | not seen | Tuber | Tubers |
| Tubus | `$Codex_Ent_Tubus_Genus_Name;` | Tubus | Tubus | Tubus |
| Tussocks | `$Codex_Ent_Tussocks_Genus_Name;` | Tussock | Tussock | Tussocks |
| Vents | not seen | not seen | Amphora | Amphora Plants |

- Spansh's names are mostly the symbol's middle part (`Bacterial`), not the game's names: only 2 of the 8 genera on the build PC have the same name in both. VERIFIED.
- EDDI's sample sale line in `Events/OrganicDataSoldEvent.cs` has the genus `$Codex_Ent_Sphere_Name;` localised as a species name ("Luteolum Anemone"), so the Horizons genus lines may be irregular. The public journals hold no `Sphere` symbol. VERIFIED (EDDI's sample line).
- EDDI's genus list also gives a least distance between samples per genus (`minimumDistanceMeters`); not used.

## 5. Spansh's genus data

Calls of 2026-12-13, with a generic User-Agent, using only public names.

- `GET /api/bodies/field_values/genuses`: 21 names (the Spansh column above), with body counts from 788 (Amphora Plants) to about 2.9 million (Bacterial). No Radicoida. VERIFIED.
- `GET /api/bodies/searchable_fields`: `genuses` is of type `group`, `multiple`, subfield `name`. VERIFIED.
- `POST /api/bodies/search` with `"genuses": {"value": ["Stratum"]}` and Sol as reference: 3,858 bodies within 200 ly, each row's `genuses` (`[{"name": …}]`) holding Stratum. VERIFIED.
- Two values mean **any**: `["Stratum", "Bacterial"]` returned rows with Bacterial alone. VERIFIED.
- **Case matters:** `["stratum"]` returned 0 bodies. VERIFIED.
- `count` stops at 10,000. VERIFIED.
- Of 100 bodies with biological signals 300 to 400 rows from Sol, 99 had genera, and every list's length equalled the biological count. VERIFIED.
- Where Spansh's genera come from is not documented. EDDN's `journal/1` schema carries `SAASignalsFound` with extra keys allowed, and its `fssbodysignals/1` has no genera (EDDN at `1c8dbb0f9e49c92b8f58b36c0411fec7724b467e`). Its `codexentry/1` carries a codex entry's name with `BodyID` and `BodyName`, which could be another way genera reach Spansh. So a body that no player has mapped, or scanned a lifeform on, most likely has no genera on Spansh. INFERRED.

## 6. What a text a model reads may state, and must not

**May state:**

1. A species takes three samples: the journal writes `Log` for the first and `Sample` for the second and third, and `Analyse` once the analysis is done.
2. Logging another species before finishing drops the unfinished one; no journal line marks it.
3. Unfinished sampling survives boarding, lift-off, supercruise and logging out.
4. No journal line gives where a sample was taken or the distance between samples.
5. Organic data is sold at Vista Genomics.
6. A sale line names the species sold and no body or system, and one sale need not cover all unsold data.
7. `Bonus` is what the sale line records on top of `Value`; when not zero it has been 4 × `Value`.
8. Frontier says unsold claims are lost with a lost ship; unsold data survives logging out, boarding and changing ships.
9. Mapping a body with the Detailed Surface Scanner gives its genera; the full spectrum scan gives only a count of biological signals.
10. That a death loses all unsold data is the server's assumption from Frontier's guide and players' reports, said as such.

**Must not state:**

1. Any meaning of `WasLogged`.
2. What earns the bonus.
3. That `Analyse` is the third sample, or that it always follows within seconds.
4. That leaving the body or the system drops, or keeps, an unfinished sample.
5. That a respawn without a death loses data, or that a death differs by vehicle.
6. That a sale sells everything, or that a sold species came from a given body (beyond the server's matching, said as such).
7. That every genus symbol is `$Codex_Ent_<X>_Genus_Name;`, or that species symbols are numbered.
8. That each `SAASignalsFound` is a fresh mapping: it repeats at login and at other times.
9. That the number of genera always equals the biological count.
10. That Spansh's genus names are the game's, that its list is complete, or that Spansh documents where its genera come from.
11. That a `Died` line says where the player died.
12. That Frontier documents the `Log`/`Sample`/`Analyse` sequence, or what a first scan of the body, a first footfall or a first registration of the lifeform each adds to the payout.
13. That a fleet carrier pays 75%.
14. That only mapping gives Spansh a body's genera, or that a body with no genera on Spansh has no life.
