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

func TestGradMatchesNumeric(t *testing.T) {
	tests := []struct {
		src  string
		vals map[string]float64
	}{
		{"4*pi^2*L/T^2", map[string]float64{"L": 1.2, "T": 2.2}},
		{"a*b - a/b", map[string]float64{"a": 1.5, "b": -0.7}},
		{"x^y", map[string]float64{"x": 1.7, "y": 2.3}},
		{"2^x + x^3", map[string]float64{"x": -1.3}},
		{"-x^2 + 3*x", map[string]float64{"x": 0.8}},
		{"(x - y)/(x + y)", map[string]float64{"x": 2, "y": 1}},
		{"sqrt(x)*exp(-y)", map[string]float64{"x": 2, "y": 0.5}},
		{"ln(x) + log10(y)", map[string]float64{"x": 3, "y": 7}},
		{"abs(x)*y", map[string]float64{"x": -2, "y": 3}},
		{"sin(x)*cos(y) + tan(x*y)", map[string]float64{"x": 0.3, "y": 0.7}},
		{"asin(x) + acos(y) + atan(x*y)", map[string]float64{"x": 0.2, "y": 0.6}},
		{"sind(a)/cosd(b) + tand(a)", map[string]float64{"a": 30, "b": 50}},
		{"asind(x) + acosd(y) + atand(x/y)", map[string]float64{"x": 0.3, "y": 0.4}},
		{"n1*sind(t1)/sind(t2)", map[string]float64{"n1": 1.0003, "t1": 40, "t2": 25}},
	}
	for _, tt := range tests {
		e, err := Parse(tt.src)
		if err != nil {
			t.Fatalf("Parse(%q): %v", tt.src, err)
		}
		var wrt []string
		for _, name := range e.Idents() {
			if _, ok := tt.vals[name]; ok {
				wrt = append(wrt, name)
			}
		}
		v, grad, err := e.Grad(tt.vals, wrt)
		if err != nil {
			t.Fatalf("Grad(%q): %v", tt.src, err)
		}
		if want := evalString(t, tt.src, tt.vals); v != want {
			t.Errorf("%s: Grad value %g, Eval %g", tt.src, v, want)
		}
		for i, name := range wrt {
			want := centralDiff(t, e, tt.vals, name)
			if math.Abs(grad[i]-want) > 1e-6*math.Max(1, math.Abs(want)) {
				t.Errorf("%s: d/d%s = %g, numeric %g", tt.src, name, grad[i], want)
			}
		}
	}
}

func centralDiff(t *testing.T, e *Expr, vals map[string]float64, name string) float64 {
	t.Helper()
	x := vals[name]
	h := 1e-6 * math.Max(1, math.Abs(x))
	shifted := make(map[string]float64, len(vals))
	for k, v := range vals {
		shifted[k] = v
	}
	shifted[name] = x + h
	up, err := e.Eval(shifted)
	if err != nil {
		t.Fatal(err)
	}
	shifted[name] = x - h
	down, err := e.Eval(shifted)
	if err != nil {
		t.Fatal(err)
	}
	return (up - down) / (2 * h)
}

func TestGradUnusedName(t *testing.T) {
	e, err := Parse("2*a")
	if err != nil {
		t.Fatal(err)
	}
	_, grad, err := e.Grad(map[string]float64{"a": 1, "b": 5}, []string{"b", "a"})
	if err != nil {
		t.Fatal(err)
	}
	if grad[0] != 0 || grad[1] != 2 {
		t.Errorf("grad = %v, want [0 2]", grad)
	}
}

func TestGradInfiniteDoesNotSpread(t *testing.T) {
	tests := []struct {
		src  string
		want []float64
	}{
		{"sqrt(a) + b", []float64{math.Inf(1), 1}},
		{"sqrt(a)*b", []float64{math.Inf(1), 0}},
		{"b - sqrt(a)", []float64{math.Inf(-1), 1}},
	}
	vals := map[string]float64{"a": 0, "b": 2}
	for _, tt := range tests {
		e, err := Parse(tt.src)
		if err != nil {
			t.Fatal(err)
		}
		_, grad, err := e.Grad(vals, []string{"a", "b"})
		if err != nil {
			t.Fatal(err)
		}
		for i := range tt.want {
			if grad[i] != tt.want[i] {
				t.Errorf("%s: grad = %v, want %v", tt.src, grad, tt.want)
				break
			}
		}
	}
}

func TestGradMissingValue(t *testing.T) {
	e, err := Parse("a + b")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.Grad(map[string]float64{"a": 1}, []string{"a", "b"}); err == nil {
		t.Error("expected an error for missing b")
	}
}
