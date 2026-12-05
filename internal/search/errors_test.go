package search_test

import (
	"errors"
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
		{"unknown system", &search.UnknownSystemError{Name: "Deci", Candidates: []string{"Decis", "Dewi"}},
			[]string{"Deci", "Decis, Dewi"}, nil},
		{"unknown system in a field", &search.UnknownSystemError{Field: "To", Name: "Deci", Candidates: []string{"Decis"}},
			[]string{"Deci", "in To", "Decis"}, nil},
		{"unknown name", &search.UnknownNameError{Vocabulary: search.VocabCommodity, Name: "Tritum", Suggestions: []string{"Tritium", "Titanium"}},
			[]string{"commodity", "Tritum", "Tritium, Titanium"}, nil},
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
