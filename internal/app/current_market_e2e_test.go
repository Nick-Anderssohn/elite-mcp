package app

import (
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// currentMarketTool is the tool these tests ask.
const currentMarketTool = "current_market"

// marketCodes returns the codes of the commodities of an answer of
// current_market, in order.
func marketCodes(t *testing.T, got map[string]any, text string) []string {
	t.Helper()
	list, ok := got["commodities"].([]any)
	if !ok {
		t.Fatalf("commodities is %T, want a list: %s", got["commodities"], text)
	}
	codes := make([]string, len(list))
	for i, v := range list {
		row, _ := v.(map[string]any)
		codes[i], _ = row["code"].(string)
	}
	return codes
}

// TestCurrentMarketThroughTheReader checks current_market end to end,
// through the real reader on a fixed clock and on both protocol paths. Logged
// in docked at one station with its Market.json, the answer is of that
// station and the player is at it; after the player undocks, they are not;
// after a jump and a docking at another station of another market id they
// are not, and the answer is still the first station's; once the second
// station's Market.json is written they are, and the answer is the second's.
// A Market.json that gives the station's display text shows that text as the
// station.
func TestCurrentMarketThroughTheReader(t *testing.T) {
	at := time.Date(2026, 12, 12, 18, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	const (
		otherSystem   = "Lave"
		otherAddress  = journaltest.DefaultSystemAddress + 2
		otherStation  = "Lave Station"
		otherType     = "Coriolis"
		otherMarketID = journaltest.DefaultMarketID + 7
	)
	login := []string{
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: sec(1)}.Line(),
		journaltest.LoadGame{At: sec(1)}.Line(),
		journaltest.Location{At: sec(5), Docked: true}.Line(),
		journaltest.Missions{At: sec(10)}.Line(),
	}
	// is requires the answer to be of the station, type and system given,
	// with player_at_this_station here.
	is := func(t *testing.T, got map[string]any, text, station, kind, system string, here bool) {
		t.Helper()
		for key, want := range map[string]any{"station": station, "station_type": kind, "system": system, "player_at_this_station": here} {
			if got[key] != want {
				t.Errorf("%s is %v, want %v: %s", key, got[key], want, text)
			}
		}
	}

	t.Run("the_station_left_and_another_docked_at", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			f := journaltest.New(t)
			file := f.Start(journaltest.Name(at, 1))
			file.Lines(login...)
			f.WriteSide(journaltest.MarketFile, journaltest.Market{At: sec(60)}.Content())
			cs, _ := connectToJournals(t, f.Dir(), sec(600), p)

			text, got := mcptest.Answer(t, callTool(t, cs, currentMarketTool, map[string]any{}))
			is(t, got, text, journaltest.DefaultStation, journaltest.DefaultStationType, journaltest.DefaultSystem, true)
			if codes := marketCodes(t, got, text); len(codes) != 2 || codes[0] != "gold" || codes[1] != "water" {
				t.Errorf("the codes are %v, want gold and water, the two the station trades: %s", codes, text)
			}

			file.Line(journaltest.Undocked{At: sec(120)}.Line())
			text, got = mcptest.Answer(t, callTool(t, cs, currentMarketTool, map[string]any{}))
			is(t, got, text, journaltest.DefaultStation, journaltest.DefaultStationType, journaltest.DefaultSystem, false)

			file.Lines(
				journaltest.FSDJump{At: sec(200), StarSystem: otherSystem, SystemAddress: otherAddress}.Line(),
				journaltest.Docked{
					At: sec(300), StationName: otherStation, StationType: otherType,
					StarSystem: otherSystem, SystemAddress: otherAddress, MarketID: otherMarketID,
				}.Line(),
			)
			text, got = mcptest.Answer(t, callTool(t, cs, currentMarketTool, map[string]any{}))
			is(t, got, text, journaltest.DefaultStation, journaltest.DefaultStationType, journaltest.DefaultSystem, false)

			f.WriteSide(journaltest.MarketFile, journaltest.Market{
				At: sec(360), MarketID: uint64(otherMarketID), Station: otherStation, StationType: otherType, System: otherSystem,
			}.Content())
			text, got = mcptest.Answer(t, callTool(t, cs, currentMarketTool, map[string]any{}))
			is(t, got, text, otherStation, otherType, otherSystem, true)
			if got["market_as_of"] != sec(360).Format(time.RFC3339) {
				t.Errorf("market_as_of is %v, want the second file's time: %s", got["market_as_of"], text)
			}
		})
	})

	t.Run("the_display_text_of_the_file", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			const shown = "Made Up Colonisation Ship"
			f := journaltest.New(t)
			f.Journal(journaltest.Name(at, 1), login...)
			f.WriteSide(journaltest.MarketFile, journaltest.Market{
				At: sec(60), Station: "$EXT_PANEL_ColonisationShip; Made Up", StationLocalised: shown,
			}.Content())
			cs, _ := connectToJournals(t, f.Dir(), sec(600), p)

			text, got := mcptest.Answer(t, callTool(t, cs, currentMarketTool, map[string]any{}))
			is(t, got, text, shown, journaltest.DefaultStationType, journaltest.DefaultSystem, true)
		})
	})
}
