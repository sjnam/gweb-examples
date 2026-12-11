# back-20q

Solves Don Woods's *Twenty Questions*: twenty multiple-choice questions, every
one of which is about the answer sheet it is printed on ("The first question
whose answer is A is…", "The maximum score achievable on this test is…").

- Document: [back-20q.gw](back-20q.gw), in English
- Based on: Knuth's CWEB program and two change files
- Figures: three MetaPost figures

## Method

Backtracking over five-bit candidate sets. Each question is split into the part
that can be judged on the spot and the part that can only be known once all
twenty letters are fixed, and a single forced letter propagates through the
neighboring questions in a chain.

The document quotes all twenty questions (try solving them yourself before
reading on) and turns each question into code in its own section.

## Defects fixed in the original

Two mistakes in the published CWEB were found and fixed.

- An unreachable line meant that question 18 could never be wrong.
- An inverted test meant that question 15 could be marked wrong when it was
  actually right.

Because of these the original lost 14 correct answer sheets and gained 5 wrong
ones. The answer to the puzzle itself is unchanged: the maximum score is 19, and
exactly one answer sheet reaches it while getting question 20 right.

## Verification

- Checked against the fixed original on all 211 falsity patterns.
- Checked against an independent grader written from the English statement.
- Checked against twelve different search orders.

## Change files

Knuth's two change files were ported as GWEB change files too.

- [back-20q-backmod9,15.ch](back-20q-backmod9,15.ch)
- [back-20q-backmod9,15-indet.ch](back-20q-backmod9,15-indet.ch)

Each rewrites a question or two and reports its own answers. The first one hints
at where the question 15 defect came from: with its wording the five choices line
up neatly and the troublesome case disappears.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make back-20q                    # back-20q/back-20q.go + back-20q/back-20q.pdf
make back-20q-backmod9,15        # back-20q-backmod9,15.ch variant -> back-20q/back-20q-backmod9_15/
make back-20q-backmod9,15-indet  # back-20q-backmod9,15-indet.ch variant -> back-20q/back-20q-backmod9_15-indet/
make clean                       # remove intermediate files of every example
```
