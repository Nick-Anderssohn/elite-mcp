# The tools

What each of the server's thirty tools does, and what it cannot tell. Nine search Spansh, and twenty-one read your own state from the game's journal files on your PC. You never call a tool yourself: you ask your AI app a question, and it picks the tool. How to install the server is in the [README](../README.md).

## How a search starts, and what is sent to Spansh

Every search but `station_market` can be kept inside its reference system with `reference_system_only`: the stations, bodies or stars of that one system, or, with `find_systems`, the system's own row.

A search can leave its reference system out, and `system_distance` its first system, `from_system`. It then starts from the system the player is in, read from the game's journal files on this PC (see [the journal folder](../README.md#the-journal-folder)), and the answer says so, with when the journal placed the player there and how old that is. The name of that system is then sent to Spansh, as a named system's is. A `find_systems` search by Powerplay role (`pledge_role`) that names no Power (`role_power`) searches for the Power the player is pledged to, read from the same journal files, and the answer says so; the pledged Power's name is then sent to Spansh too. Apart from the name of that system and that of the pledged Power, nothing else from the journal files is sent to Spansh.

A minor faction's name given to a search is sent to Spansh, to its name lookup and in the search itself, absent factions included; the server never sends a faction it read from the journal files. A name Spansh does not know is refused with the closest names it offers. If the server cannot use a journal folder, or the journal does not say where the player is, the search does not run, and the answer says why and asks for a system. A search that names its system reads no journal file.

## Who may dock at a fleet carrier

In `find_stations`, `find_commodity_markets`, `find_ships_and_modules` and `station_market`, a fleet carrier's row says who may dock at it, in `carrier_docking_access`: `all`, `friends`, `squadron`, `squadron_friends` or `none`, as Spansh's record of the carrier has it, or `unknown`. Beside it, `carrier_record_updated_at` gives when Spansh last updated that record. No other station has either. It cannot tell whether the carrier lets you in: only you know whether you are among its owner's friends or in its squadron, and the owner can change the access. It cannot tell when the access was reported either: the date is that of the record, not of the access, nor of the carrier's market, shipyard or outfitting data. `unknown` means that Spansh gives no access, or one the server does not know, and does not mean that the carrier is open; Spansh gave none for about half of the carriers near Sol when it was measured.

Fleet carriers are left out unless `include_fleet_carriers` is set. The three searches then list every carrier with its access, or only those of the accesses named in `carrier_docking_access`; that narrows the carriers alone, and every other station stays. A carrier of unknown access is kept only when `unknown` is among them. The server leaves the other carriers out itself, after Spansh has answered, so a page can show fewer stations than asked for, or none, and still have a next page: the answer says how many stations the page looked at and how many it left out, and its total counts the stations before any was left out. Without `include_fleet_carriers`, `carrier_docking_access` is refused.

## `find_stations`

`find_stations` searches Spansh for stations by services, material trader, technology broker, pad size, distance, the minor faction that controls them (`controlling_faction`), the government of what controls them (`government`), station type (`station_types`), a commodity the station prohibits (`prohibited_commodity`) and the time of its record (`updated_after`), or finds one station by its name with `station_name`. Every row names what controls the station, as Spansh gives it, and its government and allegiance, and a station on a planet's surface the body it is on. With `include_fleet_carriers` it also takes `carrier_docking_access` ([who may dock](#who-may-dock-at-a-fleet-carrier)).

## `find_commodity_markets`

`find_commodity_markets` searches Spansh station markets for where to buy or sell a commodity near a system, filtered by price, stock or demand, distance and the age of the market data. It also finds the stations rare goods come from, each with its rare goods, and marks a rare good, and the station it comes from, in a search for one commodity, as Spansh marks them.

It takes the same station filters as `find_stations`, which must hold together with the rest: services (`services`), a material trader (`material_trader`), a technology broker (`technology_broker`), the minor faction in control (`controlling_faction`), the government (`government`), the station type (`station_types`), a commodity the station prohibits (`prohibited_commodity`) and the time of the station's record (`updated_after`). A row gives the station's type and, but for a fleet carrier's time of record, shows none of the other seven: `find_stations` gives a named station's services, trader, broker, government, controlling faction and time of record, and `station_market` its prohibited goods. With `include_fleet_carriers` it also takes `carrier_docking_access` ([who may dock](#who-may-dock-at-a-fleet-carrier)).

## `station_market`

`station_market` gives the whole market of one station found by its name, from Spansh: each commodity the station sells or buys, ordered by category and then by name, with its buy and sell prices, supply and demand and Spansh's rare-good marks, a page at a time, and the goods Spansh lists the station as prohibiting. A commodity is for sale when its supply is above 0 and wanted when its demand is 2 or more, since Spansh lists a commodity a station sells with a demand of 1; the commodities Spansh lists that are neither are left out and counted. When several stations carry the name, it gives the one nearest the reference system and counts the others. Spansh has a list of prohibited goods for only some stations, so a station without one is not a station that prohibits nothing, and the answer says so. Spansh holds no galactic average price and no black market price, so neither is shown.

## `find_ships_and_modules`

`find_ships_and_modules` searches Spansh for stations near a system whose shipyard sells given ships or whose outfitting sells given modules, with an optional class and rating for each module, filtered by distance and the age of the shipyard or outfitting data.

It takes the same station filters as `find_stations`, which must hold together with the rest: services (`services`), a material trader (`material_trader`), a technology broker (`technology_broker`), the minor faction in control (`controlling_faction`), the government (`government`), the station type (`station_types`), a commodity the station prohibits (`prohibited_commodity`) and the time of the station's record (`updated_after`). A row gives the station's type and, but for a fleet carrier's time of record, shows none of the other seven: `find_stations` gives a named station's services, trader, broker, government, controlling faction and time of record, and `station_market` its prohibited goods. With `include_fleet_carriers` it also takes `carrier_docking_access` ([who may dock](#who-may-dock-at-a-fleet-carrier)).

## `find_bodies`

`find_bodies` searches Spansh for planets, moons and stars near a system by raw material share, surface signals such as biological or geological, genera of organic life (`genera`), ring hotspot minerals, ring type, kind of body, kind of volcanism (`volcanism`), atmosphere (`atmospheres`), landability, gravity, distance from the arrival star, and the Powerplay state (`system_power_state`) and controlling Power (`system_controlling_power`) of the body's system.

## `find_systems`

`find_systems` searches Spansh for star systems near a system by the state of a minor faction in them, by named minor factions that must be present (`factions_present`), absent (`factions_absent`) or in control (`controlling_faction`), and by allegiance, security level, government (`government`), primary economy (`primary_economy`), controlling Power, Powerplay state, the Powers listed for the system (`powers`), a service one of its stations offers (`station_service`) and population. Spansh cannot search for a faction that must be absent, so the server leaves such systems out of each page itself, and the answer says how many systems the page looked at and how many it left out. It also finds systems by their role for a Powerplay pledge to a Power (`pledge_role`, `role_power`): reinforcement, undermining or acquisition, which the server works out from Spansh's row and marks on each row. A row shows every Power Spansh lists for the system, the conflict progress of an unoccupied system's leading Powers, and, with `station_service`, the nearest station that offers the service.

## `system_factions`

`system_factions` lists every minor faction of one system, the one of most influence first: each faction's influence, main state, active, pending and recovering states, government and allegiance, and whether it controls the system, with none left out. Its time is that of Spansh's whole record of the system, which gives none for the factions alone.

## `find_stars`

`find_stars` searches Spansh for stars near a system by kind, such as neutron stars, white dwarfs or the stars a ship can scoop fuel from, by whether a star is its system's main star, and by distance from the arrival star.

## `system_distance`

`system_distance` gives the straight-line distance in light years between two systems and, given a ship's jump range, the least number of jumps of that range that covers it. It is not a route plotter: a real route can need more jumps, and a boosted one fewer.

## `commander_status`

`commander_status` reads the game's journal files on this PC and says where the player is (system, body, station, whether docked, landed or on foot), which ship they fly, their credits and their legal state, with how old the answer is. It returns the commander's name and the ship's name and ident, and changes nothing.

## `ship_loadout`

`ship_loadout` reads the same files and says what is fitted to the ship the player flies: each module by its English name, class and rating with the game's code, and its engineering (engineer, blueprint by the journal's name and by its English name, grade, progress through the grade, experimental effect); the game's MAX jump range, masses and capacities; the rebuy cost and each module's ammunition in its clip and hopper, both as of the game's last loadout, the ammunition not the count now and none shown for a passenger cabin; and the power its modules draw against what its power plant gives. The game writes no loadout after an engineering roll, so the server applies every roll and module change since the game's last loadout. Up to 10 modules, named by slot, name or kind, can be listed with their modified values, and the list can be kept to the engineered modules or those not engineered. Given `ship_id`, the id `stored_ships` shows, it reports the ship of that id; for a stored ship that is its last loadout the journals hold, with when the game wrote it and every module change logged while it was flown since, and no power draw, since the game writes its power file for the ship the player is aboard; an id that is not one of the player's ships, such as a sold ship's, is refused. It returns the ship's name and ident, and changes nothing.

## `plotted_route`

`plotted_route` reads the route plotted in the game's galaxy map from `NavRoute.json`: the jumps left from the player's system and their length, and for each stop ahead the class of its arrival star and whether a ship can scoop fuel from it. It is the game's route, not one the server plans.

## `materials`

`materials` says how many of each raw, manufactured and encoded material the player holds, with its grade, its cap, the room left under the cap and whether a material trader deals in it. The counts are the game's last full list, written at each login, with every later collection, trade, engineering roll, synthesis and the like applied, each clamped at the cap as the game does. Up to 20 materials can be named, loosely; the list can be kept to one category, one grade, or the materials at their cap.

## `ship_cargo`

`ship_cargo` says what is in the ship's cargo hold, from the game's `Cargo.json` or its last journal line that listed the hold: each kind of goods with its tons, how many are stolen and whether it is for a mission; the tons used, the hold's capacity from the ship's last loadout and the room left; the stolen units in all; and the player's legal state. It also marks Powerplay goods, by a list of their codes the server bundles from EDDI, and gives the units of such goods in the hold. It is the ship's hold, never the SRV's.

## `current_market`

`current_market` gives the commodity market the player last opened, from the game's `Market.json`, which the game writes each time the player opens a station's commodity market: the station, its type and its system; when the game wrote the file; whether the player is docked at, or on foot in, that station now, judged by the station's market id and never by its name; and, a page at a time in the file's order, each commodity the station trades, one with a stock or a demand above 0, with the price the player pays, the price the station pays, the game's mean price, the stock, the demand, the game's two levels of them and its four flags, each as the game wrote it. The market is the last one opened, whatever station it is of, and its figures are as of when it was opened, so they can be from an earlier visit. The file also lists commodities the station does not trade, with a price but no stock or demand: they are left out and counted. No documentation explains the game's mean price, which in a check in the game on 2026-12-13 matched the galactic average the market screen shows, on six rows of one market, nor its levels and flags, which are passed on as written; its flag `IllegalElsewhere`, named in no documentation, is passed on as written too, and does not say whether a commodity is legal at the station: no file of the game says which commodities a station prohibits. Whether opening a black market writes the file is not known.

## `engineers`

`engineers` lists the game's engineers with the player's progress with each: the stage (not met, known, invited, acquainted, unlocked or barred), the rank, and the percentage toward the next rank as the game last wrote it; with where each engineer is, how to find, be invited by and unlock them, and which kinds of module each works on, to which grade, from tables bundled with the server. Up to 5 engineers can be named, loosely, for their rows in full; the list can be kept to one stage or to the engineers who work on one kind of module. It cannot know which blueprints are pinned, because the game writes no line for pinning.

## `engineering_plan`

`engineering_plan` works out what an engineering plan for the ship takes, from a plan of up to 11 entries passed with the call and never stored, each a blueprint to a grade on a fitted module or a kind of module, with an optional experimental effect and engineer: for each entry, where it starts from the module's engineering, the engineer assumed when none is named, and the rolls and materials of each grade still to do and of the effect; for the whole plan, each material's need, what the player holds and the shortfall, and the rolls in all. A grade takes 5 − rank + grade rolls, counted as the full path, with a note when the game may let the player move up one roll early, and a note when a grade is above the player's rank with the engineer, since the totals then leave out the rolls that raise the rank. The recipes come from tables bundled with the server; Merc Coin, the cost of the blueprints of 2026, is shown and not compared with anything the player holds. Given `ship_id`, it plans for the ship of that id, such as a stored ship, whose fitted modules are then those of its last loadout the journals hold, with the player's own materials and ranks with the engineers; the answer then names the ship.

## `material_trade`

`material_trade` works out the cheapest trade at a material trader for more units of one material, from the materials the player holds: each material that can pay, alone, how many units it pays and gets at the trader's rates (6 for 1 a grade up, 1 for 3 a grade down, 6 for 1 between groups of one kind, multiplied together), whether that is the whole count, and what is left after, never taking the material over its cap. Given an engineering plan in the form `engineering_plan` takes, it never spends a material below what the plan needs; that plan is for the ship the player flies, and it takes no `ship_id`. It does not say where a trader is.

## `synthesis`

`synthesis` lists the synthesis recipes set against the materials the player holds: each recipe's kind and grade (basic, standard or premium), what it gives, its ingredients with how many one synthesis needs, how many the player holds and how many are missing, and how many times it can be made. Each recipe is counted alone, from everything held, so recipes that share a material cannot all be made that many times. It can keep the recipes of up to 10 named kinds, read loosely, and those that can be made at least once. The recipes are EDEngineer's list as it stood in March 2024, bundled with the server: it may lack recipes the game has added since, and other sources list recipes for seven kinds it lacks, so a recipe it does not hold may still be in the game. A few recipes, on which the sources disagree, are counted and marked with a warning. It does not say which modules a recipe refills, and does not read the ship's ammunition, limpets or cargo room. The counts held can be short by the materials of a Powerplay rank reward, which the game does not log.

## `missions`

`missions` lists the missions the player has taken and not handed in, the earliest expiry first: each one's name, status (active, ready to hand in, failed or expired), the faction that gave it, where it was taken, where it sends the player, when it expires, its reward, and what it asks for, with delivery progress. The list is the game's own from the last login, with every mission taken, handed in, failed, abandoned or redirected since applied. A mission's details come from the line the game wrote when it was accepted, so a mission accepted longer ago than the journals reach is listed with its name, status and expiry alone. A mission past its expiry is shown as expired by the clock, before the game says it failed. Passengers are not described.

## `commander_ranks`

`commander_ranks` gives the player's pilot ranks on each of the eight ladders (combat, trade, exploration, mercenary, exobiologist, CQC, federation and empire): the rank's number and English name, the percentage toward the next rank and the next rank's name. They are the game's lists of the last login, with every promotion since applied: progress made since then, short of a promotion, is not known until the next login. The Empire's ranks are named in their male form. It also gives the player's reputation with the four superpowers, as the game wrote it at the last login, a number from -100 to 100 with its word (hostile, unfriendly, neutral, cordial, friendly or allied, by the thresholds of Frontier's journal manual).

## `unclaimed_vouchers`

`unclaimed_vouchers` estimates how much the player holds in unclaimed bounties and combat bonds, by faction, with their sums. Every figure is an estimate: it is the awards the journals recorded since the last death, or since the oldest journal file read, less what they show as redeemed. The game awards some vouchers without a line and redeems some without naming a faction, so the true figure can be higher or lower. Where a redemption line gives a broker's share, the estimate takes off the amount before the share; the game's update 4.5.0.0 removed Interstellar Factors, which was such a broker. Vouchers of other kinds are not counted.

## `fines_and_bounties`

`fines_and_bounties` reports the fines and bounties on the player as the journal recorded them, not the vouchers the player earned. For the crime lines of the game's builds before update 4.5.0.0 it estimates them by faction and system: what the crime lines recorded, less what the payment lines cleared, with their sums. For the crime lines of update 4.5.0.0 it lists what each line wrote, jurisdiction by jurisdiction, under the game's own words, and gives no sum, since no source says what those figures mean; that reading rests on the community's documentation of the journal, not Frontier's. It does not follow a death or an expiry, and shows no notoriety, crime tier or where the player is wanted.

## `trade_log`

`trade_log` lists the player's purchases and sales at commodity markets, newest first, a page at a time, with their totals and, for each commodity, the tons bought and their cost, the tons sold of goods bought and their revenue, and the profit; and the latest price each commodity fetched at each station in a sale the game marked as at a black market, of stolen goods or of illegal goods. Every figure of a trade is the game's own but the profit, which is the sale's total less the game's own average price paid times its count, not the revenue less the cost; a sale of goods the player did not buy, such as goods stolen or collected, has no profit and is counted apart. The game writes a sale's three marks only when they are true, so a sale without one is not so marked; since update 4.5.0.0 stolen goods are also sold at a criminal faction's open market, marked stolen and not black market, and those sales are among the smuggling prices. Each trade shows the station the journal held the player at when its market was that station's, that station's government and the system's security as the game wrote them then, in the game's own words: since update 4.5.0.0 the game writes the government it wrote as Anarchy as Criminal, and the security it wrote as Anarchy as Un-policed. It can keep the trades since a time, of one commodity or with one mark. A smuggling price is the price the player was paid, not what a market pays now.

## `stored_ships`

`stored_ships` lists the ships the player has in storage, with where each is or when it arrives in transit, its value, what a transfer of it costs and takes, and its rebuy cost as the game wrote it with the ship's last loadout the journals hold, with when, beside the ship the player flies. Each ship's id is what `ship_loadout` and `engineering_plan` take in `ship_id`. The game writes its list only when the player opens a shipyard, so the answer is that list with every later swap, purchase, sale and transfer applied; a transfer's cost and time are those quoted to the station where the list was written.

## `stored_modules`

`stored_modules` lists the modules the player has in storage, by name, class and rating, with where each is, a transfer's cost and time, and its engineering: blueprint, grade, progress and experimental effect. It can keep only the modules of a name or kind, a class and a rating. The game writes its list only when the player opens outfitting, so the answer is that list with every later store, retrieval, purchase, sale and fetch applied. The modified values of a stored module are not shown.

## `powerplay_status`

`powerplay_status` gives the player's Powerplay pledge: the Power they are pledged to, their rank and merits as the game last wrote each, since when they are pledged, the merits the next rank takes and the merits still missing, and the merits earned in the current weekly cycle, with when the cycle started and ends. The game does not write the pledge at every login, so the server holds a pledge until a line says the player left; with no line of a pledge in the journals read, the player is not pledged, and the answer says how far back it read. The merits of a rank are the community's rule, and the cycle is taken to turn over on Thursdays at 07:00 UTC; the merits of a cycle are an estimate, since the game gives some merits without a merits line. The weekly assignments are not shown, because the journal does not hold them.

## `current_system_politics`

`current_system_politics` gives the politics of the system the player is in, as the game wrote them in its last line that placed the player there: the system's allegiance, government, security and controlling faction; its Powerplay state, the Powers there with their progress, and whether the controlling Power is the player's; each faction with its influence, state, government, allegiance, happiness, the player's reputation with it, and its active, pending and recovering states; and the conflicts between factions. Every word and number is the game's own. Other systems are not shown; `find_systems` searches them.

## `current_system_signals`

`current_system_signals` lists the signals the game has listed in the system the player is in: stations, installations, beacons, extraction sites, conflict zones, carriers and unidentified signal sources, each by the game's type and English name with how many of it the game listed at one time, and for a signal source its kind, threat level, when it expires and what spawned it. A carrier's name is another player's, so the carriers of each type are one row with a count and no name. The list is what the game wrote, not what is there now: it starts anew at each login and each arrival in another system, an expired signal source stays in it marked, and an empty list does not mean the system has none.

## `exobiology_log`

`exobiology_log` lists the player's exobiology, newest first, a page of at most 8 bodies at a time: each body the player sampled, or mapped and found genera on, with its system, whether it was mapped with the Detailed Surface Scanner, its genera and those of them with no species analysed there, and each species sampled there with how far its sampling got (`logged`, `sampled_once`, `sampled_twice`, `analysed` or `dropped`), its base value, and whether it was sold and for how much; and the count and base value of the analysed species not yet sold, on the bodies kept. With `bodies` it checks a list of up to 25 body names: each body named, mapped or not, or no record. It can keep the bodies of one system, or only the analysed species not sold. A body lists at most 12 genera in each of its two genus lists and 10 species, with a count of any left out. Only mapping gives genera; the full spectrum scan gives only a count of biological signals. A base value has no bonus and comes from a table bundled with the server, copied from EDDI, a value the sources dispute marked and a species the table lacks given none; a sale line can record a bonus on top of the value, which when not zero has been 4 times the value, and what earns it is not settled, so the unsold figures count base values only. Three rules are the server's own: a death loses all unsold data, as Frontier's guide says of a lost ship and players report of other deaths; each item of a sale, whose line names no body, is matched to the oldest unsold analysis of its species; and a Log on another body drops a species not finished. A sale item matched to no analysis, such as one analysed before the journal files read begin, is counted apart. No journal line gives where a sample was taken.
