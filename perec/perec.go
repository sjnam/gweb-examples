//line perec/perec.gw:129
package main

import (
	"bufio"
	"fmt"
	"log"
	"os"

	"github.com/sjnam/go-sgb/gbbasic"
)

//line perec/perec.gw:156
type cell struct{ x, y int }

var tour = []cell{
	{6, 6}, {8, 7}, {10, 6}, {8, 5}, {10, 4}, {9, 2}, {7, 1}, {8, 3}, {6, 2}, {4, 1},
	{2, 2}, {1, 4}, {3, 5}, {4, 3}, {3, 1}, {5, 2}, {6, 4}, {4, 5}, {5, 7}, {3, 8},
	{4, 10}, {6, 9}, {4, 8}, {2, 9}, {1, 7}, {3, 6}, {5, 5}, {7, 4}, {8, 6}, {10, 5},
	{9, 7}, {10, 9}, {8, 10}, {7, 8}, {5, 9}, {6, 7}, {8, 8}, {7, 10}, {9, 9}, {10, 7},
	{9, 5}, {7, 6}, {8, 4}, {10, 3}, {9, 1}, {7, 2}, {5, 3}, {6, 1}, {7, 3}, {9, 4},
	{10, 2}, {8, 1}, {9, 3}, {10, 1}, {8, 2}, {6, 3}, {5, 1}, {3, 2}, {1, 1}, {2, 3},
	{1, 5}, {2, 7}, {1, 9}, {3, 10}, {2, 8}, {3, 9}, {5, 10}, {6, 8}, {4, 7}, {2, 6},
	{1, 8}, {2, 10}, {4, 9}, {6, 10}, {8, 9}, {10, 10}, {9, 8}, {7, 7}, {6, 5}, {4, 6},
	{3, 4}, {4, 2}, {2, 1}, {1, 3}, {2, 5}, {4, 4}, {5, 6}, {3, 7}, {5, 8}, {7, 9},
	{9, 10}, {10, 8}, {9, 6}, {7, 5}, {5, 4}, {3, 3}, {1, 2}, {2, 4}, {1, 6},
}

//line perec/perec.gw:201
func name(c cell) string { return fmt.Sprintf("%d.%d", c.y-1, c.x-1) }

//line perec/perec.gw:285
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

//line perec/perec.gw:565
var square = [10][10][2]int{
	{{4, 0}, {2, 1}, {5, 2}, {1, 3}, {3, 4}, {6, 5}, {9, 6}, {0, 7}, {7, 8}, {8, 9}},
	{{3, 3}, {7, 9}, {8, 8}, {0, 4}, {6, 6}, {9, 1}, {2, 5}, {1, 2}, {4, 7}, {5, 0}},
	{{0, 1}, {9, 5}, {6, 3}, {7, 0}, {4, 8}, {1, 9}, {3, 2}, {5, 4}, {8, 6}, {2, 7}},
	{{7, 6}, {3, 7}, {9, 4}, {8, 2}, {0, 9}, {2, 8}, {1, 1}, {6, 0}, {5, 3}, {4, 5}},
	{{2, 4}, {1, 8}, {7, 1}, {6, 7}, {8, 5}, {3, 0}, {5, 9}, {4, 6}, {0, 2}, {9, 3}},
	{{5, 8}, {8, 0}, {0, 5}, {3, 9}, {9, 7}, {7, 2}, {4, 4}, {2, 3}, {6, 1}, {1, 6}},
	{{8, 7}, {4, 2}, {2, 0}, {5, 5}, {7, 3}, {0, 6}, {6, 8}, {9, 9}, {1, 4}, {3, 1}},
	{{1, 5}, {0, 3}, {4, 9}, {2, 6}, {5, 1}, {8, 4}, {7, 7}, {3, 8}, {9, 0}, {6, 2}},
	{{9, 2}, {6, 4}, {3, 6}, {4, 1}, {1, 0}, {5, 7}, {8, 3}, {7, 5}, {2, 9}, {0, 8}},
	{{6, 9}, {5, 6}, {1, 7}, {9, 8}, {2, 2}, {4, 3}, {0, 0}, {8, 1}, {3, 5}, {7, 4}},
}

//line perec/perec.gw:142
func main() {

//line perec/perec.gw:178
	g, err := gbbasic.Board(10, 10, 0, 0, 5, 0, false)
	if err != nil {
		log.Fatalf("could not build the knight board: %v", err)
	}

//line perec/perec.gw:144

//line perec/perec.gw:190
	adj := make(map[[2]string]bool)
	for v := range g.AllVertices() {
		for a := range v.AllArcs() {
			adj[[2]string{v.Name, a.Tip.Name}] = true
		}
	}

//line perec/perec.gw:145
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

//line perec/perec.gw:209
	fmt.Fprint(out, "PEREC: the knight's tour of Life: A User's Manual\n\n")
	fmt.Fprintf(out, "  The board's official name is\n  %s\n", g.ID)
	fmt.Fprintf(out, "  and it has %d vertices and %d arcs.\n\n", g.N, g.M)

//line perec/perec.gw:222
	chapterAt := make(map[string]int)
	var breaks [][2]int // (earlier chapter, later chapter) of a link between non-neighbors
	var repeats int
	for k, c := range tour {
		if _, seen := chapterAt[name(c)]; seen {
			repeats++
		}
		chapterAt[name(c)] = k + 1
		if k > 0 && !adj[[2]string{name(tour[k-1]), name(c)}] {
			breaks = append(breaks, [2]int{k, k + 1})
		}
	}

//line perec/perec.gw:239
	var missing []cell
	for y := 1; y <= 10; y++ {
		for x := 1; x <= 10; x++ {
			if _, seen := chapterAt[name(cell{x, y})]; !seen {
				missing = append(missing, cell{x, y})
			}
		}
	}

//line perec/perec.gw:252
	fmt.Fprint(out, "  Chapter grid (top left is (1,1), the top row is the attic):\n\n")
	for y := 1; y <= 10; y++ {
		fmt.Fprint(out, "   ")
		for x := 1; x <= 10; x++ {
			if ch, seen := chapterAt[name(cell{x, y})]; seen {
				fmt.Fprintf(out, " %3d", ch)
			} else {
				fmt.Fprint(out, " ...")
			}
		}
		fmt.Fprint(out, "\n")
	}
	fmt.Fprint(out, "\n")

//line perec/perec.gw:271
	fmt.Fprintf(out, "  chapters: %d, squares stepped on twice: %d\n", len(tour), repeats)
	for _, m := range missing {
		fmt.Fprintf(out, "  unvisited square: (%d,%d)  <- the clinamen\n", m.x, m.y)
	}
	for _, b := range breaks {
		p, q := tour[b[0]-1], tour[b[1]-1]
		dx, dy := abs(p.x-q.x), abs(p.y-q.y)
		fmt.Fprintf(out,
			"  non-knight move: chapter %d (%d,%d) -> chapter %d (%d,%d), step (%d,%d)\n",
			b[0], p.x, p.y, b[1], q.x, q.y, dx, dy)
	}

//line perec/perec.gw:148

//line perec/perec.gw:344
	fmt.Fprint(out, "\nPEREC: a truly complete knight's tour (Warnsdorf)\n\n")

//line perec/perec.gw:350
	rev := make(map[string]cell)
	for y := 1; y <= 10; y++ {
		for x := 1; x <= 10; x++ {
			rev[name(cell{x, y})] = cell{x, y}
		}
	}
	nbr := make(map[cell][]cell)
	for v := range g.AllVertices() {
		for a := range v.AllArcs() {
			nbr[rev[v.Name]] = append(nbr[rev[v.Name]], rev[a.Tip.Name])
		}
	}

//line perec/perec.gw:369
	start := cell{6, 6}
	walked := map[cell]bool{start: true}
	full := []cell{start}
	for len(full) < 100 {
		cur := full[len(full)-1]
		next, fewest, found := cell{}, 99, false
		for _, n := range nbr[cur] {
			if walked[n] {
				continue
			}

//line perec/perec.gw:394
			onward := 0
			for _, m := range nbr[n] {
				if !walked[m] {
					onward++
				}
			}

//line perec/perec.gw:380
			if onward < fewest {
				fewest, next, found = onward, n, true
			}
		}
		if !found {
			break
		}
		walked[next] = true
		full = append(full, next)
	}

//line perec/perec.gw:407
	grid := make(map[cell]int)
	var flaws int
	for k, c := range full {
		grid[c] = k + 1
		if k > 0 && !adj[[2]string{name(full[k-1]), name(c)}] {
			flaws++
		}
	}

//line perec/perec.gw:422
	fmt.Fprint(out, "  Step grid (top left is (1,1), the top row is the attic):\n\n")
	for y := 1; y <= 10; y++ {
		fmt.Fprint(out, "   ")
		for x := 1; x <= 10; x++ {
			fmt.Fprintf(out, " %3d", grid[cell{x, y}])
		}
		fmt.Fprint(out, "\n")
	}
	fmt.Fprint(out, "\n")

//line perec/perec.gw:416
	fmt.Fprintf(out, "  squares visited: %d, non-knight moves: %d\n", len(full), flaws)
	if len(full) == 100 && flaws == 0 {
		fmt.Fprint(out, "  => a flawless knight's tour through all 100 squares (no clinamen).\n")
	}

//line perec/perec.gw:149

//line perec/perec.gw:648
	fmt.Fprint(out, "\nPEREC: a Graeco-Latin square of order 10\n\n")

//line perec/perec.gw:658
	latinA, latinB := true, true
	for i := 0; i < 10; i++ {
		var rA, cA, rB, cB int
		for j := 0; j < 10; j++ {
			rA |= 1 << square[i][j][0]
			cA |= 1 << square[j][i][0]
			rB |= 1 << square[i][j][1]
			cB |= 1 << square[j][i][1]
		}
		if rA != 1023 || cA != 1023 {
			latinA = false
		}
		if rB != 1023 || cB != 1023 {
			latinB = false
		}
	}
	seen := make(map[[2]int]bool)
	for i := 0; i < 10; i++ {
		for j := 0; j < 10; j++ {
			seen[square[i][j]] = true
		}
	}
	fmt.Fprintf(out, "  Are both components Latin squares?  A: %v, B: %v\n", latinA, latinB)
	fmt.Fprintf(out, "  Are all 100 pairs different (orthogonal)?  %v (%d distinct pairs)\n",
		len(seen) == 100, len(seen))
	if latinA && latinB && len(seen) == 100 {
		fmt.Fprint(out, "  => here is the square of order 10 that Euler said could not exist.\n\n")
	}

//line perec/perec.gw:691
	fmt.Fprint(out, "  The square (two components ab in each cell):\n\n")
	for i := 0; i < 10; i++ {
		fmt.Fprint(out, "   ")
		for j := 0; j < 10; j++ {
			fmt.Fprintf(out, " %d%d", square[i][j][0], square[i][j][1])
		}
		fmt.Fprint(out, "\n")
	}
	fmt.Fprint(out, "\n")

//line perec/perec.gw:713
	animals := [10]string{"cat", "dog", "horse", "fox", "bear", "deer", "rabbit", "wolf", "hawk", "mouse"}
	colours := [10]string{"red", "orange", "yellow", "green", "blue", "indigo", "violet", "black", "white", "grey"}
	fmt.Fprint(out, "  One pair (animal, colour) assigned to chapters (the first eight):\n\n")
	used := make(map[[2]int]bool)
	for k, c := range tour {
		p := square[c.y-1][c.x-1]
		used[p] = true
		if k < 8 {
			fmt.Fprintf(out, "  chapter %2d (%d,%d): %s, %s\n",
				k+1, c.x, c.y, animals[p[0]], colours[p[1]])
		}
	}

//line perec/perec.gw:732
	fmt.Fprintf(out, "\n  combinations used: %d (out of 100)\n", len(used))
	q := square[9][0] // |square[10-1][1-1]|, the clinamen square $(1,10)$
	fmt.Fprintf(out, "  missing combination: %s, %s  <- the share of the clinamen square (1,10)\n",
		animals[q[0]], colours[q[1]])

//line perec/perec.gw:150
}
