// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package app

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

const checkSizeEvery = 500 * time.Millisecond

// packSize puts a size in one number, so it can be read and written in one go.
func packSize(w, h int) uint64 { return uint64(uint32(w))<<32 | uint64(uint32(h)) }

// watchSize tells the app the real window size when it missed a change. Reports can get
// lost, for example when a new font size and a window manager resize the window at nearly
// the same time. It stops when stop is closed.
func watchSize(stop <-chan struct{}, every time.Duration, size func() (w, h int, err error), drawn func() uint64, send func(tea.Msg)) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
		}
		w, h, err := size()
		if err != nil || w <= 0 || h <= 0 || packSize(w, h) == drawn() {
			continue
		}
		send(tea.WindowSizeMsg{Width: w, Height: h})
	}
}
