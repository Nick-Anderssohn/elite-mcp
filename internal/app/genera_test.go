package app

import (
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// notSearchable are the names of gamedata's genus table that search's
// genera leave out, each because Spansh's list of genera has no name for it.
var notSearchable = []string{"Radicoida"}

// TestGeneraAgreeWithSearch holds together the one fact the project writes
// twice: the genera of organic life. exobiology_log names each genus by
// gamedata's genus table, and find_bodies takes search's genera, which are
// those names in lower case with each space as _, so that a name the log
// gives works in the search; gamedata and search may not import each other,
// and app sees both. Every name of the table but those of notSearchable is a
// genus of search, every genus of search is such a name, and every name of
// notSearchable is in the table and is no genus of search, so the exception
// is never empty by mistake. The two are compared as sets: neither list's
// order binds the other.
func TestGeneraAgreeWithSearch(t *testing.T) {
	word := func(name string) search.Genus {
		return search.Genus(strings.ReplaceAll(strings.ToLower(name), " ", "_"))
	}
	genera := gamedata.Genera()
	if len(genera) == 0 {
		t.Fatal("the genus table is empty")
	}
	inSearch := map[search.Genus]bool{}
	for _, g := range search.AllGenera() {
		inSearch[g] = true
	}
	excepted := map[string]bool{}
	for _, name := range notSearchable {
		excepted[name] = true
	}

	fromTable := map[search.Genus]bool{}
	inTable := map[string]bool{}
	for _, g := range genera {
		inTable[g.Name] = true
		if excepted[g.Name] {
			continue
		}
		w := word(g.Name)
		fromTable[w] = true
		if !inSearch[w] {
			t.Errorf("the genus table's %s (%s) is not a genus of search: want %q among search.AllGenera", g.Name, g.Key(), w)
		}
	}
	for g := range inSearch {
		if !fromTable[g] {
			t.Errorf("search's genus %q is no name of the genus table, in lower case with each space as _", g)
		}
	}
	for _, name := range notSearchable {
		if !inTable[name] {
			t.Errorf("the excepted genus %s is not in the genus table", name)
		}
		if w := word(name); inSearch[w] {
			t.Errorf("the excepted genus %s is a genus of search, %q", name, w)
		}
	}
}
