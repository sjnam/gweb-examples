# back-commafree4

Finds, by backtracking, the largest comma-free codes of length 4 over an
m-letter alphabet.

- Document: [back-commafree4.gw](back-commafree4.gw)
- Based on: Knuth's CWEB `back-commafree4.w`
- Figures: two MetaPost figures (the comma-free condition, the layout of `mem`)

## What it does

It chooses codewords so that no four letters straddling the junction of two
adjacent codewords form a codeword again. In 1963 Laxdal showed that for m=4 the
largest code has 57 words, not 60 (the number of equivalence classes). This
program obtains that result again.

- Each word has one of three colors: green (chosen), red (excluded), or blue
  (undecided).
- The prefix and suffix lists and the class lists live in a single array `mem`,
  and changes are undone with a stamped undo stack.
- *Poison lists* of forbidden suffix–prefix pairs enforce the comma-free
  condition.

It prints the same solutions in the same order as the original, with the same
mem and node counts. The original's bug, in which `store` takes an address as a
`short` and fails at m=7, does not exist in this version.

## Running

The arguments are those of the original: the first is m, the second is the
target size, and each additional argument makes it more verbose.

```sh
go run ./back-commafree4 4 57          # 1152 codes of size 57
go run ./back-commafree4 4 58          # no solution: the maximum for m=4 is 57
go run ./back-commafree4 3 18 profile  # also prints node counts per level at the end
```

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make back-commafree4  # back-commafree4/back-commafree4.go + back-commafree4/back-commafree4.pdf
make clean            # remove intermediate files of every example
```
