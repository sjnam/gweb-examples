# hopcroft-karp

Finds a maximum matching of a bipartite graph in O((t+n)·sqrt(m)). Instead of
augmenting one path per round, each round finds a maximal set of vertex-disjoint
*shortest* augmenting paths at once.

- Document: [hopcroft-karp.gw](hopcroft-karp.gw)
- Based on: Knuth's CWEB program
- Figures: three MetaPost figures
- Read next: [matula](../matula/) (its inner loop is a bipartite matching)

## The proofs

Half of the document is proofs.

1. Berge's lemma follows from the fact that the symmetric difference of two
   matchings splits into cycles and paths.
2. An augmentation removes one component without creating a shorter one, so the
   path length strictly increases.
3. After r rounds the matching is already r/(r+1) of optimal, so the number of
   rounds is bounded by 2·sqrt(s).

## Differences from the original

Knuth's `goto enter_level` and `goto advance` became a single loop in which
`continue` means advance. Two things were added to the original.

- **The definition of level.** Knuth defines the level of a path of length 2k-1
  as k, yet prints `final_level`, which is one less (and later discusses it). The
  port picks one definition and says so.
- **A Kőnig certificate.** The last, failed breadth-first search has already
  computed the set reachable by alternating paths, so the program can also output
  a minimum vertex cover of the same size as the matching. You can see with your
  own eyes that the answer is optimal.

## Verification

Checked against the C original on 1200 random cases.

- The matchings, the number of rounds, and the arcs of the dag all agree.
- Also cross-checked against a separate implementation.
- Every cover is correct and has exactly the right size.

## A faster first round

The last chapter takes up the exercise Knuth left at the end: that round 1 is
worth implementing separately for speed.

It really is. In round 1 `final_level` is always 0 and the depth-first search
never descends, so the whole round takes a long detour, writing a dag of t arcs
and immediately reading it back, just to build a greedy maximal matching.

Replacing it with eight lines of greedy matching gives this:

- Round 1 becomes about 4× faster (from 69% of the running time to 41%).
- The whole matching becomes 1.6–2.3× faster.
- But the starting matching changes, so in about one case in five the number of
  rounds shifts one way or the other.

So it sits behind a flag, and the default reproduces Knuth's output exactly.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make hopcroft-karp  # hopcroft-karp/hopcroft-karp.go + hopcroft-karp/hopcroft-karp.pdf
make clean          # remove intermediate files of every example
```
