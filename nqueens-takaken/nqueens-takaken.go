//line nqueens-takaken/nqueens-takaken.gw:77
package main

import (
	"fmt"
	"math/bits"
	"os"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

//line nqueens-takaken/nqueens-takaken.gw:136
const (
	minBoard = 1  // the smallest board
	maxBoard = 32 // the largest board
)

//line nqueens-takaken/nqueens-takaken.gw:494
type searcher struct {
	n          int              // the size of the board
	b1, b2     int              // the column of the top row's queen and its mirror position
	side, last uint64           // the outer columns, the columns blocked in the bottom row
	board      [maxBoard]uint64 // the bit of the queen placed in each row
	col, inv   [maxBoard]int    // the column of each row's queen, the row of each column's queen
	c8, c4, c2 uint64           // the numbers of representatives with orbits of size $8$, $4$, $2$
}

//line nqueens-takaken/nqueens-takaken.gw:753
type task struct {
	corner bool   // the corner side?
	b1     int    // the column of the queen of row $0$ (no corner) or row $1$ (corner)
	q      uint64 // the queen of row $1$ (no corner) or row $2$ (corner)
}

//line nqueens-takaken/nqueens-takaken.gw:154
func plural(x uint64) string {
	if x == 1 {
		return ""
	}
	return "s"
}

//line nqueens-takaken/nqueens-takaken.gw:418
func (s *searcher) compare(k int) int {
	n := s.n
	for i := 1; i < n; i++ {
		var t int // the column of the queen in row $i$ of the rotated board
		switch k {
		case 1:
			t = n - 1 - s.inv[i]
		case 2:
			t = n - 1 - s.col[n-1-i]
		default:
			t = s.inv[n-1-i]
		}
		if c := s.col[i]; c != t {
			if c < t {
				return -1
			}
			return 1
		}
	}
	return 0
}

//line nqueens-takaken/nqueens-takaken.gw:452
func (s *searcher) check() {
	n := s.n
	for y := 0; y < n; y++ {
		c := bits.TrailingZeros64(s.board[y])
		s.col[y], s.inv[c] = c, y
	}
	if s.inv[0] == s.b2 { // $\rho S$ is a candidate too
		switch s.compare(1) {
		case 1:
			return
		case 0:
			s.c2++
			return
		}
	}
	if s.col[n-1] == s.b2 { // $\rho^2S$ is a candidate too
		switch s.compare(2) {
		case 1:
			return
		case 0:
			s.c4++
			return
		}
	}
	if s.inv[n-1] == s.b1 && s.compare(3) == 1 { // $\rho^3S$ is a candidate too
		return
	}
	s.c8++
}

//line nqueens-takaken/nqueens-takaken.gw:511
func count(free, posd, negd uint64, rows int) uint64 {
	var s uint64
	f := free &^ (posd | negd) // the squares to try in this row
	if rows == 3 {
		for ; f != 0; f &= f - 1 {
			b := -f & f
			s += count2(free^b, (posd|b)<<1, (negd|b)>>1)
		}
		return s
	}
	for ; f != 0; f &= f - 1 {
		b := -f & f
		s += count(free^b, (posd|b)<<1, (negd|b)>>1, rows-1)
	}
	return s
}

//line nqueens-takaken/nqueens-takaken.gw:539
func (s *searcher) corner(y int, free, posd, negd uint64) uint64 {
	if y >= s.b1 {
		switch rows := s.n - y; rows {
		case 1:
			if free&^(posd|negd) != 0 {
				return 1
			}
			return 0
		case 2:
			return count2(free, posd, negd)
		default:
			return count(free, posd, negd, rows)
		}
	}
	var t uint64
	for f := free &^ (posd | negd | 2); f != 0; f &= f - 1 {
		b := -f & f
		t += s.corner(y+1, free^b, (posd|b)<<1, (negd|b)>>1)
	}
	return t
}

//line nqueens-takaken/nqueens-takaken.gw:594
func count2(free, posd, negd uint64) uint64 {
	x := free & -free // the lower of the empty columns
	y := free ^ x     // the higher one
	a0 := free &^ (posd | negd)
	a1 := free &^ (posd<<1 | negd>>1 | x<<1 | y>>1)
	var s uint64
	if (a0&x)|(a1&y) == free {
		s++
	}
	if (a0&y)|(a1&x) == free {
		s++
	}
	return s
}

//line nqueens-takaken/nqueens-takaken.gw:630
func (s *searcher) finish(free, posd, negd, m uint64) {
	x := free & -free
	y := free ^ x
	a0 := free &^ (posd | negd) & m
	a1 := free &^ (posd<<1 | negd>>1 | x<<1 | y>>1 | s.last)
	if (a0&x)|(a1&y) == free {
		s.board[s.n-2], s.board[s.n-1] = x, y
		s.check()
	}
	if (a0&y)|(a1&x) == free {
		s.board[s.n-2], s.board[s.n-1] = y, x
		s.check()
	}
}

//line nqueens-takaken/nqueens-takaken.gw:668
func (s *searcher) upper(y int, free, posd, negd uint64) {
	for f := free &^ (posd | negd | s.side); f != 0; f &= f - 1 {
		b := -f & f
		s.board[y] = b
		if y+1 == s.b1 {
			s.middle(y+1, free^b, (posd|b)<<1, (negd|b)>>1)
		} else {
			s.upper(y+1, free^b, (posd|b)<<1, (negd|b)>>1)
		}
	}
}

//line nqueens-takaken/nqueens-takaken.gw:685
func (s *searcher) middle(y int, free, posd, negd uint64) {
	for f := free &^ (posd | negd); f != 0; f &= f - 1 {
		b := -f & f
		s.board[y] = b
		if y+1 == s.b2 {
			s.bound(free^b, (posd|b)<<1, (negd|b)>>1)
		} else {
			s.middle(y+1, free^b, (posd|b)<<1, (negd|b)>>1)
		}
	}
}

//line nqueens-takaken/nqueens-takaken.gw:704
func (s *searcher) bound(free, posd, negd uint64) {
	used := ^free & s.side
	if used == 0 {
		return
	}
	m := ^uint64(0)
	if used != s.side {
		m = s.side &^ used
	}
	y := s.b2
	if y == s.n-2 {
		s.finish(free, posd, negd, m)
		return
	}
	for f := free &^ (posd | negd) & m; f != 0; f &= f - 1 {
		b := -f & f
		s.board[y] = b
		if y+1 == s.n-2 {
			s.finish(free^b, (posd|b)<<1, (negd|b)>>1, ^uint64(0))
		} else {
			s.below(y+1, free^b, (posd|b)<<1, (negd|b)>>1)
		}
	}
}

//line nqueens-takaken/nqueens-takaken.gw:732
func (s *searcher) below(y int, free, posd, negd uint64) {
	for f := free &^ (posd | negd); f != 0; f &= f - 1 {
		b := -f & f
		s.board[y] = b
		if y+1 == s.n-2 {
			s.finish(free^b, (posd|b)<<1, (negd|b)>>1, ^uint64(0))
		} else {
			s.below(y+1, free^b, (posd|b)<<1, (negd|b)>>1)
		}
	}
}

//line nqueens-takaken/nqueens-takaken.gw:94
func main() {
	var n, workers int // the size of the board, the number of worker goroutines

//line nqueens-takaken/nqueens-takaken.gw:112
	args := os.Args[1:]
	if len(args) < 1 || len(args) > 2 {
		fmt.Println("Usage: nqueens-takaken <width of board> [workers]")
		return
	}
	n, _ = strconv.Atoi(args[0])
	if n < minBoard || n > maxBoard {
		fmt.Printf("Width of board must be between %d and %d, inclusive.\n",
			minBoard, maxBoard)
		return
	}
	workers = runtime.NumCPU()
	if len(args) == 2 {
		workers, _ = strconv.Atoi(args[1])
	}
	if workers < 1 {
		workers = 1
	}

//line nqueens-takaken/nqueens-takaken.gw:97
	t1 := time.Now()
	var total, unique uint64 // the number of solutions, and of those distinct up to symmetry

//line nqueens-takaken/nqueens-takaken.gw:765
	if n == 1 {
		total, unique = 1, 1
	} else {
		mask := uint64(1)<<n - 1     // $N$ ones
		side := uint64(1) | 1<<(n-1) // the outer columns
		var tasks []task

//line nqueens-takaken/nqueens-takaken.gw:784
		for b1 := 1; b1 < n-1-b1; b1++ {
			q0 := uint64(1) << b1
			f := mask &^ (q0 | q0<<1 | q0>>1)
			if 1 < b1 {
				f &^= side
			}
			for ; f != 0; f &= f - 1 {
				tasks = append(tasks, task{false, b1, -f & f})
			}
		}

//line nqueens-takaken/nqueens-takaken.gw:772

//line nqueens-takaken/nqueens-takaken.gw:812
		for b1 := 2; b1 < n-1; b1++ {
			q1 := uint64(1) << b1
			f := (mask ^ 1 ^ q1) &^ ((2|q1)<<1 | q1>>1)
			if 2 < b1 {
				f &^= 2
			}
			for ; f != 0; f &= f - 1 {
				tasks = append(tasks, task{true, b1, -f & f})
			}
		}

//line nqueens-takaken/nqueens-takaken.gw:773
		var c8, c4, c2 uint64

//line nqueens-takaken/nqueens-takaken.gw:834
		var next atomic.Int64 // the last task handed out
		next.Store(-1)
		counts := make([][3]uint64, workers)
		var wg sync.WaitGroup
		for w := range counts {
			wg.Go(func() {
				s := searcher{n: n, side: side}
				for {
					k := int(next.Add(1))
					if k >= len(tasks) {
						break
					}
					t := tasks[k]
					s.b1, s.b2 = t.b1, n-1-t.b1
					if t.corner {

//line nqueens-takaken/nqueens-takaken.gw:867
						q1 := uint64(1) << t.b1
						free := mask ^ 1 ^ q1 ^ t.q
						posd := ((2|q1)<<1 | t.q) << 1
						negd := (q1>>1 | t.q) >> 1
						s.c8 += s.corner(3, free, posd, negd)

//line nqueens-takaken/nqueens-takaken.gw:850
					} else {

//line nqueens-takaken/nqueens-takaken.gw:880
						s.last = mask &^ (uint64(1)<<(s.b2+1) - uint64(1)<<s.b1)
						q0 := uint64(1) << t.b1
						s.board[0], s.board[1] = q0, t.q
						free := mask ^ q0 ^ t.q
						posd := (q0<<1 | t.q) << 1
						negd := (q0>>1 | t.q) >> 1
						switch {
						case 2 < s.b1:
							s.upper(2, free, posd, negd)
						case 2 < s.b2:
							s.middle(2, free, posd, negd)
						default:
							s.bound(free, posd, negd)
						}

//line nqueens-takaken/nqueens-takaken.gw:852
					}
				}
				counts[w] = [3]uint64{s.c8, s.c4, s.c2}
			})
		}
		wg.Wait()
		for _, c := range counts {
			c8, c4, c2 = c8+c[0], c4+c[1], c2+c[2]
		}

//line nqueens-takaken/nqueens-takaken.gw:775
		total, unique = 8*c8+4*c4+2*c2, c8+c4+c2
	}

//line nqueens-takaken/nqueens-takaken.gw:100
	t2 := time.Now()

//line nqueens-takaken/nqueens-takaken.gw:146
	fmt.Printf("For board size %d, %d solution%s found (%d up to symmetry).\n",
		n, total, plural(total), unique)
	fmt.Printf("Calculations took %.3f seconds with %d worker%s.\n",
		t2.Sub(t1).Seconds(), workers, plural(uint64(workers)))

//line nqueens-takaken/nqueens-takaken.gw:102
}
