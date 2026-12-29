// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

// Package source reads the user's own text and makes it safe to show and type.
package source

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
	"golang.org/x/text/unicode/norm"
)

const (
	MaxBytes     = 1 << 20
	MaxWords     = 5000
	MaxWordRunes = 64

	maxNameRunes = 40
	fallbackName = "text" // for a name that cannot be shown
)

var (
	ErrNotRegular  = errors.New("not a regular file")
	ErrTooLarge    = errors.New("text is larger than 1 MiB")
	ErrNotUTF8     = errors.New("not UTF-8 text")
	ErrEmpty       = errors.New("no words to type")
	ErrUnsupported = errors.New("this script needs combined characters, which slyde can't handle yet")
)

// Text is a cleaned text, split into words.
type Text struct {
	Name      string // cleaned base name, at most 40 runes; "stdin" for a pipe
	Words     []string
	Truncated bool // only the first MaxWords words were kept
}

// FromFile reads a text file. Its errors are safe to print, whatever the file is called.
func FromFile(path string) (Text, error) {
	name := cleanName(filepath.Base(path))
	t, err := readFile(path, name)
	if err != nil {
		return Text{}, fmt.Errorf("can't use %s: %w", name, withoutPath(err))
	}
	return t, nil
}

var errFolder = errors.New("it is a folder, not a text file")

func readFile(path, name string) (Text, error) {
	// Look before opening: opening a pipe can block for ever.
	info, err := os.Stat(path)
	if err != nil {
		return Text{}, err
	}
	if err := checkKind(info.Mode()); err != nil {
		return Text{}, err
	}
	f, err := os.Open(path)
	if err != nil {
		return Text{}, err
	}
	defer f.Close()
	// Look again, in case the file was swapped in between.
	if info, err = f.Stat(); err != nil {
		return Text{}, err
	}
	if err := checkKind(info.Mode()); err != nil {
		return Text{}, err
	}
	return read(f, name)
}

// checkKind accepts regular files only. A folder gets its own message, because
// it is the likely mistake and "not a regular file" does not explain it.
func checkKind(mode fs.FileMode) error {
	switch {
	case mode.IsDir():
		return errFolder
	case !mode.IsRegular():
		return ErrNotRegular
	}
	return nil
}

// withoutPath drops the raw path from a file error, because it can hold escape codes.
func withoutPath(err error) error {
	if pe, ok := errors.AsType[*fs.PathError](err); ok {
		return pe.Err
	}
	return err
}

// FromReader reads text from r until it ends.
func FromReader(r io.Reader, name string) (Text, error) {
	name = cleanName(name)
	t, err := read(r, name)
	if err != nil {
		return Text{}, fmt.Errorf("can't use %s: %w", name, withoutPath(err))
	}
	return t, nil
}

func read(r io.Reader, name string) (Text, error) {
	b, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return Text{}, err
	}
	if len(b) > MaxBytes {
		return Text{}, ErrTooLarge
	}
	s, err := clean(string(b))
	if err != nil {
		return Text{}, err
	}
	t := Text{Name: name}
	t.Words, t.Truncated = split(s)
	if len(t.Words) == 0 {
		return Text{}, ErrEmpty
	}
	return t, nil
}

// typeable maps characters that keyboards do not have to ones that they do.
var typeable = strings.NewReplacer(
	"‘", "'", "’", "'", "‚", "'", "‛", "'",
	"“", `"`, "”", `"`, "„", `"`, "‟", `"`,
	"‐", "-", "‑", "-", "‒", "-", "–", "-", "—", "-", "―", "-", "−", "-",
	"…", "...",
)

// clean makes text safe and typeable. The only white space left is the plain space.
// The order of the steps matters; see CONTRACT.md, section 6.
func clean(s string) (string, error) {
	s, err := decode(s)
	if err != nil {
		return "", err
	}
	if strings.ContainsRune(s, 0) || !utf8.ValidString(s) {
		return "", ErrNotUTF8
	}
	// Strip can cut a character in half when an escape code is broken.
	s = strings.ToValidUTF8(ansi.Strip(s), "")
	s = typeable.Replace(norm.NFC.String(s))
	s = strings.Map(cleanRune, s)
	if strings.ContainsFunc(s, unicode.IsMark) {
		return "", ErrUnsupported
	}
	return s, nil
}

// decode removes the byte order mark, and turns UTF-16 into UTF-8 if the mark says so.
func decode(s string) (string, error) {
	switch {
	case strings.HasPrefix(s, "\xff\xfe"):
		return fromUTF16(s[2:], binary.LittleEndian)
	case strings.HasPrefix(s, "\xfe\xff"):
		return fromUTF16(s[2:], binary.BigEndian)
	}
	return strings.TrimPrefix(s, "\uFEFF"), nil
}

func fromUTF16(s string, order binary.ByteOrder) (string, error) {
	if len(s)%2 != 0 {
		return "", ErrNotUTF8
	}
	b := []byte(s)
	var out strings.Builder
	for i := 0; i < len(b); i += 2 {
		r := rune(order.Uint16(b[i:]))
		if utf16.IsSurrogate(r) {
			// Half of a pair. It means nothing without the other half.
			i += 2
			if i == len(b) {
				return "", ErrNotUTF8
			}
			if r = utf16.DecodeRune(r, rune(order.Uint16(b[i:]))); r == utf8.RuneError {
				return "", ErrNotUTF8
			}
		}
		out.WriteRune(r)
	}
	if out.Len() > MaxBytes {
		return "", ErrTooLarge
	}
	return out.String(), nil
}

// isPicture reports emoji, other symbols, and the invisible marks that style them.
func isPicture(r rune) bool {
	return unicode.Is(unicode.So, r) ||
		r >= 0x1F3FB && r <= 0x1F3FF || // skin tones
		r >= 0xFE00 && r <= 0xFE0F || // variation selectors
		r == 0x20E3 // keycap
}

// cleanRune turns every kind of space into a plain one and drops what cannot be typed.
func cleanRune(r rune) rune {
	switch {
	case isPicture(r):
		return -1
	case r == '\t', r == '\n', r == '\r', unicode.In(r, unicode.Z):
		return ' '
	case unicode.In(r, unicode.Cc, unicode.Cf):
		return -1
	}
	return r
}

func cleanName(name string) string {
	s, err := clean(name)
	if err != nil {
		return fallbackName
	}
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		return fallbackName
	}
	head, _ := cut(s, maxNameRunes)
	return strings.TrimSpace(head)
}

// split cuts cleaned text into words. truncated means that some words were left out.
func split(s string) (words []string, truncated bool) {
	for w := range strings.FieldsSeq(s) {
		for w != "" {
			if len(words) == MaxWords {
				return words, true
			}
			var piece string
			piece, w = cut(w, MaxWordRunes)
			words = append(words, piece)
		}
	}
	return words, false
}

// cut splits s after n runes.
func cut(s string, n int) (head, tail string) {
	for i := range s {
		if n == 0 {
			return s[:i], s[i:]
		}
		n--
	}
	return s, ""
}

// List hands out the words of a text in order.
type List struct {
	words []string
	next  int
}

// NewWords returns the words of t from the beginning.
func NewWords(t Text) *List { return &List{words: t.Words} }

// Next returns the next word, or false when there are no more.
func (l *List) Next() (string, bool) {
	if l.next >= len(l.words) {
		return "", false
	}
	l.next++
	return l.words[l.next-1], true
}
