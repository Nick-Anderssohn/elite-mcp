package spansh

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// The states of a plot in Spansh's answer. No other has been seen.
const (
	stateUnstarted = "unstarted"
	stateStarted   = "started"
	stateCompleted = "completed"
)

// plotAnswer is the answer to a question after a plot. A plot that has not
// ended has no result.
type plotAnswer struct {
	State      string          `json:"state"`
	Parameters json.RawMessage `json:"parameters"`
	Result     json.RawMessage `json:"result"`
	UpdatedAt  string          `json:"updated_at"` // UTC, with no zone; when a finished plot ended
}

// plotResult is the result of a plot that has ended. Incomplete is given only
// when no route was found; Jumps then holds a partial route, of any length.
type plotResult struct {
	Incomplete *yesNo          `json:"incomplete"`
	Reason     string          `json:"reason"`
	Jumps      json.RawMessage `json:"jumps"`
}

// plotJump is one system of a route. A pointer is a key every jump must have.
type plotJump struct {
	ID64      *id64    `json:"id64"`
	Name      *string  `json:"name"`
	X         float64  `json:"x"`
	Y         float64  `json:"y"`
	Z         float64  `json:"z"`
	Distance  *float64 `json:"distance"`  // of the jump that arrived here
	FuelUsed  *float64 `json:"fuel_used"` // by that jump
	ToEnd     *float64 `json:"distance_to_destination"`
	FuelLeft  *float64 `json:"fuel_in_tank"` // after arriving and refuelling
	Scoopable *yesNo   `json:"is_scoopable"`
	// What to do here before the next jump.
	Refuel  *yesNo `json:"must_refuel"`
	Neutron *yesNo `json:"has_neutron"`
	Inject  *yesNo `json:"must_inject"`
}

// plotParameters is the echo of what a plot was asked with. Every key is one
// it must have. max_time is not echoed.
type plotParameters struct {
	Source         *plotEnd `json:"source_system"`
	Destination    *plotEnd `json:"destination_system"`
	BaseMass       *float64 `json:"base_mass"` // the unladen mass and the second tank
	InternalTank   *float64 `json:"internal_tank_size"`
	TankSize       *float64 `json:"tank_size"`
	OptimalMass    *float64 `json:"optimal_mass"`
	MaxFuelPerJump *float64 `json:"max_fuel_per_jump"`
	FuelPower      *float64 `json:"fuel_power"`
	FuelMultiplier *float64 `json:"fuel_multiplier"`
	RangeBoost     *float64 `json:"range_boost"`
	NeutronFactor  *float64 `json:"supercharge_multiplier"`
	Cargo          *float64 `json:"cargo"`

	UseNeutron       *yesNo   `json:"use_supercharge"`
	Supercharged     *yesNo   `json:"is_supercharged"`
	NoSecondary      *yesNo   `json:"exclude_secondary"`
	RefuelEvery      *yesNo   `json:"refuel_every_scoopable"`
	Algorithm        *string  `json:"algorithm"`
	ReserveSize      *float64 `json:"reserve_size"`
	Inject           *yesNo   `json:"use_injections"`
	InjectIfRequired *yesNo   `json:"use_injections_when_required"`
	InjectStrength   *float64 `json:"injection_multiplier"`
}

// yesNo is a yes or no as the plotter writes one: true and false, or a number,
// 0 for no.
type yesNo bool

func (f *yesNo) UnmarshalJSON(data []byte) error {
	var yes bool
	if json.Unmarshal(data, &yes) == nil {
		*f = yesNo(yes)
		return nil
	}
	var n float64
	if json.Unmarshal(data, &n) != nil {
		return errors.New("neither true, false nor a number")
	}
	*f = n != 0
	return nil
}

// id64 is a system's id, which the plotter writes as a string of digits. 0 is
// no system's.
type id64 uint64

func (id *id64) UnmarshalJSON(data []byte) error {
	n, err := strconv.ParseUint(strings.Trim(string(data), `"`), 10, 64)
	if err != nil || n == 0 {
		return errors.New("not the id of a system")
	}
	*id = id64(n)
	return nil
}

// plotEnd is an end of the route in the echo: an object, or its id alone.
type plotEnd search.System

func (e *plotEnd) UnmarshalJSON(data []byte) error {
	var id id64
	if json.Unmarshal(data, &id) == nil {
		*e = plotEnd{ID: uint64(id)}
		return nil
	}
	var end struct {
		ID64 *id64   `json:"id64"`
		Name string  `json:"name"`
		X    float64 `json:"x"`
		Y    float64 `json:"y"`
		Z    float64 `json:"z"`
	}
	if err := json.Unmarshal(data, &end); err != nil {
		return err
	}
	if end.ID64 == nil {
		return errors.New("a system without an id")
	}
	*e = plotEnd{ID: uint64(*end.ID64), Name: end.Name, X: end.X, Y: end.Y, Z: end.Z}
	return nil
}

// missingKey returns the JSON key of the first pointer in row, a struct, that
// is nil, or "": the answer lacked it, or gave null.
func missingKey(row any) string {
	v := reflect.ValueOf(row)
	for i := range v.NumField() {
		if f := v.Field(i); f.Kind() == reflect.Pointer && f.IsNil() {
			return v.Type().Field(i).Tag.Get("json")
		}
	}
	return ""
}

// decodeRoutePlot decodes the answer to a question after a plot. An answer
// that cannot be read is a *search.SourceContractError, inside a
// *search.UnreadablePlotError when the answer says that the plot has ended. Its
// detail holds no system, figure or id.
//
// Whether the plot found a route is read before its jumps and its echo are: of
// a plot without one, the jumps are never decoded. The echo of a plot that
// found none, or still runs, is left out when it cannot be read.
func decodeRoutePlot(data []byte) (search.RoutePlot, error) {
	var answer plotAnswer
	if err := json.Unmarshal(data, &answer); err != nil {
		broken := contractError("the answer on a route plot does not decode", err)
		// A key of another shape than expected leaves the state readable.
		if answer.State == stateCompleted {
			return search.RoutePlot{}, &search.UnreadablePlotError{Err: broken}
		}
		return search.RoutePlot{}, broken
	}
	echo, echoErr := decodeEcho(answer.Parameters)
	switch answer.State {
	case stateUnstarted, stateStarted:
		return search.RoutePlot{State: search.PlotRunning, Request: echo}, nil
	case stateCompleted:
		p, err := decodeEndedPlot(answer, echo, echoErr)
		if err != nil {
			return search.RoutePlot{}, &search.UnreadablePlotError{Err: err}
		}
		return p, nil
	default:
		return search.RoutePlot{}, contractError(fmt.Sprintf("a route plot is in the state %q, which is not known", answer.State), nil)
	}
}

// decodeEndedPlot reads the answer on a plot that has ended. echo and echoErr
// are what decodeEcho gave for its parameters.
func decodeEndedPlot(answer plotAnswer, echo search.RouteRequest, echoErr error) (search.RoutePlot, error) {
	if isNull(answer.Result) {
		return search.RoutePlot{}, contractError("a finished route plot has no result", nil)
	}
	var result plotResult
	if err := json.Unmarshal(answer.Result, &result); err != nil {
		return search.RoutePlot{}, contractError("the result of a route plot does not decode", err)
	}
	if result.Incomplete != nil && bool(*result.Incomplete) {
		return search.RoutePlot{State: search.PlotNoRoute, Request: echo, Reason: result.Reason}, nil
	}
	if echoErr != nil {
		return search.RoutePlot{}, contractError("the parameters of a finished route plot cannot be read", echoErr)
	}
	stops, err := decodeJumps(result.Jumps)
	if err != nil {
		return search.RoutePlot{}, contractError("the jumps of a finished route plot cannot be read", err)
	}
	ended, err := time.Parse(plotTime, strings.TrimSuffix(answer.UpdatedAt, "Z"))
	if err != nil {
		return search.RoutePlot{}, contractError("a finished route plot does not say when it ended", err)
	}
	return search.RoutePlot{State: search.PlotFound, Request: echo, Stops: stops, EndedAt: ended}, nil
}

// plotTime is how the plotter writes a time, which is UTC.
const plotTime = "2006-01-02T15:04:05"

// decodeJumps decodes the systems of a finished route, the start first.
func decodeJumps(data json.RawMessage) ([]search.RouteStop, error) {
	if isNull(data) {
		return nil, errors.New("there are none")
	}
	var jumps []plotJump
	if err := json.Unmarshal(data, &jumps); err != nil {
		return nil, err
	}
	if len(jumps) == 0 {
		return nil, errors.New("there are none")
	}
	stops := make([]search.RouteStop, len(jumps))
	for i, j := range jumps {
		if key := missingKey(j); key != "" {
			return nil, fmt.Errorf("entry %d has no %s", i, key)
		}
		if *j.Name == "" {
			return nil, fmt.Errorf("entry %d has an empty name", i)
		}
		scoopable := bool(*j.Scoopable)
		stops[i] = search.RouteStop{
			System:          search.System{ID: uint64(*j.ID64), Name: *j.Name, X: j.X, Y: j.Y, Z: j.Z},
			JumpLY:          *j.Distance,
			FuelUsed:        *j.FuelUsed,
			FuelLeft:        *j.FuelLeft,
			ToDestinationLY: *j.ToEnd,
			Scoopable:       &scoopable,
			Refuel:          bool(*j.Refuel),
			Supercharge:     bool(*j.Neutron),
			Inject:          bool(*j.Inject),
		}
	}
	return stops, nil
}

// decodeEcho reads the parameters of a plot as the request they echo. It
// gives the whole request, or an error and the zero value.
func decodeEcho(data json.RawMessage) (search.RouteRequest, error) {
	if isNull(data) {
		return search.RouteRequest{}, errors.New("there are none")
	}
	var p plotParameters
	if err := json.Unmarshal(data, &p); err != nil {
		return search.RouteRequest{}, err
	}
	if key := missingKey(p); key != "" {
		return search.RouteRequest{}, fmt.Errorf("there is no %s", key)
	}
	cargo, ok := wholeTonnes(*p.Cargo)
	if !ok {
		return search.RouteRequest{}, errors.New("cargo is not a whole number")
	}
	minFuel, ok := wholeTonnes(*p.ReserveSize)
	if !ok {
		return search.RouteRequest{}, errors.New("reserve_size is not a whole number")
	}
	style, ok := routeStylesByName[*p.Algorithm]
	if !ok {
		return search.RouteRequest{}, errors.New("algorithm is not a known style")
	}
	injections, grade, err := p.injections()
	if err != nil {
		return search.RouteRequest{}, err
	}
	return search.RouteRequest{
		From: search.System(*p.Source),
		To:   search.System(*p.Destination),
		Settings: search.RouteSettings{
			UseNeutronStars:      bool(*p.UseNeutron),
			RefuelEveryScoopable: bool(*p.RefuelEvery),
			MinFuelLeft:          minFuel,
			Injections:           injections,
			InjectionGrade:       grade,
			AlreadySupercharged:  bool(*p.Supercharged),
			IgnoreSecondaryStars: bool(*p.NoSecondary),
			Style:                style,
		},
		Figures: search.RouteFigures{
			UnladenMass:    *p.BaseMass - *p.InternalTank,
			MainTank:       *p.TankSize,
			OptimalMass:    *p.OptimalMass,
			MaxFuelPerJump: *p.MaxFuelPerJump,
			FuelPower:      *p.FuelPower,
			FuelMultiplier: *p.FuelMultiplier,
			BoosterBonus:   *p.RangeBoost,
			NeutronFactor:  *p.NeutronFactor,
			Cargo:          cargo,
		},
	}, nil
}

// injections reads the use and the grade of a plot's injections. Without them
// their strength says nothing, and is not read.
func (p plotParameters) injections() (search.FSDInjections, search.InjectionGrade, error) {
	use := search.InjectionsAlways
	switch always, ifRequired := bool(*p.Inject), bool(*p.InjectIfRequired); {
	case always && ifRequired:
		return "", "", errors.New("injections are used always and only when required")
	case ifRequired:
		use = search.InjectionsWhenRequired
	case !always:
		return search.InjectionsNone, "", nil
	}
	for grade, strength := range injectionStrengths {
		if strength == *p.InjectStrength {
			return use, grade, nil
		}
	}
	return "", "", errors.New("injection_multiplier is of no known grade")
}

// wholeTonnes returns v as a whole number; ok is false when it is none, or is
// too large for a ship.
func wholeTonnes(v float64) (n int, ok bool) {
	if v != math.Trunc(v) || math.Abs(v) > math.MaxInt32 {
		return 0, false
	}
	return int(v), true
}
