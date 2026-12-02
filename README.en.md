# GWEB Examples

[한국어](README.md) | English

[GWEB](https://github.com/sjnam/gweb) is a literate programming system for Go,
closely modeled on Knuth and Levy's **CWEB**. You weave TeX prose and Go code
together in a single `.gw` file; the tool `gtangle` then extracts the `.go`
source for the machine, and `gweave` typesets a cross-referenced document for
human readers.

This repository collects programs written that way. Most of them are ports of
Knuth's CWEB programs; the rest are expositions of algorithms worth knowing
(zip trees, the FFT and number-theoretic transforms, Li Chao trees, Floyd's
random sampling). All the documents are written in Korean. We recommend
starting with the PDF that each `.gw` file produces: that is the side meant
for human eyes.

## Layout

Each example lives in a directory of its own name. The directory holds the
`.gw` source and its README, together with any change files (`.ch`), MetaPost
files (`.mp`), and data files that go with it. The `types.gw` at the root is
not an example but a shared include file that several documents read in with
`@i ../types.gw`.

## Building

You need `gtangle`, `gweave`, and luatex (with luamplib). A single
[Makefile](Makefile) at the root builds every example, so run `make` from the
repository root. It finds the examples and change files by scanning `*/*.gw`
and `*/*.ch`.

```sh
make ziptree      # ziptree/ziptree.go + ziptree/ziptree_test.go + ziptree/ziptree.pdf
make matula-big   # change-file variant: matula/matula-big/matula.go + matula/matula-big/matula.pdf
make all          # every example (except the change-file variants)
make clean        # remove generated files
```

The whole repository is one Go module (`go.mod`), and each directory becomes
one package. Most are `package main`; the libraries `perm`, `squint`, and
`ziptree` and the web server `sliding-ui` also produce test files. The module also pulls in
[go-sgb](https://github.com/sjnam/go-sgb), which a few examples use. So once
the sources are tangled, `go run ./floyd`, `go test ./ziptree`, and
`go vet ./...` work as is.
The subdirectory that holds a change-file variant replaces commas in its name
with `_` (`back-20q-backmod9,15.ch` → `back-20q-backmod9_15/`), because Go
import paths cannot contain commas. Since the tangled `.go` files are not
tracked, running `go mod tidy` before building will remove go-sgb from
`go.mod`.

## Examples

* [15puzzle-korf1](15puzzle-korf1) — Finds minimum-move solutions of the
  15 puzzle with Korf's iterative deepening.
* [back-20q](back-20q) — Solves Don Woods's self-referential puzzle
  *Twenty Questions*.
* [back-commafree4](back-commafree4) — Finds the largest comma-free code of
  length 4 by backtracking.
* [back-dissect](back-dissect) — Finds all ways to cut a square into pieces
  that fill another shape.
* [back-graceful](back-graceful) — Finds all *graceful labelings* of a graph.
* [back-pdi](back-pdi) — Finds all *perfect digital invariants* of order m.
* [back-pi-day](back-pi-day) — Solves Johan de Ruiter's 2018 Pi Day puzzle.
* [back-skeleton](back-skeleton) — Constructs Junya Take's skeleton
  multiplication puzzles.
* [back-warnsdorf](back-warnsdorf) — Explores knight's tours that follow
  Warnsdorf's rule, including every branch at ties.
* [canonize-bidigraph](canonize-bidigraph) — Computes the canonical form of a
  bidirected graph.
* [celtic-paths](celtic-paths) — Prints Celtic knots with Knuth's
  CELTICA/CELTICB fonts.
* [co-debruijn](co-debruijn) — Builds de Bruijn cycles from interwoven
  coroutines, setting Knuth's simulated coroutines side by side with an
  `iter.Pull` version.
* [commafree-eastman](commafree-eastman) — Eastman's 1965 algorithm for
  constructing comma-free codes.
* [dragon-calc](dragon-calc) — An interactive calculator for Dekking's
  generalized dragon curves and tile computations.
* [enigmatic-puzzle](enigmatic-puzzle) — Cracks the 125-letter enigmatic
  ciphertext of TAOCP 7.2.2.8.
* [floyd](floyd) — Floyd's problem of splitting √1…√50 into two nearly equal
  parts.
* [grayspan](grayspan) — Lists all spanning trees of a graph so that
  neighbors differ by a single edge.
* [grayspspan](grayspspan) — Combines `grayspan` and `spspan` to list spanning
  trees in Gray order in O(m+n+t) time.
* [hopcroft-karp](hopcroft-karp) — Finds a maximum matching in a bipartite
  graph with the Hopcroft–Karp algorithm.
* [hyperbolic](hyperbolic) — Computes the tiling of the hyperbolic plane by
  36°-45°-90° triangles.
* [infty-queens](infty-queens) — Computes the sequence obtained by greedily
  placing queens on an infinite chessboard (OEIS A065188).
* [koda-ruskey](koda-ruskey) — Generates all *ideals of a forest poset* in
  Gray-code order.
* [li-ruskey](li-ruskey) — Lists the 0/1 labelings that respect the
  constraints of a digraph along a Gray path.
* [matula](matula) — Decides with Matula's algorithm whether a free tree is
  isomorphic to a subtree of another free tree.
* [nqueens-somers](nqueens-somers) — Explains Jeff Somers's technique for
  counting solutions of the N queens problem.
* [nqueens-takaken](nqueens-takaken) — Squeezes more out of N queens with
  Takaken's eight symmetries and goroutines.
* [ntt](ntt) — A guide to the fast Fourier transform and number-theoretic
  transforms.
* [othello](othello) — Plays an interactive generalized Othello for p players
  on an m×n board.
* [pairsums](pairsums) — Finds, with a Li Chao tree, the largest sum of
  pairwise products over all subarrays.
* [perec](perec) — Reconstructs Georges Perec's *Life: A User's Manual* from
  its two constraints.
* [perfect-partition-square](perfect-partition-square) — Michael Keller's
  puzzle of packing the 14 partitions of 7 into a 7×7 square.
* [perm](perm) — Floyd's random sampling algorithm.
* [pipe-organ](pipe-organ) — Counts the sounds that the pipe organ in Knuth's
  home can make, and checks the answer to TAOCP exercise 7.2.2-79.
* [polynum](polynum) — Jensen's transfer-matrix method for counting fixed
  polyominoes.
* [prime-sieve](prime-sieve) — Finds record prime gaps with a segmented sieve
  of Eratosthenes.
* [prjeuler152](prjeuler152) — Solves Project Euler problem 152 with exact
  rational arithmetic.
* [queenon-partition](queenon-partition) — Draws the partition of cells that
  Simkin used for the asymptotics of the number of n-queens solutions.
* [sliding](sliding) — A general-purpose engine for sliding block puzzles.
* [sliding-ui](sliding-ui) — Gives the `sliding` engine a browser front end:
  draw puzzles, watch animated solutions, and play by hand.
* [spiders](spiders) — Solves the problem of `koda-ruskey` and `li-ruskey`
  from the other side, closing the trilogy.
* [spgraph](spgraph) — Turns `spspan`'s series-parallel expressions into SGB
  graph files so they can be compared with `grayspan`.
* [spspan](spspan) — Lists all spanning trees of a series-parallel graph so
  that neighbors differ by a single edge.
* [squint](squint) — Handles lazy power series with a network of channels.
* [tarjan-strong](tarjan-strong) — Tarjan's strong components
  (Algorithm 7.4.1.2T).
* [tarjan-strong-and-weak](tarjan-strong-and-weak) — Strong components and
  Knuth's *weak components* (Algorithm 7.4.1.2W).
* [topswops](topswops) — Finds the longest-lasting decks in Conway's
  *Topswops*.
* [ulam-gibbs](ulam-gibbs) — Computes billions of Ulam numbers with Philip
  Gibbs's method.
* [wordcube](wordcube) — Builds symmetric 5×5×5 word cubes from five-letter
  words.
* [ziptree](ziptree) — Tarjan, Levy, and Timmel's zip trees.
