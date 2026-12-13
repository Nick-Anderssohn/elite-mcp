package journaltest

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestWritesLinesAsTheGameDoes checks that the folder this package writes
// is what the game writes: CR LF line ends, both name formats, a file held
// open while it is read, a byte-order mark, a line in two writes, a line
// that is not JSON, and builders that write the game's keys.
func TestWritesLinesAsTheGameDoes(t *testing.T) {
	at := time.Date(2026, 12, 1, 23, 36, 54, 0, time.UTC)

	t.Run("cr_lf", func(t *testing.T) {
		f := New(t)
		f.Journal("Journal.2026-12-01T233654.01.log", Fileheader{}.Line(), Commander{}.Line())
		data := read(t, f, "Journal.2026-12-01T233654.01.log")
		if got := bytes.Count(data, []byte("\r\n")); got != 2 {
			t.Errorf("the file holds %d CR LF, want 2", got)
		}
		if got := bytes.Count(data, []byte("\n")); got != 2 {
			t.Errorf("the file holds %d LF, want 2, each after a CR", got)
		}
		if !bytes.HasSuffix(data, []byte("}\r\n")) {
			t.Errorf("the file does not end in }\\r\\n")
		}
	})

	t.Run("new_name_format", func(t *testing.T) {
		if got, want := Name(at, 1), "Journal.2026-12-01T233654.01.log"; got != want {
			t.Errorf("Name = %q, want %q", got, want)
		}
		if got, want := Name(at, 12), "Journal.2026-12-01T233654.12.log"; got != want {
			t.Errorf("Name = %q, want %q", got, want)
		}
	})

	t.Run("old_name_format", func(t *testing.T) {
		if got, want := OldName(at, 1), "Journal.261201233654.01.log"; got != want {
			t.Errorf("OldName = %q, want %q", got, want)
		}
	})

	t.Run("held_open", func(t *testing.T) {
		f := New(t)
		file := f.Start(Name(at, 1))
		if data := read(t, f, file.Name()); len(data) != 0 {
			t.Fatalf("a started file holds %d bytes, want 0", len(data))
		}
		file.Line(Fileheader{}.Line())
		if data := read(t, f, file.Name()); !bytes.HasSuffix(data, []byte("\r\n")) {
			t.Errorf("a line written to a held file cannot be read back while it is held")
		}
		if file.w == nil {
			t.Errorf("the file is not held open after a write")
		}
		file.Close()
		if file.w != nil {
			t.Errorf("the file is still held open after Close")
		}
		file.Close() // a second Close does nothing
	})

	t.Run("byte_order_mark", func(t *testing.T) {
		f := New(t)
		file := f.Start(Name(at, 1))
		file.BOM()
		file.Line(Fileheader{}.Line())
		file.Close()
		data := read(t, f, file.Name())
		if !bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF, '{'}) {
			t.Errorf("the file starts %q, want the mark and then the line", data[:min(len(data), 4)])
		}
	})

	t.Run("split_line", func(t *testing.T) {
		f := New(t)
		file := f.Start(Name(at, 1))
		line := Commander{}.Line()
		finish := file.SplitLine(line, 10)
		if got := string(read(t, f, file.Name())); got != line[:10] {
			t.Errorf("after the first write the file holds %q, want %q", got, line[:10])
		}
		finish()
		if got := string(read(t, f, file.Name())); got != line+"\r\n" {
			t.Errorf("after the second write the file holds %q, want the line and CR LF", got)
		}
	})

	t.Run("not_json", func(t *testing.T) {
		f := New(t)
		file := f.Start(Name(at, 1))
		file.NotJSON()
		file.Close()
		data := read(t, f, file.Name())
		if json.Valid(bytes.TrimSuffix(data, []byte("\r\n"))) {
			t.Errorf("the line written as not JSON is valid JSON")
		}
	})

	t.Run("builders", func(t *testing.T) {
		lines := map[string]func(omit ...string) string{
			"Status":     func(omit ...string) string { return Status{Omit: omit}.Line() },
			"ModuleInfo": func(omit ...string) string { return ModulesInfo{Omit: omit}.Content() },
			"NavRoute":   func(omit ...string) string { return NavRoute{Omit: omit}.Content() },
		}
		for name, build := range Every() {
			lines[name] = build
		}
		for name, build := range lines {
			line := build()
			keys := keysOf(t, line)
			if len(keys) < 2 || keys[0] != "timestamp" || keys[1] != "event" {
				t.Errorf("%s: keys %v, want timestamp and event first", name, keys)
			}
			for _, kv := range Unread {
				if !strings.Contains(line, `"`+kv.Key+`":`) {
					t.Errorf("%s: the unread key %s is missing", name, kv.Key)
				}
			}
			if !strings.Contains(line, `"event":"`+EventOf(name)+`"`) {
				t.Errorf("%s: the line does not name its event: %s", name, line)
			}
			for _, key := range keys {
				if without := build(key); slices.Contains(keysOf(t, without), key) || len(keysOf(t, without)) != len(keys)-1 {
					t.Errorf("%s: Omit %s did not leave out exactly that key: %s", name, key, without)
				}
			}
		}
		for name, line := range map[string]string{
			"LoadGame":    LoadGame{Credits: 5, Loan: 7, ShipID: 9, StartLanded: true}.Line(),
			"Location":    Location{Docked: true, StarSystem: "Made Up", SystemAddress: 11, MarketID: 12, OnFoot: true}.Line(),
			"CarrierJump": CarrierJump{Docked: true, StationName: "Made Up", MarketID: 12}.Line(),
			"Embark":      Embark{OnStation: true, SRV: true, StationName: "Made Up"}.Line(),
			"Status":      Status{Balance: 5, LegalState: "Wanted"}.Line(),
			"Loadout":     Loadout{Ship: "asp", ShipID: 9, ShipName: "Made Up Two", ShipIdent: "TP-02"}.Line(),
			"Swap":        ShipyardSwap{ShipType: "asp", ShipTypeLocalised: "Asp Explorer", ShipID: 9}.Line(),
			"New":         ShipyardNew{ShipType: "asp", ShipTypeLocalised: "Asp Explorer", NewShipID: 9}.Line(),
			"Rename":      SetUserShipName{Ship: "asp", ShipID: 9, UserShipName: "Made Up Two", UserShipID: "TP-02"}.Line(),
		} {
			for _, want := range map[string][]string{
				"LoadGame":    {`"Credits":5`, `"Loan":7`, `"ShipID":9`, `"StartLanded":true`},
				"Location":    {`"Docked":true`, `"StarSystem":"Made Up"`, `"SystemAddress":11`, `"MarketID":12`, `"OnFoot":true`, `"StationName":"Abraham Lincoln"`},
				"CarrierJump": {`"Docked":true`, `"StationName":"Made Up"`, `"MarketID":12`, `"StationType":"FleetCarrier"`},
				"Embark":      {`"OnStation":true`, `"SRV":true`, `"StationName":"Made Up"`},
				"Status":      {`"Balance":5`, `"LegalState":"Wanted"`},
				"Loadout":     {`"Ship":"asp"`, `"ShipID":9`, `"ShipName":"Made Up Two"`, `"ShipIdent":"TP-02"`},
				"Swap":        {`"ShipType":"asp"`, `"ShipType_Localised":"Asp Explorer"`, `"ShipID":9`},
				"New":         {`"ShipType":"asp"`, `"ShipType_Localised":"Asp Explorer"`, `"NewShipID":9`},
				"Rename":      {`"Ship":"asp"`, `"ShipID":9`, `"UserShipName":"Made Up Two"`, `"UserShipId":"TP-02"`},
			}[name] {
				if !strings.Contains(line, want) {
					t.Errorf("the %s line lacks %s: %s", name, want, line)
				}
			}
		}
		for name, line := range map[string]string{
			"LoadGame":  LoadGame{}.Line(),
			"Location":  Location{}.Line(),
			"Embark":    Embark{}.Line(),
			"Disembark": Disembark{}.Line(),
		} {
			for _, key := range []string{"StartLanded", "StationName", "MarketID"} {
				if strings.Contains(line, `"`+key+`":`) {
					t.Errorf("the default %s line writes %s, which the game writes only when it applies: %s", name, key, line)
				}
			}
		}
		line := Commander{}.Line()
		for _, want := range []string{`"timestamp":"2026-12-01T12:00:00Z"`, `"FID":"F0000001"`, `"Name":"Test Pilot"`} {
			if !strings.Contains(line, want) {
				t.Errorf("the default Commander line lacks %s: %s", want, line)
			}
		}
		line = Commander{At: at, Name: "Made Up", Omit: []string{"FID"}}.Line()
		if strings.Contains(line, "FID") || !strings.Contains(line, `"Name":"Made Up"`) || !strings.Contains(line, `"2026-12-01T23:36:54Z"`) {
			t.Errorf("the Commander line ignores its values: %s", line)
		}
		line = Fileheader{Part: 3, GameVersion: "4.0.0.1"}.Line()
		if !strings.Contains(line, `"part":3`) || !strings.Contains(line, `"gameversion":"4.0.0.1"`) {
			t.Errorf("the Fileheader line ignores its values: %s", line)
		}
	})

	t.Run("module_builders", func(t *testing.T) {
		contains := func(name, line string, want ...string) {
			t.Helper()
			for _, w := range want {
				if !strings.Contains(line, w) {
					t.Errorf("the %s line lacks %s: %s", name, w, line)
				}
			}
		}
		lacks := func(name, line string, keys ...string) {
			t.Helper()
			for _, k := range keys {
				if strings.Contains(line, `"`+k+`":`) {
					t.Errorf("the %s line writes %s: %s", name, k, line)
				}
			}
		}

		// The default Loadout line is the one earlier cycles stored.
		contains("default Loadout", Loadout{}.Line(),
			`"Modules":[{"Health":1,"Item":"int_powerplant_size2_class1","On":true,"Priority":1,"Slot":"PowerPlant"}]`,
			`"MaxJumpRange":9.25`, `"FuelCapacity":{"Main":2,"Reserve":0.25}`)
		line := Loadout{MaxJumpRange: 31.5, CargoCapacity: 64, Modules: []Module{
			{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size5_class5", Engineering: &Engineering{Level: 4, Quality: 0.5, BlueprintID: FSDLongRangeGrade4}},
			{Slot: "PowerPlant", Item: "int_powerplant_size2_class1", Off: true, Priority: 2},
		}}.Line()
		contains("Loadout", line, `"MaxJumpRange":31.5`, `"CargoCapacity":64`,
			`{ "Slot":"FrameShiftDrive", "Item":"int_hyperdrive_size5_class5", "On":true, "Priority":0, "Health":1, "Value":1000, "Engineering":{ "Engineer":"Felicity Farseer", "EngineerID":300100, "BlueprintID":128673693, "BlueprintName":"FSD_LongRange", "Level":4, "Quality":0.5, "Modifiers":[ { "Label":"Mass", "Value":26, "OriginalValue":20, "LessIsGood":1 }, { "Label":"FSDOptimalMass", "Value":1500.5, "OriginalValue":1050, "LessIsGood":0 } ] } }`,
			`{ "Slot":"PowerPlant", "Item":"int_powerplant_size2_class1", "On":false, "Priority":2, "Health":1, "Value":1000 }`)
		if strings.Contains(line, "\n") || strings.Contains(line, "\r") {
			t.Errorf("a Loadout line holds a line end: %q", line)
		}

		craft := EngineerCraft{}.Line()
		contains("EngineerCraft", craft, `"Slot":"FrameShiftDrive"`, `"Module":"int_hyperdrive_size5_class5"`, `"BlueprintName":"FSD_LongRange"`, `"Level":5`, `"Ingredients":`)
		lacks("EngineerCraft", craft, "BlueprintID", "ExperimentalEffect", "ApplyExperimentalEffect")
		craft = EngineerCraft{Engineering: Engineering{ExperimentalEffect: "special_fsd_heavy", ExperimentalEffectLocalised: "Mass Manager",
			Modifiers: []Modifier{{Label: "WeaponMode", ValueStr: "$WeaponMode_PulseContinuous;"}}}, ApplyExperimentalEffect: "special_fsd_heavy"}.Line()
		contains("EngineerCraft", craft, `"ApplyExperimentalEffect":"special_fsd_heavy", "ExperimentalEffect":"special_fsd_heavy", "ExperimentalEffect_Localised":"Mass Manager"`,
			`{ "Label":"WeaponMode", "ValueStr":"$WeaponMode_PulseContinuous;", "ValueStr_Localised":"Made Up" }`)

		if got := Wrapped("int_cargorack_size2_class1"); got != "$int_cargorack_size2_class1_name;" {
			t.Errorf("Wrapped = %q", got)
		}
		if got := Wrapped(EmptySlot); got != "Null" {
			t.Errorf("Wrapped(EmptySlot) = %q, want Null as it is", got)
		}
		buy := ModuleBuy{}.Line()
		contains("ModuleBuy", buy, `"BuyItem":"$int_shieldgenerator_size2_class3_fast_name;"`, `"Slot":"Slot03_Size2"`, `"ShipID":1`, `"MarketID":3000000001`)
		lacks("ModuleBuy", buy, "SellItem", "StoredItem")
		contains("ModuleBuy", ModuleBuy{SellItem: "int_a", StoredItem: "int_b", ShipID: 9}.Line(), `"SellItem":"$int_a_name;"`, `"StoredItem":"$int_b_name;"`, `"ShipID":9`)
		contains("ModuleSell", ModuleSell{Slot: "Slot01_Size2"}.Line(), `"Slot":"Slot01_Size2"`, `"SellItem":"$int_shieldgenerator_size2_class3_fast_name;"`)
		contains("ModuleSwap", ModuleSwap{}.Line(), `"FromSlot":"MediumHardpoint1"`, `"ToSlot":"MediumHardpoint2"`, `"FromItem":"$hpt_pulselaser_fixed_medium_name;"`, `"ToItem":"Null"`)
		store := ModuleStore{}.Line()
		contains("ModuleStore", store, `"StoredItem":"$int_shieldgenerator_size2_class3_fast_name;"`, `"Hot":false`)
		lacks("ModuleStore", store, "EngineerModifications", "Level", "Quality", "ReplacementItem")
		contains("ModuleStore", ModuleStore{Engineering: StoredEngineering{Blueprint: "ShieldGenerator_Thermic", Level: 3, Quality: 0.5}, Hot: true, ReplacementItem: "int_c"}.Line(),
			`"Hot":true, "EngineerModifications":"ShieldGenerator_Thermic", "Level":3, "Quality":0.5`, `"ReplacementItem":"$int_c_name;"`)
		contains("MassModuleStore", MassModuleStore{}.Line(),
			`"Items":[ { "Slot":"MediumHardpoint1", "Name":"$hpt_pulselaser_fixed_medium_name;", "Name_Localised":"Made Up Module", "Hot":false, "EngineerModifications":"Weapon_Overcharged", "Level":2, "Quality":0.5 }, { "Slot":"MediumHardpoint2", "Name":"$hpt_pulselaser_fixed_medium_name;", "Name_Localised":"Made Up Module", "Hot":false } ]`)
		retrieve := ModuleRetrieve{}.Line()
		contains("ModuleRetrieve", retrieve, `"RetrievedItem":"$int_shieldgenerator_size2_class3_fast_name;"`, `"Hot":false`)
		lacks("ModuleRetrieve", retrieve, "SwapOutItem", "EngineerModifications")
		contains("ModuleRetrieve", ModuleRetrieve{SwapOutItem: "int_d"}.Line(), `"SwapOutItem":"$int_d_name;"`)
	})

	t.Run("fleet_builders", func(t *testing.T) {
		contains := func(name, line string, want ...string) {
			t.Helper()
			for _, w := range want {
				if !strings.Contains(line, w) {
					t.Errorf("the %s line lacks %s: %s", name, w, line)
				}
			}
		}
		lacks := func(name, line string, keys ...string) {
			t.Helper()
			for _, k := range keys {
				if strings.Contains(line, `"`+k+`":`) {
					t.Errorf("the %s line writes %s: %s", name, k, line)
				}
			}
		}

		// The default swap is the one earlier cycles stored; a sale names the
		// old ship by the sale's keys instead.
		contains("default ShipyardSwap", ShipyardSwap{}.Line(), `"ShipID":2, "StoreOldShip":"SideWinder", "StoreShipID":1, "MarketID":3000000001`)
		sold := ShipyardSwap{OldShip: "asp", OldShipID: 9, SellOld: true, MarketID: 12}.Line()
		contains("ShipyardSwap", sold, `"SellOldShip":"asp", "SellShipID":9, "SellPrice":25000, "MarketID":12`)
		lacks("ShipyardSwap", sold, "StoreOldShip", "StoreShipID")
		contains("ShipyardBuy", ShipyardBuy{ShipType: "asp", OldShipID: 9, MarketID: 12}.Line(), `"ShipType":"asp"`, `"StoreOldShip":"SideWinder", "StoreShipID":9, "MarketID":12`)

		ships := StoredShips{
			ShipsHere: []ListedShip{{ShipID: 5, ShipType: "asp", Value: 7}},
			ShipsRemote: []ListedShip{
				{ShipID: 6, ShipType: "type6", ShipTypeLocalised: "Type-6 Transporter", Name: "Made Up", StarSystem: "Sol", ShipMarketID: 12, TransferPrice: 3, TransferTime: 4, Hot: true},
				{ShipID: 7, ShipType: "eagle", InTransit: true},
			},
		}.Line()
		contains("StoredShips", ships,
			`"ShipsHere":[ { "ShipID":5, "ShipType":"asp", "Value":7, "Hot":false } ]`,
			`{ "ShipID":6, "ShipType":"type6", "ShipType_Localised":"Type-6 Transporter", "Name":"Made Up", "StarSystem":"Sol", "ShipMarketID":12, "TransferPrice":3, "TransferTime":4, "Value":0, "Hot":true }`,
			`{ "ShipID":7, "ShipType":"eagle", "InTransit":true, "Value":0, "Hot":false } ]`)
		contains("StoredShips", StoredShips{ShipsHere: []ListedShip{}, ShipsRemote: []ListedShip{}}.Line(), `"ShipsHere":[ ], "ShipsRemote":[ ]`)
		contains("default StoredShips", StoredShips{}.Line(), `"InTransit":true`, `"ShipMarketID":3000000002`, `"StationName":"Abraham Lincoln"`)

		modules := StoredModules{Items: []ListedModule{
			{Name: "int_a", StorageSlot: 1, Engineering: StoredEngineering{Blueprint: "FSD_LongRange", Level: 5, Quality: 1}},
			{Name: "int_b", StorageSlot: 2, InTransit: true, Hot: true},
		}}.Line()
		contains("StoredModules", modules,
			`{ "Name":"$int_a_name;", "Name_Localised":"Made Up Module", "StorageSlot":1, "StarSystem":"Sol", "MarketID":3000000001, "TransferCost":0, "TransferTime":0, "BuyPrice":1000, "Hot":false, "EngineerModifications":"FSD_LongRange", "Level":5, "Quality":1 }`,
			`{ "Name":"$int_b_name;", "Name_Localised":"Made Up Module", "StorageSlot":2, "InTransit":true, "BuyPrice":1000, "Hot":true }`)

		contains("ShipyardSell", ShipyardSell{SellShipID: 9, MarketID: 12}.Line(), `"MarketID":12`, `"SellShipID":9`)
		contains("SellShipOnRebuy", SellShipOnRebuy{SellShipID: 9}.Line(), `"SellShipId":9`)
		contains("ShipyardTransfer", ShipyardTransfer{ShipID: 9, TransferTime: 30, MarketID: 12}.Line(), `"MarketID":12`, `"ShipID":9`, `"TransferTime":30`)
		contains("ShipRedeemed", ShipRedeemed{ShipType: "python_nx", NewShipID: 9}.Line(), `"ShipType":"python_nx"`, `"NewShipID":9`)
		contains("ModuleSellRemote", ModuleSellRemote{StorageSlot: 3, SellItem: "int_a"}.Line(), `"StorageSlot":3`, `"SellItem":"$int_a_name;"`)
		contains("FetchRemoteModule", FetchRemoteModule{StorageSlot: 3, StoredItem: "int_a", TransferTime: 30}.Line(), `"StorageSlot":3`, `"StoredItem":"$int_a_name;"`, `"TransferTime":30`)
		contains("ModuleBuyAndStore", ModuleBuyAndStore{BuyItem: "int_a", MarketID: 12}.Line(), `"BuyItem":"$int_a_name;"`, `"MarketID":12`)
	})

	t.Run("side_file_builders", func(t *testing.T) {
		info := ModulesInfo{At: at}.Content()
		if !strings.HasPrefix(info, `{ "timestamp":"2026-12-01T23:36:54Z", "event":"ModuleInfo", "Modules":[ `+CRLF+`{ "Slot":"MainEngines", "Item":"int_engine_size2_class1", "Power":2, "Priority":0 },`+CRLF) {
			t.Errorf("ModulesInfo.json is not written one module on a line: %q", info)
		}
		if got := strings.Count(info, CRLF); got != len(DefaultModuleDraws)+1 {
			t.Errorf("ModulesInfo.json holds %d CR LF, want %d", got, len(DefaultModuleDraws)+1)
		}
		route := NavRoute{Route: []RouteStop{{StarSystem: "Sol", SystemAddress: 7, StarPos: [3]float64{1, -2.5, 3}, StarClass: "DA"}}}.Content()
		if !strings.Contains(route, `"Route":[ `+CRLF+`{ "StarSystem":"Sol", "SystemAddress":7, "StarPos":[1,-2.5,3], "StarClass":"DA" }`+CRLF+` ]`) {
			t.Errorf("NavRoute.json is not written one stop on a line: %q", route)
		}
		if got := NavRouteClear(at); !strings.HasPrefix(got, `{ "timestamp":"2026-12-01T23:36:54Z", "event":"NavRouteClear", "Route":[ `+CRLF+` ]`) {
			t.Errorf("a cleared NavRoute.json = %q", got)
		}
		cargo := Cargo{At: at}.Content()
		if !strings.HasPrefix(cargo, `{ "timestamp":"2026-12-01T23:36:54Z", "event":"Cargo", "Vessel":"Ship", "Count":12, "Inventory":[ `+CRLF+
			`{ "Name":"drones", "Name_Localised":"Limpet", "Count":4, "Stolen":0 },`+CRLF+`{ "Name":"gold", "Count":8, "Stolen":0 }`+CRLF+` ]`) {
			t.Errorf("Cargo.json is not written one item on a line: %q", cargo)
		}
		line := Cargo{At: at, Vessel: CargoSRV, Inventory: []CargoItem{{Name: "painite", MissionID: 7, Count: 2, Stolen: true}}}.Line()
		if !strings.Contains(line, `"Vessel":"SRV", "Count":2, "Inventory":[ { "Name":"painite", "MissionID":7, "Count":2, "Stolen":true } ]`) ||
			strings.Contains(line, "\r") || strings.Contains(line, "\n") {
			t.Errorf("a Cargo line = %q, want its list on the line", line)
		}
		for name, content := range map[string]string{"ModulesInfo": info, "NavRoute": route, "NavRouteClear": NavRouteClear(at), "Cargo": cargo, "CargoLine": line} {
			if !json.Valid([]byte(content)) {
				t.Errorf("%s is not valid JSON: %q", name, content)
			}
		}
	})

	t.Run("market_file_builder", func(t *testing.T) {
		// The top keys and the list's opening on the first line, of the
		// station of the package's defaults, with the event the reader does
		// not read.
		market := Market{At: at}.Content()
		first := `{ "timestamp":"2026-12-01T23:36:54Z", "event":"Market", "MarketID":3000000001, "StationName":"Abraham Lincoln", "StationType":"Orbis", "StarSystem":"Sol", "Items":[ ` + CRLF
		if !strings.HasPrefix(market, first) {
			t.Errorf("Market.json does not start with its top keys on one line: %q", market)
		}
		// One item on a line, each with its id, and CR LF ends only.
		gold := `{ "id":9001, "Name":"$gold_name;", "Name_Localised":"Gold", "Category":"$MARKET_category_metals;", "Category_Localised":"Metals", ` +
			`"BuyPrice":9000, "SellPrice":8800, "MeanPrice":8900, "StockBracket":2, "DemandBracket":0, "Stock":500, "Demand":1, ` +
			`"Consumer":false, "Producer":true, "Rare":false, "IllegalElsewhere":false },` + CRLF
		if !strings.Contains(market, CRLF+gold) {
			t.Errorf("Market.json does not write the first item on a line of its own: %q", market)
		}
		if got := strings.Count(market, CRLF); got != len(DefaultMarketItems)+1 {
			t.Errorf("Market.json holds %d CR LF, want %d", got, len(DefaultMarketItems)+1)
		}
		if strings.Count(market, "\n") != strings.Count(market, CRLF) {
			t.Errorf("Market.json holds a line feed with no CR before it: %q", market)
		}
		if !strings.Contains(market, CRLF+` ]`) {
			t.Errorf("Market.json does not close its list on a line of its own: %q", market)
		}

		// Each figure and flag written as given, a key left out, a display
		// text written after its key only when given, and an empty list.
		odd := Market{
			MarketID: "7", Station: Empty, StationLocalised: "Made Up Text", StationType: Empty, System: Empty,
			Items: []MarketItem{{ID: 1, Name: "$tea_name;", Category: "$MARKET_category_foods;", BuyPrice: 1.5, Stock: "3", Rare: 1, Omit: []string{"MeanPrice"}}},
		}.Content()
		for _, want := range []string{
			`"MarketID":"7", "StationName":"", "StationName_Localised":"Made Up Text", "StationType":"", "StarSystem":""`,
			`{ "id":1, "Name":"$tea_name;", "Category":"$MARKET_category_foods;", "BuyPrice":1.5, "SellPrice":0, "StockBracket":0, "DemandBracket":0, "Stock":"3", "Demand":0, "Consumer":false, "Producer":false, "Rare":1, "IllegalElsewhere":false }`,
		} {
			if !strings.Contains(odd, want) {
				t.Errorf("Market.json written as given = %q, want it to hold %q", odd, want)
			}
		}
		empty := Market{At: at, Items: []MarketItem{}}.Content()
		if !strings.Contains(empty, `"Items":[ `+CRLF+` ]`) {
			t.Errorf("an empty Market.json = %q", empty)
		}
		for name, content := range map[string]string{"Market": market, "MarketAsGiven": odd, "MarketEmpty": empty} {
			if !json.Valid([]byte(content)) {
				t.Errorf("%s is not valid JSON: %q", name, content)
			}
		}
	})
}

// TestSideFileStates checks each state this package can leave a side file
// in, as the game leaves one while it rewrites it: whole, empty, half
// written, absent, rewritten in place, and held open by a writer.
func TestSideFileStates(t *testing.T) {
	content := Status{Balance: 1234}.Line()

	t.Run("whole", func(t *testing.T) {
		f := New(t)
		f.WriteSide(StatusFile, content)
		if got := string(read(t, f, StatusFile)); got != content+CRLF {
			t.Errorf("the file holds %q, want the content and CR LF", got)
		}
		if !json.Valid([]byte(content)) {
			t.Errorf("the Status content is not JSON: %s", content)
		}
	})

	t.Run("empty", func(t *testing.T) {
		f := New(t)
		f.WriteSide(StatusFile, content)
		f.EmptySide(StatusFile)
		if got := read(t, f, StatusFile); len(got) != 0 {
			t.Errorf("an emptied file holds %d bytes", len(got))
		}
	})

	t.Run("half_written", func(t *testing.T) {
		f := New(t)
		f.HalfSide(StatusFile, content)
		got := read(t, f, StatusFile)
		if string(got) != content[:len(content)/2] || json.Valid(got) {
			t.Errorf("a half-written file holds %q, want the first half, which is not JSON", got)
		}
	})

	t.Run("absent", func(t *testing.T) {
		f := New(t)
		f.WriteSide(StatusFile, content)
		f.RemoveSide(StatusFile)
		if _, err := os.Stat(f.Path(StatusFile)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("a removed file: stat gives %v, want that it does not exist", err)
		}
	})

	t.Run("rewritten_in_place", func(t *testing.T) {
		f := New(t)
		f.WriteSide(StatusFile, content)
		before, err := os.Stat(f.Path(StatusFile))
		if err != nil {
			t.Fatal(err)
		}
		f.EmptySide(StatusFile)
		f.HalfSide(StatusFile, content)
		closed := StatusClosed(time.Time{})
		f.WriteSide(StatusFile, closed)
		after, err := os.Stat(f.Path(StatusFile))
		if err != nil {
			t.Fatal(err)
		}
		if !os.SameFile(before, after) {
			t.Errorf("the rewritten file is not the same file: the game rewrites in place")
		}
		if got := string(read(t, f, StatusFile)); got != closed+CRLF {
			t.Errorf("the rewritten file holds %q, want only the new content", got)
		}
		if err := os.Remove(f.Path(StatusFile)); err != nil {
			t.Errorf("the file cannot be removed after the rewrites, so a handle was left open: %v", err)
		}
	})

	t.Run("held_open", func(t *testing.T) {
		f := New(t)
		f.WriteSide(StatusFile, content)
		release := f.HoldOpen(StatusFile)
		if got := string(read(t, f, StatusFile)); got != content+CRLF {
			t.Errorf("a held file reads %q, want its content", got)
		}
		f.WriteSide(StatusFile, StatusClosed(time.Time{}))
		if got := string(read(t, f, StatusFile)); got != StatusClosed(time.Time{})+CRLF {
			t.Errorf("a held file rewritten reads %q, want the new content", got)
		}
		release()
		release() // a second release does nothing
		if err := os.Remove(f.Path(StatusFile)); err != nil {
			t.Errorf("the file cannot be removed once released: %v", err)
		}
	})

	t.Run("closed_status", func(t *testing.T) {
		line := StatusClosed(DefaultTime)
		if got := keysOf(t, line); !slices.Equal(got, []string{"timestamp", "event", "Flags"}) {
			t.Errorf("the closed Status holds the keys %v, want timestamp, event and Flags only", got)
		}
		if line != StatusClosed(time.Time{}) || !strings.Contains(line, `"Flags":0`) {
			t.Errorf("the closed Status is %s", line)
		}
	})
}

// read returns the whole of a file of the folder, while any writer holds it.
func read(t *testing.T, f *Folder, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(f.Path(name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return data
}

// keysOf returns the top-level keys of a line in their order, and fails the
// test when the line is not one JSON object.
func keysOf(t *testing.T, line string) []string {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(line))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		t.Fatalf("the line is not a JSON object: %s", line)
	}
	var keys []string
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			t.Fatalf("the line is not JSON: %v: %s", err, line)
		}
		keys = append(keys, tok.(string))
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			t.Fatalf("the line is not JSON: %v: %s", err, line)
		}
	}
	return keys
}
