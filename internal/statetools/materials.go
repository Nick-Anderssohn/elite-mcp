package statetools

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// materialsName is the tool's name.
const materialsName = "materials"

// materialsDescription is what the model reads to decide when and how to
// call the tool. What the tool does comes first. It says that the counts are
// the game's last full list with every later change applied, what
// unloggedGainSentences says of a gain the game does not log, what cap and
// room are, that a cap is absent where the grade is in doubt, and ends with
// one example call.
var materialsDescription = "Reports the materials the player holds in Elite Dangerous: raw, manufactured and encoded, " +
	"each by its English name with the game's symbol, its category and grade, how many the player holds, its cap, the room left under the cap, " +
	"and whether a material trader deals in it. " +
	"It reads the game's own journal files on this PC and changes nothing; it calls no outside service. " +
	"The counts are the game's last full list, which it writes at every login, with every later change applied: " +
	"each collection, discard, trade, engineering roll, contribution to an engineer, synthesis, technology broker unlock, research donation and mission reward since. " +
	"list_as_of says when the game wrote that list, and changes_since_list how many later lines the counts include. " +
	unloggedGainSentences +
	"cap is the most of that material the player can hold, and room is what is left: cap minus count, so at_cap is true when room is 0. " +
	"cap, room and at_cap are absent for a material whose grade is in doubt, whose row then gives the reason in unsure, and for a material the server's table does not know. " +
	"With no argument, every material the player holds at least one of is listed. " +
	"Name up to " + strconv.Itoa(commander.MaxNamedMaterials) + " materials in names, each by its name or symbol, matched loosely, to list only those, each even when the player holds none. " +
	"category, grade and at_cap_only keep only the materials that match all of them. " +
	envelopeSentences + "\n" +
	`Example: {"names": ["Arsenic"]}`

// materialsInput is the tool's arguments.
type materialsInput struct {
	Names     []string `json:"names,omitempty" jsonschema:"Materials to list, each by its English name (Arsenic) or the game's symbol (arsenic), matched loosely. A material named is listed even when the player holds none. Left out, every material the player holds at least one of is listed."`
	Category  string   `json:"category,omitempty" jsonschema:"Only materials of this category. One the server's table lacks is left out; left_out_not_known counts it unless another filter rules it out."`
	Grade     int      `json:"grade,omitempty" jsonschema:"Only materials of this grade, as the server's table gives it, a grade in doubt too. One the table lacks is left out; left_out_not_known counts it unless another filter rules it out."`
	AtCapOnly bool     `json:"at_cap_only,omitempty" jsonschema:"Only materials the player can hold no more of. One the player holds whose cap the server does not know is left out; left_out_not_known counts it unless another filter rules it out."`
}

// materialsOutput is the tool's answer. A part that is not known is left out
// and listed in not_known.
type materialsOutput struct {
	ListAsOf         string           `json:"list_as_of,omitempty" jsonschema:"When the game last wrote the full list of the player's materials, in UTC, RFC 3339. It writes one at every login."`
	ChangesSinceList *int             `json:"changes_since_list,omitempty" jsonschema:"How many journal lines after that list the counts include: collections, discards, trades, engineering rolls and the like."`
	Materials        []materialOutput `json:"materials" jsonschema:"The materials listed, one row each: by category in the order raw, manufactured, encoded, then by grade, then by name, those the server's table does not know last; or in the order of names. Empty when none passes the filters, or when the materials are not known."`
	TotalKinds       int              `json:"total_kinds" jsonschema:"How many rows materials holds."`
	LeftOutNotKnown  *int             `json:"left_out_not_known,omitempty" jsonschema:"How many materials were left out because the server does not know what category, grade or at_cap_only asks about, and nothing it knows of them rules them out: they may be what was asked for. It does not know the cap of a material whose grade is in doubt, or the category, grade and cap of one its table lacks. Present only above 0; a call without those three lists them."`
	envelope
}

// materialOutput is one material.
type materialOutput struct {
	Name      string `json:"name,omitempty" jsonschema:"The material's English name. Absent when the server's table does not know its symbol, which is then the only name it has."`
	Symbol    string `json:"symbol" jsonschema:"The game's symbol of the material, in lower case, such as arsenic."`
	Category  string `json:"category,omitempty" jsonschema:"The material's category: raw, manufactured or encoded. Absent when the server's table does not know the material."`
	Grade     *int   `json:"grade,omitempty" jsonschema:"The material's grade, 1 to 5. Absent when the server's table does not know the material."`
	Count     int    `json:"count" jsonschema:"How many the player holds; never below zero."`
	Cap       *int   `json:"cap,omitempty" jsonschema:"The most of this material the player can hold. Absent when its grade is in doubt or the server's table does not know it."`
	Room      *int   `json:"room,omitempty" jsonschema:"How many more the player can hold: cap minus count. Absent with cap."`
	AtCap     *bool  `json:"at_cap,omitempty" jsonschema:"True when the player can hold no more of it. Absent with cap."`
	Tradeable *bool  `json:"tradeable,omitempty" jsonschema:"Whether a material trader deals in it. Absent when the server's table does not know the material."`
	Unsure    string `json:"unsure,omitempty" jsonschema:"Why the server's table holds this material's row in doubt. Present only then; cap, room and at_cap are then absent."`
}

// materialsRefreshedAtLogin is how the player's materials are refreshed:
// what makes the game write its full list of them. It is written once, here,
// as the how of both parts that are the materials: materialsPart, and
// holdingsPart, which engineering_plan and material_trade share. A warning
// warningParts maps to the materials ends with it.
const materialsRefreshedAtLogin = "The game writes the full list of materials at each login: " +
	"going to the main menu and back into the game is a login."

// unloggedGainSentences is what the descriptions of materials,
// engineering_plan, material_trade and synthesis say of a gain of materials
// the game does not log. It is written once, here. It says no reward was claimed and
// gives no count of what is missing: the server can know neither.
const unloggedGainSentences = "The game has been seen to write no journal line for the materials of a Powerplay rank reward, which the game calls a care package, " +
	"so the counts the server holds leave them out until the game writes its next full list, at the next login. " +
	"A warning says so when the player's Powerplay rank changed since the list, because a reward may then have been claimed; " +
	"a reward claimed in a later session than the one the rank changed in gets no warning. "

// materialsPart is the player's materials when they are not known.
var materialsPart = part{
	name:     "materials",
	how:      materialsRefreshedAtLogin,
	arriving: "The game writes the list as the login loads; ask again in a moment.",
}

// materialsDef returns the tool's Def. The most names one call may give
// comes from commander, the categories and the bounds of a grade from
// gamedata. The tool reads files on this PC only, so it is not open-world.
func materialsDef() toolkit.Def {
	maxNames := commander.MaxNamedMaterials
	minGrade, maxGrade := float64(gamedata.MinMaterialGrade), float64(gamedata.MaxMaterialGrade)
	categories := gamedata.AllMaterialCategories()
	enum := make([]string, len(categories))
	for i, c := range categories {
		enum[i] = string(c)
	}
	return toolkit.Def{
		Name:        materialsName,
		Description: materialsDescription,
		OpenWorld:   false,
		Props: map[string]toolkit.Prop{
			"names":       {MaxItems: &maxNames},
			"category":    {Enum: enum},
			"grade":       {Min: &minGrade, Max: &maxGrade},
			"at_cap_only": {Default: false},
		},
	}
}

func addMaterials(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, materialsDef(), func(ctx context.Context, in materialsInput) (materialsOutput, error) {
		v, err := ask(ctx, e, t.Materials, func(v commander.MaterialsView) commander.Meta { return v.Meta })
		if err != nil {
			return materialsOutput{}, err
		}
		named, err := namedSymbols(namedMaterials(in.Names), v.Materials)
		if err != nil {
			return materialsOutput{}, err
		}
		return materialsOut(v, in, named), nil
	})
}

// namedMaterial is one name of names: the symbol of the material it means,
// and whether the table knows that material. A name the table does not know
// is kept as a symbol, in normal form, with the closest names the table
// gives, until the player's materials show whether a row has that symbol.
type namedMaterial struct {
	name        string
	symbol      string
	inTable     bool
	suggestions []string
}

// namedMaterials returns what each name means, in the order given, each
// symbol once.
func namedMaterials(names []string) []namedMaterial {
	var out []namedMaterial
	for _, name := range names {
		n := namedMaterial{name: name}
		if m, ok, suggestions := gamedata.FindMaterial(name); ok {
			n.symbol, n.inTable = m.Symbol, true
		} else {
			n.symbol, n.suggestions = gamedata.Normalize(name), suggestions
		}
		if !slices.ContainsFunc(out, func(o namedMaterial) bool { return o.symbol == n.symbol }) {
			out = append(out, n)
		}
	}
	return out
}

// namedSymbols returns the symbol of each named material, in order. A name
// the table does not know is kept only when the player's materials have a row
// of that symbol: a material the table does not know, which an answer shows by
// its symbol alone. Any other is the error the model reads, with the closest
// names.
func namedSymbols(named []namedMaterial, m commander.Materials) ([]string, error) {
	symbols := make([]string, 0, len(named))
	for _, n := range named {
		if !n.inTable && !hasRow(m, n.symbol) {
			return nil, noSuchMaterialError(n.name, n.suggestions)
		}
		symbols = append(symbols, n.symbol)
	}
	return symbols, nil
}

// hasRow says whether the player's materials, when known, have a row of the
// symbol sym, in normal form.
func hasRow(m commander.Materials, sym string) bool {
	return m.Known == commander.KnownYes &&
		slices.ContainsFunc(m.Held, func(h commander.MaterialHolding) bool { return h.Symbol == sym })
}

// noSuchMaterialError is the text the model reads for a name that matches
// no material of the table and no row of the player's materials.
func noSuchMaterialError(name string, suggestions []string) error {
	if len(suggestions) == 0 {
		return toolkit.UserError(fmt.Sprintf("No material is named %q. "+
			"Call again without names to see every material the player holds, and name one as its row does.", name))
	}
	quoted := make([]string, len(suggestions))
	for i, s := range suggestions {
		quoted[i] = fmt.Sprintf("%q", s)
	}
	return toolkit.UserError(fmt.Sprintf("No material is named %q. The closest names are: %s. "+
		"If one of them is what the user meant, call again with it in names; otherwise call without names to see every material the player holds.",
		name, strings.Join(quoted, ", ")))
}

// materialsOut maps a view to the answer, keeping the materials the
// arguments ask for: those named, or else those held. Only the fields named
// here reach the model. Every figure is commander's.
func materialsOut(v commander.MaterialsView, in materialsInput, named []string) materialsOutput {
	out := materialsOutput{Materials: []materialOutput{}}
	var missing []notKnown
	meta := v.Meta

	m := v.Materials
	if m.Known == commander.KnownYes {
		out.ListAsOf = timestamp(m.ListedAt)
		out.ChangesSinceList = ptr(m.ChangesSinceList)

		var candidates []commander.MaterialHolding
		if len(named) > 0 {
			for _, sym := range named {
				candidates = append(candidates, m.Holding(sym))
			}
		} else {
			for _, h := range m.Held {
				if h.Count > 0 {
					candidates = append(candidates, h)
				}
			}
		}
		shown, leftOutNotKnown := sift(candidates, func(i int) verdict { return judgeMaterial(candidates[i], in) })
		for _, h := range shown {
			out.Materials = append(out.Materials, materialRow(h))
		}
		out.TotalKinds, out.LeftOutNotKnown = len(shown), aboveZero(leftOutNotKnown)
		// A copy, so that the view's own list is never changed.
		meta.Warnings = append(slices.Clone(meta.Warnings), commander.MaterialWarnings(shown)...)
	} else {
		missing = append(missing, materialsPart.missing(m.Known))
	}

	out.envelope = newEnvelope(meta, missing)
	return out
}

// judgeMaterial is what the filters of in say of a material together. A
// material the table does not know has no category or grade, so a filter on
// either cannot tell; a grade in doubt is the table's grade all the same.
func judgeMaterial(h commander.MaterialHolding, in materialsInput) verdict {
	var verdicts []verdict
	if in.Category != "" {
		verdicts = append(verdicts, matches(h.InTable, string(h.Material.Category) == in.Category))
	}
	if in.Grade != 0 {
		verdicts = append(verdicts, matches(h.InTable, h.Material.Grade == in.Grade))
	}
	if in.AtCapOnly {
		// One the player holds none of is at no cap, whatever its cap is.
		verdicts = append(verdicts, matches(h.Cap.Given || h.Count <= 0, h.AtCap))
	}
	return judgedBy(verdicts...)
}

// materialRow maps one material to its row.
func materialRow(h commander.MaterialHolding) materialOutput {
	row := materialOutput{Symbol: h.Symbol, Count: h.Count}
	if h.InTable {
		mt := h.Material
		row.Name, row.Category, row.Unsure = mt.Name, string(mt.Category), mt.Unsure
		row.Grade = ptr(mt.Grade)
		row.Tradeable = ptr(mt.TraderGroup != "")
	}
	if h.Cap.Given {
		row.Cap = ptr(h.Cap.Value)
		row.AtCap = ptr(h.AtCap)
		if h.Room.Given {
			row.Room = ptr(h.Room.Value)
		}
	}
	return row
}
