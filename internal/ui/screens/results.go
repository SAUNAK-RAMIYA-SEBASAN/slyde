// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package screens

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/engine"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui/theme"
)

// ResultData is everything the results page shows.
type ResultData struct {
	Result   engine.Result
	Options  options.Options
	TextName string  // set for the user's own text
	BestWPM  float64 // 0 when there is none
	IsBest   bool
}

// BestChecked is a message for the results page: the saved bests give a different answer than
// the page was made with, because another copy of slyde saved one first.
type BestChecked struct {
	IsBest  bool
	BestWPM float64 // the best before this test, 0 when there is none
}

type button struct {
	icon, label string
	action      ui.Action
}

type results struct {
	d             ResultData
	t             theme.Theme
	width, height int
	selected      int
	chart         []string // the drawn graph, nil until needed
}

// NewResults shows how a finished test went.
func NewResults(d ResultData, t theme.Theme) Screen {
	return &results{d: d, t: t}
}

func (r *results) Init() tea.Cmd             { return nil }
func (r *results) SetTheme(t theme.Theme)    { r.t, r.chart = t, nil }
func (r *results) SetSize(width, height int) { r.width, r.height, r.chart = width, height, nil }

// drawn returns the graph, drawing it only when the size or theme has changed.
func (r *results) drawn(width, height int) []string {
	if r.chart == nil {
		r.chart = graph(r.d.Result.Samples, r.t, width, height)
	}
	return r.chart
}

func (r *results) buttons() []button {
	repeat := button{r.t.Icons.Repeat, "repeat", ui.Action{Kind: ui.Repeat}}
	settings := button{r.t.Icons.Settings, "settings", ui.Action{Kind: ui.Open, ID: "settings"}}
	if r.ownText() {
		// The next test would be the same text, so one button is enough.
		return []button{repeat, settings}
	}
	return []button{{r.t.Icons.Next, "next test", ui.Action{Kind: ui.Restart}}, repeat, settings}
}

// Update reads keys. No letter does anything here, because people are often still typing
// when the test ends.
func (r *results) Update(msg tea.Msg) ([]ui.Action, tea.Cmd) {
	switch msg := msg.(type) {
	case ui.Action:
		return []ui.Action{msg}, nil
	case options.Options:
		// Only the key may change. The rest describes the finished test.
		r.d.Options.RestartKey = msg.RestartKey
	case BestChecked:
		r.d.IsBest, r.d.BestWPM = msg.IsBest, msg.BestWPM
	case tea.KeyPressMsg:
		buttons := r.buttons()
		switch key := msg.String(); key {
		case "ctrl+c":
			return []ui.Action{{Kind: ui.Quit}}, nil
		case "esc":
			return []ui.Action{{Kind: ui.Open, ID: "palette"}}, nil
		case "left":
			r.selected = (r.selected + len(buttons) - 1) % len(buttons)
		case "right":
			r.selected = (r.selected + 1) % len(buttons)
		case "enter":
			return []ui.Action{buttons[r.selected].action}, nil
		case r.d.Options.RestartKey:
			return []ui.Action{{Kind: ui.Restart}}, nil
		}
	}
	return nil, nil
}

func (r *results) Frame() ui.Frame {
	if r.width <= 0 || r.height <= 0 {
		return ui.Frame{}
	}
	var b block
	if r.width >= 80 && r.height >= 24 {
		b = r.large()
	} else {
		b = r.small()
	}
	return b.frame(0, (r.height-len(b.lines))/2, r.width, r.height)
}

// large puts big numbers beside the graph, with the details spread out under both.
func (r *results) large() block {
	const left = 18
	width := min(r.width-8, 110)
	height := min(r.height-13, 16)

	numbers := []string{r.t.Sub.Render("wpm")}
	numbers = append(numbers, bigNumber(whole(r.d.Result.WPM), "", r.t.Main)...)
	numbers = append(numbers, "", r.t.Sub.Render("acc"))
	numbers = append(numbers, bigNumber(floor(r.d.Result.Accuracy), "%", r.t.Good)...)
	chart := r.drawn(width-left, height)

	var top, b block
	for i := range height {
		line := ""
		if i < len(numbers) {
			line = numbers[i]
		}
		line = fit(line, left)
		if i < len(chart) {
			line += chart[i]
		}
		top.add(fit(line, width))
	}
	top.add("")
	top.add(r.details(width)...)
	b.addCentred(top, r.width)
	b.add("")
	b.addCentred(text(r.verdict(width)), r.width)
	b.add("")
	b.addCentred(r.buttonRow(5, true), r.width)
	b.add("")
	b.addCentred(text(r.hints(width)), r.width)
	return b
}

// details is a table: a row of labels with the values underneath. The columns are spread evenly,
// from the left edge to the right edge.
func (r *results) details(width int) []string {
	res, t := r.d.Result, r.t
	column := func(label, value string, style lipgloss.Style) []string {
		return []string{t.Sub.Render(label), style.Render(value)}
	}
	kind := []string{t.Sub.Render("test type")}
	for _, line := range r.testType() {
		kind = append(kind, t.Text.Render(line))
	}
	columns := [][]string{
		kind,
		column("raw", whole(res.Raw), t.Cool),
		{t.Sub.Render("characters"), r.characters()},
		column("consistency", floor(res.Consistency)+"%", t.Special),
		column("time", duration(res.Duration), t.Accent),
	}
	const smallestGap = 2
	gaps := len(columns) - 1
	widths := make([]int, len(columns))
	free := width
	for i, c := range columns {
		widths[i] = text(c...).width()
		free -= widths[i]
	}
	// Only a file name can be too long. It gives way, the numbers never do.
	if short := gaps*smallestGap - free; short > 0 {
		cut := min(short, widths[0]-len("test type"))
		widths[0] -= cut
		free += cut
	}
	free = max(free, gaps*smallestGap)

	// The table always takes four rows, so the page does not depend on the test.
	out := make([]string, 4)
	for i := range out {
		for c, column := range columns {
			cell := ""
			if i < len(column) {
				cell = column[i]
			}
			out[i] += fit(cell, widths[c])
			if c < gaps {
				// Counting from the start each time shares out the cells that are left over.
				out[i] += strings.Repeat(" ", free*(c+1)/gaps-free*c/gaps)
			}
		}
		out[i] = fit(out[i], width)
	}
	return out
}

// small stacks everything as plain text, for windows under 80 by 24.
func (r *results) small() block {
	res, width := r.d.Result, r.width
	pair := func(label, value string, style lipgloss.Style) string {
		return r.t.Sub.Render(label+" ") + style.Render(value)
	}
	center := func(line string) string { return fit(centred(line, width), width) }
	join := func(parts ...string) string {
		return fitting(width, strings.Join(parts, "   "), strings.Join(parts, "  "))
	}
	top := center(join(pair("wpm", whole(res.WPM), r.t.Main), pair("acc", floor(res.Accuracy)+"%", r.t.Good)))
	middle := []string{center(join(pair("raw", whole(res.Raw), r.t.Cool), pair("consistency", floor(res.Consistency)+"%", r.t.Special)))}
	chars, took := r.t.Sub.Render("chars ")+r.characters(), duration(res.Duration)
	counts := fitting(width, join(chars, pair("time", took, r.t.Accent)), r.characters()+"  "+r.t.Accent.Render(took))
	if lipgloss.Width(counts) <= width {
		middle = append(middle, center(counts))
	} else {
		middle = append(middle, center(r.characters()), center(pair("time", took, r.t.Accent)))
	}
	// The kind of test is what the user already knows, so it goes first when the window is too short.
	if len(middle)+4 <= max(6, r.height) {
		middle = append(middle, center(r.t.Sub.Render(r.typeLine(width))))
	}
	verdict := center(r.verdict(width))

	// Spend the rows that are left on blank lines, then hints, then the graph.
	spare := r.height - len(middle) - 3
	blank := func(b *block) {
		if spare >= 3 {
			b.add("")
		}
	}
	var b block
	b.add(top)
	blank(&b)
	if chart := r.drawn(min(width-4, 80), min(spare-7, 14)); chart != nil {
		for _, line := range chart {
			b.add(centred(line, width))
		}
		b.add("")
	}
	b.add(middle...)
	blank(&b)
	b.add(verdict)
	blank(&b)
	b.addCentred(r.buttonRow(3, width >= 40), width)
	if spare >= 5 {
		b.add("", center(r.hints(width)))
	}
	return b
}

func (r *results) buttonRow(gap int, icons bool) block {
	var b block
	line, x := "", 0
	for i, button := range r.buttons() {
		text := button.label
		if icons {
			text = button.icon + " " + text
		}
		if i > 0 {
			line += strings.Repeat(" ", gap)
			x += gap
		}
		style := r.t.Sub
		if i == r.selected {
			style = r.t.Main
		}
		line += style.Render(text)
		w := lipgloss.Width(text)
		b.zones = append(b.zones, ui.Zone{X: x, W: w, H: 1, Action: button.action})
		x += w
	}
	b.add(line)
	return b
}

func (r *results) hints(width int) string {
	pairs := []string{"←→", "choose", "enter", "pick", "esc", "commands"}
	if k := r.d.Options.RestartKey; k != "enter" && k != "" {
		pairs = append([]string{k, "restart"}, pairs...)
	}
	return hints(r.t, width, pairs...)
}

func (r *results) ownText() bool {
	return r.d.TextName != "" || r.d.Result.Config.Mode == engine.ModeText
}

// typeLine is testType on one line, with shorter words when it does not fit.
func (r *results) typeLine(width int) string {
	const gap = "  "
	parts := r.testType()
	full := strings.Join(parts, gap)
	if last := len(parts) - 1; last > 0 {
		parts[last] = strings.Replace(parts[last], "stop on ", "stop ", 1)
	}
	short := strings.Join(parts, gap)
	if r.ownText() {
		// Only the name of the text can still be too long.
		room := width - lipgloss.Width(short) + lipgloss.Width(parts[0])
		parts[0] = ansi.Truncate(parts[0], max(1, room), "…")
	} else if parts[1] = strings.TrimSpace(strings.TrimPrefix(parts[1], "english")); parts[1] == "" {
		parts = slices.Delete(parts, 1, 2) // every test is english
	}
	return fitting(width, full, short, strings.Join(parts, gap))
}

// testType is up to three short lines.
func (r *results) testType() []string {
	cfg := r.d.Result.Config
	var out []string
	switch {
	case r.ownText():
		name := Clean(r.d.TextName)
		if name == "" {
			name = "your text"
		}
		out = append(out, name)
	case cfg.Mode == engine.ModeWords:
		out = append(out, "words "+strconv.Itoa(cfg.Limit))
	default:
		out = append(out, "time "+strconv.Itoa(cfg.Limit))
	}
	if !r.ownText() {
		language := "english"
		if r.d.Options.Punctuation {
			language += " @"
		}
		if r.d.Options.Numbers {
			language += " #"
		}
		out = append(out, language)
	}
	switch cfg.Stop {
	case engine.StopLetter:
		out = append(out, "stop on letter")
	case engine.StopWord:
		out = append(out, "stop on word")
	}
	return out
}

// characters is right/wrong/extra/missed, with the mistakes in red.
func (r *results) characters() string {
	res := r.d.Result
	out := r.t.Text.Render(strconv.Itoa(res.Correct))
	for _, n := range []int{res.Incorrect, res.Extra, res.Missed} {
		style := r.t.Text
		if n > 0 {
			style = r.t.Error
		}
		out += r.t.Text.Render("/") + style.Render(strconv.Itoa(n))
	}
	return out
}

// verdict is the line about the personal best, or why the test does not count.
// It uses shorter words when the full line is wider than width.
func (r *results) verdict(width int) string {
	switch r.d.Result.Validity {
	case engine.Valid:
	case engine.TooShort:
		return r.t.Error.Render("invalid: under 2 seconds")
	case engine.AFK:
		return r.t.Error.Render(fitting(width, "invalid: idle for over half the test", "invalid: idle too long"))
	case engine.LowAccuracy:
		return r.t.Error.Render("invalid: accuracy under 50%")
	default:
		return r.t.Error.Render("invalid test")
	}
	isNew := func(full, short, was string) string {
		return r.t.Good.Render(fitting(width-lipgloss.Width(was), full, short)) + r.t.Sub.Render(was)
	}
	now, best := finite(r.d.Result.WPM), finite(r.d.BestWPM)
	switch {
	case r.d.IsBest && whole(now) != whole(best) && best > 0:
		return isNew("new personal best", "new best", ", was "+whole(best))
	case r.d.IsBest && best > 0 && fmt.Sprintf("%.1f", now) != fmt.Sprintf("%.1f", best):
		// Both round to the same number, so show why this one is better.
		return isNew(fmt.Sprintf("new personal best: %.1f", now), fmt.Sprintf("new best: %.1f", now),
			fmt.Sprintf(", was %.1f", best))
	case r.d.IsBest:
		return r.t.Good.Render("new personal best")
	case best > 0:
		return r.t.Sub.Render("personal best " + whole(best))
	}
	return ""
}

// fitting returns the first text that fits, or else the last one.
func fitting(width int, texts ...string) string {
	for _, s := range texts {
		if lipgloss.Width(s) <= width {
			return s
		}
	}
	return texts[len(texts)-1]
}

func whole(v float64) string { return strconv.FormatFloat(math.Round(finite(v)), 'f', 0, 64) }

// floor rounds down, so 99.9 never shows as 100. The tiny extra keeps a true 58, which a
// computer may store as 57.99999999999999, from showing as 57.
func floor(v float64) string {
	return strconv.FormatFloat(math.Floor(min(100, finite(v))+1e-9), 'f', 0, 64)
}

// duration shows tenths for short tests, cut and not rounded, so 1.99 s never shows as 2 s.
func duration(d time.Duration) string {
	if d = max(0, d); d < 10*time.Second {
		tenths := d / (100 * time.Millisecond)
		if tenths%10 == 0 {
			return fmt.Sprintf("%ds", tenths/10)
		}
		return fmt.Sprintf("%d.%ds", tenths/10, tenths%10)
	}
	s := int(d.Round(time.Second) / time.Second)
	switch {
	case s < 60:
		return fmt.Sprintf("%ds", s)
	case s < 3600:
		return fmt.Sprintf("%dm %02ds", s/60, s%60)
	}
	return fmt.Sprintf("%dh %02dm", s/3600, s/60%60)
}

var bigDigits = [10][3]string{
	{"█▀█", "█ █", "▀▀▀"},
	{"▀█ ", " █ ", "▀▀▀"},
	{"▀▀█", "█▀▀", "▀▀▀"},
	{"▀▀█", " ▀█", "▀▀▀"},
	{"█ █", "▀▀█", "  ▀"},
	{"█▀▀", "▀▀█", "▀▀▀"},
	{"█▀▀", "█▀█", "▀▀▀"},
	{"▀▀█", "  █", "  ▀"},
	{"█▀█", "█▀█", "▀▀▀"},
	{"█▀█", "▀▀█", "▀▀▀"},
}

// bigNumber draws digits three rows tall, with a normal-sized unit after them.
func bigNumber(digits, unit string, style lipgloss.Style) []string {
	if len(digits) > 4 {
		return []string{style.Render(digits + unit), "", ""}
	}
	out := make([]string, 3)
	for row := range out {
		var parts []string
		for _, d := range digits {
			parts = append(parts, bigDigits[d-'0'][row])
		}
		line := strings.Join(parts, " ")
		if row == 2 && unit != "" {
			line += " " + unit
		}
		out[row] = style.Render(line)
	}
	return out
}
