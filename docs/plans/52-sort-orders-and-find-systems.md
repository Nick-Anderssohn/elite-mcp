# `find_systems` in every order Spansh can sort by, and the rules a sorted search follows

**Promote:** yes — one search gains its sort orders whole. Every sentence this plan ships is about `find_systems` alone, so all of it is true on `main` without the two plans that follow. No other tool changes, and no stored format.

## Goal

1. `find_systems` can give its rows in order of any of 25 things beside distance, such as undermining or population, in either direction.
2. Each row then shows the value it was sorted by, also where the row has no property for it.
3. An order Spansh no longer knows, and an answer that is out of order, end in an error and never in rows.
4. The rules that every sorted search needs stand once, in a shape that the station, body and star searches can take up later. Those searches do not change here.
5. A test holds that each field of Spansh's list of sortable fields for systems is an order or has a written reason.
6. Question `Y17`, the systems being undermined the most, runs in process, through the built program and live.

## Background

- The owner's rule is in `docs/decisions.md`, "2026-12-27 — Sort orders in the searches": each search sorts by every field Spansh was shown to sort by.
- **Spansh skips a sort key it does not know, with HTTP 200 and no error, and sorts by the next key.** With distance as the second key, the rows then come nearest first and look like rows that have no value. So a field is asked for only while Spansh's own list holds it, and every page is checked.
- **Spansh sorts by its own word, and the server's is often another:** `criminal` for Spansh's `Anarchy`, `medium` for `Medium`. A right page would be refused if the check read the server's words.
- **A figure Spansh does not give is 0 in `search.SystemInfo` today** (`HasControlFigures` tells the two apart). So the row's own fields cannot serve the check, and the adapter gives the value sorted by apart from them.

## Read first

- `CLAUDE.md`, whole. The doc comments (`doc.go`) of `search`, `spansh`, `searchtools`, `app` and `scenarios`.
- `docs/decisions.md`, "2026-12-27 — Sort orders in the searches", whole. A sentence a model reads may state of Spansh's sorting what "What was measured on 2026-12-27" there and below in this plan gives, and no more.
- `internal/search`: `types.go` (`SystemQuery`, `SystemInfo`, `SystemPage`), `normalize.go` (`SystemQuery.Normalize`), `verify.go` (`VerifySystems`, `verifyDistanceOrder`, `verifyStationOrder`, the tolerances), `service.go` (`Systems`, `SystemFactions`), `faction.go` (`factionListed`, `dropAbsent`), `errors.go`, `vocab.go`.
- `internal/spansh`: `spansh.go` (`Systems`, `systemSearch`, `list`, `missingValue`), `decode.go` (`systemRow`, `decodeSystems`), `filters.go` (`sortKey`), `vocab.go` (`nearestFirst`, `sortRules`), `memo.go`; tests `helpers_test.go`, `systems_test.go`, `row_filters_test.go`, `fuzz_test.go`, `live_test.go` (its opening comment), and `testdata/replay/replay.json` with its note.
- `internal/searchtools`: `systems.go`, `common.go` (`pageFacts`, `scanNav`, `scanHint`), `errors.go` (`problemText`, `valueMissingText`), `start.go` (`checkedStart`, `journalToolError`); tests `systems_test.go` (`largestSystemsAnswer`), `pledge_role_test.go` (`unsettledWords`).
- `internal/app/row_fields_test.go`; `docs/features.md`, "Row fields no argument filters on". `internal/scenarios`: `Y16` in `scenarios.go`, its set and its cases in `scenarios_test.go`, `falling` in `check.go`. `cmd/elite-mcp/process_test.go` (`find_systems_answers`).

## Builds on

Written against `feat/searches` at `c97548c`, which holds cycles 1 to 51; its code is that of `899da8b`. Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

Two plans of this run come after it: the three station searches, then bodies and stars. What they take from this one, with the need that must survive:

| Thing | What it is here | What later plans add, and what is not built here | The need |
|---|---|---|---|
| A sort order in a query | One small value in `search`: which order and which direction | A name beside them, for an order such as "share of a material". No argument, type or refusal for a name is made here | One rule for defaults and refusals in every search |
| `sort_by`, `sort_direction` | Arguments of `find_systems` (contract 1) | The same two in five more tools, with other lists and, for a commodity, another default | A model learns one way to sort |
| The second key | `distance`, nearest first, after every order but distance | The same after every order but distance and price | Rows of one value come nearest first |
| The value a row was sorted by | A number, a time, Spansh's own word, or none, given by the adapter with each row (contract 4) | Other units than a fraction made a percentage | The check and the shown value come from one reading of Spansh's row |
| Lists by direction | A system's Powers: the lowest entry ascending, the highest descending | The Powers of a station's system; rings, belts and hotspots | It is what Spansh does |
| `sort_value` | One property of a row (contract 6), with the sentence for a search in which nothing found has a value | The same in five more tools, with the same text | The rows of a value no other property shows say why they stand where they stand |
| Spansh's list of sortable fields | Asked for and kept for systems, with an error and a text of its own for a field it lacks (contract 3) | The lists of stations and of bodies, with the same error and text | An unknown key gives no error |
| The order check | One rule in `search` (contract 5) | An allowance for the shares, which Spansh sorts rounded | An order Spansh lists and does not keep gives no error either |
| The coverage check | The table in `docs/features.md`, its reader, the check and the live comparison, all in the tests of `spansh`, for systems (contract 7) | A recorded list for stations and one for bodies, and rows in the table | The owner's rule holds by a test and not by memory |
| The third kind of reason in the filter rule | `The sort's own: `, for `sort_value` alone (contract 7) | A row of the table for each tool that gains `sort_value` | Neither opening of today is true of it |

So the shape of an order must have room for a name, and the check for an allowance, without either being written here. **`find_commodity_markets` keeps its own `sort_by`, and `StationSort` and `sortRules` stay as they are:** a later plan moves them, and two ways of writing a sort in `spansh` until then are intended.

## What was measured

`docs/decisions.md`, "What was measured on 2026-12-27", holds the rules of Spansh's sorting. Below is what the code needs besides, from 80 requests of that day to the system search and the 2,251 rows in their answers (repeats included).

**The list.** `GET https://spansh.co.uk/api/systems/sortable_fields` answers 38 entries under `fields`, not `values` as a value list does:

```json
{"fields":[{"field":"allegiance","type":"string"},{"field":"bodies","type":"combined"},{"field":"body_count","type":"integer"}]}
```

**How a row writes the 25 fields** (their names are in contract 2):

- A value Spansh does not have is a missing key. No row held `null`, an empty word or an empty list for one of the 25.
- Missing in some rows: `allegiance`, `body_count`, `controlling_minor_faction`, `controlling_minor_faction_state`, `controlling_power`, `government`, `nearest_populated_distance`, `power`, `power_state`, the three control figures, `primary_economy`, `secondary_economy`, `security`. The other ten were in every row.
- The three control figures were missing in exactly the 546 rows without a `controlling_power`.
- 0 is an ordinary value of `population`, `landmark_value`, the two estimated values, `power_state_reinforcement` and `power_state_undermining`.
- `updated_at` is written `2026-12-27T09:26:50Z`. `power` is a list of names. `power_state_control_progress` is a fraction, such as `0.047426`.

**The 12 fields that give no order.** For `bodies`, `landmarks`, `minor_faction_presences`, `stations` and `synthesis_recipes`, a sort without a name is refused with HTTP 400, and one with a name gives the same rows in the same order whichever of the five is asked. Asked over the whole galaxy, no system has a `state`, a `thargoid_war_days_remaining`, a `thargoid_war_ports_remaining` or a `thargoid_war_progress`, and `thargoid_war_failure_state`, `thargoid_war_state` and `thargoid_war_success_state` are `None` for every system.

**Not measured:** what Spansh counts in `body_count`, and how it works out the two estimated values, `landmark_value` and `nearest_populated_distance`. No text says anything of it.

## What changes

- **`internal/search`** owns which orders a system search has, the two directions, the rule for defaults and refusals, the value a row was sorted by, the order check, and whether nothing found has a value.
- **`internal/spansh`** owns Spansh's field for each order, its list of sortable fields, the sort keys of the request, and reading the value from a row. It gains recorded answers, a fuzz target, live tests and the coverage check.
- **`internal/searchtools`** gives `find_systems` the two arguments, `sort_value`, two refusals and one sentence of the hint, and changes the opening words of its description and the text of `systems`.
- **`internal/app`**: the filter rule's third kind of reason, new cases of `TestBadArgumentsSendNoRequest`, one changed schema golden and one new answer golden.
- **`internal/scenarios`, `cmd/elite-mcp`**: `Y17` with its recorded set, asked of the built program too.
- **Documents** (contract 8), and the doc comment of every package above.

**What does not change:** the other searches, `station_market` and `system_factions`; every request they send and every recorded answer that exists; what a call of `find_systems` without a sort argument sends and answers; the shared text of `page`; the server's instructions; `toolkit`; the import table.

## What must hold

Lines marked **Invariant** hold as written; if one cannot be built, stop and report. Everything else in this plan is the planned shape. Where the code demands something different (a name collides, the project already writes that kind of value another way, the import rules forbid it, a dependency behaves differently than assumed here), build what works, keep the need each contract states, and report what the plan said, what you built and why. Preference is not a reason. Names this plan does not pin are yours to choose.

### Invariants

1. **Invariant:** A call that gives no sort argument sends Spansh exactly the request it sends today, and does not ask for the list of sortable fields. <!-- PROTECTED --> So are the two system searches the server makes for itself (contract 3).
2. **Invariant:** No order but distance and price is sent to Spansh unless Spansh's own list of sortable fields holds its field. <!-- PROTECTED -->
3. **Invariant:** Rows seen out of order never reach the model. <!-- PROTECTED --> A page that breaks contract 5 is refused whole, as every other breach is.
4. **Invariant:** A row for which Spansh has no value to sort by has none: it is never read as 0 or as an empty word. <!-- PROTECTED -->
5. **Invariant:** Each kind of search owns its list of orders, its names for them at Spansh, and how its rows are read. Only the shape of an order, the value sorted by and the order check are shared. <!-- PROTECTED --> There is no one list of all orders with marks for where each applies, so an order added for bodies touches nothing of systems. No test shows this: the section `# Sort orders` of `search`'s doc comment states it, and it is among the manual checks.
6. **Invariant:** Every field of a recorded list of Spansh's sortable fields is an order of each tool of that kind, or stands with a reason in `docs/features.md`; never both, and never neither. <!-- PROTECTED -->
7. **Invariant:** No row of `archtest`'s import table changes, and there is no new package. <!-- PROTECTED -->

### Contract 1. The two arguments

Needed by the model, which reads names and texts, and by the later searches, which take the same rule. The names and values are pinned; the wording may be adjusted as long as it says the same.

| `sort_by` | `sort_direction` | What is asked |
|---|---|---|
| left out | left out | Nearest first: today's request |
| left out | given | By distance in that direction; `descending` is farthest first |
| `distance` | left out | Nearest first |
| `distance` | given | By distance in that direction |
| any other order | left out | Refused, before a journal file is read or anything is sent |
| any other order | given | That order |

- `sort_by` is an enum of `distance` and the 25 orders of contract 2; `sort_direction` one of `ascending` and `descending`. Both lists come from `search`.
- **Neither has a schema default.** A later search has a default that depends on what is searched for, and the SDK would fill one in before the handler could tell; so the texts state it, in every tool alike.
- **The rule belongs to `search`,** in the `Normalize` of the query, and the edge only words it. An order either has a direction of its own when none is given, as distance has here and price has elsewhere, or needs one.

| Text | Words |
|---|---|
| `sort_by` | The order of the rows. Left out, by distance: nearest first, unless sort_direction is descending. Every order but distance needs sort_direction, and each row then gives in sort_value what it was sorted by. A name that is also a property of the row sorts by that property; the others, such as body_count, region or estimated_scan_value_cr, sort by a figure or word of Spansh's that the row may show nowhere but in sort_value; x_ly, y_ly and z_ly are the system's coordinates. Rows for which Spansh has no value stand last in both directions, as a system no Power controls does under power_control_percent, power_reinforcement and power_undermining. Rows with the same value are nearest first. Words are in the order of Spansh's own words, character by character, capitals before small letters: so security and power_state go by the word and not by how safe or how strongly held a system is. powers goes by the one of the system's Powers that comes first in that order when ascending, and by the one that comes last when descending. updated_at is when Spansh's record was updated, not when a player was there. Keep sort_by and sort_direction the same from page to page: a later page asked with another order skips or repeats rows. |
| `sort_direction` | The direction of sort_by. ascending: the lowest number, the earliest time or the first word first. descending: the highest, the latest or the last first. Given without sort_by, it applies to the order the search has without one. |
| The refusal of an order without a direction | names `sort_by` with the order given, `sort_direction`, and both its values with what each puts first |

The text of `sort_direction` is written so that it is true of every search; the later ones take it word for word.

### Contract 2. The orders of `find_systems`

Needed by the model, which guesses a name from the row's property and its unit, and by the adapter. Order names are pinned. The third column says how the value reads.

| Order | Spansh's field | Value |
|---|---|---|
| `name`, `allegiance`, `controlling_power`, `government`, `power_state`, `primary_economy`, `region`, `secondary_economy`, `security` | the same | a word |
| `controlling_faction` | `controlling_minor_faction` | a word |
| `controlling_faction_state` | `controlling_minor_faction_state` | a word |
| `powers` | `power` | a word: of the list, the lowest entry ascending, the highest descending |
| `body_count`, `population` | the same | a number |
| `power_reinforcement` | `power_state_reinforcement` | a number |
| `power_undermining` | `power_state_undermining` | a number |
| `power_control_percent` | `power_state_control_progress` | a number: Spansh's fraction times 100 |
| `estimated_mapping_value_cr`, `estimated_scan_value_cr`, `landmark_value_cr` | the name without `_cr` | a number |
| `nearest_populated_distance_ly` | `nearest_populated_distance` | a number |
| `x_ly`, `y_ly`, `z_ly` | `x`, `y`, `z` | a number |
| `updated_at` | the same | a time |

### Contract 3. What is sent to Spansh

Needed by Spansh, which keeps the order it is asked for, and by the two later plans, which send other fields by the same rules.

- An order but distance: `"sort": [{"<field>": {"direction": "desc"}}, {"distance": {"direction": "asc"}}]`, `asc` or `desc` in the first key as asked, and always `asc` in the second. Distance: one key, as today, with `desc` for farthest first.
- **The list of sortable fields** is asked for by the first order but distance of the process, before its search is sent, and kept as the value lists are: one request for all callers, and an answer that fails, does not decode or lists nothing is not kept and ends the call as a failed value list does. The path, `/api/<systems, stations or bodies>/sortable_fields`, and what is kept go by the kind of search, so that two more lists can join. The list is asked in the one place that writes the two sort keys, so no later order can go around it.
- **A field the list lacks** ends the call before the search is sent. The error is one type for every kind of search: a `*search.SourceContractError` that also holds the order as a caller writes it and the field. `valueMissingText` does not fit it: it would say that the server cannot "search for" `population`, while `min_population` still works. The text is one too, and only the order and the field in it change:

  > Spansh's list of the fields this search can be sorted by no longer holds "power_state_undermining", which sort_by power_undermining stands for: Spansh has probably renamed it. No search was made. This server must be updated before it can sort by power_undermining again; tell the user. A search by another order, or with no sort_by, can still be made.

  For a search from the player's system the log names the list and the field alone, by the rule of `journalToolError`.
- **The server makes two system searches besides the one a `find_systems` call asks for, and they stay nearest first with no list asked for:** `Service.SystemFactions`, for `system_factions`; and `Service.factionListed`, which looks for a faction's exact name when Spansh's lookup does not offer it, for the three faction arguments of `find_systems` and for `controlling_faction` of the three station searches. Each builds a query of its own, and there is no third. So a sorted `find_systems` with such a name makes the small search nearest first and its own search sorted.

### Contract 4. The value a row was sorted by

Needed by the order check and by `sort_value`, which must come from one reading.

- It is a number in the server's unit, a time, one word of Spansh's exactly as written, or none. The adapter gives it with each row, for a search by any order but distance and for no other, from the key of contract 2 and never from another field of the row. A key that only sorting needs, such as `body_count` or `region`, is read only for a search that sorts by it, so no other search can fail on it.
- **None** is a missing key, `null`, an empty word and an empty list. A 0 is a value.
- **The control figures of a system no Power controls have no value,** whatever `search.SystemInfo` holds for them: Spansh gives none, so such a system stands last in both directions and shows no `sort_value`.
- A value of another JSON type than contract 2 says is a `*search.SourceContractError`; for a key that only sorting needs, one that names the row.

### Contract 5. The order check

Needed because an order Spansh lists and does not keep gives no error. One rule in `search`, on the values of contract 4 and the rows' distances:

- Rows with a value stand in the direction asked for: numbers by size, times by time, words by their bytes, as Spansh sorts them.
- Rows with no value stand after every row with one, in both directions.
- Two values are the same only when they are equal exactly. Rows of the same value stand nearest first, by the check and the tolerance distances have today. Among rows with no value nothing more is checked.
- An order by distance is checked as today, in the direction asked for.
- A page with values of two kinds is a breach.

**The page is checked as Spansh returned it, before `factions_absent` leaves rows out,** as every other rule is. So a row out of order refuses the page also when it would have been left out, and what is kept needs no second check, since rows taken out of an ordered list leave it in order.

### Contract 6. What the answer shows

Needed by the model, which must see why a row stands where it stands.

- **`sort_value`** is one property of a row, a number or a string, for every order that needs a direction. A time is written as the row's `updated_at` is. A number is shown to twelve significant digits: so rows that differ show it, 0.57 times 100 is 57, and a very small number is not shown as 0. It stands also where the row has the property itself, and may then differ from it: a control percentage is shown to one decimal there, and a word is the server's.
- Its type in the schema is left open, since the SDK gives a Go `any` no type, so the text says what it is. **The text is written once and is true of every search; the later ones take it word for word:** "What the row was sorted by, given for every order that needs sort_direction: a number, in the unit the order's name gives, if any, such as ly or percent, and not rounded as the row's own property can be; a time, in UTC (RFC 3339); or Spansh's own word, such as Fortified, which can differ from the word of the arguments and of the row. Absent for any other order, and when Spansh has no value for the row."
- **When nothing found has a value,** `hint` says so: "Spansh has no value for power_undermining for any system it found for this search, so the rows are in no order of it." The order and the noun, here "system", are the search's own, the noun as its other hints have it; the rest is one text for every search. An order that takes a name, which the later plans bring, needs the name beside it for the sentence to be true.
- That sentence is given on page 0 alone, when the first row Spansh returned has no value: rows without one stand last, so no row of the whole search has one. **`search` judges it from Spansh's page, before `factions_absent` leaves rows out,** and hands it on with the page: judged from the rows shown, it would be false whenever the rows with a value were the ones left out. With `factions_absent` the hint holds both this and what it says today. An empty page has today's hint alone.
- The largest answer has a `sort_value` of 60 characters on each of 25 rows. A trial on `899da8b` gave 68,959 of the 70,000 characters allowed, from 67,059.

### Contract 7. The coverage check and the filter rule

Needed by the owner's rule, and by the two later plans, which add rows and lists.

- **`docs/features.md` gains the heading `## Sort orders of Spansh no search offers`,** with a table whose header is `| Tools | Spansh's field | Why |`. A row stands for each of its tools with each of its fields, both in backquotes and parted by commas, as in the table of row fields; a field's name may hold a digit. Its rows here are of `find_systems` and the 12 fields of "What was measured", with what was seen of each. The section says that it covers `find_systems`, and that the other searches do not take these orders yet.
- **The recorded list** is `internal/spansh/testdata/replay/responses/sortable_fields/systems.json`, whole. Later lists go beside it.
- **The check** reads the recorded list, the orders of each tool of that kind with the field the adapter sends for each, and the table. It fails on a field that is neither offered nor in the table, on one that is both, on a table row whose field the list lacks or whose tool is none of the searches it covers, on an empty reason, and on an order whose field the list lacks. It stands in the tests of `spansh`, with the reader of the table, because it takes the fields from the adapter's own mapping and not from a second table; the orders of a tool are `search`'s list, which `TestSchemaComesFromDomain` holds the tool's enum to. A kind of search joins it with its recorded list and its tools, and each tool with its orders; an order may stand for more than one field, as a commodity's quantity will, by buying or selling.
- **A live test** compares each recorded list with Spansh's. It fails when a field an order uses is gone, and logs a field that is new and a field with a reason that is gone.
- **`TestRowFieldsHaveFilters` takes a third opening for a reason, `The sort's own: `, and takes it for the field `sort_value` alone.** `docs/features.md` gives `sort_value` of `find_systems` its row under "Row fields no argument filters on", and the section says why: a value shown only because a search sorted by it needs no filter.

### Contract 8. The other texts, and the documents

| Where | What |
|---|---|
| The description of `find_systems`, "near a reference system, nearest first: " | becomes "near a reference system, nearest first or by sort_by: ". It stands at 3,984 bytes and must stay under 4,000; this makes it 3,998. Nothing else is added to it |
| The text of `systems`, "The systems found, nearest first. Empty when nothing matched." | "The systems found, in the order asked for, nearest first when the call asks for none. Empty when nothing matched." |
| `docs/tools.md`, the section on `find_systems` | that it can sort, by what kinds of thing, that every order but distance needs a direction, where rows without a value stand, that words go by Spansh's own, and what `sort_value` is |
| `docs/features.md` | contract 7; "Left out of the features that are built", the row "Powerplay in the searches": "; and a sort on the control figures, which nothing asked for" goes, and the sentence before it stays; "A reason starts with one of two openings" names three; the last section, on a coverage check, names the new section too |
| `docs/acceptance-questions.md` | the row of `Y17` |
| `CLAUDE.md`, "When the game updates", step 5 | one sentence on the live test of contract 7: what it compares, on what it fails, and that a new field it logs needs an order or a reason |
| Doc comments | `search`, `spansh` and `searchtools` each get a section headed `# Sort orders`; `app` names the third opening and `sort_value`; `scenarios` says what the check of `Y17` asserts. The comments that say systems are always nearest first (`SystemQuery`, `VerifySystems`, `Source.Systems`, `nearestFirst`) say what is now true |

Among the tests of today only the schema golden holds the words "nearest first" of `find_systems`, in both places.

### Contract 9. The question, and what is recorded

Needed by the owner's acceptance.

- **`Y17`:** "Which systems within 50 ly of Sol are being undermined the most?" It calls `find_systems` with `reference_system` `Sol`, `max_distance_ly` 50, `sort_by` `power_undermining` and `sort_direction` `descending`, and wants rows. Its check asserts what any correct answer holds, also just after a weekly reset, when every figure can be 0: each row within 50 ly, with a `controlling_power`, a `power_undermining` and a `sort_value` equal to it, and the rows in falling order of `sort_value`.
- **Recorded for the adapter:** the list, and searches from Sol whose rows between them hold a value for each of the 25 orders: one for each kind of value, a number, a word, a time and the list of Powers, and one by `nearest_populated_distance_ly`, which a system with people in it does not have. Each keeps at most three rows, with the fields the adapter reads and all 25 fields of contract 2.
- **The implementer sends Spansh at most ten requests** for all of this and `Y17`'s set, one at a time ("Traps").

## Traps

- **No test, rule or step is weakened to get a pass.** A failure caused by something outside the repository, such as Spansh answering otherwise, is reported with what was sent and what came back, and not worked around. An existing test changes only where it asserts what this plan replaces, and each is recorded with the adjustments.
- **A `guard:` line with `hits` above 0 stops the work for the owner.** No agent edits, deletes or rewrites anything to clear it.
- **No personal data** in code, fixtures, docs, commit messages or pull request text. A recorded system row keeps no embedded station, and a minor faction whose name may be a players' group is renamed to `Example ...`, as the notes of `Y16`'s set say. A made-up name must leave the page in the order it was sorted by.
- **A wrong tool description is a defect, not a nit.** No text says "alphabetical" or "by rank" of an order, that a player was in a system at its `updated_at`, or how Spansh works a figure out. `unsettledWords` lists what no text of `find_systems` may hold.
- **`elite-mcp.exe` and `elite-mcp-stable.exe` are the owner's** and may be running. Never stop them and never build to the path of either.
- **Recording needs the network;** without it, report blocked. A list is a GET of its path, a search the body the program builds, sent as it is: `curl -sS -A "elite-mcp/dev" -H "Content-Type: application/json" --data-binary @<body file> https://spansh.co.uk/api/systems/search`, at least two seconds apart, stopping for good on a 429. If the list has changed since 2026-12-27, a new field gets a reason that says whether it sorts was not measured, and the change is reported.
- **Comparing two numbers for equality is meant.** `tolerance` allows at least 0.001, which would call two near values the same and refuse a right page for its distances. The decimals measured closely are sorted as finely as they are shown (`docs/decisions.md`); the shares, which are not, are no order here.
- **Words are compared as bytes,** with no folding of case and no collation: Spansh puts `van Maanen's Star` after every name with a capital.
- **Reading the value from `SystemInfo` passes every test in which each row has a value.** A system without a controlling Power then reads as 0 and stands in the wrong place, and `security` compares the server's words.
- **`decodeValueList` reads `values`;** the list of sortable fields stands under `fields`, and its fields are no value list of `listFields`.
- **`spanshtest` refuses two routes that answer the same request.** An edited list or answer is served by its test (`answerGet`, `answerSystemSearch`).
- **The first sorted search of a process makes one more request** than a plain one. That is meant.
- **Tests that change on purpose:** `TestSchemaComesFromDomain/find_systems` (two more properties); `largestSystemsAnswer`, which sorts and requires `sort_value` on every row; `TestRowFieldsHaveFilters`, with cases for the third opening; `TestToolSchemasMatchGolden/find_systems` by its golden; `TestFuzzSeedsComeFromFixtures`, whose `answerKind` learns the new path; `FuzzDecodeSystems`, if the decoder takes the order; `TestClosedSetsAreStable` and `TestEveryDomainValueIsMapped`, which gain the new closed lists; the opening comment of `live_test.go`, which counts the live requests and names the searches with a page above 3; and comments that say "Always nearest first" of systems.
- **Tests that must pass unchanged:** `TestSystemRequestsMatchGolden`, `TestRowFilterRequestsMatchGolden`, `TestVerifySystemsRejects`, `TestVerifySystemsByFaction`, `TestSystemsByFaction`, `TestAbsentFactionsNeverReachSpansh`, `TestNoGoldenRequestAsksForAbsence`, `TestEveryPagingToolSaysToKeepTheLimit`, `TestValueMissingText`, `TestPledgeRoleTextsSayWhatIsWorkedOut`, `TestPowerplayFiguresAreReadAlikeInBothTools`, and every golden answer of an existing scenario.

## Out of scope

- **The other five searches,** with the price order of `find_commodity_markets`, and any argument for a name. Two later plans of this run bring them.
- **`station_market` and `system_factions`,** which look up one place.
- **A sort by a list,** such as a system's stations or factions, and by conflict progress: Spansh ignores them.
- **A filter on the 11 values that no property of a row shows,** such as `region` or `body_count`: the owner's decision (`docs/decisions.md`, "2026-12-27 — Sort orders in the searches", point 3).
- **A second key the caller chooses,** and an echo of the order in the answer.
- **The server's instructions.** They say nothing of an order today.
- **The record of the run:** `docs/status.md`, `docs/decisions.md`, `docs/plans/` and `docs/research/` are written by the session after the run, not by the cycle.

## Acceptance criteria

The labels are those of the Validation steps.

| # | Criterion | Proved by |
|---|---|---|
| 1 | Defaults and refusals follow contract 1 | D1 of step 8, T1 and T2 of step 10, step 11 |
| 2 | A call without a sort argument, and the two searches the server makes for itself, send what they send today (invariant 1) | A2 of step 9, D5 of step 8, the golden tests of step 9, step 6 |
| 3 | Each of the 25 orders sends its field and reads its value from the row (invariants 2, 4) | A1, A3 to A6 of step 9 |
| 4 | A field Spansh no longer lists is refused before the search (invariant 2) | A7 of step 9, T5 of step 10 |
| 5 | Out-of-order rows are refused (invariant 3) | D2 of step 8, A8 of step 9 |
| 6 | `factions_absent` changes neither the check nor the sentence on values | D3, D4 of step 8, T4 of step 10 |
| 7 | The answer shows `sort_value` as contract 6 says | T3 of step 10 |
| 8 | Every field has an order or a reason, and a new or lost one is seen (invariant 6) | A9, A10 of step 9, step 15 |
| 9 | The filter rule takes its exception for `sort_value` alone | step 11 |
| 10 | The sizes hold | step 12 |
| 11 | `Y17` passes in process, through the built program and live | steps 11, 13, 16 |
| 12 | Nothing else changed, and the import table stands (invariant 7) | steps 6 and 7. Invariant 5 has no test and is a manual check |
| 13 | The documents say what is built | step 18 |

## Suggested split

A comes first, B needs its types, C needs both.

| Part | Files | Done when | Model |
|---|---|---|---|
| A. The domain and the adapter | `internal/search`, `internal/spansh` with its recorded files, their `doc.go`, the new section of `docs/features.md` that the coverage check reads | steps 8 and 9 hold | Opus: it decides what counts as a value and as the same value, in shapes two later plans build on, and it records and trims answers by hand; it needs the network |
| B. The tool | `internal/searchtools`, `internal/app` with its goldens, the row of `sort_value` in `docs/features.md` | steps 10 to 12 hold, `Y17` apart | Opus: every text is read by a model, and the description has 15 free bytes |
| C. The question, the live tests and the documents | `internal/scenarios`, `cmd/elite-mcp`, the live tests of `internal/spansh`, `docs/`, `CLAUDE.md` | steps 11, 13 and 18 hold, and the live tests are written | Opus: it records a set by hand, and says what players and planners read; it needs the network |

Estimated added lines: 450 to 600 of code, 150 of doc comments, 900 to 1,200 of tests, 700 to 1,000 recorded and golden.

## Manual checks after the run

- In the Claude app with the new build, ask which systems near you are being undermined the most. Compare the first one's figure with the galaxy map's Powerplay view.
- Ask for the next page of that answer. It should go on where the first one ended, in the same order.
- Ask for the systems with the lowest security near Sol. The answer should not present the order of the words as an order of safety.
- Ask for the systems whose records changed last. The answer should not say that a player was there at that time.
- Read "Sort orders" in the doc comment of `internal/search` (`go doc -all ./internal/search`). It should say that each kind of search has a list of orders of its own, and what the searches share.
- Read "Sort orders of Spansh no search offers" in `docs/features.md`. It should hold only what Spansh ignores and what holds nothing to sort by.

The pull request's description must carry all of this section.

## Before running the validation

- Run every command from the root of this cycle's worktree, in the Bash tool (Git Bash), never PowerShell or cmd, with paths written `C:/...`. Every `go` command runs in the foreground with a timeout of 600000 ms, never in the background and never with `-race`.
- `elite-mcp.exe` and `elite-mcp-stable.exe` are the owner's own programs and may be running. No step stops, builds or looks for either. The build to test is `bin/elite-mcp-dev.exe`.
- Two commands that write the same file under `bin/` never run at the same time, nor do two that call the live Spansh.
- **Steps 8 to 10 list behaviours, each with a label, an input and its result.** For each one find the test that proves it in the package named, run it with `go test <package> -count=1 -v -run '^TestName$'` (add `/^subtest$` where it is a subtest), and require its own `--- PASS:` line. A test that loops over its cases without a subtest for each proves none of them. A behaviour with no test, or with a test that would pass if the result were wrong, fails the step. Record the test's name beside each label.
- Step 14 reads the real journal folder of this PC, read-only. If the test says that the folder was not found, it could not run; it has not failed.
- Steps 15 and 16 use the network. If Spansh cannot be reached, they could not run; they have not failed.
- A line that a test logs carries a `file.go:NN:` prefix. `grep -c` exits 1 when it prints `0`.

## Validation

1. Run `go build ./...`. It exits 0.
2. Run `go vet ./...`. It exits 0 and reports nothing.
3. Run `gofmt -l .`. It prints nothing.
4. Foreground, timeout 600000 ms. Run `go test ./... -count=1`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network, and the real journal folder is not read.
5. Run `GOOS=darwin GOARCH=arm64 go build ./...`, then `GOOS=darwin GOARCH=arm64 go vet ./...`. Both exit 0.
6. Run `git diff --exit-code origin/feat/searches -- internal/match internal/upstream internal/config internal/buildinfo internal/toolkit internal/engineering internal/jumprange internal/gamedata internal/commander internal/journal internal/statetools internal/livecheck internal/mcptest internal/spansh/spanshtest internal/archtest NOTICE go.mod go.sum`. It exits 0 and prints nothing. Then run `git diff --name-status origin/feat/searches -- internal/spansh/testdata/replay/requests internal/spansh/testdata/replay/responses internal/scenarios/testdata`. It prints at least 14 lines and every line starts with `A`; one names `responses/sortable_fields/systems.json`, and every line under `internal/scenarios/testdata/` names a path in `Y17/`: no recorded file that existed changed. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/scenarios`. It prints exactly one line, `A` for `Y17.json`. Then run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas internal/app/testdata/tool_list.json`. It prints exactly one line, `M` for `schemas/find_systems.json`: no text of another tool changed.
7. Run `go test ./internal/archtest -count=1 -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`. Then run `go test -count=1 -cover ./internal/search ./internal/spansh ./internal/searchtools`. Each of the three lines reports coverage of 95.0% of statements or more.
8. Behaviours of `./internal/search`, on a source of the tests' own; no network. D1: a system query with no order and no direction reaches the source as nearest first; `descending` alone as farthest first; distance with no direction as nearest first; population `ascending` as that; population with no direction is refused, and so are an order and a direction outside their lists, each refusal before the source is asked anything; seven subtests. D2: pages of rows given as (value, light years), each its own subtest. Descending: (9, 30), (5, 10), (5, 20), (none, 3), (none, 1) passes; (5, 10), (9, 30) is refused; (none, 3), (9, 30) is refused; (5, 20), (5, 10) is refused. Ascending: (0, 20), (none, 10) passes; (none, 10), (0, 20) is refused; (5, 20), (5.0000001, 10) passes, since the two are not the same; (5.0000001, 10), (5, 20) is refused; `Zeta` before `alpha` passes and `alpha` before `Zeta` is refused; an earlier time before a later one passes and the reverse is refused; a number beside a word is refused. By distance, descending, 20 ly before 10 ly passes and the reverse is refused. Every refusal is a `*search.SourceContractError` and gives no row. D3: with an absent faction, a source page descending of (9), (5), (none), whose first row holds that faction, gives the rows (5) and (none), `Absent` 3 and 1; a source page (5), (9), whose second row holds it, is refused. D4: the page says that nothing found has a value for page 0 whose rows all have none, also when one of them is left out for an absent faction; it does not say so for page 0 whose first row has a value and is the one left out, for page 1 whose rows all have none, for a page with no row, or for an order by distance; each its own subtest. D5: `SystemFactions` asks the source for nearest first; and a system query by population descending, with a faction name that the lookup does not offer, asks the source twice: first for that name, nearest first, then by population descending. Then run `go test ./internal/search -count=1 -v -run '^(TestClosedSetsAreStable|TestVerifySystemsRejects|TestVerifySystemsByFaction|TestSystemsByFaction)$'`. The output has a `--- PASS:` line for each of the four tests, for a subtest of `TestClosedSetsAreStable` that holds the 26 orders of systems and for one that holds the two directions.
9. Behaviours of `./internal/spansh`, on the replay server; no network. A1: for each of the 25 orders, as a subtest named after it, the request's `sort` is `[{"<field>":{"direction":"asc"}},{"distance":{"direction":"asc"}}]` with the field of the plan's contract 2, that field is in the recorded list of sortable fields, and with `descending` the first direction alone is `desc`. A2: with no order, and with distance ascending, the `sort` is `[{"distance":{"direction":"asc"}}]`, and with distance descending `[{"distance":{"direction":"desc"}}]`; in all three the list of sortable fields is asked for 0 times. A3: for each of the 25 orders, as a subtest named after it, a recorded row gives exactly the value that stands under the order's field in the recorded JSON, read there apart from the adapter: a word as written, a number as it is, the control progress times 100, a time as that time; and none of the 25 is "no value". A4: a row without the key, one with `null`, one with an empty word and one with an empty list each have no value, while `0` is the number 0, each its own subtest; a recorded or hand-written row without a `controlling_power` has no value for each of the three control figures. A5: `power` of `["Yuri Grom","Aisling Duval","Li Yong-Rui"]` gives `Aisling Duval` ascending and `Yuri Grom` descending. A6: a row whose `body_count` is written as a text fails a search by `body_count` with a contract error that names the row, and fails neither a search by `region` nor one with no order. A7: two sorted searches ask for the list once; a list answered with 503 every time ends the search as unavailable with no search sent, and the next call asks again; a list without `power_state_undermining` ends a search by `power_undermining` with an error that holds the order and the field and is a contract error, with no search sent, while a search by `population` runs; an answer with no `fields`, and one with none in it, are contract errors that are not kept; each its own subtest. A8: a recorded answer whose rows stand nearest first, served for a search by population descending, is refused with a contract error. A9: the coverage check passes on the recorded list, the orders and `docs/features.md`; and on made-up entries it finds exactly one problem for a field with neither an order nor a reason, one with both, a reason for a field the list lacks, a reason for a tool that is none of its searches, an empty reason, and an order whose field the list lacks, each its own subtest. A10: the comparison the live test makes, on made-up lists: a field an order uses that is gone fails it; a new field, and a field with a reason that is gone, are reported and do not. A11: each recorded sorted search passes through the service and the adapter with its rows. Then run `go test ./internal/spansh -count=1 -v -run '^(TestSystemRequestsMatchGolden|TestRowFilterRequestsMatchGolden|TestStationRequestsMatchGolden|TestMarketRequestsMatchGolden|TestShipAndModuleRequestsMatchGolden|TestBodyRequestsMatchGolden|TestStarRequestsMatchGolden|TestEveryDomainValueIsMapped|TestFuzzSeedsComeFromFixtures|TestRecordedSystemRowsNameNoPlayersStation|TestNoGoldenRequestAsksForAbsence|TestUnorderedResultIsCaught)$'`. The output has a `--- PASS:` line for each of the twelve tests and no `--- FAIL` line. Then run `go test ./internal/spansh -list '^Fuzz'`. It lists ten fuzz targets: the nine for stations, bodies, systems, stars, value lists, station names, faction names, body names and a route's plot, and one for the list of sortable fields. Run that one, and then `FuzzDecodeSystems`, each with `go test ./internal/spansh -run '^$' -fuzz '^<its name>$' -fuzztime 20s`. Each output has at least one line starting `fuzz: elapsed:` and a line `PASS`, ends with a line starting `ok`, and reports no failing input. The warning `no fuzz tests to fuzz` is a failure of this step.
10. Behaviours of `./internal/searchtools`; no network. T1: the schema of `find_systems` has `sort_by` with the 26 values of `search`'s list and `sort_direction` with `ascending` and `descending`, neither with a default, and no `sort_name`; the texts of the two, of `sort_value` and of `systems` are held word for word. T2: `sort_by` `power_undermining` with no direction is refused with a text that holds `sort_by`, `power_undermining`, `sort_direction`, `ascending` and `descending`; the player's system is not asked for and the searcher is not called, with a system named and with none; this is a case of `TestRefusedArgumentsReadNoJournal`. T3: a row's `sort_value`, each its own subtest: the number 0 is shown as `0`; 4.7426 as `4.7426`; 0.57 times 100 as `57`; 18320926115 as `18320926115`; 0.000000001234 as a number above 0; a time as RFC 3339 in UTC; the word `Medium` as `Medium` beside the row's `security` `medium`; no value, and an order by distance, give no `sort_value`. T4: the hint, each its own subtest: a page of which `search` says that nothing found has a value gives the sentence with the order's name; with `factions_absent` it gives that sentence and what the page looked at and left out; a page of which it does not say so has neither; an empty page has today's hint alone. T5: a field gone from Spansh's list gives a text that names the order and the field, says that no search was made and to tell the user, says that another order can still be asked for, and does not hold the words "search for"; from the player's system, the log line names the field and not the system. Then run `go test ./internal/searchtools -count=1 -v -run '^(TestLargestAnswerFitsBudget|TestDescriptionRules|TestSchemaComesFromDomain|TestEveryPagingToolSaysToKeepTheLimit|TestRefusedArgumentsReadNoJournal|TestValueMissingText|TestFindSystemsBuildsQuery|TestFindSystemsBuildsOutput|TestFactionTextsOfTheTools|TestPowerplayFigureTextsGiveTheCommunitysReading|TestPledgeRoleTextsSayWhatIsWorkedOut|TestSystemTextsAfterTheUpdate|TestSystemFiguresKeepTheirSideOfALimit)$'`. The output has a `--- PASS:` line for each of the thirteen tests and no `--- FAIL` line.
11. No network. Run `go test ./internal/app ./internal/scenarios -count=1 -v -run '^(TestRowFieldsHaveFilters|TestScenarios|TestToolListIsStatic|TestToolSchemasMatchGolden|TestToolsDocumentCoversEveryTool|TestPowerplayFiguresAreReadAlikeInBothTools|TestBadArgumentsSendNoRequest|TestInstructionsRules|TestEveryQuestionHasAScenario|TestServerOffersExactlyTheQuestionedTools|TestChecks|TestAllIsComplete|TestEveryScenarioHasItsData|TestRecordedSystemRowsNameNoPlayersStation)$'`. The output has a `--- PASS:` line for each of the fourteen tests and no `--- FAIL` line; for `TestScenarios/Y17`, with `/newest` and `/older`; for a right answer and at least four wrong ones under `TestChecks/Y17`, among the wrong ones rows out of order, a row without `sort_value`, and a `sort_value` that is not the row's `power_undermining`; under both `TestBadArgumentsSendNoRequest/newest` and `/older` for at least three cases that name a sort of `find_systems`: no direction, an unknown order and an unknown direction; and for subtests of `TestRowFieldsHaveFilters` that show a reason starting `The sort's own: ` accepted for `sort_value` and refused for another field.
12. In the output of step 10 (run it again if it was not kept), after `=== RUN   TestLargestAnswerFitsBudget/find_systems`, the line that holds `largest answer:` gives a number from 68500 to 70000. Record it. Then run `python -c "import json;d=json.load(open('internal/app/testdata/schemas/find_systems.json',encoding='utf-8'));p=d['inputSchema']['properties'];print(len(d['description'].encode()),'sort_by' in d['description'],len(p['sort_by']['enum']),p['sort_direction']['enum'],sorted(k for k in p if k.startswith('sort')),'default' in p['sort_by'] or 'default' in p['sort_direction'],'sort_value' in d['outputSchema']['properties']['systems']['items']['properties'])"`. It prints a number below 4000 and then exactly `True 26 ['ascending', 'descending'] ['sort_by', 'sort_direction'] False True`.
13. Run `go build -o bin/elite-mcp-dev.exe ./cmd/elite-mcp`, then `./bin/elite-mcp-dev.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`. Then run these two, which do not depend on each other and may run at the same time in one tool call: `go test ./cmd/elite-mcp -count=1 -run '^TestProcess$/^newest$' -v -args -exe=bin/elite-mcp-dev.exe`; and the same with `'^TestProcess$/^older$'`. Each output has a `--- PASS:` line for every subtest it runs, among them one that asks `Y17` of the built program and holds `Y17` in its name, and no `--- FAIL` line. No request goes to the real Spansh.
14. Run `go test ./internal/livecheck -count=1 -run '^TestGuard$' -v -args -journal`. The output has a `--- PASS:` line for `TestGuard`, no `--- SKIP` line, and one line that holds `guard:` in which `hits=0`, `values=` and `commits=` are each followed by a number above 0, and `files=` is followed by a number above 300. Record that line. A `guard:` line with `hits` above 0 is a failure that no agent may try to fix: the work stops for the owner.
15. It uses the network: it calls the real Spansh, read-only, at most eight times, at least a second apart, and starts no plot. Run `git diff origin/feat/searches -- internal/spansh/live_test.go | grep -oE '^\+func TestLive[A-Za-z0-9_]+'`, and look for `func TestLive` in every test file this plan added to `internal/spansh`: these are the plan's live tests, at least two. Run them and no others: `go test ./internal/spansh -count=1 -run '^(<their names, parted by |>)$' -v -args -live`. The output has no `--- FAIL` line and no `--- SKIP` line, the package line starts with `ok`, and there is a `--- PASS:` line for each of these behaviours: L1, Spansh's list of sortable fields for systems holds the field of every order, and what is new in it is logged; L2, a number, by `power_undermining` ascending within 11 ly of Sol, a page of 25, so that rows with no value can be among them; L3, a word, by `government` ascending within 15 ly; L4, a list, by `powers` descending within 20 ly; L5, a time, by `updated_at` descending within 50 ly; L6, by distance descending within 20 ly. Each search passes the service's own check and has at least one row, and L2 to L5 at least one row with a value. If one fails because Spansh answered otherwise than `docs/decisions.md` or the plan's "What was measured" says, report what was sent and what came back.
16. With the program of step 13 still in `bin/` and step 15 finished, run `go test ./cmd/elite-mcp -count=1 -run '^TestLiveScenarios$/^Y17$' -v -args -live -exe=bin/elite-mcp-dev.exe`. It uses the network, with three requests. The pattern asks this one question: without `/^Y17$` the test would also make Spansh plot a route. The output has a `--- PASS:` line for `TestLiveScenarios/Y17`, no `--- SKIP` line and no `--- FAIL` line. A call that fails with the words "could not be reached, or is limiting requests" may be run again once.
17. Run `rm bin/elite-mcp-dev.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp-dev.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text. Then run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`, `/responses/` or `/requests/`: a recorded file that was never committed is not in the pull request. Then run `go list -m github.com/modelcontextprotocol/go-sdk golang.org/x/sys`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0` and `golang.org/x/sys v0.41.0`.
18. Run each command and compare what it prints.
    - `grep -c '^// # Sort orders' internal/search/doc.go internal/spansh/doc.go internal/searchtools/doc.go`: three lines, each ending in `1`. `grep -c 'sort_value' internal/app/doc.go` and `grep -c 'Y17' internal/scenarios/doc.go`: each `1` or more. `sed -n 's#^//[ ]\{0,1\}##p' internal/app/doc.go | tr '\n' ' ' | grep -c 'one of two openings'`: `0`.
    - `awk '/^## .find_systems/{f=1;next} /^## /{f=0} f' docs/tools.md | grep -c 'sort_by'` and the same with `grep -c 'sort_value'`: each `1` or more.
    - `grep -c '^## Sort orders of Spansh no search offers$' docs/features.md`: `1`. `grep -c 'Sort orders of Spansh no search offers' docs/features.md`: `2` or more. ``awk '/^## Sort orders of Spansh no search offers$/{f=1;next} /^## /{f=0} f' docs/features.md | grep '^| `find_systems` |' | grep -oE '`(bodies|landmarks|minor_faction_presences|stations|synthesis_recipes|state|thargoid_war_[a-z_]+)`' | sort -u | wc -l``: `12`.
    - `grep -c 'a sort on the control figures' docs/features.md`: `0`. `grep -c 'one of two openings' docs/features.md`: `0`. `awk '/^## Row fields no argument filters on$/{f=1;next} /^## /{f=0} f' docs/features.md | grep -c "The sort's own: "`: `1` or more.
    - `grep -cE '^\| Y17 \| Which systems within 50 ly of Sol are being undermined the most\? \|' docs/acceptance-questions.md`: `1`.
    - `awk '/^## When the game updates/{f=1;next} /^## /{f=0} f' CLAUDE.md | grep -c 'sortable'`: `1` or more.
