package fuzzy

import (
	"math"
)

type FuzzyVault struct {
	quantizationBins int
}

func NewFuzzyVault(bins int) *FuzzyVault {
	return &FuzzyVault{quantizationBins: bins}
}

func (fv *FuzzyVault) Quantize(feature []float64) []uint8 {
	result := make([]uint8, len(feature))
	for i, v := range feature {
		normalized := (v + 100.0) / 200.0
		if normalized < 0 {
			normalized = 0
		}
		if normalized > 1 {
			normalized = 1
		}
		bin := int(normalized * float64(fv.quantizationBins-1))
		if bin < 0 {
			bin = 0
		}
		if bin >= fv.quantizationBins {
			bin = fv.quantizationBins - 1
		}
		result[i] = uint8(bin)
	}
	return result
}

func (fv *FuzzyVault) Distance(a, b []uint8) int {
	if len(a) != len(b) {
		return math.MaxInt32
	}
	dist := 0
	for i := range a {
		d := int(a[i]) - int(b[i])
		if d < 0 {
			d = -d
		}
		if d > 1 {
			dist += d - 1
		}
	}
	return dist
}

func (fv *FuzzyVault) IsMatch(a, b []uint8, threshold int) bool {
	return fv.Distance(a, b) <= threshold
}
