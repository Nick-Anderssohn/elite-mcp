package searchtools

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// This file holds the text of every refusal and failure of plan_route, and
// what the log gets of each. No figure, system or plot id of a call may reach
// the log, and an error's own text can quote any of them, so what is logged
// here is the kind of an error and never its detail.

// newRouteNeedsText is the text of a call for a new route that lacks what one
// needs: the choice on neutron stars, the destination, or both.
func newRouteNeedsText(noChoice, noEnd bool) string {
	var needs []string
	if noChoice {
		needs = append(needs, useNeutronStarsArg+", whether the route may fly the ship into the jets of neutron stars to boost its jumps: "+
			"the server never picks for the player, so ask the user when they have not said")
	}
	if noEnd {
		needs = append(needs, toSystemArg+", the system to go to")
	}
	return "No route was asked for. A new route needs " + strings.Join(needs, "; and ") + ". " +
		"To collect a route asked for before, give its " + plotIDArg + " alone."
}

// besidePlotIDText is the text of a call that gives plot_id and arguments of a
// new route.
func besidePlotIDText(given []string) string {
	return fmt.Sprintf("%s collects a route that was asked for before, as it was asked for, so nothing can be changed with it, and the call gives %s too. "+
		"Leave %s out to collect that route; leave %s out to ask for a new one.",
		plotIDArg, listed(given, "and"), them(given), plotIDArg)
}

// them is how a text speaks again of names it has listed.
func them(names []string) string {
	if len(names) == 1 {
		return names[0]
	}
	return "them"
}

// listed writes names as a text lists them: "a", "a and b", "a, b and c".
func listed(names []string, last string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	end := len(names) - 1
	return strings.Join(names[:end], ", ") + " " + last + " " + names[end]
}

// driveFigures are the figures a drive of the table gives, and so what naming
// one fills.
var driveFigures = []search.ShipFigure{
	search.FigureFuelPower, search.FigureFuelMultiplier, search.FigureMaxFuelPerJump, search.FigureNeutronFactor,
}

// unknownDriveText is the text of a drive the server's table does not have,
// with the names to offer.
func unknownDriveText(name string, offer []string) string {
	text := fmt.Sprintf("The server's table has no frame shift drive %q, so no route was asked for. ", name)
	if len(offer) > 0 {
		text += "It has these: " + quoteAll(offer) + ". "
	}
	return text + "A drive is named by its class, rating and model, such as 5A or 5A SCO. Call again with the name the user meant as " + driveArg + ", " +
		"or leave it out and give fuel_power, fuel_multiplier and max_fuel_per_jump_t."
}

// figureReasonWhy says why a figure of the ship is not known, for each reason
// the domain has: the words after "because". A test walks the domain's list.
var figureReasonWhy = map[search.FigureReason]string{
	search.ReasonNoLoadout:           "no journal file on this PC holds the ship's loadout",
	search.ReasonNoLoadoutInLookBack: "none of the recent journal files the server reads holds the ship's loadout",
	search.ReasonNotWrittenYet:       "the game has not written it for this ship yet",
	search.ReasonChangedSinceLoadout: "the frame shift drive changed after the game last wrote the ship's loadout, " +
		"and the game writes the next one when the player leaves outfitting, boards the ship or logs in aboard it",
	search.ReasonNotGivenByLoadout: "the loadout the game wrote does not give it",
	search.ReasonNotInTable:        "the server's tables lack the module it belongs to",
	search.ReasonShipNotFlown:      "the game's journal files do not follow the hold of a ship the player does not fly",
	search.ReasonNoShipRead:        "no ship of the player's was read",
	search.ReasonAnotherDrive:      "what is known of the ship is of its own drive, and the call asks for another one",
}

// missingItem is one thing the user can give for figures that are missing, and
// why the ship did not give them.
type missingItem struct {
	give   string
	reason search.FigureReason
}

// missingItems says what to give for the missing figures of faults: the
// drive, once, for all of those a drive of the table fills, with the arguments
// that stand in for it, and the argument of each other one.
func missingItems(faults []search.ShipFault) []missingItem {
	var items []missingItem
	ofDrive, driveAt := []string(nil), -1
	for _, f := range faults {
		if f.Kind != search.ShipFaultMissing {
			continue
		}
		figure := f.Figures[0]
		if !slices.Contains(driveFigures, figure) {
			items = append(items, missingItem{give: routeFigureArgs[figure], reason: f.Reason})
			continue
		}
		if driveAt < 0 {
			driveAt = len(items)
			items = append(items, missingItem{reason: f.Reason})
		}
		ofDrive = append(ofDrive, routeFigureArgs[figure])
	}
	if driveAt >= 0 {
		items[driveAt].give = driveArg + " (or, in its place, " + listed(ofDrive, "and") + ")"
	}
	return items
}

// missingFiguresText is the text of a ship that was read, or of none, that
// does not give every figure a route needs: what to give, and why the ship did
// not give it. No figure is guessed, and the text says so, since a route
// plotted on one can strand the player.
func missingFiguresText(faults []search.ShipFault) string {
	var reasons []search.FigureReason
	gives := map[search.FigureReason][]string{}
	for _, item := range missingItems(faults) {
		if _, ok := gives[item.reason]; !ok {
			reasons = append(reasons, item.reason)
		}
		gives[item.reason] = append(gives[item.reason], item.give)
	}
	parts := make([]string, len(reasons))
	for i, r := range reasons {
		why, ok := figureReasonWhy[r]
		if !ok {
			why = "the server does not know it"
		}
		parts[i] = listed(gives[r], "and") + ", because " + why
	}
	return "No route was asked for: figures of the ship are missing, and the server guesses none. Missing are " +
		strings.Join(parts, "; and ") + ". Ask the user for what is missing, and call again with it added."
}

// noShipText is the text of a call that needs the player's ship when it cannot
// be read: why, and what the call must give to do without. byID says that the
// call named the ship, which it then must not.
func noShipText(why string, faults []search.ShipFault, byID bool) string {
	text := "No route was asked for: the server cannot read the player's ship: " + why + " "
	items := missingItems(faults)
	if len(items) == 0 {
		return text + "The call gives every figure a route needs, so leave " + shipIDArg + " out and call again."
	}
	gives := make([]string, len(items))
	for i, item := range items {
		gives[i] = item.give
	}
	again := "with them added; "
	if byID {
		again = "with them added and without " + shipIDArg + "; "
	}
	return text + "The route can be plotted without it when the call gives the ship's figures. Missing are " + listed(gives, "and") + ". " +
		"Ask the user for them, and call again " + again +
		"guardian_booster_ly left out then counts as no booster, and cargo_t left out as an empty hold."
}

// shipFaultText is the text of a ship the domain cannot complete. id is the
// ship_id of the call, nil for none.
func shipFaultText(e *search.RouteShipError, id *uint64) string {
	ship := shipIDArg
	if id != nil {
		ship = fmt.Sprintf("%s %d", shipIDArg, *id)
	}
	f := e.Faults[0]
	switch f.Kind {
	case search.ShipFaultMissing:
		return missingFiguresText(e.Faults)
	case search.ShipFaultNotThePlayers:
		return fmt.Sprintf("No ship of the player's has the %s, so no route was asked for: it is not the ship they fly, and not one of their stored ships. "+
			"A ship that was sold is no longer theirs. Call stored_ships for the ids, and call again with one of them, "+
			"or without %s for the ship the player flies.", ship, shipIDArg)
	case search.ShipFaultCannotBeTold:
		return fmt.Sprintf("The server cannot tell whether the %s is a ship of the player's, so no route was asked for: "+
			"the journal files it reads do not hold both the ship they fly and the game's list of their stored ships. "+
			"The game writes that list when the player opens the shipyard at any station. "+
			"Call again without %s for the ship the player flies, or with the ship's figures in its place.", ship, shipIDArg)
	case search.ShipFaultRangeAndOptimalMass:
		return "max_jump_range_ly and optimal_mass_t set the same thing, how far the ship jumps, and the call gives both, so no route was asked for. " +
			"Leave one of them out and call again."
	case search.ShipFaultRangeWithinBooster:
		return fmt.Sprintf("max_jump_range_ly is not above the %v light years the ship's Guardian booster adds by itself, so no ship has that range and no route was asked for. "+
			"max_jump_range_ly counts the booster: check it with the user, or give guardian_booster_ly, 0 for none, and call again.", withoutNoise(f.Value))
	}
	// A figure outside its limits, which the schema refuses first.
	names := make([]string, len(e.Faults))
	for i, fault := range e.Faults {
		words := make([]string, len(fault.Figures))
		for j, figure := range fault.Figures {
			words[j] = routeFigureArgs[figure]
		}
		names[i] = strings.Join(words, " and ")
	}
	return "No route was asked for: outside the limits the tool's input schema gives are " + listed(names, "and") + ". Correct them and call again."
}

// The causes the log gets, each a kind and nothing of the call.
const (
	routeDetailLeftOut = "the detail is left out, as it can quote a system, a figure or a plot id"
	brokenRouteCause   = "the source's answer broke its contract, on a call for a route; " + routeDetailLeftOut
)

// unexpectedRouteError is what the log gets of an error no text is written for.
func unexpectedRouteError(err error) error {
	return fmt.Errorf("an unexpected error (%T), on a call for a route; %s", err, routeDetailLeftOut)
}

// routeToolError turns an error of the domain into the error the model reads,
// and decides what the log gets, for a route that started from from, the zero
// value for a call that read no start, and for the ship id names, nil for none.
// Every text about a plot Spansh gave an id for holds the id, so an accepted
// plot can always be collected.
func routeToolError(err error, from start, id *uint64) error {
	var (
		plot     *search.PlotError
		busy     *search.RouteBusyError
		begun    *search.RouteStartError
		ship     *search.RouteShipError
		minFuel  *search.MinFuelError
		same     *search.SameSystemError
		invalid  *search.InvalidQueryError
		unknown  *search.UnknownSystemError
		unavail  *search.SourceUnavailableError
		contract *search.SourceContractError
	)
	switch {
	case errors.As(err, &plot):
		return plotToolError(plot)
	case errors.As(err, &busy):
		return toolkit.UserError(busyText(busy))
	case errors.As(err, &begun):
		return toolkit.UserErrorWithCause(startText(begun), startCause(begun))
	case errors.As(err, &ship):
		return toolkit.UserError(shipFaultText(ship, id))
	case errors.As(err, &minFuel):
		return toolkit.UserError(fmt.Sprintf("%s is %d, and the ship's main tank holds %v t, so no fuel would be left to jump with and no route was asked for. "+
			"Give a %s below the size of the tank, or leave it out, and call again.",
			minFuelLeftArg, minFuel.MinFuelLeft, withoutNoise(minFuel.MainTank), minFuelLeftArg))
	case errors.As(err, &same):
		return toolkit.UserError(sameSystemText(same, from))
	case errors.As(err, &invalid):
		return toolkit.UserError(invalidRouteText(invalid))
	case errors.As(err, &unknown):
		if from.fromPlayer && unknown.Field == from.arg.field {
			return toolkit.UserError(unknownPlayerSystemText(unknown, from.arg))
		}
		return toolkit.UserError(unknownSystemText(unknown, routeQueryFields))
	case errors.As(err, &unavail):
		// Only the lookup of a system: the start of a plot and every
		// question after one have errors of their own.
		if !unavail.RetryLater {
			return toolkit.UserError(sourceName + "'s answer was too large to read when the systems were looked up, so no route was asked for. " +
				"Check the names of the two systems with the user.")
		}
		return toolkit.UserError(sourceName + " could not be reached, or is limiting requests, when the systems were looked up, so no route was asked for. Try again shortly.")
	case errors.As(err, &contract):
		return toolkit.UserErrorWithCause(contractText, errors.New(brokenRouteCause))
	}
	return unexpectedRouteError(err)
}

// invalidRouteText is the text of a query the domain refuses. Two of its rules
// need words of their own, since the argument the call lacks can be there with
// a value that does not go with the other.
func invalidRouteText(e *search.InvalidQueryError) string {
	if e.Problem == search.ProblemNeedsOther {
		switch e.Field {
		case "InjectionGrade":
			return injectionGradeArg + " is the grade of the FSD injections of a route, and this call asks for a route with none. " +
				"Set " + injectionsArg + " to when_required or always, or leave " + injectionGradeArg + " out, and call again."
		case "AlreadySupercharged":
			return alreadySuperchargedArg + " makes the first jump a boosted one, and " + useNeutronStarsArg + " false asks for a route with no boost. " +
				"Leave " + alreadySuperchargedArg + " out, or, if the user wants boosts, set " + useNeutronStarsArg + " to true, and call again."
		}
	}
	return invalidQueryText(e, routeQueryFields)
}

// sameSystemText is the text of a route whose two ends are one system.
func sameSystemText(e *search.SameSystemError, from start) string {
	if from.fromPlayer {
		return fmt.Sprintf("The player is in %q already, as read from the game's journal, and %s names the same system, so there is no route to plot. "+
			"Name another system to go to, or name in %s the system to start from.", e.Name, toSystemArg, from.arg.prop)
	}
	return fmt.Sprintf("%s and %s are both %q, so there is no route to plot. Name two different systems and call again.",
		fromArg.prop, toSystemArg, e.Name)
}

// betweenEnds writes the two ends of a route, with a space before it, or
// nothing when they are not known.
func betweenEnds(from, to string) string {
	if from == "" || to == "" {
		return ""
	}
	return fmt.Sprintf(" from %q to %q", from, to)
}

// busyText is the text of a route that is held back because one is plotted at
// a time.
func busyText(e *search.RouteBusyError) string {
	const oneAtATime = "This server asks " + sourceName + " for one route at a time, and nothing was started. "
	ends := betweenEnds(e.From, e.To)
	switch e.Reason {
	case search.BusyRunning:
		return fmt.Sprintf("Another route%s is still being plotted, with the plot_id %q. ", ends, e.PlotID) + oneAtATime +
			"Collect that one first, by a call with its plot_id alone, and then ask for this one again."
	case search.BusyLost:
		return fmt.Sprintf("The answer to an earlier call for another route%s was lost, and %s may be plotting it. ", ends, sourceName) + oneAtATime +
			"Make that earlier call again, which gives the same plot, or ask for this route again in five minutes."
	}
	return fmt.Sprintf("A route%s is just being asked for, and has no plot_id yet. ", ends) + oneAtATime +
		"Try again in a few seconds."
}

// statusLimited is the HTTP status by which the source says it is limiting
// requests.
const statusLimited = 429

// startText is the text of a start that gave no plot. Only a lost answer
// leaves open whether a plot runs.
func startText(e *search.RouteStartError) string {
	switch {
	case e.Problem == search.StartNeverLeft:
		return sourceName + " could not be reached, and nothing is being plotted. Try again shortly."
	case e.Problem == search.StartRefused && e.Status == statusLimited:
		return fmt.Sprintf("%s is limiting requests (HTTP status %d), and nothing is being plotted. Try again shortly.", sourceName, e.Status)
	case e.Problem == search.StartRefused:
		return fmt.Sprintf("%s refused to plot this route, with HTTP status %d, and nothing is being plotted. "+
			"Check the ship's figures and the settings with the user before calling again.", sourceName, e.Status)
	}
	return sourceName + "'s answer to the request for this route was lost, so " + sourceName + " may be plotting it. " +
		"Make the same call again, which gives the same plot. For five minutes a call for any other route is refused."
}

// startCause is what the log gets of a start that gave no plot.
func startCause(e *search.RouteStartError) error {
	if e.Status != 0 {
		return fmt.Errorf("no route plot was started: %s with HTTP status %d; %s", e.Problem, e.Status, routeDetailLeftOut)
	}
	return fmt.Errorf("no route plot was started: %s; %s", e.Problem, routeDetailLeftOut)
}

// plotToolError words an error about a plot the source gave an id for. Every
// text holds the id.
func plotToolError(e *search.PlotError) error {
	var (
		noRoute  *search.NoRouteError
		unavail  *search.SourceUnavailableError
		contract *search.SourceContractError
	)
	switch {
	case errors.Is(e.Err, search.ErrNoSuchPlot):
		return toolkit.UserError(fmt.Sprintf("%s knows no route of the plot_id %q. Check the id against the answer that gave it, or ask for the route again.",
			sourceName, e.PlotID))
	case errors.As(e.Err, &noRoute):
		return toolkit.UserError(noRouteText(noRoute, e.PlotID))
	case errors.As(e.Err, &unavail):
		if unavail.RetryLater {
			return toolkit.UserError(fmt.Sprintf("%s could not be reached, or is limiting requests, when it was asked after this route. "+
				"The plot_id %q stays good: try again with it shortly.", sourceName, e.PlotID))
		}
		return toolkit.UserError(fmt.Sprintf("%s's answer on the route of the plot_id %q was too large to read, so nothing is shown. "+
			"Asking for it again gives the same answer; a route with fewer jumps may be read.", sourceName, e.PlotID))
	case errors.As(e.Err, &contract):
		return toolkit.UserErrorWithCause(fmt.Sprintf("%s The route's plot_id is %q.", contractText, e.PlotID), errors.New(brokenRouteCause))
	}
	return toolkit.UserErrorWithCause(fmt.Sprintf("The server hit an unexpected problem with this route and could not answer. "+
		"The plot_id %q stays good: call again with it alone to collect the route.", e.PlotID), unexpectedRouteError(e.Err))
}

// noRouteText is the text of a plot that ended without a route. It says
// nothing of how far the source got.
func noRouteText(e *search.NoRouteError, plotID string) string {
	text := fmt.Sprintf("%s found no route%s", sourceName, betweenEnds(e.From, e.To))
	if reason := strings.TrimSpace(e.Reason); reason != "" {
		text += fmt.Sprintf(", and gives as its reason: %q", reason)
	}
	return text + fmt.Sprintf(". The plot %q has ended, so another route can be asked for: "+
		"another %s, or a ship with a longer jump range, may find one.", plotID, routeStyleArg)
}
