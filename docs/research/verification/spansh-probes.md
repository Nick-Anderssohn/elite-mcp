# Spansh: follow-up probes

**Date:** 2026-12-04, 21:07 to 21:10 UTC.
**Why:** `docs/research/verification/data-apis.md` left several points unchecked that the per-cycle plans depend on. A verification agent settled them with live calls before the plans were written.
**Later runs:** section 10 adds 25 calls made the same evening, after the review of the cycle plans. Section 11 adds 14 made after the build run, to check two review findings. Section 12 adds 44 made to plan the star search. Section 13 adds 10 made to check feature requests from play. Section 14 adds 95 made to plan the search additions.
**Method:** 63 read-only calls to `https://spansh.co.uk/api/...` in two runs (47, then 16; value-list GETs, name lookups and searches), at least 1.2 s apart, `User-Agent: mcp-research/0.1`, no personal data, well-known public systems only. Every call returned HTTP 200. No 429. Every probe was compared with an unfiltered baseline, and the returned rows were inspected, because Spansh silently ignores a filter it does not understand.

Where this file and `data-apis.md` disagree, this file is newer and wins. Everything below was seen in a response unless marked NOT SETTLED.

## 1. Value lists: `GET /api/{type}/field_values/{field}`

Two response shapes.

- **Simple field** (one value per record): `{"min_max": {value: count}, "values": [...]}`.
- **Combined field** (a list of sub-objects per record): `{"min_max": {subfield: {max, min, scale}}, "values": {subfield: [...]}}`.

Every list below can be used to check a value before sending it. One limit: a combined list gives each part separately (names, classes, ratings), so it cannot say whether a combination such as an 8A Fuel Scoop exists.

### Stations

| Field | Shape | Values |
|---|---|---|
| `type` | simple, 15 values | `Asteroid base`, `Coriolis Starport`, `Dockable Planet Station`, `Dodec Starport`, `Drake-Class Carrier`, `Mega ship`, `Ocellus Starport`, `Orbis Starport`, `Outpost`, `Planetary Construction Depot`, `Planetary Outpost`, `Planetary Port`, `Settlement`, `Space Construction Depot`, `Surface Settlement` |
| `services` | `{"min_max": {}, "values": {"name": [...]}}`, 43 names | `Apex Interstellar`, `Autodock`, `Bartender`, `Black Market`, `Construction Services`, `Contacts`, `Crew Lounge`, `Dock`, `Fleet Carrier Administration`, `Fleet Carrier Fuel`, `Fleet Carrier Management`, `Fleet Carrier Vendor`, `Flight Controller`, `Frontline Solutions`, `Interstellar Factors Contact`, `Livery`, `Market`, `Material Trader`, `Missions`, `Missions Generated`, `On Dock Mission`, `Outfitting`, `Pioneer Supplies`, `Powerplay`, `Redemption Office`, `Refinery Contact`, `Refuel`, `Repair`, `Restock`, `Search and Rescue`, `Shipyard`, `Shop`, `Social Space`, `Squadron Bank`, `Station Menu`, `Station Operations`, `System Colonisation`, `Technology Broker`, `Tuning`, `UnderworldContact`, `Universal Cartographics`, `Vista Genomics`, `Workshop` |
| `material_trader` | simple, 3 | `Encoded`, `Manufactured`, `Raw` |
| `technology_broker` | simple, 2 | `Guardian`, `Human` |
| `ships` | `{"min_max": {"price": {...}}, "values": {"name": [...], "price": []}}`, 49 names | for example `Sidewinder`, `Cobra MkIII`, `Type-6 Transporter` |
| `modules` | `values: {"class": [...], "name": [...], "price": [], "rating": [...]}`, 153 names | classes `0` to `8` (numbers); ratings `A` to `I` |
| `market` | `{"min_max": {commodity: {buy_price, demand, sell_price, supply}}, "values": [...]}`, 411 commodity names, about 220 KB | for example `Tritium`, `Platinum`, `Agronomic Treatment` |

### Bodies

| Field | Shape | Values |
|---|---|---|
| `materials` | `{"min_max": {name: {max, min, scale}}, "values": [...]}`, 25 names | for example `Iron`, `Polonium` |
| `signals` | same shape, 21 names | `Geological`, `Biological`, `Human`, `Thargoid`, `Guardian`, `Other`, `Planetary Mining Location`, `Major Anomaly`, and ring hotspot names |
| `ring_signals` | same shape, 30 names | for example `Painite`, `Low Temperature Diamonds` |
| `rings` | `{"min_max": {"inner_radius": {...}, "outer_radius": {...}}, "values": [...]}`, 4 values | `Icy`, `Metal Rich`, `Metallic`, `Rocky` |
| `subtype` | simple, 61 values | for example `Ammonia world` |
| `type` | simple, 2 | `Planet`, `Star` |

### Systems

| Field | Shape | Values |
|---|---|---|
| `allegiance` | simple, 7 | `Alliance`, `Empire`, `Federation`, `Guardian`, `Independent`, `Pilots Federation`, `Thargoid` |
| `security` | simple, 6 | `Anarchy`, `High`, `Low`, `Medium`, plus two junk values that are raw game text keys (`$GALAXY_MAP_SECURITY_high_criminal;`, `$GALAXY_MAP_SECURITY_low_criminal;`, one system each) |
| `controlling_power` | simple, 12 | `A. Lavigny-Duval`, `Aisling Duval`, `Archon Delaine`, `Denton Patreus`, `Edmund Mahon`, `Felicia Winters`, `Jerome Archer`, `Li Yong-Rui`, `Nakato Kaine`, `Pranav Antal`, `Yuri Grom`, `Zemina Torval` |
| `power_state` | simple, 4 | `Exploited`, `Fortified`, `Stronghold`, `Unoccupied` |
| `minor_faction_presences` | `values: {"allegiance": [5], "government": [11], "influence": [], "name": [], "state": [21]}` | states: `Blight`, `Boom`, `Bust`, `Civil Liberty`, `Civil Unrest`, `Civil War`, `Drought`, `Election`, `Expansion`, `Famine`, `Infrastructure Failure`, `Investment`, `Lockdown`, `Natural Disaster`, `None`, `Outbreak`, `Pirate Attack`, `Public Holiday`, `Retreat`, `Terrorist Attack`, `War` |
| `government` | simple, 13 | includes both `Prison` and `Prison Colony` |

The faction `name` list is empty, so a faction name cannot be checked this way.

### Spellings that differ from the game

- The ship sold as "Python Mk II" is `Python MkII`. `Python` is a separate ship. Spacing is inconsistent across the list: `Anaconda Mk II` and `Kestrel Mk II` have a space; `Panther Clipper MkII`, `Krait MkII` and `Cobra MkIII` do not. Match a ship name with spaces and case removed.
- `Frame Shift Drive`, `Frame Shift Drive (SCO)`, `Mk II Supercharge Optimised Frame Shift Drive (SCO)`, `Frame Shift Drive Interdictor` and `Frame Shift Wake Scanner` are five separate module names.
- `Platinum` and `Platinum Alloy` are separate commodities.

## 2. Several entries in one filter

| Filter | Two entries in the list | Two values in one entry |
|---|---|---|
| `services` | **AND** | **OR** |
| `modules` | **AND** | not tested |
| `market` | **AND** | does not apply |

Evidence, stations within 50 ly of Sol unless noted:

- **Services.** Interstellar Factors 2922; Black Market 5940; two entries `[{"name":{"value":["Interstellar Factors Contact"]}},{"name":{"value":["Black Market"]}}]` 1127, and all 5 returned rows have both; one entry with both values 7735, and 4 of 5 rows have only one of the two. 2922 + 5940 − 1127 = 7735.
- **Modules** (within 100 ly of Shinrarta Dezhra). 6A Fuel Scoop 4613; 5D Life Support 4475; both entries 2606, and all 3 returned rows sell both.
- **Class and rating inside one module entry must match on the same module.** A station that sells a 6B and a 6D Fuel Scoop and A-rated scoops in other classes is not returned for 6A.
- **Market.** Gold with supply at least 1: 1253; Silver likewise: 1311; both entries 1074, and the returned rows have supply above 0 for both. A station with Gold supply 0 and Silver supply 166 is in the Silver result and not in the combined one.

Different fields always combine as AND (already known; seen again in section 5).

## 3. Landing pads

- **`has_large_pad` is the only reliable pad filter.**
- **A range on `medium_pads` is not a safe way to say "has a medium or large pad".** Two reasons:
  - 8874 stations within 50 ly of Sol have `has_large_pad` true and `medium_pads` exactly 0. The three inspected were Odyssey settlements with pads 1/0/1, 2/0/2 and 2/0/2 (large/medium/small). NOT SETTLED: whether any of the 8874 is not a settlement.
  - 169 of the 2355 stations within 15 ly of Sol have no `large_pads`, `medium_pads` or `small_pads` key at all, and any range filter on those fields drops them. Example: a `Mega ship` with `has_large_pad` true and no pad counts.
- A range on `medium_pads` does narrow results (2355 to 1758 for `[1, 99]`), so it is applied, just not with the meaning one would want.
- `"is_planetary": {"value": false}` works: 1673 of 2355, and every returned row has `is_planetary` false.

This corrects `data-apis.md`, which suggested `medium_pads ≥ 1`.

## 4. System name lookup: `GET /api/search/systems?q=`

| Query | Result |
|---|---|
| `Sol` | `count` 10000, 10 results, `Sol` first, then nine unrelated systems whose names contain "SO-Z" |
| `sol` | the same results |
| `Shinrarta Dezhra` | one result, the system |
| `Shinrata Dezra` (misspelt) | one result: `Shinrarta Dezhra` |
| `Deci` | six results: `Decis`, `Dewi`, `Devi`, `Dech`, `Daha Deti`, `Ling Deti`. `Deciat` is not among them. |
| `Zzzzqqq` | `{"count": 0, "query": "Zzzzqqq", "results": []}`, HTTP 200 |

What this means:

- Matching is case-insensitive.
- It is fuzzy matching on whole words, not prefix matching. It cannot be used for autocomplete.
- A misspelt name returns the near match as its only result. **The first result is not proof of an exact match: compare the name.**
- A response holds at most 10 results; `count` is capped at 10000.
- NOT SETTLED: that an exact match, when one exists, is always among the 10 results. It was first for `Sol`.

## 5. Systems search (reference Sol, within 50 ly, baseline 1239)

- `"minor_faction_presences": [{"state": {"value": ["Boom"]}}]` narrows to 299, and every returned row has a faction whose `state` is `Boom`. NOT SETTLED today: whether it also matches `active_states`; the run on 2026-12-02 remains the only evidence that it matches `state` only.
- `allegiance` `Federation` 740; `security` `High` 265; both together 156, and the returned rows are both.
- `"controlling_power": {"value": ["Jerome Archer"]}` on its own narrows to 551.
- Powerplay fields on a system row: `controlling_power`, `power` (a list), `power_state`, `power_state_control_progress`, `power_state_reinforcement`, `power_state_undermining`.
- Faction records now also carry `pending_states` and `recovering_states` as lists of strings. The earlier check saw none.

## 6. Record sizes

| Search | One record |
|---|---|
| Systems | about 20 to 85 KB for an inhabited system (it embeds the system's bodies and stations); about 1 KB for an empty one |
| Bodies | about 1 to 5 KB |
| Stations | about 1 KB (junk record) and about 4 KB (fleet carrier) up to about 190 KB |

## 7. Bodies and systems filters (second run, 16 more calls, same day)

| Filter | Result |
|---|---|
| Bodies, two entries in `materials` | **AND.** Polonium share at least 1: 24. Tungsten share at least 1: 3787. Both: 7, and the returned rows have both. A body with Polonium and no Tungsten dropped out. |
| Bodies, two entries in `signals` | **AND.** Within 50 ly: Biological 746, Geological 2143, both 43; every returned row has both. |
| Bodies, `gravity` range | Works, and the unit is Earth gravities. `{"comparison":"<=>","value":[0,0.5]}` within 20 ly: 703 of 1315. Earth's own row has `gravity` 0.999. |
| Bodies, `subtype` | Works. `{"value":["Earth-like world"]}` within 100 ly: 919; every returned row has that subtype. |
| Bodies, two types in one `rings` entry | **OR.** Within 30 ly: `["Metal Rich"]` 81; `["Metal Rich","Metallic"]` 87. |
| Systems, `power_state` | Works. `Stronghold` within 50 ly: 130. With `controlling_power` `Jerome Archer` as well: 52. |
| Systems, `population` range | Works. `{"comparison":"<=>","value":[1000000000,100000000000]}` within 50 ly: 77. |
| Systems, two entries in `minor_faction_presences` | **AND, and each entry can be met by a different faction.** Boom 299; Boom and War 26, where one faction is in Boom and another in War. To ask for "any of these states", put several values in one entry, which is OR. |

## 8. Record shapes

Read from the responses saved in both runs. **A value that does not exist is a missing key. It is never `null` and never an empty string.**

### Timestamps

Every timestamp field on every record has the form `2026-12-04T15:08:17Z`: UTC, whole seconds, no fraction.

### Station row

| Key | Type | Notes |
|---|---|---|
| `name`, `type`, `system_name` | string | |
| `market_id` | integer | `id` is the same number as a string |
| `system_id64` | integer | |
| `distance` | number | light years from the reference |
| `distance_to_arrival` | number | light seconds |
| `is_planetary`, `has_large_pad` | boolean | |
| `large_pads`, `medium_pads`, `small_pads` | integer | All three are missing on some rows, for example a `Mega ship` |
| `services` | list of `{"name": "..."}` | |
| `material_trader`, `technology_broker` | string | Missing when the station has none |
| `updated_at` | timestamp | |
| `market_updated_at`, `shipyard_updated_at`, `outfitting_updated_at` | timestamp | Missing when the station has no such data |
| `market` | list | One entry: `{"buy_price":0,"category":"Medicines","commodity":"Advanced Medicines","demand":5230,"sell_price":1727,"supply":0}`. The commodity's name is under `commodity`, although the filter calls it `name`. Some entries add `is_rare`. An entry can have supply 0 and buy price 0. A side the station does not trade reads supply 0 but demand 1: every recorded exporter of a commodity lists it with demand 1, so a sell search needs a minimum demand of 2 to leave exporters out. |
| `ships` | list | One entry: `{"name":"Asp Explorer","price":6661150,"symbol":"Asp"}` |
| `modules` | list | One entry: `{"category":"internal","class":6,"ed_symbol":"Int_FuelScoop_Size6_Class5","name":"Fuel Scoop","price":25887249,"rating":"A"}`. `class` is an integer. About 6% of entries have no `price`. Armour entries add `ship`; weapons add `weapon_mode`. |
| `system_controlling_power`, `system_power_state` | string | Missing without Powerplay; `system_power` is then an empty list |

### Systems row

| Key | Type | Notes |
|---|---|---|
| `name` | string | |
| `id64` | integer | |
| `distance` | number | |
| `allegiance`, `government`, `security`, `primary_economy` | string | Missing on an empty or junk system |
| `population` | integer | |
| `controlling_minor_faction` | string | |
| `minor_faction_presences` | list | One entry: `{"allegiance":"Independent","government":"Cooperative","influence":0.00995,"name":"Aegis Core","state":"None"}`. `influence` is a fraction of 1. `active_states`, `pending_states` and `recovering_states` are lists of strings, present only when not empty. |
| `controlling_power` | string | All six Powerplay keys are missing on a system without Powerplay |
| `power` | list of strings | |
| `power_state` | string | |
| `power_state_control_progress` | number | a fraction, for example 0.488609 |
| `power_state_reinforcement`, `power_state_undermining` | integer | |
| `updated_at` | timestamp | |

A systems row also embeds the system's `bodies` and `stations`, which is why it is large.

### Bodies row

| Key | Type | Notes |
|---|---|---|
| `name`, `type`, `subtype`, `system_name` | string | |
| `id64` | integer | Can exceed 2^53 (Mercury: 36028807496337771) |
| `body_id` | integer | |
| `distance`, `distance_to_arrival` | number | |
| `is_landable` | boolean | Missing on stars |
| `gravity` | number | Earth gravities. Missing on stars. |
| `materials` | list of `{"name":"Carbon","share":10.810926}` | In alphabetical order. Missing on stars and on bodies that cannot be landed on. |
| `signals` | list of `{"count":6,"name":"Planetary Mining Location"}` | Surface signals only |
| `rings` | list | One ring, every key: `{"inner_radius":145100000.0,"mass":212120000000.0,"name":"Barnard's Star 5 A Ring","outer_radius":166790000.0,"signal_count":3,"signals":[{"count":2,"name":"Painite"},{"count":1,"name":"Platinum"}],"signals_updated_at":"2026-11-06T09:04:15Z","type":"Metal Rich"}`. **Ring hotspots sit inside each ring, under `signals`.** There is no `ring_signals` key on a row, although the filter is called `ring_signals`. |
| `updated_at`, `signals_updated_at` | timestamp | `signals_updated_at` is missing on stars |

Stars have `belts` in place of `rings`, with the same keys minus the signal ones.

## 9. Other things seen

- Value lists contain junk: the two raw keys in `security`, and `UnderworldContact` in `services`.
- Counts drift from day to day (stations within 15 ly of Sol: 2371 on 2026-12-02, 2355 today). Tests assert what must be true of any correct answer, never an exact count.
- The junk station "Metallic Base 2" in a system named "Test", 1 ly from Sol, is still the first row of an Interstellar Factors search with no type filter.

## 10. Third and fourth runs: questions from the review of the cycle plans

**Date:** 2026-12-04, about 21:50 to 22:10 UTC. 25 more read-only calls (13, then 12), the same method and User-Agent. Every call returned HTTP 200.

| Question | Result |
|---|---|
| Stations, two entries in `ships` | **AND.** Within 40 ly of Sol: Anaconda 1041, Python 911, both 709, and every returned row sells both. |
| Stations, `outfitting_updated_at` | **Works**, in the same shape as `market_updated_at`. A 5A Frame Shift Drive within 40 ly of Sol: 331 with no window, 92 with a window of the last two days, and every returned row's `outfitting_updated_at` lies inside the window. A row can have `outfitting_updated_at` and no `shipyard_updated_at`. |
| Station type `Settlement` | The Odyssey settlements. 3207 within 30 ly of Sol. They are planetary, have landing pads (some a large one), and offer `Dock`, `Market`, `Missions`, `Refuel`, `Repair` and more. They have markets with small stock: two of the eight cheapest fresh Tritium offers within 100 ly of Sol were settlements, with a supply of 12 and 1. |
| Station type `Surface Settlement` | Four records in the whole galaxy, the nearest 133 ly from Sol, none updated since March 2025. Planetary, with a large pad. Old records under an old type name; they need no rule of their own. |
| Bodies, `ring_signals` with a minimum count above 1 | **The count must be met by one ring.** A body near Sol with two rings holding one Painite hotspot each is returned for a minimum of 1 and is not returned for a minimum of 2, although the minimum-2 result reaches well past it. Of the 100 nearest rows for a minimum of 2, every one has a ring with 2 or more. |
| Market entries with a price of 0 | A station that does not sell a commodity lists it with `buy_price` 0 and `supply` 0 (Platinum at five stations that buy it). With `supply` at least 1, sorted by `market_buy_price` ascending, no row had a buy price of 0: 780 fresh Tritium offers within 100 ly of Sol, the cheapest at 2565 Cr. NOT SETTLED: whether a price range inside a `market` entry (`"buy_price": {"comparison": "<=>", "value": [1, 999999999]}`) filters. It returned the same 780 rows, which fits both "it works and nothing had a price of 0" and "it is ignored". |
| Systems, `allegiance` `Empire` with `security` `High`, within 50 ly of Achenar | 71, and the returned rows are both. |

The scenario calls of `docs/acceptance-questions.md`, sent as the tools will send them (the station type list without `Drake-Class Carrier` and `Settlement`, and the default age limits), each had rows:

| Scenario | Rows |
|---|---|
| M1, Tritium to buy, supply at least 1000, within 50 ly of Sol, 3 days | 196 |
| M2, Platinum to sell, demand at least 500, large pad, within 100 ly of Sol, 3 days | 1151 |
| M3, Agronomic Treatment to buy, supply at least 200, from Lave, 1 day | 1794 |
| P1, Python MkII, from Sol, 30 days | 10000 or more |
| P3, 6A Fuel Scoop and 5D Life Support, large pad, from Sol, 30 days | 10000 or more |
| B1, landable, Polonium at least 1%, within 50 ly of Sol | 4 |
| B2, three or more biological signals, within 100 ly of Sol | 902 |
| Y1, a faction in Boom, within 30 ly of Sol | 119 |
| Y3, controlled by Jerome Archer, within 40 ly of Sol | 355 |

Sizes and times seen in these runs:

- A station record with outfitting is about 90 KB: a page of five was 458 KB. A page of 25 can pass 2 MB.
- A search took between 1 and 9 seconds to answer. The slowest were a bodies search on a material share (8.9 s) and a two-module station search (5.0 s).

## 11. Fifth and sixth runs: checking two review findings

**Date:** 2026-12-05, about 07:00 UTC. Fourteen more read-only calls, made to check two statements in tool descriptions before correcting them.

| Question | Result |
|---|---|
| Does a body search return stars? | Yes. Within 10 ly of Sol with no other filter: 131 bodies, Sol first with `type` `Star`. A search by a star subtype (`M (Red dwarf) Star`, 15 ly) returns 47 stars. A search by ring type within 60 ly returned one star among the first 100 rows, a brown dwarf with two rings. |
| What leaves stars out? | `is_landable`, with either value: three star subtypes within 30 ly give 337 rows alone and 0 with `is_landable` true or false. A star record has no `is_landable`, `gravity`, `materials` or `signals` key. No star of those subtypes within 200 ly of Sol has a biological signal. |
| What is a moon's `type`? | `Planet`. The Moon, Europa and Titan are all `Planet`. |
| Is a system's controlling Power always in its `power` list? | In every row checked: 300 systems within 150 ly of Sol in the Exploited, Fortified or Stronghold state. The `power` lists held 4 to 9 Powers. |

The same points were then checked through the built server, with seven tool calls: stars in an unfiltered `find_bodies` answer and none with `landable` or a material given, and the controlling Power in `powers` in all 25 rows of a `find_systems` answer.

## 12. Seventh and eighth runs: stars as search targets

**Date:** 2026-12-05, about 08:30 to 09:00 UTC. Forty-four read-only calls (five through the built server's `find_bodies`, 39 direct), made before the plan for a star search was written. One call got a 502 from Spansh and was repeated.

### What a body search does with stars today

| Call through the built server | Result |
|---|---|
| `subtypes` `["neutron star"]`, from Sol | 10,000 or more; nearest `18 Camelopardalis C` at 139 ly, 90,134 ls from its arrival point |
| `subtypes` `["black hole"]` | 10,000 or more |
| `subtypes` `["Wolf-Rayet Star"]` | 80 |
| `subtypes` `["white dwarf"]` | Error: unknown name, with 5 of the 11 white dwarf subtypes offered |
| `subtypes` `["K star"]` | Error: unknown name, with three carbon star subtypes offered |
| three brown dwarf subtypes with all four ring types, within 80 ly | 98; a row lists its rings |
| `M (Red dwarf) Star` within 15 ly with `max_gravity_g` 500 | 0: a gravity limit leaves stars out |
| `M (Red dwarf) Star` within 15 ly with `max_arrival_ls` 1 | 32, all at 0 ls |

### Value lists

- `GET /api/bodies/field_values/type`: `Planet`, `Star`.
- `GET /api/bodies/field_values/subtype`: 61 values, 43 of them stars. The star subtypes: `O (Blue-White) Star`; `B`, `A` (`Blue-White`), `F` (`White`) and `G` (`White-Yellow`), each as `X (…) Star` and `X (… super giant) Star`; `K (Yellow-Orange) Star` and `K (Yellow-Orange giant) Star`; `M (Red dwarf) Star`, `M (Red giant) Star`, `M (Red super giant) Star`; `L`, `T` and `Y (Brown dwarf) Star`; `T Tauri Star`; `Herbig Ae/Be Star`; `C Star`, `CJ Star`, `CN Star`, `MS-type Star`, `S-type Star`; `Wolf-Rayet Star` and `Wolf-Rayet C`, `N`, `NC` and `O Star`; `White Dwarf (D) Star` and the same with `DA`, `DAB`, `DAV`, `DAZ`, `DB`, `DBV`, `DBZ`, `DC`, `DCV`, `DQ`; `Neutron Star`; `Black Hole`; `Supermassive Black Hole`. `Water giant` is a planet.
- `spectral_class` has 220 values and `luminosity_class` 25.
- `GET /api/bodies/field_values/is_main_star` answers 500.

### Filters

| Filter | Result |
|---|---|
| `"type": {"value": ["Star"]}`, within 10 ly of Sol | 20, all stars. With `["Planet"]`: 111, all planets. With no type filter: 131. |
| `type` `Star` with a planet subtype, or `Planet` with a star subtype | 0 |
| `"is_main_star": {"value": true}`, within 10 ly | 12, all stars |
| `"is_main_star": {"value": false}`, within 10 ly | 0, although the 20 stars there include stars that are not main stars |
| `type` `Star` with a `rings` filter, within 100 ly | 182; the first ten are all `Y (Brown dwarf) Star` |
| `type` `Star` with a Painite `ring_signals` filter, within 1,000 ly | 1,981. With Platinum, within 300 ly: 686. Brown dwarfs' rings have hotspots. |

`distance_to_arrival` needs the range shape `{"comparison": "<=>", "value": [min, max]}`. Given `min` and `max` keys, as `distance` takes them, Spansh ignored it without an error.

### The main-star flag

Within 60 ly of Sol there are 3,429 stars: 2,091 with `is_main_star` true, 278 with it false, and the rest with it `null`. Of the first 500, 297 were true, 21 false and 182 `null`.

- 2,089 stars are at an arrival distance of 0, and every one of them is a main star.
- Two main stars are not at 0: `Mombaluma B` at 4.3 ls and `LP 673-13 B` at 7.1 ls.
- No star at 0 ls has the flag false.
- No system among the first 500 stars has two main stars, and every one of those systems has one.

So `is_main_star: true` is reliable, and "not a main star" is `false` or `null`.

### Star records

A star record has `is_main_star`, `spectral_class`, `luminosity_class`, `solar_masses`, `solar_radius`, `surface_temperature`, `age`, `belts`, and the keys every body has. It has no `is_landable`, `gravity`, `materials` or `signals`. Examples of `spectral_class` and `luminosity_class`: `G2` and `V` (Sol), `N0` and `VII` (a neutron star), `H0` and `VII` (a black hole), `DA2` and `VII` (a white dwarf), `W5` and `I` (a Wolf-Rayet star), `TTS7` and `VI` (a T Tauri star).

Every one of the 200 stars nearest Sol has a subtype and the `is_main_star` key. Their subtypes: 109 `M (Red dwarf) Star`, 40 brown dwarfs, 25 `K`, 11 `G`, 8 white dwarfs, 4 `F`, 2 `A`, 1 `K` giant.

Counts for one subtype alone, from Sol, with no distance limit: 10,000 or more for `Neutron Star`, `Black Hole`, `White Dwarf (DA) Star`, `T Tauri Star`, `M (Red giant) Star`, `T` and `L (Brown dwarf) Star`, `Herbig Ae/Be Star`, `S-type Star`, `MS-type Star` and `O (Blue-White) Star`; 187 for `C Star`; 80 for `Wolf-Rayet Star`; 1 for `Supermassive Black Hole` (Sagittarius A*). Each call took about a second.

### The calls the star scenarios make

| Call | Rows |
|---|---|
| Neutron stars that are main stars, from Sol | 10,000 or more; nearest `Jackson's Lighthouse` at 174 ly |
| The eleven white dwarf subtypes within 100 ly of Achenar | 14 |
| The fourteen scoopable subtypes, main stars only, within 15 ly of Barnard's Star | 36 |

## 13. Feature requests from play (2026-12-05)

**Why:** `docs/feature-requests.md` proposes search additions. These calls check that Spansh can answer them. 10 read-only calls, 1.5 s apart, same `User-Agent`, all HTTP 200.

| Probe | Result |
|---|---|
| `GET /api/bodies/field_values/volcanism_type` | 22 values, among them `No volcanism`, `Water Geysers`, `Major Silicate Vapour Geysers`, `Minor Rocky Magma`. |
| `GET /api/bodies/field_values/atmosphere` | 78 values, such as `Ammonia`, `Carbon dioxide`, `Hot Argon-rich`. |
| Landable bodies within 30 ly of Sol | 1,973 (baseline). |
| The same with `"volcanism_type": {"value": ["Carbon Dioxide Geysers", "Major Carbon Dioxide Geysers"]}` | 35. Every one of the 10 rows returned has one of the two values. The filter works. |
| The same with `"volcanism_type": {"value": ["No volcanism"]}` | 321, and every row returned has it. Most landable bodies therefore carry no volcanism value at all: 1,973 against 35 and 321. |
| The same with `"atmosphere": {"value": ["Ammonia"]}` | 0. The filter is accepted. Settled in section 14: the filter works, and no landable body near Sol has that value. |
| Stations, `"name": {"value": ["Jameson Memorial"]}` (a list) | 1: `Jameson Memorial` in `Shinrarta Dezhra`. A list is an exact match. |
| Stations, `"name": {"value": "Jameson Memorial"}` (a string) | 989, the nearest of them other stations with `Memorial` in the name. A string is a loose text match. |
| Systems within 25 ly of Sol | 172 (baseline). |
| The same with `"minor_faction_presences": [{"state": {"value": ["None"]}}]` | 158, and each of the 10 rows returned has a faction whose `state` is `None`. `None` is a state Spansh filters on. |

Whether any filter matches a faction's `active_states` is settled in section 14: none found does.

## 14. Search additions: filters, one system, distance (2026-12-05)

**Why:** two cycle plans add filters to the existing tools and a distance tool. These calls settle what the plans state about Spansh. 95 read-only calls in four runs, 1.5 s apart, same `User-Agent`, all HTTP 200. Reference system Sol unless a row says otherwise.

### Value lists

- **`volcanism_type`, 22 values:** `Carbon Dioxide Geysers`, `Major Carbon Dioxide Geysers`, `Major Metallic Magma`, `Major Rocky Magma`, `Major Silicate Vapour Geysers`, `Major Water Geysers`, `Major Water Magma`, `Metallic Magma`, `Minor Ammonia Magma`, `Minor Carbon Dioxide Geysers`, `Minor Metallic Magma`, `Minor Methane Magma`, `Minor Nitrogen Magma`, `Minor Rocky Magma`, `Minor Silicate Vapour Geysers`, `Minor Water Geysers`, `Minor Water Magma`, `No volcanism`, `Rocky Magma`, `Silicate Vapour Geysers`, `Water Geysers`, `Water Magma`.
- **`atmosphere`, 78 values.** Most are a gas with an optional prefix: `Ammonia`, `Thin Ammonia`, `Thick Ammonia`, `Hot thick Ammonia`. The gases seen: `Ammonia`, `Ammonia and Oxygen`, `Ammonia-rich`, `Argon`, `Argon-rich`, `Carbon dioxide`, `Carbon dioxide-rich`, `Helium`, `Metallic vapour`, `Methane`, `Methane-rich`, `Neon`, `Neon-rich`, `Nitrogen`, `Oxygen`, `Silicate vapour`, `Sulphur dioxide`, `Water`, `Water-rich`. The list also holds `No atmosphere`, `Suitable for water-based life`, and two odd values, `Thick No atmosphere` and `Thick Suitable for water-based life`.

### The atmosphere and volcanism filters

Both are group filters: `{"value": [...]}`, any of the values.

| Probe | Result |
|---|---|
| Bodies within 50 ly, `atmosphere` `["Thin Ammonia"]` | 33. All 10 rows returned have that value and are landable planets. |
| The same with `["Ammonia"]` | 1, a planet that cannot be landed on. The 0 of section 13 was a true answer. |
| The same with `["No atmosphere"]` | 10,000 or more. The rows are planets, landable and not, and a star. |
| Landable, `atmosphere` `["Thin Ammonia", "Thin Carbon dioxide"]` | 127; the rows hold both values. Two values in one filter are OR. |
| Bodies within 30 ly: no filter, and `atmosphere` holding all 78 values | 3,743 both times. **Every body has an atmosphere value.** |
| Stars within 30 ly: all, and with `atmosphere` `["No atmosphere"]` | 482 both times. **Every star's atmosphere is `No atmosphere`.** |
| M red dwarfs within 30 ly: alone; with `["No atmosphere"]`; with the other 77 values | 248; 248; 0. An atmosphere filter leaves stars out unless it names `No atmosphere`. |
| M red dwarfs within 30 ly with `volcanism_type` holding all 22 values | 0. **A volcanism filter always leaves stars out.** |
| Landable bodies within 30 ly: all; with any of the 22 volcanism values; with any value but `No volcanism` | 1,973; 859; 538. |
| Planets and moons within 30 ly: all; with any of the 22 values | 3,261; 1,604. **About half of all bodies carry no volcanism value**, so a volcanism search finds only bodies whose volcanism was recorded. |
| Landable, the three water geyser values, `No atmosphere`, within 100 ly | 5,091. The nearest rows are moons of Saturn, with `volcanism_type` `Major Water Geysers` and `Water Geysers`. |
| Landable bodies within 200 ly: with `No atmosphere`; with any of the 21 values that start `Thin` or `Hot thin`; with any of the other 56 values | 10,000 or more; 10,000 or more; 0. **A body that can be landed on has no atmosphere or a thin one.** |

A body row holds `atmosphere` and, when it has one, `volcanism_type`, each a string. A row whose volcanism was not recorded has no `volcanism_type` key.

### Keeping a search inside one system

| Probe | Result |
|---|---|
| Stations, `"system_name": {"value": ["Sol"]}` | 67, every row in Sol, each at distance 0.0. From Achenar with `["Achenar"]`: 24, all in Achenar. |
| Bodies, the same filter | 40 in Sol; 15 in Achenar. Every row is in the system, at distance 0.0. |
| Stars (`type` `["Star"]`) with `system_name` `["Achenar"]` | 1: Achenar's one star. |
| Systems, `"name": {"value": ["Sol"]}` | 1: Sol, at distance 0.0. The same for Achenar. |
| Stations, `system_name` `["sol"]` | 0. **The match is exact and case-sensitive.** |
| Stations, `system_name` `["Sol"]`, measured from Achenar | 67, each at 139.45 ly. The filter does not depend on the reference system. |
| Stations, `system_name` `["Sol"]` with `distance` up to 10 | 67. The two filters combine. |
| Any of the three searches with `"distance": {"min": 0, "max": 0}` | 10,000 or more. **A distance limit of 0 is ignored**; it is not a way to say "this system". |
| Stations, `distance` up to 0.001 | 67, all in Sol. It works for stations, but a system search from Sol also returns a junk system named `Test` at distance 0, so a distance limit is not exact. |
| Stations, `"system_id64": {"value": [10477373803]}` | 67, all in Sol. A filter by id works too. |
| Stations in Sol of nine ordinary types | 17. The other 50 are fleet carriers and settlements. |

### Station names

| Probe | Result |
|---|---|
| Stations, `"name": {"value": ["Jameson Memorial"]}` | 1 (as in section 13). |
| `["jameson memorial"]`, `["JAMESON MEMORIAL"]`, `["Jameson"]` | 0 each. **The filter is exact and case-sensitive.** |
| `["Jameson Memorial", "Abraham Lincoln"]` | 2: one of each. Two values are OR. |
| `name` `["Jameson Memorial"]` with `system_name` `["Shinrarta Dezhra"]` | 1. With `system_name` `["Sol"]`: 0. |

**A lookup for station names exists:** `GET /api/stations/field_values/name?q=<text>`. Without `q` it returns an empty list.

- The answer is `{"min_max": [...], "values": [...]}`. `values` is a list of at most 20 names, best first. `min_max` holds one record for each: `{"market_id": 128666762, "name": "Jameson Memorial", "system_id64": 3932277478106, "system_x": 55.71875, "system_y": 17.59375, "system_z": 27.15625}`.
- It ignores case: `jameson memorial` and `the jet's hole` return `Jameson Memorial` and `The Jet's Hole` first.
- It matches whole words loosely, like the system lookup: `Jameson Memorail` returns 17 names with `Jameson Base` first and `Jameson Memorial` second; `jamesonmemorial` and `zzzqqqx` return none.
- A name can come twice, once for each station that has it: `Hamilton Station` and `Daedalus` each came twice.
- Fleet carriers and settlements are in it: `K7Q` returned 20 carrier callsigns.
- For each of the eight real names tried, the exact name was the first result. NOT SETTLED: that it always is among the 20.

`GET /api/search?q=` also finds stations by name, but its answer for one name was 1.27 MB. `GET /api/search/stations?q=` is a 404.

### Faction states

| Probe | Result |
|---|---|
| Systems within 40 ly, 12 rows read: 63 factions | 35 have `active_states`, and for all 35 the main `state` is one of them. No faction whose main state is `None` has active states. |
| One system by name, with `state` holding the main state of one of its factions | 1. |
| The same system, with `state` holding a state that one faction has only among its `active_states` | 0. **The `state` filter matches the main state only.** This settles the point section 5 left open. |
| The same system, an entry `{"active_states": {"value": [...]}}`, once with a state a faction has and once with a state no faction has | 1 both times: the entry is ignored. The same for `{"active_states": [...]}` and `{"active_states": {"value": "..."}}`. |

**No filter found matches a faction's secondary states.** The value list of `minor_faction_presences` (section 1) names no such part either.

### Distance between two systems

The system lookup (section 4) gives each system's coordinates in light years:

| System | x | y | z |
|---|---|---|---|
| Sol | 0 | 0 | 0 |
| Achenar | 67.5 | −119.46875 | 24.84375 |
| Colonia | −9530.5 | −910.28125 | 19808.125 |
| Sagittarius A* | 25.21875 | −20.90625 | 25899.96875 |
| Barnard's Star | −3.03125 | 1.375 | 4.9375 |

Every coordinate seen is a multiple of 1/32 ly.

| Pair | From the coordinates | Spansh's own `distance` |
|---|---|---|
| Sol to Achenar | 139.449791 | 139.449790751456 |
| Sol to Colonia | 22000.474045 | 22000.4740453411 |
| Achenar to Colonia | 22002.845394 | 22002.8453938748 |
| Sol to Sagittarius A* | 25899.989465 | 25899.9894653959 |

Spansh's own figure came from a system search measured from the first system, filtered by the second's name. The straight-line distance worked out from two lookups is the distance Spansh reports.

## 15. Station names in several spellings (2026-12-05)

**Why:** `find_stations` resolves `station_name` through the name lookup and then searches for one exact spelling. If two stations had names that differ only in capitals, spaces or punctuation, a name typed in neither spelling would search for one of them and miss the other. The review of cycle 9 raised this; nothing was known about the real data.

**How:** 40 read-only calls, for 20 common station names typed in lower case. Two calls for each: the name lookup, and a station search over the whole galaxy with the name filter holding four spellings (title case, upper case, lower case, first letter only in capitals).

| Finding | Label |
|---|---|
| 15 of the 20 names exist as station names; 59 stations carry them, up to 10 with one name. | VERIFIED |
| **No name had a second spelling.** In every case all the stations of a name are spelled alike, and none of the other three capitalisations found a station. | VERIFIED for these 20 names |
| Among the roughly 400 names the lookup returned for the 20 queries, no two names were equal when case, spaces and punctuation are ignored but spelled differently. | VERIFIED |
| For all 15 names that exist, the lookup's 20 names included the exact name, once for each station that has it: the lookup's count and the search's count were equal every time. For the 5 that do not exist, the lookup returned no name equal to the query. | VERIFIED |

**What this means.** The gap is in the code and was not found in the data. It cannot be ruled out: players name their own stations. This also adds 15 more cases to the eight of section 14 in which the lookup returned the exact name; that it always does is still NOT SETTLED.
