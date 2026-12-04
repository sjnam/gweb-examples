//line back-commafree4/back-commafree4.gw:35
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

//line back-commafree4/back-commafree4.gw:120
const (
	maxm       = 7 // 안타깝게도 $m=5$조차 이미 너무 느리다
	maxmmmm    = maxm * maxm * maxm * maxm
	maxclasses = (maxmmmm - maxm*maxm) / 4
	ustacksize = 1000000

//line back-commafree4/back-commafree4.gw:125
)

//line back-commafree4/back-commafree4.gw:309
const (
	green = 2
	red   = 0
	blue  = 1

//line back-commafree4/back-commafree4.gw:313
)

//line back-commafree4/back-commafree4.gw:630
const sanityChecking = false // 버그가 의심되면 |true|로 바꾼다

//line back-commafree4/back-commafree4.gw:927
const sthresh = 1 // 양수여야 한다

//line back-commafree4/back-commafree4.gw:763
type frame struct {
	cls   int // 이 층에서 다룬 동치류 번호
	x     int // 그 동치류에서 고른 낱말, 동치류를 빼면 $-1$
	slack int // 동치류를 앞으로 몇 개 더 빼도 되나?
	uptr  int // 물러설 때 |undo|에 몇 항목을 남겨야 하나?
}

//line back-commafree4/back-commafree4.gw:131
var (
	m, goal             int                                  // 명령줄 매개변수
	nodes               uint64                               // 찾기 나무의 크기
	thresh              uint64                 = 10000000000 // 다음 보고 시점
	profile             [maxclasses + 3]uint64               // 찾기 나무의 층별 너비
	count               int                                  // 지금까지 찾은 해의 수
	maxstack, maxpoison int                                  // 이 목록들이 얼마나 커졌나?
	vbose               int                                  // 수다의 정도
	out                 = bufio.NewWriter(os.Stdout)

//line back-commafree4/back-commafree4.gw:140
)

//line back-commafree4/back-commafree4.gw:237
var (
	mem      [1 << 16]int
	undo     [ustacksize]int
	uptr     int // |undo|에 지금 든 항목 수
	stamp    [1 << 16]uint32
	curstamp uint32

//line back-commafree4/back-commafree4.gw:243
)

//line back-commafree4/back-commafree4.gw:280
var (
	hexconv [1 << 16]int // 16진에서 $m$진으로 바꾸는 표
	mconv   [maxmmmm]int // 그 거꾸로(진단에서만 쓴다)
)

//line back-commafree4/back-commafree4.gw:435
var (
	mmmm                                                                 int // $m^4$
	maxl                                                                 int // $(m^4-m^2)/4$
	p1offset, p2offset, p3offset, s1offset, s2offset, s3offset, cloffset int
	aa                                                                   [5]int          // 알고리즘 7.2.1.1F의 작업 배열
	cl                                                                   [maxmmmm]int    // 동치류 번호
	clrep                                                                [maxclasses]int // 동치류의 대표(16진 수로)
	classes                                                              int             // 지금까지 찾은 동치류의 수
)

//line back-commafree4/back-commafree4.gw:729
var poison int

//line back-commafree4/back-commafree4.gw:775
var (
	move    [maxclasses + 1]frame // 층마다의 기본 정보
	clfree  [maxclasses]int       // 어느 동치류가 남았나?
	freeptr int                   // 남은 동치류의 수
	ifree   [maxclasses]int       // 이 동치류는 |clfree|의 어디 있나?
)

//line back-commafree4/back-commafree4.gw:175
func usage() {
	fmt.Fprintf(os.Stderr,
		"사용법: %s m goal [profile] [verbose] [extraverbose]\n", os.Args[0])
	os.Exit(1)
}

func confusion(s string) {
	fmt.Fprintf(os.Stderr, "헷갈린다(%s)!\n", s)
	os.Exit(66)
}

//line back-commafree4/back-commafree4.gw:204
func store(a, x int) uint64 {
	if stamp[a] == curstamp {
		mem[a] = x
		return 2
	}
	stamp[a] = curstamp
	undo[uptr] = a<<16 + mem[a]
	uptr++
	if uptr > maxstack {
		maxstack = uptr
		if maxstack >= ustacksize {
			fmt.Fprintf(os.Stderr, "스택이 넘쳤다(ustacksize=%d)!\n", ustacksize)
			os.Exit(9)
		}
	}
	mem[a] = x
	return 5
}

//line back-commafree4/back-commafree4.gw:380
func p1(x int) int { return hexconv[x&0xf000] }

//line back-commafree4/back-commafree4.gw:381
func p2(x int) int { return hexconv[x&0xff00] }

//line back-commafree4/back-commafree4.gw:382
func p3(x int) int { return hexconv[x&0xfff0] }

//line back-commafree4/back-commafree4.gw:383
func s1(x int) int { return hexconv[(x&0x000f)<<12] }

//line back-commafree4/back-commafree4.gw:384
func s2(x int) int { return hexconv[(x&0x00ff)<<8] }

//line back-commafree4/back-commafree4.gw:385
func s3(x int) int { return hexconv[(x&0x0fff)<<4] }

//line back-commafree4/back-commafree4.gw:408
func insert(x, alpha, del, off int) {
	ploc := del + off       // 목록이 여기서 시작한다
	p := mem[ploc+mmmm]     // |p|는 목록의 지금 포인터다
	mem[p] = x              // 목록에는 16진 꼴을 넣는다
	mem[off-mmmm+alpha] = p // 역목록에 그 자리를 적는다
	mem[ploc+mmmm] = p + 1  // 목록의 길이를 늘린다
}

//line back-commafree4/back-commafree4.gw:551
func decode_list(p int) {
	alpha := p % mmmm
	x := mconv[alpha]
	switch p / mmmm {
	case 2:
		fmt.Fprintf(os.Stderr, "%x...", x>>12)
	case 5:
		fmt.Fprintf(os.Stderr, "%02x..", x>>8)
	case 8:
		fmt.Fprintf(os.Stderr, "%03x.", x>>4)
	case 11:
		fmt.Fprintf(os.Stderr, "...%x", x>>12)
	case 14:
		fmt.Fprintf(os.Stderr, "..%02x", x>>8)
	case 17:
		fmt.Fprintf(os.Stderr, ".%03x", x>>4)
	case 20:
		fmt.Fprintf(os.Stderr, "[%04x]", clrep[alpha/4])
	default:
		fmt.Fprint(os.Stderr, "???")
	}
}

//line back-commafree4/back-commafree4.gw:584
func print_list(p int) {
	q := mem[p+mmmm]
	fmt.Fprint(os.Stderr, "목록 ")
	decode_list(p)
	fmt.Fprint(os.Stderr, ":")
	if q < p {
		fmt.Fprint(os.Stderr, " .")
	} else {
		for r := p; r < q; r++ {
			fmt.Fprintf(os.Stderr, " %04x", mem[r])
		}
	}
	fmt.Fprintln(os.Stderr)
}

//line back-commafree4/back-commafree4.gw:600
func print_all_lists() {
	for a := 0; a < m; a++ {
		print_list(p1offset + a*m*m*m)
		print_list(s1offset + a*m*m*m)
		for b := 0; b < m; b++ {
			print_list(p2offset + (a*m+b)*m*m)
			print_list(s2offset + (a*m+b)*m*m)
			for c := 0; c < m; c++ {
				print_list(p3offset + ((a*m+b)*m+c)*m)
				print_list(s3offset + ((a*m+b)*m+c)*m)
			}
		}
	}
	for k := 0; k < maxl; k++ {
		print_list(cloffset + 4*k)
	}
}

//line back-commafree4/back-commafree4.gw:640
func bluecheck(loc, off int) {
	for p, q := loc+off, mem[loc+off+mmmm]; p < q; p++ {
		x := mem[p]
		alpha := hexconv[x]
		if mem[alpha] != blue {
			hue := "빨강"
			if mem[alpha] == green {
				hue = "초록"
			}
			fmt.Fprintf(os.Stderr, " 목록 %d의 %04x가 %s이다!\n", loc+off, x, hue)
		}
		if mem[off-mmmm+alpha] != p {
			fmt.Fprintf(os.Stderr,
				" 목록 %d에서 %04x의 역목록 값은 %d가 아니라 %d여야 한다!\n",
				loc+off, x, mem[off-mmmm+alpha], p)
		}
	}
}

//line back-commafree4/back-commafree4.gw:679
func appcheck(x, alpha, del, off int) {
	p := del + off   // 목록이 여기서 시작하고
	q := mem[p+mmmm] // 지금 여기서 끝난다
	if q == p-1 {    // 닫혔다
		return
	}
	if mem[alpha] == green {
		fmt.Fprint(os.Stderr, " 목록 ")
		decode_list(p)
		fmt.Fprintf(os.Stderr, "(%x의 것)이 닫히지 않았다!\n", x)
	} else if r := mem[off-mmmm+alpha]; r < p || r >= q { // |x|가 있어야 할 곳
		fmt.Fprintf(os.Stderr, " %x가 목록 ", x)
		decode_list(p)
		fmt.Fprintln(os.Stderr, "에 없다!")
	}
}

//line back-commafree4/back-commafree4.gw:967
func closelist(p int) uint64 {
	if mem[p+mmmm] != p-1 {
		return 1 + store(p+mmmm, p-1)
	}
	return 1
}

//line back-commafree4/back-commafree4.gw:1220
func rem(alpha, del, off int) uint64 {
	p := del + off
	q := mem[p+mmmm] - 1
	if q < p { // 빈 목록이거나 닫힌 목록이다
		return 1
	}
	c := 1 + store(p+mmmm, q) // 목록을 줄인다
	t := mem[off-mmmm+alpha]  // |x|는 어디 있나?
	c++
	if t != q {
		y := mem[q]                            // 옮길 낱말을 꺼낸다
		c += 1 + store(t, y)                   // |x|의 자리에 |y|를 넣는다
		c += 1 + store(off-mmmm+hexconv[y], t) // 역목록을 고친다
	}
	return c
}

//line back-commafree4/back-commafree4.gw:1241
func redden(x int) uint64 {
	if vbose > 2 {
		fmt.Fprintf(os.Stderr, " 빨강 %04x\n", x)
	}
	alpha := hexconv[x]
	if mem[alpha] != blue {
		confusion("redden")
	}
	c := 1 + store(alpha, red)
	c += 1 + rem(alpha, p1(x), p1offset) // |x|를 제 |p1| 목록에서 뺀다
	c += 1 + rem(alpha, p2(x), p2offset) // |x|를 제 |p2| 목록에서 뺀다
	c += 1 + rem(alpha, p3(x), p3offset) // |x|를 제 |p3| 목록에서 뺀다
	c += 1 + rem(alpha, s1(x), s1offset) // |x|를 제 |s1| 목록에서 뺀다
	c += 1 + rem(alpha, s2(x), s2offset) // |x|를 제 |s2| 목록에서 뺀다
	c += 1 + rem(alpha, s3(x), s3offset) // |x|를 제 |s3| 목록에서 뺀다
	t := cl[alpha]
	c += 1 + rem(alpha, 4*t, cloffset) // |x|를 제 동치류 목록에서 뺀다
	return c
}

//line back-commafree4/back-commafree4.gw:49
func main() {
	var a, b, c, d, i, j, k, l, p, q, r, s, pp, x, y, yy, z, zz int
	var alpha, cls, slack int
	var mems uint64 // 8바이트 메모리 접근 수

//line back-commafree4/back-commafree4.gw:156
	if len(os.Args) < 3 {
		usage()
	}
	var err1, err2 error
	m, err1 = strconv.Atoi(os.Args[1])
	goal, err2 = strconv.Atoi(os.Args[2])
	if err1 != nil || err2 != nil {
		usage()
	}
	if m < 2 || m > maxm {
		fmt.Fprintf(os.Stderr, "m은 2부터 %d까지여야 한다(%d는 안 된다)!\n", maxm, m)
		os.Exit(2)
	}
	vbose = len(os.Args) - 3

//line back-commafree4/back-commafree4.gw:54

//line back-commafree4/back-commafree4.gw:289
	for a = 0; a < m; a++ {
		for b = 0; b < m; b++ {
			for c = 0; c < m; c++ {
				for d = 0; d < m; d++ {
					alpha, x = ((a*m+b)*m+c)*m+d, a<<12+b<<8+c<<4+d
					mems++
					hexconv[x], mconv[alpha] = alpha, x
				}
			}
		}
	}

//line back-commafree4/back-commafree4.gw:530
	mmmm = m * m * m * m
	for k = 0; k < mmmm; k++ {
		mems++
		mem[k] = red
//line back-commafree4/back-commafree4.gw:533
	}
	maxl = (mmmm - m*m) >> 2
	if goal < maxl-m*(m-1) || goal > maxl {
		fmt.Fprintf(os.Stderr, "목표는 %d부터 %d까지여야 한다(%d는 안 된다)!\n",
			maxl-m*(m-1), maxl, goal)
		os.Exit(3)
	}
	p1offset, p2offset, p3offset = 2*mmmm, 5*mmmm, 8*mmmm
	s1offset, s2offset, s3offset = 11*mmmm, 14*mmmm, 17*mmmm
	cloffset = 20 * mmmm

//line back-commafree4/back-commafree4.gw:390
	for a = 0; a < m; a++ {
		mems++
		mem[p1offset+mmmm+a*m*m*m] = p1offset + a*m*m*m
//line back-commafree4/back-commafree4.gw:392
		mems++
		mem[s1offset+mmmm+a*m*m*m] = s1offset + a*m*m*m
//line back-commafree4/back-commafree4.gw:393
		for b = 0; b < m; b++ {
			mems++
			mem[p2offset+mmmm+(a*m+b)*m*m] = p2offset + (a*m+b)*m*m
//line back-commafree4/back-commafree4.gw:395
			mems++
			mem[s2offset+mmmm+(a*m+b)*m*m] = s2offset + (a*m+b)*m*m
//line back-commafree4/back-commafree4.gw:396
			for c = 0; c < m; c++ {
				mems++
				mem[p3offset+mmmm+((a*m+b)*m+c)*m] = p3offset + ((a*m+b)*m+c)*m
//line back-commafree4/back-commafree4.gw:398
				mems++
				mem[s3offset+mmmm+((a*m+b)*m+c)*m] = s3offset + ((a*m+b)*m+c)*m
//line back-commafree4/back-commafree4.gw:399
			}
		}
	}

//line back-commafree4/back-commafree4.gw:457
	mems++
	aa[0], j, classes = -1, 1, 0 // F1
//line back-commafree4/back-commafree4.gw:458
	for {
		if j == 4 { // F2

//line back-commafree4/back-commafree4.gw:492
			for i = 0; i < 4; i++ {
				for x, k = 0, 0; k < 4; k++ {
					x = x<<4 + aa[1+(i+k)%4]
				}
				mems++
				alpha = hexconv[x]
//line back-commafree4/back-commafree4.gw:497
				if i == 0 {
					clrep[classes] = x
				}
				if x != 0x0100 && x != 0x1000 { // 위를 보라
					mems++
					mem[alpha] = blue
//line back-commafree4/back-commafree4.gw:502
					mems++
					mem[i+4*classes+cloffset] = x
//line back-commafree4/back-commafree4.gw:503
					mems++
					mem[cloffset-mmmm+alpha] = i + 4*classes + cloffset
//line back-commafree4/back-commafree4.gw:504

//line back-commafree4/back-commafree4.gw:420
					mems += 5
					insert(x, alpha, p1(x), p1offset)
//line back-commafree4/back-commafree4.gw:421
					mems += 5
					insert(x, alpha, p2(x), p2offset)
//line back-commafree4/back-commafree4.gw:422
					mems += 5
					insert(x, alpha, p3(x), p3offset)
//line back-commafree4/back-commafree4.gw:423
					mems += 5
					insert(x, alpha, s1(x), s1offset)
//line back-commafree4/back-commafree4.gw:424
					mems += 5
					insert(x, alpha, s2(x), s2offset)
//line back-commafree4/back-commafree4.gw:425
					mems += 5
					insert(x, alpha, s3(x), s3offset)

//line back-commafree4/back-commafree4.gw:505
				}
				mems++
				cl[alpha] = classes
//line back-commafree4/back-commafree4.gw:507
			}
			w := 4
			if classes == 0 {
				w = 2
			}
			mems++
			mem[cloffset+mmmm+4*classes] = cloffset + 4*classes + w
//line back-commafree4/back-commafree4.gw:513
			classes++

//line back-commafree4/back-commafree4.gw:461
		}
		for j = 4; ; j-- { // F3
			mems++
			if aa[j] != m-1 {
				break
			}
		}
		if j == 0 { // F4
			break
		}
		mems++
		aa[j]++
//line back-commafree4/back-commafree4.gw:472
		for k = j + 1; k <= 4; k++ { // F5
			mems += 2
			aa[k] = aa[k-j]
//line back-commafree4/back-commafree4.gw:474
		}
	}
	if classes != maxl {
		confusion("classes")
	}

//line back-commafree4/back-commafree4.gw:732
	poison = 22*mmmm + 1
	mem[poison-1] = poison // 빈 목록

//line back-commafree4/back-commafree4.gw:783
	for k, freeptr = 0, maxl; k < maxl; k++ {
		mems += 2
		clfree[k], ifree[k] = k, k
//line back-commafree4/back-commafree4.gw:785
	}

//line back-commafree4/back-commafree4.gw:55

//line back-commafree4/back-commafree4.gw:800
	l = 1
	cls, x, slack = 0, 0x0001, maxl-goal
	nodes, profile[1] = 1, 1
	uptr = 0
	goto tryit
enter:
	profile[l]++
	nodes++

//line back-commafree4/back-commafree4.gw:887
	if mems >= thresh {
		thresh += 10000000000
		fmt.Fprintf(os.Stderr, "mem %d개를 쓴 뒤:", mems)
		for k = 2; k <= l; k++ {
			fmt.Fprintf(os.Stderr, " %d", profile[k])
		}
		fmt.Fprintln(os.Stderr)
	}

//line back-commafree4/back-commafree4.gw:809
	if l > maxl {

//line back-commafree4/back-commafree4.gw:1282
		count++
		fmt.Fprintf(out, "%d:", count)
		for i = 1; i <= maxl; i++ {
			if move[i].x >= 0 {
				fmt.Fprintf(out, " %04x", move[i].x)
			} else {
				fmt.Fprintf(out, " (%04x)", clrep[move[i].cls])
			}
		}
		fmt.Fprintln(out)
		goto backup

//line back-commafree4/back-commafree4.gw:811
	}
choose:
	if sanityChecking {

//line back-commafree4/back-commafree4.gw:633
		var a, b, c, k, x, alpha int

//line back-commafree4/back-commafree4.gw:660
		for a = 0; a < m; a++ {
			bluecheck(a*m*m*m, p1offset)
			bluecheck(a*m*m*m, s1offset)
			for b = 0; b < m; b++ {
				bluecheck((a*m+b)*m*m, p2offset)
				bluecheck((a*m+b)*m*m, s2offset)
				for c = 0; c < m; c++ {
					bluecheck(((a*m+b)*m+c)*m, p3offset)
					bluecheck(((a*m+b)*m+c)*m, s3offset)
				}
			}
		}
		for k = 0; k < maxl; k++ {
			bluecheck(4*k, cloffset)
		}

//line back-commafree4/back-commafree4.gw:697
		for alpha = 0; alpha < mmmm; alpha++ {
			if mem[alpha] == red {
				continue
			}
			x = mconv[alpha]
			appcheck(x, alpha, p1(x), p1offset)
			appcheck(x, alpha, p2(x), p2offset)
			appcheck(x, alpha, p3(x), p3offset)
			appcheck(x, alpha, s1(x), s1offset)
			appcheck(x, alpha, s2(x), s2offset)
			appcheck(x, alpha, s3(x), s3offset)
			appcheck(x, alpha, 4*cl[alpha], cloffset)
		}

//line back-commafree4/back-commafree4.gw:815
	}

//line back-commafree4/back-commafree4.gw:933
	if vbose > 3 {
		fmt.Fprint(os.Stderr, " 동치류 크기")
	}
	for r, k = 5, 0; k < freeptr; k++ {
		c = clfree[k]
		mems++
		j = mem[4*c+cloffset+mmmm] - (4*c + cloffset)
//line back-commafree4/back-commafree4.gw:939
		if vbose > 3 {
			fmt.Fprintf(os.Stderr, " %04x:%d", clrep[c], j)
		}
		if j < r {
			r, cls = j, c
			if r == 0 {
				break
			}
		}
	}
	if vbose > 3 {
		fmt.Fprintln(os.Stderr)
	}

//line back-commafree4/back-commafree4.gw:914
	if r > 1 {

//line back-commafree4/back-commafree4.gw:1107
		s = 0
		if vbose > 3 {
			fmt.Fprint(os.Stderr, " 죽일 수")
		}
		mems++
		pp = mem[poison-1] // 독 목록의 크기를 잠시 레지스터에 둔다
//line back-commafree4/back-commafree4.gw:1112
		for p = poison; p < pp; {

//line back-commafree4/back-commafree4.gw:1133
			mems++
			y, z = mem[p], mem[p+1]
//line back-commafree4/back-commafree4.gw:1134
			mems++
			yy = mem[y+mmmm]
//line back-commafree4/back-commafree4.gw:1135
			if yy == y {
				goto deleet
			}
			mems++
			zz = mem[z+mmmm]
//line back-commafree4/back-commafree4.gw:1139
			if zz == z {
				goto deleet
			}
			if yy < y || zz < z {
				confusion("poison remnant")
			}

//line back-commafree4/back-commafree4.gw:1114
			if vbose > 3 {

//line back-commafree4/back-commafree4.gw:1159
				fmt.Fprintf(os.Stderr, " %d", yy-y)
				decode_list(y)
				fmt.Fprint(os.Stderr, "|")
				decode_list(z)
				fmt.Fprintf(os.Stderr, "%d", zz-z)

//line back-commafree4/back-commafree4.gw:1116
			}

//line back-commafree4/back-commafree4.gw:1150
			if yy-y >= zz-z {
				if yy-y > s {
					mems++
					s, x = yy-y, mem[z]
//line back-commafree4/back-commafree4.gw:1153
				}
			} else if zz-z > s {
				mems++
				s, x = zz-z, mem[y]
//line back-commafree4/back-commafree4.gw:1156
			}

//line back-commafree4/back-commafree4.gw:1118
			p += 2
			continue
		deleet:

//line back-commafree4/back-commafree4.gw:740
			pp -= 2
			if p != pp {
				mems += 1 + store(p, mem[pp])
				mems += store(p+1, mem[pp+1])
			}

//line back-commafree4/back-commafree4.gw:1122
		}
		if vbose > 3 {
			fmt.Fprintln(os.Stderr)
		}
		mems += store(poison-1, pp)

//line back-commafree4/back-commafree4.gw:916
	}
	switch {
	case r > 1 && s >= sthresh:
		mems += 2
		cls = cl[hexconv[x]]
//line back-commafree4/back-commafree4.gw:920
	case r == 0:
		x = -1
	default:
		mems++
		x = mem[4*cls+cloffset]
//line back-commafree4/back-commafree4.gw:924
	}

//line back-commafree4/back-commafree4.gw:817
tryit:

//line back-commafree4/back-commafree4.gw:842
	if vbose > 1 {

//line back-commafree4/back-commafree4.gw:859
		if x >= 0 {
			fmt.Fprintf(os.Stderr, "층 %d, %04x를 해 본다 (mem %d개)\n", l, x, mems)
		} else {
			fmt.Fprintf(os.Stderr, "층 %d, (%04x)를 해 본다 (mem %d개)\n",
				l, clrep[cls], mems)
		}

//line back-commafree4/back-commafree4.gw:844
	}
	mems++
	move[l].uptr = uptr

//line back-commafree4/back-commafree4.gw:257
	curstamp++
	if curstamp == 0 { // 아차, 넘쳤다! 도장을 모두 무른다
		for k = 0; k < 1<<16; k++ {
			mems++
			stamp[k] = 0
		}
		curstamp = 1
	}

//line back-commafree4/back-commafree4.gw:847
	if x >= 0 {

//line back-commafree4/back-commafree4.gw:980
		mems++
		alpha = hexconv[x]
//line back-commafree4/back-commafree4.gw:981
		mems += store(alpha, green)
		mems += 1 + closelist(p1(x)+p1offset)
		mems += 1 + closelist(p2(x)+p2offset)
		mems += 1 + closelist(p3(x)+p3offset)
		mems += 1 + closelist(s1(x)+s1offset)
		mems += 1 + closelist(s2(x)+s2offset)
		mems += 1 + closelist(s3(x)+s3offset)
		mems++
		k = cl[alpha]
//line back-commafree4/back-commafree4.gw:989
		p = 4*k + cloffset
		mems++
		q = mem[p+mmmm]
//line back-commafree4/back-commafree4.gw:991
		if q != p-1 {
			mems += store(p+mmmm, p-1)
		}
		for r = p; r < q; r++ {
			mems++
			if mem[r] != x {
				mems += redden(mem[r])
			}
		}

//line back-commafree4/back-commafree4.gw:958
		mems++
		pp = mem[poison-1] // 독 목록의 크기를 잠시 레지스터에 둔다

//line back-commafree4/back-commafree4.gw:1006
		mems += 2
		y, z = p1(x)+s1offset, s3(x)+p3offset

//line back-commafree4/back-commafree4.gw:750
		mems += store(pp, y) + store(pp+1, z) - 1
		pp += 2
		if pp > maxpoison {
			maxpoison = pp
		}

//line back-commafree4/back-commafree4.gw:1008
		mems += 2
		y, z = p2(x)+s2offset, s2(x)+p2offset

//line back-commafree4/back-commafree4.gw:750
		mems += store(pp, y) + store(pp+1, z) - 1
		pp += 2
		if pp > maxpoison {
			maxpoison = pp
		}

//line back-commafree4/back-commafree4.gw:1010
		mems += 2
		y, z = p3(x)+s3offset, s1(x)+p1offset

//line back-commafree4/back-commafree4.gw:750
		mems += store(pp, y) + store(pp+1, z) - 1
		pp += 2
		if pp > maxpoison {
			maxpoison = pp
		}

//line back-commafree4/back-commafree4.gw:1035
		for p = poison; p < pp; {
			mems++
			y, z = mem[p], mem[p+1] // |y|와 |z|는 목록을 가리킨다
//line back-commafree4/back-commafree4.gw:1037
			mems++
			yy = mem[y+mmmm]
//line back-commafree4/back-commafree4.gw:1038
			if yy == y {
				goto delete // 빈 목록을 가리키는 항목은 지운다
			}
			mems++
			zz = mem[z+mmmm]
//line back-commafree4/back-commafree4.gw:1042
			if zz == z {
				goto delete // 빈 목록을 가리키는 항목은 지운다
			}
			if yy < y && zz < z {
				goto try_again
			}
			if yy > y && zz > z {
				p += 2
				continue
			}
			if yy < y {

//line back-commafree4/back-commafree4.gw:1064
				if vbose > 3 {
					fmt.Fprint(os.Stderr, " 죽인다 ")
					decode_list(z)
					fmt.Fprintln(os.Stderr)
				}
				mems += store(z+mmmm, z) // 목록 |z|를 비운다
				for r = z; r < zz; r++ {
					mems++
					mems += redden(mem[r])
				}

//line back-commafree4/back-commafree4.gw:1054
			} else {

//line back-commafree4/back-commafree4.gw:1076
				if vbose > 3 {
					fmt.Fprint(os.Stderr, " 죽인다 ")
					decode_list(y)
					fmt.Fprintln(os.Stderr)
				}
				mems += store(y+mmmm, y) // 목록 |y|를 비운다
				for r = y; r < yy; r++ {
					mems++
					mems += redden(mem[r])
				}

//line back-commafree4/back-commafree4.gw:1056
			}
		delete:

//line back-commafree4/back-commafree4.gw:740
			pp -= 2
			if p != pp {
				mems += 1 + store(p, mem[pp])
				mems += store(p+1, mem[pp+1])
			}

//line back-commafree4/back-commafree4.gw:1059
		}

//line back-commafree4/back-commafree4.gw:961
		mems += store(poison-1, pp)

//line back-commafree4/back-commafree4.gw:849
	} else if slack == 0 || l == 1 {
		goto backup // 첫 층에서는 동치류를 빼지 않는다
	} else {
		slack--
	}
	mems++
	move[l].x, move[l].cls = x, cls
//line back-commafree4/back-commafree4.gw:855
	mems++
	move[l].slack = slack

//line back-commafree4/back-commafree4.gw:1265
	freeptr--
	mems++
	p = ifree[cls]
//line back-commafree4/back-commafree4.gw:1267
	if p != freeptr {
		mems++
		y = clfree[freeptr]
//line back-commafree4/back-commafree4.gw:1269
		mems++
		clfree[p] = y
//line back-commafree4/back-commafree4.gw:1270
		mems++
		ifree[y] = p
//line back-commafree4/back-commafree4.gw:1271
		mems++
		clfree[freeptr] = cls
//line back-commafree4/back-commafree4.gw:1272
		mems++
		ifree[cls] = freeptr
//line back-commafree4/back-commafree4.gw:1273
	}

//line back-commafree4/back-commafree4.gw:819
	l++
	goto enter
try_again:

//line back-commafree4/back-commafree4.gw:871
	mems++
	for uptr > move[l].uptr {
		mems += 2
		uptr--
		v := undo[uptr]
		mem[v>>16] = v & 0xffff // 모든 것이 옛 값으로 돌아온다
	}
	if vbose > 1 {
		fmt.Fprintf(os.Stderr, "층 %d, %04x를 금한다 (mem %d개)\n", l, x, mems)
	}

//line back-commafree4/back-commafree4.gw:257
	curstamp++
	if curstamp == 0 { // 아차, 넘쳤다! 도장을 모두 무른다
		for k = 0; k < 1<<16; k++ {
			mems++
			stamp[k] = 0
		}
		curstamp = 1
	}

//line back-commafree4/back-commafree4.gw:882
	mems += redden(x)

//line back-commafree4/back-commafree4.gw:823
	goto choose
backup:
	l--
	if l > 0 {
		mems++
		x, cls = move[l].x, move[l].cls
//line back-commafree4/back-commafree4.gw:828

//line back-commafree4/back-commafree4.gw:1276
		freeptr++

//line back-commafree4/back-commafree4.gw:829
		if x < 0 {
			goto backup // 동치류를 빼는 것은 마지막 수였다
		}
		slack = move[l].slack // 이 mem은 |try_again|에서 센다
		goto try_again
	}

//line back-commafree4/back-commafree4.gw:56
	out.Flush()
	fmt.Fprintf(os.Stderr, "모두 해 %d개 (mem %d개, 노드 %d개)\n",
		count, mems, nodes)
	fmt.Fprintf(os.Stderr, "(maxstack=%d,maxpoison=%d)\n",
		maxstack, (maxpoison-poison)/2)
	if vbose > 0 {

//line back-commafree4/back-commafree4.gw:146
		fmt.Fprintf(os.Stderr, "층별 노드 수:\n%19d\n", 1)
		for k = 2; k <= maxl+1; k++ {
			fmt.Fprintf(os.Stderr, "%19d\n", profile[k])
		}

//line back-commafree4/back-commafree4.gw:63
	}
}
