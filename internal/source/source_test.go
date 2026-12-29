// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package source

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"time"
	"unicode"
	"unicode/utf8"
)

func TestClean(t *testing.T) {
	for _, c := range []struct {
		name, in, want string
		err            error
	}{
		{name: "plain", in: "hello world", want: "hello world"},
		{name: "byte order mark", in: "\uFEFFhi", want: "hi"},
		{name: "nul", in: "a\x00b", err: ErrNotUTF8},
		{name: "invalid", in: "a\xffb", err: ErrNotUTF8},
		{name: "utf-16 little endian", in: "\xff\xfeh\x00i\x00", want: "hi"},
		{name: "utf-16 big endian", in: "\xfe\xff\x00h\x00i", want: "hi"},
		{name: "utf-16 pair", in: "\xfe\xff\xd8\x40\xdc\x0b", want: "\U0002000B"},
		{name: "utf-16 is cleaned too", in: "\xff\xfe\x1b\x00[\x00m\x00a\x00\x19\x20", want: "a'"},
		{name: "utf-16 real U+FFFD", in: "\xfe\xff\xff\xfd", want: ""},
		{name: "utf-16 odd length", in: "\xff\xfeh\x00i", err: ErrNotUTF8},
		{name: "utf-16 half pair at the end", in: "\xfe\xff\xd8\x40", err: ErrNotUTF8},
		{name: "utf-16 half pair", in: "\xfe\xff\xd8\x40\x00a", err: ErrNotUTF8},
		{name: "utf-16 second half first", in: "\xfe\xff\xdc\x0b\xd8\x40", err: ErrNotUTF8},
		{name: "utf-16 nul", in: "\xff\xfeh\x00\x00\x00", err: ErrNotUTF8},
		{name: "utf-16 without a mark", in: "h\x00i\x00", err: ErrNotUTF8},
		{name: "utf-32", in: "\xff\xfe\x00\x00h\x00\x00\x00", err: ErrNotUTF8},
		{name: "emoji", in: "a😀b", want: "ab"},
		{name: "red heart", in: "love \u2764\ufe0f it", want: "love  it"},
		{name: "skin tone", in: "hi\U0001F44B\U0001F3FD", want: "hi"},
		{name: "family", in: "\U0001F468\u200d\U0001F469\u200d\U0001F467x", want: "x"},
		{name: "flag", in: "\U0001F1EE\U0001F1F3x", want: "x"},
		{name: "keycap", in: "1\ufe0f\u20e3", want: "1"},
		{name: "keyboard symbols stay", in: "a+b=c $5 ^ ` | ~ <>", want: "a+b=c $5 ^ ` | ~ <>"},
		{name: "colour", in: "\x1b[31mred\x1b[0m", want: "red"},
		{name: "window title", in: "a\x1b]0;owned\x07b", want: "ab"},
		{name: "link", in: "\x1b]8;;http://x.y\x1b\\link\x1b]8;;\x1b\\", want: "link"},
		{name: "clipboard", in: "\x1b]52;c;aGk=\x07ok", want: "ok"},
		{name: "8-bit escape", in: "\u009bx", want: "x"},
		{name: "join accents", in: "cafe\u0301", want: "caf\u00e9"},
		{name: "quotes", in: "‘a’ “b” ‚c‛ „d‟", want: `'a' "b" 'c' "d"`},
		{name: "dashes", in: "a‐b‑c‒d–e—f―g−h", want: "a-b-c-d-e-f-g-h"},
		{name: "ellipsis", in: "so…", want: "so..."},
		{name: "spaces", in: "a\u00a0b\u2003c\u202fd\u3000e\u2028f", want: "a b c d e f"},
		{name: "white space", in: "a\tb\nc\rd", want: "a b c d"},
		{name: "control", in: "a\x07b\x08c\x7fd\u0085e", want: "abcde"},
		{name: "invisible", in: "a\u200bb\u202ec\u00add\u2060e", want: "abcde"},
		{name: "devanagari", in: "हिन्दी", err: ErrUnsupported},
		{name: "mark with no joined form", in: "x\u0301", err: ErrUnsupported},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := clean(c.in)
			if got != c.want || !errors.Is(err, c.err) {
				t.Errorf("got %q, %v; want %q, %v", got, err, c.want, c.err)
			}
		})
	}
}

func TestSplit(t *testing.T) {
	long := strings.Repeat("é", MaxWordRunes)
	got, cutOff := split("  a  " + long + long + "b  ")
	if !slices.Equal(got, []string{"a", long, long, "b"}) || cutOff {
		t.Errorf("got %q, %v", got, cutOff)
	}
	for _, c := range []struct {
		n    int
		want bool
	}{{MaxWords, false}, {MaxWords + 1, true}} {
		got, cutOff := split(strings.Repeat("a ", c.n))
		if len(got) != MaxWords || cutOff != c.want {
			t.Errorf("%d words: got %d, truncated %v", c.n, len(got), cutOff)
		}
	}
}

func TestFromReader(t *testing.T) {
	got, err := FromReader(strings.NewReader("one two"), "stdin")
	if err != nil || got.Name != "stdin" || !slices.Equal(got.Words, []string{"one", "two"}) {
		t.Errorf("got %+v, %v", got, err)
	}
	for _, c := range []struct {
		name string
		in   io.Reader
		want error
	}{
		{"empty", strings.NewReader(""), ErrEmpty},
		{"only white space", strings.NewReader(" \n\t"), ErrEmpty},
		{"only an escape code", strings.NewReader("\x1b[2J"), ErrEmpty},
		{"one byte too many", strings.NewReader(strings.Repeat("a", MaxBytes+1)), ErrTooLarge},
		{"endless", endless{}, ErrTooLarge},
		{"only emoji", strings.NewReader("😀 😀"), ErrEmpty},
		// 2 bytes each in UTF-16, 3 in UTF-8.
		{"utf-16 that grows too large", strings.NewReader("\xfe\xff" + strings.Repeat("\x65\xe5", MaxBytes/3+1)), ErrTooLarge},
		{"broken", iotest.ErrReader(io.ErrClosedPipe), io.ErrClosedPipe},
	} {
		if got, err := FromReader(c.in, "x"); !errors.Is(err, c.want) || got.Words != nil {
			t.Errorf("%s: got %d words, %v; want %v", c.name, len(got.Words), err, c.want)
		}
	}
	if got, err := FromReader(strings.NewReader(strings.Repeat("a", MaxBytes)), "x"); err != nil || !got.Truncated {
		t.Errorf("exactly 1 MiB: %v, truncated %v", err, got.Truncated)
	}
}

type endless struct{}

func (endless) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 'a'
	}
	return len(p), nil
}

func TestName(t *testing.T) {
	for in, want := range map[string]string{
		"notes.txt":              "notes.txt",
		"\x1b[31mred\x1b[0m.txt": "red.txt",
		"a\n b.txt":              "a b.txt",
		"bad\xff":                fallbackName,
		"":                       fallbackName,
		strings.Repeat("é", 60):  strings.Repeat("é", 40),
	} {
		if got := cleanName(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "my text.txt")
	if err := os.WriteFile(path, []byte("one\r\ntwo\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := FromFile(path)
	if err != nil || got.Name != "my text.txt" || !slices.Equal(got.Words, []string{"one", "two"}) {
		t.Errorf("got %+v, %v", got, err)
	}
	want := "can't use " + cleanName(filepath.Base(dir)) + ": it is a folder, not a text file"
	if _, err := FromFile(dir); err == nil || err.Error() != want {
		t.Errorf("folder: got %v, want %s", err, want)
	}
	for _, mode := range []fs.FileMode{fs.ModeNamedPipe, fs.ModeSocket, fs.ModeDevice, fs.ModeIrregular} {
		if err := checkKind(mode); !errors.Is(err, ErrNotRegular) {
			t.Errorf("%v: %v", mode, err)
		}
	}
	// Escape codes in a missing file's name must not reach the error text.
	_, err = FromFile(filepath.Join(dir, "\x1b[31mgone\x07.txt"))
	if err == nil || strings.ContainsFunc(err.Error(), unicode.IsControl) || strings.Contains(err.Error(), dir) {
		t.Errorf("unsafe error text: %q", err)
	}
	if _, err = FromFile(filepath.Join(dir, "gone.txt")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing file: %v", err)
	}
	if _, err = FromFile(""); err == nil {
		t.Error("an empty path was accepted")
	}
}

func TestDevicesDoNotBlock(t *testing.T) {
	devices := []string{"/dev/zero", "/dev/tty", "/dev/null"}
	if runtime.GOOS == "windows" {
		devices = []string{"NUL", "CON", "CONIN$", "COM1", `\\.\pipe\slyde-none`}
	}
	for _, d := range devices {
		done := make(chan error, 1)
		go func() {
			_, err := FromFile(d)
			done <- err
		}()
		select {
		case err := <-done:
			if err == nil {
				t.Errorf("%s was accepted", d)
			}
			t.Logf("%s: %v", d, err)
		case <-time.After(5 * time.Second):
			t.Errorf("%s blocked", d)
		}
	}
}

func TestList(t *testing.T) {
	text := Text{Words: []string{"a", "b"}}
	for range 2 { // a new list starts again
		l := NewWords(text)
		for _, want := range text.Words {
			if got, ok := l.Next(); got != want || !ok {
				t.Errorf("got %q, %v", got, ok)
			}
		}
		for range 2 {
			if got, ok := l.Next(); got != "" || ok {
				t.Errorf("past the end: %q, %v", got, ok)
			}
		}
	}
}

func FuzzClean(f *testing.F) {
	for _, s := range []string{
		"hello world", "\uFEFFa", "\x1b[31mred", "\x1b\xc3\xa9", "\x1b]0;é\x07x", "e\u0301", "a\u200b\u0301",
		"\u009b31m", "…—“”", "\x00", "\xff", "\x1b", "\x1bP", "é\x1bé\u202e",
		"\xff\xfeh\x00i\x00", "\xfe\xff\x00h\xd8\x3d\xde\x00", "\xfe\xff\xd8", "h\x00i\x00", "\x00h\x00i",
		"a😀b", "\u2764\ufe0f x", "1\ufe0f\u20e3", "\U0001F44B\U0001F3FDx", strings.Repeat("ab", 100),
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		checkClean(t, b)
		// The same bytes again as UTF-16, which the fuzzer would seldom find alone.
		checkClean(t, append([]byte("\xff\xfe"), b...))
		checkClean(t, append([]byte("\xfe\xff"), b...))
	})
}

func checkClean(t *testing.T, b []byte) {
	t.Helper()
	if name := cleanName(string(b)); name == "" || !safe(name) || utf8.RuneCountInString(name) > maxNameRunes {
		t.Errorf("bad name %q", name)
	}
	text, err := FromReader(bytes.NewReader(b), string(b))
	if err != nil {
		if !safe(err.Error()) {
			t.Errorf("unsafe error %q", err)
		}
		return
	}
	if len(text.Words) == 0 || len(text.Words) > MaxWords {
		t.Errorf("%d words", len(text.Words))
	}
	for _, w := range text.Words {
		if n := utf8.RuneCountInString(w); !safe(w) || strings.Contains(w, " ") || n == 0 || n > MaxWordRunes {
			t.Errorf("bad word %q", w)
		}
	}
}

func safe(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsFunc(s, func(r rune) bool {
		return unicode.In(r, unicode.Cc, unicode.Cf, unicode.M, unicode.So) || r >= 0x1F3FB && r <= 0x1F3FF || unicode.IsSpace(r) && r != ' '
	})
}
