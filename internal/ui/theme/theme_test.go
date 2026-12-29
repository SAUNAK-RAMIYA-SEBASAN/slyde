// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package theme

import (
	"reflect"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
)

func TestIconsAreOneCell(t *testing.T) {
	for _, set := range []string{"unicode", "nerd"} {
		v := reflect.ValueOf(New(set, "cyan", true).Icons)
		for i := range v.NumField() {
			if w := lipgloss.Width(v.Field(i).String()); w != 1 {
				t.Errorf("%s %s is %d cells wide", set, v.Type().Field(i).Name, w)
			}
		}
	}
}

func TestHit(t *testing.T) {
	z := []ui.Zone{{X: 0, Y: 0, W: 10, H: 3, Action: ui.Action{ID: "under"}}, {X: 2, Y: 1, W: 2, H: 1, Action: ui.Action{ID: "over"}}}
	for _, c := range []struct {
		x, y int
		id   string
		ok   bool
	}{{2, 1, "over", true}, {4, 1, "under", true}, {9, 2, "under", true}, {10, 0, "", false}, {0, 3, "", false}, {-1, 0, "", false}} {
		if a, ok := ui.Hit(z, c.x, c.y); a.ID != c.id || ok != c.ok {
			t.Errorf("Hit(%d,%d) = %v %v", c.x, c.y, a, ok)
		}
	}
}

// Whatever the main colour is, styles that mean different things must look different.
func TestColoursStayApart(t *testing.T) {
	seen := map[string]bool{}
	for _, main := range []string{"cyan", "blue", "magenta", "green", "yellow"} {
		th := New("unicode", main, true)
		colours := map[any]string{}
		for name, s := range map[string]lipgloss.Style{
			"main": th.Main, "accent": th.Accent, "good": th.Good, "cool": th.Cool, "special": th.Special, "error": th.Error, "sub": th.Sub,
		} {
			if other, taken := colours[s.GetForeground()]; taken {
				t.Errorf("main colour %s: %s and %s look the same", main, name, other)
			}
			colours[s.GetForeground()] = name
		}
		seen[th.Main.Render("x")] = true
	}
	if len(seen) != 5 {
		t.Errorf("5 main colours give %d looks", len(seen))
	}
}

func TestDots(t *testing.T) {
	th := New("unicode", "blue", true)
	if len(th.Dots) != 6 || len(New("unicode", "blue", false).Dots) != 0 {
		t.Error("want six dots, and none without colour")
	}
	spec, _ := options.Find("colour")
	if th.DotFor("nope") != "" || th.DotFor("") != "" {
		t.Error("an unknown name has a dot")
	}
	seen := map[string]bool{"": true}
	for _, c := range spec.Choices {
		dot := th.DotFor(c.Value)
		if seen[dot] {
			t.Errorf("%s has no dot of its own", c.Value)
		}
		seen[dot] = true
		if dot != New("unicode", c.Value, true).Main.Render("●") {
			t.Errorf("the dot of %s is not the main colour it stands for", c.Value)
		}
	}
}
