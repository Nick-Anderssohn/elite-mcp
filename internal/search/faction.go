package search

import (
	"context"
	"slices"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/match"
)

// AsksAboutFactions reports whether q asks about factions: a condition one
// faction must meet (AsksOfOneFaction), factions present, or a controlling
// faction. Only then does a row of q keep
// factions (see keptFactions), and only then does a tool show them. Absent
// factions are not asked about: a row that lists one is left out, and no
// row shows them. A blank ControllingFaction asks for none, as Normalize
// reads it, so the answer is the same before and after Normalize.
func (q SystemQuery) AsksAboutFactions() bool {
	return q.AsksOfOneFaction() || len(q.FactionsPresent) > 0 || strings.TrimSpace(q.ControllingFaction) != ""
}

// EveryRowListsAFaction reports whether every row of a page Service gives
// for q lists at least one faction: q asks for factions present, or has a
// condition one faction must meet, a controlling faction's own among them.
// Verification checks both against a row's factions (see verifySystem) and
// keptFactions keeps them. A controlling faction with no condition is checked
// against the row's ControllingFaction, not its list, so a row of such a
// search may list none.
func (q SystemQuery) EveryRowListsAFaction() bool {
	return q.AsksOfOneFaction() || len(q.FactionsPresent) > 0
}

// resolveSystemFactions replaces every faction n, a normalised system query
// whose reference system and list names are resolved, names with the name
// the search holds for it, and sets n's FactionSpellings to every spelling
// of each: the factions present, in order, then the controlling faction,
// then the absent factions, in order (see resolveFactionName). Two typed
// names that resolve to one faction are asked for once. The first unknown
// name ends the call with its *UnknownNameError alone, before any later name
// is looked up. An absent faction that resolves to a faction present or in
// control is an *InvalidQueryError for FactionsAbsent with
// ProblemContradicts and the name as typed. A query that names no faction
// makes no lookup, and the spellings a query brought with it are never
// searched for.
func (s *Service) resolveSystemFactions(ctx context.Context, n *SystemQuery) error {
	n.FactionSpellings = nil
	if len(n.FactionsPresent) == 0 && n.ControllingFaction == "" && len(n.FactionsAbsent) == 0 {
		return nil
	}
	f := s.factionResolver(n.ReferenceSystem)
	var present []string
	for _, given := range n.FactionsPresent {
		name, err := f.resolve(ctx, given)
		if err != nil {
			return err
		}
		if !slices.Contains(present, name) {
			present = append(present, name)
		}
	}
	n.FactionsPresent = present
	if n.ControllingFaction != "" {
		name, err := f.resolve(ctx, n.ControllingFaction)
		if err != nil {
			return err
		}
		n.ControllingFaction = name
	}
	var absent []string
	for _, given := range n.FactionsAbsent {
		name, err := f.resolve(ctx, given)
		if err != nil {
			return err
		}
		if slices.Contains(present, name) || name == n.ControllingFaction {
			return invalid("FactionsAbsent", ProblemContradicts, given)
		}
		if !slices.Contains(absent, name) {
			absent = append(absent, name)
		}
	}
	n.FactionsAbsent = absent
	n.FactionSpellings = f.spellings
	return nil
}

// withoutAbsent returns q, a query whose factions are resolved, as it is
// handed to the source: with no absent faction, and with the spellings of
// the factions present and in control alone, nil when it names none. It is
// the very query a search that names no absent faction hands on. The source
// has no filter for a faction that must be absent, and a wrong shape of one
// would be read as the opposite, so none is ever asked of it (see
// dropAbsent).
func (q SystemQuery) withoutAbsent() SystemQuery {
	out := q
	out.FactionsAbsent = nil
	out.FactionSpellings = nil
	for _, name := range slices.Concat(q.FactionsPresent, []string{q.ControllingFaction}) {
		if spellings, ok := q.FactionSpellings[name]; ok {
			if out.FactionSpellings == nil {
				out.FactionSpellings = FactionSpellings{}
			}
			out.FactionSpellings[name] = slices.Clone(spellings)
		}
	}
	return out
}

// dropAbsent returns the rows that list no absent faction of q, in their
// order, and how many it left out. A row lists an absent faction when one of
// its factions is named a spelling of it (see SearchedFactionNames), the one
// rule the adapter and verification read too. A system with no faction is
// kept. rows have passed verification, and are not changed.
func (q SystemQuery) dropAbsent(rows []SystemInfo) ([]SystemInfo, int) {
	var kept []SystemInfo
	for _, row := range rows {
		if !q.listsAbsent(row) {
			kept = append(kept, row)
		}
	}
	return kept, len(rows) - len(kept)
}

// listsAbsent reports whether row lists a faction q asks to be absent.
func (q SystemQuery) listsAbsent(row SystemInfo) bool {
	return slices.ContainsFunc(q.FactionsAbsent, func(name string) bool {
		spellings := q.SearchedFactionNames(name)
		return slices.ContainsFunc(row.Factions, func(f FactionPresence) bool { return slices.Contains(spellings, f.Name) })
	})
}

// factionResolver resolves the faction names of one call, one after
// another, and gathers the spellings of each. ref is the canonical name of
// the call's reference system, from which a name the lookup does not offer
// is searched for (see Service.resolveFactionName).
type factionResolver struct {
	s         *Service
	ref       string
	spellings FactionSpellings
	names     []string // the keys of spellings, in the order resolved
}

// factionResolver returns a resolver for the faction names of one call from
// the reference system ref.
func (s *Service) factionResolver(ref string) *factionResolver {
	return &factionResolver{s: s, ref: ref}
}

// resolve resolves given and returns the name a query holds for it: the
// first of its spellings, under which it keeps them all. A name whose
// spellings share one with a faction resolved before is that faction: its
// spellings are joined to the ones kept, and the name kept before is
// returned.
func (f *factionResolver) resolve(ctx context.Context, given string) (string, error) {
	found, err := f.s.resolveFactionName(ctx, f.ref, given)
	if err != nil {
		return "", err
	}
	for _, name := range f.names {
		if held := f.spellings[name]; slices.ContainsFunc(found, func(s string) bool { return slices.Contains(held, s) }) {
			f.spellings[name] = appendOnce(held, found)
			return name, nil
		}
	}
	if f.spellings == nil {
		f.spellings = FactionSpellings{}
	}
	f.spellings[found[0]] = found
	f.names = append(f.names, found[0])
	return found[0], nil
}

// resolveFactionName returns the spellings of the minor faction given that a
// search is for. given is not empty. This is the one rule for every argument
// that names a faction:
//
//  1. The names the source's lookup returned that match given, as
//     match.AllMatches matches: equal once case, spaces and punctuation are
//     set aside, the one written exactly as given first and the rest in the
//     lookup's order. No final "s" is dropped and no abbreviation is written
//     out, as for a station's name. The lookup is fuzzy and does not put the
//     best name first, so its first name is never taken on trust, and the
//     source's search matches a name exactly, capitals included, so every
//     spelling that matches is searched for.
//  2. When none matches: given as typed, when a search from ref for a system
//     where a faction named exactly given is present, with a page of one
//     row, returns a row that passes verification (see factionListed). A
//     name written as the source has it is never refused because the
//     lookup's list was cut short or does not hold it.
//  3. Otherwise given is unknown: an *UnknownNameError for VocabFaction
//     whose suggestions are the lookup's names closest to given by letters,
//     then those that share a word with it, each once, at most
//     MaxSuggestions, with no list.
//
// Only a name so found is ever written into a search. The lookup's error,
// and the error of the search of step 2, are the source's, returned as they
// came.
func (s *Service) resolveFactionName(ctx context.Context, ref, given string) ([]string, error) {
	found, err := s.src.FindFactionNames(ctx, given)
	if err != nil {
		return nil, err
	}
	if names := match.AllMatches(given, found); len(names) > 0 {
		return names, nil
	}
	listed, err := s.factionListed(ctx, ref, given)
	if err != nil {
		return nil, err
	}
	if listed {
		return []string{given}, nil
	}
	_, _, closest := match.Match(given, found)
	suggestions := appendOnce(nil, closest, match.SharingWords(given, found))
	return nil, &UnknownNameError{
		Vocabulary:  VocabFaction,
		Name:        given,
		Suggestions: slices.Clip(suggestions[:min(len(suggestions), MaxSuggestions)]),
	}
}

// factionListed reports whether some system lists a faction named exactly
// name: a systems search from ref for a system where such a faction is
// present, with a page of one row, returns a row that passes verification.
// A row that does not pass proves the source ignored the filter, and is the
// *SourceContractError verification gives, never a faction found or one
// refused. The search is a query of its own that names no order, so it stays
// nearest first whatever order the caller's search is in.
func (s *Service) factionListed(ctx context.Context, ref, name string) (bool, error) {
	q, err := SystemQuery{ReferenceSystem: ref, FactionsPresent: []string{name}, Limit: 1}.Normalize()
	if err != nil {
		return false, err
	}
	p, err := s.src.Systems(ctx, q)
	if err != nil {
		return false, err
	}
	if err := VerifySystems(q, p); err != nil {
		return false, err
	}
	return len(p.Systems) > 0, nil
}
