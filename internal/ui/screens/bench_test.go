// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package screens

import (
	"testing"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
)

// One key press with its picture, at 200x50. The target is under 2 ms (CONTRACT.md, section 14).
func benchmarkKey(b *testing.B, s Screen, name string) {
	s.SetSize(200, 50)
	for b.Loop() {
		keys(s, name)
		s.Frame()
	}
}

func BenchmarkResultsKey(b *testing.B) {
	benchmarkKey(b, NewResults(sampleData(), testTheme()), "right")
}

func BenchmarkPaletteKey(b *testing.B) {
	benchmarkKey(b, NewPalette(options.Default(), testTheme()), "down")
}

func BenchmarkBestsScroll(b *testing.B) {
	s := NewBests(sampleBests(500), testTheme())
	s.SetSize(200, 50)
	for i := 0; b.Loop(); i++ {
		if i%400 == 399 { // start again, with nothing drawn yet
			s.SetSize(200, 50)
			keys(s, "home")
		}
		keys(s, "down")
		s.Frame()
	}
}

func BenchmarkBestsPage(b *testing.B) {
	s := NewBests(sampleBests(500), testTheme())
	s.SetSize(200, 50)
	for i := 0; b.Loop(); i++ {
		if i%8 == 7 {
			s.SetSize(200, 50)
			keys(s, "home")
		}
		keys(s, "pgdown")
		s.Frame()
	}
}

func BenchmarkSettingsMove(b *testing.B) {
	benchmarkKey(b, NewSettings(options.Default(), testTheme()), "down")
}

func BenchmarkSettingsChange(b *testing.B) {
	benchmarkKey(b, NewSettings(options.Default(), testTheme()), "right")
}

func BenchmarkSettingsPage(b *testing.B) {
	benchmarkKey(b, NewSettings(options.Default(), testTheme()), "tab")
}

func BenchmarkSettingsOpen(b *testing.B) {
	for b.Loop() {
		s := NewSettings(options.Default(), testTheme())
		s.SetSize(200, 50)
		s.Frame()
	}
}
