# perec

Rebuilds Georges Perec's *Life A User's Manual* from its two constraints.

- Document: [perec.gw](perec.gw), in English
- Requires: [go-sgb](https://github.com/sjnam/go-sgb)
- Figures: three MetaPost figures drawn on the spot by luamplib

## The two constraints

- **A knight's tour.** The novel's 99 chapters follow a knight's tour of a 10×10
  grid of rooms, skipping only the cellar at (1,10). This is the *clinamen*,
  Perec's deliberate flaw, and it creates one illegal diagonal step between
  chapters 65 and 66.
- **A Graeco-Latin square.** What goes into each chapter is fixed by a
  Graeco-Latin square of order 10. Of its 100 pairs, 99 are used; the missing one
  is the clinamen's share.

## What the program does

- Builds the knight's board with SGB's `Board` and checks Perec's order **against
  the board's own arcs** rather than trusting the transcription.
- Also runs Warnsdorf's rule, to get a flawless tour for comparison.
- Rebuilds a Graeco-Latin square of order 10 by backtracking.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make perec  # perec/perec.go + perec/perec.pdf
make clean  # remove intermediate files of every example
```
