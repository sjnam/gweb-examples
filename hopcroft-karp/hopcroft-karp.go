//line hopcroft-karp/hopcroft-karp.gw:138
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

//line hopcroft-karp/hopcroft-karp.gw:172
const (
	maxn = 1000  // $n$은 이보다 작아야 한다
	maxt = 10000 // $t$는 이보다 작아야 한다
)

//line hopcroft-karp/hopcroft-karp.gw:178
const (
	showRounds   = 0x1  // 지금 몇 번째 판인지
	showPartials = 0x2  // 판마다의 부분 짝짓기
	showUpdates  = 0x4  // 증대 하나하나
	showDags     = 0x8  // 최단 증대 경로의 dag
	showAnswer   = 0x10 // 최대 짝짓기
	showCover    = 0x20 // 최소 꼭짓점 덮개
)

//line hopcroft-karp/hopcroft-karp.gw:188
var vbose uint = showRounds // 켜진 비트마다 곁들이는 출력이 늘어난다

//line hopcroft-karp/hopcroft-karp.gw:311
var (
	blink, glink [maxn]int               // 짝 후보 목록의 머리
	next, tip    [maxt + maxt + maxn]int // 이음줄과 어울리는 짝
)

//line hopcroft-karp/hopcroft-karp.gw:320
var mate, imate [maxn]int

//line hopcroft-karp/hopcroft-karp.gw:446
var (
	queue  [maxn]int // 너비 우선 탐색에서 본 소녀들
	iqueue [maxn]int // 앞의 |f|칸에 대한 역순열
	mark   [maxn]int // 소년이 dag의 어디에 나타나는가
	marked [maxn]int // 표시가 붙은 소년들
	dlink  int       // dag 안 짝 없는 소년 목록의 머리
)

//line hopcroft-karp/hopcroft-karp.gw:551
var boy [maxn]int // 깊이 우선 탐색에서 훑고 있는 소년들

//line hopcroft-karp/hopcroft-karp.gw:809
var inz [maxn]bool // 소녀가 $Z$ 안에 있는가

//line hopcroft-karp/hopcroft-karp.gw:150
func main() {

//line hopcroft-karp/hopcroft-karp.gw:211
	var b, f, g, i, j, k, l, m, n, p, q, qq, r, t, tt, marks, finalLevel int
	var buf string
	var in *bufio.Scanner
	var greedy bool

//line hopcroft-karp/hopcroft-karp.gw:152

//line hopcroft-karp/hopcroft-karp.gw:194
	for _, a := range os.Args[1:] {
		if a == "-g" {
			greedy = true
			continue
		}
		v, err := strconv.ParseUint(a, 0, 32)
		if err != nil {
			fmt.Fprintf(os.Stderr, "쓰는 법: %s [말수준] [-g]\n", os.Args[0])
			os.Exit(1)
		}
		vbose = uint(v)
	}

//line hopcroft-karp/hopcroft-karp.gw:153

//line hopcroft-karp/hopcroft-karp.gw:248
	in = bufio.NewScanner(os.Stdin)
	if in.Scan() {
		buf = in.Text()
	}

//line hopcroft-karp/hopcroft-karp.gw:260
	if err := in.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "행렬을 읽다가 탈이 났다: %v\n", err)
		os.Exit(7)
	}

//line hopcroft-karp/hopcroft-karp.gw:253
	n = len(buf)

//line hopcroft-karp/hopcroft-karp.gw:266
	if n == 0 {
		fmt.Fprintln(os.Stderr, "소녀가 적어도 하나는 있어야 한다!")
		os.Exit(2)
	} else if n >= maxn {
		fmt.Fprintf(os.Stderr, "나를 다시 컴파일해 다오: 소녀 %d명 이상은 감당하지 못한다!\n", maxn)
		os.Exit(2)
	}

//line hopcroft-karp/hopcroft-karp.gw:224
	for t, m = 0, 1; ; m++ {
		if m > n {
			fmt.Fprintf(os.Stderr, "소녀가 %d명뿐이니 소년이 %d명을 넘을 수 없다!\n", n, n)
			os.Exit(3)
		}

//line hopcroft-karp/hopcroft-karp.gw:285
		for j = n; j != 0; j-- {
			p = int(buf[j-1]) - '0'
			if p < 0 || p > 1 {
				fmt.Fprintf(os.Stderr, "소년 %d의 입력에 이상한 글자 `%c'가 있다!\n", m, buf[j-1])
				os.Exit(5)
			}
			if p != 0 {

//line hopcroft-karp/hopcroft-karp.gw:297
				t++
				if t >= maxt {
					fmt.Fprintf(os.Stderr, "나를 다시 컴파일해 다오: 있을 수 있는 짝 %d개 이상은 감당하지 못한다!\n", maxt)
					os.Exit(6)
				}
				tip[t] = m
				next[t] = glink[j]
				glink[j] = t

//line hopcroft-karp/hopcroft-karp.gw:293
			}
		}

//line hopcroft-karp/hopcroft-karp.gw:230
		if !in.Scan() {
			break
		}
		buf = in.Text()

//line hopcroft-karp/hopcroft-karp.gw:275
		if len(buf) != n {
			fmt.Fprintf(os.Stderr, "소년 %d에 대한 입력이 소녀 %d명을 적고 있지 않다!\n", m+1, n)
			os.Exit(4)
		}

//line hopcroft-karp/hopcroft-karp.gw:235
	}

//line hopcroft-karp/hopcroft-karp.gw:260
	if err := in.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "행렬을 읽다가 탈이 났다: %v\n", err)
		os.Exit(7)
	}

//line hopcroft-karp/hopcroft-karp.gw:237
	fmt.Fprintf(os.Stderr, "좋다, 소년 %d명, 소녀 %d명, 있을 수 있는 짝 %d개짜리 행렬을 읽었다.\n",
		m, n, t)

//line hopcroft-karp/hopcroft-karp.gw:558
	for g = 1; g <= n; g++ {
		queue[g-1] = g
		iqueue[g] = g - 1
	}

//line hopcroft-karp/hopcroft-karp.gw:154
	for r, f = 1, n; f > n-m; r++ {

//line hopcroft-karp/hopcroft-karp.gw:331
		if vbose&showRounds != 0 {
			fmt.Fprintf(os.Stderr, "%d번째 판을 시작한다...\n", r)
		}

//line hopcroft-karp/hopcroft-karp.gw:156

//line hopcroft-karp/hopcroft-karp.gw:942
		if r == 1 && greedy {

//line hopcroft-karp/hopcroft-karp.gw:921
			for g = 1; g <= n; g++ {
				for k = glink[g]; k != 0; k = next[k] {
					b = tip[k]
					if mate[b] == 0 {
						mate[b] = g
						imate[g] = b

//line hopcroft-karp/hopcroft-karp.gw:568
						f-- // |f|는 짝 없는 소녀의 수
						j = iqueue[g]
						i = queue[f]
						queue[j] = i
						iqueue[i] = j

//line hopcroft-karp/hopcroft-karp.gw:928
						break
					}
				}
			}

//line hopcroft-karp/hopcroft-karp.gw:944
			finalLevel = 0

//line hopcroft-karp/hopcroft-karp.gw:342
			if vbose&showRounds != 0 {
				fmt.Fprintf(os.Stderr, " ... 이제 %d쌍이 짝지어졌다 (등급 %d).\n", n-f, finalLevel+1)
			}
			if vbose&showPartials != 0 {

//line hopcroft-karp/hopcroft-karp.gw:325
				for p = 1; p <= m; p++ {
					fmt.Fprintf(os.Stderr, " %d", mate[p])
				}
				fmt.Fprintln(os.Stderr)

//line hopcroft-karp/hopcroft-karp.gw:347
			}

//line hopcroft-karp/hopcroft-karp.gw:946
			continue
		}

//line hopcroft-karp/hopcroft-karp.gw:157

//line hopcroft-karp/hopcroft-karp.gw:379
		finalLevel, tt = -1, t
		marks, l, i, q = 0, 0, 0, f
		for {
			qq = q
			for ; i < qq; i++ {
				g = queue[i]

//line hopcroft-karp/hopcroft-karp.gw:394
				for k = glink[g]; k != 0; k = next[k] {
					b = tip[k]
					p = mark[b]
					if p == 0 {

//line hopcroft-karp/hopcroft-karp.gw:420
						if finalLevel >= 0 && mate[b] != 0 {
							continue
						} else if finalLevel < 0 && mate[b] == 0 {
							finalLevel, dlink, q = l, 0, qq
						}
						mark[b] = l + 1
						marked[marks] = b
						marks++
						blink[b] = 0
						if mate[b] != 0 {
							queue[q] = mate[b]
							q++
						} else {

//line hopcroft-karp/hopcroft-karp.gw:437
							if vbose&showDags != 0 {
								fmt.Fprintf(os.Stderr, " top->%d\n", b)
							}
							tt++
							tip[tt] = b
							next[tt] = dlink
							dlink = tt

//line hopcroft-karp/hopcroft-karp.gw:434
						}

//line hopcroft-karp/hopcroft-karp.gw:399
					} else if p <= l {
						continue
					}

//line hopcroft-karp/hopcroft-karp.gw:408
					if vbose&showDags != 0 {
						fmt.Fprintf(os.Stderr, " %d->%d=>%d\n", b, g, imate[g])
					}
					tt++
					tip[tt] = g
					next[tt] = blink[b]
					blink[b] = tt

//line hopcroft-karp/hopcroft-karp.gw:403
				}

//line hopcroft-karp/hopcroft-karp.gw:386
			}
			if q == qq {
				break // 다음 층으로 넘길 것이 없다
			}
			l++
		}

//line hopcroft-karp/hopcroft-karp.gw:158
		if finalLevel < 0 {
			break // 증대 경로가 없다
		}

//line hopcroft-karp/hopcroft-karp.gw:474
		for dlink != 0 {
			b, dlink = tip[dlink], next[dlink]
			l = finalLevel
			boy[l] = b

//line hopcroft-karp/hopcroft-karp.gw:488
			for {
				if blink[b] != 0 {

//line hopcroft-karp/hopcroft-karp.gw:504
					g = tip[blink[b]]
					blink[b] = next[blink[b]]
					if imate[g] == 0 {

//line hopcroft-karp/hopcroft-karp.gw:520
						if l != 0 {
							fmt.Fprintln(os.Stderr, "어리둥절하다!")
						} // 짝 없는 소녀는 $0$층에만 있어야 한다

//line hopcroft-karp/hopcroft-karp.gw:568
						f-- // |f|는 짝 없는 소녀의 수
						j = iqueue[g]
						i = queue[f]
						queue[j] = i
						iqueue[i] = j

//line hopcroft-karp/hopcroft-karp.gw:524
						for {

//line hopcroft-karp/hopcroft-karp.gw:542
							if vbose&showUpdates != 0 {
								head := " 짝"
								if l != 0 {
									head = ","
								}
								fmt.Fprintf(os.Stderr, "%s %d-%d", head, b, g)
							}

//line hopcroft-karp/hopcroft-karp.gw:526
							mark[b] = -1
							j = mate[b]
							mate[b] = g
							imate[g] = b
							if j == 0 {
								break // |b|에게 짝이 없었다
							}
							l++
							g, b = j, boy[l]
						}
						if vbose&showUpdates != 0 {
							fmt.Fprintln(os.Stderr)
						}
						break

//line hopcroft-karp/hopcroft-karp.gw:508
					}
					if mark[imate[g]] >= 0 {
						b, l = imate[g], l-1
						boy[l] = b
					}
					continue

//line hopcroft-karp/hopcroft-karp.gw:491
				}
				l++
				if l > finalLevel {
					break // 이 갈래에는 증대 경로가 없다
				}
				b = boy[l] // 한 층 물러선다
			}

//line hopcroft-karp/hopcroft-karp.gw:479
		}

//line hopcroft-karp/hopcroft-karp.gw:455
		for marks != 0 {
			marks--
			mark[marked[marks]] = 0
		}

//line hopcroft-karp/hopcroft-karp.gw:162

//line hopcroft-karp/hopcroft-karp.gw:342
		if vbose&showRounds != 0 {
			fmt.Fprintf(os.Stderr, " ... 이제 %d쌍이 짝지어졌다 (등급 %d).\n", n-f, finalLevel+1)
		}
		if vbose&showPartials != 0 {

//line hopcroft-karp/hopcroft-karp.gw:325
			for p = 1; p <= m; p++ {
				fmt.Fprintf(os.Stderr, " %d", mate[p])
			}
			fmt.Fprintln(os.Stderr)

//line hopcroft-karp/hopcroft-karp.gw:347
		}

//line hopcroft-karp/hopcroft-karp.gw:163
	}

//line hopcroft-karp/hopcroft-karp.gw:353
	if f == n-m {
		r-- // 마지막 판은 돌지 않았다
	}
	fmt.Fprintf(os.Stderr, "크기 %d짜리 최대 짝짓기를 %d판 만에 찾았다.\n", n-f, r)
	if vbose&showAnswer != 0 {

//line hopcroft-karp/hopcroft-karp.gw:325
		for p = 1; p <= m; p++ {
			fmt.Fprintf(os.Stderr, " %d", mate[p])
		}
		fmt.Fprintln(os.Stderr)

//line hopcroft-karp/hopcroft-karp.gw:359
	}
	if vbose&showCover != 0 {

//line hopcroft-karp/hopcroft-karp.gw:780
		fmt.Fprintf(os.Stderr, "크기 %d짜리 최소 꼭짓점 덮개:", n-f)
		if f == n-m {

//line hopcroft-karp/hopcroft-karp.gw:789
			for b = 1; b <= m; b++ {
				fmt.Fprintf(os.Stderr, " b%d", b)
			}

//line hopcroft-karp/hopcroft-karp.gw:783
		} else {

//line hopcroft-karp/hopcroft-karp.gw:794
			for i = 0; i < q; i++ {
				inz[queue[i]] = true
			}
			for b = 1; b <= m; b++ {
				if mark[b] != 0 {
					fmt.Fprintf(os.Stderr, " b%d", b)
				}
			}
			for g = 1; g <= n; g++ {
				if !inz[g] {
					fmt.Fprintf(os.Stderr, " g%d", g)
				}
			}

//line hopcroft-karp/hopcroft-karp.gw:785
		}
		fmt.Fprintln(os.Stderr)

//line hopcroft-karp/hopcroft-karp.gw:362
	}

//line hopcroft-karp/hopcroft-karp.gw:165
}
