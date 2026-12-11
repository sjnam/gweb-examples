//line koda-ruskey/koda-ruskey.gw:64
package main

import (
	"fmt"
	"os"
)

//line koda-ruskey/koda-ruskey.gw:336
var (
	scope []int  // |scope[j]| is the smallest number among the descendants of |j|
	nn    int    // number of nodes in the forest
	bits  []byte // the current bit string; each cell is '0' or '1'
)

//line koda-ruskey/koda-ruskey.gw:489
type cnode struct {
	id     int           // the position of the bit this node is responsible for
	child  *cnode        // rightmost child
	sib    *cnode        // the sibling immediately to the left
	resume chan struct{} // the channel through which the caller wakes it
	result chan bool     // the channel through which the answer comes out
}

//line koda-ruskey/koda-ruskey.gw:713
type lnode struct {
	left, right int // neighbors in the forest, or in the fringe
	lchild      int // leftmost child; $-1$ if none
	focus       int // the shortcut that skips the red tape
}

//line koda-ruskey/koda-ruskey.gw:346
func emit() {
	fmt.Println(string(bits))
}

func die(format string, a ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", a...)
	os.Exit(1)
}

//line koda-ruskey/koda-ruskey.gw:501
func call(q *cnode) bool {
	if q == nil {
		return false
	}
	q.resume <- struct{}{}
	return <-q.result
}

//line koda-ruskey/koda-ruskey.gw:514
func (p *cnode) yield(v bool) {
	p.result <- v
	<-p.resume
}

//line koda-ruskey/koda-ruskey.gw:524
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

//line koda-ruskey/koda-ruskey.gw:75
func main() {

//line koda-ruskey/koda-ruskey.gw:290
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

//line koda-ruskey/koda-ruskey.gw:308
			if len(stack) == 0 {
				die("Extra right parenthesis in \"%s\"!", spec)
			}
			scope = append(scope, stack[len(stack)-1])
			stack = stack[:len(stack)-1]
			nn++

//line koda-ruskey/koda-ruskey.gw:301
		default:
			die("The forest spec should contain only parentheses, not %q!", ch)
		}
	}

//line koda-ruskey/koda-ruskey.gw:320
	if len(stack) > 0 {
		die("Missing right parenthesis in \"%s\"!", spec)
	}
	if nn == 0 {
		die("There's nothing to do with an empty forest!")
	}
	scope = append(scope, 0)
	bits = make([]byte, nn)
	for k := range bits {
		bits[k] = '0'
	}

//line koda-ruskey/koda-ruskey.gw:77
	fmt.Printf("Bitstrings generated from \"%s\":\n", spec)

//line koda-ruskey/koda-ruskey.gw:576
	c := make([]cnode, nn+1)

//line koda-ruskey/koda-ruskey.gw:557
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

//line koda-ruskey/koda-ruskey.gw:578
	for k := 0; k < nn; k++ {
		go c[k].run()
	}
	root := c[nn].child

//line koda-ruskey/koda-ruskey.gw:594
	emit()
	for call(root) {
		emit()
	}
	fmt.Println("... and now we generate them in reverse:")
	emit()
	for call(root) {
		emit()
	}

//line koda-ruskey/koda-ruskey.gw:79
	fmt.Printf("\nTrying again, looplessly:\n")

//line koda-ruskey/koda-ruskey.gw:724
	f := make([]lnode, nn+1)
	head := nn

//line koda-ruskey/koda-ruskey.gw:819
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

//line koda-ruskey/koda-ruskey.gw:841
	f[head].left = head - 1
	f[head-1].right = head
	f[head].right = f[head].lchild
	f[f[head].lchild].left = head
	for k := range bits {
		bits[k] = '0'
	}

//line koda-ruskey/koda-ruskey.gw:727
	reversing := false
	for {
		emit()

//line koda-ruskey/koda-ruskey.gw:749
		q := f[head].left
		p := f[q].focus
		f[q].focus = q

//line koda-ruskey/koda-ruskey.gw:731
		if p == head {

//line koda-ruskey/koda-ruskey.gw:807
			if reversing {
				break
			}
			fmt.Println("... and now we generate them in reverse:")
			reversing = true
			continue

//line koda-ruskey/koda-ruskey.gw:733
		}

//line koda-ruskey/koda-ruskey.gw:758
		if bits[p] == '0' {
			bits[p] = '1'

//line koda-ruskey/koda-ruskey.gw:772
			if f[p].lchild >= 0 {
				q = f[p].right
				f[q].left = p - 1
				f[p-1].right = q
				f[p].right = f[p].lchild
				f[f[p].lchild].left = p
			}

//line koda-ruskey/koda-ruskey.gw:761
		} else {
			bits[p] = '0'

//line koda-ruskey/koda-ruskey.gw:786
			if f[p].lchild >= 0 {
				q = f[p-1].right
				f[p].right = q
				f[q].left = p
			}

//line koda-ruskey/koda-ruskey.gw:764
		}

//line koda-ruskey/koda-ruskey.gw:735

//line koda-ruskey/koda-ruskey.gw:798
		f[p].focus = f[f[p].left].focus
		f[f[p].left].focus = f[p].left

//line koda-ruskey/koda-ruskey.gw:736
	}

//line koda-ruskey/koda-ruskey.gw:81
}
