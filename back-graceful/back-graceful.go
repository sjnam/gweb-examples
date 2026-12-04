//line back-graceful/back-graceful.gw:49
package main

import (
	"fmt"
	"math/bits"
	"os"
	"strings"

	"github.com/sjnam/go-sgb/gbgraph"
	"github.com/sjnam/go-sgb/gbsave"
)

const (
	maxn = 64 // 꼭짓점은 많아야 이만큼
	maxm = 63 // 변은 많아야 이만큼
)

//line back-graceful/back-graceful.gw:158
const vbose = false // 일하는 모습을 보려면 참으로 둔다

var (
	label         int        // 인자에서 읽은 이름표
	prespec       [maxn]int  // 미리 준 이름표
	verttoprespec [maxn]bool // 이 꼭짓점은 미리 정해졌나?
	prespecptr    int        // 몇 개를 미리 주었나?
)

//line back-graceful/back-graceful.gw:203
var (
	deg       [maxn]int       // |v|의 이웃은 몇인가?
	edges     [maxn][maxm]int // 그 이웃들
	verttolab [maxn]int       // |v|의 이름표는 무엇인가?
	vertunlab [maxn]int       // 이름표 없는 이웃이 몇인가?
	labtovert [maxm + 1]int   // 이름표가 |l|인 꼭짓점은?
	labunlab  [maxm + 1]int   // 그 꼭짓점의 이름표 없는 이웃은 몇인가?
	vlist     [maxn]int       // 모든 꼭짓점의 순열
	ilist     [maxn]int       // 그 순열의 역
)

//line back-graceful/back-graceful.gw:543
var (
	count  int64                  // 지금까지 찾은 해의 수
	nodes  int64                  // 지금까지 탐색 나무의 노드 수
	target [maxn]int              // 수준마다 만들려는 변
	move   [maxn][maxn * maxm]int // 수준마다 해 볼 것들
	x      [maxn]int              // 수준마다 지금 해 보는 이동
	moves  [maxn]int              // 디버깅과 자세한 추적에만 쓴다
)

//line back-graceful/back-graceful.gw:152
func readLabel(s string) bool {
	_, err := fmt.Sscanf(s, "%d", &label)
	return err == nil
}

//line back-graceful/back-graceful.gw:462
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

//line back-graceful/back-graceful.gw:69
func main() {
	var i, j, k, l, m, n, p, q, r, t, vv, ll, carry int
	var forced bool
	var ebits, rebits, vbits, del, bad uint64
	var g *gbgraph.Graph

//line back-graceful/back-graceful.gw:80
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "사용법: %s foo.gb [VERTEX=label...]\n", os.Args[0])
		os.Exit(-1)
	}
	var err error
	if g, err = gbsave.RestoreGraph(os.Args[1]); err != nil {
		fmt.Fprintf(os.Stderr, "그래프 %s를 되살릴 수 없다: %v!\n", os.Args[1], err)
		os.Exit(-2)
	}
	m, n = int(g.M)/2, int(g.N)
	if m > maxm {
		fmt.Fprintf(os.Stderr, "미안하지만 지금은 m<=%d여야 한다!\n", maxm)
		os.Exit(-3)
	}
	if n > maxn {
		fmt.Fprintf(os.Stderr, "미안하지만 지금은 n<=%d여야 한다!\n", maxn)
		os.Exit(-4)
	}
	for k = 2; k < len(os.Args); k++ {

//line back-graceful/back-graceful.gw:112
		arg := os.Args[k]
		i = -1
		if len(arg) > 1 {
			if p := strings.IndexByte(arg[1:], '='); p >= 0 {
				i = p + 1
			}
		}
		if i < 0 || !readLabel(arg[i+1:]) || label < 0 || label > m {
			fmt.Fprintf(os.Stderr, "`%s'는 `VERTEX=label' 꼴이 아니다!\n", arg)
			os.Exit(-3)
		}
		for j = 0; j < n; j++ {
			if g.Vertices[j].Name == arg[:i] {
				break
			}
		}
		if j == n {
			fmt.Fprintf(os.Stderr, "`%s'라는 꼭짓점은 없다!\n", arg[:i])
			os.Exit(-5)
		}
		if verttoprespec[j] {
			fmt.Fprintf(os.Stderr, "꼭짓점 %s는 이미 정해졌다!\n", g.Vertices[j].Name)
			os.Exit(-6)
		}

//line back-graceful/back-graceful.gw:141
		for p = 0; p < prespecptr; p++ {
			if prespec[p]&0xff == label {
				fmt.Fprintf(os.Stderr, "이름표 %d는 이미 정해졌다!\n", label)
				os.Exit(-7)
			}
		}

//line back-graceful/back-graceful.gw:137
		verttoprespec[j] = true
		prespec[prespecptr] = j<<8 + label
		prespecptr++

//line back-graceful/back-graceful.gw:100
	}
	fmt.Fprintf(os.Stderr,
		"좋다, 꼭짓점 %d개, 변 %d개, 미리 준 이름표 %d개인 그래프를 받았다.\n",
		n, m, prespecptr)

//line back-graceful/back-graceful.gw:75

//line back-graceful/back-graceful.gw:217
	for k = 0; k < n; k++ {
		verttolab[k] = -1
		vlist[k] = k
		ilist[k] = k
//line back-graceful/back-graceful.gw:219
		for a := g.Vertices[k].Arcs; a != nil; a = a.Next {
			edges[k][deg[k]] = int(g.Index(a.Tip))
			deg[k]++
//line back-graceful/back-graceful.gw:221
		}
	}
	for q = 0; q <= m; q++ {
		labunlab[q] = -1
	}
	for k = 0; k < n; k++ {
		vertunlab[k] = deg[k]
	}
	ebits, rebits, vbits = 0, 0, ^uint64(0)>>(63-m)

//line back-graceful/back-graceful.gw:246
	l, carry, forced = 0, 0, false
w2:
	nodes++
	if l > prespecptr {

//line back-graceful/back-graceful.gw:492
		{
			var i, j, k, vv, ll int
			var vvbits uint64
			for forced, k = false, l; k < n; k++ {
				vv, vvbits = vlist[k], vbits

//line back-graceful/back-graceful.gw:535
				for i = deg[vv] - 1; i >= 0; i-- {
					j = edges[vv][i]
					ll = verttolab[j]
//line back-graceful/back-graceful.gw:537
					if ll >= 0 { // |j|는 이름표 없는 |vv|의 이름표 있는 이웃이다
						vvbits &^= ebits<<ll + rebits>>(m-ll)
					}
				}

//line back-graceful/back-graceful.gw:498

//line back-graceful/back-graceful.gw:514
				i = bits.OnesCount64(vvbits)
				if i > 1 {
					continue
				}
				if i == 0 {
					if vbose {
						fmt.Fprintf(os.Stderr, "L%d, %s가 막혔다\n", l, g.Vertices[vv].Name)
					}
					goto w4
				}
				if carry != 0 || (l == 2 && prespecptr == 0) {
					continue
				}
				ll = bits.OnesCount64(vvbits - 1)
				move[l][0], forced = vv<<8+ll, true

//line back-graceful/back-graceful.gw:499
			}
			if forced {
				r, moves[l] = 1, 1      // 강제된 이동
				target[l] = target[l-1] // 앞의 설명을 보라
				goto w3
			}
		}

//line back-graceful/back-graceful.gw:251
	}
	if carry != 0 {

//line back-graceful/back-graceful.gw:344
		q = target[l-1]
		target[l] = q
//line back-graceful/back-graceful.gw:345
		for r, i = 0, deg[vv]-1; i >= 0; i-- {
			t = verttolab[edges[vv][i]]
			if t < 0 {
				move[l][r] = edges[vv][i]<<8 + ll + q
				r++
//line back-graceful/back-graceful.gw:349
			}
		}

//line back-graceful/back-graceful.gw:254
	} else if l < prespecptr {
		r = 1
		move[l][0] = prespec[l]
//line back-graceful/back-graceful.gw:256
	} else {

//line back-graceful/back-graceful.gw:314
		if l == prespecptr {
			q = m
		} else {
			q = target[l-1] - 1
		}
		for del = 1 << q; ebits&del != 0; q, del = q-1, del>>1 {
		}
		if q == 0 {

//line back-graceful/back-graceful.gw:327
			count++
			for k = 0; k <= m; k++ {
				if labunlab[k] >= 0 {
					if labunlab[k] > 0 {
						fmt.Fprintf(os.Stderr, "이런 일은 있을 수 없다!\n")
					}
					vv = labtovert[k]
					fmt.Printf("%s=%d ", g.Vertices[vv].Name, k)
				}
			}
			fmt.Printf("#%d\n", count)
			goto w4

//line back-graceful/back-graceful.gw:323
		}
		target[l] = q

//line back-graceful/back-graceful.gw:258

//line back-graceful/back-graceful.gw:365
		j = 0
		if l == 2 && prespecptr == 0 {
			j = 1
		}
		for r, k = 0, j+q; k <= m; j, k = j+1, k+1 {
			if labunlab[j] > 0 && labunlab[k] < 0 {

//line back-graceful/back-graceful.gw:382
				vv = labtovert[j]
				for i = deg[vv] - 1; i >= 0; i-- {
					t = verttolab[edges[vv][i]]
					if t < 0 {
						move[l][r] = edges[vv][i]<<8 + k
						r++
//line back-graceful/back-graceful.gw:387
					}
				}

//line back-graceful/back-graceful.gw:372
			} else if labunlab[j] < 0 {
				if labunlab[k] > 0 {

//line back-graceful/back-graceful.gw:391
					vv = labtovert[k]
					for i = deg[vv] - 1; i >= 0; i-- {
						t = verttolab[edges[vv][i]]
						if t < 0 {
							move[l][r] = edges[vv][i]<<8 + j
							r++
//line back-graceful/back-graceful.gw:396
						}
					}

//line back-graceful/back-graceful.gw:375
				} else if labunlab[k] < 0 {

//line back-graceful/back-graceful.gw:402
					for i = n - 1; i >= l; i-- {
						vv = vlist[i]
						if vertunlab[vv] != 0 {
							move[l][r] = 1<<16 + vv<<8 + j
							r++
//line back-graceful/back-graceful.gw:406
						}
					}

//line back-graceful/back-graceful.gw:377
				}
			}
		}

//line back-graceful/back-graceful.gw:259
	}
	moves[l] = r

//line back-graceful/back-graceful.gw:271
w3:
	if r > 0 {
		r--
		t = move[l][r]
//line back-graceful/back-graceful.gw:274
		carry, vv, ll = t>>16, (t>>8)&0xff, t&0xff
		if vbose {

//line back-graceful/back-graceful.gw:295
			if forced {
				fmt.Fprintf(os.Stderr, "L%d: %s=%d (강제)\n", l, g.Vertices[vv].Name, ll)
			} else if l < prespecptr {
				fmt.Fprintf(os.Stderr, "L%d: %s=%d (미리 줌)\n", l, g.Vertices[vv].Name, ll)
			} else if carry != 0 {
				fmt.Fprintf(os.Stderr, "L%d: %s=%d (%d/%d, 변 %d 시작)\n",
					l, g.Vertices[vv].Name, ll, moves[l]-r, moves[l], target[l])
			} else if l > 0 && move[l-1][x[l-1]] >= 1<<16 {
				fmt.Fprintf(os.Stderr, "L%d: %s=%d (%d/%d, 변 %d 완성)\n",
					l, g.Vertices[vv].Name, ll, moves[l]-r, moves[l], target[l])
			} else {
				fmt.Fprintf(os.Stderr, "L%d: %s=%d (%d/%d, 변 %d)\n",
					l, g.Vertices[vv].Name, ll, moves[l]-r, moves[l], target[l])
			}

//line back-graceful/back-graceful.gw:277
		}
		forced = false

//line back-graceful/back-graceful.gw:419
		for p, i, bad = deg[vv], deg[vv]-1, 0; i >= 0; i-- {
			j = edges[vv][i]
			t = verttolab[j]
//line back-graceful/back-graceful.gw:421
			if t >= 0 {
				p--
				labunlab[t]--
				q = abs(t - ll)
//line back-graceful/back-graceful.gw:423
				del = 1 << q
				bad |= ebits & del
//line back-graceful/back-graceful.gw:424
				ebits += del
				rebits += 1 << (m - q)
//line back-graceful/back-graceful.gw:425
			} else {
				vertunlab[j]--
			}
		}
		labunlab[ll] += p + 1
		if bad != 0 {
			if vbose {
				fmt.Fprintf(os.Stderr, "L%d, %s=%d에서 충돌\n", l, g.Vertices[vv].Name, ll)
			}
			goto abort
		}
		verttolab[vv], labtovert[ll] = ll, vv
		t, p = ilist[vv], vlist[l]
		vlist[l], vlist[t], ilist[vv], ilist[p] = vv, p, l, t
		vbits -= 1 << ll

//line back-graceful/back-graceful.gw:280
		x[l] = r
		l++
//line back-graceful/back-graceful.gw:281
		goto w2
	}
w4:
	l--
	if l < 0 {
		goto done
	}
	r = x[l]
	t = move[l][r]
//line back-graceful/back-graceful.gw:289
	vv, ll = (t>>8)&0xff, t&0xff

//line back-graceful/back-graceful.gw:445
	vbits += 1 << ll
	verttolab[vv] = -1
abort:
	for i = deg[vv] - 1; i >= 0; i-- {
		j = edges[vv][i]
		t = verttolab[j]
//line back-graceful/back-graceful.gw:450
		if t >= 0 {
			labunlab[t]++
			q = abs(t - ll)
//line back-graceful/back-graceful.gw:452
			ebits -= 1 << q
			rebits -= 1 << (m - q)
//line back-graceful/back-graceful.gw:453
		} else {
			vertunlab[j]++
		}
	}
	labunlab[ll] = -1

//line back-graceful/back-graceful.gw:291
	goto w3
done:

//line back-graceful/back-graceful.gw:76

//line back-graceful/back-graceful.gw:168
	if prespecptr == 0 {
		fmt.Fprintf(os.Stderr, "표준형 우아한 이름표가 모두 %d개다. 노드 %d개.\n",
			count, nodes)
	} else {
		fmt.Fprintf(os.Stderr, "우아한 이름표가 모두 %d개다(미리 준 것:", count)
		for k = 0; k < prespecptr; k++ {
			fmt.Fprintf(os.Stderr, " %s=%d",
				g.Vertices[prespec[k]>>8].Name, prespec[k]&0xff)
		}
		fmt.Fprintf(os.Stderr, "). 노드 %d개.\n", nodes)
	}

//line back-graceful/back-graceful.gw:77
}
