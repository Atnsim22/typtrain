package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
)

func freq(r rune) float64 {
	return 300 + float64(int(r)%40)*15
}

func main() {
	dir := "assets/sounds/en"
	if err := os.MkdirAll(dir, 0755); err != nil {
		panic(err)
	}

	const sampleRate = 44100
	const durationMs = 60
	const samples = sampleRate * durationMs / 1000

	runes := []rune{}
	for r := 'a'; r <= 'z'; r++ {
		runes = append(runes, r)
	}
	for r := '0'; r <= '9'; r++ {
		runes = append(runes, r)
	}
	runes = append(runes, ' ', '.', ',', ';', '\'', '-', '=', '[', ']', '\\', '/')

	for _, r := range runes {
		name := fileName(r)
		path := filepath.Join(dir, name)
		if err := writeWav(path, freq(r), sampleRate, samples); err != nil {
			fmt.Println("err", name, err)
		} else {
			fmt.Println("ok", name)
		}
	}
}

func fileName(r rune) string {
	switch r {
	case ' ':
		return "space.wav"
	case '.':
		return "dot.wav"
	case ',':
		return "comma.wav"
	case ';':
		return "semicolon.wav"
	case '\'':
		return "quote.wav"
	case '-':
		return "minus.wav"
	case '=':
		return "equals.wav"
	case '[':
		return "lbracket.wav"
	case ']':
		return "rbracket.wav"
	case '\\':
		return "backslash.wav"
	case '/':
		return "slash.wav"
	}
	return string(r) + ".wav"
}

func writeWav(path string, f float64, sampleRate, samples int) error {
	f2, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f2.Close()

	dataSize := uint32(samples * 2)
	write := func(b []byte) { f2.Write(b) }

	write([]byte("RIFF"))
	write(uint32LE(36 + dataSize))
	write([]byte("WAVE"))
	write([]byte("fmt "))
	write(uint32LE(16))
	write(uint16LE(1))
	write(uint16LE(1))
	write(uint32LE(uint32(sampleRate)))
	write(uint32LE(uint32(sampleRate * 2)))
	write(uint16LE(2))
	write(uint16LE(16))
	write([]byte("data"))
	write(uint32LE(dataSize))

	for i := 0; i < samples; i++ {
		t := float64(i) / float64(sampleRate)
		env := 1.0 - float64(i)/float64(samples)
		env *= env
		v := math.Sin(2*math.Pi*f*t) * env * 0.3
		s := int16(v * 32767)
		f2.Write([]byte{byte(s), byte(s >> 8)})
	}
	return nil
}

func uint32LE(v uint32) []byte {
	return []byte{byte(v), byte(v >> 8), byte(v >> 16), byte(v >> 24)}
}

func uint16LE(v uint16) []byte {
	return []byte{byte(v), byte(v >> 8)}
}