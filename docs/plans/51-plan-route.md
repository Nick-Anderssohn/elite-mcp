# `plan_route`: a real route through Spansh's exact plotter, with or without neutron stars

**Promote:** yes — the merge adds one whole tool with its documents. No stored format changes, and the texts of other tools change in one sentence each.

## Goal

1. A model can ask for a jump-by-jump route between two systems with `plan_route`: for the ship the player flies, for another of their ships, or for any ship whose figures are given in the call. Every new route says whether it may use neutron stars.
2. A route that Spansh takes long to plot is never lost: the call ends with "still being plotted" and an id, and a later call collects the route by it. A long route is read a page at a time by the same id.
3. The server asks Spansh for one plot at a time.
4. The answer lists every figure the route was plotted with, where each came from, the jump ranges they give, and the least number of jumps a route without boosts could take.
5. `README.md`, `docs/tools.md` and `docs/features.md` say what the tool does and what it sends to Spansh.

## Background

- `system_distance` gives a straight-line distance and a least number of jumps. A real route needs a map of the stars, the ship's fuel and the neutron stars on the way. Spansh plots one, as a job: a form starts it, and an address with the job's id says whether it has ended.
- **A plot takes 31 to 53 s in the default style, whatever the distance,** and up to 272 s when it finds no route. Every tool call of this server ends after 45 s. So "still being plotted" is an ordinary answer and not a failure.
- **Flying into a neutron star's jet is the player's choice.** The tool refuses a new route that does not say, and picks no default.
- **Spansh is a free community service.** Each plot keeps it busy for most of a minute, so this server asks for one at a time.
- **Spansh ignores what it does not understand, without an error,** and a plot that finds no route is an ordinary HTTP 200 that can hold hundreds of jumps to the wrong place. So a route is checked against what was asked before anyone sees it.

## Read first

- `CLAUDE.md`, whole. The doc comments (`doc.go`) of `upstream`, `spansh`, `spanshtest`, `search`, `searchtools`, `app` and `scenarios`.
- `docs/decisions.md`: "2026-12-26 — The route plotter, `plan_route`", whole, and "2026-12-26 — Anything may go to Spansh, unless it can identify the player". A sentence a model reads may state of the game or of Spansh what "What was measured on 2026-12-26" there and below in this plan gives, and no more.
- `internal/upstream`: `upstream.go` (`do`, `shouldRetry`, `attempt`), `pace.go`, `clock.go`, `errors.go`.
- `internal/spansh`: `spansh.go` (`New`, `FindSystems`), `errors.go` (`failure`), `helpers_test.go` (`instantClock`, `newReplay`), `fuzz_test.go`, `absent_test.go`, the opening comment of `live_test.go`; `spanshtest/routes.go` (`canonicalBody`, `Route`).
- `internal/search`: `service.go` (`Source`, `NewService`, `Distance`, `resolveSystem`), `distance.go` (`MinJumps`), `errors.go`, and what "Builds on" lists.
- `internal/searchtools`: `searchtools.go` (`Searcher`, `Register`), `distance.go`, `start.go`, `pledge.go`, `errors.go`, `common.go`; `markets.go` (`noMarketQuestion`, `check`, and why `findCommodityMarketsDef` gives no schema default); `paging_test.go`, `player_system_test.go`, `reference_system_test.go`.
- `internal/app/app.go` (`New`, `playerSystem`, `pledgedPower`), `internal/toolkit/protect.go`, `internal/statetools/route.go`.
- `internal/scenarios`: `D1`, `D3`, `startingSystems`, `FromThePlayersSystem`; `cmd/elite-mcp/live_test.go`, `process_test.go`.

## Builds on

Written against `feat/searches` at `9c4bf05`, which holds cycles 1 to 49. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

One cycle of this run comes first and makes the ship's jump figures. Nothing calls them yet. What this plan uses of it:

| Thing | The need it serves here |
|---|---|
| `internal/jumprange`: pure functions over plain numbers, among them the range from a drive's figures and a booster, with any cargo and any fuel in the tank. `commander`, `search` and `livecheck` may import it | one home for the formula. This plan uses it only through `search` |
| In `gamedata`, a table of drives and one of Guardian boosters. A drive is found by a typed name such as `6A SCO`; a name that fits none gives the names to offer | `app` hands the tool a function from a typed name to a `search` value, so a model types no constants from memory |
| In `search`, a drive as a plain value: name, fuel power, fuel multiplier, maximum fuel per jump, neutron boost factor, and whether its maximum fuel rests on one source | `search` and `searchtools` may not import `gamedata`; the warning on an ordinary class 8 drive needs the mark |
| `Tracker.JumpShip(ctx, a ship's id or none)` in `commander`: the ship's identity; unladen mass, main tank, optimal mass, maximum fuel per jump, the drive fitted, the booster's bonus and cargo, each known or not known with a reason from a closed list; whether a fuel scoop is fitted (yes, no, not known); the time of the loadout line, of a module change after it and of the hold; a known ship with no loadout told apart from no such ship | `app` maps it to the `search` value. `searchtools` may not import `commander`, and words every reason |
| In `search`, the player's ship as a plain value: the same figures, each with its reason when not known | the ship the rules below take |
| In `search`, one function that gives the complete ship for a plot. In: the typed figures, the player's ship or none, a named drive or none. Out: every figure the plotter needs with its origin (typed, the ship, the drive table, worked out from the typed range, a default), and two ranges, the game's MAX and the one with a full tank and the cargo; or a typed error that names the figures concerned and why | the four rules of invariant 6 in one place. The domain calls it when a route is asked for; `searchtools` words every problem and shows every figure with its origin |
| In `search`, the question whether a call needs the player's ship at all, which itself refuses a typed figure outside its limits, and a range beside an optimal mass | the journals are read only when it does, and such a call is refused before anything is read |
| In `search`, the limits of the typed figures, as constants | the schema's own limits |

## What was measured

`docs/decisions.md`, "What was measured on 2026-12-26", holds the plotter's times, which settings it honours and ignores, the ship's mass and range, the drive figures and what is sourced of the game's rules. Below is what the code needs besides, read on 2026-12-26 in the 23 different answers saved that day; 19 are finished routes and 4 are plots without a route.

**The start.** `POST https://spansh.co.uk/api/generic/route` with a form body (`application/x-www-form-urlencoded`). It answers 202 and:

```json
{"job":"79EF0238-0176-11F2-82EF-F54799A3D316","status":"queued"}
```

**A plot that has not ended.** `GET https://spansh.co.uk/api/results/<job>` answers 202 with the keys `created_at`, `job`, `parameters`, `state`, `status`, `updated_at` and no `result`. `status` is `queued`; `state` is `unstarted` or `started`.

**A finished plot** answers 200. This one is real, of public systems and a made-up ship, and took 39 s:

```json
{"created_at":"2026-12-26T21:51:16","job":"79EF0238-0176-11F2-82EF-F54799A3D316","parameters":{"algorithm":"beam","base_mass":400.63,"cargo":64,"destination_system":{"id64":"8216113749","name":"Maia","x":-81.78125,"y":-149.4375,"z":-343.375},"exclude_secondary":false,"fuel_multiplier":0.013,"fuel_power":2.45,"injection_multiplier":2,"internal_tank_size":0.63,"is_supercharged":false,"max_fuel_per_jump":5.2,"optimal_mass":1821.25,"range_boost":10.5,"refuel_every_scoopable":1,"reserve_size":0,"ship_build":null,"source_system":{"id64":"10477373803","name":"Sol","x":0,"y":0,"z":0},"supercharge_multiplier":4,"tank_size":32,"use_injections":false,"use_injections_when_required":false,"use_supercharge":true},"result":{"jumps":[{"distance":0,"distance_to_destination":383.309444030293,"fuel_in_tank":32,"fuel_used":0,"has_neutron":false,"id64":"10477373803","is_scoopable":false,"must_inject":0,"must_refuel":false,"name":"Sol","x":0,"y":0,"z":0},{"distance":51.7746963500977,"distance_to_destination":333.968615490756,"fuel_in_tank":32,"fuel_used":4.94237041473389,"has_neutron":false,"id64":"9467047454097","is_scoopable":true,"must_inject":0,"must_refuel":true,"name":"G 85-36","x":-1.96875,"y":-9.40625,"z":-50.875},{"distance":38.54931640625,"distance_to_destination":298.013039118048,"fuel_in_tank":29.600679397583,"fuel_used":2.39931964874268,"has_neutron":false,"id64":"3961847286115","is_scoopable":false,"must_inject":0,"must_refuel":false,"name":"Tascheter Sector CL-Y d115","x":-3.5625,"y":-15.5,"z":-88.90625},{"distance":49.0237197875977,"distance_to_destination":252.359345493311,"fuel_in_tank":32,"fuel_used":4.28258514404297,"has_neutron":false,"id64":"2621817473371","is_scoopable":true,"must_inject":0,"must_refuel":true,"name":"HR 1575","x":-5.46875,"y":-26.4375,"z":-136.65625},{"distance":47.7661247253418,"distance_to_destination":211.032936743592,"fuel_in_tank":27.9431285858154,"fuel_used":4.05687189102173,"has_neutron":false,"id64":"5367098395328","is_scoopable":false,"must_inject":0,"must_refuel":false,"name":"Hyades Sector UP-L a9-0","x":-4.875,"y":-34.9375,"z":-183.65625},{"distance":52.0917739868164,"distance_to_destination":168.42589825536,"fuel_in_tank":23.0065803527832,"fuel_used":4.93654775619507,"has_neutron":false,"id64":"58142582655640","is_scoopable":false,"must_inject":0,"must_refuel":false,"name":"Hyades Sector BG-U a4-3","x":-7.8125,"y":-43.96875,"z":-234.875},{"distance":45.3673477172852,"distance_to_destination":136.694012047666,"fuel_in_tank":32,"fuel_used":3.44935631752014,"has_neutron":true,"id64":"194584241316","is_scoopable":true,"must_inject":0,"must_refuel":true,"name":"98 k Tauri","x":-11.6875,"y":-50.96875,"z":-279.53125},{"distance":136.69401550293,"distance_to_destination":0,"fuel_in_tank":30.2139797210693,"fuel_used":1.78602075576782,"has_neutron":false,"id64":"8216113749","is_scoopable":false,"must_inject":0,"must_refuel":false,"name":"Maia","x":-81.78125,"y":-149.4375,"z":-343.375}],"refuel_every_scoopable":true},"state":"completed","status":"ok","updated_at":"2026-12-26T21:51:52"}
```

**A plot without a route** answers 200 too, with `state` `completed`, `status` `ok` and this `result`, whose `jumps` has held 1, 2 and twice 303 entries:

```json
{"incomplete":true,"jumps":[{"distance":0,"distance_to_destination":22000.4740453411,"fuel_in_tank":32,"fuel_used":0,"has_neutron":false,"id64":"10477373803","is_scoopable":false,"must_inject":0,"must_refuel":false,"name":"Sol","x":0,"y":0,"z":0}],"max_time":null,"reason":"Could not generate route, closest found returned","refuel_every_scoopable":true}
```

**How to read them.**

- `jumps` lists systems: the start first, the destination last, so a route has one jump fewer than entries. In all 19 routes the first and the last `id64` were the two systems asked for. In the 4 plots without a route the last was not the destination.
- `has_neutron`, `must_inject` and `must_refuel` say what to do **in that system before the next jump.** `distance` and `fuel_used` are those of the jump that arrived there. `fuel_in_tank` is the level after arriving and refuelling. `is_scoopable` is false for the start in every answer, Sol included, and for one and the same destination it was false in one style and true in another. So it says nothing of either end.
- **With `is_supercharged` true, the first jump is a boosted one, and the start's `has_neutron` is still false.**
- `parameters` echoes what was sent: the settings as true and false, `refuel_every_scoopable` as 1 or 0, the figures as sent, and `max_time` not at all. An end is an object, or, in one old plot that Spansh ran again, its id64 alone as a string. An id64 is a string everywhere.
- `created_at` and `updated_at` are UTC, with no zone in the text. `updated_at` is when the plot ended.
- Asking after an old plot can make Spansh plot it again: one of another client, two months old, answered `unstarted`, then `started`, then its route after 21 s.
- No jump without a boost or an injection was longer than the ship's range with its cargo and fuel for one jump. Many were longer than its range on a full tank, since a ship jumps further as its tank empties.

**Not measured, and what to do if it turns out otherwise.** Each of these is built as said here; a live step that shows another behaviour is reported with what was sent and what came back.

- An id Spansh never gave. The other plotter answers 404, and this one is taken to do the same. The live test of step 18 asks for one; asking starts no plot. If it answers otherwise, the adapter reads that answer as "no such plot".
- What a refused start answers. The other plotter gives a 400 with a text.
- The same request sent again while its plot runs. Sent after the plot had ended, it gave the finished plot back.
- More than 1,000 t of cargo, the most Spansh's own form takes. The tool sends what it is given.
- `is_supercharged` on a route without neutron stars. The tool refuses it.
- An injection strength of 1.5. Those of 1.25 and 2 were honoured.

## What changes

- **`internal/upstream`** learns to send a form with `POST`, once. Its other requests stay as they are.
- **`internal/spansh/spanshtest`** learns to match a form body with a golden file. Today it answers 404 and fails the test on any body that is not JSON (`canonicalBody`).
- **`internal/search`** owns what a route request is, its closed lists, limits and refusals, the check of a finished route, the least number of jumps, and, in memory only, which plots are running.
- **`internal/spansh`** maps the request to Spansh's form, starts a plot, asks after one and decodes the answer. It gains recorded answers, a fuzz target and a live test that starts no plot.
- **`internal/searchtools`** gains the tool, its arguments and every sentence a model reads of it.
- **`internal/app`** hands the tool two functions, the way it hands over the player's system: the player's ship, and a drive by its name. Whatever waits for a plot waits through `Options.Clock`, so that no in-process test waits. The server instructions name the new kind of question.
- **`internal/scenarios`, `cmd/elite-mcp`**: the questions RT1 and RT2, one stored journal folder, and a live test that follows a route until it is finished (contract 7).
- **Documents** (contract 6), and the doc comment of every package above. The doc comments of `search`, `spansh` and `searchtools` get a section headed `# Route plots`; that of `upstream` and of `spanshtest` says how a form is sent and matched.

**What does not change:** the 45 s of a tool call, and `toolkit`; every request the other tools send and every recorded answer; `commander`, `gamedata`, `internal/jumprange` and `livecheck`; the output schemas of the other tools.

## What must hold

Lines marked **Invariant** hold as written; if one cannot be built, stop and report. Everything else in this plan is the planned shape. Where the code demands something different (a name collides, the project already writes that kind of value another way, the import rules forbid it, a dependency behaves differently than assumed here), build what works, keep the need each contract states, and report what the plan said, what you built and why. Preference is not a reason. Names this plan does not pin are yours to choose.

### Invariants

1. **Invariant:** A new route that does not say whether it may use neutron stars is refused, before anything is read or sent, and the tool never picks for the player. A route asked for without them that comes back with a boosted jump is not given. Flying into a jet is the player's choice.
2. **Invariant:** While a plot counts as running, the server sends no start for another route, two calls at the same moment included. Contract 4 says which plots count, and until when. Plots go to Spansh one at a time out of courtesy to a free service.
3. **Invariant:** An accepted plot is never lost. From the moment Spansh gives an id, that call and every later call about the plot ends with an answer or an error text that holds the id, whatever fails after: an unanswered question, an answer that cannot be read, the end of the call's time.
4. **Invariant:** The server never sends a start twice by itself. A lost answer can mean that Spansh is already plotting.
5. **Invariant:** A partial route is never given: whether a plot is `incomplete` is read before anything of it is counted, and no count, distance or system of it reaches the model.
6. **Invariant:** The four rules of the ship's figures hold. <!-- PROTECTED --> (a) Values that set the same thing, a jump range and an optimal mass, are refused together. (b) A drive can be named, its fixed figures then come from the server's table, and a drive the ship does not have also needs a range or an optimal mass. (c) The answer lists every figure used, where each came from, and the jump range that results. (d) With every needed figure given no ship of the journals is needed, and none is read unless the call names one; otherwise the refusal names the missing ones.
7. **Invariant:** A figure of a ship that is not known is never replaced by a stock one by itself: only a figure given in the call or a named drive fills it. <!-- PROTECTED --> Only its hold then has a default, an empty one. A route plotted with a guessed figure can strand the player.
8. **Invariant:** There is no second formula of the jump range: every range, and the least number of jumps, rests on the one home of the formula. <!-- PROTECTED -->
9. **Invariant:** No row of `archtest`'s import table changes. <!-- PROTECTED -->
10. **Invariant:** Nothing that can identify the player is sent to Spansh: no name of the commander, no account id, no name or ident of a ship, and no ship's id. No figure, system or plot id of a `plan_route` call reaches the log, also not inside the text of an error. This takes back the rule of earlier plans that only the player's system and pledged Power go from the journal to Spansh; the figures of contract 3 go too.
11. **Invariant:** `min_jumps` is a true lower bound of any route of that ship with no boost and no injection. So it is the straight-line distance over the longest jump the ship can make with the cargo it was plotted with, which is with fuel for one jump alone; never over its range on a full tank. (A ship lighter than its drive's maximum fuel times the fuel power less one would jump further on less fuel. No real ship is, and nothing is claimed for one.)

### Contract 1. The arguments

Needed by the model, which reads the names and texts; they are contracts. The wording may be adjusted as long as it says the same. No argument is required by the schema, since a call that collects a route gives only `plot_id`; the tool enforces what a new route needs, as `find_commodity_markets` does for its question.

| Argument | Values, default | Schema text |
|---|---|---|
| `use_neutron_stars` | true, false; none | Whether the route may use neutron stars to boost jumps. Needed for a new route, and never assumed: true lets it fly the ship into the jets of neutron stars, false plots a route that uses none. Ask the user when they have not said. |
| `to_system` | none | The system to go to, by its exact name. Needed for a new route. |
| `from_system` | the player's system | The system to start from, by its exact name, for example Sol. Left out, the route starts from the system the player is in, where the game's journal last placed them, and that system's name is sent to Spansh. |
| `ship_id` | the ship flown | The id of one of the player's ships, as stored_ships gives it in id and in flying.id, to plot for that ship in place of the one the player flies. |
| `max_jump_range_ly` | 1 to 1,000 | The ship's MAX jump range as the game shows it, in light years: no cargo, and fuel for one jump, with any Guardian booster counted. It changes only how far the ship jumps, and leaves the rest of the ship as it is. Not together with optimal_mass_t, which sets the same thing. |
| `optimal_mass_t` | 1 to 1,000,000 | The optimal mass of the frame shift drive, in tonnes, with its engineering. Not together with max_jump_range_ly, which sets the same thing. |
| `drive` | a name | The frame shift drive by class, rating and model, such as 5A or 5A SCO, to plot with in place of the ship's own. Its fuel figures then come from the server's table; naming the drive the ship already has keeps what is known of the ship's own. A drive the ship does not have, named here or given by its fuel_power and fuel_multiplier, also needs max_jump_range_ly or optimal_mass_t. |
| `unladen_mass_t` | 1 to 100,000 | The ship's mass with no cargo and no fuel, in tonnes. |
| `fuel_capacity_t` | 0.1 to 10,000 | The capacity of the ship's main fuel tank, in tonnes. The reserve tank does not count. |
| `max_fuel_per_jump_t` | 0.1 to 1,000 | The most fuel the drive burns in one jump, in tonnes, with its engineering. Left out, the drive's own. |
| `fuel_power` | 1 to 5 | The power in the game's fuel formula, a figure of the drive such as 2.45. Left out, the drive's own. |
| `fuel_multiplier` | 0.001 to 0.1 | The multiplier in the game's fuel formula, a figure of the drive such as 0.012. Left out, the drive's own. |
| `guardian_booster_ly` | 0 to 100 | The light years a Guardian FSD Booster adds: 4, 6, 7.75, 9.25 or 10.5 for sizes 1 to 5, or 0 for none. Left out, that of the ship's own booster, and 0 when no ship is read. |
| `neutron_boost_factor` | 1 to 10 | How many times its range the ship jumps after a boost. Left out, that of the drive named or of the ship's own: 6 for the Mk II drive, 4 for any other the server knows. For a drive given by its figures alone it is 4. |
| `cargo_t` | a whole number, 0 to 100,000 | The cargo aboard, in tonnes. Left out, what the ship the player flies carries now; for any other ship, and when the game has not written the hold yet, an empty hold. |
| `min_fuel_left_t` | a whole number, 0 or more; 0 | Fuel the route may not use for jumps, in whole tonnes, as a safety margin in the main tank. Left out, 0. |
| `refuel_every_scoopable_star` | false | True marks a refuel stop at every star on the way that a ship can scoop fuel from. Left out or false, only the refuel stops the route needs. |
| `fsd_injections` | `none`, `when_required`, `always`; `none` | none, the default. always: an FSD injection before every jump that no neutron star boosts. when_required asks Spansh to use one only where the route needs it; in both tests made of it, it changed nothing. |
| `fsd_injection_grade` | `basic`, `standard`, `premium`; `basic` | The grade of those injections: basic lengthens a jump by 25 percent, standard by 50, premium by 100. Left out, basic. Only with fsd_injections when_required or always. |
| `already_supercharged` | false | True when the ship's drive is supercharged already, so that the first jump is a boosted one. Only with use_neutron_stars true. |
| `ignore_secondary_stars` | false | True keeps the route from using neutron stars and scoopable stars that are not the main star of their system. |
| `route_style` | `beam`, `fuel`, `fuel_jumps`, `guided`, `optimistic`, `pessimistic`; `beam` | How Spansh looks for the route. beam, the default, gave the fewest jumps in every comparison made. fuel looks for the least fuel, in many short jumps, and fuel_jumps is its variant with fewer jumps; both found no route in time on a trip of about 5,500 ly. guided, optimistic and pessimistic took more jumps than beam. |
| `plot_id` | none | The plot_id of an earlier answer, to collect that route, or another page of it. Give it alone, or with limit and page only. |
| `limit` | 1 to 100; 25 | Most stops on one page. |
| `page` | 0 or more; 0 | Which page of stops, from 0. Keep limit the same from page to page: a page starts at page times limit, so a later page asked with another limit skips or repeats rows. |

- **Only `limit` and `page` have a default in the schema.** The SDK fills a schema default in before the handler runs, so the tool could not tell it from a value the call gave. Yes-or-no arguments and numbers whose 0 means something are read so that "not given" is told apart.
- **Refused before anything is read or sent,** each naming the argument and what to do: no `use_neutron_stars` or no `to_system` in a call without `plot_id`; `plot_id` beside any argument but `limit` and `page` that would change a route; a value outside its list or range; `max_jump_range_ly` with `optimal_mass_t`; a `drive` the table does not have, with the names to offer; `fsd_injection_grade` without injections; `already_supercharged` without neutron stars.
- **Refused before anything is sent:** a missing figure, with every missing argument named and, where the journals were read, why the ship did not give it, and with `drive` offered where the drive's own figures are what is missing, as after a new drive was bought; a `ship_id` that is no ship of the player's, or cannot be told; `min_fuel_left_t` that is not below the tank's size. Every reason of the closed list from the ship has words of its own, held by a test that walks the list. The words name `--journal-dir` where the folder is the problem, and never a path.
- **Refused with no plot started:** the same system at both ends; a system Spansh does not know, worded as `system_distance` words it.
- A `plot_id` goes into the address as one escaped part. One that is not 1 to 100 letters, digits, `-` and `_` is refused, and an id of that shape is the only kind the start's answer may give.

### Contract 2. The answer

Needed by the model and by the live tests. `status` is `complete` or `still_plotting`.

| Property | From | A call that asked for the route | A call with `plot_id` |
|---|---|---|---|
| `status`, `plot_id`, `data_source` | the server | always | always |
| `hint` | the server | with `still_plotting`: Spansh still works on it, call again with `plot_id` alone, that call waits for the route too, and another route can be asked for once this one is done | the same |
| `from_system`, `to_system`, `distance_ly` | the lookups, or the route's first and last system and the first one's `distance_to_destination` | always | when complete |
| `from_is_player_location` and the two player location times | the journals, as in `system_distance` | as there | never |
| `use_neutron_stars`; `settings` with `refuel_every_scoopable_star`, `min_fuel_left_t`, `fsd_injections`, `fsd_injection_grade` (only with injections), `already_supercharged`, `ignore_secondary_stars`, `route_style` | the call, or `parameters` | always | when complete |
| `figures`: a list of `figure`, `value`, `from`, one entry for each of `unladen_mass_t`, `fuel_capacity_t`, `optimal_mass_t`, `max_fuel_per_jump_t`, `fuel_power`, `fuel_multiplier`, `guardian_booster_ly`, `neutron_boost_factor` and `cargo_t` | the complete ship, or `parameters` | always; `from` is `given`, `ship`, `drive_table`, `worked_out_from_range` or `default` | when complete, without `from` |
| `drive`: the name of the drive whose figures were used | the complete ship | when known | never |
| `max_jump_range_ly`, `full_tank_jump_range_ly`: the game's MAX, and the range with a full tank and the cargo | worked out from the figures | always | when complete |
| `min_jumps` | invariant 11, by `search.MinJumps` | always | when complete |
| `ship` with `id`, `type`, `loadout_as_of`, `modules_changed_at`, `cargo_as_of`, `fuel_scoop_fitted` | the journals | when a ship was read; `cargo_as_of` only when the cargo is the ship's, `fuel_scoop_fitted` absent when not known | never |
| `jumps`, `boosted_jumps`, `injected_jumps`, `refuel_stops`, `fuel_used_t`, `plotted_at` | the finished plot | when complete | when complete |
| `stops`, `stops_total`, `page`, `next_page` | the finished plot | when complete | when complete |
| `warnings` | contract 5 | as there | as there |

- **A row of `stops`** is one system of the route, the start included: `jump` (0 for the start), `system`, `jump_ly` (absent for the start), `to_destination_ly` in a straight line, `fuel_used_t` (absent for the start), `fuel_left_t`, `scoopable` (absent for the start and the destination, for which Spansh's answer is not reliable), and, only when true, `refuel_here`, `supercharge_here` and `inject_here`, whose texts say that they come before the next jump. `stops_total` is `jumps` plus 1.
- `boosted_jumps` counts the jumps that leave a system with `has_neutron`, and the first jump when the ship was supercharged already.
- **A `still_plotting` answer has no `stops` and no `jumps`,** so an empty list is never read as a route.
- **What an answer collected by `plot_id` cannot show,** its texts say: where each figure came from, the drive's name, the ship, whether it has a fuel scoop, and how old its loadout and its cargo are. Spansh's answer holds only the figures.
- The unladen mass of a collected route is `base_mass` less `internal_tank_size`. `plotted_at` is `updated_at`; its text says that the same request gives the same plot back, so a route can be older than the call.
- The ship is named by its type and id, never by the player's name for it: the search side holds no such name.
- **Before a finished route is given it is checked** (invariants 1 and 5): it starts and ends at the systems of the request; every setting and figure sent, `max_time` apart, is in the echo, numbers within one part in 100,000; a route without neutron stars has no boosted jump. For a call with `plot_id` the request is the echo. A route that fails is a breach of the source's contract, worded as today and with the `plot_id`.
- The largest answer, 100 stops of the longest names, stays within `toolkit.ResultBudgetChars`. It was estimated at 28,000 characters.

### Contract 3. What is sent to Spansh

Needed by Spansh, which plots what the form says, and by the player, who is told what leaves the PC. The start's form has exactly these fields; a boolean is sent as `1` or `0`.

| Field | Value |
|---|---|
| `source`, `destination` | the two systems' id64 |
| `base_mass`, `internal_tank_size` | the unladen mass plus 0.63, and 0.63. The reserve tank cancels out of the jump mass, so the ship's own is not asked for. 0 was never sent; 0.63 was, and cancelled exactly |
| `tank_size`, `optimal_mass`, `max_fuel_per_jump`, `fuel_power`, `fuel_multiplier`, `range_boost`, `supercharge_multiplier`, `cargo` | the figures of contract 2, `range_boost` being the booster's |
| `use_supercharge`, `is_supercharged`, `exclude_secondary`, `refuel_every_scoopable`, `algorithm`, `reserve_size` | the settings; `reserve_size` is `min_fuel_left_t`. `algorithm` is always sent: left out, Spansh takes another style than the default here |
| `use_injections`, `use_injections_when_required`, `injection_multiplier` | 1 and 0 for `always`, 0 and 1 for `when_required`, 0 and 0 for `none`; 1.25, 1.5 or 2 by the grade, and 2 with none |
| `max_time` | 60, as in every plot measured; it has no effect |

Besides the form, the two systems' names go to the system lookup, and a plot's id into the address that asks after it.

### Contract 4. One plot at a time

Needed by the player, who must be told what to do next, and by Spansh. A plot counts as running when this server started it, or asked after it and was told that it runs. It does so until an answer says it ended, with or without a route, and at the longest for ten minutes from when the server first knew of it. A start whose answer was lost counts as one for five minutes. The longest plot seen took 272 s.

| Case | What happens | What the text says besides the `plot_id` where there is one |
|---|---|---|
| Another route is running | The server asks Spansh once whether it has ended. Ended: the new start goes. Still running, or no answer: refused | which route runs, from where to where; collect it first |
| The same request as the running plot | No start; the call waits for that plot | as an ordinary answer |
| Another call's start has no id yet | Nothing is started. The call waits for that id or is refused | try again in a few seconds |
| The start's answer is lost: no answer, a 5xx, or no usable id | An error. For five minutes another request is refused; the same request may go again | Spansh may have taken it; make the same call again, which gives the same plot |
| The start never left the PC | Holds nothing back | Spansh could not be reached, and nothing is being plotted |
| The start is refused, a 4xx | Holds nothing back | the HTTP status; nothing is being plotted. A 429: Spansh is limiting requests, try again shortly. It does not say that Spansh's format changed |
| A call with only `plot_id` | Always asked of Spansh at once, and never held up by a start | as an ordinary answer |
| Spansh knows no such plot | - | check the id, or ask for the route again |
| Spansh does not answer after the start | `still_plotting` | as that answer |
| Spansh does not answer a call with only `plot_id` | An error | the id stays good; try again shortly |
| No route found | An error; the plot has ended | the two ends; Spansh's `reason`, quoted and bounded in length; that another style or a longer range may find one |

A call waits for its route as long as the 45 s allow, a call with `plot_id` too, and always answers before they end. The journals, the lookups and the question after a running plot count against the same 45 s.

### Contract 5. The warnings

Needed by the player. `warnings` is a list, absent when empty.

| When | What it says |
|---|---|
| A complete route | The route starts with a full main tank, and Spansh takes no other starting fuel: fill it before leaving. |
| The journals show no fuel scoop on the ship read | The ship has no fuel scoop. The route's refuel stops are stars to scoop fuel from; and Frontier's update notes of 2 December 2025 speak of supercharging "when using a fuel scoop", without saying that one is required. |
| `modules_changed_at` is given | A module changed after the game last wrote the loadout, so the ship's mass and tank can be older than the ship; the game writes the next loadout when the player leaves outfitting, boards the ship or logs in aboard it. |
| The hold of the ship flown is not known and `cargo_t` was not given | The cargo is counted as none, because the game has not written what the ship carries; give cargo_t if it carries anything, since a loaded ship jumps less far. |
| The table's maximum fuel is used for a drive whose figure rests on one source, an ordinary class 8 drive | The most fuel this drive burns in a jump rests on one source and nothing confirms it, so a jump at the limit may not be possible. |

**Not stated anywhere:** wear of the drive, how much a jet damages, that a scoop is required for a boost, that a route is the shortest.

### Contract 6. The texts

Needed by the model, which chooses a tool by them, and by the player.

**The tool's description,** 2,537 bytes; it stays under 4,000. It holds `playerSystemSentSentence` once, and each example stands on a line of its own:

> Plots a real route between two Elite Dangerous star systems, jump by jump, through Spansh's exact plotter, with or without boosts from neutron stars. A new route needs use_neutron_stars, and no value is assumed: when the user has not said which they want, ask them. True lets the route fly the ship into the jets of neutron stars: a jet makes the next jump several times longer, and can damage the ship's modules. False plots a route that uses none. The ship is the one the player flies, read from the game's journal files on this PC, or another of theirs with ship_id. Every figure of it can be given in the call instead, and a call without ship_id that gives unladen_mass_t, fuel_capacity_t, drive and either max_jump_range_ly or optimal_mass_t reads no ship, so it can be about any ship. The answer lists every figure the route was plotted with and the jump ranges they give; the call that asked for the route also says where each figure came from. from_system may be left out: the route then starts from the system the player is in, read from the game's journal files on this PC, and the answer says so in from_is_player_location, with player_location_seen_at and player_location_age_seconds saying how old that position is. The name of the player's current system is then sent to Spansh, as a named system's is. Spansh usually takes half a minute to a minute, and can take several minutes, so a call often ends with status still_plotting and a plot_id: call again with plot_id alone to collect the route. The same plot_id with page gives a later page of it. One route is plotted at a time: while Spansh works on one, a call for another is refused with the plot_id of the first. So to compare two routes, or to plan a trip with stops leg by leg, finish one before asking for the next. jumps counts the jumps of the route; min_jumps is the least any route of this ship could take with no boost and no injection, in a straight line of its longest jumps. The route is the one Spansh found, which need not be the shortest there is. It starts with a full fuel tank, since Spansh takes no other starting fuel. For a distance or a least number of jumps without plotting, use system_distance; for the route already plotted in the game, plotted_route. What goes to Spansh is the two systems, the ship's figures and the settings, and nothing that names the player or the ship.
>
> Example: {"to_system": "Colonia", "use_neutron_stars": true}
>
> Example: {"from_system": "Sol", "to_system": "Maia", "use_neutron_stars": false, "max_jump_range_ly": 40}

**Other texts that change:**

| Where | Change |
|---|---|
| `system_distance`, "A real route goes from star to star, so it can need more jumps; the game's galaxy map plots the real route." | ends "plan_route plots one, and so does the game's galaxy map." "This is not a route planner" and the sentence on a boost stay |
| `plotted_route`, "It is the route the game plotted, not a route the server plans." | ends "; plan_route plans one." |
| The server instructions, after the clause on the straight-line distance | a clause on a real route between two systems, jump by jump, with or without neutron star boosts, for the player's ship or another. They have 2,537 characters today and stay at or under 3,200 |
| `README.md`, "What leaves your PC", "To Spansh", and the number of tools | A route also sends the figures of the ship it is for: its masses, fuel tank, drive and booster figures and tonnes of cargo. Your commander's name, your account and your ships' names are never sent there. "Nothing else from your journals" stays true after it. Thirty-three tools |
| `docs/tools.md`, "How a search starts, and what is sent to Spansh", "Apart from the name of that system and that of the pledged Power, nothing else ..." | names the ship's figures too. The counts: thirty-three tools, ten that search Spansh, twenty-three that read your state. A section on `plan_route`, with what it cannot tell; that of `system_distance` points to it |
| `docs/features.md`, "Not planned": "Route planning" and "Ship builds" | a real route is `plan_route`'s; not planned stay exploration routes, a fleet carrier's route, and a trip with stops in one call. `plan_route` works out the jump range that given figures give, and nothing else of another build. A row for it under "Left out of the features that are built" |
| `docs/acceptance-questions.md` | a section `plan_route` with RT1 and RT2, and the opening list names routes |
| `CLAUDE.md` | the map's lines on `searchtools` (the tool), `upstream` (a form, sent once) and `search` (the route and its running plot); under "Commands", that two live tests of the built program ask Spansh to plot one and the same route; under "When the game updates", step 4, the new texts of `searchtools` that state a rule of the game, by the names they are built with: what a jet does, the fuel scoop warning, the class 8 warning, and the figures in the texts of `guardian_booster_ly`, `neutron_boost_factor` and `fsd_injection_grade`; step 5, that RT1 shows a change of the plotter's form or answer |

The figures in those last three schema texts are held to `gamedata`'s tables by tests in `app`, which alone may import both.

### Contract 7. The questions, and the live tests

Needed by the owner's acceptance and by the run, which may ask Spansh for at most three plots in a round of Validation, one at a time.

- **RT1:** "Plot me a route from Sol to Maia with neutron star boosts, for a ship of 400 t with a 32 t tank, a 5A SCO drive of 1,821.25 t optimal mass, a size 5 Guardian booster and 64 t of cargo, refuelling at every star I can scoop from." Every figure is typed. Its request is the one measured above, and its set holds the system lookups of Sol and Maia, the start, one answer that the plot runs, and the finished plot above. Its check asserts what stays true if Spansh finds another route: the ends, 383.31 ly, `min_jumps` 7, MAX 62.35 and full tank 52.86 ly, each figure with `given` or `drive_table`, a first stop Sol and a last stop Maia, `stops_total` one more than `jumps`.
- **RT2:** "Plot a route to Maia with neutron star boosts for my ship, refuelling at every star I can scoop from." It is asked against RT1's set and a stored journal folder of its own: the player in Sol, a made-up ship with the figures of RT1 and no fuel scoop, 64 t in the hold. So the server must send exactly RT1's request, now from the journals. Its check asserts the origins, the player's location and the fuel scoop warning. It has a recorded set, so it is never asked live.
- RT1 has no journal folder, so `TestLiveScenarios` asks it by itself; `plan_route` also starts from a system, so `TestLiveFromCurrentSystem` asks it from Sol. **Both send the same request, so a round starts at most two plots,** and one when Spansh gives the same plot back.
- **The live test follows a route:** on `still_plotting` it calls again with `plot_id`, also after such a call that Spansh left unanswered, up to five minutes, and only a complete route passes the check. It then asks for a page of two stops by `plot_id` and requires the same `jumps`. When the time is up it fails with the words `Spansh had not finished the route`.

## Traps

- **No test, rule or step is weakened to get a pass.** A failure caused by something outside the repository, such as Spansh answering otherwise, is reported with what was sent and what came back, and not worked around. An existing test changes only where it asserts what this plan replaces, and each is recorded with the adjustments.
- **Only the live steps of Validation may ask Spansh for a plot.** Build and test on the recorded answers in this plan. A system lookup is no plot and may be recorded: `curl -sS -A "elite-mcp/dev" "https://spansh.co.uk/api/search/systems?q=Maia"`, at least two seconds apart, stopping for good on a 429.
- **A `guard:` line with `hits` above 0 stops the work for the owner.** No agent edits, deletes or rewrites anything to clear it.
- **No personal data** in code, fixtures, docs, commit messages or pull request text. Fixtures are built by hand, with made-up names.
- **A wrong tool description is a defect, not a nit.** Every sentence must be true in every case the tool covers.
- **`elite-mcp.exe` and `elite-mcp-stable.exe` are the owner's** and may be running. Never stop them and never build to the path of either.
- **A loop bounded by time spins in the tests.** Their clocks return from `Sleep` at once while `Now` stays real, so waiting "until 40 s have passed" sends thousands of requests. Bound the questions by a fixed number of waits, and also stop when the call's time runs out.
- **`upstream.Client` retries a 5xx and a missing answer.** That is right for asking after a plot and wrong for starting one.
- **`failure` in `spansh/errors.go` reads a 4xx as a broken contract,** whose text says that Spansh's format may have changed. A refused start and an unknown plot need errors of their own.
- **`problemText` words `ProblemAboveMax` as a limit "the tool's input schema gives".** For `min_fuel_left_t` against the tank that is false.
- **`spanshtest` serves a series on one route:** "still running, still running, finished" is three answers of the same `GET`. It moves no time without a zone, so `plotted_at` is as recorded in every test; show no age of it.
- **The start's `has_neutron` is false on a ship that is supercharged already.** Counting the flags alone misses its first boost.
- **EDDI and another client send `base_mass` without the reserve.** That is wrong at Spansh today; contract 3 has the measured form.
- **The word "reserve"** means the ship's small second tank in the game. No argument or text uses it for `min_fuel_left_t`.
- **Tests that count or list the tools change on purpose.** `TestEveryPagingToolSaysToKeepTheLimit` also holds the first words of `page`, which are this tool's own: it pages stops and not results. `TestBadArgumentsSendNoRequest` gains the refusals of contract 1.
- **Tests that must pass unchanged:** `TestNoJournalFactionReachesSpansh`, `TestNoGoldenRequestAsksForAbsence` (it reads every golden body as JSON), `TestSystemDistanceDescriptionQualifiesMinJumps`, `TestInstructionsAreAnOverviewByArea/at_most_3200_characters`, and every golden answer of an existing scenario.

## Out of scope

- **Stops on the way, a calculation time, an efficiency:** the plotter ignores them. A trip with stops is one call for each leg.
- **The fuel in the tank at the start:** Spansh has no field for it.
- **A plot of the same route without boosts for comparison, by the tool itself:** it would be a second plot. The model can ask twice, one after the other.
- **A route kept in the server.** A later page is asked of Spansh by its id.
- **Two copies of the server,** in two apps, do not know of each other's plots.
- **Cancelling a plot:** Spansh offers no way that is known.
- **A laden range in `ship_loadout`,** and reading a pasted build of another site: every figure can be given.
- **The record of the run:** `docs/status.md`, `docs/decisions.md`, `docs/plans/` and `docs/research/` are written by the session after the run, not by the cycle.

## Acceptance criteria

The labels are those of the Validation steps.

| # | Criterion | Proved by |
|---|---|---|
| 1 | A form is sent once, and a start that never left is told from a lost answer | Step 8 |
| 2 | The replay server matches form bodies | Step 9 |
| 3 | The adapter sends the form of contract 3 and reads every kind of answer | Step 10 |
| 4 | One plot at a time, an accepted plot kept, no start sent twice (invariants 2, 3, 4) | D1 to D12 of step 11, E2 and E3 of step 13 |
| 5 | A route is checked before it is given, and a partial one never is (invariants 1, 5) | D13, D14 of step 11, A6 of step 10 |
| 6 | `min_jumps` is a lower bound (invariant 11) | D15 of step 11 |
| 7 | The arguments, refusals, figures and warnings follow contracts 1, 2 and 5 (invariants 1, 6, 7), and the ship of the journals reaches them as it is | Step 12; E6 to E10 of step 13 |
| 8 | Nothing that identifies the player is sent, and nothing of a call is logged (invariant 10) | T9 of step 12, E1 and E4 of step 13 |
| 9 | RT1 and RT2 pass in process and through the built program | Steps 13 and 15 |
| 10 | The texts fit their limits and agree with the tables | T10 of step 12, E5 of step 13, step 14 |
| 11 | The tool works with the real Spansh, with at most two plots | Steps 18 and 19 |
| 12 | Nothing else changed, and the import rows stand (invariants 8, 9) | Steps 6 and 7 |
| 13 | The documents say what is built | Step 21 |

## Suggested split

A comes first, since B and C need its types; D needs all three.

| Part | Files | Done when | Model |
|---|---|---|---|
| A. The domain | `internal/search` | step 11 holds, on a fake source | Opus: it decides when a plot counts as running, under concurrent calls and lost answers |
| B. The wire | `internal/upstream`, `internal/spansh`, `internal/spansh/spanshtest` with recorded files | steps 8 to 10 hold | Opus: it decides what a failed request may mean, and changes the stand-in every test uses |
| C. The tool | `internal/searchtools`, `internal/app` | steps 12 and 14 hold | Opus: every text is read by a model |
| D. Questions, live tests and documents | `internal/scenarios`, `cmd/elite-mcp`, the end-to-end tests of `internal/app`, `docs/`, `README.md`, `CLAUDE.md`, the two sentences of contract 6 in `searchtools/distance.go` and `statetools/route.go` | steps 13, 15 and 21 hold | Opus: it words what players read, and its live test must not start a plot too many |

Estimated added lines: 1,100 to 1,500 of code, 250 of doc comments, 3,000 to 4,000 of tests, 1,500 recorded and golden.

## Manual checks after the run

- In the Claude app with the new build, ask for a route to a far system and say nothing of neutron stars. The model should ask which you want, and not choose.
- Ask for a route for the ship you fly. Compare `max_jump_range_ly` with the ship's MAX range in outfitting, and the cargo counted with your hold.
- Fly the first jumps of that route, one of them after a refuel stop, and compare the fuel left with the answer's.
- While a route is still being plotted, ask for another. The answer should name the first and tell you to wait for it.
- Engineer the drive, then ask again before visiting outfitting. The range should be the new one.

The pull request's description must carry all of this section.

## Before running the validation

- Run every command from the root of this cycle's worktree, in the Bash tool (Git Bash), never PowerShell or cmd, with paths written `C:/...`. Every `go` command runs in the foreground with a timeout of 600000 ms, never in the background and never with `-race`.
- `elite-mcp.exe` and `elite-mcp-stable.exe` are the owner's own programs and may be running. No step stops, builds or looks for either. The build to test is `bin/elite-mcp-dev.exe`.
- Two commands that write the same file under `bin/` never run at the same time, nor do two that call the live Spansh.
- **Steps 8 to 13 list behaviours, each with a label, an input and its result.** For each one find the test that proves it in the package named, run it with `go test <package> -count=1 -v -run '^TestName$'` (add `/^subtest$` where it is a subtest), and require its own `--- PASS:` line. A test that loops over its cases without a subtest for each proves none of them. A behaviour with no test, or with a test that would pass if the result were wrong, fails the step. Record the test's name beside each label.
- Steps 15 (its last command), 16 and 17 read the real journal folder of this PC, read-only. If a test says that the folder was not found, that command could not run; it has not failed.
- Steps 18 and 19 use the network. If Spansh cannot be reached, they could not run; they have not failed.
- A line that a test logs carries a `file.go:NN:` prefix. `grep -c` exits 1 when it prints `0`.

## Validation

1. Run `go build ./...`. It exits 0.
2. Run `go vet ./...`. It exits 0 and reports nothing.
3. Run `gofmt -l .`. It prints nothing.
4. Foreground, timeout 600000 ms. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `git diff --exit-code origin/feat/searches -- internal/match internal/config internal/buildinfo internal/toolkit internal/engineering internal/jumprange internal/gamedata internal/commander internal/livecheck internal/archtest/rules_test.go internal/journal ':(exclude)internal/journal/journaltest' NOTICE go.mod go.sum`. It exits 0 and prints nothing. Then run `git diff --name-status origin/feat/searches -- internal/spansh/testdata/replay/requests internal/spansh/testdata/replay/responses internal/scenarios/testdata`. It prints at least 8 lines, every line starts with `A`, and every line under `internal/scenarios/testdata/` names a path in `RT1/` or in one new folder under `journals/`: no recorded file that existed changed. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/scenarios`. It prints exactly two lines, `A` for `RT1.json` and `A` for `RT2.json`. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas internal/app/testdata/tool_list.json`. It prints exactly four lines: `A` for `schemas/plan_route.json`, and `M` for `schemas/plotted_route.json`, `schemas/system_distance.json` and `tool_list.json`. Then run `git diff origin/feat/searches -- internal/app/testdata/schemas/plotted_route.json | grep -c '^[-+] '` and the same for `system_distance.json`. Each prints `2`: the description, once before and once after.
7. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then, foreground, timeout 600000 ms, run `go test -cover ./internal/upstream ./internal/search ./internal/spansh ./internal/spansh/spanshtest ./internal/searchtools`. Each of the five lines reports coverage of 95.0% of statements or more.
8. Behaviours of `./internal/upstream`; no network. U1: a form of two fields is sent as one `POST` with the content type `application/x-www-form-urlencoded`, both fields in its body, and the User-Agent and pacing of every other request. U2: a form answered 503 reaches the server once, and the error tells its caller that the server may have taken it. U3: a form whose connection is cut after the server has read it reaches the server once, with the same meaning. U4: a form sent where nothing listens gives an error that says it never left. U5: a form whose context ends while it waits its turn gives the same, and the server sees no request. U6: a form answered 400 reaches the server once, and the error holds 400. U7: a `GET` answered 503 and then 200 is still sent twice and succeeds; this test exists.
9. Behaviours of `./internal/spansh/spanshtest`; no network. S1: a form body that holds the golden file's fields in another order gets the route's answer. S2: a form with one other value, one field missing or one field more gets no answer and fails the test, whose message shows both; each of the three is its own subtest. S3: a JSON body still matches its golden file as before; its tests exist.
10. Behaviours of `./internal/spansh`; no network. A1: the form sent for RT1's request equals its golden file, which holds each field of contract 3 and no other. A2: each setting away from its default changes only its own fields, as subtests: no neutron stars (`use_supercharge` 0), `always` with `standard` (`use_injections` 1, `injection_multiplier` 1.5), `when_required` with `basic` (`use_injections_when_required` 1, 1.25), 5 t to keep (`reserve_size` 5), supercharged already, secondary stars ignored, only needed refuel stops (`refuel_every_scoopable` 0), and style `guided`. A3: the start's answer above gives its job id; an answer with no `job`, and one whose `job` holds a slash, count as a lost answer. A4: an answer with `state` `unstarted`, and one with `started`, say the plot runs. A5: the finished plot above gives 7 jumps, 1 boosted, 3 refuel stops and 25.85 t of fuel used, from Sol to Maia, ended at 21:51:52 UTC; the same answer with its two ends echoed as bare id64 strings gives the same. A6: the finished plot above with `incomplete` true and a `reason` gives "no route" with the reason, and nothing that holds 7. A7: a 404 says there is no such plot, and is not a `*search.SourceContractError`. A8: a start answered 400 is refused with that status and is not a contract error; one answered 429 is not a lost answer; one answered 503 is; each its own subtest. A9: a finished answer without `jumps`, one with a jump that has no name, and one with a `state` never seen are contract errors, each its own subtest. A10: the finished plot above with `is_supercharged` true has 2 boosted jumps. A11: a plot id with a slash or a question mark sends no request. Then run `go test ./internal/spansh -list '^Fuzz'`. It lists nine fuzz targets: the eight for stations, bodies, systems, stars, value lists, station names, faction names and body names, and one for the answer of a plot. Run that one with `go test ./internal/spansh -run '^$' -fuzz '^<its name>$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:` and a line `PASS`, ends with a line starting `ok`, and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
11. Behaviours of `./internal/search`, on a source of the tests' own; no network. D1: two different routes asked for at the same moment reach the source as one start, and the other call is refused; the same route asked for twice at the same moment is one start too, each its own subtest. D2: while a route runs, another is asked for and the source says the first still runs: refused with the first's id, and no start. D3: the same, and the source says the first has ended: the second is started. D4: the same, and the source gives no answer: refused, and no start. D5: the running route asked for again: no start, and an answer with its id. D6: a lost answer to a start: the error says that the same call can be made again; the same request then starts, another is refused, and after five minutes another starts; each its own subtest. D7: a start that never left, and one refused with a 4xx, hold nothing back, each its own subtest. D8: ten minutes after its start a plot that the source still says is running no longer holds another back. D9: a plot asked after by its id that still runs holds back a start; a question by id asked while a start has not been answered is answered without waiting for it; each its own subtest. D10: after the start the source answers only "running", answers nothing at all, or answers nothing until the call's time ends: each gives "still being plotted" with the id, each its own subtest. D11: an answer that cannot be read gives an error that holds the id. D12: on a clock that does not wait, a plot that never ends is asked after at most 25 times in one call. D13: a finished route is refused as a breach of contract, with the id, when it ends at another system, when its echo has another optimal mass by one part in a hundred, when its echo allows neutron stars that the request does not, and when a route without neutron stars has a boosted jump, each its own subtest; an echo off by one part in ten million passes. D14: a plot with `incomplete` gives "no route" whatever its jumps hold. D15: from Sol to Colonia, for the ship of RT1, `min_jumps` is 398 with 64 t of cargo and 353 with none; from Sol to Maia with 64 t it is 7. D16: the same system at both ends, and a least fuel equal to the tank, start nothing, each its own subtest.
12. Behaviours of `./internal/searchtools`; no network. T1: each refusal of contract 1 that comes before anything is read or sent is its own subtest, asks neither the player's system nor their ship nor the searcher, and names the argument: no `use_neutron_stars`; no `to_system`; `plot_id` with `to_system`; range with optimal mass; an unknown `drive`, whose text holds the names offered; a negative mass; an unknown style; a grade without injections; supercharged already without neutron stars. T2: with no ship and only `unladen_mass_t` given, the refusal names `fuel_capacity_t`, `drive`, and `max_jump_range_ly` or `optimal_mass_t`, and not `unladen_mass_t`. T3: every reason the ship's figures can have for being not known has its own words, by a test that walks the closed list; a folder problem names the flag and no path. T4: with every needed figure given the ship is never asked for; with `ship_id` too it is; a ship whose drive was just bought is refused with `drive` among what to give. T5: a figure of the ship shows `ship`, one given in the call `given`, one of a named drive `drive_table`, the optimal mass of a typed range `worked_out_from_range`, a hold the journals give `ship` with its time in `cargo_as_of`, and a hold not written yet 0 and `default` with no `cargo_as_of`, each its own subtest. T6: each warning of contract 5 appears with its cause and is absent without it, each its own subtest; an unknown fuel scoop gives no warning and no `fuel_scoop_fitted`. T7: a call that asks for a route and is answered `still_plotting` gets `plot_id`, `hint` and `figures`, and neither `stops` nor `jumps`; an answer by `plot_id` has no `from` in its figures and no `ship`. T8: 8 stops with `limit` 3 and `page` 1 give the stops with `jump` 3, 4 and 5, `stops_total` 8 and `next_page` 2; the start has no `jump_ly` and no `scoopable`. T9: a call that fails with an error whose detail quotes a system, a figure and an id logs none of the three. T10: `TestDescriptionRules`, `TestLargestAnswerFitsBudget`, `TestSchemaComesFromDomain`, `TestDescriptionsSayThePlayersSystemGoesToSpansh` and `TestEveryPagingToolSaysToKeepTheLimit` each have a subtest `plan_route` that passes, and `TestEveryPagingToolSaysToKeepTheLimit/no_other_tool_pages` passes.
13. Foreground, timeout 600000 ms; no network. Run `go test ./internal/app ./internal/scenarios -count=1 -v -run '^(TestScenarios|TestToolSchemasMatchGolden|TestToolListIsStatic|TestToolAnnotations|TestInstructionsRules|TestInstructionsAreAnOverviewByArea|TestEveryQuestionHasAScenario|TestServerOffersExactlyTheQuestionedTools|TestToolsDocumentCoversEveryTool|TestReadmeExamples|TestBadArgumentsSendNoRequest|TestEverySearchToolStartsFromThePlayersSystem|TestNoJournalFactionReachesSpansh|TestChecks|TestAllIsComplete|TestEveryScenarioHasItsData|TestStoredJournalsMatchTheirBuilders|TestRowsReadsTheToolsList|TestOnlyStateScenariosHaveALiveCheck|TestFromThePlayersSystem)$'`. The output has a `--- PASS:` line for each of the twenty tests; for `TestScenarios/RT1` and `/RT2`, each with `/newest` and `/older`; for `TestToolSchemasMatchGolden/plan_route`, `TestEverySearchToolStartsFromThePlayersSystem/plan_route` and `TestFromThePlayersSystem/plan_route`; for at least three subtests of `TestBadArgumentsSendNoRequest/newest` that name a call of `plan_route`; and for `TestChecks/RT1` and `/RT2`, each with a right answer and at least three wrong ones. It has no `--- FAIL` line. Then these behaviours of `./internal/app`, through the server on the replay server. E1: RT2, asked against its journal folder, sends exactly the form of RT1, whose golden file holds no name, ident or id of the ship. E2: a plot that still runs when the first call ends is collected by a second call with `plot_id`, and one start in all reached the replay server. E3: a second route asked for while the first runs is refused with the first's `plot_id`, and one start in all reached the replay server. E4: after RT2 the log holds no figure of the ship, no system and no plot id. E5: the booster figures, the boost factors and the injections' percentages in the three schema texts, and the drive names the text of `drive` gives as examples, are those of `gamedata`'s tables, each its own subtest. E6: with the `ship_id` of a ship in storage, the form holds that ship's figures and a cargo of 0, `ship.id` is that ship's, and there is no warning of the hold. E7: a ship whose drive was bought after its last loadout line is refused with `drive` among what to give; with `drive` and `max_jump_range_ly` given the route starts, and the answer has `modules_changed_at`. E8: a ship with no scoop and a module whose code no table holds gets no `fuel_scoop_fitted` and no warning of a scoop. E9: every reason of `commander`'s closed list reaches the tool as the reason of `search` that means the same, by a test that walks the list. E10: `drive` `8A` with a range, and a ship that has that drive, each give the class 8 warning, each its own subtest.
14. In the output of steps 12 and 13 (run the tests again if it was not kept), read and record: the line that holds `largest answer:` under `TestLargestAnswerFitsBudget/plan_route`, a number above 15000 and below 70000; the length of the description, which this prints: `python -c "import json;print(len(json.load(open('internal/app/testdata/schemas/plan_route.json',encoding='utf-8'))['description'].encode()))"`, above 2000 and below 4000; and the line that holds `the instructions have`, a number above 2600 and at most 3200.
15. Foreground, timeout 600000 ms for each command. Run `go build -o bin/elite-mcp-dev.exe ./cmd/elite-mcp`, then `./bin/elite-mcp-dev.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run these four, which do not depend on each other and may run at the same time in one tool call: `go test ./cmd/elite-mcp -count=1 -run '^TestProcess$/^newest$' -v -args -exe=bin/elite-mcp-dev.exe`; the same with `'^TestProcess$/^older$'`; the same with `'^(TestLiveStatePrintsNoValue|TestLiveStateNeverRunsASearch|TestNoTestProgramUsesTheDefaultFolder|TestSearchLiveTestLeavesStateScenariosOut|TestLiveFromCurrentSystemAsksEveryTool)$'`; and `go test ./cmd/elite-mcp -count=1 -run '^TestLiveState$' -v -args -journal -exe=bin/elite-mcp-dev.exe`. The first two have a `--- PASS:` line for every subtest they run, among them one that asks RT1 and one that asks RT2 of the built program. The third has one for each of its five tests. The fourth, which reads the real journal folder, has one for `TestLiveState` and every state scenario under it, and no `--- SKIP` line. None has a `--- FAIL` line. No plot is asked of the real Spansh.
16. Foreground, timeout 600000 ms for each command. Run each `go test ./internal/livecheck ... -args -journal` command exactly as the Commands block of this checkout's `CLAUDE.md` gives it, `TestGuard` apart, which is step 17. Each exits 0 with no `--- FAIL` line and no `--- SKIP` line.
17. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that holds `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: the work stops for the owner.
18. Foreground, timeout 600000 ms. Run `go test ./internal/spansh -count=1 -run '^TestLive' -v -args -live`. It uses the network: it calls the real Spansh, read-only, about 200 times, at least a second apart. It starts no plot. The output has no `--- FAIL` line and no `--- SKIP` line, the package line starts with `ok`, and there is a `--- PASS:` line for the live test that asks after a plot id Spansh never gave and gets "no such plot". If it fails because Spansh answered that id otherwise, report the status and the body.
19. With the program of step 15 still in `bin/` and step 18 finished, foreground, timeout 600000 ms for each command, one after the other: run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveScenarios$' -v -args -live -exe=bin/elite-mcp-dev.exe`, then `go test ./cmd/elite-mcp -count=1 -run '^(TestLiveFromCurrentSystem|TestLiveRefusedNames)$' -v -args -live -exe=bin/elite-mcp-dev.exe`. Both use the network. Together they start at most two plots at Spansh, both of the same request; the owner allows up to three in a round. Run no other command that calls Spansh beside them. The outputs have a `--- PASS:` line for each of the three tests, for `TestLiveScenarios/RT1` and `TestLiveFromCurrentSystem/plan_route`, and for a subtest of `TestLiveScenarios` for each other scenario without a journal folder, and no `--- SKIP` line and no `--- FAIL` line. Record what the log says of RT1: how many calls it took, the time, and the number of jumps. A subtest that fails with `Spansh had not finished the route`, or with a text that says Spansh could not be reached, did not answer or is limiting requests, could not run; run that command again, which gives the same plot, but only one such repeat in a round, so that no round can start more than three plots. If RT1 fails because Spansh answered in another form than "What was measured" says, report what was sent and what came back.
20. Run `rm bin/elite-mcp-dev.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp-dev.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text. Then run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`, `/responses/` or `/requests/`. Then run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
21. Run each command and compare what it prints.
    - `grep -c '^// # Route plots' internal/search/doc.go internal/spansh/doc.go internal/searchtools/doc.go`: three lines, each ending in `1`. `grep -c -w 'form' internal/upstream/doc.go internal/spansh/spanshtest/doc.go`: two lines, each ending in 1 or more. `grep -c 'RT1' internal/scenarios/doc.go`: `1` or more.
    - `grep -o "each of the [a-z-]* tools" README.md`: `each of the thirty-three tools`. `grep -oE "server's [a-z-]+ tools|[A-Z][a-z]+ search Spansh|[a-z-]+ read your own state" docs/tools.md`: the three lines `server's thirty-three tools`, `Ten search Spansh` and `twenty-three read your own state`. `ls internal/app/testdata/schemas/*.json | wc -l`: `33`.
    - `awk '/^## What leaves your PC/{f=1;next} /^## /{f=0} f' README.md | grep -c 'booster'`: `1` or more. `awk '/^## How a search starts/{f=1;next} /^## /{f=0} f' docs/tools.md | grep -c 'plan_route'`: `1` or more. `grep -c 'Apart from the name of that system and that of the pledged Power, nothing else' docs/tools.md`: `0`.
    - `awk '/^## .plan_route/{f=1;next} /^## /{f=0} f' docs/tools.md | grep -c 'plot_id'`: `1` or more. `awk '/^## .system_distance/{f=1;next} /^## /{f=0} f' docs/tools.md | grep -c 'plan_route'`: `1` or more.
    - `awk '/^## Not planned/{f=1;next} /^## /{f=0} f' docs/features.md | grep -c 'plan_route'`: `2` or more. `awk '/^## Left out of the features/{f=1;next} /^## /{f=0} f' docs/features.md | grep -c 'plan_route'`: `1` or more. `grep -c 'No neutron-highway plotter' docs/features.md`: `0`.
    - `grep -cE '^\| RT[12] \|' docs/acceptance-questions.md`: `2`.
    - `awk '/^## When the game updates/{f=1;next} /^## /{f=0} f' CLAUDE.md | grep -cE 'guardian_booster_ly|RT1'`: `2` or more. `grep -cE '^- .internal/searchtools.*plan_route' CLAUDE.md`: `1`. `grep -cE '^- .internal/upstream.*form' CLAUDE.md`: `1`. `awk '/^## Commands/{f=1;next} /^## /{f=0} f' CLAUDE.md | grep -c 'route'`: `1` or more.
