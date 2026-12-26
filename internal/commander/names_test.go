package commander

import (
	"reflect"
	"slices"
	"testing"
)

// The tests of the names a query gives.

func TestTypedNames(t *testing.T) {
	tests := []struct {
		name    string
		typed   []string
		fold    func(string) string
		kept    []string // the names match is asked for
		matched []string // those of kept it finds
		want    []string // what notMatched gives, nil and empty apart
	}{
		{name: "none typed", fold: foldName, kept: []string{"Alpha", ""}},
		{name: "only blank names typed", typed: []string{"", " \t"}, fold: foldName, kept: []string{"Alpha", ""}},
		{
			name: "every name matched is empty, not nil", typed: []string{" alpha   ONE "}, fold: foldName,
			kept: []string{"Alpha One", "Beta"}, matched: []string{"Alpha One"}, want: []string{},
		},
		{
			name: "not matched once each, trimmed, in the order typed", typed: []string{" Gamma ", "beta", "", "GAMMA", "Alpha", "Delta"}, fold: foldName,
			kept: []string{"Beta"}, matched: []string{"Beta"}, want: []string{"Gamma", "Alpha", "Delta"},
		},
		{
			name: "a name typed twice and matched", typed: []string{"beta", "BETA"}, fold: foldName,
			kept: []string{"Beta", "Beta"}, matched: []string{"Beta", "Beta"}, want: []string{},
		},
		{
			name: "another character keeps names apart", typed: []string{"alpha_one"}, fold: foldName,
			kept: []string{"Alpha One"}, want: []string{"alpha_one"},
		},
		{
			name: "the fold given decides", typed: []string{"alpha_one", "_"}, fold: foldSection,
			kept: []string{"Alpha One"}, matched: []string{"Alpha One"}, want: []string{"_"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := slices.Clone(tt.typed)
			names := newTypedNames(tt.typed, tt.fold)
			var matched []string
			for _, k := range tt.kept {
				if names.match(k) {
					matched = append(matched, k)
				}
			}
			if !slices.Equal(matched, tt.matched) {
				t.Errorf("matched %q, want %q", matched, tt.matched)
			}
			if got := names.notMatched(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("notMatched() = %#v, want %#v", got, tt.want)
			}
			if got, want := names.any(), tt.want != nil; got != want {
				t.Errorf("any() = %v, want %v", got, want)
			}
			if !slices.Equal(tt.typed, before) {
				t.Errorf("the names typed were changed to %q", tt.typed)
			}
		})
	}
}
