// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package screens

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui/theme"
)

// Every word of the title must be there, in order, and each line in the middle of the window.
func TestHelpTitle(t *testing.T) {
	const about = "a minimal, offline typing test for your terminal free software · gpl-3.0"
	for version, want := range map[string]string{
		"1.2.3": "slyde 1.2.3 " + about,
		"":      "slyde " + about,
		"v0.0.0-20261229101112-abcdef123456+dirty\x1b[31m": "slyde v0.0.0-20261229101112-abcdef123456+dirty " + about,
	} {
		h := NewHelp(options.Default(), version, testTheme()).(*help)
		for width := 30; width <= 220; width++ {
			h.SetSize(width, 60)
			f := h.Frame()
			checkFrame(t, f, width, 60)
			if l, r, _ := sides(f, width); l-r > 1 || r-l > 1 {
				t.Fatalf("%q %d wide: %d left, %d right", version, width, l, r)
			}
			got := ""
			for _, line := range strings.Split(ansi.Strip(f.Content), "\n") {
				word := strings.TrimSpace(line)
				if word == "" && got != "" {
					break
				}
				if word == "" {
					continue
				}
				left := ansi.StringWidth(line) - ansi.StringWidth(strings.TrimLeft(line, " "))
				right := ansi.StringWidth(line) - ansi.StringWidth(strings.TrimRight(line, " "))
				if left-right > 1 || right-left > 1 {
					t.Errorf("%d wide: %q is not centred", width, line)
				}
				got += word + " "
			}
			// A long version may be split in the middle, so compare without spaces.
			if strings.ReplaceAll(got, " ", "") != strings.ReplaceAll(want, " ", "") {
				t.Fatalf("%q %d wide: title is %q", version, width, got)
			}
		}
	}
	th := testTheme()
	h := newTestHelp()
	h.SetSize(100, 60)
	if !strings.Contains(h.Frame().Content, th.Main.Render("slyde")+" "+th.Sub.Render("1.2.3")) {
		t.Error("the name and version do not have their colours")
	}
	h.SetSize(100, 12)
	keys(h, "end")
	if text := plainText(h.Frame()); strings.Contains(text, "a small") || strings.Contains(text, "free software") {
		t.Errorf("the title should scroll away, and slyde is not in the credits\n%s", text)
	}
}

func TestDotBesideEachMainColour(t *testing.T) {
	spec, _ := options.Find("colour")
	th := testTheme()
	for _, width := range []int{30, 80} {
		p := NewPaletteAt(options.Default(), "colour", th)
		p.SetSize(width, 24)
		box := p.Frame()
		checkInside(t, box, width, 24)
		for _, c := range spec.Choices {
			if !strings.Contains(box.Content, th.DotFor(c.Value)+" ") || !strings.Contains(ansi.Strip(box.Content), "● "+c.Title) {
				t.Errorf("palette %d wide: no dot beside %s", width, c.Title)
			}
			o := options.Default()
			if err := o.Set("colour", c.Value); err != nil {
				t.Fatal(err)
			}
			s := NewSettings(o, th).(*settings)
			s.SetSize(width, 40)
			goTo(t, s, "colour")
			f := s.Frame()
			checkFrame(t, f, width, 40)
			if !strings.Contains(f.Content, th.DotFor(c.Value)+" ") || !strings.Contains(ansi.Strip(f.Content), "‹ ● "+c.Title+" ›") {
				t.Errorf("settings %d wide: no dot beside %s", width, c.Title)
			}
			keys(s, "up")
			if !strings.Contains(ansi.Strip(s.Frame().Content), " ● "+c.Title+" ") {
				t.Errorf("settings %d wide: the dot of %s goes when another row is chosen", width, c.Title)
			}
		}
		if n := strings.Count(box.Content, "●"); n != len(spec.Choices) {
			t.Errorf("%d dots", n)
		}
		// Typing finds the same as before.
		typeText(p, "mag")
		if got := titles(p.(*palette)); len(got) != 1 || got[0] != "magenta" {
			t.Errorf("found %v", got)
		}
		p.SetTheme(theme.New("unicode", "cyan", false))
		if strings.Contains(p.Frame().Content, "●") {
			t.Error("a dot without colour support")
		}
	}
	// Only the main colour gets a dot.
	if dot(th, "caret", "cyan") != "" {
		t.Error("a dot beside another option")
	}
}
