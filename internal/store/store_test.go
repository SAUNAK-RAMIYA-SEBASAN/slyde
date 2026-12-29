// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
)

var noon = time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)

func open(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func write(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func exists(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

// listDir returns the names in a folder without the lock file, which always stays.
func listDir(dir string) []string {
	var names []string
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.Name() != lockName {
			names = append(names, e.Name())
		}
	}
	return names
}

func TestFolders(t *testing.T) {
	home := t.TempDir()
	t.Setenv("SLYDE_HOME", home)
	config, err1 := ConfigDir()
	state, err2 := StateDir()
	if config != home || state != home || err1 != nil || err2 != nil {
		t.Errorf("got %q %q %v %v", config, state, err1, err2)
	}

	t.Setenv("SLYDE_HOME", "")
	if userConfig, err := os.UserConfigDir(); err == nil {
		if got, _ := ConfigDir(); got != filepath.Join(userConfig, "slyde") {
			t.Errorf("ConfigDir is %q", got)
		}
	}
	if userCache, err := os.UserCacheDir(); err == nil {
		if got, _ := StateDir(); got != filepath.Join(userCache, "slyde") {
			t.Errorf("StateDir is %q", got)
		}
	}
}

func TestKey(t *testing.T) {
	for want, got := range map[string]string{
		"time-30":     Key("time", 30, false, false),
		"words-50-p":  Key("words", 50, true, false),
		"words-50-n":  Key("words", 50, false, true),
		"time-60-p-n": Key("time", 60, true, true),
	} {
		if got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
}

func TestOptionsRoundTrip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new", "folder")
	s := open(t, dir)
	if o, err := s.LoadOptions(); err != nil || o != options.Default() {
		t.Fatalf("a new install gave %+v, %v", o, err)
	}
	want := options.SingleLineLook(options.Default())
	want.Volume, want.CaretBlink = 0, false
	for range 2 { // the second save replaces a file
		if err := s.SaveOptions(want); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := open(t, dir).LoadOptions(); err != nil || got != want {
		t.Fatalf("got %+v, %v", got, err)
	}
	entries := listDir(dir)
	if len(entries) != 1 {
		t.Errorf("left behind: %v", entries)
	}
}

func TestSaveRefusesBadOptions(t *testing.T) {
	dir := t.TempDir()
	o := options.Default()
	o.Volume = -1
	if err := open(t, dir).SaveOptions(o); err == nil || exists(dir, settingsName) {
		t.Fatalf("saved a negative volume, %v", err)
	}
}

func TestSettingsWithSomeBadValues(t *testing.T) {
	for name, c := range map[string]struct {
		text string
		bad  string
	}{
		"missing fields": {`{"version":1,"volume":7}`, ""},
		"unknown field":  {`{"version":1,"volume":7,"from_newer":"red"}`, ""},
		"no version":     {`{"volume":7}`, ""},
		"not allowed":    {`{"version":1,"volume":7,"time":-5,"mode":"zen"}`, ": mode, time"},
		"wrong type":     {`{"version":1,"time":"soon","volume":7}`, ": time"},
		"not whole":      {`{"version":1,"time":30.5,"volume":7}`, ": time"},
		"too big":        {`{"version":1,"time":1e999,"volume":7}`, ": time"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, settingsName, c.text)
			want := options.Default()
			want.Volume = 7
			got, err := open(t, dir).LoadOptions()
			if got != want {
				t.Errorf("got %+v", got)
			}
			if (err == nil) != (c.bad == "") || err != nil && !strings.HasSuffix(err.Error(), c.bad) {
				t.Errorf("error is %v", err)
			}
			if !exists(dir, settingsName) {
				t.Error("the file was moved")
			}
		})
	}
}

var damaged = map[string]string{
	"empty":         "",
	"cut off":       `{"version":1,"vol`,
	"list":          `[1,2]`,
	"extra text":    `{"version":1} {}`,
	"newer version": `{"version":2}`,
	"bad version":   `{"version":"one"}`,
	"binary":        "\x00\xff\xfe",
	"huge":          `{"version":1,"x":"` + strings.Repeat("x", maxFile) + `"}`,
	"deep":          strings.Repeat("[", 60_000),
}

func TestDamagedFiles(t *testing.T) {
	for name, text := range damaged {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			for _, file := range []string{settingsName, bestsName} {
				write(t, dir, file, text)
				write(t, dir, file+".bad", "older")
			}
			s := open(t, dir)
			o, err := s.LoadOptions()
			if o != options.Default() {
				t.Errorf("got %+v", o)
			}
			for _, file := range []string{settingsName, bestsName} {
				if err == nil || !strings.Contains(err.Error(), file+".bad") {
					t.Errorf("the error does not mention %s: %v", file, err)
				}
				if exists(dir, file) {
					t.Errorf("%s is still there", file)
				}
				if b, _ := os.ReadFile(filepath.Join(dir, file+".bad")); string(b) != text {
					t.Errorf("%s.bad does not hold the damaged file", file)
				}
			}
			if _, err := s.LoadOptions(); err != nil {
				t.Errorf("reported twice: %v", err)
			}
			if _, _, err := s.Submit("time-30", Best{WPM: 50, At: noon}); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestExactSizeLimit(t *testing.T) {
	dir := t.TempDir()
	text := `{"version":1,"volume":7}`
	write(t, dir, settingsName, text+strings.Repeat(" ", maxFile-len(text)))
	if o, err := open(t, dir).LoadOptions(); err != nil || o.Volume != 7 {
		t.Fatalf("64 KiB exactly was refused: %v", err)
	}
}

func TestMemoryOnly(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	write(t, filepath.Dir(file), "file", "")
	for _, dir := range []string{"", file} {
		s, err := Open(dir)
		if s == nil || err == nil {
			t.Fatalf("%q: %v, %v", dir, s, err)
		}
		o, err := s.LoadOptions()
		if err != nil || o != options.Default() {
			t.Error(o, err)
		}
		o.Volume = 9
		if err := s.SaveOptions(o); err != nil {
			t.Error(err)
		}
		if got, _ := s.LoadOptions(); got.Volume != 9 {
			t.Error("settings were not kept in memory")
		}
		if isBest, _, err := s.Submit("time-30", Best{WPM: 50}); !isBest || err != nil {
			t.Error(isBest, err)
		}
		if b, ok := s.Best("time-30"); !ok || b.WPM != 50 {
			t.Error("the best was not kept in memory")
		}
	}
}

// A folder in place of each file makes every read and save fail, on every system and
// also for root, unlike a read-only folder.
func TestFailedSavesStayInMemory(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{settingsName, bestsName} {
		if err := os.MkdirAll(filepath.Join(dir, name, "sub"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	s := open(t, dir)
	o, err := s.LoadOptions()
	if err == nil {
		t.Error("no error for unreadable settings")
	}
	o.Volume = 9
	if s.SaveOptions(o) == nil {
		t.Error("no error for a failed save")
	}
	if got, _ := s.LoadOptions(); got.Volume != 9 {
		t.Error("settings were lost")
	}
	if _, _, err := s.Submit("time-30", Best{WPM: 50, At: noon}); err == nil {
		t.Error("no error for a failed save")
	}
	if b, _ := s.Best("time-30"); b.WPM != 50 {
		t.Error("the best was lost")
	}
	if entries := listDir(dir); len(entries) != 2 {
		t.Errorf("left behind: %v", entries)
	}

	// Once the problem is gone, the next save includes what was kept.
	if err := os.RemoveAll(filepath.Join(dir, bestsName)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Submit("time-60", Best{WPM: 40, At: noon}); err != nil {
		t.Fatal(err)
	}
	if b, _ := open(t, dir).Best("time-30"); b.WPM != 50 {
		t.Error("the kept best was not saved later")
	}
}

func TestSubmit(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir)
	steps := []struct {
		wpm, acc float64
		isBest   bool
		maxAcc   float64
	}{
		{50, 90, true, 90},
		{50, 90, false, 90}, // the same again
		{50, 91, true, 91},  // a tie, more accurate
		{40, 99, false, 99}, // slower, but the most accurate so far
		{60, 80, true, 99},
	}
	var before Best
	for i, c := range steps {
		in := Best{WPM: c.wpm, Accuracy: c.acc, At: noon.Add(time.Duration(i) * time.Hour)}
		isBest, previous, err := s.Submit("time-30", in)
		if err != nil || isBest != c.isBest || previous != before {
			t.Errorf("step %d: got %v, %+v, %v", i, isBest, previous, err)
		}
		before, _ = s.Best("time-30")
		if before.MaxAccuracy != c.maxAcc {
			t.Errorf("step %d: max accuracy %v", i, before.MaxAccuracy)
		}
		if isBest != before.At.Equal(in.At) {
			t.Errorf("step %d: the date is %v", i, before.At)
		}
		if saved, _ := open(t, dir).Best("time-30"); saved != before {
			t.Errorf("step %d: saved %+v, have %+v", i, saved, before)
		}
	}
	if _, ok := s.Best("time-60"); ok {
		t.Error("a best for a test that was never done")
	}
}

func TestSubmitRefusesNonsense(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir)
	good := Best{WPM: 50, At: noon}
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), -1} {
		for _, b := range []Best{{WPM: v}, {Raw: v}, {Accuracy: v}, {Consistency: v}} {
			if isBest, _, err := s.Submit("time-30", b); err == nil || isBest {
				t.Errorf("accepted %+v", b)
			}
		}
	}
	for _, key := range []string{"", strings.Repeat("k", maxKey+1)} {
		if _, _, err := s.Submit(key, good); err == nil {
			t.Errorf("accepted key %q", key)
		}
	}
	if _, _, err := s.Submit("time-30", Best{At: time.Date(12000, 1, 1, 0, 0, 0, 0, time.UTC)}); err == nil {
		t.Error("accepted the year 12000")
	}
	if exists(dir, bestsName) {
		t.Error("something was saved")
	}
}

func TestBadEntriesAreLeftOut(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, bestsName, `{"version":1,"extra":true,"bests":{
		"time-30":{"wpm":50,"accuracy":95,"new_field":1},
		"negative":{"wpm":-1},"too big":{"wpm":1e999},"text":{"wpm":"fast"},"list":[],"":{"wpm":1}}}`)
	s := open(t, dir)
	if len(s.bests) != 1 {
		t.Errorf("kept %v", s.bests)
	}
	if b, _ := s.Best("time-30"); b.WPM != 50 || b.MaxAccuracy != 95 {
		t.Errorf("got %+v", b)
	}
}

func TestTwoCopies(t *testing.T) {
	dir := t.TempDir()
	a, b := open(t, dir), open(t, dir)
	submit := func(s *Store, key string, wpm float64) (bool, Best) {
		isBest, previous, err := s.Submit(key, Best{WPM: wpm, At: noon})
		if err != nil {
			t.Fatal(err)
		}
		return isBest, previous
	}
	submit(a, "time-30", 70)
	submit(b, "words-50", 40)
	if isBest, previous := submit(b, "time-30", 60); isBest || previous.WPM != 70 {
		t.Errorf("the other copy's best was missed: %v, %+v", isBest, previous)
	}
	c := open(t, dir)
	x, _ := c.Best("time-30")
	y, _ := c.Best("words-50")
	if x.WPM != 70 || y.WPM != 40 {
		t.Errorf("saved %v and %v", x.WPM, y.WPM)
	}
}

func TestAtMost500Bests(t *testing.T) {
	bests := map[string]Best{}
	for i := range 510 {
		bests[fmt.Sprint("k", i)] = Best{At: noon.Add(time.Duration(i) * time.Minute)}
	}
	dropOldest(bests, "k0")
	_, first := bests["k0"]
	_, second := bests["k1"]
	_, last := bests["k509"]
	if len(bests) != maxBests || !first || second || !last {
		t.Errorf("%d left, %v %v %v", len(bests), first, second, last)
	}
}

// 500 bests with long numbers do not fit in 64 KiB. The file must never grow so big
// that slyde itself would call it damaged.
func TestSavedBestsCanBeReadBack(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir)
	for i := range 600 {
		v := 100 + float64(i)/7
		s.bests[fmt.Sprintf("words-%d-p-n", 1000+i)] = Best{WPM: v, Raw: v, Accuracy: v / 3, Consistency: v / 3,
			MaxAccuracy: v / 3, At: noon.Add(time.Duration(i)*time.Minute + 123456789)}
	}
	if _, _, err := s.Submit("time-30", Best{WPM: 50}); err != nil { // the oldest of all
		t.Fatal(err)
	}
	again := open(t, dir)
	if _, err := again.LoadOptions(); err != nil {
		t.Fatal(err)
	}
	_, submitted := again.Best("time-30")
	_, newest := again.Best("words-1599-p-n")
	if !submitted || !newest || len(again.bests) < 250 {
		t.Errorf("%d bests read back, %v %v", len(again.bests), submitted, newest)
	}
	t.Logf("%d bests with long numbers fit", len(again.bests))
}

func TestConcurrentUse(t *testing.T) {
	s := open(t, t.TempDir())
	var wg sync.WaitGroup
	for g := range 4 {
		wg.Go(func() {
			for i := range 5 {
				if _, _, err := s.Submit("time-30", Best{WPM: float64(g*10 + i), At: noon}); err != nil {
					t.Error(err)
				}
				if err := s.SaveOptions(options.Default()); err != nil {
					t.Error(err)
				}
				if _, err := s.LoadOptions(); err != nil {
					t.Error(err)
				}
				s.Best("time-30")
			}
		})
	}
	wg.Wait()
	if b, _ := s.Best("time-30"); b.WPM != 34 {
		t.Errorf("best is %v", b.WPM)
	}
}

// The app asks for a best on the last key of a test, while an older save may still be running.
func TestBestDoesNotWaitForASave(t *testing.T) {
	s := open(t, t.TempDir())
	if _, _, err := s.Submit("time-30", Best{WPM: 50, At: noon}); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock() // every save holds this from start to end
	defer s.mu.Unlock()
	got := make(chan Best, 1)
	go func() {
		b, _ := s.Best("time-30")
		got <- b
	}()
	select {
	case b := <-got:
		if b.WPM != 50 {
			t.Errorf("got %v", b.WPM)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Best waits for the save")
	}
}

// For the race detector: reading while saves add, merge and drop bests.
func TestBestDuringSaves(t *testing.T) {
	dir := t.TempDir()
	stores := []*Store{open(t, dir), open(t, dir)}
	for i := range maxBests {
		stores[0].bests[fmt.Sprint("old-", i)] = Best{WPM: 100.0 / 3, Raw: 100.0 / 3, Accuracy: 100.0 / 3, Consistency: 100.0 / 3, At: noon}
	}
	done := make(chan struct{})
	var readers, writers sync.WaitGroup
	for _, s := range stores {
		readers.Go(func() {
			for {
				select {
				case <-done:
					return
				default:
					s.Best("time-30")
					s.Best("old-1")
				}
			}
		})
		writers.Go(func() {
			for i := range 10 {
				if _, _, err := s.Submit(fmt.Sprint("time-", 30+i), Best{WPM: 50, At: noon.Add(time.Hour)}); err != nil {
					t.Error(err)
				}
			}
		})
	}
	writers.Wait()
	close(done)
	readers.Wait()
	if b, ok := stores[0].Best("time-39"); !ok || b.WPM != 50 {
		t.Error("the last best is missing")
	}
}

func TestFileFormat(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir)
	if err := s.SaveOptions(options.Default()); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Submit("time-30", Best{WPM: 50, At: noon}); err != nil {
		t.Fatal(err)
	}
	for name, field := range map[string]string{settingsName: "caret_blink", bestsName: "bests"} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		if m["version"] != 1.0 || m[field] == nil {
			t.Errorf("%s holds %s", name, b)
		}
	}
}

func TestRenameGivesUp(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "from", "")
	if err := os.MkdirAll(filepath.Join(dir, "to", "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	err := rename(filepath.Join(dir, "from"), filepath.Join(dir, "to"))
	if err == nil || errors.Is(err, os.ErrNotExist) {
		t.Fatalf("got %v", err)
	}
	if took := time.Since(start); took < retries*retryWait {
		t.Errorf("gave up after %v", took)
	}
}
