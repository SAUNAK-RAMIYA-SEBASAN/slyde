// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package engine

import (
	"math"
	"time"
)

const (
	minSample   = 500 * time.Millisecond // a shorter last part gets no sample of its own
	minDuration = 2 * time.Second
	minAccuracy = 50
)

// Live returns the numbers to show while typing. It does not move the clock.
func (e *Engine) Live(now time.Time) Live {
	d := e.clock
	if e.state == Running {
		d = e.elapsed(now)
	}
	l := Live{
		Elapsed:  d,
		Done:     e.committed,
		WPM:      wpm(e.rightChars(), d),
		Accuracy: e.accuracy(),
	}
	if e.cfg.Mode == ModeTime {
		l.Remaining = e.limit - d
	} else {
		l.Total = len(e.words)
	}
	return l
}

// Result returns the final score, or a zero Result while the test is not finished.
func (e *Engine) Result() Result { return e.result }

// wpm counts five characters as one word.
func wpm(chars int, d time.Duration) float64 {
	return ratio(float64(chars)/5, d.Minutes())
}

func ratio(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}

func (e *Engine) accuracy() float64 {
	return 100 * ratio(float64(e.rightKeys), float64(e.rightKeys+e.wrongKeys))
}

// rightChars counts the characters that earn WPM.
func (e *Engine) rightChars() int {
	if e.current >= len(e.words) {
		return e.doneChars
	}
	w := &e.words[e.current]
	// The word being typed counts while all its letters are right, so live speed moves smoothly.
	if !w.committed && w.wrong == 0 {
		return e.doneChars + len(w.typed)
	}
	return e.doneChars
}

// sampled is the time covered by the samples so far. Until the end they are one second each.
func (e *Engine) sampled() time.Duration {
	return time.Duration(len(e.samples)) * time.Second
}

// addSample closes the part of the test that ends at the given time.
func (e *Engine) addSample(at, length time.Duration) {
	e.samples = append(e.samples, Sample{
		At:     at.Seconds(),
		WPM:    wpm(e.rightChars(), at),
		Raw:    wpm(e.second.added, length),
		Errors: e.second.errors,
	})
	if e.second.keys == 0 {
		e.idleSamples++
	}
	e.second = tally{}
}

// finish ends the test at the current clock and works out the result.
func (e *Engine) finish() {
	e.state = Finished
	rest := e.clock - e.sampled()
	if len(e.samples) == 0 || rest >= minSample {
		e.addSample(e.clock, rest)
	} else {
		e.samples[len(e.samples)-1].Errors += e.second.errors
	}

	r := Result{
		Config:      e.cfg,
		Duration:    e.clock,
		WPM:         wpm(e.rightChars(), e.clock),
		Raw:         wpm(e.letters+e.committed, e.clock),
		Accuracy:    e.accuracy(),
		Consistency: consistency(e.samples),
		Samples:     e.samples,
	}
	for i := range e.words {
		e.words[i].addTo(&r)
	}
	r.Validity = e.validity(r)
	e.result = r
}

// addTo adds the word's characters to the counts in r.
func (w *word) addTo(r *Result) {
	for i := range w.typed {
		switch {
		case i >= len(w.target):
			r.Extra++
		case w.matches(i):
			r.Correct++
		default:
			r.Incorrect++
		}
	}
	if !w.committed {
		return
	}
	if w.right() {
		r.Correct++ // the space
	}
	r.Missed += max(0, len(w.target)-len(w.typed))
}

func (e *Engine) validity(r Result) Validity {
	switch {
	case r.Duration < minDuration:
		return TooShort
	case 2*e.idleSamples > len(r.Samples):
		return AFK
	case r.Accuracy < minAccuracy:
		return LowAccuracy
	}
	return Valid
}

// consistency turns the spread of the raw samples into a score from 0 to 100.
func consistency(samples []Sample) float64 {
	n := float64(len(samples))
	var sum, squares float64
	for _, s := range samples {
		sum += s.Raw
	}
	mean := ratio(sum, n)
	if mean == 0 {
		return 0
	}
	for _, s := range samples {
		squares += (s.Raw - mean) * (s.Raw - mean)
	}
	return kogasa(math.Sqrt(squares/n) / mean)
}

// kogasa is monkeytype's formula. c is the standard deviation divided by the mean.
func kogasa(c float64) float64 {
	return 100 * (1 - math.Tanh(c+math.Pow(c, 3)/3+math.Pow(c, 5)/5))
}
