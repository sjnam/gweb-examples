//line grayspspan/grayspspan.gw:37
package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"

	"github.com/sjnam/go-sgb/gbgraph"
	"github.com/sjnam/go-sgb/gbsave"
)

//line grayspspan/grayspspan.gw:178
type Bond struct {
	typ          int   // 직렬 결합이면 1, 병렬 결합이면 0, 지움 기록이면 2
	val          int   // 지금 신장 나무에 들었으면 1
	lchild       *Bond // 맨 왼쪽 자식. 잎이면 |nil|
	lsib         *Bond // 왼쪽 형제. 빙 돌아 이어진다
	rsib         *Bond // 오른쪽 형제. 빙 돌아 이어진다
	des          *Bond // 지정 자식
	done         *Bond // 한 바퀴 돌 때 마지막으로 지정할 자식
	scope        *Bond // 전위 순서로 마지막 가지 자손
	focus        *Bond // 그레이 곱을 다스리는 마법의 포인터
	left         *Bond // 작용 리스트의 왼쪽 이웃
	right        *Bond // 작용 리스트의 오른쪽 이웃
	up           *Bond // 나무 리스트의 위쪽 이웃
	down         *Bond // 나무 리스트의 아래쪽 이웃
	lsave, rsave *Bond // 한 경우에 되돌릴 때 쓴다
	lhist, rhist *arc  // 이 결합을 낳은 변들
	num          int   // 결합의 번호
}

//line grayspspan/grayspspan.gw:264
type vertex struct {
	arcs *arc    // 호 리스트의 머리 노드
	deg  int     // 지금의 차수
	mark int     // 표시
	bfs  *vertex // 너비 우선 탐색의 고리. |nil|이 아니면 이미 보았다
	dup  *arc    // 앞서 이 꼭짓점을 가리킨 호
	name string  // 꼭짓점의 이름
}

type arc struct {
	tip        *vertex // 호가 가리키는 꼭짓점. 머리 노드면 |nil|
	next, prev *arc    // 이중 연결 리스트의 고리
	mate       *arc    // 같은 변을 이루는 반대쪽 호
	bond       *Bond   // 이 호가 나타내는 결합
}

//line grayspspan/grayspspan.gw:102
var out = bufio.NewWriter(os.Stdout) // 표준 출력의 버퍼
var verbose, extraverbose bool       // 자세히 찍는가? 아주 자세히 찍는가?

//line grayspspan/grayspspan.gw:205
var (
	bondbase        []Bond // 거의 모든 |Bond| 구조체가 사는 곳
	bondcount       int    // 지금 정의된 결합의 수
	topleaf         int    // 잎과 가지의 경계
	treehead        Bond   // 나무 리스트의 머리 노드
	tree            = &treehead
	action          *Bond // 작용 리스트의 머리 노드
	inbond, outbond *Bond // 다음에 넣을 결합과 뺄 결합
	James           Bond  // 나의 작은 농담
)

//line grayspspan/grayspspan.gw:315
var vert []vertex // 그래프의 꼭짓점들

//line grayspspan/grayspspan.gw:225
func (b *Bond) isLeaf() bool { return b.lchild == nil }

func (b *Bond) easy() bool { return b.typ == b.val }

//line grayspspan/grayspspan.gw:324
func unlink(e *arc) {
	e.prev.next = e.next
	e.next.prev = e.prev
}

func relink(e *arc) {
	e.next.prev = e
	e.prev.next = e
}

//line grayspspan/grayspspan.gw:344
func printGraph() { // 지금의 그래프를 찍는다
	for i := range vert {
		v := &vert[i]
		if v.mark >= 0 {
			fmt.Printf("Bonds from %s:", v.name)
			for e := v.arcs.next; e.tip != nil; e = e.next {
				fmt.Printf(" %s(%d)", e.tip.name, e.bond.num)
			}
			fmt.Printf("\n")
		}
	}
}

//line grayspspan/grayspspan.gw:362
func printBond(b *Bond) {
	var c byte
	switch {
	case b.typ == 2:
		c = 'r'
	case b.isLeaf():
		c = 'l'
	case b.typ == 1:
		c = 's'
	default:
		c = 'p'
	}
	fmt.Printf("%d:%c", b.num, c)
	if b.typ == 2 {
		fmt.Printf(" lhist=%d", b.lhist.bond.num)
		if b.rhist != nil {
			fmt.Printf(" rhist=%d", b.rhist.bond.num)
		}
	} else {
		fmt.Printf("%d", b.val)
		if b.lsib != nil {
			fmt.Printf(" lsib=%d, rsib=%d", b.lsib.num, b.rsib.num)
		}
		if !b.isLeaf() {
			if b.focus != b {
				fmt.Printf(" focus=%d", b.focus.num)
			}
			fmt.Printf(" lchild=%d, scope=%d, des=%d, done=%d",
				b.lchild.num, b.scope.num, b.des.num, b.done.num)
		}
	}
	fmt.Printf("\n")
}

//line grayspspan/grayspspan.gw:399
func printAction() { // 지금의 작용 리스트를 찍는다
	for b := action.right; b != action; b = b.right {
		printBond(b)
	}
}

func printTree() { // 지금의 나무 리스트를 찍는다
	for b := tree.down; b != tree; b = b.down {
		printBond(b)
	}
}

func printLeaves() { // 잎을 모두 찍는다
	for i := 1; i <= topleaf; i++ {
		printBond(&bondbase[i])
	}
}

//line grayspspan/grayspspan.gw:427
func sanityCheck(flags int) (bugs int) {
	var (
		u, v *vertex
		e    *arc
		b    *Bond
		k, n int
	)
	if flags&1 != 0 {

//line grayspspan/grayspspan.gw:447
		for i := range vert {
			v = &vert[i]
			if v.mark >= 0 {

//line grayspspan/grayspspan.gw:461
				n++
				if v.mark != 0 {
					bugs++
					fmt.Printf("Vertex %s is marked\n", v.name)
				}
				if (v.deg < 3 && v.deg != 0) || v.deg >= len(vert) {
					bugs++
					fmt.Printf("Vertex %s has degree %d\n", v.name, v.deg)
				}
				for k, e = 0, v.arcs; k <= v.deg; k, e = k+1, e.next {
					if e.prev.next != e || e.next.prev != e {
						bugs++
						fmt.Printf("Link failure at vertex %s, bond %d\n", v.name, k)
					}
					if k > 0 {

//line grayspspan/grayspspan.gw:485
						b = e.bond
						if b == nil || b.num <= 0 || b.num > bondcount {
							bugs++
							fmt.Printf("Vertex %s has bad bond %d\n", v.name, k)
						} else if b.lhist != e && b.lhist != e.mate {
							bugs++
							fmt.Printf("Bond %d has bad lhist pointer\n", b.num)
						}
						if e.mate.bond != e.bond {
							bugs++
							fmt.Printf("Vertex %s has unmated bond %d\n", v.name, k)
						}
						if e.mate.tip != v {
							bugs++
							fmt.Printf("Vertex %s's bond %d has wrong mate tip\n", v.name, k)
						}
						if u = e.tip; u == nil {
							bugs++
							fmt.Printf("Vertex %s has bad tip %d\n", v.name, k)
						} else if u.mark < 0 {
							bugs++
							fmt.Printf("Vertex %s points to deleted vertex %s\n", v.name, u.name)
						}

//line grayspspan/grayspspan.gw:477
					}
				}
				if e != v.arcs {
					bugs++
					fmt.Printf("Vertex %s has more than %d bonds\n", v.name, v.deg)
				}

//line grayspspan/grayspspan.gw:451
			}
		}

//line grayspspan/grayspspan.gw:436
	}
	if flags&2 != 0 {

//line grayspspan/grayspspan.gw:512
		if action.left.right != action || action.right.left != action {
			bugs++
			fmt.Printf("Link failure at head of action list\n")
		}
		for b = action.right; b != action; b = b.right {
			if b.val == 1 && (b.up == nil || b.up.down != b) {
				bugs++
				fmt.Printf("Bond %d isn't properly in the tree list\n", b.num)
			}
			if b.lsib != nil || b.rsib != nil {
				bugs++
				fmt.Printf("Top level bond %d has siblings\n", b.num)
			}
			if b.isLeaf() {
				bugs++
				fmt.Printf("Leaf %d is in the action list\n", b.num)
			} else {
				bugs += bondSanity(b)
				b = b.scope
			}
		}

//line grayspspan/grayspspan.gw:439
	}
	if flags&4 != 0 {

//line grayspspan/grayspspan.gw:591
		if tree.up.down != tree || tree.down.up != tree {
			bugs++
			fmt.Printf("Link failure at head of tree list\n")
		}
		for b, k = tree.down, 0; b != tree; b, k = b.down, k+1 {
			if b.up.down != b || b.down.up != b {
				bugs++
				fmt.Printf("Link failure in tree list at bond %d\n", b.num)
			}
			if b.val != 1 {
				bugs++
				fmt.Printf("Bond %d in the tree list has value 0\n", b.num)
			}
		}
		if want := n - 1; flags&1 != 0 {
			if inbond == nil {
				want--
			}
			if k != want {
				bugs++
				fmt.Printf("The tree list holds %d bonds, not %d\n", k, want)
			}
		}

//line grayspspan/grayspspan.gw:442
	}
	return
}

//line grayspspan/grayspspan.gw:537
func bondSanity(b *Bond) (bugs int) {
	var a, extent *Bond
	var j, k int
	extent = b
	if b.left.right != b || b.right.left != b {
		bugs++
		fmt.Printf("Link failure at bond %d\n", b.num)
	}
	for a, j, k = b.lchild, 0, 0; a != b.lchild || k == 0; a, k = a.rsib, k+1 {

//line grayspspan/grayspspan.gw:563
		if a == nil || a.num <= 0 || a.num > bondcount {
			bugs++
			fmt.Printf("Bond %d has a child out of range\n", b.num)
			break
		}
		if a.lsib.rsib != a || a.rsib.lsib != a {
			bugs++
			fmt.Printf("Sibling link failure at bond %d\n", a.num)
		}
		if a == b.des {
			j = 1
		} else if a.val != b.typ {
			bugs++
			fmt.Printf("Bond %d should have value %d\n", a.num, b.typ)
		}
		if !a.isLeaf() {
			if a.left != extent {
				bugs++
				fmt.Printf("Preorder failure: bond %d doesn't follow %d\n",
					a.num, extent.num)
			}
			bugs += bondSanity(a)
			extent = a.scope
		}

//line grayspspan/grayspspan.gw:547
	}
	if j == 0 {
		bugs++
		fmt.Printf("Bond %d doesn't designate any of its children\n", b.num)
	} else if b.done != b.des.lsib {
		bugs++
		fmt.Printf("Bond %d should be done at %d\n", b.num, b.des.lsib.num)
	}
	if b.scope != extent {
		bugs++
		fmt.Printf("Bond %d should have scope %d\n", b.num, extent.num)
	}
	return
}

//line grayspspan/grayspspan.gw:1223
func buildBond(t int, aa, bb *arc) (mems float64) {
	var a, b, c, d *Bond
	var at, av, bt, bv int
	var u, v *vertex
	var ee *arc
	bondcount++
	c = &bondbase[bondcount]
	mems += 4
	c.typ, c.lhist, c.rhist, c.focus = t, aa, bb, c
	mems += 2
	a, b = aa.bond, bb.bond
	mems += 2
	av, at, bv, bt = a.val, a.typ, b.val, b.typ
	if t != 0 {

//line grayspspan/grayspspan.gw:1309
		if extraverbose {
			fmt.Fprintf(out, " %d=series(%d,%d) between %s and %s\n",
				c.num, a.num, b.num, aa.tip.name, bb.tip.name)
		}
		mems += 4
		ee = bb.mate
		aa.prev, aa.next = ee.prev, ee.next
		mems += 2
		aa.next.prev = aa
		aa.prev.next = aa
		mems += 2
		aa.mate.tip = bb.tip

//line grayspspan/grayspspan.gw:1238
	} else {

//line grayspspan/grayspspan.gw:1326
		mems += 2
		u, v = aa.tip, aa.mate.tip
		if extraverbose {
			fmt.Fprintf(out, " %d=parallel(%d,%d) between %s and %s\n",
				c.num, a.num, b.num, u.name, v.name)
		}
		mems += 12
		unlink(bb)
		unlink(bb.mate)
		u.deg--
		v.deg--

//line grayspspan/grayspspan.gw:1240
	}
	mems += 2
	bb.mate.bond = aa.bond // 없어질 결합을 기억해 둔다
	mems += 2
	aa.bond, aa.mate.bond = c, c // |c.lhist.bond|가 |c|를 가리킨다

//line grayspspan/grayspspan.gw:1253
	if a.isLeaf() {
		if b.isLeaf() {

//line grayspspan/grayspspan.gw:1339
			mems += 4
			a.lsib, a.rsib, b.lsib, b.rsib = b, b, a, a
			mems++
			c.lchild = a
			mems += 3
			c.right = action.right
			c.right.left = c
			mems += 2
			c.left = action
			action.right = c
			mems++
			c.scope = c

//line grayspspan/grayspspan.gw:1256
		} else {

//line grayspspan/grayspspan.gw:1358
			if bt != t {
				mems += 4
				a.lsib, a.rsib, b.lsib, b.rsib = b, b, a, a
				mems += 3
				c.right, c.scope = b, b.scope
			} else {
				mems += 4
				a.rsib = b.lchild
				a.lsib = b.lchild.lsib
				mems += 2
				a.lsib.rsib = a
				a.rsib.lsib = a
				mems += 4
				c.right = b.right
				c.scope = b.scope
				if b.scope == b {
					c.scope = c
				}
			}
			mems++
			c.lchild = a
			mems += 2
			c.left = b.left
			mems += 2
			c.right.left = c
			c.left.right = c

//line grayspspan/grayspspan.gw:1258
		}
	} else if b.isLeaf() {

//line grayspspan/grayspspan.gw:1386
		if at != t {
			mems += 4
			a.lsib, a.rsib, b.lsib, b.rsib = b, b, a, a
			mems += 4
			c.lchild = a
			c.right = a
			c.scope = a.scope
		} else {
			mems += 4
			b.rsib = a.lchild
			b.lsib = a.lchild.lsib
			mems += 2
			b.lsib.rsib = b
			b.rsib.lsib = b
			mems += 4
			c.right, c.lchild = a.right, a.lchild
			mems += 2
			c.scope = a.scope
			if a.scope == a {
				c.scope = c
			}
		}
		mems += 2
		c.left = a.left
		mems += 2
		c.right.left = c
		c.left.right = c

//line grayspspan/grayspspan.gw:1261
	} else {

//line grayspspan/grayspspan.gw:1419
		mems += 3
		d = a.scope
		c.rsave = d.right
		mems += 4
		a.left.right = d.right
		d.right.left = a.left
		mems += 3
		c.left = b.left
		c.left.right = c
		if at != t {

//line grayspspan/grayspspan.gw:1437
			mems += 2
			c.lsave = a.left
			mems += 3
			c.lchild, c.right, a.left = a, a, c
			if bt != t {
				mems += 4
				a.lsib, a.rsib, b.lsib, b.rsib = b, b, a, a
				mems += 2
				d.right, b.left = b, d
				mems += 3
				c.scope = b.scope
			} else {
				mems += 4
				a.rsib = b.lchild
				a.lsib = b.lchild.lsib
				mems += 2
				a.rsib.lsib = a
				a.lsib.rsib = a
				mems += 3
				d.right = b.right
				d.right.left = d
				mems += 2
				c.scope = b.scope
				if b.scope == b {
					c.scope = d
				}
			}

//line grayspspan/grayspspan.gw:1430
		} else if bt != t {

//line grayspspan/grayspspan.gw:1466
			mems += 3
			b.rsib = a.lchild
			c.lchild = b.rsib
			mems += 2
			b.lsib = a.lchild.lsib
			mems += 2
			b.rsib.lsib = b
			b.lsib.rsib = b
			if d == a {
				mems++
				c.right = b
			} else {
				mems += 4
				c.right, d.right, b.left = a.right, b, d
			}
			mems++
			c.right.left = c
			mems += 2
			c.scope = b.scope

//line grayspspan/grayspspan.gw:1432
		} else {

//line grayspspan/grayspspan.gw:1490
			if d == a {
				mems += 2
				c.right = b.right
			} else {
				mems += 5
				c.right, d.right = a.right, b.right
				b.right.left = d
			}
			mems++
			c.right.left = c
			mems += 2
			c.lchild = a.lchild
			mems += 4
			d = a.lchild.lsib
			a.lchild.lsib = b.lchild.lsib
			mems += 3
			b.lchild.lsib.rsib = a.lchild
			b.lchild.lsib = d
			d.rsib = b.lchild
			mems += 2
			switch {
			case b.scope != b:
				c.scope = b.scope
			case a.scope != a:
				c.scope = a.scope
			default:
				c.scope = c
			}

//line grayspspan/grayspspan.gw:1434
		}

//line grayspspan/grayspspan.gw:1263
	}

//line grayspspan/grayspspan.gw:1246

//line grayspspan/grayspspan.gw:1270
	if av != 0 {
		mems += 4
		a.up.down = a.down
		a.down.up = a.up
	}
	if bv != 0 {
		mems += 4
		b.up.down = b.down
		b.down.up = b.up
	}
	if av == bv || bv == t {
		if a.isLeaf() || at != t {
			mems++
			c.des = a
		} else {
			mems += 2
			c.des = a.des
		}
	} else if b.isLeaf() || bt != t {
		mems++
		c.des = b
	} else {
		mems += 2
		c.des = b.des
	}
	mems += 4
	c.val, c.done = c.des.val, c.des.lsib
	if c.val != 0 {
		mems += 5
		c.up = tree.up
		c.up.down = c
		tree.up = c
		c.down = tree
	}

//line grayspspan/grayspspan.gw:1247
	return
}

//line grayspspan/grayspspan.gw:1523
func deleteBonds(aa, bb *arc) (mems float64) {
	var a, c *Bond
	var u, v *vertex
	bondcount++
	c = &bondbase[bondcount]
	mems += 3
	c.typ, c.lhist, c.rhist = 2, aa, bb
	mems += 2
	u, a = aa.mate.tip, aa.bond
	mems++
	if bb != nil {
		v = bb.mate.tip
	} else {
		v = aa.tip
	}
	if extraverbose {
		fmt.Fprintf(out, " %d: deleting bond %d between %s and %s%s\n",
			c.num, a.num, u.name, endpoint(bb), v.name)
	}
	mems += 6
	unlink(aa)
	u.deg--
	if bb != nil {
		mems += 6
		unlink(bb)
		v.deg--
	}
	return
}

//line grayspspan/grayspspan.gw:1557
func endpoint(bb *arc) string {
	if bb == nil {
		return "endpoint "
	}
	return ""
}

//line grayspspan/grayspspan.gw:53
func main() {

//line grayspspan/grayspspan.gw:81
	var (
		mems     float64 // 메모리 참조의 수
		count    float64 // 찾은 나무의 수
		n        int     // 꼭짓점의 수
		m        int     // 변의 수
		l        int     // 지금 줄인 수준
		k        int     // 지금 관심 있는 정수
		u, v, w  *vertex // 지금 관심 있는 꼭짓점들
		e, ee, f *arc    // 지금 관심 있는 변들
		b        *Bond   // 지금 관심을 받는 결합
	)

//line grayspspan/grayspspan.gw:636
	var stack []*vertex // 스택

//line grayspspan/grayspspan.gw:768
	var (
		bonds  []int  // 수준 |l|에 들어설 때의 |bondcount|
		shrunk []*arc // 수준 |l|에서 줄인 결합 $a_l$의 변
	)

//line grayspspan/grayspspan.gw:1585
	var (
		a, c, d   *Bond // 허무는 결합 |c|와 그 두 자식, 그리고 도우미
		t, at, bt int   // |c|, |a|, |b|의 종류
		aa, bb    *arc  // 결합 |c|를 낳은 변들
	)

//line grayspspan/grayspspan.gw:55

//line grayspspan/grayspspan.gw:109
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s foo.gb [[gory] details]\n", os.Args[0])
		os.Exit(-11)
	}
	verbose, extraverbose = len(os.Args) > 2, len(os.Args) > 3
	g, err := gbsave.RestoreGraph(os.Args[1])
	if err != nil {
		var pc gbgraph.PanicCode
		errors.As(err, &pc)
		fmt.Fprintf(os.Stderr,
			"Sorry, can't create the graph from file %s! (error code %d)\n",
			os.Args[1], int64(pc))
		os.Exit(-2)
	}

//line grayspspan/grayspspan.gw:295
	all := make([]vertex, g.N+1)
	vert = all[:g.N]
	ours := make(map[*gbgraph.Arc]*arc)
	for i := range vert {
		vert[i].name = g.Vertices[i].Name
		for x := g.Vertices[i].Arcs; x != nil; x = x.Next {
			ours[x] = &arc{tip: &all[g.Index(x.Tip)]}
		}
	}
	for i := range vert {
		vert[i].arcs = ours[g.Vertices[i].Arcs]
		for x := g.Vertices[i].Arcs; x != nil; x = x.Next {
			ours[x].next, ours[x].mate = ours[x.Next], ours[x.Partner]
		}
	}

//line grayspspan/grayspspan.gw:236
	m = int(g.M / 2)
	bondbase = make([]Bond, 3*m+1)
	for i := range bondbase {
		bondbase[i].num = i
	}
	action = &bondbase[0]
	action.left, action.right, action.typ, action.focus = action, action, 2, action
	// 작용 리스트는 비어서 시작한다
	tree.up, tree.down = tree, tree // 나무 리스트도 그렇다

//line grayspspan/grayspspan.gw:639
	stack = make([]*vertex, len(all))
	if verbose {
		fmt.Fprintf(out, "Graph %s has the following edges:\n", g.ID)
	}
	v = &all[0]
	stack[0], k, v.mark, n, m = v, 1, 2, 1, 0
	for k > 0 { // $k$는 스택에 든 항목의 수다
		mems++
		k--
		v = stack[k]

//line grayspspan/grayspspan.gw:665
		f = new(arc) // 새 머리 노드
		f.next = v.arcs
		e, v.arcs, v.deg = v.arcs, f, 0
		for e != nil {
			u = e.tip
			if u == v { // 고리는 말없이 무시한다
				e = e.next
				f.next = e
				continue
			}
			e.prev = f

//line grayspspan/grayspspan.gw:689
			if e.mate == nil || e.mate.tip != v {
				out.Flush()
				fmt.Fprintf(os.Stderr, "Graph %s has an arc from %s to %s,\n",
					g.ID, u.name, v.name)
				fmt.Fprintf(os.Stderr, " but the edge trick doesn't find the opposite arc!\n")
				os.Exit(-3)
			}

//line grayspspan/grayspspan.gw:677

//line grayspspan/grayspspan.gw:700
			mems++
			if e.bond == nil {
				mems += 3
				m++
				b = &bondbase[m]
				e.bond, e.mate.bond = b, b
				b.lhist = e
				if verbose {
					fmt.Fprintf(out, " %d: %s -- %s\n", m, v.name, u.name)
				}
			}

//line grayspspan/grayspspan.gw:678

//line grayspspan/grayspspan.gw:716
			mems++
			if u.mark == 0 {
				mems += 3
				u.mark = 2
				stack[k] = u
				k++
				b = e.bond
				b.val = 1
				mems += 3
				n++
				b.up = tree.up
				tree.up.down = b
				tree.up = b
				b.down = tree
			}

//line grayspspan/grayspspan.gw:679
			v.deg++
			f, e = e, e.next
		}
		v.arcs.prev, f.next = f, v.arcs // 이중 연결을 마무리한다

//line grayspspan/grayspspan.gw:650
	}
	if int64(n) < g.N {
		out.Flush()
		fmt.Fprintf(os.Stderr, "Oops, the graph isn't connected!\n")
		os.Exit(-4)
	}
	mems++
	topleaf, bondcount = m, m

//line grayspspan/grayspspan.gw:56
	if n > 1 {

//line grayspspan/grayspspan.gw:1000
		bonds = make([]int, n+1)
		shrunk = make([]*arc, n+1)
		for k = 0; k < n; k++ {
			mems++
			stack[k] = &vert[k] // 처음에는 모든 꼭짓점이 의심스럽다
		}
		mems++
		b = tree.up
		b.val = 0 // 첫 나무의 마지막 변을 지운다
		mems += 2
		tree.up = b.up
		tree.up.down = tree
		if verbose {
			fmt.Fprint(out, "Start with the near-spanning edges")
			for b = tree.down; b != tree; b = b.down {
				fmt.Fprintf(out, " %d", b.num)
			}
			fmt.Fprint(out, "\n")
		}
		l = 0

//line grayspspan/grayspspan.gw:777
	reduce:
		for k > 0 {
			mems++
			k--
			v = stack[k]
			mems++
			if v.mark > 1 {

//line grayspspan/grayspspan.gw:815
				mems += 2
				for e = v.arcs.next; ; e = e.next {
					mems++
					if e.tip == nil {
						break
					}
					mems++
					e.tip.dup = nil
					mems++
				}
				for e = v.arcs.next; ; e = e.next {
					mems++
					if e.tip == nil {
						break
					}
					u = e.tip
					mems++
					if u.dup != nil {
						mems += buildBond(0, u.dup, e) // 새 병렬 결합을 짓는다
						mems++
						if u.mark == 0 {
							mems += 2
							u.mark = 1
							stack[k] = u
							k++
						}
					} else {
						mems++
						u.dup = e
					}
					mems++
				}

//line grayspspan/grayspspan.gw:785
			}
			mems++
			if v.deg < 3 {

//line grayspspan/grayspspan.gw:851
				v.mark = -1
				if v.deg == 2 {

//line grayspspan/grayspspan.gw:900
					mems += 6
					e = v.arcs.next
					f = e.next
					u, w = e.tip, f.tip
					b = e.bond
					mems++
					if b.val == 0 {
						mems++
						b = f.bond
						mems++
						if b.val == 0 {
							if inbond != nil {
								out.Flush()
								fmt.Fprintf(os.Stderr, "I've doubly goofed (inbond set)!\n")
								os.Exit(-6)
							}
							inbond = b
						}
					}
					mems += buildBond(1, e, f) // 새 직렬 결합을 짓는다

//line grayspspan/grayspspan.gw:925
					mems++
					if u.mark != 0 {
						mems++
						u.mark = 2
					} else {
						mems += 2
						u.mark = 2
						stack[k] = u
						k++
					}
					mems++
					if w.mark != 0 {
						mems++
						w.mark = 2
					} else {
						mems += 2
						w.mark = 2
						stack[k] = w
						k++
					}

//line grayspspan/grayspspan.gw:854
				} else if v.deg == 1 {

//line grayspspan/grayspspan.gw:867
					mems += 3
					e = v.arcs.next
					b = e.bond
					mems++
					u = e.tip
					mems += deleteBonds(e.mate, nil) // |e.mate|를 떼고 |u.deg|를 줄인다
					mems++
					if b.val != 0 {
						mems += 4
						b.up.down = b.down
						b.down.up = b.up
					} else {
						if inbond != nil {
							out.Flush()
							fmt.Fprintf(os.Stderr, "I've goofed (inbond doubly set)!\n")
							os.Exit(-5)
						}
						inbond = b
					}
					mems++
					if u.mark == 0 {
						mems += 2
						u.mark = 1
						stack[k] = u
						k++
					}

//line grayspspan/grayspspan.gw:856
				} else {
					v.mark = 0        // 마지막 꼭짓점은 없어지지 않는다
					goto trivialgraph // |v.deg==0|이니 다른 꼭짓점은 남지 않았다
				}

//line grayspspan/grayspspan.gw:789
			} else {
				mems++
				v.mark = 0
			}
		}
		// 이제 관련된 표시는 모두 0이고 그래프는 아직 자명하지 않다
		mems++
		l++
		bonds[l] = bondcount
		if extraverbose {
			fmt.Fprintf(out, "Entering level %d\n", l)
		}
		mems += 4
		b = tree.down
		tree.down = b.down
		tree.down.up = tree
		mems += 2
		e = b.lhist // |b.lhist.bond==b|다
		shrunk[l] = e

//line grayspspan/grayspspan.gw:952
		mems += 2
		u, v = e.tip, e.mate.tip
		mems += 2
		for f = u.arcs.next; ; f = f.next {
			mems++
			if f.tip == nil {
				break
			}
			if f == e.mate {
				mems += 4
				unlink(f)
			} else {
				mems++
				f.mate.tip = v
			}
			mems++
		}
		mems += 4
		unlink(e)
		mems += 3
		v.deg += u.deg - 2
		mems++
		ee = v.arcs // 이제 |f==u.arcs|다

//line grayspspan/grayspspan.gw:978
		mems += 4
		f.prev.next = ee.next
		ee.next.prev = f.prev
		mems += 3
		f.next.prev = ee
		ee.next = f.next
		if extraverbose {
			fmt.Fprintf(out, " shrinking %d; now %s has degree %d\n",
				e.bond.num, v.name, v.deg)
		}
		mems += 2
		u.mark, v.mark = -1, 2
		k, stack[0] = 1, v

//line grayspspan/grayspspan.gw:809
		goto reduce

//line grayspspan/grayspspan.gw:1021
	trivialgraph:

//line grayspspan/grayspspan.gw:1155
		count++
		if verbose {
			fmt.Fprintf(out, "%.15g:", count)
		}
		if outbond != nil {
			for b = outbond; ; b = b.des {
				mems++
				b.val = 0
				if b.isLeaf() {
					break
				}
				mems++
			}
			if verbose {
				fmt.Fprintf(out, "-%d", b.num)
			}
		}
		if inbond == nil {
			out.Flush()
			fmt.Fprintf(os.Stderr, "Internal error (no inbond)!\n")
			os.Exit(-7)
		}
		for b = inbond; ; b = b.des {
			mems++
			b.val = 1
			if b.isLeaf() {
				break
			}
			mems++
		}
		if verbose {
			fmt.Fprintf(out, "+%d", b.num)

//line grayspspan/grayspspan.gw:1194
			if extraverbose {
				fmt.Fprint(out, " (")
				for i := 1; i <= topleaf; i++ {
					if bondbase[i].val != 0 {
						fmt.Fprintf(out, " %d", i)
					}
				}
				fmt.Fprint(out, " )\n")
			} else {
				fmt.Fprint(out, "\n")
			}

//line grayspspan/grayspspan.gw:1188
		}
		inbond, outbond = nil, nil

//line grayspspan/grayspspan.gw:1907
		for {
			var q, l, r *Bond
			mems++
			for r = action.left; ; r = r.left { // 맨 오른쪽의 쉽지 않은 노드를 찾는다
				mems++
				if !r.easy() {
					break
				}
				mems++
			}
			mems += 2
			b, r.focus = r.focus, r // 단계 (1)과 (3)
			if b == action {
				break
			}

//line grayspspan/grayspspan.gw:1950
			count++
			mems += 2
			l, r = b.des, b.des.rsib
			mems++
			k = b.val // |k==l.val!=r.val|
			for q = l; ; q = q.des {
				mems++
				q.val = k ^ 1
				if q.isLeaf() {
					break
				}
				mems++
			}
			if verbose {
				fmt.Fprintf(out, "%.15g: %c%d", count, "+-"[k], q.num)
			}
			for q = r; ; q = q.des {
				mems++
				q.val = k
				if q.isLeaf() {
					break
				}
				mems++
			}
			if verbose {
				fmt.Fprintf(out, "%c%d", "-+"[k], q.num)

//line grayspspan/grayspspan.gw:1194
				if extraverbose {
					fmt.Fprint(out, " (")
					for i := 1; i <= topleaf; i++ {
						if bondbase[i].val != 0 {
							fmt.Fprintf(out, " %d", i)
						}
					}
					fmt.Fprint(out, " )\n")
				} else {
					fmt.Fprint(out, "\n")
				}

//line grayspspan/grayspspan.gw:1977
			}
			mems++
			b.des = r // ``방문''

//line grayspspan/grayspspan.gw:1923
			mems++
			if b.des == b.done {

//line grayspspan/grayspspan.gw:1933
				mems++
				b.done = l
				mems++
				for l = b.left; ; l = l.left { // 왼쪽으로 처음 만나는 쉽지 않은 노드를 찾는다
					mems++
					if !l.easy() {
						break
					}
					mems++
				}
				mems += 3
				b.focus, l.focus = l.focus, l

//line grayspspan/grayspspan.gw:1926
			}
		}

//line grayspspan/grayspspan.gw:1024
		for l > 0 {

//line grayspspan/grayspspan.gw:1139
			mems++
			for bondcount > bonds[l] {

//line grayspspan/grayspspan.gw:1592
				c = &bondbase[bondcount]
				bondcount--
				mems += 3
				t, aa, bb = c.typ, c.lhist, c.rhist
				if t > 1 {

//line grayspspan/grayspspan.gw:1865
					mems += 2
					u, a = aa.mate.tip, aa.bond
					mems++
					if bb != nil {
						v = bb.mate.tip
					} else {
						v = aa.tip
					}
					if bb != nil {
						mems += 6
						relink(bb)
						v.deg++
					} else {
						v.mark = 0
					}
					mems += 6
					relink(aa)
					u.deg++
					if extraverbose {
						fmt.Fprintf(out, " restoring bond %d between %s and %s%s\n",
							a.num, u.name, endpoint(bb), v.name)
					}
					if a.val != 0 {
						mems += 5
						a.up = tree.up
						a.up.down = a
						tree.up = a
						a.down = tree
					}

//line grayspspan/grayspspan.gw:1598
					continue
				}
				mems += 2
				a, b = bb.mate.bond, bb.bond
				mems++
				bb.mate.bond = b
				mems += 2
				aa.bond, aa.mate.bond = a, a
				mems += 2
				at, bt = a.typ, b.typ
				if t != 0 {

//line grayspspan/grayspspan.gw:1655
					mems += 4
					relink(bb.mate)
					mems += 2
					v = bb.mate.tip
					aa.mate.tip, v.mark = v, 0
					mems += 3
					aa.prev, aa.next = v.arcs, bb
					if extraverbose {
						fmt.Fprintf(out, " removing %d=series(%d,%d) between %s and %s\n",
							c.num, a.num, b.num, aa.tip.name, bb.tip.name)
					}

//line grayspspan/grayspspan.gw:1610
				} else {

//line grayspspan/grayspspan.gw:1671
					mems += 2
					u, v = aa.tip, aa.mate.tip
					mems += 12
					relink(bb.mate)
					relink(bb)
					u.deg++
					v.deg++
					if extraverbose {
						fmt.Fprintf(out, " removing %d=parallel(%d,%d) between %s and %s\n",
							c.num, a.num, b.num, u.name, v.name)
					}

//line grayspspan/grayspspan.gw:1612
				}

//line grayspspan/grayspspan.gw:1617
				if a.isLeaf() {
					if b.isLeaf() {

//line grayspspan/grayspspan.gw:1688
						a.lsib, a.rsib, b.lsib, b.rsib = nil, nil, nil, nil
						mems += 3
						action.right = c.right
						action.right.left = action

//line grayspspan/grayspspan.gw:1620
					} else {

//line grayspspan/grayspspan.gw:1699
						if bt != t {
							a.lsib, a.rsib, b.lsib, b.rsib = nil, nil, nil, nil
							mems += 2
							b.left = c.left
						} else {

//line grayspspan/grayspspan.gw:1721
							mems++
							if c.des == a {
								mems++
								b.val = bt
							} else {
								mems += 2
								b.val = c.val
							}
							if b.val != bt {
								b.des = c.des // 메모리 참조는 아래에서 센다
							}

//line grayspspan/grayspspan.gw:1705
							mems += 4
							b.lchild.lsib = a.lsib
							a.lsib.rsib = b.lchild
							mems += 3
							b.done = b.des.lsib
							a.lsib, a.rsib = nil, nil
							mems += 2
							b.right.left = b
						}
						mems += 2
						b.left.right = b

//line grayspspan/grayspspan.gw:1622
					}
				} else if b.isLeaf() {

//line grayspspan/grayspspan.gw:1734
					if at != t {
						a.lsib, a.rsib, b.lsib, b.rsib = nil, nil, nil, nil
						mems += 2
						a.left = c.left
					} else {

//line grayspspan/grayspspan.gw:1753
						mems++
						if c.des == b {
							mems++
							a.val = at
						} else {
							mems += 2
							a.val = c.val
						}
						if a.val != at {
							a.des = c.des
						}

//line grayspspan/grayspspan.gw:1740
						mems += 4
						a.lchild.lsib = b.lsib
						b.lsib.rsib = a.lchild
						mems += 3
						a.done = a.des.lsib
						b.rsib, b.lsib = nil, nil
						mems += 2
						a.right.left = a
					}
					mems += 2
					a.left.right = a

//line grayspspan/grayspspan.gw:1625
				} else {

//line grayspspan/grayspspan.gw:1769
					mems += 3
					d = a.scope
					d.right = c.rsave
					if at != t {

//line grayspspan/grayspspan.gw:1790
						mems += 2
						a.left = c.lsave
						if bt != t {
							a.lsib, a.rsib, b.lsib, b.rsib = nil, nil, nil, nil
							mems += 3
							b.left = c.left
							b.left.right = b
						} else {

//line grayspspan/grayspspan.gw:1721
							mems++
							if c.des == a {
								mems++
								b.val = bt
							} else {
								mems += 2
								b.val = c.val
							}
							if b.val != bt {
								b.des = c.des // 메모리 참조는 아래에서 센다
							}

//line grayspspan/grayspspan.gw:1799
							mems += 4
							b.lchild.lsib = a.lsib
							a.lsib.rsib = b.lchild
							mems += 3
							b.done = b.des.lsib
							mems += 4
							b.right.left = b
							b.left.right = b
							a.lsib, a.rsib = nil, nil
						}

//line grayspspan/grayspspan.gw:1774
					} else {
						if d != a {
							mems += 2
							a.right.left = a
						}
						if bt != t {

//line grayspspan/grayspspan.gw:1753
							mems++
							if c.des == b {
								mems++
								a.val = at
							} else {
								mems += 2
								a.val = c.val
							}
							if a.val != at {
								a.des = c.des
							}

//line grayspspan/grayspspan.gw:1812
							mems += 4
							a.lchild.lsib = b.lsib
							b.lsib.rsib = a.lchild
							mems += 3
							a.done = a.des.lsib
							mems += 4
							b.left = c.left
							b.left.right = b
							b.lsib, b.rsib = nil, nil

//line grayspspan/grayspspan.gw:1781
						} else {

//line grayspspan/grayspspan.gw:1827
							if c.val == t {
								mems += 2
								a.val, b.val = t, t
							} else {

//line grayspspan/grayspspan.gw:1848
								mems += 3
								for d = c.des; ; d = d.lsib {
									if d == a.lchild {
										mems += 3
										a.val, b.val, a.des = 1-t, t, c.des
										break
									} else if d == b.lchild {
										mems += 3
										b.val, a.val, b.des = 1-t, t, c.des
										break
									}
									mems++
								}

//line grayspspan/grayspspan.gw:1832
							}
							mems += 6
							d = a.lchild.lsib
							a.lchild.lsib = b.lchild.lsib
							b.lchild.lsib = d
							mems += 2
							d.rsib = b.lchild
							a.lchild.lsib.rsib = a.lchild
							mems += 5
							a.done, b.done = a.des.lsib, b.des.lsib
							d = a.scope
							mems += 4
							b.right.left = b
							b.left.right = b

//line grayspspan/grayspspan.gw:1783
						}
					}
					mems += 4
					a.left.right = a
					d.right.left = d

//line grayspspan/grayspspan.gw:1627
				}

//line grayspspan/grayspspan.gw:1630
				if c.val != 0 {
					mems += 4
					c.up.down = c.down
					c.down.up = c.up
				}
				if a.val != 0 {
					mems += 5
					a.up = tree.up
					a.up.down = a
					tree.up = a
					a.down = tree
				}
				if b.val != 0 {
					mems += 5
					b.up = tree.up
					b.up.down = b
					tree.up = b
					b.down = tree
				}

//line grayspspan/grayspspan.gw:1142
			}

//line grayspspan/grayspspan.gw:1026
			mems++
			e = shrunk[l]

//line grayspspan/grayspspan.gw:1043
			mems += 5
			u, v = e.tip, e.mate.tip
			v.deg -= u.deg - 2
			mems += 2
			ee, f = v.arcs, u.arcs
			mems += 4
			ee.next = f.prev.next
			ee.next.prev = ee
			mems += 3
			f.prev.next = f
			f.next.prev = f
			mems++
			for f = f.next; ; f = f.next {
				mems++
				if f.tip == nil {
					break
				}
				mems++
				f.mate.tip = u
				mems++
			}
			mems += 8
			relink(e)
			relink(e.mate)
			if extraverbose {
				fmt.Fprintf(out, " unshrinking %d; now %s has degree %d\n",
					e.bond.num, v.name, v.deg)
			}
			u.mark = 0 // $-1$이었다

//line grayspspan/grayspspan.gw:1029
			l--

//line grayspspan/grayspspan.gw:1078
			mems += 2
			u, v = e.tip, e.mate.tip
			mems++
			u.bfs = v
			for w = u; u != v; u = u.bfs {
				mems += 2
				for f = u.arcs.next; ; f = f.next {
					mems++
					if f.tip == nil {
						break
					}

//line grayspspan/grayspspan.gw:1102
					mems++
					if f.tip.bfs == nil {
						if f.tip == v {
							if f != e.mate {

//line grayspspan/grayspspan.gw:1117
								mems++
								for u = e.tip; u != v; u = w {
									mems++
									w = u.bfs
									mems++
									u.bfs = nil
								}

//line grayspspan/grayspspan.gw:1129
								outbond = e.bond
								mems += deleteBonds(e, e.mate)
								mems += 4
								k = 2
								stack[0], stack[1] = e.tip, e.mate.tip
								mems += 2
								e.tip.mark, e.mate.tip.mark = 1, 1
								goto reduce

//line grayspspan/grayspspan.gw:1107
							}
						} else {
							mems += 2
							f.tip.bfs = v
							w.bfs = f.tip
							w = f.tip
						}
					}

//line grayspspan/grayspspan.gw:1090
					mems++
				}
				mems++
			}
			if extraverbose {
				fmt.Fprintf(out, "Leaving level %d: %d is a bridge\n", l+1, e.bond.num)
			}

//line grayspspan/grayspspan.gw:1117
			mems++
			for u = e.tip; u != v; u = w {
				mems++
				w = u.bfs
				mems++
				u.bfs = nil
			}

//line grayspspan/grayspspan.gw:1031
			mems += 6
			b = e.bond
			b.up = tree.up
			b.up.down = b
			tree.up = b
			b.down = tree
		}

//line grayspspan/grayspspan.gw:58
	}
	fmt.Fprintf(out, "Altogether %.15g spanning trees, using %.15g mems.\n",
		count, mems)
	out.Flush()
}
