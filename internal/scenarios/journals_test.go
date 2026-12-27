package scenarios

import (
	"encoding/json"
	"flag"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// update rewrites the stored journal folders from their builders:
//
//	go test ./internal/scenarios -run '^TestStoredJournalsMatchTheirBuilders$' -args -update
//
// Nobody edits a stored folder by hand. Read the diff before committing it.
var update = flag.Bool("update", false, "rewrite the stored journal folders in testdata/journals from their builders")

// storedFolder is what a builder writes: the content of each file of a
// stored journal folder by name, each line ending in LF as the repository
// stores it, and the time its questions are asked at.
type storedFolder struct {
	files   map[string]string
	askedAt time.Time
}

// journalBuilders holds the builder of each stored journal folder, by the
// folder's name. A new folder gets a builder here, and its own files: no
// file is shared between two folders.
var journalBuilders = map[string]func() storedFolder{
	commanderFolder: buildCommanderFolder,
	loadoutFolder:   buildLoadoutFolder,
	routeFolder:     buildRouteFolder,
	materialsFolder: buildMaterialsFolder,
	cargoFolder:     buildCargoFolder,
	engineersFolder: buildEngineersFolder,
	planFolder:      buildPlanFolder,
	tradeFolder:     buildTradeFolder,
	missionsFolder:  buildMissionsFolder,
	ranksFolder:     buildRanksFolder,
	vouchersFolder:  buildVouchersFolder,
	fleetFolder:     buildFleetFolder,
	hangarFolder:    buildHangarFolder,

	currentSystemFolder: buildCurrentSystemFolder,
	routeShipFolder:     buildRouteShipFolder,
	powerplayFolder:     buildPowerplayFolder,
	unoccupiedFolder:    buildUnoccupiedFolder,
	signalsFolder:       buildSignalsFolder,
	crimesFolder:        buildCrimesFolder,
	crimesNewFormFolder: buildCrimesNewFormFolder,
	marketTradesFolder:  buildMarketTradesFolder,
	marketFileFolder:    buildMarketFileFolder,

	powerplayCargoFolder: buildPowerplayCargoFolder,

	synthesisFolder: buildSynthesisFolder,

	exobiologyFolder: buildExobiologyFolder,

	careerFolder: buildCareerFolder,
}

// buildCurrentSystemFolder writes the folder of S6 and D3: the commander
// logs in docked at currentSystemStation in currentSystem, and the login has
// finished, its lists arrived. A test asks it at the time its recorded set
// was recorded, moved in time so that askedAt becomes that time: the
// player was then placed in the system 50 seconds before.
func buildCurrentSystemFolder() storedFolder {
	at := time.Date(2026, 12, 4, 21, 0, 0, 0, time.UTC)
	placed := at.Add(10 * time.Second)
	return storedFolder{
		files: map[string]string{
			journaltest.Name(at, 1): lines(
				journaltest.Fileheader{At: at}.Line(),
				journaltest.Commander{At: at.Add(5 * time.Second)}.Line(),
				journaltest.LoadGame{At: at.Add(5 * time.Second)}.Line(),
				journaltest.Location{
					At:          placed,
					StarSystem:  currentSystem,
					Body:        currentSystemStation,
					BodyType:    "Station",
					Docked:      true,
					StationName: currentSystemStation,
				}.Line(),
				journaltest.Missions{At: at.Add(15 * time.Second)}.Line(),
			),
		},
		askedAt: placed.Add(50 * time.Second),
	}
}

// buildRouteShipFolder writes the folder of RT2: the commander logs in in
// currentSystem aboard a ship of a made-up name, ident and id, docked, with 64
// t of gold in the hold, and the game writes the ship's loadout, with the
// figures of RT1's call: 400 t unladen, a main tank of 32 t, a 5A SCO drive
// with FSD_LongRange at grade 5 and an optimal mass of 1,821.25 t, and a size 5
// Guardian booster. Its jump range is the one those figures give. No module is
// a fuel scoop, and the server's table holds every one, so it is known that the
// ship has none.
func buildRouteShipFolder() storedFolder {
	at := time.Date(2026, 12, 26, 19, 0, 0, 0, time.UTC)
	drive := journaltest.Engineering{
		BlueprintID: journaltest.FSDLongRangeGrade5, BlueprintName: "FSD_LongRange", Level: 5, Quality: 1,
		Modifiers: []journaltest.Modifier{{Label: "FSDOptimalMass", Value: 1821.25, OriginalValue: 1175}},
	}
	file := lines(
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{
			At: at.Add(5 * time.Second), Ship: "Asp", ShipLocalised: routeShipType,
			ShipID: routeShipID, ShipName: routeShipName, ShipIdent: routeShipIdent,
		}.Line(),
		journaltest.Location{
			At: at.Add(10 * time.Second), StarSystem: currentSystem, Docked: true,
			StationName: currentSystemStation, Body: currentSystemStation, BodyType: "Station",
		}.Line(),
		journaltest.Cargo{At: at.Add(12 * time.Second), Inventory: []journaltest.CargoItem{{Name: "gold", Count: 64}}}.Line(),
		journaltest.Missions{At: at.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{
			At: at.Add(16 * time.Second), Ship: "asp", ShipID: routeShipID, ShipName: routeShipName, ShipIdent: routeShipIdent,
			MaxJumpRange: 62.35199, UnladenMass: 400, CargoCapacity: 64, FuelMain: 32, FuelReserve: 0.63,
			Modules: []journaltest.Module{
				{Slot: "Armour", Item: "asp_armour_grade1"},
				{Slot: "PowerPlant", Item: "int_powerplant_size5_class2", Priority: 1},
				{Slot: "MainEngines", Item: "int_engine_size5_class5"},
				{Slot: "FrameShiftDrive", Item: "int_hyperdrive_overcharge_size5_class5", Engineering: &drive},
				{Slot: "LifeSupport", Item: "int_lifesupport_size4_class1"},
				{Slot: "PowerDistributor", Item: "int_powerdistributor_size4_class5"},
				{Slot: "Radar", Item: "int_sensors_size4_class5", Priority: 2},
				{Slot: "FuelTank", Item: "int_fueltank_size5_class3", Priority: 1},
				{Slot: "Slot01_Size6", Item: "int_cargorack_size6_class1"},
				{Slot: "Slot02_Size5", Item: "int_guardianfsdbooster_size5"},
			},
		}.Line(),
	)
	return storedFolder{
		files:   map[string]string{journaltest.Name(at, 1): file},
		askedAt: at.Add(time.Minute),
	}
}

// buildCommanderFolder writes the folder of CS1 to CS3. In the older file
// the commander logs in aboard a ship of a made-up name and ident, jumps to
// Sol, docks at Abraham Lincoln and closes the game; Status.json is the one
// the game writes when it closes. In the newest file the same commander
// logs in on foot in that station, with commanderCredits, and the login has
// finished: its lists have arrived. An on-foot login names no ship, so the
// ship is found only by the walk back into the older file.
func buildCommanderFolder() storedFolder {
	older := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	closed := older.Add(30 * time.Minute)
	newest := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	const shipID = 7

	olderFile := lines(
		journaltest.Fileheader{At: older}.Line(),
		journaltest.Commander{At: older.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{
			At:            older.Add(5 * time.Second),
			Ship:          commanderShipCode,
			ShipLocalised: commanderShipType,
			ShipID:        shipID,
			ShipName:      commanderShipName,
			ShipIdent:     commanderShipIdent,
		}.Line(),
		journaltest.Location{
			At:            older.Add(10 * time.Second),
			StarSystem:    "Alpha Centauri",
			SystemAddress: journaltest.DefaultSystemAddress + 1, // another system than Sol's default
			Body:          "Alpha Centauri",
			BodyType:      "Star",
		}.Line(),
		journaltest.Missions{At: older.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{
			At:        older.Add(16 * time.Second),
			Ship:      strings.ToLower(commanderShipCode),
			ShipID:    shipID,
			ShipName:  commanderShipName,
			ShipIdent: commanderShipIdent,
		}.Line(),
		journaltest.FSDJump{At: older.Add(10 * time.Minute), StarSystem: commanderSystem}.Line(),
		journaltest.Docked{At: older.Add(20 * time.Minute), StationName: commanderStation, StarSystem: commanderSystem}.Line(),
		journaltest.Shutdown{At: closed}.Line(),
	)

	// On foot, the login's vessel is the suit, which has no name or ident.
	newestFile := lines(
		journaltest.Fileheader{At: newest}.Line(),
		journaltest.Commander{At: newest.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{
			At:            newest.Add(5 * time.Second),
			Ship:          "FlightSuit",
			ShipLocalised: "Flight Suit",
			ShipID:        4293000001,
			Credits:       commanderCredits,
			Omit:          []string{"ShipName", "ShipIdent"},
		}.Line(),
		journaltest.Location{
			At:         newest.Add(10 * time.Second),
			StarSystem: commanderSystem,
			Body:       commanderStation,
			BodyType:   "Station",
			OnFoot:     true,
		}.Line(),
		journaltest.Missions{At: newest.Add(15 * time.Second)}.Line(),
	)

	return storedFolder{
		files: map[string]string{
			journaltest.Name(older, 1):  olderFile,
			journaltest.Name(newest, 1): newestFile,
			journaltest.StatusFile:      lines(journaltest.StatusClosed(closed)),
		},
		askedAt: newest.Add(time.Minute),
	}
}

// buildLoadoutFolder writes the folder of SL1 to SL6. The commander logs in
// aboard an Asp Explorer of a made-up name and ident, docked at an
// engineer's base, and the game writes the ship's loadout, with a made-up
// rebuy cost: twelve modules, a frame shift drive with FSD_LongRange at
// grade 4, progress 0.5 and the experimental effect Mass Manager, eight
// other modules engineered, and three with none, among them a stock power
// plant. The multi-cannon has made-up ammunition in its clip and its
// hopper; the pulse laser beside it has none. Then one roll takes the drive
// to grade 5 at progress 0.2, and no loadout follows it, as in the game.
// ModulesInfo.json is written after the roll.
func buildLoadoutFolder() storedFolder {
	at := time.Date(2026, 12, 3, 19, 0, 0, 0, time.UTC)
	rolled := at.Add(10 * time.Minute)
	panel := at.Add(12 * time.Minute)
	const (
		shipID    = 11
		shipName  = "Example Surveyor"
		shipIdent = "EX-03"
	)

	engineering := func(blueprint string, level int, quality float64, mods ...journaltest.Modifier) *journaltest.Engineering {
		return &journaltest.Engineering{BlueprintName: blueprint, Level: level, Quality: quality, Modifiers: mods}
	}
	drive := journaltest.Engineering{
		BlueprintID:                 journaltest.FSDLongRangeGrade4,
		BlueprintName:               loadoutDriveBlueprint,
		Level:                       4,
		Quality:                     0.5,
		ExperimentalEffect:          "special_fsd_heavy",
		ExperimentalEffectLocalised: loadoutDriveEffect,
		Modifiers: []journaltest.Modifier{
			{Label: "Mass", Value: 26, OriginalValue: 20, LessIsGood: true},
			{Label: "FSDOptimalMass", Value: 1350.5, OriginalValue: 1050},
		},
	}
	modules := []journaltest.Module{
		{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size5_class5", Engineering: &drive},
		{Slot: "MainEngines", Item: "int_engine_size5_class5", Priority: 1, Engineering: engineering("Engine_Dirty", 3, 1,
			journaltest.Modifier{Label: "EngineOptimalMass", Value: 1200.5, OriginalValue: 1260})},
		{Slot: "PowerDistributor", Item: "int_powerdistributor_size4_class5", Engineering: engineering("PowerDistributor_HighFrequency", 2, 0.75,
			journaltest.Modifier{Label: "EnginesRecharge", Value: 0.75, OriginalValue: 0.6})},
		{Slot: "Radar", Item: "int_sensors_size4_class5", Priority: 2, Engineering: engineering("Sensor_LongRange", 1, 1,
			journaltest.Modifier{Label: "SensorTargetScanAngle", Value: 28.5, OriginalValue: 30})},
		{Slot: "Armour", Item: "asp_armour_grade3", Engineering: engineering("Armour_HeavyDuty", 2, 0.5,
			journaltest.Modifier{Label: "DefenceModifierHealthMultiplier", Value: 260.5, OriginalValue: 250})},
		{Slot: "Slot01_Size6", Item: "int_shieldgenerator_size5_class3", Priority: 1, Engineering: engineering("ShieldGenerator_Reinforced", 3, 0.25,
			journaltest.Modifier{Label: "ShieldGenStrength", Value: 115.5, OriginalValue: 100})},
		{Slot: "MediumHardpoint1", Item: "hpt_pulselaser_gimbal_medium", Priority: 3, Engineering: engineering("Weapon_Efficient", 3, 1,
			journaltest.Modifier{Label: "PowerDraw", Value: 0.5, OriginalValue: 0.6, LessIsGood: true})},
		{Slot: "MediumHardpoint2", Item: "hpt_multicannon_gimbal_medium", Priority: 3,
			AmmoInClip: loadoutCannonClip, AmmoInHopper: loadoutCannonHopper, Engineering: engineering("Weapon_Overcharged", 2, 0.5,
				journaltest.Modifier{Label: "DamagePerSecond", Value: 14.25, OriginalValue: 12.5})},
		{Slot: "TinyHardpoint1", Item: "hpt_shieldbooster_size0_class5", Engineering: engineering("ShieldBooster_Resistive", 1, 1,
			journaltest.Modifier{Label: "KineticResistance", Value: 3.5, OriginalValue: 0})},
		{Slot: "PowerPlant", Item: "int_powerplant_size5_class2", Priority: 1},
		{Slot: "LifeSupport", Item: "int_lifesupport_size4_class1"},
		{Slot: "FuelTank", Item: "int_fueltank_size5_class3", Priority: 1},
	}

	roll := drive
	roll.BlueprintID, roll.Level, roll.Quality = journaltest.FSDLongRangeGrade5, 5, 0.2
	roll.Modifiers = []journaltest.Modifier{
		{Label: "Mass", Value: 26, OriginalValue: 20, LessIsGood: true},
		{Label: "FSDOptimalMass", Value: 1500.25, OriginalValue: 1050},
	}

	file := lines(
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{
			At: at.Add(5 * time.Second), Ship: "Asp", ShipLocalised: "Asp Explorer",
			ShipID: shipID, ShipName: shipName, ShipIdent: shipIdent,
		}.Line(),
		journaltest.Location{
			At: at.Add(10 * time.Second), StarSystem: "Deciat", SystemAddress: journaltest.DefaultSystemAddress + 10,
			Docked: true, StationName: "Farseer Inc", StationType: "SurfaceStation",
			Body: "Deciat 6 a", BodyType: "Planet",
		}.Line(),
		journaltest.Missions{At: at.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{
			At: at.Add(16 * time.Second), Ship: "asp", ShipID: shipID, ShipName: shipName, ShipIdent: shipIdent,
			MaxJumpRange: loadoutMaxJumpRange, UnladenMass: 412.5, CargoCapacity: 8, FuelMain: 32, FuelReserve: 0.63,
			Rebuy: loadoutRebuy, Modules: modules,
		}.Line(),
		journaltest.EngineerCraft{
			At: rolled, Slot: "FrameShiftDrive", Module: "int_hyperdrive_size5_class5", Engineering: roll,
		}.Line(),
	)

	// The draws sum to loadoutDraw; every figure is a sum of halves and
	// quarters, so the sum is exact. The file lists the ship's power plant
	// with a draw of 0, as the game's does.
	draws := journaltest.ModulesInfo{At: panel, Modules: []journaltest.ModuleDraw{
		{Slot: "PowerPlant", Item: "int_powerplant_size5_class2", Power: 0, Priority: 1},
		{Slot: "MainEngines", Item: "int_engine_size5_class5", Power: 4, Priority: 1},
		{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size5_class5", Power: 0.5},
		{Slot: "PowerDistributor", Item: "int_powerdistributor_size4_class5", Power: 0.75},
		{Slot: "Radar", Item: "int_sensors_size4_class5", Power: 0.5, Priority: 2},
		{Slot: "LifeSupport", Item: "int_lifesupport_size4_class1", Power: 0.5},
		{Slot: "Slot01_Size6", Item: "int_shieldgenerator_size5_class3", Power: 2.5, Priority: 1},
		{Slot: "MediumHardpoint1", Item: "hpt_pulselaser_gimbal_medium", Power: 0.5, Priority: 3},
		{Slot: "MediumHardpoint2", Item: "hpt_multicannon_gimbal_medium", Power: 0.25, Priority: 3},
		{Slot: "TinyHardpoint1", Item: "hpt_shieldbooster_size0_class5", Power: 0.25},
	}}

	return storedFolder{
		files: map[string]string{
			journaltest.Name(at, 1):     file,
			journaltest.ModulesInfoFile: stored(draws.Content()),
		},
		askedAt: at.Add(15 * time.Minute),
	}
}

// buildRouteFolder writes the folder of PR1. The commander logs in in Sol,
// plots a route of five stops from Sol, whose arrival stars are of the
// classes G, K, M, N and DA in that order, and makes the first jump of it.
// The jumps are 5, 12, 10 and 8 ly long. The names but Sol's are made up.
func buildRouteFolder() storedFolder {
	at := time.Date(2026, 12, 4, 20, 0, 0, 0, time.UTC)
	address := uint64(journaltest.DefaultSystemAddress)
	route := []journaltest.RouteStop{
		{StarSystem: journaltest.DefaultSystem, SystemAddress: address, StarPos: [3]float64{0, 0, 0}, StarClass: "G"},
		{StarSystem: routePlayerSystem, SystemAddress: address + 1, StarPos: [3]float64{3, 4, 0}, StarClass: "K"},
		{StarSystem: routeStopsAhead[0].(string), SystemAddress: address + 2, StarPos: [3]float64{3, 4, 12}, StarClass: "M"},
		{StarSystem: routeStopsAhead[1].(string), SystemAddress: address + 3, StarPos: [3]float64{9, 12, 12}, StarClass: "N"},
		{StarSystem: routeStopsAhead[2].(string), SystemAddress: address + 4, StarPos: [3]float64{9, 12, 20}, StarClass: "DA"},
	}
	file := lines(
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{At: at.Add(5 * time.Second)}.Line(),
		journaltest.Location{At: at.Add(10 * time.Second), StarSystem: journaltest.DefaultSystem, Body: journaltest.DefaultSystem, BodyType: "Star"}.Line(),
		journaltest.Missions{At: at.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{At: at.Add(16 * time.Second)}.Line(),
		journaltest.FSDJump{At: at.Add(5 * time.Minute), StarSystem: route[1].StarSystem, SystemAddress: route[1].SystemAddress}.Line(),
	)
	return storedFolder{
		files: map[string]string{
			journaltest.Name(at, 1):  file,
			journaltest.NavRouteFile: stored(journaltest.NavRoute{At: at.Add(time.Minute), Route: route}.Content()),
		},
		askedAt: at.Add(6 * time.Minute),
	}
}

// buildMaterialsFolder writes the folder of MA1 to MA3. The commander logs in,
// and the login's list holds, among fourteen others, 100 Arsenic, 299 Iron, 7
// Adaptive Encryptors Capture and 2 Datamined Wake Exceptions, the list's only
// grade 5 encoded materials, 4 Military Grade Alloys, a grade 5 manufactured
// material, and 6 Ship Flight Data, an encoded material of grade 3 whose cap
// the server does not know, its grade being in doubt. Then the player collects
// 3 Arsenic and 3 Iron: the game logs the Iron in full, though only 1 more
// fits under its cap of 300. No other material whose cap is known is at it.
func buildMaterialsFolder() storedFolder {
	at := time.Date(2026, 12, 5, 18, 0, 0, 0, time.UTC)
	m := func(name string, count int) journaltest.Material {
		return journaltest.Material{Name: name, Count: count}
	}
	list := journaltest.Materials{
		At: at.Add(5 * time.Second),
		Raw: []journaltest.Material{
			m("iron", 299), m("arsenic", materialsArsenic-3), m("carbon", 50), m("nickel", 30),
			m("chromium", 20), m("zinc", 12), m("vanadium", 8), m("tin", 4),
		},
		Manufactured: []journaltest.Material{
			m("militarygradealloys", 4), m("chemicalprocessors", 12), m("heatconductionwiring", 25),
			m("conductivecomponents", 6), m("focuscrystals", 3),
		},
		Encoded: []journaltest.Material{
			m(materialsGrade5Encoded[0].(string), 7), m(materialsGrade5Encoded[1].(string), 2),
			m("shieldsoakanalysis", 30), m("scrambledemissiondata", 15), m("encryptedfiles", 9), m("securityfirmware", 5),
			m("tg_shipflightdata", 6),
		},
	}
	file := lines(
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at.Add(5 * time.Second)}.Line(),
		list.Line(),
		journaltest.LoadGame{At: at.Add(5 * time.Second)}.Line(),
		journaltest.Location{At: at.Add(10 * time.Second), StarSystem: journaltest.DefaultSystem, Body: journaltest.DefaultSystem, BodyType: "Star"}.Line(),
		journaltest.Missions{At: at.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{At: at.Add(16 * time.Second)}.Line(),
		journaltest.MaterialCollected{At: at.Add(5 * time.Minute), Category: "Raw", Name: "arsenic", Count: 3}.Line(),
		journaltest.MaterialCollected{At: at.Add(6 * time.Minute), Category: "Raw", Name: "iron", Count: 3}.Line(),
	)
	return storedFolder{
		files:   map[string]string{journaltest.Name(at, 1): file},
		askedAt: at.Add(10 * time.Minute),
	}
}

// buildCargoFolder writes the folder of CG1 and CG2. The commander logs in
// aboard a Type-6 Transporter of a made-up name and ident, docked, and the
// login's cargo line lists 8 Gold. The ship's loadout gives a hold of
// cargoCapacity tons. Later the player takes on 2 stolen Painite: the game
// writes a cargo line without a list, and Cargo.json with both goods, at the
// same time. Status.json, written after that, says Clean.
func buildCargoFolder() storedFolder {
	at := time.Date(2026, 12, 5, 20, 0, 0, 0, time.UTC)
	loaded := at.Add(10 * time.Minute)
	const (
		shipID    = cargoShipID
		shipName  = "Example Hauler"
		shipIdent = "EX-04"
	)
	gold := journaltest.CargoItem{Name: "gold", Count: 8}
	file := lines(
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{
			At: at.Add(5 * time.Second), Ship: "Type6", ShipLocalised: cargoShipType,
			ShipID: shipID, ShipName: shipName, ShipIdent: shipIdent,
		}.Line(),
		journaltest.Location{At: at.Add(10 * time.Second), Docked: true}.Line(),
		journaltest.Cargo{At: at.Add(12 * time.Second), Inventory: []journaltest.CargoItem{gold}}.Line(),
		journaltest.Missions{At: at.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{
			At: at.Add(16 * time.Second), Ship: "type6", ShipID: shipID, ShipName: shipName, ShipIdent: shipIdent,
			CargoCapacity: cargoCapacity,
		}.Line(),
		journaltest.Cargo{At: loaded, Count: 10, Omit: []string{"Inventory"}}.Line(),
	)
	hold := journaltest.Cargo{At: loaded, Inventory: []journaltest.CargoItem{
		gold,
		{Name: "painite", NameLocalised: "Painite", Count: 2, Stolen: 2},
	}}
	return storedFolder{
		files: map[string]string{
			journaltest.Name(at, 1): file,
			journaltest.CargoFile:   stored(hold.Content()),
			journaltest.StatusFile:  lines(journaltest.Status{At: loaded.Add(time.Minute), LegalState: "Clean"}.Line()),
		},
		askedAt: loaded.Add(2 * time.Minute),
	}
}

// buildPowerplayCargoFolder writes the folder of CG3, as buildCargoFolder
// writes that of CG1 and CG2. The commander logs in aboard a Type-6
// Transporter of a made-up name and ident, docked, and the ship's loadout
// gives the hold's capacity. Later the game writes a cargo line that lists no
// hold, and Cargo.json at the same time, with powerplayCargoUnits units of
// powerplayCargoGood, a code of the Powerplay goods table, with no display
// name, and 4 of gold. Status.json, written after that, says Clean.
func buildPowerplayCargoFolder() storedFolder {
	at := time.Date(2026, 12, 11, 18, 0, 0, 0, time.UTC)
	loaded := at.Add(10 * time.Minute)
	const (
		shipID    = powerplayCargoShipID
		shipName  = "Example Courier"
		shipIdent = "EX-36"
		capacity  = 32
	)
	file := lines(
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{
			At: at.Add(5 * time.Second), Ship: "Type6", ShipLocalised: cargoShipType,
			ShipID: shipID, ShipName: shipName, ShipIdent: shipIdent,
		}.Line(),
		journaltest.Location{At: at.Add(10 * time.Second), Docked: true}.Line(),
		journaltest.Missions{At: at.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{
			At: at.Add(16 * time.Second), Ship: "type6", ShipID: shipID, ShipName: shipName, ShipIdent: shipIdent,
			CargoCapacity: capacity,
		}.Line(),
		journaltest.Cargo{At: loaded, Count: powerplayCargoUnits + 4, Omit: []string{"Inventory"}}.Line(),
	)
	hold := journaltest.Cargo{At: loaded, Inventory: []journaltest.CargoItem{
		{Name: "gold", Count: 4},
		{Name: powerplayCargoGood, Count: powerplayCargoUnits},
	}}
	return storedFolder{
		files: map[string]string{
			journaltest.Name(at, 1): file,
			journaltest.CargoFile:   stored(hold.Content()),
			journaltest.StatusFile:  lines(journaltest.Status{At: loaded.Add(time.Minute), LegalState: "Clean"}.Line()),
		},
		askedAt: loaded.Add(2 * time.Minute),
	}
}

// buildEngineersFolder writes the folder of EN1 to EN5, and of EP3 and EP5.
// The commander logs in, and the login's list holds Felicity Farseer,
// unlocked at rank 3 and 62 percent; Elvira Martuuk, unlocked at rank 5 and 0
// percent; The Dweller, known; and Marco Qwent, invited. After the login the
// game writes a line for Marco Qwent alone: unlocked, at rank 1. The
// engineers' names and ids are the game's own; the progress is made up.
func buildEngineersFolder() storedFolder {
	at := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	file := lines(
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{At: at.Add(5 * time.Second)}.Line(),
		journaltest.EngineerProgress{At: at.Add(6 * time.Second), Engineers: []journaltest.EngineerEntry{
			{Engineer: "Felicity Farseer", EngineerID: 300100, Progress: "Unlocked", Rank: 3, RankProgress: 62},
			{Engineer: "Elvira Martuuk", EngineerID: 300160, Progress: "Unlocked", Rank: 5, RankProgress: 0},
			{Engineer: "The Dweller", EngineerID: 300180, Progress: "Known"},
			{Engineer: "Marco Qwent", EngineerID: 300200, Progress: "Invited"},
		}}.Line(),
		journaltest.Location{At: at.Add(10 * time.Second), StarSystem: journaltest.DefaultSystem, Body: journaltest.DefaultSystem, BodyType: "Star"}.Line(),
		journaltest.Missions{At: at.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{At: at.Add(16 * time.Second)}.Line(),
		journaltest.EngineerUpdate{At: at.Add(20 * time.Minute), Engineer: "Marco Qwent", EngineerID: 300200, Progress: "Unlocked", Rank: 1}.Line(),
	)
	return storedFolder{
		files:   map[string]string{journaltest.Name(at, 1): file},
		askedAt: at.Add(30 * time.Minute),
	}
}

// buildPlanFolder writes the folder of EP1, EP2 and TR2. The commander logs in
// aboard an Asp Explorer of a made-up name and ident. The login's engineer
// list holds Felicity Farseer, Professor Palin and Hera Tani, each unlocked at
// rank 5, and its materials list three kinds only: 2 Arsenic, 30 Chemical
// Processors and 3 Atypical Disrupted Wake Echoes. The ship's loadout has a
// frame shift drive with FSD_LongRange at grade 3, a third done, with no
// experimental effect; thrusters and a power plant with no engineering; and
// five other modules. Module codes, the blueprint and its id, and the
// engineers' names and ids are the game's own; every count, grade and rank is
// made up.
func buildPlanFolder() storedFolder {
	at := time.Date(2026, 12, 6, 15, 0, 0, 0, time.UTC)
	const (
		shipID    = planShipID
		shipName  = "Example Tinkerer"
		shipIdent = "EX-05"
		// fsdLongRangeGrade3 is the game's id of FSD_LongRange at grade 3.
		fsdLongRangeGrade3 = 128673692
	)
	m := func(name string, count int) journaltest.Material {
		return journaltest.Material{Name: name, Count: count}
	}
	drive := journaltest.Engineering{
		BlueprintID: fsdLongRangeGrade3, BlueprintName: "FSD_LongRange", Level: 3, Quality: 0.333333,
		Modifiers: []journaltest.Modifier{{Label: "FSDOptimalMass", Value: 1200.5, OriginalValue: 1050}},
	}
	modules := []journaltest.Module{
		{Slot: "Armour", Item: "asp_armour_grade1"},
		{Slot: "PowerPlant", Item: "int_powerplant_size5_class2", Priority: 1},
		{Slot: "MainEngines", Item: "int_engine_size5_class5"},
		{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size5_class5", Engineering: &drive},
		{Slot: "LifeSupport", Item: "int_lifesupport_size4_class1"},
		{Slot: "PowerDistributor", Item: "int_powerdistributor_size4_class5"},
		{Slot: "Radar", Item: "int_sensors_size4_class5", Priority: 2},
		{Slot: "FuelTank", Item: "int_fueltank_size5_class3", Priority: 1},
	}
	file := lines(
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at.Add(5 * time.Second)}.Line(),
		journaltest.Materials{
			At:           at.Add(5 * time.Second),
			Raw:          []journaltest.Material{m("arsenic", 2)},
			Manufactured: []journaltest.Material{m("chemicalprocessors", 30)},
			Encoded:      []journaltest.Material{m("disruptedwakeechoes", 3)},
		}.Line(),
		journaltest.LoadGame{
			At: at.Add(5 * time.Second), Ship: "Asp", ShipLocalised: planShipType,
			ShipID: shipID, ShipName: shipName, ShipIdent: shipIdent,
		}.Line(),
		journaltest.EngineerProgress{At: at.Add(6 * time.Second), Engineers: []journaltest.EngineerEntry{
			{Engineer: "Felicity Farseer", EngineerID: 300100, Progress: "Unlocked", Rank: 5, RankProgress: 0},
			{Engineer: "Professor Palin", EngineerID: 300220, Progress: "Unlocked", Rank: 5, RankProgress: 0},
			{Engineer: "Hera Tani", EngineerID: 300090, Progress: "Unlocked", Rank: 5, RankProgress: 0},
		}}.Line(),
		journaltest.Location{At: at.Add(10 * time.Second), StarSystem: journaltest.DefaultSystem, Body: journaltest.DefaultSystem, BodyType: "Star"}.Line(),
		journaltest.Missions{At: at.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{
			At: at.Add(16 * time.Second), Ship: "asp", ShipID: shipID, ShipName: shipName, ShipIdent: shipIdent,
			Modules: modules,
		}.Line(),
	)
	return storedFolder{
		files:   map[string]string{journaltest.Name(at, 1): file},
		askedAt: at.Add(5 * time.Minute),
	}
}

// buildTradeFolder writes the folder of TR1. The commander logs in, and the
// login's list holds 60 Eccentric Hyperspace Trajectories, the grade 4 of the
// group Datamined Wake Exceptions is the grade 5 of; 30 Adaptive Encryptors
// Capture, a grade 5 encoded material of another group; 12 Atypical
// Disrupted Wake Echoes, the grade 1 of the target's group; 100 Iron; and no
// Datamined Wake Exceptions. The materials are the game's own; every count is
// made up.
func buildTradeFolder() storedFolder {
	at := time.Date(2026, 12, 6, 18, 0, 0, 0, time.UTC)
	m := func(name string, count int) journaltest.Material {
		return journaltest.Material{Name: name, Count: count}
	}
	file := lines(
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at.Add(5 * time.Second)}.Line(),
		journaltest.Materials{
			At:           at.Add(5 * time.Second),
			Raw:          []journaltest.Material{m(tradeLeftOut[1].(string), 100)},
			Manufactured: []journaltest.Material{},
			Encoded: []journaltest.Material{
				m(tradeGradeUp, 60), m(tradeOtherGroup, 30), m(tradeLeftOut[0].(string), 12),
			},
		}.Line(),
		journaltest.LoadGame{At: at.Add(5 * time.Second)}.Line(),
		journaltest.Location{At: at.Add(10 * time.Second), StarSystem: journaltest.DefaultSystem, Body: journaltest.DefaultSystem, BodyType: "Star"}.Line(),
		journaltest.Missions{At: at.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{At: at.Add(16 * time.Second)}.Line(),
	)
	return storedFolder{
		files:   map[string]string{journaltest.Name(at, 1): file},
		askedAt: at.Add(5 * time.Minute),
	}
}

// buildSynthesisFolder writes the folder of SY1 to SY3. The commander logs
// in with a list of materials and later synthesises once, spending 1
// Carbon, 1 Vanadium and 1 Germanium, the basic FSD Injection's recipe; the
// line's Name, which the reader does not decode, is the builder's own. After
// it the player holds 20 Carbon, 12 Vanadium, 12 Germanium, 4 Cadmium, 4
// Niobium, 9 Arsenic, 2 Yttrium, 47 Iron, 30 Nickel, 7 Manganese, 5 Focus
// Crystals, 6 Guardian Power Conduit and 9 Guardian Sentinel Wreckage
// Components, and no Polonium, each under its cap; no other line after the
// list changes a material. Exactly seven recipes of the synthesis table can
// then be made. Every count is made up.
func buildSynthesisFolder() storedFolder {
	at := time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)
	m := func(name string, count int) journaltest.Material {
		return journaltest.Material{Name: name, Count: count}
	}
	file := lines(
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at.Add(5 * time.Second)}.Line(),
		journaltest.Materials{
			At: at.Add(5 * time.Second),
			Raw: []journaltest.Material{
				m("carbon", 21), m("vanadium", 13), m("germanium", 13), m("cadmium", 4), m("niobium", 4),
				m("arsenic", 9), m("yttrium", 2), m("iron", 47), m("nickel", 30), m("manganese", 7),
			},
			Manufactured: []journaltest.Material{
				m("focuscrystals", 5), m("guardian_powerconduit", 6), m("guardian_sentinel_wreckagecomponents", 9),
			},
			Encoded: []journaltest.Material{},
		}.Line(),
		journaltest.LoadGame{At: at.Add(5 * time.Second)}.Line(),
		journaltest.Location{At: at.Add(10 * time.Second), StarSystem: journaltest.DefaultSystem, Body: journaltest.DefaultSystem, BodyType: "Star"}.Line(),
		journaltest.Missions{At: at.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{At: at.Add(16 * time.Second)}.Line(),
		journaltest.Synthesis{At: at.Add(5 * time.Minute), Materials: []journaltest.Material{
			m("carbon", 1), m("vanadium", 1), m("germanium", 1),
		}}.Line(),
	)
	return storedFolder{
		files:   map[string]string{journaltest.Name(at, 1): file},
		askedAt: at.Add(10 * time.Minute),
	}
}

// buildMissionsFolder writes the folder of MI1, asked at a time T. In the
// older file the commander logs in docked at Abraham Lincoln in Sol, accepts
// mission A, a delivery of 20 units of Gold to Miller Depot in Barnard's Star
// that expires two days after T, and mission E, a courier mission that
// expires an hour before T, and closes the game. The newest file is a login
// an hour before T, docked at the same station, whose mission list names A
// and E as active, and a third, Z, that no file holds an acceptance of, with
// a day left. Then the commander accepts mission B, a kill mission in Alpha
// Centauri that expires six hours after T, and mission C, sent to Wolf 359,
// that expires three days after T, and the game redirects C to Abraham
// Lincoln in Sol, where it was taken. No expiry lies within an hour of T but
// E's, which is an hour before it, so a test on the real clock sees the same
// statuses. Every mission, id, amount and expiry is made up; the systems,
// the stations and the factions are well-known public ones.
func buildMissionsFolder() storedFolder {
	asked := time.Date(2026, 12, 7, 21, 0, 0, 0, time.UTC)
	older := time.Date(2026, 12, 6, 18, 0, 0, 0, time.UTC)
	newest := asked.Add(-time.Hour)
	listed := newest.Add(15 * time.Second)
	const (
		idA, idB, idC, idE, idZ = 910000001, 910000002, 910000003, 910000005, 910000026
		courier                 = "Mission_Courier"
	)
	expiresA, expiresE := asked.Add(48*time.Hour), asked.Add(-time.Hour)
	noGoods := []string{"Commodity", "Commodity_Localised", "Count"}
	secondsLeft := func(expiry time.Time) int64 { return max(0, int64(expiry.Sub(listed)/time.Second)) }

	olderFile := lines(
		journaltest.Fileheader{At: older}.Line(),
		journaltest.Commander{At: older.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{At: older.Add(5 * time.Second)}.Line(),
		journaltest.Location{At: older.Add(10 * time.Second), Docked: true}.Line(),
		journaltest.Missions{At: older.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{At: older.Add(16 * time.Second)}.Line(),
		journaltest.MissionAccepted{
			At: older.Add(10 * time.Minute), MissionID: idA, Name: "Mission_Delivery", LocalisedName: missionA,
			Faction: "Mother Gaia", Expiry: expiresA,
		}.Line(),
		journaltest.MissionAccepted{
			At: older.Add(12 * time.Minute), MissionID: idE, Name: courier, LocalisedName: missionE,
			Faction: "Mother Gaia", Reward: 12000, Expiry: expiresE, Omit: noGoods,
		}.Line(),
		journaltest.Shutdown{At: older.Add(30 * time.Minute)}.Line(),
	)

	newestFile := lines(
		journaltest.Fileheader{At: newest}.Line(),
		journaltest.Commander{At: newest.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{At: newest.Add(5 * time.Second)}.Line(),
		journaltest.Location{At: newest.Add(10 * time.Second), Docked: true}.Line(),
		journaltest.Missions{At: listed, Active: []journaltest.ListedMission{
			{MissionID: idA, Name: "Mission_Delivery", Expires: secondsLeft(expiresA)},
			{MissionID: idE, Name: courier, Expires: secondsLeft(expiresE)},
			{MissionID: idZ, Name: missionZ, Expires: 86400},
		}}.Line(),
		journaltest.Loadout{At: newest.Add(16 * time.Second)}.Line(),
		journaltest.MissionAccepted{
			At: newest.Add(10 * time.Minute), MissionID: idB, Name: "Mission_Massacre", LocalisedName: missionB,
			Faction: "Sol Workers' Party", TargetType: "$MissionUtil_FactionTag_Pirate;", TargetTypeLocalised: "Pirates",
			KillCount: 12, DestinationSystem: missionBSystem, Reward: 250000, Expiry: asked.Add(6 * time.Hour),
			Omit: append([]string{"DestinationStation"}, noGoods...),
		}.Line(),
		journaltest.MissionAccepted{
			At: newest.Add(12 * time.Minute), MissionID: idC, Name: courier, LocalisedName: missionC,
			Faction: "Mother Gaia", DestinationSystem: "Wolf 359", Reward: 30000, Expiry: asked.Add(72 * time.Hour),
			Omit: append([]string{"DestinationStation"}, noGoods...),
		}.Line(),
		journaltest.MissionRedirected{
			At: newest.Add(30 * time.Minute), MissionID: idC, Name: courier, LocalisedName: missionC,
			NewDestinationSystem: journaltest.DefaultSystem, NewDestinationStation: journaltest.DefaultStation,
			OldDestinationSystem: "Wolf 359", Omit: []string{"OldDestinationStation"},
		}.Line(),
	)

	return storedFolder{
		files: map[string]string{
			journaltest.Name(older, 1):  olderFile,
			journaltest.Name(newest, 1): newestFile,
		},
		askedAt: asked,
	}
}

// buildRanksFolder writes the folder of RK1. The commander logs in, and the
// login's rank list gives combat 3, trade 5, exploration 4 and the other five
// ladders 0, and its progress list combat 41, trade 88 and exploration 10
// percent, the others 0. After the login the game writes a promotion to trade
// 6. Every rank and percentage is made up.
func buildRanksFolder() storedFolder {
	at := time.Date(2026, 12, 6, 20, 0, 0, 0, time.UTC)
	file := lines(
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{At: at.Add(5 * time.Second)}.Line(),
		journaltest.Rank{At: at.Add(6 * time.Second), Ranks: journaltest.Ladders{Combat: 3, Trade: 5, Explore: 4}}.Line(),
		journaltest.Progress{At: at.Add(6 * time.Second), Percent: journaltest.Ladders{Combat: 41, Trade: 88, Explore: 10}}.Line(),
		journaltest.Location{At: at.Add(10 * time.Second), StarSystem: journaltest.DefaultSystem, Body: journaltest.DefaultSystem, BodyType: "Star"}.Line(),
		journaltest.Missions{At: at.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{At: at.Add(16 * time.Second)}.Line(),
		journaltest.Promotion{At: at.Add(20 * time.Minute), Ladder: "Trade", Rank: 6}.Line(),
	)
	return storedFolder{
		files:   map[string]string{journaltest.Name(at, 1): file},
		askedAt: at.Add(30 * time.Minute),
	}
}

// buildVouchersFolder writes the folder of UV1: one file, with a login, a
// bounty whose rewards are 10,000 from Mother Gaia and 5,000 from Sol
// Workers' Party, a combat bond of 20,000 from Sol Constitution Party, and a
// redemption of bounties that names Mother Gaia with 10,000. The folder
// holds no death. Every amount is made up; the factions are well-known public
// ones.
func buildVouchersFolder() storedFolder {
	at := time.Date(2026, 12, 6, 21, 0, 0, 0, time.UTC)
	file := lines(
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{At: at.Add(5 * time.Second)}.Line(),
		journaltest.Location{At: at.Add(10 * time.Second), Docked: true}.Line(),
		journaltest.Missions{At: at.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{At: at.Add(16 * time.Second)}.Line(),
		journaltest.Bounty{At: at.Add(20 * time.Minute), Rewards: []journaltest.BountyReward{
			{Faction: voucherGaia, Reward: 10000}, {Faction: voucherWorkers, Reward: 5000},
		}}.Line(),
		journaltest.FactionKillBond{At: at.Add(25 * time.Minute), AwardingFaction: voucherConstitution, Reward: 20000}.Line(),
		journaltest.RedeemVoucher{At: at.Add(40 * time.Minute), Factions: []journaltest.RedeemedFaction{
			{Faction: voucherGaia, Amount: 10000},
		}}.Line(),
	)
	return storedFolder{
		files:   map[string]string{journaltest.Name(at, 1): file},
		askedAt: at.Add(time.Hour),
	}
}

// buildFleetFolder writes the folder of SS1, SM1 and SM2. In the older file
// the commander logs in aboard a Cobra Mk III named Made Up, docks at Hutton
// Orbital in Alpha Centauri, jumps to Sol and docks at Abraham Lincoln. There
// the game writes the list of stored ships: an Asp Explorer here, with no
// name, and a Type-6 Transporter at Hutton Orbital's market, with a transfer
// price of fleetTransferPrice. It also writes the list of stored modules: a 5A
// frame shift drive here, engineered with FSD_LongRange at grade 5; another,
// not engineered, at Hutton Orbital's market; a 3A fuel scoop in Barnard's
// Star at a market no line names; and a small fixed beam laser here, whose
// rating the server does not know. The game is closed. In the newest file the
// commander logs in docked at Abraham Lincoln, buys a power distributor whose
// line stores the one it replaces, swaps into the Asp Explorer, which stores
// the Cobra, and the game writes the Asp Explorer's loadout, which names it
// fleetFlyingName.
func buildFleetFolder() storedFolder {
	older := time.Date(2026, 12, 4, 18, 0, 0, 0, time.UTC)
	closed := older.Add(40 * time.Minute)
	newest := time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)
	const (
		cobraID       = 1
		aspID         = 3
		type6ID       = 4
		cobraName     = "Made Up"
		cobraIdent    = "TP-01"
		aspIdent      = "TP-02"
		homeMarket    = journaltest.DefaultMarketID
		huttonMarket  = journaltest.DefaultRemoteMarketID
		unnamedMarket = 3000000099
		oldPower      = "int_powerdistributor_size4_class1"
		newPower      = "int_powerdistributor_size4_class5"
		drive         = "int_hyperdrive_size5_class5"
	)
	cobraLoadout := func(at time.Time, power string) string {
		return journaltest.Loadout{
			At: at, Ship: "cobramkiii", ShipID: cobraID, ShipName: cobraName, ShipIdent: cobraIdent,
			Modules: []journaltest.Module{
				{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size4_class5"},
				{Slot: "PowerDistributor", Item: power},
				{Slot: "PowerPlant", Item: "int_powerplant_size4_class2", Priority: 1},
			},
		}.Line()
	}
	cobraLogin := func(at time.Time) string {
		return journaltest.LoadGame{
			At: at, Ship: "CobraMkIII", ShipLocalised: fleetCobra, ShipID: cobraID, ShipName: cobraName, ShipIdent: cobraIdent,
		}.Line()
	}

	olderFile := lines(
		journaltest.Fileheader{At: older}.Line(),
		journaltest.Commander{At: older.Add(5 * time.Second)}.Line(),
		cobraLogin(older.Add(5*time.Second)),
		journaltest.Location{
			At: older.Add(10 * time.Second), StarSystem: fleetRemoteSystem, SystemAddress: journaltest.DefaultSystemAddress + 1,
			Body: fleetRemoteSystem, BodyType: "Star",
		}.Line(),
		journaltest.Missions{At: older.Add(15 * time.Second)}.Line(),
		cobraLoadout(older.Add(16*time.Second), oldPower),
		journaltest.Docked{
			At: older.Add(5 * time.Minute), StationName: fleetRemoteStation, StationType: "Orbis",
			StarSystem: fleetRemoteSystem, SystemAddress: journaltest.DefaultSystemAddress + 1, MarketID: huttonMarket,
		}.Line(),
		journaltest.Undocked{At: older.Add(10 * time.Minute), StationName: fleetRemoteStation, MarketID: huttonMarket}.Line(),
		journaltest.FSDJump{At: older.Add(20 * time.Minute), StarSystem: fleetHomeSystem}.Line(),
		journaltest.Docked{At: older.Add(30 * time.Minute), StationName: fleetHomeStation, StarSystem: fleetHomeSystem, MarketID: homeMarket}.Line(),
		journaltest.StoredShips{
			At: older.Add(32 * time.Minute), StationName: fleetHomeStation, MarketID: homeMarket, StarSystem: fleetHomeSystem,
			ShipsHere: []journaltest.ListedShip{{ShipID: aspID, ShipType: "asp", ShipTypeLocalised: "Asp Explorer", Value: 6000000}},
			ShipsRemote: []journaltest.ListedShip{{
				ShipID: type6ID, ShipType: "type6", ShipTypeLocalised: fleetType6, Value: 1000000,
				StarSystem: fleetRemoteSystem, ShipMarketID: huttonMarket, TransferPrice: fleetTransferPrice, TransferTime: 600,
			}},
		}.Line(),
		journaltest.StoredModules{
			At: older.Add(34 * time.Minute), MarketID: homeMarket, StationName: fleetHomeStation, StarSystem: fleetHomeSystem,
			Items: []journaltest.ListedModule{
				{
					Name: drive, StorageSlot: 1, StarSystem: fleetHomeSystem, MarketID: homeMarket,
					Engineering: journaltest.StoredEngineering{Blueprint: fleetDriveBlueprint, Level: 5, Quality: 1},
				},
				{Name: drive, StorageSlot: 2, StarSystem: fleetRemoteSystem, MarketID: huttonMarket, TransferCost: 1500, TransferTime: 600},
				{Name: "int_fuelscoop_size3_class5", StorageSlot: 3, StarSystem: "Barnard's Star", MarketID: unnamedMarket, TransferCost: 2500, TransferTime: 900},
				{Name: "hpt_beamlaser_fixed_small", StorageSlot: 4, StarSystem: fleetHomeSystem, MarketID: homeMarket},
			},
		}.Line(),
		journaltest.Shutdown{At: closed}.Line(),
	)

	newestFile := lines(
		journaltest.Fileheader{At: newest}.Line(),
		journaltest.Commander{At: newest.Add(5 * time.Second)}.Line(),
		cobraLogin(newest.Add(5*time.Second)),
		journaltest.Location{
			At: newest.Add(10 * time.Second), StarSystem: fleetHomeSystem, Docked: true,
			StationName: fleetHomeStation, MarketID: homeMarket, Body: fleetHomeStation, BodyType: "Station",
		}.Line(),
		journaltest.Missions{At: newest.Add(15 * time.Second)}.Line(),
		cobraLoadout(newest.Add(16*time.Second), oldPower),
		journaltest.ModuleBuy{
			At: newest.Add(5 * time.Minute), Slot: "PowerDistributor", BuyItem: newPower, StoredItem: oldPower,
			MarketID: homeMarket, ShipID: cobraID,
		}.Line(),
		journaltest.ShipyardSwap{
			At: newest.Add(8 * time.Minute), ShipType: "asp", ShipTypeLocalised: "Asp Explorer", ShipID: aspID,
			OldShip: "CobraMkIII", OldShipID: cobraID, MarketID: homeMarket,
		}.Line(),
		journaltest.Loadout{
			At: newest.Add(8*time.Minute + 2*time.Second), Ship: "asp", ShipID: aspID, ShipName: fleetFlyingName, ShipIdent: aspIdent,
		}.Line(),
	)

	return storedFolder{
		files: map[string]string{
			journaltest.Name(older, 1):  olderFile,
			journaltest.Name(newest, 1): newestFile,
		},
		askedAt: newest.Add(10 * time.Minute),
	}
}

// buildHangarFolder writes the folder of SL7, EP4 and SS2. In the older file
// the commander logs in aboard the first ship, an Asp Explorer of a made-up
// name and ident, docked at Hutton Orbital in Alpha Centauri, and the game
// writes its loadout, with a made-up rebuy cost: a frame shift drive with
// FSD_LongRange at grade 3, done, and a stock power plant among eight
// modules. A roll then takes the drive to grade 4, one of the four rolls
// that grade takes at rank 5 done, and no loadout follows it. The commander
// jumps to Sol and docks at Abraham Lincoln, where the game writes the list
// of stored ships: the second ship, a Python, here, and the third, a Type-6
// Transporter, at Hutton Orbital, with a transfer price. The commander swaps
// into the Python, which stores the Asp Explorer, and the game writes the
// Python's loadout, of its own name, ident and rebuy cost, with a drive that
// has no engineering. The game is closed. In the newest file the commander
// logs in aboard the Python, docked at Abraham Lincoln, with the list of
// materials and the progress with the engineers: Felicity Farseer, who
// offers the frame shift drive to grade 5, unlocked at rank 5; and the game
// writes the Python's loadout. ModulesInfo.json is written aboard the Python
// after it, listing its power plant. So the Asp Explorer is in storage with
// a loadout only the older file holds, patched by a roll no loadout line
// states; the Type-6 is in storage with no loadout line; and the power file
// is the ship flown's. Module codes, the blueprint and its ids, and the
// engineer's name and id are the game's own; every name, ident, id, count,
// price and figure is made up.
func buildHangarFolder() storedFolder {
	older := time.Date(2026, 12, 8, 18, 0, 0, 0, time.UTC)
	rolled := older.Add(10 * time.Minute)
	newest := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	panel := newest.Add(5 * time.Minute)
	const (
		// fsdLongRangeGrade3 is the game's id of FSD_LongRange at grade 3.
		fsdLongRangeGrade3 = 128673692
		felicity           = "Felicity Farseer"
		felicityID         = 300100
		storedPlant        = "int_powerplant_size5_class2"
		storedDrive        = "int_hyperdrive_size5_class5"
		flownPlant         = "int_powerplant_size7_class2"
		flownDrive         = "int_hyperdrive_size5_class5"
		homeMarket         = journaltest.DefaultMarketID
		huttonMarket       = journaltest.DefaultRemoteMarketID
		huttonStation      = "Hutton Orbital"
		huttonSystem       = journaltest.DefaultRemoteSystem
		huttonAddress      = journaltest.DefaultSystemAddress + 1
	)
	m := func(name string, count int) journaltest.Material {
		return journaltest.Material{Name: name, Count: count}
	}
	drive := journaltest.Engineering{
		Engineer: felicity, EngineerID: felicityID,
		BlueprintID: fsdLongRangeGrade3, BlueprintName: hangarDriveBlueprint, Level: 3, Quality: 1,
		Modifiers: []journaltest.Modifier{{Label: "FSDOptimalMass", Value: 1250.5, OriginalValue: 1050}},
	}
	roll := drive
	roll.BlueprintID, roll.Level, roll.Quality = journaltest.FSDLongRangeGrade4, 4, hangarDriveProgress/100
	roll.Modifiers = []journaltest.Modifier{{Label: "FSDOptimalMass", Value: 1310.25, OriginalValue: 1050}}

	storedModules := []journaltest.Module{
		{Slot: "Armour", Item: "asp_armour_grade1"},
		{Slot: "PowerPlant", Item: storedPlant, Priority: 1},
		{Slot: "MainEngines", Item: "int_engine_size5_class5"},
		{Slot: "FrameShiftDrive", Item: storedDrive, Engineering: &drive},
		{Slot: "LifeSupport", Item: "int_lifesupport_size4_class1"},
		{Slot: "PowerDistributor", Item: "int_powerdistributor_size4_class5"},
		{Slot: "Radar", Item: "int_sensors_size4_class5", Priority: 2},
		{Slot: "FuelTank", Item: "int_fueltank_size5_class3", Priority: 1},
	}
	flownModules := []journaltest.Module{
		{Slot: "Armour", Item: "python_armour_grade1"},
		{Slot: "PowerPlant", Item: flownPlant, Priority: 1},
		{Slot: "MainEngines", Item: "int_engine_size6_class5"},
		{Slot: "FrameShiftDrive", Item: flownDrive},
		{Slot: "LifeSupport", Item: "int_lifesupport_size5_class1"},
		{Slot: "PowerDistributor", Item: "int_powerdistributor_size7_class5"},
		{Slot: "Radar", Item: "int_sensors_size6_class5", Priority: 2},
		{Slot: "FuelTank", Item: "int_fueltank_size5_class3", Priority: 1},
	}
	flownLoadout := func(at time.Time) string {
		return journaltest.Loadout{
			At: at, Ship: hangarFlownCode, ShipID: hangarFlownID, ShipName: hangarFlownName, ShipIdent: hangarFlownIdent,
			MaxJumpRange: 21.5, UnladenMass: 610.25, CargoCapacity: 64, FuelMain: 32, FuelReserve: 0.83,
			Rebuy: hangarFlownRebuy, Modules: flownModules,
		}.Line()
	}

	olderFile := lines(
		journaltest.Fileheader{At: older}.Line(),
		journaltest.Commander{At: older.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{
			At: older.Add(5 * time.Second), Ship: "Asp", ShipLocalised: hangarStoredType,
			ShipID: hangarStoredID, ShipName: hangarStoredName, ShipIdent: hangarStoredIdent,
		}.Line(),
		journaltest.Location{
			At: older.Add(10 * time.Second), StarSystem: huttonSystem, SystemAddress: huttonAddress, Docked: true,
			StationName: huttonStation, StationType: "Orbis", MarketID: huttonMarket, Body: huttonStation, BodyType: "Station",
		}.Line(),
		journaltest.Missions{At: older.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{
			At: older.Add(16 * time.Second), Ship: hangarStoredCode, ShipID: hangarStoredID,
			ShipName: hangarStoredName, ShipIdent: hangarStoredIdent,
			MaxJumpRange: 30.25, UnladenMass: 380.5, CargoCapacity: 8, FuelMain: 32, FuelReserve: 0.63,
			Rebuy: hangarStoredRebuy, Modules: storedModules,
		}.Line(),
		journaltest.EngineerCraft{
			At: rolled, Slot: "FrameShiftDrive", Module: storedDrive, Engineering: roll,
			Ingredients: []journaltest.Material{m("manganese", 1), m("chemicaldistillery", 1), m("hyperspacetrajectories", 1)},
		}.Line(),
		journaltest.Undocked{At: older.Add(12 * time.Minute), StationName: huttonStation, MarketID: huttonMarket}.Line(),
		journaltest.FSDJump{At: older.Add(20 * time.Minute), StarSystem: journaltest.DefaultSystem}.Line(),
		journaltest.Docked{
			At: older.Add(30 * time.Minute), StationName: journaltest.DefaultStation, StarSystem: journaltest.DefaultSystem, MarketID: homeMarket,
		}.Line(),
		journaltest.StoredShips{
			At: older.Add(32 * time.Minute), StationName: journaltest.DefaultStation, MarketID: homeMarket, StarSystem: journaltest.DefaultSystem,
			ShipsHere: []journaltest.ListedShip{{ShipID: hangarFlownID, ShipType: hangarFlownCode, ShipTypeLocalised: hangarFlownType, Value: 56000000}},
			ShipsRemote: []journaltest.ListedShip{{
				ShipID: hangarRemoteID, ShipType: hangarRemoteCode, ShipTypeLocalised: hangarRemoteType, Value: 1000000,
				StarSystem: huttonSystem, ShipMarketID: huttonMarket, TransferPrice: hangarTransferPrice, TransferTime: 900,
			}},
		}.Line(),
		journaltest.ShipyardSwap{
			At: older.Add(35 * time.Minute), ShipType: hangarFlownCode, ShipTypeLocalised: hangarFlownType, ShipID: hangarFlownID,
			OldShip: "Asp", OldShipID: hangarStoredID, MarketID: homeMarket,
		}.Line(),
		flownLoadout(older.Add(35*time.Minute+2*time.Second)),
		journaltest.Shutdown{At: older.Add(40 * time.Minute)}.Line(),
	)

	newestFile := lines(
		journaltest.Fileheader{At: newest}.Line(),
		journaltest.Commander{At: newest.Add(5 * time.Second)}.Line(),
		journaltest.Materials{
			At:           newest.Add(5 * time.Second),
			Raw:          []journaltest.Material{m("arsenic", 4), m("manganese", 6)},
			Manufactured: []journaltest.Material{m("chemicaldistillery", 5), m("chemicalmanipulators", 2)},
			Encoded:      []journaltest.Material{m("hyperspacetrajectories", 3), m("dataminedwake", 1)},
		}.Line(),
		journaltest.LoadGame{
			At: newest.Add(5 * time.Second), Ship: "Python", ShipLocalised: hangarFlownType,
			ShipID: hangarFlownID, ShipName: hangarFlownName, ShipIdent: hangarFlownIdent,
		}.Line(),
		journaltest.EngineerProgress{At: newest.Add(6 * time.Second), Engineers: []journaltest.EngineerEntry{
			{Engineer: felicity, EngineerID: felicityID, Progress: "Unlocked", Rank: 5, RankProgress: 0},
		}}.Line(),
		journaltest.Location{
			At: newest.Add(10 * time.Second), StarSystem: journaltest.DefaultSystem, Docked: true,
			StationName: journaltest.DefaultStation, MarketID: homeMarket, Body: journaltest.DefaultStation, BodyType: "Station",
		}.Line(),
		journaltest.Missions{At: newest.Add(15 * time.Second)}.Line(),
		flownLoadout(newest.Add(16*time.Second)),
	)

	// The Python's draws; every figure is a sum of halves and quarters. The
	// file lists the ship's power plant with a draw of 0, as the game's does.
	draws := journaltest.ModulesInfo{At: panel, Modules: []journaltest.ModuleDraw{
		{Slot: "PowerPlant", Item: flownPlant, Power: 0, Priority: 1},
		{Slot: "MainEngines", Item: "int_engine_size6_class5", Power: 5.5},
		{Slot: "FrameShiftDrive", Item: flownDrive, Power: 0.5},
		{Slot: "PowerDistributor", Item: "int_powerdistributor_size7_class5", Power: 0.75},
		{Slot: "LifeSupport", Item: "int_lifesupport_size5_class1", Power: 0.5},
		{Slot: "Radar", Item: "int_sensors_size6_class5", Power: 0.5, Priority: 2},
	}}

	return storedFolder{
		files: map[string]string{
			journaltest.Name(older, 1):  olderFile,
			journaltest.Name(newest, 1): newestFile,
			journaltest.ModulesInfoFile: stored(draws.Content()),
		},
		askedAt: newest.Add(10 * time.Minute),
	}
}

// buildPowerplayFolder writes the folder of PP1, PO1 and RK2. In the older
// file, on Wednesday 2026-12-09, a commander pledged to powerplayPower for
// thirty days logs in, with a Powerplay line that gives rank powerplayRank
// and 10,000 merits, and gains 200 merits. In the newer file, on Thursday
// 2026-12-10, after the weekly cycle turned over at 07:00 UTC, the same
// commander logs in with no Powerplay line, as the game sometimes does, and
// with the lists of ranks, progress and reputation, in powerplaySystem,
// which their own Power controls; and gains 300 and then 150 merits, to
// powerplayMerits. So the rank and the start of the pledge are found only by
// the walk into the older file, and the merits of the cycle are the newer
// file's 450. The place line lists the factions out of the order of their
// influence; the first two of politicsFactionsByInfluence are at war, and
// politicsPendingFaction has politicsPendingState pending. The federation's
// reputation is exactly on the threshold of friendly. Every rank, merit,
// reputation, influence and figure of the politics is made up.
func buildPowerplayFolder() storedFolder {
	older := time.Date(2026, 12, 9, 19, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC)
	const thirtyDays = 30 * 24 * 60 * 60

	gaia, constitution, workers := politicsControllingFaction, politicsPendingFaction, politicsFactionsByInfluence[2].(string)
	politics := journaltest.Politics{
		Allegiance:          "Federation",
		Government:          "$government_Democracy;",
		GovernmentLocalised: "Democracy",
		Security:            "$SYSTEM_SECURITY_high;",
		SecurityLocalised:   "High Security",
		ControllingFaction:  gaia,
		Powerplay: &journaltest.SystemPowerplay{
			State:            powerplayState,
			ControllingPower: powerplayPower,
			Powers:           []string{powerplayPower, powerplayRival},
			ControlProgress:  0.75,
			Reinforcement:    1200,
			Undermining:      300,
		},
		Factions: []journaltest.Faction{
			{Name: workers, Influence: 0.15, Government: "Democracy", Allegiance: "Federation", MyReputation: 0},
			{
				Name: gaia, FactionState: "War", Influence: 0.55, Government: "Democracy", Allegiance: "Federation",
				MyReputation: 40.5, ActiveStates: []string{"War"},
			},
			{
				Name: constitution, FactionState: "War", Influence: 0.3, Government: "Dictatorship", Allegiance: "Federation",
				MyReputation: -10, ActiveStates: []string{"War"}, PendingStates: []string{politicsPendingState},
			},
		},
		Conflicts: []journaltest.Conflict{{
			WarType:  "war",
			Faction1: journaltest.ConflictSide{Name: gaia, Stake: "Example Port", WonDays: 2},
			Faction2: journaltest.ConflictSide{Name: constitution, WonDays: 1},
		}},
	}

	olderFile := lines(
		journaltest.Fileheader{At: older}.Line(),
		journaltest.Commander{At: older.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{At: older.Add(5 * time.Second)}.Line(),
		journaltest.Location{At: older.Add(10 * time.Second), StarSystem: powerplaySystem, Body: powerplaySystem, BodyType: "Star"}.Line(),
		journaltest.Powerplay{
			At: older.Add(12 * time.Second), Power: powerplayPower, Rank: powerplayRank, Merits: 10000, TimePledged: thirtyDays,
		}.Line(),
		journaltest.Missions{At: older.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{At: older.Add(16 * time.Second)}.Line(),
		journaltest.PowerplayMerits{At: older.Add(20 * time.Minute), Power: powerplayPower, MeritsGained: 200, TotalMerits: 10200}.Line(),
		journaltest.Shutdown{At: older.Add(40 * time.Minute)}.Line(),
	)

	newerFile := lines(
		journaltest.Fileheader{At: newer}.Line(),
		journaltest.Commander{At: newer.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{At: newer.Add(5 * time.Second)}.Line(),
		journaltest.Rank{At: newer.Add(6 * time.Second), Ranks: journaltest.Ladders{Combat: 3, Trade: 5, Explore: 4}}.Line(),
		journaltest.Progress{At: newer.Add(6 * time.Second), Percent: journaltest.Ladders{Combat: 41, Trade: 88, Explore: 10}}.Line(),
		journaltest.Reputation{
			At:         newer.Add(6 * time.Second),
			Federation: powerplayReputation[0], Empire: powerplayReputation[1],
			Alliance: powerplayReputation[2], Independent: powerplayReputation[3],
		}.Line(),
		journaltest.Location{
			At: newer.Add(10 * time.Second), StarSystem: powerplaySystem, Body: powerplaySystem, BodyType: "Star", Politics: politics,
		}.Line(),
		journaltest.Missions{At: newer.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{At: newer.Add(16 * time.Second)}.Line(),
		journaltest.PowerplayMerits{At: newer.Add(10 * time.Minute), Power: powerplayPower, MeritsGained: 300, TotalMerits: 10500}.Line(),
		journaltest.PowerplayMerits{
			At: newer.Add(20 * time.Minute), Power: powerplayPower, MeritsGained: 150, TotalMerits: powerplayMerits,
		}.Line(),
	)

	return storedFolder{
		files: map[string]string{
			journaltest.Name(older, 1): olderFile,
			journaltest.Name(newer, 1): newerFile,
		},
		askedAt: newer.Add(30 * time.Minute),
	}
}

// buildUnoccupiedFolder writes the folder of PO2. A commander pledged to
// powerplayPower logs in in Sol, with a Powerplay line, and jumps into
// unoccupiedSystem, which no Power controls: its Powers are
// unoccupiedPowers, the two with conflict progress, theirs among them, with
// unoccupiedProgress. Every rank, merit, influence and figure of the
// politics is made up.
func buildUnoccupiedFolder() storedFolder {
	at := time.Date(2026, 12, 8, 20, 0, 0, 0, time.UTC)
	rival, own := unoccupiedPowers[0].(string), unoccupiedPowers[1].(string)
	politics := journaltest.Politics{
		Allegiance:          "Alliance",
		Government:          "$government_Corporate;",
		GovernmentLocalised: "Corporate",
		Security:            "$SYSTEM_SECURITY_medium;",
		SecurityLocalised:   "Medium Security",
		ControllingFaction:  "Alpha Centauri Inc",
		Powerplay: &journaltest.SystemPowerplay{
			State:  "Unoccupied",
			Powers: []string{rival, own},
			ConflictProgress: []journaltest.ConflictProgress{
				{Power: rival, Progress: unoccupiedProgress[0].(float64)},
				{Power: own, Progress: unoccupiedProgress[1].(float64)},
			},
		},
		Factions: []journaltest.Faction{
			{Name: "Alpha Centauri Inc", Influence: 0.6, Government: "Corporate", Allegiance: "Alliance", MyReputation: 5},
			{Name: "Hutton Orbital Truckers", Influence: 0.4, Government: "Cooperative", Allegiance: "Independent", MyReputation: 20},
		},
	}
	file := lines(
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{At: at.Add(5 * time.Second)}.Line(),
		journaltest.Location{At: at.Add(10 * time.Second), StarSystem: powerplaySystem, Body: powerplaySystem, BodyType: "Star"}.Line(),
		journaltest.Powerplay{At: at.Add(12 * time.Second), Power: own, Rank: 2, Merits: 3000, TimePledged: 7 * 24 * 60 * 60}.Line(),
		journaltest.Missions{At: at.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{At: at.Add(16 * time.Second)}.Line(),
		journaltest.FSDJump{
			At: at.Add(10 * time.Minute), StarSystem: unoccupiedSystem, SystemAddress: journaltest.DefaultSystemAddress + 1, Politics: politics,
		}.Line(),
	)
	return storedFolder{
		files:   map[string]string{journaltest.Name(at, 1): file},
		askedAt: at.Add(30 * time.Minute),
	}
}

// TestPowerplayFoldersNameMadeUpPowers checks that the Powers the two
// Powerplay folders name are journaltest's made-up ones, which do not exist
// in the game.
func TestPowerplayFoldersNameMadeUpPowers(t *testing.T) {
	if powerplayPower != journaltest.DefaultPower || powerplayRival != journaltest.OtherPower {
		t.Errorf("the folders name %q and %q, want journaltest's made-up %q and %q",
			powerplayPower, powerplayRival, journaltest.DefaultPower, journaltest.OtherPower)
	}
}

// buildCrimesFolder writes the folder of LS1: two files of game version
// crimesOldGameVersion, a build before update 4.5.0.0, whose crime and
// payment lines are of the old form. In the older file the commander logs
// in in crimesFirstSystem; crimesFirstFaction fines them 500, and
// crimesSecondFaction puts two bounties on them, of 1,000 and 2,000. They
// jump to crimesSecondSystem, where crimesSecondFaction puts a bounty of
// 4,000 on them and crimesThirdFaction two more. They pay the bounties of
// crimesThirdFaction by its name, and pay fines to crimesFourthFaction,
// which fined nothing, on a line whose AllFines is false. The game is
// closed. In the newer file the commander logs in, and nothing else
// happens, so every row is found only by the walk into the older file.
// Every amount is made up; the systems and factions are well-known public
// ones.
func buildCrimesFolder() storedFolder {
	older := time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC)
	const secondAddress = journaltest.DefaultSystemAddress + 1

	olderFile := lines(
		journaltest.Fileheader{At: older, GameVersion: crimesOldGameVersion}.Line(),
		journaltest.Commander{At: older.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{At: older.Add(5 * time.Second)}.Line(),
		journaltest.Location{At: older.Add(10 * time.Second), StarSystem: crimesFirstSystem, Body: crimesFirstSystem, BodyType: "Star"}.Line(),
		journaltest.Missions{At: older.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{At: older.Add(16 * time.Second)}.Line(),
		journaltest.CommitCrime{At: older.Add(5 * time.Minute), Faction: crimesFirstFaction, Fine: 500}.Line(),
		journaltest.CommitCrime{At: older.Add(8 * time.Minute), Faction: crimesSecondFaction, Bounty: 1000}.Line(),
		journaltest.CommitCrime{At: older.Add(10 * time.Minute), Faction: crimesSecondFaction, Bounty: 2000}.Line(),
		journaltest.FSDJump{
			At: older.Add(15 * time.Minute), StarSystem: crimesSecondSystem, SystemAddress: secondAddress, Body: crimesSecondSystem,
		}.Line(),
		journaltest.CommitCrime{At: older.Add(20 * time.Minute), Faction: crimesSecondFaction, Bounty: 4000}.Line(),
		journaltest.CommitCrime{At: older.Add(22 * time.Minute), Faction: crimesThirdFaction, Bounty: 1500}.Line(),
		journaltest.CommitCrime{At: older.Add(24 * time.Minute), Faction: crimesThirdFaction, Bounty: 2500}.Line(),
		journaltest.PayBounties{At: older.Add(30 * time.Minute), Amount: 4000, AllFines: false, Faction: crimesThirdFaction}.Line(),
		journaltest.PayFines{At: older.Add(35 * time.Minute), Amount: 250, AllFines: false, Faction: crimesFourthFaction}.Line(),
		journaltest.Shutdown{At: older.Add(40 * time.Minute)}.Line(),
	)
	newerFile := lines(
		journaltest.Fileheader{At: newer, GameVersion: crimesOldGameVersion}.Line(),
		journaltest.Commander{At: newer.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{At: newer.Add(5 * time.Second)}.Line(),
		journaltest.Location{
			At: newer.Add(10 * time.Second), StarSystem: crimesSecondSystem, SystemAddress: secondAddress, Body: crimesSecondSystem, BodyType: "Star",
		}.Line(),
		journaltest.Missions{At: newer.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{At: newer.Add(16 * time.Second)}.Line(),
	)
	return storedFolder{
		files: map[string]string{
			journaltest.Name(older, 1): olderFile,
			journaltest.Name(newer, 1): newerFile,
		},
		askedAt: newer.Add(30 * time.Minute),
	}
}

// buildCrimesNewFormFolder writes the folder of LS2: one file of game
// version crimesNewGameVersion, update 4.5.0.0, whose crime lines are of the
// new form, a Jurisdictions list, with the keys the community's journal
// schemas (jixxed/ed-journal-schemas, commit 128c100, 2026-12-11) give them.
// The commander logs in in crimesFirstSystem. A CommitCrime lists
// crimesSyndicate, a faction, with a Fine of 0, a Bounty of 1,000 and
// Confirmed false, and crimesPower, a Power, with a Fine of 0, a Bounty of
// 500 and Confirmed false; a CrimeConfirm lists crimesSyndicate with a
// ConfirmedBounty of 1,000 and a ConfirmedFine of 0. The commander jumps to
// crimesSecondSystem. A CommitCrime lists crimesCartel, a faction, with a
// Fine of 300, a Bounty of 0 and Confirmed true; a CrimeBountyPayoff lists
// crimesSyndicate with a Bounty of 1,000 and a Fine of 0. Every value is
// made up and shows no rule of the game: no such line had been seen in a
// real journal when this folder was written.
func buildCrimesNewFormFolder() storedFolder {
	at := time.Date(2026, 12, 10, 20, 0, 0, 0, time.UTC)
	file := lines(
		journaltest.Fileheader{At: at, GameVersion: crimesNewGameVersion}.Line(),
		journaltest.Commander{At: at.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{At: at.Add(5 * time.Second)}.Line(),
		journaltest.Location{At: at.Add(10 * time.Second), StarSystem: crimesFirstSystem, Body: crimesFirstSystem, BodyType: "Star"}.Line(),
		journaltest.Missions{At: at.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{At: at.Add(16 * time.Second)}.Line(),
		journaltest.CommitCrime{At: at.Add(5 * time.Minute), Jurisdictions: []journaltest.Jurisdiction{
			{Type: "Faction", Name: crimesSyndicate, Fine: 0, Bounty: 1000, Confirmed: false, Hostile: false},
			{Type: "Power", Name: crimesPower, Fine: 0, Bounty: 500, Confirmed: false, Hostile: false},
		}}.Line(),
		journaltest.CrimeConfirm{At: at.Add(8 * time.Minute), Jurisdictions: []journaltest.Jurisdiction{
			{Type: "Faction", Name: crimesSyndicate, ConfirmedBounty: 1000, ConfirmedFine: 0},
		}}.Line(),
		journaltest.FSDJump{
			At: at.Add(15 * time.Minute), StarSystem: crimesSecondSystem, SystemAddress: journaltest.DefaultSystemAddress + 1, Body: crimesSecondSystem,
		}.Line(),
		journaltest.CommitCrime{At: at.Add(20 * time.Minute), Jurisdictions: []journaltest.Jurisdiction{
			{Type: "Faction", Name: crimesCartel, ID: journaltest.DefaultFactionID + 1, Fine: 300, Bounty: 0, Confirmed: true, Hostile: false},
		}}.Line(),
		journaltest.CrimeBountyPayoff{At: at.Add(30 * time.Minute), Jurisdictions: []journaltest.Jurisdiction{
			{Type: "Faction", Name: crimesSyndicate, CrimeTier: 1, Bounty: 1000, Fine: 0},
		}}.Line(),
	)
	return storedFolder{
		files:   map[string]string{journaltest.Name(at, 1): file},
		askedAt: at.Add(time.Hour),
	}
}

// TestCrimesFolderNamesAMadeUpPower checks that the Power the folder
// crimes_new_form names, which LS2's check writes out, is journaltest's
// made-up one, which does not exist in the game.
func TestCrimesFolderNamesAMadeUpPower(t *testing.T) {
	if crimesPower != journaltest.DefaultPower {
		t.Errorf("the folder names the Power %q, want journaltest's made-up %q", crimesPower, journaltest.DefaultPower)
	}
}

// buildMarketTradesFolder writes the folder of TL1 to TL3: two files, asked
// one hour after the start of the newer. The market ids M1 to M5 are
// journaltest's DefaultMarketID and it plus 1 to 4, and each system has an
// address of its own; every place line gives its system's security and its
// text, and every docking line its station's government, a symbol of the
// game with its text, assigned by hand.
//
// The older file, of game version tradesOldGameVersion, starts on
// 2026-12-08 at 18:00 UTC: a login docked at tradesSolStation in tradesSol,
// market M1; at +5 minutes 10 gold bought at 9,000, at +6 minutes 4 battle
// weapons at 7,000; undocked; a jump to tradesLave; docked at
// tradesLaveStation, market M2, whose government the build writes as
// Anarchy; at +22 minutes the 10 gold sold at 10,000, having cost 9,000; at
// +23 minutes the 4 battle weapons sold at 9,000, having cost 7,000, marked
// illegal and black market; then the game is closed.
//
// The newer file, of game version tradesNewGameVersion, starts on
// 2026-12-10 at 18:00 UTC: a login docked at tradesShinrartaStation in
// tradesShinrarta, market M3, with no Docked line, whose government, of the
// same symbol, the build writes as Criminal; at +5 minutes 3 personal weapons
// sold at 4,000, of an average price paid of 0, marked stolen and nothing
// else; at +6 minutes 8 narcotics bought at 2,000; undocked; a jump to
// tradesCentauri; docked at tradesCentauriStation, market M4; at +22 minutes 4
// narcotics sold at 5,000 on a line that names no commodity, at +24 minutes 4
// more at 4,500, each having cost 2,000 and marked illegal and black market;
// and at +26 minutes 2 gold sold at 9,500, having cost 9,000, at market M5,
// which is not the station held. Every count and price is made up.
func buildMarketTradesFolder() storedFolder {
	older := time.Date(2026, 12, 8, 18, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC)
	const (
		m1 = journaltest.DefaultMarketID + iota
		m2
		m3
		m4
		m5
	)
	const (
		solAddress       = journaltest.DefaultSystemAddress
		centauriAddress  = journaltest.DefaultSystemAddress + 1
		laveAddress      = journaltest.DefaultSystemAddress + 2
		shinrartaAddress = journaltest.DefaultSystemAddress + 3
		anarchy          = "$government_Anarchy;"
	)
	security := func(symbol, text string) journaltest.Politics {
		return journaltest.Politics{Security: symbol, SecurityLocalised: text}
	}
	// login returns the lines of a login at base, docked at station in
	// system, with the government and security given.
	login := func(base time.Time, version, system string, address uint64, station string, market uint64,
		government, governmentText string, place journaltest.Politics) []string {
		return []string{
			journaltest.Fileheader{At: base, GameVersion: version}.Line(),
			journaltest.Commander{At: base.Add(5 * time.Second)}.Line(),
			journaltest.LoadGame{At: base.Add(5 * time.Second)}.Line(),
			journaltest.Location{
				At: base.Add(10 * time.Second), StarSystem: system, SystemAddress: address, Body: station, BodyType: "Station",
				Docked: true, StationName: station, MarketID: market,
				StationGovernment: government, StationGovernmentLocalised: governmentText, Politics: place,
			}.Line(),
			journaltest.Missions{At: base.Add(15 * time.Second)}.Line(),
			journaltest.Loadout{At: base.Add(16 * time.Second)}.Line(),
		}
	}
	// travel returns the lines of undocking from station at market, a jump
	// to system and docking at its station, at base plus 10, 15 and 20
	// minutes.
	travel := func(base time.Time, from string, fromMarket uint64, system string, address uint64, place journaltest.Politics,
		station string, market uint64, government, governmentText string) []string {
		return []string{
			journaltest.Undocked{At: base.Add(10 * time.Minute), StationName: from, MarketID: fromMarket}.Line(),
			journaltest.FSDJump{At: base.Add(15 * time.Minute), StarSystem: system, SystemAddress: address, Politics: place}.Line(),
			journaltest.Docked{
				At: base.Add(20 * time.Minute), StationName: station, StarSystem: system, SystemAddress: address, MarketID: market,
				StationGovernment: government, StationGovernmentLocalised: governmentText,
			}.Line(),
		}
	}

	olderFile := login(older, tradesOldGameVersion, tradesSol, solAddress, tradesSolStation, m1,
		"$government_Democracy;", tradesSolGovernment, security("$SYSTEM_SECURITY_high;", tradesSolSecurity))
	olderFile = append(olderFile,
		journaltest.MarketBuy{At: older.Add(5 * time.Minute), MarketID: m1, Type: tradesGold, TypeLocalised: tradesGoldName,
			Count: 10, BuyPrice: 9000, TotalCost: 90000}.Line(),
		journaltest.MarketBuy{At: older.Add(6 * time.Minute), MarketID: m1, Type: tradesBattleWeapons, TypeLocalised: tradesBattleWeaponsName,
			Count: 4, BuyPrice: 7000, TotalCost: 28000}.Line(),
	)
	olderFile = append(olderFile, travel(older, tradesSolStation, m1, tradesLave, laveAddress,
		security("$SYSTEM_SECURITY_low;", tradesLaveSecurity), tradesLaveStation, m2, anarchy, tradesLaveGovernment)...)
	olderFile = append(olderFile,
		journaltest.MarketSell{At: older.Add(22 * time.Minute), MarketID: m2, Type: tradesGold, TypeLocalised: tradesGoldName,
			Count: 10, SellPrice: 10000, TotalSale: 100000, AvgPricePaid: 9000}.Line(),
		journaltest.MarketSell{At: older.Add(23 * time.Minute), MarketID: m2, Type: tradesBattleWeapons, TypeLocalised: tradesBattleWeaponsName,
			Count: 4, SellPrice: 9000, TotalSale: 36000, AvgPricePaid: 7000, IllegalGoods: true, BlackMarket: true}.Line(),
		journaltest.Shutdown{At: older.Add(30 * time.Minute)}.Line(),
	)

	newerFile := login(newer, tradesNewGameVersion, tradesShinrarta, shinrartaAddress, tradesShinrartaStation, m3,
		anarchy, tradesShinrartaGovernment, security("$GALAXY_MAP_SECURITY_medium_criminal;", tradesShinrartaSecurity))
	newerFile = append(newerFile,
		journaltest.MarketSell{At: newer.Add(5 * time.Minute), MarketID: m3, Type: tradesPersonalWeapons, TypeLocalised: tradesPersonalWeaponsName,
			Count: 3, SellPrice: 4000, TotalSale: 12000, AvgPricePaid: 0, StolenGoods: true}.Line(),
		journaltest.MarketBuy{At: newer.Add(6 * time.Minute), MarketID: m3, Type: tradesNarcotics, TypeLocalised: tradesNarcoticsName,
			Count: 8, BuyPrice: 2000, TotalCost: 16000}.Line(),
	)
	newerFile = append(newerFile, travel(newer, tradesShinrartaStation, m3, tradesCentauri, centauriAddress,
		security("$SYSTEM_SECURITY_medium;", tradesCentauriSecurity), tradesCentauriStation, m4, "$government_Corporate;", tradesCentauriGovernment)...)
	newerFile = append(newerFile,
		journaltest.MarketSell{At: newer.Add(22 * time.Minute), MarketID: m4, Type: tradesNarcotics,
			Count: 4, SellPrice: 5000, TotalSale: 20000, AvgPricePaid: 2000, IllegalGoods: true, BlackMarket: true}.Line(),
		journaltest.MarketSell{At: newer.Add(24 * time.Minute), MarketID: m4, Type: tradesNarcotics, TypeLocalised: tradesNarcoticsName,
			Count: 4, SellPrice: 4500, TotalSale: 18000, AvgPricePaid: 2000, IllegalGoods: true, BlackMarket: true}.Line(),
		journaltest.MarketSell{At: newer.Add(26 * time.Minute), MarketID: m5, Type: tradesGold, TypeLocalised: tradesGoldName,
			Count: 2, SellPrice: 9500, TotalSale: 19000, AvgPricePaid: 9000}.Line(),
	)
	return storedFolder{
		files: map[string]string{
			journaltest.Name(older, 1): lines(olderFile...),
			journaltest.Name(newer, 1): lines(newerFile...),
		},
		askedAt: newer.Add(time.Hour),
	}
}

// buildSignalsFolder writes the folder of SG1 and SG2, asked at a time T.
// In the older file a commander logs in in Alpha Centauri, with a list of
// that system's signals before its Location. In the newest file the same
// commander logs in more than an hour before T, with a list of Sol's
// signals, a station and a carrier among them, before its Location in Sol;
// the game writes a signal source in Sol; then, an hour before T and in one
// second, the list of Lave's signals and the FSDJump into Lave, which the
// list comes before. Lave's list holds signalsStation, an installation, a
// nav beacon, two extraction sites of one name, two conflict zones of one
// name with two indices, one Power conflict zone, two fleet carriers and one
// squadron carrier. Forty minutes before T the game writes the list again,
// with a third fleet carrier and a third conflict zone of the same name;
// thirty minutes before T, one line of a fleet carrier alone. Three signal
// sources are written in Lave: one of a faction whose time ran out forty
// minutes before T; one of a faction with a state, whose text is a
// sentence, that expires thirty minutes after T; and one of a Power with an
// opposing Power that expires twenty-five minutes after T. No expiry lies
// within twenty minutes of T, so a test on the real clock sees the same
// rows expired. Every carrier is named by journaltest's made-up names;
// every faction, Power and figure is made up.
func buildSignalsFolder() storedFolder {
	older := time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)
	newest := time.Date(2026, 12, 8, 18, 0, 0, 0, time.UTC)
	jump := newest.Add(90 * time.Minute)
	askedAt := jump.Add(time.Hour)
	const (
		alphaCentauri = journaltest.DefaultSystemAddress + 1
		lave          = journaltest.DefaultSystemAddress + 2
		sol           = journaltest.DefaultSystemAddress
	)

	// signal returns the line of a signal of a system, with no name text.
	signal := func(at time.Time, address uint64, kind, name string) string {
		return journaltest.FSSSignalDiscovered{At: at, SystemAddress: address, SignalType: kind, SignalName: name}.Line()
	}
	// named returns the line of a signal whose name is a symbol, with the
	// game's English text for it.
	named := func(at time.Time, address uint64, kind, symbol, text string) string {
		return journaltest.FSSSignalDiscovered{
			At: at, SystemAddress: address, SignalType: kind, SignalName: symbol, SignalNameLocalised: text,
		}.Line()
	}
	// station returns the line of a station or a carrier, which the game
	// marks as one.
	station := func(at time.Time, address uint64, kind, name string) string {
		return journaltest.FSSSignalDiscovered{At: at, SystemAddress: address, SignalType: kind, SignalName: name, IsStation: true}.Line()
	}
	conflictZone := func(at time.Time, index int) string {
		return named(at, lave, "Combat", "$Warzone_PointRace_Low:#index="+strconv.Itoa(index)+";", signalsConflictZone)
	}
	// laveList returns Lave's list, written at at.
	laveList := func(at time.Time) []string {
		return []string{
			station(at, lave, "StationCoriolis", signalsStation),
			signal(at, lave, "Installation", signalsInstallation),
			named(at, lave, "NavBeacon", "$MULTIPLAYER_SCENARIO42_TITLE;", signalsNavBeacon),
			named(at, lave, "ResourceExtraction", "$MULTIPLAYER_SCENARIO78_TITLE;", signalsExtractionSite),
			named(at, lave, "ResourceExtraction", "$MULTIPLAYER_SCENARIO78_TITLE;", signalsExtractionSite),
			conflictZone(at, 1),
			conflictZone(at, 2),
			named(at, lave, "Combat", "$Warzone_Powerplay_Med:#index=1;", signalsPowerConflictZone),
			station(at, lave, journaltest.FleetCarrierSignal, journaltest.MadeUpFleetCarrier),
			station(at, lave, journaltest.FleetCarrierSignal, journaltest.OtherMadeUpFleetCarrier),
			station(at, lave, journaltest.SquadronCarrierSignal, journaltest.MadeUpSquadronCarrier),
		}
	}
	// source returns the line of a signal source of Lave, written at at with
	// left seconds left.
	source := func(at time.Time, left float64, s journaltest.FSSSignalDiscovered) string {
		s.At, s.SystemAddress, s.SignalType, s.TimeRemaining = at, lave, signalSourceType, left
		s.SignalName, s.SignalNameLocalised = "$USS;", signalsSignalSource
		return s.Line()
	}

	olderFile := lines(
		journaltest.Fileheader{At: older}.Line(),
		journaltest.Commander{At: older.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{At: older.Add(5 * time.Second)}.Line(),
		station(older.Add(10*time.Second), alphaCentauri, "Outpost", signalsAlphaCentauriOutpost),
		named(older.Add(10*time.Second), alphaCentauri, "NavBeacon", "$MULTIPLAYER_SCENARIO42_TITLE;", signalsNavBeacon),
		journaltest.Location{
			At: older.Add(10 * time.Second), StarSystem: "Alpha Centauri", SystemAddress: alphaCentauri, Body: "Alpha Centauri", BodyType: "Star",
		}.Line(),
		journaltest.Missions{At: older.Add(15 * time.Second)}.Line(),
		journaltest.Shutdown{At: older.Add(30 * time.Minute)}.Line(),
	)

	placed := newest.Add(10 * time.Second)
	newestLines := []string{
		journaltest.Fileheader{At: newest}.Line(),
		journaltest.Commander{At: newest.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{At: newest.Add(5 * time.Second)}.Line(),
		station(placed, sol, "StationONeilOrbis", signalsSolStation),
		station(placed, sol, journaltest.FleetCarrierSignal, journaltest.ThirdMadeUpFleetCarrier),
		journaltest.Location{At: placed, StarSystem: "Sol", SystemAddress: sol, Body: "Sol", BodyType: "Star"}.Line(),
		journaltest.Missions{At: newest.Add(15 * time.Second)}.Line(),
		journaltest.FSSSignalDiscovered{
			At: newest.Add(20 * time.Minute), SystemAddress: sol, SignalType: signalSourceType,
			SignalName: "$USS;", SignalNameLocalised: signalsSignalSource,
			USSType: "$USS_Type_Salvage;", USSTypeLocalised: "Degraded emissions", ThreatLevel: 0, TimeRemaining: 1800.0,
		}.Line(),
	}
	newestLines = append(newestLines, laveList(jump)...)
	newestLines = append(newestLines,
		journaltest.FSDJump{At: jump, StarSystem: signalsSystem, SystemAddress: lave}.Line(),
		// The faction's signal source whose time runs out forty minutes
		// before T.
		source(jump.Add(5*time.Minute), 15*60, journaltest.FSSSignalDiscovered{
			USSType: "$USS_Type_Salvage;", USSTypeLocalised: "Degraded emissions", ThreatLevel: 0,
			SpawningFaction: signalsSpawningFaction, SpawningState: "$FactionState_None;", SpawningStateLocalised: "None",
		}),
		// The faction's signal source with a state, which expires thirty
		// minutes after T.
		source(jump.Add(10*time.Minute), 80*60, journaltest.FSSSignalDiscovered{
			USSType: "$USS_Type_ValuableSalvage;", USSTypeLocalised: "High grade emissions", ThreatLevel: 2,
			SpawningFaction: signalsSpawningFaction, SpawningState: "$FactionState_Boom_desc;", SpawningStateLocalised: signalsSpawningState,
		}),
		// The Power's signal source, which expires twenty-five minutes after
		// T.
		source(jump.Add(15*time.Minute), 70*60, journaltest.FSSSignalDiscovered{
			USSType: "$USS_Type_Salvage;", USSTypeLocalised: "Degraded emissions", ThreatLevel: 3,
			SpawningPower: powerplayPower, OpposingPower: powerplayRival,
		}),
	)
	again := askedAt.Add(-40 * time.Minute)
	newestLines = append(newestLines, laveList(again)...)
	newestLines = append(newestLines,
		station(again, lave, journaltest.FleetCarrierSignal, journaltest.ThirdMadeUpFleetCarrier),
		conflictZone(again, 3),
		station(askedAt.Add(-30*time.Minute), lave, journaltest.FleetCarrierSignal, journaltest.MadeUpFleetCarrier),
	)

	return storedFolder{
		files: map[string]string{
			journaltest.Name(older, 1):  olderFile,
			journaltest.Name(newest, 1): lines(newestLines...),
		},
		askedAt: askedAt,
	}
}

// TestSignalsFolderNamesMadeUpCarriers checks that the carriers the stored
// folder signals names are journaltest's made-up ones, which no player
// owns: the names its checks look for are those, and every carrier's line of
// the folder gives one of them.
func TestSignalsFolderNamesMadeUpCarriers(t *testing.T) {
	madeUp := journaltest.MadeUpCarrierNames()
	if !slices.Equal(signalsCarriers, madeUp) {
		t.Errorf("the checks look for the carriers %q, want journaltest's made-up %q", signalsCarriers, madeUp)
	}
	jf, err := Journals(signalsFolder)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := fs.ReadDir(jf.Files, ".")
	if err != nil {
		t.Fatal(err)
	}
	carriers := 0
	for _, e := range entries {
		data, err := fs.ReadFile(jf.Files, e.Name())
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(data), "\n") {
			var l struct {
				Event      string `json:"event"`
				SignalName string
				SignalType string
			}
			if json.Unmarshal([]byte(line), &l) != nil || l.Event != "FSSSignalDiscovered" {
				continue
			}
			if l.SignalType != journaltest.FleetCarrierSignal && l.SignalType != journaltest.SquadronCarrierSignal {
				continue
			}
			carriers++
			if !slices.Contains(madeUp, l.SignalName) {
				t.Errorf("%s names a carrier %q, which is not one of journaltest's made-up names", e.Name(), l.SignalName)
			}
		}
	}
	if carriers == 0 {
		t.Error("the folder holds no carrier's line")
	}
}

// buildMarketFileFolder writes the folder of CM1 and CM2. The commander
// logs in docked at Abraham Lincoln, an Orbis in Sol, of the market id
// journaltest.DefaultMarketID, and a minute later the game writes Market.json
// of that station with eight items, by id: the gold and the silver in stock,
// the bauxite traded by nobody, the tobacco wanted and marked illegal
// elsewhere, the narcotics traded by nobody and marked illegal elsewhere, the
// tritium and the water wanted, and the Lavian Brandy, a rare good, traded by
// nobody. Each item has its display name and its category's display text.
// The codes and categories are the game's own; every id and figure is made
// up.
func buildMarketFileFolder() storedFolder {
	at := time.Date(2026, 12, 12, 19, 0, 0, 0, time.UTC)
	opened := at.Add(time.Minute)
	type figures struct{ buy, sell, mean, stock, demand, stockBracket, demandBracket int }
	type flags struct{ producer, consumer, rare, illegalElsewhere bool }
	item := func(id uint64, code, name, category, categoryText string, f figures, g flags) journaltest.MarketItem {
		return journaltest.MarketItem{
			ID: id, Name: code, NameLocalised: name, Category: category, CategoryLocalised: categoryText,
			BuyPrice: f.buy, SellPrice: f.sell, MeanPrice: f.mean, Stock: f.stock, Demand: f.demand,
			StockBracket: f.stockBracket, DemandBracket: f.demandBracket,
			Producer: g.producer, Consumer: g.consumer, Rare: g.rare, IllegalElsewhere: g.illegalElsewhere,
		}
	}
	const (
		metals    = "$MARKET_category_metals;"
		minerals  = "$MARKET_category_minerals;"
		drugs     = "$MARKET_category_drugs;"
		chemicals = "$MARKET_category_chemicals;"
	)
	market := journaltest.Market{At: opened, Items: []journaltest.MarketItem{
		item(1001, "$gold_name;", "Gold", metals, "Metals", figures{9500, 9100, 9400, 1200, 1, 2, 0}, flags{true, false, false, false}),
		item(1002, "$silver_name;", "Silver", metals, "Metals", figures{4800, 4600, 4700, 300, 1, 1, 0}, flags{true, false, false, false}),
		item(1003, "$bauxite_name;", "Bauxite", minerals, "Minerals", figures{400, 380, 390, 0, 0, 0, 0}, flags{false, false, false, false}),
		item(1004, "$tobacco_name;", "Tobacco", drugs, "Legal Drugs", figures{0, 5300, 5000, 0, 2400, 0, 3}, flags{false, true, false, true}),
		item(1005, "$basicnarcotics_name;", "Narcotics", drugs, "Legal Drugs", figures{9800, 9600, 9700, 0, 0, 0, 0}, flags{false, false, false, true}),
		item(1006, "$tritium_name;", "Tritium", chemicals, "Chemicals", figures{0, 51000, 49000, 0, 800, 0, 2}, flags{false, true, false, false}),
		item(1007, "$water_name;", "Water", chemicals, "Chemicals", figures{0, 300, 260, 0, 15000, 0, 3}, flags{false, true, false, false}),
		item(1008, "$lavianbrandy_name;", "Lavian Brandy", drugs, "Legal Drugs", figures{11000, 10500, 10800, 0, 0, 0, 0}, flags{false, false, true, false}),
	}}
	return storedFolder{
		files: map[string]string{
			journaltest.Name(at, 1): lines(
				journaltest.Fileheader{At: at}.Line(),
				journaltest.Commander{At: at.Add(5 * time.Second)}.Line(),
				journaltest.LoadGame{At: at.Add(5 * time.Second)}.Line(),
				journaltest.Location{
					At: at.Add(10 * time.Second), Docked: true,
					StarSystem: marketFileSystem, StationName: marketFileStation, StationType: marketFileStationType,
					MarketID: journaltest.DefaultMarketID,
				}.Line(),
				journaltest.Missions{At: at.Add(15 * time.Second)}.Line(),
			),
			journaltest.MarketFile: stored(market.Content()),
		},
		askedAt: opened.Add(time.Minute),
	}
}

// organism is a genus, a species and a variant as an exobiology line writes
// them: each symbol, in the game's form, with its display text.
type organism struct {
	genus, genusText, species, speciesText, variant, variantText string
}

// The genera of the folder exobiology, each by the game's symbol with the
// genus table's name as its display text, and the made-up genus by a symbol
// of the game's form and its own text.
var (
	exoBacteriumGenus  = journaltest.SAAGenus{Genus: "$Codex_Ent_Bacterial_Genus_Name;", GenusLocalised: exoBacterium}
	exoFungoidaGenus   = journaltest.SAAGenus{Genus: "$Codex_Ent_Fungoids_Genus_Name;", GenusLocalised: exoFungoida}
	exoOsseusGenus     = journaltest.SAAGenus{Genus: "$Codex_Ent_Osseus_Genus_Name;", GenusLocalised: exoOsseus}
	exoStratumGenus    = journaltest.SAAGenus{Genus: "$Codex_Ent_Stratum_Genus_Name;", GenusLocalised: exoStratum}
	exoTussockGenus    = journaltest.SAAGenus{Genus: "$Codex_Ent_Tussocks_Genus_Name;", GenusLocalised: exoTussock}
	exoConchaGenus     = journaltest.SAAGenus{Genus: "$Codex_Ent_Conchas_Genus_Name;", GenusLocalised: exoConcha}
	exoFonticuluaGenus = journaltest.SAAGenus{Genus: "$Codex_Ent_Fonticulus_Genus_Name;", GenusLocalised: exoFonticulua}
	exoExamplaGenus    = journaltest.SAAGenus{Genus: "$Codex_Ent_Exampla_Genus_Name;", GenusLocalised: exoExampla}
)

// exoOrganism returns the organism of a genus of the folder exobiology: the
// species' symbol and English name, and a made-up variant of the game's
// form, the species' name with " - Grey".
func exoOrganism(genus journaltest.SAAGenus, species, name string) organism {
	variant := strings.Replace(species, "_Name;", "_X_Name;", 1)
	return organism{genus.Genus, genus.GenusLocalised, species, name, variant, name + " - Grey"}
}

// The species of the folder exobiology: the game's own symbols and English
// names, and one made-up species of the made-up genus.
var (
	exoAurasusOrganism    = exoOrganism(exoBacteriumGenus, "$Codex_Ent_Bacterial_01_Name;", exoAurasus)
	exoSetisisOrganism    = exoOrganism(exoFungoidaGenus, "$Codex_Ent_Fungoids_01_Name;", exoSetisis)
	exoFractusOrganism    = exoOrganism(exoOsseusGenus, "$Codex_Ent_Osseus_01_Name;", exoFractus)
	exoPennataOrganism    = exoOrganism(exoTussockGenus, "$Codex_Ent_Tussocks_01_Name;", exoPennata)
	exoBiconcavisOrganism = exoOrganism(exoConchaGenus, "$Codex_Ent_Conchas_04_Name;", exoBiconcavis)
	exoTectonicasOrganism = exoOrganism(exoStratumGenus, "$Codex_Ent_Stratum_07_Name;", exoTectonicas)
	exoPrimaOrganism      = exoOrganism(exoExamplaGenus, "$Codex_Ent_Exampla_01_Name;", exoPrima)
)

// sampled returns the ScanOrganic lines of an organism on a body, one for
// each scan type, the first at at and each after it at the offset given
// from at: Log, then Sample, Sample and Analyse, as many as offsets holds
// after the first.
func sampled(at time.Time, address uint64, body int, o organism, offsets ...time.Duration) []string {
	kinds := []string{"Log", "Sample", "Sample", "Analyse"}
	var out []string
	for i, offset := range append([]time.Duration{0}, offsets...) {
		out = append(out, journaltest.ScanOrganic{
			At: at.Add(offset), ScanType: kinds[i],
			Genus: o.genus, GenusLocalised: o.genusText, Species: o.species, SpeciesLocalised: o.speciesText,
			Variant: o.variant, VariantLocalised: o.variantText, SystemAddress: address, Body: body,
		}.Line())
	}
	return out
}

// buildExobiologyFolder writes the folder of EX1 to EX5. Each body's lines
// are written together, and Titan is mapped after the sale, so that the
// bodies come out in one order whether a body is placed by its first line,
// its last line, or the last line or sale that touches it.
//
// In the older file the commander logs in in Sol, not docked; approaches
// Europa, maps it with Tussock and analyses Tussock Pennata there; dies and
// is placed in Sol again; maps Ganymede, which has signals but no genera,
// and Callisto, with Bacterium and Fonticulua; approaches Mars and maps it
// with Bacterium, Fungoida, Osseus and Stratum; analyses Bacterium Aurasus
// there, takes two samples of Fungoida Setisis, and analyses Osseus Fractus,
// whose Log drops the Fungoida; and closes the game.
//
// In the newer file the commander logs in in Sol; analyses Bacterium
// Aurasus on Titan; docks at Abraham Lincoln and sells, in one line,
// Bacterium Aurasus with a bonus of 4 times its value and Tussock Pennata
// with none; undocks; maps Titan with Bacterium; jumps to Alpha Centauri;
// approaches A 1, maps it with Concha, Stratum and the made-up Exampla, and
// analyses Concha Biconcavis and the made-up Exampla Prima there; and
// approaches B 2 and takes three samples of Stratum Tectonicas.
func buildExobiologyFolder() storedFolder {
	older := time.Date(2026, 12, 8, 18, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC)
	const (
		sol      = journaltest.DefaultSystemAddress
		centauri = journaltest.DefaultSystemAddress + 1
		europa   = 11
		ganymede = 12
		callisto = 13
		mars     = 4
		titan    = 9
		a1       = 5
		b2       = 7
	)
	minutes := func(base time.Time, m int) time.Time { return base.Add(time.Duration(m) * time.Minute) }
	// samples are the offsets after a Log of the two Samples and the
	// Analyse of a species analysed, a minute apart and the Analyse 5
	// seconds after the third sample.
	samples := []time.Duration{time.Minute, 2 * time.Minute, 2*time.Minute + 5*time.Second}
	login := func(base time.Time) []string {
		return []string{
			journaltest.Fileheader{At: base}.Line(),
			journaltest.Commander{At: base.Add(5 * time.Second)}.Line(),
			journaltest.LoadGame{At: base.Add(5 * time.Second)}.Line(),
			journaltest.Location{At: base.Add(10 * time.Second), StarSystem: exoSol, SystemAddress: sol, Body: exoSol, BodyType: "Star"}.Line(),
			journaltest.Missions{At: base.Add(15 * time.Second)}.Line(),
		}
	}
	biological := func(count int) []journaltest.SAASignal { return []journaltest.SAASignal{{Count: count}} }
	mapping := func(at time.Time, address uint64, body int, name string, count int, genera ...journaltest.SAAGenus) string {
		return journaltest.SAASignalsFound{
			At: at, SystemAddress: address, BodyID: body, BodyName: name, Signals: biological(count), Genuses: genera,
		}.Line()
	}
	approach := func(at time.Time, system string, address uint64, name string, body int) string {
		return journaltest.ApproachBody{At: at, StarSystem: system, SystemAddress: address, Body: name, BodyID: body}.Line()
	}

	olderFile := login(older)
	olderFile = append(olderFile,
		approach(minutes(older, 2), exoSol, sol, exoEuropa, europa),
		mapping(minutes(older, 3), sol, europa, exoEuropa, 1, exoTussockGenus),
	)
	olderFile = append(olderFile, sampled(minutes(older, 5), sol, europa, exoPennataOrganism,
		time.Minute, 2*time.Minute, 2*time.Minute+10*time.Second)...)
	olderFile = append(olderFile,
		journaltest.Died{At: minutes(older, 10)}.Line(),
		journaltest.Location{At: minutes(older, 11), StarSystem: exoSol, SystemAddress: sol, Body: exoSol, BodyType: "Star"}.Line(),
		journaltest.SAASignalsFound{
			At: minutes(older, 15), SystemAddress: sol, BodyID: ganymede, BodyName: exoGanymede,
			Signals: []journaltest.SAASignal{{Type: "$SAA_SignalType_Geological;", TypeLocalised: "Geological", Count: 2}},
			Genuses: []journaltest.SAAGenus{},
		}.Line(),
		mapping(minutes(older, 16), sol, callisto, exoCallisto, 2, exoBacteriumGenus, exoFonticuluaGenus),
		approach(minutes(older, 20), exoSol, sol, exoMars, mars),
		mapping(minutes(older, 21), sol, mars, exoMars, 4, exoBacteriumGenus, exoFungoidaGenus, exoOsseusGenus, exoStratumGenus),
	)
	olderFile = append(olderFile, sampled(minutes(older, 22), sol, mars, exoAurasusOrganism, samples...)...)
	olderFile = append(olderFile, sampled(minutes(older, 26), sol, mars, exoSetisisOrganism, time.Minute)...)
	olderFile = append(olderFile, sampled(minutes(older, 29), sol, mars, exoFractusOrganism, samples...)...)
	olderFile = append(olderFile, journaltest.Shutdown{At: minutes(older, 40)}.Line())

	item := func(o organism, value, bonus int) journaltest.OrganicItem {
		return journaltest.OrganicItem{
			Genus: o.genus, GenusLocalised: o.genusText, Species: o.species, SpeciesLocalised: o.speciesText,
			Variant: o.variant, VariantLocalised: o.variantText, Value: value, Bonus: bonus,
		}
	}
	newerFile := login(newer)
	newerFile = append(newerFile, approach(minutes(newer, 2), exoSol, sol, exoTitan, titan))
	newerFile = append(newerFile, sampled(minutes(newer, 3), sol, titan, exoAurasusOrganism, samples...)...)
	newerFile = append(newerFile,
		journaltest.Docked{
			At: minutes(newer, 10), StationName: journaltest.DefaultStation, StarSystem: exoSol, SystemAddress: sol, MarketID: journaltest.DefaultMarketID,
		}.Line(),
		journaltest.SellOrganicData{At: minutes(newer, 12), Items: []journaltest.OrganicItem{
			item(exoAurasusOrganism, exoAurasusValue, exoAurasusBonus),
			item(exoPennataOrganism, exoPennataValue, 0),
		}}.Line(),
		journaltest.Undocked{At: minutes(newer, 15), StationName: journaltest.DefaultStation, MarketID: journaltest.DefaultMarketID}.Line(),
		mapping(minutes(newer, 17), sol, titan, exoTitan, 1, exoBacteriumGenus),
		journaltest.FSDJump{At: minutes(newer, 20), StarSystem: exoCentauri, SystemAddress: centauri}.Line(),
		approach(minutes(newer, 25), exoCentauri, centauri, exoA1, a1),
		mapping(minutes(newer, 26), centauri, a1, exoA1, 3, exoConchaGenus, exoStratumGenus, exoExamplaGenus),
	)
	newerFile = append(newerFile, sampled(minutes(newer, 27), centauri, a1, exoBiconcavisOrganism, samples...)...)
	newerFile = append(newerFile, sampled(minutes(newer, 31), centauri, a1, exoPrimaOrganism, samples...)...)
	newerFile = append(newerFile, approach(minutes(newer, 40), exoCentauri, centauri, exoB2, b2))
	newerFile = append(newerFile, sampled(minutes(newer, 41), centauri, b2, exoTectonicasOrganism, time.Minute, 2*time.Minute)...)

	return storedFolder{
		files: map[string]string{
			journaltest.Name(older, 1): lines(olderFile...),
			journaltest.Name(newer, 1): lines(newerFile...),
		},
		askedAt: newer.Add(time.Hour),
	}
}

// buildCareerFolder writes the folder of ST1 to ST3 and FR1 to FR4.
//
// In the older file the commander logs in in Alpha Centauri, whose line names
// no faction; the login writes statistics that no answer shows; and they jump
// to Sol, whose line gives the reputation with five factions, one of them the
// faction the newer file gives a newer figure for; and close the game. In the
// newer file they log in in Alpha Centauri, with other statistics, in another
// order than that of their names, and other factions. The factions are listed
// out of the order of their figures.
func buildCareerFolder() storedFolder {
	older := time.Date(2026, 12, 9, 19, 0, 0, 0, time.UTC)
	newer := careerLoggedInAt
	const centauri = journaltest.DefaultSystemAddress + 1

	faction := func(f careerFaction, influence float64) journaltest.Faction {
		return journaltest.Faction{Name: f.name, Influence: influence, MyReputation: f.reputation}
	}
	olderTraders := careerFaction{careerTraders.name, careerOlderTradersFigure, careerSol}

	olderFile := lines(
		journaltest.Fileheader{At: older}.Line(),
		journaltest.Commander{At: older.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{At: older.Add(5 * time.Second)}.Line(),
		journaltest.Statistics{At: older.Add(7 * time.Second)}.Line(),
		journaltest.Location{
			At: older.Add(10 * time.Second), StarSystem: careerCentauri, SystemAddress: centauri, Body: careerCentauri, BodyType: "Star",
		}.Line(),
		journaltest.Missions{At: older.Add(15 * time.Second)}.Line(),
		journaltest.FSDJump{At: careerJumpedAt, Politics: journaltest.Politics{Factions: []journaltest.Faction{
			faction(careerRangers, 0.1), faction(careerCorsairs, 0.05), faction(careerMiners, 0.2),
			faction(careerGaia, 0.4), faction(olderTraders, 0.25),
		}}}.Line(),
		journaltest.Shutdown{At: older.Add(40 * time.Minute)}.Line(),
	)

	newerFile := lines(
		journaltest.Fileheader{At: newer}.Line(),
		journaltest.Commander{At: newer.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{At: newer.Add(5 * time.Second)}.Line(),
		journaltest.Statistics{At: careerStatisticsAt, Sections: []journaltest.StatisticsSection{
			{Name: careerExploration, Figures: []journaltest.KeyValue{
				{Key: "Systems_Visited", Value: careerSystemsVisited}, {Key: "Greatest_Distance_From_Start", Value: careerDistance},
			}},
			{Name: careerMadeUpSection, Figures: []journaltest.KeyValue{{Key: "Example_Figure", Value: careerMadeUpFigure}}},
			{Name: careerBankAccount, Figures: []journaltest.KeyValue{
				{Key: "Current_Wealth", Value: careerWealth}, {Key: "MercCoins_Current", Value: careerMercCoins},
			}},
			{Name: careerCombat, Figures: []journaltest.KeyValue{
				{Key: "Bounties_Claimed", Value: careerBountiesClaimed}, {Key: "Bounty_Hunting_Profit", Value: careerBountyProfit},
			}},
		}}.Line(),
		journaltest.Location{
			At: careerPlacedAt, StarSystem: careerCentauri, SystemAddress: centauri, Body: careerCentauri, BodyType: "Star",
			Politics: journaltest.Politics{Factions: []journaltest.Faction{
				faction(careerDockWorkers, 0.2), faction(careerTraders, 0.3), faction(careerLeague, 0.5),
			}},
		}.Line(),
		journaltest.Missions{At: careerLastLineAt}.Line(),
	)

	return storedFolder{
		files: map[string]string{
			journaltest.Name(older, 1): olderFile,
			journaltest.Name(newer, 1): newerFile,
		},
		askedAt: newer.Add(time.Hour),
	}
}

// stored returns a side file's content as the repository stores it: each
// line ending in LF, where the game ends each in CR LF.
func stored(content string) string {
	return lines(strings.ReplaceAll(content, journaltest.CRLF, "\n"))
}

// lines joins lines as the repository stores a file: each ends in LF.
func lines(ls ...string) string {
	return strings.Join(ls, "\n") + "\n"
}

// storedPath is the folder on disk of the stored journal folder name,
// relative to this package.
func storedPath(name string) string {
	return filepath.Join(filepath.FromSlash(journalsDir), name)
}

// TestStoredJournalsMatchTheirBuilders checks that each stored journal
// folder holds exactly what its builder writes, the asked-at time included,
// and that every stored folder has a builder. With -update it rewrites each
// folder from its builder instead.
func TestStoredJournalsMatchTheirBuilders(t *testing.T) {
	for _, name := range slices.Sorted(maps.Keys(journalBuilders)) {
		t.Run(name, func(t *testing.T) {
			want := journalBuilders[name]()
			files := maps.Clone(want.files)
			files[askedAtFile] = want.askedAt.UTC().Format(time.RFC3339) + "\n"

			dir := storedPath(name)
			if *update {
				if err := os.RemoveAll(dir); err != nil {
					t.Fatal(err)
				}
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				for file, content := range files {
					if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				return
			}

			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatalf("reading the stored folder (rewrite it with -args -update): %v", err)
			}
			var got []string
			for _, e := range entries {
				got = append(got, e.Name())
			}
			if wantNames := slices.Sorted(maps.Keys(files)); !slices.Equal(got, wantNames) {
				t.Fatalf("the stored folder holds %v, its builder writes %v", got, wantNames)
			}
			for file, content := range files {
				data, err := os.ReadFile(filepath.Join(dir, file))
				if err != nil {
					t.Fatal(err)
				}
				// git may check a file out with CR LF on another set-up; the
				// stored form is LF.
				if stored := strings.ReplaceAll(string(data), "\r\n", "\n"); stored != content {
					t.Errorf("%s differs from what its builder writes (rewrite it with -args -update).\n got:\n%s\nwant:\n%s", file, stored, content)
				}
			}

			// Journals hands a test the same folder, without the asked-at file.
			jf, err := Journals(name)
			if err != nil {
				t.Fatalf("Journals: %v", err)
			}
			if !jf.AskedAt.Equal(want.askedAt) {
				t.Errorf("Journals gives the asked-at time %v, want %v", jf.AskedAt, want.askedAt)
			}
			handed, err := fs.ReadDir(jf.Files, ".")
			if err != nil {
				t.Fatal(err)
			}
			var handedNames []string
			for _, e := range handed {
				handedNames = append(handedNames, e.Name())
			}
			if wantNames := slices.Sorted(maps.Keys(want.files)); !slices.Equal(handedNames, wantNames) {
				t.Errorf("Journals hands over %v, want the game's files %v", handedNames, wantNames)
			}
			if _, err := fs.ReadFile(jf.Files, askedAtFile); err == nil {
				t.Errorf("Journals hands over %s, which is not a game file", askedAtFile)
			}
		})
	}

	// Every stored folder has a builder.
	entries, err := os.ReadDir(filepath.FromSlash(journalsDir))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if _, ok := journalBuilders[e.Name()]; !ok {
			t.Errorf("the stored folder %s has no builder", e.Name())
		}
	}
}

// TestJournalsOfAnUnknownName checks that Journals refuses a name that is
// not a stored folder, and any name that could reach outside the folders.
func TestJournalsOfAnUnknownName(t *testing.T) {
	for _, name := range []string{"", "no_such_folder", "../S1", "commander/..", ".", "a\\b"} {
		if _, err := Journals(name); err == nil {
			t.Errorf("Journals(%q) gave no error", name)
		}
	}
}
