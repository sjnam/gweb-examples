# back-pdi

Finds all *perfect digital invariants* of order m: integers equal to the sum of
the m-th powers of their own digits, such as 153 = 1³ + 5³ + 3³.

- Document: [back-pdi.gw](back-pdi.gw), in English
- Based on: Knuth's CWEB program
- Figures: one MetaPost figure

## Method

- Backtracking that chooses the digits in decreasing order, pruning hard with
  sharp upper and lower bounds.
- Large numbers are handled in binary-coded decimal, which needs only addition.
  The +6 / −6 carry trick is explained with a figure.

## Verification

The node counts are exactly those of the original.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make back-pdi  # back-pdi/back-pdi.go + back-pdi/back-pdi.pdf
make clean     # remove intermediate files of every example
```
