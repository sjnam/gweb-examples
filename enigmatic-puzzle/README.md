# enigmatic-puzzle

Breaks the 125-letter Enigma ciphertext from TAOCP 7.2.2.8. From the ciphertext
and a single crib word (`ENIGMATICALLY`) alone, it recovers the choice and order
of the rotors, the ring settings, the starting positions, the plugboard, and the
plaintext. The plaintext is indeed English, taken from an alchemy book of 1653.

- Document: [enigmatic-puzzle.gw](enigmatic-puzzle.gw), in English
- Based on: five C programs by Knuth
- Data: [VOL1TEXT.txt](VOL1TEXT.txt) (Knuth's text used for the 5-gram counts)
- Figures: two MetaPost figures

## The pipeline

Knuth's five programs are joined into a single pipeline, so the document covers
all of them.

1. **The machine** itself: three rotors out of five, reflector B, the
   double-stepping quirk, and the fatal flaw that no letter ever encrypts to
   itself. That one line kills 50 of the 113 crib positions.
2. **The delta tree**, which sidesteps the unknown ring settings by tracking only
   how far the rotors have turned; level k has exactly 2k+1 nodes.
3. **The bombe**: union-find over the 351 unordered letter pairs. Treating the
   pairs as unordered is exactly Welchman's diagonal board.
4. An improved filter that merges all forced classes into one giant class
5. A pared-down watched-literal SAT solver that lists every plugboard consistent
   with the surviving classes
6. Arithmetic that turns a delta path back into starting positions and ring
   settings
7. 5-gram statistics that pick the one genuinely English text out of 3,357,280
   candidates

The history is woven in too: Scherbius, Rejewski and the Polish bomba, Pyry,
Turing, and Welchman.

## Defects fixed in the original

Three buffer problems hidden in the original are fixed and explained.

- The array `move[64]` is indexed by the number of variables, which Knuth himself
  noted could exceed 64. The full run shows that it really does (`max vars 79`).
- The array `plugs[…][26]` has no room for a sentinel when the plugboard has no
  plugs at all.
- An "at least one" clause with no literals reads an unused cell.

## Verification

Checked line for line against Knuth's C originals over all one million
settings.

## Performance

The full sweep is split among goroutines.

- Profiling showed 72% of the time in the bombe's union step, but path
  compression, narrower arrays, and field-struct layouts all made it slower.
- The settings share nothing with one another, though, so ten workers cut the
  time on an M1 Max from 2 hours 4 minutes 26 seconds to 16 minutes 10 seconds.

The output is unchanged byte for byte, and it still streams. What gets printed
depends on everything before it, so the lines of a unit are settled only when all
earlier units are done. Each worker therefore collects enough of what might be
printed, and the finished prefix is emitted in order.

Cutting the sweep into 1560 units instead of 60 makes the first line appear after
6.4 seconds, and the whole run is actually *faster* even though each unit rebuilds
the rotor tables (the tail is shorter). Even the 13 progress lines on standard
error are unchanged.

## Running

The program's default file name is `VOL1TEXT`, so pass the repository's text
`VOL1TEXT.txt` as the third argument.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make enigmatic-puzzle  # enigmatic-puzzle/enigmatic-puzzle.go + enigmatic-puzzle/enigmatic-puzzle.pdf
make clean             # remove intermediate files of every example
```
