// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

//go:build unix

package errlog

import (
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// A named pipe with nobody reading it must not stop slyde from starting.
func TestPipeInPlaceOfTheLog(t *testing.T) {
	dir := t.TempDir()
	if err := unix.Mkfifo(filepath.Join(dir, "slyde.log"), 0o600); err != nil {
		t.Skip(err)
	}
	done := make(chan string, 1)
	go func() { done <- Open(dir).Path() }()
	select {
	case path := <-done:
		if path != "" {
			t.Errorf("the log is %q, want none", path)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("still waiting for the pipe")
	}
}
