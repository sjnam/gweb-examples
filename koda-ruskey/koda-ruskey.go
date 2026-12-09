//line koda-ruskey/koda-ruskey.gw:55
package main

import (
	"fmt"
	"os"
)

//line koda-ruskey/koda-ruskey.gw:300
var (
	scope []int  // |scope[j]|는 |j|의 자손 가운데 가장 작은 번호
	nn    int    // 숲의 노드 수
	bits  []byte // 지금의 비트열. 각 칸은 '0' 아니면 '1'
)

//line koda-ruskey/koda-ruskey.gw:436
type cnode struct {
	id     int           // 이 노드가 맡은 비트의 자리
	child  *cnode        // 맨 오른쪽 자식
	sib    *cnode        // 바로 왼쪽 형제
	resume chan struct{} // 부르는 쪽이 깨우는 통로
	result chan bool     // 대답이 나오는 통로
}

//line koda-ruskey/koda-ruskey.gw:642
type lnode struct {
	left, right int // 숲에서의, 또는 프린지에서의 이웃
	lchild      int // 맨 왼쪽 자식. 없으면 $-1$
	focus       int // 잔심부름을 건너뛰는 지름길
}

//line koda-ruskey/koda-ruskey.gw:309
func emit() {
	fmt.Println(string(bits))
}

func die(format string, a ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", a...)
	os.Exit(1)
}

//line koda-ruskey/koda-ruskey.gw:448
func call(q *cnode) bool {
	if q == nil {
		return false
	}
	q.resume <- struct{}{}
	return <-q.result
}

//line koda-ruskey/koda-ruskey.gw:460
func (p *cnode) yield(v bool) {
	p.result <- v
	<-p.resume
}

//line koda-ruskey/koda-ruskey.gw:470
func (p *cnode) run() {
	<-p.resume
	for {
		bits[p.id] = '1'
		p.yield(true)
		for call(p.child) {
			p.yield(true)
		}
		p.yield(call(p.sib))
		for call(p.child) {
			p.yield(true)
		}
		bits[p.id] = '0'
		p.yield(true)
		p.yield(call(p.sib))
	}
}

//line koda-ruskey/koda-ruskey.gw:66
func main() {

//line koda-ruskey/koda-ruskey.gw:256
	spec := "((())(()()))"
	if len(os.Args) > 1 {
		spec = os.Args[1]
	}
	var stack []int
	for _, ch := range spec {
		switch ch {
		case '(':
			stack = append(stack, nn)
		case ')':

//line koda-ruskey/koda-ruskey.gw:274
			if len(stack) == 0 {
				die("%s: 닫는 괄호가 남습니다", spec)
			}
			scope = append(scope, stack[len(stack)-1])
			stack = stack[:len(stack)-1]
			nn++

//line koda-ruskey/koda-ruskey.gw:267
		default:
			die("숲은 괄호로만 적어야 하는데 %q가 있습니다", ch)
		}
	}

//line koda-ruskey/koda-ruskey.gw:285
	if len(stack) > 0 {
		die("%s: 여는 괄호가 남습니다", spec)
	}
	if nn == 0 {
		die("빈 숲으로는 할 일이 없습니다")
	}
	scope = append(scope, 0)
	bits = make([]byte, nn)
	for k := range bits {
		bits[k] = '0'
	}

//line koda-ruskey/koda-ruskey.gw:68
	fmt.Printf("%s에서 나오는 비트열:\n", spec)

//line koda-ruskey/koda-ruskey.gw:518
	c := make([]cnode, nn+1)

//line koda-ruskey/koda-ruskey.gw:501
	for k := 0; k <= nn; k++ {
		c[k].id = k
		c[k].resume = make(chan struct{})
		c[k].result = make(chan bool)
		if scope[k] < k {
			c[k].child = &c[k-1]
			for j := k - 1; scope[j] > scope[k]; j = scope[j] - 1 {
				c[j].sib = &c[scope[j]-1]
			}
		}
	}

//line koda-ruskey/koda-ruskey.gw:520
	for k := 0; k < nn; k++ {
		go c[k].run()
	}
	root := c[nn].child

//line koda-ruskey/koda-ruskey.gw:533
	emit()
	for call(root) {
		emit()
	}
	fmt.Println("... 여기서 되돌아 거꾸로 만든다:")
	emit()
	for call(root) {
		emit()
	}

//line koda-ruskey/koda-ruskey.gw:70
	fmt.Printf("\n이번에는 고리 없이 다시:\n")

//line koda-ruskey/koda-ruskey.gw:652
	f := make([]lnode, nn+1)
	head := nn

//line koda-ruskey/koda-ruskey.gw:742
	for k := 0; k <= nn; k++ {
		f[k].focus = k
		f[k].lchild = -1
	}
	for k := 0; k <= nn; k++ {
		if scope[k] < k {
			j := k - 1
			for ; scope[j] > scope[k]; j = scope[j] - 1 {
				f[j].left = scope[j] - 1
				f[scope[j]-1].right = j
			}
			f[k].lchild = j
		}
	}

//line koda-ruskey/koda-ruskey.gw:763
	f[head].left = head - 1
	f[head-1].right = head
	f[head].right = f[head].lchild
	f[f[head].lchild].left = head
	for k := range bits {
		bits[k] = '0'
	}

//line koda-ruskey/koda-ruskey.gw:655
	reversing := false
	for {
		emit()

//line koda-ruskey/koda-ruskey.gw:676
		q := f[head].left
		p := f[q].focus
		f[q].focus = q

//line koda-ruskey/koda-ruskey.gw:659
		if p == head {

//line koda-ruskey/koda-ruskey.gw:731
			if reversing {
				break
			}
			fmt.Println("... 여기서 되돌아 거꾸로 만든다:")
			reversing = true
			continue

//line koda-ruskey/koda-ruskey.gw:661
		}

//line koda-ruskey/koda-ruskey.gw:685
		if bits[p] == '0' {
			bits[p] = '1'

//line koda-ruskey/koda-ruskey.gw:698
			if f[p].lchild >= 0 {
				q = f[p].right
				f[q].left = p - 1
				f[p-1].right = q
				f[p].right = f[p].lchild
				f[f[p].lchild].left = p
			}

//line koda-ruskey/koda-ruskey.gw:688
		} else {
			bits[p] = '0'

//line koda-ruskey/koda-ruskey.gw:711
			if f[p].lchild >= 0 {
				q = f[p-1].right
				f[p].right = q
				f[q].left = p
			}

//line koda-ruskey/koda-ruskey.gw:691
		}

//line koda-ruskey/koda-ruskey.gw:663

//line koda-ruskey/koda-ruskey.gw:723
		f[p].focus = f[f[p].left].focus
		f[f[p].left].focus = f[p].left

//line koda-ruskey/koda-ruskey.gw:664
	}

//line koda-ruskey/koda-ruskey.gw:72
}
