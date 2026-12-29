// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package screens

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/exp/teatest/v2"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
)

// host is the smallest app that can show a screen, so commands and huh's own messages really run.
type host struct {
	s       Screen
	actions []ui.Action
}

func (h *host) Init() tea.Cmd { return h.s.Init() }

func (h *host) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		h.s.SetSize(size.Width, size.Height)
	}
	a, cmd := h.s.Update(msg)
	h.actions = append(h.actions, a...)
	for _, x := range a {
		if x.Kind == ui.Close {
			return h, tea.Quit
		}
	}
	return h, cmd
}

func (h *host) View() tea.View {
	f := h.s.Frame()
	v := tea.NewView(f.Content)
	v.Cursor = f.Cursor
	return v
}

func TestScreensInARealLoop(t *testing.T) {
	for _, c := range []struct {
		name string
		s    Screen
		keys []string
		want []ui.Action
	}{
		{"settings", NewSettings(options.Default(), testTheme()), []string{"right", "down", "0", "tab", "tab", "tab", "down", "right", "esc"}, []ui.Action{
			{Kind: ui.Set, ID: "mode", Value: "words"}, {Kind: ui.Set, ID: "time", Value: "300"},
			{Kind: ui.Set, ID: "typed_effect", Value: "hide"}, closeAction}},
		{"palette", NewPalette(options.Default(), testTheme()), []string{"b", "l", "i", "n", "d", "enter"}, []ui.Action{
			closeAction, {Kind: ui.Set, ID: "blind", Value: "on"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			tm := teatest.NewTestModel(t, &host{s: c.s}, teatest.WithInitialTermSize(80, 24))
			for _, k := range c.keys {
				tm.Send(press(k))
			}
			final := tm.FinalModel(t, teatest.WithFinalTimeout(20*time.Second))
			wantActions(t, final.(*host).actions, c.want...)
		})
	}
}
