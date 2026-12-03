package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const usage = `usage:
  labunc calc [flags] FORMULA NAME=VALUE...
  labunc table [flags] -f FORMULA FILE.csv
  labunc stats FILE.csv [COLUMN...]
  labunc stats VALUE...

Values are written as 1.200+-0.005, 1.200±0.005, 1.200+-0.4% or 1.200(5).
Flags can come before or after the other arguments.

calc flags:
  -digits RULE   significant digits of the uncertainty: auto, 1, 2 or pdg
  -format STYLE  plain, latex or paren
  -q             print only the result, without the budget
  -mc N          also run a Monte Carlo check with N samples
  -seed N        random seed for -mc (default 1)
`

type command func(args []string, stdin io.Reader, stdout, stderr io.Writer) error

var commands = map[string]command{
	"calc": runCalc,
}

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
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(stdout, usage)
		return 0
	}
	fmt.Fprintf(stderr, "labunc %s: %v\n", name, err)
	var ue usageError
	if errors.As(err, &ue) {
		return 2
	}
	return 1
}

// parseFlags parses the flags wherever they are in args and returns the
// other arguments in order. Negative numbers like -2.5 are not flags, and
// everything after -- is kept as it is.
func parseFlags(fs *flag.FlagSet, args []string) ([]string, error) {
	var flags, rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			rest = append(rest, args[i+1:]...)
			break
		}
		if !isFlag(a) {
			rest = append(rest, a)
			continue
		}
		flags = append(flags, a)
		if needsValue(fs, a) && i+1 < len(args) {
			i++
			flags = append(flags, args[i])
		}
	}
	fs.SetOutput(io.Discard)
	if err := fs.Parse(flags); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil, err
		}
		return nil, usageError(err.Error())
	}
	return rest, nil
}

func isFlag(s string) bool {
	if len(s) < 2 || s[0] != '-' {
		return false
	}
	_, err := strconv.ParseFloat(s, 64)
	return err != nil
}

// needsValue reports whether the flag takes the next argument as its
// value, as in -digits 2. Bool flags and -digits=2 do not.
func needsValue(fs *flag.FlagSet, s string) bool {
	name := strings.TrimLeft(s, "-")
	if strings.Contains(name, "=") {
		return false
	}
	f := fs.Lookup(name)
	if f == nil {
		return false
	}
	b, ok := f.Value.(interface{ IsBoolFlag() bool })
	return !ok || !b.IsBoolFlag()
}
