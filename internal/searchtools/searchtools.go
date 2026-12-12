// Package searchtools is the edge between the search domain and the model:
// the search tools, the tool that lists every minor faction of one system,
// and the tool that gives the distance between two systems. Each tool turns
// its arguments into a domain query, runs it through a Searcher, and turns
// the page, the factions, the distance or the domain error into what the
// model reads.
//
// Tools reach a data source only through the search domain, which verifies
// every result. No tool calls an adapter directly. Every enum list, limit and
// default in a tool's schema comes from package search; none is typed here.
//
// A search that names no system starts from the system the player is in,
// which a plain function handed to Register gives (start.go); a
// find_systems call that asks for a Powerplay role and names no Power
// searches for the Power the player is pledged to, which another such
// function gives (pledge.go). This package imports nothing of the state
// side.
package searchtools

import (
	"context"
	"errors"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Searcher is what the tools need from the domain. *search.Service satisfies
// it.
type Searcher interface {
	Stations(ctx context.Context, q search.StationQuery) (search.StationPage, error)
	Bodies(ctx context.Context, q search.BodyQuery) (search.BodyPage, error)
	Systems(ctx context.Context, q search.SystemQuery) (search.SystemPage, error)
	Stars(ctx context.Context, q search.StarQuery) (search.StarPage, error)
	Distance(ctx context.Context, q search.DistanceQuery) (search.SystemDistance, error)
	SystemFactions(ctx context.Context, system string) (search.SystemFactions, error)
}

// sourceName is the name of the data source, as the model reads it in the
// tools' descriptions, hints and errors. Property descriptions name it too,
// but they are struct tags, which Go requires to be literals.
const sourceName = "Spansh"

// namesMatchedIgnoring is how a typed name is matched against a list of the
// source's, as search.Service resolves it: the words every description that
// says so takes from here, so that the four cannot drift apart. A property's
// description is a struct tag and cannot take it; a test holds each such tag
// to the same words. A station's name is not matched so, and its property
// says what it is matched by.
const namesMatchedIgnoring = "ignoring case, spaces and punctuation"

// nameRefused is what the four descriptions that say how a name is matched
// against a list of the source's say a name the list lacks gets: the call is
// refused, and the refusal gives the names to choose from, as the text of
// toolError does. It promises no whole list, since a long list is held back
// when a few of its names share a word with the typed one (search's
// MaxNamesListed and MaxWordMatches). Each description takes it from here.
const nameRefused = "a name its list lacks is refused, and the refusal gives the names to choose from, " +
	"so when unsure of a name, give the likeliest one"

// dataSource is the data_source property of every search result.
const dataSource = sourceName + " (spansh.co.uk). The data is reported by players through community tools, so it can be hours or days old."

// Register adds the search tools, system_factions and system_distance to s. now is the clock
// that row ages, and the age of the player's position, are measured from;
// nil means time.Now.
//
// player gives the system the player is in, for a search that names no
// system; it is called for no other search. A nil player means the server
// cannot give it, and such a search gets the error that asks for a system.
// pledge gives the Power the player is pledged to, for a find_systems call
// that asks for a pledge_role and names no role_power; it is called for no
// other call. A nil pledge means the server cannot give it, and such a call
// gets the error that asks for a Power.
// journalDirFlag is the name of the flag that sets the journal folder, as
// config exports it, without its dashes; the text of a folder problem names
// it.
func Register(s *mcp.Server, svc Searcher, now func() time.Time, player PlayerSystem, pledge PlayerPledge, journalDirFlag string) error {
	if s == nil {
		return errors.New("searchtools: no server")
	}
	if svc == nil {
		return errors.New("searchtools: no searcher")
	}
	if now == nil {
		now = time.Now
	}
	st := starts{player: player, pledge: pledge, flag: "--" + journalDirFlag}
	if err := addFindStations(s, svc, now, st); err != nil {
		return err
	}
	if err := addFindCommodityMarkets(s, svc, now, st); err != nil {
		return err
	}
	if err := addFindShipsAndModules(s, svc, now, st); err != nil {
		return err
	}
	if err := addFindBodies(s, svc, now, st); err != nil {
		return err
	}
	if err := addFindSystems(s, svc, now, st); err != nil {
		return err
	}
	if err := addFindStars(s, svc, now, st); err != nil {
		return err
	}
	if err := addSystemFactions(s, svc, now, st); err != nil {
		return err
	}
	return addSystemDistance(s, svc, now, st)
}
