# wordcube

How many **symmetric 5×5×5 word cubes** can be built from the 5757 five-letter
words of the Stanford GraphBase? A fully symmetric cube reads the same words
along each of its three axes.

The answer is 83,576 (75,130 if all fifteen words must be distinct).

- Document: [wordcube.gw](wordcube.gw), a literate essay in English
- Data: [sgb-words.txt](sgb-words.txt) (another word file can be given as a
  command-line argument)
- Figures: a MetaPost figure

## Method

- A tidy backtrack fills the fifteen lines in row-major order. For each new word
  the letters already placed form a prefix, so a dictionary lookup does the rest.
- The default program adds *exclusion* (forward checking). Each time a word is
  placed, it checks whether the lines not yet filled can still be completed from
  the dictionary, pruning the search from 4.6 billion nodes to 98 million (about
  1 minute 30 seconds run sequentially).

## Change file

[wordcube-par.ch](wordcube-par.ch) splits off a parallel build with goroutines.
The independent choices of the first word are spread over workers, giving the
same answer in about 13 seconds on 10 cores.

## Building

Run from the repository root; the rules are in [../Makefile](../Makefile).

```sh
make wordcube      # wordcube/wordcube.go + wordcube/wordcube.pdf
make wordcube-par  # wordcube-par.ch variant -> wordcube/wordcube-par/
make clean         # remove intermediate files of every example
```
