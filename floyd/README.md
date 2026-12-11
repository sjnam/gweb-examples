# floyd

Solves Floyd's partition problem, the classic "toy problem" that Knuth discussed
in *Are Toy Problems Useful?*: split √1…√50 into two nearly equal parts.

- Document: [floyd.gw](floyd.gw)

## Method

A literate solution that covers, in order:

- Grouping by squarefree part: widening the "knob" of perfect squares so that
  √2, √8, √18, … are handled as a single coefficient of √2
- Halving the search by symmetry
- Exact addition in 64-bit fixed point modulo 1
- Meet-in-the-middle, scanning two sorted tables together
- Proving optimality with error bounds, and listing all eight optimal partitions
- Verification with the `math/big` package

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make floyd  # floyd/floyd.go + floyd/floyd.pdf
make clean  # remove intermediate files of every example
```
