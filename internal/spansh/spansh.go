// Package spansh is the Spansh adapter. It implements search.Source: it
// turns the domain's queries into Spansh requests and Spansh's answers into
// the domain's results.
//
// Spansh accepts almost any request and silently ignores what it does not
// understand, so this package guards the two ways a request can go wrong
// without an error. Every filter is built by the one typed builder for its
// kind (filters.go), in the shape verified against the live service. And no
// value is written into a request unless Spansh's own list for that field
// contains it: the lists are fetched on first use and kept for the life of
// the process. The domain then checks every row of the answer.
//
// It owns the mapping between the domain's closed sets and Spansh's strings
// (vocab.go), and nothing else names a Spansh string. It makes no HTTP call
// itself: every request goes through an upstream.Client.
package spansh

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/upstream"
)

// The paths of the requests this package makes, below the base URL.
const (
	systemsPath       = "/api/search/systems"         // GET ?q=<name>
	fieldValuesPath   = "/api/stations/field_values/" // GET <field>
	stationSearchPath = "/api/stations/search"        // POST
)

// listField is a station field whose value list this package checks values
// against before it writes them into a request.
type listField struct {
	name  string // the field, as in the value list's path and in a filter
	named bool   // the list has the combined shape, with its values under "name"
}

// The station fields whose value lists a station search needs.
var (
	fieldType             = listField{name: "type"}
	fieldServices         = listField{name: "services", named: true}
	fieldMaterialTrader   = listField{name: "material_trader"}
	fieldTechnologyBroker = listField{name: "technology_broker"}
	fieldMarket           = listField{name: "market"} // the commodity names
)

// Client is the Spansh adapter. It is safe for concurrent use.
type Client struct {
	http    *upstream.Client
	base    string
	lists   memo[[]string]        // value lists, by field
	systems memo[[]search.System] // system lookups, by the name given
}

var _ search.Source = (*Client)(nil)

// New returns a Client that sends its requests through http to the Spansh
// API at baseURL, such as https://spansh.co.uk.
func New(http *upstream.Client, baseURL string) *Client {
	return &Client{http: http, base: strings.TrimRight(baseURL, "/")}
}

// FindSystems looks name up with Spansh's system name lookup. The lookup is
// fuzzy: it returns at most ten systems, best first, and a misspelt name
// returns its near match. Each name's answer is kept for the life of the
// process.
func (c *Client) FindSystems(ctx context.Context, name string) ([]search.System, error) {
	found, err := c.systems.get(ctx, name, func(ctx context.Context) ([]search.System, error) {
		var raw json.RawMessage
		if err := c.http.GetJSON(ctx, c.base+systemsPath+"?q="+queryEscape(name), &raw); err != nil {
			return nil, err
		}
		return decodeSystems(raw)
	})
	if err != nil {
		return nil, failure("the system lookup", err)
	}
	return slices.Clone(found), nil
}

// Names returns Spansh's list for the open vocabulary v, fetching it on first
// use and keeping it for the life of the process. Each call returns a new
// slice, so a caller cannot change the kept list.
func (c *Client) Names(ctx context.Context, v search.OpenVocabulary) ([]string, error) {
	field, ok := vocabFields[v]
	if !ok {
		return nil, fmt.Errorf("spansh: no list for the vocabulary %q", v)
	}
	names, err := c.list(ctx, field)
	if err != nil {
		return nil, err
	}
	return slices.Clone(names), nil
}

// Stations runs a station search. q must be normalised, with its reference
// system already resolved to the canonical name. Before anything is sent,
// every value the request would carry is checked against Spansh's list for
// its field; a value missing from its list is a *search.SourceContractError
// and no search is sent.
func (c *Client) Stations(ctx context.Context, q search.StationQuery) (search.StationPage, error) {
	body, err := c.stationSearch(ctx, q)
	if err != nil {
		return search.StationPage{}, err
	}
	var raw json.RawMessage
	if err := c.http.PostJSON(ctx, c.base+stationSearchPath, body, &raw); err != nil {
		return search.StationPage{}, failure("the station search", err)
	}
	commodity := ""
	if q.Market != nil {
		commodity = q.Market.Commodity
	}
	return decodeStations(raw, commodity)
}

// stationSearch builds the request for q. This is the one place the filter
// table is applied.
func (c *Client) stationSearch(ctx context.Context, q search.StationQuery) (stationSearch, error) {
	types, err := c.list(ctx, fieldType)
	if err != nil {
		return stationSearch{}, err
	}
	allowed, err := allowedTypes(types, q)
	if err != nil {
		return stationSearch{}, err
	}
	f := stationFilters{Type: anyOf(allowed...)}

	if q.MaxDistanceLY > 0 {
		f.Distance = distanceUpTo(q.MaxDistanceLY)
	}
	if len(q.Services) > 0 {
		names, err := mapped(ctx, c, fieldServices, q.Services, serviceNames)
		if err != nil {
			return stationSearch{}, err
		}
		f.Services = eachRequired(names...)
	}
	if len(q.MaterialTraders) > 0 {
		names, err := mapped(ctx, c, fieldMaterialTrader, q.MaterialTraders, traderNames)
		if err != nil {
			return stationSearch{}, err
		}
		f.MaterialTrader = anyOf(names...)
	}
	if len(q.TechBrokers) > 0 {
		names, err := mapped(ctx, c, fieldTechnologyBroker, q.TechBrokers, brokerNames)
		if err != nil {
			return stationSearch{}, err
		}
		f.TechnologyBroker = anyOf(names...)
	}
	if q.LargePadOnly {
		f.HasLargePad = flagIs(true)
	}
	if q.MaxArrivalLS > 0 {
		f.DistanceToArrival = between(0, q.MaxArrivalLS)
	}
	loc, ok := locationRules[q.Location]
	if !ok {
		return stationSearch{}, fmt.Errorf("spansh: no mapping for the location %q; was the query normalised?", q.Location)
	}
	if loc.filter {
		f.IsPlanetary = flagIs(loc.planetary)
	}
	choice := sortChoice{sort: q.Sort}
	commodity := ""
	if q.Market != nil {
		if f.Market, f.MarketUpdatedAt, err = c.marketFilters(ctx, q); err != nil {
			return stationSearch{}, err
		}
		choice.side, commodity = q.Market.Side, q.Market.Commodity
	}
	rule, ok := sortRules[choice]
	if !ok {
		return stationSearch{}, fmt.Errorf("spansh: no mapping for the sort %q with the side %q; was the query normalised?", choice.sort, choice.side)
	}

	return stationSearch{
		Filters:         f,
		Sort:            []sortKey{rule.key(commodity)},
		Size:            q.Limit,
		Page:            q.Page,
		ReferenceSystem: q.ReferenceSystem,
	}, nil
}

// marketFilters builds the market filter and the freshness filter of q,
// which has a market part. A market search never runs without its window,
// and only search.Service sets one, so a query without it is refused. The
// commodity must be Spansh's own spelling, already resolved by the service.
// These are the caller's bugs, not Spansh's, so none is a contract error.
func (c *Client) marketFilters(ctx context.Context, q search.StationQuery) ([]marketEntry, *rangeFilter[rangeTime], error) {
	m := q.Market
	window, ok := q.MarketWindow()
	if !ok {
		return nil, nil, fmt.Errorf("spansh: the market query for %q has no market window; did it come from search.Service?", m.Commodity)
	}
	field, ok := quantityFields[m.Side]
	if !ok {
		return nil, nil, fmt.Errorf("spansh: no mapping for the trade side %q; was the query normalised?", m.Side)
	}
	if m.MinQuantity < 1 {
		return nil, nil, fmt.Errorf("spansh: a minimum quantity of %d would admit stations with none; was the query normalised?", m.MinQuantity)
	}
	names, err := c.list(ctx, fieldMarket)
	if err != nil {
		return nil, nil, err
	}
	if !slices.Contains(names, m.Commodity) {
		return nil, nil, fmt.Errorf("spansh: %q is not in Spansh's market list; was the commodity resolved through Names?", m.Commodity)
	}
	from, to := wholeSeconds(window)
	return tradesAtLeast(m.Commodity, field, m.MinQuantity), between(from, to), nil
}

// wholeSeconds returns w's ends as range bounds on whole seconds, each moved
// inward: Spansh's times have no fraction of a second, and the window sent
// must never reach outside the one the rows are verified against.
func wholeSeconds(w search.TimeWindow) (from, to rangeTime) {
	start := w.From.Truncate(time.Second)
	if start.Before(w.From) {
		start = start.Add(time.Second)
	}
	return rangeTime(start), rangeTime(w.To.Truncate(time.Second))
}

// allowedTypes is Spansh's type list minus the types of the classes q leaves
// out, in the list's order. Spansh has no "not" filter, so the search sends
// this allow-list, and a type a game update adds is included rather than
// silently dropped. Each class's type must be in the list even when it is
// not excluded: if one were renamed, its stations would pass as ordinary
// stations and the exclusion would silently stop working.
func allowedTypes(types []string, q search.StationQuery) ([]string, error) {
	for _, class := range search.AllStationClasses() {
		if typ, ok := classTypes[class]; ok && !slices.Contains(types, typ) {
			return nil, missingValue(fieldType, typ)
		}
	}
	var allowed []string
	for _, t := range types {
		if q.IncludesClass(classOf(t)) {
			allowed = append(allowed, t)
		}
	}
	return allowed, nil
}

// mapped returns Spansh's string for each of values, in order, after
// checking that the field's list contains each one.
func mapped[T comparable](ctx context.Context, c *Client, field listField, values []T, names map[T]string) ([]string, error) {
	list, err := c.list(ctx, field)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(values))
	for _, v := range values {
		name, ok := names[v]
		if !ok {
			return nil, fmt.Errorf("spansh: no mapping for the %s value %v; was the query normalised?", field.name, v)
		}
		if !slices.Contains(list, name) {
			return nil, missingValue(field, name)
		}
		out = append(out, name)
	}
	return out, nil
}

// missingValue reports that a mapped string is not in Spansh's list for its
// field: the mapping is out of date.
func missingValue(field listField, value string) error {
	return contractError(fmt.Sprintf("%q is not in Spansh's %s list", value, field.name), nil)
}

// list returns Spansh's value list for field, fetching it on first use.
func (c *Client) list(ctx context.Context, field listField) ([]string, error) {
	values, err := c.lists.get(ctx, field.name, func(ctx context.Context) ([]string, error) {
		var raw json.RawMessage
		if err := c.http.GetJSON(ctx, c.base+fieldValuesPath+field.name, &raw); err != nil {
			return nil, err
		}
		return decodeValueList(raw, field.named)
	})
	if err != nil {
		return nil, failure("the "+field.name+" value list", err)
	}
	return values, nil
}

// queryEscape escapes s for a URL query, writing a space as %20.
func queryEscape(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}
