package livecheck

import (
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestLiveExobiologyLogic checks the check of the exobiology lines on folders
// built by hand and on made-up counts. The matching folder holds approaches
// with a body id, with the id 0, with none, with a fraction and below 0;
// mappings with a genus, with an empty list, with blank and missing genera,
// with entries that are not objects and with no Genuses; a species logged,
// sampled twice and analysed on two bodies, a species logged in lower case,
// and a species logged on a body never named; and sales of an analysed
// species, of one not analysed, of one the table lacks, and of no item. A
// line the reader drops, and any given figure that differs from its raw one,
// must fail; a scan type the ledger does not know and a value other than the
// table's must fail; a value not known, a body not named, a run not sold and
// a sale item matched to nothing are reported and fail nothing; a folder with
// no exobiology line passes. Every name, id and figure is made up, and every
// symbol is the game's own.
func TestLiveExobiologyLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	const (
		bacterialGenus     = "$Codex_Ent_Bacterial_Genus_Name;"
		bacterialSpecies   = "$Codex_Ent_Bacterial_01_Name;"
		bacterialValue     = 1000000 // the species table's value of bacterial_01
		speciesNotInTable  = "$Codex_Ent_Made_Up_01_Name;"
		tubusValueOfTable  = journaltest.DefaultOrganicValue
		tubusValueDiffered = journaltest.DefaultOrganicValue + 1
	)

	// folder returns the folder's lines: a header and the start of a login
	// in the default system, then the lines given.
	folder := func(lines ...string) []string {
		return append([]string{
			journaltest.Fileheader{At: at}.Line(),
			journaltest.Commander{At: sec(1)}.Line(),
			journaltest.LoadGame{At: sec(1)}.Line(),
			journaltest.Location{At: sec(1)}.Line(),
			journaltest.Missions{At: sec(2)}.Line(),
		}, lines...)
	}
	matchingLines := []string{
		// Approaches: the default body, id 3; a body of id 0, the main
		// star's id; one with no id; one whose id is a fraction and one
		// whose id is below 0, which the reader drops and the raw count
		// does not count.
		journaltest.ApproachBody{At: sec(3)}.Line(),
		journaltest.ApproachBody{At: sec(4), Body: "Made Up Moon", BodyID: 0}.Line(),
		journaltest.ApproachBody{At: sec(5), Body: "Made Up Rock", Omit: []string{"BodyID"}}.Line(),
		journaltest.ApproachBody{At: sec(5), Body: "Made Up Fraction", BodyID: 2.5}.Line(),
		journaltest.ApproachBody{At: sec(5), Body: "Made Up Below", BodyID: -1}.Line(),
		// Mappings: the default body with its default genus; a body with an
		// empty list; a body with one genus and three entries with a blank
		// or no Genus; a body with no Genuses; and a line written by hand
		// whose list holds entries that are not objects and one genus.
		journaltest.SAASignalsFound{At: sec(6)}.Line(),
		journaltest.SAASignalsFound{At: sec(7), BodyID: 5, BodyName: "Made Up Ring", Genuses: []journaltest.SAAGenus{}}.Line(),
		journaltest.SAASignalsFound{At: sec(8), BodyID: 6, BodyName: "Made Up World", Genuses: []journaltest.SAAGenus{
			{Genus: bacterialGenus, GenusLocalised: "Bacterium"},
			{Genus: journaltest.Empty},
			{Genus: "   "},
			{Omit: []string{"Genus"}},
		}}.Line(),
		journaltest.SAASignalsFound{At: sec(9), BodyID: 7, BodyName: "Made Up Plain", Omit: []string{"Genuses"}}.Line(),
		`{ "timestamp":"2026-12-01T12:00:09Z", "event":"SAASignalsFound", "SystemAddress":10000000001, "BodyID":8, "BodyName":"Made Up Crag", "Genuses":[ 1, null, "Made Up", { "Genus":"$Codex_Ent_Cactoid_Genus_Name;" } ] }`,
		// The default species logged, sampled twice and analysed on the
		// default body.
		journaltest.ScanOrganic{At: sec(10)}.Line(),
		journaltest.ScanOrganic{At: sec(11), ScanType: "Sample"}.Line(),
		journaltest.ScanOrganic{At: sec(12), ScanType: "Sample"}.Line(),
		journaltest.ScanOrganic{At: sec(13), ScanType: "Analyse"}.Line(),
		// Another species logged in lower case on the body with one genus.
		journaltest.ScanOrganic{At: sec(14), ScanType: "log", Body: 6,
			Genus: bacterialGenus, Species: bacterialSpecies}.Line(),
		// A sale of the analysed species at the table's value, matched; of
		// the species only logged, at the table's value, matched to nothing;
		// and of a species the table lacks, matched to nothing.
		journaltest.SellOrganicData{At: sec(20), Items: []journaltest.OrganicItem{
			{Value: tubusValueOfTable},
			{Genus: bacterialGenus, Species: bacterialSpecies, Value: bacterialValue},
			{Species: speciesNotInTable, Value: 123},
		}}.Line(),
		// A sale of no item.
		journaltest.SellOrganicData{At: sec(21), Items: []journaltest.OrganicItem{}}.Line(),
		// The default species analysed on the body of id 0, not sold; its
		// Log drops the species logged on the other body.
		journaltest.ScanOrganic{At: sec(22), Body: 0}.Line(),
		journaltest.ScanOrganic{At: sec(23), ScanType: "Sample", Body: 0}.Line(),
		journaltest.ScanOrganic{At: sec(24), ScanType: "Sample", Body: 0}.Line(),
		journaltest.ScanOrganic{At: sec(25), ScanType: "Analyse", Body: 0}.Line(),
		// A species logged on a body never named.
		journaltest.ScanOrganic{At: sec(26), Body: 9}.Line(),
	}
	matching := exobiologyCount{
		Scans: 10, RawScans: 10, Sales: 2, RawSales: 2, SaleItems: 3, RawSaleItems: 3,
		Mappings: 5, RawMappings: 5, Genera: 3, RawGenera: 3, ApproachIDs: 2, RawApproachIDs: 2,
		ScanTypesNotKnown: 0, ValuesConfirmed: 2, ValuesDiffering: 0, ValuesNotKnown: 1,
		// Listed: the bodies of ids 3, 6, 0 and 9, each with a scan, and 8,
		// with a genus; not the body with an empty list nor the one never
		// mapped. The body of id 9 was never named.
		Bodies: 5, BodiesNotNamed: 1, Unsold: 1, ItemsUnmatched: 2,
	}

	check := func(t *testing.T, lines []string) exobiologyCount {
		t.Helper()
		f := journaltest.New(t)
		f.Journal(journaltest.Name(at, 1), lines...)
		got, err := checkExobiologyFolder(t.Context(), f.Dir())
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	t.Run("matching", func(t *testing.T) {
		got := check(t, folder(matchingLines...))
		if got != matching {
			t.Errorf("checkExobiologyFolder = %+v, want %+v", got, matching)
		}
		if f := got.failures(); len(f) > 0 {
			t.Errorf("failures = %q, want none", f)
		}
	})

	t.Run("a_dropped_line_fails", func(t *testing.T) {
		// Lines the reader drops, at the end: a scan with no Body, a scan
		// whose Body is a text, a sale of two items one of which has no
		// Bonus, a mapping with no BodyID and its default genus, and an
		// approach with no Body and a body id. Each is counted raw and
		// given nothing.
		dropped := []string{
			journaltest.ScanOrganic{At: sec(30), Omit: []string{"Body"}}.Line(),
			journaltest.ScanOrganic{At: sec(31), Body: "three"}.Line(),
			journaltest.SellOrganicData{At: sec(32), Items: []journaltest.OrganicItem{
				{}, {Omit: []string{"Bonus"}},
			}}.Line(),
			journaltest.SAASignalsFound{At: sec(33), Omit: []string{"BodyID"}}.Line(),
			journaltest.ApproachBody{At: sec(34), BodyID: 4, Omit: []string{"Body"}}.Line(),
		}
		got := check(t, folder(append(append([]string{}, matchingLines...), dropped...)...))
		want := matching
		want.RawScans, want.RawSales, want.RawSaleItems = 12, 3, 5
		want.RawMappings, want.RawGenera, want.RawApproachIDs = 6, 4, 3
		if got != want {
			t.Errorf("checkExobiologyFolder = %+v, want %+v", got, want)
		}
		if f := got.failures(); len(f) != 6 {
			t.Errorf("failures = %q, want one for each of six figures", f)
		}
		// A decoder that reads nothing gives no event: it fails on every
		// pair the folder holds.
		nothingRead := exobiologyCount{
			RawScans: 10, RawSales: 2, RawSaleItems: 3, RawMappings: 5, RawGenera: 3, RawApproachIDs: 2,
		}
		if f := nothingRead.failures(); len(f) != 6 {
			t.Errorf("failures of a decoder that reads nothing = %q, want six", f)
		}
	})

	t.Run("each_pair_that_differs_fails", func(t *testing.T) {
		// Each given figure one above and one below its raw one, the rest
		// matching: exactly one failure, which names the figure.
		for _, tc := range []struct {
			name  string
			given func(*exobiologyCount) *int
			word  string
		}{
			{"scans", func(c *exobiologyCount) *int { return &c.Scans }, "ScanOrganic"},
			{"sales", func(c *exobiologyCount) *int { return &c.Sales }, "SellOrganicData"},
			{"sale_items", func(c *exobiologyCount) *int { return &c.SaleItems }, "BioData"},
			{"mappings", func(c *exobiologyCount) *int { return &c.Mappings }, "SAASignalsFound"},
			{"genera", func(c *exobiologyCount) *int { return &c.Genera }, "Genuses"},
			{"approach_ids", func(c *exobiologyCount) *int { return &c.ApproachIDs }, "ApproachBody"},
		} {
			for _, step := range []int{-1, 1} {
				c := matching
				*tc.given(&c) += step
				f := c.failures()
				if len(f) != 1 || !strings.Contains(f[0], tc.word) {
					t.Errorf("%s %+d: failures = %q, want one that names %s", tc.name, step, f, tc.word)
				}
			}
		}
	})

	t.Run("a_scan_type_not_known_fails", func(t *testing.T) {
		// A scan type the ledger does not know, and an empty one: each is
		// read, changes nothing of the ledger, and is counted.
		got := check(t, folder(
			journaltest.ScanOrganic{At: sec(3), ScanType: "Probe"}.Line(),
			journaltest.ScanOrganic{At: sec(4), ScanType: journaltest.Empty}.Line(),
			journaltest.ScanOrganic{At: sec(5), ScanType: "ANALYSE"}.Line(),
		))
		want := exobiologyCount{Scans: 3, RawScans: 3, ScanTypesNotKnown: 2}
		if got != want {
			t.Errorf("checkExobiologyFolder = %+v, want %+v", got, want)
		}
		if f := got.failures(); len(f) != 1 || !strings.Contains(f[0], "ScanType") {
			t.Errorf("failures = %q, want one that names ScanType", f)
		}
		c := matching
		c.ScanTypesNotKnown = 1
		if f := c.failures(); len(f) != 1 || !strings.Contains(f[0], "ScanType") {
			t.Errorf("failures of %+v = %q, want one that names ScanType", c, f)
		}
	})

	t.Run("a_value_that_differs_fails", func(t *testing.T) {
		got := check(t, folder(
			journaltest.SellOrganicData{At: sec(3), Items: []journaltest.OrganicItem{{Value: tubusValueDiffered}}}.Line(),
		))
		want := exobiologyCount{Sales: 1, RawSales: 1, SaleItems: 1, RawSaleItems: 1, ValuesDiffering: 1, ItemsUnmatched: 1}
		if got != want {
			t.Errorf("checkExobiologyFolder = %+v, want %+v", got, want)
		}
		if f := got.failures(); len(f) != 1 || !strings.Contains(f[0], "species table") {
			t.Errorf("failures = %q, want one that names the species table", f)
		}
		c := matching
		c.ValuesDiffering = 1
		if f := c.failures(); len(f) != 1 || !strings.Contains(f[0], "species table") {
			t.Errorf("failures of %+v = %q, want one that names the species table", c, f)
		}
	})

	t.Run("a_value_not_known_is_reported", func(t *testing.T) {
		got := check(t, folder(
			journaltest.SellOrganicData{At: sec(3), Items: []journaltest.OrganicItem{{Species: speciesNotInTable}}}.Line(),
		))
		want := exobiologyCount{Sales: 1, RawSales: 1, SaleItems: 1, RawSaleItems: 1, ValuesNotKnown: 1, ItemsUnmatched: 1}
		if got != want {
			t.Errorf("checkExobiologyFolder = %+v, want %+v", got, want)
		}
		if f := got.failures(); len(f) > 0 {
			t.Errorf("failures = %q, want none", f)
		}
		c := matching
		c.ValuesConfirmed, c.ValuesNotKnown = 0, 99
		if f := c.failures(); len(f) > 0 {
			t.Errorf("failures of %+v = %q, want none", c, f)
		}
	})

	t.Run("unmatched_items_are_reported", func(t *testing.T) {
		// A sale with no analysis before it, as one of an analysis before
		// the look-back is: reported, and no failure.
		got := check(t, folder(
			journaltest.SellOrganicData{At: sec(3)}.Line(),
		))
		want := exobiologyCount{Sales: 1, RawSales: 1, SaleItems: 1, RawSaleItems: 1, ValuesConfirmed: 1, ItemsUnmatched: 1}
		if got != want {
			t.Errorf("checkExobiologyFolder = %+v, want %+v", got, want)
		}
		if f := got.failures(); len(f) > 0 {
			t.Errorf("failures = %q, want none", f)
		}
		// Whatever the replay's figures, they fail nothing.
		c := matching
		c.Bodies, c.BodiesNotNamed, c.Unsold, c.ItemsUnmatched = 0, 99, 99, 99
		if f := c.failures(); len(f) > 0 {
			t.Errorf("failures of %+v = %q, want none", c, f)
		}
	})

	t.Run("no_exobiology_lines_passes", func(t *testing.T) {
		got := check(t, folder(
			journaltest.Docked{At: sec(3)}.Line(),
		))
		if got != (exobiologyCount{}) {
			t.Errorf("checkExobiologyFolder = %+v, want nothing counted", got)
		}
		if f := got.failures(); len(f) > 0 {
			t.Errorf("failures = %q, want none", f)
		}
	})

	t.Run("count_line", func(t *testing.T) {
		c := exobiologyCount{
			Scans: 20, RawScans: 19, Sales: 18, RawSales: 17, SaleItems: 16, RawSaleItems: 15,
			Mappings: 14, RawMappings: 13, Genera: 12, RawGenera: 11, ApproachIDs: 10, RawApproachIDs: 9,
			ScanTypesNotKnown: 8, ValuesConfirmed: 7, ValuesDiffering: 6, ValuesNotKnown: 5,
			Bodies: 4, BodiesNotNamed: 3, Unsold: 2, ItemsUnmatched: 1,
		}
		want := "live exobiology: scans=20 raw_scans=19 sales=18 raw_sales=17 sale_items=16 raw_sale_items=15 mappings=14 raw_mappings=13 genera=12 raw_genera=11 approach_ids=10 raw_approach_ids=9 scan_types_not_known=8 values_confirmed=7 values_differing=6 values_not_known=5 bodies=4 bodies_not_named=3 unsold=2 items_unmatched=1"
		if got := c.String(); got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
		// A failure holds the check's own words and counts only: no
		// species, genus, body, system or value of the folder.
		f := c.failures()
		if len(f) != 8 {
			t.Errorf("failures = %q, want eight", f)
		}
		for _, line := range append(f, c.String()) {
			for _, value := range []string{"Tubus", "Bacteri", "Cactoid", "Codex", "codex", "Made Up", "Earth", "Sol", "2415500"} {
				if strings.Contains(line, value) {
					t.Errorf("%q holds %q, a value of the folder", line, value)
				}
			}
		}
	})
}
