# perm

Uses **Floyd's random sampling algorithm** (from Bentley's *More Programming
Pearls*) to draw M distinct integers from 1…N uniformly in O(M). Every subset is
equally likely, and there are none of the collision retries a naive method
suffers.

- Document: [perm.gw](perm.gw)
- Package: the library `perm` (there is no `main`)

## Contents

A literate essay in Korean that builds a small `perm` library (and a
channel-based generator). It comes with a generous test suite `@(perm_test.go@>`
covering properties, reproducibility, distribution, and benchmarks; run it with
`go test`.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make perm   # perm/perm.go + perm/perm_test.go + perm/perm.pdf
make clean  # remove intermediate files of every example
```
