//line canonize-bidigraph/canonize-bidigraph.gw:110
package main

import (
	"fmt"
	"os"

	"github.com/sjnam/go-sgb/gbgraph"
	"github.com/sjnam/go-sgb/gbsave"
)

const maxn = 100 // 꼭짓점 수의 한계

//line canonize-bidigraph/canonize-bidigraph.gw:138
var (
	a     [maxn][maxn]int // 인접 행렬
	link  [maxn]int       // 부호가 따르는 꼭짓점, 없으면 자기 자신
	sign  [maxn]int       // 대표의 부호(미정이면 $0$), 대표가 아니면 곱수
	g, gg *gbgraph.Graph  // 받은 그래프와 내보낼 그래프
)

//line canonize-bidigraph/canonize-bidigraph.gw:150
func check(assertion bool) {
	if !assertion {
		fmt.Fprintf(os.Stderr, "Oops, I goofed.\n")
		os.Exit(-66)
	}
}

//line canonize-bidigraph/canonize-bidigraph.gw:223
func ccode(code, l, r int) int {
	c := code
	if l != 0 {
		c ^= ((c ^ c>>1) & 0x5) * 0x3
	}
	if l != r {
		c ^= ((c ^ c>>2) & 0x3) * 0x5
	}
	return c
}

//line canonize-bidigraph/canonize-bidigraph.gw:264
func lookup(j int) int {
	k, s := j, +1
	for ; link[k] != k; s, k = s*sign[k], link[k] {
	}
	if s > 0 {
		return k
	}
	return ^k
}

//line canonize-bidigraph/canonize-bidigraph.gw:280
func compat(j, s, k, t int) bool {
	jj, kk := lookup(j), lookup(k)
	if jj < 0 {
		s, jj = -s, ^jj
	}
	if kk < 0 {
		t, kk = -t, ^kk
	}
	if jj == kk { // 두 꼭짓점이 서로 매여 있다
		return s == t && s != -sign[jj]
	}
	return s != -sign[jj] && t != -sign[kk]
}

//line canonize-bidigraph/canonize-bidigraph.gw:299
func fix(j, s int) {
	jj := lookup(j)
	if jj >= 0 {
		if sign[jj] == 0 {
			fmt.Fprintf(os.Stderr, "sign(%s)=%s\n", g.Vertices[jj].Name, pm(s))
			sign[jj] = s
		} else {
			check(sign[jj] == s)
		}
	} else {
		if sign[^jj] == 0 {
			fmt.Fprintf(os.Stderr, "sign(%s)=%s\n", g.Vertices[^jj].Name, pm(-s))
			sign[^jj] = -s
		} else {
			check(sign[^jj] == -s)
		}
	}
}

//line canonize-bidigraph/canonize-bidigraph.gw:322
func pm(s int) string {
	if s > 0 {
		return "+"
	}
	return "-"
}

//line canonize-bidigraph/canonize-bidigraph.gw:336
func depend(j, k, s int) {
	jj, kk := lookup(j), lookup(k)
	if jj == kk { // 이미 같은 쪽으로 매여 있다
		check(s > 0)
		return
	}
	if jj == ^kk { // 이미 반대쪽으로 매여 있다
		check(s < 0)
		return
	}
	if jj < 0 {
		jj, s = ^jj, -s
	}
	if kk < 0 {
		kk, s = ^kk, -s
	}

//line canonize-bidigraph/canonize-bidigraph.gw:356
	if sign[jj] == 0 {
		if sign[kk] == 0 {
			link[jj], sign[jj] = kk, s
			fmt.Fprintf(os.Stderr, "sign(%s)=%ssign(%s)\n",
				g.Vertices[jj].Name, pm(s), g.Vertices[kk].Name)
		} else {
			fix(jj, s*sign[kk])
		}
	} else if sign[kk] == 0 {
		fix(kk, s*sign[jj])
	} else {
		check(sign[jj]*sign[kk] == s)
	}

//line canonize-bidigraph/canonize-bidigraph.gw:353
}

//line canonize-bidigraph/canonize-bidigraph.gw:581
func flipped(r int) int {
	if r < 0 && sign[^r] > 0 || r >= 0 && sign[r] < 0 {
		return 1
	}
	return 0
}

//line canonize-bidigraph/canonize-bidigraph.gw:125
func main() {
	var j, k, jj, kk, n, t, c00, c01, c10, c11, cmax, code, edoc, cands int
	var aa *gbgraph.Arc

//line canonize-bidigraph/canonize-bidigraph.gw:162
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s foo.gb\n", os.Args[0])
		os.Exit(-1)
	}
	var err error
	if g, err = gbsave.RestoreGraph(os.Args[1]); err != nil {
		fmt.Fprintf(os.Stderr, "I couldn't reconstruct graph %s!\n", os.Args[1])
		os.Exit(-2)
	}
	n = int(g.N)
	if n >= maxn {
		fmt.Fprintf(os.Stderr, "Sorry, graph %s has too many vertices (%d>=%d)!\n",
			os.Args[1], n, maxn)
		os.Exit(-2)
	}

//line canonize-bidigraph/canonize-bidigraph.gw:129

//line canonize-bidigraph/canonize-bidigraph.gw:192
	for k = 0; k < n; k++ {
		for aa = g.Vertices[k].Arcs; aa != nil; aa = aa.Next {
			j = int(g.Index(aa.Tip))
			switch aa.Len & 0x3 {
			case 0:
				code, edoc = 0x2, 0x2 // $v\0<>w$이고 $w\0<>v$
			case 1:
				code, edoc = 0x8, 0x4 // $v\0<<w$이고 $w\0>>v$
			case 2:
				code, edoc = 0x1, 0x1 // $v\0><w$이고 $w\0><v$
			case 3:
				code, edoc = 0x4, 0x8 // $v\0>>w$이고 $w\0<<v$
			}
			a[k][j] |= code
			a[j][k] |= edoc
//line canonize-bidigraph/canonize-bidigraph.gw:206
		}
	}

//line canonize-bidigraph/canonize-bidigraph.gw:130

//line canonize-bidigraph/canonize-bidigraph.gw:254
	for k = 0; k < n; k++ {
		link[k], sign[k] = k, 0
	}

//line canonize-bidigraph/canonize-bidigraph.gw:375
	for k = 0; k < n; k++ {
		for j = k; j < n; j++ {
			if a[k][j] > 0x0 && a[k][j] < 0xf {

//line canonize-bidigraph/canonize-bidigraph.gw:391
				cmax, cands, t = 0, 0, 0

//line canonize-bidigraph/canonize-bidigraph.gw:406
				if compat(j, -1, k, -1) {
					cands++
					c11 = ccode(a[k][j], 1, 1)
					if c11 > cmax {
						cmax = c11
					}
				} else {
					c11 = -1
				}
				if compat(j, -1, k, +1) {
					cands++
					c10 = ccode(a[k][j], 0, 1)
					if c10 > cmax {
						cmax = c10
					}
				} else {
					c10 = -1
				}

//line canonize-bidigraph/canonize-bidigraph.gw:429
				if compat(j, +1, k, -1) {
					cands++
					c01 = ccode(a[k][j], 1, 0)
					if c01 > cmax {
						cmax = c01
					}
				} else {
					c01 = -1
				}
				if compat(j, +1, k, +1) {
					cands++
					c00 = ccode(a[k][j], 0, 0)
					if c00 > cmax {
						cmax = c00
					}
				} else {
					c00 = -1
				}

//line canonize-bidigraph/canonize-bidigraph.gw:394
				if cands > 1 {

//line canonize-bidigraph/canonize-bidigraph.gw:457
					if cands == 2 && (c00 < 0) == (c11 < 0) {
						t += 0x10
					}
					if c11 > 0 && c11 < cmax {
						t += 0x8
					}
					if c10 > 0 && c10 < cmax {
						t += 0x4
					}
					if c01 > 0 && c01 < cmax {
						t += 0x2
					}
					if c00 > 0 && c00 < cmax {
						t += 0x1
					}

//line canonize-bidigraph/canonize-bidigraph.gw:396

//line canonize-bidigraph/canonize-bidigraph.gw:496
					switch t {
					case 0x0, 0x10: // 새 제약이 필요 없다
					case 0x3:
						fix(j, -1)
					case 0x5, 0x11, 0x14:
						fix(k, -1)
					case 0xa, 0x12, 0x18:
						fix(k, +1)
					case 0xc:
						fix(j, +1)
					case 0x2, 0x4, 0x6:
						depend(j, k, +1)
					case 0x1, 0x8, 0x9:
						depend(j, k, -1)
					case 0x7:
						fix(j, -1)
						fix(k, -1)
//line canonize-bidigraph/canonize-bidigraph.gw:512
					case 0xb:
						fix(j, -1)
						fix(k, +1)
//line canonize-bidigraph/canonize-bidigraph.gw:514
					case 0xd:
						fix(j, +1)
						fix(k, -1)
//line canonize-bidigraph/canonize-bidigraph.gw:516
					case 0xe:
						fix(j, +1)
						fix(k, +1)
//line canonize-bidigraph/canonize-bidigraph.gw:518
					default:
						fmt.Fprintf(os.Stderr, "I'm confused!\n")
						os.Exit(-666)
					}

//line canonize-bidigraph/canonize-bidigraph.gw:397
				}

//line canonize-bidigraph/canonize-bidigraph.gw:379
			}
		}
	}

//line canonize-bidigraph/canonize-bidigraph.gw:526
	for k = 0; k < n; k++ {
		if link[k] == k && sign[k] == 0 {
			fmt.Fprintf(os.Stderr, "sign(%s)=+ (free)\n", g.Vertices[k].Name)
			sign[k] = +1
		}
	}

//line canonize-bidigraph/canonize-bidigraph.gw:131

//line canonize-bidigraph/canonize-bidigraph.gw:544
	gg = gbgraph.NewGraph(int64(n))
	for k = 0; k < n; k++ {
		gg.Vertices[k].Name = g.Vertices[k].Name
	}
	for j = 0; j < n; j++ {
		for k = 0; k < n; k++ {
			if a[j][k] != 0 {

//line canonize-bidigraph/canonize-bidigraph.gw:561
				jj, kk = lookup(j), lookup(k)
				cmax = ccode(a[j][k], flipped(jj), flipped(kk))
				if cmax&0x8 != 0 {
					gg.NewArc(&gg.Vertices[j], &gg.Vertices[k], 1)
				}
				if cmax&0x4 != 0 {
					gg.NewArc(&gg.Vertices[j], &gg.Vertices[k], 3)
				}
				if cmax&0x2 != 0 {
					gg.NewArc(&gg.Vertices[j], &gg.Vertices[k], 0)
				}
				if cmax&0x1 != 0 {
					gg.NewArc(&gg.Vertices[j], &gg.Vertices[k], 2)
				}

//line canonize-bidigraph/canonize-bidigraph.gw:552
			}
		}
	}

//line canonize-bidigraph/canonize-bidigraph.gw:598
	gg.ID = "canonical " + g.ID
	gbsave.SaveGraph(gg, "/tmp/makegraph.gb")
	fmt.Fprintf(os.Stderr, "OK, I've created /tmp/makegraph.gb,\n with %d vertices", n)
	fmt.Fprintf(os.Stderr, " and %d bidirected edges\n", gg.M/2)

//line canonize-bidigraph/canonize-bidigraph.gw:132
}
