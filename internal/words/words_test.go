// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package words

import (
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func take(cfg Config, seed uint64, n int) []string {
	g := New(cfg, seed)
	var out []string
	for range n {
		w, ok := g.Next()
		if !ok {
			break
		}
		out = append(out, w)
	}
	return out
}

func TestList(t *testing.T) {
	if len(list) != 200 {
		t.Errorf("%d words, want 200", len(list))
	}
	seen := map[string]bool{}
	for _, w := range list {
		if !regexp.MustCompile(`^[a-zA-Z]+$`).MatchString(w) || seen[w] {
			t.Errorf("bad or repeated word %q", w)
		}
		seen[w] = true
	}
}

func TestSeed(t *testing.T) {
	cfg := Config{Punctuation: true, Numbers: true}
	if !slices.Equal(take(cfg, 7, 500), take(cfg, 7, 500)) {
		t.Error("the same seed gave different words")
	}
	if slices.Equal(take(cfg, 7, 500), take(cfg, 8, 500)) {
		t.Error("different seeds gave the same words")
	}
}

func TestNoCloseRepeats(t *testing.T) {
	g := New(Config{Numbers: true, Punctuation: true}, 1)
	var a, b string
	for range 50000 {
		g.Next()
		w := g.recent[1]
		if w == a || w == b {
			t.Fatalf("%q came back too soon", w)
		}
		a, b = b, w
	}
}

func TestCapitalI(t *testing.T) {
	for _, numbers := range []bool{false, true} {
		plain := take(Config{Numbers: numbers}, 5, 20000)
		if !slices.Contains(plain, "i") {
			t.Error("without punctuation: no i")
		}
		for _, w := range plain {
			if w != strings.ToLower(w) {
				t.Fatalf("without punctuation: got %q", w)
			}
		}
		insideSentence := false
		ws := take(Config{Punctuation: true, Numbers: numbers}, 5, 20000)
		for i, w := range ws {
			bare := strings.Trim(w, `.?!,"();:`)
			if bare == "i" {
				t.Fatalf("with punctuation: got %q", w)
			}
			insideSentence = insideSentence || bare == "I" && i > 0 && !endsSentence(ws[i-1])
		}
		if !insideSentence {
			t.Error("with punctuation: no I inside a sentence")
		}
	}
}

func TestTotal(t *testing.T) {
	for _, total := range []int{1, 2, 3, 10, 5000} {
		if got := len(take(Config{Total: total}, 3, total+5)); got != total {
			t.Errorf("total %d gave %d words", total, got)
		}
	}
	if got := len(take(Config{}, 3, 20000)); got != 20000 {
		t.Errorf("unlimited stopped after %d words", got)
	}
}

func near(t *testing.T, name string, got, of int, want float64) {
	t.Helper()
	if share := float64(got) / float64(of); math.Abs(share-want) > 0.02 {
		t.Errorf("%s: share %.3f, want about %.2f", name, share, want)
	}
}

func TestNumbers(t *testing.T) {
	const n = 50000
	number := regexp.MustCompile(`^[1-9][0-9]{0,3}$`)
	lengths := map[int]int{}
	count := 0
	for _, w := range take(Config{Numbers: true}, 2, n) {
		if !strings.ContainsAny(w, "0123456789") {
			continue
		}
		if !number.MatchString(w) {
			t.Fatalf("bad number %q", w)
		}
		count++
		lengths[len(w)]++
	}
	near(t, "numbers", count, n, 0.1)
	if len(lengths) != 4 {
		t.Errorf("number lengths seen: %v", lengths)
	}
}

func isMarked(w string) bool { return strings.ContainsAny(w, `.?!,"();:`) }

func endsSentence(w string) bool { return strings.ContainsAny(w[len(w)-1:], ".?!") }

func checkSentences(t *testing.T, ws []string) {
	t.Helper()
	word := regexp.MustCompile(`^([A-Za-z]+|[0-9]+)[.?!,;:]?$|^"([A-Za-z]+|[0-9]+)"$|^\(([A-Za-z]+|[0-9]+)\)$`)
	for i, w := range ws {
		if !word.MatchString(w) {
			t.Fatalf("bad word %q", w)
		}
		if i > 0 && isMarked(w) && isMarked(ws[i-1]) {
			t.Fatalf("marks in a row: %q %q", ws[i-1], w)
		}
		first := strings.TrimLeft(w, `"(`)[0]
		if (i == 0 || endsSentence(ws[i-1])) && first >= 'a' && first <= 'z' {
			t.Fatalf("no capital at word %d, %q", i, w)
		}
	}
}

func TestPunctuation(t *testing.T) {
	ws := take(Config{Punctuation: true, Numbers: true}, 4, 200000)
	checkSentences(t, ws)

	free, ends, others := 0, 0, 0 // free: words that were allowed a mark
	kinds := map[string]int{}
	for i, w := range ws {
		if i > 0 && isMarked(ws[i-1]) {
			continue
		}
		free++
		if !isMarked(w) {
			continue
		}
		kinds[w[len(w)-1:]]++
		if endsSentence(w) {
			ends++
		} else {
			others++
		}
	}
	near(t, "sentence ends", ends, free, 0.1)
	near(t, "other marks", others, free-ends, 0.1)
	for mark, want := range map[string]float64{".": 0.8, "?": 0.1, "!": 0.1} {
		near(t, mark, kinds[mark], ends, want)
	}
	for mark, want := range map[string]float64{",": 0.5, `"`: 0.15, ")": 0.15, ";": 0.1, ":": 0.1} {
		near(t, mark, kinds[mark], others, want)
	}
}

func TestLastWordEndsSentence(t *testing.T) {
	for seed := range uint64(500) {
		for _, total := range []int{1, 2, 3, 10} {
			ws := take(Config{Punctuation: true, Total: total}, seed, total)
			checkSentences(t, ws)
			if !endsSentence(ws[total-1]) {
				t.Fatalf("seed %d: last word is %q", seed, ws[total-1])
			}
		}
	}
}
