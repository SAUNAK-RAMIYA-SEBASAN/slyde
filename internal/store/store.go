// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

// Package store saves the settings and the personal bests as two small JSON files.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
)

const (
	settingsName = "settings.json"
	bestsName    = "bests.json"
)

// ErrBadValues means settings.json was fine, but some of its values were not allowed.
var ErrBadValues = errors.New("values that are not allowed")

// errUnreadable means settings.json is there, but what it says is not known.
var errUnreadable = errors.New("settings can't be read")

// errMissing means there is no settings.json.
var errMissing = errors.New("no settings yet")

// Store is safe for concurrent use.
type Store struct {
	mu       sync.Mutex       // held for a whole load or save
	dir      string           // "" means memory only
	unsaved  *options.Options // settings that are not on disk
	known    options.Options  // what this copy last loaded or saved
	bestsErr error            // a problem Open found in bests.json, reported by LoadOptions
	noSave   error            // why settings.json must not be written in this run, or nil

	// Changing bests needs both locks, reading it needs either one. So Best never waits
	// for the disk, and a save can read the map while Best does too.
	bestsMu sync.RWMutex // held only for a moment, never while using files
	bests   map[string]Best

	// bests.json as it was last read, if it had entries that make no sense, or nil.
	oddBests []byte
}

// Open always returns a usable store. With an error, it works in memory only.
//
// A damaged bests.json is not such an error. LoadOptions reports it, once.
func Open(dir string) (*Store, error) {
	s := &Store{bests: map[string]Best{}, known: options.Default()}
	if dir == "" {
		return s, errors.New("no folder for settings, so nothing will be saved")
	}
	// An absolute path keeps working if the current folder changes.
	abs, err := filepath.Abs(dir)
	if err == nil {
		err = os.MkdirAll(abs, 0o700)
	}
	if err != nil {
		return s, fmt.Errorf("open the settings folder, so nothing will be saved: %w", err)
	}
	s.dir = abs
	defer s.lock()() // a damaged file is renamed here, maybe while another copy saves
	s.bestsErr = s.mergeBests()
	for _, name := range []string{settingsName, bestsName} {
		removeLeftovers(filepath.Join(abs, name), time.Now())
	}
	return s, nil
}

// settingsFile is settings.json: a version, then the options at the same level.
type settingsFile struct {
	Version int `json:"version"`
	options.Options
}

// LoadOptions reads the saved settings. They are always usable, even with an error:
// whatever could not be read has its default value. A missing file is not an error.
//
// The error is ErrBadValues only if the file was read and some values were not allowed.
func (s *Store) LoadOptions() (options.Options, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	bestsErr := s.bestsErr
	s.bestsErr = nil

	if s.unsaved != nil {
		return *s.unsaved, bestsErr
	}
	if s.dir == "" {
		return options.Default(), bestsErr
	}
	defer s.lock()()
	o, badIDs, err := readSettings(filepath.Join(s.dir, settingsName))
	switch {
	case errors.Is(err, errMissing):
		err = nil
	case errors.Is(err, errUnreadable) || errors.Is(err, errStillThere):
		s.noSave = err
	case len(badIDs) > 0:
		err = fmt.Errorf("%s has %w, so defaults are used for: %s",
			settingsName, ErrBadValues, strings.Join(badIDs, ", "))
	}
	s.known = o
	return o, errors.Join(err, bestsErr)
}

// readSettings returns what is in the file, with defaults for the values it lists as bad.
// With an error, it returns the defaults. A damaged file is renamed.
func readSettings(path string) (o options.Options, badIDs []string, err error) {
	b, err := readPatiently(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return options.Default(), nil, errMissing
	case errors.Is(err, errDamaged):
		return options.Default(), nil, setAside(path, err)
	case err != nil:
		return options.Default(), nil, fmt.Errorf("%w, so they are left alone: %w", errUnreadable, err)
	}
	if err := checkVersion(b); err != nil {
		return options.Default(), nil, setAside(path, err)
	}

	f := settingsFile{Options: options.Default()}
	// checkVersion proved this is a JSON object, so the only error left is a value of the
	// wrong type. json skips that value, which leaves its default, and reads the rest.
	err = json.Unmarshal(b, &f)
	var wrongType *json.UnmarshalTypeError
	if err != nil && !errors.As(err, &wrongType) {
		return options.Default(), nil, setAside(path, fmt.Errorf("%w: %w", errDamaged, err))
	}

	o, badIDs = f.Options.Normalized()
	if wrongType != nil {
		badIDs = append(badIDs, wrongType.Field)
	}
	return o, badIDs, nil
}

// SaveOptions writes the options that changed since this copy last loaded or saved them, and
// keeps the file's values for the others, because the user or another copy may have changed
// those. If it fails, all of o is kept in memory and the next save tries again.
//
// If LoadOptions could not read the file, or it was damaged and could not be renamed, it is
// never written in this run. It is the user's only copy, and o is based on the defaults.
func (s *Store) SaveOptions(o options.Options) error {
	if _, badIDs := o.Normalized(); len(badIDs) > 0 {
		return fmt.Errorf("save settings: values not allowed for %s", strings.Join(badIDs, ", "))
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.unsaved = &o
	if s.dir == "" {
		return nil
	}
	if s.noSave != nil {
		return fmt.Errorf("save settings: the file is left alone in this run: %w", s.noSave)
	}
	defer s.lock()()
	path := filepath.Join(s.dir, settingsName)
	merged, err := s.mergeSettings(path, o)
	if err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	b, err := json.MarshalIndent(settingsFile{Version: fileVersion, Options: merged}, "", "  ")
	if err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	if err := writeFile(path, append(b, '\n')); err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	s.unsaved = nil
	// Not merged: the running copy does not use the values that came from the file.
	s.known = o
	return nil
}

// mergeSettings returns the file's options with this copy's changes in them.
func (s *Store) mergeSettings(path string, o options.Options) (options.Options, error) {
	merged, badIDs, err := readSettings(path)
	switch {
	case errors.Is(err, errMissing):
		return o, nil
	case errors.Is(err, errDamaged) && !errors.Is(err, errStillThere):
		return o, nil // it was renamed, so nothing is lost
	case err != nil:
		return o, err
	}
	for _, spec := range options.Specs() {
		value := o.Get(spec.ID)
		// A bad value in the file can't be kept, so ours is better than the default.
		if value != s.known.Get(spec.ID) || slices.Contains(badIDs, spec.ID) {
			if err := merged.Set(spec.ID, value); err != nil {
				return o, err
			}
		}
	}
	return merged, nil
}
