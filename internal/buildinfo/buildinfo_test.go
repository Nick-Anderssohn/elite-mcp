package buildinfo

import "testing"

func TestIdent(t *testing.T) {
	tests := []struct {
		name    string
		version string
		want    string
	}{
		{"empty", "", "elite-mcp/dev"},
		{"whitespace only", " \t\n", "elite-mcp/dev"},
		{"plain version", "1.2.3", "elite-mcp/1.2.3"},
		{"trimmed version", " v0.1.0\n", "elite-mcp/v0.1.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Ident(tt.version); got != tt.want {
				t.Errorf("Ident(%q) = %q, want %q", tt.version, got, tt.want)
			}
		})
	}
}

func TestCurrent(t *testing.T) {
	old := Version
	t.Cleanup(func() { Version = old })

	for _, v := range []string{"dev", "", "2.0.0"} {
		Version = v
		if got, want := Current(), Ident(v); got != want {
			t.Errorf("Current() with Version %q = %q, want %q", v, got, want)
		}
	}
}
