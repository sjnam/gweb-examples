//line spspan/spspan.gw:53
package main

import (
	"bufio"
	"fmt"
	"os"
)

//line spspan/spspan.gw:191
type node struct {
	typ    int   // 직렬 노드면 1, 아니면 0
	lchild *node // 맨 왼쪽 자식. 잎이면 |nil|
	rchild *node // 맨 오른쪽 자식. 잎이면 |nil|
	rsib   *node // 오른쪽 형제. 빙 돌아 맨 왼쪽으로 이어진다
	num    int   // 잎이면 잎의 번호, 가지면 전위 순서의 번호

//line spspan/spspan.gw:349
	val int   // 0이면 꺼짐, 열림, 거의 신장; 1이면 켜짐, 닫힘, 신장
	des *node // 지정 자식

//line spspan/spspan.gw:521
	leaf   *node // 지정 경로의 끝
	parent *node // 이 노드의 부모

//line spspan/spspan.gw:603
	focus *node // 그레이 부호를 위한 마법의 초점 포인터

//line spspan/spspan.gw:198
}

//line spspan/spspan.gw:116
var out = bufio.NewWriter(os.Stdout) // 표준 출력의 버퍼

//line spspan/spspan.gw:154
var llink, rlink []int // 이진 부분 나무들

//line spspan/spspan.gw:210
var (
	leaves        []node // 잎 노드들
	branches      []node // 가지 노드들. |branches[0]|은 |topnode|다
	curleaf       int    // 아직 내주지 않은 잎 가운데 맨 왼쪽의 번호
	curnode       int    // 내준 가지 가운데 맨 오른쪽의 번호
	root, topnode *node  // 나무의 뿌리와 그 부모
)

//line spspan/spspan.gw:160
func abort(f string, i int, mess string) {
	fmt.Fprintf(os.Stderr, "Parsing error: %s|%s, %s!\n", f[:i], f[i:], mess)
	os.Exit(-1)
}

//line spspan/spspan.gw:223
func (p *node) isLeaf() bool { return p.lchild == nil }

//line spspan/spspan.gw:242
func build(item int, par *node) *node {
	var p, l, r, lc, rc *node
	if item == 0 {
		p = &leaves[curleaf]
		p.num = curleaf
		curleaf++
		return p
	}
	t, j := item%2, item/2 // 이항 연산의 종류와 자리
	if t != par.typ {
		curnode++
		p = &branches[curnode]
		p.typ, p.num = t, curnode
	} else {
		p = par
	}
	l = build(llink[j], p)
	lc, rc = l.lchild, l.rchild
	r = build(rlink[j], p)

//line spspan/spspan.gw:270
	if l == p {

//line spspan/spspan.gw:285
		if r == p {

//line spspan/spspan.gw:294
			rc.rsib = p.lchild
			p.lchild = lc
			p.rchild.rsib = lc

//line spspan/spspan.gw:287
		} else {
			p.rchild = r
			rc.rsib = r
			r.rsib = lc
		}

//line spspan/spspan.gw:272
	} else if r == p {

//line spspan/spspan.gw:279
		r = p.lchild
		p.lchild = l
		l.rsib = r
		p.rchild.rsib = l

//line spspan/spspan.gw:274
	} else {
		p.lchild, p.rchild, l.rsib, r.rsib = l, r, r, l
	}

//line spspan/spspan.gw:262
	return p
}

//line spspan/spspan.gw:372
func initTree(p, par *node) (mems uint32) { // |par|은 |p|의 부모다
	mems += 3
	if par.des == p {
		p.val = par.val
	} else {
		p.val = par.typ
	}
	if p.isLeaf() {

//line spspan/spspan.gw:610
		p.leaf, p.parent = p, par

//line spspan/spspan.gw:381
	} else {
		mems += 2
		p.des = p.lchild
		for q := p.lchild; ; q = q.rsib {
			mems += 2 // 호출
			mems += initTree(q, p)
			mems++
			if q.rsib == p.lchild {
				break
			}
		}

//line spspan/spspan.gw:613
		p.leaf, p.parent = p.des.leaf, par
		mems++
		p.focus = p

//line spspan/spspan.gw:393
	}
	return
}

//line spspan/spspan.gw:418
func (p *node) name() string {
	var c byte
	if p.isLeaf() {
		c = 'a' + byte(p.num)
	} else {
		c = 'A' + byte(p.num-1)
	}
	return string([]byte{c})
}

//line spspan/spspan.gw:431
func printTree(p *node, indent int) {
	for k := 0; k < indent; k++ {
		out.WriteByte(' ')
	}
	if p.isLeaf() {

//line spspan/spspan.gw:449
		fmt.Fprintf(out, "%s:%d rsib=%s\n", p.name(), p.val, p.rsib.name())

//line spspan/spspan.gw:437
	} else {

//line spspan/spspan.gw:452
		fmt.Fprintf(out, "%s:%d rsib=%s lchild=%s des=%s rchild=%s",
			p.name(), p.val, p.rsib.name(),
			p.lchild.name(), p.des.name(), p.rchild.name())

//line spspan/spspan.gw:618
		fmt.Fprintf(out, " leaf=%s", p.leaf.name())
		if p.focus != p {
			fmt.Fprintf(out, " focus=%s", p.focus.name())
		}

//line spspan/spspan.gw:456
		out.WriteByte('\n')

//line spspan/spspan.gw:439
		for q := p.lchild; ; q = q.rsib {
			printTree(q, indent+1)
			if q.rsib == p.lchild {
				break
			}
		}
	}
}

//line spspan/spspan.gw:461
func printEdges(p *node) {
	if p.isLeaf() {
		if p.val != 0 {
			out.WriteString(p.name())
		}
	} else {
		for q := p.lchild; ; q = q.rsib {
			printEdges(q)
			if q.rsib == p.lchild {
				break
			}
		}
	}
}

//line spspan/spspan.gw:503
func (p *node) easy() bool { return p.typ == p.val }

//line spspan/spspan.gw:65
func main() {

//line spspan/spspan.gw:100
	var (
		trees        uint32 // 만들어 낸 신장 나무의 수
		mems         uint32 // 메모리 참조의 수
		verbose      bool   // 나무마다 들고 나는 변을 찍는가?
		extraverbose bool   // 속사정까지 찍는가?
		j, k         int    // 지금 관심 있는 정수들
		n            int    // 잎의 수
	)

//line spspan/spspan.gw:67
	if len(os.Args) == 1 {
		fmt.Fprintf(os.Stderr, "Usage: %s SPformula [[gory] details]\n",
			os.Args[0])
		os.Exit(0)
	}
	verbose, extraverbose = len(os.Args) > 2, len(os.Args) > 3

//line spspan/spspan.gw:131
	f := os.Args[1]
	stack := make([]int, len(f)) // 파싱에 쓰는 스택
	llink = make([]int, len(f)+1)
	rlink = make([]int, len(f)+1)
	for i := 0; i < len(f); i++ {
		switch f[i] {
		case '-':

//line spspan/spspan.gw:169
			stack[k] = 0
			k++
			n++

//line spspan/spspan.gw:139
		case 's', 'p':

//line spspan/spspan.gw:174
			if k < 2 {
				abort(f, i, "missing operand")
			}
			t := 0
			if f[i] == 's' {
				t = 1
			}
			j++
			k--
			rlink[j] = stack[k]
			llink[j] = stack[k-1]
			stack[k-1] = 2*j + t

//line spspan/spspan.gw:141
		default:
			abort(f, i, "bad symbol")
		}
	}
	if k != 1 {
		abort(f, len(f), "disconnected graph")
	}

//line spspan/spspan.gw:228
	leaves = make([]node, n)
	branches = make([]node, j+1)
	topnode = &branches[0]
	topnode.typ = 2 // 맨 바깥 층을 뜻하는 특별한 |typ| 부호
	root = build(stack[0], topnode)
	root.rsib = root // 없어도 되지만 깔끔하다

//line spspan/spspan.gw:74

//line spspan/spspan.gw:358
	mems++
	topnode.typ = 1
	mems += 2 // 호출
	mems += initTree(root, topnode)
	trees = 1
	if verbose {

//line spspan/spspan.gw:477
		if extraverbose {
			printTree(root, 0)
		}
		fmt.Fprint(out, "The first spanning tree is ")
		printEdges(root)
		fmt.Fprint(out, ".\n")

//line spspan/spspan.gw:365
	}

//line spspan/spspan.gw:75
	fmt.Fprintf(out, " (%d mems to get started)\n", mems)
	mems = 0

//line spspan/spspan.gw:632
	topnode.focus = topnode
	for {
		var p, q, l, r *node
		for i := curnode; ; i-- { // 맨 오른쪽의 쉽지 않은 노드를 찾는다
			r = &branches[i]
			mems++
			if !r.easy() {
				break
			}
		}
		mems += 2
		p, r.focus = r.focus, r // 단계 (1)과 (3)
		if p == topnode {
			break
		}

//line spspan/spspan.gw:677
		mems += 2
		l, r = p.des, p.des.rsib
		mems++
		k = p.val // |k==l.val!=r.val|

//line spspan/spspan.gw:699
		for q = l; ; q = q.des {
			mems++
			q.val = k ^ 1
			if q.isLeaf() {
				break
			}
			mems++ // |q=q.des|
		}

//line spspan/spspan.gw:682
		if verbose {
			fmt.Fprintf(out, " %c%s", "+-"[k], q.name())
		}

//line spspan/spspan.gw:709
		for q = r; ; q = q.des {
			mems++
			q.val = k
			if q.isLeaf() {
				break
			}
			mems++ // |q=q.des|
		}

//line spspan/spspan.gw:686
		if verbose {
			fmt.Fprintf(out, "%c%s\n", "-+"[k], q.name())
		}
		mems++
		p.des = r
		trees++ // ``방문''

//line spspan/spspan.gw:722
		for q = p; q.des == r; r, q = q, q.parent {
			q.leaf = r.leaf
		}
		if extraverbose {
			printEdges(root)
			fmt.Fprintf(out, "; now %s->leaf=%s\n", r.name(), r.leaf.name())
		}

//line spspan/spspan.gw:648
		mems++
		if p.des == p.rchild { // 필드 |rchild|는 이제 |done|이다

//line spspan/spspan.gw:658
			mems++
			p.rchild = l                // 곧 |p.done=l|
			for i := p.num - 1; ; i-- { // 왼쪽으로 처음 만나는 쉽지 않은 노드를 찾는다
				l = &branches[i]
				mems++
				if !l.easy() {
					break
				}
			}
			mems += 3
			p.focus, l.focus = l.focus, l

//line spspan/spspan.gw:651
		}
	}

//line spspan/spspan.gw:78
	fmt.Fprintf(out, "Altogether %d spanning trees, %d additional mems.\n",
		trees, mems)
	out.Flush()
}
