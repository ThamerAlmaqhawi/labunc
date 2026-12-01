package unc

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Rule says how many significant digits an uncertainty keeps.
type Rule int

const (
	Auto Rule = iota // 2 digits if the leading digit is 1, otherwise 1
	OneDigit
	TwoDigits
	PDG // the Particle Data Group rule, from the first three digits
)

type Style int

const (
	Plain Style = iota // 9.79 ± 0.18
	Latex              // 9.79 \pm 0.18
	Paren              // 9.79(18)
)

func ParseRule(s string) (Rule, error) {
	switch strings.ToLower(s) {
	case "auto":
		return Auto, nil
	case "1":
		return OneDigit, nil
	case "2":
		return TwoDigits, nil
	case "pdg":
		return PDG, nil
	}
	return Auto, fmt.Errorf("unknown rounding %q (use auto, 1, 2 or pdg)", s)
}

func ParseStyle(s string) (Style, error) {
	switch strings.ToLower(s) {
	case "plain":
		return Plain, nil
	case "latex":
		return Latex, nil
	case "paren", "concise":
		return Paren, nil
	}
	return Plain, fmt.Errorf("unknown format %q (use plain, latex or paren)", s)
}

// RoundUnc rounds an uncertainty with the given rule. It also returns the
// decimal place of the last digit kept: -2 for 0.18, 2 for 300.
func RoundUnc(u float64, rule Rule) (float64, int) {
	if u <= 0 || math.IsInf(u, 0) || math.IsNaN(u) {
		return u, 0
	}
	digits, exp := mantissa(u)
	n := 1
	switch rule {
	case Auto:
		if digits[0] == '1' {
			n = 2
		}
	case TwoDigits:
		n = 2
	case PDG:
		lead, _ := strconv.Atoi((digits + "00")[:3])
		switch {
		case lead <= 354:
			n = 2
		case lead >= 950:
			// 950 to 999 goes up to 1000 with two digits: 0.0987 gives 0.10
			return shift(1, exp+1), exp
		}
	}
	place := exp - n + 1
	r := math.Round(shift(u, -place))
	// 0.0096 rounds up to 0.010, keep one digit: 0.01
	if r >= math.Pow10(n) {
		r /= 10
		place++
	}
	return shift(r, place), place
}

// Format writes v ± u with u rounded by rule and v rounded to the same
// decimal place, so Format(9.788, 0.1826, Auto, Plain) is "9.79 ± 0.18".
func Format(v, u float64, rule Rule, style Style) string {
	pm := " ± "
	if style == Latex {
		pm = ` \pm `
	}
	if math.IsNaN(v) || math.IsInf(v, 0) || math.IsNaN(u) || math.IsInf(u, 0) {
		return fmt.Sprint(v) + pm + fmt.Sprint(u)
	}
	if u == 0 {
		return exact(v)
	}
	ur, place := RoundUnc(math.Abs(u), rule)
	vr := roundAt(v, place)
	_, exp := mantissa(max(math.Abs(vr), ur))
	sci := place > 0 || exp <= -4 || exp >= 6
	if !sci {
		exp = 0
	}
	vs := fixed(shift(vr, -exp), place-exp)
	us := fixed(shift(ur, -exp), place-exp)
	e := strconv.Itoa(exp)

	switch {
	case style == Paren:
		// the uncertainty as digits of the last places: 9.79(18)
		s := vs + "(" + strconv.FormatFloat(math.Round(shift(ur, -place)), 'f', 0, 64) + ")"
		if sci {
			s += "e" + e
		}
		return s
	case !sci:
		return vs + pm + us
	case style == Latex:
		return "(" + vs + pm + us + `) \times 10^{` + e + "}"
	}
	return "(" + vs + pm + us + ")e" + e
}

func exact(v float64) string {
	if v == 0 {
		v = 0 // drops the sign of -0
	}
	return strconv.FormatFloat(v, 'g', 6, 64)
}

func roundAt(x float64, place int) float64 {
	return shift(math.Round(shift(x, -place)), place)
}

// fixed prints x with enough decimals to show the digit at place.
func fixed(x float64, place int) string {
	s := strconv.FormatFloat(x, 'f', max(0, -place), 64)
	if strings.Trim(s, "-0.") == "" {
		s = strings.TrimPrefix(s, "-")
	}
	return s
}

// mantissa returns the digits of x's shortest representation and the
// power of ten of the first digit, so 0.01826 gives "1826" and -2.
func mantissa(x float64) (string, int) {
	s := strconv.FormatFloat(math.Abs(x), 'e', -1, 64)
	m, e, _ := strings.Cut(s, "e")
	exp, _ := strconv.Atoi(e)
	return strings.Replace(m, ".", "", 1), exp
}

// shift returns x * 10^n, dividing for negative n so that 18 shifted by
// -2 is exactly 0.18.
func shift(x float64, n int) float64 {
	if n < 0 {
		return x / math.Pow10(-n)
	}
	return x * math.Pow10(n)
}
