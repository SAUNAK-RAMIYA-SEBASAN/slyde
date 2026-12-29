// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package sound

import (
	"os"
	"runtime"
	"sync"
	"testing"
	"time"
)

// waitReady waits for the device, and skips the test when there is none.
func waitReady(t *testing.T, p *Player) {
	t.Helper()
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if err := p.Err(); err != nil {
			t.Skip("no audio device: ", err)
		}
		if p.ready.Load() {
			return
		}
	}
	t.Skip("the audio device did not open in time")
}

func TestNilPlayer(t *testing.T) {
	var p *Player
	p.Click()
	p.Error()
	p.Set(true, true, 50)
	p.Close()
	if p.Err() != nil {
		t.Error(p.Err())
	}
}

func TestDeviceStaysClosedWhenSoundIsOff(t *testing.T) {
	p := New(false, false, 50)
	defer p.Close()
	p.Click()
	p.Error()
	p.Set(false, false, 80)
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.opened {
		t.Error("the device was opened")
	}
	if len(p.mix.waiting) != 0 {
		t.Error("a sound is waiting")
	}
}

func TestSwitches(t *testing.T) {
	p := newPlayer()
	p.closed = true // keeps the device out of this test
	p.Set(true, true, 50)
	p.Click()
	if len(p.mix.waiting) != 0 {
		t.Error("a click was kept before the device was ready")
	}
	p.ready.Store(true)
	p.Set(true, false, 500)
	p.Error()
	p.Click()
	if len(p.mix.waiting) != 1 || <-p.mix.waiting != kindClick {
		t.Error("only the click should be waiting")
	}
	if got := p.mix.volume.Load(); got != 100 {
		t.Errorf("volume 500 became %d", got)
	}
	p.Set(false, true, -5)
	p.Click()
	p.Error()
	if len(p.mix.waiting) != 1 || <-p.mix.waiting != kindError {
		t.Error("only the error sound should be waiting")
	}
	if got := p.mix.volume.Load(); got != 0 {
		t.Errorf("volume -5 became %d", got)
	}
}

type fakeDevice struct{ calls chan string }

func (d fakeDevice) Suspend() error { d.calls <- "suspend"; return nil }
func (d fakeDevice) Resume() error  { d.calls <- "resume"; return nil }

func TestDeviceRestsWhenIdle(t *testing.T) {
	p := newPlayer()
	p.ready.Store(true)
	p.clickOn.Store(true)
	d := fakeDevice{calls: make(chan string, 10)}
	stopped := make(chan struct{})
	go func() {
		p.keepAwake(d, 50*time.Millisecond)
		close(stopped)
	}()
	expect := func(want string) {
		t.Helper()
		select {
		case got := <-d.calls:
			if got != want {
				t.Fatalf("got %s, want %s", got, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("no %s", want)
		}
	}
	expect("resume")
	expect("suspend")
	p.Click()
	expect("resume")
	expect("suspend")
	p.Close()
	<-stopped
	if len(d.calls) != 0 {
		t.Errorf("then came %s", <-d.calls)
	}
}

// The real device must be read again after a rest.
func TestRealDeviceWakesUp(t *testing.T) {
	p := New(true, true, 0)
	defer p.Close()
	waitReady(t, p)
	if err := p.ctx.Suspend(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	resting := p.mix.reads.Load()
	time.Sleep(200 * time.Millisecond)
	if got := p.mix.reads.Load(); got != resting {
		t.Errorf("read %d times while resting", got-resting)
	}
	if err := p.ctx.Resume(); err != nil {
		t.Fatal(err)
	}
	// Two seconds, because Oto's stand-in for a missing device sleeps for one.
	for deadline := time.Now().Add(2 * time.Second); p.mix.reads.Load() == resting; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("nothing reads the mixer after waking up")
		}
	}
}

// Closing right after starting must not wait for the device.
func TestCloseWhileOpening(t *testing.T) {
	p := New(true, true, 0)
	start := time.Now()
	p.Close()
	p.Close()
	if took := time.Since(start); took > 200*time.Millisecond {
		t.Errorf("Close took %v", took)
	}
	p.Click()
	p.Set(true, true, 0)
	_ = p.Err()
}

// Go once cleaned up Oto's player because nothing referred to it, and sound stopped with
// no error. The mixer must still be read after garbage collection.
func TestSoundSurvivesGarbageCollection(t *testing.T) {
	p := New(true, true, 0)
	defer p.Close()
	waitReady(t, p)
	for range 5 {
		runtime.GC()
		time.Sleep(20 * time.Millisecond)
	}
	before := p.mix.reads.Load()
	time.Sleep(500 * time.Millisecond)
	if after := p.mix.reads.Load(); after == before {
		t.Fatal("nothing reads the mixer any more")
	}
	if err := p.Err(); err != nil {
		t.Error(err)
	}

	p.Close()
	before = p.mix.reads.Load()
	time.Sleep(200 * time.Millisecond)
	if after := p.mix.reads.Load(); after != before {
		t.Error("the mixer is still read after Close")
	}
}

func TestConcurrentUse(t *testing.T) {
	p := New(true, true, 0)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for i := range 200 {
				p.Click()
				p.Error()
				p.Set(i%2 == 0, true, 0)
				_ = p.Err()
			}
		})
	}
	wg.Wait()
	p.Close()
}

// TestListen plays out loud, so it only runs when asked:
//
//	SLYDE_LISTEN=1 go test -count=1 -v -run TestListen ./internal/sound
func TestListen(t *testing.T) {
	if os.Getenv("SLYDE_LISTEN") == "" {
		t.Skip("set SLYDE_LISTEN=1 to hear ten clicks and two error sounds")
	}
	p := New(true, true, 50)
	defer p.Close()
	waitReady(t, p)
	time.Sleep(2 * time.Second)
	for range 10 {
		p.Click()
		time.Sleep(200 * time.Millisecond)
	}
	for range 2 {
		p.Error()
		time.Sleep(400 * time.Millisecond)
	}
}
