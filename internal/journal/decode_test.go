package journal

import (
	"encoding/json"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// decodeOne decodes a line that must give exactly one event.
func decodeOne(t *testing.T, line string) commander.Event {
	t.Helper()
	events, known, ok := decodeLine([]byte(line))
	if !known || !ok || len(events) != 1 {
		t.Fatalf("decodeLine: known=%v ok=%v events=%d, want true true 1, for %s", known, ok, len(events), line)
	}
	return events[0]
}

// TestDecodeTable checks that each journal line of the table decodes into
// its event, with each field it keeps.
func TestDecodeTable(t *testing.T) {
	at := clock(2026, 12, 1, 18, 0)
	stamp := commander.Stamp{At: at}
	sol := commander.SystemAddress(journaltest.DefaultSystemAddress)
	market := commander.MarketID(journaltest.DefaultMarketID)
	str := commander.Some[string]
	yes, no := commander.Some(true), commander.Some(false)

	tested := map[string]bool{}
	for _, tc := range []struct {
		name string
		line string
		want commander.Event
	}{
		{"Commander", journaltest.Commander{At: at}.Line(), commander.Login{
			Stamp: stamp, AccountID: str(journaltest.DefaultFID), Name: journaltest.DefaultCommander,
		}},
		{"LoadGame", journaltest.LoadGame{At: at, ShipID: 7, Credits: 5000, Loan: 100, StartLanded: true}.Line(), commander.GameLoaded{
			Stamp:         stamp,
			AccountID:     str(journaltest.DefaultFID),
			Name:          journaltest.DefaultCommander,
			Vessel:        str(journaltest.DefaultShip),
			VesselName:    str(journaltest.DefaultShipLocalised),
			ShipID:        commander.Some(commander.ShipID(7)),
			ShipName:      str(journaltest.DefaultShipName),
			ShipIdent:     str(journaltest.DefaultShipIdent),
			Credits:       5000,
			Loan:          100,
			StartedLanded: yes,
		}},
		{"Location", journaltest.Location{At: at, Docked: true, Body: journaltest.DefaultStation, BodyType: "Station", OnFoot: true, Taxi: true}.Line(), commander.Located{
			Stamp:       stamp,
			System:      journaltest.DefaultSystem,
			Address:     sol,
			Body:        str(journaltest.DefaultStation),
			BodyType:    str("Station"),
			Docked:      yes,
			StationName: str(journaltest.DefaultStation),
			StationType: str(journaltest.DefaultStationType),
			MarketID:    commander.Some(market),
			OnFoot:      yes,
			InSRV:       no,
			Taxi:        yes,
			Multicrew:   no,
		}},
		{"FSDJump", journaltest.FSDJump{At: at, Multicrew: true}.Line(), commander.Jumped{
			Stamp:     stamp,
			System:    journaltest.DefaultSystem,
			Address:   sol,
			Body:      str(journaltest.DefaultSystem),
			BodyType:  str("Star"),
			Taxi:      no,
			Multicrew: yes,
		}},
		{"CarrierJump", journaltest.CarrierJump{At: at, Docked: true}.Line(), commander.CarrierJumped{
			Stamp:       stamp,
			System:      journaltest.DefaultSystem,
			Address:     sol,
			Body:        str(journaltest.DefaultBody),
			BodyType:    str(journaltest.DefaultBodyType),
			Docked:      yes,
			StationName: str(journaltest.DefaultCarrier),
			StationType: str(journaltest.DefaultCarrierType),
			MarketID:    commander.Some(market),
		}},
		{"Docked", journaltest.Docked{At: at, Taxi: true}.Line(), commander.Docked{
			Stamp:       stamp,
			System:      str(journaltest.DefaultSystem),
			Address:     commander.Some(sol),
			StationName: journaltest.DefaultStation,
			StationType: str(journaltest.DefaultStationType),
			MarketID:    commander.Some(market),
			Taxi:        yes,
			Multicrew:   no,
		}},
		{"Undocked", journaltest.Undocked{At: at}.Line(), commander.Undocked{
			Stamp: stamp, StationName: str(journaltest.DefaultStation), MarketID: commander.Some(market),
		}},
		{"SupercruiseEntry", journaltest.SupercruiseEntry{At: at}.Line(), commander.SupercruiseEntered{
			Stamp: stamp, System: str(journaltest.DefaultSystem), Address: commander.Some(sol),
		}},
		{"SupercruiseExit", journaltest.SupercruiseExit{At: at}.Line(), commander.SupercruiseLeft{
			Stamp:    stamp,
			System:   str(journaltest.DefaultSystem),
			Address:  commander.Some(sol),
			Body:     str(journaltest.DefaultBody),
			BodyType: str(journaltest.DefaultBodyType),
		}},
		{"ApproachBody", journaltest.ApproachBody{At: at}.Line(), commander.BodyApproached{
			Stamp: stamp, System: str(journaltest.DefaultSystem), Address: commander.Some(sol), Body: journaltest.DefaultBody,
		}},
		{"LeaveBody", journaltest.LeaveBody{At: at}.Line(), commander.BodyLeft{
			Stamp: stamp, System: str(journaltest.DefaultSystem), Address: commander.Some(sol), Body: str(journaltest.DefaultBody),
		}},
		{"Touchdown", journaltest.Touchdown{At: at, PlayerControlled: true, OnPlanet: true}.Line(), commander.TouchedDown{
			Stamp: stamp, Body: str(journaltest.DefaultBody), PlayerControlled: yes, OnStation: no, OnPlanet: yes,
		}},
		{"Liftoff", journaltest.Liftoff{At: at, OnStation: true}.Line(), commander.LiftedOff{
			Stamp: stamp, Body: str(journaltest.DefaultBody), PlayerControlled: no, OnStation: yes, OnPlanet: no,
		}},
		{"Embark", journaltest.Embark{At: at, SRV: true, OnStation: true}.Line(), commander.Boarded{
			Stamp:       stamp,
			SRV:         yes,
			Taxi:        no,
			Multicrew:   no,
			OnStation:   yes,
			OnPlanet:    no,
			System:      str(journaltest.DefaultSystem),
			Address:     commander.Some(sol),
			Body:        str(journaltest.DefaultBody),
			StationName: str(journaltest.DefaultStation),
			StationType: str(journaltest.DefaultStationType),
			MarketID:    commander.Some(market),
		}},
		{"Disembark", journaltest.Disembark{At: at, Taxi: true, OnPlanet: true}.Line(), commander.Disembarked{
			Stamp:     stamp,
			SRV:       no,
			Taxi:      yes,
			Multicrew: no,
			OnStation: no,
			OnPlanet:  yes,
			System:    str(journaltest.DefaultSystem),
			Address:   commander.Some(sol),
			Body:      str(journaltest.DefaultBody),
		}},
		{"Died", journaltest.Died{At: at}.Line(), commander.Died{Stamp: stamp}},
		{"Resurrect", journaltest.Resurrect{At: at}.Line(), commander.Resurrected{Stamp: stamp}},
		{"Shutdown", journaltest.Shutdown{At: at}.Line(), commander.GameClosed{Stamp: stamp}},
		{"Missions", journaltest.Missions{At: at}.Line(), commander.LoginListsArrived{Stamp: stamp}},
		{"Loadout", journaltest.Loadout{At: at, ShipID: 7}.Line(), commander.ShipSeen{
			Stamp:     stamp,
			TypeCode:  journaltest.DefaultShipCode,
			ShipID:    7,
			ShipName:  str(journaltest.DefaultShipName),
			ShipIdent: str(journaltest.DefaultShipIdent),
		}},
		{"ShipyardSwap", journaltest.ShipyardSwap{At: at}.Line(), commander.ShipSwitched{
			Stamp:    stamp,
			TypeCode: journaltest.DefaultOtherShip,
			TypeName: str(journaltest.DefaultOtherShipLocalised),
			ShipID:   journaltest.DefaultOtherShipID,
		}},
		{"ShipyardNew", journaltest.ShipyardNew{At: at, NewShipID: 8}.Line(), commander.ShipSwitched{
			Stamp:    stamp,
			TypeCode: journaltest.DefaultOtherShip,
			TypeName: str(journaltest.DefaultOtherShipLocalised),
			ShipID:   8,
		}},
		{"SetUserShipName", journaltest.SetUserShipName{At: at, ShipID: 7, UserShipName: "Made Up Two", UserShipID: "TP-02"}.Line(), commander.ShipRenamed{
			Stamp:     stamp,
			ShipID:    7,
			ShipName:  str("Made Up Two"),
			ShipIdent: str("TP-02"),
		}},
	} {
		tested[tc.name] = true
		t.Run(tc.name, func(t *testing.T) {
			if _, ok := decoders[tc.name]; !ok {
				t.Fatalf("the table has no row for %s", tc.name)
			}
			got := decodeOne(t, tc.line)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("decoded\n%+v\nwant\n%+v", got, tc.want)
			}
			if got.When() != at {
				t.Errorf("When() = %v, want the line's time %v", got.When(), at)
			}
		})
	}
	for name := range decoders {
		if !tested[name] {
			t.Errorf("the table has a row for %s and this test has no case for it", name)
		}
	}
}

// requiredKeys are the keys without which a line is dropped: the time, the
// event's name, and the fields commander declares as required. Every other
// key may be absent.
var requiredKeys = map[string][]string{
	"Commander":       {"Name"},
	"LoadGame":        {"Commander", "Credits", "Loan"},
	"Location":        {"StarSystem", "SystemAddress"},
	"FSDJump":         {"StarSystem", "SystemAddress"},
	"CarrierJump":     {"StarSystem", "SystemAddress"},
	"Docked":          {"StationName"},
	"ApproachBody":    {"Body"},
	"Loadout":         {"Ship", "ShipID"},
	"ShipyardSwap":    {"ShipType", "ShipID"},
	"ShipyardNew":     {"ShipType", "NewShipID"},
	"SetUserShipName": {"ShipID"},
}

// isRequired reports whether a line of the event is dropped without key.
func isRequired(event, key string) bool {
	return key == "timestamp" || key == "event" || slices.Contains(requiredKeys[event], key)
}

// TestOptionalFieldsMayBeAbsent checks that a line that lacks an optional
// field is decoded, with the field not given, and that only a required
// field's absence drops a line.
func TestOptionalFieldsMayBeAbsent(t *testing.T) {
	t.Run("location_without_a_station", func(t *testing.T) {
		got := decodeOne(t, journaltest.Location{}.Line()).(commander.Located)
		if got.StationName.Given || got.StationType.Given || got.MarketID.Given {
			t.Errorf("a Location off a station gave a station: %+v", got)
		}
		if got.Docked != commander.Some(false) || got.System != journaltest.DefaultSystem {
			t.Errorf("a Location off a station lost what it holds: %+v", got)
		}
	})

	t.Run("load_game_without_a_ship_name", func(t *testing.T) {
		got := decodeOne(t, journaltest.LoadGame{Omit: []string{"ShipName", "ShipIdent"}}.Line()).(commander.GameLoaded)
		if got.ShipName.Given || got.ShipIdent.Given {
			t.Errorf("a LoadGame with no ship name gave one: %+v", got)
		}
		if got.Name != journaltest.DefaultCommander || got.Credits != journaltest.DefaultCredits {
			t.Errorf("a LoadGame with no ship name lost what it holds: %+v", got)
		}
	})

	t.Run("liftoff_without_a_body", func(t *testing.T) {
		got := decodeOne(t, journaltest.Liftoff{OnStation: true, Omit: []string{"Body"}}.Line()).(commander.LiftedOff)
		if got.Body.Given || got.OnStation != commander.Some(true) {
			t.Errorf("a Liftoff with no body = %+v, want no body and on a station", got)
		}
	})

	t.Run("load_game_on_foot_without_a_ship", func(t *testing.T) {
		got := decodeOne(t, journaltest.LoadGame{Omit: []string{"Ship_Localised", "ShipID", "ShipName", "ShipIdent", "FID"}}.Line()).(commander.GameLoaded)
		if got.VesselName.Given || got.ShipID.Given || got.AccountID.Given || !got.Vessel.Given {
			t.Errorf("a LoadGame with only a vessel code = %+v", got)
		}
	})

	t.Run("shipyard_lines_without_a_display_name", func(t *testing.T) {
		// The game leaves the display name out when it equals the code.
		for _, line := range []string{
			journaltest.ShipyardSwap{ShipType: "Asp", Omit: []string{"ShipType_Localised"}}.Line(),
			journaltest.ShipyardNew{ShipType: "Asp", Omit: []string{"ShipType_Localised"}}.Line(),
		} {
			got := decodeOne(t, line).(commander.ShipSwitched)
			if got.TypeName.Given || got.TypeCode != "Asp" {
				t.Errorf("a shipyard line with no display name = %+v, want the code and no name", got)
			}
		}
	})

	t.Run("loadout_and_rename_without_a_name_or_ident", func(t *testing.T) {
		seen := decodeOne(t, journaltest.Loadout{Omit: []string{"ShipName", "ShipIdent"}}.Line()).(commander.ShipSeen)
		if seen.ShipName.Given || seen.ShipIdent.Given || seen.ShipID != journaltest.DefaultShipID {
			t.Errorf("a Loadout with no name or ident = %+v", seen)
		}
		renamed := decodeOne(t, journaltest.SetUserShipName{Omit: []string{"UserShipName", "UserShipId"}}.Line()).(commander.ShipRenamed)
		if renamed.ShipName.Given || renamed.ShipIdent.Given || renamed.ShipID != journaltest.DefaultShipID {
			t.Errorf("a SetUserShipName with no name or ident = %+v", renamed)
		}
	})

	t.Run("every_optional_key", func(t *testing.T) {
		for event, build := range journaltest.Every() {
			if event == "Fileheader" {
				continue
			}
			for _, key := range keysOf(t, build()) {
				if isRequired(event, key) {
					continue
				}
				if _, known, ok := decodeLine([]byte(build(key))); !known || !ok {
					t.Errorf("%s without %s: known=%v ok=%v, want the line kept", event, key, known, ok)
				}
			}
		}
	})

	t.Run("every_required_key", func(t *testing.T) {
		for event, build := range journaltest.Every() {
			if event == "Fileheader" {
				continue
			}
			for _, key := range keysOf(t, build()) {
				if !isRequired(event, key) {
					continue
				}
				if events, _, ok := decodeLine([]byte(build(key))); ok || events != nil {
					t.Errorf("%s without %s: ok=%v and %d events, want the line dropped", event, key, ok, len(events))
				}
			}
		}
	})

	t.Run("a_value_of_the_wrong_type_drops_the_line", func(t *testing.T) {
		for _, line := range []string{
			`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Docked", "StationName":"Abraham Lincoln", "MarketID":"3000000001" }`,
			`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Liftoff", "OnStation":"yes" }`,
			`{ "timestamp":"yesterday", "event":"Died" }`,
			`{ "timestamp":"2026-12-01T18:00:00Z", "event":"LoadGame", "Commander":"Test Pilot", "Credits":1.5, "Loan":0 }`,
		} {
			if _, _, ok := decodeLine([]byte(line)); ok {
				t.Errorf("a line with a value of the wrong type was kept: %s", line)
			}
		}
	})

	t.Run("null_is_not_given", func(t *testing.T) {
		got := decodeOne(t, `{ "timestamp":"2026-12-01T18:00:00Z", "event":"Undocked", "StationName":null, "MarketID":null }`).(commander.Undocked)
		if got.StationName.Given || got.MarketID.Given {
			t.Errorf("an Undocked with null values = %+v, want neither given", got)
		}
	})
}

// TestLargeIdsDecodeExactly checks that ids above 2^53, which a float
// cannot hold, decode to the exact value, and that an id written as a
// fraction drops the line rather than being rounded.
func TestLargeIdsDecodeExactly(t *testing.T) {
	const above = uint64(1)<<53 + 1 // a float rounds it to 2^53
	const top = uint64(math.MaxUint64)

	loc := decodeOne(t, journaltest.Location{Docked: true, SystemAddress: above, MarketID: top}.Line()).(commander.Located)
	if loc.Address != commander.SystemAddress(above) || loc.MarketID != commander.Some(commander.MarketID(top)) {
		t.Errorf("Location ids = %d, %d; want %d, %d", loc.Address, loc.MarketID.Value, above, top)
	}
	game := decodeOne(t, journaltest.LoadGame{ShipID: top - 1}.Line()).(commander.GameLoaded)
	if game.ShipID != commander.Some(commander.ShipID(top-1)) {
		t.Errorf("LoadGame ShipID = %d, want %d", game.ShipID.Value, top-1)
	}
	docked := decodeOne(t, journaltest.Docked{SystemAddress: top, MarketID: above}.Line()).(commander.Docked)
	if docked.Address != commander.Some(commander.SystemAddress(top)) || docked.MarketID != commander.Some(commander.MarketID(above)) {
		t.Errorf("Docked ids = %d, %d; want %d, %d", docked.Address.Value, docked.MarketID.Value, top, above)
	}
	for _, id := range []string{"9007199254740993.0", "9.007199254740993e15", "-1", "18446744073709551616"} {
		line := `{ "timestamp":"2026-12-01T18:00:00Z", "event":"FSDJump", "StarSystem":"Sol", "SystemAddress":` + id + ` }`
		if _, _, ok := decodeLine([]byte(line)); ok {
			t.Errorf("an id written as %s was kept", id)
		}
	}
}

// TestOnlyKnownEventsAreDecoded checks that a line is decoded only when its
// event has a decoder: any other line is skipped without being parsed, so
// even one whose rest is not JSON is not counted as dropped.
func TestOnlyKnownEventsAreDecoded(t *testing.T) {
	unknown := []string{
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Music", "MusicTrack":"NoTrack" }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Fileheader", "part":1 }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Scan", "Rings":[ {"Name":`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"commander", "Name":"Test Pilot" }`,
	}
	for _, line := range unknown {
		if events, known, ok := decodeLine([]byte(line)); known || !ok || events != nil {
			t.Errorf("decodeLine(%s) = %d events, known=%v ok=%v; want none, unknown, not dropped", line, len(events), known, ok)
		}
	}

	f := journaltest.New(t)
	file := f.Start(journaltest.Name(clock(2026, 12, 1, 10, 0), 1))
	file.Line(header(clock(2026, 12, 1, 18, 0)))
	file.Lines(unknown...)
	file.Line(login(clock(2026, 12, 1, 18, 1), "Test Pilot"))
	b := one(t, open(f))
	if b.Lines != len(unknown)+2 || b.Dropped != 0 || len(b.Events) != 1 {
		t.Errorf("batch: lines=%d dropped=%d events=%d, want %d 0 1", b.Lines, b.Dropped, len(b.Events), len(unknown)+2)
	}
}

// TestChatAndSocialLinesHaveNoDecoder checks that no line of chat, friends,
// wings or crew, nor any other line that names other players, has a
// decoder, so none is ever read.
func TestChatAndSocialLinesHaveNoDecoder(t *testing.T) {
	for _, event := range []string{
		"ReceiveText", "SendText", "Friends",
		"WingAdd", "WingInvite", "WingJoin", "WingLeave",
		"CrewMemberJoins", "CrewMemberQuits", "CrewMemberRoleChange", "CrewLaunchFighter",
		"JoinACrew", "QuitACrew", "KickCrewMember", "EndCrewSession", "ChangeCrewRole",
		"PVPKill", "Interdicted", "Interdiction", "EscapeInterdiction",
	} {
		if _, ok := decoders[event]; ok {
			t.Errorf("%s has a decoder", event)
		}
		line := `{ "timestamp":"2026-12-01T18:00:00Z", "event":"` + event + `", "From":"Made Up", "Name":"Made Up" }`
		if events, known, _ := decodeLine([]byte(line)); known || events != nil {
			t.Errorf("a %s line was decoded", event)
		}
	}
}

// TestEveryBuilderWritesALineItsDecoderReads checks that each of
// journaltest's builders writes a line the reader decodes, with its default
// values, and that every row of the decoder table has a builder. It sits
// here because a test file of journaltest may not import journal.
func TestEveryBuilderWritesALineItsDecoderReads(t *testing.T) {
	builders := journaltest.Every()
	for event, build := range builders {
		line := build()
		if name, ok := eventName([]byte(line)); !ok || name != event {
			t.Errorf("the %s builder writes a line whose event is %q", event, name)
			continue
		}
		if event == "Fileheader" {
			if h, ok := decodeHeader([]byte(line)); !ok || !h.Known || h.Started != journaltest.DefaultTime {
				t.Errorf("the Fileheader builder's line gives header %+v, ok=%v", h, ok)
			}
			continue
		}
		events, known, ok := decodeLine([]byte(line))
		if !known || !ok || len(events) != 1 {
			t.Errorf("the %s builder's line: known=%v ok=%v events=%d, want true true 1", event, known, ok, len(events))
			continue
		}
		if events[0].When() != journaltest.DefaultTime {
			t.Errorf("the %s builder's line gives the time %v, want %v", event, events[0].When(), journaltest.DefaultTime)
		}
	}
	for event := range decoders {
		if _, ok := builders[event]; !ok {
			t.Errorf("the decoder table has a row for %s and journaltest has no builder for it", event)
		}
	}
}

// FuzzDecodeLine checks that no line, however malformed, makes decoding
// panic, and that what it returns is consistent: an unknown line gives no
// event and is not dropped, a dropped line gives no event, and a decoded
// line gives at least one.
func FuzzDecodeLine(f *testing.F) {
	for event, build := range journaltest.Every() {
		line := build()
		f.Add(line)
		f.Add(line[:len(line)/2])
		if event != "Fileheader" {
			for _, key := range requiredKeys[event] {
				f.Add(build(key))
			}
		}
	}
	for _, seed := range []string{
		journaltest.NotJSON,
		journaltest.LoadGame{ShipID: math.MaxUint64}.Line(),
		journaltest.Loadout{ShipID: math.MaxUint64}.Line(),
		journaltest.ShipyardNew{NewShipID: math.MaxUint64, Omit: []string{"ShipType_Localised"}}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"ShipyardSwap", "ShipType":"eagle", "ShipID":-2 }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"SetUserShipName", "ShipID":1, "UserShipName":null, "UserShipId":7 }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"ReceiveText", "From":"Made Up" }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Location", "SystemAddress":-1, "StarSystem":"Sol" }`,
		`{ "event":"Docked", "StationName":{"a":[1,2]} }`,
		`{}`, `[]`, `null`, ``,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, line string) {
		events, known, ok := decodeLine([]byte(line))
		switch {
		case !known && (!ok || events != nil):
			t.Fatalf("an unknown line gave %d events, ok=%v", len(events), ok)
		case known && !ok && events != nil:
			t.Fatalf("a dropped line gave %d events", len(events))
		case known && ok && len(events) == 0:
			t.Fatalf("a decoded line gave no event")
		}
		for _, e := range events {
			if e == nil {
				t.Fatalf("a decoded line gave a nil event")
			}
			_ = e.When()
		}
	})
}

// keysOf returns the top-level keys of a line, sorted, and fails the test
// when the line is not one JSON object.
func keysOf(t *testing.T, line string) []string {
	t.Helper()
	var obj map[string]json.RawMessage
	if err := json.Unmarshal([]byte(line), &obj); err != nil {
		t.Fatalf("the line is not a JSON object: %v: %s", err, line)
	}
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
