// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	fileVersion = 1
	maxFile     = 64 << 10 // bytes; anything bigger is treated as damaged
	retries     = 3
	retryWait   = 20 * time.Millisecond
	maxLinks    = 40 // the same limit as Linux
	tempSuffix  = ".tmp"
	leftoverAge = time.Hour // a younger temp file may belong to a save that is still running
)

// errDamaged marks a file that was read but makes no sense.
var errDamaged = errors.New("damaged")

// errStillThere marks a damaged file that could not be renamed, so it is the only copy.
var errStillThere = errors.New("it could not be renamed")

// ConfigDir is the folder for settings.json and bests.json.
func ConfigDir() (string, error) {
	return homeOr(os.UserConfigDir)
}

// StateDir is the folder for the log.
func StateDir() (string, error) {
	return homeOr(os.UserCacheDir)
}

// homeOr returns SLYDE_HOME if it is set, or the slyde folder inside base.
func homeOr(base func() (string, error)) (string, error) {
	if home := os.Getenv("SLYDE_HOME"); home != "" {
		return home, nil
	}
	dir, err := base()
	if err != nil {
		return "", fmt.Errorf("find a folder for slyde (set SLYDE_HOME to choose one): %w", err)
	}
	return filepath.Join(dir, "slyde"), nil
}

// readSmall reads a file of at most maxFile bytes.
func readSmall(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	// Opening a named pipe would wait for ever.
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not an ordinary file", filepath.Base(path))
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxFile+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxFile {
		return nil, fmt.Errorf("%w: over %d KiB", errDamaged, maxFile>>10)
	}
	return b, nil
}

// readPatiently is readSmall with a few more tries, because another program can hold a file
// for a moment on Windows. A missing or damaged file will not get better by waiting.
func readPatiently(path string) ([]byte, error) {
	b, err := readSmall(path)
	for i := 0; i < retries && err != nil && !errors.Is(err, os.ErrNotExist) && !errors.Is(err, errDamaged); i++ {
		time.Sleep(retryWait)
		b, err = readSmall(path)
	}
	return b, err
}

// checkVersion accepts version 1, and files edited by hand that leave the version out.
func checkVersion(b []byte) error {
	head := struct {
		Version *int `json:"version"`
	}{}
	if err := json.Unmarshal(b, &head); err != nil {
		return fmt.Errorf("%w: %w", errDamaged, err)
	}
	if head.Version != nil && *head.Version != fileVersion {
		return fmt.Errorf("%w: unknown version %d", errDamaged, *head.Version)
	}
	return nil
}

// followLinks returns the file that path leads to, which may not exist yet. People keep
// settings in a dotfiles folder with a symbolic link, and a rename would replace the link.
//
// filepath.EvalSymlinks can't do this alone, because it fails when the file is missing.
func followLinks(path string) (string, error) {
	start := path
	for range maxLinks {
		info, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			return path, nil
		}
		if err != nil {
			return "", err
		}
		if info.Mode()&os.ModeSymlink == 0 {
			return path, nil
		}
		target, err := os.Readlink(path)
		if err != nil {
			return "", err
		}
		if !filepath.IsAbs(target) {
			if target != "" && os.IsPathSeparator(target[0]) {
				target = filepath.VolumeName(path) + target // Windows: the root of this drive
			} else {
				target = filepath.Dir(path) + string(filepath.Separator) + target
			}
		}
		// The folders can be links too, and then ".." means the parent of the real folder.
		// So find that first. filepath.Join would drop the ".." without looking.
		dir, name := filepath.Split(target)
		dir, err = filepath.EvalSymlinks(dir)
		if err != nil {
			return "", fmt.Errorf("follow the link %s: %w", path, err)
		}
		path = filepath.Join(dir, name)
	}
	return "", fmt.Errorf("follow the link %s: too many links, or they go in a circle", start)
}

// setAside renames a damaged file to <name>.bad and adds what happened to the error.
// A link stays, and the file it leads to is renamed.
func setAside(path string, cause error) error {
	name := filepath.Base(path)
	real, err := followLinks(path)
	if err == nil {
		err = rename(real, real+".bad")
	}
	if err != nil {
		return fmt.Errorf("%s could not be used (%w) and %w: %w", name, cause, errStillThere, err)
	}
	if real != path {
		return fmt.Errorf("%s could not be used, so the file it links to was renamed to %s.bad: %w", name, real, cause)
	}
	return fmt.Errorf("%s could not be used, so it was renamed to %s.bad: %w", name, name, cause)
}

// copyAside writes data, the old contents of the file at path, to <name>.bad next to it.
func copyAside(path string, data []byte) error {
	real, err := followLinks(path)
	if err == nil {
		err = replaceFile(real, real+".bad", data)
	}
	if err != nil {
		return fmt.Errorf("copy %s before changing it: %w", filepath.Base(path), err)
	}
	return nil
}

// writeFile replaces a file in one step, so a crash never leaves half a file. If path is a
// link, the link stays and the file it leads to is replaced.
func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	real, err := followLinks(path)
	if err != nil {
		return err
	}
	return replaceFile(real, real, data)
}

// replaceFile writes data to the file at path in one step. The temp file is named after the
// JSON file real, so that removeLeftovers knows it.
func replaceFile(real, path string, data []byte) (err error) {
	// The temp file goes next to the real file, because a rename can't cross drives.
	f, err := os.CreateTemp(filepath.Dir(real), filepath.Base(real)+".*"+tempSuffix) // CreateTemp uses mode 0600
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(f.Name())
		}
	}()
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return rename(f.Name(), path)
}

// removeLeftovers deletes temp files that a killed slyde left next to the file at path, or
// next to the file its link leads to. A mistake here would delete something of the user's,
// so whatever is not surely ours stays. Failing is harmless: the next start tries again.
func removeLeftovers(path string, now time.Time) {
	path, err := followLinks(path)
	if err != nil {
		return
	}
	dir, base := filepath.Split(path)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if !isTempName(entry.Name(), base) {
			continue
		}
		temp := filepath.Join(dir, entry.Name())
		// Lstat looks at a link itself, not at what it leads to. A time in the future, after
		// the clock was set back, gives a negative age, so that file stays.
		info, err := os.Lstat(temp)
		if err == nil && info.Mode().IsRegular() && now.Sub(info.ModTime()) > leftoverAge {
			_ = os.Remove(temp)
		}
	}
}

// isTempName says whether writeFile could have made this name for the file base: the same
// name, a dot, a number and ".tmp". os.CreateTemp uses 32-bit numbers, so at most 10 digits.
func isTempName(name, base string) bool {
	rest, ok := strings.CutPrefix(name, base+".")
	if !ok {
		return false
	}
	digits, ok := strings.CutSuffix(rest, tempSuffix)
	if !ok || len(digits) < 1 || len(digits) > 10 {
		return false
	}
	for _, c := range []byte(digits) {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// rename tries a few times, because Windows virus scanners can hold a new file.
func rename(from, to string) error {
	err := os.Rename(from, to)
	for i := 0; i < retries && err != nil && !errors.Is(err, os.ErrNotExist); i++ {
		time.Sleep(retryWait)
		err = os.Rename(from, to)
	}
	return err
}
