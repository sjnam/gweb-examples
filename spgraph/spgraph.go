//line spgraph/spgraph.gw:46
package main

import (
	"fmt"
	"os"

	"github.com/sjnam/go-sgb/gbgraph"
	"github.com/sjnam/go-sgb/gbsave"
)

//line spgraph/spgraph.gw:106
var (
	llink, rlink []int          // 이진 부분 나무들
	jj           int            // 아직 번호를 매기지 않은 가운데 꼭짓점의 수
	g            *gbgraph.Graph // 지을 그래프
)

//line spgraph/spgraph.gw:116
func abort(f string, i int, mess string) {
	fmt.Fprintf(os.Stderr, "Parsing error: %s|%s, %s!\n", f[:i], f[i:], mess)
	os.Exit(-1)
}

//line spgraph/spgraph.gw:176
func build(item, lft, rt int) {
	if item == 0 {
		g.NewEdge(&g.Vertices[lft], &g.Vertices[rt], 0)
		return
	}
	t, j := item%2, item/2 // 이항 연산의 종류와 자리
	if t != 0 {
		jj--
		mid := jj + 2
		build(llink[j], lft, mid)
		build(rlink[j], mid, rt)
	} else {
		build(llink[j], lft, rt)
		build(rlink[j], lft, rt)
	}
}

//line spgraph/spgraph.gw:59
func main() {
	var j, k int
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s SPformula foo.gb\n", os.Args[0])
		os.Exit(0)
	}

//line spgraph/spgraph.gw:83
	f := os.Args[1]
	stack := make([]int, len(f)) // 파싱에 쓰는 스택
	llink = make([]int, len(f)+1)
	rlink = make([]int, len(f)+1)
	for i := 0; i < len(f); i++ {
		switch f[i] {
		case '-':

//line spgraph/spgraph.gw:122
			stack[k] = 0
			k++

//line spgraph/spgraph.gw:91
		case 's', 'p':

//line spgraph/spgraph.gw:126
			if k < 2 {
				abort(f, i, "missing operand")
			}
			t := 0
			if f[i] == 's' {
				t = 1
				jj++
			}
			j++
			k--
			rlink[j] = stack[k]
			llink[j] = stack[k-1]
			stack[k-1] = 2*j + t

//line spgraph/spgraph.gw:93
		default:
			abort(f, i, "bad symbol")
		}
	}
	if k != 1 {
		abort(f, len(f), "disconnected graph")
	}

//line spgraph/spgraph.gw:66

//line spgraph/spgraph.gw:156
	g = gbgraph.NewGraph(int64(jj + 2))
	if len(f) > 152 {
		f = f[:152]
	}
	g.ID = "SP" + f
	for k = 0; k < int(g.N); k++ {
		g.Vertices[k].Name = fmt.Sprintf("v%d", k)
	}
	build(stack[0], 0, 1)

//line spgraph/spgraph.gw:67

//line spgraph/spgraph.gw:205
	k = 0
	if gbsave.SaveGraph(g, os.Args[2]) != nil {
		k = -2 // 원본의 |save_graph|가 파일을 열지 못할 때 돌려주는 값
	}
	if k != 0 {
		fmt.Printf("I had trouble saving in %s (anomalies %x)!\n",
			os.Args[2], uint32(k))
	} else {
		fmt.Printf("Graph %s saved successfully in %s.\n", g.ID, os.Args[2])
	}

//line spgraph/spgraph.gw:68
}
