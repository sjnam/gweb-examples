# spgraph

Turns a series-parallel expression such as `----ps-sp--sp` into a Stanford
GraphBase graph file. Knuth wrote this short program to compare `spspan` with
`grayspan`.

- Document: [spgraph.gw](spgraph.gw)
- Based on: Knuth's CWEB program `spgraph.w` (2017)
- See also: [spspan](../spspan), [grayspan](../grayspan), [grayspspan](../grayspspan)
- Figures: shares the first figure of [../spspan/spspan.mp](../spspan/spspan.mp)
  with `spspan`.
- Requires: [go-sgb](https://github.com/sjnam/go-sgb)

## Method

- Read the expression with a stack and turn it into a binary tree (as in
  `spspan`).
- Walk down the tree, introducing a middle vertex for each series operation and
  placing an edge at each leaf.

## Differences from the original

- The same defect as in `spspan`, saving a wrong graph when there are more than
  255 binary operators, is fixed.
- go-sgb's `SaveGraph` returns an error instead of anomaly bits, so on an error
  it counts as `-2` and prints `fffffffe`, as the original does.

## Verification

- On 514 expressions the saved files, output, and exit status are byte-for-byte
  identical to the original.
- On 504 valid expressions, `spspan` and `grayspspan` count the same number of
  trees.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make spgraph   # spgraph/spgraph.go + spgraph/spgraph.pdf
make clean     # remove intermediate files of every example
```
