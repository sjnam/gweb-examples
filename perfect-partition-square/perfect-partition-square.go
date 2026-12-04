//line perfect-partition-square/perfect-partition-square.gw:65
package main

import (
	"fmt"
	"math/bits"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
)

//line perfect-partition-square/perfect-partition-square.gw:87
const modulus = 1000 // 번호가 이것의 배수인 해만 찍는다

//line perfect-partition-square/perfect-partition-square.gw:145
type worker struct {
	rparts, cparts [8][8]int  // 수준마다 가로줄과 세로줄에 남은 분할
	a              [8][8]int8 // 지금의 배치
	u              *unit      // 지금 푸는 부분 문제의 칸
}

type unit struct {
	bits int        // 이 칸이 맡은 부분 문제
	done bool       // 다 풀었는가
	sols [][7]int32 // 찾은 해. 가로줄마다 일곱 자리 십진수 하나로 적는다
}

//line perfect-partition-square/perfect-partition-square.gw:90
var (
	parts = [14]int{
		0x6100000,
		0x5200000,
		0x5110000,
		0x4300000,
		0x4210000,
		0x4111000,
		0x3310000,
		0x3220000,
		0x3211000,
		0x3111100,
		0x2221000,
		0x2211100,
		0x2111110,
		0x1111111}
	count uint64 // 차례대로 찍어 내며 센 해의 수
)

//line perfect-partition-square/perfect-partition-square.gw:121
func lobits(k int) int {
	return 1<<k - 1
}

func gosper(b int) int {
	x := b & -b
	y := b + x
	return y + ((y^b)/x)>>2
}

//line perfect-partition-square/perfect-partition-square.gw:247
func (w *worker) place(l int) {
	a, rparts, cparts := &w.a, &w.rparts, &w.cparts
	var b, i, j, m, p, max, abits, bbits, thisrow, nc int
	var cell [42]*int8 // 다른 줄들의 빈칸
	thiscol := -1
	if l == 0 {

//line perfect-partition-square/perfect-partition-square.gw:485
		var s [7]int32
		for i = 0; i < 7; i++ {
			for j = 0; j < 7; j++ {
				s[i] = s[i]*10 + int32(a[i][j])
			}
		}
		w.u.sols = append(w.u.sols, s)
		return

//line perfect-partition-square/perfect-partition-square.gw:254
	}
	for i = 0; i < 7; i++ {
		if rparts[l][i] > max {
			max, thisrow = rparts[l][i], i
		}
	}
	for j = 0; j < 7; j++ {
		if cparts[l][j] > max {
			max, thiscol = cparts[l][j], j
		}
	}
	if thiscol >= 0 {

//line perfect-partition-square/perfect-partition-square.gw:350
		p = max >> 24 // |thiscol|에 들어갈 |l|의 수(분할의 가장 큰 부분)
		for m = 0; max != 0; max >>= 4 {
			m += max & 0xf // |m|은 빈칸의 수
		}

//line perfect-partition-square/perfect-partition-square.gw:377
		nc = 0
		for j = 0; j < 7; j++ {
			if j != thiscol {
				for i = 0; i < 7; i++ {
					if a[i][j] == 0 {
						cell[nc] = &a[i][j]
						nc++
					}
				}
			}
		}

//line perfect-partition-square/perfect-partition-square.gw:355
		for abits = lobits(p); abits < 1<<m; abits = gosper(abits) {
			for b, i = 1, 0; i < 7; i++ {
				if a[i][thiscol] == 0 {
					if abits&b != 0 {
						a[i][thiscol] = int8(l)
					}
					b <<= 1
				}
			}
			for bbits = lobits(7 - p); bbits < 1<<(7*l-m); bbits = gosper(bbits) {

//line perfect-partition-square/perfect-partition-square.gw:314
				for c := bbits; c != 0; c &= c - 1 {
					*cell[bits.TrailingZeros64(uint64(c))] = int8(l)
				}
				w.verify(l) // 지금 배치가 틀리지 않았으면 더 들어간다
				for c := bbits; c != 0; c &= c - 1 {
					*cell[bits.TrailingZeros64(uint64(c))] = 0 // 넣었던 것을 치운다
				}

//line perfect-partition-square/perfect-partition-square.gw:366
			}
			for i = 0; i < 7; i++ {
				if a[i][thiscol] == int8(l) {
					a[i][thiscol] = 0 // |thiscol|을 치운다
				}
			}
		}

//line perfect-partition-square/perfect-partition-square.gw:267
	} else {

//line perfect-partition-square/perfect-partition-square.gw:278
		p = max >> 24 // |thisrow|에 들어갈 |l|의 수(분할의 가장 큰 부분)
		for m = 0; max != 0; max >>= 4 {
			m += max & 0xf // |m|은 빈칸의 수
		}

//line perfect-partition-square/perfect-partition-square.gw:334
		nc = 0
		for i = 0; i < 7; i++ {
			if i != thisrow {
				for j = 0; j < 7; j++ {
					if a[i][j] == 0 {
						cell[nc] = &a[i][j]
						nc++
					}
				}
			}
		}

//line perfect-partition-square/perfect-partition-square.gw:283
		for abits = lobits(p); abits < 1<<m; abits = gosper(abits) {
			for b, j = 1, 0; j < 7; j++ {
				if a[thisrow][j] == 0 {
					if abits&b != 0 {
						a[thisrow][j] = int8(l)
					}
					b <<= 1
				}
			}
			for bbits = lobits(7 - p); bbits < 1<<(7*l-m); bbits = gosper(bbits) {

//line perfect-partition-square/perfect-partition-square.gw:314
				for c := bbits; c != 0; c &= c - 1 {
					*cell[bits.TrailingZeros64(uint64(c))] = int8(l)
				}
				w.verify(l) // 지금 배치가 틀리지 않았으면 더 들어간다
				for c := bbits; c != 0; c &= c - 1 {
					*cell[bits.TrailingZeros64(uint64(c))] = 0 // 넣었던 것을 치운다
				}

//line perfect-partition-square/perfect-partition-square.gw:294
			}
			for j = 0; j < 7; j++ {
				if a[thisrow][j] == int8(l) {
					a[thisrow][j] = 0 // |thisrow|를 치운다
				}
			}
		}

//line perfect-partition-square/perfect-partition-square.gw:269
	}
}

//line perfect-partition-square/perfect-partition-square.gw:399
func (w *worker) verify(l int) {
	a, rparts, cparts := &w.a, &w.rparts, &w.cparts
	var i, j, k, m, q int
rows:
	for i = 0; i < 7; i++ { // 가로줄 |i|가 어긋나지 않는지 살핀다

//line perfect-partition-square/perfect-partition-square.gw:439
		for j, k = 0, 0; j < 7; j++ {
			if a[i][j] == int8(l) {
				k++ // |l|이 |k|번 나온다
			}
		}

//line perfect-partition-square/perfect-partition-square.gw:405
		m = rparts[l][i]
		if k > 0 {
			for ; m != 0; m >>= 4 {
				if m&0xf == k {
					continue rows
				}
			}
			return // 틀렸다. |k|는 부분이 아니다
		} else if m&lobits(4*(8-l)) != 0 {
			return // 부분이 |l|개 이상 남았다
		}
	}
cols:
	for j = 0; j < 7; j++ { // 세로줄 |j|가 어긋나지 않는지 살핀다

//line perfect-partition-square/perfect-partition-square.gw:446
		for i, k = 0, 0; i < 7; i++ {
			if a[i][j] == int8(l) {
				k++ // |l|이 |k|번 나온다
			}
		}

//line perfect-partition-square/perfect-partition-square.gw:420
		m = cparts[l][j]
		if k > 0 {
			for ; m != 0; m >>= 4 {
				if m&0xf == k {
					continue cols
				}
			}
			return // 틀렸다. |k|는 부분이 아니다
		} else if m&lobits(4*(8-l)) != 0 {
			return // 부분이 |l|개 이상 남았다
		}
	}

//line perfect-partition-square/perfect-partition-square.gw:458
	for i = 0; i < 7; i++ { // 가로줄 |i|의 남은 분할을 고친다

//line perfect-partition-square/perfect-partition-square.gw:439
		for j, k = 0, 0; j < 7; j++ {
			if a[i][j] == int8(l) {
				k++ // |l|이 |k|번 나온다
			}
		}

//line perfect-partition-square/perfect-partition-square.gw:460
		if k > 0 { // 부분 |k|를 빼야 하는데, 그것은 반드시 있다
			for m, q = rparts[l][i], 24; (m>>q)&0xf != k; q -= 4 {
			}
			rparts[l-1][i] = m&-(1<<(q+4)) + (m&lobits(q))<<4
		} else {
			rparts[l-1][i] = rparts[l][i]
		}
	}
	for j = 0; j < 7; j++ { // 세로줄 |j|의 남은 분할을 고친다

//line perfect-partition-square/perfect-partition-square.gw:446
		for i, k = 0, 0; i < 7; i++ {
			if a[i][j] == int8(l) {
				k++ // |l|이 |k|번 나온다
			}
		}

//line perfect-partition-square/perfect-partition-square.gw:470
		if k > 0 { // 부분 |k|를 빼야 하는데, 그것은 반드시 있다
			for m, q = cparts[l][j], 24; (m>>q)&0xf != k; q -= 4 {
			}
			cparts[l-1][j] = m&-(1<<(q+4)) + (m&lobits(q))<<4
		} else {
			cparts[l-1][j] = cparts[l][j]
		}
	}
	w.place(l - 1)

//line perfect-partition-square/perfect-partition-square.gw:433
}

//line perfect-partition-square/perfect-partition-square.gw:81
func main() {

//line perfect-partition-square/perfect-partition-square.gw:160
	var units []unit
	for bits := lobits(6); bits < 1<<13; bits = gosper(bits) {
		units = append(units, unit{bits: bits})
	}

//line perfect-partition-square/perfect-partition-square.gw:83

//line perfect-partition-square/perfect-partition-square.gw:169
	var next int64
	var wg sync.WaitGroup
	var emit sync.Mutex
	ndone := 0
	for t := 0; t < runtime.NumCPU(); t++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := new(worker)
			w.cparts[7][6] = parts[13]
			for {
				n := int(atomic.AddInt64(&next, 1)) - 1
				if n >= len(units) {
					return
				}
				w.u = &units[n]

//line perfect-partition-square/perfect-partition-square.gw:196
				bits := w.u.bits
				for b, i, j, k := 1<<12, 0, 0, 0; b != 0; b, k = b>>1, k+1 {
					if bits&b != 0 {
						w.cparts[7][j] = parts[k] // 분할 |k|는 세로줄로 간다
						j++
					} else {
						w.rparts[7][i] = parts[k] // 분할 |k|는 가로줄로 간다
						i++
					}
				}
				w.place(7)

//line perfect-partition-square/perfect-partition-square.gw:186

//line perfect-partition-square/perfect-partition-square.gw:212
				emit.Lock()
				units[n].done = true
				for ndone < len(units) && units[ndone].done {

//line perfect-partition-square/perfect-partition-square.gw:225
					u := &units[ndone]
					for _, s := range u.sols {
						count++
						if count%modulus == 0 {
							fmt.Printf("%d: %d %d %d %d %d %d %d\n", count, s[0], s[1], s[2], s[3], s[4], s[5], s[6])
						}
					}
					fmt.Fprintf(os.Stderr, "부분 문제 %x 끝. 여태 찾은 해는 %d개다.\n", u.bits, count)
					u.sols = nil

//line perfect-partition-square/perfect-partition-square.gw:216
					ndone++
				}
				emit.Unlock()

//line perfect-partition-square/perfect-partition-square.gw:187
			}
		}()
	}
	wg.Wait()

//line perfect-partition-square/perfect-partition-square.gw:84
}
