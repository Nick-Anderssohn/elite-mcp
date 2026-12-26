package search_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

func TestErrorsCarryData(t *testing.T) {
	cause := errors.New("connection refused")
	tests := []struct {
		name  string
		err   error
		texts []string // parts of Error()
		cause error    // what errors.Is must find, if anything
	}{
		{"invalid query", &search.InvalidQueryError{Field: "Limit", Problem: search.ProblemAboveMax, Value: "26"},
			[]string{"Limit", "26", "above_max"}, nil},
		{"invalid query of two fields", &search.InvalidQueryError{Field: "MaxPrice", Problem: search.ProblemWrongSide, Value: "26", Other: "MinPrice"},
			[]string{"MaxPrice", "26", "wrong_side MinPrice"}, nil},
		{"unknown system", &search.UnknownSystemError{Name: "Deci", Candidates: []string{"Decis", "Dewi"}},
			[]string{"Deci", "Decis, Dewi"}, nil},
		{"unknown system in a field", &search.UnknownSystemError{Field: "To", Name: "Deci", Candidates: []string{"Decis"}},
			[]string{"Deci", "in To", "Decis"}, nil},
		{"unknown name", &search.UnknownNameError{Vocabulary: search.VocabCommodity, Name: "Tritum", Suggestions: []string{"Tritium", "Titanium"}},
			[]string{"commodity", "Tritum", "Tritium, Titanium"}, nil},
		{"unknown names", &search.UnknownNamesError{Names: []*search.UnknownNameError{
			{Vocabulary: search.VocabShip, Name: "Pythn", Suggestions: []string{"Python"}, ListSize: 49},
			{Vocabulary: search.VocabModule, Name: "Fuel Scop", Suggestions: []string{"Fuel Scoop"}, ListSize: 153},
		}}, []string{"ship", "Pythn", "Python", "49 names", "module", "Fuel Scop", "Fuel Scoop", "153 names"}, nil},
		{"source unavailable", &search.SourceUnavailableError{Source: "spansh", RetryLater: true, Err: cause},
			[]string{"spansh", "retry later: true", "connection refused"}, cause},
		{"contract with cause", &search.SourceContractError{Source: "spansh", Detail: "decode stations", Err: cause},
			[]string{"spansh", "decode stations", "connection refused"}, cause},
		{"contract from verification", &search.SourceContractError{Detail: "row 0: is a fleet carrier"},
			[]string{"source broke its contract", "fleet carrier"}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			msg := tc.err.Error()
			for _, part := range tc.texts {
				if !strings.Contains(msg, part) {
					t.Errorf("Error() = %q, want it to contain %q", msg, part)
				}
			}
			if tc.cause != nil && !errors.Is(tc.err, tc.cause) {
				t.Errorf("errors.Is(%v, cause) = false", tc.err)
			}
		})
	}
}

// TestValueMissingIsAContractError holds that a value missing from the
// source's list is found by errors.As as the breach of contract it is, with
// its source and detail, and as itself, with its fields.
func TestValueMissingIsAContractError(t *testing.T) {
	var err error = fmt.Errorf("searching: %w", &search.SourceValueMissingError{
		SourceContractError: search.SourceContractError{Source: "spansh", Detail: `"Raw" is not in the list`},
		List:                "material_trader", Missing: "Raw", Value: "raw",
	})
	if msg := err.Error(); !strings.Contains(msg, "spansh broke its contract") || !strings.Contains(msg, `"Raw" is not in the list`) {
		t.Errorf("Error() = %q, want the contract error's text", msg)
	}
	var ce *search.SourceContractError
	if !errors.As(err, &ce) {
		t.Fatalf("errors.As found no *SourceContractError in %v", err)
	}
	if ce.Source != "spansh" || ce.Detail != `"Raw" is not in the list` {
		t.Errorf("contract error = %+v", *ce)
	}
	var vm *search.SourceValueMissingError
	if !errors.As(err, &vm) {
		t.Fatalf("errors.As found no *SourceValueMissingError in %v", err)
	}
	if vm.List != "material_trader" || vm.Missing != "Raw" || vm.Value != "raw" {
		t.Errorf("value missing = %+v", *vm)
	}
}

// TestUnknownSystemErrorNamesItsField holds that every *UnknownSystemError
// Service returns names the field its name came from, for each way one
// arises: the reference system of each kind of search, and either system of
// a distance. The tools word the error by its field and have no text for
// one without it.
func TestUnknownSystemErrorNamesItsField(t *testing.T) {
	const unknown = "Sool" // the lookup offers Sol for it, which is not an exact match
	ctx := context.Background()
	for _, tc := range []struct {
		name  string
		field string
		run   func(*search.Service) error
	}{
		{"stations", "ReferenceSystem", func(s *search.Service) error {
			_, err := s.Stations(ctx, search.StationQuery{ReferenceSystem: unknown})
			return err
		}},
		{"bodies", "ReferenceSystem", func(s *search.Service) error {
			_, err := s.Bodies(ctx, search.BodyQuery{ReferenceSystem: unknown})
			return err
		}},
		{"systems", "ReferenceSystem", func(s *search.Service) error {
			_, err := s.Systems(ctx, search.SystemQuery{ReferenceSystem: unknown})
			return err
		}},
		{"stars", "ReferenceSystem", func(s *search.Service) error {
			_, err := s.Stars(ctx, search.StarQuery{ReferenceSystem: unknown})
			return err
		}},
		{"distance_from", "From", func(s *search.Service) error {
			_, err := s.Distance(ctx, search.DistanceQuery{From: unknown, To: "Sol"})
			return err
		}},
		{"distance_to", "To", func(s *search.Service) error {
			_, err := s.Distance(ctx, search.DistanceQuery{From: "Sol", To: unknown})
			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := &fakeSource{systemsByName: map[string][]search.System{"Sol": {sol}, unknown: {sol}}}
			err := tc.run(search.NewService(src, fixedNow))
			var us *search.UnknownSystemError
			if !errors.As(err, &us) {
				t.Fatalf("error = %v, want *UnknownSystemError", err)
			}
			if us.Field != tc.field || us.Name != unknown {
				t.Errorf("error = %+v, want field %q and name %q", *us, tc.field, unknown)
			}
		})
	}
}
