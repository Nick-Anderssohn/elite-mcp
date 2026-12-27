package commander

import (
	"fmt"
	"slices"
	"testing"
)

// The made-up goods of these tests: the game's own codes, made-up counts.
var (
	gold    = CargoItem{Name: "gold", Count: 2}
	painite = CargoItem{Name: "painite", DisplayName: Some("Painite"), Count: 1, Stolen: 1}
	limpets = CargoItem{Name: "drones", DisplayName: Some("Limpet"), Count: 1}
)

// cargoLine returns a Cargo line of a vessel, CargoVesselShip or
// CargoVesselSRV, that lists the hold.
func cargoLine(minutes int, vessel string, items ...CargoItem) CargoListed {
	return CargoListed{Stamp: st(minutes), Vessel: Some(vessel), Count: Some(tons(items)), Inventory: Some(items)}
}

// cargoChanged returns a Cargo line of the ship that does not list the hold,
// as the game writes most of them.
func cargoChanged(minutes int) CargoListed {
	return CargoListed{Stamp: st(minutes), Vessel: Some(CargoVesselShip), Count: Some(0)}
}

// cargoFile returns a Cargo.json of a vessel stamped at minutes.
func cargoFile(minutes int, vessel string, items ...CargoItem) SideFile[CargoFile] {
	return SideFile[CargoFile]{State: SidePresent, At: at(minutes),
		Value: CargoFile{Vessel: Some(vessel), Count: Some(tons(items)), Inventory: items}}
}

// tons is the sum of the items' counts.
func tons(items []CargoItem) int {
	n := 0
	for _, it := range items {
		n += it.Count
	}
	return n
}

// cargoWith asks Cargo of a Tracker over one file of events, with a
// Cargo.json, and checks that it read Cargo.json and Status.json once each
// and no other side file.
func cargoWith(t *testing.T, f SideFile[CargoFile], events ...Event) CargoView {
	t.Helper()
	src := source(file(0, events...))
	src.cargo = f
	v := askCargo(t, track(src))
	if src.cargoCalls != 1 || src.statusCalls != 1 || src.modulePowerCalls != 0 || src.routeCalls != 0 {
		t.Errorf("side files read: cargo %d, status %d, power %d, route %d; want Cargo.json and Status.json once each",
			src.cargoCalls, src.statusCalls, src.modulePowerCalls, src.routeCalls)
	}
	return v
}

// askCargo asks a Tracker for Cargo and fails the test on an error.
func askCargo(t *testing.T, tr *Tracker) CargoView {
	t.Helper()
	v, err := tr.Cargo(t.Context())
	if err != nil {
		t.Fatalf("Cargo: %v", err)
	}
	return v
}

// codes returns the codes of a cargo's rows, in order.
func codes(c Cargo) []string {
	out := make([]string, len(c.Items))
	for i, r := range c.Items {
		out[i] = r.Code
	}
	return out
}

func TestCargo(t *testing.T) {
	srvFile := Warning{Kind: WarnCargoFileOfTheSRV}
	t.Run("file_newer", func(t *testing.T) {
		// The login's line lists limpets; the file, written later, the
		// gold and the painite.
		v := cargoWith(t, cargoFile(5, CargoVesselShip, gold, painite), aboard(cargoLine(1, CargoVesselShip, limpets))...)
		c := v.Cargo
		if c.Known != KnownYes || c.Source != CargoFromFile || !c.AsOf.Equal(at(5)) || !slices.Equal(codes(c), []string{"gold", "painite"}) {
			t.Errorf("cargo %+v, want the file's gold and painite as of minute 5", c)
		}
		if c.UsedT != 3 || c.StolenTotal != 1 || c.Kinds != 2 || c.KindsLeftOut != 0 || c.TonsLeftOut != 0 {
			t.Errorf("cargo %+v, want 3 tons, 1 stolen, 2 kinds, none left out", c)
		}
		if r := c.Items[1]; r.DisplayName != Some("Painite") || r.Stolen != 1 || r.ForAMission() {
			t.Errorf("painite row %+v", r)
		}
		// A file stamped at the time of the newest cargo line is not older.
		v = cargoWith(t, cargoFile(5, CargoVesselShip, gold), aboard(cargoLine(5, CargoVesselShip, limpets))...)
		if v.Cargo.Source != CargoFromFile {
			t.Errorf("a file as old as the newest line: source %v, want the file", v.Cargo.Source)
		}
		// With no cargo line at all, the file is used.
		if v := cargoWith(t, cargoFile(5, CargoVesselShip, gold), aboard()...); v.Cargo.Source != CargoFromFile || v.Cargo.UsedT != 2 {
			t.Errorf("a file and no line: %+v, want the file", v.Cargo)
		}
		// A file of an older version names no vessel: it is the ship's.
		f := cargoFile(5, "", gold)
		f.Value.Vessel = Opt[string]{}
		if v := cargoWith(t, f, aboard()...); v.Cargo.Source != CargoFromFile {
			t.Errorf("a file that names no vessel: %+v, want it used as the ship's", v.Cargo)
		}
	})
	t.Run("file_older", func(t *testing.T) {
		// A cargo line of the ship after the file, which lists the hold.
		v := cargoWith(t, cargoFile(5, CargoVesselShip, gold), aboard(cargoLine(10, CargoVesselShip, limpets, painite))...)
		c := v.Cargo
		if c.Source != CargoFromJournal || !c.AsOf.Equal(at(10)) || !slices.Equal(codes(c), []string{"drones", "painite"}) || c.UsedT != 2 {
			t.Errorf("cargo %+v, want the line of minute 10", c)
		}
		// A cargo line after the file that does not list the hold: the
		// file is still older, and the last line that listed it is used.
		v = cargoWith(t, cargoFile(5, CargoVesselShip, gold), aboard(cargoLine(1, CargoVesselShip, limpets), cargoChanged(10))...)
		if c := v.Cargo; c.Source != CargoFromJournal || !c.AsOf.Equal(at(1)) || !slices.Equal(codes(c), []string{"drones"}) {
			t.Errorf("cargo %+v, want the line of minute 1, the last that listed the hold", c)
		}
		// Older than the newest line, with no line that listed the hold: not
		// known.
		v = cargoWith(t, cargoFile(5, CargoVesselShip, gold), aboard(cargoChanged(10))...)
		if v.Cargo.Known != NotWrittenYet || v.Cargo.Items != nil {
			t.Errorf("cargo %+v, want not written yet", v.Cargo)
		}
		// A file written before the ship flown became the one flown lists the
		// hold of the ship left, and the cargo held of that ship is dropped.
		switched := aboard(cargoLine(2, CargoVesselShip, gold), ShipSwitched{Stamp: st(10), TypeCode: "Eagle", ShipID: 2},
			seen(11, 2))
		if v := cargoWith(t, cargoFile(5, CargoVesselShip, gold), switched...); v.Cargo.Known != NotWrittenYet {
			t.Errorf("a file and a line of the ship left: %+v, want not written yet", v.Cargo)
		}
		if v := cargoWith(t, cargoFile(12, CargoVesselShip, painite), switched...); v.Cargo.Source != CargoFromFile || v.Cargo.UsedT != 1 {
			t.Errorf("a file of the new ship: %+v, want it used", v.Cargo)
		}
	})
	t.Run("file_for_the_srv", func(t *testing.T) {
		v := cargoWith(t, cargoFile(5, CargoVesselSRV, painite), aboard(cargoLine(1, CargoVesselShip, gold))...)
		if c := v.Cargo; c.Source != CargoFromJournal || !slices.Equal(codes(c), []string{"gold"}) || c.StolenTotal != 0 {
			t.Errorf("cargo %+v, want the ship's line, never the SRV's file", c)
		}
		if !slices.Contains(v.Warnings, srvFile) {
			t.Errorf("warnings %+v, want the SRV's file", v.Warnings)
		}
		// Written in any capitals, still the SRV's; another vessel's file is
		// not the ship's either, and is not called the SRV's.
		if v := cargoWith(t, cargoFile(5, "srv", painite), aboard()...); v.Cargo.Known == KnownYes || !slices.Contains(v.Warnings, srvFile) {
			t.Errorf("a file of the srv: %+v, warnings %+v", v.Cargo, v.Warnings)
		}
		if v := cargoWith(t, cargoFile(5, "Fighter", painite), aboard()...); v.Cargo.Known == KnownYes || slices.Contains(v.Warnings, srvFile) {
			t.Errorf("a file of another vessel: %+v, warnings %+v", v.Cargo, v.Warnings)
		}
	})
	t.Run("line_for_the_srv", func(t *testing.T) {
		// The SRV's line, after the ship's, lists the SRV's hold: it changes
		// nothing, and does not make an older file of the ship older than it.
		v := cargoWith(t, SideFile[CargoFile]{}, aboard(cargoLine(1, CargoVesselShip, gold), cargoLine(10, CargoVesselSRV, painite))...)
		if c := v.Cargo; c.Source != CargoFromJournal || !c.AsOf.Equal(at(1)) || !slices.Equal(codes(c), []string{"gold"}) {
			t.Errorf("cargo %+v, want the ship's line of minute 1", c)
		}
		v = cargoWith(t, cargoFile(5, CargoVesselShip, limpets), aboard(cargoLine(1, CargoVesselShip, gold), cargoLine(10, CargoVesselSRV, painite))...)
		if v.Cargo.Source != CargoFromFile || !slices.Equal(codes(v.Cargo), []string{"drones"}) {
			t.Errorf("cargo %+v, want the ship's file of minute 5", v.Cargo)
		}
		// The SRV's line alone gives no cargo.
		if v := cargoWith(t, SideFile[CargoFile]{}, aboard(cargoLine(10, CargoVesselSRV, painite))...); v.Cargo.Known == KnownYes {
			t.Errorf("only the SRV's line: %+v, want not known", v.Cargo)
		}
	})
	t.Run("file_of_another_commander", func(t *testing.T) {
		discarded := Warning{Kind: WarnSideFileOfAnotherCommander, File: CargoSideFile}
		// Written while another commander played.
		events := append(session(0, other, otherFID, "Achenar", 9000), aboardFrom(20, cargoLine(21, CargoVesselShip, limpets))...)
		v := cargoWith(t, cargoFile(5, CargoVesselShip, gold), events...)
		if v.Cargo.Source != CargoFromJournal || !slices.Equal(codes(v.Cargo), []string{"drones"}) || !slices.Contains(v.Warnings, discarded) {
			t.Errorf("cargo %+v, warnings %+v; want the other commander's file discarded", v.Cargo, v.Warnings)
		}
		// Written by this commander, before another one played.
		events = append(aboard(), login(20, other, otherFID), login(30, pilot, pilotFID), loadedShip(30, pilot, pilotFID, 1))
		v = cargoWith(t, cargoFile(5, CargoVesselShip, gold), events...)
		if v.Cargo.Known == KnownYes || !slices.Contains(v.Warnings, discarded) {
			t.Errorf("cargo %+v, warnings %+v; want a file another commander played after discarded", v.Cargo, v.Warnings)
		}
		// Written after this commander's login.
		if v := cargoWith(t, cargoFile(35, CargoVesselShip, gold), events...); v.Cargo.Source != CargoFromFile {
			t.Errorf("cargo %+v of this commander's own file", v.Cargo)
		}
		// Another commander's cargo line is not this one's.
		events = append(session(0, other, otherFID, "Achenar", 9000), cargoLine(2, CargoVesselShip, gold))
		events = append(events, aboardFrom(20)...)
		if v := cargoWith(t, SideFile[CargoFile]{}, events...); v.Cargo.Known == KnownYes {
			t.Errorf("another commander's line: %+v, want not known", v.Cargo)
		}
	})
	t.Run("not_known", func(t *testing.T) {
		for name, f := range map[string]SideFile[CargoFile]{
			"no_file":        {},
			"file_not_ready": {State: SideNotReady},
		} {
			v := cargoWith(t, f, aboard()...)
			if v.Cargo.Known != NotWrittenYet || v.Cargo.Items != nil || v.Cargo.UsedT != 0 || v.RoomT.Given {
				t.Errorf("%s: cargo %+v, room %+v; want not written yet, no room", name, v.Cargo, v.RoomT)
			}
			if v.Capacity.Known != KnownYes {
				t.Errorf("%s: capacity %+v, want the loadout's", name, v.Capacity)
			}
		}
		v := cargoWith(t, SideFile[CargoFile]{State: SideNotReady}, aboard()...)
		if !slices.Contains(v.Warnings, Warning{Kind: WarnSideFileNotReady, File: CargoSideFile}) {
			t.Errorf("warnings %+v, want the cargo file not ready", v.Warnings)
		}
		// No commander: nothing to serve, the file not used.
		if c, _ := NewState().judgeCargo(cargoFile(5, CargoVesselShip, gold)); c.Known != NotInJournals {
			t.Errorf("no commander: %+v, want not in journals", c)
		}
		// No ship known: the cargo of no ship is not known for that reason.
		if v := cargoWith(t, SideFile[CargoFile]{}, onFootLogin(0, "Sol")...); v.Cargo.Known != NotInJournals {
			t.Errorf("no ship: %+v, want not in journals", v.Cargo)
		}
	})
	t.Run("more_kinds_than_the_row_limit", func(t *testing.T) {
		// One kind more than the limit, each of a count of its own, and two
		// kinds at the smallest: the smallest are left out.
		var items []CargoItem
		total, leftOut := 0, 0
		for i := range MaxCargoRows + 2 {
			n := i + 1
			if i < 2 {
				n = 1
				leftOut++
			}
			items = append(items, CargoItem{Name: fmt.Sprintf("goods%03d", i), Count: n, Stolen: 1})
			total += n
		}
		v := cargoWith(t, cargoFile(5, CargoVesselShip, items...), aboard()...)
		c := v.Cargo
		if len(c.Items) != MaxCargoRows || c.Kinds != MaxCargoRows+2 || c.KindsLeftOut != 2 || c.TonsLeftOut != leftOut {
			t.Errorf("%d rows of %d kinds, %d kinds and %d tons left out; want %d, %d, 2, %d",
				len(c.Items), c.Kinds, c.KindsLeftOut, c.TonsLeftOut, MaxCargoRows, MaxCargoRows+2, leftOut)
		}
		if c.UsedT != total || c.StolenTotal != MaxCargoRows+2 {
			t.Errorf("used %d, stolen %d; want every kind's %d and %d", c.UsedT, c.StolenTotal, total, MaxCargoRows+2)
		}
		if c.Items[0].Count != MaxCargoRows+2 || c.Items[MaxCargoRows-1].Count != 3 {
			t.Errorf("rows from %d to %d, want the largest first", c.Items[0].Count, c.Items[MaxCargoRows-1].Count)
		}
	})
	t.Run("sums_and_order", func(t *testing.T) {
		// Two rows of one code, one for a mission; a stolen count above the
		// count, and a count below zero, which no sum takes as given.
		mission := CargoItem{Name: "gold", Count: 2, MissionID: Some(MissionID(9))}
		odd := CargoItem{Name: "silver", Count: 1, Stolen: 5}
		negative := CargoItem{Name: "tea", Count: -3, Stolen: -1}
		v := cargoWith(t, cargoFile(5, CargoVesselShip, negative, mission, odd, gold), aboard()...)
		c := v.Cargo
		if !slices.Equal(codes(c), []string{"gold", "gold", "silver", "tea"}) || c.Items[0].ForAMission() || !c.Items[1].ForAMission() {
			t.Errorf("rows %+v, want the gold for no mission first, then the mission's", c.Items)
		}
		if c.UsedT != 5 || c.StolenTotal != 1 || c.Items[2].Stolen != 1 || c.Items[3].Count != 0 || c.Items[3].Stolen != 0 {
			t.Errorf("cargo %+v, want 5 tons, 1 stolen", c)
		}
		// Codes are kept in their normal form.
		f := cargoFile(5, CargoVesselShip, CargoItem{Name: "$Gold_Name;", Count: 1})
		if v := cargoWith(t, f, aboard()...); !slices.Equal(codes(v.Cargo), []string{"gold"}) {
			t.Errorf("codes %v, want gold", codes(v.Cargo))
		}
	})
	t.Run("powerplay_goods", func(t *testing.T) {
		// A code of the Powerplay goods table, written in the forms the
		// journal writes a symbol in, a stolen unit and a mission's among
		// them, and goods that are not on it.
		plain := CargoItem{Name: "restrictedpackage", Count: 3}
		symbol := CargoItem{Name: "$RestrictedPackage_Name;", DisplayName: Some("Made-up name"), Count: 2, Stolen: 1, MissionID: Some(MissionID(7))}
		negative := CargoItem{Name: "torvaldeeds", Count: -4}
		v := cargoWith(t, cargoFile(5, CargoVesselShip, gold, plain, symbol, painite, negative), aboard()...)
		c := v.Cargo
		marked := map[string]bool{}
		for _, r := range c.Items {
			if r.PowerplayGood {
				marked[r.Code] = true
			}
		}
		if !marked["restrictedpackage"] || !marked["torvaldeeds"] || marked["gold"] || marked["painite"] {
			t.Errorf("marked %v, want restrictedpackage and torvaldeeds alone", marked)
		}
		for _, r := range c.Items {
			if r.Code == "restrictedpackage" && r.ForAMission() && (r.Stolen != 1 || r.DisplayName != Some("Made-up name")) {
				t.Errorf("the mission's row %+v kept nothing else", r)
			}
		}
		// The count below zero adds nothing, as it adds nothing to UsedT.
		if c.PowerplayTotal != 5 || c.UsedT != 8 || c.StolenTotal != 2 {
			t.Errorf("powerplay %d, used %d, stolen %d; want 5, 8 and 2", c.PowerplayTotal, c.UsedT, c.StolenTotal)
		}
		// A hold with no such goods has a total of 0, and so does an empty
		// one; the cargo lines are marked as the file is.
		if v := cargoWith(t, cargoFile(5, CargoVesselShip, gold), aboard()...); v.Cargo.PowerplayTotal != 0 || v.Cargo.Items[0].PowerplayGood {
			t.Errorf("only gold: %+v", v.Cargo)
		}
		if v := cargoWith(t, cargoFile(5, CargoVesselShip), aboard()...); v.Cargo.PowerplayTotal != 0 || len(v.Cargo.Items) != 0 {
			t.Errorf("an empty hold: %+v", v.Cargo)
		}
		v = cargoWith(t, SideFile[CargoFile]{}, aboard(cargoLine(1, CargoVesselShip, plain))...)
		if c := v.Cargo; c.Source != CargoFromJournal || !c.Items[0].PowerplayGood || c.PowerplayTotal != 3 {
			t.Errorf("from a line: %+v, want the row marked and 3 units", c)
		}
	})
	t.Run("powerplay_goods_past_the_row_limit", func(t *testing.T) {
		// More kinds than the row limit, the smallest of them Powerplay goods:
		// they are left out of the rows and still counted.
		items := []CargoItem{{Name: "restrictedpackage", Count: 1}, {Name: "$TorvalDeeds_Name;", Count: 1}}
		for i := range MaxCargoRows {
			items = append(items, CargoItem{Name: fmt.Sprintf("goods%03d", i), Count: 2})
		}
		v := cargoWith(t, cargoFile(5, CargoVesselShip, items...), aboard()...)
		c := v.Cargo
		if len(c.Items) != MaxCargoRows || c.KindsLeftOut != 2 || c.TonsLeftOut != 2 {
			t.Fatalf("%d rows, %d kinds and %d tons left out; want %d, 2 and 2", len(c.Items), c.KindsLeftOut, c.TonsLeftOut, MaxCargoRows)
		}
		for _, r := range c.Items {
			if r.PowerplayGood {
				t.Errorf("row %+v marked, want no row of the rows listed marked", r)
			}
		}
		if c.PowerplayTotal != 2 {
			t.Errorf("powerplay total %d, want the 2 units left out", c.PowerplayTotal)
		}
	})
	t.Run("legal_state", func(t *testing.T) {
		src := source(file(0, aboard()...))
		src.cargo = cargoFile(5, CargoVesselShip, painite)
		src.status = statusFile(6, Status{LegalState: "Wanted", HasLegalState: true})
		if v := askCargo(t, track(src)); v.LegalState != (LegalState{Known: KnownYes, Value: "Wanted", At: at(6)}) || v.Cargo.StolenTotal != 1 {
			t.Errorf("legal %+v, stolen %d; want Wanted from Status.json and 1 stolen", v.LegalState, v.Cargo.StolenTotal)
		}
		if v := cargoWith(t, cargoFile(5, CargoVesselShip, painite), aboard()...); v.LegalState.Known != NotWrittenYet {
			t.Errorf("no Status.json: legal %+v, want not written yet", v.LegalState)
		}
	})
	t.Run("view_is_a_copy", func(t *testing.T) {
		src := source(file(0, aboard(cargoLine(1, CargoVesselShip, gold, painite))...))
		tr := track(src)
		v := askCargo(t, tr)
		v.Cargo.Items[0].Count, v.Cargo.Items[0].Code = 99, "changed"
		if again := askCargo(t, tr); again.Cargo.Items[0].Count != 2 || again.Cargo.Items[0].Code != "gold" {
			t.Errorf("changing a cargo view changed the Tracker: %+v", again.Cargo.Items[0])
		}
	})
	t.Run("source_names", func(t *testing.T) {
		if CargoFromFile.String() != "cargo file" || CargoFromJournal.String() != "journal" || CargoSource(0).String() != "unknown cargo source" {
			t.Error("a cargo source has the wrong name")
		}
	})
}

func TestCargoCapacityComesFromTheLoadout(t *testing.T) {
	t.Run("known", func(t *testing.T) {
		v := cargoWith(t, cargoFile(5, CargoVesselShip, gold, painite), aboard()...)
		if want := (HoldCapacity{Known: KnownYes, Tons: 4, AsOf: at(1)}); v.Capacity != want {
			t.Errorf("capacity %+v, want %+v", v.Capacity, want)
		}
		if v.RoomT != Some(1) {
			t.Errorf("room %+v, want 4 - 3 = 1", v.RoomT)
		}
		if slices.Contains(v.Warnings, Warning{Kind: WarnFiguresOlderThanModules}) {
			t.Errorf("warnings %+v of a capacity from the last loadout line", v.Warnings)
		}
		// A module line after the loadout line: the capacity is that line's,
		// with a warning.
		bought := ModuleBought{Stamp: st(10), Slot: "Slot02_Size2", BuyItem: "int_cargorack_size2_class1"}
		v = cargoWith(t, cargoFile(5, CargoVesselShip, gold), aboard(bought)...)
		if v.Capacity.Tons != 4 || !v.Capacity.AsOf.Equal(at(1)) || !slices.Contains(v.Warnings, Warning{Kind: WarnFiguresOlderThanModules}) {
			t.Errorf("capacity %+v, warnings %+v; want the line's 4 tons, older than the modules", v.Capacity, v.Warnings)
		}
		// More in the hold than the capacity says it holds: no room is given.
		heavy := CargoItem{Name: "gold", Count: 9}
		if v := cargoWith(t, cargoFile(5, CargoVesselShip, heavy), aboard()...); v.RoomT.Given || v.Cargo.UsedT != 9 {
			t.Errorf("9 tons in a hold of 4: room %+v, used %d; want no room given", v.RoomT, v.Cargo.UsedT)
		}
		// A loadout line that gives no capacity.
		noCapacity := seen(1, 1, fitted()...)
		noCapacity.CargoCapacity = Opt[int]{}
		if v := cargoWith(t, cargoFile(5, CargoVesselShip, gold), aboard(noCapacity)...); v.Capacity.Known != NotInJournals || v.RoomT.Given {
			t.Errorf("a loadout with no capacity: %+v, room %+v", v.Capacity, v.RoomT)
		}
	})
	t.Run("no_loadout", func(t *testing.T) {
		events := []Event{login(0, pilot, pilotFID), loadedShip(0, pilot, pilotFID, 1000), LoginListsArrived{Stamp: st(1)},
			cargoLine(1, CargoVesselShip, gold)}
		v := cargoWith(t, SideFile[CargoFile]{}, events...)
		if v.Capacity.Known != NotInJournals || v.Capacity.Tons != 0 || v.RoomT.Given {
			t.Errorf("capacity %+v, room %+v; want not in journals and no room", v.Capacity, v.RoomT)
		}
		if v.Cargo.Known != KnownYes || v.Cargo.UsedT != 2 {
			t.Errorf("cargo %+v, want the line's, known without a capacity", v.Cargo)
		}
		// A ship switched to whose loadout no line has given.
		v = cargoWith(t, SideFile[CargoFile]{}, aboard(ShipSwitched{Stamp: st(10), TypeCode: "Eagle", ShipID: 2})...)
		if v.Capacity.Known != NotWrittenYet {
			t.Errorf("capacity %+v after a switch, want not written yet", v.Capacity)
		}
	})
	t.Run("capacity_after_an_on_foot_login", func(t *testing.T) {
		// The loadout and the cargo line are in the file before an on-foot
		// login: the walk reaches them.
		src := source(
			file(0, aboard(cargoLine(1, CargoVesselShip, gold))...),
			file(1, onFootLogin(1440, "Sol")...),
		)
		v := askCargo(t, track(src))
		if v.Capacity != (HoldCapacity{Known: KnownYes, Tons: 4, AsOf: at(1)}) || v.Counts.FilesWalked != 2 || src.olderCalls != 1 {
			t.Errorf("capacity %+v after %d files, %d Older calls; want the older file's 4 tons after 2 and 1",
				v.Capacity, v.Counts.FilesWalked, src.olderCalls)
		}
		if v.Cargo.Source != CargoFromJournal || v.Cargo.UsedT != 2 || v.RoomT != Some(2) {
			t.Errorf("cargo %+v, room %+v; want the older file's line and 2 tons of room", v.Cargo, v.RoomT)
		}
		// The ship's identity alone does not stop the walk.
		src = source(
			file(0, aboard()...),
			file(1, session(1440, pilot, pilotFID, "Sol", 1000)[:4]...),
			file(2, onFootLogin(2880, "Sol")...),
		)
		if v := askCargo(t, track(src)); v.Capacity.Known != KnownYes || v.Counts.FilesWalked != 3 {
			t.Errorf("capacity %v after %d files, want known after 3", v.Capacity.Known, v.Counts.FilesWalked)
		}
	})
}

func TestCargoGivesTheShipFlown(t *testing.T) {
	// ask asks one Tracker for the cargo and the status, and requires that both
	// give the same ship.
	ask := func(t *testing.T, events ...Event) ShipIdentity {
		t.Helper()
		tr := track(source(file(0, events...)))
		ship := askCargo(t, tr).Ship
		if want := status(t, tr).Ship; ship != want {
			t.Errorf("the cargo is of %+v, the status of %+v", ship, want)
		}
		return ship
	}
	t.Run("the_ship_flown", func(t *testing.T) {
		if s := ask(t, aboard()...); s.Known != KnownYes || s.TypeCode != "sidewinder" || s.TypeName != "Sidewinder" || s.ID != Some(ShipID(1)) {
			t.Errorf("ship %+v, want the Sidewinder of id 1", s)
		}
	})
	t.Run("after_a_switch", func(t *testing.T) {
		if s := ask(t, aboard(ShipSwitched{Stamp: st(10), TypeCode: "Eagle", ShipID: 2})...); s.Known != KnownYes || s.TypeCode != "eagle" || s.ID != Some(ShipID(2)) {
			t.Errorf("ship %+v, want the Eagle of id 2", s)
		}
	})
	t.Run("no_ship_known", func(t *testing.T) {
		if s := ask(t, onFootLogin(0, "Sol")...); s != (ShipIdentity{Known: NotInJournals}) {
			t.Errorf("ship %+v, want not in journals", s)
		}
		if s := ask(t, login(0, pilot, pilotFID)); s != (ShipIdentity{Known: NotWrittenYet}) {
			t.Errorf("ship %+v while the login arrives, want not written yet", s)
		}
	})
}
