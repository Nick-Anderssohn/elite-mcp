package livecheck

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The live check of the vessel rule, gamedata.VesselKindOf, against every
// login block of a journal folder. The game writes a ship login's loadout
// after the block's lists, so a block whose vessel the rule calls a ship
// should hold a Loadout line, and a block whose vessel is a suit, an SRV, a
// taxi or a fighter should hold none.
//
// It reads the event names of the raw lines, as the guard reads its keys,
// so it needs no decoder.

// The event names the comparison reads.
const (
	eventLoadGame  = "LoadGame"  // starts a login block, and names its vessel under vesselKey
	eventCommander = "Commander" // the first line of the next login
	eventMissions  = "Missions"  // the block's lists have arrived
	eventLoadout   = "Loadout"   // the ship's loadout
	vesselKey      = "Ship"      // LoadGame's key for the vessel's code
)

// endsABlock are the lines by which the player boards or leaves a vessel or
// changes ship. The game writes a loadout again when the player boards the
// ship, so a Loadout after one of these does not belong to the login.
var endsABlock = []string{
	"Embark", "Disembark", "LaunchSRV", "DockSRV", "LaunchFighter", "DockFighter",
	"ShipyardSwap", "ShipyardNew",
}

// vesselCount is what the comparison found, in counts.
type vesselCount struct {
	Logins             int // login blocks
	Ships              int // decided blocks whose vessel the rule calls a ship
	NotShips           int // decided blocks whose vessel it does not
	ShipWithoutLoadout int // ship blocks that hold no loadout: a mismatch
	OtherWithLoadout   int // other blocks that hold one: a mismatch
	SetAside           int // blocks whose lists never arrived
	Unreadable         int // journal files that could not be read
}

// String is the one line the live vessel check logs. It holds counts only.
func (c vesselCount) String() string {
	return fmt.Sprintf("live vessels: logins=%d ships=%d not_ships=%d ship_logins_without_loadout=%d other_logins_with_loadout=%d set_aside=%d",
		c.Logins, c.Ships, c.NotShips, c.ShipWithoutLoadout, c.OtherWithLoadout, c.SetAside)
}

// add adds the counts of d to c.
func (c *vesselCount) add(d vesselCount) {
	c.Logins += d.Logins
	c.Ships += d.Ships
	c.NotShips += d.NotShips
	c.ShipWithoutLoadout += d.ShipWithoutLoadout
	c.OtherWithLoadout += d.OtherWithLoadout
	c.SetAside += d.SetAside
	c.Unreadable += d.Unreadable
}

// compareVessels runs the comparison over every journal file of dir. A block
// never spans two files, so the files are taken one at a time, in any order.
func compareVessels(dir string) (vesselCount, error) {
	files, unreadable, err := rawJournals(dir)
	if err != nil {
		return vesselCount{}, err
	}
	c := vesselCount{Unreadable: unreadable}
	for _, data := range files {
		c.add(vesselsOfFile(data))
	}
	return c, nil
}

// vesselBlock is one login block while it is read.
type vesselBlock struct {
	ship    bool // the rule calls the block's vessel a ship
	arrived bool // the block's Missions line has been read
}

// vesselsOfFile runs the comparison over one journal file.
//
// A block starts at a LoadGame line. Until its Missions line, another login
// (a Commander or LoadGame line) or the end of the file sets it aside: its
// lists never arrived. After its Missions line, the first of these decides
// it: a Loadout line, and the block holds one; a line of endsABlock, another
// login or the end of the file, and the block holds none.
func vesselsOfFile(data []byte) vesselCount {
	var c vesselCount
	var open *vesselBlock
	decide := func(holdsLoadout bool) {
		switch {
		case !open.arrived:
			c.SetAside++
		case open.ship:
			c.Ships++
			if !holdsLoadout {
				c.ShipWithoutLoadout++
			}
		default:
			c.NotShips++
			if holdsLoadout {
				c.OtherWithLoadout++
			}
		}
		open = nil
	}
	for _, line := range rawLines(data) {
		switch line.event {
		case eventCommander, eventLoadGame:
			if open != nil {
				decide(false)
			}
			if line.event == eventLoadGame {
				c.Logins++
				open = &vesselBlock{ship: gamedata.VesselKindOf(line.vessel) == gamedata.VesselShip}
			}
		case eventMissions:
			if open != nil {
				open.arrived = true
			}
		case eventLoadout:
			if open != nil && open.arrived {
				decide(true)
			}
		default:
			if open != nil && open.arrived && slices.Contains(endsABlock, line.event) {
				decide(false)
			}
		}
	}
	if open != nil {
		decide(false)
	}
	return c
}

// rawLine is what the comparison reads of one raw line: its event name, and
// for a LoadGame line the vessel's code.
type rawLine struct {
	event  string
	vessel string
}

// rawLines reads the event name of each line of a journal file that is a
// JSON object with one, in order, and the vessel of each LoadGame line. A
// line that is not is skipped.
func rawLines(data []byte) []rawLine {
	data = bytes.TrimPrefix(data, byteOrderMark)
	var out []rawLine
	for line := range bytes.SplitSeq(data, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		var fields map[string]json.RawMessage
		if json.Unmarshal(line, &fields) != nil {
			continue
		}
		event := stringOf(fields["event"])
		if event == "" {
			continue
		}
		l := rawLine{event: event}
		if event == eventLoadGame {
			l.vessel = stringOf(fields[vesselKey])
		}
		out = append(out, l)
	}
	return out
}

// TestLiveVessels runs the vessel comparison over the real journal folder.
// It passes when no file was unreadable, neither kind of mismatch was found,
// and at least one block was decided. It logs one line of counts.
func TestLiveVessels(t *testing.T) {
	dir := journalFolder(t)
	c, err := compareVessels(dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	if c.Unreadable > 0 {
		t.Errorf("%d journal files could not be read", c.Unreadable)
	}
	if c.ShipWithoutLoadout > 0 {
		t.Errorf("%d logins the vessel rule calls a ship hold no loadout", c.ShipWithoutLoadout)
	}
	if c.OtherWithLoadout > 0 {
		t.Errorf("%d logins the vessel rule does not call a ship hold a loadout", c.OtherWithLoadout)
	}
	if c.Ships+c.NotShips == 0 {
		t.Error("no login was decided, so the rule was not tested")
	}
}
