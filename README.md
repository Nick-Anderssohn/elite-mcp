# elite-mcp

A local [Model Context Protocol](https://modelcontextprotocol.io) server that lets Claude answer Elite Dangerous questions while you play.

**Status: the searches of milestone 1, and the first player-state tools of milestone 2: `commander_status`, `ship_loadout`, `plotted_route`, `materials`, `ship_cargo`, `engineers`, `engineering_plan`, `material_trade`, `missions` and `commander_ranks`.** The server speaks MCP over stdio and offers seventeen tools:

- `find_stations` searches Spansh for stations by services, material trader, technology broker, pad size and distance, or finds one station by its name with `station_name`.
- `find_commodity_markets` searches Spansh station markets for where to buy or sell a commodity near a system, filtered by price, stock or demand, distance and the age of the market data.
- `find_ships_and_modules` searches Spansh for stations near a system whose shipyard sells given ships or whose outfitting sells given modules, with an optional class and rating for each module, filtered by distance and the age of the shipyard or outfitting data.
- `find_bodies` searches Spansh for planets, moons and stars near a system by raw material share, surface signals such as biological or geological, ring hotspot minerals, ring type, kind of body, kind of volcanism (`volcanism`), atmosphere (`atmospheres`), landability, gravity and distance from the arrival star.
- `find_systems` searches Spansh for star systems near a system by the state of a minor faction in them, allegiance, security level, controlling Power, Powerplay state and population.
- `find_stars` searches Spansh for stars near a system by kind, such as neutron stars, white dwarfs or the stars a ship can scoop fuel from, by whether a star is its system's main star, and by distance from the arrival star.
- `system_distance` gives the straight-line distance in light years between two named systems and, given a ship's jump range, the least number of jumps of that range that covers it. It is not a route plotter: a real route can need more jumps, and a boosted one fewer.
- `commander_status` reads the game's journal files on this PC and says where the player is (system, body, station, whether docked, landed or on foot), which ship they fly, their credits and their legal state, with how old the answer is. It returns the commander's name and the ship's name and ident, and changes nothing.
- `ship_loadout` reads the same files and says what is fitted to the ship the player flies: each module by its English name, class and rating with the game's code, and its engineering (engineer, blueprint by the journal's name and by its English name, grade, progress through the grade, experimental effect); the game's MAX jump range, masses and capacities; and the power its modules draw against what its power plant gives. The game writes no loadout after an engineering roll, so the server applies every roll and module change since the game's last loadout. Up to 10 modules, named by slot, name or kind, can be listed with their modified values, and the list can be kept to the engineered modules or those not engineered. It returns the ship's name and ident, and changes nothing.
- `plotted_route` reads the route plotted in the game's galaxy map from `NavRoute.json`: the jumps left from the player's system and their length, and for each stop ahead the class of its arrival star and whether a ship can scoop fuel from it. It is the game's route, not one the server plans.
- `materials` says how many of each raw, manufactured and encoded material the player holds, with its grade, its cap, the room left under the cap and whether a material trader deals in it. The counts are the game's last full list, written at each login, with every later collection, trade, engineering roll, synthesis and the like applied, each clamped at the cap as the game does. Up to 20 materials can be named, loosely; the list can be kept to one category, one grade, or the materials at their cap.
- `ship_cargo` says what is in the ship's cargo hold, from the game's `Cargo.json` or its last journal line that listed the hold: each kind of goods with its tons, how many are stolen and whether it is for a mission; the tons used, the hold's capacity from the ship's last loadout and the room left; the stolen units in all; and the player's legal state. It is the ship's hold, never the SRV's.
- `engineers` lists the game's engineers with the player's progress with each: the stage (not met, known, invited, acquainted, unlocked or barred), the rank, and the percentage toward the next rank as the game last wrote it; with where each engineer is, how to find, be invited by and unlock them, and which kinds of module each works on, to which grade, from tables bundled with the server. Up to 5 engineers can be named, loosely, for their rows in full; the list can be kept to one stage or to the engineers who work on one kind of module. It cannot know which blueprints are pinned, because the game writes no line for pinning.
- `engineering_plan` works out what an engineering plan for the ship takes, from a plan of up to 11 entries passed with the call and never stored, each a blueprint to a grade on a fitted module or a kind of module, with an optional experimental effect and engineer: for each entry, where it starts from the module's engineering, the engineer assumed when none is named, and the rolls and materials of each grade still to do and of the effect; for the whole plan, each material's need, what the player holds and the shortfall, and the rolls in all. A grade takes 5 − rank + grade rolls, counted as the full path, with a note when the game may let the player move up one roll early. The recipes come from tables bundled with the server; Merc Coin, the cost of the blueprints of 2026, is shown and not compared with anything the player holds.
- `material_trade` works out the cheapest trade at a material trader for more units of one material, from the materials the player holds: each material that can pay, alone, how many units it pays and gets at the trader's rates (6 for 1 a grade up, 1 for 3 a grade down, 6 for 1 between groups of one kind, multiplied together), whether that is the whole count, and what is left after, never taking the material over its cap. Given an engineering plan in the form `engineering_plan` takes, it never spends a material below what the plan needs. It does not say where a trader is.
- `missions` lists the missions the player has taken and not handed in, the earliest expiry first: each one's name, status (active, ready to hand in, failed or expired), the faction that gave it, where it was taken, where it sends the player, when it expires, its reward, and what it asks for, with delivery progress. The list is the game's own from the last login, with every mission taken, handed in, failed, abandoned or redirected since applied. A mission's details come from the line the game wrote when it was accepted, so a mission accepted longer ago than the journals reach is listed with its name, status and expiry alone. A mission past its expiry is shown as expired by the clock, before the game says it failed. Passengers are not described.
- `commander_ranks` gives the player's pilot ranks on each of the eight ladders (combat, trade, exploration, mercenary, exobiologist, CQC, federation and empire): the rank's number and English name, the percentage toward the next rank and the next rank's name. They are the game's lists of the last login, with every promotion since applied: progress made since then, short of a promotion, is not known until the next login. The Empire's ranks are named in their male form.

Every search can be kept inside its reference system with `reference_system_only`: the stations, bodies or stars of that one system, or, with `find_systems`, the system's own row.

A search does not start from the player's position by itself: it needs its reference system named. `commander_status` gives the system the player is in.

The research and decisions so far are in [`docs/`](docs/).

## What it will do

1. **Filtered searches** through public community APIs (Spansh first): station services nearby, bodies and planets, commodity markets, ships and modules for sale. Built.
2. **Player state** read from the game's local journal files: materials and cargo, location and current ship, engineering progress, missions, ranks and fleet. Being built: where the player is, their ship, its loadout, engineering and power, the plotted route, their credits, their materials, the ship's cargo, their progress with the engineers, the engineering planner's plans, their missions and their pilot ranks are done.

## How it runs

A single Go program that Claude Desktop or Claude Code starts on the same PC as the game and talks to over stdio. It is built on the official [`modelcontextprotocol/go-sdk`](https://github.com/modelcontextprotocol/go-sdk).

## Trying it

1. Build it, from the root of the checkout: `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`.
2. Add it to Claude Code with its absolute path, for example `claude mcp add elite -- C:/path/to/elite-mcp/bin/elite-mcp.exe`. For Claude Desktop, open Settings, Developer, Edit Config, add `"mcpServers": {"elite": {"command": "C:/path/to/elite-mcp/bin/elite-mcp.exe"}}`, then quit and restart Claude Desktop.
3. Ask a question that names a system, such as "Where is the nearest raw material trader to Sol with a large landing pad?", "Where is the cheapest Tritium near Sol with at least 1,000 in stock?", "Where is the nearest 5A frame shift drive to Deciat?" or "How far is Colonia from Sol, and how many jumps is that at 60 ly a jump?". A search needs the system to search from named, or both systems of a distance; `commander_status` gives the system you are in, so Claude can ask it first.
4. Ask about yourself: "Where am I right now, and am I docked?", "How many credits do I have?", "What ship am I flying?", "What engineering does my frame shift drive have?", "How much power do my modules draw, against what my power plant gives?", "How many jumps are left on my plotted route?", "How much Arsenic do I have, and how much more can I hold?", "What is in my cargo hold, and how much room is left?" or "Which engineers have I unlocked, and at what rank?".

### The journal folder

The state tools, `commander_status`, `ship_loadout`, `plotted_route`, `materials`, `ship_cargo`, `engineers`, `engineering_plan`, `material_trade`, `missions` and `commander_ranks`, read the game's journal folder. On Windows the server finds it by itself: `Frontier Developments\Elite Dangerous` in your Saved Games folder. If the game writes its journals somewhere else, or on another system, start the server with `--journal-dir` set to the absolute path of the folder that holds the `Journal.*.log` files, for example `claude mcp add elite -- C:/path/to/elite-mcp/bin/elite-mcp.exe --journal-dir=D:/Games/Journals`, or in Claude Desktop's config `"args": ["--journal-dir=D:/Games/Journals"]` beside `"command"`. The server only reads that folder; it never writes to it.

## Licence

Licensed under the [Apache License 2.0](LICENSE). [`NOTICE`](NOTICE) credits the data it copies: the module names come from [EDDI](https://github.com/EDCD/EDDI). Elite Dangerous and its game data belong to Frontier Developments plc, are not covered by this licence, and this project is not affiliated with or endorsed by Frontier.

## Where to look

- [`docs/status.md`](docs/status.md): current state and next steps.
- [`docs/decisions.md`](docs/decisions.md): what has been decided and why.
- [`docs/research/`](docs/research/): the research behind those decisions.
