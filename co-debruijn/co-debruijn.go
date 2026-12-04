//line co-debruijn/co-debruijn.gw:36
package main

import (
	"bufio"
	"flag"
	"fmt"
	"iter"
	"os"
)

//line co-debruijn/co-debruijn.gw:153
const (
	S = 0  // S 꼴의 자리 번호의 바탕
	R = 10 // R 꼴의 자리 번호의 바탕
	D = 20 // D 꼴의 자리 번호의 바탕
)

var (
	p          []int // 코루틴마다 다음에 이어 갈 자리
	x, y, t    []int // 지역 변수
	xp, yp, tp []int // 지역 변수 $x'$, $y'$, $t'$
	n          []int // 코루틴마다 제가 내는 순환의 차수
)

//line co-debruijn/co-debruijn.gw:178
func initco(r int) {
	q := r - 1
	n[q] = r
	switch {
	case r == 2:
		p[q] = S + 1
	case r&1 == 1:
		p[q] = R
		x[q] = 0
		initco(q)
	default:
		p[q] = D + 1
		x[q], xp[q] = 2, 2

//line co-debruijn/co-debruijn.gw:206
		qq := q >> 1
		initco(qq + 1)
		for k := q - 1; k > qq; k-- {
			p[k], x[k], xp[k], n[k] = p[k-qq], x[k-qq], xp[k-qq], n[k-qq]
		}

//line co-debruijn/co-debruijn.gw:192
	}
}

//line co-debruijn/co-debruijn.gw:244
func co(q int) int {
	switch p[q] {

//line co-debruijn/co-debruijn.gw:258
	case S + 1:
		p[q] = S + 2
		return 0
	case S + 2:
		p[q] = S + 3
		return 0
	case S + 3:
		p[q] = S + 4
		return 1
	case S + 4:
		p[q] = S + 1
		return 1

//line co-debruijn/co-debruijn.gw:247

//line co-debruijn/co-debruijn.gw:280
	case R:
		goto r1
	case R + 1:
		goto r1b

//line co-debruijn/co-debruijn.gw:248

//line co-debruijn/co-debruijn.gw:327
	case D + 1:
		goto d1
	case D + 4:
		goto d4
	case D + 8:
		goto d7b

//line co-debruijn/co-debruijn.gw:249
	}

//line co-debruijn/co-debruijn.gw:301
r1:
	p[q] = R + 1
	return x[q]
r1b:
	if x[q] != 0 && t[q] >= n[q-1] {
		goto r3
	}
r2:
	y[q] = co(q - 1)
r3:
	if y[q] == 1 {
		t[q]++
	} else {
		t[q] = 0
	}
	if t[q] == n[q-1] && x[q] != 0 { // R4
		goto r2
	}
	x[q] = (x[q] + y[q]) & 1 // R5
	goto r1

//line co-debruijn/co-debruijn.gw:251

//line co-debruijn/co-debruijn.gw:347
d1:
	if t[q] != n[q-1] || x[q] >= 2 {
		y[q] = co(q - n[q]/2)
	}
	if x[q] != y[q] { // D2
		x[q], t[q] = y[q], 1
	} else {
		t[q]++
	}
d3:
	p[q] = D + 4
	return x[q]

//line co-debruijn/co-debruijn.gw:373
d4:
	yp[q] = co(q - 1)
	if xp[q] != yp[q] { // D5
		xp[q], tp[q] = yp[q], 1
	} else {
		tp[q]++
	}
	if tp[q] == n[q-1] && xp[q] < 2 { // D6
		if t[q] < n[q-1] || xp[q] < x[q] {
			goto d4
		}
		if xp[q] == x[q] {
			goto d3
		}
	}
	p[q] = D + 8 // D7
	return xp[q]
d7b:
	if tp[q] == n[q-1] && xp[q] < 2 {
		goto d3
	}
	goto d1

//line co-debruijn/co-debruijn.gw:252
}

//line co-debruijn/co-debruijn.gw:416
func debruijn(r int) iter.Seq[int] {
	return func(yield func(int) bool) {
		switch {
		case r == 2:

//line co-debruijn/co-debruijn.gw:434
			for yield(0) && yield(0) && yield(1) && yield(1) {
			}

//line co-debruijn/co-debruijn.gw:421
		case r&1 == 1:

//line co-debruijn/co-debruijn.gw:446
			f, stop := iter.Pull(debruijn(r - 1))
			defer stop()
			k := r - 1 // 책의 $n$
			x, y, t := 0, 0, 0
		r1:
			if !yield(x) {
				return
			}
			if x != 0 && t >= k {
				goto r3
			}
		r2:
			y, _ = f()
		r3:
			if y == 1 {
				t++
			} else {
				t = 0
			}
			if t == k && x != 0 { // R4
				goto r2
			}
			x = (x + y) & 1 // R5
			goto r1

//line co-debruijn/co-debruijn.gw:423
		default:

//line co-debruijn/co-debruijn.gw:474
			f, stopf := iter.Pull(debruijn(r / 2))
			defer stopf()
			g, stopg := iter.Pull(debruijn(r / 2))
			defer stopg()
			k := r / 2 // 책의 $n$
			x, xp := 2, 2
			var y, yp, t, tp int

//line co-debruijn/co-debruijn.gw:487
		d1:
			if t != k || x >= 2 {
				y, _ = f()
			}
			if x != y { // D2
				x, t = y, 1
			} else {
				t++
			}
		d3:
			if !yield(x) {
				return
			}
		d4:
			yp, _ = g()
			if xp != yp { // D5
				xp, tp = yp, 1
			} else {
				tp++
			}
			if tp == k && xp < 2 { // D6
				if t < k || xp < x {
					goto d4
				}
				if xp == x {
					goto d3
				}
			}
			if !yield(xp) { // D7
				return
			}
			if tp == k && xp < 2 {
				goto d3
			}
			goto d1

//line co-debruijn/co-debruijn.gw:425
		}
	}
}

//line co-debruijn/co-debruijn.gw:49
func main() {

//line co-debruijn/co-debruijn.gw:68
	var nn int
	flag.IntVar(&nn, "n", 10, "순환의 차수(2 이상 62 이하)")
	pull := flag.Bool("pull", false, "흉내 대신 iter.Pull로 만든 진짜 코루틴을 쓴다")
	flag.Parse()
	if nn < 2 || nn > 62 {
		fmt.Fprintln(os.Stderr, "차수 -n은 2 이상 62 이하여야 한다")
		os.Exit(2)
	}

//line co-debruijn/co-debruijn.gw:51
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	if *pull {

//line co-debruijn/co-debruijn.gw:530
		next, stop := iter.Pull(debruijn(nn))
		defer stop()
		for k := 0; k < 1<<nn; k++ {
			b, _ := next()
			w.WriteByte(byte('0' + b))
		}

//line co-debruijn/co-debruijn.gw:55
	} else {

//line co-debruijn/co-debruijn.gw:215
		p, n = make([]int, nn), make([]int, nn)
		x, y, t = make([]int, nn), make([]int, nn), make([]int, nn)
		xp, yp, tp = make([]int, nn), make([]int, nn), make([]int, nn)
		initco(nn)

//line co-debruijn/co-debruijn.gw:224
		for k := 0; k < 1<<nn; k++ {
			w.WriteByte(byte('0' + co(nn-1)))
		}

//line co-debruijn/co-debruijn.gw:57
	}
	w.WriteByte('\n')
}
