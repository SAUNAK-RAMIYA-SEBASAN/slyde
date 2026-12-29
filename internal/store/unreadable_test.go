// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package store

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
)

// Not how slyde would write it, so any save shows up.
const handMade = `{ "volume": 7,   "version": 1 }`

// block, in the block_*_test.go files, makes a file unreadable and returns how to undo that.

func TestUnreadableSettingsAreNeverWritten(t *testing.T) {
	for _, linked := range []bool{false, true} {
		name := "plain"
		if linked {
			name = "linked"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			real := filepath.Join(dir, settingsName)
			if linked {
				real = filepath.Join(t.TempDir(), "real.json")
				link(t, real, filepath.Join(dir, settingsName))
			}
			write(t, filepath.Dir(real), filepath.Base(real), handMade)
			before, err := os.Stat(real)
			if err != nil {
				t.Fatal(err)
			}
			unblock := block(t, real)

			s := open(t, dir)
			o, err := s.LoadOptions()
			if err == nil || errors.Is(err, ErrBadValues) || o != options.Default() {
				t.Fatalf("want the defaults and a read error, got volume %d: %v", o.Volume, err)
			}
			o.Volume = 9
			check := func(when string) {
				t.Helper()
				err := s.SaveOptions(o)
				if err == nil || !strings.Contains(err.Error(), "can't be read") {
					t.Errorf("%s: the error should say why: %v", when, err)
				}
				if got, err := s.LoadOptions(); err != nil || got != o {
					t.Errorf("%s: the choice was not kept for this run: %v", when, err)
				}
			}
			check("while blocked")
			unblock()
			// This is the dangerous moment: now a save would work.
			check("after it")

			b, err := os.ReadFile(real)
			if err != nil || string(b) != handMade {
				t.Errorf("the user's file changed: %q, %v", b, err)
			}
			after, err := os.Stat(real)
			if err != nil || !os.SameFile(before, after) || !after.ModTime().Equal(before.ModTime()) {
				t.Errorf("the user's file was replaced: %v", err)
			}
			for _, d := range []string{dir, filepath.Dir(real)} {
				if entries := listDir(d); len(entries) != 1 {
					t.Errorf("left behind: %v", entries)
				}
			}

			// The next run reads the user's settings and can save again.
			next := open(t, dir)
			o, err = next.LoadOptions()
			if err != nil || o.Volume != 7 {
				t.Fatalf("next run: volume %d, %v", o.Volume, err)
			}
			o.Volume = 8
			if err := next.SaveOptions(o); err != nil {
				t.Error(err)
			}
		})
	}
}

// Reading works in the second LoadOptions, but the app already runs with the defaults.
func TestReadingLaterDoesNotAllowSaving(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, settingsName, handMade)
	unblock := block(t, filepath.Join(dir, settingsName))
	s := open(t, dir)
	if _, err := s.LoadOptions(); err == nil {
		t.Fatal("no error for unreadable settings")
	}
	unblock()
	if _, err := s.LoadOptions(); err != nil {
		t.Fatal(err)
	}
	if s.SaveOptions(options.Default()) == nil {
		t.Error("saved in a run that started without the user's settings")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, settingsName)); string(b) != handMade {
		t.Errorf("the user's file changed: %q", b)
	}
}

func TestSettingsBlockedForAMoment(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, settingsName, handMade)
	// A busy machine can wake up too late, so one success in a few tries is enough.
	for range 5 {
		unblock := block(t, filepath.Join(dir, settingsName))
		s := open(t, dir)
		done := make(chan struct{})
		go func() {
			defer close(done)
			time.Sleep(retryWait * 3 / 2)
			unblock()
		}()
		o, err := s.LoadOptions()
		<-done
		if err != nil {
			continue
		}
		if o.Volume != 7 {
			t.Errorf("volume %d", o.Volume)
		}
		if err := s.SaveOptions(o); err != nil {
			t.Errorf("settings that were read in the end can be saved: %v", err)
		}
		return
	}
	t.Error("never tried again")
}

func TestOnlyWrongValuesAreErrBadValues(t *testing.T) {
	const good, damaged = `{"version":1,"volume":7}`, `{"version":1,`
	for name, c := range map[string]struct {
		settings, bests string // "" means no file
		bad, anyErr     bool
	}{
		"all good":              {good, `{"version":1,"bests":{}}`, false, false},
		"no files":              {"", "", false, false},
		"value not allowed":     {`{"version":1,"time":-5}`, "", true, true},
		"value of wrong type":   {`{"version":1,"time":"x"}`, "", true, true},
		"damaged settings":      {damaged, "", false, true},
		"unknown version":       {`{"version":2,"time":-5}`, "", false, true},
		"damaged bests":         {good, damaged, false, true},
		"damaged bests only":    {"", damaged, false, true},
		"both damaged":          {damaged, damaged, false, true},
		"wrong value and bests": {`{"version":1,"time":-5}`, damaged, true, true},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if c.settings != "" {
				write(t, dir, settingsName, c.settings)
			}
			if c.bests != "" {
				write(t, dir, bestsName, c.bests)
			}
			s := open(t, dir)
			o, err := s.LoadOptions()
			if errors.Is(err, ErrBadValues) != c.bad || (err != nil) != c.anyErr {
				t.Errorf("got %v", err)
			}
			// The file was read, so saving is allowed.
			if err := s.SaveOptions(o); err != nil {
				t.Error(err)
			}
			if b, _ := os.ReadFile(filepath.Join(dir, settingsName)); !bytes.Contains(b, []byte(`"volume"`)) {
				t.Errorf("not saved: %q", b)
			}
		})
	}
}

// A damaged file that can't be renamed is the user's only copy.
func TestDamagedSettingsThatCannotBeRenamedAreKept(t *testing.T) {
	for name, text := range map[string]string{
		"cut short":       `{"version":1,"volume":7,`,
		"unknown version": `{"version":2,"volume":7}`,
		"too big":         `{"version":1}` + strings.Repeat(" ", maxFile),
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, settingsName, text)
			// A file can't take the place of a folder with something in it.
			inTheWay := mkdir(t, filepath.Join(dir, settingsName+".bad"))
			write(t, inTheWay, "file", "")

			s := open(t, dir)
			o, err := s.LoadOptions()
			if !errors.Is(err, errDamaged) || o != options.Default() {
				t.Fatalf("want the defaults and an error about damage, got %v", err)
			}
			o.Volume = 9
			for range 2 {
				if err := s.SaveOptions(o); err == nil || !strings.Contains(err.Error(), "could not be renamed") {
					t.Errorf("the error should say why: %v", err)
				}
				if got, err := s.LoadOptions(); err != nil || got != o {
					t.Errorf("the choice was not kept for this run: %v", err)
				}
				// The second time, renaming would work.
				if err := os.RemoveAll(inTheWay); err != nil {
					t.Fatal(err)
				}
			}
			if b, _ := os.ReadFile(filepath.Join(dir, settingsName)); string(b) != text {
				t.Errorf("the user's file changed: %.80q", b)
			}
			if entries := listDir(dir); len(entries) != 1 {
				t.Errorf("left behind: %v", entries)
			}

			// The next run can rename it, and then saves again.
			next := open(t, dir)
			if _, err := next.LoadOptions(); !errors.Is(err, errDamaged) || !exists(dir, settingsName+".bad") {
				t.Errorf("next run: not set aside: %v", err)
			}
			if err := next.SaveOptions(o); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestDamagedBestsThatCannotBeRenamedAreKept(t *testing.T) {
	const damaged = `{"version":1,"bests":{"time-15":{"wpm":70`
	dir := t.TempDir()
	write(t, dir, bestsName, damaged)
	inTheWay := mkdir(t, filepath.Join(dir, bestsName+".bad"))
	write(t, inTheWay, "file", "")
	s := open(t, dir)

	for i, key := range []string{"time-30", "time-60"} {
		isBest, _, err := s.Submit(key, Best{WPM: 50, At: noon})
		if !isBest || err == nil || !strings.Contains(err.Error(), "could not be renamed") {
			t.Errorf("save %d: is best %v, and the error should say why: %v", i, isBest, err)
		}
		if b, _ := s.Best(key); b.WPM != 50 {
			t.Errorf("%s was not kept in memory", key)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(dir, bestsName)); string(b) != damaged {
		t.Errorf("the user's file changed: %q", b)
	}
	if entries := listDir(dir); len(entries) != 2 {
		t.Errorf("left behind: %v", entries)
	}

	// Now it can be renamed, so the next save works and includes what was kept.
	if err := os.RemoveAll(inTheWay); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Submit("words-10", Best{WPM: 40, At: noon}); !errors.Is(err, errDamaged) || errors.Is(err, errStillThere) {
		t.Errorf("want only the news that the file was set aside: %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, bestsName+".bad")); string(b) != damaged {
		t.Errorf("the copy is %q", b)
	}
	next := open(t, dir)
	for key, want := range map[string]float64{"time-30": 50, "time-60": 50, "words-10": 40} {
		if b, _ := next.Best(key); b.WPM != want {
			t.Errorf("%s: saved %v, want %v", key, b.WPM, want)
		}
	}
	if _, _, err := s.Submit("words-10", Best{WPM: 41, At: noon}); err != nil {
		t.Error(err)
	}
}
