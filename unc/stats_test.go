package unc

import (
	"math"
	"testing"
)

func TestDescribe(t *testing.T) {
	s, err := Describe([]float64{2, 4, 4, 4, 5, 5, 7, 9})
	if err != nil {
		t.Fatal(err)
	}
	if s.N != 8 || !near(s.Mean, 5) || !near(s.Std, math.Sqrt(32.0/7)) || !near(s.StdErr, math.Sqrt(32.0/7/8)) {
		t.Errorf("got %+v", s)
	}

	s, err = Describe([]float64{2.21, 2.19, 2.20})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(s.Mean-2.2) > 1e-12 || math.Abs(s.Std-0.01) > 1e-12 {
		t.Errorf("got %+v", s)
	}
	if got, want := s.CI95(), 4.303*0.01/math.Sqrt(3); math.Abs(got-want) > 1e-12 {
		t.Errorf("CI95 = %g, want %g", got, want)
	}
}

func TestDescribeSameValues(t *testing.T) {
	s, err := Describe([]float64{1.5, 1.5, 1.5})
	if err != nil {
		t.Fatal(err)
	}
	if s.Mean != 1.5 || s.Std != 0 || s.StdErr != 0 {
		t.Errorf("got %+v", s)
	}
}

func TestDescribeTooFew(t *testing.T) {
	for _, xs := range [][]float64{nil, {1}} {
		if _, err := Describe(xs); err == nil {
			t.Errorf("Describe(%v) gave no error", xs)
		}
	}
}

func TestT95(t *testing.T) {
	tests := []struct {
		df   int
		want float64
	}{
		{1, 12.706},
		{2, 4.303},
		{9, 2.262},
		{30, 2.042},
		{35, 2.030},
		{40, 2.021},
		{50, 2.008},
		{60, 2.000},
		{120, 1.980},
		{1000, 1.962},
		{1 << 40, 1.960},
	}
	for _, tt := range tests {
		if got := T95(tt.df); math.Abs(got-tt.want) > 5e-4 {
			t.Errorf("T95(%d) = %.4f, want %.3f", tt.df, got, tt.want)
		}
	}
	if !math.IsNaN(T95(0)) {
		t.Errorf("T95(0) = %g, want NaN", T95(0))
	}
}

func TestT95Decreases(t *testing.T) {
	prev := T95(1)
	for df := 2; df <= 500; df++ {
		got := T95(df)
		if got >= prev || got < 1.96 {
			t.Fatalf("T95(%d) = %g after %g", df, got, prev)
		}
		prev = got
	}
}

func TestWeightedMean(t *testing.T) {
	tests := []struct {
		ms              []Measurement
		mean, unc, chi2 float64
	}{
		{[]Measurement{{10, 1}, {12, 1}}, 11, 1 / math.Sqrt(2), 2},
		{[]Measurement{{10, 1}, {20, 2}}, 12, 1 / math.Sqrt(1.25), 20},
		{[]Measurement{{5, 0.5}, {5, 0.5}, {5, 0.5}}, 5, 0.5 / math.Sqrt(3), 0},
	}
	for _, tt := range tests {
		w, err := WeightedMean(tt.ms)
		if err != nil {
			t.Errorf("WeightedMean(%v): %v", tt.ms, err)
			continue
		}
		if !near(w.Mean, tt.mean) || !near(w.Unc, tt.unc) || math.Abs(w.Chi2-tt.chi2) > 1e-9 {
			t.Errorf("WeightedMean(%v) = %+v, want %g ± %g, chi2 %g", tt.ms, w, tt.mean, tt.unc, tt.chi2)
		}
	}
}

func TestWeightedMeanErrors(t *testing.T) {
	tests := [][]Measurement{
		nil,
		{{1, 0.1}},
		{{1, 0.1}, {2, 0}},
	}
	for _, ms := range tests {
		if _, err := WeightedMean(ms); err == nil {
			t.Errorf("WeightedMean(%v) gave no error", ms)
		}
	}
}
