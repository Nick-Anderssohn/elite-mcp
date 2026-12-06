package app

import (
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// TestStarClassesAgreeWithSearch holds together the one fact the project
// writes twice: the star kinds. gamedata's star class table names each
// star's kind by search's name for it, because gamedata may not import
// search; app sees both. Every kind in the table must be one of search's,
// the table must mark a class scoopable exactly when search says its kind
// is, and every kind search knows must have a class in the table.
func TestStarClassesAgreeWithSearch(t *testing.T) {
	kinds := search.AllStarKinds()
	covered := map[search.StarKind]bool{}
	classes := gamedata.StarClasses()
	if len(classes) == 0 {
		t.Fatal("the star class table is empty")
	}
	for _, sc := range classes {
		if !sc.IsStar {
			if sc.Kind != "" || sc.Scoopable {
				t.Errorf("class %s is not a star but has kind %q or is scoopable", sc.Code, sc.Kind)
			}
			continue
		}
		k := search.StarKind(sc.Kind)
		if !slices.Contains(kinds, k) {
			t.Errorf("class %s has kind %q, which is not one of search's star kinds", sc.Code, sc.Kind)
			continue
		}
		covered[k] = true
		if sc.Scoopable != k.Scoopable() {
			t.Errorf("class %s: the table says scoopable=%v, search says its kind %s is scoopable=%v", sc.Code, sc.Scoopable, k, k.Scoopable())
		}
	}
	for _, k := range kinds {
		if !covered[k] {
			t.Errorf("search's star kind %s has no class in the star class table", k)
		}
	}
}
