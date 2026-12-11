//line wordcube/wordcube.gw:217
package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

const (
	n     = 5               // the edge of the cube, which is the word length
	lines = n * (n + 1) / 2 // the number of words to fill, 15
)

//line wordcube/wordcube.gw:299
type worker struct {
	cube     [n][n][n]byte // the cube of letters, kept symmetric
	chosen   [lines]int    // the number of the word chosen at each level
	count    int64         // the number of cubes this worker found
	distinct int64         // those among them whose fifteen words are all different
	nodes    int64         // the number of search tree nodes visited
	profile  [lines + 1]int64
}

var (
	words    []string      // the sorted five-letter words
	order    [lines][2]int // the order in which words are placed
	wordFile string
	count    int64 // the total number of cubes
	distinct int64 // the total number of distinct ones
	nodes    int64 // the total number of nodes
	profile  [lines + 1]int64

//line wordcube/wordcube.gw:316
)

//line wordcube/wordcube.gw:514
var (
	pairIdx   [n][n]int     // the turn at which pair $(a,b)$ is placed
	knownTime [lines][n]int // the level at which position |c| of word |u| is fixed
)

//line wordcube/wordcube.gw:349
func cmpPrefix(w string, pre []byte) int {
	for k := 0; k < len(pre); k++ {
		if w[k] != pre[k] {
			if w[k] < pre[k] {
				return -1
			}
			return 1
		}
	}
	return 0
}

//line wordcube/wordcube.gw:372
func (wk *worker) searchFrom(w int) {
	s := words[w]
	for c := 0; c < n; c++ {
		wk.put(0, 0, c, s[c])
	}
	wk.chosen[0] = w
	if wk.feasible(0) {
		wk.solve(1)
	}
}

//line wordcube/wordcube.gw:389
func (wk *worker) solve(t int) {
	wk.nodes++
	wk.profile[t]++
	if t == lines {
		wk.count++

//line wordcube/wordcube.gw:461
		dup := false
		for a := 0; a < lines && !dup; a++ {
			for b := a + 1; b < lines; b++ {
				if wk.chosen[a] == wk.chosen[b] {
					dup = true
					break
				}
			}
		}
		if !dup {
			wk.distinct++
		}

//line wordcube/wordcube.gw:395
		return
	}
	i, j := order[t][0], order[t][1]

//line wordcube/wordcube.gw:407
	var pre [n]byte
	for c := 0; c < j; c++ {
		pre[c] = wk.cube[i][j][c]
	}

//line wordcube/wordcube.gw:421
	p := pre[:j]
	lo := sort.Search(len(words), func(k int) bool { return cmpPrefix(words[k], p) >= 0 })
	hi := lo + sort.Search(len(words)-lo, func(k int) bool { return cmpPrefix(words[lo+k], p) > 0 })

//line wordcube/wordcube.gw:412
	for w := lo; w < hi; w++ {

//line wordcube/wordcube.gw:433
		s := words[w]
		for c := j; c < n; c++ {
			wk.put(i, j, c, s[c])
		}
		wk.chosen[t] = w
		if wk.feasible(t) {
			wk.solve(t + 1)
		}

//line wordcube/wordcube.gw:414
	}

//line wordcube/wordcube.gw:399
}

//line wordcube/wordcube.gw:447
func (wk *worker) put(a, b, c int, ch byte) {
	wk.cube[a][b][c] = ch
	wk.cube[a][c][b] = ch
	wk.cube[b][a][c] = ch
	wk.cube[b][c][a] = ch
	wk.cube[c][a][b] = ch
	wk.cube[c][b][a] = ch
}

//line wordcube/wordcube.gw:528
func (wk *worker) feasible(t int) bool {
	for u := t + 1; u < lines; u++ {
		iu, ju := order[u][0], order[u][1]
		L := 0
		for L < n && knownTime[u][L] <= t {
			L++
		}
		pre := wk.cube[iu][ju][:L]
		k := sort.Search(len(words), func(m int) bool { return cmpPrefix(words[m], pre) >= 0 })
		if k == len(words) || cmpPrefix(words[k], pre) != 0 {
			return false
		}
	}
	return true
}

//line wordcube/wordcube.gw:234
func main() {

//line wordcube/wordcube.gw:566
	wordFile = "sgb-words.txt"
	if len(os.Args) >= 2 {
		wordFile = os.Args[1]
	}

//line wordcube/wordcube.gw:236

//line wordcube/wordcube.gw:324
	f, err := os.Open(wordFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if s := sc.Text(); len(s) == n {
			words = append(words, s)
		}
	}
	f.Close()
	sort.Strings(words)
	if err := sc.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

//line wordcube/wordcube.gw:237

//line wordcube/wordcube.gw:282
	t := 0
	for i := 0; i < n; i++ {
		for j := i; j < n; j++ {
			order[t] = [2]int{i, j}
			t++
		}
	}

//line wordcube/wordcube.gw:238

//line wordcube/wordcube.gw:495
	for u := 0; u < lines; u++ {
		pairIdx[order[u][0]][order[u][1]] = u
		pairIdx[order[u][1]][order[u][0]] = u
	}
	for u := 0; u < lines; u++ {
		iu, ju := order[u][0], order[u][1]
		for c := 0; c < n; c++ {
			knownTime[u][c] = pairIdx[iu][c]
			if pairIdx[ju][c] < knownTime[u][c] {
				knownTime[u][c] = pairIdx[ju][c]
			}
		}
	}

//line wordcube/wordcube.gw:239

//line wordcube/wordcube.gw:554
	var wk worker
	for w := 0; w < len(words); w++ {
		wk.searchFrom(w)
		fmt.Fprintf(os.Stderr, "\rprogress: start word %d/%d, nodes %d ", w+1, len(words), wk.nodes)
	}
	fmt.Fprintln(os.Stderr)
	count, distinct, nodes, profile = wk.count, wk.distinct, wk.nodes, wk.profile

//line wordcube/wordcube.gw:240

//line wordcube/wordcube.gw:579
	fmt.Printf("There are %d symmetric word cubes", count)
	fmt.Printf(" (%d with all fifteen words different; %d nodes).\n", distinct, nodes)
	fmt.Fprint(os.Stderr, "nodes per level:")
	for t := 1; t <= lines; t++ {
		fmt.Fprintf(os.Stderr, " %d", profile[t])
	}
	fmt.Fprintln(os.Stderr)

//line wordcube/wordcube.gw:241
}
