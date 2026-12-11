# back-pi-day

Solves the puzzle Johan de Ruiter posed for Pi Day 2018.

- Document: [back-pi-day.gw](back-pi-day.gw)
- Based on: Knuth's CWEB program
- Figures: one MetaPost figure (showing the given labels and the derived ones
  together)

## The problem

Every cell of a 10×10 grid points north, south, east, or west, and each cell must
hold the number of *distinct* labels among the cells it points to. The 32 given
labels are the first 32 digits of π.

## Method

- Candidate labels are kept in bitmaps.
- Making a vertex "stable" is a small backtrack over the labels of the cells that
  follow it, pruned with a `goal` mask computed with ν (popcount). It is in effect
  generalized arc consistency.
- An active list picks the most unstable vertex in each round.

After 301 checks over six rounds every bitmap is a singleton. Knuth's optimism
pays off, and no case analysis is needed.

## Verification

- The port's output is byte-for-byte identical to C, down to 197,802 lines of
  debugging trace and 6,865,501 mems.
- That the answer is unique was confirmed with a separately written solver.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make back-pi-day  # back-pi-day/back-pi-day.go + back-pi-day/back-pi-day.pdf
make clean        # remove intermediate files of every example
```
