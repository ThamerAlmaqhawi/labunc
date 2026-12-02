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
