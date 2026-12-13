// Package archtest is the test that enforces the package boundaries and the
// no-goroutine rule.
//
// Everything lives in its test files. rules_test.go holds the one table that
// says what each package may import; it is the source of truth for the
// dependency rules. The tests parse every Go file in the module themselves, so
// a build tag cannot hide an import, and they also fail on a package missing
// from the table and on a go statement outside test files.
package archtest
