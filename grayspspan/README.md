# grayspspan

Generates all spanning trees of a graph, listed so that adjacent trees differ in
a single edge, in O(m+n+t) time for m edges, n vertices, and t trees.

- Document: [grayspspan.gw](grayspspan.gw)
- Based on: Knuth's CWEB program (2004) combining `grayspan` and `spspan`, after
  Malcolm Smith's master's thesis (1997)
- Read first: [grayspan](../grayspan), [spspan](../spspan)
- Requires: [go-sgb](https://github.com/sjnam/go-sgb)

## Method

- Build *bonds* by grouping multiple edges in parallel and the two edges of a
  degree-2 vertex in series; a degree-1 vertex is removed after committing its
  edge. When nothing more can be reduced, contract an edge.
- When the graph has shrunk to a single point, run through the forest of bonds
  with the focus pointers of `spspan`.
- On the way back, if the contracted edge is not a bridge, delete it and go back
  to contracting (`grayspan`).
- Bonds are built and torn down with dancing links, undoing the latest change
  first.

## Differences from the original

- As in `grayspan`, the go-sgb graph is copied into small vertex and arc
  structs. `mark` and `bfs`, which shared multipurpose fields, get fields of
  their own.
- The `mems` counter is a local variable of `main`, and `buildBond` and
  `deleteBonds` return their own counts.
- `unbuildbond`, called from only one place, is spliced in as a section instead
  of a function.
- The diagnostic function `printbond` printed `lhist` instead of `rhist` of the
  deletion history; this is fixed.

## Verification

- On 369 graphs in 879 runs, the output, mems, and exit status are byte-for-byte
  identical to the original.
- Test builds that call Knuth's `sanitycheck` in two places also agree.
- Checked separately that every output is a spanning tree, that all are
  distinct, and that their number agrees with the matrix-tree theorem.

## Performance

For the 10⁸ trees of K₁₀: original 1.69 s, this version 1.42 s. For the 550
million trees of the 5×5 grid: original 9.0 s, this version 7.6 s.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make grayspspan  # grayspspan/grayspspan.go + grayspspan/grayspspan.pdf
make clean       # remove intermediate files of every example
```
