// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package source

import (
	"strings"
	"testing"
	"time"
)

// A hostile file at the size limit must not take long to clean.
func TestHostileFilesAreFast(t *testing.T) {
	// In UTF-16 every character here takes 3 bytes once converted, which is the most it can grow.
	fits := "\xfe\xff" + strings.Repeat("\x65\xe5", MaxBytes/3)
	if _, err := FromReader(strings.NewReader(fits), "x"); err != nil {
		t.Errorf("utf-16 that just fits: %v", err)
	}
	for name, unit := range map[string]string{
		"escapes":         "\x1b",
		"colours":         "\x1b[31ma",
		"open title":      "\x1b]0;",
		"marks":           "\u0301",
		"mixed marks":     "\u0301\u0323",
		"letter and mark": "e\u0301",
		"hangul":          "\u1100\u1161\u11a8",
		"expands in NFC":  "\U0001D160",
		"ellipsis":        "…",
		"invisible":       "\u200b",
		"emoji":           "😀",
		"spaces":          " ",
		"short words":     "a ",
		"one long word":   "a",
	} {
		in := strings.Repeat(unit, MaxBytes/len(unit))
		start := time.Now()
		_, err := FromReader(strings.NewReader(in), "x")
		took := time.Since(start)
		t.Logf("%-16s %8v  %v", name, took.Round(time.Millisecond), err)
		if took > 5*time.Second {
			t.Errorf("%s took %v", name, took)
		}
	}
}
