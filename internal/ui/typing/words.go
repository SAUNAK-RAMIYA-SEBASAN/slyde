package typing

import (
	"slices"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/engine"
)

// edge is how many cells dim at each end of the single moving line.
const edge = 6

// glyph is one letter of a word, ready to draw.
type glyph struct {
	r     rune
	w     int // cells; always the width of the letter that belongs here
	st    style
	below rune // the wrong letter typed here, or 0
}

// pos is a place in the text: letter off of word w.
type pos struct{ w, off int }

func (p pos) after(q pos) bool {
	return p.w > q.w || p.w == q.w && p.off > q.off
}

// flow remembers where each line starts, up to the line being typed.
// Starts are only added at the end, so a typed line never wraps again.
type flow struct {
	engine    *engine.Engine
	width     int
	hideExtra bool
	starts    []pos
	total     int // lines in the whole test when the layout was made; 0 if not needed
}

// extrasHidden is also true in blind mode, because an extra letter gives the mistake away.
func (m *Model) extrasHidden() bool { return m.o.HideExtra || m.o.Blind }

// glyphs returns the letters of word i. The result is reused by the next call.
func (m *Model) glyphs(s *scene, i int) []glyph {
	word := s.e.Word(i)
	base := m.wordStyles(s, i)
	out := m.buf[:0]
	for p, target := range word.Target {
		g := glyph{r: target, w: max(runeWidth(target), 1), st: base.untyped}
		switch {
		case p < len(word.Typed) && (m.o.Blind || word.Typed[p] == target):
			g.st = base.right
		case p < len(word.Typed):
			g.st = stError
			switch m.o.TypoDisplay {
			case "replace":
				g.r = word.Typed[p]
			case "below":
				g.below = word.Typed[p]
			}
		case word.Committed && m.o.Blind:
			g.st = base.right
		}
		out = append(out, g)
	}
	if len(word.Typed) > len(word.Target) && !m.extrasHidden() {
		for _, r := range word.Typed[len(word.Target):] {
			out = append(out, glyph{r: r, w: max(runeWidth(r), 1), st: stExtra})
		}
	}
	if word.Blocked && !m.o.Blind {
		markBlocked(out, len(word.Typed), base.highlighted)
	}
	if word.Committed {
		m.applyTypedEffect(out)
	}
	m.buf = out
	return out
}

type wordStyles struct {
	right, untyped style
	highlighted    bool
}

func (m *Model) wordStyles(s *scene, i int) wordStyles {
	b := wordStyles{right: stText, untyped: stSub}
	if m.o.FlipColours {
		b.right, b.untyped = stSub, stText
	}
	if m.o.Colourful {
		b.right = stMain
	}
	ahead := -1 // how many words after the current one are highlighted
	switch m.o.Highlight {
	case "off":
		b.right = b.untyped
	case "word":
		ahead = 0
	case "next_word":
		ahead = 1
	case "next_two":
		ahead = 2
	case "next_three":
		ahead = 3
	}
	if i >= s.cur && i <= s.cur+ahead {
		b = wordStyles{right: stMain, untyped: stMain, highlighted: true}
	}
	return b
}

// markBlocked shows that stop on error refused a key.
func markBlocked(gs []glyph, next int, whole bool) {
	if whole {
		for i := range gs {
			gs[i].st = stError
		}
	} else if len(gs) > 0 {
		// A full word has no next letter, so its last one is marked.
		gs[min(next, len(gs)-1)].st = stError
	}
}

func (m *Model) applyTypedEffect(gs []glyph) {
	for i := range gs {
		switch m.o.TypedEffect {
		case "hide":
			gs[i].r, gs[i].st, gs[i].below = ' ', stNone, 0
		case "fade":
			gs[i].st |= stDim
		case "dots":
			gs[i].r, gs[i].below = placeholder, 0
		}
	}
}

// caretPos is where the next letter goes.
func (m *Model) caretPos(s *scene) pos {
	if s.count == 0 {
		return pos{}
	}
	return pos{s.cur, min(len(s.e.Word(s.cur).Typed), len(m.glyphs(s, s.cur)))}
}

// lineEnd returns where the line after the one starting at p starts.
func (m *Model) lineEnd(s *scene, p pos) pos {
	x := 0
	for i := p.w; i < s.count; i++ {
		gs := m.glyphs(s, i)
		off := 0
		if i == p.w {
			off = min(p.off, len(gs))
		}
		need := cellsOf(gs[off:])
		if x > 0 {
			need++ // the space before it
		}
		if x+need <= s.textW {
			x += need
			continue
		}
		if x > 0 {
			return pos{i, 0}
		}
		// The word alone is wider than a line, so this is the one time a word is split.
		for off < len(gs) && x+gs[off].w <= s.textW {
			x += gs[off].w
			off++
		}
		return pos{i, off}
	}
	return pos{s.count, 0}
}

func cellsOf(gs []glyph) int {
	n := 0
	for _, g := range gs {
		n += g.w
	}
	return n
}

// updateFlow brings the line starts up to date. The last one is the line being typed.
func (m *Model) updateFlow(s *scene) {
	f := &m.flow
	if f.engine != s.e || f.width != s.textW || f.hideExtra != m.extrasHidden() || len(f.starts) == 0 {
		*f = flow{engine: s.e, width: s.textW, hideExtra: m.extrasHidden(), starts: append(f.starts[:0], pos{})}
	}
	for len(f.starts) > 1 && m.outdated(s, f.starts[len(f.starts)-1]) {
		f.starts = f.starts[:len(f.starts)-1]
	}
	for {
		next := m.lineEnd(s, f.starts[len(f.starts)-1])
		if next.w >= s.count || next.after(s.caret) {
			break
		}
		f.starts = append(f.starts, next)
	}
	if f.total == 0 && m.showsAll(s) {
		f.total = len(f.starts)
		p := f.starts[len(f.starts)-1]
		for p = m.lineEnd(s, p); p.w < s.count; p = m.lineEnd(s, p) {
			f.total++
		}
	}
}

// outdated reports whether deleting has made a line start useless: the caret is on an earlier
// line again, or the part of a split word that was on this line is gone.
func (m *Model) outdated(s *scene, p pos) bool {
	return p.after(s.caret) || p.off > 0 && p.off >= len(m.glyphs(s, p.w))
}

// linesNow counts the lines of the whole test, but not past limit.
func (m *Model) linesNow(s *scene, limit int) int {
	n := len(m.flow.starts)
	p := m.lineEnd(s, m.flow.starts[n-1])
	for ; n < limit && p.w < s.count; p = m.lineEnd(s, p) {
		n++
	}
	return min(n, limit)
}

// showsAll is true when every line should be on screen, if there is room.
func (m *Model) showsAll(s *scene) bool { return m.o.Lines == 0 && !s.timed }

// linesWanted returns the least and the most lines of words to make room for.
func (m *Model) linesWanted(s *scene) (least, most int) {
	switch {
	case m.o.LineMode != "wrap":
		return 1, 1
	case m.showsAll(s):
		return min(m.flow.total, 3), max(m.flow.total, 1)
	case m.o.Lines == 0:
		return 3, 3
	}
	return m.o.Lines, m.o.Lines
}

// visibleLines returns the starts of the lines on screen, one more to end the last line,
// and the row of the line being typed.
func (m *Model) visibleLines(s *scene, rows int) (starts []pos, row int) {
	known := m.flow.starts
	current := len(known) - 1
	top := max(current-1, 0)
	if rows == 1 {
		top = current
	}
	lines := append(m.lines[:0], known[top:]...)
	for len(lines) <= rows && lines[len(lines)-1].w < s.count {
		lines = append(lines, m.lineEnd(s, lines[len(lines)-1]))
	}
	// When showing all lines, fill the space at the end of the test with earlier ones.
	if m.showsAll(s) {
		for top > 0 && len(lines) <= rows {
			top--
			lines = slices.Insert(lines, 0, known[top])
		}
	}
	m.lines = lines
	return lines, current - top
}

// drawWrapped draws the lines of words and returns the caret's cell.
func (m *Model) drawWrapped(s *scene, y, rows int) (cx, cy int) {
	lines, row := m.visibleLines(s, rows)
	for i := 0; i+1 < len(lines); i++ {
		m.drawLine(s, lines[i], lines[i+1], y+i*s.rowsPer)
	}
	cx = s.left
	for i := lines[row].w; i <= s.caret.w; i++ {
		gs := m.glyphs(s, i)
		from, to := 0, len(gs)
		if i == lines[row].w {
			from = min(lines[row].off, len(gs))
		}
		if i == s.caret.w {
			to = max(min(s.caret.off, len(gs)), from)
		}
		cx += cellsOf(gs[from:to])
		if i < s.caret.w {
			cx++
		}
	}
	return cx, y + row*s.rowsPer
}

func (m *Model) drawLine(s *scene, from, to pos, y int) {
	x := s.left
	for i := from.w; i < s.count && (i < to.w || i == to.w && to.off > 0); i++ {
		gs := m.glyphs(s, i)
		if i == to.w {
			gs = gs[:min(to.off, len(gs))]
		}
		if i == from.w {
			gs = gs[min(from.off, len(gs)):]
		}
		for _, g := range gs {
			m.drawGlyph(s, x, y, g)
			x += g.w
		}
		x++
	}
}

func (m *Model) drawGlyph(s *scene, x, y int, g glyph) {
	if s.dimmed {
		g.st |= stDim
	}
	m.c.put(x, y, g.r, g.w, g.st)
	if g.below != 0 && s.rowsPer > 1 {
		m.c.put(x, y+1, g.below, g.w, g.st)
	}
}

// drawTape draws the single moving line and returns the caret's cell.
func (m *Model) drawTape(s *scene, y int) (cx, cy int) {
	if s.count == 0 {
		return s.middle, y
	}
	before := cellsOf(m.glyphs(s, s.caret.w)[:s.caret.off])
	start := s.middle // where the current word begins
	if m.o.LineMode == "tape_letter" {
		start -= before
	} else if last := s.left + s.textW - 1 - edge; start+before > last {
		start = last - before // a very long word must not carry the caret off the line
	}
	x := start
	for i := s.caret.w; i < s.count && x < s.left+s.textW; i++ {
		x = m.drawTapeWord(s, x, y, m.glyphs(s, i)) + 1
	}
	x = start
	for i := s.caret.w - 1; i >= 0 && x > s.left; i-- {
		gs := m.glyphs(s, i)
		x -= cellsOf(gs) + 1
		m.drawTapeWord(s, x, y, gs)
	}
	return start + before, y
}

// drawTapeWord skips letters outside the line and dims the ones near its ends.
func (m *Model) drawTapeWord(s *scene, x, y int, gs []glyph) int {
	right := s.left + s.textW
	for _, g := range gs {
		if x >= s.left && x+g.w <= right {
			if x < s.left+edge || x+g.w > right-edge {
				g.st |= stDim
			}
			m.drawGlyph(s, x, y, g)
		}
		x += g.w
	}
	return x
}
