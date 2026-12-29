// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package screens

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/engine"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
)

// sampleData is a believable 30 second test.
func sampleData() ResultData {
	var samples []engine.Sample
	for i := 1; i <= 30; i++ {
		x := float64(i)
		s := engine.Sample{At: x, WPM: 92 + 14*math.Sin(x/6) - 20/x, Raw: 98 + 22*math.Sin(x*1.3)}
		if i%7 == 0 {
			s.Errors = i / 7
		}
		samples = append(samples, s)
	}
	return ResultData{
		Result: engine.Result{
			Config: engine.Config{Mode: engine.ModeTime, Limit: 30, Stop: engine.StopLetter}, Duration: 30 * time.Second,
			WPM: 100.6, Raw: 104.2, Accuracy: 96.99, Consistency: 87.9, Correct: 252, Incorrect: 6, Extra: 1, Missed: 2, Samples: samples,
		},
		Options: options.Default(), BestWPM: 97, IsBest: true,
	}
}

func resultsFrame(d ResultData, w, h int) ui.Frame {
	s := NewResults(d, testTheme())
	s.SetSize(w, h)
	return s.Frame()
}

func TestResultsPictures(t *testing.T) {
	invalid := sampleData()
	invalid.Result.Validity, invalid.IsBest = engine.LowAccuracy, false
	invalid.Result.Accuracy = 41.2
	own := sampleData()
	own.TextName, own.BestWPM, own.IsBest = "a very long file name indeed.txt", 0, false
	own.Result.Config = engine.Config{Mode: engine.ModeText}
	for name, d := range map[string]ResultData{"results": sampleData(), "results-invalid": invalid, "results-own-text": own} {
		for _, size := range sizes {
			f := resultsFrame(d, size[0], size[1])
			checkFrame(t, f, size[0], size[1])
			golden(t, fmt.Sprintf("%s-%dx%d", name, size[0], size[1]), f)
		}
	}
	golden(t, "results-tall-60x30", resultsFrame(sampleData(), 60, 30))
}

func TestResultsNumbers(t *testing.T) {
	for v, want := range map[float64]string{99.9: "99", 100: "100", 57.99999999999999: "58", 0: "0", math.NaN(): "0", math.Inf(1): "0", -3: "0", 250: "100"} {
		if got := floor(v); got != want {
			t.Errorf("floor(%v) = %s, want %s", v, got, want)
		}
	}
	for v, want := range map[float64]string{100.5: "101", 100.4: "100", math.Inf(1): "0"} {
		if got := whole(v); got != want {
			t.Errorf("whole(%v) = %s, want %s", v, got, want)
		}
	}
	for d, want := range map[time.Duration]string{6400 * time.Millisecond: "6.4s", 6 * time.Second: "6s", 1999 * time.Millisecond: "1.9s", 9990 * time.Millisecond: "9.9s", 10 * time.Second: "10s", 65 * time.Second: "1m 05s", 3 * time.Hour: "3h 00m", -5: "0s", 59900 * time.Millisecond: "1m 00s"} {
		if got := duration(d); got != want {
			t.Errorf("duration(%v) = %s, want %s", d, got, want)
		}
	}
}

func TestVerdict(t *testing.T) {
	for _, c := range []struct {
		wpm, best float64
		isBest    bool
		validity  engine.Validity
		want      string
	}{
		{101, 97, true, engine.Valid, "new personal best, was 97"},
		{97.4, 97.1, true, engine.Valid, "new personal best: 97.4, was 97.1"},
		{97, 97, true, engine.Valid, "new personal best"},
		{97, 0, true, engine.Valid, "new personal best"},
		{80, 97, false, engine.Valid, "personal best 97"},
		{80, 0, false, engine.Valid, ""},
		{101, 97, true, engine.TooShort, "invalid: under 2 seconds"},
		{101, 97, true, engine.AFK, "invalid: idle for over half the test"},
		{101, 97, true, engine.LowAccuracy, "invalid: accuracy under 50%"},
		{101, 97, true, engine.Validity(9), "invalid test"},
	} {
		d := sampleData()
		d.Result.WPM, d.BestWPM, d.IsBest, d.Result.Validity = c.wpm, c.best, c.isBest, c.validity
		r := NewResults(d, testTheme()).(*results)
		if got := ansi.Strip(r.verdict(80)); got != c.want {
			t.Errorf("%+v: got %q", c, got)
		}
	}
}

func TestResultsKeys(t *testing.T) {
	restart, repeat := ui.Action{Kind: ui.Restart}, ui.Action{Kind: ui.Repeat}
	settings := ui.Action{Kind: ui.Open, ID: "settings"}
	for _, c := range []struct {
		restartKey string
		press      []string
		want       []ui.Action
	}{
		{"enter", []string{"enter"}, []ui.Action{restart}},
		{"enter", []string{"right", "enter"}, []ui.Action{repeat}},
		{"enter", []string{"left", "enter"}, []ui.Action{settings}},
		{"enter", []string{"right", "right", "right", "enter"}, []ui.Action{restart}},
		{"enter", []string{"tab"}, nil},
		{"tab", []string{"tab"}, []ui.Action{restart}},
		{"tab", []string{"right", "tab"}, []ui.Action{restart}},
		{"ctrl+r", []string{"ctrl+r"}, []ui.Action{restart}},
		{"enter", []string{"esc"}, []ui.Action{{Kind: ui.Open, ID: "palette"}}},
		// Someone still typing when the test ends must not trigger anything.
		{"enter", []string{"r", "s", "q", "n", "space", "backspace"}, nil},
	} {
		d := sampleData()
		d.Options.RestartKey = c.restartKey
		wantActions(t, keys(NewResults(d, testTheme()), c.press...), c.want...)
	}
}

func TestResultsButtonZones(t *testing.T) {
	want := map[ui.ActionKind]string{ui.Restart: "next test", ui.Repeat: "repeat", ui.Open: "settings"}
	for _, size := range append(sizes, [2]int{30, 6}, [2]int{60, 30}) {
		s := NewResults(sampleData(), testTheme())
		s.SetSize(size[0], size[1])
		f := s.Frame()
		if len(f.Zones) != 3 {
			t.Fatalf("%v: %d zones", size, len(f.Zones))
		}
		for _, z := range f.Zones {
			if got := textAt(f, z); !strings.HasSuffix(got, want[z.Action.Kind]) {
				t.Errorf("%v: zone %v covers %q", size, z.Action, got)
			}
			a, _ := s.Update(z.Action)
			wantActions(t, a, z.Action)
		}
	}
}
