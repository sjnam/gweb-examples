//line pairsums/pairsums.gw:32
package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
)

//line pairsums/pairsums.gw:74
type reader struct {
	data []byte // 표준 입력 전체
	pos  int    // 다음에 읽을 자리
}

//line pairsums/pairsums.gw:174
type line struct{ a, b int64 }

//line pairsums/pairsums.gw:220
type node struct {
	ln  line     // 이 마디의 중점에서 이기고 있는 직선
	kid [2]int32 // 왼쪽과 오른쪽 자식의 첨자, 없으면 $0$
}

type liChao struct {
	lo, hi int64  // 뿌리가 덮는 구간
	nd     []node // 마디들, |nd[0]|이 뿌리
}

//line pairsums/pairsums.gw:86
func (in *reader) next() int64 {

//line pairsums/pairsums.gw:94
	for in.pos < len(in.data) && isSpace(in.data[in.pos]) {
		in.pos++
	}
	if in.pos == len(in.data) {
		fmt.Fprintln(os.Stderr, "입력이 모자란다!")
		os.Exit(1)
	}

//line pairsums/pairsums.gw:88
	start := in.pos

//line pairsums/pairsums.gw:106
	neg := in.data[in.pos] == '-'
	if neg {
		in.pos++
	}
	var v int64
	d := 0 // 읽은 숫자의 개수
	for ; in.pos < len(in.data) && '0' <= in.data[in.pos] && in.data[in.pos] <= '9'; in.pos++ {
		v = v*10 + int64(in.data[in.pos]-'0')
		d++
	}
	if 0 < d && d <= 18 && (in.pos == len(in.data) || isSpace(in.data[in.pos])) {
		if neg {
			v = -v
		}
		return v
	}

//line pairsums/pairsums.gw:90

//line pairsums/pairsums.gw:127
	for in.pos < len(in.data) && !isSpace(in.data[in.pos]) {
		in.pos++
	}
	tok := string(in.data[start:in.pos])
	x, err := strconv.ParseInt(tok, 10, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "수가 아닌 낱말이 끼어 있다: %q\n", tok)
		os.Exit(1)
	}
	return x

//line pairsums/pairsums.gw:91
}

//line pairsums/pairsums.gw:142
func isSpace(c byte) bool {
	return c == ' ' || c == '\n' || c == '\t' || c == '\r' || c == '\v' || c == '\f'
}

//line pairsums/pairsums.gw:177
func (l line) at(x int64) int64 { return l.a*x + l.b }

//line pairsums/pairsums.gw:237
func (t *liChao) add(nw line) {
	k, lo, hi := int32(0), t.lo, t.hi
	for {
		cur := &t.nd[k]
		wl, wh := nw.at(lo) > cur.ln.at(lo), nw.at(hi) > cur.ln.at(hi)
		if wl == wh {
			if wl {
				cur.ln = nw
			}
			return
		}

//line pairsums/pairsums.gw:265
		m := (lo + hi) >> 1
		if nw.at(m) > cur.ln.at(m) {
			cur.ln, nw = nw, cur.ln
			wl = !wl
		}
		s := 1
		if wl {
			s, hi = 0, m
		} else {
			lo = m + 1
		}

//line pairsums/pairsums.gw:249
		if cur.kid[s] == 0 {
			t.nd = append(t.nd, node{ln: nw})
			t.nd[k].kid[s] = int32(len(t.nd) - 1)
			return
		}
		k = cur.kid[s]
	}
}

//line pairsums/pairsums.gw:282
func (t *liChao) query(x int64) int64 {
	k, lo, hi := int32(0), t.lo, t.hi
	best := t.nd[0].ln.at(x)
	for {
		m, s := (lo+hi)>>1, 0
		if x <= m {
			hi = m
		} else {
			s, lo = 1, m+1
		}
		if k = t.nd[k].kid[s]; k == 0 {
			return best
		}
		best = max(best, t.nd[k].ln.at(x))
	}
}

//line pairsums/pairsums.gw:45
func main() {

//line pairsums/pairsums.gw:59
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "입력을 읽다가 탈이 났다: %v\n", err)
		os.Exit(1)
	}
	in := reader{data: data}
	n := int(in.next())
	a := make([]int64, n)
	for i := range a {
		a[i] = in.next()
	}

//line pairsums/pairsums.gw:47

//line pairsums/pairsums.gw:304
	p := make([]int64, n+1)
	r := make([]int64, n+1)
	for k := 1; k <= n; k++ {
		p[k] = p[k-1] + a[k-1]
		r[k] = r[k-1] + a[k-1]*a[k-1]
	}

//line pairsums/pairsums.gw:48

//line pairsums/pairsums.gw:322
	lo, hi := p[0], p[0]
	for _, v := range p {
		lo = min(lo, v)
		hi = max(hi, v)
	}
	tree := &liChao{lo: lo, hi: hi, nd: []node{{ln: line{-2 * p[0], p[0]*p[0] + r[0]}}}}

//line pairsums/pairsums.gw:49

//line pairsums/pairsums.gw:334
	best := int64(math.MinInt64)
	for j := 1; j <= n; j++ {
		best = max(best, p[j]*p[j]-r[j]+tree.query(p[j]))
		if j < n {
			tree.add(line{-2 * p[j], p[j]*p[j] + r[j]})
		}
	}
	fmt.Println(best / 2)

//line pairsums/pairsums.gw:50
}
