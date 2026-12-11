# matula

Is a free tree *S* isomorphic to a subtree of a free tree *T*? Subgraph
isomorphism is NP-complete in general (clique and Hamiltonian path are special
cases), but for trees David Matula's 1978 algorithm settles it in
O(mn·sqrt(maximum internal degree)).

- Document: [matula.gw](matula.gw)
- Based on: Knuth's CWEB program and three change files
- Figures: three MetaPost figures
- Read first: [hopcroft-karp](../hopcroft-karp/)

## Method

The reason to read this right after
[hopcroft-karp.gw](../hopcroft-karp/hopcroft-karp.gw) is that its inner loop is a
bipartite matching. Knuth wrote that he stole the matching code from
HOPCROFT-KARP, which we had just ported.

- Node p of S embeds at v of T exactly when the children of p can be matched to
  distinct neighbors of v.
- Matula's insight is that the s+1 versions of that subproblem (depending on
  which neighbor plays the parent) collapse into one, saving a factor of n.
- The climax is Matula's Theorem 3.4: the girls that can be freed from a perfect
  matching are exactly those left in the breadth-first queue when HK stops, so
  the answer is already sitting in the dag.

## Matching the mems

Knuth's mem counts are instrumented, and the port reproduces them exactly: in his
own example 1917+14760, and on 1100 random pairs of trees the answers, the
printed embeddings, and the mem counts all agree.

Getting there took some care.

- C's comma operator becomes a leading `mems++`, or a multiple assignment such as
  `mems, k = mems+1, next[k]`.
- An `o` inside `&&` is charged to only one of the two conditions. Missing that
  once produced 119 phantom mems.

## Defects in the original

The version ported here also had real defects.

- The array `thresh` is declared with maxn entries, but is read at index maxn
  when the maximum degree of T is 61.
- The loop that fills it stops short of the entries solve() needs whenever the
  maximum degree of T reaches the number of nodes of S.

This went unnoticed only because the adjacent word happened to hold 0. Plant a
value there and the old code answers 62 where 61 is correct.

Knuth fixed the file on 2026-08-21, while this was being written, and touched
exactly those two places. The array grew by one entry as it does here, and the
missing entries are filled by another method of the same cost, so the mem counts
now agree with his on every input tested.

## Change files

Knuth keeps three change files next to his program, and all three are ported
here.

### [matula-big.ch](matula-big.ch)

Replaces the parent-pointer strings on the command line with *rectree* files,
raising maxn from 62 to 2000. That format does not promise that the root of S is
a leaf, so S is re-rooted and renumbered internally, and the user gets back his
own numbering.

### [matula-big-planted.ch](matula-big-planted.ch)

Takes only T and grows S from it by deleting d random leaves. It uses SGB's
`gb_flip` through [go-sgb](https://github.com/sjnam/go-sgb), so with the same
seed it deletes the same leaves as Knuth's C. Then S is certainly a subtree, and
the question becomes how fast the algorithm finds it.

The prose of this version also records a defect it inherits intact. When the root
itself is deleted, a `child` pointer that has not been updated yet can point to a
node already deleted, and then both programs stop with "I'm confused!". When
deleting 124 of 127 nodes, this happens for 134 of 200 seeds.

Both of these versions agree with Knuth's C down to the mems: 3221+14939 and
5750+36561 in his examples, and on 660 random pairs of trees and 500 random trees
the answers, exit codes, and mem counts all agree.

### [matula-exhaustive.ch](matula-exhaustive.ch)

Replaces the two trees on the command line with two *sizes* and runs over every
pair of a free tree with *m* nodes and a free tree with *n* nodes. So maxn drops
from 62 to 16.

The fun part is getting each free tree exactly once.

- A trie built from the canonical level sequences of oriented forests (TAOCP
  exercise 7.2.1.6–90) gives the centered trees.
- Pairs of half-size forests give the bicentered trees.
- Knuth uses that machinery twice, once for S and once for T; here it is a single
  `family` type with `first`/`next`/`nth`. Thanks to that, his two
  `make_?string` routines merge into one as well.

For each pair it reports Welford's mean and variance of the mems, the hardest
pair, and the trees that embed most and least often.

Checked against C on all 79 pairs (m, n) whose product of tree counts is at most
200000; the output, exit codes, and mems agree. For example, m = n = 8 gives
2407+426125.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make matula              # matula/matula.go + matula/matula.pdf
make matula-big          # matula-big.ch variant -> matula/matula-big/
make matula-big-planted  # matula-big-planted.ch variant -> matula/matula-big-planted/
make matula-exhaustive   # matula-exhaustive.ch variant -> matula/matula-exhaustive/
make clean               # remove intermediate files of every example
```
