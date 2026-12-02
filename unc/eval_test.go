package unc

import (
	"math"
	"strings"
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

func propagate(t *testing.T, src string, vals map[string]Measurement) (Result, error) {
	t.Helper()
	e, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse(%q): %v", src, err)
	}
	return e.Propagate(vals)
}

func TestPropagatePendulum(t *testing.T) {
	r, err := propagate(t, "g = 4*pi^2*L/T^2", map[string]Measurement{
		"L": {1.200, 0.005},
		"T": {2.20, 0.02},
	})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(r.Value-9.788037) > 1e-6 || math.Abs(r.Unc-0.182578) > 1e-6 {
		t.Errorf("g = %g ± %g, want 9.788037 ± 0.182578", r.Value, r.Unc)
	}
	if len(r.Terms) != 2 || r.Terms[0].Name != "T" || r.Terms[1].Name != "L" {
		t.Fatalf("terms = %+v, want T then L", r.Terms)
	}
	if math.Abs(r.Terms[0].Share-0.950) > 5e-4 || math.Abs(r.Terms[1].Share-0.050) > 5e-4 {
		t.Errorf("shares = %.4f, %.4f, want 0.950, 0.050", r.Terms[0].Share, r.Terms[1].Share)
	}
	if want := -2 * r.Value / 2.20; math.Abs(r.Terms[0].Deriv-want) > 1e-9 {
		t.Errorf("dg/dT = %g, want %g", r.Terms[0].Deriv, want)
	}
}

func TestPropagateSharesAddToOne(t *testing.T) {
	tests := []struct {
		src  string
		vals map[string]Measurement
	}{
		{"a + b + c", map[string]Measurement{"a": {1, 0.1}, "b": {2, 0.3}, "c": {3, 0.2}}},
		{"x*y/z", map[string]Measurement{"x": {2, 0.01}, "y": {5, 0.5}, "z": {0.3, 0.02}}},
		{"n*sind(t)", map[string]Measurement{"n": {1.5, 0.01}, "t": {30, 1}, "k": {7, 1}}},
		{"sqrt(a^2 + b^2)", map[string]Measurement{"a": {3, 0.1}, "b": {4, 0.1}}},
	}
	for _, tt := range tests {
		r, err := propagate(t, tt.src, tt.vals)
		if err != nil {
			t.Errorf("%s: %v", tt.src, err)
			continue
		}
		var sum, variance float64
		for i, term := range r.Terms {
			sum += term.Share
			variance += term.Contrib * term.Contrib
			if i > 0 && term.Contrib > r.Terms[i-1].Contrib {
				t.Errorf("%s: terms not sorted: %+v", tt.src, r.Terms)
			}
		}
		if math.Abs(sum-1) > 1e-12 {
			t.Errorf("%s: shares add to %g", tt.src, sum)
		}
		if math.Abs(math.Sqrt(variance)-r.Unc) > 1e-12 {
			t.Errorf("%s: unc %g does not match the terms", tt.src, r.Unc)
		}
	}
}

func TestPropagateSum(t *testing.T) {
	r, err := propagate(t, "a + b", map[string]Measurement{"a": {1, 0.3}, "b": {2, 0.4}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Value != 3 || math.Abs(r.Unc-0.5) > 1e-15 {
		t.Errorf("a + b = %g ± %g, want 3 ± 0.5", r.Value, r.Unc)
	}
}

func TestPropagateExact(t *testing.T) {
	r, err := propagate(t, "2*x + y", map[string]Measurement{"x": {1, 0}, "y": {2, 0}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Value != 4 || r.Unc != 0 {
		t.Errorf("got %g ± %g, want 4 ± 0", r.Value, r.Unc)
	}
	for _, term := range r.Terms {
		if term.Share != 0 || term.Contrib != 0 {
			t.Errorf("exact term %+v should not contribute", term)
		}
	}
}

func TestPropagateConstants(t *testing.T) {
	r, err := propagate(t, "pi*d", map[string]Measurement{"d": {2, 0.1}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Terms) != 1 || r.Terms[0].Name != "d" {
		t.Errorf("terms = %+v, want only d", r.Terms)
	}

	r, err = propagate(t, "2*e", map[string]Measurement{"e": {1.5, 0.1}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Value != 3 || math.Abs(r.Unc-0.2) > 1e-15 {
		t.Errorf("2*e with e = 1.5 ± 0.1 gives %g ± %g, want 3 ± 0.2", r.Value, r.Unc)
	}
}

func TestPropagateErrors(t *testing.T) {
	tests := []struct {
		src  string
		vals map[string]Measurement
		want string
	}{
		{"a*b + c", map[string]Measurement{"b": {1, 0.1}}, "no value for a, c"},
		{"1/x", map[string]Measurement{"x": {0, 0.1}}, "not a finite number"},
		{"sqrt(x)", map[string]Measurement{"x": {-1, 0.1}}, "not a finite number"},
		{"sqrt(x)", map[string]Measurement{"x": {0, 0.1}}, "derivative with respect to x is infinite at x = 0"},
		{"asin(x)", map[string]Measurement{"x": {1, 0.01}}, "infinite"},
		{"x^y", map[string]Measurement{"x": {-2, 0.1}, "y": {2, 0.1}}, "undefined"},
	}
	for _, tt := range tests {
		r, err := propagate(t, tt.src, tt.vals)
		if err == nil {
			t.Errorf("%s: got %+v, want an error", tt.src, r)
			continue
		}
		if !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error %q, want it to mention %q", tt.src, err, tt.want)
		}
	}
}

func TestPropagateInfiniteDerivativeWithoutUncertainty(t *testing.T) {
	r, err := propagate(t, "sqrt(x) + y", map[string]Measurement{"x": {0, 0}, "y": {1, 0.1}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Value != 1 || math.Abs(r.Unc-0.1) > 1e-15 {
		t.Errorf("got %g ± %g, want 1 ± 0.1", r.Value, r.Unc)
	}
}

func monteCarlo(t *testing.T, src string, vals map[string]Measurement, n int) (MCResult, error) {
	t.Helper()
	e, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse(%q): %v", src, err)
	}
	return e.MonteCarlo(vals, n, 1)
}

func TestMonteCarloLinear(t *testing.T) {
	vals := map[string]Measurement{"a": {1, 0.1}, "b": {2, 0.2}}
	lin, err := propagate(t, "2*a + 3*b", vals)
	if err != nil {
		t.Fatal(err)
	}
	mc, err := monteCarlo(t, "2*a + 3*b", vals, 100000)
	if err != nil {
		t.Fatal(err)
	}
	if mc.N != 100000 || mc.Dropped != 0 {
		t.Errorf("N = %d, dropped = %d, want 100000 and 0", mc.N, mc.Dropped)
	}
	if math.Abs(mc.Mean-lin.Value) > 0.01 {
		t.Errorf("mean %g, want about %g", mc.Mean, lin.Value)
	}
	if math.Abs(mc.Std/lin.Unc-1) > 0.02 {
		t.Errorf("std %g, want about %g", mc.Std, lin.Unc)
	}
	lo, hi := lin.Value-1.96*lin.Unc, lin.Value+1.96*lin.Unc
	if math.Abs(mc.Lo-lo) > 0.03 || math.Abs(mc.Hi-hi) > 0.03 {
		t.Errorf("interval [%g, %g], want about [%g, %g]", mc.Lo, mc.Hi, lo, hi)
	}
}

func TestMonteCarloSameSeed(t *testing.T) {
	vals := map[string]Measurement{"L": {1.2, 0.005}, "T": {2.2, 0.02}}
	a, err := monteCarlo(t, "4*pi^2*L/T^2", vals, 1000)
	if err != nil {
		t.Fatal(err)
	}
	b, err := monteCarlo(t, "4*pi^2*L/T^2", vals, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Errorf("same seed gave %+v and %+v", a, b)
	}
}

func TestMonteCarloExact(t *testing.T) {
	r, err := monteCarlo(t, "x*y", map[string]Measurement{"x": {2, 0}, "y": {3, 0}}, 100)
	if err != nil {
		t.Fatal(err)
	}
	if r.Mean != 6 || r.Std != 0 || r.Lo != 6 || r.Hi != 6 {
		t.Errorf("got %+v, want every sample at 6", r)
	}
}

func TestMonteCarloDropsUndefined(t *testing.T) {
	r, err := monteCarlo(t, "sqrt(x)", map[string]Measurement{"x": {0, 1}}, 10000)
	if err != nil {
		t.Fatal(err)
	}
	if r.N+r.Dropped != 10000 {
		t.Errorf("N + dropped = %d, want 10000", r.N+r.Dropped)
	}
	if r.Dropped < 4500 || r.Dropped > 5500 {
		t.Errorf("dropped %d samples, want about half", r.Dropped)
	}
	if r.Lo < 0 || !(r.Lo < r.Mean && r.Mean < r.Hi) {
		t.Errorf("got %+v, want 0 <= Lo < Mean < Hi", r)
	}
}

func TestMonteCarloErrors(t *testing.T) {
	tests := []struct {
		src  string
		vals map[string]Measurement
		n    int
		want string
	}{
		{"a + b", map[string]Measurement{"a": {1, 0.1}}, 100, "no value for b"},
		{"sqrt(x)", map[string]Measurement{"x": {-5, 0.1}}, 100, "undefined for 100 of 100"},
		{"x", map[string]Measurement{"x": {1, 0.1}}, 1, "at least 2 samples"},
	}
	for _, tt := range tests {
		r, err := monteCarlo(t, tt.src, tt.vals, tt.n)
		if err == nil {
			t.Errorf("%s: got %+v, want an error", tt.src, r)
			continue
		}
		if !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error %q, want it to mention %q", tt.src, err, tt.want)
		}
	}
}
