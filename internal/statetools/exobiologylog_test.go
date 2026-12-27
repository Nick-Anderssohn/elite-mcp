package statetools_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/statetools"
)

// exobiologyLog is the tool's name, as a client calls it.
const exobiologyLog = "exobiology_log"

// The made-up times of a view of the exobiology log: the log counts from
// exoFrom; exoAt1 is the oldest line, exoAt4 the newest; exoSoldAt is a
// sale's.
var (
	exoFrom   = fixedNow.Add(-50 * time.Hour)
	exoAt1    = fixedNow.Add(-8 * time.Hour)
	exoAt2    = fixedNow.Add(-7 * time.Hour)
	exoAt3    = fixedNow.Add(-6 * time.Hour)
	exoAt4    = fixedNow.Add(-5 * time.Hour)
	exoSoldAt = fixedNow.Add(-4 * time.Hour)
)

// exoGenus is a genus as commander gives it, named by the table.
func exoGenus(name string) commander.ExobiologyGenus {
	key := strings.ToLower(name)
	return commander.ExobiologyGenus{Symbol: "sym_" + key, Key: commander.Some(key), Name: name}
}

// exoRun is a run of a species of a genus with a progress, as commander gives
// it, with a variant and no value.
func exoRun(genus, species string, p commander.ExobiologyProgress, at time.Time) commander.ExobiologyRun {
	r := commander.ExobiologyRun{
		Genus:   commander.Some(exoGenus(genus)),
		Species: "sym_" + strings.ToLower(strings.ReplaceAll(species, " ", "_")), SpeciesName: species,
		Variant: commander.Some("sym_variant"), VariantName: commander.Some(species + " - Grey"),
		Progress: p, LastAt: at,
	}
	if p == commander.ExobiologyAnalysed {
		r.AnalysedAt = commander.Some(at)
	}
	return r
}

// valued gives a run a base value, and a reason it is in doubt when unsure is
// not empty.
func valued(r commander.ExobiologyRun, value int64, unsure string) commander.ExobiologyRun {
	r.Value, r.Unsure = commander.Some(value), unsure
	return r
}

// soldFor marks a run sold with a sale's value and bonus.
func soldFor(r commander.ExobiologyRun, value, bonus int64) commander.ExobiologyRun {
	r.Sold, r.Sale = true, commander.Some(commander.ExobiologySale{Value: value, Bonus: bonus, At: exoSoldAt})
	return r
}

// concha's reason is a made-up reason for a value in doubt.
const conchaReason = "Most sources give one value, and two give another."

// marsBody is a body named and mapped with three genera, one of them not
// analysed, and three runs: one analysed and sold, one analysed and not sold,
// and one dropped.
func marsBody() commander.ExobiologyBody {
	return commander.ExobiologyBody{
		System: commander.Some("Sol"), BodyID: 4, Name: commander.Some("Mars"), Mapped: true,
		Genera:            []commander.ExobiologyGenus{exoGenus("Bacterium"), exoGenus("Fungoida"), exoGenus("Osseus")},
		GeneraNotAnalysed: []commander.ExobiologyGenus{exoGenus("Fungoida")},
		Runs: []commander.ExobiologyRun{
			valued(exoRun("Osseus", "Osseus Fractus", commander.ExobiologyAnalysed, exoAt3), 4027800, ""),
			valued(exoRun("Fungoida", "Fungoida Setisis", commander.ExobiologyDropped, exoAt2), 1670100, ""),
			soldFor(valued(exoRun("Bacterium", "Bacterium Aurasus", commander.ExobiologyAnalysed, exoAt1), 1000000, ""), 1000000, 4000000),
		},
	}
}

// unnamedBody is a body no line named, in a system a line named, not mapped,
// with one run whose value is in doubt.
func unnamedBody() commander.ExobiologyBody {
	return commander.ExobiologyBody{
		System: commander.Some("Alpha Centauri"), BodyID: 5,
		Genera: []commander.ExobiologyGenus{},
		Runs: []commander.ExobiologyRun{
			valued(exoRun("Concha", "Concha Biconcavis", commander.ExobiologySampledTwice, exoAt4), 19010800, conchaReason),
		},
	}
}

// titanBody is a body named and mapped with no genera, and no runs.
func titanBody() commander.ExobiologyBody {
	return commander.ExobiologyBody{
		System: commander.Some("Sol"), BodyID: 9, Name: commander.Some("Titan"), Mapped: true,
		Genera: []commander.ExobiologyGenus{}, GeneraNotAnalysed: []commander.ExobiologyGenus{},
	}
}

// theExoBodies are the three made-up bodies, newest first, as commander gives
// them.
func theExoBodies() []commander.ExobiologyBody {
	return []commander.ExobiologyBody{unnamedBody(), marsBody(), titanBody()}
}

// exoView is a view of the log with the bodies given, made-up totals and one
// unmatched sale item, counting from the oldest journal.
func exoView(bodies ...commander.ExobiologyBody) commander.ExobiologyView {
	return commander.ExobiologyView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 300, FilesWalked: 6}},
		Exobiology: commander.ExobiologyLedger{
			Known: commander.KnownYes, Bodies: bodies,
			Totals:     commander.ExobiologyTotals{Unsold: 1, UnsoldValue: 4027800},
			Unmatched:  commander.ExobiologyUnmatched{Items: 1, Value: 5853800, Bonus: 0},
			CountsFrom: exoFrom, CountsFromReason: commander.CrimesCountFromOldestJournal,
		},
	}
}

// exoNotKnown is a view in which the log is not known, for the reason k.
func exoNotKnown(k commander.Known) commander.ExobiologyView {
	return commander.ExobiologyView{
		Meta:       commander.Meta{TakenAt: fixedNow, Game: commander.GameIsStarting},
		Exobiology: commander.ExobiologyLedger{Known: k},
	}
}

// exoAnswer is the answer of exobiology_log to args, given v.
func exoAnswer(t *testing.T, v commander.ExobiologyView, args map[string]any) (string, map[string]any) {
	t.Helper()
	return answerTo(t, &fakeTracker{exobiology: v}, exobiologyLog, args)
}

// wantMarsRecord is marsBody as the answer gives it.
func wantMarsRecord() any {
	return decodeList(`[{"system": "Sol", "body": "Mars", "mapped": true,
		"genera": ["Bacterium", "Fungoida", "Osseus"], "genera_not_analysed": ["Fungoida"],
		"species": [
			{"genus": "Osseus", "species": "Osseus Fractus", "variant": "Osseus Fractus - Grey", "progress": "analysed",
			 "base_value_cr": 4027800, "sold": false},
			{"genus": "Fungoida", "species": "Fungoida Setisis", "variant": "Fungoida Setisis - Grey", "progress": "dropped",
			 "base_value_cr": 1670100},
			{"genus": "Bacterium", "species": "Bacterium Aurasus", "variant": "Bacterium Aurasus - Grey", "progress": "analysed",
			 "base_value_cr": 1000000, "sold": true, "sold_at": "` + timestamp(exoSoldAt) + `",
			 "sale_value_cr": 1000000, "sale_bonus_cr": 4000000}
		]}]`)[0]
}

func TestExobiologyLogBuildsOutput(t *testing.T) {
	t.Run("every_field_of_a_record", func(t *testing.T) {
		cs, logs := connect(t, &fakeTracker{exobiology: exoView(theExoBodies()...)})
		_, got := mcptest.Answer(t, callTool(t, cs, exobiologyLog, map[string]any{}))
		rows := rowsOf(t, got, "body_records")
		if len(rows) != 3 {
			t.Fatalf("body_records has %d records, want 3: %v", len(rows), rows)
		}
		if !reflect.DeepEqual(any(rows[1]), wantMarsRecord()) {
			t.Errorf("Mars = %v\nwant   %v", rows[1], wantMarsRecord())
		}
		for k, want := range map[string]any{
			"counts_from": timestamp(exoFrom), "counts_from_reason": "oldest_journal", "total": 3.0, "page": 0.0,
		} {
			if got[k] != want {
				t.Errorf("%s = %v, want %v", k, got[k], want)
			}
		}
		requireAbsent(t, got, "next_page", "no_record")
		if len(notKnownParts(t, got)) != 0 || len(warningsOf(t, got)) != 0 {
			t.Errorf("not_known %v, warnings %v; want neither", got["not_known"], got["warnings"])
		}
		// The call's log line holds counts, and no value of the answer.
		recs := logs.ToolCalls(t)
		if len(recs) != 1 {
			t.Fatalf("got %d tool call log lines, want 1", len(recs))
		}
		line := fmt.Sprint(recs[0])
		for _, value := range []string{"Mars", "Sol", "Bacterium", "Osseus Fractus", "Alpha Centauri", "4027800"} {
			if strings.Contains(line, value) {
				t.Errorf("the log line holds %q, a value of the answer: %s", value, line)
			}
		}
	})

	t.Run("a_body_not_named", func(t *testing.T) {
		_, got := exoAnswer(t, exoView(unnamedBody()), map[string]any{})
		r := rowsOf(t, got, "body_records")[0]
		if r["body_id"] != 5.0 || r["system"] != "Alpha Centauri" {
			t.Errorf("body_id %v, system %v; want 5 and Alpha Centauri", r["body_id"], r["system"])
		}
		if _, ok := r["body"]; ok {
			t.Errorf("a body no line named has a name: %v", r)
		}
		// A body whose system no line named either shows its id alone.
		b := unnamedBody()
		b.System = commander.Opt[string]{}
		_, got = exoAnswer(t, exoView(b), map[string]any{})
		r = rowsOf(t, got, "body_records")[0]
		if _, ok := r["system"]; ok || r["body_id"] != 5.0 {
			t.Errorf("a body and system no line named = %v, want body_id alone", r)
		}
		// A body named has no body_id.
		_, got = exoAnswer(t, exoView(marsBody()), map[string]any{})
		if r := rowsOf(t, got, "body_records")[0]; r["body_id"] != nil {
			t.Errorf("a body named has body_id %v", r["body_id"])
		}
	})

	t.Run("not_mapped", func(t *testing.T) {
		_, got := exoAnswer(t, exoView(unnamedBody()), map[string]any{})
		r := rowsOf(t, got, "body_records")[0]
		if r["mapped"] != false || !reflect.DeepEqual(r["genera"], []any{}) {
			t.Errorf("mapped %v, genera %v; want false and an empty list", r["mapped"], r["genera"])
		}
		if _, ok := r["genera_not_analysed"]; ok {
			t.Errorf("a body not mapped has genera_not_analysed: %v", r)
		}
	})

	t.Run("mapped_with_no_genera", func(t *testing.T) {
		_, got := exoAnswer(t, exoView(titanBody()), map[string]any{})
		r := rowsOf(t, got, "body_records")[0]
		want := map[string]any{"system": "Sol", "body": "Titan", "mapped": true, "genera": []any{}, "genera_not_analysed": []any{}, "species": []any{}}
		if !reflect.DeepEqual(r, want) {
			t.Errorf("Titan = %v\nwant    %v", r, want)
		}
	})

	t.Run("the_five_progress_words", func(t *testing.T) {
		b := unnamedBody()
		b.Runs = nil
		for i, p := range commander.AllExobiologyProgress() {
			b.Runs = append(b.Runs, exoRun("Stratum", fmt.Sprintf("Stratum %d", i), p, exoAt1))
		}
		_, got := exoAnswer(t, exoView(b), map[string]any{})
		species := rowsOf(t, got, "body_records")[0]["species"].([]any)
		var words []any
		for _, s := range species {
			r := s.(map[string]any)
			words = append(words, r["progress"])
			if _, ok := r["sold"]; ok != (r["progress"] == "analysed") {
				t.Errorf("%v: sold given %t, want given on an analysed species alone", r["progress"], ok)
			}
		}
		want := []any{"logged", "sampled_once", "sampled_twice", "analysed", "dropped"}
		if !reflect.DeepEqual(words, want) {
			t.Errorf("progress words = %v, want %v", words, want)
		}
	})

	t.Run("sold_and_not_sold", func(t *testing.T) {
		b := marsBody()
		b.Runs[2].Sale.Value.Bonus = 0
		_, got := exoAnswer(t, exoView(b), map[string]any{})
		species := rowsOf(t, got, "body_records")[0]["species"].([]any)
		sold := species[2].(map[string]any)
		if sold["sold"] != true || sold["sold_at"] != timestamp(exoSoldAt) || sold["sale_value_cr"] != 1000000.0 || sold["sale_bonus_cr"] != 0.0 {
			t.Errorf("the species sold = %v, want sold with its time, its value and a bonus of 0 shown", sold)
		}
		unsold := species[0].(map[string]any)
		if unsold["sold"] != false {
			t.Errorf("the analysed species not sold has sold %v, want false", unsold["sold"])
		}
		for _, k := range []string{"sold_at", "sale_value_cr", "sale_bonus_cr"} {
			if _, ok := unsold[k]; ok {
				t.Errorf("the species not sold has %s: %v", k, unsold)
			}
		}
	})

	t.Run("value_not_known", func(t *testing.T) {
		b := marsBody()
		b.Runs = []commander.ExobiologyRun{exoRun("Exampla", "Exampla Prima", commander.ExobiologyAnalysed, exoAt1)}
		b.Runs[0].Genus = commander.Opt[commander.ExobiologyGenus]{}
		_, got := exoAnswer(t, exoView(b), map[string]any{})
		r := rowsOf(t, got, "body_records")[0]["species"].([]any)[0].(map[string]any)
		for _, k := range []string{"base_value_cr", "value_unsure", "genus"} {
			if _, ok := r[k]; ok {
				t.Errorf("a species with no value and no genus has %s: %v", k, r)
			}
		}
	})

	t.Run("value_unsure", func(t *testing.T) {
		_, got := exoAnswer(t, exoView(unnamedBody()), map[string]any{})
		r := rowsOf(t, got, "body_records")[0]["species"].([]any)[0].(map[string]any)
		if r["value_unsure"] != conchaReason || r["base_value_cr"] != 19010800.0 {
			t.Errorf("value_unsure %v, base_value_cr %v; want the table's reason and the value", r["value_unsure"], r["base_value_cr"])
		}
	})

	t.Run("unsold_totals", func(t *testing.T) {
		v := exoView(theExoBodies()...)
		v.Exobiology.Totals = commander.ExobiologyTotals{Unsold: 4, UnsoldValue: 24038600, ValuesNotKnown: 1, ValuesUnsure: 1}
		_, got := exoAnswer(t, v, map[string]any{"limit": 1})
		want := map[string]any{"species": 4.0, "base_value_cr": 24038600.0, "values_not_known": 1.0, "values_unsure": 1.0}
		if !reflect.DeepEqual(got["unsold"], want) {
			t.Errorf("unsold = %v, want %v, of every page", got["unsold"], want)
		}
		// Zeros are shown whenever the log is known.
		v = exoView()
		v.Exobiology.Totals = commander.ExobiologyTotals{}
		_, got = exoAnswer(t, v, map[string]any{})
		want = map[string]any{"species": 0.0, "base_value_cr": 0.0, "values_not_known": 0.0, "values_unsure": 0.0}
		if !reflect.DeepEqual(got["unsold"], want) {
			t.Errorf("unsold of an empty log = %v, want %v", got["unsold"], want)
		}
	})

	t.Run("unmatched_sales_only_when_given", func(t *testing.T) {
		_, got := exoAnswer(t, exoView(theExoBodies()...), map[string]any{})
		want := map[string]any{"items": 1.0, "value_cr": 5853800.0, "bonus_cr": 0.0}
		if !reflect.DeepEqual(got["unmatched_sales"], want) {
			t.Errorf("unmatched_sales = %v, want %v", got["unmatched_sales"], want)
		}
		v := exoView(theExoBodies()...)
		v.Exobiology.Unmatched = commander.ExobiologyUnmatched{}
		_, got = exoAnswer(t, v, map[string]any{})
		requireAbsent(t, got, "unmatched_sales")
	})

	t.Run("no_record_with_bodies", func(t *testing.T) {
		v := exoView(marsBody())
		v.Exobiology.NamesNotMatched = []string{"Pluto", "Eris"}
		_, got := exoAnswer(t, v, map[string]any{"bodies": []string{"mars", " Pluto ", "Eris"}})
		if !reflect.DeepEqual(got["no_record"], []any{"Pluto", "Eris"}) {
			t.Errorf("no_record = %v, want the view's names in its order", got["no_record"])
		}
		// Every name found gives an empty no_record, not none.
		v.Exobiology.NamesNotMatched = []string{}
		_, got = exoAnswer(t, v, map[string]any{"bodies": []string{"Mars"}})
		if !reflect.DeepEqual(got["no_record"], []any{}) {
			t.Errorf("no_record = %v, want an empty list", got["no_record"])
		}
	})

	t.Run("no_record_absent_without_bodies", func(t *testing.T) {
		_, got := exoAnswer(t, exoView(theExoBodies()...), map[string]any{"system": "Sol"})
		requireAbsent(t, got, "no_record")
	})

	t.Run("the_page", func(t *testing.T) {
		v := exoView(theExoBodies()...)
		_, got := exoAnswer(t, v, map[string]any{"limit": 2})
		if n := len(rowsOf(t, got, "body_records")); n != 2 || got["next_page"] != 1.0 || got["total"] != 3.0 || got["page"] != 0.0 {
			t.Errorf("page 0 of 2 lists %d, next_page %v, total %v, page %v; want 2, 1, 3, 0", n, got["next_page"], got["total"], got["page"])
		}
		_, got = exoAnswer(t, v, map[string]any{"limit": 2, "page": 1})
		rows := rowsOf(t, got, "body_records")
		if len(rows) != 1 || rows[0]["body"] != "Titan" || got["total"] != 3.0 || got["page"] != 1.0 {
			t.Errorf("page 1 of 2 = %v, total %v, page %v; want Titan alone, 3, 1", rows, got["total"], got["page"])
		}
		requireAbsent(t, got, "next_page")
	})

	t.Run("default_limit", func(t *testing.T) {
		var bodies []commander.ExobiologyBody
		for range commander.DefaultExobiologyRows + 1 {
			bodies = append(bodies, titanBody())
		}
		_, got := exoAnswer(t, exoView(bodies...), map[string]any{})
		if n := len(rowsOf(t, got, "body_records")); n != commander.DefaultExobiologyRows || got["next_page"] != 1.0 {
			t.Errorf("a call with no limit gives %d bodies and next_page %v, want %d and 1", n, got["next_page"], commander.DefaultExobiologyRows)
		}
	})

	t.Run("past_the_last_page", func(t *testing.T) {
		_, got := exoAnswer(t, exoView(theExoBodies()...), map[string]any{"page": 5})
		if rows := rowsOf(t, got, "body_records"); len(rows) != 0 || got["total"] != 3.0 || got["page"] != 5.0 {
			t.Errorf("a page past the last lists %v, total %v, page %v; want none, 3, 5", rows, got["total"], got["page"])
		}
		requireAbsent(t, got, "next_page")
		if got["unsold"] == nil || got["unmatched_sales"] == nil {
			t.Errorf("unsold %v, unmatched_sales %v; want both, of every page", got["unsold"], got["unmatched_sales"])
		}
	})

	t.Run("genera_and_species_left_out", func(t *testing.T) {
		b := marsBody()
		b.GeneraLeftOut, b.GeneraNotAnalysedLeftOut, b.RunsLeftOut = 3, 2, 1
		_, got := exoAnswer(t, exoView(b), map[string]any{})
		r := rowsOf(t, got, "body_records")[0]
		for k, want := range map[string]any{"genera_left_out": 3.0, "genera_not_analysed_left_out": 2.0, "species_left_out": 1.0} {
			if r[k] != want {
				t.Errorf("%s = %v, want the view's %v", k, r[k], want)
			}
		}
		// A count of 0 is left out.
		_, got = exoAnswer(t, exoView(marsBody()), map[string]any{})
		requireAbsent(t, rowsOf(t, got, "body_records")[0], "genera_left_out", "genera_not_analysed_left_out", "species_left_out")
	})

	t.Run("log_not_known", func(t *testing.T) {
		for _, k := range []commander.Known{commander.NotInJournals, commander.BeyondLookBack, commander.NotWrittenYet} {
			_, got := exoAnswer(t, exoNotKnown(k), map[string]any{"limit": 2, "page": 1, "system": "Sol"})
			want := map[string]any{"body_records": []any{}}
			if own := ownProperties(got); !reflect.DeepEqual(own, want) {
				t.Errorf("%v: answer = %v, want an empty body_records alone", k, own)
			}
			if parts := notKnownParts(t, got); !reflect.DeepEqual(parts, []string{"body_records"}) {
				t.Errorf("%v: not_known parts = %v, want body_records", k, parts)
			}
			e := notKnownEntry(t, got, "body_records")
			if e["why"] == "" || e["how_to_get_it"] == "" {
				t.Errorf("%v: not_known entry %v lacks why or how", k, e)
			}
		}
		// Not known with bodies: no no_record either.
		_, got := exoAnswer(t, exoNotKnown(commander.NotInJournals), map[string]any{"bodies": []string{"Mars"}})
		requireAbsent(t, got, "no_record")
	})

	t.Run("query_passed_on", func(t *testing.T) {
		for _, c := range []struct {
			args map[string]any
			want commander.ExobiologyQuery
		}{
			{map[string]any{}, commander.ExobiologyQuery{}},
			{map[string]any{"system": "  alpha   CENTAURI ", "unsold_only": true}, commander.ExobiologyQuery{System: "  alpha   CENTAURI ", UnsoldOnly: true}},
			{map[string]any{"bodies": []string{" mars ", "Alpha  Centauri A 1", "Mars"}}, commander.ExobiologyQuery{Bodies: []string{" mars ", "Alpha  Centauri A 1", "Mars"}}},
			{map[string]any{"bodies": []string{" mars "}, "system": "   "}, commander.ExobiologyQuery{System: "   ", Bodies: []string{" mars "}}},
		} {
			fake := &fakeTracker{exobiology: exoView(theExoBodies()...)}
			cs, _ := connect(t, fake)
			mcptest.Answer(t, callTool(t, cs, exobiologyLog, c.args))
			if len(fake.queries) != 1 {
				t.Fatalf("%v: the tracker was asked %d times, want once", c.args, len(fake.queries))
			}
			got := fake.queries[0]
			if got.System != c.want.System || got.UnsoldOnly != c.want.UnsoldOnly || !slices.Equal(got.Bodies, c.want.Bodies) {
				t.Errorf("%v: the query = %+v, want %+v, as typed", c.args, got, c.want)
			}
		}
		// An empty list of bodies is none.
		fake := &fakeTracker{exobiology: exoView(theExoBodies()...)}
		cs, _ := connect(t, fake)
		mcptest.Answer(t, callTool(t, cs, exobiologyLog, map[string]any{"bodies": []string{}, "system": "Sol"}))
		if len(fake.queries) != 1 || len(fake.queries[0].Bodies) != 0 || fake.queries[0].System != "Sol" {
			t.Errorf("an empty bodies with system asked %+v, want system alone", fake.queries)
		}
	})

	t.Run("figures_are_commanders", func(t *testing.T) {
		// Figures at the int64 limits and counts that a recount of the
		// records would not give: an answer that worked them out itself
		// would differ.
		b := marsBody()
		b.GeneraNotAnalysed = []commander.ExobiologyGenus{exoGenus("Bacterium")} // analysed on the body, yet the view's
		b.GeneraLeftOut, b.GeneraNotAnalysedLeftOut, b.RunsLeftOut = 7, 9, 11
		b.Runs[0].Value = commander.Some(int64(math.MaxInt64))
		b.Runs[2].Sale.Value.Value, b.Runs[2].Sale.Value.Bonus = math.MaxInt64, math.MaxInt64
		v := exoView(b)
		v.Exobiology.Totals = commander.ExobiologyTotals{Unsold: 17, UnsoldValue: math.MaxInt64, ValuesNotKnown: 13, ValuesUnsure: 12}
		v.Exobiology.Unmatched = commander.ExobiologyUnmatched{Items: 3, Value: math.MaxInt64, Bonus: math.MaxInt64}
		text, _ := exoAnswer(t, v, map[string]any{})
		got := decodeNumbers(t, text)
		max := json.Number(fmt.Sprint(int64(math.MaxInt64)))
		wantUnsold := map[string]any{"species": json.Number("17"), "base_value_cr": max, "values_not_known": json.Number("13"), "values_unsure": json.Number("12")}
		if !reflect.DeepEqual(got["unsold"], wantUnsold) {
			t.Errorf("unsold = %v, want commander's %v", got["unsold"], wantUnsold)
		}
		wantUnmatched := map[string]any{"items": json.Number("3"), "value_cr": max, "bonus_cr": max}
		if !reflect.DeepEqual(got["unmatched_sales"], wantUnmatched) {
			t.Errorf("unmatched_sales = %v, want commander's %v", got["unmatched_sales"], wantUnmatched)
		}
		r := got["body_records"].([]any)[0].(map[string]any)
		if !reflect.DeepEqual(r["genera_not_analysed"], []any{"Bacterium"}) {
			t.Errorf("genera_not_analysed = %v, want the view's, as given", r["genera_not_analysed"])
		}
		for k, want := range map[string]json.Number{"genera_left_out": "7", "genera_not_analysed_left_out": "9", "species_left_out": "11"} {
			if r[k] != want {
				t.Errorf("%s = %v, want the view's %v", k, r[k], want)
			}
		}
		species := r["species"].([]any)
		if s := species[0].(map[string]any); s["base_value_cr"] != max {
			t.Errorf("base_value_cr = %v, want the view's %v", s["base_value_cr"], max)
		}
		if s := species[2].(map[string]any); s["sale_value_cr"] != max || s["sale_bonus_cr"] != max {
			t.Errorf("sale_value_cr %v, sale_bonus_cr %v; want the view's %v", s["sale_value_cr"], s["sale_bonus_cr"], max)
		}
	})

	t.Run("warnings_passed_on", func(t *testing.T) {
		v := exoView(theExoBodies()...)
		v.LoginArriving = true
		v.Warnings = largestWarnings()
		_, got := exoAnswer(t, v, map[string]any{})
		if n := len(warningsOf(t, got)); n != len(largestWarnings()) {
			t.Errorf("the answer has %d warnings, want the view's %d", n, len(largestWarnings()))
		}
		if got["login_in_progress"] != true {
			t.Errorf("login_in_progress = %v, want true", got["login_in_progress"])
		}
		_, got = exoAnswer(t, exoView(theExoBodies()...), map[string]any{})
		if n := len(warningsOf(t, got)); n != 0 {
			t.Errorf("a view with no warning gives %d, want none: the tool adds none", n)
		}
	})
}

// The refusals of exobiology_log, word for word.
var wantExobiologyRefusals = map[string]string{
	"bodiesAskedAlone": "bodies is asked alone: it gives every species of each body named, sold or not, whatever its system. " +
		"Call again with bodies and without system and unsold_only, or without bodies.",
	"blankBodyName": "A name of bodies is empty or only spaces. Give each body by its name, such as Mars, or leave bodies out.",
	"longBodyName":  "A name of bodies has more than 100 characters, the most a name may have. Give each body by its name, such as Mars.",
}

// bodyNamesOf returns n made-up body names.
func bodyNamesOf(n int) []string {
	var out []string
	for i := range n {
		out = append(out, fmt.Sprintf("Body %d", i))
	}
	return out
}

func TestExobiologyLogArguments(t *testing.T) {
	if !reflect.DeepEqual(statetools.ExobiologyLogRefusals, wantExobiologyRefusals) {
		t.Fatalf("the refusals = %v\nwant %v", statetools.ExobiologyLogRefusals, wantExobiologyRefusals)
	}
	if statetools.MaxNameRunes != 100 {
		t.Fatalf("the most characters of a name = %d, want 100", statetools.MaxNameRunes)
	}
	accepted := func(t *testing.T, args map[string]any) {
		t.Helper()
		fake := &fakeTracker{exobiology: exoView(theExoBodies()...)}
		cs, _ := connect(t, fake)
		mcptest.Answer(t, callTool(t, cs, exobiologyLog, args))
		if fake.calls != 1 {
			t.Errorf("%v asked the tracker %d times, want once", args, fake.calls)
		}
	}
	refused := func(t *testing.T, args map[string]any, refusal string) {
		t.Helper()
		if text := errorTextOf(t, &fakeTracker{exobiology: exoView(theExoBodies()...)}, exobiologyLog, args); text != wantExobiologyRefusals[refusal] {
			t.Errorf("%v is refused with %q, want %q", args, text, wantExobiologyRefusals[refusal])
		}
	}

	t.Run("too_many_names", func(t *testing.T) {
		fake := &fakeTracker{exobiology: exoView(theExoBodies()...)}
		cs, _ := connect(t, fake)
		refusedUnasked(t, cs, fake, exobiologyLog, []map[string]any{{"bodies": bodyNamesOf(commander.MaxNamedBodies + 1)}})
		accepted(t, map[string]any{"bodies": bodyNamesOf(commander.MaxNamedBodies)})
	})

	t.Run("a_blank_name", func(t *testing.T) {
		for _, name := range []string{"", "   ", "\t"} {
			refused(t, map[string]any{"bodies": []string{"Mars", name}}, "blankBodyName")
		}
	})

	t.Run("a_name_too_long", func(t *testing.T) {
		refused(t, map[string]any{"bodies": []string{strings.Repeat("a", statetools.MaxNameRunes+1)}}, "longBodyName")
		// Counted in characters, not bytes.
		accepted(t, map[string]any{"bodies": []string{strings.Repeat("é", statetools.MaxNameRunes)}})
		refused(t, map[string]any{"bodies": []string{strings.Repeat("é", statetools.MaxNameRunes+1)}}, "longBodyName")
	})

	t.Run("bodies_with_system", func(t *testing.T) {
		refused(t, map[string]any{"bodies": []string{"Mars"}, "system": "Sol"}, "bodiesAskedAlone")
		accepted(t, map[string]any{"bodies": []string{"Mars"}, "system": "   "})
		accepted(t, map[string]any{"system": "Sol"})
	})

	t.Run("bodies_with_unsold_only", func(t *testing.T) {
		refused(t, map[string]any{"bodies": []string{"Mars"}, "unsold_only": true}, "bodiesAskedAlone")
		accepted(t, map[string]any{"bodies": []string{"Mars"}, "unsold_only": false})
		accepted(t, map[string]any{"unsold_only": true})
	})

	t.Run("nothing_asked_when_refused", func(t *testing.T) {
		fake := &fakeTracker{exobiology: exoView(theExoBodies()...)}
		cs, _ := connect(t, fake)
		refusedUnasked(t, cs, fake, exobiologyLog, []map[string]any{
			{"bodies": []string{" "}}, {"bodies": []string{strings.Repeat("a", 101)}},
			{"bodies": []string{"Mars"}, "system": "Sol"}, {"bodies": []string{"Mars"}, "unsold_only": true},
			{"bodies": bodyNamesOf(commander.MaxNamedBodies + 1)}, {"limit": commander.MaxExobiologyRows + 1}, {"limit": 0}, {"page": -1},
		})
	})

	t.Run("refusals_name_no_value", func(t *testing.T) {
		const marker = "MARKERVALUE"
		for _, args := range []map[string]any{
			{"bodies": []string{marker, " "}},
			{"bodies": []string{marker + strings.Repeat("a", 100)}},
			{"bodies": []string{marker}, "system": marker},
			{"bodies": []string{marker}, "unsold_only": true},
		} {
			text := errorTextOf(t, &fakeTracker{exobiology: exoView(theExoBodies()...)}, exobiologyLog, args)
			if strings.Contains(strings.ToLower(text), strings.ToLower(marker)) {
				t.Errorf("the refusal of %v holds what was typed: %q", args, text)
			}
		}
		for name, text := range statetools.ExobiologyLogRefusals {
			for _, value := range []string{"Sol", "Titan", "Bacterium"} {
				if strings.Contains(text, value) {
					t.Errorf("the refusal %s holds %q", name, value)
				}
			}
		}
	})
}

// The five constants of exobiology_log, word for word.
var wantExobiologySentences = map[string]string{
	"samplingSentences": "A species takes three samples: the journal writes Log for the first, Sample for the second and third, " +
		"and Analyse once the analysis is done, which can be minutes after the third. " +
		"progress is logged, sampled_once or sampled_twice for one, two or three samples taken, analysed, or dropped: " +
		"logging another species before finishing drops the unfinished one, and no journal line marks it; " +
		"by the server's own rule a Log on another body drops it too. ",
	"mappingSentence": "Mapping a body with the Detailed Surface Scanner gives its genera; " +
		"the full spectrum scan gives only a count of biological signals, so a body that was not mapped has no genera here. ",
	"saleSentences": "Organic data is sold at Vista Genomics. " +
		"A sale line names the species sold and no body or system, and one sale need not cover all unsold data: " +
		"the server matches each item to the oldest unsold analysis of that species, " +
		"so where one species was analysed on several bodies, which one was sold is the server's own guess. ",
	"deathSentence": "The server takes a death to lose all unsold data, analysed or not finished, " +
		"as Frontier's guide says of a lost ship and players report of other deaths: " +
		"that is the server's assumption, and such species leave the log; removed_by_deaths counts the analysed ones. " +
		"Unsold data survives logging out, boarding and changing ships. ",
	"bonusSentence": "base_value_cr is a species' value with no bonus, from a table bundled with the server, copied from EDDI; " +
		"value_unsure, given for a value the sources dispute, says why, and a species the table lacks has none. " +
		"A sale line can record a bonus on top of the value, which when not zero has been 4 times the value; " +
		"what earns the bonus is not settled, so unsold counts base values only. ",
}

// neverSaidOfExobiology are words no text of exobiology_log may hold: each
// would state what section 6 of docs/research/exobiology.md says a text must
// not, or name find_bodies or Spansh.
var neverSaidOfExobiology = []string{
	"waslogged", "was_logged", "footfall", "first to", "first-time", "first time", "first discover", "75%",
	"spansh", "find_bodies", "within seconds", "$codex_ent_", "no life", "fresh mapping",
}

// TestExobiologyLogTexts checks each statement exobiology_log's description
// must make, the five constants word for word, each schema text the plan
// names, that no text says what no source says, and that the tool is
// read-only and local.
func TestExobiologyLogTexts(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{exobiology: exoView(theExoBodies()...)})
	tool := listedTool(t, cs, exobiologyLog)
	d := strings.ToLower(tool.Description)
	constants := map[string]string{
		"sampling": "samplingSentences", "mapping": "mappingSentence", "sales": "saleSentences",
		"death": "deathSentence", "bonus": "bonusSentence",
	}
	for name, wants := range map[string][]string{
		"what_it_lists": {
			"lists the player's exobiology in elite dangerous",
			"each body the player sampled, or mapped and found genera on, newest first",
			"with its genera, each species sampled there, how far its sampling got, and whether it was sold and for how much",
			"the count and base value of the analysed species not yet sold",
			"with bodies it checks a list of body names: each body named, mapped or not, with its genera, its species and which genera have no species analysed there, or no record",
			fmt.Sprintf("it reads the game's journal files on this pc, every one inside its look-back of %d days, and changes nothing", int(commander.LookBack/(24*time.Hour))),
			"it calls no outside service", "counts_from says from when",
		},
		"sampling": {"a species takes three samples", "by the server's own rule a log on another body drops it too"},
		"mapping":  {"detailed surface scanner gives its genera", "a body that was not mapped has no genera here"},
		"sales": {
			"organic data is sold at vista genomics", "which one was sold is the server's own guess",
			"unmatched_sales counts the sale items matched to no unsold analysis, such as data analysed before the journal files read begin, or before a death the server took to lose it",
		},
		"death": {"the server takes a death to lose all unsold data", "that is the server's assumption, and such species leave the log"},
		"bonus": {"with no bonus", "has been 4 times the value", "what earns the bonus is not settled, so unsold counts base values only"},
		"filters": {
			"system keeps the bodies of one system, and unsold_only the analysed species not sold and the bodies that hold one",
			fmt.Sprintf("bodies takes up to %d names, without system or unsold_only", commander.MaxNamedBodies),
			"system and the names of bodies are matched ignoring case and extra spaces",
			"no_record lists each name the journal files record no sample or mapping of",
			"a body no journal line named shows its body_id and, when a line named it, its system, and no name finds it",
			"no journal line gives where a sample was taken",
		},
		"the_page": {
			fmt.Sprintf("body_records is one page of the bodies, limit at a time, at most %d", commander.MaxExobiologyRows),
			fmt.Sprintf("each with at most %d genera in each of its two genus lists and %d species, and a count of any left out of each list",
				commander.MaxExobiologyGenera, commander.MaxExobiologySpecies),
			"total, page and next_page page through them",
		},
	} {
		t.Run(name, func(t *testing.T) {
			for _, want := range wants {
				if !strings.Contains(d, want) {
					t.Errorf("the description does not say %q", want)
				}
			}
			constant := constants[name]
			if constant == "" {
				return
			}
			got, want := statetools.ExobiologyLogSentences[constant], wantExobiologySentences[constant]
			if got != want {
				t.Errorf("%s = %q\nwant %q", constant, got, want)
			}
			if n := strings.Count(tool.Description, want); n != 1 {
				t.Errorf("the description holds %s %d times, want once", constant, n)
			}
		})
	}
	if !reflect.DeepEqual(slices.Sorted(maps.Keys(statetools.ExobiologyLogSentences)), slices.Sorted(maps.Keys(wantExobiologySentences))) {
		t.Errorf("the constants are %v, want %v", slices.Sorted(maps.Keys(statetools.ExobiologyLogSentences)), slices.Sorted(maps.Keys(wantExobiologySentences)))
	}

	t.Run("schema_texts", func(t *testing.T) {
		for _, c := range []struct {
			schema any
			path   []string
			wants  []string
		}{
			{tool.OutputSchema, []string{"counts_from_reason"}, []string{
				"oldest_journal, the oldest journal file on this pc", "look_back_limit, the oldest inside the look-back",
			}},
			{tool.InputSchema, []string{"system"}, []string{"ignoring case and extra spaces", "such as sol", "every system when absent"}},
			{tool.InputSchema, []string{"bodies"}, []string{
				"each body named, mapped or not, with its genera and its species",
				"no_record for each name the journal files record no sample or mapping of",
				"ignoring case and extra spaces", "such as mars", "asked without system and unsold_only",
			}},
			{tool.InputSchema, []string{"unsold_only"}, []string{"only the analysed species not yet sold, and the bodies that hold one"}},
			{tool.OutputSchema, []string{"body_records"}, []string{"one page of the bodies the filters keep, newest first"}},
			{tool.OutputSchema, []string{"body_records", "[]", "body"}, []string{"absent when no line read named it", "body_id is then given"}},
			{tool.OutputSchema, []string{"body_records", "[]", "body_id"}, []string{"given exactly when body is absent"}},
			{tool.OutputSchema, []string{"body_records", "[]", "mapped"}, []string{"detailed surface scanner"}},
			{tool.OutputSchema, []string{"body_records", "[]", "genera"}, []string{
				"english name from a table bundled with the server", "eddi's for three horizons genera, anemone, tuber and amphora",
				"the line's own text", "empty when the body was not mapped, or was mapped with none",
			}},
			{tool.OutputSchema, []string{"body_records", "[]", "genera_not_analysed"}, []string{"sold or not", "absent when the body was not mapped"}},
			{tool.OutputSchema, []string{"body_records", "[]", "species", "[]", "progress"}, []string{
				"logged, the first sample taken", "sampled_once, two samples", "sampled_twice, three samples, not yet analysed",
				"analysed, the analyse line came", "dropped, left unfinished", "by the server's own rule",
			}},
			{tool.OutputSchema, []string{"body_records", "[]", "species", "[]", "base_value_cr"}, []string{
				"with no bonus", "a table bundled with the server", "absent when the table lacks the species",
			}},
			{tool.OutputSchema, []string{"body_records", "[]", "species", "[]", "value_unsure"}, []string{"the sources dispute", "in the words of the server's table"}},
			{tool.OutputSchema, []string{"body_records", "[]", "species", "[]", "sold"}, []string{"the server matches each sale item to the oldest unsold analysis of its species"}},
			{tool.OutputSchema, []string{"body_records", "[]", "species", "[]", "sale_bonus_cr"}, []string{"recorded on top of the value"}},
			{tool.OutputSchema, []string{"unsold"}, []string{
				"the bodies the filters keep", "on every page", "base values only", "a value in doubt", "4 times the value",
			}},
			{tool.OutputSchema, []string{"unmatched_sales"}, []string{"the whole look-back whatever the filters", "names no body"}},
			{tool.OutputSchema, []string{"no_record"}, []string{"given with bodies alone"}},
		} {
			text := strings.ToLower(schemaTextAt(t, c.schema, c.path...))
			for _, want := range c.wants {
				if !strings.Contains(text, want) {
					t.Errorf("the schema text of %s %q does not say %q", strings.Join(c.path, "."), text, want)
				}
			}
		}
		page, ok := pageText(t, tool)
		if !ok || page != "Which page of bodies, from 0. "+keepLimitSentence {
			t.Errorf("the text of page = %q", page)
		}
	})

	t.Run("never_says_what_no_source_says", func(t *testing.T) {
		texts := []string{tool.Description}
		for _, schema := range []any{tool.InputSchema, tool.OutputSchema} {
			b, err := json.Marshal(schema)
			if err != nil {
				t.Fatalf("marshal schema: %v", err)
			}
			texts = append(texts, string(b))
		}
		for _, k := range []commander.Known{commander.NotInJournals, commander.BeyondLookBack, commander.NotWrittenYet} {
			_, got := exoAnswer(t, exoNotKnown(k), map[string]any{})
			for _, e := range notKnownEntries(t, got) {
				texts = append(texts, fmt.Sprint(e["why"]), fmt.Sprint(e["how_to_get_it"]))
			}
		}
		texts = append(texts, slices.Collect(maps.Values(statetools.ExobiologyLogRefusals))...)
		for _, text := range texts {
			for _, word := range neverSaidOfExobiology {
				if strings.Contains(strings.ToLower(text), word) {
					t.Errorf("a text of the tool says %q: %q", word, text)
				}
			}
		}
	})

	t.Run("description_is_ascii", func(t *testing.T) {
		// descriptionRules counts bytes; a character outside ASCII costs more.
		for i, r := range tool.Description {
			if r > 127 {
				t.Fatalf("the description holds %q at %d", r, i)
			}
		}
	})

	t.Run("read_only_and_local", func(t *testing.T) {
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("annotations = %+v, want read-only", tool.Annotations)
		}
		if tool.Annotations == nil || tool.Annotations.OpenWorldHint == nil || *tool.Annotations.OpenWorldHint {
			t.Errorf("annotations = %+v, want open-world false: the tool calls no outside service", tool.Annotations)
		}
	})
}

// schemaOfExobiologyLog checks that the most names of bodies and the page's
// limits and default are commander's, and that the schema refuses what it
// limits before the tracker is asked.
func schemaOfExobiologyLog(t *testing.T) {
	fake := &fakeTracker{exobiology: exoView(theExoBodies()...)}
	cs, _ := connect(t, fake)
	props := viewOf(t, listedTool(t, cs, exobiologyLog).InputSchema).Properties
	limit := props["limit"]
	if limit.Minimum == nil || *limit.Minimum != 1 || limit.Maximum == nil || *limit.Maximum != commander.MaxExobiologyRows {
		t.Errorf("limit minimum, maximum = %v, %v; want 1, %d", limit.Minimum, limit.Maximum, commander.MaxExobiologyRows)
	}
	if limit.Default != float64(commander.DefaultExobiologyRows) {
		t.Errorf("limit default = %v, want %d", limit.Default, commander.DefaultExobiologyRows)
	}
	page := props["page"]
	if page.Minimum == nil || *page.Minimum != 0 || page.Default != 0.0 {
		t.Errorf("page minimum, default = %v, %v; want 0, 0", page.Minimum, page.Default)
	}
	bodies := props["bodies"]
	if bodies.MaxItems == nil || *bodies.MaxItems != commander.MaxNamedBodies {
		t.Errorf("bodies maxItems = %v, want %d", bodies.MaxItems, commander.MaxNamedBodies)
	}
	if bodies.Items == nil || bodies.Items.Type != "string" {
		t.Errorf("bodies items = %+v, want strings", bodies.Items)
	}
	if props["unsold_only"].Default != false {
		t.Errorf("unsold_only default = %v, want false", props["unsold_only"].Default)
	}
	if len(props) != 5 {
		t.Errorf("the schema has %d properties, want system, bodies, unsold_only, limit and page", len(props))
	}
	refusedUnasked(t, cs, fake, exobiologyLog, []map[string]any{
		{"limit": commander.MaxExobiologyRows + 1}, {"limit": 0}, {"page": -1},
		{"bodies": bodyNamesOf(commander.MaxNamedBodies + 1)}, {"bodies": "Mars"}, {"unsold_only": "yes"},
	})
}

// exobiologyLogDescriptionRules checks what exobiology_log's description must
// say. TestExobiologyLogTexts holds each statement in full.
func exobiologyLogDescriptionRules(t *testing.T) {
	descriptionRules(t, &fakeTracker{exobiology: exoView(theExoBodies()...)}, exobiologyLog,
		"Lists the player's exobiology in Elite Dangerous",
		"each species sampled there", "base value of the analysed species not yet sold", // what it lists
		"journal files on this pc", "changes nothing", "calls no outside service", // what it reads
		"detailed surface scanner", "vista genomics", "the server's assumption", "what earns the bonus is not settled",
		"no_record", "unmatched_sales", "total, page and next_page",
		"as_of is the time of the newest journal line",
	)
}

// valuesInDoubt are the species the species table marks in doubt, by symbol.
var valuesInDoubt = []string{"codex_ent_conchas_04", "codex_ent_bacterial_11", "codex_ent_fonticulus_05", "codex_ent_ingensradices_unicus"}

// longestValueReason is the longest reason for a value in doubt the species
// table holds: that of one of the species it marks in doubt.
func longestValueReason(t *testing.T) string {
	t.Helper()
	var reason string
	for _, symbol := range valuesInDoubt {
		sp, ok := gamedata.SpeciesBySymbol(symbol)
		if !ok || sp.Unsure == "" {
			t.Fatalf("the species table no longer marks %s in doubt", symbol)
		}
		if len(sp.Unsure) > len(reason) {
			reason = sp.Unsure
		}
	}
	return reason
}

// largestExobiologyLog is a page of MaxExobiologyRows bodies with more past
// it, each with every list at its bound and each left-out count above 0,
// every name 60 characters, every species analysed and sold with the longest
// reason for a value in doubt and every figure at its widest, MaxNamedBodies
// names in no_record of the longest a name may be, unsold and unmatched_sales
// at their widest, counts_from given, and every warning given.
func largestExobiologyLog(t *testing.T) {
	reason := longestValueReason(t)
	genera := func() []commander.ExobiologyGenus {
		var out []commander.ExobiologyGenus
		for i := range commander.MaxExobiologyGenera {
			out = append(out, commander.ExobiologyGenus{Symbol: "s", Name: longText(58) + fmt.Sprintf("%02d", i)})
		}
		return out
	}
	var bodies []commander.ExobiologyBody
	for i := range commander.MaxExobiologyRows + 1 {
		b := commander.ExobiologyBody{
			System: commander.Some(longText(60)), BodyID: math.MaxUint64, Name: commander.Some(longText(58) + fmt.Sprintf("%02d", i)), Mapped: true,
			Genera: genera(), GeneraLeftOut: math.MaxInt64,
			GeneraNotAnalysed: genera(), GeneraNotAnalysedLeftOut: math.MaxInt64,
			RunsLeftOut: math.MaxInt64,
		}
		for j := range commander.MaxExobiologySpecies {
			r := commander.ExobiologyRun{
				Genus:   commander.Some(commander.ExobiologyGenus{Symbol: "s", Name: longText(60)}),
				Species: "s", SpeciesName: longText(58) + fmt.Sprintf("%02d", j),
				Variant: commander.Some("v"), VariantName: commander.Some(longText(60)),
				Progress: commander.ExobiologyAnalysed, LastAt: exoAt1, AnalysedAt: commander.Some(exoAt1),
				Value: commander.Some(int64(math.MinInt64)), Unsure: reason,
			}
			b.Runs = append(b.Runs, soldFor(r, math.MinInt64, math.MinInt64))
		}
		bodies = append(bodies, b)
	}
	v := exoView(bodies...)
	l := &v.Exobiology
	l.Totals = commander.ExobiologyTotals{Unsold: math.MinInt64, UnsoldValue: math.MinInt64, ValuesNotKnown: math.MinInt64, ValuesUnsure: math.MinInt64}
	l.Unmatched = commander.ExobiologyUnmatched{Items: math.MaxInt64, Value: math.MinInt64, Bonus: math.MinInt64}
	l.RemovedByDeaths = commander.ExobiologyRemoved{
		Species: math.MaxInt64, Value: math.MinInt64, ValuesNotKnown: math.MaxInt64, ValuesUnsure: math.MaxInt64, LastDeathAt: exoAt4,
	}
	l.CountsFromReason = commander.CrimesCountFromLookBackLimit
	for i := range commander.MaxNamedBodies {
		l.NamesNotMatched = append(l.NamesNotMatched, longText(statetools.MaxNameRunes-2)+fmt.Sprintf("%02d", i))
	}
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	text, got := exoAnswer(t, v, map[string]any{"limit": commander.MaxExobiologyRows, "bodies": bodyNamesOf(commander.MaxNamedBodies)})
	rows := rowsOf(t, got, "body_records")
	if len(rows) != commander.MaxExobiologyRows || got["next_page"] == nil {
		t.Fatalf("the answer lists %d bodies, next_page %v; want %d and more", len(rows), got["next_page"], commander.MaxExobiologyRows)
	}
	for _, r := range rows {
		if len(r) != 9 {
			t.Fatalf("a body has %d properties, want 9, every one but body_id: %v", len(r), r)
		}
		if n, m := len(r["genera"].([]any)), len(r["genera_not_analysed"].([]any)); n != commander.MaxExobiologyGenera || m != commander.MaxExobiologyGenera {
			t.Fatalf("a body lists %d genera and %d not analysed, want %d each", n, m, commander.MaxExobiologyGenera)
		}
		species := r["species"].([]any)
		if len(species) != commander.MaxExobiologySpecies {
			t.Fatalf("a body lists %d species, want %d", len(species), commander.MaxExobiologySpecies)
		}
		for _, s := range species {
			if len(s.(map[string]any)) != 10 {
				t.Fatalf("a species has %d properties, want all 10: %v", len(s.(map[string]any)), s)
			}
		}
	}
	if n := len(got["no_record"].([]any)); n != commander.MaxNamedBodies {
		t.Fatalf("no_record has %d names, want %d", n, commander.MaxNamedBodies)
	}
	for _, k := range []string{"counts_from", "counts_from_reason", "total", "page", "unsold", "unmatched_sales", "removed_by_deaths"} {
		if _, ok := got[k]; !ok {
			t.Fatalf("the answer lacks %s, so it is not the largest", k)
		}
	}
	if d := objectOf(t, got, "removed_by_deaths"); len(d) != 5 {
		t.Fatalf("removed_by_deaths has %d properties, want all 5: %v", len(d), d)
	}
	if len(warningsOf(t, got)) != len(largestWarnings()) {
		t.Fatalf("the answer has %d warnings, want every one", len(warningsOf(t, got)))
	}
	fitsBudget(t, text)
}

// exobiologyLogFields are the property paths exobiology_log may answer with.
var exobiologyLogFields = append([]string{
	"counts_from", "counts_from_reason", "total", "page", "next_page",
	"body_records", "body_records[]", "body_records[].system", "body_records[].body", "body_records[].body_id",
	"body_records[].mapped", "body_records[].genera", "body_records[].genera[]",
	"body_records[].genera_not_analysed", "body_records[].genera_not_analysed[]",
	"body_records[].genera_left_out", "body_records[].genera_not_analysed_left_out",
	"body_records[].species", "body_records[].species[]", "body_records[].species[].genus", "body_records[].species[].species",
	"body_records[].species[].variant", "body_records[].species[].progress", "body_records[].species[].base_value_cr",
	"body_records[].species[].value_unsure", "body_records[].species[].sold", "body_records[].species[].sold_at",
	"body_records[].species[].sale_value_cr", "body_records[].species[].sale_bonus_cr",
	"body_records[].species_left_out",
	"unsold", "unsold.species", "unsold.base_value_cr", "unsold.values_not_known", "unsold.values_unsure",
	"unmatched_sales", "unmatched_sales.items", "unmatched_sales.value_cr", "unmatched_sales.bonus_cr",
	"removed_by_deaths", "removed_by_deaths.species", "removed_by_deaths.base_value_cr", "removed_by_deaths.values_not_known",
	"removed_by_deaths.values_unsure", "removed_by_deaths.last_death_at",
	"no_record", "no_record[]",
}, envelopeFields...)

// onlyListedExobiologyLog fills a view of the log with a marker in every text
// it can hold, and checks that the answer holds only exobiology_log's fields,
// each marker only where its fields go, and no symbol or key the view holds.
func onlyListedExobiologyLog(t *testing.T) {
	genus := commander.ExobiologyGenus{Symbol: "M-genussymbol", Key: commander.Some("M-genuskey"), Name: "M-genusname", Unsure: "M-genusunsure"}
	run := commander.ExobiologyRun{
		Genus: commander.Some(genus), Species: "M-speciessymbol", SpeciesName: "M-speciesname",
		Variant: commander.Some("M-variantsymbol"), VariantName: commander.Some("M-variantname"),
		Progress: "M-progress", LastAt: exoAt1, AnalysedAt: commander.Some(exoAt1),
		Value: commander.Some(int64(9101)), Unsure: "M-unsure",
		Sold: true, Sale: commander.Some(commander.ExobiologySale{Value: 9102, Bonus: 9103, At: exoSoldAt}),
	}
	body := commander.ExobiologyBody{
		System: commander.Some("M-system"), BodyID: 9104, Name: commander.Some("M-body"), Mapped: true,
		Genera: []commander.ExobiologyGenus{genus}, GeneraLeftOut: 9105,
		GeneraNotAnalysed: []commander.ExobiologyGenus{genus}, GeneraNotAnalysedLeftOut: 9106,
		Runs: []commander.ExobiologyRun{run}, RunsLeftOut: 9107,
	}
	v := exoView(body)
	v.Exobiology.NamesNotMatched = []string{"M-noname"}
	v.Exobiology.CountsFromReason = "M-reason"
	v.Exobiology.RemovedByDeaths = commander.ExobiologyRemoved{Species: 9108, Value: 9109, ValuesNotKnown: 9110, ValuesUnsure: 9111, LastDeathAt: exoAt4}
	requireEveryStringMarked(t, reflect.ValueOf(v.Exobiology), "Exobiology")
	// A body no line named, with an analysed run, reaches body_id and sold.
	unnamed := body
	unnamed.Name = commander.Opt[string]{}
	analysed := run
	analysed.Progress = commander.ExobiologyAnalysed
	unnamed.Runs = []commander.ExobiologyRun{analysed}
	v.Exobiology.Bodies = []commander.ExobiologyBody{body, unnamed}
	v.LoginArriving = true
	v.Warnings = largestWarnings()

	text, got := exoAnswer(t, v, map[string]any{"bodies": []string{"Mars"}})
	allowed := map[string][]string{
		"M-system": {"body_records[].system"}, "M-body": {"body_records[].body"},
		"M-genusname":   {"body_records[].genera[]", "body_records[].genera_not_analysed[]", "body_records[].species[].genus"},
		"M-speciesname": {"body_records[].species[].species"}, "M-variantname": {"body_records[].species[].variant"},
		"M-progress": {"body_records[].species[].progress"}, "M-unsure": {"body_records[].species[].value_unsure"},
		"M-noname": {"no_record[]"}, "M-reason": {"counts_from_reason"},
	}
	for path, value := range leaves(got, "") {
		if !slices.Contains(exobiologyLogFields, path) {
			t.Errorf("answer has %s, which is not a listed field", path)
		}
		s, ok := value.(string)
		if !ok {
			continue
		}
		for marker, want := range allowed {
			if strings.Contains(s, marker) && !slices.Contains(want, path) {
				t.Errorf("%s holds %s, which belongs in %v", path, marker, want)
			}
		}
	}
	for marker := range allowed {
		if !strings.Contains(text, marker) {
			t.Errorf("answer does not hold %s: the test no longer reaches every field", marker)
		}
	}
	for _, hidden := range []string{"M-genussymbol", "M-genuskey", "M-genusunsure", "M-speciessymbol", "M-variantsymbol"} {
		if strings.Contains(text, hidden) {
			t.Errorf("the answer holds %s, which no field shows", hidden)
		}
	}
	reached := leaves(got, "")
	for _, path := range exobiologyLogFields {
		if slices.Contains(envelopeFields, path) || slices.Contains([]string{"next_page"}, path) {
			continue
		}
		if _, ok := reached[path]; !ok {
			t.Errorf("the answer has no %s: the test no longer reaches every field", path)
		}
	}
	for _, figure := range []string{"9101", "9102", "9103", "9104", "9105", "9106", "9107", "9108", "9109", "9110", "9111"} {
		if !strings.Contains(text, figure) {
			t.Errorf("the answer does not hold %s: the test no longer reaches every figure", figure)
		}
	}
}

// removedTwo is what deaths took out of a made-up log: two analysed species,
// each with a value none disputes.
func removedTwo() commander.ExobiologyRemoved {
	return commander.ExobiologyRemoved{Species: 2, Value: 6853800, LastDeathAt: exoAt4}
}

// TestExobiologyLogRemovedByDeaths checks removed_by_deaths: the view's
// figures, the same on every page, and absent when no death took one out and
// when the log is not known.
func TestExobiologyLogRemovedByDeaths(t *testing.T) {
	view := func(d commander.ExobiologyRemoved) commander.ExobiologyView {
		v := exoView(theExoBodies()...)
		v.Exobiology.RemovedByDeaths = d
		return v
	}
	want := map[string]any{"species": 2.0, "base_value_cr": 6853800.0, "last_death_at": timestamp(exoAt4)}
	for name, args := range map[string]map[string]any{
		"the_first_page":     {},
		"past_the_last_page": {"page": 5},
		"unsold_only":        {"unsold_only": true},
	} {
		t.Run(name, func(t *testing.T) {
			_, got := exoAnswer(t, view(removedTwo()), args)
			if !reflect.DeepEqual(got["removed_by_deaths"], want) {
				t.Errorf("removed_by_deaths = %v, want %v", got["removed_by_deaths"], want)
			}
		})
	}
	t.Run("values_not_known_and_unsure", func(t *testing.T) {
		d := removedTwo()
		d.ValuesNotKnown = 1
		_, got := exoAnswer(t, view(d), map[string]any{})
		removed := objectOf(t, got, "removed_by_deaths")
		if removed["values_not_known"] != 1.0 {
			t.Errorf("values_not_known = %v, want 1", removed["values_not_known"])
		}
		requireAbsent(t, removed, "values_unsure")

		d.ValuesNotKnown, d.ValuesUnsure = 0, 2
		_, got = exoAnswer(t, view(d), map[string]any{})
		removed = objectOf(t, got, "removed_by_deaths")
		if removed["values_unsure"] != 2.0 {
			t.Errorf("values_unsure = %v, want 2", removed["values_unsure"])
		}
		requireAbsent(t, removed, "values_not_known")
	})
	t.Run("a_value_of_none", func(t *testing.T) {
		// A species the table lacks: a sum of 0 is shown, with the count that
		// says why.
		_, got := exoAnswer(t, view(commander.ExobiologyRemoved{Species: 1, ValuesNotKnown: 1, LastDeathAt: exoAt4}), map[string]any{})
		want := map[string]any{"species": 1.0, "base_value_cr": 0.0, "values_not_known": 1.0, "last_death_at": timestamp(exoAt4)}
		if !reflect.DeepEqual(got["removed_by_deaths"], want) {
			t.Errorf("removed_by_deaths = %v, want %v", got["removed_by_deaths"], want)
		}
	})
	t.Run("none_taken_out", func(t *testing.T) {
		_, got := exoAnswer(t, view(commander.ExobiologyRemoved{}), map[string]any{})
		requireAbsent(t, got, "removed_by_deaths")
	})
	t.Run("log_not_known", func(t *testing.T) {
		_, got := exoAnswer(t, exoNotKnown(commander.NotInJournals), map[string]any{})
		requireAbsent(t, got, "removed_by_deaths")
	})
}
