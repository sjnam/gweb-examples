# spspan

Generates all spanning trees of a series-parallel graph, listed so that adjacent
trees differ in a single edge.

- Document: [spspan.gw](spspan.gw)
- Based on: Knuth's CWEB program `spspan.w` (2017) and its figures `spspan.mp`
  (2003)
- Figures: [spspan.mp](spspan.mp), an adaptation of Knuth's figure file. Its
  first figure is also used by [spgraph](../spgraph).

## Method

- The graph is given as a reverse Polish expression such as `----ps-sp--sp` and
  turned into a tree whose series (S) and parallel (P) branches alternate from
  level to level.
- Choosing one *designated child* for each branch determines a spanning tree.
  Running the designated children through a mixed-radix modular Gray code removes
  one edge and adds one at each step.
- The branch to change is chosen with the focus pointers of Algorithm 7.2.1.1L.

## Differences from the original

- Instead of pointer arithmetic, each node records its own number (`num`), and
  leaves and branches are kept in two slices. Their sizes are set after reading
  the expression, so there is no `maxn` limit as in the original.
- The `mems` counter is a local variable of `main`, and the initialization
  functions return their own counts.
- One defect of the original is fixed: with more than 255 binary operators it
  miscounted the trees or died with a segfault.

## Verification

- On 514 expressions at three verbosity levels, the output, mems, and exit
  status are byte-for-byte identical to the original.
- The number of trees was checked separately with a closed recurrence, and the
  Gray property by following the output.

## Performance

On an expression with 700 million trees: original 3.3 s, this version 5.3 s. The
gap stays the same with counting and output removed, so it is attributed to
write-barrier checks for pointers and to bounds checks.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make spspan   # spspan/spspan.go + spspan/spspan.pdf
make clean    # remove intermediate files of every example
```
