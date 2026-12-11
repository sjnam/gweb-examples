# nqueens-somers

Ports **Jeff Somers's technique** (2002) for counting solutions of the N queens
problem, explaining it step by step.

- Document: [nqueens-somers.gw](nqueens-somers.gw), in English
- Based on: Somers's C program `nq.c`
- Figures: three MetaPost figures

## Method

- Represent a row of the board as an N-bit integer.
- Shift the diagonal threats by one cell per row, so that bit positions are
  exactly the blocked squares.
- Extract the square to try with `-x & x`.
- Halve the work with mirror symmetry, treating the middle column of odd boards
  separately.
- Use an explicit stack instead of recursion.

## Verification

The solution counts agree with the original `nq.c` up to N=18, and the boards
printed with `-p` are byte-for-byte identical to the original's.

## Performance

A literal port is 30% slower in Go. The cause was a single place that reads back
a value just written to an array, and it is fixed. After that, the explicit stack
and recursion are almost even.

## Change file

[nqueens-somers-par.ch](nqueens-somers-par.ch) uses the pairs of queens in the
first two rows as work items and hands them out to goroutines. Without changing a
single character of the critical loop, N=18 drops from 186 to 27 seconds on 10
cores.

## Sequel

[nqueens-takaken](../nqueens-takaken) squeezes this further with the eight
symmetries of the board and a few tricks: N=18 takes under 9 seconds on 10
cores.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make nqueens-somers      # nqueens-somers/nqueens-somers.go + nqueens-somers/nqueens-somers.pdf
make nqueens-somers-par  # nqueens-somers-par.ch variant -> nqueens-somers/nqueens-somers-par/
make clean               # remove intermediate files of every example
```
