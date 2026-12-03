# Elite Dangerous data sources for an Inara-style lookup MCP server

**Research date:** 2026-12-02
**Scope:** public APIs and datasets that can back Inara-style filtered searches (stations/services, bodies/materials, ships/modules, commodities, system info, routes and static reference data). Inara itself is out of scope: its API is write-oriented and inara.cz blocks automated access. Inara was not contacted.

> **Correction, 2026-12-02 (after owner review).** This report originally said Spansh has no API documentation. That is wrong. Spansh publishes official OpenAPI 3.1 docs at <https://docs.spansh.co.uk/> (version 3.3.0) and an MIT-licensed schemas repo at <https://github.com/spansh/elite_dangerous_schemas> (last pushed 2026-10-26). Both VERIFIED by reading them.
>
> - **Documented:** four GET lookups — `/dump/{id64}`, `/system/{id64}`, `/body/{id64}`, `/station/{marketId}` — plus `model.openapi.json`, which specifies the record shapes (systems, bodies, stations) that the search endpoints also return.
> - **Acknowledged but not documented:** the docs name `/api/systems/search`, `/api/bodies/search` and `/api/stations/search` as the source of those record formats, but do not describe their request/filter grammar. The filter grammar in this report is still reconstructed from the website's JavaScript.
> - **Usage policy:** still none found. The docs site, `api.openapi.json` and the repo README contain no terms, rate limits or User-Agent requirement. The Patreon page says the API is used by many third-party tools. Not checked: the Frontier forum thread for the site, Patreon posts, and the EDCD Discord (which the README links and where the author can be asked).
>
> Where the text below says "Docs: none" or "undocumented", read it with this correction.

> **Spot-check, 2026-12-02.** 51 claims were re-checked with live calls and primary sources: 39 confirmed, 3 wrong, 7 partly wrong, 2 could not be checked. The Spansh core holds: all three search endpoints are synchronous JSON, every filter family the owner needs works and really narrows results, and the four worked examples still run. The full table, 14 request bodies that ran successfully (future test fixtures), and notes on how `pilotso11/ed-mcp` calls Spansh are in `docs/research/verification/data-apis.md`. The non-confirmed items are corrected in place below and marked "(corrected 2026-12-02)".
>
> What a client must handle, which this report did not state:
>
> - **Ids above 2^53.** Body ids exceed 2^53 (for example `180145163803298155`). Decode ids into `uint64`, never `float64`.
> - **Spansh validates almost nothing, in five different ways** (section 4.1, pitfall). The dangerous one: a numeric range filter without `"comparison":"<=>"` silently becomes an exact-value match.
> - **Unknown reference system returns HTTP 400 `{"error":"Invalid request"}`.** Resolve names first with `GET /api/search/systems?q=`.
> - **`count` is capped at 10,000.**
> - **Stale data is the norm.** Without a `*_updated_at` filter, top hits include 2020 carrier prices and 2021 shipyard lists. Junk records exist (a station in a system named "Test" 1 ly from Sol).
> - **Empty results:** `count: 0` came with `"results":[]` today; ed-mcp saw the `results` key missing in October. Handle both.
> - **Naming:** `/api/dump/{id64}` is camelCase, everything else snake_case. Ship names are spelled inconsistently (`Python MkII` works, `Python Mk II` returns nothing); `model.openapi.json` and `field_values/ships` list the valid values.
> - **Do not infer tech-broker type from the station economy** (section 4.7).

**Evidence labels used throughout**

| Label | Meaning |
|---|---|
| **VERIFIED** | I made a live call on 2026-12-02 (or read the primary source file/doc) and saw the result myself |
| **DOCUMENTED** | Read in official docs or source code (including the Spansh front-end JS bundle), but not exercised live |
| **INFERRED** | My reasoning or recollection, not confirmed by a call or a primary doc |

---

## 1. Summary

- **Spansh (spansh.co.uk) is the only service that can back almost all of the Inara-style searches.** (VERIFIED) It has synchronous JSON `POST /api/stations/search`, `/api/bodies/search` and `/api/systems/search` endpoints. Their filters are richer than Inara's: material-trader type, services, ships, modules with class and rating, market supply/demand/price ranges, pad sizes, station type, arrival distance, data age, body materials %, signals, rings and more. Spansh also has the route plotters and multi-GB daily dumps. **The search request grammar is undocumented** (corrected 2026-12-02: official docs exist for the lookups and record models, see the note at the top). I reverse-engineered the filter grammar from the site's own JS bundle. It is run by one person, and there is no published usage policy or rate limit. Formal API docs are only a Patreon funding goal. (DOCUMENTED)
- **Ardent Insight (api.ardent-insight.com) is the only officially documented, anonymous, no-rate-limit API with "nearest service" and "nearby commodity" endpoints.** (VERIFIED) Its filters are much coarser. It has no material-trader type, no arrival-distance or station-type filter, at most 20 results for services, and no ship/module/body search. It makes a good fallback for queries a and d, and it publishes weekly SQLite dumps. Its `stations.db.gz` is only 99 MB. (VERIFIED)
- **EDSM (edsm.net) is alive and fresh, but it is per-system lookup only.** (VERIFIED) You can fetch stations, market, bodies or factions for one named system, or list the systems in a sphere of up to 100 ly. It has **no search by service, commodity, material, ship or module.** Its doc pages are behind a Cloudflare bot challenge, so I could not read them. The JSON API itself answered normally. Its faction data for Sol looked corrupted at test time (influence summed to 168%, timestamps in the year 2198). (VERIFIED)
- **Static reference data:** EDCD/FDevIDs (materials with grade and type, engineer system/market IDs, the material-trader and tech-broker type rule) and EDCD/coriolis-data (blueprint material costs per grade, and which engineers offer each blueprint grade). Both repos were active in Oct 2026. (VERIFIED)
- **Not usable or not suitable for search:** Elite BGS was **down** (HTTP 500, database connection refused) on both test calls. (VERIFIED) Canonn's query API **requires a formal permission request**. (DOCUMENTED) EDDN is a raw ZeroMQ firehose. Frontier cAPI covers only the authenticated commander's own data and needs Frontier developer approval. EDAstro and EDGalaxyData are bulk files and archives, not query APIs.
- **Local bonus source:** the gaming PC's journal folder exists, with `Status.json`, `NavRoute.json`, `Market.json`, `Shipyard.json`, `Outfitting.json`, `Cargo.json`, `ShipLocker.json` and 21 `Journal.*.log` files. (VERIFIED: names only, contents not read) The MCP can take the current system from there as the default reference system.

---

## 2. Coverage matrix

Legend: ✅ = good server-side support · 🟡 = partial / needs client-side work or many calls · ❌ = not supported · ⛔ = unusable (down or needs permission)

| Target query | Spansh API | Ardent API | EDSM API | Canonn | Elite BGS | Dumps (Spansh / Ardent / EDSM / EDAstro) | FDevIDs + coriolis-data | Frontier cAPI | Local journal |
|---|---|---|---|---|---|---|---|---|---|
| **a.** Nearest station with service (material trader type, tech broker type, IF, black market, shipyard, outfitting, UC…) + pad / arrival-distance / type / exclude-FC / exclude-settlement / max distance | ✅ VERIFIED (material trader type, services, pad, arrival dist, type list, distance) | 🟡 VERIFIED (service + min pad only, 20 results; no trader/broker type, no arrival or type filter) | 🟡 per-system station list only; no pad sizes (VERIFIED) | ❌ | ⛔ | ✅ Spansh `galaxy_stations` 4.7 GB / Ardent `stations.db` 99 MB | 🟡 trader/broker **type rule** only | ❌ | 🟡 reference system |
| **b.** Bodies with material %, bio/geo signal counts, rings/hotspots, terraformable, type, gravity, atmosphere | ✅ VERIFIED (materials %, landable, signals returned); ring/hotspot filters DOCUMENTED | ❌ (bodies proxied from EDSM per system) | 🟡 per-system bodies incl. materials % (VERIFIED) | ⛔ bio/codex data, permission required | ❌ | ✅ Spansh `galaxy.json.gz` (125 GB!), EDSM bodies dumps, EDAstro CSVs | ❌ | ❌ | ❌ |
| **c.** Nearest station selling a ship / module | ✅ VERIFIED (ships + modules with class/rating) | 🟡 nearest shipyard/outfitting only, no ship/module filter | 🟡 per-station shipyard/outfitting (DOCUMENTED/INFERRED) | ❌ | ❌ | ✅ Spansh stations dump | ❌ | 🟡 only the station you are docked at | 🟡 `Shipyard.json`/`Outfitting.json` of current station |
| **d.** Best buy/sell commodity near system (supply/demand, price, pad, data age) | ✅ VERIFIED (market ranges, sort by price, pad, timestamp, type) | ✅ VERIFIED (nearby imports/exports, minVolume, price, maxDaysAgo, fleetCarriers flag; no pad filter) | 🟡 per-station market only (VERIFIED) | ❌ | ❌ | ✅ Ardent `trade.db` 1.6 GB, Spansh dumps | ❌ | 🟡 docked station only | 🟡 `Market.json` of last station |
| **e.** System info: factions + states, security, allegiance, government, Powerplay, population | ✅ VERIFIED (single state per faction; Powerplay fields seen on station records) | 🟡 coords only; `/status` proxies EDSM (DOCUMENTED) | 🟡 VERIFIED active/pending/recovering states, but anomalies seen | ❌ (has `/bgs/*` routes, permission required) | ⛔ down | ✅ Spansh `galaxy_populated` 4.7 GB, EDSM `systemsPopulated` 540 MB | ❌ | ❌ | ❌ |
| **f1.** Routes (neutron, road-to-riches, exobiology, galaxy plotter, carrier) | ✅ DOCUMENTED (async job API) | ❌ | ❌ | ❌ | ❌ | 🟡 Spansh `systems_neutron.json.gz` | ❌ | ❌ | 🟡 `NavRoute.json` (current plotted route) |
| **f2.** Engineers (location, blueprints, materials per grade) | 🟡 undocumented `/api/engineer/blueprints`, `/api/engineer/route` (DOCUMENTED in bundle, not exercised) | ❌ | ❌ | ❌ | ❌ | ❌ | ✅ engineers.csv (system address + market ID) and coriolis-data blueprints/modules (VERIFIED) | ❌ | 🟡 `EngineerProgress` event (INFERRED) |
| **f3.** Static: material grades, categories, storage caps | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ✅ material.csv grade/type/category (VERIFIED); caps not in any dataset | ❌ | 🟡 `Materials` event (INFERRED) |

---

## 3. Recommended source per target query

| Query | Primary | Fallback | Notes |
|---|---|---|---|
| **a** station by service | **Spansh `POST /api/stations/search`** | **Ardent `GET /v2/system/name/{sys}/nearest/{service}?minLandingPadSize=3`**, then filter client-side on `stationType` and infer the material-trader type from `primaryEconomy` using the FDevIDs rule. Do not infer tech-broker type: report it as unknown or look the market id up in Spansh (corrected 2026-12-02, see §4.7) | Ardent returns only 20 rows, so heavy client-side filtering can leave nothing. A local Ardent `stations.db` (99 MB) is a strong offline option (INFERRED: that it holds the same service flags as the API). |
| **b** bodies/materials/signals/rings | **Spansh `POST /api/bodies/search`** | None comparable live. EDSM `api-v1/sphere-systems` + `api-system-v1/bodies` per system means N calls and is impractical beyond a few systems. Offline: EDSM bodies dumps or EDAstro CSVs. | Coverage is limited to bodies that players scanned and uploaded via EDDN (INFERRED). |
| **c** ship / module | **Spansh `POST /api/stations/search`** with `ships` / `modules` filters | Ardent `nearest/shipyard` or `nearest/outfitting`, then EDSM `api-system-v1/stations/shipyard` / `outfitting` per candidate (multi-call, INFERRED endpoints) | |
| **d** commodity | **Spansh `POST /api/stations/search`** with `market` filter + `market_*` sort | **Ardent `/v2/system/name/{sys}/commodity/name/{commodity}/nearby/exports` or `/nearby/imports`** (officially documented) | Ardent has no pad filter, but `maxLandingPadSize` is in each row, so filter client-side. Ardent is a reasonable co-primary because it is documented and has no rate limits. |
| **e** system info | **Spansh `GET /api/system/{id64}`** (resolve names via `GET /api/search?q=` or the `reference` block of any search) | **EDSM `api-v1/system?showInformation=1…` + `api-system-v1/factions`** for active/pending/recovering states | Cross-check EDSM faction data. It looked corrupted for Sol on test day. |
| **f** routes | **Spansh `/api/route`, `/api/riches/route`, `/api/exobiology/route`, `/api/generic/route`** (POST form → job → poll `/api/results/{job}`) | none | |
| **f** engineers/blueprints | **Bundle static files:** FDevIDs `engineers.csv` + coriolis-data `modifications/blueprints.json` + `modules.json` | Spansh `/api/engineer/blueprints` (undocumented, untested) | Unlock requirements and Odyssey on-foot engineers need hand-curation. |
| **f** materials reference | **FDevIDs `material.csv`** (+ hard-coded storage caps) | none | |

---

## 4. Per-service details

### 4.1 Spansh, spansh.co.uk (PRIMARY)

**Status / ownership**
- Alive and fresh on 2026-12-02. Station `updated_at` values were within minutes or hours of the test. (VERIFIED)
- Run by one person, "CMDR Spansh" (credited by Ardent as Gareth Harper), and funded through Patreon. The Patreon page cites two bare-metal back-end servers plus a front-end at Hetzner and "roughly 30million requests a month". (DOCUMENTED, patreon.com/spansh)
- **Docs:** *(corrected — see the note at the top: official OpenAPI docs exist at docs.spansh.co.uk for four GET lookups and the record models; the search request grammar is not documented.)* Original text: none. The Patreon page lists "JSON Schema files for the dumps" and "OpenAPI docs for major API calls" as *funding goals*. (DOCUMENTED) The API is the internal one the Ember SPA uses. I reconstructed the filter grammar from the bundle `https://spansh.co.uk/assets/elite-dangerous-gui-<hash>.js` (functions `createGroupFilters`, `createCombinedFilters`, `createMarketFilters`, `createValueStructFilters`, `createGenericSort`, `createStationSort`) and confirmed it with live calls.
- Patreon says the APIs "are already used by a lot of the third party software". That is tolerance, but not a written policy. (DOCUMENTED)

**Auth / limits / etiquette**
- No auth for search, system, station or body endpoints. (VERIFIED)
- No rate-limit headers in any response. `robots.txt` is `Disallow:` (empty, so it allows everything). (VERIFIED)
- No published usage policy. (DOCUMENTED) Recommended etiquette (INFERRED):
  - Send a descriptive UA (e.g. `inara-mcp/<ver> (+project URL)`) with no personal data.
  - Keep `size` small and cache responses.
  - Contact Spansh (Patreon or Discord) before relying on it heavily.
  - Credit Spansh in tool output.
  - Note: the existing `mzyil/elite-dangerous-mcp-server` **spoofs a Firefox UA and Origin header**. Do not copy that.
- Responses include CORS `Vary: Origin` and HSTS headers. Nothing required on our side. (VERIFIED)

**Generic API grammar**

The API grammar was DOCUMENTED from the bundle and VERIFIED where marked.
- Search endpoints: `POST https://spansh.co.uk/api/{stations|bodies|systems}/search` with `Content-Type: application/json`. The response is **synchronous**. (VERIFIED for stations and bodies; systems DOCUMENTED)
  - `/search/save` returns a `search_reference` that you fetch later with `GET /api/{type}/search/recall/{ref}[/{page}]`. That is how the website shares searches. (DOCUMENTED) A direct `/search` also returns a `search_reference`. (VERIFIED)
  - Human-viewable URL: `https://spansh.co.uk/stations/search/{search_reference}/1`. (DOCUMENTED route `/search/:guid/:page`; INFERRED that a non-saved reference resolves)
- Body:
  ```json
  {"filters": {...}, "sort": [...], "size": 10, "page": 0,
   "reference_system": "Sol"}
  ```
  Alternatives to `reference_system`: `"reference_coords": {"x":0,"y":0,"z":0}` or `"reference_route": {"source":"A","destination":"B"}`. (DOCUMENTED)
- Filter shapes by field type (from `GET /api/{type}/searchable_fields`):
  - group (enum): `"field": {"value": ["A","B"]}` (VERIFIED)
  - numeric range: `"field": {"comparison": "<=>", "value": [min, max]}` (VERIFIED)
  - boolean: `"field": {"value": true}` (VERIFIED)
  - distance from reference: `"distance": {"min": 0, "max": 100}` (VERIFIED)
  - timestamp: `"market_updated_at": {"comparison": "<=>", "value": ["2026-11-25T00:00:00Z", "2026-12-03T00:00:00Z"]}` (VERIFIED, accepted)
  - combined (list of sub-objects), each element being AND-ed sub-filters (INFERRED semantics):
    ```json
    "services": [{"name": {"value": ["Interstellar Factors Contact"]}}]
    "ships":    [{"name": {"value": ["Anaconda"]}}]
    "modules":  [{"name": {"value": ["Frame Shift Drive"]}, "class": {"value": [5]}, "rating": {"value": ["A"]}}]
    ```
    (VERIFIED)
  - market (stations only): `"market": [{"name": "Tritium", "supply": {"value": [1000, 999999999], "comparison": "<=>"}, "buy_price": {...}, "sell_price": {...}, "demand": {...}}]` (VERIFIED with `supply`)
  - value_struct (bodies `materials`, `signals`, `ring_signals`, `atmosphere_composition`, `solid_composition`; stations `economies`):
    `[{"name": "Polonium", "comparison": "<=>", "share": [1, 100]}]`. The value key is the field's `valuefield.name`: `share` for materials/compositions and `count` for signals/ring_signals. (VERIFIED for materials; signals/ring_signals DOCUMENTED)
  - rings/belts (special): `"rings": [{"type": ["Metal Rich"], "inner_radius": {...}, "outer_radius": {...}}]` (DOCUMENTED, untested)
- Sort:
  - `[{"distance": {"direction": "asc"}}]` (VERIFIED)
  - Market sort: `[{"market_buy_price": [{"name": "Tritium", "direction": "asc"}]}]`. Pattern is `market_<subfield>`, so `market_sell_price`, `market_supply`, `market_demand` also apply. (VERIFIED for buy_price)
  - Combined/value_struct sort: `[{"<field>": [{"name": "<sub>", "direction": "desc"}]}]` (DOCUMENTED)
- Value discovery: `GET /api/{type}/field_values/{field}` returns `{"min_max": {value: count}, "values": [...]}` for group fields such as `material_trader` (VERIFIED). The shape depends on the field type (corrected 2026-12-02): combined fields such as `ships` give per-subfield objects (`values.name[]`, `min_max.price{min,max}`), and `systems/field_values/system_names?q=` is an autocomplete returning id64 and coordinates (both per ed-mcp's fixtures, not fetched live here). Parse per field. Also `GET /api/{type}/searchable_fields` and `/sortable_fields`. (VERIFIED / DOCUMENTED)
- **Pitfall (VERIFIED):** **malformed filters are silently ignored.** My first call used `"services": {"value": ["Material Trader"]}` (group shape on a combined field). It returned HTTP 200 with `count: 10000` (a cap; ed-mcp treats it as one too) and stations that do not have a material trader. Tools must validate results client-side or self-test their filter shapes.
  - Corrected 2026-12-02: "silently ignored" is only one of five behaviours, all re-tested live (stations within 15 ly of Sol, baseline count 2371):
    1. A filter with the wrong shape for its field type, or an unknown field name: silently ignored (2371).
    2. An unknown value, such as `material_trader` "Rawx": HTTP 200 with `count: 0`.
    3. A numeric filter without `"comparison":"<=>"`: silently becomes an exact-value match. `distance_to_arrival {"value":[0,10]}` returned 571; the same filter with the comparison returned 636.
    4. An unknown sort field: ignored, and results come back unordered.
    5. An unknown `reference_system`: HTTP 400 `{"error":"Invalid request"}`. This is the only case that is rejected.
  - Build filters from the `searchable_fields` types, check values against `field_values`, and keep one negative test per behaviour.
- Response envelope (VERIFIED): `count`, `from`, `size`, `reference {id64,name,x,y,z}`, `results[]`, `search` (echo of the request), `search_reference`. Corrected 2026-12-02: the echo repeats ignored filters word for word, so it cannot be used to tell which filters were applied.

**Useful enumerations (VERIFIED via `field_values`, 2026-12-02)**
- `type` (station). Counts include colonisation construction sites:
  - `Asteroid base`, `Coriolis Starport`, `Dockable Planet Station`, `Dodec Starport`, `Drake-Class Carrier` (fleet carriers, ~56.6k), `Mega ship`, `Ocellus Starport`, `Orbis Starport`, `Outpost`, `Planetary Construction Depot`, `Planetary Outpost`, `Planetary Port`, `Settlement` (Odyssey settlements, ~322k), `Space Construction Depot`, `Surface Settlement`.
  - **Exclude carriers / Odyssey settlements by sending a `type` allow-list without `Drake-Class Carrier` / `Settlement`.**
- `material_trader`: `Encoded` (443), `Manufactured` (812), `Raw` (371).
- `technology_broker`: field exists (VERIFIED). Values are presumably `Guardian` / `Human` (INFERRED, not fetched).
- `services[].name`:
  - Core: `Black Market`, `Interstellar Factors Contact`, `Material Trader`, `Technology Broker`, `Universal Cartographics`, `Shipyard`, `Outfitting`, `Refuel`, `Repair`, `Restock`, `Search and Rescue`, `Tuning`.
  - Odyssey and other: `Vista Genomics`, `Pioneer Supplies`, `Bartender`, `Frontline Solutions`, `Apex Interstellar`, `Redemption Office`, `Refinery Contact`, `Construction Services`, `System Colonisation`.
  - Fleet carrier: `Fleet Carrier Vendor`, `Fleet Carrier Administration`, `Fleet Carrier Fuel`, `Fleet Carrier Management`.
  - Plus generic `Dock`, `Market`, `Contacts`, `Missions`, `Powerplay`, `Squadron Bank`, etc.
- Body `signals[].name` seen: `Planetary Mining Location`, `Geological`, `Human`, `Other`. `Biological`, `Guardian` and `Thargoid` are INFERRED.
- Other station filter fields:
  - VERIFIED from `searchable_fields`: `has_large_pad`, `large_pads`, `medium_pads`, `small_pads`, `distance_to_arrival`, `is_planetary`, `carrier_docking_access`, `carrier_name`, `is_dssa_carrier`, `primary_economy`, `economies`, `allegiance`, `government`, `controlling_minor_faction`, `controlling_minor_faction_state`, `system_power`, `system_controlling_power`, `system_power_state`, `system_population`, `system_is_colonised`, `market_updated_at`, `shipyard_updated_at`, `outfitting_updated_at`, `body_gravity`, `body_has_atmosphere`, `import_commodities`, `export_commodities`, `prohibited_commodities`.
  - **Note:** no "maximum pad size" field exists. Use `has_large_pad` (L), or `medium_pads ≥ 1` / `large_pads ≥ 1` ranges (INFERRED).
- Body filter fields (VERIFIED from `searchable_fields`):
  - Physical: `is_landable`, `gravity`, `atmosphere`, `atmosphere_composition`, `type`, `subtype`, `terraforming_state`, `volcanism_type`, `surface_temperature`, `surface_pressure`, `distance_to_arrival`.
  - Composition: `materials`, `solid_composition`.
  - Signals and exploration: `signals`, `signal_count`, `ring_signals` (hotspots), `rings`, `belts`, `reserve_level`, `genuses`, `landmarks` (type/subtype/variant/value), `landmark_value`, `estimated_mapping_value`, `estimated_scan_value`, `synthesis_recipes`.
  - System: `system_region`, `system_controlling_power`, `system_power_state` (corrected 2026-12-02: there is no `system_power` field).
  - Timestamps: `updated_at`, `signals_updated_at`.

#### Example a: nearest Raw material trader to Sol, large pad, ≤5000 ls, no FC/settlements, ≤200 ly (VERIFIED)
```http
POST https://spansh.co.uk/api/stations/search
Content-Type: application/json
User-Agent: ed-mcp-research/0.1

{"filters":{
   "material_trader":{"value":["Raw"]},
   "has_large_pad":{"value":true},
   "distance_to_arrival":{"comparison":"<=>","value":[0,5000]},
   "type":{"value":["Asteroid base","Coriolis Starport","Dodec Starport","Ocellus Starport",
                    "Orbis Starport","Outpost","Planetary Outpost","Planetary Port"]},
   "distance":{"min":0,"max":200}},
 "sort":[{"distance":{"direction":"asc"}}],
 "size":3,"page":0,"reference_system":"Sol"}
```
Result: `count: 260`. Top 3:
- Broglie Terminal / 61 Cygni: 11.37 ly, 24 ls, Ocellus, `material_trader: "Raw"`, Refinery economy.
- Bresnik Port / 82 Eridani.
- Hooper Relay / Delta Pavonis.

For other services, swap in `"services":[{"name":{"value":["Interstellar Factors Contact"]}}]` (VERIFIED shape), `"Black Market"`, `"Universal Cartographics"`, `"Technology Broker"`, or `"technology_broker":{"value":["Guardian"]}` (INFERRED values).

**Key station result fields (VERIFIED):**
- Identity and location: `name`, `market_id`, `type`, `system_name`, `system_id64`, `system_x/y/z`, `distance` (ly from reference), `distance_to_arrival` (ls), `is_planetary`, `body_name`, `latitude`, `longitude`.
- Pads: `has_large_pad`, `large_pads`, `medium_pads`, `small_pads`.
- Services and economy: `services[{name}]`, `material_trader`, `technology_broker`, `primary_economy`, `economies[{name,share}]`.
- Politics: `allegiance`, `government`, `controlling_minor_faction`, `controlling_minor_faction_influence`, `state`, `system_controlling_power`, `system_power[]`, `system_power_state`, `system_population`.
- Fleet carrier (on FC rows): `carrier_docking_access` (e.g. `"Squadron"`).
- Market: `market[{commodity, category, buy_price, sell_price, supply, demand}]`.
- Shipyard: `ships[{name, symbol, price}]`.
- Outfitting: `modules[{name, category, class, rating, ed_symbol, price, ship?}]`.
- Timestamps: `updated_at`, `market_updated_at`, `shipyard_updated_at`, `outfitting_updated_at`.

Full station records are large: 50–190 KB each when they carry market, outfitting and shipyard data, and about 2 KB for a fleet carrier (corrected 2026-12-02; measured). No way to request fewer fields was found. Keep `size` small and trim fields before returning them to the LLM.

#### Example b: landable bodies with ≥1% polonium within 100 ly of Sol (VERIFIED)
```http
POST https://spansh.co.uk/api/bodies/search
{"filters":{"is_landable":{"value":true},
            "materials":[{"name":"Polonium","comparison":"<=>","share":[1,100]}],
            "distance":{"min":0,"max":100}},
 "sort":[{"distance":{"direction":"asc"}}],"size":2,"page":0,"reference_system":"Sol"}
```
Result: `count: 24`.
- Alpha Centauri B 1: 4.38 ly, 4,587 ls, gravity 1.47 g, Po 1.018%. `signals`: Planetary Mining Location ×16, Geological ×2, Human ×15, Other ×1.
- 36 Ophiuchi B 1.

The same query with `share: [1.5,100]` returned `count: 0`. That is genuine: polonium rarely exceeds ~1.1% near Sol. It does show that a zero result does not mean the shape is broken. (VERIFIED)

**Key body fields (VERIFIED):**
- Identity and location: `name`, `id64`, `body_id`, `system_name`, `system_id64`, `system_x/y/z`, `system_region`, `distance`, `distance_to_arrival`.
- Physical: `type`, `subtype`, `is_landable`, `gravity`, `atmosphere`, `surface_temperature`, `surface_pressure`, `terraforming_state`, `volcanism_type`, plus orbital parameters.
- Composition: `materials[{name, share}]`, `solid_composition[]`.
- Signals: `signals[{name, count}]`, `signal_count`, `signals_updated_at`, `genuses[]`, `landmarks[{type, subtype, latitude, longitude, value}]`.
- Values: `estimated_mapping_value`, `estimated_scan_value`.
- Other: `stations[]`, `synthesis_recipes[]`, `updated_at`.
- Bio/geo filter (DOCUMENTED shape): `"signals":[{"name":"Biological","comparison":"<=>","count":[3,99]}]`.
- Ring hotspots (DOCUMENTED shape): `"ring_signals":[{"name":"Painite","comparison":"<=>","count":[1,99]}]`.

#### Example c: nearest station with Anaconda + 5A FSD + Interstellar Factors (VERIFIED)
```http
POST https://spansh.co.uk/api/stations/search
{"filters":{"ships":[{"name":{"value":["Anaconda"]}}],
            "modules":[{"name":{"value":["Frame Shift Drive"]},"class":{"value":[5]},"rating":{"value":["A"]}}],
            "services":[{"name":{"value":["Interstellar Factors Contact"]}}]},
 "sort":[{"distance":{"direction":"asc"}}],"size":3,"page":0,"reference_system":"Shinrarta Dezhra"}
```
All three top results satisfied all three filters. Example: Nest Of The Avalonian Wayfarer (Orbis, Crucis Sector DB-X b1-6, 11.79 ly), Anaconda 146,969,450 Cr, `Int_Hyperdrive_Size5_Class5`. The reported `count: 7646` looks high and I did not validate it.

The third result's shipyard data was dated 2026-05-29. **Check `shipyard_updated_at` and `outfitting_updated_at`**, because they can be months old.

#### Example d: cheapest Tritium (supply ≥1000) within 60 ly of Sol, large pad, data from the last ~7 days (VERIFIED)
```http
POST https://spansh.co.uk/api/stations/search
{"filters":{"market":[{"name":"Tritium","supply":{"value":[1000,999999999],"comparison":"<=>"}}],
            "has_large_pad":{"value":true},
            "market_updated_at":{"comparison":"<=>","value":["2026-11-25T00:00:00Z","2026-12-03T00:00:00Z"]},
            "distance":{"min":0,"max":60}},
 "sort":[{"market_buy_price":[{"name":"Tritium","direction":"asc"}]}],
 "size":3,"page":0,"reference_system":"Sol"}
```
Result: `count: 268`.
1. Fleet carrier W3J-LTQ (`type: "Drake-Class Carrier"`, `carrier_docking_access: "Squadron"`): 2,565 Cr, supply 4,842.
2. Kafka Gateway (Coriolis): 49,466 Cr, supply 34,257.

This shows why the tool must **exclude carriers by default** (type allow-list) or filter on `carrier_docking_access`. For selling, use a `demand` range and sort `market_sell_price` desc. (INFERRED by symmetry)

#### Example e: system info (VERIFIED)
`GET https://spansh.co.uk/api/system/3932277478106` (Shinrarta Dezhra) returns `{"record": {...}}`, 40 KB.

Fields:
- Identity: `name`, `id64`, `x/y/z`, `region`.
- Politics: `allegiance`, `government`, `security`, `population`, `controlling_minor_faction`, `minor_faction_presences[{name, influence, state, allegiance, government}]`. Corrected 2026-12-02: each faction has one `state` and, when known, an `active_states[]` list (Sol today: `["Boom","Expansion"]` for one faction). The model also defines `pending_states[]` and `recovering_states[]`, not seen in the two systems checked. The search filter `minor_faction_presences[].state` matches `state` only, not `active_states`.
- Powerplay (added 2026-12-02): `controlling_power`, `power[]`, `power_state`, `power_state_control_progress`, `power_state_reinforcement`, `power_state_undermining`, `power_conflict_progress[]`. The progress fields are searchable.
- Economy: `primary_economy`, `secondary_economy`.
- Access: `needs_permit`, `known_permit`.
- Bodies and stations: `body_count`, `bodies[]`, `stations[]`.
- Other: `is_colonised`, `is_being_colonised`, `thargoid_war_state`, `updated_at`.

Powerplay: `system_controlling_power`, `system_power[]` and `system_power_state` appeared on **station** records (Sol: controlling power Jerome Archer, state Stronghold) (VERIFIED). They were not present in the Shinrarta system record. I INFER they appear on system records when the system has Powerplay.

Name resolution: `GET /api/search?q=<text>` and `GET /api/search/systems?q=<text>` (DOCUMENTED). `GET /api/nearest?x=&y=&z=` gives the nearest system to coordinates (DOCUMENTED). The `reference` block of any search response also returns `id64` and coordinates. (VERIFIED)

#### Example f: route plotters (DOCUMENTED, not exercised)

I did not exercise these, to stay within the call budget.

**Neutron plotter:** `POST https://spansh.co.uk/api/route` with form or query params `from`, `to`, `range` (ly), `efficiency` (1–100).
- Returns HTTP 202 `{"job": "<id>"}`.
- Poll `GET https://spansh.co.uk/api/results/<job>`: 202 while queued, 200 when done.
- The 200 body is `{"result": {"system_jumps": [{"system": "...", "jumps": n, ...}]}}`.
- Source: the archived EDMC SpanshRouter plugin, plus bundle `plotRoute`. Extra per-jump fields (`distance_jumped`, `distance_left`, `neutron_star`, `x/y/z`) are INFERRED.

**Road to Riches:** `POST /api/riches/route` with form params `from`, `to` (optional), `range`, `radius`, `max_results`, `max_distance`, `min_value`, `use_mapping_value`, `loop`, `avoid_thargoids`. The ammonia/ELW variants add `body_types` (from the bundle).

**Other plotters (bundle):**
- `/api/exobiology/route`, `/api/fleetcarrier/route`, `/api/tourist/route`, `/api/trade/route`, `/api/colonisation/route`.
- `/api/generic/route` is the galaxy plotter. It takes `source`, `destination`, `is_supercharged`, `use_supercharge`, `use_injections`, `exclude_secondary`, `refuel_every_scoopable`, `fuel_power`, `fuel_multiplier`, `optimal_mass`, `base_mass`, `tank_size`, `internal_tank_size`, `reserve_size`, `max_fuel_per_jump`, `range_boost`, `max_time`, `cargo`, `algorithm`, `supercharge_multiplier`, `injection_multiplier`.
- `/api/engineer/route` takes a JSON POST. `/api/engineer/blueprints` is a GET.

Results page URL: `https://spansh.co.uk/plotter/results/<job>` (DOCUMENTED route).

**Data source and freshness**
- Spansh ingests EDDN live. Station records updated within hours, and the newest within minutes of the test. (VERIFIED)
- Some station data is months stale (shipyard dated 2026-05-29). Data age depends on a player with an EDDN uploader visiting the station. (VERIFIED example; INFERRED general cause)
- Covers fleet carriers (`Drake-Class Carrier`), Odyssey settlements (`Settlement`), colonisation construction depots, and megaships. (VERIFIED via type counts)

**Bulk dumps** (`https://downloads.spansh.co.uk/<file>`; directory listing returns 403). VERIFIED via HEAD 2026-12-02:

| File | Compressed size | Last-Modified |
|---|---|---|
| `galaxy.json.gz` (everything: systems + bodies + stations) | **124.9 GB** | 2026-12-02 04:08 UTC |
| `galaxy_populated.json.gz` | 4.74 GB | 2026-12-02 04:08 UTC |
| `galaxy_stations.json.gz` | 4.71 GB | 2026-12-02 09:41 UTC |

Other filenames found in the bundle (DOCUMENTED):
- `galaxy_1day`, `galaxy_7days`, `galaxy_1month` (`.json.gz`)
- `systems`, `systems_1day`, `systems_1week`, `systems_2weeks`, `systems_1month`, `systems_6months` (`.json.gz`)
- `systems_neutron.json.gz`, `factions.json.gz`

Patreon describes them as "nightly data dumps" with daily, weekly and monthly deltas. (DOCUMENTED)

---

### 4.2 Ardent Insight, api.ardent-insight.com (FALLBACK for a/d)

**Status / ownership**
- Alive. `GET /v2/version` returned `{"version":"6.4.1"}`. (VERIFIED)
- `GET /v2/stats` showed:
  - 200,181,936 systems
  - 717,024 stations and 20,456 carriers, with 10,624 stations updated in the last 24 h
  - 165,075 markets and 36.7 M orders, with 1.54 M updated in the last 24 h
  - (VERIFIED)
- Run by one person, Iain Collins. Open source under AGPL-3.0: `ardent-api`, `ardent-collector`, `ardent-www`, `ardent-auth`. The `ardent-api` repo was last pushed 2026-07-13. (VERIFIED via GitHub API)
- **Docs:** official README at https://github.com/iaincollins/ardent-api. It says the API is "considered reasonably stable", with changes expected to be additive. (DOCUMENTED)

**Auth / limits / etiquette** (DOCUMENTED, README):
- All routes are anonymous.
- "The service does not currently enforce any rate limits … respectful use is appreciated." Heavy users should self-host or use the dumps.
- Responses carry `Cache-Control: public, max-age=60, s-maxage=300`. (VERIFIED)
- No attribution requirement is stated. Crediting Ardent and EDDN is polite (INFERRED).

**Endpoints relevant to us** (all `GET`; system can be `/system/name/{name}` or `/system/address/{id64}`):
- `/v2/system/name/{sys}/nearest/{service}?minLandingPadSize=1|2|3`. Services: `interstellar-factors`, `material-trader`, `technology-broker`, `black-market`, `universal-cartographics`, `refuel`, `repair`, `shipyard`, `outfitting`, `search-and-rescue`. Returns **20** stations ordered by distance. (DOCUMENTED; `material-trader` VERIFIED)
- `/v2/system/name/{sys}/commodity/name/{commodity}/nearby/exports` (buy from) and `/nearby/imports` (sell to). Params: `minVolume`, `maxPrice` / `minPrice`, `fleetCarriers` (`false` excludes them), `maxDistance` (default 100, **max 500**), `maxDaysAgo` (default 30). Returns up to 1000 rows ordered by price. (DOCUMENTED; exports VERIFIED)
- `/v2/commodity/name/{commodity}/exports` and `/imports` (galaxy-wide best 100), `/v2/commodities` (daily report), `/v2/commodity/name/{c}`. (DOCUMENTED)
- `/v2/system/name/{sys}` (VERIFIED: **coords only**), `/nearby?maxDistance=` (≤500 ly, 1000 systems), `/stations`, `/stations/{ports|outposts|settlements|megaships|carriers}`, `/commodities`, `/market/name/{station}/commodities`, `/v2/market/{marketId}/commodity/name/{c}`. (DOCUMENTED)
- `/v2/system/.../status` and `/bodies` are **proxied live to EDSM** (`lib/edsm.js` calls `api-v1/system?…showInformation=1` and `api-system-v1/bodies`). (DOCUMENTED in source)
- `/v2/search/system/name/{partial}` for name search. (DOCUMENTED)

#### Example a: nearest material trader to Sol with a large pad (VERIFIED)
`GET https://api.ardent-insight.com/v2/system/name/Sol/nearest/material-trader?minLandingPadSize=3`

Returned 20 rows, including:
1. Patterson Enterprise / Sirius: 9 ly, Coriolis, Industrial.
2. Broglie Terminal / 61 Cygni: 11 ly, Ocellus, Refinery.
3. Magnus Gateway / EZ Aquarii.
…
7. Peary Dock: 17,326 ls from arrival. This shows why an arrival-distance filter matters.

**Fields:**
- Station: `marketId`, `stationName`, `stationType` (`Coriolis` / `Ocellus` / `Orbis` / …), `distanceToArrival`, `maxLandingPadSize` (1–3).
- Politics and economy: `allegiance`, `government`, `controllingFaction`, `primaryEconomy`, `secondaryEconomy`.
- Service flags (0/1): `shipyard`, `outfitting`, `blackMarket`, `contacts`, `crewLounge`, `interstellarFactors`, `materialTrader`, `missions`, `refuel`, `repair`, `restock`, `searchAndRescue`, `technologyBroker`, `tuning`, `universalCartographics`.
- System and body: `systemAddress`, `systemName`, `systemX/Y/Z`, `bodyId`, `bodyName`, `latitude`, `longitude`.
- Other: `updatedAt`, `distance` (integer ly, rounded).

**No trader or broker type field.** Derive the material-trader type from `primaryEconomy` (`Industrial` = Manufactured, `Refinery`/`Extraction` = Raw, `HighTech`/`Military` = Encoded) per the FDevIDs rule (§4.7). The tech-broker type cannot be derived this way (corrected 2026-12-02, see §4.7).

#### Example d: Tritium exporters near Sol (VERIFIED)
`GET https://api.ardent-insight.com/v2/system/name/Sol/commodity/name/tritium/nearby/exports?maxDistance=60&minVolume=1000&fleetCarriers=false&maxDaysAgo=7`

Returned 215 KB (up to 1000 rows). Top row: Marshall City / LB 3303, Outpost, `maxLandingPadSize: 2`, buy 46,974 Cr, stock 8,113, 33 ly.

**Fields:** `commodityName`, `marketId`, `stationName`, `stationType`, `distanceToArrival`, `maxLandingPadSize`, `bodyName`, `systemName`, `systemAddress`, `systemX/Y/Z`, `buyPrice`, `sellPrice`, `meanPrice`, `stock`, `stockBracket`, `demand`, `demandBracket`, `updatedAt`, `distance`.

There is **no pad filter**. Filter on `maxLandingPadSize` client-side, and ask for a larger `maxDistance` to compensate.

**Bulk dumps** (VERIFIED via `GET /v2/backup`, the manifest behind ardent-insight.com/downloads):
- Weekly SQLite files, rebuilt during Thursday maintenance (DOCUMENTED). The last build was 2026-11-26.
- `stations.db.gz` **98.8 MB** (249 MB raw, 805,515 stations).
- `trade.db.gz` 1.64 GB (7.0 GB raw, 35.1 M commodity rows).
- `systems.db.gz` 14.6 GB (35.6 GB raw, 199.8 M systems).
- `locations.db.gz` 0.7 MB (6,208 POIs).
- Every file comes with a sha256.
- URL pattern: `https://downloads.ardent-insight.com/<name>.db.gz`.

---

### 4.3 EDSM, www.edsm.net (per-system lookups, system info fallback)

**Status / ownership**
- Alive. Status and API responded, and data was fresh: Sol stations updated 2026-12-01 and bodies updated 2026-12-02. (VERIFIED)
- Run by a single maintainer ("Anthor", credited by Ardent). (DOCUMENTED)
- The site sits behind Cloudflare (`Server: cloudflare`). (VERIFIED)
- **The documentation pages (`/en/api-v1`, `/en/api-system-v1`, `/en/api-systems-v1`) returned HTTP 403 with a Cloudflare challenge** to both WebFetch and curl. I recorded this and did not work around it. Endpoint descriptions below therefore come from live calls, search-engine snippets of the doc pages, and Ardent's `lib/edsm.js`.
- Ardent's source notes it sets a UA "to avoid CloudFlare blocking requests". (DOCUMENTED) A plain generic UA (`ed-mcp-research/0.1`) worked for all API calls. (VERIFIED)

**Auth / limits**
- System/stations/bodies/factions endpoints need no key. (VERIFIED)
- Commander endpoints (`api-logs-v1`, `api-commander-v1`) need a commander name and API key. (INFERRED; not needed here)
- **No `X-Rate-Limit-*` headers appeared on any `api-v1` / `api-system-v1` response.** (VERIFIED) A Frontier forum thread snippet says such headers exist (DOCUMENTED via search snippet; the thread itself returned 403). The actual limit is unknown, so treat it as "low volume, cache aggressively".
- License and attribution terms: unknown (docs blocked).

**Endpoints** (all `GET`, base `https://www.edsm.net`):

| Endpoint | Use | Status |
|---|---|---|
| `/api-status-v1/elite-server` | game server status | VERIFIED: `{"lastUpdate":"2026-12-02 09:43:45","type":"success","message":"Good","status":1}` |
| `/api-v1/sphere-systems?systemName=Sol&radius=8&showCoordinates=1&showInformation=1&showId=1` | systems within radius (+ allegiance, government, faction, factionState, population, security, economy, reserve) | VERIFIED. `radius=150` returned `{}`, consistent with a 100 ly max (INFERRED) |
| `/api-v1/cube-systems` | cube variant | INFERRED |
| `/api-v1/system?systemName=…&showInformation=1&showCoordinates=1&showId=1&showPermit=1&showPrimaryStar=1` | single system info | DOCUMENTED (Ardent source) |
| `/api-system-v1/stations?systemName=Sol` | stations in a system | VERIFIED |
| `/api-system-v1/stations/market?marketId=128016384` | one station's market | VERIFIED |
| `/api-system-v1/stations/shipyard`, `/stations/outfitting` | one station's shipyard/outfitting | INFERRED (same pattern) |
| `/api-system-v1/factions?systemName=Sol[&showHistory=1]` | factions incl. `activeStates`, `pendingStates`, `recoveringStates`, `happiness`, `isPlayer` | VERIFIED |
| `/api-system-v1/bodies?systemName=…` | bodies incl. `materials` % | VERIFIED |
| `/api-system-v1/estimated-value`, `/traffic`, `/deaths` | misc | INFERRED |

**Key response fields (VERIFIED)**
- **stations:**
  - `id`, `marketId`, `type` (includes `Odyssey Settlement`, `Mega ship`), `name`, `body{name, latitude, longitude}`, `distanceToArrival`.
  - `allegiance`, `government`, `economy`, `secondEconomy`, `controllingFaction{id,name}`.
  - `haveMarket`, `haveShipyard`, `haveOutfitting`, `otherServices[]` (e.g. "Black Market", "Universal Cartographics", "Vista Genomics").
  - `updateTime{information, market, shipyard, outfitting}`.
  - **No landing-pad sizes, no trader/broker type.**
- **market:** `commodities[{id, name, buyPrice, stock, sellPrice, demand, stockBracket}]`.
- **bodies:** `name`, `id64`, `bodyId`, `type`, `subType`, `isLandable`, `gravity`, `atmosphereType`, `terraformingState`, `volcanismType`, `materials{Iron: 35.21, …, Polonium: 1.02}`, `rings`, `distanceToArrival`, `updateTime`. These match Spansh exactly for Alpha Centauri B 1: Po 1.02%, gravity 1.47 g.
- **factions:** `controllingFaction`, `factions[{name, allegiance, government, influence, state, activeStates[], pendingStates[], recoveringStates[{state, trend}], happiness, isPlayer, lastUpdate}]`.

**Data-quality warning (VERIFIED 2026-12-02):** EDSM factions for Sol had problems:
- Influences summed to **1.683**.
- 14 of 15 factions had `lastUpdate` = 7218038504 (year 2198).
- Several factions belonging to HIP 68162 were listed at 0%.
- `controllingFaction` was "Mother Gaia", while the largest influence (0.683) belonged to "Sol Dodec Authority".

Treat EDSM BGS data as suspect, and cross-check it with Spansh.

**Bulk dumps** (`https://www.edsm.net/dump/<file>`). VERIFIED via HEAD:
- `systemsPopulated.json.gz`: 540 MB, modified 2026-12-02 05:41
- `stations.json.gz`: 2.97 GB, modified 2026-12-02 03:02
- `bodies7days.json.gz`: 227 MB, modified 2026-12-02 08:16

Daily cadence is INFERRED from the timestamps.

---

### 4.4 Canonn (bio/geo, codex, POIs, some BGS)
- **Status:** the Canonn-GCloud repo was pushed 2026-10-11. (VERIFIED via GitHub API)
- **API:** Google Cloud Function `https://us-central1-canonn-api-236217.cloudfunctions.net/query/...` (DOCUMENTED, README + `query/function/main.py`). Relevant routes:
  - `/nearest/codex?system=Merope&name=Bark` or `?x=&y=&z=`: nearest known codex (bio/geo) entry.
  - `/biostats`, `/biostats/<entryid>`, `/codex/ref`, `/codex/bodies`, `/getSystemPoi?system=`.
  - `/fleetCarriers/nearest?x=&y=&z=`.
  - `/bgs/systems/<address>`, `/bgs/...`.
- **Usage policy (DOCUMENTED, README):** "If you wish to access these functions … in your own software we require that you make a formal request to Canonn". The README also asks that apps contribute data back. The README suggests a browser-like UA; we should not spoof one.
- **I made no live calls** because of that policy. **Not recommended without permission.** Spansh's `signals`, `genuses` and `landmarks` fields cover signal counts and genus-level bio for search purposes. (VERIFIED fields present; `genuses` was empty in my sample)

### 4.5 EDDN (Elite Dangerous Data Network)
- **Status:** alive. Repo EDCD/EDDN was pushed 2026-07-12. (VERIFIED)
- **Interface:** ZeroMQ SUB relay at `tcp://eddn.edcd.io:9500`; every message is zlib-compressed JSON. (DOCUMENTED, `docs/Developers.md`)
- **Schemas** (VERIFIED list): `commodity-v3`, `shipyard-v2`, `outfitting-v2`, `journal-v1`, `fssbodysignals-v1`, `fssallbodiesfound-v1`, `fssdiscoveryscan-v1`, `fsssignaldiscovered-v1`, `codexentry-v1`, `navroute-v1`, `approachsettlement-v1`, `fcmaterials_journal-v1`, `fcmaterials_capi-v1`, `scanbarycentre-v1`, `navbeaconscan-v1`, `dockinggranted-v1`, `dockingdenied-v1`, `blackmarket-v1`.
- **Use for us:** only if we later build our own local database (seed from a dump, then keep it fresh from EDDN). It has no query capability. It is the upstream source for Spansh, EDSM and Ardent.

### 4.6 Frontier Companion API (cAPI)
- **Base:** `https://companion.orerve.net`. Endpoints `/profile`, `/market`, `/shipyard`, `/fleetcarrier`, `/journal[/YYYY/MM/DD]`, `/squadron` (plus `legacy-companion.orerve.net` for Legacy). (DOCUMENTED, EDCD/FDevIDs `Frontier API/FrontierDevelopments-CAPI-endpoints.md`)
- **Auth:** OAuth2 with PKCE via `auth.frontierstore.net`. You must **apply to Frontier** at user.frontierstore.net for a client ID, and approval is "not instant". (DOCUMENTED, oAuth2 notes)
- **Use for us:** none for search. It only returns the player's own commander, ship and the station they are docked at. The local journal files give the same "where am I" information without OAuth.

### 4.7 Static datasets
- **EDCD/FDevIDs** (https://github.com/EDCD/FDevIDs, pushed 2026-10-30). (VERIFIED)
  - `material.csv`: 137 rows, columns `id, symbol, rarity, type, category, name`. `rarity` is the grade 1–5; `type` is Raw, Manufactured or Encoded.
  - `engineers.csv`: 38 rows, columns `id, system_address, market_id, name`. No system names; resolve them via Spansh or EDSM.
  - Also `microresources.csv` (Odyssey), `commodity.csv`, `rare_commodity.csv`, `outfitting.csv`, `shipyard.csv`, `economy.csv`, `government.csv`, `security.csv`, `factionstate.csv`, `rings.csv`, `terraformingstate.csv`, `bundles.csv`.
  - The file **"How to determine MatTrader and Broker type"** gives the rule:
    - Material trader: HighTech/Military = Encoded; Extraction/Refinery = Raw; Industrial = Manufactured.
    - Tech broker: HighTech = Guardian; otherwise Human.
    - The file marks part of the broker rule "needs a confirmation".
    - Corrected 2026-12-02, tested against Spansh galaxy-wide:
      - The Raw material-trader rule held with no exceptions. Manufactured and Encoded were not tested.
      - The tech-broker rule does not hold: 1,033 of Spansh's 2,005 Guardian brokers are at stations whose primary economy is not High Tech. Do not infer broker type.
      - The file is a sequence of IF statements with the secondary-economy checks last, so read literally the secondary economy would override the primary. Spansh data shows the primary economy decides, so do not implement the pseudocode literally.
- **EDCD/coriolis-data** (https://github.com/EDCD/coriolis-data, pushed 2026-10-25). (VERIFIED)
  - `modifications/blueprints.json` (196 KB): per blueprint, per grade: `components {material: qty}` and `features`.
  - `modifications/modules.json` (184 KB): per module, per blueprint, per grade: `engineers[]`, e.g. Bill Turner, Lori Jameson, Petra Olmanova.
  - Also `modifications.json`, `specials.json` (experimental effects), plus ship and module stats.
- **EDEngineer** (msarilar/EDEngineer): **archived 2024-03-22**. (VERIFIED) Its blueprint and material data may still be a useful secondary reference, but it will not be updated.
- **Material storage caps** (DOCUMENTED, community forum only; no machine-readable source found):
  - Raw, Manufactured and Encoded: G1 300, G2 250, G3 200, G4 150, G5 100.
  - Odyssey micro-resources have separate limits (not researched).
  - Hard-code these with a source note.

### 4.8 Elite BGS (elitebgs.app), successor to EDDB's BGS data
- **Status:** `GET /api/ebgs/v5/systems?name=Sol&factionDetails=true` and `GET /api/ebgs/v5/ticks` both returned **HTTP 500 `{"message":"connect ECONNREFUSED 127.0.0.1:27017"}`**, meaning its MongoDB was down. (VERIFIED, 2 calls)
- Repo Elite-Kode/elitebgs was last pushed 2024-11-14. (VERIFIED)
- **Not usable** at research time. Recheck later if detailed BGS history matters.

### 4.9 EDDB
- Shut down in 2023. (INFERRED / community knowledge; not re-checked in this session.) Its role is now split between Spansh, EDSM and Ardent.

### 4.10 EDAstro (edastro.com) and EDGalaxyData (edgalaxydata.space)
- **EDAstro**, run by CMDR Orvidius. (DOCUMENTED, site footer) Offers CSV, zipped CSV and JSONL downloads:
  - POI lists and planet/star category spreadsheets.
  - 7-day JSON dumps, updated every other day.
  - Planetary/stellar dumps of up to 89 GB uncompressed, updated twice monthly.
  - Data comes from EDDN and EDSM scans. No query API for third parties was evident. No reuse license is stated; the footer says "All Rights Reserved". (DOCUMENTED)
- **EDGalaxyData** responded. (VERIFIED) It hosts archives of EDDN, EDSM, EDDB and Spansh captures plus an "EDDN lookup" and a "Planetary Materials Analysis (Spansh)" page. It is useful for historical bulk data, not live lookups.

### 4.11 Local game files (the MCP runs on the gaming PC)
- `%USERPROFILE%\Saved Games\Frontier Developments\Elite Dangerous\` exists. It holds 21 `Journal.*.log` files (newest written 2026-12-02 01:27) and `Status.json`, `NavRoute.json`, `Market.json`, `Shipyard.json`, `Outfitting.json`, `Cargo.json`, `ShipLocker.json`, `Backpack.json`, `ModulesInfo.json`. (VERIFIED: names only, contents not read)
- Expected uses (INFERRED, per Frontier's journal format):
  - Current system from `Location`/`FSDJump` events, as the default reference system.
  - Material inventory from the `Materials` event, to answer "how many polonium do I have / what is my cap".
  - Engineer unlock state from `EngineerProgress`.
  - Current plotted route from `NavRoute.json`.

### 4.12 Prior art
- **mzyil/elite-dangerous-mcp-server** (TypeScript, MIT; last commit 2025-08-10). (VERIFIED) It has one tool, "nearest stations selling commodity", built on Spansh `/api/stations/search/save` + `/recall`. It **spoofs a Firefox User-Agent and Origin header**, which we should not copy.
- **GWLlosa "Elite Dangerous Local AI Tie-In MCP"** reads journal files. (DOCUMENTED via search listing)

---

## 5. Gaps no service covers well
1. **Engineer unlock requirements, referral chains and Odyssey on-foot engineer upgrades.** These are not in FDevIDs, coriolis-data or any API I tested. They need a hand-curated JSON file. Spansh `/api/engineer/blueprints` might cover ship blueprints but was not exercised. (INFERRED)
2. **Material storage caps** are not in any machine-readable dataset, only community posts. Hard-code them.
3. **Body material %, signals and ring hotspots exist only for bodies a player scanned and uploaded** via EDDN. Ring hotspots need DSS mapping, so coverage is sparse away from populated or travelled space. (INFERRED) "No results" can mean "not scanned yet", not "doesn't exist".
4. **Market and shipyard freshness** depends on player visits. Remote stations can be months stale (VERIFIED example: shipyard data from 2026-05-29). Fleet carrier stock and location change constantly.
5. **Detailed BGS** (pending/recovering states, history, conflicts) only comes from EDSM, which showed anomalies. Elite BGS is down. Canonn needs permission. Spansh gives one `state` per faction plus `active_states[]` when known (corrected 2026-12-02); its model defines pending and recovering lists, but none were seen.
6. ~~Powerplay 2.0 detail was not seen in any source.~~ Wrong (corrected 2026-12-02): Spansh system records carry control progress, reinforcement and undermining, and all three are searchable (§4.1, system records). This is not a gap.
7. **Max-pad semantics:** neither Spansh nor EDSM has a "max pad size" field. Spansh has pad counts; Ardent has `maxLandingPadSize`.
8. **Material trader / broker type** is explicit only in Spansh. Everywhere else it must be inferred from the economy.

## 6. Risks
| Risk | Affects | Severity | Mitigation |
|---|---|---|---|
| **Search filter grammar is undocumented** (the lookups and record models are documented) and was reverse-engineered from the JS bundle. It can change without notice, and **bad filters mostly fail silently**, in the five ways listed in §4.1 (VERIFIED; corrected 2026-12-02) | Spansh (a, b, c, d, e, f) | High | Keep a startup self-test: call `searchable_fields` and run one known-answer query. Validate results client-side. Fall back to Ardent. |
| **Single maintainers**, donation-funded | Spansh, Ardent, EDSM | Medium | Use two sources where possible; keep a dump-based offline path (Ardent `stations.db` is small) |
| **No written usage policy** / unknown rate limits | Spansh, EDSM | Medium | Honest UA, low volume, caching (5–15 min for markets, hours for bodies/systems). Ask Spansh for permission before release. |
| **Cloudflare bot challenge on EDSM docs.** The API might be challenged too if traffic looks abusive | EDSM | Medium | Keep EDSM as a fallback only; never try to bypass a challenge |
| **Data-quality anomalies** | EDSM factions | Medium | Cross-check with Spansh and show `updated_at` to the user |
| **Permission required** | Canonn | n/a | Don't use without a formal request |
| **Service down** | Elite BGS | n/a | Exclude |
| **Huge dumps** (Spansh `galaxy.json.gz` 125 GB) | Local DB plans | Medium | Use `galaxy_stations` (4.7 GB) or Ardent `stations.db` (99 MB) for station queries. Bodies need the big dump or EDSM/EDAstro subsets. |
| **AGPL licence** if Ardent code (not data) is vendored | Ardent | Low | Call the API or use the dumps; don't copy its code |

## 7. Live-call log (2026-12-02, UA `ed-mcp-research/0.1`, no personal data sent)
- **Spansh:** 12 API calls.
  - `stations/search` ×4: one with a wrong services shape, then material trader, ship/module/IF, and Tritium market.
  - `stations/searchable_fields`, `field_values/services`, `field_values/material_trader`, `field_values/type`.
  - `bodies/searchable_fields`, `bodies/search` ×2, `system/{id64}`.
  - Also robots.txt, the SPA index and JS bundle (static files), 3 HEAD requests and 1 GET (403) on downloads.spansh.co.uk.
- **EDSM:** 7 API calls (`elite-server`, `sphere-systems` ×2, `stations`, `factions`, `bodies`, `stations/market`), 1 docs page (403 Cloudflare challenge, not retried), 3 HEAD requests on dumps.
- **Ardent:** 6 calls (`version`, `nearest/material-trader`, `commodity nearby/exports`, `system`, `stats`, `backup`).
- **Elite BGS:** 2 calls (both 500).
- **Canonn:** 0 calls (permission policy).
- **EDGalaxyData:** 2 page loads.
- **GitHub:** API and raw file reads for repo metadata and source.
- **Not exercised:** Spansh route plotters, `systems/search`, `engineer/*`, `technology_broker` values, ring/signal filters. EDSM shipyard/outfitting/system endpoints.

## 8. Sources
- Spansh site / bundle: https://spansh.co.uk/ (bundle `https://spansh.co.uk/assets/elite-dangerous-gui-7da3a87ed2a536a18714b3049b234f9c.js` as of 2026-12-02)
- Spansh API (live): https://spansh.co.uk/api/stations/search, https://spansh.co.uk/api/bodies/search, https://spansh.co.uk/api/stations/searchable_fields, https://spansh.co.uk/api/bodies/searchable_fields, https://spansh.co.uk/api/stations/field_values/type, https://spansh.co.uk/api/system/3932277478106
- Spansh dumps: https://downloads.spansh.co.uk/galaxy_stations.json.gz (and siblings); dumps page https://spansh.co.uk/dumps
- Spansh Patreon (ownership, funding goals, traffic): https://www.patreon.com/spansh
- Reddit thread on missing Spansh docs (via search result): https://www.reddit.com/r/EliteDangerous/comments/1josg7t/where_can_i_find_a_good_documentation_for_spansh
- SpanshRouter EDMC plugin (neutron API usage, archived): https://github.com/CMDR-Kiel42/EDMC_SpanshRouter
- Existing ED MCP server: https://github.com/mzyil/elite-dangerous-mcp-server
- Ardent API README: https://github.com/iaincollins/ardent-api ; live: https://api.ardent-insight.com/v2/stats , https://api.ardent-insight.com/v2/backup ; site: https://ardent-insight.com/downloads
- Ardent EDSM proxy source: https://github.com/iaincollins/ardent-api/blob/main/lib/edsm.js
- EDSM API (docs Cloudflare-blocked): https://www.edsm.net/en/api-v1 , https://www.edsm.net/en/api-system-v1 , https://www.edsm.net/en/api-systems-v1 ; dumps: https://www.edsm.net/en/nightly-dumps
- EDSM rate-limit forum thread (403 to fetch; snippet only): https://forums.frontier.co.uk/threads/edsm-api-how-many-queries-per-min-allowed.517364
- Canonn GCloud (query API + usage policy): https://github.com/canonn-science/Canonn-GCloud , https://github.com/canonn-science/Canonn-GCloud/blob/master/query/README.md
- EDDN: https://github.com/EDCD/EDDN , https://github.com/EDCD/EDDN/blob/live/docs/Developers.md
- Frontier cAPI notes: https://github.com/EDCD/FDevIDs/tree/master/Frontier%20API
- FDevIDs: https://github.com/EDCD/FDevIDs (material.csv, engineers.csv, "How to determine MatTrader and Broker type")
- coriolis-data: https://github.com/EDCD/coriolis-data (modifications/blueprints.json, modifications/modules.json)
- EDEngineer (archived): https://github.com/msarilar/EDEngineer
- Elite BGS: https://elitebgs.app/api/ebgs/v5/ , https://github.com/Elite-Kode/elitebgs
- EDAstro downloads: https://edastro.com/mapcharts/files.html
- EDGalaxyData: https://edgalaxydata.space/
- Material storage caps (community): https://forums.frontier.co.uk/goto/post?id=6451437
