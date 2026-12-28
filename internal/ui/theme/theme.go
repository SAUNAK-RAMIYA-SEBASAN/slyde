// Package theme is the only place that names colours and icons.
package theme

import "charm.land/lipgloss/v2"

// Theme is the set of styles every screen draws with. It uses only the terminal's own 16 colours.
type Theme struct {
	Text, Sub, Main, Accent, Error, ErrorExtra lipgloss.Style
	Key, KeyDown, KeyWrong                     lipgloss.Style
	Icons                                      Icons
	Colour                                     bool // false when the terminal has no colour
}

// Icons always sit next to a word, never alone.
type Icons struct {
	Logo, Time, Words, Punctuation, Numbers, Custom string
	Language, Stop, Settings, Help, Next, Repeat    string
}

var plain = Icons{
	Logo: "▪", Time: "◷", Words: "A", Punctuation: "@", Numbers: "#", Custom: "+",
	Language: "○", Stop: "■", Settings: "*", Help: "?", Next: "›", Repeat: "↻",
}

// Font Awesome code points, which every Nerd Font includes.
var nerd = Icons{
	Logo: "\uf11c", Time: "\uf017", Words: "\uf031", Punctuation: "\uf1fa", Numbers: "\uf292", Custom: "\uf0ad",
	Language: "\uf0ac", Stop: "\uf256", Settings: "\uf013", Help: "\uf128", Next: "\uf054", Repeat: "\uf021",
}

// New builds the theme. icons is the value of the "icons" option.
func New(icons string, colour bool) Theme {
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
		t.Error = base.Underline(true)
		t.ErrorExtra = base.Underline(true).Faint(true)
		t.Key = base.Faint(true)
		t.KeyDown = base.Reverse(true)
		t.KeyWrong = base.Reverse(true).Underline(true)
		return t
	}
	t.Text = base
	t.Sub = base.Foreground(lipgloss.BrightBlack)
	t.Main = base.Foreground(lipgloss.Cyan)
	t.Accent = base.Foreground(lipgloss.Yellow)
	t.Error = base.Foreground(lipgloss.Red)
	t.ErrorExtra = base.Foreground(lipgloss.Red).Faint(true)
	t.Key = base.Foreground(lipgloss.BrightBlack)
	t.KeyDown = base.Foreground(lipgloss.Cyan).Reverse(true)
	t.KeyWrong = base.Foreground(lipgloss.Red).Reverse(true)
	return t
}
