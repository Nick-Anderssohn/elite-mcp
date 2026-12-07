package commander

import (
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"
)

// The walk of the two stored questions: each reads every journal file inside
// the look-back, so what an older line gives the game's last list is in the
// answer whenever a file inside it holds that line, and the answer does not
// depend on what was asked before.

// The days of the files of the stored walk's folders, before the newest.
const (
	namingDay   = -20 // a docking names Hutton Orbital
	sendingDay  = -5  // a fetch or a transfer sends a thing to Abraham Lincoln
	redeemedDay = -3  // a ship is redeemed, or a ship is named, flown and stored
)

// tenDays is a transfer time, in seconds, whose arrival is after the clock
// of track: a thing sent then is still in transit when asked.
const tenDays = int64(10 * 24 * 60 * 60)

// dayStart returns the minute a file of a day starts at.
func dayStart(day int) int { return day * 24 * 60 }

// dockedAtHutton returns a Docked at Hutton Orbital, in Alpha Centauri.
func dockedAtHutton(minutes int) Docked {
	return Docked{Stamp: st(minutes), System: Some("Alpha Centauri"), StationName: hutton, StationType: Some("Outpost"), MarketID: Some(huttonMarket)}
}

// namingFile is a file older than any list that alone names Hutton Orbital.
func namingFile(day int) *fakeFile {
	m := dayStart(day)
	return file(day, aboardFrom(m, dockedAtHutton(m+2), Undocked{Stamp: st(m + 3)})...)
}

// sentArrival is when a thing sent for in the sending file arrives.
func sentArrival() time.Time {
	return at(dayStart(sendingDay) + 4).Add(time.Duration(tenDays) * time.Second)
}

// The made-up stored modules of the newest list. The fetched one and the one
// in transit that no line sent for are in transit; the others are at a market.
const (
	fetchedSlot   = 7
	unsentSlot    = 8
	unsentCode    = "hpt_pulselaser_gimbal_medium"
	retrievedCode = "int_shieldgenerator_size4_class3_fast"
)

// moduleWalkFolder returns a folder that holds, each in a file older than the
// newest list, every case the stored modules take from an older line: the
// docking that names Hutton Orbital, the fetch of a module the newest list
// names as in transit, and a redeemed ship's first loadout, whose shield
// generator a retrieval after the list swaps out. The newest file holds the
// list, written at Abraham Lincoln, and that retrieval.
func moduleWalkFolder() *fakeSource {
	return source(moduleWalkFiles()...)
}

// moduleWalkFiles returns the files of moduleWalkFolder, oldest first.
func moduleWalkFiles() []*fakeFile {
	return []*fakeFile{namingFile(namingDay), moduleSendingFile(), redeemingFile(), moduleNewestFile()}
}

// moduleSendingFile holds a list and the fetch of its fuel scoop to Abraham
// Lincoln.
func moduleSendingFile() *fakeFile {
	m := dayStart(sendingDay)
	return file(sendingDay, aboardFrom(m, dockedAtLincoln(m+2),
		moduleList(m+3, listedAt(scoopCode, fetchedSlot, "Barnard's Star", unnamedMarket)),
		StoredModuleFetched{Stamp: st(m + 4), StorageSlot: fetchedSlot, StoredItem: scoopCode, TransferTime: Some(tenDays)},
	)...)
}

// redeemedEagle is the first loadout line of ship 5, an Eagle, with the
// shield generator it came with.
func redeemedEagle(minutes int) ShipSeen {
	s := seen(minutes, 5, plain("Slot01_Size4", shieldCode), plain("PowerPlant", "int_powerplant_size2_class1"))
	s.TypeCode = "eagle"
	return s
}

// redeemingFile holds the redemption of ship 5, the swap into it and its
// first loadout line.
func redeemingFile() *fakeFile {
	m := dayStart(redeemedDay)
	return file(redeemedDay, aboardFrom(m, dockedAtLincoln(m+2),
		ShipRedeemed{Stamp: st(m + 3), TypeCode: "eagle", TypeName: Some("Eagle"), ShipID: 5},
		ShipSwitched{Stamp: st(m + 4), TypeCode: "eagle", ShipID: 5, StoreShipID: Some(ShipID(1)), MarketID: Some(lincolnMarket)},
		redeemedEagle(m+5),
	)...)
}

// moduleNewestFile is a login aboard ship 5 docked at Abraham Lincoln, its
// list of stored modules, and a retrieval that swaps the shield generator
// ship 5 came with out of its slot.
func moduleNewestFile() *fakeFile {
	return file(0,
		login(0, pilot, pilotFID),
		GameLoaded{Stamp: st(0), AccountID: Some(pilotFID), Name: pilot, Vessel: Some("Eagle"), ShipID: Some(ShipID(5)), Credits: 1000},
		Located{Stamp: st(1), System: "Sol", Docked: Some(true), StationName: Some(lincoln), StationType: Some("Orbis"),
			MarketID: Some(lincolnMarket), OnFoot: Some(false)},
		LoginListsArrived{Stamp: st(1)},
		redeemedEagle(1),
		moduleList(3,
			listedAt(fsdCode, 1, "Alpha Centauri", huttonMarket),
			listedAt(weaponCode, 2, "Barnard's Star", unnamedMarket),
			listedInTransit(scoopCode, fetchedSlot),
			listedInTransit(unsentCode, unsentSlot),
		),
		ModuleRetrieved{Stamp: st(4), MarketID: Some(lincolnMarket), Slot: "Slot01_Size4", RetrievedItem: retrievedCode,
			SwapOutItem: Some(shieldCode), ShipID: Some(ShipID(5))},
	)
}

// The made-up stored ships of the newest list: the Asp Explorer, ship 3,
// here with no name key; a Cobra at Hutton Orbital; a Type-6 at a station no
// line names; ship 4 in transit, sent for in an older file; and ship 8 in
// transit, sent for by no line.
const (
	cobraAtHutton  = ShipID(7)
	type6Unnamed   = ShipID(9)
	sentShip       = ShipID(4)
	unsentShip     = ShipID(8)
	namedOlderShip = ShipID(3)
)

// shipWalkFolder returns a folder that holds, each in a file older than the
// newest list, every case the stored ships take from an older line: the
// docking that names Hutton Orbital, the transfer of a ship the newest list
// names as in transit, and the loadout line that named the Asp Explorer and
// gave its ident. The newest file holds the list, written at Abraham
// Lincoln.
func shipWalkFolder() *fakeSource {
	return source(shipWalkFiles()...)
}

// shipWalkFiles returns the files of shipWalkFolder, oldest first.
func shipWalkFiles() []*fakeFile {
	return []*fakeFile{namingFile(namingDay), shipSendingFile(), namedShipFile(), shipNewestFile()}
}

// shipSendingFile holds the transfer of ship 4 to Abraham Lincoln.
func shipSendingFile() *fakeFile {
	m := dayStart(sendingDay)
	return file(sendingDay, aboardFrom(m, dockedAtLincoln(m+2),
		ShipTransferStarted{Stamp: st(m + 4), ShipID: sentShip, TypeCode: Some("type6"), TransferTime: Some(tenDays), MarketID: Some(lincolnMarket)},
	)...)
}

// namedShipFile holds a swap into the Asp Explorer, its loadout line with its
// name and ident, and a swap back that stores it.
func namedShipFile() *fakeFile {
	m := dayStart(redeemedDay)
	return file(redeemedDay, aboardFrom(m, dockedAtLincoln(m+2),
		swapTo(m+3, "asp", namedOlderShip),
		ShipSeen{Stamp: st(m + 4), TypeCode: "asp", ShipID: namedOlderShip, ShipName: Some("Made Up Three"), ShipIdent: Some("TP-03")},
		ShipSwitched{Stamp: st(m + 5), TypeCode: "sidewinder", ShipID: 1, StoreShipID: Some(namedOlderShip), StoreOldShip: Some("Asp"), MarketID: Some(lincolnMarket)},
	)...)
}

// shipNewestFile is a login aboard ship 1 docked at Abraham Lincoln, and its
// list of stored ships.
func shipNewestFile() *fakeFile {
	asp := aspHere()
	asp.Name = Opt[string]{}
	cobra := type6At("Alpha Centauri", huttonMarket)
	cobra.ShipID, cobra.TypeCode, cobra.TypeName = cobraAtHutton, "cobramkiii", Some("Cobra Mk III")
	unnamed := type6At("Barnard's Star", unnamedMarket)
	unnamed.ShipID = type6Unnamed
	unsent := type6InTransit()
	unsent.ShipID = unsentShip
	return file(0, dockedAboard(shipList(3, []ListedShip{asp}, cobra, unnamed, type6InTransit(), unsent))...)
}

// newestOnly returns the State the newest of files builds alone: what the
// answer was when the walk stopped at the list.
func newestOnly(files []*fakeFile) *State {
	return replay(held(files[len(files)-1]))
}

// moduleOf returns the stored module of a code, and fails the test when
// there is not exactly one.
func moduleOf(t *testing.T, m StoredModules, code string) StoredModule {
	t.Helper()
	var out []StoredModule
	for _, s := range m.Modules {
		if s.Code == code {
			out = append(out, s)
		}
	}
	if len(out) != 1 {
		t.Fatalf("%d stored modules of %s among %v, want 1", len(out), code, codesOf(m.Modules))
	}
	return out[0]
}

// askedAt is the clock of track: every answer of these tests is judged by it.
var askedAt = t0.Add(24 * time.Hour)

func TestStoredStationWalk(t *testing.T) {
	t.Run("walks_to_the_oldest_file", func(t *testing.T) {
		// The newest file holds the list and names every station of it; the
		// walk reads both older files all the same, and asks for one more.
		older := func() []*fakeFile {
			return []*fakeFile{
				file(-10, session(dayStart(-10), pilot, pilotFID, "Sol", 1000)...),
				file(-2, session(dayStart(-2), pilot, pilotFID, "Sol", 1000)...),
			}
		}
		t.Run("modules", func(t *testing.T) {
			src := source(append(older(), file(0, dockedAboard(moduleList(3, listedAt(shieldCode, 1, "Sol", lincolnMarket)))...))...)
			v := storedModulesFrom(t, track(src))
			if v.Counts.FilesWalked != 3 || src.olderCalls != 3 {
				t.Errorf("%d files walked after %d Older calls, want 3 and 3", v.Counts.FilesWalked, src.olderCalls)
			}
			if got := only(t, v.StoredModules); got.Place != atStation("Sol", Some(lincoln), lincolnMarket) {
				t.Errorf("place %+v, want Abraham Lincoln", got.Place)
			}
		})
		t.Run("ships", func(t *testing.T) {
			src := source(append(older(), file(0, dockedAboard(shipList(3, []ListedShip{aspHere()}))...))...)
			v := storedShipsFrom(t, track(src))
			if v.Counts.FilesWalked != 3 || src.olderCalls != 3 {
				t.Errorf("%d files walked after %d Older calls, want 3 and 3", v.Counts.FilesWalked, src.olderCalls)
			}
			if got := shipOf(t, v.StoredShips, 3); got.Place != atStation("Sol", Some(lincoln), lincolnMarket) {
				t.Errorf("place %+v, want Abraham Lincoln", got.Place)
			}
		})
	})
	t.Run("stops_at_the_look_back", func(t *testing.T) {
		// Hutton Orbital is named only in a file past the cap: the walk stops
		// before it, and the station is shown by its system alone.
		files := func(newest *fakeFile) *fakeSource {
			return source(namingFile(-181), file(-10, session(dayStart(-10), pilot, pilotFID, "Sol", 1000)...), newest)
		}
		t.Run("modules", func(t *testing.T) {
			src := files(file(0, dockedAboard(moduleList(3, listedAt(fsdCode, 1, "Alpha Centauri", huttonMarket)))...))
			v := storedModulesFrom(t, track(src))
			if v.Counts.FilesWalked != 2 || src.olderCalls != 2 {
				t.Errorf("%d files walked after %d Older calls, want 2 and 2: the file past the cap is not used", v.Counts.FilesWalked, src.olderCalls)
			}
			got := only(t, v.StoredModules)
			if got.Place != atStation("Alpha Centauri", Opt[string]{}, huttonMarket) {
				t.Errorf("place %+v, want Alpha Centauri with no station name", got.Place)
			}
			if w := StoredModuleWarnings(v.StoredModules.Modules); !reflect.DeepEqual(w, []Warning{{Kind: WarnStationNotNamed, Count: 1}}) {
				t.Errorf("warnings %v, want one station not named", w)
			}
		})
		t.Run("ships", func(t *testing.T) {
			src := files(file(0, dockedAboard(shipList(3, nil, type6At("Alpha Centauri", huttonMarket)))...))
			v := storedShipsFrom(t, track(src))
			if v.Counts.FilesWalked != 2 || src.olderCalls != 2 {
				t.Errorf("%d files walked after %d Older calls, want 2 and 2: the file past the cap is not used", v.Counts.FilesWalked, src.olderCalls)
			}
			if got := shipOf(t, v.StoredShips, 4); got.Place != atStation("Alpha Centauri", Opt[string]{}, huttonMarket) {
				t.Errorf("place %+v, want Alpha Centauri with no station name", got.Place)
			}
			if w := StoredShipWarnings(v.StoredShips.Ships); !reflect.DeepEqual(w, []Warning{{Kind: WarnStationNotNamed, Count: 1}}) {
				t.Errorf("warnings %v, want one station not named", w)
			}
		})
	})
	t.Run("a_station_named_in_an_older_file", func(t *testing.T) {
		t.Run("modules", func(t *testing.T) {
			v := storedModulesFrom(t, track(moduleWalkFolder()))
			want := atStation("Alpha Centauri", Some(hutton), huttonMarket)
			if got := moduleOf(t, v.StoredModules, fsdCode); got.Place != want {
				t.Errorf("place %+v, want %+v, named by the older file", got.Place, want)
			}
			if got := moduleOf(t, newestOnly(moduleWalkFiles()).StoredModules(askedAt), fsdCode); got.Place.Station.Name.Given {
				t.Fatalf("the newest file alone names the station: %+v; the test shows nothing", got.Place)
			}
			if w := StoredModuleWarnings([]StoredModule{moduleOf(t, v.StoredModules, fsdCode)}); w != nil {
				t.Errorf("warnings %v, want none for a station named", w)
			}
		})
		t.Run("ships", func(t *testing.T) {
			v := storedShipsFrom(t, track(shipWalkFolder()))
			want := atStation("Alpha Centauri", Some(hutton), huttonMarket)
			if got := shipOf(t, v.StoredShips, cobraAtHutton); got.Place != want {
				t.Errorf("place %+v, want %+v, named by the older file", got.Place, want)
			}
			if got := shipOf(t, newestOnly(shipWalkFiles()).StoredShips(askedAt), cobraAtHutton); got.Place.Station.Name.Given {
				t.Fatalf("the newest file alone names the station: %+v; the test shows nothing", got.Place)
			}
			if w := StoredShipWarnings([]StoredShip{shipOf(t, v.StoredShips, cobraAtHutton)}); w != nil {
				t.Errorf("warnings %v, want none for a station named", w)
			}
		})
	})
	t.Run("a_station_no_file_names", func(t *testing.T) {
		want := atStation("Barnard's Star", Opt[string]{}, unnamedMarket)
		t.Run("modules", func(t *testing.T) {
			v := storedModulesFrom(t, track(moduleWalkFolder()))
			got := moduleOf(t, v.StoredModules, weaponCode)
			if got.Place != want {
				t.Errorf("place %+v, want %+v", got.Place, want)
			}
			if w := StoredModuleWarnings([]StoredModule{got}); !reflect.DeepEqual(w, []Warning{{Kind: WarnStationNotNamed, Count: 1}}) {
				t.Errorf("warnings %v, want one station not named", w)
			}
		})
		t.Run("ships", func(t *testing.T) {
			v := storedShipsFrom(t, track(shipWalkFolder()))
			got := shipOf(t, v.StoredShips, type6Unnamed)
			if got.Place != want {
				t.Errorf("place %+v, want %+v", got.Place, want)
			}
			if w := StoredShipWarnings([]StoredShip{got}); !reflect.DeepEqual(w, []Warning{{Kind: WarnStationNotNamed, Count: 1}}) {
				t.Errorf("warnings %v, want one station not named", w)
			}
		})
	})
	t.Run("in_transit_sent_for_in_an_older_file", func(t *testing.T) {
		want := StoredPlace{InTransit: true, ArrivesAt: Some(sentArrival()),
			Station: Station{System: Some("Sol"), Name: Some(lincoln), MarketID: Some(lincolnMarket)}}
		t.Run("modules", func(t *testing.T) {
			v := storedModulesFrom(t, track(moduleWalkFolder()))
			if got := moduleOf(t, v.StoredModules, scoopCode); got.Place != want {
				t.Errorf("place %+v, want %+v, from the fetch in the older file", got.Place, want)
			}
			if got := moduleOf(t, newestOnly(moduleWalkFiles()).StoredModules(askedAt), scoopCode); got.Place.ArrivesAt.Given {
				t.Fatalf("the newest file alone gives the arrival: %+v; the test shows nothing", got.Place)
			}
		})
		t.Run("ships", func(t *testing.T) {
			v := storedShipsFrom(t, track(shipWalkFolder()))
			if got := shipOf(t, v.StoredShips, sentShip); got.Place != want {
				t.Errorf("place %+v, want %+v, from the transfer in the older file", got.Place, want)
			}
			if got := shipOf(t, newestOnly(shipWalkFiles()).StoredShips(askedAt), sentShip); got.Place.ArrivesAt.Given {
				t.Fatalf("the newest file alone gives the arrival: %+v; the test shows nothing", got.Place)
			}
		})
	})
	t.Run("in_transit_with_no_sending_line", func(t *testing.T) {
		want := StoredPlace{InTransit: true}
		t.Run("modules", func(t *testing.T) {
			v := storedModulesFrom(t, track(moduleWalkFolder()))
			got := moduleOf(t, v.StoredModules, unsentCode)
			if got.Place != want {
				t.Errorf("place %+v, want in transit with no destination", got.Place)
			}
			if w := StoredModuleWarnings([]StoredModule{got}); w != nil {
				t.Errorf("warnings %v, want none", w)
			}
		})
		t.Run("ships", func(t *testing.T) {
			v := storedShipsFrom(t, track(shipWalkFolder()))
			got := shipOf(t, v.StoredShips, unsentShip)
			if got.Place != want {
				t.Errorf("place %+v, want in transit with no destination", got.Place)
			}
			if w := StoredShipWarnings([]StoredShip{got}); w != nil {
				t.Errorf("warnings %v, want none", w)
			}
		})
	})
	t.Run("a_ship_redeemed_in_an_older_file", func(t *testing.T) {
		t.Run("modules", func(t *testing.T) {
			// The shield generator ship 5 came with is discarded by the
			// retrieval that swaps it out: the older file says ship 5 was
			// redeemed.
			v := storedModulesFrom(t, track(moduleWalkFolder()))
			if slices.Contains(codesOf(v.StoredModules.Modules), shieldCode) {
				t.Errorf("stored %v, want no shield generator: it came with the redeemed ship", codesOf(v.StoredModules.Modules))
			}
			if got := codesOf(newestOnly(moduleWalkFiles()).StoredModules(askedAt).Modules); !slices.Contains(got, shieldCode) {
				t.Fatalf("the newest file alone stores no shield generator: %v; the test shows nothing", got)
			}
		})
	})
	t.Run("a_ships_name_and_ident_from_an_older_file", func(t *testing.T) {
		t.Run("ships", func(t *testing.T) {
			v := storedShipsFrom(t, track(shipWalkFolder()))
			if got := shipOf(t, v.StoredShips, namedOlderShip); got.Name != Some("Made Up Three") || got.Ident != Some("TP-03") {
				t.Errorf("name %v, ident %v; want the older loadout line's", got.Name, got.Ident)
			}
			if got := shipOf(t, newestOnly(shipWalkFiles()).StoredShips(askedAt), namedOlderShip); got.Name.Given || got.Ident.Given {
				t.Fatalf("the newest file alone gives a name %v or an ident %v; the test shows nothing", got.Name, got.Ident)
			}
		})
	})
	t.Run("same_answer_whatever_was_asked_before", func(t *testing.T) {
		before := map[string]func(t *testing.T, tr *Tracker){
			"nothing":  func(*testing.T, *Tracker) {},
			"status":   func(t *testing.T, tr *Tracker) { status(t, tr) },
			"vouchers": func(t *testing.T, tr *Tracker) { vouchersFrom(t, tr) },
		}
		t.Run("modules", func(t *testing.T) {
			before := maps.Clone(before)
			before["stored_modules"] = func(t *testing.T, tr *Tracker) { storedModulesFrom(t, tr) }
			first := storedModulesFrom(t, track(moduleWalkFolder())).StoredModules
			for name, ask := range before {
				tr := track(moduleWalkFolder())
				ask(t, tr)
				if got := storedModulesFrom(t, tr).StoredModules; !reflect.DeepEqual(got, first) {
					t.Errorf("after %s:\n%+v\nwant\n%+v, as when asked first", name, got, first)
				}
			}
			if reflect.DeepEqual(newestOnly(moduleWalkFiles()).StoredModules(askedAt), first) {
				t.Fatal("the newest file alone gives the same answer; the test shows nothing")
			}
		})
		t.Run("ships", func(t *testing.T) {
			before := maps.Clone(before)
			before["stored_ships"] = func(t *testing.T, tr *Tracker) { storedShipsFrom(t, tr) }
			v := storedShipsFrom(t, track(shipWalkFolder()))
			for name, ask := range before {
				tr := track(shipWalkFolder())
				ask(t, tr)
				got := storedShipsFrom(t, tr)
				if !reflect.DeepEqual(got.StoredShips, v.StoredShips) || !reflect.DeepEqual(got.Flying, v.Flying) {
					t.Errorf("after %s:\n%+v flying %+v\nwant\n%+v flying %+v, as when asked first", name, got.StoredShips, got.Flying, v.StoredShips, v.Flying)
				}
			}
			if reflect.DeepEqual(newestOnly(shipWalkFiles()).StoredShips(askedAt), v.StoredShips) {
				t.Fatal("the newest file alone gives the same answer; the test shows nothing")
			}
		})
	})
	t.Run("other_questions_walk_no_further", func(t *testing.T) {
		// No other question has the need of the whole look-back.
		for name, needs := range map[string][]Need{
			"place": placeNeeds, "status": statusNeeds, "loadout": loadoutNeeds, "route": routeNeeds,
			"materials": materialsNeeds, "engineers": engineersNeeds, "ranks": ranksNeeds, "missions": missionsNeeds,
			"vouchers": vouchersNeeds, "cargo": cargoNeeds, "engineering inputs": engineeringInputsNeeds,
		} {
			if slices.ContainsFunc(needs, func(n Need) bool { return n.Name == needWholeLookBack.Name }) {
				t.Errorf("the %s question needs %q", name, needWholeLookBack.Name)
			}
		}
		for name, needs := range map[string][]Need{"stored modules": storedModulesNeeds, "stored ships": storedShipsNeeds} {
			if !slices.ContainsFunc(needs, func(n Need) bool { return n.Name == needWholeLookBack.Name }) {
				t.Errorf("the %s question does not need %q", name, needWholeLookBack.Name)
			}
		}
		// Over a folder whose newest file meets their needs, they read no
		// older file.
		asked := map[string]func(t *testing.T, tr *Tracker){
			"status":  func(t *testing.T, tr *Tracker) { status(t, tr) },
			"place":   func(t *testing.T, tr *Tracker) { place(t, tr) },
			"loadout": func(t *testing.T, tr *Tracker) { loadout(t, tr) },
			"materials": func(t *testing.T, tr *Tracker) {
				if _, err := tr.Materials(t.Context()); err != nil {
					t.Fatal(err)
				}
			},
			"engineering inputs": func(t *testing.T, tr *Tracker) {
				if _, err := tr.EngineeringInputs(t.Context()); err != nil {
					t.Fatal(err)
				}
			},
			"cargo": func(t *testing.T, tr *Tracker) {
				if _, err := tr.Cargo(t.Context()); err != nil {
					t.Fatal(err)
				}
			},
		}
		for name, ask := range asked {
			src := moduleWalkFolder()
			ask(t, track(src))
			if src.olderCalls != 0 {
				t.Errorf("the %s question asked for %d older files, want none", name, src.olderCalls)
			}
		}
		// After a stored question has walked, what it read serves them.
		src := moduleWalkFolder()
		tr := track(src)
		storedModulesFrom(t, tr)
		calls := src.olderCalls
		for name, ask := range asked {
			ask(t, tr)
			if src.olderCalls != calls {
				t.Errorf("the %s question after the stored modules asked for %d more older files, want none", name, src.olderCalls-calls)
			}
		}
	})
}
