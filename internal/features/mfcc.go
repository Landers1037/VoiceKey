package features

import (
	"math"
)

const (
	NumMFCC          = 13
	NumFilters       = 26
	FrameSize        = 512
	HopSize          = 256
	PreEmphasisAlpha = 0.97
)

func HammingWindow(n int) []float64 {
	w := make([]float64, n)
	for i := 0; i < n; i++ {
		w[i] = 0.54 - 0.46*math.Cos(2*math.Pi*float64(i)/float64(n-1))
	}
	return w
}

func FFT(input []float64) []complex128 {
	n := len(input)
	if n == 1 {
		return []complex128{complex(input[0], 0)}
	}

	even := make([]float64, n/2)
	odd := make([]float64, n/2)
	for i := 0; i < n/2; i++ {
		even[i] = input[2*i]
		odd[i] = input[2*i+1]
	}

	evenFFT := FFT(even)
	oddFFT := FFT(odd)

	result := make([]complex128, n)
	for k := 0; k < n/2; k++ {
		t := complex(math.Cos(-2*math.Pi*float64(k)/float64(n)),
			math.Sin(-2*math.Pi*float64(k)/float64(n)))
		result[k] = evenFFT[k] + t*oddFFT[k]
		result[k+n/2] = evenFFT[k] - t*oddFFT[k]
	}
	return result
}

func PowerSpectrum(samples []float64, window []float64) []float64 {
	n := len(samples)
	windowed := make([]float64, n)
	for i := 0; i < n; i++ {
		windowed[i] = samples[i] * window[i]
	}

	fftResult := FFT(windowed)
	power := make([]float64, n/2+1)
	for i := 0; i <= n/2; i++ {
		power[i] = real(fftResult[i])*real(fftResult[i]) + imag(fftResult[i])*imag(fftResult[i])
	}
	return power
}

func MelScale(f float64) float64 {
	return 2595.0 * math.Log10(1.0+f/700.0)
}

func InverseMelScale(m float64) float64 {
	return 700.0 * (math.Pow(10, m/2595.0) - 1.0)
}

func CreateMelFilterBank(sampleRate int, numFilters, fftSize int) [][]float64 {
	filters := make([][]float64, numFilters)

	lowFreq := MelScale(0)
	highFreq := MelScale(float64(sampleRate) / 2.0)

	melPoints := make([]float64, numFilters+2)
	step := (highFreq - lowFreq) / float64(numFilters+1)
	for i := 0; i < numFilters+2; i++ {
		melPoints[i] = lowFreq + step*float64(i)
	}

	hzPoints := make([]float64, numFilters+2)
	for i, m := range melPoints {
		hzPoints[i] = InverseMelScale(m)
	}

	binSize := float64(sampleRate) / float64(fftSize)
	bins := make([]int, numFilters+2)
	for i, hz := range hzPoints {
		bins[i] = int(hz / binSize)
	}

	for m := 0; m < numFilters; m++ {
		filters[m] = make([]float64, fftSize/2+1)
		for k := bins[m]; k < bins[m+1]; k++ {
			if k < len(filters[m]) {
				filters[m][k] = float64(k-bins[m]) / float64(bins[m+1]-bins[m])
			}
		}
		for k := bins[m+1]; k < bins[m+2]; k++ {
			if k < len(filters[m]) {
				filters[m][k] = float64(bins[m+2]-k) / float64(bins[m+2]-bins[m+1])
			}
		}
	}

	return filters
}

func ApplyFilterBank(powerSpectrum []float64, filters [][]float64) []float64 {
	result := make([]float64, len(filters))
	for i, filter := range filters {
		sum := 0.0
		for j := 0; j < len(powerSpectrum) && j < len(filter); j++ {
			sum += powerSpectrum[j] * filter[j]
		}
		if sum > 1e-10 {
			result[i] = math.Log(sum + 1e-10)
		} else {
			result[i] = math.Log(1e-10)
		}
	}
	return result
}

func DCT(input []float64, numCoefficients int) []float64 {
	N := len(input)
	output := make([]float64, numCoefficients)

	for k := 0; k < numCoefficients; k++ {
		sum := 0.0
		for n := 0; n < N; n++ {
			sum += input[n] * math.Cos(math.Pi*float64(k)*(float64(n)+0.5)/float64(N))
		}
		output[k] = sum
	}

	return output
}

func ExtractMFCC(samples []float64, sampleRate int) [][]float64 {
	window := HammingWindow(FrameSize)
	filters := CreateMelFilterBank(sampleRate, NumFilters, FrameSize)

	var allMFCC [][]float64
	numFrames := (len(samples) - FrameSize) / HopSize

	for i := 0; i < numFrames; i++ {
		start := i * HopSize
		frame := samples[start : start+FrameSize]

		power := PowerSpectrum(frame, window)
		filterBank := ApplyFilterBank(power, filters)
		mfcc := DCT(filterBank, NumMFCC)

		allMFCC = append(allMFCC, mfcc)
	}

	return allMFCC
}

func AggregateMFCC(mfccFrames [][]float64) []float64 {
	if len(mfccFrames) == 0 {
		return make([]float64, NumMFCC*3)
	}

	numCoeffs := len(mfccFrames[0])
	mean := make([]float64, numCoeffs)
	std := make([]float64, numCoeffs)
	delta := make([]float64, numCoeffs)

	for _, frame := range mfccFrames {
		for j := 0; j < numCoeffs; j++ {
			mean[j] += frame[j]
		}
	}
	for j := 0; j < numCoeffs; j++ {
		mean[j] /= float64(len(mfccFrames))
	}

	for _, frame := range mfccFrames {
		for j := 0; j < numCoeffs; j++ {
			diff := frame[j] - mean[j]
			std[j] += diff * diff
		}
	}
	for j := 0; j < numCoeffs; j++ {
		std[j] = math.Sqrt(std[j] / float64(len(mfccFrames)))
	}

	if len(mfccFrames) > 1 {
		for j := 0; j < numCoeffs; j++ {
			delta[j] = (mfccFrames[len(mfccFrames)-1][j] - mfccFrames[0][j]) / float64(len(mfccFrames)-1)
		}
	}

	result := make([]float64, numCoeffs*3)
	copy(result[0:numCoeffs], mean)
	copy(result[numCoeffs:2*numCoeffs], std)
	copy(result[2*numCoeffs:3*numCoeffs], delta)

	return result
}
