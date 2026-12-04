// Package nethttp may import net/http and the packages under it. No violation.
package nethttp

import (
	"net/http"
	"net/http/httputil"
)

// Use touches every import.
func Use() any { return []any{http.MethodGet, httputil.DumpRequest} }
