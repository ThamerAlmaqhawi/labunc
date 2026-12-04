package main

import (
	"flag"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"text/tabwriter"

	"labunc/unc"
)

func runCalc(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("calc", flag.ContinueOnError)
	digits := fs.String("digits", "auto", "")
	format := fs.String("format", "plain", "")
	quiet := fs.Bool("q", false, "")
	samples := fs.Int("mc", 0, "")
	seed := fs.Uint64("seed", 1, "")
	rest, err := parseFlags(fs, args)
	if err != nil {
		return err
	}
	rule, err := unc.ParseRule(*digits)
	if err != nil {
		return usageError(err.Error())
	}
	style, err := unc.ParseStyle(*format)
	if err != nil {
		return usageError(err.Error())
	}
	if *samples < 0 {
		return usageError("-mc needs a positive number of samples")
	}
	if len(rest) == 0 {
		return usageError("missing formula")
	}
	e, err := unc.Parse(rest[0])
	if err != nil {
		return err
	}
	vals, names, err := parseValues(rest[1:])
	if err != nil {
		return err
	}
	used := map[string]bool{}
	for _, name := range e.Idents() {
		used[name] = true
	}
	for _, name := range names {
		if !used[name] {
			fmt.Fprintf(stderr, "labunc calc: warning: %s is not used in the formula\n", name)
		}
	}
	r, err := e.Propagate(vals)
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, resultLine(e.Name, r.Value, r.Unc, rule, style))

	if *samples > 0 {
		mc, err := e.MonteCarlo(vals, *samples, *seed)
		if err != nil {
			return err
		}
		lo, _ := unc.Split(mc.Lo, mc.Std, rule)
		hi, _ := unc.Split(mc.Hi, mc.Std, rule)
		fmt.Fprintf(stdout, "monte carlo: %s, 95%% interval %s to %s (%d samples",
			unc.Format(mc.Mean, mc.Std, rule, style), lo, hi, mc.N)
		if mc.Dropped > 0 {
			fmt.Fprintf(stdout, ", %d undefined", mc.Dropped)
		}
		fmt.Fprintln(stdout, ")")
	}

	if r.Unc > 0 && !*quiet {
		fmt.Fprintln(stdout)
		printBudget(stdout, e.Name, r)
	}
	return nil
}

func printBudget(w io.Writer, name string, r unc.Result) {
	if name == "" {
		name = "f"
	}
	tw := tabwriter.NewWriter(w, 0, 8, 2, ' ', 0)
	fmt.Fprintf(tw, "variable\tvalue\tuncertainty\trelative\td%s/dx\tcontribution\tshare\n", name)
	uncertain := 0
	for _, t := range r.Terms {
		rel := "-"
		if t.Value != 0 {
			rel = percent(t.Unc / math.Abs(t.Value))
		}
		fmt.Fprintf(tw, "%s\t%g\t%g\t%s\t%.4g\t%.2g\t%.1f%%\n",
			t.Name, t.Value, t.Unc, rel, t.Deriv, t.Contrib, 100*t.Share)
		if t.Contrib > 0 {
			uncertain++
		}
	}
	tw.Flush()

	top := r.Terms[0]
	if uncertain > 1 && top.Share >= 0.5 {
		fmt.Fprintf(w, "\n%s accounts for %.0f%% of the variance; improving it helps the most.\n",
			top.Name, 100*top.Share)
	}
}

// parseValues reads arguments like L=1.200+-0.005. It also returns the
// names in the order they were given.
func parseValues(args []string) (map[string]unc.Measurement, []string, error) {
	vals := make(map[string]unc.Measurement, len(args))
	var names []string
	for _, a := range args {
		name, s, ok := strings.Cut(a, "=")
		name = strings.TrimSpace(name)
		if !ok || name == "" {
			return nil, nil, usageError(fmt.Sprintf("expected NAME=VALUE, got %q", a))
		}
		if _, dup := vals[name]; dup {
			return nil, nil, usageError(fmt.Sprintf("%s is given twice", name))
		}
		m, err := unc.ParseMeasurement(s)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %v", name, err)
		}
		vals[name] = m
		names = append(names, name)
	}
	return vals, names, nil
}

func resultLine(name string, v, u float64, rule unc.Rule, style unc.Style) string {
	s := unc.Format(v, u, rule, style)
	if name != "" {
		s = name + " = " + s
	}
	if u > 0 && v != 0 {
		s += "   (" + percent(u/math.Abs(v)) + ")"
	}
	return s
}

// percent writes a fraction as a percentage with two significant digits,
// or as a whole number from 10% up.
func percent(x float64) string {
	p := 100 * x
	if p == 0 {
		return "0%"
	}
	s := strconv.FormatFloat(p, 'e', 1, 64)
	exp, _ := strconv.Atoi(s[strings.IndexByte(s, 'e')+1:])
	if exp >= 1 {
		return strconv.FormatFloat(p, 'f', 0, 64) + "%"
	}
	return strconv.FormatFloat(p, 'f', 1-exp, 64) + "%"
}
