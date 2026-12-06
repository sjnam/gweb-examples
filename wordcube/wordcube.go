//line wordcube/wordcube.gw:205
package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

const (
	n     = 5               // 정육면체 한 변, 곧 낱말 길이
	lines = n * (n + 1) / 2 // 채울 낱말의 수, 15
)

//line wordcube/wordcube.gw:278
type worker struct {
	cube     [n][n][n]byte // 대칭으로 유지되는 글자 정육면체
	chosen   [lines]int    // 각 층에서 고른 낱말의 번호
	count    int64         // 이 일꾼이 찾은 정육면체의 수
	distinct int64         // 그중 열다섯 낱말이 모두 다른 것
	nodes    int64         // 밟은 탐색 나무의 노드 수
	profile  [lines + 1]int64
}

var (
	words    []string      // 정렬된 다섯 글자 낱말
	order    [lines][2]int // 낱말을 놓는 순서
	wordFile string
	count    int64 // 정육면체 총수(합계)
	distinct int64 // 서로 다른 것의 총수(합계)
	nodes    int64 // 노드 총수(합계)
	profile  [lines + 1]int64

//line wordcube/wordcube.gw:295
)

//line wordcube/wordcube.gw:476
var (
	pairIdx   [n][n]int     // 짝 $(a,b)$가 놓이는 차례
	knownTime [lines][n]int // 낱말 |u|의 위치 |c|가 정해지는 층
)

//line wordcube/wordcube.gw:325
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

//line wordcube/wordcube.gw:345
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

//line wordcube/wordcube.gw:361
func (wk *worker) solve(t int) {
	wk.nodes++
	wk.profile[t]++
	if t == lines {
		wk.count++

//line wordcube/wordcube.gw:428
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

//line wordcube/wordcube.gw:367
		return
	}
	i, j := order[t][0], order[t][1]

//line wordcube/wordcube.gw:378
	var pre [n]byte
	for c := 0; c < j; c++ {
		pre[c] = wk.cube[i][j][c]
	}

//line wordcube/wordcube.gw:392
	p := pre[:j]
	lo := sort.Search(len(words), func(k int) bool { return cmpPrefix(words[k], p) >= 0 })
	hi := lo + sort.Search(len(words)-lo, func(k int) bool { return cmpPrefix(words[lo+k], p) > 0 })

//line wordcube/wordcube.gw:383
	for w := lo; w < hi; w++ {

//line wordcube/wordcube.gw:402
		s := words[w]
		for c := j; c < n; c++ {
			wk.put(i, j, c, s[c])
		}
		wk.chosen[t] = w
		if wk.feasible(t) {
			wk.solve(t + 1)
		}

//line wordcube/wordcube.gw:385
	}

//line wordcube/wordcube.gw:371
}

//line wordcube/wordcube.gw:415
func (wk *worker) put(a, b, c int, ch byte) {
	wk.cube[a][b][c] = ch
	wk.cube[a][c][b] = ch
	wk.cube[b][a][c] = ch
	wk.cube[b][c][a] = ch
	wk.cube[c][a][b] = ch
	wk.cube[c][b][a] = ch
}

//line wordcube/wordcube.gw:488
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

//line wordcube/wordcube.gw:222
func main() {

//line wordcube/wordcube.gw:523
	wordFile = "sgb-words.txt"
	if len(os.Args) >= 2 {
		wordFile = os.Args[1]
	}

//line wordcube/wordcube.gw:224

//line wordcube/wordcube.gw:302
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

//line wordcube/wordcube.gw:225

//line wordcube/wordcube.gw:263
	t := 0
	for i := 0; i < n; i++ {
		for j := i; j < n; j++ {
			order[t] = [2]int{i, j}
			t++
		}
	}

//line wordcube/wordcube.gw:226

//line wordcube/wordcube.gw:458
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

//line wordcube/wordcube.gw:227

//line wordcube/wordcube.gw:512
	var wk worker
	for w := 0; w < len(words); w++ {
		wk.searchFrom(w)
		fmt.Fprintf(os.Stderr, "\r진행: 시작 낱말 %d/%d, 노드 %d ", w+1, len(words), wk.nodes)
	}
	fmt.Fprintln(os.Stderr)
	count, distinct, nodes, profile = wk.count, wk.distinct, wk.nodes, wk.profile

//line wordcube/wordcube.gw:228

//line wordcube/wordcube.gw:534
	fmt.Printf("대칭 단어 정육면체는 모두 %d개다", count)
	fmt.Printf(" (그중 열다섯 낱말이 모두 다른 것은 %d개, 노드 %d개).\n", distinct, nodes)
	fmt.Fprint(os.Stderr, "층별 노드:")
	for t := 1; t <= lines; t++ {
		fmt.Fprintf(os.Stderr, " %d", profile[t])
	}
	fmt.Fprintln(os.Stderr)

//line wordcube/wordcube.gw:229
}
