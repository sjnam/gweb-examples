//line commafree-eastman/commafree-eastman.gw:54
package main

import (
	"fmt"
	"os"
	"strconv"
)

//line commafree-eastman/commafree-eastman.gw:73
const maxn = 105 // 열의 길이 $n$은 많아야 이만큼

//line commafree-eastman/commafree-eastman.gw:80
var (
	x  [3 * maxn]int
	b  [3 * maxn]int
	bb [maxn]int

//line commafree-eastman/commafree-eastman.gw:84
)

//line commafree-eastman/commafree-eastman.gw:210
func compare(i int) bool {
	if b[i]-b[i-1] == b[i+1]-b[i] {
		for j := 0; b[i]+j < b[i+1]; j++ {
			if x[b[i-1]+j] == x[b[i]+j] {
				continue
			}
			return x[b[i-1]+j] > x[b[i]+j]
		}
		return false // $y_{i-1}=y_i$
	}
	return b[i]-b[i-1] > b[i+1]-b[i]
}

//line commafree-eastman/commafree-eastman.gw:66
func main() {
	var i, j, k, n, p, q, t, tt int

//line commafree-eastman/commafree-eastman.gw:90
	if len(os.Args) < 4 {
		fmt.Fprintf(os.Stderr, "쓰는 법: %s x1 x2 ... xn\n", os.Args[0])
		os.Exit(1)
	}
	n = len(os.Args) - 1
	if n&1 == 0 {
		fmt.Fprintf(os.Stderr, "항목의 개수 n은 홀수라야 하는데 %d다!\n", n)
		os.Exit(2)
	}
	if n > maxn {
		fmt.Fprintf(os.Stderr, "항목이 너무 많다: %d (많아야 %d)\n", n, maxn)
		os.Exit(3)
	}
	for j = 1; j < len(os.Args); j++ {
		v, err := strconv.Atoi(os.Args[j])
		if err != nil || v < 0 {
			fmt.Fprintf(os.Stderr, "%d번째 인자는 음 아닌 정수라야 하는데 `%s'다!\n",
				j, os.Args[j])
			os.Exit(4)
		}
		x[j-1] = v
	}

//line commafree-eastman/commafree-eastman.gw:69

//line commafree-eastman/commafree-eastman.gw:198
	for j = n; j < 3*n; j++ {
		x[j] = x[j-n]
	}
	for j = 0; j < 3*n; j++ {
		b[j] = j
	}
	t = n

//line commafree-eastman/commafree-eastman.gw:193
	for p, t = 1, n; t > 1; t, p = tt, p+1 {

//line commafree-eastman/commafree-eastman.gw:227
		tt = 0

//line commafree-eastman/commafree-eastman.gw:243
		for i = 1; i <= t; i++ {
			if compare(i) {
				break
			}
		}
		if i > t {
			fmt.Fprintln(os.Stderr, "들어온 열이 제 자리옮김과 같다!")
			os.Exit(5)
		}
		for compare(i + 1) {
			i++ // 첫 분지로 나아간다
		}

//line commafree-eastman/commafree-eastman.gw:229
		for ; i <= t; i = j {
			for q = i + 1; !compare(q + 1); q++ { /* 산맥을 오른다 */
			}
//line commafree-eastman/commafree-eastman.gw:231
			for j = q + 1; compare(j + 1); j++ { /* 다음 분지로 나아간다 */
			}
//line commafree-eastman/commafree-eastman.gw:232
			if (j-i)&1 != 0 {

//line commafree-eastman/commafree-eastman.gw:262
				if (q-i)&1 != 0 {
					q++
				}
				if q < t {
					bb[tt] = b[q]
					tt++
				} else {
					k = tt
					tt++
					for ; k > 0; k-- {
						bb[k] = bb[k-1]
					}
					bb[0] = b[q-t]
				}

//line commafree-eastman/commafree-eastman.gw:234
			}
		}

//line commafree-eastman/commafree-eastman.gw:282
		fmt.Printf("%d판이 남긴 경계점:", p)
		for k = 0; k < tt; k++ {
			b[k] = bb[k]
			fmt.Printf(" %d", bb[k])
		}
		fmt.Println()
		for ; b[k-tt] < n+n; k++ {
			b[k] = b[k-tt] + n
		}

//line commafree-eastman/commafree-eastman.gw:195
	}

//line commafree-eastman/commafree-eastman.gw:70
}
