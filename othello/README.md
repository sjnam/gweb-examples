# othello

Plays an interactive generalized Othello (Reversi) for p players on an m×n board.

- Document: [othello.gw](othello.gw)
- Based on: Knuth's 2024 CWEB program
- Figures: one MetaPost figure

## Usage

It reads square names (`d3`) from standard input; append `!` to print the board.

## Method

- The first p² moves are the opening placement, with no flipping.
- An empty border around the board makes boundary checks unnecessary when
  scanning in the eight directions.

## Differences from the original

- A typo in the description (the standard board as "m=n=9") is fixed.
- The original's `void main` leaves the exit status undefined even when the game
  ends normally (10 under clang -O2). This version returns 0.

## Verification

- On 7200 random inputs, against the original compiled for twelve combinations
  of board size and number of players, the standard output and standard error
  are byte-for-byte identical.
- From the standard opening, perft gives 4, 12, 56, 244, 1396 as expected.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make othello  # othello/othello.go + othello/othello.pdf
make clean    # remove intermediate files of every example
```
