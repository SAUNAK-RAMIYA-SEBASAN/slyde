// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

// Package typing draws the typing screen: the words, the caret and everything around them.
package typing

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/engine"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui/theme"
)

const (
	minWidth, minHeight = 30, 6
	sideMargin          = 2 // also leaves a cell for the caret after a full line
)

// Model is the typing screen. The test itself lives in the engine.
type Model struct {
	o             options.Options
	t             theme.Theme
	pens          pens
	width, height int
	focused       bool
	textName      string

	lit      map[rune]litKey
	releases bool // this terminal reports key releases

	// Kept between frames only to save work.
	flow  flow
	c     canvas
	buf   []glyph
	lines []pos
}

// scene is what one frame needs to know.
type scene struct {
	e       *engine.Engine
	now     time.Time
	w, h    int
	state   engine.State
	started bool
	timed   bool
	count   int // words loaded
	cur     int
	caret   pos

	textW, left int   // the widest the words can be, centred
	middle      int   // where the single moving line keeps the caret
	lines       []pos // the wrapped lines on screen, and the end of the last one
	row         int   // which of them is being typed
	wordsX      int   // where they start
	rowsPer     int   // screen rows per line of words
	dimmed      bool
	zones       []ui.Zone
}

func New(o options.Options, t theme.Theme) *Model {
	m := &Model{focused: true, lit: map[rune]litKey{}}
	m.SetOptions(o)
	m.SetTheme(t)
	return m
}

// SetOptions changes how the screen looks from the next frame on.
func (m *Model) SetOptions(o options.Options) {
	m.o, _ = o.Normalized()
	m.flow.placed = false
}

func (m *Model) SetTheme(t theme.Theme) { m.t, m.pens = t, newPens(t) }

// SetSize keeps the words in their column when only the height changes.
func (m *Model) SetSize(width, height int) {
	width, height = max(width, 0), max(height, 0)
	if width != m.width {
		m.flow.placed = false
	}
	m.width, m.height = width, height
}

// SetFocused also puts out every key, because releases do not arrive without focus.
func (m *Model) SetFocused(focused bool) {
	m.focused = focused
	if !focused {
		clear(m.lit)
	}
}

// SetTextName names the user's own text. Use "" for a normal test.
func (m *Model) SetTextName(name string) { m.textName = name }

// Reset forgets the last test. Call it whenever a new one starts.
func (m *Model) Reset() {
	m.flow = flow{}
	clear(m.lit)
}

// Frame draws the whole screen.
func (m *Model) Frame(e *engine.Engine, now time.Time) ui.Frame {
	m.c.reset(m.width, m.height)
	if m.width < minWidth || m.height < minHeight {
		m.drawTooSmall()
		return ui.Frame{Content: m.c.String(&m.pens)}
	}
	s := m.newScene(e, now)
	if m.o.LineMode == "wrap" && s.count > 0 {
		m.updateFlow(s)
	}
	p := m.plan(s)
	if m.o.LineMode == "wrap" && s.count > 0 {
		s.lines, s.row = m.visibleLines(s, p.lines)
		m.placeLines(s)
	}
	hidden := func(option string) bool { return option == "hide" && s.started }
	if p.header >= 0 && !s.started {
		m.drawHeader(s, p.header)
	}
	if p.bar >= 0 && !hidden(m.o.Bar) {
		m.drawBar(s, p.bar)
	}
	m.drawStatus(s, p.status)
	x, y := s.wordsX, p.words
	if m.o.LineMode != "wrap" {
		x, y = m.drawTape(s, p.words)
	} else if s.count > 0 {
		x, y = m.drawWrapped(s, p.words)
	}
	if p.keymap >= 0 {
		m.drawKeymap(s, p.keymap)
	}
	if p.hints >= 0 && !hidden(m.o.Hints) {
		m.drawHints(s, p.hints)
	}
	if !s.started && !p.dropped {
		m.drawDots(s) // last, because they only take rows that are still empty
	}
	return ui.Frame{Content: m.c.String(&m.pens), Cursor: m.cursor(s, x, y), Zones: s.zones}
}

func (m *Model) newScene(e *engine.Engine, now time.Time) *scene {
	s := &scene{e: e, now: now, w: m.width, h: m.height, rowsPer: 1}
	if e != nil {
		s.state, s.count, s.cur = e.State(), e.Len(), e.Current()
		s.timed = e.Live(now).Total == 0
	}
	s.started = s.state != engine.Idle
	s.cur = max(min(s.cur, s.count-1), 0)
	s.dimmed = !m.focused && m.o.FocusWarning
	s.textW = min(m.o.MaxWidth, s.w-2*sideMargin)
	s.left = (s.w - s.textW) / 2
	s.wordsX = s.left
	s.middle = s.w / 2
	if m.o.TypoDisplay == "below" {
		s.rowsPer = 2
	}
	s.caret = m.caretPos(s)
	return s
}

func (m *Model) cursor(s *scene, x, y int) *tea.Cursor {
	if m.o.Caret == "off" || !m.focused || s.count == 0 || s.state == engine.Finished {
		return nil
	}
	c := tea.NewCursor(x, y)
	c.Blink = m.o.CaretBlink
	switch m.o.Caret {
	case "block":
		c.Shape = tea.CursorBlock
	case "underline":
		c.Shape = tea.CursorUnderline
	default:
		c.Shape = tea.CursorBar
	}
	return c
}

func (m *Model) drawTooSmall() {
	const message = "make the window bigger"
	lines := []string{message}
	if m.width < len(message) {
		lines = strings.Fields(message)
	}
	y := max((m.height-len(lines))/2, 0)
	for i, l := range lines {
		m.c.text(max((m.width-len(l))/2, 0), y+i, l, stText)
	}
}

// plan holds the row of each part, or -1 for a part that is not shown.
type plan struct {
	header, bar, status, words, keymap, hints int
	lines                                     int  // lines of words
	dropped                                   bool // a part had no room
}

// plan depends on the window and the options, never on whether the test has started.
// That is what keeps everything in place when typing begins.
func (m *Model) plan(s *scene) plan {
	header, bar, keymap, hints := true, m.o.Bar != "off", m.o.Keymap != "off", m.o.Hints != "off"
	least, most := m.linesWanted(s)
	dropped := false

	// around counts every row but the words, with gap rows between the parts.
	around := func(gap int) int {
		n := 1 // status
		if header {
			n += 2
		}
		if bar {
			n += 1 + gap
		}
		if keymap {
			n += gap + keymapHeight
		}
		if hints {
			n += 2
		}
		return n
	}
	for _, part := range []*bool{&hints, &keymap, &bar, &header} {
		if around(1)+least*s.rowsPer > s.h {
			dropped = dropped || *part // not if an option turned it off
			*part = false
		}
	}
	lines := max(min(most, (s.h-around(1))/s.rowsPer), 1)
	gap := 1
	if around(2)+lines*s.rowsPer <= s.h {
		gap = 2
	}

	p := plan{header: -1, bar: -1, keymap: -1, hints: -1, lines: lines, dropped: dropped}
	height := around(gap) + lines*s.rowsPer
	y := (s.h - height) / 2
	if header {
		height -= 2
		y = max((s.h-height)/2, 2)
		p.header = 0
		if y > 2 {
			p.header = 1
		}
	}
	if bar {
		p.bar = y
		y += 1 + gap
	}
	p.status, p.words = y, y+1
	y += 1 + lines*s.rowsPer
	if keymap {
		p.keymap = y + gap
		y += gap + keymapHeight
	}
	if hints {
		p.hints = y + 1
		y += 2
	}
	m.grow(s, &p, (s.h-y)/s.rowsPer)
	return p
}

// grow makes room for lines that extra letters added since the layout was made. The words
// stay where they are, and what is below them moves down.
func (m *Model) grow(s *scene, p *plan, room int) {
	if s.count == 0 || m.o.LineMode != "wrap" || !m.showsAll(s) {
		return
	}
	more := m.linesNow(s, p.lines+room) - p.lines
	if more <= 0 {
		return
	}
	p.lines += more
	if p.keymap >= 0 {
		p.keymap += more * s.rowsPer
	}
	if p.hints >= 0 {
		p.hints += more * s.rowsPer
	}
}
