package commander

import (
	"reflect"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The engineers of these tests are the game's own, by their ids: 300100 is
// Felicity Farseer, 300160 Elvira Martuuk, 300180 The Dweller, 300200 Marco
// Qwent, and 300010 Bill Turner, whose row is in doubt. Every stage, rank and
// percentage is made up. 999999 is an id no table holds.
const (
	farseer   EngineerID = 300100
	martuuk   EngineerID = 300160
	dweller   EngineerID = 300180
	qwent     EngineerID = 300200
	turner    EngineerID = 300010
	madeUpEng EngineerID = 999999
)

// report returns an entry of a list, or the part of a single line, for an
// engineer: the stage and, when rank is above zero, the rank, and, when
// percent is not below zero, the percentage.
func report(id EngineerID, name, stage string, rank, percent int) EngineerReport {
	r := EngineerReport{ID: id, Name: Some(name)}
	if stage != "" {
		r.Stage = Some(stage)
	}
	if rank > 0 {
		r.Rank = Some(rank)
	}
	if percent >= 0 {
		r.RankProgress = Some(percent)
	}
	return r
}

// engineerList returns an EngineersListed of the entries given.
func engineerList(minutes int, entries ...EngineerReport) EngineersListed {
	return EngineersListed{Stamp: st(minutes), Engineers: entries}
}

// engineerLine returns an EngineerUpdated.
func engineerLine(minutes int, r EngineerReport) EngineerUpdated {
	return EngineerUpdated{Stamp: st(minutes), EngineerReport: r}
}

// withEngineers returns a State with a login of the default commander, then
// each event in order.
func withEngineers(events ...Event) *State {
	return applied(append([]Event{login(0, pilot, pilotFID)}, events...)...)
}

// standing returns the progress the State holds with an engineer, and fails
// the test when the journal has not named them.
func standing(t *testing.T, s *State, id EngineerID) EngineerStanding {
	t.Helper()
	e := s.Engineers()
	if e.Known != KnownYes {
		t.Fatalf("engineers not known: %v", e.Known)
	}
	got, named := e.Of(id)
	if !named {
		t.Fatalf("engineer %d is not named", id)
	}
	return got
}

// theLoginList is a login's list: Farseer unlocked at rank 3 and 62 percent,
// Martuuk unlocked at rank 5 and 0 percent, The Dweller known, Qwent
// invited.
func theLoginList(minutes int) EngineersListed {
	return engineerList(minutes,
		report(farseer, "Felicity Farseer", "Unlocked", 3, 62),
		report(martuuk, "Elvira Martuuk", "Unlocked", 5, 0),
		report(dweller, "The Dweller", "Known", 0, -1),
		report(qwent, "Marco Qwent", "Invited", 0, -1),
	)
}

func TestEngineerListReplacesEverything(t *testing.T) {
	s := withEngineers(
		theLoginList(1),
		engineerLine(2, report(turner, "Bill Turner", "Known", 0, -1)),
		engineerList(3,
			report(farseer, "Felicity Farseer", "Unlocked", 4, 10),
			report(qwent, "Marco Qwent", "Unlocked", 1, 0),
		),
	)
	e := s.Engineers()
	if e.Known != KnownYes || !e.ListedAt.Equal(at(3)) {
		t.Fatalf("engineers = %v listed at %v, want known, listed at %v", e.Known, e.ListedAt, at(3))
	}
	var ids []EngineerID
	for _, n := range e.Named {
		ids = append(ids, n.ID)
	}
	if want := []EngineerID{farseer, qwent}; !slices.Equal(ids, want) {
		t.Errorf("named = %v, want %v: the second list replaces everything", ids, want)
	}
	for _, id := range []EngineerID{martuuk, dweller, turner} {
		got, named := e.Of(id)
		if named || got.Stage != Some(StageNotMet) || got.Rank.Given || got.RankProgress.Given {
			t.Errorf("engineer %d, left out of the list = %+v, named %v; want not met", id, got, named)
		}
	}
	f := standing(t, s, farseer)
	if f.Stage != Some(StageUnlocked) || f.Rank != Some(4) || f.RankProgress != Some(10) ||
		!f.StageAt.Equal(at(3)) || !f.RankAt.Equal(at(3)) || !f.RankProgressAt.Equal(at(3)) {
		t.Errorf("Farseer = %+v, want the second list's", f)
	}
}

func TestEngineerSingleLineIsMerged(t *testing.T) {
	// The three shapes the game writes, and a line for an engineer the list
	// did not name.
	cases := []struct {
		name string
		line EngineerUpdated
		id   EngineerID
		want EngineerStanding // the parts compared: Stage, Rank, RankProgress and their times
	}{
		{
			name: "stage_alone",
			line: engineerLine(5, EngineerReport{ID: dweller, Name: Some("The Dweller"), Stage: Some("Invited")}),
			id:   dweller,
			want: EngineerStanding{Stage: Some(StageInvited), StageAt: at(5)},
		},
		{
			name: "stage_and_rank",
			line: engineerLine(5, EngineerReport{ID: qwent, Name: Some("Marco Qwent"), Stage: Some("Unlocked"), Rank: Some(1)}),
			id:   qwent,
			want: EngineerStanding{Stage: Some(StageUnlocked), StageAt: at(5), Rank: Some(1), RankAt: at(5)},
		},
		{
			name: "rank_alone",
			line: engineerLine(5, EngineerReport{ID: farseer, Name: Some("Felicity Farseer"), Rank: Some(4)}),
			id:   farseer,
			// The stage is the list's, kept with its time.
			want: EngineerStanding{Stage: Some(StageUnlocked), StageAt: at(1), Rank: Some(4), RankAt: at(5)},
		},
		{
			name: "engineer_not_held_is_added",
			line: engineerLine(5, EngineerReport{ID: turner, Name: Some("Bill Turner"), Stage: Some("Known")}),
			id:   turner,
			want: EngineerStanding{Stage: Some(StageKnown), StageAt: at(5)},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := withEngineers(theLoginList(1), tc.line)
			got := standing(t, s, tc.id)
			parts := func(e EngineerStanding) EngineerStanding {
				return EngineerStanding{Stage: e.Stage, StageAt: e.StageAt, Rank: e.Rank, RankAt: e.RankAt,
					RankProgress: e.RankProgress, RankProgressAt: e.RankProgressAt}
			}
			if !reflect.DeepEqual(parts(got), tc.want) {
				t.Errorf("after the line = %+v\nwant %+v", parts(got), tc.want)
			}
			// Every other engineer is as the list left them.
			list := withEngineers(theLoginList(1))
			for _, before := range list.Engineers().Named {
				if before.ID == tc.id {
					continue
				}
				if after := standing(t, s, before.ID); !reflect.DeepEqual(after, before) {
					t.Errorf("engineer %d changed: %+v, want %+v", before.ID, after, before)
				}
			}
			if n := len(s.Engineers().Named); n != len(list.Engineers().Named)+boolInt(tc.id == turner) {
				t.Errorf("%d engineers named, want one more only for an engineer not held", n)
			}
			if got.Name != tc.line.Name || !got.InTable {
				t.Errorf("name %v in table %v, want the line's name and the table's row", got.Name, got.InTable)
			}
		})
	}

	t.Run("a_line_that_gives_nothing_keeps_everything", func(t *testing.T) {
		before := standing(t, withEngineers(theLoginList(1)), farseer)
		after := standing(t, withEngineers(theLoginList(1), engineerLine(5, EngineerReport{ID: farseer})), farseer)
		if !reflect.DeepEqual(after, before) {
			t.Errorf("after a line with the id alone = %+v, want %+v", after, before)
		}
	})
}

// boolInt is 1 for true and 0 for false.
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestRankProgressIsAsOfTheList(t *testing.T) {
	t.Run("from_the_list", func(t *testing.T) {
		s := withEngineers(theLoginList(1))
		f, m := standing(t, s, farseer), standing(t, s, martuuk)
		if f.RankProgress != Some(62) || !f.RankProgressAt.Equal(at(1)) {
			t.Errorf("Farseer = %+v, want 62 percent as of the list", f)
		}
		if m.RankProgress != Some(0) || !m.RankProgressAt.Equal(at(1)) {
			t.Errorf("Martuuk = %+v, want 0 percent as of the list: zero is a figure", m)
		}
		if d := standing(t, s, dweller); d.Rank.Given || d.RankProgress.Given || !d.RankProgressAt.IsZero() {
			t.Errorf("The Dweller, known = %+v, want no rank and no percentage", d)
		}
	})
	t.Run("kept_while_the_rank_is_unchanged", func(t *testing.T) {
		s := withEngineers(theLoginList(1),
			engineerLine(5, EngineerReport{ID: farseer, Stage: Some("Unlocked")}),
			engineerLine(6, EngineerReport{ID: farseer, Rank: Some(3)}),
		)
		f := standing(t, s, farseer)
		if f.RankProgress != Some(62) || !f.RankProgressAt.Equal(at(1)) || f.Rank != Some(3) || !f.RankAt.Equal(at(6)) {
			t.Errorf("Farseer = %+v, want 62 percent as of the list, rank 3 as of the line", f)
		}
	})
	t.Run("not_known_once_the_rank_changes", func(t *testing.T) {
		s := withEngineers(theLoginList(1), engineerLine(5, EngineerReport{ID: farseer, Rank: Some(4)}))
		f := standing(t, s, farseer)
		if f.RankProgress.Given || !f.RankProgressAt.IsZero() || f.Rank != Some(4) {
			t.Errorf("Farseer after a rank-up = %+v, want rank 4 and the percentage not known", f)
		}
		// A later line that leaves the rank as it was does not bring it back.
		s.Apply(engineerLine(6, EngineerReport{ID: farseer, Stage: Some("Unlocked"), Rank: Some(4)}))
		if f := standing(t, s, farseer); f.RankProgress.Given {
			t.Errorf("after a line with the same rank = %+v, want the percentage still not known", f)
		}
		// The next list gives it again.
		s.Apply(engineerList(9, report(farseer, "Felicity Farseer", "Unlocked", 4, 5)))
		if f := standing(t, s, farseer); f.RankProgress != Some(5) || !f.RankProgressAt.Equal(at(9)) {
			t.Errorf("after the next list = %+v, want 5 percent as of it", f)
		}
	})
	t.Run("given_by_a_single_line", func(t *testing.T) {
		s := withEngineers(theLoginList(1),
			engineerLine(5, EngineerReport{ID: farseer, Rank: Some(3), RankProgress: Some(70)}),
		)
		if f := standing(t, s, farseer); f.RankProgress != Some(70) || !f.RankProgressAt.Equal(at(5)) {
			t.Errorf("Farseer = %+v, want 70 percent as of the line", f)
		}
		s.Apply(engineerLine(6, EngineerReport{ID: farseer, Rank: Some(4), RankProgress: Some(0)}))
		if f := standing(t, s, farseer); f.RankProgress != Some(0) || !f.RankProgressAt.Equal(at(6)) || f.Rank != Some(4) {
			t.Errorf("Farseer after a rank-up with a percentage = %+v, want rank 4 at 0 percent as of the line", f)
		}
	})
}

func TestUnknownEngineerStageIsKept(t *testing.T) {
	s := withEngineers(
		engineerList(1, report(farseer, "Felicity Farseer", "Unlocked", 3, 62), report(dweller, "The Dweller", "Befriended", 0, -1)),
		engineerLine(2, EngineerReport{ID: qwent, Stage: Some("ACQUAINTED")}),
		engineerLine(3, EngineerReport{ID: martuuk, Stage: Some("Shunned")}),
	)
	d, q, m := standing(t, s, dweller), standing(t, s, qwent), standing(t, s, martuuk)
	if d.Stage != Some(EngineerStage("befriended")) || d.Stage.Value.InList() {
		t.Errorf("The Dweller = %+v, want the game's word in lower case, not in the list", d.Stage)
	}
	if q.Stage != Some(StageAcquainted) || !q.Stage.Value.InList() {
		t.Errorf("Qwent = %+v, want acquainted: the word is lowered", q.Stage)
	}
	if m.Stage != Some(EngineerStage("shunned")) {
		t.Errorf("Martuuk = %+v, want the single line's word kept", m.Stage)
	}
	w := EngineerWarnings(s.Engineers().Named, nil)
	if want := []Warning{{Kind: WarnEngineerStageUnknown, Count: 2}}; !reflect.DeepEqual(w, want) {
		t.Errorf("warnings = %+v, want %+v", w, want)
	}
}

func TestEngineerInNoTable(t *testing.T) {
	s := withEngineers(
		engineerList(1, report(farseer, "Felicity Farseer", "Unlocked", 3, 62), report(madeUpEng, "Made Up Engineer", "Known", 0, -1)),
		engineerLine(2, EngineerReport{ID: madeUpEng, Stage: Some("Unlocked"), Rank: Some(2)}),
	)
	got := standing(t, s, madeUpEng)
	if got.InTable || got.Engineer != (gamedata.Engineer{ID: madeUpEng}) || got.Name != Some("Made Up Engineer") ||
		got.Stage != Some(StageUnlocked) || got.Rank != Some(2) {
		t.Errorf("an engineer in no table = %+v, want kept, by the journal's name, with the line merged", got)
	}
	if f := standing(t, s, farseer); !f.InTable || f.Engineer.Name != "Felicity Farseer" || f.Engineer.System == "" {
		t.Errorf("Farseer = %+v, want the table's row", f)
	}
	w := EngineerWarnings(s.Engineers().Named, nil)
	if want := []Warning{{Kind: WarnEngineerNotInTable, Count: 1}}; !reflect.DeepEqual(w, want) {
		t.Errorf("warnings = %+v, want %+v", w, want)
	}
	if got, named := s.Engineers().Of(madeUpEng + 1); named || got.InTable || got.Stage != Some(StageNotMet) {
		t.Errorf("an id neither named nor in a table = %+v, named %v; want not met", got, named)
	}
}

func TestEngineerWarnings(t *testing.T) {
	bill, _ := gamedata.EngineerByID(turner)
	felicity, _ := gamedata.EngineerByID(farseer)
	if bill.Unsure == "" || felicity.Unsure != "" {
		t.Fatalf("the table's rows: Bill Turner unsure %q, Felicity Farseer unsure %q; want only the first in doubt", bill.Unsure, felicity.Unsure)
	}
	var doubtful, sure gamedata.EngineerOffer
	for _, o := range gamedata.OffersOf(turner) {
		if o.Unsure != "" && doubtful.Unsure == "" {
			doubtful = o
		}
	}
	sure = gamedata.OffersOf(farseer)[0]
	if doubtful.Unsure == "" || sure.Unsure != "" {
		t.Fatalf("the offers: %+v and %+v; want one in doubt and one not", doubtful, sure)
	}
	// The engineer whose row is in doubt comes first, so that the order
	// checked is the warnings', not the progress': counts first.
	progress := []EngineerStanding{
		{ID: turner, Engineer: bill, InTable: true, Stage: Some(StageInvited)},
		{ID: madeUpEng, Engineer: gamedata.Engineer{ID: madeUpEng}, Stage: Some(EngineerStage("befriended"))},
		{ID: farseer, Engineer: felicity, InTable: true, Stage: Some(StageUnlocked)},
	}
	got := EngineerWarnings(progress, []gamedata.EngineerOffer{sure, doubtful})
	want := []Warning{
		{Kind: WarnEngineerNotInTable, Count: 1},
		{Kind: WarnEngineerStageUnknown, Count: 1},
		{Kind: WarnEngineerUnsure, Engineer: turner, Reason: bill.Unsure},
		{Kind: WarnOfferUnsure, Engineer: turner, Group: doubtful.Group, Reason: doubtful.Unsure},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("warnings = %+v\nwant %+v", got, want)
	}
	if got := EngineerWarnings(progress[2:], []gamedata.EngineerOffer{sure}); got != nil {
		t.Errorf("warnings of what is not in doubt = %+v, want none", got)
	}
}

func TestEngineersAreKeptByCommander(t *testing.T) {
	s := applied(
		login(0, pilot, pilotFID), theLoginList(1),
		login(2, other, otherFID), engineerList(3, report(farseer, "Felicity Farseer", "Unlocked", 5, 0)),
		engineerLine(4, EngineerReport{ID: dweller, Stage: Some("Unlocked"), Rank: Some(2)}),
		login(5, pilot, pilotFID),
	)
	if f := standing(t, s, farseer); f.Rank != Some(3) || f.RankProgress != Some(62) {
		t.Errorf("Farseer of the first commander = %+v, want rank 3 at 62 percent: the other's list is not theirs", f)
	}
	if d := standing(t, s, dweller); d.Stage != Some(StageKnown) || d.Rank.Given {
		t.Errorf("The Dweller of the first commander = %+v, want known: the other's line is not theirs", d)
	}
	if e := s.Engineers(); !e.ListedAt.Equal(at(1)) {
		t.Errorf("listed at %v, want the first commander's list at %v", e.ListedAt, at(1))
	}
	s.Apply(login(6, other, otherFID))
	if d := standing(t, s, dweller); d.Rank != Some(2) {
		t.Errorf("The Dweller of the other commander = %+v, want rank 2", d)
	}
	if s := applied(theLoginList(0), login(1, pilot, pilotFID)); s.Engineers().Known == KnownYes {
		t.Error("a list before any login was applied")
	}
}

func TestStateGivesTheRankBeforeALine(t *testing.T) {
	// A replay drives the State one event at a time and reads the rank the
	// player had with an engineer just before a later line, such as a roll.
	events := []Event{
		login(0, pilot, pilotFID),
		theLoginList(1),
		engineerLine(2, EngineerReport{ID: farseer, Rank: Some(4)}),
		ModuleEngineered{Stamp: st(3), Slot: "FrameShiftDrive", Module: "int_hyperdrive_size5_class5",
			Engineering: Engineering{EngineerID: Some(farseer), Level: Some(4)}},
		engineerLine(4, EngineerReport{ID: farseer, Rank: Some(5)}),
		ModuleEngineered{Stamp: st(5), Slot: "FrameShiftDrive", Module: "int_hyperdrive_size5_class5",
			Engineering: Engineering{EngineerID: Some(farseer), Level: Some(5)}},
	}
	s := applied()
	var before []int
	for _, e := range events {
		if roll, ok := e.(ModuleEngineered); ok {
			got, _ := s.Engineers().Of(roll.Engineering.EngineerID.Value)
			before = append(before, got.Rank.Value)
		}
		s.Apply(e)
	}
	if want := []int{4, 5}; !slices.Equal(before, want) {
		t.Errorf("the rank just before each roll = %v, want %v", before, want)
	}
	// Just before the first line, the State knows nothing of engineers.
	if e := applied(login(0, pilot, pilotFID)).Engineers(); e.Known == KnownYes || e.Named != nil {
		t.Errorf("before any list = %+v, want not known", e)
	}
}

func TestEngineersView(t *testing.T) {
	t.Run("not_known", func(t *testing.T) {
		if e := NewState().Engineers(); e.Known != NotInJournals || e.Named != nil {
			t.Errorf("no commander: %+v, want not in the journals", e)
		}
		arriving := withEngineers(engineerLine(1, EngineerReport{ID: farseer, Rank: Some(3)}))
		if e := arriving.Engineers(); e.Known != NotWrittenYet || e.Named != nil {
			t.Errorf("a login still arriving with no list: %+v, want not written yet", e)
		}
		if got, named := arriving.Engineers().Of(farseer); named || got.Stage.Given {
			t.Errorf("Of with no list = %+v, named %v; want no stage", got, named)
		}
		if e := withEngineers(LoginListsArrived{Stamp: st(1)}).Engineers(); e.Known != NotInJournals {
			t.Errorf("a login whose lists arrived with no engineers: %v, want not in the journals", e.Known)
		}
	})
	t.Run("in_id_order", func(t *testing.T) {
		e := withEngineers(engineerList(1,
			report(qwent, "Marco Qwent", "Invited", 0, -1),
			report(farseer, "Felicity Farseer", "Known", 0, -1),
			report(turner, "Bill Turner", "Known", 0, -1),
		)).Engineers()
		var ids []EngineerID
		for _, n := range e.Named {
			ids = append(ids, n.ID)
		}
		if want := []EngineerID{turner, farseer, qwent}; !slices.Equal(ids, want) {
			t.Errorf("order = %v, want %v", ids, want)
		}
	})
	t.Run("an_empty_list_is_a_list", func(t *testing.T) {
		e := withEngineers(theLoginList(1), engineerList(2)).Engineers()
		if e.Known != KnownYes || len(e.Named) != 0 || !e.ListedAt.Equal(at(2)) {
			t.Errorf("after an empty list = %+v, want known and no engineer met", e)
		}
	})
	t.Run("a_copy", func(t *testing.T) {
		s := withEngineers(theLoginList(1))
		e := s.Engineers()
		e.Named[0].Rank = Some(1)
		if f := standing(t, s, e.Named[0].ID); f.Rank == Some(1) {
			t.Error("changing a copy changed the state")
		}
	})
}

func TestEngineerStages(t *testing.T) {
	want := []EngineerStage{"not_met", "known", "invited", "acquainted", "unlocked", "barred"}
	got := AllEngineerStages()
	if !slices.Equal(got, want) {
		t.Errorf("stages = %v, want %v", got, want)
	}
	got[0] = "changed"
	if AllEngineerStages()[0] != StageNotMet {
		t.Error("changing the slice returned changed the list")
	}
	for _, s := range want {
		if !s.InList() {
			t.Errorf("%s is not in the list", s)
		}
	}
	if EngineerStage("Unlocked").InList() || EngineerStage("").InList() {
		t.Error("a stage not in lower case, or empty, is in the list")
	}
	if MaxNamedEngineers != 5 {
		t.Errorf("MaxNamedEngineers = %d, want 5", MaxNamedEngineers)
	}
}

func TestTrackerEngineers(t *testing.T) {
	older := file(0, append(session(0, pilot, pilotFID, "Sol", 1000), engineerList(1, report(farseer, "Felicity Farseer", "Known", 0, -1)))...)
	newest := file(1, login(1440, pilot, pilotFID), theLoginList(1440),
		loadedIn(1440, pilot, pilotFID, "FlightSuit", 2000),
		engineerLine(1450, EngineerReport{ID: qwent, Name: Some("Marco Qwent"), Stage: Some("Unlocked"), Rank: Some(1)}))
	src := source(older, newest)
	tr := track(src)
	v, err := tr.Engineers(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if v.Counts.FilesWalked != 1 || src.olderCalls != 0 {
		t.Errorf("walked %d files and asked for %d older, want the newest alone: the list comes with every login", v.Counts.FilesWalked, src.olderCalls)
	}
	if src.statusCalls+src.modulePowerCalls+src.routeCalls+src.cargoCalls != 0 {
		t.Error("the engineers question read a side file")
	}
	e := v.Engineers
	if e.Known != KnownYes || !e.ListedAt.Equal(at(1440)) || len(e.Named) != 4 {
		t.Fatalf("engineers = %+v, want the newest login's list", e)
	}
	if q, _ := e.Of(qwent); q.Stage != Some(StageUnlocked) || q.Rank != Some(1) || !q.StageAt.Equal(at(1450)) {
		t.Errorf("Qwent = %+v, want unlocked at rank 1 by the line after the list", q)
	}
	if f, _ := e.Of(farseer); f.Rank != Some(3) {
		t.Errorf("Farseer = %+v, want the newest list's rank 3", f)
	}
	for _, w := range v.Warnings {
		switch w.Kind {
		case WarnEngineerNotInTable, WarnEngineerStageUnknown, WarnEngineerUnsure, WarnOfferUnsure:
			t.Errorf("the view carries an engineer warning %+v; the answer adds those", w)
		}
	}

	// Asked again after a new line: the copy handed out before is not
	// changed.
	src.add(newest, engineerLine(1460, EngineerReport{ID: farseer, Rank: Some(4)}))
	again, err := tr.Engineers(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	f, _ := again.Engineers.Of(farseer)
	if was, _ := e.Of(farseer); f.Rank != Some(4) || f.RankProgress.Given || was.Rank != Some(3) || was.RankProgress != Some(62) {
		t.Errorf("Farseer now %+v, before %+v; want rank 4 with no percentage, and the old copy unchanged", f, was)
	}
}
