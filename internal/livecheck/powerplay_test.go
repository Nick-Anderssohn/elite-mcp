package livecheck

import (
	"context"
	"fmt"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The check of the pledge rules: every Powerplay line the game writes, which
// gives the Power, the rank and the merits of a pledged commander, against
// the pledge the server held for that commander just before it. It replays a
// journal folder through commander.State, the one implementation of the
// rules, one event at a time, so the rules under test are those the Tracker
// runs.
//
// What it compares is fixed by the plan of cycle 28, contract 10.1, and may
// not change to get a pass:
//
//   - lines: the PledgeListed events the State applied.
//   - A case is such a line for a commander the State held as pledged to a
//     known Power just before it. It agrees on the Power when the line's
//     Power is the one held; on the rank, and on the merits, when both the
//     line and the pledge held give it and the two are equal.
//   - Of the lines that give a rank and merits, rank_above_rule and
//     rank_below_rule count those whose rank is above and below
//     gamedata.PowerplayRankOf of the merits.
//   - pledged_logins counts the logins that ended, with their lists, for a
//     commander held as pledged when they began, and logins_without_line
//     those of them with no PledgeListed applied: the evidence that a login
//     says nothing of the pledge. A login cut off before its lists arrived
//     did not end so, and is not counted.
//
// It passes when every case agrees on the Power and no line gives a rank
// above the rule's. The other figures are reported and not asserted: the
// game can change a rank or the merits with no line, at the weekly
// maintenance and when ranking starts. It passes with no Powerplay line.

// powerplayCount is what the check found, in counts.
type powerplayCount struct {
	Lines             int // PledgeListed events applied
	Cases             int // of those, lines of a commander held as pledged to a known Power
	PowerAgreed       int // cases whose Power is the one held
	RankAgreed        int // cases whose rank, given by both, is the one held
	MeritsAgreed      int // cases whose merits, given by both, are the ones held
	RankAboveRule     int // lines whose rank is above the rule's for their merits
	RankBelowRule     int // lines whose rank is below the rule's for their merits
	PledgedLogins     int // logins that ended for a commander held as pledged when they began
	LoginsWithoutLine int // of those, the logins with no PledgeListed applied
}

// String is the one line the check logs. It holds counts only.
func (c powerplayCount) String() string {
	return fmt.Sprintf("live powerplay: lines=%d cases=%d power_agreed=%d rank_agreed=%d merits_agreed=%d rank_above_rule=%d rank_below_rule=%d pledged_logins=%d logins_without_line=%d",
		c.Lines, c.Cases, c.PowerAgreed, c.RankAgreed, c.MeritsAgreed, c.RankAboveRule, c.RankBelowRule, c.PledgedLogins, c.LoginsWithoutLine)
}

// failures returns what is wrong, in words of this test's own and counts;
// none when it passes.
func (c powerplayCount) failures() []string {
	var out []string
	if c.PowerAgreed != c.Cases {
		out = append(out, fmt.Sprintf("%d of %d Powerplay lines name another Power than the one held", c.Cases-c.PowerAgreed, c.Cases))
	}
	if c.RankAboveRule > 0 {
		out = append(out, fmt.Sprintf("%d Powerplay lines give a rank above the rule's for their merits", c.RankAboveRule))
	}
	return out
}

// checkPowerplayFolder reads the journal folder dir whole and checks it.
func checkPowerplayFolder(ctx context.Context, dir string) (powerplayCount, error) {
	batches, err := readFolder(ctx, dir)
	if err != nil {
		return powerplayCount{}, err
	}
	return checkPowerplay(batches), nil
}

// openLogin is a login whose lists have not arrived yet, while the check
// reads it.
type openLogin struct {
	pledged bool // the commander was held as pledged when the login began
	line    bool // a PledgeListed was applied during it
}

// checkPowerplay applies batches, oldest first, to a new State one event at
// a time. A PledgeListed is applied when the State, just after it, holds a
// pledge said by a line of its time: one the State did not apply, such as
// one of a Legacy file or one before any login, is no line of the count.
//
// A login begins at a Login the State applied, and ends at the
// LoginListsArrived that ends it while it is still arriving. A login the
// State stops waiting for in any other way, at a GameClosed or at the start
// of a new game's file, is cut off and not counted.
func checkPowerplay(batches []commander.Batch) powerplayCount {
	var c powerplayCount
	var open *openLogin
	s := commander.NewState()
	for _, b := range batches {
		events := b.Events
		b.Events = nil
		s.ApplyBatch(b) // the facts of the file, then its events one at a time
		if open != nil && !s.LoginArriving() {
			open = nil // cut off by the start of a new game's file
		}
		for _, e := range events {
			switch e := e.(type) {
			case commander.Login:
				s.Apply(e)
				open = nil
				if s.LoginArriving() {
					p := s.Pledge(e.At)
					open = &openLogin{pledged: p.Known == commander.KnownYes && p.Pledged}
				}
			case commander.PledgeListed:
				held := s.Pledge(e.At)
				s.Apply(e)
				game := s.Pledge(e.At)
				if game.Known != commander.KnownYes || !game.LineSaid || !game.Pledged || !game.At.Equal(e.At) {
					continue // not applied
				}
				c.judge(e, held)
				if open != nil {
					open.line = true
				}
			default:
				s.Apply(e)
				if open == nil || s.LoginArriving() {
					continue
				}
				if _, ended := e.(commander.LoginListsArrived); ended && open.pledged {
					c.PledgedLogins++
					if !open.line {
						c.LoginsWithoutLine++
					}
				}
				open = nil
			}
		}
	}
	return c
}

// judge counts one PledgeListed the State applied, against the pledge it held
// just before it.
func (c *powerplayCount) judge(line commander.PledgeListed, held commander.Pledge) {
	c.Lines++
	if line.Rank.Given && line.Merits.Given {
		switch rule := gamedata.PowerplayRankOf(line.Merits.Value); {
		case line.Rank.Value > rule:
			c.RankAboveRule++
		case line.Rank.Value < rule:
			c.RankBelowRule++
		}
	}
	if held.Known != commander.KnownYes || !held.Pledged || !held.Power.Given {
		return // no case: no pledge to a known Power was held
	}
	c.Cases++
	if line.Power.Given && line.Power.Value == held.Power.Value {
		c.PowerAgreed++
	}
	if line.Rank.Given && held.Rank.Given && line.Rank.Value == held.Rank.Value {
		c.RankAgreed++
	}
	if line.Merits.Given && held.Merits.Given && line.Merits.Value == held.Merits.Value {
		c.MeritsAgreed++
	}
}

// TestLivePowerplay runs the check of the pledge rules over the real journal
// folder. It passes when every case agrees on the Power and no line gives a
// rank above the rule's, and with no Powerplay line at all. It logs one line
// of counts, and on a failure counts only.
func TestLivePowerplay(t *testing.T) {
	dir := journalFolder(t)
	c, err := checkPowerplayFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	for _, f := range c.failures() {
		t.Error(f)
	}
}
