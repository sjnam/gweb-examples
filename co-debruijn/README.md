# co-debruijn

Generates binary de Bruijn cycles by combining Algorithms R and D of TAOCP
7.2.1.1 as coroutines.

- Document: [co-debruijn.gw](co-debruijn.gw), in English
- Based on: Knuth's CWEB `co-debruijn.w`
- Figures: one MetaPost figure (how nine coroutines call one another at order 10)

## Two implementations

- **Simulated coroutines (default)**: exactly as in the original. Each coroutine
  records in an array where it should resume, and when called again it jumps
  there with `switch` and `goto`.
- **Real coroutines (`-pull`)**: the same two algorithms written with
  `iter.Pull`. The resume array, the `switch` entry points, and the duplicated
  coroutines all disappear, and the steps remain line for line.

Both implementations produce the same bit string. Their output was checked
against the original C program for every order from 2 to 20.

## Running

For order n it prints one period of 2^n bits on a single line. The `-n` flag sets
the order (default 10, from 2 to 62).

```sh
go run ./co-debruijn              # n=10 as in the original, 1024 bits
go run ./co-debruijn -n 3         # 00011101
go run ./co-debruijn -pull -n 3   # the same, with iter.Pull
```

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make co-debruijn  # co-debruijn/co-debruijn.go + co-debruijn/co-debruijn.pdf
make clean        # remove intermediate files of every example
```
