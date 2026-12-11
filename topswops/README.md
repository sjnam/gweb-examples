# topswops

Finds the longest-lasting deals in Conway's game of *topswops*, in two ways.

- Document: [topswops.gw](topswops.gw), in English
- Based on: Knuth's CWEB `topswops.w` and `topswops-fwd.w`, merged into a single
  literate essay and explained anew
- Figures: four MetaPost figures (one game, the whole backward search tree for
  n=3, the five-label state machine, the pruning bound)

## Two searches

- **Backward search (default)**: Pepperdine's method, which runs the game
  backward from finished positions.
- **Forward search (`-fwd`)**: branch and bound with placeholder cards and the
  `f(m)` pruning bound (a `goto` state machine).

The deck size is set with `-n`. A proof of Conway's termination argument is
included.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make topswops  # topswops/topswops.go + topswops/topswops.pdf
make clean     # remove intermediate files of every example
```
