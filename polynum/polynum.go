//line polynum/polynum.gw:150
package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"os"
)

//line polynum/polynum.gw:202
const (
	wmax = 23 // 사오 진법과 팔진법으로 네 바이트 둘에 묶기 위해
	nmax = wmax + wmax + 126

//line polynum/polynum.gw:205
)

//line polynum/polynum.gw:273
const (
	filelengthThreshold = 1 << 30 // 파일 크기의 최댓값(바이트)
	bufSize             = 1 << 16 // 버퍼 크기, |filelengthThreshold|의 약수여야 한다
)

//line polynum/polynum.gw:372
const targBit = 0x40000000 // 네 바이트 명령어에서 |t|를 가리킨다

const (
	opSync = iota
	opClear
	opCopy
	opAdd
	opIncSrc
	opDecSrc
	opIncTrg
	opDecTrg

//line polynum/polynum.gw:383
)

//line polynum/polynum.gw:639
const (
	zero = iota // \.0
	one         // \.1
	rt          // \.)
	mid         // \.-
	lft         // \.(
	eol         // 짜임 문자열의 가장자리 구분자
)

//line polynum/polynum.gw:665
const (
	unity   = 1 << 8
	epsilon = 1
	uunity  = unity + epsilon

//line polynum/polynum.gw:669
)

//line polynum/polynum.gw:687
const (
	ytyp = iota
	xtyp
	otyp

//line polynum/polynum.gw:691
)

//line polynum/polynum.gw:1248
const (
	active = iota
	raw
	deleted

//line polynum/polynum.gw:1252
)

//line polynum/polynum.gw:1307
const (
	hashWidth = 20 // 해시 표 크기의 이진 로그
	hashMask  = 1<<hashWidth - 1

//line polynum/polynum.gw:1310
)

//line polynum/polynum.gw:2251
const gigThreshold = 5 // 디스크를 대략 이것의 두 배 기가바이트보다 많이 채우지 않으려 한다

//line polynum/polynum.gw:2323
const histSize = 100

//line polynum/polynum.gw:676
type cost = uint16 // $a+b\epsilon$을 |(a<<8)+b|로 나타낸다

type costMatrix struct {
	c [2][2]cost
}

//line polynum/polynum.gw:740
type stackEntry struct {
	gap        cost       // 앞 틈에서 덮을 \.0들
	gapTyp     int        // 앞 틈의 종류(|xtyp|나 |ytyp|나 |otyp|)
	closedCost costMatrix // 틈 없는 비용 행렬
	openCost   costMatrix // 틈 하나를 떼어 둘 수 있는 비용 행렬
}

//line polynum/polynum.gw:1159
type cstring struct {
	h, l uint32 // 위쪽 절반과 아래쪽 절반
}

//line polynum/polynum.gw:1268
type config struct {
	s     cstring // 짜임의 이름
	addr  uint32  // 슬레이브가 생성 함수를 두는 곳
	link  int32   // 해시 사슬이나 구멍 목록의 다음 항목
	lo    uint8   // 지금 생성 함수에서 $z$의 가장 작은 지수
	hi    uint8   // 지금 생성 함수에서 $z$의 가장 큰 지수
	lim   uint8   // 대상이라면, 살 수 있는 $z$의 가장 큰 지수
	state uint8   // |active|, |raw|, |deleted|
}

//line polynum/polynum.gw:186
var out = bufio.NewWriter(os.Stdout) // 표준 출력의 버퍼

//line polynum/polynum.gw:254
var (
	n         int32 // 칸이 $n$개 이하인 다항체를 센다
	w         int32 // 다만 너비 $w$, 높이 $w$ 이상인 직사각형에 걸치는 것만
	confSize  int32 // 메모리에 둘 짜임 구조의 수
	slaveSize int32 // 슬레이브 프로그램 메모리의 카운터 자리 수
)

//line polynum/polynum.gw:279
var (
	outFile       *os.File
	outBuf        [bufSize + 4]byte // 이진 출력을 담을 곳
	bufPtr        int               // 버퍼 안의 지금 자리
	bytesOut      int               // 지금 출력 파일에 쓴 바이트 수
	checksum      uint32            // 잘못된 입출력을 가려내는 데 쓰는 값
	ckFile        *os.File          // 검사합 파일
	fileExtension int               // 내놓은 큰 기가바이트의 수
	baseName      string
	filename      string

//line polynum/polynum.gw:289
)

//line polynum/polynum.gw:491
var (
	sym            = [4]string{"sync", "clear", "copy", "add"}
	curSrc, curTrg int // 슬레이브의 지금 원천 주소와 대상 주소
	verbose        = 0 // 디버깅할 때 $0$이 아니게 둔다
)

//line polynum/polynum.gw:656
var (
	decode  = [5]byte{'0', '1', ')', '-', '('}
	reflect = [5]int{zero, one, lft, mid, rt}

//line polynum/polynum.gw:659
)

//line polynum/polynum.gw:751
var (
	c   [64]int        // 지금 짜임 문자열의 부호들
	stk [64]stackEntry // 부분적으로 계산한 비용들
)

//line polynum/polynum.gw:926
var (
	zeroCost  = costMatrix{}                                          // $0\,0\choose0\,0$
	baseCost0 = costMatrix{[2][2]cost{{0, unity}, {unity, unity}}}    // $0\,1\choose1\,1$
	baseCost1 = costMatrix{[2][2]cost{{0, uunity}, {uunity, uunity}}} // $\bigl({0\atop1+\epsilon}\ {1+\epsilon\atop1+\epsilon}\bigr)$
)

//line polynum/polynum.gw:1222
var sc [64]int // 지금 원천 짜임의 부호들

//line polynum/polynum.gw:1323
var (
	hashBits  [8][256]uint32 // 보편 해싱에 쓰는 무작위 비트
	hashTable []int32        // 해시 사슬의 머리
)

//line polynum/polynum.gw:1367
var (
	conf       []config // 짜임 노드 풀
	confEnd    int      // 풀의 마지막 항목 다음
	src        int      // 곧 되쓸 지금 짜임 $\alpha$
	trg        int      // 쓰지 않은 첫 짜임 칸
	ssrc, strg int      // 슬레이브 카운터의 할당 포인터
)

//line polynum/polynum.gw:1419
var (
	holes              int             // 대상 영역의 지금 구멍 수
	sholes             int             // 슬레이브 대상 영역에서 비운 카운터 수
	minSpace           = 1000000000    // |src|와 |trg|가 얼마나 가까워졌나
	minHoles           int             // 그때 구멍은 몇 개였나
	spaceRow, spaceCol int             // 그때 우리는 어디 있었나
	minSspace          = 1000000000    // |ssrc|와 |strg|가 얼마나 가까워졌나
	minSholes          int             // 그때 버린 카운터는 몇 개였나
	slaveRow, slaveCol int             // 그때 우리는 어디 있었나
	moves              int             // 구멍이 생긴 횟수
	configs            int             // 지금까지 기록한 짜임의 총수, mod $10^9$
	hconfigs           int             // 짜임의 십억 단위 수
	r                  int             // 부분적으로 채운 줄의 번호
	re                 int             // |rowEnd|의 전역 사본
	slot               [nmax + 1]int32 // 빈 칸 사슬의 머리
)

//line polynum/polynum.gw:1741
var (
	pair   int // |sc|에서 \qcaret/를 둘러싼 두 부호
	viable int // 대상 짜임이 쓸모 있는 다항체로 이어질 수 있나?
)

//line polynum/polynum.gw:2122
var (
	target cstring // 지금 대상 짜임의 묶은 이름
	hash   int     // 그 해시 주소
)

//line polynum/polynum.gw:2305
var dumpBytes int // 덤프 파일에 쓴 바이트 수

//line polynum/polynum.gw:2378
var (
	hhist [histSize]int // 해시 사슬 길이의 도수 분포
	chist [nmax + 1]int // 카운터 표 길이의 도수 분포
	jj    int           // 통계 계산의 보조 변수
)

//line polynum/polynum.gw:179
func fatal(mess string) {
	out.Flush()
	fmt.Fprintf(os.Stderr, "%s!\n", mess)
	os.Exit(-1)
}

//line polynum/polynum.gw:295
func openIt() {
	filename = fmt.Sprintf("%.90s.%d", baseName, fileExtension)
	var err error
	if outFile, err = os.Create(filename); err != nil {
		out.Flush()
		fmt.Fprintf(os.Stderr, "I can't open file %s", filename)
		fatal(" for output")
	}
	bytesOut, checksum = 0, 0
}

//line polynum/polynum.gw:309
func closeIt() {
	var b [4]byte
	binary.NativeEndian.PutUint32(b[:], checksum)
	if _, err := ckFile.Write(b[:]); err != nil {
		fatal("I couldn't write the check sum")
	}
	if outFile.Close() != nil {
		fatal("I couldn't close the output file")
	}
	fmt.Fprintf(out, "[%d bytes written on file %s, checksum %d.]\n",
		bytesOut, filename, checksum)
}

//line polynum/polynum.gw:323
func writeIt(bytes int) {
	if bytesOut >= filelengthThreshold {
		if bytesOut != filelengthThreshold {
			fatal("Improper buffer size")
		}
		closeIt()
		fileExtension++
		openIt()
	}
	if k, err := outFile.Write(outBuf[:bytes]); err != nil || k != bytes {
		fatal("Bad write")
	}
	bytesOut += bytes
	var s uint32
	for k := 0; k < bytes; k++ {
		s = s<<1 + uint32(outBuf[k])
	}
	checksum += s
}

//line polynum/polynum.gw:388
func putInst(o, p byte) {
	b := bufPtr
	if p < 16 {
		outBuf[b] = 0x80 + o<<4 + p
	} else {
		outBuf[b] = 0x80 + o<<4
	}
	b++
	if p >= 16 {
		outBuf[b] = p
		b++
	}
	if b >= bufSize {
		writeIt(bufSize)
		outBuf[0] = outBuf[bufSize]
		b -= bufSize
	}
	bufPtr = b
}

//line polynum/polynum.gw:409
func putFour(x uint32) {
	b := bufPtr
	outBuf[b] = byte(x >> 24)
	outBuf[b+1] = byte(x >> 16)
	outBuf[b+2] = byte(x >> 8)
	outBuf[b+3] = byte(x)
	b += 4
	if b >= bufSize {
		writeIt(bufSize)
		copy(outBuf[:3], outBuf[bufSize:bufSize+3])
		b -= bufSize
	}
	bufPtr = b
}

//line polynum/polynum.gw:461
func basicInst(op int, srcAddr, trgAddr int, count byte) {
	if verbose > 1 {
		if op == opClear {
			fmt.Fprintf(out, "{clear %d ->%d}\n", count, trgAddr)
		} else {
			fmt.Fprintf(out, "{%s %d %d->%d}\n", sym[op], count, srcAddr, trgAddr)
		}
	}
	del := srcAddr - curSrc
	if del > 0 && del < 256 {
		putInst(opIncSrc, byte(del))
	} else if del < 0 && del > -256 {
		putInst(opDecSrc, byte(-del))
	} else if del != 0 {
		putFour(uint32(srcAddr))
	}
	curSrc = srcAddr
	del = trgAddr - curTrg
	if del > 0 && del < 256 {
		putInst(opIncTrg, byte(del))
	} else if del < 0 && del > -256 {
		putInst(opDecTrg, byte(-del))
	} else if del != 0 {
		putFour(uint32(trgAddr + targBit))
	}
	curTrg = trgAddr
	putInst(byte(op), count)
}

//line polynum/polynum.gw:651
func midOrRt(x int) bool {
	return x&2 == 2
}

//line polynum/polynum.gw:672
func intPart(x int) int { return x >> 8 }

//line polynum/polynum.gw:673
func epsPart(x int) int { return x & 0xff }

//line polynum/polynum.gw:696
func aNB(a, b costMatrix) costMatrix { // $A N B$를 셈한다
	var c costMatrix
	c.c[0][0] = a.c[0][0] + b.c[0][0]
	c.c[0][1] = a.c[0][0] + b.c[0][1]
	c.c[1][0] = a.c[1][0] + b.c[0][0]
	c.c[1][1] = a.c[1][0] + b.c[0][1]
	return c
}

//line polynum/polynum.gw:708
func aXB(a, b costMatrix, typ int, g cost) costMatrix {
	var c costMatrix
	if typ == otyp {
		return b
	}
	c.c[0][0] = a.c[0][typ] + g + b.c[1][0]
	c.c[0][1] = a.c[0][typ] + g + b.c[1][1]
	c.c[1][0] = a.c[1][typ] + g + b.c[1][0]
	c.c[1][1] = a.c[1][typ] + g + b.c[1][1]
	return c
}

//line polynum/polynum.gw:721
func minMat(a *costMatrix, b costMatrix) { // $A=\min(A,B)$로 둔다
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			if a.c[i][j] > b.c[i][j] {
				a.c[i][j] = b.c[i][j]
			}
		}
	}
}

//line polynum/polynum.gw:783
func connectivity(rowEnd int) cost {
	var k int    // 문자열 안의 우리 자리
	var s int    // 스택에서 열린 항목의 수
	var g int    // 지금 틈의 크기
	var typ int  // 그 종류
	var open int // 앞 토큰이 \.(나 \.-였으면 $0$이 아니다
	var cm, acm costMatrix

//line polynum/polynum.gw:806
	s, open = 0, 0
	stk[0].closedCost = zeroCost
	k = 1
	if midOrRt(c[1]) {
		g, typ = 0, xtyp // 왼쪽 가장자리에서는 |xtyp|와 |ytyp|가 같다
		if rowEnd == 1 {
			goto scanTokens1
		}
		goto scanTokens0
	}

//line polynum/polynum.gw:791
scanZeros0:

//line polynum/polynum.gw:818
	if k == rowEnd {
		g, typ = 0, ytyp
		goto scanZeros1x
	}
	if c[k] != zero {
		fatal("Syntax error, 0 expected")
	}
	typ, g = xtyp, unity
	k++
	for c[k] == zero {
		if k == rowEnd {
			g += unity + uunity // 두 줄에 걸친 것을 바로잡는다
			k++
			goto scanZeros1x
		}
		g += unity
		k++
	}
	if k == rowEnd {
		g += unity
		goto scanTokens1
	}

//line polynum/polynum.gw:793
scanTokens0:

//line polynum/polynum.gw:845
	cm = baseCost0
	k++
	switch c[k-1] {
	case lft:
		if !midOrRt(c[k]) {
			goto scanOpen0
		}
		goto lft0
	case one:
		goto one0
	case mid:
		if !midOrRt(c[k]) {
			goto scanMid0
		}
		goto mid0
	case rt:
		goto rt0
	case eol:
		goto scanEol0
	default:
		fatal("Illegal code")
	}

//line polynum/polynum.gw:874
lft0:

//line polynum/polynum.gw:935
	for {
		if k == rowEnd {
			goto scanTokens1a
		}
		k++
		if c[k-1] == rt || !midOrRt(c[k]) {
			break
		}
	}
	cm.c[1][1] = unity + unity // 이제 |cm|은 $0\,1\choose1\,2$다

//line polynum/polynum.gw:876
	if c[k-1] != rt {
		goto scanOpen0
	}
one0:

//line polynum/polynum.gw:959
	if s != 0 {

//line polynum/polynum.gw:965
		acm = aNB(stk[s].closedCost, cm)
		stk[s].openCost = aXB(stk[s].openCost, cm, typ, cost(g))
		minMat(&stk[s].openCost, acm)

//line polynum/polynum.gw:961
	}
	stk[s].closedCost = aXB(stk[s].closedCost, cm, typ, cost(g))

//line polynum/polynum.gw:881
	open = 0
	goto scanZeros0
mid0:

//line polynum/polynum.gw:947
	for {
		if k == rowEnd {
			goto scanTokens1b
		}
		k++
		if c[k-1] == rt || !midOrRt(c[k]) {
			break
		}
	}
	cm.c[1][1] = unity + unity // 이제 |cm|은 $0\,1\choose1\,2$다

//line polynum/polynum.gw:885
	if c[k-1] != rt {
		goto scanMid0
	}
rt0:

//line polynum/polynum.gw:915
	if s == 0 {
		if stk[0].closedCost.c[1][1] != 0 {
			fatal("Unmatched )")
		}
		stk[0].closedCost = cm // 이미 왼쪽 가장자리에 이어져 있다
	} else {

//line polynum/polynum.gw:965
		acm = aNB(stk[s].closedCost, cm)
		stk[s].openCost = aXB(stk[s].openCost, cm, typ, cost(g))
		minMat(&stk[s].openCost, acm)

//line polynum/polynum.gw:922

//line polynum/polynum.gw:970
		s--
		if s != 0 {
			acm = aNB(stk[s].closedCost, stk[s+1].openCost)
			stk[s].openCost = aXB(stk[s].openCost, stk[s+1].openCost, stk[s+1].gapTyp, stk[s+1].gap)
			minMat(&stk[s].openCost, acm)
		}
		stk[s].closedCost = aXB(stk[s].closedCost, stk[s+1].openCost, stk[s+1].gapTyp, stk[s+1].gap)

//line polynum/polynum.gw:923
	}

//line polynum/polynum.gw:890
	open = 0
	goto scanZeros0

//line polynum/polynum.gw:896
scanOpen0:

//line polynum/polynum.gw:979
	s++
	stk[s].gapTyp = typ
	stk[s].gap = cost(g)
	stk[s].closedCost, stk[s].openCost = cm, cm

//line polynum/polynum.gw:898
	goto checkEol0
scanMid0:

//line polynum/polynum.gw:985
	if s == 0 {
		if stk[0].closedCost.c[1][1] != 0 {
			fatal("Unmatched -")
		}
		s = 1
		stk[1].gapTyp = otyp
		stk[1].closedCost, stk[1].openCost = cm, cm
	} else {

//line polynum/polynum.gw:965
		acm = aNB(stk[s].closedCost, cm)
		stk[s].openCost = aXB(stk[s].openCost, cm, typ, cost(g))
		minMat(&stk[s].openCost, acm)

//line polynum/polynum.gw:994
		stk[s].closedCost = stk[s].openCost
	}

//line polynum/polynum.gw:901
checkEol0:
	open = 1
	if c[k] != eol {
		goto scanZeros0
	}
	if k == rowEnd {
		goto scanEol1
	}
scanEol0:
	fatal("Row end missed")

//line polynum/polynum.gw:795
scanZeros1:

//line polynum/polynum.gw:998
	if c[k] != zero {
		fatal("Syntax error, 0 expected")
	}
	typ, g = xtyp, uunity
	k++
scanZeros1x:
	for c[k] == zero {
		g += uunity
		k++
	}

//line polynum/polynum.gw:797
scanTokens1:

//line polynum/polynum.gw:1012
	cm = baseCost1
	k++
	switch c[k-1] {
	case lft:
		if !midOrRt(c[k]) {
			goto scanOpen1
		}
		goto scanTokens1a
	case one:
		goto one1
	case mid:
		if !midOrRt(c[k]) {
			goto scanMid1
		}
		goto scanTokens1b
	case rt:
		goto rt1
	case eol:
		goto scanEol1
	default:
		fatal("Illegal code")
	}

//line polynum/polynum.gw:1041
scanTokens1a:

//line polynum/polynum.gw:1078
	for {
		k++
		if c[k-1] == rt || !midOrRt(c[k]) {
			break
		}
	}
	cm.c[0][1] = uunity
	cm.c[1][1] += uunity
	// 이제 |cm|은 $\bigl({0\atop1}\ {1+\epsilon\atop2+\epsilon}\bigr)$이거나
	// $\bigl({0\atop1+\epsilon}\ {1+\epsilon\atop2+2\epsilon}\bigr)$다

//line polynum/polynum.gw:1043
	if c[k-1] != rt {
		goto scanOpen1
	}
one1:

//line polynum/polynum.gw:959
	if s != 0 {

//line polynum/polynum.gw:965
		acm = aNB(stk[s].closedCost, cm)
		stk[s].openCost = aXB(stk[s].openCost, cm, typ, cost(g))
		minMat(&stk[s].openCost, acm)

//line polynum/polynum.gw:961
	}
	stk[s].closedCost = aXB(stk[s].closedCost, cm, typ, cost(g))

//line polynum/polynum.gw:1048
	open = 0
	goto scanZeros1
scanTokens1b:

//line polynum/polynum.gw:1078
	for {
		k++
		if c[k-1] == rt || !midOrRt(c[k]) {
			break
		}
	}
	cm.c[0][1] = uunity
	cm.c[1][1] += uunity
	// 이제 |cm|은 $\bigl({0\atop1}\ {1+\epsilon\atop2+\epsilon}\bigr)$이거나
	// $\bigl({0\atop1+\epsilon}\ {1+\epsilon\atop2+2\epsilon}\bigr)$다

//line polynum/polynum.gw:1052
	if c[k-1] != rt {
		goto scanMid1
	}
rt1:

//line polynum/polynum.gw:915
	if s == 0 {
		if stk[0].closedCost.c[1][1] != 0 {
			fatal("Unmatched )")
		}
		stk[0].closedCost = cm // 이미 왼쪽 가장자리에 이어져 있다
	} else {

//line polynum/polynum.gw:965
		acm = aNB(stk[s].closedCost, cm)
		stk[s].openCost = aXB(stk[s].openCost, cm, typ, cost(g))
		minMat(&stk[s].openCost, acm)

//line polynum/polynum.gw:922

//line polynum/polynum.gw:970
		s--
		if s != 0 {
			acm = aNB(stk[s].closedCost, stk[s+1].openCost)
			stk[s].openCost = aXB(stk[s].openCost, stk[s+1].openCost, stk[s+1].gapTyp, stk[s+1].gap)
			minMat(&stk[s].openCost, acm)
		}
		stk[s].closedCost = aXB(stk[s].closedCost, stk[s+1].openCost, stk[s+1].gapTyp, stk[s+1].gap)

//line polynum/polynum.gw:923
	}

//line polynum/polynum.gw:1057
	open = 0
	goto scanZeros1

//line polynum/polynum.gw:1063
scanOpen1:

//line polynum/polynum.gw:979
	s++
	stk[s].gapTyp = typ
	stk[s].gap = cost(g)
	stk[s].closedCost, stk[s].openCost = cm, cm

//line polynum/polynum.gw:1065
	goto checkEol1
scanMid1:

//line polynum/polynum.gw:985
	if s == 0 {
		if stk[0].closedCost.c[1][1] != 0 {
			fatal("Unmatched -")
		}
		s = 1
		stk[1].gapTyp = otyp
		stk[1].closedCost, stk[1].openCost = cm, cm
	} else {

//line polynum/polynum.gw:965
		acm = aNB(stk[s].closedCost, cm)
		stk[s].openCost = aXB(stk[s].openCost, cm, typ, cost(g))
		minMat(&stk[s].openCost, acm)

//line polynum/polynum.gw:994
		stk[s].closedCost = stk[s].openCost
	}

//line polynum/polynum.gw:1068
checkEol1:
	open = 1
	if c[k] != eol {
		goto scanZeros1
	}

//line polynum/polynum.gw:799

//line polynum/polynum.gw:1093
scanEol1:
	if open != 0 {

//line polynum/polynum.gw:970
		s--
		if s != 0 {
			acm = aNB(stk[s].closedCost, stk[s+1].openCost)
			stk[s].openCost = aXB(stk[s].openCost, stk[s+1].openCost, stk[s+1].gapTyp, stk[s+1].gap)
			minMat(&stk[s].openCost, acm)
		}
		stk[s].closedCost = aXB(stk[s].closedCost, stk[s+1].openCost, stk[s+1].gapTyp, stk[s+1].gap)

//line polynum/polynum.gw:1096
		if s != 0 {
			fatal("Missing )")
		}
		return stk[0].closedCost.c[0][0]
	}
	if s != 0 { // 오른쪽 가장자리에 닿아야 한다
		fatal("Missing )")
	}
	if intPart(g) == epsPart(g) {
		return stk[0].closedCost.c[0][typ] + cost(g)
	}
	return stk[0].closedCost.c[0][1] + cost((intPart(g)-1)<<8)

//line polynum/polynum.gw:800
}

//line polynum/polynum.gw:1169
func packit() cstring {
	var packed cstring
	k, j := int(w)-1, uint32(c[w])
	if w > 10 {
		for ; k > 10; k-- {
			j = j<<2 + j + uint32(c[k])
		}
		packed.h = j
		k, j = 9, uint32(c[10])
	}
	for ; k > 0; k-- {
		j = j<<3 + uint32(c[k])
	}
	packed.l = j
	return packed
}

//line polynum/polynum.gw:1195
func unpackit(s cstring) {
	var k int
	var j uint32
	if w > 10 {
		for k, j = 1, s.l; k < 10; k++ {
			sc[k] = int(j & 7)
			c[k] = sc[k]
			j >>= 3
		}
		sc[10], c[10] = int(j), int(j)
		for k, j = 11, s.h; k < int(w); k++ {
			q := j / 5
			sc[k] = int(j - 5*q)
			c[k] = sc[k]
			j = q
		}
	} else {
		for k, j = 1, s.l; k < int(w); k++ {
			sc[k] = int(j & 7)
			c[k] = sc[k]
			j >>= 3
		}
	}
	sc[k], c[k] = int(j), int(j)
}

//line polynum/polynum.gw:1230
func printConfig(rowEnd int) {
	for k := 1; k <= int(w); k++ {
		if rowEnd == k {
			fmt.Fprintf(out, "^")
		}
		if c[k] < eol {
			fmt.Fprintf(out, "%c", decode[c[k]])
		} else {
			fmt.Fprintf(out, "?")
		}
	}
}

//line polynum/polynum.gw:1287
func update(p, q *config, hi int) {
	cnt := byte(hi + 1 - int(p.lo))
	if q == nil {
		basicInst(opAdd, int(p.addr), int(p.lo), cnt)
	} else if q.state == raw {
		q.state = active
		if q.lo != p.lo || int(q.hi) != hi {
			basicInst(opClear, curSrc, int(q.addr), byte(int(q.hi)+1-int(q.lo)))
		}
		basicInst(opCopy, int(p.addr), int(q.addr)+int(p.lo)-int(q.lo), cnt)
	} else {
		basicInst(opAdd, int(p.addr), int(q.addr)+int(p.lo)-int(q.lo), cnt)
	}
}

//line polynum/polynum.gw:1313
func mangle(s cstring) int {
	var h uint32
	for l := 0; l < 4; l++ {
		h += hashBits[l][byte(s.h>>(8*l))]
		h += hashBits[l+4][byte(s.l>>(8*l))]
	}
	return int(h & hashMask)
}

//line polynum/polynum.gw:1385
func getSlotUp(s int) int {
	p := int(slot[s])
	if p >= 0 {
		slot[s] = conf[p].link
		holes--
		sholes -= s + 1
	} else {
		p = trg
		trg++

//line polynum/polynum.gw:1401
		if src-trg < minSpace {
			minSpace = src - trg
			if minSpace < 0 {
				fatal("Memory overflow")
			}
			minHoles, spaceRow, spaceCol = holes, r, re
		}
		conf[p].addr = uint32(strg)
		strg += s + 1
		if ssrc-strg < minSspace {
			minSspace = ssrc - strg
			if minSspace < 0 {
				fatal("Slave memory overflow")
			}
			minSholes, slaveRow, slaveCol = sholes, r, re
		}

//line polynum/polynum.gw:1395
	}
	conf[p].state = raw
	return p
}

//line polynum/polynum.gw:1451
func getSlotDown(s int) int {
	p := int(slot[s])
	if p >= 0 {
		slot[s] = conf[p].link
		holes--
		sholes -= s + 1
	} else {
		p = trg
		trg--

//line polynum/polynum.gw:1467
		if trg-src < minSpace {
			minSpace = trg - src
			if minSpace < 0 {
				fatal("Memory overflow")
			}
			minHoles, spaceRow, spaceCol = holes, r, re
		}
		strg -= s + 1
		if strg-ssrc < minSspace {
			minSspace = strg - ssrc
			if minSspace < 0 {
				fatal("Slave memory overflow")
			}
			minSholes, slaveRow, slaveCol = sholes, r, re
		}
		conf[p].addr = uint32(strg + 1)

//line polynum/polynum.gw:1461
	}
	conf[p].state = raw
	return p
}

//line polynum/polynum.gw:164
func main() {

//line polynum/polynum.gw:1355
	var j, k int   // 두루 쓰는 첨자
	var rowEnd int // 지금 부분 줄 |r|의 크기
	var p int      // 지금 관심 있는 대상의 첨자

//line polynum/polynum.gw:166

//line polynum/polynum.gw:217
	{
		ok := len(os.Args) == 6
		if ok {
			_, e1 := fmt.Sscanf(os.Args[1], "%d", &n)
			_, e2 := fmt.Sscanf(os.Args[2], "%d", &w)
			_, e3 := fmt.Sscanf(os.Args[3], "%d", &confSize)
			_, e4 := fmt.Sscanf(os.Args[4], "%d", &slaveSize)
			ok = e1 == nil && e2 == nil && e3 == nil && e4 == nil
		}
		if !ok {
			fmt.Fprintf(os.Stderr, "Usage: %s n w confsize slavesize outfilename\n", os.Args[0])
			os.Exit(-2)
		}
	}
	if w > wmax {
		fatal("Sorry, that w is too big for this implementation")
	}
	if w < 2 {
		fatal("No, w must be at least 2")
	}
	if n < w+w-1 {
		fatal("There are no solutions for such a small n")
	}
	if n > w+w+126 {
		fatal("Eh? That n is incredible")
	}
	if confSize < 1 {
		fatal("Sorry, confsize must be positive")
	}
	if slaveSize > 1<<30 {
		fatal("Sorry, slavesize must not exceed 2^30")
	}
	baseName = os.Args[5]

//line polynum/polynum.gw:167

//line polynum/polynum.gw:436
	filename = fmt.Sprintf("%.90s.ck", baseName)
	{
		var err error
		if ckFile, err = os.Create(filename); err != nil {
			fatal("I can't open the checksum file")
		}
	}
	openIt()
	outBuf[0] = byte(n)
	outBuf[1] = byte(n + 2 - w)
	bufPtr = 2
	putFour(uint32(slaveSize))

//line polynum/polynum.gw:1225
	c[0], sc[0], c[w+1], sc[w+1] = eol, eol, eol, eol

//line polynum/polynum.gw:1279
	conf = make([]config, confSize)
	confEnd = int(confSize)

//line polynum/polynum.gw:1337
	{
		var rr int32 = 314159265
		for j := 0; j < 8; j++ {
			for k := 1; k < 256; k++ {
				rr = 69069*rr + 1
				hashBits[j][k] = uint32(rr >> (32 - hashWidth))
			}
		}
		hashTable = make([]int32, hashMask+1)
		for k := range hashTable {
			hashTable[k] = -1
		}
		for k := range slot {
			slot[k] = -1
		}
	}

//line polynum/polynum.gw:1540
	r, rowEnd = 0, int(w)
	trg = 1 // 앞 훑기가 결과 하나를 냈다고 친다
	strg = 1

//line polynum/polynum.gw:168

//line polynum/polynum.gw:1549
	for {

//line polynum/polynum.gw:1557
		if rowEnd < int(w) {
			rowEnd++
			fmt.Fprintf(out, "Beginning column %d", rowEnd)

//line polynum/polynum.gw:1610
			if src == -1 {
				fmt.Fprintf(out, " (%d,%d,", confEnd-1-trg, int(slaveSize)-1-strg)
			} else {
				fmt.Fprintf(out, " (%d,%d,", trg, strg-int(n)-1)
			}
			fmt.Fprintf(out, "%d,%d,%d,%d,%d)\n",
				int(confSize)-minSpace, minHoles, int(slaveSize)-minSspace, minSholes, bytesOut)

//line polynum/polynum.gw:2328
			for k = 0; k < histSize; k++ {
				hhist[k] = 0
			}
			for k = 0; k <= nmax; k++ {
				chist[k] = 0
			}
			jj = 0
			for k = 0; k <= hashMask; k++ {
				j = 0
				for p = int(hashTable[k]); p >= 0; p = int(conf[p].link) {
					chist[conf[p].hi-conf[p].lo]++
					j++
				}
				if j > jj {
					if j >= histSize {
						j = histSize - 1
					}
					jj = j
				}
				hhist[j]++
				hashTable[k] = -1
			}
			fmt.Fprintf(out, "Hash histogram:")
			for j = 1; j <= jj; j++ {
				fmt.Fprintf(out, " %d", hhist[j])
			}
			fmt.Fprintf(out, "\nCounters:")
			for k = nmax; k >= 0 && chist[k] == 0; k-- {
			}
			for j = 0; j <= k; j++ {
				fmt.Fprintf(out, " %d", chist[j])
			}

//line polynum/polynum.gw:2365
			for k = nmax; k >= 0 && slot[k] < 0; k-- {
			}
			if k >= 0 {
				fmt.Fprintf(out, "\nHoles:")
				for j = 0; j <= k; j++ {
					for p, jj = int(slot[j]), 0; p >= 0; p, jj = int(conf[p].link), jj+1 {
					}
					fmt.Fprintf(out, " %d", jj)
					slot[j] = -1
				}
			}

//line polynum/polynum.gw:2361
			fmt.Fprintf(out, "\n")
			holes, sholes = 0, 0

//line polynum/polynum.gw:1618
			out.Flush()

//line polynum/polynum.gw:1561
		} else {
			if r != 0 {
				fmt.Fprintf(out, "Finished row %d", r)

//line polynum/polynum.gw:1610
				if src == -1 {
					fmt.Fprintf(out, " (%d,%d,", confEnd-1-trg, int(slaveSize)-1-strg)
				} else {
					fmt.Fprintf(out, " (%d,%d,", trg, strg-int(n)-1)
				}
				fmt.Fprintf(out, "%d,%d,%d,%d,%d)\n",
					int(confSize)-minSpace, minHoles, int(slaveSize)-minSspace, minSholes, bytesOut)

//line polynum/polynum.gw:2328
				for k = 0; k < histSize; k++ {
					hhist[k] = 0
				}
				for k = 0; k <= nmax; k++ {
					chist[k] = 0
				}
				jj = 0
				for k = 0; k <= hashMask; k++ {
					j = 0
					for p = int(hashTable[k]); p >= 0; p = int(conf[p].link) {
						chist[conf[p].hi-conf[p].lo]++
						j++
					}
					if j > jj {
						if j >= histSize {
							j = histSize - 1
						}
						jj = j
					}
					hhist[j]++
					hashTable[k] = -1
				}
				fmt.Fprintf(out, "Hash histogram:")
				for j = 1; j <= jj; j++ {
					fmt.Fprintf(out, " %d", hhist[j])
				}
				fmt.Fprintf(out, "\nCounters:")
				for k = nmax; k >= 0 && chist[k] == 0; k-- {
				}
				for j = 0; j <= k; j++ {
					fmt.Fprintf(out, " %d", chist[j])
				}

//line polynum/polynum.gw:2365
				for k = nmax; k >= 0 && slot[k] < 0; k-- {
				}
				if k >= 0 {
					fmt.Fprintf(out, "\nHoles:")
					for j = 0; j <= k; j++ {
						for p, jj = int(slot[j]), 0; p >= 0; p, jj = int(conf[p].link), jj+1 {
						}
						fmt.Fprintf(out, " %d", jj)
						slot[j] = -1
					}
				}

//line polynum/polynum.gw:2361
				fmt.Fprintf(out, "\n")
				holes, sholes = 0, 0

//line polynum/polynum.gw:1618
				out.Flush()

//line polynum/polynum.gw:1565
				if r > int(w) {
					putInst(opSync, byte(r))
				}
			}

//line polynum/polynum.gw:2254
			if fileExtension >= gigThreshold && trg != 0 {

//line polynum/polynum.gw:2272
				putInst(opSync, 255)

//line polynum/polynum.gw:452
				if bufPtr != 0 {
					writeIt(bufPtr)
				}
				closeIt()

//line polynum/polynum.gw:2274
				fmt.Fprintf(out, "Checkpoint stop: Please process that data with polyslave,\n")
				fmt.Fprintf(out, "then resume the computation with polynum-restart.\n")

//line polynum/polynum.gw:2256
				filename = fmt.Sprintf("%.90s.dump", baseName)
				f, err := os.Create(filename)
				if err != nil {
					fatal("I can't open the dump file")
				}

//line polynum/polynum.gw:2288
				{
					bw := bufio.NewWriter(f)
					for _, v := range []int32{n, w, int32(r), int32(trg), int32(strg)} {
						binary.Write(bw, binary.NativeEndian, v)
					}
					for _, q := range conf[:trg] {
						binary.Write(bw, binary.NativeEndian, []uint32{q.s.h, q.s.l, q.addr})
						bw.Write([]byte{q.lo, q.hi, q.lim, q.state})
					}
					if bw.Flush() != nil {
						fatal("Couldn't dump the configuration table")
					}
					dumpBytes = 20 + 16*trg
					f.Close()
				}

//line polynum/polynum.gw:2262

//line polynum/polynum.gw:1437
				fmt.Fprintf(out, "Altogether ")
				if hconfigs != 0 {
					fmt.Fprintf(out, "%d%09d", hconfigs, configs)
				} else {
					fmt.Fprintf(out, "%d", configs)
				}
				fmt.Fprintf(out, " viable configurations examined;\n")
				fmt.Fprintf(out, " %d slots needed (with %d holes) in position (%d,%d);\n",
					int(confSize)-minSpace, minHoles, spaceRow, spaceCol)
				fmt.Fprintf(out, " %d counters needed (with %d wasted) in position (%d,%d);\n",
					int(slaveSize)-minSspace, minSholes, slaveRow, slaveCol)
				fmt.Fprintf(out, " %d moves.\n", moves)

//line polynum/polynum.gw:2263
				fmt.Fprintf(out, "[%d bytes written on file %s.]\n", dumpBytes, filename)
				out.Flush()
				os.Exit(1)
			}

//line polynum/polynum.gw:1570
			r++
			rowEnd = 1
		}
		if trg == 0 {
			break // 앞 훑기에서 아무것도 나오지 않았다
		}
		src = trg - 1             // 원천 포인터를 차지한 가장 높은 노드에서 시작한다
		ssrc = strg - 1           // 그리고 차지한 가장 높은 카운터 자리
		trg = confEnd - 1         // 대상 포인터를 비어 있는 가장 높은 노드에서 시작한다
		strg = int(slaveSize) - 1 // 그리고 비어 있는 가장 높은 카운터 자리
		re = rowEnd

//line polynum/polynum.gw:1551

//line polynum/polynum.gw:1583
		for src >= 0 {
			if conf[src].state == active {
				unpackit(conf[src].s) // 원천 짜임 $\alpha$를 |sc|와 |c|에 넣는다
				if verbose != 0 {
					printConfig(rowEnd)
					fmt.Fprintf(out, "\n")
				}

//line polynum/polynum.gw:1717
				pair = sc[rowEnd-1]<<3 + sc[rowEnd]
				c[rowEnd] = zero
				viable = 1
				switch pair {
				case zero<<3 + one, one<<3 + one, mid<<3 + one, rt<<3 + one, eol<<3 + rt:
					viable = 0 // 성분이 외톨이가 된다
				case zero<<3 + zero, one<<3 + zero, lft<<3 + zero, mid<<3 + zero,
					rt<<3 + zero, eol<<3 + zero, lft<<3 + mid, mid<<3 + mid:
				case zero<<3 + lft, one<<3 + lft, mid<<3 + lft, rt<<3 + lft:

//line polynum/polynum.gw:1759
					for k, j = rowEnd+1, 0; ; k++ {
						switch c[k] {
						case lft:
							j++
							continue
						case zero, one:
							continue
						case mid:
							if j != 0 {
								continue
							}
							c[k] = lft
						case rt:
							if j != 0 {
								j--
								continue
							}
							c[k] = one
						case eol:
							if j != 0 {
								fatal("Unexpected eol")
							}
							viable = 0
						}
						break
					}

//line polynum/polynum.gw:1727
				case zero<<3 + rt, one<<3 + rt, lft<<3 + rt, mid<<3 + rt, rt<<3 + rt:

//line polynum/polynum.gw:1789
					for k, j = rowEnd-1, 0; ; k-- {
						switch c[k] {
						case rt:
							j++
							continue
						case zero, one:
							continue
						case mid:
							if j != 0 {
								continue
							}
							c[k] = rt
						case lft:
							if j != 0 {
								j--
								continue
							}
							c[k] = one
						case eol:
							if j != 0 {
								fatal("Unexpected eol")
							}
							viable = 0
						}
						break
					}

//line polynum/polynum.gw:1729
				case zero<<3 + mid, eol<<3 + mid:

//line polynum/polynum.gw:1817
					for k = rowEnd - 1; c[k] == zero; k-- {
					}
					if c[k] == eol { // 그렇다, 그 |mid|는 맨 왼쪽이었다
						for k = rowEnd + 1; c[k] == zero; k++ {
						}
						switch c[k] {
						case mid, rt, eol: // 문제없다
						default:
							if c[k] == one {
								c[k], j = rt, 0
							} else {
								c[k], j = mid, 1 // |c[k]|는 |lft|였다
							}

//line polynum/polynum.gw:1835
							for k++; ; k++ {
								switch c[k] {
								case lft:
									j++
									continue
								case zero, one:
									continue
								case mid:
									if j != 0 {
										continue
									}
									c[k] = lft
								case rt:
									if j != 0 {
										j--
										continue
									}
									c[k] = one
								case eol:
									fatal("This can't happen")
								}
								break
							}

//line polynum/polynum.gw:1831
						}
					}

//line polynum/polynum.gw:1731
					fallthrough
				case one<<3 + mid, rt<<3 + mid:

//line polynum/polynum.gw:1860
					for k = rowEnd + 1; c[k] == zero; k++ {
					}
					if c[k] == eol { // 그렇다, 그 |mid|는 맨 오른쪽이었다
						for k = rowEnd - 1; c[k] == zero; k-- {
						}
						switch c[k] {
						case mid, lft, eol: // 문제없다
						default:
							if c[k] == one {
								c[k], j = lft, 0
							} else {
								c[k], j = mid, 1 // |c[k]|는 |rt|였다
							}

//line polynum/polynum.gw:1878
							for k--; ; k-- {
								switch c[k] {
								case rt:
									j++
									continue
								case zero, one:
									continue
								case mid:
									if j != 0 {
										continue
									}
									c[k] = rt
								case lft:
									if j != 0 {
										j--
										continue
									}
									c[k] = one
								case eol:
									fatal("This can't happen")
								}
								break
							}

//line polynum/polynum.gw:1874
						}
					}

//line polynum/polynum.gw:1734
				case lft<<3 + one, lft<<3 + lft, eol<<3 + one, eol<<3 + lft:
					fatal("Impossible configuration")
				default:
					fatal("Impossible pair")
				}

//line polynum/polynum.gw:1591
				if viable != 0 {

//line polynum/polynum.gw:2090
					if rowEnd == int(w) {

//line polynum/polynum.gw:2135
						for j, k = 1, int(w); j <= k; j, k = j+1, k-1 {
							if c[j] != reflect[c[k]] {
								break
							}
						}
						if c[j] > reflect[c[k]] {
							for ; j <= k; j, k = j+1, k-1 {
								i := c[k]
								c[k] = reflect[c[j]]
								c[j] = reflect[i]
							}
						}

//line polynum/polynum.gw:2092
					}
					target = packit()
					if target.l != 0 || target.h != 0 || (r == 1 && rowEnd < int(w)) {

//line polynum/polynum.gw:2152
						hash = mangle(target)
						p = int(hashTable[hash])
						if p >= 0 && conf[p].s != target {
							q := p
							for p = int(conf[p].link); p >= 0; q, p = p, int(conf[p].link) {
								if conf[p].s == target {
									break
								}
							}
							if p >= 0 {
								conf[q].link = conf[p].link    // |p|를 예전 자리에서 빼고
								conf[p].link = hashTable[hash] // 맨 앞에 넣는다
								hashTable[hash] = int32(p)
							}
						}

//line polynum/polynum.gw:2096
						if p < 0 {

//line polynum/polynum.gw:2181
							j = int(connectivity(rowEnd + 1))
							if r >= int(w) {
								j = intPart(j)
							} else if intPart(j) == epsPart(j) {
								j = intPart(j) + (int(w) - r)
							} else {
								j = intPart(j) + (int(w) - 1 - r)
							} // 쓸 만한 다항체에는 칸이 |j|개 더 필요하다

//line polynum/polynum.gw:2174
							if int(conf[src].lo)+j <= int(n) {

//line polynum/polynum.gw:2191
								configs++
								if configs == 1000000000 {
									configs = 0
									hconfigs++
								}

//line polynum/polynum.gw:2176
								p = getSlotDown(min(int(conf[src].hi), int(n)-j) - int(conf[src].lo))

//line polynum/polynum.gw:2198
								conf[p].link, hashTable[hash] = hashTable[hash], int32(p)
								conf[p].s = target
								conf[p].lo, conf[p].hi, conf[p].lim = conf[src].lo, conf[src].hi, uint8(int(n)-j)
								if conf[p].hi > conf[p].lim {
									conf[p].hi = conf[p].lim
								}

//line polynum/polynum.gw:2178
							}

//line polynum/polynum.gw:2098
						}
						if p >= 0 && conf[src].lo <= conf[p].lim {
							j = int(min(conf[src].hi, conf[p].lim))
							if j > int(conf[p].hi) || conf[src].lo < conf[p].lo {

//line polynum/polynum.gw:1494
								{
									lo, hi := int(conf[p].lo), int(conf[p].hi)
									rr := conf[p].link
									conf[p].link, slot[hi-lo] = slot[hi-lo], int32(p)
									conf[p].state = deleted
									holes++
									sholes += hi - lo + 1
									lo, hi = min(lo, int(conf[src].lo)), max(hi, j)
									q := getSlotDown(hi - lo)

//line polynum/polynum.gw:1520
									conf[q].lo, conf[q].hi = uint8(lo), uint8(hi)
									conf[q].s, conf[q].lim = conf[p].s, conf[p].lim
									hashTable[hash], conf[q].link = int32(q), rr
									update(&conf[p], &conf[q], int(conf[p].hi))
									moves++
									p = q

//line polynum/polynum.gw:1504
								}

//line polynum/polynum.gw:2103
							}

//line polynum/polynum.gw:2115
							if verbose != 0 {
								fmt.Fprintf(out, " -> ")
								printConfig(rowEnd + 1)
								fmt.Fprintf(out, "\n")
							}

//line polynum/polynum.gw:2105
							update(&conf[src], &conf[p], j)
						}
					} else if r > int(w) {
						if verbose != 0 {
							fmt.Fprintf(out, " -> 0\n")
						}
						update(&conf[src], nil, int(conf[src].hi)) // 다항체를 완성했다
					}

//line polynum/polynum.gw:1593
				}
				for k = 1; k <= int(w); k++ {
					c[k] = sc[k]
				}

//line polynum/polynum.gw:1942
				viable = 1
				conf[src].lo++
				conf[src].hi++ // 생성 함수 $g(\alpha)$에 $z$를 암묵적으로 곱한다
				switch pair {
				case one<<3 + zero, one<<3 + one:
					c[rowEnd-1], c[rowEnd] = lft, rt
				case zero<<3 + one, zero<<3 + lft, zero<<3 + mid, zero<<3 + rt, lft<<3 + mid,
					lft<<3 + rt, mid<<3 + mid, mid<<3 + rt, eol<<3 + mid, eol<<3 + rt:
				case one<<3 + lft:
					c[rowEnd-1], c[rowEnd] = lft, mid
				case one<<3 + mid, one<<3 + rt:
					c[rowEnd-1] = mid
				case lft<<3 + zero, mid<<3 + zero, mid<<3 + one:
					c[rowEnd] = mid
				case mid<<3 + lft:
					c[rowEnd] = mid

//line polynum/polynum.gw:1981
					for k, j = rowEnd+1, 0; ; k++ {
						switch c[k] {
						case lft:
							j++
							continue
						case zero, one, mid:
							continue
						case rt:
							if j != 0 {
								j--
								continue
							}
						case eol:
							fatal("Unexpected eol")
						}
						c[k] = mid
						break
					}

//line polynum/polynum.gw:1959
				case rt<<3 + zero, rt<<3 + one:
					c[rowEnd-1], c[rowEnd] = mid, rt
				case rt<<3 + lft:
					c[rowEnd-1], c[rowEnd] = mid, mid
				case rt<<3 + mid, rt<<3 + rt:
					c[rowEnd-1] = mid

//line polynum/polynum.gw:2001
					for k, j = rowEnd-2, 0; ; k-- {
						switch c[k] {
						case rt:
							j++
							continue
						case zero, one, mid:
							continue
						case lft:
							if j != 0 {
								j--
								continue
							}
						case eol:
							fatal("Unexpected eol")
						}
						c[k] = mid
						break
					}

//line polynum/polynum.gw:1966
				case eol<<3 + zero:
					c[rowEnd] = rt

//line polynum/polynum.gw:2021
					for k = 2; ; k++ {
						switch c[k] {
						case zero:
							continue
						case mid:
							c[k] = lft
						case rt:
							c[k] = one
						}
						break
					}

//line polynum/polynum.gw:1969
				case zero<<3 + zero:

//line polynum/polynum.gw:2034
					c[rowEnd] = one
					for k = rowEnd - 2; c[k] == zero; k-- {
					}
					if k == 0 { // 맨 왼쪽에 새 \.1을 들인다
						for k = rowEnd + 1; ; k++ {
							switch c[k] {
							case zero:
								continue
							case mid:
								c[k], c[rowEnd] = lft, rt
							case rt:
								c[k], c[rowEnd] = one, rt
							}
							break
						}
					} else {
						for j = rowEnd + 1; c[j] == zero; j++ {
						}
						if c[j] == eol { // 맨 오른쪽에 새 \.1을 들인다
							if c[k] == mid {
								c[k], c[rowEnd] = rt, lft
							} else if c[k] == lft {
								c[k], c[rowEnd] = one, lft
							}
						}
					}

//line polynum/polynum.gw:1971
				case lft<<3 + one, lft<<3 + lft, eol<<3 + one, eol<<3 + lft:
					fatal("Impossible configuration")
				default:
					fatal("Impossible pair")
				}
				if rowEnd == int(w) {

//line polynum/polynum.gw:2062
					switch c[rowEnd] {
					case rt:
						c[rowEnd] = mid
					case one:
						c[rowEnd] = lft

//line polynum/polynum.gw:2071
						for k = rowEnd - 1; ; k-- {
							switch c[k] {
							case zero:
								continue
							case mid:
								c[k] = rt
							case lft:
								c[k] = one
							}
							break
						}

//line polynum/polynum.gw:2068
					}

//line polynum/polynum.gw:1978
				}

//line polynum/polynum.gw:1598
				if viable != 0 {

//line polynum/polynum.gw:2090
					if rowEnd == int(w) {

//line polynum/polynum.gw:2135
						for j, k = 1, int(w); j <= k; j, k = j+1, k-1 {
							if c[j] != reflect[c[k]] {
								break
							}
						}
						if c[j] > reflect[c[k]] {
							for ; j <= k; j, k = j+1, k-1 {
								i := c[k]
								c[k] = reflect[c[j]]
								c[j] = reflect[i]
							}
						}

//line polynum/polynum.gw:2092
					}
					target = packit()
					if target.l != 0 || target.h != 0 || (r == 1 && rowEnd < int(w)) {

//line polynum/polynum.gw:2152
						hash = mangle(target)
						p = int(hashTable[hash])
						if p >= 0 && conf[p].s != target {
							q := p
							for p = int(conf[p].link); p >= 0; q, p = p, int(conf[p].link) {
								if conf[p].s == target {
									break
								}
							}
							if p >= 0 {
								conf[q].link = conf[p].link    // |p|를 예전 자리에서 빼고
								conf[p].link = hashTable[hash] // 맨 앞에 넣는다
								hashTable[hash] = int32(p)
							}
						}

//line polynum/polynum.gw:2096
						if p < 0 {

//line polynum/polynum.gw:2181
							j = int(connectivity(rowEnd + 1))
							if r >= int(w) {
								j = intPart(j)
							} else if intPart(j) == epsPart(j) {
								j = intPart(j) + (int(w) - r)
							} else {
								j = intPart(j) + (int(w) - 1 - r)
							} // 쓸 만한 다항체에는 칸이 |j|개 더 필요하다

//line polynum/polynum.gw:2174
							if int(conf[src].lo)+j <= int(n) {

//line polynum/polynum.gw:2191
								configs++
								if configs == 1000000000 {
									configs = 0
									hconfigs++
								}

//line polynum/polynum.gw:2176
								p = getSlotDown(min(int(conf[src].hi), int(n)-j) - int(conf[src].lo))

//line polynum/polynum.gw:2198
								conf[p].link, hashTable[hash] = hashTable[hash], int32(p)
								conf[p].s = target
								conf[p].lo, conf[p].hi, conf[p].lim = conf[src].lo, conf[src].hi, uint8(int(n)-j)
								if conf[p].hi > conf[p].lim {
									conf[p].hi = conf[p].lim
								}

//line polynum/polynum.gw:2178
							}

//line polynum/polynum.gw:2098
						}
						if p >= 0 && conf[src].lo <= conf[p].lim {
							j = int(min(conf[src].hi, conf[p].lim))
							if j > int(conf[p].hi) || conf[src].lo < conf[p].lo {

//line polynum/polynum.gw:1494
								{
									lo, hi := int(conf[p].lo), int(conf[p].hi)
									rr := conf[p].link
									conf[p].link, slot[hi-lo] = slot[hi-lo], int32(p)
									conf[p].state = deleted
									holes++
									sholes += hi - lo + 1
									lo, hi = min(lo, int(conf[src].lo)), max(hi, j)
									q := getSlotDown(hi - lo)

//line polynum/polynum.gw:1520
									conf[q].lo, conf[q].hi = uint8(lo), uint8(hi)
									conf[q].s, conf[q].lim = conf[p].s, conf[p].lim
									hashTable[hash], conf[q].link = int32(q), rr
									update(&conf[p], &conf[q], int(conf[p].hi))
									moves++
									p = q

//line polynum/polynum.gw:1504
								}

//line polynum/polynum.gw:2103
							}

//line polynum/polynum.gw:2115
							if verbose != 0 {
								fmt.Fprintf(out, " -> ")
								printConfig(rowEnd + 1)
								fmt.Fprintf(out, "\n")
							}

//line polynum/polynum.gw:2105
							update(&conf[src], &conf[p], j)
						}
					} else if r > int(w) {
						if verbose != 0 {
							fmt.Fprintf(out, " -> 0\n")
						}
						update(&conf[src], nil, int(conf[src].hi)) // 다항체를 완성했다
					}

//line polynum/polynum.gw:1600
				}
			}
			ssrc = int(conf[src].addr) - 1
			src-- // 옛 |src| 노드는 이제 쓸모없다
		}

//line polynum/polynum.gw:1552

//line polynum/polynum.gw:1623
		if rowEnd < int(w) {
			rowEnd++
			fmt.Fprintf(out, "Beginning column %d", rowEnd)

//line polynum/polynum.gw:1610
			if src == -1 {
				fmt.Fprintf(out, " (%d,%d,", confEnd-1-trg, int(slaveSize)-1-strg)
			} else {
				fmt.Fprintf(out, " (%d,%d,", trg, strg-int(n)-1)
			}
			fmt.Fprintf(out, "%d,%d,%d,%d,%d)\n",
				int(confSize)-minSpace, minHoles, int(slaveSize)-minSspace, minSholes, bytesOut)

//line polynum/polynum.gw:2328
			for k = 0; k < histSize; k++ {
				hhist[k] = 0
			}
			for k = 0; k <= nmax; k++ {
				chist[k] = 0
			}
			jj = 0
			for k = 0; k <= hashMask; k++ {
				j = 0
				for p = int(hashTable[k]); p >= 0; p = int(conf[p].link) {
					chist[conf[p].hi-conf[p].lo]++
					j++
				}
				if j > jj {
					if j >= histSize {
						j = histSize - 1
					}
					jj = j
				}
				hhist[j]++
				hashTable[k] = -1
			}
			fmt.Fprintf(out, "Hash histogram:")
			for j = 1; j <= jj; j++ {
				fmt.Fprintf(out, " %d", hhist[j])
			}
			fmt.Fprintf(out, "\nCounters:")
			for k = nmax; k >= 0 && chist[k] == 0; k-- {
			}
			for j = 0; j <= k; j++ {
				fmt.Fprintf(out, " %d", chist[j])
			}

//line polynum/polynum.gw:2365
			for k = nmax; k >= 0 && slot[k] < 0; k-- {
			}
			if k >= 0 {
				fmt.Fprintf(out, "\nHoles:")
				for j = 0; j <= k; j++ {
					for p, jj = int(slot[j]), 0; p >= 0; p, jj = int(conf[p].link), jj+1 {
					}
					fmt.Fprintf(out, " %d", jj)
					slot[j] = -1
				}
			}

//line polynum/polynum.gw:2361
			fmt.Fprintf(out, "\n")
			holes, sholes = 0, 0

//line polynum/polynum.gw:1618
			out.Flush()

//line polynum/polynum.gw:1627
		} else {
			if r != 0 {
				fmt.Fprintf(out, "Finished row %d", r)

//line polynum/polynum.gw:1610
				if src == -1 {
					fmt.Fprintf(out, " (%d,%d,", confEnd-1-trg, int(slaveSize)-1-strg)
				} else {
					fmt.Fprintf(out, " (%d,%d,", trg, strg-int(n)-1)
				}
				fmt.Fprintf(out, "%d,%d,%d,%d,%d)\n",
					int(confSize)-minSpace, minHoles, int(slaveSize)-minSspace, minSholes, bytesOut)

//line polynum/polynum.gw:2328
				for k = 0; k < histSize; k++ {
					hhist[k] = 0
				}
				for k = 0; k <= nmax; k++ {
					chist[k] = 0
				}
				jj = 0
				for k = 0; k <= hashMask; k++ {
					j = 0
					for p = int(hashTable[k]); p >= 0; p = int(conf[p].link) {
						chist[conf[p].hi-conf[p].lo]++
						j++
					}
					if j > jj {
						if j >= histSize {
							j = histSize - 1
						}
						jj = j
					}
					hhist[j]++
					hashTable[k] = -1
				}
				fmt.Fprintf(out, "Hash histogram:")
				for j = 1; j <= jj; j++ {
					fmt.Fprintf(out, " %d", hhist[j])
				}
				fmt.Fprintf(out, "\nCounters:")
				for k = nmax; k >= 0 && chist[k] == 0; k-- {
				}
				for j = 0; j <= k; j++ {
					fmt.Fprintf(out, " %d", chist[j])
				}

//line polynum/polynum.gw:2365
				for k = nmax; k >= 0 && slot[k] < 0; k-- {
				}
				if k >= 0 {
					fmt.Fprintf(out, "\nHoles:")
					for j = 0; j <= k; j++ {
						for p, jj = int(slot[j]), 0; p >= 0; p, jj = int(conf[p].link), jj+1 {
						}
						fmt.Fprintf(out, " %d", jj)
						slot[j] = -1
					}
				}

//line polynum/polynum.gw:2361
				fmt.Fprintf(out, "\n")
				holes, sholes = 0, 0

//line polynum/polynum.gw:1618
				out.Flush()

//line polynum/polynum.gw:1631
				if r > int(w) {
					putInst(opSync, byte(r))
				}
			}
			r++
			rowEnd = 1
		}
		if trg == confEnd-1 {
			break // 앞 훑기에서 아무것도 나오지 않았다
		}
		src = trg + 1 // 원천 포인터를 차지한 가장 낮은 노드에서 시작한다
		// 곧 |ssrc|를 |conf[src].addr|로 둘 텐데, 그것은 차지한 가장 낮은 카운터 |strg+1|이다
		trg = 0           // 대상 포인터를 비어 있는 가장 낮은 노드에서 시작한다
		strg = int(n) + 1 // 그리고 비어 있는 가장 낮은 카운터 자리
		re = rowEnd

//line polynum/polynum.gw:1553

//line polynum/polynum.gw:1648
		for src < confEnd {
			if conf[src].state == active {
				ssrc = int(conf[src].addr)
				unpackit(conf[src].s) // 원천 짜임 $\alpha$를 |sc|와 |c|에 넣는다
				if verbose != 0 {
					printConfig(rowEnd)
					fmt.Fprintf(out, "\n")
				}

//line polynum/polynum.gw:1717
				pair = sc[rowEnd-1]<<3 + sc[rowEnd]
				c[rowEnd] = zero
				viable = 1
				switch pair {
				case zero<<3 + one, one<<3 + one, mid<<3 + one, rt<<3 + one, eol<<3 + rt:
					viable = 0 // 성분이 외톨이가 된다
				case zero<<3 + zero, one<<3 + zero, lft<<3 + zero, mid<<3 + zero,
					rt<<3 + zero, eol<<3 + zero, lft<<3 + mid, mid<<3 + mid:
				case zero<<3 + lft, one<<3 + lft, mid<<3 + lft, rt<<3 + lft:

//line polynum/polynum.gw:1759
					for k, j = rowEnd+1, 0; ; k++ {
						switch c[k] {
						case lft:
							j++
							continue
						case zero, one:
							continue
						case mid:
							if j != 0 {
								continue
							}
							c[k] = lft
						case rt:
							if j != 0 {
								j--
								continue
							}
							c[k] = one
						case eol:
							if j != 0 {
								fatal("Unexpected eol")
							}
							viable = 0
						}
						break
					}

//line polynum/polynum.gw:1727
				case zero<<3 + rt, one<<3 + rt, lft<<3 + rt, mid<<3 + rt, rt<<3 + rt:

//line polynum/polynum.gw:1789
					for k, j = rowEnd-1, 0; ; k-- {
						switch c[k] {
						case rt:
							j++
							continue
						case zero, one:
							continue
						case mid:
							if j != 0 {
								continue
							}
							c[k] = rt
						case lft:
							if j != 0 {
								j--
								continue
							}
							c[k] = one
						case eol:
							if j != 0 {
								fatal("Unexpected eol")
							}
							viable = 0
						}
						break
					}

//line polynum/polynum.gw:1729
				case zero<<3 + mid, eol<<3 + mid:

//line polynum/polynum.gw:1817
					for k = rowEnd - 1; c[k] == zero; k-- {
					}
					if c[k] == eol { // 그렇다, 그 |mid|는 맨 왼쪽이었다
						for k = rowEnd + 1; c[k] == zero; k++ {
						}
						switch c[k] {
						case mid, rt, eol: // 문제없다
						default:
							if c[k] == one {
								c[k], j = rt, 0
							} else {
								c[k], j = mid, 1 // |c[k]|는 |lft|였다
							}

//line polynum/polynum.gw:1835
							for k++; ; k++ {
								switch c[k] {
								case lft:
									j++
									continue
								case zero, one:
									continue
								case mid:
									if j != 0 {
										continue
									}
									c[k] = lft
								case rt:
									if j != 0 {
										j--
										continue
									}
									c[k] = one
								case eol:
									fatal("This can't happen")
								}
								break
							}

//line polynum/polynum.gw:1831
						}
					}

//line polynum/polynum.gw:1731
					fallthrough
				case one<<3 + mid, rt<<3 + mid:

//line polynum/polynum.gw:1860
					for k = rowEnd + 1; c[k] == zero; k++ {
					}
					if c[k] == eol { // 그렇다, 그 |mid|는 맨 오른쪽이었다
						for k = rowEnd - 1; c[k] == zero; k-- {
						}
						switch c[k] {
						case mid, lft, eol: // 문제없다
						default:
							if c[k] == one {
								c[k], j = lft, 0
							} else {
								c[k], j = mid, 1 // |c[k]|는 |rt|였다
							}

//line polynum/polynum.gw:1878
							for k--; ; k-- {
								switch c[k] {
								case rt:
									j++
									continue
								case zero, one:
									continue
								case mid:
									if j != 0 {
										continue
									}
									c[k] = rt
								case lft:
									if j != 0 {
										j--
										continue
									}
									c[k] = one
								case eol:
									fatal("This can't happen")
								}
								break
							}

//line polynum/polynum.gw:1874
						}
					}

//line polynum/polynum.gw:1734
				case lft<<3 + one, lft<<3 + lft, eol<<3 + one, eol<<3 + lft:
					fatal("Impossible configuration")
				default:
					fatal("Impossible pair")
				}

//line polynum/polynum.gw:1657
				if viable != 0 {

//line polynum/polynum.gw:2206
					if rowEnd == int(w) {

//line polynum/polynum.gw:2135
						for j, k = 1, int(w); j <= k; j, k = j+1, k-1 {
							if c[j] != reflect[c[k]] {
								break
							}
						}
						if c[j] > reflect[c[k]] {
							for ; j <= k; j, k = j+1, k-1 {
								i := c[k]
								c[k] = reflect[c[j]]
								c[j] = reflect[i]
							}
						}

//line polynum/polynum.gw:2208
					}
					target = packit()
					if target.l != 0 || target.h != 0 || (r == 1 && rowEnd < int(w)) {

//line polynum/polynum.gw:2152
						hash = mangle(target)
						p = int(hashTable[hash])
						if p >= 0 && conf[p].s != target {
							q := p
							for p = int(conf[p].link); p >= 0; q, p = p, int(conf[p].link) {
								if conf[p].s == target {
									break
								}
							}
							if p >= 0 {
								conf[q].link = conf[p].link    // |p|를 예전 자리에서 빼고
								conf[p].link = hashTable[hash] // 맨 앞에 넣는다
								hashTable[hash] = int32(p)
							}
						}

//line polynum/polynum.gw:2212
						if p < 0 {

//line polynum/polynum.gw:2181
							j = int(connectivity(rowEnd + 1))
							if r >= int(w) {
								j = intPart(j)
							} else if intPart(j) == epsPart(j) {
								j = intPart(j) + (int(w) - r)
							} else {
								j = intPart(j) + (int(w) - 1 - r)
							} // 쓸 만한 다항체에는 칸이 |j|개 더 필요하다

//line polynum/polynum.gw:2232
							if int(conf[src].lo)+j <= int(n) {

//line polynum/polynum.gw:2191
								configs++
								if configs == 1000000000 {
									configs = 0
									hconfigs++
								}

//line polynum/polynum.gw:2234
								p = getSlotUp(min(int(conf[src].hi), int(n)-j) - int(conf[src].lo))

//line polynum/polynum.gw:2198
								conf[p].link, hashTable[hash] = hashTable[hash], int32(p)
								conf[p].s = target
								conf[p].lo, conf[p].hi, conf[p].lim = conf[src].lo, conf[src].hi, uint8(int(n)-j)
								if conf[p].hi > conf[p].lim {
									conf[p].hi = conf[p].lim
								}

//line polynum/polynum.gw:2236
							}

//line polynum/polynum.gw:2214
						}
						if p >= 0 && conf[src].lo <= conf[p].lim {
							j = int(min(conf[src].hi, conf[p].lim))
							if j > int(conf[p].hi) || conf[src].lo < conf[p].lo {

//line polynum/polynum.gw:1507
								{
									lo, hi := int(conf[p].lo), int(conf[p].hi)
									rr := conf[p].link
									conf[p].link, slot[hi-lo] = slot[hi-lo], int32(p)
									conf[p].state = deleted
									holes++
									sholes += hi - lo + 1
									lo, hi = min(lo, int(conf[src].lo)), max(hi, j)
									q := getSlotUp(hi - lo)

//line polynum/polynum.gw:1520
									conf[q].lo, conf[q].hi = uint8(lo), uint8(hi)
									conf[q].s, conf[q].lim = conf[p].s, conf[p].lim
									hashTable[hash], conf[q].link = int32(q), rr
									update(&conf[p], &conf[q], int(conf[p].hi))
									moves++
									p = q

//line polynum/polynum.gw:1517
								}

//line polynum/polynum.gw:2219
							}

//line polynum/polynum.gw:2115
							if verbose != 0 {
								fmt.Fprintf(out, " -> ")
								printConfig(rowEnd + 1)
								fmt.Fprintf(out, "\n")
							}

//line polynum/polynum.gw:2221
							update(&conf[src], &conf[p], j)
						}
					} else if r > int(w) {
						if verbose != 0 {
							fmt.Fprintf(out, " -> 0\n")
						}
						update(&conf[src], nil, int(conf[src].hi)) // 다항체를 완성했다
					}

//line polynum/polynum.gw:1659
				}
				for k = 1; k <= int(w); k++ {
					c[k] = sc[k]
				}

//line polynum/polynum.gw:1942
				viable = 1
				conf[src].lo++
				conf[src].hi++ // 생성 함수 $g(\alpha)$에 $z$를 암묵적으로 곱한다
				switch pair {
				case one<<3 + zero, one<<3 + one:
					c[rowEnd-1], c[rowEnd] = lft, rt
				case zero<<3 + one, zero<<3 + lft, zero<<3 + mid, zero<<3 + rt, lft<<3 + mid,
					lft<<3 + rt, mid<<3 + mid, mid<<3 + rt, eol<<3 + mid, eol<<3 + rt:
				case one<<3 + lft:
					c[rowEnd-1], c[rowEnd] = lft, mid
				case one<<3 + mid, one<<3 + rt:
					c[rowEnd-1] = mid
				case lft<<3 + zero, mid<<3 + zero, mid<<3 + one:
					c[rowEnd] = mid
				case mid<<3 + lft:
					c[rowEnd] = mid

//line polynum/polynum.gw:1981
					for k, j = rowEnd+1, 0; ; k++ {
						switch c[k] {
						case lft:
							j++
							continue
						case zero, one, mid:
							continue
						case rt:
							if j != 0 {
								j--
								continue
							}
						case eol:
							fatal("Unexpected eol")
						}
						c[k] = mid
						break
					}

//line polynum/polynum.gw:1959
				case rt<<3 + zero, rt<<3 + one:
					c[rowEnd-1], c[rowEnd] = mid, rt
				case rt<<3 + lft:
					c[rowEnd-1], c[rowEnd] = mid, mid
				case rt<<3 + mid, rt<<3 + rt:
					c[rowEnd-1] = mid

//line polynum/polynum.gw:2001
					for k, j = rowEnd-2, 0; ; k-- {
						switch c[k] {
						case rt:
							j++
							continue
						case zero, one, mid:
							continue
						case lft:
							if j != 0 {
								j--
								continue
							}
						case eol:
							fatal("Unexpected eol")
						}
						c[k] = mid
						break
					}

//line polynum/polynum.gw:1966
				case eol<<3 + zero:
					c[rowEnd] = rt

//line polynum/polynum.gw:2021
					for k = 2; ; k++ {
						switch c[k] {
						case zero:
							continue
						case mid:
							c[k] = lft
						case rt:
							c[k] = one
						}
						break
					}

//line polynum/polynum.gw:1969
				case zero<<3 + zero:

//line polynum/polynum.gw:2034
					c[rowEnd] = one
					for k = rowEnd - 2; c[k] == zero; k-- {
					}
					if k == 0 { // 맨 왼쪽에 새 \.1을 들인다
						for k = rowEnd + 1; ; k++ {
							switch c[k] {
							case zero:
								continue
							case mid:
								c[k], c[rowEnd] = lft, rt
							case rt:
								c[k], c[rowEnd] = one, rt
							}
							break
						}
					} else {
						for j = rowEnd + 1; c[j] == zero; j++ {
						}
						if c[j] == eol { // 맨 오른쪽에 새 \.1을 들인다
							if c[k] == mid {
								c[k], c[rowEnd] = rt, lft
							} else if c[k] == lft {
								c[k], c[rowEnd] = one, lft
							}
						}
					}

//line polynum/polynum.gw:1971
				case lft<<3 + one, lft<<3 + lft, eol<<3 + one, eol<<3 + lft:
					fatal("Impossible configuration")
				default:
					fatal("Impossible pair")
				}
				if rowEnd == int(w) {

//line polynum/polynum.gw:2062
					switch c[rowEnd] {
					case rt:
						c[rowEnd] = mid
					case one:
						c[rowEnd] = lft

//line polynum/polynum.gw:2071
						for k = rowEnd - 1; ; k-- {
							switch c[k] {
							case zero:
								continue
							case mid:
								c[k] = rt
							case lft:
								c[k] = one
							}
							break
						}

//line polynum/polynum.gw:2068
					}

//line polynum/polynum.gw:1978
				}

//line polynum/polynum.gw:1664
				if viable != 0 {

//line polynum/polynum.gw:2206
					if rowEnd == int(w) {

//line polynum/polynum.gw:2135
						for j, k = 1, int(w); j <= k; j, k = j+1, k-1 {
							if c[j] != reflect[c[k]] {
								break
							}
						}
						if c[j] > reflect[c[k]] {
							for ; j <= k; j, k = j+1, k-1 {
								i := c[k]
								c[k] = reflect[c[j]]
								c[j] = reflect[i]
							}
						}

//line polynum/polynum.gw:2208
					}
					target = packit()
					if target.l != 0 || target.h != 0 || (r == 1 && rowEnd < int(w)) {

//line polynum/polynum.gw:2152
						hash = mangle(target)
						p = int(hashTable[hash])
						if p >= 0 && conf[p].s != target {
							q := p
							for p = int(conf[p].link); p >= 0; q, p = p, int(conf[p].link) {
								if conf[p].s == target {
									break
								}
							}
							if p >= 0 {
								conf[q].link = conf[p].link    // |p|를 예전 자리에서 빼고
								conf[p].link = hashTable[hash] // 맨 앞에 넣는다
								hashTable[hash] = int32(p)
							}
						}

//line polynum/polynum.gw:2212
						if p < 0 {

//line polynum/polynum.gw:2181
							j = int(connectivity(rowEnd + 1))
							if r >= int(w) {
								j = intPart(j)
							} else if intPart(j) == epsPart(j) {
								j = intPart(j) + (int(w) - r)
							} else {
								j = intPart(j) + (int(w) - 1 - r)
							} // 쓸 만한 다항체에는 칸이 |j|개 더 필요하다

//line polynum/polynum.gw:2232
							if int(conf[src].lo)+j <= int(n) {

//line polynum/polynum.gw:2191
								configs++
								if configs == 1000000000 {
									configs = 0
									hconfigs++
								}

//line polynum/polynum.gw:2234
								p = getSlotUp(min(int(conf[src].hi), int(n)-j) - int(conf[src].lo))

//line polynum/polynum.gw:2198
								conf[p].link, hashTable[hash] = hashTable[hash], int32(p)
								conf[p].s = target
								conf[p].lo, conf[p].hi, conf[p].lim = conf[src].lo, conf[src].hi, uint8(int(n)-j)
								if conf[p].hi > conf[p].lim {
									conf[p].hi = conf[p].lim
								}

//line polynum/polynum.gw:2236
							}

//line polynum/polynum.gw:2214
						}
						if p >= 0 && conf[src].lo <= conf[p].lim {
							j = int(min(conf[src].hi, conf[p].lim))
							if j > int(conf[p].hi) || conf[src].lo < conf[p].lo {

//line polynum/polynum.gw:1507
								{
									lo, hi := int(conf[p].lo), int(conf[p].hi)
									rr := conf[p].link
									conf[p].link, slot[hi-lo] = slot[hi-lo], int32(p)
									conf[p].state = deleted
									holes++
									sholes += hi - lo + 1
									lo, hi = min(lo, int(conf[src].lo)), max(hi, j)
									q := getSlotUp(hi - lo)

//line polynum/polynum.gw:1520
									conf[q].lo, conf[q].hi = uint8(lo), uint8(hi)
									conf[q].s, conf[q].lim = conf[p].s, conf[p].lim
									hashTable[hash], conf[q].link = int32(q), rr
									update(&conf[p], &conf[q], int(conf[p].hi))
									moves++
									p = q

//line polynum/polynum.gw:1517
								}

//line polynum/polynum.gw:2219
							}

//line polynum/polynum.gw:2115
							if verbose != 0 {
								fmt.Fprintf(out, " -> ")
								printConfig(rowEnd + 1)
								fmt.Fprintf(out, "\n")
							}

//line polynum/polynum.gw:2221
							update(&conf[src], &conf[p], j)
						}
					} else if r > int(w) {
						if verbose != 0 {
							fmt.Fprintf(out, " -> 0\n")
						}
						update(&conf[src], nil, int(conf[src].hi)) // 다항체를 완성했다
					}

//line polynum/polynum.gw:1666
				}
			}
			src++ // 옛 |src| 노드는 이제 쓸모없다
		}

//line polynum/polynum.gw:1554
	}

//line polynum/polynum.gw:169

//line polynum/polynum.gw:1437
	fmt.Fprintf(out, "Altogether ")
	if hconfigs != 0 {
		fmt.Fprintf(out, "%d%09d", hconfigs, configs)
	} else {
		fmt.Fprintf(out, "%d", configs)
	}
	fmt.Fprintf(out, " viable configurations examined;\n")
	fmt.Fprintf(out, " %d slots needed (with %d holes) in position (%d,%d);\n",
		int(confSize)-minSpace, minHoles, spaceRow, spaceCol)
	fmt.Fprintf(out, " %d counters needed (with %d wasted) in position (%d,%d);\n",
		int(slaveSize)-minSspace, minSholes, slaveRow, slaveCol)
	fmt.Fprintf(out, " %d moves.\n", moves)

//line polynum/polynum.gw:170

//line polynum/polynum.gw:452
	if bufPtr != 0 {
		writeIt(bufPtr)
	}
	closeIt()

//line polynum/polynum.gw:171
	out.Flush()
	os.Exit(0)
}
