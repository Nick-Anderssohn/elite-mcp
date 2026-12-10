package gamedata

import "strings"

// CheckedGameVersion is the newest version of the game the server's tables
// and the texts that state the game's rules were checked against. It is
// raised when the game updates and everything that update changes has been
// followed, not before.
const CheckedGameVersion = "4.5.0.0"

// checkedNumbers is how many of a version's numbers name an update of the
// game: the fourth is a hotfix, which brings no new update.
const checkedNumbers = 3

// VersionAtLeast reports whether the game version version is at least
// least. A version is numbers separated by dots, such as "4.5.0.0"; spaces
// around it are dropped. Two versions are compared number by number from
// the left, a number one of them leaves out counting as 0, so "4.5" is at
// least "4.5.0.0" and "4.5.0.1" is not. It is false when either is not
// such numbers, so a text that is not a version is at least nothing and
// nothing is at least it.
//
// It is the one order of game versions.
func VersionAtLeast(version, least string) bool {
	v, ok := versionNumbers(version)
	if !ok {
		return false
	}
	l, ok := versionNumbers(least)
	if !ok {
		return false
	}
	return compareVersions(v, l, 0) >= 0
}

// NewerUpdateThanChecked reports whether the game version version is of a
// newer update than CheckedGameVersion: whether its first three numbers,
// compared from the left as VersionAtLeast compares them, are above the
// checked version's first three. A hotfix of the checked version, such as
// "4.5.0.1", is not newer; "4.5.1.0", "4.6.0.0" and "5.0.0.0" are. A text
// that is not a version is not newer.
func NewerUpdateThanChecked(version string) bool {
	v, ok := versionNumbers(version)
	if !ok {
		return false
	}
	c, _ := versionNumbers(CheckedGameVersion)
	return compareVersions(v, c, checkedNumbers) > 0
}

// versionNumbers reads a version as its numbers, each with its leading
// zeros taken off, so that numbers of any length compare without overflow;
// or false when, once spaces around it are dropped, it is not one or more
// runs of the digits 0 to 9 separated by single dots.
func versionNumbers(version string) ([]string, bool) {
	s := strings.TrimSpace(version)
	if s == "" {
		return nil, false
	}
	parts := strings.Split(s, ".")
	for i, p := range parts {
		if !isDigits(p) {
			return nil, false
		}
		parts[i] = strings.TrimLeft(p, "0")
	}
	return parts, true
}

// compareVersions compares two versions read by versionNumbers, number by
// number from the left, a number left out counting as 0, and returns -1, 0
// or 1. When n is above 0 only the first n numbers are compared.
func compareVersions(a, b []string, n int) int {
	count := max(len(a), len(b))
	if n > 0 {
		count = n
	}
	for i := range count {
		if c := compareNumbers(numberAt(a, i), numberAt(b, i)); c != 0 {
			return c
		}
	}
	return 0
}

// numberAt is the i-th number of a version read by versionNumbers, or 0's
// form, "", when the version leaves it out.
func numberAt(v []string, i int) string {
	if i < len(v) {
		return v[i]
	}
	return ""
}

// compareNumbers compares two whole numbers written in digits with no
// leading zeros, "" being 0: the longer is the larger, and two of one
// length compare as text.
func compareNumbers(a, b string) int {
	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}
	return strings.Compare(a, b)
}
