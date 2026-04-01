package audio

import (
	"fmt"
	"time"

	"github.com/gen2brain/malgo"
)

func RecordFromMic(durationSec int, sampleRate uint32) ([]float64, error) {
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, fmt.Errorf("init context: %w", err)
	}
	defer func() {
		_ = ctx.Uninit()
		ctx.Free()
	}()

	deviceConfig := malgo.DefaultDeviceConfig(malgo.Capture)
	deviceConfig.Capture.Format = malgo.FormatS16
	deviceConfig.Capture.Channels = 1
	deviceConfig.SampleRate = sampleRate

	var capturedSamples []byte

	onRecvFrames := func(pSample2, pSample []byte, framecount uint32) {
		capturedSamples = append(capturedSamples, pSample...)
	}

	captureCallbacks := malgo.DeviceCallbacks{
		Data: onRecvFrames,
	}

	device, err := malgo.InitDevice(ctx.Context, deviceConfig, captureCallbacks)
	if err != nil {
		return nil, fmt.Errorf("init device: %w", err)
	}

	err = device.Start()
	if err != nil {
		return nil, fmt.Errorf("start device: %w", err)
	}

	fmt.Printf("Recording for %d seconds...\n", durationSec)
	time.Sleep(time.Duration(durationSec) * time.Second)

	device.Uninit()

	numSamples := len(capturedSamples) / 2
	floatSamples := make([]float64, numSamples)
	for i := 0; i < numSamples; i++ {
		sample := int16(capturedSamples[i*2]) | int16(capturedSamples[i*2+1])<<8
		floatSamples[i] = float64(sample) / 32768.0
	}

	fmt.Printf("Recorded %d samples\n", len(floatSamples))
	return floatSamples, nil
}
