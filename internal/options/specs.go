// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package options

import "slices"

// Kind says what sort of value an option takes.
type Kind int

const (
	KindChoice Kind = iota // one of Choices
	KindToggle             // "on" or "off"
	KindInt                // whole number, Min to Max
)

// Choice is one value and the words shown for it.
type Choice struct{ Value, Title string }

// Spec describes one option. The palette and the settings page are both built from Specs.
type Spec struct {
	ID       string // same as the JSON key
	Group    string // "test", "behaviour", "layout", "display", "keymap", "sound"
	Title    string
	Help     string
	Kind     Kind
	Choices  []Choice // KindChoice; for KindInt these are presets
	Min, Max int      // KindInt only
}

func choices(pairs ...string) []Choice {
	out := make([]Choice, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, Choice{Value: pairs[i], Title: pairs[i+1]})
	}
	return out
}

func toggle(id, group, title, help string) Spec {
	return Spec{ID: id, Group: group, Title: title, Help: help, Kind: KindToggle}
}

var specs = []Spec{
	{ID: "mode", Group: "test", Title: "mode", Help: "end after a set time or a set number of words", Choices: choices("time", "time", "words", "words")},
	{ID: "time", Group: "test", Title: "time limit", Help: "seconds, for time mode", Kind: KindInt, Min: 10, Max: 3600, Choices: choices("15", "15", "30", "30", "60", "60", "120", "120")},
	{ID: "words", Group: "test", Title: "word count", Help: "words, for words mode", Kind: KindInt, Min: 10, Max: 5000, Choices: choices("10", "10", "25", "25", "50", "50", "100", "100")},
	toggle("punctuation", "test", "punctuation", "add commas, full stops and capital letters"),
	toggle("numbers", "test", "numbers", "mix in some numbers"),

	{ID: "stop_on_error", Group: "behaviour", Title: "stop on error", Help: "refuse to move on until the mistake is fixed", Choices: choices("off", "off", "letter", "letter", "word", "word")},
	toggle("blind", "behaviour", "blind mode", "hide mistakes until the results"),
	{ID: "restart_key", Group: "behaviour", Title: "quick restart key", Help: "the key that starts a new test", Choices: choices("enter", "enter", "tab", "tab", "ctrl+r", "ctrl+r")},

	{ID: "line_mode", Group: "layout", Title: "text layout", Help: "wrapped lines, or one line that moves", Choices: choices("wrap", "wrapped lines", "tape_letter", "single line, by letter", "tape_word", "single line, by word")},
	{ID: "lines", Group: "layout", Title: "lines shown", Help: "for wrapped lines; 0 shows all in words mode", Kind: KindInt, Min: 0, Max: 5, Choices: choices("0", "all", "1", "1", "2", "2", "3", "3", "4", "4", "5", "5")},
	{ID: "max_width", Group: "layout", Title: "maximum width", Help: "widest a line of words can get, in columns", Kind: KindInt, Min: 20, Max: 200, Choices: choices("60", "60", "80", "80", "100", "100", "120", "120")},
	{ID: "bar", Group: "layout", Title: "mode bar", Help: "the row of test types at the top", Choices: choices("always", "always shown", "hide", "hidden while typing", "off", "off")},
	{ID: "hints", Group: "layout", Title: "key hints", Help: "the shortcuts at the bottom", Choices: choices("always", "always shown", "hide", "hidden while typing", "off", "off")},

	{ID: "highlight", Group: "display", Title: "highlight", Help: "what is coloured as you type", Choices: choices("off", "off", "letter", "letter", "word", "word", "next_word", "next word", "next_two", "next two words", "next_three", "next three words")},
	{ID: "typed_effect", Group: "display", Title: "typed words", Help: "what happens to words you have finished", Choices: choices("keep", "keep", "hide", "hide", "fade", "fade", "dots", "dots")},
	{ID: "caret", Group: "display", Title: "caret style", Help: "the shape of the cursor", Choices: choices("bar", "bar", "block", "block", "underline", "underline", "off", "off")},
	toggle("caret_blink", "display", "caret blink", "let the cursor blink"),
	{ID: "counter", Group: "display", Title: "counter", Help: "time or words left while typing", Choices: choices("off", "off", "number", "number", "bar", "bar")},
	toggle("live_wpm", "display", "live wpm", "show your speed while typing"),
	toggle("live_acc", "display", "live accuracy", "show your accuracy while typing"),
	{ID: "typo_display", Group: "display", Title: "show typos", Help: "show the wrong letter you typed", Choices: choices("off", "off", "below", "below the word", "replace", "in place")},
	toggle("hide_extra", "display", "hide extra letters", "do not show letters typed past the end of a word"),
	{ID: "colour", Group: "display", Title: "main colour", Help: "your terminal decides the exact shade", Choices: choices("cyan", "cyan", "blue", "blue", "magenta", "magenta", "green", "green", "yellow", "yellow")},
	toggle("colourful", "display", "colourful mode", "use the main colour for correct letters"),
	toggle("flip_colours", "display", "flip colours", "bright words ahead, dim words behind"),
	toggle("focus_warning", "display", "focus warning", "dim the words when slyde loses focus"),
	{ID: "icons", Group: "display", Title: "icons", Help: "nerd icons need a nerd font", Choices: choices("unicode", "plain", "nerd", "nerd font")},

	{ID: "keymap", Group: "keymap", Title: "keymap", Help: "the keyboard under the words", Choices: choices("off", "off", "static", "static", "react", "react to keys", "next", "show next key")},
	{ID: "keymap_style", Group: "keymap", Title: "keymap shape", Help: "how the rows line up", Choices: choices("staggered", "staggered", "matrix", "matrix")},
	{ID: "keymap_legend", Group: "keymap", Title: "keymap letters", Help: "what is written on the keys", Choices: choices("lower", "lowercase", "upper", "uppercase", "blank", "blank")},
	{ID: "keymap_layout", Group: "keymap", Title: "keymap layout", Help: "match this to your keyboard", Choices: choices("qwerty", "qwerty", "dvorak", "dvorak", "colemak", "colemak")},

	toggle("sound_click", "sound", "click sound", "nk creams on every key"),
	toggle("sound_error", "sound", "error sound", "play the damage sound on mistakes"),
	{ID: "volume", Group: "sound", Title: "volume", Help: "50 is the normal level, 100 is twice that", Kind: KindInt, Min: 0, Max: 100, Choices: choices("25", "25", "50", "50", "75", "75", "100", "100")},
}

// Specs returns every option in display order. The caller may change the result.
func Specs() []Spec {
	out := slices.Clone(specs)
	for i := range out {
		out[i].Choices = slices.Clone(out[i].Choices)
	}
	return out
}

// Find returns the option with this ID.
func Find(id string) (Spec, bool) {
	for _, s := range specs {
		if s.ID == id {
			s.Choices = slices.Clone(s.Choices)
			return s, true
		}
	}
	return Spec{}, false
}
