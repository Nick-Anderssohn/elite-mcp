package searchtools_test

import (
	"context"
	"slices"
	"strings"
	"testing"
)

// keepLimitSentence is what the text of page says after its first words, in
// each tool that pages.
const keepLimitSentence = "Keep limit the same from page to page: a page starts at page times limit, so a later page asked with another limit skips or repeats rows."

// pagingTools are the tools with both limit and page: the seven searches, whose
// pages are of results, and plan_route, whose pages are of stops.
var pagingTools = append(append([]string{}, searchTools...), planRoute)

// TestEveryPagingToolSaysToKeepTheLimit checks that the text of page of each
// paging tool says to keep limit the same from page to page, once, after its
// own first words, and that no other tool has both limit and page.
func TestEveryPagingToolSaysToKeepTheLimit(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	for _, name := range pagingTools {
		first := "Which page of results, from 0. "
		if name == planRoute {
			first = "Which page of stops, from 0. "
		}
		t.Run(name, func(t *testing.T) {
			d, ok := propertyDescription(t, listedToolNamed(t, cs, name), "page")
			if !ok {
				t.Fatal("the tool has no page argument")
			}
			if !strings.HasPrefix(d, first) {
				t.Errorf("the text of page lost its first words: %q", d)
			}
			if n := strings.Count(d, keepLimitSentence); n != 1 {
				t.Errorf("the text of page holds the sentence %d times, want once: %q", n, d)
			}
			if !strings.HasSuffix(d, keepLimitSentence) {
				t.Errorf("the text of page does not end with the sentence: %q", d)
			}
		})
	}
	t.Run("no_other_tool_pages", func(t *testing.T) {
		res, err := cs.ListTools(context.Background(), nil)
		if err != nil {
			t.Fatalf("ListTools: %v", err)
		}
		for _, tool := range res.Tools {
			_, hasLimit := propertyDescription(t, tool, "limit")
			_, hasPage := propertyDescription(t, tool, "page")
			if (hasLimit && hasPage) != slices.Contains(pagingTools, tool.Name) {
				t.Errorf("%s has limit %t and page %t; the seven searches and plan_route alone have both", tool.Name, hasLimit, hasPage)
			}
		}
	})
}

// TestBlackMarketTextAfterTheUpdate checks that find_stations says, directly
// after what it says of the services, that since the game's update 4.5.0.0
// where a black market is depends on the system's security level and the
// criminal factions in it, once, and says nothing more of black markets.
func TestBlackMarketTextAfterTheUpdate(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{page: solPage()}, fixedNow)
	d := listedTool(t, cs).Description

	s := sentenceStarting(t, d, "Since the game's update 4.5.0.0")
	for _, want := range []string{
		"released on 9 December 2026",
		"where a black market is depends on the system's security level and on the criminal factions in it",
		"a station whose record Spansh last updated before that day can be listed with black_market though it no longer has one",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("the black-market sentence does not say %q: %q", want, s)
		}
	}
	if n := strings.Count(d, "Since the game's update"); n != 1 {
		t.Errorf("the description holds the sentence %d times, want once: %q", n, d)
	}
	record := sentenceStarting(t, d, "record_cleaner is")
	if !strings.Contains(d, record+" "+s) {
		t.Errorf("the black-market sentence does not follow the one on record_cleaner: %q", d)
	}
	if n := strings.Count(strings.ToLower(d), "black market"); n != 1 {
		t.Errorf("the description says black market %d times, want once: %q", n, d)
	}
	for _, unwanted := range []string{"gained a black market", "no black market", "every black market", "all black market", "interstellar_factors"} {
		if strings.Contains(strings.ToLower(d), unwanted) {
			t.Errorf("the description says %q: %q", unwanted, d)
		}
	}
}
