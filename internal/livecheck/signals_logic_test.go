package livecheck

import (
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestLiveSignalsLogic checks the check of the signal decoding on folders
// built by hand and on made-up counts. The matching folder holds signal lines
// of a station, a site with a symbol name and its text, both carrier types,
// a signal source and lines whose keys are not of their type; a line the
// reader drops, a line with no address, and any given figure below or above
// its raw one, or a carrier's name, must fail; a type the list lacks and a key
// of a signal source on another type are reported and fail nothing. Every
// name is made up.
func TestLiveSignalsLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }

	// signals returns the folder's lines: a login, then signal lines before
	// its Location, and the extra lines given after it.
	signals := func(extra ...string) []string {
		out := []string{
			journaltest.Fileheader{At: at}.Line(),
			journaltest.Commander{At: sec(1)}.Line(),
			journaltest.LoadGame{At: sec(1)}.Line(),
			// A station: named.
			journaltest.FSSSignalDiscovered{At: sec(2), SignalType: "Outpost", SignalName: "Made Up Outpost"}.Line(),
			// A site with a symbol name and its text: named once.
			journaltest.FSSSignalDiscovered{At: sec(2), SignalType: "ResourceExtraction",
				SignalName: "$MULTIPLAYER_SCENARIO14_TITLE;", SignalNameLocalised: "Made Up Extraction Site"}.Line(),
			// A site whose name is empty and whose text is only spaces: not named.
			journaltest.FSSSignalDiscovered{At: sec(2), SignalType: "Combat",
				SignalName: journaltest.Empty, SignalNameLocalised: "   "}.Line(),
			// The two carrier types, one marked a station: no name read.
			journaltest.FSSSignalDiscovered{At: sec(2), SignalType: journaltest.FleetCarrierSignal,
				SignalName: journaltest.MadeUpFleetCarrier, IsStation: true}.Line(),
			journaltest.FSSSignalDiscovered{At: sec(2), SignalType: journaltest.SquadronCarrierSignal,
				SignalName: journaltest.MadeUpSquadronCarrier}.Line(),
			journaltest.Location{At: sec(2)}.Line(),
			journaltest.Missions{At: sec(3)}.Line(),
			// A signal source with its seconds left: named, a source.
			journaltest.FSSSignalDiscovered{At: sec(10), SignalType: "USS", SignalName: "$USS_Distress;",
				SignalNameLocalised: "Unidentified signal source", USSType: "$USS_Type_Salvage;",
				ThreatLevel: 1, TimeRemaining: 600.5, SpawningFaction: "Made Up Faction"}.Line(),
			// A signal source whose seconds left are a text: no source, raw or
			// given.
			journaltest.FSSSignalDiscovered{At: sec(11), SignalType: "USS", TimeRemaining: "600"}.Line(),
		}
		return append(out, extra...)
	}
	matching := signalsCount{
		Lines: 7, RawLines: 7, Named: 4, RawNamed: 4, Carriers: 2, RawCarriers: 2,
		Sources: 1, RawSources: 1,
	}

	cases := []struct {
		name  string
		lines []string
		want  signalsCount
		fails bool
	}{
		{
			name:  "matching",
			lines: signals(),
			want:  matching,
		},
		{
			// A line with no time, which the reader drops: its raw line is
			// counted, and no event is given for it.
			name: "a_missed_line_fails",
			lines: signals(journaltest.FSSSignalDiscovered{At: sec(20), SignalType: "NavBeacon", SignalName: "Made Up Beacon",
				Omit: []string{"timestamp"}}.Line()),
			want: signalsCount{
				Lines: 7, RawLines: 8, Named: 4, RawNamed: 5, Carriers: 2, RawCarriers: 2,
				Sources: 1, RawSources: 1,
			},
			fails: true,
		},
		{
			// A line with no address: decoded, and incomplete.
			name: "an_incomplete_line_fails",
			lines: signals(journaltest.FSSSignalDiscovered{At: sec(20), SignalType: "NavBeacon", SignalName: "Made Up Beacon",
				Omit: []string{"SystemAddress"}}.Line()),
			want: signalsCount{
				Lines: 8, RawLines: 8, Named: 5, RawNamed: 5, Carriers: 2, RawCarriers: 2,
				Sources: 1, RawSources: 1, Incomplete: 1,
			},
			fails: true,
		},
		{
			// A type the list lacks: decoded with no name, reported, and no
			// failure; the symbol check asserts it.
			name: "an_unlisted_type_is_reported",
			lines: signals(journaltest.FSSSignalDiscovered{At: sec(20), SignalType: "MadeUpSignalType",
				SignalName: "Made Up Name"}.Line()),
			want: signalsCount{
				Lines: 8, RawLines: 8, Named: 4, RawNamed: 4, Carriers: 2, RawCarriers: 2,
				Sources: 1, RawSources: 1, UnlistedTypes: 1,
			},
		},
		{
			// Keys of a signal source on a conflict zone's line: counted,
			// once a line, and no failure.
			name: "a_source_key_on_another_type_is_counted",
			lines: signals(journaltest.FSSSignalDiscovered{At: sec(20), SignalType: "Combat",
				SignalName: "$Warzone_Powerplay_Med;", SignalNameLocalised: "Made Up Conflict Zone",
				ThreatLevel: 3, SpawningPower: journaltest.DefaultPower, OpposingPower: journaltest.OtherPower}.Line()),
			want: signalsCount{
				Lines: 8, RawLines: 8, Named: 5, RawNamed: 5, Carriers: 2, RawCarriers: 2,
				Sources: 1, RawSources: 1, SourceKeysOnOtherTypes: 1,
			},
		},
		{
			// A folder with no signal line passes.
			name: "no_signal_lines_passes",
			lines: []string{
				journaltest.Fileheader{At: at}.Line(),
				journaltest.Commander{At: sec(1)}.Line(),
				journaltest.LoadGame{At: sec(1)}.Line(),
				journaltest.Location{At: sec(2)}.Line(),
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(at, 1), tc.lines...)
			got, err := checkSignalsFolder(t.Context(), f.Dir())
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("checkSignalsFolder = %+v, want %+v", got, tc.want)
			}
			if fails := len(got.failures()) > 0; fails != tc.fails {
				t.Errorf("failures = %q, want a failure: %t", got.failures(), tc.fails)
			}
		})
	}

	// Each figure the reader gives that is not its raw one, as a decoder that
	// misses a name, a carrier or a time left gives, fails; and so does a
	// carrier's name.
	for _, tc := range []struct {
		name  string
		count signalsCount
	}{
		{"a_missed_name_fails", signalsCount{Lines: 3, RawLines: 3, Named: 1, RawNamed: 2, Carriers: 1, RawCarriers: 1}},
		{"a_carrier_name_fails", signalsCount{Lines: 3, RawLines: 3, Named: 3, RawNamed: 2, Carriers: 1, RawCarriers: 1, CarrierNames: 1}},
		{"a_missed_time_left_fails", signalsCount{Lines: 3, RawLines: 3, Named: 2, RawNamed: 2, Sources: 0, RawSources: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if len(tc.count.failures()) == 0 {
				t.Errorf("failures of %+v = none, want a failure", tc.count)
			}
		})
	}
	t.Run("a_missed_carrier_fails", func(t *testing.T) {
		c := signalsCount{Lines: 3, RawLines: 3, Carriers: 1, RawCarriers: 2}
		if len(c.failures()) == 0 {
			t.Errorf("failures of %+v = none, want a failure", c)
		}
	})
	t.Run("a_carrier_name_alone_fails", func(t *testing.T) {
		// Every figure agrees with its raw one, and a carrier's name was
		// given: the name alone fails.
		c := signalsCount{Lines: 1, RawLines: 1, Named: 1, RawNamed: 1, Carriers: 1, RawCarriers: 1, CarrierNames: 1}
		if got := c.failures(); len(got) != 1 {
			t.Errorf("failures of %+v = %q, want the carrier's name alone", c, got)
		}
	})

	t.Run("count_line", func(t *testing.T) {
		c := signalsCount{Lines: 12, RawLines: 11, Named: 10, RawNamed: 9, Carriers: 8, RawCarriers: 7, CarrierNames: 6,
			Sources: 5, RawSources: 4, Incomplete: 3, UnlistedTypes: 2, SourceKeysOnOtherTypes: 1}
		want := "live signals: lines=12 raw_lines=11 named=10 raw_named=9 carriers=8 raw_carriers=7 carrier_names=6 " +
			"sources=5 raw_sources=4 incomplete=3 unlisted_types=2 source_keys_on_other_types=1"
		if got := c.String(); got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
	})
}
