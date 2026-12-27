package search

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Nick-Anderssohn/elite-mcp/internal/match"
)

// Source is a data source. An adapter implements it; Service is its only
// caller. A source returns *SourceUnavailableError when it cannot answer and
// *SourceContractError when it breaks an assumption.
type Source interface {
	// FindSystems returns systems whose names are like name, best first. The
	// lookup may be fuzzy: an exact match is not promised.
	FindSystems(ctx context.Context, name string) ([]System, error)
	// FindStationNames returns the names of stations like name, best first.
	// The lookup may be fuzzy and may give one name twice: an exact match is
	// not promised. It returns no names, and no error, when it finds none.
	FindStationNames(ctx context.Context, name string) ([]string, error)
	// FindFactionNames returns the names of minor factions like name, each
	// as the source spells it, in the source's order, which is not best
	// first. The lookup may be fuzzy and may cut its list short: an exact
	// match is not promised. It returns no names, and no error, when it
	// finds none.
	FindFactionNames(ctx context.Context, name string) ([]string, error)
	// FindBodies returns the bodies, planets, moons and stars alike, whose
	// names are like name, best first, each with its id. The lookup may be
	// fuzzy: an exact match is not promised. It returns none, and no error,
	// when it finds none.
	FindBodies(ctx context.Context, name string) ([]NamedBody, error)
	// Stations runs a normalised query whose ReferenceSystem is the canonical
	// name, whose open names are the source's own spellings, and whose station
	// names, when set, are names FindStationNames returned, read through
	// SearchedStationNames: a row named any of them answers. Its controlling
	// faction, when set, is read through SearchedFactionNames: a row controlled
	// by any of its spellings answers. A query with a market part, ships or
	// modules carries its freshness window. It returns the rows in the order of
	// the query's Sort, with Total and TotalIsCapped; Service fills in
	// Reference, Page, Limit, Market, RareGood, MaxAgeDays, NoSortValueFound and
	// CarrierScan. Sorted by any order but distance and price, the rows and
	// their SortValue are as those of Systems, and so is the error for an order
	// its own list lacks; an order that takes a name is by the entry of that
	// name, the source's own spelling, and one by quantity by the supply of the
	// query's commodity when buying and its demand when selling. Sorted by
	// distance or price, no row holds a SortValue, and rows of one price stand
	// in any order. A limit of Visits finds no station without the figure, and a
	// row of a query with such limits holds in Station.Visits each figure they
	// name that the source has for it. A source reads those figures, and the
	// field it sorts by, for such a query alone. A row
	// holds only the offers that answer the query: the market offer for its
	// commodity, an offer for each ship asked for, and the module offers that
	// match one of its filters. ModuleFilter.Matches is the rule. A row of a
	// query that asks for the whole market (StationQuery.WholeMarket) also holds
	// every entry of its market, each with its category, in the source's order;
	// a row of a query that reads them
	// (StationQuery.ReadsProhibitedCommodities), the whole-market query and one
	// with a ProhibitedCommodity, also holds the goods the source lists the
	// station as prohibiting, in its order, none empty. A row of any other query
	// holds neither. A row of a query with HomeRareGoods holds every rare good
	// that comes from the station, whatever RareGood asks of them, and one with
	// ships every offer for each, whatever its price. Every row holds the
	// station's government, allegiance, body and type as the source gives them,
	// the first two and the type as the domain's values, and a word for an
	// allegiance the domain does not know in UnknownAllegiance. A query's price
	// limits hold for the very offer its quantity, class or rating holds for.
	// Its body is asked for by the ids of NamedBodies, and AllegianceIndependent
	// (StationQuery.AsksForNoAllegiance) as no allegiance at all, never as a
	// word. Its governments are read as any of them; its types, with the two
	// switches, through StationQuery.IncludesStation; its prohibited commodity
	// is the source's own spelling; and a query with an UpdatedAfter carries its
	// window (StationQuery.UpdatedWindow), which never holds no whole second.
	// Every row also holds the source's word for who may dock at the station, as
	// the domain's value, empty for no word or one the domain does not know, and
	// never DockingUnknown (see Station.DockingAccess); Service never hands the
	// source a query with CarrierDockingAccesses. The page's Unmapped holds a
	// note for each filter of the government, the material trader and the
	// technology broker the source sent whose list, as the source already holds
	// it, has values its mapping lacks, in that order, and none for any other
	// list (see UnmappedNote).
	Stations(ctx context.Context, q StationQuery) (StationPage, error)
	// Bodies runs a normalised body query whose ReferenceSystem is the canonical
	// name, whose open names are the source's own spellings and whose body name,
	// when set, is read through SearchedBodyNames: a row named any of them
	// answers. A query with an UpdatedAfter carries its window
	// (BodyQuery.UpdatedWindow), as a station query does. It returns the rows in
	// the order of the query's Sort, with Total and TotalIsCapped; Service fills
	// in Reference, Page, Limit and NoSortValueFound. The rows and their
	// SortValue are as those of Systems, and so is the error for an order its own
	// list lacks. An order that takes a name is by the entry of that name, the
	// source's own spelling. Where a record has several rings, belts or entries
	// of one name, the value is the lowest of theirs when ascending and the
	// highest when descending, and one without the figure does not count. Rows of
	// one share may stand in any order of distance, and two whose shares round to
	// one either way (see verifySorted). A row holds every material, ring and
	// ring hotspot the source lists for the body, and every surface signal of a kind the domain
	// knows, with signal kinds and ring types as the domain's values. The page's
	// Unmapped holds a note for the filter of the system's Powerplay state when
	// the source sent it and its list, as the source already holds it, has
	// values its mapping lacks, and none for any other list (see UnmappedNote).
	Bodies(ctx context.Context, q BodyQuery) (BodyPage, error)
	// Systems runs a normalised system query whose ReferenceSystem is the
	// canonical name and whose faction states and Powers, the role's among
	// them, are the source's own spellings. Each faction it names, present or
	// in control, is read through SearchedFactionNames: a faction of the row
	// named any of its spellings answers. Its Powerplay filters are read
	// through SearchedControllingPowers, SearchedPowers and
	// SearchedPowerStates, which hold the rule of a role; a RolePower with no
	// PledgeRole filters nothing. Service never hands it an absent faction. A
	// query with an UpdatedAfter carries its window
	// (SystemQuery.UpdatedWindow), as a station query does. It returns the
	// rows in the order of the query's Sort, with Total and TotalIsCapped;
	// Service fills in Reference, Page, Limit, RolePower, NoSortValueFound and
	// each row's PledgeRole. Sorted by any order but distance, rows of one value
	// stand nearest first, rows the source has no value for stand last, and each
	// row holds what it was sorted by in SortValue, read from the very field the
	// source sorted by; sorted by distance, no row holds any. A source that may
	// skip an order it does not know without an error asks for none its own list
	// lacks, and returns a *SourceOrderMissingError instead. Its
	// conditions on one faction (SystemQuery.AsksOfOneFaction) are asked of one
	// and the same faction, one of SearchedConditionFactions when that names
	// any; SystemQuery.MatchesFaction is the rule. A limit of a control figure
	// finds no system without one (SystemInfo.HasControlFigures). A row holds
	// every faction, every Power and every entry of conflict progress the
	// source lists for the system, each faction with every state of its three
	// lists and its allegiance, with allegiances, security and Power state as
	// the domain's values, and the system's government and primary economy and
	// each faction's government both in the source's own words, known to the
	// domain or not, and as the domain's values. For a query that asks about a
	// station (SystemQuery.AsksAboutStation), whose name is read through
	// SearchedStationNames, and only then, a row also holds every station the
	// source embeds in the system's record, each with the services the domain
	// knows; SystemQuery.MatchesStation is the rule a station answers by. The
	// page's Unmapped holds a note for each filter of the allegiance, the
	// security, the Powerplay state, the government and the primary economy the
	// source sent whose list, as the source already holds it, has values its
	// mapping lacks, in that order, and none for any other list: the Powerplay
	// state's under PowerStates when the query names states, under PledgeRole
	// when the states are those of a role of reinforcement or undermining, and
	// none for acquisition (see UnmappedNote).
	Systems(ctx context.Context, q SystemQuery) (SystemPage, error)
	// Stars runs a normalised star query whose ReferenceSystem is the canonical
	// name, whose classes are the source's own spellings and whose star name and
	// UpdatedAfter are read as a body query's are. It returns stars only, in
	// the order of the query's Sort, with their SortValue, as Bodies does, and
	// with Total and TotalIsCapped; Service fills in Reference, Page, Limit and
	// NoSortValueFound. Each row's Kind is the domain's value for the source's
	// subtype, empty when the domain does not know it. The source answers for
	// every row being a star: the domain's Star has no type to check.
	Stars(ctx context.Context, q StarQuery) (StarPage, error)
	// Names returns every name in the source's list for v, in the source's
	// own spelling. The caller may change the slice.
	Names(ctx context.Context, v OpenVocabulary) ([]string, error)
	// StartRoute asks the source to plot a route, and returns the plot's id.
	// It sends the request once: it must never send it again by itself, since
	// a request without an answer may be one the source is plotting. An error
	// is a *RouteStartError that says which of its problems it is; Service
	// takes any other, and an id that is not a ValidPlotID, for StartLost.
	StartRoute(ctx context.Context, r RouteRequest) (id string, err error)
	// RoutePlot asks after the plot of id, which is a ValidPlotID, once, and
	// does not wait for it to end. It decides PlotNoRoute before it reads any
	// stop, and gives a finished route with every stop and its whole echo. An
	// id the source does not know is PlotNotKnown, and no error. When the
	// answer shows that the plot has ended and cannot be read beyond that, the
	// error is an *UnreadablePlotError, since such a plot holds no other back.
	RoutePlot(ctx context.Context, id string) (RoutePlot, error)
}

// Service runs searches through a Source. Every search takes the same steps,
// so no caller can skip one and no source has to remember them. It is safe for
// concurrent use, and keeps nothing between calls but which routes are being
// plotted.
type Service struct {
	src Source
	now func() time.Time // the clock a freshness window is cut from
	// writeOutModule writes out the abbreviations in a typed module name, or
	// is nil when the service was given none (see WithModuleAbbreviations).
	writeOutModule func(name string) (written string, changed bool)
	// wait is how a call waits before it asks after a plot again (see
	// WithWait), and plots the record of the plots that run.
	wait  func(ctx context.Context, d time.Duration) error
	plots routePlots
}

// Option sets something of a Service that NewService's two arguments do not.
type Option func(*Service)

// WithModuleAbbreviations gives the service write, a function that writes out
// the abbreviations in a typed module name and says whether it changed it. It
// ranks, and never resolves: a module's name the source's list does not hold
// as typed is refused, and the name its written-out form finds comes first
// among the closest names offered (see Service.refusal). No other
// vocabulary's names are written out. A nil write gives none.
func WithModuleAbbreviations(write func(name string) (written string, changed bool)) Option {
	return func(s *Service) { s.writeOutModule = write }
}

// WithWait gives the service the function a call waits by before it asks after
// a plot again: for d, or until ctx ends, whose error it then returns. A nil
// wait, and a service without this option, waits on the real clock.
func WithWait(wait func(ctx context.Context, d time.Duration) error) Option {
	return func(s *Service) {
		if wait != nil {
			s.wait = wait
		}
	}
}

// NewService returns a Service over src. A nil now means time.Now. opts are
// applied in order.
func NewService(src Source, now func() time.Time, opts ...Option) *Service {
	if now == nil {
		now = time.Now
	}
	s := &Service{src: src, now: now, wait: realWait}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Stations runs a station search: it normalises q, resolves the reference
// system to its canonical name, resolves every open name to the source's own
// spelling, then the station name to every spelling of it (see
// resolveStationName), then the body's name to every body of it (see
// resolveBody), then the controlling faction to every spelling of it
// (see resolveFactionName), sets the freshness window from the clock when q
// has a market part, HomeRareGoods, ships or modules, and the window of
// UpdatedAfter, from UpdatedAfter to now, when q has one, runs the search
// through the source, verifies the result, judges whether the source has a
// value to sort by for anything found, leaves out the fleet carriers of a
// docking access q does not ask for, trims each row's ship, module and rare
// goods offers and its visit figures (see trimOffers and trimVisits), and
// bounds the page's notes (see boundNotes). Rows reach the caller only when they
// pass verification; on any error the page is empty.
//
// The source is never asked for a docking access: it is handed the query
// without them (see withoutDockingAccesses), the very query a call without
// them makes, and once the whole page is verified every fleet carrier of
// another access is left out (see dropCarriers). Page and Limit keep their
// meaning, so a page can then hold fewer rows than Limit, or none, while the
// source's answer goes on; CarrierScan says how many rows the page looked at
// and left out, and Total is the source's count, before any was left out. The
// order is verified on the whole page too, and NoSortValueFound judged on it: a
// page can lose exactly the rows that had a value, as carriers sorted by their
// own name.
//
// A window of UpdatedAfter that holds no whole second, UpdatedAfter later
// than now among them, is never sent: the source is asked for no search, and
// the answer is an empty page, with its reference, page, limit, market part and
// age limit set, no row and a total of 0, and, when q has docking accesses, a
// CarrierScan of 0 and 0.
func (s *Service) Stations(ctx context.Context, q StationQuery) (StationPage, error) {
	n, err := q.Normalize()
	if err != nil {
		return StationPage{}, err
	}
	ref, err := s.resolveSystem(ctx, "ReferenceSystem", n.ReferenceSystem)
	if err != nil {
		return StationPage{}, err
	}
	n.ReferenceSystem = ref.Name

	if err := s.resolveOpenNames(ctx, &n); err != nil {
		return StationPage{}, err
	}
	// The spellings are the service's alone: a list a query brought with it
	// is never searched for.
	if n.StationSpellings, err = s.resolveStationName(ctx, n.StationName); err != nil {
		return StationPage{}, err
	}
	n.StationName = firstOf(n.StationSpellings)
	if n.BodyName, n.NamedBodies, err = s.resolveBody(ctx, n.BodyName); err != nil {
		return StationPage{}, err
	}
	// So are the faction's spellings, resolved after every name of a list.
	n.FactionSpellings = nil
	if n.ControllingFaction != "" {
		f := s.factionResolver(ref.Name)
		if n.ControllingFaction, err = f.resolve(ctx, n.ControllingFaction); err != nil {
			return StationPage{}, err
		}
		n.FactionSpellings = f.spellings
	}
	// The windows are the service's alone: one a query brought with it, from
	// an earlier search, is never reused. Both are cut from one reading of
	// the clock.
	now := s.now()
	n.window = TimeWindow{}
	if n.needsWindow() {
		n.window = freshnessWindow(now, n.MaxAgeDays)
	}
	var some bool
	if n.updated, some = updatedSince(n.UpdatedAfter, now); !some {
		empty := n.headed(StationPage{}, ref)
		empty.Stations, empty.CarrierScan = n.dropCarriers(nil)
		return empty, nil
	}
	// So is the whole market: a page of rows never carries whole markets,
	// whatever query a caller brought.
	n.wholeMarket = false

	sent := n.withoutDockingAccesses()
	p, err := s.src.Stations(ctx, sent)
	if err != nil {
		return StationPage{}, err
	}
	p = n.headed(p, ref)
	if err := VerifyStations(sent, p); err != nil {
		return StationPage{}, err
	}
	// Judged from the source's whole page, before any carrier is left out.
	p.NoSortValueFound = n.Sort.By != SortDistance && n.Sort.By != SortPrice &&
		noSortValueFound(n.Page, p.Stations, Station.sortValue)
	// Carriers are left out, rows trimmed, and notes bounded, only after every
	// row passed verification.
	p.Stations, p.CarrierScan = n.dropCarriers(p.Stations)
	p.Stations = sent.trimVisits(sent.trimOffers(p.Stations))
	p.Unmapped = boundNotes(p.Unmapped)
	return p, nil
}

// headed returns p with what a page says of the search q that gave it: the
// reference system, the page and its size, and, as the search ran them, the
// market part, the rare good and the age limit. It is the one place they are
// filled in, for a page with rows and for one no search was made for.
func (q StationQuery) headed(p StationPage, ref System) StationPage {
	p.Reference, p.Page, p.Limit = ref, q.Page, q.Limit
	p.Market, p.RareGood = marketOf(q), rareGoodOf(q)
	p.MaxAgeDays = 0
	if q.needsWindow() {
		p.MaxAgeDays = q.MaxAgeDays
	}
	return p
}

// withoutDockingAccesses returns q as it is handed to the source: with no
// docking access, the very query a call that names none hands on. A source's
// filter on the access would leave out every station that is no fleet carrier
// and every carrier it has no word for, so none is ever asked of it (see
// dropCarriers).
func (q StationQuery) withoutDockingAccesses() StationQuery {
	q.CarrierDockingAccesses = nil
	return q
}

// dropCarriers returns rows without the fleet carriers whose docking access
// (Station.DockingAccess) q does not ask for, the others in their order, and
// how many rows it looked at and left out. For a query with no docking access
// it returns rows as they are, and no counts. rows have passed verification,
// and are not changed.
func (q StationQuery) dropCarriers(rows []Station) ([]Station, *AbsentScan) {
	if len(q.CarrierDockingAccesses) == 0 {
		return rows, nil
	}
	var kept []Station
	for _, row := range rows {
		if row.Class != ClassFleetCarrier || slices.Contains(q.CarrierDockingAccesses, row.DockingAccess()) {
			kept = append(kept, row)
		}
	}
	return kept, &AbsentScan{Scanned: len(rows), Dropped: len(rows) - len(kept)}
}

// marketOf returns a copy of q's market part, nil for none: the market part
// of q's page.
func marketOf(q StationQuery) *MarketFilter {
	if q.Market == nil {
		return nil
	}
	m := *q.Market
	m.MaxPrice, m.MinPrice = copyOf(m.MaxPrice), copyOf(m.MinPrice)
	return &m
}

// rareGoodOf returns a copy of q's RareGood, nil for none: the one of q's
// page.
func rareGoodOf(q StationQuery) *RareGoodFilter {
	if q.RareGood == nil {
		return nil
	}
	f := *q.RareGood
	f.MaxPrice = copyOf(f.MaxPrice)
	return &f
}

// copyOf returns a pointer to a copy of what p points to, nil for nil.
func copyOf[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

// updatedSince returns the window of a query's UpdatedAfter, after, at now:
// from after to now, both in UTC; the zero window for the zero time, which
// asks for any record. some is false when the window holds no whole second,
// an after later than now among them: no record can lie in it, and the range
// sent would be inverted, so the caller answers with an empty page and makes
// no search. It is the one place the window is cut, for every kind of search.
func updatedSince(after, now time.Time) (w TimeWindow, some bool) {
	if after.IsZero() {
		return TimeWindow{}, true
	}
	w = TimeWindow{From: after.UTC(), To: now.UTC()}
	if !holdsAWholeSecond(w) {
		return TimeWindow{}, false
	}
	return w, true
}

// boundNotes returns a copy of notes with each note cut to stay small: at
// most MaxUnmappedValues of its values, none with more than
// MaxUnmappedValueChars characters, the first in the source's order, the
// others counted in Omitted with those the source left out. The notes keep
// their order, and a note none of whose values is kept stays, counting them
// all. It returns nil for no notes; the source's are not changed.
func boundNotes(notes []UnmappedNote) []UnmappedNote {
	if len(notes) == 0 {
		return nil
	}
	out := make([]UnmappedNote, len(notes))
	for i, note := range notes {
		var kept []string
		for _, v := range note.Values {
			if len(kept) < MaxUnmappedValues && utf8.RuneCountInString(v) <= MaxUnmappedValueChars {
				kept = append(kept, v)
			}
		}
		out[i] = UnmappedNote{
			Field:   note.Field,
			List:    note.List,
			Values:  kept,
			Omitted: note.Omitted + len(note.Values) - len(kept),
		}
	}
	return out
}

// Bodies runs a body search: it normalises q, resolves the reference system to
// its canonical name, resolves every open name to the source's own spelling,
// then the body's name to every body of it (see resolveBody), sets the window
// of UpdatedAfter from the clock, runs the search through the source, verifies
// the result, judges whether the source has a value to sort by for anything
// found, trims each row's materials and rings to what q asked about (see
// trimBodies), and bounds the page's notes (see boundNotes). Rows reach the
// caller only when they pass verification; on any error the page is empty. A
// window that holds no whole second makes no search, as in Stations, and gives
// an empty page.
func (s *Service) Bodies(ctx context.Context, q BodyQuery) (BodyPage, error) {
	n, err := q.Normalize()
	if err != nil {
		return BodyPage{}, err
	}
	ref, err := s.resolveSystem(ctx, "ReferenceSystem", n.ReferenceSystem)
	if err != nil {
		return BodyPage{}, err
	}
	n.ReferenceSystem = ref.Name

	if err := s.resolveBodyNames(ctx, &n); err != nil {
		return BodyPage{}, err
	}
	if n.BodyName, n.NamedBodies, err = s.resolveBody(ctx, n.BodyName); err != nil {
		return BodyPage{}, err
	}
	var some bool
	if n.updated, some = updatedSince(n.UpdatedAfter, s.now()); !some {
		return BodyPage{Reference: ref, Page: n.Page, Limit: n.Limit}, nil
	}

	p, err := s.src.Bodies(ctx, n)
	if err != nil {
		return BodyPage{}, err
	}
	p.Reference, p.Page, p.Limit = ref, n.Page, n.Limit
	if err := VerifyBodies(n, p); err != nil {
		return BodyPage{}, err
	}
	p.NoSortValueFound = n.Sort.By != BodyOrderDistance && noSortValueFound(n.Page, p.Bodies, Body.sortValue)
	// Rows are trimmed, and notes bounded, only after the whole of every row
	// passed verification.
	p.Bodies = n.trimBodies(p.Bodies)
	p.Unmapped = boundNotes(p.Unmapped)
	return p, nil
}

// Systems runs a system search: it normalises q, resolves the reference system
// to its canonical name, resolves every faction state and Power, the role's
// among them, to the source's own spelling, then its station's name to every
// spelling of it (see resolveStationName), then every named faction, present,
// in control and absent, to every spelling of it (see resolveFactionName),
// sets the window of UpdatedAfter from the clock, runs the search through the
// source, verifies the result, a row of a role search against its role among
// the rest, marks each row with its role for the query's RolePower and gives
// the page that Power, and trims each row's factions, Powers and conflict
// progress, and its stations to the one nearest the arrival star that answers
// all the query asks of a station (see trimSystems), and bounds the page's
// notes (see boundNotes). Rows reach the caller only when they pass
// verification; on any error the page is empty.
//
// The source is never asked for an absent faction: it is handed the query
// without them (see withoutAbsent), the one search a call makes is the one
// it would make without them, and once the whole page is verified every row
// that lists an absent faction is left out (see dropAbsent). Page and Limit
// keep their meaning, so a page can then hold fewer rows than Limit, or
// none, while Spansh's answer goes on; Absent says how many rows the page
// looked at and left out, and Total is the source's count, before any was
// left out. The order is verified on the whole page too, and whether the source
// has a value to sort by for anything found is judged on it (see
// SystemPage.NoSortValueFound); what is then kept is in order still.
//
// A window of UpdatedAfter that holds no whole second makes no search, as in
// Stations: the page is empty and still gives RolePower, and Absent, 0 and 0,
// for a query with absent factions.
func (s *Service) Systems(ctx context.Context, q SystemQuery) (SystemPage, error) {
	n, err := q.Normalize()
	if err != nil {
		return SystemPage{}, err
	}
	ref, err := s.resolveSystem(ctx, "ReferenceSystem", n.ReferenceSystem)
	if err != nil {
		return SystemPage{}, err
	}
	n.ReferenceSystem = ref.Name

	if err := s.resolveSystemNames(ctx, &n); err != nil {
		return SystemPage{}, err
	}
	if n.StationSpellings, err = s.resolveStationName(ctx, n.StationName); err != nil {
		return SystemPage{}, err
	}
	n.StationName = firstOf(n.StationSpellings)
	if err := s.resolveSystemFactions(ctx, &n); err != nil {
		return SystemPage{}, err
	}

	var some bool
	if n.updated, some = updatedSince(n.UpdatedAfter, s.now()); !some {
		empty := SystemPage{Reference: ref, Page: n.Page, Limit: n.Limit, RolePower: n.RolePower}
		if len(n.FactionsAbsent) > 0 {
			empty.Absent = &AbsentScan{}
		}
		return empty, nil
	}

	sent := n.withoutAbsent()
	p, err := s.src.Systems(ctx, sent)
	if err != nil {
		return SystemPage{}, err
	}
	p.Reference, p.Page, p.Limit = ref, n.Page, n.Limit
	p.Absent = nil
	p.RolePower = n.RolePower
	if err := VerifySystems(sent, p); err != nil {
		return SystemPage{}, err
	}
	// Judged from the source's whole page: with the rows an absent faction
	// leaves out gone, a first page could look as if nothing had a value.
	p.NoSortValueFound = n.Sort.By != SystemOrderDistance && noSortValueFound(n.Page, p.Systems, SystemInfo.sortValue)
	// Rows are left out, and trimmed, only after the whole of every row
	// passed verification.
	if len(n.FactionsAbsent) > 0 {
		scan := AbsentScan{Scanned: len(p.Systems)}
		p.Systems, scan.Dropped = n.dropAbsent(p.Systems)
		p.Absent = &scan
	}
	p.Systems = sent.trimSystems(p.Systems)
	p.Unmapped = boundNotes(p.Unmapped)
	return p, nil
}

// Stars runs a star search: it normalises q, resolves the reference system to
// its canonical name, resolves each spectral class, then each luminosity class
// and then the name of the order to the source's own spelling, then the star's
// name to every body of it (see resolveBody), sets the window of UpdatedAfter
// from the clock, runs the search through the source, verifies the result and
// judges whether the source has a value to sort by for anything found. A star row has no
// list to trim. Rows reach the caller only when they pass verification; on
// any error the page is empty. A window that holds no whole second makes no
// search, as in Stations, and gives an empty page.
func (s *Service) Stars(ctx context.Context, q StarQuery) (StarPage, error) {
	n, err := q.Normalize()
	if err != nil {
		return StarPage{}, err
	}
	ref, err := s.resolveSystem(ctx, "ReferenceSystem", n.ReferenceSystem)
	if err != nil {
		return StarPage{}, err
	}
	n.ReferenceSystem = ref.Name

	if err := s.resolveClasses(ctx, &n); err != nil {
		return StarPage{}, err
	}
	if n.StarName, n.NamedBodies, err = s.resolveBody(ctx, n.StarName); err != nil {
		return StarPage{}, err
	}
	var some bool
	if n.updated, some = updatedSince(n.UpdatedAfter, s.now()); !some {
		return StarPage{Reference: ref, Page: n.Page, Limit: n.Limit}, nil
	}

	p, err := s.src.Stars(ctx, n)
	if err != nil {
		return StarPage{}, err
	}
	p.Reference, p.Page, p.Limit = ref, n.Page, n.Limit
	if err := VerifyStars(n, p); err != nil {
		return StarPage{}, err
	}
	p.NoSortValueFound = n.Sort.By != StarOrderDistance && noSortValueFound(n.Page, p.Stars, Star.sortValue)
	return p, nil
}

// Distance works out how far apart two systems are: it normalises q, resolves
// From, then To, each as a search resolves its reference system, and returns
// both systems, the straight-line distance between them and, when q gives a
// jump range, the least number of jumps (see MinJumps). An invalid query makes
// no lookup. The same system named twice is not an error: the distance and
// the jump count are 0. An unknown name's *UnknownSystemError names the field
// From or To.
func (s *Service) Distance(ctx context.Context, q DistanceQuery) (SystemDistance, error) {
	n, err := q.Normalize()
	if err != nil {
		return SystemDistance{}, err
	}
	from, err := s.resolveSystem(ctx, "From", n.From)
	if err != nil {
		return SystemDistance{}, err
	}
	to, err := s.resolveSystem(ctx, "To", n.To)
	if err != nil {
		return SystemDistance{}, err
	}
	ly := from.DistanceTo(to)
	return SystemDistance{
		From: from, To: to, LY: ly,
		JumpRangeLY: n.JumpRangeLY,
		MinJumps:    MinJumps(ly, n.JumpRangeLY),
	}, nil
}

// SystemFactions lists every minor faction of the system named name: it
// resolves name as a search resolves its reference system, with the field
// name System, runs the system search kept inside that system with a page of
// one row, verifies it, and requires exactly one row; any other count is a
// *SourceContractError. It returns the system, its controlling faction, every
// faction the row lists, by influence, the highest first and the source's
// order between equals, each with every state of its three lists, and the
// record's updated_at. Nothing is cut. A blank name is ProblemMissing for
// System, and makes no lookup.
func (s *Service) SystemFactions(ctx context.Context, name string) (SystemFactions, error) {
	given := strings.TrimSpace(name)
	if given == "" {
		return SystemFactions{}, invalid("System", ProblemMissing, name)
	}
	sys, err := s.resolveSystem(ctx, "System", given)
	if err != nil {
		return SystemFactions{}, err
	}
	// It names no order, so this one row is asked for nearest first.
	q, err := SystemQuery{ReferenceSystem: sys.Name, ReferenceSystemOnly: true, Limit: 1}.Normalize()
	if err != nil {
		return SystemFactions{}, err
	}
	p, err := s.src.Systems(ctx, q)
	if err != nil {
		return SystemFactions{}, err
	}
	p.Reference, p.Page, p.Limit = sys, q.Page, q.Limit
	if err := VerifySystems(q, p); err != nil {
		return SystemFactions{}, err
	}
	if len(p.Systems) != 1 {
		return SystemFactions{}, breach("%d rows for the system %q itself, want exactly one", len(p.Systems), sys.Name)
	}
	row := p.Systems[0]
	var factions []FactionPresence
	for _, f := range row.Factions {
		f.ActiveStates = slices.Clone(f.ActiveStates)
		f.PendingStates = slices.Clone(f.PendingStates)
		f.RecoveringStates = slices.Clone(f.RecoveringStates)
		factions = append(factions, f)
	}
	slices.SortStableFunc(factions, func(a, b FactionPresence) int { return cmp.Compare(b.Influence, a.Influence) })
	return SystemFactions{
		System:             sys,
		ControllingFaction: row.ControllingFaction,
		Factions:           factions,
		UpdatedAt:          row.UpdatedAt,
	}, nil
}

// resolveSystemNames replaces every open name in n, a normalised system
// query, with the source's own spelling: each faction state, then each
// controlling Power, then each Power of the system's list, then the role's
// Power, fetching each list only when n uses it, and the Power list once for
// all three. Two names of one list that resolve to one are then asked for
// once. Every unknown name of them all is one *UnknownNamesError (see
// nameResolver).
func (s *Service) resolveSystemNames(ctx context.Context, n *SystemQuery) error {
	r := s.nameResolver()
	var err error
	if n.FactionStates, err = r.distinct(ctx, VocabFactionState, n.FactionStates); err != nil {
		return r.stop(err)
	}
	if n.ControllingPowers, err = r.distinct(ctx, VocabPower, n.ControllingPowers); err != nil {
		return r.stop(err)
	}
	if n.Powers, err = r.distinct(ctx, VocabPower, n.Powers); err != nil {
		return r.stop(err)
	}
	if n.RolePower != "" {
		names, err := r.names(ctx, VocabPower, []string{n.RolePower})
		if err != nil {
			return r.stop(err)
		}
		n.RolePower = names[0]
	}
	return r.err()
}

// trimSystems returns rows with each row cut to stay small: the factions
// keptFactions chooses, the Powers keptPowers chooses, the entries of
// conflict progress keptConflictProgress chooses, and, in place of its
// stations, the matching station and the count matchingStation gives. Before
// any is cut, each row is marked with its role for q's RolePower, worked out
// by SystemInfo.RoleFor from the row as the source returned it, and with none
// when q has no RolePower. rows have passed verification. The rows are
// copied; the source's are not changed.
func (q SystemQuery) trimSystems(rows []SystemInfo) []SystemInfo {
	out := slices.Clone(rows)
	asked := q.askedPowers()
	for i := range out {
		out[i].PledgeRole = out[i].RoleFor(q.RolePower)
		out[i].Factions, out[i].FactionsOmitted = q.keptFactions(out[i])
		out[i].Powers, out[i].PowersOmitted = keptPowers(out[i].Powers, out[i].ControllingPower, asked)
		out[i].ConflictProgress, out[i].ConflictProgressOmitted = keptConflictProgress(out[i].ConflictProgress, asked)
		out[i].MatchingStation, out[i].MatchingStations = q.matchingStation(out[i].Stations)
		out[i].Stations = nil
	}
	return out
}

// matchingStation returns, of stations, the one nearest the arrival star of
// those that answer all q asks of a station (see MatchesStation), the first in
// stations' order among equals, as a copy, and how many do. It returns nil and
// 0 when q asks about no station.
func (q SystemQuery) matchingStation(stations []SystemStation) (*SystemStation, int) {
	var nearest *SystemStation
	count := 0
	for _, st := range stations {
		if !q.MatchesStation(st) {
			continue
		}
		count++
		if nearest == nil || st.ArrivalLS < nearest.ArrivalLS {
			kept := st
			kept.Services = slices.Clone(st.Services)
			nearest = &kept
		}
	}
	return nearest, count
}

// askedPowers returns the Powers q asks about by name, in the source's
// spelling once q is resolved: those of Powers, then the role's Power. A row
// keeps their Powers and their entries of conflict progress before any other
// (see keptPowers and keptConflictProgress). It is the one place the list is
// written.
func (q SystemQuery) askedPowers() []string {
	if q.RolePower == "" || slices.Contains(q.Powers, q.RolePower) {
		return q.Powers
	}
	return append(slices.Clone(q.Powers), q.RolePower)
}

// keptFactions returns at most MaxFactions of row's factions that q asks
// about, and how many it left out. When q names factions, present or in
// control, those are the ones, and no other is kept or counted, though others
// may meet q's conditions; the limit on the factions a query names is
// MaxFactions too, so none is left out. When it names none, they are those
// that meet the conditions (see MatchesFaction). Kept first is one that meets
// the conditions, then one whose main state q asked for, over one matched only
// through an active state, then by influence, largest first; so a row kept for
// a condition shows a faction that meets it. The kept factions stay in the
// source's order, and each keeps at most MaxActiveStates active states (see
// keptActiveStates). It returns nil when q asks about no faction.
func (q SystemQuery) keptFactions(row SystemInfo) ([]FactionPresence, int) {
	if !q.AsksAboutFactions() {
		return nil, 0
	}
	matches := func(f FactionPresence) bool { return q.MatchesFaction(row, f) }
	asked, named := matches, len(q.FactionsPresent) > 0 || q.ControllingFaction != ""
	if named {
		asked = func(f FactionPresence) bool { return q.namesFaction(row, f) }
	}
	mainAsked := func(f FactionPresence) bool { return slices.Contains(q.FactionStates, f.State) }
	kept, omitted := keepBest(slices.DeleteFunc(slices.Clone(row.Factions), func(f FactionPresence) bool { return !asked(f) }),
		MaxFactions, func(a, b FactionPresence) int {
			return cmp.Or(preferring(matches)(a, b), preferring(mainAsked)(a, b), cmp.Compare(b.Influence, a.Influence))
		})
	if named {
		omitted = 0
	}
	for i := range kept {
		kept[i].ActiveStates = q.keptActiveStates(kept[i].ActiveStates)
	}
	return kept, omitted
}

// namesFaction reports whether q names f, a faction of row: f's name is a
// spelling of a faction q asks to be present (see SearchedFactionNames), or q
// asks for a controlling faction and f is row's (see SystemInfo.ControlledBy).
func (q SystemQuery) namesFaction(row SystemInfo, f FactionPresence) bool {
	if q.ControllingFaction != "" && row.ControlledBy(f) {
		return true
	}
	return slices.ContainsFunc(q.FactionsPresent, func(name string) bool {
		return slices.Contains(q.SearchedFactionNames(name), f.Name)
	})
}

// keptActiveStates returns at most MaxActiveStates of states, in their
// order, in a new slice: the ones q asked for first, then the rest. It
// returns nil for no states.
func (q SystemQuery) keptActiveStates(states []string) []string {
	kept, _ := keepBest(states, MaxActiveStates, preferring(func(s string) bool {
		return slices.Contains(q.FactionStates, s)
	}))
	return kept
}

// keptPowers returns at most MaxPowers of powers, none with a name longer
// than MaxPowerNameChars, in their order, in a new slice, and how many it left
// out, a name too long among them. Kept first is the controlling Power when
// powers lists it, then the Powers of asked, then the rest. It returns nil for
// no Powers.
func keptPowers(powers []string, controlling string, asked []string) ([]string, int) {
	fits := slices.DeleteFunc(slices.Clone(powers), func(p string) bool { return !powerNameFits(p) })
	kept, _ := keepBest(fits, MaxPowers, func(a, b string) int {
		return cmp.Or(
			preferring(func(p string) bool { return p != "" && p == controlling })(a, b),
			preferring(func(p string) bool { return slices.Contains(asked, p) })(a, b),
		)
	})
	return kept, len(powers) - len(kept)
}

// keptConflictProgress returns at most MaxConflictPowers of entries, none
// with a Power's name longer than MaxPowerNameChars, in a new slice, and how
// many it left out, a name too long among them. Kept first are the entries of
// the Powers of asked, then those of the highest progress; the kept entries
// are ordered highest first, ties in the order of entries. It returns nil for
// no entries.
func keptConflictProgress(entries []PowerProgress, asked []string) ([]PowerProgress, int) {
	fits := slices.DeleteFunc(slices.Clone(entries), func(e PowerProgress) bool { return !powerNameFits(e.Power) })
	highest := func(a, b PowerProgress) int { return cmp.Compare(b.Progress, a.Progress) }
	kept, _ := keepBest(fits, MaxConflictPowers, func(a, b PowerProgress) int {
		return cmp.Or(preferring(func(e PowerProgress) bool { return slices.Contains(asked, e.Power) })(a, b), highest(a, b))
	})
	slices.SortStableFunc(kept, highest)
	return kept, len(entries) - len(kept)
}

// powerNameFits reports whether name, a Power's name as the source writes
// it, has at most MaxPowerNameChars characters.
func powerNameFits(name string) bool {
	return utf8.RuneCountInString(name) <= MaxPowerNameChars
}

// keepBest returns the n best of items by better, which orders the best
// first, in the order of items, in a new slice, and how many it left out.
// Items better does not tell apart are taken in the order of items. It
// returns nil when it keeps none.
func keepBest[T any](items []T, n int, better func(a, b T) int) ([]T, int) {
	ranked := make([]int, len(items))
	for i := range ranked {
		ranked[i] = i
	}
	slices.SortStableFunc(ranked, func(a, b int) int { return better(items[a], items[b]) })
	keep := make([]bool, len(items))
	for _, i := range ranked[:min(n, len(ranked))] {
		keep[i] = true
	}
	var kept []T
	for i, item := range items {
		if keep[i] {
			kept = append(kept, item)
		}
	}
	return kept, len(items) - len(kept)
}

// preferring returns an order that puts the items preferred holds for first
// and tells the rest apart no further.
func preferring[T any](preferred func(T) bool) func(a, b T) int {
	return func(a, b T) int {
		switch pa, pb := preferred(a), preferred(b); {
		case pa && !pb:
			return -1
		case pb && !pa:
			return 1
		}
		return 0
	}
}

// resolveBodyNames replaces every open name in n, a normalised body query,
// with the source's own spelling: each material, each hotspot mineral, each
// subtype, each volcanism, each atmosphere, each controlling Power of the body's
// system and, after them all, the name of the order (SortOrder.Name), in that
// order, fetching each list only when n uses it. Normalize gave n its own slices,
// so writing into them changes nothing of the caller's. Two names that resolve to
// one are then asked for once, keeping the larger minimum. Every unknown name of
// the call is one *UnknownNamesError (see nameResolver); n is then never searched
// with.
func (s *Service) resolveBodyNames(ctx context.Context, n *BodyQuery) error {
	r := s.nameResolver()
	if len(n.Materials) > 0 {
		given := make([]string, len(n.Materials))
		for i, m := range n.Materials {
			given[i] = m.Name
		}
		names, err := r.names(ctx, VocabMaterial, given)
		if err != nil {
			return r.stop(err)
		}
		for i := range n.Materials {
			n.Materials[i].Name = names[i]
		}
		n.Materials = mergeMaterials(n.Materials)
	}
	if len(n.Hotspots) > 0 {
		given := make([]string, len(n.Hotspots))
		for i, h := range n.Hotspots {
			given[i] = h.Mineral
		}
		names, err := r.names(ctx, VocabRingHotspot, given)
		if err != nil {
			return r.stop(err)
		}
		for i := range n.Hotspots {
			n.Hotspots[i].Mineral = names[i]
		}
		n.Hotspots = mergeHotspots(n.Hotspots)
	}
	var err error
	if n.Subtypes, err = r.distinct(ctx, VocabBodySubtype, n.Subtypes); err != nil {
		return r.stop(err)
	}
	if n.Volcanism, err = r.distinct(ctx, VocabVolcanism, n.Volcanism); err != nil {
		return r.stop(err)
	}
	if n.Atmospheres, err = r.distinct(ctx, VocabAtmosphere, n.Atmospheres); err != nil {
		return r.stop(err)
	}
	if n.SystemControllingPowers, err = r.distinct(ctx, VocabPower, n.SystemControllingPowers); err != nil {
		return r.stop(err)
	}
	if err := resolveSortName(ctx, r, &n.Sort, BodyOrder.NameVocabulary); err != nil {
		return r.stop(err)
	}
	return r.err()
}

// resolveClasses replaces every open name in n, a normalised star query, with
// the source's own spelling: each spectral class, then each luminosity class,
// then the name of the order (SortOrder.Name), fetching each list only when n
// uses it. Two classes that resolve to one are then asked for once. Every
// unknown name of the call is one *UnknownNamesError (see nameResolver).
func (s *Service) resolveClasses(ctx context.Context, n *StarQuery) error {
	r := s.nameResolver()
	var err error
	if n.SpectralClasses, err = r.distinct(ctx, VocabSpectralClass, n.SpectralClasses); err != nil {
		return r.stop(err)
	}
	if n.LuminosityClasses, err = r.distinct(ctx, VocabLuminosityClass, n.LuminosityClasses); err != nil {
		return r.stop(err)
	}
	if err := resolveSortName(ctx, r, &n.Sort, StarOrder.NameVocabulary); err != nil {
		return r.stop(err)
	}
	return r.err()
}

// trimBodies returns rows with each row cut to what q asked about: its
// shares of the materials q asked for, and the rings keptRings chooses. rows
// have passed verification. The rows are copied; the source's are not
// changed.
func (q BodyQuery) trimBodies(rows []Body) []Body {
	out := slices.Clone(rows)
	for i := range out {
		out[i].Materials = q.keptMaterials(out[i].Materials)
		out[i].Rings, out[i].RingsOmitted = q.keptRings(out[i].Rings)
	}
	return out
}

// keptMaterials returns the shares of the materials q asked for, each once,
// in the order of shares, in a new slice; nil when q asked for none.
func (q BodyQuery) keptMaterials(shares []MaterialShare) []MaterialShare {
	var kept []MaterialShare
	for _, m := range shares {
		asked := slices.ContainsFunc(q.Materials, func(f MaterialFilter) bool { return f.Name == m.Name })
		listed := slices.ContainsFunc(kept, func(k MaterialShare) bool { return k.Name == m.Name })
		if asked && !listed {
			kept = append(kept, m)
		}
	}
	return kept
}

// keptRings returns at most MaxRings of rings, and how many answering rings
// it left out. Only rings that answer q are kept: a ring of a type q asked
// for, or one with a hotspot of a mineral q asked for. Each kept ring holds
// only the hotspots of the minerals q asked for; when q asked for ring types
// and no mineral, it holds its most numerous ones (see mostHotspots), and which
// rings answer is decided by the type alone. Kept first is, for each
// hotspot filter in q's order, the ring with the most hotspots of its
// mineral; then, when no ring kept so far is of a type q asked for, the
// first that is; then the rest in the source's order. The kept rings stay in
// the source's order. It returns nil when q asked about neither ring types
// nor hotspots.
func (q BodyQuery) keptRings(rings []Ring) ([]Ring, int) {
	if len(q.RingTypes) == 0 && len(q.Hotspots) == 0 {
		return nil, 0
	}
	var answering []Ring
	for _, r := range rings {
		c := Ring{Name: r.Name, Type: r.Type, Hotspots: q.askedHotspots(r.Hotspots)}
		// Asked before the hotspots of a search by type alone are filled in:
		// they name no mineral that was asked for.
		if !slices.Contains(q.RingTypes, r.Type) && len(c.Hotspots) == 0 {
			continue
		}
		if len(q.Hotspots) == 0 {
			c.Hotspots, c.HotspotsOmitted = mostHotspots(r.Hotspots)
		}
		answering = append(answering, c)
	}

	keep := make([]bool, len(answering))
	kept := 0
	take := func(i int) {
		if i >= 0 && !keep[i] && kept < MaxRings {
			keep[i] = true
			kept++
		}
	}
	for _, h := range q.Hotspots {
		best, most := -1, 0
		for i, r := range answering {
			if c := r.hotspots(h.Mineral); c > most {
				best, most = i, c
			}
		}
		take(best)
	}
	ofAskedType := func(r Ring) bool { return slices.Contains(q.RingTypes, r.Type) }
	if len(q.RingTypes) > 0 && !slices.ContainsFunc(keptOf(answering, keep), ofAskedType) {
		take(slices.IndexFunc(answering, ofAskedType))
	}
	for i := range answering {
		take(i)
	}
	return keptOf(answering, keep), len(answering) - kept
}

// keptOf returns the rings whose keep flag is set, in order; nil for none.
func keptOf(rings []Ring, keep []bool) []Ring {
	var out []Ring
	for i, r := range rings {
		if keep[i] {
			out = append(out, r)
		}
	}
	return out
}

// askedHotspots returns the hotspots of the minerals q asked for, in the
// order of hotspots, in a new slice; nil for none.
func (q BodyQuery) askedHotspots(hotspots []HotspotCount) []HotspotCount {
	var out []HotspotCount
	for _, h := range hotspots {
		if slices.ContainsFunc(q.Hotspots, func(f HotspotFilter) bool { return f.Mineral == h.Mineral }) {
			out = append(out, h)
		}
	}
	return out
}

// mostHotspots returns the MaxRingHotspots most numerous of hotspots, the most
// numerous first and those of one count in the order of hotspots, in a new
// slice, nil for none, and how many more minerals hotspots holds. A mineral
// listed twice counts once, by its larger count, as Ring.hotspots reads it.
func mostHotspots(hotspots []HotspotCount) ([]HotspotCount, int) {
	ranked := slices.Clone(hotspots)
	slices.SortStableFunc(ranked, func(a, b HotspotCount) int { return cmp.Compare(b.Count, a.Count) })
	var kinds []HotspotCount
	for _, h := range ranked {
		if !slices.ContainsFunc(kinds, func(k HotspotCount) bool { return k.Mineral == h.Mineral }) {
			kinds = append(kinds, h)
		}
	}
	kept := min(len(kinds), MaxRingHotspots)
	return slices.Clip(kinds[:kept]), len(kinds) - kept
}

// resolveOpenNames replaces every open name in n, a normalised query, with the
// source's own spelling: the commodity, or the rare good, each ship and each
// module name, then the prohibited commodity, and then the name of the order
// (SortOrder.Name), in that order. Normalize
// gave n its own copies of the market part, the rare good, the ships and the
// module filters, so writing into them changes nothing of the caller's. Two
// names that resolve to one are then asked for once. Every unknown name of the
// five lists is one *UnknownNamesError (see nameResolver); n is then never
// searched with.
func (s *Service) resolveOpenNames(ctx context.Context, n *StationQuery) error {
	r := s.nameResolver()
	if n.Market != nil {
		names, err := r.names(ctx, VocabCommodity, []string{n.Market.Commodity})
		if err != nil {
			return r.stop(err)
		}
		n.Market.Commodity = names[0]
	}
	if n.RareGood != nil && n.RareGood.Commodity != "" {
		names, err := r.names(ctx, VocabCommodity, []string{n.RareGood.Commodity})
		if err != nil {
			return r.stop(err)
		}
		n.RareGood.Commodity = names[0]
	}
	var err error
	if n.Ships, err = r.distinct(ctx, VocabShip, n.Ships); err != nil {
		return r.stop(err)
	}
	if len(n.Modules) > 0 {
		given := make([]string, len(n.Modules))
		for i, m := range n.Modules {
			given[i] = m.Name
		}
		names, err := r.names(ctx, VocabModule, given)
		if err != nil {
			return r.stop(err)
		}
		modules := n.Modules
		n.Modules = nil
		for i, m := range modules {
			m.Name = names[i]
			if !slices.ContainsFunc(n.Modules, m.same) {
				n.Modules = append(n.Modules, m)
			}
		}
	}
	if n.ProhibitedCommodity != "" {
		names, err := r.names(ctx, VocabProhibitedCommodity, []string{n.ProhibitedCommodity})
		if err != nil {
			return r.stop(err)
		}
		n.ProhibitedCommodity = names[0]
	}
	if err := resolveSortName(ctx, r, &n.Sort, StationSort.NameVocabulary); err != nil {
		return r.stop(err)
	}
	return r.err()
}

// trimOffers returns rows with each row's offers cut to what the query asked
// for: one offer for each ship, in the query's order, at most MaxModuleOffers
// module offers, and at most MaxRareGoods of the rare goods that answer the
// query. The module offers kept are, first, the best offer for each filter in
// the query's order, then the best of the rest; ModulesOmitted counts the ones
// left out. Best is the highest class, then the best rating, then the lowest
// known price. The rare goods kept are the first in the source's order;
// RareGoodsOmitted counts the ones left out. rows have passed verification, so
// every ship has an offer and every offer answers a filter. The rows are
// copied; the source's are not changed.
func (q StationQuery) trimOffers(rows []Station) []Station {
	if len(q.Ships) == 0 && len(q.Modules) == 0 && !q.HomeRareGoods {
		return rows
	}
	out := slices.Clone(rows)
	for i := range out {
		out[i].Ships = q.keptShips(out[i].Ships)
		out[i].Modules, out[i].ModulesOmitted = q.keptModules(out[i].Modules)
		out[i].RareGoods, out[i].RareGoodsOmitted = q.keptRareGoods(out[i].RareGoods)
	}
	return out
}

// trimVisits returns rows with each row's visit figures cut to those q's limits
// name, in the order of the limits, and none when q has no limit. It is the one
// place that picks the figures a row shows. rows have passed verification, so
// every row has each. The rows are copied; the source's are not changed.
func (q StationQuery) trimVisits(rows []Station) []Station {
	out := slices.Clone(rows)
	for i := range out {
		var kept []VisitCount
		for _, l := range q.Visits {
			if v, ok := out[i].visits(l.Figure); ok {
				kept = append(kept, VisitCount{Figure: l.Figure, Value: v})
			}
		}
		out[i].Visits = kept
	}
	return out
}

// keptRareGoods returns at most MaxRareGoods of the offers that answer q (see
// StationQuery.MatchesRareGood), the first, in a new slice, and how many such
// offers it left out; nil and 0 for a query without HomeRareGoods.
func (q StationQuery) keptRareGoods(offers []MarketOffer) ([]MarketOffer, int) {
	if !q.HomeRareGoods {
		return nil, 0
	}
	answering := slices.DeleteFunc(slices.Clone(offers), func(o MarketOffer) bool { return !q.MatchesRareGood(o) })
	kept := slices.Clip(answering[:min(len(answering), MaxRareGoods)])
	return kept, len(answering) - len(kept)
}

// keptShips returns the first offer that answers each of q's ships (see
// StationQuery.matchesShip), in q's order.
func (q StationQuery) keptShips(offers []ShipOffer) []ShipOffer {
	var kept []ShipOffer
	for _, name := range q.Ships {
		if i := slices.IndexFunc(offers, func(o ShipOffer) bool { return q.matchesShip(name, o) }); i >= 0 {
			kept = append(kept, offers[i])
		}
	}
	return kept
}

// keptModules returns at most MaxModuleOffers of offers, with at least one
// for each of q's filters, and how many it left out.
func (q StationQuery) keptModules(offers []ModuleOffer) ([]ModuleOffer, int) {
	if len(q.Modules) == 0 {
		return nil, 0
	}
	rest := slices.Clone(offers)
	slices.SortStableFunc(rest, betterModule)
	var kept []ModuleOffer
	take := func(i int) {
		kept = append(kept, rest[i])
		rest = slices.Delete(rest, i, i+1)
	}
	for _, f := range q.Modules {
		if slices.ContainsFunc(kept, f.Matches) {
			continue
		}
		if i := slices.IndexFunc(rest, f.Matches); i >= 0 {
			take(i)
		}
	}
	for len(kept) < MaxModuleOffers && len(rest) > 0 {
		take(0)
	}
	return kept, len(rest)
}

// betterModule orders module offers best first: the highest class, then the
// best rating, then the lowest price, with no price last.
func betterModule(a, b ModuleOffer) int {
	if c := cmp.Compare(b.Class, a.Class); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Rating, b.Rating); c != 0 {
		return c
	}
	switch {
	case a.Price == nil && b.Price == nil:
		return 0
	case a.Price == nil:
		return 1
	case b.Price == nil:
		return -1
	}
	return cmp.Compare(*a.Price, *b.Price)
}

// freshnessWindow is the span data must lie in to be at most maxAgeDays old
// at now: from maxAgeDays before now to one day after it. The day after
// allows for a source whose clock runs ahead of ours. Both ends are in UTC.
func freshnessWindow(now time.Time, maxAgeDays int) TimeWindow {
	now = now.UTC()
	day := 24 * time.Hour
	return TimeWindow{From: now.Add(-time.Duration(maxAgeDays) * day), To: now.Add(day)}
}

// nameResolver resolves the open names of one call, list by list, and
// gathers every name a list does not hold, so that a call is refused once,
// with all of them. Each list is fetched once, when the call uses it.
type nameResolver struct {
	s       *Service
	lists   map[OpenVocabulary][]string // the lists fetched so far
	unknown []*UnknownNameError
}

// nameResolver returns a resolver for one call's open names.
func (s *Service) nameResolver() *nameResolver { return &nameResolver{s: s} }

// names returns the source's own spelling of each of given in its list for v,
// in order, with "" in the place of a name the list does not hold. The list
// is fetched once for the call, however many of its lists use it. Each name is resolved by resolveName; each unknown one is
// kept, once however often it was typed, for err. The error is the source's
// alone.
func (r *nameResolver) names(ctx context.Context, v OpenVocabulary, given []string) ([]string, error) {
	names, ok := r.lists[v]
	if !ok {
		var err error
		if names, err = r.s.src.Names(ctx, v); err != nil {
			return nil, err
		}
		if r.lists == nil {
			r.lists = map[OpenVocabulary][]string{}
		}
		r.lists[v] = names
	}
	out := make([]string, len(given))
	for i, g := range given {
		name, unknown := r.s.resolveName(v, g, names)
		if unknown == nil {
			out[i] = name
			continue
		}
		if !slices.ContainsFunc(r.unknown, func(u *UnknownNameError) bool { return u.Vocabulary == v && u.Name == g }) {
			r.unknown = append(r.unknown, unknown)
		}
	}
	return out, nil
}

// distinct returns the source's own spelling of each of given in its list
// for v, as names does, with names that resolve to one kept once, at the
// first place. It fetches no list and returns nil when given is empty.
func (r *nameResolver) distinct(ctx context.Context, v OpenVocabulary, given []string) ([]string, error) {
	if len(given) == 0 {
		return nil, nil
	}
	names, err := r.names(ctx, v, given)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, name := range names {
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out, nil
}

// err is the refusal of the call: an *UnknownNamesError with every unknown
// name gathered, in the order found, or nil when there is none. A search
// never runs with a name the source does not list.
func (r *nameResolver) err() error {
	if len(r.unknown) == 0 {
		return nil
	}
	return &UnknownNamesError{Names: r.unknown}
}

// stop is the error of a call whose source failed to give a list: the
// refusal of the names gathered before it, when there are any, as a call
// that stopped at its first unknown name reported it; otherwise err.
func (r *nameResolver) stop(err error) error {
	if refusal := r.err(); refusal != nil {
		return refusal
	}
	return err
}

// resolveName returns the name of names, the source's list for v, that given
// means: the one match.Match finds, which is equal to given once case, spaces
// and punctuation are set aside. Nothing else finds a name: not a final "s"
// dropped, and not an abbreviation written out. A name not so found is
// refused with the *UnknownNameError refusal builds.
func (s *Service) resolveName(v OpenVocabulary, given string, names []string) (string, *UnknownNameError) {
	name, ok, closest := match.Match(given, names)
	if ok {
		return name, nil
	}
	return "", s.refusal(v, given, names, closest)
}

// refusal is the *UnknownNameError of given, a name names, the source's list
// for v, does not hold; closest are given's closest names by letters, as
// match.Match gave them. The names it ranks, each once, in this order:
//
//  1. the names that fit given once a final "s" is dropped from each word of
//     both (match.MatchDroppingS), whether one fits or several, in the list's
//     order;
//  2. for VocabModule alone, when the service was given a function to write
//     out abbreviations and it changed given: the name the written-out form
//     finds, as typed or with a final "s" dropped;
//  3. closest;
//  4. the names that share a word with given (match.SharingWords);
//  5. for VocabModule, when the written-out form differs: its closest names
//     by letters, then the names that share a word with it.
//
// Letters come before words, so a misspelt name keeps its closest name first;
// the words fill what the letters miss. Ranking is not reading: no name so
// ranked is searched for.
//
// A list of at most MaxNamesListed names is given whole, in Listed, with at
// most MaxSuggestions of the ranked names. A longer list is held back when
// between one and MaxWordMatches names fit by steps 1 and 4: Suggestions is
// then exactly those, those of step 1 first, and Listed nil. Otherwise it
// too is given whole. ListSize is always the list's count of names.
func (s *Service) refusal(v OpenVocabulary, given string, names, closest []string) *UnknownNameError {
	var fits []string
	if name, ok, several := match.MatchDroppingS(given, names); ok {
		fits = []string{name}
	} else {
		fits = several
	}
	sharing := match.SharingWords(given, names)
	list := appendOnce(nil, names)
	e := &UnknownNameError{Vocabulary: v, Name: given, ListSize: len(list)}
	if len(list) > MaxNamesListed {
		if words := appendOnce(nil, fits, sharing); len(words) > 0 && len(words) <= MaxWordMatches {
			e.Suggestions = words
			return e
		}
	}

	ranked := appendOnce(nil, fits)
	var writtenClosest, writtenSharing []string
	if v == VocabModule && s.writeOutModule != nil {
		if written, changed := s.writeOutModule(given); changed {
			name, ok, near := match.Match(written, names)
			if !ok {
				name, ok, _ = match.MatchDroppingS(written, names)
			}
			if ok {
				ranked = appendOnce(ranked, []string{name})
			}
			writtenClosest, writtenSharing = near, match.SharingWords(written, names)
		}
	}
	ranked = appendOnce(ranked, closest, sharing, writtenClosest, writtenSharing)
	e.Suggestions = slices.Clip(ranked[:min(len(ranked), MaxSuggestions)])
	e.Listed = list
	return e
}

// appendOnce returns out with every name of each of lists appended that out
// does not hold yet, in order.
func appendOnce(out []string, lists ...[]string) []string {
	for _, l := range lists {
		for _, name := range l {
			if !slices.Contains(out, name) {
				out = append(out, name)
			}
		}
	}
	return out
}

// resolveStationName returns every spelling of the station name given that
// the source's lookup returned, or nil when given is empty, which asks for no
// lookup. The source's search matches a name exactly, capitals included, and
// players may name their stations alike in other capitals or punctuation, so
// a search for the name is for every such spelling, even when given is
// written exactly as one of them: each row shows its own name. Only names the
// lookup returned are searched for; a name the lookup does not offer is never
// searched for as written. The lookup is fuzzy, so its names are never taken
// on trust: match.AllMatches keeps those that match given, ignoring case,
// spaces and punctuation, each once, the name exactly as given first and the
// rest in the lookup's order. When none matches, the error is an
// *UnknownNameError for VocabStation whose suggestions are the lookup's own
// names, which it has already ranked, each once, at most MaxSuggestions.
func (s *Service) resolveStationName(ctx context.Context, given string) ([]string, error) {
	if given == "" {
		return nil, nil
	}
	found, err := s.src.FindStationNames(ctx, given)
	if err != nil {
		return nil, err
	}
	if names := match.AllMatches(given, found); len(names) > 0 {
		return names, nil
	}
	return nil, unknownToLookup(VocabStation, given, found)
}

// firstOf returns the first of spellings, the name a query holds for them, or
// "" for none.
func firstOf(spellings []string) string {
	if len(spellings) == 0 {
		return ""
	}
	return spellings[0]
}

// unknownToLookup is the *UnknownNameError of given, a name for v that the
// source's lookup did not offer: its suggestions are found, the lookup's own
// names, which it has already ranked, each once, at most MaxSuggestions.
func unknownToLookup(v OpenVocabulary, given string, found []string) *UnknownNameError {
	names := appendOnce(nil, found)
	return &UnknownNameError{Vocabulary: v, Name: given, Suggestions: slices.Clip(names[:min(len(names), MaxSuggestions)])}
}

// resolveBody returns every body named given that the source's lookup
// returned, each once, in the lookup's order, and the first one's name; "" and
// nil when given is empty, which asks for no lookup. A body answers when its
// name equals given but for case and surrounding spaces, as resolveSystem
// compares a system's: a space inside a name, or a stroke, can be all that
// tells two bodies apart, so match.AllMatches, which sets them aside, is not
// used. The lookup is fuzzy, so its first name is never taken on trust, and a
// name it does not offer is never searched for as written. When none answers,
// the error is an *UnknownNameError for VocabBody with the lookup's names.
func (s *Service) resolveBody(ctx context.Context, given string) (string, []NamedBody, error) {
	if given == "" {
		return "", nil, nil
	}
	found, err := s.src.FindBodies(ctx, given)
	if err != nil {
		return "", nil, err
	}
	var bodies []NamedBody
	names := make([]string, len(found))
	for i, b := range found {
		names[i] = b.Name
		if sameName(b.Name, given) && !slices.Contains(bodies, b) {
			bodies = append(bodies, b)
		}
	}
	if len(bodies) == 0 {
		return "", nil, unknownToLookup(VocabBody, given, names)
	}
	return bodies[0].Name, bodies, nil
}

// sameName reports whether a and b are one name of a system or a body: equal
// but for case and surrounding spaces.
func sameName(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// resolveSystem returns the system named exactly name, ignoring case and
// surrounding spaces. The source's lookup is fuzzy and returns a near match
// for a misspelt name, so its first result is never taken on trust. field is
// the query field name came from, by its Go name; an *UnknownSystemError
// names it, so the caller can say which argument it is about.
func (s *Service) resolveSystem(ctx context.Context, field, name string) (System, error) {
	found, err := s.src.FindSystems(ctx, name)
	if err != nil {
		return System{}, err
	}
	for _, sys := range found {
		if sameName(sys.Name, name) {
			return sys, nil
		}
	}
	names := make([]string, len(found))
	for i, sys := range found {
		names[i] = sys.Name
	}
	return System{}, &UnknownSystemError{Field: field, Name: name, Candidates: names}
}
