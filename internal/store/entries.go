// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package store

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
)

// Entry is a saved best with its key taken apart again.
type Entry struct {
	Mode                 string // "time" or "words"
	Limit                int
	Punctuation, Numbers bool
	Best
}

// Bests lists every best: time before words, then by limit, then plain, punctuation,
// numbers, both. Like Best, it never waits for the disk.
//
// Keys that Key could not have made are left out here, but they stay in the file.
func (s *Store) Bests() []Entry {
	s.bestsMu.RLock()
	defer s.bestsMu.RUnlock()
	list := make([]Entry, 0, len(s.bests))
	for key, b := range s.bests {
		if e, ok := parseKey(key); ok {
			e.Best = b
			list = append(list, e)
		}
	}
	slices.SortFunc(list, func(a, b Entry) int {
		// "time" comes before "words" in the alphabet too.
		return cmp.Or(cmp.Compare(a.Mode, b.Mode), cmp.Compare(a.Limit, b.Limit), cmp.Compare(a.extras(), b.extras()))
	})
	return list
}

// extras is the place of the entry among those with the same mode and limit.
func (e Entry) extras() int {
	n := 0
	if e.Punctuation {
		n++
	}
	if e.Numbers {
		n += 2
	}
	return n
}

// parseKey is the opposite of Key.
func parseKey(key string) (Entry, bool) {
	parts := strings.Split(key, "-")
	if len(parts) < 2 || parts[0] != "time" && parts[0] != "words" {
		return Entry{}, false
	}
	limit, err := strconv.Atoi(parts[1])
	spec, ok := options.Find(parts[0]) // the option with the limit has the name of the mode
	if err != nil || !ok || limit < spec.Min || limit > spec.Max {
		return Entry{}, false
	}
	e := Entry{Mode: parts[0], Limit: limit, Punctuation: slices.Contains(parts[2:], "p"), Numbers: slices.Contains(parts[2:], "n")}
	// Making the key again finds everything else that is odd, such as "time-030" or "time-30-n-p".
	return e, Key(e.Mode, e.Limit, e.Punctuation, e.Numbers) == key
}
