# elite-mcp

A local [Model Context Protocol](https://modelcontextprotocol.io) server that lets Claude answer Elite Dangerous questions while you play.

**Status: the five searches of milestone 1, plus `find_stars` and `system_distance`.** The server speaks MCP over stdio and offers seven tools:

- `find_stations` searches Spansh for stations by services, material trader, technology broker, pad size and distance, or finds one station by its name with `station_name`.
- `find_commodity_markets` searches Spansh station markets for where to buy or sell a commodity near a system, filtered by price, stock or demand, distance and the age of the market data.
- `find_ships_and_modules` searches Spansh for stations near a system whose shipyard sells given ships or whose outfitting sells given modules, with an optional class and rating for each module, filtered by distance and the age of the shipyard or outfitting data.
- `find_bodies` searches Spansh for planets, moons and stars near a system by raw material share, surface signals such as biological or geological, ring hotspot minerals, ring type, kind of body, kind of volcanism (`volcanism`), atmosphere (`atmospheres`), landability, gravity and distance from the arrival star.
- `find_systems` searches Spansh for star systems near a system by the state of a minor faction in them, allegiance, security level, controlling Power, Powerplay state and population.
- `find_stars` searches Spansh for stars near a system by kind, such as neutron stars, white dwarfs or the stars a ship can scoop fuel from, by whether a star is its system's main star, and by distance from the arrival star.
- `system_distance` gives the straight-line distance in light years between two named systems and, given a ship's jump range, the least number of jumps of that range that covers it. It is not a route plotter: a real route can need more jumps, and a boosted one fewer.

Every search can be kept inside its reference system with `reference_system_only`: the stations, bodies or stars of that one system, or, with `find_systems`, the system's own row.

The research and decisions so far are in [`docs/`](docs/).

## What it will do

1. **Filtered searches** through public community APIs (Spansh first): station services nearby, bodies and planets, commodity markets, ships and modules for sale.
2. **Player state** read from the game's local journal files: materials and cargo, location and current ship, engineering progress, missions, ranks and fleet.

Searches come first; player state follows.

## How it runs

A single Go program that Claude Desktop or Claude Code starts on the same PC as the game and talks to over stdio. It is built on the official [`modelcontextprotocol/go-sdk`](https://github.com/modelcontextprotocol/go-sdk).

## Trying it

1. Build it, from the root of the checkout: `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`.
2. Add it to Claude Code with its absolute path, for example `claude mcp add elite -- C:/path/to/elite-mcp/bin/elite-mcp.exe`. For Claude Desktop, open Settings, Developer, Edit Config, add `"mcpServers": {"elite": {"command": "C:/path/to/elite-mcp/bin/elite-mcp.exe"}}`, then quit and restart Claude Desktop.
3. Ask a question that names a system, such as "Where is the nearest raw material trader to Sol with a large landing pad?", "Where is the cheapest Tritium near Sol with at least 1,000 in stock?", "Where is the nearest 5A frame shift drive to Deciat?" or "How far is Colonia from Sol, and how many jumps is that at 60 ly a jump?". The server does not know where you are, so always name the system to search from, or both systems of a distance.

## Where to look

- [`docs/status.md`](docs/status.md): current state and next steps.
- [`docs/decisions.md`](docs/decisions.md): what has been decided and why.
- [`docs/research/`](docs/research/): the research behind those decisions.
