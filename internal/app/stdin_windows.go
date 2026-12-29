// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package app

import (
	"os"

	"golang.org/x/sys/windows"
)

// useConsoleForKeys makes the console standard input again after text was piped in.
//
// Bubble Tea can only cancel a console read when the console is os.Stdin. Without this,
// slyde would read keys but hang when quitting. See docs/ERRORS.md.
func useConsoleForKeys() error {
	f, err := os.OpenFile("CONIN$", os.O_RDWR, 0)
	if err != nil {
		return err
	}
	if err := windows.SetStdHandle(windows.STD_INPUT_HANDLE, windows.Handle(f.Fd())); err != nil {
		_ = f.Close()
		return err
	}
	os.Stdin = f
	return nil
}
