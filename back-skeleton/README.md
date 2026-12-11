# back-skeleton

*Composes* skeleton multiplication puzzles of the kind devised by Junya Take.

- Document: [back-skeleton.gw](back-skeleton.gw)
- Based on: Knuth's CWEB program (version of 31 October 2026)

## The problem

Given a pattern of asterisks, find a multiplicand, a multiplier, and a special
digit d such that, for every way the zeros of the multiplier shift the rows, d
appears in the partial products and the product exactly where the pattern says.

## Method

- Backtracking that chooses the digits of the multiplicand from the right.
- Choice lists kept for each constraint force the digits of the multiplier as
  they go.
- An inner loop over the surviving m-pairs checks the bottom line.

## The original's defect and its fix

The first port, of the 2017 version, ran into a defect. In the expression
`o,tt=(constr[k][0]<=l? 0: o,constr[k][l+1])` the comma binds more loosely than
`?:`, so the length test disappears, and a stale digit left over from an earlier
shift turns "must not be d" into "must be d". As a result it missed Take's own
puzzle (2208068 × 357029) from the introduction.

After this was reported, Knuth fixed it in the version of 31 October 2026, and
the port follows that version.

That version backs off after finding a solution instead of lengthening the
multiplicand further, so it does not look for "extensions". Compared with a
version that fixes only the comma (the one checked against an independent
checker), in 26 of 70 cases this backing off discards not only extensions with
the same multiplier but also solutions with a different multiplier. For
example, on the O pattern (m=5, z=2) it finds 37235578 × 8760209 and then loses
8337235578 × 8760201.

## Verification

In 74 cases the port's output, node counts, and mems are byte-for-byte identical
to the original.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make back-skeleton  # back-skeleton/back-skeleton.go + back-skeleton/back-skeleton.pdf
make clean          # remove intermediate files of every example
```
