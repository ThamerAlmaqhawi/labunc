package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

const usage = `usage:
  labunc calc [flags] FORMULA NAME=VALUE...
  labunc table [flags] -f FORMULA FILE.csv
  labunc stats FILE.csv [COLUMN...]
  labunc stats VALUE...

Values are written as 1.200+-0.005, 1.200±0.005, 1.200+-0.4% or 1.200(5).
`

type command func(args []string, stdin io.Reader, stdout, stderr io.Writer) error

var commands = map[string]command{}

// usageError is a mistake in the command line. It exits with status 2.
type usageError string

func (e usageError) Error() string { return string(e) }

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	name := args[0]
	switch name {
	case "help", "-h", "-help", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	}
	cmd, ok := commands[name]
	if !ok {
		fmt.Fprintf(stderr, "labunc: unknown command %q, see labunc help\n", name)
		return 2
	}
	err := cmd(args[1:], stdin, stdout, stderr)
	if err == nil {
		return 0
	}
	fmt.Fprintf(stderr, "labunc %s: %v\n", name, err)
	var ue usageError
	if errors.As(err, &ue) {
		return 2
	}
	return 1
}
