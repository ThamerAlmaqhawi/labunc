package unc

import (
	"math"
	"strings"
	"testing"
)

func TestParseMeasurement(t *testing.T) {
	tests := []struct {
		in       string
		val, unc float64
	}{
		{"1.200", 1.2, 0},
		{"-3", -3, 0},
		{"1.5e-3", 1.5e-3, 0},
		{"1.200+-0.005", 1.2, 0.005},
		{"1.200±0.005", 1.2, 0.005},
		{"1.200+/-0.005", 1.2, 0.005},
		{" 1.200 ± 0.005 ", 1.2, 0.005},
		{"-0.001+-0.2", -0.001, 0.2},
		{"−2.5±0.1", -2.5, 0.1},
		{"9.81+-0", 9.81, 0},
		{"2.0e3+-5", 2000, 5},
		{"1.200+-0.4%", 1.2, 0.0048},
		{"-50+-2 %", -50, 1},
		{"1.200(5)", 1.2, 0.005},
		{"6.67430(15)e-11", 6.67430e-11, 1.5e-15},
		{"6.67430(15)E-11", 6.67430e-11, 1.5e-15},
		{"1234(5)", 1234, 5},
		{"1.2(15)", 1.2, 1.5},
		{"-9.81(2)", -9.81, 0.02},
		{"1.5(3)e+2", 150, 30},
		{".25(1)", 0.25, 0.01},
	}
	for _, tt := range tests {
		m, err := ParseMeasurement(tt.in)
		if err != nil {
			t.Errorf("ParseMeasurement(%q): %v", tt.in, err)
			continue
		}
		if !near(m.Value, tt.val) || !near(m.Unc, tt.unc) {
			t.Errorf("ParseMeasurement(%q) = %g ± %g, want %g ± %g", tt.in, m.Value, m.Unc, tt.val, tt.unc)
		}
	}
}

func near(a, b float64) bool {
	return math.Abs(a-b) <= 1e-12*math.Max(math.Abs(a), math.Abs(b))
}

func TestParseMeasurementErrors(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"", "empty value"},
		{"   ", "empty value"},
		{"abc", "bad value"},
		{"1.2.3", "bad value"},
		{"inf", "bad value"},
		{"NaN", "bad value"},
		{"+-0.1", "bad value"},
		{"1.2+-", "bad uncertainty"},
		{"1.2+-x", "bad uncertainty"},
		{"1.2+-0.1+-0.2", "bad uncertainty"},
		{"1.2+--0.1", "negative uncertainty"},
		{"1.2±-3%", "negative uncertainty"},
		{"1.2()", "bad uncertainty"},
		{"1.2(a)", "bad uncertainty"},
		{"1.2(0.5)", "bad uncertainty"},
		{"1.2(5", "bad value"},
		{"1.2)5(", "bad value"},
		{"1.2((5))", "bad value"},
		{"(5)", "bad value"},
		{"1.2e3(5)", "write it like"},
		{"1.2(5)x", "bad value"},
		{"1.2(5)e", "bad value"},
		{"1.2(5)e1.5", "bad value"},
	}
	for _, tt := range tests {
		m, err := ParseMeasurement(tt.in)
		if err == nil {
			t.Errorf("ParseMeasurement(%q) = %+v, want an error", tt.in, m)
			continue
		}
		if !strings.Contains(err.Error(), tt.want) {
			t.Errorf("ParseMeasurement(%q) error %q, want it to mention %q", tt.in, err, tt.want)
		}
	}
}
