//line nqueens-somers/nqueens-somers.gw:88
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"time"
)

//line nqueens-somers/nqueens-somers.gw:153
const (
	minBoard = 1  // 가장 작은 판
	maxBoard = 32 // 가장 큰 판
)

//line nqueens-somers/nqueens-somers.gw:181
const ctime = "Mon Jan _2 15:04:05 2006\n" // \CEE/의 |ctime|이 찍는 꼴

//line nqueens-somers/nqueens-somers.gw:163
var out = bufio.NewWriter(os.Stdout) // 표준 출력의 버퍼

//line nqueens-somers/nqueens-somers.gw:313
var numsolutions uint64 // 지금까지 센 해의 수(대칭으로 줄인 것)

//line nqueens-somers/nqueens-somers.gw:565
func plural[T int | uint64](x T) string {
	if x == 1 {
		return ""
	}
	return "s"
}

//line nqueens-somers/nqueens-somers.gw:102
func main() {
	var n int            // 판의 크기
	var printBoards bool // 해를 판으로 찍을까?

//line nqueens-somers/nqueens-somers.gw:124
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "-p" {
		printBoards, args = true, args[1:]
	}
	if len(args) != 1 {

//line nqueens-somers/nqueens-somers.gw:169
		fmt.Fprintf(out, "N Queens program by Jeff Somers.\n")
		fmt.Fprintf(out, "\tallagash98@yahoo.com or jsomers@alumni.williams.edu\n")

//line nqueens-somers/nqueens-somers.gw:130
		fmt.Fprintf(out, "This program calculates the total number of solutions "+
			"to the N Queens problem.\n")
		fmt.Fprintf(out, "Usage: nq [-p] <width of board>\n")
		out.Flush()
		return
	}
	n, _ = strconv.Atoi(args[0])
	if n < minBoard || n > maxBoard {
		fmt.Fprintf(out, "Width of board must be between %d and %d, inclusive.\n",
			minBoard, maxBoard)
		out.Flush()
		return
	}

//line nqueens-somers/nqueens-somers.gw:106
	t1 := time.Now()

//line nqueens-somers/nqueens-somers.gw:169
	fmt.Fprintf(out, "N Queens program by Jeff Somers.\n")
	fmt.Fprintf(out, "\tallagash98@yahoo.com or jsomers@alumni.williams.edu\n")

//line nqueens-somers/nqueens-somers.gw:177
	fmt.Fprintf(out, "Start: \t %s", t1.Format(ctime))
	out.Flush()

//line nqueens-somers/nqueens-somers.gw:108

//line nqueens-somers/nqueens-somers.gw:425
	if n == 1 {
		numsolutions = 1 // 거울 논법이 통하지 않는 단 하나의 판
		if printBoards {
			fmt.Fprintf(out, "*** Solution #: 1 ***\nQ \n\n")
		}
	} else {

//line nqueens-somers/nqueens-somers.gw:444
		var (
			queen, cols, negd, posd [maxBoard]uint64     // 줄마다
			stack                   [maxBoard + 2]uint64 // 줄마다 아직 해 보지 않은 칸
			sp                      int                  // 스택의 꼭대기
			numrows                 int                  // 지금 줄
			lsb                     uint64               // 가장 낮은 1비트
			bitfield                uint64               // 지금 줄에서 해 볼 칸
		)
		odd := n & 1             // 판의 너비가 홀수면 1
		boardMinus := n - 1      // 마지막 줄의 번호
		mask := uint64(1)<<n - 1 // 1이 $N$개
		stack[0] = ^uint64(0)    // 파수꾼
		for i := 0; i < 1+odd; i++ {
			if i == 0 {

//line nqueens-somers/nqueens-somers.gw:476
				half := n >> 1
				bitfield = 1<<half - 1
				sp = 1
				queen[0] = 0
				cols[0], posd[0], negd[0] = 0, 0, 0

//line nqueens-somers/nqueens-somers.gw:459
			} else {

//line nqueens-somers/nqueens-somers.gw:492
				bitfield = 1 << (n >> 1)
				numrows = 1
				queen[0] = bitfield
				cols[0], posd[0], negd[0] = 0, 0, 0
				cols[1] = bitfield
				negd[1] = bitfield >> 1
				posd[1] = bitfield << 1
				sp = 1
				stack[sp] = 0
				sp++ // 첫 줄은 이 한 칸뿐이다
//line nqueens-somers/nqueens-somers.gw:501
				bitfield = (bitfield - 1) >> 1

//line nqueens-somers/nqueens-somers.gw:461
			}

//line nqueens-somers/nqueens-somers.gw:324
			for {
				lsb = -bitfield & bitfield
				if bitfield == 0 {
					sp--
					bitfield = stack[sp] // 윗줄의 남은 비트열
					if sp == 0 {         // 파수꾼에 닿았다
						break
					}
					numrows--
					continue
				}
				bitfield &^= lsb // 이 칸을 다시 해 보지 않도록 끈다
				queen[numrows] = lsb
				if numrows < boardMinus {

//line nqueens-somers/nqueens-somers.gw:355
					r := numrows
					numrows++
					c, ng, ps := cols[r]|lsb, (negd[r]|lsb)>>1, (posd[r]|lsb)<<1
					cols[numrows], negd[numrows], posd[numrows] = c, ng, ps
					stack[sp] = bitfield
					sp++
//line nqueens-somers/nqueens-somers.gw:360
					bitfield = mask &^ (c | ng | ps)

//line nqueens-somers/nqueens-somers.gw:339
					continue
				}

//line nqueens-somers/nqueens-somers.gw:371
				if printBoards {

//line nqueens-somers/nqueens-somers.gw:513
					for k := 0; k < 2; k++ {
						fmt.Fprintf(out, "*** Solution #: %d ***\n", 2*(numsolutions+1)+uint64(k)-1)
						for i := 0; i < n; i++ {
							row := queen[i]
							for j := 0; j < n; j++ {
								if k == 0 && (row>>j)&1 != 0 || k == 1 && row&(1<<(n-j-1)) != 0 {
									fmt.Fprintf(out, "Q ")
								} else {
									fmt.Fprintf(out, ". ")
								}
							}
							fmt.Fprintf(out, "\n")
						}
						fmt.Fprintf(out, "\n")
					}

//line nqueens-somers/nqueens-somers.gw:373
				}
				numsolutions++
				sp--
				bitfield = stack[sp]
				numrows--

//line nqueens-somers/nqueens-somers.gw:342
			}

//line nqueens-somers/nqueens-somers.gw:463
		}
		numsolutions *= 2 // 거울상들을 센다

//line nqueens-somers/nqueens-somers.gw:432
	}

//line nqueens-somers/nqueens-somers.gw:109
	t2 := time.Now()

//line nqueens-somers/nqueens-somers.gw:535
	fmt.Fprintf(out, "End: \t%s", t2.Format(ctime))
	intsecs := int(t2.Unix() - t1.Unix())
	fmt.Fprintf(out, "Calculations took %d second%s.\n", intsecs, plural(intsecs))
	hours := intsecs / 3600
	intsecs -= hours * 3600
	mins := intsecs / 60
	intsecs -= mins * 60
	if hours > 0 || mins > 0 {
		fmt.Fprintf(out, "Equals ")
		if hours > 0 {
			fmt.Fprintf(out, "%d hour%s, ", hours, plural(hours))
		}
		if mins > 0 {
			fmt.Fprintf(out, "%d minute%s and ", mins, plural(mins))
		}
		fmt.Fprintf(out, "%d second%s.\n", intsecs, plural(intsecs))
	}

//line nqueens-somers/nqueens-somers.gw:111

//line nqueens-somers/nqueens-somers.gw:554
	if numsolutions != 0 {
		fmt.Fprintf(out, "For board size %d, %d solution%s found.\n",
			n, numsolutions, plural(numsolutions))
	} else {
		fmt.Fprintf(out, "No solutions found.\n")
	}

//line nqueens-somers/nqueens-somers.gw:112
	out.Flush()
}
