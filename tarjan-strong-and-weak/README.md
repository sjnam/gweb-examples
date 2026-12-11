# tarjan-strong-and-weak

Revisits Algorithm 7.4.1.2T, this time alongside **Algorithm 7.4.1.2W**.

- Document: [tarjan-strong-and-weak.gw](tarjan-strong-and-weak.gw)
- Based on: Knuth's CWEB program
- Requires: [go-sgb](https://github.com/sjnam/go-sgb)
- Figures: two MetaPost figures. Shares the helper `tarjan-strong.mp` with
  [tarjan-strong](../tarjan-strong/).
- Read first: [tarjan-strong](../tarjan-strong/)

## What a weak component is

Knuth's *weak components* are not the usual weakly connected components. A
digraph with no arcs has **one**, and a path of *k* vertices has ***k***. The
usual kind he calls *undirected components*.

- Weak equivalence is the transitive closure of "mutually reachable or
  **mutually unreachable**" (Graham, Knuth, and Motzkin, 1972).
- On the condensation it is exactly the connectivity of the *incomparability*
  graph.
- That is, a block of the finest ordinal decomposition `P₁ ⊕ P₂ ⊕ ⋯ ⊕ Pₘ` of
  the reachability poset, which Knuth's index calls the series decomposition of a
  poset.

The definition was reverse-engineered from the program, checked by brute force on
2500 digraphs with 1 to 20 weak components, and confirmed with prefascicle 12a.

## Method

That point of view makes the algorithm readable. The blocks are contiguous runs
in the order in which Tarjan emits components, so W only has to ask whether a cut
falls right above the newest component. Concretely, it asks whether all the
*sources* of the block above have been matched, walking a list of sources that
Tarjan's HIT/WHIT lazy deletion keeps exactly up to date.

## Differences from the original

Where C has to allocate n+1 shadow vertices to scrape together five more utility
fields, Go's record simply gives names to all nine.

## Verification

The output and mems are byte-for-byte identical to the C original. It was checked
on SGB's Roget graph and 2230 random digraphs, together with chains, transitive
tournaments, and layered graphs built to exercise W's merge loop and the
path-compressed `src` walk.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
# tarjan-strong-and-weak/tarjan-strong-and-weak.go + .pdf
make tarjan-strong-and-weak
make clean  # remove intermediate files of every example
```
