//line enigmatic-puzzle/enigmatic-puzzle.gw:66
package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
)

//line enigmatic-puzzle/enigmatic-puzzle.gw:564
const (
	nn    = 351 // number of letter pairs
	maxm  = 25  // maximum length of the crib
	maxmc = 150 // maximum length of the ciphertext
)

//line enigmatic-puzzle/enigmatic-puzzle.gw:1040
const (
	memsize    = 4000
	clausesize = 6000
	maxsols    = 10000

//line enigmatic-puzzle/enigmatic-puzzle.gw:1044
)

//line enigmatic-puzzle/enigmatic-puzzle.gw:1311
const maxsetups = 500

//line enigmatic-puzzle/enigmatic-puzzle.gw:1474
const maxscore = 10000

//line enigmatic-puzzle/enigmatic-puzzle.gw:124
type worker struct {

//line enigmatic-puzzle/enigmatic-puzzle.gw:316
	perm  [3][26]int // permutations of the three chosen rotors
	iperm [3][26]int // their inverses
	pos   [3]int     // positions of the slow, middle, and fast rotors
	off   [3]int     // offsets, without the ring settings

//line enigmatic-puzzle/enigmatic-puzzle.gw:502
	enc [26][26][26][26]uint8 // permutations made with the current rotors

//line enigmatic-puzzle/enigmatic-puzzle.gw:627
	rep  [nn]int // representative of the class containing this element
	size [nn]int // size of the class headed by a representative
	bits [nn]int // letters appearing in the class; $-1$ if some letter repeats
	link [nn]int // next element of the same class

//line enigmatic-puzzle/enigmatic-puzzle.gw:677
	fullswap [maxm][26]int // the permutations under consideration
	used     [26]int       // how many times it appears in the letters under consideration

//line enigmatic-puzzle/enigmatic-puzzle.gw:968
	klass      [nn]int
	kbits      [nn]int
	konstraint [26]uint64
	nvars      int

//line enigmatic-puzzle/enigmatic-puzzle.gw:1053
	mem     [memsize]uint32 // the cells, holding literal numbers
	cmem    [clausesize]clauseRec
	nonspec int         // where the real clauses begin
	move    [nn + 2]int // the choices so far
	sols    int         // number of solutions found
	plugs   [maxsols][27]int

//line enigmatic-puzzle/enigmatic-puzzle.gw:1314
	startpos [maxsetups][3]int
	rings    [maxsetups][3]int
	start    [3]int
	now      [3]int
	root     [3]int
	prefix   int
	setups   int

//line enigmatic-puzzle/enigmatic-puzzle.gw:1483
	bestscore int
	plntxt    [maxmc]int
	plugboard [26]int
	tally     [maxscore]int

//line enigmatic-puzzle/enigmatic-puzzle.gw:1716
	cases, fails, hardcases, hardfails  int
	varsmax, clausesmax, cellsmax       int
	solsmax, setupsmax, solsbysetupsmax int

//line enigmatic-puzzle/enigmatic-puzzle.gw:126
}

//line enigmatic-puzzle/enigmatic-puzzle.gw:140
type unit struct {
	r0, r1, r2 int      // the rotor arrangement of this unit
	p0         int      // the slow rotor's offset for this unit
	done       bool     // has it been scanned completely?
	nplain     int      // number of plaintexts examined in this unit
	pcode      []uint16 // offsets $(p_0,p_1,p_2)$ of each plaintext, as three base-$26$ digits
	hits       []cand   // candidates that might be printed
}

//line enigmatic-puzzle/enigmatic-puzzle.gw:155
type cand struct {
	idx   int    // which plaintext of this unit it is
	score int    // score from the five-letter frequencies
	line  string // everything but the serial number
}

//line enigmatic-puzzle/enigmatic-puzzle.gw:434
type node struct {
	parent, sibling int    // indices; $-1$ if none
	del             [3]int // how much the three offsets have increased
}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1047
type clauseRec struct {
	start uint32 // address in |mem| where this clause's cells start
	wlink uint32 // next clause in the watch list
}

//line enigmatic-puzzle/enigmatic-puzzle.gw:281
var (
	rotorName = [5]string{"I", "II", "III", "IV", "V"}
	rotorPerm = [5]string{
		"DBYJRKALSNTVOUPMZEIWCXFHQG",
		"DMPSWGCROHXLBUIKTAQJZVEYFN",
		"YWUSFHJLNPGTVXBZDRCIMAKEOQ",
		"KYHXNBDVJWATSCMRUIELFPZQOG",
		"VZBRGITYUPSDNHLXAWMJQOFECK"}
	reflector = "YRUHQSLDPXNGOKMIEBFZCWVJAT" // reflector \.B
)

//line enigmatic-puzzle/enigmatic-puzzle.gw:310
var (
	refl  [26]int // the reflector's permutation
	mod26 [26 + 26]int

//line enigmatic-puzzle/enigmatic-puzzle.gw:313
)

//line enigmatic-puzzle/enigmatic-puzzle.gw:440
var (
	delta [676]node // $1+3+5+\cdots+51=676$
	level [26]int   // head of the list linking the nodes of each level
)

//line enigmatic-puzzle/enigmatic-puzzle.gw:571
var rowadd = [26]int{0, 25, 49, 72, 94, 115, 135, 154, 172, 189, 205, 220,
	234, 247, 259, 270, 280, 289, 297, 304, 310, 315, 319, 322, 324, 325}

//line enigmatic-puzzle/enigmatic-puzzle.gw:580
var (
	self  [nn]int // $v\mapsto v$
	ones  [nn]int // all $1$
	bits0 [nn]int // bits of a class containing a single pair
)

//line enigmatic-puzzle/enigmatic-puzzle.gw:611
var locTab [26][26]int

//line enigmatic-puzzle/enigmatic-puzzle.gw:624
var name [nn]string

//line enigmatic-puzzle/enigmatic-puzzle.gw:667
var (
	plaintext  [maxm]int  // the given crib
	ciphertext [maxmc]int // the given ciphertext
	plainsize  int
	ciphersize int
	pused      [26]int // how many times this letter appears in the crib
	corpusFile = "VOL1TEXT"

//line enigmatic-puzzle/enigmatic-puzzle.gw:674
)

//line enigmatic-puzzle/enigmatic-puzzle.gw:1477
var (
	score [26][26][26][26][26]int32
	tally [maxscore]int

//line enigmatic-puzzle/enigmatic-puzzle.gw:1480
)

//line enigmatic-puzzle/enigmatic-puzzle.gw:1705
var (
	count                               int
	cases, fails, hardcases, hardfails  int
	varsmax, clausesmax, cellsmax       int
	solsmax, setupsmax, solsbysetupsmax int

//line enigmatic-puzzle/enigmatic-puzzle.gw:1710
)

//line enigmatic-puzzle/enigmatic-puzzle.gw:614
func loc(i, j int) int { return locTab[i][j] }

//line enigmatic-puzzle/enigmatic-puzzle.gw:638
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

//line enigmatic-puzzle/enigmatic-puzzle.gw:741
func (w *worker) scan(un *unit) {
	perm, iperm, pos, off, enc := &w.perm, &w.iperm, &w.pos, &w.off, &w.enc
	var k, jj, kk, p1, p2, pp int
	r0, r1, r2, p0 := un.r0, un.r1, un.r2, un.p0
	w.bestscore = 0 // counted afresh for each unit, so that unraveling misses nothing

//line enigmatic-puzzle/enigmatic-puzzle.gw:766
	k, jj = 0, r0

//line enigmatic-puzzle/enigmatic-puzzle.gw:758
	for i := 0; i < 26; i++ {
		perm[k][i] = int(rotorPerm[jj][i] - 'A')
	}
	for i := 0; i < 26; i++ {
		iperm[k][perm[k][i]] = i
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:747

//line enigmatic-puzzle/enigmatic-puzzle.gw:770
	k, jj = 1, r1

//line enigmatic-puzzle/enigmatic-puzzle.gw:758
	for i := 0; i < 26; i++ {
		perm[k][i] = int(rotorPerm[jj][i] - 'A')
	}
	for i := 0; i < 26; i++ {
		iperm[k][perm[k][i]] = i
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:748

//line enigmatic-puzzle/enigmatic-puzzle.gw:774
	k, jj = 2, r2

//line enigmatic-puzzle/enigmatic-puzzle.gw:758
	for i := 0; i < 26; i++ {
		perm[k][i] = int(rotorPerm[jj][i] - 'A')
	}
	for i := 0; i < 26; i++ {
		iperm[k][perm[k][i]] = i
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:749

//line enigmatic-puzzle/enigmatic-puzzle.gw:505
	for off[0] = 0; off[0] < 26; off[0]++ {
		for off[1] = 0; off[1] < 26; off[1]++ {
			for off[2] = 0; off[2] < 26; off[2]++ {
				for j := 0; j < 26; j++ {
					c := j

//line enigmatic-puzzle/enigmatic-puzzle.gw:327
					c = mod26[perm[2][mod26[c+off[2]]]+26-off[2]]
					c = mod26[perm[1][mod26[c+off[1]]]+26-off[1]]
					c = mod26[perm[0][mod26[c+off[0]]]+26-off[0]]
					c = refl[c]
					c = mod26[iperm[0][mod26[c+off[0]]]+26-off[0]]
					c = mod26[iperm[1][mod26[c+off[1]]]+26-off[1]]
					c = mod26[iperm[2][mod26[c+off[2]]]+26-off[2]]

//line enigmatic-puzzle/enigmatic-puzzle.gw:511
					enc[off[0]][off[1]][off[2]][j] = uint8(c)
				}
			}
		}
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:750

//line enigmatic-puzzle/enigmatic-puzzle.gw:781
	for p1 = 0; p1 < 26; p1++ {
		for p2 = 0; p2 < 26; p2++ {

//line enigmatic-puzzle/enigmatic-puzzle.gw:793
			for pp = level[plainsize-1]; pp >= 0; pp = delta[pp].sibling {

//line enigmatic-puzzle/enigmatic-puzzle.gw:809
				for k, q := plainsize-1, pp; k >= 0; k, q = k-1, delta[q].parent {
					d := delta[q].del
					e := &enc[mod26[p0+d[0]]][mod26[p1+d[1]]][mod26[p2+d[2]]]
					for j := 0; j < 26; j++ {
						w.fullswap[k][j] = int(e[j])
					}
				}

//line enigmatic-puzzle/enigmatic-puzzle.gw:795
			nextkk:
				for kk = 0; kk+plainsize <= ciphersize; kk++ {

//line enigmatic-puzzle/enigmatic-puzzle.gw:822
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

//line enigmatic-puzzle/enigmatic-puzzle.gw:798

//line enigmatic-puzzle/enigmatic-puzzle.gw:834
					w.used = pused
					for i := 0; i < plainsize; i++ {
						w.used[ciphertext[kk+i]]++
					}

//line enigmatic-puzzle/enigmatic-puzzle.gw:799

//line enigmatic-puzzle/enigmatic-puzzle.gw:849
					copy(w.rep[:], self[:])
					copy(w.link[:], self[:])
					copy(w.size[:], ones[:])
					copy(w.bits[:], bits0[:])
					for k := 0; k < plainsize; k++ {
						for i := 0; i < 26; i++ {
							w.yewnion(loc(plaintext[k], i), loc(ciphertext[kk+k], w.fullswap[k][i]))
						}
					}

//line enigmatic-puzzle/enigmatic-puzzle.gw:800

//line enigmatic-puzzle/enigmatic-puzzle.gw:881
					giant, hit := -1, 0
					for i := 0; i < 26; i++ {
						if w.used[i] == 0 {
							continue
						}

//line enigmatic-puzzle/enigmatic-puzzle.gw:907
						c := 0
						for j := 0; j < 26; j++ {
							if s := w.rep[loc(i, j)]; w.bits[s] >= 0 {
								c, hit = c+1, s
							}
						}

//line enigmatic-puzzle/enigmatic-puzzle.gw:887
						if c == 0 {
							continue nextkk // letter |i| was wiped out, so it's not a solution
						}
						if c == 1 { // |hit| is a forced class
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

//line enigmatic-puzzle/enigmatic-puzzle.gw:924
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

//line enigmatic-puzzle/enigmatic-puzzle.gw:938
							for i := 0; i < 26; i++ {
								if w.used[i] == 0 || (1<<i)&w.bits[giant] != 0 {
									continue
								}

//line enigmatic-puzzle/enigmatic-puzzle.gw:907
								c := 0
								for j := 0; j < 26; j++ {
									if s := w.rep[loc(i, j)]; w.bits[s] >= 0 {
										c, hit = c+1, s
									}
								}

//line enigmatic-puzzle/enigmatic-puzzle.gw:943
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

//line enigmatic-puzzle/enigmatic-puzzle.gw:935
						}

//line enigmatic-puzzle/enigmatic-puzzle.gw:903
					}

//line enigmatic-puzzle/enigmatic-puzzle.gw:974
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

//line enigmatic-puzzle/enigmatic-puzzle.gw:1329
						w.setups, w.prefix = 0, kk
						w.root[0], w.root[1], w.root[2] = p0, p1, p2
						d := delta[pp].del
						switch {
						case d[0] != 0:

//line enigmatic-puzzle/enigmatic-puzzle.gw:1345
							if d[1] == 1 {
								w.outbig(w.prefix + 1)
							} else {
								q := delta[pp].parent
								for delta[q].del[0] != 0 {
									q = delta[q].parent
								}
								w.outbig(w.prefix + 1 + delta[q].del[2])
							}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1335
						case d[1] != 0:

//line enigmatic-puzzle/enigmatic-puzzle.gw:1356
							q := delta[pp].parent
							for delta[q].del[1] != 0 {
								q = delta[q].parent
							}
							w.outmedium((w.prefix + 1 + delta[q].del[2]) % 26)

//line enigmatic-puzzle/enigmatic-puzzle.gw:1337
						default:

//line enigmatic-puzzle/enigmatic-puzzle.gw:1366
							for k := (w.prefix + plainsize) % 26; k != (w.prefix+1)%26; k = (k + 1) % 26 {
								w.outmedium(k)
							}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1339
						}
						if w.sols*w.setups > w.solsbysetupsmax {
							w.solsbysetupsmax = w.sols * w.setups
						}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1532
						for i := 0; i < w.setups; i++ {
							for j := 0; j < w.sols; j++ {

//line enigmatic-puzzle/enigmatic-puzzle.gw:1539
								un.nplain++
								un.pcode = append(un.pcode, uint16((p0*26+p1)*26+p2))
								for k := 0; k < 3; k++ {
									pos[k] = w.startpos[i][k]
									off[k] = mod26[pos[k]+26-w.rings[i][k]]
								}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1560
								for k := 0; w.plugs[j][k] >= 0; k++ {
									nm := name[w.plugs[j][k]]
									u, v := int(nm[0]-'A'), int(nm[1]-'A')
									w.plugboard[u], w.plugboard[v] = v, u
								}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1546
								for k := 0; k < ciphersize; k++ {
									c := ciphertext[k]

//line enigmatic-puzzle/enigmatic-puzzle.gw:345
									switch {
									case pos[1] == 25: // big carry: all three move
										pos[0], off[0] = mod26[pos[0]+1], mod26[off[0]+1]
										fallthrough
									case pos[2] == 25: // the middle and fast ones move
										pos[1], off[1] = mod26[pos[1]+1], mod26[off[1]+1]
										fallthrough
									default: // only the fast one moves
										pos[2], off[2] = mod26[pos[2]+1], mod26[off[2]+1]
									}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1549
									c = w.plugboard[c]

//line enigmatic-puzzle/enigmatic-puzzle.gw:327
									c = mod26[perm[2][mod26[c+off[2]]]+26-off[2]]
									c = mod26[perm[1][mod26[c+off[1]]]+26-off[1]]
									c = mod26[perm[0][mod26[c+off[0]]]+26-off[0]]
									c = refl[c]
									c = mod26[iperm[0][mod26[c+off[0]]]+26-off[0]]
									c = mod26[iperm[1][mod26[c+off[1]]]+26-off[1]]
									c = mod26[iperm[2][mod26[c+off[2]]]+26-off[2]]

//line enigmatic-puzzle/enigmatic-puzzle.gw:1551
									w.plntxt[k] = w.plugboard[c]
								}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1570
								for k := 0; k < plainsize; k++ {
									if w.plntxt[k+w.prefix] != plaintext[k] {
										fmt.Fprintln(os.Stderr, "Ouch, I blew it.")
									}
								}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1587
								s := 0
								for k := 4; k < ciphersize; k++ {
									s += int(score[w.plntxt[k-4]][w.plntxt[k-3]][w.plntxt[k-2]][w.plntxt[k-1]][w.plntxt[k]])
								}
								if s < maxscore {
									w.tally[s]++
								}
								if s >= w.bestscore || s >= 6000 {

//line enigmatic-puzzle/enigmatic-puzzle.gw:1600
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

//line enigmatic-puzzle/enigmatic-puzzle.gw:1596
									w.bestscore = s
								}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1535
							}
						}

//line enigmatic-puzzle/enigmatic-puzzle.gw:993
					}

//line enigmatic-puzzle/enigmatic-puzzle.gw:801
				}
			}

//line enigmatic-puzzle/enigmatic-puzzle.gw:784
		}
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:751
}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1013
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

//line enigmatic-puzzle/enigmatic-puzzle.gw:1294
		for c := 0; c <= clauses; c++ {
			cmem[c] = clauseRec{}
		}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1024
	}()

//line enigmatic-puzzle/enigmatic-puzzle.gw:1076
	for j := 0; j < nvars; j++ {
		for k := j + 1; k < nvars; k++ {
			if kbits[j]&kbits[k] != 0 {

//line enigmatic-puzzle/enigmatic-puzzle.gw:1107
				st := cells
				mem[cells] = uint32(j + j + 3)   // $\bar x_j$
				mem[cells+1] = uint32(k + k + 3) // $\bar x_k$
				cells += 2

//line enigmatic-puzzle/enigmatic-puzzle.gw:1097
				if cells == st {
					return // an empty clause---unsolvable
				}
				w := int(mem[st])
				cmem[clauses].wlink = cmem[w].wlink
				cmem[w].wlink = uint32(clauses)
				clauses++
				cmem[clauses].start = uint32(cells)

//line enigmatic-puzzle/enigmatic-puzzle.gw:1080
			}
		}
	}
	if nvars > 64 {

//line enigmatic-puzzle/enigmatic-puzzle.gw:1165
		wk.hardcases++
		for i := 0; i < 26; i++ {
			st := cells
			for k := 0; k < nvars; k++ {
				if (1<<i)&kbits[k] != 0 {
					mem[cells] = uint32(k + k + 2) // $x_k$
					cells++
				}
			}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1097
			if cells == st {
				return // an empty clause---unsolvable
			}
			w := int(mem[st])
			cmem[clauses].wlink = cmem[w].wlink
			cmem[w].wlink = uint32(clauses)
			clauses++
			cmem[clauses].start = uint32(cells)

//line enigmatic-puzzle/enigmatic-puzzle.gw:1175
		}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1085
	} else {

//line enigmatic-puzzle/enigmatic-puzzle.gw:1114
		mk := 0
		for i := 0; i < 26; i++ {
			var bb uint64
			for k := 0; k < nvars; k++ {
				if (1<<i)&kbits[k] != 0 {
					bb += 1 << k
				}
			}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1133
			k := 0
			for k < mk {
				if konstraint[k]&bb == konstraint[k] {
					break // |bb| is subsumed
				}
				if konstraint[k]&bb == bb { // |bb| subsumes an earlier one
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

//line enigmatic-puzzle/enigmatic-puzzle.gw:1123
		}
		for j := 0; j < mk; j++ {

//line enigmatic-puzzle/enigmatic-puzzle.gw:1151
			st := cells
			for k, bb := 0, uint64(1); bb != 0 && bb <= konstraint[j]; k, bb = k+1, bb<<1 {
				if bb&konstraint[j] != 0 {
					mem[cells] = uint32(k + k + 2) // $x_k$
					cells++
				}
			}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1097
			if cells == st {
				return // an empty clause---unsolvable
			}
			w := int(mem[st])
			cmem[clauses].wlink = cmem[w].wlink
			cmem[w].wlink = uint32(clauses)
			clauses++
			cmem[clauses].start = uint32(cells)

//line enigmatic-puzzle/enigmatic-puzzle.gw:1126
		}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1087
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1026

//line enigmatic-puzzle/enigmatic-puzzle.gw:1189
	var c, i, j, k, p, q, w uint32
	var level, parity int
	level = 1
newlevel:
	if level > vars {

//line enigmatic-puzzle/enigmatic-puzzle.gw:1258
		jj := 0
		for k := 1; k < level; k++ {
			if move[k]&1 != 0 {
				continue // $x_{k-1}$ is false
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
				fmt.Fprintln(os.Stderr, "Overflow: too many SAT solutions!")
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

//line enigmatic-puzzle/enigmatic-puzzle.gw:1195
		goto backtrack
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1219
	if cmem[level+level+1].wlink != 0 || cmem[level+level].wlink == 0 {
		move[level] = 1
	} else {
		move[level] = 0
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1198
tryit:
	parity = move[level] & 1
	w = uint32(level + level + 1 - parity)

//line enigmatic-puzzle/enigmatic-puzzle.gw:1230
	for c = cmem[w].wlink; c != 0; c = q {
		i, q, j = cmem[c].start, cmem[c].wlink, cmem[c+1].start
		for p = i + 1; p < j; p++ {
			k = mem[p]
			if k >= uint32(level+level) || (int(k)^move[k>>1])&1 == 0 {
				break
			}
		}
		if p == j { // clause |c| has become empty
			cmem[w].wlink = c
			goto tryagain
		}
		mem[i], mem[p] = k, w
		cmem[c].wlink, cmem[k].wlink = cmem[k].wlink, c
	}
	cmem[w].wlink = 0

//line enigmatic-puzzle/enigmatic-puzzle.gw:1202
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

//line enigmatic-puzzle/enigmatic-puzzle.gw:1027
}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1375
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

//line enigmatic-puzzle/enigmatic-puzzle.gw:1392
	for i := 0; i < 3; i++ {
		startpos[w.setups][i] = start[i]
		rings[w.setups][i] = (now[i] + 26 - root[i]) % 26
	}
	w.setups++
	if w.setups > w.setupsmax {
		if w.setups >= maxsetups {
			fmt.Fprintln(os.Stderr, "Overflow: Too many setups per configuration!")
			os.Exit(1)
		}
		w.setupsmax = w.setups
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1389
}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1423
func (w *worker) outmedium(carry int) {
	start, now, root := &w.start, &w.now, &w.root
	startpos, rings, prefix := &w.startpos, &w.rings, w.prefix

//line enigmatic-puzzle/enigmatic-puzzle.gw:1435
	start[2] = 25 - carry
	start[1] = 0
	now[2] = (start[2] + prefix + 1) % 26
	now[1] = (start[2] + prefix + 1) / 26
	now[0] = 0

//line enigmatic-puzzle/enigmatic-puzzle.gw:1392
	for i := 0; i < 3; i++ {
		startpos[w.setups][i] = start[i]
		rings[w.setups][i] = (now[i] + 26 - root[i]) % 26
	}
	w.setups++
	if w.setups > w.setupsmax {
		if w.setups >= maxsetups {
			fmt.Fprintln(os.Stderr, "Overflow: Too many setups per configuration!")
			os.Exit(1)
		}
		w.setupsmax = w.setups
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1427
	for bigcarry := carry + 1; bigcarry < ciphersize; bigcarry += 26 {
		if bigcarry <= prefix || bigcarry >= prefix+plainsize {
			w.outbig(bigcarry)
		}
	}
}

//line enigmatic-puzzle/enigmatic-puzzle.gw:82
func main() {

//line enigmatic-puzzle/enigmatic-puzzle.gw:1738
	var k int

//line enigmatic-puzzle/enigmatic-puzzle.gw:84

//line enigmatic-puzzle/enigmatic-puzzle.gw:681
	args := os.Args[1:]
	if len(args) >= 3 {
		corpusFile, args = args[2], args[:2]
	}
	if len(args) != 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s plaintext ciphertext [corpusfile]\n", os.Args[0])
		os.Exit(1)
	}
	crib, cipher := args[0], args[1]

//line enigmatic-puzzle/enigmatic-puzzle.gw:696
	plainsize, ciphersize = len(crib), len(cipher)
	if plainsize > maxm || ciphersize > maxmc || plainsize > ciphersize {
		fmt.Fprintf(os.Stderr, "Sorry: I require |plaintext|<=%d, |plaintext|<=|ciphertext|<=%d!\n",
			maxm, maxmc)
		os.Exit(1)
	}
	for i, ch := range []byte(crib + cipher) {
		if ch < 'A' || ch > 'Z' {
			fmt.Fprintln(os.Stderr, "Letters of the plaintext and ciphertext must all be uppercase!")
			os.Exit(1)
		}
		if i < plainsize {
			plaintext[i] = int(ch - 'A')
			pused[plaintext[i]]++
		} else {
			ciphertext[i-plainsize] = int(ch - 'A')
		}
	}
	fmt.Fprintf(os.Stderr, "OK, I'm working on plaintext of length %d and ciphertext of length %d.\n", plainsize, ciphersize)

//line enigmatic-puzzle/enigmatic-puzzle.gw:85

//line enigmatic-puzzle/enigmatic-puzzle.gw:717
	for i := 0; i < 26; i++ {
		mod26[i], mod26[i+26] = i, i
		refl[i] = int(reflector[i] - 'A')
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:587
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

//line enigmatic-puzzle/enigmatic-puzzle.gw:452
	for k := range level {
		level[k] = -1
	}
	delta[0].parent, delta[0].sibling = -1, -1
	j, p := 1, 0

//line enigmatic-puzzle/enigmatic-puzzle.gw:467
	k = 1
	newnode := func(a, b, c int) {
		delta[j].parent, delta[j].sibling = p, level[k]
		delta[j].del = [3]int{a, b, c}
		level[k] = j
		j++
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:458
	newnode(0, 0, 1)
	newnode(0, 1, 1)
	newnode(1, 1, 1)

//line enigmatic-puzzle/enigmatic-puzzle.gw:476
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

//line enigmatic-puzzle/enigmatic-puzzle.gw:723
	for i := 0; i < 26; i++ {
		for j := i; j < 26; j++ {
			name[loc(i, j)] = string([]byte{byte('A' + i), byte('A' + j)})
		}
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1493
	text, err := os.ReadFile(corpusFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "I can't read the corpus file: %v\n", err)
		os.Exit(1)
	}
	text = []byte(strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r
		}
		return -1
	}, string(text)))
	if len(text) < 5 {
		fmt.Fprintf(os.Stderr, "Too few uppercase letters in the corpus %s!\n", corpusFile)
		os.Exit(1)
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1516
	var w [5]int
	for i := 0; i < 4; i++ {
		w[i+1] = int(text[i] - 'A')
	}
	for i := 4; i < len(text); i++ {
		w[0], w[1], w[2], w[3], w[4] = w[1], w[2], w[3], w[4], int(text[i]-'A')
		score[w[0]][w[1]][w[2]][w[3]][w[4]]++
	}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1509
	fmt.Fprintf(os.Stderr, "Corpus %s: %d uppercase letters read.\n", corpusFile, len(text))

//line enigmatic-puzzle/enigmatic-puzzle.gw:86

//line enigmatic-puzzle/enigmatic-puzzle.gw:166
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

//line enigmatic-puzzle/enigmatic-puzzle.gw:196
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

//line enigmatic-puzzle/enigmatic-puzzle.gw:1640
				emit.Lock()
				units[n].done = true
				for ndone < len(units) && units[ndone].done {

//line enigmatic-puzzle/enigmatic-puzzle.gw:1657
					u := &units[ndone]
					for _, h := range u.hits {
						if h.score >= best || h.score >= 6000 {
							fmt.Printf("%s %d\n", h.line, base+h.idx)
							best = h.score
						}
					}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1675
					for m := (base/250000 + 1) * 250000; m <= base+u.nplain; m += 250000 {
						pc := int(u.pcode[m-base-1])
						fmt.Fprintf(os.Stderr, "... %d plaintexts tried so far; %s %s %s %c%c%c\n", m,
							rotorName[u.r0], rotorName[u.r1], rotorName[u.r2],
							pc/676+'A', pc/26%26+'A', pc%26+'A')
					}

//line enigmatic-puzzle/enigmatic-puzzle.gw:1665
					base += u.nplain
					u.hits, u.pcode = nil, nil

//line enigmatic-puzzle/enigmatic-puzzle.gw:1644
					ndone++
				}
				emit.Unlock()

//line enigmatic-puzzle/enigmatic-puzzle.gw:217
			}
		}(workers[t])
	}
	wg.Wait()
	count = base

//line enigmatic-puzzle/enigmatic-puzzle.gw:87

//line enigmatic-puzzle/enigmatic-puzzle.gw:1688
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

//line enigmatic-puzzle/enigmatic-puzzle.gw:88

//line enigmatic-puzzle/enigmatic-puzzle.gw:1721
	for s := 0; s < maxscore; s++ {
		if tally[s] != 0 {
			fmt.Printf("%10d:%10d\n", s, tally[s])
		}
	}
	fmt.Fprintf(os.Stderr, "Altogether %d plaintexts examined;\n", count)
	fmt.Fprintf(os.Stderr, " %d of %d cases had no solutions, including %d of %d hard;\n",
		fails, cases, hardfails, hardcases)
	fmt.Fprintf(os.Stderr, "max vars %d, max clauses %d, max cells %d,\n", varsmax, clausesmax, cellsmax)
	fmt.Fprintf(os.Stderr, " max sols %d, max setups %d, max sols*setups %d.\n",
		solsmax, setupsmax, solsbysetupsmax)

//line enigmatic-puzzle/enigmatic-puzzle.gw:89
}
