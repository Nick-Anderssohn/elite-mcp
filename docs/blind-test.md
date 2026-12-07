# Blind test of the tool descriptions

**Status:** run by Claude on 2026-12-06, on the owner's word, against `main` at `b7ed7c4`, the code of the owner's own copy of the server. Nothing was changed in the code. What it found waits for the owner's decision and would go into the next tuning cycle.

The test is the first of the two checks of `docs/plan.md`, section 8: a reader who has only the server's instructions and tool list writes the call it would make for each question, and the calls are made against the built server. A wrong tool or a wrong argument is a finding about a description.

## In short

- **No reader picked a wrong tool or wrote an invalid argument**, in 80 questions and 87 calls.
- **Round 1, the 50 acceptance questions: 50 of 50** called the right tool first and passed their scenario's own check.
- **Round 2, 30 new questions in a player's wording: 28 answered as well as the server allows.** In the other two the reader made one call on a guess, for something no tool gives.
- **The readers' doubts found one fault in what is built** (finding 1) and six gaps in the descriptions.

## How it was run

**The readers.** Ten fresh agents, on Opus at the `xhigh` effort setting, each given two files that hold the server's instructions and, for each of the 20 tools, its name, description and input schema (84,000 characters), exactly as the built program lists them. Each was told to read nothing else and to call no tool, and to write for each question the calls it would make, why, and what in the descriptions left it unsure. An agent of the general kind starts with this project's `CLAUDE.md` in its context, which describes the tools; the read-only search agent does not, so that kind was used. This was checked before the test.

**Round 1.** The 50 questions of `docs/acceptance-questions.md`, ten to a reader, mixed over the tools. The questions were given new numbers, because an id such as `S1` or `M1` names its tool. S1 and S6, which differ only in naming a system, went to different readers.

**Round 2.** Thirty new questions, six to a reader, written by Claude as a player would type them: slang (`mats`, `G5 dirty drives`), a ship named instead of a pad size, questions that take two calls, and questions no tool can answer. Round 2 was added because round 1 alone is a weak test: the reference call of 26 of the 50 questions is an example in its tool's description (nine of them the empty call of a tool with no arguments).

**Making the calls.** A throwaway harness in a scratch worktree made each call against the built program. It is not committed; the worktree is removed. A search was asked against the real Spansh, by a program given the hand-built journal folder whose player is in Sol. A state question was asked against its scenario's own hand-built folder, moved in time. No program read the real journal folder. In round 1 each answer was judged by its scenario's own `Check`, and by a row where the scenario wants one. The harness was first run on the scenarios' own calls: 50 of 50 passed. Round 2 has no checks: Claude judged each call by the schema and by what came back.

## Results

**Round 1.** All 50 called the right tool first and passed. 43 calls were the same as the scenario's reference call. Six added a `limit` (25, and 100 on `plotted_route`) to get a whole list in one page. One gave the three strengths of a volcanism in another order.

**Round 2.** 37 calls for 30 questions. Every call was valid under its tool's schema, and every tool chosen could answer its part.

| Id | Question | Calls the reader wrote | Verdict |
|---|---|---|---|
| F1 | Where's the closest encoded mat trader? I'm flying a Cutter. | `find_stations`: `material_trader` encoded, `large_pad_only`, no system | Right |
| F2 | Do I have enough mats to take my thrusters to G5 dirty drives? | `engineering_plan`: Dirty Drive Tuning, grade 5, `fitted_module` thrusters | Right |
| F3 | What's my Powerplay rank and how many merits do I have this week? | None: "no tool reports Powerplay rank or merits" | Right |
| F4 | How many jumps is it to Colonia in the ship I'm in? | `ship_loadout`, then `system_distance` to Colonia with that jump range | Right |
| F5 | Which Power controls the system I'm in right now? | `find_systems`: `reference_system_only`, no system | Right |
| F6 | Where did I leave my Python? | `stored_ships` | Right |
| G1 | I've got 120 Void Opals to sell. Who pays best within 30 ly of Deciat? Small outposts are no good, I'm in a Type-9. | `find_commodity_markets`: Void Opal, sell, 30 ly, large pad, `min_quantity` 120 | Right |
| G2 | Is my FSD fully engineered or is there still some of the grade left to roll? | `ship_loadout`: `modules` frame shift drive | Right |
| G3 | Who can do grade 5 multi-cannon upgrades, and have I unlocked any of them? | `engineers`: `offers` multi-cannon | Right |
| G4 | What's my reputation with the Federation? | `commander_ranks`, to give the navy rank and say reputation is not shown | Right: no tool gives it, and the reader knew |
| G5 | Nearest neutron star to me? | `find_stars`: neutron star, no system | Right |
| G6 | I'm 8 short on Chemical Manipulators. What should I trade in to get them? | `material_trade`: Chemical Manipulators, 8 | Right |
| H1 | Where can I sell my exploration data near Sol? I'd also like a shipyard at the same station. | `find_stations`: `services` universal cartographics and shipyard | Right |
| H2 | Have I got any spare shield boosters in storage, and are any of them engineered? | `stored_modules`: `module` shield booster | Right |
| H3 | What would it cost me in materials to get both my multi-cannons to grade 5 overcharged with autoloader? | `ship_loadout` for the two slots, then `engineering_plan` with one entry for each slot | Right |
| H4 | Am I going to run out of power if I deploy hardpoints? | `ship_loadout` | Right |
| H5 | How long until my next mission runs out? | `missions` | Right |
| H6 | Where can I find Tellurium near Achenar? I want somewhere I can land. | `find_bodies`: `materials` Tellurium | Right |
| I1 | Find me Federation systems in civil war within 50 ly of Sol. | `find_systems`: allegiance federation, `faction_states` Civil War, 50 ly | Right |
| I2 | Where's the nearest place I can buy both an 8A power plant and a 7A frame shift drive? It has to take a Corvette. | `find_ships_and_modules`: both modules, large pad, no system | Right, but see finding 2 |
| I3 | How many bounties am I holding for the faction that owns this station? | `commander_status`, `unclaimed_vouchers`, then `find_stations` by name, hoping its row names the owner | Partly: no tool names a station's owner |
| I4 | What's the most Proto Light Alloys I can carry, and how many do I have? | `materials`: `names` Proto Light Alloys | Right |
| I5 | Which of my ships is closest to me, and what would it cost to bring it here? | `stored_ships`, `commander_status`, then `system_distance` to each ship's system | Right |
| I6 | List every material trader within 40 ly of Sol. I want all of them, not just the first page. | `find_stations`: `services` material trader, 40 ly, `limit` 25, then the page `next_page` gives | Right |
| J1 | Where is Felicity Farseer and what does she work on? | `engineers`: `names` | Right |
| J2 | I want to unlock an engineer who does G5 FSDs. Who is it, where are they and what do they want? | `engineers`: `offers` frame shift drive, then `names` of those at grade 5 | Right |
| J3 | Any black holes within 200 ly of Sol? | `find_stars`: black hole, 200 ly | Right |
| J4 | How much is my ship's rebuy? | `stored_ships`, hoping `flying` holds the ship's value | No tool gives it; one call wasted |
| J5 | Do I have any limpet controllers fitted? | `ship_loadout`: `modules` limpet controller | Right |
| J6 | What's my bounty? Am I clean? | `commander_status` | Right for the legal state; no tool gives a bounty on the player |

One live call of about seventy failed with "Spansh could not be reached, or is limiting requests" and passed when it was repeated.

## Findings

Each was checked against the built program or the code, not taken from a reader's word.

### 1. A word that is both a module's name and a kind finds different modules, depending on what is there

Two readers asked whether `frame shift drive` also means a drive with supercruise overcharge. It depends on what else is there, and it should not.

- With a plain drive and an overcharge drive both stored, `stored_modules` with `module` `frame shift drive` keeps the plain one only.
- With only an overcharge drive stored, the same call keeps it.
- `FSD` keeps both, in either case.

The cause is the order `findModules` reads a word in (`internal/statetools/fitted.go`): first the modules whose name in the table is the word, and only when none is there the modules of the kind. "Frame Shift Drive" is the plain drive's name and the kind's name. A probe of `findModules` with the two module codes showed the three cases above.

- **Where it shows.** In `stored_modules`, in `modules` of `ship_loadout`, and in `fitted_module` of `engineering_plan`, all of which read a word through `findModules`. A ship has one of each core module, so the ship's own frame shift drive is found either way; among fitted modules it shows only with two of one kind under different names, such as a cargo rack and a corrosion resistant one. Storage is where it bites.
- **How wide.** 23 of the 89 kinds have this shape, a module named as the kind beside others of the kind: frame shift drive, shield generator (bi-weave, prismatic), thrusters (enhanced performance), power plant and power distributor (Guardian), cargo rack (corrosion resistant), and seventeen more. Only the frame shift drive was probed; the others follow from the same code.
- **Why it matters.** The example in the description of `stored_modules` is this call. A player who stored an engineered plain drive when fitting an overcharge drive, and keeps a second overcharge drive in storage, is told of one drive.
- **The description.** It says `module` keeps "the modules of one name, such as Frame Shift Drive, or of one kind, such as frame shift drive". Matching ignores case, so the two spellings are one word, and the text promises a difference the server cannot make.
- **A way to fix it.** A kind's own name names the kind, as `gamedata.FindModuleGroups` already rules for kinds among themselves. The rule and its wording are a decision for the plan.

### 2. `find_ships_and_modules` does not read `FSD`, and does not name the overcharge drive

- `FSD` is refused, and the error offers "Guardian FSD Booster" and "Rocket Propelled FSD Disruptor". Both are wrong, and the state tools read `FSD` as Frame Shift Drive since cycle 23.
- The description says a drive with supercruise overcharge "has a module name of its own" and does not give it. One reader said it could not search for that drive, not knowing the name. Spansh's name is "Frame Shift Drive (SCO)".
- A search for a `Frame Shift Drive` finds stations that sell the plain drive. A player who asks for "a 5A FSD" today may well want the overcharge drive. Two readers saw this and still searched the plain drive alone; one noted that a single call for both would need one station to sell both.

### 3. A final `s` is forgiven for the state tools' names and not for Spansh's

`Void Opals` is refused with the closest name, "Void Opal", so it costs one more call. Cycle 23 gave the names of materials, modules and kinds of module this tolerance; commodities, ships and the modules of a search do not have it.

### 4. `ship_loadout` does not say that the ship's figures come with a `modules` filter

Three readers left `modules` out when they wanted the jump range or the power, "to be safe". The figures do come with the filter. One sentence would say so, and the answers would be smaller.

### 5. `engineering_plan` does not say that `fitted_module` must find one module

A kind fitted twice is refused, and the error names the slots to choose from, which is good. The field's text does not say it. The reader looked the slots up with `ship_loadout` first, which is also the right way.

### 6. The second example of `find_systems` adds `power_state` to a question about control

The reader of Y3 was unsure whether "controls" means fortified and stronghold systems only, because the example for a controlling Power adds `power_state` `["fortified", "stronghold"]`. It left the filter out, which is right.

### 7. What the server cannot give is said for some things and not for others

- **Said, and it works:** Powerplay rank and reputation. `commander_ranks` says neither is shown, and both readers answered rightly.
- **Not said:** the rebuy cost, the faction that owns a station, and a bounty on the player. For the first two a reader made a call on a guess. `stored_ships` could say that `flying` holds the ship's type, name and ident and no value.

### Smaller doubts, with no change proposed

- `engineers`: the fields of a short row are not listed. The reader assumed the rank is among them, and it is.
- `find_stations`: the values of `services` are not explained. The readers knew from the game that exploration data is sold at Universal Cartographics.
- `find_stations`: nothing says whether a `technology_broker` or `material_trader` kind also needs the service named in `services`. It does not.
- `find_systems`: a row without Powerplay fields cannot tell "no Power" from "no data".
- `find_bodies`: the hotspot example has `min_count` 2, which one reader took for a possible hint.

## Limits of this test

- **The readers were careful ones.** Opus at `xhigh` reads every line. A lighter or faster model may go wrong where these only hesitated, and the doubts above are the best guide to where.
- **Only the call was judged.** How a model reads an answer was not tested. The misreading of `as_of` in live use would not have shown here. The owner's check covers that.
- **The tool list was read from a file**, not offered as live tools, and each reader saw six or ten questions at once.
- **Round 2's questions were written by Claude**, who knows the descriptions. They have no checks, and a scenario's folder does not always hold what a question asks about: the folders have no multi-cannon and no limpet controller, so H3 and J5 were judged by the call alone.

## What is kept

The harness, the readers' calls and the results of both rounds are in the git-ignored folder `plans/blind-test/`, on the owner's PC only. If the test is to be repeated after a tuning cycle, that cycle could add the harness as a test behind a flag, with round 2's questions as scenarios with checks of their own.
