// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

//go:build unix

package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
)

func TestPermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "slyde")
	s := open(t, dir)
	if err := s.SaveOptions(options.Default()); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]os.FileMode{dir: 0o700, filepath.Join(dir, settingsName): 0o600} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != want {
			t.Errorf("%s is %o, want %o", path, got, want)
		}
	}
}

func TestReadOnlyFolder(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root can write anywhere")
	}
	dir := t.TempDir()
	write(t, dir, settingsName, `{"version":1,"volume":7}`)
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	s := open(t, dir)
	o, err := s.LoadOptions()
	if err != nil || o.Volume != 7 {
		t.Fatalf("read-only settings were not read: %v", err)
	}
	if s.SaveOptions(o) == nil {
		t.Error("no error for a save in a read-only folder")
	}
}
