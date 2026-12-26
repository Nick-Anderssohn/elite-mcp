package statetools

// The one paging rule of the state tools: plotted_route, stored_ships,
// stored_modules, current_system_signals, trade_log, current_market,
// exobiology_log and faction_reputation each show their rows a page at a time
// through it.

// pageOf returns the page of rows the arguments ask for, limit rows at a
// time from page 0, and the page to ask for next: nil when no row follows.
// A page past the last, or below 0, is empty; the comparison comes first, so
// a page number however large is never multiplied. Every paged state tool
// pages through it.
func pageOf[T any](rows []T, limit, page int) (shown []T, next *int) {
	if limit <= 0 || page < 0 || len(rows) == 0 || page > (len(rows)-1)/limit {
		return nil, nil
	}
	start := page * limit
	end := min(start+limit, len(rows))
	if end < len(rows) {
		next = ptr(page + 1)
	}
	return rows[start:end], next
}
