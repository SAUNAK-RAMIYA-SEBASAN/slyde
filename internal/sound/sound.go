// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

// Package sound plays short clicks while typing. Without an audio device it stays silent
// and everything else keeps working.
package sound

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ebitengine/oto/v3"
)

// Both buffers add delay. These sizes were measured: see docs/LIBRARIES.md.
const (
	deviceBuffer = 20 * time.Millisecond
	playerBuffer = sampleRate / 100 * frameBytes // 10 ms
	// An open device costs about 4% of a processor core even when it plays silence.
	// So it is paused after this long without a sound.
	restAfter = 30 * time.Second
)

//go:embed assets/click4/*.wav assets/error1/*.wav
var assets embed.FS

// Player plays the sounds. It is safe for concurrent use, and a nil *Player does nothing.
type Player struct {
	mix     *mixer
	clickOn atomic.Bool
	errorOn atomic.Bool
	ready   atomic.Bool   // the device is open
	wake    chan struct{} // tells keepAwake that a sound was asked for
	done    chan struct{} // closed by Close

	mu     sync.Mutex // guards the fields below; Click and Error never take it
	opened bool       // opening has started
	closed bool
	err    error
	// Oto closes a player that nothing refers to, without any error. So both stay here.
	ctx *oto.Context
	out *oto.Player
}

// New never fails. The device opens in the background, and only if a sound is on.
func New(click, errorSound bool, volume int) *Player {
	p := newPlayer()
	p.Set(click, errorSound, volume)
	return p
}

func newPlayer() *Player {
	return &Player{mix: newMixer(), wake: make(chan struct{}, 1), done: make(chan struct{})}
}

// Click plays a random click. It returns at once.
func (p *Player) Click() {
	if p != nil && p.clickOn.Load() && p.ready.Load() {
		p.play(kindClick)
	}
}

// Error plays the error sound. It returns at once.
func (p *Player) Error() {
	if p != nil && p.errorOn.Load() && p.ready.Load() {
		p.play(kindError)
	}
}

func (p *Player) play(k kind) {
	p.mix.trigger(k)
	select {
	case p.wake <- struct{}{}:
	default: // already told
	}
}

// Set changes what is played. Volume is 0 to 100. The first sound that is switched on
// opens the device in the background.
func (p *Player) Set(click, errorSound bool, volume int) {
	if p == nil {
		return
	}
	p.mix.volume.Store(int32(min(max(volume, 0), 100)))
	p.clickOn.Store(click)
	p.errorOn.Store(errorSound)

	p.mu.Lock()
	defer p.mu.Unlock()
	if (click || errorSound) && !p.opened && !p.closed {
		p.opened = true
		go p.open()
	}
}

// Err says why sound is unavailable, or nil. While the device is opening it is nil.
//
// On Windows with no audio device at all, Oto plays into nothing and reports no error,
// so Err is nil there too.
func (p *Player) Err() error {
	if p == nil {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.err != nil {
		return p.err
	}
	if p.out == nil {
		return nil
	}
	if err := errors.Join(p.ctx.Err(), p.out.Err()); err != nil {
		return fmt.Errorf("sound stopped working: %w", err)
	}
	return nil
}

// Close stops all sound. It does not wait for a device that is still opening.
func (p *Player) Close() {
	if p == nil {
		return
	}
	p.ready.Store(false)
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.closed {
		p.closed = true
		close(p.done)
	}
	if p.out != nil {
		p.out.PauseAndStopReading()
	}
}

// open loads the sounds and opens the device. That can take over a second, so it runs in
// the background and holds the lock only to store the result.
func (p *Player) open() {
	clicks, errSound, err := loadSounds()
	var ctx *oto.Context
	if err == nil {
		ctx, err = openDevice()
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	if err != nil {
		p.err = fmt.Errorf("sound is not available: %w", err)
		return
	}
	if p.closed {
		return
	}
	p.mix.clicks, p.mix.errSound = clicks, errSound
	p.ctx = ctx
	p.out = ctx.NewPlayer(p.mix)
	p.out.SetBufferSize(playerBuffer)
	p.out.Play()
	p.ready.Store(true)
	go p.keepAwake(ctx, restAfter)
}

// device is the part of oto.Context that keepAwake needs.
type device interface {
	Suspend() error
	Resume() error
}

// keepAwake pauses the device after a time without sounds, and starts it again for the
// next one. Its errors are dropped here because Err reports them from the context.
func (p *Player) keepAwake(d device, after time.Duration) {
	_ = d.Resume() // an earlier Player may have left it paused
	timer := time.NewTimer(after)
	defer timer.Stop()
	resting := false
	for {
		select {
		case <-p.done:
			return
		case <-p.wake:
			if resting {
				_ = d.Resume()
				resting = false
			}
			timer.Reset(after)
		case <-timer.C:
			_ = d.Suspend()
			resting = true
		}
	}
}

// openDevice opens the audio device and waits for it. Oto allows this once per program,
// whether it works or not, so the answer is remembered.
var openDevice = sync.OnceValues(func() (*oto.Context, error) {
	stayLocal()
	ctx, ready, err := oto.NewContext(&oto.NewContextOptions{
		SampleRate:      sampleRate,
		ChannelCount:    channels,
		Format:          oto.FormatSignedInt16LE,
		BufferSize:      deviceBuffer,
		ApplicationName: "slyde",
	})
	if err != nil {
		return nil, err
	}
	<-ready
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return ctx, nil
})

func loadSounds() (clicks []clip, errSound clip, err error) {
	files, err := fs.Glob(assets, "assets/click4/*.wav")
	if err != nil {
		return nil, nil, err
	}
	for _, name := range files {
		c, err := loadSound(name)
		if err != nil {
			return nil, nil, err
		}
		clicks = append(clicks, c)
	}
	errSound, err = loadSound("assets/error1/1.wav")
	return clicks, errSound, err
}

func loadSound(name string) (clip, error) {
	b, err := assets.ReadFile(name)
	if err != nil {
		return nil, err
	}
	c, err := decodeWAV(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return c, nil
}
