// Package store saves the settings and the personal bests as two small JSON files.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
)

const (
	settingsName = "settings.json"
	bestsName    = "bests.json"
)

// Store is safe for concurrent use.
type Store struct {
	mu       sync.Mutex       // held for a whole load or save
	dir      string           // "" means memory only
	unsaved  *options.Options // settings that are not on disk
	bestsErr error            // a problem Open found in bests.json, reported by LoadOptions

	// Changing bests needs both locks, reading it needs either one. So Best never waits
	// for the disk, and a save can read the map while Best does too.
	bestsMu sync.RWMutex // held only for a moment, never while using files
	bests   map[string]Best
}

// Open always returns a usable store. With an error, it works in memory only.
//
// A damaged bests.json is not such an error. LoadOptions reports it, once.
func Open(dir string) (*Store, error) {
	s := &Store{bests: map[string]Best{}}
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
	o, err := loadSettings(filepath.Join(s.dir, settingsName))
	return o, errors.Join(err, bestsErr)
}

func loadSettings(path string) (options.Options, error) {
	b, err := readSmall(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return options.Default(), nil
	case errors.Is(err, errDamaged):
		return options.Default(), setAside(path, err)
	case err != nil:
		return options.Default(), fmt.Errorf("read settings, so the defaults are used: %w", err)
	}
	if err := checkVersion(b); err != nil {
		return options.Default(), setAside(path, err)
	}

	f := settingsFile{Options: options.Default()}
	// checkVersion proved this is a JSON object, so the only error left is a value of the
	// wrong type. json skips that value, which leaves its default, and reads the rest.
	err = json.Unmarshal(b, &f)
	var wrongType *json.UnmarshalTypeError
	if err != nil && !errors.As(err, &wrongType) {
		return options.Default(), setAside(path, fmt.Errorf("%w: %w", errDamaged, err))
	}

	fixed, badIDs := f.Options.Normalized()
	if wrongType != nil {
		badIDs = append(badIDs, wrongType.Field)
	}
	if len(badIDs) > 0 {
		return fixed, fmt.Errorf("%s has values that are not allowed, so defaults are used for: %s",
			settingsName, strings.Join(badIDs, ", "))
	}
	return fixed, nil
}

// SaveOptions writes the settings. If that fails, they are kept in memory.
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
	b, err := json.MarshalIndent(settingsFile{Version: fileVersion, Options: o}, "", "  ")
	if err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	if err := writeFile(filepath.Join(s.dir, settingsName), append(b, '\n')); err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	s.unsaved = nil
	return nil
}
