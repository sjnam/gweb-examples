//line infty-queens/infty-queens.gw:88
package main

import (
	"bufio"
	"fmt"
	"os"
)

//line infty-queens/infty-queens.gw:123
const (
	slack       = 10                    // 메모리를 잡을 때의 어림
	phi         = 1.6180339887498948482 // 황금비
	tickmax     = 25                    // 한 판에 바라는 |ticks|의 상한
	deltamax    = 10
	pausethresh = 999999995

//line infty-queens/infty-queens.gw:129
)

//line infty-queens/infty-queens.gw:132
var (
	goal                                                           int64 // 명령줄 인자
	a, b, c                                                        []byte
	maxmema, maxmemb, minmemc, maxmemc                             int64
	ticks                                                          int
	tickhist                                                       [tickmax + 1]int // 실행 시간의 도수 분포
	deltalominint, deltalomaxint, deltahiminint, deltahimaxint     int
	deltalominfrac, deltalomaxfrac, deltahiminfrac, deltahimaxfrac uint64
	deltalomin, deltalomax, deltahimin, deltahimax                 [deltamax + 1]int
	out                                                            = bufio.NewWriter(os.Stdout) // 표준 출력의 버퍼
	errw                                                           = bufio.NewWriter(os.Stderr) // 표준 오류의 버퍼
)

//line infty-queens/infty-queens.gw:311
func compfrac(x, y uint64) bool {
	d := (x - y) & (y - x) // Rokicki의 요령
	return d&y != 0        // $x^R<y^R$이면 참
}

//line infty-queens/infty-queens.gw:343
func debug(m string) {
	fmt.Fprintf(errw, "%s!\n", m)
}

//line infty-queens/infty-queens.gw:100
func main() {
	var j int
	var k, n, q, r, s, t, nphiint int64
	var nphifrac uint64

//line infty-queens/infty-queens.gw:154
	ok := len(os.Args) == 2
	if ok {
		var g32 int32
		_, err := fmt.Sscanf(os.Args[1], "%d", &g32)
		goal = int64(g32)
		ok = err == nil && goal >= 0
	}
	if !ok {
		fmt.Fprintf(os.Stderr, "Usage: %s n\n", os.Args[0])
		os.Exit(-1)
	}

//line infty-queens/infty-queens.gw:105

//line infty-queens/infty-queens.gw:175
	maxmema = int64(phi*float64(goal)) + slack
	maxmemb = maxmema + goal
	maxmemc = maxmema - goal
	minmemc = goal - maxmemc + 2*slack
	a = make([]byte, maxmema)
	b = make([]byte, maxmemb)
	c = make([]byte, minmemc+maxmemc)

//line infty-queens/infty-queens.gw:106
	r, t, s = 0, 0, 1
	for n, nphiint, nphifrac = 1, 1, 1; n <= goal; n++ {

//line infty-queens/infty-queens.gw:192
		ticks = 0
		for k = s; k <= n-r; k++ {
			if k+n >= maxmemb {
				goto done
			}
			ticks++
			if b[k+n] == 0 {
				if k-n+minmemc < 0 {
					goto done
				}
				ticks++
				if c[k-n+minmemc] == 0 {
					ticks++
					if a[k] == 0 {

//line infty-queens/infty-queens.gw:219
						q = k
						ticks++
						a[k] = 1
						if k == s {
							for s = k + 1; ; s++ {
								ticks++
								if a[s] != 1 {
									break
								}
							}
						}
						ticks++
						b[k+n] = 1
						ticks++
						c[k-n+minmemc] = 1
						if k-n == -r {
							for r = n - k + 1; ; r++ {
								if r > minmemc {
									goto done
								}
								ticks++
								if c[minmemc-r] == 0 {
									break
								}
							}
						}

//line infty-queens/infty-queens.gw:207
						goto gotQ
					}
				}
			}
		}

//line infty-queens/infty-queens.gw:247
		t++
		if t >= maxmemc {
			goto done
		}
		ticks++
		c[t+minmemc] = 1
		q = n + t
		if q >= maxmema {
			goto done
		}
		ticks++
		a[q] = 1
		if q+n >= maxmemb {
			goto done
		}
		ticks++
		b[q+n] = 1

//line infty-queens/infty-queens.gw:213
	gotQ:

//line infty-queens/infty-queens.gw:109
		fmt.Fprintf(out, "%d\n", q)

//line infty-queens/infty-queens.gw:326
		if n > pausethresh {
			debug("watch me now")
		}
		if ticks >= tickmax {
			tickhist[tickmax]++
		} else {
			tickhist[ticks]++
		}
		if q >= n {

//line infty-queens/infty-queens.gw:350
			if q > nphiint {
				if q-nphiint > int64(deltahimaxint) ||
					(q-nphiint == int64(deltahimaxint) && compfrac(nphifrac, deltahimaxfrac)) {
					deltahimaxint, deltahimaxfrac = int(q-nphiint), nphifrac
					fmt.Fprintf(errw, "n=%d, deltahimax=%d,%x\n", n, deltahimaxint, deltahimaxfrac)
				}
				j = int(q - nphiint - 1)
				if j >= deltamax {
					deltahimax[deltamax]++
				} else {
					deltahimax[j]++
				}
			} else {
				if q-nphiint < int64(deltahiminint) ||
					(q-nphiint == int64(deltahiminint) && compfrac(deltahiminfrac, nphifrac)) {
					deltahiminint, deltahiminfrac = int(q-nphiint), nphifrac
					fmt.Fprintf(errw, "n=%d, deltahimin=%d,%x\n", n, deltahiminint, deltahiminfrac)
				}
				j = int(nphiint - q)
				if j >= deltamax {
					deltahimin[deltamax]++
				} else {
					deltahimin[j]++
				}
			}

//line infty-queens/infty-queens.gw:336
		} else if q > nphiint-n {

//line infty-queens/infty-queens.gw:377
			if q-(nphiint-n) > int64(deltalomaxint) ||
				(q-(nphiint-n) == int64(deltalomaxint) && compfrac(nphifrac, deltalomaxfrac)) {
				deltalomaxint, deltalomaxfrac = int(q-(nphiint-n)), nphifrac
				fmt.Fprintf(errw, "n=%d, deltalomax=%d,%x\n", n, deltalomaxint, deltalomaxfrac)
			}
			j = int(q - (nphiint - n) - 1)
			if j >= deltamax {
				deltalomax[deltamax]++
			} else {
				deltalomax[j]++
			}

//line infty-queens/infty-queens.gw:338
		} else {

//line infty-queens/infty-queens.gw:390
			if q-(nphiint-n) < int64(deltalominint) ||
				(q-(nphiint-n) == int64(deltalominint) && compfrac(deltalominfrac, nphifrac)) {
				deltalominint, deltalominfrac = int(q-(nphiint-n)), nphifrac
				fmt.Fprintf(errw, "n=%d, deltalomin=%d,%x\n", n, deltalominint, deltalominfrac)
			}
			j = int((nphiint - n) - q)
			if j >= deltamax {
				deltalomin[deltamax]++
			} else {
				deltalomin[j]++
			}

//line infty-queens/infty-queens.gw:340
		}

//line infty-queens/infty-queens.gw:111

//line infty-queens/infty-queens.gw:295
		nphiint++
		if nphifrac&0x3 != 0 {
			nphiint++
		}
		{
			y := nphifrac ^ 0xaaaaaaaaaaaaaaaa
			z := y ^ (y + 1)
			z = z | (nphifrac & (z << 1))
			nphifrac ^= z ^ ((z + 1) >> 2)
		}

//line infty-queens/infty-queens.gw:112
	}
done:

//line infty-queens/infty-queens.gw:406
	fmt.Fprintf(errw, "OK, I computed %d elements of the sequence.\n", n-1)
	fmt.Fprintf(errw, "tick histogram:")
	for j = 0; j <= tickmax; j++ {
		fmt.Fprintf(errw, " %d", tickhist[j])
	}
	fmt.Fprintf(errw, "\n")
	fmt.Fprintf(errw, "deltalo histogram:")
	for j = deltamax; j >= 0; j-- {
		fmt.Fprintf(errw, " %d", deltalomin[j])
	}
	fmt.Fprintf(errw, " |")
	for j = 0; j <= deltamax; j++ {
		fmt.Fprintf(errw, " %d", deltalomax[j])
	}
	fmt.Fprintf(errw, "\n")
	fmt.Fprintf(errw, "deltahi histogram:")
	for j = deltamax; j >= 0; j-- {
		fmt.Fprintf(errw, " %d", deltahimin[j])
	}
	fmt.Fprintf(errw, " |")
	for j = 0; j <= deltamax; j++ {
		fmt.Fprintf(errw, " %d", deltahimax[j])
	}
	fmt.Fprintf(errw, "\n")

//line infty-queens/infty-queens.gw:115
	out.Flush()
	errw.Flush()
}
