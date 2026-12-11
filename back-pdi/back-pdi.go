//line back-pdi/back-pdi.gw:38
package main

import (
	"fmt"
	"os"
	"strconv"
)

const (
	maxm    = 1000
	maxdigs = 1 + maxm/15 // number of octabytes in one multiprecision number
)

//line back-pdi/back-pdi.gw:84
var (
	m       int                    // the power, given on the command line
	mdigs   int                    // number of octabytes actually used by the multiprecision arithmetic
	vbose   int                    // how chatty to be
	count   int                    // number of solutions found so far
	nodes   int64                  // number of search nodes visited
	mems    int64                  // memory accesses counted (mems)
	thresh  int64 = 10_000_000_000 // when to give the next progress report
	profile [maxm + 3]int64

//line back-pdi/back-pdi.gw:93
)

//line back-pdi/back-pdi.gw:264
var (
	table [maxm + 2][10][maxdigs]uint64 // the precomputed table of $j\cdot k^m$
	z     [maxdigs]uint64               // scratch buffer for a big number
)

//line back-pdi/back-pdi.gw:435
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

//line back-pdi/back-pdi.gw:445
)

//line back-pdi/back-pdi.gw:124
func add(p, q, r []uint64) { // add |p| and |q| into |r|
	var c uint64
	for k := 0; k < mdigs; k++ {

//line back-pdi/back-pdi.gw:144
		mems++
		x := p[k] + c // |x| may now have a nondecimal nybble
//line back-pdi/back-pdi.gw:145
		mems++
		y := q[k] + 0x666666666666666 // no carries between nybbles yet
//line back-pdi/back-pdi.gw:146
		tt := x + y
		w := (tt ^ x ^ y) & 0x1111111111111110 // the carries between nybbles show up here
		w = (w ^ 0x1111111111111110) >> 3
		tt -= w + (w << 1) // subtract $6$ where there was no carry
		mems++
		r[k] = tt & 0xfffffffffffffff
//line back-pdi/back-pdi.gw:151
		c = tt >> 60

//line back-pdi/back-pdi.gw:128
	}
	if c != 0 { // this should never happen
		fmt.Fprintf(os.Stderr, "Overflow!\n")
		os.Exit(999)
	}
}

//line back-pdi/back-pdi.gw:224
func kmult(k int, a []uint64) { // multiply |a| by $k$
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
//line back-pdi/back-pdi.gw:239
	case 5:
		add(a, a, z[:])
		add(z[:], z[:], z[:])
		add(a, z[:], a)
//line back-pdi/back-pdi.gw:241
	case 9:
		add(a, a, z[:])
		add(z[:], z[:], z[:])
		add(z[:], z[:], z[:])
		add(a, z[:], a)
//line back-pdi/back-pdi.gw:243
	case 7:
		add(a, a, z[:])
		add(a, z[:], z[:])
		add(z[:], z[:], z[:])
		add(a, z[:], a)
//line back-pdi/back-pdi.gw:245
	case 0, 1:
	}
}

//line back-pdi/back-pdi.gw:272
func nybb(num []uint64, p int) int {
	return int((num[p/15] >> (4 * (p % 15))) & 0xf)
}

//line back-pdi/back-pdi.gw:280
func printnum(num []uint64, t int) {
	for k := m; k >= 0; k-- {
		if t == k {
			fmt.Fprint(os.Stderr, "|")
		}
		fmt.Fprintf(os.Stderr, "%d", nybb(num, k))
	}
}

//line back-pdi/back-pdi.gw:54
func main() {
	var (
		j, k, l, p, r, t, pd, alt, blt, xl int
		change                             bool
	)

//line back-pdi/back-pdi.gw:99
	var perr error
	if len(os.Args) >= 2 {
		m, perr = strconv.Atoi(os.Args[1])
	}
	if len(os.Args) < 2 || perr != nil {
		fmt.Fprintf(os.Stderr, "Usage: %s m [profile] [verbose] [extraverbose]\n", os.Args[0])
		os.Exit(1)
	}
	vbose = len(os.Args) - 2
	if m < 2 || m > maxm {
		fmt.Fprintf(os.Stderr, "m must be between 2 and %d (not %d)!\n", maxm, m)
		os.Exit(2)
	}
	mdigs = 1 + m/15

//line back-pdi/back-pdi.gw:60

//line back-pdi/back-pdi.gw:253
	for k = 1; k < 10; k++ {
		table[1][k][0] = uint64(k)
		for j = 2; j <= m; j++ {
			kmult(k, table[1][k][:]) // make $k^m$
		}
		for j = 2; j <= m+1; j++ {
			add(table[1][k][:], table[j-1][k][:], table[j][k][:]) // $j\cdot k^m$
		}
	}

//line back-pdi/back-pdi.gw:61

//line back-pdi/back-pdi.gw:450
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

//line back-pdi/back-pdi.gw:326
b2:
	profile[l]++
	nodes++
//line back-pdi/back-pdi.gw:328

//line back-pdi/back-pdi.gw:379
	if mems >= thresh {
		thresh += 10_000_000_000
		fmt.Fprintf(os.Stderr, "after %d mems:", mems)
		for k = 2; k <= l; k++ {
			fmt.Fprintf(os.Stderr, " %d", profile[k])
		}
		fmt.Fprintf(os.Stderr, "\n")
	}

//line back-pdi/back-pdi.gw:329

//line back-pdi/back-pdi.gw:464
	for k = 0; k < 10; k++ {
		pdist[l][k] = pdist[l-1][k]
		if k == xl {
			dist[l][k] = dist[l-1][k] + 1
		} else {
			dist[l][k] = dist[l-1][k]
		}
	}

//line back-pdi/back-pdi.gw:330
	mems += 2
	mems += 2 // two mems each for moving |pdist| and |dist| if they were packed
//line back-pdi/back-pdi.gw:331
	if pd != 0 {

//line back-pdi/back-pdi.gw:618
		if vbose > 1 {
			fmt.Fprintf(os.Stderr, "Level %d, that %d was forced\n", l, xl)
		}
		for k = 0; k < mdigs; k++ {
			mems += 2
			sig[l][k] = sig[l-1][k]
//line back-pdi/back-pdi.gw:623
		}
		pd--
		if pd != 0 {
			goto move
		}

//line back-pdi/back-pdi.gw:333
	} else {
		if r == 0 {
			goto b5 // there's no room to accept a new digit |xl|
		}
		r--
		add(sig[l-1][:], table[1][xl][:], sig[l][:])
	}
	if l > m+1 {

//line back-pdi/back-pdi.gw:484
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

//line back-pdi/back-pdi.gw:342
	}

//line back-pdi/back-pdi.gw:347
b3:
	if vbose > 1 {
		fmt.Fprintf(os.Stderr, "Level %d, trying %d (%d mems)\n", l, xl, mems)
	}

//line back-pdi/back-pdi.gw:501
loop:
	if t >= 0 {
		change = false

//line back-pdi/back-pdi.gw:527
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
//line back-pdi/back-pdi.gw:537
			}
			add(sig[l][:], table[r][xl][:], b[l][:]) // $b_l\gets|sig[l]|+r\cdot|xl|^m$
		}

//line back-pdi/back-pdi.gw:543
		mems++
		if alt != nybb(a[l][:], t) {
			if alt > nybb(a[l][:], t) {
				fmt.Fprintf(os.Stderr, "Confusion (a decreased)!\n")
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
				fmt.Fprintf(os.Stderr, "Confusion (b increased)!\n")
				os.Exit(14)
			}
			blt = nybb(b[l][:], t)
			if blt < xl {
				change = true
			}
		}

//line back-pdi/back-pdi.gw:505
		if vbose > 2 {
			fmt.Fprint(os.Stderr, " a=")
			printnum(a[l][:], t)
			fmt.Fprint(os.Stderr, ",b=")
			printnum(b[l][:], t)
			fmt.Fprint(os.Stderr, "\n")
		}
		if change {
			goto loop // $a_l$ or $b_l$ or both have improved
		}
		for alt == blt {

//line back-pdi/back-pdi.gw:576
			mems++
			p = pdist[l][blt]
//line back-pdi/back-pdi.gw:577
			if blt >= xl {
				mems++
				if p < dist[l][blt] {
					goto okay // a ``necessary'' |goto|!
				}
				if blt > xl {
					goto b5 // oops, that digit is already used up
				}
				pd = p + 1 - dist[l][blt] // |pd| becomes positive (if it wasn't already)
			}
			r--
			if r < 0 {
				goto b5
			}
			add(sig[l][:], table[1][blt][:], sig[l][:]) // a newly learned digit, less than |xl|
		okay:
			mems++
			pdist[l][blt] = p + 1
//line back-pdi/back-pdi.gw:594
			t--
			change = true
			if t < 0 {
				break
			}
			mems += 2
			alt = nybb(a[l][:], t)
			blt = nybb(b[l][:], t)

//line back-pdi/back-pdi.gw:517
		}
		if change {
			goto loop
		}
	}

//line back-pdi/back-pdi.gw:352
move:

//line back-pdi/back-pdi.gw:474
	mems += 2
	tsave[l] = t
	rsave[l] = r
//line back-pdi/back-pdi.gw:475
	mems++
	pdsave[l] = pd
//line back-pdi/back-pdi.gw:476
	mems++
	x[l] = xl
//line back-pdi/back-pdi.gw:477
	l++
	goto b2

//line back-pdi/back-pdi.gw:359
b4:
	if xl != 0 {
		xl--
		mems++
		pd = pdist[l][xl] // |dist[l][xl]| was $0$
//line back-pdi/back-pdi.gw:363
		goto b3
	}
b5:
	l--
	if l != 0 {
		mems++
		pd = pdsave[l]
//line back-pdi/back-pdi.gw:369
		if pd != 0 {
			goto b5
		}

//line back-pdi/back-pdi.gw:602
		mems += 2
		t = tsave[l]
		r = rsave[l]
//line back-pdi/back-pdi.gw:603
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

//line back-pdi/back-pdi.gw:373
		goto b4
	}

//line back-pdi/back-pdi.gw:62
	fmt.Fprintf(os.Stderr, "For m=%d there are %d solutions (%d nodes, %d mems).\n",
		m, count, nodes, mems)
	if vbose > 0 { /*line back-pdi/back-pdi.gw:632*/
		fmt.Fprintf(os.Stderr, "Profile:          1\n")
//line back-pdi/back-pdi.gw:633
		for k = 2; k <= m+2; k++ {
			fmt.Fprintf(os.Stderr, "%19d\n", profile[k])
		} /*line back-pdi/back-pdi.gw:64*/
	}
//line back-pdi/back-pdi.gw:65
}
