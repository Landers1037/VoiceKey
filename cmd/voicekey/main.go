package main

import (
	"flag"
	"fmt"
	"os"

	"voicekey/internal/audio"
	"voicekey/internal/crypto"
	"voicekey/internal/features"
	"voicekey/internal/fuzzy"
)

func main() {
	inputFile := flag.String("i", "", "Input WAV audio file")
	live := flag.Bool("live", false, "Record from microphone instead of file")
	duration := flag.Int("d", 5, "Recording duration in seconds (live mode)")
	outputType := flag.String("t", "password", "Output type: password, hex, passphrase")
	length := flag.Int("l", 32, "Password length (16-128) or word count (6-24) for passphrase")
	salt := flag.String("s", "", "Custom salt for key derivation")
	iterations := flag.Int("iter", 100000, "PBKDF2 iterations")
	shaBits := flag.Int("sha", 256, "SHA hash bits: 256, 384, or 512")
	help := flag.Bool("h", false, "Show help")
	flag.Parse()

	if *help {
		printUsage()
		os.Exit(0)
	}

	if !*live && *inputFile == "" {
		fmt.Fprintf(os.Stderr, "Error: -i or -live is required\n")
		printUsage()
		os.Exit(1)
	}

	if *shaBits != 256 && *shaBits != 384 && *shaBits != 512 {
		fmt.Fprintf(os.Stderr, "Error: -sha must be 256, 384, or 512\n")
		os.Exit(1)
	}

	var samples []float64
	var sampleRate uint32

	if *live {
		sampleRate = 16000
		var recErr error
		samples, recErr = audio.RecordFromMic(*duration, sampleRate)
		if recErr != nil {
			fmt.Fprintf(os.Stderr, "Error recording: %v\n", recErr)
			os.Exit(1)
		}
	} else {
		f, openErr := os.Open(*inputFile)
		if openErr != nil {
			fmt.Fprintf(os.Stderr, "Error opening file: %v\n", openErr)
			os.Exit(1)
		}
		defer f.Close()

		var header *audio.WAVHeader
		var parseErr error
		samples, header, parseErr = audio.ParseWAV(f)
		if parseErr != nil {
			fmt.Fprintf(os.Stderr, "Error parsing WAV: %v\n", parseErr)
			os.Exit(1)
		}
		sampleRate = header.SampleRate
	}

	fmt.Printf("Processing: %d samples, %d Hz\n", len(samples), sampleRate)

	preEmphasized := audio.PreEmphasis(samples, 0.97)

	mfccFrames := features.ExtractMFCC(preEmphasized, int(sampleRate))
	if len(mfccFrames) == 0 {
		fmt.Fprintf(os.Stderr, "Error: no MFCC frames extracted\n")
		os.Exit(1)
	}

	featureVector := features.AggregateMFCC(mfccFrames)

	vault := fuzzy.NewFuzzyVault(256)
	quantized := vault.Quantize(featureVector)

	fmt.Printf("Feature vector: %d dimensions\n", len(featureVector))
	fmt.Printf("Quantized: %v\n", quantized)

	gen := crypto.NewPasswordGenerator([]byte(*salt), *iterations, *shaBits)

	fmt.Printf("Key derivation: %s, %d iterations\n", gen.HashName(), gen.Iterations())

	switch *outputType {
	case "password":
		password, err := gen.GeneratePassword(featureVector, *length)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating password: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("\nGenerated password: %s\n", password)

	case "hex":
		bits := *length * 4
		if bits < 128 {
			bits = 128
		}
		if bits > 512 {
			bits = 512
		}
		hexKey, err := gen.GenerateHexKey(featureVector, bits)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating hex key: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("\nGenerated hex key: %s\n", hexKey)

	case "passphrase":
		words := *length
		if words < 6 {
			words = 6
		}
		if words > 24 {
			words = 24
		}
		passphrase, err := gen.GeneratePassphrase(featureVector, words)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating passphrase: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("\nGenerated passphrase: %s\n", passphrase)

	default:
		fmt.Fprintf(os.Stderr, "Unknown output type: %s\n", *outputType)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("voicekey - Generate passwords from voice biometrics")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  voicekey -i input.wav [options]")
	fmt.Println("  voicekey -live [options]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -i string    Input WAV audio file")
	fmt.Println("  -live        Record from microphone (exclusive with -i)")
	fmt.Println("  -d int       Recording duration in seconds (default: 5)")
	fmt.Println("  -t string    Output type: password, hex, passphrase (default: password)")
	fmt.Println("  -l int       Password length/word count (default: 32)")
	fmt.Println("  -s string    Custom salt for key derivation")
	fmt.Println("  -iter int    PBKDF2 iterations (default: 100000)")
	fmt.Println("  -sha int     SHA hash bits: 256, 384, 512 (default: 256)")
	fmt.Println("  -h           Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  voicekey -i voice.wav")
	fmt.Println("  voicekey -live -d 10")
	fmt.Println("  voicekey -i voice.wav -t hex -l 32 -sha 512")
	fmt.Println("  voicekey -live -t passphrase -l 12 -iter 200000")
}
