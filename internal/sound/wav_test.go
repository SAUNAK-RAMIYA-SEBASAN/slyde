// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package sound

import (
	"bytes"
	"encoding/binary"
	"slices"
	"strings"
	"testing"
)

func chunk(id string, body []byte) []byte {
	b := binary.LittleEndian.AppendUint32([]byte(id), uint32(len(body)))
	b = append(b, body...)
	if len(body)%2 == 1 {
		b = append(b, 0)
	}
	return b
}

func format(kind, ch uint16, rate uint32, bits uint16) []byte {
	align := ch * bits / 8
	var b []byte
	b = binary.LittleEndian.AppendUint16(b, kind)
	b = binary.LittleEndian.AppendUint16(b, ch)
	b = binary.LittleEndian.AppendUint32(b, rate)
	b = binary.LittleEndian.AppendUint32(b, rate*uint32(align))
	b = binary.LittleEndian.AppendUint16(b, align)
	b = binary.LittleEndian.AppendUint16(b, bits)
	return chunk("fmt ", b)
}

func samples(s ...int16) []byte {
	var b []byte
	for _, v := range s {
		b = binary.LittleEndian.AppendUint16(b, uint16(v))
	}
	return chunk("data", b)
}

func wav(chunks ...[]byte) []byte {
	return chunk("RIFF", append([]byte("WAVE"), bytes.Join(chunks, nil)...))
}

func TestDecode(t *testing.T) {
	odd := chunk("LIST", []byte("abc")) // needs padding
	for name, c := range map[string]struct {
		file []byte
		want clip
	}{
		"stereo":        {wav(format(1, 2, 44100, 16), samples(1, 2, 3, -32768)), clip{1, 2, 3, -32768}},
		"mono":          {wav(format(1, 1, 44100, 16), samples(5, -6)), clip{5, 5, -6, -6}},
		"other chunks":  {wav(odd, format(1, 1, 44100, 16), odd, samples(5), odd), clip{5, 5}},
		"data first":    {wav(samples(5), format(1, 1, 44100, 16)), clip{5, 5}},
		"extra at end":  {append(wav(format(1, 1, 44100, 16), samples(5)), "junk"...), clip{5, 5}},
		"all silent":    {wav(format(1, 1, 44100, 16), samples(0, 0)), clip{0, 0, 0, 0}},
		"unpadded last": {wav(format(1, 1, 44100, 16), samples(5), []byte("LIST\x01\x00\x00\x00x")), clip{5, 5}},
	} {
		got, err := decodeWAV(c.file)
		if err != nil || !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, %v", name, got, err)
		}
	}
}

func TestDecodeRefuses(t *testing.T) {
	good := wav(format(1, 1, 44100, 16), samples(1, 2))
	for name, file := range map[string][]byte{
		"empty":        nil,
		"not a wav":    []byte(strings.Repeat("ID3 mp3 data", 5)),
		"8 bit":        wav(format(1, 1, 44100, 8), samples(1)),
		"48000 Hz":     wav(format(1, 2, 48000, 16), samples(1, 2)),
		"float":        wav(format(3, 1, 44100, 32), samples(1, 2)),
		"no channels":  wav(format(1, 0, 44100, 16), samples(1)),
		"six channels": wav(format(1, 6, 44100, 16), samples(1, 2, 3, 4, 5, 6)),
		"short format": wav(chunk("fmt ", []byte{1, 0}), samples(1)),
		"no format":    wav(samples(1)),
		"no data":      wav(format(1, 1, 44100, 16)),
		"empty data":   wav(format(1, 1, 44100, 16), samples()),
		"half a frame": wav(format(1, 2, 44100, 16), samples(1, 2, 3)),
		"huge chunk":   wav(format(1, 1, 44100, 16), []byte("data\xff\xff\xff\xffab")),
	} {
		if c, err := decodeWAV(file); err == nil {
			t.Errorf("%s: accepted as %v", name, c)
		}
	}
	for i := range good {
		if _, err := decodeWAV(good[:i]); err == nil {
			t.Errorf("accepted a file cut off after %d bytes", i)
		}
	}
}

func TestTrimStart(t *testing.T) {
	// 100 quiet frames at exactly 2%, then a loud one on the right side only.
	c := slices.Repeat(clip{20, -20}, 100)
	c = append(c, 0, -1000, 7, 7)
	got := trimStart(c)
	if want := (leadIn + 2) * channels; len(got) != want {
		t.Errorf("%d samples left, want %d", len(got), want)
	}
	early := clip{0, 0, 1000, 1000}
	if got := trimStart(early); len(got) != 4 {
		t.Errorf("cut a sound that starts at once: %v", got)
	}
}

func TestRealSounds(t *testing.T) {
	clicks, errSound, err := loadSounds()
	if err != nil {
		t.Fatal(err)
	}
	if len(clicks) != 6 {
		t.Fatalf("%d clicks, want 6", len(clicks))
	}
	for i, c := range append(clicks, errSound) {
		peak, first := 0, -1
		for _, s := range c {
			peak = max(peak, loudness(s))
		}
		for j, s := range c {
			if loudness(s)*50 > peak {
				first = j / channels
				break
			}
		}
		if len(c)%channels != 0 || peak == 0 || first > leadIn {
			t.Errorf("sound %d: %d samples, peak %d, starts at frame %d", i, len(c), peak, first)
		}
		if peak*2 > 32767 {
			t.Errorf("sound %d clips at volume 100: peak %d", i, peak)
		}
	}
}

func FuzzDecode(f *testing.F) {
	f.Add(wav(format(1, 1, 44100, 16), samples(1, 2)))
	f.Add(wav(chunk("LIST", []byte("abc")), format(1, 2, 44100, 16), samples(1, 2)))
	f.Fuzz(func(t *testing.T, b []byte) {
		if c, err := decodeWAV(b); err == nil && (len(c) == 0 || len(c)%channels != 0) {
			t.Errorf("%d samples", len(c))
		}
	})
}
