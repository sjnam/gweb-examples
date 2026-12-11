//line commafree-eastman/commafree-eastman.gw:61
package main

import (
	"fmt"
	"os"
	"strconv"
)

//line commafree-eastman/commafree-eastman.gw:80
const maxn = 105 // the length $n$ of the sequence is at most this

//line commafree-eastman/commafree-eastman.gw:89
var (
	x  [3 * maxn]int
	b  [3 * maxn]int
	bb [maxn]int

//line commafree-eastman/commafree-eastman.gw:93
)

//line commafree-eastman/commafree-eastman.gw:229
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

//line commafree-eastman/commafree-eastman.gw:73
func main() {
	var i, j, k, n, p, q, t, tt int

//line commafree-eastman/commafree-eastman.gw:99
	if len(os.Args) < 4 {
		fmt.Fprintf(os.Stderr, "Usage: %s x1 x2 ... xn\n", os.Args[0])
		os.Exit(1)
	}
	n = len(os.Args) - 1
	if n&1 == 0 {
		fmt.Fprintf(os.Stderr, "The number of items, n, should be odd, not %d!\n", n)
		os.Exit(2)
	}
	if n > maxn {
		fmt.Fprintf(os.Stderr, "Too many items: %d (at most %d)\n", n, maxn)
		os.Exit(3)
	}
	for j = 1; j < len(os.Args); j++ {
		v, err := strconv.Atoi(os.Args[j])
		if err != nil || v < 0 {
			fmt.Fprintf(os.Stderr, "Argument %d should be a nonnegative integer, not `%s'!\n",
				j, os.Args[j])
			os.Exit(4)
		}
		x[j-1] = v
	}

//line commafree-eastman/commafree-eastman.gw:76

//line commafree-eastman/commafree-eastman.gw:216
	for j = n; j < 3*n; j++ {
		x[j] = x[j-n]
	}
	for j = 0; j < 3*n; j++ {
		b[j] = j
	}
	t = n

//line commafree-eastman/commafree-eastman.gw:211
	for p, t = 1, n; t > 1; t, p = tt, p+1 {

//line commafree-eastman/commafree-eastman.gw:246
		tt = 0

//line commafree-eastman/commafree-eastman.gw:263
		for i = 1; i <= t; i++ {
			if compare(i) {
				break
			}
		}
		if i > t {
			fmt.Fprintln(os.Stderr, "The input is cyclic!")
			os.Exit(5)
		}
		for compare(i + 1) {
			i++ // advance to the first basin
		}

//line commafree-eastman/commafree-eastman.gw:248
		for ; i <= t; i = j {
			for q = i + 1; !compare(q + 1); q++ { /* climb the range */
			}
//line commafree-eastman/commafree-eastman.gw:250
			for j = q + 1; compare(j + 1); j++ { /* advance to the next basin */
			}
//line commafree-eastman/commafree-eastman.gw:251
			if (j-i)&1 != 0 {

//line commafree-eastman/commafree-eastman.gw:283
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

//line commafree-eastman/commafree-eastman.gw:253
			}
		}

//line commafree-eastman/commafree-eastman.gw:304
		fmt.Printf("Phase %d leaves", p)
		for k = 0; k < tt; k++ {
			b[k] = bb[k]
			fmt.Printf(" %d", bb[k])
		}
		fmt.Println()
		for ; b[k-tt] < n+n; k++ {
			b[k] = b[k-tt] + n
		}

//line commafree-eastman/commafree-eastman.gw:213
	}

//line commafree-eastman/commafree-eastman.gw:77
}
