# Cycle 2: Search domain and Spansh adapter, for station services

**Promote:** no — this cycle adds no tool, so nothing new is reachable from a client; cycle 3 carries it.

## Goal

A station search that works end to end below the MCP layer: a domain package that says what a station-service search is and checks its results, a polite HTTP caller, and a Spansh adapter that turns the domain's query into a Spansh request and Spansh's answer into the domain's result. All three proven against recorded data and against the real Spansh.

This cycle covers searching stations by the services they offer. Commodities, ships and modules extend it in cycles 4 and 5.

## Read first

- `docs/plan.md`, sections 3 to 7. Section 5 is the heart of this cycle: the five steps of a search and the defence against each of Spansh's silent failures.
- `docs/research/verification/data-apis.md`: the "Working Spansh request examples" (numbered 1 to 14) and "Omissions that matter for the plan".
- `docs/research/verification/spansh-probes.md`: value-list shapes, exact strings, how several entries in one filter combine, landing pads, and the system name lookup. Where it disagrees with older research, it wins.
- `docs/research/go-sdk-notes.md`, section "Standard-library points".

`pilotso11/ed-mcp` is a reference only. Copy no code and no fixture from it.

## What changes

| Path | What it is |
|---|---|
| `internal/search` | The search domain. |
| `internal/upstream` | The HTTP JSON caller. |
| `internal/spansh` | The Spansh adapter. Implements `search.Source`. |
| `internal/spansh/spanshtest` | A local replay server for tests. Imported by test files only. |
| `internal/spansh/testdata`, `internal/spansh/spanshtest/testdata` | Recorded responses and golden request bodies. |
| `internal/archtest` | New rows in the table (below). |
| `CLAUDE.md` | The package layout gains the new packages, and a line on how to run the live tests. |

`internal/app` and `cmd/elite-mcp` do not change. Nothing is wired to the server yet.

## Contracts

Later cycles are written against the names and shapes in this section, so keep them where you can. Where the code or Spansh's real responses show one to be wrong or awkward, change it, and say what changed and why in the pull request description. Before each later cycle a reconciler compares that cycle's plan with the merged code and brings the plan into line, so a justified change here does not break the run.

The rules marked `PROTECTED` are different. They are decisions, and no change in this or a later cycle may weaken them.

### `internal/search`: vocabulary

Closed sets are string types. Each has a function returning every value in a fixed order, named `All…()`: `AllStationServices()`, `AllMaterialTraders()`, `AllTechBrokers()`, `AllStationLocations()` and so on. From cycle 3 the tool schemas take their enum lists from these functions, so a set a caller can choose from must have one.

| Type | Values |
|---|---|
| `StationService` | `apex_interstellar`, `bartender`, `black_market`, `frontline_solutions`, `interstellar_factors`, `market`, `material_trader`, `outfitting`, `pioneer_supplies`, `redemption_office`, `refuel`, `repair`, `restock`, `search_and_rescue`, `shipyard`, `technology_broker`, `universal_cartographics`, `vista_genomics` |
| `MaterialTrader` | `raw`, `manufactured`, `encoded` |
| `TechBroker` | `guardian`, `human` |
| `StationLocation` | `any`, `orbital`, `planetary`. `any` is the default. |
| `StationClass` | `station`, `fleet_carrier`, `settlement` |
| `PadSize` | `small`, `medium`, `large`, `unknown`. Used in results only. |
| `StationSort` | `distance`. Cycle 4 adds price sorts. |

### `internal/search`: limits and defaults

Every limit and default has one home, in `search`. No other package states one of these numbers. <!-- PROTECTED -->

One constant each, used by validation here and, from cycle 3, by the tool schemas: `DefaultLimit = 10`, `MaxLimit = 25`.

### `internal/search`: types

```go
type System struct {
    ID      uint64
    Name    string
    X, Y, Z float64
}

type StationQuery struct {
    ReferenceSystem      string
    MaxDistanceLY        float64          // 0 means no limit
    Services             []StationService // a station must offer every one
    MaterialTraders      []MaterialTrader // a station must have one of these kinds
    TechBrokers          []TechBroker     // a station must have one of these kinds
    LargePadOnly         bool
    MaxArrivalLS         float64 // 0 means no limit
    Location             StationLocation // empty means any
    IncludeFleetCarriers bool    // default false
    IncludeSettlements   bool    // default false
    Sort                 StationSort
    Limit, Page          int // Page is 0-based
}

type Station struct {
    MarketID       uint64
    Name           string
    Type           string // the source's own type name, for display
    Class          StationClass
    SystemName     string
    DistanceLY     float64
    ArrivalLS      float64
    Planetary      bool
    LargestPad     PadSize
    Services       []StationService // the ones the domain knows; others are dropped
    MaterialTrader MaterialTrader   // empty when the station has none
    TechBroker     TechBroker       // empty when the station has none
    UpdatedAt      time.Time
}

type StationPage struct {
    Reference     System
    Stations      []Station
    Total         int
    TotalIsCapped bool // the source stopped counting; Total is a lower bound
    Page, Limit   int
}
```

### `internal/search`: behaviour

```go
type Source interface {
    FindSystems(ctx context.Context, name string) ([]System, error)
    Stations(ctx context.Context, q StationQuery) (StationPage, error)
}

func NewService(src Source, now func() time.Time) *Service

func (s *Service) Stations(ctx context.Context, q StationQuery) (StationPage, error)

// Normalize applies defaults and rejects invalid input.
func (q StationQuery) Normalize() (StationQuery, error)

// VerifyStations reports whether every row satisfies the query and the rows
// are in the requested order.
func VerifyStations(q StationQuery, p StationPage) error

// Match finds given among candidates, ignoring case, spaces and punctuation.
// When there is no match it returns the closest candidates.
func Match(given string, candidates []string) (match string, ok bool, suggestions []string)
```

`Service.Stations` runs the steps of `docs/plan.md` section 5.1 in order: normalise; resolve the reference system; run the search through the source with the canonical system name in the query; verify. (Step 3, open names, arrives in cycle 4.)

Rows reach a caller only after verification passes. A page that fails verification returns an error and no rows. <!-- PROTECTED -->

Resolving a system: call `FindSystems`, then look for a result whose name equals the given name, ignoring case and surrounding spaces. Spansh's lookup is fuzzy and returns a near match for a misspelt name, so the first result is never taken on trust. No exact match is an `UnknownSystemError` carrying the names that came back.

Typed errors, each carrying data and no prose for the model:

| Error | Carries | Meaning |
|---|---|---|
| `*InvalidQueryError` | field, problem | The query itself is wrong: a negative distance, a limit above `MaxLimit`, a value outside a closed set. |
| `*UnknownSystemError` | the name given, candidate names | Step 2 found no exact match. |
| `*SourceUnavailableError` | source name, whether to retry later, cause | Network failure, timeout, 5xx, 429, response too large. |
| `*SourceContractError` | source name, detail | The source broke an assumption: a row does not satisfy the query, rows are out of order, a mapped value is missing from the source's own list, a response does not decode, the source rejected a request we built. |

### `internal/upstream`

```go
type Options struct {
    UserAgent    string
    Timeout      time.Duration // per attempt; default 15 s
    MinInterval  time.Duration // between request starts; default 1 s
    MaxBodyBytes int64         // default 16 MiB
    HTTPClient   *http.Client  // nil means a new one
    Clock        Clock         // nil means the real clock
}

// Clock is how the client reads the time and waits. A test passes one that
// does not wait.
type Clock interface {
    Now() time.Time
    Sleep(ctx context.Context, d time.Duration) error
}

func New(opts Options) *Client

func (c *Client) GetJSON(ctx context.Context, url string, out any) error
func (c *Client) PostJSON(ctx context.Context, url string, body, out any) error
```

- Every request carries the User-Agent and nothing that identifies the user or the PC.
- Request starts are at least `MinInterval` apart, across all callers. A caller waiting its turn stops waiting when its context ends.
- An attempt gets `Timeout` or the time left on the context, whichever is smaller.
- One retry, 2 seconds later, after a network error or a 5xx, and only when the context has time for it. A 429 and every other 4xx are not retried.
- A response larger than `MaxBodyBytes` is an error that says so, not a decode error.
- Errors are typed so the caller can tell: unreachable or timed out; an HTTP status (with the code); too large; not JSON.
- Every wait (pacing and the retry delay) goes through the `Clock`, so no test waits real seconds. Cycle 3 passes a test's clock through `app` for the same reason: without it each in-process tool call would wait several real seconds on pacing.

### `internal/spansh`

```go
func New(http *upstream.Client, baseURL string) *Client // implements search.Source
```

Requests it makes:

| Purpose | Request |
|---|---|
| System lookup | `GET {base}/api/search/systems?q=<name>` |
| Value list | `GET {base}/api/stations/field_values/<field>` for `type`, `services`, `material_trader`, `technology_broker` |
| Station search | `POST {base}/api/stations/search` |

How a `StationQuery` becomes filters. This table is the only place these shapes are decided; each is built by a typed builder for its field kind.

| Query field | Spansh filter |
|---|---|
| `MaxDistanceLY` above 0 | `"distance": {"min": 0, "max": N}` |
| each of `Services` | its own entry in the list: `"services": [{"name": {"value": ["<string>"]}}, …]`. One entry per service means all are required. |
| `MaterialTraders` | `"material_trader": {"value": [...]}` |
| `TechBrokers` | `"technology_broker": {"value": [...]}` |
| `LargePadOnly` | `"has_large_pad": {"value": true}` |
| `MaxArrivalLS` above 0 | `"distance_to_arrival": {"comparison": "<=>", "value": [0, N]}` |
| `Location` `orbital` or `planetary` | `"is_planetary": {"value": false}` or `{"value": true}`. `any` writes no filter. |
| always | `"type": {"value": [...]}`: every value in Spansh's current `type` list, minus `Drake-Class Carrier` unless `IncludeFleetCarriers`, minus `Settlement` unless `IncludeSettlements` |
| `Sort` distance | `"sort": [{"distance": {"direction": "asc"}}]` |
| `Limit`, `Page`, reference | `"size"`, `"page"`, `"reference_system"` |

Value mappings, owned here:

| Domain | Spansh string |
|---|---|
| `StationService` | `Apex Interstellar`, `Bartender`, `Black Market`, `Frontline Solutions`, `Interstellar Factors Contact`, `Market`, `Material Trader`, `Outfitting`, `Pioneer Supplies`, `Redemption Office`, `Refuel`, `Repair`, `Restock`, `Search and Rescue`, `Shipyard`, `Technology Broker`, `Universal Cartographics`, `Vista Genomics` (in the order of the domain values above) |
| `MaterialTrader` | `Raw`, `Manufactured`, `Encoded` |
| `TechBroker` | `Guardian`, `Human` |
| `StationClass` | `Drake-Class Carrier` is `fleet_carrier`; `Settlement` is `settlement` (the Odyssey settlements); every other type is `station`. Spansh's list also holds `Surface Settlement`: four old records in the whole galaxy, which fall under `station` like any other type and need no rule (probes file, section 10). |

Rules:

- **No value is written into a request unless Spansh's own list for that field contains it.** <!-- PROTECTED -->
- The lists are fetched on first use and kept in memory for the life of the process. A failed fetch is not kept. A mapped string missing from its list is a `SourceContractError`, and no search request is sent.
- **A filter can only be built by the typed builder for its field kind, and a number range always carries its comparison.** <!-- PROTECTED -->
- **Largest pad** of a row: `large` when `has_large_pad` is true; otherwise `medium` when `medium_pads` is above 0; otherwise `small` when `small_pads` is above 0; otherwise `unknown`.
- **Ids** decode into `uint64` fields. No response is ever decoded into `any` or a map.
- **An empty result** may arrive as `"results": []` or with no `results` key. Both are an empty page.
- **`count` of 10000 or more** sets `TotalIsCapped`.
- **A 400 from a search** is a `SourceContractError`: the reference system was already resolved, so the request we built was refused.
- Response types declare only the fields this cycle uses. Unknown fields are ignored.

### `internal/spansh/spanshtest`

A replay server on `net/http/httptest`. It is the one helper that stands in for Spansh at every test level, in this cycle and in every later one.

- It serves recorded responses by request path and body, from a set of files it is given as an `fs.FS`, and fails the test when a request body differs from its golden file.
- Before comparing, it replaces every timestamp value in the request with a placeholder, so a request built on today's date matches a golden recorded on another day.
- Each set of recorded files states when it was recorded. The server has two modes. **As recorded** serves the files unchanged, for tests that run on a fixed clock set to the recording time. **Re-based** moves every timestamp value in every response forward by the time passed since the recording, for tests that run on the real clock: the child-process tests from cycle 3 on cannot be given a clock. Without it, a test that checks how fresh a row is passes on the day of recording and fails a few days later.
- A test can ask for a set to be served as if it had been recorded a given time earlier: every response timestamp and the recording time move back together. Cycles 4 and 5 use it to prove that a real-clock test does not depend on the age of its fixtures.
- It counts the requests it has received, and a test can ask for that count.
- A response it serves may carry an HTTP status other than 200, with or without a body. This covers a recorded 400 from a search, and made-up 429 and 5xx answers for paths Spansh has never been seen to fail on.
- A path, or a path and body, can be given an ordered series of answers, served one per request in order. Examples: a 5xx and then another 5xx, for a retry that also fails; a 5xx and then the recorded list, to show that a failed fetch is not cached and a later call recovers.
- It is the only source of HTTP answers for the test files of `spansh`, `app` and `cmd/elite-mcp`. The merged `archtest` gives test files no `net/http` beyond their package's own row, and none of those rows allows it, so those tests cannot use `net/http/httptest` or build their own client or transport. Every answer they need, every error status included, comes from this helper. Do not widen an `archtest` row, or its test-file allowance, to get around this, and do not write a second Spansh stand-in.

### `internal/archtest` table, new rows

| Package | Project imports | Third-party | `net/http` |
|---|---|---|---|
| `internal/search` | none | none | no |
| `internal/upstream` | none | none | yes |
| `internal/spansh` | `search`, `upstream` | none | no |
| `internal/spansh/spanshtest` | none | none | yes |

`internal/spansh/spanshtest` may be imported from test files only. Test files of `internal/spansh` get no `net/http` either: the test-file allowance adds only the project and third-party imports `archtest` already grants.

## Rules and traps

- **Spansh ignores what it does not understand.** A filter with the wrong shape returns the unfiltered list with HTTP 200. Never judge a request by its status code. `VerifyStations` exists for this.
- **Each verification rule ships with a recorded real response that it passes.** A rule that rejects correct data is worse than no rule. Compare distances with a small tolerance.
- **`medium_pads` is not used as a filter.** The probes file explains why.
- **The pacing gate reserves its slot under its lock and waits outside it.**
- **No goroutines** (enforced by `archtest`).
- **Nothing is kept under a `testdata/fuzz` folder.** Go writes a failing fuzz input there. Seeds come from the recorded fixtures, so those folders stay empty, and Validation checks that they do.
- **Fixtures.** Record each response once from the real API, then trim it by hand to at most three records, keeping a few fields this code does not use so that unknown fields are exercised. Fixtures hold public game data only. A fleet carrier's name is chosen by a player: give any carrier record in a fixture a made-up name and callsign.
- **Live calls** use the User-Agent `elite-mcp/dev`, stay at least 1 second apart, use a page size of 5 or less, and total no more than 30 for the whole live suite.
- **If Spansh behaves differently from the two verification files, stop.** Do not change a filter shape, a verification rule or a golden file to make a live test pass, and do not adapt the code to the new behaviour. Report the cycle as blocked with what was sent and what came back. The owner decides. <!-- PROTECTED -->
- **No test, verification rule or Validation step is weakened to get a pass.** <!-- PROTECTED -->

## Out of scope

- Any MCP tool, and any change to `app` or `cmd` (cycle 3).
- Commodity, ship, module, body and system searches (cycles 4 to 7).
- Open-name resolution and `Source.Names` (cycle 4).
- Caching search results. Only value lists and system lookups are kept.
- A second data source.

## Acceptance criteria

| # | Criterion | Tests |
|---|---|---|
| 1 | Every closed set lists its values in a fixed order, and every value has a Spansh mapping | `search`: `TestClosedSetsAreStable`; `spansh`: `TestEveryDomainValueIsMapped`. Each has one subtest per set, named after the type (`TestClosedSetsAreStable/StationService` and so on), so that a later cycle which adds a set can show its own subtest passing |
| 2 | `Normalize` applies the defaults and rejects each kind of invalid input | `search`: `TestNormalizeDefaults`, `TestNormalizeRejects` |
| 3 | A system resolves only on an exact name, ignoring case; a near match alone is an `UnknownSystemError` with the candidates | `search`: `TestResolveExactMatch`, `TestResolveRejectsNearMatch`, `TestResolveUnknown` |
| 4 | `VerifyStations` accepts a correct page and rejects, one case each: a row beyond the distance, a row missing a required service, a row of an excluded class, a row with the wrong trader or broker kind, a row without a large pad when one was required, a row beyond the arrival limit, a planetary row when `orbital` was asked, an orbital row when `planetary` was asked, rows out of order, more rows than the limit | `search`: `TestVerifyStationsAccepts`, `TestVerifyStationsRejects` with one subtest per case |
| 5 | `Service.Stations` runs the steps in order, sends the canonical system name to the source, and returns no rows when verification fails | `search`: `TestServiceStationsSteps`, `TestServiceStationsReturnsNothingOnContractError` |
| 6 | `Match` ignores case, spaces and punctuation, and offers the closest candidates otherwise | `search`: `TestMatch` |
| 7 | Requests are paced, with a waiting caller released when its context ends | `upstream`: `TestPacing`, `TestPacingHonoursContext`, `TestPacingUnderConcurrentCallers` |
| 8 | One retry after a network error or a 5xx; none after a 429 or another 4xx; none when the context has too little time | `upstream`: `TestRetry` with one subtest per case |
| 9 | The attempt timeout is the smaller of the option and the time left; an oversized response is reported as too large; the User-Agent is sent | `upstream`: `TestAttemptTimeout`, `TestResponseTooLarge`, `TestUserAgent` |
| 10 | Each kind of filter is built in exactly the verified shape, and a range always carries its comparison | `spansh`: `TestFilterBuilders` with one subtest per row of the filter table |
| 11 | Whole requests match their golden files, for: a raw material trader with a large pad within 5000 ls and 200 ly; a Guardian technology broker within 200 ly; Interstellar Factors within 15 ly; two services at once; not planetary with an arrival limit; page 1; fleet carriers included | `spansh`: `TestStationRequestsMatchGolden` with one subtest per case |
| 12 | Recorded responses decode into the domain's types, including: a missing `results` key, an empty `results` list, a capped count, a row with no pad counts. An id above 2^53 decodes without loss; real station ids are smaller, so this one case uses a recorded response with one id edited by hand, and the fixture says so | `spansh`: `TestDecodeStations` with one subtest per case |
| 13 | A value list that lacks a mapped string stops the search before any search request is sent | `spansh`: `TestMissingMappedValueStopsSearch` |
| 14 | Value lists and system lookups are fetched once and reused; a failed fetch is retried next time; concurrent callers are safe | `spansh`: `TestLookupCache` |
| 15 | Through the real decoder and `search.Service`, a recorded response in which Spansh ignored a filter produces a `SourceContractError`, and so does a recorded unordered response | `spansh`: `TestIgnoredFilterIsCaught`, `TestUnorderedResultIsCaught` |
| 16 | A 400 from a search is a `SourceContractError`; a 5xx after its retry and a 429 are `SourceUnavailableError` | `spansh`: `TestSearchErrors` |
| 17 | The replay helper fails a test on an unexpected request body, and ignores timestamp values when comparing. In its re-based mode, with the recording time set a year back, a timestamp that was two hours before the recording time is served as two hours before now; in its as-recorded mode the same file is served unchanged; a set served as if recorded a year earlier gives, in re-based mode, the same times as the set itself. It serves a non-200 status it was given, and serves a series of answers for one path in order | `spanshtest`: `TestReplayRejectsUnexpectedBody`, `TestReplayIgnoresTimestampValues`, `TestReplayRebasesResponseTimes`, `TestReplayServesAsRecorded`, `TestReplayAsIfRecordedEarlier`, `TestReplayServesStatusAndSequence` |
| 18 | Malformed input never panics. Each decoder's fuzz target takes its seeds from every recorded response of its kind in the fixtures folder, by listing the folder, so a fixture added in a later cycle becomes a seed with no code change | `spansh`: `FuzzDecodeStations`, `FuzzDecodeValueList`, `TestFuzzSeedsComeFromFixtures`; `search`: `FuzzMatch` |
| 19 | Live: the five systems `Sol`, `Shinrarta Dezhra`, `Deciat`, `Lave` and `Achenar` each resolve; a misspelt name does not | `spansh`: `TestLiveSystemLookup` |
| 20 | Live: every mapped service, trader and broker string, and both excluded type strings, are in Spansh's lists | `spansh`: `TestLiveValueLists` |
| 21 | Live: each search of criterion 11 runs through `search.Service`, passes verification, and returns at least one row | `spansh`: `TestLiveStationSearches` with one subtest per case |
| 22 | Live: a deliberately malformed request, sent raw, is either refused by Spansh or caught by verification | `spansh`: `TestLiveMalformedRequestIsCaught` |
| 23 | The import rules hold with the new packages | `archtest`: `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` |

Live tests run only when the test flag `-live` is given. Without it they report as skipped.

Suggested split, as a hint: `search` first (pure; needs care, because every later cycle builds on it), then `upstream` (self-contained), then `spansh` with `spanshtest` and the fixtures (the largest part; needs the strongest model).


## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Only step 13 uses the network. No step changes any shared state: every Spansh call is a read.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A `go test` or `go build` can take minutes on this PC, the default limit is two minutes, and a command that gets moved to the background never reports back.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./...`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network: the live tests are skipped without their flag.
5. Run `go test ./internal/search -v`. The output has a `--- PASS:` line for every `search` test named in criteria 1 to 6, including every subtest of `TestVerifyStationsRejects` listed in criterion 4. There is no `--- FAIL` line.
6. Run `go test ./internal/upstream -v`. The output has a `--- PASS:` line for every `upstream` test named in criteria 7 to 9, and the time on the package's `ok` line is under 20 seconds, which shows no test waits on a real clock.
7. Run `go test ./internal/spansh/... -v`. The output has a `--- PASS:` line for every `spansh` and `spanshtest` test named in criteria 1 and 10 to 18, including each subtest listed. Every `TestLive…` test shows `--- SKIP`.
8. Run `go test ./internal/archtest -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`.
9. Run `go test -cover ./internal/search ./internal/upstream ./internal/spansh`. Each of the three lines reports coverage of 85.0% of statements or more.
10. Run `go test ./internal/spansh -run '^$' -fuzz '^FuzzDecodeStations$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`, which shows the fuzz target exists and ran; it ends with `PASS` and reports no failing input. (A pattern that matches no fuzz target also ends with `PASS`, after the warning `no fuzz tests to fuzz`; that is a failure of this step.)
11. Run `go test ./internal/spansh -run '^$' -fuzz '^FuzzDecodeValueList$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`, which shows the fuzz target exists and ran; it ends with `PASS` and reports no failing input. (A pattern that matches no fuzz target also ends with `PASS`, after the warning `no fuzz tests to fuzz`; that is a failure of this step.)
12. Run `go test ./internal/search -run '^$' -fuzz '^FuzzMatch$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`, which shows the fuzz target exists and ran; it ends with `PASS` and reports no failing input. (A pattern that matches no fuzz target also ends with `PASS`, after the warning `no fuzz tests to fuzz`; that is a failure of this step.)
13. Run `go test ./internal/spansh -run '^TestLive' -v -args -live`. Uses the network: about 30 read-only calls to spansh.co.uk, which can take two minutes. The output has a `--- PASS:` line for `TestLiveSystemLookup`, `TestLiveValueLists`, `TestLiveMalformedRequestIsCaught`, and each subtest of `TestLiveStationSearches`. There is no `--- SKIP` line. If Spansh cannot be reached, this step could not run; it has not failed.
14. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`.
15. Run `go test ./cmd/elite-mcp -run '^TestProcess$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for each subtest under both `TestProcess/newest` and `TestProcess/older`.
16. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only, because on this PC `rm` succeeds even while the program is running. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text. No copy of the server is installed on this PC during this run, so any match is a leak.
17. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. Go writes a failing fuzz input there, and none may be left behind.
18. Run `go list -m github.com/modelcontextprotocol/go-sdk`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0`: the pinned version is still the one in use.
