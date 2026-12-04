//line floyd/floyd.gw:59
package main

import (
	"flag"
	"fmt"
	"math"
	"math/big"
	"math/bits"
	"sort"
	"time"
)

//line floyd/floyd.gw:162
type family struct {
	s, m, max int      // 제곱 인수 없는 부분, 수의 개수, 계수의 최댓값
	ip        []int    // 값 $c\sqrt s$의 정수 부분
	fr        []uint64 // 값 $c\sqrt s$의 소수 부분, $2^{-64}$ 단위
}

//line floyd/floyd.gw:277
type table struct {
	fr   []uint64 // 소수 부분, $2^{-64}$ 단위
	ip   []uint8  // 정수 부분
	code []uint32 // 계수 조합의 번호
}

//line floyd/floyd.gw:429
type cand struct {
	r      uint64 // 남은 오차, $2^{-64}$ 단위
	ca, cb uint32 // 표 $A$와 $B$의 계수 조합 번호
	k      int    // 손잡이
}

//line floyd/floyd.gw:195
var (
	knob   family   // 제곱수 묶음, 곧 정수 손잡이
	kmax   int      // 손잡이의 최댓값 $28$
	dA, dB []family // 무리 $A$와 $B$의 묶음들
	A, B   table    // 두 무리가 내는 합의 표, 소수 부분으로 정렬했다
)

//line floyd/floyd.gw:251
var (
	Ti int    // 목표 값의 정수 부분 $119$
	Tf uint64 // 목표 값의 소수 부분, $2^{-64}$ 단위
)

//line floyd/floyd.gw:436
const slack = 32 // 오차의 여유, $2^{-64}$ 단위

var (
	best  = [2]cand{{r: 1 << 44}, {r: 1 << 44}} // 최선과 차선
	evals int                                   // 잰 짝의 수
)

//line floyd/floyd.gw:226
func root(n int64, b uint) *big.Int {
	x := new(big.Int).Lsh(big.NewInt(n), 2*b)
	return x.Sqrt(x)
}

//line floyd/floyd.gw:235
func split(x *big.Int) (int, uint64) {
	lo := new(big.Int).And(x, new(big.Int).SetUint64(math.MaxUint64))
	return int(new(big.Int).Rsh(x, 64).Int64()), lo.Uint64()
}

//line floyd/floyd.gw:288
func build(ds []family) table {
	n := 1
	for _, f := range ds {
		n *= f.max + 1
	}
	t := table{make([]uint64, n), make([]uint8, n), make([]uint32, n)}

//line floyd/floyd.gw:304
	cur := make([]int, len(ds)) // 묶음마다 지금의 계수
	var fr uint64
	ip := 0
	for i := 0; i < n; i++ {
		t.fr[i], t.ip[i], t.code[i] = fr, uint8(ip), uint32(i)

//line floyd/floyd.gw:317
		for j := range ds {
			f := &ds[j]
			var b, c uint64
			fr, b = bits.Sub64(fr, f.fr[cur[j]], 0)
			ip -= f.ip[cur[j]] + int(b)
			if cur[j]++; cur[j] <= f.max {
				fr, c = bits.Add64(fr, f.fr[cur[j]], 0)
				ip += f.ip[cur[j]] + int(c)
				break
			}
			cur[j] = 0
		}

//line floyd/floyd.gw:310
	}

//line floyd/floyd.gw:295

//line floyd/floyd.gw:334
	u := table{make([]uint64, n), make([]uint8, n), make([]uint32, n)}
	for sh := uint(0); sh < 64; sh += 16 {
		var cnt [1 << 16]int
		for _, x := range t.fr {
			cnt[x>>sh&0xffff]++
		}
		for d, sum := 0, 0; d < len(cnt); d++ {
			cnt[d], sum = sum, sum+cnt[d]
		}
		for i, x := range t.fr {
			d := x >> sh & 0xffff
			j := cnt[d]
			cnt[d]++
			u.fr[j], u.ip[j], u.code[j] = x, t.ip[i], t.code[i]
		}
		t, u = u, t
	}

//line floyd/floyd.gw:296
	return t
}

//line floyd/floyd.gw:412
func dist(a, b uint64) uint64 {
	if a-b < b-a {
		return a - b
	}
	return b - a
}

//line floyd/floyd.gw:458
func eval(ia, ib int) {
	evals++
	F, c := bits.Add64(A.fr[ia], B.fr[ib], 0)
	base := Ti - int(A.ip[ia]) - int(B.ip[ib]) - int(c)
	if Tf < F {
		base--
	}
	k, r := base, Tf-F
	if r >= 1<<63 {
		k, r = base+1, -r
	}
	if k < 0 || k > kmax {
		return
	}

//line floyd/floyd.gw:476
	x := cand{r, A.code[ia], B.code[ib], k}
	if r < best[0].r {
		best[0], best[1] = x, best[0]
	} else if r < best[1].r {
		best[1] = x
	}

//line floyd/floyd.gw:473
}

//line floyd/floyd.gw:512
func realize(x cand) [][]int {
	fs := append(append([]family{}, dA...), dB...)
	coef := append(decode(x.ca, dA), decode(x.cb, dB)...)
	fs, coef = append(fs, knob), append(coef, x.k)

//line floyd/floyd.gw:537
	choices := make([][][]int, len(fs)) // 묶음마다 고를 수 있는 수의 목록들
	for t, f := range fs {
		for mask := 0; mask < 1<<f.m; mask++ {
			sum, ns := 0, []int{}
			for j := 1; j <= f.m; j++ {
				if mask&(1<<(j-1)) != 0 {
					sum, ns = sum+j, append(ns, j*j*f.s)
				}
			}
			if sum == coef[t] {
				choices[t] = append(choices[t], ns)
			}
		}
	}

//line floyd/floyd.gw:517

//line floyd/floyd.gw:555
	var parts [][]int
	pick := make([]int, len(fs))
	for {
		var g []int
		for t, i := range pick {
			g = append(g, choices[t][i]...)
		}
		sort.Ints(g)
		parts = append(parts, g)
		t := 0
		for ; t < len(pick); t++ {
			if pick[t]++; pick[t] < len(choices[t]) {
				break
			}
			pick[t] = 0
		}
		if t == len(pick) {
			break
		}
	}

//line floyd/floyd.gw:518
	return parts
}

//line floyd/floyd.gw:524
func decode(code uint32, ds []family) []int {
	c := make([]int, len(ds))
	x := int(code)
	for j, f := range ds {
		c[j], x = x%(f.max+1), x/(f.max+1)
	}
	return c
}

//line floyd/floyd.gw:581
func bigDiff(g []int) *big.Float {
	in := map[int]bool{}
	for _, n := range g {
		in[n] = true
	}
	d := new(big.Float).SetPrec(256)
	for n := 1; n <= 50; n++ {
		x := new(big.Float).SetPrec(256).SetInt64(int64(n))
		x.Sqrt(x)
		if in[n] {
			d.Add(d, x)
		} else {
			d.Sub(d, x)
		}
	}
	return d
}

//line floyd/floyd.gw:75
func main() {

//line floyd/floyd.gw:91
	verbose := flag.Bool("v", false, "자세히 찍기")
	flag.Parse()
	start := time.Now()

//line floyd/floyd.gw:77

//line floyd/floyd.gw:244
	tot := new(big.Int)
	for n := int64(1); n <= 50; n++ {
		tot.Add(tot, root(n, 128))
	}
	Ti, Tf = split(tot.Rsh(tot, 65))

//line floyd/floyd.gw:78

//line floyd/floyd.gw:141
	var fams []family
	where := map[int]int{} // $s$의 묶음이 |fams|의 몇째인가
	for n := 1; n <= 50; n++ {
		j := 7
		for n%(j*j) != 0 {
			j--
		}
		s := n / (j * j)
		if i, ok := where[s]; ok {
			fams[i].m = j
		} else {
			where[s] = len(fams)
			fams = append(fams, family{s: s, m: j})
		}
	}

//line floyd/floyd.gw:79

//line floyd/floyd.gw:260
	for i := range fams {
		f := &fams[i]
		f.max = f.m * (f.m + 1) / 2
		f.ip = make([]int, f.max+1)
		f.fr = make([]uint64, f.max+1)
		for c := 1; c <= f.max; c++ {
			f.ip[c], f.fr[c] = split(root(int64(c*c*f.s), 64))
		}
	}

//line floyd/floyd.gw:80

//line floyd/floyd.gw:185
	knob = fams[0]
	kmax = knob.max
	rest := fams[1 : len(fams)-1] // $s=47$을 뺀다
	dA, dB = rest[:9], rest[9:]
	A, B = build(dA), build(dB)
	tBuild := time.Since(start)

//line floyd/floyd.gw:81

//line floyd/floyd.gw:363
	nA := len(A.fr)
	p, prevW := -1, uint64(0)
	for ib := range B.fr {
		w := Tf - B.fr[ib]

//line floyd/floyd.gw:375
		if p < 0 || w > prevW {
			p = sort.Search(nA, func(i int) bool { return A.fr[i] >= w })
		} else {
			for p > 0 && A.fr[p-1] >= w {
				p--
			}
		}
		prevW = w

//line floyd/floyd.gw:368

//line floyd/floyd.gw:393
		for t := 0; t < nA; t++ {
			j := (p + t) % nA
			if t > 0 && dist(A.fr[j], w) > best[1].r+2*slack {
				break
			}
			eval(j, ib)
		}
		for t := 1; t < nA; t++ {
			j := (p - t + nA) % nA
			if t > 1 && dist(A.fr[j], w) > best[1].r+2*slack {
				break
			}
			eval(j, ib)
		}

//line floyd/floyd.gw:369
	}
	tSweep := time.Since(start)

//line floyd/floyd.gw:82

//line floyd/floyd.gw:491
	if best[1].r >= 1<<44 {
		fmt.Println("처음 문턱이 너무 낮았다!")
		return
	}
	if best[1].r-best[0].r <= 2*slack {
		fmt.Println("최선과 차선이 오차의 여유 안에 있다!")
		return
	}

//line floyd/floyd.gw:83

//line floyd/floyd.gw:611
	parts := realize(best[0])
	fmt.Printf("두 몫의 차가 가장 작은 분할은 %d가지다. 한 몫을 적으면 이렇다.\n",
		len(parts))
	for i, g := range parts {
		fmt.Printf("%2d: %v\n", i+1, g)
	}

//line floyd/floyd.gw:625
	in := map[int]bool{}
	for _, n := range parts[0] {
		in[n] = true
	}
	var sumG, sumO float64
	for n := 1; n <= 50; n++ {
		if in[n] {
			sumG += math.Sqrt(float64(n))
		} else {
			sumO += math.Sqrt(float64(n))
		}
	}
	fmt.Printf("첫째 분할의 두 합: %.15f, %.15f\n", sumG, sumO)

//line floyd/floyd.gw:618
	if *verbose {

//line floyd/floyd.gw:644
		fmt.Printf("\n표 A %d칸, 표 B %d칸, 짓는 데 %v\n", len(A.fr), len(B.fr), tBuild)
		fmt.Printf("짝을 %d번 쟀다 (B의 한 칸에 %.3f번), 모두 %v\n",
			evals, float64(evals)/float64(len(B.fr)), tSweep)

//line floyd/floyd.gw:620

//line floyd/floyd.gw:649
		fmt.Printf("최선의 남은 오차 %d단위 = %.6e\n", best[0].r, math.Ldexp(float64(best[0].r), -64))
		fmt.Printf("차선의 남은 오차 %d단위 = %.6e\n", best[1].r, math.Ldexp(float64(best[1].r), -64))
		fmt.Printf("둘의 간격이 오차의 여유 %d단위의 %d배를 넘으니 최선이 확실하다.\n",
			slack, (best[1].r-best[0].r)/slack)

//line floyd/floyd.gw:621

//line floyd/floyd.gw:658
		fmt.Printf("\n[고정밀도 확인 (math/big, 256비트)]\n")
		for i, g := range parts {
			fmt.Printf("%2d: 합1 - 합2 = %s\n", i+1, bigDiff(g).Text('e', 30))
		}
		g := realize(best[1])[0]
		fmt.Printf("차선: 합1 - 합2 = %s\n  %v\n", bigDiff(g).Text('e', 30), g)

//line floyd/floyd.gw:622
	}

//line floyd/floyd.gw:84
}
