// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package engine

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

const (
	// MaxDuration ends a words or text test that is never finished, so memory is bounded.
	MaxDuration = 3 * time.Hour

	maxExtra = 20  // wrong letters allowed past the end of a word
	ahead    = 100 // words kept loaded past the current one in ModeTime

	// Limits from the option list. This package may not import it.
	minSeconds, maxSeconds = 10, 3600
	minWords, maxWords     = 10, 5000
)

type word struct {
	target    []rune
	typed     []rune
	wrong     int // typed letters that do not match, extra ones included
	committed bool
}

// right reports whether the word is typed exactly.
func (w *word) right() bool {
	return w.wrong == 0 && len(w.typed) == len(w.target)
}

func (w *word) matches(i int) bool {
	return i < len(w.target) && w.typed[i] == w.target[i]
}

// Engine runs one test. It is not safe for concurrent use.
type Engine struct {
	cfg     Config
	src     WordSource
	limit   time.Duration // the test always ends here
	words   []word
	current int
	blocked bool // the last key in the current word was refused

	state State
	start time.Time
	clock time.Duration // latest time seen, counted from start

	// Running totals, so no key press has to look at the whole test.
	doneChars int // letters and spaces of committed right words
	letters   int // letters on screen, in every word
	committed int
	rightKeys int
	wrongKeys int

	samples     []Sample
	second      tally // what happened since the last sample
	idleSamples int
	result      Result
}

// tally counts the keys since the last sample.
type tally struct {
	keys   int // every key that did something, deleting included
	added  int // letters added and words committed
	errors int
}

// New loads the words and returns a test that starts on the first key.
// Words from src must not contain spaces. An empty word counts as the end of src.
func New(cfg Config, src WordSource) (*Engine, error) {
	if src == nil {
		return nil, errors.New("no word source")
	}
	if cfg.Stop < StopOff || cfg.Stop > StopWord {
		return nil, fmt.Errorf("unknown stop on error setting %d", cfg.Stop)
	}
	e := &Engine{cfg: cfg, src: src, limit: MaxDuration}
	switch cfg.Mode {
	case ModeTime:
		if cfg.Limit < minSeconds || cfg.Limit > maxSeconds {
			return nil, fmt.Errorf("time limit must be %d to %d seconds, not %d", minSeconds, maxSeconds, cfg.Limit)
		}
		e.limit = time.Duration(cfg.Limit) * time.Second
		e.loadAhead()
	case ModeWords:
		if cfg.Limit < minWords || cfg.Limit > maxWords {
			return nil, fmt.Errorf("word count must be %d to %d, not %d", minWords, maxWords, cfg.Limit)
		}
		for len(e.words) < cfg.Limit && e.load() {
		}
	case ModeText:
		for e.load() {
		}
	default:
		return nil, fmt.Errorf("unknown test mode %d", cfg.Mode)
	}
	if len(e.words) == 0 {
		return nil, errors.New("no words to type")
	}
	return e, nil
}

// load adds one word and reports whether there was one.
func (e *Engine) load() bool {
	if e.src == nil {
		return false
	}
	s, ok := e.src.Next()
	if !ok || s == "" {
		e.src = nil
		return false
	}
	e.words = append(e.words, word{target: []rune(s)})
	return true
}

func (e *Engine) loadAhead() {
	for len(e.words)-1-e.current < ahead && e.load() {
	}
}

// Insert handles one typed character.
func (e *Engine) Insert(r rune, now time.Time) Outcome {
	if e.state == Idle {
		if r == ' ' {
			return Ignored
		}
		e.state, e.start = Running, now
	}
	// A ModeTime source that ran dry leaves no current word. Wait for the clock.
	if !e.advance(now) || e.current >= len(e.words) {
		return Ignored
	}
	if r == ' ' {
		return e.space()
	}
	return e.letter(r)
}

func (e *Engine) letter(r rune) Outcome {
	w := &e.words[e.current]
	at := len(w.typed)
	ok := at < len(w.target) && w.target[at] == r
	if !ok && e.cfg.Stop == StopLetter {
		return e.refuse()
	}
	if at >= len(w.target)+maxExtra {
		return Ignored
	}
	w.typed = append(w.typed, r)
	if !ok {
		w.wrong++
	}
	e.letters++
	e.second.added++
	e.blocked = false
	outcome := e.count(ok)
	if w.right() && e.onLastWord() {
		e.finish()
	}
	return outcome
}

func (e *Engine) space() Outcome {
	w := &e.words[e.current]
	if len(w.typed) == 0 {
		return Ignored
	}
	ok := w.right()
	if !ok && e.cfg.Stop != StopOff {
		return e.refuse()
	}
	w.committed = true
	e.committed++
	if ok {
		e.doneChars += len(w.typed) + 1
	}
	e.second.added++
	e.blocked = false
	outcome := e.count(ok)
	if e.onLastWord() {
		// Current stays on the last word, so it always points at a real one.
		e.finish()
		return outcome
	}
	e.current++
	if e.cfg.Mode == ModeTime {
		e.loadAhead()
	}
	return outcome
}

// refuse counts a mistake that stop on error keeps off the screen.
func (e *Engine) refuse() Outcome {
	e.blocked = true
	return e.count(false)
}

func (e *Engine) count(ok bool) Outcome {
	e.second.keys++
	if ok {
		e.rightKeys++
		return Correct
	}
	e.wrongKeys++
	e.second.errors++
	return Wrong
}

// onLastWord is never true in ModeTime, where only the clock ends the test.
func (e *Engine) onLastWord() bool {
	return e.cfg.Mode != ModeTime && e.current == len(e.words)-1
}

// Backspace removes one letter, or goes back to the previous word if that one is wrong.
func (e *Engine) Backspace(now time.Time) Outcome {
	return e.remove(now, false)
}

// DeleteWord clears the current word, or the previous one if that one is wrong.
func (e *Engine) DeleteWord(now time.Time) Outcome {
	return e.remove(now, true)
}

func (e *Engine) remove(now time.Time, whole bool) Outcome {
	if e.state != Running || !e.advance(now) {
		return Ignored
	}
	// Cleared even when there is nothing to delete: a refused first letter leaves none.
	e.blocked = false
	empty := e.current >= len(e.words) || len(e.words[e.current].typed) == 0
	if empty && !e.reopen() {
		return Ignored
	}
	w := &e.words[e.current]
	switch {
	case whole:
		e.letters -= len(w.typed)
		w.typed, w.wrong = w.typed[:0], 0
	case !empty:
		last := len(w.typed) - 1
		if !w.matches(last) {
			w.wrong--
		}
		w.typed = w.typed[:last]
		e.letters--
	}
	e.second.keys++
	return Deleted
}

// reopen steps back to the previous word if it was committed wrong.
func (e *Engine) reopen() bool {
	if e.current == 0 || e.words[e.current-1].right() {
		return false
	}
	e.current--
	e.words[e.current].committed = false
	e.committed--
	return true
}

// Tick moves the clock on when no key is pressed.
func (e *Engine) Tick(now time.Time) State {
	if e.state == Running {
		e.advance(now)
	}
	return e.state
}

// elapsed turns now into time since the start. It never goes backwards or past the limit.
func (e *Engine) elapsed(now time.Time) time.Duration {
	return min(max(now.Sub(e.start), e.clock), e.limit)
}

// advance moves the clock to now and fills in the samples of every second that passed.
// It reports whether the test is still running.
func (e *Engine) advance(now time.Time) bool {
	if e.state != Running {
		return false
	}
	e.clock = e.elapsed(now)
	for next := e.sampled() + time.Second; next <= e.clock; next += time.Second {
		e.addSample(next, time.Second)
	}
	if e.clock >= e.limit {
		e.finish()
		return false
	}
	return true
}

// State says whether the test is waiting, running or done.
func (e *Engine) State() State { return e.state }

// Current is the index of the word being typed.
func (e *Engine) Current() int { return e.current }

// Len is the number of words loaded so far.
func (e *Engine) Len() int { return len(e.words) }

// Word returns word i, or a zero Word if there is none.
func (e *Engine) Word(i int) Word {
	if i < 0 || i >= len(e.words) {
		return Word{}
	}
	w := &e.words[i]
	return Word{
		// Clipped, so appending to one cannot reach into the engine.
		Target:    slices.Clip(w.target),
		Typed:     slices.Clip(w.typed),
		Committed: w.committed,
		Blocked:   e.blocked && i == e.current,
	}
}
