package searchtools

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// findBodiesName is the tool's name.
const findBodiesName = "find_bodies"

// findBodiesDescription is what the model reads to decide when and how to
// call the tool. Key words come first; it ends with two example calls. The
// limits it states come from package search.
var findBodiesDescription = "Finds Elite Dangerous planets, moons and stars near a reference system, nearest first or by sort_by, such as the highest share of a material or the strongest gravity: " +
	"landable bodies with a raw material at a given share of the surface, and bodies by surface signals such as biological or geological ones, " +
	"genera of organic life, ring hotspots of a mineral such as Painite, ring type, kind of body such as an Earth-like world, volcanism or atmosphere. " +
	"Only bodies that players have scanned are in the data, so an empty answer can mean only that no one has scanned a matching body yet. " +
	"Only bodies that can be landed on have material shares. " +
	"Stars are bodies too, and are in the results unless a filter leaves them out: giving landable, true or false, a gravity limit, any material or any surface signal leaves stars out. " +
	"Asking for any volcanism, No volcanism included, leaves stars out as well, and so does asking for atmospheres, unless No atmosphere is among them, because that is every star's atmosphere. " +
	"A moon is a Planet. " +
	"body_name finds one body by its name. " +
	"To find stars by kind, or a system's main star, use find_stars; ring and hotspot searches here include stars, such as brown dwarfs with rings. " +
	fmt.Sprintf("Give at most %d materials and at most %d ring hotspot minerals; ", search.MaxMaterials, search.MaxHotspots) +
	"with several materials, signals or minerals, each row is a body that has every one of them. " +
	"Hotspots belong to a body's rings, and a hotspot's min_count must be met in one ring: hotspots in two rings are not added together. " +
	"A kind of volcanism can come in up to three strengths, each a name of its own, such as Minor Water Geysers, Water Geysers and Major Water Geysers, so name each strength wanted; No volcanism is a value too. " +
	"About half of all bodies have no volcanism recorded, and a volcanism search never finds them. " +
	"An atmosphere's name can carry a prefix, as Thin Ammonia and Thick Ammonia do beside Ammonia; " +
	"a body that can be landed on has No atmosphere or a thin one, whose name starts with Thin or Hot thin. " +
	systemPowerplaySentence +
	"Material, mineral, subtype, volcanism and atmosphere names are matched against " + sourceName + "'s lists, " + namesMatchedIgnoring + "; " + nameRefused + ". " +
	"A row lists only the materials asked for, and its genera only when genera or biological signals were asked for. " +
	fmt.Sprintf("When rings or hotspots were asked about, it lists at most %d rings that answer the search; rings_omitted counts the others. ", search.MaxRings) +
	referenceSystemOnlySentence +
	"The data comes from " + sourceName + " and is reported by players: each row gives updated_at and age_days, and an answer should say how old its data is. " +
	ageUnknownSentence +
	referenceSystemSentence +
	"Results come in pages of at most limit rows; next_page, when present, is the page to ask for next.\n" +
	`Example: {"reference_system": "Sol", "max_distance_ly": 50, "landable": true, "materials": [{"name": "Polonium", "min_percent": 1}]}` + "\n" +
	`Example: {"reference_system": "Sol", "ring_hotspots": [{"mineral": "Painite", "min_count": 2}]}`

// systemPowerplaySentence is the description's one sentence on the two
// filters on the Powerplay of a body's system; their arguments' texts say
// the rest.
const systemPowerplaySentence = "system_power_state keeps the search to bodies in systems of a given Powerplay state, " +
	"and system_controlling_power to those in systems a given Power controls. "

// findBodiesInput is the tool's arguments.
type findBodiesInput struct {
	originArgs
	// BodyName is resolved by the service, which looks the name up.
	BodyName string `json:"body_name,omitempty" jsonschema:"The full name of one body, a planet, a moon or a star, for example Shinrarta Dezhra A 1. Matched against Spansh's body names ignoring case; an unknown name gets the closest names back."`
	// BodyType is one word, since both together are no filter.
	BodyType     search.BodyType   `json:"body_type,omitempty" jsonschema:"The type of body. A moon is a planet here, as Spansh has it."`
	Landable     *bool             `json:"landable,omitempty" jsonschema:"true for bodies that can be landed on, false for planets and moons that cannot. Either when absent. Stars are left out whenever this is given."`
	Subtypes     []string          `json:"subtypes,omitempty" jsonschema:"Kinds of body; the body must be one of them. Each is matched against Spansh's names, ignoring case, spaces and punctuation, for example Earth-like world or High metal content world."`
	Materials    []materialArg     `json:"materials,omitempty" jsonschema:"Raw materials the body's surface must hold; it must hold every one. Only landable bodies have material shares."`
	Signals      []signalArg       `json:"signals,omitempty" jsonschema:"Kinds of surface signal the body must have; it must have every one."`
	Genera       []search.Genus    `json:"genera,omitempty" jsonschema:"Genera of organic life; several mean any: the body must have one of them. Each is a genus's English name as exobiology_log gives it, in lower case with _ for a space, for example bacterium for Bacterium and brain_trees for Brain Trees; the server sends Spansh its own name for each. Radicoida is not among them: Spansh's list of genera has no name for it. A search by genus finds only bodies whose genera players have reported to Spansh, and never a body with no genera reported."`
	RingHotspots []hotspotArg      `json:"ring_hotspots,omitempty" jsonschema:"Minerals the body's rings must have hotspots of; it must have every one. Each mineral's min_count must be met in one ring."`
	RingTypes    []search.RingType `json:"ring_types,omitempty" jsonschema:"Types of ring; the body must have a ring of one of them. Without ring_hotspots, each ring a row lists shows its hotspots, the most numerous kinds first."`
	MaxGravityG  float64           `json:"max_gravity_g,omitempty" jsonschema:"Greatest surface gravity, in g. No limit when absent."`
	MaxArrivalLS float64           `json:"max_arrival_ls,omitempty" jsonschema:"Greatest distance of the body from the arrival star, in light seconds. No limit when absent."`
	Volcanism    []string          `json:"volcanism,omitempty" jsonschema:"Kinds of volcanism; the body must have one of them. Each is matched against Spansh's names, ignoring case, spaces and punctuation, for example Major Water Geysers or No volcanism."`
	Atmospheres  []string          `json:"atmospheres,omitempty" jsonschema:"Kinds of atmosphere; the body must have one of them. Each is matched against Spansh's names, ignoring case, spaces and punctuation, for example No atmosphere or Thin Ammonia."`

	// The Powerplay of the body's system.
	SystemPowerState       []search.PowerState `json:"system_power_state,omitempty" jsonschema:"Powerplay states of the body's system; the system must be in one of them. Not a faction's state."`
	SystemControllingPower []string            `json:"system_controlling_power,omitempty" jsonschema:"Powers; one of them must be the Power Spansh names as controlling the body's system. Each is matched against Spansh's Power names, ignoring case, spaces and punctuation, for example Jerome Archer. Spansh has been seen to name a controlling Power for some systems in the unoccupied Powerplay state too; give system_power_state without unoccupied to leave those out. A body's row carries no list of the Powers present in its system, so find_systems with powers is the search for the systems where a Power is present without control."`
	// UpdatedAfter is read by the searches' one rule (readUpdatedAfter),
	// before the domain checks anything.
	UpdatedAfter string `json:"updated_after,omitempty" jsonschema:"Only bodies whose record Spansh last updated at or after this time and no later than now, so a record dated in the future is left out. A row gives that time as updated_at. Give a time with its zone, for example 2026-12-09T07:00:00Z, or a date, for example 2026-12-09, read as the start of that day in UTC. A time later than now is refused."`
	bodySortArgs
	pageArgs
}

// materialArg is one raw material a body's surface must hold.
type materialArg struct {
	Name       string  `json:"name" jsonschema:"The material's name, matched against Spansh's raw materials, ignoring case, spaces and punctuation, for example Polonium."`
	MinPercent float64 `json:"min_percent,omitempty" jsonschema:"Least share of the surface, in percent. When absent, any share."`
}

// signalArg is one kind of surface signal a body must have.
type signalArg struct {
	Kind     search.BodySignal `json:"kind" jsonschema:"The kind of signal."`
	MinCount int               `json:"min_count,omitempty" jsonschema:"Least number of signals of this kind."`
}

// hotspotArg is one mineral a body's rings must have hotspots of.
type hotspotArg struct {
	Mineral  string `json:"mineral" jsonschema:"The mineral's name, matched against Spansh's ring hotspot minerals, ignoring case, spaces and punctuation, for example Painite or Low Temperature Diamonds."`
	MinCount int    `json:"min_count,omitempty" jsonschema:"Least number of hotspots of this mineral in one ring."`
}

// bodyKind is what a body search finds, for the envelope's wording. Its
// note is the one thing an empty body search always needs said.
var bodyKind = searchKind{
	one: "body", many: "bodies",
	emptyNote: "Only bodies that players have scanned are in the data, so a body no one has scanned yet cannot be found.",
}

// findBodiesOutput is the tool's answer.
type findBodiesOutput struct {
	ReferenceSystem string `json:"reference_system" jsonschema:"The canonical name of the system the search measured distance from."`
	playerLocation
	Bodies []bodyRow `json:"bodies" jsonschema:"The bodies found, in the order asked for, nearest first when the call asks for none. Empty when nothing matched."`
	unmappedWarnings
	bodyPageInfo
}

// bodyPageInfo is the envelope of a body search: pageInfo, worded for
// bodies.
type bodyPageInfo struct {
	Total int `json:"total" jsonschema:"How many bodies matched."`
	pageNav
}

// bodyRow is one body in the answer. It carries names and no ids. Its
// materials are present only when materials were asked for, its rings only
// when rings or hotspots were, and its genera only when the query reads
// genera (search.BodyQuery.ReadsGenera) and the source lists some.
type bodyRow struct {
	Name         string         `json:"name"`
	System       string         `json:"system"`
	Type         string         `json:"type" jsonschema:"Spansh's name for the kind of body: Planet or Star."`
	Subtype      string         `json:"subtype" jsonschema:"Spansh's name for the kind of planet or star, for example Earth-like world."`
	DistanceLY   float64        `json:"distance_ly" jsonschema:"Distance from the reference system, in light years."`
	ArrivalLS    int64          `json:"arrival_ls" jsonschema:"Distance from the arrival star, in light seconds."`
	Landable     bool           `json:"landable" jsonschema:"True when the body can be landed on."`
	GravityG     *float64       `json:"gravity_g,omitempty" jsonschema:"Surface gravity in g. Absent when Spansh gives none."`
	Volcanism    string         `json:"volcanism,omitempty" jsonschema:"Spansh's name for the body's volcanism, for example Minor Water Geysers or No volcanism. Absent when Spansh has none recorded."`
	Atmosphere   string         `json:"atmosphere,omitempty" jsonschema:"Spansh's name for the body's atmosphere, for example Thin Ammonia or No atmosphere. Absent when Spansh gives none."`
	Materials    []shareOut     `json:"materials,omitempty" jsonschema:"The body's share of each material asked for, in alphabetical order. Absent when no material was asked for."`
	Signals      []signalOut    `json:"signals,omitempty" jsonschema:"The body's surface signals of each kind the input's signals can name. Absent when Spansh lists none of those kinds; it can still list others."`
	Genera       []search.Genus `json:"genera,omitempty" jsonschema:"The body's genera of organic life that Spansh lists, each by its name in the input's genera. Present only when the search asked for genera or for biological signals, and Spansh lists a genus this server knows for the body."`
	Rings        []ringOut      `json:"rings,omitempty" jsonschema:"The body's rings that answer the search. Absent when neither ring types nor hotspots were asked for, whatever the search sorts by."`
	RingsOmitted int            `json:"rings_omitted,omitempty" jsonschema:"How many more of the body's rings answer the search, left out to keep the answer short. Absent when none was left out."`
	UpdatedAt    string         `json:"updated_at" jsonschema:"When the body's data was last reported, in UTC (RFC 3339)."`
	AgeDays      *int64         `json:"age_days,omitempty" jsonschema:"Whole days since updated_at. Absent when updated_at lies more than five minutes in the future: the age is then unknown."`

	// The Powerplay of the body's system, shown whether or not it was asked
	// about.
	SystemPowerState       search.PowerState `json:"system_power_state,omitempty" jsonschema:"The Powerplay state of the body's system, as the input's system_power_state names it. Absent when Spansh gives none, or gives a state this server does not know."`
	SystemControllingPower string            `json:"system_controlling_power,omitempty" jsonschema:"Spansh's name for the Power that controls the body's system, as its record of the system gives it; Spansh has been seen to name one for some systems in the unoccupied state too. Absent when Spansh gives none."`
	sortValueOut
}

// shareOut is the share of a body's surface one raw material makes up.
type shareOut struct {
	Name    string  `json:"name" jsonschema:"Spansh's name for the material."`
	Percent float64 `json:"percent" jsonschema:"The share of the surface, in percent."`
}

// signalOut is how many surface signals of one kind a body has.
type signalOut struct {
	Kind  search.BodySignal `json:"kind" jsonschema:"The kind of signal, as the input's signals name it."`
	Count int               `json:"count"`
}

// ringOut is one of a body's rings. What it lists of its hotspots depends on
// whether the call named minerals, and is the service's to say
// (search.Ring.HotspotsOmitted); the texts say both cases.
type ringOut struct {
	Name            string            `json:"name"`
	Type            search.RingType   `json:"type,omitempty" jsonschema:"The type of ring, as the input's ring_types name it. Absent when Spansh names a type this server does not know."`
	Hotspots        []hotspotCountOut `json:"hotspots,omitempty" jsonschema:"With ring_hotspots: the ring's hotspots of the minerals asked for and of no other; absent when Spansh lists none of those for the ring, which can have others. Without ring_hotspots: the ring's hotspots, at most 4 kinds, the most numerous first; absent when Spansh lists none at all for the ring, which does not mean that the ring has none."`
	HotspotsOmitted int               `json:"hotspots_omitted,omitempty" jsonschema:"How many more kinds of hotspot Spansh lists for the ring, left out to keep the answer short. Absent when none was left out. Not given with ring_hotspots, when the ring can have kinds that hotspots does not list."`
}

// hotspotCountOut is how many hotspots of one mineral a ring has.
type hotspotCountOut struct {
	Mineral string `json:"mineral" jsonschema:"Spansh's name for the mineral."`
	Count   int    `json:"count"`
}

// bodyQueryFields maps each BodyQuery field find_bodies sets, by the name an
// InvalidQueryError gives it, to the property that sets it, for error
// wording. A filter's fields are named as the Props keys name them, by the
// list and the item property; the Go field Hotspots is the property
// ring_hotspots.
var bodyQueryFields = with(originArgFields, pageArgFields, updatedAfterFields, sortArgFields, sortNameFields, map[string]string{
	"BodyName":             "body_name",
	"BodyType":             "body_type",
	"Landable":             "landable",
	"Subtypes":             "subtypes",
	"Materials":            "materials",
	"Materials.Name":       "materials.name",
	"Materials.MinPercent": "materials.min_percent",
	"Signals.Kind":         "signals.kind",
	"Signals.MinCount":     "signals.min_count",
	"Genera":               "genera",
	"Hotspots":             "ring_hotspots",
	"Hotspots.Mineral":     "ring_hotspots.mineral",
	"Hotspots.MinCount":    "ring_hotspots.min_count",
	"RingTypes":            "ring_types",
	"MaxGravityG":          "max_gravity_g",
	"MaxArrivalLS":         "max_arrival_ls",
	"Volcanism":            "volcanism",
	"Atmospheres":          "atmospheres",

	"SystemPowerStates":       "system_power_state",
	"SystemControllingPowers": "system_controlling_power",
})

// bodyWarnings is what find_bodies' warnings say that is its own.
var bodyWarnings = warningWords{
	subject: "bodies whose system has such a value",
	args:    bodyQueryFields,
	rows:    map[string]string{"SystemPowerStates": rowsShowNo("system_power_state")},
}

// The floors of find_bodies' own numeric properties, each a bound Normalize
// already implies: it reads a count of 0 as the default and rejects a
// negative share.
var (
	floorCount   = 1.0
	floorPercent = 0.0
)

// findBodiesDef returns the tool's Def. Every enum list, limit and default
// comes from package search.
func findBodiesDef() toolkit.Def {
	maxMaterials, maxHotspots, maxGenera := search.MaxMaterials, search.MaxHotspots, search.MaxGenera
	maxPercent := float64(search.MaxMaterialPercent)
	return toolkit.Def{
		Name:        findBodiesName,
		Description: findBodiesDescription,
		OpenWorld:   true,
		Props: with(originArgProps(), pageArgProps(), sortArgProps(search.AllBodyOrders()), map[string]toolkit.Prop{
			"body_type":               {Enum: strs(search.AllBodyTypes())},
			"materials":               {MaxItems: &maxMaterials},
			"materials.min_percent":   {Min: &floorPercent, Max: &maxPercent, Default: search.MaterialFilter{}.MinPercent},
			"signals.kind":            {Enum: strs(search.AllBodySignals())},
			"signals.min_count":       {Min: &floorCount, Default: search.DefaultMinCount},
			"genera":                  {Enum: strs(search.AllGenera()), MaxItems: &maxGenera},
			"ring_hotspots":           {MaxItems: &maxHotspots},
			"ring_hotspots.min_count": {Min: &floorCount, Default: search.DefaultMinCount},
			"ring_types":              {Enum: strs(search.AllRingTypes())},
			"system_power_state":      {Enum: strs(search.AllPowerStates())},
			"max_gravity_g":           {ExclusiveMin: &floorAboveZero},
			"max_arrival_ls":          {ExclusiveMin: &floorAboveZero},
		}),
	}
}

func addFindBodies(s *mcp.Server, svc Searcher, now func() time.Time, st starts) error {
	return toolkit.Add(s, findBodiesDef(), func(ctx context.Context, in findBodiesInput) (findBodiesOutput, error) {
		// The rules of updated_after come first, and then the domain's.
		after, err := readUpdatedAfter(in.UpdatedAfter, now())
		if err != nil {
			return findBodiesOutput{}, err
		}
		unread := in
		unread.ReferenceSystem = orStandIn(in.ReferenceSystem)
		ref, from, err := checkedStart(ctx, st, bodyQuery(unread, after), bodyQueryFields, in.ReferenceSystem, referenceArg)
		if err != nil {
			return findBodiesOutput{}, err
		}
		in.ReferenceSystem = ref
		p, err := svc.Bodies(ctx, bodyQuery(in, after))
		if err != nil {
			return findBodiesOutput{}, from.toolError(err, bodyQueryFields)
		}
		at := now()
		out, err := bodiesOutput(in, p, at)
		if err != nil {
			return findBodiesOutput{}, from.toolError(err, bodyQueryFields)
		}
		out.playerLocation = from.reference(at)
		return out, nil
	})
}

// bodyQuery maps the arguments to the domain query, field by field. Names
// are passed on as the caller wrote them; the service resolves them.
// updatedAfter is the time updated_after was read as, the zero time for none.
func bodyQuery(in findBodiesInput, updatedAfter time.Time) search.BodyQuery {
	q := search.BodyQuery{
		ReferenceSystem:     in.ReferenceSystem,
		MaxDistanceLY:       in.MaxDistanceLY,
		ReferenceSystemOnly: in.ReferenceSystemOnly,
		BodyName:            in.BodyName,
		BodyType:            in.BodyType,
		Subtypes:            slices.Clone(in.Subtypes),
		RingTypes:           slices.Clone(in.RingTypes),
		Genera:              slices.Clone(in.Genera),
		MaxGravityG:         in.MaxGravityG,
		MaxArrivalLS:        in.MaxArrivalLS,
		Volcanism:           slices.Clone(in.Volcanism),
		Atmospheres:         slices.Clone(in.Atmospheres),
		UpdatedAfter:        updatedAfter,
		Sort:                in.bodySortArgs.order(),
		Limit:               in.Limit,
		Page:                in.Page,

		SystemPowerStates:       slices.Clone(in.SystemPowerState),
		SystemControllingPowers: slices.Clone(in.SystemControllingPower),
	}
	if in.Landable != nil {
		landable := *in.Landable
		q.Landable = &landable
	}
	for _, m := range in.Materials {
		q.Materials = append(q.Materials, search.MaterialFilter{Name: m.Name, MinPercent: m.MinPercent})
	}
	for _, s := range in.Signals {
		q.Signals = append(q.Signals, search.SignalFilter{Kind: s.Kind, MinCount: s.MinCount})
	}
	for _, h := range in.RingHotspots {
		q.Hotspots = append(q.Hotspots, search.HotspotFilter{Mineral: h.Mineral, MinCount: h.MinCount})
	}
	return q
}

// bodiesOutput maps a page to the answer, with a warning for each of the
// page's notes. That nothing found has a value to sort by is the domain's to
// say, and is added to the hint. now is the time ages are measured from. A row
// without a material when materials were asked for, without a ring when rings
// or hotspots were, or without a genus when genera were, cannot come from
// search.Service, which verifies every row; it is an error.
func bodiesOutput(in findBodiesInput, p search.BodyPage, now time.Time) (findBodiesOutput, error) {
	f := pageFacts{
		reference: p.Reference.Name,
		total:     p.Total, totalIsCapped: p.TotalIsCapped,
		page: p.Page, limit: p.Limit,
		rows: len(p.Bodies),
	}
	warnings, err := warningsOf(p.Unmapped, bodyWarnings)
	if err != nil {
		return findBodiesOutput{}, err
	}
	nav := f.nav(bodyKind, widenBodies(in))
	if p.NoSortValueFound {
		nav.Hint = addHint(nav.Hint, noSortValueHint(orderWords(in.bodySortArgs.order()), bodyKind))
	}
	out := findBodiesOutput{
		ReferenceSystem:  p.Reference.Name,
		Bodies:           make([]bodyRow, 0, len(p.Bodies)), // never nil: nil encodes as null
		unmappedWarnings: unmappedWarnings{Warnings: warnings},
		bodyPageInfo:     bodyPageInfo{Total: p.Total, pageNav: nav},
	}
	materials, rings := len(in.Materials) > 0, len(in.RingHotspots) > 0 || len(in.RingTypes) > 0
	genera := len(in.Genera) > 0
	var minimums []float64
	for _, m := range in.Materials {
		minimums = append(minimums, m.MinPercent)
	}
	for i, b := range p.Bodies {
		switch {
		case materials && len(b.Materials) == 0:
			return findBodiesOutput{}, fmt.Errorf("searchtools: row %d (%q) of a material search has no material", i, b.Name)
		case rings && len(b.Rings) == 0:
			return findBodiesOutput{}, fmt.Errorf("searchtools: row %d (%q) of a ring search has no ring", i, b.Name)
		case genera && len(b.Genera) == 0:
			return findBodiesOutput{}, fmt.Errorf("searchtools: row %d (%q) of a genus search has no genus", i, b.Name)
		}
		out.Bodies = append(out.Bodies, bodyRowOf(b, materials, rings, minimums, in.MaxGravityG, now))
	}
	return out, nil
}

// bodyRowOf maps one body to a row, with its materials when materials were
// asked for and its rings when rings or hotspots were, whatever it was sorted
// by, which its sort_value shows. Its genera are the body's own, which the
// source gives only for a query that reads genera. minimums are the least
// shares asked for and maxGravity the gravity limit, 0 for none: a value is
// never rounded across a limit it meets.
func bodyRowOf(b search.Body, materials, rings bool, minimums []float64, maxGravity float64, now time.Time) bodyRow {
	row := bodyRow{
		Name:       b.Name,
		System:     b.SystemName,
		Type:       b.Type,
		Subtype:    b.Subtype,
		DistanceLY: round2(b.DistanceLY),
		ArrivalLS:  int64(math.Round(b.ArrivalLS)),
		Landable:   b.Landable,
		GravityG:   gravityOut(b.GravityG, maxGravity),
		Volcanism:  b.Volcanism,
		Atmosphere: b.Atmosphere,
		UpdatedAt:  timestamp(b.UpdatedAt),
		AgeDays:    ageDays(b.UpdatedAt, now),

		SystemPowerState:       b.SystemPowerState,
		SystemControllingPower: b.SystemControllingPower,

		sortValueOut: sortValueOf(b.SortValue),
	}
	if materials {
		for _, m := range b.Materials {
			row.Materials = append(row.Materials, shareOut{Name: m.Name, Percent: percentOut(m.Percent, minimums)})
		}
	}
	for _, s := range b.Signals {
		row.Signals = append(row.Signals, signalOut{Kind: s.Kind, Count: s.Count})
	}
	row.Genera = slices.Clone(b.Genera)
	if rings {
		for _, r := range b.Rings {
			ring := ringOut{Name: r.Name, Type: r.Type, HotspotsOmitted: r.HotspotsOmitted}
			for _, h := range r.Hotspots {
				ring.Hotspots = append(ring.Hotspots, hotspotCountOut{Mineral: h.Mineral, Count: h.Count})
			}
			row.Rings = append(row.Rings, ring)
		}
		row.RingsOmitted = b.RingsOmitted
	}
	return row
}

// percentOut is how a share is shown: to two decimals, unless that would
// show it below a minimum asked for that it meets. Then it is shown as it
// is, so that a share of 1.004 asked to be at least 1.004 never reads 1.00.
// The tool does not know which asked minimum is this material's, as the
// row has Spansh's spelling and the call the caller's; any one the share
// meets keeps it unrounded, which is never wrong.
func percentOut(share float64, minimums []float64) float64 {
	shown := round2(share)
	for _, m := range minimums {
		if shown < m && m <= share {
			return share
		}
	}
	return shown
}

// gravityOut is how a gravity is shown: nil when the source gives none, and
// otherwise to two decimals, unless that would show it above a limit it
// meets, maxGravity, 0 for none. Then it is shown as it is.
func gravityOut(g, maxGravity float64) *float64 {
	if g == 0 {
		return nil
	}
	shown := round2(g)
	if maxGravity > 0 && shown > maxGravity && g <= maxGravity {
		shown = g
	}
	return &shown
}

// widenBodies lists what to change to widen a find_bodies search that found
// nothing.
func widenBodies(in findBodiesInput) []string {
	widen := in.originArgs.widen()
	if strings.TrimSpace(in.BodyName) != "" {
		widen = append(widen, "leave body_name out")
	}
	if in.BodyType != "" {
		// Beside a filter that leaves stars out, star finds nothing.
		widen = append(widen, "leave body_type out")
	}
	if in.MaxArrivalLS > 0 {
		widen = append(widen, "raise max_arrival_ls or leave it out")
	}
	if in.MaxGravityG > 0 {
		widen = append(widen, "raise max_gravity_g or leave it out")
	}
	if slices.ContainsFunc(in.Materials, func(m materialArg) bool { return m.MinPercent > 0 }) {
		widen = append(widen, "lower a material's min_percent")
	}
	if slices.ContainsFunc(in.Signals, func(s signalArg) bool { return s.MinCount > search.DefaultMinCount }) {
		widen = append(widen, "lower a signal's min_count")
	}
	if slices.ContainsFunc(in.RingHotspots, func(h hotspotArg) bool { return h.MinCount > search.DefaultMinCount }) {
		widen = append(widen, "lower a ring hotspot's min_count")
	}
	if len(in.Materials)+len(in.Signals)+len(in.RingHotspots) > 1 {
		widen = append(widen, "ask for fewer materials, signals or ring hotspots, so that one body need not have them all")
	}
	if len(in.Subtypes) > 0 {
		widen = append(widen, "allow more subtypes")
	}
	if narrows(in.RingTypes, search.AllRingTypes()) {
		widen = append(widen, "allow more ring_types")
	}
	if len(in.Volcanism) > 0 {
		widen = append(widen, "allow more kinds of volcanism or leave volcanism out, as many bodies have none recorded")
	}
	if len(in.Atmospheres) > 0 {
		widen = append(widen, "allow more atmospheres")
	}
	if len(in.Genera) > 0 {
		widen = append(widen, "allow more genera or leave genera out")
	}
	if narrows(in.SystemPowerState, search.AllPowerStates()) {
		widen = append(widen, "allow more system_power_state values")
	}
	if len(in.SystemControllingPower) > 0 {
		widen = append(widen, "allow more Powers in system_controlling_power or leave it out")
	}
	if in.Landable != nil && len(in.Materials) == 0 {
		// A body with material shares is landable, so with materials asked
		// for, leaving landable out widens nothing.
		widen = append(widen, "leave landable out")
	}
	return append(widen, widenUpdatedAfter(in.UpdatedAfter)...)
}
