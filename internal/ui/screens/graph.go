// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package screens

import (
	"math"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/engine"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui/theme"
)

const (
	minGraphWidth  = 30
	minGraphHeight = 6
)

// point is one or more samples drawn in the same place.
type point struct {
	at, wpm, raw float64
	errors       int
}

// graph draws the speed over time in exactly width by height cells, or nothing if it does not fit.
//
// From top to bottom: a legend if there is room, the plot, mistakes per moment if there were any,
// the bottom line, and seconds.
func graph(samples []engine.Sample, t theme.Theme, width, height int) []string {
	if width < minGraphWidth || height < minGraphHeight || len(samples) == 0 {
		return nil
	}
	highest, mistakes := 0.0, false
	for _, s := range samples {
		highest = max(highest, finite(s.WPM), finite(s.Raw))
		mistakes = mistakes || s.Errors > 0
	}
	top := scaleTop(highest)
	rows := height - 2
	legend := height >= 8
	if legend {
		rows--
	}
	if mistakes {
		rows--
	}
	// The labels take no more room than they need, so the graph fills its whole width.
	labelW := len(scaleLabel(top))
	if rows >= 5 {
		labelW = max(labelW, len(scaleLabel(top/2)))
	}
	if mistakes {
		labelW = max(labelW, len("err"))
	}
	cols := width - labelW - 2
	points := group(samples, cols)
	xs := positions(points, cols*2)

	label := func(s string) string {
		return t.Sub.Render(strings.Repeat(" ", max(0, labelW-len(s))) + s + " ")
	}
	var out []string
	if legend {
		text := t.Main.Render("⠒⠒ wpm") + "   " + t.Cool.Render("⠒⠒ raw")
		out = append(out, strings.Repeat(" ", max(0, width-lipgloss.Width(text)))+text)
	}

	wpm := plotLine(points, xs, cols, rows, top, func(p point) float64 { return p.wpm })
	raw := plotLine(points, xs, cols, rows, top, func(p point) float64 { return p.raw })
	marks := map[int]string{0: scaleLabel(top), rows / 2: "", rows - 1: "0"}
	if rows >= 5 {
		marks[dotRow(top/2, top, rows)/4] = scaleLabel(top / 2)
	}
	for r := range rows {
		out = append(out, label(marks[r])+t.Sub.Render("│")+drawRow(wpm[r], raw[r], t))
	}
	if mistakes {
		out = append(out, strings.Repeat(" ", labelW-3)+t.Error.Render("err")+" "+t.Sub.Render("│")+errorRow(points, xs, cols, t))
	}
	out = append(out, label("")+t.Sub.Render("└"+strings.Repeat("─", cols)))
	out = append(out, strings.Repeat(" ", labelW+2)+t.Sub.Render(secondsRow(points, xs, cols)))
	for i := range out {
		out[i] = fit(out[i], width)
	}
	return out
}

// group averages neighbouring samples so there is at most one point per column. Mistakes are added up.
func group(samples []engine.Sample, cols int) []point {
	n := min(len(samples), cols)
	out := make([]point, n)
	for i := range out {
		from, to := i*len(samples)/n, (i+1)*len(samples)/n
		p := &out[i]
		for _, s := range samples[from:to] {
			p.at += finite(s.At)
			p.wpm += finite(s.WPM)
			p.raw += finite(s.Raw)
			p.errors += max(0, s.Errors)
		}
		size := float64(to - from)
		p.at, p.wpm, p.raw = p.at/size, p.wpm/size, p.raw/size
	}
	return out
}

// positions gives each point a dot column, by its time. The result never goes backwards.
func positions(points []point, dots int) []int {
	xs := make([]int, len(points))
	if len(points) < 2 {
		return xs
	}
	first, last := points[0].at, points[len(points)-1].at
	for i, p := range points {
		part := float64(i) / float64(len(points)-1)
		if last > first {
			part = (p.at - first) / (last - first)
		}
		xs[i] = min(dots-1, max(0, int(math.Round(part*float64(dots-1)))))
		if i > 0 {
			xs[i] = max(xs[i], xs[i-1])
		}
	}
	return xs
}

// dotRow turns a speed into a row of dots, counted from the top.
func dotRow(v, top float64, rows int) int {
	last := rows*4 - 1
	return min(last, max(0, last-int(math.Round(v/top*float64(last)))))
}

// brailleBits holds the bit for each dot of a braille character, by row then column.
var brailleBits = [4][2]rune{{0x01, 0x08}, {0x02, 0x10}, {0x04, 0x20}, {0x40, 0x80}}

// plotLine joins the points with a line. The result holds the braille bits of every cell.
func plotLine(points []point, xs []int, cols, rows int, top float64, value func(point) float64) [][]rune {
	cells := make([][]rune, rows)
	for i := range cells {
		cells[i] = make([]rune, cols)
	}
	dot := func(x, y int) { cells[y/4][x/2] |= brailleBits[y%4][x%2] }

	if len(points) == 1 {
		// One point has no line, so show its speed straight across.
		for x := range cols * 2 {
			dot(x, dotRow(value(points[0]), top, rows))
		}
		return cells
	}
	for i := 1; i < len(points); i++ {
		x0, x1 := xs[i-1], xs[i]
		y0, y1 := dotRow(value(points[i-1]), top, rows), dotRow(value(points[i]), top, rows)
		steps := max(x1-x0, y1-y0, y0-y1, 1)
		for s := 0; s <= steps; s++ {
			dot(x0+between(x1-x0, s, steps), y0+between(y1-y0, s, steps))
		}
	}
	return cells
}

func between(distance, step, steps int) int {
	return int(math.Round(float64(distance) * float64(step) / float64(steps)))
}

// drawRow draws both lines. A cell has one colour, so where they share one, it gets that of wpm.
func drawRow(wpm, raw []rune, t theme.Theme) string {
	return runs(len(wpm), func(i int) (string, int) {
		switch {
		case wpm[i] != 0:
			// With the raw dots too, or the raw line would seem to stop here.
			return string(0x2800 + (wpm[i] | raw[i])), 1
		case raw[i] != 0:
			return string(0x2800 + raw[i]), 2
		}
		return " ", 0
	}, []lipgloss.Style{t.Text, t.Main, t.Cool})
}

// runs draws cells, styling neighbours of the same kind together to keep the output small.
func runs(n int, cell func(int) (text string, kind int), styles []lipgloss.Style) string {
	var out, run strings.Builder
	last := 0
	flush := func() {
		if last == 0 {
			out.WriteString(run.String())
		} else {
			out.WriteString(styles[last].Render(run.String()))
		}
		run.Reset()
	}
	for i := range n {
		text, kind := cell(i)
		if kind != last && run.Len() > 0 {
			flush()
		}
		last = kind
		run.WriteString(text)
	}
	flush()
	return out.String()
}

// errorRow shows how many mistakes were made at each moment.
func errorRow(points []point, xs []int, cols int, t theme.Theme) string {
	counts := make([]int, cols)
	for i, p := range points {
		counts[xs[i]/2] += p.errors
	}
	return runs(cols, func(i int) (string, int) {
		switch {
		case counts[i] == 0:
			return " ", 0
		case counts[i] > 9:
			return "+", 1
		}
		return strconv.Itoa(counts[i]), 1
	}, []lipgloss.Style{t.Text, t.Error})
}

// secondsRow writes as many round seconds as fit without crowding.
func secondsRow(points []point, xs []int, cols int) string {
	row := []rune(strings.Repeat(" ", cols))
	put := func(text string, x int) {
		x = max(0, min(x, cols-len(text)))
		copy(row[x:], []rune(text))
	}
	first, last := points[0].at, points[len(points)-1].at
	if len(points) == 1 || last <= first {
		put(strconv.Itoa(int(math.Round(last))), 0)
		return string(row)
	}
	perSecond := float64(xs[len(xs)-1]) / 2 / (last - first)
	room := float64(len(strconv.Itoa(int(last))) + 3)
	step := 3600
	for _, s := range []int{1, 2, 5, 10, 15, 30, 60, 120, 300, 600, 900, 1800} {
		if float64(s)*perSecond >= room {
			step = s
			break
		}
	}
	start := int(math.Ceil(first/float64(step))) * step
	for s := start; float64(s) <= last; s += step {
		put(strconv.Itoa(s), int(math.Round((float64(s)-first)*perSecond)))
	}
	return string(row)
}

// scaleTop returns a round number above the highest speed.
func scaleTop(highest float64) float64 {
	step := 10.0
	switch {
	case highest >= 1000:
		step = math.Pow(10, math.Floor(math.Log10(highest)))
	case highest >= 500:
		step = 100
	case highest >= 200:
		step = 50
	case highest >= 50:
		step = 20
	}
	return (math.Floor(highest/step) + 1) * step
}

// scaleLabel shortens big numbers, so a wild spike cannot push the graph off the screen.
func scaleLabel(v float64) string {
	if v >= 1e6 {
		return strconv.FormatFloat(v, 'e', 0, 64)
	}
	if v >= 10000 {
		return strconv.FormatFloat(v/1000, 'f', 0, 64) + "k"
	}
	return strconv.FormatFloat(v, 'f', 0, 64)
}

// finite turns anything that cannot be drawn into 0.
func finite(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0
	}
	return v
}
