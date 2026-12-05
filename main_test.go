package main

import (
	"bytes"
	"errors"
	"flag"
	"reflect"
	"strings"
	"testing"
)

func runArgs(stdin string, args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := run(args, strings.NewReader(stdin), &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestRunUsage(t *testing.T) {
	code, out, _ := runArgs("", "help")
	if code != 0 || !strings.Contains(out, "usage:") {
		t.Errorf("help: code %d, output %q", code, out)
	}
	code, _, errOut := runArgs("")
	if code != 2 || !strings.Contains(errOut, "usage:") {
		t.Errorf("no arguments: code %d, stderr %q", code, errOut)
	}
	code, _, errOut = runArgs("", "plot")
	if code != 2 || !strings.Contains(errOut, `unknown command "plot"`) {
		t.Errorf("unknown command: code %d, stderr %q", code, errOut)
	}
}

func TestParseFlags(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	n := fs.Int("n", 0, "")
	q := fs.Bool("q", false, "")
	s := fs.String("s", "", "")
	args := []string{"a", "-n", "5", "-2.5", "b", "-q", "-s=x", "-1e-3", "-.5", "-x^2 + 1", "--", "-n", "c"}
	rest, err := parseFlags(fs, args)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a", "-2.5", "b", "-1e-3", "-.5", "-x^2 + 1", "-n", "c"}
	if !reflect.DeepEqual(rest, want) {
		t.Errorf("rest = %q, want %q", rest, want)
	}
	if *n != 5 || !*q || *s != "x" {
		t.Errorf("n = %d, q = %v, s = %q", *n, *q, *s)
	}
}

func TestParseFlagsErrors(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"x", "-nope"}, "flag provided but not defined: -nope"},
		{[]string{"x", "-n"}, "flag needs an argument: -n"},
		{[]string{"-n", "two"}, `invalid value "two" for flag -n`},
	}
	for _, tt := range tests {
		fs := flag.NewFlagSet("test", flag.ContinueOnError)
		fs.Int("n", 0, "")
		_, err := parseFlags(fs, tt.args)
		var ue usageError
		if !errors.As(err, &ue) || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("parseFlags(%q) error = %v, want usage error with %q", tt.args, err, tt.want)
		}
	}

	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	if _, err := parseFlags(fs, []string{"a", "-h"}); !errors.Is(err, flag.ErrHelp) {
		t.Errorf("-h gave %v, want flag.ErrHelp", err)
	}
}

func TestReadCSV(t *testing.T) {
	in := "\ufeff# lab 3\nL, T\n\n0.4,1.28\n,\n# second set\n0.6,\"1.54\"\n"
	tb, err := readCSV("-", strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"L", "T"}; !reflect.DeepEqual(tb.header, want) {
		t.Errorf("header = %q, want %q", tb.header, want)
	}
	if want := [][]string{{"0.4", "1.28"}, {"0.6", "1.54"}}; !reflect.DeepEqual(tb.rows, want) {
		t.Errorf("rows = %q, want %q", tb.rows, want)
	}
	if want := []int{4, 7}; !reflect.DeepEqual(tb.line, want) {
		t.Errorf("lines = %v, want %v", tb.line, want)
	}
}

func TestReadCSVErrors(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"", "stdin: no header row"},
		{"# only a comment\n", "stdin: no header row"},
		{"a,b\n1,2\n3\n", "stdin line 3: expected 2 fields like the header, got 1"},
		{"a,a\n1,2\n", "stdin line 1: column a appears twice"},
		{"a,,c\n", "stdin line 1: column 2 has no name"},
		{"a,b\n1,2\"x\n", "stdin line 2: bare \""},
	}
	for _, tt := range tests {
		_, err := readCSV("-", strings.NewReader(tt.in))
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("readCSV(%q) error = %v, want %q", tt.in, err, tt.want)
		}
	}
	if _, err := readCSV("no-such-file.csv", nil); err == nil {
		t.Error("missing file gave no error")
	}
}

const pendulum = "g = 4*pi^2*L/T^2"

func TestCalc(t *testing.T) {
	code, out, errOut := runArgs("", "calc", pendulum, "L=1.200+-0.005", "T=2.20+-0.02")
	want := `g = 9.79 ± 0.18   (1.9%)

variable  value  uncertainty  relative  dg/dx   contribution  share
T         2.2    0.02         0.91%     -8.898  0.18          95.0%
L         1.2    0.005        0.42%     8.157   0.041         5.0%

T accounts for 95% of the variance; improving it helps the most.
`
	if code != 0 || out != want || errOut != "" {
		t.Errorf("code %d, stderr %q, output:\n%s\nwant:\n%s", code, errOut, out, want)
	}
}

func TestCalcFlags(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"-q"}, "g = 9.79 ± 0.18   (1.9%)\n"},
		{[]string{"-q", "-digits", "1"}, "g = 9.8 ± 0.2   (1.9%)\n"},
		{[]string{"-q", "-digits=pdg", "-format", "paren"}, "g = 9.79(18)   (1.9%)\n"},
		{[]string{"-format", "latex", "-q"}, "g = 9.79 \\pm 0.18   (1.9%)\n"},
	}
	for _, tt := range tests {
		// flags go after the other arguments on purpose
		args := append([]string{"calc", pendulum, "L=1.200±0.005", "T=2.20(2)"}, tt.args...)
		code, out, errOut := runArgs("", args...)
		if code != 0 || out != tt.want {
			t.Errorf("%q: code %d, output %q, stderr %q, want %q", tt.args, code, out, errOut, tt.want)
		}
	}
}

func TestPercent(t *testing.T) {
	tests := []struct {
		x    float64
		want string
	}{
		{0, "0%"},
		{0.000042, "0.0042%"},
		{0.0091, "0.91%"},
		{0.05, "5.0%"},
		{0.083, "8.3%"},
		{0.0996, "10%"},
		{0.1, "10%"},
		{0.5, "50%"},
		{0.954, "95%"},
		{1.234, "123%"},
	}
	for _, tt := range tests {
		if got := percent(tt.x); got != tt.want {
			t.Errorf("percent(%g) = %q, want %q", tt.x, got, tt.want)
		}
	}
}

func TestCalcExact(t *testing.T) {
	code, out, _ := runArgs("", "calc", "x = 2*a - b", "a=1.5", "b=-0.25")
	if code != 0 || out != "x = 3.25\n" {
		t.Errorf("code %d, output %q", code, out)
	}
}

func TestCalcMonteCarlo(t *testing.T) {
	code, out, errOut := runArgs("", "calc", "-q", "-mc", "20000", "-seed", "3", "x*y", "x=2+-0.1", "y=3+-0.2")
	if code != 0 {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	lines := strings.Split(out, "\n")
	if lines[0] != "6.0 ± 0.5   (8.3%)" {
		t.Errorf("result line %q", lines[0])
	}
	if !strings.HasPrefix(lines[1], "monte carlo: 6.0 ± 0.5, 95% interval") ||
		!strings.HasSuffix(lines[1], "(20000 samples)") {
		t.Errorf("monte carlo line %q", lines[1])
	}

	_, out, _ = runArgs("", "calc", "-q", "-mc", "5000", "sqrt(x)", "x=1+-1")
	if !strings.Contains(out, " undefined)") {
		t.Errorf("sqrt of negative samples should be reported, got %q", out)
	}
}

func TestCalcUnusedValue(t *testing.T) {
	code, out, errOut := runArgs("", "calc", "2*x", "x=3", "y=2", "z=1")
	if code != 0 || out != "6\n" {
		t.Errorf("code %d, output %q", code, out)
	}
	want := "labunc calc: warning: y is not used in the formula\n" +
		"labunc calc: warning: z is not used in the formula\n"
	if errOut != want {
		t.Errorf("stderr %q, want %q", errOut, want)
	}
}

func TestCalcErrors(t *testing.T) {
	tests := []struct {
		args []string
		code int
		want string
	}{
		{[]string{"calc"}, 2, "labunc calc: missing formula"},
		{[]string{"calc", pendulum}, 1, "no value for L, T"},
		{[]string{"calc", pendulum, "L=1", "T"}, 2, `expected NAME=VALUE, got "T"`},
		{[]string{"calc", pendulum, "L=1", "L=2"}, 2, "L is given twice"},
		{[]string{"calc", pendulum, "L=x", "T=1"}, 1, `L: bad value "x"`},
		{[]string{"calc", "2 pi"}, 1, `missing operator before "pi" at position 3`},
		{[]string{"calc", "1/x", "x=0"}, 1, "not a finite number"},
		{[]string{"calc", "-digits", "3", "x", "x=1"}, 2, `unknown rounding "3"`},
		{[]string{"calc", "-format", "html", "x", "x=1"}, 2, "html"},
		{[]string{"calc", "-mc", "-5", "x", "x=1"}, 2, "-mc needs a positive number"},
		{[]string{"calc", "-z", "x", "x=1"}, 2, "flag provided but not defined: -z"},
	}
	for _, tt := range tests {
		code, _, errOut := runArgs("", tt.args...)
		if code != tt.code || !strings.Contains(errOut, tt.want) {
			t.Errorf("%q: code %d, stderr %q, want code %d and %q", tt.args, code, errOut, tt.code, tt.want)
		}
	}
}

func TestTableCSV(t *testing.T) {
	code, out, errOut := runArgs("", "table", "-u", "L=0.002", "-f", pendulum, "examples/pendulum.csv")
	want := `L,T,T_err,g,g_err
0.400,1.28,0.02,9.6,0.3
0.600,1.54,0.02,10.0,0.3
0.800,1.81,0.02,9.6,0.2
1.000,2.00,0.02,9.87,0.20
1.200,2.21,0.03,9.7,0.3
`
	if code != 0 || out != want || errOut != "" {
		t.Errorf("code %d, stderr %q, output:\n%s\nwant:\n%s", code, errOut, out, want)
	}
}

func TestTableStdin(t *testing.T) {
	in := "a,b\n1,2+-0.1\n3,4+-0.1\n"
	code, out, errOut := runArgs(in, "table", "-", "-f", "a*b", "-u", "a=1%", "-raw")
	want := `a,b,result,result_err
1,2+-0.1,2,0.10198039027185571
3,4+-0.1,12,0.32310988842807026
`
	if code != 0 || out != want || errOut != "" {
		t.Errorf("code %d, stderr %q, output:\n%s\nwant:\n%s", code, errOut, out, want)
	}

	in = "x\n1\n2\n"
	code, out, _ = runArgs(in, "table", "-f", "y = k*x", "-c", "k=2.0+-0.1", "-u", "x=0.1", "-")
	want = "x,y,y_err\n1,2.0,0.2\n2,4.0,0.3\n"
	if code != 0 || out != want {
		t.Errorf("-c: code %d, output %q, want %q", code, out, want)
	}
}

func TestTableMarkdown(t *testing.T) {
	in := "L,note\n0.40+-0.01,a|b\n1.00+-0.01,\n"
	code, out, _ := runArgs(in, "table", "-f", "L2 = 2*L", "-format", "md", "-")
	want := `| L          | note | L2          |
| ---------- | ---- | ----------- |
| 0.40+-0.01 | a\|b | 0.80 ± 0.02 |
| 1.00+-0.01 |      | 2.00 ± 0.02 |
`
	if code != 0 || out != want {
		t.Errorf("code %d, output:\n%s\nwant:\n%s", code, out, want)
	}
}

func TestTableLatex(t *testing.T) {
	in := "L,T\n1.200+-0.005,2.20+-0.02\n"
	code, out, _ := runArgs(in, "table", "-f", pendulum, "-format", "latex", "-")
	want := `\begin{tabular}{ccc}
\hline
L & T & g \\
\hline
1.200+-0.005 & 2.20+-0.02 & $9.79 \pm 0.18$ \\
\hline
\end{tabular}
`
	if code != 0 || out != want {
		t.Errorf("code %d, output:\n%s\nwant:\n%s", code, out, want)
	}

	in = "x,50% & more\n1+-0.1,a_b\n"
	_, out, _ = runArgs(in, "table", "-f", "x", "-format", "latex", "-")
	if !strings.Contains(out, `x & 50\% \& more & result \\`) || !strings.Contains(out, `a\_b`) {
		t.Errorf("latex escaping, got:\n%s", out)
	}
}

func TestTableSummary(t *testing.T) {
	code, _, errOut := runArgs("", "table", "-summary", "-u", "L=0.002", "-f", pendulum, "examples/pendulum.csv")
	want := `g over 5 rows
mean ± standard error  9.77 ± 0.07
mean ± 95% CI          9.77 ± 0.19  (t = 2.776)
weighted mean          9.78 ± 0.11  (reduced chi2 = 0.39)
`
	if code != 0 || errOut != want {
		t.Errorf("code %d, stderr:\n%s\nwant:\n%s", code, errOut, want)
	}
}

func TestTableNoUncertainty(t *testing.T) {
	code, _, errOut := runArgs("", "table", "-f", pendulum, "examples/pendulum.csv")
	want := "labunc table: warning: column L has no uncertainty, add L_err or -u L=UNC\n"
	if code != 0 || errOut != want {
		t.Errorf("code %d, stderr %q, want %q", code, errOut, want)
	}

	in := "a,a_err\n1,0.1\n2,\n3,\n"
	_, _, errOut = runArgs(in, "table", "-f", "a", "-")
	want = "labunc table: warning: column a has no uncertainty on lines 3, 4\n"
	if errOut != want {
		t.Errorf("stderr %q, want %q", errOut, want)
	}
}

func TestTableErrors(t *testing.T) {
	csv := "a,b\n1,2+-0.1\n3,x\n"
	tests := []struct {
		args []string
		code int
		want string
	}{
		{[]string{"table", "-"}, 2, "missing -f FORMULA"},
		{[]string{"table", "-f", "a"}, 2, "expected one CSV file"},
		{[]string{"table", "-f", "a", "-", "more.csv"}, 2, "expected one CSV file"},
		{[]string{"table", "-f", "a", "-format", "html", "-"}, 2, `unknown format "html"`},
		{[]string{"table", "-f", "a", "-format", "md", "-raw", "-"}, 2, "-raw only works with -format csv"},
		{[]string{"table", "-f", "a", "-u", "a", "-"}, 2, `-u expects NAME=UNC, got "a"`},
		{[]string{"table", "-f", "a", "-u", "a=-1", "-"}, 2, `bad uncertainty "-1"`},
		{[]string{"table", "-f", "a", "-u", "c=1", "-"}, 2, "stdin has no column c"},
		{[]string{"table", "-f", "a*q*r", "-"}, 1, "no column or -c value for q, r"},
		{[]string{"table", "-f", "a", "-c", "a=1", "-"}, 1, "a is both a column and a -c value"},
		{[]string{"table", "-f", "a*b", "-"}, 1, `stdin line 3: b: bad value "x"`},
		{[]string{"table", "-f", "b = a", "-"}, 1, "stdin already has a column b"},
		{[]string{"table", "-f", "a/(a-1)", "-"}, 1, "stdin line 2:"},
		{[]string{"table", "-f", "a", "no-such-file.csv"}, 1, "no-such-file.csv"},
	}
	for _, tt := range tests {
		code, _, errOut := runArgs(csv, tt.args...)
		if code != tt.code || !strings.Contains(errOut, tt.want) {
			t.Errorf("%q: code %d, stderr %q, want code %d and %q", tt.args, code, errOut, tt.code, tt.want)
		}
	}
}

func TestStatsNumbers(t *testing.T) {
	code, out, _ := runArgs("", "stats", "2.21", "2.19", "2.20")
	want := `n               3
mean            2.2
std deviation   0.01
standard error  0.0057735
mean ± SE       2.200 ± 0.006
mean ± 95% CI   2.20 ± 0.02  (t = 4.303)
`
	if code != 0 || out != want {
		t.Errorf("code %d, output:\n%s\nwant:\n%s", code, out, want)
	}

	code, out, _ = runArgs("", "stats", "-1.5", "-2.5", "-digits", "1")
	if code != 0 || !strings.Contains(out, "mean ± SE       -2.0 ± 0.5\n") {
		t.Errorf("negative readings: code %d, output:\n%s", code, out)
	}
}

func TestStatsCSV(t *testing.T) {
	code, out, _ := runArgs("", "stats", "examples/pendulum.csv")
	if code != 0 || !strings.HasPrefix(out, "L\nn               5\n") ||
		!strings.Contains(out, "\n\nT\nn               5\nmean            1.768\n") ||
		strings.Contains(out, "T_err") {
		t.Errorf("code %d, output:\n%s", code, out)
	}

	in := "name,x,x_err,y\nA,1,0.1,\nB,2,0.1,5\nC,4,0.1,7\n"
	_, out, _ = runArgs(in, "stats", "-")
	if !strings.HasPrefix(out, "x\nn               3\n") || !strings.Contains(out, "\n\ny\nn               2\n") {
		t.Errorf("auto columns, output:\n%s", out)
	}
	_, out, _ = runArgs(in, "stats", "-", "x_err")
	if !strings.HasPrefix(out, "x_err\nn               3\n") || strings.Contains(out, "\ny\n") {
		t.Errorf("named column, output:\n%s", out)
	}
}

func TestStatsErrors(t *testing.T) {
	in := "name,x\nA,1\nB,oops\n"
	tests := []struct {
		args []string
		code int
		want string
	}{
		{[]string{"stats"}, 2, "expected a CSV file or some numbers"},
		{[]string{"stats", "1", "x"}, 2, `bad number "x"`},
		{[]string{"stats", "5"}, 1, "need at least 2 readings, got 1"},
		{[]string{"stats", "-", "z"}, 1, "stdin has no column z"},
		{[]string{"stats", "-", "x"}, 1, "stdin line 3: column x: bad number"},
		{[]string{"stats", "-", "name"}, 1, "bad number"},
		{[]string{"stats", "-digits", "7", "1", "2"}, 2, `unknown rounding "7"`},
	}
	for _, tt := range tests {
		code, _, errOut := runArgs(in, tt.args...)
		if code != tt.code || !strings.Contains(errOut, tt.want) {
			t.Errorf("%q: code %d, stderr %q, want code %d and %q", tt.args, code, errOut, tt.code, tt.want)
		}
	}

	_, _, errOut := runArgs("name\nA\nB\n", "stats", "-")
	if !strings.Contains(errOut, "stdin has no columns with numbers") {
		t.Errorf("text only: stderr %q", errOut)
	}
}
