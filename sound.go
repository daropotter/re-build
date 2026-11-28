package main

import (
	"bytes"
	"encoding/binary"
	"math"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

const sampleRate = 44100

// Sound plays short sound effects generated in code, so the project needs
// no audio asset files.
type Sound struct {
	ctx *audio.Context
}

// NewSound creates the audio context. Create it once per program.
func NewSound() (*Sound, error) {
	ctx := audio.NewContext(sampleRate)
	return &Sound{ctx: ctx}, nil
}

// PlayBlip plays a short decaying tone. It stands in for a real sound effect.
func (s *Sound) PlayBlip() {
	pcm := ToneSamples(440, 0.15)
	player := s.ctx.NewPlayerFromBytes(pcm)
	player.Play()
}

// ToneSamples generates a mono sine tone at freq hertz, lasting seconds,
// with an exponential fade-out. The output is 16-bit little-endian stereo
// PCM, the format Ebitengine expects.
func ToneSamples(freq, seconds float64) []byte {
	n := int(seconds * sampleRate)
	var buf bytes.Buffer
	buf.Grow(n * 4)

	for i := 0; i < n; i++ {
		t := float64(i) / sampleRate
		envelope := math.Exp(-6 * t / seconds)
		v := math.Sin(2*math.Pi*freq*t) * envelope * 0.3
		sample := int16(v * math.MaxInt16)

		// Same sample to both channels.
		_ = binary.Write(&buf, binary.LittleEndian, sample)
		_ = binary.Write(&buf, binary.LittleEndian, sample)
	}
	return buf.Bytes()
}
