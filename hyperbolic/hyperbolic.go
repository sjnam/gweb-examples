//line hyperbolic/hyperbolic.gw:84
package main

import (
	"fmt"
	"math"
	"os"
)

//line hyperbolic/hyperbolic.gw:116
const (
	maxn   = 300      // number of triangles to compute; need $3\cdot|maxn|<1024$
	hprime = 1009     // a prime, at least $2\cdot|maxn|$
	eps    = 0.000001 // fuzziness for comparisons
)

//line hyperbolic/hyperbolic.gw:374
const (
	a36 = 0
	a45 = 1
	a90 = 2

//line hyperbolic/hyperbolic.gw:378
)

//line hyperbolic/hyperbolic.gw:561
const mphead = `% Written by hyperbolic.go. Do not edit.
% hyperbolic.gw inputs this file.
`

//line hyperbolic/hyperbolic.gw:133
type point struct{ x, y float64 }

//line hyperbolic/hyperbolic.gw:134
type circle struct{ c, r float64 }

//line hyperbolic/hyperbolic.gw:363
type triangle struct {
	v [3]int // which entries of |hpoint| are the vertices
	e [3]int // which entries of |hcircle| are the opposite edges
	t [3]int // which entries of |triang| are the neighbors across those edges
}

//line hyperbolic/hyperbolic.gw:343
var (
	hpoint        [3 * maxn]point  // the points we know
	pptr          int              // how many of them
	pleft, pright [3 * maxn]int    // links of the binary search tree
	hcircle       [3 * maxn]circle // the hyperbolic lines we know
	cptr          int              // how many of them
	cleft, cright [3 * maxn]int

//line hyperbolic/hyperbolic.gw:350
)

//line hyperbolic/hyperbolic.gw:387
var (
	rest  = [3][2]int{{1, 2}, {0, 2}, {0, 1}}
	angle = [3]string{"36", "45", "90"}

//line hyperbolic/hyperbolic.gw:390
)

//line hyperbolic/hyperbolic.gw:419
var (
	triple  [hprime]uint32 // vertex triples seen so far
	tripnum [hprime]int    // their serial numbers
	tptr    int            // number of triangles seen
	triang  [maxn + 3]triangle

//line hyperbolic/hyperbolic.gw:424
)

//line hyperbolic/hyperbolic.gw:458
var inner float64 // inner radius $1/r$ of the annulus

//line hyperbolic/hyperbolic.gw:146
func common(z, w point) circle {
	var t circle
	t.c = (z.x+w.x)/2 + ((z.y+w.y)/2)*((z.y-w.y)/(z.x-w.x))
	if math.Abs(t.c) < 0.00001 {
		t.c = 0
	}
	t.r = math.Sqrt((z.x-t.c)*(z.x-t.c) + z.y*z.y)
	return t
}

//line hyperbolic/hyperbolic.gw:165
func reflect(z point, l circle) point {
	alpha := l.r * l.r / ((z.x-l.c)*(z.x-l.c) + z.y*z.y)
	return point{l.c + alpha*(z.x-l.c), alpha * z.y}
}

//line hyperbolic/hyperbolic.gw:285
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

//line hyperbolic/hyperbolic.gw:314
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

//line hyperbolic/hyperbolic.gw:397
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

//line hyperbolic/hyperbolic.gw:570
func arcout(f *os.File, l circle) {
	fmt.Fprintf(f, " arc(%.6g,%.6g)\n", l.c, l.r)
}

//line hyperbolic/hyperbolic.gw:595
func invert(l circle) circle {
	d := l.c*l.c - l.r*l.r
	return circle{inner * inner * l.c / d, math.Abs(inner * inner * l.r / d)}
}

//line hyperbolic/hyperbolic.gw:630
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

//line hyperbolic/hyperbolic.gw:97
func main() {

//line hyperbolic/hyperbolic.gw:434
	phi := (1 + math.Sqrt(5)) / 2
	a := savepoint(point{math.Sqrt(0.5 / phi), math.Sqrt(1 - 0.5/phi)})
	b := savepoint(point{0, 1 / math.Sqrt(phi+math.Sqrt(phi))})
	c := savepoint(point{0, 1})
	inner = hpoint[b].y

//line hyperbolic/hyperbolic.gw:451
	triang[0].e[a45] = savecircle(circle{0, 1})
	triang[0].e[a36] = triang[0].e[a45]
	triang[0].e[a90] = savecircle(circle{hpoint[b].y, math.Sqrt2 * hpoint[b].y})

//line hyperbolic/hyperbolic.gw:440
	savetriangle(a, b, c)
	fmt.Printf("triangle 0 = (z%d,z%d,z%d), edges (*,%d,%d)\n",
		a, b, c, triang[0].e[a45], triang[0].e[a90])

//line hyperbolic/hyperbolic.gw:99
	for k := 0; tptr < maxn; k++ {

//line hyperbolic/hyperbolic.gw:479
		for i := 0; i < 3; i++ {
			if hcircle[triang[k].e[i]].c == 0 {
				continue
			}

//line hyperbolic/hyperbolic.gw:493
			vv := triang[k].v
			vv[i] = savepoint(reflect(hpoint[vv[i]], hcircle[triang[k].e[i]]))
			t := tptr
			triang[k].t[i] = savetriangle(vv[0], vv[1], vv[2])
			if tptr > t {

//line hyperbolic/hyperbolic.gw:507
				triang[t].e[i] = triang[k].e[i]
				for _, j := range rest[i] {
					triang[t].e[j] = savecircle(common(
						hpoint[triang[t].v[rest[j][0]]],
						hpoint[triang[t].v[rest[j][1]]]))
				}

//line hyperbolic/hyperbolic.gw:516
				fmt.Printf("triangle %d = (z%d,z%d,z%d), edges (%d,%d,%d)\n", t,
					triang[t].v[0], triang[t].v[1], triang[t].v[2],
					triang[t].e[0], triang[t].e[1], triang[t].e[2])

//line hyperbolic/hyperbolic.gw:499
			}

//line hyperbolic/hyperbolic.gw:484
		}

//line hyperbolic/hyperbolic.gw:524
		fmt.Printf("Triangle %d neighbors:", k)
		for i := 0; i < 3; i++ {
			if hcircle[triang[k].e[i]].c != 0 {
				fmt.Printf(" t%s=%d", angle[i], triang[k].t[i])
			}
		}
		fmt.Printf("\n")

//line hyperbolic/hyperbolic.gw:101
	}

//line hyperbolic/hyperbolic.gw:538
	if len(os.Args) > 1 {

//line hyperbolic/hyperbolic.gw:549
		f, err := os.Create(os.Args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer f.Close()
		fmt.Fprint(f, mphead)

//line hyperbolic/hyperbolic.gw:580
		fmt.Fprintln(f, "def fig_annulus =\nbeginfig(2);")
		for i := 2; i <= cptr; i++ {
			arcout(f, hcircle[i])
		}
		fmt.Fprintln(f, " quarter;\nendfig;\nenddef;")

//line hyperbolic/hyperbolic.gw:604
		fmt.Fprintln(f, "def fig_dual =\nbeginfig(3);")
		for i := 1; i <= cptr; i++ {
			arcout(f, invert(hcircle[i]))
		}
		fmt.Fprintln(f, " quarter;\nendfig;\nenddef;")

//line hyperbolic/hyperbolic.gw:619
		fmt.Fprintln(f, "def fig_tiling =\nbeginfig(4);")
		for i := 1; i <= cptr; i++ {
			shrink(f, hcircle[i], i == 1)
			shrink(f, invert(hcircle[i]), false)
		}
		fmt.Fprintln(f, " quarter;\nendfig;\nenddef;")

//line hyperbolic/hyperbolic.gw:540
	}

//line hyperbolic/hyperbolic.gw:103
}
