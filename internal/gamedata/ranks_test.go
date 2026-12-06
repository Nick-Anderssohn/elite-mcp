package gamedata

import (
	"fmt"
	"slices"
	"strconv"
	"testing"
)

// rankLadders are the eight ladders the table holds, as commander names
// them. commander owns the list; its TestEveryLadderHasNames checks that
// each of its ladders has names here, and this list that the table holds no
// other.
var rankLadders = []string{"combat", "trade", "exploration", "mercenary", "exobiologist", "cqc", "federation", "empire"}

// checkRankRows checks what is particular to the rank names table: it holds
// the eight ladders and no other; each ladder's numbers run from 0 with no
// gap, to 13 or, for the federation and the empire, to 14; and the five
// ranks above Elite are written Elite I to Elite V, as settled by hand.
func checkRankRows(t *testing.T, rows []row) {
	next := map[string]int{} // the number each ladder's next row must have
	byKey := map[string]string{}
	for _, r := range rows {
		ladder := r.fields["ladder"]
		if !slices.Contains(rankLadders, ladder) {
			t.Errorf("line %d: ladder %q is not one of %q", r.line, ladder, rankLadders)
		}
		n, err := strconv.Atoi(r.fields["number"])
		if err != nil {
			t.Errorf("line %d: number %q", r.line, r.fields["number"])
			continue
		}
		if n != next[ladder] {
			t.Errorf("line %d: %s/%d, want %s/%d: a ladder's ranks run from 0, in order", r.line, ladder, n, ladder, next[ladder])
		}
		next[ladder] = n + 1
		byKey[fmt.Sprintf("%s/%d", ladder, n)] = r.fields["name"]
	}
	for _, ladder := range rankLadders {
		want := 13
		if ladder == "federation" || ladder == "empire" {
			want = 14
		}
		if top := next[ladder] - 1; top != want {
			t.Errorf("ladder %s runs to %d, want %d", ladder, top, want)
		}
		if want == 13 {
			for i, roman := range []string{"Elite", "Elite I", "Elite II", "Elite III", "Elite IV", "Elite V"} {
				if got := byKey[fmt.Sprintf("%s/%d", ladder, 8+i)]; got != roman {
					t.Errorf("%s/%d is %q, want %q", ladder, 8+i, got, roman)
				}
			}
		}
	}
	if len(rows) != 6*14+2*15 {
		t.Errorf("%d rows, want %d", len(rows), 6*14+2*15)
	}
}

func TestRankName(t *testing.T) {
	t.Run("known", func(t *testing.T) {
		for _, tc := range []struct {
			ladder string
			number int
			want   string
		}{
			{"combat", 0, "Harmless"},
			{"combat", 3, "Competent"},
			{"combat", 4, "Expert"},
			{"trade", 6, "Entrepreneur"},
			{"exploration", 4, "Trailblazer"},
			{"mercenary", 3, "Soldier"},
			{"exobiologist", 7, "Geneticist"},
			{"cqc", 3, "Semi-professional"},
			{"federation", 9, "Lieutenant Commander"},
			// The male form, as the table holds it.
			{"empire", 7, "Baron"},
			{"empire", 14, "King"},
			// Above Elite, as the game writes it.
			{"combat", 9, "Elite I"},
		} {
			if got, ok := RankName(tc.ladder, tc.number); !ok || got != tc.want {
				t.Errorf("RankName(%s, %d) = %q, %v; want %q", tc.ladder, tc.number, got, ok, tc.want)
			}
		}
	})
	t.Run("top_of_a_ladder", func(t *testing.T) {
		for ladder, want := range map[string]int{"combat": 13, "mercenary": 13, "federation": 14, "empire": 14} {
			top, ok := TopRank(ladder)
			if !ok || top != want {
				t.Errorf("TopRank(%s) = %d, %v; want %d", ladder, top, ok, want)
			}
			if name, ok := RankName(ladder, top); !ok || name == "" {
				t.Errorf("RankName(%s, %d), the top, = %q, %v; want its name", ladder, top, name, ok)
			}
			if _, ok := RankName(ladder, top+1); ok {
				t.Errorf("RankName(%s, %d), above the top, has a name", ladder, top+1)
			}
		}
		if top, _ := TopRank("combat"); top != 13 {
			t.Fatal("combat's top is not 13")
		}
		if name, _ := RankName("combat", 13); name != "Elite V" {
			t.Errorf("the top of combat is %q, want Elite V", name)
		}
	})
	t.Run("unknown_number", func(t *testing.T) {
		for _, n := range []int{-1, 14, 99} {
			if name, ok := RankName("combat", n); ok || name != "" {
				t.Errorf("RankName(combat, %d) = %q, %v; want none", n, name, ok)
			}
		}
		if name, ok := RankName("empire", 15); ok || name != "" {
			t.Errorf("RankName(empire, 15) = %q, %v; want none", name, ok)
		}
	})
	t.Run("unknown_ladder", func(t *testing.T) {
		for _, ladder := range []string{"", "Combat", "explore", "soldier", "powerplay"} {
			if name, ok := RankName(ladder, 0); ok || name != "" {
				t.Errorf("RankName(%q, 0) = %q, %v; want none", ladder, name, ok)
			}
			if top, ok := TopRank(ladder); ok || top != 0 {
				t.Errorf("TopRank(%q) = %d, %v; want none", ladder, top, ok)
			}
		}
	})
}
