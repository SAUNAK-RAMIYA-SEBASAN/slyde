// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package store

import (
	"os"
	"path/filepath"
	"time"
)

const (
	lockName  = "slyde.lock"
	lockWait  = 500 * time.Millisecond // after this, save without the lock
	lockRetry = time.Millisecond
	lockPause = 3 * time.Millisecond // longer than lockRetry, so a waiting copy gets its turn
)

// lock keeps other copies of slyde away from the JSON files until unlock is called. If that
// doesn't work, the caller goes on without it, because a save must never be lost for a lock.
//
// The lock file is never deleted. Otherwise two copies could each lock a different one.
func (s *Store) lock() (unlock func()) {
	if s.dir == "" {
		return func() {}
	}
	f := lockFile(filepath.Join(s.dir, lockName))
	if f == nil {
		return func() {}
	}
	return func() {
		_ = unlockHandle(f)
		_ = f.Close()
		// Without this, a copy that saves again and again would hardly ever let others in.
		time.Sleep(lockPause)
	}
}

// lockFile returns the locked file, or nil if there was no way to lock it in time. The system
// frees the lock when the file is closed or the program ends, even in a crash.
func lockFile(path string) *os.File {
	for start := time.Now(); ; time.Sleep(lockRetry) {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
		if err == nil {
			if err = lockHandle(f); err == nil {
				return f
			}
			_ = f.Close()
		}
		// Waiting helps only if someone else has it, not if this disk has no locks.
		if !isBusy(err) || time.Since(start) >= lockWait {
			return nil
		}
	}
}
