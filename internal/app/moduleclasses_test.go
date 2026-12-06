package app

import (
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// TestModuleClassesAndRatingsAgreeWithSearch holds together a fact the
// project writes twice: the bounds of a module's class and its rating
// letters. find_ships_and_modules takes them from search, and
// stored_modules from gamedata, because statetools may not import search;
// app sees both. The two must be the same, the ratings in the same order.
func TestModuleClassesAndRatingsAgreeWithSearch(t *testing.T) {
	if gamedata.MinModuleClass != search.MinModuleClass || gamedata.MaxModuleClass != search.MaxModuleClass {
		t.Errorf("gamedata's classes are %d to %d, search's %d to %d",
			gamedata.MinModuleClass, gamedata.MaxModuleClass, search.MinModuleClass, search.MaxModuleClass)
	}
	var fromSearch []string
	for _, r := range search.AllModuleRatings() {
		fromSearch = append(fromSearch, string(r))
	}
	if got := gamedata.AllModuleRatings(); !slices.Equal(got, fromSearch) {
		t.Errorf("gamedata's ratings are %v, search's %v", got, fromSearch)
	}
}
