package commander

import (
	"slices"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The loadout of each ship, and the rules that keep it between the game's
// own loadout lines. Each rule is a row of docs/plan-milestone-2.md (in git at 2ee39ee), section
// 5.4 ("The ship and its loadout"):
//
//   - A loadout is kept under its ship's id, for each commander, and served
//     only while that is the current ship. A ship switched to whose loadout
//     no line has given is "not written yet" until its line arrives; the
//     loadout of a ship left is kept, and served again on a switch back.
//   - An engineering roll is applied to the module in its slot: blueprint,
//     grade, progress, experimental effect and modified values. It names no
//     ship: it is the current ship's. A field the line leaves out is kept. A
//     new blueprint clears the effect. When the slot holds another module
//     than the roll names, the loadout held is out of date: the roll's code
//     is trusted.
//   - Purchases, sales, swaps, stores and retrievals patch the loadout until
//     the next loadout line replaces it. A swap moves each module with its
//     engineering. A store of a core module puts the module the game fits in
//     its place (ReplacementItem) into the slot, with no engineering; a
//     store that names none leaves the slot empty.
//   - What a patch cannot know is NotKnownSinceAChange, and is never
//     guessed. These are the only such rules:
//     after a purchase into a slot, the module's engineering, because a
//     module can be sold already engineered;
//     after a retrieval, the module's modified values and its experimental
//     effect: its blueprint, grade and progress come from the retrieval
//     line, and a line that names no blueprint means the module has no
//     engineering at all;
//     after any module enters a slot, whether it is on, its priority and its
//     ammunition.
//   - Jump range, masses, capacities and the rebuy cost are the figures of
//     the last loadout line, never recomputed. After any patch the loadout
//     says when its modules changed, so that its figures are known to be
//     older. The one figure worked out of them is the optimal mass the line's
//     jump range contains, when the line is applied (jump_ship.go).
//   - A module's ammunition is the last loadout line's figure, never
//     recomputed: the game writes no loadout line when ammunition is used or
//     bought. It is held for no passenger cabin, whose AmmoInClip the
//     journal's documentation gives as the number of places in the cabin.
//
// Module codes, slot names, blueprint names and effect codes are compared in
// their normal form (gamedata.Normalize): a purchase or a retrieval writes a
// code wrapped ("$int_…_name;") where a loadout writes it plain, and two
// lines can write one name in different capitals. A code is stored in its
// normal form; a slot, a blueprint and an effect as the game last wrote
// them.

// MaxDetailedModules is the most modules one question may ask the modified
// values of.
const MaxDetailedModules = 10

// Loadout is the loadout held for one ship: the game's last loadout line for
// it, patched by every module line since. Its values are set only when Known
// is KnownYes.
type Loadout struct {
	Known  Known
	ShipID ShipID
	// AsOf is the time of the game's last loadout line for the ship.
	AsOf time.Time
	// ModulesChangedAt is the time of the latest module line applied after
	// that loadout line, zero when none was. When it is set, Figures are
	// older than Modules.
	ModulesChangedAt time.Time
	// Figures are the ship's figures as the loadout line at AsOf gave them.
	Figures ShipFigures
	// Modules is every slot held, cosmetic ones among them: in the order of
	// the loadout line, with a slot first filled since then at the end.
	Modules []Fitted
}

// ShipFigures are the figures a loadout line gives for the ship. They are
// the game's own and never recomputed.
type ShipFigures struct {
	// MaxJumpRange is the game's MAX figure, in light years: no cargo, and
	// fuel for one jump only.
	MaxJumpRange  Opt[float64]
	UnladenMass   Opt[float64] // tonnes
	CargoCapacity Opt[int]     // tonnes
	FuelMain      Opt[float64] // tonnes, the main tank
	FuelReserve   Opt[float64] // tonnes, the reserve tank
	// Rebuy is the ship's rebuy cost in credits, as the game wrote it with
	// the loadout line, 0 among them.
	Rebuy Opt[int64]
}

// Fitted is one slot of a loadout held and the module in it, as patched.
type Fitted struct {
	// Slot is the slot's name, as the game last wrote it.
	Slot string
	// SlotKind is the kind of slot, by gamedata's rule.
	SlotKind gamedata.SlotKind
	// Code is the module's code, in normal form.
	Code string
	// Module is what gamedata's tables say about Code; InTable is false
	// when no table holds it, and Module then holds only the code.
	Module  gamedata.Module
	InTable bool
	// OnKnown says whether On, Priority and the ammunition are known:
	// NotKnownSinceAChange after the module entered the slot. On, Priority,
	// AmmoInClip and AmmoInHopper are then not given.
	OnKnown  Known
	On       Opt[bool]
	Priority Opt[int] // its power priority, counted from 0
	// AmmoInClip and AmmoInHopper are the ammunition in the module's clip
	// and in its hopper, as the loadout line gave them: not given for a
	// module the line gave none for, and never for a passenger cabin
	// (TakesNoAmmunition).
	AmmoInClip   Opt[int]
	AmmoInHopper Opt[int]
	// PowerMW is the power the module draws, from ModulesInfo.json, when
	// the file was used and lists this slot with this module. Only a view
	// of the Tracker sets it.
	PowerMW     Opt[float64]
	Engineering FittedEngineering

	// offOnLine says that the loadout line gave this module as switched off.
	// It goes with the module through a swap, which leaves On not known. Only
	// the loadout held has it: a view's is always false.
	offOnLine bool
}

// FittedEngineering is the engineering of a module held. Each of its three
// parts says whether it is known: the blueprint, grade and progress
// (Known), the experimental effect (EffectKnown) and the modified values
// (ValuesKnown). A part that is not known holds no value.
type FittedEngineering struct {
	// Known is NotKnownSinceAChange after the module was bought, and then
	// nothing of its engineering is known.
	Known       Known
	Engineer    Opt[string]
	EngineerID  Opt[EngineerID]
	BlueprintID Opt[BlueprintID]
	// Blueprint is the journal's own name for the blueprint, such as
	// FSD_LongRange; not given for a module with no engineering.
	Blueprint Opt[string]
	Grade     Opt[int]
	Progress  Opt[float64] // through the grade, 0 to 1
	// EffectKnown is NotKnownSinceAChange after the module was retrieved
	// from storage.
	EffectKnown Known
	Effect      Opt[string] // the experimental effect's code, such as special_fsd_heavy
	EffectName  Opt[string] // the name the journal gives beside the code
	// ValuesKnown is NotKnownSinceAChange after the module was retrieved
	// from storage.
	ValuesKnown Known
	Values      []Modifier // the modified values; none for a module with no engineering
}

// Engineered says whether a blueprint is known to be on the module.
func (e FittedEngineering) Engineered() bool {
	return e.Known == KnownYes && e.Blueprint.Given && e.Blueprint.Value != ""
}

// noEngineering is the engineering of a module known to have none.
func noEngineering() FittedEngineering {
	return FittedEngineering{Known: KnownYes, EffectKnown: KnownYes, ValuesKnown: KnownYes}
}

// heldLoadout is the loadout held for one ship. Its slots hold no derived
// field (SlotKind, Module, InTable, PowerMW): view adds them.
type heldLoadout struct {
	at        time.Time // the loadout line's time
	changedAt time.Time // the latest patch after it; zero when none
	figures   ShipFigures
	slots     []Fitted
	// lineOptimalMass is the optimal mass the line's jump range contains,
	// worked out from the line as it was applied. It is of the drive the line
	// gave, so it holds while driveChanged is false.
	lineOptimalMass JumpFigure
	// driveChanged says that a module line has touched the drive's slot since
	// the loadout line.
	driveChanged bool
}

// loadoutOf returns the loadout a Loadout line gives. A line that lists no
// modules gives a loadout with none.
func loadoutOf(e ShipSeen) *heldLoadout {
	l := &heldLoadout{at: e.At, figures: ShipFigures{
		MaxJumpRange:  e.MaxJumpRange,
		UnladenMass:   e.UnladenMass,
		CargoCapacity: e.CargoCapacity,
		FuelMain:      e.FuelMain,
		FuelReserve:   e.FuelReserve,
		Rebuy:         e.Rebuy,
	}}
	for _, m := range e.Modules.Value {
		f := Fitted{
			Slot:        m.Slot,
			Code:        gamedata.Normalize(m.Item),
			OnKnown:     KnownYes,
			On:          m.On,
			Priority:    m.Priority,
			Engineering: engineeringOf(m.Engineering),
			offOnLine:   m.On.Given && !m.On.Value,
		}
		if !TakesNoAmmunition(f.Code) {
			f.AmmoInClip, f.AmmoInHopper = m.AmmoInClip, m.AmmoInHopper
		}
		l.slots = append(l.slots, f)
	}
	l.lineOptimalMass = l.optimalMassOfLine()
	return l
}

// passengerCabin is the kind of module of every passenger cabin in
// gamedata's module table.
const passengerCabin gamedata.ModuleGroup = "passenger_cabin"

// TakesNoAmmunition says whether a module code is one whose ammunition is
// never held, whatever a loadout line gives: a module whose kind in
// gamedata's module table is the passenger cabin. The journal's
// documentation says that for a passenger cabin AmmoInClip holds the number
// of places in the cabin, which is no ammunition. It is the one place of
// the rule.
func TakesNoAmmunition(code string) bool {
	m, ok := gamedata.ModuleByCode(code)
	return ok && m.Group == passengerCabin
}

// engineeringOf returns the engineering a loadout line gives a module.
func engineeringOf(o Opt[Engineering]) FittedEngineering {
	out := noEngineering()
	if !o.Given {
		return out
	}
	e := o.Value
	out.Engineer, out.EngineerID, out.BlueprintID = e.Engineer, e.EngineerID, e.BlueprintID
	out.Blueprint, out.Grade, out.Progress = e.BlueprintName, e.Level, e.Quality
	out.Effect, out.EffectName = e.ExperimentalEffect, e.ExperimentalEffectName
	out.Values = slices.Clone(e.Modifiers.Value)
	return out
}

// find returns the index of the slot of that name, or -1.
func (l *heldLoadout) find(slot string) int {
	key := gamedata.Normalize(slot)
	return slices.IndexFunc(l.slots, func(f Fitted) bool { return gamedata.Normalize(f.Slot) == key })
}

// touched records that a module line changes what is in a slot. Every change
// of a slot goes through it.
func (l *heldLoadout) touched(slot string) {
	if gamedata.Normalize(slot) == driveSlot {
		l.driveChanged = true
	}
}

// put puts a module into its slot: in the slot's place when the slot is
// held, at the end otherwise.
func (l *heldLoadout) put(f Fitted) {
	l.touched(f.Slot)
	if i := l.find(f.Slot); i >= 0 {
		l.slots[i] = f
		return
	}
	l.slots = append(l.slots, f)
}

// remove empties a slot.
func (l *heldLoadout) remove(slot string) {
	l.touched(slot)
	if i := l.find(slot); i >= 0 {
		l.slots = slices.Delete(l.slots, i, i+1)
	}
}

// entered returns a module that entered a slot: its on, its priority and its
// ammunition are not known. Its engineering is none.
func entered(slot, code string) Fitted {
	return Fitted{Slot: slot, Code: gamedata.Normalize(code), OnKnown: NotKnownSinceAChange, Engineering: noEngineering()}
}

// moved marks the module at i as one that entered its slot.
func (l *heldLoadout) moved(i int) {
	l.slots[i].OnKnown = NotKnownSinceAChange
	l.slots[i].On, l.slots[i].Priority = Opt[bool]{}, Opt[int]{}
	l.slots[i].AmmoInClip, l.slots[i].AmmoInHopper = Opt[int]{}, Opt[int]{}
}

// engineered applies an engineering roll.
func (l *heldLoadout) engineered(e ModuleEngineered) {
	code := gamedata.Normalize(e.Module)
	var f Fitted
	if i := l.find(e.Slot); i >= 0 && l.slots[i].Code == code {
		f = l.slots[i]
	} else {
		// The loadout held is out of date: the roll's code is trusted.
		f = entered(e.Slot, code)
	}
	f.Slot = e.Slot
	f.Engineering = rolled(f.Engineering, e)
	l.put(f)
}

// rolled returns the engineering h after the roll e. Every field the roll
// gives is set and every field it leaves out is kept. A new blueprint clears
// the effect. After a purchase nothing was known: the roll makes known what
// it gives, and the effect and the modified values stay not known until it
// gives them.
func rolled(h FittedEngineering, e ModuleEngineered) FittedEngineering {
	r := e.Engineering
	known := h.Known == KnownYes
	if !known {
		h = FittedEngineering{Known: KnownYes, EffectKnown: NotKnownSinceAChange, ValuesKnown: NotKnownSinceAChange}
	}
	if known && r.BlueprintName.Given && !sameSymbol(h.Blueprint, r.BlueprintName.Value) {
		h.Effect, h.EffectName, h.EffectKnown = Opt[string]{}, Opt[string]{}, KnownYes
	}
	keep(&h.Engineer, r.Engineer)
	keep(&h.EngineerID, r.EngineerID)
	keep(&h.BlueprintID, r.BlueprintID)
	keep(&h.Blueprint, r.BlueprintName)
	keep(&h.Grade, r.Level)
	keep(&h.Progress, r.Quality)
	effect := r.ExperimentalEffect
	if !effect.Given {
		effect = e.ApplyExperimentalEffect
	}
	if effect.Given {
		if !sameSymbol(h.Effect, effect.Value) {
			h.EffectName = Opt[string]{}
		}
		h.Effect, h.EffectKnown = effect, KnownYes
	}
	keep(&h.EffectName, r.ExperimentalEffectName)
	if r.Modifiers.Given {
		h.Values, h.ValuesKnown = slices.Clone(r.Modifiers.Value), KnownYes
	}
	return h
}

// keep sets *dst to v when v is given.
func keep[T any](dst *Opt[T], v Opt[T]) {
	if v.Given {
		*dst = v
	}
}

// sameSymbol says whether a held symbol is given and equal to s in normal
// form.
func sameSymbol(held Opt[string], s string) bool {
	return held.Given && gamedata.Normalize(held.Value) == gamedata.Normalize(s)
}

// bought applies a purchase into a slot. The module that was there was sold
// or stored, or the slot was empty: either way the new one takes it, and its
// engineering is not known.
func (l *heldLoadout) bought(e ModuleBought) {
	f := entered(e.Slot, e.BuyItem)
	f.Engineering = FittedEngineering{Known: NotKnownSinceAChange, EffectKnown: NotKnownSinceAChange, ValuesKnown: NotKnownSinceAChange}
	l.put(f)
}

// swapped applies a swap: each module held in the two slots moves to the
// other with its engineering, and a slot whose module moved away and none
// came in is empty. The modules are those held; the line's codes are not
// used.
func (l *heldLoadout) swapped(e ModulesSwapped) {
	l.touched(e.FromSlot)
	l.touched(e.ToSlot)
	i, j := l.find(e.FromSlot), l.find(e.ToSlot)
	switch {
	case i >= 0 && j >= 0:
		l.slots[i], l.slots[j] = l.slots[j], l.slots[i]
		l.slots[i].Slot, l.slots[j].Slot = e.FromSlot, e.ToSlot
		l.moved(i)
		l.moved(j)
	case i >= 0:
		l.slots[i].Slot = e.ToSlot
		l.moved(i)
	case j >= 0:
		l.slots[j].Slot = e.FromSlot
		l.moved(j)
	}
}

// stored applies a store: the slot is empty, or holds the module the game
// fitted in its place, with no engineering.
func (l *heldLoadout) stored(e ModuleStored) {
	if r := e.ReplacementItem; r.Given && r.Value != "" && r.Value != EmptyItem {
		l.put(entered(e.Slot, r.Value))
		return
	}
	l.remove(e.Slot)
}

// retrieved applies a retrieval: the module retrieved takes the slot, with
// the blueprint, grade and progress the line gives, or with no engineering
// when the line names no blueprint.
func (l *heldLoadout) retrieved(e ModuleRetrieved) {
	f := entered(e.Slot, e.RetrievedItem)
	if b := e.Engineering.Blueprint; b.Given && b.Value != "" {
		f.Engineering = FittedEngineering{
			Known:       KnownYes,
			Blueprint:   b,
			Grade:       e.Engineering.Level,
			Progress:    e.Engineering.Quality,
			EffectKnown: NotKnownSinceAChange,
			ValuesKnown: NotKnownSinceAChange,
		}
	}
	l.put(f)
}

// view returns a copy of the loadout, with the derived fields of each slot.
func (l *heldLoadout) view(id ShipID) Loadout {
	out := Loadout{
		Known: KnownYes, ShipID: id, AsOf: l.at, ModulesChangedAt: l.changedAt,
		Figures: l.figures, Modules: make([]Fitted, len(l.slots)),
	}
	for i, f := range l.slots {
		f.SlotKind = gamedata.SlotKindOf(f.Slot)
		f.Module, f.InTable = gamedata.ModuleByCode(f.Code)
		f.Engineering.Values = slices.Clone(f.Engineering.Values)
		f.offOnLine = false
		out.Modules[i] = f
	}
	return out
}

// moduleEvent applies a module line to the current commander; an event of
// another kind changes nothing.
func (c *commanderState) moduleEvent(e Event) {
	switch e := e.(type) {
	case ModuleEngineered:
		c.patch(Opt[ShipID]{}, e.At, func(l *heldLoadout) { l.engineered(e) })
	case ModuleBought:
		c.patch(e.ShipID, e.At, func(l *heldLoadout) { l.bought(e) })
	case ModuleSold:
		c.patch(e.ShipID, e.At, func(l *heldLoadout) { l.remove(e.Slot) })
	case ModulesSwapped:
		c.patch(e.ShipID, e.At, func(l *heldLoadout) { l.swapped(e) })
	case ModuleStored:
		c.patch(e.ShipID, e.At, func(l *heldLoadout) { l.stored(e) })
	case ModulesStored:
		c.patch(e.ShipID, e.At, func(l *heldLoadout) {
			for _, it := range e.Items {
				l.remove(it.Slot)
			}
		})
	case ModuleRetrieved:
		c.patch(e.ShipID, e.At, func(l *heldLoadout) { l.retrieved(e) })
	}
}

// patch applies a module line to the loadout of the ship it names, or of the
// ship flown when it names none, if one is held. Either way the ship's
// modules changed at that time, which makes a power draw written before it
// stale.
func (c *commanderState) patch(ship Opt[ShipID], at time.Time, apply func(*heldLoadout)) {
	c.outfitChanged(at)
	if !ship.Given {
		ship = c.ship.id
	}
	if !ship.Given {
		return
	}
	if l := c.loadouts[ship.Value]; l != nil {
		apply(l)
		l.changedAt = at
	}
}

// LoadoutOf returns the loadout the current commander's state holds for a
// ship, flown or not; ok is false when none is held. A replay reads it just
// before the game's next loadout line for that ship, and compares the two.
func (s *State) LoadoutOf(id ShipID) (l Loadout, ok bool) {
	h := s.heldFor(id)
	if h == nil {
		return Loadout{}, false
	}
	return h.view(id), true
}

// heldFor returns the loadout held for a ship of the current commander, or
// nil.
func (s *State) heldFor(id ShipID) *heldLoadout {
	if s.current == nil {
		return nil
	}
	return s.current.loadouts[id]
}

// currentHeld returns the loadout held for the ship the current commander
// flies, or nil.
func (s *State) currentHeld() *heldLoadout {
	c := s.current
	if c == nil || !c.ship.known || !c.ship.id.Given {
		return nil
	}
	return c.loadouts[c.ship.id.Value]
}

// CurrentLoadout returns the loadout of the ship the current commander
// flies. When none is held for it, the loadout is not written yet if the
// player switched to that ship, or during a login still arriving; otherwise
// it is not found, for the reason the walk back ended.
func (s *State) CurrentLoadout() Loadout {
	c := s.current
	if c == nil || !c.ship.known {
		return Loadout{Known: s.Ship().Known}
	}
	if h := s.currentHeld(); h != nil {
		return h.view(c.ship.id.Value)
	}
	if c.ship.switched {
		return Loadout{Known: NotWrittenYet}
	}
	return Loadout{Known: s.reason(c, false)}
}

// loadoutWarnings are the warnings a loadout carries: its figures are older
// than its modules, and how many modules that are not cosmetic have a code
// no table holds.
func loadoutWarnings(l Loadout) []Warning {
	if l.Known != KnownYes {
		return nil
	}
	var w []Warning
	if !l.ModulesChangedAt.IsZero() {
		w = append(w, Warning{Kind: WarnFiguresOlderThanModules})
	}
	unknown := 0
	for _, f := range l.Modules {
		if !f.InTable && f.SlotKind != gamedata.SlotCosmetic {
			unknown++
		}
	}
	if unknown > 0 {
		w = append(w, Warning{Kind: WarnModuleNotInTable, Count: unknown})
	}
	return w
}
