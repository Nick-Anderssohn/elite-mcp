package statetools

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// engineersName is the tool's name.
const engineersName = "engineers"

// engineersDescription is what the model reads to decide when and how to
// call the tool. What the tool does comes first. It says where each part of
// the answer comes from, what the percentage is and how old it can be, that
// a stage can lag the game by one step, that pinned blueprints cannot be
// known, that on-foot engineers come without what they offer, whose
// reading what raises a rank is (raisesRankSentence), and ends with one example
// call. A kind of module the game has removed, and one whose
// engineering is not known, are each named from gamedata's list.
var engineersDescription = "Lists the engineers of Elite Dangerous with the player's progress with each: " +
	"whether the player has met them, been invited or unlocked them, the player's rank with each and how far through that rank. " +
	"Each row also says in which system the engineer's workshop is and whether they work on suits and hand weapons on foot rather than on ships; " +
	"the row of an engineer named in names also gives the body and base, how the player learns of them, what earns the invitation, what unlocks them, what raises the player's rank with them, " +
	"and the highest grade they offer on each kind of module they work on. " +
	"The player's progress is read from the game's own journal files on this PC, and the rest from a table bundled with the server; " +
	"it changes nothing and calls no outside service. " +
	"rank_progress_percent is the figure the game last wrote, normally at the last login, with its time in rank_progress_as_of; " +
	"it is absent after the rank has risen, until the game writes it again. " +
	"The journal may not show an invitation until the next login, so a status of known can be one step behind the game. " +
	"The tool cannot know which blueprints the player has pinned at an engineer, because the game writes no line for pinning. " +
	"On-foot engineers are listed with the player's progress and not with what they offer. " +
	raisesRankSentence +
	"With no argument, every engineer of the game is listed, in short rows, in name order. " +
	"Name up to " + strconv.Itoa(commander.MaxNamedEngineers) + " engineers in names, matched loosely, to list only those, in full. " +
	"status keeps only the engineers at that stage; not_met gives those the journal has never named. " +
	"offers, a kind of module such as frame shift drive, keeps only the engineers who work on it, each with the highest grade they offer on it. " +
	"A kind of module the game has removed is not offered: no row lists it, and offers refuses it. The kinds it has removed: " + removedKindsListed() + ". " +
	kindsOfUnknownEngineeringSentence("offers refuses them") +
	"The arguments narrow the list together. " +
	envelopeSentences + "\n" +
	`Example: {"names": ["Felicity Farseer"]}`

// raisesRankSentence is what the description says of how_to_raise_rank: whose
// reading it is, that it gives no amounts, and for whom it is not known. The
// table takes it from one source, EliteDangerousCore, so no text calls it the
// game's.
const raisesRankSentence = "What raises the rank is the community's reading, in kinds of activity and with no amounts; for an on-foot engineer it is not known. "

// rankRaisedNotKnown is how_to_raise_rank for an engineer on foot, for whom the
// engineers table has no text.
const rankRaisedNotKnown = "Not known: the source the server's table is read from says nothing of it for an engineer on foot."

// engineersInput is the tool's arguments.
type engineersInput struct {
	Names  []string `json:"names,omitempty" jsonschema:"Engineers to list, in full, each by name, such as Felicity Farseer, matched loosely: case, spaces and punctuation are ignored, and a nickname in quotes may be left out. Left out, every engineer is listed, in short rows."`
	Status string   `json:"status,omitempty" jsonschema:"Only the engineers at this stage of the player's progress. not_met is an engineer the journal has never named."`
	Offers string   `json:"offers,omitempty" jsonschema:"A kind of module, such as frame shift drive or shield booster, matched loosely: only the engineers who work on it, each with the highest grade they offer on it. The word must name one kind: one several kinds share, such as limpet controller, is refused with the kinds it names. offers_read_as says which kind it was read as."`
}

// engineersOutput is the tool's answer. A part that is not known is left out
// and listed in not_known.
type engineersOutput struct {
	ProgressAsOf string           `json:"progress_as_of,omitempty" jsonschema:"When the game last wrote the full list of the player's progress with the engineers, in UTC, RFC 3339. It writes one at every login."`
	OffersReadAs string           `json:"offers_read_as,omitempty" jsonschema:"With offers: the kind of module offers was read as, by its English name. If that is not what the user meant, call again with the kind's full name."`
	Engineers    []engineerOutput `json:"engineers" jsonschema:"One row for each engineer listed, in name order. Empty when none passes the filters."`
	Total        int              `json:"total" jsonschema:"How many rows engineers holds."`
	envelope
}

// engineerOutput is one engineer. A short row holds the fields up to
// offers_unsure; a full row, for an engineer named in names, holds them all.
type engineerOutput struct {
	Name                string `json:"name" jsonschema:"The engineer's name. For an engineer the server's table does not know, the name the journal gives."`
	Status              string `json:"status,omitempty" jsonschema:"The player's progress with the engineer: not_met, known, invited, acquainted, unlocked or barred, or the game's own word for a stage the server does not know. Absent when the player's progress is not known."`
	StatusAsOf          string `json:"status_as_of,omitempty" jsonschema:"When the journal last set status, in UTC, RFC 3339. The game writes it at each login, and when the player's progress with the engineer changes. Absent for not_met."`
	Rank                *int   `json:"rank,omitempty" jsonschema:"The player's rank with the engineer, once the journal has given one."`
	RankProgressPercent *int   `json:"rank_progress_percent,omitempty" jsonschema:"How far through the rank the player is, 0 to 100, as the game last wrote it. Absent after the rank has changed until the game writes it again."`
	RankProgressAsOf    string `json:"rank_progress_as_of,omitempty" jsonschema:"When the game wrote rank_progress_percent, in UTC, RFC 3339; normally the last login."`
	System              string `json:"system,omitempty" jsonschema:"The star system of the engineer's workshop. Absent when the server's table does not know the engineer."`
	OnFoot              *bool  `json:"on_foot,omitempty" jsonschema:"True for an engineer who works on suits and hand weapons, false for one who works on ships. Absent when the server's table does not know the engineer."`
	Unsure              string `json:"unsure,omitempty" jsonschema:"Why the server's table holds this engineer's row in doubt. Present only then."`
	OffersMaxGrade      *int   `json:"offers_max_grade,omitempty" jsonschema:"With offers: the highest grade the engineer offers on the kind of module asked for, 1 to 5."`
	OffersUnsure        string `json:"offers_unsure,omitempty" jsonschema:"With offers: why the server's table holds that grade in doubt. Present only then."`

	Body            string                `json:"body,omitempty" jsonschema:"Full rows only: the body the engineer's base is on."`
	Base            string                `json:"base,omitempty" jsonschema:"Full rows only: the engineer's base."`
	HowToFind       string                `json:"how_to_find,omitempty" jsonschema:"Full rows only: how the player learns of the engineer."`
	HowToGetInvited string                `json:"how_to_get_invited,omitempty" jsonschema:"Full rows only: what earns the engineer's invitation."`
	HowToUnlock     string                `json:"how_to_unlock,omitempty" jsonschema:"Full rows only: what unlocks the engineer once the player is invited."`
	HowToRaiseRank  string                `json:"how_to_raise_rank,omitempty" jsonschema:"Full rows only: what raises the player's rank with the engineer, by kind of activity and with no amounts. It is the community's reading, not the game's or Frontier's. For an engineer on foot it says that it is not known."`
	Offers          []engineerOfferOutput `json:"offers,omitempty" jsonschema:"Full rows only, and only for an engineer who works on ships: each kind of module the engineer works on, with the highest grade they offer on it."`
}

// engineerOfferOutput is one kind of module an engineer works on.
type engineerOfferOutput struct {
	ModuleGroup string `json:"module_group" jsonschema:"The kind of module, by its English name, such as Frame Shift Drive."`
	MaxGrade    int    `json:"max_grade" jsonschema:"The highest grade the engineer offers on it, 1 to 5."`
	Unsure      string `json:"unsure,omitempty" jsonschema:"Why the server's table holds that grade in doubt. Present only then."`
}

// progressPart is the player's progress with the engineers when it is not
// known.
var progressPart = part{
	name:     "progress",
	how:      "The game writes the player's progress with every engineer they have dealt with at each login.",
	arriving: "The game writes it as the login loads; ask again in a moment.",
}

// engineersDef returns the tool's Def. The most names one call may give and
// the stages come from commander. The tool reads files on this PC only, so
// it is not open-world.
func engineersDef() toolkit.Def {
	maxNames := commander.MaxNamedEngineers
	stages := commander.AllEngineerStages()
	enum := make([]string, len(stages))
	for i, s := range stages {
		enum[i] = string(s)
	}
	return toolkit.Def{
		Name:        engineersName,
		Description: engineersDescription,
		OpenWorld:   false,
		Props: map[string]toolkit.Prop{
			"names":  {MaxItems: &maxNames},
			"status": {Enum: enum},
		},
	}
}

func addEngineers(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, engineersDef(), func(ctx context.Context, in engineersInput) (engineersOutput, error) {
		q, err := engineersQueryOf(in)
		if err != nil {
			return engineersOutput{}, err
		}
		v, err := ask(ctx, e, t.Engineers, func(v commander.EngineersView) commander.Meta { return v.Meta })
		if err != nil {
			return engineersOutput{}, err
		}
		return engineersOut(v, q), nil
	})
}

// engineersQuery is what the arguments ask for, with each name found in the
// tables.
type engineersQuery struct {
	// named holds the ids of the engineers named, none when names is empty.
	named []commander.EngineerID
	// status is the stage asked for, "" for any.
	status commander.EngineerStage
	// offers holds, when a kind of module is asked for, what each engineer
	// who works on it offers on it, by id; nil for none asked for.
	offers map[commander.EngineerID]gamedata.EngineerOffer
	// offersReadAs is the English name of that kind of module, "" for none
	// asked for.
	offersReadAs string
}

// engineersQueryOf finds what the arguments name in the tables. A name that
// matches no engineer, or a kind of module that matches no module group, is
// the error the model reads, with the closest names. A word that names
// several kinds of module is refused with every kind it names, a kind the
// game has removed with the removal, and a kind whose engineering is not
// known with unknownEngineeringSentence; neither of the last two gets
// closest names.
func engineersQueryOf(in engineersInput) (engineersQuery, error) {
	q := engineersQuery{status: commander.EngineerStage(in.Status)}
	for _, name := range in.Names {
		e, ok, suggestions := gamedata.FindEngineer(name)
		if !ok {
			return engineersQuery{}, noSuchNameError("engineer", name, suggestions, "every engineer")
		}
		if !slices.Contains(q.named, e.ID) {
			q.named = append(q.named, e.ID)
		}
	}
	if in.Offers != "" {
		g, ok, suggestions, err := oneKind(in.Offers)
		var several *severalKindsError
		if errors.As(err, &several) {
			return engineersQuery{}, toolkit.UserError(fmt.Sprintf("%q names more than one kind of module: %s. "+
				"offers takes one kind. Call again with one of them in offers, once for each kind the user means.",
				several.Word, quoteAll(several.Kinds)))
		}
		if !ok {
			return engineersQuery{}, noSuchNameError("kind of module", in.Offers, suggestions, "the engineers of every kind of module")
		}
		if update, removed := gamedata.RemovedIn(g); removed {
			return engineersQuery{}, toolkit.UserError(removedKindSentence(g, update) + " No engineer works on it now. " +
				"Call again with another kind of module in offers, or without offers to see every engineer.")
		}
		if update, unknown := gamedata.EngineeringNotKnown(g); unknown {
			return engineersQuery{}, toolkit.UserError(unknownEngineeringSentence(g, update) + " " +
				"Call again with another kind of module in offers, or without offers to see every engineer.")
		}
		q.offersReadAs = moduleGroupName(g)
		q.offers = map[commander.EngineerID]gamedata.EngineerOffer{}
		for _, o := range gamedata.OffersFor(g) {
			q.offers[o.EngineerID] = o
		}
	}
	return q, nil
}

// noSuchNameError is the text the model reads for a name of what that
// matches nothing in the tables, with the closest names when there are any.
// without says what a call without the argument lists.
func noSuchNameError(what, name string, suggestions []string, without string) error {
	if len(suggestions) == 0 {
		return toolkit.UserError(fmt.Sprintf("No %s is named %q. Call again without it to see %s.", what, name, without))
	}
	quoted := make([]string, len(suggestions))
	for i, s := range suggestions {
		quoted[i] = fmt.Sprintf("%q", s)
	}
	return toolkit.UserError(fmt.Sprintf("No %s is named %q. The closest names are: %s. "+
		"If one of them is what the user meant, call again with it; otherwise call without it to see %s.",
		what, name, strings.Join(quoted, ", "), without))
}

// engineersOut maps a view and the tables to the answer, keeping the
// engineers the query asks for. Only the fields named here reach the model.
func engineersOut(v commander.EngineersView, q engineersQuery) engineersOutput {
	out := engineersOutput{OffersReadAs: q.offersReadAs, Engineers: []engineerOutput{}}
	var missing []notKnown
	progress := v.Engineers
	known := progress.Known == commander.KnownYes
	if known {
		out.ProgressAsOf = timestamp(progress.ListedAt)
	} else {
		missing = append(missing, progressPart.missing(progress.Known))
	}

	var (
		shownProgress []commander.EngineerStanding
		shownOffers   []gamedata.EngineerOffer
	)
	for _, s := range engineerStandings(progress) {
		if !q.keeps(s) {
			continue
		}
		full := len(q.named) > 0
		row := engineerRow(s, full)
		shownProgress = append(shownProgress, s)
		if o, ok := q.offers[s.ID]; ok {
			row.OffersMaxGrade, row.OffersUnsure = ptr(o.MaxGrade), o.Unsure
			shownOffers = addOffer(shownOffers, o)
		}
		if full && s.InTable && !s.Engineer.OnFoot {
			row.Offers = []engineerOfferOutput{}
			for _, o := range gamedata.OffersOf(s.ID) {
				// A kind the game has removed is no longer worked on, so
				// neither it nor a warning about its pair is shown.
				if _, removed := gamedata.RemovedIn(o.Group); removed {
					continue
				}
				row.Offers = append(row.Offers, engineerOfferOutput{ModuleGroup: moduleGroupName(o.Group), MaxGrade: o.MaxGrade, Unsure: o.Unsure})
				shownOffers = addOffer(shownOffers, o)
			}
		}
		out.Engineers = append(out.Engineers, row)
	}
	out.Total = len(out.Engineers)

	meta := v.Meta
	// A copy, so that the view's own list is never changed.
	meta.Warnings = append(slices.Clone(meta.Warnings), commander.EngineerWarnings(shownProgress, shownOffers)...)
	out.envelope = newEnvelope(meta, missing)
	return out
}

// addOffer adds o to offers unless a pair of the same engineer and module
// group is there, so that an answer warns of a pair in doubt once.
func addOffer(offers []gamedata.EngineerOffer, o gamedata.EngineerOffer) []gamedata.EngineerOffer {
	if slices.ContainsFunc(offers, func(h gamedata.EngineerOffer) bool { return h.EngineerID == o.EngineerID && h.Group == o.Group }) {
		return offers
	}
	return append(offers, o)
}

// engineerStandings returns every engineer an answer can list, in name
// order: each of the table's, with the player's progress with them, and each
// the journal named that no table holds.
func engineerStandings(p commander.Engineers) []commander.EngineerStanding {
	var out []commander.EngineerStanding
	for _, e := range gamedata.AllEngineers() {
		s, _ := p.Of(e.ID)
		out = append(out, s)
	}
	for _, s := range p.Named {
		if !s.InTable {
			out = append(out, s)
		}
	}
	slices.SortStableFunc(out, func(a, b commander.EngineerStanding) int {
		return cmp.Compare(engineerDisplayName(a), engineerDisplayName(b))
	})
	return out
}

// engineerDisplayName is the name an answer gives an engineer: the table's,
// or else the latest the journal gave, or else one made of the id.
func engineerDisplayName(s commander.EngineerStanding) string {
	if s.InTable {
		return s.Engineer.Name
	}
	if s.Name.Given && s.Name.Value != "" {
		return s.Name.Value
	}
	return fmt.Sprintf("Engineer of id %d", s.ID)
}

// keeps says whether an engineer passes the query: named, when engineers
// are named; at the stage asked for, which an engineer whose stage is not
// known is not; and working on the kind of module asked for.
func (q engineersQuery) keeps(s commander.EngineerStanding) bool {
	if len(q.named) > 0 && !slices.Contains(q.named, s.ID) {
		return false
	}
	if q.status != "" && (!s.Stage.Given || s.Stage.Value != q.status) {
		return false
	}
	if q.offers != nil {
		if _, ok := q.offers[s.ID]; !ok {
			return false
		}
	}
	return true
}

// howToRaiseRank says what raises the player's rank with an engineer of the
// table: the table's text, or, for an engineer on foot it has none for, that it
// is not known.
func howToRaiseRank(e gamedata.Engineer) string {
	if e.HowRankRaised == "" && e.OnFoot {
		return rankRaisedNotKnown
	}
	return e.HowRankRaised
}

// engineerRow maps one engineer to its row, in full when full is true. What
// the offers say is added by the caller.
func engineerRow(s commander.EngineerStanding, full bool) engineerOutput {
	row := engineerOutput{Name: engineerDisplayName(s)}
	if s.Stage.Given {
		row.Status = string(s.Stage.Value)
		if s.Stage.Value != commander.StageNotMet {
			row.StatusAsOf = timestamp(s.StageAt)
		}
	}
	if s.Rank.Given {
		row.Rank = ptr(s.Rank.Value)
	}
	if s.RankProgress.Given {
		row.RankProgressPercent = ptr(s.RankProgress.Value)
		row.RankProgressAsOf = timestamp(s.RankProgressAt)
	}
	if !s.InTable {
		return row
	}
	e := s.Engineer
	row.System, row.OnFoot, row.Unsure = e.System, ptr(e.OnFoot), e.Unsure
	if full {
		row.Body, row.Base = e.Body, e.Base
		row.HowToFind, row.HowToGetInvited, row.HowToUnlock = e.HowFound, e.HowInvited, e.HowUnlocked
		row.HowToRaiseRank = howToRaiseRank(e)
	}
	return row
}
