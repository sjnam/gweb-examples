//line back-pi-day/back-pi-day.gw:91
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

const (
	N      = 0 << 4 // 북
	S      = 1 << 4 // 남
	E      = 2 << 4 // 동
	W      = 3 << 4 // 서
	debug  = true   // 자세히 찍을까?
	verts  = 100    // 방향 그래프의 꼭짓점 수
	maxd   = 9      // 가장 큰 나가는 차수. 16보다 작아야 한다
	bitmax = 1 << (maxd + 1)

//line back-pi-day/back-pi-day.gw:109
)

//line back-pi-day/back-pi-day.gw:70
var johan = [10][10]int{
	{S + 3, W + 1, E + 4, W + 0, S + 1, W + 0, S + 5, S + 0, S + 9, S + 0},
	{E + 0, S + 0, W + 2, S + 6, S + 0, E + 0, S + 0, W + 0, E + 0, S + 5},
	{E + 0, S + 0, E + 0, E + 0, S + 0, S + 0, E + 3, S + 5, W + 8, W + 9},
	{E + 0, E + 0, S + 0, N + 0, S + 0, E + 0, W + 0, S + 0, W + 7, W + 0},
	{E + 9, E + 0, S + 3, S + 0, S + 0, S + 0, W + 0, W + 0, S + 0, W + 0},
	{E + 0, E + 0, E + 0, W + 0, S + 0, E + 0, S + 0, E + 2, S + 0, S + 3},
	{E + 0, E + 8, S + 0, N + 0, S + 0, S + 0, N + 0, W + 0, N + 0, W + 0},
	{N + 4, E + 6, S + 2, N + 6, S + 0, E + 0, S + 0, W + 0, S + 0, N + 0},
	{N + 4, E + 0, E + 0, E + 0, S + 0, W + 0, W + 3, W + 3, W + 0, N + 0},
	{E + 0, E + 8, N + 0, W + 3, N + 0, N + 2, W + 0, W + 7, N + 9, N + 5}}

//line back-pi-day/back-pi-day.gw:130
var (
	mems        int64       // 메모리 접근 수
	nu, gnu, un [bitmax]int // $\nu k$, $2^{\nu k}$, $\rho k$
	errw        = bufio.NewWriter(os.Stderr)

//line back-pi-day/back-pi-day.gw:134
)

//line back-pi-day/back-pi-day.gw:285
const active = verts // 활성 목록의 머리

var (
	llink, rlink                           [verts + 1]int
	deg, arcs, scra, bits, isactive, known [verts]int
	size                                   [verts]uint64
	name                                   [verts]string // 꼭짓점 이름
	tip, next                              [2 * verts * verts]int
	arcptr                                 int // |tip|과 |next|에서 쓰고 있는 칸 수
)

//line back-pi-day/back-pi-day.gw:421
var w, wb, wbp, goal, move, s [maxd + 1]int

//line back-pi-day/back-pi-day.gw:521
var tests, roundno int

//line back-pi-day/back-pi-day.gw:221
func inx(i, j int) int {
	return 10*i + j
}

//line back-pi-day/back-pi-day.gw:320
func printvert(v int, stream io.Writer) {
	fmt.Fprintf(stream, "%s(", name[v])
	for b, d := bits[v], 0; 1<<d <= b; d++ {
		if 1<<d&b != 0 {
			fmt.Fprintf(stream, "%x", d)
		}
	}
	fmt.Fprintf(stream, ")")
}

//line back-pi-day/back-pi-day.gw:114
func main() {
	var a, d, g, i, j, k, l, q, t, u, v, x int
	var p uint64

//line back-pi-day/back-pi-day.gw:139
	mems++
	gnu[0] = 1
//line back-pi-day/back-pi-day.gw:140
	for k = 0; k < bitmax; k += 2 {
		mems += 6
		nu[k] = nu[k>>1]
		nu[k+1] = nu[k] + 1
//line back-pi-day/back-pi-day.gw:143
		gnu[k] = gnu[k>>1]
		gnu[k+1] = gnu[k] << 1
//line back-pi-day/back-pi-day.gw:144
	}
	for k = 1; k <= maxd; k++ {
		mems++
		un[1<<k] = k
//line back-pi-day/back-pi-day.gw:147
	}

//line back-pi-day/back-pi-day.gw:118

//line back-pi-day/back-pi-day.gw:156
	for i = 0; i < 10; i++ {
		for j = 0; j < 10; j++ {
			v = inx(i, j)
			name[v] = fmt.Sprintf("%02d", v)

//line back-pi-day/back-pi-day.gw:173
			known[v] = -1
			if johan[i][j]&0xf != 0 {
				known[v] = johan[i][j] & 0xf
			}
			d = 0
			switch johan[i][j] >> 4 {
			case N >> 4:
				for k = 0; k < i; k++ {
					u = inx(k, j)

//line back-pi-day/back-pi-day.gw:205
					mems += 8
					arcptr++
					next[arcptr] = arcs[v]
					tip[arcptr] = u
					arcs[v] = arcptr
//line back-pi-day/back-pi-day.gw:207
					arcptr++
					next[arcptr] = scra[u]
					tip[arcptr] = v
					scra[u] = arcptr
//line back-pi-day/back-pi-day.gw:208
					d++

//line back-pi-day/back-pi-day.gw:183
				}
			case S >> 4:
				for k = 9; k > i; k-- {
					u = inx(k, j)

//line back-pi-day/back-pi-day.gw:205
					mems += 8
					arcptr++
					next[arcptr] = arcs[v]
					tip[arcptr] = u
					arcs[v] = arcptr
//line back-pi-day/back-pi-day.gw:207
					arcptr++
					next[arcptr] = scra[u]
					tip[arcptr] = v
					scra[u] = arcptr
//line back-pi-day/back-pi-day.gw:208
					d++

//line back-pi-day/back-pi-day.gw:188
				}
			case E >> 4:
				for k = 9; k > j; k-- {
					u = inx(i, k)

//line back-pi-day/back-pi-day.gw:205
					mems += 8
					arcptr++
					next[arcptr] = arcs[v]
					tip[arcptr] = u
					arcs[v] = arcptr
//line back-pi-day/back-pi-day.gw:207
					arcptr++
					next[arcptr] = scra[u]
					tip[arcptr] = v
					scra[u] = arcptr
//line back-pi-day/back-pi-day.gw:208
					d++

//line back-pi-day/back-pi-day.gw:193
				}
			case W >> 4:
				for k = 0; k < j; k++ {
					u = inx(i, k)

//line back-pi-day/back-pi-day.gw:205
					mems += 8
					arcptr++
					next[arcptr] = arcs[v]
					tip[arcptr] = u
					arcs[v] = arcptr
//line back-pi-day/back-pi-day.gw:207
					arcptr++
					next[arcptr] = scra[u]
					tip[arcptr] = v
					scra[u] = arcptr
//line back-pi-day/back-pi-day.gw:208
					d++

//line back-pi-day/back-pi-day.gw:198
				}
			}

//line back-pi-day/back-pi-day.gw:161

//line back-pi-day/back-pi-day.gw:211
			if d > maxd {
				errw.Flush()
				fmt.Fprintf(os.Stderr, "%s의 나가는 차수는 %d 이하여야 한다. %d는 안 된다!\n",
					name[v], maxd, d)
				os.Exit(-1)
			}

//line back-pi-day/back-pi-day.gw:162
			mems++
			deg[v] = d
//line back-pi-day/back-pi-day.gw:163
			if d <= 1 {
				known[v] = d // 이 이름표는 주어진 것으로 여겨도 된다
			}
		}
	}

//line back-pi-day/back-pi-day.gw:119

//line back-pi-day/back-pi-day.gw:233
	for i = 0; i < 10; i++ {
		for j = 0; j < 10; j++ {
			mems++
			v = inx(i, j)
//line back-pi-day/back-pi-day.gw:236
			if known[v] >= 0 {
				mems++
				bits[v] = 1 << known[v]
//line back-pi-day/back-pi-day.gw:238
			} else {
				mems += 2
				if deg[v] != 0 {
					bits[v] = 1<<(deg[v]+1) - 2
				} else {
					bits[v] = 1
				}
			}
		}
	}

//line back-pi-day/back-pi-day.gw:120

//line back-pi-day/back-pi-day.gw:297
	for v = 0; v < verts; v++ {
		mems += 2
		rlink[v] = v + 1
//line back-pi-day/back-pi-day.gw:299
		llink[v] = active
		if v != 0 {
			llink[v] = v - 1
		}
		mems++
		for p, a = 1, arcs[v]; a != 0; a = next[a] {
			mems += 3
			p *= uint64(nu[bits[tip[a]]])
//line back-pi-day/back-pi-day.gw:306
			mems++
		}
		mems += 2
		isactive[v] = 1
		size[v] = p
//line back-pi-day/back-pi-day.gw:309
	}
	mems += 2
	llink[active] = active - 1
	rlink[active] = 0

//line back-pi-day/back-pi-day.gw:121

//line back-pi-day/back-pi-day.gw:481
	for {
		mems++
		if rlink[active] == active {
			break
		}

//line back-pi-day/back-pi-day.gw:506
		mems++
		for u, q = rlink[active], roundno+2; u != active; u = rlink[u] {
			mems++
			if isactive[u] < q {
				mems++
				q = isactive[u]
				p = size[u]
				v = u
//line back-pi-day/back-pi-day.gw:511
			} else if isactive[u] == q {
				mems++
				if size[u] < p {
					p = size[u]
					v = u
//line back-pi-day/back-pi-day.gw:515
				}
			}
			mems++
		}

//line back-pi-day/back-pi-day.gw:487
		mems++
		isactive[v] = 0
		roundno = q
//line back-pi-day/back-pi-day.gw:488
		mems += 4
		u = llink[v]
		t = rlink[v]
		rlink[u] = t
		llink[t] = u
//line back-pi-day/back-pi-day.gw:489
		tests++
		if debug {
			fmt.Fprintf(errw, "%d: ", tests)
			printvert(v, errw)
			fmt.Fprintf(errw, " -> ")
			for a = arcs[v]; a != 0; a = next[a] {
				printvert(tip[a], errw)
			}
			fmt.Fprintf(errw, "\n")
		}

//line back-pi-day/back-pi-day.gw:349
		mems += 4
		w[0] = v
		wb[0] = bits[v]
		wbp[0] = 0
//line back-pi-day/back-pi-day.gw:350
		mems++
		for a, d = arcs[v], 0; a != 0; a, d = next[a], d+1 {
			mems += 5
			w[d+1] = tip[a]
			wb[d+1] = bits[tip[a]]
			wbp[d+1] = 0
//line back-pi-day/back-pi-day.gw:353
			mems++
		}
		mems++
		for k, g = d, bits[v]; k != 0; k-- {
			mems++
			goal[k] = g
			g = (g | g>>1) & (1<<k - 1)
//line back-pi-day/back-pi-day.gw:358
		}
		l = 1

//line back-pi-day/back-pi-day.gw:366
	b2:
		if l > d {

//line back-pi-day/back-pi-day.gw:400
			if debug {

//line back-pi-day/back-pi-day.gw:414
				fmt.Fprintf(errw, " %s->", name[w[0]])
				for k = 1; k <= d; k++ {
					fmt.Fprintf(errw, "%d", un[move[k]])
				}
				fmt.Fprintf(errw, "\n")

//line back-pi-day/back-pi-day.gw:402
			}
			for k = 1; k < l; k++ {
				mems += 2
				wbp[k] |= move[k]
//line back-pi-day/back-pi-day.gw:405
			}
			mems += 3
			wbp[0] |= gnu[s[l-1]]
//line back-pi-day/back-pi-day.gw:407
			goto b5

//line back-pi-day/back-pi-day.gw:369
		}
		mems++
		x = wb[l] & -wb[l] // 가장 낮은 비트
//line back-pi-day/back-pi-day.gw:371
	b3:
		mems += 2
		s[l] = s[l-1] | x
//line back-pi-day/back-pi-day.gw:373
		mems += 2
		if gnu[s[l]]&goal[l] != 0 {
			mems++
			move[l] = x
			l++
//line back-pi-day/back-pi-day.gw:376
			goto b2
		}
	b4:
		for x <<= 1; ; x <<= 1 {
			mems++
			if x > wb[l] {
				break
			}
			if x&wb[l] != 0 {
				goto b3
			}
		}
	b5:
		l--
		if l != 0 {
			mems++
			x = move[l]
//line back-pi-day/back-pi-day.gw:392
			goto b4
		}

//line back-pi-day/back-pi-day.gw:426
		for k = 0; k <= d; k++ {
			mems += 2
			if wbp[k] != wb[k] {

//line back-pi-day/back-pi-day.gw:443
				if wbp[k] == 0 {
					errw.Flush()
					fmt.Fprintf(os.Stderr, "%s의 안정성을 시험하다가 모순에 이르렀다!\n",
						name[w[0]])
					os.Exit(-666)
				}

//line back-pi-day/back-pi-day.gw:430
				mems++
				u = w[k]
//line back-pi-day/back-pi-day.gw:431
				mems += 2
				bits[u] = wbp[k]
//line back-pi-day/back-pi-day.gw:432
				if debug {
					fmt.Fprintf(errw, "  이제 ")
					printvert(u, errw)
					fmt.Fprintf(errw, "\n")
				}

//line back-pi-day/back-pi-day.gw:465
				mems++
				if isactive[u] == 0 {
					mems += 5
					t = llink[active]
					rlink[t] = u
					llink[active] = u
					llink[u] = t
//line back-pi-day/back-pi-day.gw:469
					rlink[u] = active
					mems++
					isactive[u] = roundno + 1
//line back-pi-day/back-pi-day.gw:471
				}

//line back-pi-day/back-pi-day.gw:438

//line back-pi-day/back-pi-day.gw:454
				mems++
				for a = scra[u]; a != 0; a = next[a] {
					mems++
					u = tip[a]
//line back-pi-day/back-pi-day.gw:457
					mems += 3
					size[u] = size[u] / uint64(nu[wb[k]]) * uint64(nu[wbp[k]])
//line back-pi-day/back-pi-day.gw:458

//line back-pi-day/back-pi-day.gw:465
					mems++
					if isactive[u] == 0 {
						mems += 5
						t = llink[active]
						rlink[t] = u
						llink[active] = u
						llink[u] = t
//line back-pi-day/back-pi-day.gw:469
						rlink[u] = active
						mems++
						isactive[u] = roundno + 1
//line back-pi-day/back-pi-day.gw:471
					}

//line back-pi-day/back-pi-day.gw:459
					mems++
				}

//line back-pi-day/back-pi-day.gw:439
			}
		}

//line back-pi-day/back-pi-day.gw:500
	}

//line back-pi-day/back-pi-day.gw:122

//line back-pi-day/back-pi-day.gw:527
	fmt.Fprintf(errw, "%d번 시험하고 %d라운드 만에 안정에 이르렀다. mem %d개.\n",
		tests, roundno, mems)
	errw.Flush()
	for v = 0; v < verts; v++ {
		if v != 0 {
			fmt.Printf(" ")
		}
		printvert(v, os.Stdout)
	}
	fmt.Printf("\n")

//line back-pi-day/back-pi-day.gw:123
}
