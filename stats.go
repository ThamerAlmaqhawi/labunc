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

func runStats(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("stats", flag.ContinueOnError)
	digits := fs.String("digits", "auto", "")
	rest, err := parseFlags(fs, args)
	if err != nil {
		return err
	}
	rule, err := unc.ParseRule(*digits)
	if err != nil {
		return usageError(err.Error())
	}
	if len(rest) == 0 {
		return usageError("expected a CSV file or some numbers")
	}

	if _, err := strconv.ParseFloat(rest[0], 64); err == nil {
		xs := make([]float64, len(rest))
		for i, a := range rest {
			if xs[i], err = parseReading(a); err != nil {
				return usageError(err.Error())
			}
		}
		s, err := unc.Describe(xs)
		if err != nil {
			return err
		}
		return printStats(stdout, s, rule)
	}

	t, err := readCSV(rest[0], stdin)
	if err != nil {
		return err
	}
	cols := rest[1:]
	auto := len(cols) == 0
	if auto {
		for _, col := range t.header {
			if !strings.HasSuffix(col, "_err") && !t.isText(col) {
				cols = append(cols, col)
			}
		}
		if len(cols) == 0 {
			return fmt.Errorf("%s has no columns with numbers", t.name)
		}
	}
	for i, col := range cols {
		xs, err := t.numbers(col)
		if err != nil {
			return err
		}
		s, err := unc.Describe(xs)
		if err != nil {
			return fmt.Errorf("column %s: %v", col, err)
		}
		if i > 0 {
			fmt.Fprintln(stdout)
		}
		fmt.Fprintln(stdout, col)
		if err := printStats(stdout, s, rule); err != nil {
			return err
		}
	}
	return nil
}

func printStats(w io.Writer, s unc.Summary, rule unc.Rule) error {
	tw := tabwriter.NewWriter(w, 0, 8, 2, ' ', 0)
	fmt.Fprintf(tw, "n\t%d\n", s.N)
	fmt.Fprintf(tw, "mean\t%.6g\n", s.Mean)
	fmt.Fprintf(tw, "std deviation\t%.6g\n", s.Std)
	fmt.Fprintf(tw, "standard error\t%.6g\n", s.StdErr)
	fmt.Fprintf(tw, "mean ± SE\t%s\n", unc.Format(s.Mean, s.StdErr, rule, unc.Plain))
	fmt.Fprintf(tw, "mean ± 95%% CI\t%s\t(t = %.3f)\n",
		unc.Format(s.Mean, s.CI95(), rule, unc.Plain), unc.T95(s.N-1))
	return tw.Flush()
}

func parseReading(s string) (float64, error) {
	x, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsInf(x, 0) || math.IsNaN(x) {
		return 0, fmt.Errorf("bad number %q", s)
	}
	return x, nil
}

// isText reports whether a column holds text, judging by its first
// non-empty cell. Empty columns count as text too.
func (t *csvTable) isText(col string) bool {
	j := t.index(col)
	for _, row := range t.rows {
		if row[j] != "" {
			_, err := parseReading(row[j])
			return err != nil
		}
	}
	return true
}

// numbers returns the readings in a column, skipping empty cells.
func (t *csvTable) numbers(col string) ([]float64, error) {
	j := t.index(col)
	if j < 0 {
		return nil, fmt.Errorf("%s has no column %s", t.name, col)
	}
	var xs []float64
	for i, row := range t.rows {
		if row[j] == "" {
			continue
		}
		x, err := parseReading(row[j])
		if err != nil {
			return nil, fmt.Errorf("%s line %d: column %s: %v", t.name, t.line[i], col, err)
		}
		xs = append(xs, x)
	}
	return xs, nil
}
