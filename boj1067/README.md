# boj1067

Solves Baekjoon Online Judge [problem 1067, "Shift"](https://www.acmicpc.net/problem/1067).
Two sequences of length N ≤ 60000 are rotated against each other to maximize the
sum of products S. The program computes the circular cross-correlation with an
NTT in O(N log N).

- Document: [boj1067.gw](boj1067.gw)
- Figures: two MetaPost figures
- Tests: the problem's three sample inputs, a brute-force comparison on random
  inputs, and the largest input

## Method

- Why it suffices to rotate only one of the sequences
- Reversing while keeping x₀ in place, which turns the correlation into a
  circular convolution
- Folding a linear convolution of length 2ⁿ by N to get the circular convolution
  (S_k = c_k + c_{k+N})
- Why arithmetic modulo 998244353 is exact here: every answer is smaller than
  the modulus
- The NTT code comes from the [ntt](../ntt) example

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make boj1067  # boj1067/boj1067.go + boj1067/boj1067_test.go + boj1067/boj1067.pdf
go test ./boj1067
make clean    # remove intermediate files of every example
```
