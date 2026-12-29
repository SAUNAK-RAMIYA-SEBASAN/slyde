// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package typing

import (
	"strings"
	"sync/atomic"

	"charm.land/lipgloss/v2"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui/theme"
)

// style is a small number, so cells are cheap to store and compare.
type style uint8

const (
	stNone style = iota
	stText
	stSub
	stMain
	stAccent
	stError
	stExtra
	stKey
	stKeyDown
	stKeyWrong
	stGood
	stCool
	stSpecial
	stKeyNext
	stDot      // the first of the colour dots
	styleCount = stDot + dotCount

	// stDim can be added to any style to make it faint.
	stDim style = 1 << 7
)

// dotCount is how many colour dots a theme has.
const dotCount = 6

// placeholder stands in for a character that cannot be drawn in its cell.
const placeholder = '·'

// pen is the text to write before and after a run of one style.
type pen struct{ on, off string }

// pens holds the plain styles first, then the dim ones.
type pens [2 * styleCount]pen

// newPens asks each style once what it writes. Doing it for every run would be slow.
func newPens(t theme.Theme) pens {
	styles := [styleCount]lipgloss.Style{
		stText: t.Text, stSub: t.Sub, stMain: t.Main, stAccent: t.Accent,
		stError: t.Error, stExtra: t.ErrorExtra,
		stKey: t.Key, stKeyDown: t.KeyDown, stKeyWrong: t.KeyWrong,
		stGood: t.Good, stCool: t.Cool, stSpecial: t.Special, stKeyNext: t.KeyNext,
	}
	for i, d := range t.Dots[:min(len(t.Dots), dotCount)] {
		styles[int(stDot)+i] = d.Style
	}
	var p pens
	for i := stText; i < styleCount; i++ {
		p[i] = newPen(styles[i])
		p[styleCount+i] = newPen(styles[i].Faint(true))
	}
	return p
}

func newPen(s lipgloss.Style) pen {
	on, off, _ := strings.Cut(s.Render("x"), "x")
	return pen{on, off}
}

func (p *pens) get(s style) pen {
	if s&stDim != 0 {
		return p[styleCount+s&^stDim]
	}
	return p[s]
}

// cell is one column of the screen. A wide character has w=2 and is followed by a cell with w=0.
type cell struct {
	r  rune
	w  uint8
	st style
}

var blank = cell{r: ' ', w: 1}

// canvas is the picture being drawn. Anything outside it is dropped, so no size can go wrong.
type canvas struct {
	w, h  int
	cells []cell
}

func (c *canvas) reset(w, h int) {
	c.w, c.h = max(w, 0), max(h, 0)
	if n := c.w * c.h; cap(c.cells) < n {
		c.cells = make([]cell, n)
	} else {
		c.cells = c.cells[:n]
	}
	for i := range c.cells {
		c.cells[i] = blank
	}
}

// put draws one character in a slot that is width cells wide.
func (c *canvas) put(x, y int, r rune, width int, st style) {
	if width < 1 || x < 0 || y < 0 || x+width > c.w || y >= c.h {
		return
	}
	own := runeWidth(r)
	if own < 1 || own > width {
		r, own = placeholder, 1
	}
	at := y*c.w + x
	c.cells[at] = cell{r: r, w: uint8(own), st: st}
	for i := 1; i < width; i++ {
		c.cells[at+i] = blank
		if i < own {
			c.cells[at+i].w = 0
		}
	}
}

// text draws s and returns the column after it.
func (c *canvas) text(x, y int, s string, st style) int {
	for _, r := range s {
		w := max(runeWidth(r), 1)
		c.put(x, y, r, w, st)
		x += w
	}
	return x
}

func (c *canvas) String(p *pens) string {
	var b strings.Builder
	b.Grow(len(c.cells) + 16*c.h)
	for y := range c.h {
		if y > 0 {
			b.WriteByte('\n')
		}
		writeRow(&b, c.cells[y*c.w:(y+1)*c.w], p)
	}
	return b.String()
}

func writeRow(b *strings.Builder, row []cell, p *pens) {
	// Most of the screen is empty, so write the blank end of the row in one go.
	end := len(row)
	for end > 0 && row[end-1] == blank {
		end--
	}
	defer writeSpaces(b, len(row)-end)

	current := stNone
	prev := cell{}
	for _, c := range row[:end] {
		if c.w == 0 {
			continue
		}
		if c.st != current {
			b.WriteString(p.get(current).off)
			b.WriteString(p.get(c.st).on)
			current = c.st
		}
		if joins(prev, c) {
			b.WriteRune(placeholder)
			b.WriteString(strings.Repeat(" ", int(c.w)-1))
			prev = blank
			continue
		}
		if c.r < 0x80 {
			b.WriteByte(byte(c.r))
		} else {
			b.WriteRune(c.r)
		}
		prev = c
	}
	b.WriteString(p.get(current).off)
}

var spaces = strings.Repeat(" ", 256)

func writeSpaces(b *strings.Builder, n int) {
	for ; n > len(spaces); n -= len(spaces) {
		b.WriteString(spaces)
	}
	b.WriteString(spaces[:n])
}

// joins reports whether the terminal would merge two neighbours into one character,
// as it does for flags and skin tones. That would shift the rest of the row.
func joins(a, b cell) bool {
	if lookUp(a.r).plain && lookUp(b.r).plain {
		return false
	}
	return lipgloss.Width(string([]rune{a.r, b.r})) != int(a.w)+int(b.w)
}

func runeWidth(r rune) int { return lookUp(r).width }

// shape is what drawing needs to know about a character.
type shape struct {
	width int
	plain bool // never joins a neighbour that is also plain
}

// shapes remembers each character, because measuring one is slow and a screen holds thousands.
// 0 means not measured yet. Characters past the end are rare and measured every time.
var shapes [0x30000]atomic.Uint32

func lookUp(r rune) shape {
	if r >= ' ' && r <= '~' {
		return shape{1, true}
	}
	if r < 0 || int(r) >= len(shapes) {
		return measure(r)
	}
	if v := shapes[r].Load(); v != 0 {
		return shape{int(v >> 2), v&2 != 0}
	}
	s := measure(r)
	v := uint32(s.width)<<2 | 1
	if s.plain {
		v |= 2
	}
	shapes[r].Store(v)
	return s
}

// measure tries the character next to a letter and next to itself. Every Unicode rule for
// joining two characters has at least one side that joins in one of these three tests.
func measure(r rune) shape {
	c := string(r)
	w := lipgloss.Width(c)
	if lipgloss.Width(c+"x") != w+1 {
		// It swallows whatever comes next, even a placeholder, so it cannot be drawn.
		return shape{0, true}
	}
	return shape{w, lipgloss.Width("x"+c) == 1+w && lipgloss.Width(c+c) == 2*w}
}

func textWidth(s string) int {
	n := 0
	for _, r := range s {
		n += max(runeWidth(r), 1)
	}
	return n
}
