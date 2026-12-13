package livecheck

import (
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestLiveTradesLogic checks the check of the market trade lines and the
// station's government on folders built by hand and on made-up counts. The
// matching folder holds purchases and sales with and without a display name,
// a blank display name, each mark given true, a mark given false and a mark
// of another type, a sale of goods not bought, trades at the station held, at
// another market, with no market and after leaving the station, and docking,
// login and carrier jump lines with a government, with its symbol alone, with
// blank texts and with none; a line the reader drops, and any given figure
// that differs from its raw one, must fail; a trade whose station is not known
// is reported and fails nothing; a folder with no trade line passes. Every
// name and figure is made up.
func TestLiveTradesLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	const (
		m1 = journaltest.DefaultMarketID + iota
		m2
		m3
		m4
		m5
		m6
	)

	// folder returns the folder's lines: a header and the start of a login,
	// then the lines given.
	folder := func(lines ...string) []string {
		return append([]string{
			journaltest.Fileheader{At: at}.Line(),
			journaltest.Commander{At: sec(1)}.Line(),
			journaltest.LoadGame{At: sec(1)}.Line(),
		}, lines...)
	}
	matchingLines := []string{
		// A login docked at a station with a government and its text.
		journaltest.Location{At: sec(1), Docked: true, MarketID: m1,
			StationGovernment: "$government_Democracy;", StationGovernmentLocalised: "Democracy"}.Line(),
		journaltest.Missions{At: sec(2)}.Line(),
		// A purchase there, named: its station and government known.
		journaltest.MarketBuy{At: sec(3), MarketID: m1, TypeLocalised: "Gold"}.Line(),
		// A sale there of stolen goods not bought, with no display name.
		journaltest.MarketSell{At: sec(4), MarketID: m1, AvgPricePaid: 0, StolenGoods: true}.Line(),
		journaltest.Undocked{At: sec(5), MarketID: m1}.Line(),
		// A sale after leaving, with a blank display name: no station.
		journaltest.MarketSell{At: sec(6), MarketID: m1, TypeLocalised: "   "}.Line(),
		// A docking whose government is its symbol alone.
		journaltest.Docked{At: sec(7), StationName: "Made Up Port", MarketID: m2, StationGovernment: "$government_Anarchy;"}.Line(),
		// A sale there at a black market of illegal goods, stolen given false.
		journaltest.MarketSell{At: sec(8), MarketID: m2, TypeLocalised: "Gold",
			BlackMarket: true, IllegalGoods: true, StolenGoods: false}.Line(),
		// A sale at another market, its illegal mark of another type.
		journaltest.MarketSell{At: sec(9), MarketID: m3, IllegalGoods: "yes"}.Line(),
		// A purchase with no market: no station.
		journaltest.MarketBuy{At: sec(10), Omit: []string{"MarketID"}}.Line(),
		journaltest.Undocked{At: sec(11), StationName: "Made Up Port", MarketID: m2}.Line(),
		// A docking with no government, and a purchase there: its station
		// known, its government not.
		journaltest.Docked{At: sec(12), StationName: "Made Up Dock", MarketID: m4}.Line(),
		journaltest.MarketBuy{At: sec(13), MarketID: m4}.Line(),
		journaltest.Undocked{At: sec(14), StationName: "Made Up Dock", MarketID: m4}.Line(),
		// A carrier jump docked on a carrier with a government.
		journaltest.CarrierJump{At: sec(15), Docked: true, MarketID: m5,
			StationGovernment: "$government_Carrier;", StationGovernmentLocalised: "Made Up Ownership"}.Line(),
		// A login docked whose government texts are blank: none.
		journaltest.Location{At: sec(16), Docked: true, StationName: "Made Up Hub", MarketID: m6,
			StationGovernment: "  ", StationGovernmentLocalised: ""}.Line(),
	}
	matching := tradesCount{
		Buys: 3, RawBuys: 3, Sales: 4, RawSales: 4, Named: 2, RawNamed: 2,
		BlackMarket: 1, RawBlackMarket: 1, Stolen: 1, RawStolen: 1, Illegal: 1, RawIllegal: 1,
		NotBought: 1, RawNotBought: 1, Governments: 3, RawGovernments: 3,
		StationKnown: 4, StationNotKnown: 3, GovernmentKnown: 3,
	}

	check := func(t *testing.T, lines []string) tradesCount {
		t.Helper()
		f := journaltest.New(t)
		f.Journal(journaltest.Name(at, 1), lines...)
		got, err := checkTradesFolder(t.Context(), f.Dir())
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	t.Run("matching", func(t *testing.T) {
		got := check(t, folder(matchingLines...))
		if got != matching {
			t.Errorf("checkTradesFolder = %+v, want %+v", got, matching)
		}
		if f := got.failures(); len(f) > 0 {
			t.Errorf("failures = %q, want none", f)
		}
	})

	t.Run("a_dropped_line_fails", func(t *testing.T) {
		// Lines the reader drops, at the end: a purchase with no TotalCost,
		// a sale whose Count is a text, named, at a black market and of goods
		// not bought, and a docking with no station name and a government.
		// Each is counted raw and given nothing.
		dropped := []string{
			journaltest.MarketBuy{At: sec(20), MarketID: m1, Omit: []string{"TotalCost"}}.Line(),
			journaltest.MarketSell{At: sec(21), MarketID: m1, Count: "four", TypeLocalised: "Gold",
				AvgPricePaid: 0, BlackMarket: true}.Line(),
			journaltest.Docked{At: sec(22), MarketID: m2, StationGovernment: "$government_Anarchy;", Omit: []string{"StationName"}}.Line(),
		}
		got := check(t, folder(append(append([]string{}, matchingLines...), dropped...)...))
		want := matching
		want.RawBuys, want.RawSales, want.RawNamed = 4, 5, 3
		want.RawBlackMarket, want.RawNotBought, want.RawGovernments = 2, 2, 4
		if got != want {
			t.Errorf("checkTradesFolder = %+v, want %+v", got, want)
		}
		if f := got.failures(); len(f) != 6 {
			t.Errorf("failures = %q, want one for each of six figures", f)
		}
		// A decoder that reads nothing gives no event: it fails on every
		// pair the folder holds.
		nothingRead := tradesCount{
			RawBuys: 3, RawSales: 4, RawNamed: 2, RawBlackMarket: 1, RawStolen: 1, RawIllegal: 1,
			RawNotBought: 1, RawGovernments: 3,
		}
		if f := nothingRead.failures(); len(f) != 8 {
			t.Errorf("failures of a decoder that reads nothing = %q, want eight", f)
		}
	})

	t.Run("each_pair_that_differs_fails", func(t *testing.T) {
		// Each given figure one above and one below its raw one, the rest
		// matching: exactly one failure, which names the figure.
		for _, tc := range []struct {
			name  string
			given func(*tradesCount) *int
			word  string
		}{
			{"buys", func(c *tradesCount) *int { return &c.Buys }, "MarketBuy"},
			{"sales", func(c *tradesCount) *int { return &c.Sales }, "MarketSell"},
			{"named", func(c *tradesCount) *int { return &c.Named }, "Type_Localised"},
			{"black_market", func(c *tradesCount) *int { return &c.BlackMarket }, "BlackMarket"},
			{"stolen", func(c *tradesCount) *int { return &c.Stolen }, "StolenGoods"},
			{"illegal", func(c *tradesCount) *int { return &c.Illegal }, "IllegalGoods"},
			{"not_bought", func(c *tradesCount) *int { return &c.NotBought }, "AvgPricePaid"},
			{"governments", func(c *tradesCount) *int { return &c.Governments }, "StationGovernment"},
		} {
			for _, step := range []int{-1, 1} {
				c := matching
				*tc.given(&c) += step
				f := c.failures()
				if len(f) != 1 || !strings.Contains(f[0], tc.word) {
					t.Errorf("%s %+d: failures = %q, want one that names %s", tc.name, step, f, tc.word)
				}
			}
		}
	})

	t.Run("a_station_not_known_is_reported", func(t *testing.T) {
		// A login on foot in a station gives no market, so the trade after
		// it has its station not known: reported, and no failure.
		got := check(t, folder(
			journaltest.Location{At: sec(1), BodyType: "Station", OnFoot: true}.Line(),
			journaltest.Missions{At: sec(2)}.Line(),
			journaltest.MarketSell{At: sec(3), MarketID: m1, TypeLocalised: "Gold"}.Line(),
		))
		want := tradesCount{Sales: 1, RawSales: 1, Named: 1, RawNamed: 1, StationNotKnown: 1}
		if got != want {
			t.Errorf("checkTradesFolder = %+v, want %+v", got, want)
		}
		if f := got.failures(); len(f) > 0 {
			t.Errorf("failures = %q, want none", f)
		}
		// Whatever the replay's figures, they fail nothing.
		c := matching
		c.StationKnown, c.StationNotKnown, c.GovernmentKnown = 0, 99, 0
		if f := c.failures(); len(f) > 0 {
			t.Errorf("failures of %+v = %q, want none", c, f)
		}
	})

	t.Run("no_trade_lines_passes", func(t *testing.T) {
		got := check(t, folder(
			journaltest.Location{At: sec(1), Docked: true}.Line(),
			journaltest.Missions{At: sec(2)}.Line(),
		))
		if got != (tradesCount{}) {
			t.Errorf("checkTradesFolder = %+v, want nothing counted", got)
		}
		if f := got.failures(); len(f) > 0 {
			t.Errorf("failures = %q, want none", f)
		}
	})

	t.Run("count_line", func(t *testing.T) {
		c := tradesCount{
			Buys: 19, RawBuys: 18, Sales: 17, RawSales: 16, Named: 15, RawNamed: 14,
			BlackMarket: 13, RawBlackMarket: 12, Stolen: 11, RawStolen: 10, Illegal: 9, RawIllegal: 8,
			NotBought: 7, RawNotBought: 6, Governments: 5, RawGovernments: 4,
			StationKnown: 3, StationNotKnown: 2, GovernmentKnown: 1,
		}
		want := "live trades: buys=19 raw_buys=18 sales=17 raw_sales=16 named=15 raw_named=14 black_market=13 raw_black_market=12 stolen=11 raw_stolen=10 illegal=9 raw_illegal=8 not_bought=7 raw_not_bought=6 governments=5 raw_governments=4 station_known=3 station_not_known=2 government_known=1"
		if got := c.String(); got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
		// A failure holds the check's own words and counts only.
		for _, f := range c.failures() {
			if strings.Contains(f, "Gold") || strings.Contains(f, "Made Up") {
				t.Errorf("failure %q holds a value of the folder", f)
			}
		}
	})
}
