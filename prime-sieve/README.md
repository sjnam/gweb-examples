# prime-sieve

Runs a segmented sieve of Eratosthenes that stores only the odd numbers as bits,
looking for record prime gaps of 256 or more.

- Document: [prime-sieve.gw](prime-sieve.gw)
- Based on: Knuth's 2017 CWEB program
- Figures: one MetaPost figure

## Method

- A gap is examined in detail only if an all-ones 64-bit word lies between two
  primes.
- Primes less than 32 are stamped by rotating a bit pattern for each word.

## Differences from the original

- The gap logic at segment boundaries, which Knuth was unsure about, proved
  correct when tested with segments as small as 128.
- Two defects in the command-line checks are fixed: s₀² overflowing 64 bits and
  rejecting starting points that are multiples of 2³², and division by zero plus
  out-of-bounds reads for negative t.
- The binary logarithm table was replaced by the `math/bits` package.

## Verification

- The original agreed with a Python segmented sieve in 1197 cases.
- This version is byte-for-byte identical to the original in 621 cases, apart
  from the two fixed ones.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make prime-sieve  # prime-sieve/prime-sieve.go + prime-sieve/prime-sieve.pdf
make clean        # remove intermediate files of every example
```
