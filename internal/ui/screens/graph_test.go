// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package screens

import (
	"math"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/engine"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
)

func manySamples(n int) []engine.Sample {
	out := make([]engine.Sample, n)
	for i := range out {
		out[i] = engine.Sample{At: float64(i + 1), WPM: 80, Raw: 85 + 10*math.Sin(float64(i))}
	}
	return out
}

func graphCases() map[string][]engine.Sample {
	spike := manySamples(30)
	spike[12].Raw = 1e7
	bad := manySamples(5)
	bad[1].WPM, bad[2].Raw, bad[3].At = math.NaN(), math.Inf(1), math.Inf(-1)
	bad[4].Errors = -4
	zeros := make([]engine.Sample, 10)
	for i := range zeros {
		zeros[i].At = float64(i + 1)
	}
	busy := manySamples(10800)
	for i := range busy {
		busy[i].Errors = 1
	}
	return map[string][]engine.Sample{
		"one": manySamples(1), "two": manySamples(2), "zeros": zeros, "spike": spike,
		"three-hours": manySamples(10800), "busy": busy, "bad-numbers": bad,
		"same-time": make([]engine.Sample, 4), "part-second": append(manySamples(6), engine.Sample{At: 6.5, WPM: 70, Raw: 60, Errors: 2}),
	}
}

func TestGraphIsExactlyTheSizeAskedFor(t *testing.T) {
	t.Parallel()
	for name, samples := range graphCases() {
		for w := 28; w < 140; w += 3 {
			for h := 4; h < 20; h++ {
				g := graph(samples, testTheme(), w, h)
				if w < minGraphWidth || h < minGraphHeight {
					if g != nil {
						t.Fatalf("%s %dx%d: should be dropped", name, w, h)
					}
					continue
				}
				if len(g) != h {
					t.Fatalf("%s %dx%d: %d lines", name, w, h, len(g))
				}
				for _, l := range g {
					if lipgloss.Width(l) != w {
						t.Fatalf("%s %dx%d: line is %d wide", name, w, h, lipgloss.Width(l))
					}
				}
			}
		}
	}
	if graph(nil, testTheme(), 80, 10) != nil {
		t.Error("no samples should give no graph")
	}
}

func TestGraphPictures(t *testing.T) {
	for name, samples := range graphCases() {
		golden(t, "graph-"+name, ui.Frame{Content: strings.Join(graph(samples, testTheme(), 60, 12), "\n")})
	}
}

func TestScaleTopIsAboveTheHighest(t *testing.T) {
	for _, v := range []float64{0, 1, 9.99, 10, 49, 50, 101, 118, 120, 199, 200, 499, 500, 999, 1000, 9e6, 1e300} {
		if top := scaleTop(v); !(top > v) || math.IsInf(top, 0) {
			t.Errorf("scaleTop(%v) = %v", v, top)
		}
	}
	if got := scaleTop(118); got != 120 {
		t.Errorf("scaleTop(118) = %v", got)
	}
}

func TestGroupAveragesAndAddsErrors(t *testing.T) {
	got := group([]engine.Sample{{At: 1, WPM: 10, Raw: 20, Errors: 1}, {At: 2, WPM: 30, Raw: 40, Errors: 2}, {At: 3, WPM: 50, Raw: 60}, {At: 4, WPM: 70, Raw: 80, Errors: 5}}, 2)
	want := []point{{1.5, 20, 30, 3}, {3.5, 60, 70, 5}}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("got %+v", got)
	}
}

func TestErrorsAreAllShown(t *testing.T) {
	samples := manySamples(20)
	samples[0].Errors, samples[10].Errors, samples[19].Errors = 1, 3, 12
	g := graph(samples, testTheme(), 60, 10)
	row := ansi.Strip(g[len(g)-3])
	if !strings.HasPrefix(row, "err │1") || !strings.Contains(row, "3") || !strings.HasSuffix(row, "+") {
		t.Errorf("error row is %q", row)
	}
}

func BenchmarkGraphThreeHours(b *testing.B) {
	samples := manySamples(10800)
	for b.Loop() {
		graph(samples, testTheme(), 100, 16)
	}
}
