//line matula/matula.gw:183
package main

import (
	"fmt"
	"os"
)

//line matula/matula.gw:209
const (
	maxn        = 62          // 입력 방식을 바꾸면 훨씬 키울 수 있다
	maxg        = 2 * maxn    // 소녀 수의 상한
	maxt        = maxn * maxg // 이분 그래프 변 수의 상한
	suboverhead = 10          // 함수 부름마다 매기는 mem
)

//line matula/matula.gw:272
type node struct {
	child int // 내 첫 아들은 누구인가
	sib   int // 부모의 다음 아들은 누구인가
	deg   int // 부모까지 넣어 이웃이 몇인가
	arc   int // 나에게서 부모로 가는 이음줄은 몇 번 호인가
}

//line matula/matula.gw:217
var (
	mems  int64 // 메모리를 짚은 횟수
	imems int64 // 그 가운데 입력에 든 것
)

//line matula/matula.gw:263
var sarg, targ string // 명령줄에서 받은 두 나무

//line matula/matula.gw:280
var (
	snode [maxn]node // $S$의 마디 $m$개
	tnode [maxn]node // $T$의 마디 $n$개
)

//line matula/matula.gw:492
var (
	head   [maxn]int        // 차수별 목록의 머리
	maxdeg int              // 보아 온 최대 차수
	thresh [maxn + 1]int    // 차수가 큰 마디의 호가 어디서 시작하는가
	vert   [maxn + maxn]int // 호마다 그 출발 꼭짓점
	uert   [maxn + maxn]int // 호마다 그 도착 꼭짓점
	dual   [maxn + maxn]int // 호마다 그 쌍대
	emax   int              // 호의 총수
)

//line matula/matula.gw:630
var sol [maxn][maxg]int // 지휘부의 행렬

//line matula/matula.gw:794
var (
	blink  [maxn]int // 소년마다 dag에서 나가는 첫 화살
	glink  [maxg]int // 소녀마다 짝 후보 목록의 머리
	next   [maxt + maxt + maxn]int
	tip    [maxt + maxt + maxn]int
	mate   [maxn]int
	imate  [maxg]int
	queue  [maxg]int // 너비 우선 탐색에서 본 소녀들
	iqueue [maxg]int // 앞의 |f|칸에 대한 역순열
	mark   [maxn]int // 소년이 dag의 어디에 나타나는가
	marked [maxn]int // 표시가 붙은 소년들
	dlink  int       // dag 안 짝 없는 소년 목록의 머리
	boy    [maxn]int // 깊이 우선 탐색에서 훑고 있는 소년들
)

//line matula/matula.gw:949
var (
	solx [maxn][maxg]int // 이분 짝짓기의 |imate| 정보
	soly [maxn][maxg]int // 마지막 dag의 정보
)

//line matula/matula.gw:1076
var solarc [maxn]int // 답에서 열쇠가 되는 호들

//line matula/matula.gw:226
func decode(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'z':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'Z':
		return int(c-'A') + 36
	}
	return -1
}

func encode(p int) byte {
	switch {
	case p < 10:
		return byte(p) + '0'
	case p < 36:
		return byte(p-10) + 'a'
	case p < 62:
		return byte(p-36) + 'A'
	}
	return '?'
}

//line matula/matula.gw:376
func fixdeg(p int) {
	var d, q int
	mems += suboverhead
	for mems, d, q = mems+1, 1, tnode[p].child; q != 0; mems, d, q = mems+1, d+1, tnode[q].sib {
		fixdeg(q)
	}
	if p != 0 { // |p|는 뿌리가 아니다. 부모까지 넣어 이웃이 |d|명이다
		mems += 3
		tnode[p].arc, tnode[p].deg, head[d] = head[d], d, p
	} else { // 뿌리는 잠시 $-1$이라는 이름으로 부른다
		mems += 3
		tnode[0].arc, tnode[0].deg, head[d-1] = head[d-1], d-1, -1
	}
}

//line matula/matula.gw:541
func solve(p int) int {

//line matula/matula.gw:556
	var b, e, f, g, gg, i, j, k, l, m, n, q, r, t, tt, pp, qq int
	var finalLevel, marks, verdict, z int

//line matula/matula.gw:543
	mems += suboverhead
	mems++
	q = snode[p].child
	if q == 0 {

//line matula/matula.gw:560
		for e = 0; e < emax; e++ {
			mems++
			sol[p][e] = 1
		}
		return emax

//line matula/matula.gw:548
	}

//line matula/matula.gw:569
	for r = 0; q != 0; mems, r, q = mems+1, r+1, snode[q].sib {
		z = solve(q)
		if z <= 0 {
			if z != 0 {
				return z
			}
			return -q
		}
	}

//line matula/matula.gw:550

//line matula/matula.gw:582
	mems++
	for z, e = 0, 0; e < thresh[r+1]; e++ {
		mems++
		sol[p][e] = 0
	}

//line matula/matula.gw:551

//line matula/matula.gw:592
	for n = r + 1; e < emax; e += n {

//line matula/matula.gw:603
		for {
			mems++
			if e != thresh[n+1] {
				break
			}
			n++
		}

//line matula/matula.gw:594
		verdict = 0

//line matula/matula.gw:661
		for g = e; g < e+n; g++ {
			mems += 4
			glink[g], imate[g] = 0, 0
			queue[g-e], iqueue[g] = g, g-e
		}
		f = n

//line matula/matula.gw:650
		for mems, t, m, b = mems+1, 0, 0, snode[p].child; b != 0; mems, b = mems+1, snode[b].sib {

//line matula/matula.gw:677
			for g = e; g < e+n; g++ {
				mems += 2
				if sol[b][dual[g]] == 0 {
					break
				}
			}
			if g == e+n {
				continue // |b|는 아무 데나 맞으니 뺀다
			}
			mems += 2
			m++
			mate[b], mark[b] = 0, 0

//line matula/matula.gw:695
			for k, gg = t, e; gg < g; gg++ {
				mems += 4
				t++
				tip[t], next[t], glink[gg] = b, glink[gg], t
			}
			for g++; g < e+n; g++ {
				mems += 2
				if sol[b][dual[g]] != 0 {
					mems += 4
					t++
					tip[t], next[t], glink[g] = b, glink[g], t
				}
			}

//line matula/matula.gw:690
			if k == t {
				verdict = -1 // |b|는 어디에도 못 맞는다
			}

//line matula/matula.gw:652
			if verdict != 0 {
				break
			}
		}
		if verdict == 0 && m == 0 {
			verdict = 1 // 소년마다 아무 소녀나 좋다
		}

//line matula/matula.gw:596
		if verdict == 0 {

//line matula/matula.gw:715
			for {

//line matula/matula.gw:735
				finalLevel, tt = -1, t
				marks, l, i, q = 0, 0, 0, f
				for {
					qq = q
					for ; i < qq; i++ {
						mems++
						g = queue[i]

//line matula/matula.gw:751
						for mems, k = mems+1, glink[g]; k != 0; mems, k = mems+1, next[k] {
							mems += 2
							b = tip[k]
							pp = mark[b]
							if pp == 0 {

//line matula/matula.gw:769
								if finalLevel >= 0 {
									mems++
									if mate[b] != 0 {
										continue
									}
								} else {
									mems++
									if mate[b] == 0 {
										finalLevel, dlink, q = l, 0, qq
									}
								}
								mems += 3
								mark[b], marked[marks], blink[b] = l+1, b, 0
								marks++
								if mate[b] != 0 {
									mems += 2
									queue[q] = mate[b]
									q++
								} else {
									mems += 2
									tt++
									tip[tt], next[tt], dlink = b, dlink, tt
								}

//line matula/matula.gw:757
							} else if pp <= l {
								continue
							}
							mems += 4
							tt++
							tip[tt], next[tt], blink[b] = g, blink[b], tt
						}

//line matula/matula.gw:743
					}
					if q == qq {
						break // 다음 층으로 넘길 것이 없다
					}
					l++
				}

//line matula/matula.gw:717
				if finalLevel < 0 {
					break // 증대 경로가 없다
				}

//line matula/matula.gw:814
				for dlink != 0 {
					mems += 2
					b, dlink = tip[dlink], next[dlink]
					l = finalLevel
					mems++
					boy[l] = b

//line matula/matula.gw:825
					for {
						mems++
						if blink[b] != 0 {

//line matula/matula.gw:839
							mems += 3
							g = tip[blink[b]]
							blink[b] = next[blink[b]]
							mems++
							if imate[g] == 0 {

//line matula/matula.gw:857
								if l != 0 {
									fmt.Fprintln(os.Stderr, "어리둥절하다!")
								} // 짝 없는 소녀는 $0$층에만 있어야 한다

//line matula/matula.gw:876
								f-- // |f|는 짝 없는 소녀의 수
								mems++
								j = iqueue[g] // |g|가 |queue|의 어디에 있는가
								mems += 3
								i = queue[f]
								queue[j] = i
								iqueue[i] = j

//line matula/matula.gw:861
								for {
									mems++
									mark[b] = -1
									mems += 3
									j, mate[b], imate[g] = mate[b], g, b
									if j == 0 {
										break // |b|에게 짝이 없었다
									}
									mems++
									l++
									g, b = j, boy[l]
								}
								break

//line matula/matula.gw:845
							}
							mems++
							if mark[imate[g]] >= 0 {
								b, l = imate[g], l-1
								mems++
								boy[l] = b
							}
							continue

//line matula/matula.gw:829
						}
						l++
						if l > finalLevel {
							break
						}
						mems++
						b = boy[l] // 한 층 물러선다
					}

//line matula/matula.gw:821
				}

//line matula/matula.gw:885
				for marks != 0 {
					mems += 2
					marks--
					mark[marked[marks]] = 0
				}

//line matula/matula.gw:721
			}
			if f == n-m {

//line matula/matula.gw:911
				for k = 0; k < n; k++ {
					mems++
					sol[p][e+k] = 0
				}
				for k = 0; k < q; k++ {
					mems += 3
					z++
					sol[p][queue[k]] = 1
				}

//line matula/matula.gw:934
				for g = e; g < e+n; g++ {
					mems += 2
					solx[p][g] = imate[g]
				}
				for k = 0; k < q; k++ {
					mems++
					g = queue[k]
					mems++
					if imate[g] != 0 {
						mems += 4
						soly[p][g] = tip[blink[imate[g]]]
					}
				}

//line matula/matula.gw:724
			} else {
				verdict = -1
			}

//line matula/matula.gw:598
		}

//line matula/matula.gw:616
		if verdict > 0 {
			for k = 0; k < n; k++ {
				mems++
				sol[p][e+k] = 1
			}
			z += n
		} else if verdict < 0 {
			for k = 0; k < n; k++ {
				mems++
				sol[p][e+k] = 0
			}
		}

//line matula/matula.gw:600
	}

//line matula/matula.gw:552
	return z
}

//line matula/matula.gw:195
func main() {

//line matula/matula.gw:251
	var d, e, g, k, m, n, p, q, v, z int

//line matula/matula.gw:197

//line matula/matula.gw:254
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "쓰는 법: %s S의부모들 T의부모들\n", os.Args[0])
		os.Exit(1)
	}
	sarg, targ = os.Args[1], os.Args[2]

//line matula/matula.gw:289
	mems++
	if sarg[0] != '.' {
		fmt.Fprintln(os.Stderr, "S의 뿌리는 부모가 `.'이어야 한다!")
		os.Exit(10)
	}
	for m = 1; ; m++ {
		mems++
		if m >= len(sarg) {
			break
		}

//line matula/matula.gw:303
		if m == maxn {
			fmt.Fprintf(os.Stderr, "미안하다, S의 마디는 많아야 %d개다!\n", maxn)
			os.Exit(11)
		}
		p = decode(sarg[m])

//line matula/matula.gw:315
		if p < 0 {
			fmt.Fprintf(os.Stderr, "S에 이상한 글자 `%c'가 있다!\n", sarg[m])
			os.Exit(12)
		}
		if p >= m {
			fmt.Fprintf(os.Stderr, "%c의 부모는 %c보다 작아야 한다!\n", encode(m), encode(m))
			os.Exit(13)
		}
		if p == 0 && m > 1 {
			fmt.Fprintln(os.Stderr, "S의 뿌리는 아들이 하나뿐이어야 한다!")
			os.Exit(13)
		}

//line matula/matula.gw:309
		mems += 2
		q, snode[p].child = snode[p].child, m // |m|이 첫 아들이 된다
		mems++
		snode[m].sib = q

//line matula/matula.gw:300
	}

//line matula/matula.gw:331
	mems++
	if targ[0] != '.' {
		fmt.Fprintln(os.Stderr, "T의 뿌리는 부모가 `.'이어야 한다!")
		os.Exit(20)
	}
	for n = 1; ; n++ {
		mems++
		if n >= len(targ) {
			break
		}

//line matula/matula.gw:348
		if n == maxn {
			fmt.Fprintf(os.Stderr, "미안하다, T의 마디는 많아야 %d개다!\n", maxn)
			os.Exit(21)
		}
		p = decode(targ[n])
		if p < 0 {
			fmt.Fprintf(os.Stderr, "T에 이상한 글자 `%c'가 있다!\n", targ[n])
			os.Exit(22)
		}
		if p >= n {
			fmt.Fprintf(os.Stderr, "%c의 부모는 %c보다 작아야 한다!\n", encode(n), encode(n))
			os.Exit(23)
		}
		mems += 2
		q, tnode[p].child = tnode[p].child, n
		mems++
		tnode[n].sib = q

//line matula/matula.gw:342
	}

//line matula/matula.gw:394
	fixdeg(0)
	for d, e = 1, 0; e < 2*n-2; d++ {
		mems++
		thresh[d] = e
		for mems, p = mems+1, head[d]; p != 0; e, p = e+d, q {
			if p < 0 {
				p = 0
			}
			mems += 2
			q, tnode[p].arc = tnode[p].arc, e
		}
	}

//line matula/matula.gw:460
	for maxdeg, emax = d-1, e; d < m || d <= maxdeg+1; d++ {
		mems++
		thresh[d] = emax
	}

//line matula/matula.gw:469
	for p = 0; p < n; p++ {
		mems += 2
		e = tnode[p].arc
		if p == 0 {
			e--
		}
		for q = tnode[p].child; q != 0; mems, q = mems+1, tnode[q].sib {

//line matula/matula.gw:481
			mems += 3
			e++
			a := tnode[q].arc
			dual[a], dual[e] = e, a
			mems += 4
			vert[e], uert[a] = p, p
			uert[e], vert[a] = q, q

//line matula/matula.gw:477
		}
	}

//line matula/matula.gw:344
	fmt.Fprintf(os.Stderr, "좋다, S의 마디 %d개와 T의 마디 %d개를 얻었다. 최대 차수는 %d.\n",
		m, n, maxdeg)

//line matula/matula.gw:198
	imems, mems = mems, 0
	if m > n {
		fmt.Fprintln(os.Stderr, "마디 수가 m > n이니 답이 없다!")
	} else {
		z = solve(1)

//line matula/matula.gw:966
		if z < 0 {
			fmt.Fprintf(os.Stderr, "실패. 마디 %c와 그 부모조차 심을 수 없다.\n", encode(-z))
		} else {
			fmt.Fprintf(os.Stderr, "마디 1의 심기를 붙들어 맬 자리가 %d곳 있다.\n", z)
			if z != 0 {

//line matula/matula.gw:983
				for e = emax - 1; ; e-- {
					mems++
					if sol[1][e] != 0 {
						break
					}
				}
				mems += 2
				solarc[1] = e
				for p = 1; p < m; p++ {
					mems++
					if snode[p].child != 0 {

//line matula/matula.gw:1000
						for q = snode[p].child; q != 0; mems, q = mems+1, snode[q].sib {
							mems++
							mate[q] = 0
						}
						mems += 2
						z = solarc[p]
						v = vert[z]
						mems++
						e, n = tnode[v].arc, tnode[v].deg
						for g = e; g < e+n; g++ {
							mems += 3
							q = solx[p][g]
							imate[g] = q
							mate[q] = g
						}

//line matula/matula.gw:1050
						for k, g = 0, z; ; k = q {
							mems++
							q = imate[g]
							if q == 0 {
								break
							}
							mems++
							imate[g] = k
							mems++
							g = soly[p][g]
							mems++
							mate[q] = g
						}
						mems++
						imate[g] = k

//line matula/matula.gw:1019
						mems++
						g = e
						for q = snode[p].child; q != 0; mems, q = mems+1, snode[q].sib {
							mems++
							if mate[q] != 0 {
								mems += 2
								solarc[q] = dual[mate[q]]
							} else {

//line matula/matula.gw:1032
								for {
									if g != z {
										mems++
										if imate[g] == 0 {
											break
										}
									}
									g++
								}
								mems += 2
								solarc[q] = dual[g]
								g++

//line matula/matula.gw:1028
							}
						}

//line matula/matula.gw:995
					}
				}

//line matula/matula.gw:1067
				mems += 2
				fmt.Printf("%c", encode(uert[solarc[1]]))
				for p = 1; p < m; p++ {
					mems += 2
					fmt.Printf(" %c", encode(vert[solarc[p]]))
				}
				fmt.Println()

//line matula/matula.gw:972
			}
		}

//line matula/matula.gw:204
	}
	fmt.Fprintf(os.Stderr, "모두 해서 %d+%d mem.\n", imems, mems)
}
