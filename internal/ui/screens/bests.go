// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package screens

import (
	"math"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui/theme"
)

// BestRow is one line of the personal bests page.
type BestRow struct {
	Mode                            string // "time" or "words"
	Limit                           int
	Punctuation, Numbers            bool
	WPM, Raw, Accuracy, Consistency float64
	At                              time.Time
}

type bests struct {
	rows                  []BestRow
	t                     theme.Theme
	width, height, scroll int
	measured              *table // nil until needed
}

// NewBests lists the personal bests. The rows are already in order.
func NewBests(rows []BestRow, t theme.Theme) Screen { return &bests{rows: rows, t: t} }

func (b *bests) Init() tea.Cmd          { return nil }
func (b *bests) SetTheme(t theme.Theme) { b.t, b.measured = t, nil }
func (b *bests) SetSize(width, height int) {
	b.width, b.height, b.measured = width, height, nil
	b.Update(nil) // the last line may have moved
}

func (b *bests) Update(msg tea.Msg) ([]ui.Action, tea.Cmd) {
	switch msg := msg.(type) {
	case ui.Action:
		return []ui.Action{msg}, nil
	case []BestRow: // a new best was saved while this page is open
		b.rows, b.measured = msg, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return []ui.Action{{Kind: ui.Quit}}, nil
		case "esc":
			return []ui.Action{{Kind: ui.Close}}, nil
		}
	}
	b.scroll = scrolled(msg, b.scroll, b.room(), len(b.table().lines))
	return nil, nil
}

// showTitle drops the title when the window is short.
func (b *bests) showTitle() bool { return b.height >= 10 }

// room is how many lines of the table fit between the column names and the hint.
func (b *bests) room() int {
	used := 3 // column names, the line under the table, hint
	if b.showTitle() {
		used += 2
	}
	return max(1, b.height-used)
}

// column is one column of the table, not styled yet.
type column struct {
	name  string
	style lipgloss.Style
	left  bool     // text starts at the left, numbers end at the right
	cells []string // one for every best
	need  int      // the widest cell
}

func (c column) width() int { return max(lipgloss.Width(c.name), c.need) }

// draw puts one cell of the column at the right place.
func (c column) draw(cell string, style lipgloss.Style) string {
	space := strings.Repeat(" ", max(0, c.width()-lipgloss.Width(cell)))
	if c.left {
		return style.Render(cell) + space
	}
	return space + style.Render(cell)
}

// layout is one way to draw the table. Later ones are narrower.
type layout struct {
	gap          int
	icons, short bool // icons for punctuation and numbers, short column names
	without      string
}

var layouts = []layout{
	{gap: 4},
	{gap: 2},
	{gap: 2, icons: true},
	{gap: 2, icons: true, without: "raw"},
	{gap: 2, icons: true, without: "raw consistency"},
	{gap: 2, icons: true, without: "raw consistency date"},
	{gap: 2, icons: true, without: "raw consistency date", short: true},
}

// table is the measured table. Each row is drawn once, when it comes into sight, so a long list stays quick.
type table struct {
	columns []column
	gap     int
	lines   []int    // which best is on each line, -1 for an empty line
	drawn   []string // lines that were in sight before, "" until then
}

func (t *table) width() int {
	w := t.gap * (len(t.columns) - 1)
	for _, c := range t.columns {
		w += c.width()
	}
	return w
}

func (t *table) names(style lipgloss.Style) string {
	var out []string
	for _, c := range t.columns {
		out = append(out, c.draw(c.name, style))
	}
	return strings.Join(out, strings.Repeat(" ", t.gap))
}

func (t *table) line(i int) string {
	best := t.lines[i]
	if best < 0 || t.drawn[i] != "" {
		return t.drawn[i]
	}
	var out []string
	for _, c := range t.columns {
		out = append(out, c.draw(c.cells[best], c.style))
	}
	t.drawn[i] = strings.Join(out, strings.Repeat(" ", t.gap))
	return t.drawn[i]
}

// table measures the bests once and picks the widest layout that fits.
func (b *bests) table() *table {
	if b.measured != nil {
		return b.measured
	}
	measure := func(name string, style lipgloss.Style, left bool, value func(BestRow) string) column {
		c := column{name: name, style: style, left: left}
		for _, r := range b.rows {
			cell := value(r)
			c.cells = append(c.cells, cell)
			c.need = max(c.need, lipgloss.Width(cell))
		}
		return c
	}
	long := measure("test", b.t.Text, true, func(r BestRow) string { return b.testName(r, false) })
	short := measure("test", b.t.Text, true, func(r BestRow) string { return b.testName(r, true) })
	others := []column{
		measure("wpm", b.t.Main, false, func(r BestRow) string { return shortNumber(r.WPM) }),
		measure("raw", b.t.Cool, false, func(r BestRow) string { return shortNumber(r.Raw) }),
		measure("accuracy", b.t.Good, false, func(r BestRow) string { return floor(r.Accuracy) + "%" }),
		measure("consistency", b.t.Special, false, func(r BestRow) string { return floor(r.Consistency) + "%" }),
		measure("date", b.t.Sub, true, date),
	}
	out := &table{}
	for i, r := range b.rows {
		if i > 0 && r.Mode != b.rows[i-1].Mode {
			out.lines = append(out.lines, -1) // between time and words
		}
		out.lines = append(out.lines, i)
	}
	out.drawn = make([]string, len(out.lines))
	for _, l := range layouts {
		out.gap, out.columns = l.gap, nil
		if l.icons {
			out.columns = append(out.columns, short)
		} else {
			out.columns = append(out.columns, long)
		}
		for _, c := range others {
			if strings.Contains(l.without, c.name) {
				continue
			}
			if l.short && c.name == "accuracy" {
				c.name = "acc"
			}
			out.columns = append(out.columns, c)
		}
		if out.width() <= b.width {
			break
		}
	}
	b.measured = out
	return out
}

// shortNumber keeps a number that makes no sense, from a file edited by hand, from pushing the
// other columns away.
func shortNumber(v float64) string {
	const most = 99999
	if math.Round(finite(v)) > most {
		return strconv.Itoa(most) + "+"
	}
	return whole(v)
}

func date(r BestRow) string {
	if r.At.IsZero() {
		return "-"
	}
	return r.At.Local().Format(time.DateOnly)
}

func (b *bests) testName(r BestRow, icons bool) string {
	punctuation, numbers := " punctuation", " numbers"
	if icons {
		punctuation, numbers = " "+b.t.Icons.Punctuation, " "+b.t.Icons.Numbers
	}
	name := r.Mode + " " + shortNumber(float64(r.Limit))
	if r.Punctuation {
		name += punctuation
	}
	if r.Numbers {
		name += numbers
	}
	return name
}

func (b *bests) Frame() ui.Frame {
	if b.width <= 0 || b.height <= 0 {
		return ui.Frame{}
	}
	var page block
	if b.showTitle() {
		page.addCentred(text(b.t.Main.Render("personal bests")), b.width)
		page.add("")
	}
	pairs := []string{"esc", "back"}
	if len(b.rows) == 0 {
		page.addCentred(text(b.t.Text.Render("no personal bests yet")), b.width)
		page.addCentred(text(b.t.Sub.Render("finish a test to set one")), b.width)
		page.add("")
	} else {
		table := b.table()
		total := len(table.lines)
		last := min(total, b.scroll+b.room())
		rows := text(table.names(b.t.Sub))
		for i := b.scroll; i < last; i++ {
			rows.add(table.line(i))
		}
		page.addCentred(rows, b.width)
		if total > b.room() {
			page.addCentred(text(rule(b.t, table.width(), last < total)), b.width)
			pairs = append(pairs, "↑↓", "scroll")
		} else {
			page.add("")
		}
	}
	page.addCentred(closeHint(b.t, b.width, pairs...), b.width)
	return page.frame(0, (b.height-len(page.lines))/2, b.width, b.height)
}
