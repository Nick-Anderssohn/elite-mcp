// Package skipped is inside a testdata folder, so the checker never sees it.
package skipped

import "net/http"

// Start would break two rules if it were checked.
func Start() { go http.ListenAndServe("", nil) }
