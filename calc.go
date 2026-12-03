package main

import (
	"flag"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"labunc/unc"
)

func runCalc(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("calc", flag.ContinueOnError)
	rest, err := parseFlags(fs, args)
	if err != nil {
		return err
	}
	if len(rest) == 0 {
		return usageError("missing formula")
	}
	e, err := unc.Parse(rest[0])
	if err != nil {
		return err
	}
	vals, err := parseValues(rest[1:])
	if err != nil {
		return err
	}
	r, err := e.Propagate(vals)
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, resultLine(e.Name, r.Value, r.Unc, unc.Auto, unc.Plain))
	return nil
}

// parseValues reads arguments like L=1.200+-0.005.
func parseValues(args []string) (map[string]unc.Measurement, error) {
	vals := make(map[string]unc.Measurement, len(args))
	for _, a := range args {
		name, s, ok := strings.Cut(a, "=")
		name = strings.TrimSpace(name)
		if !ok || name == "" {
			return nil, usageError(fmt.Sprintf("expected NAME=VALUE, got %q", a))
		}
		if _, dup := vals[name]; dup {
			return nil, usageError(fmt.Sprintf("%s is given twice", name))
		}
		m, err := unc.ParseMeasurement(s)
		if err != nil {
			return nil, fmt.Errorf("%s: %v", name, err)
		}
		vals[name] = m
	}
	return vals, nil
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

// percent writes a fraction as a percentage with two significant digits.
func percent(x float64) string {
	return strconv.FormatFloat(100*x, 'g', 2, 64) + "%"
}
