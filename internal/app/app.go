// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

// Package app joins every part of slyde into one program.
package app

import (
	"fmt"
	"math/rand/v2"
	"runtime/debug"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/engine"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/errlog"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/source"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/store"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui/screens"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui/theme"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/ui/typing"
	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/words"
)

const (
	minWidth, minHeight = 30, 6

	tickEvery  = 100 * time.Millisecond
	noticeTime = 6 * time.Second
	// A press this soon after the last one of a key that is still down is a repeat.
	// Windows waits at most one second before it repeats a held key.
	repeatWithin = 1100 * time.Millisecond
	// Terminals that report no releases still give a held key away by its rhythm: a pause
	// of at least 225 ms, then a repeat every 30 to 90 ms.
	holdPause    = 200 * time.Millisecond
	tooFastToTap = 100 * time.Millisecond
	// Faster than any keyboard repeats: these waited somewhere and arrived together, so
	// their timing says nothing.
	burst = 10 * time.Millisecond

	redrawAfter = 300 * time.Millisecond

	// The palette box is this tall when nothing is filtered out. Its top edge is worked
	// out from this, so it stays still while the list below it gets shorter.
	paletteHeight = 14
)

// sounds is the part of sound.Player that the app needs.
type sounds interface {
	Click()
	Error()
	Set(click, errorSound bool, volume int)
	Err() error
}

type (
	tickMsg   struct{ test int }
	fadeMsg   struct{}
	noticeMsg struct{ id int }
	redrawMsg struct{ id int }
	savedMsg  struct {
		what string
		err  error
	}
	// bestMsg says what the file on disk made of a finished test. Another copy of slyde
	// may have saved a better one since this copy started.
	bestMsg struct {
		test     int
		isBest   bool
		previous store.Best
		err      error
	}
	crashMsg struct {
		value any
		stack []byte
	}
)

// page is an open screen and the name that opens it.
type page struct {
	id string
	screens.Screen
}

// shortcuts open a page from anywhere.
var shortcuts = map[string]string{"ctrl+g": "help", "ctrl+s": "settings", "ctrl+t": "bests"}

// model is the whole app. There is one, and Bubble Tea is the only one to touch it.
type model struct {
	opts    options.Options
	theme   theme.Theme
	store   *store.Store
	log     *errlog.Log
	snd     sounds
	saver   *saver
	now     func() time.Time // replaced in tests
	version string           // shown on the help page
	quit    func()           // asks Bubble Tea to stop, from places that cannot return a command

	width, height int
	drawn         atomic.Uint64 // the same size, for watchSize to read
	sizeID        int           // counts size changes

	text *source.Text // the user's own text, or nil
	seed uint64
	eng  *engine.Engine
	test int // counts tests, so ticks from an old one can be told apart

	resultPage screens.Screen // the last results page
	resultTest int            // the test it belongs to
	resultSeed uint64         // the words it had, for "repeat"

	typing  *typing.Model
	pages   []page         // open pages, the last one on top; none means the typing screen
	palette screens.Screen // nil when closed

	ticking bool
	fading  bool

	held      map[rune]time.Time // letters that are down, and when they last arrived
	released  map[rune]bool      // letters whose release this terminal has reported before
	lastKey   rune               // the last letter pressed, or 0 after any other key
	lastPress time.Time
	paused    bool // the last letter came again after a pause, as a held key does

	notices  []string // short messages for the last row; the first one is showing
	noticeID int
	repair   tea.Cmd // saves repaired settings at launch, or nil
	crashed  bool
}

func newModel(o options.Options, st *store.Store, lg *errlog.Log, snd sounds, sv *saver, text *source.Text) *model {
	m := &model{
		opts:  o,
		theme: theme.New(o.Icons, o.Colour, true),
		store: st,
		log:   lg,
		snd:   snd,
		saver: sv,
		now:   time.Now,
		quit:  func() {},
		text:  text,
		held:  map[rune]time.Time{},

		released: map[rune]bool{},
	}
	m.typing = typing.New(o, m.theme)
	m.newTest(rand.Uint64())
	return m
}

// Init starts the timer that hides a notice shown at launch, and waits for the repair.
func (m *model) Init() tea.Cmd {
	return guard(tea.Batch(m.hideNotice(), m.repair))
}

// Update handles one event. A crash is logged and ends the program cleanly.
func (m *model) Update(msg tea.Msg) (next tea.Model, cmd tea.Cmd) {
	defer func() {
		if r := recover(); r != nil {
			m.crash(r, debug.Stack())
			next, cmd = m, tea.Quit
		}
	}()
	return m, guard(m.handle(msg))
}

// View draws the screen. A crash is logged and ends the program cleanly.
func (m *model) View() (v tea.View) {
	defer func() {
		if r := recover(); r != nil {
			m.crash(r, debug.Stack())
			v = tea.NewView("")
			v.AltScreen = true
			go m.quit()
		}
	}()
	return m.view()
}

func (m *model) crash(value any, stack []byte) {
	if !m.crashed {
		m.crashed = true
		m.log.Panic(value, stack)
	}
}

func (m *model) handle(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize(msg.Width, msg.Height)
		m.sizeID++
		id := m.sizeID
		return tea.Tick(redrawAfter, func(time.Time) tea.Msg { return redrawMsg{id} })
	case redrawMsg:
		// Terminals move the old picture around while they resize. Once it has settled,
		// draw everything again.
		if msg.id == m.sizeID {
			return tea.ClearScreen
		}
		return nil
	case tea.ColorProfileMsg:
		m.setTheme(theme.New(m.opts.Icons, m.opts.Colour, msg.Profile >= colorprofile.ANSI))
		return nil
	case tea.FocusMsg:
		m.typing.SetFocused(true)
	case tea.BlurMsg:
		clear(m.held)
		m.lastKey = 0
		m.typing.SetFocused(false)
	case tickMsg:
		return m.tick(msg)
	case fadeMsg:
		m.fading = false
		return m.fade()
	case noticeMsg:
		if msg.id != m.noticeID || len(m.notices) == 0 {
			return nil
		}
		m.notices = m.notices[1:]
		return m.hideNotice()
	case savedMsg:
		if msg.err == nil {
			return nil
		}
		return m.showNotice("could not save " + msg.what) // the saver has logged it
	case bestMsg:
		return m.checkBest(msg)
	case crashMsg:
		m.crash(msg.value, msg.stack)
		return tea.Quit
	case tea.KeyReleaseMsg:
		m.letGo(msg)
		m.typing.Release(msg.Key())
		return nil
	case tea.KeyPressMsg:
		return m.press(msg)
	case tea.MouseClickMsg:
		return m.click(msg)
	}
	// Everything else, such as pasted text, belongs to whatever is open.
	return m.pass(msg)
}

func (m *model) press(msg tea.KeyPressMsg) tea.Cmd {
	m.typing.SetFocused(true) // a key only comes with focus, even if no report of it did
	if msg.String() == "ctrl+c" {
		return tea.Quit
	}
	repeat := m.isRepeat(msg)
	if id, ok := shortcuts[msg.String()]; ok {
		if m.tooSmall() {
			return nil
		}
		m.palette = nil
		return m.open(id, "")
	}
	if m.top() != nil {
		return m.pass(msg)
	}
	switch msg.String() {
	case "esc":
		return m.open("palette", "")
	case m.opts.RestartKey:
		return m.restart()
	}
	if repeat {
		return nil
	}
	return m.typeKey(msg)
}

// isRepeat says whether a letter key is being held down, and remembers the press.
// Only letters count, because held backspace should keep deleting.
func (m *model) isRepeat(msg tea.KeyPressMsg) bool {
	if msg.Text == "" || msg.Code == tea.KeyExtended { // an input method uses one code for everything
		m.lastKey = 0
		return msg.Text != "" && msg.IsRepeat
	}
	now := m.now()
	gap := now.Sub(m.lastPress)
	if msg.Code != m.lastKey {
		m.paused = false
	} else if gap >= holdPause {
		m.paused = true
	}
	tooFast := m.paused && gap >= burst && gap < tooFastToTap
	m.lastKey, m.lastPress = msg.Code, now

	last, down := m.held[msg.Code]
	m.held[msg.Code] = now
	return msg.IsRepeat || tooFast || m.released[msg.Code] && down && now.Sub(last) < repeatWithin
}

// letGo forgets a key that was released. Some terminals call a shifted symbol " when it is
// pressed and ' when it is released. A release that fits nothing is such a key, so then
// everything is forgotten: better one extra letter than a lost one.
func (m *model) letGo(msg tea.KeyReleaseMsg) {
	m.released[msg.Code] = true
	m.released[msg.ShiftedCode] = true
	_, plain := m.held[msg.Code]
	_, shifted := m.held[msg.ShiftedCode]
	if !plain && !shifted {
		clear(m.held)
		return
	}
	delete(m.held, msg.Code)
	delete(m.held, msg.ShiftedCode)
}

// typeKey gives a key to the test.
func (m *model) typeKey(msg tea.KeyPressMsg) tea.Cmd {
	now := m.now()
	outcome := engine.Ignored
	switch msg.String() {
	case "backspace":
		outcome = m.eng.Backspace(now)
	case "ctrl+backspace", "alt+backspace", "ctrl+w", "ctrl+h":
		outcome = m.eng.DeleteWord(now)
	default:
		if msg.Text == "" {
			return nil
		}
		// Nearly always one character. An input method can send several at once.
		for _, r := range msg.Text {
			if o := m.eng.Insert(r, now); o != engine.Ignored {
				outcome = o
			}
		}
	}
	m.typing.Press(msg.Key(), outcome, now)
	m.play(outcome)
	if m.eng.State() == engine.Finished {
		return m.finish()
	}
	return tea.Batch(m.nextTick(), m.fade())
}

func (m *model) play(outcome engine.Outcome) {
	switch outcome {
	case engine.Correct, engine.Deleted:
		m.snd.Click()
	case engine.Wrong:
		if m.opts.SoundError {
			m.snd.Error()
		} else {
			m.snd.Click()
		}
	}
}

// tick moves the clock on. Ticks of an earlier test are ignored.
func (m *model) tick(msg tickMsg) tea.Cmd {
	if msg.test != m.test {
		return nil
	}
	m.ticking = false
	if m.eng.State() == engine.Running && m.eng.Tick(m.now()) == engine.Finished {
		return m.finish()
	}
	return m.nextTick()
}

// nextTick asks for one more tick while a test is running, and never for two at once.
func (m *model) nextTick() tea.Cmd {
	if m.ticking || m.eng.State() != engine.Running {
		return nil
	}
	m.ticking = true
	wait := tickEvery
	if m.eng.Live(m.now()).Total == 0 { // a timed test should end on time
		wait = min(wait, m.eng.Live(m.now()).Remaining)
	}
	test := m.test
	return tea.Tick(max(wait, time.Millisecond), func(time.Time) tea.Msg { return tickMsg{test} })
}

// fade asks to be woken when the next lit key goes out.
func (m *model) fade() tea.Cmd {
	if m.fading {
		return nil
	}
	wait, ok := m.typing.NextFade(m.now())
	if !ok {
		return nil
	}
	m.fading = true
	return tea.Tick(max(wait, 5*time.Millisecond), func(time.Time) tea.Msg { return fadeMsg{} })
}

// restart begins a new test. The user's own text starts again from the top.
func (m *model) restart() tea.Cmd {
	m.newTest(rand.Uint64())
	return nil
}

// newTest replaces the test. The same seed gives the same words.
func (m *model) newTest(seed uint64) {
	cfg := engine.Config{Stop: stopOnError(m.opts.StopOnError)}
	var src engine.WordSource
	name := ""
	switch {
	case m.text != nil:
		cfg.Mode, src, name = engine.ModeText, source.NewWords(*m.text), m.text.Name
	case m.opts.Mode == "words":
		cfg.Mode, cfg.Limit = engine.ModeWords, m.opts.Words
		src = m.words(seed, cfg.Limit)
	default:
		cfg.Mode, cfg.Limit = engine.ModeTime, m.opts.Time
		src = m.words(seed, 0)
	}
	eng, err := engine.New(cfg, src)
	if err != nil {
		// Options are always checked before they get here, so this is a bug.
		panic(fmt.Errorf("start a test: %w", err))
	}
	m.eng, m.seed = eng, seed
	m.test++
	m.ticking = false
	m.typing.SetTextName(name)
	m.typing.Reset()
}

func (m *model) words(seed uint64, total int) engine.WordSource {
	return words.New(words.Config{
		Punctuation: m.opts.Punctuation,
		Numbers:     m.opts.Numbers,
		Total:       total,
	}, seed)
}

func stopOnError(value string) engine.StopOnError {
	switch value {
	case "letter":
		return engine.StopLetter
	case "word":
		return engine.StopWord
	}
	return engine.StopOff
}

// finish shows the results and saves a new best.
func (m *model) finish() tea.Cmd {
	r := m.eng.Result()
	data := screens.ResultData{Result: r, Options: m.opts}
	var save tea.Cmd
	if r.Config.Mode == engine.ModeText {
		if m.text != nil {
			data.TextName = m.text.Name
		}
	} else {
		key := store.Key(m.opts.Mode, r.Config.Limit, m.opts.Punctuation, m.opts.Numbers)
		old, had := m.store.Best(key)
		data.BestWPM = old.WPM
		if r.Validity == engine.Valid {
			data.IsBest = !had || r.WPM > old.WPM || r.WPM == old.WPM && r.Accuracy > old.Accuracy
			best := store.Best{WPM: r.WPM, Raw: r.Raw, Accuracy: r.Accuracy, Consistency: r.Consistency, At: m.now()}
			save = m.saveBest(key, best)
		}
	}
	m.log.Error("sound", m.snd.Err())
	m.palette = nil
	m.pages = nil
	m.resultTest, m.resultSeed = m.test, m.seed
	m.resultPage = screens.NewResults(data, m.theme)
	return tea.Batch(save, m.push("results", m.resultPage))
}

// save runs fn in the background, after everything asked for before it.
func (m *model) save(what string, fn func() error) tea.Cmd {
	done := m.saver.add(what, fn)
	return func() tea.Msg { return savedMsg{what, <-done} }
}

func (m *model) saveBest(key string, best store.Best) tea.Cmd {
	msg := bestMsg{test: m.test}
	done := m.saver.add("your best", func() (err error) {
		msg.isBest, msg.previous, err = m.store.Submit(key, best)
		return err
	})
	return func() tea.Msg {
		msg.err = <-done
		return msg
	}
}

// checkBest corrects the results page when the saved file knew a better best.
func (m *model) checkBest(msg bestMsg) tea.Cmd {
	if n := len(m.pages); n > 0 && m.pages[n-1].id == "bests" {
		m.pages[n-1].Update(m.bestRows()) // it was opened before the save was done
	}
	if msg.err != nil {
		return m.showNotice("could not save your best")
	}
	if msg.test != m.resultTest {
		return nil // a newer test has finished since
	}
	_, cmd := m.resultPage.Update(screens.BestChecked{IsBest: msg.isBest, BestWPM: msg.previous.WPM})
	return cmd
}

// top is what gets the keys: the palette, a page, or nil for the typing screen.
func (m *model) top() screens.Screen {
	if m.palette != nil {
		return m.palette
	}
	return m.page()
}

func (m *model) page() screens.Screen {
	if len(m.pages) == 0 {
		return nil
	}
	return m.pages[len(m.pages)-1].Screen
}

func (m *model) push(id string, s screens.Screen) tea.Cmd {
	s.SetSize(m.width, m.height)
	m.pages = append(m.pages, page{id, s})
	return s.Init()
}

// pass gives a message to whatever is open and carries out what it asks for.
func (m *model) pass(msg tea.Msg) tea.Cmd {
	s := m.top()
	if s == nil {
		return nil
	}
	actions, cmd := s.Update(msg)
	return tea.Batch(append(m.doAll(actions), cmd)...)
}

func (m *model) doAll(actions []ui.Action) []tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(actions)+1)
	for _, a := range actions {
		cmds = append(cmds, m.do(a))
	}
	return cmds
}

func (m *model) do(a ui.Action) tea.Cmd {
	switch a.Kind {
	case ui.Close:
		if m.palette != nil {
			m.palette = nil
		} else if len(m.pages) > 0 {
			m.pages = m.pages[:len(m.pages)-1]
		}
	case ui.Set:
		o := m.opts
		if err := o.Set(a.ID, a.Value); err != nil {
			m.log.Error("change an option", err)
			return m.showNotice("that value is not allowed")
		}
		if m.text != nil && (a.ID == "mode" || a.ID == "time" || a.ID == "words") {
			// Picking a test type leaves the user's own text, even if it is the type
			// that was already set.
			m.text = nil
			m.newTest(rand.Uint64())
		}
		return m.setOptions(o)
	case ui.Look:
		if a.ID == "single" {
			return m.setOptions(options.SingleLineLook(m.opts))
		}
		return m.setOptions(options.DefaultLook(m.opts))
	case ui.Restart:
		m.pages, m.palette = nil, nil
		return m.restart()
	case ui.Repeat:
		m.pages, m.palette = nil, nil
		m.newTest(m.resultSeed)
	case ui.Open:
		return m.open(a.ID, a.Value)
	case ui.Quit:
		return tea.Quit
	}
	return nil
}

// open shows a screen. A running test is thrown away, so nobody can pause to think.
func (m *model) open(id, option string) tea.Cmd {
	if m.eng.State() == engine.Running {
		m.newTest(rand.Uint64())
	}
	if id != "palette" {
		return m.openPage(id)
	}
	if option != "" {
		m.palette = screens.NewPaletteAt(m.opts, option, m.theme)
	} else {
		m.palette = screens.NewPalette(m.opts, m.theme)
	}
	m.palette.SetSize(m.width, m.height)
	return m.palette.Init()
}

// openPage shows settings, help or the bests. They take each other's place, so esc always
// goes back to the test or its results.
func (m *model) openPage(id string) tea.Cmd {
	if len(m.pages) > 0 && m.pages[len(m.pages)-1].id == id {
		return nil
	}
	var s screens.Screen
	switch id {
	case "settings":
		s = screens.NewSettings(m.opts, m.theme)
	case "help":
		s = screens.NewHelp(m.opts, m.version, m.theme)
	case "bests":
		s = screens.NewBests(m.bestRows(), m.theme)
	default:
		return nil
	}
	m.pages = slices.DeleteFunc(m.pages, func(p page) bool { return p.id != "results" })
	return m.push(id, s)
}

func (m *model) bestRows() []screens.BestRow {
	var rows []screens.BestRow
	for _, e := range m.store.Bests() {
		rows = append(rows, screens.BestRow{
			Mode: e.Mode, Limit: e.Limit, Punctuation: e.Punctuation, Numbers: e.Numbers,
			WPM: e.WPM, Raw: e.Raw, Accuracy: e.Accuracy, Consistency: e.Consistency, At: e.At,
		})
	}
	return rows
}

// setOptions puts new settings to use at once and saves them.
func (m *model) setOptions(o options.Options) tea.Cmd {
	old := m.opts
	m.opts = o
	if o.Icons != old.Icons || o.Colour != old.Colour {
		m.setTheme(theme.New(o.Icons, o.Colour, m.theme.Colour))
	}
	m.typing.SetOptions(o)
	m.snd.Set(o.SoundClick, o.SoundError, o.Volume)
	if changesTest(old, o) || m.eng.State() == engine.Running {
		m.newTest(rand.Uint64())
	}
	cmds := []tea.Cmd{m.save("settings", func() error { return m.store.SaveOptions(o) })}
	for _, p := range m.pages {
		_, cmd := p.Update(o)
		cmds = append(cmds, cmd)
	}
	return tea.Batch(cmds...)
}

// changesTest says whether the options that shape a test are different.
func changesTest(a, b options.Options) bool {
	for _, s := range options.Specs() {
		if (s.Group == "test" || s.Group == "behaviour") && a.Get(s.ID) != b.Get(s.ID) {
			return true
		}
	}
	return false
}

func (m *model) setTheme(t theme.Theme) {
	m.theme = t
	m.typing.SetTheme(t)
	for _, p := range m.pages {
		p.SetTheme(t)
	}
	if m.palette != nil {
		m.palette.SetTheme(t)
	}
}

func (m *model) resize(w, h int) {
	m.width, m.height = max(w, 0), max(h, 0)
	m.drawn.Store(packSize(m.width, m.height))
	m.typing.SetSize(m.width, m.height)
	for _, p := range m.pages {
		p.SetSize(m.width, m.height)
	}
	if m.palette != nil {
		m.palette.SetSize(m.width, m.height)
	}
}

func (m *model) click(msg tea.MouseClickMsg) tea.Cmd {
	if msg.Button != tea.MouseLeft || m.tooSmall() {
		return nil
	}
	m.typing.SetFocused(true)
	if m.palette != nil {
		f := m.palette.Frame()
		x, y := m.palettePosition(f.Content)
		x, y = msg.X-x, msg.Y-y
		if a, ok := ui.Hit(f.Zones, x, y); ok {
			return m.pass(a)
		}
		if x < 0 || y < 0 || x >= lipgloss.Width(f.Content) || y >= lipgloss.Height(f.Content) {
			m.palette = nil // a click beside the box closes it
		}
		return nil
	}
	a, ok := ui.Hit(m.frame().Zones, msg.X, msg.Y)
	if !ok {
		return nil
	}
	if m.page() != nil {
		return m.pass(a)
	}
	return m.do(a)
}

// showNotice shows a message after those already waiting. One that is waiting or showing
// is not added again, or a disk that keeps failing would fill the queue.
func (m *model) showNotice(text string) tea.Cmd {
	if slices.Contains(m.notices, text) {
		return nil
	}
	m.notices = append(m.notices, text)
	if len(m.notices) > 1 {
		return nil // the timer of the first one is running
	}
	return m.hideNotice()
}

// hideNotice starts the time after which the first message goes, and the next one shows.
func (m *model) hideNotice() tea.Cmd {
	if len(m.notices) == 0 {
		return nil
	}
	m.noticeID++
	id := m.noticeID
	return tea.Tick(noticeTime, func(time.Time) tea.Msg { return noticeMsg{id} })
}

func (m *model) tooSmall() bool { return m.width < minWidth || m.height < minHeight }

// frame draws whatever is under the palette.
func (m *model) frame() ui.Frame {
	if p := m.page(); p != nil {
		return p.Frame()
	}
	return m.typing.Frame(m.eng, m.now())
}

func (m *model) palettePosition(box string) (x, y int) {
	x = max(0, (m.width-lipgloss.Width(box))/2)
	y = max(0, (m.height-paletteHeight)/2)
	return x, min(y, max(0, m.height-lipgloss.Height(box)))
}

func (m *model) view() tea.View {
	v := tea.NewView("")
	v.AltScreen = true
	v.ReportFocus = true
	v.WindowTitle = "slyde"
	v.MouseMode = tea.MouseModeCellMotion
	v.KeyboardEnhancements.ReportEventTypes = true
	if m.width <= 0 || m.height <= 0 {
		return v
	}
	if m.tooSmall() {
		text := lipgloss.NewStyle().Width(min(m.width, 22)).Align(lipgloss.Center).
			MaxWidth(m.width).MaxHeight(m.height).Render("make the window bigger")
		v.Content = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, text)
		return v
	}
	f := m.frame()
	content, cursor := f.Content, f.Cursor
	if len(m.notices) > 0 {
		content = m.withNotice(content) // under the palette, so it never covers the box
	}
	if m.palette != nil {
		box := m.palette.Frame()
		x, y := m.palettePosition(box.Content)
		content = lipgloss.NewCompositor(
			lipgloss.NewLayer(content),
			lipgloss.NewLayer(box.Content).X(x).Y(y).Z(1),
		).Render()
		cursor = nil
		if box.Cursor != nil {
			moved := *box.Cursor
			moved.X += x
			moved.Y += y
			cursor = &moved
		}
	}
	v.Content, v.Cursor = content, cursor
	return v
}

// withNotice puts a short message on the last row.
func (m *model) withNotice(content string) string {
	lines := strings.Split(content, "\n")
	text := m.theme.Accent.MaxWidth(m.width).Render(m.notices[0])
	lines[len(lines)-1] = lipgloss.PlaceHorizontal(m.width, lipgloss.Center, text)
	return strings.Join(lines, "\n")
}
