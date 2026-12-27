package searchtools

import (
	"fmt"
	"maps"
	"math"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// This file holds what every search tool shares, whatever kind of thing it
// searches for: the reference system and the distance limit, the paging
// arguments, and the computing and wording of the page envelope of an
// answer. The station tools add their own shared parts in shared.go.

// originArgs are the arguments that place a search: the system distances are
// measured from, how far from it to look, and whether to look only inside it.
type originArgs struct {
	ReferenceSystem     string  `json:"reference_system,omitempty" jsonschema:"The star system to measure distance from, by its exact name, for example Sol. Left out, the search starts from the system the player is in, where the game's journal last placed them, and that system's name is sent to Spansh."`
	MaxDistanceLY       float64 `json:"max_distance_ly,omitempty" jsonschema:"Greatest distance from the reference system, in light years. No limit when absent."`
	ReferenceSystemOnly bool    `json:"reference_system_only,omitempty" jsonschema:"Only results inside the reference system itself. Every row then has distance_ly 0."`
}

// referenceSystemOnlySentence is what every search tool's description says
// about reference_system_only. It is written once, here, beside the argument
// it describes, so that the six descriptions cannot drift apart.
const referenceSystemOnlySentence = "reference_system_only, when true, keeps the search inside the reference system itself, so every row has distance_ly 0. "

// playerSystemSentSentence says what leaving the starting system out sends
// to the source. Every description of a tool that starts from a system holds
// it.
const playerSystemSentSentence = "The name of the player's current system is then sent to " + sourceName + ", as a named system's is. "

// referenceSystemSentence is what every search tool's description says about
// where a search starts: reference_system may be left out, for the system the
// player is in, and the answer then says so and how old that position is. A
// later page names the system the answer gave, since the player may have
// moved between two calls and the system is read again on each one. It is
// written once, here, so that the seven descriptions cannot drift apart.
const referenceSystemSentence = "reference_system may be left out: the search then starts from the system the player is in, " +
	"read from the game's journal files on this PC, and the answer says so in reference_is_player_location, " +
	"with player_location_seen_at and player_location_age_seconds saying how old that position is. " +
	playerSystemSentSentence +
	"To ask for another page of such a search, name in reference_system the system the answer gives, " +
	"so that every page starts from the same system even when the player has moved. "

// fromSystemSentence is system_distance's counterpart of
// referenceSystemSentence: from_system may be left out.
const fromSystemSentence = "from_system may be left out: the distance is then measured from the system the player is in, " +
	"read from the game's journal files on this PC, and the answer says so in from_is_player_location, " +
	"with player_location_seen_at and player_location_age_seconds saying how old that position is. " +
	playerSystemSentSentence

// originArgFields maps each query field originArgs sets, by its Go name, to
// the property that sets it, for error wording.
var originArgFields = map[string]string{
	"ReferenceSystem":     "reference_system",
	"MaxDistanceLY":       "max_distance_ly",
	"ReferenceSystemOnly": "reference_system_only",
}

// originArgProps returns the schema refinements of originArgs. The default
// of reference_system_only comes from package search: it is the one a zero
// query has, as every query type's is.
func originArgProps() map[string]toolkit.Prop {
	return map[string]toolkit.Prop{
		"max_distance_ly":       {ExclusiveMin: &floorAboveZero},
		"reference_system_only": {Default: search.StationQuery{}.ReferenceSystemOnly},
	}
}

// widen returns what to change in where the search looks to widen a search
// that found nothing. A search kept inside the reference system is widened
// by letting it out; a distance limit then changes nothing, so it is not
// suggested.
func (a originArgs) widen() []string {
	if a.ReferenceSystemOnly {
		return []string{"set reference_system_only to false, to look beyond the reference system"}
	}
	if a.MaxDistanceLY > 0 {
		return []string{"raise max_distance_ly or leave it out"}
	}
	return nil
}

// pageArgs are the arguments that page through the results.
type pageArgs struct {
	Limit int `json:"limit,omitempty" jsonschema:"Most rows on one page."`
	Page  int `json:"page,omitempty" jsonschema:"Which page of results, from 0. Keep limit the same from page to page: a page starts at page times limit, so a later page asked with another limit skips or repeats rows."`
}

// pageArgFields maps each query field pageArgs sets, by its Go name, to the
// property that sets it, for error wording.
var pageArgFields = map[string]string{
	"Limit": "limit",
	"Page":  "page",
}

// pageArgProps returns the schema refinements of pageArgs. The limits and
// the default come from package search; the default page is the zero page
// every query starts from.
func pageArgProps() map[string]toolkit.Prop {
	maxLimit := float64(search.MaxLimit)
	return map[string]toolkit.Prop{
		"limit": {Min: &floorLimit, Max: &maxLimit, Default: search.DefaultLimit},
		"page":  {Min: &floorPage, Default: search.StationQuery{}.Page},
	}
}

// The floors of the shared numeric properties. Each is a bound the domain's
// Normalize already implies (it rejects negatives and reads 0 as "no limit"
// or "the default"), so the schema and the domain cannot disagree.
var (
	floorAboveZero = 0.0 // an exclusive floor: a distance above 0
	floorLimit     = 1.0
	floorPage      = 0.0
)

// searchKind names what a search finds, for the wording of the envelope.
type searchKind struct {
	one, many string // "station" and "stations"
	// emptyNote is said after "No <one> matched" when a search finds
	// nothing, before how to widen it; "" for nothing.
	emptyNote string
}

// pageFacts is what the envelope needs to know of a page, whatever its rows
// are.
type pageFacts struct {
	reference     string // the canonical name of the reference system
	total         int
	totalIsCapped bool
	page, limit   int
	rows          int // how many rows the page holds
}

// pageNav is the part of the envelope that is worded the same for every
// kind of search: everything but the total, whose description names what
// matched.
type pageNav struct {
	TotalIsCapped bool   `json:"total_is_capped" jsonschema:"True when Spansh stopped counting; total is then a lower bound."`
	Page          int    `json:"page" jsonschema:"This page, from 0."`
	NextPage      *int   `json:"next_page,omitempty" jsonschema:"The page to ask for next. Absent when there are no more results."`
	Hint          string `json:"hint,omitempty" jsonschema:"Advice on the answer, for example how to widen a search that found nothing."`
	DataSource    string `json:"data_source" jsonschema:"Where the data comes from."`
}

// nav describes the page f for a search of kind k. widen is what the tool
// suggests to widen the search, used only when the page has no rows.
func (f pageFacts) nav(k searchKind, widen []string) pageNav {
	nav := pageNav{
		TotalIsCapped: f.totalIsCapped,
		Page:          f.page,
		DataSource:    dataSource,
	}
	if f.hasMore() {
		next := f.page + 1
		nav.NextPage = &next
	}
	if f.rows == 0 {
		nav.Hint = f.emptyHint(k, widen)
	}
	return nav
}

// scanNav is nav for a search whose filter the server applies itself, after
// the source has answered. scan is what the page looked at and left out, or
// nil when the search has no such filter: the page then has f's own nav and
// no counts. With it the envelope follows the rows the source returned, not
// the rows shown: next_page is given when the source's answer goes on,
// however many rows were left out, widen is used only when the page looked at
// no row, and any other page has the hint of scanHint, which leftOut is
// for. The counts are scan's, as pointers, so that an answer shows a true 0.
func (f pageFacts) scanNav(k searchKind, widen []string, scan *search.AbsentScan, leftOut string) (nav pageNav, scanned, dropped *int) {
	if scan == nil {
		return f.nav(k, widen), nil, nil
	}
	counts := *scan
	f.rows = counts.Scanned
	nav = f.nav(k, widen)
	if counts.Scanned > 0 {
		nav.Hint = scanHint(k, counts, leftOut, nav.NextPage != nil)
	}
	return nav, &counts.Scanned, &counts.Dropped
}

// scanHint is the hint of a page that looked at rows of the source's answer
// and left some out: what it looked at and left out, what total counts, and
// whether the source's answer goes on after the page, which more says.
// leftOut follows the number left out and says what they are. The hint claims
// nothing of a row the page did not look at.
func scanHint(k searchKind, scan search.AbsentScan, leftOut string, more bool) string {
	hint := fmt.Sprintf("This page looked at %d %s of %s's answer and left out %d %s. "+
		"total counts the %s before any was left out. ", scan.Scanned, k.many, sourceName, scan.Dropped, leftOut, k.many)
	if more {
		return hint + "The scan stopped at the end of this page and says nothing of the " + k.many + " after it: ask for next_page to go on."
	}
	return hint + "The scan reached the end of " + sourceName + "'s answer for this search."
}

// hasMore reports whether a page after f holds results. When Spansh stopped
// counting, a full page may be followed by more even where the total says
// not.
func (f pageFacts) hasMore() bool {
	if f.limit <= 0 || f.rows == 0 {
		return false
	}
	end := (f.page + 1) * f.limit
	return end < f.total || (f.totalIsCapped && f.rows == f.limit)
}

// emptyHint says what to do about a page with no rows: go back when the page
// is past the end, otherwise how to widen the search.
func (f pageFacts) emptyHint(k searchKind, widen []string) string {
	if f.total > 0 && f.limit > 0 {
		last := (f.total - 1) / f.limit
		return fmt.Sprintf("Page %d is past the end: %d %s matched, on pages 0 to %d. Ask for an earlier page.", f.page, f.total, k.many, last)
	}
	msg := fmt.Sprintf("No %s matched this search from %s.", k.one, f.reference)
	if k.emptyNote != "" {
		msg += " " + k.emptyNote
	}
	if len(widen) == 0 {
		return msg + " The search has no filter left to widen."
	}
	return msg + " To widen it: " + strings.Join(widen, "; ") + "."
}

// narrows reports whether asked, values from the closed set all, rules any
// value of the set out: it names at least one value and not every one. A
// repeat counts once, as the domain drops repeats, so naming one value
// several times still narrows.
func narrows[T comparable](asked, all []T) bool {
	distinct := map[T]struct{}{}
	for _, v := range asked {
		distinct[v] = struct{}{}
	}
	return len(distinct) > 0 && len(distinct) < len(all)
}

// widenList is what a hint suggests for asked, the values given of the list
// argument arg, whose closed list is all: to allow more of them while there are
// more, and else only to leave the argument out, which widens the search still,
// since a value the source gives none for meets no list. Nothing for none.
func widenList[T comparable](arg string, asked, all []T) []string {
	switch {
	case len(asked) == 0:
		return nil
	case narrows(asked, all):
		return []string{fmt.Sprintf("allow more %s values or leave %s out", arg, arg)}
	}
	return []string{"leave " + arg + " out"}
}

// widenLimit is what a hint suggests for limit, the value given of the
// argument arg: to move it, how being "raise" or "lower", or to leave it out,
// and only the latter when it stands at end, the farthest its schema allows.
// Nothing for nil, a limit not given.
func widenLimit[T int64 | float64](how, arg string, limit *T, end T) []string {
	switch {
	case limit == nil:
		return nil
	case *limit == end:
		return []string{"leave " + arg + " out"}
	}
	return []string{fmt.Sprintf("%s %s or leave it out", how, arg)}
}

// round2 rounds v to two decimals, as an answer shows a distance.
func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// with returns a new map holding the entries of each of ms in turn; a later
// map's entry replaces an earlier one's.
func with[V any](ms ...map[string]V) map[string]V {
	out := map[string]V{}
	for _, m := range ms {
		maps.Copy(out, m)
	}
	return out
}

// futureSkew is how far after now a source's time may lie and still be taken
// as now, since a clock that runs behind the source's gives such a time. A
// later time is a bad record, or a clock further behind, and its age is
// unknown.
const futureSkew = 5 * time.Minute

// ageUnknownSentence is the sentence of the description of every search tool
// whose rows give an age, placed after the sentence that names the age: it
// says why an age can be absent and what an answer then says.
const ageUnknownSentence = "An age is absent when its time lies over five minutes in the future: it is then unknown, and an answer should say so. "

// ageHours is the whole hours from updated to now. A time up to futureSkew
// after now is 0 hours old; a later time gives nil, as its age is unknown.
func ageHours(updated, now time.Time) *int64 {
	return age(updated, now, time.Hour)
}

// ageDays is the whole days from updated to now. A time up to futureSkew
// after now is 0 days old; a later time gives nil, as its age is unknown.
func ageDays(updated, now time.Time) *int64 {
	return age(updated, now, 24*time.Hour)
}

// age is the whole units from updated to now, floored at 0, or nil when
// updated lies more than futureSkew after now.
func age(updated, now time.Time, unit time.Duration) *int64 {
	if updated.After(now.Add(futureSkew)) {
		return nil
	}
	a := max(0, int64(now.Sub(updated)/unit))
	return &a
}

// timestamp writes t as an answer does: in UTC, RFC 3339.
func timestamp(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

// strs returns the values of a closed set as plain strings, for a schema
// enum.
func strs[T ~string](vs []T) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = string(v)
	}
	return out
}

// unmappedWarnings is the part of an answer of the five tools with a covered
// filter, find_stations, find_commodity_markets, find_ships_and_modules,
// find_systems and find_bodies, that says a list of the source's, for a filter
// the search used, holds values this server does not map: one warning for each
// of the page's notes, in the page's order (warningsOf). The schema text is
// one text in the five tools, since the five embed this one type; it says
// nothing of what a row shows, which differs from tool to tool.
type unmappedWarnings struct {
	Warnings []string `json:"warnings,omitempty" jsonschema:"Present only when Spansh's list for a filter this search used holds a value this server does not map. Each warning names the list and the values, says that what has such a value is not found by that filter, and that the server needs an update to read such a value."`
}

// warningWords is what a tool's warnings say that is the tool's own.
type warningWords struct {
	// subject is what is not found by the filter: "stations with such a
	// value".
	subject string
	// args is the tool's map of query fields, which names the argument a
	// note's field came from.
	args map[string]string
	// rows says, for the query field of each covered filter the tool takes,
	// what a warning says of the tool's rows after "are not found by
	// <argument>": rowsShowNo, rowsNeverHaveIt or rowsShowSpanshsWord. A
	// field with no entry gives no warning but an error (warningsOf).
	rows map[string]string
}

// rowsShowNo is what a warning says of rows whose property prop is left out
// for a value the server does not map.
func rowsShowNo(prop string) string {
	return ", and show no " + prop
}

// rowsNeverHaveIt is what a warning says of rows that never have the property,
// whatever the value: nothing.
func rowsNeverHaveIt(string) string { return "" }

// rowsShowSpanshsWord is what a warning says of rows whose property keeps the
// source's own word, mapped or not, as the government and the primary economy
// of a find_systems row do.
const rowsShowSpanshsWord = ", and a row shows such a value in " + sourceName + "'s own word"

// warningsOf words each of notes, a page's notes of the values its source's
// lists hold that the mapping lacks, as one warning, in the notes' order, by
// the one template every tool shares. It returns nil for no notes, so the
// answer has no warnings. A note that names no value, none shown and none
// left out, says nothing and gives no warning. A note whose field the tool
// does not map, or says nothing of the rows for, cannot come from
// search.Service for this tool's query, and is an error: a warning must name
// the argument the model gave and be true of the tool's rows.
func warningsOf(notes []search.UnmappedNote, w warningWords) ([]string, error) {
	var out []string
	for _, n := range notes {
		if len(n.Values) == 0 && n.Omitted == 0 {
			continue
		}
		arg, mapped := w.args[n.Field]
		rows, worded := w.rows[n.Field]
		if !mapped || !worded {
			return nil, fmt.Errorf("searchtools: a note of the values the %s list holds that the mapping lacks names the query field %q, which the tool does not map or has no words for", n.List, n.Field)
		}
		out = append(out, fmt.Sprintf("%s's %s list holds %s, which this server does not map: "+
			"%s are not found by %s%s. This server needs an update to read such a value; tell the user.",
			sourceName, n.List, unmappedValuesText(n), w.subject, arg, rows))
	}
	return out, nil
}

// unmappedValuesText writes a note's values as a warning shows them: each in
// double quotes, with a comma and a space between them, and then how many
// were left out, as in "A", "B" and 3 more; or, when none is shown, how many
// there are.
func unmappedValuesText(n search.UnmappedNote) string {
	if len(n.Values) == 0 {
		if n.Omitted == 1 {
			return "1 value"
		}
		return fmt.Sprintf("%d values", n.Omitted)
	}
	text := quoteAll(n.Values)
	if n.Omitted > 0 {
		text += fmt.Sprintf(" and %d more", n.Omitted)
	}
	return text
}
