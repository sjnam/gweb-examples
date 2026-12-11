//line dragon-calc/dragon-calc.gw:167
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
)

//line dragon-calc/dragon-calc.gw:361
const (
	echoIncl  = 1 << 0 // echo the commands of an included file?
	tellFolds = 1 << 1 // show the folding sequence when given directions?
	tellDirs  = 1 << 2 // show the directions when given a folding sequence?
)

//line dragon-calc/dragon-calc.gw:426
const maxm = 1 << 15 // the longest path we can handle

//line dragon-calc/dragon-calc.gw:1110
const mpFile = "/tmp/dragon-calc.mp" // where to write the pictures

//line dragon-calc/dragon-calc.gw:1136
const preamble = `% Output from DRAGON-CALC
numeric dd; pair rr,ww,zz; rr=(10bp,0); % adjust rr if desired!
def D = dd:=dd+90; ww:=zz; zz:=ww+rr rotated dd; draw ww--zz; enddef;
def U = dd:=dd-90; ww:=zz; zz:=ww+rr rotated dd; draw ww--zz; enddef;
def O = zz:=origin; dd:=-90; D; enddef;
`

//line dragon-calc/dragon-calc.gw:241
type scanner struct {
	buf string // one command line
	p   int    // the position to read next
}

//line dragon-calc/dragon-calc.gw:730
type pair struct{ x, y int64 }

//line dragon-calc/dragon-calc.gw:368
var vbose int // level of verbosity

//line dragon-calc/dragon-calc.gw:413
var (
	dir  []byte // the directions of the current path (0..3)
	fold []byte // the folding sequence of the current path (D/U), of length s-1
	s    int    // length of the current path
	z    pair   // endpoint of the path
)

//line dragon-calc/dragon-calc.gw:736
var ipower = [4]pair{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}

//line dragon-calc/dragon-calc.gw:824
var poly []pair // the polyomino of the current path

//line dragon-calc/dragon-calc.gw:899
var (
	cclass [][]int // the table of congruence classes
	uu, vv pair    // the lattice basis: |uu| on the real axis, |vv| with imaginary part $D$
)

//line dragon-calc/dragon-calc.gw:1020
var fill []int // for each congruence class, the number of its polyomino tile

//line dragon-calc/dragon-calc.gw:1113
var (
	out   *os.File // {\logo METAPOST} output
	count int      // number of pictures output so far
)

//line dragon-calc/dragon-calc.gw:251
func (sc *scanner) eof() bool { return sc.p >= len(sc.buf) }

func (sc *scanner) peek() byte {
	if sc.eof() {
		return 0
	}
	return sc.buf[sc.p]
}

func (sc *scanner) get() byte {
	c := sc.peek()
	if c != 0 {
		sc.p++
	}
	return c
}

func (sc *scanner) skip() {
	for sc.peek() == ' ' {
		sc.p++
	}
}

func (sc *scanner) rest() string { return sc.buf[sc.p:] }

//line dragon-calc/dragon-calc.gw:279
func (sc *scanner) num() int64 {
	sc.skip()
	neg := sc.peek() == '-'
	if neg {
		sc.p++
	}
	var k int64
	for c := sc.peek(); c >= '0' && c <= '9'; c = sc.peek() {
		k = 10*k + int64(c-'0')
		sc.p++
	}
	if neg {
		return -k
	}
	return k
}

//line dragon-calc/dragon-calc.gw:301
func (sc *scanner) must(c byte) bool {
	sc.skip()
	if sc.peek() != c {
		fmt.Println("Sorry, I don't understand that command!")
		return false
	}
	sc.p++
	return true
}

//line dragon-calc/dragon-calc.gw:316
func (sc *scanner) tile() (pair, bool) {
	var v pair
	v.x = sc.num()
	if !sc.must(',') {
		return v, false
	}
	v.y = sc.num()
	if (v.x+v.y)&1 == 0 {
		fmt.Printf("Bad tile (%d,%d)!\n", v.x, v.y)
		return v, false
	}
	return v, true
}

//line dragon-calc/dragon-calc.gw:432
func reset() {
	s, dir, fold, z = 1, []byte{0}, nil, pair{1, 0}

//line dragon-calc/dragon-calc.gw:827
	poly, cclass, fill = nil, nil, nil

//line dragon-calc/dragon-calc.gw:435
}

//line dragon-calc/dragon-calc.gw:743
func (a pair) add(b pair) pair { return pair{a.x + b.x, a.y + b.y} }

func (a pair) sub(b pair) pair { return pair{a.x - b.x, a.y - b.y} }

func (a pair) mul(b pair) pair {
	return pair{a.x*b.x - a.y*b.y, a.x*b.y + a.y*b.x}
}

func (a pair) div(b pair) pair {
	n := b.norm()
	return pair{(a.x*b.x + a.y*b.y) / n, (a.y*b.x - a.x*b.y) / n}
}

func (a pair) norm() int64 { return a.x*a.x + a.y*a.y }

//line dragon-calc/dragon-calc.gw:765
func (w pair) typ() int { return int((w.x&1 + (w.x+w.y)&2 + 3) & 3) }

//line dragon-calc/dragon-calc.gw:775
func fprod(v, w pair) pair {
	d := w.typ()
	e := w.add(ipower[(2-d)&3])
	return ipower[(-d)&3].mul(v).add(z.mul(e))
}

//line dragon-calc/dragon-calc.gw:810
func makePoly() {
	if poly != nil {
		return
	}
	poly = make([]pair, s)
	var u pair
	for k := 0; k < s; k++ {
		v := u
		u = u.add(ipower[dir[k]])
		poly[k] = u.add(v)
	}
}

//line dragon-calc/dragon-calc.gw:871
func makeClasses() {
	if cclass != nil {
		return
	}

//line dragon-calc/dragon-calc.gw:880
	uu = z.mul(pair{2, 2})
	vv = pair{-uu.y, uu.x}
	if uu.y < 0 {
		uu = pair{-uu.x, -uu.y}
	}
	if vv.y < 0 {
		vv = pair{-vv.x, -vv.y}
	}
	for uu.y != 0 {
		for vv.y >= uu.y {
			vv = vv.sub(uu)
		}
		uu, vv = vv, uu
	}
	if uu.x < 0 {
		uu.x = -uu.x
	}

//line dragon-calc/dragon-calc.gw:876

//line dragon-calc/dragon-calc.gw:914
	rows, cols := int(vv.y>>1), int(uu.x)
	cclass = make([][]int, rows)
	for j := range cclass {
		cclass[j] = make([]int, cols)
		for k := range cclass[j] {
			cclass[j][k] = -1
		}
	}

//line dragon-calc/dragon-calc.gw:930
	c := 0
	for j := 0; j < rows; j++ {
		for k := 0; k < cols; k++ {
			if cclass[j][k] >= 0 {
				continue
			}
			cclass[j][k] = c
			v := pair{int64(k), int64(2*j + 1 - (k & 1))}
			for d := 1; d < 4; d++ {
				r := reduce(v.mul(ipower[d]))
				cclass[r.y>>1][r.x] = c
			}
			c++
		}
	}

//line dragon-calc/dragon-calc.gw:877
}

//line dragon-calc/dragon-calc.gw:950
func reduce(w pair) pair {
	if w.y < 0 {
		q := (vv.y - 1 - w.y) / vv.y
		w.x, w.y = w.x+q*vv.x, w.y+q*vv.y
	} else {
		q := w.y / vv.y
		w.x, w.y = w.x-q*vv.x, w.y-q*vv.y
	}
	if w.x < 0 {
		w.x += ((uu.x - 1 - w.x) / uu.x) * uu.x
	} else {
		w.x -= (w.x / uu.x) * uu.x
	}
	return w
}

//line dragon-calc/dragon-calc.gw:967
func classOf(w pair) int { return cclass[w.y>>1][w.x] }

//line dragon-calc/dragon-calc.gw:1122
func openOut() {
	if out != nil {
		return
	}
	f, err := os.Create(mpFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Oops, I can't open %s for output! Have to quit...\n", mpFile)
		os.Exit(1)
	}
	out = f
	fmt.Fprint(out, preamble)
}

//line dragon-calc/dragon-calc.gw:181
func main() {
	reset()
	stdin := bufio.NewScanner(os.Stdin)
	var incl *bufio.Scanner
	status := 0 // exit status
commands:
	for {
		var line string

//line dragon-calc/dragon-calc.gw:213
		if incl != nil {
			if !incl.Scan() {
				if err := incl.Err(); err != nil {
					fmt.Printf("Couldn't read the file to the end: %v\n", err)
				}
				incl = nil
				continue
			}
			line = incl.Text()
			if vbose&echoIncl != 0 {
				fmt.Println(line)
			}
		} else {
			fmt.Print("> ")
			if !stdin.Scan() {
				if err := stdin.Err(); err != nil {
					fmt.Fprintf(os.Stderr, "\nError while reading commands: %v\n", err)
					status = 1
				}
				break commands
			}
			line = stdin.Text()
		}

//line dragon-calc/dragon-calc.gw:190
		sc := &scanner{buf: line}

//line dragon-calc/dragon-calc.gw:337
		sc.skip()
		if sc.eof() {
			if incl == nil {
				fmt.Println("Please type a command, or say q to quit.")
			}
			continue
		}
		switch sc.peek() {
		case 'q':
			break commands
		case '%':
			continue
		case 'i':

//line dragon-calc/dragon-calc.gw:375
			if incl != nil {
				fmt.Println("Sorry; you can't include one file in another.")
				continue
			}
			sc.get()
			sc.skip()
			name := sc.rest()
			data, err := os.ReadFile(name)
			if err != nil {
				fmt.Printf("Sorry --- I couldn't open file `%s' for reading!\n", name)
				continue
			}
			incl = bufio.NewScanner(bytes.NewReader(data))
			continue

//line dragon-calc/dragon-calc.gw:351
		case 'v':
			sc.get()
			vbose = int(sc.num())

//line dragon-calc/dragon-calc.gw:442
		case 'p':
			sc.get()
			var nd []byte
			for c := sc.peek(); c >= '0' && c <= '3'; c = sc.peek() {

//line dragon-calc/dragon-calc.gw:457
				if len(nd) == 0 && c != '0' {
					fmt.Println("A path must start in direction 0!")
					nd = []byte{0}
					break
				}
				if (int(c-'0')^len(nd))&1 != 0 {
					fmt.Printf("Direction %c in this path has bad parity!\n", c)
					nd = []byte{0}
					break
				}

//line dragon-calc/dragon-calc.gw:447
				nd = append(nd, c-'0')
				sc.get()
			}

//line dragon-calc/dragon-calc.gw:469
			if len(nd) > maxm {

//line dragon-calc/dragon-calc.gw:480
				fmt.Printf("Sorry, I can't deal with paths longer than %d!\n", maxm)

//line dragon-calc/dragon-calc.gw:471
				nd = nd[:1]
			}
			dir, s = nd, len(nd)

//line dragon-calc/dragon-calc.gw:483
			z = pair{}
			for _, d := range dir {
				z = z.add(ipower[d])
			}

//line dragon-calc/dragon-calc.gw:493
			fold = make([]byte, 0, s)
			for j := 0; j+1 < s; j++ {
				if (int(dir[j+1])-int(dir[j]))&2 != 0 {
					fold = append(fold, 'U')
				} else {
					fold = append(fold, 'D')
				}
			}

//line dragon-calc/dragon-calc.gw:547
			if vbose&tellFolds != 0 {
				fmt.Printf(" %s,", fold)
			}

//line dragon-calc/dragon-calc.gw:563
			fmt.Printf(" s=%d, z=", s)

//line dragon-calc/dragon-calc.gw:573
			if z.x != 0 {
				fmt.Print(z.x)
			} else if z.y == 0 {
				fmt.Print(0)
			}
			switch {
			case z.y == 1:
				fmt.Print("+i")
			case z.y == -1:
				fmt.Print("-i")
			case z.y > 0:
				fmt.Printf("+%di", z.y)
			case z.y < 0:
				fmt.Printf("-%di", -z.y)
			}

//line dragon-calc/dragon-calc.gw:565
			fmt.Println()

//line dragon-calc/dragon-calc.gw:827
			poly, cclass, fill = nil, nil, nil

//line dragon-calc/dragon-calc.gw:505
		case 'D', 'U':
			var nf []byte
			for c := sc.peek(); c == 'D' || c == 'U'; c = sc.peek() {
				nf = append(nf, c)
				sc.get()
			}
			if len(nf)+1 > maxm {

//line dragon-calc/dragon-calc.gw:480
				fmt.Printf("Sorry, I can't deal with paths longer than %d!\n", maxm)

//line dragon-calc/dragon-calc.gw:513
				nf = nil
			}
			fold, s = nf, len(nf)+1

//line dragon-calc/dragon-calc.gw:527
			dir = make([]byte, s)
			z = pair{}
			cur := 0
			for k := 0; k < s; k++ {
				dir[k] = byte(cur)
				z = z.add(ipower[cur])
				if k+1 < s {
					if fold[k] == 'D' {
						cur = (cur + 1) & 3
					} else {
						cur = (cur + 3) & 3
					}
				}
			}

//line dragon-calc/dragon-calc.gw:517

//line dragon-calc/dragon-calc.gw:552
			if vbose&tellDirs != 0 {
				fmt.Print(" ")
				for _, d := range dir {
					fmt.Print(d)
				}
			}

//line dragon-calc/dragon-calc.gw:518

//line dragon-calc/dragon-calc.gw:563
			fmt.Printf(" s=%d, z=", s)

//line dragon-calc/dragon-calc.gw:573
			if z.x != 0 {
				fmt.Print(z.x)
			} else if z.y == 0 {
				fmt.Print(0)
			}
			switch {
			case z.y == 1:
				fmt.Print("+i")
			case z.y == -1:
				fmt.Print("-i")
			case z.y > 0:
				fmt.Printf("+%di", z.y)
			case z.y < 0:
				fmt.Printf("-%di", -z.y)
			}

//line dragon-calc/dragon-calc.gw:565
			fmt.Println()

//line dragon-calc/dragon-calc.gw:827
			poly, cclass, fill = nil, nil, nil

//line dragon-calc/dragon-calc.gw:652
		case '*':
			sc.get()
			var nf []byte
			switch c := sc.peek(); {
			case c == 'D' || c == 'U':
				for c := sc.peek(); c == 'D' || c == 'U'; c = sc.peek() {
					nf = append(nf, c)
					sc.get()
				}
			case c == '0':

//line dragon-calc/dragon-calc.gw:674
				prev := sc.get()
				for c := sc.peek(); c >= '0' && c <= '3' && (c^prev)&1 != 0; c = sc.peek() {
					if (int(c)-int(prev))&2 != 0 {
						nf = append(nf, 'U')
					} else {
						nf = append(nf, 'D')
					}
					prev = c
					sc.get()
				}

//line dragon-calc/dragon-calc.gw:663
			default:
				fmt.Println("Improper multiplication!")
				break
			}

//line dragon-calc/dragon-calc.gw:693
			j := s - 1
			for _, c := range nf {
				if len(fold)+s >= maxm {

//line dragon-calc/dragon-calc.gw:480
					fmt.Printf("Sorry, I can't deal with paths longer than %d!\n", maxm)

//line dragon-calc/dragon-calc.gw:697
					reset()
					break
				}
				fold = append(fold, c)
				if j > 0 {
					for ; j > 0; j-- {
						fold = append(fold, 'U'+'D'-fold[j-1])
					}
				} else {
					for ; j < s-1; j++ {
						fold = append(fold, fold[j])
					}
				}
			}
			s = len(fold) + 1

//line dragon-calc/dragon-calc.gw:527
			dir = make([]byte, s)
			z = pair{}
			cur := 0
			for k := 0; k < s; k++ {
				dir[k] = byte(cur)
				z = z.add(ipower[cur])
				if k+1 < s {
					if fold[k] == 'D' {
						cur = (cur + 1) & 3
					} else {
						cur = (cur + 3) & 3
					}
				}
			}

//line dragon-calc/dragon-calc.gw:547
			if vbose&tellFolds != 0 {
				fmt.Printf(" %s,", fold)
			}

//line dragon-calc/dragon-calc.gw:552
			if vbose&tellDirs != 0 {
				fmt.Print(" ")
				for _, d := range dir {
					fmt.Print(d)
				}
			}

//line dragon-calc/dragon-calc.gw:563
			fmt.Printf(" s=%d, z=", s)

//line dragon-calc/dragon-calc.gw:573
			if z.x != 0 {
				fmt.Print(z.x)
			} else if z.y == 0 {
				fmt.Print(0)
			}
			switch {
			case z.y == 1:
				fmt.Print("+i")
			case z.y == -1:
				fmt.Print("-i")
			case z.y > 0:
				fmt.Printf("+%di", z.y)
			case z.y < 0:
				fmt.Printf("-%di", -z.y)
			}

//line dragon-calc/dragon-calc.gw:565
			fmt.Println()

//line dragon-calc/dragon-calc.gw:827
			poly, cclass, fill = nil, nil, nil

//line dragon-calc/dragon-calc.gw:785
		default:
			v, ok := sc.tile()
			if !ok {
				break
			}
			if !sc.must('*') {
				break
			}
			w, ok := sc.tile()
			if !ok {
				break
			}
			u := fprod(v, w)
			fmt.Printf(" %d,%d\n", u.x, u.y)

//line dragon-calc/dragon-calc.gw:834
		case 'a':
			sc.get()
			makePoly()
			if !sc.must('*') {
				break
			}
			w, ok := sc.tile()
			if !ok {
				break
			}
			for _, v := range poly {
				u := fprod(v, w)
				fmt.Printf(" %d,%d", u.x, u.y)
			}
			fmt.Println()

//line dragon-calc/dragon-calc.gw:979
		case 'c':
			sc.get()
			if z.norm() == 0 {
				fmt.Println("Sorry, z is 0, so there are no congruence classes!")
				break
			}
			makeClasses()
			sc.skip()
			if sc.eof() {

//line dragon-calc/dragon-calc.gw:1006
				makePoly()
				for _, w := range poly {

//line dragon-calc/dragon-calc.gw:1003
					fmt.Printf(" %d,%d is %d_%d\n", w.x, w.y, classOf(reduce(w)), w.typ())

//line dragon-calc/dragon-calc.gw:1009
				}

//line dragon-calc/dragon-calc.gw:989
				break
			}
			w, ok := sc.tile()
			if !ok {
				break
			}

//line dragon-calc/dragon-calc.gw:1003
			fmt.Printf(" %d,%d is %d_%d\n", w.x, w.y, classOf(reduce(w)), w.typ())

//line dragon-calc/dragon-calc.gw:1047
		case 'f', 'F':
			all := sc.get() == 'F'

//line dragon-calc/dragon-calc.gw:1027
			if fill == nil && z.norm() == int64(s) {
				makePoly()
				makeClasses()
				fill = make([]int, s)
				for j := range fill {
					fill[j] = -1
				}
				for k, t := range poly {
					c := classOf(reduce(t))
					if fill[c] >= 0 {
						fill = nil
						break
					}
					fill[c] = k
				}
			}

//line dragon-calc/dragon-calc.gw:1050
			if fill == nil {
				fmt.Println("Sorry, the current path isn't plane-filling!")
				break
			}
			u, ok := sc.tile()
			if !ok {
				break
			}
			cyc := []pair{u}
			for {

//line dragon-calc/dragon-calc.gw:1074
				v := poly[fill[classOf(reduce(u))]]
				k := (u.typ() - v.typ()) & 3
				e := u.sub(v.mul(ipower[(-k)&3])).div(z)
				w := e.add(ipower[(-k)&3])
				fmt.Printf(" %d,%d = %d,%d * %d,%d\n", u.x, u.y, v.x, v.y, w.x, w.y)

//line dragon-calc/dragon-calc.gw:1061
				if !all {
					break
				}

//line dragon-calc/dragon-calc.gw:1084
				if w.norm() == 1 {
					break
				}
				if w.norm() < cyc[0].norm() {
					cyc = append(cyc[:0], w)
				} else {
					seen := false
					for _, y := range cyc {
						if y == w {
							seen = true
							break
						}
					}
					if seen {
						break
					}
					cyc = append(cyc, w)
				}

//line dragon-calc/dragon-calc.gw:1065
				u = w
			}

//line dragon-calc/dragon-calc.gw:1146
		case 'm':
			sc.get()
			openOut()
			count++
			fmt.Fprintf(out, "\nbeginfig(%d)\n O", count)
			for k, c := range fold {
				if k%32 == 31 {
					fmt.Fprintln(out)
				}
				fmt.Fprintf(out, " %c", c)
			}
			fmt.Fprint(out, ";\nendfig;\n")

//line dragon-calc/dragon-calc.gw:355
		}

//line dragon-calc/dragon-calc.gw:192

//line dragon-calc/dragon-calc.gw:394
		sc.skip()
		if !sc.eof() {
			fmt.Printf("Junk at end of command has been ignored: %s\n", sc.rest())
		}

//line dragon-calc/dragon-calc.gw:193
	}

//line dragon-calc/dragon-calc.gw:1163
	if out != nil {
		fmt.Fprint(out, "\nbye.\n")
		out.Close()
		fmt.Fprintf(os.Stderr, "METAPOST output for %d paths written on %s.\n", count, mpFile)
	}

//line dragon-calc/dragon-calc.gw:195
	os.Exit(status)
}
