//line celtic-paths/celtic-paths.gw:143
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

//line celtic-paths/celtic-paths.gw:171
const (
	maxm    = 100 // 행은 많아야 이만큼. $4096$을 넘으면 안 된다
	maxn    = 100 // 열은 많아야 이만큼. $4096$을 넘으면 안 된다
	bufsize = 5*maxn + 2

//line celtic-paths/celtic-paths.gw:175
)

//line celtic-paths/celtic-paths.gw:181
var (
	buf       [bufsize]byte
	entry     [8]byte
	a         [maxm + 1][maxn + 1]int // 입력
	b         [maxm + 1][maxn + 1]int // 타일마다 쓰는 끝점들
	codetable [0x7778]int             // 타일에서 글꼴 자리로
	bw        [maxm][maxn][8]byte     // 영역의 흑백
	inout     [maxm][maxn][8]int      // 영역의 안팎
	in        = bufio.NewReader(os.Stdin)
	out       = bufio.NewWriter(os.Stdout)

//line celtic-paths/celtic-paths.gw:191
)

//line celtic-paths/celtic-paths.gw:548
var s int // 스택의 꼭대기. 나중에는 모아 둔 빈칸 수

//line celtic-paths/celtic-paths.gw:594
var magic = [56]int{
	1, 3, 5, 7,
	7, 1, 3, 5,
	1, 3, 5, 0,
	7, 2, 3, 5,
	1, 4, 5, 7,
	7, 1, 3, 6,
	0, 3, 5, 7,
	7, 1, 2, 5,
	1, 3, 4, 7,
	6, 1, 3, 5,
	1, 4, 5, 0,
	7, 2, 3, 6,
	0, 3, 4, 7,
	6, 1, 2, 5,
}

//line celtic-paths/celtic-paths.gw:765
var offset = [16]int{0, 1, 2, 0, 2, 3, 0, 0, 1, 0, 3, 0, 0, 0, 0, 0}

//line celtic-paths/celtic-paths.gw:399
func cstring(s []byte) string {
	for i, c := range s {
		if c == 0 {
			return string(s[:i])
		}
	}
	return string(s)
}

//line celtic-paths/celtic-paths.gw:438
func eqbit(i, ii, k, kk int) int {
	return (i>>k ^ ii>>kk) & 1
}

//line celtic-paths/celtic-paths.gw:539
func push(ii, jj, kk int) {
	kk &= 7
	if inout[ii][jj][kk] == 0 {
		inout[ii][jj][kk] = s
		s = ii<<16 + jj<<4 + kk
	}
}

//line celtic-paths/celtic-paths.gw:156
func main() {
	var i, j, k, ii, jj, kk, m, n, t int

//line celtic-paths/celtic-paths.gw:203
	for i = 1; i < 0x7778; i++ {
		codetable[i] = -1
	}
	codetable[0x1537], codetable[0] = 0, 040

//line celtic-paths/celtic-paths.gw:215
	for k, t = range [...]int{
		0x0300, 0x0500, 0x1300, 0x1400, 0x1500, 0x1600, 0x1700,
		0x2500, 0x2700, 0x3500, 0x3600, 0x3700, 0x4700, 0x5700,
	} {
		codetable[t] = 044 + 2*k
	}

//line celtic-paths/celtic-paths.gw:234
	for k, t = range [...]int{
		0x1357, 0x1735, 0x0513, 0x2735, // |0100|
		0x1457, 0x1736, 0x0357, 0x1725, // |0120|
		0x1347, 0x1635, 0x0514, 0x2736, // |0140|
		0x0347, 0x1625, 0x0314, 0x2536, // |0160|
		0x0547, 0x1627, 0x0315, 0x2537, // |0200|
		0x1547, 0x1637, 0x0537, 0x1527, // |0220|
		0x1437, 0x1536, 0x0316, 0x0325, // |0240|
		0x2547, 0x1647, 0x0527, 0x1427, // |0260|
		0x1436, 0x0536, 0x0317, 0x1325, // |0300|
		0x3547, 0x1657, 0x0517, 0x1327, // |0320|
		0x1435, 0x3657, 0x0516, 0x0327, // |0340|
		0x1425, 0x3647, // |0360|
	} {
		codetable[t] = 0100 + 4*k
	}

//line celtic-paths/celtic-paths.gw:159

//line celtic-paths/celtic-paths.gw:259
	for m = 0; ; m++ {

//line celtic-paths/celtic-paths.gw:291
		k = 0
		for k < bufsize-1 {
			c, err := in.ReadByte()
			if err == io.EOF {
				break
			} else if err != nil {
				fmt.Fprintf(os.Stderr, "Trouble reading the input: %v\n", err)
				os.Exit(-6)
			}
			buf[k] = c
			k++
			if c == '\n' {
				break
			}
		}
		if k == 0 {
			break
		}
		buf[k] = 0

//line celtic-paths/celtic-paths.gw:261

//line celtic-paths/celtic-paths.gw:315
		if m == maxm {
			fmt.Fprintf(os.Stderr, "Sorry, I'm set up for at most %d rows!\n", maxm)
			os.Exit(-11)
		}

//line celtic-paths/celtic-paths.gw:262
		for j = 0; ; j++ {
			k = 5 * j
			if j == n && m > 0 {
				fmt.Fprintf(os.Stderr, "Missing `.' at the end of row %d!\n", m)
				os.Exit(-1)
			}

//line celtic-paths/celtic-paths.gw:323
			if j == maxn {
				fmt.Fprintf(os.Stderr, "Sorry, I'm set up for at most %d columns!\n", maxn)
				os.Exit(-12)
			}

//line celtic-paths/celtic-paths.gw:269

//line celtic-paths/celtic-paths.gw:333
			for jj = 0; jj < 4; jj++ {
				entry[jj] = buf[5*j+jj]
			}
			if entry[0] == ' ' {
				if entry[1] != ' ' || entry[2] != ' ' || entry[3] != ' ' {
					goto badentry
				}
				a[m][j] = 0
			} else {

//line celtic-paths/celtic-paths.gw:352
				if entry[0] < '0' || entry[0] > '7' {
					goto badentry
				}
				if entry[1] < '0' || entry[1] > '7' {
					goto badentry
				}
				a[m][j] = int(entry[0]-'0')<<12 + int(entry[1]-'0')<<8
				b[m][j] = 1<<(entry[0]-'0') + 1<<(entry[1]-'0')

//line celtic-paths/celtic-paths.gw:343

//line celtic-paths/celtic-paths.gw:362
				if entry[2] == ' ' {
					if entry[3] != ' ' {
						goto badentry
					}
				} else {
					if entry[2] < '0' || entry[2] > '7' {
						goto badentry
					}
					if entry[3] < '0' || entry[3] > '7' {
						goto badentry
					}
					a[m][j] += int(entry[2]-'0')<<4 + int(entry[3]-'0')
					b[m][j] += 1<<(entry[2]-'0') + 1<<(entry[3]-'0')
				}

//line celtic-paths/celtic-paths.gw:344
			}
			if codetable[a[m][j]] < 0 {
				fmt.Fprintf(os.Stderr, "Sorry, %s isn't a legal tile (row %d, col %d)!\n",
					cstring(entry[:]), m, j)
				os.Exit(-4)
			}

//line celtic-paths/celtic-paths.gw:270

//line celtic-paths/celtic-paths.gw:380
			if buf[k+4] == '.' {
				if m == 0 {
					n = j + 1
				} else if n != j+1 {
					fmt.Fprintf(os.Stderr, "Premature `.' in row %d!\n", m)
					os.Exit(-2)
				}
				break
			} else if buf[k+4] != ' ' {
				fmt.Fprintf(os.Stderr, "Tile spec in row %d, col %d not followed by blank!\n",
					m, j)
				os.Exit(-5)
			}

//line celtic-paths/celtic-paths.gw:271
		}
		continue
	badentry:
		fmt.Fprintf(os.Stderr, "Bad entry (%s) in row %d and column %d!\n",
			cstring(entry[:]), m, j)
		os.Exit(-3)
	}

//line celtic-paths/celtic-paths.gw:412
	if m == 0 {
		fmt.Fprintf(os.Stderr, "There was no input!\n")
		os.Exit(-4)
	}

//line celtic-paths/celtic-paths.gw:279
	fmt.Fprintf(os.Stderr, "OK, I've successfully read %d rows and %d columns.\n", m, n)

//line celtic-paths/celtic-paths.gw:426
	t = 0

//line celtic-paths/celtic-paths.gw:450
	for j = 0; j <= m; j++ {
		for jj = 0; jj < n; jj++ {
			i, ii, k, kk = 0, b[j][jj], 0, a[j][jj]
			if j > 0 {
				i, k = b[j-1][jj], a[j-1][jj]
			}
			if eqbit(i, ii, 4, 2)+eqbit(i, ii, 5, 1)+eqbit(i, ii, 6, 0) != 0 {
				fmt.Fprintf(os.Stderr, "Inconsistent tiles %04x/%04x (row %d, col %d)!\n",
					k, kk, j, jj)
				t++
			}
		}
	}

//line celtic-paths/celtic-paths.gw:465
	for jj = 0; jj <= n; jj++ {
		for j = 0; j < m; j++ {
			i, ii, k, kk = 0, b[j][jj], 0, a[j][jj]
			if jj > 0 {
				i, k = b[j][jj-1], a[j][jj-1]
			}
			if eqbit(i, ii, 2, 0)+eqbit(i, ii, 3, 7)+eqbit(i, ii, 4, 6) != 0 {
				fmt.Fprintf(os.Stderr, "Inconsistent tiles %04x,%04x (row %d, col %d)!\n",
					k, kk, j, jj)
				t++
			}
		}
	}

//line celtic-paths/celtic-paths.gw:429
	if t != 0 {
		fmt.Fprintf(os.Stderr, "Sorry, I can't go on (errs=%d).\n", t)
		os.Exit(-69)
	}

//line celtic-paths/celtic-paths.gw:160

//line celtic-paths/celtic-paths.gw:498
	for i = 0; i < m; i++ {
		for j = 0; j < n; j++ {
			if i > 0 {
				bw[i][j][0] = bw[i-1][j][5]
			}
			for k = 1; k < 8; k++ {
				bw[i][j][k] = byte(b[i][j]>>k&1) ^ bw[i][j][k-1]
			}
		}
	}

//line celtic-paths/celtic-paths.gw:161

//line celtic-paths/celtic-paths.gw:526
	inout[0][0][0] = -1
	for s = 0; s >= 0; {
		i, j, k = s>>16, s>>4&0xfff, s&7
		s = inout[i][j][k]

//line celtic-paths/celtic-paths.gw:556
		switch k {
		case 0, 1:
			if i > 0 {
				push(i-1, j, 5-k)
			}
		case 2, 3:
			if j < n-1 {
				push(i, j+1, 9-k)
			}
		case 4, 5:
			if i < m-1 {
				push(i+1, j, 5-k)
			}
		case 6, 7:
			if j > 0 {
				push(i, j-1, 9-k)
			}
		}
		if b[i][j]&(1<<k) == 0 {
			push(i, j, k+7) // 시계 반대 방향으로 간다
		}
		kk = (k + 1) & 7
		if b[i][j]&(1<<kk) == 0 {
			push(i, j, kk) // 시계 방향으로 간다
		}

//line celtic-paths/celtic-paths.gw:617
		kk = codetable[a[i][j]] - 0100
		if kk < 070 && kk >= 0 {
			if k == magic[kk+1] {
				push(i, j, magic[kk]+7)
			}
			if k == (magic[kk]+7)&7 {
				push(i, j, magic[kk+1])
			}
			if k == magic[kk+3] {
				push(i, j, magic[kk+2]+7)
			}
			if k == (magic[kk+2]+7)&7 {
				push(i, j, magic[kk+3])
			}
		}

//line celtic-paths/celtic-paths.gw:531
	}

//line celtic-paths/celtic-paths.gw:162

//line celtic-paths/celtic-paths.gw:666
	fmt.Fprintf(out, "%% begin output of CELTIC-PATHS\n")
	fmt.Fprintf(out, "\\font\\celtica=celtica13 \\font\\celticb=celticb13\n\n")
	fmt.Fprintf(out, "\\begingroup\\celtica\n")
	fmt.Fprintf(out, "\\catcode`\\|=\\active \\def|#1|{\\hskip#1em}\n")
	fmt.Fprintf(out, "\\catcode`\\-=\\active \\def-#1#2#3{\\celtica\\char'#1#2#3}\n")
	fmt.Fprintf(out, "\\catcode`\\+=\\active \\def+#1#2#3{\\celticb\\char'#1#2#3}\n")
	fmt.Fprintf(out, "\\offinterlineskip\\baselineskip=1em\n")
	fmt.Fprintf(out, "\\let\\par=\\cr \\obeylines \\halign{#\\hfil\n")

//line celtic-paths/celtic-paths.gw:653
	for i = 0; i < m; i++ {

//line celtic-paths/celtic-paths.gw:682
		s = 0
		for j = 0; j < n; j++ {

//line celtic-paths/celtic-paths.gw:691
			kk = codetable[a[i][j]]
			ii = int(bw[i][j][0])
			if kk >= 0100 {

//line celtic-paths/celtic-paths.gw:750
				t = 0
				if inout[i][j][0] != 0 {
					t = 8
				}
				for k, jj = 1, 4; jj != 0; k++ {
					if b[i][j]&(1<<k) != 0 {
						if inout[i][j][k] != 0 {
							t += jj
						}
						jj >>= 1
					}
				}
				kk += offset[t]

//line celtic-paths/celtic-paths.gw:695
			} else if kk == 040 {

//line celtic-paths/celtic-paths.gw:711
				if inout[i][j][0] != 0 {
					s++
					continue
				}

//line celtic-paths/celtic-paths.gw:697
			} else if kk == 0 {

//line celtic-paths/celtic-paths.gw:729
				kk = 0
				if inout[i][j][1] != 0 {
					kk += 1
				}
				if inout[i][j][3] != 0 {
					kk += 8
				}
				if inout[i][j][5] != 0 {
					kk += 4
				}
				if inout[i][j][7] != 0 {
					kk += 2
				}

//line celtic-paths/celtic-paths.gw:699
			} else {

//line celtic-paths/celtic-paths.gw:717
				for k = 0; k < 8; k++ {
					if inout[i][j][k] != 0 {
						kk++
						break
					}
				}

//line celtic-paths/celtic-paths.gw:701
			}
			if s != 0 {
				fmt.Fprintf(out, "|%d|", s)
				s = 0
			}
			fmt.Fprintf(out, "%c%03o", "-+"[ii], kk)

//line celtic-paths/celtic-paths.gw:685
		}
		fmt.Fprintf(out, "\n")

//line celtic-paths/celtic-paths.gw:655
	}

//line celtic-paths/celtic-paths.gw:676
	fmt.Fprintf(out, "}\\endgroup\n")

//line celtic-paths/celtic-paths.gw:657
	out.Flush()

//line celtic-paths/celtic-paths.gw:163
}
