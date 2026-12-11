# canonize-bidigraph

Computes a canonical form of a bidirected graph (a graph whose edges carry a
direction sign `<` or `>` at each end). It *flips* some vertices so that the
string of four-bit codes on and above the diagonal of the adjacency matrix is
lexicographically largest.

- Document: [canonize-bidigraph.gw](canonize-bidigraph.gw)
- Based on: Knuth's CWEB program (version of 31 October 2026)
- Requires: [go-sgb](https://github.com/sjnam/go-sgb) (reads and writes graphs
  with `gbsave`)
- Figures: one MetaPost figure

Knuth's big `switch`, which picks a branch from a five-bit pattern, is worked
out case by case, along with its history.

## Relation to the original

1. Four defects were found in the January version and reported.
2. Knuth took them up and rewrote the algorithm as a union-find that remembers
   pairs (version of 28 October).
3. Comparing that version with exhaustive search turned up one more defect: `j`
   and `k` swapped in the two lines that compute `c10` and `c01`. It was
   reported too.
4. It was fixed in the version of the 31st, which is the one ported here.

## Verification

- On 2100 graphs the standard error, exit status, and saved graph are
  byte-for-byte identical to the untouched version of the 31st.
- On every graph with two or three vertices the output equals the
  lexicographic maximum found by exhaustive search.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make canonize-bidigraph  # canonize-bidigraph/canonize-bidigraph.go + canonize-bidigraph/canonize-bidigraph.pdf
make clean               # remove intermediate files of every example
```
