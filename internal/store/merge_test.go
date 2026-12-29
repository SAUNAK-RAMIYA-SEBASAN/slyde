// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
)

// running is a copy of slyde: a store and the options it uses.
type running struct {
	*Store
	t *testing.T
	o options.Options
}

func start(t *testing.T, dir string) *running {
	t.Helper()
	s := open(t, dir)
	o, err := s.LoadOptions()
	if err != nil {
		t.Fatal(err)
	}
	return &running{s, t, o}
}

// set changes one option and saves, as the app does.
func (r *running) set(id, value string) error {
	r.t.Helper()
	if err := r.o.Set(id, value); err != nil {
		r.t.Fatal(err)
	}
	return r.SaveOptions(r.o)
}

func (r *running) mustSet(id, value string) {
	r.t.Helper()
	if err := r.set(id, value); err != nil {
		r.t.Fatal(err)
	}
}

// wantSaved compares the file with the defaults plus these changes: id, value, id, value.
func wantSaved(t *testing.T, dir string, changes ...string) {
	t.Helper()
	want := options.Default()
	for i := 0; i < len(changes); i += 2 {
		if err := want.Set(changes[i], changes[i+1]); err != nil {
			t.Fatal(err)
		}
	}
	got, err := open(t, dir).LoadOptions()
	if err != nil {
		t.Error(err)
	}
	for _, spec := range options.Specs() {
		if got.Get(spec.ID) != want.Get(spec.ID) {
			t.Errorf("%s is %s in the file, want %s", spec.ID, got.Get(spec.ID), want.Get(spec.ID))
		}
	}
}

func TestHandEditSurvivesASave(t *testing.T) {
	dir := t.TempDir()
	r := start(t, dir)
	r.mustSet("volume", "10")
	write(t, dir, settingsName, `{"version":1,"volume":10,"time":77,"blind":true}`)
	r.mustSet("lines", "4")
	wantSaved(t, dir, "volume", "10", "time", "77", "blind", "on", "lines", "4")
	if r.o.Time == 77 {
		t.Error("the running copy changed")
	}
	// The running copy still has the old time, and must not write it with a later save.
	r.mustSet("volume", "20")
	r.mustSet("volume", "10")
	wantSaved(t, dir, "volume", "10", "time", "77", "blind", "on", "lines", "4")
}

func TestFileMadeAfterLaunch(t *testing.T) {
	dir := t.TempDir()
	r := start(t, dir)
	write(t, dir, settingsName, `{"version":1,"time":77}`)
	r.mustSet("volume", "10")
	wantSaved(t, dir, "volume", "10", "time", "77")
}

func TestTwoCopiesChangeSettings(t *testing.T) {
	dir := t.TempDir()
	a, b := start(t, dir), start(t, dir)
	a.mustSet("volume", "10")
	b.mustSet("time", "60")
	a.mustSet("blind", "on")
	b.mustSet("words", "25")
	wantSaved(t, dir, "volume", "10", "time", "60", "blind", "on", "words", "25")

	// The same option in both: the last save wins.
	a.mustSet("time", "15")
	wantSaved(t, dir, "volume", "10", "time", "15", "blind", "on", "words", "25")
	b.mustSet("time", "120")
	wantSaved(t, dir, "volume", "10", "time", "120", "blind", "on", "words", "25")
	// Back to a default is a change too.
	a.mustSet("time", "30")
	wantSaved(t, dir, "volume", "10", "time", "30", "blind", "on", "words", "25")
}

func TestSettingsDeletedMeanwhile(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, settingsName, `{"version":1,"time":77}`)
	r := start(t, dir)
	if err := os.Remove(filepath.Join(dir, settingsName)); err != nil {
		t.Fatal(err)
	}
	r.mustSet("volume", "10")
	wantSaved(t, dir, "volume", "10", "time", "77")
}

func TestSettingsDamagedMeanwhile(t *testing.T) {
	const damaged = `{"version":1,"time":99,`
	dir := t.TempDir()
	write(t, dir, settingsName, `{"version":1,"time":77}`)
	r := start(t, dir)
	write(t, dir, settingsName, damaged)

	// First it can't be renamed, so it must stay.
	inTheWay := mkdir(t, filepath.Join(dir, settingsName+".bad"))
	write(t, inTheWay, "file", "")
	if err := r.set("volume", "10"); err == nil || !strings.Contains(err.Error(), "could not be renamed") {
		t.Errorf("the error should say why: %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, settingsName)); string(b) != damaged {
		t.Errorf("the user's file changed: %q", b)
	}

	if err := os.RemoveAll(inTheWay); err != nil {
		t.Fatal(err)
	}
	r.mustSet("lines", "4")
	wantSaved(t, dir, "volume", "10", "time", "77", "lines", "4")
	if b, _ := os.ReadFile(filepath.Join(dir, settingsName+".bad")); string(b) != damaged {
		t.Errorf("the copy is %q", b)
	}
}

func TestSettingsLockedMeanwhile(t *testing.T) {
	dir := t.TempDir()
	r := start(t, dir)
	const edited = `{"version":1,"time":77}`
	write(t, dir, settingsName, edited)
	unblock := block(t, filepath.Join(dir, settingsName))
	if err := r.set("volume", "10"); err == nil || !strings.Contains(err.Error(), "can't be read") {
		t.Errorf("the error should say why: %v", err)
	}
	unblock()
	if b, _ := os.ReadFile(filepath.Join(dir, settingsName)); string(b) != edited {
		t.Errorf("the user's file changed: %q", b)
	}
	// The next save also has the change that failed.
	r.mustSet("lines", "4")
	wantSaved(t, dir, "volume", "10", "time", "77", "lines", "4")
}

func TestBadValuesInTheFileAreNotKept(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, settingsName, `{"version":1,"time":60}`)
	r := start(t, dir)
	write(t, dir, settingsName, `{"version":1,"time":-5,"mode":"zen","words":"many","blind":true}`)
	r.mustSet("volume", "10")
	// wantSaved fails if anything in the file is not allowed.
	wantSaved(t, dir, "volume", "10", "time", "60", "blind", "on")

	// Options that are not allowed are refused, and the file stays as it is.
	before, _ := os.ReadFile(filepath.Join(dir, settingsName))
	bad := r.o
	bad.Lines, bad.Volume = -1, 20
	if r.SaveOptions(bad) == nil {
		t.Error("saved a value that is not allowed")
	}
	if after, _ := os.ReadFile(filepath.Join(dir, settingsName)); string(after) != string(before) {
		t.Errorf("the file changed: %s", after)
	}
}

// At launch the app saves the repaired settings without changing any.
func TestRepairedSettingsAreWritten(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, settingsName, `{"version":1,"time":-5,"volume":10}`)
	s := open(t, dir)
	o, err := s.LoadOptions()
	if err == nil {
		t.Fatal("no error for a bad value")
	}
	if err := s.SaveOptions(o); err != nil {
		t.Fatal(err)
	}
	wantSaved(t, dir, "volume", "10")
}

func TestLinkedSettingsAreMerged(t *testing.T) {
	dir, dotfiles := t.TempDir(), t.TempDir()
	write(t, dotfiles, "real.json", `{"version":1}`)
	link(t, filepath.Join(dotfiles, "real.json"), filepath.Join(dir, settingsName))
	r := start(t, dir)
	write(t, dotfiles, "real.json", `{"version":1,"time":77}`)
	r.mustSet("volume", "10")
	wantSaved(t, dir, "volume", "10", "time", "77")
	if !isLink(t, filepath.Join(dir, settingsName)) {
		t.Error("the link was replaced")
	}
}

const oddBests = `{"version":1,"bests":{"time-15":{"wpm":-70},"time-30":{"wpm":50}}}`

func TestOddBestsAreCopiedBeforeSaving(t *testing.T) {
	for _, linked := range []bool{false, true} {
		dir := t.TempDir()
		realDir, name := dir, bestsName
		if linked {
			realDir, name = t.TempDir(), "real.json"
			link(t, filepath.Join(realDir, name), filepath.Join(dir, bestsName))
		}
		write(t, realDir, name, oddBests)
		s := open(t, dir)
		if exists(realDir, name+".bad") {
			t.Error("copied although nothing was saved")
		}
		for i := range 2 { // the second save must not replace the copy with the clean file
			if _, _, err := s.Submit("words-10", Best{WPM: 40 + float64(i), At: noon}); err != nil {
				t.Fatal(err)
			}
			if b, _ := os.ReadFile(filepath.Join(realDir, name+".bad")); string(b) != oddBests {
				t.Errorf("save %d: the copy is %q", i, b)
			}
		}
		next := open(t, dir)
		for key, want := range map[string]float64{"time-30": 50, "words-10": 41} {
			if b, _ := next.Best(key); b.WPM != want {
				t.Errorf("%s is %v, want %v", key, b.WPM, want)
			}
		}
		if entries := listDir(realDir); len(entries) != 2 {
			t.Errorf("left behind: %v", entries)
		}
	}
}

func TestOddBestsStayIfTheyCannotBeCopied(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, bestsName, oddBests)
	inTheWay := mkdir(t, filepath.Join(dir, bestsName+".bad"))
	write(t, inTheWay, "file", "")
	s := open(t, dir)
	if _, _, err := s.Submit("words-10", Best{WPM: 40, At: noon}); err == nil {
		t.Error("no error")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, bestsName)); string(b) != oddBests {
		t.Errorf("the user's file changed: %q", b)
	}
	if entries := listDir(dir); len(entries) != 2 {
		t.Errorf("left behind: %v", entries)
	}
	if err := os.RemoveAll(inTheWay); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Submit("time-60", Best{WPM: 30, At: noon}); err != nil {
		t.Fatal(err)
	}
	if b, _ := open(t, dir).Best("words-10"); b.WPM != 40 || !exists(dir, bestsName+".bad") {
		t.Error("the kept best or the copy is missing")
	}
}

// Only what this copy changed counts, not what differs from the defaults.
func TestHandEditOfALoadedOptionSurvives(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, settingsName, `{"version":1,"time":77}`)
	r := start(t, dir)
	write(t, dir, settingsName, `{"version":1,"time":99}`)
	r.mustSet("volume", "10")
	wantSaved(t, dir, "volume", "10", "time", "99")
}

// The copy of odd bests must not come back later and replace a newer .bad file.
func TestOddBestsAreForgottenAfterSaving(t *testing.T) {
	const damaged = `{"version":1,"bests":`
	dir := t.TempDir()
	write(t, dir, bestsName, oddBests)
	s := open(t, dir)
	if _, _, err := s.Submit("words-10", Best{WPM: 40, At: noon}); err != nil {
		t.Fatal(err)
	}
	write(t, dir, bestsName, damaged)
	if _, _, err := s.Submit("words-10", Best{WPM: 41, At: noon}); err == nil {
		t.Error("no error about the damaged file")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, bestsName+".bad")); string(b) != damaged {
		t.Errorf("the copy is %q", b)
	}
}
