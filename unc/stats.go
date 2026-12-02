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

// CI95 returns the half width of the 95% confidence interval of the mean.
func (s Summary) CI95() float64 {
	return T95(s.N-1) * s.StdErr
}

// Weighted is the mean of measurements weighted by 1/u^2.
type Weighted struct {
	Mean float64
	Unc  float64
	Chi2 float64 // reduced chi squared, about 1 when the scatter fits the uncertainties
}

// WeightedMean averages measurements that have different uncertainties.
// Every measurement needs an uncertainty.
func WeightedMean(ms []Measurement) (Weighted, error) {
	if len(ms) < 2 {
		return Weighted{}, fmt.Errorf("need at least 2 readings, got %d", len(ms))
	}
	var sw, swx float64
	for i, m := range ms {
		if !(m.Unc > 0) {
			return Weighted{}, fmt.Errorf("reading %d has no uncertainty", i+1)
		}
		w := 1 / (m.Unc * m.Unc)
		sw += w
		swx += w * m.Value
	}
	mean := swx / sw
	var chi2 float64
	for _, m := range ms {
		d := (m.Value - mean) / m.Unc
		chi2 += d * d
	}
	return Weighted{Mean: mean, Unc: 1 / math.Sqrt(sw), Chi2: chi2 / float64(len(ms)-1)}, nil
}

// two-sided 95% Student t values for 1 to 30 degrees of freedom
var t95 = [...]float64{
	12.706, 4.303, 3.182, 2.776, 2.571, 2.447, 2.365, 2.306, 2.262, 2.228,
	2.201, 2.179, 2.160, 2.145, 2.131, 2.120, 2.110, 2.101, 2.093, 2.086,
	2.080, 2.074, 2.069, 2.064, 2.060, 2.056, 2.052, 2.048, 2.045, 2.042,
}

// past 30, t by 1/df, ending at the normal value for infinite df
var t95Far = []struct{ inv, t float64 }{
	{1.0 / 30, 2.042},
	{1.0 / 40, 2.021},
	{1.0 / 60, 2.000},
	{1.0 / 120, 1.980},
	{0, 1.960},
}

// T95 returns the two-sided 95% Student t value for df degrees of
// freedom, interpolating linearly in 1/df above 30. It is NaN for df < 1.
func T95(df int) float64 {
	if df < 1 {
		return math.NaN()
	}
	if df <= len(t95) {
		return t95[df-1]
	}
	x := 1 / float64(df)
	i := 1
	for x < t95Far[i].inv {
		i++
	}
	a, b := t95Far[i-1], t95Far[i]
	return a.t + (a.inv-x)/(a.inv-b.inv)*(b.t-a.t)
}
