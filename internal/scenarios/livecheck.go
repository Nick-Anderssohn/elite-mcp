package scenarios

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
)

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
