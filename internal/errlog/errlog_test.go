// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package errlog

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"testing"
	"time"
)

// openAt opens a log in a temporary folder with a clock the test controls.
func openAt(t *testing.T) (*Log, *time.Time) {
	t.Helper()
	l := Open(t.TempDir())
	if l.Path() == "" {
		t.Fatal("the log could not be opened")
	}
	now := time.Date(2026, 12, 28, 15, 4, 5, 0, time.UTC)
	l.now = func() time.Time { return now }
	return l, &now
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestErrorIsPlainText(t *testing.T) {
	t.Setenv("CLICOLOR_FORCE", "1")
	t.Setenv("COLORTERM", "truecolor")
	l, _ := openAt(t)
	l.Error("save settings", errors.New("disk full\nreally"), "try", 2)

	got := read(t, l.Path())
	for _, want := range []string{"2026/12/28 15:04:05", "ERROR", "save settings", "disk full", "try=2"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %q", want, got)
		}
	}
	if strings.Contains(got, "\x1b") {
		t.Errorf("escape codes in %q", got)
	}
	if filepath.Base(l.Path()) != "slyde.log" {
		t.Errorf("path is %s", l.Path())
	}
}

func TestRepeatsAreSkippedAndCounted(t *testing.T) {
	l, now := openAt(t)
	err := errors.New("disk full")
	for range 5 {
		l.Error("save", err)
	}
	l.Error("load", err)                 // another op
	l.Error("save", errors.New("other")) // another text
	if got := strings.Count(read(t, l.Path()), "\n"); got != 3 {
		t.Fatalf("%d lines, want 3", got)
	}

	*now = now.Add(59 * time.Second)
	l.Error("save", err)
	if got := strings.Count(read(t, l.Path()), "\n"); got != 3 {
		t.Fatalf("%d lines after 59 s, want 3", got)
	}

	*now = now.Add(time.Second)
	l.Error("save", err)
	if got := read(t, l.Path()); !strings.Contains(got, "skipped=5") {
		t.Fatalf("no skipped count in %q", got)
	}

	*now = now.Add(time.Minute)
	l.Error("save", err)
	if got := read(t, l.Path()); strings.Count(got, "skipped") != 1 {
		t.Fatalf("the count was not reset: %q", got)
	}
}

func TestRememberedErrorsAreLimited(t *testing.T) {
	l, _ := openAt(t)
	for i := range 3 * maxTracked {
		l.Error("op", fmt.Errorf("error %d", i))
	}
	if len(l.seen) > maxTracked {
		t.Fatalf("%d errors remembered", len(l.seen))
	}
}

func TestRotation(t *testing.T) {
	l, _ := openAt(t)
	old := l.Path() + ".1"
	if err := os.WriteFile(old, []byte("very old"), 0o600); err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("x", 10_000)
	for i := range 200 { // about 2 MB
		l.Error("op", fmt.Errorf("%d %s", i, long))
		for _, p := range []string{l.Path(), old} {
			if info, err := os.Stat(p); err == nil && info.Size() > maxFile {
				t.Fatalf("%s is %d bytes", p, info.Size())
			}
		}
	}
	if strings.Contains(read(t, old), "very old") {
		t.Error("the old file was not replaced")
	}
	if !strings.Contains(read(t, l.Path()), "err=\"199 ") {
		t.Error("the newest entry is missing")
	}
}

func TestPanic(t *testing.T) {
	l, _ := openAt(t)
	l.Panic("boom", debug.Stack())
	l.Panic("boom", debug.Stack())
	got := read(t, l.Path())
	if strings.Count(got, "value=boom") != 2 || !strings.Contains(got, "TestPanic") {
		t.Fatalf("got %q", got)
	}
}

func TestHugeEntryIsCut(t *testing.T) {
	l, _ := openAt(t)
	l.Panic("boom", []byte(strings.Repeat("line\n", 1<<20)))
	got := read(t, l.Path())
	if len(got) != maxEntry || !strings.HasSuffix(got, "\n") {
		t.Fatalf("%d bytes", len(got))
	}
}

func TestDiscardsWhenItCannotOpen(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	blocked := t.TempDir()
	if err := os.Mkdir(filepath.Join(blocked, fileName), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"", file, filepath.Join(file, "sub"), blocked} {
		l := Open(dir)
		if l == nil {
			t.Fatal("nil log")
		}
		if l.Path() != "" {
			t.Errorf("%q: path %q", dir, l.Path())
		}
		l.Error("op", errors.New("x"))
		l.Panic("x", nil)
		if err := l.Close(); err != nil {
			t.Error(err)
		}
	}
}

type badError struct{ text string }

func (e *badError) Error() string { return e.text }

func TestOddInput(t *testing.T) {
	var none *Log
	none.Error("op", errors.New("x"))
	none.Panic("x", nil)
	_ = none.Path()
	_ = none.Close()

	l, _ := openAt(t)
	l.Error("op", nil)
	if got := read(t, l.Path()); got != "" {
		t.Errorf("a nil error wrote %q", got)
	}
	var nilInside *badError
	l.Error("op", nilInside)
	l.Error("op", errors.New("odd"), "key without value")
	l.Panic(nil, nil)

	path := l.Path()
	before := read(t, path)
	_ = l.Close()
	l.Error("op", errors.New("after close"))
	if read(t, path) != before {
		t.Error("written after Close")
	}
}

func TestConcurrentUse(t *testing.T) {
	dir := t.TempDir()
	logs := []*Log{Open(dir), Open(dir)} // like two copies of slyde
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 25 {
				logs[g%2].Error("op", fmt.Errorf("%d-%d", g, i))
				_ = logs[g%2].Path()
			}
		})
	}
	wg.Wait()
	if got := strings.Count(read(t, logs[0].Path()), "\n"); got != 200 {
		t.Fatalf("%d lines, want 200", got)
	}
}
