// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package store

import (
	"os"
	"testing"

	"golang.org/x/sys/windows"
)

// block opens the file without sharing it, as some editors, backups and virus scanners do.
// That did not stop reading on GitHub's machines, so it also locks what is in the file.
func block(t *testing.T, path string) (unblock func()) {
	t.Helper()
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	const shareNothing = 0
	h, err := windows.CreateFile(name, windows.GENERIC_READ, shareNothing, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	open := true
	unblock = func() {
		if open {
			open = false
			_ = windows.CloseHandle(h)
		}
	}
	t.Cleanup(unblock) // Windows can't delete the test's folder while the file is open
	const all = ^uint32(0)
	if err := windows.LockFileEx(h, windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, all, all, new(windows.Overlapped)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(path); err == nil {
		t.Fatal("the file can still be read, so this test proves nothing")
	}
	return unblock
}
