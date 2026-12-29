// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package store

import (
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

// lockHandle locks the first byte without waiting. The file is empty, which Windows allows.
func lockHandle(f *os.File) error {
	const flags = windows.LOCKFILE_EXCLUSIVE_LOCK | windows.LOCKFILE_FAIL_IMMEDIATELY
	return windows.LockFileEx(windows.Handle(f.Fd()), flags, 0, 1, 0, &windows.Overlapped{})
}

func unlockHandle(f *os.File) error {
	return windows.UnlockFileEx(windows.Handle(f.Fd()), 0, 1, 0, &windows.Overlapped{})
}

func isBusy(err error) bool {
	return errors.Is(err, windows.ERROR_LOCK_VIOLATION) || errors.Is(err, windows.ERROR_IO_PENDING) ||
		errors.Is(err, windows.ERROR_SHARING_VIOLATION) // a virus scanner has it open
}
