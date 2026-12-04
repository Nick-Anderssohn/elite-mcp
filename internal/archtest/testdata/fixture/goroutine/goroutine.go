// Package goroutine starts a goroutine outside a test file.
package goroutine

// Start breaks the rule.
func Start() {
	go func() {}()
}
