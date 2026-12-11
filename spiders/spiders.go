//line spiders/spiders.gw:140
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const maxn = 100

//line spiders/spiders.gw:220
var (
	par          [maxn]int // the parent of node $k$
	sign         [maxn]int // $0$ if $|par|[k]\to k$, $1$ if $|par|[k]\from k$
	scope        [maxn]int // the right end of spider $k$
	stack        [maxn]int // vertices whose |scope| hasn't been determined yet
	rchild, lsib [maxn]int // tree links for traversal
	n            int       // the size of the input graph
	verbose      int       // how chatty the output should be
)

//line spiders/spiders.gw:569
var (
	ppro, npro [maxn]int // progenitors
	prev       [maxn]int // the previous one in the list of the same progenitor
	ptr        [maxn]int // pointers that flow along those lists
	umax, vmax [maxn]int // the rightmost elements of $U_k$ and $V_k$
)

//line spiders/spiders.gw:664
var (
	umin, vmin   [maxn]int // the smallest in $U_k$ and $V_k$
	ueven, veven [maxn]int // the smallest in $U_k$ and $V_k$ with $n$ even
	bit          [maxn]int // the current labeling
)

//line spiders/spiders.gw:909
var (
	left, right          [maxn]int // neighbors in the active list
	bstart               [maxn]int // the start of the block that ends here
	umaxscope, vmaxscope [maxn]int // the largest node that survives when |bit[k]| changes
	firstdeep, lastdeep  [maxn]int // the deepest active descendant in the first/last labeling
	middeep0, middeep1   [maxn]int // the same in the two transition labelings
	flag                 [maxn]int // nonzero if an insertion or deletion is pending
	focus                [maxn]int // pointers that tell who is awake
)

//line spiders/spiders.gw:1318
var (
	count  int       // the number of labelings found so far
	asleep [maxn]int // nodes that are asleep or not in the list
)

//line spiders/spiders.gw:715
func setfirst(k int) {
	bit[k] = 0
	for j := rchild[k]; j != 0; j = lsib[j] {
		odd := ueven[k] >= j // is $\delta_{jk}$ odd?
		if sign[j] == 0 {
			if odd {
				setfirst(j)
			} else {
				setlast(j)
			}
		} else if odd {
			setmid(j, 0) // by the subtle point
		} else {
			setfirst(j) // $\delta_{ik}$ is even for all $i\in U_j$
		}
	}
}

//line spiders/spiders.gw:736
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
			setmid(j, 1) // by the dual of the subtle point
		} else {
			setlast(j)
		}
	}
}

//line spiders/spiders.gw:760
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

//line spiders/spiders.gw:1115
func fixup(k, l int) {
	flag[l] = 0
	if k > 0 {

//line spiders/spiders.gw:1128
		j := bstart[k]
		left[j] = left[l]
		right[left[l]] = j
		left[l] = k
		right[k] = l
		plant(true, j)
		return

//line spiders/spiders.gw:1119
	}

//line spiders/spiders.gw:1141
	k = -k
	j := bstart[k]
	i := lsib[j]
	if left[l] != k {
		fmt.Printf("Oops, fixup(%d,%d) is confused!\n", -k, l) // can't happen
	}
	if i != 0 && sign[i] != sign[k] &&
		((sign[i] == 0 && vmax[i] == 0) || (sign[i] == 1 && umax[i] == 0)) {

//line spiders/spiders.gw:1156
		left[l] = i
		right[i] = l
		m := bstart[i]
		left[m] = left[j]
		right[left[m]] = m
		plant(true, m)
		return

//line spiders/spiders.gw:1150
	}
	left[l] = left[j]
	right[left[j]] = l
	plant(false, j)

//line spiders/spiders.gw:1121
}

//line spiders/spiders.gw:1179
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
		i = -i // the next piece of work is a removal
	}
	flag[j] = i
}

//line spiders/spiders.gw:1402
func die(format string, a ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", a...)
	os.Exit(1)
}

//line spiders/spiders.gw:154
func main() {

//line spiders/spiders.gw:234
	var j, k, l int

//line spiders/spiders.gw:156

//line spiders/spiders.gw:258
	args := os.Args[1:]
	if len(args) < 1 || len(args) > 2 {
		die("Usage: spiders graphspecification [verbosity]")
	}
	if len(args) == 2 {
		v, err := strconv.Atoi(args[1])
		if err != nil {
			die("The verbosity should be an integer, not `%s'!", args[1])
		}
		verbose = v
	}
	spec := args[0]

//line spiders/spiders.gw:242
	for c := 0; c < len(spec); c++ {
		switch spec[c] {
		case '.':

//line spiders/spiders.gw:272
			if n == maxn-1 {
				die("Sorry, I can only handle %d vertices!", maxn-1)
			}
			n++
			stack[j] = n
			j++

//line spiders/spiders.gw:246
		case '+', '-':

//line spiders/spiders.gw:282
			if j < 2 {
				die("Parsing error: `%s' should start with `.'!", spec[c:])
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

//line spiders/spiders.gw:248
		default:
			die("Parsing error: `%s' should start with `.' or `+' or `-'!", spec[c:])
		}
	}
	if n == 0 {
		die("There are no vertices!")
	}

//line spiders/spiders.gw:301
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

//line spiders/spiders.gw:157

//line spiders/spiders.gw:474
	for j = 1; j <= n; j++ {
		k = par[j]
		if sign[j] == 0 {
			ppro[j], npro[j] = j, npro[k]
			if k != 0 {
				prev[j] = umax[ppro[k]]
				umax[ppro[k]] = j
			} else {
				prev[j] = lsib[j] // special case when $j$ is a root
			}
		} else {
			npro[j], ppro[j] = j, ppro[k]
			prev[j] = vmax[npro[k]]
			vmax[npro[k]] = j
		}
	}

//line spiders/spiders.gw:498
	lsib[0] = -1     // sentinel
	ptr[0] = vmax[0] // this pointer flows along $V_0$
	umax[0] = rchild[0]
	for j = rchild[0]; ; {

//line spiders/spiders.gw:511
		if sign[j] == 0 {
			ptr[j] = umax[j] // this pointer flows along $U_j$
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

//line spiders/spiders.gw:503

//line spiders/spiders.gw:536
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

//line spiders/spiders.gw:504
	}

//line spiders/spiders.gw:619
	for k = 0; k <= n; k++ {
		ueven[k], veven[k], umin[k], vmin[k] = maxn, maxn, maxn, maxn
	}
	for j = n; j > 0; j-- {

//line spiders/spiders.gw:633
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

//line spiders/spiders.gw:624

//line spiders/spiders.gw:649
		even := (ueven[j] < maxn) == (veven[j] < maxn) // is $n_j$ even?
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

//line spiders/spiders.gw:625
	}
	ueven[0] = maxn

//line spiders/spiders.gw:882
	for k = n; k != 0; k-- {
		j = lsib[k]
		if j != 0 {
			left[k], right[j] = j, k
		} else {

//line spiders/spiders.gw:899
			for j, l = k, k; j != 0; j = right[j] {
				if right[j] != 0 && sign[j] == sign[right[j]] &&
					((sign[j] == 0 && vmax[j] == 0) || (sign[j] == 1 && umax[j] == 0)) {
					continue
				}
				bstart[j] = l
				l = right[j]
			}

//line spiders/spiders.gw:888
		}

//line spiders/spiders.gw:1009
		df, dl, d0, d1 := 0, 0, 0, 0
		for j = rchild[k]; j != 0; j = lsib[j] {
			uodd, vodd := ueven[k] >= j, veven[k] >= j
			if sign[j] == 0 {

//line spiders/spiders.gw:1036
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

//line spiders/spiders.gw:1014
			} else {

//line spiders/spiders.gw:1053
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

//line spiders/spiders.gw:1016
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

//line spiders/spiders.gw:890
	}

//line spiders/spiders.gw:158

//line spiders/spiders.gw:1204
	setfirst(0) // make the initial values of $|bit|[1]\ldots|bit|[n]$
	for l, k = 0, 0; k <= n; k++ {
		focus[k] = k
		if sign[k] == bit[par[k]] {
			right[l], left[k] = k, l
			l = k
		}
	}
	right[l], left[0] = 0, l // close the ring at the rightmost node

//line spiders/spiders.gw:1222
	if verbose > 1 {

//line spiders/spiders.gw:1382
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

//line spiders/spiders.gw:1224
	}
	done := false
	for {
		count++
		if verbose >= 0 {

//line spiders/spiders.gw:1327
			var b strings.Builder
			for k = 1; k <= n; k++ {
				b.WriteByte(byte('0' + bit[k]))
			}
			if verbose > 0 {

//line spiders/spiders.gw:1353
				for k = left[0]; ; k-- {
					j, k = k, focus[k]
					for ; j > k; j-- {
						asleep[j] = 1
						if flag[j] != 0 {
							fmt.Printf("\nOops, flag[%d] is wrong!\n", j)
						}
					}
					if k == 0 {
						break
					}
					asleep[k] = 0
				}

//line spiders/spiders.gw:1342
				for k, j = 1, 0; k <= left[0]; k++ {
					if sign[k] != bit[par[k]] {
						continue
					}

//line spiders/spiders.gw:1368
					if asleep[k] != 0 {
						fmt.Fprintf(&b, " (%d)", k)
					} else if flag[k] != 0 {
						fmt.Fprintf(&b, " !%d", k)
					} else {
						fmt.Fprintf(&b, " %d", k)
					}
					if (k != right[j] || left[k] != j) && k > l {
						b.WriteString("[oops]")
					}

//line spiders/spiders.gw:1347
					j = k
				}

//line spiders/spiders.gw:1333
			}
			fmt.Println(b.String())

//line spiders/spiders.gw:1230
		}

//line spiders/spiders.gw:1251
		j = left[0]
		k = focus[j]
		focus[j] = j

//line spiders/spiders.gw:1232
		if k != 0 {
			if flag[k] != 0 {
				fixup(flag[k], k)
			}

//line spiders/spiders.gw:1276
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

//line spiders/spiders.gw:1297
					if l < maxn {
						fixup(-j, l)
					} else {
						fixup(-j, right[j]) // $j$ is simple
					}

//line spiders/spiders.gw:1287
				} else {

//line spiders/spiders.gw:1309
					if l < maxn {
						fixup(j, l)
					} else if s == 1 {
						fixup(j, right[umaxscope[k]]) // $j$ is simple
					} else {
						fixup(j, right[vmaxscope[k]])
					}

//line spiders/spiders.gw:1289
				}
			}

//line spiders/spiders.gw:1237
		} else if done {
			break
		} else {

//line spiders/spiders.gw:1263
			fmt.Printf("...%d so far; now we generate in reverse:\n", count)
			done = true

//line spiders/spiders.gw:1241
			continue
		}

//line spiders/spiders.gw:1258
		j = left[k]
		focus[k] = focus[j]
		focus[j] = j

//line spiders/spiders.gw:1244
	}
	fmt.Printf("Altogether %d/2 labelings.\n", count)

//line spiders/spiders.gw:159
}
