package journal

import (
	"encoding/json"
	"maps"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"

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

// decodeRoll decodes an EngineerCraft line that must give the roll and the
// materials its ingredients spent, and returns the roll.
func decodeRoll(t *testing.T, line string) commander.ModuleEngineered {
	t.Helper()
	events, known, ok := decodeLine([]byte(line))
	if !known || !ok || len(events) != 2 {
		t.Fatalf("decodeLine: known=%v ok=%v events=%d, want true true 2, for %s", known, ok, len(events), line)
	}
	roll, isRoll := events[0].(commander.ModuleEngineered)
	if _, spent := events[1].(commander.MaterialsChanged); !isRoll || !spent {
		t.Fatalf("decodeLine: %T and %T, want the roll and the materials it spent", events[0], events[1])
	}
	return roll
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

	// The ship's figures, its rebuy cost of 0 and the one module the
	// default Loadout line writes.
	figures := func(e commander.ShipSeen) commander.ShipSeen {
		e.MaxJumpRange = commander.Some(journaltest.DefaultMaxJumpRange)
		e.UnladenMass = commander.Some(journaltest.DefaultUnladenMass)
		e.CargoCapacity = commander.Some(journaltest.DefaultCargoCapacity)
		e.FuelMain = commander.Some(journaltest.DefaultFuelMain)
		e.FuelReserve = commander.Some(journaltest.DefaultFuelReserve)
		e.Rebuy = commander.Some[int64](0)
		return e
	}
	stockPlant := commander.FittedModule{
		Slot: "PowerPlant", Item: "int_powerplant_size2_class1",
		On: yes, Priority: commander.Some(1),
	}
	wrapped := journaltest.Wrapped(journaltest.DefaultModuleItem)
	ship := commander.Some(commander.ShipID(journaltest.DefaultShipID))
	stored := commander.StoredEngineering{
		Blueprint: str("ShieldGenerator_Reinforced"), Level: commander.Some(3), Quality: commander.Some(0.25),
	}

	// The market and system of another station, where the fleet lines put a
	// ship or a module stored away from the player.
	const remoteMarket = journaltest.DefaultRemoteMarketID
	const remoteSystem = journaltest.DefaultRemoteSystem

	tested := map[string]bool{}
	const engineerProgress = journaltest.EngineerProgressEvent
	for _, tc := range []struct {
		name  string
		event string // the row of the table; "" means name
		line  string
		want  commander.Event
	}{
		{"Commander", "", journaltest.Commander{At: at}.Line(), commander.Login{
			Stamp: stamp, AccountID: str(journaltest.DefaultFID), Name: journaltest.DefaultCommander,
		}},
		{"LoadGame", "", journaltest.LoadGame{At: at, ShipID: 7, Credits: 5000, Loan: 100, StartLanded: true}.Line(), commander.GameLoaded{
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
		{"Location", "", journaltest.Location{At: at, Docked: true, Body: journaltest.DefaultStation, BodyType: "Station", OnFoot: true, Taxi: true}.Line(), commander.Located{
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
		{"FSDJump", "", journaltest.FSDJump{At: at, Multicrew: true}.Line(), commander.Jumped{
			Stamp:     stamp,
			System:    journaltest.DefaultSystem,
			Address:   sol,
			Body:      str(journaltest.DefaultSystem),
			BodyType:  str("Star"),
			Taxi:      no,
			Multicrew: yes,
		}},
		{"CarrierJump", "", journaltest.CarrierJump{At: at, Docked: true}.Line(), commander.CarrierJumped{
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
		{"Docked", "", journaltest.Docked{At: at, Taxi: true}.Line(), commander.Docked{
			Stamp:       stamp,
			System:      str(journaltest.DefaultSystem),
			Address:     commander.Some(sol),
			StationName: journaltest.DefaultStation,
			StationType: str(journaltest.DefaultStationType),
			MarketID:    commander.Some(market),
			Taxi:        yes,
			Multicrew:   no,
		}},
		// The fleet's rules name a station by the market id a docking gives.
		{"Docked_keeps_the_market_id", "Docked", journaltest.Docked{
			At: at, StationName: "Hutton Orbital", StationType: "Outpost",
			StarSystem: remoteSystem, SystemAddress: journaltest.DefaultSystemAddress + 1, MarketID: remoteMarket,
		}.Line(), commander.Docked{
			Stamp:       stamp,
			System:      str(remoteSystem),
			Address:     commander.Some(sol + 1),
			StationName: "Hutton Orbital",
			StationType: str("Outpost"),
			MarketID:    commander.Some(commander.MarketID(remoteMarket)),
			Taxi:        no,
			Multicrew:   no,
		}},
		{"Undocked", "", journaltest.Undocked{At: at}.Line(), commander.Undocked{
			Stamp: stamp, StationName: str(journaltest.DefaultStation), MarketID: commander.Some(market),
		}},
		{"SupercruiseEntry", "", journaltest.SupercruiseEntry{At: at}.Line(), commander.SupercruiseEntered{
			Stamp: stamp, System: str(journaltest.DefaultSystem), Address: commander.Some(sol),
		}},
		{"SupercruiseExit", "", journaltest.SupercruiseExit{At: at}.Line(), commander.SupercruiseLeft{
			Stamp:    stamp,
			System:   str(journaltest.DefaultSystem),
			Address:  commander.Some(sol),
			Body:     str(journaltest.DefaultBody),
			BodyType: str(journaltest.DefaultBodyType),
		}},
		{"ApproachBody", "", journaltest.ApproachBody{At: at}.Line(), commander.BodyApproached{
			Stamp: stamp, System: str(journaltest.DefaultSystem), Address: commander.Some(sol), Body: journaltest.DefaultBody,
			BodyID: commander.Some(commander.BodyID(journaltest.DefaultBodyID)),
		}},
		{"LeaveBody", "", journaltest.LeaveBody{At: at}.Line(), commander.BodyLeft{
			Stamp: stamp, System: str(journaltest.DefaultSystem), Address: commander.Some(sol), Body: str(journaltest.DefaultBody),
		}},
		{"Touchdown", "", journaltest.Touchdown{At: at, PlayerControlled: true, OnPlanet: true}.Line(), commander.TouchedDown{
			Stamp: stamp, Body: str(journaltest.DefaultBody), PlayerControlled: yes, OnStation: no, OnPlanet: yes,
		}},
		{"Liftoff", "", journaltest.Liftoff{At: at, OnStation: true}.Line(), commander.LiftedOff{
			Stamp: stamp, Body: str(journaltest.DefaultBody), PlayerControlled: no, OnStation: yes, OnPlanet: no,
		}},
		{"Embark", "", journaltest.Embark{At: at, SRV: true, OnStation: true}.Line(), commander.Boarded{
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
		{"Disembark", "", journaltest.Disembark{At: at, Taxi: true, OnPlanet: true}.Line(), commander.Disembarked{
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
		{"Died", "", journaltest.Died{At: at}.Line(), commander.Died{Stamp: stamp}},
		{"Resurrect", "", journaltest.Resurrect{At: at}.Line(), commander.Resurrected{Stamp: stamp}},
		{"Shutdown", "", journaltest.Shutdown{At: at}.Line(), commander.GameClosed{Stamp: stamp}},
		// The Powerplay lines give the Power, the rank and the merits they
		// hold, and the Reputation line the reputation with each superpower.
		{"Powerplay", "", journaltest.Powerplay{At: at, Power: journaltest.OtherPower, Rank: 5, Merits: 15000, TimePledged: 604800}.Line(),
			commander.PledgeListed{Stamp: stamp, Power: str(journaltest.OtherPower), Rank: commander.Some(5),
				Merits: commander.Some[int64](15000), SecondsPledged: commander.Some[int64](604800)}},
		{"PowerplayJoin", "", journaltest.PowerplayJoin{At: at}.Line(), commander.PledgeJoined{Stamp: stamp, Power: str(journaltest.DefaultPower)}},
		{"PowerplayLeave", "", journaltest.PowerplayLeave{At: at}.Line(), commander.PledgeLeft{Stamp: stamp, Power: str(journaltest.DefaultPower)}},
		{"PowerplayDefect", "", journaltest.PowerplayDefect{At: at}.Line(), commander.PledgeDefected{
			Stamp: stamp, FromPower: str(journaltest.DefaultPower), ToPower: str(journaltest.OtherPower),
		}},
		{"PowerplayMerits", "", journaltest.PowerplayMerits{At: at, MeritsGained: 120, TotalMerits: 2120}.Line(), commander.MeritsGained{
			Stamp: stamp, Power: str(journaltest.DefaultPower), Gained: commander.Some[int64](120), Total: commander.Some[int64](2120),
		}},
		{"PowerplayRank", "", journaltest.PowerplayRank{At: at, Rank: 2}.Line(), commander.PowerplayRankChanged{
			Stamp: stamp, Power: str(journaltest.DefaultPower), Rank: commander.Some(2),
		}},
		{"Reputation", "", journaltest.Reputation{At: at, Empire: 4, Federation: -35.5}.Line(), commander.ReputationListed{
			Stamp: stamp, Empire: commander.Some(4.0), Federation: commander.Some(-35.5),
			Alliance: commander.Some(-3.75), Independent: commander.Some(0.5),
		}},
		// A signal line gives its system, its type and its name; the name is
		// the game's English text of a symbol when the line has one.
		{"FSSSignalDiscovered", "", journaltest.FSSSignalDiscovered{At: at, SignalName: "$MULTIPLAYER_SCENARIO42_TITLE;",
			SignalNameLocalised: "Nav Beacon", SignalType: "NavBeacon"}.Line(), commander.SignalDiscovered{
			Stamp: stamp, Address: commander.Some(sol), Type: str("NavBeacon"), Name: str("Nav Beacon"),
		}},
		// The crime and payment lines: a crime of the old form, a payment of
		// each kind, and the three lines of the new form, each with its list.
		{"CommitCrime", "", journaltest.CommitCrime{At: at, Faction: "Mother Gaia", Fine: 500}.Line(), commander.CrimeCommitted{
			Stamp: stamp, Faction: str("Mother Gaia"), Fine: commander.Some[int64](500),
		}},
		{"PayFines", "", journaltest.PayFines{At: at, Faction: "Mother Gaia"}.Line(), commander.CrimePaid{
			Stamp: stamp, Kind: commander.CrimeFine, AllFines: no, Faction: str("Mother Gaia"),
		}},
		{"PayBounties", "", journaltest.PayBounties{At: at, AllFines: true}.Line(), commander.CrimePaid{
			Stamp: stamp, Kind: commander.CrimeBounty, AllFines: yes,
		}},
		{"CrimeConfirm", "", journaltest.CrimeConfirm{At: at}.Line(), commander.CrimeRecorded{
			Stamp: stamp, Line: commander.CrimeConfirmLine, Jurisdictions: commander.Some([]commander.Jurisdiction{{
				Type: str("Faction"), Name: str(journaltest.DefaultJurisdiction),
				ConfirmedBounty: commander.Some[int64](journaltest.DefaultCrimeBounty), ConfirmedFine: commander.Some[int64](0),
			}}),
		}},
		{"CrimeBountyPayoff", "", journaltest.CrimeBountyPayoff{At: at}.Line(), commander.CrimeRecorded{
			Stamp: stamp, Line: commander.CrimeBountyPayoffLine, Jurisdictions: commander.Some([]commander.Jurisdiction{{
				Type: str("Faction"), Name: str(journaltest.DefaultJurisdiction),
				Fine: commander.Some[int64](0), Bounty: commander.Some[int64](journaltest.DefaultCrimeBounty),
			}}),
		}},
		{"Surrender", "", journaltest.Surrender{At: at}.Line(), commander.CrimeRecorded{
			Stamp: stamp, Line: commander.SurrenderLine, Jurisdictions: commander.Some([]commander.Jurisdiction{{
				Type: str("Faction"), Name: str(journaltest.DefaultJurisdiction),
			}}),
		}},
		// The Missions line ends a login and lists the player's missions.
		{"Missions", "", journaltest.Missions{At: at}.Line(), commander.LoginListsArrived{Stamp: stamp, Missions: commander.Some(commander.MissionLists{
			Active: []commander.ListedMission{}, Failed: []commander.ListedMission{}, Complete: []commander.ListedMission{},
		})}},
		{"Missions_lists", "Missions", journaltest.Missions{At: at,
			Active: []journaltest.ListedMission{
				{MissionID: 11, Name: "Mission_Delivery_name", Expires: 86400},
				{MissionID: 12, Name: "Mission_Massacre", Expires: 3600, Omit: []string{"PassengerMission"}},
			},
			Failed:   []journaltest.ListedMission{{MissionID: 13, Omit: []string{"Name", "Expires"}}},
			Complete: []journaltest.ListedMission{{MissionID: 14, Name: "Mission_Courier"}},
		}.Line(), commander.LoginListsArrived{Stamp: stamp, Missions: commander.Some(commander.MissionLists{
			Active: []commander.ListedMission{
				{ID: 11, Name: str("Mission_Delivery_name"), SecondsLeft: commander.Some[int64](86400)},
				{ID: 12, Name: str("Mission_Massacre"), SecondsLeft: commander.Some[int64](3600)},
			},
			Failed:   []commander.ListedMission{{ID: 13}},
			Complete: []commander.ListedMission{{ID: 14, Name: str("Mission_Courier"), SecondsLeft: commander.Some[int64](0)}},
		})}},
		{"Loadout", "", journaltest.Loadout{At: at, ShipID: 7}.Line(), figures(commander.ShipSeen{
			Stamp:     stamp,
			TypeCode:  journaltest.DefaultShipCode,
			ShipID:    7,
			ShipName:  str(journaltest.DefaultShipName),
			ShipIdent: str(journaltest.DefaultShipIdent),
			Modules:   commander.Some([]commander.FittedModule{stockPlant}),
		})},
		{"Loadout_modules", "Loadout", journaltest.Loadout{
			At: at, MaxJumpRange: 31.5, UnladenMass: 410.25, CargoCapacity: 64, FuelMain: 32, FuelReserve: 0.63, Rebuy: 1234500,
			Modules: []journaltest.Module{
				{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size5_class5", Engineering: &journaltest.Engineering{
					BlueprintID: journaltest.FSDLongRangeGrade4, Level: 4, Quality: 0.5,
					ExperimentalEffect: "special_fsd_heavy", ExperimentalEffectLocalised: "Mass Manager",
					Modifiers: []journaltest.Modifier{
						{Label: "Mass", Value: 26, OriginalValue: 20, LessIsGood: true},
						{Label: "WeaponMode", ValueStr: "$WeaponMode_PulseContinuous;"},
					},
				}},
				{Slot: "PowerPlant", Item: "int_powerplant_size5_class2", Off: true, Priority: 2},
				{Slot: "PaintJob", Item: "paintjob_sidewinder_default_01", Priority: 1},
				{Slot: "MediumHardpoint2", Item: "hpt_multicannon_gimbal_medium", Priority: 1, AmmoInClip: 90, AmmoInHopper: 2100},
			},
		}.Line(), commander.ShipSeen{
			Stamp:         stamp,
			TypeCode:      journaltest.DefaultShipCode,
			ShipID:        journaltest.DefaultShipID,
			MaxJumpRange:  commander.Some(31.5),
			UnladenMass:   commander.Some(410.25),
			CargoCapacity: commander.Some(64),
			FuelMain:      commander.Some(32.0),
			FuelReserve:   commander.Some(0.63),
			Rebuy:         commander.Some[int64](1234500),
			ShipName:      str(journaltest.DefaultShipName),
			ShipIdent:     str(journaltest.DefaultShipIdent),
			Modules: commander.Some([]commander.FittedModule{
				{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size5_class5", On: yes, Priority: commander.Some(0),
					Engineering: commander.Some(commander.Engineering{
						Engineer:               str(journaltest.DefaultEngineer),
						EngineerID:             commander.Some(commander.EngineerID(journaltest.DefaultEngineerID)),
						BlueprintID:            commander.Some(commander.BlueprintID(journaltest.FSDLongRangeGrade4)),
						BlueprintName:          str(journaltest.DefaultBlueprint),
						Level:                  commander.Some(4),
						Quality:                commander.Some(0.5),
						ExperimentalEffect:     str("special_fsd_heavy"),
						ExperimentalEffectName: str("Mass Manager"),
						Modifiers: commander.Some([]commander.Modifier{
							{Label: "Mass", Value: commander.Some(26.0), OriginalValue: commander.Some(20.0), LessIsGood: yes},
							{Label: "WeaponMode", ValueStr: str("$WeaponMode_PulseContinuous;"), ValueStrText: str("Made Up")},
						}),
					})},
				{Slot: "PowerPlant", Item: "int_powerplant_size5_class2", On: no, Priority: commander.Some(2)},
				{Slot: "PaintJob", Item: "paintjob_sidewinder_default_01", On: yes, Priority: commander.Some(1)},
				{Slot: "MediumHardpoint2", Item: "hpt_multicannon_gimbal_medium", On: yes, Priority: commander.Some(1),
					AmmoInClip: commander.Some(90), AmmoInHopper: commander.Some(2100)},
			}),
		}},
		{"ShipyardSwap", "", journaltest.ShipyardSwap{At: at}.Line(), commander.ShipSwitched{
			Stamp:        stamp,
			TypeCode:     journaltest.DefaultOtherShip,
			TypeName:     str(journaltest.DefaultOtherShipLocalised),
			ShipID:       journaltest.DefaultOtherShipID,
			StoreShipID:  commander.Some(commander.ShipID(journaltest.DefaultShipID)),
			StoreOldShip: str(journaltest.DefaultShip),
			MarketID:     commander.Some(market),
		}},
		// A swap stores the ship flown before, or sells it.
		{"ShipyardSwap_stores_the_old_ship", "ShipyardSwap", journaltest.ShipyardSwap{
			At: at, ShipType: "asp", ShipTypeLocalised: "Asp Explorer", ShipID: 9,
			OldShip: "CobraMkIII", OldShipID: 5, MarketID: remoteMarket,
		}.Line(), commander.ShipSwitched{
			Stamp:        stamp,
			TypeCode:     "asp",
			TypeName:     str("Asp Explorer"),
			ShipID:       9,
			StoreShipID:  commander.Some(commander.ShipID(5)),
			StoreOldShip: str("CobraMkIII"),
			MarketID:     commander.Some(commander.MarketID(remoteMarket)),
		}},
		{"ShipyardSwap_sells_the_old_ship", "ShipyardSwap", journaltest.ShipyardSwap{
			At: at, ShipType: "asp", ShipID: 9, OldShipID: 5, SellOld: true, Omit: []string{"ShipType_Localised"},
		}.Line(), commander.ShipSwitched{
			Stamp:      stamp,
			TypeCode:   "asp",
			ShipID:     9,
			SellShipID: commander.Some(commander.ShipID(5)),
			MarketID:   commander.Some(market),
		}},
		{"ShipyardNew", "", journaltest.ShipyardNew{At: at, NewShipID: 8}.Line(), commander.ShipSwitched{
			Stamp:    stamp,
			TypeCode: journaltest.DefaultOtherShip,
			TypeName: str(journaltest.DefaultOtherShipLocalised),
			ShipID:   8,
		}},
		{"SetUserShipName", "", journaltest.SetUserShipName{At: at, ShipID: 7, UserShipName: "Made Up Two", UserShipID: "TP-02"}.Line(), commander.ShipRenamed{
			Stamp:     stamp,
			ShipID:    7,
			ShipName:  str("Made Up Two"),
			ShipIdent: str("TP-02"),
		}},
		{"EngineerCraft", "", journaltest.EngineerCraft{
			At: at,
			Engineering: journaltest.Engineering{
				BlueprintID: journaltest.FSDLongRangeGrade5, Quality: 0.2,
				ExperimentalEffect: "special_fsd_heavy", ExperimentalEffectLocalised: "Mass Manager",
			},
			ApplyExperimentalEffect: "special_fsd_heavy",
			Omit:                    []string{"Ingredients"},
		}.Line(), commander.ModuleEngineered{
			Stamp:  stamp,
			Slot:   journaltest.DefaultCraftSlot,
			Module: journaltest.DefaultCraftItem,
			Engineering: commander.Engineering{
				Engineer:               str(journaltest.DefaultEngineer),
				EngineerID:             commander.Some(commander.EngineerID(journaltest.DefaultEngineerID)),
				BlueprintID:            commander.Some(commander.BlueprintID(journaltest.FSDLongRangeGrade5)),
				BlueprintName:          str(journaltest.DefaultBlueprint),
				Level:                  commander.Some(journaltest.DefaultLevel),
				Quality:                commander.Some(0.2),
				ExperimentalEffect:     str("special_fsd_heavy"),
				ExperimentalEffectName: str("Mass Manager"),
				Modifiers: commander.Some([]commander.Modifier{
					{Label: "Mass", Value: commander.Some(26.0), OriginalValue: commander.Some(20.0), LessIsGood: yes},
					{Label: "FSDOptimalMass", Value: commander.Some(1500.5), OriginalValue: commander.Some(1050.0), LessIsGood: no},
				}),
			},
			ApplyExperimentalEffect: str("special_fsd_heavy"),
		}},
		{"ModuleBuy", "", journaltest.ModuleBuy{At: at, SellItem: "int_shieldgenerator_size2_class1", ShipID: 7}.Line(), commander.ModuleBought{
			Stamp:    stamp,
			MarketID: commander.Some(market),
			Slot:     journaltest.DefaultModuleSlot,
			BuyItem:  wrapped,
			SellItem: str("$int_shieldgenerator_size2_class1_name;"),
			ShipID:   commander.Some(commander.ShipID(7)),
		}},
		{"ModuleBuy_that_stores", "ModuleBuy", journaltest.ModuleBuy{At: at, StoredItem: "int_shieldgenerator_size2_class1"}.Line(), commander.ModuleBought{
			Stamp:      stamp,
			MarketID:   commander.Some(market),
			Slot:       journaltest.DefaultModuleSlot,
			BuyItem:    wrapped,
			StoredItem: str("$int_shieldgenerator_size2_class1_name;"),
			ShipID:     ship,
		}},
		{"ModuleSell", "", journaltest.ModuleSell{At: at}.Line(), commander.ModuleSold{
			Stamp:    stamp,
			MarketID: commander.Some(market),
			Slot:     journaltest.DefaultModuleSlot,
			SellItem: str(wrapped),
			ShipID:   ship,
		}},
		{"ModuleSwap", "", journaltest.ModuleSwap{At: at}.Line(), commander.ModulesSwapped{
			Stamp:    stamp,
			FromSlot: journaltest.DefaultFromSlot,
			ToSlot:   journaltest.DefaultToSlot,
			FromItem: str(journaltest.Wrapped(journaltest.DefaultWeapon)),
			ToItem:   str(commander.EmptyItem),
			ShipID:   ship,
		}},
		{"ModuleStore", "", journaltest.ModuleStore{
			At: at, Engineering: journaltest.StoredEngineering{Blueprint: "ShieldGenerator_Reinforced", Level: 3, Quality: 0.25},
			Hot: true, ReplacementItem: "int_shieldgenerator_size2_class1",
		}.Line(), commander.ModuleStored{
			Stamp:           stamp,
			MarketID:        commander.Some(market),
			Slot:            journaltest.DefaultModuleSlot,
			StoredItem:      wrapped,
			Engineering:     stored,
			ReplacementItem: str("$int_shieldgenerator_size2_class1_name;"),
			ShipID:          ship,
		}},
		{"MassModuleStore", "", journaltest.MassModuleStore{At: at}.Line(), commander.ModulesStored{
			Stamp:    stamp,
			MarketID: commander.Some(market),
			ShipID:   ship,
			Items: []commander.MassStoredModule{
				{Slot: journaltest.DefaultFromSlot, Name: journaltest.Wrapped(journaltest.DefaultWeapon),
					Engineering: commander.StoredEngineering{Blueprint: str("Weapon_Overcharged"), Level: commander.Some(2), Quality: commander.Some(0.5)}},
				{Slot: journaltest.DefaultToSlot, Name: journaltest.Wrapped(journaltest.DefaultWeapon)},
			},
		}},
		{"ModuleRetrieve", "", journaltest.ModuleRetrieve{
			At: at, Engineering: journaltest.StoredEngineering{Blueprint: "ShieldGenerator_Reinforced", Level: 3, Quality: 0.25},
			SwapOutItem: "int_shieldgenerator_size2_class1",
		}.Line(), commander.ModuleRetrieved{
			Stamp:         stamp,
			MarketID:      commander.Some(market),
			Slot:          journaltest.DefaultModuleSlot,
			RetrievedItem: wrapped,
			SwapOutItem:   str("$int_shieldgenerator_size2_class1_name;"),
			Engineering:   stored,
			ShipID:        ship,
		}},
		// The fleet lines: the two lists of what is stored, and the ship and
		// module lines that change them.
		{"StoredShips", "", journaltest.StoredShips{At: at,
			ShipsHere: []journaltest.ListedShip{
				{ShipID: 5, ShipType: "asp", ShipTypeLocalised: "Asp Explorer", Value: 6000000},
				{ShipID: 6, ShipType: "cobramkiii", ShipTypeLocalised: "Cobra Mk III", Name: "Made Up", Value: 300000, Hot: true},
			},
			ShipsRemote: []journaltest.ListedShip{
				{ShipID: 7, ShipType: "type6", ShipTypeLocalised: "Type-6 Transporter", Value: 1000000,
					StarSystem: remoteSystem, ShipMarketID: remoteMarket, TransferPrice: 12345, TransferTime: 600},
			},
		}.Line(), commander.StoredShipsListed{
			Stamp:       stamp,
			StationName: str(journaltest.DefaultStation),
			System:      str(journaltest.DefaultSystem),
			MarketID:    commander.Some(market),
			Here: []commander.ListedShip{
				{ShipID: 5, TypeCode: "asp", TypeName: str("Asp Explorer"), Value: commander.Some[int64](6000000)},
				{ShipID: 6, TypeCode: "cobramkiii", TypeName: str("Cobra Mk III"), Name: str("Made Up"), Value: commander.Some[int64](300000)},
			},
			Remote: []commander.ListedShip{
				{ShipID: 7, TypeCode: "type6", TypeName: str("Type-6 Transporter"), Value: commander.Some[int64](1000000),
					System: str(remoteSystem), MarketID: commander.Some(commander.MarketID(remoteMarket)),
					TransferPrice: commander.Some[int64](12345), TransferTime: commander.Some[int64](600)},
			},
		}},
		// A ship in transit has no place; a list may be empty.
		{"StoredShips_in_transit", "StoredShips", journaltest.StoredShips{At: at,
			ShipsHere:   []journaltest.ListedShip{},
			ShipsRemote: []journaltest.ListedShip{{ShipID: 4, ShipType: "eagle", Value: 40000, InTransit: true}},
		}.Line(), commander.StoredShipsListed{
			Stamp:       stamp,
			StationName: str(journaltest.DefaultStation),
			System:      str(journaltest.DefaultSystem),
			MarketID:    commander.Some(market),
			Here:        []commander.ListedShip{},
			Remote: []commander.ListedShip{
				{ShipID: 4, TypeCode: "eagle", Value: commander.Some[int64](40000), InTransit: yes},
			},
		}},
		{"StoredModules", "", journaltest.StoredModules{At: at, Items: []journaltest.ListedModule{
			{Name: "int_hyperdrive_size5_class5", StorageSlot: 1},
			{Name: "int_fuelscoop_size3_class5", StorageSlot: 2, StarSystem: "Barnard's Star", MarketID: 3000000003,
				TransferCost: 2500, TransferTime: 900, Hot: true},
		}}.Line(), commander.StoredModulesListed{
			Stamp:       stamp,
			StationName: str(journaltest.DefaultStation),
			System:      str(journaltest.DefaultSystem),
			MarketID:    commander.Some(market),
			Items: []commander.ListedModule{
				{Name: journaltest.Wrapped("int_hyperdrive_size5_class5"), StorageSlot: commander.Some(1),
					System: str(journaltest.DefaultSystem), MarketID: commander.Some(market),
					TransferCost: commander.Some[int64](0), TransferTime: commander.Some[int64](0)},
				{Name: journaltest.Wrapped("int_fuelscoop_size3_class5"), StorageSlot: commander.Some(2),
					System: str("Barnard's Star"), MarketID: commander.Some(commander.MarketID(3000000003)),
					TransferCost: commander.Some[int64](2500), TransferTime: commander.Some[int64](900)},
			},
		}},
		{"StoredModules_in_transit", "StoredModules", journaltest.StoredModules{At: at, Items: []journaltest.ListedModule{
			{Name: journaltest.DefaultWeapon, StorageSlot: 3, InTransit: true},
		}}.Line(), commander.StoredModulesListed{
			Stamp:       stamp,
			StationName: str(journaltest.DefaultStation),
			System:      str(journaltest.DefaultSystem),
			MarketID:    commander.Some(market),
			Items: []commander.ListedModule{
				{Name: journaltest.Wrapped(journaltest.DefaultWeapon), StorageSlot: commander.Some(3), InTransit: yes},
			},
		}},
		{"StoredModules_engineered", "StoredModules", journaltest.StoredModules{At: at, Items: []journaltest.ListedModule{
			{Name: "int_hyperdrive_size5_class5", StorageSlot: 1,
				Engineering: journaltest.StoredEngineering{Blueprint: "FSD_LongRange", Level: 5, Quality: 0.75}},
		}}.Line(), commander.StoredModulesListed{
			Stamp:       stamp,
			StationName: str(journaltest.DefaultStation),
			System:      str(journaltest.DefaultSystem),
			MarketID:    commander.Some(market),
			Items: []commander.ListedModule{
				{Name: journaltest.Wrapped("int_hyperdrive_size5_class5"), StorageSlot: commander.Some(1),
					System: str(journaltest.DefaultSystem), MarketID: commander.Some(market),
					TransferCost: commander.Some[int64](0), TransferTime: commander.Some[int64](0),
					Engineering: commander.StoredEngineering{Blueprint: str("FSD_LongRange"), Level: commander.Some(5), Quality: commander.Some(0.75)}},
			},
		}},
		{"ShipyardBuy", "", journaltest.ShipyardBuy{At: at, ShipType: "asp", OldShipID: 5}.Line(), commander.ShipBought{
			Stamp:        stamp,
			TypeCode:     "asp",
			StoreShipID:  commander.Some(commander.ShipID(5)),
			StoreOldShip: str(journaltest.DefaultShip),
			MarketID:     commander.Some(market),
		}},
		{"ShipyardBuy_sells_the_old_ship", "ShipyardBuy", journaltest.ShipyardBuy{At: at, ShipType: "asp", OldShipID: 5, SellOld: true}.Line(), commander.ShipBought{
			Stamp:      stamp,
			TypeCode:   "asp",
			SellShipID: commander.Some(commander.ShipID(5)),
			MarketID:   commander.Some(market),
		}},
		{"ShipyardSell", "", journaltest.ShipyardSell{At: at, SellShipID: 5, MarketID: remoteMarket}.Line(), commander.ShipSold{
			Stamp: stamp, ShipID: 5, MarketID: commander.Some(commander.MarketID(remoteMarket)),
		}},
		{"SellShipOnRebuy", "", journaltest.SellShipOnRebuy{At: at, SellShipID: 5}.Line(), commander.ShipSold{Stamp: stamp, ShipID: 5}},
		{"ShipyardTransfer", "", journaltest.ShipyardTransfer{At: at, ShipType: "type6", ShipID: 7, TransferTime: 900}.Line(), commander.ShipTransferStarted{
			Stamp:        stamp,
			ShipID:       7,
			TypeCode:     str("type6"),
			TransferTime: commander.Some[int64](900),
			MarketID:     commander.Some(market),
		}},
		{"ShipRedeemed", "", journaltest.ShipRedeemed{At: at, ShipType: "python_nx", ShipTypeLocalised: "Python Mk II", NewShipID: 11}.Line(), commander.ShipRedeemed{
			Stamp: stamp, TypeCode: "python_nx", TypeName: str("Python Mk II"), ShipID: 11,
		}},
		{"ModuleSellRemote", "", journaltest.ModuleSellRemote{At: at, StorageSlot: 7, SellItem: "int_fuelscoop_size3_class5"}.Line(), commander.StoredModuleSold{
			Stamp: stamp, StorageSlot: 7, SellItem: journaltest.Wrapped("int_fuelscoop_size3_class5"),
		}},
		{"FetchRemoteModule", "", journaltest.FetchRemoteModule{At: at, StorageSlot: 2, StoredItem: "int_hyperdrive_size5_class5", TransferTime: 900}.Line(), commander.StoredModuleFetched{
			Stamp: stamp, StorageSlot: 2, StoredItem: journaltest.Wrapped("int_hyperdrive_size5_class5"), TransferTime: commander.Some[int64](900),
		}},
		{"ModuleBuyAndStore", "", journaltest.ModuleBuyAndStore{At: at, BuyItem: "int_fuelscoop_size3_class5", MarketID: remoteMarket}.Line(), commander.ModuleBoughtIntoStorage{
			Stamp: stamp, BuyItem: journaltest.Wrapped("int_fuelscoop_size3_class5"), MarketID: commander.Some(commander.MarketID(remoteMarket)),
		}},
		{"Cargo", "", journaltest.Cargo{At: at, Inventory: []journaltest.CargoItem{
			{Name: "drones", NameLocalised: "Limpet", Count: 4},
			{Name: "painite", Count: 3, Stolen: 2},
			{Name: "gold", MissionID: journaltest.DefaultMissionID, Count: 8},
		}}.Line(), commander.CargoListed{
			Stamp:  stamp,
			Vessel: str(journaltest.CargoShip),
			Count:  commander.Some(15),
			Inventory: commander.Some([]commander.CargoItem{
				{Name: "drones", DisplayName: str("Limpet"), Count: 4},
				{Name: "painite", Count: 3, Stolen: 2},
				{Name: "gold", Count: 8, MissionID: commander.Some(commander.MissionID(journaltest.DefaultMissionID))},
			}),
		}},
		{"Cargo_without_a_list", "Cargo", journaltest.Cargo{At: at, Vessel: journaltest.CargoSRV, Count: 2, Omit: []string{"Inventory"}}.Line(),
			commander.CargoListed{Stamp: stamp, Vessel: str(journaltest.CargoSRV), Count: commander.Some(2)}},
		// The engineer progress line: the list of a login, and the three
		// shapes of a single line the game has written, and one with a
		// percentage, which it has not.
		{"EngineerProgress_list", engineerProgress, journaltest.EngineerProgress{At: at, Engineers: []journaltest.EngineerEntry{
			{Engineer: "Felicity Farseer", EngineerID: 300100, Progress: "Unlocked", Rank: 3, RankProgress: 62},
			{Engineer: "Elvira Martuuk", EngineerID: 300160, Progress: "Unlocked", Rank: 5, RankProgress: 0},
			{Engineer: "The Dweller", EngineerID: 300180, Progress: "Known"},
			{Engineer: "Marco Qwent", EngineerID: 300200, Progress: "Invited"},
		}}.Line(), commander.EngineersListed{Stamp: stamp, Engineers: []commander.EngineerReport{
			{ID: 300100, Name: str("Felicity Farseer"), Stage: str("Unlocked"), Rank: commander.Some(3), RankProgress: commander.Some(62)},
			{ID: 300160, Name: str("Elvira Martuuk"), Stage: str("Unlocked"), Rank: commander.Some(5), RankProgress: commander.Some(0)},
			{ID: 300180, Name: str("The Dweller"), Stage: str("Known")},
			{ID: 300200, Name: str("Marco Qwent"), Stage: str("Invited")},
		}}},
		{"EngineerProgress_stage", engineerProgress, journaltest.EngineerUpdate{At: at, Engineer: "The Dweller", EngineerID: 300180, Progress: "Invited"}.Line(),
			commander.EngineerUpdated{Stamp: stamp, EngineerReport: commander.EngineerReport{ID: 300180, Name: str("The Dweller"), Stage: str("Invited")}}},
		{"EngineerProgress_stage_and_rank", engineerProgress, journaltest.EngineerUpdate{At: at, Engineer: "Marco Qwent", EngineerID: 300200, Progress: "Unlocked", Rank: 1}.Line(),
			commander.EngineerUpdated{Stamp: stamp, EngineerReport: commander.EngineerReport{ID: 300200, Name: str("Marco Qwent"), Stage: str("Unlocked"), Rank: commander.Some(1)}}},
		{"EngineerProgress_rank", engineerProgress, journaltest.EngineerUpdate{At: at, Rank: 4}.Line(),
			commander.EngineerUpdated{Stamp: stamp, EngineerReport: commander.EngineerReport{
				ID: journaltest.DefaultEngineerID, Name: str(journaltest.DefaultEngineer), Rank: commander.Some(4)}}},
		{"EngineerProgress_rank_with_percentage", engineerProgress, journaltest.EngineerUpdate{At: at, Rank: 4, RankProgress: 15}.Line(),
			commander.EngineerUpdated{Stamp: stamp, EngineerReport: commander.EngineerReport{
				ID: journaltest.DefaultEngineerID, Name: str(journaltest.DefaultEngineer), Rank: commander.Some(4), RankProgress: commander.Some(15)}}},
		// The rank lines: a value for each of the eight ladders, each under
		// its own key, and a promotion on one.
		{"Rank", "", journaltest.Rank{At: at, Ranks: journaltest.Ladders{
			Combat: 3, Trade: 5, Explore: 4, Soldier: 1, Exobiologist: 2, Empire: 7, Federation: 9, CQC: 0,
		}}.Line(), commander.RanksListed{Stamp: stamp, Ranks: map[commander.Ladder]int{
			commander.LadderCombat: 3, commander.LadderTrade: 5, commander.LadderExploration: 4, commander.LadderMercenary: 1,
			commander.LadderExobiologist: 2, commander.LadderEmpire: 7, commander.LadderFederation: 9, commander.LadderCQC: 0,
		}}},
		{"Progress", "", journaltest.Progress{At: at, Percent: journaltest.Ladders{
			Combat: 41, Trade: 88, Explore: 10, Soldier: 100, Exobiologist: 5, Empire: 6, Federation: 7, CQC: 0,
		}}.Line(), commander.RankProgressListed{Stamp: stamp, Percent: map[commander.Ladder]int{
			commander.LadderCombat: 41, commander.LadderTrade: 88, commander.LadderExploration: 10, commander.LadderMercenary: 100,
			commander.LadderExobiologist: 5, commander.LadderEmpire: 6, commander.LadderFederation: 7, commander.LadderCQC: 0,
		}}},
		{"Promotion", "", journaltest.Promotion{At: at, Ladder: "Trade", Rank: 6}.Line(),
			commander.Promoted{Stamp: stamp, Ranks: map[commander.Ladder]int{commander.LadderTrade: 6}}},
		// The mission lines: an acceptance, with its details, and the lines
		// that end, redirect or move the cargo of a mission, by its id.
		{"MissionAccepted", "", journaltest.MissionAccepted{At: at, MissionID: 21, Expiry: at.Add(36 * time.Hour), Wing: true,
			DestinationSettlement: "Made Up Settlement", TargetType: "$MissionUtil_FactionTag_Pirate;", TargetTypeLocalised: "Pirates",
			TargetFaction: "Made Up Pirates", KillCount: 12, Reward: 75000,
		}.Line(), commander.MissionAccepted{
			Stamp:                 stamp,
			ID:                    21,
			Name:                  str(journaltest.DefaultMissionName),
			Title:                 str(journaltest.DefaultMissionTitle),
			Faction:               str(journaltest.DefaultMissionFaction),
			DestinationSystem:     str(journaltest.DefaultMissionSystem),
			DestinationStation:    str(journaltest.DefaultMissionStation),
			DestinationSettlement: str("Made Up Settlement"),
			Expiry:                commander.Some(at.Add(36 * time.Hour)),
			Reward:                commander.Some[int64](75000),
			Commodity:             str(journaltest.DefaultMissionCommodity),
			CommodityName:         str(journaltest.DefaultMissionGoods),
			Count:                 commander.Some(journaltest.DefaultMissionCount),
			KillCount:             commander.Some(12),
			TargetType:            str("$MissionUtil_FactionTag_Pirate;"),
			TargetTypeName:        str("Pirates"),
			TargetFaction:         str("Made Up Pirates"),
			Wing:                  yes,
		}},
		{"MissionCompleted_ends_the_mission", "MissionCompleted", journaltest.MissionCompleted{At: at, MissionID: 22, Omit: []string{"MaterialsReward"}}.Line(),
			commander.MissionEnded{Stamp: stamp, ID: 22, How: commander.MissionWasCompleted}},
		{"MissionFailed", "", journaltest.MissionFailed{At: at, MissionID: 23}.Line(),
			commander.MissionEnded{Stamp: stamp, ID: 23, How: commander.MissionWasFailed}},
		{"MissionAbandoned", "", journaltest.MissionAbandoned{At: at, MissionID: 24}.Line(),
			commander.MissionEnded{Stamp: stamp, ID: 24, How: commander.MissionWasAbandoned}},
		{"MissionRedirected", "", journaltest.MissionRedirected{At: at, MissionID: 25}.Line(), commander.MissionRedirected{
			Stamp: stamp, ID: 25, NewSystem: str(journaltest.DefaultSystem), NewStation: str(journaltest.DefaultStation),
		}},
		{"CargoDepot", "", journaltest.CargoDepot{At: at, MissionID: 26, ItemsCollected: 10, ItemsDelivered: 5, TotalItemsToDeliver: 20}.Line(),
			commander.MissionCargoMoved{Stamp: stamp, ID: 26, Collected: commander.Some(10), Delivered: commander.Some(5), Total: commander.Some(20)}},
		// The voucher lines: the bounty in its two shapes, the two combat
		// bonds, and the redemption in its two shapes and through a broker.
		{"Bounty_rewards_list", "Bounty", journaltest.Bounty{At: at, Rewards: []journaltest.BountyReward{
			{Faction: "Mother Gaia", Reward: 10000}, {Faction: "Sol Workers' Party", Reward: 5000}, {Reward: 250},
		}}.Line(), commander.VoucherAwarded{Stamp: stamp, Kind: commander.VoucherBounty, Awards: []commander.FactionAmount{
			{Faction: "Mother Gaia", Amount: 10000}, {Faction: "Sol Workers' Party", Amount: 5000}, {Amount: 250},
		}}},
		{"Bounty_single_faction", "Bounty", journaltest.FactionBounty{At: at, Faction: "Sol Workers' Party", Reward: 1500}.Line(),
			commander.VoucherAwarded{Stamp: stamp, Kind: commander.VoucherBounty, Awards: []commander.FactionAmount{{Faction: "Sol Workers' Party", Amount: 1500}}}},
		{"FactionKillBond", "", journaltest.FactionKillBond{At: at, AwardingFaction: "Sol Constitution Party", Reward: 20000}.Line(),
			commander.VoucherAwarded{Stamp: stamp, Kind: commander.VoucherCombatBond, Awards: []commander.FactionAmount{{Faction: "Sol Constitution Party", Amount: 20000}}}},
		{"CapShipBond", "", journaltest.CapShipBond{At: at, AwardingFaction: "Mother Gaia", Reward: 2000000}.Line(),
			commander.VoucherAwarded{Stamp: stamp, Kind: commander.VoucherCombatBond, Awards: []commander.FactionAmount{{Faction: "Mother Gaia", Amount: 2000000}}}},
		{"RedeemVoucher_factions_list", "RedeemVoucher", journaltest.RedeemVoucher{At: at, Factions: []journaltest.RedeemedFaction{
			{Faction: "Mother Gaia", Amount: 10000}, {Faction: "", Amount: 400},
		}}.Line(), commander.VouchersRedeemed{Stamp: stamp, Kind: commander.VoucherBounty, Amount: 10400, Parts: []commander.FactionAmount{
			{Faction: "Mother Gaia", Amount: 10000}, {Amount: 400},
		}}},
		{"RedeemVoucher_single_faction", "RedeemVoucher", journaltest.RedeemVoucher{At: at, Faction: "Sol Constitution Party", Amount: 20000}.Line(),
			commander.VouchersRedeemed{Stamp: stamp, Kind: commander.VoucherCombatBond, Amount: 20000,
				Parts: []commander.FactionAmount{{Faction: "Sol Constitution Party", Amount: 20000}}}},
		{"RedeemVoucher_through_a_broker", "RedeemVoucher", journaltest.RedeemVoucher{At: at, BrokerPercentage: 25, Factions: []journaltest.RedeemedFaction{
			{Faction: "Mother Gaia", Amount: 7500},
		}}.Line(), commander.VouchersRedeemed{Stamp: stamp, Kind: commander.VoucherBounty, Amount: 7500, BrokerPercent: commander.Some(25.0),
			Parts: []commander.FactionAmount{{Faction: "Mother Gaia", Amount: 7500}}}},
		{"MarketBuy", "", journaltest.MarketBuy{At: at, Type: "basicmedicines", TypeLocalised: "Basic Medicines", Count: 10, BuyPrice: 300,
			TotalCost: 3000}.Line(), commander.CommodityBought{Stamp: stamp, Code: "basicmedicines", Name: str("Basic Medicines"),
			Count: 10, Price: 300, Total: 3000, MarketID: commander.Some(market)}},
		{"MarketSell", "", journaltest.MarketSell{At: at, Type: "basicmedicines", Count: 10, SellPrice: 450, TotalSale: 4500,
			AvgPricePaid: 300, BlackMarket: true, StolenGoods: false}.Line(), commander.CommoditySold{Stamp: stamp, Code: "basicmedicines",
			Count: 10, Price: 450, Total: 4500, MarketID: commander.Some(market), AvgPricePaid: 300, BlackMarket: yes, Stolen: no}},
		{"ScanOrganic", "", journaltest.ScanOrganic{At: at, ScanType: "Sample"}.Line(), commander.OrganicScanned{
			Stamp: stamp, ScanType: "Sample", Address: sol, Body: commander.BodyID(journaltest.DefaultBodyID),
			Species: journaltest.DefaultSpecies, SpeciesText: str(journaltest.DefaultSpeciesLocalised),
			Genus: str(journaltest.DefaultGenus), GenusText: str(journaltest.DefaultGenusLocalised),
			Variant: str(journaltest.DefaultVariant), VariantText: str(journaltest.DefaultVariantLocalised),
		}},
		{"SellOrganicData", "", journaltest.SellOrganicData{At: at}.Line(), commander.OrganicDataSold{Stamp: stamp, Items: []commander.OrganicItem{{
			Species: journaltest.DefaultSpecies, SpeciesText: str(journaltest.DefaultSpeciesLocalised),
			Genus: str(journaltest.DefaultGenus), GenusText: str(journaltest.DefaultGenusLocalised),
			Variant: str(journaltest.DefaultVariant), VariantText: str(journaltest.DefaultVariantLocalised),
			Value: journaltest.DefaultOrganicValue, Bonus: journaltest.DefaultOrganicBonus,
		}}}},
		{"SAASignalsFound", "", journaltest.SAASignalsFound{At: at}.Line(), commander.SurfaceSignalsFound{
			Stamp: stamp, Address: sol, Body: commander.BodyID(journaltest.DefaultBodyID), BodyName: str(journaltest.DefaultBody),
			Genera: commander.Some([]commander.SurfaceGenus{{Genus: journaltest.DefaultGenus, Text: str(journaltest.DefaultGenusLocalised)}}),
		}},
		{"Statistics", "", journaltest.Statistics{At: at, Sections: []journaltest.StatisticsSection{
			{Name: "Exploration", Figures: []journaltest.KeyValue{{Key: "Systems_Visited", Value: 12}}},
		}, Omit: []string{"Unread_Text", "Unread_Nested"}}.Line(), commander.StatisticsListed{Stamp: stamp, Sections: []commander.StatisticsSection{
			{Name: "Exploration", Figures: []commander.StatisticsFigure{{Name: "Systems_Visited", Value: 12}}},
		}}},
	} {
		event := tc.event
		if event == "" {
			event = tc.name
		}
		tested[event] = true
		t.Run(tc.name, func(t *testing.T) {
			if _, ok := decoders[event]; !ok {
				t.Fatalf("the table has no row for %s", event)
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

	// The material lines, and the roll whose ingredients it spent. Each
	// gives its amounts their sign; a roll gives two events.
	changed := func(amounts ...commander.MaterialAmount) commander.MaterialsChanged {
		return commander.MaterialsChanged{Stamp: stamp, Changes: amounts}
	}
	amt := func(name string, count int) commander.MaterialAmount {
		return commander.MaterialAmount{Name: name, Count: count}
	}
	m := func(name string, count int) journaltest.Material {
		return journaltest.Material{Name: name, Count: count}
	}
	for _, tc := range []struct {
		name  string
		event string // the row of the table; "" means name
		line  string
		want  []commander.Event
	}{
		{"Materials", "", journaltest.Materials{At: at,
			Raw:          []journaltest.Material{m("iron", 120), m("Nickel", 30)},
			Manufactured: []journaltest.Material{m("chemicalprocessors", 12)},
			Encoded:      []journaltest.Material{m("dataminedwake", 4), m("$adaptiveencryptors_name;", 1)},
		}.Line(), []commander.Event{commander.MaterialsListed{Stamp: stamp, Materials: []commander.MaterialAmount{
			amt("iron", 120), amt("Nickel", 30), amt("chemicalprocessors", 12), amt("dataminedwake", 4), amt("$adaptiveencryptors_name;", 1),
		}}}},
		{"MaterialCollected", "", journaltest.MaterialCollected{At: at, Name: "iron", Count: 3}.Line(),
			[]commander.Event{changed(amt("iron", 3))}},
		{"MaterialDiscarded", "", journaltest.MaterialDiscarded{At: at, Name: "arsenic", Count: 4}.Line(),
			[]commander.Event{changed(amt("arsenic", -4))}},
		{"MaterialTrade", "", journaltest.MaterialTrade{At: at,
			Paid:     journaltest.TradeSide{Material: "chemicalprocessors", Quantity: 6},
			Received: journaltest.TradeSide{Material: "chemicaldistillery", Quantity: 1},
		}.Line(), []commander.Event{changed(amt("chemicalprocessors", -6), amt("chemicaldistillery", 1))}},
		{"EngineerCraft_ingredients", "EngineerCraft", journaltest.EngineerCraft{At: at,
			Ingredients: []journaltest.Material{m("chemicalprocessors", 1), m("$shieldsoakanalysis_name;", 2)},
			Omit:        []string{"Modifiers", "BlueprintName", "Level", "Quality", "Engineer", "EngineerID"},
		}.Line(), []commander.Event{
			commander.ModuleEngineered{Stamp: stamp, Slot: journaltest.DefaultCraftSlot, Module: journaltest.DefaultCraftItem,
				Ingredients: []commander.MaterialAmount{amt("chemicalprocessors", 1), amt("$shieldsoakanalysis_name;", 2)}},
			changed(amt("chemicalprocessors", -1), amt("$shieldsoakanalysis_name;", -2)),
		}},
		{"EngineerContribution", "", journaltest.EngineerContribution{At: at, Material: "iron", Quantity: 5}.Line(),
			[]commander.Event{changed(amt("iron", -5))}},
		{"Synthesis", "", journaltest.Synthesis{At: at, Materials: []journaltest.Material{m("iron", 10), m("Nickel", 10)}}.Line(),
			[]commander.Event{changed(amt("iron", -10), amt("Nickel", -10)),
				commander.Synthesised{Stamp: stamp, Materials: []commander.MaterialAmount{amt("iron", 10), amt("Nickel", 10)}}}},
		{"TechnologyBroker", "", journaltest.TechnologyBroker{At: at, Materials: []journaltest.Material{m("shieldsoakanalysis", 15)}}.Line(),
			[]commander.Event{changed(amt("shieldsoakanalysis", -15))}},
		{"ScientificResearch", "", journaltest.ScientificResearch{At: at, Name: "nickel", Count: 5}.Line(),
			[]commander.Event{changed(amt("nickel", -5))}},
		{"MissionCompleted_materials", "MissionCompleted", journaltest.MissionCompleted{At: at,
			MaterialsReward: []journaltest.Material{m("dataminedwake", 3), m("iron", 2)},
		}.Line(), []commander.Event{changed(amt("dataminedwake", 3), amt("iron", 2)),
			commander.MissionEnded{Stamp: stamp, ID: journaltest.DefaultMissionID, How: commander.MissionWasCompleted}}},
	} {
		event := tc.event
		if event == "" {
			event = tc.name
		}
		tested[event] = true
		t.Run(tc.name, func(t *testing.T) {
			if _, ok := decoders[event]; !ok {
				t.Fatalf("the table has no row for %s", event)
			}
			got, known, ok := decodeLine([]byte(tc.line))
			if !known || !ok || !reflect.DeepEqual(got, tc.want) {
				t.Errorf("decoded known=%v ok=%v\n%+v\nwant\n%+v", known, ok, got, tc.want)
			}
		})
	}

	for name := range decoders {
		if !tested[name] {
			t.Errorf("the table has a row for %s and this test has no case for it", name)
		}
	}
}

// TestCategoryOnALineIsNeverRead checks that a material line decodes to the
// same amounts whatever its category says, or when it has none: a line can
// leave it out, or write it as Elements or as a "$…;" symbol, so the reader
// never reads it.
func TestCategoryOnALineIsNeverRead(t *testing.T) {
	for _, category := range []string{"Raw", "Encoded", "Elements", "$MICRORESOURCE_CATEGORY_Encoded;", "omitted"} {
		t.Run(category, func(t *testing.T) {
			var omit []string
			c := category
			if category == "omitted" {
				omit, c = []string{"Category", "Category_Localised"}, ""
			}
			reward := []journaltest.Material{{Name: "scrambledemissiondata", Count: 3, Category: c, Omit: omit}}
			broker := []journaltest.Material{{Name: "shieldsoakanalysis", Count: 2, Category: c, Omit: omit}}
			for _, tc := range []struct {
				line string
				want []commander.MaterialAmount
			}{
				{journaltest.MaterialCollected{Category: c, Name: "iron", Count: 3, Omit: omit}.Line(), []commander.MaterialAmount{{Name: "iron", Count: 3}}},
				{journaltest.MaterialDiscarded{Category: c, Name: "iron", Count: 3, Omit: omit}.Line(), []commander.MaterialAmount{{Name: "iron", Count: -3}}},
				{journaltest.ScientificResearch{Category: c, Name: "iron", Count: 3, Omit: omit}.Line(), []commander.MaterialAmount{{Name: "iron", Count: -3}}},
				{journaltest.MaterialTrade{
					Paid:     journaltest.TradeSide{Material: "chemicalprocessors", Quantity: 6, Category: c, Omit: omit},
					Received: journaltest.TradeSide{Material: "conductivecomponents", Quantity: 1, Category: c, Omit: omit},
				}.Line(), []commander.MaterialAmount{{Name: "chemicalprocessors", Count: -6}, {Name: "conductivecomponents", Count: 1}}},
				{journaltest.MissionCompleted{MaterialsReward: reward}.Line(), []commander.MaterialAmount{{Name: "scrambledemissiondata", Count: 3}}},
				{journaltest.TechnologyBroker{Materials: broker}.Line(), []commander.MaterialAmount{{Name: "shieldsoakanalysis", Count: -2}}},
			} {
				got := materialsOf(t, tc.line)
				if !reflect.DeepEqual(got.Changes, tc.want) {
					t.Errorf("%s: %+v, want %+v", tc.line, got.Changes, tc.want)
				}
			}
		})
	}
	t.Run("a_category_of_the_wrong_type", func(t *testing.T) {
		line := `{ "timestamp":"2026-12-01T18:00:00Z", "event":"MaterialCollected", "Category":7, "Name":"iron", "Count":3 }`
		got := decodeOne(t, line).(commander.MaterialsChanged)
		if !reflect.DeepEqual(got.Changes, []commander.MaterialAmount{{Name: "iron", Count: 3}}) {
			t.Errorf("a category that is a number: %+v, want the line kept as it is", got.Changes)
		}
	})
}

// TestEngineerContributionIsKnownByItsMaterialKey checks that a contribution
// to an engineer spends a material when the line has a Material key, however
// its Type is spelled, and changes nothing when it has none: credits, a
// commodity or bounty vouchers.
func TestEngineerContributionIsKnownByItsMaterialKey(t *testing.T) {
	want := []commander.MaterialAmount{{Name: "iron", Count: -5}}
	for _, kind := range []string{"Materials", "materials", "Material", "Commodity", "$made_up;"} {
		got := decodeOne(t, journaltest.EngineerContribution{Type: kind, Material: "iron", Quantity: 5}.Line()).(commander.MaterialsChanged)
		if !reflect.DeepEqual(got.Changes, want) {
			t.Errorf("Type %q with a Material: %+v, want %+v", kind, got.Changes, want)
		}
	}
	for _, kind := range []string{"Credits", "Commodity", "Bounty", "Materials"} {
		line := journaltest.EngineerContribution{Type: kind, Omit: []string{"Material", "Material_Localised"}}.Line()
		if events, known, ok := decodeLine([]byte(line)); !known || !ok || events != nil {
			t.Errorf("Type %q with no Material: %d events, known=%v ok=%v; want none, kept", kind, len(events), known, ok)
		}
	}
	commodity := `{ "timestamp":"2026-12-01T18:00:00Z", "event":"EngineerContribution", "Engineer":"Felicity Farseer", "EngineerID":300100, ` +
		`"Type":"Commodity", "Commodity":"meta_alloys", "Quantity":1, "TotalQuantity":1 }`
	if events, _, ok := decodeLine([]byte(commodity)); !ok || events != nil {
		t.Errorf("a contribution of a commodity: %d events, ok=%v; want none, kept", len(events), ok)
	}
	if _, _, ok := decodeLine([]byte(journaltest.EngineerContribution{Omit: []string{"Quantity"}}.Line())); ok {
		t.Error("a contribution of a material with no quantity was kept")
	}
}

// TestStolenIsACountOrTrueOrFalse checks the Stolen of a Cargo line's goods:
// a count of units is kept as it is, true is every unit of the item and false
// none, and an absent one is none; any other value drops the line, as does an
// item without its code or its count.
func TestStolenIsACountOrTrueOrFalse(t *testing.T) {
	for _, tc := range []struct {
		stolen any
		want   int
	}{
		{0, 0}, {2, 2}, {5, 5}, {true, 5}, {false, 0}, {nil, 0},
	} {
		line := journaltest.Cargo{Inventory: []journaltest.CargoItem{{Name: "painite", Count: 5, Stolen: tc.stolen}}}.Line()
		got := decodeOne(t, line).(commander.CargoListed)
		if items := got.Inventory.Value; len(items) != 1 || items[0].Stolen != tc.want || items[0].Count != 5 {
			t.Errorf("Stolen %v: %+v, want %d of 5 stolen", tc.stolen, got.Inventory, tc.want)
		}
	}
	absent := journaltest.Cargo{Inventory: []journaltest.CargoItem{{Name: "painite", Count: 5, Omit: []string{"Stolen"}}}}.Line()
	if got := decodeOne(t, absent).(commander.CargoListed); got.Inventory.Value[0].Stolen != 0 {
		t.Errorf("no Stolen: %+v, want none stolen", got.Inventory)
	}
	for _, line := range []string{
		journaltest.Cargo{Inventory: []journaltest.CargoItem{{Name: "painite", Count: 5, Stolen: -1}}}.Line(),
		journaltest.Cargo{Inventory: []journaltest.CargoItem{{Name: "painite", Count: 5, Stolen: 1.5}}}.Line(),
		journaltest.Cargo{Inventory: []journaltest.CargoItem{{Name: "painite", Count: 5, Stolen: "1"}}}.Line(),
		journaltest.Cargo{Inventory: []journaltest.CargoItem{{Name: "painite", Count: 5, Omit: []string{"Name"}}}}.Line(),
		journaltest.Cargo{Inventory: []journaltest.CargoItem{{Name: "painite", Count: 5, Omit: []string{"Count"}}}}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Cargo", "Vessel":"Ship", "Count":0, "Inventory":[ null ] }`,
	} {
		if events, _, ok := decodeLine([]byte(line)); ok || events != nil {
			t.Errorf("kept, want the line dropped: %s", line)
		}
	}
}

// requiredKeys are the keys without which a line is dropped: the time, the
// event's name, and the fields commander declares as required. Every other
// key may be absent. They are keyed as journaltest.Every keys its builders.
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
	"EngineerCraft":   {"Slot", "Module"},
	"ModuleBuy":       {"Slot", "BuyItem"},
	"ModuleSell":      {"Slot"},
	"ModuleSwap":      {"FromSlot", "ToSlot"},
	"ModuleStore":     {"Slot", "StoredItem"},
	"MassModuleStore": {"Items"},
	"ModuleRetrieve":  {"Slot", "RetrievedItem"},

	// A list of what is stored replaces everything held, so a line without
	// its lists is dropped. A ship is known by its id, and a module stored or
	// sent for by its place in storage and its code.
	"StoredShips":                      {"ShipsHere", "ShipsRemote"},
	"StoredModules":                    {"Items"},
	journaltest.EveryShipyardSwapSells: {"ShipType", "ShipID"},
	"ShipyardBuy":                      {"ShipType"},
	journaltest.EveryShipyardBuySells:  {"ShipType"},
	"ShipyardSell":                     {"SellShipID"},
	"SellShipOnRebuy":                  {"SellShipId"},
	"ShipyardTransfer":                 {"ShipID"},
	"ShipRedeemed":                     {"ShipType", "NewShipID"},
	"ModuleSellRemote":                 {"StorageSlot", "SellItem"},
	"FetchRemoteModule":                {"StorageSlot", "StoredItem"},
	"ModuleBuyAndStore":                {"BuyItem"},

	"Materials":          {"Raw", "Manufactured", "Encoded"},
	"MaterialCollected":  {"Name", "Count"},
	"MaterialDiscarded":  {"Name", "Count"},
	"MaterialTrade":      {"Paid", "Received"},
	"ScientificResearch": {"Name", "Count"},
	// A contribution's Quantity is required of a line with a Material, as
	// every builder's line is; the Material itself is not: a line without
	// one changes no material.
	"EngineerContribution": {"Quantity"},

	// The list is known by its Engineers key: without it, the line is one
	// for a single engineer, and has no id.
	journaltest.EveryEngineerList:   {"Engineers"},
	journaltest.EveryEngineerUpdate: {"EngineerID"},

	// A mission line is about the mission of its id. A MissionCompleted
	// without one still gives its materials, and the Missions line, which
	// ends a login, requires nothing but its time.
	// A signal line requires its time alone: the owner's folder holds
	// thousands, and none may be dropped.
	"FSSSignalDiscovered": nil,

	// A statistics line requires its time alone: every section and figure is
	// the game's to add or drop.
	"Statistics": nil,

	"MissionAccepted":   {"MissionID"},
	"MissionFailed":     {"MissionID"},
	"MissionAbandoned":  {"MissionID"},
	"MissionRedirected": {"MissionID"},
	"CargoDepot":        {"MissionID"},

	// A voucher line is about its amount. A bounty with its Rewards list is
	// dropped without it, since the line then has no Reward of its other
	// shape either; a redemption needs its kind and total.
	journaltest.EveryBountyRewards:    {"Rewards"},
	journaltest.EveryBountyFaction:    {"Reward"},
	"FactionKillBond":                 {"Reward"},
	"CapShipBond":                     {"Reward"},
	journaltest.EveryRedeemFactions:   {"Type", "Amount"},
	journaltest.EveryRedeemOneFaction: {"Type", "Amount"},

	// A crime or payment line requires its time alone: the ledger must see
	// every one, to count those it can read nothing of.
	journaltest.EveryCommitCrimeFine:          nil,
	journaltest.EveryCommitCrimeBounty:        nil,
	journaltest.EveryCommitCrimeJurisdictions: nil,
	"CrimeConfirm":      nil,
	"CrimeBountyPayoff": nil,
	"Surrender":         nil,
	"PayFines":          nil,
	"PayBounties":       nil,

	// A trade line is dropped without its commodity, its count or a figure:
	// a sum over trades of which one lacked a figure would be partial.
	"MarketBuy":  {"Type", "Count", "BuyPrice", "TotalCost"},
	"MarketSell": {"Type", "Count", "SellPrice", "TotalSale", "AvgPricePaid"},

	// A scan is about one species on one body, and a mapping about one
	// body; a sale without its list of what was sold says nothing.
	"ScanOrganic":     {"ScanType", "Species", "SystemAddress", "Body"},
	"SellOrganicData": {"BioData"},
	"SAASignalsFound": {"SystemAddress", "BodyID"},
}

// isRequired reports whether a line of the kind event, a key of
// journaltest.Every, is dropped without key.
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

	t.Run("loadout_without_a_hull_value", func(t *testing.T) {
		got := decodeOne(t, journaltest.Loadout{Omit: []string{"HullValue", "ModulesValue", "Rebuy", "HullHealth"}}.Line()).(commander.ShipSeen)
		if got.ShipID != journaltest.DefaultShipID || got.MaxJumpRange != commander.Some(journaltest.DefaultMaxJumpRange) ||
			!got.Modules.Given || len(got.Modules.Value) != 1 {
			t.Errorf("a Loadout with no hull value lost what it holds: %+v", got)
		}
	})

	t.Run("modified_value_as_text", func(t *testing.T) {
		text := []journaltest.Modifier{
			{Label: "WeaponMode", ValueStr: "$WeaponMode_PulseContinuous;"},
			{Label: "DamageType", ValueStr: "$Thermic;", Omit: []string{"ValueStr_Localised"}},
		}
		want := commander.Some([]commander.Modifier{
			{Label: "WeaponMode", ValueStr: commander.Some("$WeaponMode_PulseContinuous;"), ValueStrText: commander.Some("Made Up")},
			{Label: "DamageType", ValueStr: commander.Some("$Thermic;")},
		})
		roll := decodeRoll(t, journaltest.EngineerCraft{Engineering: journaltest.Engineering{Modifiers: text}}.Line())
		if !reflect.DeepEqual(roll.Engineering.Modifiers, want) {
			t.Errorf("a roll's modified values given as text = %+v, want %+v", roll.Engineering.Modifiers, want)
		}
		seen := decodeOne(t, journaltest.Loadout{Modules: []journaltest.Module{
			{Slot: "MediumHardpoint1", Item: "hpt_pulselaser_fixed_medium", Engineering: &journaltest.Engineering{Modifiers: text}},
		}}.Line()).(commander.ShipSeen)
		if got := seen.Modules.Value[0].Engineering.Value.Modifiers; !reflect.DeepEqual(got, want) {
			t.Errorf("a loadout's modified values given as text = %+v, want %+v", got, want)
		}
		// A number with no original value, and both forms on one value.
		both := decodeRoll(t, journaltest.EngineerCraft{Engineering: journaltest.Engineering{Modifiers: []journaltest.Modifier{
			{Label: "Mass", Value: 26, Omit: []string{"OriginalValue", "LessIsGood"}},
		}}}.Line())
		if m := both.Engineering.Modifiers.Value[0]; m.Value != commander.Some(26.0) || m.OriginalValue.Given || m.LessIsGood.Given || m.ValueStr.Given {
			t.Errorf("a modified value with only a number = %+v", m)
		}
		line := `{ "timestamp":"2026-12-01T18:00:00Z", "event":"EngineerCraft", "Slot":"FrameShiftDrive", "Module":"int_hyperdrive_size5_class5", ` +
			`"Modifiers":[ { "Label":"CabinClass", "Value":1.0, "ValueStr":"Economy" } ] }`
		if m := decodeOne(t, line).(commander.ModuleEngineered).Engineering.Modifiers.Value[0]; m.Value != commander.Some(1.0) || m.ValueStr != commander.Some("Economy") {
			t.Errorf("a modified value with a number and text = %+v, want both kept", m)
		}
	})

	t.Run("module_keys_may_be_absent", func(t *testing.T) {
		seen := decodeOne(t, journaltest.Loadout{Modules: []journaltest.Module{
			{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size5_class5", Omit: []string{"On", "Priority"},
				Engineering: &journaltest.Engineering{Omit: []string{"Engineer", "EngineerID", "BlueprintName", "Level", "Quality", "Modifiers"}}},
			{Slot: "Armour", Item: "sidewinder_armour_grade1"},
		}, Omit: []string{"MaxJumpRange", "FuelCapacity", "UnladenMass", "CargoCapacity"}}.Line()).(commander.ShipSeen)
		if seen.MaxJumpRange.Given || seen.FuelMain.Given || seen.FuelReserve.Given || seen.UnladenMass.Given || seen.CargoCapacity.Given {
			t.Errorf("a Loadout with no figures gave one: %+v", seen)
		}
		drive := seen.Modules.Value[0]
		if drive.On.Given || drive.Priority.Given || !drive.Engineering.Given || !reflect.DeepEqual(drive.Engineering.Value, commander.Engineering{}) {
			t.Errorf("a module with only its slot, code and an empty engineering = %+v", drive)
		}
		if armour := seen.Modules.Value[1]; armour.Engineering.Given || !armour.On.Given {
			t.Errorf("a module with no engineering = %+v, want none given", armour)
		}
		if got := decodeOne(t, journaltest.Loadout{Omit: []string{"Modules"}}.Line()).(commander.ShipSeen); got.Modules.Given {
			t.Errorf("a Loadout with no modules gave some: %+v", got.Modules)
		}
		if got := decodeOne(t, journaltest.Loadout{Modules: []journaltest.Module{}}.Line()).(commander.ShipSeen); !got.Modules.Given || len(got.Modules.Value) != 0 {
			t.Errorf("a Loadout with an empty list of modules = %+v, want given and empty", got.Modules)
		}

		buy := decodeOne(t, journaltest.ModuleBuy{}.Line()).(commander.ModuleBought)
		if buy.SellItem.Given || buy.StoredItem.Given {
			t.Errorf("a purchase into an empty slot = %+v, want no module sold or stored", buy)
		}
		store := decodeOne(t, journaltest.ModuleStore{}.Line()).(commander.ModuleStored)
		if store.Engineering != (commander.StoredEngineering{}) || store.ReplacementItem.Given {
			t.Errorf("a store of a plain module with no replacement = %+v", store)
		}
		retrieve := decodeOne(t, journaltest.ModuleRetrieve{}.Line()).(commander.ModuleRetrieved)
		if retrieve.Engineering.Blueprint.Given || retrieve.SwapOutItem.Given {
			t.Errorf("a retrieval of a plain module into an empty slot = %+v", retrieve)
		}
		roll := decodeRoll(t, journaltest.EngineerCraft{}.Line())
		if roll.ApplyExperimentalEffect.Given || roll.Engineering.ExperimentalEffect.Given || roll.Engineering.BlueprintID.Given {
			t.Errorf("a roll with no effect and no blueprint id = %+v", roll)
		}
		mass := decodeOne(t, journaltest.MassModuleStore{Items: []journaltest.StoredModule{
			{Slot: "Slot01_Size2", Name: "int_cargorack_size2_class1", Omit: []string{"Hot"}},
		}}.Line()).(commander.ModulesStored)
		if it := mass.Items[0]; it.Engineering != (commander.StoredEngineering{}) {
			t.Errorf("a mass store item with only its slot and code = %+v", it)
		}
	})

	t.Run("a_module_without_its_slot_or_code_drops_the_line", func(t *testing.T) {
		for name, line := range map[string]string{
			"loadout module without a slot": journaltest.Loadout{Modules: []journaltest.Module{{Item: "int_hyperdrive_size5_class5", Omit: []string{"Slot"}}}}.Line(),
			"loadout module without a code": journaltest.Loadout{Modules: []journaltest.Module{{Slot: "FrameShiftDrive", Omit: []string{"Item"}}}}.Line(),
			"loadout modifier without a label": journaltest.Loadout{Modules: []journaltest.Module{{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size5_class5",
				Engineering: &journaltest.Engineering{Modifiers: []journaltest.Modifier{{Label: "Mass", Value: 1, Omit: []string{"Label"}}}}}}}.Line(),
			"roll modifier without a label":  journaltest.EngineerCraft{Engineering: journaltest.Engineering{Modifiers: []journaltest.Modifier{{Value: 1, Omit: []string{"Label"}}}}}.Line(),
			"mass store item without a slot": journaltest.MassModuleStore{Items: []journaltest.StoredModule{{Name: "int_cargorack_size2_class1", Omit: []string{"Slot"}}}}.Line(),
			"mass store item without a code": journaltest.MassModuleStore{Items: []journaltest.StoredModule{{Slot: "Slot01_Size2", Omit: []string{"Name"}}}}.Line(),
			"loadout modules null entry":     `{ "timestamp":"2026-12-01T18:00:00Z", "event":"Loadout", "Ship":"sidewinder", "ShipID":1, "Modules":[ null ] }`,
		} {
			if events, _, ok := decodeLine([]byte(line)); ok || events != nil {
				t.Errorf("%s: kept, want the line dropped", name)
			}
		}
	})

	t.Run("listed_keys_may_be_absent", func(t *testing.T) {
		ships := decodeOne(t, journaltest.StoredShips{
			ShipsHere: []journaltest.ListedShip{{ShipID: 5, ShipType: "asp", Omit: []string{"Value", "Hot"}}},
			ShipsRemote: []journaltest.ListedShip{{ShipID: 6, ShipType: "eagle",
				Omit: []string{"StarSystem", "ShipMarketID", "TransferPrice", "TransferTime", "Value", "Hot"}}},
			Omit: []string{"StationName", "MarketID", "StarSystem"},
		}.Line()).(commander.StoredShipsListed)
		if ships.StationName.Given || ships.System.Given || ships.MarketID.Given {
			t.Errorf("a list of stored ships with no station gave one: %+v", ships)
		}
		want := []commander.ListedShip{{ShipID: 5, TypeCode: "asp"}}
		if !reflect.DeepEqual(ships.Here, want) {
			t.Errorf("a ship here with only its id and type = %+v, want %+v", ships.Here, want)
		}
		want = []commander.ListedShip{{ShipID: 6, TypeCode: "eagle"}}
		if !reflect.DeepEqual(ships.Remote, want) {
			t.Errorf("a remote ship with only its id and type = %+v, want %+v", ships.Remote, want)
		}
		modules := decodeOne(t, journaltest.StoredModules{Items: []journaltest.ListedModule{
			{Name: "int_fuelscoop_size3_class5", Omit: []string{"StorageSlot", "StarSystem", "MarketID", "TransferCost", "TransferTime", "Hot"}},
		}}.Line()).(commander.StoredModulesListed)
		if want := []commander.ListedModule{{Name: journaltest.Wrapped("int_fuelscoop_size3_class5")}}; !reflect.DeepEqual(modules.Items, want) {
			t.Errorf("a stored module with only its code = %+v, want %+v", modules.Items, want)
		}
		if got := decodeOne(t, journaltest.ShipyardSwap{Omit: []string{"StoreOldShip", "StoreShipID", "MarketID"}}.Line()).(commander.ShipSwitched); got.StoreShipID.Given ||
			got.StoreOldShip.Given || got.SellShipID.Given || got.MarketID.Given || got.ShipID != journaltest.DefaultOtherShipID {
			t.Errorf("a swap that names no ship flown before = %+v", got)
		}
		if got := decodeOne(t, journaltest.ShipyardNew{}.Line()).(commander.ShipSwitched); got.StoreShipID.Given || got.SellShipID.Given || got.MarketID.Given {
			t.Errorf("a new ship gave what a swap says of the ship flown before: %+v", got)
		}
	})

	t.Run("a_listed_ship_or_module_without_its_id_or_code_drops_the_line", func(t *testing.T) {
		for name, line := range map[string]string{
			"ship here without an id":      journaltest.StoredShips{ShipsHere: []journaltest.ListedShip{{Omit: []string{"ShipID"}}}}.Line(),
			"ship here without a type":     journaltest.StoredShips{ShipsHere: []journaltest.ListedShip{{Omit: []string{"ShipType"}}}}.Line(),
			"remote ship without an id":    journaltest.StoredShips{ShipsRemote: []journaltest.ListedShip{{Omit: []string{"ShipID"}}}}.Line(),
			"remote ship without a type":   journaltest.StoredShips{ShipsRemote: []journaltest.ListedShip{{InTransit: true, Omit: []string{"ShipType"}}}}.Line(),
			"stored module without a code": journaltest.StoredModules{Items: []journaltest.ListedModule{{StorageSlot: 1, Omit: []string{"Name"}}}}.Line(),
			"null ship":                    `{ "timestamp":"2026-12-01T18:00:00Z", "event":"StoredShips", "ShipsHere":[ null ], "ShipsRemote":[] }`,
			"null module":                  `{ "timestamp":"2026-12-01T18:00:00Z", "event":"StoredModules", "Items":[ null ] }`,
		} {
			if events, _, ok := decodeLine([]byte(line)); ok || events != nil {
				t.Errorf("%s: kept, want the line dropped", name)
			}
		}
	})

	t.Run("less_is_good_as_a_number_or_a_bool", func(t *testing.T) {
		yes, no := commander.Some(true), commander.Some(false)
		for value, want := range map[string]commander.Opt[bool]{
			"1": yes, "0": no, "true": yes, "false": no, "null": {},
		} {
			line := `{ "timestamp":"2026-12-01T18:00:00Z", "event":"EngineerCraft", "Slot":"FrameShiftDrive", "Module":"int_hyperdrive_size5_class5", ` +
				`"Modifiers":[ { "Label":"Mass", "Value":1.5, "OriginalValue":1.0, "LessIsGood":` + value + ` } ] }`
			if got := decodeOne(t, line).(commander.ModuleEngineered).Engineering.Modifiers.Value[0].LessIsGood; got != want {
				t.Errorf("LessIsGood %s = %+v, want %+v", value, got, want)
			}
		}
		for _, value := range []string{"2", "-1", "0.5", `"1"`, "[]"} {
			line := `{ "timestamp":"2026-12-01T18:00:00Z", "event":"EngineerCraft", "Slot":"FrameShiftDrive", "Module":"int_hyperdrive_size5_class5", ` +
				`"Modifiers":[ { "Label":"Mass", "LessIsGood":` + value + ` } ] }`
			if _, _, ok := decodeLine([]byte(line)); ok {
				t.Errorf("LessIsGood %s was kept, want the line dropped as a value of the wrong type", value)
			}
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

	t.Run("trade_lines_with_their_required_keys_alone", func(t *testing.T) {
		buy := decodeOne(t, journaltest.MarketBuy{Omit: []string{"MarketID", "Unread_Text", "Unread_Nested"}}.Line()).(commander.CommodityBought)
		if buy.MarketID.Given || buy.Name.Given || buy.Code != journaltest.DefaultCommodity || buy.Total != journaltest.DefaultBuyTotal {
			t.Errorf("a purchase with its required keys alone = %+v", buy)
		}
		sale := decodeOne(t, journaltest.MarketSell{Omit: []string{"MarketID", "Unread_Text", "Unread_Nested"}}.Line()).(commander.CommoditySold)
		if sale.MarketID.Given || sale.Name.Given || sale.BlackMarket.Given || sale.Stolen.Given || sale.Illegal.Given ||
			sale.AvgPricePaid != journaltest.DefaultAvgPricePaid || sale.Total != journaltest.DefaultSellTotal {
			t.Errorf("a sale with its required keys alone = %+v", sale)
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
		// A crime against the player, which can name another player.
		"CrimeVictim",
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
		if name, ok := eventName([]byte(line)); !ok || name != journaltest.EventOf(event) {
			t.Errorf("the %s builder writes a line whose event is %q", event, name)
			continue
		}
		if event == "Fileheader" {
			if h, ok := decodeHeader([]byte(line)); !ok || !h.Known || h.Started != journaltest.DefaultTime {
				t.Errorf("the Fileheader builder's line gives header %+v, ok=%v", h, ok)
			}
			continue
		}
		// One event for each line, but a roll, which also spends its
		// ingredients, a synthesis, which also says what it spent, and a
		// completed mission, which also rewards materials.
		want := 1
		if event == "EngineerCraft" || event == "Synthesis" || event == "MissionCompleted" {
			want = 2
		}
		events, known, ok := decodeLine([]byte(line))
		if !known || !ok || len(events) != want {
			t.Errorf("the %s builder's line: known=%v ok=%v events=%d, want true true %d", event, known, ok, len(events), want)
			continue
		}
		for _, e := range events {
			if e.When() != journaltest.DefaultTime {
				t.Errorf("the %s builder's line gives the time %v, want %v", event, e.When(), journaltest.DefaultTime)
			}
		}
	}
	for event := range decoders {
		if !slices.ContainsFunc(slices.Collect(maps.Keys(builders)), func(k string) bool { return journaltest.EventOf(k) == event }) {
			t.Errorf("the decoder table has a row for %s and journaltest has no builder for it", event)
		}
	}
	// Each form of an event of more than one form has its own builder.
	for _, form := range []string{journaltest.EveryEngineerList, journaltest.EveryEngineerUpdate} {
		if _, ok := builders[form]; !ok {
			t.Errorf("journaltest has no builder for %s", form)
		}
	}
}

// mayChangeNothing are the lines that, decoded, can give no event: a line
// of one of them that names no material holds nothing a rule uses.
var mayChangeNothing = map[string]bool{
	"EngineerContribution": true, "Synthesis": true, "TechnologyBroker": true, "MissionCompleted": true,
}

// FuzzDecodeLine checks that no line, however malformed, makes decoding
// panic, and that what it returns is consistent: an unknown line gives no
// event and is not dropped, a dropped line gives no event, and a decoded
// line gives at least one, but a line of mayChangeNothing, which may give
// none.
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
		journaltest.Loadout{Modules: []journaltest.Module{
			{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size5_class5", Engineering: &journaltest.Engineering{
				BlueprintID: journaltest.FSDLongRangeGrade5, ExperimentalEffect: "special_fsd_heavy", ExperimentalEffectLocalised: "Mass Manager",
				Modifiers: []journaltest.Modifier{{Label: "Mass", Value: 1}, {Label: "WeaponMode", ValueStr: "$WeaponMode_PulseContinuous;"}},
			}},
			{Slot: "PowerPlant", Item: "int_powerplant_size2_class1", Off: true},
		}}.Line(),
		journaltest.EngineerCraft{Engineering: journaltest.Engineering{Modifiers: []journaltest.Modifier{{Label: "CabinClass", ValueStr: "Economy"}}}}.Line(),
		journaltest.MassModuleStore{Items: []journaltest.StoredModule{}}.Line(),
		journaltest.ModuleSwap{ToItem: journaltest.DefaultWeapon, Omit: []string{"FromItem"}}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Loadout", "Ship":"sidewinder", "ShipID":1, "Modules":[ null, {"Slot":1} ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Loadout", "Ship":"sidewinder", "ShipID":1, "FuelCapacity":2.0, "Modules":{} }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Loadout", "Ship":"sidewinder", "ShipID":1, "Rebuy":"x", "Modules":[ { "Slot":"A", "Item":"b", "AmmoInClip":1.5, "AmmoInHopper":-3 } ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Loadout", "Ship":"sidewinder", "ShipID":1, "Rebuy":12, "Modules":[ { "Slot":"A", "Item":"b", "AmmoInClip":0, "AmmoInHopper":1e3 } ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Loadout", "Ship":"sidewinder", "ShipID":1, "Modules":[ { "Slot":"A", "Item":"b", "Engineering":{ "Modifiers":[ { "Label":"x", "LessIsGood":2 } ] } } ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"EngineerCraft", "Slot":"FrameShiftDrive", "Module":"int_hyperdrive_size5_class5", "Modifiers":null, "Level":"5" }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"MassModuleStore", "Items":[ { "Slot":"A", "Name":"b", "Quality":"high" } ] }`,
		`{ "event":"Docked", "StationName":{"a":[1,2]} }`,
		`{ "timestamp":"yesterday", "event":"PowerplayRank", "Power":"Made Up Power", "Rank":4 }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"PowerplayMerits", "MeritsGained":"50", "TotalMerits":[] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Powerplay", "Power":null, "Rank":{}, "TimePledged":-1 }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"PowerplayDefect", "FromPower":1, "ToPower":null }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"PowerplayLeave", "Power":[ "Made Up Power" ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Reputation", "Empire":"high", "Federation":1e400, "Alliance":null }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"FSDJump", "StarSystem":"Sol", "SystemAddress":1, "PowerplayState":7, ` +
			`"Factions":{}, "Conflicts":[ null ], "SystemFaction":"Made Up Faction", "SystemAllegiance":[] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Location", "StarSystem":"Sol", "SystemAddress":1, "PowerplayState":"Unoccupied", ` +
			`"Powers":[ null ], "PowerplayConflictProgress":[ { "ConflictProgress":"far" } ], "Factions":[ { "Name":"A", "ActiveStates":[ null, { "State":3 } ] } ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"CarrierJump", "StarSystem":"Sol", "SystemAddress":1, ` +
			`"Conflicts":[ { "Faction1":{ "Name":"A", "WonDays":1.5 }, "Faction2":null } ], "PowerplayStateControlProgress":4294967295.5 }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"FSDJump", "StarSystem":7, "SystemAddress":1, "PowerplayState":"Exploited" }`,
		journaltest.Materials{Raw: []journaltest.Material{}, Manufactured: []journaltest.Material{}, Encoded: []journaltest.Material{}}.Line(),
		journaltest.EngineerCraft{Ingredients: []journaltest.Material{}}.Line(),
		journaltest.EngineerContribution{Type: "Credits", Omit: []string{"Material"}}.Line(),
		journaltest.MissionCompleted{Omit: []string{"MaterialsReward"}}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Materials", "Raw":[ {"Name":"iron"} ], "Manufactured":[], "Encoded":[] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"MaterialTrade", "Paid":{ "Material":"iron", "Quantity":"6" }, "Received":null }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"EngineerCraft", "Slot":"A", "Module":"b", "Ingredients":[ null, {"Count":-1} ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Synthesis", "Materials":{ "Name":"iron" } }`,
		journaltest.Cargo{Omit: []string{"Inventory"}}.Line(),
		journaltest.Cargo{Inventory: []journaltest.CargoItem{{Name: "painite", Count: 2, Stolen: true, MissionID: math.MaxUint64}}}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Cargo", "Inventory":[ { "Name":"gold", "Count":1, "Stolen":-2 }, null ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Cargo", "Vessel":7, "Inventory":{ "Name":"gold" } }`,
		`{}`, `[]`, `null`, ``,
	} {
		f.Add(seed)
	}
	for _, seed := range []string{
		journaltest.EngineerProgress{Engineers: []journaltest.EngineerEntry{}}.Line(),
		journaltest.EngineerProgress{Engineers: []journaltest.EngineerEntry{{EngineerID: math.MaxUint64, Progress: "Barred"}}}.Line(),
		journaltest.EngineerProgress{Engineers: []journaltest.EngineerEntry{{Engineer: "Made Up", EngineerID: 1, Omit: []string{"EngineerID"}}}}.Line(),
		journaltest.EngineerProgress{Engineers: []journaltest.EngineerEntry{{EngineerID: 300100, Rank: "3", RankProgress: 62.5}}}.Line(),
		journaltest.EngineerUpdate{Omit: []string{"Engineer"}}.Line(),
		journaltest.EngineerUpdate{Rank: -1, RankProgress: 1000}.Line(),
		journaltest.EngineerUpdate{EngineerID: math.MaxUint64, Progress: "MadeUp", Rank: 5, RankProgress: 0}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"EngineerProgress", "Engineers":[ null, { "EngineerID":300100 } ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"EngineerProgress", "Engineers":{ "EngineerID":300100 } }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"EngineerProgress", "Engineers":null, "EngineerID":300100, "Rank":2 }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"EngineerProgress", "EngineerID":-300100, "Progress":7 }`,
	} {
		f.Add(seed)
	}
	for _, seed := range []string{
		journaltest.Rank{Omit: []string{"Combat", "Trade", "Explore", "Soldier", "Exobiologist", "Empire", "Federation", "CQC"}}.Line(),
		journaltest.Progress{Percent: journaltest.Ladders{Combat: 100, Trade: -1}}.Line(),
		journaltest.Promotion{Ladder: "Soldier", Rank: 13}.Line(),
		journaltest.Promotion{Ladder: "Powerplay", Rank: 2}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Rank", "Combat":"3", "Trade":5.5 }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Progress", "Combat":41.5, "CQC":null }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Promotion", "Combat":[ 4 ], "Empire":{} }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Promotion" }`,
	} {
		f.Add(seed)
	}
	for _, seed := range []string{
		journaltest.Missions{Active: []journaltest.ListedMission{{MissionID: math.MaxUint64, Expires: -1}}}.Line(),
		journaltest.Missions{Failed: []journaltest.ListedMission{{Omit: []string{"MissionID"}}}}.Line(),
		journaltest.Missions{Omit: []string{"Complete"}}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Missions", "Active":[ null ], "Failed":{}, "Complete":"none" }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Missions", "Active":[ { "MissionID":-1, "Expires":1.5 } ], "Failed":[], "Complete":[] }`,
		journaltest.MissionAccepted{MissionID: math.MaxUint64, Target: "Made Up Target", KillCount: 5}.Line(),
		journaltest.MissionAccepted{Omit: []string{"Expiry", "Reward", "Commodity", "Count"}}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"MissionAccepted", "MissionID":1, "Expiry":"soon", "Reward":"lots" }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"MissionAccepted", "MissionID":1.5, "Wing":"yes" }`,
		journaltest.MissionCompleted{Omit: []string{"MissionID", "MaterialsReward"}}.Line(),
		journaltest.MissionCompleted{MissionID: math.MaxUint64, MaterialsReward: []journaltest.Material{}}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"MissionCompleted", "MissionID":"7" }`,
		journaltest.MissionFailed{MissionID: math.MaxUint64}.Line(),
		journaltest.MissionAbandoned{Omit: []string{"MissionID"}}.Line(),
		journaltest.MissionRedirected{Omit: []string{"NewDestinationStation", "NewDestinationSystem"}}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"MissionRedirected", "MissionID":1, "NewDestinationSystem":[] }`,
		journaltest.CargoDepot{ItemsCollected: -1, ItemsDelivered: 1000}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"CargoDepot", "MissionID":1, "ItemsCollected":2.5 }`,
	} {
		f.Add(seed)
	}
	for _, seed := range []string{
		journaltest.Bounty{Rewards: []journaltest.BountyReward{}}.Line(),
		journaltest.Bounty{Rewards: []journaltest.BountyReward{{Faction: "Made Up", Reward: -1}, {Omit: []string{"Reward"}}}}.Line(),
		journaltest.Bounty{Omit: []string{"Rewards"}}.Line(),
		journaltest.FactionBounty{Reward: math.MaxInt64, Omit: []string{"Faction"}}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Bounty", "Rewards":[ null, { "Faction":7, "Reward":"10" } ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Bounty", "Rewards":{ "Faction":"Made Up" }, "Reward":5 }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Bounty", "Faction":null, "Reward":1.5 }`,
		journaltest.FactionKillBond{Reward: -20000, Omit: []string{"AwardingFaction"}}.Line(),
		journaltest.CapShipBond{Omit: []string{"Reward"}}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"CapShipBond", "Reward":"lots", "AwardingFaction":[] }`,
		journaltest.RedeemVoucher{Factions: []journaltest.RedeemedFaction{}, BrokerPercentage: 100}.Line(),
		journaltest.RedeemVoucher{Type: "codex", Amount: 1, Omit: []string{"Faction"}}.Line(),
		journaltest.RedeemVoucher{Factions: []journaltest.RedeemedFaction{{Faction: "Made Up", Omit: []string{"Amount"}}}}.Line(),
		journaltest.RedeemVoucher{BrokerPercentage: -25}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"RedeemVoucher", "Type":"bounty", "Amount":5, "Factions":[ null ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"RedeemVoucher", "Type":3, "Amount":5, "BrokerPercentage":"25" }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"RedeemVoucher", "Type":"CombatBond", "Amount":5, "Faction":{}, "Factions":"none" }`,
	} {
		f.Add(seed)
	}
	for _, seed := range []string{
		journaltest.StoredShips{ShipsHere: []journaltest.ListedShip{}, ShipsRemote: []journaltest.ListedShip{}}.Line(),
		journaltest.StoredShips{
			ShipsHere:   []journaltest.ListedShip{{ShipID: math.MaxUint64, Value: -1, Omit: []string{"Hot"}}},
			ShipsRemote: []journaltest.ListedShip{{InTransit: true, TransferTime: -1}, {ShipMarketID: math.MaxUint64, TransferPrice: math.MaxInt64}},
		}.Line(),
		journaltest.StoredShips{ShipsRemote: []journaltest.ListedShip{{Omit: []string{"ShipType"}}}}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"StoredShips", "ShipsHere":[ null ], "ShipsRemote":{} }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"StoredShips", "ShipsHere":[ { "ShipID":1.5, "ShipType":7 } ], "ShipsRemote":[] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"StoredShips", "ShipsHere":[], "ShipsRemote":[ { "ShipID":1, "ShipType":"asp", "InTransit":"yes", "TransferTime":2.5 } ] }`,
		journaltest.StoredModules{Items: []journaltest.ListedModule{}}.Line(),
		journaltest.StoredModules{Items: []journaltest.ListedModule{
			{StorageSlot: -1, InTransit: true, Engineering: journaltest.StoredEngineering{Blueprint: "FSD_LongRange", Level: 9, Quality: -1}},
			{MarketID: math.MaxUint64, TransferCost: math.MaxInt64, Omit: []string{"StorageSlot"}},
		}}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"StoredModules", "Items":[ { "Name":"b", "StorageSlot":"3", "InTransit":"yes" } ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"StoredModules", "Items":{ "Name":"b" }, "MarketID":-1 }`,
		journaltest.ShipyardSwap{SellOld: true, OldShipID: math.MaxUint64}.Line(),
		journaltest.ShipyardBuy{Omit: []string{"StoreOldShip", "StoreShipID", "MarketID"}}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"ShipyardBuy", "ShipType":"asp", "StoreShipID":-1, "SellShipID":"2" }`,
		journaltest.ShipyardSell{SellShipID: math.MaxUint64}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"ShipyardSell", "SellShipID":"5" }`,
		journaltest.SellShipOnRebuy{SellShipID: math.MaxUint64}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"SellShipOnRebuy", "SellShipID":5 }`,
		journaltest.ShipyardTransfer{TransferTime: -1}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"ShipyardTransfer", "ShipID":1, "TransferTime":1.5 }`,
		journaltest.ShipRedeemed{NewShipID: math.MaxUint64, Omit: []string{"ShipType_Localised"}}.Line(),
		journaltest.ModuleSellRemote{StorageSlot: -1}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"ModuleSellRemote", "StorageSlot":null, "SellItem":[] }`,
		journaltest.FetchRemoteModule{StorageSlot: math.MaxInt32, TransferTime: math.MaxInt64}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"FetchRemoteModule", "StorageSlot":2, "StoredItem":"b", "TransferTime":"soon" }`,
		journaltest.ModuleBuyAndStore{MarketID: math.MaxUint64}.Line(),
	} {
		f.Add(seed)
	}
	for _, seed := range []string{
		journaltest.FSSSignalDiscovered{SystemAddress: uint64(math.MaxUint64), SignalType: journaltest.FleetCarrierSignal,
			SignalName: journaltest.MadeUpFleetCarrier, IsStation: true}.Line(),
		journaltest.FSSSignalDiscovered{SignalType: "MadeUpType", SignalName: journaltest.MadeUpSquadronCarrier, IsStation: false}.Line(),
		journaltest.FSSSignalDiscovered{SystemAddress: -1, ThreatLevel: 2.5, TimeRemaining: "54", Omit: []string{"SignalType"}}.Line(),
		journaltest.FSSSignalDiscovered{SignalName: journaltest.Empty, SignalNameLocalised: journaltest.Empty, SignalType: journaltest.Empty,
			SpawningState: journaltest.Empty, SpawningFaction: " ", TimeRemaining: 1e300}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"FSSSignalDiscovered", "SystemAddress":"1", "SignalType":7, "SignalName":[], ` +
			`"SignalName_Localised":{}, "USSType":null, "ThreatLevel":"high", "TimeRemaining":[ 1 ], "SpawningPower":3 }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"FSSSignalDiscovered", "SignalType":"Combat", "SignalName":"$Warzone_PointRace_Low:#index=1;" }`,
		`{ "timestamp":"yesterday", "event":"FSSSignalDiscovered", "SignalType":"USS" }`,
		`{ "event":"FSSSignalDiscovered", "SignalType":"USS", "SignalName":"x" }`,
	} {
		f.Add(seed)
	}
	for _, seed := range []string{
		journaltest.CommitCrime{Fine: math.MaxInt64, Bounty: math.MinInt64}.Line(),
		journaltest.CommitCrime{Faction: journaltest.Empty, Jurisdictions: []journaltest.Jurisdiction{}}.Line(),
		journaltest.CommitCrime{Faction: "$faction_;", Jurisdictions: []journaltest.Jurisdiction{
			{Type: "MadeUpType", Name: "Made Up", Fine: "1", Bounty: 1.5, Confirmed: 0},
			{Type: "power", Name: journaltest.Empty, NameLocalised: " ", ConfirmedFine: []int{}},
		}}.Line(),
		journaltest.CrimeConfirm{Jurisdictions: []journaltest.Jurisdiction{{Omit: []string{"Type", "Name"}}}}.Line(),
		journaltest.CrimeBountyPayoff{WasGlobalPayoff: true, MaxTierPaidOff: "high", Omit: []string{"Jurisdictions"}}.Line(),
		journaltest.Surrender{Jurisdictions: []journaltest.Jurisdiction{{Type: journaltest.Empty}}}.Line(),
		journaltest.PayFines{AllFines: "yes", Faction: journaltest.Empty, BrokerPercentage: -1}.Line(),
		journaltest.PayBounties{Omit: []string{"AllFines", "Amount"}}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"CommitCrime", "Faction":7, "Fine":"500", "Bounty":1.5, "Jurisdictions":{} }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"CommitCrime", "Jurisdictions":[ null, 1, "x", [], { "Type":"Faction", "Name":[], "Name_Localised":3 } ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"CrimeConfirm", "Jurisdictions":null }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"CrimeBountyPayoff", "Jurisdictions":[ { "Type":"Power", "Bounty":1e400 } ] }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"PayBounties", "AllFines":null, "Faction":{} }`,
		`{ "timestamp":"yesterday", "event":"Surrender", "Jurisdictions":[] }`,
		`{ "event":"PayFines", "AllFines":true }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Statistics", "Crime":{ "Notoriety":3 } }`,
	} {
		f.Add(seed)
	}
	for _, seed := range []string{
		journaltest.MarketBuy{MarketID: math.MaxUint64, Count: int64(math.MaxInt64), BuyPrice: int64(math.MinInt64), TotalCost: -1}.Line(),
		journaltest.MarketBuy{Type: " ", TypeLocalised: 7}.Line(),
		journaltest.MarketBuy{Count: 1.5, BuyPrice: "300"}.Line(),
		journaltest.MarketSell{AvgPricePaid: 0, StolenGoods: "yes", IllegalGoods: 1, BlackMarket: false}.Line(),
		journaltest.MarketSell{Type: journaltest.Empty, TypeLocalised: " ", BlackMarket: []bool{true}}.Line(),
		journaltest.Docked{StationGovernment: 7, StationGovernmentLocalised: []string{"x"}}.Line(),
		journaltest.Location{Docked: true, StationGovernment: "$government_Anarchy;", StationGovernmentLocalised: " "}.Line(),
		journaltest.CarrierJump{Docked: true, StationGovernment: map[string]any{}, StationGovernmentLocalised: "Made Up"}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"MarketSell", "Type":"gold", "Count":1, "SellPrice":1, "TotalSale":1, "AvgPricePaid":1e400 }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"MarketBuy", "MarketID":"1", "Type":"gold", "Count":1, "BuyPrice":1, "TotalCost":1 }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"MarketSell", "Type":null, "Count":null }`,
		`{ "timestamp":"yesterday", "event":"MarketBuy", "Type":"gold", "Count":1, "BuyPrice":1, "TotalCost":1 }`,
	} {
		f.Add(seed)
	}
	for _, seed := range []string{
		journaltest.Statistics{Sections: []journaltest.StatisticsSection{}}.Line(),
		journaltest.Statistics{Sections: []journaltest.StatisticsSection{{Name: " "}, {Name: "Crime"}, {Name: "Crime"}}}.Line(),
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Statistics", "Crime":{ "a":null, "b":-0, "c":1e400, "d":-1e-400, "":1, "e":{ "f":[ 1 ] } } }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Statistics", "Crime":{ "a":9007199254740991, "b":9007199254740991.0000001, "c":9.007199254740991e15 } }`,
		`{ "timestamp":"2026-12-01T18:00:00Z", "event":"Statistics", "Crime":null, "Trading":[ { "a":1 } ], "Mining":7, "":{} }`,
		`{ "timestamp":null, "event":"Statistics", "Crime":{} }`,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, line string) {
		events, known, ok := decodeLine([]byte(line))
		name, _ := eventName([]byte(line))
		switch {
		case !known && (!ok || events != nil):
			t.Fatalf("an unknown line gave %d events, ok=%v", len(events), ok)
		case known && !ok && events != nil:
			t.Fatalf("a dropped line gave %d events", len(events))
		case known && ok && len(events) == 0 && !mayChangeNothing[name]:
			t.Fatalf("a decoded line gave no event")
		}
		for _, e := range events {
			if e == nil {
				t.Fatalf("a decoded line gave a nil event")
			}
			_ = e.When()
		}
		if roll, isRoll := firstRoll(events); isRoll && !rollSpendsItsIngredients(roll, events[1:]) {
			t.Fatalf("a roll's ingredients and what its line spent disagree: %d ingredients, %d other events", len(roll.Ingredients), len(events)-1)
		}
		if name == "Synthesis" && known && ok && !synthesisSpendsWhatItSays(events) {
			t.Fatalf("a synthesis gave %d events, not what it spent and the same materials as a Synthesised", len(events))
		}
	})
}

// firstRoll returns the first event when it is a roll.
func firstRoll(events []commander.Event) (commander.ModuleEngineered, bool) {
	if len(events) == 0 {
		return commander.ModuleEngineered{}, false
	}
	roll, ok := events[0].(commander.ModuleEngineered)
	return roll, ok
}

// synthesisSpendsWhatItSays says whether the events of a Synthesis line are
// none, or a MaterialsChanged that spends exactly the materials of the
// Synthesised that follows it, in their order and at its time: so that a
// replay may read what a synthesis spent through the Synthesised alone.
func synthesisSpendsWhatItSays(events []commander.Event) bool {
	if len(events) == 0 {
		return true
	}
	if len(events) != 2 {
		return false
	}
	spent, isSpend := events[0].(commander.MaterialsChanged)
	said, isSynthesis := events[1].(commander.Synthesised)
	if !isSpend || !isSynthesis || !spent.At.Equal(said.At) || len(said.Materials) == 0 || len(spent.Changes) != len(said.Materials) {
		return false
	}
	for i, m := range said.Materials {
		if spent.Changes[i] != (commander.MaterialAmount{Name: m.Name, Count: -m.Count}) {
			return false
		}
	}
	return true
}

// rollSpendsItsIngredients says whether the events a roll's line gave after
// it are one MaterialsChanged that spends exactly the roll's ingredients, in
// their order, or none when it has none: so that a replay may pair a roll
// with what it spent through the roll alone.
func rollSpendsItsIngredients(roll commander.ModuleEngineered, rest []commander.Event) bool {
	if len(roll.Ingredients) == 0 {
		return len(rest) == 0
	}
	if len(rest) != 1 {
		return false
	}
	spent, ok := rest[0].(commander.MaterialsChanged)
	if !ok || !spent.At.Equal(roll.At) || len(spent.Changes) != len(roll.Ingredients) {
		return false
	}
	for i, m := range roll.Ingredients {
		if spent.Changes[i] != (commander.MaterialAmount{Name: m.Name, Count: -m.Count}) {
			return false
		}
	}
	return true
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
