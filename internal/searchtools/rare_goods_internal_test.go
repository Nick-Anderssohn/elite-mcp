package searchtools

import (
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// TestRareGoodsSentenceListsWhatIsRefused holds the sentence of the
// description that lists the arguments a rare goods search refuses to
// rareGoodsRefusals, the one list the tool refuses by: the same arguments,
// no more and no fewer, so the description cannot go on naming an old list,
// and to the arguments that narrow such a search, which it does not refuse.
// It also holds each row of the list to the argument its words name.
func TestRareGoodsSentenceListsWhatIsRefused(t *testing.T) {
	const end = " are refused."
	at := strings.Index(rareGoodsSentences, end)
	if at < 0 || strings.Count(rareGoodsSentences, end) != 1 {
		t.Fatalf("the rare goods sentences do not hold %q once: %q", end, rareGoodsSentences)
	}
	sentence := rareGoodsSentences[:at]
	sentence = sentence[strings.LastIndex(sentence, "; ")+len("; "):]
	listed := strings.Split(strings.Replace(sentence, " and ", ", ", 1), ", ")

	var refused []string
	for _, r := range rareGoodsRefusals {
		refused = append(refused, r.words)
	}
	if len(refused) == 0 {
		t.Fatal("the list of what a rare goods search refuses is empty")
	}
	sortedListed, sortedRefused := slices.Sorted(slices.Values(listed)), slices.Sorted(slices.Values(refused))
	if !slices.Equal(sortedListed, sortedRefused) {
		t.Errorf("the description lists %q as refused, and the tool refuses %q", listed, refused)
	}

	// Each row is given by its own argument alone, and by nothing a rare
	// goods search may hold.
	giving := map[string]findCommodityMarketsInput{
		"intent sell":  {Intent: search.SideSell},
		"min_price_cr": {MinPriceCR: new(5)},
	}
	// Every order that needs a commodity is refused, by the domain's rule.
	for _, by := range search.AllStationSorts() {
		if !by.NeedsMarket() {
			continue
		}
		words := "sort_by " + string(by)
		giving[words] = findCommodityMarketsInput{marketSortArgs: marketSortArgs{SortBy: by}}
		if !slices.Contains(refused, words) {
			t.Errorf("the order %s needs a commodity, and the tool refuses only %q", by, refused)
		}
	}
	for _, r := range rareGoodsRefusals {
		in, ok := giving[r.words]
		if !ok {
			t.Errorf("the test knows no call that gives %q; add one", r.words)
			continue
		}
		in.RareGoods = true
		if got := in.refusedWithRareGoods(); !slices.Equal(got, []string{r.words}) {
			t.Errorf("a call that gives %q alone is refused for %q", r.words, got)
		}
	}
	// What the sentence says narrows the goods is allowed.
	allowed := findCommodityMarketsInput{
		RareGoods: true, Intent: search.SideBuy, marketSortArgs: marketSortArgs{SortBy: search.SortDistance},
		Commodity: "Example Brandy", MinQuantity: 5, MaxPriceCR: new(5),
	}
	if got := allowed.refusedWithRareGoods(); len(got) != 0 {
		t.Errorf("a rare goods search to buy one good, by distance, is refused for %q", got)
	}
	// Every order that needs no commodity is allowed too.
	for _, by := range search.StationSortsFor(false) {
		in := findCommodityMarketsInput{RareGoods: true, marketSortArgs: marketSortArgs{SortBy: by}}
		if got := in.refusedWithRareGoods(); len(got) != 0 {
			t.Errorf("a rare goods search sorted by %s is refused for %q", by, got)
		}
	}
	if want := "commodity, min_quantity and max_price_cr then narrow the goods; "; !strings.Contains(rareGoodsSentences, want+sentence+end) {
		t.Errorf("the rare goods sentences do not hold %q before what is refused: %q", want, rareGoodsSentences)
	}
}
