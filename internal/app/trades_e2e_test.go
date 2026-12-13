package app

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// tradesTool is the tool these tests ask.
const tradesTool = "trade_log"

// TestTradeLogThroughTheReader checks trade_log end to end, through the real
// reader on a fixed clock and on both protocol paths: a trade in an older
// file is found by the walk, with the station it was docked at and the
// system and security of the place line before it; a login docked at a
// station gives the station and its government to the trades after it; since
// keeps the trades at or after it, given as a time or as a date; the answer
// does not depend on what was asked before; and no value of the folder
// reaches the log, which holds counts only.
func TestTradeLogThroughTheReader(t *testing.T) {
	older := time.Date(2026, 12, 8, 18, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC)
	asked := newer.Add(time.Hour)
	const (
		centauri    = journaltest.DefaultSystemAddress + 1
		olderMarket = journaltest.DefaultMarketID
		newerMarket = journaltest.DefaultMarketID + 1
	)
	highSecurity := journaltest.Politics{Security: "$SYSTEM_SECURITY_high;", SecurityLocalised: "High Security"}
	mediumSecurity := journaltest.Politics{Security: "$SYSTEM_SECURITY_medium;", SecurityLocalised: "Medium Security"}

	// header returns the first lines of a file that starts at base: its
	// header and a commander's login, before the place line.
	header := func(base time.Time) []string {
		return []string{
			journaltest.Fileheader{At: base}.Line(),
			journaltest.Commander{At: base.Add(5 * time.Second)}.Line(),
			journaltest.LoadGame{At: base.Add(5 * time.Second)}.Line(),
		}
	}
	// olderFile returns the lines of the older file: a login in space in
	// Sol, a docking at Abraham Lincoln, whose government it gives, and a
	// purchase of gold there.
	olderFile := func() []string {
		return append(header(older),
			journaltest.Location{At: older.Add(10 * time.Second), StarSystem: "Sol", Body: "Sol", BodyType: "Star", Politics: highSecurity}.Line(),
			journaltest.Missions{At: older.Add(15 * time.Second)}.Line(),
			journaltest.Docked{
				At: older.Add(5 * time.Minute), StationName: "Abraham Lincoln", StarSystem: "Sol", MarketID: olderMarket,
				StationGovernment: "$government_Democracy;", StationGovernmentLocalised: "Democracy",
			}.Line(),
			journaltest.MarketBuy{
				At: older.Add(10 * time.Minute), MarketID: olderMarket, Type: "gold", TypeLocalised: "Gold",
				Count: 10, BuyPrice: 9000, TotalCost: 90000,
			}.Line(),
			journaltest.Shutdown{At: older.Add(20 * time.Minute)}.Line(),
		)
	}
	// newerFile returns the lines of the newer file: a login docked at
	// Hutton Orbital in Alpha Centauri, whose government the Location
	// gives, with no Docked line, and the sale of the gold there.
	newerFile := func() []string {
		return append(header(newer),
			journaltest.Location{
				At: newer.Add(10 * time.Second), StarSystem: "Alpha Centauri", SystemAddress: centauri, Body: "Hutton Orbital", BodyType: "Station",
				Docked: true, StationName: "Hutton Orbital", MarketID: newerMarket,
				StationGovernment: "$government_Corporate;", StationGovernmentLocalised: "Corporate", Politics: mediumSecurity,
			}.Line(),
			journaltest.Missions{At: newer.Add(15 * time.Second)}.Line(),
			journaltest.MarketSell{
				At: newer.Add(10 * time.Minute), MarketID: newerMarket, Type: "gold", TypeLocalised: "Gold",
				Count: 10, SellPrice: 10000, TotalSale: 100000, AvgPricePaid: 9000,
			}.Line(),
		)
	}
	folder := func(t *testing.T) string {
		f := journaltest.New(t)
		f.Journal(journaltest.Name(older, 1), olderFile()...)
		f.Journal(journaltest.Name(newer, 1), newerFile()...)
		return f.Dir()
	}
	ask := func(t *testing.T, dir string, p mcptest.Path, args map[string]any) (string, map[string]any) {
		cs, _ := connectToJournals(t, dir, asked, p)
		return mcptest.Answer(t, callTool(t, cs, tradesTool, args))
	}
	purchase := map[string]any{
		"traded_at": older.Add(10 * time.Minute).Format(time.RFC3339), "kind": "buy", "commodity": "Gold", "commodity_code": "gold",
		"count": 10.0, "price_cr": 9000.0, "total_cr": 90000.0, "avg_price_paid_cr": nil, "profit_cr": nil,
		"station": "Abraham Lincoln", "system": "Sol", "station_government": "Democracy", "system_security": "High Security",
	}
	sale := map[string]any{
		"traded_at": newer.Add(10 * time.Minute).Format(time.RFC3339), "kind": "sell", "commodity": "Gold", "commodity_code": "gold",
		"count": 10.0, "price_cr": 10000.0, "total_cr": 100000.0, "avg_price_paid_cr": 9000.0, "profit_cr": 10000.0, "not_bought": nil,
		"station": "Hutton Orbital", "system": "Alpha Centauri", "station_government": "Corporate", "system_security": "Medium Security",
	}

	t.Run("a_trade_in_an_older_file", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			text, got := ask(t, folder(t), p, map[string]any{})
			trades := crimeList(t, got, "trades", text)
			if len(trades) != 2 {
				t.Fatalf("%d trades, want the sale and the older file's purchase: %s", len(trades), text)
			}
			fieldsAre(t, "the older trade", trades[1], text, purchase)
			fieldsAre(t, "the answer", got, text, map[string]any{
				"total": 2.0, "counts_from": older.Format(time.RFC3339), "counts_from_reason": "oldest_journal",
			})
			totals, _ := got["totals"].(map[string]any)
			fieldsAre(t, "the totals", totals, text, map[string]any{
				"trades": 2.0, "buys": 1.0, "sales": 1.0, "bought_t": 10.0, "cost_cr": 90000.0, "sold_t": 10.0,
				"revenue_cr": 100000.0, "profit_cr": 10000.0, "sold_not_bought_t": 0.0, "revenue_not_bought_cr": 0.0,
			})
		})
	})

	t.Run("station_of_a_docked_login", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			text, got := ask(t, folder(t), p, map[string]any{})
			trades := crimeList(t, got, "trades", text)
			if len(trades) == 0 {
				t.Fatalf("no trade: %s", text)
			}
			fieldsAre(t, "the sale", trades[0], text, sale)
		})
	})

	t.Run("since_by_a_time_and_a_date", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			dir := folder(t)
			for _, since := range []string{
				newer.Add(10 * time.Minute).Format(time.RFC3339), // the sale's own time: at or after it
				"2026-12-09", // a date between the two files, read as its start in UTC
				"2026-12-10", // the newer file's date
			} {
				text, got := ask(t, dir, p, map[string]any{"since": since})
				trades := crimeList(t, got, "trades", text)
				if len(trades) != 1 {
					t.Fatalf("since %s: %d trades, want the sale alone: %s", since, len(trades), text)
				}
				fieldsAre(t, "the trade since "+since, trades[0], text, sale)
				fieldsAre(t, "the answer since "+since, got, text, map[string]any{"total": 1.0})
			}
			for _, since := range []string{older.Format(time.RFC3339), "2026-12-08"} {
				text, got := ask(t, dir, p, map[string]any{"since": since})
				if n := len(crimeList(t, got, "trades", text)); n != 2 {
					t.Errorf("since %s: %d trades, want both: %s", since, n, text)
				}
			}
			text, got := ask(t, dir, p, map[string]any{"since": newer.Add(11 * time.Minute).Format(time.RFC3339)})
			if n := len(crimeList(t, got, "trades", text)); n != 0 {
				t.Errorf("since after the newest trade: %d trades, want none: %s", n, text)
			}
			if listed := notKnownWhy(got, "trades"); listed != nil {
				t.Errorf("since after the newest trade lists the trades in not_known: %s", text)
			}
			cs, _ := connectToJournals(t, dir, asked, p)
			if refusal := errorText(t, callTool(t, cs, tradesTool, map[string]any{"since": "last Tuesday"})); !strings.Contains(refusal, "RFC 3339") {
				t.Errorf("a since that is neither a time nor a date is refused with %q, want the two forms named", refusal)
			}
		})
	})

	t.Run("the_same_whatever_was_asked_before", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			dir := folder(t)
			// One server is asked the trade log first; another is asked
			// commander_status, which the newer file answers, and then the
			// trade log.
			text, alone := ask(t, dir, p, map[string]any{})
			after, _ := connectToJournals(t, dir, asked, p)
			mcptest.Answer(t, callTool(t, after, "commander_status", map[string]any{}))
			afterText, afterStatus := mcptest.Answer(t, callTool(t, after, tradesTool, map[string]any{}))
			if !reflect.DeepEqual(alone, afterStatus) {
				t.Errorf("the answers differ:\n asked first: %s\n asked after commander_status: %s", text, afterText)
			}
			if n := len(crimeList(t, alone, "trades", text)); n != 2 {
				t.Errorf("%d trades, want both files': %s", n, text)
			}
		})
	})

	t.Run("no_journal_value_in_the_log", func(t *testing.T) {
		const marker = "MARKER"
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(newer, 1), append(header(newer),
				journaltest.Location{
					At: newer.Add(10 * time.Second), StarSystem: marker + " System", Body: marker + " Station", BodyType: "Station",
					Docked: true, StationName: marker + " Station", MarketID: newerMarket,
					StationGovernment: "$government_Corporate;", StationGovernmentLocalised: marker + " Government",
					Politics: journaltest.Politics{Security: "$SYSTEM_SECURITY_medium;", SecurityLocalised: marker + " Security"},
				}.Line(),
				journaltest.Missions{At: newer.Add(15 * time.Second)}.Line(),
				journaltest.MarketSell{
					At: newer.Add(10 * time.Minute), MarketID: newerMarket, Type: marker + "_commodity", TypeLocalised: marker + " Commodity",
					Count: 3, SellPrice: 4000, TotalSale: 12000, AvgPricePaid: 0, StolenGoods: true,
				}.Line(),
			)...)
			cs, logs := connectToJournals(t, f.Dir(), asked, p)
			text, got := mcptest.Answer(t, callTool(t, cs, tradesTool, map[string]any{}))
			trades := crimeList(t, got, "trades", text)
			if len(trades) != 1 {
				t.Fatalf("%d trades, want the marked sale: %s", len(trades), text)
			}
			fieldsAre(t, "the sale", trades[0], text, map[string]any{
				"commodity": marker + " Commodity", "station": marker + " Station", "system": marker + " System",
				"station_government": marker + " Government", "system_security": marker + " Security",
			})
			counts := countsOf(t, oneToolCall(t, logs))
			for _, name := range stateCounts {
				if _, ok := counts[name].(float64); !ok {
					t.Errorf("the log line's count %s is %v, want a number", name, counts[name])
				}
			}
			if strings.Contains(strings.ToUpper(logs.String()), marker) {
				t.Errorf("the log holds a value of the journal:\n%s", logs.String())
			}
		})
	})
}
