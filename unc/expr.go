package unc

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

type tokenKind int

const (
	tokEOF tokenKind = iota
	tokNum
	tokName
	tokOp
)

type token struct {
	kind tokenKind
	text string
	num  float64
	pos  int // 1-based, counted in characters
}

func lex(src string) ([]token, error) {
	rs := []rune(src)
	var toks []token
	i := 0
	for i < len(rs) {
		r := rs[i]
		start := i
		switch {
		case unicode.IsSpace(r):
			i++
			continue
		case isDigit(r) || r == '.':
			i = scanNumber(rs, i)
			text := string(rs[start:i])
			v, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return nil, fmt.Errorf("bad number %q at position %d", text, start+1)
			}
			toks = append(toks, token{kind: tokNum, text: text, num: v, pos: start + 1})
		case r == 'π':
			i++
			toks = append(toks, token{kind: tokName, text: "pi", pos: start + 1})
		case unicode.IsLetter(r) || r == '_':
			for i < len(rs) && rs[i] != 'π' && (unicode.IsLetter(rs[i]) || isDigit(rs[i]) || rs[i] == '_') {
				i++
			}
			toks = append(toks, token{kind: tokName, text: string(rs[start:i]), pos: start + 1})
		case r == '*' && i+1 < len(rs) && rs[i+1] == '*':
			i += 2
			toks = append(toks, token{kind: tokOp, text: "^", pos: start + 1})
		case strings.ContainsRune("+-*/^()=", r):
			i++
			toks = append(toks, token{kind: tokOp, text: string(r), pos: start + 1})
		case opAliases[r] != "":
			i++
			toks = append(toks, token{kind: tokOp, text: opAliases[r], pos: start + 1})
		default:
			return nil, fmt.Errorf("unexpected %q at position %d", r, start+1)
		}
	}
	toks = append(toks, token{kind: tokEOF, pos: len(rs) + 1})
	return toks, nil
}

var opAliases = map[rune]string{
	'×': "*",
	'·': "*",
	'⋅': "*",
	'−': "-",
}

// "2e" is the number 2 followed by the name e, not an exponent.
func scanNumber(rs []rune, i int) int {
	for i < len(rs) && isDigit(rs[i]) {
		i++
	}
	if i < len(rs) && rs[i] == '.' {
		i++
		for i < len(rs) && isDigit(rs[i]) {
			i++
		}
	}
	if i < len(rs) && (rs[i] == 'e' || rs[i] == 'E') {
		j := i + 1
		if j < len(rs) && (rs[j] == '+' || rs[j] == '-') {
			j++
		}
		if j < len(rs) && isDigit(rs[j]) {
			for j < len(rs) && isDigit(rs[j]) {
				j++
			}
			i = j
		}
	}
	return i
}

func isDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

type node interface {
	String() string
}

type numNode struct {
	val float64
}

type varNode struct {
	name string
}

type negNode struct {
	x node
}

type binNode struct {
	op   byte
	x, y node
}

type funcNode struct {
	name string
	x    node
}

func (n *numNode) String() string { return strconv.FormatFloat(n.val, 'g', -1, 64) }
func (n *varNode) String() string { return n.name }
func (n *negNode) String() string { return "(-" + n.x.String() + ")" }
func (n *binNode) String() string {
	return "(" + n.x.String() + " " + string(n.op) + " " + n.y.String() + ")"
}
func (n *funcNode) String() string { return n.name + "(" + n.x.String() + ")" }

// Expr is a parsed formula. Name is set when the formula starts with "name =".
type Expr struct {
	Name string
	root node
}

func Parse(src string) (*Expr, error) {
	toks, err := lex(src)
	if err != nil {
		return nil, err
	}
	e := &Expr{}
	p := &parser{toks: toks}
	if len(toks) >= 3 && toks[0].kind == tokName && toks[1].kind == tokOp && toks[1].text == "=" {
		e.Name = toks[0].text
		p.i = 2
		if p.peek().kind == tokEOF {
			return nil, fmt.Errorf("nothing after = at position %d", toks[1].pos)
		}
	}
	if p.peek().kind == tokEOF {
		return nil, fmt.Errorf("empty formula")
	}
	e.root, err = p.expr()
	if err != nil {
		return nil, err
	}
	if t := p.peek(); t.kind != tokEOF {
		return nil, extraToken(t)
	}
	return e, nil
}

// Idents returns the names used in the formula in order of first use,
// including pi and e if they appear.
func (e *Expr) Idents() []string {
	var names []string
	seen := map[string]bool{}
	var walk func(n node)
	walk = func(n node) {
		switch n := n.(type) {
		case *varNode:
			if !seen[n.name] {
				seen[n.name] = true
				names = append(names, n.name)
			}
		case *negNode:
			walk(n.x)
		case *binNode:
			walk(n.x)
			walk(n.y)
		case *funcNode:
			walk(n.x)
		}
	}
	walk(e.root)
	return names
}

// expr  = term {("+" | "-") term}
// term  = unary {("*" | "/") unary}
// unary = ("-" | "+") unary | power
// power = atom ["^" unary]    so -2^2 = -4 and 2^3^2 = 2^9
// atom  = number | name | func "(" expr ")" | "(" expr ")"
type parser struct {
	toks []token
	i    int
}

func (p *parser) peek() token {
	return p.toks[p.i]
}

func (p *parser) next() token {
	t := p.toks[p.i]
	if t.kind != tokEOF {
		p.i++
	}
	return t
}

func (p *parser) isOp(op string) bool {
	t := p.peek()
	return t.kind == tokOp && t.text == op
}

func (p *parser) expr() (node, error) {
	x, err := p.term()
	if err != nil {
		return nil, err
	}
	for p.isOp("+") || p.isOp("-") {
		op := p.next().text[0]
		y, err := p.term()
		if err != nil {
			return nil, err
		}
		x = &binNode{op: op, x: x, y: y}
	}
	return x, nil
}

func (p *parser) term() (node, error) {
	x, err := p.unary()
	if err != nil {
		return nil, err
	}
	for p.isOp("*") || p.isOp("/") {
		op := p.next().text[0]
		y, err := p.unary()
		if err != nil {
			return nil, err
		}
		x = &binNode{op: op, x: x, y: y}
	}
	return x, nil
}

func (p *parser) unary() (node, error) {
	if p.isOp("-") || p.isOp("+") {
		neg := p.next().text == "-"
		x, err := p.unary()
		if err != nil {
			return nil, err
		}
		if neg {
			return &negNode{x: x}, nil
		}
		return x, nil
	}
	return p.power()
}

func (p *parser) power() (node, error) {
	x, err := p.atom()
	if err != nil {
		return nil, err
	}
	if p.isOp("^") {
		p.next()
		y, err := p.unary()
		if err != nil {
			return nil, err
		}
		return &binNode{op: '^', x: x, y: y}, nil
	}
	return x, nil
}

func (p *parser) atom() (node, error) {
	t := p.next()
	switch {
	case t.kind == tokNum:
		return &numNode{val: t.num}, nil
	case t.kind == tokName:
		if t.text == "log" {
			return nil, fmt.Errorf("log at position %d is ambiguous, use ln or log10", t.pos)
		}
		_, isFunc := funcs[t.text]
		if p.isOp("(") {
			if !isFunc {
				return nil, fmt.Errorf("unknown function %q at position %d", t.text, t.pos)
			}
			open := p.next()
			x, err := p.group(open)
			if err != nil {
				return nil, err
			}
			return &funcNode{name: t.text, x: x}, nil
		}
		if isFunc {
			return nil, fmt.Errorf("%s at position %d needs brackets", t.text, t.pos)
		}
		return &varNode{name: t.text}, nil
	case t.kind == tokOp && t.text == "(":
		return p.group(t)
	case t.kind == tokEOF:
		prev := p.toks[p.i-1]
		return nil, fmt.Errorf("missing value after %q at position %d", prev.text, prev.pos)
	}
	return nil, fmt.Errorf("unexpected %q at position %d", t.text, t.pos)
}

// group parses the rest of a bracket after the opening "(".
func (p *parser) group(open token) (node, error) {
	x, err := p.expr()
	if err != nil {
		return nil, err
	}
	t := p.peek()
	if t.kind == tokEOF {
		return nil, fmt.Errorf("missing ) for the bracket at position %d", open.pos)
	}
	if !p.isOp(")") {
		return nil, extraToken(t)
	}
	p.next()
	return x, nil
}

// extraToken explains a token that cannot follow a complete expression.
func extraToken(t token) error {
	if t.kind == tokNum || t.kind == tokName || (t.kind == tokOp && t.text == "(") {
		return fmt.Errorf("missing operator before %q at position %d (use * to multiply)", t.text, t.pos)
	}
	if t.kind == tokOp && t.text == ")" {
		return fmt.Errorf("unmatched ) at position %d", t.pos)
	}
	return fmt.Errorf("unexpected %q at position %d", t.text, t.pos)
}
