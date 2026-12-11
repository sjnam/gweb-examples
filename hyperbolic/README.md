# hyperbolic

Computes the unique tiling of the hyperbolic plane by 36°-45°-90° triangles.

- Document: [hyperbolic.gw](hyperbolic.gw), in English
- Based on: Knuth's CWEB program
- Figures: four MetaPost figures. [hyperbolic-arcs.mp](hyperbolic-arcs.mp) holds
  the arc coordinates that the program writes out.

## Method

Points live in the upper half-plane, and "lines" are semicircles centered on the
real axis. The whole tiling grows from a single triangle by repeatedly reflecting
a vertex in the opposite side (inversion in a circle).

Reducing the work to a single ring in one quadrant, 301 triangles are plenty for
the whole plane. The trick that makes that restriction free is a vertical
"circle" centered at 0 that the algorithm is not allowed to cross.

Ten of these triangles form a regular pentagon, so this is Margenstern's
pentagrid in another guise, and the golden ratio duly appears in the starting
coordinates.

## Differences from the original

Knuth wrote the neighbor computation out three separate times and copied 667 arcs
into a `.mp` file by hand. The Go port folds the three into one indexed loop and
writes the MetaPost itself.

## Verification

All 667 arcs agree with his to the last printed digit, even though the underlying
coordinates differ by up to 3.3e-13 because compilers fuse multiplications and
additions differently. That the very same tiling comes out anyway is exactly why
the binary-search dictionary is tolerant of small differences.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make hyperbolic  # hyperbolic/hyperbolic.go + hyperbolic/hyperbolic.pdf
make clean       # remove intermediate files of every example
```
