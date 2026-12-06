//line dragon-calc/dragon-calc.gw:148
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
)

//line dragon-calc/dragon-calc.gw:336
const (
	echoIncl  = 1 << 0 // 포함한 파일의 명령을 되울릴까?
	tellFolds = 1 << 1 // 방향을 받으면 접기열도 보일까?
	tellDirs  = 1 << 2 // 접기열을 받으면 방향도 보일까?
)

//line dragon-calc/dragon-calc.gw:398
const maxm = 1 << 15 // 다룰 수 있는 가장 긴 경로

//line dragon-calc/dragon-calc.gw:1037
const mpFile = "/tmp/dragon-calc.mp" // 그림을 적을 곳

//line dragon-calc/dragon-calc.gw:1063
const preamble = `% 용 곡선 계산기가 뱉은 그림
numeric dd; pair rr,ww,zz; rr=(10bp,0); % 원하면 rr를 고치라
def D = dd:=dd+90; ww:=zz; zz:=ww+rr rotated dd; draw ww--zz; enddef;
def U = dd:=dd-90; ww:=zz; zz:=ww+rr rotated dd; draw ww--zz; enddef;
def O = zz:=origin; dd:=-90; D; enddef;
`

//line dragon-calc/dragon-calc.gw:219
type scanner struct {
	buf string // 명령 한 줄
	p   int    // 다음에 읽을 자리
}

//line dragon-calc/dragon-calc.gw:680
type pair struct{ x, y int64 }

//line dragon-calc/dragon-calc.gw:343
var vbose int // 말수

//line dragon-calc/dragon-calc.gw:386
var (
	dir  []byte // 현재 경로의 방향들 (0..3)
	fold []byte // 현재 경로의 접기열 (D/U), 길이는 s-1
	s    int    // 현재 경로의 길이
	z    pair   // 경로의 끝점
)

//line dragon-calc/dragon-calc.gw:685
var ipower = [4]pair{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}

//line dragon-calc/dragon-calc.gw:768
var poly []pair // 현재 경로의 폴리오미노

//line dragon-calc/dragon-calc.gw:839
var (
	cclass [][]int // 합동류 표
	uu, vv pair    // 격자의 기저: |uu| 는 실수축에, |vv| 의 허수부는 $D$
)

//line dragon-calc/dragon-calc.gw:951
var fill []int // 합동류마다 폴리오미노의 타일 번호

//line dragon-calc/dragon-calc.gw:1040
var (
	out   *os.File // {\logo METAPOST} 출력
	count int      // 지금까지 뱉은 그림의 수
)

//line dragon-calc/dragon-calc.gw:229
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

//line dragon-calc/dragon-calc.gw:257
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

//line dragon-calc/dragon-calc.gw:279
func (sc *scanner) must(c byte) bool {
	sc.skip()
	if sc.peek() != c {
		fmt.Println("무슨 말씀인지 모르겠다!")
		return false
	}
	sc.p++
	return true
}

//line dragon-calc/dragon-calc.gw:293
func (sc *scanner) tile() (pair, bool) {
	var v pair
	v.x = sc.num()
	if !sc.must(',') {
		return v, false
	}
	v.y = sc.num()
	if (v.x+v.y)&1 == 0 {
		fmt.Printf("타일이 아니다: %d,%d\n", v.x, v.y)
		return v, false
	}
	return v, true
}

//line dragon-calc/dragon-calc.gw:403
func reset() {
	s, dir, fold, z = 1, []byte{0}, nil, pair{1, 0}

//line dragon-calc/dragon-calc.gw:771
	poly, cclass, fill = nil, nil, nil

//line dragon-calc/dragon-calc.gw:406
}

//line dragon-calc/dragon-calc.gw:691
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

//line dragon-calc/dragon-calc.gw:712
func (w pair) typ() int { return int((w.x&1 + (w.x+w.y)&2 + 3) & 3) }

//line dragon-calc/dragon-calc.gw:720
func fprod(v, w pair) pair {
	d := w.typ()
	e := w.add(ipower[(2-d)&3])
	return ipower[(-d)&3].mul(v).add(z.mul(e))
}

//line dragon-calc/dragon-calc.gw:754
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

//line dragon-calc/dragon-calc.gw:811
func makeClasses() {
	if cclass != nil {
		return
	}

//line dragon-calc/dragon-calc.gw:820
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

//line dragon-calc/dragon-calc.gw:816

//line dragon-calc/dragon-calc.gw:852
	rows, cols := int(vv.y>>1), int(uu.x)
	cclass = make([][]int, rows)
	for j := range cclass {
		cclass[j] = make([]int, cols)
		for k := range cclass[j] {
			cclass[j][k] = -1
		}
	}

//line dragon-calc/dragon-calc.gw:866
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

//line dragon-calc/dragon-calc.gw:817
}

//line dragon-calc/dragon-calc.gw:885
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

//line dragon-calc/dragon-calc.gw:902
func classOf(w pair) int { return cclass[w.y>>1][w.x] }

//line dragon-calc/dragon-calc.gw:1049
func openOut() {
	if out != nil {
		return
	}
	f, err := os.Create(mpFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s에 그림을 적을 수 없다!\n", mpFile)
		os.Exit(1)
	}
	out = f
	fmt.Fprint(out, preamble)
}

//line dragon-calc/dragon-calc.gw:162
func main() {
	reset()
	stdin := bufio.NewScanner(os.Stdin)
	var incl *bufio.Scanner
	status := 0 // 종료 부호
commands:
	for {
		var line string

//line dragon-calc/dragon-calc.gw:191
		if incl != nil {
			if !incl.Scan() {
				if err := incl.Err(); err != nil {
					fmt.Printf("파일을 끝까지 읽지 못했다: %v\n", err)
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
					fmt.Fprintf(os.Stderr, "\n명령을 읽다가 탈이 났다: %v\n", err)
					status = 1
				}
				break commands
			}
			line = stdin.Text()
		}

//line dragon-calc/dragon-calc.gw:171
		sc := &scanner{buf: line}

//line dragon-calc/dragon-calc.gw:312
		sc.skip()
		if sc.eof() {
			if incl == nil {
				fmt.Println("명령을 입력하시라. 그만두려면 q.")
			}
			continue
		}
		switch sc.peek() {
		case 'q':
			break commands
		case '%':
			continue
		case 'i':

//line dragon-calc/dragon-calc.gw:349
			if incl != nil {
				fmt.Println("파일 안에서 또 파일을 부를 수는 없다.")
				continue
			}
			sc.get()
			sc.skip()
			name := sc.rest()
			data, err := os.ReadFile(name)
			if err != nil {
				fmt.Printf("파일 `%s'를 읽을 수 없다!\n", name)
				continue
			}
			incl = bufio.NewScanner(bytes.NewReader(data))
			continue

//line dragon-calc/dragon-calc.gw:326
		case 'v':
			sc.get()
			vbose = int(sc.num())

//line dragon-calc/dragon-calc.gw:412
		case 'p':
			sc.get()
			var nd []byte
			for c := sc.peek(); c >= '0' && c <= '3'; c = sc.peek() {

//line dragon-calc/dragon-calc.gw:426
				if len(nd) == 0 && c != '0' {
					fmt.Println("경로는 방향 0에서 시작해야 한다!")
					nd = []byte{0}
					break
				}
				if (int(c-'0')^len(nd))&1 != 0 {
					fmt.Printf("짝홀이 어긋난 방향이다: %c\n", c)
					nd = []byte{0}
					break
				}

//line dragon-calc/dragon-calc.gw:417
				nd = append(nd, c-'0')
				sc.get()
			}

//line dragon-calc/dragon-calc.gw:438
			if len(nd) > maxm {

//line dragon-calc/dragon-calc.gw:449
				fmt.Printf("경로가 %d보다 길어지면 감당할 수 없다!\n", maxm)

//line dragon-calc/dragon-calc.gw:440
				nd = nd[:1]
			}
			dir, s = nd, len(nd)

//line dragon-calc/dragon-calc.gw:452
			z = pair{}
			for _, d := range dir {
				z = z.add(ipower[d])
			}

//line dragon-calc/dragon-calc.gw:461
			fold = make([]byte, 0, s)
			for j := 0; j+1 < s; j++ {
				if (int(dir[j+1])-int(dir[j]))&2 != 0 {
					fold = append(fold, 'U')
				} else {
					fold = append(fold, 'D')
				}
			}

//line dragon-calc/dragon-calc.gw:512
			if vbose&tellFolds != 0 {
				fmt.Printf(" %s,", fold)
			}

//line dragon-calc/dragon-calc.gw:527
			fmt.Printf(" s=%d, z=", s)

//line dragon-calc/dragon-calc.gw:536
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

//line dragon-calc/dragon-calc.gw:529
			fmt.Println()

//line dragon-calc/dragon-calc.gw:771
			poly, cclass, fill = nil, nil, nil

//line dragon-calc/dragon-calc.gw:473
		case 'D', 'U':
			var nf []byte
			for c := sc.peek(); c == 'D' || c == 'U'; c = sc.peek() {
				nf = append(nf, c)
				sc.get()
			}
			if len(nf)+1 > maxm {

//line dragon-calc/dragon-calc.gw:449
				fmt.Printf("경로가 %d보다 길어지면 감당할 수 없다!\n", maxm)

//line dragon-calc/dragon-calc.gw:481
				nf = nil
			}
			fold, s = nf, len(nf)+1

//line dragon-calc/dragon-calc.gw:493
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

//line dragon-calc/dragon-calc.gw:485

//line dragon-calc/dragon-calc.gw:517
			if vbose&tellDirs != 0 {
				fmt.Print(" ")
				for _, d := range dir {
					fmt.Print(d)
				}
			}

//line dragon-calc/dragon-calc.gw:486

//line dragon-calc/dragon-calc.gw:527
			fmt.Printf(" s=%d, z=", s)

//line dragon-calc/dragon-calc.gw:536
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

//line dragon-calc/dragon-calc.gw:529
			fmt.Println()

//line dragon-calc/dragon-calc.gw:771
			poly, cclass, fill = nil, nil, nil

//line dragon-calc/dragon-calc.gw:607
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

//line dragon-calc/dragon-calc.gw:628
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

//line dragon-calc/dragon-calc.gw:618
			default:
				fmt.Println("무엇을 곱하라는 것인지 모르겠다!")
				break
			}

//line dragon-calc/dragon-calc.gw:646
			j := s - 1
			for _, c := range nf {
				if len(fold)+s >= maxm {

//line dragon-calc/dragon-calc.gw:449
					fmt.Printf("경로가 %d보다 길어지면 감당할 수 없다!\n", maxm)

//line dragon-calc/dragon-calc.gw:650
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

//line dragon-calc/dragon-calc.gw:493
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

//line dragon-calc/dragon-calc.gw:512
			if vbose&tellFolds != 0 {
				fmt.Printf(" %s,", fold)
			}

//line dragon-calc/dragon-calc.gw:517
			if vbose&tellDirs != 0 {
				fmt.Print(" ")
				for _, d := range dir {
					fmt.Print(d)
				}
			}

//line dragon-calc/dragon-calc.gw:527
			fmt.Printf(" s=%d, z=", s)

//line dragon-calc/dragon-calc.gw:536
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

//line dragon-calc/dragon-calc.gw:529
			fmt.Println()

//line dragon-calc/dragon-calc.gw:771
			poly, cclass, fill = nil, nil, nil

//line dragon-calc/dragon-calc.gw:730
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

//line dragon-calc/dragon-calc.gw:777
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

//line dragon-calc/dragon-calc.gw:912
		case 'c':
			sc.get()
			if z.norm() == 0 {
				fmt.Println("z가 0이라 합동류를 따질 수 없다!")
				break
			}
			makeClasses()
			sc.skip()
			if sc.eof() {

//line dragon-calc/dragon-calc.gw:938
				makePoly()
				for _, w := range poly {

//line dragon-calc/dragon-calc.gw:935
					fmt.Printf(" %d,%d: %d_%d\n", w.x, w.y, classOf(reduce(w)), w.typ())

//line dragon-calc/dragon-calc.gw:941
				}

//line dragon-calc/dragon-calc.gw:922
				break
			}
			w, ok := sc.tile()
			if !ok {
				break
			}

//line dragon-calc/dragon-calc.gw:935
			fmt.Printf(" %d,%d: %d_%d\n", w.x, w.y, classOf(reduce(w)), w.typ())

//line dragon-calc/dragon-calc.gw:977
		case 'f', 'F':
			all := sc.get() == 'F'

//line dragon-calc/dragon-calc.gw:957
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

//line dragon-calc/dragon-calc.gw:980
			if fill == nil {
				fmt.Println("지금 경로는 판을 채우지 않는다!")
				break
			}
			u, ok := sc.tile()
			if !ok {
				break
			}
			cyc := []pair{u}
			for {

//line dragon-calc/dragon-calc.gw:1002
				v := poly[fill[classOf(reduce(u))]]
				k := (u.typ() - v.typ()) & 3
				e := u.sub(v.mul(ipower[(-k)&3])).div(z)
				w := e.add(ipower[(-k)&3])
				fmt.Printf(" %d,%d = %d,%d * %d,%d\n", u.x, u.y, v.x, v.y, w.x, w.y)

//line dragon-calc/dragon-calc.gw:991
				if !all {
					break
				}

//line dragon-calc/dragon-calc.gw:1012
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

//line dragon-calc/dragon-calc.gw:995
				u = w
			}

//line dragon-calc/dragon-calc.gw:1073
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

//line dragon-calc/dragon-calc.gw:330
		}

//line dragon-calc/dragon-calc.gw:173

//line dragon-calc/dragon-calc.gw:368
		sc.skip()
		if !sc.eof() {
			fmt.Printf("명령 뒤에 남은 것은 무시했다: %s\n", sc.rest())
		}

//line dragon-calc/dragon-calc.gw:174
	}

//line dragon-calc/dragon-calc.gw:1090
	if out != nil {
		fmt.Fprint(out, "\nbye.\n")
		out.Close()
		fmt.Fprintf(os.Stderr, "경로 %d개의 그림을 %s에 적었다.\n", count, mpFile)
	}

//line dragon-calc/dragon-calc.gw:176
	os.Exit(status)
}
