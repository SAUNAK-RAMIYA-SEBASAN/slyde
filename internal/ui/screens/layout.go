// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

// Package screens draws everything that is not the typing screen:
// results, personal bests, command palette, settings and help.
package screens

import (
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui/theme"
)

// Screen is one page of the app.
//
// Clicks: the app looks the click up in Frame().Zones and passes the zone's ui.Action to Update
// as a message. Update returns what the app should do. Zones with the kind ui.None are for the
// screen itself, such as moving to another settings page.
type Screen interface {
	Init() tea.Cmd
	Update(msg tea.Msg) ([]ui.Action, tea.Cmd)
	SetTheme(t theme.Theme)
	SetSize(width, height int)
	Frame() ui.Frame
}

// block is a group of lines with clickable areas measured from its top left corner.
type block struct {
	lines []string
	zones []ui.Zone
}

func (b *block) add(lines ...string) { b.lines = append(b.lines, lines...) }

// addBlock puts another block underneath, moved right by x.
func (b *block) addBlock(o block, x int) {
	x = max(0, x) // the window may be narrower than the block
	y := len(b.lines)
	for _, l := range o.lines {
		b.lines = append(b.lines, strings.Repeat(" ", x)+l)
	}
	for _, z := range o.zones {
		z.X += x
		z.Y += y
		b.zones = append(b.zones, z)
	}
}

// addCentred puts another block underneath, in the middle of a window this wide. When every part
// of a page is added like this, the page as a whole is centred too.
func (b *block) addCentred(o block, width int) { b.addBlock(o, (width-o.width())/2) }

// text is a block without clickable areas.
func text(lines ...string) block { return block{lines: lines} }

func (b block) width() int {
	w := 0
	for _, l := range b.lines {
		w = max(w, lipgloss.Width(l))
	}
	return w
}

// frame draws the block at x, y on an empty picture of exactly width by height cells.
func (b block) frame(x, y, width, height int) ui.Frame {
	if width <= 0 || height <= 0 {
		return ui.Frame{}
	}
	x, y = max(0, x), max(0, y)
	out := make([]string, height)
	for i := range out {
		line := ""
		if i >= y && i-y < len(b.lines) {
			line = strings.Repeat(" ", x) + b.lines[i-y]
		}
		out[i] = fit(line, width)
	}
	f := ui.Frame{Content: strings.Join(out, "\n")}
	for _, z := range b.zones {
		z.X += x
		z.Y += y
		// Cut off whatever is outside the window.
		z.W = min(z.W, width-z.X)
		z.H = min(z.H, height-z.Y)
		if z.W > 0 && z.H > 0 {
			f.Zones = append(f.Zones, z)
		}
	}
	return f
}

// fit makes a line exactly width cells wide.
func fit(s string, width int) string {
	if width <= 0 {
		return ""
	}
	w := lipgloss.Width(s)
	if w > width {
		s = ansi.Truncate(s, width, "…")
		w = lipgloss.Width(s)
	}
	return s + strings.Repeat(" ", max(0, width-w))
}

func centred(s string, width int) string {
	return strings.Repeat(" ", max(0, (width-lipgloss.Width(s))/2)) + s
}

// rule is the line under text that can scroll. It is always as wide as the whole text, so the page
// stays where it is while scrolling.
func rule(t theme.Theme, width int, more bool) string {
	line := strings.Repeat("─", width)
	if label := " more below "; more && width >= len(label) {
		side := (width - len(label)) / 2
		line = strings.Repeat("─", side) + label + strings.Repeat("─", width-len(label)-side)
	}
	return t.Sub.Render(line)
}

// scrolled returns the new first line after a key or the mouse wheel, for text of total lines
// of which room are visible.
func scrolled(msg tea.Msg, first, room, total int) int {
	switch msg := msg.(type) {
	case tea.MouseWheelMsg:
		switch msg.Button {
		case tea.MouseWheelUp:
			first -= 3
		case tea.MouseWheelDown:
			first += 3
		}
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up", "k", "ctrl+p":
			first--
		case "down", "j", "ctrl+n":
			first++
		case "pgup":
			first -= room
		case "pgdown", "space":
			first += room
		case "home":
			first = 0
		case "end":
			first = total
		}
	}
	return max(0, min(first, total-room))
}

// wrapped splits text into at most n lines and pads the result to exactly n.
func wrapped(s string, width, n int) []string {
	lines := strings.Split(ansi.Wrap(s, max(1, width), ""), "\n")
	if len(lines) > n {
		lines = lines[:n]
	}
	for len(lines) < n {
		lines = append(lines, "")
	}
	return lines
}

// dot is the coloured dot and a space before a value of the main colour option, or "" for others.
func dot(t theme.Theme, optionID, value string) string {
	if d := t.DotFor(value); d != "" && optionID == "colour" {
		return d + " "
	}
	return ""
}

// Clean makes text from outside, such as pasted text or a path, safe to show on one line.
func Clean(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t' || r == '\r':
			return ' '
		case unicode.Is(unicode.Cc, r) || unicode.Is(unicode.Cf, r):
			return -1
		}
		return r
	}, ansi.Strip(s))
}

// closeHint is a row of hints that starts with the key to leave, which can also be clicked.
func closeHint(t theme.Theme, width int, pairs ...string) block {
	b := text(hints(t, width, pairs...))
	b.zones = []ui.Zone{{W: lipgloss.Width(pairs[0] + " " + pairs[1]), H: 1, Action: ui.Action{Kind: ui.Close}}}
	return b
}

// lastHints is hints, but drops the first pairs when there is no room, because the way out comes last.
func lastHints(t theme.Theme, width int, pairs ...string) string {
	for len(pairs) > 2 && lipgloss.Width(hints(t, 1000, pairs...)) > width {
		pairs = pairs[2:]
	}
	return hints(t, width, pairs...)
}

// hints joins pairs of key and meaning, such as "esc", "close".
func hints(t theme.Theme, width int, pairs ...string) string {
	var parts []string
	used := 0
	for i := 0; i+1 < len(pairs); i += 2 {
		w := lipgloss.Width(pairs[i]) + 1 + lipgloss.Width(pairs[i+1])
		if used > 0 {
			w += 3
		}
		if used+w > width {
			break
		}
		used += w
		parts = append(parts, t.Accent.Render(pairs[i])+" "+t.Sub.Render(pairs[i+1]))
	}
	return strings.Join(parts, "   ")
}
