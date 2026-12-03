package unc

import (
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
	"strings"
)

var constants = map[string]float64{
	"pi": math.Pi,
	"e":  math.E,
}

type function struct {
	f  func(float64) float64
	df func(float64) float64
}

const deg = math.Pi / 180

// sin, cos, ... work in radians, the versions ending in d in degrees
var funcs = map[string]function{
	"sqrt":  {math.Sqrt, func(x float64) float64 { return 0.5 / math.Sqrt(x) }},
	"exp":   {math.Exp, math.Exp},
	"ln":    {math.Log, func(x float64) float64 { return 1 / x }},
	"log10": {math.Log10, func(x float64) float64 { return 1 / (x * math.Ln10) }},
	"abs":   {math.Abs, sign},
	"sin":   {math.Sin, math.Cos},
	"cos":   {math.Cos, func(x float64) float64 { return -math.Sin(x) }},
	"tan":   {math.Tan, func(x float64) float64 { return 1 / (math.Cos(x) * math.Cos(x)) }},
	"asin":  {math.Asin, func(x float64) float64 { return 1 / math.Sqrt(1-x*x) }},
	"acos":  {math.Acos, func(x float64) float64 { return -1 / math.Sqrt(1-x*x) }},
	"atan":  {math.Atan, func(x float64) float64 { return 1 / (1 + x*x) }},
	"sind": {
		func(x float64) float64 { return math.Sin(x * deg) },
		func(x float64) float64 { return deg * math.Cos(x*deg) },
	},
	"cosd": {
		func(x float64) float64 { return math.Cos(x * deg) },
		func(x float64) float64 { return -deg * math.Sin(x*deg) },
	},
	"tand": {
		func(x float64) float64 { return math.Tan(x * deg) },
		func(x float64) float64 { return deg / (math.Cos(x*deg) * math.Cos(x*deg)) },
	},
	"asind": {
		func(x float64) float64 { return math.Asin(x) / deg },
		func(x float64) float64 { return 1 / (deg * math.Sqrt(1-x*x)) },
	},
	"acosd": {
		func(x float64) float64 { return math.Acos(x) / deg },
		func(x float64) float64 { return -1 / (deg * math.Sqrt(1-x*x)) },
	},
	"atand": {
		func(x float64) float64 { return math.Atan(x) / deg },
		func(x float64) float64 { return 1 / (deg * (1 + x*x)) },
	},
}

func sign(x float64) float64 {
	if x < 0 {
		return -1
	}
	return 1
}

// dual is a value with its derivatives. d is nil for constants.
type dual struct {
	v float64
	d []float64
}

// lin returns ca*a + cb*b. Zero entries are skipped so that an infinite
// coefficient does not turn them into NaN.
func lin(ca float64, a []float64, cb float64, b []float64) []float64 {
	if a == nil && b == nil {
		return nil
	}
	out := make([]float64, max(len(a), len(b)))
	for i, x := range a {
		if x != 0 {
			out[i] += ca * x
		}
	}
	for i, x := range b {
		if x != 0 {
			out[i] += cb * x
		}
	}
	return out
}

// Eval computes the formula for the given values. A value named pi or e
// is used instead of the constant.
func (e *Expr) Eval(vals map[string]float64) (float64, error) {
	r, err := e.eval(vals, nil)
	return r.v, err
}

// Grad computes the formula and its derivatives with respect to the
// names in wrt. Every name in wrt must have a value in vals.
func (e *Expr) Grad(vals map[string]float64, wrt []string) (float64, []float64, error) {
	r, err := e.eval(vals, wrt)
	if err != nil {
		return 0, nil, err
	}
	grad := make([]float64, len(wrt))
	copy(grad, r.d)
	return r.v, grad, nil
}

func (e *Expr) eval(vals map[string]float64, wrt []string) (dual, error) {
	index := make(map[string]int, len(wrt))
	for i, name := range wrt {
		if _, ok := vals[name]; !ok {
			return dual{}, fmt.Errorf("no value for %s", name)
		}
		index[name] = i
	}
	ev := evaluator{vals: vals, index: index, n: len(wrt)}
	return ev.eval(e.root)
}

type evaluator struct {
	vals  map[string]float64
	index map[string]int
	n     int
}

func (ev *evaluator) eval(n node) (dual, error) {
	switch n := n.(type) {
	case *numNode:
		return dual{v: n.val}, nil
	case *varNode:
		if v, ok := ev.vals[n.name]; ok {
			r := dual{v: v}
			if i, ok := ev.index[n.name]; ok {
				r.d = make([]float64, ev.n)
				r.d[i] = 1
			}
			return r, nil
		}
		if v, ok := constants[n.name]; ok {
			return dual{v: v}, nil
		}
		return dual{}, fmt.Errorf("no value for %s", n.name)
	case *negNode:
		x, err := ev.eval(n.x)
		return dual{-x.v, lin(-1, x.d, 0, nil)}, err
	case *binNode:
		x, err := ev.eval(n.x)
		if err != nil {
			return dual{}, err
		}
		y, err := ev.eval(n.y)
		if err != nil {
			return dual{}, err
		}
		return binary(n.op, x, y), nil
	case *funcNode:
		x, err := ev.eval(n.x)
		if err != nil {
			return dual{}, err
		}
		f := funcs[n.name]
		r := dual{v: f.f(x.v)}
		if x.d != nil {
			r.d = lin(f.df(x.v), x.d, 0, nil)
		}
		return r, nil
	}
	return dual{}, fmt.Errorf("cannot evaluate %s", n)
}

func binary(op byte, x, y dual) dual {
	switch op {
	case '+':
		return dual{x.v + y.v, lin(1, x.d, 1, y.d)}
	case '-':
		return dual{x.v - y.v, lin(1, x.d, -1, y.d)}
	case '*':
		return dual{x.v * y.v, lin(y.v, x.d, x.v, y.d)}
	case '/':
		v := x.v / y.v
		return dual{v, lin(1/y.v, x.d, -v/y.v, y.d)}
	case '^':
		v := math.Pow(x.v, y.v)
		var dx, dy float64
		if x.d != nil {
			dx = y.v * math.Pow(x.v, y.v-1)
		}
		if y.d != nil {
			dy = v * math.Log(x.v)
		}
		return dual{v, lin(dx, x.d, dy, y.d)}
	}
	panic("unknown operator " + string(op))
}

// Term is the part of the uncertainty that comes from one variable.
type Term struct {
	Name    string
	Value   float64
	Unc     float64
	Deriv   float64
	Contrib float64 // |Deriv| * Unc
	Share   float64 // fraction of the total variance
}

// Result is a propagated value. Terms are sorted by contribution,
// largest first.
type Result struct {
	Value float64
	Unc   float64
	Terms []Term
}

// Propagate computes the formula and its first order uncertainty,
// treating the measurements as independent.
func (e *Expr) Propagate(vals map[string]Measurement) (Result, error) {
	names, missing := e.variables(vals)
	if len(missing) > 0 {
		return Result{}, fmt.Errorf("no value for %s", strings.Join(missing, ", "))
	}
	x := make(map[string]float64, len(vals))
	for name, m := range vals {
		x[name] = m.Value
	}
	v, grad, err := e.Grad(x, names)
	if err != nil {
		return Result{}, err
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return Result{}, fmt.Errorf("the result is %g, not a finite number", v)
	}

	r := Result{Value: v, Terms: make([]Term, len(names))}
	var variance float64
	for i, name := range names {
		m := vals[name]
		t := Term{Name: name, Value: m.Value, Unc: m.Unc, Deriv: grad[i]}
		if m.Unc > 0 {
			if math.IsInf(t.Deriv, 0) || math.IsNaN(t.Deriv) {
				what := "infinite"
				if math.IsNaN(t.Deriv) {
					what = "undefined"
				}
				return Result{}, fmt.Errorf("the derivative with respect to %s is %s at %s = %g", name, what, name, m.Value)
			}
			t.Contrib = math.Abs(t.Deriv) * m.Unc
		}
		variance += t.Contrib * t.Contrib
		r.Terms[i] = t
	}
	r.Unc = math.Sqrt(variance)
	if variance > 0 {
		for i := range r.Terms {
			c := r.Terms[i].Contrib
			r.Terms[i].Share = c * c / variance
		}
	}
	sort.SliceStable(r.Terms, func(i, j int) bool {
		return r.Terms[i].Contrib > r.Terms[j].Contrib
	})
	return r, nil
}

// variables returns the names in the formula that need a value and the
// ones that are missing. pi and e only count when a value is given.
func (e *Expr) variables(vals map[string]Measurement) (names, missing []string) {
	for _, name := range e.Idents() {
		if _, ok := vals[name]; ok {
			names = append(names, name)
		} else if !IsConstant(name) {
			missing = append(missing, name)
		}
	}
	return names, missing
}

// IsConstant reports whether name is a built-in constant like pi.
func IsConstant(name string) bool {
	_, ok := constants[name]
	return ok
}

// MCResult is the outcome of a Monte Carlo run.
type MCResult struct {
	N       int // samples with a finite result
	Dropped int // samples where the formula was undefined
	Mean    float64
	Std     float64
	Lo, Hi  float64 // central 95% interval
}

// MonteCarlo evaluates the formula n times with every measurement drawn
// from a normal distribution with its value and uncertainty. Samples
// that give NaN or an infinite result are dropped.
func (e *Expr) MonteCarlo(vals map[string]Measurement, n int, seed uint64) (MCResult, error) {
	names, missing := e.variables(vals)
	if len(missing) > 0 {
		return MCResult{}, fmt.Errorf("no value for %s", strings.Join(missing, ", "))
	}
	if n < 2 {
		return MCResult{}, fmt.Errorf("need at least 2 samples, got %d", n)
	}
	rng := rand.New(rand.NewPCG(seed, seed))
	x := make(map[string]float64, len(vals))
	for name, m := range vals {
		x[name] = m.Value
	}
	ys := make([]float64, 0, n)
	for i := 0; i < n; i++ {
		for _, name := range names {
			if m := vals[name]; m.Unc > 0 {
				x[name] = m.Value + m.Unc*rng.NormFloat64()
			}
		}
		y, err := e.Eval(x)
		if err != nil {
			return MCResult{}, err
		}
		if !math.IsNaN(y) && !math.IsInf(y, 0) {
			ys = append(ys, y)
		}
	}
	if len(ys) < 2 {
		return MCResult{}, fmt.Errorf("the formula is undefined for %d of %d samples", n-len(ys), n)
	}
	s, err := Describe(ys)
	if err != nil {
		return MCResult{}, err
	}
	sort.Float64s(ys)
	return MCResult{
		N:       len(ys),
		Dropped: n - len(ys),
		Mean:    s.Mean,
		Std:     s.Std,
		Lo:      quantile(ys, 0.025),
		Hi:      quantile(ys, 0.975),
	}, nil
}

// quantile interpolates between the two nearest values of sorted xs.
func quantile(xs []float64, p float64) float64 {
	pos := p * float64(len(xs)-1)
	i := int(pos)
	if i+1 >= len(xs) {
		return xs[len(xs)-1]
	}
	f := pos - float64(i)
	return xs[i] + f*(xs[i+1]-xs[i])
}
