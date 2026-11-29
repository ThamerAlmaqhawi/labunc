package unc

import (
	"fmt"
	"math"
)

var constants = map[string]float64{
	"pi": math.Pi,
	"e":  math.E,
}

// sin, cos, ... work in radians, the versions ending in d in degrees
var funcs = map[string]func(float64) float64{
	"sqrt":  math.Sqrt,
	"exp":   math.Exp,
	"ln":    math.Log,
	"log10": math.Log10,
	"abs":   math.Abs,
	"sin":   math.Sin,
	"cos":   math.Cos,
	"tan":   math.Tan,
	"asin":  math.Asin,
	"acos":  math.Acos,
	"atan":  math.Atan,
	"sind":  func(x float64) float64 { return math.Sin(x * deg) },
	"cosd":  func(x float64) float64 { return math.Cos(x * deg) },
	"tand":  func(x float64) float64 { return math.Tan(x * deg) },
	"asind": func(x float64) float64 { return math.Asin(x) / deg },
	"acosd": func(x float64) float64 { return math.Acos(x) / deg },
	"atand": func(x float64) float64 { return math.Atan(x) / deg },
}

const deg = math.Pi / 180

// Eval computes the formula for the given values. A value named pi or e
// is used instead of the constant.
func (e *Expr) Eval(vals map[string]float64) (float64, error) {
	return eval(e.root, vals)
}

func eval(n node, vals map[string]float64) (float64, error) {
	switch n := n.(type) {
	case *numNode:
		return n.val, nil
	case *varNode:
		if v, ok := vals[n.name]; ok {
			return v, nil
		}
		if v, ok := constants[n.name]; ok {
			return v, nil
		}
		return 0, fmt.Errorf("no value for %s", n.name)
	case *negNode:
		x, err := eval(n.x, vals)
		return -x, err
	case *binNode:
		x, err := eval(n.x, vals)
		if err != nil {
			return 0, err
		}
		y, err := eval(n.y, vals)
		if err != nil {
			return 0, err
		}
		switch n.op {
		case '+':
			return x + y, nil
		case '-':
			return x - y, nil
		case '*':
			return x * y, nil
		case '/':
			return x / y, nil
		case '^':
			return math.Pow(x, y), nil
		}
	case *funcNode:
		x, err := eval(n.x, vals)
		if err != nil {
			return 0, err
		}
		return funcs[n.name](x), nil
	}
	return 0, fmt.Errorf("cannot evaluate %s", n)
}
