//line back-skeleton/back-skeleton.gw:76
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

const (
	maxdigs = 22 // 다루는 가장 긴 수의 자릿수 더하기 2
	maxdim  = 8  // 패턴의 최대 크기
	maxm    = 8  // |m|은 이보다 작아야 한다
)

//line back-skeleton/back-skeleton.gw:213
type bignum [maxdigs]int

//line back-skeleton/back-skeleton.gw:124
var (
	m          int                  // 곱하는 수의 0 아닌 자릿수 개수
	z          int                  // 곱하는 수의 0 개수의 최댓값
	vbose      int                  // 얼마나 수다스럽게 굴 것인가
	buf        string               // 패턴을 읽을 때 쓰는 버퍼
	rawpat     [maxdim][maxdim]bool // 날 패턴의 화소
	last       [maxdim]int          // 가장 오른쪽 별표의 위치
	count      int                  // 지금까지 찾은 해의 수
	nodes      uint64               // 되짚어 찾기 나무의 크기의 10배
	unresolved int                  // 풀리지 않고 남은 경우의 수
	mems       uint64               // 메모리 접근 수
	out        = bufio.NewWriter(os.Stdout)

//line back-skeleton/back-skeleton.gw:136
)

//line back-skeleton/back-skeleton.gw:286
var cnst [82]bignum

//line back-skeleton/back-skeleton.gw:352
const slack = 0 // 더 어려운 퍼즐을 위해 패턴을 왼쪽으로 옮기는 양

//line back-skeleton/back-skeleton.gw:411
var (
	off    [maxm]int    // 부분곱의 오른쪽 빈칸 수
	constr [maxm]bignum // 십진수로 바꾼 제약 패턴
	id     [maxm]int    // 제약의 동치류 번호
	ids    int          // 동치류가 몇 개인가
)

//line back-skeleton/back-skeleton.gw:573
var (
	ja       [maxdigs][10]bignum // 곱해지는 수의 배수들
	stamp    [maxdigs][10]uint64 // 그것들을 계산한 때
	choice   [maxm][10]int       // 쓸 수 있는 곱하는 수의 순위
	where    [maxm][10]int       // 순열 |choice[k]|의 역
	csize    [maxdigs][maxm]int  // 지금의 살아 있는 정도
	stack    [maxm]int           // 하나로만 만족되게 된 제약들
	stackptr int                 // 스택 |stack|의 지금 크기
	a        [maxdigs]int        // 곱해지는 수
	total    bignum              // 해인지 따질 때 쓰는 총합
)

//line back-skeleton/back-skeleton.gw:642
const thresh = 25

//line back-skeleton/back-skeleton.gw:889
const showUnresolved = false

//line back-skeleton/back-skeleton.gw:1041
var (
	acc    [maxm][maxdigs]int // 부분합
	g      [maxm]int          // 안쪽 반복문의 첨자
	shadow [maxm]int          // 해가 나온 비트들
)

//line back-skeleton/back-skeleton.gw:221
func bcopy(a, b *bignum) { // $a=b$
	lb := b[0]
	mems++
	for i := 0; i <= lb; i++ {
		mems += 2
		a[i] = b[i]
//line back-skeleton/back-skeleton.gw:226
	}
}

//line back-skeleton/back-skeleton.gw:236
func add(a, b, c *bignum, p int) { // $a=b+10^p c$
	lb, lc := b[0], c[0]
	mems += 2
	if lc == 0 {
		bcopy(a, b)
		return
	}
	i := 1
	for ; i <= p && i <= lb; i++ {
		mems += 2
		a[i] = b[i]
//line back-skeleton/back-skeleton.gw:246
	}
	for k := 0; i <= lb || i <= lc+p || k != 0; i++ {
		d := k
		if i <= lb {
			mems++
			d += b[i]
//line back-skeleton/back-skeleton.gw:251
		}
		if i <= lc+p && i > p {
			mems++
			d += c[i-p]
//line back-skeleton/back-skeleton.gw:254
		}
		if d >= 10 {
			k, d = 1, d-10
		} else {
			k = 0
		}
		mems++
		a[i] = d
//line back-skeleton/back-skeleton.gw:261
	}
	mems++
	a[0] = i - 1
//line back-skeleton/back-skeleton.gw:263
	if i >= maxdigs {
		out.Flush()
		fmt.Fprintf(os.Stderr, "정수가 넘쳤다. %d자리보다 길다!\n", maxdigs-1)
		os.Exit(-666)
	}
	if a[a[0]] == 0 {
		fmt.Fprintf(os.Stderr, "왜?\n")
	}
}

//line back-skeleton/back-skeleton.gw:95
func main() {
	var d, i, ii, imax, j, k, kk, l, lc, lj, n, t, tt, x, pos, maxl int
	var printed bool // 지금 곱해지는 수로 된 해를 이미 찍었나?

//line back-skeleton/back-skeleton.gw:142
	var err1, err2 error
	if len(os.Args) >= 3 {
		m, err1 = strconv.Atoi(os.Args[1])
		z, err2 = strconv.Atoi(os.Args[2])
	}
	if len(os.Args) < 3 || err1 != nil || err2 != nil {
		fmt.Fprintf(os.Stderr,
			"사용법: %s m z [자세히] [더자세히] < foo.dots\n", os.Args[0])
		os.Exit(-1)
	}
	if m < 2 || m >= maxm {
		fmt.Fprintf(os.Stderr, "m은 2와 %d 사이여야 한다. %d는 안 된다!\n",
			maxm-1, m)
		os.Exit(-2)
	}
	if m+z > maxdigs-2 {
		fmt.Fprintf(os.Stderr, "m+z는 %d 이하여야 한다. %d는 안 된다!\n",
			maxdigs-2, m+z)
		os.Exit(-3)
	}
	vbose = len(os.Args) - 3

//line back-skeleton/back-skeleton.gw:99

//line back-skeleton/back-skeleton.gw:172
	in := bufio.NewScanner(os.Stdin)
	for n, k = 0, 0; in.Scan(); n++ {
		if n >= maxdim {
			fmt.Fprintf(os.Stderr, "다시 컴파일하라. 입력은 %d줄까지만 받는다!\n",
				maxdim)
			os.Exit(-3)
		}

//line back-skeleton/back-skeleton.gw:195
		buf = in.Text()
		for j = 0; j < len(buf); j++ {
			if buf[j] == '*' {
				if j >= maxdim {
					fmt.Fprintf(os.Stderr, "다시 컴파일하라. 한 행에는 %d칸까지만 받는다!\n",
						maxdim)
					os.Exit(-5)
				}
				mems += 2
				rawpat[n][j] = true
				k++
				last[n] = j + 1
//line back-skeleton/back-skeleton.gw:204
			}
		}

//line back-skeleton/back-skeleton.gw:180
	}
	if err := in.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "패턴을 읽다가 탈이 났다: %v\n", err)
		os.Exit(-4)
	}
	fmt.Fprintf(os.Stderr, "좋다, 행이 %d개이고 별표가 %d개인 패턴을 받았다.\n",
		n, k)
	if m < n-1 {
		fmt.Fprintf(os.Stderr,
			"그러면 곱하는 수의 자릿수가 %d개는 있어야 한다. %d개로는 안 된다!\n",
			n-1, m)
		os.Exit(-2)
	}

//line back-skeleton/back-skeleton.gw:100

//line back-skeleton/back-skeleton.gw:277
	mems++
	cnst[0][0] = 0
//line back-skeleton/back-skeleton.gw:278
	for k = 1; k < 10; k++ {
		mems += 2
		cnst[k][0], cnst[k][1] = 1, k
//line back-skeleton/back-skeleton.gw:280
	}
	for ; k <= 81; k++ {
		mems += 3
		cnst[k][0], cnst[k][2], cnst[k][1] = 2, k/10, k%10
//line back-skeleton/back-skeleton.gw:283
	}

//line back-skeleton/back-skeleton.gw:101

//line back-skeleton/back-skeleton.gw:309
	for i = 0; i < m; i++ {
		mems++
		off[i] = i
//line back-skeleton/back-skeleton.gw:311
	}

//line back-skeleton/back-skeleton.gw:102
	for {

//line back-skeleton/back-skeleton.gw:343
		for i, pos = 0, 0; i < n; i++ {
			mems += 2
			if off[m+1-n+i]+last[i] > pos {
				pos = off[m+1-n+i] + last[i]
			}
		}
		pos += slack - 1

//line back-skeleton/back-skeleton.gw:358
		for k, ids = 0, 0; k <= m; k++ {
			mems++
			i = k - (m + 1 - n)
			constr[k][0] = 0
//line back-skeleton/back-skeleton.gw:360
			if i >= 0 {

//line back-skeleton/back-skeleton.gw:377
				mems += 2
				for j = pos - off[k] - last[i] + 1; j >= 0; j-- {
					mems++
					constr[k][j] = 0
//line back-skeleton/back-skeleton.gw:380
				}
				mems++
				for j = last[i] - 1; j >= 0; j-- {
					mems++
					if rawpat[i][j] {
						mems += 3
						constr[k][pos-off[k]-j+1] = 1
//line back-skeleton/back-skeleton.gw:386
						constr[k][0] = pos - off[k] - j + 1
					} else {
						mems += 2
						constr[k][pos-off[k]-j+1] = 0
//line back-skeleton/back-skeleton.gw:389
					}
				}

//line back-skeleton/back-skeleton.gw:362
			}
			for j = k - 1; j >= 0; j-- {

//line back-skeleton/back-skeleton.gw:397
				mems += 4
				if constr[j][0] == constr[k][0] {
					for i = 1; i <= constr[j][0]; i++ {
						mems += 2
						if constr[j][i] != constr[k][i] {
							break
						}
					}
					if i > constr[j][0] {
						break
					}
				}

//line back-skeleton/back-skeleton.gw:365
			}
			if j >= 0 {
				mems += 2
				id[k] = id[j]
//line back-skeleton/back-skeleton.gw:368
			} else {
				mems++
				id[k] = ids
				ids++
//line back-skeleton/back-skeleton.gw:370
			}
		}

//line back-skeleton/back-skeleton.gw:421
		if vbose > 0 {
			fmt.Fprintf(os.Stderr, "어긋남")
			for k = 0; k <= m; k++ {
				fmt.Fprintf(os.Stderr, " %d", off[k])
			}
			fmt.Fprintf(os.Stderr, "에 대한 제약:")
			for k = 0; k <= m; k++ {
				fmt.Fprintf(os.Stderr, " ")

//line back-skeleton/back-skeleton.gw:437
				if constr[k][0] == 0 {
					fmt.Fprintf(os.Stderr, "0")
				} else {
					for i = constr[k][0]; i > 0; i-- {
						fmt.Fprintf(os.Stderr, "%d", constr[k][i])
					}
				}

//line back-skeleton/back-skeleton.gw:430
			}
			fmt.Fprintf(os.Stderr, ".\n")
		}

//line back-skeleton/back-skeleton.gw:104
		for d = 0; d < 10; d++ {
			if vbose > 0 {
				fmt.Fprintf(os.Stderr, " *=%d:\n", d)
			}

//line back-skeleton/back-skeleton.gw:505
			mems++
			maxl = maxdigs - 2 - off[m-1]
//line back-skeleton/back-skeleton.gw:506
			l, printed = 0, false

//line back-skeleton/back-skeleton.gw:589
			if d == 0 && off[m-1] >= m {
				goto b5 // |d=0|이면 곱하는 수에 0을 막는다
			}
			for i, j = 0, 1; j < 10; j++ {
				if j != d {
					for k = 0; k < m; k++ {
						mems += 2
						choice[k][i] = j
						where[k][j] = i
//line back-skeleton/back-skeleton.gw:596
					}
					i++
				}
			}
			for k = 0; k < m; k++ {
				mems += 4
				csize[0][k] = i
				choice[k][i] = d
				where[k][d] = i
//line back-skeleton/back-skeleton.gw:602
				where[k][0] = 9
			} // |d=0|이면 |i=9|이고, 아니면 8이다

//line back-skeleton/back-skeleton.gw:508
		b2:
			nodes += 10
			if vbose > 1 {
				fmt.Fprintf(os.Stderr, "수준 %d,", l)

//line back-skeleton/back-skeleton.gw:606
				for k = 0; k < m; k++ {
					fmt.Fprintf(os.Stderr, "%d", csize[l][k])
				}
				fmt.Fprintf(os.Stderr, "\n")

//line back-skeleton/back-skeleton.gw:513
			}
			if l >= maxl {

//line back-skeleton/back-skeleton.gw:861
				for k = 0; k < m; k++ {
					mems++
					if csize[l][k] > 1 {
						break
					}
				}
				if k < m {
					unresolved++
					mems++
					if a[l-1] == 0 || showUnresolved {
						fmt.Fprintf(os.Stderr, "풀리지 않은 경우: d=%d, 어긋남", d)
						for k = 0; k < m; k++ {
							fmt.Fprintf(os.Stderr, " %d", off[k])
						}
						fmt.Fprintf(os.Stderr, ":\n a=...")
						for k = l - 1; k >= 0; k-- {
							fmt.Fprintf(os.Stderr, "%d", a[k])
						}
						fmt.Fprintf(os.Stderr, ", 상태 ")
						for k = 0; k < m; k++ {
							fmt.Fprintf(os.Stderr, "%d", csize[l][k])
						}
						fmt.Fprintf(os.Stderr, "!\n")
					}
				}
				goto b5

//line back-skeleton/back-skeleton.gw:516
			}

//line back-skeleton/back-skeleton.gw:755
			if printed {
				goto nope // 이 녀석은 이미 찍었다
			}
			for k = 0; k < m; k++ {
				mems++
				if csize[l][k] > 1 {
					goto nope
				}
			}
			for k = m - 1; k >= 0; k-- {

//line back-skeleton/back-skeleton.gw:787
				mems += 3
				j = choice[k][0]
				lj = ja[l-1][j][0]
				lc = constr[k][0]
//line back-skeleton/back-skeleton.gw:788
				if lc > lj {
					goto nope // |d=0|이어도 옳다
				}
				for i = 1; i <= lj; i++ {
					mems++
					t = ja[l-1][j][i]
					tt = 0
//line back-skeleton/back-skeleton.gw:793
					if i <= lc {
						mems++
						tt = constr[k][i]
//line back-skeleton/back-skeleton.gw:795
					}
					if (t == d && tt == 0) || (t != d && tt != 0) {
						goto nope
					}
				}

//line back-skeleton/back-skeleton.gw:766
			}

//line back-skeleton/back-skeleton.gw:804
			mems += 4
			add(&total, &ja[l-1][choice[0][0]], &ja[l-1][choice[1][0]], off[1])
//line back-skeleton/back-skeleton.gw:805
			for k = 2; k < m; k++ {
				mems += 3
				add(&total, &total, &ja[l-1][choice[k][0]], off[k])
//line back-skeleton/back-skeleton.gw:807
			}
			mems++
			lj = total[0]
			lc = constr[m][0]
//line back-skeleton/back-skeleton.gw:809
			if lc > lj {
				goto nope // |d=0|이어도 옳다
			}
			for i = 1; i <= lj; i++ {
				mems++
				t = total[i]
				tt = 0
//line back-skeleton/back-skeleton.gw:814
				if i <= lc {
					mems++
					tt = constr[m][i]
//line back-skeleton/back-skeleton.gw:816
				}
				if (t == d && tt == 0) || (t != d && tt != 0) {
					goto nope
				}
			}

//line back-skeleton/back-skeleton.gw:827
			count++
			for i = l - 1; a[i] == 0; i-- { // 곱해지는 수 앞쪽의 0을 건너뛴다
			}
			fmt.Fprintf(out, "%d,%d;", i+1, off[m-1]+1)
			for k = 0; k < m; k++ {
				fmt.Fprintf(out, "%d|%d,", ja[l-1][choice[k][0]][0], off[k])
			}
			fmt.Fprintf(out, "%d, ", total[0])
			for ; i >= 0; i-- {
				fmt.Fprintf(out, "%d", a[i])
			}
			fmt.Fprintf(out, " x ")
			for k, i = m-1, off[m-1]; k >= 0; k, i = k-1, i-1 {
				for i > off[k] {
					fmt.Fprintf(out, "0")
					i--
//line back-skeleton/back-skeleton.gw:842
				}
				fmt.Fprintf(out, "%d", choice[k][0])
			}
			fmt.Fprintf(out, ",d=%d (#%d)\n", d, count)
			printed = true

//line back-skeleton/back-skeleton.gw:777
			for {
				mems++
				if a[l-1] != 0 {
					break
				}
				l--
			}
			goto b5

//line back-skeleton/back-skeleton.gw:770
		nope:

//line back-skeleton/back-skeleton.gw:518
			x = 0

//line back-skeleton/back-skeleton.gw:524
		b3:
			if slack != 0 && l == 0 && x == 0 {
				goto b4
			}
			if x == d {
				goto b4
			}
			if vbose > 2 {
				fmt.Fprintf(os.Stderr, " %d 시험\n", x)
			}

//line back-skeleton/back-skeleton.gw:616
			for stackptr, k = 0, m-1; k >= 0; k-- {

//line back-skeleton/back-skeleton.gw:651
				mems++
				imax = csize[l][k] // 앞 수준에서 통한 곱하는 수는 몇 개였나?
//line back-skeleton/back-skeleton.gw:652
				for i = 0; i < imax; i++ {
					mems++
					j = choice[k][i]
//line back-skeleton/back-skeleton.gw:654

//line back-skeleton/back-skeleton.gw:684
					mems++
					if stamp[l][j] != nodes+uint64(x) { // |ja[l]|을 이미 고쳤나?
						mems++
						stamp[l][j] = nodes + uint64(x)
//line back-skeleton/back-skeleton.gw:687
						mems += 2
						if l == 0 {
							bcopy(&ja[0][j], &cnst[x*j])
						} else {
							add(&ja[l][j], &ja[l-1][j], &cnst[x*j], l)
						}
					}
					mems += 2
					t = 0
//line back-skeleton/back-skeleton.gw:695
					if ja[l][j][0] > l {
						t = ja[l][j][l+1]
					}
					mems++
					tt = 0
//line back-skeleton/back-skeleton.gw:699
					if constr[k][0] > l {
						mems++
						tt = constr[k][l+1]
//line back-skeleton/back-skeleton.gw:701
					}
					if (tt == 1 && t == d) || (tt != 1 && t != d) {
						continue
					}

//line back-skeleton/back-skeleton.gw:655
					if vbose > 2 {
						fmt.Fprintf(os.Stderr, " c%d가 선택지 %d를 잃는다\n", k, j)
					}
					imax--
					if imax == 0 {
						goto b4 // 마지막 선택지를 잃었다
					}
					if i != imax { // |j|를 맨 뒤로 보낸다(되짚기 쉽게)
						mems += 6
						choice[k][i] = choice[k][imax]
						where[k][choice[k][imax]] = i
//line back-skeleton/back-skeleton.gw:665
						choice[k][imax] = j
						where[k][j] = imax
//line back-skeleton/back-skeleton.gw:666
						i-- // 옮겨 온 원소를 다시 본다
					}
				}
				mems++
				csize[l+1][k] = imax
//line back-skeleton/back-skeleton.gw:670
				if imax == 1 {
					mems++
					if csize[l][k] != 1 {
						mems++
						stack[stackptr] = k
						stackptr++
//line back-skeleton/back-skeleton.gw:674
					}
				}

//line back-skeleton/back-skeleton.gw:618
			}
			for stackptr > 0 {
				stackptr--
				mems++
				k = stack[stackptr]
//line back-skeleton/back-skeleton.gw:621
				if vbose > 2 {
					fmt.Fprintf(os.Stderr, " b%d는 %d여야 한다\n", off[k], choice[k][0])
				}

//line back-skeleton/back-skeleton.gw:711
				mems++
				j = choice[k][0]
//line back-skeleton/back-skeleton.gw:712
				for kk = 0; kk < m; kk++ {
					mems += 2
					if id[kk] != id[k] {
						mems += 2
						i = csize[l+1][kk] - 1
						ii = where[kk][j]
//line back-skeleton/back-skeleton.gw:716
						if ii <= i {
							if i == 0 {
								goto b4
							}
							mems++
							csize[l+1][kk] = i
//line back-skeleton/back-skeleton.gw:721
							if i == 1 {
								mems++
								stack[stackptr] = kk
								stackptr++
//line back-skeleton/back-skeleton.gw:723
							}
							if ii != i {
								mems += 6
								choice[kk][ii] = choice[kk][i]
								where[kk][choice[kk][i]] = ii
//line back-skeleton/back-skeleton.gw:727
								choice[kk][i] = j
								where[kk][j] = i
//line back-skeleton/back-skeleton.gw:728
							}
						}
					}
				}

//line back-skeleton/back-skeleton.gw:625
			}
			mems++
			t = csize[l+1][0]
//line back-skeleton/back-skeleton.gw:627
			for k = 1; k < m && t <= thresh; k++ {
				mems++
				t *= csize[l+1][k]
//line back-skeleton/back-skeleton.gw:629
			}
			if t <= thresh {

//line back-skeleton/back-skeleton.gw:918
				for k = 0; k < m; k++ {
					mems++
					shadow[k] = 0
//line back-skeleton/back-skeleton.gw:920
				}

//line back-skeleton/back-skeleton.gw:937
				k = 0
			bb2:
				if k == m {

//line back-skeleton/back-skeleton.gw:990
					mems++
					lc = constr[m][0]
//line back-skeleton/back-skeleton.gw:991
					for i = 0; i <= l; i++ {
						mems++
						t = acc[m-1][i]
//line back-skeleton/back-skeleton.gw:993
						if i < lc {
							mems++
							tt = constr[m][i+1]
//line back-skeleton/back-skeleton.gw:995
						} else {
							tt = 0
						}
						if (t == d && tt == 0) || (t != d && tt != 0) {
							goto noncomp
						}
					}
					if vbose > 2 {
						fmt.Fprintf(os.Stderr, " 통과 ")
						for k = m - 1; k >= 0; k-- {
							fmt.Fprintf(os.Stderr, "%d", choice[k][g[k]])
						}
						fmt.Fprintf(os.Stderr, "\n")
					}
					for k = 0; k < m; k++ {
						mems += 2
						shadow[k] |= 1 << g[k]
//line back-skeleton/back-skeleton.gw:1011
					}
				noncomp:
					goto bb5

//line back-skeleton/back-skeleton.gw:941
				}
				g[k] = 0
			bb3:

//line back-skeleton/back-skeleton.gw:963
				mems += 3
				j = choice[k][g[k]]
				lj = ja[l][j][0]
//line back-skeleton/back-skeleton.gw:964
				for i = 0; ; i++ {
					mems++
					if i >= off[k] {
						break
					}
					mems += 2
					acc[k][i] = acc[k-1][i]
//line back-skeleton/back-skeleton.gw:970
				}
				for ii, kk = 1, 0; i <= l; i, ii = i+1, ii+1 {
					t = kk
					if k > 0 {
						mems++
						t += acc[k-1][i]
//line back-skeleton/back-skeleton.gw:975
					}
					if ii <= lj {
						mems++
						t += ja[l][j][ii]
//line back-skeleton/back-skeleton.gw:978
					}
					if t >= 10 {
						mems++
						acc[k][i] = t - 10
						kk = 1
//line back-skeleton/back-skeleton.gw:981
					} else {
						mems++
						acc[k][i] = t
						kk = 0
//line back-skeleton/back-skeleton.gw:983
					}
				}

//line back-skeleton/back-skeleton.gw:945
				k++
				goto bb2
			bb4:
				mems += 2
				g[k]++
//line back-skeleton/back-skeleton.gw:949
				mems++
				if g[k] < csize[l+1][k] {
					goto bb3
				}
			bb5:
				k--
				if k >= 0 {
					goto bb4
				}

//line back-skeleton/back-skeleton.gw:922
				mems++
				if shadow[0] == 0 {
					goto b4 // 해가 없었다
				}
				for k = 0; k < m; k++ {
					mems += 2
					if shadow[k]+1 != 1<<csize[l+1][k] {

//line back-skeleton/back-skeleton.gw:1019
						mems++
						imax = csize[l+1][k]
//line back-skeleton/back-skeleton.gw:1020
						for i = imax - 1; i >= 0; i-- {
							mems++
							if shadow[k]&(1<<i) == 0 {
								mems++
								j = choice[k][i]
//line back-skeleton/back-skeleton.gw:1024
								if vbose > 2 {
									fmt.Fprintf(os.Stderr, " b%d는 %d가 아니다\n", k, j)
								}
								imax--
								if i != imax {
									mems += 6
									choice[k][i] = choice[k][imax]
									where[k][choice[k][imax]] = i
//line back-skeleton/back-skeleton.gw:1031
									choice[k][imax] = j
									where[k][j] = imax
//line back-skeleton/back-skeleton.gw:1032
								}
							}
						}
						mems++
						csize[l+1][k] = imax
//line back-skeleton/back-skeleton.gw:1036
						if imax == 1 {
							mems++
							stack[stackptr] = k
							stackptr++
//line back-skeleton/back-skeleton.gw:1038
						}

//line back-skeleton/back-skeleton.gw:930
					}
				}

//line back-skeleton/back-skeleton.gw:632
				for stackptr > 0 {
					stackptr--
					mems++
					k = stack[stackptr]
//line back-skeleton/back-skeleton.gw:634
					if vbose > 2 {
						fmt.Fprintf(os.Stderr, " b%d는 %d일 수밖에 없다\n", off[k], choice[k][0])
					}

//line back-skeleton/back-skeleton.gw:711
					mems++
					j = choice[k][0]
//line back-skeleton/back-skeleton.gw:712
					for kk = 0; kk < m; kk++ {
						mems += 2
						if id[kk] != id[k] {
							mems += 2
							i = csize[l+1][kk] - 1
							ii = where[kk][j]
//line back-skeleton/back-skeleton.gw:716
							if ii <= i {
								if i == 0 {
									goto b4
								}
								mems++
								csize[l+1][kk] = i
//line back-skeleton/back-skeleton.gw:721
								if i == 1 {
									mems++
									stack[stackptr] = kk
									stackptr++
//line back-skeleton/back-skeleton.gw:723
								}
								if ii != i {
									mems += 6
									choice[kk][ii] = choice[kk][i]
									where[kk][choice[kk][i]] = ii
//line back-skeleton/back-skeleton.gw:727
									choice[kk][i] = j
									where[kk][j] = i
//line back-skeleton/back-skeleton.gw:728
								}
							}
						}
					}

//line back-skeleton/back-skeleton.gw:638
				}
			}

//line back-skeleton/back-skeleton.gw:535
			mems++
			a[l] = x
//line back-skeleton/back-skeleton.gw:536
			if vbose > 1 {
				fmt.Fprintf(os.Stderr, "a[%d]=%d 시도\n", l, x)
			}

//line back-skeleton/back-skeleton.gw:741
			if x != 0 {
				printed = false
			}

//line back-skeleton/back-skeleton.gw:540
			l++
			goto b2
		b4:
			if x == 9 {
				goto b5
			}
			x++
			goto b3
		b5:
			l--
			if l >= 0 {
				if vbose > 1 {
					fmt.Fprintf(os.Stderr, "수준 %d로 돌아간다\n", l)
				}
				mems++
				x = a[l]
//line back-skeleton/back-skeleton.gw:555

//line back-skeleton/back-skeleton.gw:749
				// 할 일이 없다

//line back-skeleton/back-skeleton.gw:556
				goto b4
			}

//line back-skeleton/back-skeleton.gw:109
		}

//line back-skeleton/back-skeleton.gw:317
		for i = m - 1; i > 0; i-- {
			mems++
			if off[i] < i+z {
				break
			}
		}
		if i == 0 {
			break
		}
		mems++
		off[i]++
//line back-skeleton/back-skeleton.gw:327
		for i++; i < m; i++ {
			mems += 2
			off[i] = off[i-1] + 1
//line back-skeleton/back-skeleton.gw:329
		}

//line back-skeleton/back-skeleton.gw:111
	}
	out.Flush()
	fmt.Fprintf(os.Stderr, "모두 해 %d개, 노드 %d개, mem %d개.\n",
		count, nodes/10, mems)
	if unresolved > 0 {
		fmt.Fprintf(os.Stderr, "... 풀리지 않은 경우가 %d개다!\n", unresolved)
	}
}
