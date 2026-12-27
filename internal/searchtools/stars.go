package searchtools

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// findStarsName is the tool's name.
const findStarsName = "find_stars"

// findStarsDescription is what the model reads to decide when and how to
// call the tool. Key words come first; it ends with two example calls. The
// scoopable kinds it lists, in the text and in an example, come from package
// search, the one place that says which they are.
var findStarsDescription = "Finds Elite Dangerous stars near a reference system, nearest first or by sort_by, such as the hottest by surface_temperature_k or the most massive by solar_masses: " +
	"the nearest star of a given kind, such as a neutron star, a white dwarf or a black hole; stars a ship can scoop fuel from; " +
	"and the main star of each system, the one a ship arrives at. " +
	"A kind is a family of stars: a kind of one letter, such as g or m, is a spectral class with its giants and supergiants; " +
	"the others are kinds such as brown_dwarf, white_dwarf or neutron_star, and a kind can hold several of " + sourceName + "'s subtypes. " +
	"Several kinds mean a star of any of them; different properties must all hold. " +
	"A ship can scoop fuel from a star whose kind is " + orList(strs(search.ScoopableStarKinds())) +
	", so asking for those kinds finds scoopable stars, and each row says whether its star is scoopable. " +
	"carbon holds MS-type and S-type stars as well as C, CJ and CN stars; a row's subtype tells them apart, as it tells the classes of white dwarf apart. " +
	"main_star_only keeps only the star a ship arrives at when it jumps into a system. " +
	"It matters because another star of the same system can be tens of thousands of light seconds from where the ship arrives: ask for main stars when the star must be close at hand, such as one to scoop fuel from on a route. " +
	"star_name finds one star by its name, and spectral_class and luminosity_class narrow the search to a star's exact class, as a row gives it. " +
	"find_stars has no filter on rings or ring hotspots, and no row shows them: find_bodies filters on them and shows those asked about, and its results include stars, such as brown dwarfs with rings. " +
	"sort_by can still order stars by their rings. " +
	"Only stars that players have scanned are in the data, so an empty answer can mean only that no one has scanned a matching star yet. " +
	referenceSystemOnlySentence +
	"The data comes from " + sourceName + " and is reported by players: each row gives updated_at and age_days, and an answer should say how old its data is. " +
	ageUnknownSentence +
	referenceSystemSentence +
	"Results come in pages of at most limit rows; next_page, when present, is the page to ask for next.\n" +
	`Example: {"reference_system": "Sol", "kinds": ["neutron_star"], "main_star_only": true}` + "\n" +
	`Example: {"reference_system": "Barnard's Star", "max_distance_ly": 15, "kinds": ` + jsonList(strs(search.ScoopableStarKinds())) + `, "main_star_only": true}`

// findStarsInput is the tool's arguments.
type findStarsInput struct {
	originArgs
	// StarName is resolved by the service, whose lookup does not tell a star
	// from a planet.
	StarName string `json:"star_name,omitempty" jsonschema:"The full name of one star, for example LAWD 13 B. Matched against Spansh's body names ignoring case; an unknown name gets the closest names back. The name of a planet or a moon finds nothing here: find_bodies finds those."`
	// SpectralClass and LuminosityClass are names of Spansh's own, matched as
	// any such name is; their texts say what a class does not take in.
	SpectralClass   []string          `json:"spectral_class,omitempty" jsonschema:"Spectral classes, as a row's spectral_class gives them; the star must be of one of them. M alone finds only the few stars Spansh gives no digit for: ask kinds for every star of a letter from O to M, and name each class wanted here, such as M4 and M5. Each is matched against Spansh's spectral classes, ignoring case, spaces and punctuation; a name the list lacks is refused with names to choose from."`
	LuminosityClass []string          `json:"luminosity_class,omitempty" jsonschema:"Luminosity classes, as a row's luminosity_class gives them; the star must be of one of them. V does not take in Va, Vab, Vb and Vz: name each one wanted. Each is matched against Spansh's luminosity classes, ignoring case, spaces and punctuation; a name the list lacks is refused with names to choose from."`
	Kinds           []search.StarKind `json:"kinds,omitempty" jsonschema:"Kinds of star; the star must be one of them. Any star when absent."`
	MainStarOnly    bool              `json:"main_star_only,omitempty" jsonschema:"Only the star a ship arrives at when it jumps into the system, its main star."`
	MaxArrivalLS    float64           `json:"max_arrival_ls,omitempty" jsonschema:"Greatest distance of the star from the arrival star, in light seconds. No limit when absent."`
	// UpdatedAfter is read by the searches' one rule (readUpdatedAfter),
	// before the domain checks anything.
	UpdatedAfter string `json:"updated_after,omitempty" jsonschema:"Only stars whose record Spansh last updated at or after this time and no later than now, so a record dated in the future is left out. A row gives that time as updated_at. Give a time with its zone, for example 2026-12-09T07:00:00Z, or a date, for example 2026-12-09, read as the start of that day in UTC. A time later than now is refused."`
	starSortArgs
	pageArgs
}

// starKind is what a star search finds, for the envelope's wording. Its note
// is the one thing an empty star search always needs said.
var starKind = searchKind{
	one: "star", many: "stars",
	emptyNote: "Only stars that players have scanned are in the data, so a star no one has scanned yet cannot be found.",
}

// findStarsOutput is the tool's answer.
type findStarsOutput struct {
	ReferenceSystem string `json:"reference_system" jsonschema:"The canonical name of the system the search measured distance from."`
	playerLocation
	Stars []starRow `json:"stars" jsonschema:"The stars found, in the order asked for, nearest first when the call asks for none. Empty when nothing matched."`
	starPageInfo
}

// starPageInfo is the envelope of a star search: pageInfo, worded for stars.
type starPageInfo struct {
	Total int `json:"total" jsonschema:"How many stars matched."`
	pageNav
}

// starRow is one star in the answer. It carries names and no ids. Its kind
// and whether it is scoopable are absent together, when Spansh names a
// subtype this server does not know.
type starRow struct {
	Name            string          `json:"name"`
	System          string          `json:"system"`
	Kind            search.StarKind `json:"kind,omitempty" jsonschema:"The star's kind, as the input's kinds name it. Absent when Spansh names a subtype this server does not know."`
	Subtype         string          `json:"subtype" jsonschema:"Spansh's name for the kind of star, which says more than kind: for example White Dwarf (DA) Star or MS-type Star."`
	SpectralClass   string          `json:"spectral_class,omitempty" jsonschema:"Spansh's spectral class of the star, for example G2. Absent when Spansh gives none."`
	LuminosityClass string          `json:"luminosity_class,omitempty" jsonschema:"Spansh's luminosity class of the star, for example V. Absent when Spansh gives none."`
	MainStar        bool            `json:"main_star" jsonschema:"True when this is the star a ship arrives at when it jumps into the system."`
	Scoopable       *bool           `json:"scoopable,omitempty" jsonschema:"True when a ship can scoop fuel from the star. Absent when kind is."`
	DistanceLY      float64         `json:"distance_ly" jsonschema:"Distance from the reference system, in light years."`
	ArrivalLS       int64           `json:"arrival_ls" jsonschema:"Distance from the arrival star, in light seconds."`
	UpdatedAt       string          `json:"updated_at" jsonschema:"When the star's data was last reported, in UTC (RFC 3339)."`
	AgeDays         *int64          `json:"age_days,omitempty" jsonschema:"Whole days since updated_at. Absent when updated_at lies more than five minutes in the future: the age is then unknown."`
	sortValueOut
}

// starQueryFields maps each StarQuery field find_stars sets, by its Go name,
// to the property that sets it, for error wording.
var starQueryFields = with(originArgFields, pageArgFields, updatedAfterFields, sortArgFields, sortNameFields, map[string]string{
	"StarName":          "star_name",
	"SpectralClasses":   "spectral_class",
	"LuminosityClasses": "luminosity_class",
	"Kinds":             "kinds",
	"MaxArrivalLS":      "max_arrival_ls",
})

// findStarsDef returns the tool's Def. Every enum list, limit and default
// comes from package search.
func findStarsDef() toolkit.Def {
	maxClasses := search.MaxStarClasses
	return toolkit.Def{
		Name:        findStarsName,
		Description: findStarsDescription,
		OpenWorld:   true,
		Props: with(originArgProps(), pageArgProps(), sortArgProps(search.AllStarOrders()), map[string]toolkit.Prop{
			"kinds":            {Enum: strs(search.AllStarKinds())},
			"spectral_class":   {MaxItems: &maxClasses},
			"luminosity_class": {MaxItems: &maxClasses},
			"main_star_only":   {Default: search.StarQuery{}.MainStarOnly},
			"max_arrival_ls":   {ExclusiveMin: &floorAboveZero},
		}),
	}
}

func addFindStars(s *mcp.Server, svc Searcher, now func() time.Time, st starts) error {
	return toolkit.Add(s, findStarsDef(), func(ctx context.Context, in findStarsInput) (findStarsOutput, error) {
		// The rules of updated_after come first, and then the domain's.
		after, err := readUpdatedAfter(in.UpdatedAfter, now())
		if err != nil {
			return findStarsOutput{}, err
		}
		unread := in
		unread.ReferenceSystem = orStandIn(in.ReferenceSystem)
		ref, from, err := checkedStart(ctx, st, starQuery(unread, after), starQueryFields, in.ReferenceSystem, referenceArg)
		if err != nil {
			return findStarsOutput{}, err
		}
		in.ReferenceSystem = ref
		p, err := svc.Stars(ctx, starQuery(in, after))
		if err != nil {
			return findStarsOutput{}, from.toolError(err, starQueryFields)
		}
		at := now()
		out := starsOutput(in, p, at)
		out.playerLocation = from.reference(at)
		return out, nil
	})
}

// starQuery maps the arguments to the domain query, field by field. Names
// are passed on as the caller wrote them; the service resolves them.
// updatedAfter is the time updated_after was read as, the zero time for none.
func starQuery(in findStarsInput, updatedAfter time.Time) search.StarQuery {
	return search.StarQuery{
		ReferenceSystem:     in.ReferenceSystem,
		MaxDistanceLY:       in.MaxDistanceLY,
		ReferenceSystemOnly: in.ReferenceSystemOnly,
		StarName:            in.StarName,
		SpectralClasses:     slices.Clone(in.SpectralClass),
		LuminosityClasses:   slices.Clone(in.LuminosityClass),
		Kinds:               slices.Clone(in.Kinds),
		MainStarOnly:        in.MainStarOnly,
		MaxArrivalLS:        in.MaxArrivalLS,
		UpdatedAfter:        updatedAfter,
		Sort:                in.starSortArgs.order(),
		Limit:               in.Limit,
		Page:                in.Page,
	}
}

// starsOutput maps a page to the answer. That nothing found has a value to sort
// by is the domain's to say, and is added to the hint. now is the time ages are
// measured from.
func starsOutput(in findStarsInput, p search.StarPage, now time.Time) findStarsOutput {
	f := pageFacts{
		reference: p.Reference.Name,
		total:     p.Total, totalIsCapped: p.TotalIsCapped,
		page: p.Page, limit: p.Limit,
		rows: len(p.Stars),
	}
	nav := f.nav(starKind, widenStars(in))
	if p.NoSortValueFound {
		nav.Hint = addHint(nav.Hint, noSortValueHint(orderWords(in.starSortArgs.order()), starKind))
	}
	out := findStarsOutput{
		ReferenceSystem: p.Reference.Name,
		Stars:           make([]starRow, 0, len(p.Stars)), // never nil: nil encodes as null
		starPageInfo:    starPageInfo{Total: p.Total, pageNav: nav},
	}
	for _, s := range p.Stars {
		out.Stars = append(out.Stars, starRowOf(s, now))
	}
	return out
}

// starRowOf maps one star to a row. Whether it is scoopable is read from its
// kind, through search, and is shown only when the kind is known. Its
// sort_value is the one place that shows most of what a star can be sorted by.
func starRowOf(s search.Star, now time.Time) starRow {
	row := starRow{
		Name:            s.Name,
		System:          s.SystemName,
		Kind:            s.Kind,
		Subtype:         s.Subtype,
		SpectralClass:   s.SpectralClass,
		LuminosityClass: s.LuminosityClass,
		MainStar:        s.MainStar,
		DistanceLY:      round2(s.DistanceLY),
		ArrivalLS:       int64(math.Round(s.ArrivalLS)),
		UpdatedAt:       timestamp(s.UpdatedAt),
		AgeDays:         ageDays(s.UpdatedAt, now),
		sortValueOut:    sortValueOf(s.SortValue),
	}
	if s.Kind != "" {
		scoopable := s.Kind.Scoopable()
		row.Scoopable = &scoopable
	}
	return row
}

// widenStars lists what to change to widen a find_stars search that found
// nothing.
func widenStars(in findStarsInput) []string {
	widen := in.originArgs.widen()
	if strings.TrimSpace(in.StarName) != "" {
		widen = append(widen, "leave star_name out, or, if it is the name of a planet or a moon, give it to find_bodies as body_name")
	}
	if in.MaxArrivalLS > 0 {
		widen = append(widen, "raise max_arrival_ls or leave it out")
	}
	widen = append(widen, widenClasses("spectral_class", in.SpectralClass)...)
	widen = append(widen, widenClasses("luminosity_class", in.LuminosityClass)...)
	if narrows(in.Kinds, search.AllStarKinds()) {
		widen = append(widen, "allow more kinds or leave them out")
	}
	if in.MainStarOnly {
		widen = append(widen, "set main_star_only to false, if a star that is not its system's main star will do")
	}
	return append(widen, widenUpdatedAfter(in.UpdatedAfter)...)
}

// widenClasses is what a hint suggests for classes, the values given of arg, a
// star's spectral or luminosity class: more of them only when the call may give
// more. Nothing for none.
func widenClasses(arg string, classes []string) []string {
	switch {
	case len(classes) == 0:
		return nil
	case len(classes) >= search.MaxStarClasses:
		return []string{"leave " + arg + " out"}
	}
	return []string{fmt.Sprintf("allow more %s values or leave %s out", arg, arg)}
}

// orList writes vs as a list of choices in prose: "a, b or c".
func orList(vs []string) string {
	if len(vs) < 2 {
		return strings.Join(vs, "")
	}
	return strings.Join(vs[:len(vs)-1], ", ") + " or " + vs[len(vs)-1]
}

// jsonList writes vs as a JSON list of strings, for an example call.
func jsonList(vs []string) string {
	b, _ := json.Marshal(vs) // a list of strings always encodes
	return string(b)
}
