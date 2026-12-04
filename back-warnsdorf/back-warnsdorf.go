//line back-warnsdorf/back-warnsdorf.gw:50
package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/sjnam/go-sgb/gbgraph"
	"github.com/sjnam/go-sgb/gbsave"
)

//line back-warnsdorf/back-warnsdorf.gw:112
var (
	g     *gbgraph.Graph // 훑을 그래프
	n     int            // 그 꼭짓점의 수
	start int            // 길이 떠나는 꼭짓점
)

//line back-warnsdorf/back-warnsdorf.gw:129
var (
	deg     []int  // 덮이지 않은 이웃의 수, 그리고 덤
	covered []bool // 이미 덮였나?
)

//line back-warnsdorf/back-warnsdorf.gw:148
var (
	vstack []int // 후보 꼭짓점들
	sptr   int   // 스택의 꼭대기
	ht     []int // 수준마다 후보들이 시작하는 자리
	mv     []int // 수준마다 지금 고른 후보의 자리
	bestl  int   // 지금까지 찾은 가장 긴 길의 길이
)

//line back-warnsdorf/back-warnsdorf.gw:162
var (
	nodes, count, hcount   uint64    // 노드, 해, 해밀턴 길의 수
	lnodes, lcount, vcount []uint64  // 수준마다, 끝 꼭짓점마다
	pr, lpr, vpr           []float64 // 확률들
	totalpr                float64   // 모든 해의 확률을 더한 것
)

//line back-warnsdorf/back-warnsdorf.gw:308
var out = bufio.NewWriter(os.Stdout) // 길을 찍을 버퍼

//line back-warnsdorf/back-warnsdorf.gw:100
func findvert(str string) int {
	for v := 0; v < n; v++ {
		if g.Vertices[v].Name == str {
			return v
		}
	}
	fmt.Fprintf(os.Stderr, "Vertex %s isn't in the graph!\n", str)
	os.Exit(-3)
	return -1 // 여기에는 닿지 않지만 컴파일러가 바란다
}

//line back-warnsdorf/back-warnsdorf.gw:139
func idx(v *gbgraph.Vertex) int { return int(g.Index(v)) }

//line back-warnsdorf/back-warnsdorf.gw:367
func printVert(v int) {
	var l, r string
	if covered[v] {
		l, r = "(", ")"
	}
	fmt.Fprintf(os.Stderr, " %s %s%d%s\n", g.Vertices[v].Name, l, deg[v], r)
}

//line back-warnsdorf/back-warnsdorf.gw:378
func printState() {
	for k := 0; k < n; k++ {
		printVert(k)
	}
}

//line back-warnsdorf/back-warnsdorf.gw:388
func printArcs(v int) {
	fmt.Fprintf(os.Stderr, "%s ->", g.Vertices[v].Name)
	for a := g.Vertices[v].Arcs; a != nil; a = a.Next {
		u := idx(a.Tip)
		if covered[u] {
			fmt.Fprintf(os.Stderr, " (%s)", g.Vertices[u].Name)
		} else {
			fmt.Fprintf(os.Stderr, " %s(%d)", g.Vertices[u].Name, deg[u])
		}
	}
	fmt.Fprintf(os.Stderr, "\n")
}

//line back-warnsdorf/back-warnsdorf.gw:64
func main() {
	var d, k, l, x, u, v int
	var a *gbgraph.Arc
	var p float64

//line back-warnsdorf/back-warnsdorf.gw:80
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s foo.gb start [dest]*\n", os.Args[0])
		os.Exit(-1)
	}
	var err error
	if g, err = gbsave.RestoreGraph(os.Args[1]); err != nil {
		fmt.Fprintf(os.Stderr, "I couldn't reconstruct graph %s!\n", os.Args[1])
		os.Exit(-2)
	}
	n = int(g.N)

//line back-warnsdorf/back-warnsdorf.gw:180
	deg, covered = make([]int, n), make([]bool, n)
	vstack = make([]int, g.M+1)
	ht, mv = make([]int, n+1), make([]int, n+1)
	lnodes, lcount, vcount = make([]uint64, n+1), make([]uint64, n+1), make([]uint64, n)
	pr, lpr, vpr = make([]float64, n+1), make([]float64, n+1), make([]float64, n)

//line back-warnsdorf/back-warnsdorf.gw:91
	start = findvert(os.Args[2])

//line back-warnsdorf/back-warnsdorf.gw:69

//line back-warnsdorf/back-warnsdorf.gw:225
	for v = 0; v < n; v++ {
		for d, a = 0, g.Vertices[v].Arcs; a != nil; a = a.Next {
			d++
		}
		deg[v] = d
	}
	for k = 3; k < len(os.Args); k++ {
		deg[findvert(os.Args[k])] += n // 이 꼭짓점을 달갑지 않게 만든다
	}

//line back-warnsdorf/back-warnsdorf.gw:197
	l, v, ht[0] = 0, start, 0
	vstack[0], sptr, x = v, 1, 0
	p = 1.0
b2:
	nodes++
	lnodes[l]++ // 여기서 |v==vstack[x]|다
//line back-warnsdorf/back-warnsdorf.gw:202
	mv[l] = x
	l++
	ht[l] = sptr
	x = sptr
//line back-warnsdorf/back-warnsdorf.gw:203
	p /= float64(ht[l] - ht[l-1])
	pr[l] = p // 나무를 무작위로 걸어 내려온 이가 여기 닿을 확률

//line back-warnsdorf/back-warnsdorf.gw:247
	covered[v] = true
	for d, a = n+n, g.Vertices[v].Arcs; a != nil; a = a.Next {
		u = idx(a.Tip)
		if covered[u] {
			continue
		}
		k = deg[u] - 1
		deg[u] = k
//line back-warnsdorf/back-warnsdorf.gw:254
		if k > d {
			continue
		}
		if k < d {
			d, sptr = k, x
		}
		vstack[sptr] = u
		sptr++
//line back-warnsdorf/back-warnsdorf.gw:261
	}

//line back-warnsdorf/back-warnsdorf.gw:206
	if x == sptr {

//line back-warnsdorf/back-warnsdorf.gw:277
		count++
		lcount[l]++
		lpr[l] += p
		totalpr += p
//line back-warnsdorf/back-warnsdorf.gw:278
		nodes++
		lnodes[l]++ // 해 노드도 가지 노드와 함께 센다
//line back-warnsdorf/back-warnsdorf.gw:279
		if l >= bestl {
			bestl = l

//line back-warnsdorf/back-warnsdorf.gw:295
			for k = 0; k < l; k++ {
				fmt.Fprintf(out, "%s ", g.Vertices[vstack[mv[k]]].Name)
			}
			fmt.Fprintf(out, "(%d,%.6g) #%d, %.6g\n", l, p, count, totalpr)

//line back-warnsdorf/back-warnsdorf.gw:282
			if l == n {
				hcount++
				vcount[v]++
				vpr[v] += p
//line back-warnsdorf/back-warnsdorf.gw:284
			}
		}
		goto b5

//line back-warnsdorf/back-warnsdorf.gw:208
	}
b3:
	v = vstack[x]
	goto b2
b4:
	if x++; x < sptr {
		goto b3
	}
b5:
	if l--; l > 0 {

//line back-warnsdorf/back-warnsdorf.gw:315
		x, p = mv[l], pr[l]
		v, sptr = vstack[x], ht[l+1]
		covered[v] = false
		for a = g.Vertices[v].Arcs; a != nil; a = a.Next {
			if u = idx(a.Tip); !covered[u] {
				deg[u]++
			}
		}
		goto b4

//line back-warnsdorf/back-warnsdorf.gw:219
	}

//line back-warnsdorf/back-warnsdorf.gw:70

//line back-warnsdorf/back-warnsdorf.gw:331
	out.Flush()
	fmt.Fprintf(os.Stderr, "Altogether %d nodes, %d paths, %d hpaths.\n",
		nodes, count, hcount)
	for l = 0; l <= bestl; l++ {

//line back-warnsdorf/back-warnsdorf.gw:348
		s := "s"
		if lnodes[l] == 1 {
			s = ""
		}
		fmt.Fprintf(os.Stderr, " Level %d: %12d node%s", l, lnodes[l], s)
		if lcount[l] != 0 {
			fmt.Fprintf(os.Stderr, ", %d paths (%.6g)", lcount[l], lpr[l]/totalpr)
		}
		fmt.Fprintf(os.Stderr, "\n")

//line back-warnsdorf/back-warnsdorf.gw:336
	}
	for k = 0; k < n; k++ {
		if vcount[k] != 0 {
			fmt.Fprintf(os.Stderr, " hamiltonian to %s: %12d, %.6g\n",
				g.Vertices[k].Name, vcount[k], vpr[k]/totalpr)
		}
	}

//line back-warnsdorf/back-warnsdorf.gw:71
}
