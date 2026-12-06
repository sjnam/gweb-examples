//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:48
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
//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:59
//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:60
type (
	Graph  = gbgraph.Graph
	Vertex = gbgraph.Vertex
	Arc    = gbgraph.Arc

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:64
)

// 꼭짓점 하나에 딸린 알고리즘~T와~W의 밭들.
//
//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:274
//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:275
type Node struct {
	par   int  // \.{PARENT}: 나무에서의 부모
	low   int  // \.{LOW}, 또는 성분이 정해진 뒤에는 \.{REP}
	link  int  // \.{LINK}: 여러 몫을 겸한다
	arc   *Arc // \.{ARC}: 되돌아왔을 때 이어서 볼 호
	srank int  // \.{SRANK}: 강한 성분이 나온 차례를 거꾸로 센 것
	hit   bool // \.{HIT}
	whit  bool // \.{WHIT}
	wlink int  // \.{WLINK}
	src   int  // \.{SRC}
}

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:294
const null = -1 // 없음(\CEE/의 \.{NULL})

var (
	debugging     bool   // 켜면 성분마다 밭을 죄다 찍는다
	mems, xmems   uint64 // 알고리즘~T와, 알고리즘~W의 메모리 참조
	comps, wcomps int    // 강한 성분과 약한 성분의 수
	n             int    // 꼭짓점의 수
	wpsr          int    // 지금 |wp|의 |srank|
	c1p           bool   // 경우~$1'$인가?
	sent, rep0    int    // 파수꾼의 번호와, 우두머리를 담을 때 얹는 밑값
	g             *Graph // 살펴보는 그래프
	vert          []Node // 꼭짓점마다의 밭들. 길이는 $|n|+1$
	settled       int    // 성분이 정해진 꼭짓점들의 목록
)

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:313
func name(v int) string { return g.Vertices[v].Name }

func idx(v *Vertex) int { return int(g.Index(v)) }

// 꼭짓점 하나를 사람이 읽을 이름으로.
//
//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:832
//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:833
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

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:845
func printVert(v int) {
	switch {
	case v == null:
		fmt.Fprintf(os.Stderr, "NULL")
	case v == n:
		fmt.Fprintf(os.Stderr, "SENT")
	case v < 0 || v > n:
		fmt.Fprintf(os.Stderr, " (out of range)")
	default:

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:863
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
		if vert[v].low == rep0+v {

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:886
			fmt.Fprintf(os.Stderr, " srank=%d", vert[v].srank)
			if vert[v].hit {
				fmt.Fprintf(os.Stderr, " hit")
			}
			if vert[v].whit {
				fmt.Fprintf(os.Stderr, " whit")
			}
			fmt.Fprintf(os.Stderr, " wlink=%s", symlink(vert[v].wlink))
			fmt.Fprintf(os.Stderr, " src=%s", symlink(vert[v].src))

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:883
		}

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:855
	}
	fmt.Fprintf(os.Stderr, "\n")
}

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:897
func printSettled() {
	for w := settled; w != null; w = vert[w].link {
		printVert(w)
	}
}

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:70
func main() {

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:322
	var p, lowv int
	var v, u, w, t, root, sink, wp, prev int
	var a *Arc

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:72

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:327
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

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:351
	for p = 2; p < len(os.Args); p += 2 {
		if os.Args[p][0] != '-' || !strings.HasPrefix(os.Args[p+1], "--") {
			fmt.Fprintf(os.Stderr, "improper command-line arguments %s %s!\n",
				os.Args[p], os.Args[p+1])
			os.Exit(3)
		}
		from, to := os.Args[p][1:], os.Args[p+1][2:]
		gone := false

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:367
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

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:360
		if !gone {
			fmt.Fprintf(os.Stderr, "I don't see the arc %s->%s!\n", from, to)
			os.Exit(4)
		}
	}

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:344
	fmt.Printf("Strong components of %s", g.ID)
	for p = 2; p < len(os.Args); p += 2 {
		fmt.Printf(" %s %s", os.Args[p], os.Args[p+1])
	}
	fmt.Printf(":\n")

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:73

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:406
	vert[sent].low, vert[sent].hit, vert[sent].srank = 0, false, n
	wpsr = n
	wp, prev = sent, sent

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:430
	for w = 0; w < sent; w++ {
		mems++
		vert[w].par = null
		xmems += 2
		vert[w].hit, vert[w].whit = false, false
	}
	p = 0 // 이 자리에서 |w|는 |sent|다
	sink, settled = sent, null

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:410
t2:

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:440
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

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:412
t3:

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:452
	mems++
	a = g.Vertices[v].Arcs
	p++
	mems += 2
	lowv, vert[v].low, vert[v].link = p, p, sent

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:414
t4:

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:459
	if a == nil {
		goto t7
	}
	mems++
	u, a = idx(a.Tip), a.Next
	mems++
	if vert[u].par == null {
		mems += 2
		vert[u].par, vert[v].arc = v, a
		v = u
		goto t3
	}

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:485
	if u == root && p == n {
		for v != root {
			mems += 2
			vert[v].link, sink, v = sink, v, vert[v].par
		}
		mems++
		u, lowv = sent, 1
		goto t8
	}

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:472
	mems++
	if vert[u].low < lowv {
		mems += 2
		lowv = vert[u].low
		vert[v].low, vert[v].link = lowv, null
	}
	goto t4

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:416
t7:

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:496
	mems++
	u = vert[v].par
	mems++
	if vert[v].link == sent {
		goto t8
	}
	mems++
	if lowv < vert[u].low {
		mems += 2
		vert[u].low, vert[u].link = lowv, null
	}
	mems++
	vert[v].link, sink = sink, v
	goto t9

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:418
t8:

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:534
	comps++
	xmems += 2
	vert[v].srank, vert[v].src = n-comps, prev
	prev = v
	fmt.Printf("strong component %s(%d):\n", name(v), vert[v].srank)
	xmems++
	vert[v].link = sink
	t = v

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:557
	for {
		mems++
		if vert[sink].low < lowv {
			break
		}
		fmt.Printf("+%s\n", name(sink))
		mems++
		vert[sink].low = rep0 + v
		t = sink
		mems++
		sink = vert[sink].link
	}

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:543
	mems++
	vert[v].low = rep0 + v
	xmems++
	vert[t].link = settled
	settled = v

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:589
	{
		var u, w, up, vp int // 바깥의 |u|, |w|를 가린다

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:613
		w = settled
		vp = sent
		for {
			xmems++
			a = g.Vertices[w].Arcs
			for a != nil {
				xmems += 2
				u = vert[idx(a.Tip)].low - rep0
				if u != v {
					xmems++
					vert[u].whit = true
					xmems++
					if vert[u].srank < vert[vp].srank {
						vp = u
					}
				}
				xmems++
				a = a.Next
			}
			if w == t {
				break
			}
			xmems++
			w = vert[w].link
		}

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:592

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:651
		if vp == sent {
			wp, wcomps, wpsr = sent, 1, n
			goto w6
		}
		xmems++
		w = vert[v].src
		c1p = true
		for {
			xmems++
			if vert[vp].srank < wpsr {
				break
			}
			w = wp
			c1p = false
			wcomps--
			xmems += 2
			wp = vert[w].wlink
			wpsr = vert[wp].srank
		}
		u = w

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:593
	w4:

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:682
		if u == sent {
			wcomps++
			goto w5
		}
		xmems++
		if !vert[u].whit {
			goto w6
		}
		xmems++
		up = u
		u = vert[u].src
		for {
			xmems++
			if !vert[u].hit {
				break
			}
			xmems += 2
			u = vert[u].src
			vert[up].src = u
		}
		goto w4

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:595
	w5:

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:720
		xmems++
		wp = w
		wpsr = vert[wp].srank
		if c1p {
			xmems++
			c1p = false
			vert[v].src = sent
		}

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:597
	w6:

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:730
		xmems++
		vert[v].wlink = wp
		fmt.Printf(" weak to %s(%d)\n", symlink(wp), wpsr)

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:599

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:740
		w = settled
		for {
			xmems++
			a = g.Vertices[w].Arcs
			for a != nil {
				xmems += 2
				u = vert[idx(a.Tip)].low - rep0
				if u != v {
					xmems++
					vert[u].whit = false

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:763
					if c1p {
						xmems++
						if vert[u].srank < wpsr {
							xmems++
							vert[u].hit = true
						}
					}

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:751
				}
				xmems++
				a = a.Next
			}
			if w == t {
				break
			}
			xmems++
			w = vert[w].link
		}

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:600
		if debugging {
			printSettled()
		}
	}

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:421
t9:

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:512
	if u == sent {
		goto t2
	}
	mems += 2
	v = u
	a = vert[v].arc
	lowv = vert[v].low
	goto t4

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:423
done:

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:74

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:772
	s, ws := "s", "s"
	if comps == 1 {
		s = ""
	}
	if wcomps == 1 {
		ws = ""
	}
	fmt.Fprintf(os.Stderr,
		"Altogether %d strong component%s and %d weak component%s;", comps, s, wcomps, ws)
	fmt.Fprintf(os.Stderr, " %d+%d mems.\n", mems, xmems)

//line tarjan-strong-and-weak/tarjan-strong-and-weak.gw:75
}
