package searchtools

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// findShipsAndModulesName is the tool's name.
const findShipsAndModulesName = "find_ships_and_modules"

// findShipsAndModulesDescription is what the model reads to decide when and
// how to call the tool. Key words come first; it ends with one example call.
// The limits it states come from package search.
var findShipsAndModulesDescription = "Finds Elite Dangerous stations near a reference system whose shipyard sells given ships or whose outfitting sells given modules, nearest first by default, or by sort_by. " +
	fmt.Sprintf("Give at least one ship in ships or one module in modules, and at most %d ships and %d modules; ", search.MaxShips, search.MaxModules) +
	"with several, each row is one station that sells every one of them. " +
	"Names are matched against " + sourceName + "'s lists, " + namesMatchedIgnoring + ", so \"Python Mk II\" finds " + sourceName + "'s \"Python MkII\"; " + nameRefused + ". " +
	"Python and Python MkII are different ships. " +
	sourceName + " lists each model of frame shift drive under a name of its own: \"Frame Shift Drive\" is the plain one, \"Frame Shift Drive (SCO)\" is the one with supercruise overcharge, " +
	"and \"Mk II Supercharge Optimised Frame Shift Drive (SCO)\" is a third model. " +
	"A search for one model never finds another, so search once for each model the user may mean. " +
	"Name a module by " + sourceName + "'s name in full: an abbreviation such as FSD is refused with the names to choose from. " +
	fmt.Sprintf("A module's class, from %d to %d, and its rating, from %s to %s, are optional, as is a price limit; when given, one offer must match the name, the class, the rating and the price together. ",
		search.MinModuleClass, search.MaxModuleClass, firstRating(), lastRating()) +
	fmt.Sprintf("A row lists the station's offer for each ship asked for, and at most %d module offers that answer the search, best first, with at least one for each module asked for; ", search.MaxModuleOffers) +
	"modules_omitted counts the offers left out. Prices are in credits; a price " + sourceName + " does not give is left out, and an offer without one meets no price limit. " +
	"Armour is sold once per ship and a weapon once per mount, so such an offer gives its ship or mount; the search does not narrow armour by ship, so check an armour offer's ship before quoting its price. " +
	"Shipyard and outfitting data older than max_age_days is never shown, so an empty answer can mean only that no recent data was reported. " +
	"The data comes from " + sourceName + " and is reported by players: each row gives shipyard_updated_at and shipyard_age_days when ships were asked for, " +
	"and outfitting_updated_at and outfitting_age_days when modules were, and an answer should say how old its data is. " +
	ageUnknownSentence +
	stationFiltersSentence +
	"Fleet carriers are left out unless include_fleet_carriers is true, and carriers move; Odyssey on-foot settlements are not searched. " +
	carrierAccessSentence +
	referenceSystemOnlySentence +
	referenceSystemSentence +
	"Results come in pages of at most limit rows; next_page, when present, is the page to ask for next.\n" +
	`Example: {"reference_system": "Deciat", "modules": [{"name": "Frame Shift Drive", "class": 5, "rating": "A"}]}`

// firstRating and lastRating are the ends of the closed set of ratings, for
// the description.
func firstRating() search.ModuleRating { return search.AllModuleRatings()[0] }

func lastRating() search.ModuleRating {
	r := search.AllModuleRatings()
	return r[len(r)-1]
}

// neitherShipsNorModules is the error a call with no ship and no module
// gets. The rule is this tool's: a station query with neither is valid, and
// find_stations makes one on every call.
const neitherShipsNorModules = "The call names no ship and no module, so there is nothing to search for. " +
	"Give at least one ship name in ships or one module in modules, and call again. " +
	"To find stations that have a shipyard or outfitting at all, use find_stations with its services."

// findShipsAndModulesInput is the tool's arguments: the shared station
// arguments, without the settlements switch, the shared station filters, the
// shared order, and what the station must sell. max_age_days has no schema
// default, so that a call that leaves it out can be told the age the search
// took (ageLimitOf): the SDK would fill one in before the handler runs.
type findShipsAndModulesInput struct {
	stationArgs
	stationFilterArgs
	stationSortArgs
	Ships []string `json:"ships,omitempty" jsonschema:"Ships the station's shipyard must sell; it must sell every one. Each name is matched against Spansh's ship names, ignoring case, spaces and punctuation, for example Python Mk II."`
	// MaxShipPriceCR is one limit for every ship of the call: Ships stays a
	// list of names. A pointer, so that a given 0 is refused and never read
	// as no limit; so are the other price limits.
	MaxShipPriceCR *int        `json:"max_ship_price_cr,omitempty" jsonschema:"The most to pay for a ship, in credits: one limit, which the station's offer for each ship in ships must meet. An offer for which Spansh gives no price does not meet it. Refused without ships. No limit when absent."`
	Modules        []moduleArg `json:"modules,omitempty" jsonschema:"Modules the station's outfitting must sell; it must sell every one."`
	MaxAgeDays     int         `json:"max_age_days,omitempty" jsonschema:"How old the shipyard or outfitting data may be, in days. Older data is never shown. Left out, it is 30."`
}

// moduleArg is one module a station must sell.
type moduleArg struct {
	Name       string              `json:"name" jsonschema:"The module's name, matched against Spansh's module names, ignoring case, spaces and punctuation, for example Frame Shift Drive. Give Spansh's name in full: an abbreviation such as FSD is refused."`
	Class      *int                `json:"class,omitempty" jsonschema:"The module's class. Any class when absent."`
	Rating     search.ModuleRating `json:"rating,omitempty" jsonschema:"The module's rating, A being the best. Any rating when absent."`
	MaxPriceCR *int                `json:"max_price_cr,omitempty" jsonschema:"The most to pay for the module, in credits. The offer that meets it must have the name, the class and the rating asked for too. An offer for which Spansh gives no price does not meet it. No limit when absent."`
}

// findShipsAndModulesOutput is the tool's answer.
type findShipsAndModulesOutput struct {
	ReferenceSystem string `json:"reference_system" jsonschema:"The canonical name of the system the search measured distance from."`
	playerLocation
	Stations []shipsModulesRow `json:"stations" jsonschema:"The stations found, in the order asked for. Empty when nothing matched, or when carrier_docking_access left out every station of the page."`
	ageLimitOut
	unmappedWarnings
	pageInfo
}

// shipsModulesRow is one station that sells what was asked for. It carries
// names and no ids. Its ship part is present only when ships were asked for,
// and its module part only when modules were; matchedOut only what the call's
// filters matched the station on.
type shipsModulesRow struct {
	stationBase
	matchedOut
	visitsOut
	sortValueOut
	Ships               []shipOfferOut   `json:"ships,omitempty" jsonschema:"The station's offer for each ship asked for, in the order asked. Absent when no ship was asked for."`
	ShipyardUpdatedAt   string           `json:"shipyard_updated_at,omitempty" jsonschema:"When the station's shipyard data was last reported, in UTC (RFC 3339). Absent when no ship was asked for."`
	ShipyardAgeDays     *int64           `json:"shipyard_age_days,omitempty" jsonschema:"Whole days since shipyard_updated_at. Absent when no ship was asked for, and when shipyard_updated_at lies more than five minutes in the future: the age is then unknown."`
	Modules             []moduleOfferOut `json:"modules,omitempty" jsonschema:"The station's offers that answer the modules asked for, best first, at least one for each. Absent when no module was asked for."`
	ModulesOmitted      int              `json:"modules_omitted,omitempty" jsonschema:"How many more of the station's offers answer the modules asked for, left out to keep the answer short. Absent when none was left out."`
	OutfittingUpdatedAt string           `json:"outfitting_updated_at,omitempty" jsonschema:"When the station's outfitting data was last reported, in UTC (RFC 3339). Absent when no module was asked for."`
	OutfittingAgeDays   *int64           `json:"outfitting_age_days,omitempty" jsonschema:"Whole days since outfitting_updated_at. Absent when no module was asked for, and when outfitting_updated_at lies more than five minutes in the future: the age is then unknown."`
}

// shipOfferOut is a ship a station sells.
type shipOfferOut struct {
	Name    string `json:"name" jsonschema:"Spansh's name for the ship."`
	PriceCR *int   `json:"price_cr,omitempty" jsonschema:"The price in credits. Absent when Spansh gives none."`
}

// moduleOfferOut is a module a station sells.
type moduleOfferOut struct {
	Name    string              `json:"name" jsonschema:"Spansh's name for the module."`
	Class   int                 `json:"class" jsonschema:"The module's class."`
	Rating  search.ModuleRating `json:"rating" jsonschema:"The module's rating, A being the best."`
	PriceCR *int                `json:"price_cr,omitempty" jsonschema:"The price in credits. Absent when Spansh gives none."`
	Ship    string              `json:"ship,omitempty" jsonschema:"The ship this armour fits; armour is sold once per ship. Absent for any other module."`
	Mount   string              `json:"mount,omitempty" jsonschema:"The weapon's mount, such as Fixed, Gimbal or Turret; a weapon is sold once per mount. Absent for any other module."`
}

// shipsModulesQueryFields maps each StationQuery and ModuleFilter field
// find_ships_and_modules sets, by the name an InvalidQueryError gives it, to
// the property that sets it, for error wording. A module filter's fields are
// named as the Props keys name them, by the list and the item property.
var shipsModulesQueryFields = with(stationArgFields, stationFilterFields, stationSortFields, map[string]string{
	"Ships":            "ships",
	"MaxShipPrice":     "max_ship_price_cr",
	"Modules":          "modules",
	"Modules.Name":     "modules.name",
	"Modules.Class":    "modules.class",
	"Modules.Rating":   "modules.rating",
	"Modules.MaxPrice": "modules.max_price_cr",
	"MaxAgeDays":       "max_age_days",
})

// shipsModulesWarnings is what find_ships_and_modules' warnings say that is
// its own.
var shipsModulesWarnings = stationFilterWarnings(shipsModulesQueryFields)

// findShipsAndModulesDef returns the tool's Def. Every enum list, limit and
// default comes from package search. max_age_days has no default here
// (findShipsAndModulesInput): its text states the one Normalize applies.
func findShipsAndModulesDef() toolkit.Def {
	maxAge := float64(search.MaxAgeDaysLimit)
	maxShips, maxModules := search.MaxShips, search.MaxModules
	minClass, maxClass := float64(search.MinModuleClass), float64(search.MaxModuleClass)
	return toolkit.Def{
		Name:        findShipsAndModulesName,
		Description: findShipsAndModulesDescription,
		OpenWorld:   true,
		Props: with(stationArgProps(), stationFilterProps(), sortArgProps(search.StationSortsFor(false)), map[string]toolkit.Prop{
			"ships":                {MaxItems: &maxShips},
			"max_ship_price_cr":    priceProp(),
			"modules":              {MaxItems: &maxModules},
			"modules.class":        {Min: &minClass, Max: &maxClass},
			"modules.rating":       {Enum: strs(search.AllModuleRatings())},
			"modules.max_price_cr": priceProp(),
			"max_age_days":         {Min: &floorAgeDays, Max: &maxAge},
		}),
	}
}

func addFindShipsAndModules(s *mcp.Server, svc Searcher, now func() time.Time, st starts) error {
	return toolkit.Add(s, findShipsAndModulesDef(), func(ctx context.Context, in findShipsAndModulesInput) (findShipsAndModulesOutput, error) {
		// Checked first: a call with nothing to search for reads nothing,
		// not even the player's system.
		if len(in.Ships) == 0 && len(in.Modules) == 0 {
			return findShipsAndModulesOutput{}, toolkit.UserError(neitherShipsNorModules)
		}
		// Then the rules of updated_after, and then the domain's.
		after, err := readUpdatedAfter(in.UpdatedAfter, now())
		if err != nil {
			return findShipsAndModulesOutput{}, err
		}
		unread := in
		unread.ReferenceSystem = orStandIn(in.ReferenceSystem)
		ref, from, err := checkedStart(ctx, st, shipsModulesQuery(unread, after), shipsModulesQueryFields, in.ReferenceSystem, referenceArg)
		if err != nil {
			return findShipsAndModulesOutput{}, err
		}
		in.ReferenceSystem = ref
		p, err := svc.Stations(ctx, shipsModulesQuery(in, after))
		if err != nil {
			return findShipsAndModulesOutput{}, from.toolError(err, shipsModulesQueryFields)
		}
		at := now()
		out, err := shipsModulesOutput(in, p, at)
		if err != nil {
			return findShipsAndModulesOutput{}, from.toolError(err, shipsModulesQueryFields)
		}
		out.playerLocation = from.reference(at)
		return out, nil
	})
}

// shipsModulesQuery maps the arguments to the domain query, field by field.
// Settlements stay left out: the tool has no switch for them. updatedAfter is
// the time updated_after was read as, the zero time for none.
func shipsModulesQuery(in findShipsAndModulesInput, updatedAfter time.Time) search.StationQuery {
	q := in.stationArgs.query()
	in.stationFilterArgs.apply(&q, updatedAfter)
	q.Ships = slices.Clone(in.Ships)
	q.MaxShipPrice = clonePtr(in.MaxShipPriceCR)
	for _, m := range in.Modules {
		q.Modules = append(q.Modules, search.ModuleFilter{Name: m.Name, Class: m.Class, Rating: m.Rating, MaxPrice: clonePtr(m.MaxPriceCR)})
	}
	q.MaxAgeDays = in.MaxAgeDays
	q.Sort = in.stationSortArgs.order()
	return q
}

// shipsModulesOutput maps a page to the answer, with a warning for each of the
// page's notes. now is the time ages are measured from. A row without an offer
// for the part asked for cannot come from search.Service, which verifies every
// row; it is an error.
func shipsModulesOutput(in findShipsAndModulesInput, p search.StationPage, now time.Time) (findShipsAndModulesOutput, error) {
	warnings, err := warningsOf(p.Unmapped, shipsModulesWarnings)
	if err != nil {
		return findShipsAndModulesOutput{}, err
	}
	out := findShipsAndModulesOutput{
		ReferenceSystem:  p.Reference.Name,
		Stations:         make([]shipsModulesRow, 0, len(p.Stations)), // never nil: nil encodes as null
		ageLimitOut:      ageLimitOf(in.MaxAgeDays, p),
		unmappedWarnings: unmappedWarnings{Warnings: warnings},
		pageInfo:         pageInfoOf(p, widenShipsAndModules(in), in.stationSortArgs.order()),
	}
	ships, modules := len(in.Ships) > 0, len(in.Modules) > 0
	for i, st := range p.Stations {
		switch {
		case ships && len(st.Ships) == 0:
			return findShipsAndModulesOutput{}, fmt.Errorf("searchtools: row %d (%q) of a ship search has no ship offer", i, st.Name)
		case modules && len(st.Modules) == 0:
			return findShipsAndModulesOutput{}, fmt.Errorf("searchtools: row %d (%q) of a module search has no module offer", i, st.Name)
		}
		out.Stations = append(out.Stations, shipsModulesRowOf(st, in, ships, modules, now))
	}
	return out, nil
}

// shipsModulesRowOf maps one station to a row, with its ship part when ships
// were asked for and its module part when modules were. in are the call's
// arguments, read for the filters the station was matched on.
func shipsModulesRowOf(st search.Station, in findShipsAndModulesInput, ships, modules bool, now time.Time) shipsModulesRow {
	row := shipsModulesRow{
		stationBase: stationBaseOf(st), matchedOut: in.matchedOn(st), visitsOut: visitsOf(st), sortValueOut: sortValueOf(st.SortValue),
	}
	if ships {
		for _, o := range st.Ships {
			row.Ships = append(row.Ships, shipOfferOut{Name: o.Name, PriceCR: clonePtr(o.Price)})
		}
		row.ShipyardUpdatedAt, row.ShipyardAgeDays = timestamp(st.ShipyardUpdatedAt), ageDays(st.ShipyardUpdatedAt, now)
	}
	if modules {
		for _, o := range st.Modules {
			row.Modules = append(row.Modules, moduleOfferOut{Name: o.Name, Class: o.Class, Rating: o.Rating, PriceCR: clonePtr(o.Price), Ship: o.Ship, Mount: o.Mount})
		}
		row.ModulesOmitted = st.ModulesOmitted
		row.OutfittingUpdatedAt, row.OutfittingAgeDays = timestamp(st.OutfittingUpdatedAt), ageDays(st.OutfittingUpdatedAt, now)
	}
	return row
}

// widenShipsAndModules lists what to change to widen a
// find_ships_and_modules search that found nothing. An absent value is the
// default. Settlements are never suggested: the tool does not search them.
func widenShipsAndModules(in findShipsAndModulesInput) []string {
	var own []string
	if in.MaxAgeDays < search.MaxAgeDaysLimit {
		own = append(own, fmt.Sprintf("raise max_age_days, up to %d, though older data may have changed", search.MaxAgeDaysLimit))
	}
	if len(in.Ships)+len(in.Modules) > 1 {
		own = append(own, "ask for fewer ships or modules, so that one station need not sell them all")
	}
	if slices.ContainsFunc(in.Modules, func(m moduleArg) bool { return m.Class != nil || m.Rating != "" }) {
		own = append(own, "leave out a module's class or rating")
	}
	if in.MaxShipPriceCR != nil {
		own = append(own, "raise max_ship_price_cr or leave it out")
	}
	if slices.ContainsFunc(in.Modules, func(m moduleArg) bool { return m.MaxPriceCR != nil }) {
		own = append(own, "raise a module's max_price_cr or leave it out")
	}
	own = append(own, in.stationFilterArgs.widen()...)
	return in.stationArgs.widen(own...)
}
