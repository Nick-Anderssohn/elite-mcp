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

## Second round, from live use (2026-12-06)

**Status:** recorded on 2026-12-06. Nothing here is decided or ordered yet, apart from the two findings and the one request that are named below as planned for a tuning cycle.

**Source:** the owner's chat session, using the built server for the first time while playing, with the game running. It reported two findings about `commander_status` and then six requests, ranked by how much each would help. They are restated here in general terms; nothing from that play session is recorded.

### What was checked

- **The journal files on the build PC**, read-only, on 2026-12-06, for the names of events and keys and for counts only: 29 journal files and the companion files.
- **The game's journal documentation** (elite-journal.readthedocs.io, the pages "Status file", "Station services" and "Startup"), for the values of `LegalState` and for how a ship's name and ident are written.

"Seen" below means in the local files.

### Findings about tools that are built

| Finding | What was found | Fits |
|---|---|---|
| `legal_state` returned `Allied`, where a reader expects `Clean` | The server passes on the game's own word, and the game wrote `Allied`. The documentation lists nine values (`Clean`, `IllegalCargo`, `Speeding`, `Wanted`, `Hostile`, `PassengerWanted`, `Warrant`, `Allied`, `Thargoid`) and explains none. The server's texts name only two of them. | Planned for cycle 22 |
| A ship with no name came back as an empty name | The game writes an unnamed ship three ways: an empty name, a name of one space, or no name key at all (a stored ship at the station the list was written at). It also writes an empty ident on the login line for a ship whose loadout line carries the ident the game gave it, so "the ident the player gave the ship" is wrong for such a ship. | Planned for cycle 22 |

### The requests

| # | Request | What was found | What it would need |
|---|---|---|---|
| 1 | The last known loadout of a ship that is not the one flown, in `ship_loadout` and `engineering_plan`, with how old it is | The game writes a `Loadout` line whenever the player boards a ship, with the ship's id. `commander` already keeps a loadout for each ship it has read. | A way to name another ship in the two tools (by id, ident, name or type); a need that walks back to that ship's last loadout line; a rule for a ship that was sold. The power draw is of the ship flown only, since `ModulesInfo.json` is. |
| 2 | Powerplay and the politics of the current system | Replaced the same day by the Powerplay requests below, which ask for more. | See "The Powerplay requests". |
| 3 | The rebuy cost, in `ship_loadout`, and for a stored ship where known | `Loadout` has `Rebuy` on every line seen (106 of 106). The list of stored ships has a `Value` and no rebuy cost, so a stored ship's is the one on its last loadout line, when one is held. | One field for the ship flown. For stored ships it rides on request 1. |
| 4 | Ammunition for each weapon in `ship_loadout`; and what the player can synthesise from the materials held, and how many times | `Loadout` gives `AmmoInClip` and `AmmoInHopper` for each weapon, as of the loadout line, not live. A `Synthesis` line is decoded today only for the materials it spends. | The ammunition is two fields, with a clear statement of their age. The synthesis sums need a table of synthesis recipes, so research into a source and its licence first, as for the tables of group B. |
| 5 | A station name for each stored ship and module | **The journals hold the names; the server does not read far enough to find them.** The server names a station only from a journal line it has read that gives the station with its market id, and a question reads only as far back as its own needs take it. On the build PC the newest list of stored modules named 10 stations; the lines naming them lay 0, 3, 6, 13, 14, 17, 19, 23, 23 and 23 files back, all inside the look-back. So the answer had no name for most of them, and would have had more after a question that reads further back. | A need of `stored_modules` and `stored_ships`: read back until every station the lists name has a name, or the look-back ends. No outside lookup is needed for a station the player has docked at within the look-back. Planned for the same cycle as the two findings (owner, 2026-12-06), because the answer depends today on what was asked before. |
| 6 | `engineering_plan`: a grade above the player's rank with the engineer does not count the rolls that raise the rank | By design the grade is counted at the lowest rank that allows it and marked `rank_must_rise_first`, and the description says so. No total says that the real number of rolls is higher. | Either an estimate of the rolls that raise the rank, which needs a rule for how rank rises that the project does not have, or a plain note on the plan's totals that they leave those rolls out. The note is small; the estimate needs research. |

### The Powerplay requests (2026-12-06, replace request 2)

**Source:** the same chat session, later the same day. The player is pledged to a power and plays Powerplay every week. Which power is not recorded here.

**What was checked:** the local journal files again (130 kinds of event; key names, counts and the game's own state words only), the documentation's "Powerplay" page, and what the search tools and the Spansh probes already hold.

| # | Request | What was found | What it would need |
|---|---|---|---|
| P1 | A `powerplay_status` tool: the pledged power, rank, merits in all and this cycle, time pledged; the time until the weekly cycle ends; the weekly assignments with their progress and reward; what the next rank unlocks and what it costs | **Held:** the login writes a `Powerplay` line (`Power`, `Rank`, `Merits`, `TimePledged`). `PowerplayMerits` (`MeritsGained`, `TotalMerits`) and `PowerplayRank` (`Rank`) follow as they happen; both were seen (21 lines and 1) and neither is on the documentation's page, which lists only the older events. **Not held:** merits this cycle has no field, and neither has the end of the cycle. **The weekly assignments are not in the journal:** no event and no key of the 130 kinds seen names one, the login's mission list holds none, and the documentation has none. | New decoders and state in `commander`, and one tool. Merits this cycle would be a sum of `MeritsGained` since the cycle began, an estimate from the lines held, and it and the countdown need the time the weekly cycle turns over, which is a game fact to be sourced, not a journal value. The tool says plainly that the game writes no assignments. The rank rewards need a bundled table, so research into a source and its licence first. |
| P2 | The Powerplay and faction state of the current system: the controlling power, the state, the other powers, the tug of war; whether it is hostile ground for the player's pledge; each faction with its influence, allegiance, government, state and the player's reputation | **All held, as of the last jump or login.** `FSDJump` and `Location` carry `PowerplayState` (seen: `Unoccupied`, `Exploited`, `Fortified`, `Stronghold`) and `Powers`. A system a power controls also has `ControllingPower`, `PowerplayStateControlProgress`, `PowerplayStateReinforcement` and `PowerplayStateUndermining`. An unoccupied one has `PowerplayConflictProgress`, a list of `Power` and `ConflictProgress`. The `Factions` list is as recorded under request 2 before. "Hostile ground" is not a field. | New decoders and state, and a tool or an addition to `commander_status`. The server can say whether another power than the player's controls the system; what the game does to the player there is game mechanics, which stay out. This is also the data that would settle what the legal state `Allied` means. |
| P3 | Systems by Powerplay state relative to the player's pledge: reinforcement, acquisition and undermining systems, nearest first | **Partly there.** `find_systems` already filters by controlling power and by Powerplay state, nearest first. Missing: taking the player's power from the journal, as a search already takes the player's system; and the game's three kinds. Reinforcement is "systems the player's power controls" and undermining is "systems another power controls", which today's filters can say. Acquisition is an unoccupied system the player's power can reach: Spansh lists a system's powers on each row, but whether it can filter on that list has not been probed. | A Spansh probe of a filter on a system's list of powers; then a design for "relative to my pledge" that keeps the rule of cycle 20: the search side asks a function for the player's value and imports nothing of the state side. A search by the player's power sends that power's name to Spansh, which the tool must say. |
| P4 | Rare goods near the player in `find_commodity_markets`, with the allocation limit | `Market.json` marks each item `Rare`. Whether Spansh's commodity search holds rare goods, marks them or knows an allocation is not known: the earlier probes did not look. | A Spansh probe first. |
| P5 | The reputation with each superpower | **Held.** The login writes a `Reputation` line with `Empire`, `Federation`, `Alliance` and `Independent` (35 of 35 logins). The navy ranks are already in `commander_ranks`. | One decoder and a few fields, in `commander_ranks` or the new Powerplay tool. |
| P6 | `ship_cargo` marks Powerplay goods, and says whether carrying them is risky where the player is | **Not marked by the game.** A cargo item has `Name`, `Name_Localised`, `Count`, `Stolen` and, for a mission, its id. The documentation has `PowerplayCollect` and `PowerplayDeliver` lines; none was seen. | A list of the Powerplay goods' codes, which is a small table to be sourced, or the two lines above. The risk is game mechanics; the most the server can add is who controls the system, from P2. |

**How they hang together.** P1, P2 and P5 are journal work of one kind and could be one cycle: the Powerplay and reputation lines, the place line's Powerplay and faction keys, and one or two tools. P3 and P4 start with Spansh probes. P6 follows P2. None is decided or ordered yet.
