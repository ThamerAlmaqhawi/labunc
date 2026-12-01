package unc

import (
	"math"
	"testing"
)

func TestFormat(t *testing.T) {
	tests := []struct {
		v, u  float64
		rule  Rule
		style Style
		want  string
	}{
		{9.788, 0.1826, Auto, Plain, "9.79 ± 0.18"},
		{9.788, 0.1826, OneDigit, Plain, "9.8 ± 0.2"},
		{9.788, 0.1826, TwoDigits, Plain, "9.79 ± 0.18"},
		{9.788, 0.0987, PDG, Plain, "9.79 ± 0.10"},
		{2.204, 0.0096, Auto, Plain, "2.20 ± 0.01"},
		{12345, 312, Auto, Plain, "(1.23 ± 0.03)e4"},
		{6.67430e-11, 1.5e-15, Auto, Plain, "(6.67430 ± 0.00015)e-11"},
		{6.67430e-11, 1.5e-15, Auto, Paren, "6.67430(15)e-11"},
		{6.67430e-11, 1.5e-15, Auto, Latex, `(6.67430 \pm 0.00015) \times 10^{-11}`},
		{-0.001, 0.2, Auto, Plain, "0.0 ± 0.2"},
		{9.788, 0.1826, Auto, Paren, "9.79(18)"},
		{9.788, 0.1826, Auto, Latex, `9.79 \pm 0.18`},
		{1234, 5, Auto, Paren, "1234(5)"},
		{12345, 312, Auto, Paren, "1.23(3)e4"},
		{1.23e-4, 1.2e-5, Auto, Plain, "(1.23 ± 0.12)e-4"},
		{123456, 2, Auto, Plain, "123456 ± 2"},
		{1234567, 2, Auto, Plain, "(1.234567 ± 0.000002)e6"},
		{-9.788, 0.1826, Auto, Plain, "-9.79 ± 0.18"},
		{1, -0.1, Auto, Plain, "1.00 ± 0.10"},
		{2.675, 0.01, OneDigit, Plain, "2.68 ± 0.01"},
	}
	for _, tt := range tests {
		got := Format(tt.v, tt.u, tt.rule, tt.style)
		if got != tt.want {
			t.Errorf("Format(%g, %g, %d, %d) = %q, want %q", tt.v, tt.u, tt.rule, tt.style, got, tt.want)
		}
	}
}

func TestFormatExact(t *testing.T) {
	tests := []struct {
		v    float64
		want string
	}{
		{9.81, "9.81"},
		{1.0 / 3, "0.333333"},
		{math.Copysign(0, -1), "0"},
		{1e-7, "1e-07"},
	}
	for _, tt := range tests {
		if got := Format(tt.v, 0, Auto, Plain); got != tt.want {
			t.Errorf("Format(%g, 0) = %q, want %q", tt.v, got, tt.want)
		}
	}
}

func TestSplit(t *testing.T) {
	tests := []struct {
		v, u     float64
		rule     Rule
		val, unc string
	}{
		{9.788, 0.1826, Auto, "9.79", "0.18"},
		{9.788, 0.1826, OneDigit, "9.8", "0.2"},
		{9.8696, 0.198, Auto, "9.87", "0.20"},
		{2.204, 0.0096, Auto, "2.20", "0.01"},
		{12345, 312, Auto, "12300", "300"},
		{6.67430e-11, 1.5e-15, Auto, "6.67430e-11", "1.5e-15"},
		{1234567, 2, Auto, "1.234567e6", "2"},
		{-0.001, 0.2, Auto, "0.0", "0.2"},
		{0, 1.5e-15, Auto, "0e-16", "1.5e-15"},
		{-9.788, -0.1826, Auto, "-9.79", "0.18"},
		{9.81, 0, Auto, "9.81", "0"},
	}
	for _, tt := range tests {
		val, unc := Split(tt.v, tt.u, tt.rule)
		if val != tt.val || unc != tt.unc {
			t.Errorf("Split(%g, %g, %d) = %q, %q, want %q, %q", tt.v, tt.u, tt.rule, val, unc, tt.val, tt.unc)
		}
	}
}

func TestRoundUnc(t *testing.T) {
	tests := []struct {
		u     float64
		rule  Rule
		want  float64
		place int
	}{
		{0.1826, Auto, 0.18, -2},
		{0.25, OneDigit, 0.3, -1},
		{0.35, Auto, 0.4, -1},
		{0.0254, TwoDigits, 0.025, -3},
		{312, Auto, 300, 2},
		{0.0354, PDG, 0.035, -3},
		{0.0355, PDG, 0.04, -2},
		{0.949, PDG, 0.9, -1},
		{0.0987, PDG, 0.10, -2},
		{0.95, PDG, 1.0, -1},
		{0.0096, Auto, 0.01, -2},
		{0.096, OneDigit, 0.1, -1},
	}
	for _, tt := range tests {
		got, place := RoundUnc(tt.u, tt.rule)
		if got != tt.want || place != tt.place {
			t.Errorf("RoundUnc(%g, %d) = %g, %d, want %g, %d", tt.u, tt.rule, got, place, tt.want, tt.place)
		}
	}
}

func TestRoundHalvesUp(t *testing.T) {
	tests := []struct {
		x     float64
		place int
		want  float64
	}{
		{2.675, -2, 2.68},
		{0.25, -1, 0.3},
		{-0.25, -1, -0.3},
		{1.005, -2, 1.01},
		{150, 2, 200},
		{0.125, -2, 0.13},
	}
	for _, tt := range tests {
		if got := roundAt(tt.x, tt.place); got != tt.want {
			t.Errorf("roundAt(%g, %d) = %g, want %g", tt.x, tt.place, got, tt.want)
		}
	}
}

func TestParseRuleAndStyle(t *testing.T) {
	rules := map[string]Rule{"auto": Auto, "1": OneDigit, "2": TwoDigits, "PDG": PDG}
	for s, want := range rules {
		got, err := ParseRule(s)
		if err != nil || got != want {
			t.Errorf("ParseRule(%q) = %d, %v, want %d", s, got, err, want)
		}
	}
	if _, err := ParseRule("3"); err == nil {
		t.Error("ParseRule(\"3\") should fail")
	}

	styles := map[string]Style{"plain": Plain, "latex": Latex, "paren": Paren, "concise": Paren}
	for s, want := range styles {
		got, err := ParseStyle(s)
		if err != nil || got != want {
			t.Errorf("ParseStyle(%q) = %d, %v, want %d", s, got, err, want)
		}
	}
	if _, err := ParseStyle("csv"); err == nil {
		t.Error("ParseStyle(\"csv\") should fail")
	}
}
