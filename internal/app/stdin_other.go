//go:build !windows

package app

// useConsoleForKeys does nothing here: Bubble Tea opens the terminal itself.
func useConsoleForKeys() error { return nil }
