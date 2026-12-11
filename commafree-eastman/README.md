# commafree-eastman

An iterative version of Eastman's 1965 algorithm. Given a sequence of odd length
that differs from all of its cyclic shifts, it chooses one shift so that the
chosen shifts form a comma-free code. This is the construction that settled the
conjecture of Golomb, Gordon, and Welch.

- Document: [commafree-eastman.gw](commafree-eastman.gw), in English
- Based on: Knuth's CWEB program
- Figures: one MetaPost figure

## Method

Boundary markers cut the word into subwords. In each round, every odd-length
*range* between adjacent *basins* (terms Knuth borrowed from Nevada's
basin-and-range landscape) keeps exactly one marker. So ⌊log₃ n⌋ rounds are
enough.

## Verification

Checked against the CWEB original in 26830 runs:

- every sequence of length 3, 5, 7, and 9 over alphabets of two and three letters
- 4000 random sequences of length up to 105

One difference is deliberate: `strconv.Atoi` rejects trailing garbage that
`sscanf("%d")` silently accepted.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make commafree-eastman  # commafree-eastman/commafree-eastman.go + commafree-eastman/commafree-eastman.pdf
make clean              # remove intermediate files of every example
```
