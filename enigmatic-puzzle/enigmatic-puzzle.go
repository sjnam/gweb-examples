//line enigmatic-puzzle/enigmatic-puzzle.gw:50
package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
)

//line enigmatic-puzzle/enigmatic-puzzle.gw:504
const (
	nn    = 351 // 글자 짝의 수
	maxm  = 25  // 크립의 최대 길이
	maxmc = 150 // 암호문의 최대 길이
)

//line enigmatic-puzzle/enigmatic-puzzle.gw:951
const (
	memsize    = 4000
	clausesize = 6000
	maxsols    = 10000

//line enigmatic-puzzle/enigmatic-puzzle.gw:955
)

//line enigmatic-puzzle/enigmatic-puzzle.gw:1205
const maxsetups = 500

//line enigmatic-puzzle/enigmatic-puzzle.gw:1353
const maxscore = 10000

//line enigmatic-puzzle/enigmatic-puzzle.gw:100
type worker struct {

//line enigmatic-puzzle/enigmatic-puzzle.gw:276
	perm  [3][26]int // 고른 회전자 셋의 치환
	iperm [3][26]int // 그 역치환
	pos   [3]int     // 느린 것, 가운데 것, 빠른 것의 자리
	off   [3]int     // 링 설정을 뺀 회전량

//line enigmatic-puzzle/enigmatic-puzzle.gw:451
	enc [26][26][26][26]uint8 // 지금 로터로 만든 치환들

//line enigmatic-puzzle/enigmatic-puzzle.gw:564
	rep  [nn]int // 이 원소가 든 류의 대표
	size [nn]int // 대표가 이끄는 류의 크기
	bits [nn]int // 류에 나오는 글자들. 겹치면 $-1$
	link [nn]int // 같은 류의 다음 원소

//line enigmatic-puzzle/enigmatic-puzzle.gw:612
	fullswap [maxm][26]int // 지금 다루는 치환들
	used     [26]int       // 지금 다루는 글자들에 몇 번 나오는가

//line enigmatic-puzzle/enigmatic-puzzle.gw:885
	klass      [nn]int
	kbits      [nn]int
	konstraint [26]uint64
	nvars      int

//line enigmatic-puzzle/enigmatic-puzzle.gw:964
	mem     [memsize]uint32 // 리터럴 번호를 담는 칸들
	cmem    [clausesize]clauseRec
	nonspec int         // 진짜 절이 시작하는 자리
	move    [nn + 2]int // 지금까지의 선택
	sols    int         // 찾은 해의 수
	plugs   [maxsols][27]int

//line enigmatic-puzzle/enigmatic-puzzle.gw:1208
	startpos [maxsetups][3]int
	rings    [maxsetups][3]int
	start    [3]int
	now      [3]int
	root     [3]int
	prefix   int
	setups   int

//line enigmatic-puzzle/enigmatic-puzzle.gw:1362
	bestscore int
	plntxt    [maxmc]int
	plugboard [26]int
	tally     [maxscore]int

//line enigmatic-puzzle/enigmatic-puzzle.gw:1579
	cases, fails, hardcases, hardfails  int
	varsmax, clausesmax, cellsmax       int
	solsmax, setupsmax, solsbysetupsmax int

//line enigmatic-puzzle/enigmatic-puzzle.gw:102
}

//line enigmatic-puzzle/enigmatic-puzzle.gw:113
type unit struct {
	r0, r1, r2 int      // 이 칸이 맡은 회전자 배치
	p0         int      // 이 칸이 맡은 느린 회전자의 회전량
	done       bool     // 다 훑었는가
	nplain     int      // 이 칸에서 들여다본 평문의 수
	pcode      []uint16 // 평문마다의 회전량 $(p_0,p_1,p_2)$를 $26$진수 세 자리로
	hits       []cand   // 찍힐 수 있는 후보들
}

//line enigmatic-puzzle/enigmatic-puzzle.gw:127
type cand struct {
	idx   int    // 이 칸 안에서 몇 번째 평문인가
	score int    // 다섯 글자 빈도로 매긴 점수
	line  string // 일련번호를 뺀 나머지
}

//line enigmatic-puzzle/enigmatic-puzzle.gw:386
type node struct {
	parent, sibling int    // 색인. 없으면 $-1$
	del             [3]int // 세 회전량이 늘어난 양
}

//line enigmatic-puzzle/enigmatic-puzzle.gw:958
type clauseRec struct {
	start uint32 // 이 절의 칸이 시작하는 |mem| 안의 주소
	wlink uint32 // 감시 목록의 다음 절
}

//line enigmatic-puzzle/enigmatic-puzzle.gw:244
var (
	rotorName = [5]string{"I", "II", "III", "IV", "V"}
	rotorPerm = [5]string{
		"DBYJRKALSNTVOUPMZEIWCXFHQG",
		"DMPSWGCROHXLBUIKTAQJZVEYFN",
		"YWUSFHJLNPGTVXBZDRCIMAKEOQ",
		"KYHXNBDVJWATSCMRUIELFPZQOG",
		"VZBRGITYUPSDNHLXAWMJQOFECK"}
	reflector = "YRUHQSLDPXNGOKMIEBFZCWVJAT" // 반사판 \.B
)

//line enigmatic-puzzle/enigmatic-puzzle.gw:270
var (
	refl  [26]int // 반사판 치환
	mod26 [26 + 26]int

//line enigmatic-puzzle/enigmatic-puzzle.gw:273
)

//line enigmatic-puzzle/enigmatic-puzzle.gw:392
var (
	delta [676]node // $1+3+5+\cdots+51=676$
	level [26]int   // 각 층의 노드를 잇는 목록의 머리
)

//line enigmatic-puzzle/enigmatic-puzzle.gw:511
var rowadd = [26]int{0, 25, 49, 72, 94, 115, 135, 154, 172, 189, 205, 220,
	234, 247, 259, 270, 280, 289, 297, 304, 310, 315, 319, 322, 324, 325}

//line enigmatic-puzzle/enigmatic-puzzle.gw:519
var (
	self  [nn]int // $v\mapsto v$
	ones  [nn]int // 모두 $1$
	bits0 [nn]int // 짝 하나만 든 류의 비트
)

//line enigmatic-puzzle/enigmatic-puzzle.gw:549
var locTab [26][26]int

//line enigmatic-puzzle/enigmatic-puzzle.gw:561
var name [nn]string

//line enigmatic-puzzle/enigmatic-puzzle.gw:602
var (
	plaintext  [maxm]int  // 주어진 크립
	ciphertext [maxmc]int // 주어진 암호문
	plainsize  int
	ciphersize int
	pused      [26]int // 크립에 이 글자가 몇 번 나오는가
	corpusFile = "VOL1TEXT"

//line enigmatic-puzzle/enigmatic-puzzle.gw:609
)

//line enigmatic-puzzle/enigmatic-puzzle.gw:1356
var (
	score [26][26][26][26][26]int32
	tally [maxscore]int

//line enigmatic-puzzle/enigmatic-puzzle.gw:1359
)

//line enigmatic-puzzle/enigmatic-puzzle.gw:1569
var (
	count                               int
	cases, fails, hardcases, hardfails  int
	varsmax, clausesmax, cellsmax       int
	solsmax, setupsmax, solsbysetupsmax int

//line enigmatic-puzzle/enigmatic-puzzle.gw:1574
)

//line enigmatic-puzzle/enigmatic-puzzle.gw:552
func loc(i, j int) int { return locTab[i][j] }

//line enigmatic-puzzle/enigmatic-puzzle.gw:574
func (w *worker) yewnion(u, v int) int {
	rep, size, bits, link := &w.rep, &w.size, &w.bits, &w.link
	s, t := rep[u], rep[v]
	if s == t {
		return s
	}
	if size[s] < size[t] {
		s, t = t, s
	}
	rep[t] = s
	for p := link[t]; p != t; p = link[p] {
		rep[p] = s
	}
	size[s] += size[t]
	if bits[s]&bits[t] != 0 {
		bits[s] = -1
	} else {
		bits[s] += bits[t]
	}
	link[s], link[t] = link[t], link[s]
	return s
}

//line enigmatic-puzzle/enigmatic-puzzle.gw:673
func (w *worker) scan(un *unit) {
	perm, iperm, pos, off, enc := &w.perm, &w.iperm, &w.pos, &w.off, &w.enc
	var k, jj, kk, p1, p2, pp int
	r0, r1, r2, p0 := un.r0, un.r1, un.r2, un.p0
	w.bestscore = 0 // 칸마다 새로 센다. 그래야 되풀 때 빠뜨리는 것이 없다

//line enigmatic-puzzle/enigmatic-puzzle.gw:697
	k, jj = 0, r0

//line enigmatic-puzzle/enigmatic-puzzle.gw:689
	for i := 0; i < 26; i++ {
		perm[k][i] = int(rotorPerm[jj][i] - 'A')
	}
	for i := 0; i < 26; i++ {
		iperm[k][perm[k][i]] = i
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:679

//line enigmatic-puzzle/enigmatic-puzzle.gw:701
	k, jj = 1, r1

//line enigmatic-puzzle/enigmatic-puzzle.gw:689
	for i := 0; i < 26; i++ {
		perm[k][i] = int(rotorPerm[jj][i] - 'A')
	}
	for i := 0; i < 26; i++ {
		iperm[k][perm[k][i]] = i
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:680

//line enigmatic-puzzle/enigmatic-puzzle.gw:705
	k, jj = 2, r2

//line enigmatic-puzzle/enigmatic-puzzle.gw:689
	for i := 0; i < 26; i++ {
		perm[k][i] = int(rotorPerm[jj][i] - 'A')
	}
	for i := 0; i < 26; i++ {
		iperm[k][perm[k][i]] = i
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:681

//line enigmatic-puzzle/enigmatic-puzzle.gw:454
	for off[0] = 0; off[0] < 26; off[0]++ {
		for off[1] = 0; off[1] < 26; off[1]++ {
			for off[2] = 0; off[2] < 26; off[2]++ {
				for j := 0; j < 26; j++ {
					c := j

//line enigmatic-puzzle/enigmatic-puzzle.gw:286
					c = mod26[perm[2][mod26[c+off[2]]]+26-off[2]]
					c = mod26[perm[1][mod26[c+off[1]]]+26-off[1]]
					c = mod26[perm[0][mod26[c+off[0]]]+26-off[0]]
					c = refl[c]
					c = mod26[iperm[0][mod26[c+off[0]]]+26-off[0]]
					c = mod26[iperm[1][mod26[c+off[1]]]+26-off[1]]
					c = mod26[iperm[2][mod26[c+off[2]]]+26-off[2]]

//line enigmatic-puzzle/enigmatic-puzzle.gw:460
					enc[off[0]][off[1]][off[2]][j] = uint8(c)
				}
			}
		}
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:682

//line enigmatic-puzzle/enigmatic-puzzle.gw:711
	for p1 = 0; p1 < 26; p1++ {
		for p2 = 0; p2 < 26; p2++ {

//line enigmatic-puzzle/enigmatic-puzzle.gw:722
			for pp = level[plainsize-1]; pp >= 0; pp = delta[pp].sibling {

//line enigmatic-puzzle/enigmatic-puzzle.gw:737
				for k, q := plainsize-1, pp; k >= 0; k, q = k-1, delta[q].parent {
					d := delta[q].del
					e := &enc[mod26[p0+d[0]]][mod26[p1+d[1]]][mod26[p2+d[2]]]
					for j := 0; j < 26; j++ {
						w.fullswap[k][j] = int(e[j])
					}
				}

//line enigmatic-puzzle/enigmatic-puzzle.gw:724
			nextkk:
				for kk = 0; kk+plainsize <= ciphersize; kk++ {

//line enigmatic-puzzle/enigmatic-puzzle.gw:749
					clash := false
					for i := 0; i < plainsize; i++ {
						if plaintext[i] == ciphertext[kk+i] {
							clash = true
							break
						}
					}
					if clash {
						continue
					}

//line enigmatic-puzzle/enigmatic-puzzle.gw:727

//line enigmatic-puzzle/enigmatic-puzzle.gw:761
					w.used = pused
					for i := 0; i < plainsize; i++ {
						w.used[ciphertext[kk+i]]++
					}

//line enigmatic-puzzle/enigmatic-puzzle.gw:728

//line enigmatic-puzzle/enigmatic-puzzle.gw:775
					copy(w.rep[:], self[:])
					copy(w.link[:], self[:])
					copy(w.size[:], ones[:])
					copy(w.bits[:], bits0[:])
					for k := 0; k < plainsize; k++ {
						for i := 0; i < 26; i++ {
							w.yewnion(loc(plaintext[k], i), loc(ciphertext[kk+k], w.fullswap[k][i]))
						}
					}

//line enigmatic-puzzle/enigmatic-puzzle.gw:729

//line enigmatic-puzzle/enigmatic-puzzle.gw:802
					giant, hit := -1, 0
					for i := 0; i < 26; i++ {
						if w.used[i] == 0 {
							continue
						}

//line enigmatic-puzzle/enigmatic-puzzle.gw:828
						c := 0
						for j := 0; j < 26; j++ {
							if s := w.rep[loc(i, j)]; w.bits[s] >= 0 {
								c, hit = c+1, s
							}
						}

//line enigmatic-puzzle/enigmatic-puzzle.gw:808
						if c == 0 {
							continue nextkk // 글자 |i|가 지워졌으니 해가 아니다
						}
						if c == 1 { // |hit|이 강제류다
							if giant < 0 {
								giant = hit
							} else if giant != hit {
								giant = w.yewnion(giant, hit)
								if w.bits[giant] < 0 {
									continue nextkk
								}
							}
						}
					}
					if giant >= 0 {

//line enigmatic-puzzle/enigmatic-puzzle.gw:843
						for {
							change := false
							for k := 0; k < nn; k++ {
								if w.rep[k] == k && w.bits[k] >= 0 && k != giant && w.bits[k]&w.bits[giant] != 0 {
									change, w.bits[k] = true, -1
								}
							}
							if !change {
								break
							}

//line enigmatic-puzzle/enigmatic-puzzle.gw:857
							for i := 0; i < 26; i++ {
								if w.used[i] == 0 || (1<<i)&w.bits[giant] != 0 {
									continue
								}

//line enigmatic-puzzle/enigmatic-puzzle.gw:828
								c := 0
								for j := 0; j < 26; j++ {
									if s := w.rep[loc(i, j)]; w.bits[s] >= 0 {
										c, hit = c+1, s
									}
								}

//line enigmatic-puzzle/enigmatic-puzzle.gw:862
								if c == 0 {
									continue nextkk
								}
								if c == 1 {
									giant = w.yewnion(giant, hit)
									if w.bits[giant] < 0 {
										continue nextkk
									}
								}
							}

//line enigmatic-puzzle/enigmatic-puzzle.gw:854
						}

//line enigmatic-puzzle/enigmatic-puzzle.gw:824
					}

//line enigmatic-puzzle/enigmatic-puzzle.gw:891
					w.cases++
					w.nvars = 0
					for k := 0; k < nn; k++ {
						if w.rep[k] == k && w.bits[k] >= 0 {
							w.klass[w.nvars], w.kbits[w.nvars] = k, w.bits[k]
							w.nvars++
						}
					}
					if w.nvars > w.varsmax {
						w.varsmax = w.nvars
					}
					w.satSolve()
					if w.sols == 0 {
						w.fails++
						if w.nvars > 64 {
							w.hardfails++
						}
					} else {

//line enigmatic-puzzle/enigmatic-puzzle.gw:1221
						w.setups, w.prefix = 0, kk
						w.root[0], w.root[1], w.root[2] = p0, p1, p2
						d := delta[pp].del
						switch {
						case d[0] != 0:

//line enigmatic-puzzle/enigmatic-puzzle.gw:1237
							if d[1] == 1 {
								w.outbig(w.prefix + 1)
							} else {
								q := delta[pp].parent
								for delta[q].del[0] != 0 {
									q = delta[q].parent
								}
								w.outbig(w.prefix + 1 + delta[q].del[2])
							}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1227
						case d[1] != 0:

//line enigmatic-puzzle/enigmatic-puzzle.gw:1248
							q := delta[pp].parent
							for delta[q].del[1] != 0 {
								q = delta[q].parent
							}
							w.outmedium((w.prefix + 1 + delta[q].del[2]) % 26)

//line enigmatic-puzzle/enigmatic-puzzle.gw:1229
						default:

//line enigmatic-puzzle/enigmatic-puzzle.gw:1258
							for k := (w.prefix + plainsize) % 26; k != (w.prefix+1)%26; k = (k + 1) % 26 {
								w.outmedium(k)
							}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1231
						}
						if w.sols*w.setups > w.solsbysetupsmax {
							w.solsbysetupsmax = w.sols * w.setups
						}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1408
						for i := 0; i < w.setups; i++ {
							for j := 0; j < w.sols; j++ {

//line enigmatic-puzzle/enigmatic-puzzle.gw:1415
								un.nplain++
								un.pcode = append(un.pcode, uint16((p0*26+p1)*26+p2))
								for k := 0; k < 3; k++ {
									pos[k] = w.startpos[i][k]
									off[k] = mod26[pos[k]+26-w.rings[i][k]]
								}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1435
								for k := 0; w.plugs[j][k] >= 0; k++ {
									nm := name[w.plugs[j][k]]
									u, v := int(nm[0]-'A'), int(nm[1]-'A')
									w.plugboard[u], w.plugboard[v] = v, u
								}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1422
								for k := 0; k < ciphersize; k++ {
									c := ciphertext[k]

//line enigmatic-puzzle/enigmatic-puzzle.gw:302
									switch {
									case pos[1] == 25: // 큰 자리올림: 셋이 함께 돈다
										pos[0], off[0] = mod26[pos[0]+1], mod26[off[0]+1]
										fallthrough
									case pos[2] == 25: // 가운데와 빠른 것이 돈다
										pos[1], off[1] = mod26[pos[1]+1], mod26[off[1]+1]
										fallthrough
									default: // 빠른 것만 돈다
										pos[2], off[2] = mod26[pos[2]+1], mod26[off[2]+1]
									}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1425
									c = w.plugboard[c]

//line enigmatic-puzzle/enigmatic-puzzle.gw:286
									c = mod26[perm[2][mod26[c+off[2]]]+26-off[2]]
									c = mod26[perm[1][mod26[c+off[1]]]+26-off[1]]
									c = mod26[perm[0][mod26[c+off[0]]]+26-off[0]]
									c = refl[c]
									c = mod26[iperm[0][mod26[c+off[0]]]+26-off[0]]
									c = mod26[iperm[1][mod26[c+off[1]]]+26-off[1]]
									c = mod26[iperm[2][mod26[c+off[2]]]+26-off[2]]

//line enigmatic-puzzle/enigmatic-puzzle.gw:1427
									w.plntxt[k] = w.plugboard[c]
								}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1445
								for k := 0; k < plainsize; k++ {
									if w.plntxt[k+w.prefix] != plaintext[k] {
										fmt.Fprintln(os.Stderr, "이런, 내가 뭔가 잘못했다.")
									}
								}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1461
								s := 0
								for k := 4; k < ciphersize; k++ {
									s += int(score[w.plntxt[k-4]][w.plntxt[k-3]][w.plntxt[k-2]][w.plntxt[k-1]][w.plntxt[k]])
								}
								if s < maxscore {
									w.tally[s]++
								}
								if s >= w.bestscore || s >= 6000 {

//line enigmatic-puzzle/enigmatic-puzzle.gw:1474
									var b strings.Builder
									for k := 0; k < ciphersize; k++ {
										b.WriteByte(byte('A' + w.plntxt[k]))
									}
									fmt.Fprintf(&b, " %s %s %s %c%c%c %c%c%c", rotorName[r0], rotorName[r1], rotorName[r2],
										w.startpos[i][0]+'A', w.startpos[i][1]+'A', w.startpos[i][2]+'A',
										w.rings[i][0]+'A', w.rings[i][1]+'A', w.rings[i][2]+'A')
									for k := 0; w.plugs[j][k] >= 0; k++ {
										if nm := name[w.plugs[j][k]]; nm[0] != nm[1] {
											b.WriteByte(' ')
											b.WriteString(nm)
										}
									}
									fmt.Fprintf(&b, " (%c%c%c) %6d", p0+'A', p1+'A', p2+'A', s)
									un.hits = append(un.hits, cand{un.nplain, s, b.String()})

//line enigmatic-puzzle/enigmatic-puzzle.gw:1470
									w.bestscore = s
								}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1411
							}
						}

//line enigmatic-puzzle/enigmatic-puzzle.gw:910
					}

//line enigmatic-puzzle/enigmatic-puzzle.gw:730
				}
			}

//line enigmatic-puzzle/enigmatic-puzzle.gw:714
		}
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:683
}

//line enigmatic-puzzle/enigmatic-puzzle.gw:927
func (wk *worker) satSolve() {
	mem, cmem, move := &wk.mem, &wk.cmem, &wk.move
	klass, kbits, konstraint := &wk.klass, &wk.kbits, &wk.konstraint
	plugs, link := &wk.plugs, &wk.link
	nvars := wk.nvars
	sols, vars := 0, nvars
	clauses, cells := nvars+nvars+2, 0
	wk.nonspec = clauses
	defer func() {
		wk.sols = sols

//line enigmatic-puzzle/enigmatic-puzzle.gw:1191
		for c := 0; c <= clauses; c++ {
			cmem[c] = clauseRec{}
		}

//line enigmatic-puzzle/enigmatic-puzzle.gw:938
	}()

//line enigmatic-puzzle/enigmatic-puzzle.gw:984
	for j := 0; j < nvars; j++ {
		for k := j + 1; k < nvars; k++ {
			if kbits[j]&kbits[k] != 0 {

//line enigmatic-puzzle/enigmatic-puzzle.gw:1014
				st := cells
				mem[cells] = uint32(j + j + 3)   // $\bar x_j$
				mem[cells+1] = uint32(k + k + 3) // $\bar x_k$
				cells += 2

//line enigmatic-puzzle/enigmatic-puzzle.gw:1004
				if cells == st {
					return // 빈 절이 나왔다---풀 수 없다
				}
				w := int(mem[st])
				cmem[clauses].wlink = cmem[w].wlink
				cmem[w].wlink = uint32(clauses)
				clauses++
				cmem[clauses].start = uint32(cells)

//line enigmatic-puzzle/enigmatic-puzzle.gw:988
			}
		}
	}
	if nvars > 64 {

//line enigmatic-puzzle/enigmatic-puzzle.gw:1070
		wk.hardcases++
		for i := 0; i < 26; i++ {
			st := cells
			for k := 0; k < nvars; k++ {
				if (1<<i)&kbits[k] != 0 {
					mem[cells] = uint32(k + k + 2) // $x_k$
					cells++
				}
			}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1004
			if cells == st {
				return // 빈 절이 나왔다---풀 수 없다
			}
			w := int(mem[st])
			cmem[clauses].wlink = cmem[w].wlink
			cmem[w].wlink = uint32(clauses)
			clauses++
			cmem[clauses].start = uint32(cells)

//line enigmatic-puzzle/enigmatic-puzzle.gw:1080
		}

//line enigmatic-puzzle/enigmatic-puzzle.gw:993
	} else {

//line enigmatic-puzzle/enigmatic-puzzle.gw:1021
		mk := 0
		for i := 0; i < 26; i++ {
			var bb uint64
			for k := 0; k < nvars; k++ {
				if (1<<i)&kbits[k] != 0 {
					bb += 1 << k
				}
			}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1039
			k := 0
			for k < mk {
				if konstraint[k]&bb == konstraint[k] {
					break // |bb|가 삼켜진다
				}
				if konstraint[k]&bb == bb { // |bb|가 앞의 것을 삼킨다
					mk--
					konstraint[k] = konstraint[mk]
					continue
				}
				k++
			}
			if k == mk {
				konstraint[mk] = bb
				mk++
			}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1030
		}
		for j := 0; j < mk; j++ {

//line enigmatic-puzzle/enigmatic-puzzle.gw:1057
			st := cells
			for k, bb := 0, uint64(1); bb != 0 && bb <= konstraint[j]; k, bb = k+1, bb<<1 {
				if bb&konstraint[j] != 0 {
					mem[cells] = uint32(k + k + 2) // $x_k$
					cells++
				}
			}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1004
			if cells == st {
				return // 빈 절이 나왔다---풀 수 없다
			}
			w := int(mem[st])
			cmem[clauses].wlink = cmem[w].wlink
			cmem[w].wlink = uint32(clauses)
			clauses++
			cmem[clauses].start = uint32(cells)

//line enigmatic-puzzle/enigmatic-puzzle.gw:1033
		}

//line enigmatic-puzzle/enigmatic-puzzle.gw:995
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:940

//line enigmatic-puzzle/enigmatic-puzzle.gw:1092
	var c, i, j, k, p, q, w uint32
	var level, parity int
	level = 1
newlevel:
	if level > vars {

//line enigmatic-puzzle/enigmatic-puzzle.gw:1156
		jj := 0
		for k := 1; k < level; k++ {
			if move[k]&1 != 0 {
				continue // $x_{k-1}$이 거짓이다
			}
			s := klass[k-1]
			plugs[sols][jj] = s
			jj++
			for pp := link[s]; pp != s; pp = link[pp] {
				plugs[sols][jj] = pp
				jj++
			}
			plugs[sols][jj] = -1
		}
		sols++
		if sols > wk.solsmax {
			if sols >= maxsols {
				fmt.Fprintln(os.Stderr, "SAT 해가 너무 많다!")
				os.Exit(1)
			}
			wk.solsmax = sols
		}
		if cells > wk.cellsmax {
			wk.cellsmax = cells
		}
		if clauses > wk.clausesmax {
			wk.clausesmax = clauses
		}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1098
		goto backtrack
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1121
	if cmem[level+level+1].wlink != 0 || cmem[level+level].wlink == 0 {
		move[level] = 1
	} else {
		move[level] = 0
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1101
tryit:
	parity = move[level] & 1
	w = uint32(level + level + 1 - parity)

//line enigmatic-puzzle/enigmatic-puzzle.gw:1131
	for c = cmem[w].wlink; c != 0; c = q {
		i, q, j = cmem[c].start, cmem[c].wlink, cmem[c+1].start
		for p = i + 1; p < j; p++ {
			k = mem[p]
			if k >= uint32(level+level) || (int(k)^move[k>>1])&1 == 0 {
				break
			}
		}
		if p == j { // 절 |c|가 비었다
			cmem[w].wlink = c
			goto tryagain
		}
		mem[i], mem[p] = k, w
		cmem[c].wlink, cmem[k].wlink = cmem[k].wlink, c
	}
	cmem[w].wlink = 0

//line enigmatic-puzzle/enigmatic-puzzle.gw:1105
	level++
	goto newlevel
tryagain:
	if move[level] < 2 {
		move[level] = 3 - move[level]
		goto tryit
	}
backtrack:
	if level > 1 {
		level--
		goto tryagain
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:941
}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1266
func (w *worker) outbig(bigcarry int) {
	start, now, root := &w.start, &w.now, &w.root
	startpos, rings, prefix := &w.startpos, &w.rings, w.prefix
	carry := (bigcarry - 1) % 26
	start[2] = 25 - carry
	start[1] = 24 - (bigcarry-1)/26
	if bigcarry <= prefix {
		now[0] = 1
	} else {
		now[0] = 0
	}
	now[2] = (start[2] + prefix + 1) % 26
	now[1] = start[1] + (start[2]+prefix+1)/26 - 25*now[0]

//line enigmatic-puzzle/enigmatic-puzzle.gw:1283
	for i := 0; i < 3; i++ {
		startpos[w.setups][i] = start[i]
		rings[w.setups][i] = (now[i] + 26 - root[i]) % 26
	}
	w.setups++
	if w.setups > w.setupsmax {
		if w.setups >= maxsetups {
			fmt.Fprintln(os.Stderr, "한 배치에 설정이 너무 많다!")
			os.Exit(1)
		}
		w.setupsmax = w.setups
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1280
}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1310
func (w *worker) outmedium(carry int) {
	start, now, root := &w.start, &w.now, &w.root
	startpos, rings, prefix := &w.startpos, &w.rings, w.prefix

//line enigmatic-puzzle/enigmatic-puzzle.gw:1322
	start[2] = 25 - carry
	start[1] = 0
	now[2] = (start[2] + prefix + 1) % 26
	now[1] = (start[2] + prefix + 1) / 26
	now[0] = 0

//line enigmatic-puzzle/enigmatic-puzzle.gw:1283
	for i := 0; i < 3; i++ {
		startpos[w.setups][i] = start[i]
		rings[w.setups][i] = (now[i] + 26 - root[i]) % 26
	}
	w.setups++
	if w.setups > w.setupsmax {
		if w.setups >= maxsetups {
			fmt.Fprintln(os.Stderr, "한 배치에 설정이 너무 많다!")
			os.Exit(1)
		}
		w.setupsmax = w.setups
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1314
	for bigcarry := carry + 1; bigcarry < ciphersize; bigcarry += 26 {
		if bigcarry <= prefix || bigcarry >= prefix+plainsize {
			w.outbig(bigcarry)
		}
	}
}

//line enigmatic-puzzle/enigmatic-puzzle.gw:66
func main() {

//line enigmatic-puzzle/enigmatic-puzzle.gw:1600
	var k int

//line enigmatic-puzzle/enigmatic-puzzle.gw:68

//line enigmatic-puzzle/enigmatic-puzzle.gw:616
	args := os.Args[1:]
	if len(args) >= 3 {
		corpusFile, args = args[2], args[:2]
	}
	if len(args) != 2 {
		fmt.Fprintf(os.Stderr, "사용법: %s 크립 암호문 [원문파일]\n", os.Args[0])
		os.Exit(1)
	}
	crib, cipher := args[0], args[1]

//line enigmatic-puzzle/enigmatic-puzzle.gw:630
	plainsize, ciphersize = len(crib), len(cipher)
	if plainsize > maxm || ciphersize > maxmc || plainsize > ciphersize {
		fmt.Fprintf(os.Stderr, "크립은 %d글자까지, 암호문은 %d글자까지, 그리고 크립이 더 짧아야 한다!\n",
			maxm, maxmc)
		os.Exit(1)
	}
	for i, ch := range []byte(crib + cipher) {
		if ch < 'A' || ch > 'Z' {
			fmt.Fprintln(os.Stderr, "글자는 모두 대문자여야 한다!")
			os.Exit(1)
		}
		if i < plainsize {
			plaintext[i] = int(ch - 'A')
			pused[plaintext[i]]++
		} else {
			ciphertext[i-plainsize] = int(ch - 'A')
		}
	}
	fmt.Fprintf(os.Stderr, "크립 %d글자, 암호문 %d글자로 시작한다.\n", plainsize, ciphersize)

//line enigmatic-puzzle/enigmatic-puzzle.gw:69

//line enigmatic-puzzle/enigmatic-puzzle.gw:651
	for i := 0; i < 26; i++ {
		mod26[i], mod26[i+26] = i, i
		refl[i] = int(reflector[i] - 'A')
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:526
	for i := 0; i < 26; i++ {
		for j := 0; j < 26; j++ {
			if i <= j {
				locTab[i][j] = rowadd[i] + j
			} else {
				locTab[i][j] = rowadd[j] + i
			}
		}
	}
	for v := 0; v < nn; v++ {
		self[v], ones[v] = v, 1
	}
	for i := 0; i < 26; i++ {
		for j := i; j < 26; j++ {
			bits0[loc(i, j)] = (1 << i) | (1 << j)
		}
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:403
	for k := range level {
		level[k] = -1
	}
	delta[0].parent, delta[0].sibling = -1, -1
	j, p := 1, 0

//line enigmatic-puzzle/enigmatic-puzzle.gw:418
	k = 1
	newnode := func(a, b, c int) {
		delta[j].parent, delta[j].sibling = p, level[k]
		delta[j].del = [3]int{a, b, c}
		level[k] = j
		j++
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:409
	newnode(0, 0, 1)
	newnode(0, 1, 1)
	newnode(1, 1, 1)

//line enigmatic-puzzle/enigmatic-puzzle.gw:427
	for k = 2; k < 26; k++ {
		for p = level[k-1]; p >= 0; p = delta[p].sibling {
			d := delta[p].del
			switch {
			case d[0] != 0:
				newnode(1, d[1], k)
			case d[1] == 0:
				newnode(0, 0, k)
				newnode(0, 1, k)
			default:
				newnode(0, 1, k)
				if delta[delta[p].parent].del[1] == 0 {
					newnode(1, 2, k)
				}
			}
		}
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:657
	for i := 0; i < 26; i++ {
		for j := i; j < 26; j++ {
			name[loc(i, j)] = string([]byte{byte('A' + i), byte('A' + j)})
		}
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1371
	text, err := os.ReadFile(corpusFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "원문 파일을 열 수 없다: %v\n", err)
		os.Exit(1)
	}
	text = []byte(strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r
		}
		return -1
	}, string(text)))
	if len(text) < 5 {
		fmt.Fprintf(os.Stderr, "원문 %s에 대문자가 너무 적다!\n", corpusFile)
		os.Exit(1)
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1393
	var w [5]int
	for i := 0; i < 4; i++ {
		w[i+1] = int(text[i] - 'A')
	}
	for i := 4; i < len(text); i++ {
		w[0], w[1], w[2], w[3], w[4] = w[1], w[2], w[3], w[4], int(text[i]-'A')
		score[w[0]][w[1]][w[2]][w[3]][w[4]]++
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1387
	fmt.Fprintf(os.Stderr, "원문 %s에서 대문자 %d개를 읽었다.\n", corpusFile, len(text))

//line enigmatic-puzzle/enigmatic-puzzle.gw:70

//line enigmatic-puzzle/enigmatic-puzzle.gw:137
	var units []unit
	for r0 := 0; r0 < 5; r0++ {
		for r1 := 0; r1 < 5; r1++ {
			if r1 == r0 {
				continue
			}
			for r2 := 0; r2 < 5; r2++ {
				if r2 == r0 || r2 == r1 {
					continue
				}
				for p0 := 0; p0 < 26; p0++ {
					units = append(units, unit{r0: r0, r1: r1, r2: r2, p0: p0})
				}
			}
		}
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:163
	nw := runtime.NumCPU()
	if nw > len(units) {
		nw = len(units)
	}
	workers := make([]*worker, nw)
	var next int64
	var wg sync.WaitGroup
	var emit sync.Mutex
	ndone, best, base := 0, 0, 0
	for t := range workers {
		workers[t] = new(worker)
		wg.Add(1)
		go func(w *worker) {
			defer wg.Done()
			for {
				n := int(atomic.AddInt64(&next, 1)) - 1
				if n >= len(units) {
					return
				}
				w.scan(&units[n])

//line enigmatic-puzzle/enigmatic-puzzle.gw:1509
				emit.Lock()
				units[n].done = true
				for ndone < len(units) && units[ndone].done {

//line enigmatic-puzzle/enigmatic-puzzle.gw:1524
					u := &units[ndone]
					for _, h := range u.hits {
						if h.score >= best || h.score >= 6000 {
							fmt.Printf("%s %d\n", h.line, base+h.idx)
							best = h.score
						}
					}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1541
					for m := (base/250000 + 1) * 250000; m <= base+u.nplain; m += 250000 {
						pc := int(u.pcode[m-base-1])
						fmt.Fprintf(os.Stderr, "... 여기까지 평문 %d개, %s %s %s %c%c%c\n", m,
							rotorName[u.r0], rotorName[u.r1], rotorName[u.r2],
							pc/676+'A', pc/26%26+'A', pc%26+'A')
					}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1532
					base += u.nplain
					u.hits, u.pcode = nil, nil

//line enigmatic-puzzle/enigmatic-puzzle.gw:1513
					ndone++
				}
				emit.Unlock()

//line enigmatic-puzzle/enigmatic-puzzle.gw:184
			}
		}(workers[t])
	}
	wg.Wait()
	count = base

//line enigmatic-puzzle/enigmatic-puzzle.gw:71

//line enigmatic-puzzle/enigmatic-puzzle.gw:1552
	for _, w := range workers {
		for s := 0; s < maxscore; s++ {
			tally[s] += w.tally[s]
		}
		cases, fails = cases+w.cases, fails+w.fails
		hardcases, hardfails = hardcases+w.hardcases, hardfails+w.hardfails
		varsmax, clausesmax = max(varsmax, w.varsmax), max(clausesmax, w.clausesmax)
		cellsmax, solsmax = max(cellsmax, w.cellsmax), max(solsmax, w.solsmax)
		setupsmax = max(setupsmax, w.setupsmax)
		solsbysetupsmax = max(solsbysetupsmax, w.solsbysetupsmax)
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:72

//line enigmatic-puzzle/enigmatic-puzzle.gw:1584
	for s := 0; s < maxscore; s++ {
		if tally[s] != 0 {
			fmt.Printf("%10d:%10d\n", s, tally[s])
		}
	}
	fmt.Fprintf(os.Stderr, "모두 해서 평문 %d개를 들여다보았다.\n", count)
	fmt.Fprintf(os.Stderr, " %d/%d 경우에 해가 없었고, 그중 어려운 것은 %d/%d다.\n",
		fails, cases, hardfails, hardcases)
	fmt.Fprintf(os.Stderr, "최대 변수 %d개, 절 %d개, 칸 %d개,\n", varsmax, clausesmax, cellsmax)
	fmt.Fprintf(os.Stderr, " 최대 해 %d개, 설정 %d개, 해 곱하기 설정 %d개.\n",
		solsmax, setupsmax, solsbysetupsmax)

//line enigmatic-puzzle/enigmatic-puzzle.gw:73
}
