//line sliding/sliding.gw:108
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/sjnam/go-sgb/gbflip"
)

//line sliding/sliding.gw:185
const (
	bdry      = 999999 // 경계 표시
	obst      = 999998 // 영영 막힌 칸
	maxsize   = 256    // $r\times c$의 최댓값. 8의 배수여야 한다
	boardsize = maxsize*3 + 2

//line sliding/sliding.gw:190
)

//line sliding/sliding.gw:676
const hashsize = 1 << 13 // 2의 거듭제곱이고 |1<<16| 이하여야 한다

//line sliding/sliding.gw:716
const (
	memsize  = 1 << 25 // 알아야 할 배치들을 둘 공간
	maxmoves = 1000    // 경로 길이의 상한
)

//line sliding/sliding.gw:135
var (
	style   int  // 이동 방식
	verbose int  // 양수면 자세히 찍고, 음수면 풀이를 빼고 찍는다
	found   bool // 마지막 배치를 찾았나?
	stdout  = bufio.NewWriter(os.Stdout)

//line sliding/sliding.gw:140
)

//line sliding/sliding.gw:193
var (
	board  [boardsize]int  // 배치를 따지는 주 판
	aboard [boardsize]int  // 보조 판
	rows   int             // 판의 행 수
	cols   int             // 판의 열 수
	colsp  int             // |cols+1|
	ul, lr int             // 판에서 왼쪽 위와 오른쪽 아래 구석의 자리
	delta  = [4]int{1, -1} // 오른쪽, 왼쪽, 아래, 위로 옮길 때 |board|의 변위
)

//line sliding/sliding.gw:256
var (
	off      [maxsize]int // 조각들의 변위 목록
	offstart [16]int      // |off| 표에서 각 목록이 시작하는 곳
	curo     int          // 지금까지 적은 변위의 수
	buf      string       // 입력 버퍼
)

//line sliding/sliding.gw:349
var (
	bcount        int              // 판 위의 블록 수
	piece, apiece [maxsize + 1]int // 블록마다 조각 이름
	place, aplace [maxsize + 1]int // 블록마다 맨 위 맨 왼쪽 자리
)

//line sliding/sliding.gw:429
var stdin = bufio.NewReader(os.Stdin)

//line sliding/sliding.gw:550
var balance [16]int // 조각을 잃지 않았는지 보는 계수기

//line sliding/sliding.gw:614
var (
	xboard [boardsize]bool     // 미리 채운 자리
	config [maxsize / 8]uint32 // 묶은 배치
)

//line sliding/sliding.gw:694
var (
	uni  [4][256]int16    // 보편 해싱의 비트
	hash [hashsize]uint64 // 해시 표 포인터
)

//line sliding/sliding.gw:722
var (
	pos        [memsize + maxsize/8 + 1]uint32 // 지금 아는 배치들
	cutoff     uint64                          // 이 포인터 아래는 찾지 않아도 된다
	curpos     uint64                          // 쓰지 않은 첫 배치 칸의 포인터
	source     uint64                          // 지금 옮겨 가는 배치의 포인터
	nextsource uint64                          // |source|의 다음 값
	maxpos     uint64                          // 쓸 수 없는 첫 배치 칸의 포인터
	configs    uint64                          // 지금까지의 배치 총수
	oldconfigs uint64                          // 거리 |d|의 일을 시작할 때의 |configs|
	milestone  [maxmoves]uint64                // 거리마다 |curpos|의 값
	shortcut   int64                           // |milestone[d]-cutoff|
	goalhash   int                             // 마지막 배치의 해시 부호
	goal       [maxsize / 8]uint32             // 마지막 배치를 묶은 것
	start      [maxsize / 8]uint32             // 처음 배치를 묶은 것
)

//line sliding/sliding.gw:1208
var (
	head, out, in      [maxsize + 1]int // 목록 머리
	link, olink, ilink [boardsize]int   // 연결
)

//line sliding/sliding.gw:1316
var (
	perm, iperm [maxsize + 1]int // 기본 순열과 그 역
	decision    [maxsize + 1]int // 결정
	inx, lstart [maxsize + 1]int // 결정 지점에서 되돌릴 값
	super       [maxsize + 1]int // 지금 초조각의 칸들
)

//line sliding/sliding.gw:1407
var (
	vstamp  int                  // 지금 초조각의 도장
	visited [2*boardsize + 1]int // 변위마다 마지막으로 가 본 도장
)

//line sliding/sliding.gw:145
func exit(code int) {
	stdout.Flush()
	os.Exit(code)
}

//line sliding/sliding.gw:249
func boardover() {
	fmt.Fprintf(os.Stderr, "미안하지만 그렇게 큰 판은 다룰 수 없다.\n")
	fmt.Fprintf(os.Stderr, " maxsize를 늘려 다시 컴파일해 달라.\n")
	exit(-3)
}

//line sliding/sliding.gw:286
func fillBoard(board *[boardsize]int, piece, place *[maxsize + 1]int) int {
	var j, c, k, t int

//line sliding/sliding.gw:318
	for j = 0; j < ul; j++ {
		board[j] = bdry
	}
	for j = ul; j <= lr; j++ {
		board[j] = -1
	}
	for j = ul + cols; j <= lr; j += colsp {
		board[j] = bdry
	}
	for ; j <= lr+colsp; j++ {
		board[j] = bdry
	}

//line sliding/sliding.gw:289
	bcount, j = 0, ul
	for p := 0; buf[p] != '\n'; p++ {
		for board[j] >= 0 {
			if j++; j > lr {
				return -1
			}
		}

//line sliding/sliding.gw:332
		switch ch := buf[p]; {
		case ch == '0':
			t = 0
			board[j] = 0
//line sliding/sliding.gw:335
		case ch >= '1' && ch <= '9':
			t = int(ch - '0')
		case ch >= 'a' && ch <= 'f':
			t = int(ch-'a') + 10
		case ch == 'x':
			t = 0
			board[j] = obst
//line sliding/sliding.gw:341
		default:
			return -2
		}
		if t != 0 && offstart[t] < 0 {
			return -3
		}

//line sliding/sliding.gw:297
		if t != 0 {
			bcount++
			piece[bcount] = t
			place[bcount] = j
			board[j] = bcount
//line sliding/sliding.gw:299
			for k = offstart[t]; off[k] != 0; k++ {
				if j+off[k] < ul || j+off[k] > lr || board[j+off[k]] >= 0 {
					c++
				} else {
					board[j+off[k]] = bcount
				}
			}
		}
		j++
	}
	for ; j <= lr; j++ {
		if board[j] < 0 {
			board[j] = 0
		}
	}
	return c
}

//line sliding/sliding.gw:371
func printBoard(board *[boardsize]int, piece *[maxsize + 1]int) {
	cell := func(j, k int) int { return board[ul+j*colsp+k] }
	for j := 0; j < rows; j++ {
		for k := 0; k < cols; k++ {
			if c := cell(j, k); c == cell(j-1, k) && c != 0 && c < obst {
				fmt.Fprintf(stdout, " |")
			} else {
				fmt.Fprintf(stdout, "  ")
			}
		}
		fmt.Fprintf(stdout, "\n")
		for k := 0; k < cols; k++ {

//line sliding/sliding.gw:390
			c := cell(j, k)
			switch {
			case c < 0:
				fmt.Fprintf(stdout, " ?")
			case c < obst:
				sep := ' '
				if c == cell(j, k-1) && c != 0 {
					sep = '-'
				}
				fmt.Fprintf(stdout, "%c%x", sep, piece[c])
			default:
				fmt.Fprintf(stdout, "  ")
			}

//line sliding/sliding.gw:384
		}
		fmt.Fprintf(stdout, "\n")
	}
}

//line sliding/sliding.gw:412
func readLine() bool {
	s, err := stdin.ReadString('\n')
	if err != nil && err != io.EOF {
		fmt.Fprintf(os.Stderr, "입력을 읽다가 탈이 났다: %v\n", err)
		exit(-14)
	}
	if s == "" {
		return false
	}
	if s[len(s)-1] != '\n' {
		s += "\n"
	}
	buf = s
	return true
}

//line sliding/sliding.gw:491
func complain(t, code int) {
	switch {
	case t == 1:
		fmt.Fprintf(os.Stderr, "이런, 칸 하나를 두 번 채웠다!\n")
	case t > 0:
		fmt.Fprintf(os.Stderr, "이런, 칸 %d개를 넘치게 채웠다!\n", t)
	case t == -1:
		fmt.Fprintf(os.Stderr, "이런, 판이 모자란다!\n")
	case t == -2:
		fmt.Fprintf(os.Stderr, "이런, 배치에 잘못된 글자가 있다!\n")
	default:
		fmt.Fprintf(os.Stderr, "이런, 배치에 정의하지 않은 조각이 있다!\n")
	}
	exit(code)
}

//line sliding/sliding.gw:586
func pack(board *[boardsize]int, piece *[maxsize + 1]int) int {
	var i, j, k, p, t int
	var s uint32
	for j = ul; j <= lr; j++ {
		xboard[j] = false
	}
	for p, j, t = 28, ul, bcount; t != 0; j++ {
		if board[j] < obst && !xboard[j] {
			if k = piece[board[j]]; k != 0 {
				t--
				s += uint32(k) << p
//line sliding/sliding.gw:596
				for k = offstart[k]; off[k] != 0; k++ {
					xboard[j+off[k]] = true
				}
			}
			if p == 0 {
				config[i] = s
				i++
				s, p = 0, 28
//line sliding/sliding.gw:602
			} else {
				p -= 4
			}
		}
	}
	if p != 28 {
		config[i] = s
		i++
//line sliding/sliding.gw:609
	}
	return i
}

//line sliding/sliding.gw:622
func unpack(board *[boardsize]int, piece, place *[maxsize + 1]int,
	config []uint32) int {
	var i, j, k, p, t int
	var s uint32
	for j = ul; j <= lr; j++ {
		xboard[j] = false
	}
	for p, i, j, t = 0, 0, ul, bcount; t != 0; j++ {
		if board[j] < obst && !xboard[j] {
			if p == 0 {
				s = config[i]
				i++
				p = 28
//line sliding/sliding.gw:633
			} else {
				p -= 4
			}

//line sliding/sliding.gw:648
			if k = int(s>>p) & 0xf; k != 0 {
				board[j], piece[t], place[t] = t, k, j
				for k = offstart[k]; off[k] != 0; k++ {
					xboard[j+off[k]] = true
					board[j+off[k]] = t
//line sliding/sliding.gw:652
				}
				t--
			} else {
				board[j] = 0
			}

//line sliding/sliding.gw:637
		}
	}
	for ; j <= lr; j++ {
		if board[j] < obst && !xboard[j] {
			board[j] = 0
		}
	}
	return i
}

//line sliding/sliding.gw:682
func hashcode(x uint32) int {
	return int(uni[0][x&0xff]) + int(uni[1][(x>>8)&0xff]) +
		int(uni[2][(x>>16)&0xff]) + int(uni[3][x>>24])
}

//line sliding/sliding.gw:745
func hashin(trick bool) int {
	var h, j, k, n int
	var bound int64
	n = pack(&board, &piece)
	for h, j = hashcode(config[0]), 1; j < n; j++ {
		h ^= hashcode(config[j])
	}
	h &= hashsize - 1
	if hash[h] < cutoff {
		goto newguy
	}
	bound = int64(hash[h] - cutoff)
	for j = int(hash[h] & (memsize - 1)); ; j = int((uint64(j) - uint64(pos[j])) & (memsize - 1)) {

//line sliding/sliding.gw:775
		for k = 0; k < n; k++ {
			if config[k] != pos[j+2+k] {
				break
			}
		}
		if k == n {
			if trick {

//line sliding/sliding.gw:1090
				if bound < shortcut {
					return 0 // $\beta$가 거리 $d$에 있지 않으면 돌아간다
				}
				nn := uint32((uint64(j) - source) & (memsize - 1)) // $\beta$에서 $\alpha$까지의 거리
				if pos[j+1] == nn {                                // $\alpha$가 $\beta$의 앞이면
					if style == 5 {
						return 1
					}
					return 0
				}
				pos[j+1] = nn // 아니면 $\alpha$를 $\beta$의 앞으로 삼고
				return 1      // 깊이 우선 탐색을 이어 간다

//line sliding/sliding.gw:783
			}
			return 0
		}

//line sliding/sliding.gw:759
		if bound -= int64(pos[j]); bound < 0 {
			break
		}
	}
newguy:

//line sliding/sliding.gw:801
	j = int(curpos & (memsize - 1))
	if diff := curpos - hash[h]; diff > memsize {
		pos[j] = memsize // 모든 경계를 넘는 상대 포인터
	} else {
		pos[j] = uint32(diff)
	}
	pos[j+1] = uint32(curpos - source) // 앞 배치로 가는 상대 포인터
	for k = 0; k < n; k++ {
		pos[j+2+k] = config[k]
	}
	hash[h] = curpos

//line sliding/sliding.gw:819
	if configs == oldconfigs || verbose > 0 {

//line sliding/sliding.gw:833
		for k = 0; k < n-1; k++ {
			fmt.Fprintf(stdout, "%08x", config[k])
		}
		t, w := config[n-1], 8
		for ; t&0xf == 0; w-- {
			t >>= 4
		}
		fmt.Fprintf(stdout, "%0*x", w, t) // 끝의 0들을 뺀다

//line sliding/sliding.gw:821
		if verbose > 0 {
			fmt.Fprintf(stdout, " (%.15g=#%x, #%x에서)\n", float64(configs), curpos, source)
		}
	}
	configs++

//line sliding/sliding.gw:846
	curpos += uint64(n + 2)
	if curpos&(memsize-1) < uint64(n+2) {
		curpos &^= memsize - 1
	}
	if curpos > maxpos {
		fmt.Fprintf(os.Stderr, "미안하지만 이 퍼즐에는 memsize가 모자란다.\n")
		exit(-13)
	}

//line sliding/sliding.gw:765
	if h == goalhash {

//line sliding/sliding.gw:788
		for k = 0; k < n; k++ {
			if config[k] != goal[k] {
				break
			}
		}
		if k == n {
			found = true
			return 0
		}

//line sliding/sliding.gw:767
	}
	if trick {
		return 1
	}
	return 0
}

//line sliding/sliding.gw:1004
func move(k, del, delo int) {
	s, t := place[k], piece[k]
	for j := offstart[t]; ; j++ { // 조각을 들어낸다
		board[s+off[j]] = 0
		if off[j] == 0 {
			break
		}
	}
	fits := true
	for j := offstart[t]; ; j++ { // 새 자리에 들어가는지 본다
		if board[s+del+off[j]] != 0 {
			fits = false
			break
//line sliding/sliding.gw:1016
		}
		if off[j] == 0 {
			break
		}
	}
	if fits {

//line sliding/sliding.gw:1033
		for j := offstart[t]; ; j++ { // 옮긴다
			board[s+del+off[j]] = k
			if off[j] == 0 {
				break
			}
		}
		r := hashin(style == 2)
		if found {
			return
		}
		if r != 0 || style == 1 {

//line sliding/sliding.gw:1108
			for j := offstart[t]; ; j++ { // 옮긴 조각을 들어낸다
				board[s+del+off[j]] = 0
				if off[j] == 0 {
					break
				}
			}
			for j := offstart[t]; ; j++ { // 옮기지 않은 조각을 되놓는다
				board[s+off[j]] = k
				if off[j] == 0 {
					break
				}
			}
			if style == 1 {
				move(k, del+delo, delo)
			} else {
				for j := 0; j < 4 && !found; j++ {
					if delta[j] != -delo {
						move(k, del+delta[j], delta[j])
					}
				}
			}

//line sliding/sliding.gw:1045
			return
		}
		for j := offstart[t]; ; j++ { // 옮긴 조각을 들어낸다
			board[s+del+off[j]] = 0
			if off[j] == 0 {
				break
			}
		}

//line sliding/sliding.gw:1023
	}
	for j := offstart[t]; ; j++ { // 옮기지 않은 조각을 되놓는다
		board[s+off[j]] = k
		if off[j] == 0 {
			break
		}
	}
}

//line sliding/sliding.gw:1230
func ideals(del int) {
	var j, k, l, p, u, v, t int
	for j = 0; j <= bcount; j++ {
		perm[j], iperm[j] = j, j
	}
	l, p = 0, 0
excl:

//line sliding/sliding.gw:1254
	decision[l], lstart[l] = 0, p
	for j, t = inx[l], inx[l]+1; j < t; j++ {

//line sliding/sliding.gw:1280
		v = perm[j]
		for k = in[v]; k >= 0; k = ilink[k] {
			u = aboard[k]
			if iperm[u] >= t {
				uu, tt := perm[t], iperm[u]
				perm[t], perm[tt], iperm[u], iperm[uu] = u, uu, t, tt
				t++
			}
		}
		if decision[0] == 1 {
			for v = head[v]; v >= 0; v = link[v] {
				super[p] = v
				p++
//line sliding/sliding.gw:1292
			}
		}

//line sliding/sliding.gw:1257
	}
	if t > bcount {

//line sliding/sliding.gw:1326
		if p != 0 {
			super[p] = 0 // 초조각 끝의 파수꾼
			vstamp++
			if decision[0] == 0 {
				supermove(del, del)
			} else {
				supermove(-del, -del)
			}
			if found {
				return
			}
		}

//line sliding/sliding.gw:1260
		goto incl
	}
	l++
	inx[l] = t
//line sliding/sliding.gw:1263
	goto excl

//line sliding/sliding.gw:1238
incl:

//line sliding/sliding.gw:1268
	decision[l], p = 1, lstart[l]
	for j, t = inx[l], inx[l]+1; j < t; j++ {

//line sliding/sliding.gw:1296
		u = perm[j]
		for k = out[u]; k >= 0; k = olink[k] {
			v = aboard[k]
			if iperm[v] >= t {
				vv, tt := perm[t], iperm[v]
				perm[t], perm[tt], iperm[v], iperm[vv] = v, vv, t, tt
				t++
			}
		}
		if decision[0] == 0 {
			for u = head[u]; u >= 0; u = link[u] {
				super[p] = u
				p++
//line sliding/sliding.gw:1308
			}
		}

//line sliding/sliding.gw:1271
	}
	if t > bcount {

//line sliding/sliding.gw:1326
		if p != 0 {
			super[p] = 0 // 초조각 끝의 파수꾼
			vstamp++
			if decision[0] == 0 {
				supermove(del, del)
			} else {
				supermove(-del, -del)
			}
			if found {
				return
			}
		}

//line sliding/sliding.gw:1274
		goto backup
	}
	l++
	inx[l] = t
//line sliding/sliding.gw:1277
	goto excl

//line sliding/sliding.gw:1240
backup:
	if l != 0 {
		l--
		if decision[l] != 0 {
			goto backup
		}
		goto incl
	}
}

//line sliding/sliding.gw:1342
func supermove(del, delo int) {
	for j := 0; super[j] != 0; j++ { // 초조각을 들어낸다
		board[super[j]] = 0
	}
	fits := true
	for j := 0; super[j] != 0; j++ { // 새 자리에 들어가는지 본다
		if board[del+super[j]] != 0 {
			fits = false
			break
//line sliding/sliding.gw:1350
		}
	}
	if fits {

//line sliding/sliding.gw:1363
		for j := 0; super[j] != 0; j++ { // 옮긴다
			board[del+super[j]] = aboard[super[j]]
		}
		if style != 5 || visited[del+boardsize] != vstamp {
			if style == 5 {
				visited[del+boardsize] = vstamp
			}
			r := hashin(style == 5)
			if found {
				return
			}
			if r != 0 || style == 4 {

//line sliding/sliding.gw:1387
				for j := 0; super[j] != 0; j++ { // 옮긴 초조각을 들어낸다
					board[del+super[j]] = 0
				}
				for j := 0; super[j] != 0; j++ { // 옮기지 않은 초조각을 되놓는다
					board[super[j]] = aboard[super[j]]
				}
				if style == 4 {
					supermove(del+delo, delo)
				} else {
					for j := 0; j < 4 && !found; j++ {
						if delta[j] != -delo {
							supermove(del+delta[j], delta[j])
						}
					}
				}

//line sliding/sliding.gw:1376
				return
			}
		}
		for j := 0; super[j] != 0; j++ { // 옮긴 초조각을 들어낸다
			board[del+super[j]] = 0
		}

//line sliding/sliding.gw:1354
	}
	for j := 0; super[j] != 0; j++ { // 옮기지 않은 초조각을 되놓는다
		board[super[j]] = aboard[super[j]]
	}
}

//line sliding/sliding.gw:124
func main() {
	var j, k, t, d int

//line sliding/sliding.gw:154
	var err error
	okay := len(os.Args) >= 2
	if okay {
		style, err = strconv.Atoi(os.Args[1])
		okay = err == nil
	}
	if okay && len(os.Args) >= 3 {
		verbose, err = strconv.Atoi(os.Args[2])
		okay = err == nil
	}
	if !okay {
		fmt.Fprintf(os.Stderr, "사용법: %s style [verbose]\n", os.Args[0])
		exit(-1)
	}
	if style < 0 || style > 5 {
		fmt.Fprintf(os.Stderr, "미안하지만 방식은 0과 5 사이여야 한다. %d는 안 된다!\n",
			style)
		exit(-2)
	}

//line sliding/sliding.gw:127

//line sliding/sliding.gw:438
	readLine()
	if n, _ := fmt.Sscanf(buf, "%d x %d", &rows, &cols); n != 2 || rows <= 0 ||
		cols <= 0 {
		fmt.Fprintf(os.Stderr, "rows x cols를 잘못 적었다!\n")
		exit(-6)
	}
	if rows*cols > maxsize {
		boardover()
	}
	colsp = cols + 1
	delta[2], delta[3] = colsp, -colsp
	ul = colsp
	lr = (rows+1)*colsp - 2

//line sliding/sliding.gw:455
	for j = 1; j < 16; j++ {
		offstart[j] = -1
	}
	for {
		if !readLine() {
			buf = "\n"
			break
//line sliding/sliding.gw:461
		}
		if buf[0] == '\n' {
			continue
		}
		if len(buf) < 4 || buf[1] != ' ' || buf[2] != '=' || buf[3] != ' ' {
			break
		}

//line sliding/sliding.gw:478
		switch ch := buf[0]; {
		case ch >= '1' && ch <= '9':
			t = int(ch - '0')
		case ch >= 'a' && ch <= 'f':
			t = int(ch-'a') + 10
		default:
			fmt.Fprintf(stdout, "조각 이름이 잘못되었다(%c)!\n", buf[0])
			exit(-7)
		}

//line sliding/sliding.gw:469
		if offstart[t] >= 0 {
			fmt.Fprintf(stdout, "경고: 조각 %c를 다시 정의한 것은 무시한다.\n", buf[0])
		} else {
			offstart[t] = curo

//line sliding/sliding.gw:212
			t, j, k = -1, 0, 0
		scan:
			for p := 4; ; p++ {
				switch buf[p] {
				case '1':
					if t < 0 {
						t = k
					} else {
						off[curo] = k - t
						curo++
//line sliding/sliding.gw:221
					}
					if curo >= maxsize {
						boardover()
					}
					j++
					k++
//line sliding/sliding.gw:226
				case '0':
					j++
					k++
//line sliding/sliding.gw:228
				case '/':
					k += colsp - j
					j = 0
//line sliding/sliding.gw:230
				case '\n':
					break scan
				default:
					fmt.Fprintf(os.Stderr, "조각 %c의 정의에 잘못된 글자 `%c'가 있다!\n",
						buf[0], buf[p])
					exit(-4)
				}
			}
			if t < 0 {
				fmt.Fprintf(os.Stderr, "조각 %c가 비었다!\n", buf[0])
				exit(-5)
//line sliding/sliding.gw:240
			}
			off[curo] = 0
			curo++
//line sliding/sliding.gw:242
			if curo >= maxsize {
				boardover()
			}

//line sliding/sliding.gw:474
		}
	}

//line sliding/sliding.gw:508
	t = fillBoard(&board, &piece, &place)
	fmt.Fprintf(stdout, "처음 배치:\n")
	printBoard(&board, &piece)
	if t != 0 {
		complain(t, -8)
	}
	if bcount == 0 {
		fmt.Fprintf(os.Stderr, "퍼즐에 조각이 하나도 없다!\n")
		exit(-9)
	}

//line sliding/sliding.gw:523
	readLine()
	t = fillBoard(&aboard, &apiece, &aplace)
	fmt.Fprintf(stdout, "\n마지막 배치:\n")
	printBoard(&aboard, &apiece)
	if t != 0 {
		complain(t, -10)
	}

//line sliding/sliding.gw:533
	for j = ul; j <= lr; j++ {
		if (board[j] < obst) != (aboard[j] < obst) {
			fmt.Fprintf(os.Stderr, "막힌 칸(x)들의 자리가 다르다!\n")
			exit(-11)
		}
		if board[j] < obst {
			balance[piece[board[j]]]++
			balance[apiece[aboard[j]]]--
//line sliding/sliding.gw:540
		}
	}
	for j = 0; j < 16; j++ {
		if balance[j] != 0 {
			fmt.Fprintf(os.Stderr, "마지막 배치의 조각 수가 틀렸다!\n")
			exit(-12)
		}
	}

//line sliding/sliding.gw:128

//line sliding/sliding.gw:663
	rng := gbflip.New(0)
	for j = 0; j < 4; j++ {
		for k = 1; k < 256; k++ {
			uni[j][k] = int16(rng.Next())
		}
	}

//line sliding/sliding.gw:129

//line sliding/sliding.gw:858
	fmt.Fprintf(stdout, "\n(방식 %d의 이동을 쓴다)\n", style)

//line sliding/sliding.gw:888
	t = pack(&board, &piece)
	for k = 0; k < t; k++ {
		start[k] = config[k]
	}

//line sliding/sliding.gw:860
restart:

//line sliding/sliding.gw:879
	t = pack(&aboard, &apiece)
	for k, goalhash = 0, 0; k < t; k++ {
		goal[k] = config[k]
		goalhash ^= hashcode(config[k])
//line sliding/sliding.gw:882
	}
	goalhash &= hashsize - 1

//line sliding/sliding.gw:894
	curpos, cutoff, milestone[0] = 1, 1, 1
	source, configs, oldconfigs, d = 0, 0, 0, 0
	maxpos = 1 << 32
	fmt.Fprintf(stdout, "*** 거리 0:\n")
	hashin(false)
	if found {
		goto hurray
	}
	if verbose <= 0 {
		fmt.Fprintf(stdout, ".\n")
	}

//line sliding/sliding.gw:863
	for d = 1; d < maxmoves; d++ {
		fmt.Fprintf(stdout, "*** 거리 %d:\n", d)
		milestone[d] = curpos
		oldconfigs = configs

//line sliding/sliding.gw:913
		if d > 1 {
			cutoff = milestone[d-2]
		}
		shortcut = int64(curpos - cutoff)
		maxpos = cutoff + memsize
		for source = milestone[d-1]; source != milestone[d]; source = nextsource {
			j = unpack(&board, &piece, &place, pos[(source&(memsize-1))+2:]) + 2
			nextsource = source + uint64(j)
			if nextsource&(memsize-1) < uint64(j) {
				nextsource &^= memsize - 1
			}

//line sliding/sliding.gw:984
			if style < 3 {
				for j = 0; j < 4; j++ {
					for k = 1; k <= bcount; k++ {
						move(k, delta[j], delta[j])
						if found {
							goto hurray
						}
					}
				}
			} else {

//line sliding/sliding.gw:1143
				for j = 0; j <= bcount; j++ {
					head[j] = -1
				}
				for j = 0; j <= lr+colsp; j++ {
					if k = board[j]; k != 0 {
						if k >= obst {
							k = 0
						}
						aboard[j] = k
						link[j] = head[k]
						head[k] = j
//line sliding/sliding.gw:1152
					} else {
						aboard[j] = -1
					}
				}

//line sliding/sliding.gw:1194
				for j = 0; j <= bcount; j++ {
					out[j], in[j] = -1, -1
				}
				for j = 0; j <= bcount; j++ {
					for k = head[j]; k >= ul; k = link[k] { // |aboard[k]=j|
						t = aboard[k-colsp]
						if t != j && t >= 0 && (out[t] < 0 || aboard[out[t]] != j) {
							olink[k], out[t] = out[t], k
							ilink[k-colsp], in[j] = in[j], k-colsp
						}
					}
				}

//line sliding/sliding.gw:1421
				ideals(colsp)
				if found {
					goto hurray
				}
				head[0] = lr + 1

//line sliding/sliding.gw:1177
				for j = 0; j <= bcount; j++ {
					out[j], in[j] = -1, -1
				}
				for j = 0; j <= bcount; j++ {
					for k = head[j]; k >= ul; k = link[k] { // |aboard[k]=j|
						t = aboard[k-1]
						if t != j && t >= 0 && (out[t] < 0 || aboard[out[t]] != j) {
							olink[k], out[t] = out[t], k
							ilink[k-1], in[j] = in[j], k-1
						}
					}
				}

//line sliding/sliding.gw:1427
				ideals(1)
				if found {
					goto hurray
				}

//line sliding/sliding.gw:995
			}

//line sliding/sliding.gw:925
		}

//line sliding/sliding.gw:868
		if configs == oldconfigs {
			exit(0) // 답이 없다
		}
		if verbose <= 0 {
			fmt.Fprintf(stdout, " 외 %d개.\n", configs-oldconfigs-1)
		}
	}
	fmt.Fprintf(stdout, "아직 답을 못 찾았다(maxmoves=%d)!\n", maxmoves)
	exit(0)

//line sliding/sliding.gw:130
hurray:

//line sliding/sliding.gw:931
	if d == 0 {
		fmt.Fprintf(stdout, "\n농담이겠지. 그 퍼즐은 한 수도 두지 않고 이미 풀려 있다!\n")
		exit(0)
	}
	fmt.Fprintf(stdout, "... 풀었다!\n")
	if verbose < 0 {
		exit(0)
	}

//line sliding/sliding.gw:946
	if curpos > memsize {
		maxpos = curpos - memsize
	} else {
		maxpos = 0
	}
	for j = 0; j <= lr+colsp; j++ {
		aboard[j] = board[j]
	}
	for source >= maxpos {
		d--
		if d == 0 {
			exit(0)
		}
		fmt.Fprintf(stdout, "\n%d:\n", d)
		k = int(source & (memsize - 1))
		unpack(&aboard, &apiece, &aplace, pos[k+2:])
		printBoard(&aboard, &apiece)
		source -= uint64(pos[k+1])
	}

//line sliding/sliding.gw:970
	fmt.Fprintf(stdout, "(안타깝게도 수준 %d에 이르는 길을 잊어버렸다.\n", d)
	fmt.Fprintf(stdout, " 그 부분을 다시 짜 맞춰야 하니 조금만 기다려 달라.)\n")
	for j = 0; j < hashsize; j++ {
		hash[j] = 0
	}
	unpack(&board, &piece, &place, start[:])
	found = false
	goto restart

//line sliding/sliding.gw:132
}
