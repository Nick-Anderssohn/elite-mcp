package commander

import (
	"reflect"
	"slices"
	"testing"
)

// The questions that name a ship by its id, asked of the hangar of
// hangar_test.go and of folders built here.

// notAShip is an id that is none of the hangar's ships.
const notAShip = ShipID(99)

// cobraPowerFile is a ModulesInfo.json of the Cobra stamped at minutes.
func cobraPowerFile(minutes int) SideFile[ModulePower] {
	return SideFile[ModulePower]{State: SidePresent, At: at(minutes), Value: ModulePower{Modules: []ModuleDraw{
		{Slot: "PowerPlant", Item: cobraPlant, Power: Some(0.0)},
		{Slot: "FrameShiftDrive", Item: fsdCode, Power: Some(0.5)},
	}}}
}

// loadoutOfShip asks a Tracker for LoadoutOfShip and fails the test on an
// error.
func loadoutOfShip(t *testing.T, tr *Tracker, id ShipID) LoadoutView {
	t.Helper()
	v, err := tr.LoadoutOfShip(t.Context(), id)
	if err != nil {
		t.Fatalf("LoadoutOfShip(%d): %v", id, err)
	}
	return v
}

// engineeringInputsOfShip asks a Tracker for EngineeringInputsOfShip and
// fails the test on an error.
func engineeringInputsOfShip(t *testing.T, tr *Tracker, id ShipID) EngineeringInputsView {
	t.Helper()
	v, err := tr.EngineeringInputsOfShip(t.Context(), id)
	if err != nil {
		t.Fatalf("EngineeringInputsOfShip(%d): %v", id, err)
	}
	return v
}

// whoseIn returns whose ship an id is through LoadoutOfShip, over one file of
// events, and checks that the rule of the State gives the same.
func whoseIn(t *testing.T, id ShipID, events ...Event) WhoseShip {
	t.Helper()
	v := loadoutOfShip(t, track(source(file(0, events...))), id)
	if got, _ := applied(events...).whoseShip(id, askedAt); got != v.Whose {
		t.Errorf("the State says %v of ship %d, the Tracker %v", got, id, v.Whose)
	}
	return v.Whose
}

// loadoutParts are the parts of a loadout view a comparison holds equal: all
// but the read counts.
type loadoutParts struct {
	Whose    WhoseShip
	Ship     ShipIdentity
	Loadout  Loadout
	Power    Power
	Warnings []Warning
}

func partsOfLoadout(v LoadoutView) loadoutParts {
	return loadoutParts{v.Whose, v.Ship, v.Loadout, v.Power, v.Warnings}
}

// inputsParts are the parts of an engineering inputs view a comparison holds
// equal: all but the read counts.
type inputsParts struct {
	Whose     WhoseShip
	Ship      ShipIdentity
	Loadout   Loadout
	Materials Materials
	Engineers Engineers
	Warnings  []Warning
}

func partsOfInputs(v EngineeringInputsView) inputsParts {
	return inputsParts{v.Whose, v.Ship, v.Loadout, v.Materials, v.Engineers, v.Warnings}
}

func TestWhoseShip(t *testing.T) {
	// listedHere is a list of stored ships at Abraham Lincoln holding the
	// Cobra, and the Type-6 at Hutton Orbital.
	listedHere := func(minutes int) StoredShipsListed {
		return shipList(minutes, []ListedShip{cobraHere()}, type6At("Alpha Centauri", huttonMarket))
	}
	t.Run("the_ship_flown", func(t *testing.T) {
		if got := loadoutOfShip(t, track(hangar()), flownCobra).Whose; got != TheShipFlown {
			t.Errorf("the Cobra, flown: %v, want %v", got, TheShipFlown)
		}
		// With no list of stored ships, the ship flown is still known.
		if got := whoseIn(t, 1, aboard()...); got != TheShipFlown {
			t.Errorf("ship 1, flown, with no list: %v, want %v", got, TheShipFlown)
		}
		// A question that names no ship is of the ship flown.
		tr := track(hangar())
		if v, e := loadout(t, tr), engineeringInputs(t, tr); v.Whose != TheShipFlown || e.Whose != TheShipFlown {
			t.Errorf("Loadout %v, EngineeringInputs %v; want each of %v", v.Whose, e.Whose, TheShipFlown)
		}
	})
	t.Run("a_stored_ship", func(t *testing.T) {
		for _, id := range []ShipID{storedSidewinder, remoteType6} {
			if got := loadoutOfShip(t, track(hangar()), id).Whose; got != ShipInStorage {
				t.Errorf("ship %d, stored: %v, want %v", id, got, ShipInStorage)
			}
		}
		if got := whoseIn(t, flownCobra, aboard(listedHere(3))...); got != ShipInStorage {
			t.Errorf("the Cobra, listed here: %v, want %v", got, ShipInStorage)
		}
	})
	t.Run("a_stored_ship_in_transit", func(t *testing.T) {
		// Named in transit by a list, and sent for by a transfer.
		events := aboard(dockedAtLincoln(2), shipList(3, nil, type6InTransit()))
		if got := whoseIn(t, remoteType6, events...); got != ShipInStorage {
			t.Errorf("ship 4, listed in transit: %v, want %v", got, ShipInStorage)
		}
		events = aboard(dockedAtLincoln(2), listedHere(3),
			ShipTransferStarted{Stamp: st(4), ShipID: remoteType6, TransferTime: Some(tenDays), MarketID: Some(lincolnMarket)})
		if !shipOf(t, applied(events...).StoredShips(askedAt), remoteType6).Place.InTransit {
			t.Fatal("ship 4 is not in transit; the case shows nothing")
		}
		if got := whoseIn(t, remoteType6, events...); got != ShipInStorage {
			t.Errorf("ship 4, sent for: %v, want %v", got, ShipInStorage)
		}
	})
	t.Run("an_id_of_zero", func(t *testing.T) {
		zero := type6At("Alpha Centauri", huttonMarket)
		zero.ShipID = 0
		if got := whoseIn(t, 0, aboard(shipList(3, nil, zero))...); got != ShipInStorage {
			t.Errorf("ship 0, stored: %v, want %v", got, ShipInStorage)
		}
		if got := whoseIn(t, 0, aboard(listedHere(3))...); got != NotThePlayersShip {
			t.Errorf("ship 0, neither flown nor stored: %v, want %v", got, NotThePlayersShip)
		}
		// The ship flown can have the id 0.
		flownZero := aboard(listedHere(3), ShipSwitched{Stamp: st(4), TypeCode: "eagle", ShipID: 0,
			StoreShipID: Some(ShipID(1)), StoreOldShip: Some("SideWinder"), MarketID: Some(lincolnMarket)})
		if got := whoseIn(t, 0, flownZero...); got != TheShipFlown {
			t.Errorf("ship 0, flown: %v, want %v", got, TheShipFlown)
		}
		if got := whoseIn(t, 1, flownZero...); got != ShipInStorage {
			t.Errorf("ship 1, stored by the swap into ship 0: %v, want %v", got, ShipInStorage)
		}
	})
	t.Run("not_the_players", func(t *testing.T) {
		if got := loadoutOfShip(t, track(hangar()), notAShip).Whose; got != NotThePlayersShip {
			t.Errorf("ship 99: %v, want %v", got, NotThePlayersShip)
		}
	})
	t.Run("a_sold_ship", func(t *testing.T) {
		// The Sidewinder, stored and then sold: its loadout is still held.
		events := aboard(dockedAtLincoln(2), listedHere(3), swapTo(4, "cobramkiii", flownCobra), cobraSeen(5),
			ShipSold{Stamp: st(6), ShipID: storedSidewinder, MarketID: Some(lincolnMarket)})
		if _, ok := applied(events...).LoadoutOf(storedSidewinder); !ok {
			t.Fatal("the sold ship's loadout is not held; the case shows nothing")
		}
		if got := whoseIn(t, storedSidewinder, events...); got != NotThePlayersShip {
			t.Errorf("the sold Sidewinder: %v, want %v", got, NotThePlayersShip)
		}
	})
	t.Run("sold_in_a_swap", func(t *testing.T) {
		// The swap into the Cobra sells the Sidewinder flown before.
		events := aboard(dockedAtLincoln(2), listedHere(3), ShipSwitched{Stamp: st(4), TypeCode: "cobramkiii", ShipID: flownCobra,
			SellShipID: Some(storedSidewinder), MarketID: Some(lincolnMarket)}, cobraSeen(5))
		if _, ok := applied(events...).LoadoutOf(storedSidewinder); !ok {
			t.Fatal("the sold ship's loadout is not held; the case shows nothing")
		}
		if got := whoseIn(t, storedSidewinder, events...); got != NotThePlayersShip {
			t.Errorf("the Sidewinder sold in a swap: %v, want %v", got, NotThePlayersShip)
		}
		if got := whoseIn(t, flownCobra, events...); got != TheShipFlown {
			t.Errorf("the Cobra swapped into: %v, want %v", got, TheShipFlown)
		}
	})
	t.Run("no_list_of_stored_ships", func(t *testing.T) {
		if got := whoseIn(t, notAShip, aboard()...); got != ShipCannotBeTold {
			t.Errorf("ship 99 with no list: %v, want %v", got, ShipCannotBeTold)
		}
	})
	t.Run("ship_flown_not_known", func(t *testing.T) {
		// A login in the SRV, with no ship line: the ship flown is not known.
		inSRV := []Event{login(0, pilot, pilotFID), loadedIn(0, pilot, pilotFID, "TestBuggy", 1000),
			locatedIn(1, "Sol"), LoginListsArrived{Stamp: st(1)}, listedHere(3)}
		if got := whoseIn(t, notAShip, inSRV...); got != ShipCannotBeTold {
			t.Errorf("ship 99 with the ship flown not known: %v, want %v", got, ShipCannotBeTold)
		}
		// A ship the list holds is still the player's.
		if got := whoseIn(t, remoteType6, inSRV...); got != ShipInStorage {
			t.Errorf("ship 4, listed, with the ship flown not known: %v, want %v", got, ShipInStorage)
		}
		// The ship flown is known, but not its id.
		noID := []Event{login(0, pilot, pilotFID), GameLoaded{Stamp: st(0), AccountID: Some(pilotFID), Name: pilot,
			Vessel: Some("SideWinder"), Credits: 1000}, locatedIn(1, "Sol"), LoginListsArrived{Stamp: st(1)}, listedHere(3)}
		if s := applied(noID...).Ship(); s.Known != KnownYes || s.ID.Given {
			t.Fatalf("ship %+v, want known with no id; the case shows nothing", s)
		}
		if got := whoseIn(t, notAShip, noID...); got != ShipCannotBeTold {
			t.Errorf("ship 99 with the ship flown's id not known: %v, want %v", got, ShipCannotBeTold)
		}
	})
	t.Run("another_commanders_ship", func(t *testing.T) {
		// The pilot stores ship 4; then another commander logs in aboard a
		// ship of id 1, with no list of their own.
		events := append(aboard(listedHere(3)), login(30, other, otherFID), loadedShip(30, other, otherFID, 5),
			locatedIn(31, "Achenar"), LoginListsArrived{Stamp: st(31)})
		if got := whoseIn(t, remoteType6, events...); got != ShipCannotBeTold {
			t.Errorf("the pilot's ship 4, asked of the other commander: %v, want %v", got, ShipCannotBeTold)
		}
		if got := whoseIn(t, 1, events...); got != TheShipFlown {
			t.Errorf("the other commander's own ship: %v, want %v", got, TheShipFlown)
		}
		// With a list of their own that lacks it, it is not theirs.
		events = append(events, shipList(32, []ListedShip{aspHere()}))
		if got := whoseIn(t, remoteType6, events...); got != NotThePlayersShip {
			t.Errorf("the pilot's ship 4, asked of the other commander with a list: %v, want %v", got, NotThePlayersShip)
		}
	})
}

func TestLoadoutOfShip(t *testing.T) {
	t.Run("a_stored_ship", func(t *testing.T) {
		tr := track(hangar())
		v := loadoutOfShip(t, tr, storedSidewinder)
		if v.Whose != ShipInStorage {
			t.Fatalf("whose %v, want %v", v.Whose, ShipInStorage)
		}
		// The ship is the stored ship, as the stored ships question gives it.
		sh := shipOf(t, storedShipsFrom(t, track(hangar())).StoredShips, storedSidewinder)
		want := ShipIdentity{Known: KnownYes, TypeCode: sh.TypeCode, TypeName: sh.TypeName, ID: Some(sh.ID), Name: sh.Name, Ident: sh.Ident}
		if v.Ship != want {
			t.Errorf("ship %+v, want the stored ship %+v", v.Ship, want)
		}
		if v.Ship.TypeName != "Sidewinder" || v.Ship.Name != Some("Made Up") || v.Ship.Ident != Some("TP-01") {
			t.Errorf("ship %+v, want the Sidewinder named Made Up, TP-01", v.Ship)
		}
		// The loadout is the one the full read holds under its id.
		full, ok := replay(held(hangarFiles()...)).LoadoutOf(storedSidewinder)
		if !ok || !reflect.DeepEqual(v.Loadout, full) {
			t.Errorf("loadout\n got %+v\nwant %+v", v.Loadout, full)
		}
		if !v.Loadout.AsOf.Equal(at(hangarMinute(1))) || !v.Loadout.ModulesChangedAt.Equal(at(hangarMinute(3))) {
			t.Errorf("as of %v, modules changed %v; want the loadout line's and the roll's", v.Loadout.AsOf, v.Loadout.ModulesChangedAt)
		}
		if d := slotIn(t, v.Loadout, "FrameShiftDrive").Engineering; d.Grade != Some(5) || d.Progress != Some(0.25) {
			t.Errorf("drive at grade %v, progress %v; want the roll's 5 and 0.25", d.Grade, d.Progress)
		}
		if v.Loadout.Figures.Rebuy != Some(sidewinderRebuy) {
			t.Errorf("rebuy %v, want %d", v.Loadout.Figures.Rebuy, sidewinderRebuy)
		}
		// The warnings of the loadout, as for the ship flown.
		if !slices.Contains(v.Warnings, Warning{Kind: WarnFiguresOlderThanModules}) {
			t.Errorf("warnings %v, want the figures older than the modules", v.Warnings)
		}
		if v.Counts.FilesWalked != 2 {
			t.Errorf("walked %d files, want both", v.Counts.FilesWalked)
		}
	})
	t.Run("a_roll_after_the_swap", func(t *testing.T) {
		// The roll after the swap is the Cobra's, and does not reach the
		// Sidewinder in storage.
		v := loadoutOfShip(t, track(hangar()), storedSidewinder)
		if d := slotIn(t, v.Loadout, "FrameShiftDrive").Engineering; d.Grade != Some(5) || d.Progress != Some(0.25) || !v.Loadout.ModulesChangedAt.Equal(at(hangarMinute(3))) {
			t.Errorf("drive at grade %v, progress %v, modules changed %v; want the roll before the swap alone", d.Grade, d.Progress, v.Loadout.ModulesChangedAt)
		}
		// The older file's Cobra took it.
		cobra, _ := replay(held(hangarOlder())).LoadoutOf(flownCobra)
		if d := slotIn(t, cobra, "FrameShiftDrive").Engineering; d.Grade != Some(1) {
			t.Fatalf("the Cobra's drive at grade %v, want the roll's 1; the case shows nothing", d.Grade)
		}
	})
	t.Run("loadout_line_in_an_older_file", func(t *testing.T) {
		// The newest file meets every need of Loadout; the stored ship's
		// loadout line is in the older file alone.
		src := hangar()
		loadout(t, track(src))
		if src.olderCalls != 0 {
			t.Fatalf("Loadout asked for %d older files; the case shows nothing", src.olderCalls)
		}
		if _, ok := newestOnly(hangarFiles()).LoadoutOf(storedSidewinder); ok {
			t.Fatal("the newest file alone holds the Sidewinder's loadout; the case shows nothing")
		}
		v := loadoutOfShip(t, track(hangar()), storedSidewinder)
		if v.Loadout.Known != KnownYes || v.Counts.FilesWalked != 2 {
			t.Errorf("loadout %v after %d files, want known after both", v.Loadout.Known, v.Counts.FilesWalked)
		}
	})
	t.Run("the_ship_flown_by_its_id", func(t *testing.T) {
		folder := func() *fakeSource {
			src := hangar()
			src.modulePower = cobraPowerFile(3)
			return src
		}
		want := loadout(t, track(folder()))
		if want.Power.Draw != KnownYes || want.Loadout.Known != KnownYes {
			t.Fatalf("Loadout gives draw %v, loadout %v; want both known", want.Power.Draw, want.Loadout.Known)
		}
		src := folder()
		got := loadoutOfShip(t, track(src), flownCobra)
		if !reflect.DeepEqual(partsOfLoadout(got), partsOfLoadout(want)) {
			t.Errorf("by its id\n got %+v\nwant %+v, as Loadout gives it", partsOfLoadout(got), partsOfLoadout(want))
		}
		if src.modulePowerCalls != 1 || src.statusCalls+src.routeCalls+src.cargoCalls != 0 {
			t.Errorf("side files read: power %d, others %d; want ModulesInfo.json once", src.modulePowerCalls, src.statusCalls+src.routeCalls+src.cargoCalls)
		}
	})
	t.Run("not_the_players_gives_no_loadout", func(t *testing.T) {
		src := hangar()
		src.modulePower = SideFile[ModulePower]{State: SideNotReady}
		for _, c := range []struct {
			name   string
			src    *fakeSource
			id     ShipID
			whose  WhoseShip
			walked int
		}{
			{"not_the_players", src, notAShip, NotThePlayersShip, 2},
			{"cannot_be_told", source(file(0, aboard()...)), notAShip, ShipCannotBeTold, 1},
		} {
			v := loadoutOfShip(t, track(c.src), c.id)
			if v.Whose != c.whose {
				t.Errorf("%s: whose %v, want %v", c.name, v.Whose, c.whose)
			}
			if v.Ship != (ShipIdentity{}) || !reflect.DeepEqual(v.Loadout, Loadout{}) || v.Power != (Power{}) {
				t.Errorf("%s: ship %+v, loadout %+v, power %+v; want none", c.name, v.Ship, v.Loadout, v.Power)
			}
			if v.Counts.FilesWalked != c.walked || v.TakenAt.IsZero() {
				t.Errorf("%s: meta %+v, want the call's read counts", c.name, v.Meta)
			}
			if len(v.Warnings) != 0 {
				t.Errorf("%s: warnings %v, want none of the power file", c.name, v.Warnings)
			}
		}
	})
	t.Run("view_is_a_copy", func(t *testing.T) {
		tr := track(hangar())
		first := loadoutOfShip(t, tr, storedSidewinder)
		want := loadoutOfShip(t, track(hangar()), storedSidewinder)
		first.Loadout.Modules[0].Slot = "Changed"
		d := &first.Loadout.Modules[1].Engineering
		d.Values[0].Label = "Changed"
		again := loadoutOfShip(t, tr, storedSidewinder)
		if !reflect.DeepEqual(again.Loadout, want.Loadout) {
			t.Errorf("a change to a view reached the state:\n got %+v\nwant %+v", again.Loadout, want.Loadout)
		}
	})
	t.Run("a_state_warning_stays", func(t *testing.T) {
		// The view of a ship in storage, and of an id that is no ship of the
		// player's, drops the warnings of the side files and keeps those of
		// the state itself, here the lines the reader dropped.
		for _, id := range []ShipID{storedSidewinder, notAShip} {
			files := hangarFiles()
			files[1].dropped = 2
			src := source(files...)
			src.modulePower = SideFile[ModulePower]{State: SideNotReady}
			v := loadoutOfShip(t, track(src), id)
			if !slices.Contains(v.Warnings, Warning{Kind: WarnLinesDropped, Count: 2}) {
				t.Errorf("ship %d: the view warns %v, want the 2 lines dropped among them", id, v.Warnings)
			}
			if slices.ContainsFunc(v.Warnings, func(w Warning) bool { return w.Kind == WarnSideFileNotReady }) {
				t.Errorf("ship %d: the view warns %v, want no warning of ModulesInfo.json", id, v.Warnings)
			}
		}
		// The ship flown, asked by its id, carries both.
		files := hangarFiles()
		files[1].dropped = 2
		src := source(files...)
		src.modulePower = SideFile[ModulePower]{State: SideNotReady}
		v := loadoutOfShip(t, track(src), flownCobra)
		for _, kind := range []WarningKind{WarnLinesDropped, WarnSideFileNotReady} {
			if !slices.ContainsFunc(v.Warnings, func(w Warning) bool { return w.Kind == kind }) {
				t.Errorf("the ship flown: the view warns %v, want %v among them", v.Warnings, kind)
			}
		}
	})
	t.Run("a_newer_game_is_warned_of_once", func(t *testing.T) {
		for _, version := range []string{"4.6.0.0", "4.4.2.1"} {
			want := 0
			if version == "4.6.0.0" {
				want = 1
			}
			for _, id := range []ShipID{storedSidewinder, flownCobra, notAShip} {
				files := hangarFiles()
				files[1].header.GameVersion = version
				src := source(files...)
				src.modulePower = SideFile[ModulePower]{State: SideUnusable}
				if got := newerGameWarnings(t, loadoutOfShip(t, track(src), id).Warnings); got != want {
					t.Errorf("ship %d of a newest file of version %s: %d warnings of a newer game, want %d", id, version, got, want)
				}
			}
		}
	})
	t.Run("no_loadout_line_held", func(t *testing.T) {
		v := loadoutOfShip(t, track(hangar()), remoteType6)
		if v.Whose != ShipInStorage || v.Ship.TypeName != "Type-6 Transporter" || v.Ship.ID != Some(remoteType6) {
			t.Fatalf("whose %v, ship %+v; want the Type-6 in storage", v.Whose, v.Ship)
		}
		if v.Loadout.Known != NotInJournals || len(v.Loadout.Modules) != 0 {
			t.Errorf("loadout %+v, want not in any journal file", v.Loadout)
		}
		if v.Power.Capacity != NotInJournals || v.Power.Draw != NotTheShipFlown {
			t.Errorf("power %+v, want no capacity, for the loadout's reason, and a draw of %v", v.Power, NotTheShipFlown)
		}
		if len(v.Warnings) != 0 {
			t.Errorf("warnings %v, want none", v.Warnings)
		}
	})
	t.Run("beyond_the_look_back", func(t *testing.T) {
		// The Type-6's loadout line is in a file past the cap.
		past := file(-200,
			login(dayStart(-200), pilot, pilotFID),
			GameLoaded{Stamp: st(dayStart(-200)), AccountID: Some(pilotFID), Name: pilot, Vessel: Some("Type6"), ShipID: Some(remoteType6), Credits: 1},
			seen(dayStart(-200)+1, remoteType6, plain("PowerPlant", "int_powerplant_size5_class5")))
		src := source(append([]*fakeFile{past}, hangarFiles()...)...)
		v := loadoutOfShip(t, track(src), remoteType6)
		if v.Loadout.Known != BeyondLookBack || v.Counts.FilesWalked != 2 {
			t.Errorf("loadout %v after %d files, want not in the look-back after the two inside it", v.Loadout.Known, v.Counts.FilesWalked)
		}
	})
	t.Run("during_a_login", func(t *testing.T) {
		// The newest login is still arriving.
		arriving := func() *fakeSource {
			return source(hangarOlder(), file(0, login(0, pilot, pilotFID), loadedCobra(0), locatedDocked(1, "Sol", lincoln, "Orbis")))
		}
		src := arriving()
		v := loadoutOfShip(t, track(src), remoteType6)
		if !v.LoginArriving {
			t.Fatal("the login is not arriving; the case shows nothing")
		}
		if v.Whose != ShipInStorage || v.Loadout.Known != NotInJournals {
			t.Errorf("whose %v, loadout %v; want a ship in storage, not in any journal file", v.Whose, v.Loadout.Known)
		}
		if l := loadoutOfShip(t, track(arriving()), storedSidewinder).Loadout; l.Known != KnownYes {
			t.Errorf("the Sidewinder's loadout %v during a login, want known", l.Known)
		}
	})
	t.Run("power_of_a_stored_ship", func(t *testing.T) {
		// withOther is the hangar with a file between its two in which another
		// commander played.
		withOther := func() []*fakeFile {
			return []*fakeFile{hangarOlder(), file(-2, session(dayStart(-2), other, otherFID, "Achenar", 1)...), hangarNewest()}
		}
		cases := []struct {
			name  string
			files func() []*fakeFile
			power SideFile[ModulePower]
			// flown is the draw Loadout gives the Cobra over the same folder,
			// and warned a warning it gives: the case holds what it says.
			flown  Known
			warned WarningKind
		}{
			{"present", hangarFiles, cobraPowerFile(3), KnownYes, 0},
			// The file lists the Sidewinder's own modules, in their slots.
			{"lists_the_stored_ships_modules", hangarFiles, powerFile(3), PowerPlantNotListed, 0},
			{"stale", hangarFiles, cobraPowerFile(hangarMinute(6)), KnownYes, WarnPowerDrawStale},
			{"not_ready", hangarFiles, SideFile[ModulePower]{State: SideNotReady}, NotWrittenYet, WarnSideFileNotReady},
			{"unusable", hangarFiles, SideFile[ModulePower]{State: SideUnusable}, NotWrittenYet, WarnSideFileUnusable},
			{"another_commanders", withOther, cobraPowerFile(dayStart(-2) + 1),
				NotWrittenYet, WarnSideFileOfAnotherCommander},
		}
		powerWarnings := []WarningKind{WarnSideFileNotReady, WarnSideFileUnusable, WarnSideFileOfAnotherCommander, WarnPowerDrawStale}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				folder := func() *fakeSource {
					src := source(c.files()...)
					src.modulePower = c.power
					return src
				}
				src := folder()
				v := loadoutOfShip(t, track(src), storedSidewinder)
				if src.modulePowerCalls != 1 {
					t.Errorf("ModulesInfo.json read %d times, want once", src.modulePowerCalls)
				}
				p := v.Power
				if p.Draw != NotTheShipFlown || p.DrawMW != 0 || p.DrawRetractedMW != 0 || !p.DrawAsOf.IsZero() || p.DrawIsStale {
					t.Errorf("power %+v, want a draw of %v with no figure, time or stale flag", p, NotTheShipFlown)
				}
				if p.Capacity != KnownYes || p.CapacityMW != 20.4 || p.CapacitySource != CapacityFromTable {
					t.Errorf("capacity %v %v from %v, want the table's 20.4", p.Capacity, p.CapacityMW, p.CapacitySource)
				}
				for _, f := range v.Loadout.Modules {
					if f.PowerMW.Given {
						t.Errorf("module in %s draws %v, want no figure", f.Slot, f.PowerMW)
					}
				}
				for _, w := range v.Warnings {
					if slices.Contains(powerWarnings, w.Kind) {
						t.Errorf("the view carries %v, a warning of the power file", w)
					}
				}
				flown := loadout(t, track(folder()))
				if flown.Power.Draw != c.flown {
					t.Errorf("Loadout gives the Cobra a draw of %v, want %v: the case does not hold what it says", flown.Power.Draw, c.flown)
				}
				var kinds []WarningKind
				for _, w := range flown.Warnings {
					kinds = append(kinds, w.Kind)
				}
				if c.warned != 0 && !slices.Contains(kinds, c.warned) {
					t.Errorf("Loadout warns %v, want %v: the case does not hold what it says", kinds, c.warned)
				}
			})
		}
	})
	t.Run("same_answer_whatever_was_asked_before", func(t *testing.T) {
		folder := func() *fakeSource {
			src := hangar()
			src.modulePower = cobraPowerFile(3)
			return src
		}
		before := map[string]func(t *testing.T, tr *Tracker){
			"nothing":            func(*testing.T, *Tracker) {},
			"status":             func(t *testing.T, tr *Tracker) { status(t, tr) },
			"loadout":            func(t *testing.T, tr *Tracker) { loadout(t, tr) },
			"engineering inputs": func(t *testing.T, tr *Tracker) { engineeringInputs(t, tr) },
			"stored ships":       func(t *testing.T, tr *Tracker) { storedShipsFrom(t, tr) },
			"vouchers":           func(t *testing.T, tr *Tracker) { vouchersFrom(t, tr) },
			"another ship":       func(t *testing.T, tr *Tracker) { loadoutOfShip(t, tr, flownCobra) },
		}
		for _, id := range []ShipID{storedSidewinder, remoteType6, flownCobra, notAShip} {
			first := partsOfLoadout(loadoutOfShip(t, track(folder()), id))
			for name, ask := range before {
				tr := track(folder())
				ask(t, tr)
				if got := partsOfLoadout(loadoutOfShip(t, tr, id)); !reflect.DeepEqual(got, first) {
					t.Errorf("ship %d after %s:\n%+v\nwant\n%+v, as when asked first", id, name, got, first)
				}
			}
		}
		if _, ok := newestOnly(hangarFiles()).LoadoutOf(storedSidewinder); ok {
			t.Fatal("the newest file alone holds the Sidewinder's loadout; the test shows nothing")
		}
	})
	t.Run("the_ship_flown_is_unchanged_after_it", func(t *testing.T) {
		folder := func() *fakeSource {
			src := hangar()
			src.modulePower = cobraPowerFile(3)
			return src
		}
		wantLoadout := partsOfLoadout(loadout(t, track(folder())))
		wantStored := storedShipsFrom(t, track(folder()))
		wantInputs := partsOfInputs(engineeringInputs(t, track(folder())))
		for _, id := range []ShipID{storedSidewinder, notAShip} {
			tr := track(folder())
			loadoutOfShip(t, tr, id)
			if got := partsOfLoadout(loadout(t, tr)); !reflect.DeepEqual(got, wantLoadout) {
				t.Errorf("Loadout after ship %d:\n%+v\nwant\n%+v", id, got, wantLoadout)
			}
			if got := storedShipsFrom(t, tr); !reflect.DeepEqual(got.StoredShips, wantStored.StoredShips) || got.Flying != wantStored.Flying {
				t.Errorf("StoredShips after ship %d:\n%+v\nwant\n%+v", id, got.StoredShips, wantStored.StoredShips)
			}
			if got := partsOfInputs(engineeringInputs(t, tr)); !reflect.DeepEqual(got, wantInputs) {
				t.Errorf("EngineeringInputs after ship %d:\n%+v\nwant\n%+v", id, got, wantInputs)
			}
		}
	})
}

func TestEngineeringInputsOfShip(t *testing.T) {
	t.Run("a_stored_ship", func(t *testing.T) {
		src := hangar()
		v := engineeringInputsOfShip(t, track(src), storedSidewinder)
		if v.Whose != ShipInStorage {
			t.Fatalf("whose %v, want %v", v.Whose, ShipInStorage)
		}
		l := loadoutOfShip(t, track(hangar()), storedSidewinder)
		if v.Ship != l.Ship || !reflect.DeepEqual(v.Loadout, l.Loadout) {
			t.Errorf("ship %+v, loadout %+v; want LoadoutOfShip's %+v, %+v", v.Ship, v.Loadout, l.Ship, l.Loadout)
		}
		e := engineeringInputs(t, track(hangar()))
		if !reflect.DeepEqual(v.Materials, e.Materials) || !reflect.DeepEqual(v.Engineers, e.Engineers) {
			t.Errorf("materials %+v, engineers %+v; want the player's, as EngineeringInputs gives them", v.Materials, v.Engineers)
		}
		if v.Materials.Holding("iron").Count != 10 || v.Engineers.Known != KnownYes {
			t.Errorf("materials %+v, engineers %v; want the newest login's", v.Materials, v.Engineers.Known)
		}
		if v.Counts.FilesWalked != 2 || sideFileCalls(src) != 0 {
			t.Errorf("walked %d files and read %d side files; want both files and none", v.Counts.FilesWalked, sideFileCalls(src))
		}
	})
	t.Run("the_ship_flown_by_its_id", func(t *testing.T) {
		want := partsOfInputs(engineeringInputs(t, track(hangar())))
		got := partsOfInputs(engineeringInputsOfShip(t, track(hangar()), flownCobra))
		if !reflect.DeepEqual(got, want) {
			t.Errorf("by its id\n got %+v\nwant %+v, as EngineeringInputs gives it", got, want)
		}
		if got.Whose != TheShipFlown || got.Ship.ID != Some(flownCobra) {
			t.Errorf("whose %v, ship %+v; want the Cobra, flown", got.Whose, got.Ship)
		}
	})
	t.Run("one_snapshot", func(t *testing.T) {
		src := hangar()
		tr := track(src)
		// The game writes, while the call reads, a sale of a module of the
		// Sidewinder, named by its id, what a roll spent and a new rank.
		wrote := false
		src.onNewer = func() {
			if wrote {
				return
			}
			wrote = true
			src.add(src.files[len(src.files)-1],
				ModuleSold{Stamp: st(10), Slot: "MediumHardpoint1", ShipID: Some(storedSidewinder)},
				changed(10, amt("iron", -3)),
				engineerLine(10, EngineerReport{ID: farseer, Rank: Some(5)}),
			)
		}
		parts := func(v EngineeringInputsView) (weapon bool, iron, rank int) {
			f, _ := v.Engineers.Of(farseer)
			return slices.Contains(slotNames(v.Loadout), "MediumHardpoint1"), v.Materials.Holding("iron").Count, f.Rank.Value
		}
		v := engineeringInputsOfShip(t, tr, storedSidewinder)
		if weapon, iron, rank := parts(v); !weapon || iron != 10 || rank != 3 {
			t.Errorf("weapon %v, iron %d, rank %d; want true, 10 and 3: every part from before the lines", weapon, iron, rank)
		}
		again := engineeringInputsOfShip(t, tr, storedSidewinder)
		if weapon, iron, rank := parts(again); weapon || iron != 7 || rank != 5 {
			t.Errorf("weapon %v, iron %d, rank %d; want false, 7 and 5: every part from after the lines", weapon, iron, rank)
		}
		if weapon, iron, rank := parts(v); !weapon || iron != 10 || rank != 3 {
			t.Errorf("the first view changed: weapon %v, iron %d, rank %d", weapon, iron, rank)
		}
	})
	t.Run("not_the_players", func(t *testing.T) {
		for _, c := range []struct {
			src   *fakeSource
			whose WhoseShip
		}{
			{hangar(), NotThePlayersShip},
			{source(file(0, aboard(listed(2, amt("iron", 10)))...)), ShipCannotBeTold},
		} {
			v := engineeringInputsOfShip(t, track(c.src), notAShip)
			if v.Whose != c.whose || v.Ship != (ShipIdentity{}) || !reflect.DeepEqual(v.Loadout, Loadout{}) {
				t.Errorf("whose %v, ship %+v, loadout %+v; want %v with no ship and no loadout", v.Whose, v.Ship, v.Loadout, c.whose)
			}
			if v.Materials.Known != KnownYes || v.Counts.FilesWalked == 0 {
				t.Errorf("materials %v, meta %+v; want the player's materials and the call's read counts", v.Materials.Known, v.Meta)
			}
		}
	})
	t.Run("no_side_file_warning", func(t *testing.T) {
		for _, power := range []SideFile[ModulePower]{{State: SideNotReady}, {State: SideUnusable}, cobraPowerFile(hangarMinute(6))} {
			for _, id := range []ShipID{storedSidewinder, flownCobra} {
				src := hangar()
				src.status, src.modulePower = SideFile[Status]{State: SideNotReady}, power
				src.route, src.cargo = SideFile[Route]{State: SideUnusable}, SideFile[CargoFile]{State: SideNotReady}
				v := engineeringInputsOfShip(t, track(src), id)
				if n := sideFileCalls(src); n != 0 {
					t.Errorf("ship %d: the question read %d side files, want none", id, n)
				}
				for _, w := range v.Warnings {
					if slices.Contains(sideFileWarningKinds, w.Kind) {
						t.Errorf("ship %d: the view carries %v, which no side file or loadout figure may give it", id, w)
					}
				}
			}
		}
		// The Sidewinder's figures are older than its modules: LoadoutOfShip
		// warns of it, and the case holds what it says.
		if v := loadoutOfShip(t, track(hangar()), storedSidewinder); !slices.Contains(v.Warnings, Warning{Kind: WarnFiguresOlderThanModules}) {
			t.Errorf("LoadoutOfShip warns %v, want the figures older than the modules", v.Warnings)
		}
	})
	t.Run("a_newer_game_is_warned_of_once", func(t *testing.T) {
		for _, id := range []ShipID{storedSidewinder, flownCobra, notAShip} {
			files := hangarFiles()
			files[1].header.GameVersion = "4.6.0.0"
			if got := newerGameWarnings(t, engineeringInputsOfShip(t, track(source(files...)), id).Warnings); got != 1 {
				t.Errorf("ship %d of a newer game: %d warnings of a newer game, want 1", id, got)
			}
		}
	})
	t.Run("same_answer_whatever_was_asked_before", func(t *testing.T) {
		before := map[string]func(t *testing.T, tr *Tracker){
			"nothing":            func(*testing.T, *Tracker) {},
			"status":             func(t *testing.T, tr *Tracker) { status(t, tr) },
			"engineering inputs": func(t *testing.T, tr *Tracker) { engineeringInputs(t, tr) },
			"stored ships":       func(t *testing.T, tr *Tracker) { storedShipsFrom(t, tr) },
			"another ship":       func(t *testing.T, tr *Tracker) { loadoutOfShip(t, tr, flownCobra) },
		}
		for _, id := range []ShipID{storedSidewinder, remoteType6, flownCobra} {
			first := partsOfInputs(engineeringInputsOfShip(t, track(hangar()), id))
			for name, ask := range before {
				tr := track(hangar())
				ask(t, tr)
				if got := partsOfInputs(engineeringInputsOfShip(t, tr, id)); !reflect.DeepEqual(got, first) {
					t.Errorf("ship %d after %s:\n%+v\nwant\n%+v, as when asked first", id, name, got, first)
				}
			}
		}
	})
}
