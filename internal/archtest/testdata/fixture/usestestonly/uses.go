// Package usestestonly imports a test-only package from non-test code.
package usestestonly

import "example.com/fixture/testonly"

// Use breaks the rule.
const Use = testonly.Help
