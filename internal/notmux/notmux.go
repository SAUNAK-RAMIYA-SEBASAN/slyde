// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

// Package notmux keeps slyde from starting tmux.
//
// Inside tmux, the colour check in github.com/charmbracelet/colorprofile runs `tmux info` and
// waits for it without a limit. lipgloss does that check while it is loaded, before main. slyde
// needs only 16 colours, so it has nothing to ask tmux.
//
// Go loads packages in the order of their import paths, once what they import is loaded. This
// one imports only os, and its path sorts before github.com/charmbracelet, so it is first.
package notmux

import "os"

func init() {
	os.Unsetenv("TMUX")
}
