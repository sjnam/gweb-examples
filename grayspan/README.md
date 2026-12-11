# grayspan

Generates all spanning trees of a graph, listed so that adjacent trees differ in
a single edge.

- Document: [grayspan.gw](grayspan.gw)
- Based on: a CWEB program Knuth wrote "somewhat hastily" from Malcolm Smith's
  master's thesis (1997)
- Requires: [go-sgb](https://github.com/sjnam/go-sgb)

## Method

- Contract the first edge of the near-tree and recurse; when that is done,
  delete the edge (only if it is not a bridge) and recurse again.
- Contracting and uncontracting are done with dancing links on doubly linked
  lists.
- Bridges are detected by two heuristics, degree 1 and parallel edges, followed
  by breadth-first search.

## Differences from the original

- A `goto` that jumped from one loop into the body of another was ported by
  unrolling the first loop into labels.
- The bulky go-sgb records are copied into small vertex and arc structs.
- One defect of the original, a segfault on a graph with no vertices, is fixed.

## Verification

- On 396 graphs at three verbosity levels, the output and mems are byte-for-byte
  identical to the original.
- Checked separately with the matrix-tree theorem and the Gray property.

## Performance

Moving `mems` from a global to a local variable turned a 1.4× slowdown into a
1.4× speedup over the original.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make grayspan  # grayspan/grayspan.go + grayspan/grayspan.pdf
make clean     # remove intermediate files of every example
```
