//line pipe-organ/pipe-organ.gw:47
package main

import (
	"fmt"
	"math/big"
	"math/bits"
	"strconv"
	"strings"
)

//line pipe-organ/pipe-organ.gw:104
const (
	nkeys  = 144     // number of keys and pedals
	nslots = 16 * 56 // number of pipe positions
)

//line pipe-organ/pipe-organ.gw:112
type Bits [nslots / 64]uint64

//line pipe-organ/pipe-organ.gw:357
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

//line pipe-organ/pipe-organ.gw:519
type poly []*big.Int // the coefficient of $z^e$ is |p[e]|

//line pipe-organ/pipe-organ.gw:119
func organ(c uint32, key *[nkeys]bool) (b Bits) {
	C := func(i int) bool { return c>>i&1 == 1 }
	p := func(j int) bool { return 0 <= j && j < 32 && key[112+j] }
	for j := 0; j < 56; j++ {
		ss := key[j] || C(17) && key[56+j] || C(18) && p(j) // $s^*_j$
		gs := key[56+j] || C(19) && p(j)                    // $g^*_j$
		for i := 0; i < 16; i++ {
			var v bool

//line pipe-organ/pipe-organ.gw:139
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

//line pipe-organ/pipe-organ.gw:128
			if v {
				b.set(i, j)
			}
		}
	}
	return
}

//line pipe-organ/pipe-organ.gw:167
func single(c uint32, k int) Bits {
	var key [nkeys]bool
	key[k] = true
	return organ(c, &key)
}

//line pipe-organ/pipe-organ.gw:176
func (b *Bits) set(i, j int) { x := 56*i + j; b[x>>6] |= 1 << (x & 63) }

func (b Bits) count() (n int) {
	for _, w := range b {
		n += bits.OnesCount64(w)
	}
	return
}

//line pipe-organ/pipe-organ.gw:193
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

//line pipe-organ/pipe-organ.gw:224
func soundID(b Bits) (u uint64) {
	for t, w := range b {
		for ; w != 0; w &= w - 1 {
			u = u<<10 | uint64(64*t+bits.TrailingZeros64(w)+1)
		}
	}
	return
}

//line pipe-organ/pipe-organ.gw:237
func verdict(ok bool) string {
	if ok {
		return "agree"
	}
	return "do not agree"
}

//line pipe-organ/pipe-organ.gw:371
func (d *division) setting(k int) (c uint32) {
	for t, sw := range d.switches {
		if k>>t&1 == 1 {
			c |= 1 << sw
		}
	}
	return
}

//line pipe-organ/pipe-organ.gw:526
func unit() poly { return poly{big.NewInt(1)} }

func onePlus(n, m int) (r poly) {
	for t := 0; t <= m; t++ {
		r = r.addTerm(new(big.Int).Binomial(int64(m), int64(t)), t*n)
	}
	return
}

//line pipe-organ/pipe-organ.gw:539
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

//line pipe-organ/pipe-organ.gw:559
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

//line pipe-organ/pipe-organ.gw:581
func (a poly) pow(n int) poly {
	r := unit()
	for ; n > 0; n-- {
		r = r.mul(a)
	}
	return r
}

//line pipe-organ/pipe-organ.gw:593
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

//line pipe-organ/pipe-organ.gw:733
func f(n int) poly { return onePlus(n, 56).plus(-1, unit()) }

//line pipe-organ/pipe-organ.gw:734
func g(m, n int) poly { return onePlus(n, 12).mul(onePlus(m, 44).plus(-1, unit())) }

//line pipe-organ/pipe-organ.gw:831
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

//line pipe-organ/pipe-organ.gw:61
func main() {

//line pipe-organ/pipe-organ.gw:251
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
	fmt.Printf("(a) %d pipes can sound, and the always-dead positions %s with the book.\n",
		all.count(), verdict(all.count()+off.count() == nslots &&
			all.or(off).count() == nslots))

//line pipe-organ/pipe-organ.gw:63

//line pipe-organ/pipe-organ.gw:288
	var cands []uint32
	for c := uint32(0); c < 1<<20; c++ {
		if organ(c, &allKeys).count() >= 811 {
			cands = append(cands, c)
		}
	}

//line pipe-organ/pipe-organ.gw:312
	masks := make([][nkeys]Bits, len(cands))
	for ci, c := range cands {
		for k := 0; k < nkeys; k++ {
			masks[ci][k] = single(c, k)
		}
	}

//line pipe-organ/pipe-organ.gw:295
	var lack []string
	for _, x := range all.list() {
		S := all
		S[x>>6] &^= 1 << (x & 63)

//line pipe-organ/pipe-organ.gw:320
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

//line pipe-organ/pipe-organ.gw:300
	}
	fmt.Printf("(g) %d settings can sound 811 or more pipes.\n", len(cands))
	fmt.Printf("    Q_811 = %d (the book says 12): sounds lacking one of %s\n",
		len(lack), strings.Join(lack, " "))

//line pipe-organ/pipe-organ.gw:64

//line pipe-organ/pipe-organ.gw:384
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

//line pipe-organ/pipe-organ.gw:399
	swell := &division{name: "S", switches: []int{3, 4, 5, 6, 7, 8}, limit: 4}
	great := &division{name: "G", switches: []int{9, 10, 11, 12, 13, 14}, limit: 4}
	for j := 0; j < 56; j++ {
		swell.keys = append(swell.keys, j)
		swell.blocks = append(swell.blocks, []int{j})
		great.keys = append(great.keys, 56+j)
		great.blocks = append(great.blocks, []int{56 + j})
	}

//line pipe-organ/pipe-organ.gw:396
	divs := []*division{pedal, swell, great}

//line pipe-organ/pipe-organ.gw:65
	for _, d := range divs {

//line pipe-organ/pipe-organ.gw:417
		d.sounds = map[uint64]int{}
		for k := 0; k < 1<<len(d.switches); k++ {
			c := d.setting(k)
			var masks []Bits
			for _, key := range d.keys {
				if m := single(c, key); m.count() > 0 {
					masks = append(masks, m)
				}
			}

//line pipe-organ/pipe-organ.gw:433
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

//line pipe-organ/pipe-organ.gw:427
		}

//line pipe-organ/pipe-organ.gw:67

//line pipe-organ/pipe-organ.gw:459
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

//line pipe-organ/pipe-organ.gw:486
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

//line pipe-organ/pipe-organ.gw:508
		d.gf, d.perK = poly{}, make([]poly, nset)
		for m, p := range dp {
			k := bits.TrailingZeros64(m)
			d.gf = d.gf.addShift(p, 0)
			d.perK[k] = d.perK[k].addShift(p, 0)
		}

//line pipe-organ/pipe-organ.gw:68

//line pipe-organ/pipe-organ.gw:615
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
		fmt.Printf("%s (up to %d pipes): the two counts %s in every setting.\n",
			d.name, d.limit, verdict(ok))

//line pipe-organ/pipe-organ.gw:69
	}

//line pipe-organ/pipe-organ.gw:636
	P, S, G := pedal.gf, swell.gf, great.gf
	Q := P.mul(S).mul(G)

//line pipe-organ/pipe-organ.gw:71

//line pipe-organ/pipe-organ.gw:645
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

//line pipe-organ/pipe-organ.gw:668
		{"Q", Q, []term{{0, "1"}, {1, "700"}, {2, "173010"}, {3, "18838948"},
			{4, "1054376915"}, {5, "38386611728"}, {6, "1039287557076"},
			{7, "22560539157160"}, {8, "410723052356833"}, {9, "6457608682396156"},
			{10, "89490036797524716"}, {811, "12"}, {812, "1"}}},

//line pipe-organ/pipe-organ.gw:661
	} {

//line pipe-organ/pipe-organ.gw:676
		var diff []string
		for _, t := range row.terms {
			if got := row.p.coef(t.e).String(); got != t.c {
				diff = append(diff, fmt.Sprintf("the coefficient of z^%d is %s in the book but %s here",
					t.e, t.c, got))
			}
		}
		last, prev := row.terms[len(row.terms)-1].e, row.terms[len(row.terms)-2].e
		for e := prev + 1; e < len(row.p); e++ {
			if e != last && row.p.coef(e).Sign() != 0 {
				diff = append(diff, fmt.Sprintf("the coefficient of z^%d is not 0", e))
			}
		}
		if diff == nil {
			diff = []string{"all the printed terms are right"}
		}
		fmt.Printf("%s(z): %s\n", row.name, strings.Join(diff, "; "))

//line pipe-organ/pipe-organ.gw:663
	}

//line pipe-organ/pipe-organ.gw:699
	book := []string{".5", ".2", ".06", ".01", ".003", ".0005", ".00009", ".00002",
		".000003"}
	okr := true
	for n := 2; n <= 10; n++ {
		x, _ := new(big.Rat).SetFrac(Q[n], new(big.Int).Binomial(812, int64(n))).Float64()
		got, _ := strconv.ParseFloat(fmt.Sprintf("%.1g", x), 64)
		want, _ := strconv.ParseFloat(book[n-2], 64)
		okr = okr && got == want
	}
	fmt.Printf("The ratios Q_n/C(812,n) %s with the book.\n", verdict(okr))

//line pipe-organ/pipe-organ.gw:713
	m := 0
	for S.coef(m+1).Cmp(G.coef(m+1)) > 0 {
		m++
	}
	rel := "="
	if S.coef(m+1).Cmp(G.coef(m+1)) < 0 {
		rel = "<"
	}
	fmt.Printf("S_n > G_n holds for 1 <= n <= %d; at n = %d, S_n %s G_n.\n",
		m, m+1, rel)

//line pipe-organ/pipe-organ.gw:72

//line pipe-organ/pipe-organ.gw:767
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
	fmt.Printf("G_k: the formula differs from dynamic programming for k = %v\n", badG)

//line pipe-organ/pipe-organ.gw:794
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
	fmt.Printf("S_k: the formula differs from dynamic programming for k = %v\n", badS)

//line pipe-organ/pipe-organ.gw:744
	for _, v := range []struct {
		name string
		h    func(a, b int) poly
	}{{"printed h", hPrinted}, {"fixed h", hFixed}} {
		var bad []string
		total := poly{}
		for k := 0; k < 32; k++ {

//line pipe-organ/pipe-organ.gw:859
			c0, c1, c2, c15, c16 := k&1, k>>1&1, k>>2&1, k>>3&1, k>>4&1
			e := c15 + c16
			F, kind := unit(), "0"
			switch {
			case k == 0:
			case k == 31:
				F, kind = v.h(1, 2), "31"
			case c0*c15 == 0 && c1*c16 == 0 && c0+c1+c2 == 0:
				F, kind = onePlus(e, 32).plus(-1, onePlus(e, 20)), "first"
			case c0*c15 == 0 && c1*c16 == 0:
				F, kind = onePlus(c0+c1+c2+e, 32).plus(-1, unit()), "first"
			case c0 == c15 && c1 == c16 && c2 == 0:

//line pipe-organ/pipe-organ.gw:882
				a := c0 + c1
				X := unit().addTerm(big.NewInt(3), 2*a).addTerm(big.NewInt(2), 3*a).
					addTerm(big.NewInt(1), 4*a)
				Y := unit().addTerm(big.NewInt(2), 2*a).addTerm(big.NewInt(1), 3*a)
				Z := onePlus(2*a, 1)
				F = X.pow(8).mul(Y.pow(4)).plus(-2, Y.pow(8).mul(Z.pow(4))).plus(1, Z.pow(8))

//line pipe-organ/pipe-organ.gw:872
				kind = "second"
			default:
				F, kind = v.h(c0+c1+c2+e-2, 1), "rest"
			}

//line pipe-organ/pipe-organ.gw:752
			total = total.plus(1, F)
			if !F.equal(pedal.perK[k]) {
				bad = append(bad, fmt.Sprintf("%d(%s)", k, kind))
			}
		}
		fmt.Printf("%s: P_k differs for k = [%s]; P_3 = %s, P_10 = %s\n", v.name,
			strings.Join(bad, " "), total.coef(3), total.coef(10))
	}

//line pipe-organ/pipe-organ.gw:73

//line pipe-organ/pipe-organ.gw:899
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
	fmt.Printf("(f) Q_1 = %d, and the pipes never sounding alone %s with the book.\n",
		alone.count(), verdict(alone.or(deep) == all && alone.count()+deep.count() == 812))

//line pipe-organ/pipe-organ.gw:922
	okE := true
	for i := 0; i < 16; i++ {
		for i2 := 0; i2 < 16; i2++ {
			book := !(i == 2 || i >= 14 || i2 <= 2 || i2 >= 14 ||
				i != i2 && (3 <= i && i <= 8 && 3 <= i2 && i2 <= 8 ||
					9 <= i && 9 <= i2))

//line pipe-organ/pipe-organ.gw:937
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

//line pipe-organ/pipe-organ.gw:929
			okE = okE && can == book
		}
	}
	fmt.Printf("(e) the verdicts on all 256 pairs %s with the book.\n", verdict(okE))

//line pipe-organ/pipe-organ.gw:74
}
