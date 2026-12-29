// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/engine"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/errlog"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/source"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/store"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
)

type fakeSounds struct{ clicks, errors int }

func (f *fakeSounds) Click()               { f.clicks++ }
func (f *fakeSounds) Error()               { f.errors++ }
func (f *fakeSounds) Set(_, _ bool, _ int) {}
func (f *fakeSounds) Err() error           { return nil }

type rig struct {
	*model
	t     *testing.T
	clock time.Time
	snd   *fakeSounds
	dir   string
}

func newRig(t *testing.T, change func(*options.Options), text *source.Text) *rig {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	o := options.Default()
	if change != nil {
		change(&o)
	}
	r := &rig{t: t, clock: time.Unix(1000, 0), snd: &fakeSounds{}, dir: dir}
	lg := errlog.Open(dir)
	sv := newSaver(func(op string, err error) { lg.Error(op, err) })
	t.Cleanup(func() { _ = sv.finish(saveWait); lg.Close() })
	r.model = newModel(o, st, lg, r.snd, sv, text)
	r.now = func() time.Time { return r.clock }
	r.send(tea.WindowSizeMsg{Width: 100, Height: 30})
	return r
}

// send gives the app a message and checks that it can still draw.
func (r *rig) send(msg tea.Msg) tea.Cmd {
	r.t.Helper()
	_, cmd := r.Update(msg)
	r.draw()
	return cmd
}

func (r *rig) draw() string {
	r.t.Helper()
	v := r.View()
	if r.crashed {
		log, _ := os.ReadFile(filepath.Join(r.dir, "slyde.log"))
		r.t.Fatalf("crashed: %s", log)
	}
	if r.width > 0 && r.height > 0 {
		if w, h := lipgloss.Width(v.Content), lipgloss.Height(v.Content); w > r.width || w < r.width && r.palette == nil || h != r.height {
			// Behind the palette, Lip Gloss leaves out blanks at the end of lines.
			r.t.Fatalf("picture is %dx%d in a %dx%d window", w, h, r.width, r.height)
		}
	}
	if c := v.Cursor; c != nil && (c.X < 0 || c.Y < 0 || c.X >= r.width || c.Y >= r.height) {
		r.t.Fatalf("cursor at %d,%d is outside", c.X, c.Y)
	}
	return ansi.Strip(v.Content)
}

func (r *rig) keys(names ...string) {
	r.t.Helper()
	for _, n := range names {
		r.send(keyPress(n))
	}
}

func keyPress(n string) tea.KeyPressMsg {
	special := map[string]tea.KeyPressMsg{
		"enter": {Code: tea.KeyEnter}, "esc": {Code: tea.KeyEscape}, "tab": {Code: tea.KeyTab},
		"backspace": {Code: tea.KeyBackspace}, "up": {Code: tea.KeyUp}, "right": {Code: tea.KeyRight}, "down": {Code: tea.KeyDown},
		"ctrl+c": {Code: 'c', Mod: tea.ModCtrl}, "ctrl+w": {Code: 'w', Mod: tea.ModCtrl},
		"ctrl+r": {Code: 'r', Mod: tea.ModCtrl}, "space": {Code: tea.KeySpace, Text: " "},
		"ctrl+backspace": {Code: tea.KeyBackspace, Mod: tea.ModCtrl},
	}
	if k, ok := special[n]; ok {
		return k
	}
	r := []rune(n)[0]
	return tea.KeyPressMsg{Code: r, Text: n}
}

// typeWords types the next n words of the test correctly, with 100 ms between keys.
func (r *rig) typeWords(n int) {
	r.t.Helper()
	for i := 0; i < n && r.eng.State() != engine.Finished; i++ {
		for _, c := range string(r.eng.Word(r.eng.Current()).Target) {
			r.clock = r.clock.Add(100 * time.Millisecond)
			r.keys(string(c))
		}
		if r.eng.State() != engine.Finished {
			r.clock = r.clock.Add(100 * time.Millisecond)
			r.keys("space")
		}
	}
}

func (r *rig) wantScreen(parts ...string) {
	r.t.Helper()
	got := r.draw()
	for _, p := range parts {
		if !strings.Contains(got, p) {
			r.t.Errorf("screen has no %q:\n%s", p, got)
		}
	}
}

func words10(o *options.Options) { o.Mode, o.Words = "words", 10 }

func TestWordsTestToResultsAndBest(t *testing.T) {
	r := newRig(t, words10, nil)
	r.typeWords(10)
	if r.page() == nil {
		t.Fatal("no results page after the last word")
	}
	r.wantScreen("wpm", "acc", "words 10", "personal best")
	if err := r.saver.finish(saveWait); err != nil {
		t.Fatal(err)
	}
	again, _ := store.Open(r.dir)
	if b, ok := again.Best("words-10"); !ok || b.WPM < 100 || b.Accuracy != 100 {
		t.Errorf("saved best: %+v %v", b, ok)
	}
	r.keys("enter")
	if r.page() != nil || r.eng.State() != engine.Idle {
		t.Error("enter on the results did not start a new test")
	}
}

func TestInvalidAndOwnTextAreNotSaved(t *testing.T) {
	own := &source.Text{Name: "notes.txt", Words: []string{"hello", "there"}}
	for name, r := range map[string]*rig{
		"own text": newRig(t, nil, own),
		"invalid":  newRig(t, words10, nil),
	} {
		if name == "invalid" {
			r.eng.Insert('x', r.clock)
			for range 10 { // ten wrong words
				r.keys("z")
				r.clock = r.clock.Add(time.Second)
				r.keys("space")
			}
			r.wantScreen("invalid")
		} else {
			r.typeWords(2)
			r.wantScreen("notes.txt")
		}
		if r.page() == nil {
			t.Fatalf("%s: not finished", name)
		}
		_ = r.saver.finish(saveWait)
		if _, err := os.Stat(filepath.Join(r.dir, "bests.json")); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s: a best was saved", name)
		}
	}
}

func TestTimedTestEndsOnTicks(t *testing.T) {
	r := newRig(t, func(o *options.Options) { o.Time = 10 }, nil)
	r.typeWords(3)
	old := tickMsg{r.test}
	r.keys("enter") // restart
	if r.eng.State() != engine.Idle {
		t.Fatal("enter did not restart")
	}
	r.typeWords(1)
	if cmd := r.send(old); cmd != nil || r.eng.State() != engine.Running {
		t.Error("a tick from the old test was used")
	}
	r.clock = r.clock.Add(9900 * time.Millisecond)
	r.send(tickMsg{r.test})
	if r.page() == nil || r.eng.Result().Duration != 10*time.Second {
		t.Errorf("not finished on time: %v", r.eng.Result().Duration)
	}
}

// Only one tick may be waiting at a time, or typing fast would pile them up.
func TestOneTickAtATime(t *testing.T) {
	r := newRig(t, nil, nil)
	if r.nextTick() != nil {
		t.Error("ticks before the test starts")
	}
	r.keys("a")
	if !r.ticking || r.nextTick() != nil {
		t.Error("a second tick was started")
	}
}

func TestSounds(t *testing.T) {
	r := newRig(t, words10, nil)
	first := string(r.eng.Word(0).Target[0])
	r.keys("space") // ignored, silent
	if *r.snd != (fakeSounds{}) {
		t.Errorf("a leading space made a sound: %+v", *r.snd)
	}
	r.keys(first, "backspace", "~")
	if *r.snd != (fakeSounds{clicks: 2, errors: 1}) {
		t.Errorf("sounds: %+v", *r.snd)
	}
	r.do(ui.Action{Kind: ui.Set, ID: "sound_error", Value: "off"})
	r.keys("~")
	if *r.snd != (fakeSounds{clicks: 3, errors: 1}) {
		t.Errorf("error sound off should click instead: %+v", *r.snd)
	}
}

func TestHeldKeys(t *testing.T) {
	typed := func(r *rig) int { return len(r.eng.Word(0).Typed) }
	press := tea.KeyPressMsg{Code: 'z', Text: "z"}
	release := tea.KeyReleaseMsg{Code: 'z', Text: "z"}

	r := newRig(t, nil, nil)
	r.send(press)
	r.send(release)
	r.send(press)
	for range 30 {
		r.clock = r.clock.Add(32 * time.Millisecond)
		r.send(press)
	}
	if typed(r) != 2 {
		t.Errorf("held key typed %d letters, want 2", typed(r))
	}
	r.send(tea.BlurMsg{})
	r.send(tea.FocusMsg{})
	r.send(press)
	if typed(r) != 3 {
		t.Error("losing focus should forget held keys")
	}
	// Shift is let go first, so the release has no capital.
	r.send(release)
	r.send(tea.KeyPressMsg{Code: 'z', ShiftedCode: 'Z', Text: "Z", Mod: tea.ModShift})
	r.send(release)
	r.send(press)
	if typed(r) != 5 {
		t.Errorf("shift: %d letters, want 5", typed(r))
	}

	r = newRig(t, nil, nil) // a terminal that never reports releases
	r.send(press)
	r.send(press)
	if typed(r) != 2 {
		t.Error("double letters were lost without release events")
	}
	r.send(tea.KeyPressMsg{Code: 'z', Text: "z", IsRepeat: true})
	if typed(r) != 2 {
		t.Error("a reported repeat was typed")
	}

	r = newRig(t, nil, nil)
	r.keys("a", "b", "c")
	r.released[tea.KeyBackspace] = true
	r.keys("backspace", "backspace")
	if typed(r) != 1 {
		t.Error("held backspace should repeat")
	}
}

func TestPaletteChangesOptionAndSaves(t *testing.T) {
	r := newRig(t, nil, nil)
	r.typeWords(1)
	r.keys("esc")
	if r.palette == nil || r.eng.State() != engine.Idle {
		t.Fatal("esc should open the palette and drop the running test")
	}
	r.wantScreen("restart")
	for _, c := range "single line" {
		if c == ' ' {
			r.keys("space")
			continue
		}
		r.keys(string(c))
	}
	r.keys("enter")
	if r.palette != nil || r.opts != options.SingleLineLook(options.Default()) {
		t.Errorf("look not applied: %+v", r.opts)
	}
	_ = r.saver.finish(saveWait)
	st, _ := store.Open(r.dir)
	if o, err := st.LoadOptions(); err != nil || o != r.opts {
		t.Errorf("saved %+v, %v", o, err)
	}
	r.keys("esc", "esc")
	if r.palette != nil {
		t.Error("esc should close the palette")
	}
}

func TestSettingsAndHelpOpenAndClose(t *testing.T) {
	r := newRig(t, nil, nil)
	for _, id := range []string{"settings", "help"} {
		r.do(ui.Action{Kind: ui.Open, ID: id})
		if r.page() == nil {
			t.Fatalf("%s did not open", id)
		}
		r.draw()
		r.keys("esc")
		if r.page() != nil {
			t.Errorf("esc did not close %s", id)
		}
	}
}

func TestClicks(t *testing.T) {
	r := newRig(t, nil, nil)
	click := func(want ui.Action) {
		t.Helper()
		for _, z := range r.frame().Zones {
			if z.Action == want {
				r.send(tea.MouseClickMsg{X: z.X, Y: z.Y, Button: tea.MouseLeft})
				return
			}
		}
		t.Fatalf("nothing on screen does %+v", want)
	}
	click(ui.Action{Kind: ui.Set, ID: "mode", Value: "words"})
	click(ui.Action{Kind: ui.Set, ID: "words", Value: "25"})
	if r.opts.Mode != "words" || r.eng.Len() != 25 {
		t.Errorf("mode %s with %d words", r.opts.Mode, r.eng.Len())
	}
	click(ui.Action{Kind: ui.Open, ID: "settings"})
	if r.page() == nil {
		t.Fatal("settings did not open")
	}
	r.keys("esc")

	// Every palette row must do something, wherever the box is.
	for i := 0; ; i++ {
		r.do(ui.Action{Kind: ui.Open, ID: "palette"})
		box := r.palette.Frame()
		if i >= len(box.Zones) {
			break
		}
		before := r.palette
		x, y := r.palettePosition(box.Content)
		z := box.Zones[i]
		_, cmd := r.Update(tea.MouseClickMsg{X: x + z.X, Y: y + z.Y, Button: tea.MouseLeft})
		r.draw()
		if r.palette == before && cmd == nil && r.palette.Frame().Content == box.Content {
			t.Errorf("palette zone %d did nothing", i)
		}
		r.pages, r.palette = nil, nil
	}
	r.send(tea.MouseClickMsg{X: 0, Y: 0, Button: tea.MouseLeft})
	if r.palette != nil {
		t.Error("a click beside the palette should close it")
	}
}

func TestOwnText(t *testing.T) {
	r := newRig(t, nil, &source.Text{Name: "a.txt", Words: []string{"one", "two"}})
	r.keys("o", "enter")
	if string(r.eng.Word(0).Target) != "one" || r.eng.State() != engine.Idle {
		t.Error("restart should begin the same text again")
	}
	r.do(ui.Action{Kind: ui.Set, ID: "blind", Value: "on"})
	if r.text == nil {
		t.Error("changing blind mode should keep the text")
	}
	r.do(ui.Action{Kind: ui.Set, ID: "mode", Value: "words"})
	if r.text != nil || r.eng.Len() != 50 {
		t.Error("picking a mode should leave the text")
	}
}

func TestRepeatGivesTheSameWords(t *testing.T) {
	r := newRig(t, words10, nil)
	all := func() (s string) {
		for i := range r.eng.Len() {
			s += string(r.eng.Word(i).Target) + " "
		}
		return s
	}
	before := all()
	r.typeWords(10)
	r.do(ui.Action{Kind: ui.Repeat})
	if all() != before {
		t.Error("repeat changed the words")
	}
	r.do(ui.Action{Kind: ui.Restart})
	if all() == before {
		t.Error("restart kept the words")
	}
}

func TestRestartKeys(t *testing.T) {
	for _, k := range []string{"enter", "tab", "ctrl+r"} {
		r := newRig(t, func(o *options.Options) { o.RestartKey = k }, nil)
		r.keys("a")
		n := r.test
		r.keys(k)
		if r.test != n+1 || r.eng.State() != engine.Idle {
			t.Errorf("%s did not restart", k)
		}
	}
}

func TestEveryWindowSize(t *testing.T) {
	r := newRig(t, words10, nil)
	open := map[string]func(){
		"typing":   func() {},
		"palette":  func() { r.do(ui.Action{Kind: ui.Open, ID: "palette"}) },
		"settings": func() { r.do(ui.Action{Kind: ui.Open, ID: "settings"}) },
		"help":     func() { r.do(ui.Action{Kind: ui.Open, ID: "help"}) },
		"results":  func() { r.typeWords(10) },
	}
	for _, show := range open {
		r.pages, r.palette = nil, nil
		r.newTest(1)
		r.send(tea.WindowSizeMsg{Width: 100, Height: 30})
		show()
		r.notices = []string{strings.Repeat("a long notice ", 10)}
		for _, w := range []int{0, 1, 29, 30, 41, 80, 200} {
			for _, h := range []int{0, 1, 5, 6, 9, 15, 24, 60} {
				r.send(tea.WindowSizeMsg{Width: w, Height: h})
				r.send(tea.MouseClickMsg{X: w / 2, Y: h, Button: tea.MouseLeft})
			}
		}
	}
}

func TestFailedSaveIsShownAndLogged(t *testing.T) {
	r := newRig(t, nil, nil)
	r.send(savedMsg{"settings", errors.New("disk full")})
	r.wantScreen("could not save settings")
	r.send(noticeMsg{r.noticeID})
	if len(r.notices) > 0 {
		t.Error("the notice stayed")
	}
}

func TestCrashIsLoggedAndQuits(t *testing.T) {
	r := newRig(t, nil, nil)
	r.typing = nil
	_, cmd := r.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if !r.crashed || cmd == nil {
		t.Fatal("the crash was not caught")
	}
	stopped := make(chan bool, 1)
	r.quit = func() { stopped <- true }
	r.width, r.height = 80, 24
	r.View()
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Error("a crash while drawing did not quit")
	}
	log, _ := os.ReadFile(r.log.Path())
	if !strings.Contains(string(log), "panic") {
		t.Errorf("log: %s", log)
	}
}

func TestSaverKeepsOrderAndSurvivesCrash(t *testing.T) {
	s := newSaver(func(string, error) {})
	var got []int
	var last <-chan error
	for i := range 50 {
		last = s.add("x", func() error { got = append(got, i); return nil })
	}
	<-last
	for i, v := range got {
		if i != v {
			t.Fatalf("order: %v", got)
		}
	}
	if err := <-s.add("x", func() error { panic("boom") }); err == nil {
		t.Error("the crash was not reported")
	}
	if err := s.finish(time.Second); err != nil {
		t.Error(err)
	}
	if err := <-s.add("x", func() error { return nil }); err == nil {
		t.Error("a save after the end was accepted")
	}
	slow := newSaver(func(string, error) {})
	slow.add("x", func() error { time.Sleep(200 * time.Millisecond); return nil })
	if slow.finish(10*time.Millisecond) == nil {
		t.Error("finish waited too long or lied")
	}
}

func TestParseArgs(t *testing.T) {
	for _, c := range []struct {
		args []string
		want request
		bad  bool
	}{
		{nil, request{}, false},
		{[]string{"-h"}, request{help: true}, false},
		{[]string{"--version"}, request{version: true}, false},
		{[]string{"a.txt"}, request{file: "a.txt"}, false},
		{[]string{"-"}, request{stdin: true}, false},
		{[]string{"--", "-h"}, request{file: "-h"}, false},
		{[]string{"--", "-"}, request{file: "-"}, false},
		{[]string{"a", "b"}, request{}, true},
		{[]string{"-", "b"}, request{}, true},
		{[]string{"--nope"}, request{}, true},
		{[]string{""}, request{}, true},
	} {
		got, err := parseArgs(c.args)
		if (err != nil) != c.bad || !c.bad && got != c.want {
			t.Errorf("%q: %+v %v", c.args, got, err)
		}
	}
}

func TestLoadText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(path, []byte("from file"), 0o600); err != nil {
		t.Fatal(err)
	}
	pipe := strings.NewReader("from pipe")
	if x, err := loadText(request{file: path}, pipe, false); err != nil || x.Words[1] != "file" {
		t.Errorf("a file should win over a pipe: %v %v", x, err)
	}
	if x, err := loadText(request{}, pipe, false); err != nil || x.Words[1] != "pipe" {
		t.Errorf("pipe: %v %v", x, err)
	}
	if x, err := loadText(request{}, nil, true); x != nil || err != nil {
		t.Errorf("normal start: %v %v", x, err)
	}
	if _, err := loadText(request{stdin: true}, nil, true); err == nil {
		t.Error("- with nothing piped in should fail, not wait")
	}
}

func BenchmarkKeyPress(b *testing.B) {
	st, _ := store.Open("")
	m := newModel(options.Default(), st, errlog.Open(""), &fakeSounds{}, newSaver(func(string, error) {}), nil)
	m.Update(tea.WindowSizeMsg{Width: 200, Height: 50})
	a, del := tea.KeyPressMsg{Code: 'a', Text: "a"}, tea.KeyPressMsg{Code: tea.KeyBackspace}
	for i := 0; b.Loop(); i++ {
		if i%2 == 0 {
			m.Update(a)
		} else {
			m.Update(del)
		}
		_ = m.View()
	}
}

// logged waits for the saves and returns the log.
func (r *rig) logged() string {
	_ = r.saver.finish(saveWait)
	log, _ := os.ReadFile(filepath.Join(r.dir, "slyde.log"))
	return string(log)
}

func TestOwnTextIsNeverABest(t *testing.T) {
	r := newRig(t, nil, &source.Text{Name: "a.txt", Words: []string{"hello", "there", "you"}})
	r.do(ui.Action{Kind: ui.Set, ID: "time", Value: r.opts.Get("time")}) // the value it already has
	if r.text != nil || r.eng.Len() < 10 {
		t.Fatal("picking the current time should still leave the text")
	}
}

func TestShiftedSymbolTwice(t *testing.T) {
	press := tea.KeyPressMsg{Code: '"', Text: "\""}
	for name, release := range map[string]tea.KeyReleaseMsg{
		"shift let go last":  {Code: '\'', ShiftedCode: '"', Mod: tea.ModShift},
		"shift let go first": {Code: '\''},
	} {
		r := newRig(t, nil, nil)
		for range 3 {
			r.send(press)
			r.send(release)
		}
		if n := len(r.eng.Word(0).Typed); n != 3 {
			t.Errorf("%s: %d of 3 quotes arrived", name, n)
		}
	}
}

func TestInputMethodTextIsNotARepeat(t *testing.T) {
	r := newRig(t, nil, nil)
	r.released[tea.KeyExtended] = true
	r.send(tea.KeyPressMsg{Code: tea.KeyExtended, Text: "ab"})
	r.send(tea.KeyPressMsg{Code: tea.KeyExtended, Text: "cd"})
	if n := len(r.eng.Word(0).Typed); n != 4 {
		t.Errorf("%d of 4 letters arrived", n)
	}
}

func TestSaveFailingWhileQuittingIsLogged(t *testing.T) {
	r := newRig(t, nil, nil)
	r.save("settings", func() error { time.Sleep(50 * time.Millisecond); return errors.New("disk full") })
	if log := r.logged(); !strings.Contains(log, "disk full") {
		t.Errorf("log: %q", log)
	}
}

func TestCrashInCommandIsLogged(t *testing.T) {
	boom := func() tea.Msg { panic("boom") }
	quiet := func() tea.Msg { return nil }
	for name, cmd := range map[string]tea.Cmd{
		"alone": boom, "batch": tea.Batch(quiet, boom), "sequence": tea.Sequence(quiet, boom),
		"nested": tea.Batch(quiet, tea.Sequence(quiet, tea.Batch(quiet, boom))),
	} {
		var crash tea.Msg
		for _, msg := range collect(guard(cmd)) {
			if _, ok := msg.(crashMsg); ok {
				crash = msg
			}
		}
		if crash == nil {
			t.Errorf("%s: the crash was not caught", name)
			continue
		}
		r := newRig(t, nil, nil)
		if _, quit := r.Update(crash); quit == nil || !r.crashed || !strings.Contains(r.logged(), "boom") {
			t.Errorf("%s: not logged", name)
		}
	}
}

func TestRepeatAfterChangingOptions(t *testing.T) {
	r := newRig(t, words10, nil)
	first := string(r.eng.Word(0).Target) + string(r.eng.Word(1).Target) + string(r.eng.Word(2).Target)
	r.typeWords(10)
	r.do(ui.Action{Kind: ui.Set, ID: "stop_on_error", Value: "word"})
	r.do(ui.Action{Kind: ui.Repeat})
	if got := string(r.eng.Word(0).Target) + string(r.eng.Word(1).Target) + string(r.eng.Word(2).Target); got != first {
		t.Errorf("repeat gave %q, want %q", got, first)
	}
}

func TestBestFromAnotherCopy(t *testing.T) {
	r := newRig(t, words10, nil)
	other, _ := store.Open(r.dir)
	if _, _, err := other.Submit("words-10", store.Best{WPM: 900, Accuracy: 100}); err != nil {
		t.Fatal(err)
	}
	r.typeWords(9)
	last := []rune(r.eng.Word(9).Target)
	for _, c := range last[:len(last)-1] {
		r.clock = r.clock.Add(100 * time.Millisecond)
		r.keys(string(c))
	}
	answers := r.send(keyPress(string(last[len(last)-1])))
	r.wantScreen("personal best") // this copy cannot know better yet
	r.keys("right")
	chosen := r.keyAction("enter")
	r.do(ui.Action{Kind: ui.Set, ID: "blind", Value: "on"}) // starts a new test underneath
	r.do(ui.Action{Kind: ui.Open, ID: "settings"})
	for _, msg := range collect(answers) {
		r.send(msg)
	}
	r.keys("esc")
	r.wantScreen("900")
	if strings.Contains(r.draw(), "new personal best") {
		t.Error("still shown as a best")
	}
	if got := r.keyAction("enter"); got != chosen || got.Kind == ui.Restart {
		t.Errorf("the chosen button moved from %+v to %+v", chosen, got)
	}
}

// keyAction asks the open page what a key would do, without doing it.
func (r *rig) keyAction(key string) ui.Action {
	r.t.Helper()
	actions, _ := r.page().Update(keyPress(key))
	if len(actions) != 1 {
		r.t.Fatalf("%s gave %+v", key, actions)
	}
	return actions[0]
}

// collect runs a command, and those inside it, and returns every message.
func collect(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	if v := reflect.ValueOf(msg); msg != nil && v.Kind() == reflect.Slice && v.Type().Elem() == cmdType {
		var all []tea.Msg
		for i := range v.Len() {
			all = append(all, collect(v.Index(i).Interface().(tea.Cmd))...)
		}
		return all
	}
	return []tea.Msg{msg}
}

func TestNoticesAtLaunch(t *testing.T) {
	long := &source.Text{Name: "a.txt", Words: []string{"one"}, Truncated: true}
	r := newRig(t, nil, long)
	r.greet(nil, fmt.Errorf("load: %w", store.ErrBadValues))
	r.send(tea.WindowSizeMsg{Width: minWidth, Height: 12})
	r.wantScreen("wrong settings were reset")
	if r.Init() == nil {
		t.Fatal("the notice would stay for ever")
	}
	r.do(ui.Action{Kind: ui.Open, ID: "palette"})
	r.wantScreen("╰", "╯") // the notice must not cover the edge of the box
	r.keys("esc")
	if r.send(noticeMsg{r.noticeID}) == nil {
		t.Error("the second notice would stay for ever")
	}
	r.wantScreen("using the first 5000 words")
	r.send(noticeMsg{r.noticeID})
	if len(r.notices) != 0 {
		t.Error("notices left over")
	}

	_ = r.saver.finish(saveWait)
	if _, err := os.Stat(filepath.Join(r.dir, "settings.json")); err != nil {
		t.Error("the repaired settings were not saved:", err)
	}
}

func TestLockedSettingsAreNotReplaced(t *testing.T) {
	r := newRig(t, nil, nil)
	r.greet(nil, errors.New("read settings: the file is locked"))
	r.wantScreen("saved file problem, see log")
	_ = r.saver.finish(saveWait)
	if _, err := os.Stat(filepath.Join(r.dir, "settings.json")); !errors.Is(err, os.ErrNotExist) {
		t.Error("defaults were saved over settings that could not be read")
	}
}

func TestTinyWindowMessageIsWhole(t *testing.T) {
	r := newRig(t, nil, nil)
	r.send(tea.WindowSizeMsg{Width: 10, Height: 8})
	r.wantScreen("make", "the", "window", "bigger")
}

func TestAnyKeyOrClickFocuses(t *testing.T) {
	r := newRig(t, nil, nil)
	for name, msg := range map[string]tea.Msg{
		"key":   keyPress("a"),
		"click": tea.MouseClickMsg{X: 0, Y: 0, Button: tea.MouseLeft},
	} {
		r.send(tea.BlurMsg{})
		r.wantScreen("press any key to focus")
		r.send(msg)
		if strings.Contains(r.draw(), "press any key to focus") {
			t.Errorf("a %s did not focus", name)
		}
	}
}

func TestFailedRepairIsShownAfterTheOthers(t *testing.T) {
	r := newRig(t, nil, &source.Text{Name: "a.txt", Words: []string{"one"}, Truncated: true})
	if err := os.Mkdir(filepath.Join(r.dir, "settings.json"), 0o700); err != nil { // so saving fails
		t.Fatal(err)
	}
	r.greet(nil, errors.Join(fmt.Errorf("x: %w", store.ErrBadValues), errors.New("bests damaged")))
	// Init also holds the six second timer of the message, so do not wait for that one.
	answers := make(chan tea.Msg, 2)
	for _, cmd := range r.Init()().(tea.BatchMsg) {
		go func() { answers <- cmd() }()
	}
	var failed tea.Msg
	select {
	case failed = <-answers:
	case <-time.After(2 * time.Second):
		t.Fatal("nothing waits for the repair")
	}
	for range 3 {
		r.send(failed)
	}
	want := []string{"wrong settings were reset", "saved file problem, see log", "using the first 5000 words", "could not save settings"}
	for _, w := range want {
		r.wantScreen(w)
		r.send(noticeMsg{r.noticeID})
	}
	if len(r.notices) != 0 {
		t.Errorf("left over: %q", r.notices)
	}
}
