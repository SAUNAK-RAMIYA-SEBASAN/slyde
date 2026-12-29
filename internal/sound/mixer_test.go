// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package sound

import (
	"encoding/binary"
	"slices"
	"testing"
)

// testMixer has one click and one error sound, at the files' own level.
func testMixer(click, errSound clip) *mixer {
	m := newMixer()
	m.volume.Store(50)
	m.clicks, m.errSound = []clip{click}, errSound
	return m
}

func readFrames(t *testing.T, m *mixer, frames int) []int16 {
	t.Helper()
	b := slices.Repeat([]byte{0xAA}, frames*frameBytes) // old data that must be replaced
	n, err := m.Read(b)
	if n != len(b) || err != nil {
		t.Fatalf("read %d of %d, %v", n, len(b), err)
	}
	out := make([]int16, 0, frames*channels)
	for i := 0; i < n; i += 2 {
		out = append(out, int16(binary.LittleEndian.Uint16(b[i:])))
	}
	return out
}

func check(t *testing.T, got []int16, want ...int16) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMixing(t *testing.T) {
	m := testMixer(clip{1, 2, 3, 4, 5, 6}, clip{100, 200})
	check(t, readFrames(t, m, 1), 0, 0)
	m.trigger(kindClick)
	check(t, readFrames(t, m, 1), 1, 2)
	m.trigger(kindClick)
	m.trigger(kindError)
	check(t, readFrames(t, m, 4), 104, 206, 8, 10, 5, 6, 0, 0)
}

func TestOddReadSizes(t *testing.T) {
	m := testMixer(clip{1, 2, 3, 4}, nil)
	m.trigger(kindClick)
	for size, want := range map[int]int{0: 0, 3: 0, 7: 4} {
		if n, err := m.Read(make([]byte, size)); n != want || err != nil {
			t.Errorf("%d bytes: read %d, %v", size, n, err)
		}
	}
}

func TestVolumeAndClipping(t *testing.T) {
	m := testMixer(clip{1000, -1000}, clip{30000, -30000})
	for volume, want := range map[int32]int16{0: 0, 25: 500, 50: 1000, 100: 2000} {
		m.volume.Store(volume)
		m.trigger(kindClick)
		check(t, readFrames(t, m, 1), want, -want)
	}
	m.volume.Store(50) // the loop above has no fixed order
	m.trigger(kindError)
	m.trigger(kindError)
	check(t, readFrames(t, m, 1), 32767, -32768)
}

func TestSeventeenthSoundReplacesTheOldest(t *testing.T) {
	m := newMixer()
	m.volume.Store(50)
	for i := range maxVoices + 1 { // sound i is 1<<i, so the sum shows which ones play
		m.start(slices.Repeat(clip{int16(1 << min(i, 14))}, 8))
	}
	want := 0
	for i := 1; i <= maxVoices; i++ {
		want += 1 << min(i, 14)
	}
	left := 0
	for _, v := range m.voices {
		left += int(v.left[0])
	}
	if left != want {
		t.Errorf("the voices add up to %d, want %d", left, want)
	}
}

func TestTriggerNeverBlocks(t *testing.T) {
	m := testMixer(clip{1, 1}, nil)
	for range 10 * maxWaiting { // nothing is reading
		m.trigger(kindClick)
	}
	check(t, readFrames(t, m, 2), maxWaiting, maxWaiting, 0, 0)
}

func TestNextClick(t *testing.T) {
	last, seen := -1, map[int]int{}
	for range 10_000 {
		next := nextClick(last, 6)
		if next == last || next < 0 || next > 5 {
			t.Fatalf("%d after %d", next, last)
		}
		seen[next]++
		last = next
	}
	for i := range 6 {
		if seen[i] < 1000 {
			t.Errorf("sound %d was picked %d times of 10000", i, seen[i])
		}
	}
	if nextClick(0, 1) != 0 || nextClick(-1, 0) != -1 {
		t.Error("wrong pick with one or no sounds")
	}
}

func TestNoMemoryPerSound(t *testing.T) {
	m := testMixer(slices.Repeat(clip{1}, 2000), clip{1, 1})
	b := make([]byte, playerBuffer)
	p := newPlayer()
	p.mix = m
	p.clickOn.Store(true)
	p.errorOn.Store(true)
	p.ready.Store(true)
	if n := testing.AllocsPerRun(1000, func() {
		p.Click()
		p.Error()
		_, _ = m.Read(b)
	}); n != 0 {
		t.Errorf("%v allocations", n)
	}
}

func BenchmarkClick(b *testing.B) {
	p := newPlayer()
	p.mix = testMixer(clip{1, 1}, nil)
	p.clickOn.Store(true)
	p.ready.Store(true)
	for b.Loop() {
		p.Click()
	}
}

func BenchmarkReadAllVoices(b *testing.B) {
	m := testMixer(nil, nil)
	c := make(clip, 10_000)
	buf := make([]byte, playerBuffer)
	for b.Loop() {
		for i := range m.voices {
			m.voices[i].left = c
		}
		_, _ = m.Read(buf)
	}
}
