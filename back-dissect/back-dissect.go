//line back-dissect/back-dissect.gw:43
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

//line back-dissect/back-dissect.gw:68
const (
	maxn = 32 // 입력의 줄 수와 줄마다의 칸 수의 한계
	maxd = 7  // 조각 수의 한계
)

//line back-dissect/back-dissect.gw:908
const (
	maxCols  = 2 * maxn * maxn        // 열의 수의 한계
	maxNodes = 2 * maxn * maxn * maxd // 노드의 수의 한계
)

//line back-dissect/back-dissect.gw:851
type node struct {
	left, right *node   // 행에서 앞과 뒤
	up, down    *node   // 열에서 앞과 뒤
	col         *column // 이 노드가 든 열
	info        int     // 이 변의 정사각형 자리, 모양 자리, 색
}

//line back-dissect/back-dissect.gw:870
type column struct {
	head       node    // 리스트의 머리
	len        int     // 이 열의 리스트에 지금 든, 머리 아닌 노드의 수
	name       string  // 찍을 때 쓰는 열의 이름
	prev, next *column // 이 열의 이웃들
}

//line back-dissect/back-dissect.gw:96
var (
	d      int // 명령줄 인자: 색의 수, 곧 조각의 수
	vbose  int // 수다의 정도
	maxrow int // 모양에 쓰인 가장 큰 행 번호
	maxcol int // 모양에 쓰인 가장 큰 열 번호
)

//line back-dissect/back-dissect.gw:183
var (
	in    = bufio.NewReader(os.Stdin) // 모양을 읽어 들일 곳
	aname [maxn * maxn]string         // 정사각형의 칸들의 이름
	bname [maxn * maxn]string         // 모양의 칸들의 이름
	site  [maxn * maxn]int            // 모양의 칸들이 있는 자리
)

//line back-dissect/back-dissect.gw:532
var (
	alen       [maxn * maxn]int       // 정사각형의 칸마다 남은 변의 수
	blen       [maxn * maxn]int       // 모양의 칸마다 남은 변의 수
	aa         [maxn * maxn][maxd]int // 정사각형 쪽의 변들
	bb         [maxn * maxn][maxd]int // 모양 쪽의 변들
	shift      []int                  // 옮김들의 양
	complement int                    // $180^\circ$ 회전에 쓰는 값
	bcover     [][]int                // 옮김마다 덮는 칸들
	s          [maxd + 1]int          // 지금의 옮김의 열
	t          [maxd + 1]int          // 지금의 회전의 열
)

//line back-dissect/back-dissect.gw:775
var (
	alist, blist                           [maxn * maxn]int // 아직 짝짓지 않은 칸들의 목록
	apos, bpos                             [maxn * maxn]int // 그 목록의 역
	acount, bcount                         int              // 그 목록의 길이
	acolor, bcolor                         [maxn * maxn]int // 해의 색칠
	count                                  uint64           // 해의 수
	counta, countb, countc, countd, counte uint64           // 요긴한 자리에 닿은 횟수
)

//line back-dissect/back-dissect.gw:884
var root = &colArray[0] // 덮이지 않은 열들로 들어가는 문

//line back-dissect/back-dissect.gw:914
var (
	colArray   [maxCols + 1]column // 열이 사는 곳
	nodeArray  [maxNodes]node      // 노드가 사는 곳
	acol, bcol [maxn * maxn]*column
	choice     [maxn * maxn]*node // 수준마다 고른 행과 열
)

//line back-dissect/back-dissect.gw:1148
var out = bufio.NewWriter(os.Stdout) // 해를 찍을 버퍼

//line back-dissect/back-dissect.gw:108
func place(i, j int) int { return i*maxn + j }

//line back-dissect/back-dissect.gw:488
func pack(c, p int) int { return c<<16 + p }

//line back-dissect/back-dissect.gw:571
func printEdges(p int) {
	fmt.Fprintf(os.Stderr, "  %s --", aname[p])
	for k := 0; k < alen[p]; k++ {
		fmt.Fprintf(os.Stderr, " %s.%d", bname[aa[p][k]&0xffff], aa[p][k]>>16)
	}
	fmt.Fprintf(os.Stderr, "\n")
}

//line back-dissect/back-dissect.gw:793
func debug(s string) {
	out.Flush()
	fmt.Fprintf(os.Stderr, "***%s!\n", s)
}

//line back-dissect/back-dissect.gw:1018
func cover(c *column) {
	l, r := c.prev, c.next
	l.next, r.prev = r, l
	for rr := c.head.down; rr != &c.head; rr = rr.down {
		for nn := rr.right; nn != rr; nn = nn.right {
			uu, dd := nn.up, nn.down
			uu.down, dd.up = dd, uu
			nn.col.len--
		}
	}
}

//line back-dissect/back-dissect.gw:1034
func uncover(c *column) {
	for rr := c.head.up; rr != &c.head; rr = rr.up {
		for nn := rr.left; nn != rr; nn = nn.left {
			uu, dd := nn.up, nn.down
			uu.down, dd.up = nn, nn
			nn.col.len++
		}
	}
	l, r := c.prev, c.next
	l.next, r.prev = c, c
}

//line back-dissect/back-dissect.gw:57
func main() {
	var a, b, dd, i, j, k, l, ll, lll, m, n, nn, slack int

//line back-dissect/back-dissect.gw:78
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s d [verbose] [extra verbose] < foo.dots\n",
			os.Args[0])
		os.Exit(-1)
	}
	if k, _ = fmt.Sscanf(os.Args[1], "%d", &d); k != 1 {
		fmt.Fprintf(os.Stderr, "Usage: %s d [verbose] [extra verbose] < foo.dots\n",
			os.Args[0])
		os.Exit(-1)
	}
	if d < 2 || d > maxd {
		fmt.Fprintf(os.Stderr, "The number of pieces should be between 2 and %d, not %d!\n",
			maxd, d)
		os.Exit(-2)
	}
	vbose = len(os.Args) - 2

//line back-dissect/back-dissect.gw:60

//line back-dissect/back-dissect.gw:117
	for i, nn = 0, 0; ; i++ {
		buf, err := in.ReadString('\n')
		if err != nil && err != io.EOF {
			fmt.Fprintf(os.Stderr, "Trouble reading the input: %v\n", err)
			os.Exit(-6)
		}
		if buf == "" {
			break
		}
		if i >= maxn {
			fmt.Fprintf(os.Stderr, "Recompile me: I allow at most %d lines of input!\n",
				maxn)
			os.Exit(-3)
		}

//line back-dissect/back-dissect.gw:140
		for j = 0; j < len(buf) && buf[j] != '\n'; j++ {
			if buf[j] == '*' {
				if j > maxcol {
					maxcol = j
					if j >= maxn {
						fmt.Fprintf(os.Stderr, "Recompile me: I allow at most %d columns of input!\n",
							maxn)
						os.Exit(-5)
					}
				}
				site[nn] = place(i, j)
				nn++
//line back-dissect/back-dissect.gw:151
				bname[place(i, j)] = fmt.Sprintf("%02db%02d", i, j)
			}
		}

//line back-dissect/back-dissect.gw:132
	}

//line back-dissect/back-dissect.gw:162
	maxrow = i - 1
	if maxrow < 0 {
		fmt.Fprintf(os.Stderr, "There was no input!\n")
		os.Exit(-666)
	}
	fmt.Fprintf(os.Stderr, "OK, I've got a shape with %d lines and %d cells.\n",
		i, nn)
	for n = 1; n*n < nn; n++ {
	} // 모양에는 별표가 |nn|개 있다
	if n*n != nn {
		fmt.Fprintf(os.Stderr, "The number of cells should be a positive perfect square!\n")
		os.Exit(-4)
	}
	for i = 0; i < n; i++ {
		for j = 0; j < n; j++ {
			aname[place(i, j)] = fmt.Sprintf("%02da%02d", i, j)
		}
	}
	complement = place(n-1, n-1)

//line back-dissect/back-dissect.gw:61

//line back-dissect/back-dissect.gw:422
	for m, a = 0, 1-n; a <= maxrow; a++ {
		for b = 1 - n; b <= maxcol; b++ {
			var cov []int // 이 옮김이 덮는 모양의 칸들
			for i = max(-a, 0); i < n && a+i <= maxrow; i++ {
				for j = max(-b, 0); j < n && b+j <= maxcol; j++ {
					if bname[place(a+i, b+j)] != "" {
						cov = append(cov, place(a+i, b+j))
					}
				}
			}

//line back-dissect/back-dissect.gw:440
			if len(cov) > 0 {
				if vbose > 1 {
					fmt.Fprintf(os.Stderr, " S[%d]=(%d,%d)\n", m, a, b)
				}
				shift = append(shift, place(a, b))
				bcover = append(bcover, cov)
				m++
			}

//line back-dissect/back-dissect.gw:433
		}
	}
	if vbose > 0 {
		fmt.Fprintf(os.Stderr, "There are %d legal shifts.\n", m)
	}

//line back-dissect/back-dissect.gw:367
	for {

//line back-dissect/back-dissect.gw:455
		for slack, k = -nn, 1; k <= d; k++ {
			slack += len(bcover[s[k]])
		}
		if slack < 0 {
			goto shapenot
		}
		for k = 0; k < nn; k++ {
			blen[site[k]] = 0
		}
		for k = 1; k <= d; k++ {
			for _, l = range bcover[s[k]] {
				if blen[l] == 0 {
					blen[l] = 1
				} else {
					if slack == 0 {
						goto shapenot
					}
					slack--
					blen[l]++
				}
			}
		}

//line back-dissect/back-dissect.gw:369
		counta++

//line back-dissect/back-dissect.gw:392
		for k = 2; k <= d; k++ {
			t[k] = 0
		}
		for {
			for k = 2; k <= d; k++ {
				if s[k] == s[k-1] && t[k] == t[k-1] {
					goto squarenot
				}
			}

//line back-dissect/back-dissect.gw:495
			for k = 0; k < nn; k++ {
				blen[site[k]] = 0
			}
			for i = 0; i < n; i++ {
				for j = 0; j < n; j++ {
					alen[place(i, j)] = 0
				}
			}
			for slack, k = -nn, 1; k <= d; k++ {
				slack += len(bcover[s[k]])
			}
			for k = 1; k <= d; k++ {
				j = s[k]
				for _, l = range bcover[j] {

//line back-dissect/back-dissect.gw:522
					ll = l - shift[j]
					if t[k]&1 != 0 {
						q, r := ll/maxn, ll%maxn
						ll = place(r, n-1-q) // 시계 방향으로 돌린다
					}
					if t[k]&2 != 0 {
						ll = complement - ll
					}

//line back-dissect/back-dissect.gw:510
					if alen[ll] != 0 {
						if slack == 0 {
							goto squarenot
						}
						slack--
					}
					aa[ll][alen[ll]] = pack(k, l)
					alen[ll]++
//line back-dissect/back-dissect.gw:517
					bb[l][blen[l]] = pack(k, ll)
					blen[l]++
//line back-dissect/back-dissect.gw:518
				}
			}

//line back-dissect/back-dissect.gw:402
			countb++

//line back-dissect/back-dissect.gw:555
			if vbose > 1 {

//line back-dissect/back-dissect.gw:580
				fmt.Fprintf(os.Stderr, " Trying to match")
				for k = 1; k <= d; k++ {
					fmt.Fprintf(os.Stderr, " %d^%d", s[k], t[k])
				}
				fmt.Fprintf(os.Stderr, ":\n")
				for i = 0; i < n; i++ {
					for j = 0; j < n; j++ {
						printEdges(place(i, j))
					}
				}

//line back-dissect/back-dissect.gw:557
			}

//line back-dissect/back-dissect.gw:596
			for acount, i = 0, 0; i < n; i++ {
				for j = 0; j < n; j++ {
					p := place(i, j)
					if alen[p] > 1 {
						apos[p] = acount
						alist[acount] = p
						acount++
//line back-dissect/back-dissect.gw:601
					} else {
						l = aa[p][0] & 0xffff
						if blen[l] == 0 {
							goto done // 모양의 그 자리는 이미 찼다
						}
						acolor[p] = aa[p][0] >> 16
						bcolor[l] = acolor[p]
//line back-dissect/back-dissect.gw:607
						if blen[l] == 1 {
							blen[l] = 0
						} else {

//line back-dissect/back-dissect.gw:627
							for k = 0; k < blen[l]; k++ {
								ll = bb[l][k] & 0xffff
								if ll != p {
									opp := bb[l][k]&0xffff0000 + l // 이 변의 맞은편 판
									dd = alen[ll] - 1
									alen[ll] = dd
//line back-dissect/back-dissect.gw:632
									if dd == 0 {
										goto done
									}
									for a = 0; aa[ll][a] != opp; a++ {
									}
									if a > dd {
										debug("ahi")
									}
									if a != dd {
										aa[ll][a] = aa[ll][dd]
									}
								}
							}
							blen[l] = 0

//line back-dissect/back-dissect.gw:611
						}
					}
				}
			}

//line back-dissect/back-dissect.gw:559
			countc++

//line back-dissect/back-dissect.gw:651
			if acount != 0 {
				for bcount, i = 0, 0; i < nn; i++ {
					l = site[i]
					if blen[l] == 0 {
						continue // 이 칸은 이미 강제로 짝지었다
					}
					if blen[l] > 1 {
						bpos[l] = bcount
						blist[bcount] = l
						bcount++
//line back-dissect/back-dissect.gw:659
					} else {
						ll = bb[l][0] & 0xffff
						if alen[ll] == 0 {
							goto done // 정사각형의 그 자리는 이미 찼다
						}
						acolor[ll] = bb[l][0] >> 16
						bcolor[l] = acolor[ll]
//line back-dissect/back-dissect.gw:665
						acount--

//line back-dissect/back-dissect.gw:678
						j = apos[ll]
						if j != acount {
							lll = alist[acount]
							alist[j] = lll
							apos[lll] = j
//line back-dissect/back-dissect.gw:681
						}
						if alen[ll] != 1 {
							for k = 0; k < alen[ll]; k++ {
								lll = aa[ll][k] & 0xffff
								if lll != l {
									opp := aa[ll][k]&0xffff0000 + ll // 이 변의 맞은편 판
									dd = blen[lll] - 1
									blen[lll] = dd
//line back-dissect/back-dissect.gw:688
									if dd == 0 {
										goto done
									}
									for b = 0; bb[lll][b] != opp; b++ {
									}
									if b > dd {
										debug("bhi")
									}
									if b != dd {
										bb[lll][b] = bb[lll][dd]
									}
								}
							}
							alen[ll] = 0
						}

//line back-dissect/back-dissect.gw:667
					}
				}
				if acount != bcount {
					debug("count mismatch")
				}
			}

//line back-dissect/back-dissect.gw:710
			for acount != 0 {
				for i = 0; i < acount; i++ {
					if ll = alist[i]; alen[ll] == 1 {

//line back-dissect/back-dissect.gw:731
						acount--
						if i < acount {
							lll = alist[acount]
							alist[i] = lll
							apos[lll] = i
							i--
//line back-dissect/back-dissect.gw:734
						}
						l = aa[ll][0] & 0xffff
						acolor[ll] = aa[ll][0] >> 16
						bcolor[l] = acolor[ll]

//line back-dissect/back-dissect.gw:740
						j = bpos[l]
						if j < acount {
							lll = blist[acount]
							blist[j] = lll
							bpos[lll] = j
//line back-dissect/back-dissect.gw:743
						}
						if blen[l] != 1 {
							for k = 0; k < blen[l]; k++ {
								lll = bb[l][k] & 0xffff
								if lll != ll {
									opp := bb[l][k]&0xffff0000 + l // 이 변의 맞은편 판
									dd = alen[lll] - 1
									alen[lll] = dd
//line back-dissect/back-dissect.gw:750
									if dd == 0 {
										goto done
									}
									for a = 0; aa[lll][a] != opp; a++ {
									}
									if a > dd {
										debug("chi")
									}
									if a != dd {
										aa[lll][a] = aa[lll][dd]
									}
								}
							}
						}

//line back-dissect/back-dissect.gw:714
					}
				}
				for i = 0; i < acount; i++ {
					if l = blist[i]; blen[l] == 1 {

//line back-dissect/back-dissect.gw:766
						acount--
						if i < acount {
							lll = blist[acount]
							blist[i] = lll
							bpos[lll] = i
							i--
//line back-dissect/back-dissect.gw:769
						}
						ll = bb[l][0] & 0xffff
						acolor[ll] = bb[l][0] >> 16
						bcolor[l] = acolor[ll]

//line back-dissect/back-dissect.gw:678
						j = apos[ll]
						if j != acount {
							lll = alist[acount]
							alist[j] = lll
							apos[lll] = j
//line back-dissect/back-dissect.gw:681
						}
						if alen[ll] != 1 {
							for k = 0; k < alen[ll]; k++ {
								lll = aa[ll][k] & 0xffff
								if lll != l {
									opp := aa[ll][k]&0xffff0000 + ll // 이 변의 맞은편 판
									dd = blen[lll] - 1
									blen[lll] = dd
//line back-dissect/back-dissect.gw:688
									if dd == 0 {
										goto done
									}
									for b = 0; bb[lll][b] != opp; b++ {
									}
									if b > dd {
										debug("bhi")
									}
									if b != dd {
										bb[lll][b] = bb[lll][dd]
									}
								}
							}
							alen[ll] = 0
						}

//line back-dissect/back-dissect.gw:719
					}
				}
				if acount == bcount {
					break
				}
				bcount = acount
			}

//line back-dissect/back-dissect.gw:562
			countd++

//line back-dissect/back-dissect.gw:815
			if acount == 0 {

//line back-dissect/back-dissect.gw:1102
				{
					OK := true // 이 선언은 변경 파일을 쉽게 쓰게 한다
					if OK {
						count++
						fmt.Fprintf(out, "Solution %d, from", count)
						for k = 1; k <= d; k++ {
							fmt.Fprintf(out, " %d^%d", s[k], t[k])
						}
						fmt.Fprintf(out, ":\n")

//line back-dissect/back-dissect.gw:1120
						for i = 0; i < n || i <= maxrow; i++ {
							for j = 0; j < n; j++ {
								if i < n {
									out.WriteByte(byte('0' + acolor[place(i, j)]))
								} else {
									out.WriteByte(' ')
								}
							}
							if i <= maxrow {
								out.WriteString("  ")
								for j = 0; j <= maxcol; j++ {
									if bname[place(i, j)] != "" {
										out.WriteByte(byte('0' + bcolor[place(i, j)]))
									} else {
										out.WriteByte('.')
									}
								}
							}
							out.WriteByte('\n')
						}

//line back-dissect/back-dissect.gw:1112
						out.Flush()
					}
				}

//line back-dissect/back-dissect.gw:817
			} else {

//line back-dissect/back-dissect.gw:891
				var (
					curCol  *column
					curNode *node
					level   int
					bestCol *column // 가지를 칠 열
					minlen  int
				)

//line back-dissect/back-dissect.gw:819
				counte++
				if vbose > 1 {

//line back-dissect/back-dissect.gw:828
					fmt.Fprintf(os.Stderr, " which reduces to:\n")
					for i = 0; i < acount; i++ {
						printEdges(alist[i])
					}

//line back-dissect/back-dissect.gw:822
				}

//line back-dissect/back-dissect.gw:928
				for i = 0; i < acount; i++ {
					ll, l = alist[i], blist[i]
					acol[ll] = &colArray[i+i+1]
					colArray[i+i+1].name = aname[ll]
//line back-dissect/back-dissect.gw:931
					bcol[l] = &colArray[i+i+2]
					colArray[i+i+2].name = bname[l]
//line back-dissect/back-dissect.gw:932
				}
				root.prev = &colArray[acount+acount]
				root.prev.next = root
				for k = 1; k <= acount+acount; k++ {
					curCol = &colArray[k]
					curCol.head.up = &curCol.head
					curCol.head.down = &curCol.head
//line back-dissect/back-dissect.gw:938
					curCol.len = 0
					curCol.prev = &colArray[k-1]
					colArray[k-1].next = curCol
//line back-dissect/back-dissect.gw:940
				}
				for j, i = 0, 0; i < acount; i++ {
					ll = alist[i]
					for k = 0; k < alen[ll]; k++ {

//line back-dissect/back-dissect.gw:954
						l = aa[ll][k] & 0xffff
						x, y := &nodeArray[j], &nodeArray[j+1]
						x.left, x.right, x.col = y, y, acol[ll]
						y.left, y.right, y.col = x, x, bcol[l]
						x.info = aa[ll][k]>>16<<24 + l<<12 + ll
						y.info = x.info
//line back-dissect/back-dissect.gw:959
						for _, p := range [2]*node{x, y} {
							p.up = p.col.head.up
							p.col.head.up.down = p
//line back-dissect/back-dissect.gw:961
							p.col.head.up = p
							p.down = &p.col.head
//line back-dissect/back-dissect.gw:962
							p.col.len++
						}
						j += 2

//line back-dissect/back-dissect.gw:945
					}
				}

//line back-dissect/back-dissect.gw:824

//line back-dissect/back-dissect.gw:980
				level = 0
			forward:

//line back-dissect/back-dissect.gw:1062
				minlen = maxNodes
				if vbose > 2 {
					fmt.Fprintf(os.Stderr, "Level %d:", level)
				}
				for curCol = root.next; curCol != root; curCol = curCol.next {
					if vbose > 2 {
						fmt.Fprintf(os.Stderr, " %s(%d)", curCol.name, curCol.len)
					}
					if curCol.len < minlen {
						bestCol, minlen = curCol, curCol.len
					}
				}
				if vbose > 2 {
					fmt.Fprintf(os.Stderr, " branching on %s(%d)\n", bestCol.name, minlen)
				}

//line back-dissect/back-dissect.gw:983
				cover(bestCol)
				curNode = bestCol.head.down
				choice[level] = curNode
//line back-dissect/back-dissect.gw:985
			advance:
				if curNode == &bestCol.head {
					goto backup
				}
				if vbose > 1 {
					fmt.Fprintf(os.Stderr, "L%d: %s %s\n",
						level, curNode.col.name, curNode.right.col.name)
				}

//line back-dissect/back-dissect.gw:1047
				cover(curNode.right.col)

//line back-dissect/back-dissect.gw:994
				if root.next == root {

//line back-dissect/back-dissect.gw:1082
					if vbose > 1 {
						fmt.Fprintf(os.Stderr, "(a good dance)\n")
					}
					for k = 0; k <= level; k++ {
						j = choice[k].info
						acolor[j&0xfff] = j >> 24
						bcolor[(j>>12)&0xfff] = j >> 24
//line back-dissect/back-dissect.gw:1088
					}

//line back-dissect/back-dissect.gw:1102
					{
						OK := true // 이 선언은 변경 파일을 쉽게 쓰게 한다
						if OK {
							count++
							fmt.Fprintf(out, "Solution %d, from", count)
							for k = 1; k <= d; k++ {
								fmt.Fprintf(out, " %d^%d", s[k], t[k])
							}
							fmt.Fprintf(out, ":\n")

//line back-dissect/back-dissect.gw:1120
							for i = 0; i < n || i <= maxrow; i++ {
								for j = 0; j < n; j++ {
									if i < n {
										out.WriteByte(byte('0' + acolor[place(i, j)]))
									} else {
										out.WriteByte(' ')
									}
								}
								if i <= maxrow {
									out.WriteString("  ")
									for j = 0; j <= maxcol; j++ {
										if bname[place(i, j)] != "" {
											out.WriteByte(byte('0' + bcolor[place(i, j)]))
										} else {
											out.WriteByte('.')
										}
									}
								}
								out.WriteByte('\n')
							}

//line back-dissect/back-dissect.gw:1112
							out.Flush()
						}
					}

//line back-dissect/back-dissect.gw:1090
					goto recover

//line back-dissect/back-dissect.gw:996
				}
				level++
				goto forward
			backup:
				uncover(bestCol)
				if level == 0 {
					goto done
				}
				level--
				curNode = choice[level]
				bestCol = curNode.col
//line back-dissect/back-dissect.gw:1006
			recover:

//line back-dissect/back-dissect.gw:1056
				uncover(curNode.left.col)

//line back-dissect/back-dissect.gw:1008
				curNode = curNode.down
				choice[level] = curNode
//line back-dissect/back-dissect.gw:1009
				goto advance

//line back-dissect/back-dissect.gw:825
			}

//line back-dissect/back-dissect.gw:564
		done:

//line back-dissect/back-dissect.gw:404
		squarenot:
			for k = d; t[k] == 3; k-- {
				t[k] = 0
			}
			if k == 1 {
				break
			}
			t[k]++
		}

//line back-dissect/back-dissect.gw:371
	shapenot:
		for k = d; k > 0 && s[k] == m-1; k-- {
		}
		if k == 0 {
			break
		}
		for j = s[k] + 1; k <= d; k++ {
			s[k] = j
		}
	}

//line back-dissect/back-dissect.gw:62

//line back-dissect/back-dissect.gw:1154
	out.Flush()
	fmt.Fprintf(os.Stderr, "%d solutions; run stats %d,%d,%d,%d,%d,%d.\n",
		count, m, counta, countb, countc, countd, counte)

//line back-dissect/back-dissect.gw:63
}
