// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package sound

import (
	"encoding/binary"
	"math"
	"math/rand/v2"
	"sync/atomic"
)

const (
	maxVoices  = 16
	frameBytes = channels * 2
	// Sounds waiting for the next read, which comes about every 10 ms. It is short so that
	// a device that stalls and comes back does not play a pile of old clicks at once.
	maxWaiting = 8
)

type kind uint8

const (
	kindClick kind = iota
	kindError
)

// mixer adds up the sounds that are playing. Oto reads from it for as long as slyde runs.
//
// Typing only touches waiting, volume and reads. The rest belongs to the reading
// goroutine, so there is no lock that typing could wait for.
type mixer struct {
	waiting chan kind
	volume  atomic.Int32  // 0 to 100; 50 plays the files at their own level
	reads   atomic.Uint64 // lets tests see that the mixer is still being read

	clicks    []clip
	errSound  clip
	lastClick int
	voices    [maxVoices]voice
	started   uint64
	sums      [512]int32 // scratch space for mixPart
}

type voice struct {
	left  clip   // what is still to be played; empty when the voice is free
	order uint64 // when it started, compared with the others
}

func newMixer() *mixer {
	return &mixer{waiting: make(chan kind, maxWaiting), lastClick: -1}
}

// trigger asks for a sound and returns at once. When too many wait, it is dropped.
func (m *mixer) trigger(k kind) {
	select {
	case m.waiting <- k:
	default:
	}
}

// Read fills b with 16-bit stereo sound. It never ends and never fails.
func (m *mixer) Read(b []byte) (int, error) {
	m.reads.Add(1)
	m.startWaiting()

	n := len(b) / frameBytes * frameBytes
	volume := int(m.volume.Load())
	for rest := b[:n]; len(rest) > 0; {
		part := rest[:min(len(rest), 2*len(m.sums))]
		m.mixPart(part, volume)
		rest = rest[len(part):]
	}
	return n, nil
}

// mixPart fills one part of the buffer, small enough for m.sums.
func (m *mixer) mixPart(b []byte, volume int) {
	sums := m.sums[:len(b)/2]
	clear(sums)
	silent := true
	for i := range m.voices {
		c := m.voices[i].left
		if len(c) == 0 {
			continue
		}
		silent = false
		n := min(len(c), len(sums))
		for j, s := range c[:n] {
			sums[j] += int32(s)
		}
		m.voices[i].left = c[n:]
	}
	if silent { // nearly always, so keep it cheap
		clear(b)
		return
	}
	for i, sum := range sums {
		binary.LittleEndian.PutUint16(b[2*i:], uint16(scale(int(sum), volume)))
	}
}

// scale applies the volume and clips. Without clipping, loud sums would wrap into noise.
func scale(sum, volume int) int16 {
	return int16(min(max(sum*volume/50, math.MinInt16), math.MaxInt16))
}

func (m *mixer) startWaiting() {
	for {
		select {
		case k := <-m.waiting:
			m.start(m.pick(k))
		default:
			return
		}
	}
}

func (m *mixer) pick(k kind) clip {
	if k == kindError {
		return m.errSound
	}
	m.lastClick = nextClick(m.lastClick, len(m.clicks))
	if m.lastClick < 0 {
		return nil
	}
	return m.clicks[m.lastClick]
}

// nextClick picks one of n sounds at random, but not the last one again.
func nextClick(last, n int) int {
	if n <= 1 {
		return n - 1
	}
	if last < 0 {
		return rand.IntN(n)
	}
	return (last + 1 + rand.IntN(n-1)) % n
}

// start plays c on a free voice, or in place of the oldest sound.
func (m *mixer) start(c clip) {
	best := 0
	for i, v := range m.voices {
		if len(v.left) == 0 {
			best = i
			break
		}
		if v.order < m.voices[best].order {
			best = i
		}
	}
	m.started++
	m.voices[best] = voice{left: c, order: m.started}
}
