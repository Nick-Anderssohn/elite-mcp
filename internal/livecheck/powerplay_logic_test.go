package livecheck

import (
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestLivePowerplayLogic checks the check of the pledge rules on folders
// built by hand. Each folder is a login of a pledged commander with its
// Powerplay line, and a second login, with or without one. The second line
// agrees with the first in the matching folder; in others a Power or a rank
// is planted wrong and must fail, and a rank below the rule, merits that
// differ and a login with no line must be reported and pass. Every Power is
// one of journaltest's made-up ones, and every rank and merit count is made
// up.
func TestLivePowerplayLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }

	// pledge is a Powerplay line whose rank is the rule's for its merits:
	// rank 3 takes 5,000 merits, and 6,000 are not enough for rank 4.
	pledge := func(n int) journaltest.Powerplay {
		return journaltest.Powerplay{At: sec(n), Rank: 3, Merits: 6000}
	}
	// login returns a login block of the commander, as the game writes it,
	// with the lines given between its Location and its Missions line.
	login := func(n int, between ...string) []string {
		out := []string{
			journaltest.Commander{At: sec(n)}.Line(),
			journaltest.LoadGame{At: sec(n)}.Line(),
			journaltest.Location{At: sec(n)}.Line(),
		}
		out = append(out, between...)
		return append(out, journaltest.Missions{At: sec(n + 1)}.Line())
	}
	// folder returns two logins: the first with the matching line, the
	// second with the given ones.
	folder := func(second ...string) []string {
		out := []string{journaltest.Fileheader{At: at}.Line()}
		out = append(out, login(1, pledge(2).Line())...)
		return append(out, login(30, second...)...)
	}
	with := func(change func(p *journaltest.Powerplay)) string {
		p := pledge(31)
		change(&p)
		return p.Line()
	}

	cases := []struct {
		name  string
		lines []string
		want  powerplayCount
		fails bool
	}{
		{
			// The second login's line agrees with the first: a case that
			// agrees on everything, and a login of a pledged commander with
			// its line. The first login began before any pledge was held.
			name:  "matching",
			lines: folder(pledge(31).Line()),
			want:  powerplayCount{Lines: 2, Cases: 1, PowerAgreed: 1, RankAgreed: 1, MeritsAgreed: 1, PledgedLogins: 1},
		},
		{
			// The second line names another Power with no line between that
			// said the commander left: it disagrees on the Power.
			name:  "another_power_fails",
			lines: folder(with(func(p *journaltest.Powerplay) { p.Power = journaltest.OtherPower })),
			want:  powerplayCount{Lines: 2, Cases: 1, RankAgreed: 1, MeritsAgreed: 1, PledgedLogins: 1},
			fails: true,
		},
		{
			// Rank 5 takes 15,000 merits, and the line gives 6,000.
			name:  "rank_above_rule_fails",
			lines: folder(with(func(p *journaltest.Powerplay) { p.Rank = 5 })),
			want:  powerplayCount{Lines: 2, Cases: 1, PowerAgreed: 1, MeritsAgreed: 1, RankAboveRule: 1, PledgedLogins: 1},
			fails: true,
		},
		{
			// A rank of 0, as the game writes before ranking starts, is
			// below the rule: reported, and the check passes.
			name:  "rank_below_rule_is_reported",
			lines: folder(with(func(p *journaltest.Powerplay) { p.Rank = 0 })),
			want:  powerplayCount{Lines: 2, Cases: 1, PowerAgreed: 1, MeritsAgreed: 1, RankBelowRule: 1, PledgedLogins: 1},
		},
		{
			// The game can pay merits with no line: merits that differ from
			// those held are reported, and the check passes.
			name:  "merits_differ_is_reported",
			lines: folder(with(func(p *journaltest.Powerplay) { p.Merits = 6500 })),
			want:  powerplayCount{Lines: 2, Cases: 1, PowerAgreed: 1, RankAgreed: 1, PledgedLogins: 1},
		},
		{
			// A commander's first line is no case: no pledge was held. The
			// login it is in began before one was.
			name: "first_line_is_no_case",
			lines: append([]string{journaltest.Fileheader{At: at}.Line()},
				login(1, pledge(2).Line())...),
			want: powerplayCount{Lines: 1},
		},
		{
			// The second login has no Powerplay line: the pledge is kept,
			// and the login is reported as one without a line.
			name:  "a_login_without_a_line_is_reported",
			lines: folder(),
			want:  powerplayCount{Lines: 1, PledgedLogins: 1, LoginsWithoutLine: 1},
		},
		{
			// No Powerplay line at all: nothing to count, and a pass.
			name: "no_lines_passes",
			lines: append(append([]string{journaltest.Fileheader{At: at}.Line()},
				login(1)...), login(30)...),
			want: powerplayCount{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(at, 1), tc.lines...)
			got, err := checkPowerplayFolder(t.Context(), f.Dir())
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("checkPowerplayFolder = %+v, want %+v", got, tc.want)
			}
			if fails := len(got.failures()) > 0; fails != tc.fails {
				t.Errorf("failures = %q, want a failure: %t", got.failures(), tc.fails)
			}
		})
	}

	t.Run("count_line", func(t *testing.T) {
		c := powerplayCount{Lines: 9, Cases: 8, PowerAgreed: 7, RankAgreed: 6, MeritsAgreed: 5, RankAboveRule: 4, RankBelowRule: 3, PledgedLogins: 2, LoginsWithoutLine: 1}
		want := "live powerplay: lines=9 cases=8 power_agreed=7 rank_agreed=6 merits_agreed=5 rank_above_rule=4 rank_below_rule=3 pledged_logins=2 logins_without_line=1"
		if got := c.String(); got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
	})
}
