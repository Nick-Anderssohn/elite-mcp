package commander

import (
	"reflect"
	"slices"
	"testing"
)

// engineeringInputs asks a Tracker for EngineeringInputs and fails the test
// on an error.
func engineeringInputs(t *testing.T, tr *Tracker) EngineeringInputsView {
	t.Helper()
	v, err := tr.EngineeringInputs(t.Context())
	if err != nil {
		t.Fatalf("EngineeringInputs: %v", err)
	}
	return v
}

// sideFileCalls is how many side files a fake source was asked for.
func sideFileCalls(src *fakeSource) int {
	return src.statusCalls + src.modulePowerCalls + src.routeCalls + src.cargoCalls + src.marketCalls
}

func TestEngineeringInputsComeFromOneSnapshot(t *testing.T) {
	t.Run("all_three_parts", func(t *testing.T) {
		files := func() []*fakeFile {
			return []*fakeFile{
				file(0, aboard(listed(2, amt("iron", 10), amt("arsenic", 4)), theLoginList(2))...),
			}
		}

		// Its needs are those of the three questions it joins, each once.
		var names []string
		for _, n := range engineeringInputsNeeds {
			names = append(names, n.Name)
		}
		var want []string
		for _, l := range [][]Need{loadoutNeeds, materialsNeeds, engineersNeeds} {
			for _, n := range l {
				if !slices.Contains(want, n.Name) {
					want = append(want, n.Name)
				}
			}
		}
		if !slices.Equal(names, want) {
			t.Errorf("needs = %q, want those of the loadout, the materials and the engineers: %q", names, want)
		}

		src := source(files()...)
		tr := track(src)
		// The game writes a roll, with what it spent and a new rank, while
		// the call reads: once the newest file has been handed over.
		wrote := false
		src.onNewer = func() {
			if wrote {
				return
			}
			wrote = true
			src.add(src.files[0],
				roll(10, Engineering{Engineer: Some(felicity), EngineerID: Some(felicityID), BlueprintID: Some(fsdLongRangeG5),
					BlueprintName: Some("FSD_LongRange"), Level: Some(5), Quality: Some(0.2)}),
				changed(10, amt("iron", -3)),
				engineerLine(10, EngineerReport{ID: farseer, Rank: Some(5)}),
			)
		}
		v := engineeringInputs(t, tr)
		if sideFileCalls(src) != 0 {
			t.Error("the question read a side file")
		}
		if v.Loadout.Known != KnownYes || v.Materials.Known != KnownYes || v.Engineers.Known != KnownYes || v.Ship.Known != KnownYes {
			t.Fatalf("loadout %v, materials %v, engineers %v, ship %v; want all four known",
				v.Loadout.Known, v.Materials.Known, v.Engineers.Known, v.Ship.Known)
		}

		// Each part is what its own question gives, over the same files.
		alone := track(source(files()...))
		lv := loadout(t, alone)
		if !reflect.DeepEqual(v.Loadout, lv.Loadout) || !reflect.DeepEqual(v.Ship, lv.Ship) {
			t.Errorf("loadout\n got %+v\nwant %+v", v.Loadout, lv.Loadout)
		}
		mv, err := alone.Materials(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(v.Materials, mv.Materials) {
			t.Errorf("materials\n got %+v\nwant %+v", v.Materials, mv.Materials)
		}
		ev, err := alone.Engineers(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(v.Engineers, ev.Engineers) {
			t.Errorf("engineers\n got %+v\nwant %+v", v.Engineers, ev.Engineers)
		}

		// The lines written during the call are in none of the three parts.
		grade, iron, rank := partsOf(t, v)
		if grade != 4 || iron != 10 || rank != 3 {
			t.Errorf("grade %d, iron %d, Farseer's rank %d; want 4, 10 and 3: every part from before the roll", grade, iron, rank)
		}
		// The next call has them in all three.
		again := engineeringInputs(t, tr)
		grade, iron, rank = partsOf(t, again)
		if grade != 5 || iron != 7 || rank != 5 {
			t.Errorf("grade %d, iron %d, Farseer's rank %d; want 5, 7 and 5: every part from after the roll", grade, iron, rank)
		}
		// The copy handed out before is not changed.
		if grade, iron, rank = partsOf(t, v); grade != 4 || iron != 10 || rank != 3 {
			t.Errorf("the first view changed: grade %d, iron %d, rank %d", grade, iron, rank)
		}
	})

	t.Run("loadout_not_known", func(t *testing.T) {
		// A login aboard a ship whose loadout no line gives, in any file.
		older := file(0, session(0, pilot, pilotFID, "Sol", 1000)[:4]...)
		newest := file(1, login(1440, pilot, pilotFID), loadedShip(1440, pilot, pilotFID, 2000),
			listed(1441, amt("iron", 10)), theLoginList(1441), LoginListsArrived{Stamp: st(1441)})
		src := source(older, newest)
		v := engineeringInputs(t, track(src))
		if v.Loadout.Known != NotInJournals || len(v.Loadout.Modules) != 0 {
			t.Errorf("loadout = %+v, want not in any journal file", v.Loadout)
		}
		if v.Counts.FilesWalked != 2 {
			t.Errorf("walked %d files, want both: the loadout is a need", v.Counts.FilesWalked)
		}
		if v.Ship.Known != KnownYes || v.Materials.Known != KnownYes || v.Engineers.Known != KnownYes {
			t.Errorf("ship %v, materials %v, engineers %v; want each known", v.Ship.Known, v.Materials.Known, v.Engineers.Known)
		}
		if v.Materials.Holding("iron").Count != 10 || len(v.Engineers.Named) != 4 {
			t.Errorf("materials %+v, engineers %+v; want the newest login's lists", v.Materials, v.Engineers)
		}
	})

	t.Run("no_engineer_list", func(t *testing.T) {
		src := source(file(0, aboard(listed(2, amt("iron", 10)))...))
		v := engineeringInputs(t, track(src))
		if v.Engineers.Known == KnownYes || v.Engineers.Known == 0 || len(v.Engineers.Named) != 0 {
			t.Errorf("engineers = %+v, want not known, with a reason", v.Engineers)
		}
		if v.Loadout.Known != KnownYes || v.Materials.Known != KnownYes {
			t.Errorf("loadout %v, materials %v; want both known", v.Loadout.Known, v.Materials.Known)
		}
		if _, named := v.Engineers.Of(farseer); named {
			t.Error("an engineer is named with no list held")
		}
	})
}

// sideFileWarningKinds are the warning kinds that come of a side file or of
// the loadout's own figures. EngineeringInputs reads no side file and adds no
// warning of the loadout, so its view never carries one of them; statetools'
// largest engineering_plan answer leaves them out for that reason.
var sideFileWarningKinds = []WarningKind{
	WarnSideFileNotReady, WarnSideFileOfAnotherCommander, WarnFiguresOlderThanModules,
	WarnPowerDrawStale, WarnRoutePlottedElsewhere, WarnCargoFileOfTheSRV,
	WarnLegalStateNotListed, WarnSideFileUnusable,
}

func TestEngineeringInputsCarryNoSideFileWarning(t *testing.T) {
	// Each case is a folder whose side files the other questions warn of,
	// with a roll after the loadout line, so that the figures are older
	// than the modules.
	type sides struct {
		status SideFile[Status]
		power  SideFile[ModulePower]
		route  SideFile[Route]
		cargo  SideFile[CargoFile]
	}
	notReady := sides{
		SideFile[Status]{State: SideNotReady}, SideFile[ModulePower]{State: SideNotReady},
		SideFile[Route]{State: SideNotReady}, SideFile[CargoFile]{State: SideNotReady},
	}
	unusable := sides{
		SideFile[Status]{State: SideUnusable}, SideFile[ModulePower]{State: SideUnusable},
		SideFile[Route]{State: SideUnusable}, SideFile[CargoFile]{State: SideUnusable},
	}
	// The status file's legal state is a word the list lacks.
	written := sides{statusFile(5, Status{Balance: 2000, HasBalance: true, LegalState: "Pardoned", HasLegalState: true}), powerFile(5), routeFile(), cargoFile(5, CargoVesselSRV, gold)}
	rolled := roll(30, Engineering{Level: Some(5), Quality: Some(0.2)})
	cases := []struct {
		name   string
		events []Event
		sides  sides
	}{
		{"not_ready", aboard(rolled), notReady},
		{"unusable", aboard(rolled), unusable},
		// The files were written while another commander played.
		{"of_another_commander", append(session(0, other, otherFID, "Achenar", 1), aboardFrom(20, rolled)...), written},
		// The power file is older than the roll, the route was plotted
		// from elsewhere, and the cargo file is the SRV's.
		{"each_warns", aboard(jumped(10, "Barnard's Star"), rolled), written},
	}

	seen := map[WarningKind]bool{}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			folder := func() *fakeSource {
				src := source(file(0, c.events...))
				src.status, src.modulePower, src.route, src.cargo = c.sides.status, c.sides.power, c.sides.route, c.sides.cargo
				return src
			}
			src := folder()
			v := engineeringInputs(t, track(src))
			if v.Loadout.Known != KnownYes || v.Loadout.ModulesChangedAt.IsZero() {
				t.Fatalf("loadout %v, modules changed %v; want known, with a module changed after the line", v.Loadout.Known, v.Loadout.ModulesChangedAt)
			}
			if n := sideFileCalls(src); n != 0 {
				t.Errorf("the question read %d side files, want none", n)
			}
			for _, w := range v.Warnings {
				if slices.Contains(sideFileWarningKinds, w.Kind) {
					t.Errorf("the view carries %v, which no side file or loadout figure may give it", w)
				}
			}

			// The other questions over the same folder do warn: the case
			// holds what it says.
			var others []Warning
			sv := status(t, track(folder()))
			others = append(others, sv.Warnings...)
			others = append(others, loadout(t, track(folder())).Warnings...)
			rv, err := track(folder()).Route(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			others = append(others, rv.Warnings...)
			others = append(others, askCargo(t, track(folder())).Warnings...)
			for _, w := range others {
				seen[w.Kind] = true
			}
		})
	}
	for _, k := range sideFileWarningKinds {
		if !seen[k] {
			t.Errorf("no other question warned of %v over these folders: the test no longer reaches it", k)
		}
	}
}

// partsOf returns, from each part of a view, one figure a roll changes: the
// grade of the drive, the iron held and the rank with Farseer.
func partsOf(t *testing.T, v EngineeringInputsView) (grade, iron, rank int) {
	t.Helper()
	f, _ := v.Engineers.Of(farseer)
	return slotIn(t, v.Loadout, "FrameShiftDrive").Engineering.Grade.Value, v.Materials.Holding("iron").Count, f.Rank.Value
}
