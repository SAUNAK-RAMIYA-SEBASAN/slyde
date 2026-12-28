package store

import (
	"syscall"
	"testing"
)

// block opens the file without sharing it, as some editors, backups and virus scanners do.
func block(t *testing.T, path string) (unblock func()) {
	t.Helper()
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	const shareNothing = 0
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ, shareNothing, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	open := true
	unblock = func() {
		if open {
			open = false
			_ = syscall.CloseHandle(h)
		}
	}
	t.Cleanup(unblock) // Windows can't delete the test's folder while the file is open
	return unblock
}
