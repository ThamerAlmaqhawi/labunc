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

## Tests

    go test ./...

## License

MIT, see [LICENSE](LICENSE).
