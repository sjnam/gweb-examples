# infty-queens

Computes the greedy sequence (OEIS A065188) that, row by row on an infinite
chessboard, places a queen on the leftmost square not attacked by the earlier
queens.

- Document: [infty-queens.gw](infty-queens.gw)
- Based on: Knuth's 2017 CWEB program
- Figures: one MetaPost figure

## Method

Thanks to the golden-ratio structure found by Sloane and Shallit, only a few
cells of three bit vectors need to be examined. The fractional part of nφ is
carried as the bit pattern of a negaFibonacci representation, which measures the
deviation exactly.

## What was fixed in the original

- The definition in the original's first paragraph counts the sequence from q₀,
  one index off from the program.
- The example formula for 9φ has wrong indices and signs; computed as written it
  gives 5.51.
- Negative n is rejected.
- Array sizes, which overflowed `int` beyond about 1.3 billion, are computed in
  64 bits.

## Verification

On 317 arguments it is byte-for-byte identical to the original, except for the
two negative ones that were deliberately fixed.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make infty-queens  # infty-queens/infty-queens.go + infty-queens/infty-queens.pdf
make clean         # remove intermediate files of every example
```
