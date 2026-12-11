package journal

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// lenientLine is a line read by its time alone: what each case of
// TestDecodePowerplayLines and TestDecodeReputation checks.
type lenientLine struct {
	name  string
	event string
	line  func(omit ...string) string
	// want is the event of the builder's default line; bare, the event of a
	// line with its time alone.
	want, bare commander.Event
	// without gives, for each key the event keeps, the event of the line
	// without that key.
	without map[string]commander.Event
}

// checkLenient checks that each line of cases decodes to its event, that a
// line without any one of its keys, or with a value of the wrong type in
// each, still decodes, with that key not given, and that a line without a
// time is dropped.
func checkLenient(t *testing.T, cases []lenientLine) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, known, ok := decodeLine([]byte(tc.line()))
			if !known || !ok || !reflect.DeepEqual(got, []commander.Event{tc.want}) {
				t.Fatalf("decoded known=%v ok=%v %+v, want %+v alone", known, ok, got, tc.want)
			}
			// Every key but the time and the event may be left out: none is
			// required. A key the event keeps is then not given; any other
			// key changes nothing.
			for _, key := range keysOf(t, tc.line()) {
				if key == "timestamp" || key == "event" {
					continue
				}
				want := tc.want
				if w, ok := tc.without[key]; ok {
					want = w
				}
				if got, _, ok := decodeLine([]byte(tc.line(key))); !ok || !reflect.DeepEqual(got, []commander.Event{want}) {
					t.Errorf("without %s: ok=%v %+v, want %+v", key, ok, got, want)
				}
			}
			// A line of the time and the event alone, and one whose keys hold
			// values of types the game never writes or null, give the event
			// with nothing given: the line is never dropped for them.
			bare := `{ "timestamp":"2026-12-01T18:00:00Z", "event":"` + tc.event + `" }`
			wrong := strings.TrimSuffix(bare, " }")
			nulls := wrong
			for key, value := range map[string]string{
				"Power": "7", "FromPower": "[]", "ToPower": "{}", "Rank": `"high"`, "Merits": "[1]",
				"MeritsGained": "{}", "TotalMerits": `"1284"`, "TimePledged": "1.5",
				"Empire": `"friendly"`, "Federation": "true", "Alliance": "[]", "Independent": "{}",
			} {
				wrong += `, "` + key + `":` + value
				nulls += `, "` + key + `":null`
			}
			for _, line := range []string{bare, wrong + " }", nulls + " }"} {
				if got, _, ok := decodeLine([]byte(line)); !ok || !reflect.DeepEqual(got, []commander.Event{tc.bare}) {
					t.Errorf("%s: ok=%v %+v, want %+v", line, ok, got, tc.bare)
				}
			}
		})
	}
	t.Run("no_time", func(t *testing.T) {
		for _, tc := range cases {
			for _, line := range []string{
				tc.line("timestamp"),
				`{ "timestamp":"yesterday", "event":"` + tc.event + `" }`,
				`{ "timestamp":null, "event":"` + tc.event + `" }`,
			} {
				if events, known, ok := decodeLine([]byte(line)); !known || ok || events != nil {
					t.Errorf("%s: known=%v ok=%v %d events, want the line dropped", line, known, ok, len(events))
				}
			}
		}
	})
}

// TestDecodePowerplayLines checks that each of the six Powerplay lines the
// reader decodes gives its event with the line's time and what it holds,
// that each requires its time alone, so that a key the line lacks or holds
// with a value of the wrong type is not given and never drops the line, and
// that a line without a time is dropped.
func TestDecodePowerplayLines(t *testing.T) {
	at := clock(2026, 12, 1, 18, 0)
	stamp := commander.Stamp{At: at}
	power, other := commander.Some(journaltest.DefaultPower), commander.Some(journaltest.OtherPower)
	i64 := commander.Some[int64]

	listed := commander.PledgeListed{Stamp: stamp, Power: power, Rank: commander.Some(3), Merits: i64(1234), SecondsPledged: i64(86400)}
	listedWithout := func(f func(*commander.PledgeListed)) commander.Event { e := listed; f(&e); return e }
	merits := commander.MeritsGained{Stamp: stamp, Power: power, Gained: i64(50), Total: i64(1284)}
	meritsWithout := func(f func(*commander.MeritsGained)) commander.Event { e := merits; f(&e); return e }
	rank := commander.PowerplayRankChanged{Stamp: stamp, Power: power, Rank: commander.Some(4)}
	defect := commander.PledgeDefected{Stamp: stamp, FromPower: power, ToPower: other}

	checkLenient(t, []lenientLine{
		{"powerplay", "Powerplay", func(omit ...string) string { return journaltest.Powerplay{At: at, Omit: omit}.Line() },
			listed, commander.PledgeListed{Stamp: stamp}, map[string]commander.Event{
				"Power":       listedWithout(func(e *commander.PledgeListed) { e.Power = commander.Opt[string]{} }),
				"Rank":        listedWithout(func(e *commander.PledgeListed) { e.Rank = commander.Opt[int]{} }),
				"Merits":      listedWithout(func(e *commander.PledgeListed) { e.Merits = commander.Opt[int64]{} }),
				"TimePledged": listedWithout(func(e *commander.PledgeListed) { e.SecondsPledged = commander.Opt[int64]{} }),
			}},
		{"powerplay_join", "PowerplayJoin", func(omit ...string) string { return journaltest.PowerplayJoin{At: at, Omit: omit}.Line() },
			commander.PledgeJoined{Stamp: stamp, Power: power}, commander.PledgeJoined{Stamp: stamp},
			map[string]commander.Event{"Power": commander.PledgeJoined{Stamp: stamp}}},
		{"powerplay_leave", "PowerplayLeave", func(omit ...string) string { return journaltest.PowerplayLeave{At: at, Omit: omit}.Line() },
			commander.PledgeLeft{Stamp: stamp, Power: power}, commander.PledgeLeft{Stamp: stamp},
			map[string]commander.Event{"Power": commander.PledgeLeft{Stamp: stamp}}},
		{"powerplay_defect", "PowerplayDefect", func(omit ...string) string { return journaltest.PowerplayDefect{At: at, Omit: omit}.Line() },
			defect, commander.PledgeDefected{Stamp: stamp}, map[string]commander.Event{
				"FromPower": commander.PledgeDefected{Stamp: stamp, ToPower: other},
				"ToPower":   commander.PledgeDefected{Stamp: stamp, FromPower: power},
			}},
		{"powerplay_merits", "PowerplayMerits", func(omit ...string) string { return journaltest.PowerplayMerits{At: at, Omit: omit}.Line() },
			merits, commander.MeritsGained{Stamp: stamp}, map[string]commander.Event{
				"Power":        meritsWithout(func(e *commander.MeritsGained) { e.Power = commander.Opt[string]{} }),
				"MeritsGained": meritsWithout(func(e *commander.MeritsGained) { e.Gained = commander.Opt[int64]{} }),
				"TotalMerits":  meritsWithout(func(e *commander.MeritsGained) { e.Total = commander.Opt[int64]{} }),
			}},
		{"powerplay_rank", "PowerplayRank", func(omit ...string) string { return journaltest.PowerplayRank{At: at, Omit: omit}.Line() },
			rank, commander.PowerplayRankChanged{Stamp: stamp}, map[string]commander.Event{
				"Power": commander.PowerplayRankChanged{Stamp: stamp, Rank: commander.Some(4)},
				"Rank":  commander.PowerplayRankChanged{Stamp: stamp, Power: power},
			}},
	})

	t.Run("what_a_line_holds", func(t *testing.T) {
		for _, c := range []struct {
			line string
			want commander.Event
		}{
			// A rank of 0, as the game writes it before ranking starts, is a
			// rank given.
			{journaltest.PowerplayRank{At: at, Power: journaltest.OtherPower, Rank: 0}.Line(),
				commander.PowerplayRankChanged{Stamp: stamp, Power: other, Rank: commander.Some(0)}},
			{journaltest.Powerplay{At: at, Rank: 0, Merits: 0, TimePledged: 0}.Line(),
				commander.PledgeListed{Stamp: stamp, Power: power, Rank: commander.Some(0), Merits: i64(0), SecondsPledged: i64(0)}},
			// Seconds below zero are passed on: a rule judges them.
			{journaltest.Powerplay{At: at, TimePledged: -5}.Line(),
				commander.PledgeListed{Stamp: stamp, Power: power, Rank: commander.Some(3), Merits: i64(1234), SecondsPledged: i64(-5)}},
			// Merits above what an int32 holds.
			{journaltest.PowerplayMerits{At: at, MeritsGained: 3_000_000_000, TotalMerits: int64(9_000_000_000)}.Line(),
				commander.MeritsGained{Stamp: stamp, Power: power, Gained: i64(3_000_000_000), Total: i64(9_000_000_000)}},
			// A Power is kept as the line writes it, an empty one among them.
			{journaltest.PowerplayJoin{At: at, Power: journaltest.Empty}.Line(),
				commander.PledgeJoined{Stamp: stamp, Power: commander.Some("")}},
			{journaltest.PowerplayLeave{At: at, Power: " Made Up Power "}.Line(),
				commander.PledgeLeft{Stamp: stamp, Power: commander.Some(" Made Up Power ")}},
			// A rank written with a fraction is not a rank.
			{journaltest.PowerplayRank{At: at, Rank: 4.5}.Line(), commander.PowerplayRankChanged{Stamp: stamp, Power: power}},
			// One key of the wrong type leaves the others given.
			{journaltest.Powerplay{At: at, Rank: "3", Merits: 1234.5}.Line(),
				commander.PledgeListed{Stamp: stamp, Power: power, SecondsPledged: i64(86400)}},
		} {
			if got, _, ok := decodeLine([]byte(c.line)); !ok || !reflect.DeepEqual(got, []commander.Event{c.want}) {
				t.Errorf("%s:\nok=%v %+v\nwant %+v", c.line, ok, got, c.want)
			}
		}
	})
}

// TestDecodeReputation checks that a Reputation line gives the player's
// reputation with each superpower, that it requires its time alone, and
// that a key it lacks or holds with a value of the wrong type is not given.
func TestDecodeReputation(t *testing.T) {
	at := clock(2026, 12, 1, 18, 0)
	stamp := commander.Stamp{At: at}
	f := commander.Some[float64]
	full := commander.ReputationListed{Stamp: stamp, Empire: f(12.5), Federation: f(45.25), Alliance: f(-3.75), Independent: f(0.5)}
	without := func(set func(*commander.ReputationListed)) commander.Event { e := full; set(&e); return e }
	checkLenient(t, []lenientLine{
		{"reputation", "Reputation", func(omit ...string) string { return journaltest.Reputation{At: at, Omit: omit}.Line() },
			full, commander.ReputationListed{Stamp: stamp}, map[string]commander.Event{
				"Empire":      without(func(e *commander.ReputationListed) { e.Empire = commander.Opt[float64]{} }),
				"Federation":  without(func(e *commander.ReputationListed) { e.Federation = commander.Opt[float64]{} }),
				"Alliance":    without(func(e *commander.ReputationListed) { e.Alliance = commander.Opt[float64]{} }),
				"Independent": without(func(e *commander.ReputationListed) { e.Independent = commander.Opt[float64]{} }),
			}},
	})

	t.Run("each_value", func(t *testing.T) {
		// Whole numbers, the bounds and a value outside them are passed on as
		// the line writes them: a rule judges them.
		line := journaltest.Reputation{At: at, Empire: 100, Federation: -100, Alliance: 0, Independent: 150.5}.Line()
		want := commander.ReputationListed{Stamp: stamp, Empire: f(100), Federation: f(-100), Alliance: f(0), Independent: f(150.5)}
		if got, _, ok := decodeLine([]byte(line)); !ok || !reflect.DeepEqual(got, []commander.Event{want}) {
			t.Errorf("ok=%v %+v, want %+v", ok, got, want)
		}
	})
}
