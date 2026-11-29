package unc

import (
	"math"
	"testing"
)

func evalString(t *testing.T, src string, vals map[string]float64) float64 {
	t.Helper()
	e, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse(%q): %v", src, err)
	}
	v, err := e.Eval(vals)
	if err != nil {
		t.Fatalf("Eval(%q): %v", src, err)
	}
	return v
}

func TestEval(t *testing.T) {
	vals := map[string]float64{"L": 1.2, "T": 2.2, "x": 3}
	tests := []struct {
		src  string
		want float64
	}{
		{"1 + 2*3", 7},
		{"(1 + 2)*3", 9},
		{"10/4", 2.5},
		{"x - 1 - 1", 1},
		{"2^-1", 0.5},
		{"x^2", 9},
		{"4*pi^2*L/T^2", 4 * math.Pi * math.Pi * 1.2 / (2.2 * 2.2)},
		{"e", math.E},
	}
	for _, tt := range tests {
		got := evalString(t, tt.src, vals)
		if math.Abs(got-tt.want) > 1e-12*math.Max(1, math.Abs(tt.want)) {
			t.Errorf("%s = %g, want %g", tt.src, got, tt.want)
		}
	}
}

func TestEvalValueWinsOverConstant(t *testing.T) {
	got := evalString(t, "2*e", map[string]float64{"e": 1.5})
	if got != 3 {
		t.Errorf("2*e with e=1.5 = %g, want 3", got)
	}
}

func TestEvalMissingValue(t *testing.T) {
	e, err := Parse("a + b")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Eval(map[string]float64{"a": 1}); err == nil {
		t.Error("expected an error for missing b")
	}
}

func TestEvalFunctions(t *testing.T) {
	vals := map[string]float64{"x": 0.5, "theta": math.Pi / 6}
	tests := []struct {
		src  string
		want float64
	}{
		{"sqrt(16)", 4},
		{"exp(0)", 1},
		{"ln(e^2)", 2},
		{"log10(1000)", 3},
		{"abs(-2.5)", 2.5},
		{"sin(theta)", 0.5},
		{"cos(0)", 1},
		{"tan(pi/4)", 1},
		{"asin(x)", math.Pi / 6},
		{"acos(x)", math.Pi / 3},
		{"atan(1)", math.Pi / 4},
		{"2*sin(theta)^2", 0.5},
		{"-sqrt(4)", -2},
		{"sqrt(sqrt(16))", 2},
	}
	for _, tt := range tests {
		got := evalString(t, tt.src, vals)
		if math.Abs(got-tt.want) > 1e-12 {
			t.Errorf("%s = %g, want %g", tt.src, got, tt.want)
		}
	}
}

func TestEvalDegrees(t *testing.T) {
	tests := []struct {
		src  string
		want float64
	}{
		{"sind(30)", 0.5},
		{"cosd(60)", 0.5},
		{"tand(45)", 1},
		{"sind(90)", 1},
		{"asind(0.5)", 30},
		{"acosd(0.5)", 60},
		{"atand(1)", 45},
		{"cosd(180)", -1},
	}
	for _, tt := range tests {
		got := evalString(t, tt.src, nil)
		if math.Abs(got-tt.want) > 1e-12*math.Max(1, math.Abs(tt.want)) {
			t.Errorf("%s = %g, want %g", tt.src, got, tt.want)
		}
	}
}

func TestParseFunction(t *testing.T) {
	e, err := Parse("sin(x)^2 + 1")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := e.root.String(), "((sin(x) ^ 2) + 1)"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
