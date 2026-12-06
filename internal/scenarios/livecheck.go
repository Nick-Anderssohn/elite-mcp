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
		if !listed[part] {
			return &Finding{Check: checkKnownOrListed, Field: field}
		}
		return nil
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
