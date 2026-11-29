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
	for _, src := range []string{"", "   ", "1 +", "(1 + 2", "1 + 2)", "*2", "()", "2 3", "a ^"} {
		if _, err := Parse(src); err == nil {
			t.Errorf("Parse(%q): no error", src)
		}
	}
}
