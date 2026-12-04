package goroutine

import "testing"

// TestStart may start a goroutine: it is in a test file.
func TestStart(t *testing.T) {
	done := make(chan struct{})
	go func() { close(done) }()
	<-done
}
