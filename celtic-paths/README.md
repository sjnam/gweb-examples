# celtic-paths

Prints Celtic knots. Weave loops by placing one or two segments on each square
tile, joining its eight points (the corners and the midpoints of the sides), and
the program produces a TeX file typeset with Knuth's special fonts
CELTICA/CELTICB.

- Document: [celtic-paths.gw](celtic-paths.gw)
- Based on: Knuth's CWEB program (version of 29 October 2026)
- Figures: one MetaPost figure

## Method

- Black and white are painted in a single sweep.
- The outside of the picture is found by depth-first search with the stack
  threaded through an array.
- The middle region of two non-crossing segments is cut into two pieces by the
  boundary, so it is skipped with a "magic table".

## Relation to the original

These were found in the 2017 version during the first port and reported:

- A typo that assigns `codetable[0x1425]` twice and so rejects the legal tile
  `1427`
- Places that read and wrote outside arrays
- Two defects in the fonts: `0514` and `0527` are drawn exactly like their
  neighbors, so the strands break

Knuth fixed the first ones and `0514`. Character `0527` (position `0270`) is
still unchanged, so the document gives the lines of the `.mf` file to fix.

## What typesetting needs

To typeset the output, put `celtica.mf`, `celticb.mf`, `celtica13.mf`, and
`celticb13.mf` from Knuth's home page where TeX can find them.

## Sample inputs

The pictures from Knuth's 1985 Christmas card "Adoremus" (*Selected Papers on
Fun and Games*, chapter 46, pages 640–641) were read off a scan and transcribed.

- [adoremus-star.txt](adoremus-star.txt): the star. 16×16 tiles. Eight short
  loops and two long ones, matching the answer to the puzzle posed in the book.
- [adoremus-kings.txt](adoremus-kings.txt): the three kings. 50×48 tiles, 1269
  cells. Seven strands, matching the answer on page 642.
- [adoremus.txt](adoremus.txt): the background grid of the letters ADOREMUS.
  11×51 tiles. The round heads are attached one cell apart in alternation, so the
  cord is a single strand, matching the answer on page 642.
- [adoremus-letters.txt](adoremus-letters.txt): the map of white cells for
  ADOREMUS. The 8×48 inner corners, one row per line; `#` marks a white cell.

```sh
go run celtic-paths.go < adoremus-star.txt > star.tex
```

`\input` the resulting `star.tex` in a plain TeX document to print the picture.
For all three pictures the paths of the strands and the over/under of every
crossing were checked against the scan.

The letters ADOREMUS do not come out of this program alone, because it always
paints enclosed cells black. The fonts contain all sixteen backgrounds of tile
`1537` (characters 0–15), so in the output for `adoremus.txt` it is enough to
add the bits of the white corners (upper right 1, upper left 2, lower left 4,
lower right 8) to the character numbers of `1537`. How the card was read, and
the three pictures, are in the document's "Christmas card" section.

## Verification

- On 4525 inputs the standard output, standard error, and exit status are
  byte-for-byte identical to the original.
- On 302 inputs the inside/outside painting matches one computed separately with
  union-find.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make celtic-paths  # celtic-paths/celtic-paths.go + celtic-paths/celtic-paths.pdf
make clean         # remove intermediate files of every example
```
