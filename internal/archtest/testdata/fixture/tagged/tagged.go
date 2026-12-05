//go:build never

package tagged

import "net/http"

// Serve breaks two rules in a file no build includes.
func Serve() {
	go http.ListenAndServe("", nil)
}
