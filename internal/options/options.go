// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

// Package options holds every setting slyde has, in one list.
// The palette, the settings page and the saved file are all built from it.
package options

import (
	"fmt"
	"strconv"
)

// Options is the full set of settings. The JSON names double as option IDs.
type Options struct {
	Mode        string `json:"mode"`
	Time        int    `json:"time"`
	Words       int    `json:"words"`
	Punctuation bool   `json:"punctuation"`
	Numbers     bool   `json:"numbers"`

	StopOnError string `json:"stop_on_error"`
	Blind       bool   `json:"blind"`
	RestartKey  string `json:"restart_key"`

	LineMode     string `json:"line_mode"`
	Lines        int    `json:"lines"`
	MaxWidth     int    `json:"max_width"`
	Highlight    string `json:"highlight"`
	TypedEffect  string `json:"typed_effect"`
	Caret        string `json:"caret"`
	CaretBlink   bool   `json:"caret_blink"`
	Counter      string `json:"counter"`
	LiveWPM      bool   `json:"live_wpm"`
	LiveAcc      bool   `json:"live_acc"`
	Bar          string `json:"bar"`
	Hints        string `json:"hints"`
	TypoDisplay  string `json:"typo_display"`
	HideExtra    bool   `json:"hide_extra"`
	Colour       string `json:"colour"`
	Colourful    bool   `json:"colourful"`
	FlipColours  bool   `json:"flip_colours"`
	FocusWarning bool   `json:"focus_warning"`

	Keymap       string `json:"keymap"`
	KeymapStyle  string `json:"keymap_style"`
	KeymapLegend string `json:"keymap_legend"`
	KeymapLayout string `json:"keymap_layout"`

	SoundClick bool   `json:"sound_click"`
	SoundError bool   `json:"sound_error"`
	Volume     int    `json:"volume"`
	Icons      string `json:"icons"`
}

// Default returns the settings a new install starts with.
func Default() Options {
	return Options{
		Mode:         "time",
		Time:         30,
		Words:        50,
		StopOnError:  "off",
		RestartKey:   "enter",
		LineMode:     "wrap",
		Lines:        3,
		MaxWidth:     80,
		Highlight:    "letter",
		TypedEffect:  "keep",
		Caret:        "bar",
		CaretBlink:   true,
		Counter:      "number",
		Bar:          "hide",
		Hints:        "hide",
		TypoDisplay:  "off",
		Colour:       "cyan",
		FocusWarning: true,
		Keymap:       "react",
		KeymapStyle:  "staggered",
		KeymapLegend: "lower",
		KeymapLayout: "qwerty",
		SoundClick:   true,
		SoundError:   true,
		Volume:       50,
		Icons:        "unicode",
	}
}

// field returns a pointer to the setting with this ID, or nil.
func (o *Options) field(id string) any {
	switch id {
	case "mode":
		return &o.Mode
	case "time":
		return &o.Time
	case "words":
		return &o.Words
	case "punctuation":
		return &o.Punctuation
	case "numbers":
		return &o.Numbers
	case "stop_on_error":
		return &o.StopOnError
	case "blind":
		return &o.Blind
	case "restart_key":
		return &o.RestartKey
	case "line_mode":
		return &o.LineMode
	case "lines":
		return &o.Lines
	case "max_width":
		return &o.MaxWidth
	case "highlight":
		return &o.Highlight
	case "typed_effect":
		return &o.TypedEffect
	case "caret":
		return &o.Caret
	case "caret_blink":
		return &o.CaretBlink
	case "counter":
		return &o.Counter
	case "live_wpm":
		return &o.LiveWPM
	case "live_acc":
		return &o.LiveAcc
	case "bar":
		return &o.Bar
	case "hints":
		return &o.Hints
	case "typo_display":
		return &o.TypoDisplay
	case "hide_extra":
		return &o.HideExtra
	case "colour":
		return &o.Colour
	case "colourful":
		return &o.Colourful
	case "flip_colours":
		return &o.FlipColours
	case "focus_warning":
		return &o.FocusWarning
	case "keymap":
		return &o.Keymap
	case "keymap_style":
		return &o.KeymapStyle
	case "keymap_legend":
		return &o.KeymapLegend
	case "keymap_layout":
		return &o.KeymapLayout
	case "sound_click":
		return &o.SoundClick
	case "sound_error":
		return &o.SoundError
	case "volume":
		return &o.Volume
	case "icons":
		return &o.Icons
	}
	return nil
}

// Get returns a setting as text: "on" or "off" for toggles. Unknown IDs give "".
func (o Options) Get(id string) string {
	switch p := o.field(id).(type) {
	case *string:
		return *p
	case *int:
		return strconv.Itoa(*p)
	case *bool:
		if *p {
			return "on"
		}
		return "off"
	}
	return ""
}

// Set changes one setting. On error o is unchanged.
func (o *Options) Set(id, value string) error {
	spec, ok := Find(id)
	if !ok {
		return fmt.Errorf("unknown option %q", id)
	}
	switch p := o.field(id).(type) {
	case *string:
		for _, c := range spec.Choices {
			if c.Value == value {
				*p = value
				return nil
			}
		}
		return fmt.Errorf("%s: pick one of the listed choices", spec.Title)
	case *bool:
		switch value {
		case "on":
			*p = true
		case "off":
			*p = false
		default:
			return fmt.Errorf("%s: use on or off", spec.Title)
		}
		return nil
	case *int:
		n, ok := parseDigits(value)
		if !ok || n < spec.Min || n > spec.Max {
			return fmt.Errorf("%s: enter a whole number from %d to %d", spec.Title, spec.Min, spec.Max)
		}
		*p = n
		return nil
	}
	return fmt.Errorf("unknown option %q", id)
}

// parseDigits accepts 1 to 5 ASCII digits and nothing else.
func parseDigits(s string) (int, bool) {
	if len(s) == 0 || len(s) > 5 {
		return 0, false
	}
	n := 0
	for _, c := range []byte(s) {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}

// Normalized replaces every invalid value with its default and lists the IDs it replaced.
func (o Options) Normalized() (fixed Options, badIDs []string) {
	fixed = o
	def := Default()
	for _, s := range specs {
		if err := fixed.Set(s.ID, fixed.Get(s.ID)); err == nil {
			continue
		}
		badIDs = append(badIDs, s.ID)
		// The defaults are always valid; a test checks this.
		_ = fixed.Set(s.ID, def.Get(s.ID))
	}
	return fixed, badIDs
}

// SingleLineLook switches to one moving line and word highlight.
func SingleLineLook(o Options) Options {
	o.LineMode, o.Highlight = "tape_letter", "word"
	return o
}

// DefaultLook puts back the two settings that SingleLineLook changes.
func DefaultLook(o Options) Options {
	d := Default()
	o.LineMode, o.Highlight = d.LineMode, d.Highlight
	return o
}
