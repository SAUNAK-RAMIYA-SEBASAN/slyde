// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package screens

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// Terminals without bracketed paste send pasted text as keys, hidden characters included.
func TestKeysWithHiddenCharacters(t *testing.T) {
	settings := newTestSettings()
	goTo(t, settings, "words")
	for name, s := range map[string]Screen{"palette": newTestPalette(), "settings": settings} {
		before := s.Frame().Content
		s.Update(tea.KeyPressMsg{Code: '\u202e', Text: "\u202e"})
		if s.Frame().Content != before {
			t.Errorf("%s: a hidden character changed the screen", name)
		}
		s.Update(tea.KeyPressMsg{Code: tea.KeyExtended, Text: "1\u202e2"})
		got := s.Frame().Content
		if strings.ContainsRune(got, '\u202e') || !strings.Contains(got, "12") {
			t.Errorf("%s: got %q", name, got)
		}
	}
}
