// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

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
