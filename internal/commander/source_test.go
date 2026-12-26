package commander_test

import (
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// TestEveryEventCarriesItsTime checks that each event of the table returns
// its line's time through the Event interface.
func TestEveryEventCarriesItsTime(t *testing.T) {
	at := time.Date(3312, time.December, 1, 23, 36, 54, 0, time.UTC)
	s := commander.Stamp{At: at}
	events := []commander.Event{
		commander.Login{Stamp: s},
		commander.GameLoaded{Stamp: s},
		commander.Located{Stamp: s},
		commander.Jumped{Stamp: s},
		commander.CarrierJumped{Stamp: s},
		commander.Docked{Stamp: s},
		commander.Undocked{Stamp: s},
		commander.SupercruiseEntered{Stamp: s},
		commander.SupercruiseLeft{Stamp: s},
		commander.BodyApproached{Stamp: s},
		commander.BodyLeft{Stamp: s},
		commander.TouchedDown{Stamp: s},
		commander.LiftedOff{Stamp: s},
		commander.Boarded{Stamp: s},
		commander.Disembarked{Stamp: s},
		commander.Died{Stamp: s},
		commander.Resurrected{Stamp: s},
		commander.GameClosed{Stamp: s},
		commander.PledgeListed{Stamp: s},
		commander.PledgeJoined{Stamp: s},
		commander.PledgeLeft{Stamp: s},
		commander.PledgeDefected{Stamp: s},
		commander.MeritsGained{Stamp: s},
		commander.PowerplayRankChanged{Stamp: s},
		commander.ReputationListed{Stamp: s},
		commander.LoginListsArrived{Stamp: s},
		commander.ShipSeen{Stamp: s},
		commander.ShipSwitched{Stamp: s},
		commander.ShipRenamed{Stamp: s},
		commander.ModuleEngineered{Stamp: s},
		commander.ModuleBought{Stamp: s},
		commander.ModuleSold{Stamp: s},
		commander.ModulesSwapped{Stamp: s},
		commander.ModuleStored{Stamp: s},
		commander.ModulesStored{Stamp: s},
		commander.ModuleRetrieved{Stamp: s},
		commander.StoredShipsListed{Stamp: s},
		commander.StoredModulesListed{Stamp: s},
		commander.ShipBought{Stamp: s},
		commander.ShipSold{Stamp: s},
		commander.ShipTransferStarted{Stamp: s},
		commander.ShipRedeemed{Stamp: s},
		commander.StoredModuleSold{Stamp: s},
		commander.StoredModuleFetched{Stamp: s},
		commander.ModuleBoughtIntoStorage{Stamp: s},
		commander.MaterialsListed{Stamp: s},
		commander.MaterialsChanged{Stamp: s},
		commander.Synthesised{Stamp: s},
		commander.CargoListed{Stamp: s},
		commander.SignalDiscovered{Stamp: s},
		commander.CrimeCommitted{Stamp: s},
		commander.CrimePaid{Stamp: s},
		commander.CrimeRecorded{Stamp: s},
		commander.CommodityBought{Stamp: s},
		commander.CommoditySold{Stamp: s},
		commander.OrganicScanned{Stamp: s},
		commander.OrganicDataSold{Stamp: s},
		commander.SurfaceSignalsFound{Stamp: s},
		commander.StatisticsListed{Stamp: s},
	}
	for _, e := range events {
		if !e.When().Equal(at) {
			t.Errorf("%T.When() = %v, want %v", e, e.When(), at)
		}
	}
}

func TestOpt(t *testing.T) {
	var absent commander.Opt[commander.MarketID]
	if absent.Given || absent.Value != 0 {
		t.Errorf("zero Opt = %+v, want not given", absent)
	}
	// An id above 2^53 survives as it is.
	const id = commander.MarketID(1<<53 + 1)
	if got := commander.Some(id); !got.Given || got.Value != id {
		t.Errorf("Some(%d) = %+v", id, got)
	}
	if got := commander.Some(false); !got.Given || got.Value {
		t.Errorf("Some(false) = %+v, want a given false", got)
	}
}

func TestSideState(t *testing.T) {
	var zero commander.SideFile[commander.Status]
	if zero.State != commander.SideAbsent {
		t.Errorf("a zero SideFile is %v, want absent", zero.State)
	}
	for state, want := range map[commander.SideState]string{
		commander.SideAbsent:    "absent",
		commander.SidePresent:   "present",
		commander.SideNotReady:  "not ready",
		commander.SideUnusable:  "unusable",
		commander.SideState(99): "unknown side file state",
	} {
		if got := state.String(); got != want {
			t.Errorf("SideState(%d).String() = %q, want %q", int(state), got, want)
		}
	}
}
