//line back-20q/back-20q.gw:143
package main

import (
	"fmt"
	"os"
	"strconv"
)

//line back-20q/back-20q.gw:168
const (
	A = iota // the first option
	B
	C
	D
	E

//line back-20q/back-20q.gw:174
)

const (
	AA = 1 << A
	BB = 1 << B
	CC = 1 << C
	DD = 1 << D
	EE = 1 << E

//line back-20q/back-20q.gw:182
)

//line back-20q/back-20q.gw:189
const (
	tag       = 20          // offset of the place where tags go
	stackSize = 1000000     // size of the undo stack
	delta     = 10000000000 // report progress every this many mems
)

//line back-20q/back-20q.gw:200
var (
	mems, nodes, count uint64             // memory references, size of the search tree, sheets found
	thresh             uint64     = delta // when to give the next report
	profile            [22]uint64         // number of nodes passed at each level
	false1, false2     int                // the two numbers from the command line
	score              int                // the score of the answer sheets in this run
	falsity            [21]int            // must the answer to this question be wrong?
	believe3           bool               // can we trust question $3$?
	vbose              int                // how chatty should we be?
)

//line back-20q/back-20q.gw:355
var (
	mem      [41]int        // the state we backtrack over
	stack    [stackSize]int // for undoing changes to |mem|
	stackptr int            // how many entries the stack holds now
	frame    [21]int        // stack height at each level
)

//line back-20q/back-20q.gw:401
var (
	order        = [21]int{0, 3, 15, 20, 19, 2, 1, 17, 10, 5, 4, 16, 11, 13, 14, 7, 18, 6, 8, 12, 9}
	loguy, higuy int // the one neighboring pair allowed equal answers
	rho          = [32]int{-1, 0, 1, 0, 2, 0, 1, 0, 3, 0, 1, 0, 2, 0, 1, 0, 4,
		0, 1, 0, 2, 0, 1, 0, 3, 0, 1, 0, 2, 0, 1, 0} // the ruler function for 5-bit numbers
)

//line back-20q/back-20q.gw:611
var (
	pstack    [21]int // seeds waiting to spread
	pstackptr int     // how many seeds are piled up
)

//line back-20q/back-20q.gw:785
var (
	dist  [5]int // how many times A, B, C, D, E occur
	tie   [5]int // options whose count equals another's
	trick int

//line back-20q/back-20q.gw:789
)

//line back-20q/back-20q.gw:906
var nextsame = [5]int{4, 6, 8, 10, 12}

//line back-20q/back-20q.gw:1010
var same4 = [5][2]int{{10, 13}, {14, 16}, {7, 20}, {1, 15}, {8, 12}}

//line back-20q/back-20q.gw:1030
var q5ans = [5]int{B, E, C, A, D}

//line back-20q/back-20q.gw:1156
var (
	q9lo = [5]int{59, 52, 44, 59, 44}
	q9hi = [5]int{62, 55, 49, 67, 53}

//line back-20q/back-20q.gw:1159
)

//line back-20q/back-20q.gw:1192
var q10ans = [4]int{D, B, A, E}

//line back-20q/back-20q.gw:1398
var q16same = [5]int{3, 2, 13, 18, 20}

//line back-20q/back-20q.gw:1440
var q17ans = [4]int{C, D, B, A}

//line back-20q/back-20q.gw:1476
var (
	primes = [8]int{2, 3, 5, 7, 11, 13, 17, 19}
	magic  = [5]int{
		1<<2 + 1<<3 + 1<<5 + 1<<7,        // prime
		1<<0 + 1<<1 + 1<<4,               // square
		1<<1 + 1<<3 + 1<<5 + 1<<7,        // odd
		1<<0 + 1<<2 + 1<<4 + 1<<6 + 1<<8, // even
		1 << 0}                           // zero
)

//line back-20q/back-20q.gw:253
func usage() {
	fmt.Fprintf(os.Stderr, "Usage: %s false1 false2 [verbose]\n", os.Args[0])
	os.Exit(1)
}

func num(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		usage()
	}
	return v
}

//line back-20q/back-20q.gw:418
func pack(u, q, x int) int { return u<<8 + q<<3 + x }

func letter(q, x int) byte {
	if falsity[q] != 0 {
		return byte('a' + x) // answers that must be wrong are written in lowercase
	}
	return byte('A' + x)
}

//line back-20q/back-20q.gw:436
func eq(q, b int) bool { mems++; return mem[q] == b }

//line back-20q/back-20q.gw:437
func ne(q, b int) bool { mems++; return mem[q] != b }

func clash(u int, holds bool) bool { return holds == (u != 0) }

//line back-20q/back-20q.gw:452
func remov(q, x int) int {
	t := 1 << x
	mems++
	b := mem[q]
//line back-20q/back-20q.gw:455
	if b&t == 0 {
		return b
	}
	if vbose > 2 {
		fmt.Fprintf(os.Stderr, "(%d: %d isn't %c)\n", stackptr, q, letter(q, x))
	}
	bb := b - t
	mems++
	mem[q] = bb
//line back-20q/back-20q.gw:463
	mems++
	stack[stackptr] = q<<8 + b
//line back-20q/back-20q.gw:464
	stackptr++
	if believe3 && bb != 0 && bb&(bb-1) == 0 {
		mems++
		pstack[pstackptr] = q
//line back-20q/back-20q.gw:467
		pstackptr++
	}
	return bb
}

//line back-20q/back-20q.gw:475
func force(q, x int) bool {
	t := 1 << x
	mems++
	b := mem[q]
//line back-20q/back-20q.gw:478
	if b&t == 0 {
		return false
	}
	if b != t {
		if vbose > 2 {
			fmt.Fprintf(os.Stderr, "(%d: %d is %c)\n", stackptr, q, letter(q, x))
		}
		mems++
		mem[q] = t
//line back-20q/back-20q.gw:486
		mems++
		stack[stackptr] = q<<8 + b
//line back-20q/back-20q.gw:487
		stackptr++
		if believe3 {
			mems++
			pstack[pstackptr] = q
//line back-20q/back-20q.gw:490
			pstackptr++
		}
	}
	return true
}

//line back-20q/back-20q.gw:505
func deny(q, x int) bool {
	if remov(q, x) == 0 {
		return false
	}
	if q == loguy && remov(higuy, x) == 0 {
		return false
	}
	if q == higuy && remov(loguy, x) == 0 {
		return false
	}
	return true
}

func denyAll(x int, qs ...int) bool {
	for _, q := range qs {
		if !deny(q, x) {
			return false
		}
	}
	return true
}

func denyRange(x, lo, hi int) bool {
	for q := lo; q <= hi; q++ {
		if !deny(q, x) {
			return false
		}
	}
	return true
}

//line back-20q/back-20q.gw:155
func main() {

//line back-20q/back-20q.gw:214
	var i, j, k, l, p, q, t, u, x, y int
	var reallyBad bool

//line back-20q/back-20q.gw:157

//line back-20q/back-20q.gw:222
	if len(os.Args) < 3 {
		usage()
	}
	false1, false2 = num(os.Args[1]), num(os.Args[2])
	score = 20
	if false1 > 0 && false1 <= 20 {
		falsity[false1] = 1
		score--
	}
	if false2 > 0 && false2 <= 20 && false2 != false1 {
		falsity[false2] = 1
		score--
	}
	believe3 = falsity[3] == 0
	vbose = len(os.Args) - 3

//line back-20q/back-20q.gw:243
	if falsity[6] != 0 {
		if vbose != 0 {
			fmt.Fprintln(os.Stderr, "Question 6 can't be wrong.")
		}
		goto done
	}

//line back-20q/back-20q.gw:158

//line back-20q/back-20q.gw:364
	for q = 1; q <= 20; q++ {
		mems++
		mem[q] = AA + BB + CC + DD + EE
//line back-20q/back-20q.gw:366
	}

//line back-20q/back-20q.gw:159

//line back-20q/back-20q.gw:623
	l, stackptr = 1, 0
b2:
	nodes++
	profile[l]++
	if mems >= thresh {

//line back-20q/back-20q.gw:723
		fmt.Fprintf(os.Stderr, "after %d mems: l=%d, stackptr=%d\n", mems, l, stackptr)
		thresh += delta

//line back-20q/back-20q.gw:629
	}
	if l > 20 {

//line back-20q/back-20q.gw:762
		{
			dA, dB, dC, dD, dE := 0, 0, 0, 0, 0
			for q = 1; q <= 20; q++ {
				mems++
				switch mem[q] {
				case AA:
					dA++
				case BB:
					dB++
				case CC:
					dC++
				case DD:
					dD++
				default:
					dE++
				}
			}
			mems += 5
			dist[A], dist[B], dist[C], dist[D], dist[E] = dA, dB, dC, dD, dE
			trick = 1<<dA + 1<<dB + 1<<dC + 1<<dD + 1<<dE
		}

//line back-20q/back-20q.gw:740
		for q = 1; q <= 20; q++ {
			mems++
			if mem[tag+q] == 0 {
				continue
			}
			mems += 2
			x = rho[mem[q]]
//line back-20q/back-20q.gw:746
			mems++
			u = falsity[q]
//line back-20q/back-20q.gw:747
			if vbose > 1 {
				fmt.Fprintf(os.Stderr, "checking %d%c\n", q, letter(q, x))
			}
			switch pack(u, q, x) {

//line back-20q/back-20q.gw:858
			case pack(1, 1, E):
				if ne(4, AA) && eq(5, AA) {
					goto b5
				}

//line back-20q/back-20q.gw:894
			case pack(1, 2, B), pack(1, 2, C), pack(1, 2, D), pack(1, 2, E):
				k = nextsame[x]
				for i = 4; i < k; i++ {
					if eq(i, 1<<x) {
						break // the same answer comes earlier, so the claim is false
					}
				}
				if i == k && eq(k, 1<<x) {
					goto b5
				}

//line back-20q/back-20q.gw:930
			case pack(1, 3, A), pack(1, 3, B), pack(1, 3, C), pack(1, 3, D), pack(1, 3, E):
				mems++
				for i = 15; i < 20; i++ {
					mems++
					if (mem[i] == mem[i+1]) != (i == 15+x) {
						break
					}
				}
				if i < 20 {
					break // something already differs from the claim
				}
				mems++
				for i = 1; i < 15; i++ {
					mems++
					if mem[i] == mem[i+1] {
						break
					}
				}
				if i == 15 {
					goto b5
				}

//line back-20q/back-20q.gw:992
			case pack(1, 4, A):
				if eq(13, AA) {
					goto b5
				}
			case pack(1, 4, B):
				if eq(14, BB) && eq(16, BB) {
					goto b5
				}
			case pack(1, 4, C):
				if eq(7, CC) {
					goto b5
				}
			case pack(1, 4, E):
				if eq(8, EE) && eq(12, EE) {
					goto b5
				}

//line back-20q/back-20q.gw:1073
			case pack(0, 7, A), pack(0, 7, B), pack(0, 7, C), pack(0, 7, D), pack(0, 7, E),
				pack(1, 7, A), pack(1, 7, B), pack(1, 7, C), pack(1, 7, D), pack(1, 7, E):
				mems++
				j = dist[x]
//line back-20q/back-20q.gw:1076
				for i = 0; i < 5; i++ {
					mems++
					if dist[i] > j {
						break
					}
				}
				if clash(u, i == 5) {
					goto b5
				}

//line back-20q/back-20q.gw:1095
			case pack(0, 8, A), pack(0, 8, B), pack(0, 8, C), pack(0, 8, D), pack(0, 8, E),
				pack(1, 8, A), pack(1, 8, B), pack(1, 8, C), pack(1, 8, D), pack(1, 8, E):
				for i = 0; i < 5; i++ {
					mems++
					tie[i] = 0
//line back-20q/back-20q.gw:1099
				}

//line back-20q/back-20q.gw:1107
				for i = 0; i < 5; i++ {
					for j = i + 1; j < 5; j++ {
						mems += 2
						if dist[i] == dist[j] {
							mems += 2
							tie[i], tie[j] = 1, 1
						}
					}
				}

//line back-20q/back-20q.gw:1101

//line back-20q/back-20q.gw:1118
				j = 100
				for i = 0; i < 5; i++ {
					mems++
					if tie[i] != 0 {
						continue
					}
					mems++
					if dist[i] < j {
						j = dist[i]
					}
				}

//line back-20q/back-20q.gw:1102
				if clash(u, j == dist[x]) {
					goto b5
				}

//line back-20q/back-20q.gw:1138
			case pack(0, 9, A), pack(0, 9, B), pack(0, 9, C), pack(0, 9, D), pack(0, 9, E),
				pack(1, 9, A), pack(1, 9, B), pack(1, 9, C), pack(1, 9, D), pack(1, 9, E):
				j = 0
				for i = 1; i <= 20; i++ {
					mems++
					if falsity[i] != 0 {
						continue
					}
					mems++
					if mem[i] == 1<<x {
						j += i
					}
				}
				if clash(u, q9lo[x] <= j && j <= q9hi[x]) {
					goto b5
				}

//line back-20q/back-20q.gw:1197
			case pack(0, 11, A), pack(0, 11, B), pack(0, 11, C), pack(0, 11, D), pack(0, 11, E),
				pack(1, 11, A), pack(1, 11, B), pack(1, 11, C), pack(1, 11, D), pack(1, 11, E):
				mems++
				if clash(u, dist[D] == x+2) {
					goto b5
				}

//line back-20q/back-20q.gw:1220
			case pack(0, 12, A), pack(0, 12, B), pack(0, 12, C), pack(0, 12, D),
				pack(1, 12, A), pack(1, 12, B), pack(1, 12, C), pack(1, 12, D):
				mems += 2
				if clash(u, dist[x]-1 == dist[x+1]) {
					goto b5
				}
			case pack(0, 12, E), pack(1, 12, E):
				mems++
				j = dist[E] - 1
//line back-20q/back-20q.gw:1228
				holds := true
				for _, c := range [3]int{B, C, D} {
					mems++
					if j == dist[c] {
						holds = false
						break
					}
				}
				if clash(u, holds) {
					goto b5
				}

//line back-20q/back-20q.gw:1245
			case pack(0, 13, A), pack(0, 13, B), pack(0, 13, C), pack(0, 13, D), pack(0, 13, E),
				pack(1, 13, A), pack(1, 13, B), pack(1, 13, C), pack(1, 13, D), pack(1, 13, E):
				mems++
				if clash(u, dist[E] == 5-x) {
					goto b5
				}

//line back-20q/back-20q.gw:1260
			case pack(0, 14, A), pack(0, 14, B), pack(0, 14, C), pack(0, 14, D),
				pack(1, 14, A), pack(1, 14, B), pack(1, 14, C), pack(1, 14, D):
				holds := true
				for i = 0; i < 5; i++ {
					mems++
					if dist[i] == x+2 {
						holds = false
						break
					}
				}
				if clash(u, holds) {
					goto b5
				}
			case pack(0, 14, E), pack(1, 14, E):
				if clash(u, trick == 0x7c) {
					goto b5
				}

//line back-20q/back-20q.gw:1327
			case pack(1, 15, B), pack(1, 15, D):
				i = 9
				if x == D {
					i = 13
				}
				holds := true
				for _, r := range [3]int{9, 11, 13} {
					if r == i {
						holds = eq(r, AA)
					} else {
						holds = ne(r, AA)
					}
					if !holds {
						break
					}
				}
				if holds && ne(1, AA) && ne(5, AA) && ne(7, AA) && ne(17, AA) && ne(19, AA) {
					goto b5
				}

//line back-20q/back-20q.gw:1361
			case pack(0, 15, C), pack(1, 15, C):
				holds := ne(1, AA) && ne(3, AA) && ne(5, AA) && ne(7, AA) && ne(9, AA) &&
					eq(11, AA) && ne(13, AA) && ne(17, AA) && ne(19, AA)
				if clash(u, !holds) { // the claim is ``the set is not $\{11\}$''
					goto b5
				}

//line back-20q/back-20q.gw:1391
			case pack(0, 16, C), pack(0, 16, D), pack(1, 16, C), pack(1, 16, D):
				mems++
				if clash(u, mem[8] == mem[q16same[x]]) {
					goto b5
				}

//line back-20q/back-20q.gw:1517
			case pack(1, 19, A), pack(1, 19, C), pack(1, 19, D), pack(1, 19, E):
				k = 14 + x
				holds := eq(k, BB)
				for i = k + 1; holds && i <= 18; i++ {
					holds = ne(i, BB)
				}
				if holds {
					goto b5
				}

//line back-20q/back-20q.gw:752
			default:
				fmt.Fprintf(os.Stderr, "Impossible postponed case %d%c!\n", q, letter(q, x))
				os.Exit(1)
			}
		}

//line back-20q/back-20q.gw:792
		count++
		fmt.Printf("%d: ", count)
		for q = 1; q <= 20; q++ {
			fmt.Printf("%c", letter(q, rho[mem[q]]))
		}
		fmt.Println()

//line back-20q/back-20q.gw:758
		goto b5

//line back-20q/back-20q.gw:632
	}
	mems += 2
	q = order[l]
	u = falsity[q]
//line back-20q/back-20q.gw:634
	mems++
	y = mem[q]
//line back-20q/back-20q.gw:635
b3:
	if y == 0 {
		fmt.Fprintln(os.Stderr, "I'm confused!")
		os.Exit(1)
	}
	p = stackptr
	mems++
	x = rho[y]
//line back-20q/back-20q.gw:642
	pstackptr = 0
	if vbose > 1 {
		fmt.Fprintf(os.Stderr, "Level %d(%d), trying %d%c\n", l, p, q, letter(q, x))
	}
	switch pack(u, q, x) {

//line back-20q/back-20q.gw:820
	case pack(0, 1, A):
		goto okay
	case pack(0, 1, B), pack(0, 1, C), pack(0, 1, D), pack(0, 1, E):
		if !denyRange(A, 1, x) || !force(x+1, A) {
			goto bad
		}
		goto okay

//line back-20q/back-20q.gw:838
	case pack(1, 1, A):
		goto bad
	case pack(1, 1, B), pack(1, 1, C), pack(1, 1, D), pack(1, 1, E):
		for i = 2; i <= x && i <= 3; i++ {
			if eq(i, AA) {
				goto okay
			}
		}
		if x < E {
			if !deny(x+1, A) {
				goto bad
			}
			goto okay
		}
		goto postpone

//line back-20q/back-20q.gw:870
	case pack(0, 2, A), pack(0, 2, B), pack(0, 2, C), pack(0, 2, D), pack(0, 2, E):
		k = nextsame[x]
		if !denyRange(x, 3, k-1) || !force(k, x) {
			goto bad
		}
		goto okay

//line back-20q/back-20q.gw:882
	case pack(1, 2, A):
		if ne(3, AA) && !deny(4, A) {
			goto bad
		}
		goto okay
	case pack(1, 2, B), pack(1, 2, C), pack(1, 2, D), pack(1, 2, E):
		if eq(3, 1<<x) {
			goto okay
		}
		goto postpone

//line back-20q/back-20q.gw:917
	case pack(0, 3, A), pack(0, 3, B), pack(0, 3, C), pack(0, 3, D), pack(0, 3, E):
		loguy, higuy = 15+x, 16+x
		goto okay
	case pack(1, 3, A), pack(1, 3, B), pack(1, 3, C), pack(1, 3, D), pack(1, 3, E):
		goto postpone

//line back-20q/back-20q.gw:959
	case pack(0, 4, A), pack(0, 4, B), pack(0, 4, C), pack(0, 4, D), pack(0, 4, E):
		if !force(same4[x][0], x) || !force(same4[x][1], x) {
			goto bad
		}
		goto okay

//line back-20q/back-20q.gw:970
	case pack(1, 4, A):
		if ne(10, AA) {
			goto okay
		}
		goto postpone
	case pack(1, 4, B), pack(1, 4, E):
		goto postpone
	case pack(1, 4, C):
		if ne(20, CC) {
			goto okay
		}
		goto postpone
	case pack(1, 4, D):
		if ne(1, DD) || ne(15, DD) {
			goto okay
		}
		goto bad

//line back-20q/back-20q.gw:1018
	case pack(0, 5, A), pack(0, 5, B), pack(0, 5, C), pack(0, 5, D), pack(0, 5, E):
		if !force(14, q5ans[x]) {
			goto bad
		}
		goto okay
	case pack(1, 5, A), pack(1, 5, B), pack(1, 5, C), pack(1, 5, D), pack(1, 5, E):
		if !deny(14, q5ans[x]) {
			goto bad
		}
		goto okay

//line back-20q/back-20q.gw:1041
	case pack(0, 6, A), pack(0, 6, B), pack(0, 6, C), pack(0, 6, D), pack(0, 6, E):
		goto okay
	case pack(1, 6, A), pack(1, 6, B), pack(1, 6, C), pack(1, 6, D), pack(1, 6, E):
		goto bad

//line back-20q/back-20q.gw:1050
	case pack(0, 7, A), pack(0, 7, B), pack(0, 7, C), pack(0, 7, D), pack(0, 7, E),
		pack(1, 7, A), pack(1, 7, B), pack(1, 7, C), pack(1, 7, D), pack(1, 7, E),
		pack(0, 8, A), pack(0, 8, B), pack(0, 8, C), pack(0, 8, D), pack(0, 8, E),
		pack(1, 8, A), pack(1, 8, B), pack(1, 8, C), pack(1, 8, D), pack(1, 8, E),
		pack(0, 9, A), pack(0, 9, B), pack(0, 9, C), pack(0, 9, D), pack(0, 9, E),
		pack(1, 9, A), pack(1, 9, B), pack(1, 9, C), pack(1, 9, D), pack(1, 9, E),
		pack(0, 11, A), pack(0, 11, B), pack(0, 11, C), pack(0, 11, D), pack(0, 11, E),
		pack(1, 11, A), pack(1, 11, B), pack(1, 11, C), pack(1, 11, D), pack(1, 11, E),
		pack(0, 12, A), pack(0, 12, B), pack(0, 12, C), pack(0, 12, D), pack(0, 12, E),
		pack(1, 12, A), pack(1, 12, B), pack(1, 12, C), pack(1, 12, D), pack(1, 12, E),
		pack(0, 13, A), pack(0, 13, B), pack(0, 13, C), pack(0, 13, D), pack(0, 13, E),
		pack(1, 13, A), pack(1, 13, B), pack(1, 13, C), pack(1, 13, D), pack(1, 13, E),
		pack(0, 14, A), pack(0, 14, B), pack(0, 14, C), pack(0, 14, D), pack(0, 14, E),
		pack(1, 14, A), pack(1, 14, B), pack(1, 14, C), pack(1, 14, D), pack(1, 14, E):
		goto postpone

//line back-20q/back-20q.gw:1168
	case pack(0, 10, A), pack(0, 10, B), pack(0, 10, C), pack(0, 10, D):
		if !force(17, q10ans[x]) {
			goto bad
		}
		goto okay
	case pack(0, 10, E):
		mems++
		if falsity[17] == 1 {
			goto okay
		}
		goto bad
	case pack(1, 10, A), pack(1, 10, B), pack(1, 10, C), pack(1, 10, D):
		if !deny(17, q10ans[x]) {
			goto bad
		}
		goto okay
	case pack(1, 10, E):
		mems++
		if falsity[17] == 1 {
			goto bad
		}
		goto okay

//line back-20q/back-20q.gw:1289
	case pack(0, 15, A), pack(0, 15, E):
		goto bad
	case pack(1, 15, A), pack(1, 15, E):
		goto okay

//line back-20q/back-20q.gw:1299
	case pack(0, 15, B), pack(0, 15, D):
		i, j = 9, 13
		if x == D {
			i, j = 13, 9
		}
		if !force(i, A) || !denyAll(A, 11, j, 1, 3, 5, 7, 17, 19) {
			goto bad
		}
		goto okay

//line back-20q/back-20q.gw:1315
	case pack(0, 15, C), pack(1, 15, B), pack(1, 15, D):
		if eq(3, AA) {
			goto okay
		}
		goto postpone
	case pack(1, 15, C):
		goto postpone

//line back-20q/back-20q.gw:1375
	case pack(0, 16, A), pack(0, 16, B), pack(0, 16, E):
		mems += 2
		if !force(8, rho[mem[q16same[x]]]) {
			goto bad
		}
		goto okay
	case pack(1, 16, A), pack(1, 16, B), pack(1, 16, E):
		mems += 2
		if !deny(8, rho[mem[q16same[x]]]) {
			goto bad
		}
		goto okay
	case pack(0, 16, C), pack(0, 16, D), pack(1, 16, C), pack(1, 16, D):
		goto postpone

//line back-20q/back-20q.gw:1410
	case pack(0, 17, A), pack(0, 17, B), pack(0, 17, C), pack(0, 17, D):
		if !force(10, q17ans[x]) {
			goto bad
		}
		goto okay
	case pack(1, 17, A), pack(1, 17, B), pack(1, 17, C), pack(1, 17, D):
		if !deny(10, q17ans[x]) {
			goto bad
		}
		goto okay
	case pack(0, 17, E):
		if !deny(10, E) {
			goto bad
		}
		mems++
		if falsity[10] == 0 {
			goto okay
		}
		goto bad
	case pack(1, 17, E):
		if !deny(10, E) {
			goto bad
		}
		mems++
		if falsity[10] == 0 {
			goto bad
		}
		goto okay

//line back-20q/back-20q.gw:1451
	case pack(0, 18, A), pack(0, 18, B), pack(0, 18, C), pack(0, 18, D), pack(0, 18, E),
		pack(1, 18, A), pack(1, 18, B), pack(1, 18, C), pack(1, 18, D), pack(1, 18, E):
		j = 0
		for _, r := range primes {
			mems++
			if mem[r]&(AA+EE) != 0 {
				j++
			}
		}
		if clash(u, magic[x]&(1<<j) != 0) {
			goto bad
		}
		goto okay

//line back-20q/back-20q.gw:1495
	case pack(0, 19, B):
		goto bad
	case pack(0, 19, A), pack(0, 19, C), pack(0, 19, D), pack(0, 19, E):
		k = 14 + x
		if !force(k, B) || !denyRange(B, k+1, 18) || !deny(20, B) {
			goto bad
		}
		goto okay

//line back-20q/back-20q.gw:1508
	case pack(1, 19, B):
		goto okay
	case pack(1, 19, A), pack(1, 19, C), pack(1, 19, D), pack(1, 19, E):
		if eq(20, BB) {
			goto okay
		}
		goto postpone

//line back-20q/back-20q.gw:1540
	case pack(0, 20, A), pack(0, 20, B), pack(0, 20, C):
		if score == 18+x {
			goto okay
		}
		goto bad
	case pack(0, 20, D), pack(0, 20, E):
		goto bad
	case pack(1, 20, A), pack(1, 20, B), pack(1, 20, C):
		if score != 18+x {
			goto okay
		}
		goto bad
	case pack(1, 20, D), pack(1, 20, E):
		goto okay

//line back-20q/back-20q.gw:648
	default:
		fmt.Fprintf(os.Stderr, "Impossible case %d%c!\n", q, letter(q, x))
		os.Exit(1)
	}

//line back-20q/back-20q.gw:657
postpone:
	mems += 2
	mem[tag+q] = 1
	stack[stackptr] = (q + tag) << 8
//line back-20q/back-20q.gw:659
	stackptr++
	if vbose > 1 {
		fmt.Fprintf(os.Stderr, "(%d: postponing %d%c)\n", stackptr-1, q, letter(q, x))
	}
okay:
	if !force(q, x) {
		goto bad
	}

//line back-20q/back-20q.gw:573
	for pstackptr != 0 {
		pstackptr--
		mems++
		t = pstack[pstackptr]
//line back-20q/back-20q.gw:576
		mems += 2
		j = rho[mem[t]]
//line back-20q/back-20q.gw:577
		if vbose > 3 {
			fmt.Fprintf(os.Stderr, "(propagating from %d%c)\n", t, 'A'+j)
		}

//line back-20q/back-20q.gw:589
		if t == loguy {
			if !force(t+1, j) {
				goto bad
			}
		} else if t < 20 {
			if !deny(t+1, j) {
				goto bad
			}
		}

//line back-20q/back-20q.gw:581

//line back-20q/back-20q.gw:600
		if t == higuy {
			if !force(t-1, j) {
				goto bad
			}
		} else if t > 1 {
			if !deny(t-1, j) {
				goto bad
			}
		}

//line back-20q/back-20q.gw:582
	}

//line back-20q/back-20q.gw:668
	mems++
	frame[l] = p
//line back-20q/back-20q.gw:669
	l++
	goto b2

//line back-20q/back-20q.gw:677
bad:
	if reallyBad {
		reallyBad = false // |x| can be neither chosen nor left out
		goto b5
	}
	for stackptr > p {

//line back-20q/back-20q.gw:718
		mems++
		stackptr--
//line back-20q/back-20q.gw:719
		t = stack[stackptr]
		mems++
		mem[t>>8] = t & 0x1f

//line back-20q/back-20q.gw:684
	}
b4:
	reallyBad = true
	pstackptr = 0
	if !deny(q, x) { // if |x| was the last option, we back up here
		goto bad
	}

//line back-20q/back-20q.gw:573
	for pstackptr != 0 {
		pstackptr--
		mems++
		t = pstack[pstackptr]
//line back-20q/back-20q.gw:576
		mems += 2
		j = rho[mem[t]]
//line back-20q/back-20q.gw:577
		if vbose > 3 {
			fmt.Fprintf(os.Stderr, "(propagating from %d%c)\n", t, 'A'+j)
		}

//line back-20q/back-20q.gw:589
		if t == loguy {
			if !force(t+1, j) {
				goto bad
			}
		} else if t < 20 {
			if !deny(t+1, j) {
				goto bad
			}
		}

//line back-20q/back-20q.gw:581

//line back-20q/back-20q.gw:600
		if t == higuy {
			if !force(t-1, j) {
				goto bad
			}
		} else if t > 1 {
			if !deny(t-1, j) {
				goto bad
			}
		}

//line back-20q/back-20q.gw:582
	}

//line back-20q/back-20q.gw:692
	reallyBad = false
	y -= 1 << x // now |y| should equal |mem[q]|
	if y != mem[q] {
		fmt.Fprintln(os.Stderr, "I goofed!")
		os.Exit(1)
	}
	goto b3

//line back-20q/back-20q.gw:705
b5:
	l--
	if l != 0 {
		mems += 2
		q = order[l]
		u = falsity[q]
//line back-20q/back-20q.gw:709
		mems++
		p = frame[l]
//line back-20q/back-20q.gw:710
		for stackptr > p {

//line back-20q/back-20q.gw:718
			mems++
			stackptr--
//line back-20q/back-20q.gw:719
			t = stack[stackptr]
			mems++
			mem[t>>8] = t & 0x1f

//line back-20q/back-20q.gw:712
		}
		mems += 2
		y = mem[q]
		x = rho[y]
//line back-20q/back-20q.gw:714
		goto b4
	}

//line back-20q/back-20q.gw:160
done:

//line back-20q/back-20q.gw:727
	fmt.Fprintf(os.Stderr, "Altogether %d solutions (%d mems, %d nodes).\n", count, mems, nodes)
	if vbose != 0 {
		fmt.Fprintln(os.Stderr, "Profile:          1")
		for k = 2; k <= 21; k++ {
			fmt.Fprintf(os.Stderr, "%19d\n", profile[k])
		}
	}

//line back-20q/back-20q.gw:162
}
