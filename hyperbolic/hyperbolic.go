//line hyperbolic/hyperbolic.gw:79
package main

import (
	"fmt"
	"math"
	"os"
)

//line hyperbolic/hyperbolic.gw:109
const (
	maxn   = 300      // 셈해 낼 삼각형의 수. $3\cdot|maxn|<1024$이어야 한다
	hprime = 1009     // 소수. $2\cdot|maxn|$ 이상이어야 한다
	eps    = 0.000001 // 견줄 때 눈감아 줄 오차
)

//line hyperbolic/hyperbolic.gw:347
const (
	a36 = 0
	a45 = 1
	a90 = 2

//line hyperbolic/hyperbolic.gw:351
)

//line hyperbolic/hyperbolic.gw:519
const mphead = `% hyperbolic.go 가 적은 파일이다. 손대지 말 것.
% hyperbolic.gw 가 이것을 input 한다.
`

//line hyperbolic/hyperbolic.gw:124
type point struct{ x, y float64 }

//line hyperbolic/hyperbolic.gw:125
type circle struct{ c, r float64 }

//line hyperbolic/hyperbolic.gw:337
type triangle struct {
	v [3]int // 꼭짓점이 |hpoint|의 몇 번인가
	e [3]int // 맞은편 변이 |hcircle|의 몇 번인가
	t [3]int // 그 변 너머 이웃이 |triang|의 몇 번인가
}

//line hyperbolic/hyperbolic.gw:319
var (
	hpoint        [3 * maxn]point  // 알고 있는 점들
	pptr          int              // 그 수
	pleft, pright [3 * maxn]int    // 이분 검색 나무의 이음줄
	hcircle       [3 * maxn]circle // 알고 있는 쌍곡 직선들
	cptr          int              // 그 수
	cleft, cright [3 * maxn]int

//line hyperbolic/hyperbolic.gw:326
)

//line hyperbolic/hyperbolic.gw:359
var (
	rest  = [3][2]int{{1, 2}, {0, 2}, {0, 1}}
	angle = [3]string{"36", "45", "90"}

//line hyperbolic/hyperbolic.gw:362
)

//line hyperbolic/hyperbolic.gw:390
var (
	triple  [hprime]uint32 // 본 적 있는 꼭짓점 세 쌍
	tripnum [hprime]int    // 그 일련번호
	tptr    int            // 본 삼각형의 수
	triang  [maxn + 3]triangle

//line hyperbolic/hyperbolic.gw:395
)

//line hyperbolic/hyperbolic.gw:426
var inner float64 // 고리의 안쪽 반지름 $1/r$

//line hyperbolic/hyperbolic.gw:135
func common(z, w point) circle {
	var t circle
	t.c = (z.x+w.x)/2 + ((z.y+w.y)/2)*((z.y-w.y)/(z.x-w.x))
	if math.Abs(t.c) < 0.00001 {
		t.c = 0
	}
	t.r = math.Sqrt((z.x-t.c)*(z.x-t.c) + z.y*z.y)
	return t
}

//line hyperbolic/hyperbolic.gw:153
func reflect(z point, l circle) point {
	alpha := l.r * l.r / ((z.x-l.c)*(z.x-l.c) + z.y*z.y)
	return point{l.c + alpha*(z.x-l.c), alpha * z.y}
}

//line hyperbolic/hyperbolic.gw:262
func savepoint(z point) int {
	q := &pleft[0]
	for p := *q; p != 0; p = *q {
		if math.Abs(hpoint[p].x-z.x) < eps {
			if math.Abs(hpoint[p].y-z.y) < eps {
				return p
			}
			if hpoint[p].y < z.y {
				q = &pleft[p]
			} else {
				q = &pright[p]
			}
		} else if hpoint[p].x < z.x {
			q = &pleft[p]
		} else {
			q = &pright[p]
		}
	}
	pptr++
	*q = pptr
	hpoint[pptr] = z
	fmt.Printf("z%d=(%.15g,%.15g)\n", pptr, z.x, z.y)
	return pptr
}

//line hyperbolic/hyperbolic.gw:290
func savecircle(l circle) int {
	q := &cleft[0]
	for p := *q; p != 0; p = *q {
		if math.Abs(hcircle[p].c-l.c) < eps {
			if math.Abs(hcircle[p].r-l.r) < eps {
				return p
			}
			if hcircle[p].r < l.r {
				q = &cleft[p]
			} else {
				q = &cright[p]
			}
		} else if hcircle[p].c < l.c {
			q = &cleft[p]
		} else {
			q = &cright[p]
		}
	}
	cptr++
	*q = cptr
	hcircle[cptr] = l
	fmt.Printf("l%d=(%.15g,%.15g)\n", cptr, l.c, l.r)
	return cptr
}

//line hyperbolic/hyperbolic.gw:368
func savetriangle(v0, v1, v2 int) int {
	w := uint32(((v0<<10)+v1)<<10 + v2)
	h := int(w % hprime)
	for triple[h] != 0 {
		if triple[h] == w {
			return tripnum[h]
		}
		if h == 0 {
			h = hprime
		}
		h--
	}
	triple[h], tripnum[h] = w, tptr
	triang[tptr].v = [3]int{v0, v1, v2}
	tptr++
	return tripnum[h]
}

//line hyperbolic/hyperbolic.gw:527
func arcout(f *os.File, l circle) {
	fmt.Fprintf(f, " arc(%.6g,%.6g)\n", l.c, l.r)
}

//line hyperbolic/hyperbolic.gw:550
func invert(l circle) circle {
	d := l.c*l.c - l.r*l.r
	return circle{inner * inner * l.c / d, math.Abs(inner * inner * l.r / d)}
}

//line hyperbolic/hyperbolic.gw:584
func shrink(f *os.File, l circle, skip bool) {
	q := inner * inner
	for ; l.r >= 0.007; l.c, l.r = l.c*q, l.r*q {
		if skip {
			skip = false
			continue
		}
		arcout(f, l)
	}
}

//line hyperbolic/hyperbolic.gw:92
func main() {

//line hyperbolic/hyperbolic.gw:403
	phi := (1 + math.Sqrt(5)) / 2
	a := savepoint(point{math.Sqrt(0.5 / phi), math.Sqrt(1 - 0.5/phi)})
	b := savepoint(point{0, 1 / math.Sqrt(phi+math.Sqrt(phi))})
	c := savepoint(point{0, 1})
	inner = hpoint[b].y

//line hyperbolic/hyperbolic.gw:419
	triang[0].e[a45] = savecircle(circle{0, 1})
	triang[0].e[a36] = triang[0].e[a45]
	triang[0].e[a90] = savecircle(circle{hpoint[b].y, math.Sqrt2 * hpoint[b].y})

//line hyperbolic/hyperbolic.gw:409
	savetriangle(a, b, c)
	fmt.Printf("삼각형 0 = (z%d,z%d,z%d), 변 (*,%d,%d)\n",
		a, b, c, triang[0].e[a45], triang[0].e[a90])

//line hyperbolic/hyperbolic.gw:94
	for k := 0; tptr < maxn; k++ {

//line hyperbolic/hyperbolic.gw:443
		for i := 0; i < 3; i++ {
			if hcircle[triang[k].e[i]].c == 0 {
				continue
			}

//line hyperbolic/hyperbolic.gw:456
			vv := triang[k].v
			vv[i] = savepoint(reflect(hpoint[vv[i]], hcircle[triang[k].e[i]]))
			t := tptr
			triang[k].t[i] = savetriangle(vv[0], vv[1], vv[2])
			if tptr > t {

//line hyperbolic/hyperbolic.gw:469
				triang[t].e[i] = triang[k].e[i]
				for _, j := range rest[i] {
					triang[t].e[j] = savecircle(common(
						hpoint[triang[t].v[rest[j][0]]],
						hpoint[triang[t].v[rest[j][1]]]))
				}

//line hyperbolic/hyperbolic.gw:478
				fmt.Printf("삼각형 %d = (z%d,z%d,z%d), 변 (%d,%d,%d)\n", t,
					triang[t].v[0], triang[t].v[1], triang[t].v[2],
					triang[t].e[0], triang[t].e[1], triang[t].e[2])

//line hyperbolic/hyperbolic.gw:462
			}

//line hyperbolic/hyperbolic.gw:448
		}

//line hyperbolic/hyperbolic.gw:485
		fmt.Printf("삼각형 %d의 이웃:", k)
		for i := 0; i < 3; i++ {
			if hcircle[triang[k].e[i]].c != 0 {
				fmt.Printf(" t%s=%d", angle[i], triang[k].t[i])
			}
		}
		fmt.Printf("\n")

//line hyperbolic/hyperbolic.gw:96
	}

//line hyperbolic/hyperbolic.gw:498
	if len(os.Args) > 1 {

//line hyperbolic/hyperbolic.gw:507
		f, err := os.Create(os.Args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer f.Close()
		fmt.Fprint(f, mphead)

//line hyperbolic/hyperbolic.gw:536
		fmt.Fprintln(f, "def fig_annulus =\nbeginfig(2);")
		for i := 2; i <= cptr; i++ {
			arcout(f, hcircle[i])
		}
		fmt.Fprintln(f, " quarter;\nendfig;\nenddef;")

//line hyperbolic/hyperbolic.gw:559
		fmt.Fprintln(f, "def fig_dual =\nbeginfig(3);")
		for i := 1; i <= cptr; i++ {
			arcout(f, invert(hcircle[i]))
		}
		fmt.Fprintln(f, " quarter;\nendfig;\nenddef;")

//line hyperbolic/hyperbolic.gw:573
		fmt.Fprintln(f, "def fig_tiling =\nbeginfig(4);")
		for i := 1; i <= cptr; i++ {
			shrink(f, hcircle[i], i == 1)
			shrink(f, invert(hcircle[i]), false)
		}
		fmt.Fprintln(f, " quarter;\nendfig;\nenddef;")

//line hyperbolic/hyperbolic.gw:500
	}

//line hyperbolic/hyperbolic.gw:98
}
