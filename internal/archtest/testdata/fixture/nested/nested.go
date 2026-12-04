// Package nested belongs to another module, so the checker skips it.
package nested

import "net/http"

// Start would break two rules if it were checked.
func Start() { go http.ListenAndServe("", nil) }
