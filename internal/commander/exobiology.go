package commander

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The exobiology ledger: the commander's runs of species on bodies, the
// genera of the last genus list given for each body, and the sales matched to
// the runs. Contract 3 of the plan of cycle 42. The events are those of
// exobiology_events.go, and Died.
//
//   - The ledger is kept for the current commander, as the trades are; an
//     exobiology line before any Login changes nothing of a ledger. Every
//     symbol is kept in the normal form of gamedata.Normalize. A body is its
//     system's address and its body id.
//   - The names of bodies and systems are game facts, kept for no commander
//     and before any Login, as the names of stations are: the name of a body,
//     by its system's address and its body id, is that of the last
//     BodyApproached that gave a body id and an address or SurfaceSignalsFound
//     that gave a body name, whichever was applied last; the name of a system,
//     by its address, is that of the last Located, Jumped, CarrierJumped or
//     BodyApproached that gave both. A name that is empty or only spaces
//     changes nothing. A view looks names up when it is taken, so a body named
//     after its scan is shown by that name.
//   - A run is one species on one body from its first line, with its
//     progress, the words of AllExobiologyProgress, and how many samples it
//     had. At most one run is unfinished: logged, sampled_once or
//     sampled_twice. A ScanOrganic line acts by its scan type, compared
//     without regard to case:
//   - A Log begins a run of its species on its body, and drops the one
//     unfinished run (progress dropped) when that run is of another species
//     or another body, or begins it again when it is of the same species on
//     the same body. The drop by a Log of another species, and the new start
//     by a Log of the same species on the same body, are what the journals
//     show; the drop by a Log on another body is the server's own.
//   - A Sample adds a sample to the unfinished run when it is of its species
//     on its body: sampled_once at two samples, sampled_twice at three and
//     past them. Otherwise its Log was not read: it begins a run at
//     sampled_once, two samples, and drops the unfinished run, if any, as a
//     Log would.
//   - An Analyse finishes the latest run of its body and species that has had
//     its third sample, the Log's sample being the first, and is not
//     analysed: the unfinished one, or a dropped one, which is the server's
//     own rule. That run is analysed. With no such run held it changes
//     nothing: the run may not have had its third sample, may be analysed
//     already, may have been cleared by a death, or may have begun before the
//     look-back.
//   - Any other scan type changes nothing.
//   - A SurfaceSignalsFound whose genus list is given sets the body's genera
//     to that list, each symbol once, in the line's order, with the line's
//     time, and marks the body mapped; a later list of the same symbols, in
//     any order, changes nothing, not the time; another list replaces it. A
//     line with no list changes nothing. The game writes the line again at
//     login, so it does not say the body was mapped just then.
//   - A death (Died) clears every unsold analysed run, the unfinished one and
//     every dropped one: they leave the ledger. A sold run stays, and so does
//     what is known of each body. A Resurrect clears nothing, whether or not a
//     Died came before it. Both rules are the owner's.
//   - What a death took out is kept apart from the runs: each unsold analysed
//     run it cleared, with the death's time. An unfinished run and a dropped
//     one, a dropped one with three samples too, are not kept. Nothing
//     matches a run kept so, not a sale and not an Analyse.
//   - Each item of a sale line is matched, in the line's order, to the oldest
//     unsold analysis of its species, by symbol, the one whose Analyse line
//     was applied first that no earlier item took; the variant plays no part,
//     and a sale line names no body. The run is then sold, with the item's
//     Value and Bonus and the line's time. An item matched to no analysis, one
//     analysed before the look-back or before a death that did not in fact
//     lose it, is counted, with its Value and Bonus summed, and changes no
//     run. The matching is the owner's rule.
//   - The bodies the list shows are those with a ScanOrganic line that changed
//     the ledger or a non-empty genus list; a body stays in it after a death
//     has cleared every run it had.
//   - The ledger counts from the start of the oldest journal file applied; the
//     question reads every journal file inside the look-back.
//
// State.Exobiology works out every figure and sum of the ledger, for the
// bodies a query keeps; no other package adds them up.

// DefaultExobiologyRows and MaxExobiologyRows are the default and the largest
// number of bodies of one page of the exobiology log. The list of bodies
// itself has no bound.
const (
	DefaultExobiologyRows = 8
	MaxExobiologyRows     = 8
)

// MaxExobiologySpecies is the most runs a body of the view lists.
const MaxExobiologySpecies = 10

// MaxExobiologyGenera is the most genera a body of the view lists, in each of
// its two lists of genera.
const MaxExobiologyGenera = 12

// MaxNamedBodies is the most body names a query is meant to hold, for the
// schema of the tool that asks; the question itself takes any number.
const MaxNamedBodies = 25

// ExobiologyProgress is how far a run has come, by this project's word for
// it.
type ExobiologyProgress string

// The words of a run's progress.
const (
	// ExobiologyLogged is a run with its first sample, its Log.
	ExobiologyLogged ExobiologyProgress = "logged"
	// ExobiologySampledOnce is a run with two samples.
	ExobiologySampledOnce ExobiologyProgress = "sampled_once"
	// ExobiologySampledTwice is a run with three samples, not yet analysed.
	ExobiologySampledTwice ExobiologyProgress = "sampled_twice"
	// ExobiologyAnalysed is a run whose Analyse line came, sold or not.
	ExobiologyAnalysed ExobiologyProgress = "analysed"
	// ExobiologyDropped is a run left unfinished when another began.
	ExobiologyDropped ExobiologyProgress = "dropped"
)

// AllExobiologyProgress returns the closed list of the words of a run's
// progress, in this order: logged, sampled_once, sampled_twice, analysed,
// dropped. Each call returns a new slice.
func AllExobiologyProgress() []ExobiologyProgress {
	return []ExobiologyProgress{
		ExobiologyLogged, ExobiologySampledOnce, ExobiologySampledTwice, ExobiologyAnalysed, ExobiologyDropped,
	}
}

// progressOf returns the progress of an unfinished run with a number of
// samples.
func progressOf(samples int) ExobiologyProgress {
	switch {
	case samples <= 1:
		return ExobiologyLogged
	case samples == 2:
		return ExobiologySampledOnce
	}
	return ExobiologySampledTwice
}

// ExobiologyQuery is what the exobiology log is asked for. Each part is empty
// for none; the query is never changed.
type ExobiologyQuery struct {
	// System keeps the bodies whose system's name is known and matches it by
	// the fold of foldName. Empty or only spaces is none.
	System string
	// Bodies keeps the bodies whose name is known and matches one of the
	// names by the fold, a body mapped with no genera among them; each name
	// that matches no body the other filters keep is given back. A name that
	// is empty or only spaces is none.
	Bodies []string
	// UnsoldOnly keeps of each body only its analysed runs not sold; without
	// Bodies it also keeps only the bodies that hold one.
	UnsoldOnly bool
}

// ExobiologyLedger is the current commander's exobiology ledger, for the
// bodies a query keeps. Its values are set only when Known is KnownYes, which
// is once a commander is held.
type ExobiologyLedger struct {
	Known Known
	// Bodies are every body the query keeps, newest first by the time of the
	// body's latest ScanOrganic line or the time its genus list was set,
	// whichever is later, then by system address and body id.
	Bodies []ExobiologyBody
	// Totals are those of the runs the query keeps, counted before any is
	// left out of a body's list.
	Totals ExobiologyTotals
	// RemovedByDeaths is what deaths took out of the ledger on the bodies that
	// the query's System and Bodies keep, whatever its UnsoldOnly.
	RemovedByDeaths ExobiologyRemoved
	// Unmatched are the sale items matched to no analysis, of the whole
	// ledger whatever the query.
	Unmatched ExobiologyUnmatched
	// NamesNotMatched are, for a query by Bodies, each name, as typed with its
	// spaces trimmed, that matches no body the other filters keep, once each
	// by the fold, in the order typed. Empty for any other query.
	NamesNotMatched []string
	// CountsFrom is the time the ledger counts from, the start of the oldest
	// journal file applied, and CountsFromReason why, by the words of the
	// fines and bounties. CountsFrom is zero when no journal file read gave
	// its start.
	CountsFrom       time.Time
	CountsFromReason CrimeCountsFromReason
}

// ExobiologyBody is one body of the ledger.
type ExobiologyBody struct {
	// System is the name of the body's system, not given when no line named
	// it.
	System Opt[string]
	// BodyID is the body's id within its system.
	BodyID BodyID
	// Name is the body's name, not given when no line named it.
	Name Opt[string]
	// Mapped says that a genus list was given for the body, an empty one
	// among them.
	Mapped bool
	// Genera are the genera of the body's last genus list, in its order, at
	// most MaxExobiologyGenera; GeneraLeftOut is how many more there are.
	Genera        []ExobiologyGenus
	GeneraLeftOut int
	// GeneraNotAnalysed are the genera of that list that no analysed run of
	// the body has, sold or not, at most MaxExobiologyGenera;
	// GeneraNotAnalysedLeftOut is how many more there are.
	GeneraNotAnalysed        []ExobiologyGenus
	GeneraNotAnalysedLeftOut int
	// Runs are the body's runs the query keeps, newest first by the time of
	// their latest line, at most MaxExobiologySpecies; RunsLeftOut is how
	// many more there are.
	Runs        []ExobiologyRun
	RunsLeftOut int
}

// ExobiologyGenus is a genus as the view shows it.
type ExobiologyGenus struct {
	// Symbol is the genus's symbol in normal form; for a run whose lines gave
	// none, the key of the genus the species table gives its species.
	Symbol string
	// Key is the key of the genus table's row the symbol reduces to, not
	// given when it reduces to none.
	Key Opt[string]
	// Name is the row's name, or, when there is no row, the line's display
	// text, or else the symbol.
	Name string
	// Unsure is empty, or why the genus table's row is in doubt.
	Unsure string
}

// ExobiologyRun is one run of the ledger: one species on one body.
type ExobiologyRun struct {
	// Genus is the genus of the run's lines, or, when they gave none, the
	// genus the species table gives its species; not given when neither.
	Genus Opt[ExobiologyGenus]
	// Species is the species' symbol in normal form, and SpeciesName its
	// display text as the latest line of the run gave it, or else the symbol.
	Species     string
	SpeciesName string
	// Variant is the variant's symbol in normal form, and VariantName its
	// display text, or else the symbol; neither is given when no line of the
	// run gave a variant.
	Variant     Opt[string]
	VariantName Opt[string]
	Progress    ExobiologyProgress
	// LastAt is the time of the run's latest line, and AnalysedAt that of its
	// Analyse line, given once it is analysed.
	LastAt     time.Time
	AnalysedAt Opt[time.Time]
	// Value is the species' base value from the species table, not given when
	// the table lacks it; Unsure is empty, or why the table's value is in
	// doubt.
	Value  Opt[int64]
	Unsure string
	// Sold says that a sale was matched to the run, and Sale is that sale.
	Sold bool
	Sale Opt[ExobiologySale]
}

// ExobiologySale is what a sale line gave for the item matched to a run.
type ExobiologySale struct {
	// Value and Bonus are the item's, as the line wrote them, and At the
	// line's time.
	Value int64
	Bonus int64
	At    time.Time
}

// ExobiologyTotals are the figures of the analysed runs not sold among the
// runs a query keeps. Every sum is held within 64 bits.
type ExobiologyTotals struct {
	// Unsold is how many analysed runs are not sold, and UnsoldValue the sum
	// of their base values known.
	Unsold      int
	UnsoldValue int64
	// ValuesNotKnown is how many of them have no value known, and
	// ValuesUnsure how many of the values summed are in doubt.
	ValuesNotKnown int
	ValuesUnsure   int
}

// ExobiologyRemoved are the figures of the analysed runs not sold that deaths
// took out of the ledger, zero when none was. That a death loses them is this
// project's own rule, not a thing the journal says. The figures are worked out
// as those of ExobiologyTotals are.
type ExobiologyRemoved struct {
	// Species is how many runs were taken out, and Value the sum of their base
	// values known.
	Species int
	Value   int64
	// ValuesNotKnown is how many of them have no value known, and
	// ValuesUnsure how many of the values summed are in doubt.
	ValuesNotKnown int
	ValuesUnsure   int
	// LastDeathAt is the time of the last death that took one of them out.
	LastDeathAt time.Time
}

// ExobiologyUnmatched are the sale items matched to no analysis: how many,
// and their Value and Bonus summed, each held within 64 bits.
type ExobiologyUnmatched struct {
	Items int
	Value int64
	Bonus int64
}

// bodyKey is a body: its system's address and its body id.
type bodyKey struct {
	address SystemAddress
	body    BodyID
}

// heldExobiology is one commander's exobiology ledger.
type heldExobiology struct {
	runs       []*heldRun // in the order their first line was applied
	unfinished *heldRun   // the unfinished run, nil when there is none
	bodies     map[bodyKey]*heldBody
	analyses   int // the Analyse lines that finished a run, counted
	unmatched  ExobiologyUnmatched
	removed    []removedRun // in the order the deaths were applied
}

// removedRun is an analysed run not sold that a death took out of the ledger,
// with the death's time.
type removedRun struct {
	run  *heldRun
	died time.Time
}

// heldRun is one run as kept.
type heldRun struct {
	body        bodyKey
	species     string // in normal form
	speciesText Opt[string]
	genus       Opt[string] // in normal form
	genusText   Opt[string]
	variant     Opt[string] // in normal form
	variantText Opt[string]
	progress    ExobiologyProgress
	samples     int
	lastAt      time.Time
	analysedAt  time.Time
	analysed    int // the place of its Analyse among those that finished a run, from 1; 0 until analysed
	sold        bool
	sale        ExobiologySale
}

// heldBody is what the ledger knows of a body beside its runs.
type heldBody struct {
	scanned   bool      // a ScanOrganic line of the body changed the ledger
	scannedAt time.Time // the latest time of such a line
	mapped    bool      // a genus list was given
	genera    []heldGenus
	mappedAt  time.Time // the time of the line that set the genera
}

// heldGenus is a genus of a body's genus list as kept.
type heldGenus struct {
	symbol string // in normal form
	text   Opt[string]
}

// body returns the body of a key, kept from now on.
func (x *heldExobiology) body(k bodyKey) *heldBody {
	if x.bodies == nil {
		x.bodies = map[bodyKey]*heldBody{}
	}
	b := x.bodies[k]
	if b == nil {
		b = &heldBody{}
		x.bodies[k] = b
	}
	return b
}

// scanned applies an OrganicScanned.
func (x *heldExobiology) scanned(e OrganicScanned) {
	key := bodyKey{address: e.Address, body: e.Body}
	species := gamedata.Normalize(e.Species)
	u := x.unfinished
	same := u != nil && u.body == key && u.species == species
	var r *heldRun
	switch {
	case strings.EqualFold(e.ScanType, "Log"):
		if same {
			r = u
			r.samples = 1
		} else {
			x.drop()
			r = x.begin(key, species, 1)
		}
		r.progress = progressOf(r.samples)
	case strings.EqualFold(e.ScanType, "Sample"):
		if same {
			r = u
			r.samples = min(r.samples+1, 3)
		} else {
			x.drop()
			r = x.begin(key, species, 2)
		}
		r.progress = progressOf(r.samples)
	case strings.EqualFold(e.ScanType, "Analyse"):
		if r = x.toAnalyse(key, species); r == nil {
			return
		}
		x.analyses++
		r.progress, r.analysedAt, r.analysed = ExobiologyAnalysed, e.At, x.analyses
		if r == x.unfinished {
			x.unfinished = nil
		}
	default:
		return
	}
	r.lastAt = e.At
	r.took(e)
	b := x.body(key)
	if !b.scanned || e.At.After(b.scannedAt) {
		b.scanned, b.scannedAt = true, e.At
	}
}

// drop drops the unfinished run, if any.
func (x *heldExobiology) drop() {
	if x.unfinished != nil {
		x.unfinished.progress = ExobiologyDropped
		x.unfinished = nil
	}
}

// begin begins a run of a species on a body with a number of samples, the
// unfinished one from now on.
func (x *heldExobiology) begin(key bodyKey, species string, samples int) *heldRun {
	r := &heldRun{body: key, species: species, samples: samples}
	x.runs = append(x.runs, r)
	x.unfinished = r
	return r
}

// toAnalyse returns the latest run of a body and species that has had its
// third sample and is not analysed, nil when there is none.
func (x *heldExobiology) toAnalyse(key bodyKey, species string) *heldRun {
	for i := len(x.runs) - 1; i >= 0; i-- {
		r := x.runs[i]
		if r.body == key && r.species == species && r.samples >= 3 && r.progress != ExobiologyAnalysed {
			return r
		}
	}
	return nil
}

// took keeps what a line of the run gives of its genus, species and variant:
// each part the line gives replaces the one held.
func (r *heldRun) took(e OrganicScanned) {
	keepText(&r.speciesText, e.SpeciesText)
	if e.Genus.Given {
		r.genus = Some(gamedata.Normalize(e.Genus.Value))
	}
	keepText(&r.genusText, e.GenusText)
	if e.Variant.Given {
		r.variant = Some(gamedata.Normalize(e.Variant.Value))
	}
	keepText(&r.variantText, e.VariantText)
}

// keepText replaces a display text held with one a line gives, when it holds
// more than spaces.
func keepText(dst *Opt[string], text Opt[string]) {
	if text.Given && !blank(text.Value) {
		*dst = text
	}
}

// mapped applies a SurfaceSignalsFound.
func (x *heldExobiology) mapped(e SurfaceSignalsFound) {
	if !e.Genera.Given {
		return
	}
	var list []heldGenus
	for _, g := range e.Genera.Value {
		symbol := gamedata.Normalize(g.Genus)
		if !slices.ContainsFunc(list, func(h heldGenus) bool { return h.symbol == symbol }) {
			list = append(list, heldGenus{symbol: symbol, text: g.Text})
		}
	}
	b := x.body(bodyKey{address: e.Address, body: e.Body})
	if b.mapped && sameSymbols(b.genera, list) {
		return
	}
	b.mapped, b.genera, b.mappedAt = true, list, e.At
}

// sameSymbols says whether two genus lists, each of distinct symbols, hold
// the same symbols, in any order.
func sameSymbols(a, b []heldGenus) bool {
	if len(a) != len(b) {
		return false
	}
	for _, g := range a {
		if !slices.ContainsFunc(b, func(h heldGenus) bool { return h.symbol == g.symbol }) {
			return false
		}
	}
	return true
}

// die applies a death: every run not sold leaves the ledger, and the analysed
// ones among them are kept as removed.
func (x *heldExobiology) die(at time.Time) {
	for _, r := range x.runs {
		if r.unsold() {
			x.removed = append(x.removed, removedRun{run: r, died: at})
		}
	}
	x.runs = slices.DeleteFunc(x.runs, func(r *heldRun) bool { return !r.sold })
	x.unfinished = nil
}

// unsold says whether a run is analysed and not sold.
func (r *heldRun) unsold() bool { return r.progress == ExobiologyAnalysed && !r.sold }

// sold applies an OrganicDataSold: each item, in the line's order, is matched
// to the oldest unsold analysis of its species, or counted as matched to
// none.
func (x *heldExobiology) sold(e OrganicDataSold) {
	for _, it := range e.Items {
		r := x.oldestUnsold(gamedata.Normalize(it.Species))
		if r == nil {
			x.unmatched.Items++
			x.unmatched.Value = addHeld(x.unmatched.Value, it.Value)
			x.unmatched.Bonus = addHeld(x.unmatched.Bonus, it.Bonus)
			continue
		}
		r.sold = true
		r.sale = ExobiologySale{Value: it.Value, Bonus: it.Bonus, At: e.At}
	}
}

// oldestUnsold returns the analysed run of a species not sold whose Analyse
// line was applied first, nil when there is none.
func (x *heldExobiology) oldestUnsold(species string) *heldRun {
	var out *heldRun
	for _, r := range x.runs {
		if r.species == species && r.unsold() &&
			(out == nil || r.analysed < out.analysed) {
			out = r
		}
	}
	return out
}

// nameExobiologyPlaces keeps the names of bodies and systems an event gives:
// game facts, kept for no commander.
func (s *State) nameExobiologyPlaces(e Event) {
	switch e := e.(type) {
	case Located:
		s.nameSystem(e.Address, Some(e.System))
	case Jumped:
		s.nameSystem(e.Address, Some(e.System))
	case CarrierJumped:
		s.nameSystem(e.Address, Some(e.System))
	case BodyApproached:
		if !e.Address.Given {
			return
		}
		s.nameSystem(e.Address.Value, e.System)
		if e.BodyID.Given {
			s.nameBody(bodyKey{address: e.Address.Value, body: e.BodyID.Value}, Some(e.Body))
		}
	case SurfaceSignalsFound:
		s.nameBody(bodyKey{address: e.Address, body: e.Body}, e.BodyName)
	}
}

// nameSystem keeps the name a line gives the system of an address.
func (s *State) nameSystem(address SystemAddress, name Opt[string]) {
	if name.Given && !blank(name.Value) {
		s.systemNames[address] = name.Value
	}
}

// nameBody keeps the name a line gives a body.
func (s *State) nameBody(k bodyKey, name Opt[string]) {
	if name.Given && !blank(name.Value) {
		s.bodyNames[k] = name.Value
	}
}

// optName returns a name kept in a map, not given when none is.
func optName[K comparable](names map[K]string, k K) Opt[string] {
	if n, ok := names[k]; ok {
		return Some(n)
	}
	return Opt[string]{}
}

// Exobiology returns the current commander's exobiology ledger, for the
// bodies a query keeps. When no commander is held, it is not found, for the
// reason the walk back ended. It counts from the start of the oldest journal
// file applied, which the reason the walk back ended says is the oldest on the
// PC or the oldest inside the look-back cap. The query is not changed.
func (s *State) Exobiology(q ExobiologyQuery) ExobiologyLedger {
	c := s.current
	if c == nil {
		return ExobiologyLedger{Known: s.reason(c, false)}
	}
	x := &c.exobiology
	out := ExobiologyLedger{
		Known:            KnownYes,
		Bodies:           []ExobiologyBody{},
		Unmatched:        x.unmatched,
		CountsFrom:       s.oldestStart,
		CountsFromReason: CrimesCountFromOldestJournal,
	}
	if s.walkStoppedAtLookBack() {
		out.CountsFromReason = CrimesCountFromLookBackLimit
	}
	system := foldName(q.System)
	names := newTypedNames(q.Bodies, foldName)
	byBody := map[bodyKey][]*heldRun{}
	for _, r := range x.runs {
		byBody[r.body] = append(byBody[r.body], r)
	}
	removed := map[bodyKey][]removedRun{}
	for _, r := range x.removed {
		removed[r.run.body] = append(removed[r.run.body], r)
	}
	type kept struct {
		key  bodyKey
		at   time.Time
		body ExobiologyBody
	}
	var bodies []kept
	for key, b := range x.bodies {
		if in := optName(s.systemNames, key.address); system != "" && (!in.Given || foldName(in.Value) != system) {
			continue
		}
		if names.any() {
			if name := optName(s.bodyNames, key); !name.Given || !names.match(name.Value) {
				continue
			}
		} else if !b.scanned && len(b.genera) == 0 {
			continue
		}
		// Before UnsoldOnly is asked: it leaves out the very body whose only
		// analysis a death took.
		out.RemovedByDeaths.add(removed[key])
		v, totals := s.exobiologyBody(key, b, byBody[key], q.UnsoldOnly)
		if q.UnsoldOnly && !names.any() && totals.Unsold == 0 {
			continue
		}
		out.Totals.add(totals)
		at := b.scannedAt
		if b.mapped && b.mappedAt.After(at) {
			at = b.mappedAt
		}
		bodies = append(bodies, kept{key: key, at: at, body: v})
	}
	slices.SortFunc(bodies, func(a, b kept) int {
		return cmp.Or(b.at.Compare(a.at), cmp.Compare(a.key.address, b.key.address), cmp.Compare(a.key.body, b.key.body))
	})
	for _, b := range bodies {
		out.Bodies = append(out.Bodies, b.body)
	}
	out.NamesNotMatched = names.notMatched()
	return out
}

// exobiologyBody returns a body as the view shows it, with the totals of the
// runs it keeps. runs are the body's runs, in the order applied.
func (s *State) exobiologyBody(key bodyKey, b *heldBody, runs []*heldRun, unsoldOnly bool) (ExobiologyBody, ExobiologyTotals) {
	v := ExobiologyBody{
		System: optName(s.systemNames, key.address),
		BodyID: key.body,
		Name:   optName(s.bodyNames, key),
		Mapped: b.mapped,
	}
	genera := make([]ExobiologyGenus, 0, len(b.genera))
	for _, g := range b.genera {
		genera = append(genera, genusShown(g.symbol, g.text))
	}
	var analysed []ExobiologyGenus // the genera of the body's analysed runs
	for _, r := range runs {
		if g := r.genusShown(); r.progress == ExobiologyAnalysed && g.Given {
			analysed = append(analysed, g.Value)
		}
	}
	notAnalysed := []ExobiologyGenus{}
	for _, g := range genera {
		if !slices.ContainsFunc(analysed, func(a ExobiologyGenus) bool { return sameGenus(a, g) }) {
			notAnalysed = append(notAnalysed, g)
		}
	}
	v.Genera, v.GeneraLeftOut = boundTo(genera, MaxExobiologyGenera)
	v.GeneraNotAnalysed, v.GeneraNotAnalysedLeftOut = boundTo(notAnalysed, MaxExobiologyGenera)

	var totals ExobiologyTotals
	shown := []ExobiologyRun{}
	for i := len(runs) - 1; i >= 0; i-- {
		r := runs[i]
		unsold := r.unsold()
		if unsoldOnly && !unsold {
			continue
		}
		run := r.view()
		if unsold {
			totals.addUnsold(run)
		}
		shown = append(shown, run)
	}
	// In reverse of the order applied, the later run is first; a line written
	// out of time order takes its place by its time.
	slices.SortStableFunc(shown, func(a, b ExobiologyRun) int { return b.LastAt.Compare(a.LastAt) })
	v.Runs, v.RunsLeftOut = boundTo(shown, MaxExobiologySpecies)
	return v, totals
}

// view returns a run as the view shows it.
func (r *heldRun) view() ExobiologyRun {
	v := ExobiologyRun{
		Genus:       r.genusShown(),
		Species:     r.species,
		SpeciesName: textOr(r.speciesText, r.species),
		Progress:    r.progress,
		LastAt:      r.lastAt,
	}
	if r.variant.Given {
		v.Variant = r.variant
		v.VariantName = Some(textOr(r.variantText, r.variant.Value))
	}
	if r.progress == ExobiologyAnalysed {
		v.AnalysedAt = Some(r.analysedAt)
	}
	if sp, ok := gamedata.SpeciesBySymbol(r.species); ok {
		v.Value, v.Unsure = Some(sp.Value), sp.Unsure
	}
	if r.sold {
		v.Sold, v.Sale = true, Some(r.sale)
	}
	return v
}

// genusShown returns the genus of a run: that of its lines, or, when they gave
// none, the genus the species table gives its species; not given when
// neither.
func (r *heldRun) genusShown() Opt[ExobiologyGenus] {
	if r.genus.Given {
		return Some(genusShown(r.genus.Value, r.genusText))
	}
	if sp, ok := gamedata.SpeciesBySymbol(r.species); ok {
		return Some(genusShown(sp.Genus, Opt[string]{}))
	}
	return Opt[ExobiologyGenus]{}
}

// genusShown returns a genus as the view shows it: with the key, name and
// reason in doubt of the genus table's row its symbol reduces to, or, without
// a row, named by the line's display text, or else by its symbol.
func genusShown(symbol string, text Opt[string]) ExobiologyGenus {
	g := ExobiologyGenus{Symbol: symbol}
	if row, ok := gamedata.GenusBySymbol(symbol); ok {
		g.Key, g.Name, g.Unsure = Some(row.Key()), row.Name, row.Unsure
		return g
	}
	g.Name = textOr(text, symbol)
	return g
}

// sameGenus says whether two genera are the same: when their keys are, or,
// when neither has a key, their symbols.
func sameGenus(a, b ExobiologyGenus) bool {
	if a.Key.Given || b.Key.Given {
		return a.Key == b.Key
	}
	return a.Symbol == b.Symbol
}

// textOr returns a display text when it holds more than spaces, or else the
// symbol.
func textOr(text Opt[string], symbol string) string {
	if text.Given && !blank(text.Value) {
		return text.Value
	}
	return symbol
}

// addUnsold adds an analysed run not sold to the totals.
func (t *ExobiologyTotals) addUnsold(r ExobiologyRun) {
	t.Unsold++
	if !r.Value.Given {
		t.ValuesNotKnown++
		return
	}
	t.UnsoldValue = addHeld(t.UnsoldValue, r.Value.Value)
	if r.Unsure != "" {
		t.ValuesUnsure++
	}
}

// add adds the totals of another set of runs.
func (t *ExobiologyTotals) add(o ExobiologyTotals) {
	t.Unsold += o.Unsold
	t.UnsoldValue = addHeld(t.UnsoldValue, o.UnsoldValue)
	t.ValuesNotKnown += o.ValuesNotKnown
	t.ValuesUnsure += o.ValuesUnsure
}

// add adds runs that deaths took out, each worked out as an analysed run not
// sold is.
func (d *ExobiologyRemoved) add(runs []removedRun) {
	var t ExobiologyTotals
	for _, r := range runs {
		t.addUnsold(r.run.view())
		if r.died.After(d.LastDeathAt) {
			d.LastDeathAt = r.died
		}
	}
	d.Species += t.Unsold
	d.Value = addHeld(d.Value, t.UnsoldValue)
	d.ValuesNotKnown += t.ValuesNotKnown
	d.ValuesUnsure += t.ValuesUnsure
}
