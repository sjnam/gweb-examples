# tarjan-strong

**Tarjan's strong components.** A single depth-first search finds every strong
component and also produces a certificate.

- Document: [tarjan-strong.gw](tarjan-strong.gw)
- Based on: Knuth's CWEB `tarjan-strong.w` (Algorithm 7.4.1.2T of the
  forthcoming prefascicle 12a)
- Requires: [go-sgb](https://github.com/sjnam/go-sgb)
- Figures: three MetaPost figures. The helper [tarjan-strong.mp](tarjan-strong.mp)
  is shared with [tarjan-strong-and-weak](../tarjan-strong-and-weak/).
- Read next: [tarjan-strong-and-weak](../tarjan-strong-and-weak/)

## The certificate

- `tree` and `inner` arcs that witness the strong connectivity of each component
- One `link` for each arc of the condensation

## Knuth's wrong rule

Knuth's own notes record a rule he first got wrong: dropping the parent's inner
arc when a tree child ties on LOW. This document builds that wrong version and
runs it on his five-arc counterexample to reproduce the failure.

## Knuth's LOW is not lowlink

LOW here is the Eve–Kurki-Suonio version, which the fascicle defines with
*downhill paths* and the *maturity* of arcs, not Tarjan's 1972 lowlink.

- A non-tree arc `v→u` contributes LOW(u), not PRE(u).
- So "equal LOW implies the same component" is false (it failed on 168 of 500
  random digraphs).
- That is why the pop test is `≥`.

## Differences from the original

The port replaces C's `low`/`rep` union with the encoding fixed by *the book*
(`SENT + v′` in a single field). That makes the mem counts agree and lets the
original's pointer-address check `exit(-666)` go away.

## Verification

The output and mems are byte-for-byte identical to the C original.

- Checked on SGB's Roget graph (1022 vertices, 77 components) and 1615 random
  digraphs.
- The certificates were checked separately for meaning on another 1500.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make tarjan-strong  # tarjan-strong/tarjan-strong.go + tarjan-strong/tarjan-strong.pdf
make clean          # remove intermediate files of every example
```
