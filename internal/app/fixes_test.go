// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package app

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/engine"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/source"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/store"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
)

func ctrl(r rune) tea.KeyPressMsg { return tea.KeyPressMsg{Code: r, Mod: tea.ModCtrl} }

func openPages(r *rig) string {
	var ids []string
	for _, p := range r.pages {
		ids = append(ids, p.id)
	}
	return strings.Join(ids, " ")
}

// WezTerm on Windows reports no releases: a held key is only a row of presses.
func TestHeldKeyWithoutReleases(t *testing.T) {
	const ms = time.Millisecond
	for name, c := range map[string]struct {
		gaps []time.Duration
		want string
	}{
		"held":                 {[]time.Duration{500 * ms, 33 * ms, 33 * ms, 34 * ms, 31 * ms}, "aa"},
		"held, slow repeat":    {[]time.Duration{400 * ms, 90 * ms, 90 * ms, 90 * ms}, "aa"},
		"fast double letter":   {[]time.Duration{40 * ms}, "aa"},
		"tapped three times":   {[]time.Duration{110 * ms, 110 * ms}, "aaa"},
		"three in a burst":     {[]time.Duration{0, 0}, "aaa"},
		"burst after a pause":  {[]time.Duration{300 * ms, 0, 1 * ms, 0}, "aaaaa"},
		"held, then tapped":    {[]time.Duration{500 * ms, 33 * ms, 33 * ms, 200 * ms}, "aaa"},
		"releases made up too": {[]time.Duration{500 * ms, 33 * ms, 33 * ms}, "aa"},
	} {
		r := newRig(t, nil, &source.Text{Name: "x", Words: []string{"aaaaaaaaaa"}})
		r.keys("a")
		for _, gap := range c.gaps {
			if name == "releases made up too" {
				r.send(tea.KeyReleaseMsg{Code: 'a'})
			}
			r.clock = r.clock.Add(gap)
			r.keys("a")
		}
		if got := string(r.eng.Word(0).Typed); got != c.want {
			t.Errorf("%s: typed %q, want %q", name, got, c.want)
		}
	}

	r := newRig(t, nil, &source.Text{Name: "x", Words: []string{"aabaa"}})
	r.keys("a", "a", "b", "a", "a") // all in the same instant, as after a stall
	if got := string(r.eng.Word(0).Typed); got != "aabaa" {
		t.Errorf("letters that arrived together: typed %q", got)
	}
}

// A key that never reports its release is judged by its rhythm alone, whatever others do.
func TestHeldKeyRulesForgetOtherKeys(t *testing.T) {
	const ms = time.Millisecond
	own := func() *rig { return newRig(t, nil, &source.Text{Name: "x", Words: []string{"aaaaaaaaaa"}}) }
	typed := func(r *rig) int { return len(r.eng.Word(0).Typed) }

	r := own()
	r.keys("b")
	r.send(tea.KeyReleaseMsg{Code: 'b'})
	r.keys("a")
	r.clock = r.clock.Add(150 * ms)
	r.keys("a")
	if typed(r) != 3 {
		t.Errorf("another key's release cost a double letter: %d of 3", typed(r))
	}

	for name, between := range map[string]func(*rig){
		"backspace":  func(r *rig) { r.keys("backspace") },
		"focus loss": func(r *rig) { r.send(tea.BlurMsg{}); r.send(tea.FocusMsg{}) },
	} {
		r := own()
		r.keys("a")
		r.clock = r.clock.Add(300 * ms)
		r.keys("a")
		between(r)
		n := typed(r)
		for range 2 {
			r.clock = r.clock.Add(50 * ms)
			r.keys("a")
		}
		if typed(r) != n+2 {
			t.Errorf("after %s: %d of 2 letters arrived", name, typed(r)-n)
		}
	}
}

// The bests page can be opened before the save it should show is done.
func TestBestsPageCatchesUp(t *testing.T) {
	r := newRig(t, words10, nil)
	r.do(ui.Action{Kind: ui.Open, ID: "bests"})
	r.wantScreen("no personal bests yet")
	if _, _, err := r.store.Submit("words-25", store.Best{WPM: 77, Raw: 80, Accuracy: 98, Consistency: 90, At: r.clock}); err != nil {
		t.Fatal(err)
	}
	r.send(bestMsg{test: -1})
	r.wantScreen("words 25", "77")
}

func TestShortcuts(t *testing.T) {
	r := newRig(t, words10, nil)
	r.keys(r.firstLetter())
	r.send(ctrl('g'))
	if openPages(r) != "help" || r.eng.State() != engine.Idle {
		t.Fatalf("ctrl+g in a test: pages %q, state %v", openPages(r), r.eng.State())
	}
	help := r.page()
	r.send(ctrl('g'))
	if openPages(r) != "help" || r.page() != help {
		t.Error("ctrl+g on the help page did something")
	}
	r.send(ctrl('s'))
	r.send(ctrl('t'))
	if openPages(r) != "bests" {
		t.Errorf("pages pile up: %q", openPages(r))
	}
	r.wantScreen("no personal bests yet")
	r.keys("esc")
	if r.page() != nil {
		t.Error("esc did not go back to the test")
	}

	r.keys("esc")
	r.send(ctrl('s'))
	if r.palette != nil || openPages(r) != "settings" {
		t.Errorf("ctrl+s over the palette: palette %v, pages %q", r.palette != nil, openPages(r))
	}
	r.keys("esc")

	r.typeWords(10)
	if err := r.saver.finish(saveWait); err != nil { // the best is saved in the background
		t.Fatal(err)
	}
	r.send(ctrl('s'))
	r.send(ctrl('t'))
	if openPages(r) != "results bests" {
		t.Errorf("from the results: %q", openPages(r))
	}
	r.wantScreen("words 10")
	r.keys("esc")
	if openPages(r) != "results" {
		t.Errorf("esc did not go back to the results: %q", openPages(r))
	}

	r.send(tea.WindowSizeMsg{Width: 20, Height: 4})
	r.send(ctrl('g'))
	if openPages(r) != "results" {
		t.Error("a page opened behind the tiny window message")
	}
}

func (r *rig) firstLetter() string { return string(r.eng.Word(0).Target[0]) }

func TestMainColourChangesAtOnce(t *testing.T) {
	r := newRig(t, nil, nil)
	before := r.View().Content
	o := r.opts
	if err := o.Set("colour", "magenta"); err != nil {
		t.Fatal(err)
	}
	r.setOptions(o)
	if r.View().Content == before {
		t.Error("the picture did not change")
	}
}

// Only the last size change of a burst redraws everything.
func TestRedrawAfterResize(t *testing.T) {
	r := newRig(t, nil, nil)
	r.send(tea.WindowSizeMsg{Width: 90, Height: 30})
	first := r.sizeID
	r.send(tea.WindowSizeMsg{Width: 80, Height: 30})
	if cmd := r.send(redrawMsg{first}); cmd != nil {
		t.Error("an old size change redrew the screen")
	}
	cmd := r.send(redrawMsg{r.sizeID})
	if cmd == nil || reflect.TypeOf(cmd()) != reflect.TypeOf(tea.ClearScreen()) {
		t.Error("the last size change did not redraw the screen")
	}
}

func TestWatchSizeFindsALostChange(t *testing.T) {
	r := newRig(t, nil, nil)
	r.send(tea.WindowSizeMsg{Width: 90, Height: 30})
	sizes := []func() (int, int, error){
		func() (int, int, error) { return 90, 30, nil },
		func() (int, int, error) { return 0, 0, nil },
		func() (int, int, error) { return 100, 40, errors.New("no console") },
		func() (int, int, error) { return 120, 40, nil },
		func() (int, int, error) { return 120, 40, nil },
	}
	stop, asked := make(chan struct{}), 0
	var got []tea.Msg
	watchSize(stop, time.Millisecond, func() (int, int, error) {
		if asked == len(sizes) { // the ticker can win over stop once more
			return 0, 0, nil
		}
		size := sizes[asked]
		if asked++; asked == len(sizes) {
			close(stop)
		}
		return size()
	}, r.drawn.Load, func(m tea.Msg) {
		got = append(got, m)
		r.send(m)
	})
	if len(got) != 1 || got[0] != (tea.WindowSizeMsg{Width: 120, Height: 40}) {
		t.Errorf("sent %v", got)
	}
}

func TestShortVersion(t *testing.T) {
	for full, want := range map[string]string{
		"dev": "dev", "v1.2.0": "v1.2.0", "1.0.0": "1.0.0", "v1.0.0-rc.1": "v1.0.0-rc.1", "v1.2.0+dirty": "dev",
		"v0.0.0-20261229121617-292938939f1d": "dev", "v1.2.1-0.20261229121617-292938939f1d+dirty": "dev",
	} {
		if got := shortVersion(full); got != want {
			t.Errorf("%s: %q, want %q", full, got, want)
		}
	}
	r := newRig(t, nil, nil)
	r.version = "v1.2.0"
	r.send(ctrl('g'))
	r.wantScreen("slyde v1.2.0", "gpl-3.0")
}
