# back-graceful

Finds all *graceful labelings* of a graph read from a Stanford GraphBase file:
the vertex labels must be distinct numbers in 0..m, and the edge differences must
be exactly 1..m.

- Document: [back-graceful.gw](back-graceful.gw)
- Based on: Knuth's CWEB program
- Requires: [go-sgb](https://github.com/sjnam/go-sgb) (reads the graph with
  `gbsave`)

Some labels can be fixed in advance with arguments `VERTEX=label`.

## Method

Walker's backtrack (Algorithm 7.2.2W).

- At each level, aim for the largest edge label not yet present.
- Keep used and unused labels in 64-bit maps.
- Force a vertex whose choices have narrowed to one.
- With no labels fixed in advance, count only "normal" labelings, halving the
  work by complementation.

## Defects fixed in the original

Three flaws turned up during the port; all are fixed and documented.

- The variable `bad` is an `int`, so duplicate edge labels of 32 or more go
  unnoticed. The answers are unaffected (a popcount argument shows that every
  printed labeling is correct), but on dense graphs it visits up to 8.9 times as
  many nodes.
- A forced move at level 2 skips the normality condition, so it counts 4 normal
  labelings of P₃ instead of 2.
- Fixing the same label on two vertices is not rejected, and the answers come out
  wrong.

## Verification

Over 382 runs it matches the fixed C version byte for byte, node counts
included, and the answers were confirmed with a brute-force counter.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make back-graceful  # back-graceful/back-graceful.go + back-graceful/back-graceful.pdf
make clean          # remove intermediate files of every example
```
