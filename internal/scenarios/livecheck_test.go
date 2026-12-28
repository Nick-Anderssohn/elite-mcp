package scenarios_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/scenarios"
)

// liveAnswer is an answer of commander_status as a real folder could give
// it, with every part known.
func liveAnswer() map[string]any {
	return map[string]any{
		"commander": "Test Pilot", "system": "Sol", "system_seen_at": "2026-12-02T09:00:10Z",
		"docked": true, "landed": false, "on_foot": false,
		"ship":    map[string]any{"type": "Cobra Mk III", "type_code": "cobramkiii", "name": "Made Up", "ident": "TP-01"},
		"credits": 5.0, "credits_source": "status_file", "legal_state": "Clean",
		"as_of": "2026-12-02T09:00:15Z", "age_seconds": 0.0, "game_state": "closed", "login_in_progress": false,
		"not_known": []any{}, "warnings": []any{}, "data_source": "journal",
	}
}

// liveLoadoutAnswer is an answer of ship_loadout as a real folder could
// give it, with every part known: a rebuy cost above 0, and a module with
// ammunition, with the note on how old it is.
func liveLoadoutAnswer() map[string]any {
	a := liveAnswer()
	a["modules"] = []any{
		map[string]any{"slot": "FrameShiftDrive", "code": "int_hyperdrive_size5_class5", "grade": 5.0, "grade_progress_percent": 100.0, "blueprint": "FSD_LongRange"},
		map[string]any{"slot": "PowerPlant", "code": "int_powerplant_size5_class2", "grade": 1.0, "grade_progress_percent": 0.0, "blueprint": "PowerPlant_Boosted"},
		liveCannon(),
	}
	a["power"] = map[string]any{"capacity_mw": 15.3, "draw_mw": 9.75, "draw_retracted_mw": 9.0}
	a["max_jump_range_ly"] = 38.75
	a["rebuy_cost_cr"] = 1234500.0
	a["ammunition_note"] = "A note."
	return a
}

// liveCannon is the row of a module with ammunition in its clip and its
// hopper, as liveLoadoutAnswer lists it.
func liveCannon() map[string]any {
	return map[string]any{"slot": "MediumHardpoint2", "code": "hpt_multicannon_gimbal_medium", "ammo_in_clip": 90.0, "ammo_in_hopper": 2100.0}
}

// livePlainAnswer is liveLoadoutAnswer asked for the modules with no
// engineering.
func livePlainAnswer() map[string]any {
	a := liveLoadoutAnswer()
	a["modules"] = []any{map[string]any{"slot": "LifeSupport", "code": "int_lifesupport_size4_class1"}}
	return a
}

// liveRouteAnswer is an answer of plotted_route as a real folder could give
// it, on a route with stops ahead.
func liveRouteAnswer() map[string]any {
	a := liveAnswer()
	a["has_route"], a["on_route"], a["jumps_left"], a["stops_total"] = true, true, 2.0, 2.0
	a["player_system"] = "Orange Example"
	a["stops"] = []any{
		map[string]any{"system": "Red Example", "star_class": "M"},
		map[string]any{"system": "Dwarf Example", "star_class": "DA"},
	}
	return a
}

// liveMaterialsAnswer is an answer of materials as a real folder could give
// it: one row, the encoded grade 5 material at its cap.
func liveMaterialsAnswer() map[string]any {
	a := liveAnswer()
	a["materials"] = []any{map[string]any{
		"symbol": "dataminedwake", "category": "encoded", "grade": 5.0, "count": 100.0, "cap": 100.0, "room": 0.0, "at_cap": true,
	}}
	a["list_as_of"], a["changes_since_list"], a["total_kinds"] = "2026-12-02T09:00:05Z", 2.0, 1.0
	return a
}

// liveCargoAnswer is an answer of ship_cargo as a real folder could give
// it, with every part known.
func liveCargoAnswer() map[string]any {
	a := liveAnswer()
	a["cargo_source"], a["used_t"], a["capacity_t"], a["room_t"], a["stolen_total"] = "journal", 10.0, 64.0, 54.0, 2.0
	a["items"] = []any{map[string]any{"name": "gold", "code": "gold", "count": 10.0, "stolen_count": 2.0, "for_a_mission": false}}
	return a
}

// liveCargoRow is a row of ship_cargo as a real folder could give it: 4
// units of goods, marked as Powerplay goods or not.
func liveCargoRow(powerplay bool) map[string]any {
	return map[string]any{"name": "goods", "code": "goods", "count": 4.0, "stolen_count": 0.0, "for_a_mission": false, "powerplay_good": powerplay}
}

// livePowerplayCargoAnswer is an answer of ship_cargo, as CG3 asks it, as a
// real folder could give it: 10 tons, 4 of them goods that are marked, and 6
// of gold, which are not.
func livePowerplayCargoAnswer() map[string]any {
	a := liveAnswer()
	a["cargo_source"], a["used_t"], a["capacity_t"], a["room_t"], a["stolen_total"], a["powerplay_total"] = "journal", 10.0, 64.0, 54.0, 0.0, 4.0
	a["items"] = []any{
		map[string]any{"name": "gold", "code": "gold", "count": 6.0, "stolen_count": 0.0, "for_a_mission": false, "powerplay_good": false},
		liveCargoRow(true),
	}
	return a
}

// liveEngineersAnswer is an answer of engineers as a real folder could give
// it: one row, an engineer unlocked, with every part known.
func liveEngineersAnswer() map[string]any {
	a := liveAnswer()
	a["engineers"] = []any{map[string]any{
		"name": "Felicity Farseer", "status": "unlocked", "rank": 3.0, "rank_progress_percent": 62.0,
		"system": "Deciat", "on_foot": false, "how_to_unlock": "Hand over a material at the workshop.",
		"how_to_raise_rank": "Engineer modules at the workshop.",
	}}
	a["progress_as_of"], a["total"] = "2026-12-02T09:00:06Z", 1.0
	return a
}

// liveGrades returns the grades of an entry of engineering_plan, from grade
// 1, with the rolls given; the grades of marked are marked
// rank_must_rise_first.
func liveGrades(rolls []float64, marked ...int) []any {
	out := make([]any, len(rolls))
	for i, r := range rolls {
		out[i] = map[string]any{"grade": float64(i + 1), "rolls": r, "rank_must_rise_first": slices.Contains(marked, i+1)}
	}
	return out
}

// livePlanEntries returns the two entries of livePlanAnswer, each of five
// grades at rank 5, counted exactly.
func livePlanEntries() []any {
	entry := map[string]any{"label": "Entry 1: Thrusters", "module": "Thrusters", "blueprint": "Dirty Drive Tuning", "target_grade": 5.0, "rolls": 16.0,
		"grades": liveGrades([]float64{1, 2, 3, 4, 5}), "estimate": false}
	return []any{entry, row(entry, map[string]any{"label": "Entry 2: Power Plant"})}
}

// liveMarkedEntries returns the entries of livePlanAnswer with a grade of the
// first marked rank_must_rise_first: an estimate, with the extra rolls to make
// first.
func liveMarkedEntries() []any {
	entries := livePlanEntries()
	entries[0] = row(entries[0].(map[string]any), map[string]any{
		"grades": liveGrades([]float64{1, 2, 3, 4, 5}, 5), "estimate": true, "extra_rolls": liveExtraRolls(4.0, 3.0),
	})
	return entries
}

// liveExtraRolls returns the extra_rolls of an entry: one row, of the grade
// and the rolls given.
func liveExtraRolls(grade, rolls any) []any {
	return []any{map[string]any{"grade": grade, "rolls": rolls}}
}

// livePlanAnswer is an answer of engineering_plan as a real folder could
// give it: two entries, and the materials they need with what is held.
func livePlanAnswer() map[string]any {
	a := liveAnswer()
	a["entries"] = livePlanEntries()
	a["materials"] = []any{
		map[string]any{"symbol": "arsenic", "need": 5.0, "held": 2.0, "shortfall": 3.0},
		map[string]any{"symbol": "chemicalprocessors", "need": 2.0, "held": 30.0, "shortfall": 0.0},
	}
	a["rolls_total"], a["estimate"], a["kinds_short"] = 31.0, false, 1.0
	return a
}

// liveRankRiseAnswer is an answer of engineering_plan as a real folder could
// give it for EP3 and EP5: one entry on a kind of module, at rank 3 with the
// engineer, which rises along the plan, so that the plan is an estimate, and
// the note that says so.
func liveRankRiseAnswer() map[string]any {
	a := livePlanAnswer()
	a["entries"] = []any{liveRankRiseEntry(nil)}
	a["rolls_total"], a["estimate"] = 22.0, true
	a["rank_rise_note"] = "A note."
	return a
}

// liveRankRiseEntry returns the entry of liveRankRiseAnswer with change, its
// grades of marked marked rank_must_rise_first.
func liveRankRiseEntry(change map[string]any, marked ...int) map[string]any {
	return row(map[string]any{
		"label": "Entry 1: Frame Shift Drive", "module": "Frame Shift Drive", "blueprint": "Increased FSD Range", "target_grade": 5.0,
		"engineer": "Felicity Farseer", "engineer_rank": 3.0, "rolls": 22.0, "estimate": true,
		"grades": liveGrades([]float64{3, 4, 5, 5, 5}, marked...),
	}, change)
}

// liveTradeAnswer is an answer of material_trade as a real folder could give
// it: the target, and one option that gives the whole count.
func liveTradeAnswer() map[string]any {
	a := liveAnswer()
	a["target"] = map[string]any{"name": "Datamined Wake Exceptions", "symbol": "dataminedwake", "category": "encoded", "grade": 5.0, "held": 0.0, "cap": 100.0, "room": 100.0}
	a["trader_kind"], a["count_asked"], a["count_planned"] = "encoded", 10.0, 10.0
	a["options"] = []any{map[string]any{
		"pay":       map[string]any{"name": "Eccentric Hyperspace Trajectories", "symbol": "hyperspacetrajectories", "grade": 4.0},
		"pay_count": 60.0, "receive_count": 10.0, "gives_whole_count": true, "batch_pay": 6.0, "batch_receive": 1.0, "held": 60.0, "left_after": 0.0,
	}}
	a["holdings_as_of"], a["changes_since_list"] = "2026-12-02T09:00:05Z", 0.0
	return a
}

// liveSynthesisAnswer is an answer of synthesis as a real folder could give
// it: two recipes of one kind, one that can be made twice and one that
// lacks a material.
func liveSynthesisAnswer() map[string]any {
	a := liveAnswer()
	a["recipes"] = []any{
		map[string]any{"kind": "FSD Injection", "grade": "basic", "effect": "+25% Jump Range", "times_possible": 2.0, "ingredients": []any{
			map[string]any{"name": "Carbon", "needed": 1.0, "held": 5.0},
			map[string]any{"name": "Vanadium", "needed": 1.0, "held": 2.0},
		}},
		map[string]any{"kind": "FSD Injection", "grade": "standard", "times_possible": 0.0, "ingredients": []any{
			map[string]any{"name": "Carbon", "needed": 1.0, "held": 5.0},
			map[string]any{"name": "Cadmium", "needed": 2.0, "held": 1.0, "missing": 1.0},
		}},
	}
	a["holdings_as_of"], a["changes_since_list"] = "2026-12-02T09:00:05Z", 0.0
	a["times_possible_note"], a["recipes_note"] = "A note.", "A note."
	return a
}

// liveSynthesisRecipe returns the first recipe of liveSynthesisAnswer with a
// change, as the one recipe of an answer.
func liveSynthesisRecipe(change map[string]any) []any {
	return []any{row(liveSynthesisAnswer()["recipes"].([]any)[0].(map[string]any), change)}
}

// liveMissionsAnswer is an answer of missions as a real folder could give
// it: two missions, one with its details and one without.
func liveMissionsAnswer() map[string]any {
	a := liveAnswer()
	a["missions"] = []any{
		map[string]any{"name": "Deliver 20 units of Gold", "status": "active", "faction": "Mother Gaia",
			"expires_at": "2026-12-04T09:00:00Z", "destination_system": "Barnard's Star", "details_known": true},
		map[string]any{"name": "Mission_Collect", "status": "expired", "expires_at": "2026-12-02T08:00:00Z",
			"details_known": false, "details_missing_because": "It is in no journal file on this PC."},
	}
	a["total"], a["list_as_of"] = 2.0, "2026-12-02T09:00:15Z"
	return a
}

// liveVouchersAnswer is an answer of unclaimed_vouchers as a real folder
// could give it: a faction of each kind, and their sums.
func liveVouchersAnswer() map[string]any {
	a := liveAnswer()
	a["bounties"] = []any{
		map[string]any{"faction": "Mother Gaia", "estimated_cr": 12000.0},
		map[string]any{"faction": "Sol Workers' Party", "estimated_cr": 5000.0},
	}
	a["combat_bonds"] = []any{map[string]any{"faction": "Sol Constitution Party", "estimated_cr": 20000.0}}
	a["estimated_bounties_cr"], a["estimated_combat_bonds_cr"], a["estimated_total_cr"] = 17000.0, 20000.0, 37000.0
	a["counts_from"], a["counts_from_reason"] = "2026-11-02T09:00:00Z", "look_back_limit"
	return a
}

// liveRanksAnswer is an answer of commander_ranks as a real folder could
// give it: the eight ladders, every part known.
func liveRanksAnswer() map[string]any {
	a := liveAnswer()
	var rows []any
	for _, l := range []string{"combat", "trade", "exploration", "mercenary", "exobiologist", "cqc", "federation", "empire"} {
		rows = append(rows, map[string]any{"ladder": l, "rank": 3.0, "name": "Competent", "next_name": "Expert", "at_top": false,
			"progress_percent": 41.0, "progress_as_of": "2026-12-02T09:00:06Z"})
	}
	a["ranks"], a["ranks_as_of"] = rows, "2026-12-02T09:00:06Z"
	return a
}

// liveShipsAnswer is an answer of stored_ships as a real folder could give
// it: the ship flown, one ship at a station, named, and one in transit, with
// no name, each with the rebuy cost of its last loadout.
func liveShipsAnswer() map[string]any {
	a := liveAnswer()
	a["flying"] = a["ship"]
	delete(a, "ship")
	a["ships"] = []any{
		map[string]any{"type": "Type-6 Transporter", "type_code": "type6", "id": 4.0, "system": "Alpha Centauri", "in_transit": false,
			"name": "Made Up Two", "ident": "TP-04", "rebuy_cost_cr": 50000.0, "rebuy_as_of": "2026-12-01T09:00:16Z"},
		map[string]any{"type": "Python", "type_code": "python", "id": 6.0, "in_transit": true, "ident": "TP-06",
			"rebuy_cost_cr": 2860000.0, "rebuy_as_of": "2026-11-30T09:00:16Z"},
	}
	a["total"], a["page"], a["list_as_of"] = 2.0, 0.0, "2026-12-02T09:00:15Z"
	return a
}

// liveStoredLoadoutAnswer is an answer of ship_loadout about a ship in
// storage, named by its id, as a real folder could give it: its loadout and
// capacity, no draw, and the draw listed in not_known.
func liveStoredLoadoutAnswer() map[string]any {
	a := liveLoadoutAnswer()
	a["ship_in_storage"] = true
	a["power"] = map[string]any{"capacity_mw": 15.3, "capacity_source": "table"}
	a["not_known"] = notKnown("power.draw_mw")
	return a
}

// liveStoredPlanAnswer is an answer of engineering_plan for a ship in
// storage, named by its id, as a real folder could give it.
func liveStoredPlanAnswer() map[string]any {
	a := livePlanAnswer()
	a["ship_in_storage"], a["loadout_as_of"] = true, "2026-11-30T09:00:16Z"
	return a
}

// liveModulesAnswer is an answer of stored_modules as SM1 asks it, as a
// real folder could give it: one 5A drive, of three modules stored.
func liveModulesAnswer() map[string]any {
	a := liveAnswer()
	a["modules"] = []any{map[string]any{"name": "Frame Shift Drive", "class": 5.0, "rating": "A", "code": "int_hyperdrive_size5_class5", "system": "Sol"}}
	a["total"], a["stored_total"], a["page"] = 1.0, 3.0, 0.0
	return a
}

// livePledgeAnswer is an answer of powerplay_status as a real folder could
// give it: pledged, with every figure known.
func livePledgeAnswer() map[string]any {
	a := liveAnswer()
	a["pledged"], a["pledge_as_of"], a["pledged_power"] = true, "2026-12-02T09:00:12Z", "Made Up Power"
	a["rank"], a["rank_as_of"], a["merits"], a["merits_as_of"] = 4.0, "2026-12-02T09:00:12Z", 10650.0, "2026-12-02T09:00:12Z"
	a["pledged_since"], a["next_rank_merits"], a["merits_to_next_rank"] = "2026-11-02T09:00:12Z", 15000.0, 4350.0
	a["cycle_started"], a["cycle_ends"] = "2026-11-26T07:00:00Z", "2026-12-03T07:00:00Z"
	a["merits_this_cycle"], a["cycle_merits_counted_from"], a["cycle_merits_counted_from_reason"] = 450.0, "2026-11-26T07:00:00Z", "cycle_start"
	return a
}

// liveReputationAnswer is an answer of commander_ranks as a real folder
// could give it, with the reputation with the four superpowers.
func liveReputationAnswer() map[string]any {
	a := liveRanksAnswer()
	a["reputation"] = []any{
		map[string]any{"superpower": "federation", "value": 35.0, "standing": "friendly"},
		map[string]any{"superpower": "empire", "value": -100.0, "standing": "hostile"},
		map[string]any{"superpower": "alliance", "value": 100.0, "standing": "allied"},
		map[string]any{"superpower": "independent", "value": 0.5, "standing": "neutral"},
	}
	a["reputation_as_of"] = "2026-12-02T09:00:06Z"
	return a
}

// livePoliticsAnswer is an answer of current_system_politics as a real
// folder could give it: a system the player's Power controls, two factions
// and a war between them.
func livePoliticsAnswer() map[string]any {
	a := liveAnswer()
	faction := func(name string, influence float64, controls bool) map[string]any {
		return map[string]any{
			"name": name, "influence": influence, "reputation": 12.5, "controls_system": controls,
			"active_states": []any{"War"}, "pending_states": []any{}, "recovering_states": []any{},
		}
	}
	a["politics_as_of"], a["controlling_faction"] = "2026-12-02T09:00:10Z", "Mother Gaia"
	a["powerplay"] = map[string]any{
		"state": "Fortified", "controlling_power": "Made Up Power", "powers": []any{"Made Up Power", "Another Made Up Power"},
		"conflict_progress": []any{}, "pledged_power": "Made Up Power", "controlled_by_pledged_power": true, "pledged_power_present": true,
	}
	a["factions"] = []any{faction("Mother Gaia", 0.6, true), faction("Sol Workers' Party", 0.4, false)}
	a["conflicts"] = []any{map[string]any{
		"type": "war", "status": "active",
		"faction_1": map[string]any{"name": "Mother Gaia", "days_won": 2.0}, "faction_2": map[string]any{"name": "Sol Workers' Party", "days_won": 0.0},
	}}
	return a
}

// liveSignalsAnswer is an answer of current_system_signals as a real folder
// could give it: a station, the fleet carriers as one row with no name, and
// a signal source.
func liveSignalsAnswer() map[string]any {
	a := liveAnswer()
	a["listed_since"], a["signals_as_of"] = "2026-12-02T09:00:05Z", "2026-12-02T09:00:10Z"
	a["signals"] = []any{
		map[string]any{"type": "StationCoriolis", "name": "Abraham Lincoln", "count": 1.0},
		map[string]any{"type": "FleetCarrier", "count": 3.0},
		map[string]any{"type": "USS", "name": "Unidentified signal source", "count": 1.0, "expires_at": "2026-12-02T10:00:00Z", "expired": false},
	}
	a["signals_total"], a["total"], a["page"] = 3.0, 3.0, 0.0
	return a
}

// liveCrimesAnswer is an answer of fines_and_bounties as a real folder could
// give it: a row of each kind, a payment line that cleared no row, and the
// sums, which that record alone does not withhold.
func liveCrimesAnswer() map[string]any {
	a := liveAnswer()
	a["counts_from"], a["counts_from_reason"] = "2026-11-02T09:00:00Z", "look_back_limit"
	a["fines"] = []any{map[string]any{
		"faction": "Mother Gaia", "system": "Sol", "estimated_cr": 500.0, "crimes": 1.0,
		"latest_crime_at": "2026-12-01T18:05:00Z", "game_version": "4.4.2.1",
	}}
	a["bounties_on_player"] = []any{map[string]any{
		"faction": "Sol Workers' Party", "estimated_cr": 3000.0, "crimes": 2.0, "latest_crime_at": "2026-12-01T18:10:00Z",
	}}
	a["crime_records"] = []any{map[string]any{"line": "PayBounties", "written_at": "2026-12-01T18:30:00Z", "all_fines": false}}
	a["estimated_fines_cr"], a["estimated_bounties_on_player_cr"], a["estimated_owed_cr"] = 500.0, 3000.0, 3500.0
	a["payments_matching_nothing"] = 1.0
	return a
}

// liveTradeLogAnswer is an answer of trade_log as a real folder could give
// it: two sales with a mark, one of goods bought with its profit and one of
// goods not bought with none, their totals, a row per commodity and a
// smuggling price each.
func liveTradeLogAnswer() map[string]any {
	a := liveAnswer()
	a["counts_from"], a["counts_from_reason"] = "2026-11-02T09:00:00Z", "look_back_limit"
	a["trades"] = []any{
		map[string]any{
			"traded_at": "2026-12-01T18:24:00Z", "kind": "sell", "commodity": "Narcotics", "commodity_code": "basicnarcotics",
			"count": 4.0, "price_cr": 4500.0, "total_cr": 18000.0, "avg_price_paid_cr": 2000.0, "profit_cr": 10000.0,
			"black_market": true, "illegal": true, "station": "Hutton Orbital", "system": "Alpha Centauri",
		},
		map[string]any{
			"traded_at": "2026-12-01T18:05:00Z", "kind": "sell", "commodity": "Personal Weapons", "commodity_code": "personalweapons",
			"count": 3.0, "price_cr": 4000.0, "total_cr": 12000.0, "avg_price_paid_cr": 0.0, "not_bought": true, "stolen": true,
			"system": "Shinrarta Dezhra",
		},
	}
	a["total"], a["page"] = 2.0, 0.0
	a["totals"] = map[string]any{
		"trades": 2.0, "buys": 0.0, "sales": 2.0, "bought_t": 0.0, "cost_cr": 0.0, "sold_t": 4.0, "revenue_cr": 18000.0,
		"profit_cr": 10000.0, "sold_not_bought_t": 3.0, "revenue_not_bought_cr": 12000.0,
	}
	a["commodity_totals"] = []any{
		map[string]any{"commodity": "Narcotics", "commodity_code": "basicnarcotics", "sales": 1.0, "sold_t": 4.0, "revenue_cr": 18000.0},
		map[string]any{"commodity": "Personal Weapons", "commodity_code": "personalweapons", "sales": 1.0, "sold_not_bought_t": 3.0},
	}
	a["latest_smuggling_prices"] = []any{
		map[string]any{"commodity": "Narcotics", "price_cr": 4500.0, "black_market": true, "illegal": true, "sales": 1.0},
		map[string]any{"commodity": "Personal Weapons", "price_cr": 4000.0, "stolen": true, "sales": 1.0},
	}
	return a
}

// liveMarketAnswer is an answer of current_market as a real folder could
// give it: the market of the station the player is at, one commodity in
// stock and one wanted, every figure and flag given, and a count of those
// left out.
func liveMarketAnswer() map[string]any {
	a := liveAnswer()
	a["station"], a["station_type"], a["system"] = "Abraham Lincoln", "Orbis", "Sol"
	a["market_as_of"], a["player_at_this_station"] = "2026-12-02T09:01:00Z", true
	a["commodities"] = []any{liveMarketRow(nil), liveMarketRow(map[string]any{
		"name": "Water", "code": "water", "category": "Chemicals", "buy_price_cr": 0.0, "sell_price_cr": 300.0,
		"mean_price_cr": 260.0, "stock": 0.0, "demand": 15000.0, "stock_bracket": 0.0, "demand_bracket": 3.0,
		"producer": false, "consumer": true,
	})}
	a["total"], a["not_traded"], a["page"] = 2.0, 3.0, 0.0
	return a
}

// liveMarketRow is the row of a commodity in stock of liveMarketAnswer, with
// a change.
func liveMarketRow(change map[string]any) map[string]any {
	return row(map[string]any{
		"name": "Gold", "code": "gold", "category": "Metals", "buy_price_cr": 9500.0, "sell_price_cr": 9100.0,
		"mean_price_cr": 9400.0, "stock": 1200.0, "demand": 1.0, "stock_bracket": 2.0, "demand_bracket": 0.0,
		"producer": true, "consumer": false, "rare": false, "illegal_elsewhere": false,
	}, change)
}

// liveExobiologyAnswer is an answer of exobiology_log as a real folder could
// give it: one body named and mapped, with one genus not analysed and one
// species analysed and not sold, whose value is in doubt; one body no line
// named, not mapped, with a species dropped; the unsold figures, a sale
// matched to no analysis, what a death took out, and no_record of a question by
// names.
func liveExobiologyAnswer() map[string]any {
	a := liveAnswer()
	a["counts_from"], a["counts_from_reason"] = "2026-11-02T09:00:00Z", "look_back_limit"
	a["body_records"] = []any{
		map[string]any{
			"system": "Sol", "body": "Mars", "mapped": true, "genera": []any{"Bacterium", "Osseus"}, "genera_not_analysed": []any{"Osseus"},
			"species": []any{liveExobiologySpecies(nil)},
		},
		map[string]any{
			"system": "Sol", "body_id": 0.0, "mapped": false, "genera": []any{},
			"species": []any{map[string]any{"species": "Osseus Fractus", "genus": "Osseus", "progress": "dropped", "base_value_cr": 4027800.0}},
		},
	}
	a["total"], a["page"] = 2.0, 0.0
	a["unsold"] = map[string]any{"species": 1.0, "base_value_cr": 1000000.0, "values_not_known": 0.0, "values_unsure": 1.0}
	a["unmatched_sales"] = map[string]any{"items": 1.0, "value_cr": 5853800.0, "bonus_cr": 0.0}
	a["no_record"] = []any{"Pluto"}
	a["removed_by_deaths"] = map[string]any{
		"species": 3.0, "base_value_cr": 2000000.0, "values_not_known": 1.0, "values_unsure": 1.0, "last_death_at": "2026-11-20T09:00:00Z",
	}
	return a
}

// liveExobiologySpecies is the species analysed and not sold of
// liveExobiologyAnswer, with a change.
func liveExobiologySpecies(change map[string]any) map[string]any {
	return row(map[string]any{
		"genus": "Bacterium", "species": "Bacterium Aurasus", "variant": "Bacterium Aurasus - Grey", "progress": "analysed",
		"base_value_cr": 1000000.0, "value_unsure": "In doubt.", "sold": false,
	}, change)
}

// liveCareerStatisticsAnswer is an answer of career_statistics as a real
// folder could give it: one section with a whole number, a decimal and a count
// of what is not shown, both counts of the answer's own, and a name not found
// with the sections to choose from.
func liveCareerStatisticsAnswer() map[string]any {
	a := liveAnswer()
	a["statistics_as_of"] = "2026-12-02T09:00:07Z"
	a["statistics"] = []any{
		map[string]any{"section": "Exploration", "figures": map[string]any{"Systems_Visited": 12.0, "Greatest_Distance_From_Start": 1234.5}, "not_shown": 1.0},
	}
	a["sections_left_out"], a["values_outside_sections"] = 1.0, 1.0
	a["sections_not_found"], a["section_names"] = []any{"Piracy"}, []any{"Bank_Account", "Exploration"}
	return a
}

// liveFactionReputationAnswer is an answer of faction_reputation as a real
// folder could give it, with one faction. It has both the count of those at 0
// and the names not seen, which no one answer gives, so that the rules on
// each are asked of every scenario.
func liveFactionReputationAnswer() map[string]any {
	a := liveAnswer()
	a["counts_from"], a["counts_from_reason"] = "2026-11-02T09:00:00Z", "look_back_limit"
	a["faction_records"] = []any{
		map[string]any{"faction": "Mother Gaia", "reputation": 12.5, "system": "Sol", "seen_at": "2026-12-01T09:00:10Z"},
	}
	a["total"], a["page"], a["at_zero"], a["not_seen"] = 1.0, 0.0, 3.0, []any{"Example Nomads"}
	return a
}

// notKnown returns a not_known list that names each of parts.
func notKnown(parts ...string) []any {
	out := make([]any, len(parts))
	for i, p := range parts {
		out[i] = map[string]any{"part": p, "why": "It is in no journal file on this PC."}
	}
	return out
}

// TestLiveChecks checks each LiveCheck: a right answer passes, a part that
// is left out and listed in not_known passes, and each break gives a finding
// that names the field broken.
func TestLiveChecks(t *testing.T) {
	modules := func(rows ...map[string]any) []any {
		out := make([]any, len(rows))
		for i, r := range rows {
			out[i] = r
		}
		return out
	}
	fsd := map[string]any{"slot": "FrameShiftDrive", "code": "int_hyperdrive_size5_class5", "grade": 5.0, "grade_progress_percent": 20.0}
	material := func(change map[string]any) map[string]any {
		return row(liveMaterialsAnswer()["materials"].([]any)[0].(map[string]any), change)
	}
	engineer := func(change map[string]any) []any {
		return []any{row(liveEngineersAnswer()["engineers"].([]any)[0].(map[string]any), change)}
	}
	// marked is the change that gives a plan one entry with grade 4 marked
	// rank_must_rise_first, and change in that entry.
	marked := func(change map[string]any) map[string]any {
		return map[string]any{"entries": []any{liveRankRiseEntry(change, 4)}}
	}
	tradeOption := func(change map[string]any) []any {
		return []any{row(liveTradeAnswer()["options"].([]any)[0].(map[string]any), change)}
	}
	missionRow := func(change map[string]any) []any {
		rows := append([]any(nil), liveMissionsAnswer()["missions"].([]any)...)
		rows[0] = row(rows[0].(map[string]any), change)
		return rows
	}
	rankRow := func(change map[string]any) []any {
		rows := append([]any(nil), liveRanksAnswer()["ranks"].([]any)...)
		rows[0] = row(rows[0].(map[string]any), change)
		return rows
	}
	// ship returns the ship of liveAnswer with a change, under key.
	ship := func(key string, change map[string]any) map[string]any {
		return map[string]any{key: row(liveAnswer()["ship"].(map[string]any), change)}
	}
	// shipRow returns the stored ships of liveShipsAnswer with a change to the
	// first.
	shipRow := func(change map[string]any) map[string]any {
		rows := append([]any(nil), liveShipsAnswer()["ships"].([]any)...)
		rows[0] = row(rows[0].(map[string]any), change)
		return map[string]any{"ships": rows}
	}
	// rebuyRow returns the stored ships of liveShipsAnswer with a change to
	// the first, and the other changes of the answer.
	rebuyRow := func(change map[string]any, answer map[string]any) map[string]any {
		return row(shipRow(change), answer)
	}
	storedModule := func(change map[string]any) []any {
		return modules(row(map[string]any{"slot": "PowerPlant", "code": "int_powerplant_size5_class2"}, change))
	}
	reputationRow := func(i int, change map[string]any) []any {
		rows := append([]any(nil), liveReputationAnswer()["reputation"].([]any)...)
		rows[i] = row(rows[i].(map[string]any), change)
		return rows
	}
	politicsFaction := func(i int, change map[string]any) []any {
		rows := append([]any(nil), livePoliticsAnswer()["factions"].([]any)...)
		rows[i] = row(rows[i].(map[string]any), change)
		return rows
	}
	systemPowerplay := func(change map[string]any) map[string]any {
		return row(livePoliticsAnswer()["powerplay"].(map[string]any), change)
	}
	warSide := func(key string, change map[string]any) []any {
		war := livePoliticsAnswer()["conflicts"].([]any)[0].(map[string]any)
		return []any{row(war, map[string]any{key: row(war[key].(map[string]any), change)})}
	}
	notPledged := map[string]any{
		"pledged": false, "pledge_as_of": nil, "pledged_power": nil, "rank": nil, "rank_as_of": nil, "merits": nil, "merits_as_of": nil,
		"pledged_since": nil, "next_rank_merits": nil, "merits_to_next_rank": nil, "merits_this_cycle": nil,
		"cycle_merits_counted_from": nil, "cycle_merits_counted_from_reason": nil,
		"no_powerplay_line_since": "2026-06-05T09:00:00Z", "no_powerplay_line_since_reason": "look_back_limit",
	}
	left := map[string]any{
		"pledged": false, "pledged_power": nil, "rank": nil, "rank_as_of": nil, "merits": nil, "merits_as_of": nil,
		"pledged_since": nil, "next_rank_merits": nil, "merits_to_next_rank": nil, "merits_this_cycle": nil,
		"cycle_merits_counted_from": nil, "cycle_merits_counted_from_reason": nil,
	}
	// liveTrade returns the trades of liveTradeLogAnswer with a change to
	// the first.
	liveTrade := func(change map[string]any) map[string]any {
		rows := append([]any(nil), liveTradeLogAnswer()["trades"].([]any)...)
		rows[0] = row(rows[0].(map[string]any), change)
		return map[string]any{"trades": rows}
	}
	// liveSmugglingPrice returns the smuggling prices of liveTradeLogAnswer
	// with a change to the first.
	liveSmugglingPrice := func(change map[string]any) map[string]any {
		rows := append([]any(nil), liveTradeLogAnswer()["latest_smuggling_prices"].([]any)...)
		rows[0] = row(rows[0].(map[string]any), change)
		return map[string]any{"latest_smuggling_prices": rows}
	}
	liveTotals := func(change map[string]any) map[string]any {
		return map[string]any{"totals": row(liveTradeLogAnswer()["totals"].(map[string]any), change)}
	}
	// marketNotKnown is an answer of current_market whose market is not
	// known: no row, total, count or station, and the market listed.
	marketNotKnown := map[string]any{
		"station": nil, "station_type": nil, "system": nil, "market_as_of": nil, "player_at_this_station": nil,
		"commodities": []any{}, "total": nil, "not_traded": nil, "not_known": notKnown("market"),
	}
	tradesNotKnown := map[string]any{
		"counts_from": nil, "counts_from_reason": nil, "trades": []any{}, "total": nil, "page": nil, "totals": nil,
		"commodity_totals": []any{}, "latest_smuggling_prices": []any{}, "not_known": notKnown("trades"),
	}
	// exobiologyNotKnown is an answer of exobiology_log whose log is not
	// known: no record, figure or count, and the log listed.
	exobiologyNotKnown := map[string]any{
		"counts_from": nil, "counts_from_reason": nil, "body_records": []any{}, "total": nil, "page": nil,
		"unsold": nil, "unmatched_sales": nil, "removed_by_deaths": nil, "no_record": nil, "not_known": notKnown("body_records"),
	}
	// exobiologyRecord returns the body records of liveExobiologyAnswer with
	// a change to the first.
	exobiologyRecord := func(change map[string]any) map[string]any {
		rows := append([]any(nil), liveExobiologyAnswer()["body_records"].([]any)...)
		rows[0] = row(rows[0].(map[string]any), change)
		return map[string]any{"body_records": rows}
	}
	// exobiologySpecies returns the body records of liveExobiologyAnswer with
	// the first record's species changed.
	exobiologySpecies := func(change map[string]any) map[string]any {
		return exobiologyRecord(map[string]any{"species": []any{liveExobiologySpecies(change)}})
	}
	exobiologyUnsold := func(change map[string]any) map[string]any {
		return map[string]any{"unsold": row(liveExobiologyAnswer()["unsold"].(map[string]any), change)}
	}
	removedByDeaths := func(change map[string]any) map[string]any {
		return map[string]any{"removed_by_deaths": row(liveExobiologyAnswer()["removed_by_deaths"].(map[string]any), change)}
	}
	unmatchedSales := func(change map[string]any) map[string]any {
		return map[string]any{"unmatched_sales": row(liveExobiologyAnswer()["unmatched_sales"].(map[string]any), change)}
	}
	// careerNotKnown is an answer of career_statistics whose statistics are
	// not known, and factionsNotKnown one of faction_reputation whose record
	// is not: an empty list, listed, and nothing else of the tool's own.
	careerNotKnown := map[string]any{
		"statistics_as_of": nil, "statistics": []any{}, "sections_left_out": nil, "values_outside_sections": nil,
		"sections_not_found": nil, "section_names": nil, "not_known": notKnown("statistics"),
	}
	factionsNotKnown := map[string]any{
		"counts_from": nil, "counts_from_reason": nil, "faction_records": []any{}, "total": nil, "page": nil,
		"at_zero": nil, "not_seen": nil, "not_known": notKnown("faction_records"),
	}
	// statisticsSection returns the statistics of liveCareerStatisticsAnswer
	// with a change to their section.
	statisticsSection := func(change map[string]any) map[string]any {
		return map[string]any{"statistics": []any{row(liveCareerStatisticsAnswer()["statistics"].([]any)[0].(map[string]any), change)}}
	}
	// factionRow is the faction of liveFactionReputationAnswer with a change,
	// and factionRows the list of such rows, each with a figure of its own.
	factionRow := func(change map[string]any) map[string]any {
		return row(liveFactionReputationAnswer()["faction_records"].([]any)[0].(map[string]any), change)
	}
	factionChange := func(change map[string]any) map[string]any {
		return map[string]any{"faction_records": []any{factionRow(change)}}
	}
	factionRows := func(figures ...float64) map[string]any {
		rows := make([]any, len(figures))
		for i, f := range figures {
			rows[i] = factionRow(map[string]any{"reputation": f})
		}
		return map[string]any{"faction_records": rows, "total": float64(len(rows))}
	}
	// oneRecord is the first record of liveExobiologyAnswer alone: every
	// species of it analysed and not sold.
	oneRecord := map[string]any{"body_records": liveExobiologyAnswer()["body_records"].([]any)[:1], "total": 1.0}
	nothingTraded := map[string]any{
		"trades": []any{}, "total": 0.0, "commodity_totals": []any{}, "latest_smuggling_prices": []any{},
		"totals": map[string]any{"trades": 0.0, "buys": 0.0, "sales": 0.0},
	}
	purchase := map[string]any{
		"kind": "buy", "commodity": "Narcotics", "commodity_code": "basicnarcotics", "count": 8.0, "price_cr": 2000.0, "total_cr": 16000.0,
	}
	progressNotKnown := map[string]any{
		"progress_as_of": nil, "not_known": notKnown("progress"),
		"engineers": engineer(map[string]any{"status": nil, "rank": nil, "rank_progress_percent": nil}),
	}
	signalRow := func(i int, change map[string]any) []any {
		rows := append([]any(nil), liveSignalsAnswer()["signals"].([]any)...)
		rows[i] = row(rows[i].(map[string]any), change)
		return rows
	}
	// sources returns the signals of an answer of SG2: rows, and total that
	// counts them.
	sources := func(rows ...map[string]any) map[string]any {
		list := make([]any, len(rows))
		for i, r := range rows {
			list[i] = r
		}
		return map[string]any{"signals": list, "total": float64(len(rows))}
	}
	source := map[string]any{"type": "USS", "count": 1.0, "expires_at": "2026-12-02T10:00:00Z", "expired": false}
	signalsNotKnown := map[string]any{
		"system": nil, "listed_since": nil, "signals_as_of": nil, "signals": []any{}, "signals_total": nil, "total": nil,
		"not_known": notKnown("system", "signals"),
	}
	// crimeRecords returns records of fines_and_bounties, one of each line
	// named.
	crimeRecords := func(lines ...string) []any {
		out := make([]any, len(lines))
		for i, l := range lines {
			out[i] = map[string]any{"line": l, "written_at": "2026-12-01T18:30:00Z"}
		}
		return out
	}
	// crimesWithheld is an answer of fines_and_bounties without its sums,
	// with not_known saying why; crimesNewForm the same with records of the
	// new form; crimesNothing an answer from a folder of no crime line; and
	// crimesNotKnown one whose fines and bounties are not known.
	crimesWithheld := map[string]any{
		"estimated_fines_cr": nil, "estimated_bounties_on_player_cr": nil, "estimated_owed_cr": nil,
		"not_known": notKnown("estimated_owed_cr"),
	}
	crimesNewForm := row(crimesWithheld, map[string]any{"crime_records": crimeRecords("CommitCrime", "CrimeConfirm", "PayFines")})
	crimesNothing := map[string]any{
		"fines": []any{}, "bounties_on_player": []any{}, "crime_records": []any{}, "payments_matching_nothing": nil,
		"estimated_fines_cr": 0.0, "estimated_bounties_on_player_cr": 0.0, "estimated_owed_cr": 0.0,
	}
	crimesNotKnown := row(crimesWithheld, map[string]any{
		"fines": []any{}, "bounties_on_player": []any{}, "crime_records": []any{}, "payments_matching_nothing": nil,
		"counts_from": nil, "counts_from_reason": nil, "not_known": notKnown("fines_and_bounties"),
	})
	cases := []struct {
		id     string
		name   string
		change map[string]any // nil removes a key
		field  string         // the field a finding must name; "" for none
	}{
		{"PP1", "right", nil, ""},
		{"PP1", "left_their_power", left, ""},
		{"PP1", "no_line", notPledged, ""},
		{"PP1", "pledge_not_known", map[string]any{"pledged": nil, "pledge_as_of": nil, "not_known": notKnown("pledged")}, ""},
		{"PP1", "rank_zero", map[string]any{"rank": 0.0, "next_rank_merits": nil, "merits_to_next_rank": nil, "not_known": notKnown("next_rank_merits")}, ""},
		{"PP1", "figures_no_line_gave", map[string]any{"pledged_power": nil, "rank": nil, "merits": nil, "next_rank_merits": nil,
			"merits_to_next_rank": nil, "not_known": notKnown("pledged_power", "rank", "merits")}, ""},
		{"PP1", "merits_there_and_rank_not_written", map[string]any{"merits_to_next_rank": 0.0}, ""},
		{"PP1", "pledged_as_text", map[string]any{"pledged": "true"}, "pledged"},
		{"PP1", "pledged_left_out", map[string]any{"pledged": nil}, "pledged"},
		{"PP1", "cycle_from_a_wednesday", map[string]any{"cycle_started": "2026-11-25T07:00:00Z", "cycle_ends": "2026-12-02T07:00:00Z"}, "cycle_started"},
		{"PP1", "cycle_at_another_hour", map[string]any{"cycle_started": "2026-11-26T08:00:00Z", "cycle_ends": "2026-12-03T08:00:00Z"}, "cycle_started"},
		{"PP1", "cycle_of_eight_days", map[string]any{"cycle_ends": "2026-12-04T07:00:00Z"}, "cycle_ends"},
		{"PP1", "cycle_left_out", map[string]any{"cycle_started": nil}, "cycle_started"},
		{"PP1", "power_left_out_unlisted", map[string]any{"pledged_power": nil}, "pledged_power"},
		{"PP1", "rank_below_zero", map[string]any{"rank": -1.0}, "rank"},
		{"PP1", "merits_as_text", map[string]any{"merits": "10650"}, "merits"},
		{"PP1", "cycle_merits_left_out", map[string]any{"merits_this_cycle": nil}, "merits_this_cycle"},
		{"PP1", "reason_not_in_the_list", map[string]any{"cycle_merits_counted_from_reason": "last_death"}, "cycle_merits_counted_from_reason"},
		{"PP1", "missing_above_next", map[string]any{"merits_to_next_rank": 15001.0}, "merits_to_next_rank"},
		{"PP1", "missing_below_zero", map[string]any{"merits_to_next_rank": -1.0}, "merits_to_next_rank"},
		{"PP1", "missing_without_next", map[string]any{"next_rank_merits": nil}, "merits_to_next_rank"},
		{"PP1", "next_rank_zero", map[string]any{"next_rank_merits": 0.0, "merits_to_next_rank": nil}, "next_rank_merits"},
		{"PP1", "power_of_one_not_pledged", row(left, map[string]any{"pledged_power": "Made Up Power"}), "pledged_power"},
		{"PP1", "cycle_merits_of_one_not_pledged", row(left, map[string]any{"merits_this_cycle": 0.0}), "merits_this_cycle"},
		{"PP1", "not_pledged_with_no_why", row(notPledged, map[string]any{"no_powerplay_line_since_reason": nil}), "no_powerplay_line_since_reason"},
		{"PP1", "not_pledged_from_the_cycle_start", row(notPledged, map[string]any{"no_powerplay_line_since_reason": "cycle_start"}), "no_powerplay_line_since_reason"},

		{"PP2", "right", notPledged, ""},
		{"PP2", "pledged", nil, ""},
		{"PP2", "cycle_ends_as_a_number", row(notPledged, map[string]any{"cycle_ends": 7.0}), "cycle_ends"},
		{"PP2", "rank_of_one_not_pledged", row(notPledged, map[string]any{"rank": 0.0}), "rank"},

		{"RK2", "right", nil, ""},
		{"RK2", "reputation_not_known", map[string]any{"reputation": []any{}, "reputation_as_of": nil, "not_known": notKnown("reputation")}, ""},
		{"RK2", "a_superpower_left_out", map[string]any{"reputation": reputationRow(2, map[string]any{"value": nil, "standing": nil}),
			"not_known": notKnown("reputation.value")}, ""},
		{"RK2", "empty_unlisted", map[string]any{"reputation": []any{}}, "reputation"},
		{"RK2", "reputation_left_out", map[string]any{"reputation": nil}, "reputation"},
		{"RK2", "reputation_not_a_list", map[string]any{"reputation": "friendly"}, "reputation"},
		{"RK2", "three_rows", map[string]any{"reputation": liveReputationAnswer()["reputation"].([]any)[1:]}, "reputation"},
		{"RK2", "other_order", map[string]any{"reputation": reputationRow(0, map[string]any{"superpower": "empire"})}, "reputation[].superpower"},
		{"RK2", "value_above_100", map[string]any{"reputation": reputationRow(1, map[string]any{"value": 100.5})}, "reputation[].value"},
		{"RK2", "value_as_text", map[string]any{"reputation": reputationRow(1, map[string]any{"value": "35"})}, "reputation[].value"},
		{"RK2", "other_word", map[string]any{"reputation": reputationRow(0, map[string]any{"standing": "honoured"})}, "reputation[].standing"},
		{"RK2", "word_without_value", map[string]any{"reputation": reputationRow(0, map[string]any{"value": nil})}, "reputation[].standing"},
		{"RK2", "value_left_out_unlisted", map[string]any{"reputation": reputationRow(0, map[string]any{"value": nil, "standing": nil})}, "reputation[].value"},

		{"PO1", "right", nil, ""},
		{"PO1", "no_politics_in_the_line", map[string]any{"powerplay": nil, "factions": []any{}, "conflicts": []any{}, "controlling_faction": nil}, ""},
		{"PO1", "politics_not_known", map[string]any{"system": nil, "politics_as_of": nil, "powerplay": nil, "factions": []any{}, "conflicts": []any{},
			"not_known": notKnown("system", "powerplay", "factions", "conflicts")}, ""},
		{"PO1", "not_pledged", map[string]any{"powerplay": systemPowerplay(map[string]any{
			"pledged_power": nil, "controlled_by_pledged_power": nil, "pledged_power_present": nil})}, ""},
		{"PO1", "unoccupied", map[string]any{"powerplay": systemPowerplay(map[string]any{
			"state": "Unoccupied", "controlling_power": nil, "controlled_by_pledged_power": false,
			"conflict_progress": []any{map[string]any{"power": "Made Up Power", "progress": 0.25}}})}, ""},
		{"PO1", "a_faction_without_influence", map[string]any{"factions": politicsFaction(1, map[string]any{"influence": nil})}, ""},
		{"PO1", "system_left_out", map[string]any{"system": nil}, "system"},
		{"PO1", "factions_left_out", map[string]any{"factions": nil}, "factions"},
		{"PO1", "conflicts_not_a_list", map[string]any{"conflicts": "war"}, "conflicts"},
		{"PO1", "faction_name_not_text", map[string]any{"factions": politicsFaction(0, map[string]any{"name": 4.0})}, "factions[].name"},
		{"PO1", "influence_above_1", map[string]any{"factions": politicsFaction(0, map[string]any{"influence": 60.0})}, "factions[].influence"},
		{"PO1", "lowest_first", map[string]any{"factions": politicsFaction(1, map[string]any{"influence": 0.7})}, "factions[].influence"},
		{"PO1", "influence_after_none", map[string]any{"factions": politicsFaction(0, map[string]any{"influence": nil})}, "factions[].influence"},
		{"PO1", "reputation_below_100", map[string]any{"factions": politicsFaction(1, map[string]any{"reputation": -100.5})}, "factions[].reputation"},
		{"PO1", "two_control", map[string]any{"factions": politicsFaction(1, map[string]any{"controls_system": true})}, "factions[].controls_system"},
		{"PO1", "controls_left_out", map[string]any{"factions": politicsFaction(1, map[string]any{"controls_system": nil})}, "factions[].controls_system"},
		{"PO1", "states_left_out", map[string]any{"factions": politicsFaction(1, map[string]any{"pending_states": nil})}, "factions[].pending_states"},
		{"PO1", "side_left_out", map[string]any{"conflicts": []any{map[string]any{"type": "war", "faction_1": map[string]any{"name": "A"}}}}, "conflicts[].faction_2"},
		{"PO1", "side_without_a_name", map[string]any{"conflicts": warSide("faction_1", map[string]any{"name": nil})}, "conflicts[].faction_1.name"},
		{"PO1", "days_below_zero", map[string]any{"conflicts": warSide("faction_2", map[string]any{"days_won": -1.0})}, "conflicts[].faction_2.days_won"},
		{"PO1", "powerplay_not_an_object", map[string]any{"powerplay": "Fortified"}, "powerplay"},
		{"PO1", "powers_left_out", map[string]any{"powerplay": systemPowerplay(map[string]any{"powers": nil})}, "powerplay.powers"},
		{"PO1", "progress_not_a_list", map[string]any{"powerplay": systemPowerplay(map[string]any{"conflict_progress": "A"})}, "powerplay.conflict_progress"},
		{"PO1", "progress_without_a_power", map[string]any{"powerplay": systemPowerplay(map[string]any{
			"conflict_progress": []any{map[string]any{"progress": 0.5}}})}, "powerplay.conflict_progress[].power"},
		{"PO1", "one_answer_about_the_pledge", map[string]any{"powerplay": systemPowerplay(map[string]any{"pledged_power_present": nil})}, "powerplay.controlled_by_pledged_power"},
		{"PO1", "answers_without_the_power", map[string]any{"powerplay": systemPowerplay(map[string]any{"pledged_power": nil})}, "powerplay.pledged_power"},
		{"PO1", "controlled_said_false", map[string]any{"powerplay": systemPowerplay(map[string]any{"controlled_by_pledged_power": false})}, "powerplay.controlled_by_pledged_power"},
		{"PO1", "controlled_by_another", map[string]any{"powerplay": systemPowerplay(map[string]any{"controlling_power": "Another Made Up Power"})}, "powerplay.controlled_by_pledged_power"},
		{"PO1", "present_said_false", map[string]any{"powerplay": systemPowerplay(map[string]any{"pledged_power_present": false})}, "powerplay.pledged_power_present"},

		{"PO2", "right", nil, ""},
		{"PO2", "lowest_first", map[string]any{"factions": politicsFaction(1, map[string]any{"influence": 0.7})}, "factions[].influence"},
		{"PO3", "right", nil, ""},
		{"PO3", "factions_left_out", map[string]any{"factions": nil}, "factions"},

		{"SG1", "right", nil, ""},
		{"SG1", "nothing_listed", map[string]any{"signals": []any{}, "signals_total": 0.0, "total": 0.0, "signals_as_of": nil}, ""},
		{"SG1", "signals_not_known", signalsNotKnown, ""},
		{"SG1", "a_type_not_on_the_list", map[string]any{"signals": signalRow(0, map[string]any{"type": "Titan", "name": nil})}, ""},
		{"SG1", "system_left_out", map[string]any{"system": nil}, "system"},
		{"SG1", "listed_since_left_out", map[string]any{"listed_since": nil}, "listed_since"},
		{"SG1", "signals_left_out", map[string]any{"signals": nil}, "signals"},
		{"SG1", "signals_not_a_list", map[string]any{"signals": "Combat"}, "signals"},
		{"SG1", "row_without_a_type", map[string]any{"signals": signalRow(0, map[string]any{"type": nil})}, "signals[].type"},
		{"SG1", "row_of_an_empty_type", map[string]any{"signals": signalRow(2, map[string]any{"type": ""})}, "signals[].type"},
		{"SG1", "count_zero", map[string]any{"signals": signalRow(0, map[string]any{"count": 0.0})}, "signals[].count"},
		{"SG1", "count_left_out", map[string]any{"signals": signalRow(2, map[string]any{"count": nil})}, "signals[].count"},
		{"SG1", "a_fleet_carrier_named", map[string]any{"signals": signalRow(1, map[string]any{"name": "Made Up"})}, "signals[].name"},
		{"SG1", "a_squadron_carrier_named", map[string]any{"signals": signalRow(1, map[string]any{"type": "SquadronCarrier", "name": ""})}, "signals[].name"},
		{"SG1", "total_above_signals_total", map[string]any{"total": 4.0}, "total"},
		{"SG1", "signals_total_left_out", map[string]any{"signals_total": nil}, "total"},
		{"SG1", "totals_left_out_unlisted", map[string]any{"total": nil, "signals_total": nil}, "total"},
		{"SG1", "game_state_left_out", map[string]any{"game_state": nil}, "game_state"},

		{"SG2", "right", sources(source, row(source, map[string]any{"expired": true})), ""},
		{"SG2", "none", sources(), ""},
		{"SG2", "signals_not_known", signalsNotKnown, ""},
		{"SG2", "a_station", nil, "signals[].type"},
		{"SG2", "a_carrier", sources(source, map[string]any{"type": "FleetCarrier", "count": 2.0}), "signals[].type"},
		{"SG2", "total_above_signals_total", row(sources(source), map[string]any{"total": 4.0}), "total"},

		{"SG3", "right", nil, ""},
		{"SG3", "nothing_listed", map[string]any{"signals": []any{}, "signals_total": 0.0, "total": 0.0, "signals_as_of": nil}, ""},
		{"SG3", "signals_not_known", signalsNotKnown, ""},
		{"SG3", "system_listed_alone", map[string]any{"system": nil, "listed_since": nil, "not_known": notKnown("system")}, "listed_since"},
		{"SG3", "a_carrier_named", map[string]any{"signals": signalRow(1, map[string]any{"name": "Made Up"})}, "signals[].name"},

		{"LS1", "right", nil, ""},
		{"LS1", "nothing_recorded", crimesNothing, ""},
		{"LS1", "from_the_oldest_journal", map[string]any{"counts_from_reason": "oldest_journal"}, ""},
		{"LS1", "records_of_the_new_form", crimesNewForm, ""},
		{"LS1", "a_line_not_read", row(crimesWithheld, map[string]any{"crime_records": []any{}, "crime_lines_not_read": 2.0}), ""},
		{"LS1", "not_known", crimesNotKnown, ""},
		{"LS1", "with_rows_left_out", map[string]any{"rows_left_out": 3.0, "left_out_cr": 900.0, "estimated_owed_cr": 4400.0,
			"estimated_bounties_on_player_cr": 3900.0}, ""},
		{"LS1", "every_record_line", map[string]any{"crime_records": crimeRecords("PayFines", "PayBounties")}, ""},
		{"LS1", "fines_left_out", map[string]any{"fines": nil}, "fines"},
		{"LS1", "bounties_not_a_list", map[string]any{"bounties_on_player": "Sol Workers' Party"}, "bounties_on_player"},
		{"LS1", "records_left_out", map[string]any{"crime_records": nil}, "crime_records"},
		{"LS1", "a_row_without_a_faction", map[string]any{"fines": []any{map[string]any{"estimated_cr": 500.0, "crimes": 1.0}}}, "fines[].faction"},
		{"LS1", "a_row_at_zero", map[string]any{"fines": []any{map[string]any{"faction": "Mother Gaia", "estimated_cr": 0.0, "crimes": 1.0}}}, "fines[].estimated_cr"},
		{"LS1", "a_row_of_no_crime_line", map[string]any{"bounties_on_player": []any{map[string]any{"faction": "Mother Gaia", "estimated_cr": 300.0, "crimes": 0.0}}},
			"bounties_on_player[].crimes"},
		{"LS1", "an_estimate_as_text", map[string]any{"bounties_on_player": []any{map[string]any{"faction": "Mother Gaia", "estimated_cr": "300", "crimes": 1.0}}},
			"bounties_on_player[].estimated_cr"},
		{"LS1", "a_record_of_another_line", map[string]any{"crime_records": crimeRecords("RedeemVoucher")}, "crime_records[].line"},
		{"LS1", "a_record_with_no_line", map[string]any{"crime_records": []any{map[string]any{"written_at": "2026-12-01T18:30:00Z"}}}, "crime_records[].line"},
		{"LS1", "reason_not_in_the_list", map[string]any{"counts_from_reason": "last_death"}, "counts_from_reason"},
		{"LS1", "reason_left_out", map[string]any{"counts_from_reason": nil}, "counts_from_reason"},
		{"LS1", "total_not_the_sum", map[string]any{"estimated_owed_cr": 3000.0}, "estimated_owed_cr"},
		{"LS1", "a_sum_left_out", map[string]any{"estimated_fines_cr": nil}, "estimated_owed_cr"},
		{"LS1", "total_as_text", map[string]any{"estimated_owed_cr": "3500"}, "estimated_owed_cr"},
		{"LS1", "sums_left_out_unlisted", row(crimesWithheld, map[string]any{"not_known": notKnown("vouchers")}), "estimated_owed_cr"},
		{"LS1", "sums_beside_a_record_of_a_crime_line", map[string]any{"crime_records": crimeRecords("PayFines", "CrimeConfirm")}, "estimated_fines_cr"},
		{"LS1", "sums_beside_a_line_not_read", map[string]any{"crime_lines_not_read": 1.0}, "estimated_fines_cr"},
		{"LS1", "game_state_left_out", map[string]any{"game_state": nil}, "game_state"},

		{"LS2", "right", nil, ""},
		{"LS2", "records_of_the_new_form", crimesNewForm, ""},
		{"LS2", "not_known", crimesNotKnown, ""},
		{"LS2", "a_surrender", row(crimesNewForm, map[string]any{"crime_records": crimeRecords("Surrender")}), ""},
		{"LS2", "sums_beside_a_payoff", map[string]any{"crime_records": crimeRecords("CrimeBountyPayoff")}, "estimated_fines_cr"},
		{"LS2", "records_not_a_list", map[string]any{"crime_records": "CommitCrime"}, "crime_records"},

		{"SS1", "right", nil, ""},
		{"SS1", "no_ships", map[string]any{"ships": []any{}, "total": 0.0}, ""},
		{"SS1", "ships_not_known", map[string]any{"ships": []any{}, "total": nil, "list_as_of": nil, "not_known": notKnown("ships")}, ""},
		{"SS1", "ships_left_out", map[string]any{"ships": nil}, "ships"},
		{"SS1", "ships_not_a_list", map[string]any{"ships": "Type-6 Transporter"}, "ships"},
		{"SS1", "ship_without_type", map[string]any{"ships": []any{map[string]any{"system": "Sol", "in_transit": false}},
			"not_known": notKnown("ships[].rebuy_cost_cr")}, "ships[].type"},
		{"SS1", "ship_nowhere", map[string]any{"ships": []any{map[string]any{"type": "Python", "in_transit": false}},
			"not_known": notKnown("ships[].rebuy_cost_cr")}, "ships[].system"},
		{"SS1", "total_below_the_rows", map[string]any{"total": 1.0}, "total"},
		{"SS1", "total_left_out", map[string]any{"total": nil}, "total"},
		{"SS1", "flying_with_no_name", ship("flying", map[string]any{"name": nil}), ""},
		{"SS1", "flying_not_known", map[string]any{"flying": nil, "not_known": notKnown("flying")}, ""},
		{"SS1", "row_with_no_name", shipRow(map[string]any{"name": nil, "ident": nil}), ""},
		{"SS1", "empty_flying_name", ship("flying", map[string]any{"name": ""}), "flying.name"},
		{"SS1", "flying_name_of_one_space", ship("flying", map[string]any{"name": " "}), "flying.name"},
		{"SS1", "empty_flying_ident", ship("flying", map[string]any{"ident": ""}), "flying.ident"},
		{"SS1", "empty_row_name", shipRow(map[string]any{"name": ""}), "ships[].name"},
		{"SS1", "row_name_of_one_space", shipRow(map[string]any{"name": " "}), "ships[].name"},
		{"SS1", "empty_row_ident", shipRow(map[string]any{"ident": ""}), "ships[].ident"},
		{"SS1", "row_name_not_text", shipRow(map[string]any{"name": 4.0}), "ships[].name"},
		{"SS1", "row_without_rebuy_unlisted", shipRow(map[string]any{"rebuy_cost_cr": nil, "rebuy_as_of": nil}), "ships[].rebuy_cost_cr"},
		{"SS1", "zero_without_a_note", shipRow(map[string]any{"rebuy_cost_cr": 0.0}), "rebuy_cost_note"},

		{"SS2", "right", nil, ""},
		{"SS2", "no_ships", map[string]any{"ships": []any{}, "total": 0.0}, ""},
		{"SS2", "row_without_rebuy_listed", rebuyRow(map[string]any{"rebuy_cost_cr": nil, "rebuy_as_of": nil},
			map[string]any{"not_known": notKnown("ships[].rebuy_cost_cr")}), ""},
		{"SS2", "a_zero_with_its_note", rebuyRow(map[string]any{"rebuy_cost_cr": 0.0}, map[string]any{"rebuy_cost_note": "A note."}), ""},
		{"SS2", "row_without_rebuy_unlisted", shipRow(map[string]any{"rebuy_cost_cr": nil, "rebuy_as_of": nil}), "ships[].rebuy_cost_cr"},
		{"SS2", "listed_with_every_rebuy", map[string]any{"not_known": notKnown("ships[].rebuy_cost_cr")}, "ships[].rebuy_cost_cr"},
		{"SS2", "rebuy_below_zero", shipRow(map[string]any{"rebuy_cost_cr": -1.0}), "ships[].rebuy_cost_cr"},
		{"SS2", "rebuy_with_a_fraction", shipRow(map[string]any{"rebuy_cost_cr": 50000.5}), "ships[].rebuy_cost_cr"},
		{"SS2", "rebuy_as_text", shipRow(map[string]any{"rebuy_cost_cr": "50000"}), "ships[].rebuy_cost_cr"},
		{"SS2", "rebuy_without_its_time", shipRow(map[string]any{"rebuy_as_of": nil}), "ships[].rebuy_as_of"},
		{"SS2", "rebuy_with_an_empty_time", shipRow(map[string]any{"rebuy_as_of": ""}), "ships[].rebuy_as_of"},
		{"SS2", "time_without_rebuy", rebuyRow(map[string]any{"rebuy_cost_cr": nil},
			map[string]any{"not_known": notKnown("ships[].rebuy_cost_cr")}), "ships[].rebuy_as_of"},
		{"SS2", "zero_without_a_note", shipRow(map[string]any{"rebuy_cost_cr": 0.0}), "rebuy_cost_note"},
		{"SS2", "zero_with_a_blank_note", rebuyRow(map[string]any{"rebuy_cost_cr": 0.0}, map[string]any{"rebuy_cost_note": " "}), "rebuy_cost_note"},
		{"SS2", "note_without_a_zero", map[string]any{"rebuy_cost_note": "A note."}, "rebuy_cost_note"},
		{"SS2", "ships_left_out", map[string]any{"ships": nil}, "ships"},
		{"SS2", "empty_flying_name", ship("flying", map[string]any{"name": ""}), "flying.name"},

		{"SM1", "right", nil, ""},
		{"SM1", "none_stored", map[string]any{"modules": []any{}, "total": 0.0, "stored_total": 0.0}, ""},
		{"SM1", "modules_not_known", map[string]any{"modules": []any{}, "total": nil, "stored_total": nil, "not_known": notKnown("modules")}, ""},
		{"SM1", "modules_left_out", map[string]any{"modules": nil}, "modules"},
		{"SM1", "other_class", map[string]any{"modules": []any{map[string]any{"name": "Frame Shift Drive", "class": 4.0, "rating": "A"}}}, "modules[].class"},
		{"SM1", "other_rating", map[string]any{"modules": []any{map[string]any{"name": "Frame Shift Drive", "class": 5.0, "rating": "B"}}}, "modules[].rating"},
		{"SM1", "total_above_stored_total", map[string]any{"total": 4.0}, "total"},
		{"SM1", "stored_total_left_out", map[string]any{"stored_total": nil}, "total"},
		{"SM1", "totals_left_out_unlisted", map[string]any{"total": nil, "stored_total": nil}, "total"},
		{"SM1", "left_out_not_known", map[string]any{"left_out_not_known": 2.0}, ""},
		{"SM1", "left_out_not_known_as_0", map[string]any{"left_out_not_known": 0.0}, "left_out_not_known"},
		{"SM1", "left_out_not_known_in_part", map[string]any{"left_out_not_known": 1.5}, "left_out_not_known"},
		{"SM1", "left_out_not_known_as_text", map[string]any{"left_out_not_known": "2"}, "left_out_not_known"},
		{"SM2", "right", nil, ""},
		{"SM2", "none_stored", map[string]any{"modules": []any{}, "total": 0.0, "stored_total": 0.0}, ""},
		{"SM2", "modules_not_known", map[string]any{"modules": []any{}, "total": nil, "stored_total": nil, "not_known": notKnown("modules")}, ""},
		{"SM2", "another_class", map[string]any{"modules": []any{map[string]any{"name": "Fuel Scoop", "class": 3.0, "rating": "A"}}}, ""},
		{"SM2", "modules_left_out", map[string]any{"modules": nil}, "modules"},
		{"SM2", "a_rating_not_known", map[string]any{"modules": []any{map[string]any{"name": "Beam Laser", "class": 1.0}}}, "modules[].rating"},
		{"SM2", "total_above_stored_total", map[string]any{"total": 4.0}, "total"},
		{"SM2", "left_out_not_known", map[string]any{"left_out_not_known": 2.0}, ""},
		{"SM2", "left_out_not_known_as_0", map[string]any{"left_out_not_known": 0.0}, "left_out_not_known"},
		{"SM2", "left_out_not_known_in_part", map[string]any{"left_out_not_known": 1.5}, "left_out_not_known"},
		{"SM2", "left_out_not_known_as_text", map[string]any{"left_out_not_known": "2"}, "left_out_not_known"},
		{"MI1", "right", nil, ""},
		{"MI1", "no_missions", map[string]any{"missions": []any{}, "total": 0.0}, ""},
		{"MI1", "more_than_listed", map[string]any{"total": 31.0, "left_out": 29.0}, ""},
		{"MI1", "missions_not_known", map[string]any{"missions": []any{}, "total": nil, "list_as_of": nil, "not_known": notKnown("missions")}, ""},
		{"MI1", "every_status", map[string]any{"missions": []any{
			map[string]any{"status": "active"}, map[string]any{"status": "ready_to_hand_in"},
			map[string]any{"status": "failed"}, map[string]any{"status": "expired"},
		}, "total": 4.0}, ""},
		{"MI1", "missions_left_out", map[string]any{"missions": nil}, "missions"},
		{"MI1", "missions_not_a_list", map[string]any{"missions": "Deliver 20 units of Gold"}, "missions"},
		{"MI1", "status_not_in_the_list", map[string]any{"missions": missionRow(map[string]any{"status": "complete"})}, "missions[].status"},
		{"MI1", "status_left_out", map[string]any{"missions": missionRow(map[string]any{"status": nil})}, "missions[].status"},
		{"MI1", "total_below_the_rows", map[string]any{"total": 1.0}, "total"},
		{"MI1", "total_as_text", map[string]any{"total": "2"}, "total"},
		{"MI1", "total_left_out", map[string]any{"total": nil}, "total"},
		{"MI1", "total_left_out_with_rows_and_not_known", map[string]any{"total": nil, "not_known": notKnown("missions")}, "total"},

		{"UV1", "right", nil, ""},
		{"UV1", "nothing_unclaimed", map[string]any{"bounties": []any{}, "combat_bonds": []any{},
			"estimated_bounties_cr": 0.0, "estimated_combat_bonds_cr": 0.0, "estimated_total_cr": 0.0}, ""},
		{"UV1", "from_a_death", map[string]any{"counts_from_reason": "last_death"}, ""},
		{"UV1", "from_the_oldest_journal", map[string]any{"counts_from_reason": "oldest_journal"}, ""},
		{"UV1", "with_rows_left_out", map[string]any{"rows_left_out": 2.0, "left_out_cr": 300.0, "estimated_total_cr": 37300.0,
			"estimated_bounties_cr": 17300.0}, ""},
		{"UV1", "vouchers_not_known", map[string]any{"bounties": []any{}, "combat_bonds": []any{}, "estimated_bounties_cr": nil,
			"estimated_combat_bonds_cr": nil, "estimated_total_cr": nil, "counts_from": nil, "counts_from_reason": nil, "not_known": notKnown("vouchers")}, ""},
		{"UV1", "total_not_the_sum", map[string]any{"estimated_total_cr": 37001.0}, "estimated_total_cr"},
		{"UV1", "total_as_text", map[string]any{"estimated_total_cr": "37000"}, "estimated_total_cr"},
		{"UV1", "a_sum_left_out", map[string]any{"estimated_combat_bonds_cr": nil}, "estimated_total_cr"},
		{"UV1", "total_left_out", map[string]any{"estimated_total_cr": nil}, "estimated_total_cr"},
		{"UV1", "a_bounty_at_zero", map[string]any{"bounties": []any{map[string]any{"faction": "Mother Gaia", "estimated_cr": 0.0}}}, "bounties[].estimated_cr"},
		{"UV1", "a_bond_below_zero", map[string]any{"combat_bonds": []any{map[string]any{"faction": "Mother Gaia", "estimated_cr": -5.0}}}, "combat_bonds[].estimated_cr"},
		{"UV1", "an_estimate_as_text", map[string]any{"bounties": []any{map[string]any{"faction": "Mother Gaia", "estimated_cr": "12000"}}}, "bounties[].estimated_cr"},
		{"UV1", "an_estimate_left_out", map[string]any{"combat_bonds": []any{map[string]any{"faction": "Mother Gaia"}}}, "combat_bonds[].estimated_cr"},
		{"UV1", "bounties_left_out", map[string]any{"bounties": nil}, "bounties"},
		{"UV1", "bonds_not_a_list", map[string]any{"combat_bonds": "Mother Gaia"}, "combat_bonds"},
		{"UV1", "reason_not_in_the_list", map[string]any{"counts_from_reason": "first_login"}, "counts_from_reason"},
		{"UV1", "reason_left_out", map[string]any{"counts_from_reason": nil}, "counts_from_reason"},

		{"RK1", "right", nil, ""},
		{"RK1", "ranks_not_known", map[string]any{"ranks": []any{}, "ranks_as_of": nil, "not_known": notKnown("ranks")}, ""},
		{"RK1", "progress_not_known", map[string]any{"ranks": rankRow(map[string]any{"progress_percent": nil, "progress_as_of": nil}), "not_known": notKnown("ranks.progress_percent")}, ""},
		{"RK1", "at_the_top", map[string]any{"ranks": rankRow(map[string]any{"rank": 13.0, "name": "Elite V", "next_name": nil, "at_top": true})}, ""},
		{"RK1", "rank_left_out", map[string]any{"ranks": rankRow(map[string]any{"rank": nil, "name": nil, "next_name": nil, "at_top": nil}), "not_known": notKnown("ranks.rank")}, ""},
		{"RK1", "no_rows", map[string]any{"ranks": []any{}}, "ranks"},
		{"RK1", "seven_rows", map[string]any{"ranks": liveRanksAnswer()["ranks"].([]any)[1:]}, "ranks"},
		{"RK1", "ranks_left_out", map[string]any{"ranks": nil}, "ranks"},
		{"RK1", "ranks_not_a_list", map[string]any{"ranks": "combat"}, "ranks"},
		{"RK1", "rank_below_zero", map[string]any{"ranks": rankRow(map[string]any{"rank": -1.0})}, "ranks[].rank"},
		{"RK1", "rank_as_text", map[string]any{"ranks": rankRow(map[string]any{"rank": "3"})}, "ranks[].rank"},
		{"RK1", "progress_above_100", map[string]any{"ranks": rankRow(map[string]any{"progress_percent": 100.5})}, "ranks[].progress_percent"},
		{"RK1", "progress_below_zero", map[string]any{"ranks": rankRow(map[string]any{"progress_percent": -1.0})}, "ranks[].progress_percent"},

		{"SL1", "right", nil, ""},
		{"SL1", "loadout_not_known", map[string]any{"modules": nil, "not_known": notKnown("loadout")}, ""},
		{"SL1", "no_rows", map[string]any{"modules": []any{}}, ""},
		{"SL1", "loadout_not_listed", map[string]any{"modules": nil}, "modules"},
		{"SL1", "modules_not_a_list", map[string]any{"modules": "FrameShiftDrive"}, "modules"},
		{"SL1", "row_without_a_slot", map[string]any{"modules": modules(row(fsd, map[string]any{"slot": nil}))}, "modules[].slot"},
		{"SL1", "row_with_an_empty_code", map[string]any{"modules": modules(row(fsd, map[string]any{"code": ""}))}, "modules[].code"},
		{"SL1", "grade_6", map[string]any{"modules": modules(row(fsd, map[string]any{"grade": 6.0}))}, "modules[].grade"},
		{"SL1", "grade_0", map[string]any{"modules": modules(row(fsd, map[string]any{"grade": 0.0}))}, "modules[].grade"},
		{"SL1", "progress_above_100", map[string]any{"modules": modules(row(fsd, map[string]any{"grade_progress_percent": 100.5}))}, "modules[].grade_progress_percent"},
		{"SL1", "progress_as_text", map[string]any{"modules": modules(row(fsd, map[string]any{"grade_progress_percent": "20"}))}, "modules[].grade_progress_percent"},
		{"SL1", "ship_with_no_name", ship("ship", map[string]any{"name": nil}), ""},
		{"SL1", "empty_ship_name", ship("ship", map[string]any{"name": ""}), "ship.name"},
		{"SL1", "ship_name_of_one_space", ship("ship", map[string]any{"name": " "}), "ship.name"},
		{"SL1", "empty_ship_ident", ship("ship", map[string]any{"ident": ""}), "ship.ident"},

		{"SL2", "plain", map[string]any{"modules": livePlainAnswer()["modules"]}, ""},
		{"SL2", "loadout_not_known", map[string]any{"modules": nil, "not_known": notKnown("loadout")}, ""},
		{"SL2", "row_with_a_blueprint", nil, "modules[].blueprint"},
		{"SL2", "loadout_not_listed", map[string]any{"modules": nil}, "modules"},
		{"SL2", "empty_ship_name", row(ship("ship", map[string]any{"name": ""}), map[string]any{"modules": livePlainAnswer()["modules"]}), "ship.name"},

		{"SL3", "right", nil, ""},
		{"SL3", "draw_not_known", map[string]any{"power": map[string]any{"capacity_mw": 15.3}, "not_known": notKnown("power.draw_mw")}, ""},
		{"SL3", "capacity_not_known", map[string]any{"power": map[string]any{"draw_mw": 2.0, "draw_retracted_mw": 1.0}, "not_known": notKnown("power.capacity_mw")}, ""},
		{"SL3", "power_not_known", map[string]any{"power": nil, "not_known": notKnown("power.capacity_mw", "power.draw_mw")}, ""},
		{"SL3", "power_not_listed", map[string]any{"power": nil}, "power"},
		{"SL3", "power_not_an_object", map[string]any{"power": 15.3}, "power"},
		{"SL3", "capacity_zero", map[string]any{"power": map[string]any{"capacity_mw": 0.0}}, "power.capacity_mw"},
		{"SL3", "capacity_not_listed", map[string]any{"power": map[string]any{"draw_mw": 2.0, "draw_retracted_mw": 1.0}}, "power.capacity_mw"},
		{"SL3", "draw_below_retracted", map[string]any{"power": map[string]any{"capacity_mw": 15.3, "draw_mw": 1.0, "draw_retracted_mw": 2.0}}, "power.draw_mw"},
		{"SL3", "retracted_missing", map[string]any{"power": map[string]any{"capacity_mw": 15.3, "draw_mw": 1.0}}, "power.draw_mw"},
		{"SL3", "empty_ship_ident", ship("ship", map[string]any{"ident": " "}), "ship.ident"},

		{"SL4", "right", nil, ""},
		{"SL4", "loadout_not_known", map[string]any{"max_jump_range_ly": nil, "not_known": notKnown("loadout")}, ""},
		{"SL4", "figure_not_given", map[string]any{"max_jump_range_ly": nil, "not_known": notKnown("max_jump_range_ly")}, ""},
		{"SL4", "range_zero", map[string]any{"max_jump_range_ly": 0.0}, "max_jump_range_ly"},
		{"SL4", "range_as_text", map[string]any{"max_jump_range_ly": "38.75"}, "max_jump_range_ly"},
		{"SL4", "range_not_listed", map[string]any{"max_jump_range_ly": nil}, "max_jump_range_ly"},
		{"SL4", "empty_ship_name", ship("ship", map[string]any{"name": ""}), "ship.name"},

		{"SL5", "right", nil, ""},
		{"SL5", "cost_not_known", map[string]any{"rebuy_cost_cr": nil, "not_known": notKnown("rebuy_cost_cr")}, ""},
		{"SL5", "loadout_not_known", map[string]any{"rebuy_cost_cr": nil, "modules": nil, "not_known": notKnown("loadout")}, ""},
		{"SL5", "zero_with_a_note", map[string]any{"rebuy_cost_cr": 0.0, "rebuy_cost_note": "A note."}, ""},
		{"SL5", "cost_below_zero", map[string]any{"rebuy_cost_cr": -1.0}, "rebuy_cost_cr"},
		{"SL5", "cost_with_a_fraction", map[string]any{"rebuy_cost_cr": 1234500.5}, "rebuy_cost_cr"},
		{"SL5", "cost_as_text", map[string]any{"rebuy_cost_cr": "1234500"}, "rebuy_cost_cr"},
		{"SL5", "cost_not_listed", map[string]any{"rebuy_cost_cr": nil}, "rebuy_cost_cr"},
		{"SL5", "cost_listed_under_another_part", map[string]any{"rebuy_cost_cr": nil, "not_known": notKnown("max_jump_range_ly")}, "rebuy_cost_cr"},
		{"SL5", "zero_without_a_note", map[string]any{"rebuy_cost_cr": 0.0}, "rebuy_cost_note"},
		{"SL5", "zero_with_a_blank_note", map[string]any{"rebuy_cost_cr": 0.0, "rebuy_cost_note": " "}, "rebuy_cost_note"},
		{"SL5", "note_without_a_zero", map[string]any{"rebuy_cost_note": "A note."}, "rebuy_cost_note"},
		{"SL5", "note_without_a_cost", map[string]any{"rebuy_cost_cr": nil, "rebuy_cost_note": "A note.", "not_known": notKnown("rebuy_cost_cr")}, "rebuy_cost_note"},

		{"SL6", "right", nil, ""},
		{"SL6", "loadout_not_known", map[string]any{"modules": nil, "ammunition_note": nil, "not_known": notKnown("loadout")}, ""},
		{"SL6", "no_row_with_ammunition", map[string]any{"modules": modules(fsd), "ammunition_note": nil}, ""},
		{"SL6", "clip_alone", map[string]any{"modules": modules(row(liveCannon(), map[string]any{"ammo_in_hopper": nil}))}, ""},
		{"SL6", "an_empty_clip", map[string]any{"modules": modules(row(liveCannon(), map[string]any{"ammo_in_clip": 0.0}))}, ""},
		{"SL6", "modules_not_listed", map[string]any{"modules": nil, "ammunition_note": nil}, "modules"},
		{"SL6", "ammunition_below_zero", map[string]any{"modules": modules(row(liveCannon(), map[string]any{"ammo_in_clip": -1.0}))}, "modules[].ammo_in_clip"},
		{"SL6", "ammunition_with_a_fraction", map[string]any{"modules": modules(row(liveCannon(), map[string]any{"ammo_in_hopper": 2100.5}))}, "modules[].ammo_in_hopper"},
		{"SL6", "ammunition_as_text", map[string]any{"modules": modules(row(liveCannon(), map[string]any{"ammo_in_clip": "90"}))}, "modules[].ammo_in_clip"},
		{"SL6", "ammunition_without_a_note", map[string]any{"ammunition_note": nil}, "ammunition_note"},
		{"SL6", "ammunition_with_a_blank_note", map[string]any{"ammunition_note": ""}, "ammunition_note"},
		{"SL6", "note_without_ammunition", map[string]any{"modules": modules(fsd)}, "ammunition_note"},

		{"SL7", "right", nil, ""},
		{"SL7", "the_ship_flown", map[string]any{"ship_in_storage": nil, "not_known": []any{},
			"power": map[string]any{"capacity_mw": 15.3, "draw_mw": 9.75, "draw_retracted_mw": 9.0}}, ""},
		{"SL7", "loadout_not_known", map[string]any{"modules": nil, "power": nil,
			"not_known": notKnown("loadout", "power.capacity_mw", "power.draw_mw")}, ""},
		{"SL7", "storage_said_false", map[string]any{"ship_in_storage": false}, "ship_in_storage"},
		{"SL7", "storage_as_text", map[string]any{"ship_in_storage": "true"}, "ship_in_storage"},
		{"SL7", "a_draw", map[string]any{"power": map[string]any{"capacity_mw": 15.3, "draw_mw": 2.0, "draw_retracted_mw": 1.0}}, "power.draw_mw"},
		{"SL7", "a_draw_time", map[string]any{"power": map[string]any{"capacity_mw": 15.3, "draw_as_of": "2026-12-02T09:00:00Z"}}, "power.draw_as_of"},
		{"SL7", "a_stale_flag", map[string]any{"power": map[string]any{"capacity_mw": 15.3, "draw_is_stale": false}}, "power.draw_is_stale"},
		{"SL7", "a_module_figure", map[string]any{"modules": storedModule(map[string]any{"power_mw": 0.5})}, "modules[].power_mw"},
		{"SL7", "draw_not_listed", map[string]any{"not_known": []any{}}, "power.draw_mw"},
		{"SL7", "not_known_not_a_list", map[string]any{"not_known": "power.draw_mw"}, "not_known"},
		{"SL7", "ship_not_listed", map[string]any{"ship": nil}, "ship"},
		{"SL7", "ship_without_type", map[string]any{"ship": map[string]any{"type_code": "asp"}}, "ship"},
		{"SL7", "empty_ship_name", ship("ship", map[string]any{"name": ""}), "ship.name"},
		{"SL7", "loadout_not_listed", map[string]any{"modules": nil}, "modules"},

		{"PR1", "right", nil, ""},
		{"PR1", "no_route", map[string]any{"has_route": false, "stops": []any{}, "stops_total": 0.0, "on_route": nil, "jumps_left": nil}, ""},
		{"PR1", "at_the_destination", map[string]any{"jumps_left": 0.0, "stops": []any{}, "stops_total": 0.0}, ""},
		{"PR1", "route_not_known", map[string]any{"has_route": nil, "not_known": notKnown("route")}, ""},
		{"PR1", "route_not_listed", map[string]any{"has_route": nil}, "has_route"},
		{"PR1", "has_route_as_text", map[string]any{"has_route": "true"}, "has_route"},
		{"PR1", "no_stops_ahead", map[string]any{"stops_total": 0.0, "stops": []any{}}, "stops_total"},
		{"PR1", "no_total", map[string]any{"stops_total": nil}, "stops_total"},
		{"PR1", "stop_without_a_system", map[string]any{"stops": []any{map[string]any{"star_class": "M"}}}, "stops[].system"},
		{"PR1", "stop_without_a_class", map[string]any{"stops": []any{map[string]any{"system": "Red Example", "star_class": ""}}}, "stops[].star_class"},
		{"PR1", "stops_not_a_list", map[string]any{"stops": "Red Example"}, "stops"},
		{"PR1", "off_the_route", map[string]any{"on_route": false}, ""},
		{"PR1", "system_not_known", map[string]any{"player_system": nil, "on_route": nil, "not_known": notKnown("player_system")}, ""},
		{"PR1", "no_route_and_no_system", map[string]any{"has_route": false, "player_system": nil, "stops": []any{}, "stops_total": 0.0, "on_route": nil, "jumps_left": nil}, ""},
		{"PR1", "system_not_listed", map[string]any{"player_system": nil}, "player_system"},
		{"PR1", "an_empty_system", map[string]any{"player_system": ""}, "player_system"},
		{"PR1", "system_not_a_text", map[string]any{"player_system": 1.0}, "player_system"},

		{"MA1", "right", nil, ""},
		{"MA1", "materials_not_known", map[string]any{"materials": []any{}, "not_known": notKnown("materials")}, ""},
		{"MA1", "materials_not_a_list", map[string]any{"materials": "arsenic"}, "materials"},
		{"MA1", "no_row", map[string]any{"materials": []any{}}, "materials"},
		{"MA1", "two_rows", map[string]any{"materials": []any{material(nil), material(nil)}}, "materials"},
		{"MA1", "count_below_zero", map[string]any{"materials": []any{material(map[string]any{"count": -1.0, "room": 101.0})}}, "materials[].count"},
		{"MA1", "count_above_cap", map[string]any{"materials": []any{material(map[string]any{"count": 101.0, "room": -1.0})}}, "materials[].count"},
		{"MA1", "room_not_cap_less_count", map[string]any{"materials": []any{material(map[string]any{"count": 90.0})}}, "materials[].room"},
		{"MA1", "no_cap", map[string]any{"materials": []any{material(map[string]any{"cap": nil, "room": nil, "at_cap": nil})}}, ""},
		{"MA1", "room_without_cap", map[string]any{"materials": []any{material(map[string]any{"cap": nil})}}, "materials[].room"},
		{"MA1", "left_out_not_known", map[string]any{"left_out_not_known": 2.0}, ""},
		{"MA1", "left_out_not_known_as_0", map[string]any{"left_out_not_known": 0.0}, "left_out_not_known"},
		{"MA1", "left_out_not_known_in_part", map[string]any{"left_out_not_known": 1.5}, "left_out_not_known"},
		{"MA1", "left_out_not_known_as_text", map[string]any{"left_out_not_known": "2"}, "left_out_not_known"},

		{"MA2", "right", nil, ""},
		{"MA2", "none_at_cap", map[string]any{"materials": []any{}}, ""},
		{"MA2", "not_at_cap", map[string]any{"materials": []any{material(map[string]any{"at_cap": false})}}, "materials[].at_cap"},
		{"MA2", "room_left", map[string]any{"materials": []any{material(map[string]any{"count": 90.0, "room": 10.0})}}, "materials[].room"},
		{"MA2", "left_out_not_known", map[string]any{"left_out_not_known": 2.0}, ""},
		{"MA2", "left_out_not_known_as_0", map[string]any{"left_out_not_known": 0.0}, "left_out_not_known"},
		{"MA2", "left_out_not_known_in_part", map[string]any{"left_out_not_known": 1.5}, "left_out_not_known"},
		{"MA2", "left_out_not_known_as_text", map[string]any{"left_out_not_known": "2"}, "left_out_not_known"},

		{"MA3", "right", nil, ""},
		{"MA3", "raw_row", map[string]any{"materials": []any{material(map[string]any{"category": "raw"})}}, "materials[].category"},
		{"MA3", "grade_4_row", map[string]any{"materials": []any{material(map[string]any{"grade": 4.0})}}, "materials[].grade"},
		{"MA3", "materials_not_listed", map[string]any{"materials": nil}, "materials"},
		{"MA3", "left_out_not_known", map[string]any{"left_out_not_known": 2.0}, ""},
		{"MA3", "left_out_not_known_as_0", map[string]any{"left_out_not_known": 0.0}, "left_out_not_known"},
		{"MA3", "left_out_not_known_in_part", map[string]any{"left_out_not_known": 1.5}, "left_out_not_known"},
		{"MA3", "left_out_not_known_as_text", map[string]any{"left_out_not_known": "2"}, "left_out_not_known"},

		{"EN1", "right", nil, ""},
		{"EN1", "none_unlocked", map[string]any{"engineers": []any{}}, ""},
		{"EN1", "progress_not_known", map[string]any{"engineers": []any{}, "progress_as_of": nil, "not_known": notKnown("progress")}, ""},
		{"EN1", "engineers_not_a_list", map[string]any{"engineers": "Felicity Farseer"}, "engineers"},
		{"EN1", "engineers_left_out", map[string]any{"engineers": nil}, "engineers"},
		{"EN1", "row_known", map[string]any{"engineers": engineer(map[string]any{"status": "known"})}, "engineers[].status"},
		{"EN1", "row_without_status", map[string]any{"engineers": engineer(map[string]any{"status": nil})}, "engineers[].status"},
		{"EN1", "rank_6", map[string]any{"engineers": engineer(map[string]any{"rank": 6.0})}, "engineers[].rank"},
		{"EN1", "rank_below_zero", map[string]any{"engineers": engineer(map[string]any{"rank": -1.0})}, "engineers[].rank"},

		{"EN2", "right", nil, ""},
		{"EN2", "progress_not_known", progressNotKnown, ""},
		{"EN2", "percentage_not_known", map[string]any{"engineers": engineer(map[string]any{"rank_progress_percent": nil})}, ""},
		{"EN2", "no_row", map[string]any{"engineers": []any{}}, "engineers"},
		{"EN2", "two_rows", map[string]any{"engineers": append(engineer(nil), engineer(nil)...)}, "engineers"},
		{"EN2", "status_not_listed", map[string]any{"engineers": engineer(map[string]any{"status": nil})}, "engineers[].status"},
		{"EN2", "progress_as_of_not_listed", map[string]any{"progress_as_of": nil}, "progress_as_of"},
		{"EN2", "percentage_above_100", map[string]any{"engineers": engineer(map[string]any{"rank_progress_percent": 100.5})}, "engineers[].rank_progress_percent"},
		{"EN2", "percentage_as_text", map[string]any{"engineers": engineer(map[string]any{"rank_progress_percent": "62"})}, "engineers[].rank_progress_percent"},

		{"EN3", "right", nil, ""},
		{"EN3", "progress_not_known", progressNotKnown, ""},
		{"EN3", "no_row", map[string]any{"engineers": []any{}}, "engineers"},
		{"EN3", "no_system", map[string]any{"engineers": engineer(map[string]any{"system": nil})}, "engineers[].system"},
		{"EN3", "empty_unlock", map[string]any{"engineers": engineer(map[string]any{"how_to_unlock": ""})}, "engineers[].how_to_unlock"},

		{"EN4", "right", nil, ""},
		{"EN4", "on_foot", map[string]any{"engineers": append(engineer(nil), engineer(map[string]any{"on_foot": true, "how_to_raise_rank": "Not known."})...)}, ""},
		{"EN4", "engineers_left_out", map[string]any{"engineers": nil}, "engineers"},
		{"EN4", "left_blank", map[string]any{"engineers": append(engineer(nil), engineer(map[string]any{"how_to_raise_rank": ""})...)}, "engineers[].how_to_raise_rank"},
		{"EN4", "left_out", map[string]any{"engineers": engineer(map[string]any{"how_to_raise_rank": nil})}, "engineers[].how_to_raise_rank"},

		{"EN1", "read_as_not_a_text", map[string]any{"offers_read_as": 1.0}, "offers_read_as"},
		{"EN2", "read_as_not_a_text", map[string]any{"offers_read_as": 1.0}, "offers_read_as"},
		{"EN3", "read_as_not_a_text", map[string]any{"offers_read_as": 1.0}, "offers_read_as"},
		{"EN4", "read_as_not_a_text", map[string]any{"offers_read_as": 1.0}, "offers_read_as"},

		{"EN5", "right", nil, ""},
		{"EN5", "no_engineer_offers_it", map[string]any{"engineers": []any{}}, ""},
		{"EN5", "progress_not_known", map[string]any{"progress_as_of": nil, "not_known": notKnown("progress"),
			"engineers": engineer(map[string]any{"status": nil, "rank": nil, "rank_progress_percent": nil})}, ""},
		{"EN5", "read_as_left_out", map[string]any{"offers_read_as": nil}, "offers_read_as"},
		{"EN5", "read_as_a_blank", map[string]any{"offers_read_as": " "}, "offers_read_as"},
		{"EN5", "read_as_not_a_text", map[string]any{"offers_read_as": 1.0}, "offers_read_as"},
		{"EN5", "engineers_left_out", map[string]any{"engineers": nil}, "engineers"},
		{"EN5", "a_row_without_a_name", map[string]any{"engineers": engineer(map[string]any{"name": nil})}, "engineers[].name"},
		{"EN5", "grade_6", map[string]any{"engineers": engineer(map[string]any{"offers_max_grade": 6.0})}, "engineers[].offers_max_grade"},

		{"EP1", "right", nil, ""},
		{"EP1", "loadout_not_known", map[string]any{"entries": nil, "materials": nil, "rolls_total": nil, "estimate": nil, "not_known": notKnown("loadout")}, ""},
		{"EP1", "holdings_not_known", map[string]any{"materials": []any{map[string]any{"symbol": "arsenic", "need": 5.0}}, "not_known": notKnown("holdings")}, ""},
		{"EP1", "entries_left_out", map[string]any{"entries": nil}, "entries"},
		{"EP1", "entries_not_a_list", map[string]any{"entries": "Thrusters"}, "entries"},
		{"EP1", "rolls_below_zero", map[string]any{"rolls_total": -1.0}, "rolls_total"},
		{"EP1", "rolls_left_out", map[string]any{"rolls_total": nil}, "rolls_total"},
		{"EP1", "shortfall_below_zero", map[string]any{"materials": []any{map[string]any{"symbol": "arsenic", "need": 5.0, "held": 9.0, "shortfall": -4.0}}}, "materials[].shortfall"},
		{"EP1", "shortfall_above_need", map[string]any{"materials": []any{map[string]any{"symbol": "arsenic", "need": 5.0, "held": 0.0, "shortfall": 6.0}}}, "materials[].shortfall"},
		{"EP1", "shortfall_left_out", map[string]any{"materials": []any{map[string]any{"symbol": "arsenic", "need": 5.0}}}, "materials[].shortfall"},
		{"EP1", "need_as_text", map[string]any{"materials": []any{map[string]any{"symbol": "arsenic", "need": "5", "shortfall": 0.0}}}, "materials[].need"},
		{"EP1", "marked", map[string]any{"entries": liveMarkedEntries(), "estimate": true, "rank_rise_note": "A note."}, ""},
		{"EP1", "estimate_without_a_note", map[string]any{"entries": liveMarkedEntries(), "estimate": true}, "rank_rise_note"},
		{"EP1", "note_without_an_estimate", map[string]any{"rank_rise_note": "A note."}, "rank_rise_note"},
		{"EP1", "entry_an_estimate_and_not_the_plan", map[string]any{"entries": liveMarkedEntries()}, "estimate"},
		{"EP1", "estimate_left_out", map[string]any{"estimate": nil}, "estimate"},
		{"EP1", "a_ship_by_type_and_id_alone", map[string]any{"ship": map[string]any{"type": "Asp Explorer", "id": 3.0}}, ""},
		{"EP1", "a_ship_with_no_id", map[string]any{"ship": map[string]any{"type": "Asp Explorer"}, "not_known": notKnown("ship.id")}, ""},
		{"EP1", "ship_not_known", map[string]any{"ship": nil, "not_known": notKnown("ship")}, ""},
		{"EP1", "ship_not_listed", map[string]any{"ship": nil}, "ship"},
		{"EP1", "ship_without_type", map[string]any{"ship": map[string]any{"id": 3.0}}, "ship"},
		{"EP1", "ship_not_an_object", map[string]any{"ship": "Asp Explorer"}, "ship"},

		{"EP2", "right", nil, ""},
		{"EP2", "loadout_not_known", map[string]any{"entries": nil, "materials": nil, "rolls_total": nil, "estimate": nil, "not_known": notKnown("loadout")}, ""},
		{"EP2", "one_entry", map[string]any{"entries": livePlanEntries()[:1]}, "entries"},
		{"EP2", "rolls_as_text", map[string]any{"rolls_total": "31"}, "rolls_total"},
		{"EP2", "shortfall_above_need", map[string]any{"materials": []any{map[string]any{"symbol": "arsenic", "need": 5.0, "held": 0.0, "shortfall": 6.0}}}, "materials[].shortfall"},
		{"EP2", "marked", map[string]any{"entries": liveMarkedEntries(), "estimate": true, "rank_rise_note": "A note."}, ""},
		{"EP2", "estimate_without_a_note", map[string]any{"entries": liveMarkedEntries(), "estimate": true}, "rank_rise_note"},
		{"EP2", "estimate_as_text", map[string]any{"estimate": "false"}, "estimate"},
		{"EP2", "a_ship_by_type_and_id_alone", map[string]any{"ship": map[string]any{"type": "Asp Explorer", "id": 3.0}}, ""},
		{"EP2", "a_ship_with_no_id", map[string]any{"ship": map[string]any{"type": "Asp Explorer"}, "not_known": notKnown("ship.id")}, ""},
		{"EP2", "ship_not_known", map[string]any{"ship": nil, "not_known": notKnown("ship")}, ""},
		{"EP2", "ship_not_listed", map[string]any{"ship": nil}, "ship"},
		{"EP2", "ship_without_type", map[string]any{"ship": map[string]any{"id": 3.0}}, "ship"},
		{"EP2", "ship_not_an_object", map[string]any{"ship": "Asp Explorer"}, "ship"},

		{"EP3", "right", nil, ""},
		{"EP3", "holdings_not_known", map[string]any{"materials": []any{map[string]any{"symbol": "arsenic", "need": 5.0}}, "not_known": notKnown("holdings")}, ""},
		{"EP3", "at_rank_5", map[string]any{"entries": []any{liveRankRiseEntry(map[string]any{"estimate": false})}, "estimate": false, "rank_rise_note": nil}, ""},
		{"EP3", "two_entries", map[string]any{"entries": []any{liveRankRiseEntry(nil), liveRankRiseEntry(map[string]any{"estimate": false})}}, ""},
		{"EP3", "marked_with_extra_rolls", marked(map[string]any{"extra_rolls": liveExtraRolls(3.0, 1.0)}), ""},
		{"EP3", "marked_with_do_first", marked(map[string]any{"do_first": "Entry 2: Frame Shift Drive"}), ""},
		{"EP3", "marked_with_both", marked(map[string]any{"extra_rolls": liveExtraRolls(3.0, 1.0), "do_first": "Entry 2: Frame Shift Drive"}), "entries[].extra_rolls"},
		{"EP3", "marked_with_neither", marked(nil), "entries[].extra_rolls"},
		{"EP3", "marked_and_exact", map[string]any{"entries": []any{
			liveRankRiseEntry(map[string]any{"estimate": false, "extra_rolls": liveExtraRolls(3.0, 1.0)}, 4), liveRankRiseEntry(nil)}}, "entries[].estimate"},
		{"EP3", "extra_rolls_without_a_mark", map[string]any{"entries": []any{liveRankRiseEntry(map[string]any{"extra_rolls": liveExtraRolls(3.0, 1.0)})}}, "entries[].extra_rolls"},
		{"EP3", "do_first_without_a_mark", map[string]any{"entries": []any{liveRankRiseEntry(map[string]any{"do_first": "Entry 2: Frame Shift Drive"})}}, "entries[].do_first"},
		{"EP3", "extra_rolls_empty", marked(map[string]any{"extra_rolls": []any{}}), "entries[].extra_rolls"},
		{"EP3", "extra_rolls_not_a_list", marked(map[string]any{"extra_rolls": 3.0}), "entries[].extra_rolls"},
		{"EP3", "extra_rolls_of_grade_0", marked(map[string]any{"extra_rolls": liveExtraRolls(0.0, 1.0)}), "entries[].extra_rolls"},
		{"EP3", "extra_rolls_of_grade_5", marked(map[string]any{"extra_rolls": liveExtraRolls(5.0, 1.0)}), "entries[].extra_rolls"},
		{"EP3", "no_extra_roll", marked(map[string]any{"extra_rolls": liveExtraRolls(3.0, 0.0)}), "entries[].extra_rolls"},
		{"EP3", "four_extra_rolls", marked(map[string]any{"extra_rolls": liveExtraRolls(3.0, 4.0)}), "entries[].extra_rolls"},
		{"EP3", "half_an_extra_roll", marked(map[string]any{"extra_rolls": liveExtraRolls(3.0, 1.5)}), "entries[].extra_rolls"},
		{"EP3", "extra_rolls_as_text", marked(map[string]any{"extra_rolls": liveExtraRolls(3.0, "3")}), "entries[].extra_rolls"},
		{"EP3", "blank_do_first", marked(map[string]any{"do_first": " "}), "entries[].do_first"},
		{"EP3", "do_first_not_a_text", marked(map[string]any{"do_first": 2.0}), "entries[].do_first"},
		{"EP3", "estimate_without_a_note", map[string]any{"rank_rise_note": nil}, "rank_rise_note"},
		{"EP3", "estimate_with_a_blank_note", map[string]any{"rank_rise_note": "  "}, "rank_rise_note"},
		{"EP3", "plan_an_estimate_and_no_entry", map[string]any{"entries": []any{liveRankRiseEntry(map[string]any{"estimate": false})}}, "estimate"},
		{"EP3", "entry_estimate_as_text", map[string]any{"entries": []any{liveRankRiseEntry(map[string]any{"estimate": "true"}), liveRankRiseEntry(nil)}}, "entries[].estimate"},
		{"EP3", "no_entries", map[string]any{"entries": []any{}, "estimate": false, "rank_rise_note": nil}, "entries"},
		{"EP3", "entries_left_out", map[string]any{"entries": nil, "estimate": nil, "rank_rise_note": nil}, "entries"},
		{"EP3", "rolls_left_out", map[string]any{"rolls_total": nil}, "rolls_total"},
		{"EP3", "rolls_below_zero", map[string]any{"rolls_total": -1.0}, "rolls_total"},
		{"EP3", "shortfall_above_need", map[string]any{"materials": []any{map[string]any{"symbol": "arsenic", "need": 5.0, "held": 0.0, "shortfall": 6.0}}}, "materials[].shortfall"},
		{"EP3", "game_state_left_out", map[string]any{"game_state": nil}, "game_state"},

		{"EP4", "right", nil, ""},
		{"EP4", "no_ship_named", map[string]any{"ship": map[string]any{"type": "Asp Explorer", "id": 3.0}, "ship_in_storage": nil, "loadout_as_of": nil}, ""},
		{"EP4", "ship_not_known", map[string]any{"ship": nil, "ship_in_storage": nil, "not_known": notKnown("ship")}, ""},
		{"EP4", "ship_not_listed", map[string]any{"ship": nil}, "ship"},
		{"EP4", "the_ship_flown", map[string]any{"ship_in_storage": nil}, ""},
		{"EP4", "loadout_not_known", map[string]any{"entries": nil, "materials": nil, "rolls_total": nil, "estimate": nil, "loadout_as_of": nil,
			"not_known": notKnown("loadout")}, ""},
		{"EP4", "storage_said_false", map[string]any{"ship_in_storage": false}, "ship_in_storage"},
		{"EP4", "ship_without_type", map[string]any{"ship": map[string]any{"type_code": "asp"}}, "ship"},
		{"EP4", "ship_not_an_object", map[string]any{"ship": "Asp Explorer"}, "ship"},
		{"EP4", "empty_ship_ident", ship("ship", map[string]any{"ident": " "}), "ship.ident"},
		{"EP4", "rolls_left_out", map[string]any{"rolls_total": nil}, "rolls_total"},
		{"EP4", "entries_left_out", map[string]any{"entries": nil}, "entries"},
		{"EP4", "estimate_without_a_note", map[string]any{"entries": liveMarkedEntries(), "estimate": true}, "rank_rise_note"},
		{"EP4", "estimate_left_out", map[string]any{"estimate": nil}, "estimate"},

		{"EP5", "right", nil, ""},
		{"EP5", "two_entries", map[string]any{"entries": []any{liveRankRiseEntry(nil), liveRankRiseEntry(nil)}}, ""},
		{"EP5", "at_rank_5", map[string]any{"entries": []any{liveRankRiseEntry(map[string]any{"estimate": false})}, "estimate": false, "rank_rise_note": nil}, ""},
		{"EP5", "no_entries", map[string]any{"entries": []any{}, "estimate": false, "rank_rise_note": nil}, "entries"},
		{"EP5", "entry_estimate_left_out", map[string]any{"entries": []any{liveRankRiseEntry(nil), liveRankRiseEntry(map[string]any{"estimate": nil})}}, "entries[].estimate"},
		{"EP5", "estimate_without_a_note", map[string]any{"rank_rise_note": nil}, "rank_rise_note"},
		{"EP5", "marked_with_nothing_to_do_first", map[string]any{"entries": []any{liveRankRiseEntry(nil, 4)}}, "entries[].extra_rolls"},
		{"EP5", "rolls_left_out", map[string]any{"rolls_total": nil}, "rolls_total"},

		{"TR1", "right", nil, ""},
		{"TR1", "holdings_not_known", map[string]any{"target": nil, "options": nil, "count_planned": nil, "not_known": notKnown("holdings")}, ""},
		{"TR1", "no_trade", map[string]any{"options": nil, "no_trade_reason": "at_cap"}, ""},
		{"TR1", "kept_for_plan", map[string]any{"options": tradeOption(map[string]any{"kept_for_plan": 4.0, "left_after": 4.0})}, ""},
		{"TR1", "target_not_listed", map[string]any{"target": nil}, "target"},
		{"TR1", "target_not_an_object", map[string]any{"target": "dataminedwake"}, "target"},
		{"TR1", "neither_options_nor_reason", map[string]any{"options": nil}, "options"},
		{"TR1", "options_not_a_list", map[string]any{"options": "hyperspacetrajectories"}, "options"},
		{"TR1", "pays_nothing", map[string]any{"options": tradeOption(map[string]any{"pay_count": 0.0})}, "options[].pay_count"},
		{"TR1", "receives_nothing", map[string]any{"options": tradeOption(map[string]any{"receive_count": 0.0})}, "options[].receive_count"},
		{"TR1", "receive_as_text", map[string]any{"options": tradeOption(map[string]any{"receive_count": "10"})}, "options[].receive_count"},
		{"TR1", "left_below_zero", map[string]any{"options": tradeOption(map[string]any{"left_after": -1.0})}, "options[].left_after"},
		{"TR1", "left_out", map[string]any{"options": tradeOption(map[string]any{"left_after": nil})}, "options[].left_after"},
		{"TR1", "note_without_a_plan", map[string]any{"kept_for_plan_note": "A note."}, "kept_for_plan_note"},
		{"TR1", "ruled_out_by_plan", map[string]any{"options_ruled_out_by_plan": 2.0}, ""},
		{"TR1", "ruled_out_by_plan_as_0", map[string]any{"options_ruled_out_by_plan": 0.0}, "options_ruled_out_by_plan"},
		{"TR1", "ruled_out_by_plan_in_part", map[string]any{"options_ruled_out_by_plan": 1.5}, "options_ruled_out_by_plan"},
		{"TR1", "ruled_out_by_plan_as_text", map[string]any{"options_ruled_out_by_plan": "2"}, "options_ruled_out_by_plan"},

		{"TR2", "right", nil, ""},
		{"TR2", "nothing_left_by_the_plan", map[string]any{"options": nil, "no_trade_reason": "nothing_to_pay_with", "options_ruled_out_by_plan": 1.0}, ""},
		{"TR2", "kept_for_plan", map[string]any{"options": tradeOption(map[string]any{"kept_for_plan": 4.0, "left_after": 4.0}), "kept_for_plan_note": "A note."}, ""},
		{"TR2", "holdings_not_known", map[string]any{"target": nil, "options": nil, "count_planned": nil, "not_known": notKnown("holdings")}, ""},
		{"TR2", "loadout_not_known", map[string]any{"target": nil, "options": nil, "count_planned": nil, "not_known": notKnown("loadout")}, ""},
		{"TR2", "target_not_listed", map[string]any{"target": nil}, "target"},
		{"TR2", "neither_options_nor_reason", map[string]any{"options": nil}, "options"},
		{"TR2", "left_below_zero", map[string]any{"options": tradeOption(map[string]any{"left_after": -1.0})}, "options[].left_after"},
		{"TR2", "ruled_out_by_plan", map[string]any{"options_ruled_out_by_plan": 2.0}, ""},
		{"TR2", "ruled_out_by_plan_as_0", map[string]any{"options_ruled_out_by_plan": 0.0}, "options_ruled_out_by_plan"},
		{"TR2", "ruled_out_by_plan_in_part", map[string]any{"options_ruled_out_by_plan": 1.5}, "options_ruled_out_by_plan"},
		{"TR2", "ruled_out_by_plan_as_text", map[string]any{"options_ruled_out_by_plan": "2"}, "options_ruled_out_by_plan"},
		{"TR2", "a_ship_by_type_and_id_alone", map[string]any{"ship": map[string]any{"type": "Asp Explorer", "id": 3.0}}, ""},
		{"TR2", "a_ship_with_no_id", map[string]any{"ship": map[string]any{"type": "Asp Explorer"}, "not_known": notKnown("ship.id")}, ""},
		{"TR2", "ship_not_known", map[string]any{"ship": nil, "not_known": notKnown("ship")}, ""},
		{"TR2", "ship_not_listed", map[string]any{"ship": nil}, "ship"},
		{"TR2", "ship_without_type", map[string]any{"ship": map[string]any{"id": 3.0}}, "ship"},
		{"TR2", "ship_not_an_object", map[string]any{"ship": "Asp Explorer"}, "ship"},

		{"SY1", "right", map[string]any{"recipes": liveSynthesisRecipe(nil)}, ""},
		{"SY1", "nothing_can_be_made", map[string]any{"recipes": []any{}, "times_possible_note": nil}, ""},
		{"SY1", "holdings_not_known", map[string]any{"recipes": []any{}, "times_possible_note": nil, "holdings_as_of": nil,
			"changes_since_list": nil, "not_known": notKnown("holdings")}, ""},
		{"SY1", "a_recipe_that_cannot_be_made", nil, "recipes[].times_possible"},
		{"SY1", "times_left_out", map[string]any{"recipes": liveSynthesisRecipe(map[string]any{"times_possible": nil}), "times_possible_note": nil},
			"recipes[].times_possible"},

		{"SY2", "right", nil, ""},
		{"SY2", "one_recipe", map[string]any{"recipes": liveSynthesisRecipe(nil)}, ""},
		{"SY2", "holdings_not_known", map[string]any{"recipes": []any{map[string]any{"kind": "FSD Injection", "grade": "basic", "ingredients": []any{
			map[string]any{"name": "Carbon", "needed": 1.0}}}}, "times_possible_note": nil, "not_known": notKnown("holdings")}, ""},
		{"SY2", "times_without_holdings_listed", map[string]any{"recipes": liveSynthesisRecipe(map[string]any{"times_possible": nil}), "times_possible_note": nil},
			"recipes[].times_possible"},
		{"SY2", "recipes_not_a_list", map[string]any{"recipes": "FSD Injection", "times_possible_note": nil}, "recipes"},
		{"SY2", "recipes_left_out", map[string]any{"recipes": nil, "times_possible_note": nil}, "recipes"},
		{"SY2", "no_kind", map[string]any{"recipes": liveSynthesisRecipe(map[string]any{"kind": ""})}, "recipes[].kind"},
		{"SY2", "other_grade", map[string]any{"recipes": liveSynthesisRecipe(map[string]any{"grade": "grade 1"})}, "recipes[].grade"},
		{"SY2", "no_ingredient", map[string]any{"recipes": liveSynthesisRecipe(map[string]any{"ingredients": []any{}})}, "recipes[].ingredients"},
		{"SY2", "needed_zero", map[string]any{"recipes": liveSynthesisRecipe(map[string]any{"ingredients": []any{
			map[string]any{"name": "Carbon", "needed": 0.0, "held": 5.0}}})}, "recipes[].ingredients[].needed"},
		{"SY2", "held_left_out", map[string]any{"recipes": liveSynthesisRecipe(map[string]any{"ingredients": []any{
			map[string]any{"name": "Carbon", "needed": 1.0}}})}, "recipes[].ingredients[].held"},
		{"SY2", "times_not_by_the_rule", map[string]any{"recipes": liveSynthesisRecipe(map[string]any{"times_possible": 5.0})}, "recipes[].times_possible"},
		{"SY2", "times_added_up", map[string]any{"recipes": liveSynthesisRecipe(map[string]any{"times_possible": 7.0})}, "recipes[].times_possible"},
		{"SY2", "missing_left_out", map[string]any{"recipes": []any{map[string]any{"kind": "FSD Injection", "grade": "standard", "times_possible": 0.0,
			"ingredients": []any{map[string]any{"name": "Cadmium", "needed": 2.0, "held": 1.0}}}}}, "recipes[].ingredients[].missing"},
		{"SY2", "missing_where_enough_is_held", map[string]any{"recipes": liveSynthesisRecipe(map[string]any{"ingredients": []any{
			map[string]any{"name": "Carbon", "needed": 1.0, "held": 5.0, "missing": 0.0}}, "times_possible": 5.0})}, "recipes[].ingredients[].missing"},
		{"SY2", "two_kinds", map[string]any{"recipes": append(liveSynthesisRecipe(nil), liveSynthesisRecipe(map[string]any{"kind": "Life Support"})...)},
			"recipes[].kind"},
		{"SY2", "note_without_times", map[string]any{"recipes": []any{}}, "times_possible_note"},
		{"SY2", "times_without_a_note", map[string]any{"times_possible_note": nil}, "times_possible_note"},
		{"SY2", "no_recipes_note", map[string]any{"recipes_note": nil}, "recipes_note"},
		{"SY2", "blank_recipes_note", map[string]any{"recipes_note": " "}, "recipes_note"},

		{"SY3", "right", nil, ""},
		{"SY3", "two_kinds", map[string]any{"recipes": append(liveSynthesisRecipe(nil), liveSynthesisRecipe(map[string]any{"kind": "Life Support"})...)},
			"recipes[].kind"},
		{"SY3", "game_state_left_out", map[string]any{"game_state": nil}, "game_state"},

		{"CG1", "right", nil, ""},
		{"CG1", "cargo_not_known", map[string]any{"items": nil, "used_t": nil, "room_t": nil, "stolen_total": nil, "cargo_source": nil, "not_known": notKnown("cargo")}, ""},
		{"CG1", "capacity_not_known", map[string]any{"capacity_t": nil, "room_t": nil, "not_known": notKnown("capacity_t")}, ""},
		{"CG1", "cargo_not_listed", map[string]any{"items": nil}, "items"},
		{"CG1", "used_below_zero", map[string]any{"used_t": -1.0, "room_t": nil}, "used_t"},
		{"CG1", "room_not_capacity_less_used", map[string]any{"room_t": 50.0}, "room_t"},
		{"CG1", "room_without_capacity", map[string]any{"capacity_t": nil}, "room_t"},
		{"CG1", "other_source", map[string]any{"cargo_source": "srv"}, "cargo_source"},
		{"CG1", "a_ship_by_type_and_id_alone", map[string]any{"ship": map[string]any{"type": "Asp Explorer", "id": 3.0}}, ""},
		{"CG1", "a_ship_with_no_id", map[string]any{"ship": map[string]any{"type": "Asp Explorer"}, "not_known": notKnown("ship.id")}, ""},
		{"CG1", "ship_not_known", map[string]any{"ship": nil, "not_known": notKnown("ship")}, ""},
		{"CG1", "ship_not_listed", map[string]any{"ship": nil}, "ship"},
		{"CG1", "ship_without_type", map[string]any{"ship": map[string]any{"id": 3.0}}, "ship"},
		{"CG1", "ship_not_an_object", map[string]any{"ship": "Asp Explorer"}, "ship"},

		{"CG2", "right", nil, ""},
		{"CG2", "legal_state_not_known", map[string]any{"legal_state": nil, "not_known": notKnown("legal_state")}, ""},
		{"CG2", "legal_state_not_listed", map[string]any{"legal_state": nil}, "legal_state"},
		{"CG2", "stolen_below_zero", map[string]any{"stolen_total": -1.0}, "stolen_total"},
		{"CG2", "stolen_above_used", map[string]any{"stolen_total": 11.0}, "stolen_total"},
		{"CG2", "stolen_left_out", map[string]any{"stolen_total": nil}, "stolen_total"},
		{"CG2", "a_ship_by_type_and_id_alone", map[string]any{"ship": map[string]any{"type": "Asp Explorer", "id": 3.0}}, ""},
		{"CG2", "a_ship_with_no_id", map[string]any{"ship": map[string]any{"type": "Asp Explorer"}, "not_known": notKnown("ship.id")}, ""},
		{"CG2", "ship_not_known", map[string]any{"ship": nil, "not_known": notKnown("ship")}, ""},
		{"CG2", "ship_not_listed", map[string]any{"ship": nil}, "ship"},
		{"CG2", "ship_without_type", map[string]any{"ship": map[string]any{"id": 3.0}}, "ship"},
		{"CG2", "ship_not_an_object", map[string]any{"ship": "Asp Explorer"}, "ship"},

		{"CG3", "right", nil, ""},
		{"CG3", "nothing_marked", map[string]any{"powerplay_total": 0.0, "items": []any{liveCargoRow(false)}}, ""},
		{"CG3", "cargo_not_known", map[string]any{"items": nil, "used_t": nil, "room_t": nil, "stolen_total": nil, "powerplay_total": nil,
			"cargo_source": nil, "not_known": notKnown("cargo")}, ""},
		{"CG3", "cargo_not_listed", map[string]any{"items": nil, "powerplay_total": nil}, "items"},
		{"CG3", "mark_not_true_or_false", map[string]any{"items": []any{row(liveCargoRow(true), map[string]any{"powerplay_good": "true"})}}, "items[].powerplay_good"},
		{"CG3", "mark_left_out", map[string]any{"items": []any{row(liveCargoRow(true), map[string]any{"powerplay_good": nil})}}, "items[].powerplay_good"},
		{"CG3", "total_left_out", map[string]any{"powerplay_total": nil}, "powerplay_total"},
		{"CG3", "total_below_zero", map[string]any{"powerplay_total": -1.0}, "powerplay_total"},
		{"CG3", "total_as_text", map[string]any{"powerplay_total": "4"}, "powerplay_total"},
		{"CG3", "total_above_used", map[string]any{"powerplay_total": 11.0}, "powerplay_total"},
		{"CG3", "a_ship_by_type_and_id_alone", map[string]any{"ship": map[string]any{"type": "Asp Explorer", "id": 3.0}}, ""},
		{"CG3", "a_ship_with_no_id", map[string]any{"ship": map[string]any{"type": "Asp Explorer"}, "not_known": notKnown("ship.id")}, ""},
		{"CG3", "ship_not_known", map[string]any{"ship": nil, "not_known": notKnown("ship")}, ""},
		{"CG3", "ship_not_listed", map[string]any{"ship": nil}, "ship"},
		{"CG3", "ship_without_type", map[string]any{"ship": map[string]any{"id": 3.0}}, "ship"},
		{"CG3", "ship_not_an_object", map[string]any{"ship": "Asp Explorer"}, "ship"},

		{"CS1", "right", nil, ""},
		{"CS1", "starting", map[string]any{"game_state": "starting"}, ""},
		{"CS1", "no_line_read", map[string]any{"as_of": nil, "age_seconds": nil}, ""},
		{"CS1", "place_not_known", map[string]any{"system": nil, "not_known": notKnown("place")}, ""},
		{"CS1", "other_game_state", map[string]any{"game_state": "running"}, "game_state"},
		{"CS1", "no_game_state", map[string]any{"game_state": nil}, "game_state"},
		{"CS1", "age_below_zero", map[string]any{"age_seconds": -1.0}, "age_seconds"},
		{"CS1", "age_as_text", map[string]any{"age_seconds": "0"}, "age_seconds"},
		{"CS1", "age_left_out", map[string]any{"age_seconds": nil}, "age_seconds"},
		{"CS1", "empty_system", map[string]any{"system": ""}, "system"},
		{"CS1", "place_not_listed", map[string]any{"system": nil, "not_known": notKnown("ship")}, "system"},
		{"CS1", "not_known_not_a_list", map[string]any{"system": nil, "not_known": "place"}, "not_known"},
		{"CS1", "empty_ship_name", ship("ship", map[string]any{"name": ""}), "ship.name"},

		{"CS2", "right", nil, ""},
		{"CS2", "from_login", map[string]any{"credits_source": "login"}, ""},
		{"CS2", "credits_not_known", map[string]any{"credits": nil, "credits_source": nil, "not_known": notKnown("credits")}, ""},
		{"CS2", "credits_below_zero", map[string]any{"credits": -1.0}, "credits"},
		{"CS2", "credits_as_text", map[string]any{"credits": "5"}, "credits"},
		{"CS2", "credits_not_listed", map[string]any{"credits": nil, "credits_source": nil}, "credits"},
		{"CS2", "other_source", map[string]any{"credits_source": "bank"}, "credits_source"},
		{"CS2", "no_source", map[string]any{"credits_source": nil}, "credits_source"},
		{"CS2", "empty_ship_ident", ship("ship", map[string]any{"ident": ""}), "ship.ident"},

		{"TL1", "right", nil, ""},
		{"TL1", "not_known", tradesNotKnown, ""},
		{"TL1", "nothing_traded", nothingTraded, ""},
		{"TL1", "from_the_oldest_journal", map[string]any{"counts_from_reason": "oldest_journal"}, ""},
		{"TL1", "a_purchase", map[string]any{"trades": []any{purchase}, "total": 1.0}, ""},
		{"TL1", "a_loss", liveTrade(map[string]any{"profit_cr": -2000.0}), ""},
		{"TL1", "trades_left_out", map[string]any{"trades": nil}, "trades"},
		{"TL1", "trades_not_a_list", map[string]any{"trades": "Narcotics"}, "trades"},
		{"TL1", "commodity_totals_left_out", map[string]any{"commodity_totals": nil}, "commodity_totals"},
		{"TL1", "smuggling_prices_left_out", map[string]any{"latest_smuggling_prices": nil}, "latest_smuggling_prices"},
		{"TL1", "a_kind_not_in_the_list", liveTrade(map[string]any{"kind": "swap"}), "trades[].kind"},
		{"TL1", "a_trade_without_a_commodity", liveTrade(map[string]any{"commodity": nil}), "trades[].commodity"},
		{"TL1", "a_trade_without_a_code", liveTrade(map[string]any{"commodity_code": ""}), "trades[].commodity_code"},
		{"TL1", "a_count_as_text", liveTrade(map[string]any{"count": "4"}), "trades[].count"},
		{"TL1", "a_price_left_out", liveTrade(map[string]any{"price_cr": nil}), "trades[].price_cr"},
		{"TL1", "a_total_as_text", liveTrade(map[string]any{"total_cr": "18000"}), "trades[].total_cr"},
		{"TL1", "a_purchase_not_bought", map[string]any{"trades": []any{row(purchase, map[string]any{"not_bought": true})}, "total": 1.0},
			"trades[].not_bought"},
		{"TL1", "a_profit_beside_not_bought", liveTrade(map[string]any{"not_bought": true}), "trades[].profit_cr"},
		{"TL1", "total_below_the_trades_shown", map[string]any{"total": 1.0}, "total"},
		{"TL1", "total_left_out", map[string]any{"total": nil}, "total"},
		{"TL1", "totals_not_an_object", map[string]any{"totals": "2"}, "totals"},
		{"TL1", "trades_not_buys_plus_sales", liveTotals(map[string]any{"trades": 3.0}), "totals.trades"},
		{"TL1", "totals_without_sales", liveTotals(map[string]any{"sales": nil}), "totals.trades"},
		{"TL1", "a_smuggling_price_without_a_commodity", liveSmugglingPrice(map[string]any{"commodity": nil}), "latest_smuggling_prices[].commodity"},
		{"TL1", "a_smuggling_price_as_text", liveSmugglingPrice(map[string]any{"price_cr": "4500"}), "latest_smuggling_prices[].price_cr"},
		{"TL1", "a_smuggling_price_of_no_sale", liveSmugglingPrice(map[string]any{"sales": 0.0}), "latest_smuggling_prices[].sales"},
		{"TL1", "a_smuggling_price_of_half_a_sale", liveSmugglingPrice(map[string]any{"sales": 1.5}), "latest_smuggling_prices[].sales"},
		{"TL1", "a_smuggling_price_without_a_mark", liveSmugglingPrice(map[string]any{"black_market": nil, "illegal": false}),
			"latest_smuggling_prices[]"},
		{"TL1", "reason_not_in_the_list", map[string]any{"counts_from_reason": "last_death"}, "counts_from_reason"},
		{"TL1", "reason_left_out", map[string]any{"counts_from_reason": nil}, "counts_from_reason"},
		{"TL1", "game_state_left_out", map[string]any{"game_state": nil}, "game_state"},

		{"TL2", "right", nil, ""},
		{"TL2", "not_known", tradesNotKnown, ""},
		{"TL2", "a_purchase", map[string]any{"trades": []any{purchase}, "total": 1.0}, "trades[]"},
		{"TL2", "a_sale_without_a_mark", liveTrade(map[string]any{"black_market": nil, "illegal": nil}), "trades[]"},

		{"TL3", "right", nil, ""},
		{"TL3", "a_purchase", map[string]any{"trades": []any{purchase}, "total": 1.0}, ""},
		{"TL3", "a_profit_beside_not_bought", liveTrade(map[string]any{"not_bought": true}), "trades[].profit_cr"},

		{"CM1", "right", nil, ""},
		{"CM1", "market_not_known", marketNotKnown, ""},
		{"CM1", "here_not_known", map[string]any{"player_at_this_station": nil, "not_known": notKnown("player_at_this_station")}, ""},
		{"CM1", "another_station", map[string]any{"player_at_this_station": false}, ""},
		{"CM1", "nothing_traded", map[string]any{"commodities": []any{}, "total": 0.0}, ""},
		{"CM1", "a_figure_left_out", map[string]any{"commodities": []any{liveMarketRow(map[string]any{"mean_price_cr": nil, "rare": nil})}}, ""},
		{"CM1", "a_stock_only", map[string]any{"commodities": []any{liveMarketRow(map[string]any{"demand": nil})}}, ""},
		{"CM1", "market_as_of_left_out", map[string]any{"market_as_of": nil}, "market_as_of"},
		{"CM1", "market_as_of_empty", map[string]any{"market_as_of": ""}, "market_as_of"},
		{"CM1", "commodities_left_out", map[string]any{"commodities": nil}, "commodities"},
		{"CM1", "commodities_not_a_list", map[string]any{"commodities": "Gold"}, "commodities"},
		{"CM1", "a_row_without_a_name", map[string]any{"commodities": []any{liveMarketRow(map[string]any{"name": nil})}}, "commodities[].name"},
		{"CM1", "a_row_of_an_empty_code", map[string]any{"commodities": []any{liveMarketRow(map[string]any{"code": ""})}}, "commodities[].code"},
		{"CM1", "a_price_below_zero", map[string]any{"commodities": []any{liveMarketRow(map[string]any{"buy_price_cr": -1.0})}}, "commodities[].buy_price_cr"},
		{"CM1", "a_price_as_text", map[string]any{"commodities": []any{liveMarketRow(map[string]any{"sell_price_cr": "9100"})}}, "commodities[].sell_price_cr"},
		{"CM1", "a_mean_price_of_a_fraction", map[string]any{"commodities": []any{liveMarketRow(map[string]any{"mean_price_cr": 9400.5})}}, "commodities[].mean_price_cr"},
		{"CM1", "a_bracket_below_zero", map[string]any{"commodities": []any{liveMarketRow(map[string]any{"demand_bracket": -1.0})}}, "commodities[].demand_bracket"},
		{"CM1", "a_row_not_traded", map[string]any{"commodities": []any{liveMarketRow(map[string]any{"stock": 0.0, "demand": 0.0})}}, "commodities[]"},
		{"CM1", "a_row_without_stock_or_demand", map[string]any{"commodities": []any{liveMarketRow(map[string]any{"stock": nil, "demand": nil})}}, "commodities[]"},
		{"CM1", "total_below_the_rows", map[string]any{"total": 1.0}, "total"},
		{"CM1", "total_left_out", map[string]any{"total": nil}, "total"},
		{"CM1", "not_traded_below_zero", map[string]any{"not_traded": -1.0}, "not_traded"},
		{"CM1", "not_traded_as_text", map[string]any{"not_traded": "3"}, "not_traded"},
		{"CM1", "here_as_text", map[string]any{"player_at_this_station": "true"}, "player_at_this_station"},
		{"CM1", "here_not_listed", map[string]any{"player_at_this_station": nil}, "player_at_this_station"},
		{"CM1", "game_state_left_out", map[string]any{"game_state": nil}, "game_state"},

		{"CM2", "right", nil, ""},
		{"CM2", "market_not_known", marketNotKnown, ""},
		{"CM2", "three_rows", map[string]any{"commodities": []any{liveMarketRow(nil), liveMarketRow(nil), liveMarketRow(nil)}, "total": 3.0}, "commodities"},

		{"CM3", "right", nil, ""},
		{"CM3", "market_not_known", marketNotKnown, ""},
		{"CM3", "a_row_not_traded", map[string]any{"commodities": []any{liveMarketRow(map[string]any{"stock": 0.0, "demand": 0.0})}}, "commodities[]"},

		{"EX1", "right", nil, ""},
		{"EX1", "not_known", exobiologyNotKnown, ""},
		{"EX1", "nothing_logged", map[string]any{"body_records": []any{}, "total": 0.0,
			"unsold": map[string]any{"species": 0.0, "base_value_cr": 0.0, "values_not_known": 0.0, "values_unsure": 0.0}, "unmatched_sales": nil}, ""},
		{"EX1", "from_the_oldest_journal", map[string]any{"counts_from_reason": "oldest_journal"}, ""},
		{"EX1", "no_record_left_out", map[string]any{"no_record": nil}, ""},
		{"EX1", "a_sold_species", exobiologySpecies(map[string]any{
			"sold": true, "sold_at": "2026-12-01T18:12:00Z", "sale_value_cr": 1000000.0, "sale_bonus_cr": 4000000.0,
		}), ""},
		{"EX1", "a_species_with_no_value_or_genus", exobiologySpecies(map[string]any{"base_value_cr": nil, "value_unsure": nil, "genus": nil}), ""},
		{"EX1", "counts_left_out", exobiologyRecord(map[string]any{"genera_left_out": 1.0, "genera_not_analysed_left_out": 2.0, "species_left_out": 3.0}), ""},
		{"EX1", "reason_not_in_the_list", map[string]any{"counts_from_reason": "last_death"}, "counts_from_reason"},
		{"EX1", "reason_left_out", map[string]any{"counts_from_reason": nil}, "counts_from_reason"},
		{"EX1", "records_left_out", map[string]any{"body_records": nil}, "body_records"},
		{"EX1", "records_not_a_list", map[string]any{"body_records": "Mars"}, "body_records"},
		{"EX1", "an_empty_system", exobiologyRecord(map[string]any{"system": ""}), "body_records[].system"},
		{"EX1", "an_empty_body", exobiologyRecord(map[string]any{"body": ""}), "body_records[].body"},
		{"EX1", "neither_body_nor_id", exobiologyRecord(map[string]any{"body": nil}), "body_records[].body_id"},
		{"EX1", "an_id_below_zero", exobiologyRecord(map[string]any{"body": nil, "body_id": -1.0}), "body_records[].body_id"},
		{"EX1", "an_id_of_a_fraction", exobiologyRecord(map[string]any{"body": nil, "body_id": 4.5}), "body_records[].body_id"},
		{"EX1", "mapped_as_text", exobiologyRecord(map[string]any{"mapped": "true"}), "body_records[].mapped"},
		{"EX1", "mapped_left_out", exobiologyRecord(map[string]any{"mapped": nil}), "body_records[].mapped"},
		{"EX1", "genera_left_out", exobiologyRecord(map[string]any{"genera": nil}), "body_records[].genera"},
		{"EX1", "a_genus_not_a_text", exobiologyRecord(map[string]any{"genera": []any{1.0}}), "body_records[].genera"},
		{"EX1", "genera_not_analysed_not_a_list", exobiologyRecord(map[string]any{"genera_not_analysed": "Osseus"}), "body_records[].genera_not_analysed"},
		{"EX1", "a_count_left_out_of_zero", exobiologyRecord(map[string]any{"species_left_out": 0.0}), "body_records[].species_left_out"},
		{"EX1", "a_count_left_out_of_a_fraction", exobiologyRecord(map[string]any{"genera_left_out": 1.5}), "body_records[].genera_left_out"},
		{"EX1", "species_left_out_of_a_record", exobiologyRecord(map[string]any{"species": nil}), "body_records[].species"},
		{"EX1", "a_species_without_a_name", exobiologySpecies(map[string]any{"species": nil}), "body_records[].species[].species"},
		{"EX1", "an_empty_genus", exobiologySpecies(map[string]any{"genus": ""}), "body_records[].species[].genus"},
		{"EX1", "a_progress_not_in_the_list", exobiologySpecies(map[string]any{"progress": "lost"}), "body_records[].species[].progress"},
		{"EX1", "progress_left_out", exobiologySpecies(map[string]any{"progress": nil}), "body_records[].species[].progress"},
		{"EX1", "a_value_below_zero", exobiologySpecies(map[string]any{"base_value_cr": -1.0}), "body_records[].species[].base_value_cr"},
		{"EX1", "a_sale_value_as_text", exobiologySpecies(map[string]any{"sale_value_cr": "1000000"}), "body_records[].species[].sale_value_cr"},
		{"EX1", "a_bonus_of_a_fraction", exobiologySpecies(map[string]any{"sale_bonus_cr": 0.5}), "body_records[].species[].sale_bonus_cr"},
		{"EX1", "an_empty_doubt", exobiologySpecies(map[string]any{"value_unsure": ""}), "body_records[].species[].value_unsure"},
		{"EX1", "sold_as_text", exobiologySpecies(map[string]any{"sold": "false"}), "body_records[].species[].sold"},
		{"EX1", "sold_said_of_a_dropped_species", exobiologySpecies(map[string]any{"progress": "dropped"}), "body_records[].species[].sold"},
		{"EX1", "total_below_the_records", map[string]any{"total": 1.0}, "total"},
		{"EX1", "total_left_out", map[string]any{"total": nil}, "total"},
		{"EX1", "unsold_left_out", map[string]any{"unsold": nil}, "unsold"},
		{"EX1", "unsold_not_an_object", map[string]any{"unsold": 1.0}, "unsold"},
		{"EX1", "unsold_species_below_zero", exobiologyUnsold(map[string]any{"species": -1.0}), "unsold.species"},
		{"EX1", "unsold_value_as_text", exobiologyUnsold(map[string]any{"base_value_cr": "1000000"}), "unsold.base_value_cr"},
		{"EX1", "unsold_count_left_out", exobiologyUnsold(map[string]any{"values_unsure": nil}), "unsold.values_unsure"},
		{"EX1", "more_values_not_known_than_species", exobiologyUnsold(map[string]any{"values_not_known": 2.0}), "unsold.values_not_known"},
		{"EX1", "more_values_unsure_than_species", exobiologyUnsold(map[string]any{"values_unsure": 2.0}), "unsold.values_unsure"},
		{"EX1", "unmatched_sales_not_an_object", map[string]any{"unmatched_sales": 1.0}, "unmatched_sales"},
		{"EX1", "unmatched_sales_of_no_item", unmatchedSales(map[string]any{"items": 0.0}), "unmatched_sales.items"},
		{"EX1", "unmatched_value_below_zero", unmatchedSales(map[string]any{"value_cr": -1.0}), "unmatched_sales.value_cr"},
		{"EX1", "unmatched_bonus_left_out", unmatchedSales(map[string]any{"bonus_cr": nil}), "unmatched_sales.bonus_cr"},
		{"EX1", "no_record_not_a_list", map[string]any{"no_record": "Pluto"}, "no_record"},
		{"EX1", "no_record_of_an_empty_name", map[string]any{"no_record": []any{""}}, "no_record"},
		{"EX1", "game_state_left_out", map[string]any{"game_state": nil}, "game_state"},
		{"EX1", "nothing_taken_out", map[string]any{"removed_by_deaths": nil}, ""},
		{"EX1", "taken_out_with_every_value_known", removedByDeaths(map[string]any{"values_not_known": nil, "values_unsure": nil}), ""},
		{"EX1", "taken_out_not_an_object", map[string]any{"removed_by_deaths": 1.0}, "removed_by_deaths"},
		{"EX1", "none_taken_out", removedByDeaths(map[string]any{"species": 0.0}), "removed_by_deaths.species"},
		{"EX1", "species_taken_out_left_out", removedByDeaths(map[string]any{"species": nil}), "removed_by_deaths.species"},
		{"EX1", "value_taken_out_below_zero", removedByDeaths(map[string]any{"base_value_cr": -1.0}), "removed_by_deaths.base_value_cr"},
		{"EX1", "values_not_known_taken_out_as_0", removedByDeaths(map[string]any{"values_not_known": 0.0}), "removed_by_deaths.values_not_known"},
		{"EX1", "more_values_taken_out_not_known_than_species", removedByDeaths(map[string]any{"values_not_known": 4.0}), "removed_by_deaths.values_not_known"},
		{"EX1", "more_values_taken_out_in_doubt_than_species", removedByDeaths(map[string]any{"values_unsure": 4.0}), "removed_by_deaths.values_unsure"},
		{"EX1", "no_time_of_the_death", removedByDeaths(map[string]any{"last_death_at": nil}), "removed_by_deaths.last_death_at"},
		{"EX1", "a_death_at_no_time", removedByDeaths(map[string]any{"last_death_at": "yesterday"}), "removed_by_deaths.last_death_at"},

		{"EX2", "right", oneRecord, ""},
		{"EX2", "not_known", exobiologyNotKnown, ""},
		{"EX2", "a_dropped_species", nil, "body_records[].species[]"},
		{"EX2", "a_sold_species", map[string]any{"body_records": exobiologySpecies(map[string]any{
			"sold": true, "sold_at": "2026-12-01T18:12:00Z", "sale_value_cr": 1000000.0, "sale_bonus_cr": 0.0,
		})["body_records"].([]any)[:1], "total": 1.0}, "body_records[].species[]"},
		{"EX2", "none_taken_out", row(oneRecord, removedByDeaths(map[string]any{"species": 0.0})), "removed_by_deaths.species"},

		{"EX3", "right", nil, ""},
		{"EX3", "not_known", exobiologyNotKnown, ""},
		{"EX3", "a_body_by_its_id_alone", exobiologyRecord(map[string]any{"system": nil, "body": nil, "body_id": 12.0}), ""},
		{"EX3", "none_taken_out", removedByDeaths(map[string]any{"species": 0.0}), "removed_by_deaths.species"},

		{"EX4", "right", nil, ""},
		{"EX4", "not_known", exobiologyNotKnown, ""},
		{"EX4", "every_name_found", map[string]any{"no_record": []any{}}, ""},
		{"EX4", "every_name_not_found", map[string]any{"no_record": []any{"Mars", "Titan", "Pluto"}}, ""},
		{"EX4", "no_record_left_out", map[string]any{"no_record": nil}, "no_record"},
		{"EX4", "more_names_than_asked", map[string]any{"no_record": []any{"Mars", "Titan", "Pluto", "Ceres"}}, "no_record"},
		{"EX4", "none_taken_out", removedByDeaths(map[string]any{"species": 0.0}), "removed_by_deaths.species"},

		{"EX5", "right", nil, ""},
		{"EX5", "not_known", exobiologyNotKnown, ""},
		{"EX5", "no_record_left_out", map[string]any{"no_record": nil}, "no_record"},
		{"EX5", "no_record_left_out_and_not_known_not_a_list", map[string]any{"no_record": nil, "not_known": "body_records"}, "not_known"},
		{"EX5", "none_taken_out", removedByDeaths(map[string]any{"species": 0.0}), "removed_by_deaths.species"},

		{"ST1", "right", nil, ""},
		{"ST1", "not_known", careerNotKnown, ""},
		{"ST1", "the_name_found", map[string]any{"sections_not_found": []any{}, "section_names": nil}, ""},
		{"ST1", "names_not_found_left_out", map[string]any{"sections_not_found": nil}, "sections_not_found"},
		{"ST1", "names_not_found_left_out_and_not_known_not_a_list", map[string]any{"sections_not_found": nil, "not_known": "statistics"}, "not_known"},
		{"ST1", "more_names_than_asked", map[string]any{"sections_not_found": []any{"Piracy", "Other"}}, "sections_not_found"},
		{"ST1", "more_sections_than_asked", map[string]any{"statistics": []any{
			map[string]any{"section": "Crime", "figures": map[string]any{}}, map[string]any{"section": "Combat", "figures": map[string]any{}}}}, "statistics"},

		{"ST2", "right", nil, ""},
		{"ST2", "not_known", careerNotKnown, ""},
		{"ST2", "no_count_and_no_names", map[string]any{"sections_left_out": nil, "values_outside_sections": nil, "sections_not_found": nil, "section_names": nil}, ""},
		{"ST2", "a_section_with_no_figure", statisticsSection(map[string]any{"figures": map[string]any{}, "not_shown": nil}), ""},
		{"ST2", "a_figure_below_zero", statisticsSection(map[string]any{"figures": map[string]any{"Made_Up": -1.0}}), ""},
		{"ST2", "time_left_out", map[string]any{"statistics_as_of": nil}, "statistics_as_of"},
		{"ST2", "an_empty_time", map[string]any{"statistics_as_of": ""}, "statistics_as_of"},
		{"ST2", "statistics_left_out", map[string]any{"statistics": nil}, "statistics"},
		{"ST2", "statistics_not_a_list", map[string]any{"statistics": map[string]any{}}, "statistics"},
		{"ST2", "a_section_without_a_name", statisticsSection(map[string]any{"section": nil}), "statistics[].section"},
		{"ST2", "figures_left_out", statisticsSection(map[string]any{"figures": nil}), "statistics[].figures"},
		{"ST2", "figures_a_list", statisticsSection(map[string]any{"figures": []any{1.0}}), "statistics[].figures"},
		{"ST2", "a_figure_as_text", statisticsSection(map[string]any{"figures": map[string]any{"Systems_Visited": "12"}}), "statistics[].figures"},
		{"ST2", "nothing_not_shown_counted", statisticsSection(map[string]any{"not_shown": 0.0}), "statistics[].not_shown"},
		{"ST2", "a_count_of_a_fraction", statisticsSection(map[string]any{"not_shown": 1.5}), "statistics[].not_shown"},
		{"ST2", "no_section_left_out_counted", map[string]any{"sections_left_out": 0.0}, "sections_left_out"},
		{"ST2", "values_outside_as_text", map[string]any{"values_outside_sections": "1"}, "values_outside_sections"},
		{"ST2", "names_not_found_not_a_list", map[string]any{"sections_not_found": "Piracy"}, "sections_not_found"},
		{"ST2", "an_empty_name_to_choose_from", map[string]any{"section_names": []any{""}}, "section_names"},
		{"ST2", "game_state_left_out", map[string]any{"game_state": nil}, "game_state"},

		{"ST3", "right", nil, ""},
		{"ST3", "not_known", careerNotKnown, ""},
		{"ST3", "neither_found", map[string]any{"statistics": []any{}, "sections_not_found": []any{"bank account", "Piracy"}}, ""},
		{"ST3", "names_not_found_left_out", map[string]any{"sections_not_found": nil}, "sections_not_found"},
		{"ST3", "more_names_than_asked", map[string]any{"sections_not_found": []any{"bank account", "Piracy", "Other"}}, "sections_not_found"},

		{"FR1", "right", nil, ""},
		{"FR1", "not_known", factionsNotKnown, ""},
		{"FR1", "at_zero_itself", factionRows(0), ""},
		{"FR1", "not_found", map[string]any{"faction_records": []any{}, "total": 0.0, "at_zero": nil, "not_seen": []any{"mother gaia"}}, ""},
		{"FR1", "names_not_seen_left_out", map[string]any{"not_seen": nil}, "not_seen"},
		{"FR1", "names_not_seen_left_out_and_not_known_not_a_list", map[string]any{"not_seen": nil, "not_known": "faction_records"}, "not_known"},
		{"FR1", "more_names_than_asked", map[string]any{"not_seen": []any{"One", "Two"}}, "not_seen"},
		{"FR1", "more_factions_than_asked", factionRows(5, 4), "faction_records"},

		{"FR2", "right", nil, ""},
		{"FR2", "not_known", factionsNotKnown, ""},
		{"FR2", "no_faction", map[string]any{"faction_records": []any{}, "total": 0.0, "not_seen": nil}, ""},
		{"FR2", "from_the_oldest_journal", map[string]any{"counts_from_reason": "oldest_journal"}, ""},
		{"FR2", "highest_first_with_a_tie", factionRows(90, 35, 35, -2.5), ""},
		{"FR2", "lowest_first", factionRows(-2.5, 35), "faction_records[].reputation"},
		{"FR2", "one_at_zero", factionRows(35, 0, -2.5), "faction_records[].reputation"},
		{"FR2", "a_figure_as_text", factionChange(map[string]any{"reputation": "12.5"}), "faction_records[].reputation"},
		{"FR2", "a_figure_left_out", factionChange(map[string]any{"reputation": nil}), "faction_records[].reputation"},
		{"FR2", "no_faction_name", factionChange(map[string]any{"faction": nil}), "faction_records[].faction"},
		{"FR2", "an_empty_system", factionChange(map[string]any{"system": ""}), "faction_records[].system"},
		{"FR2", "no_time", factionChange(map[string]any{"seen_at": nil}), "faction_records[].seen_at"},
		{"FR2", "reason_left_out", map[string]any{"counts_from_reason": nil}, "counts_from_reason"},
		{"FR2", "reason_not_in_the_list", map[string]any{"counts_from_reason": "last_death"}, "counts_from_reason"},
		{"FR2", "factions_left_out", map[string]any{"faction_records": nil}, "faction_records"},
		{"FR2", "total_below_the_rows", map[string]any{"total": 0.0}, "total"},
		{"FR2", "total_left_out", map[string]any{"total": nil}, "total"},
		{"FR2", "those_at_zero_left_out", map[string]any{"at_zero": nil}, "at_zero"},
		{"FR2", "those_at_zero_below_zero", map[string]any{"at_zero": -1.0}, "at_zero"},
		{"FR2", "names_not_seen_not_a_list", map[string]any{"not_seen": "One"}, "not_seen"},
		{"FR2", "game_state_left_out", map[string]any{"game_state": nil}, "game_state"},

		{"FR3", "right", nil, ""},
		{"FR3", "not_known", factionsNotKnown, ""},
		{"FR3", "one_at_zero", factionRows(12.5, 0), ""},
		{"FR3", "names_not_seen_left_out", map[string]any{"not_seen": nil}, "not_seen"},
		{"FR3", "more_factions_than_asked", factionRows(4, 3, 2, 1), "faction_records"},

		{"FR4", "right", nil, ""},
		{"FR4", "not_known", factionsNotKnown, ""},
		{"FR4", "a_page_past_the_last", map[string]any{"faction_records": []any{}, "total": 1.0, "page": 1.0}, ""},
		{"FR4", "more_rows_than_asked", factionRows(4, 3, 2), "faction_records"},
		{"FR4", "one_at_zero", factionRows(0), "faction_records[].reputation"},
		{"FR4", "those_at_zero_left_out", map[string]any{"at_zero": nil}, "at_zero"},

		{"CS3", "right", nil, ""},
		{"CS3", "ship_not_known", map[string]any{"ship": nil, "not_known": notKnown("ship")}, ""},
		{"CS3", "ship_without_type", map[string]any{"ship": map[string]any{"type_code": "cobramkiii"}}, "ship"},
		{"CS3", "ship_not_an_object", map[string]any{"ship": "Cobra Mk III"}, "ship"},
		{"CS3", "ship_not_listed", map[string]any{"ship": nil}, "ship"},
		{"CS3", "ship_with_no_name", ship("ship", map[string]any{"name": nil}), ""},
		{"CS3", "ship_with_no_name_or_ident", map[string]any{"ship": map[string]any{"type": "Cobra Mk III"},
			"not_known": notKnown("ship.ident")}, ""},
		{"CS3", "empty_ship_name", ship("ship", map[string]any{"name": ""}), "ship.name"},
		{"CS3", "ship_name_of_one_space", ship("ship", map[string]any{"name": " "}), "ship.name"},
		{"CS3", "empty_ship_ident", ship("ship", map[string]any{"ident": ""}), "ship.ident"},
		{"CS3", "ship_ident_of_spaces", ship("ship", map[string]any{"ident": "  "}), "ship.ident"},
	}
	for _, c := range cases {
		t.Run(c.id+"/"+c.name, func(t *testing.T) {
			base := liveAnswer()
			switch c.id {
			case "SL1", "SL2", "SL3", "SL4", "SL5", "SL6":
				base = liveLoadoutAnswer()
			case "SL7":
				base = liveStoredLoadoutAnswer()
			case "PR1":
				base = liveRouteAnswer()
			case "MA1", "MA2", "MA3":
				base = liveMaterialsAnswer()
			case "CG1", "CG2":
				base = liveCargoAnswer()
			case "CG3":
				base = livePowerplayCargoAnswer()
			case "EN1", "EN2", "EN3", "EN4":
				base = liveEngineersAnswer()
			case "EN5":
				base = row(liveEngineersAnswer(), map[string]any{"offers_read_as": "Shield Generator"})
			case "EP1", "EP2":
				base = livePlanAnswer()
			case "EP3", "EP5":
				base = liveRankRiseAnswer()
			case "EP4":
				base = liveStoredPlanAnswer()
			case "TR1", "TR2":
				base = liveTradeAnswer()
			case "SY1", "SY2", "SY3":
				base = liveSynthesisAnswer()
			case "MI1":
				base = liveMissionsAnswer()
			case "SS1", "SS2":
				base = liveShipsAnswer()
			case "SM1", "SM2":
				base = liveModulesAnswer()
			case "RK1":
				base = liveRanksAnswer()
			case "UV1":
				base = liveVouchersAnswer()
			case "PP1", "PP2":
				base = livePledgeAnswer()
			case "RK2":
				base = liveReputationAnswer()
			case "PO1", "PO2", "PO3":
				base = livePoliticsAnswer()
			case "SG1", "SG2", "SG3":
				base = liveSignalsAnswer()
			case "LS1", "LS2":
				base = liveCrimesAnswer()
			case "TL1", "TL2", "TL3":
				base = liveTradeLogAnswer()
			case "CM1", "CM2", "CM3":
				base = liveMarketAnswer()
			case "EX1", "EX2", "EX3", "EX4", "EX5":
				base = liveExobiologyAnswer()
			case "ST1", "ST2", "ST3":
				base = liveCareerStatisticsAnswer()
			case "FR1", "FR2", "FR3", "FR4":
				base = liveFactionReputationAnswer()
			}
			got := byID(t, c.id).LiveCheck(row(base, c.change))
			if c.field == "" {
				if len(got) != 0 {
					t.Errorf("LiveCheck found %v in a right answer", got)
				}
				return
			}
			if len(got) == 0 {
				t.Fatalf("LiveCheck found nothing wrong; %s is broken", c.field)
			}
			for _, f := range got {
				if f.Field != c.field || f.Check == "" {
					t.Errorf("finding %+v, want one that names %s and its check", f, c.field)
				}
			}
		})
	}
}

// TestLiveChecksNeverCarryAValue gives every LiveCheck an answer in which
// every value is a marker string, which breaks every check that looks at a
// type, and asserts that no finding carries a marker: a finding names a check
// and a field, and nothing of the answer.
func TestLiveChecksNeverCarryAValue(t *testing.T) {
	n := 0
	for _, s := range scenarios.All() {
		if s.LiveCheck == nil {
			continue
		}
		n++
		t.Run(s.ID, func(t *testing.T) {
			marked := map[string]any{}
			for i, key := range []string{
				"commander", "system", "system_seen_at", "body", "station", "station_type",
				"docked", "landed", "on_foot", "ship", "credits", "credits_as_of", "credits_source",
				"legal_state", "as_of", "age_seconds", "game_state", "login_in_progress",
				"not_known", "warnings", "data_source",
			} {
				marked[key] = fmt.Sprintf("MARKER-%02d", i)
			}
			// The same with the part each check looks at left out, so that a
			// check falls through to not_known, which is a marker too.
			bare := map[string]any{"not_known": "MARKER-NK", "game_state": "MARKER-GS", "as_of": "MARKER-AS"}

			for _, answer := range []map[string]any{marked, bare} {
				findings := s.LiveCheck(answer)
				if len(findings) == 0 {
					t.Fatalf("LiveCheck found nothing wrong with an answer of markers: %v", answer)
				}
				for _, f := range findings {
					for _, text := range []string{f.Check, f.Field, f.String()} {
						if strings.Contains(text, "MARKER") {
							t.Errorf("a finding carries a value of the answer: %q", text)
						}
					}
				}
			}
		})
	}
	if n == 0 {
		t.Fatal("no scenario has a LiveCheck")
	}
}
