//line li-ruskey/li-ruskey.gw:124
package main

import (
	"fmt"
	"os"
	"strings"
)

//line li-ruskey/li-ruskey.gw:320
type info struct {
	id       int // 이 기록이 가리키는 정점 이름
	alfprime int // $\alpha'_{ka}$ 또는 $\beta'_{kb}$
	del      int // $\delta_{ka}\bmod2$ 또는 $\epsilon_{kb}\bmod2$
	sib      int // 같은 집합에서 바로 왼쪽 원소. 없으면 $-1$
	ref      int // 한 칸 더 으뜸 쪽에 있는 같은 정점의 기록. 없으면 $-1$
}

//line li-ruskey/li-ruskey.gw:566
type cor struct {
	k              int           // 이 코루틴이 맡은 정점
	childA, childB int           // $A_k$와 $B_k$의 맨 오른쪽 원소. 없으면 $-1$
	sib            int           // 같은 집합에서 바로 왼쪽 형제. 없으면 $-1$
	resume         chan struct{} // 부르는 쪽이 깨우는 통로
	result         chan bool     // 대답이 나오는 통로
}

//line li-ruskey/li-ruskey.gw:864
type fnode struct {
	bit         int      // $0$ 또는 $1$
	left, right int      // 프린지에서의 이웃
	fixup       []int    // 낡은 |left|를 고칠 지시. 성하면 |nil|
	focus       int      // 잔심부름을 건너뛰는 지름길
	tau         [2][]int // 전이 문자열이 바꿀 링크들의 목록
}

//line li-ruskey/li-ruskey.gw:1331
type fstackNode struct {
	vert int   // |left| 링크가 낡은 정점
	ref  []int // 그 링크를 고칠 지시
}

//line li-ruskey/li-ruskey.gw:263
var (
	spec    string // 명령줄에서 받은 그래프 명세
	n       int    // 정점 수. 정점 이름은 $0$부터 |n|까지
	jj      []int  // |jj[k]|는 $j_k$
	js      []int  // $j_k\to k$면 $0$, $j_k\from k$면 $1$
	verbose bool   // \.{-v}가 붙었는가
)

//line li-ruskey/li-ruskey.gw:354
var (
	inf  []info   // $A_k$와 $B_k$의 원소들
	list [][2]int // |list[k][0]|은 $A_k$, |list[k][1]|은 $B_k$의 머리
	nn   []int    // $n_k$, 곧 $G_k$의 라벨링 수
)

//line li-ruskey/li-ruskey.gw:619
var (
	co   []*cor // 코루틴들. 기록 |inf|와 첨자를 나란히 쓴다
	root int    // 정점 $0$을 맡은 코루틴의 첨자
)

//line li-ruskey/li-ruskey.gw:700
var fj [][2]int // $k_0$, $k_1$의 딸림무리에서 맨 끝에 오는 정점

//line li-ruskey/li-ruskey.gw:876
var (
	vert []fnode // 프린지에 들어올 수 있는 노드 전부
	head int     // 목록을 순환시키는 가짜 노드. 언제나 |n+1|
	cur  int     // 만드는 중인 목록의 왼쪽 끝
)

//line li-ruskey/li-ruskey.gw:933
var (
	ab   []int // $A_k\cup B_k$를 전위 순서로 합친 것
	ct   []int // |ab|의 원소가 $A$에서 왔으면 $0$, $B$에서 왔으면 $1$
	curk int   // 지금 컴파일하고 있는 정점
)

//line li-ruskey/li-ruskey.gw:1087
var rbuf string // $r_1$을 찍을 때 쓸 기호

//line li-ruskey/li-ruskey.gw:527
func (p *cor) run() {
	<-p.resume
	atEnd := vert[p.k].bit == 1
	for {

//line li-ruskey/li-ruskey.gw:540
		if !atEnd {
			for call(p.childA) {
				p.yield(true)
			}
			vert[p.k].bit = 1
			p.yield(true)
			for call(p.childB) {
				p.yield(true)
			}
			p.yield(call(p.sib))
		}

//line li-ruskey/li-ruskey.gw:532
		atEnd = false

//line li-ruskey/li-ruskey.gw:553
		for call(p.childB) {
			p.yield(true)
		}
		vert[p.k].bit = 0
		p.yield(true)
		for call(p.childA) {
			p.yield(true)
		}
		p.yield(call(p.sib))

//line li-ruskey/li-ruskey.gw:534
	}
}

//line li-ruskey/li-ruskey.gw:575
func call(q int) bool {
	if q < 0 {
		return false
	}
	co[q].resume <- struct{}{}
	return <-co[q].result
}

func (p *cor) yield(v bool) {
	p.result <- v
	<-p.resume
}

//line li-ruskey/li-ruskey.gw:941
func principal(l int) bool {
	return ab[l] >= 0 && jj[inf[ab[l]].id] == curk
}

//line li-ruskey/li-ruskey.gw:988
func compile(k, s int) []int {
	out := []int{}
	l := 0
	for !principal(l) { // 끝에 붙은 으뜸 아닌 것들은 무시해도 된다
		l++
	}

//line li-ruskey/li-ruskey.gw:1007
	if ct[l] == s {
		j := l + 1
		for ab[j] >= 0 && ct[j] == s {
			j++
		}
		if ab[j] >= 0 {
			out = append(out, fj[inf[ab[j]].id][inf[ab[j]].alfprime])
			rbuf = fmt.Sprintf("%dr+", inf[ab[j]].id)
		} else {
			out = append(out, k)
			rbuf = fmt.Sprintf("%d+", k)
		}
	} else {
		out = append(out, inf[ab[l]].id)
		rbuf = fmt.Sprintf("%d+", inf[ab[l]].id)
	}

//line li-ruskey/li-ruskey.gw:995

//line li-ruskey/li-ruskey.gw:1026
	for ab[l] >= 0 && ct[l] != s && principal(l) {
		l++
	}
	out = append(out, endpoint(l, k))
	if verbose {
		fmt.Printf(" %s:%s", symbol(l, k), rbuf)
		if ab[l] < 0 {
			fmt.Println()
		}
	}

//line li-ruskey/li-ruskey.gw:996
	for ab[l] >= 0 {

//line li-ruskey/li-ruskey.gw:1041
		if principal(l) {
			for l++; ab[l] >= 0 && ct[l] == s && principal(l); l++ {
			}
		} else {
			for l++; !principal(l); l++ {
			}
		}
		rj := inf[ab[l-1]].id
		out = append(out, rj)
		if ab[l] >= 0 && ct[l] != s && principal(l) {
			for l++; ab[l] >= 0 && ct[l] != s && principal(l); l++ {
			}
		}
		out = append(out, endpoint(l, k))
		if verbose {
			fmt.Printf(" %s:%d", symbol(l, k), rj)
			if ab[l] < 0 {
				fmt.Println()
			}
		}

//line li-ruskey/li-ruskey.gw:998
	}
	return append(out, -1)
}

//line li-ruskey/li-ruskey.gw:1066
func endpoint(l, k int) int {
	if ab[l] < 0 {
		return k
	}
	if principal(l) {
		return inf[ab[l]].id
	}
	return fj[inf[ab[l]].id][inf[ab[l]].alfprime]
}

func symbol(l, k int) string {
	if ab[l] < 0 {
		return fmt.Sprint(k)
	}
	if principal(l) {
		return fmt.Sprint(inf[ab[l]].id)
	}
	return fmt.Sprintf("%dr", inf[ab[l]].id)
}

//line li-ruskey/li-ruskey.gw:1170
func bitstring() string {
	b := make([]byte, n+1)
	for k := 0; k <= n; k++ {
		b[k] = byte('0' + vert[k].bit)
	}
	return string(b)
}

func emit() {
	fmt.Println(bitstring())
}

func die(format string, a ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", a...)
	os.Exit(1)
}

//line li-ruskey/li-ruskey.gw:1196
func setbits(k int) {
	vert[k].bit = 1
	for i := list[k][0]; i >= 0; i = inf[i].sib {
		if jj[inf[i].id] == k {
			setbits(inf[i].id)
		}
	}
}

//line li-ruskey/li-ruskey.gw:1209
func entourage(k, t int) {
	if t == 1 {
		setbits(k)
	}
	for i := list[k][t]; i >= 0; i = inf[i].sib {
		entourage(inf[i].id, inf[i].alfprime^inf[i].del)
	}
	vert[cur].left = k
	vert[k].right = cur
	cur = k
}

//line li-ruskey/li-ruskey.gw:1260
func idlist(k, s int) string {
	var b strings.Builder
	for i := list[k][s]; i >= 0; i = inf[i].sib {
		fmt.Fprintf(&b, " %d", inf[i].id)
	}
	if b.Len() == 0 {
		return " ()"
	}
	return b.String()
}

//line li-ruskey/li-ruskey.gw:136
func main() {

//line li-ruskey/li-ruskey.gw:201
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "-v" {
		verbose = true
		args = args[1:]
	}
	if len(args) != 1 {
		die("쓰는 법: li-ruskey [-v] 그래프명세   (보기: +0+1-2+1+0-5-0+7)")
	}
	spec = args[0]

//line li-ruskey/li-ruskey.gw:213
	jj, js = []int{0}, []int{0}
	stack := make([]int, len(spec)+2)
	l, c := 0, 0
	for k := 1; c < len(spec); k++ {

//line li-ruskey/li-ruskey.gw:228
		switch spec[c] {
		case '+':
			js = append(js, 0)
		case '-':
			js = append(js, 1)
		default:
			die("`%s'는 + 나 - 로 시작해야 합니다", spec[c:])
		}
		c++

//line li-ruskey/li-ruskey.gw:218

//line li-ruskey/li-ruskey.gw:239
		j, start := 0, c
		for c < len(spec) && spec[c] >= '0' && spec[c] <= '9' {
			j = 10*j + int(spec[c]-'0')
			c++
		}
		if start == c {
			die("`%s': 부호 뒤에는 수가 와야 합니다", spec[start-1:])
		}
		if j >= k {
			die("`%d%s'는 %d보다 작은 수로 시작해야 합니다", j, spec[c:], k)
		}

//line li-ruskey/li-ruskey.gw:219

//line li-ruskey/li-ruskey.gw:252
		for j < stack[l] {
			l--
		}
		if j != stack[l] {
			die("`%d%s'는 %d보다 크고 %d보다 작은 수로 시작하면 안 됩니다",
				j, spec[c:], stack[l], stack[l+1])
		}
		l++
		stack[l] = k

//line li-ruskey/li-ruskey.gw:220
		jj = append(jj, j)
		n = k
	}
	if n == 0 {
		die("정점이 하나뿐인 그래프로는 할 일이 없습니다")
	}

//line li-ruskey/li-ruskey.gw:138

//line li-ruskey/li-ruskey.gw:336
	list = make([][2]int, n+2)
	for k := range list {
		list[k][0], list[k][1] = -1, -1
	}
	for k := 1; k <= n; k++ {
		j, ii := jj[k], -1
		for {
			me := len(inf)
			inf = append(inf, info{id: k, ref: ii, sib: list[j][js[k]]})
			list[j][js[k]] = me
			if j == 0 || js[j] == js[k] {
				break
			}
			ii, j = me, jj[j]
		}
	}

//line li-ruskey/li-ruskey.gw:419
	nn = make([]int, n+1)
	for k := n; k >= 0; k-- {
		total := 0
		for s := 0; s <= 1; s++ {

//line li-ruskey/li-ruskey.gw:434
			prod, even := 1, -1
			for i := list[k][s]; i >= 0; i = inf[i].sib {
				inf[i].del = 1
				if nn[inf[i].id]%2 == 0 {
					even = i
				}
				if inf[i].ref >= 0 {
					r := inf[i].ref
					inf[i].alfprime = inf[r].alfprime ^ inf[r].del
				} else {
					inf[i].alfprime = 1 - s
				}
				prod *= nn[inf[i].id]
			}
			for i := list[k][s]; even >= 0; i = inf[i].sib {
				if i == even {
					even = -1
				} else {
					inf[i].del = 0
				}
			}

//line li-ruskey/li-ruskey.gw:424
			total += prod
		}
		nn[k] = total
	}

//line li-ruskey/li-ruskey.gw:688
	fj = make([][2]int, n+2)
	for k := n; k >= 0; k-- {
		for t := 0; t <= 1; t++ {
			if i := list[k][t]; i >= 0 {
				fj[k][t] = fj[inf[i].id][inf[i].alfprime^inf[i].del]
			} else {
				fj[k][t] = k
			}
		}
	}

//line li-ruskey/li-ruskey.gw:895
	head = n + 1
	vert = make([]fnode, n+2)

//line li-ruskey/li-ruskey.gw:901
	for k := 0; k <= n; k++ {
		curk = k

//line li-ruskey/li-ruskey.gw:916
		ab, ct = ab[:0], ct[:0]
		i, ii := list[k][0], list[k][1]
		for i >= 0 || ii >= 0 {
			if ii < 0 || (i >= 0 && inf[i].id > inf[ii].id) {
				ab, ct = append(ab, i), append(ct, 0)
				i = inf[i].sib
			} else {
				ab, ct = append(ab, ii), append(ct, 1)
				ii = inf[ii].sib
			}
		}
		ab = append(ab, -1)
		if verbose && len(ab) > 1 {

//line li-ruskey/li-ruskey.gw:1274
			var b strings.Builder
			fmt.Fprintf(&b, "합집합%d: (", k)
			for j := len(ab) - 2; ; {
				fmt.Fprintf(&b, "%c%d", 'a'+ct[j], inf[ab[j]].id)
				if j == 0 {
					break
				}
				j--
				if principal(j) {
					b.WriteString(")(")
				}
			}
			fmt.Println(b.String() + ")")

//line li-ruskey/li-ruskey.gw:930
		}

//line li-ruskey/li-ruskey.gw:904
		if len(ab) == 1 { // 보초뿐, 곧 둘 다 비었다
			continue
		}
		vert[k].tau[1] = compile(k, 1)
		vert[k].tau[0] = compile(k, 0)

//line li-ruskey/li-ruskey.gw:949
		prev := -1
		for l := 0; ab[l] >= 0; l++ {
			if principal(l) {
				q := inf[ab[l]].id
				if prev >= 0 {
					vert[q].right = prev
					vert[prev].left = q
				}
				prev = q
			}
		}

//line li-ruskey/li-ruskey.gw:910
	}

//line li-ruskey/li-ruskey.gw:1239
	if verbose {
		for k := 0; k <= n; k++ {

//line li-ruskey/li-ruskey.gw:1247
			fmt.Printf("정점 %d: A =%s, B =%s\n", k, idlist(k, 0), idlist(k, 1))
			for s := 0; s <= 1; s++ {
				name := "alf"
				if s == 1 {
					name = "bet"
				}
				for i := list[k][s]; i >= 0; i = inf[i].sib {
					fmt.Printf("  %s%d=%d, %s%d'=%d\n", name, inf[i].id,
						inf[i].alfprime^inf[i].del, name, inf[i].id, inf[i].alfprime)
				}
			}

//line li-ruskey/li-ruskey.gw:1242
		}
		fmt.Printf("(모두 %d가지.)\n", nn[0])
	}

//line li-ruskey/li-ruskey.gw:139
	fmt.Printf("%s에서 나오는 라벨링:\n", spec)

//line li-ruskey/li-ruskey.gw:1223
	for k := 0; k <= n+1; k++ {
		vert[k].focus = k
		vert[k].bit = 0
		vert[k].fixup = nil
	}
	cur = head
	entourage(0, 0)
	vert[cur].left = head
	vert[head].right = cur

//line li-ruskey/li-ruskey.gw:592
	root = len(inf)
	inf = append(inf, info{id: 0, sib: -1, ref: -1})
	co = make([]*cor, len(inf))
	for i := range inf {
		k := inf[i].id
		co[i] = &cor{k: k, childA: list[k][0], childB: list[k][1], sib: inf[i].sib,
			resume: make(chan struct{}), result: make(chan bool)}
	}
	for i := range co {
		go co[i].run()
	}

//line li-ruskey/li-ruskey.gw:608
	emit()
	for call(root) {
		emit()
	}
	fmt.Println("... 여기서 되돌아 거꾸로 만든다:")
	emit()
	for call(root) {
		emit()
	}

//line li-ruskey/li-ruskey.gw:141
	fmt.Printf("\n이번에는 고리 없이 다시:\n")

//line li-ruskey/li-ruskey.gw:1223
	for k := 0; k <= n+1; k++ {
		vert[k].focus = k
		vert[k].bit = 0
		vert[k].fixup = nil
	}
	cur = head
	entourage(0, 0)
	vert[cur].left = head
	vert[head].right = cur

//line li-ruskey/li-ruskey.gw:1095
	reversing := false
	for {

//line li-ruskey/li-ruskey.gw:1163
		fmt.Print(bitstring())
		if verbose {

//line li-ruskey/li-ruskey.gw:1292
			stack := []fstackNode{{vert: -1}}
			l := 0
			q := vert[head].left
			p := vert[q].focus
			for q != head {
				if q == p {
					fmt.Printf(" %d_%d", q, vert[q].bit)
				} else {
					fmt.Printf(" (%d_%d)", q, vert[q].bit)
				}
				var r int

//line li-ruskey/li-ruskey.gw:1313
				if vert[q].fixup != nil {
					l++
					stack = append(stack[:l], fstackNode{vert: q, ref: vert[q].fixup})
				}
				if q == stack[l].vert {
					fmt.Print("!")
					r = stack[l].ref[0]
					if stack[l].ref[1] >= 0 {
						stack[l].vert = stack[l].ref[1]
						stack[l].ref = stack[l].ref[2:]
					} else {
						l--
					}
				} else {
					r = vert[q].left
				}

//line li-ruskey/li-ruskey.gw:1304
				if q == p {
					p = vert[r].focus
				}
				q = r
			}

//line li-ruskey/li-ruskey.gw:1166
		}
		fmt.Println()

//line li-ruskey/li-ruskey.gw:1098

//line li-ruskey/li-ruskey.gw:1112
		q := vert[head].left
		p := vert[q].focus
		vert[q].focus = q

//line li-ruskey/li-ruskey.gw:1099
		if p == head {

//line li-ruskey/li-ruskey.gw:1155
			if reversing {
				break
			}
			fmt.Println("... 여기서 되돌아 거꾸로 만든다:")
			reversing = true
			continue

//line li-ruskey/li-ruskey.gw:1101
		}
		if vert[p].fixup != nil {

//line li-ruskey/li-ruskey.gw:1134
			q = vert[p].fixup[0]
			r := vert[p].fixup[1]
			vert[p].left = q
			vert[q].right = p
			if r >= 0 {
				vert[r].fixup = vert[p].fixup[2:]
			}
			vert[p].fixup = nil

//line li-ruskey/li-ruskey.gw:1104
		}

//line li-ruskey/li-ruskey.gw:1120
		s := 1 - vert[p].bit
		vert[p].bit = s
		if t := vert[p].tau[s]; len(t) > 0 {
			q = vert[t[0]].right
			vert[q].left = t[1]
			vert[t[1]].right = q
			if t[2] >= 0 {
				vert[t[2]].fixup = t[3:]
			}
		}

//line li-ruskey/li-ruskey.gw:1106

//line li-ruskey/li-ruskey.gw:1147
		q = vert[p].left
		vert[p].focus = vert[q].focus
		vert[q].focus = q

//line li-ruskey/li-ruskey.gw:1107
	}

//line li-ruskey/li-ruskey.gw:143
}
