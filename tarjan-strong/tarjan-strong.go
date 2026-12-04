//line tarjan-strong/tarjan-strong.gw:53
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/sjnam/go-sgb/gbgraph"
	"github.com/sjnam/go-sgb/gbsave"
)

// \.{SGB}의 자료형을 짧은 이름으로 그대로 쓴다.
//
//line tarjan-strong/tarjan-strong.gw:64
//line tarjan-strong/tarjan-strong.gw:65
type (
	Graph  = gbgraph.Graph
	Vertex = gbgraph.Vertex
	Arc    = gbgraph.Arc

//line tarjan-strong/tarjan-strong.gw:69
)

// 꼭짓점 하나에 딸린 알고리즘~T의 밭들.
//
//line tarjan-strong/tarjan-strong.gw:209
//line tarjan-strong/tarjan-strong.gw:210
type Node struct {
	par  int  // \.{PARENT}: 나무에서의 부모
	low  int  // \.{LOW}, 또는 성분이 정해진 뒤에는 \.{REP}
	link int  // \.{LINK}: 여러 몫을 겸한다
	arc  *Arc // \.{ARC}: 이 꼭짓점으로 돌아왔을 때 이어서 볼 호
	from int  // 성분 사이 연결을 찍을 때만 쓴다
}

//line tarjan-strong/tarjan-strong.gw:270
const null = -1 // 없음(\CEE/의 \.{NULL})

var (
	mems, xmems uint64 // 기본 절차의 메모리 참조와, 덤으로 얹은 것들의 메모리 참조
	comps       int    // 지금까지 찾아낸 강한 성분의 수
	n           int    // 꼭짓점의 수
	sent        int    // 파수꾼 \.{SENT}의 번호. 곧 |n|이다
	rep0        int    // 우두머리를 |low|에 담을 때 얹는 밑값
	g           *Graph // 살펴보는 그래프
	vert        []Node // 꼭짓점마다의 밭들. 길이는 $|n|+1$
)

//line tarjan-strong/tarjan-strong.gw:296
func name(v int) string { return g.Vertices[v].Name }

func idx(v *Vertex) int { return int(g.Index(v)) }

// 꼭짓점 하나를 사람이 읽을 이름으로.
//
//line tarjan-strong/tarjan-strong.gw:718
//line tarjan-strong/tarjan-strong.gw:719
func symlink(u int) string {
	switch {
	case u == n:
		return "END"
	case u >= 0 && u < n:
		return g.Vertices[u].Name
	default:
		return "??"
	}
}

//line tarjan-strong/tarjan-strong.gw:735
func printVert(v int) {
	switch {
	case v == null:
		fmt.Fprintf(os.Stderr, "NULL")
	case v == n:
		fmt.Fprintf(os.Stderr, "SENT")
	case v < 0 || v > n:
		fmt.Fprintf(os.Stderr, " (out of range)")
	default:

//line tarjan-strong/tarjan-strong.gw:750
		fmt.Fprintf(os.Stderr, "%s:", name(v))
		u := vert[v].par
		if u == null {
			fmt.Fprintf(os.Stderr, " (unseen)")
			break
		}
		fmt.Fprintf(os.Stderr, " parent=%s", symlink(u))
		if k := vert[v].low; k <= n {
			fmt.Fprintf(os.Stderr, " low=%d", k)
		} else {
			fmt.Fprintf(os.Stderr, " rep=%s", name(k-rep0))
		}
		if vert[v].link != null {
			fmt.Fprintf(os.Stderr, " link=%s", symlink(vert[v].link))
		}
		if vert[v].arc != nil {
			fmt.Fprintf(os.Stderr, " arc=%s", symlink(idx(vert[v].arc.Tip)))
		}
		if vert[v].from != null {
			fmt.Fprintf(os.Stderr, " from=%s", symlink(vert[v].from))
		}

//line tarjan-strong/tarjan-strong.gw:745
	}
	fmt.Fprintf(os.Stderr, "\n")
}

//line tarjan-strong/tarjan-strong.gw:775
func printStack(top int) {
	v := top
	for ; v >= 0 && v < n; v = vert[v].link {
		fmt.Fprintf(os.Stderr, " %s", name(v))
	}
	if v != null && v != n {
		fmt.Fprintf(os.Stderr, " (bad link!)\n")
	} else {
		fmt.Fprintf(os.Stderr, "\n")
	}
}

//line tarjan-strong/tarjan-strong.gw:75
func main() {

//line tarjan-strong/tarjan-strong.gw:305
	var p, lowv int
	var v, u, w, t, root, sink, settled int
	var a *Arc

//line tarjan-strong/tarjan-strong.gw:77

//line tarjan-strong/tarjan-strong.gw:310
	if len(os.Args)&1 == 1 {
		fmt.Fprintf(os.Stderr, "Usage: %s foo.gb [-U --V]*\n", os.Args[0])
		os.Exit(1)
	}
	gg, err := gbsave.RestoreGraph(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "I couldn't reconstruct graph %s!\n", os.Args[1])
		os.Exit(2)
	}
	g = gg
	n = int(g.N)
	sent, rep0 = n, n+1
	vert = make([]Node, n+1)

//line tarjan-strong/tarjan-strong.gw:342
	for p = 2; p < len(os.Args); p += 2 {
		if os.Args[p][0] != '-' || !strings.HasPrefix(os.Args[p+1], "--") {
			fmt.Fprintf(os.Stderr, "improper command-line arguments %s %s!\n",
				os.Args[p], os.Args[p+1])
			os.Exit(3)
		}
		from, to := os.Args[p][1:], os.Args[p+1][2:]
		gone := false

//line tarjan-strong/tarjan-strong.gw:358
		for x := 0; x < n; x++ {
			if g.Vertices[x].Name != from {
				continue
			}
			var b, c *Arc
			for c = g.Vertices[x].Arcs; c != nil; b, c = c, c.Next {
				if c.Tip.Name == to {
					break
				}
			}
			if c != nil {
				if b != nil {
					b.Next = c.Next
				} else {
					g.Vertices[x].Arcs = c.Next
				}
				gone = true
			}
			break
		}

//line tarjan-strong/tarjan-strong.gw:351
		if !gone {
			fmt.Fprintf(os.Stderr, "I don't see the arc %s->%s!\n", from, to)
			os.Exit(4)
		}
	}

//line tarjan-strong/tarjan-strong.gw:331
	fmt.Printf("Strong components of %s", g.ID)
	for p = 2; p < len(os.Args); p += 2 {
		fmt.Printf(" %s %s", os.Args[p], os.Args[p+1])
	}
	fmt.Printf(":\n")

//line tarjan-strong/tarjan-strong.gw:78

//line tarjan-strong/tarjan-strong.gw:390
	vert[sent].low = 0

//line tarjan-strong/tarjan-strong.gw:413
	for w = 0; w < sent; w++ {
		mems++
		vert[w].par = null
	}
	p = 0 // 이 자리에서 |w|는 |sent|다
	sink, settled = sent, null

//line tarjan-strong/tarjan-strong.gw:392
t2:

//line tarjan-strong/tarjan-strong.gw:425
	if w == 0 {
		goto done
	}
	w--
	mems++
	if vert[w].par != null {
		goto t2
	}
	v, root = w, w
	vert[v].par = sent

//line tarjan-strong/tarjan-strong.gw:394
t3:

//line tarjan-strong/tarjan-strong.gw:440
	mems++
	a = g.Vertices[v].Arcs
	p++
	mems += 2
	lowv, vert[v].low, vert[v].link = p, p, sent

//line tarjan-strong/tarjan-strong.gw:396
t4:

//line tarjan-strong/tarjan-strong.gw:451
	if a == nil {
		goto t7
	}
	mems++
	u, a = idx(a.Tip), a.Next
	mems++
	if vert[u].par == null {

//line tarjan-strong/tarjan-strong.gw:473
		mems += 2
		vert[u].par, vert[v].arc = v, a
		v = u
		goto t3

//line tarjan-strong/tarjan-strong.gw:459
	}

//line tarjan-strong/tarjan-strong.gw:496
	if u == root && p == n {
		if v != root {
			fmt.Printf(" inner %s->%s\n", name(v), name(root))
		}
		for v != root {
			mems += 2
			vert[v].link, sink, v = sink, v, vert[v].par
		}
		mems++
		u, lowv = sent, 1
		goto t8
	}

//line tarjan-strong/tarjan-strong.gw:461
	mems++
	if vert[u].low < lowv {
		mems += 2
		lowv = vert[u].low
		vert[v].low, vert[v].link = lowv, u
	}
	goto t4

//line tarjan-strong/tarjan-strong.gw:398
t7:

//line tarjan-strong/tarjan-strong.gw:533
	mems++
	u = vert[v].par
	mems++
	if vert[v].link == sent {
		goto t8
	}
	if vert[v].link != null {
		fmt.Printf(" inner %s->%s\n", name(v), name(vert[v].link))
	}

//line tarjan-strong/tarjan-strong.gw:558
	mems++
	if lowv < vert[u].low {
		mems += 2
		vert[u].low, vert[u].link = lowv, null
	}

//line tarjan-strong/tarjan-strong.gw:543
	mems++
	vert[v].link, sink = sink, v
	lowv = vert[u].low
	goto t9

//line tarjan-strong/tarjan-strong.gw:400
t8:

//line tarjan-strong/tarjan-strong.gw:603
	comps++
	fmt.Printf("strong component %s:\n", name(v))
	if vert[sink].low < lowv {

//line tarjan-strong/tarjan-strong.gw:621
		mems += 2
		vert[v].low = rep0 + v
		xmems++
		vert[v].link, settled = settled, v

//line tarjan-strong/tarjan-strong.gw:607
	} else {

//line tarjan-strong/tarjan-strong.gw:633
		xmems++
		vert[v].link, settled = settled, sink
		for {
			mems++
			if vert[sink].low < lowv {
				break
			}
			xmems++
			fmt.Printf(" tree %s->%s\n", name(vert[sink].par), name(sink))
			mems++
			vert[sink].low = rep0 + v
			t = sink
			mems++
			sink = vert[sink].link
		}
		mems++
		vert[v].low = rep0 + v
		xmems++
		vert[t].link = v

//line tarjan-strong/tarjan-strong.gw:609
	}
	mems++
	lowv = vert[u].low

//line tarjan-strong/tarjan-strong.gw:402
t9:

//line tarjan-strong/tarjan-strong.gw:657
	if u == sent {
		goto t2
	}
	mems++
	v = u
	a = vert[v].arc
	goto t4

//line tarjan-strong/tarjan-strong.gw:404
done:

//line tarjan-strong/tarjan-strong.gw:675
	for x := 0; x < sent; x++ {
		vert[x].from = null
	}
	for v = settled; v != null; {
		xmems += 2
		u = vert[v].low - rep0
		vert[u].from = u

//line tarjan-strong/tarjan-strong.gw:688
		xmems++
		a = g.Vertices[v].Arcs
		for a != nil {
			xmems += 2
			w = vert[idx(a.Tip)].low - rep0
			xmems++
			if vert[w].from != u {
				xmems++
				vert[w].from = u
				fmt.Printf(" link %s to %s: %s->%s\n",
					name(u), name(w), name(v), a.Tip.Name)
			}
			xmems++
			a = a.Next
		}

//line tarjan-strong/tarjan-strong.gw:683
		xmems++
		v = vert[v].link
	}

//line tarjan-strong/tarjan-strong.gw:79

//line tarjan-strong/tarjan-strong.gw:705
	s := "s"
	if comps == 1 {
		s = ""
	}
	fmt.Fprintf(os.Stderr, "Altogether %d strong component%s; %d+%d mems.\n",
		comps, s, mems, xmems)

//line tarjan-strong/tarjan-strong.gw:80
}
