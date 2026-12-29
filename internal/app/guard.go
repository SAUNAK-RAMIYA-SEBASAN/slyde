// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package app

import (
	"reflect"
	"runtime/debug"

	tea "charm.land/bubbletea/v2"
)

var cmdType = reflect.TypeFor[tea.Cmd]()

// guard makes a command report a crash as a message, so it is logged like any other.
// Bubble Tea would print the whole stack on the user's terminal instead.
func guard(cmd tea.Cmd) tea.Cmd {
	if cmd == nil {
		return nil
	}
	return func() (msg tea.Msg) {
		defer func() {
			if r := recover(); r != nil {
				msg = crashMsg{r, debug.Stack()}
			}
		}()
		return guardInside(cmd())
	}
}

// guardInside guards the commands in the lists that tea.Batch and tea.Sequence make.
// The type behind tea.Sequence is private, so this goes by shape.
func guardInside(msg tea.Msg) tea.Msg {
	list := reflect.ValueOf(msg)
	if msg == nil || list.Kind() != reflect.Slice || list.Type().Elem() != cmdType {
		return msg
	}
	safe := reflect.MakeSlice(list.Type(), list.Len(), list.Len())
	for i := range list.Len() {
		safe.Index(i).Set(reflect.ValueOf(guard(list.Index(i).Interface().(tea.Cmd))))
	}
	return safe.Interface()
}
