# Cycle 4: Commodity markets, `find_commodity_markets`

**Promote:** yes — a second complete tool; the first one is unchanged.

## Goal

The server answers "where can I buy this commodity cheapest?" and "where can I sell it for the most?", near a named system, using only market data that is recent.

This cycle adds the first open vocabulary (commodity names, which the server matches against Spansh's own list) and the first freshness filter.

## Read first

- `docs/plan.md`, sections 4, 5 (especially 5.1 step 3 and 5.3) and 7.
- `docs/acceptance-questions.md`: questions M1 to M3.
- `docs/research/verification/data-apis.md`: working examples 6 and 7 (buying Tritium, selling Gold), claims 9 and 12, and omission 5 on stale data.
- `docs/research/verification/spansh-probes.md`: the `market` value list, the spellings section, and "Several entries in one filter".
- The plan file `03-find-stations-tool.md`: this tool follows the pattern set there, and its "Rules and traps" apply here unchanged. It is in the folder `<project folder>/plans/`, which is outside the worktree. The plan you were given may be a copy placed in the worktree; the other plan files are not copied with it.

## Builds on

From cycle 2: `search.StationQuery`, `search.Station`, `search.Service`, `search.Source`, `search.Match`, `Normalize`, `VerifyStations`, the typed errors, and in `spansh` the filter builders, the value-list cache and the request and response types.
From cycle 3: `searchtools.Register`, the `Searcher` interface, the shared tool rules, the error wording, `scenarios`, and the test layout in `app` and `cmd/elite-mcp`.

If the merged code names any of these differently, use the merged names.

## What changes

| Path | What it is |
|---|---|
| `internal/search` | The market part of a station query, the buy and sell sides, the price sort, the freshness window, open-name resolution, one new error. |
| `internal/spansh` | The market filter, the price sorts, the freshness filter, the commodity name list, the market part of a row. |
| `internal/searchtools` | The tool `find_commodity_markets`. |
| `internal/scenarios` | Scenarios M1 to M3. |
| `internal/app`, `cmd/elite-mcp` | Tests and fixtures only. |

No new package, so the `archtest` table does not change.

## Contracts

Later cycles are written against the names and shapes in this section, so keep them where you can. Where the code or Spansh's real responses show one to be wrong or awkward, change it, and say what changed and why in the pull request description; the reconciler brings later plans into line. The rules marked `PROTECTED` are decisions, and no change in this or a later cycle may weaken them.

### `internal/search`

```go
type OpenVocabulary string // this cycle: VocabCommodity

// Source gains one method.
Names(ctx context.Context, v OpenVocabulary) ([]string, error)

type TradeSide string // "buy" or "sell"; AllTradeSides()

type MarketFilter struct {
    Commodity   string    // as the caller wrote it
    Side        TradeSide // buy: the station sells it to the player. sell: the station buys it.
    MinQuantity int       // least supply when buying, least demand when selling
}

type MarketOffer struct {
    Commodity string
    BuyPrice  int // what the player pays per unit
    SellPrice int // what the player is paid per unit
    Supply    int
    Demand    int
}
```

`StationQuery` gains `Market *MarketFilter`, `MaxAgeDays int`, and a freshness window (two times, from and to) that only the service sets. `StationSort` gains `price`. `Station` gains `Market *MarketOffer`, holding the asked commodity only, and `MarketUpdatedAt time.Time`.

Limits and defaults, each one constant in `search`: the default age limit for market data is 3 days; the greatest age limit is 365 days; the default minimum quantity is 1.

Behaviour:

- **A query with a market part always has a freshness window.** There is no way to ask for market data of any age. <!-- PROTECTED -->
- `Normalize` on a query with a market part: applies the default age limit and minimum quantity; makes `price` the default sort; rejects an age limit outside 1 to 365, a minimum quantity below 1, an empty commodity, and a side outside the closed set.
- `Service.Stations` sets the freshness window from its clock: from now minus the age limit, to now plus one day. The adapter never reads a clock.
- **A search never runs with a name the source does not list.** <!-- PROTECTED -->
- Step 3, open names, is how that is kept. It now runs between resolving the system and searching: the service fetches the source's commodity names, finds the caller's text among them with `Match`, and puts the source's exact spelling in the query. No match is an `*UnknownNameError` carrying the vocabulary, the text given and the closest names.
- `Match` must prefer an exact name over a longer one that contains it: `Platinum` is `Platinum`, not `Platinum Alloy`.
- `price` sort means cheapest first when buying and best-paying first when selling.
- `VerifyStations` gains, for a query with a market part: every row has an offer for the commodity; its supply (buying) or demand (selling) is at least the minimum; its market data lies inside the freshness window; rows are in price order when the sort is `price`.

### `internal/spansh`

| Query | Spansh |
|---|---|
| Market, buying | `"market": [{"name": "<exact name>", "supply": {"comparison": "<=>", "value": [<min>, 999999999]}}]` |
| Market, selling | the same with `"demand"` in place of `"supply"` |
| Freshness window | `"market_updated_at": {"comparison": "<=>", "value": ["<from>", "<to>"]}`, each time in UTC as `2006-01-02T15:04:05Z` |
| Sort by price, buying | `"sort": [{"market_buy_price": [{"name": "<exact name>", "direction": "asc"}]}]` |
| Sort by price, selling | `"sort": [{"market_sell_price": [{"name": "<exact name>", "direction": "desc"}]}]` |
| Commodity names | `GET {base}/api/stations/field_values/market`; the names are the list under `values`. The response is about 220 KB. It is fetched once and kept like the other value lists. |

A row's offer is the entry of its `market` list whose `commodity` equals the exact name, with `buy_price`, `sell_price`, `supply` and `demand`. The row's market time is `market_updated_at`.

The range builder from cycle 2 builds the supply, demand and time ranges. No new way of building a range is added.

### The tool `find_commodity_markets`

Input properties:

| Property | Type | Meaning |
|---|---|---|
| `reference_system` | string, required | |
| `commodity` | string, required | Free text. The server matches it against Spansh's names, ignoring case, spaces and punctuation. |
| `intent` | `buy` or `sell`, required | Whether the player wants to buy the commodity or sell it. |
| `min_quantity` | integer from 1; default from `search` | Least stock when buying, least demand when selling. |
| `max_age_days` | integer from 1 to the limit in `search`; default from `search` | How old the market data may be. |
| `sort_by` | `price` or `distance`; default `price` | |
| `max_distance_ly`, `large_pad_only`, `max_arrival_ls`, `location`, `include_fleet_carriers`, `include_settlements`, `limit`, `page` | as in `find_stations` | They mean the same and are built by the same code. |

Output: the same envelope as `find_stations` (`reference_system`, `total`, `total_is_capped`, `page`, `next_page`, `hint`, `data_source`), plus `commodity` (Spansh's exact name) and `intent`, and the rows under `stations`.

Each row: `name`, `system`, `type`, `kind`, `distance_ly`, `arrival_ls`, `largest_pad`, `planetary`, `price_cr` (what the player pays per unit when buying, or is paid when selling), `quantity` (supply when buying, demand when selling), `market_updated_at` and `market_age_hours`.

The description also says: fleet carriers and settlements are left out unless asked for, and carrier prices and stock change quickly; market data older than the age limit is never shown; and what `price_cr` and `quantity` mean for each intent.

Error wording, one new row: `*search.UnknownNameError` tells the model that no commodity has that name and lists the closest names.

### `internal/scenarios`

| ID | Call | `Check`: every row … | `WantRows` |
|---|---|---|---|
| M1 | `reference_system` `Sol`, `commodity` `Tritium`, `intent` `buy`, `min_quantity` 1000, `max_distance_ly` 50 | has `quantity` at least 1000, `distance_ly` at most 50, `market_age_hours` at most 72, `kind` `station`; rows are in rising order of `price_cr`; the result's `commodity` is `Tritium` | true |
| M2 | `reference_system` `Sol`, `commodity` `Platinum`, `intent` `sell`, `min_quantity` 500, `max_distance_ly` 100, `large_pad_only` true | has `quantity` at least 500, `distance_ly` at most 100, `largest_pad` `large`; rows are in falling order of `price_cr`; the result's `commodity` is `Platinum` | true |
| M3 | `reference_system` `Lave`, `commodity` `Agronomic Treatment`, `intent` `buy`, `min_quantity` 200, `max_age_days` 1, `sort_by` `distance` | has `quantity` at least 200 and `market_age_hours` at most 24; rows are in order of `distance_ly` | false |

## Rules and traps

- Everything under "Rules and traps" in the plan file `03-find-stations-tool.md` applies. It is in the folder `<project folder>/plans/`, which is outside the worktree. The plan you were given may be a copy placed in the worktree; the other plan files are not copied with it.
- **A market filter without a freshness filter returns years-old prices as its top results.** The research found a 2020 fleet carrier price heading a 2026 search.
- **Supply or demand of zero.** Spansh lists a commodity at a station even when the station has none to sell. The minimum quantity of 1 is what keeps those rows out; do not allow 0.
- **Prices of zero.** A market entry can have a price of 0 on a side the station does not trade: a station that only buys Platinum lists it with a buy price of 0. On the asked side this was not seen: of 780 fresh Tritium offers with a supply of 1 or more, sorted cheapest first, none had a buy price of 0 (probes file, section 10). So there is no rule for it. Do not add a price rule to verification: it would reject a whole page over one odd row. If recorded or live data shows an offer with a price of 0 on the asked side, say so in the pull request description and leave the behaviour as it is; the owner decides after the run.
- **Odyssey settlements have markets.** Spansh's type `Settlement` covers them, and two of the eight cheapest Tritium offers in the probe were settlements with a supply of 12 and 1. They are left out unless `include_settlements` is true, as in `find_stations`.
- **This is the first tool whose answer depends on today's date.** The in-process tests run on a fixed time set to the recording time of their fixtures. The child-process test runs on the real clock, so it must use the replay server's re-based mode (cycle 2); with files served as recorded it would pass today and fail within three days, once the recorded rows fall outside the freshness window. It asks the replay server to serve the files as if recorded a year earlier, which makes a missing re-base fail on the first run instead of days later. Keep every recorded row that a test expects to pass at least an hour inside its window, so the seconds a test takes cannot push it out.
- **Live calls for this cycle total about 30** across the contract tests and the scenarios, one per second.

## Out of scope

- Searching for two commodities at one station. Spansh supports it (the probes file shows two entries mean both), and it can be added later.
- Trade routes and profit calculation.
- Any change to `find_stations`, its schema or its golden files. If the shared code needs a change that alters them, stop and say so in the pull request description.

## Acceptance criteria

Tests marked (both) have `newest` and `older` subtests.

| # | Criterion | Tests |
|---|---|---|
| 1 | `Normalize` applies the market defaults and rejects each kind of invalid market input | `search`: `TestNormalizeMarketDefaults`, `TestNormalizeMarketRejects` |
| 2 | A query with a market part cannot be built without a freshness window, and the window comes from the service's clock | `search`: `TestMarketQueryAlwaysHasFreshnessWindow`, `TestFreshnessWindowFromClock` |
| 3 | A commodity resolves to the source's exact spelling, ignoring case, spaces and punctuation; an exact name wins over a longer one containing it; an unknown name is an `UnknownNameError` with suggestions, and no search is made | `search`: `TestResolveCommodity`, `TestExactNameBeatsLongerName`, `TestUnknownCommodityStopsSearch` |
| 4 | `VerifyStations` rejects, one case each: a row with no offer for the commodity, too little supply when buying, too little demand when selling, market data outside the window, rows out of price order when buying, rows out of price order when selling | `search`: `TestVerifyMarketRejects` with one subtest per case; `TestVerifyMarketAccepts` |
| 5 | The market filter, both price sorts and the freshness filter are built in exactly the verified shapes | `spansh`: `TestMarketFilterBuilders` with one subtest per row of the table |
| 6 | Whole requests match their golden files for: buying Tritium with a minimum supply; selling Gold with a minimum demand; buying sorted by distance | `spansh`: `TestMarketRequestsMatchGolden` with one subtest per case |
| 7 | The commodity name list decodes from a recorded response, and a row's offer and market time decode from recorded rows, including a row that lists the commodity with zero supply | `spansh`: `TestDecodeCommodityNames`, `TestDecodeMarketRows` |
| 8 | Through the real decoder and `search.Service`, a recorded response whose rows are older than the window, or out of price order, produces a `SourceContractError` | `spansh`: `TestStaleMarketRowsAreCaught`, `TestUnorderedPricesAreCaught` |
| 9 | Each input property maps to the right query field, and a page maps to the specified output | `searchtools`: `TestFindCommodityMarketsBuildsQuery`, `TestFindCommodityMarketsBuildsOutput` |
| 10 | The tool's schema values come from `search`; the tool list and this tool's schema match their golden files; the golden file of `find_stations` is unchanged | `searchtools`: `TestSchemaComesFromDomain`; `app`: `TestToolSchemasMatchGolden` (both); Validation step 9 |
| 11 | An unknown commodity reaches the model as the specified text with the closest names | `searchtools`: `TestErrorWording/unknown_name`; `app`: `TestUnknownCommodityEndToEnd` (both) |
| 12 | Each of M1, M2 and M3 runs in-process against recorded data, passes its `Check`, and matches its golden output | `app`: `TestScenarios` with subtests `M1`, `M2`, `M3`, each (both) |
| 13 | Every question for a tool this server offers has a scenario | `app`: `TestEveryQuestionHasAScenario` |
| 14 | The largest possible answer fits the budget | `searchtools`: `TestLargestAnswerFitsBudget` |
| 15 | As a child process on the real clock, the tool answers M1 and the answer passes M1's `Check`. The replay server behind it is in its re-based mode and serves M1's files as if they had been recorded one year earlier, so the test passes only if re-basing works, and it cannot start failing as the fixtures age | `cmd/elite-mcp`: `TestProcess` with the new subtest `find_commodity_markets_answers` under both `newest` and `older` |
| 16 | Live: Spansh's commodity list holds `Tritium`, `Platinum` and `Agronomic Treatment` and at least 300 names | `spansh`: `TestLiveCommodityNames` |
| 17 | Live: buying Tritium within 100 ly of Sol with a 7-day limit, and selling Gold within 40 ly of Sol with a 7-day limit and a minimum demand of 1000, each pass verification and return at least one row | `spansh`: `TestLiveMarketSearches` with one subtest per case |
| 18 | Live, through the built program: M1, M2 and M3 each return without error, pass their `Check`, and return at least one row where `WantRows` is true | `cmd/elite-mcp`: `TestLiveScenarios` with subtests `M1`, `M2`, `M3`, beside those of cycle 3 |
| 19 | Malformed input never panics, with this cycle's recorded market responses among the seeds. The fuzz target picks them up from the fixtures folder, as cycle 2 arranged | `spansh`: `FuzzDecodeStations`, `TestFuzzSeedsComeFromFixtures` |

Suggested split, as a hint: the `search` changes with their tests; then the `spansh` changes with fixtures and live contract tests; then the tool, scenarios and the end-to-end tests.


## Before running the validation

These notes are for whoever runs the steps in the next section. They are not steps.

- Steps 13 and 16 use the network. No step changes any shared state: every Spansh call is a read.
- Run every step in the foreground with the Bash tool's timeout set to 600000 ms. A `go test` or `go build` can take minutes on this PC, the default limit is two minutes, and a command that gets moved to the background never reports back.

## Validation

1. Run `go build ./...`. It exits 0. No network.
2. Run `go vet ./...`. It exits 0 and reports nothing. No network.
3. Run `gofmt -l .`. It prints nothing. No network.
4. Run `go test ./...`. It exits 0, and no line of output starts with `FAIL` or `--- FAIL`. No network.
5. Run `go test ./internal/search -v`. The output has a `--- PASS:` line for every `search` test named in criteria 1 to 4, including each subtest of `TestVerifyMarketRejects`. There is no `--- FAIL` line, which also covers the tests of earlier cycles.
6. Run `go test ./internal/spansh/... -v`. The output has a `--- PASS:` line for every `spansh` test named in criteria 5 to 8, including each subtest. Every `TestLive…` test shows `--- SKIP`. There is no `--- FAIL` line.
7. Run `go test ./internal/searchtools -v`. The output has a `--- PASS:` line for `TestFindCommodityMarketsBuildsQuery`, `TestFindCommodityMarketsBuildsOutput`, `TestSchemaComesFromDomain/find_commodity_markets`, `TestErrorWording/unknown_name` and `TestLargestAnswerFitsBudget/find_commodity_markets`, and no `--- FAIL` line.
8. Run `go test ./internal/app -v`. The output has a `--- PASS:` line, under both `/newest` and `/older`, for `TestScenarios/M1`, `/M2`, `/M3`, `/S1`, `/S2`, `/S3`, `TestToolSchemasMatchGolden/find_commodity_markets` and `TestUnknownCommodityEndToEnd`; and for `TestEveryQuestionHasAScenario`. There is no `--- FAIL` line.
9. Run `git cat-file -e origin/feat/searches:internal/app/testdata/schemas/find_stations.json`, then `git diff --exit-code origin/feat/searches -- internal/app/testdata/schemas/find_stations.json`. Both exit 0 and print nothing: the file exists on the base branch, and the first tool's contract is unchanged. The first command matters because `git diff` also exits 0 for a path that does not exist. If the merged code keeps that golden file under another name, use that name in both commands.
10. Run `go test ./internal/archtest -v`. The output has a `--- PASS:` line for `TestImports`, `TestEveryPackageIsListed`, `TestNoGoStatements` and `TestCheckerCatchesViolations`.
11. Run `go test -cover ./internal/searchtools ./internal/search ./internal/spansh ./internal/upstream ./internal/toolkit`. Each of the five lines reports coverage of 85.0% of statements or more.
12. Run `go test ./internal/spansh -run '^$' -fuzz '^FuzzDecodeStations$' -fuzztime 20s`. The output has at least one line starting `fuzz: elapsed:`, which shows the fuzz target exists and ran; it ends with `PASS` and reports no failing input. (A pattern that matches no fuzz target also ends with `PASS`, after the warning `no fuzz tests to fuzz`; that is a failure of this step.)
13. Run `go test ./internal/spansh -run '^TestLive(CommodityNames|MarketSearches)$' -v -args -live`. Uses the network: about 10 read-only calls to spansh.co.uk. The output has a `--- PASS:` line for `TestLiveCommodityNames` and each subtest of `TestLiveMarketSearches`, and no `--- SKIP` line. If Spansh cannot be reached, this step could not run; it has not failed.
14. Run `go build -o bin/elite-mcp.exe ./cmd/elite-mcp`, then `./bin/elite-mcp.exe --version`. The first exits 0; the second prints exactly `elite-mcp dev`.
15. Run `go test ./cmd/elite-mcp -run '^TestProcess$' -v -args -exe=bin/elite-mcp.exe`. The output has a `--- PASS:` line for every subtest under both `TestProcess/newest` and `TestProcess/older`, including `find_stations_answers` and `find_commodity_markets_answers`.
16. Run `go test ./cmd/elite-mcp -run '^TestLiveScenarios$' -v -args -live -exe=bin/elite-mcp.exe`. Uses the network: about 30 read-only calls to spansh.co.uk, which can take two minutes. The output has a `--- PASS:` line for `TestLiveScenarios/M1`, `/M2`, `/M3`, `/S1`, `/S2`, `/S3` and `/S1_older`, and no `--- SKIP` line. Record in the results the logged time of each call. If Spansh cannot be reached, this step could not run; it has not failed.
17. Run `rm bin/elite-mcp.exe`, then `tasklist //FI "IMAGENAME eq elite-mcp.exe"`, then `tasklist //FI "IMAGENAME eq elite-mcp.test.exe"`. The `rm` exits 0; it is clean-up only, because on this PC `rm` succeeds even while the program is running. Each `tasklist` prints `INFO: No tasks are running which match the specified criteria.` Any other output means a server or a test binary was left running, and the step fails. `tasklist` exits 0 either way, so judge by the text. No copy of the server is installed on this PC during this run, so any match is a leak.
18. Run `git status --porcelain -uall`. No line names a path that contains `testdata/fuzz/`. Go writes a failing fuzz input there, and none may be left behind.
19. Run `go list -m github.com/modelcontextprotocol/go-sdk`. It prints exactly `github.com/modelcontextprotocol/go-sdk v1.9.0`: the pinned version is still the one in use.
