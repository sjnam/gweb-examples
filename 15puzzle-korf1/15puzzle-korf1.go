//line 15puzzle-korf1/15puzzle-korf1.gw:54
package main

import (
	"fmt"
	"os"
	"time"
)

//line 15puzzle-korf1/15puzzle-korf1.gw:74
var (
	board [4][4]int // 지금 판
	start [16]int   // 처음 판
	stack [100]int  // 제어 스택
	timer time.Time // 이번 시도를 시작한 때
)

//line 15puzzle-korf1/15puzzle-korf1.gw:336
const bottom = 0x0011 // 달리 쓰이지 않는 부호

//line 15puzzle-korf1/15puzzle-korf1.gw:104
func row(x int) int { return x >> 2 }

//line 15puzzle-korf1/15puzzle-korf1.gw:105
func col(x int) int { return x & 0x3 }

//line 15puzzle-korf1/15puzzle-korf1.gw:125
func hexval(b byte) int {
	switch {
	case b >= '0' && b <= '9':
		return int(b - '0')
	case b >= 'a' && b <= 'f':
		return int(b-'a') + 10
	}
	return -1
}

//line 15puzzle-korf1/15puzzle-korf1.gw:298
func elapsed() int {
	return int(time.Since(timer).Seconds())
}

//line 15puzzle-korf1/15puzzle-korf1.gw:352
func happy(x int) int {
	return x>>2&0xff + 1 // $x\ge0$이면 1, 아니면 |0x100|
}

//line 15puzzle-korf1/15puzzle-korf1.gw:65
func main() {
	var j, k, s, t, del, piece, moves int

//line 15puzzle-korf1/15puzzle-korf1.gw:111
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "사용법: %s 처음배치\n", os.Args[0])
		os.Exit(-1)
	}

//line 15puzzle-korf1/15puzzle-korf1.gw:138
	for j = 0; j < len(os.Args[1]); j++ {
		k = hexval(os.Args[1][j])
		if k < 0 {
			fmt.Fprintf(os.Stderr,
				"처음 배치에는 16진수 숫자(0123456789abcdef)만 써야 한다!\n")
			os.Exit(-2)
		}
		if start[k] != 0 {
			fmt.Fprintf(os.Stderr, "처음 배치에 %x 숫자가 두 번 나온다!\n", k)
			os.Exit(-3)
		}
		start[k] = 1
	}
	for k = 0; k < 16; k++ {
		if start[k] == 0 {
			fmt.Fprintf(os.Stderr, "처음 배치에 %x 숫자가 없다!\n", k)
			os.Exit(-4)
		}
	}

//line 15puzzle-korf1/15puzzle-korf1.gw:162
	for del, j = 0, 0; j < 16; j++ {
		k = hexval(os.Args[1][j])
		start[j] = k - 1
		for s = 0; s < j; s++ {
			if start[s] > start[j] {
				del++ // 반전을 센다
			}
		}
		if k == 0 {
			t = j
		}
	}

//line 15puzzle-korf1/15puzzle-korf1.gw:117
	if (row(t)+col(t)+del)&0x1 == 0 {
		fmt.Printf("미안하지만 ... 그 처음 배치에서는 목표에 닿을 수 없다!\n")
		os.Exit(0)
	}

//line 15puzzle-korf1/15puzzle-korf1.gw:68

//line 15puzzle-korf1/15puzzle-korf1.gw:303
	for j, moves = 0, 0; j < 16; j++ {
		if start[j] >= 0 {
			del = row(start[j]) - row(j)
			if del < 0 {
				del = -del
			}
			moves += del
			del = col(start[j]) - col(j)
			if del < 0 {
				del = -del
			}
			moves += del
		}
	}

//line 15puzzle-korf1/15puzzle-korf1.gw:282
	timer = time.Now()
	if moves == 0 {
		goto win // 그러지 않으면 풀이가 $6+6$수가 된다!
	}
	for {
		timer = time.Now()
		t = moves // 바라는 개수는 $256\times(\hbox{슬픈 수})+(\hbox{행복한 수})$

//line 15puzzle-korf1/15puzzle-korf1.gw:1215
		for j = 0; j < 16; j++ {
			board[row(j)][col(j)] = start[j]
			if start[j] < 0 {
				k = j
			}
		}
		stack[0], s = t<<16+bottom, 1
		if col(k) != 3 {
			stack[s], s = t<<16+row(k)<<12+col(k)<<8+0x0f, s+1 // 첫 수는 동쪽
		}
		if row(k) != 0 {
			stack[s], s = t<<16+row(k)<<12+col(k)<<8+0x1f, s+1 // 첫 수는 북쪽
		}
		if col(k) != 0 {
			stack[s], s = t<<16+row(k)<<12+col(k)<<8+0x2f, s+1 // 첫 수는 서쪽
		}
		if row(k) != 3 {
			stack[s], s = t<<16+row(k)<<12+col(k)<<8+0x3f, s+1 // 첫 수는 남쪽
		}

//line 15puzzle-korf1/15puzzle-korf1.gw:391
		goto switcher

//line 15puzzle-korf1/15puzzle-korf1.gw:421
	r0c0d0p3:
		piece = board[0][1]
		del = happy(0 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:422
		if t <= del {
			if t == del {
				goto win
			}
			goto r0c0d3p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:423
		board[0][0], stack[s], s, t = piece, t<<16+0x0033, s+1, t-del
		goto r0c1d0p2

	r1c0d0p1:
		piece = board[1][1]
		del = happy(0 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:427
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c0d3p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:428
		board[1][0], stack[s], s, t = piece, t<<16+0x1031, s+1, t-del
		goto r1c1d1p2

	r1c0d0p3:
		piece = board[1][1]
		del = happy(0 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:432
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c0d3p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:433
		board[1][0], stack[s], s, t = piece, t<<16+0x1033, s+1, t-del
		goto r1c1d1p2

	r2c0d0p1:
		piece = board[2][1]
		del = happy(0 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:437
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c0d3p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:438
		board[2][0], stack[s], s, t = piece, t<<16+0x2031, s+1, t-del
		goto r2c1d1p2

	r2c0d0p3:
		piece = board[2][1]
		del = happy(0 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:442
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c0d3p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:443
		board[2][0], stack[s], s, t = piece, t<<16+0x2033, s+1, t-del
		goto r2c1d1p2

	r3c0d0p1:
		piece = board[3][1]
		del = happy(0 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:447
		if t <= del {
			if t == del {
				goto win
			}
			goto r3c0d1p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:448
		board[3][0], stack[s], s, t = piece, t<<16+0x3011, s+1, t-del
		goto r3c1d1p2

//line 15puzzle-korf1/15puzzle-korf1.gw:452
	r0c1d0p2:
		piece = board[0][2]
		del = happy(1 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:453
		if t <= del {
			if t == del {
				goto win
			}
			goto r0c1d3p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:454
		board[0][1], stack[s], s, t = piece, t<<16+0x0132, s+1, t-del
		goto r0c2d0p2

	r0c1d0p3:
		piece = board[0][2]
		del = happy(1 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:458
		if t <= del {
			if t == del {
				goto win
			}
			goto r0c1d3p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:459
		board[0][1], stack[s], s, t = piece, t<<16+0x0133, s+1, t-del
		goto r0c2d0p2

	r1c1d0p1:
		piece = board[1][2]
		del = happy(1 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:463
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c1d3p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:464
		board[1][1], stack[s], s, t = piece, t<<16+0x1131, s+1, t-del
		goto r1c2d1p2

	r1c1d0p2:
		piece = board[1][2]
		del = happy(1 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:468
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c1d3p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:469
		board[1][1], stack[s], s, t = piece, t<<16+0x1132, s+1, t-del
		goto r1c2d1p2

	r1c1d0p3:
		piece = board[1][2]
		del = happy(1 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:473
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c1d3p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:474
		board[1][1], stack[s], s, t = piece, t<<16+0x1133, s+1, t-del
		goto r1c2d1p2

	r2c1d0p1:
		piece = board[2][2]
		del = happy(1 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:478
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c1d3p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:479
		board[2][1], stack[s], s, t = piece, t<<16+0x2131, s+1, t-del
		goto r2c2d1p2

	r2c1d0p2:
		piece = board[2][2]
		del = happy(1 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:483
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c1d3p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:484
		board[2][1], stack[s], s, t = piece, t<<16+0x2132, s+1, t-del
		goto r2c2d1p2

	r2c1d0p3:
		piece = board[2][2]
		del = happy(1 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:488
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c1d3p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:489
		board[2][1], stack[s], s, t = piece, t<<16+0x2133, s+1, t-del
		goto r2c2d1p2

	r3c1d0p1:
		piece = board[3][2]
		del = happy(1 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:493
		if t <= del {
			if t == del {
				goto win
			}
			goto r3c1d2p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:494
		board[3][1], stack[s], s, t = piece, t<<16+0x3121, s+1, t-del
		goto r3c2d1p2

	r3c1d0p2:
		piece = board[3][2]
		del = happy(1 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:498
		if t <= del {
			if t == del {
				goto win
			}
			goto r3c1d2p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:499
		board[3][1], stack[s], s, t = piece, t<<16+0x3122, s+1, t-del
		goto r3c2d1p2

//line 15puzzle-korf1/15puzzle-korf1.gw:503
	r0c2d0p2:
		piece = board[0][3]
		del = happy(2 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:504
		if t <= del {
			if t == del {
				goto win
			}
			goto r0c2d3p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:505
		board[0][2], stack[s], s, t = piece, t<<16+0x0232, s+1, t-del
		goto r0c3d3p2

	r0c2d0p3:
		piece = board[0][3]
		del = happy(2 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:509
		if t <= del {
			if t == del {
				goto win
			}
			goto r0c2d3p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:510
		board[0][2], stack[s], s, t = piece, t<<16+0x0233, s+1, t-del
		goto r0c3d3p2

	r1c2d0p1:
		piece = board[1][3]
		del = happy(2 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:514
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c2d3p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:515
		board[1][2], stack[s], s, t = piece, t<<16+0x1231, s+1, t-del
		goto r1c3d1p2

	r1c2d0p2:
		piece = board[1][3]
		del = happy(2 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:519
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c2d3p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:520
		board[1][2], stack[s], s, t = piece, t<<16+0x1232, s+1, t-del
		goto r1c3d1p2

	r1c2d0p3:
		piece = board[1][3]
		del = happy(2 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:524
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c2d3p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:525
		board[1][2], stack[s], s, t = piece, t<<16+0x1233, s+1, t-del
		goto r1c3d1p2

	r2c2d0p1:
		piece = board[2][3]
		del = happy(2 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:529
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c2d3p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:530
		board[2][2], stack[s], s, t = piece, t<<16+0x2231, s+1, t-del
		goto r2c3d1p2

	r2c2d0p2:
		piece = board[2][3]
		del = happy(2 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:534
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c2d3p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:535
		board[2][2], stack[s], s, t = piece, t<<16+0x2232, s+1, t-del
		goto r2c3d1p2

	r2c2d0p3:
		piece = board[2][3]
		del = happy(2 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:539
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c2d3p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:540
		board[2][2], stack[s], s, t = piece, t<<16+0x2233, s+1, t-del
		goto r2c3d1p2

	r3c2d0p1:
		piece = board[3][3]
		del = happy(2 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:544
		if t <= del {
			if t == del {
				goto win
			}
			goto r3c2d2p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:545
		board[3][2], stack[s], s, t = piece, t<<16+0x3221, s+1, t-del
		goto r3c3d1p2

	r3c2d0p2:
		piece = board[3][3]
		del = happy(2 - col(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:549
		if t <= del {
			if t == del {
				goto win
			}
			goto r3c2d2p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:550
		board[3][2], stack[s], s, t = piece, t<<16+0x3222, s+1, t-del
		goto r3c3d1p2

//line 15puzzle-korf1/15puzzle-korf1.gw:554
	r0c1d2p0:
		piece = board[0][0]
		del = happy(col(piece) - 1)
//line 15puzzle-korf1/15puzzle-korf1.gw:555
		if t <= del {
			if t == del {
				goto win
			}
			goto r0c1d0p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:556
		board[0][1], stack[s], s, t = piece, t<<16+0x0100, s+1, t-del
		goto r0c0d3p0

	r0c1d2p3:
		piece = board[0][0]
		del = happy(col(piece) - 1)
//line 15puzzle-korf1/15puzzle-korf1.gw:560
		if t <= del {
			if t == del {
				goto win
			}
			goto r0c1d0p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:561
		board[0][1], stack[s], s, t = piece, t<<16+0x0103, s+1, t-del
		goto r0c0d3p0

	r1c1d2p1:
		piece = board[1][0]
		del = happy(col(piece) - 1)
//line 15puzzle-korf1/15puzzle-korf1.gw:565
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c1d1p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:566
		board[1][1], stack[s], s, t = piece, t<<16+0x1111, s+1, t-del
		goto r1c0d3p0

	r1c1d2p0:
		piece = board[1][0]
		del = happy(col(piece) - 1)
//line 15puzzle-korf1/15puzzle-korf1.gw:570
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c1d1p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:571
		board[1][1], stack[s], s, t = piece, t<<16+0x1110, s+1, t-del
		goto r1c0d3p0

	r1c1d2p3:
		piece = board[1][0]
		del = happy(col(piece) - 1)
//line 15puzzle-korf1/15puzzle-korf1.gw:575
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c1d1p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:576
		board[1][1], stack[s], s, t = piece, t<<16+0x1113, s+1, t-del
		goto r1c0d3p0

	r2c1d2p1:
		piece = board[2][0]
		del = happy(col(piece) - 1)
//line 15puzzle-korf1/15puzzle-korf1.gw:580
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c1d1p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:581
		board[2][1], stack[s], s, t = piece, t<<16+0x2111, s+1, t-del
		goto r2c0d3p0

	r2c1d2p0:
		piece = board[2][0]
		del = happy(col(piece) - 1)
//line 15puzzle-korf1/15puzzle-korf1.gw:585
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c1d1p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:586
		board[2][1], stack[s], s, t = piece, t<<16+0x2110, s+1, t-del
		goto r2c0d3p0

	r2c1d2p3:
		piece = board[2][0]
		del = happy(col(piece) - 1)
//line 15puzzle-korf1/15puzzle-korf1.gw:590
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c1d1p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:591
		board[2][1], stack[s], s, t = piece, t<<16+0x2113, s+1, t-del
		goto r2c0d3p0

	r3c1d2p1:
		piece = board[3][0]
		del = happy(col(piece) - 1)
//line 15puzzle-korf1/15puzzle-korf1.gw:595
		if t <= del {
			if t == del {
				goto win
			}
			goto r3c1d1p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:596
		board[3][1], stack[s], s, t = piece, t<<16+0x3111, s+1, t-del
		goto r3c0d1p0

	r3c1d2p0:
		piece = board[3][0]
		del = happy(col(piece) - 1)
//line 15puzzle-korf1/15puzzle-korf1.gw:600
		if t <= del {
			if t == del {
				goto win
			}
			goto r3c1d1p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:601
		board[3][1], stack[s], s, t = piece, t<<16+0x3110, s+1, t-del
		goto r3c0d1p0

//line 15puzzle-korf1/15puzzle-korf1.gw:605
	r0c2d2p0:
		piece = board[0][1]
		del = happy(col(piece) - 2)
//line 15puzzle-korf1/15puzzle-korf1.gw:606
		if t <= del {
			if t == del {
				goto win
			}
			goto r0c2d0p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:607
		board[0][2], stack[s], s, t = piece, t<<16+0x0200, s+1, t-del
		goto r0c1d3p0

	r0c2d2p3:
		piece = board[0][1]
		del = happy(col(piece) - 2)
//line 15puzzle-korf1/15puzzle-korf1.gw:611
		if t <= del {
			if t == del {
				goto win
			}
			goto r0c2d0p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:612
		board[0][2], stack[s], s, t = piece, t<<16+0x0203, s+1, t-del
		goto r0c1d3p0

	r1c2d2p1:
		piece = board[1][1]
		del = happy(col(piece) - 2)
//line 15puzzle-korf1/15puzzle-korf1.gw:616
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c2d1p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:617
		board[1][2], stack[s], s, t = piece, t<<16+0x1211, s+1, t-del
		goto r1c1d3p0

	r1c2d2p0:
		piece = board[1][1]
		del = happy(col(piece) - 2)
//line 15puzzle-korf1/15puzzle-korf1.gw:621
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c2d1p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:622
		board[1][2], stack[s], s, t = piece, t<<16+0x1210, s+1, t-del
		goto r1c1d3p0

	r1c2d2p3:
		piece = board[1][1]
		del = happy(col(piece) - 2)
//line 15puzzle-korf1/15puzzle-korf1.gw:626
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c2d1p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:627
		board[1][2], stack[s], s, t = piece, t<<16+0x1213, s+1, t-del
		goto r1c1d3p0

	r2c2d2p1:
		piece = board[2][1]
		del = happy(col(piece) - 2)
//line 15puzzle-korf1/15puzzle-korf1.gw:631
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c2d1p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:632
		board[2][2], stack[s], s, t = piece, t<<16+0x2211, s+1, t-del
		goto r2c1d3p0

	r2c2d2p0:
		piece = board[2][1]
		del = happy(col(piece) - 2)
//line 15puzzle-korf1/15puzzle-korf1.gw:636
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c2d1p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:637
		board[2][2], stack[s], s, t = piece, t<<16+0x2210, s+1, t-del
		goto r2c1d3p0

	r2c2d2p3:
		piece = board[2][1]
		del = happy(col(piece) - 2)
//line 15puzzle-korf1/15puzzle-korf1.gw:641
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c2d1p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:642
		board[2][2], stack[s], s, t = piece, t<<16+0x2213, s+1, t-del
		goto r2c1d3p0

	r3c2d2p1:
		piece = board[3][1]
		del = happy(col(piece) - 2)
//line 15puzzle-korf1/15puzzle-korf1.gw:646
		if t <= del {
			if t == del {
				goto win
			}
			goto r3c2d1p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:647
		board[3][2], stack[s], s, t = piece, t<<16+0x3211, s+1, t-del
		goto r3c1d2p0

	r3c2d2p0:
		piece = board[3][1]
		del = happy(col(piece) - 2)
//line 15puzzle-korf1/15puzzle-korf1.gw:651
		if t <= del {
			if t == del {
				goto win
			}
			goto r3c2d1p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:652
		board[3][2], stack[s], s, t = piece, t<<16+0x3210, s+1, t-del
		goto r3c1d2p0

//line 15puzzle-korf1/15puzzle-korf1.gw:656
	r0c3d2p3:
		piece = board[0][2]
		del = happy(col(piece) - 3)
//line 15puzzle-korf1/15puzzle-korf1.gw:657
		if t <= del {
			if t == del {
				goto win
			}
			goto r0c3d3p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:658
		board[0][3], stack[s], s, t = piece, t<<16+0x0333, s+1, t-del
		goto r0c2d3p0

	r1c3d2p1:
		piece = board[1][2]
		del = happy(col(piece) - 3)
//line 15puzzle-korf1/15puzzle-korf1.gw:662
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c3d1p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:663
		board[1][3], stack[s], s, t = piece, t<<16+0x1311, s+1, t-del
		goto r1c2d3p0

	r1c3d2p3:
		piece = board[1][2]
		del = happy(col(piece) - 3)
//line 15puzzle-korf1/15puzzle-korf1.gw:667
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c3d1p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:668
		board[1][3], stack[s], s, t = piece, t<<16+0x1313, s+1, t-del
		goto r1c2d3p0

	r2c3d2p1:
		piece = board[2][2]
		del = happy(col(piece) - 3)
//line 15puzzle-korf1/15puzzle-korf1.gw:672
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c3d1p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:673
		board[2][3], stack[s], s, t = piece, t<<16+0x2311, s+1, t-del
		goto r2c2d3p0

	r2c3d2p3:
		piece = board[2][2]
		del = happy(col(piece) - 3)
//line 15puzzle-korf1/15puzzle-korf1.gw:677
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c3d1p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:678
		board[2][3], stack[s], s, t = piece, t<<16+0x2313, s+1, t-del
		goto r2c2d3p0

	r3c3d2p1:
		piece = board[3][2]
		del = happy(col(piece) - 3)
//line 15puzzle-korf1/15puzzle-korf1.gw:682
		if t <= del {
			if t == del {
				goto win
			}
			goto r3c3d1p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:683
		board[3][3], stack[s], s, t = piece, t<<16+0x3311, s+1, t-del
		goto r3c2d2p0

//line 15puzzle-korf1/15puzzle-korf1.gw:687
	r1c0d1p0:
		piece = board[0][0]
		del = happy(row(piece) - 1)
//line 15puzzle-korf1/15puzzle-korf1.gw:688
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c0d0p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:689
		board[1][0], stack[s], s, t = piece, t<<16+0x1000, s+1, t-del
		goto r0c0d0p3

	r1c0d1p3:
		piece = board[0][0]
		del = happy(row(piece) - 1)
//line 15puzzle-korf1/15puzzle-korf1.gw:693
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c0d0p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:694
		board[1][0], stack[s], s, t = piece, t<<16+0x1003, s+1, t-del
		goto r0c0d0p3

	r1c1d1p0:
		piece = board[0][1]
		del = happy(row(piece) - 1)
//line 15puzzle-korf1/15puzzle-korf1.gw:698
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c1d0p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:699
		board[1][1], stack[s], s, t = piece, t<<16+0x1100, s+1, t-del
		goto r0c1d2p3

	r1c1d1p2:
		piece = board[0][1]
		del = happy(row(piece) - 1)
//line 15puzzle-korf1/15puzzle-korf1.gw:703
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c1d0p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:704
		board[1][1], stack[s], s, t = piece, t<<16+0x1102, s+1, t-del
		goto r0c1d2p3

	r1c1d1p3:
		piece = board[0][1]
		del = happy(row(piece) - 1)
//line 15puzzle-korf1/15puzzle-korf1.gw:708
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c1d0p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:709
		board[1][1], stack[s], s, t = piece, t<<16+0x1103, s+1, t-del
		goto r0c1d2p3

	r1c2d1p0:
		piece = board[0][2]
		del = happy(row(piece) - 1)
//line 15puzzle-korf1/15puzzle-korf1.gw:713
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c2d0p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:714
		board[1][2], stack[s], s, t = piece, t<<16+0x1200, s+1, t-del
		goto r0c2d2p3

	r1c2d1p2:
		piece = board[0][2]
		del = happy(row(piece) - 1)
//line 15puzzle-korf1/15puzzle-korf1.gw:718
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c2d0p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:719
		board[1][2], stack[s], s, t = piece, t<<16+0x1202, s+1, t-del
		goto r0c2d2p3

	r1c2d1p3:
		piece = board[0][2]
		del = happy(row(piece) - 1)
//line 15puzzle-korf1/15puzzle-korf1.gw:723
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c2d0p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:724
		board[1][2], stack[s], s, t = piece, t<<16+0x1203, s+1, t-del
		goto r0c2d2p3

	r1c3d1p2:
		piece = board[0][3]
		del = happy(row(piece) - 1)
//line 15puzzle-korf1/15puzzle-korf1.gw:728
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c3d3p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:729
		board[1][3], stack[s], s, t = piece, t<<16+0x1332, s+1, t-del
		goto r0c3d2p3

	r1c3d1p3:
		piece = board[0][3]
		del = happy(row(piece) - 1)
//line 15puzzle-korf1/15puzzle-korf1.gw:733
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c3d3p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:734
		board[1][3], stack[s], s, t = piece, t<<16+0x1333, s+1, t-del
		goto r0c3d2p3

//line 15puzzle-korf1/15puzzle-korf1.gw:738
	r2c0d1p0:
		piece = board[1][0]
		del = happy(row(piece) - 2)
//line 15puzzle-korf1/15puzzle-korf1.gw:739
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c0d0p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:740
		board[2][0], stack[s], s, t = piece, t<<16+0x2000, s+1, t-del
		goto r1c0d1p3

	r2c0d1p3:
		piece = board[1][0]
		del = happy(row(piece) - 2)
//line 15puzzle-korf1/15puzzle-korf1.gw:744
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c0d0p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:745
		board[2][0], stack[s], s, t = piece, t<<16+0x2003, s+1, t-del
		goto r1c0d1p3

	r2c1d1p0:
		piece = board[1][1]
		del = happy(row(piece) - 2)
//line 15puzzle-korf1/15puzzle-korf1.gw:749
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c1d0p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:750
		board[2][1], stack[s], s, t = piece, t<<16+0x2100, s+1, t-del
		goto r1c1d2p3

	r2c1d1p2:
		piece = board[1][1]
		del = happy(row(piece) - 2)
//line 15puzzle-korf1/15puzzle-korf1.gw:754
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c1d0p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:755
		board[2][1], stack[s], s, t = piece, t<<16+0x2102, s+1, t-del
		goto r1c1d2p3

	r2c1d1p3:
		piece = board[1][1]
		del = happy(row(piece) - 2)
//line 15puzzle-korf1/15puzzle-korf1.gw:759
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c1d0p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:760
		board[2][1], stack[s], s, t = piece, t<<16+0x2103, s+1, t-del
		goto r1c1d2p3

	r2c2d1p0:
		piece = board[1][2]
		del = happy(row(piece) - 2)
//line 15puzzle-korf1/15puzzle-korf1.gw:764
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c2d0p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:765
		board[2][2], stack[s], s, t = piece, t<<16+0x2200, s+1, t-del
		goto r1c2d2p3

	r2c2d1p2:
		piece = board[1][2]
		del = happy(row(piece) - 2)
//line 15puzzle-korf1/15puzzle-korf1.gw:769
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c2d0p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:770
		board[2][2], stack[s], s, t = piece, t<<16+0x2202, s+1, t-del
		goto r1c2d2p3

	r2c2d1p3:
		piece = board[1][2]
		del = happy(row(piece) - 2)
//line 15puzzle-korf1/15puzzle-korf1.gw:774
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c2d0p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:775
		board[2][2], stack[s], s, t = piece, t<<16+0x2203, s+1, t-del
		goto r1c2d2p3

	r2c3d1p2:
		piece = board[1][3]
		del = happy(row(piece) - 2)
//line 15puzzle-korf1/15puzzle-korf1.gw:779
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c3d3p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:780
		board[2][3], stack[s], s, t = piece, t<<16+0x2332, s+1, t-del
		goto r1c3d2p3

	r2c3d1p3:
		piece = board[1][3]
		del = happy(row(piece) - 2)
//line 15puzzle-korf1/15puzzle-korf1.gw:784
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c3d3p3
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:785
		board[2][3], stack[s], s, t = piece, t<<16+0x2333, s+1, t-del
		goto r1c3d2p3

//line 15puzzle-korf1/15puzzle-korf1.gw:789
	r3c0d1p0:
		piece = board[2][0]
		del = happy(row(piece) - 3)
//line 15puzzle-korf1/15puzzle-korf1.gw:790
		if t <= del {
			if t == del {
				goto win
			}
			goto r3c0d0p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:791
		board[3][0], stack[s], s, t = piece, t<<16+0x3000, s+1, t-del
		goto r2c0d1p3

	r3c1d1p0:
		piece = board[2][1]
		del = happy(row(piece) - 3)
//line 15puzzle-korf1/15puzzle-korf1.gw:795
		if t <= del {
			if t == del {
				goto win
			}
			goto r3c1d0p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:796
		board[3][1], stack[s], s, t = piece, t<<16+0x3100, s+1, t-del
		goto r2c1d2p3

	r3c1d1p2:
		piece = board[2][1]
		del = happy(row(piece) - 3)
//line 15puzzle-korf1/15puzzle-korf1.gw:800
		if t <= del {
			if t == del {
				goto win
			}
			goto r3c1d0p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:801
		board[3][1], stack[s], s, t = piece, t<<16+0x3102, s+1, t-del
		goto r2c1d2p3

	r3c2d1p0:
		piece = board[2][2]
		del = happy(row(piece) - 3)
//line 15puzzle-korf1/15puzzle-korf1.gw:805
		if t <= del {
			if t == del {
				goto win
			}
			goto r3c2d0p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:806
		board[3][2], stack[s], s, t = piece, t<<16+0x3200, s+1, t-del
		goto r2c2d2p3

	r3c2d1p2:
		piece = board[2][2]
		del = happy(row(piece) - 3)
//line 15puzzle-korf1/15puzzle-korf1.gw:810
		if t <= del {
			if t == del {
				goto win
			}
			goto r3c2d0p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:811
		board[3][2], stack[s], s, t = piece, t<<16+0x3202, s+1, t-del
		goto r2c2d2p3

	r3c3d1p2:
		piece = board[2][3]
		del = happy(row(piece) - 3)
//line 15puzzle-korf1/15puzzle-korf1.gw:815
		if t <= del {
			if t == del {
				goto win
			}
			goto r3c3d2p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:816
		board[3][3], stack[s], s, t = piece, t<<16+0x3322, s+1, t-del
		goto r2c3d2p3

//line 15puzzle-korf1/15puzzle-korf1.gw:820
	r0c0d3p0:
		piece = board[1][0]
		del = happy(0 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:821
		if t <= del {
			if t == del {
				goto win
			}
			goto r0c0d0p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:822
		board[0][0], stack[s], s, t = piece, t<<16+0x0000, s+1, t-del
		goto r1c0d0p1

	r0c1d3p0:
		piece = board[1][1]
		del = happy(0 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:826
		if t <= del {
			if t == del {
				goto win
			}
			goto r0c1d2p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:827
		board[0][1], stack[s], s, t = piece, t<<16+0x0120, s+1, t-del
		goto r1c1d0p1

	r0c1d3p2:
		piece = board[1][1]
		del = happy(0 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:831
		if t <= del {
			if t == del {
				goto win
			}
			goto r0c1d2p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:832
		board[0][1], stack[s], s, t = piece, t<<16+0x0122, s+1, t-del
		goto r1c1d0p1

	r0c2d3p0:
		piece = board[1][2]
		del = happy(0 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:836
		if t <= del {
			if t == del {
				goto win
			}
			goto r0c2d2p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:837
		board[0][2], stack[s], s, t = piece, t<<16+0x0220, s+1, t-del
		goto r1c2d0p1

	r0c2d3p2:
		piece = board[1][2]
		del = happy(0 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:841
		if t <= del {
			if t == del {
				goto win
			}
			goto r0c2d2p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:842
		board[0][2], stack[s], s, t = piece, t<<16+0x0222, s+1, t-del
		goto r1c2d0p1

	r0c3d3p2:
		piece = board[1][3]
		del = happy(0 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:846
		if t <= del {
			if t == del {
				goto win
			}
			goto r0c3d2p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:847
		board[0][3], stack[s], s, t = piece, t<<16+0x0322, s+1, t-del
		goto r1c3d3p1

//line 15puzzle-korf1/15puzzle-korf1.gw:851
	r1c0d3p0:
		piece = board[2][0]
		del = happy(1 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:852
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c0d1p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:853
		board[1][0], stack[s], s, t = piece, t<<16+0x1010, s+1, t-del
		goto r2c0d0p1

	r1c0d3p1:
		piece = board[2][0]
		del = happy(1 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:857
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c0d1p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:858
		board[1][0], stack[s], s, t = piece, t<<16+0x1011, s+1, t-del
		goto r2c0d0p1

	r1c1d3p0:
		piece = board[2][1]
		del = happy(1 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:862
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c1d2p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:863
		board[1][1], stack[s], s, t = piece, t<<16+0x1120, s+1, t-del
		goto r2c1d0p1

	r1c1d3p1:
		piece = board[2][1]
		del = happy(1 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:867
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c1d2p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:868
		board[1][1], stack[s], s, t = piece, t<<16+0x1121, s+1, t-del
		goto r2c1d0p1

	r1c1d3p2:
		piece = board[2][1]
		del = happy(1 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:872
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c1d2p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:873
		board[1][1], stack[s], s, t = piece, t<<16+0x1122, s+1, t-del
		goto r2c1d0p1

	r1c2d3p0:
		piece = board[2][2]
		del = happy(1 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:877
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c2d2p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:878
		board[1][2], stack[s], s, t = piece, t<<16+0x1220, s+1, t-del
		goto r2c2d0p1

	r1c2d3p1:
		piece = board[2][2]
		del = happy(1 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:882
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c2d2p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:883
		board[1][2], stack[s], s, t = piece, t<<16+0x1221, s+1, t-del
		goto r2c2d0p1

	r1c2d3p2:
		piece = board[2][2]
		del = happy(1 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:887
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c2d2p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:888
		board[1][2], stack[s], s, t = piece, t<<16+0x1222, s+1, t-del
		goto r2c2d0p1

	r1c3d3p1:
		piece = board[2][3]
		del = happy(1 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:892
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c3d2p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:893
		board[1][3], stack[s], s, t = piece, t<<16+0x1321, s+1, t-del
		goto r2c3d3p1

	r1c3d3p2:
		piece = board[2][3]
		del = happy(1 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:897
		if t <= del {
			if t == del {
				goto win
			}
			goto r1c3d2p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:898
		board[1][3], stack[s], s, t = piece, t<<16+0x1322, s+1, t-del
		goto r2c3d3p1

//line 15puzzle-korf1/15puzzle-korf1.gw:904
	r2c0d3p0:
		piece = board[3][0]
		del = happy(2 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:905
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c0d1p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:906
		board[2][0], stack[s], s, t = piece, t<<16+0x2010, s+1, t-del
		goto r3c0d0p1

	r2c0d3p1:
		piece = board[3][0]
		del = happy(2 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:910
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c0d1p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:911
		board[2][0], stack[s], s, t = piece, t<<16+0x2011, s+1, t-del
		goto r3c0d0p1

	r2c1d3p0:
		piece = board[3][1]
		del = happy(2 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:915
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c1d2p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:916
		board[2][1], stack[s], s, t = piece, t<<16+0x2120, s+1, t-del
		goto r3c1d0p1

	r2c1d3p1:
		piece = board[3][1]
		del = happy(2 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:920
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c1d2p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:921
		board[2][1], stack[s], s, t = piece, t<<16+0x2121, s+1, t-del
		goto r3c1d0p1

	r2c1d3p2:
		piece = board[3][1]
		del = happy(2 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:925
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c1d2p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:926
		board[2][1], stack[s], s, t = piece, t<<16+0x2122, s+1, t-del
		goto r3c1d0p1

	r2c2d3p0:
		piece = board[3][2]
		del = happy(2 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:930
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c2d2p0
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:931
		board[2][2], stack[s], s, t = piece, t<<16+0x2220, s+1, t-del
		goto r3c2d0p1

	r2c2d3p1:
		piece = board[3][2]
		del = happy(2 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:935
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c2d2p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:936
		board[2][2], stack[s], s, t = piece, t<<16+0x2221, s+1, t-del
		goto r3c2d0p1

	r2c2d3p2:
		piece = board[3][2]
		del = happy(2 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:940
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c2d2p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:941
		board[2][2], stack[s], s, t = piece, t<<16+0x2222, s+1, t-del
		goto r3c2d0p1

	r2c3d3p1:
		piece = board[3][3]
		del = happy(2 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:945
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c3d2p1
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:946
		board[2][3], stack[s], s, t = piece, t<<16+0x2321, s+1, t-del
		goto r3c3d2p1

	r2c3d3p2:
		piece = board[3][3]
		del = happy(2 - row(piece))
//line 15puzzle-korf1/15puzzle-korf1.gw:950
		if t <= del {
			if t == del {
				goto win
			}
			goto r2c3d2p2
		}
//line 15puzzle-korf1/15puzzle-korf1.gw:951
		board[2][3], stack[s], s, t = piece, t<<16+0x2322, s+1, t-del
		goto r3c3d2p1

//line 15puzzle-korf1/15puzzle-korf1.gw:967
	r0c0d0p0:
		board[0][0] = board[0][1]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:968
	r0c0d3p3:
		board[0][0] = board[1][0]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:969
	r0c1d0p0:
		board[0][1] = board[0][2]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:970
	r0c1d2p2:
		board[0][1] = board[0][0]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:971
	r0c1d3p3:
		board[0][1] = board[1][1]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:972
	r0c2d0p0:
		board[0][2] = board[0][3]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:973
	r0c2d2p2:
		board[0][2] = board[0][1]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:974
	r0c2d3p3:
		board[0][2] = board[1][2]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:975
	r0c3d2p2:
		board[0][3] = board[0][2]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:976
	r0c3d3p3:
		board[0][3] = board[1][3]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:977
	r1c0d0p0:
		board[1][0] = board[1][1]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:978
	r1c0d1p1:
		board[1][0] = board[0][0]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:979
	r1c0d3p3:
		board[1][0] = board[2][0]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:980
	r1c1d0p0:
		board[1][1] = board[1][2]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:981
	r1c1d1p1:
		board[1][1] = board[0][1]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:982
	r1c1d2p2:
		board[1][1] = board[1][0]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:983
	r1c1d3p3:
		board[1][1] = board[2][1]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:984
	r1c2d0p0:
		board[1][2] = board[1][3]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:985
	r1c2d1p1:
		board[1][2] = board[0][2]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:986
	r1c2d2p2:
		board[1][2] = board[1][1]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:987
	r1c2d3p3:
		board[1][2] = board[2][2]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:988
	r1c3d1p1:
		board[1][3] = board[0][3]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:989
	r1c3d2p2:
		board[1][3] = board[1][2]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:990
	r1c3d3p3:
		board[1][3] = board[2][3]
		goto switcher

//line 15puzzle-korf1/15puzzle-korf1.gw:993
	r2c0d0p0:
		board[2][0] = board[2][1]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:994
	r2c0d1p1:
		board[2][0] = board[1][0]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:995
	r2c0d3p3:
		board[2][0] = board[3][0]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:996
	r2c1d0p0:
		board[2][1] = board[2][2]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:997
	r2c1d1p1:
		board[2][1] = board[1][1]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:998
	r2c1d2p2:
		board[2][1] = board[2][0]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:999
	r2c1d3p3:
		board[2][1] = board[3][1]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:1000
	r2c2d0p0:
		board[2][2] = board[2][3]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:1001
	r2c2d1p1:
		board[2][2] = board[1][2]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:1002
	r2c2d2p2:
		board[2][2] = board[2][1]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:1003
	r2c2d3p3:
		board[2][2] = board[3][2]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:1004
	r2c3d1p1:
		board[2][3] = board[1][3]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:1005
	r2c3d2p2:
		board[2][3] = board[2][2]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:1006
	r2c3d3p3:
		board[2][3] = board[3][3]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:1007
	r3c0d0p0:
		board[3][0] = board[3][1]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:1008
	r3c0d1p1:
		board[3][0] = board[2][0]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:1009
	r3c1d0p0:
		board[3][1] = board[3][2]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:1010
	r3c1d1p1:
		board[3][1] = board[2][1]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:1011
	r3c1d2p2:
		board[3][1] = board[3][0]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:1012
	r3c2d0p0:
		board[3][2] = board[3][3]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:1013
	r3c2d1p1:
		board[3][2] = board[2][2]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:1014
	r3c2d2p2:
		board[3][2] = board[3][1]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:1015
	r3c3d1p1:
		board[3][3] = board[2][3]
		goto switcher
//line 15puzzle-korf1/15puzzle-korf1.gw:1016
	r3c3d2p2:
		board[3][3] = board[3][2]
		goto switcher

//line 15puzzle-korf1/15puzzle-korf1.gw:405
	switcher:
		s--
		t = stack[s] >> 16
		switch stack[s] & 0xffff {

//line 15puzzle-korf1/15puzzle-korf1.gw:1027
		case 0x0003, 0x000f:
			goto r0c0d0p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1028
		case 0x1001:
			goto r1c0d0p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1029
		case 0x1003, 0x100f:
			goto r1c0d0p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1030
		case 0x2001:
			goto r2c0d0p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1031
		case 0x2003, 0x200f:
			goto r2c0d0p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1032
		case 0x3001, 0x300f:
			goto r3c0d0p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1033
		case 0x0102:
			goto r0c1d0p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1034
		case 0x0103, 0x010f:
			goto r0c1d0p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1035
		case 0x1101:
			goto r1c1d0p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1036
		case 0x1102:
			goto r1c1d0p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1037
		case 0x1103, 0x110f:
			goto r1c1d0p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1038
		case 0x2101:
			goto r2c1d0p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1039
		case 0x2102:
			goto r2c1d0p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1040
		case 0x2103, 0x210f:
			goto r2c1d0p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1041
		case 0x3101:
			goto r3c1d0p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1042
		case 0x3102, 0x310f:
			goto r3c1d0p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1043
		case 0x0202:
			goto r0c2d0p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1044
		case 0x0203, 0x020f:
			goto r0c2d0p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1045
		case 0x1201:
			goto r1c2d0p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1046
		case 0x1202:
			goto r1c2d0p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1047
		case 0x1203, 0x120f:
			goto r1c2d0p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1048
		case 0x2201:
			goto r2c2d0p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1049
		case 0x2202:
			goto r2c2d0p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1050
		case 0x2203, 0x220f:
			goto r2c2d0p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1051
		case 0x3201:
			goto r3c2d0p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1052
		case 0x3202, 0x320f:
			goto r3c2d0p2

//line 15puzzle-korf1/15puzzle-korf1.gw:1057
		case 0x0120, 0x012f:
			goto r0c1d2p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1058
		case 0x0123:
			goto r0c1d2p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1059
		case 0x1121, 0x112f:
			goto r1c1d2p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1060
		case 0x1120:
			goto r1c1d2p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1061
		case 0x1123:
			goto r1c1d2p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1062
		case 0x2121, 0x212f:
			goto r2c1d2p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1063
		case 0x2120:
			goto r2c1d2p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1064
		case 0x2123:
			goto r2c1d2p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1065
		case 0x3121, 0x312f:
			goto r3c1d2p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1066
		case 0x3120:
			goto r3c1d2p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1067
		case 0x0220, 0x022f:
			goto r0c2d2p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1068
		case 0x0223:
			goto r0c2d2p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1069
		case 0x1221, 0x122f:
			goto r1c2d2p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1070
		case 0x1220:
			goto r1c2d2p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1071
		case 0x1223:
			goto r1c2d2p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1072
		case 0x2221, 0x222f:
			goto r2c2d2p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1073
		case 0x2220:
			goto r2c2d2p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1074
		case 0x2223:
			goto r2c2d2p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1075
		case 0x3221, 0x322f:
			goto r3c2d2p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1076
		case 0x3220:
			goto r3c2d2p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1077
		case 0x0323, 0x032f:
			goto r0c3d2p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1078
		case 0x1321, 0x132f:
			goto r1c3d2p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1079
		case 0x1323:
			goto r1c3d2p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1080
		case 0x2321, 0x232f:
			goto r2c3d2p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1081
		case 0x2323:
			goto r2c3d2p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1082
		case 0x3321, 0x332f:
			goto r3c3d2p1

//line 15puzzle-korf1/15puzzle-korf1.gw:1087
		case 0x1010, 0x101f:
			goto r1c0d1p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1088
		case 0x1013:
			goto r1c0d1p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1089
		case 0x1110, 0x111f:
			goto r1c1d1p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1090
		case 0x1112:
			goto r1c1d1p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1091
		case 0x1113:
			goto r1c1d1p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1092
		case 0x1210, 0x121f:
			goto r1c2d1p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1093
		case 0x1212:
			goto r1c2d1p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1094
		case 0x1213:
			goto r1c2d1p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1095
		case 0x1312:
			goto r1c3d1p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1096
		case 0x1313, 0x131f:
			goto r1c3d1p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1097
		case 0x2010, 0x201f:
			goto r2c0d1p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1098
		case 0x2013:
			goto r2c0d1p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1099
		case 0x2110, 0x211f:
			goto r2c1d1p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1100
		case 0x2112:
			goto r2c1d1p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1101
		case 0x2113:
			goto r2c1d1p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1102
		case 0x2210, 0x221f:
			goto r2c2d1p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1103
		case 0x2212:
			goto r2c2d1p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1104
		case 0x2213:
			goto r2c2d1p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1105
		case 0x2312:
			goto r2c3d1p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1106
		case 0x2313, 0x231f:
			goto r2c3d1p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1107
		case 0x3010, 0x301f:
			goto r3c0d1p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1108
		case 0x3110, 0x311f:
			goto r3c1d1p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1109
		case 0x3112:
			goto r3c1d1p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1110
		case 0x3210, 0x321f:
			goto r3c2d1p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1111
		case 0x3212:
			goto r3c2d1p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1112
		case 0x3312, 0x331f:
			goto r3c3d1p2

//line 15puzzle-korf1/15puzzle-korf1.gw:1117
		case 0x0030, 0x003f:
			goto r0c0d3p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1118
		case 0x0130:
			goto r0c1d3p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1119
		case 0x0132, 0x013f:
			goto r0c1d3p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1120
		case 0x0230:
			goto r0c2d3p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1121
		case 0x0232, 0x023f:
			goto r0c2d3p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1122
		case 0x0332, 0x033f:
			goto r0c3d3p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1123
		case 0x1030:
			goto r1c0d3p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1124
		case 0x1031, 0x103f:
			goto r1c0d3p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1125
		case 0x1130:
			goto r1c1d3p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1126
		case 0x1131:
			goto r1c1d3p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1127
		case 0x1132, 0x113f:
			goto r1c1d3p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1128
		case 0x1230:
			goto r1c2d3p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1129
		case 0x1231:
			goto r1c2d3p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1130
		case 0x1232, 0x123f:
			goto r1c2d3p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1131
		case 0x1331:
			goto r1c3d3p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1132
		case 0x1332, 0x133f:
			goto r1c3d3p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1133
		case 0x2030:
			goto r2c0d3p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1134
		case 0x2031, 0x203f:
			goto r2c0d3p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1135
		case 0x2130:
			goto r2c1d3p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1136
		case 0x2131:
			goto r2c1d3p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1137
		case 0x2132, 0x213f:
			goto r2c1d3p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1138
		case 0x2230:
			goto r2c2d3p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1139
		case 0x2231:
			goto r2c2d3p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1140
		case 0x2232, 0x223f:
			goto r2c2d3p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1141
		case 0x2331:
			goto r2c3d3p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1142
		case 0x2332, 0x233f:
			goto r2c3d3p2

//line 15puzzle-korf1/15puzzle-korf1.gw:1147
		case 0x0000:
			goto r0c0d0p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1148
		case 0x0033:
			goto r0c0d3p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1149
		case 0x0100:
			goto r0c1d0p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1150
		case 0x0122:
			goto r0c1d2p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1151
		case 0x0133:
			goto r0c1d3p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1152
		case 0x0200:
			goto r0c2d0p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1153
		case 0x0222:
			goto r0c2d2p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1154
		case 0x0233:
			goto r0c2d3p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1155
		case 0x0322:
			goto r0c3d2p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1156
		case 0x0333:
			goto r0c3d3p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1157
		case 0x1000:
			goto r1c0d0p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1158
		case 0x1011:
			goto r1c0d1p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1159
		case 0x1033:
			goto r1c0d3p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1160
		case 0x1100:
			goto r1c1d0p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1161
		case 0x1111:
			goto r1c1d1p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1162
		case 0x1122:
			goto r1c1d2p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1163
		case 0x1133:
			goto r1c1d3p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1164
		case 0x1200:
			goto r1c2d0p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1165
		case 0x1211:
			goto r1c2d1p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1166
		case 0x1222:
			goto r1c2d2p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1167
		case 0x1233:
			goto r1c2d3p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1168
		case 0x1311:
			goto r1c3d1p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1169
		case 0x1322:
			goto r1c3d2p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1170
		case 0x1333:
			goto r1c3d3p3

//line 15puzzle-korf1/15puzzle-korf1.gw:1175
		case 0x2000:
			goto r2c0d0p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1176
		case 0x2011:
			goto r2c0d1p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1177
		case 0x2033:
			goto r2c0d3p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1178
		case 0x2100:
			goto r2c1d0p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1179
		case 0x2111:
			goto r2c1d1p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1180
		case 0x2122:
			goto r2c1d2p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1181
		case 0x2133:
			goto r2c1d3p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1182
		case 0x2200:
			goto r2c2d0p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1183
		case 0x2211:
			goto r2c2d1p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1184
		case 0x2222:
			goto r2c2d2p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1185
		case 0x2233:
			goto r2c2d3p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1186
		case 0x2311:
			goto r2c3d1p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1187
		case 0x2322:
			goto r2c3d2p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1188
		case 0x2333:
			goto r2c3d3p3
//line 15puzzle-korf1/15puzzle-korf1.gw:1189
		case 0x3000:
			goto r3c0d0p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1190
		case 0x3011:
			goto r3c0d1p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1191
		case 0x3100:
			goto r3c1d0p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1192
		case 0x3111:
			goto r3c1d1p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1193
		case 0x3122:
			goto r3c1d2p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1194
		case 0x3200:
			goto r3c2d0p0
//line 15puzzle-korf1/15puzzle-korf1.gw:1195
		case 0x3211:
			goto r3c2d1p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1196
		case 0x3222:
			goto r3c2d2p2
//line 15puzzle-korf1/15puzzle-korf1.gw:1197
		case 0x3311:
			goto r3c3d1p1
//line 15puzzle-korf1/15puzzle-korf1.gw:1198
		case 0x3322:
			goto r3c3d2p2

//line 15puzzle-korf1/15puzzle-korf1.gw:410
		case bottom:
		default:
			fmt.Fprintf(os.Stderr, "이런, 경우 %x에서 헷갈렸다!\n", stack[s])
		}

//line 15puzzle-korf1/15puzzle-korf1.gw:290
		fmt.Printf(" ... %d+%d수로는 풀이가 없다 (%d초)\n",
			moves&0xff, moves>>8, elapsed())
		moves += 0x101 // 할당량에 슬픈 수 하나와 행복한 수 하나를 더한다
	}

//line 15puzzle-korf1/15puzzle-korf1.gw:69
win:

//line 15puzzle-korf1/15puzzle-korf1.gw:1250
	fmt.Printf("%d+%d수 풀이: ", moves&0xff, moves>>8)
	if moves > 1 {
		for k = 1; stack[k]&0xf == 0xf; k++ {
		}
		for j = 0; j < 16; j++ {
			board[row(j)][col(j)] = start[j]
		}
		j = stack[k] & 0xffff >> 8
		for k++; k < s; k++ {
			del = stack[k] & 0xffff >> 8
			fmt.Printf("%x", board[del>>4][del&0xf]+1)
			board[j>>4][j&0xf], j = board[del>>4][del&0xf], del
		}

//line 15puzzle-korf1/15puzzle-korf1.gw:1281
		if j == 0x31 {
			fmt.Printf("ef\n")
		} else if j == 0x13 {
			fmt.Printf("8c\n")
		} else {
			fmt.Printf("b%x\n", board[3][3]+1)
		}

//line 15puzzle-korf1/15puzzle-korf1.gw:1264
	} else {
		if moves == 1 {
			fmt.Printf("%x", start[0xf]+1)
		}
		fmt.Printf(" (%d초)\n", elapsed())
	}

//line 15puzzle-korf1/15puzzle-korf1.gw:71
}
