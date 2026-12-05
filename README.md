# labunc

labunc propagates measurement uncertainties through a formula for lab reports.
It shows which measurement adds the most to the final uncertainty and rounds
the result the way lab manuals ask, like 9.79 ± 0.18.

## Install

Needs Go 1.22 or newer, nothing else.

    git clone https://github.com/ThamerAlmaqhawi/project-2.git
    cd project-2
    go build

This gives you `./labunc`. `go install .` puts it in your Go bin folder instead.
Run `labunc help` to see all commands and flags.

## Calc

    $ labunc calc "g = 4*pi^2*L/T^2" L=1.200+-0.005 T=2.20+-0.02
    g = 9.79 ± 0.18   (1.9%)

    variable  value  uncertainty  relative  dg/dx   contribution  share
    T         2.2    0.02         0.91%     -8.898  0.18          95.0%
    L         1.2    0.005        0.42%     8.157   0.041         5.0%

    T accounts for 95% of the variance; improving it helps the most.

`-q` prints only the first line, `-digits 2` keeps two digits of the
uncertainty, `-format latex` gives `9.79 \pm 0.18` and `-mc 100000` adds a
Monte Carlo check.

## Tables

`table` runs the formula on every row of a CSV file:

    $ labunc table -f "g = 4*pi^2*L/T^2" -u L=0.002 examples/pendulum.csv
    L,T,T_err,g,g_err
    0.400,1.28,0.02,9.6,0.3
    0.600,1.54,0.02,10.0,0.3
    0.800,1.81,0.02,9.6,0.2
    1.000,2.00,0.02,9.87,0.20
    1.200,2.21,0.03,9.7,0.3

T gets its uncertainty from the T_err column and L from `-u`. Use `-format md`
or `-format latex` for a table to paste into a report. `-summary` also prints
the mean of g to stderr: 9.77 ± 0.07, or 9.78 ± 0.11 as a weighted mean.

## Stats

For repeated readings, give the numbers or a CSV file and column:

    $ labunc stats 2.21 2.19 2.20
    n               3
    mean            2.2
    std deviation   0.01
    standard error  0.0057735
    mean ± SE       2.200 ± 0.006
    mean ± 95% CI   2.20 ± 0.02  (t = 4.303)

    $ labunc stats examples/pendulum.csv T

## Tests

    go test ./...

## License

MIT, see [LICENSE](LICENSE).
