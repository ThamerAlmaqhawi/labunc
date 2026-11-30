package unc

import (
	"strings"
	"testing"
)

func tokenTexts(toks []token) []string {
	var out []string
	for _, t := range toks {
		if t.kind != tokEOF {
			out = append(out, t.text)
		}
	}
	return out
}

func TestLex(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{"4*pi^2*L/T^2", "4 * pi ^ 2 * L / T ^ 2"},
		{"  a + b  ", "a + b"},
		{"(x-1)/(x+1)", "( x - 1 ) / ( x + 1 )"},
		{"1.5e-3*L_0", "1.5e-3 * L_0"},
		{".5+2.", ".5 + 2."},
		{"2e", "2 e"},
		{"2e+x", "2 e + x"},
		{"3E2", "3E2"},
		{"θ1", "θ1"},
	}
	for _, tt := range tests {
		toks, err := lex(tt.src)
		if err != nil {
			t.Errorf("lex(%q): %v", tt.src, err)
			continue
		}
		got := strings.Join(tokenTexts(toks), " ")
		if got != tt.want {
			t.Errorf("lex(%q) = %q, want %q", tt.src, got, tt.want)
		}
	}
}

func TestLexNumbers(t *testing.T) {
	tests := []struct {
		src  string
		want float64
	}{
		{"0", 0},
		{"12", 12},
		{".5", 0.5},
		{"1.5e-3", 1.5e-3},
		{"6.67430e-11", 6.67430e-11},
		{"2E+3", 2000},
	}
	for _, tt := range tests {
		toks, err := lex(tt.src)
		if err != nil {
			t.Fatalf("lex(%q): %v", tt.src, err)
		}
		if len(toks) != 2 || toks[0].kind != tokNum {
			t.Fatalf("lex(%q) gave %v, want one number", tt.src, toks)
		}
		if toks[0].num != tt.want {
			t.Errorf("lex(%q) = %g, want %g", tt.src, toks[0].num, tt.want)
		}
	}
}

func TestLexPositions(t *testing.T) {
	toks, err := lex("a + bc")
	if err != nil {
		t.Fatal(err)
	}
	want := []int{1, 3, 5, 7}
	for i, p := range want {
		if toks[i].pos != p {
			t.Errorf("token %d at %d, want %d", i, toks[i].pos, p)
		}
	}
	if toks[3].kind != tokEOF {
		t.Errorf("last token is not EOF")
	}
}

func TestLexErrors(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{"2 $ 3", "unexpected '$' at position 3"},
		{"1 + .", `bad number "." at position 5`},
		{"x, y", "unexpected ',' at position 2"},
	}
	for _, tt := range tests {
		_, err := lex(tt.src)
		if err == nil {
			t.Errorf("lex(%q): no error", tt.src)
			continue
		}
		if err.Error() != tt.want {
			t.Errorf("lex(%q) error = %q, want %q", tt.src, err, tt.want)
		}
	}
}

func TestParsePrecedence(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{"1 + 2*3", "(1 + (2 * 3))"},
		{"1*2 + 3", "((1 * 2) + 3)"},
		{"a - b - c", "((a - b) - c)"},
		{"a / b / c", "((a / b) / c)"},
		{"a / b * c", "((a / b) * c)"},
		{"(a + b)*c", "((a + b) * c)"},
		{"2^3^2", "(2 ^ (3 ^ 2))"},
		{"-2^2", "(-(2 ^ 2))"},
		{"2^-1", "(2 ^ (-1))"},
		{"-a*b", "((-a) * b)"},
		{"a*-b", "(a * (-b))"},
		{"--a", "(-(-a))"},
		{"+a", "a"},
		{"a^2*b", "((a ^ 2) * b)"},
		{"4*pi^2*L/T^2", "(((4 * (pi ^ 2)) * L) / (T ^ 2))"},
		{"((x))", "x"},
	}
	for _, tt := range tests {
		e, err := Parse(tt.src)
		if err != nil {
			t.Errorf("Parse(%q): %v", tt.src, err)
			continue
		}
		if got := e.root.String(); got != tt.want {
			t.Errorf("Parse(%q) = %s, want %s", tt.src, got, tt.want)
		}
	}
}

func TestParseValues(t *testing.T) {
	tests := []struct {
		src  string
		want float64
	}{
		{"-2^2", -4},
		{"2^3^2", 512},
		{"2^-1", 0.5},
		{"(-2)^2", 4},
		{"8/2/2", 2},
		{"1 - 2 + 3", 2},
	}
	for _, tt := range tests {
		if got := evalString(t, tt.src, nil); got != tt.want {
			t.Errorf("%s = %g, want %g", tt.src, got, tt.want)
		}
	}
}

func TestParseRejectsLog(t *testing.T) {
	for _, src := range []string{"log(10)", "2*log(x)", "log"} {
		_, err := Parse(src)
		if err == nil {
			t.Errorf("Parse(%q): no error", src)
			continue
		}
		if !strings.Contains(err.Error(), "ln or log10") {
			t.Errorf("Parse(%q): %v, want a hint about ln or log10", src, err)
		}
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{"", "empty formula"},
		{"   ", "empty formula"},
		{"1 +", `missing value after "+" at position 3`},
		{"a ^", `missing value after "^" at position 3`},
		{"(1 + 2", "missing ) for the bracket at position 1"},
		{"sqrt((x+1)", "missing ) for the bracket at position 5"},
		{"1 + 2)", "unmatched ) at position 6"},
		{"*2", `unexpected "*" at position 1`},
		{"()", `unexpected ")" at position 2`},
		{"2 3", `missing operator before "3" at position 3 (use * to multiply)`},
		{"2*L*2pi", `missing operator before "pi" at position 6 (use * to multiply)`},
		{"(a+b)(a-b)", `missing operator before "(" at position 6 (use * to multiply)`},
		{"(2 x)", `missing operator before "x" at position 4 (use * to multiply)`},
		{"2 * sin x", "sin at position 5 needs brackets"},
		{"sqrt", "sqrt at position 1 needs brackets"},
		{"foo(x)", `unknown function "foo" at position 1`},
		{"1 # 2", `unexpected '#' at position 3`},
	}
	for _, tt := range tests {
		_, err := Parse(tt.src)
		if err == nil {
			t.Errorf("Parse(%q): no error", tt.src)
			continue
		}
		if err.Error() != tt.want {
			t.Errorf("Parse(%q): %q, want %q", tt.src, err, tt.want)
		}
	}
}

func TestParseErrorPositionsCountCharacters(t *testing.T) {
	_, err := Parse("θ + 2 φ")
	want := `missing operator before "φ" at position 7 (use * to multiply)`
	if err == nil || err.Error() != want {
		t.Errorf("got %v, want %q", err, want)
	}
}

func TestParseName(t *testing.T) {
	tests := []struct {
		src, name, root string
	}{
		{"g = 4*pi^2*L/T^2", "g", "(((4 * (pi ^ 2)) * L) / (T ^ 2))"},
		{"v=d/t", "v", "(d / t)"},
		{"  x_0 = a", "x_0", "a"},
		{"d/t", "", "(d / t)"},
	}
	for _, tt := range tests {
		e, err := Parse(tt.src)
		if err != nil {
			t.Errorf("Parse(%q): %v", tt.src, err)
			continue
		}
		if e.Name != tt.name || e.root.String() != tt.root {
			t.Errorf("Parse(%q) = %q, %s; want %q, %s", tt.src, e.Name, e.root, tt.name, tt.root)
		}
	}
}

func TestParseNameErrors(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{"g =", "nothing after = at position 3"},
		{"= x", `unexpected "=" at position 1`},
		{"a = b = c", `unexpected "=" at position 7`},
		{"2 = x", `unexpected "=" at position 3`},
	}
	for _, tt := range tests {
		_, err := Parse(tt.src)
		if err == nil || err.Error() != tt.want {
			t.Errorf("Parse(%q): %v, want %q", tt.src, err, tt.want)
		}
	}
}

func TestIdents(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{"g = 4*pi^2*L/T^2", "pi L T"},
		{"a*b + b*a - a", "a b"},
		{"sin(theta) + sqrt(x)", "theta x"},
		{"2^10", ""},
	}
	for _, tt := range tests {
		e, err := Parse(tt.src)
		if err != nil {
			t.Fatalf("Parse(%q): %v", tt.src, err)
		}
		if got := strings.Join(e.Idents(), " "); got != tt.want {
			t.Errorf("Idents(%q) = %q, want %q", tt.src, got, tt.want)
		}
	}
}

func TestLexSymbols(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{"2**3", "2 ^ 3"},
		{"a * *b", "a * * b"},
		{"2*π*r", "2 * pi * r"},
		{"πr^2", "pi r ^ 2"},
		{"a×b·c⋅d", "a * b * c * d"},
		{"−x", "- x"},
	}
	for _, tt := range tests {
		toks, err := lex(tt.src)
		if err != nil {
			t.Errorf("lex(%q): %v", tt.src, err)
			continue
		}
		if got := strings.Join(tokenTexts(toks), " "); got != tt.want {
			t.Errorf("lex(%q) = %q, want %q", tt.src, got, tt.want)
		}
	}
}

func TestParseSymbols(t *testing.T) {
	vals := map[string]float64{"r": 2}
	tests := []struct {
		src  string
		want float64
	}{
		{"2**3**2", 512},
		{"−2**2", -4},
		{"2 ** −1", 0.5},
		{"3 × 4", 12},
		{"3·r", 6},
		{"π/π", 1},
		{"r − 1", 1},
	}
	for _, tt := range tests {
		if got := evalString(t, tt.src, vals); got != tt.want {
			t.Errorf("%s = %g, want %g", tt.src, got, tt.want)
		}
	}
	_, err := Parse("2πr")
	want := `missing operator before "pi" at position 2 (use * to multiply)`
	if err == nil || err.Error() != want {
		t.Errorf("Parse(2πr): %v, want %q", err, want)
	}
}
