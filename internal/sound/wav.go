// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package sound

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	sampleRate = 44100
	channels   = 2 // what we play; mono files are copied to both sides
	leadIn     = sampleRate / 1000
)

// clip is one decoded sound: left and right samples in turn.
type clip []int16

// decodeWAV reads a 44100 Hz, 16-bit PCM file with one or two channels, and cuts the
// silence at its start. Chunks it does not know are skipped.
func decodeWAV(b []byte) (clip, error) {
	if len(b) < 12 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return nil, errors.New("not a wav file")
	}
	size := uint64(binary.LittleEndian.Uint32(b[4:]))
	if size < 4 || size+8 > uint64(len(b)) {
		return nil, errors.New("wav file is cut off")
	}
	rest := b[12 : size+8]

	var format, data []byte
	for len(rest) >= 8 {
		id := string(rest[:4])
		size := uint64(binary.LittleEndian.Uint32(rest[4:]))
		rest = rest[8:]
		if size > uint64(len(rest)) {
			return nil, fmt.Errorf("wav chunk %q is cut off", id)
		}
		switch {
		case id == "fmt " && format == nil:
			format = rest[:size]
		case id == "data" && data == nil:
			data = rest[:size]
		}
		// Chunks start at even positions. The last one may lack its padding.
		rest = rest[min(size+size%2, uint64(len(rest))):]
	}

	fileChannels, err := checkFormat(format)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data)%(2*fileChannels) != 0 {
		return nil, fmt.Errorf("wav file has %d bytes of sound, which is not a whole number of samples", len(data))
	}
	return trimStart(toStereo(data, fileChannels)), nil
}

// checkFormat returns the number of channels, or an error for a format we can't play.
func checkFormat(f []byte) (int, error) {
	if len(f) < 16 {
		return 0, errors.New("wav file does not say what format it is")
	}
	kind := binary.LittleEndian.Uint16(f)
	ch := int(binary.LittleEndian.Uint16(f[2:]))
	rate := binary.LittleEndian.Uint32(f[4:])
	align := int(binary.LittleEndian.Uint16(f[12:]))
	bits := binary.LittleEndian.Uint16(f[14:])
	if kind != 1 || ch < 1 || ch > 2 || rate != sampleRate || bits != 16 || align != 2*ch {
		return 0, fmt.Errorf("wav format %d with %d channels, %d Hz, %d bits is not supported", kind, ch, rate, bits)
	}
	return ch, nil
}

func toStereo(data []byte, fileChannels int) clip {
	frames := len(data) / (2 * fileChannels)
	c := make(clip, 0, frames*channels)
	for i := range frames {
		frame := data[i*2*fileChannels:]
		left := int16(binary.LittleEndian.Uint16(frame))
		right := left
		if fileChannels == 2 {
			right = int16(binary.LittleEndian.Uint16(frame[2:]))
		}
		c = append(c, left, right)
	}
	return c
}

// trimStart cuts everything before the first sample above 2% of the loudest one, but
// keeps 1 ms before it. Some files start with silence, which would make clicks late.
func trimStart(c clip) clip {
	peak := 0
	for _, s := range c {
		peak = max(peak, loudness(s))
	}
	for i, s := range c {
		if loudness(s)*50 > peak {
			return c[max(0, i/channels-leadIn)*channels:]
		}
	}
	return c // all silent
}

// loudness is the size of a sample. As an int, because -32768 has no positive int16.
func loudness(s int16) int {
	return max(int(s), -int(s))
}
