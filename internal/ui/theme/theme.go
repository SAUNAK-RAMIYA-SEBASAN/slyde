// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

// Package theme is the only place that names colours and icons.
package theme

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// Theme is the set of styles every screen draws with. It uses only the terminal's own 16 colours.
type Theme struct {
	Text, Sub, Main, Accent, Error, ErrorExtra lipgloss.Style
	Good, Cool, Special                        lipgloss.Style // right and best, raw speed, consistency
	Key, KeyDown, KeyNext, KeyWrong            lipgloss.Style
	Dots                                       []Dot // the terminal's own colours, to look at; empty without colour
	Icons                                      Icons
	Colour                                     bool // false when the terminal has no colour
}

// Dot is one of the terminal's colours. Name is empty for red, or a value of the "colour" option.
type Dot struct {
	Name  string
	Style lipgloss.Style
}

// DotFor returns the dot of a main colour, drawn, or "" when there is no colour.
func (t Theme) DotFor(name string) string {
	for _, d := range t.Dots {
		if d.Name == name && name != "" {
			return d.Style.Render(t.Icons.Dot)
		}
	}
	return ""
}

// Icons always sit next to a word, never alone.
type Icons struct {
	Logo, Time, Words, Punctuation, Numbers, Custom string
	Language, Stop, Settings, Help, Next, Repeat    string
	Bests, Dot                                      string
}

var plain = Icons{
	Logo: "▪", Time: "◷", Words: "A", Punctuation: "@", Numbers: "#", Custom: "+",
	Language: "○", Stop: "■", Settings: "*", Help: "?", Next: "›", Repeat: "↻",
	Bests: "★", Dot: "●",
}

// Font Awesome code points, which every Nerd Font includes.
var nerd = Icons{
	Logo: "\uf11c", Time: "\uf017", Words: "\uf031", Punctuation: "\uf1fa", Numbers: "\uf292", Custom: "\uf0ad",
	Language: "\uf0ac", Stop: "\uf256", Settings: "\uf013", Help: "\uf128", Next: "\uf054", Repeat: "\uf021",
	Bests: "\uf091", Dot: "●",
}

// New builds the theme. icons and mainColour are the values of the "icons" and "colour"
// options. colour is false when the terminal has none.
func New(icons, mainColour string, colour bool) Theme {
	base := lipgloss.NewStyle()
	t := Theme{Icons: plain, Colour: colour}
	if icons == "nerd" {
		t.Icons = nerd
	}
	if !colour {
		// Nothing may depend on colour alone, so use the other text effects.
		t.Text = base
		t.Sub = base.Faint(true)
		t.Main = base.Bold(true)
		t.Accent = base.Bold(true)
		t.Good = base.Bold(true)
		t.Cool = base
		t.Special = base
		t.Error = base.Underline(true)
		t.ErrorExtra = base.Underline(true).Faint(true)
		t.Key = base.Faint(true)
		t.KeyDown = base.Reverse(true)
		t.KeyNext = base.Reverse(true)
		t.KeyWrong = base.Reverse(true).Underline(true)
		return t
	}
	// Cyan is the usual main colour. Another choice swaps places with it, so two styles
	// never end up the same.
	main := named(mainColour)
	other := func(c color.Color) color.Color {
		if c == main {
			return lipgloss.Cyan
		}
		return c
	}
	t.Dots = []Dot{{Style: base.Foreground(lipgloss.Red)}}
	for _, name := range []string{"green", "yellow", "blue", "magenta", "cyan"} {
		t.Dots = append(t.Dots, Dot{name, base.Foreground(named(name))})
	}
	t.Text = base
	t.Sub = base.Foreground(lipgloss.BrightBlack)
	t.Main = base.Foreground(main)
	t.Accent = base.Foreground(other(lipgloss.Yellow))
	t.Good = base.Foreground(other(lipgloss.Green))
	t.Cool = base.Foreground(other(lipgloss.Blue))
	t.Special = base.Foreground(other(lipgloss.Magenta))
	t.Error = base.Foreground(lipgloss.Red)
	t.ErrorExtra = base.Foreground(lipgloss.Red).Faint(true)
	t.Key = base.Foreground(lipgloss.BrightBlack)
	t.KeyDown = t.Good.Reverse(true)
	t.KeyNext = t.Main.Reverse(true)
	t.KeyWrong = base.Foreground(lipgloss.Red).Reverse(true)
	return t
}

func named(colour string) color.Color {
	switch colour {
	case "blue":
		return lipgloss.Blue
	case "magenta":
		return lipgloss.Magenta
	case "green":
		return lipgloss.Green
	case "yellow":
		return lipgloss.Yellow
	}
	return lipgloss.Cyan
}
