# elite-mcp: every feature, built and planned

**Written:** 2026-12-05, and updated the same day after the owner approved more features (`docs/feature-requests.md`). **Purpose:** a list of everything this server does and will do once all its milestones are finished, so that the features can be checked against what a player actually asks while playing.

## What the server is

`elite-mcp` is a program that runs on the gaming PC and gives Claude tools for answering Elite Dangerous questions. It has two sources of data:

- **Spansh** (spansh.co.uk), a public community database of stations, markets, bodies and systems. The data is reported by players, so it can be hours or days old. Every answer says how old its data is.
- **The game's own journal files** on the PC, which record the player's state: location, ship, materials, cargo, missions and so on. The tools of milestone 2 that read them are built, from `commander_status` to `stored_modules`, and so are `powerplay_status`, `current_system_politics`, `current_system_signals`, `fines_and_bounties`, `trade_log` and `current_market`, added after it; a search that names no system starts from the system the player is in.

Every tool only reads. The server never writes to the game, to Spansh or to any other site. It does not use Inara.

## Status of each feature

| State | Meaning |
|---|---|
| **Built** | Merged and tested, including against the real Spansh. |
| **Being built** | Approved, and its build is running now. |
| **Planned** | In the approved outline. Not yet designed in detail, so the tool names and exact inputs are not fixed. |
| **Not planned** | In no milestone. Listed so that a gap is visible. |

| Feature | Milestone | State |
|---|---|---|
| Find stations by service, material trader, technology broker | 1 | Built |
| Find where to buy or sell a commodity | 1 | Built |
| The whole market of one named station, with the goods it prohibits | After 2, request 4 of the fifth round | Built: every commodity a station found by its name sells or buys, with its category, prices, supply and demand, those that are neither left out and counted, and the goods Spansh lists the station as prohibiting (`station_market`). Spansh has such a list for only some stations; it holds no galactic average price and no black market price |
| Stations by government, type, a commodity they prohibit and the time of their record; a warning when Spansh lists a value the server does not map | After 2, request 5 of the fifth round | Built: `find_stations` filters by `government`, `station_types`, `prohibited_commodity` and `updated_after`, and each row gives the station's government and allegiance and, on a planet's surface, its body; `find_stations`, `find_systems` and `find_bodies` warn when Spansh's list for a filter the search used holds a value the server does not map. Not built: a filter by allegiance, the body an orbital station orbits, and a station's prohibited goods on a row of `find_stations` (`station_market` lists them) |
| Find where a ship or a module is sold | 1 | Built |
| Find planets and moons by material, signals, rings, hotspots, kind | 1 | Built |
| Find systems by faction state, allegiance, security, Powerplay | 1 | Built |
| Minor factions in the searches: every faction of one system; systems a named faction is in, is absent from or controls; stations a named faction controls | 1, request 9 of the second round | Built: every minor faction of one system with its influence, states, government and allegiance and whether it controls the system (`system_factions`); systems by factions that must be present (`factions_present`), absent (`factions_absent`) or in control (`controlling_faction`) in `find_systems`; stations by the faction that controls them (`controlling_faction`) in `find_stations`, every row naming what controls the station. EDSM is not used |
| Powerplay in the searches: systems by the Powers they list, by their role for a pledge and by a station's service; bodies in Powerplay systems | After 2, requests P3, P7 and P8 | Built: systems whose list of Powers holds a given Power, whoever controls them (`powers`), each row showing every Power Spansh lists for the system and, for an unoccupied system, the conflict progress of its leading Powers; systems by their role for a pledge, reinforcement, undermining or acquisition, worked out by the server from Spansh's row and marked on every row (`pledge_role`, `role_power`), the Power being the one the journal says the player is pledged to when none is named; systems with a station that offers a given service (`station_service`), naming the nearest such station; all in `find_systems`; and bodies by the Powerplay state and the controlling Power of their system (`system_power_state`, `system_controlling_power`) in `find_bodies`. Not built: the nearest Fortified or Stronghold system of the Power on each acquisition row, which would take one more search for each row; a conflict threshold, "contested" or "near the threshold", as a filter or a judgement, since Spansh cannot filter or sort on conflict progress and every threshold is the community's, two of them disputed; what a role allows in a system and its merit modifiers, which Frontier states only inside the game and has changed in many updates, and which no source the project may copy from holds; rings on `find_systems`, since Spansh's system record holds none and its systems search ignores a ring filter (`find_bodies` with the two new filters is the nearest thing); the extraction sites and Power conflict zones of other systems, which no source the server reads lists; a filter for two Powers both present, for which Spansh has no shape; several services, or a fleet carrier or settlement as the station, which the probes did not settle; and a sort or a range filter on the control figures, which nothing asked for without a threshold |
| Find stars by kind, scoopable stars, main stars | 1 | Built |
| Volcanism and atmosphere filters for bodies | 1, additions | Built |
| Look up a station by name; keep a search inside one system | 1, additions | Built |
| Distance between two systems, and the least jumps at a range | 1, additions | Built |
| Where the player is, their current ship, its engineering, jump range, power and credits | 2 | Built: where the player is, which ship they fly, and credits (`commander_status`); the ship's modules, engineering, jump range and power, and the last loadout the journals hold of a stored ship named by its id (`ship_loadout`); the route plotted in the galaxy map (`plotted_route`) |
| Materials and cargo the player holds, with caps and stolen flags | 2 | Built: the materials held, with each one's cap and the room left (`materials`); the ship's cargo, with stolen goods, the room left and the legal state (`ship_cargo`) |
| Engineer progress, with rank progress in percent | 2 | Built: the player's stage and rank with each engineer and the percentage toward the next rank, with where each engineer is, how to unlock them and what they work on to which grade (`engineers`) |
| Engineering planner: what is missing for a blueprint and experimental effect, a shopping list for a whole plan, material trader sums, an engineer reference | 2 | Built: what a plan of blueprints and experimental effects takes, entry by entry and in all, with the rolls of each grade, what the player holds and the shortfall, for the ship flown or a stored ship named by its id (`engineering_plan`); the cheapest material trader trade for more of one material from what the player holds, leaving alone what a plan needs (`material_trade`); the engineer reference is `engineers` |
| Missions, ranks, unclaimed bounties and combat bonds | 2 | Built: the player's missions, where each sends them and when each expires (`missions`); the pilot ranks, the progress toward each next rank and the reputation with the superpowers (`commander_ranks`); an estimate of the unclaimed bounties and combat bonds, by faction (`unclaimed_vouchers`) |
| Stored ships, stored modules | 2 | Built: the ships in storage and where each is, with each one's rebuy cost where its last loadout gives one, beside the ship flown (`stored_ships`); the modules in storage, by name, class and rating, with where each is and its engineering (`stored_modules`) |
| Synthesis: what the player can synthesise from the materials held, and how many times | After 2, request 4 of the second round | Built: each synthesis recipe of EDEngineer's list with its ingredients set against the materials held and how many times it can be made, each recipe counted alone, keeping named kinds or those that can be made (`synthesis`). The list is EDEngineer's of March 2024 and is known to lack recipes; which modules a recipe refills and the ship's ammunition, limpets and cargo room are not shown |
| Fleet carrier | none | Not planned (owner, 2026-12-05: the account has no carrier, so there is no real journal line to build or test against) |
| Powerplay pledge, rank and merits; the Powerplay and faction state of the current system; reputation with the superpowers and with the factions there | After 2, requests P1, P2 and P5 | Built: the Power the player is pledged to, their rank and merits, the merits the next rank takes and those of the current weekly cycle (`powerplay_status`); the Powerplay state of the system the player is in, its Powers and whether the player's Power controls it, and its factions with their influence, states and the player's reputation with each, and its conflicts (`current_system_politics`); the reputation with the four superpowers (`commander_ranks`). The weekly assignments and what a rank unlocks are not in the journal, and are not shown |
| The signals of the current system: stations, carriers, conflict zones, extraction sites and signal sources | After 2, request 7 of the second round | Built: the signals the game has listed in the system the player is in, each by the game's type and name with how many of it the game listed at one time, the carriers counted by type with no name, and each unidentified signal source with its kind, threat level, expiry and what spawned it (`current_system_signals`) |
| The fines and bounties on the player, by faction and system | After 2, request 8 of the second round | Built: the fines and bounties on the player as the journal recorded them (`fines_and_bounties`): for the crime lines of the builds before update 4.5.0.0 an estimate by faction and system, less what the payment lines cleared, with its sums; for those of update 4.5.0.0 what each line wrote, jurisdiction by jurisdiction, with no sum, since no source says what those figures mean. Notoriety, crime tiers and where the player is wanted are not shown |
| A log of the player's market trades, with the prices their smuggled goods fetched | After 2, requests 1 and 2 of the fifth round | Built: the player's purchases and sales at commodity markets, newest first, with the totals, the figures and profit of each commodity, and the latest price per commodity and station of each sale the game marked as at a black market, of stolen goods or of illegal goods (`trade_log`). The profit is at the game's own average price paid, and a sale of goods not bought is counted apart. The commodity market the player last opened, read from the game's `Market.json`, is `current_market`'s. Not built: smuggling routes, which goods a station holds illegal, where goods came from, and any black market price but the player's own sales |
| The market of the station the player last opened the commodity market at, from the game's own file | After 2, request 3 of the fifth round | Built: the commodities the station of the last commodity market opened trades, a stock or a demand above 0, in the file's order with every price, stock, demand, level and flag as the game wrote them, those it does not trade left out and counted, the station and its system, when the game wrote the file, and whether the player is at that station now, judged by its market id (`current_market`). The game's mean price, levels and flags, and its undocumented flag `IllegalElsewhere`, are passed on as written: no source says what they mean. Not built: which goods a station prohibits, a black market's prices, and a history of the markets opened |
| Searches start from the player's current system by default | 2 | Built: a search that leaves out `reference_system`, and `system_distance` when it leaves out `from_system`, starts from the system the player is in, read from the journal; the answer says so and how old that position is |
| Licence, install guide, one-click install package | After 2 | Built: the licence (Apache-2.0). Planned: the install guide and package |

The tool names below are provisional. They may change after the owner's hands-on check of milestone 1.

## Part 1: Searches (milestone 1)

### Rules every search follows

- **A search is always "things near a system".** Results are measured from a reference system. The call can name it, or leave it out: the search then starts from the system the player is in, read from the game's journal files on this PC, and the answer says so, when the journal placed the player there and how old that is. The name of that system is then sent to Spansh, as a named system's is; nothing else from the journal is, but the pledged Power's name for a search by Powerplay role that names no Power: `find_systems` then reads the Power the player is pledged to from the journal, sends its name to Spansh, and the answer says so. When the server cannot give that system, because it has no journal folder to read or the journal does not say where the player is, the search does not run, and the answer says why and tells Claude to ask the user for a system. A search that names its system reads no journal file.
- **Distance limit:** optional, in light years. With none, the search covers the whole galaxy.
- **Order:** nearest first. The commodity search is the exception: it puts the best price first unless asked to sort by distance.
- **Page size:** 10 results by default, 25 at most. An answer gives the total number of matches and the next page to ask for. Spansh stops counting at 10,000. The page size must stay the same from page to page: a page starts at the page number times the page size, so a later page asked with another size skips or repeats rows, and the text of `page` says so. The server keeps nothing between two calls, so it cannot tell that the size changed.
- **Names are read as typed.** Commodity, ship, module, material, mineral, kind-of-body, faction-state, Power, volcanism and atmosphere names are matched against Spansh's lists ignoring case, spaces and punctuation, and in no other way: "python mk ii" finds Spansh's "Python MkII" and "multicannon" its "Multi-Cannon", but "Void Opals" does not find "Void Opal", "M-type Star" does not find "M (Red dwarf) Star", and "FSD" does not find "Frame Shift Drive". The server never searches for a name the call did not give. A name Spansh lists that holds an abbreviation, such as "Guardian FSD Booster", is found as typed. A station name is matched ignoring case, and never by a final `s` or an abbreviation, so "Smith Port" does not find "Smiths Port"; when stations carry the name in more than one spelling, every spelling is searched. A system's name is never read by a final `s` either.
- **A name a list lacks is refused, with the names to choose from.** No search is made, and the refusal names every unknown name of the call at once, each as typed. Each has its closest names first: a name that differs from it only by a final `s`, so "Void Opal" comes first for "Void Opals" and "MS-type Star" for "M-type Star"; in a module's name, the name its abbreviation writes out to, so "Frame Shift Drive" comes first for "FSD" and "Frame Shift Drive (SCO)" for "FSD (SCO)"; then the names close in spelling; then the names that share a word with it, so "SCO drive" is offered the drives with "(SCO)" in their names. After the closest names the refusal gives every name of the list, each list once. A list of more than 200 names, which today is the commodity list alone, is held back when between 1 and 25 of its names share a word with the typed name or differ from it only by a final `s`: the refusal then gives exactly those and says how many names the list holds; when none does, or more than 25 do, it gives the whole list, so "LTD" gets every commodity. A refusal stays within the size of one answer: a list that would pass it is left out, with its count of names, and the closest names are still given. An unknown station name gets the closest names Spansh's lookup offers, and an unknown system the names Spansh offers for it.
- **A minor faction's name is read through Spansh's name lookup.** Spansh's search matches a faction's name exactly, capitals included, and its lookup returns up to 1,000 names that start like the words typed, the right one not always first. So the server searches for the names of the lookup that equal the typed name once case, spaces and punctuation are set aside, every spelling of them, and never takes the lookup's first name on trust; no final `s` is dropped and no abbreviation written out. When the lookup offers no such name, the name is searched as typed if some system lists a faction named exactly so, so a name written as Spansh has it is never refused because the lookup's list was cut short. Otherwise it is refused with the lookup's closest names, by spelling and then by shared words, and the search asked for is not made. The first unknown faction ends the call. A faction's name given to a search is sent to Spansh, to its lookup and in the search, an absent faction's too; no faction read from the journal is ever sent.
- **One system only:** any search can be kept inside its reference system. It then returns the stations, bodies or stars of that one system, and the system search returns the system's own facts: security, allegiance, population, controlling faction and Powerplay.
- **A value Spansh no longer lists stops the search with its own text.** Before a search is sent, every value it would carry is checked against Spansh's own list for its field. When a value the server maps, such as a service, is missing from that list, Spansh has probably renamed it: no search is made, and the answer names the value asked for, when the call gave one, and the string Spansh no longer lists, says that the server must be updated before it can ask for this again, and, when it names a value, that the other values are not affected, or, when it names none, that the string is checked on every search of that kind, so none can be made and another value is no way round it. A search from the player's system gives the same text.
- **An empty result is a normal answer.** It comes with a hint that says which limit to relax.
- **Data age:** every result gives when its data was last reported.

### `find_stations` (built)

**Answers:** "Where is the nearest raw material trader with a large pad?" "Is there a Guardian technology broker within 100 ly?" "Where is the nearest Record Cleaner that is not a fleet carrier?" "What services does Jameson Memorial offer?" "Which stations in this system have a shipyard?" "Which stations near Sol prohibit Narcotics?" "Which surface ports near Sol have a criminal government, and on which body is each?"

- **Filters:**
  - The station's name. Capitals do not matter. A misspelt name gets the closest names back. A fleet carrier or a settlement is found by name only when the search also asks for carriers or settlements.
  - Services the station must offer, all of them: Apex Interstellar, bartender, black market, Frontline Solutions, market, material trader, outfitting, Pioneer Supplies, Record Cleaner, redemption office, refuel, repair, restock, search and rescue, shipyard, technology broker, Universal Cartographics, Vista Genomics. The Record Cleaner, which the game's update 4.5.0.0 of December 2026 added, clears the most serious bounties and a ship's notoriety, and is found only in some systems of medium or high criminal security; Spansh lists it under its raw name `UnderworldContact`.
  - Material trader kind: raw, manufactured or encoded.
  - Technology broker kind: Guardian or human.
  - Large landing pad only.
  - In space, on a planet's surface, or either.
  - Greatest distance from the arrival star, in light seconds.
  - Fleet carriers and Odyssey settlements are left out unless asked for.
  - The minor faction that controls the station, by its name (`controlling_faction`).
  - The government of what controls the station, any of those named (`government`): communism, confederacy, cooperative, corporate, criminal, democracy, dictatorship, engineer, feudal, megaconstruction, none, patronage, prison, prison colony, private ownership, theocracy. Criminal is the government the game has shown as Criminal since its update 4.5.0.0, which Spansh and the game's symbol still call Anarchy; anarchy is no government here, and stays `find_systems`' security level of a system with no police. `find_systems` and `system_factions` show Spansh's own word for a government, such as Anarchy.
  - The type of station, any of those named (`station_types`), each Spansh's type name in lower case with `_` for a space, such as `planetary_port` for Planetary Port. Fleet carriers and settlements are no types here: their own switches add them to the types given.
  - A commodity the station prohibits (`prohibited_commodity`), by its name, matched against Spansh's list of prohibited goods ignoring case, spaces and punctuation; a name the list lacks is refused with the names to choose from.
  - The time Spansh last updated the station's record (`updated_after`): at or after a time with its zone, or a date read as the start of that day in UTC, and no later than now, so a record dated in the future is left out. A time later than now, or one the tool cannot read, is refused before anything is read or sent.
- **Each result gives:** station name, system, distance, distance from the arrival star, station type, whether it is a station, fleet carrier or settlement, largest pad, whether it is on a surface, its services, its material trader and technology broker kinds, the government and allegiance of what controls it, each when Spansh gives one the server knows, the government in the words of the filter (`criminal` for Spansh's Anarchy), for a station on a planet's surface the body it is on (`body`), when Spansh names one, what controls it as Spansh names it, and the data's age. What controls a station is most often a minor faction, and can be a name that is no faction of its system, such as the word `FleetCarrier` on a fleet carrier.
- **Limits:**
  - There is no "medium pad or larger" filter, because Spansh cannot answer it reliably. Each result reports the station's largest pad instead.
  - Spansh cannot search stations by the factions present in their system: it ignores that filter. To leave out the systems a faction is in, search `find_systems` with `factions_absent`, then `find_stations` inside a system it returns. What controls a fleet carrier cannot be asked for.
  - Interstellar Factors cannot be asked for: the game's update 4.5.0.0 removed the service. Spansh still lists it on many stations whose data was reported before the update, and a result leaves it out.
  - Since the game's update 4.5.0.0, where a black market is depends on the system's security level and on the criminal factions in it, so a row last updated before the update can list a black market the station no longer has. The description says so; it says nothing of which security levels or factions, nor of a station that gained one.
  - Spansh lists prohibited goods for only some stations, so a station a `prohibited_commodity` search leaves out may prohibit the commodity too. A row does not list the goods a station prohibits; `station_market` does.
  - Allegiance is not a filter: Spansh leaves a station's allegiance out when its faction is independent, so a filter for independent would find almost none. A row without an allegiance does not mean the station has none.
  - Spansh names no body for a station in space, so only a station on a planet's surface has a `body`, and the body an orbital station orbits is not shown.
  - When Spansh's list for the government, material trader or technology broker holds a value the server does not map, a search by that filter says so in `warnings`: stations with such a value are not found by that filter and show no value for it, until the server is updated.

### `find_commodity_markets` (built)

**Answers:** "Where can I buy Tritium cheapest within 50 ly, with at least 1,000 in stock?" "Where is the best place to sell Platinum with a large pad and demand for at least 500?" "Which rare goods can I buy within 30 ly of Lave, and at which stations?" "Where can I buy Lavian Brandy, and is that the station it comes from?"

- **Filters:**
  - One commodity, and whether the player wants to buy it or sell it; or, with `rare_goods` and no commodity, the stations that rare goods come from.
  - Least stock (when buying) or least demand (when selling). A rare goods search takes neither.
  - Greatest age of the market data, up to 365 days: by default 3 days for a named commodity and 30 days for a rare goods search, since where a rare good comes from still answers the question when the market is weeks old.
  - Sort by price or by distance. A rare goods search is nearest first, and a sort by price is refused.
  - Large pad only; in space or on a surface; distance from the arrival star.
  - Fleet carriers and Odyssey settlements are left out unless asked for.
- **Each result gives:** station, system, distance, distance from the arrival star, price per unit, stock or demand, largest pad, station type and kind, and the market data's age. A row of a named commodity also says when Spansh marks the commodity as a rare good (`rare_good`) and when it marks the station as the one that rare good comes from (`home_station`).
- **A rare goods search gives,** for each station, the rare goods that come from it (`home_rare_goods`), at most 4, each with the price the player pays and the supply Spansh last had for it, either of which can be 0, and how many more there are. Spansh marks which goods are rare and where each comes from; the server holds no list of rare goods.
- **Not known:** an allocation limit. Spansh holds none: for a rare good it has the supply, demand and prices it has for any commodity, and what the supply of a rare good means is not known. Frontier has said that each commander has a personal allocation of a rare good; nothing the server reads gives it. To sell a rare good, it is named with intent `sell`; on 2026-12-11 such a search, with fleet carriers and settlements left out, found no station for any of the four rare goods tried, which is what Spansh held that day and not a rule of the game.
- **Limits:** one commodity per call, or the rare goods search. There is no price limit as a filter; results are sorted by price instead.

### `station_market` (built)

**Answers:** "What does Daedalus in Sol buy and sell?" "Which goods are banned at Abraham Lincoln in Sol?"

- **The station is found by its name,** matched as `find_stations` matches a station's name. Fleet carriers and Odyssey settlements are left out unless asked for. When several stations of the kinds searched carry the name, the answer is the one nearest the reference system, and it counts the others; `find_stations` with `station_name` lists them, and naming a system near another one gives that one's market.
- **Each commodity gives:** its name and category as Spansh names them, whether it is for sale and whether it is wanted, the price the player pays and the supply, the price the player is paid and the demand, each as Spansh last had it, and Spansh's marks of a rare good and of the station it comes from. A commodity is for sale when its supply is above 0, and wanted when its demand is 2 or more: Spansh lists a commodity a station sells with a demand of 1, which is no demand.
- **Left out and counted:** the commodities Spansh lists at the station that are neither for sale nor wanted. An entry with no supply may be a good sold out, so the answer never says the station does not trade it.
- **The goods the station prohibits,** as Spansh lists them, at most 25, with how many more there are. Spansh has such a list for only some stations: a station without one is one Spansh lists no prohibited goods for, never one that prohibits nothing, and the answer says so in words.
- **Pages and order:** the commodities come ordered by category and then by name, up to 175 a page, which holds the whole of every market measured; the answer gives how many there are in all and the next page to ask for.
- **Data age:** when the market was last reported, and the whole hours since. The market is shown whatever its age.
- **Not known:** the galactic average price and black market prices, which Spansh does not hold.

### `find_ships_and_modules` (built)

**Answers:** "Which is the nearest station that sells a Python Mk II?" "Where is the nearest 5A frame shift drive?" "Where can I buy a 6A fuel scoop and a 5D life support in one stop, with a large pad?"

- **Filters:**
  - Up to 3 ships and up to 3 modules. A result is one station that sells every one of them.
  - For each module, an optional class (0 to 8) and rating (A to I).
  - Each module by Spansh's name for it. Spansh lists each model of frame shift drive under a name of its own: "Frame Shift Drive" is the plain one, "Frame Shift Drive (SCO)" the one with supercruise overcharge, and "Mk II Supercharge Optimised Frame Shift Drive (SCO)" a third model. A search for one model never finds another, so each model the user may mean is searched for once. A module is named by Spansh's name in full: an abbreviation such as "FSD" is refused with the names to choose from, "Frame Shift Drive" first for "FSD" and "Frame Shift Drive (SCO)" first for "FSD (SCO)".
  - Greatest age of the shipyard or outfitting data: 30 days by default.
  - Large pad only; in space or on a surface; distance from the arrival star.
  - Fleet carriers are left out unless asked for. Odyssey settlements are not searched.
- **Each result gives:** station, system, distance, distance from the arrival star, largest pad, the price of each ship asked for, the matching module offers with class, rating and price (and the mount for a weapon, the ship for armour), and the data's age.
- **Limits:** no price filter. Engineered or pre-engineered modules cannot be searched for. A module is searched for by one model's name; a kind of module, such as every frame shift drive, cannot be. On 2026-12-10 Spansh's module list held none of the modules the game's update 4.5.0.0 added, such as the Scanner Scrambler, so a name of one is refused with the names to choose from until Spansh lists it.

### `find_bodies` (built)

**Answers:** "Which landable bodies within 50 ly have at least 1% Polonium?" "Which bodies have three or more biological signals?" "Where are the nearest Painite hotspots?"

- **Filters:**
  - Up to 3 raw materials, each with a least share of the surface in percent.
  - Surface signals by kind and least count: biological, geological, human, Guardian, Thargoid, other.
  - Up to 2 ring hotspot minerals, each with a least number of hotspots in one ring.
  - Ring type: icy, metal rich, metallic, rocky.
  - Kind of body by name, such as Earth-like world or High metal content world.
  - Landable or not landable.
  - Greatest surface gravity.
  - Kinds of volcanism, any of, such as Minor Water Geysers, Water Geysers or Major Water Geysers. A kind of volcanism comes in three strengths with names of their own, and each one wanted is named.
  - Kinds of atmosphere, any of, such as No atmosphere or Thin Ammonia. A body that can be landed on has no atmosphere or a thin one.
  - Greatest distance from the arrival star.
  - The Powerplay state of the body's system (`system_power_state`), any of exploited, fortified, stronghold and unoccupied.
  - The Power that controls the body's system (`system_controlling_power`), any of those named. Spansh has been seen to name a controlling Power for some systems in the unoccupied state too; asking for `system_power_state` without unoccupied leaves those out.
- **Each result gives:** body name, system, distance, distance from the arrival star, type (planet or star), kind, whether it is landable, gravity, its volcanism and atmosphere, the share of each material asked for, its surface signals, the rings that match with their hotspots, its system's Powerplay state and controlling Power (`system_power_state`, `system_controlling_power`), each where Spansh gives one, and the data's age.
- **Limits:**
  - A body's row holds no list of the Powers present in its system, so a body cannot be searched by a Power that is present without control. That is two searches: `find_systems` with `powers` for the systems, then `find_bodies` inside one of them. Rings cannot be asked of `find_systems`.
  - Only bodies that players have scanned are in the data.
  - About half of all bodies have no volcanism recorded, and a volcanism search does not find those.
  - There is no filter for temperature, terraformable bodies or undiscovered bodies.
  - It does not say which species the biological signals are.
  - When Spansh's list of the Powerplay states of a body's system holds a value the server does not map, a search by `system_power_state` says so in `warnings`: bodies whose system has such a value are not found by that filter and show no value for it, until the server is updated.

### `find_systems` (built)

**Answers:** "Which systems within 30 ly have a faction in Boom?" "Which high-security Empire systems are within 50 ly of Achenar?" "Which nearby systems does a given Power control?" "Which unoccupied systems near Sol list Jerome Archer among their Powers?" "Which systems near me does my Power control?" "Which systems can a Power acquire that have a station with a market?"

- **Filters:**
  - State of a minor faction in the system, such as Boom, Civil War or Outbreak.
  - Minor factions that must all be present (`factions_present`), the minor faction that must control the system (`controlling_faction`), at most 2 different factions between them, and minor factions none of which may be present (`factions_absent`), at most 3. A faction cannot be named both as absent and as present or in control. "Every system a named faction is in" is the search with `factions_present`, page by page.
  - Allegiance: Alliance, Empire, Federation, independent, Pilots' Federation, Thargoid, Guardian.
  - Security: anarchy, low, medium, high, low criminal, medium criminal, high criminal. The three criminal levels came with the game's update 4.5.0.0 of December 2026, which gave them to inhabited anarchy systems; anarchy is now a system with no police, which the game calls un-policed. Spansh gives a system its new level when a player next visits it, so an inhabited system nobody has visited since may still be listed as anarchy.
  - The Power that controls the system. Asked alone, it finds the systems the Power controls in any Powerplay state.
  - Powerplay state: exploited, fortified, stronghold, unoccupied. With a Power, it narrows the Power's systems to those states.
  - The Powers Spansh lists for the system (`powers`), any of those named, whoever controls the system. Spansh's list has been seen to leave out the Power that controls a system, so a Power's own systems are asked for with the controlling Power, not with `powers`.
  - The system's role for a pilot pledged to a Power (`pledge_role`, with the Power in `role_power`): reinforcement, a system the Power controls; undermining, a system another Power controls; acquisition, a system in the unoccupied state whose list of Powers holds the Power. The server works the role out from Spansh's row by that one rule; no data it reads gives the role, and it says nothing of what a role allows in a system. A system in the unoccupied state is never reinforcement or undermining, whatever controlling Power Spansh names for it, as it does for some. Frontier's in-game manual, as players quote it, lets a Power acquire an unoccupied system only inside the control range of one of its Fortified or Stronghold systems, and gives no distance; on 2026-12-11 Spansh's lists fitted the community's figures for that range, 20 ly from a Fortified system and 30 ly from a Stronghold, in every case checked, which is what was seen that day and not a rule the server holds. A role cannot be given with a controlling Power, since the role says who controls the system; acquisition cannot be given with a Powerplay state or `powers`; reinforcement and undermining cannot be given with the unoccupied state, and a Powerplay state or `powers` narrows them. `role_power` without `pledge_role` leaves no system out and marks every row with its role for that Power.
  - With `pledge_role` and no `role_power`, the Power is the one the game's journal says the player is pledged to, as `powerplay_status` reads it. Its name is then sent to Spansh, for undermining as the one Power the search leaves out of those it asks for, and the answer says that the Power came from the journal and when the journal last said anything of the pledge. When the server cannot give that Power, because it has no journal folder to read, the journal does not show the player pledged, or it does not say to which Power, or the pledge cannot be read just then, or when Spansh lists no Power of its name, the search does not run, and the answer says why and tells Claude to ask the user which Power to search for. A search that names its Power, or asks for no role, reads no journal file for it.
  - A service one of the system's stations must offer (`station_service`), one service of those `find_stations` searches by. Fleet carriers, on-foot settlements and stations whose type Spansh does not give do not count.
  - Least population.
- **Each result gives:** system name, distance, allegiance, government, primary economy, security, population, controlling faction, at most 2 factions: those named in `factions_present`, the one `controlling_faction` names, then those in a state asked for, each with its influence, state, active states, government, allegiance and whether it controls the system, the controlling Power, every Power Spansh lists for the system, at most 12, the controlling Power and the Powers asked about kept first if there are more, the Powerplay state with its control, reinforcement and undermining figures, for an unoccupied system the conflict progress of at most 5 of its Powers, those asked about first and then those of the highest progress, the system's role for the Power when a role or a Power was asked for (`pledge_role`), with `station_service` the station that offers it nearest the arrival star, with its distance from the arrival star and largest pad, and how many of the system's stations offer it (`matching_station`, `matching_stations`), and the data's age. A count says how many Powers or entries of conflict progress were left out. The Powerplay figures are Spansh's, from the game, and Frontier documents none of them; the texts give what community tools read them as.
- **Limits:**
  - The faction-state filter matches a faction's main state, not its other active states. Spansh has no filter for the others, so they cannot be searched; a result shows them. The state `None` is a valid state to ask for: it finds systems with a faction in no state.
  - Several `powers` mean any of them: Spansh has no filter for two Powers that must both be present. There is no filter, sort or judgement by conflict progress or by the control figures, and no system is called contested or near a threshold: Spansh cannot filter or sort on conflict progress, and every threshold is the community's. An acquisition row does not name the Power's nearest Fortified or Stronghold system; `find_systems` with the controlling Power and a Powerplay state finds those. What a role allows in a system and its merit modifiers are not shown: Frontier states them only inside the game. Rings cannot be asked for: Spansh's system record holds none; `find_bodies` searches rings by their system's Powerplay. The extraction sites and conflict zones of other systems are in no source the server reads.
  - `station_service` takes one service, and a fleet carrier or a settlement never counts as the station; `find_stations` with `reference_system_only` lists every station of one system.
  - There is no filter by government or by economy. Results show these, but a search cannot ask for them. Nor is there one for a named faction in a given state, or for a faction's government, allegiance or influence.
  - Spansh has no filter for a faction that must be absent, so the server never asks it for one: it makes the search without `factions_absent` and leaves out of the page the systems that list such a faction. A page means what it always means, the rows from page times limit in Spansh's answer, so it can hold fewer rows than the limit, or none, while `next_page` says the search goes on. The answer then gives `systems_scanned` and `systems_dropped`, how many systems of Spansh's answer the page looked at and how many it left out, and `total` counts the systems before any was left out; the hint says whether the scan reached the end of Spansh's answer, and the answer says nothing of the systems after the page.
  - A row shows no pending or recovering states; `system_factions` shows them.
  - When Spansh's list of allegiances, security levels or Powerplay states holds a value the server does not map, a search by that filter, a search by `pledge_role` of reinforcement or undermining among them, says so in `warnings`: systems with such a value are not found by that filter and show no value for it, until the server is updated.

### `find_stars` (built)

**Answers:** "Where is the nearest neutron star that is the main star of its system?" "Which white dwarfs are within 100 ly of Achenar?" "Which systems within 15 ly have a main star I can scoop fuel from?"

- **Filters:**
  - Kind of star, any of: O, B, A, F, G, K, M, brown dwarf, T Tauri, Herbig Ae/Be, carbon (with MS-type and S-type), Wolf-Rayet, white dwarf, neutron star, black hole.
  - Main star only: the star a ship arrives at when it jumps in.
  - Greatest distance from the arrival star.
- **Each result gives:** star name, system, distance, kind, Spansh's exact subtype, spectral class, luminosity class, whether it is the main star, whether fuel can be scooped from it, distance from the arrival star, and the data's age.
- **Limits:**
  - No filter for one exact subtype or spectral class. Results show both.
  - Star mass, radius, temperature and age are not shown.
  - Stars with rings or hotspots are searched through `find_bodies`.

### `system_factions` (built)

**Answers:** "Which minor factions are in Sol, and which of them controls it?" "Which factions are in the system I am in, and what states are they in?"

It is not a paged search: it lists the factions of one system, named or, when left out, the system the player is in, read from the game's journal files as for a search; that system's name is then sent to Spansh, and no faction's.

- **Each answer gives:** the system, its controlling faction, and every minor faction Spansh lists for it, the faction of most influence first: its name, influence in percent, main state, active, pending and recovering states, government, allegiance, and whether it controls the system. No faction is left out and no list is cut short. A system nobody lives in has no factions, and the answer says so.
- **Data age:** `updated_at` and `age_hours` are those of Spansh's whole record of the system. Spansh gives one time for the record and none for its factions, so the answer cannot say how old the faction data itself is. The same holds for the factions in a row of `find_systems`.
- **Limits:**
  - The data comes from Spansh alone; EDSM is not used.
  - The player's own reputation with the factions is `current_system_politics`'s, for the system the player is in.

### `system_distance` (built)

**Answers:** "How far is Colonia from Sol, and how many jumps is that at 60 ly a jump?" "How far is Achenar from Sol?" "How far is Colonia from where I am?"

It is not a search: it measures between two systems, the first of which may be left out for the one the player is in, so the rules above about distance limits, order, pages and data age do not apply to it. A system's coordinates do not change.

- **Inputs:**
  - The two systems, each by its exact name. The first, `from_system`, may be left out: the distance is then measured from the system the player is in, read from the game's journal files as for a search, and that system's name is sent to Spansh. A misspelt name gets the closest names back, with the input it came from.
  - The ship's jump range in light years, optional and at least 1 ly.
- **Each answer gives:** the two systems' names as Spansh spells them, the straight-line distance in light years, and, when a jump range is given, the least number of jumps of at most that range. When the first system was left out, it also says that it is the player's, when the journal placed the player there and how old that is.
- **Limits:**
  - It is not a route. A real route goes from star to star, so it can take more jumps; a neutron star or white dwarf boost makes a jump longer than the range, so a boosted route can take fewer. The game's galaxy map plots the real route.
  - It knows nothing of fuel or refuelling stops.
  - It measures between systems only. For a station or a body, name its system.

## Part 2: Player state (milestone 2, built)

This milestone reads the game's journal files, so that the player no longer has to paste screenshots of their inventory. Its plan is [`plan-milestone-2.md`](plan-milestone-2.md). The list below is what the outline and the additions approved on 2026-12-05 commit to, in the order it expected to build them. Every step is built: the tools `commander_status`, `ship_loadout`, `plotted_route`, `materials`, `ship_cargo`, `engineers`, `engineering_plan`, `material_trade`, `missions`, `commander_ranks`, `unclaimed_vouchers`, `stored_ships` and `stored_modules` answer steps 1 to 6, and their sections follow the list; step 7 is how the searches of Part 1 start. `powerplay_status` and `current_system_politics`, which answer the Powerplay requests of `docs/feature-requests.md` (P1, P2 and P5, with the reputation in `commander_ranks`), follow them.

1. **Where the player is, and their current ship.** Current system, body and station; whether docked, landed or on foot; credits; the current ship with its jump range. For each module: its blueprint, grade, progress within the grade and experimental effect. Power used against power available. The route plotted in the galaxy map, with the number of jumps and each star's class.
2. **Materials and cargo.** Counts of raw, manufactured and encoded materials, with the cap of each and the room left; the ship's cargo, with stolen items marked; the player's legal state.
3. **Engineering progress.** Which engineers are known, invited or unlocked, at what rank, and how far through the rank in percent.
4. **The engineering planner.** See the next section.
5. **Missions and ranks.** Active missions; pilot ranks and their progress; unclaimed bounties and combat bonds since the last redemption.
6. **Fleet.** Stored ships and where they are; stored modules. The fleet carrier is left out (owner, 2026-12-05).
7. **Searches default to the current system.** Every search in Part 1 can leave the reference system out and start from where the player is, and `system_distance` its first system. Built; see the rules every search follows, in Part 1.

The outline also has the server read the files for the Odyssey ship locker and backpack. No step above names a tool for on-foot inventory yet.

### `commander_status` (built)

**Answers:** "Where am I right now, and am I docked?" "How many credits do I have?" "What ship am I flying?"

It reads the game's journal files on this PC and changes nothing. It calls no outside service.

- **Inputs:** none.
- **Each answer gives:**
  - The commander's name.
  - The system the player is in, and when the journal last said so; the body, and the station when the player is docked at it or on foot in it, with the station's type.
  - Whether the ship is docked or landed and whether the player is on foot, from the journal's events.
  - The ship: its type, by the display name the journal gives, and the game's code for it; its name, when the player has named it; its ident, the player's own or the one the game gave the ship; the game's id for it. A ship the player has not named has no name in the answer, and nothing is listed as not known for it. It stays the ship while the player is on foot, in the SRV, in a taxi or in a fighter.
  - Credits, with when the game wrote them and where from: the balance written at the last login, or a newer one the running game wrote.
  - The legal state, while the game is running: the game's own word, passed on unchanged. The server knows nine words, `Clean`, `IllegalCargo`, `Speeding`, `Wanted`, `Hostile`, `PassengerWanted`, `Warrant`, `Allied` and `Thargoid`: Frontier's journal manual lists the first seven, and `Allied` and `Thargoid` are in the community's documentation of the journal. Neither says what any of them means, so the server explains none. The game writes one word at a time, so a passing one such as `Speeding` takes the place of the word before it. What has been seen, not a rule: the game has written `Allied` while the player was in systems their own Powerplay power controls, and `Hostile` while the player was in a system another Powerplay power controls, with no sign in the journal that the player was wanted there. A word the list lacks is still passed on, with a warning that it is not on the server's list; an empty word is listed as not known.
  - What every state answer carries: `as_of`, the time of the newest journal line the server has read, and `age_seconds`, how long ago that line was written, which is the age of the line and not of the answer: every call reads what the game has written since the call before, so an `as_of` that has not moved between two calls means the game has written nothing in between; whether the game is closed, starting or open; whether a login is still arriving; each part that is not known, with why and, where there is one, what makes the game write it; warnings, of which one that says a part may be out of date ends with what the player can do in the game to refresh it, in the same words as for that part when it is not known; and where the data comes from. When the newest journal file read comes from a newer update of the game than the one the server was last checked against, today 4.5.0.0, every state answer carries one more warning: what the server knows of engineers, blueprints, modules and the game's rules may no longer match the game, while what the answer read from the journal is as the game wrote it. A hotfix of the checked version, which changes only the fourth number, gives none, and nothing the player does in the game ends it: it ends when the server has been checked against the new update.
- **Limits:**
  - The answer is as fresh as the journal. The game writes some things only at login, so credits are as of the last login unless the game is running.
  - `open` can also be a game that crashed, because a crash writes no closing line.
  - It looks back at most 180 days of journal files. What is not found is left out of the answer and listed as not known, never shown as empty.
  - Only the live galaxy is read, and only the commander who logged in last is shown.
  - A bounty or a fine on the player is not shown here; `fines_and_bounties` reports what the journal recorded of them.
  - The ship's modules, jump range and power are `ship_loadout`'s.

### `ship_loadout` (built)

**Answers:** "What engineering does my frame shift drive have, and how far through its grade is it?" "Which of my modules are not engineered yet?" "How much power do my modules draw, against what my power plant gives?" "What is my ship's jump range?" "What would it cost to rebuy my ship?" "How much ammunition do my weapons have?" "What is fitted to my ship in storage?"

It reads the game's journal files on this PC and changes nothing. It calls no outside service.

- **Inputs:**
  - Up to 10 modules to list in full, each by its slot, its kind or a model's full name, matched loosely. A kind's own name finds every module of that kind, whatever its model and whatever else is fitted: "frame shift drive" finds a plain drive and one with supercruise overcharge alike, "shield generator" a plain, a bi-weave and a prismatic one, and "pulse laser" every pulse laser fitted, the Disruptor too. A model's full name that is no kind's own name, such as "Bi-Weave Shield Generator", finds that model alone. A name or a kind may differ from the table's by a final `s`, so "pulse lasers" finds them too. "FSD" is read as the kind Frame Shift Drive, and never as the Guardian FSD Booster or the FSD Destabiliser Mine Launcher, whose names hold the word; inside a longer name it is read as those words too, so "FSD interdictor" finds the Frame Shift Drive Interdictor. A word that several kinds of module share finds the modules of all of them: each limpet controller is a kind of its own, and "limpet controller" finds every one fitted, of whatever kind; a kind's own name finds that kind alone, so "cannon" finds the cannons and no other kind whose name holds the word. A name that matches nothing gets the closest names back. Left out, every module is listed without its modified values.
  - Which modules to list: any, only the engineered ones, or only those not engineered.
  - Modules listed in full leave none of the ship's figures out: the jump range, masses, capacities and power come with them as without them.
  - `ship_id`, which may be left out: the id of one of the player's ships, as `stored_ships` gives it for each stored ship and for the ship flown, to report that ship in place of the ship the player flies. A ship is named by its id alone, never by its name, ident or type, and 0 is an id like any other, so leaving `ship_id` out and giving 0 are different calls. The id of the ship flown gives the same answer as leaving it out. An id that is not one of the player's ships, such as that of a ship that was sold, is refused, with where to find the ids; so is an id the server cannot place because the journals of the look-back do not hold both the ship flown and the game's list of stored ships.
- **Each answer gives:**
  - The ship: its type, the game's code for it, its name when the player has named it, its ident, the player's own or the one the game gave the ship, and the game's id for it. A ship the player has not named has no name in the answer.
  - When the game last wrote the ship's loadout and, when a module changed after that, when.
  - The game's own figures from that loadout: the MAX jump range (no cargo, and fuel for one jump only), the unladen mass, the cargo capacity and the two fuel tanks.
  - The rebuy cost the game wrote with that loadout, as of that loadout. Nothing works a rebuy cost out, so a module changed since is not in it, and the answer says when that is. The game has been seen to write a rebuy cost of 0 with the first loadout of a ship and a cost above 0 with the next, so a 0 is passed on as written, with a note that says so and what makes the game write the next loadout; nothing calls it no rebuy cost. A loadout that gives no rebuy cost has it listed as not known.
  - Power: what the power plant gives, from its engineering or from the stock figure for its code; what the modules draw, from the game's `ModulesInfo.json`, with and without the weapon hardpoints; when the game wrote that, and whether it may be out of date. The file lists the modules of the right-hand modules panel and gives no figure for some of them, as it has been seen to give none for hull and module reinforcement packages: a module listed with no figure adds nothing to the draw, and is shown with no power draw of its own. The game writes that file only when the modules panel is opened and a figure has changed, so at the start of a session it is often from an earlier one: the server reads the journals back to the time the file was written to tell which ship it was written aboard and what changed since. A file the journals show was written while the player's ship was another than the one flown now is not used, and the answer says why the draw is left out and how to get this ship's. The draw is called possibly out of date when a module changed, or the player left the ship for another and came back, after the file was written, and when the journals on the PC do not show the player's ship at that time, because a change cannot then be ruled out. The SRV and a fighter have a modules panel too, and the game writes the same file from it; a file that is not possibly out of date and does not list the ship's own power plant was written in another vessel, so it is not used either, and the answer says why the draw is left out and how to get it.
  - Each module that is not cosmetic: its slot and kind of slot, its English name, class, rating and mount, the game's code, whether it is on and its priority, its power draw, its ammunition in its clip and in its hopper where the loadout gave them, and its engineering: the engineer, the blueprint by the journal's own name and by its English name on that kind of module, the grade, the progress through the grade in percent, and the experimental effect. The modified values for the modules asked for.
  - The ammunition is what the game wrote with the loadout, not the count now: the game writes no loadout when ammunition is used or bought, and a note says so whenever a module listed has some. A module that entered its slot after the loadout has none, and the answer lists it as not known. A passenger cabin shows none: the journal's documentation says the figure the game writes there for a cabin is its number of places.
  - How many cosmetic slots are left out, and what every state answer carries.
- **A stored ship, by its id:** the answer is the ship as `stored_ships` shows it, and its last loadout the journal files inside the look-back of 180 days hold, with every module change logged while it was flown since and none after, through the same mapping as the ship flown's, so with its rebuy cost and ammunition as that loadout gave them. It says the ship is in storage, `ship_in_storage`, and when the game wrote the loadout. It gives the power plant's capacity and no power draw: the game keeps one `ModulesInfo.json`, written for the ship the player is aboard, so the draw is listed as not known, with why, no module has a draw of its own, and no warning about that file is given. A stored ship with no loadout in the journals of the look-back has its loadout listed as not known. To answer, the server reads every journal file inside the look-back, as `stored_ships` does, so the answer does not depend on what was asked before; each stored ship's answer is checked against a full read of the look-back, over the owner's real journals.
- **How it keeps the loadout:** the game writes no loadout after an engineering roll, and none while the outfitting screen stays open. So the server takes the game's last loadout and applies every roll, purchase, sale, swap, store and retrieval since. What such a line does not say is listed as not known, never guessed: the engineering of a module bought, the experimental effect and modified values of a module retrieved, and whether a module that entered a slot is on, with its priority and its ammunition. The rebuy cost and the ammunition stay those of the last loadout: no line reports them between two loadouts. Each loadout the game writes later is checked against the one the server held, over the owner's real journals. In that check, a slot the server held with a module of a kind the game has removed, which a loadout of the removing update or a later one leaves empty, is set aside and counted as `removed_kind`, because the game takes such a module without writing a line; any other slot that differs still fails the check.
- **Limits:**
  - No laden jump range is worked out, nor any other figure of the build the game does not state itself. No sum of the ammunition in a clip and a hopper is given, and nothing follows the ammunition between two loadouts.
  - The modules of the four kinds the game's update 4.5.0.0 added, the Scanner Scrambler, the Manifest Scan Neutraliser, the FSD Destabiliser Mine Launcher and the Emissions Sink Stabiliser, are named as any other, from EDDI's rows. A module of the update that no source read has a row for yet, such as the Rapid Plasma Accelerator, is shown by its code, as the next line says.
  - The power draw is as fresh as the last time the player opened the right-hand modules panel, and the file does not say which modules are switched on. A stored ship gets none, also when the file was last written aboard it.
  - A stored ship's loadout is as old as the last time the player flew it inside the look-back. A ship that was sold is no longer the player's, and its loadout is not shown, though the journals still hold it.
  - A blueprint the server's blueprint table does not know is shown by the journal's own name alone, such as `FSD_LongRange`, with a warning.
  - A module whose code the server's tables do not know is shown by its code, with a warning.

### `plotted_route` (built)

**Answers:** "How many jumps are left on my plotted route, and which stars on it can I scoop fuel from?"

It reads the route plotted in the game's galaxy map from the game's `NavRoute.json` on this PC, and changes nothing. It is not a route planner.

- **Inputs:** a page size, 25 stops by default and 100 at most, and the page. The page size must stay the same from page to page, as in the searches.
- **Each answer gives:** whether a route is plotted and when; its destination; whether the player's system is on it; the jumps left and their total length in light years; how many stars ahead a ship can scoop fuel from; and one page of the stops ahead, each with its system, the class and kind of its arrival star, whether it is scoopable, and the length of the jump to it.
- **Limits:**
  - The star class is that of the star the jump arrives at; the system's other stars are not listed.
  - A route can be from an earlier session; the answer says when it was plotted.
  - When the player is not on the route, it was plotted from elsewhere: no jumps left are given, and the stops are the whole route.

### `materials` (built)

**Answers:** "How much Arsenic do I have, and how much more can I hold?" "Which of my materials are at their cap?" "Which grade 5 encoded materials do I have?"

It reads the game's journal files on this PC and changes nothing. It calls no outside service.

- **Inputs:**
  - Up to 20 materials to list, each by its English name or the game's symbol, matched loosely. The English name is the one the game displays, and a name typed with an `s` too many or too few on a word still finds its material. A material named is listed even when the player holds none. A name that matches nothing gets the closest names back. Left out, every material the player holds at least one of is listed.
  - Only one category: raw, manufactured or encoded.
  - Only one grade, 1 to 5.
  - Only the materials the player can hold no more of.
- **Each answer gives:**
  - When the game last wrote the full list of materials, and how many later lines the counts include.
  - For each material: its English name and the game's symbol, its category and grade, how many the player holds, its cap, the room left under the cap, whether it is at its cap, and whether a material trader deals in it.
  - How many materials are listed, and what every state answer carries.
- **How it keeps the counts:** the game writes the full list only at a login. Between two lists the server applies every line that adds or spends materials: a collection, a discard, a trade, the ingredients of an engineering roll, a contribution to an engineer, a synthesis, a technology broker's unlock, a research donation and a mission's reward. After each line every count it touched is clamped, never below zero and never above the cap, because the game logs a collection in full even at the cap. Each list the game writes at a later login is checked against the counts the server held, over the owner's real journals.
- **What the game does not log:** the game writes no journal line for the materials of a Powerplay rank reward, which it calls a care package (seen on the build PC on 2026-12-06). Nothing can be applied for one, so the counts leave such materials out until the game writes its next full list, at the next login; going to the main menu and back into the game is a login. The description says so always. An answer also carries a warning when the player's Powerplay rank changed since the list, because a rank reward may then have been claimed; a reward claimed in a later session than the one the rank changed in gets no warning. No answer says that a reward was claimed, nor how much is missing: the server can know neither. `engineering_plan` and `material_trade` say the same and carry the same warning, since they read the same counts. The check of each later list against the counts held allows one thing for it: when a Powerplay line of the commander came since the list before, as it does at every login of a pledged commander, a count the list holds above the count held is counted as a gain the game did not log, and the list still agrees. A count below the one held still fails the check.
- **Limits:**
  - A cap is worked out from the grade: 300, 250, 200, 150 and 100 for grades 1 to 5. A material whose grade is in doubt, such as some of the newer Thargoid materials, has no cap, and the answer gives the reason.
  - A material whose symbol the server's table does not know is shown by its symbol, with a warning and no cap.
  - What a material trader gives for what is `material_trade`'s.

### `ship_cargo` (built)

**Answers:** "What is in my cargo hold, and how much room is left?" "Is any of my cargo stolen, and am I wanted?" "Am I carrying any Powerplay goods?"

It reads the game's journal files and its `Cargo.json` on this PC, and changes nothing. It calls no outside service.

- **Inputs:** none.
- **Each answer gives:**
  - When the cargo was written, and whether it is the game's `Cargo.json` or the last journal line that listed the hold.
  - Each kind of goods, the largest first: its name, as the game wrote it in its own language, or else its code; the game's code; its tons; how many are stolen; whether it is for a mission; and whether it is a Powerplay good, that is, whether its code is on the list of Powerplay goods the server bundles. At most 100 kinds; the answer counts the kinds and tons left out.
  - The tons in the hold, the hold's capacity from the ship's last loadout, with when the game wrote it, and the room left.
  - The units of Powerplay goods in the hold, of every kind, those left out included.
  - The stolen units in all, and the player's legal state, the game's own word, passed on unchanged, as in `commander_status`.
  - What every state answer carries.
- **Limits:**
  - It is the ship's hold, never the SRV's. When the game's file lists the SRV's hold, the ship's cargo is the last journal line that listed it, with a warning.
  - The capacity is as old as the ship's last loadout.
  - The legal state is known only while the game runs. The server explains none of its words, and says only what has been seen of `Allied` and `Hostile`, as `commander_status` does.
  - The one table of commodities bundled is the list of Powerplay goods: the codes of the commodities of the game's Powerplay category in EDDI, a community tool. It names no English name, so goods the game writes no display name for are shown by their code. The list says neither which Power a good belongs to nor what it is for, and may hold goods the game no longer hands out; the tool says so, and does not judge whether carrying such goods is a risk where the player is. A row is marked by its code alone, and the code the game writes in the hold for a Powerplay good has not yet been seen in a journal: if a Powerplay good's row is not marked, its code is the row to add to the table.

### `engineers` (built)

**Answers:** "Which engineers have I unlocked, and at what rank?" "How far am I from rank 5 with Felicity Farseer?" "Where is The Dweller, and how do I unlock them?"

It reads the player's progress from the game's journal files on this PC, and the rest from two tables bundled with the server. It changes nothing and calls no outside service.

- **Inputs:**
  - Up to 5 engineers to list in full, each by name, matched loosely; a nickname in quotes may be left out. A name that matches no engineer gets the closest names back. Left out, every engineer of the game is listed in short rows.
  - Only the engineers at one stage: not met, known, invited, acquainted, unlocked or barred. Not met is an engineer the journal has never named.
  - Only the engineers who work on one kind of module, such as frame shift drive, matched loosely, each with the highest grade they offer on it. The kind may differ from its name by a final `s`, and "FSD" is read as frame shift drive. The word must name one kind: one that several kinds share, such as limpet controller, is refused with the kinds it names. A kind that matches nothing gets the closest names back. A kind the game has removed, today the Kill Warrant Scanner, removed in update 4.5.0.0, is refused with the removal: no engineer works on it now. A kind whose engineering the server does not know, today the Scanner Scrambler, the Manifest Scan Neutraliser, the FSD Destabiliser Mine Launcher and the Emissions Sink Stabiliser, added in update 4.5.0.0, is refused too, with no closest names: the server's tables hold no engineer and no blueprint for it, and the server does not know whether it can be engineered. No answer says that no engineer works on such a kind.
  - The inputs narrow the list together.
- **Each answer gives:**
  - When the game last wrote the full list of the player's progress.
  - For each engineer, in name order: the name; the player's stage, with when the journal set it; the rank, once the journal has given one; the percentage toward the next rank, with when the game wrote it, while it is known; the system of the workshop; whether the engineer works on suits and hand weapons rather than ships; and the reason, when the table holds the row in doubt. With a kind of module asked for, the highest grade the engineer offers on it, and the reason when that is in doubt.
  - For an engineer named, also: the body and base, how the player learns of them, what earns the invitation, what unlocks them, and each kind of module they work on with the highest grade, each with its reason when in doubt. A kind the game has removed is left out, and so is a warning about it.
  - How many rows, and what every state answer carries.
- **How it keeps the progress:** the game writes the full list at every login, and between logins a line for one engineer that says only what changed. A list replaces everything held; a single line sets what it gives and keeps what it leaves out. Each list the game writes at a later login is checked against the progress the server held, over the owner's real journals.
- **Limits:**
  - The percentage is the figure the game last wrote, normally at the last login. After the rank rises it is absent until the game writes it again.
  - The game can send an invitation with no line of its own, so a stage can be one step behind the game until the next login.
  - Pinned blueprints cannot be known: the game writes no line for pinning.
  - On-foot engineers are listed with the player's progress, not with what they offer.
  - An engineer whose id the table does not know is shown by the name the journal gives, with a warning.
  - The kinds of module the game has removed come from one list in `gamedata`, each with the update that removed it, from Frontier's update notes; the description names them from it. The tables keep every row of a removed kind, because journal lines inside the look-back still name its modules.
  - The kinds whose engineering the server does not know come from a second list in `gamedata`, each with the update that added it; the description names them from it. No source read says whether an engineer works on them or which blueprints they take, so the server's tables have their modules and no engineer or blueprint for them. A kind leaves the list when a source settles its engineering.
  - No blueprint is named: which engineer offers which blueprint to which grade is the engineering planner's.

### `engineering_plan` (built)

**Answers:** "What am I missing to take my frame shift drive to grade 5 Increased Range with Mass Manager?" "I want grade 5 Dirty Drive Tuning with Drag Drives on my thrusters and grade 5 Overcharged on my power plant. What do I need in all, and how many rolls?" "What would it take to engineer a frame shift drive to grade 5 Increased Range with Felicity Farseer?" "What would it take to finish the engineering of the frame shift drive on my ship in storage?"

It reads the ship's loadout, the materials the player holds and the player's ranks with the engineers from the game's journal files on this PC, and the recipes from two tables bundled with the server: blueprints, from EDDI, and experimental effects, from EDEngineer. It changes nothing, calls no outside service and stores nothing: the plan is passed with each call.

- **Inputs:** `ship_id`, which may be left out, as `ship_loadout` takes it: the plan is then for the ship of that id, such as a stored ship, and each fitted module of the plan is a module of that ship, as its last loadout the journals hold gives it, with every module change logged while it was flown since. The materials and the ranks with the engineers stay the player's, whatever the ship. An id that is not one of the player's ships, or that the server cannot place, is refused with the words `ship_loadout` uses, before any entry's module, blueprint or engineer is looked up. And a plan of 1 to 11 entries. Each entry gives:
  - The blueprint, by its English name, matched loosely; by words of that name that fit no other blueprint of the module, so "Increased Range" finds "Increased FSD Range"; or by the journal's name.
  - The grade to reach, 1 to 5, finished.
  - Either a module fitted to the ship the plan is for, by its slot, its kind or a model's full name, read as `ship_loadout` reads it, or a kind of module that is not fitted. A fitted module starts from the engineering it has; a kind of module starts from nothing. A kind's own name finds the fitted modules of that kind whatever their model, so "frame shift drive" finds a ship's one drive with supercruise overcharge. The entry is one module: a word that finds several fitted modules is refused with their slots, and a slot names one; and a kind of module that is not fitted must be one kind, so a word several kinds share, such as limpet controller, is refused with the kinds it names.
  - Optionally an experimental effect, an engineer, and a label of up to 40 characters.
  - A name that matches nothing, or a blueprint or effect of another kind of module, gets the names to choose from back. An engineer who does not offer the kind of module to the grade gets the engineers who do. A grade above the blueprint's own top grade is refused with the top grade. An entry on a kind of module the game has removed, today the Kill Warrant Scanner, whether named as a kind or found as a fitted module, is refused with the removal: it cannot be engineered. An entry on a kind whose engineering the server does not know, today the four kinds update 4.5.0.0 added, the Scanner Scrambler, the Manifest Scan Neutraliser, the FSD Destabiliser Mine Launcher and the Emissions Sink Stabiliser, named as a kind or found as a fitted module, is refused before its blueprint is looked up: the server's tables hold no engineer and no blueprint for it, and it does not know whether it can be engineered; the answer asks for the call again without the entry, and never says that no engineer works on it. The description names these kinds. `material_trade` refuses both in a plan the same way.
- **Each answer gives:**
  - For each entry: its label, the module and its slot, the blueprint's English name and the target grade; the engineer, whether assumed, whether unlocked and the player's rank; where it starts, from the loadout or from nothing; for each grade still to do, its rolls, whether the rank must rise first, its materials and any Merc Coin; the experimental effect, with its roll and materials or that it is already applied; the rolls in all; and notes, such as that a blueprint in place is replaced.
  - For the whole plan: each material's need, what the player holds, the shortfall, the cap and whether the need is above it, and which entries use it, the largest shortfall first; the rolls in all; the Merc Coin in all; how many materials are short; the note on moving up early when it applies; and, when a grade is above the player's rank with the engineer, a note that the totals leave out the rolls that raise the rank, and their materials, so the plan can take more than they say. No estimate of those rolls is given.
  - A warning for each row of a table in doubt that the plan uses, and for each grade or effect with no agreed recipe, which the totals leave out; and what every state answer carries.
  - With `ship_id` only: the ship the plan is for, with its name and ident, which then leave the PC with the answer; when the game wrote that ship's loadout, `loadout_as_of`; and `ship_in_storage` for a stored ship. A loadout that is not known is listed as not known, whether or not an entry names a fitted module.
- **How it counts:** a grade takes 5 − rank + grade rolls with the engineer, and each roll spends the grade's recipe once; the grade a fitted module stands at takes only the rolls it has left. An experimental effect is one roll with its own recipe. With no engineer named, the highest-ranked unlocked engineer who offers the kind of module to the grade is assumed; with none unlocked, the entry is still planned and lists who offers it. A grade above the player's rank is counted at the lowest rank that allows it. The total is the full path, every grade finished before the next; the game may let the player move up one roll early on a grade of four or five rolls, and the answer says so. Every recipe the game spent in the owner's real journals is checked against the tables, and every roll's rise in progress against this rule.
- **Limits:**
  - What the player holds can be short of what the game shows by the materials of a Powerplay rank reward, which the game does not log, as `materials` says; the description says so, and the answer carries the same warning.
  - When an entry names a fitted module and the loadout of the ship the plan is for is not known, no plan is given, and the answer says how to make the game write it. When the materials are not known, only the needs are given; when the player's progress with the engineers is not known, the plan is counted as if none were unlocked, and each entry's note says so.
  - The blueprints of 2026 have a recipe only where two sources agree, and are marked in doubt; a grade with no agreed recipe is never guessed.
  - Merc Coin is shown and not compared with what the player holds, which the server cannot read.
  - How many rolls raise a rank is not known, so the totals leave out the rolls that raise it, and the answer says so in a note beside them whenever a grade must wait for the rank. No trade at a material trader is proposed: `material_trade` works one out, and takes the same plan.
  - Ship modules only: not suits or hand weapons.

### `material_trade` (built)

**Answers:** "I need 10 more Datamined Wake Exceptions. What is the cheapest trade from what I hold?"

It reads the materials the player holds from the game's journal files on this PC, and, when a plan is passed, the ship's loadout and the player's ranks with the engineers too. It changes nothing, calls no outside service and stores nothing.

- **Inputs:**
  - The material wanted, by its English name or the game's symbol, matched loosely; a name with an `s` too many or too few on a word still finds it, as in `materials`. A name that matches nothing gets the closest names back.
  - How many more units are wanted, 1 to 300, the largest cap a material has.
  - Optionally an engineering plan, in the form `engineering_plan` takes. The trade then leaves alone what the plan needs. That plan is for the ship the player flies: a fitted module of it is a module of that ship, and the tool takes no `ship_id`, as its description says.
- **Each answer gives:**
  - The material wanted: its name, symbol, category and grade, how many the player holds, its cap and the room left; and which kind of material trader deals in it.
  - The count asked and the count the options are worked out for, which is smaller when the room under the cap is.
  - Up to 10 options, each paying with one material: what it pays with, how many units it pays and gets, whether that is the whole count, the trader's batch, how many the player holds of it, how many are kept for the plan, and how many are left after. Options that give the whole count come first, the cheapest first, then those that give part of it, the most first; the answer counts the options left out.
  - When there is no option, why: no trader deals in the material, its grade is in doubt, the player is at its cap, or nothing held, less what the plan needs, pays for one batch that fits under the cap.
  - When a plan is passed and a grade of it is above the player's rank with the engineer, a note that what is kept for the plan leaves out the materials of the rolls that raise the rank, so the plan can need more of a material than is kept for it.
  - A warning for each material it shows whose row is in doubt, and what every state answer carries.
- **How it counts:** a material trader deals in one kind of material, raw, manufactured or encoded. One grade up costs 6 for 1, one grade down gives 3 for 1, and another group of the same kind costs 6 for 1 at the same grade; the factors multiply, and a trade is made in whole batches of that rate in lowest terms. An option pays with one material alone: the fewest batches that give the count, or the most that fit under the cap, or the most the player can pay for. Its cost counts every unit paid as the grade 1 units it would take to trade up to it within a group, and the cheapest comes first; between two of one cost, the one that pays fewer units, then by name. No option spends a material below what the plan passed with the call needs.
- **Limits:**
  - What the player holds can be short of what the game shows by the materials of a Powerplay rank reward, which the game does not log, as `materials` says; the description says so, and the answer carries the same warning.
  - When the materials held are not known, no trade is given; when a plan names a fitted module and the game has not written the ship's loadout, what the plan needs cannot be worked out, so no trade is given either. Each answer says how to make the game write what is missing.
  - A trade that pays with two materials, or a chain of trades, is not worked out.
  - Where the nearest trader is, is `find_stations`'s.
  - What to trade for is not worked out from a plan: `engineering_plan` gives the shortfall, and the trade is asked for one material at a time.

### `synthesis` (built)

**Answers:** "What can I synthesise right now, and how many times each?", "How many FSD injections can I make?" and "Can I synthesise ammunition for a Guardian gauss cannon?"

It reads the materials the player holds from the game's journal files on this PC, and the recipes from a table bundled with the server. It changes nothing, calls no outside service and stores nothing.

- **Inputs:**
  - Optionally up to 10 kinds of synthesis, such as FSD Injection, to list only their recipes. A name finds the kind of that name, ignoring case, spaces, punctuation and a final `s` on a word, or else every kind whose name holds its words in their order, so SRV finds the three SRV kinds. A name that finds no kind is refused with the name of every kind, the kinds the list is known to lack, and that the server holding no recipe for it does not mean that it cannot be synthesised.
  - Optionally, only the recipes that can be made at least once.
- **Each answer gives:**
  - When the game last wrote the full list of materials, and how many later lines the counts include.
  - Each recipe kept, by kind and then basic, standard and premium: its kind, its grade, EDEngineer's text for what it gives where it names one, each ingredient with how many one synthesis needs, how many the player holds and, where that is fewer, how many are missing, and how many times the recipe can be made.
  - A note that each recipe is counted alone, and a note on whose list the recipes come from and what it lacks.
  - A warning for each recipe shown on which the sources disagree, for each material shown whose row is in doubt, and what every state answer carries.
- **How it counts:** a recipe can be made as many times as its scarcest ingredient allows: for each ingredient, what is held divided by what one synthesis needs, rounded down, and the smallest of those. Each recipe is counted alone, from everything held, so two recipes that share a material cannot both be made that many times; the answer says so in a note, and no count across recipes is given.
- **Limits:**
  - The recipes are EDEngineer's list, 65 recipes of 23 kinds, which froze in March 2024. Another source lists recipes for seven kinds it lacks (Caustic Sinks, Configurable Explosive Munitions, Configurable Small Calibre Munitions, Mining Rig, Nanite Munitions, Seismic Charge Munitions and Sub-Surface Displacement Munitions), and whether the game's update 4.5.0.0 added any is in no source read. So the server's list holding no recipe for something does not mean that the game has none, and no answer says that something cannot be synthesised. EliteDangerousCore's fuller list is not copied: its upstream cannot be read, and its own comment names Inara as its origin.
  - The sources disagree on eight recipes. Such a recipe holds EDEngineer's ingredients, is counted from them, and gives the reason with a warning that its count may be wrong. The game's synthesis screen settles one.
  - Which modules a recipe refills, and by how much, is not shown beyond EDEngineer's text, because no source the server may copy from says. The ship is not read: not its ammunition, its limpets or the room in its cargo hold, though limpets need room in the hold.
  - What the player holds can be short of what the game shows by the materials of a Powerplay rank reward, which the game does not log, as `materials` says; the description says so, and the answer carries the same warning.
  - When the materials held are not known, the recipes are listed with what each needs alone, and the answer says how to make the game write the list.
  - The game's journal names a synthesis by its own name, which the server's list does not hold, so the check of the list against the journals compares ingredients alone.

### `missions` (built)

**Answers:** "Which missions do I have, where do they send me, and which expires first?"

It reads the player's missions from the game's journal files on this PC. It changes nothing and calls no outside service.

- **Inputs:** none.
- **Each answer gives:**
  - When the game last wrote the list of missions, at a login.
  - One row for each mission, the earliest expiry first and those with no expiry last: its name, the title the game gives it in the game's language, or its code when there is none; its status; the faction that gave it; when it was taken and where, the system and the station; where it sends the player, the system, station or settlement; when it expires; its reward in credits; the commodity and count it asks for, with how many units are collected and delivered; the kills it asks for, with the kind and faction of the target; and whether it is a wing mission.
  - How many missions there are, and how many rows are left out past the limit of 30.
  - What every state answer carries.
- **The statuses:** `active`, still to be done; `ready_to_hand_in`, done, because the game sent the mission back to where it was taken, or listed it as complete; `failed`, as the game listed it; `expired`, past its expiry by the server's reading of the clock. The game fails a mission at its expiry before its journal says so, so `expired` can come before the game's word.
- **How it keeps the missions:** the game lists the player's open missions at every login, by id, with the seconds left to each. A mission's details are written once, when it is accepted, which can be in an older file than the login's; the server reads back through older files for them, up to the look-back of 180 days. Between logins, a mission taken is added, with where the player was as its origin; one handed in, failed or abandoned is removed; a redirect sets its destination, and back to its origin it is ready to hand in; and a cargo depot line sets the delivery progress. Each list the game writes at a later login is checked against the missions the server held, over the owner's real journals.
- **Limits:**
  - A mission accepted longer ago than the journals reach is listed with its name, status and expiry alone, with why its details are missing, and a warning.
  - The server does not read back through older files for a mission the game listed as failed. Its details are shown when its acceptance is in a file already read; otherwise it is listed the same way, with why.
  - Passengers are not described.
  - What a mission pays in materials or commodities beyond its credits is not shown.

### `commander_ranks` (built)

**Answers:** "What are my ranks, and how far am I to the next combat rank?" "How do I stand with the Federation and the Empire?"

It reads the player's ranks from the game's journal files on this PC, and their names from a table bundled with the server, from EDDI. It changes nothing and calls no outside service.

- **Inputs:** none.
- **Each answer gives:**
  - When the game last wrote the ranks, at a login.
  - One row for each of the eight ladders, in the order combat, trade, exploration, mercenary, exobiologist, CQC, federation, empire: the rank's number and English name; the percentage toward the next rank, with when it was set; the next rank's name; and whether the rank is the top of its ladder.
  - When the game last wrote the reputation with the superpowers, at a login, and one row for each, in the order federation, empire, alliance, independent: the number the game wrote, on a scale from -100 to 100, and its word: hostile below -90, unfriendly from -90, neutral from -35, cordial from 4, friendly from 35 and allied from 90. The thresholds are from Frontier's journal manual, which gives each to two words; a number on a threshold is given the higher word. A superpower the game's list left out has a row with no number, and that is listed as not known.
  - What every state answer carries.
- **How it keeps the ranks:** the game writes the rank of every ladder at every login, and the percentage toward each next rank just after. Between logins it writes a line only for a promotion, which raises that ladder's rank and sets its percentage to 0, with the promotion's time; the other ladders are untouched. Each list the game writes at a later login is checked against the ranks the server held, over the owner's real journals, and the names against FDevIDs. The game writes the reputation with the superpowers at every login, and the answer is that list; no other line changes it.
- **Limits:**
  - Progress made since the last login, short of a promotion, is not known until the next login: the game writes no line for it.
  - Mercenary and exobiologist are the on-foot ladders.
  - The Empire's ranks are named in their male form; the game shows a female commander another name for some of them, such as Baroness for Baron, and the journal does not say which it shows.
  - A rank whose number the table does not know is shown by its number, with a warning.
  - The reputation with the superpowers is as of the last login.
  - Squadron ranks are not shown. The reputation with a faction is `current_system_politics`'s, for the factions of the system the player is in, and the Powerplay pledge is `powerplay_status`'s.

### `unclaimed_vouchers` (built)

**Answers:** "How much do I have in unclaimed bounties and combat bonds, and with which factions?"

It estimates the player's unclaimed vouchers from the game's journal files on this PC. It changes nothing and calls no outside service. Every figure is an estimate: the game writes no list of unclaimed vouchers.

- **Inputs:** none.
- **Each answer gives:**
  - The time the estimate counts from, and why: the last death (`last_death`), or the start of the oldest journal file read, which is the oldest on the PC (`oldest_journal`) or the oldest of the look-back of 180 days (`look_back_limit`).
  - One row for each faction with unclaimed bounties, and one for each with unclaimed combat bonds, the largest first: the faction and its estimate in credits.
  - The estimate of each kind added up, and the two together.
  - How many rows are left out past the limit of 50 factions of each kind, and their estimate added up.
  - How many parts of redemptions since named no faction, with a warning.
  - What every state answer carries.
- **How it estimates:** the server keeps a ledger by kind and by faction. A bounty, a combat bond of a conflict zone and one of a capital ship each add their amount to their faction's entry. A redemption takes from each faction it names the amount it names, and never below zero; through a broker, the line names what was paid out after the broker's cut, so the server takes the amount before it. A death clears every entry. With no death in reach, the server reads every journal file of the look-back, so the answer is the same whatever was asked before.
- **Limits:**
  - It is an estimate. On the build PC, seven redemptions of ten paid more than every award the journals held for that kind: the game awards some vouchers with no line. And some redemptions name no faction for part of what they paid, which then takes from no faction's estimate. So the true figure can be higher or lower.
  - Where a redemption line gives a broker's share, the estimate takes off the amount before the share, so that redemption paid out less than the estimate fell by. The game's update 4.5.0.0 removed Interstellar Factors, which was such a broker, and the server does not know whether a redemption of a later build gives a share; the description says so.
  - Vouchers of other kinds, such as trade, exploration data, codex, settlement and scan data, are not counted.
  - Where to redeem a voucher is `find_stations`'s.
  - The rule for a broker's redemption rests on its unit test: the one broker line on the build PC named no faction, so nothing was ever taken from an entry under it.

### `fines_and_bounties` (built)

**Answers:** "What fines and bounties do I have on me, with which factions and in which systems?" "Do I have any fines or bounties on me?"

It reads the fines and bounties issued against the player from the game's journal files on this PC, every one inside the look-back of 180 days. It changes nothing and calls no outside service. They are not the vouchers the player earned, which are `unclaimed_vouchers`'.

- **Inputs:** none.
- **Each answer gives:**
  - The time it counts from, and why: the start of the oldest journal file read, which is the oldest on the PC (`oldest_journal`) or the oldest of the look-back (`look_back_limit`).
  - One row for each faction and system with fines (`fines`), and one for each with bounties on the player (`bounties_on_player`), the largest first: the faction, the system the journal last placed the player in before the row's crime lines, since a crime line names none, the estimate in credits, how many crime lines it adds up, the time of the latest and the game build of the file that holds it.
  - The fines added up, the bounties added up, and the two together, those of the rows left out included. All three are left out once a crime line read gave a record or could not be read, and `not_known` then says why.
  - How many rows are left out past the limit of 50 of each kind, and their estimate added up.
  - The records (`crime_records`), the newest line first, at most 40, with how many are left out: one for each entry of the `Jurisdictions` list of a `CommitCrime`, `CrimeConfirm`, `CrimeBountyPayoff` or `Surrender` line, with the line, its time, the system, the game build, and the entry's `Type`, its name and its `Fine`, `Bounty`, `Confirmed`, `ConfirmedFine` and `ConfirmedBounty` as the game wrote them; and one for each payment line that cleared no row, with the faction it names and its `AllFines`.
  - Three counts, each with a warning in the answer: the crime lines of which nothing could be read, the payment lines that cleared no row, and the deaths after the earliest crime line of the rows and records.
  - What every state answer carries.
- **How it estimates:** the game has written a crime in two forms. The builds before update 4.5.0.0 wrote a `CommitCrime` line with a `Faction` and a `Fine` or a `Bounty`, which the journal's documentation describes; such a line adds its fine or bounty to the row of that faction and system. A `PayFines` line clears the fines of the faction it names, in every system, or every fine when it says it paid all; a `PayBounties` line does the same for bounties. A payment never adds to a row or makes one, and one that cleared none is counted and recorded. Nothing else ends a row. Update 4.5.0.0 writes a crime as a list of jurisdictions, by the community's documentation of the journal (`jixxed/ed-journal-schemas`, at commit `128c100`, of 2026-12-11), not Frontier's, which has documented no journal change for it; the reading of that form was written with no real line of it at hand. No source says whether a jurisdiction's fine or bounty is what one crime added or a total, what `Confirmed` marks, or what the figures of a `CrimeBountyPayoff` line are, so each entry is listed as a record and never added up, no record clears a row, and nothing changes a record. The server reads every journal file of the look-back, so the answer is the same whatever was asked before. The decoding is checked over the owner's real journals: every crime and payment line must give an event and every list of jurisdictions must be read, and the check names a key of those lines that the community's schemas do not list.
- **Limits:**
  - The rows are an estimate. The game has been seen to fine the player without writing a crime line, so the true figure can be higher. The fine of a failed or abandoned mission, which the journal's documentation gives on the mission's own line, is not read.
  - The rules of the estimate are those of the builds before update 4.5.0.0. By Frontier's notes on that update, the player can since pay off just the local crime debt or all the crime debt of the tier that can be paid off; the server does not know how far its rules hold since the update, nor whether a fine or a bounty from before it still stands. What the figures of the new form mean is to be settled against the game's own screens after the owner's first crime in the current build; until then the answer gives no sum while it holds such a line.
  - A death is not followed. By Frontier's notes on update 4.5.0.0, a commander destroyed by system security or bounty hunters must pay off their crime debt at a prison ship, but the server never reads who destroyed a ship, a key that can name a pilot; the deaths are counted, after any of which what is shown may be paid already. No expiry is followed, and a payment line's ship, amount and broker's share are not read.
  - Notoriety is not shown: since update 4.5.0.0 it belongs to a ship, and no journal line of that update the server knows gives it. Nor are crime tiers, the kind of crime, where the player is wanted or where a debt can be cleared.
  - A crime's victim is never read, nor the name of a jurisdiction whose `Type` is neither `Faction` nor `Power`, since it could be a pilot's; `CrimeVictim`, a crime against the player, is not read.

### `stored_ships` (built)

**Answers:** "Where are my ships stored?" "What would it cost to rebuy my ship in storage?"

It reads the player's stored ships from the game's journal files on this PC. It changes nothing and calls no outside service. The answer holds the ships' names and idents: a name the player gave, and an ident that is the player's own or the one the game gave the ship, which the game makes from the commander's name.

- **Inputs:** `limit`, the most ships on one page, 1 to 50, 50 by default; `page`, from 0. `limit` must stay the same from page to page, as in the searches.
- **Each answer gives:**
  - When the game last wrote the list of stored ships, at a shipyard, and how many later lines are applied to it.
  - Where the list was written, `transfers_quoted_to`: every transfer cost and time in the answer is for a transfer to that station, not to where the player is now.
  - The ship the player flies, `flying`, which is never in the list: its type, name, ident and id, and no value and no rebuy cost; the rebuy cost of the ship flown is `ship_loadout`'s. A ship the player has not named has no name in the answer, here and in the rows.
  - One row for each stored ship, those at a station first, by system, station and type, then those in transit: its type, with the game's code; its name and ident, as the journal last gave them for its id, the name left out when the ship has none or no journal gave one; its id; the system and station it is stored at, or that it is in transit and when it arrives; what a transfer costs and how long it takes, from the list; its value, from the list; and its rebuy cost, `rebuy_cost_cr`, as the game wrote it with the ship's last loadout the journal files inside the look-back hold, with when the game wrote that loadout, `rebuy_as_of`. A ship with no such loadout, or one that gives no rebuy cost, has neither, and the answer says so once for the page and that the game writes a ship's rebuy cost with its loadout, when the player boards the ship. The game has been seen to write a rebuy cost of 0 with the first loadout of a ship and a cost above 0 with the next, so a 0 is passed on as written, with a note, `rebuy_cost_note`, that says so whenever a row shown has one. A ship's id is what `ship_loadout` and `engineering_plan` take in `ship_id` to answer for that ship. No row says whether a ship is hot or wanted: the game's update 4.5.0.0 writes that in no journal line, and the server reads it from none.
  - How many ships are stored, the page and the next page.
  - What every state answer carries.
- **How it keeps the ships:** the game writes the list only when the player opens a shipyard. For the answer the server reads every journal file inside the look-back of 180 days, takes the last list, and applies every later line: a swap stores the ship flown before, or removes it when the line says it was sold, and takes the ship named out of storage; a purchase does the same with the ship flown before; a sale, on rebuy too, removes the ship; a transfer puts the ship in transit to the station the player is docked at, until the clock has passed its arrival; a ship redeemed goes into storage at that station. A ship the list names as in transit keeps the arrival the server held for it. Reading every file, not only back to the list, matters because much of the answer comes from lines older than the list: the name of a station, which a list gives only as a market id; the destination and arrival of a ship in transit, from the line that sent for it; and a stored ship's name and ident, from the lines of when it was last flown. So a station has its name whenever a file inside the look-back names it, and the answer does not depend on what was asked before. Each list the game writes later is checked against the ships the server held, and each answer against a full read of the look-back, over the owner's real journals.
- **Limits:**
  - The list is as old as the player's last visit to a shipyard. When none is in the journals of the last 180 days, the answer says so, and that opening a shipyard writes one.
  - A ship stored since the list, or in transit, has no transfer cost or time; one stored since the list has no value either.
  - A station none of the journal files inside the look-back names is shown by its system alone, with a warning. No table of stations is bundled, and no outside source is asked.
  - The first stored question of a session reads every journal file inside the look-back, which takes a moment more than the other questions.
  - A stored ship's loadout is `ship_loadout`'s, by the ship's id. Whether a ship was bought pre-built is not shown. Nothing works a rebuy cost out: a stored ship's is the one its last loadout gave, as old as `rebuy_as_of`. The fleet carrier is left out.

### `stored_modules` (built)

**Answers:** "Do I have a 5A frame shift drive in storage, and where?"

It reads the player's stored modules from the game's journal files on this PC, and their names from the module table bundled with the server, from EDDI. It changes nothing and calls no outside service.

- **Inputs:** `module`, a kind of module or one model by its full name, matched loosely and read as `ship_loadout` reads a word: a kind's own name keeps every module of that kind, whatever its model, so "frame shift drive" keeps a plain drive and one with supercruise overcharge alike; a full name that is no kind's own name, such as "Bi-Weave Shield Generator", keeps that model alone; a final `s` may differ; and a word several kinds share, such as limpet controller, keeps the modules of all of them; `class`, 0 to 8; `rating`, A to I; `limit`, the most modules on one page, 1 to 50, 50 by default; `page`, from 0; `limit` must stay the same from page to page, as in the searches. With no filter, every stored module is listed. A module the tables do not know passes no filter.
- **Each answer gives:**
  - When the game last wrote the list of stored modules, in outfitting, how many later lines are applied to it, and where it was written, `transfers_quoted_to`, as in `stored_ships`.
  - One row for each module the filters keep, those at a station first, by system, station and name, then those in transit: its English name, class, rating and mount, with the game's code; the system and station it is stored at, or that it is in transit and when it arrives; what a transfer costs and how long it takes, from the list; its blueprint, by the journal's name and the table's English name, grade, progress through the grade and experimental effect; and whether its engineering is not known.
  - How many modules are stored, whatever the filters; how many the filters keep; the page and the next page.
  - What every state answer carries.
- **How it keeps the modules:** as `stored_ships` keeps the ships, reading every journal file inside the look-back, from the last list, written only in outfitting: a store adds the module at the station, with the engineering of the slot it came from; a purchase that names a stored module stores the module that was in the slot; a purchase into storage adds one with no engineering; a retrieval removes the module of that code at the station whose blueprint, grade and progress match the line, and stores the one it replaces, unless that came with a redeemed ship; a remote sale removes the module; a fetch puts it in transit to the station the player is docked at. Besides a station's name and the destination of a module in transit, a line older than the list can say that a ship was redeemed, which decides whether a module a retrieval swaps out of it is stored; reading every file finds it, so the answer does not depend on what was asked before. Each list the game writes later is checked against the modules the server held, and each answer against a full read of the look-back, over the owner's real journals. In that check, a module of a kind the game has removed that the server held and a list of the removing update or a later one no longer names is set aside and counted as `removed_kind`: the game's update 4.5.0.0 took a stored Kill Warrant Scanner without writing a line. A module of any other kind held and not listed, or a removed kind's module that a list of an older build lacks, still fails the check. The answer itself still shows such a module until the game next writes the list.
- **Limits:**
  - The list is as old as the player's last visit to outfitting, and is found as `stored_ships`' is, in the journal files of the look-back.
  - The modified values of a stored module are not shown: the list does not hold them.
  - Whether a module is hot is not shown: the game's update 4.5.0.0 did away with hot modules, and its journal writes the key nowhere. No stored ship shows it either, and the check of each list against the modules held compares none.
  - The list states no experimental effect, so an engineered module from the list has its effect listed as not known.
  - A module stored out of a slot whose engineering the server did not know, such as one bought since the last loadout, has its engineering not known until the next list, with a warning.
  - Transfer costs and station names follow the rules of `stored_ships`.
  - On the build PC no stored module is engineered, so the rules for a stored module's engineering are proved by hand-built tests alone.

### `powerplay_status` (built)

**Answers:** "Which Power am I pledged to, what is my rank, and how many merits until the next?" "Am I pledged to a Power?"

It reads the player's Powerplay pledge from the game's journal files on this PC. It changes nothing and calls no outside service. The answer holds the Power the player is pledged to, with their rank and merits.

- **Inputs:** none.
- **Each answer gives:**
  - Whether the player is pledged, and the time of the last line that said so. When no journal file read holds a line of the player that says anything of a pledge (`Powerplay`, `PowerplayJoin`, `PowerplayLeave`, `PowerplayDefect`, `PowerplayMerits` or `PowerplayRank`), the player is not pledged, and the answer gives the start of the oldest journal file read and why the server read no further back: the oldest journal file on the PC (`oldest_journal`) or the look-back of 180 days (`look_back_limit`).
  - When pledged: the Power, as the game names it; the rank and the total merits, the game's own, each with the time of the line that gave it; and since when the player is pledged.
  - The merits the next rank takes and the merits still missing, never below 0. Neither is given at rank 0, which the game writes before ranking starts for a newly pledged player.
  - The current weekly cycle, when it started and when it ends, in every answer.
  - When pledged, the merits earned in the cycle, an estimate, with the time it counts from and why: the cycle's start (`cycle_start`), or the start of the oldest journal file read when the journals do not reach back that far.
  - A figure of a pledge that no line read gave is listed as not known, with what makes the game write it.
  - What every state answer carries.
- **How it keeps the pledge:** the game does not write the pledge at every login: on the build PC one login of a pledged commander of six had no `Powerplay` line. So the server holds a pledge until a line says the player left, and no login ends one. A `Powerplay` line gives the Power, the rank, the merits and how long the player has been pledged; a merits line gives the Power, the gain and the total; a rank line the Power and the new rank; joining a Power, or defecting to one, starts a pledge at its time, and a defection keeps nothing of the pledge before it. A line of the Power held sets what it gives and keeps the rest; a line of another Power starts the pledge anew. A line whose Power is an empty text, or only spaces, names no Power and speaks of the one held; the game is not known to write one. The merits of the cycle are the sum of the gains of the merits lines of the current pledge since the cycle's start. The server reads back through older files until it has the Power, the rank, the merits and the start of the pledge, and until it has read the journal files since the cycle began; with no line of a pledge in reach, it reads every journal file of the look-back, so the answer is the same whatever was asked before. Every `Powerplay` line the game writes is checked against the Power the server held, and its rank against the rule of merits, over the owner's real journals.
- **Limits:**
  - The merits a rank takes are a rule bundled with the server, from community sources that agree: 2,000 for rank 2, 5,000 for rank 3, 9,000 for rank 4, 15,000 for rank 5, and 8,000 more for each rank above. Frontier has published none. The merits still missing are 0 when the merits are there and the game has not written the new rank.
  - The cycle is taken to turn over on Thursdays at 07:00 UTC, when Frontier's weekly maintenance starts, a rule bundled with the server; Frontier gives no minute.
  - The merits of the cycle are an estimate: merits the game gives without writing a merits line are not in it. Frontier pays some during the maintenance, and no source says whether a line is written for them.
  - The weekly assignments are not shown, because the journal does not hold them, and what a rank unlocks is not shown.
  - The Powerplay state of the system the player is in is `current_system_politics`'s.
  - When no journal file holds a line of a pledge, the first question of a session about the pledge or the system's politics reads every journal file inside the look-back, which takes a moment more.

### `current_system_politics` (built)

**Answers:** "Who controls this system, and is it my Power?" "Which Powers are trying to take this system?" "What is my reputation with the factions here?"

It reads the politics of the system the player is in from the game's journal files on this PC. It changes nothing and calls no outside service. The answer holds the player's reputation with each faction of the system.

- **Inputs:** none.
- **Each answer gives:**
  - The system, and the time of the line the politics come from.
  - The system's allegiance, government, security and controlling faction.
  - Its Powerplay: the state (seen: Unoccupied, Exploited, Fortified and Stronghold), the controlling Power, the Powers present, the control progress, reinforcement and undermining, and each Power's progress toward taking an unoccupied system. With them, the Power the player is pledged to and, when the player is pledged to a known Power, whether it controls the system and whether it is one of the Powers present.
  - Each faction, by influence, highest first: its name, influence (a fraction of 1), state, government, allegiance, happiness, the player's reputation with it (a number, with no word), whether it controls the system, and its active, pending and recovering states.
  - Each conflict between factions: its type, its status, and for each side the faction, what is at stake and the days it has won.
  - What every state answer carries.
- **How it keeps them:** the politics are what the game wrote in its last line that placed the player in the system, which it writes at a jump, at a login and after a death, so they do not change in the answer while the player stays. Each such line replaces them whole. The Powerplay part, the factions and the conflicts are each told apart three ways: given; absent from the game's line, as for a system with no Powerplay state, when the part is left out, or empty, and not listed as not known; and not known, or held in the line in a form this version of the server cannot read, when it is left out and listed as not known with why. No problem in these keys changes where the server says the player is. The decoding is checked over the owner's real journals: every place line that holds a part must give it, and none may be unreadable.
- **Limits:**
  - Every word is the game's own, passed on unchanged, and every number the one it wrote. Frontier documents none of the control figures. Community tools read the control progress as a fraction of the control points of the system's state, below 0 when the system is set to fall a state at the cycle's end and above 1 when set to rise, with a value in the thousands a negative number the game wrote wrongly; reinforcement and undermining as the control points of the current cycle; and a conflict progress as a fraction of what taking the system needs, above 1 once passed.
  - The reputation with a faction is a number community tools read on a scale from -100 to 100, within which every value seen lies; it has no word.
  - What the game does to a pledged player in another Power's system is not shown.
  - Other systems, the owners of the stations, and the system's economy and population are not shown. `find_systems` searches other systems by faction state, a named minor faction, allegiance, security and Powerplay, `system_factions` lists the factions of any system, and `current_system_signals` lists the signals of the system the player is in.

### `current_system_signals` (built)

**Answers:** "Which signals has the game listed in this system, and is there a Power conflict zone?" "Are there unidentified signal sources here, and how long do they last?" "Which extraction sites are here?"

It reads the signals of the system the player is in from the game's journal files on this PC. It changes nothing and calls no outside service.

- **Inputs:** the game's signal types to keep (`types`), such as `Combat`, `ResourceExtraction` or `USS`, and a page of rows (`limit`, `page`).
- **Each answer gives:**
  - The system, the time the list counts from (the last login, or the line that placed the player in the system when that came later) and the time of the newest signal line in it.
  - One row for each type and name: the game's type, the name as the game's own English text where its line gives one, how many of it the game listed at one time, and the times of its first and newest line.
  - The fleet carriers and the squadron carriers, each type one row with a count and no name.
  - Each unidentified signal source as a row of its own: its kind, threat level, when it expires (the time of its line plus the time left the line gave) and whether that has passed, and the state, faction or Powers that spawned it.
  - How many rows the list holds, how many the filter keeps, and the page.
  - What every state answer carries.
- **How it keeps them:** the game writes a system's signals as a list just before the line of an arrival, of a login, of a discovery scan and of leaving supercruise, though not at each of them, and line by line in between. The list of the system jumped into is written while the journal still places the player in the system left, so each signal line goes by the system its own line names. The list starts anew at each login and each time the player arrives in another system. The game writes a list again, and one list holds several signals of one name, so a row's count is the most of its lines written in one second, never a sum. The decoding is checked over the owner's real journals: every signal line must be read, no carrier's name may be read, and every type must be on the server's list.
- **Limits:**
  - The list is what the game wrote, not what is there now: signals expire and new ones appear, and a signal that has gone stays in the list. An expired signal source stays, marked. An empty list does not mean the system has no signals.
  - A carrier's name is another player's, so the server never reads it.
  - A signal of a type that is not on the server's list is shown by its type alone, with a warning.
  - Which Powers fight in a Power conflict zone is not in the signal's line; `current_system_politics` gives the system's Powers.
  - Where in the system a signal is, the signals of other systems and the surface signals of bodies are not shown. `find_bodies` searches bodies by surface signal.

### `current_market` (built)

**Answers:** "What does the market here sell and buy, and at what prices?" "Show me more of that market's commodities." "What does the commodity market here trade?"

It reads the commodity market the player last opened from the game's own `Market.json` on this PC, and where the player is from the journal files. It changes nothing and calls no outside service.

- **Inputs:** a page of commodities (`limit`, `page`), at most 100 on a page.
- **Each answer gives:**
  - The station, by the name the file gives it (its display text when it gives one), its type and its star system, as the file writes them.
  - When the game wrote the file, which it does each time the player opens a commodity market.
  - Whether the player is docked at, or on foot in, that station now, judged by the station's market id and never by its name.
  - One page of the commodities the station trades, in the file's order: each one's name and code, its category, the price the player pays for one unit and the price the station pays for one, the game's mean price, the stock, the demand, the game's levels of the stock and the demand, and its flags `producer`, `consumer`, `rare` and `illegal_elsewhere`, each as the game wrote it, a 0 and a false among them.
  - How many commodities the station trades, and how many the file lists that it does not trade.
  - What every state answer carries.
- **How it keeps them:** a commodity is traded when its stock or its demand is above 0. The file lists many commodities a station does not trade, with a stock and a demand of 0 and both prices above 0, every rare good among them on the build PC, so a price alone does not mean that a station trades a commodity; those are left out and counted. Whether the player is at the file's station is judged by the market id of the file and that of the station the journal holds the player at, and when the player is at a station whose market id the newest journal file does not give, the server reads back to the line that gives it, so the answer is the same whatever was asked before. A file the server cannot read is refused whole, with a warning, as every side file is.
- **Limits:**
  - The market shown is the last one opened, whatever station it is of, and its figures are as of when it was opened: prices, stock and demand change after it, and the figures can be from an earlier visit even when the player is at that station.
  - No documentation explains the game's `MeanPrice`: by its name it is probably the galactic average the market screen shows, a figure Frontier sets and has changed in its updates, and no source ties a black market's price to it. No documentation says what the levels and the flags `Producer`, `Consumer` and `Rare` mean. Each is passed on as written.
  - `IllegalElsewhere` is named neither in Frontier's journal manual nor in the community's journal schemas, and was first seen in the files of update 4.5.0.0. What it means is not known; by its name it would say that the commodity is illegal somewhere other than this station, and it does not say whether the commodity is legal at the station. No file of the game says which commodities a station prohibits, so the server never says that a commodity is legal or illegal there.
  - Whether opening a black market writes the file is not known, and no black market price is shown.
  - The market id, the game's id of each commodity, a fleet carrier's docking access, the Powerplay mark of a commodity and the commodities the station does not trade are not shown. The server keeps no market between calls: only the last one opened is known.

### `trade_log` (built)

**Answers:** "What have I bought and sold at markets, and what profit did I make on each commodity?" "Where have I sold smuggled goods, and what did each sale pay?" "What profit did I make on narcotics?"

It reads the player's purchases and sales at commodity markets from the game's journal files on this PC, every one inside the look-back of 180 days, from the `MarketBuy` and `MarketSell` lines, and the station's government from the `Docked` line, a `Location` docked at a station and a `CarrierJump` docked on a carrier. It changes nothing and calls no outside service.

- **Inputs:** a time the trades are kept at or after (`since`), in RFC 3339 or as a date read as its start in UTC; a commodity (`commodity`), matched against its code and its name ignoring case, spaces and punctuation; one mark of a sale (`only`): `smuggled`, any of the three, `black_market`, `stolen` or `illegal`, which keeps no purchase; and a page of trades (`limit`, `page`).
- **Each answer gives:**
  - The time it counts from, and why: the start of the oldest journal file read, which is the oldest on the PC (`oldest_journal`) or the oldest of the look-back (`look_back_limit`).
  - One page of the trades the filters keep, newest first: when, a purchase or a sale, the commodity's name and code, the count, the price and the total; of a sale, the average price paid, the profit, or the mark that its goods were not bought, and each of its three marks that is true; the station, the system, the station's government and the system's security.
  - How many trades the filters keep, and the totals of all of them: the trades, purchases and sales, the tons bought and their cost, the tons sold of goods bought and their revenue, the profit, and the tons and revenue of the sales of goods not bought.
  - The same figures for each commodity, the commodity of the newest trade kept first, at most 25, with how many are left out.
  - The latest smuggling prices: for each commodity and station, the newest sale kept that carries any of the three marks, with its price, its marks, its station, system, government and security, and how many such sales there are; the newest first, at most 25, with how many are left out.
  - What every state answer carries.
- **How it keeps them:** each trade is kept when its line is read, with what the journal held then: the station the player was docked at or on foot in, when that station's market is the trade's; the government the last docking, login docked or carrier jump docked gave that market; the system the journal last placed the player in, and the security that place line gave. A trade names only its market, so a trade at another market, or with no station held, has its system and security and no station or government. The commodity's name is the display name the game last wrote beside its code on a trade line, so a line that wrote none is shown by the name a later line gave. The server reads every journal file of the look-back, so the answer is the same whatever was asked before. The decoding is checked over the owner's real journals: every trade line, every display name, every mark and every station's government must be read.
- **Limits:**
  - Every figure of a trade is the game's own but the profit, which is the sale's total less its average price paid, as the game wrote it, times its count. It is not the revenue less the cost: purchases and sales do not pair, so goods bought and not sold are in the cost and take nothing from the profit. What the game writes as the average price paid of a hold that mixes goods bought and goods collected is not known.
  - A sale whose average price paid is 0 or less is of goods the player did not buy, such as goods stolen or collected: it has no profit and is counted apart, never as profit.
  - The game writes a sale's black market, stolen and illegal marks only when they are true, as Frontier's journal manual says they are not always present; a sale without one is taken as not so marked. By Frontier's notes on update 4.5.0.0, criminal factions now take stolen goods on their open market, and the sales of stolen goods seen in a journal of that update were marked stolen and not black market, so the smuggling prices take a sale with any of the three marks.
  - The station's government and the system's security are the game's own words, as it displayed them: since update 4.5.0.0 it displays the government whose symbol is `$government_Anarchy;` as Criminal, where it wrote Anarchy before, and the security it displayed as Anarchy as Un-policed, so one government or security can show either word by the build that wrote the line.
  - A login on foot in a station gives no market, so a trade after it can have no station until the next docking or disembarking.
  - A smuggling price is the price the player was paid, as the journal recorded it, not what a market pays now; no other black market price is shown, and Spansh holds none.
  - Market ids, what a market buys or sells now, goods never sold, where goods came from and which goods a station holds illegal are not shown. The government of a `CarrierJump` is read as the journal's documentation and the community's schemas give it; no real line of it had been seen.

### The engineering planner

Approved on 2026-12-05. It joins the player's materials and loadout with tables of game facts built into the server. Its tables are blueprints, from EDDI, and experimental effects, from EDEngineer; see `engineering_plan`, above.

Built as `engineering_plan` and `material_trade`, above: what is missing for a blueprint, the shopping list for a whole plan, and the material trader sums.

- **What is missing for a blueprint,** with its experimental effect, at a target grade.
- **A shopping list for a whole plan.** Given a list of modules, each with a blueprint, a target grade and an optional experimental effect: the total need for each material, what the player holds, each shortfall, and which entries compete for the same material. It includes the rolls each grade takes. Since August 2024 the game fixes that number by the grade and the player's rank with the engineer, so it is a count and not an estimate: 5 − rank + grade rolls finish a grade, which every past roll on the build PC fits. The answer shows one total, every grade finished, with a note that the game may let the player move up one roll early.
- **Material trader sums.** Each material's category and grade, and "what is the cheapest way to get this many of that material from what I hold?"
- **An engineer reference.** Where each engineer is, how to unlock them, and which blueprints they offer to which grade.

The server stores nothing: a plan is passed in with each question.

### How it will behave

- **State is refreshed when a tool is called.** Nothing watches the files in the background.
- **Only listed fields reach Claude, never raw journal lines.** Chat, friends and wing events are dropped.
- **Only the live galaxy and the current commander are read.** The Legacy galaxy and other commanders on the PC are kept out.

### Limits already known from the research

- **Stored ships and stored modules** are written by the game only when the player opens a shipyard or outfitting screen. The answer is as old as the last visit.
- **Mission details** (destination, cargo, reward) are written only when a mission is accepted, so they need older journal files.
- **After the game starts,** the full state takes up to about a minute to arrive in the files.
- **Material caps** are 300, 250, 200, 150 and 100 for grades 1 to 5, read off the game's own screen on 2026-12-05.
- **Power used** is as fresh as the last time the player opened the right-hand panel in the ship.
- **Pinned blueprints** are not in the game's files: the journal has no event for pinning, so the server cannot say what is pinned at an engineer.
- **Whether a stored ship was bought pre-built** is not a field of the stored-ship list. Two journal events that the game writes but does not document may let the server mark a ship as redeemed from a store bundle; that is in no plan yet.

### In the game's files, but in no plan yet

The research found that these can be read from the journal or its companion files. None is in the outline. Each is a candidate if it turns out to be needed.

| Data | Note |
|---|---|
| Outfitting and shipyard of the station the player is docked at | Exact and current, unlike Spansh's copy. The commodity market is `current_market`'s. |
| Bodies the player has scanned, with materials and signals | Includes species found with the surface scanner. |
| Unsold exploration and exobiology data | Has to be worked out from many events; can span many files. |
| On-foot inventory: goods, components, data, consumables | The files are in the outline; no tool is named. |
| Suit and weapon loadouts | Only the current loadout is easy to read. |
| Passengers aboard | Written at game start. |
| Squadron name and rank | Written at game start. |
| Game statistics | Lifetime totals, written at game start. |

## Part 3: Open-source release (after milestone 2, planned)

No new gameplay features. A licence, an install guide, and a package that installs the server into Claude Desktop in one step. Until then the owner registers the program by hand.

The licence is in place: the project is under the Apache License 2.0 (`LICENSE`), and `NOTICE` credits EDDI for the module names and says that the game's data belongs to Frontier Developments.

## Not planned

These are in no milestone.

- **The fleet carrier.** Its details are written only when the owner opens carrier management, its cargo and market stock have no snapshot at all, and no carrier line has ever been seen on the build PC. It is added when there is a real line to build against.
- **Route planning.** No neutron-highway plotter, no exploration routes such as Road to Riches, no fleet carrier route. The distance answer, `system_distance`, gives the least number of jumps at a range, not a route.
- **Trade route planning.** No best loop or multi-hop trade route. The commodity search answers one commodity at a time.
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

Compare this list with the questions that come up during play. Three kinds of gap are worth reporting:

- a question that no tool in Part 1 or Part 2 would answer;
- a question a tool nearly answers but lacks one filter or one field for (the "Limits" lines name the known ones);
- an item under "In the game's files, but in no plan yet" or "Not planned" that is needed often.
