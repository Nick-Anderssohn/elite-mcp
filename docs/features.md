# elite-mcp: what is not built, and why

**Purpose:** what each built tool does is in `docs/tools.md`, in the tool's own description and in the doc comment of its package (`go doc -all ./internal/<package>`). This file keeps what a planner and a coverage check need beside them: what was left out of the features that are built, and why; what the game's files do not hold; what they hold that no plan uses yet; and what is not planned. Slimmed on 2026-12-13: the full list of built features, tool by tool, as it stood then, is in git at `2ee39ee`.

## What the server is

`elite-mcp` is a program that runs on the gaming PC and gives Claude tools for answering Elite Dangerous questions. It has two sources of data:

- **Spansh** (spansh.co.uk), a public community database of stations, markets, bodies and systems. The data is reported by players, so it can be hours or days old. Every answer says how old its data is.
- **The game's own journal files** on the PC, which record the player's state: location, ship, materials, cargo, missions and so on. A search that names no system starts from the system the player is in.

Every tool only reads. The server never writes to the game, to Spansh or to any other site. It does not use Inara.

## Left out of the features that are built

| Feature | What is not built, and why |
|---|---|
| The whole market of one named station (`station_market`) | Spansh has such a list for only some stations; it holds no galactic average price and no black market price |
| Stations by government, type, a prohibited commodity and the time of their record (`find_stations`) | Not built: the body an orbital station orbits, and a station's prohibited goods on a row of `find_stations` (`station_market` lists them) |
| Who may dock at a fleet carrier (`find_stations`, `find_commodity_markets`, `find_ships_and_modules`, `station_market`) | Not built: a docking refusal from the player's journal, since a refusal does not say which access the carrier has; when the access itself was reported, which Spansh does not give; leaving carriers out by default for their access, since only the player knows whether a carrier lets them in; and a search for fleet carriers alone |
| Find planets and moons (`find_bodies`) | It gives a body's genera, not its species, and a search by genus finds only bodies whose genera players have reported to Spansh, and never a body with no genera reported. A body's row holds no list of the Powers present in its system, so a body cannot be searched by a Power that is present without control. |
| Find systems by faction state (`find_systems`) | The faction-state filter matches a faction's main state, not its other active states. |
| Minor factions in the searches | EDSM is not used |
| Powerplay in the searches (`find_systems`, `find_bodies`) | Not built: the nearest Fortified or Stronghold system of the Power on each acquisition row, which would take one more search for each row; a conflict threshold, "contested" or "near the threshold", as a filter or a judgement, since Spansh cannot filter or sort on conflict progress and every threshold is the community's, two of them disputed; what a role allows in a system and its merit modifiers, which Frontier states only inside the game and has changed in many updates, and which no source the project may copy from holds; rings on `find_systems`, since Spansh's system record holds none and its systems search ignores a ring filter (`find_bodies` with the two new filters is the nearest thing); the extraction sites and Power conflict zones of other systems, which no source the server reads lists; a filter for two Powers both present, for which Spansh has no shape; several services, or a fleet carrier or settlement as the station, which the probes did not settle; and a sort on the control figures, which nothing asked for |
| Rare goods (`find_commodity_markets`) | **Not known:** an allocation limit. Frontier has said that each commander has a personal allocation of a rare good; nothing the server reads gives it. |
| Engineering planner (`engineering_plan`, `material_trade`) | The rank rule, a rise on the third roll of the grade equal to the rank, is the server's own, measured on real journals: the game may raise a rank sooner, and a count that rests on it is marked an estimate. **Not known:** how many rolls the player has already made at a rank, so the count assumes none; and whether a grade that is already full can be rolled again, so no such roll is counted. |
| Synthesis (`synthesis`) | The list is EDEngineer's of March 2024 and is known to lack recipes; which modules a recipe refills and the ship's ammunition, limpets and cargo room are not shown |
| Powerplay pledge, rank and merits (`powerplay_status`) | The weekly assignments and what a rank unlocks are not in the journal, and are not shown |
| The player's credits (`commander_status`) | Once the game has closed, `Status.json` holds no balance, so the credits are the last login's: the purchases, sales, rewards and costs the journal shows since are not added up, and the answer warns that the balance may be out of date. Adding them up would take a decoder for each of about 40 kinds of line that move credits |
| The fines and bounties on the player (`fines_and_bounties`) | Notoriety, crime tiers and where the player is wanted are not shown |
| A log of the player's market trades (`trade_log`) | Not built: smuggling routes, which goods a station holds illegal, where goods came from, and any black market price but the player's own sales |
| The market the player last opened (`current_market`) | Not built: which goods a station prohibits, a black market's prices, and a history of the markets opened |
| The player's exobiology (`exobiology_log`) | Not built: the bonus in the unsold estimate, since what earns it is not settled; where a sample was taken and the least distance between samples of a genus, which no journal line gives; a value for Thargoid and space organisms, which no source confirms; what a fleet carrier pays; and a filter by genus, species or progress |
| The game's career statistics (`career_statistics`) | Not built: a history of the statistics, and what changed since a login: the answer is the game's last line alone. `MercCoins_Current` is not compared with a plan's cost in Merc Coin, since Frontier does not document it and nothing confirms that it is the balance |
| The reputation with minor factions (`faction_reputation`) | Not built: a word for a figure, since the game's journal gives the number alone; and a history of a figure: only the last one the game wrote is kept |

## Row fields no argument filters on

Every field that a row of `find_stations`, `find_commodity_markets`, `find_ships_and_modules`, `find_bodies`, `find_stars` or `find_systems` can show has an argument that filters on it, or a reason here, and `TestRowFieldsHaveFilters` fails on a field with neither. A reason starts with one of three openings: "Spansh cannot", when a live search showed that Spansh ignores such a filter; "Not built yet", when Spansh can filter on the field and no argument does so far; and "The server's own", when the server works the field out and Spansh has nothing to filter on. A dot parts a field from the list or object it is in.

| Tools | Row fields | Why |
|---|---|---|
| `find_ships_and_modules` | `modules.ship`, `modules.mount` | Spansh cannot: a search that names a ship or a mount beside the module gives the same answer as one that does not. |
| `find_bodies` | `rings.name` | Spansh cannot: a search by a ring's name gives bodies with any ring. |
| `find_systems` | `factions.active_states` | Spansh cannot: a search by an active state gives the same answer as one without. `faction_states` matches a faction's main state. |
| `find_systems` | `conflict_progress.percent` | Spansh cannot: a search by conflict progress gives the same answer as one without. |
| `find_commodity_markets`, `find_ships_and_modules` | `name` | Not built yet: Spansh can filter on it. `find_stations` finds a station by its name, and `station_market` gives a named station's market. |
| `find_commodity_markets` | `price_cr`, `home_rare_goods.price_cr` | Not built yet: Spansh can filter on a price. A search for one commodity gives the best price first unless `sort_by` is `distance`. |
| `find_commodity_markets` | `home_rare_goods.commodity`, `home_rare_goods.supply` | Not built yet: Spansh can filter on both. A rare good named in `commodity` is found where it is sold, with its home station marked; what the supply of a rare good means is not known. |
| `find_ships_and_modules` | `ships.price_cr`, `modules.price_cr` | Not built yet: Spansh can filter on both. Each row gives the price. |
| `find_stations` | `allegiance` | Not built yet: Spansh can filter on it. It leaves the allegiance out for nearly every station of an independent faction, and can search for the stations that have none. |
| `find_stations` | `body` | Not built yet: Spansh can filter on the body. A search inside one system with `location` set to `planetary` gives each station's body where Spansh names it. |
| `find_bodies`, `find_stars` | `name` | Not built yet: Spansh can filter on a name. A search inside one system gives its bodies or stars by name. |
| `find_bodies` | `type` | Not built yet: Spansh can filter on it. `subtypes` names the kind of body more closely, and `find_stars` searches stars. |
| `find_stars` | `spectral_class`, `luminosity_class` | Not built yet: Spansh can filter on both. `kinds` chooses stars more broadly. |
| `find_bodies`, `find_stars` | `updated_at`, `age_days` | Not built yet: Spansh can filter on the time of a record. Each row gives it. |
| `find_systems` | `updated_at`, `age_hours` | Not built yet: Spansh can filter on the time of a record. Each row gives it. |
| `find_systems` | `factions.influence_percent`, `factions.government`, `factions.allegiance` | Not built yet: Spansh can filter on each. `system_factions` gives them for every faction of one system. |
| `find_systems` | `power_control_percent`, `power_reinforcement`, `power_undermining` | Not built yet: Spansh can filter on all three. Each row gives them. |
| `find_systems` | `matching_station.name`, `matching_station.arrival_ls`, `matching_station.largest_pad` | Not built yet: Spansh can filter on each, for the one station that also offers `station_service`. `find_stations` inside one system gives all three. |
| `find_commodity_markets` | `home_rare_goods_omitted` | The server's own: a count of what the row leaves out. |
| `find_ships_and_modules` | `modules_omitted` | The server's own: a count of what the row leaves out. |
| `find_bodies` | `rings_omitted` | The server's own: a count of what the row leaves out. |
| `find_systems` | `factions_omitted`, `powers_omitted`, `conflict_progress_omitted` | The server's own: a count of what the row leaves out. |

## Not in the game's files

- **Pinned blueprints** are not in the game's files: the journal has no event for pinning, so the server cannot say what is pinned at an engineer.
- **Whether a stored ship was bought pre-built** is not a field of the stored-ship list. Two journal events that the game writes but does not document may let the server mark a ship as redeemed from a store bundle; that is in no plan yet.

## In the game's files, but in no plan yet

The research found that these can be read from the journal or its companion files. None is in the outline. Each is a candidate if it turns out to be needed.

| Data | Note |
|---|---|
| Outfitting and shipyard of the station the player is docked at | Exact and current, unlike Spansh's copy. The commodity market is `current_market`'s. |
| Bodies the player has scanned, with materials and signals | Includes species found with the surface scanner. The species sampled and the genera mapped are `exobiology_log`'s. |
| Unsold exploration data | Has to be worked out from many events; can span many files. |
| On-foot inventory: goods, components, data, consumables | The files are in the outline; no tool is named. |
| Suit and weapon loadouts | Only the current loadout is easy to read. |
| Passengers aboard | Written at game start. |
| Squadron name and rank | Written at game start. |

## Not planned

These are in no milestone.

- **The fleet carrier.** Its details are written only when the owner opens carrier management, its cargo and market stock have no snapshot at all, and no carrier line has ever been seen on the build PC. It is added when there is a real line to build against.
- **Route planning.** No neutron-highway plotter, no exploration routes such as Road to Riches, no fleet carrier route. The distance answer, `system_distance`, gives the least number of jumps at a range, not a route.
- **Trade route planning.** No best loop or multi-hop trade route. The commodity search answers one commodity at a time.
- **Smuggling routes.** No tool pairs the markets that sell an illegal good with the black markets near them: a model builds that from the searches and `trade_log`, and no source gives a black market price to estimate from (`docs/decisions.md`, 2026-12-14).
- **A full summary of one system or body.** A station can be looked up by name, a search can be kept inside one system, and the system search can return one system's own facts. There is no single "show me everything about this system" answer.
- **Technology broker recipes.** Blueprint, experimental and synthesis recipes are built; these are not.
- **Ship builds.** No build planner, no damage figures, no import from or export to Coriolis or EDSY. The server reports the current ship's jump range and power as the game states them; it does not work out what a different build would give.
- **Odyssey on-foot shopping.** No search for suits, hand weapons or their upgrades for sale, and no search for on-foot materials.
- **Live events.** No community goals, no GalNet news, no Thargoid war state.
- **Price history.** Results are never stored, so there are no trends.
- **Other data sources.** Spansh is the only search source. The design allows a second one, such as EDSM or Ardent, to be added later.
- **Inara.** Out of scope: nothing is read from it or sent to it.
- **Anything that writes.** The server never changes anything in the game or on any site.
- **More ways to install.** Three things are built only if users ask for them: an `elite-mcp setup` command that adds the server to the AI apps on the PC, code signing of the downloads, and an entry in the MCP Registry (`docs/decisions.md`, "The open-source release", point 4).

## Using this for a coverage check

Compare `docs/tools.md` and this file with the questions that come up during play. Three kinds of gap are worth reporting:

- a question that no tool would answer;
- a question a tool nearly answers but lacks one filter or one field for (the table "Left out of the features that are built" and the section "Row fields no argument filters on" name the known ones);
- an item under "In the game's files, but in no plan yet" or "Not planned" that is needed often.
