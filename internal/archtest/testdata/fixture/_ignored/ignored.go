// Package ignored is in a folder the go command ignores, and so does the checker.
package ignored

import "net/http"

// Start would break two rules if it were checked.
func Start() { go http.ListenAndServe("", nil) }
