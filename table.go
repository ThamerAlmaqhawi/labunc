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
	"text/tabwriter"
	"unicode/utf8"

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
	format := fs.String("format", "csv", "")
	raw := fs.Bool("raw", false, "")
	summary := fs.Bool("summary", false, "")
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
	switch *format {
	case "csv", "md", "latex":
	default:
		return usageError(fmt.Sprintf("unknown format %q (use csv, md or latex)", *format))
	}
	if *raw && *format != "csv" {
		return usageError("-raw only works with -format csv")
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
	warnNoUnc(stderr, t, results)
	switch *format {
	case "md":
		err = writeMarkdown(stdout, t, name, results, rule)
	case "latex":
		err = writeLatex(stdout, t, name, results, rule)
	default:
		err = writeCSV(stdout, t, name, results, rule, *raw)
	}
	if err != nil || !*summary {
		return err
	}
	return printSummary(stderr, name, results, rule)
}

// printSummary prints the mean of the results over all rows, with its
// standard error and 95% interval, and the weighted mean.
func printSummary(w io.Writer, name string, results []unc.Result, rule unc.Rule) error {
	xs := make([]float64, len(results))
	ms := make([]unc.Measurement, len(results))
	for i, r := range results {
		xs[i] = r.Value
		ms[i] = unc.Measurement{Value: r.Value, Unc: r.Unc}
	}
	s, err := unc.Describe(xs)
	if err != nil {
		return fmt.Errorf("summary: %v", err)
	}
	tw := tabwriter.NewWriter(w, 0, 8, 2, ' ', 0)
	fmt.Fprintf(tw, "%s over %d rows\n", name, s.N)
	fmt.Fprintf(tw, "mean ± standard error\t%s\n", unc.Format(s.Mean, s.StdErr, rule, unc.Plain))
	fmt.Fprintf(tw, "mean ± 95%% CI\t%s\t(t = %.3f)\n",
		unc.Format(s.Mean, s.CI95(), rule, unc.Plain), unc.T95(s.N-1))
	wm, err := unc.WeightedMean(ms)
	if err != nil {
		fmt.Fprintf(tw, "weighted mean\t-\t(%v)\n", err)
	} else {
		fmt.Fprintf(tw, "weighted mean\t%s\t(reduced chi2 = %.2f)\n",
			unc.Format(wm.Mean, wm.Unc, rule, unc.Plain), wm.Chi2)
	}
	return tw.Flush()
}

// warnNoUnc warns about input columns that have no uncertainty, in all
// rows or only in some.
func warnNoUnc(w io.Writer, t *csvTable, results []unc.Result) {
	lines := map[string][]string{}
	var names []string
	for i, r := range results {
		for _, term := range r.Terms {
			if term.Unc > 0 || t.index(term.Name) < 0 {
				continue
			}
			if lines[term.Name] == nil {
				names = append(names, term.Name)
			}
			lines[term.Name] = append(lines[term.Name], strconv.Itoa(t.line[i]))
		}
	}
	slices.Sort(names)
	for _, name := range names {
		l := lines[name]
		switch {
		case len(l) == len(results):
			fmt.Fprintf(w, "labunc table: warning: column %s has no uncertainty, add %s_err or -u %s=UNC\n",
				name, name, name)
		case len(l) == 1:
			fmt.Fprintf(w, "labunc table: warning: column %s has no uncertainty on line %s\n", name, l[0])
		default:
			fmt.Fprintf(w, "labunc table: warning: column %s has no uncertainty on lines %s\n",
				name, strings.Join(l, ", "))
		}
	}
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

// writeMarkdown writes the table with the result as one more column,
// like 9.79 ± 0.18.
func writeMarkdown(w io.Writer, t *csvTable, name string, results []unc.Result, rule unc.Rule) error {
	rows := [][]string{append(slices.Clone(t.header), name)}
	for i, r := range results {
		rows = append(rows, append(slices.Clone(t.rows[i]), unc.Format(r.Value, r.Unc, rule, unc.Plain)))
	}
	width := make([]int, len(rows[0]))
	for _, row := range rows {
		for j, c := range row {
			row[j] = strings.ReplaceAll(c, "|", `\|`)
			width[j] = max(width[j], utf8.RuneCountInString(row[j]), 3)
		}
	}
	var b strings.Builder
	for i, row := range rows {
		mdRow(&b, row, width)
		if i == 0 {
			line := make([]string, len(width))
			for j, n := range width {
				line[j] = strings.Repeat("-", n)
			}
			mdRow(&b, line, width)
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func mdRow(b *strings.Builder, row []string, width []int) {
	b.WriteString("|")
	for j, c := range row {
		b.WriteString(" " + c + strings.Repeat(" ", width[j]-utf8.RuneCountInString(c)) + " |")
	}
	b.WriteString("\n")
}

var latexEscaper = strings.NewReplacer(
	`\`, `\textbackslash{}`, "&", `\&`, "%", `\%`, "$", `\$`, "#", `\#`, "_", `\_`,
	"{", `\{`, "}", `\}`, "~", `\textasciitilde{}`, "^", `\textasciicircum{}`, "|", `\textbar{}`,
)

// writeLatex writes the table as a tabular environment, with the result
// in math mode as the last column.
func writeLatex(w io.Writer, t *csvTable, name string, results []unc.Result, rule unc.Rule) error {
	var b strings.Builder
	row := func(cells []string, last string) {
		for _, c := range cells {
			b.WriteString(latexEscaper.Replace(c) + " & ")
		}
		b.WriteString(last + ` \\` + "\n")
	}
	fmt.Fprintf(&b, "\\begin{tabular}{%s}\n\\hline\n", strings.Repeat("c", len(t.header)+1))
	row(t.header, latexEscaper.Replace(name))
	b.WriteString("\\hline\n")
	for i, r := range results {
		row(t.rows[i], "$"+unc.Format(r.Value, r.Unc, rule, unc.Latex)+"$")
	}
	b.WriteString("\\hline\n\\end{tabular}\n")
	_, err := io.WriteString(w, b.String())
	return err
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
