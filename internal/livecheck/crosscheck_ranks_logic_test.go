package livecheck

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// crossCheckRanksLogic hands the rank names' comparison files built by hand
// from the table: one set that matches, written in FDevIDs' spelling, and one
// with each thing it looks at planted wrong.
func crossCheckRanksLogic(t *testing.T) {
	// rankFiles writes, for each ladder FDevIDs has, a file of every rank of
	// the table, but for the names changed, by the rank's key ("" leaves the
	// rank out), and with the extra lines given, by ladder.
	rankFiles := func(change map[string]string, extra map[string]string) map[string][]byte {
		out := map[string][]byte{}
		for _, f := range fdevidsRankFiles {
			var b strings.Builder
			b.WriteString("number,name\n")
			top, _ := gamedata.TopRank(f.ladder)
			for n := 0; n <= top; n++ {
				name, _ := gamedata.RankName(f.ladder, n)
				key := fmt.Sprintf("%s/%d", f.ladder, n)
				if v, ok := change[key]; ok {
					if v == "" {
						continue
					}
					name = v
				}
				fmt.Fprintf(&b, "%d,%s\n", n, name)
			}
			b.WriteString(extra[f.ladder])
			out[f.ladder] = []byte(b.String())
		}
		return out
	}
	// compared is how many ranks the table holds on the ladders FDevIDs has.
	compared := 0
	for _, f := range fdevidsRankFiles {
		top, _ := gamedata.TopRank(f.ladder)
		compared += top + 1
	}

	t.Run("matching", func(t *testing.T) {
		c, err := crossCheckRanks(rankFiles(nil, nil), nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Ladders != 6 || c.Rows != compared || c.Compared != compared || c.Unknown != 0 || c.Differences != 0 || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want every rank of six ladders compared and nothing wrong", c, c.Problems)
		}
		want := fmt.Sprintf("cross-check ranks: source=fdevids rows=%d compared=%d unknown=0 differences=0 accepted=0 ladders=6", compared, compared)
		if c.String() != want {
			t.Errorf("line %q, want %q", c.String(), want)
		}
	})
	t.Run("their_spelling", func(t *testing.T) {
		files := rankFiles(map[string]string{"combat/1": "MostlyHarmless", "cqc/3": "Semi Professional", "trade/2": "PEDDLER"}, nil)
		files["combat"] = append([]byte("\xef\xbb\xbf"), files["combat"]...)
		c, err := crossCheckRanks(files, nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Differences != 0 || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want spaces, hyphens and capitals ignored", c, c.Problems)
		}
	})
	for _, tc := range []struct {
		name   string
		change map[string]string
		extra  map[string]string
		want   string
	}{
		{"unknown_number", nil, map[string]string{"combat": "14,Elite VI\n"}, "combat/14: not in the table"},
		{"wrong_name", map[string]string{"empire/7": "Baroness"}, nil, "empire/7: name"},
		{"another_word", map[string]string{"federation/9": "Lt Commander"}, nil, "federation/9: name"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := crossCheckRanks(rankFiles(tc.change, tc.extra), nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(c.Problems) != 1 || !strings.HasPrefix(c.Problems[0], tc.want) {
				t.Errorf("problems %q, want one that starts %q", c.Problems, tc.want)
			}
		})
	}
	t.Run("a_ladder_without_its_file", func(t *testing.T) {
		files := rankFiles(nil, nil)
		delete(files, "cqc")
		c, err := crossCheckRanks(files, nil)
		if err != nil {
			t.Fatal(err)
		}
		if c.Ladders != 5 || len(c.Problems) != 1 || !strings.HasPrefix(c.Problems[0], "cqc: no file") {
			t.Errorf("got %v with problems %q, want five ladders and the missing one reported", c, c.Problems)
		}
	})
	t.Run("accepted_difference", func(t *testing.T) {
		accepted := []gamedata.AcceptedDifference{
			{Source: "fdevids", Code: "federation/9", Field: "name", Ours: "Lieutenant Commander", Theirs: "Lt Commander", Reason: "test"},
			{Source: "fdevids", Code: "exploration/4", Field: "name", Ours: "Trailblazer", Theirs: "Explorer", Reason: "test"},
		}
		c, err := crossCheckRanks(rankFiles(map[string]string{"federation/9": "Lt Commander"}, nil), accepted)
		if err != nil {
			t.Fatal(err)
		}
		if c.Differences != 1 || c.Accepted != 1 || len(c.Problems) != 0 {
			t.Errorf("got %v with problems %q, want one difference, accepted", c, c.Problems)
		}
		if len(c.Stale) != 1 || !strings.HasPrefix(c.Stale[0], "exploration/4") {
			t.Errorf("stale %q, want the unused accepted difference", c.Stale)
		}
	})
	t.Run("the_manifest_accepts_what_fdevids_writes", func(t *testing.T) {
		// The two names the manifest accepts, as FDevIDs writes them, give no
		// problem with the manifest's own list.
		c, err := crossCheckRanks(rankFiles(map[string]string{"federation/9": "Lt Commander", "exploration/4": "Explorer"}, nil), gamedata.AcceptedDifferences("ranks"))
		if err != nil {
			t.Fatal(err)
		}
		if c.Differences != 2 || c.Accepted != 2 || len(c.Problems) != 0 || len(c.Stale) != 0 {
			t.Errorf("got %v with problems %q and stale %q, want the two differences accepted", c, c.Problems, c.Stale)
		}
	})
	t.Run("bad_source", func(t *testing.T) {
		for _, src := range []string{"", "id,name\n1,A\n", "number,name\nthree,A\n", "number,name\n1\n"} {
			files := rankFiles(nil, nil)
			files["trade"] = []byte(src)
			if _, err := crossCheckRanks(files, nil); err == nil {
				t.Errorf("source %q gave no error", src)
			}
		}
	})
}
