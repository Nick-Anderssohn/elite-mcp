package searchtools

import "github.com/Nick-Anderssohn/elite-mcp/internal/search"

// This file holds the orders of find_bodies and find_stars: the arguments that
// ask for one, with their texts. What every sorted search shares is in sort.go.
//
// The two tools search one kind of record and yet share no text of sort_by or
// sort_name: each has a list of orders of its own (search.AllBodyOrders,
// search.AllStarOrders), and a text of find_stars names no order it lacks.

// bodySortArgs are the arguments of the order of find_bodies.
type bodySortArgs struct {
	SortBy search.BodyOrder `json:"sort_by,omitempty" jsonschema:"The order of the rows. Left out, by distance: nearest first, unless sort_direction is descending. Every order but distance needs sort_direction, and each row then gives in sort_value what it was sorted by. material_percent, atmosphere_percent, solid_percent, signals_of_kind and ring_hotspots need sort_name too. A sort adds no material and no ring to a row: sort_value holds what the row was sorted by. Rows for which Spansh has no value stand last in both directions. Rows with the same value are nearest first. The three shares, material_percent, atmosphere_percent and solid_percent, are ordered by a rounded value, so two that differ by less than 0.0001 can stand either way. A few of Spansh's records give a part of the solid body a share above 100, which is impossible, and a descending sort by solid_percent puts those first. signals_of_kind is the count of one kind of surface signal, and signal_count that of every surface signal of the body, kinds a row does not list among them. A body with several rings or belts is placed by its lowest value when ascending and by its highest when descending. ring_hotspots is the count of the mineral's hotspots in one ring: ascending goes by the ring with the fewest and descending by the ring with the most, whichever rings the search asked about, and a ring for which Spansh lists none of the mineral does not count. orbital_synchronicity_days is the size of the difference between the orbital and the rotational period. The values in credits are Spansh's own figures. Words are in the order of Spansh's own words, character by character, capitals before small letters: so reserve_level, spectral_class and luminosity_class go by the word and not by rank or heat, and the hottest stars are asked for with surface_temperature_k, descending. The system_ orders are of the body's system, and system is its name. updated_at is when Spansh's record was updated, not when a player was there. Keep sort_by, sort_direction and sort_name the same from page to page: a later page asked with another order skips or repeats rows."`
	sortDirectionArgs
	SortName string `json:"sort_name,omitempty" jsonschema:"The one thing that sort_by goes by, by its name, for the five orders that need it; no other order takes it. material_percent: a raw material, for example Polonium. atmosphere_percent: a gas of the atmosphere, for example Carbon dioxide. solid_percent: a part of the solid body, which is Ice, Metal or Rock. signals_of_kind: a kind of surface signal, for example Geological or Planetary Mining Location. ring_hotspots: a mineral, for example Painite. It is matched against Spansh's list for that order, ignoring case, spaces and punctuation; a name the list lacks is refused, and the refusal gives the names to choose from."`
}

// order returns the order the arguments ask for, as given.
func (a bodySortArgs) order() search.SortOrder[search.BodyOrder] {
	return search.SortOrder[search.BodyOrder]{By: a.SortBy, Direction: a.SortDirection, Name: a.SortName}
}

// starSortArgs are the arguments of the order of find_stars.
type starSortArgs struct {
	SortBy search.StarOrder `json:"sort_by,omitempty" jsonschema:"The order of the rows. Left out, by distance: nearest first, unless sort_direction is descending. Every order but distance needs sort_direction, and each row then gives in sort_value what it was sorted by. ring_hotspots needs sort_name too. A sort adds no ring and no belt to a row: sort_value holds what the row was sorted by. Rows for which Spansh has no value stand last in both directions. Rows with the same value are nearest first. A star with several rings or belts is placed by its lowest value when ascending and by its highest when descending. ring_hotspots is the count of the mineral's hotspots in one ring: ascending goes by the ring with the fewest and descending by the ring with the most, and a ring for which Spansh lists none of the mineral does not count. orbital_synchronicity_days is the size of the difference between the orbital and the rotational period. The values in credits are Spansh's own figures. Words are in the order of Spansh's own words, character by character, capitals before small letters: so spectral_class and luminosity_class go by the word and not by heat or brightness, and the hottest stars are asked for with surface_temperature_k, descending. The system_ orders are of the star's system, and system is its name. updated_at is when Spansh's record was updated, not when a player was there. Keep sort_by, sort_direction and sort_name the same from page to page: a later page asked with another order skips or repeats rows."`
	sortDirectionArgs
	SortName string `json:"sort_name,omitempty" jsonschema:"The mineral that sort_by ring_hotspots goes by, by its name, for example Painite. That order needs it, and no other order takes it. It is matched against Spansh's list of ring hotspot minerals, ignoring case, spaces and punctuation; a name the list lacks is refused, and the refusal gives the names to choose from."`
}

// order returns the order the arguments ask for, as given.
func (a starSortArgs) order() search.SortOrder[search.StarOrder] {
	return search.SortOrder[search.StarOrder]{By: a.SortBy, Direction: a.SortDirection, Name: a.SortName}
}
