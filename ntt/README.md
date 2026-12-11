# ntt

A friendly guide to the **fast Fourier transform** and its integer cousin, the
**number-theoretic transform**. The program it builds toward solves Library
Checker's *Convolution (mod 998244353)*, that is, polynomial multiplication in
O(n log n).

- Document: [ntt.gw](ntt.gw), in English (the only English document here)
- Figures: three MetaPost figures

## What it covers

- The detour of evaluation, multiplication, and interpolation
- Why squaring folds the roots of unity and halves the problem
- Bit reversal and the butterfly network
- The inverse transform
- What the NTT really asks of the ring (and why 998244353 = 119·2²³+1)
- The surprising history from Gauss (1805) to Harvey and van der Hoeven (2021)

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make ntt    # ntt/ntt.go + ntt/ntt.pdf
make clean  # remove intermediate files of every example
```
