// Package match finds a name a person typed among the names a list holds,
// ignoring case, spaces and punctuation, and suggests the closest names when
// none matches.
//
// In full, it is the name matcher: finds a typed name in a list, ignoring
// case, spaces and punctuation, and suggests the closest names, at most
// `MaxSuggestions`, when none matches; `AllMatches` returns every candidate a
// name matches, each spelling once, the one written exactly first.
// `MatchDroppingS` finds the one candidate that equals a typed name once a
// final `s` is also dropped from each word of both, a word being a run of
// letters and digits; when several fit it finds none and returns them all.
// `Match` and `AllMatches` never drop an `s`, so the name of a station or a
// system is never read so.
//
// `SharingWords` returns every candidate that shares a word with a typed name,
// a word compared in lower case with a final `s` dropped, each spelling once:
// the one that shares more words first, then the one with fewer words of its
// own that are not shared, then the list's order; it finds no name, and
// `search` uses it only to order the names a refusal offers. Imports nothing
// of the project.
package match
