# polynum

Knuth's implementation (2017) of Jensen's transfer-matrix method for counting
fixed polyominoes.

- Document: [polynum.gw](polynum.gw)
- Based on: Knuth's CWEB program
- Figures: one MetaPost figure (Knuth's `polyomino.mp`)

## Method

- Sweep an h×w rectangle cell by cell, packing the occupancy and connected
  components along the frontier into configurations over the five characters
  `0 1 ( ) -`.
- Prune useless configurations by connection costs computed with min-plus
  matrix multiplication.
- Do no counting itself; instead write a binary instruction file for the
  companion program POLYSLAVE to interpret.
- Run the configuration pool alternately up and down, reusing even the holes.

## Differences from the original

A `goto` that jumps from one loop into the body of another was ported by
unrolling the `case` bodies into labels at function level. Three defects of the
original are fixed.

- For n≥127 a `char` exponent overflows and it dies with a bus error.
- When confsize is 0 it reads outside an array.
- When slavesize exceeds 2³⁰ the instruction addresses are corrupted.

## Verification

- Counted with a Python slave, it agrees with OEIS A001168 up to 20 cells.
- In twenty runs the instruction files are byte-for-byte identical to the
  original's.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make polynum  # polynum/polynum.go + polynum/polynum.pdf
make clean    # remove intermediate files of every example
```
