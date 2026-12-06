//line grayspan/grayspan.gw:42
package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"

	"github.com/sjnam/go-sgb/gbgraph"
	"github.com/sjnam/go-sgb/gbsave"
)

//line grayspan/grayspan.gw:166
type vertex struct {
	arcs *arc    // 호 리스트의 머리 노드
	deg  int     // 지금의 차수
	bfs  *vertex // 너비 우선 탐색의 고리. |nil|이 아니면 이미 보았다
	name string  // 꼭짓점의 이름
}

//line grayspan/grayspan.gw:185
type arc struct {
	tip        *vertex // 호가 가리키는 꼭짓점. 머리 노드면 |nil|
	next, prev *arc    // 이중 연결 리스트의 고리
	mate       *arc    // 같은 변을 이루는 반대쪽 호
	link       *arc    // 호에서 호로 잇는 고리
	len        int     // 변의 번호
}

//line grayspan/grayspan.gw:104
var out = bufio.NewWriter(os.Stdout) // 표준 출력의 버퍼

//line grayspan/grayspan.gw:280
func printArcs(v *vertex) {
	fmt.Printf("Arcs leading from %s:\n", v.name)
	for a := v.arcs.next; a.tip != nil; a = a.next {
		fmt.Printf(" %d (to %s)\n", a.len, a.tip.name)
	}
}

//line grayspan/grayspan.gw:463
func unlink(e *arc) {
	e.prev.next = e.next
	e.next.prev = e.prev
}

//line grayspan/grayspan.gw:525
func relink(e *arc) {
	e.next.prev = e
	e.prev.next = e
}

//line grayspan/grayspan.gw:58
func main() {

//line grayspan/grayspan.gw:83
	var (
		mems  float64 // 메모리 참조의 수
		count float64 // 찾은 나무의 수
	)

//line grayspan/grayspan.gw:114
	var (
		n            int      // 꼭짓점의 수
		k            int      // 지금 관심 있는 정수
		u, v, w      *vertex  // 지금 관심 있는 꼭짓점들
		e, f, ff     *arc     // 지금 관심 있는 호들
		vert         []vertex // 꼭짓점들
		verbose      bool     // 자세히 찍는가?
		extraverbose bool     // 아주 자세히 찍는가?
	)

//line grayspan/grayspan.gw:321
	var (
		l       int    // 지금의 수준
		changeE *arc   // 다음에 바뀔지 모를 변
		aa      []*arc // 변 $a_l$
		del     []*arc // 수준 $l$에서 가장 최근에 지운 변
	)

//line grayspan/grayspan.gw:60

//line grayspan/grayspan.gw:128
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s foo.gb [[gory] details]\n", os.Args[0])
		os.Exit(1)
	}
	verbose, extraverbose = len(os.Args) > 2, len(os.Args) > 3
	g, err := gbsave.RestoreGraph(os.Args[1])
	if err != nil {
		var pc gbgraph.PanicCode
		errors.As(err, &pc)
		fmt.Fprintf(os.Stderr,
			"Sorry, can't create the graph from file %s! (error code %d)\n",
			os.Args[1], int64(pc))
		os.Exit(-1)
	}
	n = int(g.N)

//line grayspan/grayspan.gw:762
	if n == 0 {
		fmt.Fprintf(os.Stderr, "Graph %s has no vertices!\n", g.ID)
		os.Exit(-6)
	}

//line grayspan/grayspan.gw:203
	vert = make([]vertex, n)
	ours := make(map[*gbgraph.Arc]*arc)
	for i := range vert {
		vert[i].name = g.Vertices[i].Name
		for a := g.Vertices[i].Arcs; a != nil; a = a.Next {
			ours[a] = &arc{tip: &vert[g.Index(a.Tip)]}
		}
	}
	if verbose {
		fmt.Fprintf(out, "Graph %s has the following edges:\n", g.ID)
	}
	for i := range vert {
		v = &vert[i]

//line grayspan/grayspan.gw:223
		f = new(arc) // 새 머리 노드
		v.arcs = f
		for a := g.Vertices[i].Arcs; a != nil; a = a.Next {
			e = ours[a]
			e.prev, f.next = f, e
			u = e.tip

//line grayspan/grayspan.gw:247
			if u == v {
				out.Flush()
				fmt.Fprintf(os.Stderr, "Oops, there's a loop from %s to itself!\n", v.name)
				os.Exit(-3)
			}
			if e.mate = ours[a.Partner]; e.mate == nil || e.mate.tip != v {
				out.Flush()
				fmt.Fprintf(os.Stderr, "Oops: There's an arc from %s to %s,\n",
					u.name, v.name)
				fmt.Fprintf(os.Stderr, " but the edge trick doesn't find the opposite arc!\n")
				os.Exit(-4)
			}

//line grayspan/grayspan.gw:230

//line grayspan/grayspan.gw:265
			if g.Index(a.Tip) > int64(i) {
				k++
				e.len, e.mate.len = k, k
				if verbose {
					fmt.Fprintf(out, " %d: %s -- %s\n", k, v.name, u.name)
				}
			}

//line grayspan/grayspan.gw:231
			v.deg++
			f = e
		}
		v.arcs.prev, f.next = f, v.arcs // 이중 연결을 마무리한다
		if v.deg == 0 {
			out.Flush()
			fmt.Fprintf(os.Stderr, "Graph %s has an isolated vertex %s!\n",
				g.ID, v.name)
			os.Exit(-5)
		}

//line grayspan/grayspan.gw:217
	}

//line grayspan/grayspan.gw:61

//line grayspan/grayspan.gw:684
	aa, del = make([]*arc, n), make([]*arc, n)
	k = n - 1
	mems++
	v = &vert[0]
	w = v
	w.bfs = w // 파수꾼은 |vert[0]|이다
	for {

//line grayspan/grayspan.gw:708
		mems += 2 // |v.arcs.next|
		for e = v.arcs.next; e.tip != nil; e = e.next {
			mems += 2 // 조건의 |e.tip|과 |u.bfs|
			if u = e.tip; u.bfs == nil {
				mems++
				aa[k] = e
				if k--; k == 0 {
					goto connected
				}
				mems++
				u.bfs, w = w, u
			}
			mems++ // 다음 |e.next|
		}
		mems++ // 마지막 조건의 |e.tip|

//line grayspan/grayspan.gw:692
		if w == &vert[0] {
			break
		}
		mems++
		v, w = w, w.bfs
	}
	fmt.Fprintf(out, "Oops, the graph isn't connected!\n")
	out.Flush()
	os.Exit(0)
connected:

//line grayspan/grayspan.gw:729
	for i := range vert {
		mems++
		vert[i].bfs = nil
	}
	if extraverbose {
		fmt.Fprintf(out, "Depth-first search yields the following spanning tree:\n")

//line grayspan/grayspan.gw:745
		for k = 1; k < n; k++ {
			fmt.Fprintf(out, " a%d=%d (%s -- %s)\n",
				k, aa[k].len, aa[k].tip.name, aa[k].mate.tip.name)
		}

//line grayspan/grayspan.gw:736
	}
	if verbose {
		fmt.Fprintf(out, "(%.15g mems for initialization)\n", mems)
	}

//line grayspan/grayspan.gw:62

//line grayspan/grayspan.gw:342
	changeE = nil
	v = &vert[0] // 이 줄은 $n=2$일 때만 쓸모가 있다
	l = 1
descend:
	if l >= n-1 {
		goto bottom
	}
	mems++
	del[l] = nil
enter:

//line grayspan/grayspan.gw:370
	mems += 3
	e = aa[l+1]
	u, v = e.tip, e.mate.tip
	mems += 2
	if u.deg > v.deg {
		v, e = u, e.mate
		u = e.tip
	}

//line grayspan/grayspan.gw:426
	mems += 2
	k = u.deg + v.deg

//line grayspan/grayspan.gw:442
	mems++
	for f, ff = u.arcs.next, nil; f.tip != nil; f = f.next {
		mems += 2 // 조건의 |f.tip|, 다음 |f.next|
		if f.tip == v {
			unlink(f)
			unlink(f.mate)
			k -= 2
			mems += 9 // 떼어 내기 둘에 넷씩, 그리고 |f.link|
			f.link, ff = ff, f
		} else {
			mems++
			f.mate.tip = v
		}
	}
	mems++ // 마지막 조건의 |f.tip|

//line grayspan/grayspan.gw:429
	mems += 2
	e.link, v.deg = ff, k
	if extraverbose {
		fmt.Fprintf(out, "level %d: Shrinking %d; now %s has degree %d\n",
			l, e.len, v.name, v.deg)
	}

//line grayspan/grayspan.gw:473
	mems++
	ff = v.arcs // 이제 |f==u.arcs|다
	mems += 4
	f.prev.next = ff.next
	ff.next.prev = f.prev
	mems += 3
	f.next.prev = ff
	ff.next = f.next

//line grayspan/grayspan.gw:379
	mems++
	aa[l] = e

//line grayspan/grayspan.gw:353
	l++
	goto descend
bottom:

//line grayspan/grayspan.gw:386
	mems++
	for e = v.arcs.next; e.tip != nil; e = e.next {
		mems += 3 // 조건의 |e.tip|, |aa[l]|에 넣기, 다음 |e.next|
		aa[l] = e

//line grayspan/grayspan.gw:399
		count++
		if verbose {
			if changeE == nil || extraverbose {
				fmt.Fprintf(out, "%.15g:", count)
				for k = 1; k < n; k++ {
					fmt.Fprintf(out, " %d", aa[k].len)
				}
				if extraverbose && changeE != nil {
					fmt.Fprintf(out, " (-%d+%d)\n", changeE.len, e.len)
				} else {
					fmt.Fprintf(out, "\n")
				}
			} else {
				fmt.Fprintf(out, "%.15g: -%d+%d\n", count, changeE.len, e.len)
			}
		}

//line grayspan/grayspan.gw:391
		changeE = e
	}
	mems++ // 마지막 조건의 |e.tip|

//line grayspan/grayspan.gw:357
	for l--; l > 0; l-- {
		e = aa[l]
		u, v = e.tip, e.mate.tip

//line grayspan/grayspan.gw:487
		mems += 2
		f, ff = u.arcs, v.arcs
		mems += 3
		ff.next = f.prev.next
		mems++
		ff.next.prev = ff
		mems += 3
		f.prev.next = f
		f.next.prev = f
		for f = f.prev; f.tip != nil; f = f.prev {
			mems += 3 // 조건의 |f.tip|, |f.mate.tip|, 다음 |f.prev|
			f.mate.tip = u
		}
		mems++ // 마지막 조건의 |f.tip|

//line grayspan/grayspan.gw:512
		mems += 2
		for f, k = e.link, v.deg; f != nil; f = f.link {
			mems += 9 // 되살리기 둘에 넷씩, 그리고 다음 |f.link|
			k += 2
			relink(f.mate)
			relink(f)
		}
		mems += 2
		v.deg = k - u.deg

//line grayspan/grayspan.gw:502
		if extraverbose {
			fmt.Fprintf(out, "level %d: Unshrinking %d; now %s has degree %d\n",
				l, e.len, v.name, v.deg)
		}

//line grayspan/grayspan.gw:361

//line grayspan/grayspan.gw:543
		mems++
		if u.deg == 1 {
			if extraverbose {
				fmt.Fprintf(out, "level %d: %d is a bridge with endpoint %s\n",
					l, e.len, u.name)
			}
			goto bridge
		}
		mems++
		if e.link.link != nil {

//line grayspan/grayspan.gw:567
			if extraverbose {
				if k = e.link.len; k == e.len {
					k = e.link.link.len
				}
				fmt.Fprintf(out, "level %d: %d is parallel to %d\n", l, e.len, k)
			}

//line grayspan/grayspan.gw:554
			goto nonbridge
		}

//line grayspan/grayspan.gw:583
		mems++
		u.bfs, w = v, u
		for u != v {

//line grayspan/grayspan.gw:601
			mems += 2 // |u.arcs.next|
			for f = u.arcs.next; f.tip != nil; f = f.next {
				mems += 2 // 조건의 |f.tip|과 |f.tip.bfs|
				if f.tip.bfs == nil {
					if f.tip == v {
						if f != e.mate {

//line grayspan/grayspan.gw:623
							mems++
							for u = e.tip; u != v; u = w {
								mems += 2 // |u.bfs|를 읽고 지운다
								w = u.bfs
								u.bfs = nil
							}

//line grayspan/grayspan.gw:608
							goto nonbridge
						}
					} else {
						mems += 2
						f.tip.bfs, w.bfs = v, f.tip
						w = f.tip
					}
				}
				mems++ // 다음 |f.next|
			}
			mems++ // 마지막 조건의 |f.tip|

//line grayspan/grayspan.gw:587
			mems++ // 다음 |u.bfs|
			u = u.bfs
		}
		if extraverbose {
			fmt.Fprintf(out, "level %d: %d is a bridge\n", l, e.len)
		}

//line grayspan/grayspan.gw:623
		mems++
		for u = e.tip; u != v; u = w {
			mems += 2 // |u.bfs|를 읽고 지운다
			w = u.bfs
			u.bfs = nil
		}

//line grayspan/grayspan.gw:594
		goto bridge

//line grayspan/grayspan.gw:557
	nonbridge:
		changeE = e

//line grayspan/grayspan.gw:635
		if extraverbose {
			fmt.Fprintf(out, "level %d: deleting %d\n", l, e.len)
		}
		mems += 3
		e.link, del[l] = del[l], e
		unlink(e)
		unlink(e.mate)
		mems += 10 // 떼어 내기 둘에 넷씩, 그리고 차수 둘
		e.tip.deg--
		v.deg--
		goto enter

//line grayspan/grayspan.gw:362
	bridge:

//line grayspan/grayspan.gw:652
		mems++
		for e = del[l]; e != nil; e = e.link {
			mems += 13 // 차수 둘, 되살리기 둘에 넷씩, 다음 |e.link|
			e.mate.tip.deg++
			e.tip.deg++
			relink(e.mate)
			relink(e)
			if extraverbose {
				fmt.Fprintf(out, "undeleting %d\n", e.len)
			}
		}

//line grayspan/grayspan.gw:364
	}

//line grayspan/grayspan.gw:63
	fmt.Fprintf(out, "Altogether %.15g spanning trees, using %.15g mems.\n",
		count, mems)
	out.Flush()
}
