package statetools

// This file holds how stored_modules and materials filter what they list: each
// filter judges an item once, and what is listed and what is counted as left
// out because it is not known both come from that judgement, so the two cannot
// disagree.

// verdict is what one filter says of one item.
type verdict int

// The three things a filter can say of an item. An item is kept when every
// filter keeps it. A value the server does not know is no reason to say that
// the item is not what was asked for, so such an item is left out and counted,
// unless another filter rules it out on a value the server knows.
const (
	filterKeeps verdict = iota
	filterRulesOut
	filterCannotTell
)

// judgedBy is the verdict of several filters together on one item: ruled out
// when any rules it out, else not to be told when any cannot tell, else kept.
// With no filter an item is kept.
func judgedBy(verdicts ...verdict) verdict {
	all := filterKeeps
	for _, v := range verdicts {
		switch v {
		case filterRulesOut:
			return filterRulesOut
		case filterCannotTell:
			all = filterCannotTell
		}
	}
	return all
}

// matches is the verdict of a filter that asks for one value: whether the item
// has it, when known says that the server knows the item's value.
func matches(known, has bool) verdict {
	switch {
	case !known:
		return filterCannotTell
	case has:
		return filterKeeps
	}
	return filterRulesOut
}

// sift judges each of items, by its index, once: it returns those kept, in
// their order, and how many were left out only because the server does not know
// what a filter asks about.
func sift[T any](items []T, judge func(i int) verdict) (kept []T, notKnownLeftOut int) {
	for i, item := range items {
		switch judge(i) {
		case filterKeeps:
			kept = append(kept, item)
		case filterCannotTell:
			notKnownLeftOut++
		}
	}
	return kept, notKnownLeftOut
}
