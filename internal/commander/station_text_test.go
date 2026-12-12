package commander

import (
	"slices"
	"testing"
)

// Every station symbol and display text of these tests is made up, in the
// form the game writes a station it names by a symbol.

// The made-up stations of the display text tests.
const (
	symbolStation = "$MADE_UP_Station:#index=1;"
	symbolText    = "Made Up Station"
	symbolMarket  = MarketID(3700000001)
	otherSymbol   = "$MADE_UP_Other:#index=2;"
	otherText     = "Another Made Up Station"
	otherMarket   = MarketID(3700000002)
)

// dockedWithText returns a Docked at a station named by a symbol, with its
// display text, in Sol.
func dockedWithText(minutes int, name, text string, market MarketID) Docked {
	return Docked{Stamp: st(minutes), System: Some(origin), StationName: name, StationText: Some(text),
		StationType: Some("Coriolis"), MarketID: Some(market)}
}

// storedHere returns a StoredShipsListed written at a station, with one ship
// stored there and none elsewhere.
func storedHere(minutes int, name string, market MarketID) StoredShipsListed {
	return StoredShipsListed{Stamp: st(minutes), StationName: Some(name), System: Some(origin), MarketID: Some(market),
		Here: []ListedShip{{ShipID: 7, TypeCode: "eagle", TypeName: Some("Eagle")}}}
}

// modulesAt returns a StoredModulesListed written at a station, with one
// module stored at each market given, in Sol.
func modulesAt(minutes int, name string, market MarketID, stored ...MarketID) StoredModulesListed {
	e := StoredModulesListed{Stamp: st(minutes), StationName: Some(name), System: Some(origin), MarketID: Some(market)}
	for i, m := range stored {
		e.Items = append(e.Items, ListedModule{Name: "int_hyperdrive_size5_class5", StorageSlot: Some(i + 1),
			System: Some(origin), MarketID: Some(m)})
	}
	return e
}

func TestStationDisplayText(t *testing.T) {
	t.Run("shown_in_every_view", func(t *testing.T) {
		s := applied(login(0, pilot, pilotFID), jumped(0, origin), activeList(0),
			dockedWithText(1, symbolStation, symbolText, symbolMarket),
			acceptance(2, 1, 600),
			MissionRedirected{Stamp: st(3), ID: 1, NewSystem: Some(origin), NewStation: Some(symbolStation)},
			storedHere(4, symbolStation, symbolMarket),
			modulesAt(5, symbolStation, symbolMarket, symbolMarket))
		if p := s.Place(); p.Station != symbolText || p.StationType != "Coriolis" {
			t.Errorf("place = %+v, want the station shown by its display text", p)
		}
		r := missionOf(t, missionsAt(t, s, 6), 1)
		if r.OriginStation != Some(symbolText) || r.DestinationStation != Some(symbolText) {
			t.Errorf("mission = %+v, want its origin and destination shown by the display text", r)
		}
		ships := s.StoredShips(at(6))
		if ships.QuotedTo.Name != Some(symbolText) || len(ships.Ships) != 1 || ships.Ships[0].Place.Station.Name != Some(symbolText) {
			t.Errorf("stored ships = %+v, want the list's station and the ship's shown by the display text", ships)
		}
		modules := s.StoredModules(at(6))
		if modules.QuotedTo.Name != Some(symbolText) || len(modules.Modules) != 1 || modules.Modules[0].Place.Station.Name != Some(symbolText) {
			t.Errorf("stored modules = %+v, want the list's station and the module's shown by the display text", modules)
		}
	})

	t.Run("a_line_without_the_twin_names_the_same_station", func(t *testing.T) {
		s := applied(login(0, pilot, pilotFID), jumped(0, origin),
			dockedWithText(1, symbolStation, symbolText, symbolMarket),
			Disembarked{Stamp: st(2), System: Some(origin), OnStation: Some(true), StationName: Some(symbolStation)})
		// The Disembarked names the station held, by its plain name: its type
		// and market are kept, and it is shown by the Docked's text.
		if p := s.Place(); p.Station != symbolText || p.StationType != "Coriolis" {
			t.Errorf("place after a Disembarked with no twin = %+v, want the same station, its type kept, shown by its text", p)
		}
		if got := s.StationName(symbolMarket); got != Some(symbolStation) {
			t.Errorf("the name kept by market id = %v, want the plain name %q", got, symbolStation)
		}
		// A list's head that names the station with no twin shows it by the
		// text another line gave it.
		s.Apply(storedHere(3, symbolStation, symbolMarket))
		if got := s.StoredShips(at(4)).QuotedTo.Name; got != Some(symbolText) {
			t.Errorf("a list's head with no twin = %v, want the station shown by its text", got)
		}
	})

	t.Run("redirected_back_to_its_origin", func(t *testing.T) {
		base := []Event{login(0, pilot, pilotFID), jumped(0, origin), activeList(0),
			dockedWithText(1, symbolStation, symbolText, symbolMarket), acceptance(2, 1, 600)}
		// A redirect names the station by its plain name, as the origin is
		// held: the mission is ready to hand in.
		s := applied(append(slices.Clone(base),
			MissionRedirected{Stamp: st(3), ID: 1, NewSystem: Some(origin), NewStation: Some(symbolStation)})...)
		if r := missionOf(t, missionsAt(t, s, 4), 1); r.Status != MissionIsReadyToHandIn {
			t.Errorf("redirected back by the plain name = %+v, want ready to hand in", r)
		}
		// The origin held is the plain name, not the text: a redirect that
		// names the text sends the mission elsewhere, as it would before.
		s = applied(append(slices.Clone(base),
			MissionRedirected{Stamp: st(3), ID: 1, NewSystem: Some(origin), NewStation: Some(symbolText)})...)
		if r := missionOf(t, missionsAt(t, s, 4), 1); r.Status != MissionIsActive || r.OriginStation != Some(symbolText) {
			t.Errorf("redirected by the display text = %+v, want active, the origin shown by its text", r)
		}
	})

	t.Run("the_latest_text_is_shown", func(t *testing.T) {
		s := applied(login(0, pilot, pilotFID), jumped(0, origin),
			dockedWithText(1, symbolStation, symbolText, symbolMarket),
			Undocked{Stamp: st(2), StationName: Some(symbolStation), StationText: Some("A Renamed Made Up Station"), MarketID: Some(symbolMarket)},
			dockedWithText(3, otherSymbol, otherText, otherMarket),
			Undocked{Stamp: st(4), StationName: Some(otherSymbol), MarketID: Some(otherMarket)},
			locatedDockedWithText(5, symbolStation, "The Latest Made Up Station", symbolMarket))
		if p := s.Place(); p.Station != "The Latest Made Up Station" {
			t.Errorf("place = %q, want the text of the latest line that gave one", p.Station)
		}
		// An Undocked with no twin keeps the text another line gave.
		s.Apply(modulesAt(6, otherSymbol, otherMarket))
		if got := s.StoredModules(at(7)).QuotedTo.Name; got != Some(otherText) {
			t.Errorf("a station whose last line gave no twin = %v, want the text an earlier line gave", got)
		}
	})

	t.Run("a_name_with_no_text_is_shown_as_written", func(t *testing.T) {
		s := applied(login(0, pilot, pilotFID), jumped(0, origin),
			dockedWithText(1, symbolStation, symbolText, symbolMarket),
			Undocked{Stamp: st(2)},
			Docked{Stamp: st(3), System: Some(origin), StationName: originDock, MarketID: Some(otherMarket)})
		if p := s.Place(); p.Station != originDock {
			t.Errorf("place at a station no line gave a text = %q, want its name as written", p.Station)
		}
		// A display text that is not given or empty is kept for no name.
		s = applied(login(0, pilot, pilotFID), jumped(0, origin),
			Docked{Stamp: st(1), System: Some(origin), StationName: symbolStation, StationText: Some(""), MarketID: Some(symbolMarket)})
		if p := s.Place(); p.Station != symbolStation {
			t.Errorf("place after an empty display text = %q, want the name as written", p.Station)
		}
	})

	t.Run("a_name_in_other_capitals_is_shown_by_its_text", func(t *testing.T) {
		s := applied(login(0, pilot, pilotFID), jumped(0, origin),
			dockedWithText(1, symbolStation, symbolText, symbolMarket),
			Undocked{Stamp: st(2)},
			Docked{Stamp: st(3), System: Some(origin), StationName: "$made_up_station:#INDEX=1;", MarketID: Some(otherMarket)})
		if p := s.Place(); p.Station != symbolText {
			t.Errorf("place at the station named in other capitals = %q, want its text", p.Station)
		}
	})

	t.Run("stored_rows_are_ordered_by_the_name_shown", func(t *testing.T) {
		// By the names held, otherSymbol ("$MADE_UP_O…") comes before
		// symbolStation ("$MADE_UP_S…"); by the names shown, symbolStation's
		// text ("A …") comes before otherSymbol's ("Z …"): the rows follow
		// the names shown.
		s := applied(login(0, pilot, pilotFID), jumped(0, origin),
			dockedWithText(1, symbolStation, "A Made Up Station", symbolMarket), Undocked{Stamp: st(2)},
			dockedWithText(3, otherSymbol, "Z Made Up Station", otherMarket),
			modulesAt(4, otherSymbol, otherMarket, otherMarket, symbolMarket))
		var names []string
		for _, m := range s.StoredModules(at(5)).Modules {
			names = append(names, m.Place.Station.Name.Value)
		}
		if want := []string{"A Made Up Station", "Z Made Up Station"}; !slices.Equal(names, want) {
			t.Errorf("stored modules by station = %v, want %v", names, want)
		}
	})
}

// locatedDockedWithText returns a Located docked at a station named by a
// symbol, with its display text, in Sol.
func locatedDockedWithText(minutes int, name, text string, market MarketID) Located {
	l := locatedDocked(minutes, origin, name, "Coriolis")
	l.StationText, l.MarketID = Some(text), Some(market)
	return l
}
