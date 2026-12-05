# Feature requests from play, and where they fit

**Status:** proposed by Claude and approved by the owner on 2026-12-05, with the five decisions at the end. The search additions of group C were probed the same day and planned as two cycles, which the owner approved on 2026-12-05 (`docs/decisions.md`, "The star search is merged; the search additions are planned"). `docs/plan.md` is not yet updated: the rest goes into the milestone 2 plan when it is written.

**Source:** the owner gave `docs/features.md` to the chat session they use while playing and asked what was missing. It answered from one long session of engineering two ships. Its 17 requests are restated here in general terms; nothing from that play session is recorded.

## What was checked

- **The journal files on the build PC**, read-only, for the names of events and fields only: 22 journal files, 124 kinds of event, and the companion files.
- **Spansh**, with 10 read-only calls, and 95 more when the search additions were planned: `docs/research/verification/spansh-probes.md`, sections 13 and 14.
- **The journal research:** `docs/research/journal-files.md`.

Nothing here was checked against the game's official journal manual a second time. "Not seen" below means not in the local files.

## The requests, by what they need

### A. The journal already holds it: additions to milestone 2

These need no new data source. Each fits a step milestone 2 already has.

| Request | Finding | Fits |
|---|---|---|
| Engineering state of each module of the current ship | The `Loadout` event gives, for each engineered module, the blueprint, the grade (`Level`), the progress within the grade (`Quality`, 0 to 1), the experimental effect and the modified values. | Location and ship |
| Jump range | `Loadout` gives `MaxJumpRange`, `UnladenMass`, `FuelCapacity` and `CargoCapacity`. | Location and ship |
| Power used | `ModulesInfo.json` gives the power draw and priority of each module. The game rewrites it only when the player opens the right-hand panel, so it can be out of date. | Location and ship |
| Power available | Not a field. An engineered power plant's capacity is among its modified values; a stock one needs a small table of power plants, which the owner approved. | Location and ship |
| Credits | `LoadGame` gives credits at game start; `Status.json` gives the balance while the game runs. | Location and ship |
| Engineer rank progress in percent | `EngineerProgress` gives `RankProgress` beside `Rank`. | Engineering progress |
| Material caps beside counts | Already in the outline. The answer should give the cap and the room left for each material. The caps for grades 1 to 4 are community figures. | Materials and cargo |
| Stolen cargo, and legal state | `Cargo.json` marks each item `Stolen`. `Status.json` has a `LegalState`. Nothing found says which goods are illegal at a given station. | Materials and cargo |
| Unclaimed bounties and combat bonds | The `Bounty`, `FactionKillBond` and `RedeemVoucher` events are all present. The total is every award since the last redemption of its type, lost on death. It can span several journal files, so it needs the history index that missions and the fleet need. | Missions and ranks |
| The route plotted in the galaxy map | `NavRoute.json` lists the jumps with each star's class. It answers "how many jumps, and can I refuel on the way" for the route the game itself plotted. Not asked for, but it covers part of the jump-count request. | Location and ship |

### B. Needs reference tables: an engineering planner

These are the three requests the play session ranked highest, and a fourth. All are calculations over tables of game facts, joined with the player's materials and loadout from milestone 2.

| Request | What it needs |
|---|---|
| Experimental effects in "what am I missing?" | Recipes for experimental effects, beside the blueprint recipes the outline already bundles. |
| A shopping list for a whole plan | Input: a list of entries, each a module, a blueprint, a target grade and an optional experimental effect, with a free label such as the ship it is for. Output: total need for each material, what the player holds, each shortfall, and which entries share a material. The starting grade of an installed module comes from the loadout. |
| Rolls for each grade | An estimate only. The number of rolls varies, and the figures are community ones. The answer must give a range and say so. |
| Material trader sums | Each material's category, group and grade, and the trader's exchange rates. Answers "what is the cheapest way to get N of this from what I hold?" |
| An engineer reference | Each engineer's system and base, how to unlock them, and which blueprints they offer to which grade. Whether the base has a shipyard is a station search, not a table. |

**Where the rules would live.** `gamedata` owns the tables. A new domain package owns the calculations (recipe totals, trader conversion) and imports only `gamedata`. The tools join its answers with a snapshot from `commander`. `commander` stays about the player's state. The server stays stateless: a plan is passed in with each call and is never stored.

**What this depends on.** `docs/plan.md`, section 9.5, already lists where the tables come from and under what terms as an open question for the owner. This group makes that question bigger: four tables in place of two. It needs research into sources and licences before a plan can be written.

### C. Spansh can answer it: additions to the searches

| Request | Finding |
|---|---|
| Volcanism filter on `find_bodies` | Works. Spansh lists 22 values; the filter narrowed 1,973 landable bodies to 35, and every row matched. |
| Atmosphere filter on `find_bodies` | Works. Spansh lists 78 values; `Thin Ammonia` found 33 bodies within 50 ly of Sol, all landable. A body that can be landed on has no atmosphere or a thin one. |
| The faction state `None` in `find_systems` | Spansh filters on it (158 of 172 systems near Sol). The tool matches state names against Spansh's own list, and a test covers `none`, so this should work today. The cycle plan proves it end to end and says so in the tool's description. |
| Secondary faction states in `find_systems` | **Cannot be done with Spansh.** The state filter matches a faction's main state only, and none of the three shapes tried for a filter on active states was applied. A row already shows a faction's active states, so they can be read, not searched. |
| Look up one named station | Works through the station search: a name given as a list is an exact match. The cheapest form is a name filter on `find_stations`, whose rows already list services, pad size and type. The match is case-sensitive, so `jameson memorial` finds nothing; Spansh has a name lookup that ignores case, and the plan resolves the name through it first. |
| Look up one named system | `GET /api/system/{id}` returns the whole system, 40 to 50 KB, so a summary tool would need a design. Decided: no such tool. A switch keeps a search inside the reference system, so the existing tools answer "which stations, or bodies, are in this system?". Probed: a filter on the system's name does it, for every kind of search. |
| Jumps between two systems at a jump range | Decided: the straight-line distance between two named systems and the least possible number of jumps at a range. Spansh's route plotters, which are job APIs polled for a result, stay out, as the approved plan has it. Probed: the system lookup gives coordinates, and the distance worked out from them is the one Spansh reports. |

### D. Not visible in the data

| Request | Finding |
|---|---|
| Pinned blueprints | No event for pinning was found among the 124 kinds in the local files. Unless the journal manual shows one, the server cannot know what is pinned, and the engineer tool's description should say so. |
| Whether a stored ship was bought pre-built for ARX | The stored-ship records hold no such field. The current ship's rebuy cost is in `Loadout`. |

### Agreed as out of scope

Game mechanics, the current meta and damage calculations stay with web search, as the play session itself said.

## Order (approved)

1. **Finish the star search** (in progress).
2. **Search additions**, as small cycles in the style of the star search: the body filters, the named station lookup, the faction states, the distance between two systems. Each is independent of the others.
3. **Milestone 2 with the additions of group A.** Its own plan is still owed, and so are its two inputs: reading how the reference project handles the journal, and a test with the game running.
4. **The engineering planner (group B)**, after the milestone 2 steps it reads from: location and ship, and materials.

One change to milestone 2's order follows from the play session's ranking: the engineering steps move ahead of missions, ranks and the fleet.

## Decisions (owner, 2026-12-05)

Each was put to the owner with a recommendation; all five follow it. The record is in `docs/decisions.md`, "More features, from a play session".

1. **Order:** as above.
2. **Power available:** bundle a small table of stock power plant capacities. No other module figures.
3. **Jumps between systems:** the straight-line distance and the least possible jumps. No route plotter.
4. **Named places:** a station-name filter on `find_stations` and a switch that keeps a search inside the reference system. No system summary tool.
5. **Table sources and licences:** research started the same day; the report is `docs/research/reference-data-sources.md`.
