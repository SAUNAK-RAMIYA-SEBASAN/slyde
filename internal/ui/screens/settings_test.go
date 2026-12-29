// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package screens

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
)

func newTestSettings() *settings {
	s := NewSettings(options.Default(), testTheme()).(*settings)
	s.SetSize(80, 24)
	return s
}

// goTo moves to an option with keys only.
func goTo(t *testing.T, s *settings, id string) {
	t.Helper()
	for range s.pages {
		for range s.pages[s.page].rows {
			if s.focusedRow().spec.ID == id {
				return
			}
			keys(s, "down")
		}
		keys(s, "tab")
	}
	t.Fatalf("%s is not on the settings page", id)
}

func TestSettingsPictures(t *testing.T) {
	steps := map[string]func(*settings){
		"settings":         func(*settings) {},
		"settings-display": func(s *settings) { keys(s, "tab", "tab", "tab", "down", "down") },
		"settings-bad":     func(s *settings) { keys(s, "down", "backspace") },
	}
	for name, step := range steps {
		for _, size := range sizes {
			s := newTestSettings()
			s.SetSize(size[0], size[1])
			step(s)
			f := s.Frame()
			checkFrame(t, f, size[0], size[1])
			golden(t, fmt.Sprintf("%s-%dx%d", name, size[0], size[1]), f)
		}
	}
}

func TestSettingsShowsEveryOption(t *testing.T) {
	s := newTestSettings()
	for _, spec := range options.Specs() {
		goTo(t, s, spec.ID)
		if got := s.form.GetFocusedField().GetKey(); got != spec.ID {
			t.Fatalf("huh is on %q, we are on %q", got, spec.ID)
		}
		if s.pages[s.page].name != spec.Group {
			t.Errorf("%s is on page %s", spec.ID, s.pages[s.page].name)
		}
		text := ansi.Strip(s.Frame().Content)
		if !strings.Contains(text, spec.Title) || !strings.Contains(text, spec.Help) {
			t.Errorf("%s: title or help missing", spec.ID)
		}
	}
}

// Going once round every choice gives one valid Set each time and ends where it began.
func TestSettingsEachChangeIsOneSet(t *testing.T) {
	t.Parallel()
	for _, spec := range options.Specs() {
		if spec.Kind == options.KindInt {
			continue
		}
		for _, k := range []string{"right", "left", "enter", "space"} {
			s := newTestSettings()
			goTo(t, s, spec.ID)
			o := options.Default()
			turns := max(2, len(spec.Choices))
			for range turns {
				got := keys(s, k)
				if len(got) != 1 || got[0].Kind != ui.Set || got[0].ID != spec.ID || got[0].Value == o.Get(spec.ID) {
					t.Fatalf("%s %s: got %+v", spec.ID, k, got)
				}
				if err := o.Set(got[0].ID, got[0].Value); err != nil {
					t.Fatal(err)
				}
			}
			if o != options.Default() {
				t.Errorf("%s %s: did not come back round", spec.ID, k)
			}
		}
	}
}

func TestSettingsNumbers(t *testing.T) {
	s := newTestSettings()
	goTo(t, s, "time")
	wantActions(t, keys(s, "backspace")) // "3" is too small
	if !strings.Contains(ansi.Strip(s.Frame().Content), "enter a whole number from 10 to 3600") {
		t.Error("a bad number should be explained")
	}
	wantActions(t, keys(s, "enter"))
	if s.focusedRow().spec.ID != "time" {
		t.Error("enter should not leave a bad number")
	}
	wantActions(t, keys(s, "5", "0", "x", "backspace")) // nothing is saved while typing
	wantActions(t, keys(s, "enter"), ui.Action{Kind: ui.Set, ID: "time", Value: "350"})
	if s.focusedRow().spec.ID != "words" {
		t.Error("enter should go to the next option")
	}
	wantActions(t, keys(s, "up", "enter")) // not changed, so not sent again

	// Leaving a bad number puts the saved one back.
	wantActions(t, keys(s, "up", "backspace", "backspace", "down", "up"))
	if got := *s.focusedRow().value; got != "350" {
		t.Errorf("shows %q", got)
	}
	if s.problem() != "" {
		t.Error("the message should be gone")
	}

	for _, bad := range []string{"", "0", "-5", "abc", "12.5", "99999999999999999999", "1e3"} {
		s := newTestSettings()
		goTo(t, s, "words")
		keys(s, "backspace", "backspace")
		a, _ := s.Update(tea.PasteMsg{Content: bad})
		wantActions(t, a)
		if s.problem() == "" {
			t.Errorf("%q was accepted", bad)
		}
		wantActions(t, keys(s, "esc"), closeAction)
	}
	s = newTestSettings()
	goTo(t, s, "words")
	keys(s, "backspace", "backspace")
	a, _ := s.Update(tea.PasteMsg{Content: "\x1b[1m 120\n"})
	wantActions(t, a)
	wantActions(t, keys(s, "enter"), ui.Action{Kind: ui.Set, ID: "words", Value: "120"})
	wantActions(t, keys(s, "ctrl+v"))
}

func TestSettingsMoving(t *testing.T) {
	t.Parallel()
	s := newTestSettings()
	keys(s, "up")
	if !s.onGroups {
		t.Error("up from the first row should go to the group names")
	}
	keys(s, "down")
	keys(s, "shift+tab")
	if s.pages[s.page].name != "sound" {
		t.Errorf("on page %s", s.pages[s.page].name)
	}
	keys(s, "tab")
	if s.pages[s.page].name != "test" || s.focusedRow().spec.ID != "mode" {
		t.Error("tab should go round")
	}
	// Pressing down for ever must never submit the form, which would empty the page.
	for range 200 {
		keys(s, "down", "tab", "pgdown", "pgup", "enter")
	}
	if !strings.Contains(ansi.Strip(s.Frame().Content), s.focusedRow().spec.Title) {
		t.Error("the page is empty")
	}
	wantActions(t, keys(s, "esc"), closeAction)
}

func TestSettingsClicks(t *testing.T) {
	t.Parallel()
	for _, size := range append(sizes, [2]int{30, 6}, [2]int{50, 16}) {
		s := newTestSettings()
		s.SetSize(size[0], size[1])
		for page := range s.pages {
			s.Update(ui.Action{ID: pageZone, Value: fmt.Sprint(page)})
			for range s.pages[page].rows {
				f := s.Frame()
				checkFrame(t, f, size[0], size[1])
				seen := false
				for _, z := range f.Zones {
					if z.Action.ID != focusZone {
						continue
					}
					var i int
					fmt.Sscan(z.Action.Value, &i)
					r := s.pages[page].rows[i]
					title := strings.TrimSpace(ansi.Truncate(r.spec.Title, s.titleWidth(), ""))
					if got := textAt(f, z); !strings.HasPrefix(got, title[:min(8, len(title))]) {
						t.Fatalf("%v: zone for %q covers %q", size, title, got)
					}
					seen = seen || i == s.pages[page].current
				}
				if !seen {
					t.Fatalf("%v: the focused row is not visible", size)
				}
				keys(s, "down")
			}
		}
	}

	s := newTestSettings()
	click := func(x, y int) []ui.Action {
		t.Helper()
		a, ok := ui.Hit(s.Frame().Zones, x, y)
		if !ok {
			t.Fatalf("nothing at %d,%d", x, y)
		}
		got, _ := s.Update(a)
		return got
	}
	at := func(text string) (int, int) {
		t.Helper()
		for y, l := range strings.Split(ansi.Strip(s.Frame().Content), "\n") {
			if i := strings.Index(l, text); i >= 0 {
				return ansi.StringWidth(l[:i]), y
			}
		}
		t.Fatalf("%q is not on screen", text)
		return 0, 0
	}
	wantActions(t, click(at("display")))
	if s.pages[s.page].name != "display" {
		t.Fatal("clicking a page name should open it")
	}
	wantActions(t, click(at("live wpm")))
	if s.focusedRow().spec.ID != "live_wpm" {
		t.Error("clicking a title should focus it")
	}
	_, y := at("caret style")
	x, _ := at("‹")
	wantActions(t, click(x+3, y), ui.Action{Kind: ui.Set, ID: "caret", Value: "block"})
	if !strings.Contains(ansi.Strip(s.Frame().Content), "‹ block ›") {
		t.Error("the new value should show at once")
	}
	wantActions(t, keys(s, "right"), ui.Action{Kind: ui.Set, ID: "caret", Value: "underline"})
}
