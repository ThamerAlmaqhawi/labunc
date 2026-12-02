package main

import (
	"bytes"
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
