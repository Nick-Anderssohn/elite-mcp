package commander

import (
	"context"
	"testing"
	"time"
)

// The tests of the Tracker and its rules run on a source written here, which
// hands over events: no file is involved. Every name and value is made up.

// t0 is the time the made-up journals start at.
var t0 = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

// at returns t0 plus a number of minutes.
func at(minutes int) time.Time { return t0.Add(time.Duration(minutes) * time.Minute) }

// st returns the Stamp of at(minutes).
func st(minutes int) Stamp { return Stamp{At: at(minutes)} }

// The made-up values the builders below write.
const (
	pilot    = "Test Pilot"
	pilotFID = "F0000001"
	other    = "Other Pilot"
	otherFID = "F0000002"
)

// login returns a Login of the commander name with the account id fid.
func login(minutes int, name, fid string) Login {
	return Login{Stamp: st(minutes), AccountID: Some(fid), Name: name}
}

// loadedShip returns a GameLoaded aboard a Sidewinder of id 1, named
// "Made Up" with the ident "TP-01".
func loadedShip(minutes int, name, fid string, credits int64) GameLoaded {
	return GameLoaded{
		Stamp: st(minutes), AccountID: Some(fid), Name: name,
		Vessel: Some("SideWinder"), VesselName: Some("Sidewinder"),
		ShipID: Some(ShipID(1)), ShipName: Some("Made Up"), ShipIdent: Some("TP-01"),
		Credits: credits,
	}
}

// loadedIn returns a GameLoaded in a vessel that may not be a ship.
func loadedIn(minutes int, name, fid, vessel string, credits int64) GameLoaded {
	return GameLoaded{
		Stamp: st(minutes), AccountID: Some(fid), Name: name,
		Vessel: Some(vessel), Credits: credits,
	}
}

// locatedIn returns a Located in a system, in space, not docked.
func locatedIn(minutes int, system string) Located {
	return Located{Stamp: st(minutes), System: system, Body: Some(system), BodyType: Some("Star"),
		Docked: Some(false), OnFoot: Some(false)}
}

// locatedDocked returns a Located docked at a station.
func locatedDocked(minutes int, system, station, kind string) Located {
	return Located{Stamp: st(minutes), System: system, Body: Some(station), BodyType: Some("Station"),
		Docked: Some(true), StationName: Some(station), StationType: Some(kind), OnFoot: Some(false)}
}

// jumped returns a Jumped to a system.
func jumped(minutes int, system string) Jumped {
	return Jumped{Stamp: st(minutes), System: system, Body: Some(system), BodyType: Some("Star")}
}

// session returns the events of a whole login of the commander name aboard
// the default ship, in a system: the login block, with its lists.
func session(minutes int, name, fid, system string, credits int64) []Event {
	return []Event{
		login(minutes, name, fid),
		loadedShip(minutes, name, fid, credits),
		locatedIn(minutes+1, system),
		LoginListsArrived{Stamp: st(minutes + 1)},
		ShipSeen{Stamp: st(minutes + 1), TypeCode: "sidewinder", ShipID: 1,
			ShipName: Some("Made Up"), ShipIdent: Some("TP-01")},
	}
}

// fakeFile is one journal file of the fake source.
type fakeFile struct {
	ref        FileRef
	header     Header
	events     []Event
	extra      int // lines with no decoder, counted in the file's first batch
	dropped    int // lines that could not be decoded, counted in the first batch
	unreadable bool
	sent       int  // events handed over so far
	handed     bool // the file has been handed over
}

// file returns a journal file of part 1 started a number of days after t0,
// of the game version of today.
func file(days int, events ...Event) *fakeFile {
	return part(days, 1, events...)
}

// part returns a journal file of a given part.
func part(days, n int, events ...Event) *fakeFile {
	started := t0.AddDate(0, 0, days)
	return &fakeFile{
		ref:    FileRef{NameTime: started, Part: n},
		header: Header{Known: true, Started: started, GameVersion: "4.4.2.1", Part: n},
		events: events,
	}
}

// fakeSource hands over the events of its files as the journal reader
// would: the first Newer hands the newest file from its start, later ones
// what was added since and any newer file; Older hands the file before the
// oldest handed over, whole.
type fakeSource struct {
	files       []*fakeFile // oldest first
	status      SideFile[Status]
	modulePower SideFile[ModulePower]
	route       SideFile[Route]
	cargo       SideFile[CargoFile]
	market      SideFile[MarketFile]

	cur   int // the newest file handed over; -1 before the first call
	first int // the oldest file handed over

	newerCalls, olderCalls, statusCalls      int
	modulePowerCalls, routeCalls, cargoCalls int
	marketCalls                              int
	onNewer                                  func() // called at the end of each Newer, once it has handed over
	onOlder                                  func() // called at the end of each Older that hands over a file
}

// source returns a fake source over files, oldest first.
func source(files ...*fakeFile) *fakeSource {
	return &fakeSource{files: files, cur: -1, first: -1}
}

// add appends events to a file, as the game appends lines.
func (s *fakeSource) add(f *fakeFile, events ...Event) {
	f.events = append(f.events, events...)
}

func (s *fakeSource) Newer(ctx context.Context) ([]Batch, error) {
	s.newerCalls++
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var out []Batch
	if s.cur < 0 {
		s.cur = len(s.files) - 1
		s.first = s.cur
		out = append(out, s.batch(s.files[s.cur]))
	} else {
		if f := s.files[s.cur]; f.sent < len(f.events) {
			out = append(out, s.batch(f))
		}
		for s.cur < len(s.files)-1 {
			s.cur++
			out = append(out, s.batch(s.files[s.cur]))
		}
	}
	if s.onNewer != nil {
		s.onNewer()
	}
	return out, nil
}

func (s *fakeSource) Older(ctx context.Context) (Batch, bool, error) {
	s.olderCalls++
	if err := ctx.Err(); err != nil {
		return Batch{}, false, err
	}
	if s.cur < 0 {
		bs, err := s.Newer(ctx)
		return bs[0], true, err
	}
	if s.first == 0 {
		return Batch{}, false, nil
	}
	s.first--
	b := s.batch(s.files[s.first])
	if s.onOlder != nil {
		s.onOlder()
	}
	return b, true, nil
}

func (s *fakeSource) Status(ctx context.Context) (SideFile[Status], error) {
	s.statusCalls++
	if err := ctx.Err(); err != nil {
		return SideFile[Status]{}, err
	}
	return s.status, nil
}

func (s *fakeSource) ModulePower(ctx context.Context) (SideFile[ModulePower], error) {
	s.modulePowerCalls++
	if err := ctx.Err(); err != nil {
		return SideFile[ModulePower]{}, err
	}
	return s.modulePower, nil
}

func (s *fakeSource) Route(ctx context.Context) (SideFile[Route], error) {
	s.routeCalls++
	if err := ctx.Err(); err != nil {
		return SideFile[Route]{}, err
	}
	return s.route, nil
}

func (s *fakeSource) Cargo(ctx context.Context) (SideFile[CargoFile], error) {
	s.cargoCalls++
	if err := ctx.Err(); err != nil {
		return SideFile[CargoFile]{}, err
	}
	return s.cargo, nil
}

func (s *fakeSource) Market(ctx context.Context) (SideFile[MarketFile], error) {
	s.marketCalls++
	if err := ctx.Err(); err != nil {
		return SideFile[MarketFile]{}, err
	}
	return s.market, nil
}

// batch hands over what of a file has not been handed over yet.
func (s *fakeSource) batch(f *fakeFile) Batch {
	b := Batch{File: f.ref, Header: f.header}
	if f.unreadable {
		b.Unreadable = true
		f.handed = true
		return b
	}
	b.Events = append([]Event(nil), f.events[f.sent:]...)
	b.Lines = len(b.Events)
	if !f.handed {
		b.Lines += 1 + f.extra + f.dropped // the header, too
		b.Dropped = f.dropped
	}
	for _, e := range b.Events {
		if e.When().After(b.Newest) {
			b.Newest = e.When()
		}
	}
	f.sent = len(f.events)
	f.handed = true
	return b
}

// fixedNow returns a clock stopped at t.
func fixedNow(t time.Time) func() time.Time { return func() time.Time { return t } }

// status asks a Tracker for Status and fails the test on an error.
func status(t *testing.T, tr *Tracker) StatusView {
	t.Helper()
	v, err := tr.Status(t.Context())
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	return v
}

// place asks a Tracker for Place and fails the test on an error.
func place(t *testing.T, tr *Tracker) PlaceView {
	t.Helper()
	v, err := tr.Place(t.Context())
	if err != nil {
		t.Fatalf("Place: %v", err)
	}
	return v
}

// track returns a Tracker over src on a clock stopped at the end of the
// made-up journals' first day.
func track(src Source) *Tracker {
	return NewTracker(src, fixedNow(t0.Add(24*time.Hour)))
}

// applied returns a State with each event applied in order, in one file.
func applied(events ...Event) *State {
	s := NewState()
	s.ApplyBatch(Batch{File: FileRef{NameTime: t0, Part: 1},
		Header: Header{Known: true, GameVersion: "4.4.2.1", Part: 1}})
	for _, e := range events {
		s.Apply(e)
	}
	return s
}

// held returns the batches of files, oldest first, as a Tracker holds them.
func held(files ...*fakeFile) []Batch {
	src := source(files...)
	out := make([]Batch, len(files))
	for i, f := range files {
		out[i] = src.batch(f)
	}
	return out
}
