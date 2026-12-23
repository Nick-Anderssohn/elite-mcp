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
| Stations by government, type, a prohibited commodity and the time of their record (`find_stations`) | Not built: a filter by allegiance, the body an orbital station orbits, and a station's prohibited goods on a row of `find_stations` (`station_market` lists them) |
| Find planets and moons (`find_bodies`) | It gives a body's genera, not its species, and a search by genus finds only bodies whose genera players have reported to Spansh, and never a body with no genera reported. A body's row holds no list of the Powers present in its system, so a body cannot be searched by a Power that is present without control. |
| Find systems by faction state (`find_systems`) | The faction-state filter matches a faction's main state, not its other active states. |
| Minor factions in the searches | EDSM is not used |
| Powerplay in the searches (`find_systems`, `find_bodies`) | Not built: the nearest Fortified or Stronghold system of the Power on each acquisition row, which would take one more search for each row; a conflict threshold, "contested" or "near the threshold", as a filter or a judgement, since Spansh cannot filter or sort on conflict progress and every threshold is the community's, two of them disputed; what a role allows in a system and its merit modifiers, which Frontier states only inside the game and has changed in many updates, and which no source the project may copy from holds; rings on `find_systems`, since Spansh's system record holds none and its systems search ignores a ring filter (`find_bodies` with the two new filters is the nearest thing); the extraction sites and Power conflict zones of other systems, which no source the server reads lists; a filter for two Powers both present, for which Spansh has no shape; several services, or a fleet carrier or settlement as the station, which the probes did not settle; and a sort or a range filter on the control figures, which nothing asked for without a threshold |
| Rare goods (`find_commodity_markets`) | **Not known:** an allocation limit. Frontier has said that each commander has a personal allocation of a rare good; nothing the server reads gives it. |
| Engineering planner (`engineering_plan`, `material_trade`) | How many rolls raise a rank is not known, so the totals leave out the rolls that raise it, and the answer says so in a note beside them whenever a grade must wait for the rank. |
| Synthesis (`synthesis`) | The list is EDEngineer's of March 2024 and is known to lack recipes; which modules a recipe refills and the ship's ammunition, limpets and cargo room are not shown |
| Powerplay pledge, rank and merits (`powerplay_status`) | The weekly assignments and what a rank unlocks are not in the journal, and are not shown |
| The player's credits (`commander_status`) | Once the game has closed, `Status.json` holds no balance, so the credits are the last login's: the purchases, sales, rewards and costs the journal shows since are not added up, and the answer warns that the balance may be out of date. Adding them up would take a decoder for each of about 40 kinds of line that move credits |
| The fines and bounties on the player (`fines_and_bounties`) | Notoriety, crime tiers and where the player is wanted are not shown |
| A log of the player's market trades (`trade_log`) | Not built: smuggling routes, which goods a station holds illegal, where goods came from, and any black market price but the player's own sales |
| The market the player last opened (`current_market`) | Not built: which goods a station prohibits, a black market's prices, and a history of the markets opened |
| The player's exobiology (`exobiology_log`) | Not built: the bonus in the unsold estimate, since what earns it is not settled; where a sample was taken and the least distance between samples of a genus, which no journal line gives; a value for Thargoid and space organisms, which no source confirms; what a fleet carrier pays; and a filter by genus, species or progress |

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
| Game statistics | Lifetime totals, written at game start. |

## Open-source release: what v0.2 adds

v0.1 is the release build, the bundle for the Claude desktop app, the zip with the plain program, and the install guide in `README.md`. It has no new gameplay features, and neither has v0.2, which adds:

- **`elite-mcp setup`**: a command that adds the server to the AI apps on the PC, so that no one edits a settings file by hand.
- **Code signing**, so that Windows knows who made the program. The v0.1 downloads are not signed, and the README says so.
- **The MCP Registry**: an entry that lets apps which read the registry find the server.

The Claude plugin is not planned; why is in `docs/decisions.md`, "The open-source release".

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

## Using this for a coverage check

Compare `docs/tools.md` and this file with the questions that come up during play. Three kinds of gap are worth reporting:

- a question that no tool would answer;
- a question a tool nearly answers but lacks one filter or one field for (the table "Left out of the features that are built" names the known ones);
- an item under "In the game's files, but in no plan yet" or "Not planned" that is needed often.
