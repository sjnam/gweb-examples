//line pipe-organ/pipe-organ.gw:41
package main

import (
	"fmt"
	"math/big"
	"math/bits"
	"strconv"
	"strings"
)

//line pipe-organ/pipe-organ.gw:95
const (
	nkeys  = 144     // 건반과 페달의 수
	nslots = 16 * 56 // 파이프 자리의 수
)

//line pipe-organ/pipe-organ.gw:103
type Bits [nslots / 64]uint64

//line pipe-organ/pipe-organ.gw:334
type division struct {
	name     string
	switches []int
	keys     []int
	blocks   [][]int
	limit    int
	sounds   map[uint64]int
	gf       poly
	perK     []poly
}

//line pipe-organ/pipe-organ.gw:489
type poly []*big.Int // $z^e$의 계수가 |p[e]|

//line pipe-organ/pipe-organ.gw:109
func organ(c uint32, key *[nkeys]bool) (b Bits) {
	C := func(i int) bool { return c>>i&1 == 1 }
	p := func(j int) bool { return 0 <= j && j < 32 && key[112+j] }
	for j := 0; j < 56; j++ {
		ss := key[j] || C(17) && key[56+j] || C(18) && p(j) // $s^*_j$
		gs := key[56+j] || C(19) && p(j)                    // $g^*_j$
		for i := 0; i < 16; i++ {
			var v bool

//line pipe-organ/pipe-organ.gw:129
			switch {
			case i <= 1:
				v = C(i) && p(j) || C(i+15) && p(j-12)
			case i == 2:
				v = C(i) && p(j)
			case i == 3 || i == 9:
				v = (C(i) || C(i+1) && j < 12) && (i == 3 && ss || i == 9 && gs)
			case i == 4 || i == 8:
				v = C(i) && j >= 12 && ss
			case i <= 7:
				v = C(i) && ss
			case i == 10:
				v = C(i) && j >= 12 && gs
			case i <= 12:
				v = C(i) && gs
			case i == 13:
				v = (C(13) || C(14)) && gs
			default:
				v = C(14) && gs
			}

//line pipe-organ/pipe-organ.gw:118
			if v {
				b.set(i, j)
			}
		}
	}
	return
}

//line pipe-organ/pipe-organ.gw:155
func single(c uint32, k int) Bits {
	var key [nkeys]bool
	key[k] = true
	return organ(c, &key)
}

//line pipe-organ/pipe-organ.gw:164
func (b *Bits) set(i, j int) { x := 56*i + j; b[x>>6] |= 1 << (x & 63) }

func (b Bits) count() (n int) {
	for _, w := range b {
		n += bits.OnesCount64(w)
	}
	return
}

//line pipe-organ/pipe-organ.gw:179
func (b Bits) or(o Bits) (r Bits) {
	for t := range b {
		r[t] = b[t] | o[t]
	}
	return
}

func (b Bits) within(o Bits) bool {
	for t := range b {
		if b[t]&^o[t] != 0 {
			return false
		}
	}
	return true
}

func (b Bits) list() (r []int) {
	for t, w := range b {
		for ; w != 0; w &= w - 1 {
			r = append(r, 64*t+bits.TrailingZeros64(w))
		}
	}
	return
}

//line pipe-organ/pipe-organ.gw:209
func soundID(b Bits) (u uint64) {
	for t, w := range b {
		for ; w != 0; w &= w - 1 {
			u = u<<10 | uint64(64*t+bits.TrailingZeros64(w)+1)
		}
	}
	return
}

//line pipe-organ/pipe-organ.gw:221
func verdict(ok bool) string {
	if ok {
		return "같다"
	}
	return "다르다"
}

//line pipe-organ/pipe-organ.gw:348
func (d *division) setting(k int) (c uint32) {
	for t, sw := range d.switches {
		if k>>t&1 == 1 {
			c |= 1 << sw
		}
	}
	return
}

//line pipe-organ/pipe-organ.gw:495
func unit() poly { return poly{big.NewInt(1)} }

func onePlus(n, m int) (r poly) {
	for t := 0; t <= m; t++ {
		r = r.addTerm(new(big.Int).Binomial(int64(m), int64(t)), t*n)
	}
	return
}

//line pipe-organ/pipe-organ.gw:508
func (a poly) addTerm(c *big.Int, e int) poly {
	for len(a) <= e {
		a = append(a, new(big.Int))
	}
	a[e].Add(a[e], c)
	return a
}

func (a poly) addShift(b poly, s int) poly {
	for e, c := range b {
		if c.Sign() != 0 {
			a = a.addTerm(c, e+s)
		}
	}
	return a
}

//line pipe-organ/pipe-organ.gw:528
func (a poly) plus(s int64, b poly) (r poly) {
	r = r.addShift(a, 0)
	for e, c := range b {
		r = r.addTerm(new(big.Int).Mul(big.NewInt(s), c), e)
	}
	return
}

func (a poly) mul(b poly) (r poly) {
	for i, x := range a {
		for j, y := range b {
			if x.Sign() != 0 && y.Sign() != 0 {
				r = r.addTerm(new(big.Int).Mul(x, y), i+j)
			}
		}
	}
	return
}

//line pipe-organ/pipe-organ.gw:550
func (a poly) pow(n int) poly {
	r := unit()
	for ; n > 0; n-- {
		r = r.mul(a)
	}
	return r
}

//line pipe-organ/pipe-organ.gw:561
func (a poly) coef(e int) *big.Int {
	if e < len(a) {
		return a[e]
	}
	return new(big.Int)
}

func (a poly) equal(b poly) bool {
	for e := 0; e < len(a) || e < len(b); e++ {
		if a.coef(e).Cmp(b.coef(e)) != 0 {
			return false
		}
	}
	return true
}

//line pipe-organ/pipe-organ.gw:698
func f(n int) poly { return onePlus(n, 56).plus(-1, unit()) }

//line pipe-organ/pipe-organ.gw:699
func g(m, n int) poly { return onePlus(n, 12).mul(onePlus(m, 44).plus(-1, unit())) }

//line pipe-organ/pipe-organ.gw:789
func chains(a, b int) (long, short poly) {
	long = unit().addTerm(big.NewInt(3), a+2*b).addTerm(big.NewInt(2), 2*a+3*b).
		addTerm(big.NewInt(1), 2*a+4*b).addTerm(big.NewInt(1), 3*a+4*b)
	short = unit().addTerm(big.NewInt(2), a+2*b).addTerm(big.NewInt(1), 2*a+3*b)
	return
}

func hPrinted(a, b int) poly {
	long, short := chains(a, b)
	return long.pow(8).mul(short.pow(4).plus(-1, unit()))
}

func hFixed(a, b int) poly {
	long, short := chains(a, b)
	return long.pow(8).mul(short.pow(4)).plus(-1, unit())
}

//line pipe-organ/pipe-organ.gw:55
func main() {

//line pipe-organ/pipe-organ.gw:234
	var allKeys [nkeys]bool
	for k := range allKeys {
		allKeys[k] = true
	}
	all := organ(1<<20-1, &allKeys)
	var off Bits
	for i := 0; i < 16; i++ {
		for j := 0; j < 56; j++ {
			if i <= 1 && j >= 44 || i == 2 && j >= 32 ||
				(i == 4 || i == 8 || i == 10) && j < 12 {
				off.set(i, j)
			}
		}
	}
	fmt.Printf("(a) 울리는 파이프는 %d개이고, 늘 꺼진 자리는 책과 %s.\n",
		all.count(), verdict(all.count()+off.count() == nslots &&
			all.or(off).count() == nslots))

//line pipe-organ/pipe-organ.gw:57

//line pipe-organ/pipe-organ.gw:269
	var cands []uint32
	for c := uint32(0); c < 1<<20; c++ {
		if organ(c, &allKeys).count() >= 811 {
			cands = append(cands, c)
		}
	}

//line pipe-organ/pipe-organ.gw:292
	masks := make([][nkeys]Bits, len(cands))
	for ci, c := range cands {
		for k := 0; k < nkeys; k++ {
			masks[ci][k] = single(c, k)
		}
	}

//line pipe-organ/pipe-organ.gw:276
	var lack []string
	for _, x := range all.list() {
		S := all
		S[x>>6] &^= 1 << (x & 63)

//line pipe-organ/pipe-organ.gw:300
		for ci, c := range cands {
			var key [nkeys]bool
			for k := range key {
				key[k] = masks[ci][k].within(S)
			}
			if organ(c, &key) == S {
				lack = append(lack, fmt.Sprintf("(%d,%d)", x/56, x%56))
				break
			}
		}

//line pipe-organ/pipe-organ.gw:281
	}
	fmt.Printf("(g) 파이프를 811개 이상 울릴 수 있는 설정은 %d가지다.\n", len(cands))
	fmt.Printf("    Q_811 = %d (책에는 12): %s 하나가 빠진 소리\n",
		len(lack), strings.Join(lack, " "))

//line pipe-organ/pipe-organ.gw:58

//line pipe-organ/pipe-organ.gw:361
	pedal := &division{name: "P", switches: []int{0, 1, 2, 15, 16}, limit: 6}
	for j := 0; j < 32; j++ {
		pedal.keys = append(pedal.keys, 112+j)
	}
	for r := 0; r < 12; r++ {
		var chain []int
		for j := r; j < 32; j += 12 {
			chain = append(chain, 112+j)
		}
		pedal.blocks = append(pedal.blocks, chain)
	}

//line pipe-organ/pipe-organ.gw:376
	swell := &division{name: "S", switches: []int{3, 4, 5, 6, 7, 8}, limit: 4}
	great := &division{name: "G", switches: []int{9, 10, 11, 12, 13, 14}, limit: 4}
	for j := 0; j < 56; j++ {
		swell.keys = append(swell.keys, j)
		swell.blocks = append(swell.blocks, []int{j})
		great.keys = append(great.keys, 56+j)
		great.blocks = append(great.blocks, []int{56 + j})
	}

//line pipe-organ/pipe-organ.gw:373
	divs := []*division{pedal, swell, great}

//line pipe-organ/pipe-organ.gw:59
	for _, d := range divs {

//line pipe-organ/pipe-organ.gw:392
		d.sounds = map[uint64]int{}
		for k := 0; k < 1<<len(d.switches); k++ {
			c := d.setting(k)
			var masks []Bits
			for _, key := range d.keys {
				if m := single(c, key); m.count() > 0 {
					masks = append(masks, m)
				}
			}

//line pipe-organ/pipe-organ.gw:408
			var grow func(start int, u Bits)
			grow = func(start int, u Bits) {
				id := soundID(u)
				if _, ok := d.sounds[id]; !ok {
					d.sounds[id] = k
				}
				for t := start; t < len(masks); t++ {
					if v := u.or(masks[t]); v.count() <= d.limit {
						grow(t+1, v)
					}
				}
			}
			grow(0, Bits{})

//line pipe-organ/pipe-organ.gw:402
		}

//line pipe-organ/pipe-organ.gw:61

//line pipe-organ/pipe-organ.gw:432
		nset := 1 << len(d.switches)
		tabs := make([]map[Bits]uint64, len(d.blocks))
		for bi, blk := range d.blocks {
			tabs[bi] = map[Bits]uint64{}
			for k := 0; k < nset; k++ {
				c := d.setting(k)
				for a := 0; a < 1<<len(blk); a++ {
					var key [nkeys]bool
					for t, kk := range blk {
						key[kk] = a>>t&1 == 1
					}
					tabs[bi][organ(c, &key)] |= 1 << k
				}
			}
		}

//line pipe-organ/pipe-organ.gw:457
		full := uint64(1)<<nset - 1
		dp := map[uint64]poly{full: unit()}
		for _, t := range tabs {
			next := map[uint64]poly{}
			for m, p := range dp {
				for pat, pm := range t {
					m2 := m & pm
					if m2 == 0 {
						continue
					}
					next[m2] = next[m2].addShift(p, pat.count())
				}
			}
			dp = next
		}

//line pipe-organ/pipe-organ.gw:478
		d.gf, d.perK = poly{}, make([]poly, nset)
		for m, p := range dp {
			k := bits.TrailingZeros64(m)
			d.gf = d.gf.addShift(p, 0)
			d.perK[k] = d.perK[k].addShift(p, 0)
		}

//line pipe-organ/pipe-organ.gw:62

//line pipe-organ/pipe-organ.gw:582
		nk := 1 << len(d.switches)
		small := make([][]int64, nk)
		for k := range small {
			small[k] = make([]int64, d.limit+1)
		}
		for id, k := range d.sounds {
			small[k][(bits.Len64(id)+9)/10]++
		}
		ok := true
		for k := range small {
			for n, c := range small[k] {
				ok = ok && d.perK[k].coef(n).Cmp(big.NewInt(c)) == 0
			}
		}
		fmt.Printf("%s: 늘어놓은 작은 소리(%d파이프까지)가 동적 계획과 설정마다 %s.\n",
			d.name, d.limit, verdict(ok))

//line pipe-organ/pipe-organ.gw:63
	}

//line pipe-organ/pipe-organ.gw:603
	P, S, G := pedal.gf, swell.gf, great.gf
	Q := P.mul(S).mul(G)

//line pipe-organ/pipe-organ.gw:65

//line pipe-organ/pipe-organ.gw:611
	type term struct {
		e int
		c string
	}
	for _, row := range []struct {
		name  string
		p     poly
		terms []term
	}{
		{"P", P, []term{{0, "1"}, {1, "120"}, {2, "2336"}, {3, "22848"},
			{10, "324113168"}, {119, "8"}, {120, "1"}}},
		{"S", S, []term{{0, "1"}, {1, "312"}, {2, "9312"}, {3, "155720"},
			{10, "180657383126"}, {308, "12"}, {312, "1"}}},
		{"G", G, []term{{0, "1"}, {1, "268"}, {2, "8146"}, {3, "139452"},
			{10, "178087336020"}, {374, "12"}, {380, "1"}}},

//line pipe-organ/pipe-organ.gw:634
		{"Q", Q, []term{{0, "1"}, {1, "700"}, {2, "173010"}, {3, "18838948"},
			{4, "1054376915"}, {5, "38386611728"}, {6, "1039287557076"},
			{7, "22560539157160"}, {8, "410723052356833"}, {9, "6457608682396156"},
			{10, "89490036797524716"}, {811, "12"}, {812, "1"}}},

//line pipe-organ/pipe-organ.gw:627
	} {

//line pipe-organ/pipe-organ.gw:642
		var diff []string
		for _, t := range row.terms {
			if got := row.p.coef(t.e).String(); got != t.c {
				diff = append(diff, fmt.Sprintf("z^%d의 계수가 책에는 %s, 셈은 %s",
					t.e, t.c, got))
			}
		}
		last, prev := row.terms[len(row.terms)-1].e, row.terms[len(row.terms)-2].e
		for e := prev + 1; e < len(row.p); e++ {
			if e != last && row.p.coef(e).Sign() != 0 {
				diff = append(diff, fmt.Sprintf("z^%d의 계수가 0이 아니다", e))
			}
		}
		if diff == nil {
			diff = []string{"적힌 항이 모두 맞다"}
		}
		fmt.Printf("%s(z): %s\n", row.name, strings.Join(diff, "; "))

//line pipe-organ/pipe-organ.gw:629
	}

//line pipe-organ/pipe-organ.gw:665
	book := []string{".5", ".2", ".06", ".01", ".003", ".0005", ".00009", ".00002",
		".000003"}
	okr := true
	for n := 2; n <= 10; n++ {
		x, _ := new(big.Rat).SetFrac(Q[n], new(big.Int).Binomial(812, int64(n))).Float64()
		got, _ := strconv.ParseFloat(fmt.Sprintf("%.1g", x), 64)
		want, _ := strconv.ParseFloat(book[n-2], 64)
		okr = okr && got == want
	}
	fmt.Printf("Q_n/C(812,n)의 비율은 책과 %s.\n", verdict(okr))

//line pipe-organ/pipe-organ.gw:679
	m := 0
	for S.coef(m+1).Cmp(G.coef(m+1)) > 0 {
		m++
	}
	rel := "="
	if S.coef(m+1).Cmp(G.coef(m+1)) < 0 {
		rel = "<"
	}
	fmt.Printf("S_n > G_n은 1 <= n <= %d에서 성립하고, n = %d에서는 S_n %s G_n이다.\n",
		m, m+1, rel)

//line pipe-organ/pipe-organ.gw:66

//line pipe-organ/pipe-organ.gw:730
	var badG []int
	for k := 0; k < 64; k++ {
		c9, c10, c11, c12, c13, c14 := k&1, k>>1&1, k>>2&1, k>>3&1, k>>4&1, k>>5&1
		t := c11 + c12 + c13 + 3*c14
		F := unit()
		switch {
		case k == 0:
		case c13 == 1 && c14 == 1:
			F = poly{}
		case c10 == 0:
			F = f(c9 + t)
		default:
			F = g(c9+1+t, 1+t)
		}
		if !F.equal(great.perK[k]) {
			badG = append(badG, k)
		}
	}
	fmt.Printf("G_k: 공식이 동적 계획과 다른 k = %v\n", badG)

//line pipe-organ/pipe-organ.gw:755
	var badS []int
	for k := 0; k < 64; k++ {
		c3, c4, c5, c6, c7, c8 := k&1, k>>1&1, k>>2&1, k>>3&1, k>>4&1, k>>5&1
		F := unit()
		switch {
		case k == 0:
		case k == 32:
			F = onePlus(1, 44).plus(-1, unit())
		case c4 == 0 && c8 == 0:
			F = f(c3 + c5 + c6 + c7)
		default:
			F = g(c3+c4+c5+c6+c7+c8, max(c3, c4)+c5+c6+c7)
		}
		if !F.equal(swell.perK[k]) {
			badS = append(badS, k)
		}
	}
	fmt.Printf("S_k: 공식이 동적 계획과 다른 k = %v\n", badS)

//line pipe-organ/pipe-organ.gw:707
	for _, v := range []struct {
		name string
		h    func(a, b int) poly
	}{{"인쇄된 h", hPrinted}, {"고친 h", hFixed}} {
		var bad []string
		total := poly{}
		for k := 0; k < 32; k++ {

//line pipe-organ/pipe-organ.gw:815
			c0, c1, c2, c15, c16 := k&1, k>>1&1, k>>2&1, k>>3&1, k>>4&1
			e := c15 + c16
			F, kind := unit(), "0"
			switch {
			case k == 0:
			case k == 31:
				F, kind = v.h(1, 2), "31"
			case c0*c15 == 0 && c1*c16 == 0 && c0+c1+c2 == 0:
				F, kind = onePlus(e, 32).plus(-1, onePlus(e, 20)), "첫째"
			case c0*c15 == 0 && c1*c16 == 0:
				F, kind = onePlus(c0+c1+c2+e, 32).plus(-1, unit()), "첫째"
			case c0 == c15 && c1 == c16 && c2 == 0:

//line pipe-organ/pipe-organ.gw:838
				a := c0 + c1
				X := unit().addTerm(big.NewInt(3), 2*a).addTerm(big.NewInt(2), 3*a).
					addTerm(big.NewInt(1), 4*a)
				Y := unit().addTerm(big.NewInt(2), 2*a).addTerm(big.NewInt(1), 3*a)
				Z := onePlus(2*a, 1)
				F = X.pow(8).mul(Y.pow(4)).plus(-2, Y.pow(8).mul(Z.pow(4))).plus(1, Z.pow(8))

//line pipe-organ/pipe-organ.gw:828
				kind = "둘째"
			default:
				F, kind = v.h(c0+c1+c2+e-2, 1), "나머지"
			}

//line pipe-organ/pipe-organ.gw:715
			total = total.plus(1, F)
			if !F.equal(pedal.perK[k]) {
				bad = append(bad, fmt.Sprintf("%d(%s)", k, kind))
			}
		}
		fmt.Printf("%s: P_k가 다른 k = [%s]; P_3 = %s, P_10 = %s\n", v.name,
			strings.Join(bad, " "), total.coef(3), total.coef(10))
	}

//line pipe-organ/pipe-organ.gw:67

//line pipe-organ/pipe-organ.gw:854
	var alone Bits
	for _, d := range divs {
		for id := range d.sounds {
			if id != 0 && id < 1<<10 {
				alone[(id-1)>>6] |= 1 << ((id - 1) & 63)
			}
		}
	}
	var deep Bits
	for j := 0; j < 56; j++ {
		deep.set(14, j)
		deep.set(15, j)
	}
	fmt.Printf("(f) Q_1 = %d이고, 혼자 울릴 수 없는 파이프는 줄 14와 15라는 것이 책과 %s.\n",
		alone.count(), verdict(alone.or(deep) == all && alone.count()+deep.count() == 812))

//line pipe-organ/pipe-organ.gw:877
	okE := true
	for i := 0; i < 16; i++ {
		for i2 := 0; i2 < 16; i2++ {
			book := !(i == 2 || i >= 14 || i2 <= 2 || i2 >= 14 ||
				i != i2 && (3 <= i && i <= 8 && 3 <= i2 && i2 <= 8 ||
					9 <= i && 9 <= i2))

//line pipe-organ/pipe-organ.gw:892
			can := true
			for t, d := range divs {
				var part Bits
				for _, x := range [][2]int{{i, 40}, {i2, 50}} {
					if x[0] >= []int{0, 3, 9}[t] && x[0] < []int{3, 9, 16}[t] {
						part.set(x[0], x[1])
					}
				}
				if _, ok := d.sounds[soundID(part)]; !ok {
					can = false
				}
			}

//line pipe-organ/pipe-organ.gw:884
			okE = okE && can == book
		}
	}
	fmt.Printf("(e) 256가지 쌍의 판정이 책과 %s.\n", verdict(okE))

//line pipe-organ/pipe-organ.gw:68
}
