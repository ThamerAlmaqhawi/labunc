package unc

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Measurement is a value with its standard uncertainty. Unc is 0 for
// exact values.
type Measurement struct {
	Value float64
	Unc   float64
}

// ParseMeasurement reads values like 1.200, 1.200+-0.005, 1.200±0.005,
// 1.200+/-0.005 and 1.200+-0.4%.
func ParseMeasurement(s string) (Measurement, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, "−", "-"))
	if s == "" {
		return Measurement{}, fmt.Errorf("empty value")
	}
	vs, us, hasUnc := cutPlusMinus(s)
	v, err := parseNumber(vs)
	if err != nil {
		return Measurement{}, fmt.Errorf("bad value %q", s)
	}
	m := Measurement{Value: v}
	if !hasUnc {
		return m, nil
	}
	us, percent := strings.CutSuffix(us, "%")
	u, err := parseNumber(us)
	if err != nil {
		return Measurement{}, fmt.Errorf("bad uncertainty in %q", s)
	}
	if u < 0 {
		return Measurement{}, fmt.Errorf("negative uncertainty in %q", s)
	}
	if percent {
		u = math.Abs(v) * u / 100
	}
	m.Unc = u
	return m, nil
}

func cutPlusMinus(s string) (string, string, bool) {
	for _, pm := range []string{"±", "+/-", "+-"} {
		if before, after, ok := strings.Cut(s, pm); ok {
			return before, after, true
		}
	}
	return s, "", false
}

func parseNumber(s string) (float64, error) {
	s = strings.TrimSpace(s)
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, fmt.Errorf("%q is not a finite number", s)
	}
	return v, nil
}
