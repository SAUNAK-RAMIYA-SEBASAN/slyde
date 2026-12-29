// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package screens

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/engine"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
)

// One test for each finding in .agents/reviews/screens.md.

func TestReview1NewRestartKeyOnOpenResults(t *testing.T) {
	s := NewResults(sampleData(), testTheme())
	s.SetSize(80, 24)
	o := options.Default()
	o.RestartKey, o.Punctuation, o.Mode = "tab", true, "words"
	a, _ := s.Update(o)
	wantActions(t, a)
	wantActions(t, keys(s, "tab"), ui.Action{Kind: ui.Restart})
	text := ansi.Strip(s.Frame().Content)
	if !strings.Contains(text, "tab restart") {
		t.Error("the hint should show the new key")
	}
	if !strings.Contains(text, "time 30") || strings.Contains(text, "english @") {
		t.Error("the test type should still describe the finished test")
	}
}

func TestOptionsMessageGetsNoAnswer(t *testing.T) {
	for name, s := range allScreens() {
		s.SetSize(80, 24)
		if a, _ := s.Update(options.Default()); len(a) != 0 {
			t.Errorf("%s answered with %+v", name, a)
		}
	}
}

func TestReview2NumberRangeAtEveryHeight(t *testing.T) {
	for _, width := range []int{30, 40, 60, 80} {
		for height := 6; height <= 24; height++ {
			p := NewPaletteAt(options.Default(), "time", testTheme())
			p.SetSize(width, height)
			words := func() string {
				return strings.Join(strings.Fields(strings.ReplaceAll(ansi.Strip(p.Frame().Content), "│", " ")), " ")
			}
			before := p.Frame().Content
			if !strings.Contains(words(), "from 10 to 3600") {
				t.Errorf("%dx%d: no range in %q", width, height, words())
			}
			keys(p, "enter")
			if !strings.Contains(words(), "enter a whole number from 10 to 3600") {
				t.Errorf("%dx%d: the reason is cut short in %q", width, height, words())
			}
			if strings.Count(before, "\n") != strings.Count(p.Frame().Content, "\n") {
				t.Errorf("%dx%d: the box changed size", width, height)
			}
		}
	}
}

func TestReview3LongCharacterCounts(t *testing.T) {
	d := sampleData()
	d.Result.Duration = 3*time.Hour - time.Minute
	for _, c := range [][4]int{{29000, 412, 103, 230}, {320000, 9999, 9999, 9999}} {
		d.Result.Correct, d.Result.Incorrect, d.Result.Extra, d.Result.Missed = c[0], c[1], c[2], c[3]
		for _, size := range [][2]int{{120, 40}, {80, 24}} {
			f := resultsFrame(d, size[0], size[1])
			checkFrame(t, f, size[0], size[1])
			text := ansi.Strip(f.Content)
			for _, want := range []string{ansi.Strip(NewResults(d, testTheme()).(*results).characters()) + " ", "87%", "2h 59m", "consistency", "104"} {
				if !strings.Contains(text, want) {
					t.Errorf("%v: %q is missing", size, want)
				}
			}
		}
	}
}

func TestReview4EscapeCodesInPaths(t *testing.T) {
	t.Setenv("SLYDE_HOME", "/tmp/\x1b]0;evil\x07x\u009b31m")
	h := NewHelp(options.Default(), "1.2.3", testTheme())
	h.SetSize(120, 60)
	content := h.Frame().Content
	if strings.Contains(content, "evil") || strings.ContainsAny(content, "\x07\u009b") || strings.Contains(content, "\x1b]") {
		t.Error("the escape code reached the screen")
	}
}

func TestReview5ShortTestTime(t *testing.T) {
	d := sampleData()
	d.Result.Validity, d.Result.Duration = engine.TooShort, 1990*time.Millisecond
	text := ansi.Strip(resultsFrame(d, 60, 12).Content)
	if !strings.Contains(text, "time 1.9s") {
		t.Errorf("got %s", text)
	}
}

func TestReview6NumbersAreSavedWhenFinished(t *testing.T) {
	o := options.Default()
	o.Time = 120
	start := func() *settings {
		s := NewSettings(o, testTheme()).(*settings)
		s.SetSize(80, 24)
		keys(s, "down")
		return s
	}
	set := ui.Action{Kind: ui.Set, ID: "time", Value: "12"}

	wantActions(t, keys(start(), "backspace", "esc"), closeAction)
	for _, leave := range []string{"enter", "down", "up", "tab", "shift+tab"} {
		wantActions(t, keys(start(), "backspace", leave), set)
	}
	for name, c := range map[string]struct {
		msg  tea.Msg
		want []ui.Action
	}{
		"wheel":        {tea.MouseWheelMsg{Button: tea.MouseWheelDown}, []ui.Action{set}},
		"other field":  {ui.Action{ID: focusZone, Value: "3"}, []ui.Action{set}},
		"other page":   {ui.Action{ID: pageZone, Value: "2"}, []ui.Action{set}},
		"other choice": {ui.Action{Kind: ui.Set, ID: "numbers", Value: "on"}, []ui.Action{set, {Kind: ui.Set, ID: "numbers", Value: "on"}}},
		"same field":   {ui.Action{ID: focusZone, Value: "1"}, nil},
		"same page":    {ui.Action{ID: pageZone, Value: "0"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			s := start()
			wantActions(t, keys(s, "backspace"))
			a, _ := s.Update(c.msg)
			wantActions(t, a, c.want...)
		})
	}
	s := start()
	keys(s, "backspace")
	if !strings.Contains(ansi.Strip(s.Frame().Content), "enter saves 12, esc drops it") {
		t.Error("an unsaved number should say how to save it")
	}
}
