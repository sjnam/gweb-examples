//line topswops/topswops.gw:78
package main

import (
	"flag"
	"fmt"
	"os"
)

//line topswops/topswops.gw:114
var n int

//line topswops/topswops.gw:219
type perm [16]byte

//line topswops/topswops.gw:220
var best = -1

//line topswops/topswops.gw:469
var score = []int{0, 0, 1, 2, 4, 7, 10, 16, 22, 30, 38, 51, 65, 80, 101, 113, 114}

//line topswops/topswops.gw:476
var (
	p, v, h, b, bb [16]int
	s              [16][16]int
	a              [16]int
	d, profile     [16]int

//line topswops/topswops.gw:481
)

//line topswops/topswops.gw:226
func search(l int, cur, used perm) {
	for k := 1; k < n; k++ {

//line topswops/topswops.gw:262
		switch {
		case cur[k] == 0:
			if used[k+1] != 0 {
				continue
			}
		case cur[k] != byte(k+1):
			continue
		}

//line topswops/topswops.gw:229

//line topswops/topswops.gw:298
		prev := cur
		for j := 1; j <= k; j++ {
			prev[j] = cur[k-j]
		}
		prev[0] = byte(k + 1)

		nextUsed := used
		nextUsed[k+1] = 1

//line topswops/topswops.gw:230

//line topswops/topswops.gw:310
		if l >= best {
			best = l

//line topswops/topswops.gw:325
			fmt.Printf("%d:", l+1)
			for j := range n {
				fmt.Printf(" %d", prev[j])
			}
			fmt.Println()

//line topswops/topswops.gw:313
		}
		search(l+1, prev, nextUsed)

//line topswops/topswops.gw:231
	}
}

//line topswops/topswops.gw:91
func main() {

//line topswops/topswops.gw:123
	fwd := flag.Bool("fwd", false, "앞으로 두며 탐색한다(주지 않으면 거꾸로 걷는다)")
	flag.IntVar(&n, "n", 0, "덱 크기(주지 않으면 거꾸로는 15, 앞으로는 16)")
	flag.Parse()
	maxN := 15
	if *fwd {
		maxN = 16
	}
	if n == 0 {
		n = maxN
	}
	if n < 2 || n > maxN {
		fmt.Fprintf(os.Stderr, "덱 크기는 2 이상 %d 이하라야 한다\n", maxN)
		os.Exit(2)
	}

//line topswops/topswops.gw:93
	if !*fwd {

//line topswops/topswops.gw:210
		var start perm
		start[0] = 1
		search(0, start, perm{})

//line topswops/topswops.gw:95
		return
	}

//line topswops/topswops.gw:404
	var j, k, l, t, c int

//line topswops/topswops.gw:502
	for k = 1; k < n; k++ {
		p[k-1] = k + 1
		a[k-1] = -k
	}
	p[n-1] = 1
	v[0] = 1
	h[1] = n
	profile[0] = 1
	l = 1
	s[l] = a
	j = n - 1

//line topswops/topswops.gw:407
advance:
	j--
tryit:

//line topswops/topswops.gw:533
	k = p[n-2-j]
	if k == -a[0] {
		goto infeas
	}
	t = h[l]
	c = d[l] + 1
	if k == t {
		for t = 1; a[t] == k-t; t++ {
		}
		if c+score[k-t] < score[n] {
			goto infeas
		}
	} else if c+score[t] < score[n] {
		goto infeas
	}
	v[l] = j
	p[n-2-j] = p[l-1]
	p[l-1] = k

//line topswops/topswops.gw:558
	for {
		a[0] = a[k-1]
		a[k-1] = k
		for j, k = 1, k-2; j < k; j, k = j+1, k-1 {
			t = a[j]
			a[j] = a[k]
			a[k] = t
		}
		k = a[0]
		if k <= 0 {
			break
		}
		c++
	}

//line topswops/topswops.gw:578
	profile[l]++
	if l == n-1 {
		if c >= score[n] {

//line topswops/topswops.gw:598
			score[n] = c
			fmt.Printf("%d:", c)
			for k = 1; k <= n; k++ {
				b[k-1] = -k
			}

//line topswops/topswops.gw:607
			for k = 1; k <= n; k++ {
				for b[0] > 0 {
					j = b[0]
					b[0] = b[j-1]
					b[j-1] = j
					c = 1
					j -= 2
					for ; c < j; c, j = c+1, j-1 {
						t = b[c]
						b[c] = b[j]
						b[j] = t
					}
				}
				bb[-b[0]-1] = p[k-1]
				b[0] = p[k-1]
			}

//line topswops/topswops.gw:627
			for k = 0; k < n; k++ {
				fmt.Printf(" %d", bb[k])
			}
			fmt.Printf(" -> 1")
			for k = 1; k < n; k++ {
				fmt.Printf(" %d", a[k])
			}
			fmt.Printf("\n")

//line topswops/topswops.gw:582
		}
		goto nextv
	}
	for t = h[l]; a[t-1] == t; t-- {
	}
	l++
	s[l] = a
	d[l] = c
	h[l] = t
	j = n - l
	goto advance

//line topswops/topswops.gw:413
infeas:
	if j != 0 {
		goto advance
	}
backup:
	l--
nextv:

//line topswops/topswops.gw:643
	if v[l] == 0 {
		t = p[l-1]
		p[l-1] = p[n-2]
		p[n-2] = t
		goto backup
	}
	if l != 0 {
		j = v[l] - 1
		t = p[l-1]
		p[l-1] = p[n-3-j]
		p[n-3-j] = t
		a = s[l]
		goto tryit
	}
	for k = range n {
		fmt.Printf("깊이 %2d: 노드 %9d개\n", k, profile[k])
	}

//line topswops/topswops.gw:98
}
