# dragon-calc

An interactive calculator for Dekking's generalized dragon curves and the tile
computations in his note *Diamonds and dragons*.

- Document: [dragon-calc.gw](dragon-calc.gw), in English
- Based on: Knuth's 2010 CWEB program
- Figures: two MetaPost figures

## What it covers

- Folding sequences written with the letters `D` and `U`
- Folding products, which double (or quintuple) a curve
- Tiles as Gaussian integers whose coordinates have an odd sum
- Congruence classes modulo (2+2i)z, reduced by a Hermite normal form basis
  obtained by running Euclid on the imaginary parts
- Tile factorizations along plane-filling paths
- MetaPost output

## Differences from the original

The answers match the original line for line.

- The original's web of `goto`s became labeled loops.
- A 134 MB static table became one allocated only as large as needed.
- The division by zero that occurred on closed paths is now caught.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make dragon-calc  # dragon-calc/dragon-calc.go + dragon-calc/dragon-calc.pdf
make clean        # remove intermediate files of every example
```
