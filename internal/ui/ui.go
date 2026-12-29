// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

// Package ui holds the small types shared by every screen.
package ui

import tea "charm.land/bubbletea/v2"

// Zone is a clickable area.
type Zone struct {
	X, Y, W, H int
	Action     Action
}

// Frame is one finished picture. Content is exactly the size asked for.
type Frame struct {
	Content string
	Cursor  *tea.Cursor // nil hides it
	Zones   []Zone
}

// ActionKind says what a screen wants the app to do.
type ActionKind int

const (
	None    ActionKind = iota
	Close              // leave this screen
	Set                // change option ID to Value
	Restart            // new words
	Repeat             // same words again
	Open               // open screen ID: "palette", "settings", "help", "bests"; for "palette", Value may name the option to open it at
	Look               // ID: "single" or "default"
	Quit
)

// Action is a request from a screen to the app.
type Action struct {
	Kind      ActionKind
	ID, Value string
}

// Hit returns the action at a cell. The last matching zone wins, so later zones sit on top.
func Hit(zones []Zone, x, y int) (Action, bool) {
	for i := len(zones) - 1; i >= 0; i-- {
		z := zones[i]
		if x >= z.X && x < z.X+z.W && y >= z.Y && y < z.Y+z.H {
			return z.Action, true
		}
	}
	return Action{}, false
}
