package scenarios

import (
	"math"
	"slices"
	"strings"
)

// A LiveCheck runs on an answer given from the player's real journal folder,
// which is private: no value of it may reach a test's output. So a live check
// never returns a value, nor an error whose text could hold one. It returns
// findings, and a finding is two names this package's code chose: the check
// that failed and the field it looked at.

// Finding is one way a live answer is wrong: the name of the check that
// failed and the name of the field it looked at. It never holds a value of
// the answer.
type Finding struct {
	Check string
	Field string
}

// String writes the finding as a live test logs it.
func (f Finding) String() string { return f.Check + " on " + f.Field }

// liveRule reports what is wrong with one part of a live answer, or nil.
type liveRule func(result map[string]any) *Finding

// liveChecks returns a LiveCheck that runs every rule and returns the
// findings of those that fail, in order; nil when every rule passes.
func liveChecks(rules ...liveRule) func(map[string]any) []Finding {
	return func(result map[string]any) []Finding {
		var out []Finding
		for _, rule := range rules {
			if f := rule(result); f != nil {
				out = append(out, *f)
			}
		}
		return out
	}
}

// The names of the live checks, as a finding carries them.
const (
	checkIsAState         = "is_one_of_the_states"
	checkNotBelowZero     = "is_a_number_not_below_zero"
	checkGivenWithAsOf    = "is_given_with_as_of"
	checkKnownOrListed    = "is_known_or_listed_in_not_known"
	checkIsASource        = "is_login_or_status_file"
	checkNotKnownIsAList  = "is_a_list_of_parts"
	checkGivenWithCredits = "is_given_with_credits"
	checkRowHasText       = "every_row_has_it"
	checkRowIsWithin      = "is_within_its_range"
	checkRowLacks         = "is_absent_from_every_row"
	checkIsAnObject       = "is_an_object"
	checkAboveZero        = "is_a_number_above_zero"
	checkNotBelowRetract  = "is_not_below_draw_retracted_mw"
	checkStopsTotal       = "is_above_zero_unless_no_jump_is_left"
	checkRowCount         = "has_as_many_rows_as_asked_for"
	checkRowIs            = "is_the_value_asked_for_in_every_row"
	checkNotAboveCap      = "is_not_above_cap"
	checkCapLessCount     = "is_cap_minus_count"
	checkGivenWithCap     = "is_given_only_with_cap"
	checkCapacityLessUsed = "is_capacity_t_minus_used_t"
	checkIsACargoSource   = "is_cargo_file_or_journal"
	checkNotAboveUsed     = "is_not_above_used_t"
	checkGivenWithItems   = "is_given_with_items"
	checkIsAList          = "is_a_list_of_rows"
	checkNotAboveNeed     = "is_not_below_zero_nor_above_need"
	checkGivenWithTarget  = "is_given_with_target"
	checkRowIsOneOf       = "is_one_of_its_values_in_every_row"
	checkTotalCoversRows  = "is_not_below_the_number_of_rows"
	checkSumOfKinds       = "is_the_sum_of_its_kinds"
	checkPlacedOrMoving   = "is_given_unless_in_transit"
	checkNotAboveStored   = "is_not_above_stored_total"
	checkNotBlank         = "is_text_that_is_not_blank"
	checkWeekFromThursday = "is_a_week_from_a_thursday_at_0700_utc"
	checkOnlyWhenPledged  = "is_given_only_when_pledged"
	checkSaysHowFarBack   = "is_given_when_no_line_said_so"
	checkNotAboveNextRank = "is_not_below_zero_nor_above_next_rank_merits"
	checkGivenWithNext    = "is_given_only_with_next_rank_merits"
	checkInOrder          = "is_in_its_order"
	checkGivenWithValue   = "is_given_only_with_value"
	checkHighestFirst     = "is_highest_first"
	checkAtMostOne        = "is_true_of_at_most_one_row"
	checkIsABool          = "is_true_or_false"
	checkIsText           = "is_text"
	checkGivenTogether    = "is_given_with_the_other_answer_about_the_pledged_power"
	checkAgreesWithPowers = "agrees_with_the_powers_named"
	checkNotAboveSignals  = "is_not_above_signals_total"
	checkNoCarrierName    = "is_absent_from_every_carrier_row"
	checkNoSumBeside      = "is_absent_once_a_crime_line_gave_a_record_or_was_not_read"
)

// The names of the live checks of the rebuy cost, the ammunition and the
// notes beside a plan's totals, as a finding carries them.
const (
	checkWholeNotBelowZero  = "is_a_whole_number_not_below_zero"
	checkAtLeastOneRow      = "has_at_least_one_row"
	checkNoteWithZero       = "is_given_exactly_when_rebuy_cost_cr_is_0"
	checkNoteWithAmmunition = "is_given_exactly_when_a_row_has_ammunition"
	checkAbsentWithoutPlan  = "is_absent_when_no_plan_is_passed"
)

// The names of the live checks of what a plan's count rests on, as a finding
// carries them.
const (
	checkPlanEstimate     = "is_true_exactly_when_an_entry_is_an_estimate"
	checkNoteWithEstimate = "is_given_exactly_when_estimate_is_true"
	checkMarkedIsEstimate = "is_true_of_an_entry_with_a_grade_marked_rank_must_rise_first"
	checkDoFirstOrExtra   = "is_one_of_extra_rolls_and_do_first_given_exactly_when_a_grade_is_marked"
	checkExtraRolls       = "is_a_list_of_one_row_or_more_each_of_grade_1_to_4_and_rolls_1_to_3"
)

// The names of the live checks of a ship named by its id and of a stored
// ship's rebuy cost, as a finding carries them.
const (
	checkTrueWhenGiven      = "is_true_when_given"
	checkNoDrawInStorage    = "is_absent_for_a_ship_in_storage"
	checkListedInStorage    = "is_listed_in_not_known_for_a_ship_in_storage"
	checkGivenWithRebuy     = "is_given_exactly_with_rebuy_cost_cr"
	checkListedWhenRowLacks = "is_listed_in_not_known_exactly_when_a_row_lacks_it"
	checkNoteWithRowZero    = "is_given_exactly_when_a_row_has_rebuy_cost_cr_0"
)

// The names of the live checks of an answer of synthesis, as a finding
// carries them.
const (
	checkHasAnIngredient = "is_a_list_of_one_ingredient_or_more"
	checkNeededOnce      = "is_a_whole_number_of_1_or_more"
	checkGivenWithTimes  = "is_given_with_times_possible"
	checkTimesByTheRule  = "is_the_times_its_scarcest_ingredient_allows"
	checkMissingIsShort  = "is_needed_less_held_given_only_when_held_is_below_needed"
	checkNoteWithTimes   = "is_given_exactly_when_a_recipe_has_times_possible"
	checkTimesAtLeastOne = "is_1_or_more_in_every_row"
	checkSameKind        = "is_the_same_in_every_row"
)

// The names of the live checks of an answer of trade_log, as a finding
// carries them.
const (
	checkIsANumber               = "is_a_number"
	checkNoNotBoughtOnABuy       = "is_absent_from_every_purchase"
	checkNoProfitBesideNotBought = "is_absent_beside_not_bought"
	checkTradesAreBuysAndSales   = "is_buys_plus_sales"
	checkAtLeastOneSale          = "is_a_whole_number_of_1_or_more"
	checkCarriesAMark            = "carries_at_least_one_of_the_three_marks"
	checkIsAMarkedSale           = "is_a_sale_that_carries_a_mark"
)

// The fields those checks look at, as an answer names them.
const (
	shipInStorageField       = "ship_in_storage"
	storedDrawNotKnownPart   = "power.draw_mw"
	moduleFigureOfStoredShip = moduleRows + "[].power_mw"
	storedRebuyPart          = shipRows + "[].rebuy_cost_cr"
	storedRebuyAsOfField     = shipRows + "[].rebuy_as_of"
)

// drawFields are the properties of power that only a draw read from the
// power file gives.
var drawFields = []string{"draw_mw", "draw_retracted_mw", "draw_as_of", "draw_is_stale"}

// storageFlagIsTrue requires ship_in_storage, when given, to be true: it is
// present only for a ship in storage.
func storageFlagIsTrue(result map[string]any) *Finding {
	if raw, present := result[shipInStorageField]; present && raw != true {
		return &Finding{Check: checkTrueWhenGiven, Field: shipInStorageField}
	}
	return nil
}

// noDrawForAShipInStorage requires, of an answer of ship_loadout about a
// ship in storage, power to give no draw, no row of modules to give a
// power_mw, and not_known to list power.draw_mw: the game keeps one power
// file, written for the ship the player is aboard. An answer about the ship
// flown passes.
func noDrawForAShipInStorage(result map[string]any) *Finding {
	if result[shipInStorageField] != true {
		return nil
	}
	if power, ok := result["power"].(map[string]any); ok {
		for _, f := range drawFields {
			if _, given := power[f]; given {
				return &Finding{Check: checkNoDrawInStorage, Field: "power." + f}
			}
		}
	}
	rows, _ := liveRows(result, moduleRows)
	for _, row := range rows {
		if _, given := row["power_mw"]; given {
			return &Finding{Check: checkNoDrawInStorage, Field: moduleFigureOfStoredShip}
		}
	}
	listed, isList := notKnownParts(result)
	if !isList {
		return &Finding{Check: checkNotKnownIsAList, Field: "not_known"}
	}
	if !listed[storedDrawNotKnownPart] {
		return &Finding{Check: checkListedInStorage, Field: storedDrawNotKnownPart}
	}
	return nil
}

// shipKnownOrListed requires the ship an answer is of to be an object whose
// type is a text that is not empty, or else to be listed in not_known. It says
// nothing of a name or an ident: the Checks on the hand-built folders hold
// where an answer may give one.
var shipKnownOrListed = knownOrListed("ship", "ship", objectWithText("type"))

// storedRebuyIsSound requires, of every row of ships, its rebuy_cost_cr,
// when given, to be a whole number not below zero, and its rebuy_as_of, a
// text that is not empty, to be given exactly when rebuy_cost_cr is.
func storedRebuyIsSound(result map[string]any) *Finding {
	rows, _ := liveRows(result, shipRows)
	for _, row := range rows {
		raw, given := row["rebuy_cost_cr"]
		asOf, dated := row["rebuy_as_of"]
		if !given {
			if dated {
				return &Finding{Check: checkGivenWithRebuy, Field: storedRebuyAsOfField}
			}
			continue
		}
		if !wholeNumberNotBelowZero(raw) {
			return &Finding{Check: checkWholeNotBelowZero, Field: storedRebuyPart}
		}
		if !nonEmptyText(asOf) {
			return &Finding{Check: checkGivenWithRebuy, Field: storedRebuyAsOfField}
		}
	}
	return nil
}

// storedRebuyListedWhenARowLacksIt requires not_known to list
// ships[].rebuy_cost_cr when a row of ships lacks its rebuy cost, and only
// then.
func storedRebuyListedWhenARowLacksIt(result map[string]any) *Finding {
	rows, _ := liveRows(result, shipRows)
	lacking := false
	for _, row := range rows {
		if _, given := row["rebuy_cost_cr"]; !given {
			lacking = true
		}
	}
	listed, isList := notKnownParts(result)
	if !isList {
		if lacking {
			return &Finding{Check: checkNotKnownIsAList, Field: "not_known"}
		}
		return nil
	}
	if listed[storedRebuyPart] != lacking {
		return &Finding{Check: checkListedWhenRowLacks, Field: storedRebuyPart}
	}
	return nil
}

// aStoredRebuyIsZero reports whether a row of ships has a rebuy_cost_cr of
// the number 0.
func aStoredRebuyIsZero(result map[string]any) bool {
	rows, _ := liveRows(result, shipRows)
	for _, row := range rows {
		if n, ok := row["rebuy_cost_cr"].(float64); ok && n == 0 {
			return true
		}
	}
	return false
}

// gameStates are the values game_state can have.
var gameStates = []string{"closed", "starting", "open"}

// gameStateIsAState requires game_state to be one of the three states.
func gameStateIsAState(result map[string]any) *Finding {
	if v, ok := result["game_state"].(string); ok {
		for _, s := range gameStates {
			if v == s {
				return nil
			}
		}
	}
	return &Finding{Check: checkIsAState, Field: "game_state"}
}

// ageIsNotBelowZero requires age_seconds to be a number not below zero, and
// to be given whenever as_of is: both are absent only when no line was read.
func ageIsNotBelowZero(result map[string]any) *Finding {
	raw, ok := result["age_seconds"]
	if !ok {
		if _, asOf := result["as_of"]; asOf {
			return &Finding{Check: checkGivenWithAsOf, Field: "age_seconds"}
		}
		return nil
	}
	if !numberNotBelowZero(raw) {
		return &Finding{Check: checkNotBelowZero, Field: "age_seconds"}
	}
	return nil
}

// creditsSourceIsASource requires credits_source to be login or status_file
// whenever credits are given.
func creditsSourceIsASource(result map[string]any) *Finding {
	if _, ok := result["credits"]; !ok {
		return nil
	}
	raw, ok := result["credits_source"]
	if !ok {
		return &Finding{Check: checkGivenWithCredits, Field: "credits_source"}
	}
	if v, _ := raw.(string); v != "login" && v != "status_file" {
		return &Finding{Check: checkIsASource, Field: "credits_source"}
	}
	return nil
}

// knownOrListed requires field to be present and to pass ok, or else to be
// absent and its part to be listed in not_known.
func knownOrListed(field, part string, ok func(v any) bool) liveRule {
	return knownOrAnyListed(field, []string{part}, ok)
}

// knownOrAnyListed requires field to be present and to pass ok, or else to
// be absent and one of parts to be listed in not_known: a figure of the
// loadout is left out when the whole loadout is, or alone.
func knownOrAnyListed(field string, parts []string, ok func(v any) bool) liveRule {
	return func(result map[string]any) *Finding {
		if raw, present := result[field]; present {
			if ok(raw) {
				return nil
			}
			return &Finding{Check: checkKnownOrListed, Field: field}
		}
		listed, isList := notKnownParts(result)
		if !isList {
			return &Finding{Check: checkNotKnownIsAList, Field: "not_known"}
		}
		for _, part := range parts {
			if listed[part] {
				return nil
			}
		}
		return &Finding{Check: checkKnownOrListed, Field: field}
	}
}

// notKnownParts returns the parts not_known lists, and false when not_known
// is not a list of objects that each name a part.
func notKnownParts(result map[string]any) (map[string]bool, bool) {
	list, ok := result["not_known"].([]any)
	if !ok {
		return nil, false
	}
	parts := map[string]bool{}
	for _, v := range list {
		entry, ok := v.(map[string]any)
		if !ok {
			return nil, false
		}
		part, ok := entry["part"].(string)
		if !ok {
			return nil, false
		}
		parts[part] = true
	}
	return parts, true
}

// nonEmptyText reports whether v is a string that is not empty.
func nonEmptyText(v any) bool {
	s, ok := v.(string)
	return ok && s != ""
}

// numberNotBelowZero reports whether v is a number, as JSON decodes one, not
// below zero.
func numberNotBelowZero(v any) bool {
	n, ok := v.(float64)
	return ok && n >= 0
}

// objectWithText returns a test that v is an object whose field is a string
// that is not empty.
func objectWithText(field string) func(v any) bool {
	return func(v any) bool {
		obj, ok := v.(map[string]any)
		return ok && nonEmptyText(obj[field])
	}
}

// isList reports whether v is a list, as JSON decodes one.
func isList(v any) bool {
	_, ok := v.([]any)
	return ok
}

// isObject reports whether v is an object, as JSON decodes one.
func isObject(v any) bool {
	_, ok := v.(map[string]any)
	return ok
}

// isBool reports whether v is true or false.
func isBool(v any) bool {
	_, ok := v.(bool)
	return ok
}

// numberAboveZero reports whether v is a number above zero.
func numberAboveZero(v any) bool {
	n, ok := v.(float64)
	return ok && n > 0
}

// wholeNumberNotBelowZero reports whether v is a whole number, as JSON
// decodes one, not below zero: a figure the game writes as an integer.
func wholeNumberNotBelowZero(v any) bool {
	n, ok := v.(float64)
	return ok && n >= 0 && !math.IsInf(n, 0) && n == math.Trunc(n)
}

// givenNumberNotBelowZero requires the result's field to be a number not
// below zero, whatever else the answer holds: a total that is given whenever
// the answer is.
func givenNumberNotBelowZero(field string) liveRule {
	return func(result map[string]any) *Finding {
		if !numberNotBelowZero(result[field]) {
			return &Finding{Check: checkNotBelowZero, Field: field}
		}
		return nil
	}
}

// hasAtLeastOneRow requires the result to hold a list of objects under key
// with at least one row, and of no exact number.
func hasAtLeastOneRow(key string) liveRule {
	return func(result map[string]any) *Finding {
		if rows, ok := liveRows(result, key); !ok || len(rows) == 0 {
			return &Finding{Check: checkAtLeastOneRow, Field: key}
		}
		return nil
	}
}

// rowsWholeNotBelowZero requires each of fields, in every row of the list
// under key that has it, to be a whole number not below zero.
func rowsWholeNotBelowZero(key string, fields ...string) liveRule {
	return func(result map[string]any) *Finding {
		rows, _ := liveRows(result, key)
		for _, row := range rows {
			for _, f := range fields {
				if raw, present := row[f]; present && !wholeNumberNotBelowZero(raw) {
					return &Finding{Check: checkWholeNotBelowZero, Field: key + "[]." + f}
				}
			}
		}
		return nil
	}
}

// noteExactlyWhen requires the result's note to be a text that is not blank
// when given reports true of the result, and to be absent when it reports
// false: a note that says what is known of a figure is given exactly when
// the figure it speaks of is. Its finding is named check.
func noteExactlyWhen(note, check string, given func(result map[string]any) bool) liveRule {
	return func(result map[string]any) *Finding {
		raw, present := result[note]
		if given(result) {
			if s, ok := raw.(string); ok && strings.TrimSpace(s) != "" {
				return nil
			}
			return &Finding{Check: check, Field: note}
		}
		if present {
			return &Finding{Check: check, Field: note}
		}
		return nil
	}
}

// rebuyCostIsZero reports whether rebuy_cost_cr is the number 0.
func rebuyCostIsZero(result map[string]any) bool {
	n, ok := result["rebuy_cost_cr"].(float64)
	return ok && n == 0
}

// aRowHasAmmunition reports whether a row of modules has ammo_in_clip or
// ammo_in_hopper, whatever its value.
func aRowHasAmmunition(result map[string]any) bool {
	rows, _ := liveRows(result, moduleRows)
	for _, row := range rows {
		_, clip := row["ammo_in_clip"]
		_, hopper := row["ammo_in_hopper"]
		if clip || hopper {
			return true
		}
	}
	return false
}

// The fields of an entry of a plan that those checks look at, as a finding
// names them.
const (
	entryEstimateField   = planRows + "[].estimate"
	entryExtraRollsField = planRows + "[].extra_rolls"
	entryDoFirstField    = planRows + "[].do_first"
)

// estimatesAreSound requires an answer of engineering_plan to say of the plan
// and of each entry, in estimate, whether its count is an estimate, and to say
// it of the plan exactly when it says it of an entry. Without a list of
// entries, which another rule judges, the plan is not known and may say
// nothing.
func estimatesAreSound(result map[string]any) *Finding {
	entries, known := liveRows(result, planRows)
	anyEntry := false
	for _, entry := range entries {
		if !isBool(entry["estimate"]) {
			return &Finding{Check: checkIsABool, Field: entryEstimateField}
		}
		if entry["estimate"] == true {
			anyEntry = true
		}
	}
	raw, given := result["estimate"]
	if !given && !known {
		return nil
	}
	if !isBool(raw) {
		return &Finding{Check: checkIsABool, Field: "estimate"}
	}
	if raw != anyEntry {
		return &Finding{Check: checkPlanEstimate, Field: "estimate"}
	}
	return nil
}

// planIsAnEstimate reports whether the plan's estimate is true.
func planIsAnEstimate(result map[string]any) bool { return result["estimate"] == true }

// rankRiseNoteExactlyWhenEstimated requires an answer of engineering_plan to
// give rank_rise_note, a text that is not blank, exactly when the plan's
// estimate is true.
var rankRiseNoteExactlyWhenEstimated = noteExactlyWhen("rank_rise_note", checkNoteWithEstimate, planIsAnEstimate)

// aGradeIsMarked reports whether a grade of an entry of a plan has
// rank_must_rise_first true.
func aGradeIsMarked(entry map[string]any) bool {
	grades, _ := liveRows(entry, "grades")
	for _, grade := range grades {
		if grade["rank_must_rise_first"] == true {
			return true
		}
	}
	return false
}

// markedEntriesSayWhatToDoFirst requires every entry of a plan with a marked
// grade to be an estimate and to give exactly one of extra_rolls and
// do_first, and every other entry to give neither.
func markedEntriesSayWhatToDoFirst(result map[string]any) *Finding {
	entries, _ := liveRows(result, planRows)
	for _, entry := range entries {
		_, extra := entry["extra_rolls"]
		doFirst, first := entry["do_first"]
		if !aGradeIsMarked(entry) {
			if extra {
				return &Finding{Check: checkDoFirstOrExtra, Field: entryExtraRollsField}
			}
			if first {
				return &Finding{Check: checkDoFirstOrExtra, Field: entryDoFirstField}
			}
			continue
		}
		if entry["estimate"] != true {
			return &Finding{Check: checkMarkedIsEstimate, Field: entryEstimateField}
		}
		if extra == first {
			return &Finding{Check: checkDoFirstOrExtra, Field: entryExtraRollsField}
		}
		if extra && !extraRollsAreSound(entry) {
			return &Finding{Check: checkExtraRolls, Field: entryExtraRollsField}
		}
		if s, ok := doFirst.(string); first && (!ok || strings.TrimSpace(s) == "") {
			return &Finding{Check: checkNotBlank, Field: entryDoFirstField}
		}
	}
	return nil
}

// extraRollsAreSound reports whether the extra_rolls of an entry is a list of
// one row or more, each with a grade of 1 to 4, a rank that can still rise,
// and rolls of 1 to 3, which raise it by one.
func extraRollsAreSound(entry map[string]any) bool {
	within := func(v any, hi float64) bool {
		n, _ := v.(float64)
		return wholeNumberNotBelowZero(v) && n >= 1 && n <= hi
	}
	rows, ok := liveRows(entry, "extra_rolls")
	for _, row := range rows {
		if !within(row["grade"], 4) || !within(row["rolls"], 3) {
			return false
		}
	}
	return ok && len(rows) > 0
}

// absentWithoutAPlan requires the result to have no field of that name: a
// note about what is kept for a plan, of a call that passes none.
func absentWithoutAPlan(field string) liveRule {
	return func(result map[string]any) *Finding {
		if _, present := result[field]; present {
			return &Finding{Check: checkAbsentWithoutPlan, Field: field}
		}
		return nil
	}
}

// liveRows returns the rows of the list under key, and false when there is
// no such list of objects. A rule about rows passes when there is none: the
// rule that the list is known or listed says whether there must be.
func liveRows(result map[string]any, key string) ([]map[string]any, bool) {
	list, ok := result[key].([]any)
	if !ok {
		return nil, false
	}
	rows := make([]map[string]any, 0, len(list))
	for _, v := range list {
		row, ok := v.(map[string]any)
		if !ok {
			return nil, false
		}
		rows = append(rows, row)
	}
	return rows, true
}

// rowsHaveText requires every row of the list under key to be an object
// whose each of fields is a text that is not empty.
func rowsHaveText(key string, fields ...string) liveRule {
	return func(result map[string]any) *Finding {
		if _, present := result[key]; !present {
			return nil
		}
		rows, ok := liveRows(result, key)
		if !ok {
			return &Finding{Check: checkRowHasText, Field: key}
		}
		for _, row := range rows {
			for _, f := range fields {
				if !nonEmptyText(row[f]) {
					return &Finding{Check: checkRowHasText, Field: key + "[]." + f}
				}
			}
		}
		return nil
	}
}

// rowNumberWithin requires the field of every row of the list under key
// that has it to be a number from lo to hi.
func rowNumberWithin(key, field string, lo, hi float64) liveRule {
	return func(result map[string]any) *Finding {
		rows, _ := liveRows(result, key)
		for _, row := range rows {
			raw, present := row[field]
			if !present {
				continue
			}
			if n, ok := raw.(float64); !ok || n < lo || n > hi {
				return &Finding{Check: checkRowIsWithin, Field: key + "[]." + field}
			}
		}
		return nil
	}
}

// rowsLack requires no row of the list under key to have field.
func rowsLack(key, field string) liveRule {
	return func(result map[string]any) *Finding {
		rows, _ := liveRows(result, key)
		for _, row := range rows {
			if _, present := row[field]; present {
				return &Finding{Check: checkRowLacks, Field: key + "[]." + field}
			}
		}
		return nil
	}
}

// powerIsSound requires power to be an object, or else a part of it to be
// listed in not_known. In the object, capacity_mw is above zero, or listed
// in not_known; and draw_mw, when given with draw_retracted_mw, is not below
// it.
func powerIsSound(result map[string]any) *Finding {
	raw, present := result["power"]
	listed, isList := notKnownParts(result)
	if !present {
		if !isList {
			return &Finding{Check: checkNotKnownIsAList, Field: "not_known"}
		}
		if !listed["power.capacity_mw"] && !listed["power.draw_mw"] && !listed["power"] {
			return &Finding{Check: checkKnownOrListed, Field: "power"}
		}
		return nil
	}
	power, ok := raw.(map[string]any)
	if !ok {
		return &Finding{Check: checkIsAnObject, Field: "power"}
	}
	if c, given := power["capacity_mw"]; given {
		if !numberAboveZero(c) {
			return &Finding{Check: checkAboveZero, Field: "power.capacity_mw"}
		}
	} else if !isList {
		return &Finding{Check: checkNotKnownIsAList, Field: "not_known"}
	} else if !listed["power.capacity_mw"] {
		return &Finding{Check: checkKnownOrListed, Field: "power.capacity_mw"}
	}
	draw, drawGiven := power["draw_mw"]
	retracted, retractedGiven := power["draw_retracted_mw"]
	if drawGiven || retractedGiven {
		d, dOK := draw.(float64)
		r, rOK := retracted.(float64)
		if !dOK || !rOK || r < 0 || d < r {
			return &Finding{Check: checkNotBelowRetract, Field: "power.draw_mw"}
		}
	}
	return nil
}

// routeIsSound requires, of a route that is plotted, stops_total to be a
// number above zero unless no jump is left, and every stop to have a system
// and a star class.
func routeIsSound(result map[string]any) *Finding {
	if result["has_route"] != true {
		return nil
	}
	total, ok := result["stops_total"].(float64)
	if !ok || total < 0 || (total == 0 && result["jumps_left"] != 0.0) {
		return &Finding{Check: checkStopsTotal, Field: "stops_total"}
	}
	rows, ok := liveRows(result, stopRows)
	if !ok {
		return &Finding{Check: checkRowHasText, Field: stopRows}
	}
	for _, row := range rows {
		for _, f := range []string{"system", "star_class"} {
			if !nonEmptyText(row[f]) {
				return &Finding{Check: checkRowHasText, Field: stopRows + "[]." + f}
			}
		}
	}
	return nil
}

// playerSystemGivenWithARoute requires, of a route that is plotted,
// player_system to be a text that is not empty, or else to be listed in
// not_known: the system the jumps left are counted from.
func playerSystemGivenWithARoute(result map[string]any) *Finding {
	if result["has_route"] != true {
		return nil
	}
	return knownOrListed("player_system", "player_system", nonEmptyText)(result)
}

// rowCountUnlessListed requires the list under key to hold exactly n rows,
// unless part is listed in not_known: a question that names one material
// gets one row whenever the materials are known.
func rowCountUnlessListed(key, part string, n int) liveRule {
	count := rowCountIs(key, n)
	return func(result map[string]any) *Finding {
		if listed, isList := notKnownParts(result); isList && listed[part] {
			return nil
		}
		return count(result)
	}
}

// rowCountIs requires the list under key to hold exactly n rows: a question
// that names one engineer gets that engineer's row, whatever is known of the
// player's progress.
func rowCountIs(key string, n int) liveRule {
	return func(result map[string]any) *Finding {
		rows, ok := liveRows(result, key)
		if !ok || len(rows) != n {
			return &Finding{Check: checkRowCount, Field: key}
		}
		return nil
	}
}

// isAListOfRows requires the result to hold a list of objects under key, as
// an answer that is never left out does, empty or not.
func isAListOfRows(key string) liveRule {
	return func(result map[string]any) *Finding {
		if _, ok := liveRows(result, key); !ok {
			return &Finding{Check: checkIsAList, Field: key}
		}
		return nil
	}
}

// rowsGivenUnlessListed requires every row of the list under key to have
// field, unless part is listed in not_known: an engineer's status is given
// whenever the player's progress is known.
func rowsGivenUnlessListed(key, field, part string) liveRule {
	return func(result map[string]any) *Finding {
		rows, _ := liveRows(result, key)
		for _, row := range rows {
			if _, present := row[field]; present {
				continue
			}
			listed, isList := notKnownParts(result)
			if !isList {
				return &Finding{Check: checkNotKnownIsAList, Field: "not_known"}
			}
			if !listed[part] {
				return &Finding{Check: checkKnownOrListed, Field: key + "[]." + field}
			}
		}
		return nil
	}
}

// rowsFieldIs requires every row of the list under key to have field equal
// to want: a filter's rows each match it.
func rowsFieldIs(key, field string, want any) liveRule {
	return func(result map[string]any) *Finding {
		rows, _ := liveRows(result, key)
		for _, row := range rows {
			if row[field] != want {
				return &Finding{Check: checkRowIs, Field: key + "[]." + field}
			}
		}
		return nil
	}
}

// rowsFieldIsOneOf requires every row of the list under key to have field
// equal to one of wants: a mission's status is one of a closed list.
func rowsFieldIsOneOf(key, field string, wants ...any) liveRule {
	return func(result map[string]any) *Finding {
		rows, _ := liveRows(result, key)
		for _, row := range rows {
			if !slices.Contains(wants, row[field]) {
				return &Finding{Check: checkRowIsOneOf, Field: key + "[]." + field}
			}
		}
		return nil
	}
}

// totalCoversRows requires total to be a number not below the number of rows
// of the list under key: total counts the rows an answer leaves out too.
// Without part listed in not_known, total is given; with it, there are no
// rows to count.
func totalCoversRows(key, part string) liveRule {
	return func(result map[string]any) *Finding {
		rows, _ := liveRows(result, key)
		raw, present := result["total"]
		if !present {
			if listed, isList := notKnownParts(result); isList && listed[part] && len(rows) == 0 {
				return nil
			}
			return &Finding{Check: checkTotalCoversRows, Field: "total"}
		}
		if n, ok := raw.(float64); !ok || n < float64(len(rows)) {
			return &Finding{Check: checkTotalCoversRows, Field: "total"}
		}
		return nil
	}
}

// rowsPlacedOrInTransit requires every row of the list under key to have a
// system, a text that is not empty, or in_transit true: a stored ship or
// module is somewhere, or on its way.
func rowsPlacedOrInTransit(key string) liveRule {
	return func(result map[string]any) *Finding {
		rows, _ := liveRows(result, key)
		for _, row := range rows {
			if !nonEmptyText(row["system"]) && row["in_transit"] != true {
				return &Finding{Check: checkPlacedOrMoving, Field: key + "[].system"}
			}
		}
		return nil
	}
}

// totalNotAboveStoredTotal requires total and stored_total to be numbers,
// total not above stored_total: the modules the filters keep are among
// those stored. Both are absent only when part is listed in not_known.
func totalNotAboveStoredTotal(part string) liveRule {
	return totalNotAbove("stored_total", checkNotAboveStored, part)
}

// totalNotAbove requires total and the result's field all to be numbers,
// total not above all: the rows a filter keeps are among every row there is.
// Both are absent only when part is listed in not_known. Its finding is
// named check.
func totalNotAbove(all, check, part string) liveRule {
	return func(result map[string]any) *Finding {
		rawTotal, hasTotal := result["total"]
		rawAll, hasAll := result[all]
		if !hasTotal && !hasAll {
			if listed, isList := notKnownParts(result); isList && listed[part] {
				return nil
			}
			return &Finding{Check: check, Field: "total"}
		}
		total, ok1 := rawTotal.(float64)
		every, ok2 := rawAll.(float64)
		if !ok1 || !ok2 || total < 0 || total > every {
			return &Finding{Check: check, Field: "total"}
		}
		return nil
	}
}

// carrierSignalTypes are the game's two types of a carrier's signal, whose
// name is another player's. This package imports no project package, so it
// writes the words itself.
var carrierSignalTypes = []any{"FleetCarrier", "SquadronCarrier"}

// carrierRowsHaveNoName requires no row of current_system_signals of a
// carrier's type to have a name: the server never reads one.
func carrierRowsHaveNoName(result map[string]any) *Finding {
	rows, _ := liveRows(result, signalRows)
	for _, row := range rows {
		if _, named := row["name"]; named && slices.Contains(carrierSignalTypes, row["type"]) {
			return &Finding{Check: checkNoCarrierName, Field: signalRows + "[].name"}
		}
	}
	return nil
}

// shipNamesFields are the fields of a ship that hold its name and ident.
var shipNamesFields = []string{"name", "ident"}

// shipNamesNotBlank requires the name and the ident of the ship under key, an
// object, to be text that is not empty and not only spaces whenever the
// answer holds them: a ship with no name has no name, and a ship whose ident
// is not known has no ident. A ship that is absent passes: the rule that it
// is known or listed says whether it must be there.
func shipNamesNotBlank(key string) liveRule {
	return func(result map[string]any) *Finding {
		ship, _ := result[key].(map[string]any)
		return blankShipName(ship, key)
	}
}

// rowShipNamesNotBlank is shipNamesNotBlank for every row of the list under
// key.
func rowShipNamesNotBlank(key string) liveRule {
	return func(result map[string]any) *Finding {
		rows, _ := liveRows(result, key)
		for _, row := range rows {
			if f := blankShipName(row, key+"[]"); f != nil {
				return f
			}
		}
		return nil
	}
}

// blankShipName returns the finding of the first of a ship's name and ident
// that it holds and that is not text with a character that is not a space,
// named under at; nil when there is none.
func blankShipName(ship map[string]any, at string) *Finding {
	for _, field := range shipNamesFields {
		raw, present := ship[field]
		if !present {
			continue
		}
		if s, ok := raw.(string); !ok || strings.TrimSpace(s) == "" {
			return &Finding{Check: checkNotBlank, Field: at + "." + field}
		}
	}
	return nil
}

// isOneOf returns a test that v is one of wants: a reason of a closed list.
func isOneOf(wants ...any) func(v any) bool {
	return func(v any) bool { return slices.Contains(wants, v) }
}

// rowsAboveZero requires every row of the list under key to have field, a
// number above zero: an estimate of a faction's vouchers is listed only when
// it is.
func rowsAboveZero(key, field string) liveRule {
	return func(result map[string]any) *Finding {
		rows, _ := liveRows(result, key)
		for _, row := range rows {
			if !numberAboveZero(row[field]) {
				return &Finding{Check: checkAboveZero, Field: key + "[]." + field}
			}
		}
		return nil
	}
}

// voucherSumsAreSound requires, when estimated_total_cr is given, the sums
// of the two kinds to be given with it, and the total to be their sum.
// Without it, the rule that it is known or listed says whether it must be.
func voucherSumsAreSound(result map[string]any) *Finding {
	raw, present := result["estimated_total_cr"]
	if !present {
		return nil
	}
	total, ok := raw.(float64)
	bounties, okB := result["estimated_bounties_cr"].(float64)
	bonds, okC := result["estimated_combat_bonds_cr"].(float64)
	if !ok || !okB || !okC || total != bounties+bonds {
		return &Finding{Check: checkSumOfKinds, Field: "estimated_total_cr"}
	}
	return nil
}

// crimeSums are the three sums of an answer of fines_and_bounties, the last
// the other two added up. They are given or left out together.
var crimeSums = []string{"estimated_fines_cr", "estimated_bounties_on_player_cr", "estimated_owed_cr"}

// crimeSumsAreSound requires, when any of the three sums of
// fines_and_bounties is given, all three to be numbers, and the last to be
// the other two added up. Without them, the rule that they are known or
// listed says whether they must be.
func crimeSumsAreSound(result map[string]any) *Finding {
	given := 0
	for _, f := range crimeSums {
		if _, ok := result[f]; ok {
			given++
		}
	}
	if given == 0 {
		return nil
	}
	fines, okF := result[crimeSums[0]].(float64)
	bounties, okB := result[crimeSums[1]].(float64)
	owed, okO := result[crimeSums[2]].(float64)
	if !okF || !okB || !okO || owed != fines+bounties {
		return &Finding{Check: checkSumOfKinds, Field: crimeSums[2]}
	}
	return nil
}

// crimeSumsLeftOutAfterACrimeRecord requires the three sums of
// fines_and_bounties to be left out when a listed record is of a crime line,
// or crime_lines_not_read is given: the server gives no sum beside figures
// it cannot add up. A record of a payment line alone withholds nothing.
func crimeSumsLeftOutAfterACrimeRecord(result map[string]any) *Finding {
	_, withheld := result["crime_lines_not_read"]
	rows, _ := liveRows(result, crimeRecordRows)
	for _, row := range rows {
		if slices.Contains(crimeLinesOfACrime, row["line"]) {
			withheld = true
		}
	}
	if !withheld {
		return nil
	}
	for _, f := range crimeSums {
		if _, given := result[f]; given {
			return &Finding{Check: checkNoSumBeside, Field: f}
		}
	}
	return nil
}

// materialRowsAreSound requires, of every row of materials, its count to be
// a number not below zero; and, where its cap is given, the count not to be
// above the cap and room to be the cap minus the count. Without a cap there
// is no room.
func materialRowsAreSound(result map[string]any) *Finding {
	rows, _ := liveRows(result, materialRows)
	for _, row := range rows {
		count, ok := row["count"].(float64)
		if !ok || count < 0 {
			return &Finding{Check: checkNotBelowZero, Field: materialRows + "[].count"}
		}
		raw, capped := row["cap"]
		if !capped {
			if _, roomGiven := row["room"]; roomGiven {
				return &Finding{Check: checkGivenWithCap, Field: materialRows + "[].room"}
			}
			continue
		}
		limit, ok := raw.(float64)
		if !ok || count > limit {
			return &Finding{Check: checkNotAboveCap, Field: materialRows + "[].count"}
		}
		if room, ok := row["room"].(float64); !ok || room != limit-count {
			return &Finding{Check: checkCapLessCount, Field: materialRows + "[].room"}
		}
	}
	return nil
}

// cargoIsSound requires used_t, when given, to be a number not below zero;
// room_t, when given, to be capacity_t minus used_t; and cargo_source to be
// one of its two values whenever items are given.
func cargoIsSound(result map[string]any) *Finding {
	used, usedGiven := result["used_t"]
	if usedGiven && !numberNotBelowZero(used) {
		return &Finding{Check: checkNotBelowZero, Field: "used_t"}
	}
	if raw, ok := result["room_t"]; ok {
		room, roomOK := raw.(float64)
		capacity, capacityOK := result["capacity_t"].(float64)
		u, uOK := used.(float64)
		if !roomOK || !capacityOK || !uOK || room != capacity-u {
			return &Finding{Check: checkCapacityLessUsed, Field: "room_t"}
		}
	}
	if _, ok := result[cargoRows]; ok {
		if v, _ := result["cargo_source"].(string); v != "cargo_file" && v != "journal" {
			return &Finding{Check: checkIsACargoSource, Field: "cargo_source"}
		}
	}
	return nil
}

// stolenIsSound requires stolen_total to be given whenever items are, and,
// when given, to be a number not below zero and not above used_t.
func stolenIsSound(result map[string]any) *Finding {
	raw, given := result["stolen_total"]
	if !given {
		if _, items := result[cargoRows]; items {
			return &Finding{Check: checkGivenWithItems, Field: "stolen_total"}
		}
		return nil
	}
	stolen, ok := raw.(float64)
	if !ok || stolen < 0 {
		return &Finding{Check: checkNotBelowZero, Field: "stolen_total"}
	}
	if used, ok := result["used_t"].(float64); !ok || stolen > used {
		return &Finding{Check: checkNotAboveUsed, Field: "stolen_total"}
	}
	return nil
}

// powerplayGoodsAreSound requires every row of the cargo to have
// powerplay_good true or false, and powerplay_total to be given whenever
// items are and, when given, to be a number not below zero and not above
// used_t.
func powerplayGoodsAreSound(result map[string]any) *Finding {
	rows, _ := liveRows(result, cargoRows)
	for _, row := range rows {
		if _, ok := row["powerplay_good"].(bool); !ok {
			return &Finding{Check: checkIsABool, Field: cargoRows + "[].powerplay_good"}
		}
	}
	raw, given := result["powerplay_total"]
	if !given {
		if _, items := result[cargoRows]; items {
			return &Finding{Check: checkGivenWithItems, Field: "powerplay_total"}
		}
		return nil
	}
	total, ok := raw.(float64)
	if !ok || total < 0 {
		return &Finding{Check: checkNotBelowZero, Field: "powerplay_total"}
	}
	if used, ok := result["used_t"].(float64); !ok || total > used {
		return &Finding{Check: checkNotAboveUsed, Field: "powerplay_total"}
	}
	return nil
}

// planMaterialsAreSound requires, of every row of a plan's materials, its
// need to be a number not below zero, and its shortfall, where given, to be
// a number not below zero and not above the need. A shortfall is left out
// only when the holdings are listed in not_known.
func planMaterialsAreSound(result map[string]any) *Finding {
	rows, _ := liveRows(result, materialRows)
	for _, row := range rows {
		need, ok := row["need"].(float64)
		if !ok || need < 0 {
			return &Finding{Check: checkNotBelowZero, Field: materialRows + "[].need"}
		}
		raw, given := row["shortfall"]
		if !given {
			listed, isList := notKnownParts(result)
			if !isList {
				return &Finding{Check: checkNotKnownIsAList, Field: "not_known"}
			}
			if !listed["holdings"] {
				return &Finding{Check: checkKnownOrListed, Field: materialRows + "[].shortfall"}
			}
			continue
		}
		if short, ok := raw.(float64); !ok || short < 0 || short > need {
			return &Finding{Check: checkNotAboveNeed, Field: materialRows + "[].shortfall"}
		}
	}
	return nil
}

// tradeHasOptionsOrReason requires a trade's answer that gives its target to
// give options or no_trade_reason too: a trade worked out has one or the
// other.
func tradeHasOptionsOrReason(result map[string]any) *Finding {
	if _, ok := result["target"]; !ok {
		return nil
	}
	_, options := result[tradeRows]
	if options || nonEmptyText(result["no_trade_reason"]) {
		return nil
	}
	return &Finding{Check: checkGivenWithTarget, Field: tradeRows}
}

// tradeOptionsAreSound requires, of every option of a trade, pay_count and
// receive_count to be numbers above zero and left_after a number not below
// zero. A trade with no options passes.
func tradeOptionsAreSound(result map[string]any) *Finding {
	if _, present := result[tradeRows]; !present {
		return nil
	}
	rows, ok := liveRows(result, tradeRows)
	if !ok {
		return &Finding{Check: checkIsAList, Field: tradeRows}
	}
	for _, row := range rows {
		for _, f := range []string{"pay_count", "receive_count"} {
			if !numberAboveZero(row[f]) {
				return &Finding{Check: checkAboveZero, Field: tradeRows + "[]." + f}
			}
		}
		if !numberNotBelowZero(row["left_after"]) {
			return &Finding{Check: checkNotBelowZero, Field: tradeRows + "[].left_after"}
		}
	}
	return nil
}

// liveCycleIsAWeek requires an answer of powerplay_status to give its weekly
// cycle as the server's rule makes it: cycle_started a Thursday at 07:00:00
// UTC, and cycle_ends seven days after it. Every answer gives the cycle.
func liveCycleIsAWeek(result map[string]any) *Finding {
	if field, ok := cycleWeek(result); !ok {
		return &Finding{Check: checkWeekFromThursday, Field: field}
	}
	return nil
}

// pledgeFields are the properties of an answer of powerplay_status that only
// a pledged player's answer holds.
var pledgeFields = []string{
	"pledged_power", "rank", "merits", "pledged_since", "next_rank_merits", "merits_to_next_rank", "merits_this_cycle",
}

// pledgeIsSound requires, of an answer of powerplay_status that says the
// player is pledged, the Power, the rank and the merits to be given or listed
// in not_known, the merits of the cycle to be given with where they count
// from, and the merits of the next rank to be sound. Of one that says the
// player is not pledged, it requires none of the pledge's figures, and either
// the time of the line that said so or why the server read no further back.
// An answer that does not say is left to the rule that pledged is known or
// listed.
func pledgeIsSound(result map[string]any) *Finding {
	switch result["pledged"] {
	case true:
		for _, rule := range []liveRule{
			knownOrListed("pledged_power", "pledged_power", nonEmptyText),
			knownOrListed("rank", "rank", numberNotBelowZero),
			knownOrListed("merits", "merits", numberNotBelowZero),
			knownOrListed("merits_this_cycle", "merits_this_cycle", numberNotBelowZero),
			knownOrListed("cycle_merits_counted_from_reason", "merits_this_cycle", isOneOf(pledgeCountsFromReasons...)),
			nextRankIsSound,
		} {
			if f := rule(result); f != nil {
				return f
			}
		}
	case false:
		for _, field := range pledgeFields {
			if _, present := result[field]; present {
				return &Finding{Check: checkOnlyWhenPledged, Field: field}
			}
		}
		if raw, said := result["pledge_as_of"]; said {
			if !nonEmptyText(raw) {
				return &Finding{Check: checkKnownOrListed, Field: "pledge_as_of"}
			}
			return nil
		}
		if !isOneOf("oldest_journal", "look_back_limit")(result["no_powerplay_line_since_reason"]) {
			return &Finding{Check: checkSaysHowFarBack, Field: "no_powerplay_line_since_reason"}
		}
	}
	return nil
}

// nextRankIsSound requires next_rank_merits, when given, to be a number above
// zero, and merits_to_next_rank to be given only with it, as a number not
// below zero and not above it.
func nextRankIsSound(result map[string]any) *Finding {
	rawNext, nextGiven := result["next_rank_merits"]
	next, ok := rawNext.(float64)
	if nextGiven && (!ok || next <= 0) {
		return &Finding{Check: checkAboveZero, Field: "next_rank_merits"}
	}
	raw, given := result["merits_to_next_rank"]
	if !given {
		return nil
	}
	if !nextGiven {
		return &Finding{Check: checkGivenWithNext, Field: "merits_to_next_rank"}
	}
	if n, ok := raw.(float64); !ok || n < 0 || n > next {
		return &Finding{Check: checkNotAboveNextRank, Field: "merits_to_next_rank"}
	}
	return nil
}

// standings are the words a row of the reputation with the superpowers can
// give.
var standings = []any{"hostile", "unfriendly", "neutral", "cordial", "friendly", "allied"}

// reputationIsSound requires the reputation with the superpowers of an answer
// of commander_ranks to be a list: empty only when it is listed in not_known,
// and otherwise one row for each superpower, in order, each with a value from
// -100 to 100 and one of the six words, or with neither and the values
// listed in not_known.
func reputationIsSound(result map[string]any) *Finding {
	rows, ok := liveRows(result, reputationRows)
	if !ok {
		return &Finding{Check: checkIsAList, Field: reputationRows}
	}
	listed, isList := notKnownParts(result)
	if len(rows) == 0 {
		if !isList {
			return &Finding{Check: checkNotKnownIsAList, Field: "not_known"}
		}
		if !listed[reputationRows] {
			return &Finding{Check: checkKnownOrListed, Field: reputationRows}
		}
		return nil
	}
	if len(rows) != len(superpowers) {
		return &Finding{Check: checkRowCount, Field: reputationRows}
	}
	for i, row := range rows {
		if row["superpower"] != superpowers[i] {
			return &Finding{Check: checkInOrder, Field: reputationRows + "[].superpower"}
		}
		raw, given := row["value"]
		if !given {
			if _, worded := row["standing"]; worded {
				return &Finding{Check: checkGivenWithValue, Field: reputationRows + "[].standing"}
			}
			if !isList {
				return &Finding{Check: checkNotKnownIsAList, Field: "not_known"}
			}
			if !listed["reputation.value"] {
				return &Finding{Check: checkKnownOrListed, Field: reputationRows + "[].value"}
			}
			continue
		}
		if v, ok := raw.(float64); !ok || v < -100 || v > 100 {
			return &Finding{Check: checkRowIsWithin, Field: reputationRows + "[].value"}
		}
		if !slices.Contains(standings, row["standing"]) {
			return &Finding{Check: checkRowIsOneOf, Field: reputationRows + "[].standing"}
		}
	}
	return nil
}

// factionsAreSound requires every faction of an answer of
// current_system_politics to have a name that is text, an influence from 0 to
// 1 where given, highest first and those with none last, a reputation from
// -100 to 100 where given, whether it controls the system, true of one
// faction at most, and its three lists of states.
func factionsAreSound(result map[string]any) *Finding {
	rows, _ := liveRows(result, factionRows)
	controls, last, unweighed := 0, math.Inf(1), false
	for _, row := range rows {
		if _, ok := row["name"].(string); !ok {
			return &Finding{Check: checkIsText, Field: factionRows + "[].name"}
		}
		if raw, given := row["influence"]; given {
			v, ok := raw.(float64)
			if !ok || v < 0 || v > 1 {
				return &Finding{Check: checkRowIsWithin, Field: factionRows + "[].influence"}
			}
			if unweighed || v > last {
				return &Finding{Check: checkHighestFirst, Field: factionRows + "[].influence"}
			}
			last = v
		} else {
			unweighed = true
		}
		if raw, given := row["reputation"]; given {
			if v, ok := raw.(float64); !ok || v < -100 || v > 100 {
				return &Finding{Check: checkRowIsWithin, Field: factionRows + "[].reputation"}
			}
		}
		c, ok := row["controls_system"].(bool)
		if !ok {
			return &Finding{Check: checkIsABool, Field: factionRows + "[].controls_system"}
		}
		if c {
			controls++
		}
		for _, list := range []string{"active_states", "pending_states", "recovering_states"} {
			if !isList(row[list]) {
				return &Finding{Check: checkIsAList, Field: factionRows + "[]." + list}
			}
		}
	}
	if controls > 1 {
		return &Finding{Check: checkAtMostOne, Field: factionRows + "[].controls_system"}
	}
	return nil
}

// conflictsAreSound requires every conflict of an answer of
// current_system_politics to have its two sides, each an object with a name
// that is text, and days won, where given, a number not below zero.
func conflictsAreSound(result map[string]any) *Finding {
	rows, _ := liveRows(result, conflictRows)
	for _, row := range rows {
		for _, key := range []string{"faction_1", "faction_2"} {
			side, ok := row[key].(map[string]any)
			if !ok {
				return &Finding{Check: checkIsAnObject, Field: conflictRows + "[]." + key}
			}
			if _, ok := side["name"].(string); !ok {
				return &Finding{Check: checkIsText, Field: conflictRows + "[]." + key + ".name"}
			}
			if raw, given := side["days_won"]; given && !numberNotBelowZero(raw) {
				return &Finding{Check: checkNotBelowZero, Field: conflictRows + "[]." + key + ".days_won"}
			}
		}
	}
	return nil
}

// systemPowerplayIsSound requires the Powerplay of an answer of
// current_system_politics, when given, to be an object with its list of
// Powers and its list of conflict progress, each naming its Power; and the
// two answers about the pledged Power to be given together, with the
// pledged Power, and to agree with the controlling Power and the Powers.
// Absent, it is either absent from the game's line or listed in not_known,
// and no rule can tell which.
func systemPowerplayIsSound(result map[string]any) *Finding {
	raw, present := result["powerplay"]
	if !present {
		return nil
	}
	pp, ok := raw.(map[string]any)
	if !ok {
		return &Finding{Check: checkIsAnObject, Field: "powerplay"}
	}
	powersList, ok := pp["powers"].([]any)
	if !ok {
		return &Finding{Check: checkIsAList, Field: "powerplay.powers"}
	}
	rows, ok := liveRows(pp, "conflict_progress")
	if !ok {
		return &Finding{Check: checkIsAList, Field: "powerplay.conflict_progress"}
	}
	for _, row := range rows {
		if _, ok := row["power"].(string); !ok {
			return &Finding{Check: checkIsText, Field: "powerplay.conflict_progress[].power"}
		}
	}
	rawControlled, controlledGiven := pp["controlled_by_pledged_power"]
	rawPresent, presentGiven := pp["pledged_power_present"]
	if controlledGiven != presentGiven {
		return &Finding{Check: checkGivenTogether, Field: "powerplay.controlled_by_pledged_power"}
	}
	if !controlledGiven {
		return nil
	}
	pledged, ok := pp["pledged_power"].(string)
	if !ok {
		return &Finding{Check: checkGivenTogether, Field: "powerplay.pledged_power"}
	}
	controlled, ok1 := rawControlled.(bool)
	here, ok2 := rawPresent.(bool)
	if !ok1 || !ok2 {
		return &Finding{Check: checkIsABool, Field: "powerplay.controlled_by_pledged_power"}
	}
	if controlling, _ := pp["controlling_power"].(string); controlled != (controlling == pledged) {
		return &Finding{Check: checkAgreesWithPowers, Field: "powerplay.controlled_by_pledged_power"}
	}
	if here != slices.Contains(powersList, any(pledged)) {
		return &Finding{Check: checkAgreesWithPowers, Field: "powerplay.pledged_power_present"}
	}
	return nil
}

// givenText requires the result's field to be a text that is not blank,
// whatever else the answer holds: a note every answer carries.
func givenText(field string) liveRule {
	return func(result map[string]any) *Finding {
		if s, ok := result[field].(string); !ok || strings.TrimSpace(s) == "" {
			return &Finding{Check: checkNotBlank, Field: field}
		}
		return nil
	}
}

// synthesisRowsAreSound requires, of every recipe of an answer of synthesis,
// a list of one ingredient or more, each needed a whole number of 1 or more
// times. A recipe with times_possible has a held count of 0 or more for each
// ingredient, missing exactly where held is below needed, and that needed
// less held, and times_possible the smallest of held divided by needed,
// rounded down. A recipe without times_possible has it only when the
// holdings are listed in not_known.
func synthesisRowsAreSound(result map[string]any) *Finding {
	rows, _ := liveRows(result, recipeRows)
	for _, row := range rows {
		ingredients, ok := liveRows(row, "ingredients")
		if !ok || len(ingredients) == 0 {
			return &Finding{Check: checkHasAnIngredient, Field: recipeRows + "[].ingredients"}
		}
		for _, in := range ingredients {
			if n, ok := in["needed"].(float64); !ok || n < 1 || !wholeNumberNotBelowZero(n) {
				return &Finding{Check: checkNeededOnce, Field: recipeRows + "[].ingredients[].needed"}
			}
		}
		raw, given := row["times_possible"]
		if !given {
			listed, isList := notKnownParts(result)
			if !isList {
				return &Finding{Check: checkNotKnownIsAList, Field: "not_known"}
			}
			if !listed["holdings"] {
				return &Finding{Check: checkKnownOrListed, Field: recipeRows + "[].times_possible"}
			}
			continue
		}
		times := math.Inf(1)
		for _, in := range ingredients {
			needed := in["needed"].(float64)
			held, ok := in["held"].(float64)
			if !ok || !wholeNumberNotBelowZero(held) {
				return &Finding{Check: checkGivenWithTimes, Field: recipeRows + "[].ingredients[].held"}
			}
			missing, short := in["missing"]
			if held < needed {
				if m, ok := missing.(float64); !ok || m != needed-held {
					return &Finding{Check: checkMissingIsShort, Field: recipeRows + "[].ingredients[].missing"}
				}
			} else if short {
				return &Finding{Check: checkMissingIsShort, Field: recipeRows + "[].ingredients[].missing"}
			}
			times = math.Min(times, math.Floor(held/needed))
		}
		if n, ok := raw.(float64); !ok || n != times {
			return &Finding{Check: checkTimesByTheRule, Field: recipeRows + "[].times_possible"}
		}
	}
	return nil
}

// aRecipeHasTimes reports whether a recipe of an answer of synthesis has
// times_possible.
func aRecipeHasTimes(result map[string]any) bool {
	rows, _ := liveRows(result, recipeRows)
	for _, row := range rows {
		if _, ok := row["times_possible"]; ok {
			return true
		}
	}
	return false
}

// rowsTimesAtLeastOne requires every recipe of an answer of synthesis to
// have times_possible of 1 or more: the recipes kept that can be made.
func rowsTimesAtLeastOne(result map[string]any) *Finding {
	rows, _ := liveRows(result, recipeRows)
	for _, row := range rows {
		if n, ok := row["times_possible"].(float64); !ok || n < 1 {
			return &Finding{Check: checkTimesAtLeastOne, Field: recipeRows + "[].times_possible"}
		}
	}
	return nil
}

// rowsShareAKind requires every recipe of an answer of synthesis to be of
// one kind: the kind one name names.
func rowsShareAKind(result map[string]any) *Finding {
	rows, _ := liveRows(result, recipeRows)
	for _, row := range rows {
		kind, ok := row["kind"].(string)
		if first, _ := rows[0]["kind"].(string); !ok || kind != first {
			return &Finding{Check: checkSameKind, Field: recipeRows + "[].kind"}
		}
	}
	return nil
}

// rowsAreNumbers requires each of fields, in every row of the list under
// key, to be a number, as JSON decodes one, of any sign: a figure the game
// writes.
func rowsAreNumbers(key string, fields ...string) liveRule {
	return func(result map[string]any) *Finding {
		rows, _ := liveRows(result, key)
		for _, row := range rows {
			for _, f := range fields {
				if _, ok := row[f].(float64); !ok {
					return &Finding{Check: checkIsANumber, Field: key + "[]." + f}
				}
			}
		}
		return nil
	}
}

// tradeRowsAreSound requires no trade of trade_log that is a purchase to be
// marked not_bought, and no trade marked not_bought to have a profit_cr: a
// sale of goods the player did not buy is counted apart, never as profit.
func tradeRowsAreSound(result map[string]any) *Finding {
	rows, _ := liveRows(result, marketTradeRows)
	for _, row := range rows {
		_, notBought := row["not_bought"]
		if !notBought {
			continue
		}
		if row["kind"] == "buy" {
			return &Finding{Check: checkNoNotBoughtOnABuy, Field: marketTradeRows + "[].not_bought"}
		}
		if _, profit := row["profit_cr"]; profit {
			return &Finding{Check: checkNoProfitBesideNotBought, Field: marketTradeRows + "[].profit_cr"}
		}
	}
	return nil
}

// tradeTotalsAreSound requires the totals of trade_log, when given, to be an
// object whose trades, buys and sales are numbers, trades being buys plus
// sales. Absent, they are not looked at: they are left out when the trades
// are not known.
func tradeTotalsAreSound(result map[string]any) *Finding {
	raw, present := result["totals"]
	if !present {
		return nil
	}
	totals, ok := raw.(map[string]any)
	if !ok {
		return &Finding{Check: checkIsAnObject, Field: "totals"}
	}
	trades, okT := totals["trades"].(float64)
	buys, okB := totals["buys"].(float64)
	sales, okS := totals["sales"].(float64)
	if !okT || !okB || !okS || trades != buys+sales {
		return &Finding{Check: checkTradesAreBuysAndSales, Field: "totals.trades"}
	}
	return nil
}

// smugglingPricesAreSound requires every row of latest_smuggling_prices of
// trade_log to have a price that is a number, a count of sales of 1 or more,
// and at least one of the three marks true: each row is made of the sales
// that carry a mark.
func smugglingPricesAreSound(result map[string]any) *Finding {
	rows, _ := liveRows(result, smugglingPriceRows)
	for _, row := range rows {
		if _, ok := row["price_cr"].(float64); !ok {
			return &Finding{Check: checkIsANumber, Field: smugglingPriceRows + "[].price_cr"}
		}
		if n, ok := row["sales"].(float64); !ok || n < 1 || n != math.Trunc(n) {
			return &Finding{Check: checkAtLeastOneSale, Field: smugglingPriceRows + "[].sales"}
		}
		if !carriesAMark(row) {
			return &Finding{Check: checkCarriesAMark, Field: smugglingPriceRows + "[]"}
		}
	}
	return nil
}

// tradesAreMarkedSales requires every trade of trade_log to be a sale that
// carries at least one of the three marks: what a filter by any mark keeps.
func tradesAreMarkedSales(result map[string]any) *Finding {
	rows, _ := liveRows(result, marketTradeRows)
	for _, row := range rows {
		if row["kind"] != "sell" || !carriesAMark(row) {
			return &Finding{Check: checkIsAMarkedSale, Field: marketTradeRows + "[]"}
		}
	}
	return nil
}

// carriesAMark reports whether at least one of the three marks of a sale is
// true in row.
func carriesAMark(row map[string]any) bool {
	for _, mark := range tradeMarks {
		if row[mark] == true {
			return true
		}
	}
	return false
}

// The names of the live checks of an answer of current_market, as a finding
// carries them.
const (
	checkStockOrDemand = "has_a_stock_or_a_demand_above_zero_in_every_row"
	checkAtMostRows    = "has_at_most_the_rows_asked_for"
)

// marketRowsAreTraded requires every row of current_market's commodities to
// have a stock or a demand that is a number above zero: the tool shows only
// the commodities the station trades.
func marketRowsAreTraded(result map[string]any) *Finding {
	rows, _ := liveRows(result, commodityRows)
	for _, row := range rows {
		if !numberAboveZero(row["stock"]) && !numberAboveZero(row["demand"]) {
			return &Finding{Check: checkStockOrDemand, Field: commodityRows + "[]"}
		}
	}
	return nil
}

// notBelowZeroWhenGiven requires the result's field, when given, to be a
// number not below zero: a count an answer gives only when it knows it.
func notBelowZeroWhenGiven(field string) liveRule {
	return func(result map[string]any) *Finding {
		if raw, present := result[field]; present && !numberNotBelowZero(raw) {
			return &Finding{Check: checkNotBelowZero, Field: field}
		}
		return nil
	}
}

// rowsAtMost requires the list under key, when it is a list of objects, to
// hold at most n rows: a page asked with a limit of n.
func rowsAtMost(key string, n int) liveRule {
	return func(result map[string]any) *Finding {
		if rows, ok := liveRows(result, key); ok && len(rows) > n {
			return &Finding{Check: checkAtMostRows, Field: key}
		}
		return nil
	}
}

// The names of the live checks of an answer of exobiology_log, as a finding
// carries them.
const (
	checkBodyOrBodyID    = "is_a_body_name_or_else_a_body_id"
	checkListOfTexts     = "is_a_list_of_texts"
	checkOnlyIfAnalysed  = "is_given_only_on_an_analysed_species"
	checkWholeAboveZero  = "is_a_whole_number_above_zero"
	checkNotAboveSpecies = "is_not_above_species"
	checkAnalysedNotSold = "is_an_analysed_species_not_sold"
	checkAtMostNames     = "has_at_most_the_names_asked_for"
	checkIsATime         = "is_a_time_in_utc"
)

// exobiologyLeftOutFields are the counts of a record of exobiology_log of
// what each of its three lists leaves out; exobiologyValueFields the figures
// of a species, in credits; and exobiologyUnsoldFields the figures of
// unsold.
var (
	exobiologyLeftOutFields = []string{"genera_left_out", "genera_not_analysed_left_out", "species_left_out"}
	exobiologyValueFields   = []string{"base_value_cr", "sale_value_cr", "sale_bonus_cr"}
	exobiologyUnsoldFields  = []string{"species", "base_value_cr", "values_not_known", "values_unsure"}
)

// exobiologyRecordsAreSound requires every record of exobiology_log to be
// sound: a system that is a text when given; a body that is a text, or else
// a body_id that is a whole number not below 0; mapped true or false; genera
// a list of texts, and genera_not_analysed one when given; each count left
// out a whole number above 0 when given; and species a list of species, each
// sound by exobiologySpeciesIsSound.
func exobiologyRecordsAreSound(result map[string]any) *Finding {
	records, _ := liveRows(result, bodyRecordRows)
	for _, r := range records {
		if f := exobiologyRecordIsSound(r); f != nil {
			return f
		}
	}
	return nil
}

// exobiologyRecordIsSound is exobiologyRecordsAreSound of one record.
func exobiologyRecordIsSound(r map[string]any) *Finding {
	const at = bodyRecordRows + "[]."
	if v, given := r["system"]; given && !nonEmptyText(v) {
		return &Finding{Check: checkIsText, Field: at + "system"}
	}
	if v, given := r["body"]; given {
		if !nonEmptyText(v) {
			return &Finding{Check: checkBodyOrBodyID, Field: at + "body"}
		}
	} else if !wholeNumberNotBelowZero(r["body_id"]) {
		return &Finding{Check: checkBodyOrBodyID, Field: at + "body_id"}
	}
	if !isBool(r["mapped"]) {
		return &Finding{Check: checkIsABool, Field: at + "mapped"}
	}
	if !isListOfTexts(r["genera"]) {
		return &Finding{Check: checkListOfTexts, Field: at + "genera"}
	}
	if v, given := r["genera_not_analysed"]; given && !isListOfTexts(v) {
		return &Finding{Check: checkListOfTexts, Field: at + "genera_not_analysed"}
	}
	for _, f := range exobiologyLeftOutFields {
		if v, given := r[f]; given && !(wholeNumberNotBelowZero(v) && numberAboveZero(v)) {
			return &Finding{Check: checkWholeAboveZero, Field: at + f}
		}
	}
	species, ok := liveRows(r, "species")
	if !ok {
		return &Finding{Check: checkIsAList, Field: at + "species"}
	}
	for _, s := range species {
		if f := exobiologySpeciesIsSound(s); f != nil {
			return f
		}
	}
	return nil
}

// exobiologySpeciesIsSound requires a species of a record of exobiology_log
// to have a species that is a text; a genus that is a text when given; a
// progress of the five words; each of its values in credits a whole number
// not below 0 when given; a value_unsure that is a text when given; and a
// sold that is true or false when given, and given only on an analysed
// species.
func exobiologySpeciesIsSound(s map[string]any) *Finding {
	const at = bodyRecordRows + "[].species[]."
	if !nonEmptyText(s["species"]) {
		return &Finding{Check: checkRowHasText, Field: at + "species"}
	}
	if v, given := s["genus"]; given && !nonEmptyText(v) {
		return &Finding{Check: checkIsText, Field: at + "genus"}
	}
	if p, ok := s["progress"].(string); !ok || !slices.Contains(exobiologyProgress, any(p)) {
		return &Finding{Check: checkRowIsOneOf, Field: at + "progress"}
	}
	for _, f := range exobiologyValueFields {
		if v, given := s[f]; given && !wholeNumberNotBelowZero(v) {
			return &Finding{Check: checkWholeNotBelowZero, Field: at + f}
		}
	}
	if v, given := s["value_unsure"]; given && !nonEmptyText(v) {
		return &Finding{Check: checkIsText, Field: at + "value_unsure"}
	}
	if v, given := s["sold"]; given {
		if !isBool(v) {
			return &Finding{Check: checkIsABool, Field: at + "sold"}
		}
		if s["progress"] != "analysed" {
			return &Finding{Check: checkOnlyIfAnalysed, Field: at + "sold"}
		}
	}
	return nil
}

// isListOfTexts reports whether v is a list of texts that are not empty, as
// JSON decodes one: a list of genera or of names.
func isListOfTexts(v any) bool {
	list, ok := v.([]any)
	if !ok {
		return false
	}
	for _, e := range list {
		if !nonEmptyText(e) {
			return false
		}
	}
	return true
}

// exobiologyUnsoldIsSound requires unsold of exobiology_log to be an object
// whose four figures are whole numbers not below 0, values_not_known and
// values_unsure each not above species, or else to be absent with the log
// listed in not_known.
func exobiologyUnsoldIsSound(result map[string]any) *Finding {
	raw, present := result["unsold"]
	if !present {
		listed, isList := notKnownParts(result)
		if !isList {
			return &Finding{Check: checkNotKnownIsAList, Field: "not_known"}
		}
		if !listed[bodyRecordsPart] {
			return &Finding{Check: checkKnownOrListed, Field: "unsold"}
		}
		return nil
	}
	unsold, ok := raw.(map[string]any)
	if !ok {
		return &Finding{Check: checkIsAnObject, Field: "unsold"}
	}
	for _, f := range exobiologyUnsoldFields {
		if !wholeNumberNotBelowZero(unsold[f]) {
			return &Finding{Check: checkWholeNotBelowZero, Field: "unsold." + f}
		}
	}
	for _, f := range []string{"values_not_known", "values_unsure"} {
		if unsold[f].(float64) > unsold["species"].(float64) {
			return &Finding{Check: checkNotAboveSpecies, Field: "unsold." + f}
		}
	}
	return nil
}

// unmatchedSalesAreSound requires unmatched_sales of exobiology_log, when
// given, to be an object whose items is a whole number above 0, and whose
// value_cr and bonus_cr are whole numbers not below 0: it is given only when
// a sale item was matched to no analysis.
func unmatchedSalesAreSound(result map[string]any) *Finding {
	raw, present := result["unmatched_sales"]
	if !present {
		return nil
	}
	sales, ok := raw.(map[string]any)
	if !ok {
		return &Finding{Check: checkIsAnObject, Field: "unmatched_sales"}
	}
	if v := sales["items"]; !(wholeNumberNotBelowZero(v) && numberAboveZero(v)) {
		return &Finding{Check: checkWholeAboveZero, Field: "unmatched_sales.items"}
	}
	for _, f := range []string{"value_cr", "bonus_cr"} {
		if !wholeNumberNotBelowZero(sales[f]) {
			return &Finding{Check: checkWholeNotBelowZero, Field: "unmatched_sales." + f}
		}
	}
	return nil
}

// removedByDeathsAreSound requires removed_by_deaths of exobiology_log, when
// given, to be an object whose species is a whole number above 0, whose
// base_value_cr is a whole number not below 0, whose values_not_known and
// values_unsure, when given, are each a whole number above 0 and not above
// species, and whose last_death_at is a time in UTC: it is given only when a
// death took out an analysed species.
func removedByDeathsAreSound(result map[string]any) *Finding {
	const at = "removed_by_deaths"
	raw, present := result[at]
	if !present {
		return nil
	}
	removed, ok := raw.(map[string]any)
	if !ok {
		return &Finding{Check: checkIsAnObject, Field: at}
	}
	species := removed["species"]
	if !wholeNumberNotBelowZero(species) || !numberAboveZero(species) {
		return &Finding{Check: checkWholeAboveZero, Field: at + ".species"}
	}
	if !wholeNumberNotBelowZero(removed["base_value_cr"]) {
		return &Finding{Check: checkWholeNotBelowZero, Field: at + ".base_value_cr"}
	}
	for _, f := range []string{"values_not_known", "values_unsure"} {
		if bad := wholeAboveZeroWhenGiven(f)(removed); bad != nil {
			return &Finding{Check: bad.Check, Field: at + "." + f}
		}
		if n, given := removed[f].(float64); given && n > species.(float64) {
			return &Finding{Check: checkNotAboveSpecies, Field: at + "." + f}
		}
	}
	if _, ok := utcTime(removed["last_death_at"]); !ok {
		return &Finding{Check: checkIsATime, Field: at + ".last_death_at"}
	}
	return nil
}

// textWhenGiven requires the result's field, when given, to be a text that is
// not empty.
func textWhenGiven(field string) liveRule {
	return func(result map[string]any) *Finding {
		if v, given := result[field]; given && !nonEmptyText(v) {
			return &Finding{Check: checkIsText, Field: field}
		}
		return nil
	}
}

// textsWhenGiven requires the result's field, when given, to be a list of
// texts: the names asked that matched nothing, or the names to choose from.
func textsWhenGiven(field string) liveRule {
	return func(result map[string]any) *Finding {
		if v, given := result[field]; given && !isListOfTexts(v) {
			return &Finding{Check: checkListOfTexts, Field: field}
		}
		return nil
	}
}

// namesGivenWithAtMost returns a rule that requires the result's field to be
// given, a list of at most n names, unless part is listed in not_known: a
// question that names n things gets back each name that matched nothing, and
// none that matched.
func namesGivenWithAtMost(field, part string, n int) liveRule {
	return func(result map[string]any) *Finding {
		raw, present := result[field]
		if !present {
			listed, isList := notKnownParts(result)
			if !isList {
				return &Finding{Check: checkNotKnownIsAList, Field: "not_known"}
			}
			if !listed[part] {
				return &Finding{Check: checkKnownOrListed, Field: field}
			}
			return nil
		}
		if names, ok := raw.([]any); ok && len(names) > n {
			return &Finding{Check: checkAtMostNames, Field: field}
		}
		return nil
	}
}

// exobiologySpeciesAnalysedNotSold requires every species of every record
// of exobiology_log to be analysed and not sold: what unsold_only keeps.
func exobiologySpeciesAnalysedNotSold(result map[string]any) *Finding {
	records, _ := liveRows(result, bodyRecordRows)
	for _, r := range records {
		species, _ := liveRows(r, "species")
		for _, s := range species {
			if s["progress"] != "analysed" || s["sold"] != false {
				return &Finding{Check: checkAnalysedNotSold, Field: bodyRecordRows + "[].species[]"}
			}
		}
	}
	return nil
}

// The names of the live checks of an answer of career_statistics and of one
// of faction_reputation, as a finding carries them.
const (
	checkObjectOfNumbers = "is_an_object_of_numbers_in_every_row"
	checkNoRowAtZero     = "is_not_0_in_any_row"
)

// wholeAboveZeroWhenGiven requires the result's field, when given, to be a
// whole number above 0: a count an answer gives only when there is something
// to count.
func wholeAboveZeroWhenGiven(field string) liveRule {
	return func(result map[string]any) *Finding {
		if v, given := result[field]; given && !(wholeNumberNotBelowZero(v) && numberAboveZero(v)) {
			return &Finding{Check: checkWholeAboveZero, Field: field}
		}
		return nil
	}
}

// statisticsAreSound requires every section of career_statistics to have a
// name that is a text; figures that is an object, empty or not, whose every
// value is a number; and a count of values not shown that is a whole number
// above 0 when given. A finding names no figure: its name is the game's own
// and no field of the answer's.
func statisticsAreSound(result map[string]any) *Finding {
	const at = statisticsRows + "[]."
	sections, _ := liveRows(result, statisticsRows)
	for _, s := range sections {
		if !nonEmptyText(s["section"]) {
			return &Finding{Check: checkRowHasText, Field: at + "section"}
		}
		figures, ok := s["figures"].(map[string]any)
		if !ok {
			return &Finding{Check: checkObjectOfNumbers, Field: at + "figures"}
		}
		for _, v := range figures {
			if _, ok := v.(float64); !ok {
				return &Finding{Check: checkObjectOfNumbers, Field: at + "figures"}
			}
		}
		if v, given := s["not_shown"]; given && !(wholeNumberNotBelowZero(v) && numberAboveZero(v)) {
			return &Finding{Check: checkWholeAboveZero, Field: at + "not_shown"}
		}
	}
	return nil
}

// reputationsAreRanked requires the figures of a list of faction_reputation
// asked with no name to come highest first and none of them to be 0. A
// figure that is no number is another rule's.
func reputationsAreRanked(result map[string]any) *Finding {
	const at = factionRecordRows + "[].reputation"
	rows, _ := liveRows(result, factionRecordRows)
	last := math.Inf(1)
	for _, r := range rows {
		v, ok := r["reputation"].(float64)
		switch {
		case !ok:
			return nil
		case v == 0:
			return &Finding{Check: checkNoRowAtZero, Field: at}
		case v > last:
			return &Finding{Check: checkHighestFirst, Field: at}
		}
		last = v
	}
	return nil
}
