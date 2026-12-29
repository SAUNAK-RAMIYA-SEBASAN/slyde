// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package screens

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui/theme"
)

// Run "go test ./internal/ui/screens -pictures" to save new pictures, then look at them.
var update = flag.Bool("pictures", false, "save new pictures")

var sizes = [][2]int{{120, 40}, {80, 24}, {40, 12}}

func testTheme() theme.Theme { return theme.New("unicode", "cyan", true) }

func plainText(f ui.Frame) string {
	lines := strings.Split(ansi.Strip(f.Content), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	return strings.Join(lines, "\n")
}

// golden compares a picture, without colours, with the saved one.
func golden(t *testing.T, name string, f ui.Frame) {
	t.Helper()
	path := filepath.Join("testdata", name+".txt")
	got := plainText(f) + "\n"
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// Git may have changed the line ends on Windows.
	if got != strings.ReplaceAll(string(want), "\r\n", "\n") {
		t.Errorf("%s changed. got:\n%s\nwant:\n%s", name, got, want)
	}
}

// checkFrame checks the promises every frame makes.
func checkFrame(t *testing.T, f ui.Frame, width, height int) {
	t.Helper()
	if width <= 0 || height <= 0 {
		if f.Content != "" || len(f.Zones) != 0 {
			t.Errorf("%dx%d: want an empty frame", width, height)
		}
		return
	}
	lines := strings.Split(f.Content, "\n")
	if len(lines) != height {
		t.Errorf("%dx%d: %d lines", width, height, len(lines))
	}
	for i, l := range lines {
		if w := lipgloss.Width(l); w != width {
			t.Errorf("%dx%d: line %d is %d wide: %q", width, height, i, w, ansi.Strip(l))
		}
	}
	checkInside(t, f, width, height)
}

func checkInside(t *testing.T, f ui.Frame, width, height int) {
	t.Helper()
	for _, z := range f.Zones {
		if z.X < 0 || z.Y < 0 || z.W < 1 || z.H < 1 || z.X+z.W > width || z.Y+z.H > height {
			t.Errorf("%dx%d: zone outside: %+v", width, height, z)
		}
	}
	if c := f.Cursor; c != nil && (c.X < 0 || c.Y < 0 || c.X >= width || c.Y >= height) {
		t.Errorf("%dx%d: cursor outside: %v", width, height, c.Position)
	}
}

// press builds the message for a named key, or for typed text.
func press(name string) tea.KeyPressMsg {
	named := map[string]tea.Key{
		"enter": {Code: tea.KeyEnter}, "esc": {Code: tea.KeyEscape}, "tab": {Code: tea.KeyTab},
		"up": {Code: tea.KeyUp}, "down": {Code: tea.KeyDown}, "left": {Code: tea.KeyLeft}, "right": {Code: tea.KeyRight},
		"backspace": {Code: tea.KeyBackspace}, "pgdown": {Code: tea.KeyPgDown}, "pgup": {Code: tea.KeyPgUp},
		"home": {Code: tea.KeyHome}, "end": {Code: tea.KeyEnd}, "space": {Code: tea.KeySpace, Text: " "},
		"shift+tab": {Code: tea.KeyTab, Mod: tea.ModShift},
		"ctrl+c":    {Code: 'c', Mod: tea.ModCtrl}, "ctrl+n": {Code: 'n', Mod: tea.ModCtrl},
		"ctrl+p": {Code: 'p', Mod: tea.ModCtrl}, "ctrl+r": {Code: 'r', Mod: tea.ModCtrl}, "ctrl+v": {Code: 'v', Mod: tea.ModCtrl},
	}
	if k, ok := named[name]; ok {
		return tea.KeyPressMsg(k)
	}
	return tea.KeyPressMsg{Code: []rune(name)[0], Text: name}
}

// keys presses named keys in turn and returns every action.
func keys(s Screen, names ...string) []ui.Action {
	var out []ui.Action
	for _, n := range names {
		a, _ := s.Update(press(n))
		out = append(out, a...)
	}
	return out
}

func typeText(s Screen, text string) []ui.Action {
	var out []ui.Action
	for _, r := range text {
		name := string(r)
		if r == ' ' {
			name = "space"
		}
		out = append(out, keys(s, name)...)
	}
	return out
}

func wantActions(t *testing.T, got []ui.Action, want ...ui.Action) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("got actions %+v, want %+v", got, want)
	}
}

// textAt returns the plain text under a zone.
func textAt(f ui.Frame, z ui.Zone) string {
	return ansi.Strip(ansi.Cut(strings.Split(f.Content, "\n")[z.Y], z.X, z.X+z.W))
}

func allScreens() map[string]Screen {
	o, th := options.Default(), testTheme()
	return map[string]Screen{
		"results":  NewResults(sampleData(), th),
		"palette":  NewPalette(o, th),
		"settings": NewSettings(o, th),
		"help":     NewHelp(o, "1.2.3", th),
		"bests":    NewBests(sampleBests(40), th),
	}
}

func TestEverySizeIsSafe(t *testing.T) {
	for name, s := range allScreens() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s.Init()
			s.Frame() // before any size is known
			for _, w := range []int{-1, 0, 1, 2, 3, 5, 8, 13, 20, 29, 30, 34, 39, 40, 59, 62, 79, 80, 120, 300} {
				for _, h := range []int{-1, 0, 1, 2, 3, 5, 6, 8, 9, 11, 12, 18, 23, 24, 40, 100} {
					s.SetSize(w, h)
					f := s.Frame()
					if name == "palette" { // it is only as big as its box
						checkInside(t, f, max(0, w), max(0, h))
						if lipgloss.Height(f.Content) > max(1, h) || lipgloss.Width(f.Content) > max(0, w) {
							t.Errorf("%dx%d: the box does not fit", w, h)
						}
						continue
					}
					checkFrame(t, f, w, h)
				}
			}
		})
	}
}

func TestFrameDoesNotChangeAnything(t *testing.T) {
	for name, s := range allScreens() {
		s.SetSize(80, 24)
		first := s.Frame().Content
		if s.Frame().Content != first {
			t.Errorf("%s: two frames in a row differ", name)
		}
	}
}

func TestEveryOptionValueDraws(t *testing.T) {
	t.Parallel()
	for _, spec := range options.Specs() {
		var values []string
		for _, c := range spec.Choices {
			values = append(values, c.Value)
		}
		switch spec.Kind {
		case options.KindToggle:
			values = []string{"on", "off"}
		case options.KindInt:
			values = append(values, fmt.Sprint(spec.Min), fmt.Sprint(spec.Max))
		}
		for _, v := range values {
			o := options.Default()
			if err := o.Set(spec.ID, v); err != nil {
				t.Fatal(err)
			}
			th := theme.New(o.Icons, o.Colour, true)
			d := sampleData()
			d.Options = o
			for _, s := range []Screen{NewResults(d, th), NewPalette(o, th), NewSettings(o, th), NewHelp(o, "1.2.3", th), NewBests(sampleBests(3), th)} {
				s.SetSize(80, 24)
				if s.Frame().Content == "" {
					t.Errorf("%s=%s drew nothing", spec.ID, v)
				}
			}
		}
	}
}

func TestNewThemeShowsAtOnce(t *testing.T) {
	for name, s := range allScreens() {
		s.SetSize(80, 24)
		before := s.Frame().Content
		s.SetTheme(theme.New("unicode", "cyan", false))
		after := s.Frame()
		if after.Content == before {
			t.Errorf("%s ignored the new theme", name)
		}
		if strings.Contains(after.Content, "\x1b[36m") {
			t.Errorf("%s still uses colour without colour support", name)
		}
	}
}

func TestCtrlCQuits(t *testing.T) {
	for name, s := range allScreens() {
		t.Run(name, func(t *testing.T) { wantActions(t, keys(s, "ctrl+c"), ui.Action{Kind: ui.Quit}) })
	}
}

func TestClean(t *testing.T) {
	if got := Clean("a\x1b[31mb\x00c\nd\te\u202ef\x7f"); got != "abc d ef" {
		t.Errorf("got %q", got)
	}
}
