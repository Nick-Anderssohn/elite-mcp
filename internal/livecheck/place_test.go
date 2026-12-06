package livecheck

import (
	"context"
	"fmt"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The live check of the place rules: the system the State holds at the end
// of a commander's session should be the system the game gives at that
// commander's next login. It replays a journal folder through
// commander.State, the one implementation of the rules, one event at a time,
// and looks at the place held just before each login's Location line.

// fleetCarrierType is the game's station type of a fleet carrier. A carrier
// can jump while the player is away, so a session that ended docked at one
// is set aside.
const fleetCarrierType = "FleetCarrier"

// placeCount is what the comparison found, in counts.
type placeCount struct {
	Cases        int // logins of a commander whose place was held, not set aside
	Matched      int // cases whose system held equals the login's
	SetAside     int // logins whose session before ended docked at a fleet carrier
	DockedAgreed int // cases whose docked held equals the login's; reported, not asserted
	OnFootAgreed int // cases whose on foot held equals the login's; reported, not asserted
}

// String is the one line the live place check logs. It holds counts only.
func (c placeCount) String() string {
	return fmt.Sprintf("live place: cases=%d matched=%d set_aside=%d docked_agreed=%d on_foot_agreed=%d",
		c.Cases, c.Matched, c.SetAside, c.DockedAgreed, c.OnFootAgreed)
}

// comparePlace reads the journal folder dir whole and runs the comparison
// over it.
func comparePlace(ctx context.Context, dir string) (placeCount, error) {
	batches, err := readFolder(ctx, dir)
	if err != nil {
		return placeCount{}, err
	}
	return replayPlace(batches), nil
}

// replayPlace applies batches, oldest first, to a new State one event at a
// time. A case is the first Location line after a Login, for a commander
// whose place the State already held: the place held just before the line
// is compared with the line. A line the State did not apply, such as one of
// a Legacy file, is no case: after applying it, the State does not place
// the player in its system at its time.
func replayPlace(batches []commander.Batch) placeCount {
	var c placeCount
	s := commander.NewState()
	afterLogin := false
	for _, b := range batches {
		events := b.Events
		b.Events = nil
		s.ApplyBatch(b) // the facts of the file, then its events one at a time
		for _, e := range events {
			loc, isLocated := e.(commander.Located)
			if !isLocated || !afterLogin {
				s.Apply(e)
				if _, ok := e.(commander.Login); ok {
					afterLogin = true
				}
				continue
			}
			afterLogin = false
			before := s.Place()
			s.Apply(e)
			if after := s.Place(); after.Known != commander.KnownYes || after.System != loc.System || !after.SeenAt.Equal(loc.At) {
				continue // not applied
			}
			c.judge(before, loc)
		}
	}
	return c
}

// judge counts one login's Location line against the place held before it.
func (c *placeCount) judge(before commander.Place, loc commander.Located) {
	switch {
	case before.Known != commander.KnownYes:
		return // the commander's first login: nothing was held
	case before.Docked && before.StationType == fleetCarrierType:
		c.SetAside++
		return
	}
	c.Cases++
	if before.System == loc.System {
		c.Matched++
	}
	if before.Docked == (loc.Docked.Given && loc.Docked.Value) {
		c.DockedAgreed++
	}
	if before.OnFoot == (loc.OnFoot.Given && loc.OnFoot.Value) {
		c.OnFootAgreed++
	}
}

// TestLivePlace runs the place comparison over the real journal folder. It
// passes when every case matches and there is at least one. It logs one
// line of counts.
func TestLivePlace(t *testing.T) {
	dir := journalFolder(t)
	c, err := comparePlace(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	if c.Cases == 0 {
		t.Error("no login followed an earlier session of its commander, so the place rules were not tested")
	}
	if c.Matched != c.Cases {
		t.Errorf("%d of %d logins give another system than the one held at the end of the session before", c.Cases-c.Matched, c.Cases)
	}
}
