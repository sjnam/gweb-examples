//line back-pdi/back-pdi.gw:37
package main

import (
	"fmt"
	"os"
	"strconv"
)

const (
	maxm    = 1000
	maxdigs = 1 + maxm/15 // 다중정밀 수 하나가 차지하는 8바이트 워드 수
)

//line back-pdi/back-pdi.gw:79
var (
	m       int                    // 명령줄에서 받는 거듭제곱 차수
	mdigs   int                    // 다중정밀 산술이 실제로 쓰는 워드 수
	vbose   int                    // 얼마나 수다스럽게 굴 것인가
	count   int                    // 지금까지 찾은 해의 수
	nodes   int64                  // 방문한 탐색 노드 수
	mems    int64                  // 헤아린 계산기 이용 횟수(mem)
	thresh  int64 = 10_000_000_000 // 다음 중간 보고 시점
	profile [maxm + 3]int64

//line back-pdi/back-pdi.gw:88
)

//line back-pdi/back-pdi.gw:246
var (
	table [maxm + 2][10][maxdigs]uint64 // 미리 계산한 $j\cdot k^m$의 표
	z     [maxdigs]uint64               // 큰 수를 담는 임시 버퍼
)

//line back-pdi/back-pdi.gw:400
var (
	dist   [maxm + 3][16]int
	pdist  [maxm + 3][16]int
	a      [maxm + 3][maxdigs]uint64
	b      [maxm + 3][maxdigs]uint64
	sig    [maxm + 3][maxdigs]uint64
	x      [maxm + 3]int
	rsave  [maxm + 3]int
	tsave  [maxm + 3]int
	pdsave [maxm + 3]int

//line back-pdi/back-pdi.gw:410
)

//line back-pdi/back-pdi.gw:117
func add(p, q, r []uint64) { // |p|와 |q|를 더해 |r|에
	var c uint64
	for k := 0; k < mdigs; k++ {

//line back-pdi/back-pdi.gw:135
		mems++
		x := p[k] + c // |x|는 이제 비십진 니블을 가질 수 있다
//line back-pdi/back-pdi.gw:136
		mems++
		y := q[k] + 0x666666666666666 // 니블 사이 자리올림은 아직 없다
//line back-pdi/back-pdi.gw:137
		tt := x + y
		w := (tt ^ x ^ y) & 0x1111111111111110 // 니블 사이 자리올림이 여기서 드러난다
		w = (w ^ 0x1111111111111110) >> 3
		tt -= w + (w << 1) // 자리올림 없던 곳에서 $6$을 뺀다
		mems++
		r[k] = tt & 0xfffffffffffffff
//line back-pdi/back-pdi.gw:142
		c = tt >> 60

//line back-pdi/back-pdi.gw:121
	}
	if c != 0 { // 일어나서는 안 되는 일이다
		fmt.Fprintf(os.Stderr, "넘침!\n")
		os.Exit(999)
	}
}

//line back-pdi/back-pdi.gw:207
func kmult(k int, a []uint64) { // |a|를 $k$배로
	switch k {
	case 8:
		add(a, a, a)
		fallthrough
	case 4:
		add(a, a, a)
		fallthrough
	case 2:
		add(a, a, a)
	case 6:
		add(a, a, a)
		fallthrough
	case 3:
		add(a, a, z[:])
		add(a, z[:], a)
//line back-pdi/back-pdi.gw:222
	case 5:
		add(a, a, z[:])
		add(z[:], z[:], z[:])
		add(a, z[:], a)
//line back-pdi/back-pdi.gw:224
	case 9:
		add(a, a, z[:])
		add(z[:], z[:], z[:])
		add(z[:], z[:], z[:])
		add(a, z[:], a)
//line back-pdi/back-pdi.gw:226
	case 7:
		add(a, a, z[:])
		add(a, z[:], z[:])
		add(z[:], z[:], z[:])
		add(a, z[:], a)
//line back-pdi/back-pdi.gw:228
	case 0, 1:
	}
}

//line back-pdi/back-pdi.gw:253
func nybb(num []uint64, p int) int {
	return int((num[p/15] >> (4 * (p % 15))) & 0xf)
}

//line back-pdi/back-pdi.gw:260
func printnum(num []uint64, t int) {
	for k := m; k >= 0; k-- {
		if t == k {
			fmt.Fprint(os.Stderr, "|")
		}
		fmt.Fprintf(os.Stderr, "%d", nybb(num, k))
	}
}

//line back-pdi/back-pdi.gw:53
func main() {
	var (
		j, k, l, p, r, t, pd, alt, blt, xl int
		change                             bool
	)

//line back-pdi/back-pdi.gw:93
	var perr error
	if len(os.Args) >= 2 {
		m, perr = strconv.Atoi(os.Args[1])
	}
	if len(os.Args) < 2 || perr != nil {
		fmt.Fprintf(os.Stderr, "사용법: %s m [프로파일] [자세히] [더자세히]\n", os.Args[0])
		os.Exit(1)
	}
	vbose = len(os.Args) - 2
	if m < 2 || m > maxm {
		fmt.Fprintf(os.Stderr, "m은 2와 %d 사이여야 합니다 (%d은 안 됩니다)!\n", maxm, m)
		os.Exit(2)
	}
	mdigs = 1 + m/15

//line back-pdi/back-pdi.gw:59

//line back-pdi/back-pdi.gw:235
	for k = 1; k < 10; k++ {
		table[1][k][0] = uint64(k)
		for j = 2; j <= m; j++ {
			kmult(k, table[1][k][:]) // $k^m$을 만든다
		}
		for j = 2; j <= m+1; j++ {
			add(table[1][k][:], table[j-1][k][:], table[j][k][:]) // $j\cdot k^m$
		}
	}

//line back-pdi/back-pdi.gw:60

//line back-pdi/back-pdi.gw:414
	l = 1
	pd = 0
	pdsave[1] = 0
	alt = 0
	blt = 9
	t = m
	r = m + 1
	xl = 9
	profile[1] = 1
	goto b3

//line back-pdi/back-pdi.gw:300
b2:
	profile[l]++
	nodes++
//line back-pdi/back-pdi.gw:302

//line back-pdi/back-pdi.gw:353
	if mems >= thresh {
		thresh += 10_000_000_000
		fmt.Fprintf(os.Stderr, "%d mem 지난 뒤:", mems)
		for k = 2; k <= l; k++ {
			fmt.Fprintf(os.Stderr, " %d", profile[k])
		}
		fmt.Fprintf(os.Stderr, "\n")
	}

//line back-pdi/back-pdi.gw:303

//line back-pdi/back-pdi.gw:428
	for k = 0; k < 10; k++ {
		pdist[l][k] = pdist[l-1][k]
		if k == xl {
			dist[l][k] = dist[l-1][k] + 1
		} else {
			dist[l][k] = dist[l-1][k]
		}
	}

//line back-pdi/back-pdi.gw:304
	mems += 2
	mems += 2 // 팩킹했다면 |pdist|와 |dist|를 옮기는 데 드는 두 mem씩
//line back-pdi/back-pdi.gw:305
	if pd != 0 {

//line back-pdi/back-pdi.gw:576
		if vbose > 1 {
			fmt.Fprintf(os.Stderr, "레벨 %d, 그 %d는 강제되었다\n", l, xl)
		}
		for k = 0; k < mdigs; k++ {
			mems += 2
			sig[l][k] = sig[l-1][k]
//line back-pdi/back-pdi.gw:581
		}
		pd--
		if pd != 0 {
			goto move
		}

//line back-pdi/back-pdi.gw:307
	} else {
		if r == 0 {
			goto b5 // 새 자릿수 |xl|을 받아들일 자리가 없다
		}
		r--
		add(sig[l-1][:], table[1][xl][:], sig[l][:])
	}
	if l > m+1 {

//line back-pdi/back-pdi.gw:447
		count++
		fmt.Printf("%d: ", count)
		for k = 1; k <= m+1; k++ {
			fmt.Printf("%d", x[k])
		}
		fmt.Printf("->")
		for k = m; k >= 0; k-- {
			fmt.Printf("%d", nybb(sig[l][:], k))
		}
		fmt.Printf("\n")
		goto b5

//line back-pdi/back-pdi.gw:316
	}

//line back-pdi/back-pdi.gw:321
b3:
	if vbose > 1 {
		fmt.Fprintf(os.Stderr, "레벨 %d, %d 시도 (mem %d)\n", l, xl, mems)
	}

//line back-pdi/back-pdi.gw:463
loop:
	if t >= 0 {
		change = false

//line back-pdi/back-pdi.gw:488
		if blt < xl {
			if r == 0 {
				goto b5
			}
			add(sig[l][:], table[1][alt][:], a[l][:]) // $a_l\gets|sig[l]|+|alt|^m$
			add(sig[l][:], table[1][blt][:], b[l][:])
			add(b[l][:], table[r-1][xl][:], b[l][:]) // $b_l\gets|sig[l]|+|blt|^m+(r-1)|xl|^m$
		} else {
			for k = 0; k < mdigs; k++ {
				mems += 2
				a[l][k] = sig[l][k] // $a_l\gets|sig[l]|$
//line back-pdi/back-pdi.gw:498
			}
			add(sig[l][:], table[r][xl][:], b[l][:]) // $b_l\gets|sig[l]|+r\cdot|xl|^m$
		}

//line back-pdi/back-pdi.gw:504
		mems++
		if alt != nybb(a[l][:], t) {
			if alt > nybb(a[l][:], t) {
				fmt.Fprintf(os.Stderr, "혼란 (a가 줄었다)!\n")
				os.Exit(13)
			}
			alt = nybb(a[l][:], t)
			if blt < xl {
				change = true
			}
		}
		mems++
		if blt != nybb(b[l][:], t) {
			if blt < nybb(b[l][:], t) {
				fmt.Fprintf(os.Stderr, "혼란 (b가 늘었다)!\n")
				os.Exit(14)
			}
			blt = nybb(b[l][:], t)
			if blt < xl {
				change = true
			}
		}

//line back-pdi/back-pdi.gw:467
		if vbose > 2 {
			fmt.Fprint(os.Stderr, " a=")
			printnum(a[l][:], t)
			fmt.Fprint(os.Stderr, ",b=")
			printnum(b[l][:], t)
			fmt.Fprint(os.Stderr, "\n")
		}
		if change {
			goto loop // $a_l$이나 $b_l$, 또는 둘 다 개선되었다
		}
		for alt == blt {

//line back-pdi/back-pdi.gw:535
			mems++
			p = pdist[l][blt]
//line back-pdi/back-pdi.gw:536
			if blt >= xl {
				mems++
				if p < dist[l][blt] {
					goto okay // ``필요한'' |goto|다!
				}
				if blt > xl {
					goto b5 // 이런, 그 자릿수는 이미 다 찼다
				}
				pd = p + 1 - dist[l][blt] // |pd|가 (아직 아니었다면) 양수가 된다
			}
			r--
			if r < 0 {
				goto b5
			}
			add(sig[l][:], table[1][blt][:], sig[l][:]) // |xl|보다 작은, 새로 알게 된 자릿수
		okay:
			mems++
			pdist[l][blt] = p + 1
//line back-pdi/back-pdi.gw:553
			t--
			change = true
			if t < 0 {
				break
			}
			mems += 2
			alt = nybb(a[l][:], t)
			blt = nybb(b[l][:], t)

//line back-pdi/back-pdi.gw:479
		}
		if change {
			goto loop
		}
	}

//line back-pdi/back-pdi.gw:326
move:

//line back-pdi/back-pdi.gw:438
	mems += 2
	tsave[l] = t
	rsave[l] = r
//line back-pdi/back-pdi.gw:439
	mems++
	pdsave[l] = pd
//line back-pdi/back-pdi.gw:440
	mems++
	x[l] = xl
//line back-pdi/back-pdi.gw:441
	l++
	goto b2

//line back-pdi/back-pdi.gw:333
b4:
	if xl != 0 {
		xl--
		mems++
		pd = pdist[l][xl] // |dist[l][xl]|은 $0$이었다
//line back-pdi/back-pdi.gw:337
		goto b3
	}
b5:
	l--
	if l != 0 {
		mems++
		pd = pdsave[l]
//line back-pdi/back-pdi.gw:343
		if pd != 0 {
			goto b5
		}

//line back-pdi/back-pdi.gw:561
		mems += 2
		t = tsave[l]
		r = rsave[l]
//line back-pdi/back-pdi.gw:562
		if t >= 0 {
			mems += 2
			alt = nybb(a[l][:], t)
			blt = nybb(b[l][:], t)
		} else {
			alt = 9
			blt = 9
		}
		mems++
		xl = x[l]

//line back-pdi/back-pdi.gw:347
		goto b4
	}

//line back-pdi/back-pdi.gw:61
	fmt.Fprintf(os.Stderr, "m=%d에 대해 해가 모두 %d개 (노드 %d개, mem %d개).\n",
		m, count, nodes, mems)
	if vbose > 0 { /*line back-pdi/back-pdi.gw:589*/
		fmt.Fprintf(os.Stderr, "프로파일:          1\n")
//line back-pdi/back-pdi.gw:590
		for k = 2; k <= m+2; k++ {
			fmt.Fprintf(os.Stderr, "%19d\n", profile[k])
		} /*line back-pdi/back-pdi.gw:63*/
	}
//line back-pdi/back-pdi.gw:64
}
