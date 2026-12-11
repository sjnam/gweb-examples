# prjeuler152

Solves Project Euler problem 152.

- Document: [prjeuler152.gw](prjeuler152.gw)

## What makes it hard

The crux, and the fun, is that the sums cannot be compared in floating point.

- Adding the $1/n^2$ terms requires exact rational arithmetic.
- Brute force over all $2^{79}$ subsets is out of the question.

## Running

With no arguments it uses the denominators 2 through 80, as in the problem, and
prints the answer 301. The `-n` flag changes the upper limit N of the
denominators; it works up to 124, where the common denominator still fits in an
`int64`.

```sh
go run ./prjeuler152              # 301
go run ./prjeuler152 -n 100       # 19860
go run ./prjeuler152 -n 124       # 532715
go run ./prjeuler152 -n 45 -all   # prints each of the three answers as a set of denominators
```

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make prjeuler152  # prjeuler152/prjeuler152.go + prjeuler152/prjeuler152.pdf
make clean        # remove intermediate files of every example
```
