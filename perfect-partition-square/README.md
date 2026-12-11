# perfect-partition-square

Takes up Michael Keller's puzzle: place seven 7s, …, seven 1s in a 7×7 square
so that its 14 rows and columns show all 14 partitions of 7 into two or more
parts.

- Document: [perfect-partition-square.gw](perfect-partition-square.gw)
- Based on: Knuth's CWEB program (version of 28 October 2026)

## The original's defect and its fix

Doubting that solutions exist, Knuth wrote a brute-force search "as fast as I
could" and reported 30885 of them.

The first port, of the 2024 version, ran into a defect that changes the answer.
The inner loop's limit `1<<(7*l-m)` shifts a 32-bit `int` by as much as 42, which
is undefined behavior in C; on real machines it shifts by 42 mod 32 = 10. So
almost none of the placements of the remaining digits are even tried.

Counted correctly, this square has **16,492,083** solutions, and Knuth had
counted 0.19% of them. After this was reported, Knuth fixed it with `long long`
in the version of 28 October 2026 and added a footnote to the preface ("I should
have spent more time debugging!"). The port follows that version.

## Performance

The search takes 57 core-hours. The 1716 subproblems are handed out to
goroutines and each one's solutions are collected, so the printing order stays
exactly the same as Knuth's (6 hours 26 minutes wall-clock).

Knuth's own random-probe estimate, which sizes the job in advance, came in 21%
low.

## Verification

- Checked three ways against the 2024 version.
- Against the 2026 version, on 67 randomly chosen subproblems, the 9461 printed
  solutions and the progress reports are byte-for-byte identical.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
# perfect-partition-square/perfect-partition-square.go + .pdf
make perfect-partition-square
make clean  # remove intermediate files of every example
```
