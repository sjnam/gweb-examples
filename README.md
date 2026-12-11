# GWEB Examples

[GWEB](https://github.com/sjnam/gweb) is a literate programming system for Go,
modeled on Knuth and Levy's **CWEB**. This repository collects programs written
in GWEB, most of them ports of Knuth's CWEB programs. All the documents are in
Korean and are best read as typeset PDFs.

Each example directory includes the typeset PDF and the Go source, so you can
read and run everything without building: try `go run ./floyd` or
`go test ./ziptree`.

## Building

To rebuild after editing a `.gw` file, you need `gtangle`, `gweave`, and luatex
(with luamplib). Run `make` from the repository root.

```sh
make ziptree      # ziptree/ziptree.go + ziptree/ziptree_test.go + ziptree/ziptree.pdf
make matula-big   # change-file variant: matula/matula-big/matula.go + matula/matula-big/matula.pdf
make all          # every example (except the change-file variants)
make clean        # remove intermediate files and change-file variants
```

## Examples

### Puzzles and games

* [topswops](topswops) — Finds the longest-lasting decks in Conway's
  *Topswops*.
* [back-20q](back-20q) — Solves Don Woods's self-referential puzzle
  *Twenty Questions*.
* [back-pi-day](back-pi-day) — Solves Johan de Ruiter's 2018 Pi Day puzzle.
* [back-skeleton](back-skeleton) — Constructs Junya Take's skeleton
  multiplication puzzles.
* [perfect-partition-square](perfect-partition-square) — Michael Keller's
  puzzle of packing the 14 partitions of 7 into a 7×7 square.

### Chessboards

* [nqueens-somers](nqueens-somers) — Explains Jeff Somers's technique for
  counting solutions of the N queens problem.
* [nqueens-takaken](nqueens-takaken) — Squeezes more out of N queens with
  Takaken's eight symmetries and goroutines.
* [back-warnsdorf](back-warnsdorf) — Explores knight's tours that follow
  Warnsdorf's rule, including every branch at ties.
* [perec](perec) — Reconstructs Georges Perec's *Life: A User's Manual* from
  its two constraints.

### Gray-code listings

* [koda-ruskey](koda-ruskey) — Generates all *ideals of a forest poset* in
  Gray-code order.
* [li-ruskey](li-ruskey) — Lists the 0/1 labelings that respect the
  constraints of a digraph along a Gray path.
* [spiders](spiders) — Solves the problem of `koda-ruskey` and `li-ruskey`
  from the other side, closing the trilogy.

### Graphs and trees

* [hopcroft-karp](hopcroft-karp) — Finds a maximum matching in a bipartite
  graph with the Hopcroft–Karp algorithm.
* [matula](matula) — Decides with Matula's algorithm whether a free tree is
  isomorphic to a subtree of another free tree.

### Words and codes

* [commafree-eastman](commafree-eastman) — Eastman's 1965 algorithm for
  constructing comma-free codes.
* [co-debruijn](co-debruijn) — Builds de Bruijn cycles from interwoven
  coroutines, setting Knuth's simulated coroutines side by side with an
  `iter.Pull` version.
* [enigmatic-puzzle](enigmatic-puzzle) — Cracks the 125-letter enigmatic
  ciphertext of TAOCP 7.2.2.8.
* [wordcube](wordcube) — Builds symmetric 5×5×5 word cubes from five-letter
  words.

### Shapes and patterns

* [back-dissect](back-dissect) — Finds all ways to cut a square into pieces
  that fill another shape.
* [hyperbolic](hyperbolic) — Computes the tiling of the hyperbolic plane by
  36°-45°-90° triangles.
* [dragon-calc](dragon-calc) — An interactive calculator for Dekking's
  generalized dragon curves and tile computations.
* [celtic-paths](celtic-paths) — Prints Celtic knots with Knuth's
  CELTICA/CELTICB fonts.

### Numbers and counting

* [back-pdi](back-pdi) — Finds all *perfect digital invariants* of order m.
* [prjeuler152](prjeuler152) — Solves Project Euler problem 152 with exact
  rational arithmetic.
* [floyd](floyd) — Floyd's problem of splitting √1…√50 into two nearly equal
  parts.
* [pipe-organ](pipe-organ) — Counts the sounds that the pipe organ in Knuth's
  home can make, and checks the answer to TAOCP exercise 7.2.2-79.

### Algorithms and data structures

* [ziptree](ziptree) — Tarjan, Levy, and Timmel's zip trees.
* [pairsums](pairsums) — Finds, with a Li Chao tree, the largest sum of
  pairwise products over all subarrays.
* [ntt](ntt) — A guide to the fast Fourier transform and number-theoretic
  transforms.
* [boj1067](boj1067) — Solves Baekjoon Online Judge problem 1067 ("Shift"),
  a circular cross-correlation, by folding a linear NTT convolution.
* [perm](perm) — Floyd's random sampling algorithm.
* [squint](squint) — Handles lazy power series with a network of channels.
