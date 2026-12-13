package wt

import (
	"testing"
	"time"
)

// SetIOTimeout shortens the I/O timeout for the duration of the test.
// Tests that use it must not run in parallel.
func SetIOTimeout(t *testing.T, d time.Duration) {
	t.Helper()

	old := ioTimeout
	ioTimeout = d

	t.Cleanup(func() { ioTimeout = old })
}
