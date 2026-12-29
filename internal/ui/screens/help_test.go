// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package screens

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
)

func newTestHelp() *help {
	h := NewHelp(options.Default(), "1.2.3", testTheme()).(*help)
	// Fixed paths, so the pictures are the same on every computer.
	h.settingsPath = `C:\Users\someone\AppData\Roaming\slyde\settings.json`
	h.logPath = `C:\Users\someone\AppData\Local\slyde\slyde.log`
	return h
}

func TestHelpPictures(t *testing.T) {
	for _, size := range sizes {
		h := newTestHelp()
		h.SetSize(size[0], size[1])
		f := h.Frame()
		checkFrame(t, f, size[0], size[1])
		golden(t, fmt.Sprintf("help-%dx%d", size[0], size[1]), f)
	}
}

func TestHelpScrollsToEverything(t *testing.T) {
	t.Parallel()
	for _, size := range append(sizes, [2]int{30, 6}) {
		h := newTestHelp()
		h.SetSize(size[0], size[1])
		seen := ansi.Strip(h.Frame().Content)
		for range 200 {
			keys(h, "down")
			seen += ansi.Strip(h.Frame().Content)
		}
		for _, s := range h.sections() {
			if !strings.Contains(seen, s.name) {
				t.Errorf("%v: %q never shown", size, s.name)
			}
		}
		if !strings.Contains(seen, "sound output") || strings.Contains(ansi.Strip(h.Frame().Content), "more below") {
			t.Errorf("%v: did not reach the end", size)
		}
		keys(h, "home")
		if h.scroll != 0 {
			t.Error("home should go to the top")
		}
		keys(h, "end", "pgdown")
		h.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
		end := h.scroll
		h.SetSize(200, 100) // everything fits now
		if h.scroll != 0 {
			t.Errorf("%v: still scrolled by %d of %d after growing", size, h.scroll, end)
		}
	}
}

func TestHelpKeysAndZone(t *testing.T) {
	o := options.Default()
	o.RestartKey = "ctrl+r"
	h := NewHelp(o, "1.2.3", testTheme())
	h.SetSize(80, 24)
	f := h.Frame()
	if !strings.Contains(ansi.Strip(f.Content), "ctrl+r") {
		t.Error("the chosen restart key should be shown")
	}
	if len(f.Zones) != 1 || textAt(f, f.Zones[0]) != "esc close" {
		t.Errorf("zones: %+v", f.Zones)
	}
	wantActions(t, keys(h, "esc"), closeAction)
}

func TestHelpPathsFollowSlydeHome(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SLYDE_HOME", dir)
	h := NewHelp(options.Default(), "1.2.3", testTheme()).(*help)
	if h.settingsPath != filepath.Join(dir, "settings.json") || h.logPath != filepath.Join(dir, "slyde.log") {
		t.Errorf("got %s and %s", h.settingsPath, h.logPath)
	}
}
