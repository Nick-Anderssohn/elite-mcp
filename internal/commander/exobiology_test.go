package commander

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The tests of the exobiology ledger. The species and genus symbols are the
// game's own, of the manual's examples or of the species table; every name,
// address, body id and figure but a table's value is made up.

// The symbols the tests write, as the journal writes them.
const (
	tubus          = "$Codex_Ent_Tubus_01_Name;" // the manual's Tubus Conifer, 2,415,500 credits
	tubusGenus     = "$Codex_Ent_Tubus_Genus_Name;"
	bacterium      = "$Codex_Ent_Bacterial_01_Name;" // 1,000,000 credits
	bacterialGenus = "$Codex_Ent_Bacterial_Genus_Name;"
	stratum        = "$Codex_Ent_Stratum_07_Name;" // 19,010,800 credits
	stratumGenus   = "$Codex_Ent_Stratum_Genus_Name;"
	concha         = "$Codex_Ent_Conchas_04_Name;" // a value in doubt
	madeUpSpecies  = "$Codex_Ent_Madeup_01_Name;"  // a species the table lacks
	madeUpGenus    = "$Codex_Ent_Madeup_Genus_Name;"
)

// The table's values of the species above.
const (
	tubusValue     = 2415500
	bacteriumValue = 1000000
	stratumValue   = 19010800
)

// The made-up bodies the tests sample on, each of its own body id, so that a
// test finds a body of the view by its id.
var (
	bodyA = bodyKey{address: 1001, body: 3}
	bodyB = bodyKey{address: 1001, body: 5}
	bodyC = bodyKey{address: 1002, body: 4}
)

// organic returns an OrganicScanned of a scan type and a species on a body.
func organic(minutes int, scanType, species string, b bodyKey) OrganicScanned {
	return OrganicScanned{Stamp: st(minutes), ScanType: scanType, Address: b.address, Body: b.body, Species: species}
}

// withGenus returns a scan that gives a genus symbol and its display text.
func withGenus(e OrganicScanned, genus, text string) OrganicScanned {
	e.Genus, e.GenusText = Some(genus), Some(text)
	return e
}

// fullRun returns the four lines of a species analysed on a body, a minute
// apart from minutes on.
func fullRun(minutes int, species string, b bodyKey) []Event {
	return []Event{
		organic(minutes, "Log", species, b),
		organic(minutes+1, "Sample", species, b),
		organic(minutes+2, "Sample", species, b),
		organic(minutes+3, "Analyse", species, b),
	}
}

// item returns a sale item of a species.
func item(species string, value, bonus int64) OrganicItem {
	return OrganicItem{Species: species, Value: value, Bonus: bonus}
}

// sale returns an OrganicDataSold of items.
func sale(minutes int, items ...OrganicItem) OrganicDataSold {
	return OrganicDataSold{Stamp: st(minutes), Items: items}
}

// mapping returns a SurfaceSignalsFound of a body that gives a genus list,
// an empty one when no genus is given, and no body name.
func mapping(minutes int, b bodyKey, genera ...string) SurfaceSignalsFound {
	list := []SurfaceGenus{}
	for _, g := range genera {
		list = append(list, SurfaceGenus{Genus: g})
	}
	return SurfaceSignalsFound{Stamp: st(minutes), Address: b.address, Body: b.body, Genera: Some(list)}
}

// approached returns a BodyApproached that names a body and its system.
func approached(minutes int, system, body string, b bodyKey) BodyApproached {
	return BodyApproached{Stamp: st(minutes), System: Some(system), Address: Some(b.address), Body: body, BodyID: Some(b.body)}
}

// exoState returns a State with the pilot logged in at minute 0 and each
// event applied in order.
func exoState(events ...Event) *State {
	return applied(append(traderLogin(0), events...)...)
}

// ledger returns the pilot's ledger after the events, for the whole query.
func ledger(events ...Event) ExobiologyLedger {
	return exoState(events...).Exobiology(ExobiologyQuery{})
}

// runsOf returns every run of a ledger, body after body.
func runsOf(l ExobiologyLedger) []ExobiologyRun {
	var out []ExobiologyRun
	for _, b := range l.Bodies {
		out = append(out, b.Runs...)
	}
	return out
}

// progressOfRuns returns the species and progress of each run, body after
// body, newest first within a body.
func progressOfRuns(l ExobiologyLedger) []string {
	var out []string
	for _, r := range runsOf(l) {
		out = append(out, r.Species+" "+string(r.Progress))
	}
	return out
}

// bodyOf returns the body of a ledger with a body id, and fails the test when
// there is not exactly one.
func bodyOf(t *testing.T, l ExobiologyLedger, b bodyKey) ExobiologyBody {
	t.Helper()
	var out []ExobiologyBody
	for _, v := range l.Bodies {
		if v.BodyID == b.body {
			out = append(out, v)
		}
	}
	if len(out) != 1 {
		t.Fatalf("%d bodies of id %d in %+v, want 1", len(out), b.body, l.Bodies)
	}
	return out[0]
}

// wantRuns fails the test when the runs of a ledger are not, as species in
// normal form and progress, the ones given.
func wantRuns(t *testing.T, l ExobiologyLedger, want ...string) {
	t.Helper()
	if got := progressOfRuns(l); !slices.Equal(got, want) {
		t.Errorf("runs %q, want %q", got, want)
	}
}

func TestExobiologyRuns(t *testing.T) {
	tubusN, bacteriumN := gamedata.Normalize(tubus), gamedata.Normalize(bacterium)
	t.Run("log_sample_sample_analyse", func(t *testing.T) {
		s := exoState()
		for i, c := range []struct {
			scanType string
			want     ExobiologyProgress
		}{{"Log", ExobiologyLogged}, {"Sample", ExobiologySampledOnce}, {"Sample", ExobiologySampledTwice}, {"Analyse", ExobiologyAnalysed}} {
			s.Apply(organic(1+i, c.scanType, tubus, bodyA))
			l := s.Exobiology(ExobiologyQuery{})
			wantRuns(t, l, tubusN+" "+string(c.want))
			if r := runsOf(l); len(r) == 1 && !r[0].LastAt.Equal(at(1+i)) {
				t.Errorf("after the %s: last line at %v, want %v", c.scanType, r[0].LastAt, at(1+i))
			}
		}
		r := runsOf(s.Exobiology(ExobiologyQuery{}))[0]
		if r.AnalysedAt != Some(at(4)) || r.Sold {
			t.Errorf("analysed at %+v, sold %v; want %v and not sold", r.AnalysedAt, r.Sold, at(4))
		}
		// The scan type is compared without regard to case.
		wantRuns(t, ledger(organic(1, "LOG", tubus, bodyA), organic(2, "sample", tubus, bodyA),
			organic(3, "SaMpLe", tubus, bodyA), organic(4, "analyse", tubus, bodyA)), tubusN+" analysed")
	})
	t.Run("a_log_of_another_species_drops_the_unfinished_run", func(t *testing.T) {
		events := []Event{organic(1, "Log", tubus, bodyA), organic(2, "Sample", tubus, bodyA), organic(3, "Log", bacterium, bodyA)}
		wantRuns(t, ledger(events...), bacteriumN+" logged", tubusN+" dropped")
		// The new run is the unfinished one: its Sample adds to it.
		wantRuns(t, ledger(append(events, organic(4, "Sample", bacterium, bodyA))...),
			bacteriumN+" sampled_once", tubusN+" dropped")
	})
	t.Run("a_log_on_another_body_drops_the_unfinished_run", func(t *testing.T) {
		l := ledger(organic(1, "Log", tubus, bodyA), organic(2, "Sample", tubus, bodyA), organic(3, "Log", tubus, bodyC))
		wantRuns(t, l, tubusN+" logged", tubusN+" dropped")
		if a, c := bodyOf(t, l, bodyA), bodyOf(t, l, bodyC); a.Runs[0].Progress != ExobiologyDropped || c.Runs[0].Progress != ExobiologyLogged {
			t.Errorf("first body %v, second %v; want dropped and logged", a.Runs[0].Progress, c.Runs[0].Progress)
		}
		// Another body of the same system is another body too.
		wantRuns(t, ledger(organic(1, "Log", tubus, bodyA), organic(2, "Log", tubus, bodyB)), tubusN+" logged", tubusN+" dropped")
	})
	t.Run("a_log_of_the_same_species_on_the_same_body_begins_it_again", func(t *testing.T) {
		events := []Event{organic(1, "Log", tubus, bodyA), organic(2, "Sample", tubus, bodyA), organic(3, "Sample", tubus, bodyA),
			organic(4, "Log", tubus, bodyA)}
		l := ledger(events...)
		wantRuns(t, l, tubusN+" logged")
		if r := runsOf(l); len(r) == 1 && !r[0].LastAt.Equal(at(4)) {
			t.Errorf("last line at %v, want the new Log's", r[0].LastAt)
		}
		// It counts its samples again: an Analyse now finishes nothing.
		wantRuns(t, ledger(append(events, organic(5, "Sample", tubus, bodyA), organic(6, "Analyse", tubus, bodyA))...),
			tubusN+" sampled_once")
	})
	t.Run("a_late_analyse_finishes_a_dropped_run", func(t *testing.T) {
		l := ledger(organic(1, "Log", tubus, bodyA), organic(2, "Sample", tubus, bodyA), organic(3, "Sample", tubus, bodyA),
			organic(4, "Log", bacterium, bodyA), organic(5, "Analyse", tubus, bodyA), organic(6, "Sample", bacterium, bodyA))
		wantRuns(t, l, bacteriumN+" sampled_once", tubusN+" analysed")
		if r := bodyOf(t, l, bodyA).Runs[1]; r.AnalysedAt != Some(at(5)) || !r.LastAt.Equal(at(5)) {
			t.Errorf("analysed at %+v, last line at %v; want both at the Analyse", r.AnalysedAt, r.LastAt)
		}
	})
	t.Run("a_run_applied_earlier_but_touched_later_comes_first", func(t *testing.T) {
		// The dropped run's Analyse comes after the later run's Sample, so
		// the run applied first holds the latest line and is shown first.
		l := ledger(organic(1, "Log", tubus, bodyA), organic(2, "Sample", tubus, bodyA), organic(3, "Sample", tubus, bodyA),
			organic(4, "Log", bacterium, bodyA), organic(5, "Sample", bacterium, bodyA), organic(6, "Analyse", tubus, bodyA))
		wantRuns(t, l, tubusN+" analysed", bacteriumN+" sampled_once")
		runs := bodyOf(t, l, bodyA).Runs
		if len(runs) != 2 || !runs[0].LastAt.Equal(at(6)) || !runs[1].LastAt.Equal(at(5)) {
			t.Errorf("runs %+v, want the tubus run of the Analyse first, then the bacterium run", runs)
		}
	})
	t.Run("an_analyse_before_the_third_sample_finishes_nothing", func(t *testing.T) {
		wantRuns(t, ledger(organic(1, "Log", tubus, bodyA), organic(2, "Sample", tubus, bodyA), organic(3, "Analyse", tubus, bodyA)),
			tubusN+" sampled_once")
		// Nor of a dropped run with two samples.
		wantRuns(t, ledger(organic(1, "Log", tubus, bodyA), organic(2, "Sample", tubus, bodyA), organic(3, "Log", bacterium, bodyA),
			organic(4, "Analyse", tubus, bodyA)), bacteriumN+" logged", tubusN+" dropped")
	})
	t.Run("an_analyse_with_no_run_changes_nothing", func(t *testing.T) {
		if l := ledger(organic(1, "Analyse", tubus, bodyA)); len(l.Bodies) != 0 {
			t.Errorf("bodies %+v, want none", l.Bodies)
		}
		// Nor does one of another species, or on another body, change the
		// unfinished run, nor one of a run analysed already.
		wantRuns(t, ledger(append(fullRun(1, tubus, bodyA), organic(5, "Log", bacterium, bodyA), organic(6, "Sample", bacterium, bodyA),
			organic(7, "Sample", bacterium, bodyA), organic(8, "Analyse", tubus, bodyA), organic(9, "Analyse", bacterium, bodyC))...),
			bacteriumN+" sampled_twice", tubusN+" analysed")
	})
	t.Run("an_analyse_after_a_death_changes_nothing", func(t *testing.T) {
		l := ledger(organic(1, "Log", tubus, bodyA), organic(2, "Sample", tubus, bodyA), organic(3, "Sample", tubus, bodyA),
			Died{Stamp: st(4)}, organic(5, "Analyse", tubus, bodyA))
		wantRuns(t, l)
	})
	t.Run("a_sample_with_no_run_read", func(t *testing.T) {
		wantRuns(t, ledger(organic(1, "Sample", tubus, bodyA)), tubusN+" sampled_once")
		wantRuns(t, ledger(organic(1, "Sample", tubus, bodyA), organic(2, "Sample", tubus, bodyA), organic(3, "Analyse", tubus, bodyA)),
			tubusN+" analysed")
		// A Sample of another species drops the unfinished run, as a Log would.
		wantRuns(t, ledger(organic(1, "Log", tubus, bodyA), organic(2, "Sample", bacterium, bodyA)),
			bacteriumN+" sampled_once", tubusN+" dropped")
		// Past three samples, it stays sampled_twice.
		wantRuns(t, ledger(organic(1, "Log", tubus, bodyA), organic(2, "Sample", tubus, bodyA), organic(3, "Sample", tubus, bodyA),
			organic(4, "Sample", tubus, bodyA)), tubusN+" sampled_twice")
	})
	t.Run("a_scan_type_not_known_changes_nothing", func(t *testing.T) {
		if l := ledger(organic(1, "Scan", tubus, bodyA)); len(l.Bodies) != 0 {
			t.Errorf("bodies %+v, want none", l.Bodies)
		}
		wantRuns(t, ledger(organic(1, "Log", tubus, bodyA), organic(2, "Survey", bacterium, bodyC), organic(3, "Sample", tubus, bodyA)),
			tubusN+" sampled_once")
	})
	t.Run("a_death_clears_unsold_and_unfinished", func(t *testing.T) {
		events := append(fullRun(1, tubus, bodyA), organic(5, "Log", bacterium, bodyA), Died{Stamp: st(6)})
		l := ledger(events...)
		wantRuns(t, l)
		if l.Totals != (ExobiologyTotals{}) {
			t.Errorf("totals %+v, want none", l.Totals)
		}
		// No run is unfinished after it: a Sample begins a new run.
		wantRuns(t, ledger(append(events, organic(7, "Sample", bacterium, bodyA))...), bacteriumN+" sampled_once")
	})
	t.Run("a_death_keeps_sold_and_clears_dropped", func(t *testing.T) {
		events := append(fullRun(1, tubus, bodyA), sale(5, item(tubus, tubusValue, 0)),
			organic(6, "Log", bacterium, bodyA), organic(7, "Sample", bacterium, bodyA), organic(8, "Sample", bacterium, bodyA),
			organic(9, "Log", stratum, bodyA), Died{Stamp: st(10)}, organic(11, "Analyse", bacterium, bodyA))
		l := ledger(events...)
		wantRuns(t, l, tubusN+" analysed")
		if r := runsOf(l); len(r) == 1 && !r[0].Sold {
			t.Errorf("run %+v, want the sold one", r[0])
		}
	})
	t.Run("a_resurrect_clears_nothing", func(t *testing.T) {
		events := append(fullRun(1, tubus, bodyA), organic(5, "Log", bacterium, bodyA))
		before := ledger(events...)
		after := ledger(append(events, Resurrected{Stamp: st(6)})...)
		if !reflect.DeepEqual(before, after) {
			t.Errorf("after a Resurrect %+v\nwant %+v", after, before)
		}
		// After a death, the Resurrect clears nothing more.
		died := append(append([]Event{}, events...), sale(6, item(tubus, tubusValue, 0)), Died{Stamp: st(7)})
		if b, a := ledger(died...), ledger(append(died, Resurrected{Stamp: st(8)})...); !reflect.DeepEqual(b, a) {
			t.Errorf("a Resurrect after a death changed %+v\nto %+v", b, a)
		}
	})
	t.Run("before_any_login", func(t *testing.T) {
		events := append(fullRun(1, tubus, bodyA), mapping(5, bodyA, tubusGenus), sale(6, item(bacterium, 1, 2)))
		s := applied(append(events, traderLogin(10)...)...)
		if l := s.Exobiology(ExobiologyQuery{}); l.Known != KnownYes || len(l.Bodies) != 0 || l.Unmatched != (ExobiologyUnmatched{}) {
			t.Errorf("ledger %+v, want an empty one", l)
		}
	})
	t.Run("another_commander", func(t *testing.T) {
		events := append(fullRun(1, tubus, bodyA), login(10, other, otherFID))
		s := exoState(events...)
		if l := s.Exobiology(ExobiologyQuery{}); len(l.Bodies) != 0 {
			t.Errorf("the other commander's ledger %+v, want an empty one", l)
		}
		s.Apply(organic(11, "Log", bacterium, bodyC))
		s.Apply(login(12, pilot, pilotFID))
		wantRuns(t, s.Exobiology(ExobiologyQuery{}), tubusN+" analysed")
	})
}

func TestExobiologySales(t *testing.T) {
	t.Run("a_sale_matches_the_oldest_unsold_analysis", func(t *testing.T) {
		// The run on the first body begins first but is analysed last.
		l := ledger(organic(1, "Log", tubus, bodyA), organic(2, "Sample", tubus, bodyA), organic(3, "Sample", tubus, bodyA),
			organic(4, "Log", tubus, bodyC), organic(5, "Sample", tubus, bodyC), organic(6, "Sample", tubus, bodyC), organic(7, "Analyse", tubus, bodyC),
			organic(8, "Analyse", tubus, bodyA), sale(9, item(tubus, tubusValue, 0)))
		if a, c := bodyOf(t, l, bodyA).Runs[0], bodyOf(t, l, bodyC).Runs[0]; a.Sold || !c.Sold {
			t.Errorf("sold: first body %v, second %v; want the run analysed first, on the second body", a.Sold, c.Sold)
		}
	})
	t.Run("a_sale_of_one_of_two_analyses_of_one_species", func(t *testing.T) {
		l := ledger(append(append(fullRun(1, tubus, bodyA), fullRun(5, tubus, bodyC)...), sale(9, item(tubus, tubusValue, 0)))...)
		if a, c := bodyOf(t, l, bodyA).Runs[0], bodyOf(t, l, bodyC).Runs[0]; !a.Sold || c.Sold {
			t.Errorf("sold: first %v, second %v; want the first alone", a.Sold, c.Sold)
		}
		if l.Totals != (ExobiologyTotals{Unsold: 1, UnsoldValue: tubusValue}) || l.Unmatched != (ExobiologyUnmatched{}) {
			t.Errorf("totals %+v, unmatched %+v; want one unsold and none unmatched", l.Totals, l.Unmatched)
		}
	})
	t.Run("items_in_the_lines_order", func(t *testing.T) {
		l := ledger(append(append(fullRun(1, tubus, bodyA), fullRun(5, tubus, bodyC)...),
			sale(9, item(tubus, 111, 1), item(tubus, 222, 2), item(tubus, 333, 3)))...)
		a, c := bodyOf(t, l, bodyA).Runs[0], bodyOf(t, l, bodyC).Runs[0]
		if a.Sale.Value.Value != 111 || c.Sale.Value.Value != 222 {
			t.Errorf("sales %+v and %+v; want the first item to the older analysis and the second to the newer", a.Sale, c.Sale)
		}
		if l.Unmatched != (ExobiologyUnmatched{Items: 1, Value: 333, Bonus: 3}) {
			t.Errorf("unmatched %+v, want the third item", l.Unmatched)
		}
	})
	t.Run("by_species_not_variant", func(t *testing.T) {
		run := fullRun(1, tubus, bodyA)
		for i := range run {
			e := run[i].(OrganicScanned)
			e.Variant, e.VariantText = Some("$Codex_Ent_Tubus_01_A_Name;"), Some("Tubus Conifer - Indigo")
			run[i] = e
		}
		sold := item("$CODEX_ENT_TUBUS_01_NAME;", tubusValue, 0)
		sold.Variant = Some("$Codex_Ent_Tubus_01_F_Name;")
		other := item("$Codex_Ent_Tubus_02_Name;", 5727600, 0) // the same genus, another species
		l := ledger(append(run, sale(5, sold, other))...)
		if r := bodyOf(t, l, bodyA).Runs[0]; !r.Sold || r.Variant != Some("codex_ent_tubus_01_a") || r.VariantName != Some("Tubus Conifer - Indigo") {
			t.Errorf("run %+v, want it sold, keeping its own variant", r)
		}
		if l.Unmatched.Items != 1 {
			t.Errorf("unmatched %+v, want the other species", l.Unmatched)
		}
	})
	t.Run("an_item_matched_to_no_analysis", func(t *testing.T) {
		events := append(fullRun(1, tubus, bodyA), organic(5, "Log", bacterium, bodyA), organic(6, "Sample", bacterium, bodyA),
			organic(7, "Sample", bacterium, bodyA))
		before := ledger(events...)
		l := ledger(append(events, sale(8, item(bacterium, bacteriumValue, 4000000)))...)
		if l.Unmatched != (ExobiologyUnmatched{Items: 1, Value: bacteriumValue, Bonus: 4000000}) {
			t.Errorf("unmatched %+v, want the item", l.Unmatched)
		}
		if !reflect.DeepEqual(l.Bodies, before.Bodies) || l.Totals != before.Totals {
			t.Errorf("the sale changed a run: %+v\nwant %+v", l.Bodies, before.Bodies)
		}
	})
	t.Run("a_sale_before_its_analysis_matches_nothing", func(t *testing.T) {
		l := ledger(append([]Event{sale(1, item(tubus, tubusValue, 0))}, fullRun(2, tubus, bodyA)...)...)
		if r := runsOf(l); len(r) != 1 || r[0].Sold || l.Unmatched.Items != 1 || l.Totals.Unsold != 1 {
			t.Errorf("runs %+v, unmatched %+v, totals %+v; want one unsold run and the item unmatched", r, l.Unmatched, l.Totals)
		}
	})
	t.Run("a_sold_run_keeps_its_value_bonus_and_time", func(t *testing.T) {
		l := ledger(append(fullRun(1, tubus, bodyA), sale(5, item(tubus, 2415501, 9662000)))...)
		r := runsOf(l)[0]
		want := ExobiologySale{Value: 2415501, Bonus: 9662000, At: at(5)}
		if !r.Sold || r.Sale != Some(want) || r.Value != Some(int64(tubusValue)) || r.Progress != ExobiologyAnalysed {
			t.Errorf("run %+v, want it sold with %+v, its base value and its progress kept", r, want)
		}
		if l.Totals != (ExobiologyTotals{}) {
			t.Errorf("totals %+v; a sold run is not unsold", l.Totals)
		}
	})
	t.Run("sums_never_wrap", func(t *testing.T) {
		l := ledger(sale(1, item(tubus, math.MaxInt64, math.MinInt64), item(tubus, math.MaxInt64, math.MinInt64)),
			sale(2, item(bacterium, 5, -5)))
		if l.Unmatched != (ExobiologyUnmatched{Items: 3, Value: math.MaxInt64, Bonus: math.MinInt64}) {
			t.Errorf("unmatched %+v, want the sums held at the largest and the smallest value", l.Unmatched)
		}
		var totals ExobiologyTotals
		totals.add(ExobiologyTotals{UnsoldValue: math.MaxInt64})
		totals.add(ExobiologyTotals{UnsoldValue: math.MaxInt64})
		if totals.UnsoldValue != math.MaxInt64 {
			t.Errorf("totals %+v, want the sum held at the largest value", totals)
		}
	})
}

func TestExobiologyMapping(t *testing.T) {
	tubusG, bacterialG, stratumG := gamedata.Normalize(tubusGenus), gamedata.Normalize(bacterialGenus), gamedata.Normalize(stratumGenus)
	symbols := func(gs []ExobiologyGenus) []string {
		var out []string
		for _, g := range gs {
			out = append(out, g.Symbol)
		}
		return out
	}
	t.Run("genera_of_the_last_line_for_the_body", func(t *testing.T) {
		l := ledger(mapping(1, bodyA, tubusGenus, bacterialGenus, tubusGenus))
		if b := bodyOf(t, l, bodyA); !b.Mapped || !slices.Equal(symbols(b.Genera), []string{tubusG, bacterialG}) {
			t.Errorf("body %+v, want it mapped with each genus once, in the line's order", b)
		}
		l = ledger(mapping(1, bodyA, tubusGenus, bacterialGenus), mapping(2, bodyA, stratumGenus))
		if b := bodyOf(t, l, bodyA); !slices.Equal(symbols(b.Genera), []string{stratumG}) {
			t.Errorf("genera %q, want the last line's", symbols(b.Genera))
		}
		l = ledger(mapping(1, bodyA, tubusGenus, bacterialGenus), mapping(2, bodyA, stratumGenus, tubusGenus))
		if b := bodyOf(t, l, bodyA); !slices.Equal(symbols(b.Genera), []string{stratumG, tubusG}) {
			t.Errorf("genera %q, want the last line's, of as many genera", symbols(b.Genera))
		}
	})
	t.Run("a_repeated_mapping_changes_nothing", func(t *testing.T) {
		l := ledger(mapping(1, bodyA, tubusGenus, bacterialGenus), mapping(2, bodyC, stratumGenus),
			mapping(3, bodyA, bacterialGenus, tubusGenus))
		if len(l.Bodies) != 2 || l.Bodies[0].BodyID != bodyC.body {
			t.Fatalf("bodies %+v, want the second body first: the repeat does not move the first", l.Bodies)
		}
		if b := l.Bodies[1]; !slices.Equal(symbols(b.Genera), []string{tubusG, bacterialG}) {
			t.Errorf("genera %q, want the first line's order", symbols(b.Genera))
		}
	})
	t.Run("a_mapping_with_no_genera", func(t *testing.T) {
		s := exoState(mapping(1, bodyA), approached(2, "Testa", "Testa 1", bodyA))
		if l := s.Exobiology(ExobiologyQuery{}); len(l.Bodies) != 0 {
			t.Errorf("bodies %+v, want none: an empty list is not shown", l.Bodies)
		}
		l := s.Exobiology(ExobiologyQuery{Bodies: []string{"Testa 1"}})
		if b := bodyOf(t, l, bodyA); !b.Mapped || len(b.Genera) != 0 || len(b.GeneraNotAnalysed) != 0 {
			t.Errorf("body %+v, want it mapped with no genera", b)
		}
		// A list emptied later replaces the earlier one.
		l = ledger(mapping(1, bodyA, tubusGenus), mapping(2, bodyA))
		if len(l.Bodies) != 0 {
			t.Errorf("bodies %+v, want none", l.Bodies)
		}
	})
	t.Run("a_mapping_without_a_genus_list_changes_nothing", func(t *testing.T) {
		none := SurfaceSignalsFound{Stamp: st(5), Address: bodyA.address, Body: bodyA.body}
		s := exoState(none, approached(6, "Testa", "Testa 1", bodyA))
		if l := s.Exobiology(ExobiologyQuery{Bodies: []string{"Testa 1"}}); len(l.Bodies) != 0 || len(l.NamesNotMatched) != 1 {
			t.Errorf("ledger %+v, want no body: one never mapped nor scanned is not in the ledger", l)
		}
		l := ledger(mapping(1, bodyA, tubusGenus), mapping(2, bodyC, stratumGenus), none)
		if l.Bodies[1].BodyID != bodyA.body || !slices.Equal(symbols(l.Bodies[1].Genera), []string{tubusG}) {
			t.Errorf("bodies %+v, want the first list kept, and its time", l.Bodies)
		}
	})
	t.Run("bodies_shown", func(t *testing.T) {
		d := bodyKey{address: 1003, body: 7}
		l := ledger(organic(1, "Log", tubus, bodyA), mapping(2, bodyB, tubusGenus), mapping(3, bodyC),
			approached(4, "Testa", "Testa 7", d), organic(5, "Analyse", tubus, d))
		var shown []BodyID
		for _, b := range l.Bodies {
			shown = append(shown, b.BodyID)
		}
		if !slices.Equal(shown, []BodyID{bodyB.body, bodyA.body}) {
			t.Errorf("bodies %v, want those with a scan or a genus: %v", shown, []BodyID{bodyB.body, bodyA.body})
		}
	})
	t.Run("a_body_cleared_by_a_death_is_still_shown", func(t *testing.T) {
		l := ledger(append(fullRun(1, tubus, bodyA), mapping(5, bodyA, tubusGenus), Died{Stamp: st(6)})...)
		if b := bodyOf(t, l, bodyA); len(b.Runs) != 0 || !b.Mapped || !slices.Equal(symbols(b.GeneraNotAnalysed), []string{tubusG}) {
			t.Errorf("body %+v, want it with no run, its genus not analysed", b)
		}
		l = ledger(organic(1, "Log", tubus, bodyA), Died{Stamp: st(2)})
		if b := bodyOf(t, l, bodyA); len(b.Runs) != 0 {
			t.Errorf("body %+v, want it with no run", b)
		}
	})
	t.Run("genera_not_analysed", func(t *testing.T) {
		vents := "$Codex_Ent_Vents_Name;"
		events := []Event{mapping(1, bodyA, tubusGenus, bacterialGenus, stratumGenus, madeUpGenus, vents)}
		// The tubus run gives its genus; the bacterium run gives none, so its
		// genus is the species table's; the made-up genus is analysed by
		// symbol; the stratum run is not analysed, and the vents not sampled.
		tubusRun := fullRun(2, tubus, bodyA)
		for i := range tubusRun {
			tubusRun[i] = withGenus(tubusRun[i].(OrganicScanned), tubusGenus, "Tubus")
		}
		madeUp := fullRun(10, madeUpSpecies, bodyA)
		for i := range madeUp {
			madeUp[i] = withGenus(madeUp[i].(OrganicScanned), madeUpGenus, "Made Up Genus")
		}
		events = slices.Concat(events, tubusRun, fullRun(6, bacterium, bodyA), madeUp, []Event{sale(14, item(tubus, tubusValue, 0)),
			organic(15, "Log", stratum, bodyA), organic(16, "Log", stratum, bodyC)})
		b := bodyOf(t, ledger(events...), bodyA)
		if got := symbols(b.GeneraNotAnalysed); !slices.Equal(got, []string{stratumG, gamedata.Normalize(vents)}) {
			t.Errorf("genera not analysed %q, want the stratum and the vents", got)
		}
		if b.GeneraNotAnalysedLeftOut != 0 || len(b.Genera) != 5 {
			t.Errorf("body %+v, want five genera and none left out", b)
		}
	})
	t.Run("genus_names_from_the_table_or_the_line", func(t *testing.T) {
		m := SurfaceSignalsFound{Stamp: st(1), Address: bodyA.address, Body: bodyA.body, Genera: Some([]SurfaceGenus{
			{Genus: tubusGenus, Text: Some("Whatever The Line Says")},
			{Genus: "$Codex_Ent_Brancae_Name;", Text: Some("Brain Trees")},
			{Genus: "$Codex_Ent_Vents_Name;"},
			{Genus: madeUpGenus, Text: Some("Made Up Genus")},
			{Genus: "$Codex_Ent_Madeuptwo_Genus_Name;", Text: Some("  ")},
		})}
		vents, _ := gamedata.GenusBySymbol("vents")
		want := []ExobiologyGenus{
			{Symbol: tubusG, Key: Some("tubus"), Name: "Tubus"},
			{Symbol: "codex_ent_brancae", Key: Some("brancae"), Name: "Brain Trees"},
			{Symbol: "codex_ent_vents", Key: Some("vents"), Name: vents.Name, Unsure: vents.Unsure},
			{Symbol: "codex_ent_madeup_genus", Name: "Made Up Genus"},
			{Symbol: "codex_ent_madeuptwo_genus", Name: "codex_ent_madeuptwo_genus"},
		}
		if got := bodyOf(t, ledger(m), bodyA).Genera; !reflect.DeepEqual(got, want) {
			t.Errorf("genera %+v\nwant %+v", got, want)
		}
		if vents.Unsure == "" {
			t.Error("the vents' row is not in doubt; the test checks a reason in doubt with none")
		}
		// A run's genus: its lines', or the species table's, or none.
		l := ledger(withGenus(organic(1, "Log", madeUpSpecies, bodyA), madeUpGenus, "Made Up Genus"),
			organic(2, "Log", bacterium, bodyA), organic(3, "Log", "$Codex_Ent_Madeup_02_Name;", bodyA))
		runs := bodyOf(t, l, bodyA).Runs
		wantGenera := []Opt[ExobiologyGenus]{
			{},
			Some(ExobiologyGenus{Symbol: "bacterial", Key: Some("bacterial"), Name: "Bacterium"}),
			Some(ExobiologyGenus{Symbol: "codex_ent_madeup_genus", Name: "Made Up Genus"}),
		}
		for i, r := range runs {
			if r.Genus != wantGenera[i] {
				t.Errorf("run %d genus %+v, want %+v", i, r.Genus, wantGenera[i])
			}
		}
	})
}

func TestExobiologyNames(t *testing.T) {
	scan := organic(10, "Log", tubus, bodyA)
	nameOf := func(t *testing.T, s *State) (system, body Opt[string]) {
		t.Helper()
		b := bodyOf(t, s.Exobiology(ExobiologyQuery{}), bodyA)
		return b.System, b.Name
	}
	t.Run("body_named_by_an_approach", func(t *testing.T) {
		sys, body := nameOf(t, exoState(approached(1, "Testa", "Testa 3", bodyA), scan))
		if sys != Some("Testa") || body != Some("Testa 3") {
			t.Errorf("system %+v, body %+v; want the approach's", sys, body)
		}
		// One that gives no body id names no body, and one with no address
		// nothing.
		noID := approached(1, "Testa", "Testa 3", bodyA)
		noID.BodyID = Opt[BodyID]{}
		noAddress := approached(1, "Testa", "Testa 3", bodyA)
		noAddress.Address = Opt[SystemAddress]{}
		if sys, body := nameOf(t, exoState(noAddress, noID, scan)); body.Given || sys != Some("Testa") {
			t.Errorf("system %+v, body %+v; want the system alone named", sys, body)
		}
		if sys, body := nameOf(t, exoState(noAddress, scan)); body.Given || sys.Given {
			t.Errorf("system %+v, body %+v; want neither named", sys, body)
		}
	})
	t.Run("body_named_by_a_mapping", func(t *testing.T) {
		m := mapping(1, bodyA)
		m.BodyName = Some("Testa 3")
		if _, body := nameOf(t, exoState(m, scan)); body != Some("Testa 3") {
			t.Errorf("body %+v, want the mapping's name", body)
		}
	})
	t.Run("the_last_name_given", func(t *testing.T) {
		m := mapping(2, bodyA)
		m.BodyName = Some("Second Name")
		if _, body := nameOf(t, exoState(approached(1, "Testa", "First Name", bodyA), m, scan)); body != Some("Second Name") {
			t.Errorf("body %+v, want the mapping's, applied last", body)
		}
		if _, body := nameOf(t, exoState(m, approached(3, "Testa", "Third Name", bodyA), scan)); body != Some("Third Name") {
			t.Errorf("body %+v, want the approach's, applied last", body)
		}
		// A view looks the name up when it is taken.
		if _, body := nameOf(t, exoState(scan, approached(11, "Testa", "Later Name", bodyA))); body != Some("Later Name") {
			t.Errorf("body %+v, want the name given after the scan", body)
		}
	})
	t.Run("a_blank_name_changes_nothing", func(t *testing.T) {
		m := mapping(3, bodyA)
		m.BodyName = Some("   ")
		blankApproach := approached(4, " ", "  ", bodyA)
		jump := Jumped{Stamp: st(5), System: "", Address: bodyA.address}
		sys, body := nameOf(t, exoState(approached(1, "Testa", "Testa 3", bodyA), m, blankApproach, jump, scan))
		if sys != Some("Testa") || body != Some("Testa 3") {
			t.Errorf("system %+v, body %+v; want the names kept", sys, body)
		}
	})
	t.Run("named_for_no_commander", func(t *testing.T) {
		s := exoState(approached(1, "Testa", "Testa 3", bodyA), login(5, other, otherFID), scan)
		if sys, body := nameOf(t, s); sys != Some("Testa") || body != Some("Testa 3") {
			t.Errorf("system %+v, body %+v; want the names another commander's line gave", sys, body)
		}
	})
	t.Run("named_before_any_login", func(t *testing.T) {
		s := applied(approached(-5, "Testa", "Testa 3", bodyA), login(0, pilot, pilotFID), scan)
		if sys, body := nameOf(t, s); sys != Some("Testa") || body != Some("Testa 3") {
			t.Errorf("system %+v, body %+v; want the names given before the login", sys, body)
		}
	})
	t.Run("system_named_by_place_lines", func(t *testing.T) {
		d := bodyKey{address: 1003, body: 1}
		s := exoState(scan, organic(11, "Log", tubus, bodyC), organic(12, "Log", tubus, d),
			Located{Stamp: st(13), System: "Testa", Address: bodyA.address},
			Jumped{Stamp: st(14), System: "Testb", Address: bodyC.address},
			CarrierJumped{Stamp: st(15), System: "Testc", Address: d.address})
		l := s.Exobiology(ExobiologyQuery{})
		for b, want := range map[bodyKey]string{bodyA: "Testa", bodyC: "Testb", d: "Testc"} {
			if got := bodyOf(t, l, b).System; got != Some(want) {
				t.Errorf("body %v: system %+v, want %q", b, got, want)
			}
		}
	})
	t.Run("system_named_by_an_approach", func(t *testing.T) {
		a := approached(1, "Testa", "Testa 3", bodyB)
		if sys, body := nameOf(t, exoState(a, scan)); sys != Some("Testa") || body.Given {
			t.Errorf("system %+v, body %+v; want the system named and the body not", sys, body)
		}
	})
	t.Run("a_body_never_named", func(t *testing.T) {
		b := bodyOf(t, ledger(Located{Stamp: st(1), System: "Testa", Address: bodyA.address}, scan), bodyA)
		if b.Name.Given || b.BodyID != bodyA.body || b.System != Some("Testa") {
			t.Errorf("body %+v, want its id and system, its name not known", b)
		}
	})
	t.Run("a_system_never_named", func(t *testing.T) {
		b := bodyOf(t, ledger(Located{Stamp: st(1), System: "Testb", Address: bodyC.address}, scan), bodyA)
		if b.System.Given {
			t.Errorf("body %+v, want its system not known", b)
		}
	})
}

// queryFolder is the ledger the query tests ask: four bodies in two systems,
// each named.
//
//   - bodyA, "Testa XY-Z d1-12 2" in "Testa Prime": a tubus analysed and not
//     sold, and a bacterium logged and then dropped, last at minute 9.
//   - bodyB, "Testa XY-Z d1-1 22" in "Testa Prime": a stratum analysed and
//     sold, and a stratum logged again and then dropped, last at minute 13.
//   - bodyC, "Testb 3" in "Testb": a concha analysed and not sold, a value in
//     doubt, and a made-up species analysed, whose value is not known, last
//     at minute 21.
//   - bodyE, "Testb 9" in "Testb": mapped with no genera at minute 22.
var bodyE = bodyKey{address: 1002, body: 9}

func queryFolder() *State {
	m := mapping(22, bodyE)
	m.BodyName = Some("Testb 9")
	return exoState(slices.Concat(
		[]Event{
			Located{Stamp: st(1), System: "Testa Prime", Address: bodyA.address},
			approached(1, "Testa Prime", "Testa XY-Z d1-12 2", bodyA),
			approached(1, "Testa Prime", "Testa XY-Z d1-1 22", bodyB),
			Jumped{Stamp: st(1), System: "Testb", Address: bodyC.address},
			approached(1, "Testb", "Testb 3", bodyC),
		},
		fullRun(2, tubus, bodyA), fullRun(6, stratum, bodyB), []Event{organic(9, "Log", bacterium, bodyA)},
		[]Event{sale(12, item(stratum, stratumValue, 0)), organic(13, "Log", stratum, bodyB)},
		fullRun(14, concha, bodyC), fullRun(18, madeUpSpecies, bodyC), []Event{m},
	)...)
}

// ids returns the body ids of the bodies of a ledger, in order.
func ids(l ExobiologyLedger) []BodyID {
	out := []BodyID{}
	for _, b := range l.Bodies {
		out = append(out, b.BodyID)
	}
	return out
}

func TestExobiologyQuery(t *testing.T) {
	s := queryFolder()
	ask := func(q ExobiologyQuery) ExobiologyLedger { return s.Exobiology(q) }
	t.Run("everything", func(t *testing.T) {
		l := ask(ExobiologyQuery{})
		if got := ids(l); !slices.Equal(got, []BodyID{bodyC.body, bodyB.body, bodyA.body}) {
			t.Errorf("bodies %v, want the three with a scan, newest first", got)
		}
		if l.NamesNotMatched != nil {
			t.Errorf("names not matched %q, want none for a query by no name", l.NamesNotMatched)
		}
	})
	t.Run("by_system", func(t *testing.T) {
		if got := ids(ask(ExobiologyQuery{System: "Testa Prime"})); !slices.Equal(got, []BodyID{bodyB.body, bodyA.body}) {
			t.Errorf("bodies %v, want those of Testa Prime", got)
		}
		if got := ids(ask(ExobiologyQuery{System: "Testa"})); len(got) != 0 {
			t.Errorf("bodies %v, want none: a part of a name is not the name", got)
		}
	})
	t.Run("by_system_ignores_case_and_spaces", func(t *testing.T) {
		if got := ids(ask(ExobiologyQuery{System: "  testa \t  PRIME "})); !slices.Equal(got, []BodyID{bodyB.body, bodyA.body}) {
			t.Errorf("bodies %v, want those of Testa Prime", got)
		}
		if got := ids(ask(ExobiologyQuery{System: "TestaPrime"})); len(got) != 0 {
			t.Errorf("bodies %v, want none: a space is not set aside", got)
		}
	})
	t.Run("by_bodies", func(t *testing.T) {
		l := ask(ExobiologyQuery{Bodies: []string{"Testb 3", "Testa XY-Z d1-12 2"}})
		if got := ids(l); !slices.Equal(got, []BodyID{bodyC.body, bodyA.body}) || len(l.NamesNotMatched) != 0 {
			t.Errorf("bodies %v, names not matched %q; want the two named", got, l.NamesNotMatched)
		}
	})
	t.Run("bodies_by_fold", func(t *testing.T) {
		l := ask(ExobiologyQuery{Bodies: []string{"  testa   xy-z\td1-12  2 "}})
		if got := ids(l); !slices.Equal(got, []BodyID{bodyA.body}) || len(l.NamesNotMatched) != 0 {
			t.Errorf("bodies %v, names not matched %q; want the body named", got, l.NamesNotMatched)
		}
	})
	t.Run("distinct_names_stay_apart", func(t *testing.T) {
		for name, want := range map[string]BodyID{"Testa XY-Z d1-12 2": bodyA.body, "Testa XY-Z d1-1 22": bodyB.body} {
			if got := ids(ask(ExobiologyQuery{Bodies: []string{name}})); !slices.Equal(got, []BodyID{want}) {
				t.Errorf("%q gave bodies %v, want %v alone", name, got, want)
			}
		}
	})
	t.Run("a_name_matched_to_no_body", func(t *testing.T) {
		l := ask(ExobiologyQuery{Bodies: []string{"  Nowhere 9 ", "Testb 3", "nowhere  9", "Elsewhere 1"}})
		if !slices.Equal(l.NamesNotMatched, []string{"Nowhere 9", "Elsewhere 1"}) {
			t.Errorf("names not matched %q, want each once, trimmed, in the order typed", l.NamesNotMatched)
		}
		if got := ids(l); !slices.Equal(got, []BodyID{bodyC.body}) {
			t.Errorf("bodies %v, want the one matched", got)
		}
	})
	t.Run("a_body_mapped_with_no_genera", func(t *testing.T) {
		l := ask(ExobiologyQuery{Bodies: []string{"Testb 9"}})
		b := bodyOf(t, l, bodyE)
		if !b.Mapped || len(b.Genera) != 0 || len(b.Runs) != 0 || b.Name != Some("Testb 9") || len(l.NamesNotMatched) != 0 {
			t.Errorf("body %+v, names not matched %q; want the body given, mapped with no genera", b, l.NamesNotMatched)
		}
	})
	t.Run("a_body_never_mapped", func(t *testing.T) {
		s := exoState(approached(1, "Testa", "Testa 3", bodyA), approached(1, "Testa", "Testa 5", bodyB), organic(2, "Log", tubus, bodyA))
		l := s.Exobiology(ExobiologyQuery{Bodies: []string{"Testa 3", "Testa 5"}})
		if b := bodyOf(t, l, bodyA); b.Mapped || len(b.Runs) != 1 {
			t.Errorf("body %+v, want it given, not mapped", b)
		}
		if !slices.Equal(l.NamesNotMatched, []string{"Testa 5"}) {
			t.Errorf("names not matched %q, want the body neither scanned nor mapped", l.NamesNotMatched)
		}
	})
	t.Run("unsold_only", func(t *testing.T) {
		l := ask(ExobiologyQuery{UnsoldOnly: true})
		if got := ids(l); !slices.Equal(got, []BodyID{bodyC.body, bodyA.body}) {
			t.Fatalf("bodies %v, want those with an analysis not sold", got)
		}
		if got := progressOfRuns(l); !slices.Equal(got, []string{
			gamedata.Normalize(madeUpSpecies) + " analysed", gamedata.Normalize(concha) + " analysed", gamedata.Normalize(tubus) + " analysed",
		}) {
			t.Errorf("runs %q, want the analyses not sold alone", got)
		}
	})
	t.Run("unsold_only_with_bodies", func(t *testing.T) {
		l := ask(ExobiologyQuery{UnsoldOnly: true, Bodies: []string{"Testa XY-Z d1-1 22", "Testa XY-Z d1-12 2"}})
		if got := ids(l); !slices.Equal(got, []BodyID{bodyB.body, bodyA.body}) {
			t.Fatalf("bodies %v, want both named, the one with nothing unsold too", got)
		}
		if b := bodyOf(t, l, bodyB); len(b.Runs) != 0 {
			t.Errorf("runs %+v, want none", b.Runs)
		}
		if b := bodyOf(t, l, bodyA); len(b.Runs) != 1 || b.Runs[0].Progress != ExobiologyAnalysed {
			t.Errorf("runs %+v, want the analysis not sold", b.Runs)
		}
	})
	t.Run("system_and_bodies_together", func(t *testing.T) {
		l := ask(ExobiologyQuery{System: "Testb", Bodies: []string{"Testb 3", "Testa XY-Z d1-12 2"}})
		if got := ids(l); !slices.Equal(got, []BodyID{bodyC.body}) || !slices.Equal(l.NamesNotMatched, []string{"Testa XY-Z d1-12 2"}) {
			t.Errorf("bodies %v, names not matched %q; want the body of both filters, and the other name given back", got, l.NamesNotMatched)
		}
	})
	t.Run("blank_filters_are_none", func(t *testing.T) {
		got := ask(ExobiologyQuery{System: " \t ", Bodies: []string{"", "   "}})
		if want := ask(ExobiologyQuery{}); !reflect.DeepEqual(got, want) {
			t.Errorf("blank filters gave %+v\nwant %+v", got, want)
		}
	})
	t.Run("newest_first", func(t *testing.T) {
		// Two bodies of the same time are ordered by address, then body id;
		// a body's genus list counts when later than its scans.
		x := bodyKey{address: 999, body: 8}
		l := ledger(organic(1, "Log", tubus, bodyB), organic(1, "Log", tubus, bodyA), organic(1, "Log", tubus, bodyC),
			organic(1, "Log", tubus, x), mapping(2, bodyC, tubusGenus))
		want := []bodyKey{bodyC, x, bodyA, bodyB}
		if len(l.Bodies) != len(want) {
			t.Fatalf("bodies %v, want %v", ids(l), want)
		}
		for i, b := range want {
			if l.Bodies[i].BodyID != b.body {
				t.Errorf("body %d is %d, want %d", i, l.Bodies[i].BodyID, b.body)
			}
		}
		// Runs newest first by their latest line.
		runs := bodyOf(t, ask(ExobiologyQuery{}), bodyA).Runs
		if len(runs) != 2 || !runs[0].LastAt.After(runs[1].LastAt) {
			t.Errorf("runs %+v, want the newest first", runs)
		}
	})
	t.Run("values_and_unsure", func(t *testing.T) {
		c := bodyOf(t, ask(ExobiologyQuery{}), bodyC).Runs[1]
		row, _ := gamedata.SpeciesBySymbol(concha)
		if c.Value != Some(row.Value) || c.Unsure != row.Unsure || row.Unsure == "" {
			t.Errorf("run %+v, want the table's value %d and its reason in doubt", c, row.Value)
		}
		a := bodyOf(t, ask(ExobiologyQuery{}), bodyA).Runs[1]
		if a.Value != Some(int64(tubusValue)) || a.Unsure != "" || a.SpeciesName != gamedata.Normalize(tubus) {
			t.Errorf("run %+v, want the table's value, no doubt, and its symbol as its name", a)
		}
		named := organic(1, "Log", tubus, bodyA)
		named.SpeciesText = Some("Tubus Conifer")
		if r := runsOf(ledger(named))[0]; r.SpeciesName != "Tubus Conifer" || r.Variant.Given || r.VariantName.Given || r.AnalysedAt.Given {
			t.Errorf("run %+v, want its display text and no variant", r)
		}
	})
	t.Run("value_not_known", func(t *testing.T) {
		r := bodyOf(t, ask(ExobiologyQuery{}), bodyC).Runs[0]
		if r.Value.Given || r.Unsure != "" || r.Genus.Given {
			t.Errorf("run %+v, want no value and no genus known", r)
		}
	})
	t.Run("totals_of_the_bodies_kept", func(t *testing.T) {
		row, _ := gamedata.SpeciesBySymbol(concha)
		for _, c := range []struct {
			q    ExobiologyQuery
			want ExobiologyTotals
		}{
			{ExobiologyQuery{}, ExobiologyTotals{Unsold: 3, UnsoldValue: tubusValue + row.Value, ValuesNotKnown: 1, ValuesUnsure: 1}},
			{ExobiologyQuery{System: "Testa Prime"}, ExobiologyTotals{Unsold: 1, UnsoldValue: tubusValue}},
			{ExobiologyQuery{System: "Testb", UnsoldOnly: true}, ExobiologyTotals{Unsold: 2, UnsoldValue: row.Value, ValuesNotKnown: 1, ValuesUnsure: 1}},
			{ExobiologyQuery{Bodies: []string{"Testa XY-Z d1-1 22"}}, ExobiologyTotals{}},
		} {
			if got := ask(c.q).Totals; got != c.want {
				t.Errorf("%+v: totals %+v, want %+v", c.q, got, c.want)
			}
		}
	})
	t.Run("unmatched_items_whatever_the_filter", func(t *testing.T) {
		s := exoState(append(fullRun(1, tubus, bodyA), sale(5, item(tubus, 1, 2), item(bacterium, 3, 4)))...)
		want := ExobiologyUnmatched{Items: 1, Value: 3, Bonus: 4}
		for _, q := range []ExobiologyQuery{{}, {System: "Nowhere"}, {Bodies: []string{"Nowhere"}}, {UnsoldOnly: true}} {
			if got := s.Exobiology(q).Unmatched; got != want {
				t.Errorf("%+v: unmatched %+v, want %+v", q, got, want)
			}
		}
	})
	t.Run("species_and_genera_bounded", func(t *testing.T) {
		var events []Event
		var genera []string
		for i := range MaxExobiologyGenera + 1 {
			genera = append(genera, fmt.Sprintf("$Codex_Ent_Madeup%02d_Genus_Name;", i))
		}
		events = append(events, mapping(1, bodyA, genera...))
		for i := range MaxExobiologySpecies + 1 {
			events = append(events, fullRun(10+4*i, fmt.Sprintf("$Codex_Ent_Tussocks_%02d_Name;", i+1), bodyA)...)
		}
		l := ledger(events...)
		b := bodyOf(t, l, bodyA)
		if len(b.Runs) != MaxExobiologySpecies || b.RunsLeftOut != 1 || b.Runs[0].Species != "codex_ent_tussocks_11" {
			t.Errorf("%d runs, %d left out, first %q; want %d, 1 and the newest", len(b.Runs), b.RunsLeftOut, b.Runs[0].Species, MaxExobiologySpecies)
		}
		if len(b.Genera) != MaxExobiologyGenera || b.GeneraLeftOut != 1 ||
			len(b.GeneraNotAnalysed) != MaxExobiologyGenera || b.GeneraNotAnalysedLeftOut != 1 {
			t.Errorf("body %+v, want %d genera of each list and one left out", b, MaxExobiologyGenera)
		}
		if l.Totals.Unsold != MaxExobiologySpecies+1 {
			t.Errorf("totals %+v, want every run counted, those left out too", l.Totals)
		}
	})
	t.Run("not_known_without_a_commander", func(t *testing.T) {
		l := applied(fullRun(1, tubus, bodyA)...).Exobiology(ExobiologyQuery{})
		if !reflect.DeepEqual(l, ExobiologyLedger{Known: NotInJournals}) {
			t.Errorf("ledger %+v, want it not known and empty", l)
		}
	})
	t.Run("counts_from", func(t *testing.T) {
		s := NewState()
		s.ApplyBatch(Batch{File: FileRef{NameTime: t0, Part: 1}, Header: Header{Known: true, Started: t0, GameVersion: "4.4.2.1", Part: 1},
			Events: traderLogin(0)})
		if l := s.Exobiology(ExobiologyQuery{}); !l.CountsFrom.Equal(t0) || l.CountsFromReason != CrimesCountFromOldestJournal {
			t.Errorf("counts from %v, %v; want the oldest file's start", l.CountsFrom, l.CountsFromReason)
		}
		s.missing = BeyondLookBack
		if l := s.Exobiology(ExobiologyQuery{}); l.CountsFromReason != CrimesCountFromLookBackLimit {
			t.Errorf("counts from %v, want the look-back limit", l.CountsFromReason)
		}
		if l := ledger(); !l.CountsFrom.IsZero() {
			t.Errorf("counts from %v, want zero when no header gave a start", l.CountsFrom)
		}
	})
	t.Run("the_query_is_not_changed", func(t *testing.T) {
		q := ExobiologyQuery{System: " Testb ", Bodies: []string{" testb 3 ", "Nowhere", " testb   3"}, UnsoldOnly: true}
		before := ExobiologyQuery{System: q.System, Bodies: slices.Clone(q.Bodies), UnsoldOnly: q.UnsoldOnly}
		ask(q)
		if !reflect.DeepEqual(q, before) {
			t.Errorf("query %+v after the call, want %+v", q, before)
		}
	})
}

func TestExobiologyRemovedByDeaths(t *testing.T) {
	// sum returns what deaths took out, asked of the pilot's whole ledger.
	sum := func(events ...Event) ExobiologyRemoved { return ledger(events...).RemovedByDeaths }
	want := func(t *testing.T, got, want ExobiologyRemoved) {
		t.Helper()
		if got != want {
			t.Errorf("removed by deaths %+v, want %+v", got, want)
		}
	}
	t.Run("an_analysed_species", func(t *testing.T) {
		l := ledger(append(fullRun(1, tubus, bodyA), Died{Stamp: st(6)})...)
		if b := bodyOf(t, l, bodyA); len(b.Runs) != 0 || l.Totals != (ExobiologyTotals{}) {
			t.Errorf("runs %+v, totals %+v; want none", b.Runs, l.Totals)
		}
		want(t, l.RemovedByDeaths, ExobiologyRemoved{Species: 1, Value: tubusValue, LastDeathAt: at(6)})
	})
	t.Run("the_last_death_that_took_one", func(t *testing.T) {
		// The third death, with nothing analysed since the second, takes none.
		want(t, sum(slices.Concat(fullRun(1, tubus, bodyA), []Event{Died{Stamp: st(6)}},
			fullRun(10, stratum, bodyC), []Event{Died{Stamp: st(16)}, organic(18, "Log", tubus, bodyA), Died{Stamp: st(20)}})...),
			ExobiologyRemoved{Species: 2, Value: tubusValue + stratumValue, LastDeathAt: at(16)})
	})
	t.Run("a_species_the_table_lacks", func(t *testing.T) {
		want(t, sum(slices.Concat(fullRun(1, tubus, bodyA), fullRun(5, madeUpSpecies, bodyA), []Event{Died{Stamp: st(10)}})...),
			ExobiologyRemoved{Species: 2, Value: tubusValue, ValuesNotKnown: 1, LastDeathAt: at(10)})
	})
	t.Run("a_value_in_doubt", func(t *testing.T) {
		row, ok := gamedata.SpeciesBySymbol(concha)
		if !ok || row.Unsure == "" {
			t.Fatalf("the row of %s is %+v, want one in doubt", concha, row)
		}
		want(t, sum(append(fullRun(1, concha, bodyA), Died{Stamp: st(6)})...),
			ExobiologyRemoved{Species: 1, Value: row.Value, ValuesUnsure: 1, LastDeathAt: at(6)})
	})
	t.Run("a_species_sold_before_the_death", func(t *testing.T) {
		want(t, sum(append(fullRun(1, tubus, bodyA), sale(5, item(tubus, tubusValue, 0)), Died{Stamp: st(6)})...), ExobiologyRemoved{})
	})
	t.Run("an_unfinished_run", func(t *testing.T) {
		want(t, sum(organic(1, "Log", tubus, bodyA), organic(2, "Sample", tubus, bodyA), organic(3, "Sample", tubus, bodyA),
			Died{Stamp: st(4)}), ExobiologyRemoved{})
	})
	t.Run("a_dropped_run_with_three_samples", func(t *testing.T) {
		events := []Event{organic(1, "Log", tubus, bodyA), organic(2, "Sample", tubus, bodyA), organic(3, "Sample", tubus, bodyA),
			organic(4, "Log", bacterium, bodyA)}
		wantRuns(t, ledger(events...), gamedata.Normalize(bacterium)+" logged", gamedata.Normalize(tubus)+" dropped")
		// Nor does an Analyse after the death make it one taken.
		want(t, sum(append(events, Died{Stamp: st(5)}, organic(6, "Analyse", tubus, bodyA))...), ExobiologyRemoved{})
	})
	t.Run("a_death_with_nothing_else", func(t *testing.T) {
		want(t, sum(Died{Stamp: st(1)}), ExobiologyRemoved{})
	})
	t.Run("a_sale_after_the_death", func(t *testing.T) {
		events := append(fullRun(1, tubus, bodyA), Died{Stamp: st(6)})
		before := sum(events...)
		l := ledger(append(events, sale(8, item(tubus, tubusValue, 7)))...)
		if l.Unmatched != (ExobiologyUnmatched{Items: 1, Value: tubusValue, Bonus: 7}) {
			t.Errorf("unmatched %+v, want the item sold after the death", l.Unmatched)
		}
		want(t, before, ExobiologyRemoved{Species: 1, Value: tubusValue, LastDeathAt: at(6)})
		want(t, l.RemovedByDeaths, before)
	})
	t.Run("another_commanders_deaths", func(t *testing.T) {
		s := exoState(append(fullRun(1, tubus, bodyA), Died{Stamp: st(6)}, login(10, other, otherFID))...)
		want(t, s.Exobiology(ExobiologyQuery{}).RemovedByDeaths, ExobiologyRemoved{})
		s.Apply(Died{Stamp: st(11)})
		s.Apply(login(12, pilot, pilotFID))
		want(t, s.Exobiology(ExobiologyQuery{}).RemovedByDeaths, ExobiologyRemoved{Species: 1, Value: tubusValue, LastDeathAt: at(6)})
	})

	// One species taken on a body of Testa Prime, and two, by a later death,
	// on a body of Testb. A third body, of Testb, has a run not sold.
	s := exoState(slices.Concat(
		[]Event{approached(1, "Testa Prime", "Testa 3", bodyA), approached(1, "Testb", "Testb 3", bodyC)},
		fullRun(2, tubus, bodyA), []Event{Died{Stamp: st(7)}},
		fullRun(10, stratum, bodyC), fullRun(14, bacterium, bodyC), []Event{Died{Stamp: st(19)}},
		fullRun(20, bacterium, bodyE),
	)...)
	first := ExobiologyRemoved{Species: 1, Value: tubusValue, LastDeathAt: at(7)}
	second := ExobiologyRemoved{Species: 2, Value: stratumValue + bacteriumValue, LastDeathAt: at(19)}
	both := ExobiologyRemoved{Species: 3, Value: tubusValue + stratumValue + bacteriumValue, LastDeathAt: at(19)}
	for _, c := range []struct {
		name string
		q    ExobiologyQuery
		want ExobiologyRemoved
	}{
		{"by_system", ExobiologyQuery{System: " testa  PRIME "}, first},
		{"by_body", ExobiologyQuery{Bodies: []string{"testb 3"}}, second},
		{"by_a_name_of_neither", ExobiologyQuery{Bodies: []string{"Nowhere 1"}}, ExobiologyRemoved{}},
		{"by_a_system_of_neither", ExobiologyQuery{System: "Nowhere"}, ExobiologyRemoved{}},
		{"by_the_system_of_one_and_the_body_of_the_other", ExobiologyQuery{System: "Testa Prime", Bodies: []string{"Testb 3"}}, ExobiologyRemoved{}},
		{"everything", ExobiologyQuery{}, both},
	} {
		t.Run(c.name, func(t *testing.T) { want(t, s.Exobiology(c.q).RemovedByDeaths, c.want) })
	}
	for _, c := range []struct {
		name   string
		q      ExobiologyQuery
		want   ExobiologyRemoved
		bodies []BodyID
	}{
		{"unsold_only_by_system", ExobiologyQuery{System: "Testa Prime", UnsoldOnly: true}, first, []BodyID{}},
		{"unsold_only_everything", ExobiologyQuery{UnsoldOnly: true}, both, []BodyID{bodyE.body}},
	} {
		t.Run(c.name, func(t *testing.T) {
			l := s.Exobiology(c.q)
			want(t, l.RemovedByDeaths, c.want)
			if got := ids(l); !slices.Equal(got, c.bodies) {
				t.Errorf("bodies %v, want %v: none whose only analyses a death took", got, c.bodies)
			}
		})
	}
	t.Run("sums_never_wrap", func(t *testing.T) {
		d := ExobiologyRemoved{Value: math.MaxInt64}
		d.add([]removedRun{{run: &heldRun{species: gamedata.Normalize(tubus), progress: ExobiologyAnalysed}, died: at(1)}})
		want(t, d, ExobiologyRemoved{Species: 1, Value: math.MaxInt64, LastDeathAt: at(1)})
	})
}

func TestExobiologyProgressWords(t *testing.T) {
	want := []ExobiologyProgress{"logged", "sampled_once", "sampled_twice", "analysed", "dropped"}
	got := AllExobiologyProgress()
	if !slices.Equal(got, want) {
		t.Errorf("words %q, want %q", got, want)
	}
	got[0] = "changed"
	if AllExobiologyProgress()[0] != "logged" {
		t.Error("a caller changed the closed list through the slice it was given")
	}
}

// exobiologyFrom asks a Tracker the exobiology question.
func exobiologyFrom(t *testing.T, tr *Tracker, q ExobiologyQuery) ExobiologyView {
	t.Helper()
	v, err := tr.Exobiology(t.Context(), q)
	if err != nil {
		t.Fatalf("Exobiology: %v", err)
	}
	return v
}

func TestExobiologyNeedsTheWholeLookBack(t *testing.T) {
	t.Run("reads_every_file_inside_the_look_back", func(t *testing.T) {
		src := source(
			file(-200, append(traderLogin(-200*1440), fullRun(-200*1440+1, bacterium, bodyA)...)...),
			file(-170, append(traderLogin(-170*1440), fullRun(-170*1440+1, tubus, bodyA)...)...),
			file(-10, traderLogin(-10*1440)...),
			file(0, traderLogin(0)...),
		)
		v := exobiologyFrom(t, track(src), ExobiologyQuery{})
		if v.Counts.FilesWalked != 3 || src.olderCalls != 3 {
			t.Errorf("%d files walked after %d Older calls, want 3 and 3: every file inside the cap, not the one past it", v.Counts.FilesWalked, src.olderCalls)
		}
		l := v.Exobiology
		wantRuns(t, l, gamedata.Normalize(tubus)+" analysed")
		if l.CountsFromReason != CrimesCountFromLookBackLimit || !l.CountsFrom.Equal(t0.AddDate(0, 0, -170)) {
			t.Errorf("counts from %v, %v; want the start of the oldest file inside the cap", l.CountsFrom, l.CountsFromReason)
		}
		if !v.TakenAt.Equal(t0.Add(24 * time.Hour)) {
			t.Errorf("taken at %v, want the Tracker's clock", v.TakenAt)
		}
	})
	t.Run("reads_no_side_file", func(t *testing.T) {
		src := source(file(0, append(traderLogin(0), fullRun(1, tubus, bodyA)...)...))
		exobiologyFrom(t, track(src), ExobiologyQuery{})
		if n := src.statusCalls + src.modulePowerCalls + src.routeCalls + src.cargoCalls + src.marketCalls; n != 0 {
			t.Errorf("the question read a side file %d times", n)
		}
	})
	t.Run("the_same_whatever_was_asked_before", func(t *testing.T) {
		folder := func() *fakeSource {
			return source(
				file(-2, slices.Concat(traderLogin(-2880), []Event{approached(-2879, "Testa", "Testa 3", bodyA)},
					fullRun(-2878, tubus, bodyA), fullRun(-2870, bacterium, bodyA))...),
				file(-1, slices.Concat(traderLogin(-1440), []Event{mapping(-1439, bodyA, tubusGenus, bacterialGenus, stratumGenus)},
					[]Event{sale(-1430, item(bacterium, bacteriumValue, 0), item(stratum, stratumValue, 0))})...),
				file(0, append(session(0, pilot, pilotFID, "Sol", 1000), organic(2, "Log", stratum, bodyA))...),
			)
		}
		asked := map[string]func(t *testing.T, tr *Tracker){
			"status":             func(t *testing.T, tr *Tracker) { status(t, tr) },
			"place":              func(t *testing.T, tr *Tracker) { place(t, tr) },
			"vouchers":           func(t *testing.T, tr *Tracker) { vouchersFrom(t, tr) },
			"fines_and_bounties": func(t *testing.T, tr *Tracker) { finesFrom(t, tr) },
			"trades":             func(t *testing.T, tr *Tracker) { tradesFrom(t, tr) },
			"exobiology":         func(t *testing.T, tr *Tracker) { exobiologyFrom(t, tr, ExobiologyQuery{UnsoldOnly: true}) },
		}
		first := exobiologyFrom(t, track(folder()), ExobiologyQuery{}).Exobiology
		if b := bodyOf(t, first, bodyA); len(b.Runs) != 3 || b.Name != Some("Testa 3") || !b.Mapped || first.Unmatched.Items != 1 {
			t.Fatalf("the folder's answer is thin: %+v; the test compares too little", first)
		}
		for question, ask := range asked {
			tr := track(folder())
			ask(t, tr)
			if got := exobiologyFrom(t, tr, ExobiologyQuery{}).Exobiology; !reflect.DeepEqual(got, first) {
				t.Errorf("after %s: %+v\nwant %+v, as when asked first", question, got, first)
			}
		}
	})
	t.Run("newer_game_warning", func(t *testing.T) {
		v := exobiologyFrom(t, track(source(versionFile(0, "99.0.0.0", true))), ExobiologyQuery{})
		if n := newerGameWarnings(t, v.Warnings); n != 1 {
			t.Errorf("%d warnings of a newer game in %+v, want 1", n, v.Warnings)
		}
		v = exobiologyFrom(t, track(source(versionFile(0, gamedata.CheckedGameVersion, true))), ExobiologyQuery{})
		if n := newerGameWarnings(t, v.Warnings); n != 0 {
			t.Errorf("%d warnings of a newer game for the checked version, want 0", n)
		}
	})
}
