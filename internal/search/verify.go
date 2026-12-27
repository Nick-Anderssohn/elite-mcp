package search

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
)

// A source's distances, shares and gravities are compared with a small
// tolerance, so that rounding on either side never rejects a correct row. The
// allowance is relative, with an absolute floor for limits near 0.
const (
	relTolerance = 1e-6
	absTolerance = 1e-3
)

// atMost reports whether v is no more than limit, give or take the tolerance.
func atMost(v, limit float64) bool {
	return v <= limit+tolerance(limit)
}

// atLeast reports whether v is no less than least, give or take the
// tolerance.
func atLeast(v, least float64) bool {
	return v >= least-tolerance(least)
}

func tolerance(limit float64) float64 {
	return max(absTolerance, relTolerance*math.Abs(limit))
}

// verifyInReference returns why a row breaks a query kept inside the
// reference system, or "" when it does not. This is the one place that says
// what "in the reference system" means for every kind of search: the system
// the source names for the row is the query's reference system, whose
// canonical name reference is, exactly. When only is false, any system will
// do. systemName is a station's, body's or star's SystemName, or a system
// row's own Name.
func verifyInReference(only bool, reference, systemName string) string {
	if only && systemName != reference {
		return fmt.Sprintf("is in the system %q, and only the reference system %q was asked for", systemName, reference)
	}
	return ""
}

// verifyDistanceOrder reports whether rows are in order of distance, nearest
// first when d is ascending and farthest first when it is descending.
func verifyDistanceOrder[T any](rows []T, d SortDirection, distance func(T) float64) error {
	for i := 1; i < len(rows); i++ {
		if err := verifyNextDistance(i, distance(rows[i-1]), distance(rows[i]), d); err != nil {
			return err
		}
	}
	return nil
}

// verifyNextDistance reports whether row i, at b light years, may follow the
// row before it, at a, in an order by distance in the direction d, give or take
// the tolerance.
func verifyNextDistance(i int, a, b float64, d SortDirection) error {
	inOrder := atMost(a, b)
	if d == SortDescending {
		inOrder = atMost(b, a)
	}
	if !inOrder {
		return breach("rows %d and %d are not in order of distance: %g ly before %g ly", i-1, i, a, b)
	}
	return nil
}

// requireRecordWindow returns an error when a query has an UpdatedAfter,
// after, and updated, its window of it, is not set. Only Service sets the
// window, so this is a bug in the caller, not a breach by the source.
func requireRecordWindow(after time.Time, updated TimeWindow) error {
	if _, ok := recordWindow(after, updated); !after.IsZero() && !ok {
		return fmt.Errorf("search: a query with an UpdatedAfter has no window of it; did it come from Service?")
	}
	return nil
}

// verifyName returns why a row's own name breaks a query for the body named
// one of spellings, or "" when it does not. nil asks for any body.
func verifyName(spellings []string, name string) string {
	if spellings != nil && !slices.Contains(spellings, name) {
		return fmt.Sprintf("is named %q, and %s was asked for", name, spellingsText(spellings))
	}
	return ""
}

// VerifyBodies reports whether every row satisfies the query and the rows
// are in order of distance. q must be normalised, with its open names in the
// source's spelling, its body name resolved and, with an UpdatedAfter, its
// window of it. It checks each row as the source returned it, before
// Service trims it. A breach is a *SourceContractError naming the first row
// that broke the query; it proves the source ignored part of the request.
func VerifyBodies(q BodyQuery, p BodyPage) error {
	if err := requireRecordWindow(q.UpdatedAfter, q.updated); err != nil {
		return err
	}
	if len(p.Bodies) > q.Limit {
		return breach("%d rows on a page of at most %d", len(p.Bodies), q.Limit)
	}
	for i, b := range p.Bodies {
		if why := verifyBody(q, b); why != "" {
			return breach("row %d (body %d, %q): %s", i, b.ID, b.Name, why)
		}
	}
	return verifyDistanceOrder(p.Bodies, SortAscending, func(b Body) float64 { return b.DistanceLY })
}

// verifyBody returns why b does not satisfy q, or "" when it does.
func verifyBody(q BodyQuery, b Body) string {
	if why := verifyName(q.SearchedBodyNames(), b.Name); why != "" {
		return why
	}
	if why := verifyInReference(q.ReferenceSystemOnly, q.ReferenceSystem, b.SystemName); why != "" {
		return why
	}
	if q.BodyType != "" && b.TypeValue != q.BodyType {
		return fmt.Sprintf("is of the type %q (%q), and a %s was asked for", b.TypeValue, b.Type, q.BodyType)
	}
	if w, ok := q.UpdatedWindow(); ok && !w.Contains(b.UpdatedAt) {
		return outsideWindow("record", b.UpdatedAt, w)
	}
	if q.MaxDistanceLY > 0 && !atMost(b.DistanceLY, q.MaxDistanceLY) {
		return fmt.Sprintf("distance %g ly is beyond the limit of %g ly", b.DistanceLY, q.MaxDistanceLY)
	}
	if q.Landable != nil && b.Landable != *q.Landable {
		if *q.Landable {
			return "cannot be landed on, and a landable body was asked for"
		}
		return "can be landed on, and a body that cannot was asked for"
	}
	if len(q.Subtypes) > 0 && !slices.Contains(q.Subtypes, b.Subtype) {
		return fmt.Sprintf("subtype %q is not one of %q", b.Subtype, q.Subtypes)
	}
	for _, f := range q.Materials {
		i := slices.IndexFunc(b.Materials, func(m MaterialShare) bool { return m.Name == f.Name })
		if i < 0 {
			return fmt.Sprintf("does not list the material %s", f.Name)
		}
		if share := b.Materials[i].Percent; !atLeast(share, f.MinPercent) {
			return fmt.Sprintf("material %s at %g%% is below the minimum of %g%%", f.Name, share, f.MinPercent)
		}
	}
	for _, f := range q.Signals {
		count := 0
		for _, s := range b.Signals {
			if s.Kind == f.Kind {
				count = max(count, s.Count)
			}
		}
		if count < f.MinCount {
			return fmt.Sprintf("has %d %s signals, below the minimum of %d", count, f.Kind, f.MinCount)
		}
	}
	for _, f := range q.Hotspots {
		// The count must be met in one ring: hotspots in two rings are not
		// added together.
		most := 0
		for _, r := range b.Rings {
			most = max(most, r.hotspots(f.Mineral))
		}
		if most < f.MinCount {
			return fmt.Sprintf("no ring has %d %s hotspots; the most in one ring is %d", f.MinCount, f.Mineral, most)
		}
	}
	if len(q.RingTypes) > 0 && !slices.ContainsFunc(b.Rings, func(r Ring) bool { return slices.Contains(q.RingTypes, r.Type) }) {
		return fmt.Sprintf("has no ring of a type in %v", q.RingTypes)
	}
	if q.MaxGravityG > 0 && !atMost(b.GravityG, q.MaxGravityG) {
		return fmt.Sprintf("gravity %g g is above the limit of %g g", b.GravityG, q.MaxGravityG)
	}
	if q.MaxArrivalLS > 0 && !atMost(b.ArrivalLS, q.MaxArrivalLS) {
		return fmt.Sprintf("arrival distance %g ls is beyond the limit of %g ls", b.ArrivalLS, q.MaxArrivalLS)
	}
	if len(q.Volcanism) > 0 && !slices.Contains(q.Volcanism, b.Volcanism) {
		if b.Volcanism == "" {
			return fmt.Sprintf("has no volcanism recorded, and one of %q was asked for", q.Volcanism)
		}
		return fmt.Sprintf("volcanism %q is not one of %q", b.Volcanism, q.Volcanism)
	}
	if len(q.Atmospheres) > 0 && !slices.Contains(q.Atmospheres, b.Atmosphere) {
		return fmt.Sprintf("atmosphere %q is not one of %q", b.Atmosphere, q.Atmospheres)
	}
	if why := verifyGenera(q, b); why != "" {
		return why
	}
	if len(q.SystemPowerStates) > 0 && !slices.Contains(q.SystemPowerStates, b.SystemPowerState) {
		return fmt.Sprintf("system Power state %q is not one of %v", b.SystemPowerState, q.SystemPowerStates)
	}
	if len(q.SystemControllingPowers) > 0 && !slices.Contains(q.SystemControllingPowers, b.SystemControllingPower) {
		return fmt.Sprintf("system controlling Power %q is not one of %q", b.SystemControllingPower, q.SystemControllingPowers)
	}
	return ""
}

// verifyGenera returns why b's genera do not satisfy q, or "" when they do. A
// row of a query with Genera holds one of them, so a star, which never holds
// a genus, breaks it; a row of a query that does not read genera
// (BodyQuery.ReadsGenera) holds none.
func verifyGenera(q BodyQuery, b Body) string {
	if !q.ReadsGenera() && len(b.Genera) > 0 {
		return fmt.Sprintf("lists %d genera, which the query did not ask for", len(b.Genera))
	}
	if len(q.Genera) > 0 && !slices.ContainsFunc(b.Genera, func(g Genus) bool { return slices.Contains(q.Genera, g) }) {
		return fmt.Sprintf("holds no genus of %v", q.Genera)
	}
	return ""
}

// VerifySystems reports whether every row satisfies the query and the rows are
// in the order the query asks for: by distance in its direction, or by what each
// row was sorted by, its SortValue (see verifySorted). q must be normalised, with its faction states and
// Powers in the source's spelling and, with an UpdatedAfter, its window of it;
// each faction it names is read through SearchedFactionNames, and its
// station's name through SearchedStationNames. Its conditions on one faction
// must be met by one faction of the row (MatchesFaction), and what it asks of
// a station by one station (MatchesStation). It checks each row as the source
// returned it, before Service trims it. A breach is a *SourceContractError
// naming the first row that broke the query; it proves the source ignored part
// of the request.
func VerifySystems(q SystemQuery, p SystemPage) error {
	if err := requireRecordWindow(q.UpdatedAfter, q.updated); err != nil {
		return err
	}
	if len(p.Systems) > q.Limit {
		return breach("%d rows on a page of at most %d", len(p.Systems), q.Limit)
	}
	for i, s := range p.Systems {
		if why := verifySystem(q, s); why != "" {
			return breach("row %d (system %d, %q): %s", i, s.ID, s.Name, why)
		}
	}
	return verifySystemOrder(q, p.Systems)
}

// verifySystemOrder reports whether rows are in the order q asks for.
func verifySystemOrder(q SystemQuery, rows []SystemInfo) error {
	distance := func(s SystemInfo) float64 { return s.DistanceLY }
	if q.Sort.By == SystemOrderDistance {
		return verifyDistanceOrder(rows, q.Sort.Direction, distance)
	}
	if !slices.Contains(AllSystemOrders(), q.Sort.By) {
		// Normalize admits no such order, so this is a bug in the caller, not
		// a breach by the source.
		return fmt.Errorf("search: no order check for the order %q; was the query normalised?", q.Sort.By)
	}
	return verifySorted(rows, string(q.Sort.By), q.Sort.Direction, distance, SystemInfo.sortValue)
}

// verifySystem returns why s does not satisfy q, or "" when it does.
func verifySystem(q SystemQuery, s SystemInfo) string {
	if why := verifyInReference(q.ReferenceSystemOnly, q.ReferenceSystem, s.Name); why != "" {
		return why
	}
	if q.MaxDistanceLY > 0 && !atMost(s.DistanceLY, q.MaxDistanceLY) {
		return fmt.Sprintf("distance %g ly is beyond the limit of %g ly", s.DistanceLY, q.MaxDistanceLY)
	}
	if w, ok := q.UpdatedWindow(); ok && !w.Contains(s.UpdatedAt) {
		return outsideWindow("record", s.UpdatedAt, w)
	}
	if len(q.Allegiances) > 0 && !slices.Contains(q.Allegiances, s.Allegiance) {
		return fmt.Sprintf("allegiance %q is not one of %v", s.Allegiance, q.Allegiances)
	}
	if len(q.Securities) > 0 && !slices.Contains(q.Securities, s.Security) {
		return fmt.Sprintf("security %q is not one of %v", s.Security, q.Securities)
	}
	// The source's own word is named too: a word the domain does not know has
	// no value.
	if len(q.Governments) > 0 && !slices.Contains(q.Governments, s.GovernmentValue) {
		return fmt.Sprintf("government %q (%q) is not one of %v", s.GovernmentValue, s.Government, q.Governments)
	}
	if len(q.PrimaryEconomies) > 0 && !slices.Contains(q.PrimaryEconomies, s.PrimaryEconomyValue) {
		return fmt.Sprintf("primary economy %q (%q) is not one of %v", s.PrimaryEconomyValue, s.PrimaryEconomy, q.PrimaryEconomies)
	}
	if q.AsksOfOneFaction() && !slices.ContainsFunc(s.Factions, func(f FactionPresence) bool { return q.MatchesFaction(s, f) }) {
		return noFactionMeets(q)
	}
	if len(q.ControllingPowers) > 0 && !slices.Contains(q.ControllingPowers, s.ControllingPower) {
		return fmt.Sprintf("controlling Power %q is not one of %q", s.ControllingPower, q.ControllingPowers)
	}
	if len(q.Powers) > 0 && !slices.ContainsFunc(s.Powers, func(p string) bool { return slices.Contains(q.Powers, p) }) {
		return fmt.Sprintf("lists the Powers %q, none of %q", s.Powers, q.Powers)
	}
	if len(q.PowerStates) > 0 && !slices.Contains(q.PowerStates, s.PowerState) {
		return fmt.Sprintf("Power state %q is not one of %v", s.PowerState, q.PowerStates)
	}
	if q.PledgeRole != "" {
		if role := s.RoleFor(q.RolePower); role != q.PledgeRole {
			return roleBreach(role, q, s)
		}
	}
	if q.MinPopulation > 0 && s.Population < q.MinPopulation {
		return fmt.Sprintf("population %d is below the minimum of %d", s.Population, q.MinPopulation)
	}
	if why := verifyControlFigures(q, s); why != "" {
		return why
	}
	if q.AsksAboutStation() && !slices.ContainsFunc(s.Stations, q.MatchesStation) {
		return fmt.Sprintf("lists %d stations, and none that has a type and is neither a fleet carrier nor a settlement %s",
			len(s.Stations), describeStation(q))
	}
	for _, name := range q.FactionsPresent {
		spellings := q.SearchedFactionNames(name)
		if !slices.ContainsFunc(s.Factions, func(f FactionPresence) bool { return slices.Contains(spellings, f.Name) }) {
			return fmt.Sprintf("lists no faction named %s, and that faction was asked to be present", spellingsText(spellings))
		}
	}
	if q.ControllingFaction != "" {
		if spellings := q.SearchedFactionNames(q.ControllingFaction); !slices.Contains(spellings, s.ControllingFaction) {
			return fmt.Sprintf("is controlled by the faction %q, and %s was asked for", s.ControllingFaction, spellingsText(spellings))
		}
	}
	return ""
}

// noFactionMeets says that no faction of a row meets q's conditions on one
// faction, naming each condition and the factions that may meet them.
func noFactionMeets(q SystemQuery) string {
	var conditions []string
	if len(q.FactionStates) > 0 {
		conditions = append(conditions, fmt.Sprintf("is in any of the states %q", q.FactionStates))
	}
	if len(q.FactionGovernments) > 0 {
		conditions = append(conditions, fmt.Sprintf("has a government of %v", q.FactionGovernments))
	}
	if len(q.FactionAllegiances) > 0 {
		conditions = append(conditions, fmt.Sprintf("has an allegiance of %v", q.FactionAllegiances))
	}
	if least, most := q.MinFactionInfluencePercent, q.MaxFactionInfluencePercent; least != nil || most != nil {
		conditions = append(conditions, "has an influence of "+limitsText(least, most)+" percent")
	}
	who := "no faction"
	if names := q.SearchedConditionFactions(); names != nil {
		who = "no faction named " + spellingsText(names)
		if len(q.FactionsPresent) == 0 {
			who += " that controls it"
		}
	}
	return who + " " + strings.Join(conditions, " and ")
}

// verifyControlFigures returns why s breaks a limit of q on one of the three
// figures of a Power's hold on a system, or "" when it breaks none. The control
// progress is compared in percent, with the tolerance; the two counts of points
// are whole numbers and are compared exactly.
func verifyControlFigures(q SystemQuery, s SystemInfo) string {
	exactly := func(v int64, least, most *int64) bool {
		return (least == nil || v >= *least) && (most == nil || v <= *most)
	}
	return cmp.Or(
		brokenLimit(s, "Power control progress in percent", s.PowerControlProgress*100, q.MinPowerControlPercent, q.MaxPowerControlPercent, withinLimits),
		brokenLimit(s, "Power reinforcement", s.PowerReinforcement, q.MinPowerReinforcement, q.MaxPowerReinforcement, exactly),
		brokenLimit(s, "Power undermining", s.PowerUndermining, q.MinPowerUndermining, q.MaxPowerUndermining, exactly),
	)
}

// brokenLimit returns why figure, the control figure of s that what names, is
// not between least and most, by within, or "" when it is, or when neither is
// given. A system without the figures breaks every limit.
func brokenLimit[T int64 | float64](s SystemInfo, what string, figure T, least, most *T, within func(v T, least, most *T) bool) string {
	switch {
	case least == nil && most == nil:
		return ""
	case !s.HasControlFigures():
		return fmt.Sprintf("has no %s, since no Power controls it, and %s was asked for", what, limitsText(least, most))
	case !within(figure, least, most):
		return fmt.Sprintf("%s %v, and %s was asked for", what, figure, limitsText(least, most))
	}
	return ""
}

// limitsText writes a pair of limits, one of which is not nil, for an error.
func limitsText[T int64 | float64](least, most *T) string {
	switch {
	case most == nil:
		return fmt.Sprintf("at least %v", *least)
	case least == nil:
		return fmt.Sprintf("at most %v", *most)
	default:
		return fmt.Sprintf("%v to %v", *least, *most)
	}
}

// describeStation writes what q asks of one station, for an error.
func describeStation(q SystemQuery) string {
	var asked []string
	if q.StationService != "" {
		asked = append(asked, "offers the service "+string(q.StationService))
	}
	if names := q.SearchedStationNames(); names != nil {
		asked = append(asked, "is named "+spellingsText(names))
	}
	if q.MaxStationArrivalLS > 0 {
		asked = append(asked, fmt.Sprintf("is at most %g ls from the arrival star", q.MaxStationArrivalLS))
	}
	if q.StationLargePadOnly {
		asked = append(asked, "has a large pad")
	}
	return strings.Join(asked, " and ")
}

// roleBreach says why a row whose role is role does not answer q's role
// search: the role the row has for q's Power, or that it has none, and the
// row's controlling Power and Powerplay state, from which RoleFor worked it
// out.
func roleBreach(role PledgeRole, q SystemQuery, s SystemInfo) string {
	has := "has no role"
	if role != "" {
		has = fmt.Sprintf("has the role %s", role)
	}
	return fmt.Sprintf("%s for %q (controlled by %q, Power state %q), and %s was asked for",
		has, q.RolePower, s.ControllingPower, s.PowerState, q.PledgeRole)
}

// spellingsText writes the spellings of one named faction for an error: the
// one name quoted, or "one of" the several.
func spellingsText(spellings []string) string {
	if len(spellings) == 1 {
		return fmt.Sprintf("%q", spellings[0])
	}
	return fmt.Sprintf("one of %q", spellings)
}

// VerifyStars reports whether every row satisfies the query and the rows are
// in order of distance. q must be normalised, with its classes in the source's
// spelling, its star name resolved and, with an UpdatedAfter, its window of
// it. A breach is a *SourceContractError naming the first row that broke the
// query; it proves the source ignored part of the request. That every row is a
// star at all is the source's to check: a Star has no type to check here.
func VerifyStars(q StarQuery, p StarPage) error {
	if err := requireRecordWindow(q.UpdatedAfter, q.updated); err != nil {
		return err
	}
	if len(p.Stars) > q.Limit {
		return breach("%d rows on a page of at most %d", len(p.Stars), q.Limit)
	}
	for i, s := range p.Stars {
		if why := verifyStar(q, s); why != "" {
			return breach("row %d (star %d, %q): %s", i, s.ID, s.Name, why)
		}
	}
	return verifyDistanceOrder(p.Stars, SortAscending, func(s Star) float64 { return s.DistanceLY })
}

// verifyStar returns why s does not satisfy q, or "" when it does.
func verifyStar(q StarQuery, s Star) string {
	if why := verifyName(q.SearchedBodyNames(), s.Name); why != "" {
		return why
	}
	if why := verifyInReference(q.ReferenceSystemOnly, q.ReferenceSystem, s.SystemName); why != "" {
		return why
	}
	if w, ok := q.UpdatedWindow(); ok && !w.Contains(s.UpdatedAt) {
		return outsideWindow("record", s.UpdatedAt, w)
	}
	if len(q.SpectralClasses) > 0 && !slices.Contains(q.SpectralClasses, s.SpectralClass) {
		return fmt.Sprintf("spectral class %q is not one of %q", s.SpectralClass, q.SpectralClasses)
	}
	if len(q.LuminosityClasses) > 0 && !slices.Contains(q.LuminosityClasses, s.LuminosityClass) {
		return fmt.Sprintf("luminosity class %q is not one of %q", s.LuminosityClass, q.LuminosityClasses)
	}
	if q.MaxDistanceLY > 0 && !atMost(s.DistanceLY, q.MaxDistanceLY) {
		return fmt.Sprintf("distance %g ly is beyond the limit of %g ly", s.DistanceLY, q.MaxDistanceLY)
	}
	if len(q.Kinds) > 0 && !slices.Contains(q.Kinds, s.Kind) {
		return fmt.Sprintf("kind %q (subtype %q) is not one of %v", s.Kind, s.Subtype, q.Kinds)
	}
	if q.MainStarOnly && !s.MainStar {
		return "is not the main star of its system, and only main stars were asked for"
	}
	if q.MaxArrivalLS > 0 && !atMost(s.ArrivalLS, q.MaxArrivalLS) {
		return fmt.Sprintf("arrival distance %g ls is beyond the limit of %g ls", s.ArrivalLS, q.MaxArrivalLS)
	}
	return ""
}

// VerifyStations reports whether every row satisfies the query and the rows
// are in the requested order. q must be normalised, with its open names, its
// station names and its controlling faction in the source's spelling, and a
// query with a market part, HomeRareGoods, ships or modules must carry its
// freshness window, and a query with an UpdatedAfter its window of it. A
// row's government is one of Governments, its allegiance one of Allegiances,
// or none at all for AllegianceIndependent, the body it is on one of the
// names BodyName was resolved to, its class and type are admitted by
// IncludesStation, it lists the ProhibitedCommodity among its prohibited
// goods, exactly as resolved, and its record's time lies inside the window of
// UpdatedAfter. A price limit and the quantity beside it are read from the
// same offer. A row carries market entries only for a query that asks for
// the whole market, prohibited goods only for a query that reads them, and no
// entry of a whole market without a commodity's name. A row has a figure within
// every one of Visits, so one the source gives no such figure breaks it. The
// order is checked by verifyStationOrder, on every row as the source returned
// it. A breach is a
// *SourceContractError naming the first row that broke the query; it proves
// the source ignored part of the request. The page's notes are not read.
func VerifyStations(q StationQuery, p StationPage) error {
	if q.needsWindow() && q.window.From.IsZero() {
		// Only Service sets the window, so this is a bug in the caller, not
		// a breach by the source.
		return fmt.Errorf("search: a query with a market part, rare goods, ships or modules has no freshness window; did it come from Service?")
	}
	if err := requireRecordWindow(q.UpdatedAfter, q.updated); err != nil {
		return err
	}
	if len(p.Stations) > q.Limit {
		return breach("%d rows on a page of at most %d", len(p.Stations), q.Limit)
	}
	for i, s := range p.Stations {
		if why := verifyStation(q, s); why != "" {
			return breach("row %d (market %d, %q): %s", i, s.MarketID, s.Name, why)
		}
	}
	return verifyStationOrder(q, p.Stations)
}

func breach(format string, args ...any) error {
	return &SourceContractError{Detail: fmt.Sprintf(format, args...)}
}

// verifyStation returns why s does not satisfy q, or "" when it does.
func verifyStation(q StationQuery, s Station) string {
	if names := q.SearchedStationNames(); names != nil && !slices.Contains(names, s.Name) {
		if len(names) == 1 {
			return fmt.Sprintf("is named %q, and the station %q was asked for", s.Name, names[0])
		}
		return fmt.Sprintf("is named %q, and the station was asked for as one of %q", s.Name, names)
	}
	if why := verifyInReference(q.ReferenceSystemOnly, q.ReferenceSystem, s.SystemName); why != "" {
		return why
	}
	if q.MaxDistanceLY > 0 && !atMost(s.DistanceLY, q.MaxDistanceLY) {
		return fmt.Sprintf("distance %g ly is beyond the limit of %g ly", s.DistanceLY, q.MaxDistanceLY)
	}
	for _, want := range q.Services {
		if !slices.Contains(s.Services, want) {
			return fmt.Sprintf("does not offer the service %s", want)
		}
	}
	if len(q.MaterialTraders) > 0 && !slices.Contains(q.MaterialTraders, s.MaterialTrader) {
		return fmt.Sprintf("material trader %q is not one of %v", s.MaterialTrader, q.MaterialTraders)
	}
	if len(q.TechBrokers) > 0 && !slices.Contains(q.TechBrokers, s.TechBroker) {
		return fmt.Sprintf("technology broker %q is not one of %v", s.TechBroker, q.TechBrokers)
	}
	if len(q.Governments) > 0 && !slices.Contains(q.Governments, s.Government) {
		return fmt.Sprintf("government %q is not one of %v", s.Government, q.Governments)
	}
	if !q.admitsAllegiance(s) {
		return fmt.Sprintf("allegiance %q (%q) does not answer %v", s.Allegiance, s.UnknownAllegiance, q.Allegiances)
	}
	if names := q.SearchedBodyNames(); names != nil && !slices.Contains(names, s.Body) {
		return fmt.Sprintf("is on the body %q, and a station on %s was asked for", s.Body, spellingsText(names))
	}
	if !q.IncludesStation(s.Class, s.StationType) {
		if !q.IncludesClass(s.Class) {
			return fmt.Sprintf("is a %s, which the query left out", strings.ReplaceAll(string(s.Class), "_", " "))
		}
		return fmt.Sprintf("is of the type %q (%q), which is not one of %v", s.StationType, s.Type, q.StationTypes)
	}
	if q.LargePadOnly && s.LargestPad != PadLarge {
		return fmt.Sprintf("largest pad is %s, and a large pad was required", s.LargestPad)
	}
	if q.MaxArrivalLS > 0 && !atMost(s.ArrivalLS, q.MaxArrivalLS) {
		return fmt.Sprintf("arrival distance %g ls is beyond the limit of %g ls", s.ArrivalLS, q.MaxArrivalLS)
	}
	if q.Location == LocationOrbital && s.Planetary {
		return "is planetary, and orbital was asked for"
	}
	if q.Location == LocationPlanetary && !s.Planetary {
		return "is orbital, and planetary was asked for"
	}
	if q.ControllingFaction != "" {
		if spellings := q.SearchedFactionNames(q.ControllingFaction); !slices.Contains(spellings, s.ControllingFaction) {
			return fmt.Sprintf("is controlled by %q, and the faction %s was asked for", s.ControllingFaction, spellingsText(spellings))
		}
	}
	if q.ProhibitedCommodity != "" && !slices.Contains(s.ProhibitedCommodities, q.ProhibitedCommodity) {
		return fmt.Sprintf("does not list %s among the %d goods it prohibits, and stations that prohibit it were asked for",
			q.ProhibitedCommodity, len(s.ProhibitedCommodities))
	}
	if w, ok := q.UpdatedWindow(); ok && !w.Contains(s.UpdatedAt) {
		return outsideWindow("record", s.UpdatedAt, w)
	}
	if why := verifyVisits(q, s); why != "" {
		return why
	}
	if q.Market != nil {
		if why := verifyMarket(q, s); why != "" {
			return why
		}
	}
	if why := verifyRareGoods(q, s); why != "" {
		return why
	}
	if why := verifyWholeMarket(q, s); why != "" {
		return why
	}
	if why := verifyShips(q, s); why != "" {
		return why
	}
	return verifyModules(q, s)
}

// verifyVisits returns why s breaks a visit limit of q, or "" when it breaks
// none. A station the source gives no figure for breaks every limit on it: no
// value is never read as 0.
func verifyVisits(q StationQuery, s Station) string {
	for _, l := range q.Visits {
		switch v, ok := s.visits(l.Figure); {
		case !ok:
			return fmt.Sprintf("has no %s, and %s was asked for", l.Figure, limitsText(l.Min, l.Max))
		case !l.admits(v):
			return fmt.Sprintf("%s %v, and %s was asked for", l.Figure, v, limitsText(l.Min, l.Max))
		}
	}
	return ""
}

// verifyRareGoods returns why s's rare goods do not satisfy q, or "" when
// they do. For a query with HomeRareGoods, s lists at least one rare good,
// which proves the source applied the filter, every one it lists is marked
// both as a rare good and as coming from s (MarketOffer.IsHomeRareGood), one
// of them meets all that q's RareGood gives (StationQuery.MatchesRareGood),
// and its market data lies inside the window. A row of any other query lists
// none.
func verifyRareGoods(q StationQuery, s Station) string {
	if !q.HomeRareGoods {
		if len(s.RareGoods) > 0 {
			return fmt.Sprintf("lists %d rare goods, which the query did not ask for", len(s.RareGoods))
		}
		return ""
	}
	if len(s.RareGoods) == 0 {
		return "lists no rare good that comes from it, and the stations rare goods come from were asked for"
	}
	for _, o := range s.RareGoods {
		if !o.IsHomeRareGood() {
			return fmt.Sprintf("lists %s among the rare goods that come from it, and it is not marked both as a rare good and as coming from it (rare %t, home station %t)",
				o.Commodity, o.Rare, o.HomeStation)
		}
	}
	if !slices.ContainsFunc(s.RareGoods, q.MatchesRareGood) {
		return fmt.Sprintf("none of the %d rare goods that come from it is %s", len(s.RareGoods), describeRareGood(*q.RareGood))
	}
	if w, _ := q.MarketWindow(); !w.Contains(s.MarketUpdatedAt) {
		return outsideWindow("market", s.MarketUpdatedAt, w)
	}
	return ""
}

// verifyWholeMarket returns why s's market entries or prohibited goods do not
// satisfy q, or "" when they do. A row of a query that does not ask for the
// whole market (StationQuery.WholeMarket) carries no market entry, and a row
// of a query that does not read prohibited goods
// (StationQuery.ReadsProhibitedCommodities) carries none; every entry of a
// whole market names its commodity.
func verifyWholeMarket(q StationQuery, s Station) string {
	if !q.WholeMarket() && len(s.MarketEntries) > 0 {
		return fmt.Sprintf("lists %d market entries, and the query did not ask for the whole market", len(s.MarketEntries))
	}
	if !q.ReadsProhibitedCommodities() && len(s.ProhibitedCommodities) > 0 {
		return fmt.Sprintf("lists %d prohibited goods, which the query did not ask for", len(s.ProhibitedCommodities))
	}
	for i, e := range s.MarketEntries {
		if strings.TrimSpace(e.Commodity) == "" {
			return fmt.Sprintf("market entry %d names no commodity", i)
		}
	}
	return ""
}

// describeRareGood writes f for an error, for example "Indi Bourbon, supply
// from 0, at most 200 credits".
func describeRareGood(f RareGoodFilter) string {
	name := f.Commodity
	if name == "" {
		name = "any rare good"
	}
	return fmt.Sprintf("%s, supply from %d%s", name, f.MinQuantity, atMostText(f.MaxPrice))
}

// atMostText writes a most to pay for an error, for example ", at most 200
// credits"; "" for none.
func atMostText(most *int) string {
	if most == nil {
		return ""
	}
	return fmt.Sprintf(", at most %d credits", *most)
}

// verifyShips returns why s's ship offers do not satisfy q's ships, or ""
// when they do: s sells every ship asked for within MaxShipPrice, offers no
// other, and its shipyard data lies inside the window.
func verifyShips(q StationQuery, s Station) string {
	for _, want := range q.Ships {
		if !slices.ContainsFunc(s.Ships, func(o ShipOffer) bool { return q.matchesShip(want, o) }) {
			return fmt.Sprintf("does not sell the ship %s%s", want, atMostText(q.MaxShipPrice))
		}
	}
	for _, o := range s.Ships {
		if !slices.Contains(q.Ships, o.Name) {
			return fmt.Sprintf("lists the ship %s, which the query did not ask for", o.Name)
		}
	}
	if w, ok := q.ShipyardWindow(); ok && !w.Contains(s.ShipyardUpdatedAt) {
		return outsideWindow("shipyard", s.ShipyardUpdatedAt, w)
	}
	return ""
}

// verifyModules returns why s's module offers do not satisfy q's module
// filters, or "" when they do: for every filter one offer matches its name,
// class, rating and price together, every offer matches some filter, and the
// outfitting data lies inside the window.
func verifyModules(q StationQuery, s Station) string {
	for _, f := range q.Modules {
		if !slices.ContainsFunc(s.Modules, f.Matches) {
			return fmt.Sprintf("does not sell the module %s", describeFilter(f))
		}
	}
	for _, o := range s.Modules {
		if !slices.ContainsFunc(q.Modules, func(f ModuleFilter) bool { return f.Matches(o) }) {
			return fmt.Sprintf("lists the module %s, which answers none of the query's filters", describeOffer(o))
		}
	}
	if w, ok := q.OutfittingWindow(); ok && !w.Contains(s.OutfittingUpdatedAt) {
		return outsideWindow("outfitting", s.OutfittingUpdatedAt, w)
	}
	return ""
}

// describeFilter writes f for an error, for example "Fuel Scoop, class 6,
// rating A" or "Fuel Scoop, any class, any rating, at most 200 credits".
func describeFilter(f ModuleFilter) string {
	class, rating := "any class", "any rating"
	if f.Class != nil {
		class = fmt.Sprintf("class %d", *f.Class)
	}
	if f.Rating != "" {
		rating = fmt.Sprintf("rating %s", f.Rating)
	}
	return fmt.Sprintf("%s, %s, %s%s", f.Name, class, rating, atMostText(f.MaxPrice))
}

// describeOffer writes o for an error, for example "Fuel Scoop, class 6,
// rating A".
func describeOffer(o ModuleOffer) string {
	return fmt.Sprintf("%s, class %d, rating %s", o.Name, o.Class, o.Rating)
}

func outsideWindow(what string, t time.Time, w TimeWindow) string {
	return fmt.Sprintf("%s data from %s is outside the window %s to %s",
		what, t.UTC().Format(time.RFC3339), w.From.Format(time.RFC3339), w.To.Format(time.RFC3339))
}

// verifyMarket returns why s's market does not satisfy q's market part, or
// "" when it does: its one offer for the commodity meets both the quantity
// and the price limit. q has a market part and its window.
func verifyMarket(q StationQuery, s Station) string {
	m := q.Market
	if s.Market == nil || s.Market.Commodity != m.Commodity {
		return fmt.Sprintf("has no offer for %s", m.Commodity)
	}
	if _, quantity := s.Market.For(m.Side); quantity < m.MinQuantity {
		what := "supply"
		if m.Side == SideSell {
			what = "demand"
		}
		return fmt.Sprintf("%s %d is below the minimum of %d", what, quantity, m.MinQuantity)
	}
	if !m.meetsPrice(*s.Market) {
		price, _ := s.Market.For(m.Side)
		if m.Side == SideSell {
			return fmt.Sprintf("the sell price %d is below the least of %d", price, *m.MinPrice)
		}
		return fmt.Sprintf("the buy price %d is not from %d to %d", price, MinPriceCR, *m.MaxPrice)
	}
	if w, _ := q.MarketWindow(); !w.Contains(s.MarketUpdatedAt) {
		return outsideWindow("market", s.MarketUpdatedAt, w)
	}
	return ""
}

// verifyStationOrder reports whether rows are in the order q asks for: by
// distance in its direction; by the price of the one offer each row has for q's
// commodity; or by what each row was sorted by, its SortValue (see
// verifySorted), which by quantity must be the quantity of that offer.
func verifyStationOrder(q StationQuery, rows []Station) error {
	distance := func(s Station) float64 { return s.DistanceLY }
	if !slices.Contains(StationSortsFor(q.Market != nil), q.Sort.By) {
		// Normalize admits no such order, so this is a bug in the caller, not
		// a breach by the source.
		return fmt.Errorf("search: no order check for the sort %q; was the query normalised?", q.Sort.By)
	}
	switch q.Sort.By {
	case SortDistance:
		return verifyDistanceOrder(rows, q.Sort.Direction, distance)
	case SortPrice:
		return verifyPriceOrder(q.Market.Side, q.Sort.Direction, rows)
	case SortQuantity:
		for i, s := range rows {
			_, quantity := s.Market.For(q.Market.Side)
			if v, ok := s.SortValue.Number(); !ok || v != float64(quantity) {
				return breach("row %d was sorted by quantity, by %s, and its offer has %d", i, s.SortValue, quantity)
			}
		}
	}
	return verifySorted(rows, string(q.Sort.By), q.Sort.Direction, distance, Station.sortValue)
}

// verifyPriceOrder reports whether rows are in the direction d of the price a
// player on side s sees. Every row has an offer for the commodity: verifyStation
// checked it. It is no order of verifySorted: a search by price asks for no
// second key, so rows of one price stand in any order of distance.
func verifyPriceOrder(s TradeSide, d SortDirection, rows []Station) error {
	price, lowest, highest := "buy price", "cheapest first", "dearest first"
	if s == SideSell {
		price, lowest, highest = "sell price", "worst-paying first", "best-paying first"
	}
	for i := 1; i < len(rows); i++ {
		a, _ := rows[i-1].Market.For(s)
		b, _ := rows[i].Market.For(s)
		if d == SortDescending && a < b {
			return breach("rows %d and %d are not in order of %s, %s: %d before %d", i-1, i, price, highest, a, b)
		}
		if d != SortDescending && a > b {
			return breach("rows %d and %d are not in order of %s, %s: %d before %d", i-1, i, price, lowest, a, b)
		}
	}
	return nil
}
