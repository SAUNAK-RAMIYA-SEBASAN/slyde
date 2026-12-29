// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package typing

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui/theme"
)

var lineModes = []string{"wrap", "tape_letter", "tape_word"}

// space measures the empty columns on both sides of some rows of the finished picture,
// taken together. Only for text whose characters are all one cell wide.
func space(rows []string) (left, right int) {
	left, right = 1000, 1000
	for _, row := range rows {
		if strings.TrimSpace(row) != "" {
			left = min(left, len(row)-len(strings.TrimLeft(row, " ")))
			right = min(right, len(row)-len(strings.TrimRight(row, " ")))
		}
	}
	return left, right
}

func TestEverythingIsCentred(t *testing.T) {
	looks := map[string]func(*options.Options){
		"default":   func(o *options.Options) {},
		"narrow":    func(o *options.Options) { o.MaxWidth, o.Keymap = 45, "next" },
		"all lines": func(o *options.Options) { o.Mode, o.Lines, o.TypoDisplay = "words", 0, "below" },
		"bar":       func(o *options.Options) { o.Counter, o.Bar, o.Hints = "bar", "always", "always" },
		"bar and live": func(o *options.Options) {
			o.Counter, o.LiveWPM, o.LiveAcc, o.StopOnError = "bar", true, true, "letter"
		},
	}
	for name, change := range looks {
		for _, lineMode := range lineModes {
			t.Run(name+" "+lineMode, func(t *testing.T) {
				t.Parallel()
				o := with(change)
				o.LineMode = lineMode
				for width := 30; width <= 220; width++ {
					for _, height := range []int{6, 9, 13, 24, 41} {
						r := newRig(t, o, sampleText, width, height)
						checkCentred(t, r)
						r.key('l')
						r.now = r.now.Add(2 * time.Second)
						checkCentred(t, r)
					}
				}
			})
		}
	}
}

func checkCentred(t *testing.T, r *rig) {
	t.Helper()
	f := r.m.Frame(r.e, r.now)
	rows, s := plain(f), r.m.newScene(r.e, r.now)
	p := r.m.plan(s)
	check := func(what string, y, n int) {
		if y < 0 {
			return
		}
		left, right := space(rows[y : y+n])
		if left == 1000 {
			if !s.started {
				t.Fatalf("%dx%d: %s is missing", s.w, s.h, what)
			}
			return
		}
		if d := left - right; d < -1 || d > 1 {
			t.Fatalf("%dx%d: %s has %d empty columns on the left and %d on the right\n%s",
				s.w, s.h, what, left, right, strings.Join(rows, "|\n"))
		}
	}
	check("mode bar", p.bar, 1)
	check("keymap", p.keymap, keymapHeight)
	if p.keymap >= 0 {
		check("space bar", p.keymap+keymapHeight-1, 1)
	}
	check("hints", p.hints, 1)
	if !s.started || r.m.o.Counter == "bar" {
		check("status", p.status, 1)
	}
	if p.header >= 0 && !s.started {
		if left, right := space(rows[p.header : p.header+1]); left != right {
			t.Fatalf("%dx%d: header has margins %d and %d", s.w, s.h, left, right)
		}
	}
	if r.m.o.LineMode == "wrap" {
		check("words", p.words, p.lines*s.rowsPer)
		return
	}
	want := s.w / 2
	if s.started && r.m.o.LineMode == "tape_word" {
		want++ // one letter into the word
	}
	if f.Cursor.X != want {
		t.Fatalf("%dx%d: caret in column %d, want %d", s.w, s.h, f.Cursor.X, want)
	}
}

func TestWordsStayInTheirColumn(t *testing.T) {
	// The second text starts with a much shorter line than those that follow.
	short := "a " + strings.Repeat("abcdefghijklmnopqrs ", 2) + sampleText
	for _, text := range []string{sampleText, short} {
		for _, lines := range []int{1, 3} {
			t.Run(fmt.Sprint(text[:4], lines), func(t *testing.T) {
				t.Parallel()
				for width := 30; width <= 130; width += 3 {
					r := newRig(t, with(func(o *options.Options) { o.Lines = lines }), text, width, 24)
					column, moves := -1, 0
					for _, c := range text {
						f := r.m.Frame(r.e, r.now)
						p := r.m.plan(r.m.newScene(r.e, r.now))
						left, right := space(plain(f)[p.words : p.words+p.lines])
						if column >= 0 && left != column {
							moves++
							longest := width - left - right
							if left > column || column+longest < width || moves > 1 {
								t.Fatalf("%d wide: moved from column %d to %d for a line of %d", width, column, left, longest)
							}
						}
						if right < 1 || left < 0 {
							t.Fatalf("%d wide: no room left: %d and %d", width, left, right)
						}
						column = left
						r.key(c)
					}
				}
			})
		}
	}
}

func TestWordsAreCentredAgain(t *testing.T) {
	o := with(func(o *options.Options) { o.Lines = 1 })
	r := newRig(t, o, "a "+strings.Repeat("abcdefghijklmnopqrs", 4)+" end", 120, 24)
	centred := func(when string) {
		t.Helper()
		f := r.frame()
		p := r.m.plan(r.m.newScene(r.e, r.now))
		if left, right := space(plain(f)[p.words : p.words+p.lines]); left-right > 1 || right-left > 1 {
			t.Errorf("%s: %d and %d empty columns", when, left, right)
		}
	}
	// The words may be 80 wide in both windows, so only their place changes.
	centred("at the start")
	r.typeText("a")
	r.m.SetSize(180, 24)
	centred("after a resize")
	o.Lines = 3 // shows a much longer line
	r.m.SetOptions(o)
	centred("after a change of options")
	r.m.Reset()
	centred("after a reset")
}

// Review finding 12: a new height shows other lines, but must not move the words sideways.
func TestHeightKeepsTheColumn(t *testing.T) {
	// The first three lines are one word each, and all that fits in 6 rows.
	text := strings.Repeat(strings.Repeat("a", 45)+" ", 4) + sampleText
	o := with(func(o *options.Options) { o.Mode, o.Lines = "words", 0 })
	r := newRig(t, o, text, 200, 6)
	column := func() int {
		f := r.frame()
		p := r.m.plan(r.m.newScene(r.e, r.now))
		left, _ := space(plain(f)[p.words : p.words+p.lines])
		return left
	}
	low := column()
	r.m.SetSize(200, 40)
	high := column()
	if low == high {
		t.Fatalf("before typing, the words should be centred by the lines now visible: %d and %d\n%s", low, high, strings.Join(plain(r.frame()), "\n"))
	}
	r.typeText("a")
	for _, height := range []int{6, 40, 40, 23} {
		r.m.SetSize(200, height)
		if got := column(); got != high {
			t.Errorf("height %d moved the words from column %d to %d", height, high, got)
		}
	}
}

func TestCounterBarIsCentredAboveShortText(t *testing.T) {
	r := newRig(t, with(func(o *options.Options) { o.Counter, o.Mode = "bar", "words" }), "one two three", 100, 24)
	r.typeText("o")
	if left, right := space([]string{r.statusRow()}); left != 10 || right != 10 {
		t.Errorf("%d and %d empty columns, want 10 and 10", left, right)
	}
}

func TestCounterLinesUpWithTheWords(t *testing.T) {
	r := newRig(t, with(func(o *options.Options) { o.TypoDisplay, o.Mode = "below", "words" }), "one two three", 80, 24)
	r.typeText("xne")
	f := r.frame()
	rows, y := plain(f), f.Cursor.Y
	for name, row := range map[string]string{"counter": rows[y-1], "words": rows[y], "typos": rows[y+1]} {
		if left, _ := space([]string{row}); left != 33 {
			t.Errorf("%s start in column %d, want 33", name, left)
		}
	}
}

// The user saw words that were half dim or cut in half.
func TestTapeShowsWholeWords(t *testing.T) {
	words := strings.Fields(sampleText)
	for _, lineMode := range lineModes[1:] {
		for _, maxWidth := range []int{30, 80} {
			t.Run(fmt.Sprint(lineMode, maxWidth), func(t *testing.T) {
				t.Parallel()
				for width := 30; width <= 120; width += 7 {
					o := with(func(o *options.Options) { o.LineMode, o.MaxWidth, o.Mode = lineMode, maxWidth, "words" })
					r := newRig(t, o, sampleText, width, 12)
					for _, c := range sampleText {
						checkTape(t, r, words)
						r.key(c)
					}
				}
			})
		}
	}
}

func checkTape(t *testing.T, r *rig, words []string) {
	t.Helper()
	f := r.m.Frame(r.e, r.now)
	row := plain(f)[f.Cursor.Y]
	s := r.m.newScene(r.e, r.now)
	from, to := s.left, s.left+s.textW // where the other words may be
	cur := s.cur
	at := f.Cursor.X - len(r.e.Word(cur).Typed)

	// Work out what should be there, and which words are
	// outermost while more follow them.
	want, dim := []byte(strings.Repeat(" ", s.w)), make([]bool, s.w)
	place := func(i, x int, faint bool) {
		copy(want[x:], words[i])
		for j := range words[i] {
			dim[x+j] = faint
		}
	}
	place(cur, at, false)
	fitsAfter := func(i, x int) bool { return i < len(words) && x+len(words[i]) <= to }
	fitsBefore := func(i, end int) bool { return i >= 0 && end-len(words[i]) >= from }
	for i, x := cur+1, at+len(words[cur])+1; fitsAfter(i, x); i++ {
		next := x + len(words[i]) + 1
		place(i, x, i+1 < len(words) && !fitsAfter(i+1, next))
		x = next
	}
	for i, end := cur-1, at-1; fitsBefore(i, end); i-- {
		x := end - len(words[i])
		place(i, x, i > 0 && !fitsBefore(i-1, x-1))
		end = x - 1
	}
	if row != string(want) {
		t.Fatalf("%d wide:\n got %q\nwant %q", s.w, row, want)
	}
	for x, cell := range r.m.c.cells[f.Cursor.Y*s.w : (f.Cursor.Y+1)*s.w] {
		if cell.r != ' ' && (cell.st&stDim != 0) != dim[x] {
			t.Fatalf("%d wide: column %d of %q has dim %v, want %v", s.w, x, row, !dim[x], dim[x])
		}
	}
}

func TestTapeCutsOnlyALongCurrentWord(t *testing.T) {
	long := strings.Repeat("abcdefghij", 12)
	for _, lineMode := range lineModes[1:] {
		o := with(func(o *options.Options) { o.LineMode, o.MaxWidth = lineMode, 40 })
		r := newRig(t, o, "one "+long+" two", 80, 12)
		f := r.frame()
		if row := strings.TrimSpace(plain(f)[f.Cursor.Y]); row != "one" {
			t.Errorf("%s: a word that does not fit is shown: %q", lineMode, row)
		}
		r.typeText("one ")
		for i, c := range long {
			f := r.frame()
			wantUnder(t, f, long[i:min(i+6, len(long))])
			if left, right := space([]string{plain(f)[f.Cursor.Y]}); i < 80 && right != 0 || i > 80 && left != 0 {
				t.Fatalf("%s: the word is not cut at the window's edge: %d and %d", lineMode, left, right)
			}
			if r.styleAt(0)&stDim != 0 {
				t.Fatalf("%s: the word being typed is dim", lineMode)
			}
			r.key(c)
		}
	}
}

func TestHeader(t *testing.T) {
	r := newRig(t, options.Default(), sampleText, 80, 24)
	header := func(width int) string {
		r.m.SetSize(width, 24)
		return strings.Join(strings.Fields(plain(r.frame())[1]), " ")
	}
	const (
		full    = "▪ slyde ★ bests * settings ? help"
		noBests = "▪ slyde * settings ? help"
		bare    = "slyde settings help"
	)
	last := full
	for width := 120; width >= 30; width-- {
		got := header(width)
		if got != last && !(last == full && got == noBests) && !(last == noBests && got == bare) {
			t.Fatalf("%d wide: %q after %q", width, got, last)
		}
		last = got
	}
	if last != bare || header(80) != full {
		t.Errorf("30 wide: %q, 80 wide: %q", last, header(80))
	}

	r.m.SetSize(80, 24)
	f := r.frame()
	row := []rune(plain(f)[1])
	styles := map[rune]style{'▪': stMain, '★': stAccent, '*': stCool, '?': stSpecial}
	for x, c := range row {
		if want, ok := styles[c]; ok && r.m.c.cells[80+x].st != want {
			t.Errorf("%q has style %d, want %d", c, r.m.c.cells[80+x].st, want)
		}
	}
	// The icon and the word are one link.
	var links []string
	for _, z := range f.Zones {
		if z.Y == 1 {
			links = append(links, fmt.Sprintf("%s=%s", string(row[z.X:z.X+z.W]), z.Action.ID))
			if z.Action.Kind != ui.Open || r.m.c.cells[80+z.X+z.W-1].st != stSub {
				t.Errorf("wrong link: %+v", z)
			}
		}
	}
	if got := strings.Join(links, ", "); got != "★ bests=bests, * settings=settings, ? help=help" {
		t.Errorf("links: %s", got)
	}
}

func TestLiveColours(t *testing.T) {
	r := newRig(t, with(func(o *options.Options) { o.LiveWPM, o.LiveAcc = true, true }), sampleText, 80, 24)
	r.typeText("lo")
	r.now = r.now.Add(2 * time.Second)
	y := r.frame().Cursor.Y - 1
	for _, cell := range r.m.c.cells[y*80 : (y+1)*80] {
		if cell.r == 'w' && cell.st != stMain || cell.r == '%' && cell.st != stGood {
			t.Errorf("%q has style %d", cell.r, cell.st)
		}
	}
}

const sixDots = "● ● ● ● ● ●"

func TestDotsAtEverySize(t *testing.T) {
	looks := map[string]func(*options.Options){
		"default":   func(o *options.Options) { o.Bar, o.Hints = "always", "always" },
		"all lines": func(o *options.Options) { o.Mode, o.Lines, o.TypoDisplay = "words", 0, "below" },
		"tape":      func(o *options.Options) { o.LineMode, o.Keymap = "tape_word", "off" },
	}
	for name, change := range looks {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			idle := newRig(t, with(change), sampleText, 80, 24)
			without := newRig(t, with(change), sampleText, 80, 24) // the same screen, but no dots
			look := theme.New("unicode", "cyan", true)
			look.Dots = nil
			without.m.SetTheme(look)
			running := newRig(t, with(change), sampleText, 80, 24)
			running.key('l')
			for height := 6; height <= 60; height++ { // every width was tried once; this is quicker
				seen := 0
				for width := 30; width <= 220; width += 5 {
					for _, r := range []*rig{idle, without, running} {
						r.m.SetSize(width, height)
					}
					f, bare := idle.m.Frame(idle.e, start), without.m.Frame(without.e, start)
					got, want := plain(f), plain(bare)
					all := strings.Join(want, "\n")
					complete := strings.Contains(all, "slyde") && strings.Contains(all, " | ") &&
						strings.Contains(all, "restart") && (idle.m.o.Keymap == "off" || strings.Contains(all, "───"))
					if complete && strings.TrimSpace(want[height-2]+want[height-3]) == "" {
						left := (width - 11) / 2
						want[height-2] = strings.Repeat(" ", left) + sixDots + strings.Repeat(" ", width-11-left)
						seen++
					}
					if strings.Join(got, "\n") != strings.Join(want, "\n") {
						t.Fatalf("%dx%d: got\n%s\nwant\n%s", width, height, strings.Join(got, "\n"), strings.Join(want, "\n"))
					}
					if strings.Contains(got[height-1], "●") || len(f.Zones) != len(bare.Zones) {
						t.Fatalf("%dx%d: dots on the last row, or clickable", width, height)
					}
					checkStart(t, f, running.m.Frame(running.e, running.now), idle.m.plan(idle.m.newScene(idle.e, start)))
				}
				if height == 6 && seen > 0 || height > 40 && seen == 0 {
					t.Errorf("height %d: dots at %d widths", height, seen)
				}
			}
		})
	}
}

// checkStart compares the screen before and after the first key. Rows may empty, and the
// counter replaces the status line, but nothing may move.
func checkStart(t *testing.T, idle, running ui.Frame, p plan) {
	t.Helper()
	before, after := plain(idle), plain(running)
	if strings.Contains(running.Content, "●") {
		t.Fatal("the dots are still there while typing")
	}
	if idle.Cursor.Y != running.Cursor.Y {
		t.Fatalf("the caret went from row %d to %d", idle.Cursor.Y, running.Cursor.Y)
	}
	for y := range before {
		if y != p.status && before[y] != after[y] && strings.TrimSpace(after[y]) != "" {
			t.Fatalf("row %d of %d changed:\n%s\n%s", y, len(before), before[y], after[y])
		}
	}
}

// Review finding 13: at 12 rows the dots came back, because the keymap had made room.
func TestDotsGoFirst(t *testing.T) {
	for _, keymap := range []string{"react", "off"} {
		r := newRig(t, with(func(o *options.Options) { o.Keymap = keymap }), sampleText, 80, 24)
		shown := false
		for height := 6; height <= 60; height++ {
			r.m.SetSize(80, height)
			all := strings.Join(plain(r.frame()), "\n")
			dots := strings.Contains(all, sixDots)
			if shown && !dots {
				t.Errorf("keymap %s: the dots are gone again at %d rows", keymap, height)
			}
			if dots && (!strings.Contains(all, "restart") || keymap != "off" && !strings.Contains(all, "q  w  e")) {
				t.Errorf("keymap %s: dots at %d rows, but another part is missing", keymap, height)
			}
			shown = dots
		}
		if !shown {
			t.Errorf("keymap %s: no dots at all", keymap)
		}
	}
}

func TestDotColours(t *testing.T) {
	r := newRig(t, options.Default(), sampleText, 80, 24)
	f := r.frame()
	row := strings.Split(f.Content, "\n")[22]
	for _, d := range r.m.t.Dots {
		if !strings.Contains(row, d.Style.Render("●")) {
			t.Errorf("no dot like %q in %q", d.Style.Render("●"), row)
		}
	}
	r.m.SetTheme(theme.New("unicode", "cyan", false))
	if strings.Contains(r.frame().Content, "●") {
		t.Error("dots without colour")
	}
}
