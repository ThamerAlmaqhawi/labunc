package unc

import (
	"fmt"
	"math"
	"math/big"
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
	r := roundAt(u, place)
	// 0.0096 rounds up to 0.010, keep one digit: 0.01
	if _, e := mantissa(r); e > exp {
		place++
	}
	return r, place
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
		s := vs + "(" + roundRat(ur, place).String() + ")"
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

// Split rounds v and u like Format but returns them as two numbers for
// separate CSV columns: Split(9.788, 0.1826, Auto) gives "9.79", "0.18".
func Split(v, u float64, rule Rule) (string, string) {
	if math.IsNaN(v) || math.IsInf(v, 0) || math.IsNaN(u) || math.IsInf(u, 0) {
		return fmt.Sprint(v), fmt.Sprint(u)
	}
	if u == 0 {
		return exact(v), "0"
	}
	ur, place := RoundUnc(math.Abs(u), rule)
	return number(roundAt(v, place), place), number(ur, place)
}

// number writes x down to the given decimal place, in e notation when it
// is very small or very large.
func number(x float64, place int) string {
	_, exp := mantissa(x)
	if x == 0 {
		exp = place
	}
	if exp > -4 && exp < 6 {
		return fixed(x, place)
	}
	return fixed(shift(x, -exp), place-exp) + "e" + strconv.Itoa(exp)
}

func exact(v float64) string {
	if v == 0 {
		v = 0 // drops the sign of -0
	}
	return strconv.FormatFloat(v, 'g', 6, 64)
}

// roundAt rounds x to the given decimal place. It works on the shortest
// decimal form of x, so halves go up: 2.675 to two decimals is 2.68.
func roundAt(x float64, place int) float64 {
	f, _ := strconv.ParseFloat(roundRat(x, place).String()+"e"+strconv.Itoa(place), 64)
	return f
}

// roundRat returns x / 10^place rounded half away from zero.
func roundRat(x float64, place int) *big.Int {
	r, _ := new(big.Rat).SetString(strconv.FormatFloat(x, 'g', -1, 64))
	p := new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(abs(place))), nil))
	if place < 0 {
		r.Mul(r, p)
	} else {
		r.Quo(r, p)
	}
	q, m := new(big.Int).QuoRem(r.Num(), r.Denom(), new(big.Int))
	if m.Abs(m).Lsh(m, 1).Cmp(r.Denom()) >= 0 {
		q.Add(q, big.NewInt(int64(r.Sign())))
	}
	return q
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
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
