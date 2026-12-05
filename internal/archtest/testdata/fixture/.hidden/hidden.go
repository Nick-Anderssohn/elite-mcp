// Package hidden is in a folder the go command ignores, and so does the checker.
package hidden

import "net/http"

// Start would break two rules if it were checked.
func Start() { go http.ListenAndServe("", nil) }
