# queenon-partition

Explores Michael Simkin's curious mapping that cuts an n×n grid into diamonds and
sends it to a 2N×2N grid rotated by 45°. It is the partition of cells he used in
2021 to obtain the asymptotics of the number of n-queens solutions.

- Document: [queenon-partition.gw](queenon-partition.gw)
- Based on: Knuth's CWEB program
- Figures: two luamplib figures inside the document

## Method

- The assignment rule takes the smallest *I* among the cells sharing positive
  area with *(ij)*, breaking ties with the *larger* *J*. The rule comes out
  automatically by storing the pair as `I<<16 - J` and keeping the minimum.
- The areas themselves are settled by brute-force counting on an nN×nN pixel
  grid.
- The program writes a MetaPost file that draws the assignment. Go's raw strings
  replace some twenty `fprintf` calls, so the MetaPost reads as MetaPost.

## Verification

On 649 pairs (N, n) the standard output, the generated `.mp`, and the exit code
are byte-for-byte identical to the CWEB original.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make queenon-partition  # queenon-partition/queenon-partition.go + queenon-partition/queenon-partition.pdf
make clean              # remove intermediate files of every example
```
