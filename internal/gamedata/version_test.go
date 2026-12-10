package gamedata

import "testing"

// TestVersionAtLeast checks the order of game versions: number by number
// from the left, a number left out counting as 0, spaces around a version
// dropped; and that a text that is not numbers is at least nothing and
// nothing is at least it.
func TestVersionAtLeast(t *testing.T) {
	for _, tc := range []struct {
		version, least string
		want           bool
	}{
		{"4.5.0.0", "4.5.0.0", true},
		{"4.5.0.1", "4.5.0.0", true},
		{"4.5.0.0", "4.5.0.1", false},
		{"4.5.1.0", "4.5.0.9", true},
		{"4.6.0.0", "4.5.9.9", true},
		{"5.0.0.0", "4.9.9.9", true},
		{"4.4.2.1", "4.5.0.0", false},
		{"3.8.0.407", "4.0.0.0", false},
		{"4.0.0.1701", "4.0.0.200", true},
		{"4.10.0.0", "4.9.0.0", true},
		{"4.9.0.0", "4.10.0.0", false},
		{"4.5", "4.5.0.0", true},
		{"4.5.0.0", "4.5", true},
		{"4.5", "4.5.0.1", false},
		{"5", "4.5.0.0", true},
		{"4", "4.0.0.0", true},
		{"04.05.00.00", "4.5.0.0", true},
		{"4.5.0.0", "04.05.00.01", false},
		{"  4.5.0.0 ", "4.5.0.0", true},
		{"4.5.0.0", " 4.5.0.0\t", true},
		{"123456789012345678901234567890.0", "4.5.0.0", true},
		{"4.5.0.0", "123456789012345678901234567890", false},

		{"", "", false},
		{"", "4.5.0.0", false},
		{"4.5.0.0", "", false},
		{" ", "0", false},
		{"0", "0", true},
		{"4.5.0.0 EDH", "4.5.0.0", false},
		{"4.5.0.0", "4.5.0.0 EDH", false},
		{"v4.5.0.0", "4.5.0.0", false},
		{"4..5", "4.5", false},
		{"4.5.", "4.5", false},
		{".4.5", "4.5", false},
		{"4.-5", "4.0", false},
		{"4.+5", "4.0", false},
		{"4,5,0,0", "4.5.0.0", false},
		{"4. 5", "4.5", false},
		{"٤.٥", "4.5", false},
		{"not a version", "4.5.0.0", false},
		{"4.5.0.0", "not a version", false},
	} {
		if got := VersionAtLeast(tc.version, tc.least); got != tc.want {
			t.Errorf("VersionAtLeast(%q, %q) = %v, want %v", tc.version, tc.least, got, tc.want)
		}
	}
}

// TestNewerUpdateThanChecked checks that a version is of a newer update
// than CheckedGameVersion when one of its first three numbers is above the
// checked one's, compared from the left, and that a hotfix of the checked
// version, the checked version, an older one and a text that is not numbers
// are not.
func TestNewerUpdateThanChecked(t *testing.T) {
	if CheckedGameVersion != "4.5.0.0" {
		t.Fatalf("CheckedGameVersion = %q; the cases below are written for 4.5.0.0", CheckedGameVersion)
	}
	for _, tc := range []struct {
		name     string
		versions []string
		want     bool
	}{
		{"hotfix", []string{"4.5.0.1", "4.5.0.9", "4.5.0.1701", " 4.5.0.2 ", "4.5.0.0.1"}, false},
		{"checked_version", []string{"4.5.0.0", "4.5", "4.5.0", "04.05.00.00"}, false},
		{"third_number", []string{"4.5.1.0", "4.5.1", "4.5.10.0", "4.5.1.0.0"}, true},
		{"second_number", []string{"4.6.0.0", "4.6", "4.10.0.0", "4.6.0.1"}, true},
		{"first_number", []string{"5.0.0.0", "5", "10.0.0.0", "5.0.0.1"}, true},
		{"older", []string{"4.4.2.1", "4.4.9.9", "4.0.0.1701", "3.8.0.407", "4", "0"}, false},
		{"not_numbers", []string{"", " ", "4.6.0.0 EDH", "v5.0.0.0", "5..0", "5.0.", "five", "4.6-beta"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, v := range tc.versions {
				if got := NewerUpdateThanChecked(v); got != tc.want {
					t.Errorf("NewerUpdateThanChecked(%q) = %v, want %v", v, got, tc.want)
				}
			}
		})
	}
	t.Run("checked_version_is_a_version", func(t *testing.T) {
		if !VersionAtLeast(CheckedGameVersion, CheckedGameVersion) {
			t.Errorf("CheckedGameVersion %q is not read as a version", CheckedGameVersion)
		}
	})
}
