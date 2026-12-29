// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package app

import (
	"errors"
	"fmt"
	"runtime/debug"
	"sync"
	"time"
)

// saver runs saves one at a time, in the order they were asked for, so an older save can
// never overwrite a newer one. Typing never waits for the disk. It logs failures itself,
// because after quitting nobody is left to read them.
type saver struct {
	log    func(op string, err error)
	mu     sync.Mutex
	queue  []job
	wake   chan struct{}
	closed bool
	done   chan struct{}
}

var errStillSaving = errors.New("gave up waiting for the last save")

type job struct {
	what string
	run  func() error
	done chan error
}

func newSaver(log func(op string, err error)) *saver {
	s := &saver{log: log, wake: make(chan struct{}, 1), done: make(chan struct{})}
	go s.loop()
	return s
}

// add queues a save and returns at once. The channel gets its result.
func (s *saver) add(what string, run func() error) <-chan error {
	j := job{what: what, run: run, done: make(chan error, 1)}
	s.mu.Lock()
	if s.closed {
		j.done <- errStillSaving
	} else {
		s.queue = append(s.queue, j)
	}
	s.mu.Unlock()
	s.nudge()
	return j.done
}

func (s *saver) nudge() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *saver) loop() {
	defer close(s.done)
	for {
		s.mu.Lock()
		if len(s.queue) == 0 {
			if s.closed {
				s.mu.Unlock()
				return
			}
			s.mu.Unlock()
			<-s.wake
			continue
		}
		j := s.queue[0]
		s.queue = s.queue[1:]
		s.mu.Unlock()
		err := safely(j.run)
		if err != nil {
			s.log("save "+j.what, err)
		}
		j.done <- err
	}
}

// safely turns a crash into an error. A crash here would leave the terminal in a mess,
// because Bubble Tea does not know about this goroutine.
func safely(run func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("crashed: %v\n%s", r, debug.Stack())
		}
	}()
	return run()
}

// finish waits for the queued saves, but not for longer than limit.
func (s *saver) finish(limit time.Duration) error {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	s.nudge()
	select {
	case <-s.done:
		return nil
	case <-time.After(limit):
		return errStillSaving
	}
}
