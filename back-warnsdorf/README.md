# back-warnsdorf

Explores every path that can be walked by *Warnsdorf's rule* for knight's tours
(always move to the neighbor with the fewest uncovered neighbors), including all
branches at ties.

- Document: [back-warnsdorf.gw](back-warnsdorf.gw)
- Based on: Knuth's CWEB program
- Requires: [go-sgb](https://github.com/sjnam/go-sgb) (reads the graph with
  `gbsave`)

## What it does

- For each path it computes the probability that a walk breaking ties at random
  reaches it. On the 8×8 board, for instance, it shows that a tour is obtained
  with probability 97–99 percent whichever square you start from.
- A desired final vertex can be given, to aim for a closed tour.
- Naming the same vertex twice makes it enterable only as the dead-end last
  square.

## Defect fixed in the original

The candidate stack has a fixed size of 1000 entries, so it overflows on graphs
with close to 1000 vertices (a 3×330 grid finishes normally while using 1319
entries). The port sizes the stack by the number of arcs.

## Verification

In 450 cases the output and exit status are byte-for-byte identical to the
original.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make back-warnsdorf  # back-warnsdorf/back-warnsdorf.go + back-warnsdorf/back-warnsdorf.pdf
make clean           # remove intermediate files of every example
```
