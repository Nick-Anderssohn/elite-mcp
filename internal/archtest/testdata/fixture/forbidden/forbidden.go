// Package forbidden makes three imports its row does not allow.
package forbidden

import (
	"net/http"

	"example.com/fixture/base"
	"example.com/fixture/clean"
	"example.org/sdk/sub"
	"example.org/sdkextra"
)

// Use touches every import.
func Use() any { return []any{http.MethodGet, base.Value, clean.Use, sub.Y, sdkextra.Z} }
