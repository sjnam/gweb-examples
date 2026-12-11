# ulam-gibbs

Computes billions of *Ulam numbers* (1, 2, 3, 4, 6, 8, 11, …, each the smallest
number expressible in exactly one way as a sum of two earlier ones) with Philip
Gibbs's method.

- Document: [ulam-gibbs.gw](ulam-gibbs.gw)
- Based on: Knuth's CWEB program (version of 29 October 2026)
- Figures: the histogram the program draws for N = 10⁶

## Method

Steinerberger noticed that for λ ≈ 2.443443, U_n/λ mod 1 almost always falls in
[1/3..2/3], and Gibbs turned that into an O(N) algorithm.

- Each candidate is decided either by a short brute-force search over a window of
  recent Ulam numbers or by consulting a short sorted list of *outliers*.
- Packing 18 bits into each byte squeezes the table of which numbers are Ulam
  numbers into .778N bytes.

## The original's defect and its fix

Porting the 2017 version turned up a real defect. Because the line `else
@<outlier tests@>;` is tangled without braces, the `else` governs only the first
statement, and after a brute-force search that found no representation, control
always went on to the anchor loop with a stale bound.

- With the default λ this happens once (u = 25) and does no harm.
- But with a coarse approximation the C program printed wrong Ulam numbers (the
  option `p22 q9` goes wrong from U₇₀₀ on).

After this and six minor flaws (the default value of `m`, gap statistics
allocated with `malloc`, and so on) were reported, Knuth fixed them all in the
version of 29 October 2026, and this version follows the new one.

## Verification

Checked against the new C version on 48 combinations of options: standard
output, standard error, mems, exit status, and the METAPOST histogram all agree.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make ulam-gibbs  # ulam-gibbs/ulam-gibbs.go + ulam-gibbs/ulam-gibbs.pdf
make clean       # remove intermediate files of every example
```
