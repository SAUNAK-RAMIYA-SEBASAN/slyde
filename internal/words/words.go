// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

// Package words makes random words for a test, using monkeytype's English list.
package words

import (
	_ "embed"
	"math/rand/v2"
	"strings"
)

// The list is from monkeytype (GPL-3.0), commit b03a2876651ae88743037329418e94128a29a317,
// frontend/static/languages/english.json.
//
//go:embed english.txt
var english string

var list = strings.Fields(english)

// Config says what to mix in, and when to stop.
type Config struct {
	Punctuation bool
	Numbers     bool
	Total       int // 0 when unlimited
}

// Generator makes one word at a time. It is not safe for concurrent use.
type Generator struct {
	cfg    Config
	rng    *rand.Rand
	made   int
	recent [2]string // the last two base words

	startSentence bool // the next word gets a capital
	marked        bool // the previous word has a mark
}

// New returns a generator. The same seed gives the same words.
func New(cfg Config, seed uint64) *Generator {
	return &Generator{
		cfg:           cfg,
		rng:           rand.New(rand.NewPCG(seed, 0)),
		startSentence: true,
	}
}

// Next returns the next word. It returns false only after Total words, if Total is above 0.
func (g *Generator) Next() (string, bool) {
	if g.cfg.Total > 0 && g.made >= g.cfg.Total {
		return "", false
	}
	g.made++
	w := g.base()
	if g.cfg.Numbers && g.oneInTen() {
		w = g.number()
	}
	if g.cfg.Punctuation {
		w = g.punctuate(w)
	} else {
		// The list has "I", but capitals belong to punctuation.
		w = strings.ToLower(w)
	}
	return w, true
}

func (g *Generator) oneInTen() bool { return g.rng.IntN(10) == 0 }

// base picks a word that is not one of the last two.
func (g *Generator) base() string {
	w := g.pick()
	for w == g.recent[0] || w == g.recent[1] {
		w = g.pick()
	}
	g.recent[0], g.recent[1] = g.recent[1], w
	return w
}

func (g *Generator) pick() string { return list[g.rng.IntN(len(list))] }

// number returns 1 to 4 digits. The first is never zero.
func (g *Generator) number() string {
	digits := []byte{byte('1' + g.rng.IntN(9))}
	for range g.rng.IntN(4) {
		digits = append(digits, byte('0'+g.rng.IntN(10)))
	}
	return string(digits)
}

func (g *Generator) punctuate(w string) string {
	if g.startSentence {
		// Every word in the list is plain ASCII; a test checks this.
		w = strings.ToUpper(w[:1]) + w[1:]
		g.startSentence = false
	}
	last := g.made == g.cfg.Total
	// The last word always gets a mark, so the one before it must not.
	if g.marked || g.made == g.cfg.Total-1 {
		g.marked = false
		return w
	}
	g.marked = true
	switch {
	case last || g.oneInTen():
		g.startSentence = true
		return w + g.sentenceEnd()
	case g.oneInTen():
		return g.mark(w)
	}
	g.marked = false
	return w
}

func (g *Generator) sentenceEnd() string {
	switch n := g.rng.IntN(100); {
	case n < 80:
		return "."
	case n < 90:
		return "?"
	default:
		return "!"
	}
}

func (g *Generator) mark(w string) string {
	switch n := g.rng.IntN(100); {
	case n < 50:
		return w + ","
	case n < 65:
		return `"` + w + `"`
	case n < 80:
		return "(" + w + ")"
	case n < 90:
		return w + ";"
	default:
		return w + ":"
	}
}
