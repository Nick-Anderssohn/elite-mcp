package spansh

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// The response types declare only the fields this package uses; the decoder
// ignores every other field. Ids decode into uint64 fields, because some are
// above 2^53 and a float64 would round them. No response is decoded into an
// untyped value, and none into a map but for a key named by a variable: the
// lists of a combined value list, and the key a row was sorted by and those of a
// station's visit figures (sort.go, station_sort.go), each held raw until its
// own type is known.

// countCap is where Spansh stops counting a search's matches. A count at or
// above it is a lower bound.
const countCap = 10000

// stationsResponse is the answer to a station search.
type stationsResponse struct {
	Count   int          `json:"count"`
	Results []stationRow `json:"results"` // missing or empty when nothing matched
}

// stationRow is one station in a station search's answer. A field Spansh
// has no value for is a missing key, never null.
type stationRow struct {
	MarketID          uint64       `json:"market_id"`
	Name              string       `json:"name"`
	Type              string       `json:"type"`
	SystemName        string       `json:"system_name"`
	Distance          float64      `json:"distance"`            // light years from the reference system
	DistanceToArrival float64      `json:"distance_to_arrival"` // light seconds
	IsPlanetary       bool         `json:"is_planetary"`
	HasLargePad       bool         `json:"has_large_pad"`
	MediumPads        int          `json:"medium_pads"` // missing on some records, such as megaships
	SmallPads         int          `json:"small_pads"`
	Services          []serviceRef `json:"services"`
	MaterialTrader    string       `json:"material_trader"`   // missing when the station has none
	TechnologyBroker  string       `json:"technology_broker"` // missing when the station has none
	// ControllingMinorFaction is what Spansh names as controlling the
	// station: most often a minor faction, which need not be one of the
	// system's, and the word FleetCarrier on a fleet carrier. Missing when
	// it names none.
	ControllingMinorFaction string `json:"controlling_minor_faction"`
	// CarrierDockingAccess is who may dock at a fleet carrier. Missing when
	// Spansh has no value, as on every station that is no fleet carrier.
	CarrierDockingAccess string `json:"carrier_docking_access"`
	// Government is the government of what controls the station, given on
	// every row seen, with Anarchy for the government the game now shows as
	// Criminal. Allegiance is its allegiance, missing on nearly every row of
	// an independent faction and on some others. BodyName is the body a
	// station on a planet's surface is on, given on every planetary row seen
	// but a few old records, and on no station in space.
	Government      string    `json:"government"`
	Allegiance      string    `json:"allegiance"`
	BodyName        string    `json:"body_name"`
	UpdatedAt       time.Time `json:"updated_at"`
	MarketUpdatedAt time.Time `json:"market_updated_at"` // missing when the station has no market data
	// Missing when the station has no shipyard or no outfitting data.
	ShipyardUpdatedAt   time.Time `json:"shipyard_updated_at"`
	OutfittingUpdatedAt time.Time `json:"outfitting_updated_at"`

	// Market is the station's whole market, one entry per commodity, Ships
	// its whole shipyard and Modules its whole outfitting, which can run to
	// hundreds of entries. Each is read only for a search that asks about
	// it, so a search never fails on data it does not use.
	Market  json.RawMessage `json:"market"`
	Ships   json.RawMessage `json:"ships"`
	Modules json.RawMessage `json:"modules"`
	// ProhibitedCommodities is the list of goods Spansh lists the station as
	// prohibiting, each an object with a name: [{"name": "Narcotics"}, ...].
	// It is missing on most stations, Spansh having such a list for only
	// some, and has never been seen empty. Like the market it is read only
	// for a search that asks about it (selection.prohibited).
	ProhibitedCommodities json.RawMessage `json:"prohibited_commodities"`
}

// prohibitedRow is one entry of a station's prohibited_commodities.
type prohibitedRow struct {
	Name string `json:"name"`
}

type serviceRef struct {
	Name string `json:"name"`
}

// marketRow is one entry of a station's market. The commodity's name is
// under "commodity", although the market filter calls it "name", and its
// category, such as "Metals", under "category", on every entry seen. A station
// that does not sell the commodity lists it with a supply of 0 and a buy
// price of 0. One that does not buy it lists a demand of 1, not 0, and can
// still give a sell price. A rare good's entry has "is_rare": true, and the
// entry of the station the good comes from also "is_home_station": true;
// each key is left out of every other entry, never false, so an absent key
// reads as false.
type marketRow struct {
	Commodity     string `json:"commodity"`
	Category      string `json:"category"`
	BuyPrice      int    `json:"buy_price"`
	SellPrice     int    `json:"sell_price"`
	Supply        int    `json:"supply"`
	Demand        int    `json:"demand"`
	IsRare        bool   `json:"is_rare"`
	IsHomeStation bool   `json:"is_home_station"`
}

// offer returns the entry as the domain's MarketOffer, with its two marks.
func (e marketRow) offer() search.MarketOffer {
	return search.MarketOffer{
		Commodity:   e.Commodity,
		BuyPrice:    e.BuyPrice,
		SellPrice:   e.SellPrice,
		Supply:      e.Supply,
		Demand:      e.Demand,
		Rare:        e.IsRare,
		HomeStation: e.IsHomeStation,
	}
}

// shipRow is one entry of a station's shipyard.
type shipRow struct {
	Name  string `json:"name"`
	Price *int   `json:"price"`
}

// moduleRow is one entry of a station's outfitting. The class is a number.
// About one entry in twenty has no price. Armour entries also name the ship
// they fit, and weapon entries their mode; both are missing on any other
// entry.
type moduleRow struct {
	Name       string `json:"name"`
	Class      int    `json:"class"`
	Rating     string `json:"rating"`
	Price      *int   `json:"price"`
	Ship       string `json:"ship"`
	WeaponMode string `json:"weapon_mode"`
}

// selection is what a search asked for that decides which of a row's offers
// are kept: the market offer for commodity, the market's home rare goods when
// homeRareGoods is set, every entry of the market, with its category, when
// wholeMarket is set, the goods the station prohibits when prohibited is set,
// the shipyard's offers for ships, and the outfitting's offers that answer
// one of modules. The names are Spansh's own spellings. visits are the visit
// figures read from a row, and sorted what the rows were sorted by, in the
// direction given; its read is nil when nothing is read for that. The zero value
// keeps no offer and reads neither.
type selection struct {
	commodity     string
	homeRareGoods bool
	wholeMarket   bool
	prohibited    bool
	ships         []string
	modules       []search.ModuleFilter
	visits        []search.VisitFigure
	sorted        sortField
	direction     search.SortDirection
}

// selectionOf returns the selection of q. Whether the whole market is read
// is the query's switch (search.StationQuery.WholeMarket), and whether the
// prohibited goods are read is search's one rule of which queries read them
// (search.StationQuery.ReadsProhibitedCommodities), which VerifyStations
// reads too. The visit figures are those its limits name. A query whose order
// has no field is an error (see stationOrderOf), so that no row is read without
// what it was sorted by.
func selectionOf(q search.StationQuery) (selection, error) {
	order, err := stationOrderOf(q)
	if err != nil {
		return selection{}, err
	}
	s := selection{
		homeRareGoods: q.HomeRareGoods,
		wholeMarket:   q.WholeMarket(),
		prohibited:    q.ReadsProhibitedCommodities(),
		ships:         q.Ships,
		modules:       q.Modules,
		sorted:        order.value,
		direction:     q.Sort.Direction,
	}
	if q.Market != nil {
		s.commodity = q.Market.Commodity
	}
	for _, l := range q.Visits {
		s.visits = append(s.visits, l.Figure)
	}
	return s, nil
}

// decodeStations decodes a station search's answer into a page holding the
// rows, Total and TotalIsCapped. sel says which offers each row keeps: its
// Market is its offer for sel's commodity alone, its RareGoods, when sel asks
// for them, its home rare goods, its MarketEntries, when sel asks for the
// whole market, every entry of its market with its category, its
// ProhibitedCommodities, when sel asks for them, the goods it prohibits, its
// Ships its offers for sel's ships, and its Modules its offers that answer
// one of sel's module filters. Its Visits are the figures sel names that Spansh
// gives, and its SortValue what sel says it was sorted by. An answer that does
// not decode is a *search.SourceContractError.
func decodeStations(data []byte, sel selection) (search.StationPage, error) {
	var resp stationsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return search.StationPage{}, contractError("the station search answer does not decode", err)
	}
	page := search.StationPage{
		Total:         resp.Count,
		TotalIsCapped: resp.Count >= countCap,
		Stations:      make([]search.Station, 0, len(resp.Results)),
	}
	for i, r := range resp.Results {
		s, part, err := r.station(sel)
		if err != nil {
			return search.StationPage{}, contractError(fmt.Sprintf("the %s of row %d does not decode", part, i), err)
		}
		page.Stations = append(page.Stations, s)
	}
	if len(sel.visits) > 0 {
		visits, err := decodeVisits(data, sel.visits)
		if err != nil {
			return search.StationPage{}, err
		}
		for i := range page.Stations {
			page.Stations[i].Visits = visits[i]
		}
	}
	if sel.sorted.read != nil {
		values, err := decodeSortValues(data, sel.sorted, sel.direction)
		if err != nil {
			return search.StationPage{}, err
		}
		for i := range page.Stations {
			page.Stations[i].SortValue = values[i]
		}
	}
	return page, nil
}

// station converts a row into the domain's Station, with the offers sel keeps.
// A service, trader or broker the domain does not know is dropped. The
// government, allegiance and type are decoded for every row, whatever the
// query, each empty when Spansh gives none or one the mapping lacks. An
// allegiance Spansh leaves out, such as a missing key or a null, is none at
// all, and a word the mapping lacks, such as Frontline Solutions, is kept in
// UnknownAllegiance, so that the two are told apart: only the first is what a
// search for independent stations finds. The types of fleet carriers and
// settlements have no station type. The body is Spansh's name, as written. The
// docking access too is decoded for every row, empty for a missing key, a
// null, an empty string and a name the mapping lacks: which station has one,
// and what stands for none of those, is the domain's rule
// (search.Station.DockingAccess). When a part of the row does not decode, part
// names it.
func (r stationRow) station(sel selection) (s search.Station, part string, err error) {
	offer, rare, entries, err := r.marketOffers(sel)
	if err != nil {
		return search.Station{}, "market", err
	}
	prohibited, err := r.prohibitedGoods(sel.prohibited)
	if err != nil {
		return search.Station{}, "prohibited goods", err
	}
	ships, err := r.shipOffers(sel.ships)
	if err != nil {
		return search.Station{}, "shipyard", err
	}
	modules, err := r.moduleOffers(sel.modules)
	if err != nil {
		return search.Station{}, "outfitting", err
	}
	var services []search.StationService
	for _, s := range r.Services {
		if svc, ok := servicesByName[s.Name]; ok && !slices.Contains(services, svc) {
			services = append(services, svc)
		}
	}
	allegiance, known := allegiancesByName[r.Allegiance]
	unknown := ""
	if !known {
		unknown = r.Allegiance
	}
	return search.Station{
		MarketID:       r.MarketID,
		Name:           r.Name,
		Type:           r.Type,
		Class:          classOf(r.Type),
		SystemName:     r.SystemName,
		DistanceLY:     r.Distance,
		ArrivalLS:      r.DistanceToArrival,
		Planetary:      r.IsPlanetary,
		LargestPad:     largestPad(r.HasLargePad, r.MediumPads, r.SmallPads),
		Services:       services,
		MaterialTrader: tradersByName[r.MaterialTrader],
		TechBroker:     brokersByName[r.TechnologyBroker],
		UpdatedAt:      r.UpdatedAt,
		Government:     governmentsByName[r.Government],
		Allegiance:     allegiance,
		Body:           r.BodyName,
		StationType:    stationTypesByName[r.Type],

		UnknownAllegiance: unknown,

		CarrierDockingAccess: dockingAccessesByName[r.CarrierDockingAccess],

		ControllingFaction: r.ControllingMinorFaction,
		Market:             offer,
		RareGoods:          rare,
		MarketUpdatedAt:    r.MarketUpdatedAt,

		MarketEntries:         entries,
		ProhibitedCommodities: prohibited,

		Ships:               ships,
		ShipyardUpdatedAt:   r.ShipyardUpdatedAt,
		Modules:             modules,
		OutfittingUpdatedAt: r.OutfittingUpdatedAt,
	}, "", nil
}

// marketOffers returns, from the row's market, what sel asks of it: the
// entry for sel's commodity, with its two marks, or nil when the commodity is
// "" or the market does not list it; when sel asks for the home rare goods,
// every entry the market marks both as a rare good and as coming from this
// station (search.MarketOffer.IsHomeRareGood), in the market's order, or nil
// when it lists none; and when sel asks for the whole market, every entry,
// with its category and its two marks, in the market's order, or nil when the
// row has no market. When the market lists the commodity twice, the first
// entry is taken. The market is read only when one of the three is asked
// for.
func (r stationRow) marketOffers(sel selection) (*search.MarketOffer, []search.MarketOffer, []search.MarketEntry, error) {
	if (sel.commodity == "" && !sel.homeRareGoods && !sel.wholeMarket) || len(r.Market) == 0 {
		return nil, nil, nil, nil
	}
	var rows []marketRow
	if err := json.Unmarshal(r.Market, &rows); err != nil {
		return nil, nil, nil, err
	}
	var offer *search.MarketOffer
	var rare []search.MarketOffer
	var entries []search.MarketEntry
	for _, e := range rows {
		o := e.offer()
		if offer == nil && sel.commodity != "" && e.Commodity == sel.commodity {
			offer = &o
		}
		if sel.homeRareGoods && o.IsHomeRareGood() {
			rare = append(rare, o)
		}
		if sel.wholeMarket {
			entries = append(entries, search.MarketEntry{MarketOffer: o, Category: e.Category})
		}
	}
	return offer, rare, entries, nil
}

// prohibitedGoods returns, when read is set, the names of the goods the row
// lists as prohibited, as Spansh writes them and in its order, an entry whose
// name is empty or only spaces left out; nil when read is not set, when the
// row has no list, or when no entry has a name. Spansh having no list for a
// station never means that the station prohibits nothing. The list is read
// only when read is set, so no other search fails on it.
func (r stationRow) prohibitedGoods(read bool) ([]string, error) {
	if !read || isNull(r.ProhibitedCommodities) {
		return nil, nil
	}
	var rows []prohibitedRow
	if err := json.Unmarshal(r.ProhibitedCommodities, &rows); err != nil {
		return nil, err
	}
	var names []string
	for _, p := range rows {
		if strings.TrimSpace(p.Name) != "" {
			names = append(names, p.Name)
		}
	}
	return names, nil
}

// shipOffers returns the row's shipyard entries for the ships asked for, in
// the shipyard's order, or nil when none was asked for or none is sold. An
// entry without a price is an offer with no price.
func (r stationRow) shipOffers(ships []string) ([]search.ShipOffer, error) {
	if len(ships) == 0 || len(r.Ships) == 0 {
		return nil, nil
	}
	var entries []shipRow
	if err := json.Unmarshal(r.Ships, &entries); err != nil {
		return nil, err
	}
	var offers []search.ShipOffer
	for _, e := range entries {
		if slices.Contains(ships, e.Name) {
			offers = append(offers, search.ShipOffer{Name: e.Name, Price: e.Price})
		}
	}
	return offers, nil
}

// moduleOffers returns the row's outfitting entries that answer one of
// filters, as search.ModuleFilter.Matches decides, in the outfitting's
// order, or nil when no filter was given or no entry answers. An entry whose
// rating the domain does not know answers nothing. An entry without a price
// is an offer with no price.
func (r stationRow) moduleOffers(filters []search.ModuleFilter) ([]search.ModuleOffer, error) {
	if len(filters) == 0 || len(r.Modules) == 0 {
		return nil, nil
	}
	var entries []moduleRow
	if err := json.Unmarshal(r.Modules, &entries); err != nil {
		return nil, err
	}
	var offers []search.ModuleOffer
	for _, e := range entries {
		rating, ok := ratingsByName[e.Rating]
		if !ok {
			continue
		}
		o := search.ModuleOffer{Name: e.Name, Class: e.Class, Rating: rating, Price: e.Price, Ship: e.Ship, Mount: e.WeaponMode}
		if slices.ContainsFunc(filters, func(f search.ModuleFilter) bool { return f.Matches(o) }) {
			offers = append(offers, o)
		}
	}
	return offers, nil
}

// bodiesResponse is the answer to a body search.
type bodiesResponse struct {
	Count   int       `json:"count"`
	Results []bodyRow `json:"results"` // missing or empty when nothing matched
}

// bodyRow is one body in a body search's answer. A field of this row that
// Spansh has no value for is a missing key, never null, and decodes as a zero
// value: a star has no is_landable, gravity or materials, a body that cannot
// be landed on has no materials, and a body whose volcanism was not recorded,
// about half of them, has no volcanism_type. Every body, star or not, has an
// atmosphere. A star can have belts, and a few have rings. Belts are not read
// here, nor is any key that only an order reads (see decodeBodySortValues).
// is_main_star, which is not read here, is null on every
// planet and on many stars; starRow reads it.
type bodyRow struct {
	ID64              uint64      `json:"id64"` // above 2^53 for most bodies
	Name              string      `json:"name"`
	Type              string      `json:"type"` // "Planet" or "Star"
	Subtype           string      `json:"subtype"`
	SystemName        string      `json:"system_name"`
	Distance          float64     `json:"distance"`            // light years from the reference system
	DistanceToArrival float64     `json:"distance_to_arrival"` // light seconds
	IsLandable        bool        `json:"is_landable"`
	Gravity           float64     `json:"gravity"`        // Earth gravities
	VolcanismType     string      `json:"volcanism_type"` // such as "Major Water Geysers" or "No volcanism"
	Atmosphere        string      `json:"atmosphere"`     // such as "Thin Ammonia" or "No atmosphere"
	Materials         []shareRow  `json:"materials"`      // in alphabetical order
	Signals           []signalRow `json:"signals"`        // surface signals
	Rings             []ringRow   `json:"rings"`
	UpdatedAt         time.Time   `json:"updated_at"`

	// The Powerplay of the body's system, as the systems search writes it:
	// its state, and the Power that controls it.
	SystemPowerState       string `json:"system_power_state"`
	SystemControllingPower string `json:"system_controlling_power"`

	// Genuses is the body's genera of organic life, a list of objects each
	// with one key, name, Spansh's name of a genus: [{"name": "Bacterial"},
	// ...]. Of 100 rows with biological signals, 99 had it and one had none;
	// none was null or empty, and none named a genus twice. It is read only
	// for a query that reads genera (see decodeBodies), so no other search
	// fails on it.
	Genuses json.RawMessage `json:"genuses"`
}

// genusRow is one entry of a body's genuses.
type genusRow struct {
	Name string `json:"name"`
}

// shareRow is one material of a body's surface, its share in percent.
type shareRow struct {
	Name  string  `json:"name"`
	Share float64 `json:"share"`
}

// signalRow is a count of one kind of signal: a body's surface signals, or
// a ring's hotspots.
type signalRow struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// ringRow is one of a body's rings. Its hotspots are its signals: a row has
// no ring_signals key, although the filter that searches them has that name.
type ringRow struct {
	Name    string      `json:"name"`
	Type    string      `json:"type"`
	Signals []signalRow `json:"signals"`
}

// decodeBodies decodes a body search's answer into a page holding the rows,
// Total and TotalIsCapped. Each row holds every material, ring and hotspot
// the answer lists, and the surface signals of the kinds the domain knows.
// When genera is set, it also decodes each row's genera (see bodyRow.genera);
// when it is not, they are never read, whatever their shape. genera is set
// for a query that reads genera alone (search.BodyQuery.ReadsGenera). An
// answer, or a row's genera, that does not decode is a
// *search.SourceContractError.
func decodeBodies(data []byte, genera bool) (search.BodyPage, error) {
	var resp bodiesResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return search.BodyPage{}, contractError("the body search answer does not decode", err)
	}
	page := search.BodyPage{
		Total:         resp.Count,
		TotalIsCapped: resp.Count >= countCap,
		Bodies:        make([]search.Body, 0, len(resp.Results)),
	}
	for i, r := range resp.Results {
		b := r.body()
		if genera {
			var err error
			if b.Genera, err = r.genera(); err != nil {
				return search.BodyPage{}, contractError(fmt.Sprintf("the genera of row %d do not decode", i), err)
			}
		}
		page.Bodies = append(page.Bodies, b)
	}
	return page, nil
}

// genera decodes the genera the row lists into the domain's values, each
// once, in Spansh's order, a name the mapping lacks left out; nil when the
// row has no genuses, when they are null or empty, or when the mapping knows
// none of their names. A genuses that is not a list of objects is an error.
func (r bodyRow) genera() ([]search.Genus, error) {
	if isNull(r.Genuses) {
		return nil, nil
	}
	var rows []genusRow
	if err := json.Unmarshal(r.Genuses, &rows); err != nil {
		return nil, err
	}
	var out []search.Genus
	for _, g := range rows {
		if genus, ok := generaByName[g.Name]; ok && !slices.Contains(out, genus) {
			out = append(out, genus)
		}
	}
	return out, nil
}

// body converts a row into the domain's Body. A signal of a kind the domain
// does not know is dropped; a ring of a type it does not know keeps its
// hotspots and has no type; a system Power state and a body type it does not
// know decode as empty, the type's own word kept.
func (r bodyRow) body() search.Body {
	b := search.Body{
		ID:         r.ID64,
		Name:       r.Name,
		SystemName: r.SystemName,
		Type:       r.Type,
		TypeValue:  bodyTypesByName[r.Type],
		Subtype:    r.Subtype,
		DistanceLY: r.Distance,
		ArrivalLS:  r.DistanceToArrival,
		Landable:   r.IsLandable,
		GravityG:   r.Gravity,
		Volcanism:  r.VolcanismType,
		Atmosphere: r.Atmosphere,
		UpdatedAt:  r.UpdatedAt,

		SystemPowerState:       powerStatesByName[r.SystemPowerState],
		SystemControllingPower: r.SystemControllingPower,
	}
	for _, m := range r.Materials {
		b.Materials = append(b.Materials, search.MaterialShare{Name: m.Name, Percent: m.Share})
	}
	for _, s := range r.Signals {
		if kind, ok := signalsByName[s.Name]; ok {
			b.Signals = append(b.Signals, search.SignalCount{Kind: kind, Count: s.Count})
		}
	}
	for _, ring := range r.Rings {
		d := search.Ring{Name: ring.Name, Type: ringTypesByName[ring.Type]}
		for _, h := range ring.Signals {
			d.Hotspots = append(d.Hotspots, search.HotspotCount{Mineral: h.Name, Count: h.Count})
		}
		b.Rings = append(b.Rings, d)
	}
	return b
}

// starsResponse is the answer to a star search, which is a body search.
type starsResponse struct {
	Count   int       `json:"count"`
	Results []starRow `json:"results"` // missing or empty when nothing matched
}

// starRow is one star in a star search's answer: a body search's row, of
// which only the fields search.Star holds are declared. Mass, radius,
// temperature, age, rings and belts are not decoded; a search sorted by one
// reads it apart (see decodeBodySortValues).
//
// Unlike the other rows, a star row can hold null: is_main_star is null in
// about a third of star records, and false in some others, for a star that
// is not the main star. A JSON null leaves a bool false, so both decode as
// false. A missing key is a zero value, as in the other rows.
type starRow struct {
	ID64              uint64    `json:"id64"` // above 2^53 for most stars
	Name              string    `json:"name"`
	Type              string    `json:"type"` // "Star" in every row of a star search
	Subtype           string    `json:"subtype"`
	SystemName        string    `json:"system_name"`
	Distance          float64   `json:"distance"`            // light years from the reference system
	DistanceToArrival float64   `json:"distance_to_arrival"` // light seconds
	IsMainStar        bool      `json:"is_main_star"`        // true, false or null
	SpectralClass     string    `json:"spectral_class"`      // such as "G2"
	LuminosityClass   string    `json:"luminosity_class"`    // such as "V"
	UpdatedAt         time.Time `json:"updated_at"`
}

// decodeStars decodes a star search's answer into a page holding the rows,
// Total and TotalIsCapped. Each row's kind is the domain's value for its
// subtype, or empty when the mapping lacks the subtype. An answer that does
// not decode is a *search.SourceContractError, and so is one holding a row
// that is not a star, a row with no type included: every star search asks
// for stars only, so such a row proves Spansh ignored the type filter, and no
// row of the answer can be trusted.
func decodeStars(data []byte) (search.StarPage, error) {
	var resp starsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return search.StarPage{}, contractError("the star search answer does not decode", err)
	}
	page := search.StarPage{
		Total:         resp.Count,
		TotalIsCapped: resp.Count >= countCap,
		Stars:         make([]search.Star, 0, len(resp.Results)),
	}
	for i, r := range resp.Results {
		if r.Type != starType {
			return search.StarPage{}, contractError(fmt.Sprintf("row %d (body %d, %q) of the star search answer has the type %q, not %q: the type filter was ignored",
				i, r.ID64, r.Name, r.Type, starType), nil)
		}
		page.Stars = append(page.Stars, r.star())
	}
	return page, nil
}

// star converts a row into the domain's Star.
func (r starRow) star() search.Star {
	return search.Star{
		ID:              r.ID64,
		Name:            r.Name,
		SystemName:      r.SystemName,
		Kind:            starKindsBySubtype[r.Subtype],
		Subtype:         r.Subtype,
		SpectralClass:   r.SpectralClass,
		LuminosityClass: r.LuminosityClass,
		MainStar:        r.IsMainStar,
		DistanceLY:      r.Distance,
		ArrivalLS:       r.DistanceToArrival,
		UpdatedAt:       r.UpdatedAt,
	}
}

// systemSearchResponse is the answer to a system search.
type systemSearchResponse struct {
	Count   int         `json:"count"`
	Results []systemRow `json:"results"` // missing or empty when nothing matched
}

// systemRow is one system in a system search's answer. A field Spansh has no
// value for is a missing key, never null, and decodes as a zero value: an
// empty system has no allegiance, government, security, economy or factions,
// and a system without Powerplay has none of the six Powerplay keys. A system
// in the Unoccupied state has power_conflict_progress, and some such rows also
// name a controlling Power and give its three figures.
//
// Each record also embeds the system's bodies and stations, tens of
// kilobytes of it, and up to hundreds of stations. The bodies are not
// declared here, so they are never decoded; the stations are held raw and
// read only for a search that asks about them (see decodeSystems), so no
// other search fails on them.
type systemRow struct {
	ID64                      uint64       `json:"id64"`
	Name                      string       `json:"name"`
	Distance                  float64      `json:"distance"` // light years from the reference system
	Allegiance                string       `json:"allegiance"`
	Government                string       `json:"government"`
	Security                  string       `json:"security"`
	PrimaryEconomy            string       `json:"primary_economy"`
	Population                int64        `json:"population"`
	ControllingMinorFaction   string       `json:"controlling_minor_faction"`
	MinorFactionPresences     []factionRow `json:"minor_faction_presences"`
	ControllingPower          string       `json:"controlling_power"`
	Power                     []string     `json:"power"` // every Power present in the system
	PowerState                string       `json:"power_state"`
	PowerStateControlProgress float64      `json:"power_state_control_progress"` // a fraction of 1
	PowerStateReinforcement   int64        `json:"power_state_reinforcement"`
	PowerStateUndermining     int64        `json:"power_state_undermining"`
	// PowerConflictProgress has been seen on every row in the Unoccupied
	// state, one entry for each Power of its list, and on no row in another
	// state.
	PowerConflictProgress []conflictProgressRow `json:"power_conflict_progress"`
	UpdatedAt             time.Time             `json:"updated_at"`
	// Stations are the stations the record embeds, read only for a search
	// that asks about one.
	Stations json.RawMessage `json:"stations"`
}

// embeddedStationRow is one station a system record embeds. It holds fewer
// keys than a station search's row: its name, market_id,
// distance_to_arrival and has_large_pad have been seen on every one, its
// type, services and pad counts on most, a missing key decoding as a zero
// value. Its services are a list of plain names, where a station search's
// row holds objects.
type embeddedStationRow struct {
	MarketID          uint64   `json:"market_id"`
	Name              string   `json:"name"`
	Type              string   `json:"type"`
	DistanceToArrival float64  `json:"distance_to_arrival"` // light seconds
	HasLargePad       bool     `json:"has_large_pad"`
	MediumPads        int      `json:"medium_pads"`
	SmallPads         int      `json:"small_pads"`
	Services          []string `json:"services"`
}

// station converts an embedded station into the domain's SystemStation. A
// service the domain does not know is dropped.
func (r embeddedStationRow) station() search.SystemStation {
	var services []search.StationService
	for _, name := range r.Services {
		if svc, ok := servicesByName[name]; ok && !slices.Contains(services, svc) {
			services = append(services, svc)
		}
	}
	return search.SystemStation{
		MarketID:   r.MarketID,
		Name:       r.Name,
		Type:       r.Type,
		Class:      classOf(r.Type),
		ArrivalLS:  r.DistanceToArrival,
		LargestPad: largestPad(r.HasLargePad, r.MediumPads, r.SmallPads),
		Services:   services,
	}
}

// conflictProgressRow is one entry of a system row's power_conflict_progress:
// a Power and its progress, a fraction as Spansh gives it.
type conflictProgressRow struct {
	Power    string  `json:"power"`
	Progress float64 `json:"progress"`
}

// factionRow is one minor faction of a system, read whole. Each of its three
// lists of states, active, pending and recovering, is a list of bare state
// names, missing when the faction has none. It gives no time of its own: the
// row's updated_at is the record's.
type factionRow struct {
	Name             string   `json:"name"`
	State            string   `json:"state"` // the faction's main state
	ActiveStates     []string `json:"active_states"`
	PendingStates    []string `json:"pending_states"`
	RecoveringStates []string `json:"recovering_states"`
	Influence        float64  `json:"influence"` // a fraction of 1
	Government       string   `json:"government"`
	Allegiance       string   `json:"allegiance"`
}

// decodeSystems decodes a system search's answer into a page holding the rows,
// Total and TotalIsCapped. Each row holds every faction, whole, every Power
// and every entry of conflict progress the answer lists; an allegiance, a
// faction's included, a security level or a Power state the domain does not
// know, such as the junk security values, decodes as empty. When stations is
// set, it also decodes each row's embedded stations, every one, in the
// record's order; when it is not, they are never read, whatever their shape.
// stations is set only for a search that asks about a station
// (search.SystemQuery.AsksAboutStation). An answer, or a row's stations, that
// does not decode is a *search.SourceContractError.
func decodeSystems(data []byte, stations bool) (search.SystemPage, error) {
	var resp systemSearchResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return search.SystemPage{}, contractError("the system search answer does not decode", err)
	}
	page := search.SystemPage{
		Total:         resp.Count,
		TotalIsCapped: resp.Count >= countCap,
		Systems:       make([]search.SystemInfo, 0, len(resp.Results)),
	}
	for i, r := range resp.Results {
		s := r.system()
		if stations {
			var err error
			if s.Stations, err = r.stations(); err != nil {
				return search.SystemPage{}, contractError(fmt.Sprintf("the stations of row %d do not decode", i), err)
			}
		}
		page.Systems = append(page.Systems, s)
	}
	return page, nil
}

// stations decodes the stations the row embeds, nil when it embeds none.
func (r systemRow) stations() ([]search.SystemStation, error) {
	if isNull(r.Stations) {
		return nil, nil
	}
	var rows []embeddedStationRow
	if err := json.Unmarshal(r.Stations, &rows); err != nil {
		return nil, err
	}
	var out []search.SystemStation
	for _, st := range rows {
		out = append(out, st.station())
	}
	return out, nil
}

// system converts a row into the domain's SystemInfo. The government and the
// primary economy keep Spansh's own words beside the domain's values, which
// are empty for a word the mappings lack.
func (r systemRow) system() search.SystemInfo {
	s := search.SystemInfo{
		ID:                   r.ID64,
		Name:                 r.Name,
		DistanceLY:           r.Distance,
		Allegiance:           allegiancesByName[r.Allegiance],
		Government:           r.Government,
		GovernmentValue:      systemGovernmentsByName[r.Government],
		Security:             securitiesByName[r.Security],
		PrimaryEconomy:       r.PrimaryEconomy,
		PrimaryEconomyValue:  economiesByName[r.PrimaryEconomy],
		Population:           r.Population,
		ControllingFaction:   r.ControllingMinorFaction,
		ControllingPower:     r.ControllingPower,
		PowerState:           powerStatesByName[r.PowerState],
		PowerControlProgress: r.PowerStateControlProgress,
		PowerReinforcement:   r.PowerStateReinforcement,
		PowerUndermining:     r.PowerStateUndermining,
		UpdatedAt:            r.UpdatedAt,
	}
	s.Powers = nonEmpty(r.Power)
	for _, e := range r.PowerConflictProgress {
		s.ConflictProgress = append(s.ConflictProgress, search.PowerProgress{Power: e.Power, Progress: e.Progress})
	}
	for _, f := range r.MinorFactionPresences {
		s.Factions = append(s.Factions, f.presence())
	}
	return s
}

// presence converts a faction entry into the domain's FactionPresence. An
// empty list of states is no list (see nonEmpty). The government is kept in
// Spansh's own word beside the domain's value; the value and the allegiance are
// empty for a word the domain does not know.
func (f factionRow) presence() search.FactionPresence {
	return search.FactionPresence{
		Name:             f.Name,
		State:            f.State,
		ActiveStates:     nonEmpty(f.ActiveStates),
		PendingStates:    nonEmpty(f.PendingStates),
		RecoveringStates: nonEmpty(f.RecoveringStates),
		Influence:        f.Influence,
		Government:       f.Government,
		GovernmentValue:  factionGovernmentsByName[f.Government],
		Allegiance:       allegiancesByName[f.Allegiance],
	}
}

// nonEmpty returns list, or nil when it holds nothing. An empty list is no
// list: the domain reads nil and empty alike, and tests compare rows whole.
func nonEmpty(list []string) []string {
	if len(list) == 0 {
		return nil
	}
	return list
}

// valueListAnswer is the answer to a value list request. Its values are a
// list in a simple list, such as type's: {"min_max": {...}, "values": [...]};
// and an object of lists in a combined one, such as the modules list:
// {"min_max": {...}, "values": {"name": [...], "class": [...], ...}}.
type valueListAnswer struct {
	Values json.RawMessage `json:"values"`
}

// decodeValueList decodes the values of field from a value list answer, as
// text: a list of numbers, such as the module classes, is written in
// decimal. An answer that does not decode in field's shape, or that holds no
// values for it, is a *search.SourceContractError. Spansh's lists for the
// fields this package reads are never empty, so an empty one is a broken
// answer, such as {"error": "..."} sent with status 200.
func decodeValueList(data []byte, field listField) ([]string, error) {
	var answer valueListAnswer
	if err := json.Unmarshal(data, &answer); err != nil {
		return nil, contractError("a value list does not decode", err)
	}
	raw := answer.Values
	if field.key != "" && !isNull(raw) {
		var combined map[string]json.RawMessage
		if err := json.Unmarshal(raw, &combined); err != nil {
			return nil, contractError("a value list does not decode", err)
		}
		raw = combined[field.key]
	}
	if isNull(raw) {
		return nil, contractError(fmt.Sprintf("the %s value list has no values", field), nil)
	}
	var values []string
	if field.numbers {
		var numbers []int
		if err := json.Unmarshal(raw, &numbers); err != nil {
			return nil, contractError(fmt.Sprintf("the %s value list does not decode", field), err)
		}
		for _, n := range numbers {
			values = append(values, strconv.Itoa(n))
		}
	} else if err := json.Unmarshal(raw, &values); err != nil {
		return nil, contractError(fmt.Sprintf("the %s value list does not decode", field), err)
	}
	if len(values) == 0 {
		return nil, contractError(fmt.Sprintf("the %s value list has no values", field), nil)
	}
	return values, nil
}

// decodeValueLists decodes, from one value list answer, the values of each
// of fields. Any of them failing fails the whole answer, so a list that is
// kept is whole.
func decodeValueLists(data []byte, fields []listField) (map[listField][]string, error) {
	lists := make(map[listField][]string, len(fields))
	for _, f := range fields {
		values, err := decodeValueList(data, f)
		if err != nil {
			return nil, err
		}
		lists[f] = values
	}
	return lists, nil
}

// isNull reports whether raw is missing or JSON null.
func isNull(raw json.RawMessage) bool {
	return len(raw) == 0 || string(raw) == "null"
}

// stationNamesResponse is the answer to a station name lookup:
// {"min_max": [...], "values": ["Jameson Memorial", ...]}. It looks like a
// simple value list and is not one: an empty list is the normal answer for a
// name no station has, where an empty value list is a broken answer. Only
// values is read; min_max holds one record for each name.
type stationNamesResponse struct {
	Values []string `json:"values"` // at most 20, best first; one name can come twice
}

// decodeStationNames decodes a station name lookup's answer into its names,
// in its order, a repeated name kept. A missing, null or empty values is no
// names and no error. An answer that does not decode is a
// *search.SourceContractError.
func decodeStationNames(data []byte) ([]string, error) {
	var resp stationNamesResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, contractError("the station name lookup answer does not decode", err)
	}
	return resp.Values, nil
}

// bodyNamesResponse is the answer to a body name lookup: {"min_max": [{"id64":
// 36028807496337771, "name": "Mercury", ...}], "values": ["Mercury"]}. It
// looks like a simple value list and is not one: an empty list is the normal
// answer for a name no body has. min_max holds a record of each name of
// values, at most 20, best first, with the body's id and its system, and is
// what is read; values holds the names alone.
type bodyNamesResponse struct {
	Records []bodyNameRow `json:"min_max"`
	Values  []string      `json:"values"`
}

// bodyNameRow is one record of a body name lookup. The id is above 2^53 for
// most bodies, so it is decoded as a whole number and never as a float.
type bodyNameRow struct {
	ID64 uint64 `json:"id64"`
	Name string `json:"name"`
}

// decodeBodyNames decodes a body name lookup's answer into the bodies it
// names, in its order. No records and no names is no bodies and no error. An
// answer that does not decode, one whose names have no records, and a record
// without a name or an id are each a *search.SourceContractError: a name
// without its id cannot be searched for by it.
func decodeBodyNames(data []byte) ([]search.NamedBody, error) {
	var resp bodyNamesResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, contractError("the body name lookup answer does not decode", err)
	}
	if len(resp.Records) == 0 && len(resp.Values) > 0 {
		return nil, contractError(fmt.Sprintf("the body name lookup answer gives %d names and no record of any", len(resp.Values)), nil)
	}
	var out []search.NamedBody
	for i, r := range resp.Records {
		if r.ID64 == 0 || r.Name == "" {
			return nil, contractError(fmt.Sprintf("record %d of the body name lookup answer has no name or no id (%q, %d)", i, r.Name, r.ID64), nil)
		}
		out = append(out, search.NamedBody{ID: r.ID64, Name: r.Name})
	}
	return out, nil
}

// factionNamesResponse is the answer to a minor faction name lookup:
// {"min_max": {}, "values": {"allegiance": [], "government": [],
// "influence": [], "name": ["Mother Gaia", ...], "state": []}}. It looks like
// a combined value list and is not one: an empty name list is the normal
// answer for a name no faction has. Only values.name is read; the other
// lists come empty.
type factionNamesResponse struct {
	Values *struct {
		Name []string `json:"name"` // at most 1,000, not best first
	} `json:"values"`
}

// decodeFactionNames decodes a minor faction name lookup's answer into its
// names, in its order. A missing or null values, or a missing, null or empty
// name list in it, is no names and no error. An answer that does not decode
// is a *search.SourceContractError.
func decodeFactionNames(data []byte) ([]string, error) {
	var resp factionNamesResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, contractError("the faction name lookup answer does not decode", err)
	}
	if resp.Values == nil {
		return nil, nil
	}
	return resp.Values.Name, nil
}

// systemLookupResponse is the answer to a system name lookup.
type systemLookupResponse struct {
	Results []lookupRow `json:"results"` // at most 10, best first
}

// lookupRow is one system in a name lookup's answer.
type lookupRow struct {
	ID64 uint64  `json:"id64"`
	Name string  `json:"name"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Z    float64 `json:"z"`
}

// decodeSystemLookup decodes a system name lookup's answer. An answer that
// does not decode is a *search.SourceContractError.
func decodeSystemLookup(data []byte) ([]search.System, error) {
	var resp systemLookupResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, contractError("the system lookup answer does not decode", err)
	}
	systems := make([]search.System, len(resp.Results))
	for i, r := range resp.Results {
		systems[i] = search.System{ID: r.ID64, Name: r.Name, X: r.X, Y: r.Y, Z: r.Z}
	}
	return systems, nil
}
