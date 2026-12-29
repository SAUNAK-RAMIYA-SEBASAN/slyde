// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package typing

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/engine"
)

const (
	fadeTime    = 120 * time.Millisecond
	maxHeldTime = time.Second // releases can get lost

	keymapHeight = 4
	spaceBar     = 15
)

var keymapRows = map[string][3]string{
	"qwerty":  {"qwertyuiop[]", "asdfghjkl;'", "zxcvbnm,./"},
	"dvorak":  {"',.pyfgcrl/=", "aoeuidhtns-", ";qjkxbmwvz"},
	"colemak": {"qwfpgjluy;[]", "arstdhneio'", "zxcvbkm,./"},
}

// litKey is a key that was pressed and has not gone out yet.
type litKey struct {
	char  rune // what the keymap calls it
	wrong bool
	until time.Time
}

// baseKey undoes Shift, so 'A' and ':' give the key they are on.
func baseKey(r rune) rune {
	const shifted, plain = `<>?:"{}_+`, `,./;'[]-=`
	if i := strings.IndexRune(shifted, r); i >= 0 {
		return rune(plain[i])
	}
	return unicode.ToLower(r)
}

// Press lights the key. The caller has already given it to the engine.
func (m *Model) Press(k tea.Key, outcome engine.Outcome, now time.Time) {
	if k.Text == "" {
		return // a shortcut, not a character
	}
	for id, l := range m.lit {
		if !now.Before(l.until) {
			delete(m.lit, id)
		}
	}
	char, _ := utf8.DecodeRuneInString(k.Text)
	hold := fadeTime
	if m.releases {
		hold = maxHeldTime
	}
	m.lit[keyID(k)] = litKey{char: baseKey(char), wrong: outcome == engine.Wrong, until: now.Add(hold)}
}

// Release puts the key out. From now on lit keys wait for their release.
func (m *Model) Release(k tea.Key) {
	m.releases = true
	delete(m.lit, keyID(k))
}

// keyID matches a release to its press. Shift may be up by then, so the text cannot be used.
func keyID(k tea.Key) rune {
	if k.Code == 0 || k.Code == tea.KeyExtended {
		r, _ := utf8.DecodeRuneInString(k.Text)
		return baseKey(r)
	}
	return baseKey(k.Code)
}

// NextFade returns how long until the next lit key goes out.
func (m *Model) NextFade(now time.Time) (time.Duration, bool) {
	if m.o.Keymap != "react" {
		return 0, false
	}
	next, found := time.Duration(0), false
	for _, l := range m.lit {
		if d := l.until.Sub(now); d > 0 && (!found || d < next) {
			next, found = d, true
		}
	}
	return next, found
}

func (m *Model) drawKeymap(s *scene, y int) {
	lit := m.litStyles(s)
	pitch := 3
	if s.w < 40 {
		pitch = 2
	}
	rows := keymapRows[m.o.KeymapLayout]
	width := len(rows[0]) * pitch
	if pitch < 3 {
		width-- // the last key has no gap after it
	}
	left := (s.w - width) / 2
	for i, row := range rows {
		x := left
		if m.o.KeymapStyle == "staggered" {
			x += i
		}
		for _, key := range row {
			m.drawKey(x, y+i, key, pitch, lit)
			x += pitch
		}
	}
	bar, st := '─', stKey
	if l, ok := lit[' ']; ok {
		bar, st = ' ', l
	}
	for i := range spaceBar {
		m.c.put((s.w-spaceBar)/2+i, y+3, bar, 1, st)
	}
}

func (m *Model) drawKey(x, y int, key rune, pitch int, lit map[rune]style) {
	st, on := lit[key]
	if !on {
		st = stKey
	}
	label := key
	switch {
	case m.o.KeymapLegend == "upper":
		label = unicode.ToUpper(key)
	case m.o.KeymapLegend == "blank" && on:
		label = ' '
	case m.o.KeymapLegend == "blank":
		label = placeholder // an empty key still needs to be seen
	}
	if pitch < 3 {
		m.c.put(x, y, label, 1, st)
		return
	}
	if on {
		m.c.put(x, y, ' ', 1, st)
		m.c.put(x+2, y, ' ', 1, st)
	}
	m.c.put(x+1, y, label, 1, st)
}

// litStyles says which keys are not resting, and how to draw them.
func (m *Model) litStyles(s *scene) map[rune]style {
	out := map[rune]style{}
	switch m.o.Keymap {
	case "react":
		for _, l := range m.lit {
			if !s.now.Before(l.until) {
				continue
			}
			if l.wrong && !m.o.Blind {
				out[l.char] = stKeyWrong
			} else if out[l.char] != stKeyWrong {
				out[l.char] = stKeyDown
			}
		}
	case "next":
		if r, ok := m.nextKey(s); ok {
			out[baseKey(r)] = stKeyNext
		}
	}
	return out
}

// nextKey is the character the test needs now.
func (m *Model) nextKey(s *scene) (rune, bool) {
	if s.count == 0 || s.state == engine.Finished {
		return 0, false
	}
	w := s.e.Word(s.cur)
	if len(w.Typed) < len(w.Target) {
		return w.Target[len(w.Typed)], true
	}
	// With stop on error, a wrong word needs deleting first, and that key is not on the keymap.
	if m.o.StopOnError != "off" && !m.o.Blind && string(w.Typed) != string(w.Target) {
		return 0, false
	}
	return ' ', true
}
