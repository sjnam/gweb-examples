# squint

Treats lazy power series as a network of channels driven by demand, following
McIlroy's *Squinting at Power Series*.

- Document: [squint.gw](squint.gw)
- Package: the library `squint` (there is no `main`). The test file
  `squint_test.go` is generated alongside; run it with `go test`.

## Operations covered

- Sum, product, composition
- Reciprocal, functional inverse
- Differential equations (such as `exp`)

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make squint  # squint/squint.go + squint/squint_test.go + squint/squint.pdf
make clean   # remove intermediate files of every example
```
