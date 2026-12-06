//line back-20q/back-20q.gw:124
package main

import (
	"fmt"
	"os"
	"strconv"
)

//line back-20q/back-20q.gw:149
const (
	A = iota // 첫째 보기
	B
	C
	D
	E

//line back-20q/back-20q.gw:155
)

const (
	AA = 1 << A
	BB = 1 << B
	CC = 1 << C
	DD = 1 << D
	EE = 1 << E

//line back-20q/back-20q.gw:163
)

//line back-20q/back-20q.gw:169
const (
	tag       = 20          // 꼬리표가 놓이는 자리의 어긋남
	stackSize = 1000000     // 되돌리기 스택의 크기
	delta     = 10000000000 // 이만큼 mem마다 형편을 알린다
)

//line back-20q/back-20q.gw:179
var (
	mems, nodes, count uint64             // 메모리 참조, 검색나무의 크기, 찾은 답안지 수
	thresh             uint64     = delta // 다음 보고를 할 때
	profile            [22]uint64         // 레벨마다 지나간 노드 수
	false1, false2     int                // 명령줄로 받은 두 수
	score              int                // 이번 판에서 나오는 답안지의 점수
	falsity            [21]int            // 이 문제의 답은 틀려야 하는가?
	believe3           bool               // $3$번을 믿어도 되는가?
	vbose              int                // 얼마나 수다스럽게 찍을까?
)

//line back-20q/back-20q.gw:324
var (
	mem      [41]int        // 되돌아가기의 대상이 되는 상태
	stack    [stackSize]int // |mem|의 변경을 되돌리기 위해
	stackptr int            // 스택에 지금 몇 개가 쌓여 있는가
	frame    [21]int        // 레벨마다의 스택 높이
)

//line back-20q/back-20q.gw:369
var (
	order        = [21]int{0, 3, 15, 20, 19, 2, 1, 17, 10, 5, 4, 16, 11, 13, 14, 7, 18, 6, 8, 12, 9}
	loguy, higuy int // 답이 같아도 되는 이웃 한 쌍
	rho          = [32]int{-1, 0, 1, 0, 2, 0, 1, 0, 3, 0, 1, 0, 2, 0, 1, 0, 4,
		0, 1, 0, 2, 0, 1, 0, 3, 0, 1, 0, 2, 0, 1, 0} // 5비트 수의 줄자 함수
)

//line back-20q/back-20q.gw:568
var (
	pstack    [21]int // 번져 나갈 씨앗들
	pstackptr int     // 씨앗이 몇 개 쌓여 있는가
)

//line back-20q/back-20q.gw:741
var (
	dist  [5]int // A, B, C, D, E가 몇 번씩 나오는가
	tie   [5]int // 다른 것과 개수가 같은 보기들
	trick int

//line back-20q/back-20q.gw:745
)

//line back-20q/back-20q.gw:853
var nextsame = [5]int{4, 6, 8, 10, 12}

//line back-20q/back-20q.gw:953
var same4 = [5][2]int{{10, 13}, {14, 16}, {7, 20}, {1, 15}, {8, 12}}

//line back-20q/back-20q.gw:971
var q5ans = [5]int{B, E, C, A, D}

//line back-20q/back-20q.gw:1093
var (
	q9lo = [5]int{59, 52, 44, 59, 44}
	q9hi = [5]int{62, 55, 49, 67, 53}

//line back-20q/back-20q.gw:1096
)

//line back-20q/back-20q.gw:1128
var q10ans = [4]int{D, B, A, E}

//line back-20q/back-20q.gw:1323
var q16same = [5]int{3, 2, 13, 18, 20}

//line back-20q/back-20q.gw:1364
var q17ans = [4]int{C, D, B, A}

//line back-20q/back-20q.gw:1397
var (
	primes = [8]int{2, 3, 5, 7, 11, 13, 17, 19}
	magic  = [5]int{
		1<<2 + 1<<3 + 1<<5 + 1<<7,        // 소수
		1<<0 + 1<<1 + 1<<4,               // 제곱수
		1<<1 + 1<<3 + 1<<5 + 1<<7,        // 홀수
		1<<0 + 1<<2 + 1<<4 + 1<<6 + 1<<8, // 짝수
		1 << 0}                           // 영
)

//line back-20q/back-20q.gw:229
func usage() {
	fmt.Fprintf(os.Stderr, "사용법: %s 틀린것1 틀린것2 [수다]\n", os.Args[0])
	os.Exit(1)
}

func num(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		usage()
	}
	return v
}

//line back-20q/back-20q.gw:384
func pack(u, q, x int) int { return u<<8 + q<<3 + x }

func letter(q, x int) byte {
	if falsity[q] != 0 {
		return byte('a' + x) // 틀려야 하는 답은 소문자로 적는다
	}
	return byte('A' + x)
}

//line back-20q/back-20q.gw:401
func eq(q, b int) bool { mems++; return mem[q] == b }

//line back-20q/back-20q.gw:402
func ne(q, b int) bool { mems++; return mem[q] != b }

func clash(u int, holds bool) bool { return holds == (u != 0) }

//line back-20q/back-20q.gw:415
func remov(q, x int) int {
	t := 1 << x
	mems++
	b := mem[q]
//line back-20q/back-20q.gw:418
	if b&t == 0 {
		return b
	}
	if vbose > 2 {
		fmt.Fprintf(os.Stderr, "(%d: %d번은 %c가 아니다)\n", stackptr, q, letter(q, x))
	}
	bb := b - t
	mems++
	mem[q] = bb
//line back-20q/back-20q.gw:426
	mems++
	stack[stackptr] = q<<8 + b
//line back-20q/back-20q.gw:427
	stackptr++
	if believe3 && bb != 0 && bb&(bb-1) == 0 {
		mems++
		pstack[pstackptr] = q
//line back-20q/back-20q.gw:430
		pstackptr++
	}
	return bb
}

//line back-20q/back-20q.gw:438
func force(q, x int) bool {
	t := 1 << x
	mems++
	b := mem[q]
//line back-20q/back-20q.gw:441
	if b&t == 0 {
		return false
	}
	if b != t {
		if vbose > 2 {
			fmt.Fprintf(os.Stderr, "(%d: %d번은 %c다)\n", stackptr, q, letter(q, x))
		}
		mems++
		mem[q] = t
//line back-20q/back-20q.gw:449
		mems++
		stack[stackptr] = q<<8 + b
//line back-20q/back-20q.gw:450
		stackptr++
		if believe3 {
			mems++
			pstack[pstackptr] = q
//line back-20q/back-20q.gw:453
			pstackptr++
		}
	}
	return true
}

//line back-20q/back-20q.gw:466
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

//line back-20q/back-20q.gw:136
func main() {

//line back-20q/back-20q.gw:193
	var i, j, k, l, p, q, t, u, x, y int
	var reallyBad bool

//line back-20q/back-20q.gw:138

//line back-20q/back-20q.gw:200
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

//line back-20q/back-20q.gw:220
	if falsity[6] != 0 {
		if vbose != 0 {
			fmt.Fprintln(os.Stderr, "6번은 틀릴 수가 없다.")
		}
		goto done
	}

//line back-20q/back-20q.gw:139

//line back-20q/back-20q.gw:333
	for q = 1; q <= 20; q++ {
		mems++
		mem[q] = AA + BB + CC + DD + EE
//line back-20q/back-20q.gw:335
	}

//line back-20q/back-20q.gw:140

//line back-20q/back-20q.gw:580
	l, stackptr = 1, 0
b2:
	nodes++
	profile[l]++
	if mems >= thresh {

//line back-20q/back-20q.gw:679
		fmt.Fprintf(os.Stderr, "mem %d 지난 뒤: l=%d, stackptr=%d\n", mems, l, stackptr)
		thresh += delta

//line back-20q/back-20q.gw:586
	}
	if l > 20 {

//line back-20q/back-20q.gw:718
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

//line back-20q/back-20q.gw:696
		for q = 1; q <= 20; q++ {
			mems++
			if mem[tag+q] == 0 {
				continue
			}
			mems += 2
			x = rho[mem[q]]
//line back-20q/back-20q.gw:702
			mems++
			u = falsity[q]
//line back-20q/back-20q.gw:703
			if vbose > 1 {
				fmt.Fprintf(os.Stderr, "%d%c 확인\n", q, letter(q, x))
			}
			switch pack(u, q, x) {

//line back-20q/back-20q.gw:807
			case pack(1, 1, E):
				if ne(4, AA) && eq(5, AA) {
					goto b5
				}

//line back-20q/back-20q.gw:841
			case pack(1, 2, B), pack(1, 2, C), pack(1, 2, D), pack(1, 2, E):
				k = nextsame[x]
				for i = 4; i < k; i++ {
					if eq(i, 1<<x) {
						break // 더 앞에서 같은 답이 나오니 주장은 거짓
					}
				}
				if i == k && eq(k, 1<<x) {
					goto b5
				}

//line back-20q/back-20q.gw:875
			case pack(1, 3, A), pack(1, 3, B), pack(1, 3, C), pack(1, 3, D), pack(1, 3, E):
				mems++
				for i = 15; i < 20; i++ {
					mems++
					if (mem[i] == mem[i+1]) != (i == 15+x) {
						break
					}
				}
				if i < 20 {
					break // 주장과 어긋나는 곳이 벌써 있다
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

//line back-20q/back-20q.gw:935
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

//line back-20q/back-20q.gw:1012
			case pack(0, 7, A), pack(0, 7, B), pack(0, 7, C), pack(0, 7, D), pack(0, 7, E),
				pack(1, 7, A), pack(1, 7, B), pack(1, 7, C), pack(1, 7, D), pack(1, 7, E):
				mems++
				j = dist[x]
//line back-20q/back-20q.gw:1015
				for i = 0; i < 5; i++ {
					mems++
					if dist[i] > j {
						break
					}
				}
				if clash(u, i == 5) {
					goto b5
				}

//line back-20q/back-20q.gw:1033
			case pack(0, 8, A), pack(0, 8, B), pack(0, 8, C), pack(0, 8, D), pack(0, 8, E),
				pack(1, 8, A), pack(1, 8, B), pack(1, 8, C), pack(1, 8, D), pack(1, 8, E):
				for i = 0; i < 5; i++ {
					mems++
					tie[i] = 0
//line back-20q/back-20q.gw:1037
				}

//line back-20q/back-20q.gw:1045
				for i = 0; i < 5; i++ {
					for j = i + 1; j < 5; j++ {
						mems += 2
						if dist[i] == dist[j] {
							mems += 2
							tie[i], tie[j] = 1, 1
						}
					}
				}

//line back-20q/back-20q.gw:1039

//line back-20q/back-20q.gw:1056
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

//line back-20q/back-20q.gw:1040
				if clash(u, j == dist[x]) {
					goto b5
				}

//line back-20q/back-20q.gw:1075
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

//line back-20q/back-20q.gw:1133
			case pack(0, 11, A), pack(0, 11, B), pack(0, 11, C), pack(0, 11, D), pack(0, 11, E),
				pack(1, 11, A), pack(1, 11, B), pack(1, 11, C), pack(1, 11, D), pack(1, 11, E):
				mems++
				if clash(u, dist[D] == x+2) {
					goto b5
				}

//line back-20q/back-20q.gw:1153
			case pack(0, 12, A), pack(0, 12, B), pack(0, 12, C), pack(0, 12, D),
				pack(1, 12, A), pack(1, 12, B), pack(1, 12, C), pack(1, 12, D):
				mems += 2
				if clash(u, dist[x]-1 == dist[x+1]) {
					goto b5
				}
			case pack(0, 12, E), pack(1, 12, E):
				mems++
				j = dist[E] - 1
//line back-20q/back-20q.gw:1161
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

//line back-20q/back-20q.gw:1178
			case pack(0, 13, A), pack(0, 13, B), pack(0, 13, C), pack(0, 13, D), pack(0, 13, E),
				pack(1, 13, A), pack(1, 13, B), pack(1, 13, C), pack(1, 13, D), pack(1, 13, E):
				mems++
				if clash(u, dist[E] == 5-x) {
					goto b5
				}

//line back-20q/back-20q.gw:1193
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

//line back-20q/back-20q.gw:1255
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

//line back-20q/back-20q.gw:1287
			case pack(0, 15, C), pack(1, 15, C):
				holds := ne(1, AA) && ne(3, AA) && ne(5, AA) && ne(7, AA) && ne(9, AA) &&
					eq(11, AA) && ne(13, AA) && ne(17, AA) && ne(19, AA)
				if clash(u, !holds) { // 주장은 ``집합이 $\{11\}$이 아니다''
					goto b5
				}

//line back-20q/back-20q.gw:1316
			case pack(0, 16, C), pack(0, 16, D), pack(1, 16, C), pack(1, 16, D):
				mems++
				if clash(u, mem[8] == mem[q16same[x]]) {
					goto b5
				}

//line back-20q/back-20q.gw:1436
			case pack(1, 19, A), pack(1, 19, C), pack(1, 19, D), pack(1, 19, E):
				k = 14 + x
				holds := eq(k, BB)
				for i = k + 1; holds && i <= 18; i++ {
					holds = ne(i, BB)
				}
				if holds {
					goto b5
				}

//line back-20q/back-20q.gw:708
			default:
				fmt.Fprintf(os.Stderr, "있을 수 없는 미룬 경우 %d%c!\n", q, letter(q, x))
				os.Exit(1)
			}
		}

//line back-20q/back-20q.gw:748
		count++
		fmt.Printf("%d: ", count)
		for q = 1; q <= 20; q++ {
			fmt.Printf("%c", letter(q, rho[mem[q]]))
		}
		fmt.Println()

//line back-20q/back-20q.gw:714
		goto b5

//line back-20q/back-20q.gw:589
	}
	mems += 2
	q = order[l]
	u = falsity[q]
//line back-20q/back-20q.gw:591
	mems++
	y = mem[q]
//line back-20q/back-20q.gw:592
b3:
	if y == 0 {
		fmt.Fprintln(os.Stderr, "어리둥절하다!")
		os.Exit(1)
	}
	p = stackptr
	mems++
	x = rho[y]
//line back-20q/back-20q.gw:599
	pstackptr = 0
	if vbose > 1 {
		fmt.Fprintf(os.Stderr, "레벨 %d(%d), %d%c 시도\n", l, p, q, letter(q, x))
	}
	switch pack(u, q, x) {

//line back-20q/back-20q.gw:772
	case pack(0, 1, A):
		goto okay
	case pack(0, 1, B), pack(0, 1, C), pack(0, 1, D), pack(0, 1, E):
		if !denyRange(A, 1, x) || !force(x+1, A) {
			goto bad
		}
		goto okay

//line back-20q/back-20q.gw:788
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

//line back-20q/back-20q.gw:818
	case pack(0, 2, A), pack(0, 2, B), pack(0, 2, C), pack(0, 2, D), pack(0, 2, E):
		k = nextsame[x]
		if !denyRange(x, 3, k-1) || !force(k, x) {
			goto bad
		}
		goto okay

//line back-20q/back-20q.gw:829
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

//line back-20q/back-20q.gw:863
	case pack(0, 3, A), pack(0, 3, B), pack(0, 3, C), pack(0, 3, D), pack(0, 3, E):
		loguy, higuy = 15+x, 16+x
		goto okay
	case pack(1, 3, A), pack(1, 3, B), pack(1, 3, C), pack(1, 3, D), pack(1, 3, E):
		goto postpone

//line back-20q/back-20q.gw:904
	case pack(0, 4, A), pack(0, 4, B), pack(0, 4, C), pack(0, 4, D), pack(0, 4, E):
		if !force(same4[x][0], x) || !force(same4[x][1], x) {
			goto bad
		}
		goto okay

//line back-20q/back-20q.gw:914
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

//line back-20q/back-20q.gw:959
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

//line back-20q/back-20q.gw:981
	case pack(0, 6, A), pack(0, 6, B), pack(0, 6, C), pack(0, 6, D), pack(0, 6, E):
		goto okay
	case pack(1, 6, A), pack(1, 6, B), pack(1, 6, C), pack(1, 6, D), pack(1, 6, E):
		goto bad

//line back-20q/back-20q.gw:989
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

//line back-20q/back-20q.gw:1104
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

//line back-20q/back-20q.gw:1220
	case pack(0, 15, A), pack(0, 15, E):
		goto bad
	case pack(1, 15, A), pack(1, 15, E):
		goto okay

//line back-20q/back-20q.gw:1229
	case pack(0, 15, B), pack(0, 15, D):
		i, j = 9, 13
		if x == D {
			i, j = 13, 9
		}
		if !force(i, A) || !denyAll(A, 11, j, 1, 3, 5, 7, 17, 19) {
			goto bad
		}
		goto okay

//line back-20q/back-20q.gw:1244
	case pack(0, 15, C), pack(1, 15, B), pack(1, 15, D):
		if eq(3, AA) {
			goto okay
		}
		goto postpone
	case pack(1, 15, C):
		goto postpone

//line back-20q/back-20q.gw:1300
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

//line back-20q/back-20q.gw:1334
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

//line back-20q/back-20q.gw:1374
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

//line back-20q/back-20q.gw:1415
	case pack(0, 19, B):
		goto bad
	case pack(0, 19, A), pack(0, 19, C), pack(0, 19, D), pack(0, 19, E):
		k = 14 + x
		if !force(k, B) || !denyRange(B, k+1, 18) || !deny(20, B) {
			goto bad
		}
		goto okay

//line back-20q/back-20q.gw:1427
	case pack(1, 19, B):
		goto okay
	case pack(1, 19, A), pack(1, 19, C), pack(1, 19, D), pack(1, 19, E):
		if eq(20, BB) {
			goto okay
		}
		goto postpone

//line back-20q/back-20q.gw:1457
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

//line back-20q/back-20q.gw:605
	default:
		fmt.Fprintf(os.Stderr, "있을 수 없는 경우 %d%c!\n", q, letter(q, x))
		os.Exit(1)
	}

//line back-20q/back-20q.gw:614
postpone:
	mems += 2
	mem[tag+q] = 1
	stack[stackptr] = (q + tag) << 8
//line back-20q/back-20q.gw:616
	stackptr++
	if vbose > 1 {
		fmt.Fprintf(os.Stderr, "(%d: %d%c를 미룬다)\n", stackptr-1, q, letter(q, x))
	}
okay:
	if !force(q, x) {
		goto bad
	}

//line back-20q/back-20q.gw:531
	for pstackptr != 0 {
		pstackptr--
		mems++
		t = pstack[pstackptr]
//line back-20q/back-20q.gw:534
		mems += 2
		j = rho[mem[t]]
//line back-20q/back-20q.gw:535
		if vbose > 3 {
			fmt.Fprintf(os.Stderr, "(%d%c에서 퍼뜨린다)\n", t, 'A'+j)
		}

//line back-20q/back-20q.gw:546
		if t == loguy {
			if !force(t+1, j) {
				goto bad
			}
		} else if t < 20 {
			if !deny(t+1, j) {
				goto bad
			}
		}

//line back-20q/back-20q.gw:539

//line back-20q/back-20q.gw:557
		if t == higuy {
			if !force(t-1, j) {
				goto bad
			}
		} else if t > 1 {
			if !deny(t-1, j) {
				goto bad
			}
		}

//line back-20q/back-20q.gw:540
	}

//line back-20q/back-20q.gw:625
	mems++
	frame[l] = p
//line back-20q/back-20q.gw:626
	l++
	goto b2

//line back-20q/back-20q.gw:634
bad:
	if reallyBad {
		reallyBad = false // |x|를 고를 수도, 안 고를 수도 없다
		goto b5
	}
	for stackptr > p {

//line back-20q/back-20q.gw:674
		mems++
		stackptr--
//line back-20q/back-20q.gw:675
		t = stack[stackptr]
		mems++
		mem[t>>8] = t & 0x1f

//line back-20q/back-20q.gw:641
	}
b4:
	reallyBad = true
	pstackptr = 0
	if !deny(q, x) { // |x|가 마지막 보기였다면 여기서 물러선다
		goto bad
	}

//line back-20q/back-20q.gw:531
	for pstackptr != 0 {
		pstackptr--
		mems++
		t = pstack[pstackptr]
//line back-20q/back-20q.gw:534
		mems += 2
		j = rho[mem[t]]
//line back-20q/back-20q.gw:535
		if vbose > 3 {
			fmt.Fprintf(os.Stderr, "(%d%c에서 퍼뜨린다)\n", t, 'A'+j)
		}

//line back-20q/back-20q.gw:546
		if t == loguy {
			if !force(t+1, j) {
				goto bad
			}
		} else if t < 20 {
			if !deny(t+1, j) {
				goto bad
			}
		}

//line back-20q/back-20q.gw:539

//line back-20q/back-20q.gw:557
		if t == higuy {
			if !force(t-1, j) {
				goto bad
			}
		} else if t > 1 {
			if !deny(t-1, j) {
				goto bad
			}
		}

//line back-20q/back-20q.gw:540
	}

//line back-20q/back-20q.gw:649
	reallyBad = false
	y -= 1 << x // 이제 |y|는 |mem[q]|와 같아야 한다
	if y != mem[q] {
		fmt.Fprintln(os.Stderr, "내가 망쳤다!")
		os.Exit(1)
	}
	goto b3

//line back-20q/back-20q.gw:661
b5:
	l--
	if l != 0 {
		mems += 2
		q = order[l]
		u = falsity[q]
//line back-20q/back-20q.gw:665
		mems++
		p = frame[l]
//line back-20q/back-20q.gw:666
		for stackptr > p {

//line back-20q/back-20q.gw:674
			mems++
			stackptr--
//line back-20q/back-20q.gw:675
			t = stack[stackptr]
			mems++
			mem[t>>8] = t & 0x1f

//line back-20q/back-20q.gw:668
		}
		mems += 2
		y = mem[q]
		x = rho[y]
//line back-20q/back-20q.gw:670
		goto b4
	}

//line back-20q/back-20q.gw:141
done:

//line back-20q/back-20q.gw:683
	fmt.Fprintf(os.Stderr, "모두 해서 답 %d가지 (mem %d, 노드 %d).\n", count, mems, nodes)
	if vbose != 0 {
		fmt.Fprintln(os.Stderr, "레벨별 노드 수:          1")
		for k = 2; k <= 21; k++ {
			fmt.Fprintf(os.Stderr, "%19d\n", profile[k])
		}
	}

//line back-20q/back-20q.gw:143
}
