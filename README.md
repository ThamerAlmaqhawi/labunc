# labunc

labunc propagates measurement uncertainties through a formula for lab reports.
It shows which measurement adds the most to the final uncertainty and rounds
the result the way lab manuals ask, like 9.79 ± 0.18.

## Install

Needs Go 1.22 or newer. Run `go build` in this folder to get `./labunc`, or
`go install .` to put it in your Go bin folder. `labunc help` lists all
commands and flags.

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

## Formulas

Values are written as `1.200+-0.005`, `1.200±0.005`, `1.200+/-0.005`,
`1.200+-0.4%` or `1.200(5)`. A plain number like `9.81` is exact.

Formulas use `+ - * / ^` (or `**`) and brackets, and can start with `name =`.
`-2^2` is -4 and `2^3^2` is 512. `pi` and `e` are built in. Functions are
`sqrt exp ln log10 abs`, `sin cos tan asin acos atan` in radians and
`sind cosd tand asind acosd atand` in degrees. Use `ln` or `log10`, not `log`.

The uncertainty is propagated to first order, with the measurements taken
as independent: u = sqrt(sum((df/dx * u_x)^2)).

## Rounding

`-digits` sets the significant digits of the uncertainty: `auto` (default,
one digit, or two when the first is 1), `1`, `2` or `pdg` (two digits for 100
to 354, one for 355 to 949, and 950 to 999 goes up to 1000). The value is
rounded to the same decimal place and halves round up, so 0.25 becomes 0.3.
Very large or small results share an exponent, like `(1.23 ± 0.03)e4`, and
`-format paren` gives `9.79(18)`.

## Tests

    go test ./...

## License

MIT, see [LICENSE](LICENSE).
