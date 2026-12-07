# Cycle 9: New filters on the search tools

**Promote:** yes — the six tools keep every argument and every answer they have; each gains one optional switch, `find_bodies` gains two filters and two row properties, and `find_stations` gains one filter.

## Goal

Four questions from play that the tools cannot answer today become answerable, with no new tool:

1. **Which bodies have this volcanism, or this atmosphere?** `find_bodies` gains a `volcanism` filter and an `atmospheres` filter, and each row shows both.
2. **What is at this station?** `find_stations` gains `station_name`, which finds a station by its name whatever capitals the caller wrote.
3. **What is in this system?** Every search tool gains `reference_system_only`, which keeps a search inside the reference system: its stations, its bodies, its stars, or the system's own row.
4. **Systems with a faction in no state.** `find_systems` already accepts the state `None`. This cycle proves it and says so in the description.

One request is closed without a change: searching a faction's secondary states. Spansh has no filter for them (see the probes file), and the description already says the main state is what is matched.

One wording fault left by cycle 8 is corrected: the `find_stars` description joins the scoopable kinds with "and" where it means "or".

## Design details the owner approves with this plan

Each goes beyond the words of the owner's decision of 2026-12-05 (`docs/decisions.md`, "More features, from a play session") or settles something that decision left open.

1. **A station name is resolved through Spansh's station-name lookup before the search.** Spansh's search filter is exact and case-sensitive, so a name sent as written would find nothing when a capital differs. The cost is one more request for each named search, a reliance on a lookup Spansh does not document, and one known gap: the lookup returns at most 20 names, and it is not proven that a station's exact name is always among them.
2. **`reference_system_only` is on all six tools, `find_systems` included.** There it returns the reference system's own row, which is the way to ask about one system. The owner declined a separate system summary tool; this adds none, and the row is the one `find_systems` already returns.
3. **Each `find_bodies` row always shows the body's volcanism and atmosphere**, not only when they were asked for.
4. **The answer budget rises from 40,000 to 45,000 characters.** The largest possible `find_bodies` answer is 39,713 characters today, and the two new row properties add up to 3,775. It stays under the 50,000 characters at which Claude Code moves a result into a file. It does not stay under Claude Code's other line, a warning above 10,000 tokens, in the worst case the tests build; that was already so at 40,000, and a real full page is about half that size. See "The answer budget" below for why this was chosen over the alternatives.
5. **Four acceptance questions are added**: S4, S5, B4 and Y4, worded as in "Scenarios".
6. **Searching a faction's secondary states is closed as not possible.**

## Read first

- `CLAUDE.md`: the package layout and the import rule.
- `docs/plan.md`, sections 3 to 5 and 7: the architecture, how a search runs, and the test strategy.
- `docs/research/verification/spansh-probes.md`, sections 13 and 14: what was checked live for this cycle. Every Spansh fact this plan states comes from there.
- The code this cycle extends:
  - **The body subtype filter**, the pattern for the two body filters: a name the caller writes freely, resolved against Spansh's list, sent as a group filter and checked on every row. In `internal/search`: `VocabBodySubtype`, `BodyQuery.Subtypes`, `resolveBodyNames`, `verifyBody`. In `internal/spansh`: `fieldSubtype`, `vocabFields`, `bodySearch`, `bodyFilters`, `bodyRow`.
  - **The system lookup**, the pattern for the station-name lookup: a fuzzy lookup whose first result is never taken on trust. In `internal/search`: `Source.FindSystems`, `Service.resolveSystem`. In `internal/spansh`: `Client.FindSystems`, `decodeSystemLookup`, `lookup_test.go`.
  - **The shared arguments**: `originArgs` in `internal/searchtools/common.go`, which all six tools embed, three of them through `stationArgs` in `shared.go`.
  - The four `Verify…` functions in `internal/search/verify.go` and the four request builders in `internal/spansh/spansh.go` (`stationSearch`, `bodySearch`, `systemSearch`, `starSearch`).

## Builds on

Everything merged through cycle 8: the four kinds of search (stations, bodies, systems, stars) and their six tools; `search.Service` and its steps; `Match`; the typed errors; in `spansh` the typed filter builders, the value-list cache and the decoding rules; `scenarios`; `toolkit.Add`; `mcptest`; `spanshtest`.

Use the merged names. Where this plan's name for an existing thing differs from the code, the code is right.

## What changes

| Path | What it is |
|---|---|
| `internal/search` | Two open vocabularies. `BodyQuery` and `Body` gain volcanism and atmosphere. `StationQuery` gains a station name, and `Source` gains the lookup that resolves it. The four query types gain `ReferenceSystemOnly`, and the four verify functions check it by one rule. |
| `internal/spansh` | Two value lists, the station-name lookup, two decoded fields, and five filters: two on the body search, one on the station search, and the reference system's name on each of the four searches. |
| `internal/searchtools` | `originArgs` gains `reference_system_only`. `find_bodies` gains two arguments and two row properties. `find_stations` gains one argument. All six descriptions change; no argument or answer property is removed or renamed. |
| `internal/toolkit` | `ResultBudgetChars` rises to 45,000, and its comment says what the number rests on. |
| `internal/scenarios` | Scenarios S4, S5, B4 and Y4. |
| `internal/app`, `cmd/elite-mcp` | Tests and fixtures. The server instructions do not change. |
| `docs/acceptance-questions.md` | Four rows, word for word as in "Scenarios" below. |
| `README.md` | The lines for `find_stations` and `find_bodies` name the new filters, and one sentence says every search can be kept inside one system. |

No new package and no new import, so the `archtest` table does not change.

## Contracts

Where the code or Spansh's real responses show a name or shape below to be wrong or awkward, change it, and say what changed and why in the pull request description. The next plan depends on nothing this cycle adds except the number of acceptance questions, so nothing here is marked protected. The rules in bold are the decisions; keep them.

### `internal/search`

```go
const (
    VocabVolcanism  OpenVocabulary = "kind of volcanism"
    VocabAtmosphere OpenVocabulary = "kind of atmosphere"
)

type BodyQuery struct {
    // … as today, and:
    Volcanism   []string // a body with any of these; resolved to the source's spelling
    Atmospheres []string // a body with any of these; resolved to the source's spelling
    ReferenceSystemOnly bool
}

type Body struct {
    // … as today, and:
    Volcanism  string // the source's own name; empty when the source has none recorded
    Atmosphere string // the source's own name; empty when the source gives none
}

type StationQuery struct {
    // … as today, and:
    // StationName asks for stations of this name. A caller writes it as it
    // likes; Service replaces it with the source's exact spelling before
    // searching. Empty means any station.
    StationName         string
    ReferenceSystemOnly bool
}

// SystemQuery and StarQuery each gain ReferenceSystemOnly bool as well.
```

`Source` gains one method:

```go
// FindStationNames returns the names of stations like name, best first. The
// lookup may be fuzzy and may give one name twice: an exact match is not
// promised. It returns no names, and no error, when it finds none.
FindStationNames(ctx context.Context, name string) ([]string, error)
```

Behaviour:

- **Volcanism and atmosphere are open vocabularies, like body subtypes.** `Service` resolves each name against the source's list with `Match` before the search; a name the list lacks is an `*UnknownNameError` with the closest names, and no search runs. `Normalize` trims each name, rejects an empty one and drops repeats (`uniqueNames`). Two names that resolve to one are asked for once (`resolveDistinct`).
- `verifyBody`: when volcanism was asked for, the row's `Volcanism` is one of the names asked for, so a row with none recorded is a breach; the same for atmosphere.
- **A station name is resolved before it is searched for.** When `StationName` is not empty, `Service` asks the source for names like it and takes the one `Match` picks among them, which ignores case, spaces and punctuation. The lookup is fuzzy, like the system lookup, so its first result is never taken on trust. No lookup is made when `StationName` is empty. This step comes after the other open names are resolved.
- **No match is an `*UnknownNameError` that reads "station" where others read "commodity", and no search runs.** Its suggestions are the lookup's own names, best first, each once, at most `MaxSuggestions`: the lookup has already ranked them. When the lookup returned none, the error has none.
- **A name the lookup does not offer is never searched for as written.** The search filter is exact and case-sensitive, so an unresolved name would silently find nothing.
- `Normalize` trims `StationName`; an empty or blank name means any station and is not an error.
- `verifyStation`: when a name was asked for, the row's `Name` equals it exactly.
- **`search` is the one place that says what "in the reference system" means**: the system name the source gives for a row equals the query's canonical reference name, exactly. The four verify functions check it through one function, on `Station.SystemName`, `Body.SystemName`, `Star.SystemName` and `SystemInfo.Name`. A row of another system is a `*SourceContractError`.
- `ReferenceSystemOnly` and a distance limit can both be given. Both are sent and both are checked; neither replaces the other.
- **Rows reach a caller only after verification passes**, as today.

### `internal/spansh`

| Purpose | Request |
|---|---|
| Value lists | `GET {base}/api/bodies/field_values/volcanism_type` and `/atmosphere` (both new; simple lists of 22 and 78 values) |
| Station-name lookup | `GET {base}/api/stations/field_values/name?q=<name>` (new) |

| Query field | Spansh filter |
|---|---|
| `BodyQuery.Volcanism` | `"volcanism_type": {"value": [...]}` |
| `BodyQuery.Atmospheres` | `"atmosphere": {"value": [...]}` |
| `StationQuery.StationName` | `"name": {"value": ["<name>"]}` |
| `ReferenceSystemOnly` on a station, body or star search | `"system_name": {"value": ["<reference system>"]}` |
| `ReferenceSystemOnly` on a system search | `"name": {"value": ["<reference system>"]}` |

Every one is the group filter the adapter already has (`anyOf`). A switch that is false writes no filter.

Rules:

- The two body filters follow the subtype filter: each name must be in its list (`resolved`), and `vocabFields` maps the two vocabularies to their lists, so that `Client.Names` answers for both.
- **A value in a list filter is matched exactly, capitals included.** `["sol"]` and `["jameson memorial"]` find nothing. The reference system's name is the canonical one `Service` took from Spansh's own lookup, and the station name is one Spansh's own lookup returned; the adapter writes each as given. These two values have no value list to be checked against, because the lists would hold every system and every station.
- The station-name lookup's answer is `{"min_max": [...], "values": ["Jameson Memorial", …]}`. `values` holds at most 20 names, best first, and can hold one name twice. Only `values` is decoded. A missing or empty `values` is no names, not an error.
- **Station-name lookups are not kept.** Stations are added every day, and a kept miss would hide a new station for the life of the process. System lookups stay kept, as they are today; that is not this cycle's to change.
- Decoding: a body row's `volcanism_type` and `atmosphere` are read as they are. A row with no `volcanism_type` key decodes with an empty `Volcanism`.
- **A distance limit of 0 is not a way to say "this system".** Spansh ignores a `distance` filter whose `max` is 0.

### The tools

**`reference_system_only`, on all six tools.** It is one property of `originArgs`, so it is written once:

| Property | Type | Meaning |
|---|---|---|
| `reference_system_only` | boolean, default false | Only results inside the reference system itself. Every row then has `distance_ly` 0. |

- Its default comes from `search`, as every default does.
- **Each of the six descriptions says what it does with one sentence, written once** beside `originArgs` and used by all six.
- In the empty-answer hint: when the switch is on, the hint suggests setting it to false, and does not suggest raising `max_distance_ly`, which would change nothing.
- On `find_systems` the answer is the reference system's own row. Its description says so, because that is how to ask about one system: its security level, allegiance, population and Powerplay. It also says what that row does not hold: no stations and no bodies, which `find_stations`, `find_bodies` and `find_stars` list with the same switch; and factions only when `faction_states` is given.

**`find_bodies`:**

| Property | Type | Meaning |
|---|---|---|
| `volcanism` | list of strings | Kinds of volcanism; the body must have one of them. Matched against Spansh's names, ignoring case, spaces and punctuation. |
| `atmospheres` | list of strings | Kinds of atmosphere; the body must have one of them. Matched the same way. |

Each row gains `volcanism` (absent when Spansh has none recorded) and `atmosphere` (absent when Spansh gives none), each Spansh's own name.

The description gains, in its own words:

- That a kind of volcanism can come in up to three strengths, each a name of its own, such as `Minor Water Geysers`, `Water Geysers` and `Major Water Geysers`; each one wanted must be named. `No volcanism` is a value too.
- That about half of all bodies have no volcanism recorded, and a volcanism search never finds them.
- That an atmosphere's name can carry a prefix, as `Thin Ammonia` and `Thick Ammonia` do beside `Ammonia`, and that a body that can be landed on has `No atmosphere` or a thin one, whose name starts with `Thin` or `Hot thin`.
- **What the two new filters do to stars, in a sentence of their own after the one that lists what leaves stars out:** any volcanism leaves stars out; an atmosphere leaves stars out unless `No atmosphere` is among those asked for, because that is every star's atmosphere.

The empty-answer hint suggests allowing more kinds of volcanism or leaving it out, saying that many bodies have none recorded, and allowing more atmospheres.

**`find_stations`:**

| Property | Type | Meaning |
|---|---|---|
| `station_name` | string, optional | The station's name, for example Jameson Memorial. Matched against Spansh's station names ignoring case; an unknown name gets the closest names back. |

The property's description promises "ignoring case" and nothing more: the lookup matches whole words, so a name written without its spaces is not found.

The description gains: that `station_name` finds a station by name, for example to see its services; that a fleet carrier is found only with `include_fleet_carriers` true, and a settlement only with `include_settlements` true; and a second example call, a named station with `reference_system_only` true.

The empty-answer hint suggests leaving `station_name` out when one was given. The hints that already exist tell the caller about fleet carriers, settlements and distance.

**`find_systems`:** the description gains one sentence: `None` is a state too, and asking for it finds systems with a faction in no state.

**`find_stars`:** the sentence that lists the kinds a ship can scoop from joins them with "or": "…whose kind is o, b, a, f, g, k or m". Today it says "and". The list still comes from `search.ScoopableStarKinds()`.

### The answer budget

`toolkit.ResultBudgetChars` is the most characters a tool's answer may have; each tool has a test that its largest possible answer fits. It is 40,000 today, and the largest `find_bodies` answer is 39,713 characters (25 rows, every name at 60 characters, as the test builds it). The two new row properties add up to 151 characters a row, 3,775 a page, which makes 43,488.

- **The budget rises to 45,000.** The line it must stay under is 50,000 characters, where Claude Code moves a tool result into a file. The constant's comment states that line, and a test holds the constant under it.
- **Claude Code has a second line, a warning for a result above 10,000 tokens, and the budget does not promise to stay under it.** Both lines are in `docs/research/stack-and-prior-art.md` (the table of limits, and the advice to "stay well under 10,000 tokens to avoid the warning, and under 50,000 characters"). An answer of 40,000 characters of JSON is already about 10,000 tokens or more, so the worst case the tests build could pass that line before this cycle; at 45,000 it can pass it by a little more. No token count was measured. A real full page, with names of real length, is about half the budget and stays under the warning.
- The largest-answer test keeps its method: every string at 60 characters, the two new ones included. Real names are about half that, so a real full page is about half the budget.
- **No cap changes.** `MaxPowers`, `MaxFactions`, `MaxActiveStates` and the other caps in `internal/search/types.go` stay as they are. The comment on the first three says they are "the most that keep a full page inside" the budget; with a larger budget that is no longer exact, so the comment says only that they keep a full page inside it.
- Why not the alternatives. Lowering a cap such as `MaxMaterials` takes away something `find_bodies` accepts today, and saves too little by itself. Showing the two properties only when they were asked for does not help: the largest answer is one that asked for everything. Leaving them off the row would hide which of several strengths or atmospheres a body has.

### Scenarios

The cycle adds these rows to the existing tables of `docs/acceptance-questions.md`, each under its tool's heading, with these words:

| Id | Tool | Question | What it exercises |
|---|---|---|---|
| S4 | `find_stations` | Which stations in Sol have a shipyard? | A search kept inside one system |
| S5 | `find_stations` | What services does Jameson Memorial in Shinrarta Dezhra offer? | A station found by name |
| B4 | `find_bodies` | Which landable bodies within 100 ly of Sol have water geysers and no atmosphere? | Volcanism, in its three strengths; atmosphere |
| Y4 | `find_systems` | What is the security level of Achenar, and which Power controls it? | One system's own row |

Only that table's Id, Question and "What it exercises" columns go in the file, a row in each tool's own table. The table below is for `internal/scenarios`.

| ID | Call | `Check`: every row … | `WantRows` |
|---|---|---|---|
| S4 | `reference_system` `Sol`, `reference_system_only` true, `services` `["shipyard"]` | has `system` `Sol`, `distance_ly` at most 0, and `shipyard` among its `services` | true |
| S5 | `reference_system` `Shinrarta Dezhra`, `station_name` `Jameson Memorial`, `reference_system_only` true | has `name` `Jameson Memorial` and `system` `Shinrarta Dezhra` | true |
| B4 | `reference_system` `Sol`, `max_distance_ly` 100, `landable` true, `volcanism` `["Major Water Geysers", "Water Geysers", "Minor Water Geysers"]`, `atmospheres` `["No atmosphere"]` | is landable, has `distance_ly` at most 100, `atmosphere` `No atmosphere` and `volcanism` one of the three; rows are in order of `distance_ly` | true |
| Y4 | `reference_system` `Achenar`, `reference_system_only` true | has `name` `Achenar` and `distance_ly` at most 0 | true |

On 2026-12-05 these calls matched 17 stations in Sol before the shipyard filter, 1 station, 5,091 bodies and 1 system.

## Rules and traps

- **The rules every tool follows are in the code and its tests.** A tool's schema values, limits and defaults come from `search`; defaults are applied by `Normalize`, never relied on from the SDK; a list in an answer is never `null`; a zero-result page is a normal answer with a hint, not an error.
- **A test name that existed before this cycle proves nothing about it.** Every criterion below names a new test or a new subtest. Give them the names in the table, so that Validation can find their `--- PASS:` lines.
- **Some tests assert a count that this cycle changes on purpose.** Each of the six `TestSchemaComesFromDomain` subtests holds a list of its tool's input properties and fails when the tool has one more. All six gain `reference_system_only`; `find_stations` also gains `station_name`, and `find_bodies` gains `volcanism` and `atmospheres`. Look for others of this kind before the first full test run.
- **Two test fakes implement `search.Source`**: `fakeSource` in `search` and `querySource` in `spansh`. Neither compiles until it has `FindStationNames`. `Searcher` in `searchtools` does not change, so `fakeSearcher` does not.
- **`UnknownNameError.Vocabulary` is an `OpenVocabulary`, and every one today has a whole list behind `Source.Names`.** Station names have none. The adapter's `TestEveryDomainValueIsMapped/OpenVocabulary` counts the vocabularies against `vocabFields`. Decide how the error says "station" without promising a list that does not exist, and say which way in the pull request description.
- **The lookup's answer looks like a simple value list and is not one.** `decodeValueList` treats an empty list as a broken answer. For a station name an empty list is the normal answer "no such station". Give the lookup its own decoding.
- **Every value list the adapter reads needs a recorded file.** `seededClient` loads one for each entry of `listFields`, so `responses/body_field_values/volcanism_type.json` and `atmosphere.json` must be recorded, whole.
- **The fixtures folder of a recorded answer is decided by its request path.** `answerKind` in `internal/spansh/fuzz_test.go` sends every answer under `/api/stations/field_values/` to one folder, the name lookup's answers included, and `TestFuzzSeedsComeFromFixtures` fails for an answer anywhere else. Seed `FuzzDecodeStationNames` from that folder, or teach `answerKind` to tell the lookup apart.
- **No station name that a player chose may be committed.** Players name fleet carriers, and since colonisation they name stations of ordinary types too. Three rules follow.
  - A recorded name lookup is cut to the names its test needs. Its `values` and its `min_max` records hold only `Jameson Memorial` and made-up names that start with `Example`. The real answer for `Jameson Memorial` lists a dozen stations that players named; none of them stays.
  - A recorded station row is a station of Sol or of Shinrarta Dezhra, recorded with fleet carriers and settlements left out. Neither system can be colonised, so their stations carry the game's own names. A test that needs a station elsewhere uses a made-up name that starts with `Example`, as the main set did with `Example Outpost`.
  - A recorded system row has the stations it embeds removed, as the earlier system sets did.
  
  Each manifest says what was cut or replaced, without quoting a name that was removed.
- **The reference system of S5 needs a permit in the game.** That changes nothing here: Spansh serves its data like any other system's.
- **`find_stations`' description test expects one example.** `TestDescriptionRules/find_stations` cuts the description at its one `Example:`. With two examples it must check both, as the tests of the tools that have two already do.
- **`find_bodies`' description test pins the end of a sentence.** `TestBodiesDescriptionSaysWhatLeavesStarsOut` requires the sentence that starts "Stars are bodies too" to end with "leaves stars out." Leave that sentence as it is and say what the two new filters do to stars in a sentence of their own, as the contract above has it.
- **`find_stars`' description test builds the old wording.** `TestDescriptionRules/find_stars` joins the scoopable kinds with " and " to build the sentence it looks for (`internal/searchtools/stars_test.go`). It fails once the description says "or"; change it with the description.
- **Descriptions have a size limit.** `TestDescriptionRules` requires each description to stay under 4,000 characters. `find_bodies` is the longest, at 2,316 before this cycle; say the new things briefly.
- **The scenario checks need one new rule**: a row's field is one of several values (B4's volcanism). `internal/scenarios/check.go` has `fieldIs` for one value only.
- **Existing answers must not change.** The recorded body rows of B1 to B3 carry no `atmosphere` and no `volcanism_type` key, so their golden outputs stay byte for byte as they are. (The star rows of T1 to T3 do carry `atmosphere`, but a star row is decoded by its own type and shows none.) Do not re-record the earlier sets.
- **Two spellings to keep apart**: the tool's argument is `atmospheres` (several may be asked for) and a row's property is `atmosphere` (a body has one). The Spansh filter for volcanism is `volcanism_type`.
- **A live test has three minutes.** `liveTimeout` in `internal/spansh/live_test.go` bounds one call of `liveClient`. `TestLiveSearchAdditions` has thirteen subtests and about 25 calls: call `liveClient` in each subtest, not once for the whole test.
- **Recorded data.** Record each scenario's set as the earlier sets were recorded (see the manifest of `internal/scenarios/testdata/Y3/` or `T1/`), with a manifest that says how. Trim station and system rows as the earlier sets did.
- **Live calls for this cycle total about 45**, one per second.

## Out of scope

- A filter for a faction's secondary states. Spansh has none.
- `station_name` on `find_commodity_markets` or `find_ships_and_modules`, and a list of several station names.
- A switch for "any volcanism". The kinds wanted are named.
- A body's atmosphere composition, pressure or temperature.
- A system summary tool, and a filter by system id.
- Any change to the server instructions, to an existing argument, or to an existing answer property.
- Any change to how long system lookups are kept.

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | `BodyQuery.Normalize` trims volcanism and atmosphere names, drops a repeat, does not change its input, and rejects an empty name of either | `search`: `TestNormalizeBodyVolcanismAndAtmosphere` with subtests `defaults`, `empty_volcanism`, `empty_atmosphere` |
| 2 | `Service.Bodies` resolves volcanism and atmosphere names to the source's spelling, asks once for two names that resolve to one, and stops with an `UnknownNameError` and no search for a name the list lacks | `search`: `TestResolveVolcanismAndAtmosphere` with subtests `resolved`, `merged`, `unknown_volcanism`, `unknown_atmosphere` |
| 3 | `VerifyBodies` accepts rows that hold a value asked for, and rejects, one case each: a volcanism not asked for; a row with no volcanism when one was asked for; an atmosphere not asked for | `search`: `TestVerifyBodiesVolcanismAndAtmosphere` with subtests `accepts`, `other_volcanism`, `no_volcanism`, `other_atmosphere` |
| 4 | A station name is resolved before the search: the same name in other capitals resolves to the source's spelling; a name the lookup gives twice resolves once; a name the lookup does not offer is an `UnknownNameError` whose suggestions are the lookup's names, each once, at most `MaxSuggestions`, and no search runs; a lookup with no names gives the error with no suggestions; a query without a name makes no lookup; a lookup that fails stops the search with its error | `search`: `TestResolveStationName` with subtests `exact`, `other_capitals`, `repeated_name`, `unknown`, `unknown_keeps_at_most_max_suggestions`, `no_names`, `no_name_no_lookup`, `lookup_fails` |
| 5 | `StationQuery.Normalize` trims the station name and reads a blank one as none; `VerifyStations` rejects a row of another name when a name was asked for | `search`: `TestNormalizeStationName`, `TestVerifyStationsChecksName` |
| 6 | With `ReferenceSystemOnly` set, each of the four verify functions accepts rows of the reference system and rejects a row of another system; with it unset, a row of another system is accepted | `search`: `TestReferenceSystemOnly` with subtests `stations`, `bodies`, `systems`, `stars`, each with `accepts`, `rejects_another_system` and `unset_accepts_any` beneath it |
| 7 | `Service.Stations` still runs its steps in order, now with the station-name lookup after the other names and before the search | `search`: `TestServiceStationSearchWithAName` |
| 8 | Each new filter is built in exactly the verified shape, and a false switch or an empty list writes nothing | `spansh`: `TestSearchAdditionFilterBuilders` with one subtest per row of the filter table, and `unset_writes_nothing` |
| 9 | Whole requests match their golden files for: a body search by volcanism and atmosphere; a station search by name; and a search kept inside the reference system, one of each kind | `spansh`: `TestSearchAdditionRequestsMatchGolden` with subtests `bodies_volcanism_and_atmosphere`, `stations_named`, `stations_in_reference_system`, `bodies_in_reference_system`, `systems_in_reference_system`, `stars_in_reference_system` |
| 10 | The two new value lists decode from recorded responses, and `Client.Names` returns each for its vocabulary; a volcanism or atmosphere name that did not come through `Names` is refused before anything is sent | `spansh`: `TestDecodeVolcanismAndAtmosphereLists` with subtests `volcanism`, `atmosphere`, `names_volcanism`, `names_atmosphere`; `TestUnresolvedVolcanismOrAtmosphereIsRefused` |
| 11 | The station-name lookup decodes a recorded answer into its names in order, a repeated name included; an answer with no names is no names and no error; the request is the specified path with the name escaped; two lookups of one name make two requests; an unreachable Spansh is a `SourceUnavailableError` | `spansh`: `TestFindStationNames` with subtests `found`, `repeated_name`, `none`, `request`, `not_kept`, `unreachable` |
| 12 | Recorded body rows decode with their volcanism and atmosphere, and a row with no `volcanism_type` key decodes with none | `spansh`: `TestDecodeBodyVolcanismAndAtmosphere` with subtests `both`, `no_volcanism_recorded` |
| 13 | Through the real decoder and `search.Service`, an answer in which Spansh ignored a new filter produces a `SourceContractError`, one case for each: volcanism, atmosphere, the station name, and the reference system on a station search, on a body search and on a system search, whose filter has another name | `spansh`: `TestIgnoredSearchAdditionIsCaught` with subtests `volcanism`, `atmosphere`, `station_name`, `stations_reference_system_only`, `bodies_reference_system_only`, `systems_reference_system_only` |
| 14 | `reference_system_only` is in every tool's schema as a boolean whose default is the domain's; it reaches each tool's query; each description holds the one shared sentence; and with the switch on, an empty answer's hint suggests turning it off and does not mention `max_distance_ly` | `searchtools`: `TestReferenceSystemOnlyArgument` with one subtest per tool: `find_stations`, `find_commodity_markets`, `find_ships_and_modules`, `find_bodies`, `find_systems`, `find_stars` |
| 15 | `find_bodies` maps `volcanism` and `atmospheres` to the query and shows `volcanism` and `atmosphere` on a row, each absent when empty; an empty answer's hint names both filters; an unknown name of either gets the specified error text; a blank name of either gets error text that names the property, `volcanism` or `atmospheres`, not a Go field | `searchtools`: `TestFindBodiesVolcanismAndAtmosphere` with subtests `query`, `output`, `output_without_values`, `zero_results_hint`, `unknown_name_wording`, `blank_name_wording` |
| 16 | `find_stations` maps `station_name` to the query; an empty answer's hint suggests leaving it out; an unknown station name gets error text that says "station" and lists the closest names | `searchtools`: `TestFindStationsByName` with subtests `query`, `zero_results_hint`, `unknown_name_wording` |
| 17 | The `find_bodies` description says, in a sentence of its own, that any volcanism leaves stars out and that an atmosphere does unless `No atmosphere` is asked for; it says volcanism comes in strengths, that many bodies have none recorded, and which atmospheres a landable body has; and the sentence cycle 8 wrote about the four other filters is unchanged | `searchtools`: the new `TestBodiesDescriptionExplainsVolcanismAndAtmosphere` with subtests `stars`, `strengths`, `none_recorded`, `landable_atmospheres`; `TestBodiesDescriptionSaysWhatLeavesStarsOut` still passes |
| 18 | Every description still meets the rules, each example in it is a call its tool accepts, and `find_stations` has two examples, one of them a named station | `searchtools`: `TestDescriptionRules` with its six subtests; the new `TestFindStationsDescriptionNamesAStation` |
| 19 | `find_systems` passes the state `none` on to the query; its description says `None` is a state; and with `reference_system_only` its description says the row holds no stations or bodies and lists factions only when faction states are asked for. (The first part needs no new code; criterion 28 is its proof against Spansh.) | `searchtools`: `TestFindSystemsAcceptsNone` with subtests `query`, `description`; `TestFindSystemsDescriptionExplainsOneSystem` |
| 20 | The answer budget is 45,000 characters and is under the 50,000 at which a result is moved to a file; the largest possible `find_bodies` answer, with volcanism and atmosphere at 60 characters on every row, fits it | `toolkit`: `TestResultBudgetIsUnderTheFileLine`; `searchtools`: `TestLargestAnswerFitsBudget` with its six subtests, and `TestBodiesLargestAnswerHoldsVolcanismAndAtmosphere`, which fails if the largest answer's rows lack either |
| 21 | Each tool's schema matches its golden file; in the six golden files nothing is removed or renamed (Validation step 9) | `app`: `TestToolSchemasMatchGolden` with its six tool subtests and `tool_list` (both) |
| 22 | Each of S4, S5, B4 and Y4 runs in-process against recorded data, passes its `Check`, and matches its golden output; every earlier scenario still does, with its golden output unchanged | `app`: `TestScenarios` with subtests `S4`, `S5`, `B4`, `Y4`, each (both), beside the eighteen earlier ones; `scenarios`: `TestChecks` with at least one passing and one failing case under each of `TestChecks/S4/`, `/S5/`, `/B4/` and `/Y4/`, `TestAllIsComplete`, `TestEveryScenarioHasASet`; Validation step 10 |
| 23 | All twenty-two questions in `docs/acceptance-questions.md` have a scenario, and the server still offers exactly the six tools that file names | `app`: `TestEveryQuestionHasAScenario`, `TestServerOffersTheSixTools` (both) |
| 24 | End to end against recorded data: an unknown station name is answered with the error text and its suggestions, after one lookup and with no search sent; an empty volcanism or atmosphere name sends no request at all | `app`: `TestUnknownStationNameEndToEnd` (both); `TestBadArgumentsSendNoRequest` with new subtests whose names contain `volcanism` and `atmospheres` |
| 25 | Live: both new lists hold the values the description and scenario B4 name (`No volcanism`, the three water geyser values, `No atmosphere`, `Ammonia`, `Thin Ammonia`, `Thick Ammonia`); a volcanism search and an atmosphere search each pass verification and return at least one row | `spansh`: `TestLiveSearchAdditions` with subtests `volcanism_list`, `atmosphere_list`, `volcanism_search`, `atmosphere_search` |
| 26 | Live: the lookup for `jameson memorial` returns `Jameson Memorial`, and a name of random letters returns no names; a search for that station by name passes verification and returns it | `spansh`: `TestLiveSearchAdditions` with subtests `station_name_lookup`, `station_name_lookup_none`, `station_named` |
| 27 | Live: a search kept inside the reference system passes verification and returns at least one row, and every row's distance is 0 to within 0.001 ly, for each kind | `spansh`: `TestLiveSearchAdditions` with subtests `stations_in_reference_system`, `bodies_in_reference_system`, `systems_in_reference_system`, `stars_in_reference_system` |
| 28 | Live: a system search for the faction state `none` within 25 ly of Sol passes verification and returns at least one row | `spansh`: `TestLiveSearchAdditions` with subtest `faction_state_none` |
| 29 | Live, what the `find_bodies` description claims. A body search for the subtype `M (Red dwarf) Star` within 30 ly of Sol returns: no row with a volcanism filter that holds every value of the live volcanism list; no row with an atmosphere filter that holds every value of the live atmosphere list but `No atmosphere`; and at least one row with the atmosphere filter `No atmosphere`. And a search for landable bodies within 200 ly of Sol, with an atmosphere filter that holds every value of the live list that is not `No atmosphere` and does not start with `Thin` or `Hot thin`, returns no row | `spansh`: `TestLiveBodyFiltersThatLeaveStarsOut` with the new subtests `volcanism`, `atmosphere` and `no_atmosphere_keeps_stars`; `TestLiveSearchAdditions` with subtest `landable_atmospheres` |
| 30 | As a child process with the replay server behind it, the server answers S5: a lookup, then a search by name inside one system | `cmd/elite-mcp`: `TestProcess` with the new subtest `named_station_answers` under both `newest` and `older` |
| 31 | Live, through the built program: S4, S5, B4 and Y4 each return without error, pass their `Check`, and return at least one row | `cmd/elite-mcp`: `TestLiveScenarios` with subtests `S4`, `S5`, `B4`, `Y4`, beside those of earlier cycles |
| 32 | Malformed input to the lookup's decoder never panics | `spansh`: `FuzzDecodeStationNames`, its seeds taken from the fixtures folder that holds the lookup's answers |
| 33 | The `find_stars` description joins the scoopable kinds with "or", and the list is still the one `search` returns | `searchtools`: `TestFindStarsDescriptionJoinsScoopableKindsWithOr` |

Suggested split, as a hint: the `search` changes with their tests; then the `spansh` changes with fixtures and live tests; then the tools and the budget; then the scenarios, the end-to-end tests and the docs.

## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Steps 15 to 17 and 20 use the network. No step changes any shared state: every Spansh call is a read.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A `go test` or `go build` can take minutes on this PC, the default limit is two minutes, and a command that gets moved to the background never reports back.
- `-run` with a pattern that matches no test exits 0. A step that names tests passes only when each named test has its own `--- PASS:` line.
- The live suite is run in three parts (steps 15 to 17) so that no one command comes near ten minutes, which is the limit of the Bash tool and of `go test`.
- Step 21 fails if any `elite-mcp.exe` is running on this PC, whoever started it. The owner keeps Claude Desktop and Claude Code from running the server while this cycle runs.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./...`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network.
5. Run `go test ./internal/search -v`. The output has a `--- PASS:` line for every `search` test named in criteria 1 to 7, including each subtest listed; under `TestReferenceSystemOnly` that is twelve subtests, three beneath each of `stations`, `bodies`, `systems` and `stars`. There is no `--- FAIL` line.
6. Run `go test ./internal/spansh/... -v`. The output has a `--- PASS:` line for every `spansh` test named in criteria 8 to 13, including each subtest listed, and for `TestFuzzSeedsComeFromFixtures` and each of its subtests. Every `TestLive…` test shows `--- SKIP`. There is no `--- FAIL` line.
7. Run `go test ./internal/searchtools ./internal/toolkit -v`. The output has a `--- PASS:` line for every `searchtools` and `toolkit` test named in criteria 14 to 20 and 33, including each subtest listed: six under `TestReferenceSystemOnlyArgument`, six under `TestDescriptionRules`, six under `TestLargestAnswerFitsBudget`. There is no `--- FAIL` line.
8. Run `go test ./internal/app ./internal/scenarios -v`. The output has a `--- PASS:` line, under both `/newest` and `/older`, for `TestScenarios/S4`, `/S5`, `/B4` and `/Y4`, for each of the eighteen earlier scenarios (`S1` to `S3`, `M1` to `M3`, `P1` to `P3`, `B1` to `B3`, `Y1` to `Y3`, `T1` to `T3`), for each of the six tool subtests of `TestToolSchemasMatchGolden` and for `/tool_list`, for `TestServerOffersTheSixTools` and for `TestUnknownStationNameEndToEnd`; and for `TestEveryQuestionHasAScenario`, `TestInstructionsNameEverySearch`, `TestChecks`, `TestAllIsComplete` and `TestEveryScenarioHasASet`. Under `TestChecks` there are at least two `--- PASS:` lines whose name starts `TestChecks/S4/`, two that start `TestChecks/S5/`, two that start `TestChecks/B4/` and two that start `TestChecks/Y4/`. Under `TestBadArgumentsSendNoRequest` there is at least one `--- PASS:` line whose name contains `volcanism` and one whose name contains `atmospheres`. There is no `--- FAIL` line.
9. Run `git diff --name-status origin/feat/searches -- internal/app/testdata/schemas/`. It prints exactly six lines, one for each tool's schema, and each starts with `M`: all six changed, and none is new or deleted. Then run `git diff origin/feat/searches -- internal/app/testdata/schemas/ | grep -c '^+ *"reference_system_only": {'`. It prints `6`: every tool gained the switch. Then run `git diff origin/feat/searches -- internal/app/testdata/schemas/ | grep '^-[^-]' | grep -v '^-  "description": ' | grep -v '^- *}$'`. It prints nothing: the only lines removed from any schema are a tool's own description, which was rewritten, and a closing brace that gained a comma because a property was added after it. No property was removed, renamed or changed. Then run `git diff origin/feat/searches -- internal/app/testdata/schemas/find_bodies.json | grep -c '^+ *"\(volcanism\|atmospheres\|atmosphere\)": {'` and `git diff origin/feat/searches -- internal/app/testdata/schemas/find_stations.json | grep -c '^+ *"station_name": {'`. The first prints `4` (two arguments and two row properties) and the second `1`.
10. Run `git diff --name-status origin/feat/searches -- internal/app/testdata/scenarios/`. It prints exactly four lines, for `S4.json`, `S5.json`, `B4.json` and `Y4.json`, and each starts with `A`: the four are new. No earlier scenario's golden output is in the list: the eighteen earlier answers are unchanged. Then run `ls internal/app/testdata/scenarios/ | wc -l`. It prints `22`.
11. Run `go test ./internal/archtest -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`.
12. Run `go test -cover ./internal/searchtools ./internal/search ./internal/spansh ./internal/upstream ./internal/toolkit`. Each of the five lines reports coverage of 85.0% of statements or more.
13. Run `go test ./internal/spansh -run '^$' -fuzz '^FuzzDecodeStationNames$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`, which shows the fuzz target exists and ran; it ends with `PASS` and reports no failing input. (A pattern that matches no fuzz target also ends with `PASS`, after the warning `no fuzz tests to fuzz`; that is a failure of this step.)
14. Run `go test ./internal/spansh -list '^TestLive'`. Uses no network. Write down every test name it prints. Each one must be named in the `-run` pattern of exactly one of steps 15, 16 and 17. If the list holds a name that none of the three patterns has, add it to step 17's pattern before running it, and say so in the results: no live test may be left out.
15. Run `go test ./internal/spansh -run '^TestLive(SystemLookup|ValueLists|StationSearches|CommodityNames|MarketSearches|ShipAndModuleLists|ShipAndModuleSearches|MalformedRequestIsCaught)$' -v -args -live`. Uses the network: about 55 read-only calls to spansh.co.uk. The output has a `--- PASS:` line for each of the eight tests and each of their subtests, and no `--- SKIP` and no `--- FAIL` line. If Spansh cannot be reached, this step could not run; it has not failed.
16. Run `go test ./internal/spansh -run '^TestLive(BodyLists|BodySearches|SystemLists|SystemSearches|StarLists|EveryStarSubtypeIsMapped|StarSearches|EveryKindFindsStars)$' -v -args -live`. Uses the network: about 60 read-only calls. The output has a `--- PASS:` line for each of the eight tests and each of their subtests, and no `--- SKIP` and no `--- FAIL` line. If Spansh cannot be reached, this step could not run; it has not failed.
17. Run `go test ./internal/spansh -run '^TestLive(SearchAdditions|BodyFiltersThatLeaveStarsOut)$' -v -args -live`. Uses the network: about 30 read-only calls. The output has a `--- PASS:` line for `TestLiveSearchAdditions` and each of its thirteen subtests named in criteria 25 to 29, and for `TestLiveBodyFiltersThatLeaveStarsOut` and each of its subtests, the new `volcanism`, `atmosphere` and `no_atmosphere_keeps_stars` among them. There is no `--- SKIP` and no `--- FAIL` line. If Spansh cannot be reached, this step could not run; it has not failed.
18. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`.
19. Run `go test ./cmd/elite-mcp -run '^TestProcess$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including one `…_answers` subtest for each of the six tools and `named_station_answers`.
20. Run `go test ./cmd/elite-mcp -run '^TestLiveScenarios$' -v -args -live -exe=bin/elite-mcp.exe`. Uses the network: about 90 read-only calls to spansh.co.uk, which takes three to seven minutes. The output has a `--- PASS:` line for all twenty-two scenarios (`S1` to `S5`, `M1` to `M3`, `P1` to `P3`, `B1` to `B4`, `Y1` to `Y4`, `T1` to `T3`) and for `S1_older`, and no `--- SKIP` line. Record in the results the logged time of each call. If Spansh cannot be reached, this step could not run; it has not failed.
21. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only, because on this PC `rm` succeeds even while the program is running. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text.
22. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. Go writes a failing fuzz input there, and none may be left behind.
23. Run `go list -m github.com/modelcontextprotocol/go-sdk`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0`: the pinned version is still the one in use.
24. Run `grep -c "^| \(S[45]\|B4\|Y4\) |" docs/acceptance-questions.md`. It prints `4`. Then run `grep -c "^| [A-Z][0-9] |" docs/acceptance-questions.md`. It prints `22`. Then run `grep -c "station_name" README.md`, `grep -c "volcanism" README.md` and `grep -c "reference_system_only" README.md`. Each prints a number above 0.
25. Run `git diff --name-only --diff-filter=AM origin/feat/searches -- internal/ cmd/ | grep '/responses/'`. It prints the recorded answers this cycle added or changed. Open each one that holds station rows, a station-name lookup or system rows, and list every station name in it: the `name` of each station row, each entry of a lookup's `values`, the `name` of each record in a lookup's `min_max`, and the `name` of any station a system row embeds. Every name on the list must be `Jameson Memorial`, a station whose row gives `Sol` or `Shinrarta Dezhra` as its `system_name`, or a name that starts with `Example`. No name on the list may have the shape of a fleet carrier's callsign, three letters or digits, a hyphen and three more. Any other name fails this step: it may be one a player chose. Write the list in the results. Then run `git status --porcelain -uall | grep '/responses/'`. It prints nothing: `git diff` does not show a file that was never committed, so no recorded answer may be left untracked. Then run `git diff origin/feat/searches -- '*_test.go' | grep -E '^\+.*"[A-Z0-9]{3}-[A-Z0-9]{3}"'`. It prints nothing: no test file gained a fleet carrier's callsign written into its code.
