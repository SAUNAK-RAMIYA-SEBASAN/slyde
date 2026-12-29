// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package typing

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/engine"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui/theme"
)

var update = flag.Bool("update", false, "rewrite the saved pictures")

var start = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

const sampleText = "long few home very seem if good all down when because the people under work never same " +
	"another while they last here each will school may help line set after move right study"

// fakeWords repeats a fixed list. max 0 never ends.
type fakeWords struct {
	list   []string
	n, max int
}

func (f *fakeWords) Next() (string, bool) {
	if f.max > 0 && f.n >= f.max {
		return "", false
	}
	f.n++
	return f.list[(f.n-1)%len(f.list)], true
}

// rig is a screen and a test, driven the way the app does it.
type rig struct {
	t   testing.TB
	m   *Model
	e   *engine.Engine
	now time.Time
}

func newRig(t testing.TB, o options.Options, text string, w, h int) *rig {
	t.Helper()
	list := strings.Fields(text)
	cfg := engine.Config{Mode: engine.ModeText}
	src := &fakeWords{list: list, max: len(list)}
	if o.Mode == "time" {
		cfg, src.max = engine.Config{Mode: engine.ModeTime, Limit: o.Time}, 0
	}
	switch o.StopOnError {
	case "letter":
		cfg.Stop = engine.StopLetter
	case "word":
		cfg.Stop = engine.StopWord
	}
	e, err := engine.New(cfg, src)
	if err != nil {
		t.Fatal(err)
	}
	m := New(o, theme.New(o.Icons, o.Colour, true))
	m.SetSize(w, h)
	return &rig{t: t, m: m, e: e, now: start}
}

// typeText draws after every key, as the app does.
func (r *rig) typeText(s string) {
	for _, c := range s {
		r.key(c)
		r.frame()
	}
}

func (r *rig) key(c rune) {
	r.now = r.now.Add(100 * time.Millisecond)
	r.m.Press(tea.Key{Code: baseKey(c), Text: string(c)}, r.e.Insert(c, r.now), r.now)
}

func (r *rig) backspace(n int) {
	for range n {
		r.e.Backspace(r.now)
		r.frame()
	}
}

// frame draws twice, and checks what must be true of every picture.
func (r *rig) frame() ui.Frame {
	r.t.Helper()
	f := r.m.Frame(r.e, r.now)
	if again := r.m.Frame(r.e, r.now); again.Content != f.Content || fmt.Sprint(again.Cursor) != fmt.Sprint(f.Cursor) {
		r.t.Fatal("a second Frame gave a different picture")
	}
	checkFrame(r.t, f, r.m.width, r.m.height)
	return f
}

func checkFrame(t testing.TB, f ui.Frame, w, h int) {
	t.Helper()
	if w == 0 || h == 0 {
		if strings.Trim(f.Content, "\n") != "" {
			t.Fatalf("%dx%d is not empty", w, h)
		}
		return
	}
	lines := strings.Split(f.Content, "\n")
	if len(lines) != h {
		t.Fatalf("%dx%d: got %d lines", w, h, len(lines))
	}
	for i, l := range lines {
		if got := lipgloss.Width(l); got != w {
			t.Fatalf("%dx%d: line %d is %d wide: %q", w, h, i, got, l)
		}
	}
	if c := f.Cursor; c != nil && (c.X < 0 || c.Y < 0 || c.X >= w || c.Y >= h) {
		t.Fatalf("%dx%d: cursor outside at %d,%d", w, h, c.X, c.Y)
	}
	for _, z := range f.Zones {
		if z.X < 0 || z.Y < 0 || z.W < 1 || z.X+z.W > w || z.Y+z.H > h {
			t.Fatalf("%dx%d: zone outside: %+v", w, h, z)
		}
	}
}

func plain(f ui.Frame) []string { return strings.Split(ansi.Strip(f.Content), "\n") }

// under returns the characters from the caret on.
func under(t testing.TB, f ui.Frame) string {
	t.Helper()
	if f.Cursor == nil {
		t.Fatal("no cursor")
	}
	return ansi.Cut(plain(f)[f.Cursor.Y], f.Cursor.X, 1000)
}

func wantUnder(t testing.TB, f ui.Frame, prefix string) {
	t.Helper()
	if got := under(t, f); !strings.HasPrefix(got, prefix) {
		t.Fatalf("caret is on %q, want %q\n%s", got, prefix, strings.Join(plain(f), "\n"))
	}
}

// styleAt is the style of the cell dx columns from the caret.
func (r *rig) styleAt(dx int) style {
	c := r.frame().Cursor
	return r.m.c.cells[c.Y*r.m.c.w+c.X+dx].st
}

func with(change func(*options.Options)) options.Options {
	o := options.Default()
	change(&o)
	return o
}

// picture is the screen as text, then the same screen as style numbers.
func (r *rig) picture() string {
	f := r.frame()
	var b strings.Builder
	for _, l := range plain(f) {
		fmt.Fprintf(&b, "%s|\n", l)
	}
	if f.Cursor == nil {
		b.WriteString("no cursor\n")
	} else {
		fmt.Fprintf(&b, "cursor %d,%d\n", f.Cursor.X, f.Cursor.Y)
	}
	const letters = ".tsmaExkDWgcpN123456" // same order as the style constants; "." is none
	c := &r.m.c
	for y := range c.h {
		for _, cell := range c.cells[y*c.w : (y+1)*c.w] {
			b.WriteByte(letters[cell.st&^stDim])
		}
		b.WriteString("|\n")
	}
	return b.String()
}

func TestSavedPictures(t *testing.T) {
	for _, size := range [][2]int{{120, 40}, {80, 24}, {40, 12}} {
		for _, stage := range []struct{ name, typed string }{
			{"before", ""}, {"during", "long few ho"}, {"errors", "lonk fewww homx "},
		} {
			for _, look := range []string{"wrap", "tape"} {
				name := fmt.Sprintf("%s-%s-%dx%d", look, stage.name, size[0], size[1])
				t.Run(name, func(t *testing.T) {
					o := options.Default()
					if look == "tape" {
						o = options.SingleLineLook(o)
					}
					r := newRig(t, o, sampleText, size[0], size[1])
					r.typeText(stage.typed)
					checkSaved(t, name, r.picture())
				})
			}
		}
	}
}

func checkSaved(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name+".txt")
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
	// Git may have changed the line endings on Windows.
	if strings.ReplaceAll(string(want), "\r\n", "\n") != got {
		t.Errorf("picture changed (run with -update if that is right):\n%s", got)
	}
}

func TestEveryOptionValue(t *testing.T) {
	sizes := [][2]int{{0, 0}, {1, 1}, {30, 6}, {40, 12}, {80, 24}, {200, 50}}
	texts := []string{sampleText, "漢字漢字 🇫🇷🇩🇪 👍🏽ok naïve " + strings.Repeat("漢", 64) + " end"}
	for _, spec := range options.Specs() {
		t.Run(spec.ID, func(t *testing.T) {
			t.Parallel()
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
				strict := options.SingleLineLook(options.Default())
				strict.StopOnError = "letter"
				for _, base := range []options.Options{options.Default(), strict} {
					for _, mode := range []string{"time", "words"} {
						o := base
						o.Mode = mode
						if err := o.Set(spec.ID, v); err != nil {
							t.Fatal(err)
						}
						for _, text := range texts {
							r := newRig(t, o, text, 80, 24)
							for _, size := range sizes {
								r.m.SetSize(size[0], size[1])
								r.m.SetFocused(true)
								for _, c := range "lonx 漢  fewwwww\u0301" {
									r.key(c)
								}
								r.frame()
								r.m.SetFocused(false)
								r.frame()
							}
						}
					}
				}
			}
		})
	}
}

func TestEverySizeFits(t *testing.T) {
	for _, change := range []func(*options.Options){
		func(o *options.Options) {},
		func(o *options.Options) { o.Lines, o.TypoDisplay, o.Bar, o.Hints = 5, "below", "always", "always" },
		func(o *options.Options) { o.Lines, o.Mode = 0, "words" },
		func(o *options.Options) { o.LineMode, o.Counter, o.LiveWPM = "tape_word", "bar", true },
	} {
		for _, typed := range []string{"", "long few hone very"} {
			t.Run("", func(t *testing.T) {
				t.Parallel()
				r := newRig(t, with(change), sampleText, 80, 24)
				r.typeText(typed)
				for w := 0; w <= 100; w++ {
					for h := 0; h <= 30; h++ {
						r.m.SetSize(w, h)
						f := r.frame()
						if small := w < 30 || h < 6; small != (f.Cursor == nil) {
							t.Fatalf("%dx%d: cursor %v", w, h, f.Cursor)
						}
					}
				}
			})
		}
	}
	m := New(options.Default(), theme.New("unicode", "cyan", false))
	m.SetSize(-5, -5)
	m.Frame(nil, start)
	m.SetSize(80, 24)
	checkFrame(t, m.Frame(nil, start), 80, 24)
}

func TestNothingJumps(t *testing.T) {
	for _, counter := range []string{"off", "number", "bar"} {
		for _, lines := range []int{0, 1, 3} {
			o := with(func(o *options.Options) { o.Counter, o.Lines, o.Mode = counter, lines, "words" })
			for _, size := range [][2]int{{120, 40}, {80, 24}, {40, 12}, {30, 6}} {
				r := newRig(t, o, sampleText, size[0], size[1])
				f := r.frame()
				before, y := plain(f), f.Cursor.Y
				r.typeText("l")
				after := r.frame()
				if after.Cursor.Y != y {
					t.Fatalf("caret moved from row %d to %d", y, after.Cursor.Y)
				}
				for i := y; i < y+r.m.plan(r.m.newScene(r.e, r.now)).lines; i++ {
					if plain(after)[i] != before[i] {
						t.Fatalf("row %d moved:\n%s\n%s", i, before[i], plain(after)[i])
					}
				}
			}
		}
	}
}

func TestHiddenWhileTyping(t *testing.T) {
	r := newRig(t, options.Default(), sampleText, 80, 24)
	all := strings.Join(plain(r.frame()), "\n")
	for _, s := range []string{"slyde", "settings", "punctuation", "enter restart", "english"} {
		if !strings.Contains(all, s) {
			t.Errorf("%q is missing before typing", s)
		}
	}
	r.typeText("lo")
	f := r.frame()
	all = strings.Join(plain(f), "\n")
	for _, s := range []string{"slyde", "settings", "punctuation", "restart", "english"} {
		if strings.Contains(all, s) {
			t.Errorf("%q is still there while typing", s)
		}
	}
	if len(f.Zones) != 0 {
		t.Errorf("hidden parts can still be clicked: %v", f.Zones)
	}
	r = newRig(t, with(func(o *options.Options) { o.Bar, o.Hints = "always", "always" }), sampleText, 80, 24)
	r.typeText("lo")
	all = strings.Join(plain(r.frame()), "\n")
	if !strings.Contains(all, "punctuation") || !strings.Contains(all, "restart") {
		t.Error("always shown parts are gone while typing")
	}
}

func TestZonesMatchTheirText(t *testing.T) {
	want := map[string]ui.Action{
		"@ punctuation": {Kind: ui.Set, ID: "punctuation", Value: "on"},
		"# numbers":     {Kind: ui.Set, ID: "numbers", Value: "on"},
		"A words":       {Kind: ui.Set, ID: "mode", Value: "words"},
		"60":            {Kind: ui.Set, ID: "time", Value: "60"},
		"+ custom":      {Kind: ui.Open, ID: "palette", Value: "time"},
		"* settings":    {Kind: ui.Open, ID: "settings"},
		"? help":        {Kind: ui.Open, ID: "help"},
	}
	r := newRig(t, options.Default(), sampleText, 90, 24)
	f := r.frame()
	for _, z := range f.Zones {
		text := ansi.Cut(plain(f)[z.Y], z.X, z.X+z.W)
		if a, ok := want[text]; ok {
			if a != z.Action {
				t.Errorf("%q does %+v, want %+v", text, z.Action, a)
			}
			delete(want, text)
		}
	}
	if len(want) != 0 {
		t.Errorf("not clickable: %v", want)
	}
}

func TestCaretFollowsEveryLetter(t *testing.T) {
	for _, mode := range []string{"wrap", "tape_letter", "tape_word"} {
		for _, size := range [][2]int{{120, 40}, {80, 24}, {40, 12}, {30, 6}} {
			t.Run(fmt.Sprint(mode, size), func(t *testing.T) {
				t.Parallel()
				for _, lines := range []int{0, 1, 2, 3, 5} {
					o := with(func(o *options.Options) { o.LineMode, o.Lines, o.Mode = mode, lines, "words" })
					r := newRig(t, o, sampleText, size[0], size[1])
					rest := []rune(sampleText)
					for i, c := range rest {
						word, _, _ := strings.Cut(string(rest[i:]), " ")
						if c == ' ' {
							word = " "
						}
						wantUnder(t, r.frame(), word)
						r.typeText(string(c))
					}
				}
			})
		}
	}
}

func TestCurrentLineStaysOnRowTwo(t *testing.T) {
	r := newRig(t, options.Default(), sampleText, 40, 24)
	first := r.frame().Cursor.Y
	seen := 0
	for _, c := range sampleText {
		r.typeText(string(c))
		y := r.frame().Cursor.Y
		if y != first && y != first+1 || seen == 1 && y != first+1 {
			t.Fatalf("caret on row %d, first row is %d", y, first)
		}
		if y == first+1 {
			seen = 1
		}
	}
	if seen == 0 {
		t.Fatal("never reached a second line")
	}
}

func TestAllLines(t *testing.T) {
	o := with(func(o *options.Options) { o.Lines, o.Mode = 0, "words" })
	r := newRig(t, o, sampleText, 40, 40)
	if all := strings.Join(plain(r.frame()), "\n"); !strings.Contains(all, "study") {
		t.Fatal("the last word is not shown")
	}
	for _, c := range strings.TrimSuffix(sampleText, "y") {
		r.typeText(string(c))
		if all := strings.Join(plain(r.frame()), "\n"); !strings.Contains(all, "long few") || !strings.Contains(all, "study") {
			t.Fatal("lines scrolled although they all fit")
		}
	}
}

func TestExtraLettersWrap(t *testing.T) {
	// 20 columns: "aaaa bbbb cccc dddd" is 19 wide.
	o := with(func(o *options.Options) { o.MaxWidth, o.Mode = 20, "words" })
	r := newRig(t, o, "aaaa bbbb cccc dddd eeee ffff", 80, 24)
	r.typeText("aaaa bbbb cccc dddd")
	top := r.frame().Cursor
	r.typeText("x")
	if c := r.frame().Cursor; c.Y != top.Y || c.X != top.X+1 {
		t.Fatalf("one extra letter still fits, but the caret went from %v to %v", top, c)
	}
	r.typeText("y")
	c := r.frame().Cursor
	if c.Y != top.Y+1 || c.X != 30+6 {
		t.Fatalf("the word should move to the next line; caret at %d,%d", c.X, c.Y)
	}
	line := strings.TrimSpace(plain(r.frame())[top.Y])
	r.backspace(2)
	if got := strings.TrimSpace(plain(r.frame())[top.Y]); got != line {
		t.Fatalf("a typed line wrapped again: %q, then %q", line, got)
	}
}

func TestBackToEarlierLine(t *testing.T) {
	o := with(func(o *options.Options) { o.MaxWidth, o.Mode = 20, "words" })
	r := newRig(t, o, "aaaa bbbb cccc dddd eeee ffff", 80, 24)
	r.typeText("aaaa bbbb cccc ddd")
	y := r.frame().Cursor.Y
	r.typeText(" ")
	wantUnder(t, r.frame(), "eeee")
	r.backspace(1)
	if c := r.frame().Cursor; c.Y != y {
		t.Fatalf("caret on row %d, want %d", c.Y, y)
	}
	wantUnder(t, r.frame(), "d ")
}

func TestLongWordIsSplit(t *testing.T) {
	word := strings.Repeat("abcdefghij", 5)
	o := with(func(o *options.Options) { o.MaxWidth, o.Mode = 20, "words" })
	r := newRig(t, o, "hi "+word+" end", 80, 24)
	r.typeText("hi ")
	for i, c := range word {
		wantUnder(t, r.frame(), string(word[i]))
		if x := r.frame().Cursor.X; x != 30+i%20 {
			t.Fatalf("letter %d is in column %d", i, x)
		}
		r.typeText(string(c))
	}
	r.typeText(" ")
	wantUnder(t, r.frame(), "end")
}

func TestWideCharacters(t *testing.T) {
	for _, mode := range []string{"wrap", "tape_letter", "tape_word"} {
		o := with(func(o *options.Options) { o.LineMode, o.Mode, o.MaxWidth = mode, "words", 20 })
		text := "漢字 naïve 漢漢漢漢漢漢漢 日本 語"
		r := newRig(t, o, text, 60, 24)
		for _, c := range strings.TrimSuffix(text, "語") {
			wantUnder(t, r.frame(), string(c))
			r.typeText(string(c))
		}
		wantUnder(t, r.frame(), "語")
	}
}

func TestResizeKeepsTheCaret(t *testing.T) {
	r := newRig(t, options.Default(), sampleText, 120, 40)
	typed, _, _ := strings.Cut(sampleText, "never")
	r.typeText(typed)
	for w := 30; w <= 130; w++ {
		r.m.SetSize(w, 24)
		wantUnder(t, r.frame(), "never")
	}
}

func TestTapeKeepsItsColumn(t *testing.T) {
	o := with(func(o *options.Options) { o.LineMode = "tape_letter" })
	r := newRig(t, o, sampleText, 80, 24)
	want := r.frame().Cursor.X
	r.typeText("long fexxxx")
	if got := r.frame().Cursor.X; got != want || got != 40 {
		t.Fatalf("caret in column %d, want %d", got, want)
	}
	o.LineMode = "tape_word"
	r = newRig(t, o, sampleText, 80, 24)
	r.typeText("long few ho")
	f := r.frame()
	if f.Cursor.X != 42 || !strings.HasPrefix(ansi.Cut(plain(f)[f.Cursor.Y], 40, 80), "home very") {
		t.Fatalf("the word does not start in the middle: caret %d", f.Cursor.X)
	}
	if edgeCell := r.m.c.cells[f.Cursor.Y*80+77]; edgeCell.st&stDim == 0 && edgeCell.r != ' ' {
		t.Error("the end of the line is not dim")
	}
}

func TestCaretStyles(t *testing.T) {
	for value, shape := range map[string]tea.CursorShape{"bar": tea.CursorBar, "block": tea.CursorBlock, "underline": tea.CursorUnderline} {
		r := newRig(t, with(func(o *options.Options) { o.Caret, o.CaretBlink = value, value == "bar" }), sampleText, 80, 24)
		if c := r.frame().Cursor; c.Shape != shape || c.Blink != (value == "bar") {
			t.Errorf("%s: got %+v", value, c)
		}
	}
	r := newRig(t, with(func(o *options.Options) { o.Caret = "off" }), sampleText, 80, 24)
	if r.frame().Cursor != nil {
		t.Error("caret off still shows a cursor")
	}
}

func TestHighlight(t *testing.T) {
	// Styles after typing "aa b" of "aa bb cc dd ee ff": aa, typed b, next b, cc, dd, ee, ff.
	for value, want := range map[string][7]style{
		"off":        {stSub, stSub, stSub, stSub, stSub, stSub, stSub},
		"letter":     {stText, stText, stSub, stSub, stSub, stSub, stSub},
		"word":       {stText, stMain, stMain, stSub, stSub, stSub, stSub},
		"next_word":  {stText, stMain, stMain, stMain, stSub, stSub, stSub},
		"next_two":   {stText, stMain, stMain, stMain, stMain, stSub, stSub},
		"next_three": {stText, stMain, stMain, stMain, stMain, stMain, stSub},
	} {
		r := newRig(t, with(func(o *options.Options) { o.Highlight = value }), "aa bb cc dd ee ff", 80, 24)
		r.typeText("aa b")
		for i, dx := range []int{-4, -1, 0, 2, 5, 8, 11} {
			if got := r.styleAt(dx); got != want[i] {
				t.Errorf("%s: cell %d has style %d, want %d", value, dx, got, want[i])
			}
		}
	}
}

func TestColours(t *testing.T) {
	for _, c := range []struct {
		colourful, flip bool
		typed, ahead    style
	}{{false, false, stText, stSub}, {true, false, stMain, stSub}, {false, true, stSub, stText}, {true, true, stMain, stText}} {
		r := newRig(t, with(func(o *options.Options) { o.Colourful, o.FlipColours = c.colourful, c.flip }), sampleText, 80, 24)
		r.typeText("l")
		if a, b := r.styleAt(-1), r.styleAt(0); a != c.typed || b != c.ahead {
			t.Errorf("%+v: got %d and %d", c, a, b)
		}
	}
}

func TestBlocked(t *testing.T) {
	o := with(func(o *options.Options) { o.StopOnError = "letter" })
	r := newRig(t, o, sampleText, 80, 24)
	r.typeText("lox")
	if a, b, c := r.styleAt(-1), r.styleAt(0), r.styleAt(1); a != stText || b != stError || c != stSub {
		t.Errorf("letter highlight: got %d %d %d", a, b, c)
	}
	wantUnder(t, r.frame(), "ng few")
	o = options.SingleLineLook(options.Default())
	o.StopOnError = "letter"
	r = newRig(t, o, sampleText, 80, 24)
	r.typeText("lox")
	for dx := -2; dx < 2; dx++ {
		if got := r.styleAt(dx); got != stError {
			t.Errorf("word highlight: cell %d has style %d", dx, got)
		}
	}
	r.typeText("n")
	if got := r.styleAt(0); got != stMain {
		t.Errorf("still marked after the right key: %d", got)
	}
}

func TestBlindHidesEveryCue(t *testing.T) {
	for _, stop := range []string{"off", "letter", "word"} {
		for _, typo := range []string{"off", "below", "replace"} {
			for _, highlight := range []string{"letter", "word"} {
				o := with(func(o *options.Options) {
					o.Blind, o.StopOnError, o.TypoDisplay, o.Highlight, o.LiveAcc = true, stop, typo, highlight, true
				})
				r := newRig(t, o, sampleText, 80, 24)
				for _, c := range "lxngzzz fe homy xx" {
					r.typeText(string(c))
					for _, cell := range r.m.c.cells {
						if s := cell.st &^ stDim; s == stError || s == stExtra || s == stKeyWrong {
							t.Fatalf("a mistake shows with %s, %s, %s", stop, typo, highlight)
						}
						if cell.r == '%' {
							t.Fatal("accuracy shows")
						}
					}
				}
			}
		}
	}
}

func TestTypoDisplay(t *testing.T) {
	get := func(value string) (*rig, ui.Frame) {
		r := newRig(t, with(func(o *options.Options) { o.TypoDisplay = value }), sampleText, 80, 24)
		r.typeText("lozg")
		return r, r.frame()
	}
	_, f := get("off")
	if l := plain(f)[f.Cursor.Y]; !strings.Contains(l, "long few") {
		t.Errorf("off: %q", l)
	}
	_, f = get("replace")
	if l := plain(f)[f.Cursor.Y]; !strings.Contains(l, "lozg few") {
		t.Errorf("replace: %q", l)
	}
	r, f := get("below")
	if l := plain(f)[f.Cursor.Y]; !strings.Contains(l, "long few") {
		t.Errorf("below: %q", l)
	}
	if got := r.m.c.cells[(f.Cursor.Y+1)*80+f.Cursor.X-2]; got.r != 'z' || got.st != stError {
		t.Errorf("below: %q under the wrong letter", got.r)
	}
}

func TestExtraLetters(t *testing.T) {
	r := newRig(t, options.Default(), sampleText, 80, 24)
	r.typeText("longxy")
	if l := plain(r.frame())[r.frame().Cursor.Y]; !strings.Contains(l, "longxy few") || r.styleAt(-1) != stExtra {
		t.Errorf("extra letters are not shown: %q", l)
	}
	r = newRig(t, with(func(o *options.Options) { o.HideExtra = true }), sampleText, 80, 24)
	r.typeText("longxy")
	wantUnder(t, r.frame(), " few")
}

func TestTypedEffects(t *testing.T) {
	for value, want := range map[string]cell{
		"keep": {'w', 1, stText}, "hide": {' ', 1, stNone},
		"fade": {'w', 1, stText | stDim}, "dots": {'·', 1, stText},
	} {
		r := newRig(t, with(func(o *options.Options) { o.TypedEffect = value }), sampleText, 80, 24)
		r.typeText("long few h")
		c := r.frame().Cursor
		if got := r.m.c.cells[c.Y*80+c.X-3]; got != want {
			t.Errorf("%s: got %+v, want %+v", value, got, want)
		}
		if got := r.m.c.cells[c.Y*80+c.X-1]; got.r != 'h' {
			t.Errorf("%s changed the current word", value)
		}
	}
}

func TestUnfocused(t *testing.T) {
	const message = "press any key to focus"
	r := newRig(t, options.Default(), sampleText, 80, 24)
	r.typeText("lo")
	y := r.frame().Cursor.Y
	r.m.SetFocused(false)
	f := r.frame()
	if f.Cursor != nil || !strings.Contains(ansi.Strip(f.Content), message) {
		t.Error("no warning, or the cursor still shows")
	}
	if got := r.m.c.cells[y*80+2]; got.r != 'l' || got.st&stDim == 0 {
		t.Errorf("the words are not dim: %+v", got)
	}
	r = newRig(t, with(func(o *options.Options) { o.FocusWarning = false }), sampleText, 80, 24)
	r.m.SetFocused(false)
	f = r.frame()
	if f.Cursor != nil || strings.Contains(ansi.Strip(f.Content), message) {
		t.Error("a warning although it is off, or the cursor still shows")
	}
}

func TestCounter(t *testing.T) {
	row := func(r *rig) string {
		f := r.frame()
		return strings.TrimSpace(plain(f)[f.Cursor.Y-1])
	}
	r := newRig(t, options.Default(), sampleText, 80, 24)
	r.typeText("l")
	if got := row(r); got != "30" {
		t.Errorf("at the start: %q", got)
	}
	r.now = r.now.Add(6500 * time.Millisecond)
	if got := row(r); got != "24" {
		t.Errorf("after 6.5 s: %q", got)
	}
	r = newRig(t, with(func(o *options.Options) { o.Mode, o.LiveWPM, o.LiveAcc = "words", true, true }), "aa bb cc", 80, 24)
	r.typeText("aa bb c")
	r.now = r.now.Add(time.Second)
	if got := row(r); !strings.HasPrefix(got, "2/3   ") || !strings.HasSuffix(got, " wpm   100%") {
		t.Errorf("words mode: %q", got)
	}
	r = newRig(t, with(func(o *options.Options) { o.Counter = "bar" }), sampleText, 80, 24)
	r.typeText("l")
	r.now = r.now.Add(15 * time.Second)
	if got := row(r); strings.Count(got, "━") != 38 || strings.Count(got, "─") != 38 {
		t.Errorf("bar after half the time: %q", got)
	}
	r = newRig(t, with(func(o *options.Options) { o.Counter = "off" }), sampleText, 80, 24)
	r.typeText("l")
	if got := row(r); got != "" {
		t.Errorf("counter off: %q", got)
	}
}

func TestSmallWindowsDropPartsInOrder(t *testing.T) {
	o := with(func(o *options.Options) { o.Mode = "words" })
	r := newRig(t, o, sampleText, 80, 24)
	shown := func(h int) string {
		r.m.SetSize(80, h)
		all, out := strings.Join(plain(r.frame()), "\n"), ""
		for _, part := range []struct{ text, id string }{{"slyde", "H"}, {"punctuation", "B"}, {"q  w  e", "K"}, {"restart", "h"}} {
			if strings.Contains(all, part.text) {
				out += part.id
			}
		}
		return out
	}
	for h, want := range map[int]string{24: "HBKh", 15: "HBKh", 14: "HBK", 13: "HBK", 12: "HB", 8: "HB", 7: "H", 6: "H"} {
		if got := shown(h); got != want {
			t.Errorf("height %d shows %q, want %q", h, got, want)
		}
	}
	r.m.SetSize(80, 5)
	if !strings.Contains(ansi.Strip(r.frame().Content), "make the window bigger") {
		t.Error("no message in a tiny window")
	}
}

func TestOwnText(t *testing.T) {
	r := newRig(t, with(func(o *options.Options) { o.Mode = "words" }), "just my words", 80, 24)
	r.m.SetTextName("notes.txt")
	all := ansi.Strip(r.frame().Content)
	if !strings.Contains(all, "notes.txt") || strings.Contains(all, "punctuation") || strings.Contains(all, "english") {
		t.Errorf("wrong header for the user's own text:\n%s", all)
	}
}

func TestNewTestStartsAtTheTop(t *testing.T) {
	r := newRig(t, options.Default(), sampleText, 40, 24)
	y := r.frame().Cursor.Y
	r.typeText(sampleText[:100])
	other := newRig(t, options.Default(), sampleText, 40, 24)
	r.e = other.e
	r.m.Reset()
	if c := r.frame().Cursor; c.Y != y {
		t.Errorf("caret on row %d, want %d", c.Y, y)
	}
	wantUnder(t, r.frame(), "long few")
}

func TestKeymapReact(t *testing.T) {
	r := newRig(t, options.Default(), sampleText, 80, 24)
	lit := func(key rune, after time.Duration) style {
		s := r.m.newScene(r.e, start.Add(after))
		return r.m.litStyles(s)[key]
	}
	press := func(code rune, text string, o engine.Outcome, at time.Duration) {
		r.m.Press(tea.Key{Code: code, Text: text}, o, start.Add(at))
	}
	ms := time.Millisecond

	// Without releases: out after 120 ms.
	press('l', "l", engine.Correct, 0)
	if lit('l', 0) != stKeyDown || lit('l', 119*ms) != stKeyDown || lit('l', 120*ms) != stNone {
		t.Error("the key should be lit for exactly 120 ms")
	}
	if d, ok := r.m.NextFade(start.Add(20 * ms)); !ok || d != 100*ms {
		t.Errorf("NextFade gave %v %v", d, ok)
	}
	if _, ok := r.m.NextFade(start.Add(120 * ms)); ok {
		t.Error("NextFade after the key went out")
	}
	press('x', "x", engine.Wrong, 0)
	if lit('x', 0) != stKeyWrong {
		t.Error("a wrong key should look wrong")
	}
	press(';', ":", engine.Correct, 0)
	press('w', "", engine.Deleted, 0) // ctrl+w
	if lit(';', 0) != stKeyDown || lit('w', 0) != stNone {
		t.Error("shifted keys light their base key, shortcuts light nothing")
	}

	// With releases: lit until released, but at most 1 s. Shift may go up first.
	r.m.Release(tea.Key{Code: 'l'})
	press('a', "A", engine.Correct, 0)
	press('b', "b", engine.Correct, 0)
	if lit('a', 999*ms) != stKeyDown || lit('a', time.Second) != stNone {
		t.Error("a held key should stay lit for up to 1 s")
	}
	r.m.Release(tea.Key{Code: 'a'})
	if lit('a', 1*ms) != stNone || lit('b', 1*ms) != stKeyDown {
		t.Error("a release should put out only its own key")
	}
	r.m.SetFocused(false)
	if lit('b', 1*ms) != stNone {
		t.Error("losing focus should put out every key")
	}
}

func TestKeymapNext(t *testing.T) {
	o := with(func(o *options.Options) { o.Keymap = "next" })
	r := newRig(t, o, "Ab cd ef", 80, 24)
	for _, step := range []struct {
		typed string
		want  rune
	}{{"", 'a'}, {"A", 'b'}, {"b", ' '}, {" ", 'c'}} {
		r.typeText(step.typed)
		got := r.m.litStyles(r.m.newScene(r.e, r.now))
		if len(got) != 1 || got[step.want] != stKeyNext {
			t.Errorf("after %q: %v, want %q", step.typed, got, step.want)
		}
	}
	if _, ok := r.m.NextFade(r.now); ok {
		t.Error("nothing fades in this mode")
	}
}

func TestKeymapLooks(t *testing.T) {
	draw := func(change func(*options.Options)) string {
		return ansi.Strip(newRig(t, with(change), sampleText, 80, 24).frame().Content)
	}
	for layout, rows := range keymapRows {
		all := draw(func(o *options.Options) { o.KeymapLayout = layout })
		for _, row := range rows {
			if spaced := strings.Join(strings.Split(row, ""), "  "); !strings.Contains(all, spaced) {
				t.Errorf("%s: row %q is missing", layout, row)
			}
		}
	}
	if !strings.Contains(draw(func(o *options.Options) { o.KeymapLegend = "upper" }), "Q  W  E") {
		t.Error("no uppercase letters")
	}
	if strings.Contains(draw(func(o *options.Options) { o.KeymapLegend = "blank" }), "q  w  e") {
		t.Error("blank keys have letters")
	}
	if strings.Contains(draw(func(o *options.Options) { o.Keymap = "off" }), "q  w  e") {
		t.Error("the keymap shows although it is off")
	}
}

func bench(b *testing.B, change func(*options.Options), text string, words, typed int) {
	list := strings.Fields(text)
	r := newRig(b, with(change), strings.Repeat(strings.Join(list, " ")+" ", words/len(list)+1), 200, 50)
	for i := range typed {
		// Every fourth letter is wrong.
		letter := 'z'
		if w := r.e.Word(r.e.Current()); i%4 != 3 && len(w.Typed) < len(w.Target) {
			letter = w.Target[len(w.Typed)]
		}
		r.e.Insert(letter, start)
		if i%6 == 5 {
			r.e.Insert(' ', start)
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		r.m.Frame(r.e, start)
	}
}

func BenchmarkFrame(b *testing.B) {
	bench(b, func(o *options.Options) {}, sampleText, 100, 300)
}
func BenchmarkFrame10Words(b *testing.B) {
	bench(b, func(o *options.Options) { o.Mode = "words" }, "one two three four five six seven eight nine ten", 1, 20)
}
func BenchmarkFrame5000Words(b *testing.B) {
	bench(b, func(o *options.Options) { o.Mode = "words" }, sampleText, 5000, 20000)
}
func BenchmarkFrameAllLines(b *testing.B) {
	bench(b, func(o *options.Options) { o.Mode, o.Lines, o.MaxWidth = "words", 0, 200 }, sampleText, 5000, 20000)
}
func BenchmarkFrameTape(b *testing.B) {
	bench(b, func(o *options.Options) { o.LineMode, o.MaxWidth = "tape_letter", 200 }, sampleText, 100, 300)
}

// The first frame of a test counts every line, so it is the slowest one.
func BenchmarkFirstFrame5000Words(b *testing.B) {
	o := with(func(o *options.Options) { o.Mode, o.Lines = "words", 0 })
	r := newRig(b, o, strings.Repeat(sampleText+" ", 157), 200, 50)
	for b.Loop() {
		r.m.Reset()
		r.m.Frame(r.e, start)
	}
}

func TestCustomOpensTheCurrentMode(t *testing.T) {
	for _, mode := range []string{"time", "words"} {
		// 90 columns shows the full bar, 60 the shorter one.
		for _, width := range []int{90, 60} {
			r := newRig(t, with(func(o *options.Options) { o.Mode = mode }), sampleText, width, 24)
			f := r.frame()
			found := false
			for _, z := range f.Zones {
				if !strings.Contains(ansi.Cut(plain(f)[z.Y], z.X, z.X+z.W), "custom") {
					continue
				}
				found = true
				if want := (ui.Action{Kind: ui.Open, ID: "palette", Value: mode}); z.Action != want {
					t.Errorf("%s at %d columns: got %+v, want %+v", mode, width, z.Action, want)
				}
			}
			if !found {
				t.Errorf("%s at %d columns: custom cannot be clicked", mode, width)
			}
		}
	}
}

const (
	russianText = "привет мир это просто хороший день когда люди пишут длинные слова быстро"
	chineseText = "漢字 今天 天氣 很好 我們 一起 學習 打字 練習 每天 進步 一點"
)

func BenchmarkFrameRussian(b *testing.B) {
	bench(b, func(o *options.Options) { o.MaxWidth = 200 }, russianText, 100, 300)
}
func BenchmarkFrameRussianAllLines(b *testing.B) {
	bench(b, func(o *options.Options) { o.Mode, o.Lines, o.MaxWidth = "words", 0, 200 }, russianText, 5000, 3000)
}
func BenchmarkFrameChinese(b *testing.B) {
	bench(b, func(o *options.Options) { o.MaxWidth = 200 }, chineseText, 100, 300)
}
func BenchmarkFrameChineseAllLines(b *testing.B) {
	bench(b, func(o *options.Options) { o.Mode, o.Lines, o.MaxWidth = "words", 0, 200 }, chineseText, 5000, 3000)
}

// Review finding 1: some letters join even a plain one, and made the row too short.
func TestJoiningLettersKeepTheWidth(t *testing.T) {
	for _, typed := range []string{"longx\u093e", "longa\u0e33", "xx\u093e", "xx\u0e33"} {
		for _, typo := range []string{"off", "below", "replace"} {
			r := newRig(t, with(func(o *options.Options) { o.TypoDisplay = typo }), sampleText, 80, 24)
			r.typeText(typed) // frame checks the width
		}
	}
}

// Every character there is, before and after a letter, itself and other scripts.
func TestEveryCharacterKeepsTheWidth(t *testing.T) {
	const parts = 16
	p := newPens(theme.New("unicode", "cyan", true))
	for part := range rune(parts) {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			var c canvas
			for r := part; r <= 0x10ffff; r += parts {
				c.reset(24, 1)
				c.text(0, 0, string([]rune{'x', r, 'x', r, r, '漢', r, '가', r, 'я', r}), stText)
				if got := lipgloss.Width(c.String(&p)); got != 24 {
					t.Fatalf("%U makes the row %d wide, not 24", r, got)
				}
			}
		})
	}
}

// Review finding 2: measuring the same letters again on every frame was too slow.
func TestLettersAreMeasuredOnce(t *testing.T) {
	lookUp('я')
	lookUp('漢')
	if n := testing.AllocsPerRun(100, func() { joins(cell{r: 'я', w: 1}, cell{r: '漢', w: 2}) }); n != 0 {
		t.Errorf("%v allocations for letters seen before", n)
	}
	if shapes['я'].Load() == 0 || shapes['漢'].Load() == 0 {
		t.Error("the letters are not remembered")
	}
}

// statusRow is the row above the caret.
func (r *rig) statusRow() string {
	f := r.frame()
	return plain(f)[f.Cursor.Y-1]
}

// Review finding 3.
func TestBlindHidesLiveSpeed(t *testing.T) {
	o := with(func(o *options.Options) { o.Blind, o.LiveWPM, o.LiveAcc = true, true, true })
	var rows []string
	for _, typed := range []string{"long few home", "long few homx"} {
		r := newRig(t, o, sampleText, 80, 24)
		r.typeText(typed)
		r.now = r.now.Add(2 * time.Second)
		rows = append(rows, r.statusRow())
	}
	if rows[0] != rows[1] || strings.Contains(rows[0], "wpm") {
		t.Errorf("a mistake shows: %q and %q", rows[0], rows[1])
	}
}

// Review finding 4.
func TestLiveNumbersFit(t *testing.T) {
	for _, lineMode := range []string{"wrap", "tape_letter", "tape_word"} {
		for _, counter := range []string{"off", "number", "bar"} {
			for _, width := range []int{30, 40, 80} {
				for _, maxWidth := range []int{20, 80} {
					o := with(func(o *options.Options) {
						o.Mode, o.LiveWPM, o.LiveAcc = "words", true, true
						o.LineMode, o.Counter, o.MaxWidth = lineMode, counter, maxWidth
					})
					r := newRig(t, o, strings.Repeat("the quick ", 2500), width, 12)
					r.typeText("the quick ")
					r.now = r.now.Add(time.Second)
					if got := r.statusRow(); !strings.Contains(got, " wpm   100%") {
						t.Errorf("%s, %s, %d wide, max %d: %q", lineMode, counter, width, maxWidth, got)
					}
				}
			}
		}
	}
}

// Review finding 5.
func TestAllLinesGrowDownwards(t *testing.T) {
	for _, keymap := range []string{"off", "react"} {
		for _, typo := range []string{"off", "below"} {
			o := with(func(o *options.Options) {
				o.Mode, o.Lines, o.MaxWidth, o.Hints = "words", 0, 40, "always"
				o.Keymap, o.TypoDisplay = keymap, typo
			})
			r := newRig(t, o, sampleText, 80, 40)
			top := r.frame().Cursor.Y
			lines := r.m.flow.total
			for _, w := range []string{"long", "few", "home"} {
				r.typeText(w + strings.Repeat("x", 20) + " ")
				f := r.frame()
				if !strings.Contains(plain(f)[top], "long") {
					t.Fatalf("the top row moved:\n%s", strings.Join(plain(f), "\n"))
				}
			}
			all := strings.Join(plain(r.frame()), "\n")
			for _, want := range []string{"study", "enter restart"} {
				if !strings.Contains(all, want) {
					t.Errorf("keymap %s, typos %s: %q is gone:\n%s", keymap, typo, want, all)
				}
			}
			if keymap != "off" && !strings.Contains(all, "q  w  e") {
				t.Error("the keymap is gone")
			}
			if now := r.m.linesNow(r.m.newScene(r.e, r.now), 100); now <= lines {
				t.Fatalf("the test did not add lines: %d, then %d", lines, now)
			}
		}
	}
}

// Review finding 6.
func TestRefusedKeyOnAFullWord(t *testing.T) {
	for _, highlight := range []string{"off", "letter"} {
		for _, blind := range []bool{false, true} {
			o := with(func(o *options.Options) { o.StopOnError, o.Highlight, o.Blind = "letter", highlight, blind })
			r := newRig(t, o, sampleText, 80, 24)
			r.typeText("long")
			before := r.styleAt(-1)
			r.typeText("x")
			want := stError
			if blind {
				want = before
			}
			if got := r.styleAt(-1); got != want {
				t.Errorf("%s, blind %v: last letter has style %d, want %d", highlight, blind, got, want)
			}
			if got := r.styleAt(-2); got == stError {
				t.Error("more than the last letter is marked")
			}
		}
	}
}

// Review finding 7.
func TestNoSpaceAfterAnUnsplitWord(t *testing.T) {
	o := with(func(o *options.Options) { o.Keymap, o.Mode = "off", "words" })
	word := strings.Repeat("q", 26)
	r := newRig(t, o, word+" end of it", 30, 12)
	r.typeText(word)
	before := plain(r.frame())
	r.typeText("qq")
	r.backspace(2)
	f := r.frame()
	if y := f.Cursor.Y; plain(f)[y] != before[y] || plain(f)[y+1] != before[y+1] {
		t.Errorf("the words moved:\n%s", strings.Join(plain(f), "\n"))
	}
}

// Review finding 8.
func TestLongNameKeepsTheDetails(t *testing.T) {
	o := with(func(o *options.Options) { o.StopOnError, o.Blind = "letter", true })
	for _, name := range []string{strings.Repeat("name", 10), strings.Repeat("漢", 40)} {
		for _, width := range []int{30, 40, 80} {
			r := newRig(t, o, sampleText, width, 12)
			r.m.SetTextName(name)
			got := r.statusRow()
			if !strings.Contains(got, "stop on letter") || !strings.Contains(got, "blind") || !strings.Contains(got, name[:3]) {
				t.Errorf("%d wide: %q", width, got)
			}
		}
	}
}

// Review findings 9 and 10.
func TestLiveNumbersAreCalm(t *testing.T) {
	r := newRig(t, with(func(o *options.Options) { o.LiveWPM, o.LiveAcc, o.Time = true, true, 10 }), sampleText, 80, 24)
	r.typeText("lo")
	began := r.now.Add(-100 * time.Millisecond)
	r.now = began.Add(999 * time.Millisecond)
	first := r.statusRow()
	if strings.Contains(first, "wpm") {
		t.Errorf("speed in the first second: %q", first)
	}
	// 10 seconds left, then 9, and the numbers beside it must not move.
	for _, after := range []time.Duration{time.Second, 5 * time.Second} {
		r.now = began.Add(after)
		got := r.statusRow()
		if !strings.Contains(got, "wpm") || strings.Index(got, "100%") != strings.Index(first, "100%") {
			t.Errorf("after %v: %q, before %q", after, got, first)
		}
	}
}
