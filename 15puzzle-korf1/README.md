# 15puzzle-korf1

Finds minimum-move solutions of the 15 puzzle with Korf's iterative deepening.

- Document: [15puzzle-korf1.gw](15puzzle-korf1.gw)
- Based on: Knuth's CWEB program

## Method

Using the Manhattan lower bound, the search first tries only "happy" moves, and
if that fails, allows "sad" moves one more at a time.

The inner loop is a hand-unrolled finite-state automaton with 152 cases
`(r,c,d,p)`.

- State `(r,c,d,p)` means the blank is at `(r,c)`, came in from direction `p`,
  and now tries direction `d`.
- The cases are linked by `goto`, and a stack of codes remembers where to
  backtrack to.
- Go cannot jump into a `case` block, so all 152 labels sit side by side in a
  single block and the `switch` only dispatches.
- The codes are hexadecimal `0xrcdp`, so the dispatch table and the labels can be
  matched by eye.

## Verification

- All 152 transitions were checked mechanically against Knuth's original; none
  was wrong.
- On 1800 positions the output is byte-for-byte identical to the C version, and
  every solution was checked move by move.
- The original has one defect: when the starting position is already the goal,
  it prints the number of seconds since 1970.

## Performance

The first Go port was 25% slower than C. Go's inliner treats `main`, which holds
all 152 cases, as a "big" function and only inlines callees of cost 20 or less.
The function `east(r,c)`, which returns two values, costs 26, so every case made
a real call and `s` and `t` were spilled to memory.

Reading the pieces in place and keeping only the single-valued `happy(x)` (cost
8) fixed it. Korf's hardest instance `ca6098dfb73254e1` now takes 22 seconds in
Go against 24 seconds in C.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make 15puzzle-korf1  # 15puzzle-korf1/15puzzle-korf1.go + 15puzzle-korf1/15puzzle-korf1.pdf
make clean           # remove intermediate files of every example
```
