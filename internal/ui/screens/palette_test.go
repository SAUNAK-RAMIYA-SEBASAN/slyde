// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package screens

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
)

var closeAction = ui.Action{Kind: ui.Close}

func newTestPalette() *palette {
	p := NewPalette(options.Default(), testTheme()).(*palette)
	p.SetSize(80, 24)
	return p
}

func titles(p *palette) []string {
	var out []string
	for _, it := range p.items {
		out = append(out, it.title)
	}
	return out
}

func TestPalettePictures(t *testing.T) {
	steps := map[string]func(*palette){
		"palette":        func(*palette) {},
		"palette-filter": func(p *palette) { typeText(p, "caret") },
		"palette-choice": func(p *palette) { typeText(p, "text layout"); keys(p, "enter") },
		"palette-number": func(p *palette) { typeText(p, "time limit"); keys(p, "enter"); typeText(p, "5"); keys(p, "enter") },
		"palette-none":   func(p *palette) { typeText(p, "zzz") },
	}
	for name, step := range steps {
		for _, size := range sizes {
			p := newTestPalette()
			p.SetSize(size[0], size[1])
			step(p)
			golden(t, fmt.Sprintf("%s-%dx%d", name, size[0], size[1]), p.Frame())
		}
	}
}

func TestPaletteListsEveryOption(t *testing.T) {
	p := newTestPalette()
	if got, want := len(p.items), len(options.Specs())+7; got != want {
		t.Errorf("%d items, want %d", got, want)
	}
	for _, spec := range options.Specs() {
		p := newTestPalette()
		typeText(p, spec.Title)
		if len(p.items) == 0 || p.items[0].title != spec.Title && !strings.Contains(strings.Join(titles(p), "|"), spec.Title) {
			t.Errorf("%q not found: %v", spec.Title, titles(p))
		}
	}
}

func TestPaletteFilter(t *testing.T) {
	for query, want := range map[string]string{
		"caret":       "caret style|caret blink",
		"BLINK car":   "caret blink",                                // any order, any case
		"underline":   "caret style",                                // by choice
		"sound damag": "",                                           // help text does not count
		"zzz":         "",                                           // nothing
		"dvorak":      "keymap layout",                              // by choice
		"behaviour":   "stop on error|blind mode|quick restart key", // by group
	} {
		p := newTestPalette()
		typeText(p, query)
		if got := strings.Join(titles(p), "|"); got != want {
			t.Errorf("%q: got %q, want %q", query, got, want)
		}
	}
	p := newTestPalette()
	typeText(p, "bar")
	if p.items[0].title != "mode bar" {
		t.Errorf("a title match should come first: %v", titles(p))
	}
	typeText(p, "zzz")
	wantActions(t, keys(p, "enter", "up", "down"))
}

func TestPaletteMoving(t *testing.T) {
	p := newTestPalette()
	keys(p, "down", "ctrl+n", "up")
	if p.selected != 1 {
		t.Errorf("selected %d", p.selected)
	}
	keys(p, "ctrl+p", "up")
	if p.selected != len(p.items)-1 {
		t.Error("up from the first line should go to the last")
	}
	keys(p, "down")
	if p.selected != 0 {
		t.Error("down from the last line should go to the first")
	}
	// The selected line is always in the picture.
	for range p.items {
		if !strings.Contains(ansi.Strip(p.Frame().Content), p.items[p.selected].title) {
			t.Errorf("%q is not visible", p.items[p.selected].title)
		}
		keys(p, "down")
	}
	for range 100 {
		p.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	}
	if p.selected != len(p.items)-1 {
		t.Error("the wheel should stop at the end")
	}
}

func TestPaletteCommands(t *testing.T) {
	for query, want := range map[string][]ui.Action{
		"restart test": {closeAction, {Kind: ui.Restart}},
		"single line":  {closeAction, {Kind: ui.Look, ID: "single"}},
		"default look": {closeAction, {Kind: ui.Look, ID: "default"}},
		"settings":     {closeAction, {Kind: ui.Open, ID: "settings"}},
		"help":         {closeAction, {Kind: ui.Open, ID: "help"}},
		"quit":         {{Kind: ui.Quit}},
		"blind mode":   {closeAction, {Kind: ui.Set, ID: "blind", Value: "on"}},
		"click sound":  {closeAction, {Kind: ui.Set, ID: "sound_click", Value: "off"}},
	} {
		p := newTestPalette()
		wantActions(t, typeText(p, query))
		wantActions(t, keys(p, "enter"), want...)
	}
}

func TestPaletteChoice(t *testing.T) {
	p := newTestPalette()
	typeText(p, "caret style")
	wantActions(t, keys(p, "enter"))
	if p.open == nil || p.items[p.selected].value != "current" || p.items[p.selected].title != "bar" {
		t.Fatal("the current value should be marked and selected")
	}
	wantActions(t, keys(p, "down", "enter"), closeAction, ui.Action{Kind: ui.Set, ID: "caret", Value: "block"})

	p = newTestPalette()
	typeText(p, "caret style")
	keys(p, "enter")
	typeText(p, "under")
	wantActions(t, keys(p, "enter"), closeAction, ui.Action{Kind: ui.Set, ID: "caret", Value: "underline"})
}

func TestPaletteEscape(t *testing.T) {
	p := newTestPalette()
	typeText(p, "caret")
	keys(p, "down", "up", "enter")
	typeText(p, "blo")
	wantActions(t, keys(p, "esc"))
	if p.open != nil || p.input.Value() != "caret" || p.selected != 0 {
		t.Errorf("esc should go back to where we were: %q %d", p.input.Value(), p.selected)
	}
	wantActions(t, keys(p, "esc"), closeAction)
}

func TestPaletteNumbers(t *testing.T) {
	open := func() *palette {
		p := newTestPalette()
		typeText(p, "time limit")
		keys(p, "enter")
		return p
	}
	if !strings.Contains(ansi.Strip(open().Frame().Content), "from 10 to 3600, now 30") {
		t.Error("the range should be shown")
	}
	for _, bad := range []string{"", "0", "9", "-5", "abc", "12.5", "3601", "1e3", "١٢", "+15", "1 5", strings.Repeat("9", 100)} {
		p := open()
		p.Update(tea.PasteMsg{Content: bad})
		wantActions(t, keys(p, "enter"))
		if p.open == nil || !strings.Contains(ansi.Strip(p.Frame().Content), "enter a whole number from 10 to 3600") {
			t.Errorf("%q: should stay open and say why", bad)
		}
		keys(p, "backspace", "1")
		if bad != "" && p.err != "" {
			t.Errorf("%q: the message should go away after an edit", bad)
		}
	}
	for text, want := range map[string]string{"45": "45", " 45\r\n": "45", "0045": "45", "\x1b[31m45": "45", "3600": "3600"} {
		p := open()
		p.Update(tea.PasteMsg{Content: text})
		wantActions(t, keys(p, "enter"), closeAction, ui.Action{Kind: ui.Set, ID: "time", Value: want})
	}
	wantActions(t, keys(open(), "down", "down", "down", "enter"), closeAction, ui.Action{Kind: ui.Set, ID: "time", Value: "60"})
}

func TestPaletteTextLimit(t *testing.T) {
	p := newTestPalette()
	p.Update(tea.PasteMsg{Content: strings.Repeat("a", 500)})
	if n := len(p.input.Value()); n != 64 {
		t.Errorf("%d characters", n)
	}
}

func TestPaletteCursor(t *testing.T) {
	for _, w := range []int{80, 40, 30} {
		p := newTestPalette()
		p.SetSize(w, 24)
		check := func(when string) {
			t.Helper()
			f := p.Frame()
			line := strings.Split(ansi.Strip(f.Content), "\n")[1]
			before := strings.TrimRight(ansi.Cut(line, 2, f.Cursor.X), " ")
			after := strings.TrimSpace(ansi.Cut(line, f.Cursor.X, lipgloss.Width(line)-1))
			if f.Cursor.Y != 1 || after != "" || !strings.HasSuffix(before, last(p.input.Value(), 3)) {
				t.Errorf("%s, width %d: cursor at %v in %q", when, w, f.Cursor.Position, line)
			}
		}
		check("empty")
		if x := p.Frame().Cursor.X; x != 4 {
			t.Errorf("cursor starts at %d", x)
		}
		typeText(p, "caret")
		check("typed")
		keys(p, "enter")
		typeText(p, "bl")
		check("second level")
		p.Update(tea.PasteMsg{Content: strings.Repeat("abcdefg", 9)})
		check("longer than the field")
		keys(p, "esc")
		check("back")
	}
}

func last(s string, n int) string { return s[max(0, len(s)-n):] }

func TestPaletteClicks(t *testing.T) {
	for _, size := range append(sizes, [2]int{30, 6}) {
		p := newTestPalette()
		p.SetSize(size[0], size[1])
		for range 12 { // scroll a little
			keys(p, "down")
		}
		f := p.Frame()
		if len(f.Zones) == 0 {
			t.Fatalf("%v: nothing to click", size)
		}
		for _, z := range f.Zones {
			var i int
			fmt.Sscan(z.Action.Value, &i)
			if got := strings.TrimSpace(textAt(f, z)); !strings.HasPrefix(got, ansi.Truncate(p.items[i].title, 10, "")) {
				t.Errorf("%v: zone for %q covers %q", size, p.items[i].title, got)
			}
		}
	}
	// Click an option, then one of its values.
	p := newTestPalette()
	typeText(p, "caret style")
	a, _ := p.Update(p.Frame().Zones[0].Action)
	wantActions(t, a)
	a, _ = p.Update(p.Frame().Zones[2].Action)
	wantActions(t, a, closeAction, ui.Action{Kind: ui.Set, ID: "caret", Value: "underline"})
	a, _ = p.Update(ui.Action{ID: rowZone, Value: "999"})
	wantActions(t, a)
}

func TestPaletteAt(t *testing.T) {
	th, o := testTheme(), options.Default()
	open := func(id string) *palette {
		p := NewPaletteAt(o, id, th).(*palette)
		p.SetSize(80, 24)
		return p
	}
	for _, spec := range options.Specs() {
		p := open(spec.ID)
		if spec.Kind == options.KindToggle {
			if p.open != nil || p.Frame().Content != newTestPalette().Frame().Content {
				t.Errorf("%s: a toggle should give the normal palette", spec.ID)
			}
			continue
		}
		if p.open == nil || p.open.ID != spec.ID || !strings.Contains(ansi.Strip(p.Frame().Content), spec.Title+" > ") {
			t.Errorf("%s: did not start at the option", spec.ID)
		}
		wantActions(t, keys(p, "esc"), closeAction)
	}
	for _, id := range []string{"", "nope"} {
		if open(id).Frame().Content != newTestPalette().Frame().Content {
			t.Errorf("%q should give the normal palette", id)
		}
	}

	p := open("time")
	wantActions(t, typeText(p, "45"))
	wantActions(t, keys(p, "enter"), closeAction, ui.Action{Kind: ui.Set, ID: "time", Value: "45"})

	p = open("words")
	typeText(p, "5")
	wantActions(t, keys(p, "enter"))
	if p.err == "" {
		t.Error("a bad number should be explained")
	}
	wantActions(t, keys(p, "esc"), closeAction)

	p = open("caret")
	if p.items[p.selected].value != "current" {
		t.Error("the current value should be selected")
	}
	wantActions(t, keys(p, "down", "enter"), closeAction, ui.Action{Kind: ui.Set, ID: "caret", Value: "block"})
}
