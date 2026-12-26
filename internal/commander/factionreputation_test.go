package commander

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The tests of the reputation with minor factions. Mother Gaia is of the
// game's own story; every other faction and every figure is made up.

const (
	party  = "Made Up Party"
	union  = "Made Up Union"
	guild  = "Made Up Guild"
	league = "Made Up League"
)

// reputed returns a faction of a place line with the player's reputation.
func reputed(name string, reputation float64) Faction {
	return Faction{Name: name, Influence: Some(0.1), Reputation: Some(reputation)}
}

// factionsWith returns the politics of a place line with its factions alone.
func factionsWith(fs ...Faction) Politics {
	return Politics{FactionsPart: PartGiven, Factions: fs}
}

// factionsOfState returns the reputations of a State with a login of the
// default commander, then each event in order, for the names given.
func factionsOfState(events []Event, names ...string) FactionReputations {
	return withMaterials(events...).FactionReputation(FactionReputationQuery{Factions: names})
}

// factionsFrom asks a Tracker for FactionReputation, for the names given, and
// fails the test on an error.
func factionsFrom(t *testing.T, tr *Tracker, names ...string) FactionReputationView {
	t.Helper()
	v, err := tr.FactionReputation(t.Context(), FactionReputationQuery{Factions: names})
	if err != nil {
		t.Fatalf("FactionReputation: %v", err)
	}
	return v
}

// lastFigure returns a FactionRecord of a line at a time.
func lastFigure(name string, reputation float64, system string, minutes int) FactionRecord {
	return FactionRecord{Faction: name, Reputation: reputation, System: system, SeenAt: at(minutes)}
}

// wantRecords checks the records of an answer, in order.
func wantRecords(t *testing.T, got FactionReputations, want ...FactionRecord) {
	t.Helper()
	if got.Known != KnownYes || !slices.Equal(got.Records, want) {
		t.Errorf("known %v, the records are\n%+v\nwant\n%+v", got.Known, got.Records, want)
	}
}

func TestFactionReputationRecord(t *testing.T) {
	t.Run("each_place_line_feeds_it", func(t *testing.T) {
		p := factionsWith(reputed(gaia, 12.5))
		for name, e := range map[string]Event{
			"Located":       locatedWith(1, "Sol", p),
			"Jumped":        jumpedWith(1, "Sol", p),
			"CarrierJumped": CarrierJumped{Stamp: st(1), System: "Sol", Politics: p},
		} {
			t.Run(name, func(t *testing.T) {
				s := withMaterials(e)
				got := s.FactionReputation(FactionReputationQuery{})
				wantRecords(t, got, lastFigure(gaia, 12.5, "Sol", 1))
				// The politics of the system give the same figure.
				if here := s.Politics().Factions; len(here) != 1 || here[0].Reputation != Some(got.Records[0].Reputation) {
					t.Errorf("the politics of the system give %+v", here)
				}
			})
		}
	})
	t.Run("the_newest_figure_whichever_system", func(t *testing.T) {
		wantRecords(t, factionsOfState([]Event{
			locatedWith(1, "Sol", factionsWith(reputed(gaia, 12.5), reputed(party, 30))),
			jumpedWith(5, "Alpha Centauri", factionsWith(reputed(gaia, 7.25), reputed(union, 1))),
		}), lastFigure(party, 30, "Sol", 1), lastFigure(gaia, 7.25, "Alpha Centauri", 5), lastFigure(union, 1, "Alpha Centauri", 5))
		// Down to 0 is a figure like any other.
		got := factionsOfState([]Event{
			locatedWith(1, "Sol", factionsWith(reputed(gaia, 12.5))),
			jumpedWith(5, "Alpha Centauri", factionsWith(reputed(gaia, 0))),
		})
		if wantRecords(t, got); got.AtZero != 1 {
			t.Errorf("%d at 0, want the one that fell to it", got.AtZero)
		}
		// Of two entries of one name in a line the later counts, and one
		// whose name is blank is not kept.
		got = factionsOfState([]Event{locatedWith(1, "Sol", factionsWith(reputed(gaia, 1), reputed(gaia, 2),
			Faction{Name: gaia}, reputed("", 3), reputed("  ", 4)))})
		wantRecords(t, got, lastFigure(gaia, 2, "Sol", 1))
	})
	t.Run("no_figure_changes_nothing", func(t *testing.T) {
		s := withMaterials(locatedWith(1, "Sol", factionsWith(reputed(gaia, 12.5))),
			jumpedWith(5, "Alpha Centauri", factionsWith(Faction{Name: gaia, Influence: Some(0.5)}, Faction{Name: party})))
		got := s.FactionReputation(FactionReputationQuery{Factions: []string{gaia, party}})
		wantRecords(t, got, lastFigure(gaia, 12.5, "Sol", 1))
		if !slices.Equal(got.NotSeen, []string{party}) {
			t.Errorf("not seen: %q, want the faction listed with no figure", got.NotSeen)
		}
		if f := s.Politics().Factions; len(f) != 2 || f[0].Reputation.Given {
			t.Errorf("the politics of the system give a figure the line does not: %+v", f)
		}
	})
	t.Run("unreadable_factions_change_nothing", func(t *testing.T) {
		for _, part := range []Part{PartUnreadable, PartAbsent} {
			// An unreadable part holds no faction; one that did would not count.
			p := Politics{FactionsPart: part, Factions: []Faction{reputed(gaia, 99)}}
			wantRecords(t, factionsOfState([]Event{
				locatedWith(1, "Sol", factionsWith(reputed(gaia, 12.5))), jumpedWith(5, "Alpha Centauri", p),
			}), lastFigure(gaia, 12.5, "Sol", 1))
		}
	})
	t.Run("kept_by_commander", func(t *testing.T) {
		s := applied(locatedWith(0, "Sol", factionsWith(reputed(party, 1))),
			login(1, pilot, pilotFID), locatedWith(2, "Sol", factionsWith(reputed(gaia, 12.5))),
			login(3, other, otherFID), jumpedWith(4, "Achenar", factionsWith(reputed(gaia, -5))))
		wantRecords(t, s.FactionReputation(FactionReputationQuery{}), lastFigure(gaia, -5, "Achenar", 4))
		s.Apply(login(5, pilot, pilotFID))
		wantRecords(t, s.FactionReputation(FactionReputationQuery{}), lastFigure(gaia, 12.5, "Sol", 2))
	})
	t.Run("a_login_and_a_death_change_nothing", func(t *testing.T) {
		s := withMaterials(locatedWith(1, "Sol", factionsWith(reputed(gaia, 12.5), reputed(party, 0))))
		want := s.FactionReputation(FactionReputationQuery{})
		for _, e := range []Event{Died{Stamp: st(2)}, Resurrected{Stamp: st(3)}, ReputationListed{Stamp: st(4), Empire: Some(5.0)},
			GameClosed{Stamp: st(5)}, login(6, pilot, pilotFID), loadedShip(6, pilot, pilotFID, 1000), locatedIn(7, "Sol"),
			LoginListsArrived{Stamp: st(7)}, awarded(8, VoucherBounty, gaia, 100), fined(9, gaia, 100)} {
			s.Apply(e)
			if got := s.FactionReputation(FactionReputationQuery{}); !reflect.DeepEqual(got, want) {
				t.Fatalf("after a %T: %+v\nwant %+v", e, got, want)
			}
		}
	})
	t.Run("a_view_is_a_copy", func(t *testing.T) {
		tr := track(source(file(0, login(0, pilot, pilotFID), locatedWith(1, "Sol", factionsWith(reputed(gaia, 12.5))))))
		v := factionsFrom(t, tr)
		v.Factions.Records[0] = lastFigure("Changed", 99, "Changed", 9)
		wantRecords(t, factionsFrom(t, tr).Factions, lastFigure(gaia, 12.5, "Sol", 1))
	})
}

func TestFactionReputationQuery(t *testing.T) {
	// Two factions share a figure, one is below 0 and two are at 0.
	events := []Event{
		locatedWith(1, "Sol", factionsWith(reputed(union, 15), reputed(gaia, 80.5), reputed(party, -20), reputed(guild, 0))),
		jumpedWith(5, "Alpha Centauri", factionsWith(reputed(league, 15), reputed("Made Up Crew", 0))),
	}
	t.Run("highest_first_then_by_name", func(t *testing.T) {
		wantRecords(t, factionsOfState(events),
			lastFigure(gaia, 80.5, "Sol", 1), lastFigure(league, 15, "Alpha Centauri", 5), lastFigure(union, 15, "Sol", 1), lastFigure(party, -20, "Sol", 1))
		// The same order for names, whatever the order typed.
		wantRecords(t, factionsOfState(events, party, guild, union, league),
			lastFigure(league, 15, "Alpha Centauri", 5), lastFigure(union, 15, "Sol", 1), lastFigure(guild, 0, "Sol", 1), lastFigure(party, -20, "Sol", 1))
	})
	t.Run("at_zero_counted_and_left_out", func(t *testing.T) {
		for _, names := range [][]string{nil, {}, {" ", ""}} {
			got := factionsOfState(events, names...)
			if len(got.Records) != 4 || got.AtZero != 2 || got.NotSeen != nil {
				t.Errorf("names %q: %d records, %d at 0, not seen %v; want 4, 2 and nothing", names, len(got.Records), got.AtZero, got.NotSeen)
			}
		}
	})
	t.Run("a_named_faction_at_zero", func(t *testing.T) {
		got := factionsOfState(events, guild)
		wantRecords(t, got, lastFigure(guild, 0, "Sol", 1))
		if got.AtZero != 0 || got.NotSeen == nil || len(got.NotSeen) != 0 {
			t.Errorf("%d at 0 and not seen %v, want none and an empty list", got.AtZero, got.NotSeen)
		}
	})
	t.Run("not_seen_is_not_zero", func(t *testing.T) {
		names := []string{"  Made Up  Strangers ", gaia, "Mother Gaya"}
		typed := slices.Clone(names)
		got := factionsOfState(events, names...)
		wantRecords(t, got, lastFigure(gaia, 80.5, "Sol", 1))
		if !slices.Equal(got.NotSeen, []string{"Made Up  Strangers", "Mother Gaya"}) {
			t.Errorf("not seen: %q, want each name as typed, in that order", got.NotSeen)
		}
		if !slices.Equal(names, typed) {
			t.Errorf("the query was changed: %q", names)
		}
		got = factionsOfState(events, "Made Up Strangers")
		if wantRecords(t, got); got.AtZero != 0 || len(got.NotSeen) != 1 {
			t.Errorf("a faction never seen gives %+v", got)
		}
	})
	t.Run("case_and_spaces_only", func(t *testing.T) {
		for _, name := range []string{"mother gaia", " MOTHER \t Gaia "} {
			wantRecords(t, factionsOfState(events, name), lastFigure(gaia, 80.5, "Sol", 1))
		}
		for _, name := range []string{"MotherGaia", "mother_gaia", "Mother-Gaia", "Mother", "Mother Gaia."} {
			if got := factionsOfState(events, name); len(got.Records) != 0 || len(got.NotSeen) != 1 {
				t.Errorf("%q matches %+v, want none", name, got.Records)
			}
		}
		// A name matches every faction whose name differs in case alone.
		got := factionsOfState([]Event{locatedWith(1, "Sol", factionsWith(reputed("Made up party", 1), reputed(party, 2)))}, party)
		wantRecords(t, got, lastFigure(party, 2, "Sol", 1), lastFigure("Made up party", 1, "Sol", 1))
	})
	t.Run("a_name_typed_twice", func(t *testing.T) {
		got := factionsOfState(events, gaia, "MOTHER GAIA", "strangers", " Strangers ")
		wantRecords(t, got, lastFigure(gaia, 80.5, "Sol", 1))
		if !slices.Equal(got.NotSeen, []string{"strangers"}) {
			t.Errorf("not seen: %q, want the name once", got.NotSeen)
		}
	})
	t.Run("no_place_line", func(t *testing.T) {
		v := factionsFrom(t, track(source(file(0, login(0, pilot, pilotFID)))))
		if f := v.Factions; f.Known != KnownYes || f.Records == nil || len(f.Records) != 0 || f.AtZero != 0 ||
			!f.CountsFrom.Equal(t0) || f.CountsFromReason != CrimesCountFromOldestJournal {
			t.Errorf("a login with no place line gives %+v, want it known, with no faction", f)
		}
		v = factionsFrom(t, track(source(file(0, locatedWith(0, "Sol", factionsWith(reputed(gaia, 1)))))), gaia)
		if !reflect.DeepEqual(v.Factions, FactionReputations{Known: NotInJournals}) {
			t.Errorf("no login gives %+v, want nothing found", v.Factions)
		}
	})
	t.Run("bounds", func(t *testing.T) {
		if DefaultFactionReputationRows != 50 || MaxFactionReputationRows != 50 || MaxNamedFactions != 25 {
			t.Errorf("the bounds are %d, %d and %d, want 50, 50 and 25", DefaultFactionReputationRows, MaxFactionReputationRows, MaxNamedFactions)
		}
	})
}

func TestFactionReputationNeedsTheWholeLookBack(t *testing.T) {
	place := func(minutes int, system, faction string, reputation float64) Event {
		return jumpedWith(minutes, system, factionsWith(reputed(faction, reputation)))
	}
	t.Run("a_figure_in_the_oldest_file", func(t *testing.T) {
		src := source(
			file(-100, append(traderLogin(-100*1440), place(-100*1440+1, "Sol", gaia, 12.5))...),
			file(-10, traderLogin(-10*1440)...),
			file(0, append(session(0, pilot, pilotFID, "Achenar", 1000), place(5, "Alioth", party, 3))...),
		)
		v := factionsFrom(t, track(src), gaia)
		wantRecords(t, v.Factions, lastFigure(gaia, 12.5, "Sol", -100*1440+1))
		if v.Counts.FilesWalked != 3 || !v.Factions.CountsFrom.Equal(t0.AddDate(0, 0, -100)) || v.Factions.CountsFromReason != CrimesCountFromOldestJournal {
			t.Errorf("%d files walked, counting from %v, %v; want all 3 and the start of the oldest", v.Counts.FilesWalked, v.Factions.CountsFrom, v.Factions.CountsFromReason)
		}
		if n := src.statusCalls + src.modulePowerCalls + src.routeCalls + src.cargoCalls + src.marketCalls; n != 0 {
			t.Errorf("the question read a side file %d times", n)
		}
		if !v.TakenAt.Equal(t0.Add(24 * time.Hour)) {
			t.Errorf("taken at %v, want the Tracker's clock", v.TakenAt)
		}
	})
	t.Run("beyond_the_look_back", func(t *testing.T) {
		v := factionsFrom(t, track(source(
			file(-200, append(traderLogin(-200*1440), place(-200*1440+1, "Sol", gaia, 12.5))...),
			file(-170, append(traderLogin(-170*1440), place(-170*1440+1, "Achenar", party, 3))...),
			file(0, session(0, pilot, pilotFID, "Alioth", 1000)...),
		)), gaia, party)
		wantRecords(t, v.Factions, lastFigure(party, 3, "Achenar", -170*1440+1))
		if !slices.Equal(v.Factions.NotSeen, []string{gaia}) {
			t.Errorf("not seen: %q, want the faction met past the cap", v.Factions.NotSeen)
		}
		if !v.Factions.CountsFrom.Equal(t0.AddDate(0, 0, -170)) || v.Factions.CountsFromReason != CrimesCountFromLookBackLimit {
			t.Errorf("counts from %v, %v; want the start of the oldest file inside the cap", v.Factions.CountsFrom, v.Factions.CountsFromReason)
		}
	})
	t.Run("the_same_whatever_was_asked_before", func(t *testing.T) {
		folder := func() *fakeSource {
			return source(
				file(-2, append(traderLogin(-2880), place(-2879, "Sol", gaia, 12.5), place(-2870, "Achenar", party, 0))...),
				file(-1, append(traderLogin(-1440), place(-1439, "Alioth", gaia, 13), place(-1430, "Lave", union, -4))...),
				file(0, append(session(0, pilot, pilotFID, "Sol", 1000), place(5, "Alioth", league, 2))...),
			)
		}
		for _, names := range [][]string{nil, {gaia, party, guild}} {
			first := factionsFrom(t, track(folder()), names...).Factions
			if len(first.Records) < 2 {
				t.Fatalf("the folder's answer is thin: %+v; the test compares too little", first)
			}
			for question, ask := range map[string]func(*Tracker){
				"status":             func(tr *Tracker) { status(t, tr) },
				"place":              func(tr *Tracker) { _, _ = tr.Place(t.Context()) },
				"politics":           func(tr *Tracker) { _, _ = tr.Politics(t.Context()) },
				"trades":             func(tr *Tracker) { tradesFrom(t, tr) },
				"faction_reputation": func(tr *Tracker) { factionsFrom(t, tr, "strangers") },
			} {
				tr := track(folder())
				ask(tr)
				if got := factionsFrom(t, tr, names...).Factions; !reflect.DeepEqual(got, first) {
					t.Errorf("names %q after %s: %+v\nwant %+v, as when asked first", names, question, got, first)
				}
			}
		}
	})
}

// TestFactionReputationWarnsOfANewerGame checks the warning of a newer game on
// the view that TestGameNewerThanChecked/every_view passes by, since its
// question takes a query.
func TestFactionReputationWarnsOfANewerGame(t *testing.T) {
	for version, want := range map[string]int{"99.0.0.0": 1, gamedata.CheckedGameVersion: 0} {
		v := factionsFrom(t, track(source(versionFile(0, version, true))))
		if n := newerGameWarnings(t, v.Warnings); n != want {
			t.Errorf("version %s: %d warnings of a newer game, want %d", version, n, want)
		}
	}
}
