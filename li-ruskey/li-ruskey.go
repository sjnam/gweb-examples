//line li-ruskey/li-ruskey.gw:129
package main

import (
	"fmt"
	"os"
	"strings"
)

//line li-ruskey/li-ruskey.gw:338
type info struct {
	id       int // name of the vertex this record refers to
	alfprime int // $\alpha'_{ka}$ or $\beta'_{kb}$
	del      int // $\delta_{ka}\bmod2$ or $\epsilon_{kb}\bmod2$
	sib      int // the element immediately to the left in the same set; $-1$ if none
	ref      int // the record of the same vertex one step closer to principal; $-1$ if none
}

//line li-ruskey/li-ruskey.gw:605
type cor struct {
	k              int           // the vertex this coroutine is responsible for
	childA, childB int           // rightmost elements of $A_k$ and $B_k$; $-1$ if none
	sib            int           // the sibling immediately to the left in the same set; $-1$ if none
	resume         chan struct{} // the channel through which the caller wakes it
	result         chan bool     // the channel through which the answer comes out
}

//line li-ruskey/li-ruskey.gw:923
type fnode struct {
	bit         int      // $0$ or $1$
	left, right int      // neighbors in the fringe
	fixup       []int    // instructions for fixing a stale |left|; |nil| if sound
	focus       int      // the shortcut that skips the red tape
	tau         [2][]int // lists of links changed by the transition strings
}

//line li-ruskey/li-ruskey.gw:1416
type fstackNode struct {
	vert int   // a vertex whose |left| link is stale
	ref  []int // the instructions for fixing that link
}

//line li-ruskey/li-ruskey.gw:275
var (
	spec    string // the graph spec from the command line
	n       int    // number of vertices; vertex names run from $0$ to |n|
	jj      []int  // |jj[k]| is $j_k$
	js      []int  // $0$ if $j_k\to k$, $1$ if $j_k\from k$
	verbose bool   // was \.{-v} given?
)

//line li-ruskey/li-ruskey.gw:373
var (
	inf  []info   // the elements of $A_k$ and $B_k$
	list [][2]int // |list[k][0]| heads $A_k$, |list[k][1]| heads $B_k$
	nn   []int    // $n_k$, the number of labelings of $G_k$
)

//line li-ruskey/li-ruskey.gw:659
var (
	co   []*cor // the coroutines; they share subscripts with the records |inf|
	root int    // subscript of the coroutine responsible for vertex $0$
)

//line li-ruskey/li-ruskey.gw:745
var fj [][2]int // the vertex that comes last in the entourages of $k_0$ and $k_1$

//line li-ruskey/li-ruskey.gw:936
var (
	vert []fnode // every node that can enter the fringe
	head int     // the fake node that makes the list circular; always |n+1|
	cur  int     // the left end of the list being built
)

//line li-ruskey/li-ruskey.gw:994
var (
	ab   []int // $A_k\cup B_k$ merged into preorder
	ct   []int // $0$ if an element of |ab| came from $A$, $1$ if from $B$
	curk int   // the vertex now being compiled
)

//line li-ruskey/li-ruskey.gw:1162
var rbuf string // the symbol used when printing $r_1$

//line li-ruskey/li-ruskey.gw:565
func (p *cor) run() {
	<-p.resume
	atEnd := vert[p.k].bit == 1
	for {

//line li-ruskey/li-ruskey.gw:578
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

//line li-ruskey/li-ruskey.gw:570
		atEnd = false

//line li-ruskey/li-ruskey.gw:591
		for call(p.childB) {
			p.yield(true)
		}
		vert[p.k].bit = 0
		p.yield(true)
		for call(p.childA) {
			p.yield(true)
		}
		p.yield(call(p.sib))

//line li-ruskey/li-ruskey.gw:572
	}
}

//line li-ruskey/li-ruskey.gw:614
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

//line li-ruskey/li-ruskey.gw:1003
func principal(l int) bool {
	return ab[l] >= 0 && jj[inf[ab[l]].id] == curk
}

//line li-ruskey/li-ruskey.gw:1058
func compile(k, s int) []int {
	out := []int{}
	l := 0
	for !principal(l) { // nonprincipal ones at the end can be ignored
		l++
	}

//line li-ruskey/li-ruskey.gw:1079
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

//line li-ruskey/li-ruskey.gw:1065

//line li-ruskey/li-ruskey.gw:1099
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

//line li-ruskey/li-ruskey.gw:1066
	for ab[l] >= 0 {

//line li-ruskey/li-ruskey.gw:1115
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

//line li-ruskey/li-ruskey.gw:1068
	}
	return append(out, -1)
}

//line li-ruskey/li-ruskey.gw:1141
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

//line li-ruskey/li-ruskey.gw:1250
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

//line li-ruskey/li-ruskey.gw:1276
func setbits(k int) {
	vert[k].bit = 1
	for i := list[k][0]; i >= 0; i = inf[i].sib {
		if jj[inf[i].id] == k {
			setbits(inf[i].id)
		}
	}
}

//line li-ruskey/li-ruskey.gw:1290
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

//line li-ruskey/li-ruskey.gw:1343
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

//line li-ruskey/li-ruskey.gw:141
func main() {

//line li-ruskey/li-ruskey.gw:213
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "-v" {
		verbose = true
		args = args[1:]
	}
	if len(args) != 1 {
		die("Usage: li-ruskey [-v] graphspec   (e.g., +0+1-2+1+0-5-0+7)")
	}
	spec = args[0]

//line li-ruskey/li-ruskey.gw:225
	jj, js = []int{0}, []int{0}
	stack := make([]int, len(spec)+2)
	l, c := 0, 0
	for k := 1; c < len(spec); k++ {

//line li-ruskey/li-ruskey.gw:240
		switch spec[c] {
		case '+':
			js = append(js, 0)
		case '-':
			js = append(js, 1)
		default:
			die("Parsing error: `%s' should start with + or -!", spec[c:])
		}
		c++

//line li-ruskey/li-ruskey.gw:230

//line li-ruskey/li-ruskey.gw:251
		j, start := 0, c
		for c < len(spec) && spec[c] >= '0' && spec[c] <= '9' {
			j = 10*j + int(spec[c]-'0')
			c++
		}
		if start == c {
			die("Parsing error: `%s' should have a number after the sign!", spec[start-1:])
		}
		if j >= k {
			die("Parsing error: `%d%s' should start with a number less than %d!", j, spec[c:], k)
		}

//line li-ruskey/li-ruskey.gw:231

//line li-ruskey/li-ruskey.gw:264
		for j < stack[l] {
			l--
		}
		if j != stack[l] {
			die("Parsing error: `%d%s' shouldn't start with a number between %d and %d!",
				j, spec[c:], stack[l], stack[l+1])
		}
		l++
		stack[l] = k

//line li-ruskey/li-ruskey.gw:232
		jj = append(jj, j)
		n = k
	}
	if n == 0 {
		die("There's nothing to do with a one-vertex graph!")
	}

//line li-ruskey/li-ruskey.gw:143

//line li-ruskey/li-ruskey.gw:355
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

//line li-ruskey/li-ruskey.gw:444
	nn = make([]int, n+1)
	for k := n; k >= 0; k-- {
		total := 0
		for s := 0; s <= 1; s++ {

//line li-ruskey/li-ruskey.gw:461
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

//line li-ruskey/li-ruskey.gw:449
			total += prod
		}
		nn[k] = total
	}

//line li-ruskey/li-ruskey.gw:733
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

//line li-ruskey/li-ruskey.gw:956
	head = n + 1
	vert = make([]fnode, n+2)

//line li-ruskey/li-ruskey.gw:962
	for k := 0; k <= n; k++ {
		curk = k

//line li-ruskey/li-ruskey.gw:977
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

//line li-ruskey/li-ruskey.gw:1358
			var b strings.Builder
			fmt.Fprintf(&b, "Union%d: (", k)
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

//line li-ruskey/li-ruskey.gw:991
		}

//line li-ruskey/li-ruskey.gw:965
		if len(ab) == 1 { // only the sentinel: both are empty
			continue
		}
		vert[k].tau[1] = compile(k, 1)
		vert[k].tau[0] = compile(k, 0)

//line li-ruskey/li-ruskey.gw:1012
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

//line li-ruskey/li-ruskey.gw:971
	}

//line li-ruskey/li-ruskey.gw:1322
	if verbose {
		for k := 0; k <= n; k++ {

//line li-ruskey/li-ruskey.gw:1330
			fmt.Printf("Info for vertex %d: A =%s, B =%s\n", k, idlist(k, 0), idlist(k, 1))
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

//line li-ruskey/li-ruskey.gw:1325
		}
		fmt.Printf("(Altogether %d solutions.)\n", nn[0])
	}

//line li-ruskey/li-ruskey.gw:144
	fmt.Printf("Labelings generated from \"%s\":\n", spec)

//line li-ruskey/li-ruskey.gw:1305
	for k := 0; k <= n+1; k++ {
		vert[k].focus = k
		vert[k].bit = 0
		vert[k].fixup = nil
	}
	cur = head
	entourage(0, 0)
	vert[cur].left = head
	vert[head].right = cur

//line li-ruskey/li-ruskey.gw:631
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

//line li-ruskey/li-ruskey.gw:648
	emit()
	for call(root) {
		emit()
	}
	fmt.Println("... and now we generate in reverse:")
	emit()
	for call(root) {
		emit()
	}

//line li-ruskey/li-ruskey.gw:146
	fmt.Printf("\nTrying again, looplessly:\n")

//line li-ruskey/li-ruskey.gw:1305
	for k := 0; k <= n+1; k++ {
		vert[k].focus = k
		vert[k].bit = 0
		vert[k].fixup = nil
	}
	cur = head
	entourage(0, 0)
	vert[cur].left = head
	vert[head].right = cur

//line li-ruskey/li-ruskey.gw:1171
	reversing := false
	for {

//line li-ruskey/li-ruskey.gw:1243
		fmt.Print(bitstring())
		if verbose {

//line li-ruskey/li-ruskey.gw:1377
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

//line li-ruskey/li-ruskey.gw:1398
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

//line li-ruskey/li-ruskey.gw:1389
				if q == p {
					p = vert[r].focus
				}
				q = r
			}

//line li-ruskey/li-ruskey.gw:1246
		}
		fmt.Println()

//line li-ruskey/li-ruskey.gw:1174

//line li-ruskey/li-ruskey.gw:1189
		q := vert[head].left
		p := vert[q].focus
		vert[q].focus = q

//line li-ruskey/li-ruskey.gw:1175
		if p == head {

//line li-ruskey/li-ruskey.gw:1235
			if reversing {
				break
			}
			fmt.Println("... and now we generate in reverse:")
			reversing = true
			continue

//line li-ruskey/li-ruskey.gw:1177
		}
		if vert[p].fixup != nil {

//line li-ruskey/li-ruskey.gw:1213
			q = vert[p].fixup[0]
			r := vert[p].fixup[1]
			vert[p].left = q
			vert[q].right = p
			if r >= 0 {
				vert[r].fixup = vert[p].fixup[2:]
			}
			vert[p].fixup = nil

//line li-ruskey/li-ruskey.gw:1180
		}

//line li-ruskey/li-ruskey.gw:1198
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

//line li-ruskey/li-ruskey.gw:1182

//line li-ruskey/li-ruskey.gw:1226
		q = vert[p].left
		vert[p].focus = vert[q].focus
		vert[q].focus = q

//line li-ruskey/li-ruskey.gw:1183
	}

//line li-ruskey/li-ruskey.gw:148
}
