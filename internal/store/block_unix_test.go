//go:build unix

package store

import (
	"os"
	"testing"
)

// block takes away the permission to read.
func block(t *testing.T, path string) (unblock func()) {
	t.Helper()
	if os.Getuid() == 0 {
		t.Skip("root can read anything")
	}
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	return func() { _ = os.Chmod(path, 0o600) }
}
