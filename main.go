package main

import (
	"bufio"
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
)

const usage = `usage:
  labunc calc [flags] FORMULA NAME=VALUE...
  labunc table [flags] -f FORMULA FILE.csv
  labunc stats FILE.csv [COLUMN...]
  labunc stats VALUE...

Values are written as 1.200+-0.005, 1.200±0.005, 1.200+/-0.005,
1.200+-0.4% or 1.200(5). Flags can come before or after the other
arguments. Use - as FILE.csv to read stdin.

calc flags:
  -digits RULE   significant digits of the uncertainty: auto, 1, 2 or pdg
  -format STYLE  plain, latex or paren
  -q             print only the result, without the budget
  -mc N          also run a Monte Carlo check with N samples
  -seed N        random seed for -mc (default 1)

table flags:
  -f FORMULA     formula to evaluate for every row
  -u NAME=UNC    uncertainty of a column, like -u L=0.002 or -u L=1%
  -c NAME=VALUE  value used for all rows, like -c m=0.250+-0.001
  -digits RULE   as for calc
  -format FMT    csv, md or latex (default csv)
  -raw           write the result with full precision (csv only)
  -summary       print the mean of the result over all rows to stderr

In csv the result is added as two columns, NAME and NAME_err. The
uncertainty of an input column comes from the cell itself, then from a
column named NAME_err, then from -u.

stats flags:
  -digits RULE   as for calc

Without column names, stats uses every column of numbers except the
NAME_err columns.
`

type command func(args []string, stdin io.Reader, stdout, stderr io.Writer) error

var commands = map[string]command{
	"calc":  runCalc,
	"table": runTable,
	"stats": runStats,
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

// isFlag reports whether s looks like -q, --digits or -digits=2. Formulas
// like "-x^2 + 1" are not flags.
func isFlag(s string) bool {
	if len(s) < 2 || s[0] != '-' {
		return false
	}
	if _, err := strconv.ParseFloat(s, 64); err == nil {
		return false
	}
	name, _, _ := strings.Cut(strings.TrimLeft(s, "-"), "=")
	for i, r := range name {
		letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
		if !letter && (i == 0 || !(r >= '0' && r <= '9' || r == '_' || r == '-')) {
			return false
		}
	}
	return name != ""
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

// csvTable is a CSV file with a header row. line has the line number of
// every row in the file, for error messages.
type csvTable struct {
	name   string
	header []string
	rows   [][]string
	line   []int
}

func (t *csvTable) index(col string) int {
	return slices.Index(t.header, col)
}

// readCSV reads a CSV file, or stdin when name is "-". Lines starting
// with # and blank rows are skipped.
func readCSV(name string, stdin io.Reader) (*csvTable, error) {
	r := stdin
	if name == "-" {
		name = "stdin"
	} else {
		f, err := os.Open(name)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		r = f
	}
	// files saved by Excel start with a byte order mark
	br := bufio.NewReader(r)
	if b, _ := br.Peek(3); string(b) == "\ufeff" {
		br.Discard(3)
	}
	cr := csv.NewReader(br)
	cr.Comment = '#'
	cr.FieldsPerRecord = -1

	t := &csvTable{name: name}
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		var pe *csv.ParseError
		if errors.As(err, &pe) {
			return nil, fmt.Errorf("%s line %d: %v", name, pe.Line, pe.Err)
		}
		if err != nil {
			return nil, err
		}
		line, _ := cr.FieldPos(0)
		for i := range rec {
			rec[i] = strings.TrimSpace(rec[i])
		}
		if strings.Join(rec, "") == "" {
			continue
		}
		if t.header == nil {
			if err := checkHeader(rec); err != nil {
				return nil, fmt.Errorf("%s line %d: %v", name, line, err)
			}
			t.header = rec
			continue
		}
		if len(rec) != len(t.header) {
			return nil, fmt.Errorf("%s line %d: expected %d fields like the header, got %d",
				name, line, len(t.header), len(rec))
		}
		t.rows = append(t.rows, rec)
		t.line = append(t.line, line)
	}
	if t.header == nil {
		return nil, fmt.Errorf("%s: no header row", name)
	}
	return t, nil
}

func checkHeader(cols []string) error {
	for i, c := range cols {
		if c == "" {
			return fmt.Errorf("column %d has no name", i+1)
		}
		if slices.Index(cols, c) < i {
			return fmt.Errorf("column %s appears twice", c)
		}
	}
	return nil
}
