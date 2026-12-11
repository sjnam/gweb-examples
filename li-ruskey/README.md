# li-ruskey

The sequel to [koda-ruskey](../koda-ruskey/). Now the constraints have a
*direction*, so the input can be any totally acyclic digraph rather than a forest
poset. The task is to list every 0/1 labeling that respects `x → y ⟹ bit x ≤
bit y`, as a Gray path in which the root bit flips exactly once.

- Document: [li-ruskey.gw](li-ruskey.gw), in English
- Based on: Knuth's CWEB program
- Figures: four MetaPost figures
- Read next: [spiders](../spiders/)

## Method

A loopless fringe comes out of the following:

- the sets of positive and negative vertices
- a mixed-radix reflected code that joins two half paths into one
- entourages and transition strings
- leaving *stale* links behind a roaming flag

## Coroutine version

Knuth left the coroutine version as an exercise, remarking that the parent
pointers would have to be dynamic. The port solves that exercise with goroutines,
and there the difficulty evaporates (the call stack is the parent pointer). Each
coroutine reads its own bit when it first wakes up and chooses where to enter.

## Verification

Both implementations run within one program, and their output, `-v` included,
matches the CWEB original line for line.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make li-ruskey  # li-ruskey/li-ruskey.go + li-ruskey/li-ruskey.pdf
make clean      # remove intermediate files of every example
```
