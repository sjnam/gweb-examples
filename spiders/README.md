# spiders

Closes the trilogy and makes [koda-ruskey](../koda-ruskey/) and
[li-ruskey](../li-ruskey/) obsolete. It solves the same problem from another
side: listing the 0/1 labelings of a totally acyclic digraph that respect
`x → y ⟹ bit x ≤ bit y`, as a Gray path in which the root bit flips once.

- Document: [spiders.gw](spiders.gw), in English
- Based on: Knuth's CWEB program
- Figures: four MetaPost figures

## Method

- The sets `U_k`/`V_k` ride implicitly on *ancestor* chains, so O(n²) worth of
  sets fit in linear time and space.
- The parity of the reflected code is read from a single `ueven`/`veven` table
  instead of n-bit arithmetic.
- Blocks of an *active list*, alternating awake and asleep nodes, come and go
  while leaving deferred flags behind, which yields a truly loopless generator.

## The original's defect

Knuth's original recurrence for the insertion point had been wrong for
twenty-five years, and a spider with five vertices breaks it. This document walks
through the failure and the fix, with figures. Knuth accepted the fix in June
2026 and credited the author of this repository.

## Verification

Checked against the CWEB original, `-v` output included, on all 10,067 connected
spiders with at most 7 vertices.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make spiders  # spiders/spiders.go + spiders/spiders.pdf
make clean    # remove intermediate files of every example
```
