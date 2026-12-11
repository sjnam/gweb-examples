# pairsums

Finds the largest sum of pairwise products over all subarrays.

- Document: [pairsums.gw](pairsums.gw)

## Method

1. The identity value = (S²−Q)/2 and a twist with prefix sums turn this into an
   upper-envelope problem for a family of lines.
2. That is solved in O(n log n) with a **Li Chao tree**. A line that neither wins
   nor loses at both endpoints of a node stops early, so an operation descends
   only a little over two to five steps on average.
3. The input is read all at once and the bytes are converted directly to numbers.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make pairsums  # pairsums/pairsums.go + pairsums/pairsums.pdf
make clean     # remove intermediate files of every example
```
