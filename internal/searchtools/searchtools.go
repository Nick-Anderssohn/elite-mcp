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
	StationMarket(ctx context.Context, q search.StationMarketQuery) (search.StationMarket, error)
	PlanRoute(ctx context.Context, q search.RouteQuery) (search.Route, error)
	CollectRoute(ctx context.Context, q search.RoutePlotQuery) (search.Route, error)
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

// Journal is what the game's journal files give the search tools, each through
// a plain function the server hands over. A nil function means the server
// cannot give that thing, and a call that needs it gets a text that asks for
// it.
type Journal struct {
	// System gives the system the player is in. It is called for a call that
	// names no system to start from, and for no other.
	System PlayerSystem
	// Pledge gives the Power the player is pledged to. It is called for a
	// find_systems call that asks for a pledge_role and names no role_power,
	// and for no other.
	Pledge PlayerPledge
	// Ship gives a ship of the player's. It is called for a new route whose
	// ship the call does not give whole, or names by its id, and for no other.
	Ship PlayerShip
	// DirFlag is the name of the flag that sets the journal folder, as config
	// exports it, without its dashes; the text of a folder problem names it.
	DirFlag string
}

// Register adds the search tools, station_market among them, system_factions,
// system_distance and plan_route to s. now is the clock that row ages, market
// ages and the age of the player's position are measured from; nil means
// time.Now. drive finds a frame shift drive by its name, for a route; a nil
// drive finds none.
func Register(s *mcp.Server, svc Searcher, now func() time.Time, journal Journal, drive DriveByName) error {
	if s == nil {
		return errors.New("searchtools: no server")
	}
	if svc == nil {
		return errors.New("searchtools: no searcher")
	}
	if now == nil {
		now = time.Now
	}
	flag := "--" + journal.DirFlag
	st := starts{player: journal.System, pledge: journal.Pledge, flag: flag}
	if err := addFindStations(s, svc, now, st); err != nil {
		return err
	}
	if err := addFindCommodityMarkets(s, svc, now, st); err != nil {
		return err
	}
	if err := addStationMarket(s, svc, now, st); err != nil {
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
	if err := addSystemDistance(s, svc, now, st); err != nil {
		return err
	}
	return addPlanRoute(s, svc, now, st, routeShips{player: journal.Ship, drive: drive, flag: flag})
}
