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

## 16. Factions, rare goods, Powers, markets, rings and conflict progress (2026-12-11)

**Why:** requests 9, P3, P4, P7 and P8 of `docs/feature-requests.md` each start with a Spansh probe. Two read-only passes were made on 2026-12-11, 131 calls in all, with public names only. The two reports follow as 16A and 16B, as they were written. Inside each, a reference to "section N" with no letter means a section of that report, written here as A.N or B.N; a reference to `spansh-probes.md` means sections 1 to 15 above.

### 16A. Spansh: factions in the searches, and rare goods

**Date:** 2026-12-11. First attempt 22:03 to 22:08 UTC (27 calls; it was cut off before it wrote anything, and its answers were read from disk for this file). Second attempt 22:17 to 22:25 UTC (34 calls).
**Calls:** 61 in all, every one read-only: GETs and the POST search endpoints of `https://spansh.co.uk`, at least 2.7 s between request starts, `User-Agent: mcp-research/0.1`, no personal data, well-known public systems and the names Spansh returned for them. 59 answered HTTP 200. One request shape answered 500, both times it was sent (section 2, shape A5). No 429. Nothing was saved, and no `/search/save` endpoint was called.
**Why:** requests 9 and P4 of `docs/feature-requests.md` each start with "a Spansh probe first".
**Raw answers:** kept in a scratch folder of the planning session, outside the repository, and not committed. Everything a plan needs is written out below. The number before a probe is its number in that session's logs.

Everything below was seen in an answer unless marked NOT SETTLED. As in `docs/research/verification/spansh-probes.md`, a filter was judged by the rows it returned against a baseline, never by its HTTP status, because Spansh answers 200 to a filter it does not understand.

#### A.1. A faction's name in the systems search

Reference system Sol, sorted by distance, no other filter unless shown.

| # | `filters` | Result |
|---|---|---|
| 05 | `{"minor_faction_presences": [{"name": {"value": ["Mother Gaia"]}}]}` | `count` 1846. All 20 rows returned list `Mother Gaia` among their `minor_faction_presences`; it controls only the first of them, Sol. |
| 07 | the same with `["mother gaia"]` | `count` 0. **The match is exact and case-sensitive.** |
| 21 | `{"name": {"value": ["Sol", "Alpha Centauri"]}}` (the baseline of the next three rows) | 2 rows. `Mother Gaia` is in Sol and not in Alpha Centauri; `Hutton Orbital Truckers Co-Operative` is in Alpha Centauri and not in Sol. |
| 28 | the baseline with `"minor_faction_presences": [{"name": {"value": ["Hutton Orbital Truckers Co-Operative"]}}]` | 1 row: Alpha Centauri. **A system without the faction is dropped.** |
| 29 | the baseline with `[{"name": {"value": ["Mother Gaia", "Hutton Orbital Truckers Co-Operative"]}}]` | 2 rows: both. **Two names in one entry are OR.** |
| 10 | `{"minor_faction_presences": [{"name": {"value": ["Mother Gaia"]}}, {"name": {"value": ["Sol Workers' Party"]}}]}` | `count` 47; all 5 rows returned list both. **Two entries are AND**, as section 7 of `spansh-probes.md` found for states. |
| 09 | `{"name": {"value": ["Sol"]}, "minor_faction_presences": [{"name": {"value": ["Mother Gaia"]}, "state": {"value": ["None"]}}]}` | 1: Sol. In Sol, `Mother Gaia`'s `state` is `None`. |
| 08 | the same with `"state": {"value": ["Expansion"]}` | 0, although two other factions of Sol are in `Expansion`. **A name and a state in one entry must be met by the same faction.** |
| 06 | `{"minor_faction_presences": [{"name": "Mother Gaia"}]}` (a bare string in place of `{"value": [...]}`) | `count` 1846, and the same first three rows as 05. |
| 54 | the baseline with `[{"name": "mother gaia"}]` | `count` 0. The bare string is case-sensitive too. |
| 11 | `{"controlling_minor_faction": {"value": ["Mother Gaia"]}}` | `count` 434; all 10 rows returned have `controlling_minor_faction` `Mother Gaia`. |

`GET /api/systems/searchable_fields` (14) lists `minor_faction_presences` as a combined field with the subfields `name` (a group, the primary one, with an autocomplete), `allegiance`, `government`, `influence` (numeric) and `state`; and `controlling_minor_faction` and `controlling_minor_faction_state` as group fields of their own.

A row of such a search is a whole system row, so it holds the named faction's own entry (its `influence`, `state` and state lists, section 3) and `controlling_minor_faction`.

##### Finding the exact name

`GET /api/systems/field_values/minor_faction_presences` gives an empty `name` list (`spansh-probes.md`, section 1). With `/name` and a query it is a lookup: `GET /api/systems/field_values/minor_faction_presences/name?q=<text>`. The answer is `{"min_max": {}, "values": {"allegiance": [], "government": [], "influence": [], "name": [...], "state": []}}`: names only, no id and no system.

| # | `q` | Names returned | Where the exact name is |
|---|---|---|---|
| 16 | `mother gaia` | 2: `Mother Gaia`, `Independent Fleet of Mothership` | first |
| 57 | `Mother Gaya` (misspelt) | the same 2 | `Mother Gaia` first; no name equals the query |
| 55 | `Federal Congress` | 519; the first is `Federal Liberal Command` | 4th |
| 56 | `the dark wheel` | 630; the first is `The Dukes of Mikunn` | `The Dark Wheel`, 4th |
| 19, 20 | `sol workers party`; `Sol Workers' Party` | the same 1000 both times; the first is `HIP 27948 Empire Party` | `Sol Workers' Party`, 24th |
| 58 | `zzzqqqx` | 0 | |

- It ignores case and punctuation, and matches loosely: every one of the 519 names for `Federal Congress` holds `federal` or `congress` (one is `Congressus Tenebris`), and only one holds both.
- **A name that holds any word of the query is returned, the exact name is not first, and the list is cut at 1000.** 862 of the 1000 names for `sol workers party` hold `party`.
- For the four real names tried, the exact name was in the list.
- `GET /api/systems/field_values/autocomplete_controlling_minor_faction?q=sol workers party` (17) answers `{"min_max": null, "values": [...]}` with the same 1000 names in the same order, as a plain list. The stations search has its own: `GET /api/stations/field_values/autocomplete_controlling_minor_faction?q=lave radio` (18) answers `{"min_max": null, "values": ["Lave Radio Network"]}`.

**What this settles:** the systems search takes a faction's name. The shape is `"minor_faction_presences": [{"name": {"value": ["<exact name>"]}}]`; the name must be spelled as Spansh has it, capitals included; several names in the one entry mean any of them; a `state` in the same entry is that faction's own main state. A lookup turns a typed name into Spansh's spellings, loosely.

#### A.2. Requiring that a faction is absent

##### Systems search

Baseline (21, 2 rows): `{"name": {"value": ["Sol", "Alpha Centauri"]}}`. `Mother Gaia` is present in Sol alone and controls it, so a working exclusion returns **Alpha Centauri alone**.

| # | Added to the baseline | HTTP | Rows | Verdict |
|---|---|---|---|---|
| 22 (A1) | `"minor_faction_presences": [{"name": {"value": ["Mother Gaia"], "comparison": "<>"}}]` | 200 | Sol | Accepted, the extra key ignored: still "present" |
| 23 (A2) | `… [{"name": {"value": ["Mother Gaia"], "comparison": "!="}}]` | 200 | Sol | The same |
| 24 (A3) | `… [{"name": {"value": ["Mother Gaia"], "exclude": true}}]` | 200 | Sol | The same |
| 25 (A4) | `… [{"name": {"value": ["Mother Gaia"]}, "exclude": true}]` | 200 | Sol | The same |
| 26, 27 (A5) | `… [{"name": {"not": ["Mother Gaia"]}}]` | 500 | none | **Refused.** Sent twice by the first attempt; not sent again |
| 30 (B1) | `"minor_faction_presences": {"not": [{"name": {"value": ["Mother Gaia"]}}]}` (an object in place of the list) | 200 | Sol, Alpha Centauri | Accepted, the whole filter ignored |
| 31 (B2) | `"not": {"minor_faction_presences": [{"name": {"value": ["Mother Gaia"]}}]}` (a key of `filters`) | 200 | Sol, Alpha Centauri | Accepted, ignored |
| 32 (B3) | `"minor_faction_presences": [{"name": {"value": ["!Mother Gaia"]}}]` | 200 | none (`count` 0) | Read as a faction's literal name |
| 33 (B4) | `"controlling_minor_faction": {"value": ["Mother Gaia"], "comparison": "<>"}` | 200 | Sol | Accepted, the extra key ignored: still "controlled by" |
| 34 (B5) | `"exclude": {"minor_faction_presences": [{"name": {"value": ["Mother Gaia"]}}]}` beside `filters`, at the top of the request body | 200 | Sol, Alpha Centauri | Accepted, ignored |

**No shape excluded.** Ten were tried: nine were accepted with HTTP 200 and none of them worked, and one was refused with 500. Five of the nine are worse than a filter that is ignored: Spansh drops the key it does not know and applies the rest, so the answer is the systems where the faction **is** present, or that it controls.

**The site's own search interface has no way to say "not".** Its script (13, `/assets/elite-dangerous-gui-4362aeb4cb6684bba0c5aad77f53f779.js`, 1.27 MB) builds every search filter in one place (`createStandardFilters` and the functions it calls): a group is `{"value": [...]}`, a number or time range is `{"comparison": "<=>", "value": [a, b]}`, a boolean is `{"value": true}` or `{}`, a combined field is a list of entries made of those, and the `market` field has a builder of its own. The only comparisons the script writes or reads are `<=>`, `>=` and `<=`. The texts `must_not`, `negat`, `invert`, `"<>"` and `"!="` occur nowhere in it, and `exclu` occurs only in the route planner (`exclude_secondary`) and the engineering page (`excludedRegions`).

##### Stations search

Baseline (35): `{"system_name": {"value": ["Sol", "Alpha Centauri"]}}`, `count` 189. Sol's system row embeds 67 stations, 22 of them controlled by `Mother Gaia`; Alpha Centauri's embeds 122.

| # | Added to the baseline | Result |
|---|---|---|
| 36 | `"controlling_minor_faction": {"value": ["Mother Gaia"]}` | `count` 22; the 3 rows returned are in Sol with `controlling_minor_faction` `Mother Gaia`. **The filter works.** |
| 37 | `"minor_faction_presences": [{"name": {"value": ["Hutton Orbital Truckers Co-Operative"]}}]` | `count` 189, the baseline. **Ignored: the stations search has no filter on the factions present in the station's system.** |
| 38 | `"controlling_minor_faction": {"value": ["Mother Gaia"], "comparison": "<>"}` | `count` 22: the extra key ignored, still "controlled by". No exclusion. |

`GET /api/stations/searchable_fields` (15) agrees: it lists `controlling_minor_faction` (a group, with the autocomplete of section 1), `controlling_minor_faction_state` (a group) and `controlling_minor_faction_influence` (numeric), and no field for the factions present.

##### Seen on the way: the systems search can filter on a system's stations

`GET /api/systems/searchable_fields` lists a combined field `stations` with the subfields `name`, `type`, `controlling_minor_faction` (with an autocomplete of its own), `controlling_minor_faction_state`, `services`, `distance_to_arrival`, the three pad counts and `market_id`.

| # | Systems within 15 ly of Sol | Result |
|---|---|---|
| 39 | `{"distance": {"min": 0, "max": 15}}` | `count` 51. |
| 40 | the same with `"stations": [{"services": {"value": ["Interstellar Factors Contact"]}}]` | `count` 16. Each of the 5 rows returned embeds at least one station whose `services` hold that name (1, 8, 1, 2 and 4 of them). The nearest row is a junk system named `Test`, 1.0 ly from Sol, with no faction. |
| 60 | the same with `"stations": [{"services": {"value": ["Interstellar Factors Contact"]}, "type": {"value": [ten types, neither "Settlement" nor "Drake-Class Carrier"]}}]` | `count` 10. `Barnard's Star` and `Luhman 16` are gone: in 40 each had that service at settlements only, and stations of other types without it. Each of the 3 rows returned has one station that meets both. **Two conditions in one `stations` entry must be met by the same station.** |

Each row of such a search carries the system's whole `minor_faction_presences` list, and each embedded station its `name`, `type`, `services`, `distance_to_arrival`, pad counts, `market_id` and `controlling_minor_faction`. An embedded station has no time of its own and no `is_planetary`.

**What this settles:** Spansh has no filter that requires a faction to be absent, in either search, in any shape tried or in its own interface. The stations search can filter on the station's controlling faction and cannot filter on the factions present in its system. One systems search can ask for the systems that have a station with a given service and of given types, and each of its rows holds every faction of the system.

#### A.3. What the records hold of factions

##### A faction entry of a system row

Read from the 34 distinct system rows the first attempt saved (127 faction entries).

| Key | Type | In how many of 127 | Notes |
|---|---|---|---|
| `name`, `allegiance`, `government`, `state` | string | 127 | `state` is the main state, `None` in 96 |
| `influence` | number | 127 | a fraction of 1; the influences of each of the 34 systems sum to 1.0 |
| `active_states` | list of strings | 29 | the main `state` is one of them in all 29 |
| `pending_states` | list of strings | 17 | |
| `recovering_states` | list of strings | 12 | |

- **Each of the three lists is left out when it would be empty.** No entry has an empty list, a `null` or any other shape. A faction with none of them has the five keys alone: `{"allegiance": "Independent", "government": "Cooperative", "influence": 0.00996, "name": "Aegis Core", "state": "None"}` (Sol).
- An entry of a list is a bare state name, spelled as in the `state` value list: `{…, "name": "Mother Gaia", "pending_states": ["Expansion"], "state": "None"}` (Sol); `{…, "name": "Mother Gaia", "pending_states": ["Expansion"], "recovering_states": ["Infrastructure Failure"], "state": "None"}` (Lai). **In a search row no entry carries a trend, a day count or a time.**
- Values seen: pending `Expansion` (17); recovering `Expansion` (9), `Infrastructure Failure` (2), `Terrorist Attack` (1). One faction has both lists. No pending or recovering list held more than one state; one `active_states` list held two.
- The searchable subfields of `minor_faction_presences` are `name`, `allegiance`, `government`, `influence` and `state`. None is for the active, pending or recovering states, which agrees with section 14 of `spansh-probes.md`: they can be read, not searched.

##### The system row around it

- `controlling_minor_faction` and `controlling_minor_faction_state` (strings; `None`, `Expansion` and `Election` seen for the state) are on all 34 rows. In all 34 the controlling faction is among the presences and is the one with the highest influence.
- **`updated_at` is the only time on a system row.** A walk over every key of the 34 rows at every depth, the embedded `bodies` and `stations` included, finds no other key with `updat`, `time`, `date` or `stamp` in its name.
- An embedded station of a system row has `controlling_minor_faction` and, on some (16 of Sol's 67), `controlling_minor_faction_state`.
- **A station's controlling faction need not be a faction of the system's list.** Among Sol's 67 embedded stations one is controlled by `Colonel Bris Dekker`, which is not among Sol's six presences. In Alpha Centauri 109 of 122 have `FleetCarrier`, one has the name of a Power (`Aisling Duval`), and two have no such key.

##### Two more record endpoints, which the site's script calls

| # | Request | Answer |
|---|---|---|
| 41 | `GET /api/system/5367098395528` (`Alrai Sector JB-O a6-0`, a system with one station), at 22:18 | `{"record": {...}}`: the keys of a search row without `distance` and `id`, faction entries of the same shape, and `updated_at`, `2026-12-11T21:44:10Z`, as its only time. |
| 42 | `GET /api/dump/5367098395528`, at 22:18 | `{"system": {...}}` in another format, with camel-case keys: `date` `2026-12-11T21:44:10Z`, and **`"timestamps": {"factions": "2026-12-11T21:44:05Z", "powerState": "2026-12-11T21:44:05Z", "powers": "2026-12-11T21:44:05Z"}`**. 98 KB for a system of one station, because a station comes with its whole market, outfitting and shipyard. |
| 43 | `GET /api/dump/40545027902328` (`Alrai Sector XJ-R a4-2`) | `date` `2026-11-29T01:48:51Z`; `timestamps` with the same three keys, each `2026-11-29T01:48:44Z`. 2.7 KB: its one station has no market. |

In the dump format:

- A faction is `{"allegiance", "government", "influence", "name", "state"}` with, when not empty, `"activeStates": [{"state": "Retreat"}]`, `"pendingStates": [{"state": "Expansion", "trend": 0.0}]` and `"recoveringStates": [{"state": "Expansion", "trend": 0.0}]`. **Pending and recovering entries carry a `trend`**, 0.0 on all four seen; an active entry has the state alone. The lists are left out when empty, as in a search row.
- `controllingFaction` is an object: the faction's `name`, `allegiance` and `government` and its state lists, without its influence.
- A station has `controllingFaction` (a name), `controllingFactionState`, `government`, and its own `updateTime`; its `market`, `outfitting` and `shipyard` each have an `updateTime` too. A body has `updateTime` and `"timestamps": {"distanceToArrival": …}`.
- **A station's faction state is as old as the station's own record.** In 43 the station `Blackout Hq` (`updateTime` `2026-10-26T16:39:39Z`) has `controllingFactionState` `War`, while its faction, `German Pilot Lounge`, has `state` `None` in the system's list of `2026-11-29`.

**The search answers can be behind these two endpoints.** For the system of 41 the systems search returned the record of `2026-12-09T22:42:13Z`, with `Mother Gaia` in `"recovering_states": ["Expansion"]`, at 22:04 (05), at 22:23 (53) and at 22:25 (61), the last of them 40 minutes after the date of the record that 41 and 42 returned at 22:18, which has `Mother Gaia` in `"pending_states": ["Expansion"]`. Section 4 has a second case, a station's market.

##### A row of the stations search

Read from the 21 distinct station rows of both attempts (13 stations, 8 fleet carriers).

| Key | Type | On how many of 21 | Notes |
|---|---|---|---|
| `controlling_minor_faction` | string | 20 | `FleetCarrier` on seven of the eight carriers, missing on the eighth |
| `controlling_minor_faction_influence` | number | 13 | a fraction of 1, and the faction's influence in the system's own record: 0.296813 on four stations of Sol that `Mother Gaia` controls, the figure of Sol's system row. Missing on every carrier. |
| `controlling_minor_faction_state` | string | 9 | **Left out when it would be `None`.** It is the station record's own value: in one answer (36) two stations of Sol controlled by `Mother Gaia` have `Expansion` and a third has no such key, while Sol's system row gives that faction `state` `None` with `Expansion` pending. |
| `government` | string | 21 | `Private Ownership` on carriers |
| `allegiance` | string | 9 | Missing on carriers and on the four stations whose controlling faction is `Independent` in its system's row (`Lave Station`, `Hutton Orbital` and two more). |
| `state` | string | 7 | the station's own state (`UnderRepairs`, `DamagedHuman`, `UnderAttack`), not a faction's |

**A station row has no list of the factions present in its system**, and no other faction key. It carries the system's Powerplay (`system_controlling_power`, `system_power`, `system_power_state`), not its factions. `GET /api/station/128106744` (44) answers `{"record": {...}}` with the same faction keys.

**What this settles:** in a search row, pending and recovering states are `pending_states` and `recovering_states`, lists of bare state names, each left out when empty, exactly as `active_states`. A system row has no time for its faction data but `updated_at`. `GET /api/dump/<id64>` has one, `timestamps.factions`, which in both systems looked at was 5 and 7 seconds before the record's own date. A station row names its controlling faction, with that faction's influence and, when not `None`, a state as old as the station's record, and nothing of the other factions.

#### A.4. Rare goods in the market data

##### What the server sends today

`find_commodity_markets` builds (`internal/spansh/filters.go`, `tradesAtLeast`; `spansh.go`, `marketFilters`): `"market": [{"name": "<commodity>", "supply": {"comparison": "<=>", "value": [min, 999999999]}}]` to buy, or the same with `"demand"` to sell, together with a `market_updated_at` range and the `type` filter, which by default leaves fleet carriers and settlements out. The least supply is 1 and the least demand 2 by default (`search.DefaultMinSupply`, `DefaultMinDemand`), and the market may be 3 days old by default (`DefaultMarketMaxAgeDays`). It reads five keys of a market row: `commodity`, `buy_price`, `sell_price`, `supply`, `demand` (`marketRow` in `decode.go`). The commodity must be a name of `GET /api/stations/field_values/market`.

##### The commodity value list (03)

`{"min_max": {<commodity>: {"buy_price": {max, min, scale}, "demand": {…}, "sell_price": {…}, "supply": {…}}}, "values": [411 names]}`.

- **Rare goods are on it.** All 128 commodities that the Lave Station row marks rare are among the 411 names, `Lavian Brandy`, `Aepyornis Egg`, `Onionhead`, `Eranin Pearl Whisky`, `Leathery Eggs`, `Azure Milk`, `The Hutton Mug` and `Centauri Mega Gin` among them. So the server's name check already passes a rare good.
- **Nothing in it marks a commodity as rare.** Every entry has the same four ranges and no other key.

##### The market rows of a station

| | `Lave Station` (04) | `Daedalus`, Sol (02) |
|---|---|---|
| market rows | 368 | 355 |
| keys on every row | `buy_price`, `category`, `commodity`, `demand`, `sell_price`, `supply` | the same |
| rows with `is_rare` | 128, each `true` | 120, each `true` |
| rows with `is_home_station` | 1 | 0 |

- **A rare good's row has `"is_rare": true`.** The key is left out on every other row; it is never `false`.
- **The station a rare good comes from has `"is_home_station": true` on that row:** `{"buy_price": 3500, "category": "Legal Drugs", "commodity": "Lavian Brandy", "demand": 1, "is_home_station": true, "is_rare": true, "sell_price": 3500, "supply": 24}`. Every row with `is_home_station` also has `is_rare`.
- **A large station lists some 120 to 140 rare goods it has none of.** Eleven of the 21 station rows read have 355 to 388 market rows, 120 to 142 of them rare. Every one of their 1,382 rare rows that is not a home row has supply 0 and demand 0, with a `buy_price` and a `sell_price` above 0: Daedalus lists `Lavian Brandy` as `{"buy_price": 2830, …, "demand": 0, "is_rare": true, "sell_price": 2801, "supply": 0}`. NOT SETTLED: what those two prices are.
- A fleet carrier's row for a rare good has `is_rare` too, with the carrier's own supply or demand.
- **No row has a key for an allocation**, a stock bracket or any limit on what one player may buy: not in a search row, not in `GET /api/station/<market_id>` (44, the same keys), and not in the dump format (42, where a commodity is `buyPrice`, `category`, `commodityId`, `demand`, `name`, `sellPrice`, `supply`, `symbol`; that station is no rare good's home). The only quantity of a home row is `supply`. The text `allocat` occurs nowhere in the site's script.

##### Searching on the two marks

`GET /api/stations/searchable_fields` (15) lists a combined field **`marketplace`** (`"path": "market"`, `"ranges_by": "commodity"`) with the subfields `commodity` (a group, the primary one), `supply`, `buy_price`, `demand`, `sell_price` (numeric), `is_home_station` and `is_rare` (boolean). The field the server uses, `market`, is listed beside it as `"type": "special"`.

| # | Stations search | Result |
|---|---|---|
| 46 | the server's shape, no other filter: `"market": [{"name": "Lavian Brandy", "supply": {"comparison": "<=>", "value": [1, 999999999]}}]`, from Lave | `count` 69. The first row is `Lave Station` (supply 24, 3,500 cr). The next four are fleet carriers 50 to 68 ly away, with supplies of 10 to 50 at 10,365 to 800,005 cr and markets dated from 2025-11-27 to 2026-12-06. |
| 52 | `"marketplace": [{"commodity": {"value": ["Lavian Brandy"]}, "supply": {"comparison": "<=>", "value": [1, 999999999]}}]`, from Lave | `count` 69, the same first row. In this use `marketplace` and `market` say the same. |
| 47 | the server's shape to sell: `"market": [{"name": "Lavian Brandy", "demand": {"comparison": "<=>", "value": [2, 999999999]}}]`, from Lave | `count` 37. The 3 rows returned are fleet carriers (demand 5 to 28). |
| 51 | the same with a `type` filter of the 13 types that are neither `Drake-Class Carrier` nor `Settlement` | `count` 0. **No station but a fleet carrier or a settlement lists a demand of 2 or more for this rare good.** |
| 48 | `"marketplace": [{"commodity": {"value": ["Lavian Brandy"]}, "is_home_station": {"value": true}}]`, from Sol | `count` 1: `Lave Station`. |
| 45 | `{"distance": {"min": 0, "max": 30}}`, from Lave | `count` 3740 (the baseline of the next row). |
| 49 | the same with `"marketplace": [{"is_rare": {"value": true}, "is_home_station": {"value": true}}]` | `count` 7, and every row has a home row: `Lave Station` (Lavian Brandy, supply 24), `Shifnalport` in Diso (Diso Ma Corn, 45), `George Lucas` in Leesti (Azure Milk, 21, and Leestian Evil Juice, 42), `Ridley Scott` in Zaonce (Leathery Eggs, 5), `Guest Installation` in Uszaa (Uszaian Tree Grub, 21), `Sharon Lee Free Market` in Orrere (Orrerian Vicious Brew, 32), `Baird Gateway` in Arque (Shan's Charis Orchid, 48). The answer is 624 KB: each row is the station's whole record. |
| 50 | `"marketplace": [{"is_home_station": {"value": true}}]`, no distance, from Sol | `count` 113 in the whole galaxy. The nearest is `Hutton Orbital`, with two home rows, `Centauri Mega Gin` and `The Hutton Mug`, each with supply 0, demand 1 and `buy_price` 0. |

- On each of the eight home rows with supply above 0, `demand` is 1 and `buy_price` equals `sell_price`. The two with supply 0 have `buy_price` 0.
- `Lave Station`'s home row was read at two market times, `21:28:32Z` (04) and `22:01:07Z` (44): supply 24 and 3,500 cr both times.
- The second case of the search answers being behind: at 22:19 the stations search (46, 48) still gave `Lave Station`'s `market_updated_at` as `21:28:32Z`, seconds after `GET /api/station/128106744` (44) gave `22:01:07Z`, and so did 49 and 52 at 22:20.

**What this settles:** Spansh's market data holds rare goods, by the names on the commodity list. A market row marks a rare good with `is_rare` and the station it comes from with `is_home_station`, and the `marketplace` filter searches on both, so "the rare goods that come from stations near a system" is one stations search. Today's `market` filter already finds the home station of a named rare good, as the nearest row with supply. To sell, it finds nothing among the types the server searches by default: the 37 stations with a demand of 2 or more for the good probed are fleet carriers or settlements, and the three read were carriers. **Spansh holds no allocation limit**: the only quantity is `supply`.

#### A: What stays unknown

1. **Faction names.** That the name lookup always returns the exact name among its 1000: it did for four real names, 1st, 4th, 4th and 24th. Whether two factions exist whose names differ only in capitals or punctuation. No list of all faction names was found, so a typed name cannot be checked against one as the other vocabularies are.
2. **Exclusion.** Only that none was found: ten shapes for the systems search, one for the stations search, and the site's own script. The server side of the API is not public, so a shape nobody thought of cannot be ruled out.
3. **What dropping rows by faction costs.** A systems search returns each system's whole faction list, so the caller can drop rows; how many rows and pages that takes for a real question was not measured. A row is large: 53 to 395 KB for the answers of 3 to 7 inhabited systems here.
4. **`timestamps.factions`.** Seen in two dump records, both times a few seconds before the record's `date`. Whether it can be much older than `date`, as it would be if another kind of report refreshed the record alone, was not seen. A search row does not carry it, so reading it is one more request for each system, of 3 KB to 100 KB and more.
5. **How far the search answers lag.** At least 40 minutes for one system and at least 19 for one station's market; the upper bound and the cause were not found.
6. **`trend`.** 0.0 on all four pending and recovering entries seen; what another value means is not known.
7. **What `supply` on a home row means.** Whether it is the stock left for the player who reported it, the most one player may buy, or something else. Supplies of 0, 0, 5, 21, 21, 24, 32, 42, 45 and 48 were seen on the ten home rows read. Spansh has no other figure.
8. **The two prices on a rare row with supply 0 and demand 0**, at a station that is not the good's home.
9. **Whether every rare good has a home row.** 113 stations have at least one; 142 distinct goods were marked rare over the eleven large stations read. The goods with a home row were not counted, since that takes all 113 station records.
10. **A home station's market in the dump format** was not read: the smallest of the seven home systems near Lave has 43 stations, so its dump is well over a megabyte. The dump's commodity keys were read on one ordinary station.
11. **`is_rare` or `is_home_station` as `false`.** Not tried. The keys are absent, not `false`, on an ordinary row, and section 12 of `spansh-probes.md` found that a boolean filter on `false` does not match an absent key.
12. **Whether a settlement lists a demand for a rare good.** Probe 51 left settlements out together with carriers; the three rows of 47 were carriers.

### 16B. Spansh: Powers in the systems search, unoccupied systems, markets, rings and conflict progress

**Date:** 2026-12-11, 22:03 to 22:27 UTC, a Friday. By the project's own rule (`gamedata.PowerplayCycleStart`) the weekly Powerplay cycle had turned over on Thursday 2026-12-10 at 07:00 UTC.
**Why:** feature requests P3, P7 and P8 (`docs/feature-requests.md`) ask for searches by a system's Powers, by a station with a market, by rings and by conflict progress. These calls settle what Spansh can answer, before the plans are written.
**Method:** 70 read-only calls to `https://spansh.co.uk/api/...` in two attempts (14, then 56): 7 GETs of value lists and field lists, 63 POST searches. At least 2.7 s between request starts, `User-Agent: mcp-research/0.1`, no personal data, only well-known public systems, Spansh's own Power names and system names Spansh itself returned. 67 calls answered HTTP 200. Two answered 500 (the value list of `power_conflict_progress`, asked twice in the first attempt: that field has no value list) and one answered 400 (a filter shape, section 1). No 429. Every search was compared with an unfiltered baseline and its rows inspected, because Spansh silently ignores a filter it does not know.
**Raw answers:** kept in a scratch folder of the planning session, outside the repository, and not committed. Everything a plan needs is written out below. The number before a probe is its number in that session's logs.

Everything below was seen in a response unless marked NOT SETTLED. Counts drift from day to day. All searches have the envelope the server already sends: `{"filters": {...}, "sort": [{"distance": {"direction": "asc"}}], "size": n, "page": 0, "reference_system": "..."}`.

#### B.0. The field lists of the systems search (calls 15, 16, 58)

`GET /api/systems/searchable_fields` answers `{"fields": [...]}`, 44 entries. The ones that matter here:

| Field | Type |
|---|---|
| `power`, `controlling_power`, `power_state` | `group` |
| `power_state_control_progress` | `numeric`, `real` |
| `power_state_reinforcement`, `power_state_undermining` | `numeric`, `integer` |
| `stations` | `combined`, `multiple`; subfields `name` (string), `type` (group), `controlling_minor_faction` (group, autocomplete), `controlling_minor_faction_state` (group), `services` (group, `multiple`), `distance_to_arrival`, `small_pads`, `medium_pads`, `large_pads` (numeric integer), `market_id` (keyword, hidden) |
| `bodies` | `combined`, `multiple`; subfields `type` (group), `subtype` (group), `distance_to_arrival` (numeric integer) |
| `landmarks` | `combined`, path `bodies.landmarks`; subfields `type`, `subtype` (group), `count`, `value` (numeric integer) |
| `updated_at` | `timestamp` |
| `body_count`, `nearest_populated_distance`, `population`, `x`, `y`, `z`, `distance` | numeric |

The rest: `allegiance`, `controlling_minor_faction`, `controlling_minor_faction_state`, `estimated_mapping_value`, `estimated_scan_value`, `government`, `id64`, `is_being_colonised`, `is_colonised`, `known_permit`, `landmark_value`, `minor_faction_presences`, `name`, `needs_permit`, `primary_economy`, `region`, `secondary_economy`, `security`, `state`, `synthesis_recipes` and seven `thargoid_war_*` fields.

**Not in the list:** `power_conflict_progress`, and anything named for a ring.

`GET /api/systems/sortable_fields` answers the same shape, 38 entries: the searchable fields without `id64`, the four booleans and `thargoid_war_success_reached`. Among them `power` (string), `controlling_power`, `power_state`, `power_state_control_progress` (real), `power_state_reinforcement`, `power_state_undermining` (integer), `stations`, `bodies`, `landmarks` (combined), `updated_at`, `distance`. **Not in the list:** `power_conflict_progress`.

`GET /api/systems/field_values/stations` answers the combined shape of `spansh-probes.md` section 1: `values.type`, 15 names, the same 15 as the stations search's `type`; `values.services`, 43 names, `Market` among them, spelled as the stations search's `services`; `values.controlling_minor_faction_state`, 20 states; empty lists for the other subfields; and `min_max` for `distance_to_arrival` (0 to 15649756), `large_pads` (0 to 16), `medium_pads` (0 to 18) and `small_pads` (0 to 17).

#### B.1. A filter on a system's whole list of Powers

**Yes: `"power": {"value": ["<Power>", ...]}`**, the same group shape as `controlling_power`. It matches the row's `power` list and nothing else. Two values in one filter mean **either**. No shape was found that means **both**.

`GET /api/systems/field_values/power` (call 1): a simple list of 12 values with a count each, the same 12 names as `controlling_power`: `A. Lavigny-Duval` 11797, `Aisling Duval` 16452, `Archon Delaine` 5766, `Denton Patreus` 4649, `Edmund Mahon` 10760, `Felicia Winters` 7262, `Jerome Archer` 7448, `Li Yong-Rui` 14316, `Nakato Kaine` 8752, `Pranav Antal` 11038, `Yuri Grom` 11556, `Zemina Torval` 8691.

All within 50 ly of Sol (`"distance": {"min": 0, "max": 50}`, `"reference_system": "Sol"`), nearest first (calls 7 to 14, 19, 22):

| Filters besides the distance | `count` | Rows |
|---|---|---|
| none (baseline) | 1239 | |
| `"power": {"value": ["Jerome Archer"]}` | 1201 | all 10 rows list him; `Alpha Centauri`, `Luhman 16` and `WISE 0855-0714` are controlled by `Aisling Duval`, `Sirius` by `Li Yong-Rui` |
| `"controlling_power": {"value": ["Jerome Archer"]}` | 546 | |
| `"power_state": {"value": ["Unoccupied"]}` | 174 | |
| `"power": {"value": ["Jerome Archer"]}, "power_state": {"value": ["Unoccupied"]}` | 170 | all 10 rows are unoccupied and list him; nearest `LHS 3558` at 26.10 ly, then `41 G. Arae` at 28.70 ly |
| `"power": {"value": ["Nakato Kaine"]}` | 251 | first row `WISE 1506+7027`, 10.52 ly |
| `"power": {"value": ["Li Yong-Rui"]}` | 892 | |
| `"power": {"value": ["Nakato Kaine", "Li Yong-Rui"]}` | 1063 | first row Sol, which lists `Li Yong-Rui` and not `Nakato Kaine` |
| `"power": {"value": ["Nobody At All"]}` | 0 | HTTP 200, `"results": []` |
| `"power": [{"value": ["Nakato Kaine"]}, {"value": ["Li Yong-Rui"]}]` | **HTTP 400** | `{"error":"Invalid request"}`. Refused; not sent again. |

- **Either, not both:** 1063 is more than either Power alone. By the three counts, 251 + 892 − 1063 = 80 systems list both.
- An unknown name gives 0 rows: the filter is applied, not ignored, and a name must be Spansh's own spelling.
- `power` combines as AND with `power_state` (170) and with the `stations` filter of section 3 (167).
- Every row carries its whole `power` list, in one fixed order in all 413 rows seen: the ten older Powers by name, then `Nakato Kaine`, then `Jerome Archer`.

**The controlling Power is not always in the list.** Of 199 controlled systems seen, 197 list their controlling Power and two do not: `ICZ DL-X b1-1` (Fortified, `controlling_power` `Zemina Torval`, `power` `["A. Lavigny-Duval", "Aisling Duval", "Denton Patreus"]`, updated 2026-12-11T00:16:42Z) and `Esien Ming` (Fortified, `Edmund Mahon`, `power` `["Felicia Winters", "Nakato Kaine"]`, updated 2026-11-27). A search with `"name": {"value": ["ICZ DL-X b1-1"]}, "power": {"value": ["Zemina Torval"]}` returns 0 (call 70). So a `power` search for X can miss a system X controls; `controlling_power` finds it. `spansh-probes.md` section 11 found the controlling Power in the list in all 300 rows it checked; these two are the first seen without.

**What this settles:** "unoccupied systems where Power X is present, nearest first" is one request with today's envelope. "X or Y" is one request. "Both X and Y" has no request shape found.

**Not settled:** whether some other shape means "both" (only the list of entries was tried, the shape that means AND for `services`); why two controlled rows lack their controller; sorting on `power` (listed as a sortable string; not tried).

#### B.2. What an unoccupied system's list of Powers holds

**Only some Powers, never all 12 and never none; and in this data they are exactly the Powers with a fortified system within 20 ly or a stronghold within 30 ly.**

##### How many

214 distinct unoccupied systems were seen (the 30 nearest to each of Sol, Achenar and Lave, calls 4 to 6; 100 near Sol last updated in one time window, call 59; 11 around one fortified system, call 65; and others). Every one has `power`, with 1 to 9 names:

| Powers listed | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 |
|---|---|---|---|---|---|---|---|---|---|
| Systems | 10 | 40 | 55 | 54 | 31 | 11 | 9 | 2 | 2 |

By region, for the 30 nearest: Sol 2 to 9 Powers (most often 4, 5 or 7), Achenar 1 to 4, Lave 1 to 4. No unoccupied row has `controlling_power` or any `power_state_*` key. The five unoccupied systems farthest from Sol (`"sort": [{"distance": {"direction": "desc"}}]`, call 57) are 539 to 551 ly away and each lists one Power, `Nakato Kaine`: by that sort, no system farther out has the state `Unoccupied`.

##### Do they look like the Powers in reach

"dF" below is the distance from a system to the nearest Fortified system of a Power, "dS" to its nearest Stronghold. The filters used: `"power_state": {"value": ["Fortified"]}` or `["Stronghold"]`, with a `distance` limit, and for one Power `"controlling_power": {"value": ["<Power>"]}`, measured from the example system as `reference_system`.

**A complete check of one region (calls 6, 17, 23, 46 to 49).** Every Fortified system within 50 ly of Lave (63) and every Stronghold within 60 ly (59) was fetched, with coordinates, so that for any system within 30 ly of Lave every Fortified within 20 ly and every Stronghold within 30 ly is known. Six Powers control them: `Edmund Mahon`, `Nakato Kaine`, `Felicia Winters`, `Aisling Duval`, `Yuri Grom`, `A. Lavigny-Duval`. Distances were worked out from the rows' `x`, `y`, `z`.

| Systems within 30 ly of Lave | Pairs of a system and a Power | Listed | Not listed | Pairs the rule "dF ≤ 20 or dS ≤ 30" gets wrong |
|---|---|---|---|---|
| 31 unoccupied | 372 | 74 | 298 | **0** |
| 38 Fortified or Stronghold, for the 11 Powers other than the controlling one | 418 | 64 | 354 | **0** |

- Unoccupied: all 74 listed pairs have a Stronghold of the Power within 30 ly; 57 of them also a Fortified within 20 ly; 17 rest on a Stronghold alone, at 9.58 to 29.84 ly (`Crucis Sector HC-U b3-5` lists `Felicia Winters`: dS 29.84, dF 26.31).
- The nearest misses, not listed: dS 30.22 (`Hydrae Sector SD-T b3-4` and `Edmund Mahon`, dF 25.27), 30.38, 30.46, 30.62; dF 20.001 (`Hydrae Sector JC-V b2-2` and `Felicia Winters`, whose Fortified `Hydrae Sector JC-V b2-1` is 20.001 ly away by the coordinates, dS 44.58).
- Controlled systems: the same rule gives the Powers a Fortified or Stronghold system lists besides its controlling Power. Listed up to dS 29.80 (`Diso` and `Felicia Winters`); not listed from dS 30.20 (`CD-34 9020` and `Felicia Winters`) and from dF 21.36.
- No listed pair in the region rests on a Fortified system alone, so this region shows the 30 ly of a Stronghold from both sides and the 20 ly of a Fortified only from above.

**Single examples elsewhere (calls 38 to 45, 50 to 55, 60 to 69).** Each distance is Spansh's own `distance` from the example.

| Unoccupied system | Power | Listed | dF | dS |
|---|---|---|---|---|
| `Ceti Sector CQ-Y d98` | `Pranav Antal` | yes | **19.41** (`ICZ BQ-Y d95`) | 35.17 (`Ininohima`) |
| `L 293-94` (32.64 ly from Achenar) | `Pranav Antal` | yes | 16.98 (`ICZ EB-X c1-24`) | 34.32 (`Ininohima`) |
| `LHS 1036` | `Pranav Antal` | yes | 14.85 (`ICZ BQ-Y d95`) | 38.89 (`Kenna`) |
| `LHS 3558` (26.10 ly from Sol) | `Nakato Kaine` | yes | 36.39 (`CE Bootis`) | 20.75 (`Caer Bran`) |
| `L 32-9` (29.40 ly from Sol, lists 9 Powers) | `Felicia Winters` | yes | 31.56 (`LHS 2037`) | 22.61 (`Carnoeck`) |
| `L 32-9` | `Archon Delaine`, `Pranav Antal`, `Nakato Kaine`, the three it does not list | no | nearest of any of the three 48.78 | nearest of any of the three 59.00 |
| `Crucis Sector JX-T b3-4` (24.64 ly from Lave, lists 4) | `Aisling Duval` | yes | 19.86 (`Bidiono`) | 28.88 (`Kherthaje`) |
| `ICZ DQ-Y c15` (22.34 ly from Achenar, lists `A. Lavigny-Duval` alone) | `Zemina Torval` | no | **20.84** (`ICZ DL-X b1-1`) | 37.70 (`HR 1064`) |
| `ICZ DQ-Y c15` | `Aisling Duval` | no | 29.56 (`Epsilon Hydri`) | 33.52 (`Agartha`) |
| `ICZ DQ-Y c15` | `Denton Patreus` | no | none within 30 | 38.40 (`CF 464`) |
| `ICZ CW-V b2-1` | `Pranav Antal` | no | at most 20.04 (`ICZ EB-X c1-24`) | not asked |

The first row is a listing that rests on a Fortified system alone, at 19.41 ly: the nearest Fortified and the nearest Stronghold of that Power were each asked for, nearest first. Around another of his Fortified systems, `ICZ EB-X c1-24`, the 11 unoccupied systems 17 to 22 ly away (call 65) list `Pranav Antal` at 17.22, 18.39, 18.91, 18.94 and 19.48 ly and not at 20.04, 20.58, 20.82 and 21.39 ly; the two that list him from farther, at 20.63 and 21.56 ly, are 19.41 and 17.76 ly from his Fortified system `ICZ BQ-Y d95`. (The systems at 18.94 and 19.48 ly are also within 16 ly of `ICZ BQ-Y d95`, and his other Fortified systems, 12 to 14 within 60 ly, were not fetched, so only the first row of the table is a proven case of a Fortified alone.)

**What this settles:** the list is "the Powers in reach" in every case checked, and the reach that fits is 20 ly from a Fortified system and 30 ly from a Stronghold: Fortified, listed at 19.41 ly and not at 20.001 ly; Stronghold, listed at 29.84 ly and not at 30.20 ly. These are the figures P8 gave. An Exploited system was never needed to explain a listing. The same holds for the Powers a controlled system lists besides its own. So for an unoccupied system the row already carries the list that a join by distance (a Fortified within 20 ly, a Stronghold within 30 ly) gives in this data.

**How far the evidence goes, and what is NOT SETTLED:**

- It is a fit to Spansh's data on one day, not a rule read from a source. One region was checked completely (around Lave, 790 pairs, six Powers); the rest is the single examples of the table, near Sol and Achenar. No region where eight or nine Powers meet was checked completely.
- Whether the boundary is exactly 20 and 30, and whether it is inclusive: no decisive case was seen between 19.41 and 20.001 ly, or between 29.84 and 30.20 ly.
- Each record has its own `updated_at`, from 2026-09-13 to 2026-12-11 in these rows, and Powerplay states change weekly; a stale record on either side could break the fit. None did here.
- Whether the game lets a Power act in an unoccupied system it is listed in is game mechanics; the data says only who is listed.
- Whether an inhabited system outside every Power's reach has the state `Unoccupied` with an empty list, or no Powerplay keys at all: no such row was looked for directly. None of the 214 unoccupied rows has an empty list.

#### B.3. A station with a market in the systems search

**Yes, in one request.** The systems search has a `stations` filter: a list of entries, each holding station subfields in the group shape.

```json
"stations": [{"type": {"value": ["Outpost"]}, "services": {"value": ["Market"]}}]
```

Evidence, all with `"power_state": {"value": ["Unoccupied"]}`, size 30, compared with the unfiltered pages of calls 4 and 6:

| Call | Reference | `stations` filter | Result |
|---|---|---|---|
| 17 | Lave | `[{"services": {"value": ["Market"]}}]` | The unfiltered 30 without `Hydrae Sector OI-T b3-2`, whose one station, an `Outpost`, has no `Market` service. Every returned row has a station with `Market`. |
| 18 | Sol | `[{"type": {"value": ["Outpost"]}, "services": {"value": ["Market"]}}]` | The unfiltered 30 without `Core Sys Sector YU-P a5-1`, which has an `Outpost` with no market and two `Drake-Class Carrier`s with one. Every returned row has an `Outpost` with `Market`. **Subfields in one entry must be met by the same station.** |
| 20 | Sol | `[{"type": {"value": ["Outpost"]}}, {"services": {"value": ["Market"]}}]` | The unfiltered 30, `Core Sys Sector YU-P a5-1` among them. |
| 23 | Lave | the same two entries | The unfiltered 30 without `Hydrae Sector OI-T b3-2` (no market) and `Hydrae Sector PI-T b3-0` (a carrier and an `Orbis Starport`, no `Outpost`). **Two entries are AND, and each can be met by a different station.** |
| 21 | Sol, within 50 ly, with `"power": {"value": ["Jerome Archer"]}` | `[{"type": {"value": ["Asteroid base", "Coriolis Starport", "Dodec Starport", "Ocellus Starport", "Orbis Starport", "Outpost", "Planetary Outpost", "Planetary Port"]}, "services": {"value": ["Market"]}}]` | 167 of the 170 of section 1. All 10 rows are unoccupied, list `Jerome Archer`, and have a station of a listed type with `Market`. |

What a row's embedded station holds (382 stations of the 90 unoccupied systems of calls 4 to 6): `name`, `market_id`, `distance_to_arrival`, `has_large_pad` on every one; `type` on 346 (36 have none); `services`, a list of plain strings, on 362; `large_pads`, `medium_pads`, `small_pads` on 344; `has_market` on 331, `has_outfitting` on 47, `has_shipyard` on 30, each `true` when present and otherwise a missing key; `controlling_minor_faction` on 372 and `controlling_minor_faction_state` on 138. In all 382, `has_market` is true exactly when `services` holds `Market`. A station entry holds no market contents, no update time and no Powerplay key.

**Fleet carriers count as stations with a market.** Stations with `Market`, by type, of the 382: `Drake-Class Carrier` 50 of 50, `Settlement` 115 of 127, `Outpost` 97 of 103, `Space Construction Depot` 35 of 35, `Planetary Outpost` 13 of 19, no `type` 9 of 36, `Coriolis Starport` 7 of 7, `Planetary Port` 2 of 2, `Planetary Construction Depot` 2 of 2, `Orbis Starport` 1 of 1. To leave carriers out, `type` goes in the same entry as `services`, as in call 21.

**What this settles:** one request can ask for "unoccupied, Power X present, with a station of these types that has a market", and the row shows which stations.

**Not settled:** whether two values in one `services` entry mean either (they do in the stations search, and in `type` here: call 21 names eight types, and each of its rows has a market station of one of them, an `Outpost` in all 10); the numeric subfields (`large_pads` and the like) and `name` were not tried; `has_market` is not a subfield, only `services`.

#### B.4. Rings in a system record, and a ring filter in the systems search

**No to both.**

- **The bodies embedded in a system record hold no rings.** Sol's record (call 7) embeds 40 bodies with only these keys: `distance_to_arrival`, `estimated_mapping_value`, `estimated_scan_value`, `id`, `id64`, `is_main_star`, `name`, `subtype`, `type`, and on some `landmark_value`, `landmarks` (a list of `{count, subtype, type, value}`) and `terraforming_state`. Saturn's entry is `{"distance_to_arrival": 4709.388981, "estimated_mapping_value": 17276, "estimated_scan_value": 3986, "id": 468374371723905387, "id64": 468374371723905387, "is_main_star": null, "name": "Saturn", "subtype": "Class I gas giant", "terraforming_state": "Not terraformable", "type": "Planet"}`. The 446 bodies embedded in the 90 unoccupied systems of calls 4 to 6 have the same keys and no `rings` or `belts`.
- The same body on the bodies search has them: `"system_name": {"value": ["Sol"]}` with a `rings` filter of all four types returns Jupiter, Saturn, Uranus and Neptune (call 35), Saturn with `"rings": [{"inner_radius": 74500000.0, "mass": 58071.0, "name": "D Ring", "outer_radius": 140180000.0, "type": "Icy"}]`.
- **The systems search has no ring filter.** `searchable_fields` names none (section 0), and two guessed shapes are silently ignored, within 50 ly of Sol (baseline 1239): `"rings": [{"type": ["Icy"]}]` gives 1239 (call 24), and `"bodies": [{"rings": [{"type": ["Icy"]}]}]` gives 1239 (call 25).
- What the systems search can say of bodies: `"bodies": [{"subtype": {"value": ["Class I gas giant"]}}]` gives 386 of 1239; Sol's row has four such bodies and Alpha Centauri's two (call 26). The entry's other subfields are `type` and `distance_to_arrival`.

**The nearest thing is the bodies search**, which filters by ring type and by two of the system's Powerplay fields. `GET /api/bodies/searchable_fields` (call 34, 61 fields) has `rings` (`special`, subtype `ring`), `ring_signals`, `reserve_level`, `system_power_state`, `system_controlling_power`, `system_name`, `system_id64`, `system_region` and `system_x`, `system_y`, `system_z`. It has **no `system_power`**.

| Bodies search, within 50 ly of Sol | `count` |
|---|---|
| `"rings": [{"type": ["Icy"]}]` (call 36) | 1085 |
| the same with `"system_power_state": {"value": ["Unoccupied"]}` (call 37) | 7: three bodies of `Lopu Maris` (32.11 ly) and four of `LP 525-39` (37.95 ly), each with an icy ring |
| the same with `"system_power": {"value": ["Nakato Kaine"]}` added (call 56) | 7, the same rows, though `Lopu Maris` does not list that Power: **ignored** |

- A body row carries `system_power_state` and, for a controlled system, `system_controlling_power`; it carries no list of Powers.
- `"system_name": {"value": ["Sol", "Lopu Maris", "LP 525-39"]}` with a `rings` filter returns the ringed bodies of all three systems, 11 rows (call 64): several names in one filter are either, so one bodies request can cover the systems of a page.
- A body row gives the body's `distance_to_arrival` and each ring's `name`, `type`, `inner_radius`, `outer_radius`, `mass`, and its hotspots when it has any (`spansh-probes.md`, section 8).

**What this settles:** "systems with an icy ring" cannot be asked of the systems search, and a system row cannot show rings. "Ringed bodies in unoccupied systems", or in systems a named Power controls, is one bodies request. "Ringed bodies in systems where Power X is present" is not one request: it takes a systems search by `power` and then a bodies search by `system_name`.

**Not settled:** how many names one `system_name` filter takes (three were tried); `system_id64` with several ids on the bodies search (not tried; one id works on the stations search, `spansh-probes.md` section 14).

#### B.5. `power_conflict_progress`, and the progress of a controlled system

##### On unoccupied systems

- **It is there** on every one of the 214 unoccupied systems seen and on none of the 199 controlled ones: a list of `{"power": "Jerome Archer", "progress": 0.654908}`, one entry for each Power of `power`, in the same order, in all 214. Keys: `power` and `progress`, nothing else. Example, `LHS 3558`, 26.10 ly from Sol: `[{"power": "Aisling Duval", "progress": 0.121433}, {"power": "Edmund Mahon", "progress": 0.004475}, {"power": "Yuri Grom", "progress": 0.031458}, {"power": "Nakato Kaine", "progress": 0.024208}, {"power": "Jerome Archer", "progress": 0.654908}]`.
- **The values are fractions, not percentages or merits, and 1 is not a cap.** 789 entries: 0.0 to 1.096875, at most six decimals, none negative; 135 are exactly 0.0; the median is 0.0056. The highest entry of a system is 0.3 or more in 27 of 214 systems, 0.5 or more in 10, and 1 or more in one: `LP 415-26`, 55.21 ly from Sol, `[{"power": "Li Yong-Rui", "progress": 1.096875}, {"power": "Jerome Archer", "progress": 0.009042}]`, last updated 2026-12-09T18:18:43Z, in the cycle before the turn-over. The entries of one system do not sum to 1 (0.0 to 1.11).
- A Power can be listed with a progress of 0.0: `Wolf 1478` lists seven Powers, all at 0.0.
- **It cannot be filtered on or sorted on.** It is in neither field list (section 0), and its value list answers 500 (calls 2 and 3). A sort `[{"power_conflict_progress": {"direction": "desc"}}]` on the 174 unoccupied systems within 50 ly of Sol returns rows in no order of progress or of distance (call 27: highest entries 0.0, 0.152, 0.033, 0.237, 0.257, 0.465, ...). A filter `"power_conflict_progress": [{"power": {"value": ["Jerome Archer"]}, "progress": {"comparison": "<=>", "value": [0.5, 100]}}]` is ignored: 174, the baseline, and the nearest rows unchanged (call 28).
- What does filter: `updated_at`, as a range of times in the shape the server uses for `market_updated_at`. `"power_state": {"value": ["Unoccupied"]}, "updated_at": {"comparison": "<=>", "value": ["2026-12-09T12:00:00Z", "2026-12-10T06:59:59Z"]}` gives 2364, and all 100 rows returned were updated inside the window (call 59).

##### On controlled systems

Every one of the 199 controlled systems seen (12 Exploited, 92 Fortified, 95 Stronghold) has exactly these Powerplay keys: `controlling_power`, `power`, `power_state`, `power_state_control_progress`, `power_state_reinforcement`, `power_state_undermining`. **No key names a threshold**, and none gives a Power's share of the undermining.

| Key | Type | Range seen | Filter and sort |
|---|---|---|---|
| `power_state_control_progress` | number | −0.0362 to 1.464287 over the whole galaxy (calls 29, 30, sorted both ways) | A range filter works: `{"comparison": "<=>", "value": [0.9, 1000]}` within 50 ly of Sol gives 2, `Luyten 205-128` at 0.999557 and `LP 932-12` at 0.952838 (call 33). The sort works. |
| `power_state_reinforcement` | integer | 0 to 926707 (call 31, sorted descending: `Laksak`) | The sort works. A range filter was not tried; the field is listed as numeric. |
| `power_state_undermining` | integer | 0 to 635477 (call 32, sorted descending: `Laksak`) | The same. |

- **Control progress is a fraction that goes below 0 and above 1.** The five lowest in the galaxy: −0.0362084862626944 (`Orrere`, Exploited, reinforcement 8666, undermining 21703), −0.0205834862626944, −0.00691148626356153, −7.54862630856223e-05, 0.000443. The five highest: 1.464287 (`42 Ursae Majoris`, Exploited, reinforcement 513223, undermining 0), 1.384615 (`Laksak`, Fortified, 926707 and 635477), 1.283375, 1.208375, 1.174306. A negative value comes with up to 15 decimals; the others have at most six.
- By state, in the rows seen: Exploited −0.036 to 1.464, Fortified 0.030 to 1.385, Stronghold 0.048 to 1.083; the medians are 0.32, 0.25 and 0.27. The Exploited rows are mostly the galaxy's extremes, so this is no fair sample of them.

**What this settles:** the conflict progress is in every unoccupied row, as a fraction of something that 1 completes, and reading it is the only way to use it: "contested" or "near the threshold" cannot be asked of Spansh, only worked out from the rows of a page. For controlled systems the three figures are there, can be sorted on, and control progress can be filtered on.

**Not settled:** what 1 stands for and what the game does when a Power passes it (one row above 1 was seen, from before the turn-over); any threshold in merits; the unit of reinforcement and undermining (integers up to 926707; no key says merits); what a control progress below 0 or above 1 means; whether a range filter on reinforcement or undermining works.

#### B.6. Other things seen

- A page of 50 controlled systems was 1.4 to 2.0 MB; a controlled system's record is 3 to 130 KB (median 28 KB), an unoccupied one's 2 to 52 KB (median 3.8 KB). `Laksak` embeds 212 stations.
- A search answered in 0.7 to 2.4 s.
- A filter shape Spansh does not take can answer 400 `{"error":"Invalid request"}` (the list of entries for `power`), not only be ignored or answer 500.
- Every search answer carries a `search_reference` id, as before.

#### B.7. What stays unknown

1. A request shape for "both Powers present" (section 1).
2. Why two controlled systems lack their controlling Power in `power`, and how common that is beyond 2 of 199.
3. Whether the 20 ly and 30 ly reach holds where many Powers meet, and at the exact boundary (section 2). It is a fit to one day's data, complete for one region.
4. Whether a system outside every Power's reach can be `Unoccupied` with an empty list.
5. What a conflict progress of 1 means, and any threshold, unit or rule behind the progress figures (section 5). Spansh gives the numbers and no key that explains them.
6. The untried parts of the `stations` filter: several values in `services`, the pad counts, `name` (section 3).
7. How many system names one bodies request can filter on (section 4).
