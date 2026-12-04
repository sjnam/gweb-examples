//line prjeuler152/prjeuler152.gw:41
package main

import (
	"cmp"
	"flag"
	"fmt"
	"math/bits"
	"slices"
	"strings"
)

//line prjeuler152/prjeuler152.gw:100
type choice struct {
	v    int64  // 고른 분모들의 $D/n^2$을 모두 더한 값
	mask uint32 // 고른 분모들을 |denoms|의 첨자 비트로
}

type layer struct {
	p      int64      // 이 층의 소수
	denoms []int64    // $P(n)=p$인 분모 $n$들
	w      []int64    // 분모마다의 무게
	div    int64      // 무게의 합이 이것으로 나뉘어떨어져야 고를 거리가 된다
	mod    int64      // 고를 거리를 이것을 법으로 한 나머지로 가른다
	bucket [][]choice // 나머지마다 고를 거리들, 값이 작은 것부터
	top    int64      // 고를 거리의 값 가운데 가장 큰 것
}

//line prjeuler152/prjeuler152.gw:299
var (
	nflag   = flag.Int64("n", 80, "분모의 상한 N")
	allflag = flag.Bool("all", false, "답을 저마다 분모 집합으로 찍는다")

	layers []layer   // 탐색할 층들, 소수가 큰 것부터
	rest   []int64   // |rest[i]|는 층 |i|부터 끝까지 고를 수 있는 가장 큰 합
	target int64     // $D/2$
	pick   []uint32  // 층마다 지금 고른 것
	count  int64     // 찾은 답의 수
	sols   [][]int64 // 플래그 \.{-all}이면 답들
)

//line prjeuler152/prjeuler152.gw:312
func descend(i int, s int64) {
	if i == len(layers) {

//line prjeuler152/prjeuler152.gw:335
		count++
		if *allflag {
			var ds []int64
			for j, L := range layers {
				for b, n := range L.denoms {
					if pick[j]>>b&1 != 0 {
						ds = append(ds, n)
					}
				}
			}
			slices.Sort(ds)
			sols = append(sols, ds)
		}

//line prjeuler152/prjeuler152.gw:315
		return
	}
	if s+rest[i] < target {
		return
	}
	L := &layers[i]
	for c := range slices.Values(L.bucket[(target-s)%L.mod]) {
		if s+c.v > target {
			break
		}
		pick[i] = c.mask
		descend(i+1, s+c.v)
	}
}

//line prjeuler152/prjeuler152.gw:56
func main() {
	flag.Parse()
	N := *nflag

//line prjeuler152/prjeuler152.gw:60

//line prjeuler152/prjeuler152.gw:119
	var primes []int64
next:
	for p := N; p >= 2; p-- {
		for d := int64(2); d*d <= p; d++ {
			if p%d == 0 {
				continue next
			}
		}
		primes = append(primes, p)
	}

//line prjeuler152/prjeuler152.gw:61

//line prjeuler152/prjeuler152.gw:157
	D := int64(1)
	small := map[int64]int64{}
	for q := range slices.Values(primes) {
		if q*q > N {
			continue
		}
		qk := q
		for qk*q <= N {
			qk *= q
		}
		hi, lo := bits.Mul64(uint64(D), uint64(qk*qk))
		if hi != 0 || lo >= 1<<62 {
			panic(fmt.Sprintf("N = %d이면 D가 int64에 들지 않는다", N))
		}
		D = int64(lo)
		small[q] = qk * qk
	}
	target = D / 2

//line prjeuler152/prjeuler152.gw:62

//line prjeuler152/prjeuler152.gw:208
	var all []layer
	for p := range slices.Values(primes) {
		L := layer{p: p, div: p * p, mod: 1}
		if qe, ok := small[p]; ok {
			L.div, L.mod = 1, qe
		}
		for n := p; n <= N; n += p {

//line prjeuler152/prjeuler152.gw:226
			m := n / p
			for d := int64(2); d <= p; d++ {
				for m%d == 0 {
					m /= d
				}
			}
			if m != 1 {
				continue
			}

//line prjeuler152/prjeuler152.gw:216
			L.denoms = append(L.denoms, n)
			L.w = append(L.w, D/(n*n/L.div))
		}
		all = append(all, L)
	}

//line prjeuler152/prjeuler152.gw:63

//line prjeuler152/prjeuler152.gw:245
	for L := range slices.Values(all) {

//line prjeuler152/prjeuler152.gw:257
		k := len(L.denoms)
		if k > 30 {
			panic(fmt.Sprintf("소수 %d의 층에 분모가 %d개나 있다", L.p, k))
		}
		sum := make([]int64, 1<<k)
		for x := 1; x < len(sum); x++ {
			sum[x] = sum[x&(x-1)] + L.w[bits.TrailingZeros(uint(x))]
		}

//line prjeuler152/prjeuler152.gw:247

//line prjeuler152/prjeuler152.gw:272
		L.bucket = make([][]choice, L.mod)
		for x, s := range sum {
			if s%L.div != 0 {
				continue
			}
			v := s / L.div
			L.bucket[v%L.mod] = append(L.bucket[v%L.mod], choice{v, uint32(x)})
			L.top = max(L.top, v)
		}
		for b := range slices.Values(L.bucket) {
			slices.SortFunc(b, func(x, y choice) int { return cmp.Compare(x.v, y.v) })
		}

//line prjeuler152/prjeuler152.gw:248
		if L.top > 0 {
			layers = append(layers, L)
		}
	}

//line prjeuler152/prjeuler152.gw:64

//line prjeuler152/prjeuler152.gw:289
	rest = make([]int64, len(layers)+1)
	for i := len(layers) - 1; i >= 0; i-- {
		rest[i] = rest[i+1] + layers[i].top
	}

//line prjeuler152/prjeuler152.gw:66
	pick = make([]uint32, len(layers))
	descend(0, 0)
	fmt.Println(count)

//line prjeuler152/prjeuler152.gw:70

//line prjeuler152/prjeuler152.gw:354
	known := map[int64]int64{45: 3, 80: 301, 100: 19860, 110: 114532, 124: 532715}
	if want, ok := known[N]; ok && count != want {
		panic(fmt.Sprintf("퇴행: N = %d에서 %d가 나왔는데 %d이어야 한다", N, count, want))
	}

//line prjeuler152/prjeuler152.gw:72
	if *allflag {

//line prjeuler152/prjeuler152.gw:362
		slices.SortFunc(sols, slices.Compare)
		for i, ds := range sols {
			terms := make([]string, len(ds))
			for j, d := range ds {
				terms[j] = fmt.Sprintf("1/%d²", d)
			}
			fmt.Printf("%3d: 1/2 = %s\n", i+1, strings.Join(terms, " + "))
		}

//line prjeuler152/prjeuler152.gw:74
	}
}
