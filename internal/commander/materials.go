package commander

import (
	"cmp"
	"maps"
	"slices"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The player's materials, and the rules that keep them between the game's
// own lists. Each rule is a row of docs/plan-milestone-2.md (in git at 2ee39ee), section 5.4
// ("Materials and cargo"):
//
//   - The game writes the full list at every login. A list replaces every
//     count: a material it does not name is at zero.
//   - Between two lists, nine kinds of line add or spend materials. journal
//     is the one place that knows which line adds and which spends: here
//     each comes as a MaterialsChanged, its amounts with a sign.
//   - Each change is applied in file order, and after every event each count
//     it touched is clamped: never below zero, and never above the
//     material's cap. The game logs a collection in full even when the
//     player is already at the cap, so clamping only at the end gives a
//     wrong count.
//   - A material whose grade is in doubt, and one in no table, has no cap
//     (gamedata.MaterialCap), and is never clamped at the top.
//   - The category on a line is never read: a line can leave it out, or
//     write it as Elements or as a "$…;" symbol. A material's category comes
//     from the table, by its symbol, and a material is never dropped for want
//     of one.
//   - A material in no table is kept and shown, with no cap and a warning.
//   - The game writes no line for the materials of a Powerplay rank reward,
//     so nothing can be applied for one. For the time since the last list,
//     two facts are kept: whether a Powerplay line was applied (a
//     PledgeListed, PledgeJoined, MeritsGained or PowerplayRankChanged),
//     which the materials replay reads, and whether the Powerplay rank
//     changed (a PowerplayRankChanged), on which the views that show the
//     materials carry a WarnRankRewardNotCounted. A list clears both; a line
//     that comes while no list is held changes nothing. Neither line changes
//     a count or counts as a change. A PledgeLeft and a PledgeDefected are
//     not such lines: they do nothing to the materials.
//
// A material's symbol comes in several spellings ("iron", "Iron",
// "$dataminedwake_name;"): it is stored and compared in its normal form
// (gamedata.Normalize) only.

// MaxNamedMaterials is the most materials one question may name.
const MaxNamedMaterials = 20

// MaterialAmount is one material a line names, and an amount of it.
type MaterialAmount struct {
	// Name is the material's symbol, as the line writes it: "iron", "Iron"
	// or "$dataminedwake_name;". Compare its normal form only.
	Name string
	// Count is how many: in a MaterialsListed, the count held; in a
	// MaterialsChanged, the change, positive for materials added and
	// negative for materials spent; in a roll's Ingredients and in a
	// Synthesised's Materials, the count the line lists.
	Count int
}

// MaterialsListed is a Materials line: the full list of the player's
// materials, which the game writes at every login.
type MaterialsListed struct {
	Stamp
	// Materials is every material the line's Raw, Manufactured and Encoded
	// lists hold, in that order. Which list a material came from is not
	// kept: its category comes from the table.
	Materials []MaterialAmount
}

// MaterialsChanged is a line that adds or spends materials: a collection, a
// discard, a trade, the ingredients of an engineering roll, a contribution
// to an engineer, a synthesis, a technology broker's unlock, a scientific
// research donation, or the materials a mission rewarded. Each amount has its
// sign: added is positive, spent negative.
type MaterialsChanged struct {
	Stamp
	Changes []MaterialAmount
}

// Synthesised is a Synthesis line that lists materials: what the synthesis
// spent, as the line's Materials list gives them, each with its count as
// written (above zero). It says which spend is a synthesis, so that a replay
// can compare it with a recipe of gamedata's synthesis table, as a roll's
// Ingredients say which spend is a roll. No rule of state reads it: the
// line's MaterialsChanged, decoded from the same list, is what spends the
// materials held, and a synthesis is one change since the list.
type Synthesised struct {
	Stamp
	Materials []MaterialAmount
}

// heldMaterials is one commander's materials: the last list, with every
// change applied since.
type heldMaterials struct {
	listed  bool      // a list has been applied
	listAt  time.Time // the time of the last list
	changes int       // the changes applied since the last list
	counts  map[string]heldMaterial

	// powerplaySince is true when a Powerplay line was applied since the
	// last list; rankChangedSince when that line was a change of the
	// Powerplay rank.
	powerplaySince   bool
	rankChangedSince bool
}

// heldMaterial is the count of one material, by its symbol in normal form,
// and the time of the newest event that set it.
type heldMaterial struct {
	count int
	at    time.Time
}

// list applies a full list: it replaces every count.
func (h *heldMaterials) list(e MaterialsListed) {
	h.counts = map[string]heldMaterial{}
	for _, m := range e.Materials {
		if sym := gamedata.Normalize(m.Name); sym != "" {
			h.counts[sym] = heldMaterial{count: m.Count, at: e.At}
		}
	}
	h.listed, h.listAt, h.changes = true, e.At, 0
	h.powerplaySince, h.rankChangedSince = false, false
}

// powerplay applies a Powerplay line: a PledgeListed, PledgeJoined or
// MeritsGained, or with rankChanged a PowerplayRankChanged. It changes no count. With no list held it changes
// nothing: the next list clears what it would set.
func (h *heldMaterials) powerplay(rankChanged bool) {
	if !h.listed {
		return
	}
	h.powerplaySince = true
	h.rankChangedSince = h.rankChangedSince || rankChanged
}

// change applies one change: every amount, then the clamp of each count the
// event touched.
func (h *heldMaterials) change(e MaterialsChanged) {
	if h.counts == nil {
		h.counts = map[string]heldMaterial{}
	}
	var touched []string
	for _, m := range e.Changes {
		sym := gamedata.Normalize(m.Name)
		if sym == "" {
			continue
		}
		held := h.counts[sym]
		held.count += m.Count
		held.at = e.At
		h.counts[sym] = held
		touched = append(touched, sym)
	}
	for _, sym := range touched {
		held := h.counts[sym]
		held.count = clampMaterial(sym, held.count)
		h.counts[sym] = held
	}
	h.changes++
}

// clampMaterial returns a count clamped for the material sym: never below
// zero, and never above its cap when it has one.
func clampMaterial(sym string, count int) int {
	count = max(count, 0)
	if m, ok := gamedata.MaterialBySymbol(sym); ok {
		if limit, ok := gamedata.MaterialCap(m); ok {
			count = min(count, limit)
		}
	}
	return count
}

// MaterialHolding is what the player holds of one material.
type MaterialHolding struct {
	// Symbol is the material's symbol, in normal form.
	Symbol string
	// Material is what the materials table says about it; InTable is false
	// when no table holds it, and Material then holds only the symbol.
	Material gamedata.Material
	InTable  bool
	// Count is how many the player holds, never below zero.
	Count int
	// At is the time of the newest event that set the count: the list, or a
	// later change. It is zero for a material no line named.
	At time.Time
	// Cap is the most the player can hold of it; not given for a material
	// whose grade is in doubt or that is in no table.
	Cap Opt[int]
	// Room is Cap minus Count, given when Cap is.
	Room Opt[int]
	// AtCap is true when Count is Cap: the player can hold no more.
	AtCap bool
}

// holdingOf returns the holding of the material sym, in normal form, at a
// count set at a time.
func holdingOf(sym string, count int, at time.Time) MaterialHolding {
	h := MaterialHolding{Symbol: sym, Count: count, At: at}
	h.Material, h.InTable = gamedata.MaterialBySymbol(sym)
	if !h.InTable {
		h.Material = gamedata.Material{Symbol: sym}
	}
	if limit, ok := gamedata.MaterialCap(h.Material); ok {
		h.Cap, h.Room = Some(limit), Some(limit-count)
		h.AtCap = count >= limit
	}
	return h
}

// Materials is the player's materials: the game's last full list, with every
// later change applied. Its values are set only when Known is KnownYes.
type Materials struct {
	Known Known
	// ListedAt is the time of the game's last full list.
	ListedAt time.Time
	// ChangesSinceList is how many later lines the counts include.
	ChangesSinceList int
	// RankChangedSinceList is true when the player's Powerplay rank changed
	// after the list: a rank reward may have been claimed since, and the game
	// writes no line for its materials, so the counts may leave them out.
	RankChangedSinceList bool
	// Held is every material the list or a later line named, at zero
	// included: by category in the game's order, then by grade, then by
	// name, and those in no table last, by symbol.
	Held []MaterialHolding
}

// Holding returns what the player holds of a material, by its symbol in any
// of the journal's forms. A material no line named is at zero.
func (m Materials) Holding(symbol string) MaterialHolding {
	sym := gamedata.Normalize(symbol)
	for _, h := range m.Held {
		if h.Symbol == sym {
			return h
		}
	}
	return holdingOf(sym, 0, time.Time{})
}

// view returns the materials held, as a copy.
func (h *heldMaterials) view() Materials {
	out := Materials{Known: KnownYes, ListedAt: h.listAt, ChangesSinceList: h.changes, RankChangedSinceList: h.rankChangedSince}
	for _, sym := range slices.Sorted(maps.Keys(h.counts)) {
		held := h.counts[sym]
		out.Held = append(out.Held, holdingOf(sym, held.count, held.at))
	}
	slices.SortStableFunc(out.Held, compareHoldings)
	return out
}

// compareHoldings orders two holdings: those in a table first, by category
// in the game's order, then by grade, then by name; then the others, by
// symbol.
func compareHoldings(a, b MaterialHolding) int {
	if a.InTable != b.InTable {
		if a.InTable {
			return -1
		}
		return 1
	}
	if !a.InTable {
		return cmp.Compare(a.Symbol, b.Symbol)
	}
	categories := gamedata.AllMaterialCategories()
	return cmp.Or(
		cmp.Compare(slices.Index(categories, a.Material.Category), slices.Index(categories, b.Material.Category)),
		cmp.Compare(a.Material.Grade, b.Material.Grade),
		cmp.Compare(a.Material.Name, b.Material.Name),
	)
}

// Materials returns the current commander's materials. When no list is held
// for them, they are not written yet during a login still arriving, and
// otherwise not found, for the reason the walk back ended.
func (s *State) Materials() Materials {
	c := s.current
	if c == nil || !c.materials.listed {
		return Materials{Known: s.reason(c, false)}
	}
	return c.materials.view()
}

// MaterialCountsHeld is what the current commander's state holds of the
// materials, as a replay reads it.
type MaterialCountsHeld struct {
	// Counts is the count of every material held, by symbol in normal form,
	// a material at zero included.
	Counts map[string]int
	// ListedAt is the time of the last full list.
	ListedAt time.Time
	// PowerplaySinceList is true when a Powerplay line of the commander was
	// applied after that list: a PledgeListed, PledgeJoined, MeritsGained or
	// PowerplayRankChanged.
	PowerplaySinceList bool
}

// MaterialCounts returns what the current commander's state holds of the
// materials. ok is false when no list is held for the current commander. A
// replay reads it just before the game's next list, and compares the two.
func (s *State) MaterialCounts() (held MaterialCountsHeld, ok bool) {
	c := s.current
	if c == nil || !c.materials.listed {
		return MaterialCountsHeld{}, false
	}
	counts := make(map[string]int, len(c.materials.counts))
	for sym, h := range c.materials.counts {
		counts[sym] = h.count
	}
	return MaterialCountsHeld{
		Counts:             counts,
		ListedAt:           c.materials.listAt,
		PowerplaySinceList: c.materials.powerplaySince,
	}, true
}

// materialsWarnings returns the warnings a view that shows the materials
// carries in its Meta: a WarnRankRewardNotCounted when they are known and the
// Powerplay rank changed since the list. It holds no count and no value.
func materialsWarnings(m Materials) []Warning {
	if m.Known != KnownYes || !m.RankChangedSinceList {
		return nil
	}
	return []Warning{{Kind: WarnRankRewardNotCounted}}
}

// MaterialWarnings returns the warnings an answer that shows the given
// materials carries: how many of them are in no table, and, for each whose
// row is in doubt, its symbol and the reason. A question's view does not add
// them itself, because only the answer knows which materials it shows.
func MaterialWarnings(shown []MaterialHolding) []Warning {
	var w []Warning
	unknown := 0
	for _, h := range shown {
		switch {
		case !h.InTable:
			unknown++
		case h.Material.Unsure != "":
			w = append(w, Warning{Kind: WarnMaterialUnsure, Symbol: h.Symbol, Reason: h.Material.Unsure})
		}
	}
	if unknown > 0 {
		w = append([]Warning{{Kind: WarnMaterialNotInTable, Count: unknown}}, w...)
	}
	return w
}
