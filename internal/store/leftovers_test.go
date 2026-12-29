// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
)

// old makes a file or folder look two hours old.
func old(t *testing.T, path string) {
	t.Helper()
	age(t, path, 2*time.Hour)
}

func age(t *testing.T, path string, by time.Duration) {
	t.Helper()
	when := time.Now().Add(-by)
	if err := os.Chtimes(path, when, when); err != nil {
		t.Fatal(err)
	}
}

func TestLeftoversAreRemoved(t *testing.T) {
	dir := t.TempDir()
	names := []string{"settings.json.1.tmp", "settings.json.4294967295.tmp", "bests.json.0123456789.tmp"}
	// One with the name that a save really uses.
	f, err := os.CreateTemp(dir, bestsName+".*"+tempSuffix)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	names = append(names, filepath.Base(f.Name()))
	for _, name := range names {
		write(t, dir, name, "half a fi")
		old(t, filepath.Join(dir, name))
	}
	write(t, dir, settingsName, `{"version":1,"volume":7}`)
	write(t, dir, bestsName, `{"version":1,"bests":{"time-30":{"wpm":50}}}`)
	old(t, filepath.Join(dir, settingsName))
	old(t, filepath.Join(dir, bestsName))

	s := open(t, dir)
	for _, name := range names {
		if exists(dir, name) {
			t.Errorf("%s is still there", name)
		}
	}
	if o, err := s.LoadOptions(); err != nil || o.Volume != 7 {
		t.Errorf("the settings were touched: %v", err)
	}
	if b, _ := s.Best("time-30"); b.WPM != 50 {
		t.Error("the bests were touched")
	}
}

func TestOtherNamesAreKept(t *testing.T) {
	names := []string{
		"settings.json.tmp", "settings.json..tmp", "settings.json", "settings.json.bad", "settings.json.123",
		"settings.json.12a4.tmp", "settings.json.abc.tmp", "settings.json.-12.tmp", "settings.json.+12.tmp",
		"settings.json. 12.tmp", "settings.json.12 .tmp", "settings.json.1.2.tmp", "settings.json.0x12.tmp",
		"settings.json.١٢٣.tmp", // digits, but not ours
		"settings.json.20261228120000.tmp", "settings.json.123.tmp.bak", "settings.json.123.tmp~",
		"settings.json.123.TMP", "Settings.json.123.tmp", "settings.jsonx123.tmp", "settings.json123.tmp",
		"settings_json.123.tmp", "my-settings.json.123.tmp", "settings.123.tmp", "123.tmp", "slyde.log.123.tmp",
		"bests.json.bad.123.tmp", "bests.json.x.tmp", "notes.json.123.tmp",
	}
	// Each in its own folder, because Windows and macOS ignore case in names.
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, name, "{}")
			old(t, filepath.Join(dir, name))
			open(t, dir)
			if !exists(dir, name) {
				t.Error("it was deleted")
			}
		})
	}
}

func TestAgeDecides(t *testing.T) {
	for name, c := range map[string]struct {
		age  time.Duration
		gone bool
	}{
		"just made":       {0, false},
		"59 minutes":      {59 * time.Minute, false},
		"61 minutes":      {61 * time.Minute, true},
		"clock set back":  {-2 * time.Hour, false},
		"clock far back":  {-20 * 365 * 24 * time.Hour, false},
		"left a year ago": {365 * 24 * time.Hour, true},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, "settings.json.123.tmp", "")
			age(t, filepath.Join(dir, "settings.json.123.tmp"), c.age)
			open(t, dir)
			if gone := !exists(dir, "settings.json.123.tmp"); gone != c.gone {
				t.Errorf("deleted: %v, want %v", gone, c.gone)
			}
		})
	}

	// Exactly one hour is not over one hour.
	dir, now := t.TempDir(), noon
	path := filepath.Join(dir, "settings.json.123.tmp")
	write(t, dir, "settings.json.123.tmp", "")
	if err := os.Chtimes(path, now.Add(-leftoverAge), now.Add(-leftoverAge)); err != nil {
		t.Fatal(err)
	}
	removeLeftovers(filepath.Join(dir, settingsName), now)
	if !exists(dir, "settings.json.123.tmp") {
		t.Error("deleted at exactly one hour")
	}
}

func TestFoldersAreKept(t *testing.T) {
	dir := t.TempDir()
	empty := mkdir(t, filepath.Join(dir, "settings.json.123.tmp"))
	full := mkdir(t, filepath.Join(dir, "bests.json.123.tmp"))
	write(t, full, "settings.json.456.tmp", "in a folder below")
	old(t, filepath.Join(full, "settings.json.456.tmp"))
	old(t, empty)
	old(t, full)
	open(t, dir)
	if !exists(dir, "settings.json.123.tmp") || !exists(full, "settings.json.456.tmp") {
		t.Error("a folder or something in it was deleted")
	}
}

func TestLinksWithATempNameAreKept(t *testing.T) {
	dir, elsewhere := t.TempDir(), t.TempDir()
	write(t, elsewhere, "precious", "keep me")
	old(t, filepath.Join(elsewhere, "precious"))
	links := map[string]string{
		"settings.json.1.tmp": filepath.Join(elsewhere, "precious"),
		"settings.json.2.tmp": elsewhere,
		"bests.json.3.tmp":    filepath.Join(elsewhere, "missing"),
	}
	for name, target := range links {
		link(t, target, filepath.Join(dir, name))
	}
	// A link's own time can't be set here, so move the clock forward instead.
	for _, name := range []string{settingsName, bestsName} {
		removeLeftovers(filepath.Join(dir, name), time.Now().Add(3*time.Hour))
	}
	for name := range links {
		if !isLink(t, filepath.Join(dir, name)) {
			t.Errorf("%s was deleted", name)
		}
	}
	if !exists(elsewhere, "precious") {
		t.Error("the file behind a link was deleted")
	}
}

// With a linked settings file, saves put their temp file next to the real one.
func TestLeftoversBehindALink(t *testing.T) {
	config, dotfiles := t.TempDir(), t.TempDir()
	write(t, dotfiles, "real.json", `{"version":1,"volume":7}`)
	link(t, filepath.Join(dotfiles, "real.json"), filepath.Join(config, settingsName))
	keep := map[string]string{"settings.json.1.tmp": dotfiles, "settings.json.2.tmp": config, "real.json.3.tmp": config, "real.json.x.tmp": dotfiles}
	for name, dir := range keep {
		write(t, dir, name, "")
		old(t, filepath.Join(dir, name))
	}
	write(t, dotfiles, "real.json.4.tmp", "")
	old(t, filepath.Join(dotfiles, "real.json.4.tmp"))

	s := open(t, config)
	if exists(dotfiles, "real.json.4.tmp") {
		t.Error("the leftover next to the real file is still there")
	}
	for name, dir := range keep {
		if !exists(dir, name) {
			t.Errorf("%s was deleted", name)
		}
	}
	if o, err := s.LoadOptions(); err != nil || o.Volume != 7 || !isLink(t, filepath.Join(config, settingsName)) {
		t.Errorf("the linked settings were touched: %v", err)
	}
}

func TestLeftoversWithNothingToRead(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	removeLeftovers(filepath.Join(missing, settingsName), time.Now())
	if exists(missing, "") {
		t.Error("the folder was made")
	}

	dir := t.TempDir()
	link(t, filepath.Join(missing, "real.json"), filepath.Join(dir, settingsName))
	link(t, bestsName, filepath.Join(dir, bestsName)) // to itself
	write(t, dir, "bests.json.1.tmp", "")
	old(t, filepath.Join(dir, "bests.json.1.tmp"))
	if _, err := Open(dir); err != nil {
		t.Error(err)
	}
	if !exists(dir, "bests.json.1.tmp") {
		t.Error("deleted although the link leads nowhere")
	}
}

// A save in another copy must not lose its temp file when this copy starts.
func TestOpenDuringSaves(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 20 {
			if err := s.SaveOptions(options.Default()); err != nil {
				t.Error(err)
			}
		}
	}()
	for {
		select {
		case <-done:
			return
		default:
			open(t, dir)
		}
	}
}
