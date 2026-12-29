// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package screens

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/engine"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
)

// Tests for findings 9 to 13 of the review, and the two small changes made with them.

func TestBestsTakeNewRows(t *testing.T) {
	s := NewBests(sampleBests(40), testTheme()).(*bests)
	s.SetSize(100, 20)
	keys(s, "pgdown")
	at := s.scroll
	rows := sampleBests(40)
	rows[20].WPM = 777
	a, cmd := s.Update(rows)
	if wantActions(t, a); cmd != nil {
		t.Error("new rows should not be answered")
	}
	if text := plainText(s.Frame()); s.scroll != at || !strings.Contains(text, "777") {
		t.Errorf("line %d, was %d\n%s", s.scroll, at, text)
	}
	s.Update(sampleBests(2)) // shorter than where we were
	if text := plainText(s.Frame()); !strings.Contains(text, "104") || s.scroll != 0 {
		t.Errorf("after fewer rows:\n%s", text)
	}
	s.Update([]BestRow{})
	if text := plainText(s.Frame()); !strings.Contains(text, "no personal bests yet") {
		t.Errorf("after no rows:\n%s", text)
	}
	s.Update(sampleBests(2))
	if text := plainText(s.Frame()); !strings.Contains(text, "104") {
		t.Errorf("after the first rows:\n%s", text)
	}
}

func TestPaletteShowsShortcuts(t *testing.T) {
	for query, key := range map[string]string{"help": "ctrl+g", "settings": "ctrl+s", "personal bests": "ctrl+t"} {
		for _, width := range []int{30, 80} {
			p := newTestPalette()
			p.SetSize(width, 24)
			typeText(p, query)
			found := false
			for _, line := range strings.Split(ansi.Strip(p.Frame().Content), "\n") {
				line = strings.TrimSpace(strings.Trim(line, "│"))
				found = found || strings.HasPrefix(line, query) && strings.HasSuffix(line, key)
			}
			if !found {
				t.Errorf("%d wide: %s is not beside %s\n%s", width, key, query, ansi.Strip(p.Frame().Content))
			}
		}
	}
}

func TestReview9NothingIsCutOnNarrowResults(t *testing.T) {
	for _, counts := range [][4]int{{252, 6, 1, 2}, {1000, 13, 2, 1}, {320000, 9999, 9999, 9999}, {400000, 400000, 400000, 400000}} {
		for _, took := range []time.Duration{30 * time.Second, 2 * time.Minute, 3*time.Hour - time.Minute} {
			for _, limit := range []int{30, 120, 3600} {
				for _, stop := range []engine.StopOnError{engine.StopOff, engine.StopLetter, engine.StopWord} {
					for _, extras := range []bool{false, true} {
						d := sampleData()
						d.Result.Config.Limit, d.Result.Config.Stop, d.Result.Duration = limit, stop, took
						d.Result.Correct, d.Result.Incorrect, d.Result.Extra, d.Result.Missed = counts[0], counts[1], counts[2], counts[3]
						d.Result.Raw, d.Result.Consistency = 99999, 100
						d.Options.Punctuation, d.Options.Numbers = extras, extras
						for width := 30; width <= 45; width++ {
							for _, height := range []int{6, 7, 12, 30} {
								text := plainText(resultsFrame(d, width, height))
								want := []string{fmt.Sprintf("%d/%d/%d/%d", counts[0], counts[1], counts[2], counts[3]), duration(took), "99999", "100%", "repeat"}
								if height > 6 {
									want = append(want, fmt.Sprint("time ", limit))
									if stop != engine.StopOff {
										want = append(want, "stop ")
									}
									if extras {
										want = append(want, "@ #")
									}
								}
								for _, w := range want {
									if !strings.Contains(text, w) || strings.Contains(text, "…") {
										t.Fatalf("%dx%d: %q is missing or something is cut\n%s", width, height, w, text)
									}
								}
							}
						}
					}
				}
			}
		}
	}
	// Only the name of the user's own text may be cut, never what comes after it.
	d := sampleData()
	d.TextName = strings.Repeat("stop on name ", 9)
	if text := plainText(resultsFrame(d, 30, 12)); !strings.Contains(text, "…  stop letter") {
		t.Errorf("long name:\n%s", text)
	}
}

func TestReview10BothLinesInASharedCell(t *testing.T) {
	th := testTheme()
	if got, want := drawRow([]rune{0x01}, []rune{0x08}, th), th.Main.Render("⠉"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestReview11BestWithoutADate(t *testing.T) {
	rows := sampleBests(2)
	rows[1].At = time.Time{}
	s := NewBests(rows, testTheme())
	s.SetSize(100, 12)
	text := plainText(s.Frame())
	if strings.Contains(text, "0001") || !strings.Contains(text, "%    -\n") || !strings.Contains(text, "2026-12-01") {
		t.Errorf("got\n%s", text)
	}
}

func TestReview12AbsurdNumbersKeepTheTable(t *testing.T) {
	rows := sampleBests(4)
	rows[1].WPM, rows[1].Raw = 1e300, math.MaxFloat64
	rows[3].Limit = math.MaxInt
	s := NewBests(rows, testTheme())
	for width := 30; width <= 120; width++ {
		s.SetSize(width, 14)
		f := s.Frame()
		checkFrame(t, f, width, 14)
		text := plainText(f)
		if strings.Contains(text, "…") || !strings.Contains(text, "99999+") || !strings.Contains(text, "words 99999+") || !strings.Contains(text, "104") || !strings.Contains(text, "97%") {
			t.Fatalf("%d wide:\n%s", width, text)
		}
	}
	for v, want := range map[float64]string{99999.4: "99999", 99999.5: "99999+", 100.5: "101", math.Inf(1): "0"} {
		if got := shortNumber(v); got != want {
			t.Errorf("shortNumber(%v) = %s, want %s", v, got, want)
		}
	}
}

// Styling is the slow part, so the memory used for one resize must not grow much with the list.
func TestReview13LongListsAreQuick(t *testing.T) {
	cost := func(rows int) float64 {
		s := NewBests(sampleBests(rows), testTheme())
		return testing.AllocsPerRun(3, func() {
			s.SetSize(30, 24)
			s.Frame()
		})
	}
	if short, long := cost(50), cost(500); long > short*8 {
		t.Errorf("%v allocations for 50 rows, %v for 500", short, long)
	}
}

func BenchmarkBestsResize(b *testing.B) {
	s := NewBests(sampleBests(500), testTheme())
	var f ui.Frame
	for i := 0; b.Loop(); i++ {
		s.SetSize(30+i%2, 24)
		f = s.Frame()
	}
	_ = f
}
