// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const (
	maxBests = 500
	maxKey   = 64 // bytes
)

// Best is the best result for one kind of test.
type Best struct {
	WPM         float64   `json:"wpm"`
	Raw         float64   `json:"raw"`
	Accuracy    float64   `json:"accuracy"`
	Consistency float64   `json:"consistency"`
	At          time.Time `json:"at"`
	MaxAccuracy float64   `json:"max_accuracy"` // best accuracy ever, maybe from another test
}

// Key names one kind of test, such as "time-30" or "words-50-p-n".
func Key(mode string, limit int, punctuation, numbers bool) string {
	key := mode + "-" + strconv.Itoa(limit)
	if punctuation {
		key += "-p"
	}
	if numbers {
		key += "-n"
	}
	return key
}

// valid says whether b can be saved and compared.
func (b Best) valid() bool {
	for _, v := range []float64{b.WPM, b.Raw, b.Accuracy, b.Consistency, b.MaxAccuracy} {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return false
		}
	}
	// JSON can't hold other years, and one bad time would block every later save.
	year := b.At.UTC().Year()
	return year >= 0 && year <= 9999
}

func (b Best) beats(other Best) bool {
	if b.WPM != other.WPM {
		return b.WPM > other.WPM
	}
	return b.Accuracy > other.Accuracy
}

// Best returns the best for key. It never waits for a save that is running.
func (s *Store) Best(key string) (Best, bool) {
	s.bestsMu.RLock()
	defer s.bestsMu.RUnlock()
	b, ok := s.bests[key]
	return b, ok
}

// Submit records a finished test and says whether it is a new best. previous is the best
// before it, or zero if there was none. b.MaxAccuracy is ignored and worked out here.
// If saving fails, the best is kept in memory and saved with the next one.
func (s *Store) Submit(key string, b Best) (isBest bool, previous Best, err error) {
	b.At = b.At.UTC()
	b.MaxAccuracy = b.Accuracy
	if key == "" || len(key) > maxKey {
		return false, Best{}, errors.New("save best: bad name for the kind of test")
	}
	if !b.valid() {
		return false, Best{}, errors.New("save best: the result has numbers that make no sense")
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	defer s.lock()()
	// Another copy of slyde may have saved something since we last looked.
	readErr := s.mergeBests()

	previous, had := s.bests[key]
	isBest = !had || b.beats(previous)
	next := previous
	if isBest {
		next = b
	}
	next.MaxAccuracy = max(previous.MaxAccuracy, b.Accuracy)
	s.bestsMu.Lock()
	s.bests[key] = next
	dropOldest(s.bests, key)
	s.bestsMu.Unlock()

	if s.dir == "" {
		return isBest, previous, nil
	}
	// A file that is there but can't be read must not be written over, and neither must a
	// damaged one that could not be renamed. The next Submit tries again and saves this too.
	if readErr != nil && (!errors.Is(readErr, errDamaged) || errors.Is(readErr, errStillThere)) {
		return isBest, previous, fmt.Errorf("save best: %w", readErr)
	}
	if s.oddBests != nil {
		if err := copyAside(filepath.Join(s.dir, bestsName), s.oddBests); err != nil {
			return isBest, previous, fmt.Errorf("save best: %w", err)
		}
	}
	if err := s.saveBests(key); err != nil {
		return isBest, previous, fmt.Errorf("save best: %w", err)
	}
	if readErr != nil {
		return isBest, previous, readErr
	}
	return isBest, previous, nil
}

// mergeBests reads bests.json and keeps the better of each pair in memory.
func (s *Store) mergeBests() error {
	if s.dir == "" {
		return nil
	}
	s.oddBests = nil
	path := filepath.Join(s.dir, bestsName)
	b, err := readPatiently(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	var onDisk map[string]Best
	var leftOut int
	if err == nil {
		onDisk, leftOut, err = parseBests(b)
	}
	if errors.Is(err, errDamaged) {
		return setAside(path, err)
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", bestsName, err)
	}
	if leftOut > 0 {
		s.oddBests = b
	}

	s.bestsMu.Lock()
	defer s.bestsMu.Unlock()
	for key, theirs := range onDisk {
		ours, ok := s.bests[key]
		merged := theirs
		if ok && ours.beats(theirs) {
			merged = ours
		}
		merged.MaxAccuracy = max(ours.MaxAccuracy, theirs.MaxAccuracy)
		s.bests[key] = merged
	}
	return nil
}

// parseBests reads the file's contents. Entries that make no sense are left out and counted.
func parseBests(b []byte) (bests map[string]Best, leftOut int, err error) {
	if err := checkVersion(b); err != nil {
		return nil, 0, err
	}
	var f struct {
		Bests map[string]json.RawMessage `json:"bests"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, 0, fmt.Errorf("%w: %w", errDamaged, err)
	}
	out := make(map[string]Best, len(f.Bests))
	for key, raw := range f.Bests {
		var best Best
		if json.Unmarshal(raw, &best) != nil || !best.valid() || key == "" || len(key) > maxKey {
			continue
		}
		best.MaxAccuracy = max(best.MaxAccuracy, best.Accuracy)
		out[key] = best
	}
	return out, len(f.Bests) - len(out), nil
}

// saveBests writes every best. keep is never dropped to make room.
func (s *Store) saveBests(keep string) error {
	for {
		b, err := json.Marshal(struct {
			Version int             `json:"version"`
			Bests   map[string]Best `json:"bests"`
		}{fileVersion, s.bests})
		if err != nil {
			return err
		}
		// 500 bests with long numbers are bigger than a file we would read back.
		if len(b) < maxFile || len(s.bests) <= 1 {
			return writeFile(filepath.Join(s.dir, bestsName), append(b, '\n'))
		}
		s.bestsMu.Lock()
		dropOne(s.bests, keep)
		s.bestsMu.Unlock()
	}
}

func dropOldest(bests map[string]Best, keep string) {
	for len(bests) > maxBests {
		dropOne(bests, keep)
	}
}

// dropOne removes the oldest best other than keep.
func dropOne(bests map[string]Best, keep string) {
	oldest := ""
	for key, b := range bests {
		if key != keep && (oldest == "" || b.At.Before(bests[oldest].At)) {
			oldest = key
		}
	}
	delete(bests, oldest)
}
