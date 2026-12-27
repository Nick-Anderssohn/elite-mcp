package searchtools

import (
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// This file holds what the three station searches share of their order: the
// arguments that ask for one, with their texts, and the sentence of the hint
// for an order that nothing found has a value for. What every sorted search
// shares is in sort.go. station_market takes no order.
//
// find_commodity_markets has a sort_by and a sort_direction of its own, since
// two orders are its alone and it is by price that it sorts when the call names
// no order; it shares sort_name.
//
// Both texts of sort_by and that of visits (stationFilterArgs) hold one
// sentence on what is not known of the visit figures, word for word. A struct
// tag takes no constant, so TestStationSortTexts holds the three to it.

// stationSortArgs are the arguments of the order of find_stations and
// find_ships_and_modules, which are nearest first when the call names none.
type stationSortArgs struct {
	SortBy search.StationSort `json:"sort_by,omitempty" jsonschema:"The order of the rows. Left out, by distance: nearest first, unless sort_direction is descending. Every order but distance needs sort_direction, and each row then gives in sort_value what it was sorted by. Rows for which Spansh has no value stand last in both directions. Rows with the same value are nearest first. Words are in the order of Spansh's own words, character by character, capitals before small letters: so government goes by Anarchy where this server says criminal. The body_ orders are of the body a station on a surface stands on; the system_ orders are of the station's system, and system is its name. system_powers goes by the one of the system's Powers that comes first in that order when ascending, and by the one that comes last when descending. real_name is a second name that Spansh has been seen to give only to some space construction sites and system colonisation ships; most stations have none. economy_share is Spansh's own figure for the economy sort_name names, and no percentage. carrier_name and carrier_docking_access are given for fleet carriers alone, so they need include_fleet_carriers. The visits_ orders and trending_24h are the figures of the argument visits. Spansh does not document what it counts as a visit, how trending_24h is worked out, or how far behind the figures are. updated_at is when Spansh's record was updated, not when a player was there. A record can be dated in the future by mistake and then comes first in descending order; updated_after leaves such records out. Keep sort_by, sort_direction and sort_name the same from page to page: a later page asked with another order skips or repeats rows."`
	sortDirectionArgs
	stationSortNameArgs
}

// order returns the order the arguments ask for, as given.
func (a stationSortArgs) order() search.SortOrder[search.StationSort] {
	return search.SortOrder[search.StationSort]{By: a.SortBy, Direction: a.SortDirection, Name: a.SortName}
}

// marketSortArgs are the arguments of the order of find_commodity_markets.
// Neither text says that every order but distance needs a direction, since
// price has one of its own, nor that rows of one value are nearest first
// without leaving out those of one price.
type marketSortArgs struct {
	SortBy        search.StationSort   `json:"sort_by,omitempty" jsonschema:"The order of the rows. price: a row's price_cr, cheapest first when buying and best-paying first when selling, unless sort_direction says otherwise. quantity: a row's quantity, the station's stock when buying and its demand when selling. distance: nearest first, unless sort_direction is descending. Left out, it is price for a named commodity; with rare_goods rows are nearest first, unless sort_direction is descending, and price and quantity are refused there. Every order but price and distance needs sort_direction, and each row then gives in sort_value what it was sorted by. Rows for which Spansh has no value stand last in both directions. Rows with the same value are nearest first, but for rows of one price, which stand in no order of distance. Words are in the order of Spansh's own words, character by character, capitals before small letters: so government goes by Anarchy where this server says criminal. The body_ orders are of the body a station on a surface stands on; the system_ orders are of the station's system, and system is its name. system_powers goes by the one of the system's Powers that comes first in that order when ascending, and by the one that comes last when descending. real_name is a second name that Spansh has been seen to give only to some space construction sites and system colonisation ships; most stations have none. economy_share is Spansh's own figure for the economy sort_name names, and no percentage. carrier_name and carrier_docking_access are given for fleet carriers alone, so they need include_fleet_carriers. The visits_ orders and trending_24h are the figures of the argument visits. Spansh does not document what it counts as a visit, how trending_24h is worked out, or how far behind the figures are. updated_at is when Spansh's record was updated, not when a player was there. A record can be dated in the future by mistake and then comes first in descending order; updated_after leaves such records out. Keep sort_by, sort_direction and sort_name the same from page to page: a later page asked with another order skips or repeats rows."`
	SortDirection search.SortDirection `json:"sort_direction,omitempty" jsonschema:"The direction of sort_by. ascending: the lowest number, the earliest time or the first word first. descending: the highest, the latest or the last first. price needs none, since it is then best first: the cheapest when buying, the best-paying when selling. With one, ascending is the cheapest first and descending the dearest first, buying or selling. Given without sort_by, it applies to the order the search has without one."`
	stationSortNameArgs
}

// order returns the order the arguments ask for, as given.
func (a marketSortArgs) order() search.SortOrder[search.StationSort] {
	return search.SortOrder[search.StationSort]{By: a.SortBy, Direction: a.SortDirection, Name: a.SortName}
}

// stationSortNameArgs is the argument sort_name of the station searches. Its
// text names the orders that take a name, so each kind of search that has any
// has a text of its own.
type stationSortNameArgs struct {
	SortName string `json:"sort_name,omitempty" jsonschema:"The economy that sort_by economy_share goes by, by its name, for example Refinery. That order needs it, and no other order takes it. It is matched against Spansh's list of economies, ignoring case, spaces and punctuation; a name the list lacks is refused, and the refusal gives the names to choose from."`
}

// stationSortFields maps the query fields of a station search's order to the
// properties that set them, for error wording.
var stationSortFields = with(sortArgFields, sortNameFields)

// orderWords is how a hint names the order o: its name, and for one that takes
// a name that name too, as the call gave it.
func orderWords(o search.SortOrder[search.StationSort]) string {
	if name := strings.TrimSpace(o.Name); name != "" {
		return string(o.By) + " of " + name
	}
	return string(o.By)
}
