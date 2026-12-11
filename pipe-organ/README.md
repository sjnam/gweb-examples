# pipe-organ

Takes up exercise 7.2.2-79 of TAOCP Volume 4B. The pipe organ in Knuth's home
has 812 pipes. How many different sounds can actually be made with the 144 keys
and pedals and 20 switches of its console?

- Document: [pipe-organ.gw](pipe-organ.gw), in English
- Based on: exercise 7.2.2-79 of TAOCP Volume 4B (first printing, October 2022)
  and its answer

## Two errors in the answer

Recomputing the answer from scratch showed two errors. They were reported to
Knuth on 18 November 2026.

- **Part (g):** there are 8 sounds missing exactly one pipe, not 12. Pedals
  p₂₀…p₂₃ are the only inputs that sound pipes (0, j+12) and (1, j+12), so turning
  one off drops three pipes. The correct range is therefore 12 ≤ j < 20, and Q(z)
  ends with 8z⁸¹¹ + z⁸¹².
- **Part (h):** the parentheses in h(w, z), used in the pedals' generating
  function, are misplaced. It should be A⁸B⁴ − 1, not A⁸((B)⁴ − 1). The printed
  coefficients are right; only the formula is off.

## Method

Three mutually independent computations are compared with the answer.

- Sounds missing exactly one pipe are worked out by the problem's formula on the
  whole organ, couplers included.
- Small sounds are found by listing every union of key sounds.
- All sounds are counted by dynamic programming over blocks, where a state is
  the set of switch settings still possible.

The last count is compared, setting by setting, with the answer's formulas for
G_k, S_k, and P_k, and parts (a), (e), (f) and the printed coefficients are all
checked as well. A run takes about 6 seconds.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make pipe-organ  # pipe-organ/pipe-organ.go + pipe-organ/pipe-organ.pdf
make clean       # remove intermediate files of every example
```
