// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package screens

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/engine"
)

func TestVerdictIsNeverCutShort(t *testing.T) {
	for _, c := range []struct {
		wpm, best   float64
		isBest      bool
		validity    engine.Validity
		full, short string // short is "" when the full line always fits
	}{
		{101, 97, true, engine.Valid, "new personal best, was 97", ""},
		{12345678, 1234567, true, engine.Valid, "new personal best, was 1234567", ""},
		{123456789, 12345678, true, engine.Valid, "new personal best, was 12345678", "new best, was 12345678"},
		{97.4, 97.1, true, engine.Valid, "new personal best: 97.4, was 97.1", "new best: 97.4, was 97.1"},
		{999.9, 999.8, true, engine.Valid, "new personal best: 999.9, was 999.8", "new best: 999.9, was 999.8"},
		{999.9, 0, true, engine.Valid, "new personal best", ""},
		{500, 999.9, false, engine.Valid, "personal best 1000", ""},
		{999.9, 0, false, engine.TooShort, "invalid: under 2 seconds", ""},
		{999.9, 0, false, engine.AFK, "invalid: idle for over half the test", "invalid: idle too long"},
		{999.9, 0, false, engine.LowAccuracy, "invalid: accuracy under 50%", ""},
	} {
		d := sampleData()
		d.Result.WPM, d.BestWPM, d.IsBest, d.Result.Validity = c.wpm, c.best, c.isBest, c.validity
		for width := 30; width <= 40; width++ {
			want := c.full
			if len(c.full) > width {
				want = c.short
			}
			for _, height := range []int{6, 12, 30} {
				f := resultsFrame(d, width, height)
				checkFrame(t, f, width, height)
				found := false
				for _, line := range strings.Split(ansi.Strip(f.Content), "\n") {
					found = found || strings.TrimSpace(line) == want
				}
				if want == "" || !found {
					t.Errorf("%dx%d: no line %q in\n%s", width, height, want, ansi.Strip(f.Content))
				}
			}
		}
	}
}
