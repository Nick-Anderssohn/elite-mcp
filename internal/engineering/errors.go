package engineering

import (
	"fmt"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The errors below carry data, not prose for the model: which entry, which
// field, and the names to choose from. The edge package that talks to the
// model writes its own text from the fields. Their Error methods are for
// logs.

// Field names the field of an Entry an error is about, by its Go name.
type Field string

// The fields of an Entry an error can be about.
const (
	FieldGroup       Field = "Group"
	FieldBlueprint   Field = "Blueprint"
	FieldTargetGrade Field = "TargetGrade"
	FieldEffect      Field = "Effect"
	FieldEngineer    Field = "Engineer"
)

// Problem says what is wrong with one field of an entry.
type Problem string

// The problems InvalidEntryError reports.
const (
	// ProblemUnknownGroup: the module group is not one of gamedata's.
	ProblemUnknownGroup Problem = "unknown_group"
	// ProblemGradeOutOfRange: the target grade is not 1 to MaxGrade.
	ProblemGradeOutOfRange Problem = "grade_out_of_range"
	// ProblemNotForGroup: the blueprint or the effect does not fit the
	// entry's module group.
	ProblemNotForGroup Problem = "not_for_group"
)

// EntryError is an error about one entry of a plan. Every error Plan and
// Needs return is one, apart from a PlanSizeError.
type EntryError interface {
	error
	// EntryIndex is the entry's place in the plan, from 0.
	EntryIndex() int
	// EntryField is the field of the entry the error is about.
	EntryField() Field
}

// PlanSizeError reports a plan with no entry, or with more than
// MaxPlanEntries.
type PlanSizeError struct {
	Entries int // how many entries the plan holds
	Max     int // MaxPlanEntries
}

func (e *PlanSizeError) Error() string {
	return fmt.Sprintf("a plan holds %d entries; it must hold 1 to %d", e.Entries, e.Max)
}

// InvalidEntryError reports a field of an entry that is wrong in itself.
type InvalidEntryError struct {
	Entry   int
	Field   Field
	Problem Problem
	Value   string // the offending value, as text
	// Choices are, for ProblemNotForGroup, the English names of every
	// blueprint or effect the entry's module group takes, in the table's
	// order. They are empty for the other problems.
	Choices []string
}

func (e *InvalidEntryError) Error() string {
	return fmt.Sprintf("entry %d: %s %q: %s; choices [%s]", e.Entry, e.Field, e.Value, e.Problem, strings.Join(e.Choices, ", "))
}

func (e *InvalidEntryError) EntryIndex() int   { return e.Entry }
func (e *InvalidEntryError) EntryField() Field { return e.Field }

// TargetAboveTopGradeError reports a target grade above the blueprint's own
// top grade.
type TargetAboveTopGradeError struct {
	Entry       int
	Blueprint   string // the blueprint's English name on the entry's group
	TargetGrade int
	TopGrade    int // the highest grade the blueprint has
}

func (e *TargetAboveTopGradeError) Error() string {
	return fmt.Sprintf("entry %d: %s has grades up to %d, not %d", e.Entry, e.Blueprint, e.TopGrade, e.TargetGrade)
}

func (e *TargetAboveTopGradeError) EntryIndex() int   { return e.Entry }
func (e *TargetAboveTopGradeError) EntryField() Field { return FieldTargetGrade }

// EngineerDoesNotOfferError reports that the engineer an entry names does not
// work on its module group, or not to its target grade.
type EngineerDoesNotOfferError struct {
	Entry       int
	Engineer    gamedata.Engineer
	Group       gamedata.ModuleGroup
	TargetGrade int
	// OffersUpTo is the highest grade the engineer offers on the group, or 0
	// when they do not work on it.
	OffersUpTo int
	// OfferedBy are the engineers who offer the group to the target grade,
	// by name.
	OfferedBy []gamedata.Engineer
}

func (e *EngineerDoesNotOfferError) Error() string {
	return fmt.Sprintf("entry %d: %s offers %s up to grade %d, not %d; offered by [%s]",
		e.Entry, e.Engineer.Name, e.Group, e.OffersUpTo, e.TargetGrade, engineerNames(e.OfferedBy))
}

func (e *EngineerDoesNotOfferError) EntryIndex() int   { return e.Entry }
func (e *EngineerDoesNotOfferError) EntryField() Field { return FieldEngineer }

// NoEngineerOffersError reports that no engineer offers an entry's module
// group to its target grade.
type NoEngineerOffersError struct {
	Entry       int
	Group       gamedata.ModuleGroup
	TargetGrade int
	// HighestOffered is the highest grade any engineer offers on the group,
	// or 0 when nobody works on it.
	HighestOffered int
}

func (e *NoEngineerOffersError) Error() string {
	return fmt.Sprintf("entry %d: no engineer offers %s to grade %d; the highest offered is %d", e.Entry, e.Group, e.TargetGrade, e.HighestOffered)
}

func (e *NoEngineerOffersError) EntryIndex() int   { return e.Entry }
func (e *NoEngineerOffersError) EntryField() Field { return FieldTargetGrade }

// engineerNames joins engineers' names for an error's log text.
func engineerNames(es []gamedata.Engineer) string {
	names := make([]string, len(es))
	for i, e := range es {
		names[i] = e.Name
	}
	return strings.Join(names, ", ")
}
