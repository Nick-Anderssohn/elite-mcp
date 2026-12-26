package engineering

import (
	"cmp"
	"slices"
	"strconv"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// Entry is one entry of a plan, resolved: the caller has turned what the
// model typed into gamedata's rows, and copied the fitted module's
// engineering out of the player's state.
type Entry struct {
	// Label is the caller's name for the entry. The planner does not read
	// it.
	Label string
	// Group is the module group the entry is planned for.
	Group gamedata.ModuleGroup
	// Blueprint is the blueprint to apply, as looked up for Group.
	Blueprint gamedata.Blueprint
	// TargetGrade is the grade to reach, finished: 1 to MaxGrade, and not
	// above the blueprint's own top grade.
	TargetGrade int
	// Effect is the experimental effect to apply; nil when none is asked
	// for.
	Effect *gamedata.Effect
	// Engineer is the engineer to use; nil to assume one.
	Engineer *gamedata.Engineer
	// Fitted is the fitted module's engineering; nil when the entry names a
	// kind of module, not one fitted.
	Fitted *Fitted
}

// Fitted is a fitted module's engineering as the server holds it.
type Fitted struct {
	// Slot is the slot the module is fitted in. Two entries of one slot are
	// on the same module, and neither is named as the one to do before the
	// other.
	Slot string
	// BlueprintKey is the key of the module's blueprint in gamedata's table,
	// as Blueprint.Key gives it; empty when the module is not engineered.
	BlueprintKey string
	// Grade is the grade the module's blueprint stands at.
	Grade int
	// Progress is how far that grade is done, 0 to 1.
	Progress float64
	// EffectSymbol is the module's experimental effect, as the journal
	// writes it; empty when it has none.
	EffectSymbol string
	// EffectKnown is false after a retrieval from storage, until the next
	// loadout line: the blueprint is known and the effect is not.
	EffectKnown bool
	// Known is false when the slot's engineering is not known: the game has
	// not written it yet.
	Known bool
}

// Standing is the player's standing with one engineer.
type Standing struct {
	Unlocked bool
	// Rank is 1 to MaxRank for an unlocked engineer, and 0 when it is not
	// known. A rank outside 0 to MaxRank is kept within it.
	Rank int
}

// StartFrom says where an entry's start came from.
type StartFrom string

// Where an entry's start came from.
const (
	// FromLoadout: the fitted module has the entry's blueprint, and the
	// entry starts at its grade and progress.
	FromLoadout StartFrom = "loadout"
	// FromNothing: the entry starts at grade 1 with no progress.
	FromNothing StartFrom = "nothing"
)

// Start is where an entry starts.
type Start struct {
	Grade    int
	Progress float64 // 0 to 1
	From     StartFrom
}

// GradeStep is one grade an entry still has to do.
type GradeStep struct {
	Grade int
	// Rolls is how many rolls the grade still takes, each counted at the
	// rank held just before it: the rank can rise in the middle of a grade.
	Rolls int
	// GradeRolls is how many rolls the whole grade takes at Rank.
	GradeRolls int
	// Rank is the rank the grade's first roll is counted at.
	Rank int
	// RankMustRiseFirst is true when the plan's rolls before this grade leave
	// the rank with the engineer below it, so the engineer does not offer it
	// yet. The count goes on as if the rank had just risen to the grade, with
	// no roll made at it; the entry's DoFirst or ExtraRolls says what raises
	// it.
	RankMustRiseFirst bool
	// Materials are what all of the grade's rolls spend: each roll spends
	// the grade's recipe once. Empty when RecipeNotKnown.
	Materials []gamedata.Ingredient
	// MercCoin is what all of the grade's rolls cost in Merc Coin; 0 for
	// all but the blueprints of 2026.
	MercCoin int
	// RecipeNotKnown is true when the grade has no agreed recipe. It adds
	// nothing to a need, and is listed in Result.NoRecipe.
	RecipeNotKnown bool
}

// EffectStep is the experimental effect of an entry.
type EffectStep struct {
	// Rolls is 1, or 0 when the effect is already applied.
	Rolls int
	// AlreadyApplied is true when the fitted module keeps its blueprint and
	// already has the effect.
	AlreadyApplied bool
	// NotKnown is true when the fitted module keeps its blueprint and the
	// game has not yet written which effect it has. The effect is counted
	// as one roll, and whether it is already applied is not said.
	NotKnown bool
	// Materials are what applying the effect spends; empty when it takes no
	// roll or RecipeNotKnown.
	Materials []gamedata.Ingredient
	// RecipeNotKnown is true when the effect has no agreed recipe: it is one
	// roll whose materials are not known, listed in Result.NoRecipe.
	RecipeNotKnown bool
}

// ExtraRolls are rolls that raise a rank by one and that the plan's entries do
// not give.
type ExtraRolls struct {
	// Grade is the grade to roll, equal to the rank it raises.
	Grade int
	// Rolls is how many rolls of it the rank still wants, 1 to
	// RankRiseRolls.
	Rolls int
}

// EntryResult is the plan of one entry.
type EntryResult struct {
	// Engineer is the engineer the entry is counted with: the one it named,
	// or the one assumed. Nil when it named none and none who offers the
	// grade is unlocked.
	Engineer *gamedata.Engineer
	// EngineerAssumed is true when the entry named no engineer and Engineer
	// is the highest-ranked unlocked one who offers the module group to the
	// target grade, the first by name between two of one rank.
	EngineerAssumed bool
	// EngineerUnlocked says whether the player has unlocked Engineer.
	EngineerUnlocked bool
	// EngineerRank is the player's rank with Engineer now, 0 when it is not
	// unlocked, its rank is not known or there is none: the count then starts
	// at rank 1.
	EngineerRank int
	// ToUnlock are, when the entry named no engineer and none who offers the
	// module group to the target grade is unlocked, every engineer who does,
	// by name: what is still to unlock. The entry is then counted from rank 1
	// and apart from the others.
	ToUnlock []gamedata.Engineer
	// Start is where the entry starts.
	Start Start
	// Replaces is the key of the blueprint in place that the entry's
	// blueprint replaces; empty when there is none to replace.
	Replaces string
	// EngineeringNotKnown is true when the fitted module's engineering is
	// not known: the count is from nothing because the game has not written
	// the module's engineering yet.
	EngineeringNotKnown bool
	// AlreadyDone is true when the module is at the target grade with full
	// progress, or above it: the blueprint takes no rolls.
	AlreadyDone bool
	// Grades are the grades still to do, lowest first.
	Grades []GradeStep
	// Effect is the experimental effect; nil when none is asked for.
	Effect *EffectStep
	// Rolls is every roll of the entry, the effect's included and those of
	// ExtraRolls not.
	Rolls int
	// Estimate is true when a rise of the rank, or a rank that is not known,
	// affects the count of a grade still to do; the entry's counts are exact
	// otherwise. See estimated.
	Estimate bool
	// DoFirst is the place, from 0, of the entry to do just before this one:
	// the first later one with the same engineer, on another module, after
	// which no grade of this one is marked RankMustRiseFirst, and which has
	// none marked itself when done there. It is 0 when there is none, since
	// the first entry is never a later one, and when no grade is marked.
	DoFirst int
	// ExtraRolls are, when a grade is marked and there is no DoFirst, the
	// rolls to make first on another module, the lowest grade first. No total
	// and no material counts them.
	ExtraRolls []ExtraRolls
}

// MaterialNeed is what a plan needs of one material.
type MaterialNeed struct {
	// Material is the materials table's row; for a material in no table,
	// only Symbol is set.
	Material gamedata.Material
	// InTable is false for a material the materials table does not know.
	InTable bool
	// Need is how many the entries take in all.
	Need int
	// Held is how many the player holds: 0 when the holdings are not known.
	Held int
	// Shortfall is Need less Held, never below 0: 0 when the holdings are
	// not known.
	Shortfall int
	// Cap is the most of the material a player can hold; HasCap is false for
	// a material with no cap, because its grade is in doubt or it is in no
	// table.
	Cap    int
	HasCap bool
	// NeedAboveCap is true when Need is above Cap: the player cannot hold
	// that many at once and must gather and spend in parts. It is said, not
	// refused.
	NeedAboveCap bool
	// UsedBy are the places of the entries that use it, from 0, in order.
	UsedBy []int
}

// MissingRecipe is a grade or an effect of a plan with no agreed recipe. It
// adds nothing to a need.
type MissingRecipe struct {
	Entry int
	// Grade is the grade with no recipe, or 0 for the entry's effect.
	Grade int
	// EffectSymbol is the effect's symbol, or empty for a grade.
	EffectSymbol string
}

// DoubtKind says what kind of row a Doubt is about.
type DoubtKind string

// The kinds of row a plan can use.
const (
	DoubtBlueprint DoubtKind = "blueprint"
	DoubtEffect    DoubtKind = "experimental_effect"
	DoubtEngineer  DoubtKind = "engineer"
	// DoubtOffer is the pair of an engineer and a module group: the highest
	// grade the engineer offers on it.
	DoubtOffer    DoubtKind = "engineer_offer"
	DoubtMaterial DoubtKind = "material"
)

// Doubt is a row marked unsure that a plan used.
type Doubt struct {
	Kind DoubtKind
	// Key is the row's key: a blueprint's Key, an effect's symbol, an
	// engineer's id in base 10, gamedata.OfferKey for a pair, a material's
	// symbol.
	Key string
	// Name is the row's English name; for a pair, the engineer's.
	Name string
	// Reason is why the row is in doubt.
	Reason string
}

// Result is the plan of a list of entries.
type Result struct {
	// Entries are one for each entry, in order.
	Entries []EntryResult
	// Materials are one for each material any entry needs: the largest
	// shortfall first, then the largest need, then by symbol.
	Materials []MaterialNeed
	// RollsTotal is every roll of every entry, effects included: the full
	// path, every grade finished before the next is started.
	RollsTotal int
	// MercCoinTotal is the Merc Coin of every grade planned. It is summed on
	// its own and never compared with what the player holds.
	MercCoinTotal int
	// KindsShort is how many materials have a shortfall.
	KindsShort int
	// HoldingsKnown is false when Plan was given no holdings: Held and
	// Shortfall are then 0 throughout.
	HoldingsKnown bool
	// EarlyMoveNote is true when a grade of the plan takes EarlyMoveRolls
	// rolls or more: the game may let the player move up one roll early on
	// such a grade.
	EarlyMoveNote bool
	// Estimate is true when the Estimate of an entry is: the totals are then
	// an estimate, and exact otherwise. Needs gives the same.
	Estimate bool
	// GradesMarked is how many grades of the plan are marked
	// RankMustRiseFirst, over every entry. A grade that takes no roll is no
	// GradeStep and is not counted. Needs gives the same count.
	GradesMarked int
	// NoRecipe are the grades and effects with no agreed recipe, in the
	// order of the entries; the totals leave them out.
	NoRecipe []MissingRecipe
	// Doubts are the rows marked unsure that the plan used, each once, in
	// the order first used.
	Doubts []Doubt
}

// Plan works out a plan: for each entry, where it starts, the engineer, the
// rolls and materials of each grade still to do and of its effect; and for
// the whole plan, each material's need, what the player holds, the shortfall
// and the cap, the rolls, the Merc Coin, and what the totals leave out.
//
// The player's rank with an engineer rises along the plan by RankRiseRolls: the
// rolls with one engineer count together over the entries, in the order given.
//
// standings are the player's standings with the engineers, by id; an engineer
// not in it is not unlocked. holdings are the materials the player holds, by
// symbol; nil means they are not known.
//
// The error is a *PlanSizeError or an EntryError about the first entry, in
// order, that cannot be planned. Plan changes none of its arguments, shares
// no slice with them, and gives the same result for the same arguments.
func Plan(entries []Entry, standings map[gamedata.EngineerID]Standing, holdings map[string]int) (Result, error) {
	planned, err := planEntries(entries, standings)
	if err != nil {
		return Result{}, err
	}
	r := Result{Entries: make([]EntryResult, len(planned)), HoldingsKnown: holdings != nil}
	r.Estimate, r.GradesMarked = certainty(planned)
	var doubts doubtList
	for i, p := range planned {
		r.Entries[i] = p.result
		r.RollsTotal += p.result.Rolls
		for _, g := range p.result.Grades {
			r.MercCoinTotal += g.MercCoin
			if g.GradeRolls >= EarlyMoveRolls {
				r.EarlyMoveNote = true
			}
			if g.RecipeNotKnown {
				r.NoRecipe = append(r.NoRecipe, MissingRecipe{Entry: i, Grade: g.Grade})
			}
		}
		if e := p.result.Effect; e != nil && e.RecipeNotKnown {
			r.NoRecipe = append(r.NoRecipe, MissingRecipe{Entry: i, EffectSymbol: entries[i].Effect.Symbol})
		}
		for _, d := range p.doubts {
			doubts.add(d)
		}
	}
	r.Materials = totals(planned, holdings)
	for _, m := range r.Materials {
		if m.Shortfall > 0 {
			r.KindsShort++
		}
		if m.Material.Unsure != "" {
			doubts.add(Doubt{Kind: DoubtMaterial, Key: m.Material.Symbol, Name: m.Material.Name, Reason: m.Material.Unsure})
		}
	}
	r.Doubts = doubts.list
	return r, nil
}

// Needs returns how many of each material the entries take in all, by
// symbol: the needs of Plan's result, without the holdings. A grade or an
// effect with no agreed recipe adds nothing. It also returns whether the plan
// is an estimate and how many of its grades are marked RankMustRiseFirst,
// Plan's Result.Estimate and Result.GradesMarked: the needs leave out the
// materials of the ExtraRolls. The error is Plan's, and with it Needs returns
// nothing else. Needs changes none of its arguments.
func Needs(entries []Entry, standings map[gamedata.EngineerID]Standing) (needs map[string]int, estimate bool, marked int, err error) {
	planned, err := planEntries(entries, standings)
	if err != nil {
		return nil, false, 0, err
	}
	needs = map[string]int{}
	for _, u := range gather(planned) {
		needs[u.symbol] = u.need
	}
	estimate, marked = certainty(planned)
	return needs, estimate, marked, nil
}

// certainty says whether a plan is an estimate, and counts its grades marked
// RankMustRiseFirst. It is the one place both Plan and Needs take them from.
func certainty(entries []planned) (estimate bool, marked int) {
	for _, p := range entries {
		estimate = estimate || p.result.Estimate
		for _, g := range p.result.Grades {
			if g.RankMustRiseFirst {
				marked++
			}
		}
	}
	return estimate, marked
}

// planned is one entry's plan, with the rows in doubt it used.
type planned struct {
	result EntryResult
	doubts []Doubt
}

// planEntries plans each entry, in order, and stops at the first that cannot
// be planned; then it counts the rolls of them all together.
func planEntries(entries []Entry, standings map[gamedata.EngineerID]Standing) ([]planned, error) {
	if len(entries) == 0 || len(entries) > MaxPlanEntries {
		return nil, &PlanSizeError{Entries: len(entries), Max: MaxPlanEntries}
	}
	out := make([]planned, len(entries))
	for i, e := range entries {
		p, err := planEntry(i, e, standings)
		if err != nil {
			return nil, err
		}
		out[i] = p
	}
	planRolls(entries, out)
	return out, nil
}

// planEntry plans what one entry has on its own: its engineer, its start, its
// effect and its rows in doubt. planRolls adds the grades.
func planEntry(i int, e Entry, standings map[gamedata.EngineerID]Standing) (planned, error) {
	if err := checkEntry(i, e); err != nil {
		return planned{}, err
	}
	who, err := chooseEngineer(i, e, standings)
	if err != nil {
		return planned{}, err
	}
	r := EntryResult{
		Engineer:         who.engineer,
		EngineerAssumed:  who.assumed,
		EngineerUnlocked: who.unlocked,
		EngineerRank:     who.rank,
		ToUnlock:         who.toUnlock,
	}
	keeps := startOf(e, &r)
	if e.Effect != nil {
		r.Effect = effectStep(e, keeps)
	}

	var doubts []Doubt
	if e.Blueprint.Unsure != "" {
		doubts = append(doubts, Doubt{Kind: DoubtBlueprint, Key: e.Blueprint.Key, Name: e.Blueprint.Name, Reason: e.Blueprint.Unsure})
	}
	if e.Effect != nil && e.Effect.Unsure != "" {
		doubts = append(doubts, Doubt{Kind: DoubtEffect, Key: e.Effect.Symbol, Name: e.Effect.Name, Reason: e.Effect.Unsure})
	}
	if who.engineer != nil && who.engineer.Unsure != "" {
		doubts = append(doubts, Doubt{Kind: DoubtEngineer, Key: strconv.FormatUint(uint64(who.engineer.ID), 10), Name: who.engineer.Name, Reason: who.engineer.Unsure})
	}
	if who.engineer != nil && who.offer.Unsure != "" {
		doubts = append(doubts, Doubt{Kind: DoubtOffer, Key: gamedata.OfferKey(who.offer.EngineerID, who.offer.Group), Name: who.engineer.Name, Reason: who.offer.Unsure})
	}
	return planned{result: r, doubts: doubts}, nil
}

// checkEntry checks the fields of an entry that are wrong in themselves.
func checkEntry(i int, e Entry) error {
	if !e.Group.Valid() {
		return &InvalidEntryError{Entry: i, Field: FieldGroup, Problem: ProblemUnknownGroup, Value: string(e.Group)}
	}
	if !slices.Contains(e.Blueprint.Groups, e.Group) {
		var names []string
		for _, b := range gamedata.BlueprintsFor(e.Group) {
			names = append(names, b.Name)
		}
		return &InvalidEntryError{Entry: i, Field: FieldBlueprint, Problem: ProblemNotForGroup, Value: e.Blueprint.Key, Choices: names}
	}
	if e.TargetGrade < 1 || e.TargetGrade > MaxGrade {
		return &InvalidEntryError{Entry: i, Field: FieldTargetGrade, Problem: ProblemGradeOutOfRange, Value: strconv.Itoa(e.TargetGrade)}
	}
	if e.TargetGrade > e.Blueprint.TopGrade {
		return &TargetAboveTopGradeError{Entry: i, Blueprint: e.Blueprint.Name, TargetGrade: e.TargetGrade, TopGrade: e.Blueprint.TopGrade}
	}
	if e.Effect != nil && !slices.Contains(e.Effect.Groups, e.Group) {
		var names []string
		for _, x := range gamedata.EffectsFor(e.Group) {
			names = append(names, x.Name)
		}
		return &InvalidEntryError{Entry: i, Field: FieldEffect, Problem: ProblemNotForGroup, Value: e.Effect.Symbol, Choices: names}
	}
	return nil
}

// choice is the engineer an entry is counted with.
type choice struct {
	engineer *gamedata.Engineer
	offer    gamedata.EngineerOffer
	assumed  bool
	unlocked bool
	rank     int
	toUnlock []gamedata.Engineer
}

// chooseEngineer finds the engineer an entry is counted with: the one it
// names, else the highest-ranked unlocked one who offers the module group to
// the target grade, the first by name between two of one rank. When none of
// those is unlocked, it lists them all, by name, as what is still to unlock.
func chooseEngineer(i int, e Entry, standings map[gamedata.EngineerID]Standing) (choice, error) {
	offers := gamedata.OffersFor(e.Group)
	var able []gamedata.EngineerOffer
	for _, o := range offers {
		if o.MaxGrade >= e.TargetGrade {
			able = append(able, o)
		}
	}

	if e.Engineer != nil {
		named := *e.Engineer
		at := slices.IndexFunc(offers, func(o gamedata.EngineerOffer) bool { return o.EngineerID == named.ID })
		if at < 0 || offers[at].MaxGrade < e.TargetGrade {
			upTo := 0
			if at >= 0 {
				upTo = offers[at].MaxGrade
			}
			return choice{}, &EngineerDoesNotOfferError{
				Entry: i, Engineer: named, Group: e.Group, TargetGrade: e.TargetGrade,
				OffersUpTo: upTo, OfferedBy: engineersOf(able),
			}
		}
		st := standings[named.ID]
		return choice{engineer: &named, offer: offers[at], unlocked: st.Unlocked, rank: rankOf(st)}, nil
	}

	if len(able) == 0 {
		highest := 0
		if len(offers) > 0 {
			highest = offers[0].MaxGrade // OffersFor gives the highest grade first
		}
		return choice{}, &NoEngineerOffersError{Entry: i, Group: e.Group, TargetGrade: e.TargetGrade, HighestOffered: highest}
	}

	var best *choice
	for _, o := range able {
		st := standings[o.EngineerID]
		if !st.Unlocked {
			continue
		}
		eng := engineerOf(o.EngineerID)
		c := choice{engineer: &eng, offer: o, assumed: true, unlocked: true, rank: rankOf(st)}
		if best == nil || c.rank > best.rank || (c.rank == best.rank && byName(eng, *best.engineer) < 0) {
			best = &c
		}
	}
	if best == nil {
		return choice{toUnlock: engineersOf(able)}, nil
	}
	return *best, nil
}

// rankOf is the rank a standing gives: 0 when the engineer is not unlocked or
// the rank is not known, else the rank kept within 0 to MaxRank.
func rankOf(st Standing) int {
	if !st.Unlocked {
		return 0
	}
	return min(max(st.Rank, 0), MaxRank)
}

// engineerOf returns the engineers table's row for an id; for an id the table
// lacks, only the id is set.
func engineerOf(id gamedata.EngineerID) gamedata.Engineer {
	if e, ok := gamedata.EngineerByID(id); ok {
		return e
	}
	return gamedata.Engineer{ID: id}
}

// engineersOf returns the engineers of some offers, by name.
func engineersOf(offers []gamedata.EngineerOffer) []gamedata.Engineer {
	var out []gamedata.Engineer
	for _, o := range offers {
		out = append(out, engineerOf(o.EngineerID))
	}
	slices.SortFunc(out, byName)
	return out
}

// byName orders engineers by name, then by id.
func byName(a, b gamedata.Engineer) int {
	return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
}

// startOf works out where an entry starts, and sets r's Start, Replaces and
// EngineeringNotKnown. It returns true when the fitted module keeps its
// blueprint, so its effect stays.
func startOf(e Entry, r *EntryResult) (keeps bool) {
	r.Start = Start{Grade: 1, Progress: 0, From: FromNothing}
	f := e.Fitted
	switch {
	case f == nil:
	case !f.Known:
		r.EngineeringNotKnown = true
	case f.BlueprintKey == "":
	case f.BlueprintKey != e.Blueprint.Key:
		r.Replaces = f.BlueprintKey
	case f.Grade >= 1:
		r.Start = Start{Grade: f.Grade, Progress: clampProgress(f.Progress), From: FromLoadout}
		return true
	default:
		// The module has the entry's blueprint at no grade, which the game
		// does not write: the blueprint is kept, from nothing.
		return true
	}
	return false
}

// planRolls counts the rolls of the entries together and adds to each what
// comes of the count: its grades with their materials, its rolls, whether it is
// an estimate, and what to do first.
func planRolls(entries []Entry, ps []planned) {
	jobs := make([]job, len(entries))
	for i, e := range entries {
		r := ps[i].result
		jobs[i] = job{start: r.Start, target: e.TargetGrade, rank: r.EngineerRank}
		if r.Engineer != nil {
			jobs[i].engineer = &r.Engineer.ID
		}
		if e.Fitted != nil {
			jobs[i].slot = &e.Fitted.Slot
		}
	}
	counts := countJobs(jobs, 0)
	soonest := countJobs(jobs, RankRiseRolls-1)
	for i, c := range counts {
		r := &ps[i].result
		r.Grades = gradeSteps(entries[i].Blueprint, c.grades)
		r.AlreadyDone = len(r.Grades) == 0
		for _, g := range r.Grades {
			r.Rolls += g.Rolls
		}
		if r.Effect != nil {
			r.Rolls += r.Effect.Rolls
		}
		r.Estimate = estimated(jobs[i], c, soonest[i])
		if c.marked() {
			if r.DoFirst = doFirst(jobs, i, c.before); r.DoFirst == 0 {
				r.ExtraRolls = c.extra
			}
		}
	}
}

// job is what the count of the rolls reads of one entry.
type job struct {
	start  Start
	target int
	// engineer is the engineer the entry is counted with, nil when there is
	// none to name.
	engineer *gamedata.EngineerID
	// rank is the player's rank with engineer now, 0 when there is none to
	// start from.
	rank int
	// slot is the slot of the fitted module, nil for a kind of module.
	slot *string
}

// progress is what a grade of the job stands at before its first roll.
func (j job) progress(grade int) float64 {
	if grade == j.start.Grade {
		return j.start.Progress
	}
	return 0
}

// jobCount is the count of one job.
type jobCount struct {
	// before is the count of the job's engineer just before the job.
	before rankCount
	// grades are the grades still to do, lowest first.
	grades []gradeCount
	// extra are the rolls the marked grades wait for that the job does not
	// give itself.
	extra []ExtraRolls
}

// gradeCount is the count of one grade with a roll left.
type gradeCount struct {
	grade, rolls int
	// rank is the rank the first roll is counted at.
	rank int
	// marked is GradeStep's RankMustRiseFirst.
	marked bool
}

// marked says whether a grade of the job is marked.
func (c jobCount) marked() bool {
	return slices.ContainsFunc(c.grades, func(g gradeCount) bool { return g.marked })
}

// countJobs counts the rolls of the jobs in order. The count of an engineer
// starts at the player's rank, or at rank 1 when there is none, with made
// rolls of the grade equal to it made before the plan, and is carried from job
// to job. A job with no engineer is counted alone.
func countJobs(jobs []job, made int) []jobCount {
	reached := map[gamedata.EngineerID]rankCount{}
	out := make([]jobCount, len(jobs))
	for i, j := range jobs {
		at := rankCount{rank: max(j.rank, 1), made: made}
		if j.engineer != nil {
			if c, ok := reached[*j.engineer]; ok {
				at = c
			}
		}
		count, after := countJob(j, at)
		if j.engineer != nil {
			reached[*j.engineer] = after
		}
		out[i] = count
	}
	return out
}

// countJob counts the rolls of one job from a count of its engineer, and
// returns the count after it. A grade with rolls left above the rank reached
// is marked, and the count goes on as if the rank had just risen to it.
func countJob(j job, at rankCount) (c jobCount, after rankCount) {
	c.before = at
	for g := j.start.Grade; g <= j.target; g++ {
		if j.progress(g) >= 1-ProgressTolerance {
			continue
		}
		marked := g > at.rank
		for at.rank < g {
			c.extra = append(c.extra, ExtraRolls{Grade: at.rank, Rolls: RankRiseRolls - at.made})
			at = rankCount{rank: at.rank + 1}
		}
		step := gradeCount{grade: g, rank: at.rank, marked: marked}
		step.rolls, at = rollsRising(at, g, j.progress(g))
		c.grades = append(c.grades, step)
	}
	return c, at
}

// estimated says whether the count of a job is an estimate. It is, when the
// job has a grade to do and the count started from rank 1 for want of a rank,
// or a grade is above the rank the player has now, or a grade would take
// another number of rolls if the rank stayed as it is now or if it had already
// had all but one of the rolls that raise it when the plan began, which is
// soonest. The journals do not say how many it has had, and a rise can only
// lower a count, so those two cover every case between them.
func estimated(j job, c, soonest jobCount) bool {
	for i, g := range c.grades {
		if j.rank == 0 || g.grade > j.rank {
			return true
		}
		stays, _ := RollsLeft(j.rank, g.grade, j.progress(g.grade))
		if g.rolls != stays || g.rolls != soonest.grades[i].rolls {
			return true
		}
	}
	return false
}

// doFirst finds the entry to do just before the marked entry i, whose engineer
// stands at a count before it: see EntryResult.DoFirst. It returns 0 when
// there is none.
func doFirst(jobs []job, i int, before rankCount) int {
	this := jobs[i]
	if this.engineer == nil {
		return 0
	}
	for k := i + 1; k < len(jobs); k++ {
		other := jobs[k]
		if other.engineer == nil || *other.engineer != *this.engineer {
			continue
		}
		if this.slot != nil && other.slot != nil && *this.slot == *other.slot {
			continue
		}
		first, after := countJob(other, before)
		if first.marked() {
			continue
		}
		if then, _ := countJob(this, after); !then.marked() {
			return k
		}
	}
	return 0
}

// gradeSteps gives each grade counted its materials and Merc Coin, from the
// blueprint's recipes.
func gradeSteps(b gamedata.Blueprint, grades []gradeCount) []GradeStep {
	var steps []GradeStep
	for _, g := range grades {
		full, _ := RollsForGrade(g.rank, g.grade)
		s := GradeStep{Grade: g.grade, Rolls: g.rolls, GradeRolls: full, Rank: g.rank, RankMustRiseFirst: g.marked}
		if recipe, ok := b.Recipe(g.grade); ok {
			s.Materials = scaled(recipe.Ingredients, g.rolls)
			s.MercCoin = recipe.MercCoin * g.rolls
		} else {
			s.RecipeNotKnown = true
		}
		steps = append(steps, s)
	}
	return steps
}

// effectStep works out an entry's experimental effect. keeps is true when the
// fitted module keeps its blueprint, so the effect it has stays.
func effectStep(e Entry, keeps bool) *EffectStep {
	s := &EffectStep{Rolls: 1}
	if keeps {
		switch {
		case !e.Fitted.EffectKnown:
			s.NotKnown = true
		case gamedata.Normalize(e.Fitted.EffectSymbol) == e.Effect.Symbol:
			s.Rolls, s.AlreadyApplied = 0, true
			return s
		}
	}
	if len(e.Effect.Ingredients) == 0 {
		s.RecipeNotKnown = true
		return s
	}
	s.Materials = scaled(e.Effect.Ingredients, 1)
	return s
}

// scaled returns a recipe's ingredients for a number of rolls, in a new
// slice.
func scaled(recipe []gamedata.Ingredient, rolls int) []gamedata.Ingredient {
	out := make([]gamedata.Ingredient, len(recipe))
	for i, in := range recipe {
		out[i] = gamedata.Ingredient{Material: in.Material, Count: in.Count * rolls}
	}
	return out
}

// use is the need of one material over the entries, with the places of the
// entries that use it.
type use struct {
	symbol string
	need   int
	usedBy []int
}

// gather sums the materials of every grade and effect of the entries, in the
// order first used. It is the one sum both Plan and Needs read.
func gather(entries []planned) []use {
	var uses []use
	at := map[string]int{}
	add := func(entry int, in gamedata.Ingredient) {
		k, ok := at[in.Material]
		if !ok {
			k = len(uses)
			at[in.Material] = k
			uses = append(uses, use{symbol: in.Material})
		}
		u := &uses[k]
		u.need += in.Count
		if len(u.usedBy) == 0 || u.usedBy[len(u.usedBy)-1] != entry {
			u.usedBy = append(u.usedBy, entry)
		}
	}
	for i, p := range entries {
		for _, g := range p.result.Grades {
			for _, in := range g.Materials {
				add(i, in)
			}
		}
		if p.result.Effect != nil {
			for _, in := range p.result.Effect.Materials {
				add(i, in)
			}
		}
	}
	return uses
}

// totals turns the entries' needs into one row for each material, with what
// the player holds, the shortfall and the cap; the largest shortfall first.
func totals(entries []planned, holdings map[string]int) []MaterialNeed {
	held := map[string]int{}
	for symbol, n := range holdings {
		held[gamedata.Normalize(symbol)] += n
	}
	var rows []MaterialNeed
	for _, u := range gather(entries) {
		m, inTable := gamedata.MaterialBySymbol(u.symbol)
		if !inTable {
			m = gamedata.Material{Symbol: u.symbol}
		}
		row := MaterialNeed{Material: m, InTable: inTable, Need: u.need, UsedBy: u.usedBy}
		if holdings != nil {
			row.Held = max(held[u.symbol], 0)
			row.Shortfall = max(row.Need-row.Held, 0)
		}
		if limit, ok := gamedata.MaterialCap(m); ok {
			row.Cap, row.HasCap, row.NeedAboveCap = limit, true, row.Need > limit
		}
		rows = append(rows, row)
	}
	slices.SortStableFunc(rows, func(a, b MaterialNeed) int {
		return cmp.Or(cmp.Compare(b.Shortfall, a.Shortfall), cmp.Compare(b.Need, a.Need), cmp.Compare(a.Material.Symbol, b.Material.Symbol))
	})
	return rows
}

// doubtList keeps rows in doubt, each once, in the order first added.
type doubtList struct {
	list []Doubt
	seen map[[2]string]bool
}

func (l *doubtList) add(d Doubt) {
	if l.seen == nil {
		l.seen = map[[2]string]bool{}
	}
	k := [2]string{string(d.Kind), d.Key}
	if l.seen[k] {
		return
	}
	l.seen[k] = true
	l.list = append(l.list, d)
}
