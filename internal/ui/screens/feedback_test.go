// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package screens

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/engine"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui/theme"
)

// sampleBests has n rows, half for time and half for words, with every mix of switches.
func sampleBests(n int) []BestRow {
	var rows []BestRow
	for i := range n {
		r := BestRow{
			Mode: "time", Limit: 15 * (1 + i/4), Punctuation: i%4 > 1, Numbers: i%2 == 1,
			WPM: 104.4 - float64(i), Raw: 110.2, Accuracy: 97.99, Consistency: 82.5,
			At: time.Date(2026, 12, 1+i%28, 12, 0, 0, 0, time.Local),
		}
		if i >= n/2 {
			r.Mode, r.Limit = "words", 10*(1+i/4)
		}
		rows = append(rows, r)
	}
	return rows
}

// sides measures the empty space left and right of everything drawn, and whether anything was.
func sides(f ui.Frame, width int) (left, right int, drawn bool) {
	left, right = width, width
	for _, line := range strings.Split(ansi.Strip(f.Content), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		drawn = true
		left = min(left, lipgloss.Width(line)-lipgloss.Width(strings.TrimLeft(line, " ")))
		right = min(right, width-lipgloss.Width(strings.TrimRight(line, " ")))
	}
	return left, right, drawn
}

func TestEveryPageIsCentredAtEverySize(t *testing.T) {
	o, th := options.Default(), testTheme()
	invalid := sampleData()
	invalid.Result.Validity = engine.AFK
	own := sampleData()
	own.TextName = "a very long file name indeed.txt"
	slow := sampleData()
	slow.Result.Samples = []engine.Sample{{At: 1, WPM: 20, Raw: 25}, {At: 2, WPM: 30, Raw: 35}}
	settingsAfter := func(names ...string) Screen {
		s := NewSettings(o, th)
		keys(s, names...)
		return s
	}
	for name, s := range map[string]Screen{
		"results": NewResults(sampleData(), th), "results invalid": NewResults(invalid, th),
		"results own text": NewResults(own, th), "results slow": NewResults(slow, th),
		"settings": settingsAfter(), "settings groups": settingsAfter("up", "right", "right"),
		"settings number": settingsAfter("down"), "settings display": settingsAfter("tab", "tab", "tab", "down"),
		"help":       newTestHelp(),
		"bests none": NewBests(nil, th), "bests one": NewBests(sampleBests(1), th), "bests many": NewBests(sampleBests(40), th),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for width := 30; width <= 220; width++ {
				for _, height := range []int{6, 12, 24, 50} {
					s.SetSize(width, height)
					for _, k := range []string{"", "pgdown", "end"} {
						if k != "" && !strings.HasPrefix(name, "help") && name != "bests many" {
							break
						}
						if k != "" {
							keys(s, k)
						}
						f := s.Frame()
						left, right, drawn := sides(f, width)
						if d := left - right; !drawn || d < -1 || d > 1 {
							t.Fatalf("%dx%d %s: %d empty on the left, %d on the right\n%s", width, height, k, left, right, plainText(f))
						}
					}
				}
			}
		})
	}
}

// The parts of a page that are centred on their own must be in the middle too.
func TestButtonsAndVerdictAreCentred(t *testing.T) {
	for width := 30; width <= 220; width++ {
		f := resultsFrame(sampleData(), width, 30)
		for _, line := range strings.Split(ansi.Strip(f.Content), "\n") {
			if !strings.Contains(line, "new personal best") && !strings.Contains(line, "repeat") {
				continue
			}
			left := len(line) - len(strings.TrimLeft(line, " "))
			right := lipgloss.Width(line) - lipgloss.Width(strings.TrimRight(line, " "))
			if d := left - right; d < -1 || d > 1 {
				t.Errorf("%d wide: %q has %d left, %d right", width, line, left, right)
			}
		}
	}
}

func TestDetailsAreSpreadEvenly(t *testing.T) {
	long := sampleData()
	long.TextName = strings.Repeat("long name ", 20)
	big := sampleData()
	big.Result.Correct, big.Result.Incorrect, big.Result.Missed = 123456, 12345, 54321
	big.Result.Duration = 59*time.Minute + 59*time.Second
	for name, d := range map[string]ResultData{"normal": sampleData(), "long name": long, "big numbers": big} {
		r := NewResults(d, testTheme()).(*results)
		for width := 72; width <= 110; width++ {
			table := make([]string, 0, 4)
			for _, line := range r.details(width) {
				table = append(table, ansi.Strip(line))
			}
			// A column of the picture with nothing in it is part of a gap. Narrower than two, it is
			// a space inside a text.
			var gaps []int
			empty, seen := 0, false
			for x := range width {
				blank := true
				for _, line := range table {
					blank = blank && ansi.Cut(line, x, x+1) == " "
				}
				if blank {
					empty++
					continue
				}
				if empty > 1 || !seen && empty > 0 {
					gaps = append(gaps, empty)
				}
				empty, seen = 0, true
			}
			if empty != 0 || len(gaps) != 4 {
				t.Fatalf("%s %d: gaps %v, %d empty at the end\n%s", name, width, gaps, empty, strings.Join(table, "\n"))
			}
			if hi, lo := max(gaps[0], gaps[1], gaps[2], gaps[3]), min(gaps[0], gaps[1], gaps[2], gaps[3]); hi-lo > 1 {
				t.Errorf("%s %d: gaps %v", name, width, gaps)
			}
			if !strings.Contains(table[1], ansi.Strip(r.characters())) || !strings.Contains(table[1], duration(d.Result.Duration)) {
				t.Errorf("%s %d: a number was cut: %q", name, width, table[1])
			}
		}
	}
}

func TestResultColours(t *testing.T) {
	th := testTheme()
	for _, size := range [][2]int{{120, 40}, {60, 20}} {
		content := resultsFrame(sampleData(), size[0], size[1]).Content
		for what, want := range map[string]string{
			"raw": th.Cool.Render("104"), "consistency": th.Special.Render("87%"), "time": th.Accent.Render("30s"),
			"right letters": th.Text.Render("252"), "wrong letters": th.Text.Render("/") + th.Error.Render("6"),
			"new best": th.Good.Render("new personal best") + th.Sub.Render(", was 97"),
			"raw line": th.Cool.Render("⠒⠒ raw"), "wpm line": th.Main.Render("⠒⠒ wpm"),
		} {
			if strings.HasSuffix(what, "line") && size[1] < 40 {
				continue // no room for the legend
			}
			if !strings.Contains(content, want) {
				t.Errorf("%v: %s does not have its colour", size, what)
			}
		}
	}
	small := resultsFrame(sampleData(), 60, 20).Content
	if !strings.Contains(small, th.Main.Render("101")) || !strings.Contains(small, th.Good.Render("96%")) {
		t.Error("wpm or accuracy does not have its colour")
	}
	if large := resultsFrame(sampleData(), 120, 40).Content; !strings.Contains(large, th.Good.Render(bigNumber("96", "%", lipgloss.NewStyle())[0])) {
		t.Error("the big accuracy does not have its colour")
	}
	clean := sampleData()
	clean.Result.Incorrect, clean.Result.Extra, clean.Result.Missed = 0, 0, 0
	if got := NewResults(clean, th).(*results).characters(); strings.Contains(got, "\x1b[31m") {
		t.Errorf("no mistakes, but red: %q", got)
	}
	// Both lines in one cell: wpm wins.
	if got := drawRow([]rune{1, 0}, []rune{1, 1}, th); got != th.Main.Render("⠁")+th.Cool.Render("⠁") {
		t.Errorf("crossing lines: %q", got)
	}
}

func TestSettingsGroupRow(t *testing.T) {
	t.Parallel()
	for _, size := range [][2]int{{80, 24}, {40, 12}} {
		s := newTestSettings()
		s.SetSize(size[0], size[1])
		picture := func() string { return ansi.Strip(s.Frame().Content) }
		on := func(want bool, group, id string) {
			t.Helper()
			if s.onGroups != want || s.pages[s.page].name != group || s.focusedRow().spec.ID != id {
				t.Fatalf("%v: on groups %v, group %s, option %s", size, s.onGroups, s.pages[s.page].name, s.focusedRow().spec.ID)
			}
			if marked := strings.Contains(picture(), "‹ "+group); marked != want {
				t.Fatalf("%v: %s marked: %v\n%s", size, group, marked, picture())
			}
		}
		on(false, "test", "mode")
		wantActions(t, keys(s, "up"))
		on(true, "test", "mode")
		if !strings.Contains(picture(), "←→ change group") && size[0] == 80 {
			t.Error("the hint should name the arrows")
		}
		if strings.Count(picture(), "‹") != 1 {
			t.Errorf("%v: an option still looks chosen\n%s", size, picture())
		}
		wantActions(t, keys(s, "up", "x", "space")) // nothing
		on(true, "test", "mode")
		wantActions(t, keys(s, "right"))
		on(true, "behaviour", "stop_on_error")
		wantActions(t, keys(s, "left", "left"))
		on(true, "sound", "sound_click")
		wantActions(t, keys(s, "tab", "tab"))
		on(true, "behaviour", "stop_on_error")
		wantActions(t, keys(s, "shift+tab", "down"))
		on(false, "test", "mode")
		keys(s, "up", "enter")
		on(false, "test", "mode")
		if got := s.form.GetFocusedField().GetKey(); got != "mode" {
			t.Errorf("huh is on %s", got)
		}
		// Coming back to a group that was left further down starts at its first row.
		keys(s, "down", "down", "tab", "up", "left", "enter")
		on(false, "test", "mode")
	}
}

func TestSettingsStopsAtTheLastRow(t *testing.T) {
	t.Parallel()
	s := newTestSettings()
	for range 20 {
		keys(s, "down")
	}
	if got := s.focusedRow().spec.ID; got != "numbers" {
		t.Errorf("stopped at %s", got)
	}
	// Enter still saves a number on the last row, although there is no next one.
	goTo(t, s, "volume")
	wantActions(t, keys(s, "backspace", "5", "down"))
	wantActions(t, keys(s, "enter"), ui.Action{Kind: ui.Set, ID: "volume", Value: "55"})
	if s.focusedRow().spec.ID != "volume" {
		t.Error("enter left the last row")
	}
	// Going up to the group names leaves the field, which saves it.
	s = newTestSettings()
	goTo(t, s, "lines")
	keys(s, "up", "down", "backspace", "5")
	wantActions(t, keys(s, "up"), ui.Action{Kind: ui.Set, ID: "lines", Value: "5"})
}

func TestSettingsClickLeavesTheGroupRow(t *testing.T) {
	s := newTestSettings()
	keys(s, "up")
	s.Update(ui.Action{ID: focusZone, Value: "0"})
	if s.onGroups {
		t.Error("clicking the first option should choose it")
	}
	keys(s, "up")
	a, _ := s.Update(ui.Action{Kind: ui.Set, ID: "mode", Value: "words"})
	wantActions(t, a, ui.Action{Kind: ui.Set, ID: "mode", Value: "words"})
	if s.onGroups {
		t.Error("clicking a value should choose its option")
	}
}

func TestPersonalBestsAreInThePalette(t *testing.T) {
	p := newTestPalette()
	typeText(p, "personal bests")
	wantActions(t, keys(p, "enter"), closeAction, ui.Action{Kind: ui.Open, ID: "bests"})
}

func TestHelpNamesTheShortcuts(t *testing.T) {
	h := newTestHelp()
	h.SetSize(100, 60)
	text := strings.Join(strings.Fields(plainText(h.Frame())), " ")
	for _, want := range []string{"ctrl+g help", "ctrl+s settings", "ctrl+t personal bests"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q is missing", want)
		}
	}
}

func TestBestsPictures(t *testing.T) {
	for name, rows := range map[string][]BestRow{"bests": sampleBests(8), "bests-many": sampleBests(40), "bests-none": nil} {
		for _, size := range append(sizes, [2]int{30, 12}, [2]int{60, 20}) {
			s := NewBests(rows, testTheme())
			s.SetSize(size[0], size[1])
			f := s.Frame()
			checkFrame(t, f, size[0], size[1])
			golden(t, fmt.Sprintf("%s-%dx%d", name, size[0], size[1]), f)
		}
	}
}

// Whatever the width, a column is either whole or gone, and gone in the right order.
func TestBestsNeverCutAValue(t *testing.T) {
	t.Parallel()
	r := BestRow{Mode: "words", Limit: 5000, Punctuation: true, Numbers: true, WPM: 1234.4, Raw: 2345.4,
		Accuracy: 99.99, Consistency: 88.9, At: time.Date(2026, 12, 29, 12, 0, 0, 0, time.Local)}
	s := NewBests([]BestRow{r}, testTheme())
	for width := 30; width <= 120; width++ {
		s.SetSize(width, 12)
		text := plainText(s.Frame())
		if strings.Contains(text, "…") || !strings.Contains(text, "words 5000") || !strings.Contains(text, " 1234") || !strings.Contains(text, " 99%") {
			t.Fatalf("%d wide:\n%s", width, text)
		}
		raw, consistency, date := strings.Contains(text, "2345"), strings.Contains(text, "88%"), strings.Contains(text, "2026-12-29")
		if raw && !consistency || consistency && !date {
			t.Errorf("%d wide: dropped in the wrong order\n%s", width, text)
		}
		if !strings.Contains(text, "punctuation numbers") && !strings.Contains(text, "5000 @ #") {
			t.Errorf("%d wide: the switches are missing\n%s", width, text)
		}
		if width == 120 && !raw || width == 30 && date {
			t.Errorf("%d wide: wrong columns\n%s", width, text)
		}
	}
}

func TestBestsScrolling(t *testing.T) {
	rows := sampleBests(40)
	s := NewBests(rows, testTheme())
	s.SetSize(100, 20)
	top := plainText(s.Frame())
	if !strings.Contains(top, "more below") || !strings.Contains(top, "104") {
		t.Fatalf("top:\n%s", top)
	}
	seen := top
	for range 60 {
		keys(s, "down")
		seen += plainText(s.Frame())
	}
	end := plainText(s.Frame())
	for i := range rows {
		if !strings.Contains(seen, fmt.Sprintf(" %s ", whole(rows[i].WPM))) {
			t.Errorf("row %d never shown", i)
		}
	}
	if strings.Contains(end, "more below") {
		t.Error("nothing is below the end")
	}
	wheel := func(b tea.MouseButton) { s.Update(tea.MouseWheelMsg{Button: b}) }
	for name, back := range map[string]func(){
		"home": func() { keys(s, "home") },
		"pgup": func() { keys(s, "pgup", "pgup", "pgup", "pgup", "pgup") },
		"ctrl+p": func() {
			for range 60 {
				keys(s, "ctrl+p")
			}
		},
		"wheel": func() {
			for range 20 {
				wheel(tea.MouseWheelUp)
			}
		},
	} {
		keys(s, "end")
		if plainText(s.Frame()) != end {
			t.Errorf("%s: end is not the end", name)
		}
		back()
		if plainText(s.Frame()) != top {
			t.Errorf("%s does not go back to the top", name)
		}
	}
	for _, forward := range []func(){func() { keys(s, "ctrl+n") }, func() { keys(s, "pgdown") }, func() { wheel(tea.MouseWheelDown) }} {
		keys(s, "home")
		forward()
		if plainText(s.Frame()) == top {
			t.Error("did not scroll")
		}
	}
	keys(s, "end")
	s.SetSize(100, 60) // everything fits now
	if text := plainText(s.Frame()); !strings.Contains(text, "104") || strings.Contains(text, "scroll") {
		t.Errorf("after growing:\n%s", text)
	}
}

func TestBestsKeysZoneAndColours(t *testing.T) {
	th := testTheme()
	s := NewBests(sampleBests(2), th)
	s.SetSize(100, 20)
	f := s.Frame()
	if len(f.Zones) != 1 || textAt(f, f.Zones[0]) != "esc back" {
		t.Fatalf("zones: %+v", f.Zones)
	}
	a, _ := s.Update(f.Zones[0].Action)
	wantActions(t, a, closeAction)
	wantActions(t, keys(s, "esc"), closeAction)
	wantActions(t, keys(s, "ctrl+c"), ui.Action{Kind: ui.Quit})
	for _, want := range []string{th.Main.Render("104"), th.Cool.Render("110"), th.Good.Render("97%"), th.Special.Render("82%")} {
		if !strings.Contains(f.Content, want) {
			t.Errorf("%q is missing", want)
		}
	}
	none := NewBests(nil, theme.New("unicode", "cyan", true))
	none.SetSize(30, 6)
	if text := plainText(none.Frame()); !strings.Contains(text, "no personal bests yet") || !strings.Contains(text, "finish a test to set one") {
		t.Errorf("empty page:\n%s", text)
	}
}
