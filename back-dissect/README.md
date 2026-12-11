# back-dissect

Finds every way to cut a square along grid lines into d pieces that can be
rotated and shifted to fill a given other shape.

- Document: [back-dissect.gw](back-dissect.gw)
- Based on: Knuth's CWEB program
- Figures: two MetaPost figures

## Method

Once each piece has a translation and a rotation, what remains is a bipartite
matching.

1. First filter out translations that fail to cover the shape.
2. Make the forced pairings first.
3. Solve whatever is left with the dancing links that Knuth lifted from DANCE.

The staircase dissection of a 4×9 rectangle comes out in two pieces. The program
also confirms that turning a 4×4 and a 3×3 square placed side by side into a
5×5 square takes four pieces if the pieces must be connected.

## Defects fixed in the original

- On a one-cell shape it reads `s[-1]`, outside the array, and crashes.
- The 37-byte buffer of `fgets` splits long lines and silently changes the shape.

## Verification

On 697 random shapes and 32 edge cases the output and exit status are
byte-for-byte identical to the original. The 9 cases that trigger the defects
match the original with just those two defects fixed.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make back-dissect  # back-dissect/back-dissect.go + back-dissect/back-dissect.pdf
make clean         # remove intermediate files of every example
```
