package unc

import (
	"fmt"
	"math"
)

var constants = map[string]float64{
	"pi": math.Pi,
	"e":  math.E,
}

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
	}
	return 0, fmt.Errorf("cannot evaluate %s", n)
}
