# sliding

A general-purpose engine for sliding block puzzles.

- Document: [sliding.gw](sliding.gw)
- Based on: Knuth's CWEB program
- Requires: [go-sgb](https://github.com/sjnam/go-sgb)

## Puzzles it can solve

- Up to 15 kinds of pieces, given as 0/1 patterns
- Boards with dead cells
- Six move styles: one piece by one step, one piece any distance in a straight
  line, one piece along any path, and a "superpiece" version of each, in which
  several blocks slide together

## Method

- The breadth-first search keeps only the last three distance levels. Packed
  positions of varying size are stored in a circular table linked by relative
  hash chains, and the winning line is recovered as well.
- If the table has forgotten the start, the search restarts toward a nearer
  goal.
- Superpieces are ideals of the "bumps" digraph, and a tidy backtrack generates
  them.

## The original's defect

The port ran into a real defect. In style 5 Knuth stops when he meets a position
already reached from the same predecessor, on the grounds that only one piece
moved. That is right for a single piece but wrong for superpieces: if some pieces
have the same shape, different superpieces can reach the same position.

So the original can place a position one level too late (8 times in 1800 random
runs) and report 5 moves where 4 suffice. Stamping each superpiece fixes it.

Fixed along with it:

- A sign-extension error when printing packed positions
- Undefined piece names were not rejected, so `off[-1]` was read

The 64-bit hi/lo pointer pairs simply became `uint64`, just as Knuth had
predicted that future readers would laugh at this passage.

## Verification

- Byte-for-byte identical to the fixed C in 2178 runs (six styles, every
  verbosity level).
- A separately written Python breadth-first searcher confirms each level.

## A face

Knuth apologized for not providing a fancy user interface. That face lives
separately in [ui/](ui). It drives this engine, unmodified, as a subprocess.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make sliding  # sliding/sliding.go + sliding/sliding.pdf
make clean    # remove intermediate files of every example
```
