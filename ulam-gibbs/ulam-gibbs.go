//line ulam-gibbs/ulam-gibbs.gw:126
package main

import (
	"bufio"
	"fmt"
	"os"
	"time"
	"unsafe"
)

//line ulam-gibbs/ulam-gibbs.gw:104
const (
	showUsageStats       = 1    // 시간과 공간 쓰임을 알린다
	showCompressionStats = 2    // |isUlam| 부호화를 자세히 알린다
	showHistograms       = 4    // $\lambda$에 대한 울람 수와 헛수의 나머지를 알린다
	showGapStats         = 8    // 간격마다 히스토그램과 보기를 준다
	showRecordGaps       = 16   // 앞선 것을 모두 넘어선 간격을 알린다
	showRecordOutliers   = 32   // 앞선 것을 넘어선 바깥값을 알린다
	showOutlierDetails   = 64   // 바깥값을 넣고 뺄 때마다 알린다
	showRecordCutoffs    = 128  // 준바깥값의 잉여 한계를 알린다
	showOmittedInliers   = 256  // 준바깥값이 아닌 안값을 알린다
	showBruteWinners     = 512  // 무차별 탐색 뒤에 드문 경우를 알린다
	showInlierAnchors    = 1024 // 두 안값이 울람 수를 이룰 때 알린다
)

//line ulam-gibbs/ulam-gibbs.gw:738
const (
	loOut = 0 // 잉여가 작은 목록의 머리
	hiOut = 1 // 잉여가 큰 목록의 머리
)

//line ulam-gibbs/ulam-gibbs.gw:771
const (
	null   = 0 // 목록의 끝
	danger = 1 // 잘라 낸 목록의 끝
)

//line ulam-gibbs/ulam-gibbs.gw:899
const flag = 0x80000000 // |next| 밭에 잠시 얹는 표시

//line ulam-gibbs/ulam-gibbs.gw:1063
const (
	bincolors = 16  // 그림에 쓰는 색의 수
	binsize   = 128 // 잉여의 범위를 나눈 칸의 수
)

//line ulam-gibbs/ulam-gibbs.gw:265
type stat struct {
	n    uint64  // 표본의 수
	mean float32 // 경험적 평균
	max  int     // 경험적 최댓값
	ex   uint64  // |max|를 낳은 극단적인 보기
}

//line ulam-gibbs/ulam-gibbs.gw:722
type node struct {
	u    uint64 // 울람 수
	r    int32  // 그 잉여
	next int32  // |r|의 차례로 다음 노드를 가리킨다
}

//line ulam-gibbs/ulam-gibbs.gw:192
var (
	maxn                  uint64                                        // 셈하려는 울람 수의 개수
	vbose                                              = showUsageStats // 수다스러움의 정도
	lamp                                               = 120500181      // $\lambda$의 분자
	lamq                                               = 49315733       // $\lambda$의 분모
	spacing               uint64                       = 1000000        // 찍는 간격. $0$이면 마지막 것만 찍는다
	misses                uint64                                        // 여태 본 울람 헛수의 수
	biggestgap            = 1                                           // 여태 본 가장 큰 간격
	maxgap                = 2000                                        // 히스토그램을 모으는 가장 큰 간격
	outliers              = 1000000                                     // 기억할 바깥값과 준바깥값의 최대 수
	isize                 = 100000                                      // 두 색인을 합친 크기(언제나 짝수)
	thresh                = 100.0                                       // 준바깥값을 기억하는 문턱
	mems                  uint64                                        // mem 수
	bytes                 uint64                                        // 주요 자료 구조가 쓰는 메모리
	started               = time.Now()                                  // 프로그램이 뜬 때
	bitsPerCompressedByte = 18                                          // 채워 넣기 매개변수
	uncompressedBytes     = 18000                                       // 앞쪽의 |isUlam| 비트 이만큼은 채워 넣지 않는다
	windowSize            = 1000000                                     // 최근 울람 수를 이만큼 기억한다
	mpFile                *os.File                                      // 원하면 \MP\ 코드를 내놓을 파일
	mpName                string                                        // 그 이름
	out                   = bufio.NewWriter(os.Stdout)                  // 표준 출력
)

//line ulam-gibbs/ulam-gibbs.gw:601
var (
	isUlam, isUm         []byte      // 울람 수인지 가리는 주 배열
	curSl                uint64      // |isUm|의 앞쪽 이만큼 바이트는 제대로 채워졌다
	curSlot              uint64      // |bitsPerCompressedByte*curSl|
	curCode              uint32      // 다음에 압축할 |bitsPerCompressedByte|개의 비트
	code                 [256]uint32 // 압축한 바이트마다 펼친 ``뜻''
	invCode              []byte      // |code| 표의 역
	codePtr              = 1         // 여태 정한 부호의 수
	codeUse, codeExample [256]uint64 // |code|의 통계
)

//line ulam-gibbs/ulam-gibbs.gw:749
var (
	window   []uint64    // 최근 울람 수를 기억하는 고리 버퍼
	nw       int         // $n\mod|windowSize|$
	nmem     []node      // 탐색 목록의 노드들
	nodePtr  = 2         // 쓰고 있는 노드의 수
	inx      [2][]uint32 // 목록마다의 색인
	avail    int         // 쓸 수 있는 노드 더미의 머리
	insStats [2]stat     // 두 목록에 넣을 때의 통계
)

//line ulam-gibbs/ulam-gibbs.gw:1069
var (
	windowStats     stat                       // 창 고리를 돈 횟수
	yesBin, missBin [bincolors][binsize]uint64 // 히스토그램
	alpha           uint64                     // 첫째 첨자의 축척
	beta            int                        // 둘째 첨자의 축척
)

//line ulam-gibbs/ulam-gibbs.gw:1218
var (
	lampthresh                    float64   // |lamp*thresh|
	lowestOutlier, highestOutlier int       // 가장 멀리 나간 바깥값
	prevu                         uint64    // 가장 최근에 찾은 울람 수
	gapcount                      []uint64  // 간격마다 몇 번 나왔는지
	rbound, rbarbound             int       // 잉여에 대한 탐색 한계
	ubound                        uint64    // 잉여가 한계와 같을 때 값에 대한 탐색 한계
	anchorx                       int       // $u=u'+u''$인 하나뿐인 $u'$의 노드
	loRBound, hiRBound            int       // 자료를 잘라 낸 잉여
	prevmisses                    uint64    // 가장 최근에 알린 헛수의 수
	prevmems                      uint64    // 가장 최근에 알린 mem 수
	prevclock                     = started // 가장 최근에 알린 시각
	loOutStats, hiOutStats        stat      // 두 닻 고리의 통계
	ulamness                      int       // |u|가 울람 수인가
)

//line ulam-gibbs/ulam-gibbs.gw:1470
var (
	acc    [binsize]uint64 // 누적한 히스토그램 자료
	prev   [binsize]int    // 앞서 내놓은, 반올림한 히스토그램 자료
	factor float64         // \MP\ 출력에서 히스토그램 자료의 축척
)

//line ulam-gibbs/ulam-gibbs.gw:186
func sscan(s string, p any) int {
	n, _ := fmt.Sscan(s, p)
	return n - 1
}

//line ulam-gibbs/ulam-gibbs.gw:273
func recordStat(s *stat, datum int, u uint64) {
	if s.n == 0 {
		s.n, s.mean, s.max, s.ex = 1, float32(datum), datum, u
	} else {
		s.n++
		s.mean += (float32(datum) - s.mean) / float32(s.n)
		if datum > s.max {
			s.max, s.ex = datum, u
		}
	}
}

//line ulam-gibbs/ulam-gibbs.gw:644
func ulamq(x uint64) bool { // |x|가 울람 수인가
	if x >= curSlot {
		return curCode&(1<<(x-curSlot)) != 0
	}
	if x < uint64(uncompressedBytes) {
		return isUlam[x] != 0
	}
	q, r := x/uint64(bitsPerCompressedByte), x%uint64(bitsPerCompressedByte)
	mems++
	c := isUm[q]
//line ulam-gibbs/ulam-gibbs.gw:653
	mems++
	t := code[c]
//line ulam-gibbs/ulam-gibbs.gw:654
	return t&(1<<r) != 0
}

//line ulam-gibbs/ulam-gibbs.gw:744
func bar(r int) int {
	return lamp - r
}

//line ulam-gibbs/ulam-gibbs.gw:796
func ins(head int, u uint64, r int) bool {
	var j, x, y, z, count int
	if avail != 0 {
		mems++
		z = avail
		avail = int(nmem[avail].next) // 되살린 노드를 다시 쓴다
//line ulam-gibbs/ulam-gibbs.gw:800
	} else if nodePtr < 2+outliers {
		z = nodePtr
		nodePtr++
//line ulam-gibbs/ulam-gibbs.gw:802
	} else {
		fmt.Fprintf(os.Stderr, "어이쿠, 바깥값 자리가 넘친다(크기=%d)!\n", outliers)
		return false // 더 둘 자리가 없다
	}
	mems += 2
	nmem[z].u = u
	nmem[z].r = int32(r)
//line ulam-gibbs/ulam-gibbs.gw:807
	if vbose&showOutlierDetails != 0 {
		fmt.Fprintf(os.Stderr, " (%s %d 기억, %s=%d)\n",
			nearName(r), u, keyName(head), r)
	}

//line ulam-gibbs/ulam-gibbs.gw:828
	j = int(uint64(r) * uint64(isize) / uint64(lamp))
	mems++
	x = int(inx[head][j])
//line ulam-gibbs/ulam-gibbs.gw:830
	mems++
	y = int(nmem[x].next)
//line ulam-gibbs/ulam-gibbs.gw:831
	for count = 1; y > danger; count++ {
		mems++
		if int(nmem[y].r) > r {
			break
		}
		mems++
		x = y
		y = int(nmem[x].next)
//line ulam-gibbs/ulam-gibbs.gw:837
	}

//line ulam-gibbs/ulam-gibbs.gw:812
	mems += 2
	nmem[x].next = int32(z)
	nmem[z].next = int32(y)
//line ulam-gibbs/ulam-gibbs.gw:813
	for j++; j <= isize/2; j, count = j+1, count+1 {
		mems += 2
		if int(nmem[inx[head][j]].r) > r {
			break
		}
		mems++
		inx[head][j] = uint32(z)
//line ulam-gibbs/ulam-gibbs.gw:819
	}
	recordStat(&insStats[head], count, u)
	return true
}

//line ulam-gibbs/ulam-gibbs.gw:842
func nearName(r int) string {
	if r > lamp/3 {
		return "준바깥값"
	}
	return "바깥값"
}

func keyName(head int) string {
	if head == hiOut {
		return "rbar"
	}
	return "r"
}

//line ulam-gibbs/ulam-gibbs.gw:869
func forget(head int, u uint64, r int) {
	var j, x, y, count int

//line ulam-gibbs/ulam-gibbs.gw:828
	j = int(uint64(r) * uint64(isize) / uint64(lamp))
	mems++
	x = int(inx[head][j])
//line ulam-gibbs/ulam-gibbs.gw:830
	mems++
	y = int(nmem[x].next)
//line ulam-gibbs/ulam-gibbs.gw:831
	for count = 1; y > danger; count++ {
		mems++
		if int(nmem[y].r) > r {
			break
		}
		mems++
		x = y
		y = int(nmem[x].next)
//line ulam-gibbs/ulam-gibbs.gw:837
	}

//line ulam-gibbs/ulam-gibbs.gw:872
	mems++
	nmem[x].next = danger // 뒤따르는 것을 모두 잘라 낸다
//line ulam-gibbs/ulam-gibbs.gw:873
	if y > danger {
		for x = y; ; count++ {
			mems++
			if nmem[y].next <= danger {
				break
			}
			if vbose&showOutlierDetails != 0 { // 진단이라 mem을 치지 않는다
				fmt.Fprintf(os.Stderr, " (%s %d 잊음, %s=%d)\n",
					nearName(int(nmem[y].r)), nmem[y].u, keyName(head), nmem[y].r)
			}
			y = int(nmem[y].next)
		}
		mems++
		nmem[y].next = int32(avail)
		avail = x
//line ulam-gibbs/ulam-gibbs.gw:886
	}
	recordStat(&insStats[head], count, u)
}

//line ulam-gibbs/ulam-gibbs.gw:902
func sanity() {
	var h, j, nextj, x, y, r, lastr int
	var u, lastu uint64
	for h = loOut; h <= hiOut; h++ {
		lastr, lastu, j = 0, 0, 1
		for x = h; ; x = y {
			r, u, y = int(nmem[x].r), nmem[x].u, int(nmem[x].next)
			if r < lastr || (r == lastr && u < lastu) {
				fmt.Fprintf(os.Stderr, "이런, 순서가 어긋났다! (h=%d, r=%d, j=%d, x=%d)\n", h, r, j, x)
				return
			}
			nextj = int(uint64(r) * uint64(isize) / uint64(lamp))
			for ; j <= nextj; j++ {
				if uint32(nmem[inx[h][j]].next)&flag == 0 {
					fmt.Fprintf(os.Stderr, "이런, 색인이 잘못됐다! (h=%d, r=%d, j=%d, x=%d)\n", h, r, j, x)
					return
				}
			}
			nmem[x].next = int32(uint32(y) + flag)
			if y <= danger {
				break
			}
			lastr, lastu = r, u
		}
		for x = h; ; x = y {
			y = int(int32(uint32(nmem[x].next) - flag))
			nmem[x].next = int32(y)
			if y <= danger {
				break
			}
		}
	}
}

//line ulam-gibbs/ulam-gibbs.gw:1051
func ulamName(hit bool) string {
	if hit {
		return "울람 수"
	}
	return "울람 헛수"
}

//line ulam-gibbs/ulam-gibbs.gw:1405
func dumpStats(s stat) {
	fmt.Fprintf(os.Stderr, "n %d, 평균 %.6g, 최대 %d (%d)\n",
		s.n, float64(s.mean), s.max, s.ex)
}

//line ulam-gibbs/ulam-gibbs.gw:141
func main() {
	var i, j, k, r, rp, t, x, count int
	var n, u, up uint64
	var hits bool
	var g float64

//line ulam-gibbs/ulam-gibbs.gw:162
	if len(os.Args) == 1 {
		k = 1
	} else {
		k = sscan(os.Args[len(os.Args)-1], &maxn) // $N$을 읽는다
		for j = len(os.Args) - 2; j > 0; j-- {
			a := os.Args[j]
			var c byte
			if a != "" {
				c = a[0]
			}
			switch c {

//line ulam-gibbs/ulam-gibbs.gw:216
			case 'v':
				k |= sscan(a[1:], &vbose)
			case 'p':
				k |= sscan(a[1:], &lamp)
			case 'q':
				k |= sscan(a[1:], &lamq)
			case 'm':
				k |= sscan(a[1:], &spacing)
			case 'g':
				k |= sscan(a[1:], &maxgap)
			case 'o':
				k |= sscan(a[1:], &outliers)
			case 'i':
				k |= sscan(a[1:], &isize)
				isize = (isize + 1) &^ 1 // |isize|를 가장 가까운 짝수로 올린다
			case 'T':
				k |= sscan(a[1:], &thresh)
			case 'b':
				k |= sscan(a[1:], &bitsPerCompressedByte)
			case 'B':
				k |= sscan(a[1:], &uncompressedBytes)
			case 'w':
				k |= sscan(a[1:], &windowSize)
			case 'M':
				mpName = a[1:]
				f, err := os.Create(mpName)
				if mpFile = f; err != nil {
					mpFile = nil
					fmt.Fprintf(os.Stderr, "미안하지만 파일 %s에 쓸 수 없다!\n", mpName)
				}

//line ulam-gibbs/ulam-gibbs.gw:174
			default:
				k = 1 // 알 수 없는 옵션
			}
		}
	}

//line ulam-gibbs/ulam-gibbs.gw:252
	if k != 0 || maxn == 0 || uncompressedBytes < 3 ||
		bitsPerCompressedByte <= 0 || bitsPerCompressedByte > 32 ||
		uncompressedBytes%bitsPerCompressedByte != 0 ||
		lamq <= 0 || lamp >= 1<<32 || (lamp-1)/lamq != 2 || windowSize < 3 ||
		maxgap < 0 || outliers < 0 || isize < 0 {
		fmt.Fprintf(os.Stderr, "쓰는 법: %s [v<n>] [p<n>] [q<n>] [m<n>] [g<n>] [o<n>] [i<n>]"+
			" [T<f>] [b<n>] [B<n>] [w<n>] [Mfoo.mp] N\n", os.Args[0])
		os.Exit(1)
	}

//line ulam-gibbs/ulam-gibbs.gw:147

//line ulam-gibbs/ulam-gibbs.gw:625
	isUlam = make([]byte, uncompressedBytes)
	bytes += uint64(uncompressedBytes) * uint64(unsafe.Sizeof(isUlam[0]))
	u = (14*maxn-1)/uint64(bitsPerCompressedByte) + 1
	isUm = make([]byte, u)
	bytes += u * uint64(unsafe.Sizeof(isUm[0]))
	invCode = make([]byte, 1<<bitsPerCompressedByte)
	bytes += (1 << bitsPerCompressedByte) * uint64(unsafe.Sizeof(invCode[0]))
	bytes += uint64(unsafe.Sizeof(code)) // 미리 잡아 둔 |code| 표

//line ulam-gibbs/ulam-gibbs.gw:701
	window = make([]uint64, windowSize)
	bytes += uint64(windowSize) * uint64(unsafe.Sizeof(window[0]))

//line ulam-gibbs/ulam-gibbs.gw:760
	nmem = make([]node, 2+outliers)
	bytes += uint64(2+outliers) * uint64(unsafe.Sizeof(node{}))
	inx[0] = make([]uint32, isize/2+1)
	inx[1] = make([]uint32, isize/2+1)
	bytes += uint64(isize+2) * uint64(unsafe.Sizeof(inx[0][0]))

//line ulam-gibbs/ulam-gibbs.gw:1239
	gapcount = make([]uint64, maxgap+2)
	bytes += uint64(maxgap+2) * uint64(unsafe.Sizeof(gapcount[0]))

//line ulam-gibbs/ulam-gibbs.gw:148

//line ulam-gibbs/ulam-gibbs.gw:637
	mems += 3
	isUlam[0] = 0
	isUlam[1], isUlam[2] = 1, 1
//line ulam-gibbs/ulam-gibbs.gw:638
	curSlot = uint64(uncompressedBytes)
	curSl = curSlot / uint64(bitsPerCompressedByte)

//line ulam-gibbs/ulam-gibbs.gw:777
	mems += 2
	nmem[loOut].next = null
	nmem[loOut].r = 0
//line ulam-gibbs/ulam-gibbs.gw:778
	mems += 2
	nmem[hiOut].next = null
	nmem[hiOut].r = 0
//line ulam-gibbs/ulam-gibbs.gw:779
	for i = 0; i <= isize/2; i++ {
		mems += 2
		inx[0][i] = loOut
		inx[1][i] = hiOut
//line ulam-gibbs/ulam-gibbs.gw:781
	}
	avail = 0

//line ulam-gibbs/ulam-gibbs.gw:943
	mems += 2
	window[1] = 1
	window[2] = 2
//line ulam-gibbs/ulam-gibbs.gw:944
	n, nw, misses = 2, 2, 2
	if !ins(loOut, 1, lamq) || !ins(hiOut, 2, bar(2*lamq)) {
		goto finishUp
	}
	if spacing == 1 {
		fmt.Fprintf(out, "U1=1\n")
	}
	if spacing == 1 || spacing == 2 {
		fmt.Fprintf(out, "U2=2\n")
	}

//line ulam-gibbs/ulam-gibbs.gw:1077
	alpha, beta = (maxn-1)/bincolors+1, (lamp-1)/binsize+1
	yesBin[0/alpha][lamq/beta], missBin[0/alpha][lamq/beta] = 1, 1
	yesBin[1/alpha][(2*lamq)/beta], missBin[1/alpha][(2*lamq)/beta] = 1, 1

//line ulam-gibbs/ulam-gibbs.gw:1245
	lampthresh = float64(lamp) * thresh
	lowestOutlier, loRBound, hiRBound = lamp, lamp, lamp
	highestOutlier = 2 * lamq
	gapcount[1] = 1
	prevu = 2

//line ulam-gibbs/ulam-gibbs.gw:149
	for u = 3; n < maxn; u++ {

//line ulam-gibbs/ulam-gibbs.gw:1012
		r = int(u % uint64(lamp))
		r = int(uint64(lamq) * uint64(r) % uint64(lamp))

//line ulam-gibbs/ulam-gibbs.gw:991
		hits = false // $u=u'+u''$의 풀이를 찾았는가
		if r <= lamp>>2 || bar(r) <= lamp>>2 {

//line ulam-gibbs/ulam-gibbs.gw:1021
			x = nw
			mems++
			up = window[x]
//line ulam-gibbs/ulam-gibbs.gw:1023
			for count = 1; up > u>>1; {
				if ulamq(u - up) { // $u=u'+u''$의 새 풀이를 찾았다
					if hits { // |u|를 나타내는 길이 하나가 아니다
						recordStat(&windowStats, count, u)
						goto notUlam
					}
					hits = true
				}
				if count++; count > windowSize {
					fmt.Fprintf(os.Stderr, "어이쿠, 창이 넘친다(크기=%d)!\n", windowSize)
					goto finishUp
				}
				if x != 0 {
					x--
				} else {
					x = windowSize - 1
				}
				mems++
				up = window[x]
//line ulam-gibbs/ulam-gibbs.gw:1041
			}
			recordStat(&windowStats, count, u)
			if vbose&showBruteWinners != 0 {
				fmt.Fprintf(os.Stderr, " (무차별 탐색 단계에서 %d → %s)\n", u, ulamName(hits))
			}
			if hits {
				goto ulamYes
			}

//line ulam-gibbs/ulam-gibbs.gw:994
		} else {

//line ulam-gibbs/ulam-gibbs.gw:1277
			rbound, ubound = r>>1, (u-1)>>1
			mems++
			x = int(nmem[loOut].next)
//line ulam-gibbs/ulam-gibbs.gw:1279
			for count = 1; ; count++ {
				if x <= danger {
					break
				}
				mems += 2
				rp = int(nmem[x].r)
				up = nmem[x].u
//line ulam-gibbs/ulam-gibbs.gw:1284
				if rp >= rbound && (rp > rbound || (rp+rp == r && up > ubound)) {
					break
				}
				mems++
				up = nmem[x].u
//line ulam-gibbs/ulam-gibbs.gw:1288
				if ulamq(u - up) { // $u=u'+u''$의 새 풀이를 찾았다
					if hits {
						recordStat(&loOutStats, count, u)
						goto notUlam
					}
					hits, anchorx = true, x
				}
				mems++
				x = int(nmem[x].next)
//line ulam-gibbs/ulam-gibbs.gw:1296
			}
			recordStat(&loOutStats, count, u)
			if x == danger {
				fmt.Fprintf(os.Stderr, "미안하지만 T 문턱이 너무 낮다!\n")
				fmt.Fprintf(os.Stderr, " (r=%d,u=%d,loRBound=%d)\n", r, u, loRBound)
				goto finishUp
			}

//line ulam-gibbs/ulam-gibbs.gw:1307
			rbarbound = bar(r) >> 1
			mems++
			x = int(nmem[hiOut].next)
//line ulam-gibbs/ulam-gibbs.gw:1309
			for count = 1; ; count++ {
				if x <= danger {
					break
				}
				mems += 2
				rp = int(nmem[x].r)
				up = nmem[x].u
//line ulam-gibbs/ulam-gibbs.gw:1314
				if rp >= rbarbound && (rp > rbarbound || (rp+rp == bar(r) && up > ubound)) {
					break
				}
				if ulamq(u - up) { // $u=u'+u''$의 새 풀이를 찾았다
					if hits {
						recordStat(&hiOutStats, count, u)
						goto notUlam
					}
					hits, anchorx = true, x
				}
				mems++
				x = int(nmem[x].next)
//line ulam-gibbs/ulam-gibbs.gw:1325
			}
			recordStat(&hiOutStats, count, u)
			if x == danger {
				fmt.Fprintf(os.Stderr, "미안하지만 T 문턱이 너무 낮다!\n")
				fmt.Fprintf(os.Stderr, " (rbar=%d,u=%d,hiRBound=%d)\n", bar(r), u, hiRBound)
				goto finishUp
			}

//line ulam-gibbs/ulam-gibbs.gw:1260
			if hits {
				if int(nmem[anchorx].r) > lamp/3 && vbose&showInlierAnchors != 0 {
					fmt.Fprintf(os.Stderr, " (안값 닻 U%d=%d+%d)\n",
						n, nmem[anchorx].u, u-nmem[anchorx].u)
				}
				goto ulamYes
			}

//line ulam-gibbs/ulam-gibbs.gw:996
		}
		misses++
		missBin[n/alpha][r/beta]++
	notUlam:
		ulamness = 0
		goto finish
	ulamYes:
		yesBin[n/alpha][r/beta]++

//line ulam-gibbs/ulam-gibbs.gw:1087
		n++
		nw++
//line ulam-gibbs/ulam-gibbs.gw:1088
		if nw == windowSize {
			nw = 0
		}

//line ulam-gibbs/ulam-gibbs.gw:707
		mems++
		window[nw] = u

//line ulam-gibbs/ulam-gibbs.gw:1096
		if r <= lamp/3 {

//line ulam-gibbs/ulam-gibbs.gw:1107
			if r <= lowestOutlier {
				lowestOutlier = r
				if vbose&showRecordOutliers != 0 {
					fmt.Fprintf(os.Stderr, " (가장 낮은 바깥값 r=%d, u=%d)\n", r, u)
				}
			}
			if !ins(loOut, u, r) {
				goto finishUp
			}

//line ulam-gibbs/ulam-gibbs.gw:1098
		} else if r <= lamp/2 {

//line ulam-gibbs/ulam-gibbs.gw:1144
			g = lampthresh / float64(3*r-lamp)
			if float64(u) >= g*g { // 가깝지 {\it 않으니\/} 버린다
				if vbose&showOmittedInliers != 0 {
					fmt.Fprintf(os.Stderr, " (빠뜨림 r=%d, u=%d, g=%.6g)\n", r, u, g*g/float64(u))
				}
				if r < loRBound {
					loRBound = r
					if vbose&showRecordCutoffs != 0 {
						fmt.Fprintf(os.Stderr, " (가장 낮게 잘라 냄 r=%d, u=%d, g=%.6g)\n",
							r, u, g*g/float64(u))
					}
					forget(loOut, u, r)
				}
			} else if r < loRBound && !ins(loOut, u, r) {
				goto finishUp
			}

//line ulam-gibbs/ulam-gibbs.gw:1100
		} else if bar(r) <= lamp/3 {

//line ulam-gibbs/ulam-gibbs.gw:1118
			if r >= highestOutlier {
				highestOutlier = r
				if vbose&showRecordOutliers != 0 {
					fmt.Fprintf(os.Stderr, " (가장 높은 바깥값 r=%d, u=%d)\n", r, u)
				}
			}
			if !ins(hiOut, u, bar(r)) {
				goto finishUp
			}

//line ulam-gibbs/ulam-gibbs.gw:1102
		} else {

//line ulam-gibbs/ulam-gibbs.gw:1162
			g = lampthresh / float64(3*bar(r)-lamp)
			if float64(u) >= g*g { // 가깝지 {\it 않으니\/} 버린다
				if vbose&showOmittedInliers != 0 {
					fmt.Fprintf(os.Stderr, " (빠뜨림 rbar=%d, u=%d, g=%.6g)\n",
						bar(r), u, g*g/float64(u))
				}
				if bar(r) < hiRBound {
					hiRBound = bar(r)
					if vbose&showRecordCutoffs != 0 {
						fmt.Fprintf(os.Stderr, " (가장 높게 잘라 냄 rbar=%d, u=%d, g=%.6g)\n",
							bar(r), u, g*g/float64(u))
					}
					forget(hiOut, u, bar(r))
				}
			} else if bar(r) < hiRBound && !ins(hiOut, u, bar(r)) {
				goto finishUp
			}

//line ulam-gibbs/ulam-gibbs.gw:1104
		}

//line ulam-gibbs/ulam-gibbs.gw:1183
		j = int(u - prevu)
		if j > maxgap {
			gapcount[maxgap+1]++
		} else {
			gapcount[j]++
		}
		if j >= biggestgap {
			biggestgap = j
			if vbose&showRecordGaps != 0 {
				fmt.Fprintf(os.Stderr, " (간격 %d = U%d-U%d, U%d=%d)\n", j, n, n-1, n-1, prevu)
			}
		}
		prevu = u

//line ulam-gibbs/ulam-gibbs.gw:1205
		if spacing != 0 && n%spacing == 0 {
			now := time.Now()
			fmt.Fprintf(out, "U%d=%d\n", n, u)
			if vbose&showUsageStats != 0 {
				fmt.Fprintf(os.Stderr, " (헛수 %d개, mem %d개, %.2f초)\n",
					misses-prevmisses, mems-prevmems, now.Sub(prevclock).Seconds())
			}
			prevmisses, prevmems, prevclock = misses, mems, now
		}

//line ulam-gibbs/ulam-gibbs.gw:1005
		ulamness = 1
	finish:

//line ulam-gibbs/ulam-gibbs.gw:660
		if u < curSlot {
			mems++
			isUlam[u] = byte(ulamness)
//line ulam-gibbs/ulam-gibbs.gw:662
		} else if u == curSlot+uint64(bitsPerCompressedByte) {

//line ulam-gibbs/ulam-gibbs.gw:671
			mems++
			t = int(invCode[curCode])
//line ulam-gibbs/ulam-gibbs.gw:672
			if t == 0 {
				if curCode != 0 {

//line ulam-gibbs/ulam-gibbs.gw:685
					if codePtr == 256 {
						fmt.Fprintf(os.Stderr, "이런, 부호가 256개로는 모자란다! b를 줄여야 한다.\n")
						goto finishUp
					}
					mems++
					t = codePtr
					invCode[curCode] = byte(codePtr)
//line ulam-gibbs/ulam-gibbs.gw:690
					codeExample[codePtr] = curSlot // mem을 치지 않는다
					mems++
					code[codePtr] = curCode
					codePtr++

//line ulam-gibbs/ulam-gibbs.gw:675
				} else if codeExample[0] == 0 {
					codeExample[0] = curSlot
				}
			}
			mems++
			isUm[curSl] = byte(t)
//line ulam-gibbs/ulam-gibbs.gw:680
			codeUse[t]++ // 진단용 통계라 mem을 치지 않는다
			curSl++
			curSlot += uint64(bitsPerCompressedByte)
//line ulam-gibbs/ulam-gibbs.gw:682
			curCode = uint32(ulamness)

//line ulam-gibbs/ulam-gibbs.gw:664
		} else if ulamness != 0 {
			curCode += 1 << (u - curSlot)
		}

//line ulam-gibbs/ulam-gibbs.gw:151
	}
	if mpFile != nil {

//line ulam-gibbs/ulam-gibbs.gw:1434
		fmt.Fprintf(mpFile, "%% ulam-gibbs가 N=%d로 만들었다\n", maxn)

//line ulam-gibbs/ulam-gibbs.gw:1477
		fmt.Fprintf(mpFile, "newinternal n; numeric a[];\n\n")
		fmt.Fprintf(mpFile, "def init =\n  draw (1,0)--(%d,0);\n", binsize)
		fmt.Fprintf(mpFile, "  for j=1 upto %d: a[j]:=0; endfor\n", binsize)
		fmt.Fprintf(mpFile, "  pickup pencircle;\nenddef;\n\n")
		fmt.Fprintf(mpFile, "def doit(text j) text l =\n")
		fmt.Fprintf(mpFile, "  drawoptions(withcolor j/%d[green,red]);\n", bincolors)
		fmt.Fprintf(mpFile, "  n:=1;\n")
		fmt.Fprintf(mpFile, "  for t=l:\n")
		fmt.Fprintf(mpFile, "   if t>0: draw (n,a[n])--(n,a[n]+t); a[n]:=a[n]+t; fi\n")
		fmt.Fprintf(mpFile, "   n:=n+1;\n")
		fmt.Fprintf(mpFile, "  endfor\nenddef;\n")

//line ulam-gibbs/ulam-gibbs.gw:1436
		factor = float64(binsize*binsize) / (9 * float64(maxn))
		for f, bins := range [2]*[bincolors][binsize]uint64{&yesBin, &missBin} {
			fmt.Fprintf(mpFile, "\nbeginfig(%d) init; %% %s의 분포\n", 1-f, ulamName(f == 0))
			for j = 0; j < binsize; j++ {
				acc[j], prev[j] = 0, 0
			}
			for i = bincolors - 1; i >= 0; i-- {

//line ulam-gibbs/ulam-gibbs.gw:1455
				fmt.Fprintf(mpFile, "doit(%d)\n  ", i)
				for j = 0; j < binsize; j++ {
					acc[j] += bins[i][j]
					t = int(float64(factor*float64(acc[j])) + 0.5)
					sep := ","
					if j+1 == binsize {
						sep = ";\n"
					} else if j&0xf == 0xf {
						sep = ",\n  "
					}
					fmt.Fprintf(mpFile, "%d%s", t-prev[j], sep)
					prev[j] = t
				}

//line ulam-gibbs/ulam-gibbs.gw:1444
			}
			fmt.Fprintf(mpFile, "endfig;\n")
		}
		fmt.Fprintf(mpFile, "\nbye.\n")
		mpFile.Close()
		fmt.Fprintf(os.Stderr, "METAPOST 코드를 파일 %s에 썼다.\n", mpName)

//line ulam-gibbs/ulam-gibbs.gw:154
	}
finishUp:

//line ulam-gibbs/ulam-gibbs.gw:1338
	if n == maxn && !(spacing != 0 && n%spacing == 0) {
		fmt.Fprintf(out, "U%d=%d\n", n, u-1) // 마지막 답을 아직 찍지 않았으면 찍는다
	}
	if n < maxn {
		fmt.Fprintf(os.Stderr, "울람 수 %d개와 ", n)
	}
	fmt.Fprintf(os.Stderr, "%d 미만인 울람 헛수 %d개를 찾았다.\n", u, misses)
	if vbose&showGapStats != 0 {

//line ulam-gibbs/ulam-gibbs.gw:1360
		fmt.Fprintf(os.Stderr, "****** U%d까지의 간격 통계 ******\n", n)
		for j = 1; j <= maxgap; j++ {
			if gapcount[j] != 0 {
				fmt.Fprintf(os.Stderr, "%5d:%14d\n", j, gapcount[j])
			}
		}
		if gapcount[maxgap+1] != 0 {
			fmt.Fprintf(os.Stderr, ">%4d:%14d\n", maxgap, gapcount[maxgap+1])
		}

//line ulam-gibbs/ulam-gibbs.gw:1347
	}
	if vbose&showHistograms != 0 {

//line ulam-gibbs/ulam-gibbs.gw:1374
		fmt.Fprintf(os.Stderr, "****** U%d까지의 히스토그램 ******\n", n)
		for f, bins := range [2]*[bincolors][binsize]uint64{&yesBin, &missBin} {
			fmt.Fprintf(os.Stderr, " %s:\n", ulamName(f == 0))
			for j = 0; j < binsize; j++ {
				var tot uint64
				for i = 0; i < bincolors; i++ {
					tot += bins[i][j]
				}
				if tot != 0 {
					fmt.Fprintf(os.Stderr, "%4d/%d:%14d\n", j, binsize, tot)
				}
			}
		}

//line ulam-gibbs/ulam-gibbs.gw:1350
	}
	if vbose&showCompressionStats != 0 {

//line ulam-gibbs/ulam-gibbs.gw:1389
		fmt.Fprintf(os.Stderr, "****** 압축 요약: ******\n")
		j = 1
		if codeUse[0] != 0 {
			j = 0
		}
		for ; j < codePtr; j++ {
			fmt.Fprintf(os.Stderr, " %02x ", j)
			for k = bitsPerCompressedByte - 1; k >= 0; k-- {
				fmt.Fprintf(os.Stderr, "%d", code[j]>>k&1)
			}
			fmt.Fprintf(os.Stderr, "%14d%14d\n", codeUse[j], codeExample[j])
		}

//line ulam-gibbs/ulam-gibbs.gw:1353
	}
	if vbose&showUsageStats != 0 {

//line ulam-gibbs/ulam-gibbs.gw:1411
		fmt.Fprintf(os.Stderr, "\n무차별 탐색 고리 통계: ")
		dumpStats(windowStats)
		fmt.Fprintf(os.Stderr, "낮은 바깥값 넣기 통계: ")
		dumpStats(insStats[loOut])
		fmt.Fprintf(os.Stderr, "낮은 바깥값 고리 통계: ")
		dumpStats(loOutStats)
		fmt.Fprintf(os.Stderr, "높은 바깥값 넣기 통계: ")
		dumpStats(insStats[hiOut])
		fmt.Fprintf(os.Stderr, "높은 바깥값 고리 통계: ")
		dumpStats(hiOutStats)
		fmt.Fprintf(os.Stderr, "바깥값 목록이 칸 %d개를 썼다.\n", nodePtr-2)
		fmt.Fprintf(os.Stderr, "모두 %d바이트, mem %d개, %.2f초.\n",
			bytes, mems, time.Since(started).Seconds())

//line ulam-gibbs/ulam-gibbs.gw:1356
	}
	out.Flush()

//line ulam-gibbs/ulam-gibbs.gw:157
}
