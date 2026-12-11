//line nqueens-somers/nqueens-somers.gw:99
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"time"
)

//line nqueens-somers/nqueens-somers.gw:168
const (
	minBoard = 1  // the smallest board
	maxBoard = 32 // the largest board
)

//line nqueens-somers/nqueens-somers.gw:198
const ctime = "Mon Jan _2 15:04:05 2006\n" // the form \CEE/'s |ctime| prints

//line nqueens-somers/nqueens-somers.gw:179
var out = bufio.NewWriter(os.Stdout) // the buffer for standard output

//line nqueens-somers/nqueens-somers.gw:349
var numsolutions uint64 // the number of solutions counted so far (reduced by symmetry)

//line nqueens-somers/nqueens-somers.gw:628
func plural[T int | uint64](x T) string {
	if x == 1 {
		return ""
	}
	return "s"
}

//line nqueens-somers/nqueens-somers.gw:113
func main() {
	var n int            // the size of the board
	var printBoards bool // print the solutions as boards?

//line nqueens-somers/nqueens-somers.gw:137
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "-p" {
		printBoards, args = true, args[1:]
	}
	if len(args) != 1 {

//line nqueens-somers/nqueens-somers.gw:186
		fmt.Fprintf(out, "N Queens program by Jeff Somers.\n")
		fmt.Fprintf(out, "\tallagash98@yahoo.com or jsomers@alumni.williams.edu\n")

//line nqueens-somers/nqueens-somers.gw:143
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

//line nqueens-somers/nqueens-somers.gw:117
	t1 := time.Now()

//line nqueens-somers/nqueens-somers.gw:186
	fmt.Fprintf(out, "N Queens program by Jeff Somers.\n")
	fmt.Fprintf(out, "\tallagash98@yahoo.com or jsomers@alumni.williams.edu\n")

//line nqueens-somers/nqueens-somers.gw:194
	fmt.Fprintf(out, "Start: \t %s", t1.Format(ctime))
	out.Flush()

//line nqueens-somers/nqueens-somers.gw:119

//line nqueens-somers/nqueens-somers.gw:478
	if n == 1 {
		numsolutions = 1 // the one board where the mirror argument fails
		if printBoards {
			fmt.Fprintf(out, "*** Solution #: 1 ***\nQ \n\n")
		}
	} else {

//line nqueens-somers/nqueens-somers.gw:499
		var (
			queen, cols, negd, posd [maxBoard]uint64     // for each row
			stack                   [maxBoard + 2]uint64 // for each row, the squares not yet tried
			sp                      int                  // the top of the stack
			numrows                 int                  // the current row
			lsb                     uint64               // the lowest 1-bit
			bitfield                uint64               // the squares to try in the current row
		)
		odd := n & 1             // 1 if the board's width is odd
		boardMinus := n - 1      // the number of the last row
		mask := uint64(1)<<n - 1 // $N$ ones
		stack[0] = ^uint64(0)    // the sentinel
		for i := 0; i < 1+odd; i++ {
			if i == 0 {

//line nqueens-somers/nqueens-somers.gw:533
				half := n >> 1
				bitfield = 1<<half - 1
				sp = 1
				queen[0] = 0
				cols[0], posd[0], negd[0] = 0, 0, 0

//line nqueens-somers/nqueens-somers.gw:514
			} else {

//line nqueens-somers/nqueens-somers.gw:551
				bitfield = 1 << (n >> 1)
				numrows = 1
				queen[0] = bitfield
				cols[0], posd[0], negd[0] = 0, 0, 0
				cols[1] = bitfield
				negd[1] = bitfield >> 1
				posd[1] = bitfield << 1
				sp = 1
				stack[sp] = 0
				sp++ // the first row has only this one square
//line nqueens-somers/nqueens-somers.gw:560
				bitfield = (bitfield - 1) >> 1

//line nqueens-somers/nqueens-somers.gw:516
			}

//line nqueens-somers/nqueens-somers.gw:362
			for {
				lsb = -bitfield & bitfield
				if bitfield == 0 {
					sp--
					bitfield = stack[sp] // the remaining bit string of the row above
					if sp == 0 {         // we have hit the sentinel
						break
					}
					numrows--
					continue
				}
				bitfield &^= lsb // turn this square off so it is not tried again
				queen[numrows] = lsb
				if numrows < boardMinus {

//line nqueens-somers/nqueens-somers.gw:397
					r := numrows
					numrows++
					c, ng, ps := cols[r]|lsb, (negd[r]|lsb)>>1, (posd[r]|lsb)<<1
					cols[numrows], negd[numrows], posd[numrows] = c, ng, ps
					stack[sp] = bitfield
					sp++
//line nqueens-somers/nqueens-somers.gw:402
					bitfield = mask &^ (c | ng | ps)

//line nqueens-somers/nqueens-somers.gw:377
					continue
				}

//line nqueens-somers/nqueens-somers.gw:415
				if printBoards {

//line nqueens-somers/nqueens-somers.gw:574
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

//line nqueens-somers/nqueens-somers.gw:417
				}
				numsolutions++
				sp--
				bitfield = stack[sp]
				numrows--

//line nqueens-somers/nqueens-somers.gw:380
			}

//line nqueens-somers/nqueens-somers.gw:518
		}
		numsolutions *= 2 // count the mirror images

//line nqueens-somers/nqueens-somers.gw:485
	}

//line nqueens-somers/nqueens-somers.gw:120
	t2 := time.Now()

//line nqueens-somers/nqueens-somers.gw:597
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

//line nqueens-somers/nqueens-somers.gw:122

//line nqueens-somers/nqueens-somers.gw:616
	if numsolutions != 0 {
		fmt.Fprintf(out, "For board size %d, %d solution%s found.\n",
			n, numsolutions, plural(numsolutions))
	} else {
		fmt.Fprintf(out, "No solutions found.\n")
	}

//line nqueens-somers/nqueens-somers.gw:123
	out.Flush()
}
