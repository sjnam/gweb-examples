# ziptree

Tarjan, Levy, and Timmel's **zip trees**: random binary search trees kept in
max-heap order by geometrically distributed random *ranks* (ties favor the
smaller key), updated by *unzipping and zipping* the search path instead of by
rotations.

- Document: [ziptree.gw](ziptree.gw), in English
- Package: the library `ziptree` (there is no `main`)

## Three representations

After implementing the paper's recursive insert, zip, and delete as a library,
the document derives two memory-saving variants.

- **Arena**: index-based, one-byte ranks, a free list. It halves the node size
  and cuts the allocations of a million-node build from about a million to about
  40.
- **Pseudorandom ranks**: drops the rank field altogether (ranks are computed
  from the keys).

## Tests

The test file `@(ziptree_test.go@>`, run with `go test`:

- reproduces Figure 1 of the paper exactly,
- cross-checks the three representations,
- fuzzes the BST and heap invariants,
- benchmarks allocations.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make ziptree  # ziptree/ziptree.go + ziptree/ziptree_test.go + ziptree/ziptree.pdf
make clean    # remove intermediate files of every example
```
