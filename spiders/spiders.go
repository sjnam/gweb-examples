//line spiders/spiders.gw:132
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const maxn = 100

//line spiders/spiders.gw:207
var (
	par          [maxn]int // 노드 $k$의 어버이
	sign         [maxn]int // $|par|[k]\to k$면 $0$, $|par|[k]\from k$면 $1$
	scope        [maxn]int // 거미 $k$의 오른쪽 끝
	stack        [maxn]int // 아직 |scope|가 정해지지 않은 정점들
	rchild, lsib [maxn]int // 훑고 다니기 위한 나무 링크
	n            int       // 입력 그래프의 크기
	verbose      int       // 출력이 얼마나 수다스러울지
)

//line spiders/spiders.gw:541
var (
	ppro, npro [maxn]int // 시조
	prev       [maxn]int // 같은 시조의 목록에서 하나 앞
	ptr        [maxn]int // 그 목록 위를 흘러가는 포인터
	umax, vmax [maxn]int // $U_k$와 $V_k$의 가장 오른쪽 원소
)

//line spiders/spiders.gw:632
var (
	umin, vmin   [maxn]int // $U_k$와 $V_k$에서 가장 작은 것
	ueven, veven [maxn]int // $U_k$와 $V_k$에서 $n$이 짝수인 가장 작은 것
	bit          [maxn]int // 지금의 라벨링
)

//line spiders/spiders.gw:856
var (
	left, right          [maxn]int // 활동 목록에서의 이웃
	bstart               [maxn]int // 여기서 끝나는 블록의 시작
	umaxscope, vmaxscope [maxn]int // |bit[k]|가 바뀔 때 살아남는 가장 큰 노드
	firstdeep, lastdeep  [maxn]int // 첫/마지막 라벨링에서 가장 깊은 활동 자손
	middeep0, middeep1   [maxn]int // 두 전이 라벨링에서의 같은 것
	flag                 [maxn]int // 넣기나 빼기가 밀려 있으면 $0$이 아니다
	focus                [maxn]int // 누가 깨어 있는지를 담은 포인터
)

//line spiders/spiders.gw:1245
var (
	count  int       // 지금까지 찾은 라벨링의 개수
	asleep [maxn]int // 잠들었거나 목록에 없는 노드
)

//line spiders/spiders.gw:677
func setfirst(k int) {
	bit[k] = 0
	for j := rchild[k]; j != 0; j = lsib[j] {
		odd := ueven[k] >= j // $\delta_{jk}$가 홀수인가?
		if sign[j] == 0 {
			if odd {
				setfirst(j)
			} else {
				setlast(j)
			}
		} else if odd {
			setmid(j, 0) // 미묘한 대목에 따라
		} else {
			setfirst(j) // 모든 $i\in U_j$에 대해 $\delta_{ik}$가 짝수다
		}
	}
}

//line spiders/spiders.gw:698
func setlast(k int) {
	bit[k] = 1
	for j := rchild[k]; j != 0; j = lsib[j] {
		odd := veven[k] >= j
		if sign[j] == 1 {
			if odd {
				setlast(j)
			} else {
				setfirst(j)
			}
		} else if odd {
			setmid(j, 1) // 미묘한 대목의 쌍대에 따라
		} else {
			setlast(j)
		}
	}
}

//line spiders/spiders.gw:721
func setmid(k, b int) {
	bit[k] = b
	for j := rchild[k]; j != 0; j = lsib[j] {
		if sign[j] == 0 {
			setlast(j)
		} else {
			setfirst(j)
		}
	}
}

//line spiders/spiders.gw:1051
func fixup(k, l int) {
	flag[l] = 0
	if k > 0 {

//line spiders/spiders.gw:1064
		j := bstart[k]
		left[j] = left[l]
		right[left[l]] = j
		left[l] = k
		right[k] = l
		plant(true, j)
		return

//line spiders/spiders.gw:1055
	}

//line spiders/spiders.gw:1076
	k = -k
	j := bstart[k]
	i := lsib[j]
	if left[l] != k {
		fmt.Printf("이런, fixup(%d,%d)가 헷갈렸다!\n", -k, l) // 일어날 리 없다
	}
	if i != 0 && sign[i] != sign[k] &&
		((sign[i] == 0 && vmax[i] == 0) || (sign[i] == 1 && umax[i] == 0)) {

//line spiders/spiders.gw:1091
		left[l] = i
		right[i] = l
		m := bstart[i]
		left[m] = left[j]
		right[left[m]] = m
		plant(true, m)
		return

//line spiders/spiders.gw:1085
	}
	left[l] = left[j]
	right[left[j]] = l
	plant(false, j)

//line spiders/spiders.gw:1057
}

//line spiders/spiders.gw:1112
func plant(ins bool, j int) {
	i := lsib[j]
	if i == 0 {
		return
	}
	same := sign[i] == sign[j]
	m := vmin[i]
	if sign[i] == 1 {
		m = umin[i]
	}
	if m < maxn {
		j = m
	}
	if same != ins {
		i = -i // 그다음 손질은 빼기다
	}
	flag[j] = i
}

//line spiders/spiders.gw:1327
func die(format string, a ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", a...)
	os.Exit(1)
}

//line spiders/spiders.gw:146
func main() {

//line spiders/spiders.gw:221
	var j, k, l int

//line spiders/spiders.gw:148

//line spiders/spiders.gw:244
	args := os.Args[1:]
	if len(args) < 1 || len(args) > 2 {
		die("사용법: spiders 그래프명세 [수다정도]")
	}
	if len(args) == 2 {
		v, err := strconv.Atoi(args[1])
		if err != nil {
			die("수다정도는 정수여야 한다: `%s'", args[1])
		}
		verbose = v
	}
	spec := args[0]

//line spiders/spiders.gw:228
	for c := 0; c < len(spec); c++ {
		switch spec[c] {
		case '.':

//line spiders/spiders.gw:258
			if n == maxn-1 {
				die("미안하지만 정점은 %d개까지만 다룰 수 있다!", maxn-1)
			}
			n++
			stack[j] = n
			j++

//line spiders/spiders.gw:232
		case '+', '-':

//line spiders/spiders.gw:268
			if j < 2 {
				die("파싱 오류: `%s'는 `.'로 시작해야 한다!", spec[c:])
			}
			j--
			k, l = stack[j], stack[j-1]
			if spec[c] == '+' {
				sign[k] = 1
			} else {
				sign[k] = 0
			}
			par[k], lsib[k], rchild[l] = l, rchild[l], k
			scope[k] = n

//line spiders/spiders.gw:234
		default:
			die("파싱 오류: `%s'는 `.'나 `+'나 `-'로 시작해야 한다!", spec[c:])
		}
	}
	if n == 0 {
		die("정점이 하나도 없다!")
	}

//line spiders/spiders.gw:286
	scope[0], sign[0] = n, 1
	j--
	rchild[0] = stack[j]
	for k = n; j >= 0; j-- {
		l = stack[j]
		scope[l] = k
		k = l - 1
		if j > 0 {
			lsib[l] = stack[j-1]
		}
	}

//line spiders/spiders.gw:149

//line spiders/spiders.gw:447
	for j = 1; j <= n; j++ {
		k = par[j]
		if sign[j] == 0 {
			ppro[j], npro[j] = j, npro[k]
			if k != 0 {
				prev[j] = umax[ppro[k]]
				umax[ppro[k]] = j
			} else {
				prev[j] = lsib[j] // $j$가 뿌리일 때의 특별한 경우
			}
		} else {
			npro[j], ppro[j] = j, ppro[k]
			prev[j] = vmax[npro[k]]
			vmax[npro[k]] = j
		}
	}

//line spiders/spiders.gw:471
	lsib[0] = -1     // 보초
	ptr[0] = vmax[0] // 이 포인터가 $V_0$ 위를 흘러간다
	umax[0] = rchild[0]
	for j = rchild[0]; ; {

//line spiders/spiders.gw:484
		if sign[j] == 0 {
			ptr[j] = umax[j] // 이 포인터가 $U_j$ 위를 흘러간다
			k = npro[j]
		} else {
			ptr[j] = vmax[j]
			k = ppro[j]
		}
		l = ptr[k]
		for l > scope[j] {
			l = prev[l]
		}
		ptr[k] = l
		if l > j {
			if sign[j] == 0 {
				vmax[j] = l
			} else {
				umax[j] = l
			}
		}

//line spiders/spiders.gw:476

//line spiders/spiders.gw:508
		if rchild[j] != 0 {
			j = rchild[j]
		} else {
			for lsib[j] == 0 {
				j = par[j]
			}
			j = lsib[j]
			if j < 0 {
				break
			}
		}

//line spiders/spiders.gw:477
	}

//line spiders/spiders.gw:588
	for k = 0; k <= n; k++ {
		ueven[k], veven[k], umin[k], vmin[k] = maxn, maxn, maxn, maxn
	}
	for j = n; j > 0; j-- {

//line spiders/spiders.gw:601
		k = ppro[j]
		if umin[k] <= scope[j] {
			umin[j] = umin[k]
		}
		if ueven[k] <= scope[j] {
			ueven[j] = ueven[k]
		}
		k = npro[j]
		if vmin[k] <= scope[j] {
			vmin[j] = vmin[k]
		}
		if veven[k] <= scope[j] {
			veven[j] = veven[k]
		}

//line spiders/spiders.gw:593

//line spiders/spiders.gw:617
		even := (ueven[j] < maxn) == (veven[j] < maxn) // $n_j$가 짝수인가?
		k = par[j]
		if sign[j] == 0 {
			umin[ppro[k]] = j
			if even {
				ueven[ppro[k]] = j
			}
		} else {
			vmin[npro[k]] = j
			if even {
				veven[npro[k]] = j
			}
		}

//line spiders/spiders.gw:594
	}
	ueven[0] = maxn

//line spiders/spiders.gw:831
	for k = n; k != 0; k-- {
		j = lsib[k]
		if j != 0 {
			left[k], right[j] = j, k
		} else {

//line spiders/spiders.gw:846
			for j, l = k, k; j != 0; j = right[j] {
				if right[j] != 0 && sign[j] == sign[right[j]] &&
					((sign[j] == 0 && vmax[j] == 0) || (sign[j] == 1 && umax[j] == 0)) {
					continue
				}
				bstart[j] = l
				l = right[j]
			}

//line spiders/spiders.gw:837
		}

//line spiders/spiders.gw:950
		df, dl, d0, d1 := 0, 0, 0, 0
		for j = rchild[k]; j != 0; j = lsib[j] {
			uodd, vodd := ueven[k] >= j, veven[k] >= j
			if sign[j] == 0 {

//line spiders/spiders.gw:976
				if uodd {
					df = max(df, j, firstdeep[j])
				} else {
					df = max(df, j, lastdeep[j])
				}
				if vodd {
					dl = max(dl, middeep1[j])
				} else {
					dl = max(dl, lastdeep[j])
				}
				d0 = max(d0, j, lastdeep[j])
				d1 = max(d1, lastdeep[j])

//line spiders/spiders.gw:955
			} else {

//line spiders/spiders.gw:992
				if uodd {
					df = max(df, middeep0[j])
				} else {
					df = max(df, firstdeep[j])
				}
				if vodd {
					dl = max(dl, j, lastdeep[j])
				} else {
					dl = max(dl, j, firstdeep[j])
				}
				d0 = max(d0, firstdeep[j])
				d1 = max(d1, j, firstdeep[j])

//line spiders/spiders.gw:957
			}
		}
		firstdeep[k], lastdeep[k] = df, dl
		middeep0[k], middeep1[k] = d0, d1
		umaxscope[k], vmaxscope[k] = k, k
		if d0 != 0 {
			umaxscope[k] = d0
		}
		if d1 != 0 {
			vmaxscope[k] = d1
		}

//line spiders/spiders.gw:839
	}

//line spiders/spiders.gw:150

//line spiders/spiders.gw:1136
	setfirst(0) // $|bit|[1]\ldots|bit|[n]$의 처음 값을 만든다
	for l, k = 0, 0; k <= n; k++ {
		focus[k] = k
		if sign[k] == bit[par[k]] {
			right[l], left[k] = k, l
			l = k
		}
	}
	right[l], left[0] = 0, l // 맨 오른쪽 노드를 고리에 이어 붙인다

//line spiders/spiders.gw:1153
	if verbose > 1 {

//line spiders/spiders.gw:1308
		for k = 0; k <= n; k++ {
			c := '+'
			if sign[k] == 1 {
				c = '-'
			}
			fmt.Printf("%d(%c): scope=%d, par=%d, rchild=%d, lsib=%d,",
				k, c, scope[k], par[k], rchild[k], lsib[k])
			fmt.Printf(" ppro=%d, npro=%d, prev=%d, bstart=%d\n",
				ppro[k], npro[k], prev[k], bstart[k])
			fmt.Printf(" umin=%d, ueven=%d, umax=%d, umaxscope=%d,",
				umin[k], ueven[k], umax[k], umaxscope[k])
			fmt.Printf(" vmin=%d, veven=%d, vmax=%d, vmaxscope=%d\n",
				vmin[k], veven[k], vmax[k], vmaxscope[k])
			fmt.Printf(" firstdeep=%d, lastdeep=%d, middeep0=%d, middeep1=%d\n",
				firstdeep[k], lastdeep[k], middeep0[k], middeep1[k])
		}

//line spiders/spiders.gw:1155
	}
	done := false
	for {
		count++
		if verbose >= 0 {

//line spiders/spiders.gw:1254
			var b strings.Builder
			for k = 1; k <= n; k++ {
				b.WriteByte(byte('0' + bit[k]))
			}
			if verbose > 0 {

//line spiders/spiders.gw:1279
				for k = left[0]; ; k-- {
					j, k = k, focus[k]
					for ; j > k; j-- {
						asleep[j] = 1
						if flag[j] != 0 {
							fmt.Printf("\n이런, flag[%d]가 틀렸다!\n", j)
						}
					}
					if k == 0 {
						break
					}
					asleep[k] = 0
				}

//line spiders/spiders.gw:1268
				for k, j = 1, 0; k <= left[0]; k++ {
					if sign[k] != bit[par[k]] {
						continue
					}

//line spiders/spiders.gw:1294
					if asleep[k] != 0 {
						fmt.Fprintf(&b, " (%d)", k)
					} else if flag[k] != 0 {
						fmt.Fprintf(&b, " !%d", k)
					} else {
						fmt.Fprintf(&b, " %d", k)
					}
					if (k != right[j] || left[k] != j) && k > l {
						b.WriteString("[이런]")
					}

//line spiders/spiders.gw:1273
					j = k
				}

//line spiders/spiders.gw:1260
			}
			fmt.Println(b.String())

//line spiders/spiders.gw:1161
		}

//line spiders/spiders.gw:1182
		j = left[0]
		k = focus[j]
		focus[j] = j

//line spiders/spiders.gw:1163
		if k != 0 {
			if flag[k] != 0 {
				fixup(flag[k], k)
			}

//line spiders/spiders.gw:1205
			s := 1 - bit[k]
			bit[k] = s
			j = rchild[k]
			if j != 0 {
				if sign[j] == 0 {
					l = vmin[j]
				} else {
					l = umin[j]
				}
				if sign[j] != s {

//line spiders/spiders.gw:1225
					if l < maxn {
						fixup(-j, l)
					} else {
						fixup(-j, right[j]) // $j$는 단순하다
					}

//line spiders/spiders.gw:1216
				} else {

//line spiders/spiders.gw:1236
					if l < maxn {
						fixup(j, l)
					} else if s == 1 {
						fixup(j, right[umaxscope[k]]) // $j$는 단순하다
					} else {
						fixup(j, right[vmaxscope[k]])
					}

//line spiders/spiders.gw:1218
				}
			}

//line spiders/spiders.gw:1168
		} else if done {
			break
		} else {

//line spiders/spiders.gw:1193
			fmt.Printf("...여기까지 %d개. 이제 거꾸로 만들어 간다:\n", count)
			done = true

//line spiders/spiders.gw:1172
			continue
		}

//line spiders/spiders.gw:1188
		j = left[k]
		focus[k] = focus[j]
		focus[j] = j

//line spiders/spiders.gw:1175
	}
	fmt.Printf("모두 해서 %d/2가지.\n", count)

//line spiders/spiders.gw:151
}
