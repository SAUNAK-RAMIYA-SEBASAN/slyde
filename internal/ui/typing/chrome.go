// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package typing

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/engine"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
)

// item is one piece of a row of text. An action makes it clickable.
type item struct {
	text   string
	st     style
	action ui.Action
}

func rowWidth(items []item) int {
	n := 0
	for _, it := range items {
		n += textWidth(it.text)
	}
	return n
}

// drawRow draws the items from x on and records what can be clicked.
func (m *Model) drawRow(s *scene, x, y int, items []item) {
	for i, it := range items {
		end := m.c.text(x, y, it.text, it.st)
		if i > 0 && it.action.Kind != ui.None && it.action == items[i-1].action {
			s.zones[len(s.zones)-1].W += end - x // an icon and its word are one link
		} else if it.action.Kind != ui.None {
			s.zones = append(s.zones, ui.Zone{X: x, Y: y, W: end - x, H: 1, Action: it.action})
		}
		x = end
	}
}

// drawCentred draws the first version that fits. The last one is used if none do.
func (m *Model) drawCentred(s *scene, y int, versions ...[]item) {
	for i, items := range versions {
		w := rowWidth(items)
		if w <= s.w-2 || i == len(versions)-1 {
			m.drawRow(s, max((s.w-w)/2, 0), y, items)
			return
		}
	}
}

func (m *Model) drawHeader(s *scene, y int) {
	const margin = 2
	icons := m.t.Icons
	link := func(icon string, st style, id string) []item {
		open := ui.Action{Kind: ui.Open, ID: id}
		if icon == "" {
			return []item{{id, stSub, open}}
		}
		return []item{{icon + " ", st, open}, {id, stSub, open}}
	}
	settings, help := link(icons.Settings, stCool, "settings"), link(icons.Help, stSpecial, "help")
	name := icons.Logo + " slyde"
	right := joinItems("   ", link(icons.Bests, stAccent, "bests"), settings, help)
	fits := func() bool { return textWidth(name)+rowWidth(right)+2*margin+2 <= s.w }
	if !fits() {
		right = joinItems("   ", settings, help)
	}
	if !fits() {
		name, right = "slyde", joinItems("  ", link("", stNone, "settings"), link("", stNone, "help"))
	}
	m.c.text(margin, y, name, stMain)
	m.drawRow(s, s.w-margin-rowWidth(right), y, right)
}

func (m *Model) drawBar(s *scene, y int) {
	if m.textName != "" {
		return // the test types do not apply to the user's own text
	}
	toggles, mode, limits := m.barToggles(), m.barModes(true), m.barLimits(true)
	m.drawCentred(s, y,
		joinItems("  |  ", joinItems("  ", toggles...), joinItems("  ", mode...), joinItems("  ", limits...)),
		joinItems(" | ", joinItems("  ", mode...), joinItems("  ", limits...)),
		joinItems(" | ", joinItems(" ", m.barModes(false)...), joinItems(" ", m.barLimits(false)[:4]...)),
	)
}

func picked(on bool) style {
	if on {
		return stMain
	}
	return stSub
}

func set(id, value string) ui.Action { return ui.Action{Kind: ui.Set, ID: id, Value: value} }

func (m *Model) barToggles() [][]item {
	toggle := func(icon, id string, on bool) []item {
		value := "on"
		if on {
			value = "off"
		}
		return []item{{icon + " " + id, picked(on), set(id, value)}}
	}
	return [][]item{
		toggle(m.t.Icons.Punctuation, "punctuation", m.o.Punctuation),
		toggle(m.t.Icons.Numbers, "numbers", m.o.Numbers),
	}
}

func (m *Model) barModes(icons bool) [][]item {
	mode := func(icon, id string) []item {
		text := id
		if icons {
			text = icon + " " + id
		}
		return []item{{text, picked(m.o.Mode == id), set("mode", id)}}
	}
	return [][]item{mode(m.t.Icons.Time, "time"), mode(m.t.Icons.Words, "words")}
}

// barLimits lists the presets of the chosen mode, then "custom".
func (m *Model) barLimits(icons bool) [][]item {
	id, value := m.o.Mode, m.o.Get(m.o.Mode)
	spec, _ := options.Find(id)
	var out [][]item
	custom := true
	for _, c := range spec.Choices {
		custom = custom && c.Value != value
		out = append(out, []item{{c.Title, picked(c.Value == value), set(id, c.Value)}})
	}
	text := "custom"
	if icons {
		text = m.t.Icons.Custom + " custom"
	}
	if custom {
		text += " " + value
	}
	return append(out, []item{{text, picked(custom), ui.Action{Kind: ui.Open, ID: "palette", Value: id}}})
}

func joinItems(gap string, groups ...[]item) []item {
	var out []item
	for i, g := range groups {
		if i > 0 {
			out = append(out, item{text: gap, st: stSub})
		}
		out = append(out, g...)
	}
	return out
}

func (m *Model) drawHints(s *scene, y int) {
	hint := func(key, does string) []item {
		return []item{{text: key, st: stAccent}, {text: " " + does, st: stSub}}
	}
	restart := hint(m.o.RestartKey, "restart")
	m.drawCentred(s, y,
		joinItems("     ", restart, hint("esc", "command palette")),
		joinItems("  ", restart, hint("esc", "palette")),
	)
}

// drawDots shows the terminal's colours, only to look at. The last row stays free for messages.
func (m *Model) drawDots(s *scene) {
	y := s.h - 2
	for _, c := range m.c.cells[(y-1)*s.w : (y+1)*s.w] {
		if c != blank {
			return
		}
	}
	var dots [][]item
	for i := range min(len(m.t.Dots), dotCount) {
		dots = append(dots, []item{{text: m.t.Icons.Dot, st: stDot + style(i)}})
	}
	m.drawCentred(s, y, joinItems(" ", dots...))
}

// drawStatus fills the row above the words: what the test is before it starts, the counter after.
func (m *Model) drawStatus(s *scene, y int) {
	switch {
	case s.dimmed:
		m.drawCentred(s, y, []item{{text: "press any key to focus", st: stMain}})
	case s.started:
		m.drawCounter(s, y)
	default:
		m.drawTestInfo(s, y)
	}
}

func (m *Model) drawTestInfo(s *scene, y int) {
	icons := m.t.Icons
	what, icon := "english", icons.Language
	if m.textName != "" {
		what, icon = m.textName, icons.Custom
	}
	full := []string{icon + " " + what}
	var short []string // without icons, for when the full line does not fit
	if m.o.StopOnError != "off" {
		text := "stop on " + m.o.StopOnError
		full, short = append(full, icons.Stop+" "+text), append(short, text)
	}
	if m.o.Blind {
		full, short = append(full, "blind"), append(short, "blind")
	}
	const gap = "  "
	details := ""
	for _, d := range short {
		details += gap + d
	}
	m.drawCentred(s, y,
		[]item{{text: strings.Join(full, "   "), st: stSub}},
		[]item{{text: cut(what, s.w-2-textWidth(details)) + details, st: stSub}},
	)
}

// cut shortens s to at most width cells.
func cut(s string, width int) string {
	if textWidth(s) <= width {
		return s
	}
	n := 0
	for i, r := range s {
		n += max(runeWidth(r), 1)
		if n > width-1 {
			return s[:i] + "…"
		}
	}
	return s
}

// drawCounter gives every number a fixed width, so nothing beside it moves when it changes.
func (m *Model) drawCounter(s *scene, y int) {
	const gap = 3
	live := s.e.Live(s.now)
	extra := m.liveNumbers(live)
	extraW := rowWidth(extra)

	left, whole := live.Remaining.Seconds(), (live.Elapsed + live.Remaining).Seconds()
	// Rounded up, so it shows 1 until the time is really over.
	number := strconv.Itoa(int((live.Remaining + time.Second - 1) / time.Second))
	longest := strconv.Itoa(int(math.Ceil(whole)))
	if !s.timed {
		left, whole = float64(live.Total-live.Done), float64(live.Total)
		number = fmt.Sprintf("%d/%d", live.Done, live.Total)
		longest = fmt.Sprintf("%d/%d", live.Total, live.Total)
	}

	width := 0
	switch m.o.Counter {
	case "number":
		width = len(longest)
	case "bar":
		width = s.textW
		if extraW > 0 {
			width -= extraW + gap
		}
	}
	x, all := s.wordsX, width
	if extraW > 0 {
		if width > 0 {
			all += gap
		}
		all += extraW
	}
	if m.o.Counter == "bar" {
		x = (s.w - all) / 2
	} else if m.o.LineMode != "wrap" {
		x = s.middle // above the caret
	}
	x = max(min(x, s.w-sideMargin-all), 0)

	switch m.o.Counter {
	case "number":
		m.c.text(x, y, number, stMain)
	case "bar":
		full := 0
		if whole > 0 {
			full = min(max(int(math.Ceil(left/whole*float64(width))), 0), width)
		}
		m.c.text(x, y, strings.Repeat("━", full), stMain)
		m.c.text(x+full, y, strings.Repeat("─", width-full), stSub)
	}
	m.drawRow(s, x+all-extraW, y, extra)
}

// liveNumbers is the speed and accuracy, always the same length for the same options.
func (m *Model) liveNumbers(live engine.Live) []item {
	if m.o.Blind {
		return nil // both drop on a mistake, which would give it away
	}
	var parts [][]item
	if m.o.LiveWPM {
		speed := strings.Repeat(" ", len("999 wpm"))
		if live.Elapsed >= time.Second { // before that it jumps wildly
			speed = fmt.Sprintf("%3.0f wpm", min(live.WPM, 999))
		}
		parts = append(parts, []item{{text: speed, st: stMain}})
	}
	if m.o.LiveAcc {
		parts = append(parts, []item{{text: fmt.Sprintf("%3.0f%%", math.Floor(live.Accuracy)), st: stGood}})
	}
	return joinItems("   ", parts...)
}
