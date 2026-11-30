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
// 1.200+/-0.005, 1.200+-0.4% and the concise forms 1.200(5) and
// 6.67430(15)e-11.
func ParseMeasurement(s string) (Measurement, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, "−", "-"))
	if s == "" {
		return Measurement{}, fmt.Errorf("empty value")
	}
	if strings.ContainsAny(s, "()") {
		return parseConcise(s)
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

// parseConcise reads 1.200(5) as 1.200 ± 0.005: the digits in brackets
// are the uncertainty in the last digits of the value.
func parseConcise(s string) (Measurement, error) {
	open := strings.IndexByte(s, '(')
	end := strings.IndexByte(s, ')')
	if open < 0 || end < open || strings.Count(s, "(") > 1 || strings.Count(s, ")") > 1 {
		return Measurement{}, fmt.Errorf("bad value %q", s)
	}
	mant := strings.TrimSpace(s[:open])
	digits := s[open+1 : end]
	exp := strings.TrimSpace(s[end+1:])

	if strings.ContainsAny(mant, "eE") || (exp != "" && exp[0] != 'e' && exp[0] != 'E') {
		return Measurement{}, fmt.Errorf("bad value %q, write it like 6.67430(15)e-11", s)
	}
	v, err := parseNumber(mant + exp)
	if err != nil {
		return Measurement{}, fmt.Errorf("bad value %q", s)
	}
	if digits == "" || strings.Trim(digits, "0123456789") != "" {
		return Measurement{}, fmt.Errorf("bad uncertainty in %q, expected digits in the brackets", s)
	}

	shift := 0
	if exp != "" {
		if shift, err = strconv.Atoi(exp[1:]); err != nil {
			return Measurement{}, fmt.Errorf("bad exponent in %q", s)
		}
	}
	if _, frac, ok := strings.Cut(mant, "."); ok {
		shift -= len(frac)
	}
	u, err := parseNumber(digits + "e" + strconv.Itoa(shift))
	if err != nil {
		return Measurement{}, fmt.Errorf("bad uncertainty in %q", s)
	}
	return Measurement{Value: v, Unc: u}, nil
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
