package main

import (
	"encoding/binary"
	"testing"
)

func TestToneSamplesLengthIsStereo16Bit(t *testing.T) {
	const seconds = 0.1
	pcm := ToneSamples(440, seconds)

	wantFrames := int(seconds * sampleRate)
	if got, want := len(pcm), wantFrames*4; got != want {
		t.Fatalf("len(pcm) = %d, want %d (16-bit stereo)", got, want)
	}
}

func TestToneSamplesHasSignalAndFadesOut(t *testing.T) {
	pcm := ToneSamples(440, 0.1)

	var peakStart, peakEnd int16
	frames := len(pcm) / 4
	for i := 0; i < frames; i++ {
		s := int16(binary.LittleEndian.Uint16(pcm[i*4:]))
		if i < frames/10 && abs16(s) > peakStart {
			peakStart = abs16(s)
		}
		if i > frames*9/10 && abs16(s) > peakEnd {
			peakEnd = abs16(s)
		}
	}

	if peakStart == 0 {
		t.Fatal("tone starts silent")
	}
	if peakEnd >= peakStart {
		t.Fatalf("tone does not fade out: start peak %d, end peak %d", peakStart, peakEnd)
	}
}

func abs16(v int16) int16 {
	if v < 0 {
		return -v
	}
	return v
}
