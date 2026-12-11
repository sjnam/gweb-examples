# nqueens-takaken

The sequel to [nqueens-somers](../nqueens-somers). Counts the solutions of the N
queens problem with **Takaken's (Kenichiro Takahashi's) eight symmetries**, and
squeezes further with a few tricks not in the original and with goroutines.

- Document: [nqueens-takaken.gw](nqueens-takaken.gw), in English
- Based on: Takaken's modification of Somers's program (`Backtrack1`,
  `Backtrack2`, `Check`)
- Figures: two MetaPost figures

## Method

- Group the solutions into orbits under the eight symmetries of the board, find
  just one representative per orbit, and multiply by the orbit size (8, 4, or 2).
- Count solutions with and without a queen in a corner separately. For those
  without, prune from the top rows using the distance to the edge queens.
- Carry the columns as a bit string of "still empty" instead of "already used".
- Evaluate both orders of the last two rows at once, without branching.
- Cut the search tree into hundreds of work items by the queens in the top two
  rows and hand them out to goroutines.

## Verification

For N=1 to 18 the solution counts agree with OEIS A000170, and the counts of
solutions distinct under symmetry agree with A002562.

## Performance

Seconds measured on an Apple M1 Max.

| N | Somers | this version (1 worker) | Somers parallel | this version (10 workers) |
| --- | ---: | ---: | ---: | ---: |
| 16 | 3.58 | 1.42 | 0.50 | 0.19 |
| 17 | 25.40 | 9.77 | 3.60 | 1.20 |
| 18 | 187.0 | 71.42 | 25.90 | 8.63 |

It is 2.6 times faster on one core, and 3 times faster comparing the parallel
versions. The eight symmetries give a factor of 2.2; the empty-column bit string
and the branch-free last two rows give the rest.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make nqueens-takaken     # nqueens-takaken/nqueens-takaken.go + nqueens-takaken/nqueens-takaken.pdf
go run ./nqueens-takaken 17      # as many workers as cores
go run ./nqueens-takaken 17 1    # a single worker
```
