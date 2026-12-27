package spansh

import (
	"context"
	"errors"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// errNoPlotter is what both methods below return until this package maps a
// route to Spansh's plotter. No tool calls them yet.
var errNoPlotter = errors.New("spansh: the route plotter is not mapped yet")

// StartRoute implements search.Source. It sends nothing yet.
func (c *Client) StartRoute(context.Context, search.RouteRequest) (string, error) {
	return "", &search.RouteStartError{Problem: search.StartNeverLeft, Err: errNoPlotter}
}

// RoutePlot implements search.Source. It sends nothing yet.
func (c *Client) RoutePlot(context.Context, string) (search.RoutePlot, error) {
	return search.RoutePlot{}, errNoPlotter
}
