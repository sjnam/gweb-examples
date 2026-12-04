//line squint/squint.gw:78
package squint

import (
	"context"
	"math/big"
	"slices"
)

//line squint/squint.gw:97
type PS struct {
	ctx context.Context
	req chan struct{}
	dat chan *big.Rat
}

//line squint/squint.gw:117
func mkPS(ctx context.Context) PS {
	return PS{ctx: ctx, req: make(chan struct{}), dat: make(chan *big.Rat)}
}

//line squint/squint.gw:135
func (F PS) get() (v *big.Rat, ok bool) {
	select {
	case F.req <- struct{}{}:
	case <-F.ctx.Done():
		return nil, false
	}
	select {
	case v = <-F.dat:
		return v, true
	case <-F.ctx.Done():
		return nil, false
	}
}

//line squint/squint.gw:156
func (F PS) awaitReq() bool {
	select {
	case <-F.req:
		return true
	case <-F.ctx.Done():
		return false
	}
}

func (F PS) send(v *big.Rat) bool {
	select {
	case F.dat <- v:
		return true
	case <-F.ctx.Done():
		return false
	}
}

func (F PS) put(v *big.Rat) bool {
	return F.awaitReq() && F.send(v)
}

//line squint/squint.gw:210
func rat(a, b int64) *big.Rat { return big.NewRat(a, b) }

//line squint/squint.gw:211
func radd(x, y *big.Rat) *big.Rat { return new(big.Rat).Add(x, y) }

//line squint/squint.gw:212
func rmul(x, y *big.Rat) *big.Rat { return new(big.Rat).Mul(x, y) }

//line squint/squint.gw:213
func rneg(x *big.Rat) *big.Rat { return new(big.Rat).Neg(x) }

//line squint/squint.gw:214
func rinv(x *big.Rat) *big.Rat { return new(big.Rat).Inv(x) }

//line squint/squint.gw:265
func copyPS(I, S PS) {
	for {
		if !S.awaitReq() {
			return
		}
		v, ok := I.get()
		if !ok {
			return
		}
		if !S.send(v) {
			return
		}
	}
}

//line squint/squint.gw:833
func tail(F PS) PS {
	T := mkPS(F.ctx)
	go func() {
		if !T.awaitReq() {
			return
		}
		if _, ok := F.get(); !ok { // 상수항을 버린다
			return
		}
		v, ok := F.get()
		if !ok {
			return
		}
		if !T.send(v) {
			return
		}
		copyPS(F, T)
	}()
	return T
}

//line squint/squint.gw:187
func (F PS) Get() *big.Rat {
	v, _ := F.get()
	return v
}

func (F PS) Take(n int) []*big.Rat {
	cs := make([]*big.Rat, 0, n)
	for range n {
		v, ok := F.get()
		if !ok {
			break
		}
		cs = append(cs, v)
	}
	return cs
}

//line squint/squint.gw:230
func Series(ctx context.Context, cs ...*big.Rat) PS {
	S := mkPS(ctx)
	go func() {
		for _, c := range cs {
			if !S.put(c) {
				return
			}
		}
		for S.put(rat(0, 1)) {
		}
	}()
	return S
}

//line squint/squint.gw:249
func Ones(ctx context.Context) PS {
	S := mkPS(ctx)
	go func() {
		for S.put(rat(1, 1)) {
		}
	}()
	return S
}

func X(ctx context.Context) PS { return Series(ctx, rat(0, 1), rat(1, 1)) }

//line squint/squint.gw:290
func Add(F, G PS) PS {
	S := mkPS(F.ctx)
	go func() {
		for {
			if !S.awaitReq() {
				return
			}
			f, ok := F.get()
			if !ok {
				return
			}
			g, ok := G.get()
			if !ok {
				return
			}
			if !S.send(radd(f, g)) {
				return
			}
		}
	}()
	return S
}

//line squint/squint.gw:317
func Cmul(c *big.Rat, F PS) PS {
	S := mkPS(F.ctx)
	go func() {
		for {
			if !S.awaitReq() {
				return
			}
			f, ok := F.get()
			if !ok {
				return
			}
			if !S.send(rmul(c, f)) {
				return
			}
		}
	}()
	return S
}

func Sub(F, G PS) PS { return Add(F, Cmul(rat(-1, 1), G)) }

//line squint/squint.gw:343
func Xmul(F PS) PS {
	S := mkPS(F.ctx)
	go func() {
		if !S.put(rat(0, 1)) {
			return
		}
		copyPS(F, S)
	}()
	return S
}

//line squint/squint.gw:359
func Deriv(F PS) PS {
	D := mkPS(F.ctx)
	go func() {
		if !D.awaitReq() {
			return
		}
		if _, ok := F.get(); !ok { // 상수항을 버린다
			return
		}
		for n := int64(1); ; n++ {
			f, ok := F.get()
			if !ok {
				return
			}
			if !D.send(rmul(rat(n, 1), f)) {
				return
			}
			if !D.awaitReq() {
				return
			}
		}
	}()
	return D
}

//line squint/squint.gw:397
func Integ(c *big.Rat, F PS) PS {
	I := mkPS(F.ctx)
	go func() {
		if !I.put(c) {
			return
		}
		for n := int64(1); ; n++ {
			if !I.awaitReq() {
				return
			}
			f, ok := F.get()
			if !ok {
				return
			}
			if !I.send(rmul(rat(1, n), f)) {
				return
			}
		}
	}()
	return I
}

//line squint/squint.gw:428
func Split(F PS, n int) []PS {
	ctx := F.ctx
	outs := make([]PS, n)
	demand := make(chan int)

//line squint/squint.gw:444
	for i := range outs {
		outs[i] = mkPS(ctx)
		go func() {
			for {
				select {
				case <-outs[i].req:
				case <-ctx.Done():
					return
				}
				select {
				case demand <- i:
				case <-ctx.Done():
					return
				}
			}
		}()
	}

//line squint/squint.gw:433

//line squint/squint.gw:474
	go func() {
		var buf []*big.Rat // 첨자 base부터의 $F$ 계수
		base := 0
		pos := make([]int, n) // 가지마다 다음에 읽을 첨자
		var waiting []int     // $F$의 다음 항을 기다리는 가지
		pulling := false
		pulled := make(chan *big.Rat)
		serve := func(i int) bool {
			if !outs[i].send(buf[pos[i]-base]) {
				return false
			}
			pos[i]++
			if m := slices.Min(pos); m > base { // 모든 가지가 지나간 앞부분을 버린다
				buf = buf[m-base:]
				base = m
			}
			return true
		}

//line squint/squint.gw:506
		for {
			select {
			case i := <-demand:
				if pos[i]-base < len(buf) {
					if !serve(i) {
						return
					}
					continue
				}
				waiting = append(waiting, i)
				if !pulling {
					pulling = true
					go func() {
						v, ok := F.get()
						if !ok {
							return
						}
						select {
						case pulled <- v:
						case <-ctx.Done():
						}
					}()
				}
			case v := <-pulled:
				pulling = false
				buf = append(buf, v)
				w := waiting
				waiting = nil
				for _, i := range w {
					if !serve(i) {
						return
					}
				}
			case <-ctx.Done():
				return
			}
		}

//line squint/squint.gw:493
	}()

//line squint/squint.gw:434
	return outs
}

//line squint/squint.gw:591
func Mul(F, G PS) PS {
	P := mkPS(F.ctx)
	go func() {
		if !P.awaitReq() {
			return
		}
		f, ok := F.get() // 이제 $F$와 $G$에는 꼬리만 남는다
		if !ok {
			return
		}
		g, ok := G.get()
		if !ok {
			return
		}
		if !P.send(rmul(f, g)) { // $F_0\cdot G_0$ 항
			return
		}
		FF := Split(F, 2)
		GG := Split(G, 2)
		fG := Cmul(f, GG[0])
		gF := Cmul(g, FF[0])
		xFG := Xmul(Mul(FF[1], GG[1])) // 재귀

//line squint/squint.gw:622
		for {
			if !P.awaitReq() {
				return
			}
			a, ok := fG.get()
			if !ok {
				return
			}
			b, ok := gF.get()
			if !ok {
				return
			}
			c, ok := xFG.get()
			if !ok {
				return
			}
			if !P.send(radd(radd(a, b), c)) {
				return
			}
		}

//line squint/squint.gw:614
	}()
	return P
}

//line squint/squint.gw:652
func Subst(F, G PS) PS {
	S := mkPS(F.ctx)
	go func() {
		GG := Split(G, 2)
		if !S.awaitReq() {
			return
		}
		f, ok := F.get()
		if !ok {
			return
		}
		if !S.send(f) {
			return
		}
		if _, ok := GG[0].get(); !ok { // $G_0$을 버린다(0이어야 한다)
			return
		}
		copyPS(Mul(GG[0], Subst(F, GG[1])), S)
	}()
	return S
}

//line squint/squint.gw:680
func Msubst(F PS, c *big.Rat, n int) PS {
	S := mkPS(F.ctx)
	go func() {
		ci := rat(1, 1)
		for {
			if !S.awaitReq() {
				return
			}
			f, ok := F.get()
			if !ok {
				return
			}
			if !S.send(rmul(ci, f)) {
				return
			}
			ci = rmul(ci, c)
			for range n - 1 {
				if !S.put(rat(0, 1)) {
					return
				}
			}
		}
	}()
	return S
}

//line squint/squint.gw:719
func Fix(ctx context.Context, f func(PS) PS) PS {
	X := mkPS(ctx)
	XX := Split(X, 2)
	go copyPS(f(XX[0]), X)
	return XX[1]
}

//line squint/squint.gw:733
func Exp(F PS) PS {
	D := Deriv(F)
	return Fix(F.ctx, func(X PS) PS {
		return Integ(rat(1, 1), Mul(X, D))
	})
}

//line squint/squint.gw:749
func Recip(F PS) PS {
	R := mkPS(F.ctx)
	RR := Split(R, 2)
	go func() {
		if !R.awaitReq() {
			return
		}
		f, ok := F.get() // 이제 $F$에는 $\bar F$가 남는다
		if !ok {
			return
		}
		r0 := rinv(f)
		if !R.send(r0) {
			return
		}
		copyPS(Cmul(rneg(r0), Mul(F, RR[0])), R)
	}()
	return RR[1]
}

//line squint/squint.gw:784
func Rev(F PS) PS {
	R := mkPS(F.ctx)
	RR := Split(R, 4)
	go func() {
		if !R.put(rat(0, 1)) { // $R_0 = 0$
			return
		}
		if !R.awaitReq() {
			return
		}
		if _, ok := F.get(); !ok { // $F_0$을 버린다(0이어야 한다)
			return
		}
		v, ok := F.get() // 이제 $F$에는 $\bar{\bar F}$가 남는다
		if !ok {
			return
		}
		f1 := rinv(v)
		if !R.send(f1) { // $R_1 = 1/F_1$
			return
		}
		W := Mul(Mul(tail(RR[0]), tail(RR[1])), Subst(F, RR[2])) // ${\bar R}^2 \cdot \bar{\bar F}(R)$
		c := rneg(f1)

//line squint/squint.gw:816
		for {
			if !R.awaitReq() {
				return
			}
			w, ok := W.get()
			if !ok {
				return
			}
			if !R.send(rmul(c, w)) {
				return
			}
		}

//line squint/squint.gw:808
	}()
	return RR[3]
}
