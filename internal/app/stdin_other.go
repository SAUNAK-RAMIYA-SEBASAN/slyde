// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

//go:build !windows

package app

// useConsoleForKeys does nothing here: Bubble Tea opens the terminal itself.
func useConsoleForKeys() error { return nil }
