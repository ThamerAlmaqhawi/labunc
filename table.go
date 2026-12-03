package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"labunc/unc"
)

// listFlag is a flag that can be given more than once.
type listFlag []string

func (l *listFlag) String() string     { return strings.Join(*l, " ") }
func (l *listFlag) Set(s string) error { *l = append(*l, s); return nil }

// colUnc is an uncertainty given with -u, either in the units of the
// column or as a percentage of each value.
type colUnc struct {
	u       float64
	percent bool
}

func runTable(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("table", flag.ContinueOnError)
	formula := fs.String("f", "", "")
	digits := fs.String("digits", "auto", "")
	raw := fs.Bool("raw", false, "")
	var uFlags, cFlags listFlag
	fs.Var(&uFlags, "u", "")
	fs.Var(&cFlags, "c", "")
	rest, err := parseFlags(fs, args)
	if err != nil {
		return err
	}
	rule, err := unc.ParseRule(*digits)
	if err != nil {
		return usageError(err.Error())
	}
	if *formula == "" {
		return usageError("missing -f FORMULA")
	}
	if len(rest) != 1 {
		return usageError("expected one CSV file, or - to read stdin")
	}
	e, err := unc.Parse(*formula)
	if err != nil {
		return err
	}
	consts, _, err := parseValues(cFlags)
	if err != nil {
		return err
	}
	uncs, err := parseColUncs(uFlags)
	if err != nil {
		return err
	}
	t, err := readCSV(rest[0], stdin)
	if err != nil {
		return err
	}
	name := e.Name
	if name == "" {
		name = "result"
	}
	for _, col := range []string{name, name + "_err"} {
		if t.index(col) >= 0 {
			return fmt.Errorf("%s already has a column %s, give the formula another name", t.name, col)
		}
	}
	results, err := evalTable(e, t, consts, uncs)
	if err != nil {
		return err
	}
	return writeCSV(stdout, t, name, results, rule, *raw)
}

// writeCSV writes the table with the result in two more columns, NAME
// and NAME_err, rounded with rule unless raw is set.
func writeCSV(w io.Writer, t *csvTable, name string, results []unc.Result, rule unc.Rule, raw bool) error {
	cw := csv.NewWriter(w)
	cw.Write(append(slices.Clone(t.header), name, name+"_err"))
	for i, r := range results {
		v, u := unc.Split(r.Value, r.Unc, rule)
		if raw {
			v = strconv.FormatFloat(r.Value, 'g', -1, 64)
			u = strconv.FormatFloat(r.Unc, 'g', -1, 64)
		}
		cw.Write(append(slices.Clone(t.rows[i]), v, u))
	}
	cw.Flush()
	return cw.Error()
}

// parseColUncs reads -u values like L=0.002 and L=1%.
func parseColUncs(args []string) (map[string]colUnc, error) {
	uncs := make(map[string]colUnc, len(args))
	for _, a := range args {
		name, s, ok := strings.Cut(a, "=")
		name = strings.TrimSpace(name)
		if !ok || name == "" {
			return nil, usageError(fmt.Sprintf("-u expects NAME=UNC, got %q", a))
		}
		if _, dup := uncs[name]; dup {
			return nil, usageError(fmt.Sprintf("-u %s is given twice", name))
		}
		num, percent := strings.CutSuffix(strings.TrimSpace(s), "%")
		u, err := strconv.ParseFloat(num, 64)
		if err != nil || !(u >= 0) || math.IsInf(u, 0) {
			return nil, usageError(fmt.Sprintf("-u %s: bad uncertainty %q", name, s))
		}
		uncs[name] = colUnc{u, percent}
	}
	return uncs, nil
}

// evalTable evaluates the formula for every row of the table.
func evalTable(e *unc.Expr, t *csvTable, consts map[string]unc.Measurement, uncs map[string]colUnc) ([]unc.Result, error) {
	for name := range uncs {
		if t.index(name) < 0 {
			return nil, usageError(fmt.Sprintf("-u %s: %s has no column %s", name, t.name, name))
		}
	}
	var cols, missing []string
	for _, name := range e.Idents() {
		_, isConst := consts[name]
		switch {
		case t.index(name) >= 0 && isConst:
			return nil, fmt.Errorf("%s is both a column and a -c value", name)
		case t.index(name) >= 0:
			cols = append(cols, name)
		case !isConst && !unc.IsConstant(name):
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("no column or -c value for %s", strings.Join(missing, ", "))
	}

	results := make([]unc.Result, len(t.rows))
	for i := range t.rows {
		vals := make(map[string]unc.Measurement, len(cols)+len(consts))
		maps.Copy(vals, consts)
		for _, name := range cols {
			m, err := t.measurement(i, name, uncs)
			if err != nil {
				return nil, fmt.Errorf("%s line %d: %v", t.name, t.line[i], err)
			}
			vals[name] = m
		}
		r, err := e.Propagate(vals)
		if err != nil {
			return nil, fmt.Errorf("%s line %d: %v", t.name, t.line[i], err)
		}
		results[i] = r
	}
	return results, nil
}

// measurement reads column name in row i. The uncertainty comes from the
// cell itself, then from a NAME_err column, then from -u.
func (t *csvTable) measurement(i int, name string, uncs map[string]colUnc) (unc.Measurement, error) {
	m, err := unc.ParseMeasurement(t.rows[i][t.index(name)])
	if err != nil {
		return m, fmt.Errorf("%s: %v", name, err)
	}
	if m.Unc > 0 {
		return m, nil
	}
	if j := t.index(name + "_err"); j >= 0 && t.rows[i][j] != "" {
		s := t.rows[i][j]
		u, err := strconv.ParseFloat(s, 64)
		if err != nil || !(u >= 0) || math.IsInf(u, 0) {
			return m, fmt.Errorf("%s_err: bad uncertainty %q", name, s)
		}
		m.Unc = u
		return m, nil
	}
	if c, ok := uncs[name]; ok {
		m.Unc = c.u
		if c.percent {
			m.Unc = math.Abs(m.Value) * c.u / 100
		}
	}
	return m, nil
}
