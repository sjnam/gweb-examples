# koda-ruskey

Generates all *ideals of a forest poset*: every bit string in which a child can
be 1 only when its parent is 1, listed as a generalized reflected Gray code in
which each step changes a single bit.

- Document: [koda-ruskey.gw](koda-ruskey.gw), in English
- Based on: Knuth's CWEB program
- Figures: four MetaPost figures
- Read next: [li-ruskey](../li-ruskey/), [spiders](../spiders/)

## Two implementations

The same sequence is implemented in two ways, side by side.

- **Coroutine version**: one coroutine per node.
- **Loopless version**: each step is always a fixed number of operations on a
  four-link *fringe*.

## Differences from the original

The CWEB original simulates coroutines by hand with a ten-state `switch`. The
port writes them as goroutines that meet on unbuffered channels, so the six-line
coroutine body survives intact.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make koda-ruskey  # koda-ruskey/koda-ruskey.go + koda-ruskey/koda-ruskey.pdf
make clean        # remove intermediate files of every example
```
