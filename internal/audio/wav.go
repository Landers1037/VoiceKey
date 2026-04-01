package audio

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
)

type WAVHeader struct {
	SampleRate    uint32
	NumChannels   uint16
	BitsPerSample uint16
	DataSize      uint32
}

func ParseWAV(r io.Reader) ([]float64, *WAVHeader, error) {
	var riff [4]byte
	if _, err := io.ReadFull(r, riff[:]); err != nil {
		return nil, nil, fmt.Errorf("read RIFF: %w", err)
	}
	if string(riff[:]) != "RIFF" {
		return nil, nil, fmt.Errorf("not a WAV file")
	}

	var fileSize uint32
	binary.Read(r, binary.LittleEndian, &fileSize)

	var wave [4]byte
	io.ReadFull(r, wave[:])
	if string(wave[:]) != "WAVE" {
		return nil, nil, fmt.Errorf("not a WAV file")
	}

	var header WAVHeader
	var dataOffset int64

	for {
		var chunkID [4]byte
		if err := binary.Read(r, binary.LittleEndian, &chunkID); err != nil {
			return nil, nil, fmt.Errorf("read chunk ID: %w", err)
		}

		var chunkSize uint32
		binary.Read(r, binary.LittleEndian, &chunkSize)

		switch string(chunkID[:]) {
		case "fmt ":
			var audioFormat uint16
			binary.Read(r, binary.LittleEndian, &audioFormat)
			if audioFormat != 1 {
				return nil, nil, fmt.Errorf("unsupported audio format: %d (need PCM)", audioFormat)
			}
			binary.Read(r, binary.LittleEndian, &header.NumChannels)
			binary.Read(r, binary.LittleEndian, &header.SampleRate)
			io.ReadFull(r, make([]byte, 6))
			binary.Read(r, binary.LittleEndian, &header.BitsPerSample)

			if chunkSize > 16 {
				io.CopyN(io.Discard, r, int64(chunkSize-16))
			}

		case "data":
			dataOffset = int64(chunkSize)
			goto FOUND_DATA

		default:
			io.CopyN(io.Discard, r, int64(chunkSize))
		}
	}

FOUND_DATA:
	numSamples := int(dataOffset) / int(header.BitsPerSample/8) / int(header.NumChannels)
	samples := make([]float64, numSamples)

	switch header.BitsPerSample {
	case 16:
		for i := 0; i < numSamples; i++ {
			var sample int16
			binary.Read(r, binary.LittleEndian, &sample)
			if header.NumChannels > 1 {
				io.CopyN(io.Discard, r, 2)
			}
			samples[i] = float64(sample) / math.MaxInt16
		}
	case 32:
		for i := 0; i < numSamples; i++ {
			var sample int32
			binary.Read(r, binary.LittleEndian, &sample)
			if header.NumChannels > 1 {
				io.CopyN(io.Discard, r, 4)
			}
			samples[i] = float64(sample) / math.MaxInt32
		}
	default:
		return nil, nil, fmt.Errorf("unsupported bits per sample: %d", header.BitsPerSample)
	}

	return samples, &header, nil
}

const PreEmphasisAlpha = 0.97

func PreEmphasis(samples []float64, alpha float64) []float64 {
	result := make([]float64, len(samples))
	result[0] = samples[0]
	for i := 1; i < len(samples); i++ {
		result[i] = samples[i] - alpha*samples[i-1]
	}
	return result
}
