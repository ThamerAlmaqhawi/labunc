package unc

import (
	"fmt"
	"math"
)

// Summary describes repeated readings of the same quantity.
type Summary struct {
	N      int
	Mean   float64
	Std    float64 // sample standard deviation, n-1 in the denominator
	StdErr float64 // standard error of the mean
}

// Describe returns the mean, standard deviation and standard error of
// the readings. It needs at least two of them.
func Describe(xs []float64) (Summary, error) {
	n := len(xs)
	if n < 2 {
		return Summary{}, fmt.Errorf("need at least 2 readings, got %d", n)
	}
	var sum float64
	for _, x := range xs {
		sum += x
	}
	mean := sum / float64(n)
	var ss float64
	for _, x := range xs {
		ss += (x - mean) * (x - mean)
	}
	std := math.Sqrt(ss / float64(n-1))
	return Summary{N: n, Mean: mean, Std: std, StdErr: std / math.Sqrt(float64(n))}, nil
}
