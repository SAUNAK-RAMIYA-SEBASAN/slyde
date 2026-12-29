// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package store

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBestsAreSorted(t *testing.T) {
	dir := t.TempDir()
	want := []string{"time-10", "time-15-n", "time-30", "time-30-p", "time-30-n", "time-30-p-n", "time-120", "words-10-p-n", "words-50", "words-100"}
	s := open(t, dir)
	for i := range want {
		i = (i*7 + 3) % len(want) // mixed up
		if _, _, err := s.Submit(want[i], Best{WPM: float64(i), At: noon}); err != nil {
			t.Fatal(err)
		}
	}
	for name, s := range map[string]*Store{"same run": s, "next run": open(t, dir)} {
		list := s.Bests()
		if len(list) != len(want) {
			t.Fatalf("%s: got %d, want %d", name, len(list), len(want))
		}
		for i, e := range list {
			if key := Key(e.Mode, e.Limit, e.Punctuation, e.Numbers); key != want[i] || e.WPM != float64(i) || !e.At.Equal(noon) {
				t.Errorf("%s: place %d is %s with %v", name, i, key, e.Best)
			}
		}
	}
}

func TestNoBests(t *testing.T) {
	if list := open(t, t.TempDir()).Bests(); len(list) != 0 {
		t.Errorf("got %v", list)
	}
}

func TestOddKeysAreNotListedButStay(t *testing.T) {
	odd := []string{
		"time", "time-", "time-x", "time-030", "time-+30", "time--30", "time-30-", "time-30-x", "time-30-n-p", "time-30-p-p",
		"time-30-p-n-x", "Time-30", " time-30", "time-30 ", "words-50p", "text-30", "zen-0", "-30", "x",
		"time-0", "time-9", "time-3601", "words-0", "words-99999999", "time-99999999999999999999",
	}
	var file []string
	for _, key := range append(odd, "time-10", "time-3600") {
		file = append(file, fmt.Sprintf(`%q:{"wpm":50}`, key))
	}
	dir := t.TempDir()
	write(t, dir, bestsName, `{"version":1,"bests":{`+strings.Join(file, ",")+`}}`)
	s := open(t, dir)
	list := s.Bests()
	if len(list) != 2 || list[0].Limit != 10 || list[1].Limit != 3600 {
		t.Errorf("got %+v", list)
	}
	if _, _, err := s.Submit("words-10", Best{WPM: 40, At: noon}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, bestsName))
	for _, key := range odd {
		if !strings.Contains(string(b), fmt.Sprintf("%q:", key)) {
			t.Errorf("%q is gone from the file", key)
		}
	}
}

func TestBestsDoNotWaitForASave(t *testing.T) {
	s := open(t, t.TempDir())
	if _, _, err := s.Submit("time-30", Best{WPM: 50, At: noon}); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock() // every save holds this from start to end
	defer s.mu.Unlock()
	got := make(chan []Entry, 1)
	go func() { got <- s.Bests() }()
	select {
	case list := <-got:
		if len(list) != 1 {
			t.Errorf("got %v", list)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Bests waits for the save")
	}
}
