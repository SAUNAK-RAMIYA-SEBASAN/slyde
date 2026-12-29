// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package engine

import (
	"math"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func at(seconds float64) time.Time {
	return t0.Add(time.Duration(math.Round(seconds * float64(time.Second))))
}

type fakeSource struct {
	words   []string
	next    int
	endless bool
}

func (s *fakeSource) Next() (string, bool) {
	if s.next >= len(s.words) && !s.endless {
		return "", false
	}
	w := s.words[s.next%len(s.words)]
	s.next++
	return w, true
}

func newEngine(t testing.TB, cfg Config, text string) *Engine {
	t.Helper()
	e, err := New(cfg, &fakeSource{words: strings.Fields(text), endless: cfg.Mode == ModeTime})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func text(t testing.TB, stop StopOnError, words string) *Engine {
	return newEngine(t, Config{Mode: ModeText, Stop: stop}, words)
}

// In key scripts '<' is backspace and '^' deletes the word.
func press(e *Engine, key rune, now time.Time) Outcome {
	switch key {
	case '<':
		return e.Backspace(now)
	case '^':
		return e.DeleteWord(now)
	}
	return e.Insert(key, now)
}

// play presses the keys evenly from one time to another and returns the outcomes,
// as one letter each: c correct, w wrong, d deleted, i ignored.
func play(e *Engine, keys string, from, to float64) string {
	rs := []rune(keys)
	var out strings.Builder
	for i, r := range rs {
		s := from
		if len(rs) > 1 {
			s += (to - from) * float64(i) / float64(len(rs)-1)
		}
		out.WriteByte("icwd"[press(e, r, at(s))])
	}
	return out.String()
}

func near(a, b float64) bool { return math.Abs(a-b) < 0.005 }

func TestNewErrors(t *testing.T) {
	src := func(words ...string) *fakeSource { return &fakeSource{words: words} }
	for _, c := range []struct {
		name string
		cfg  Config
		src  WordSource
		ok   bool
	}{
		{"no source", Config{Mode: ModeText}, nil, false},
		{"no words", Config{Mode: ModeText}, src(), false},
		{"empty word", Config{Mode: ModeText}, src(""), false},
		{"text ignores limit", Config{Mode: ModeText, Limit: -1}, src("a"), true},
		{"9 s", Config{Mode: ModeTime, Limit: 9}, src("a"), false},
		{"10 s", Config{Mode: ModeTime, Limit: 10}, src("a"), true},
		{"3600 s", Config{Mode: ModeTime, Limit: 3600}, src("a"), true},
		{"3601 s", Config{Mode: ModeTime, Limit: 3601}, src("a"), false},
		{"9 words", Config{Mode: ModeWords, Limit: 9}, src("a"), false},
		{"5000 words", Config{Mode: ModeWords, Limit: 5000}, src("a"), true},
		{"5001 words", Config{Mode: ModeWords, Limit: 5001}, src("a"), false},
		{"bad mode", Config{Mode: 3, Limit: 10}, src("a"), false},
		{"negative mode", Config{Mode: -1, Limit: 10}, src("a"), false},
		{"bad stop", Config{Mode: ModeText, Stop: 3}, src("a"), false},
	} {
		if e, err := New(c.cfg, c.src); (err == nil) != c.ok || (e != nil) != c.ok {
			t.Errorf("%s: engine %v, error %v", c.name, e != nil, err)
		}
	}
}

func TestLoading(t *testing.T) {
	e, _ := New(Config{Mode: ModeWords, Limit: 10}, &fakeSource{words: []string{"a"}, endless: true})
	if e.Len() != 10 {
		t.Errorf("words mode loaded %d", e.Len())
	}
	e = newEngine(t, Config{Mode: ModeWords, Limit: 50}, "a b c")
	if e.Len() != 3 || e.Live(t0).Total != 3 {
		t.Errorf("short source loaded %d", e.Len())
	}
	e = newEngine(t, Config{Mode: ModeTime, Limit: 60}, "a")
	for i := range 300 {
		if past := e.Len() - 1 - e.Current(); past < 100 || e.Current() != i {
			t.Fatalf("at word %d, %d words ahead", e.Current(), past)
		}
		play(e, "a ", 0, 0)
	}
	for _, i := range []int{-1, e.Len(), 1 << 40} {
		if w := e.Word(i); w.Target != nil || w.Typed != nil || w.Committed || w.Blocked {
			t.Errorf("word %d is not zero: %+v", i, w)
		}
	}
}

// ModeTime with a source that ends must wait for the clock and stay safe.
func TestTimeSourceRunsDry(t *testing.T) {
	e, _ := New(Config{Mode: ModeTime, Limit: 10}, &fakeSource{words: []string{"a", "b"}})
	if got := play(e, "a x xx <<c", 0, 1); got != "ccwwiiidd"+"w" {
		t.Errorf("outcomes %s", got)
	}
	e.Tick(at(10))
	if r := e.Result(); r.Duration != 10*time.Second || e.Word(e.Current()).Target == nil {
		t.Errorf("result %+v", r)
	}
}

// Every key rule, in all three stop modes. The text is "cat dog end" unless given.
func TestKeys(t *testing.T) {
	x := strings.Repeat
	for _, c := range []struct {
		name     string
		stop     StopOnError
		text     string
		keys     string
		outcomes string
		current  int
		typed    string // in the current word
		blocked  bool
	}{
		{name: "right word", keys: "cat ", outcomes: "cccc", current: 1},
		{name: "wrong letter", keys: "cx", outcomes: "cw", typed: "cx"},
		{name: "extra letter", keys: "cats", outcomes: "cccw", typed: "cats"},
		{name: "20 extra letters", keys: "cat" + x("s", 22), outcomes: "ccc" + x("w", 20) + "ii", typed: "cat" + x("s", 20)},
		{name: "space first", keys: " ", outcomes: "i"},
		{name: "double space", keys: "cat  ", outcomes: "cccci", current: 1},
		{name: "short word", keys: "ca ", outcomes: "ccw", current: 1},
		{name: "wrong word", keys: "cax ", outcomes: "ccww", current: 1},

		{name: "letter: refused", stop: StopLetter, keys: "cx", outcomes: "cw", typed: "c", blocked: true},
		{name: "letter: first refused", stop: StopLetter, keys: "x", outcomes: "w", blocked: true},
		{name: "letter: then right", stop: StopLetter, keys: "cxa", outcomes: "cwc", typed: "ca"},
		{name: "letter: extra", stop: StopLetter, keys: "cat" + x("s", 25), outcomes: "ccc" + x("w", 25), typed: "cat", blocked: true},
		{name: "letter: early space", stop: StopLetter, keys: "ca ", outcomes: "ccw", typed: "ca", blocked: true},
		{name: "letter: space", stop: StopLetter, keys: "cat ", outcomes: "cccc", current: 1},
		{name: "letter: delete unblocks", stop: StopLetter, keys: "cax<", outcomes: "ccwd", typed: "c"},
		{name: "letter: delete with nothing typed unblocks", stop: StopLetter, keys: "x<", outcomes: "wi"},

		{name: "word: wrong letter is added", stop: StopWord, keys: "cx", outcomes: "cw", typed: "cx"},
		{name: "word: space refused", stop: StopWord, keys: "cxt ", outcomes: "cwcw", typed: "cxt", blocked: true},
		{name: "word: next letter unblocks", stop: StopWord, keys: "cx t", outcomes: "cwwc", typed: "cxt"},
		{name: "word: ignored letter keeps the block", stop: StopWord, keys: "cat" + x("s", 20) + " s", outcomes: "ccc" + x("w", 20) + "wi", typed: "cat" + x("s", 20), blocked: true},
		{name: "word: fixed", stop: StopWord, keys: "cx <at ", outcomes: "cwwdccc", current: 1},

		{name: "backspace", keys: "cax<", outcomes: "ccwd", typed: "ca"},
		{name: "backspace while idle", keys: "<^", outcomes: "ii"},
		{name: "backspace to nothing", keys: "c<<", outcomes: "cdi"},
		{name: "reopen wrong word", keys: "cx <", outcomes: "cwwd", typed: "cx"},
		{name: "right word stays closed", keys: "cat <^", outcomes: "ccccii", current: 1},
		{name: "reopen and fix", keys: "cx <<at ", outcomes: "cwwddccc", current: 1},
		{name: "delete word", keys: "cax^", outcomes: "ccwd"},
		{name: "delete previous word", keys: "cx ^", outcomes: "cwwd"},
		{name: "delete two wrong words", keys: "x y ^^", outcomes: "wwwwdd"},
		{name: "delete stops at a right word", keys: "cat x ^^", outcomes: "ccccwwdi", current: 1},

		{name: "accents", text: "é日 b", keys: "é日 e", outcomes: "cccw", current: 1, typed: "e"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.text == "" {
				c.text = "cat dog end"
			}
			e := text(t, c.stop, c.text)
			if got := play(e, c.keys, 0, 1); got != c.outcomes {
				t.Errorf("outcomes %s, want %s", got, c.outcomes)
			}
			w := e.Word(e.Current())
			if e.Current() != c.current || string(w.Typed) != c.typed || w.Blocked != c.blocked {
				t.Errorf("at word %d, typed %q, blocked %v", e.Current(), string(w.Typed), w.Blocked)
			}
			if e.Live(at(1)).Done != c.current {
				t.Errorf("done %d", e.Live(at(1)).Done)
			}
			checkTotals(t, e)
		})
	}
}

// checkTotals recounts the running totals the slow way.
func checkTotals(t *testing.T, e *Engine) {
	t.Helper()
	letters, committed, doneChars := 0, 0, 0
	for i := range e.words {
		w := &e.words[i]
		wrong := 0
		for j := range w.typed {
			if !w.matches(j) {
				wrong++
			}
		}
		if wrong != w.wrong {
			t.Errorf("word %d: wrong %d, want %d", i, w.wrong, wrong)
		}
		letters += len(w.typed)
		if w.committed {
			committed++
			if string(w.typed) == string(w.target) {
				doneChars += len(w.typed) + 1
			}
		}
	}
	if letters != e.letters || committed != e.committed || doneChars != e.doneChars {
		t.Errorf("totals %d %d %d, want %d %d %d", e.letters, e.committed, e.doneChars, letters, committed, doneChars)
	}
}

func TestClockStart(t *testing.T) {
	e := text(t, StopOff, "ab c")
	e.Tick(at(5))
	e.Insert(' ', at(6))
	e.Backspace(at(7))
	e.DeleteWord(at(8))
	if e.State() != Idle || e.Live(at(9)).Elapsed != 0 {
		t.Fatalf("started too soon: %v", e.State())
	}
	e.Insert('x', at(10)) // a wrong key starts it too
	if e.State() != Running || e.Live(at(12)).Elapsed != 2*time.Second {
		t.Errorf("state %v, elapsed %v", e.State(), e.Live(at(12)).Elapsed)
	}
}

func TestFinishByKeys(t *testing.T) {
	for _, c := range []struct {
		name, keys string
		state      State
	}{
		{"last word exact", "ab cd", Finished},
		{"last word wrong", "ab cx", Running},
		{"last word wrong and space", "ab cx ", Finished},
		{"last word too long", "ab cxd", Running},
		{"fixed last word", "ab cx<d", Finished},
		{"earlier word wrong", "ax cd", Finished},
		{"deleting never finishes", "ab cxx^", Running},
	} {
		for _, cfg := range []Config{{Mode: ModeText}, {Mode: ModeWords, Limit: 10}} {
			e := newEngine(t, cfg, "ab cd")
			play(e, c.keys, 0, 3)
			if e.State() != c.state {
				t.Errorf("%s: state %v", c.name, e.State())
			}
			r := e.Result()
			if done := e.State() == Finished; done != (r.Duration == 3*time.Second) || !done && r.Samples != nil {
				t.Errorf("%s: result %+v", c.name, r)
			}
			if c.state != Finished {
				continue
			}
			if e.Current() != 1 {
				t.Errorf("%s: current %d", c.name, e.Current())
			}
			if got := play(e, "a <^", 4, 5); got != "iiii" || e.Tick(at(9)) != Finished || e.Result().Duration != r.Duration {
				t.Errorf("%s: keys after the end did something: %s", c.name, got)
			}
		}
	}
}

func TestTimeLimit(t *testing.T) {
	cfg := Config{Mode: ModeTime, Limit: 10}
	for _, c := range []struct {
		name string
		end  func(e *Engine) bool
	}{
		{"tick at the deadline", func(e *Engine) bool { return e.Tick(at(10)) == Finished }},
		{"late tick", func(e *Engine) bool { return e.Tick(at(99)) == Finished }},
		{"very late tick", func(e *Engine) bool { return e.Tick(t0.AddDate(5000, 0, 0)) == Finished }},
		{"key at the deadline", func(e *Engine) bool { return e.Insert('t', at(10)) == Ignored }},
		{"late key", func(e *Engine) bool { return e.Insert('t', at(12)) == Ignored }},
		{"late backspace", func(e *Engine) bool { return e.Backspace(at(12)) == Ignored }},
		{"late delete word", func(e *Engine) bool { return e.DeleteWord(at(12)) == Ignored }},
	} {
		e := newEngine(t, cfg, "cat")
		play(e, "ca", 0, 1)
		if e.Tick(at(9.999)) != Running {
			t.Fatalf("%s: ended early", c.name)
		}
		ok := c.end(e)
		r := e.Result()
		if !ok || e.State() != Finished || r.Duration != 10*time.Second || len(r.Samples) != 10 || r.Correct != 2 {
			t.Errorf("%s: ok %v, %+v", c.name, ok, r)
		}
	}
}

func TestMaxDuration(t *testing.T) {
	e := text(t, StopOff, "cat")
	e.Insert('c', t0)
	if e.Tick(t0.Add(MaxDuration-1)) != Running {
		t.Error("ended early")
	}
	if e.Insert('a', t0.Add(100*MaxDuration)) != Ignored || e.State() != Finished {
		t.Error("did not end")
	}
	if r := e.Result(); r.Duration != MaxDuration || len(r.Samples) != 3*3600 || r.Validity != AFK {
		t.Errorf("%v, %d samples, validity %v", r.Duration, len(r.Samples), r.Validity)
	}
}

func TestTimeGoesBackwards(t *testing.T) {
	e := text(t, StopOff, "abc")
	e.Insert('a', at(10))
	e.Tick(at(14))
	e.Insert('b', at(3))
	if l := e.Live(at(0)); l.Elapsed != 4*time.Second {
		t.Errorf("elapsed %v", l.Elapsed)
	}
	e.Insert('c', at(13))
	if r := e.Result(); r.Duration != 4*time.Second || len(r.Samples) != 4 {
		t.Errorf("%+v", r)
	}
}

func TestLive(t *testing.T) {
	e := newEngine(t, Config{Mode: ModeTime, Limit: 60}, "cat")
	if l := e.Live(t0); l != (Live{Remaining: time.Minute}) {
		t.Errorf("idle: %+v", l)
	}
	// 4 characters for "cat " and 2 for "ca", in 6 s: 6/5/0.1 = 12. A wrong key drops the last 2.
	play(e, "cat ca", 0, 3)
	l := e.Live(at(6))
	if !near(l.WPM, 12) {
		t.Errorf("running: wpm %v", l.WPM)
	}
	l.WPM = 0
	if l != (Live{Elapsed: 6 * time.Second, Remaining: 54 * time.Second, Done: 1, Accuracy: 100}) {
		t.Errorf("running: %+v", l)
	}
	e.Insert('x', at(6))
	if l := e.Live(at(6)); !near(l.WPM, 8) || !near(l.Accuracy, 600.0/7) {
		t.Errorf("after a mistake: %+v", l)
	}
	if l := e.Live(at(100)); l.Elapsed != time.Minute || l.Remaining != 0 || e.State() != Running {
		t.Errorf("late: %+v", l)
	}
	e.Tick(at(100))
	if l := e.Live(at(200)); l.Elapsed != time.Minute || l.Remaining != 0 {
		t.Errorf("finished: %+v", l)
	}
}

// The word being typed counts in every mode, but only while it is right. After 12 s,
// WPM is the number of characters that count.
func TestLiveCountsCurrentWord(t *testing.T) {
	for _, mode := range []Mode{ModeTime, ModeWords, ModeText} {
		for keys, want := range map[string]float64{
			"c": 1, "ca": 2, "cat": 3, "cat ": 4, "cat do": 6, "cat dx": 4, "cat dx<": 5, "cats": 0, "cx d": 1,
		} {
			e := newEngine(t, Config{Mode: mode, Limit: 60}, "cat dog cat")
			play(e, keys, 0, 1)
			if got := e.Live(at(12)).WPM; !near(got, want) {
				t.Errorf("mode %d, %q: wpm %.2f, want %.0f", mode, keys, got, want)
			}
		}
	}
}

// The numbers are worked out by hand from CONTRACT.md, section 4.
func TestScores(t *testing.T) {
	five := strings.TrimSpace(strings.Repeat("hello ", 10))
	timed := Config{Mode: ModeTime, Limit: 12} // 12 s is 0.2 minutes, so WPM is just the characters
	for _, c := range []struct {
		name, text, keys                  string
		cfg                               Config
		seconds                           float64
		wpm, raw, acc                     float64
		correct, incorrect, extra, missed int
	}{
		{name: "perfect", text: five, keys: five, seconds: 6, wpm: 118, raw: 118, acc: 100, correct: 59},
		{name: "one wrong word", text: "cat dog", keys: "cxt dog", seconds: 12, wpm: 3, raw: 7, acc: 500.0 / 7, correct: 5, incorrect: 1},
		{name: "extra", text: "cat dog", keys: "catsy dog", seconds: 12, wpm: 3, raw: 9, acc: 600.0 / 9, correct: 6, extra: 2},
		{name: "missed", text: "cat dog", keys: "c dog", seconds: 12, wpm: 3, raw: 5, acc: 80, correct: 4, missed: 2},
		{name: "fixing keeps the mistake", text: "cat dog", keys: "cx<at dog", seconds: 12, wpm: 7, raw: 7, acc: 87.5, correct: 7},
		{name: "last word closed with a space", text: "cat dog", keys: "cat dox ", seconds: 12, wpm: 4, raw: 8, acc: 75, correct: 6, incorrect: 1},
		{name: "refused letters are not on screen", text: "cat", keys: "xcxat", cfg: Config{Mode: ModeText, Stop: StopLetter}, seconds: 12, wpm: 3, raw: 3, acc: 60, correct: 3},
		{name: "refused spaces", text: "cat dog", keys: "ca t dog", cfg: Config{Mode: ModeText, Stop: StopWord}, seconds: 12, wpm: 7, raw: 7, acc: 87.5, correct: 7},
		{name: "time, unfinished word right so far", text: "cat", keys: "cat ca", cfg: timed, seconds: 12, wpm: 6, raw: 6, acc: 100, correct: 6},
		{name: "time, unfinished word wrong", text: "cat", keys: "cat cx", cfg: timed, seconds: 12, wpm: 4, raw: 6, acc: 500.0 / 6, correct: 5, incorrect: 1},
		{name: "time, unfinished word too long", text: "cat", keys: "cats", cfg: timed, seconds: 12, wpm: 0, raw: 4, acc: 75, correct: 3, extra: 1},
		{name: "all deleted", text: "cat", keys: "cat^", cfg: timed, seconds: 12, acc: 100},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.cfg == (Config{}) {
				c.cfg.Mode = ModeText
			}
			e := newEngine(t, c.cfg, c.text)
			if c.cfg.Mode == ModeTime {
				play(e, c.keys, 0, 1)
				e.Tick(at(c.seconds))
			} else {
				play(e, c.keys, 0, c.seconds)
			}
			r := e.Result()
			if e.State() != Finished || r.Config != c.cfg || r.Duration.Seconds() != c.seconds {
				t.Fatalf("state %v, duration %v", e.State(), r.Duration)
			}
			if !near(r.WPM, c.wpm) || !near(r.Raw, c.raw) || !near(r.Accuracy, c.acc) {
				t.Errorf("wpm %.2f raw %.2f acc %.2f, want %.2f %.2f %.2f", r.WPM, r.Raw, r.Accuracy, c.wpm, c.raw, c.acc)
			}
			got := [4]int{r.Correct, r.Incorrect, r.Extra, r.Missed}
			if want := [4]int{c.correct, c.incorrect, c.extra, c.missed}; got != want {
				t.Errorf("counts %v, want %v", got, want)
			}
			checkTotals(t, e)
		})
	}
}

type key struct {
	at float64
	r  rune
}

func TestSamples(t *testing.T) {
	// One key in a second is a raw speed of 1/5*60 = 12.
	for _, c := range []struct {
		name, text string
		keys       []key
		want       []Sample
	}{
		{"long gap", "abcd", []key{{0, 'a'}, {0.5, 'b'}, {3.2, 'x'}, {3.9, '<'}, {4, 'c'}, {4.6, 'd'}}, []Sample{
			{1, 24, 24, 0}, {2, 12, 0, 0}, {3, 8, 0, 0}, {4, 6, 12, 1},
			{4.6, 4.0 / 5 / 4.6 * 60, 40, 0}, // 2 keys in 0.6 s
		}},
		{"0.5 s is long enough", "ab", []key{{0, 'a'}, {1.5, 'b'}}, []Sample{{1, 12, 12, 0}, {1.5, 16, 24, 0}}},
		{"0.4 s is dropped but its errors are kept", "ab", []key{{0, 'x'}, {1.1, 'y'}, {1.4, ' '}}, []Sample{{1, 0, 12, 3}}},
		{"under 1 s", "ab", []key{{0, 'a'}, {0.25, 'b'}}, []Sample{{0.25, 96, 96, 0}}},
		{"no time at all", "a", []key{{0, 'a'}}, []Sample{{0, 0, 0, 0}}},
		{"average counts finished words", "a b", []key{{0, 'a'}, {0.5, ' '}, {2, 'b'}}, []Sample{{1, 24, 24, 0}, {2, 12, 0, 0}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := text(t, StopOff, c.text)
			for _, k := range c.keys {
				press(e, k.r, at(k.at))
			}
			got := e.Result().Samples
			if len(got) != len(c.want) {
				t.Fatalf("got %+v, want %+v", got, c.want)
			}
			for i, w := range c.want {
				g := got[i]
				if !near(g.At, w.At) || !near(g.WPM, w.WPM) || !near(g.Raw, w.Raw) || g.Errors != w.Errors {
					t.Errorf("sample %d: got %+v, want %+v", i, g, w)
				}
			}
		})
	}
}

func TestConsistency(t *testing.T) {
	if !near(kogasa(0), 100) || !near(kogasa(0.1), 90) || !near(kogasa(0.5), 50.10) {
		t.Errorf("check values: %.3f %.3f %.3f", kogasa(0), kogasa(0.1), kogasa(0.5))
	}
	for _, c := range []struct {
		raw  []float64
		want float64
	}{
		{nil, 0}, {[]float64{0, 0}, 0}, {[]float64{70}, 100}, {[]float64{60, 60, 60}, 100},
		{[]float64{90, 110}, 90}, // spread 10, mean 100
		{[]float64{50, 150}, 50.10},
	} {
		var s []Sample
		for _, r := range c.raw {
			s = append(s, Sample{Raw: r})
		}
		if got := consistency(s); !near(got, c.want) {
			t.Errorf("%v: got %.3f, want %.2f", c.raw, got, c.want)
		}
	}
}

func TestValidity(t *testing.T) {
	for _, c := range []struct {
		name, text string
		keys       []key
		want       Validity
	}{
		{"1.99 s", "ab", []key{{0, 'a'}, {1.99, 'b'}}, TooShort},
		{"2 s", "abc", []key{{0, 'a'}, {1.5, 'b'}, {2, 'c'}}, Valid},
		{"too short wins", "a", []key{{0, 'x'}, {1, 'y'}, {1.5, ' '}}, TooShort},
		{"half idle", "ab", []key{{0, 'a'}, {2, 'b'}}, Valid},
		{"more than half idle", "ab", []key{{0, 'a'}, {3, 'b'}}, AFK},
		{"afk wins", "a", []key{{0, 'x'}, {4, ' '}}, AFK},
		{"deleting is not idle", "abc", []key{{0, 'a'}, {0.1, 'b'}, {1.5, '<'}, {2.5, '<'}, {2.8, 'b'}, {2.9, 'a'}, {2.95, '^'}, {2.96, 'a'}, {2.97, 'b'}, {3, 'c'}}, Valid},
		{"accuracy 50", "ab", []key{{0, 'x'}, {1, '<'}, {1.2, 'a'}, {1.4, 'x'}, {1.6, '<'}, {2, 'b'}}, Valid},
		{"accuracy under 50", "ab", []key{{0, 'x'}, {1, 'y'}, {2, ' '}}, LowAccuracy},
	} {
		e := text(t, StopOff, c.text)
		for _, k := range c.keys {
			press(e, k.r, at(k.at))
		}
		if r := e.Result(); e.State() != Finished || r.Validity != c.want {
			t.Errorf("%s: validity %v, want %v, accuracy %.1f, samples %+v", c.name, r.Validity, c.want, r.Accuracy, r.Samples)
		}
	}
}

// A caller that appends to a returned slice must not change the engine.
func TestWordIsClipped(t *testing.T) {
	e := text(t, StopOff, "cat")
	play(e, "cat<", 0, 1)
	_ = append(e.Word(0).Typed, 'z')
	e.Insert('t', at(2))
	if got := string(e.Word(0).Typed); got != "cat" {
		t.Errorf("typed %q", got)
	}
}

func FuzzEngine(f *testing.F) {
	f.Add(uint8(0), uint8(0), uint8(10), []byte("cat dog \x01\x02\x03\x04"))
	f.Add(uint8(1), uint8(1), uint8(12), []byte("cxat\xf0 dog\xf5 é"))
	f.Add(uint8(2), uint8(2), uint8(0), []byte("cat dog é日 a\x00\x05\xff\xfe\xfd"))
	f.Fuzz(func(t *testing.T, mode, stop, limit uint8, script []byte) {
		cfg := Config{Mode: Mode(mode % 4), Limit: int(limit), Stop: StopOnError(stop % 4)}
		e, err := New(cfg, &fakeSource{words: []string{"cat", "dog", "é日", "a"}, endless: limit%2 == 0 && cfg.Mode != ModeText})
		if err != nil {
			return
		}
		now := t0
		for i, b := range script {
			// The next byte picks the time step: mostly short, sometimes huge or backwards.
			step := byte(0)
			if i+1 < len(script) {
				step = script[i+1]
			}
			switch {
			case step == 255:
				now = now.AddDate(3000, 0, 0)
			case step > 250:
				now = now.Add(-time.Duration(step) * time.Second)
			case step > 240:
				now = now.Add(time.Duration(step) * 10 * time.Millisecond)
			default:
				now = now.Add(time.Duration(step) * time.Millisecond)
			}
			switch {
			case b < 3:
				e.Backspace(now)
			case b < 5:
				e.DeleteWord(now)
			case b < 7:
				e.Tick(now)
			case b >= 0x80:
				e.Insert([]rune("é日catdog \uFFFD")[int(b)%10], now)
			default:
				e.Insert(rune(b), now)
			}
			l := e.Live(now)
			finite(t, "live wpm", l.WPM, math.MaxFloat64)
			finite(t, "live accuracy", l.Accuracy, 100)
			if l.Elapsed < 0 || l.Remaining < 0 || l.Done < 0 || l.Done > e.Len() {
				t.Fatalf("live %+v", l)
			}
			if e.Current() < 0 || e.Current() > e.Len() {
				t.Fatalf("current %d of %d", e.Current(), e.Len())
			}
		}
		e.Tick(now.AddDate(1, 0, 0))
		checkTotals(t, e)
		checkResult(t, e)
	})
}

func finite(t *testing.T, name string, v, most float64) {
	t.Helper()
	if math.IsNaN(v) || v < 0 || v > most {
		t.Fatalf("%s is %v", name, v)
	}
}

func checkResult(t *testing.T, e *Engine) {
	t.Helper()
	r := e.Result()
	if e.State() != Finished {
		if e.State() == Running || r.Samples != nil {
			t.Fatalf("state %v, result %+v", e.State(), r)
		}
		return
	}
	finite(t, "wpm", r.WPM, r.Raw) // right characters can never outnumber all characters
	finite(t, "raw", r.Raw, math.MaxFloat64)
	finite(t, "accuracy", r.Accuracy, 100)
	finite(t, "consistency", r.Consistency, 100)
	if r.Duration < 0 || r.Duration > MaxDuration || min(r.Correct, r.Incorrect, r.Extra, r.Missed) < 0 {
		t.Fatalf("result %+v", r)
	}
	if r.Config.Mode == ModeTime && r.Duration != time.Duration(r.Config.Limit)*time.Second {
		t.Fatalf("duration %v", r.Duration)
	}
	errors, last := 0, -1.0
	for _, s := range r.Samples {
		finite(t, "sample wpm", s.WPM, math.MaxFloat64)
		finite(t, "sample raw", s.Raw, math.MaxFloat64)
		if s.At <= last {
			t.Fatalf("samples out of order: %+v", r.Samples)
		}
		last = s.At
		errors += s.Errors
	}
	if len(r.Samples) == 0 || errors != e.wrongKeys {
		t.Fatalf("%d samples with %d errors, want %d", len(r.Samples), errors, e.wrongKeys)
	}
}

// The cost of one key must be the same early and late in a test.
func BenchmarkInsert(b *testing.B) {
	for _, c := range []struct {
		name  string
		typed int
	}{{"start", 0}, {"after100000keys", 100000}} {
		b.Run(c.name, func(b *testing.B) {
			keys := []rune("cat ")
			var e *Engine
			i := 0
			restart := func() {
				e = newEngine(b, Config{Mode: ModeTime, Limit: 3600}, "cat")
				for i = range c.typed {
					e.Insert(keys[i%4], t0)
				}
				i = 0
			}
			restart()
			for b.Loop() {
				if i == 10000 { // stay near the length being measured
					b.StopTimer()
					restart()
					b.StartTimer()
				}
				if e.Insert(keys[i%4], t0) != Correct {
					b.Fatal("the key was not accepted")
				}
				i++
			}
		})
	}
}
