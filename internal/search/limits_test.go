package search_test

import (
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/match"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// TestMaxSuggestionsIsTheMatchersLimit checks that search has one limit on
// suggestions, the matcher's own: the tools read it from search, and the
// matcher applies it.
func TestMaxSuggestionsIsTheMatchersLimit(t *testing.T) {
	if search.MaxSuggestions != match.MaxSuggestions {
		t.Errorf("search.MaxSuggestions = %d, match.MaxSuggestions = %d; want one limit",
			search.MaxSuggestions, match.MaxSuggestions)
	}
}
