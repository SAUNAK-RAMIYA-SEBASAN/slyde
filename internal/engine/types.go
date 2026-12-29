// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

// Package engine holds the typing rules and the scoring. It knows nothing about terminals.
package engine

import "time"

type Mode int

const (
	ModeTime Mode = iota
	ModeWords
	ModeText // the user's own file or piped text
)

type StopOnError int

const (
	StopOff StopOnError = iota
	StopLetter
	StopWord
)

type Config struct {
	Mode  Mode
	Limit int // seconds in ModeTime, words in ModeWords, ignored in ModeText
	Stop  StopOnError
}

// WordSource returns ok=false when it has no more words.
type WordSource interface {
	Next() (word string, ok bool)
}

type State int

const (
	Idle State = iota
	Running
	Finished
)

type Outcome int

const (
	Ignored Outcome = iota // nothing counted, no sound
	Correct
	Wrong // counted as a mistake, whether or not it was added
	Deleted
)

type Word struct {
	Target    []rune // read only
	Typed     []rune // read only
	Committed bool
	Blocked   bool // the last key was wrong and stop on error refused it
}

type Live struct {
	Elapsed   time.Duration
	Remaining time.Duration // ModeTime only
	Done      int           // committed words
	Total     int           // 0 in ModeTime
	WPM       float64
	Accuracy  float64
}

type Sample struct {
	At     float64 // seconds since start
	WPM    float64 // average so far
	Raw    float64 // speed in this second alone
	Errors int     // mistakes in this second
}

type Validity int

const (
	Valid Validity = iota
	TooShort
	AFK
	LowAccuracy
)

type Result struct {
	Config      Config
	Duration    time.Duration
	WPM         float64
	Raw         float64
	Accuracy    float64 // 0 to 100
	Consistency float64 // 0 to 100
	Correct     int
	Incorrect   int
	Extra       int
	Missed      int
	Samples     []Sample
	Validity    Validity
}
