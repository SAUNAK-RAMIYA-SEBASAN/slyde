// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

// Package errlog keeps a small error log on disk.
//
// Callers must never pass typed keys, words or file contents to it.
package errlog

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"charm.land/lipgloss/v2"
	"charm.land/log/v2"
)

const (
	fileName   = "slyde.log"
	maxFile    = 512 << 10 // bytes; one old file is kept, so 1 MiB in all
	maxEntry   = 64 << 10  // bytes; a longer entry is cut
	quietTime  = 60 * time.Second
	maxTracked = 256 // different errors remembered for quietTime
)

// Log is an error log. It is safe for concurrent use, and a nil *Log does nothing.
type Log struct {
	mu     sync.Mutex
	path   string // "" means everything is discarded
	buf    bytes.Buffer
	logger *log.Logger
	seen   map[string]repeat
	now    func() time.Time // replaced in tests
}

// repeat remembers when an error was last written and how often it was skipped since.
type repeat struct {
	written time.Time
	skipped int
}

// Open returns the log in dir. It is never nil; if the file can't be opened, it discards.
func Open(dir string) *Log {
	l := &Log{seen: map[string]repeat{}, now: time.Now}
	l.logger = log.NewWithOptions(&l.buf, log.Options{
		ReportTimestamp: true,
		Level:           log.ErrorLevel,
		TimeFunction:    func(time.Time) time.Time { return l.now() },
	})
	// The default styles can put colour codes in the file if the environment forces colour.
	l.logger.SetStyles(&log.Styles{Levels: map[log.Level]lipgloss.Style{
		log.ErrorLevel: lipgloss.NewStyle().SetString("ERROR"),
	}})

	if dir == "" || os.MkdirAll(dir, 0o700) != nil {
		return l
	}
	path := filepath.Join(dir, fileName)
	f, err := openAppend(path)
	if err != nil {
		return l
	}
	if f.Close() == nil {
		l.path = path
	}
	return l
}

// Error writes one error. The same op and error text within 60 seconds is written once,
// and the next one written after that says how many were skipped. A nil err is ignored.
func (l *Log) Error(op string, err error, keyvals ...any) {
	if l == nil || err == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.path == "" {
		return
	}

	text := fmt.Sprint(err) // unlike err.Error(), this survives a nil pointer inside err
	key := op + "\x00" + text
	now := l.now()
	last, known := l.seen[key]
	if known && now.Sub(last.written) < quietTime {
		last.skipped++
		l.seen[key] = last
		return
	}
	if !known {
		l.makeRoom(now)
	}
	l.seen[key] = repeat{written: now}

	kvs := []any{"err", text}
	if last.skipped > 0 {
		kvs = append(kvs, "skipped", last.skipped)
	}
	l.logger.Error(op, append(kvs, keyvals...)...)
	l.flush()
}

// Panic writes a crash and its stack. Crashes are never skipped.
func (l *Log) Panic(value any, stack []byte) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.path == "" {
		return
	}
	l.logger.Error("panic", "value", fmt.Sprint(value), "stack", string(stack))
	l.flush()
}

// Path is where the log is, or "" if nothing can be written.
func (l *Log) Path() string {
	if l == nil {
		return ""
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.path
}

// Close stops the log. Later calls write nothing.
func (l *Log) Close() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.path = ""
	return nil
}

// makeRoom keeps the list of remembered errors from growing without end.
func (l *Log) makeRoom(now time.Time) {
	if len(l.seen) < maxTracked {
		return
	}
	for k, r := range l.seen {
		if now.Sub(r.written) >= quietTime {
			delete(l.seen, k)
		}
	}
	if len(l.seen) >= maxTracked {
		clear(l.seen)
	}
}

// flush moves the finished entry from the buffer to the file.
//
// The file is opened for each entry. Errors are rare, and an open file would stop a
// second copy of slyde from renaming it on Windows. There is nowhere to report a
// failure to, so it is dropped.
func (l *Log) flush() {
	defer l.buf.Reset()
	entry := l.buf.Bytes()
	if len(entry) > maxEntry {
		entry = append(entry[:maxEntry-1], '\n')
	}
	if err := rotate(l.path, len(entry)); err != nil {
		return
	}
	f, err := openAppend(l.path)
	if err != nil {
		return
	}
	_, _ = f.Write(entry)
	_ = f.Close()
}

// rotate moves the log aside if adding this many bytes would make it too big.
func rotate(path string, adding int) error {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Size()+int64(adding) <= maxFile {
		return nil
	}
	return os.Rename(path, path+".1")
}

func openAppend(path string) (*os.File, error) {
	// Opening a named pipe would wait for ever.
	if info, err := os.Stat(path); err == nil && !info.Mode().IsRegular() {
		return nil, errors.New("the log is not an ordinary file")
	}
	return os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
}
