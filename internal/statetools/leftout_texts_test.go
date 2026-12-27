package statetools_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestTextsOfWhatAnswersLeftOut holds, word for word, each text of the
// properties that say what an answer is of and what it left out: which ship,
// what a plan rules out, what a death took out of the exobiology log, what a
// filter could not judge, where the jumps are counted from, and what offers
// was read as.
func TestTextsOfWhatAnswersLeftOut(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{})
	const (
		shipType = "The ship's type, by the name the journal gives it, or by its code when the journal gives none."
		shipID   = "The game's id of the ship among the player's ships, which ship_loadout and engineering_plan take in ship_id. " +
			"Absent and listed in not_known when the journal has not given it."
	)
	input := func(tool *mcp.Tool) any { return tool.InputSchema }
	output := func(tool *mcp.Tool) any { return tool.OutputSchema }
	for _, c := range []struct {
		tool   string
		schema func(*mcp.Tool) any
		path   string
		want   string
	}{
		{engineeringPlan, output, "ship", "The ship the plan is for: the ship of ship_id, or else the ship the player flies. " +
			"Given when ship_id was given or an entry names a fitted_module; a plan of module_kind entries alone uses no ship. " +
			"Without ship_id it holds type and id alone. Absent and listed in not_known when the ship is not known."},
		{engineeringPlan, output, "ship.type", shipType},
		{engineeringPlan, output, "ship.type_code", "The game's code of the ship's type. Given only with ship_id."},
		{engineeringPlan, output, "ship.name", "The ship's name, as the player named it. Given only with ship_id. " +
			"With ship_id, absent when the player has not named the ship, and then not listed in not_known; " +
			"absent and listed in not_known when the journal has not given it."},
		{engineeringPlan, output, "ship.ident", "The ship's ident: the player's own, or the one the game gave the ship. Given only with ship_id. " +
			"With ship_id, absent and listed in not_known when the journal has not given it."},
		{engineeringPlan, output, "ship.id", shipID},
		{engineeringPlan, input, "ship_id", "The id of one of the player's ships, as stored_ships gives it in id and in flying.id, to plan for that ship in place of the ship the player flies: " +
			"every fitted_module of the plan is then a module of that ship, as the game last wrote its loadout, with every change the journal logged while it was flown since. " +
			"The ship of the answer then has its name and ident too, and the answer gives loadout_as_of, when that loadout is known, and ship_in_storage for a ship in storage. " +
			"The materials and the ranks with the engineers are the player's, whatever the ship. " +
			"An id that is not one of the player's ships, such as that of a ship that was sold, is refused, " +
			"and so is an id the server cannot place for want of the game's list of stored ships. Leave it out for the ship flown: 0 is a ship's id."},
		{materialTrade, output, "ship", "The ship whose fitted modules the plan names, by type and id: the ship the player flies. " +
			"Given only when an entry of plan names a fitted_module; absent and listed in not_known when the ship is not known."},
		{materialTrade, output, "ship.type", shipType},
		{materialTrade, output, "ship.id", shipID},
		{materialTrade, output, "options_ruled_out_by_plan", "How many more materials could pay but for plan: the player holds enough of each for one batch or more, " +
			"and what the plan needs of it leaves too little. Such a material is in no option and not in options_left_out. Present only above 0."},
		{shipCargo, output, "ship", "The ship whose hold this is, by type and id: the ship the player flies, " +
			"which stays the ship while the player is on foot, in the SRV, in a taxi or in a fighter. Absent and listed in not_known when it is not known."},
		{shipCargo, output, "ship.type", shipType},
		{shipCargo, output, "ship.id", shipID},
		{exobiologyLog, output, "removed_by_deaths", "What the server took out of the log for a death, by its own assumption that a death loses unsold data: " +
			"the analysed species not yet sold, on the bodies that system and bodies keep, on every page and whatever unsold_only. " +
			"One that was sold later after all is counted in unmatched_sales too. Samples of a species not yet analysed are taken out as well and not counted. " +
			"Absent when no death took out an analysed species on those bodies, and when the log is not known."},
		{exobiologyLog, output, "removed_by_deaths.species", "How many analysed species were taken out."},
		{exobiologyLog, output, "removed_by_deaths.base_value_cr", "Their base values added up, of those with one, in credits, with no bonus."},
		{exobiologyLog, output, "removed_by_deaths.values_not_known", "How many of them have no base value, the table lacking their species. Present only above 0."},
		{exobiologyLog, output, "removed_by_deaths.values_unsure", "How many of the values added are ones the sources dispute. Present only above 0."},
		{exobiologyLog, output, "removed_by_deaths.last_death_at", "The time of the last death that took one of them out, in UTC, RFC 3339."},
		{storedModules, output, "left_out_not_known", "How many stored modules, on every page, were left out because the server does not know what a filter asks about, " +
			"and nothing it knows of them rules them out: they may be what was asked for. " +
			"It does not know the rating of most weapons, the class and the rating of a few modules such as a docking computer, Supercruise Assist or the Detailed Surface Scanner, " +
			"or what a module its tables lack is. Present only above 0; a call without the filters lists them."},
		{storedModules, input, "class", "Only the modules of this class: the number of their size, 0 for a utility. " +
			"One whose class the server does not know, such as a docking computer or Supercruise Assist, is left out; " +
			"left_out_not_known counts it unless another filter rules it out. Any class when absent."},
		{storedModules, input, "rating", "Only the modules of this rating letter, A being the best. " +
			"One whose rating the server does not know, such as most weapons or a docking computer, is left out; " +
			"left_out_not_known counts it unless another filter rules it out. Any rating when absent."},
		{materials, output, "left_out_not_known", "How many materials were left out because the server does not know what category, grade or at_cap_only asks about, " +
			"and nothing it knows of them rules them out: they may be what was asked for. " +
			"It does not know the cap of a material whose grade is in doubt, or the category, grade and cap of one its table lacks. " +
			"Present only above 0; a call without those three lists them."},
		{materials, input, "category", "Only materials of this category. One the server's table lacks is left out; left_out_not_known counts it unless another filter rules it out."},
		{materials, input, "grade", "Only materials of this grade, as the server's table gives it, a grade in doubt too. " +
			"One the table lacks is left out; left_out_not_known counts it unless another filter rules it out."},
		{materials, input, "at_cap_only", "Only materials the player can hold no more of. " +
			"One the player holds whose cap the server does not know is left out; left_out_not_known counts it unless another filter rules it out."},
		{plottedRoute, output, "player_system", "The system the player is in, as the journal last gave it, " +
			"which jumps_left, distance_left_ly and scoopable_stops_left are counted from when it is on the route. " +
			"Given when a route is plotted; absent and listed in not_known when the system is not known."},
		{plottedRoute, output, "on_route", "Whether the system the player is in is a stop of the route. False when the route was plotted from elsewhere. Absent when that system is not known."},
		{plottedRoute, output, "scoopable_stops_left", "How many of the stops ahead have a star a ship can scoop fuel from: of the stops after the player's system, " +
			"or of the whole route when the player is not on it or their system is not known."},
		{plottedRoute, output, "stops", "One page of the stops ahead, in the route's order: the stops after the player's system, " +
			"or the whole route when the player is not on it or their system is not known. Empty when there is no route."},
		{engineers, output, "offers_read_as", "With offers: the kind of module offers was read as, by its English name. If that is not what the user meant, call again with the kind's full name."},
		{engineers, input, "offers", "A kind of module, such as frame shift drive or shield booster, matched loosely: only the engineers who work on it, each with the highest grade they offer on it. " +
			"The word must name one kind: one several kinds share, such as limpet controller, is refused with the kinds it names. offers_read_as says which kind it was read as."},
	} {
		t.Run(c.tool+"/"+c.path, func(t *testing.T) {
			if got := schemaTextAt(t, c.schema(listedTool(t, cs, c.tool)), strings.Split(c.path, ".")...); got != c.want {
				t.Errorf("the text is %q\nwant        %q", got, c.want)
			}
		})
	}
	t.Run("plotted_route/description", func(t *testing.T) {
		d := listedTool(t, cs, plottedRoute).Description
		if want := " Jumps left are counted from the system the player is in, which player_system names. When that system is not on the route, "; strings.Count(d, want) != 1 {
			t.Errorf("the description does not hold %q once: %q", want, d)
		}
	})
}

// TestExobiologyLogNeverSaysTheGameRemovedData checks that no text of
// exobiology_log, and nothing of an answer that gives removed_by_deaths, says
// that the game removed data or that the player lost it as a fact: that a
// death loses unsold data is the server's own assumption.
func TestExobiologyLogNeverSaysTheGameRemovedData(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{})
	texts := listedTexts(t, listedTool(t, cs, exobiologyLog))
	v := exoView(theExoBodies()...)
	v.Exobiology.RemovedByDeaths = removedTwo()
	answer, _ := exoAnswer(t, v, map[string]any{})
	for _, text := range append(texts, answer) {
		for _, said := range []string{
			"the game remove", "the game took", "the game takes", "the game take", "the game lost", "the game loses", "the game clear", "the game delete", "the game drop",
			"removed by the game", "taken out by the game", "the player lost", "the player loses", "the player has lost", "you lost", "was lost", "were lost", "is lost", "are lost",
		} {
			if strings.Contains(strings.ToLower(text), said) {
				t.Errorf("a text says %q: %s", said, text)
			}
		}
	}
	// What the server took out is said to be its own doing, by its own
	// assumption, where the figures are described and in the description.
	b, err := json.Marshal(listedTool(t, cs, exobiologyLog))
	if err != nil {
		t.Fatalf("marshal tool: %v", err)
	}
	for _, want := range []string{"What the server took out of the log for a death, by its own assumption", "that is the server's assumption, and such species leave the log; removed_by_deaths counts the analysed ones."} {
		if !strings.Contains(string(b), want) {
			t.Errorf("no text says %q", want)
		}
	}
}
