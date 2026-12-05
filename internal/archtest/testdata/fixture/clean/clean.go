// Package clean imports only what its row allows. No violation.
package clean

import (
	"fmt"
	"net/url"

	"example.com/fixture/base"
	"example.org/sdk"
	"example.org/sdk/sub"
)

// Use touches every import.
func Use() string { return fmt.Sprint(url.URL{}, base.Value, sdk.X, sub.Y) }
