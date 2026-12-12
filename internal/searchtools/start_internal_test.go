package searchtools

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// TestCheckedStart holds the one way into a search with a query: a call the
// domain refuses on its own arguments is answered in the domain's words and
// the player's system is never asked for, whether or not the call named its
// system; any other call starts as resolve starts it. Every name is made up.
func TestCheckedStart(t *testing.T) {
	asked := 0
	st := starts{flag: "--journal-dir", player: func(context.Context) (CurrentSystem, error) {
		asked++
		return CurrentSystem{Name: "Example Home", SeenAt: time.Unix(0, 0)}, nil
	}}
	query := func(from, to string) search.DistanceQuery {
		return search.DistanceQuery{From: orStandIn(from), To: to}
	}

	for _, named := range []string{"", "  ", "Example Start"} {
		asked = 0
		name, from, err := checkedStart(context.Background(), st, query(named, " "), distanceQueryFields, named, fromArg)
		if err == nil {
			t.Fatalf("from %q: a query with no destination started from %q", named, name)
		}
		want := `The argument to_system has the value " ", which is empty, and a value is required. Give it a value and call again.`
		if err.Error() != want {
			t.Errorf("from %q: refusal = %q\nwant      %q", named, err, want)
		}
		if asked != 0 || name != "" || from != (start{}) {
			t.Errorf("from %q: the player's system was asked for %d times, and the start is %q, %+v; want nothing read and no start", named, asked, name, from)
		}
		if strings.Contains(err.Error(), standIn) {
			t.Errorf("from %q: the refusal holds the stand-in: %q", named, err)
		}
	}

	// A query the domain accepts starts from the player's system when the
	// call names none, and from the named system, unread, when it names one.
	asked = 0
	name, from, err := checkedStart(context.Background(), st, query("", "Example End"), distanceQueryFields, "", fromArg)
	if err != nil || name != "Example Home" || !from.fromPlayer || asked != 1 {
		t.Errorf("no system named: start %q, %+v, error %v, asked %d times; want the player's system, asked for once", name, from, err, asked)
	}
	asked = 0
	name, from, err = checkedStart(context.Background(), st, query("Example Start", "Example End"), distanceQueryFields, "Example Start", fromArg)
	if err != nil || name != "Example Start" || from.fromPlayer || asked != 0 {
		t.Errorf("a system named: start %q, %+v, error %v, asked %d times; want the named system and nothing read", name, from, err, asked)
	}

	// A stand-in passes the domain's check of the name it stands in for,
	// and is the only thing orStandIn changes.
	if _, err := query("", "Example End").Normalize(); err != nil {
		t.Errorf("a query with the stand-in is refused: %v", err)
	}
	var invalid *search.InvalidQueryError
	if _, err := (search.DistanceQuery{To: "Example End"}).Normalize(); !errors.As(err, &invalid) || invalid.Field != fromArg.field {
		t.Errorf("a query with no starting system is not refused for it: %v", err)
	}
	if got := orStandIn(" Example Start "); got != " Example Start " {
		t.Errorf("orStandIn changed a name with text in it: %q", got)
	}
}
