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
	args := []string{"a", "-n", "5", "-2.5", "b", "-q", "-s=x", "-1e-3", "-.5", "--", "-n", "c"}
	rest, err := parseFlags(fs, args)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a", "-2.5", "b", "-1e-3", "-.5", "-n", "c"}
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
