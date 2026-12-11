# sliding/ui

A small web server that gives Knuth's sliding block puzzle engine
[sliding](..) a browser front end.

- Document: [sliding-ui.gw](sliding-ui.gw)
- Browser side: [web/](web) (`index.html`, `style.css`, `app.js`)
- Engine: [sliding](..), one level up, is left untouched. It is launched as a
  subprocess and driven through standard input and output.

## Usage

Build from the repository root, start the server, and open the printed address
in a browser.

```sh
make sliding sliding-ui   # builds both the engine and the server
go run ./sliding/ui            # builds the engine in a temporary directory
# http://localhost:8080/
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `-addr` | `localhost:8080` | address to listen on |
| `-engine` | (empty) | engine executable; if empty, it is built with `go build` |
| `-timeout` | `10m` | time allowed for one solve |
| `-jobs` | `2` | number of engines that may run at once |

## What it does

- Twelve example puzzles: Knuth's strange 5×5 puzzle, the eight puzzle and three
  variants (Loyd's trap with no solution, help from a twin, and a word game that
  turns `feed a bed` into `deadbeef`), Huarong Dao (華容道), Dad's puzzle, a
  128-move road longer than Huarong Dao, swapping two bars, the broken heart,
  reversing a train, and a ring and beads that cannot make a single move without
  superpieces
- Puzzle editor: draw the board size, blocked cells, piece patterns, and the
  starting and final positions with the mouse. It shows them in the engine's
  input format and can also read text in that format.
- Solution playback: have the engine solve with any of the six styles and watch
  the shortest solution as an animation. It also plots the number of positions at
  each distance.
- Play by hand: drag blocks or push them with the arrow keys. Moves are counted
  by the rules of the chosen style. When stuck, ask the engine for the shortest
  remaining line.

## Method

- The engine prints only positions, so the moves between positions are
  reconstructed. Candidate displacements come from the blocks that must have
  moved, and overlapping blocks are pulled in to close the moved set. This is the
  same ideal Knuth used in the "bumps" graph. Then a path fitting the style is
  found by breadth-first search.
- The browser talks JSON, and solving progress is streamed as one-line JSON
  (NDJSON).
- Cross-origin requests are blocked with `http.CrossOriginProtection`. The engine
  process is killed when Stop is pressed, when time runs out, or when the server
  exits.

The browser-side files are not generated as side outputs of the `.gw` because
`gtangle` applies `//line` directives and `gofmt` even to non-Go outputs. The
document explains the details.

## Verification

- `go test ./sliding/ui`: solves the twelve examples in all six styles and checks
  that applying the reconstructed moves in order yields each next position.
- On 400 random puzzles with many pieces of the same shape (214 solved, 507
  moves), there was no move whose path could not be found.

## Building

Run from the repository root; the rules are in [../../Makefile](../../Makefile).

```sh
make sliding-ui  # sliding/ui/sliding-ui.go + sliding-ui_test.go + sliding-ui.pdf
make clean       # remove intermediate files of every example
```
