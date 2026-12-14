package livecheck

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The check of the exobiology lines: every ScanOrganic, SellOrganicData and
// SAASignalsFound line of a journal folder, and the body id of every
// ApproachBody line, decoded through journal, against the raw lines counted
// here, from the raw bytes, with no decoder, so a decoder that reads nothing
// cannot pass once the folder holds such a line. It compares the Value of
// every sale item the reader gave with the species table of gamedata, and it
// replays the folder through commander.State, the one implementation of the
// ledger's rules, one event at a time, and reports what the ledger made of
// the lines.
//
// What it counts is fixed by the plan of cycle 42, contract 4.1, and may not
// change to get a pass:
//
//   - scans, sales and mappings: the OrganicScanned, OrganicDataSold and
//     SurfaceSignalsFound events; raw_scans, raw_sales and raw_mappings: the
//     raw ScanOrganic, SellOrganicData and SAASignalsFound lines.
//   - sale_items: the items of the sale events; raw_sale_items: the entries
//     of the raw BioData arrays.
//   - genera: the genus entries of the mapping events; raw_genera: the
//     entries of the raw Genuses arrays that are JSON objects whose Genus is
//     a JSON text of more than spaces.
//   - approach_ids: the BodyApproached events that give a body id;
//     raw_approach_ids: the raw ApproachBody lines whose BodyID is a whole
//     JSON number not below 0.
//   - scan_types_not_known: the raw ScanOrganic lines whose ScanType is a
//     JSON text that is none of Log, Sample and Analyse, compared without
//     regard to case.
//   - Of the sale items the reader gave, by gamedata.SpeciesBySymbol:
//     values_confirmed, those whose Value is the table's; values_differing,
//     those of a species the table holds at another value; values_not_known,
//     those of a species it lacks.
//   - From the replay, at its end, of the current commander's ledger with an
//     empty query: bodies, the bodies listed; bodies_not_named, those whose
//     name is not known; unsold, the analysed runs not sold; items_unmatched,
//     the sale items matched to no analysis.
//
// It passes when each of the six pairs is equal, scan_types_not_known is 0
// and values_differing is 0, and with no exobiology line at all. The other
// figures are reported and never asserted: a body never named and a sale of
// an analysis before the look-back are the ledger's rules, not faults.
//
// Its line, `live exobiology:`, holds counts only, and a failure names a
// figure and counts, never a species, a genus, a body, a system, a value or
// any other value of the folder.
//
// The owner may be playing while the check runs. The raw lines are counted
// before the reader reads the folder and again after it, and a taking is one
// reading when the two counts are the same: no line the check counts was
// written while the reader read. A taking that is not is taken again, at most
// exobiologyTries times in all; the last is judged.

// The event names of the exobiology lines and of the approach line, as the
// game writes them, the keys the check reads of the raw lines, and the scan
// types the ledger knows.
const (
	eventScanOrganic     = "ScanOrganic"
	eventSellOrganicData = "SellOrganicData"
	eventSAASignalsFound = "SAASignalsFound"
	eventApproachBody    = "ApproachBody"

	keyScanType = "ScanType"
	keyBioData  = "BioData"
	keyGenuses  = "Genuses"
	keyGenus    = "Genus"
	keyBodyID   = "BodyID"
)

// scanTypesKnown are the ScanType words of a ScanOrganic line the ledger
// knows, compared without regard to case.
var scanTypesKnown = []string{"Log", "Sample", "Analyse"}

// exobiologyTries is the most times the folder is taken.
const exobiologyTries = 3

// exobiologyCount is what the check found, in counts.
type exobiologyCount struct {
	Scans             int // OrganicScanned events decoded
	RawScans          int // raw ScanOrganic lines
	Sales             int // OrganicDataSold events decoded
	RawSales          int // raw SellOrganicData lines
	SaleItems         int // items of the sale events
	RawSaleItems      int // entries of the raw BioData arrays
	Mappings          int // SurfaceSignalsFound events decoded
	RawMappings       int // raw SAASignalsFound lines
	Genera            int // genus entries of the mapping events
	RawGenera         int // raw Genuses entries that are objects with a Genus text
	ApproachIDs       int // BodyApproached events that give a body id
	RawApproachIDs    int // raw ApproachBody lines whose BodyID is a whole number not below 0
	ScanTypesNotKnown int // raw ScanOrganic lines whose ScanType is a text none of the three
	ValuesConfirmed   int // sale items whose Value is the species table's
	ValuesDiffering   int // sale items of a species the table holds at another value
	ValuesNotKnown    int // sale items of a species the table lacks
	Bodies            int // the replay's bodies listed with an empty query
	BodiesNotNamed    int // those of them whose name is not known
	Unsold            int // the replay's analysed runs not sold
	ItemsUnmatched    int // the replay's sale items matched to no analysis
}

// String is the one line the check logs. It holds counts only.
func (c exobiologyCount) String() string {
	return fmt.Sprintf("live exobiology: scans=%d raw_scans=%d sales=%d raw_sales=%d sale_items=%d raw_sale_items=%d mappings=%d raw_mappings=%d genera=%d raw_genera=%d approach_ids=%d raw_approach_ids=%d scan_types_not_known=%d values_confirmed=%d values_differing=%d values_not_known=%d bodies=%d bodies_not_named=%d unsold=%d items_unmatched=%d",
		c.Scans, c.RawScans, c.Sales, c.RawSales, c.SaleItems, c.RawSaleItems,
		c.Mappings, c.RawMappings, c.Genera, c.RawGenera, c.ApproachIDs, c.RawApproachIDs,
		c.ScanTypesNotKnown, c.ValuesConfirmed, c.ValuesDiffering, c.ValuesNotKnown,
		c.Bodies, c.BodiesNotNamed, c.Unsold, c.ItemsUnmatched)
}

// failures returns what is wrong, in words of this test's own and counts;
// none when it passes. The values confirmed and not known and the figures of
// the replay fail nothing.
func (c exobiologyCount) failures() []string {
	var out []string
	for _, f := range []struct {
		what     string
		got, raw int
	}{
		{"scans (ScanOrganic lines)", c.Scans, c.RawScans},
		{"sales (SellOrganicData lines)", c.Sales, c.RawSales},
		{"sale items (entries of BioData)", c.SaleItems, c.RawSaleItems},
		{"mappings (SAASignalsFound lines)", c.Mappings, c.RawMappings},
		{"genera of a mapping (entries of Genuses with a Genus)", c.Genera, c.RawGenera},
		{"body ids of an approach (ApproachBody lines with a BodyID)", c.ApproachIDs, c.RawApproachIDs},
	} {
		if f.got != f.raw {
			out = append(out, fmt.Sprintf("the reader gave %d %s, and the raw lines hold %d", f.got, f.what, f.raw))
		}
	}
	if c.ScanTypesNotKnown != 0 {
		out = append(out, fmt.Sprintf("%d ScanOrganic lines hold a ScanType that is none of Log, Sample and Analyse", c.ScanTypesNotKnown))
	}
	if c.ValuesDiffering != 0 {
		out = append(out, fmt.Sprintf("%d sale items (SellOrganicData) were paid a Value other than the species table's for their species", c.ValuesDiffering))
	}
	return out
}

// rawExobiology is what the raw lines of a folder hold, in counts.
type rawExobiology struct {
	scans, sales, saleItems, mappings, genera, approachIDs, scanTypesNotKnown int
}

// add adds the counts of d to r.
func (r *rawExobiology) add(d rawExobiology) {
	r.scans += d.scans
	r.sales += d.sales
	r.saleItems += d.saleItems
	r.mappings += d.mappings
	r.genera += d.genera
	r.approachIDs += d.approachIDs
	r.scanTypesNotKnown += d.scanTypesNotKnown
}

// checkExobiologyFolder reads the journal folder dir, raw and through
// journal, replays it through commander.State and checks it, taking it again
// while a line the check counts was written during the reading, at most
// exobiologyTries times in all.
func checkExobiologyFolder(ctx context.Context, dir string) (exobiologyCount, error) {
	var c exobiologyCount
	for range exobiologyTries {
		before, err := countRawExobiology(dir)
		if err != nil {
			return exobiologyCount{}, err
		}
		batches, err := readFolder(ctx, dir)
		if err != nil {
			return exobiologyCount{}, err
		}
		after, err := countRawExobiology(dir)
		if err != nil {
			return exobiologyCount{}, err
		}
		c = countExobiologyEvents(batches)
		replayExobiology(batches, &c)
		c.RawScans, c.RawSales, c.RawSaleItems = after.scans, after.sales, after.saleItems
		c.RawMappings, c.RawGenera, c.RawApproachIDs = after.mappings, after.genera, after.approachIDs
		c.ScanTypesNotKnown = after.scanTypesNotKnown
		if before == after {
			break
		}
	}
	return c, nil
}

// countExobiologyEvents counts the exobiology events of batches, the sale
// items and genus entries they give, the approach events that give a body id,
// and the sale items by what the species table holds for their species. It
// reads every event the reader decoded, whatever its file: the raw count
// reads the same files.
func countExobiologyEvents(batches []commander.Batch) exobiologyCount {
	var c exobiologyCount
	for _, b := range batches {
		for _, e := range b.Events {
			switch e := e.(type) {
			case commander.OrganicScanned:
				c.Scans++
			case commander.OrganicDataSold:
				c.Sales++
				c.SaleItems += len(e.Items)
				for _, it := range e.Items {
					row, ok := gamedata.SpeciesBySymbol(it.Species)
					switch {
					case !ok:
						c.ValuesNotKnown++
					case row.Value == it.Value:
						c.ValuesConfirmed++
					default:
						c.ValuesDiffering++
					}
				}
			case commander.SurfaceSignalsFound:
				c.Mappings++
				c.Genera += len(e.Genera.Value)
			case commander.BodyApproached:
				c.ApproachIDs += given(e.BodyID.Given)
			}
		}
	}
	return c
}

// replayExobiology applies batches, oldest first, to a new State one event at
// a time, and counts in c, of the current commander's ledger at the end asked
// with an empty query, the bodies listed, those whose name is not known, the
// analysed runs not sold and the sale items matched to no analysis. With no
// commander held it counts nothing.
func replayExobiology(batches []commander.Batch, c *exobiologyCount) {
	s := commander.NewState()
	for _, b := range batches {
		events := b.Events
		b.Events = nil
		s.ApplyBatch(b) // the facts of the file, then its events one at a time
		for _, e := range events {
			s.Apply(e)
		}
	}
	ledger := s.Exobiology(commander.ExobiologyQuery{})
	if ledger.Known != commander.KnownYes {
		return
	}
	c.Bodies = len(ledger.Bodies)
	for _, body := range ledger.Bodies {
		c.BodiesNotNamed += given(!body.Name.Given)
	}
	c.Unsold = ledger.Totals.Unsold
	c.ItemsUnmatched = ledger.Unmatched.Items
}

// countRawExobiology counts the raw exobiology lines and the raw approach
// lines with a body id in every journal file of dir that the reader reads.
func countRawExobiology(dir string) (rawExobiology, error) {
	files, _, err := rawJournals(dir)
	if err != nil {
		return rawExobiology{}, err
	}
	var r rawExobiology
	for name, data := range files {
		if !readerReads(name) {
			continue
		}
		r.add(rawExobiologyOf(data))
	}
	return r, nil
}

// rawExobiologyOf counts the exobiology lines of one journal file, what they
// hold, and its approach lines with a body id. It reads the lines rawEvents
// gives: as the reader does, only whole lines, and none that is not a JSON
// object.
func rawExobiologyOf(data []byte) rawExobiology {
	var r rawExobiology
	for event, fields := range rawEvents(data) {
		switch event {
		case eventScanOrganic:
			r.scans++
			r.scanTypesNotKnown += given(isRawScanTypeNotKnown(fields[keyScanType]))
		case eventSellOrganicData:
			r.sales++
			r.saleItems += len(rawArray(fields[keyBioData]))
		case eventSAASignalsFound:
			r.mappings++
			for _, entry := range rawArray(fields[keyGenuses]) {
				var genus map[string]json.RawMessage
				if json.Unmarshal(entry, &genus) == nil && genus != nil && holdsRawText(genus[keyGenus]) {
					r.genera++
				}
			}
		case eventApproachBody:
			r.approachIDs += given(holdsRawWholeNotBelow0(fields[keyBodyID]))
		}
	}
	return r
}

// rawArray returns the entries of a raw value that is a JSON array, and none
// for any other value.
func rawArray(raw json.RawMessage) []json.RawMessage {
	var entries []json.RawMessage
	if raw == nil || json.Unmarshal(raw, &entries) != nil {
		return nil
	}
	return entries
}

// isRawScanTypeNotKnown says whether a raw value is a JSON text that is none
// of the scan types the ledger knows, compared without regard to case.
func isRawScanTypeNotKnown(raw json.RawMessage) bool {
	var v string
	if raw == nil || json.Unmarshal(raw, &v) != nil {
		return false
	}
	for _, known := range scanTypesKnown {
		if strings.EqualFold(v, known) {
			return false
		}
	}
	return true
}

// holdsRawWholeNotBelow0 says whether a raw value is a JSON number that is a
// whole number not below 0.
func holdsRawWholeNotBelow0(raw json.RawMessage) bool {
	var v any
	if raw == nil || json.Unmarshal(raw, &v) != nil {
		return false
	}
	n, ok := v.(float64)
	return ok && n >= 0 && n == math.Trunc(n)
}

// TestLiveExobiology runs the check of the exobiology lines over the real
// journal folder. It passes when the reader gave every scan, sale, sale item,
// mapping, genus entry and approach body id the raw lines hold, no scan has a
// ScanType the ledger does not know, and no sale item was paid a value other
// than the species table's; and with no exobiology line at all. It logs one
// line of counts, and on a failure counts only.
func TestLiveExobiology(t *testing.T) {
	dir := journalFolder(t)
	c, err := checkExobiologyFolder(t.Context(), dir)
	if err != nil {
		t.Fatal(folderFailure(err))
	}
	t.Log(c)
	for _, f := range c.failures() {
		t.Error(f)
	}
}
