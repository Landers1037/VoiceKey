package main

import (
	"encoding/binary"
	"math"
	"os"
)

func main() {
	sampleRate := 16000
	duration := 3
	numSamples := sampleRate * duration

	f, err := os.Create("test_voice.wav")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	dataSize := numSamples * 2
	fileSize := 36 + dataSize

	f.Write([]byte("RIFF"))
	binary.Write(f, binary.LittleEndian, uint32(fileSize))
	f.Write([]byte("WAVE"))

	f.Write([]byte("fmt "))
	binary.Write(f, binary.LittleEndian, uint32(16))
	binary.Write(f, binary.LittleEndian, uint16(1))
	binary.Write(f, binary.LittleEndian, uint16(1))
	binary.Write(f, binary.LittleEndian, uint32(sampleRate))
	binary.Write(f, binary.LittleEndian, uint32(sampleRate*2))
	binary.Write(f, binary.LittleEndian, uint16(2))
	binary.Write(f, binary.LittleEndian, uint16(16))

	f.Write([]byte("data"))
	binary.Write(f, binary.LittleEndian, uint32(dataSize))

	for i := 0; i < numSamples; i++ {
		t := float64(i) / float64(sampleRate)
		sample := 0.3*math.Sin(2*math.Pi*220*t) +
			0.2*math.Sin(2*math.Pi*440*t) +
			0.1*math.Sin(2*math.Pi*880*t) +
			0.05*(math.Sin(2*math.Pi*1200*t+0.5))

		val := int16(sample * math.MaxInt16)
		binary.Write(f, binary.LittleEndian, val)
	}
}
