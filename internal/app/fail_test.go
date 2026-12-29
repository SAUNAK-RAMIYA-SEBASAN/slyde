// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package app

import (
	"errors"
	"io"
	"os"
	"testing"
)

func TestFailPrintsPlainText(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	fail(errors.New("details are in /tmp/h\x1b]0;PWNED\x07\u202e/slyde.log"))
	os.Stderr = old
	w.Close()
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if want := "slyde: details are in /tmp/h/slyde.log\n"; string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
